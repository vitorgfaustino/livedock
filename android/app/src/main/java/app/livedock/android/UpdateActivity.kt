package app.livedock.android

import android.os.Bundle
import android.os.Handler
import android.os.Looper
import android.view.View
import android.view.WindowManager
import android.widget.Button
import android.widget.ImageButton
import android.widget.ProgressBar
import android.widget.TextView
import androidx.appcompat.app.AppCompatActivity
import app.livedock.android.managed.ManagedAuthException
import app.livedock.android.managed.ManagedOfflineException
import app.livedock.android.managed.ManagedRepository
import app.livedock.android.managed.ManagedSession
import app.livedock.android.updates.InstalledApp
import app.livedock.android.updates.UpdateCancelledException
import app.livedock.android.updates.UpdateInfo
import app.livedock.android.updates.UpdatePhase
import app.livedock.android.updates.UpdateRepository
import app.livedock.android.updates.UpdateState
import app.livedock.android.updates.UpdateUnavailableException
import app.livedock.android.updates.UpdateUnsupportedException
import app.livedock.android.updates.UpdateVerificationException
import app.livedock.android.updates.UpdateInstaller
import app.livedock.android.updates.sameUpdateOrigin
import java.io.File
import java.util.concurrent.Executors
import java.util.concurrent.atomic.AtomicBoolean

class UpdateActivity : AppCompatActivity() {

    private lateinit var installedText: TextView
    private lateinit var channelText: TextView
    private lateinit var statusText: TextView
    private lateinit var progress: ProgressBar
    private lateinit var percentText: TextView
    private lateinit var standaloneText: TextView
    private lateinit var updateCard: View
    private lateinit var versionText: TextView
    private lateinit var sizeText: TextView
    private lateinit var notesText: TextView
    private lateinit var checkButton: Button
    private lateinit var downloadButton: Button
    private lateinit var installButton: Button
    private lateinit var cancelButton: Button

    private val handler = Handler(Looper.getMainLooper())
    private val executor = Executors.newSingleThreadExecutor()
    private val cancelFlag = AtomicBoolean(false)
    private val managed by lazy { ManagedRepository(this) }
    private val repository by lazy { UpdateRepository(this) }

    private var session: ManagedSession? = null
    private var installed: InstalledApp? = null
    private var state = UpdateState()
    private var update: UpdateInfo? = null
    private var downloadedFile: File? = null
    private var busy = false
    private var leftForInstaller = false
    private var generation = 0

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        window.addFlags(WindowManager.LayoutParams.FLAG_SECURE)
        setContentView(R.layout.activity_update)

        installedText = findViewById(R.id.update_installed)
        channelText = findViewById(R.id.update_channel)
        statusText = findViewById(R.id.update_status)
        progress = findViewById(R.id.update_progress)
        percentText = findViewById(R.id.update_percent)
        standaloneText = findViewById(R.id.update_standalone)
        updateCard = findViewById(R.id.update_card)
        versionText = findViewById(R.id.update_version)
        sizeText = findViewById(R.id.update_size)
        notesText = findViewById(R.id.update_notes)
        checkButton = findViewById(R.id.update_check_button)
        downloadButton = findViewById(R.id.update_download_button)
        installButton = findViewById(R.id.update_install_button)
        cancelButton = findViewById(R.id.update_cancel_button)

        findViewById<ImageButton>(R.id.update_back).setOnClickListener { finish() }
        findViewById<Button>(R.id.update_later_button).setOnClickListener { finish() }
        checkButton.setOnClickListener { check(force = true) }
        downloadButton.setOnClickListener { download() }
        installButton.setOnClickListener { install() }
        cancelButton.setOnClickListener {
            cancelFlag.set(true)
            setStatus(getString(R.string.update_status_cancelled), error = false)
        }

