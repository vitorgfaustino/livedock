package app.livedock.android.updates

import android.content.Context
import android.os.Handler
import android.os.Looper
import app.livedock.android.managed.ManagedRepository
import java.util.concurrent.Executors

/**
 * Lightweight foreground check used by the list screens to show a discreet
 * indicator. There is no background service, alarm or wake lock: the check runs
 * only while an activity asks for it and respects the repository's 24 h interval
 * and exponential backoff.
 */
internal object UpdateAvailability {

    private val lock = Any()
    private val main = Handler(Looper.getMainLooper())
    private var inFlight = false

    fun refresh(context: Context, callback: (Boolean) -> Unit = {}) {
        synchronized(lock) {
            if (inFlight) return
            inFlight = true
        }
        val appContext = context.applicationContext
        val executor = Executors.newSingleThreadExecutor()
        executor.execute {
            val available = runCatching {
                val managed = ManagedRepository(appContext)
                val session = managed.sessionForUpdateCheck() ?: return@runCatching false
                val state = UpdateRepository(appContext).check(session, force = false)
                state.phase == UpdatePhase.AVAILABLE && state.update != null && state.compatible
            }.getOrDefault(false)
            main.post {
                synchronized(lock) { inFlight = false }
                callback(available)
            }
            executor.shutdown()
        }
    }
}
