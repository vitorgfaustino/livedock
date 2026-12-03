package app.livedock.android.updates

import android.content.Context
import android.os.Build
import android.os.StatFs
import app.livedock.android.R
import app.livedock.android.managed.ManagedAuthException
import app.livedock.android.managed.ManagedException
import app.livedock.android.managed.ManagedOfflineException
import app.livedock.android.managed.ManagedSession
import org.json.JSONObject
import java.io.File
import java.security.MessageDigest
import java.util.concurrent.locks.ReentrantLock

internal fun ManagedSession.sameUpdateOrigin(other: ManagedSession): Boolean =
    serverBase == other.serverBase && deviceId == other.deviceId && username == other.username

private fun ManagedSession.updateScope(): String = MessageDigest.getInstance("SHA-256")
    .digest("$serverBase\u0000$deviceId\u0000$username".toByteArray(Charsets.UTF_8))
    .joinToString("") { "%02x".format(it) }

internal class UpdateRepository(
    private val context: Context,
    private val api: UpdateApi = UpdateApi(APP_VERSION),
    private val clock: () -> Long = System::currentTimeMillis
) {
    private val prefs = context.applicationContext.getSharedPreferences(PREFS_NAME, Context.MODE_PRIVATE)
    private val filesDir = File(context.applicationContext.filesDir, "updates")
    private val stagingDir = File(filesDir, "staging")
    private val readyDir = File(filesDir, "ready")

    fun installedApp(): InstalledApp = UpdateVerifier.installedApp(context)

    fun cachedState(session: ManagedSession): UpdateState {
        val installed = runCatching { installedApp() }.getOrNull()
            ?: return UpdateState(phase = UpdatePhase.ERROR, message = "Não foi possível ler a versão instalada.")
        val cached = synchronized(prefs) {
            if (prefs.getString(KEY_SCOPE, null) == session.updateScope()) loadCachedUpdate() else null
        }
        if (cached != null && UpdatePolicy.isUpdateAvailable(installed.versionCode, cached.versionCode)) {
            val compatibility = UpdatePolicy.isCompatible(cached.minSdk, Build.VERSION.SDK_INT)
            return UpdateState(
                phase = UpdatePhase.AVAILABLE,
                installed = installed,
                update = cached,
                compatible = compatibility,
                message = if (compatibility) "Atualização disponível." else "Atualização disponível, mas incompatível com este Android."
            )
        }
        return UpdateState(phase = UpdatePhase.IDLE, installed = installed)
    }

    fun check(session: ManagedSession, force: Boolean): UpdateState {
        val installed = installedApp()
        val now = clock()
        val scope = session.updateScope()
        if (!force) {
            val (nextAttempt, lastCheck, cachedForRetry) = synchronized(prefs) {
                val matches = prefs.getString(KEY_SCOPE, null) == scope
                Triple(
                    if (matches) prefs.getLong(KEY_NEXT_ATTEMPT, 0L) else 0L,
                    if (matches) prefs.getLong(KEY_LAST_CHECK, 0L) else 0L,
                    cachedState(session)
                )
            }
            if (nextAttempt > now) {
                return cachedForRetry.copy(
                    phase = if (cachedForRetry.update != null) UpdatePhase.AVAILABLE else UpdatePhase.IDLE,
                    message = if (cachedForRetry.update != null) "Atualização disponível." else ""
                )
            }
            if (lastCheck > 0 && now - lastCheck < UPDATE_CHECK_INTERVAL_MS) {
                return if (cachedForRetry.update != null) {
                    cachedForRetry.copy(phase = UpdatePhase.AVAILABLE)
                } else {
                    cachedForRetry.copy(
                        phase = UpdatePhase.UP_TO_DATE,
                        message = context.getString(R.string.update_status_no_reference)
                    )
                }
            }
        }
        val response = try {
            api.fetch(session)
        } catch (error: Throwable) {
            registerFailure(scope, now)
            throw error
        }
        val candidate = response.update
        val available = candidate != null &&
            UpdatePolicy.isUpdateAvailable(installed.versionCode, candidate.versionCode)
        val compatibility = candidate != null && UpdatePolicy.isCompatible(candidate.minSdk, Build.VERSION.SDK_INT)
        val metadataError = if (candidate != null && available) {
            UpdatePolicy.checkMetadata(candidate, installed, Build.VERSION.SDK_INT)
        } else {
            null
        }
        synchronized(prefs) {
            val edit = prefs.edit().putString(KEY_SCOPE, scope)
                .putLong(KEY_LAST_CHECK, now)
                .putLong(KEY_NEXT_ATTEMPT, 0L)
                .putInt(KEY_FAILURES, 0)
            if (candidate != null && available && metadataError == null) {
                edit.putString(KEY_CACHED_UPDATE, UpdateJson.toJson(candidate).toString())
            } else {
                edit.remove(KEY_CACHED_UPDATE)
            }
            edit.apply()
        }
        runCatching {
            api.report(
                session,
                installed,
                Build.VERSION.RELEASE.orEmpty(),
                Build.VERSION.SDK_INT,
                if (available) "update_available" else "up_to_date"
            )
        }
        return when {
            candidate == null -> UpdateState(
                phase = UpdatePhase.UP_TO_DATE,
                installed = installed,
                message = if (response.reason == "artifact_unavailable") {
                    "O servidor tem uma versão publicada, mas o arquivo está indisponível."
                } else {
                    context.getString(R.string.update_status_no_reference)
                }
            )
            !available -> UpdateState(
                phase = UpdatePhase.UP_TO_DATE,
                installed = installed,
                update = candidate,
                message = "Você está usando a versão mais recente."
            )
            metadataError != null -> UpdateState(
                phase = UpdatePhase.ERROR,
                installed = installed,
                update = candidate,
                compatible = compatibility,
                message = metadataError
            )
            !compatibility -> UpdateState(
                phase = UpdatePhase.AVAILABLE,
                installed = installed,
                update = candidate,
                compatible = false,
                message = "Atualização disponível, mas incompatível com este Android."
            )
            else -> UpdateState(
                phase = UpdatePhase.AVAILABLE,
                installed = installed,
                update = candidate,
                compatible = true,
                message = "Atualização disponível."
            )
        }
    }

    fun download(
        session: ManagedSession,
        update: UpdateInfo,
        onProgress: (downloaded: Long, total: Long) -> Unit,
        cancelled: () -> Boolean
    ): DownloadedUpdate {
        if (!downloadLock.tryLock()) {
            throw UpdateUnavailableException("Já existe um download de APK em andamento.")
        }
        try {
            return downloadLocked(session, update, onProgress, cancelled)
        } finally {
            downloadLock.unlock()
        }
    }

    private fun downloadLocked(
        session: ManagedSession,
        update: UpdateInfo,
        onProgress: (downloaded: Long, total: Long) -> Unit,
        cancelled: () -> Boolean
    ): DownloadedUpdate {
        val installed = installedApp()
        UpdatePolicy.checkMetadata(update, installed, Build.VERSION.SDK_INT)?.let {
            throw UpdateVerificationException(it)
        }
        val free = StatFs(filesDir.absolutePath.takeIf { filesDir.exists() } ?: context.filesDir.absolutePath).availableBytes
        if (free < update.sizeBytes + MIN_FREE_SPACE_AFTER_DOWNLOAD) {
            throw UpdateUnavailableException("Espaço livre insuficiente para baixar o APK.")
        }
        cleanup()
        stagingDir.mkdirs()
        readyDir.mkdirs()
        if (cancelled()) throw UpdateCancelledException()
        val temp = File.createTempFile("update-", ".part", stagingDir)
        try {
            val downloaded = api.download(session, update, temp, onProgress, cancelled)
            UpdateVerifier.verify(context, downloaded.file, update, installed)
            if (cancelled()) throw UpdateCancelledException()
            // A second download must not replace a pathname already granted to the Android installer.
            val finalFile = File(readyDir, temp.nameWithoutExtension + ".apk")
            if (!downloaded.file.renameTo(finalFile)) {
                throw UpdateVerificationException("Não foi possível preparar o APK para instalação.")
            }
            return downloaded.copy(file = finalFile)
        } catch (error: Throwable) {
            temp.delete()
            throw error
        }
    }

    fun revalidate(session: ManagedSession, update: UpdateInfo) {
        val response = api.fetch(session)
        val current = response.update
        if (current == null && response.reason != "no_published_update") {
            throw ManagedException("Não foi possível confirmar a disponibilidade do APK. Tente novamente.")
        }
        if (current == null || current.id != update.id || current.sha256 != update.sha256 ||
            current.versionCode != update.versionCode
        ) {
            throw UpdateUnavailableException("A atualização não está mais disponível.")
        }
    }

    fun verifyReady(file: File, update: UpdateInfo) {
        UpdateVerifier.verify(context, file, update, installedApp())
    }

    fun reportInstalled(
        session: ManagedSession,
        installed: InstalledApp,
        androidVersion: String,
        androidSdk: Int,
        state: String
    ) {
        runCatching {
            api.report(session, installed, androidVersion, androidSdk, state)
        }
    }

    fun cleanup() {
        val now = System.currentTimeMillis()
        if (downloadLock.tryLock()) {
            try {
                // Cleanup may also run when a second UpdateActivity starts.
                stagingDir.listFiles()?.forEach { if (it.isFile && it.extension == "part") it.delete() }
            } finally {
                downloadLock.unlock()
            }
        }
        readyDir.listFiles()?.forEach {
            if (it.isFile && it.extension == "apk" && now - it.lastModified() > 7L * 24L * 60L * 60L * 1000L) {
                it.delete()
            }
        }
    }

    private fun registerFailure(scope: String, now: Long) = synchronized(prefs) {
        val matches = prefs.getString(KEY_SCOPE, null) == scope
        val failures = ((if (matches) prefs.getInt(KEY_FAILURES, 0) else 0) + 1).coerceAtMost(8)
        var delay = UPDATE_RETRY_BASE_MS
        repeat(failures - 1) { delay = (delay * 2).coerceAtMost(UPDATE_CHECK_INTERVAL_MS) }
        val edit = prefs.edit().putString(KEY_SCOPE, scope)
            .putInt(KEY_FAILURES, failures)
            .putLong(KEY_NEXT_ATTEMPT, now + delay)
        if (!matches) edit.remove(KEY_CACHED_UPDATE).remove(KEY_LAST_CHECK)
        edit.apply()
    }

    private fun loadCachedUpdate(): UpdateInfo? {
        val raw = prefs.getString(KEY_CACHED_UPDATE, null) ?: return null
        return runCatching { UpdateJson.parse(JSONObject(raw)) }.getOrNull()
    }

    private companion object {
        val downloadLock = ReentrantLock()
        const val PREFS_NAME = "livedock_update_state"
        const val KEY_SCOPE = "scope"
        const val KEY_LAST_CHECK = "last_check"
        const val KEY_NEXT_ATTEMPT = "next_attempt"
        const val KEY_FAILURES = "failures"
        const val KEY_CACHED_UPDATE = "cached_update"
        const val APP_VERSION = "0.1.0-beta.1"
        const val MIN_FREE_SPACE_AFTER_DOWNLOAD = 32L * 1024L * 1024L
    }
}