        installed = runCatching { repository.installedApp() }.getOrNull()
        renderInstalled()
        val initialSession = runCatching { managed.loadSession() }.getOrNull()
        session = initialSession
        if (initialSession == null) {
            standaloneText.visibility = View.VISIBLE
            checkButton.visibility = View.GONE
            downloadButton.visibility = View.GONE
            setStatus(getString(R.string.update_standalone_status), error = false)
            return
        }
        standaloneText.visibility = View.GONE
        val cached = repository.cachedState(initialSession)
        applyState(cached)
        executor.execute { repository.cleanup() }
        if (cached.update == null) {
            check(force = false)
        }
    }

    override fun onResume() {
        super.onResume()
        val current = runCatching { repository.installedApp() }.getOrNull() ?: return
        val previous = installed
        installed = current
        renderInstalled()
        val candidate = update
        if (candidate != null && current.versionCode >= candidate.versionCode) {
            downloadedFile?.delete()
            downloadedFile = null
            applyState(
                UpdateState(
                    phase = UpdatePhase.UP_TO_DATE,
                    installed = current,
                    message = getString(R.string.update_status_installed)
                )
            )
            session?.let {
                executor.execute {
                    repository.reportInstalled(
                        it, current, android.os.Build.VERSION.RELEASE.orEmpty(),
                        android.os.Build.VERSION.SDK_INT, "installed"
                    )
                }
            }
            return
        }
        if (leftForInstaller && previous?.versionCode == current.versionCode) {
            setStatus(getString(R.string.update_install_not_confirmed), error = false)
        }
        leftForInstaller = false
    }

    override fun onDestroy() {
        generation += 1
        cancelFlag.set(true)
        executor.shutdownNow()
        super.onDestroy()
    }

    private fun freshSession(expected: ManagedSession): ManagedSession =
        managed.sessionForUpdateCheck()
            ?.takeIf(expected::sameUpdateOrigin)
            ?: throw ManagedAuthException("unauthorized", "Sessão indisponível.")

    private fun isCurrentSession(expected: ManagedSession): Boolean =
        runCatching { managed.loadSession()?.let(expected::sameUpdateOrigin) == true }.getOrDefault(false)

    private fun check(force: Boolean) {
        if (busy) return
        val expected = session ?: return
        busy = true
        updateControls(UpdatePhase.CHECKING)
        setStatus(getString(R.string.update_status_checking), error = false)
        val requestGeneration = ++generation
        executor.execute {
            val result = runCatching {
                val active = freshSession(expected)
                active to repository.check(active, force)
            }
            handler.post {
                if (requestGeneration != generation || isFinishing || isDestroyed) return@post
                if (!isCurrentSession(expected)) {
                    finish()
                    return@post
                }
                busy = false
                result.onSuccess { (active, state) ->
                    session = active
                    applyState(state)
                }
                    .onFailure { error ->
                        val message = when (error) {
                            is UpdateUnsupportedException -> getString(R.string.update_status_unsupported)
                            is ManagedOfflineException -> getString(R.string.update_status_offline)
                            is ManagedAuthException -> getString(R.string.update_status_session)
                            else -> getString(
                                R.string.update_check_failed,
                                error.message ?: getString(R.string.update_status_error)
                            )
                        }
                        applyState(
                            UpdateState(
                                phase = when (error) {
                                    is UpdateUnsupportedException -> UpdatePhase.UNSUPPORTED
                                    is ManagedOfflineException -> UpdatePhase.ERROR
                                    is ManagedAuthException -> UpdatePhase.ERROR
                                    else -> UpdatePhase.ERROR
                                },
                                installed = installed,
                                message = message
                            )
                        )
                    }
            }
        }
    }

    private fun download() {
        val expected = session ?: return
        val candidate = update ?: return
        if (busy) return
        if (!state.compatible) {
            setStatus(getString(R.string.update_incompatible), error = true)
            return
        }
        busy = true
        cancelFlag.set(false)
        updateControls(UpdatePhase.DOWNLOADING)
        progress.visibility = View.VISIBLE
        percentText.visibility = View.VISIBLE
        progress.progress = 0
        progress.isIndeterminate = false
        setStatus(getString(R.string.update_status_downloading), error = false)
        val requestGeneration = ++generation
        executor.execute {
            val result = runCatching {
                val active = freshSession(expected)
                active to repository.download(active, candidate, { downloaded, total ->
                    handler.post {
                        if (requestGeneration != generation || isFinishing || isDestroyed) return@post
                        val percent = if (total > 0) ((downloaded * 100) / total).toInt() else 0
                        progress.progress = percent.coerceIn(0, 100)
                        percentText.text = getString(R.string.update_progress_percent, percent)
                    }
                }, { cancelFlag.get() })
            }
            handler.post {
                if (requestGeneration != generation || isFinishing || isDestroyed) return@post
                if (!isCurrentSession(expected)) {
                    finish()
                    return@post
                }
                busy = false
                progress.visibility = View.GONE
                percentText.visibility = View.GONE
                result.onSuccess { (active, downloaded) ->
                    session = active
                    downloadedFile = downloaded.file
                    applyState(
                        UpdateState(
                            phase = UpdatePhase.READY,
                            installed = installed,
                            update = candidate,
                            compatible = true,
                            message = getString(R.string.update_status_ready)
                        )
                    )
                }.onFailure { error ->
                    val message = when (error) {
                        is UpdateCancelledException -> getString(R.string.update_status_cancelled)
                        is UpdateVerificationException -> getString(
                            R.string.update_verification_failed,
                            error.message ?: getString(R.string.update_status_error)
                        )
                        is ManagedOfflineException -> getString(R.string.update_status_offline)
                        is ManagedAuthException -> getString(R.string.update_status_session)
                        is UpdateUnavailableException -> error.message ?: getString(R.string.update_status_error)
                        else -> getString(
                            R.string.update_download_failed,
                            error.message ?: getString(R.string.update_status_error)
                        )
                    }
                    applyState(
                        UpdateState(
                            phase = UpdatePhase.AVAILABLE,
                            installed = installed,
                            update = candidate,
                            compatible = true,
                            message = message
                        )
                    )
                }
            }
        }
    }

    private fun install() {
        val expected = session ?: return
        val candidate = update ?: return
        val file = downloadedFile ?: return
        if (busy) return
        busy = true
        updateControls(UpdatePhase.CHECKING)
        setStatus(getString(R.string.update_status_checking), error = false)
        val requestGeneration = ++generation
        executor.execute {
            val result = runCatching {
                val active = freshSession(expected)
                repository.revalidate(active, candidate)
                repository.verifyReady(file, candidate)
                active
            }
            handler.post {
                if (requestGeneration != generation || isFinishing || isDestroyed) return@post
                if (!isCurrentSession(expected)) {
                    finish()
                    return@post
                }
                busy = false
                result.onFailure { error ->
                    val removeFile = error is UpdateVerificationException || error is UpdateUnavailableException
                    if (removeFile) {
                        downloadedFile?.delete()
                        downloadedFile = null
                    }
                    val message = when (error) {
                        is UpdateVerificationException -> getString(
                            R.string.update_verification_failed,
                            error.message ?: getString(R.string.update_status_error)
                        )
                        is UpdateUnavailableException -> error.message ?: getString(R.string.update_status_error)
                        is ManagedAuthException -> getString(R.string.update_status_session)
                        is ManagedOfflineException -> getString(R.string.update_status_offline)
                        else -> getString(
                            R.string.update_install_failed,
                            error.message ?: getString(R.string.update_status_error)
                        )
                    }
                    applyState(
                        UpdateState(
                            phase = if (removeFile) UpdatePhase.AVAILABLE else UpdatePhase.READY,
                            installed = installed,
                            update = candidate,
                            compatible = true,
                            message = message
                        )
                    )
                }
                if (result.isSuccess) {
                    session = result.getOrNull() ?: session
                    if (!UpdateInstaller.canRequestPackageInstalls(this)) {
                        setStatus(getString(R.string.update_permission_required), error = true)
                        UpdateInstaller.openInstallPermission(this)
                        applyState(
                            UpdateState(
                                phase = UpdatePhase.READY,
                                installed = installed,
                                update = candidate,
                                compatible = true,
                                message = getString(R.string.update_permission_required)
                            )
                        )
                        return@post
                    }
                    if (UpdateInstaller.requestInstall(this, file)) {
                        leftForInstaller = true
                        applyState(
                            UpdateState(
                                phase = UpdatePhase.INSTALL_REQUESTED,
                                installed = installed,
                                update = candidate,
                                compatible = true,
                                message = getString(R.string.update_status_install_requested)
                            )
                        )
                    } else {
                        setStatus(getString(R.string.update_installer_unavailable), error = true)
                        applyState(
                            UpdateState(
                                phase = UpdatePhase.READY,
                                installed = installed,
                                update = candidate,
                                compatible = true,
                                message = getString(R.string.update_installer_unavailable)
                            )
                        )
                    }
                }
            }
        }
    }

    private fun applyState(next: UpdateState) {
        state = next
        installed = next.installed ?: installed
        update = next.update
        renderInstalled()
        when (next.phase) {
            UpdatePhase.AVAILABLE -> {
                updateCard.visibility = View.VISIBLE
                versionText.text = getString(
                    R.string.update_version_format,
                    next.update?.versionName.orEmpty(),
                    next.update?.versionCode ?: 0L
                )
                sizeText.text = getString(
                    R.string.update_size,
                    formatBytes(next.update?.sizeBytes ?: 0L),
                    next.update?.minSdk ?: 0
                )
                notesText.text = next.update?.releaseNotes?.takeIf { it.isNotBlank() }
                    ?: getString(R.string.update_notes_empty)
            }
            UpdatePhase.READY, UpdatePhase.INSTALL_REQUESTED -> {
                updateCard.visibility = View.VISIBLE
            }
            UpdatePhase.UP_TO_DATE -> updateCard.visibility = View.GONE
            else -> Unit
        }
        setStatus(next.message.ifBlank { getString(R.string.update_status_idle) }, error = false)
        updateControls(next.phase)
    }

    private fun renderInstalled() {
        val current = installed
        installedText.text = if (current == null) {
            "—"
        } else {
            getString(R.string.update_version_format, current.versionName, current.versionCode)
        }
        channelText.text = getString(R.string.update_channel_default)
    }

    private fun updateControls(phase: UpdatePhase) {
        checkButton.isEnabled = !busy && phase != UpdatePhase.DOWNLOADING
        val candidate = update
        downloadButton.visibility = if (phase == UpdatePhase.AVAILABLE && candidate != null && state.compatible) View.VISIBLE else View.GONE
        installButton.visibility = if (phase == UpdatePhase.READY || phase == UpdatePhase.INSTALL_REQUESTED) View.VISIBLE else View.GONE
        cancelButton.visibility = if (phase == UpdatePhase.DOWNLOADING) View.VISIBLE else View.GONE
        progress.visibility = if (phase == UpdatePhase.DOWNLOADING) View.VISIBLE else View.GONE
        percentText.visibility = if (phase == UpdatePhase.DOWNLOADING) View.VISIBLE else View.GONE
    }

    private fun setStatus(message: String, error: Boolean) {
        statusText.text = message
        statusText.setTextColor(getColor(if (error) R.color.hp_error else R.color.hp_muted))
    }

    private fun formatBytes(value: Long): String {
        val mib = 1024.0 * 1024.0
        return if (value >= 1024 * 1024) {
            String.format(java.util.Locale.getDefault(), "%.1f MiB", value / mib)
        } else {
            getString(R.string.update_size_bytes, value)
        }
    }
}
