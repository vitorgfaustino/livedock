package app.livedock.android

import android.annotation.SuppressLint
import android.content.Context
import android.media.MediaCodecInfo
import android.media.MediaCodecList
import android.os.Bundle
import android.os.Handler
import android.os.Looper
import android.os.SystemClock
import android.text.method.ScrollingMovementMethod
import android.util.Log
import android.view.GestureDetector
import android.view.MotionEvent
import android.view.SurfaceView
import android.view.View
import android.view.WindowManager
import android.view.inputmethod.EditorInfo
import android.view.inputmethod.InputMethodManager
import android.widget.Button
import android.widget.EditText
import android.widget.ImageButton
import android.widget.PopupMenu
import android.widget.ScrollView
import android.widget.SeekBar
import android.widget.TextView
import androidx.appcompat.app.AppCompatActivity
import androidx.appcompat.widget.SwitchCompat
import androidx.core.view.WindowCompat
import androidx.core.view.WindowInsetsCompat
import androidx.core.view.WindowInsetsControllerCompat
import androidx.core.widget.doAfterTextChanged
import androidx.media3.common.C
import androidx.media3.common.Format
import androidx.media3.common.PlaybackException
import androidx.media3.common.Player
import androidx.media3.common.util.UnstableApi
import androidx.media3.exoplayer.DecoderCounters
import androidx.media3.exoplayer.DecoderReuseEvaluation
import androidx.media3.exoplayer.ExoPlayer
import androidx.media3.exoplayer.analytics.AnalyticsListener
import app.livedock.android.managed.ManagedAuthException
import app.livedock.android.managed.ManagedAuthPolicy
import app.livedock.android.managed.ManagedException
import app.livedock.android.managed.ManagedOfflineException
import app.livedock.android.managed.ManagedPlaybackRemovedException
import app.livedock.android.managed.ManagedRepository
import app.livedock.android.managed.ManagedStream
import app.livedock.android.standalone.SourceConnection
import app.livedock.android.standalone.SourceRole
import app.livedock.android.standalone.StandaloneRepository
import app.livedock.android.standalone.VideoSource
import java.text.SimpleDateFormat
import java.util.Date
import java.util.Locale
import java.util.UUID
import java.util.concurrent.Executors

@UnstableApi
class MainActivity : AppCompatActivity() {

    companion object {
        private const val TAG = "LiveDockApp"
        private const val APP_VERSION = "0.1.0-beta.1"
        const val EXTRA_CAMERA_ID = "camera_id"
        const val EXTRA_SOURCE_ID = "source_id"
        const val EXTRA_MANAGED_CAMERA_ID = "managed_camera_id"
        private const val MANAGED_SYNC_INTERVAL_MS = 60_000L
        // Mantido por compatibilidade: renomear perderia as configurações locais
        // de instalações existentes. Só mudar junto com a troca do applicationId.
        private const val PREFS = "livedock"
        private const val KEY_URL = "last_url_sanitized"
        private const val KEY_TCP = "tcp"
        private const val KEY_AUDIO_VOLUME = "audio_volume"
        private const val KEY_INDIVIDUAL_STATS = "individual_show_stats"
        private const val MENU_RECONNECT = 1
        private const val MENU_STOP = 2
        private const val MENU_STATS = 3
        private const val MENU_VOLUME = 4
        private const val MENU_ABOUT = 5
        private val VIDEO_MIME_TYPES = setOf(
            "video/avc",
            "video/hevc",
            "video/x-motion-jpeg"
        )
    }

    private lateinit var urlInput: EditText
    private lateinit var usernameInput: EditText
    private lateinit var passwordInput: EditText
    private lateinit var tcpSwitch: SwitchCompat
    private lateinit var connectButton: Button
    private lateinit var disconnectButton: Button
    private lateinit var codecsButton: Button
    private lateinit var clearLogButton: Button
    private lateinit var multiButton: Button
    private lateinit var statusText: TextView
    private lateinit var statsText: TextView
    private lateinit var logText: TextView
    private lateinit var logScroll: ScrollView
    private lateinit var surfaceView: SurfaceView
    private lateinit var catalogBar: View
    private lateinit var catalogTitle: TextView
    private lateinit var catalogStatusText: TextView
    private lateinit var audioButton: Button
    private lateinit var audioVolume: SeekBar
    private lateinit var catalogAudioButton: ImageButton
    private lateinit var catalogProfileButton: TextView
    private lateinit var catalogStatusDot: View
    private lateinit var catalogStatsText: TextView
    private lateinit var catalogMenuButton: ImageButton
    private var showStats = false
    private var audioVolumeValue = 0.7f
    private var hasAudio = false
    private var lastCodecs: String? = null
    private var lastVideoMime: String? = null

    private val handler = Handler(Looper.getMainLooper())
    private val dateFormat = SimpleDateFormat("HH:mm:ss", Locale.US)
    private val prefs by lazy { getSharedPreferences(PREFS, Context.MODE_PRIVATE) }
    private val catalogExecutor = Executors.newSingleThreadExecutor()
    private lateinit var credStore: CredentialStore
    private var catalogMode = false
    private var catalogLoadGeneration = 0

    private class CameraPlayback(
        val name: String,
        val sessions: Map<StreamProfile, RtspSession>
    ) {
        fun availableProfiles(): Set<StreamProfile> = sessions.keys
        fun session(profile: StreamProfile?): RtspSession? = profile?.let { sessions[it] }
    }

    private var managedMode = false
    private var managedCameraId: String? = null
    private var managedSyncInFlight = false
    private var managedRefreshUsed = false

    private var player: ExoPlayer? = null
    private var playerListener: Player.Listener? = null
    private var analyticsListener: AnalyticsListener? = null
    private var reconnectRunnable: Runnable? = null
    private var statsRunnable: Runnable? = null
    private var watchdogRunnable: Runnable? = null

    private var userStopped = true
    private var terminal = false
    private var playback: CameraPlayback? = null
    private var profilePolicy: PlaybackProfilePolicy? = null
    private var currentProfile: StreamProfile? = null
    private val callbackGate = CallbackGate()

    private var currentTcp = true
    private var isForeground = true
    private var pausedForLifecycle = false
    private var reconnectInProgress = false
    private var transitionPending = false
    private var connectStartedAtMs = 0L
    private var watchdogRenderedCount = 0
    private var lastFrameProgressAtMs = 0L
    private var watchdogBufferingSinceMs = 0L
    private var stableSinceMs = 0L
    private val reconnectBackoff = ReconnectBackoff()
    private var connectStartMs = 0L
    private var connectLatencyMs = -1L
    private var decoderName: String? = null
    private var videoWidth = 0
    private var videoHeight = 0
    private var declaredFps = 0f
    private var decoderKind = "?"
    private var videoCounters: DecoderCounters? = null
    private var renderedTotal = 0L
    private var droppedTotal = 0L
    private var lastRenderedCount = 0
    private var lastCounterSampleMs = 0L
    private var effectiveFps = 0.0
    private var averageFps = 0.0
    private var firstFrameMs = -1L
    private var firstFrameAtMs = 0L
    private var bufferingCount = 0
    private var bufferingMs = 0L
    private var bufferingStartMs = 0L
    private var isBuffering = false
    private var reconnectCount = 0
    private var errorCount = 0
    private var lastStatsLogMs = 0L
    private var lastError: String? = null
    private var codecInfoByName: Map<String, MediaCodecInfo> = emptyMap()

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        window.addFlags(WindowManager.LayoutParams.FLAG_SECURE)
        WindowCompat.setDecorFitsSystemWindows(window, false)
        setContentView(R.layout.activity_main)

        val debuggable = (applicationInfo.flags and android.content.pm.ApplicationInfo.FLAG_DEBUGGABLE) != 0
        androidx.media3.common.util.Log.setLogLevel(
            if (debuggable) androidx.media3.common.util.Log.LOG_LEVEL_ALL
            else androidx.media3.common.util.Log.LOG_LEVEL_OFF
        )
        androidx.media3.common.util.Log.setLogStackTraces(debuggable)
        credStore = CredentialStore(this)
        showStats = prefs.getBoolean(KEY_INDIVIDUAL_STATS, false)
        bindViews()
        setupCatalogTap()
        hideSystemUi()
        startStatsLoop()
        startWatchdog()

        catalogMode = intent.hasExtra(EXTRA_CAMERA_ID)
        managedMode = intent.hasExtra(EXTRA_MANAGED_CAMERA_ID)
        managedCameraId = intent.getStringExtra(EXTRA_MANAGED_CAMERA_ID)
        if (catalogMode || managedMode) {
            // The screen was opened to play; an explicit stop or a confirmed
            // revocation sets this back to true before any reload can apply.
            userStopped = false
            enumerateCodecs(log = false)
            prepareCatalogMode()
            if (managedMode) {
                startManagedSyncLoop()
                loadManagedPlayback()
            } else {
                loadCatalogPlayback()
            }
        } else {
            restorePreferences()
            wireUi()
            appendLog("LiveDock APP $APP_VERSION")
            appendLog("Áudio desativado por padrão.")
            if (credStore.hasLegacyRecord()) {
                appendLog("Credencial anterior preservada. Configure a credencial de cada origem.")
            }
            enumerateCodecs(log = true)
        }
        setupAudioControls()
    }

    @SuppressLint("ClickableViewAccessibility")
    private fun setupCatalogTap() {
        val detector = GestureDetector(this, object : GestureDetector.SimpleOnGestureListener() {
            override fun onDown(event: MotionEvent): Boolean = true

            override fun onSingleTapConfirmed(event: MotionEvent): Boolean {
                surfaceView.performClick()
                return true
            }
        })
        surfaceView.isClickable = true
        surfaceView.setOnClickListener { toggleCatalogChrome() }
        surfaceView.setOnTouchListener { _, event ->
            detector.onTouchEvent(event)
            true
        }
    }

    private fun toggleCatalogChrome() {
        val visible = catalogBar.visibility == View.VISIBLE
        catalogBar.visibility = if (visible) View.GONE else View.VISIBLE
        catalogStatusText.visibility = catalogBar.visibility
        if (::catalogStatsText.isInitialized) {
            catalogStatsText.visibility = if (!visible && showStats) {
                View.VISIBLE
            } else {
                View.GONE
            }
        }
    }

    private fun prepareCatalogMode() {
        findViewById<View>(R.id.control_panel).visibility = View.GONE
        findViewById<View>(R.id.log_scroll).visibility = View.GONE
        catalogBar.visibility = View.VISIBLE
        catalogStatsText.visibility = if (showStats) View.VISIBLE else View.GONE
        statusText.text = getString(R.string.catalog_loading_camera)
        findViewById<ImageButton>(R.id.catalog_back_button).setOnClickListener { finish() }
        catalogMenuButton.setOnClickListener { showCatalogMenu() }
        catalogProfileButton.setOnClickListener {
            val policy = profilePolicy ?: return@setOnClickListener
            val current = policy.effective ?: return@setOnClickListener
            val next = policy.other(current) ?: return@setOnClickListener
            handleDecision(policy.requestManual(next))
        }
    }

    private fun showCatalogMenu() {
        val popup = PopupMenu(this, catalogMenuButton)
        popup.menu.add(0, MENU_RECONNECT, 0, R.string.multi_reconnect)
        popup.menu.add(0, MENU_STOP, 1, R.string.disconnect)
        popup.menu.add(0, MENU_STATS, 2, R.string.grid_stats).apply {
            isCheckable = true
            isChecked = showStats
        }
        popup.menu.add(0, MENU_VOLUME, 3, R.string.audio_volume)
        popup.menu.add(0, MENU_ABOUT, 4, R.string.about_title)
        popup.setOnMenuItemClickListener { item ->
            when (item.itemId) {
                MENU_RECONNECT -> reconnectCurrent()
                MENU_STOP -> stopPlayback(userInitiated = true)
                MENU_STATS -> toggleIndividualStats()
                MENU_VOLUME -> showVolumeDialog()
                MENU_ABOUT -> AboutDialog.show(this)
            }
            true
        }
        popup.show()
    }

    private fun toggleIndividualStats() {
        showStats = !showStats
        prefs.edit().putBoolean(KEY_INDIVIDUAL_STATS, showStats).apply()
        catalogStatsText.visibility = if (showStats) View.VISIBLE else View.GONE
        if (showStats) updateStats() else catalogStatsText.text = ""
    }

    private fun reconnectCurrent() {
        terminal = false
        userStopped = false
        managedRefreshUsed = false
        when {
            managedMode -> loadManagedPlayback()
            catalogMode -> loadCatalogPlayback()
            playback != null -> startLoadedPlayback(playback!!)
            else -> loadCatalogPlayback()
        }
    }

    private fun loadManagedPlayback() {
        val cameraId = managedCameraId
        if (cameraId.isNullOrBlank()) {
            status(getString(R.string.managed_missing_camera), error = true)
            return
        }
        val generation = ++catalogLoadGeneration
        status(getString(R.string.catalog_loading_camera))
        catalogExecutor.execute {
            val loaded = runCatching {
                val repository = ManagedRepository(this)
                val snapshot = repository.syncOrCached()
                val camera = snapshot.catalog.cameras.firstOrNull { it.id == cameraId && it.enabled }
                    ?: throw ManagedPlaybackRemovedException(getString(R.string.managed_playback_removed))
                val credentials = RtspCredentials(
                    snapshot.session.playbackUsername,
                    snapshot.session.playbackPassword
                )
                fun sessionFor(stream: ManagedStream?): RtspSession? {
                    if (stream == null) return null
                    val parsed = runCatching { RtspEndpoint.parse(stream.endpoint) }.getOrNull()
                        ?: return null
                    if (parsed.endpoint.scheme != "rtsp" || parsed.credentials != null) return null
                    return RtspSession(parsed.endpoint, credentials)
                }
                val main = sessionFor(camera.main)
                val sub = sessionFor(camera.sub)
                val legacy = if (camera.main == null && camera.sub == null) {
                    sessionFor(ManagedStream(camera.path, camera.endpoint))
                } else {
                    null
                }
                val sessions = profileSessions(main ?: legacy, sub)
                if (sessions.isEmpty()) {
                    throw ManagedPlaybackRemovedException(getString(R.string.managed_missing_camera))
                }
                CameraPlayback(camera.name, sessions)
            }
            handler.post {
                if (generation != catalogLoadGeneration || isFinishing || isDestroyed) return@post
                if (!isForeground || userStopped) return@post
                loaded.onSuccess { startLoadedPlayback(it) }
                    .onFailure { error ->
                        if ((error is ManagedAuthException &&
                                ManagedAuthPolicy.sessionLost(error.code)) ||
                            error is ManagedPlaybackRemovedException
                        ) {
                            stopPlayback(userInitiated = true)
                        }
                        status(managedMessage(error), error = true)
                    }
            }
        }
    }

    private fun profileSessions(
        main: RtspSession?,
        sub: RtspSession?
    ): Map<StreamProfile, RtspSession> {
        val sessions = linkedMapOf<StreamProfile, RtspSession>()
        if (main != null) sessions[StreamProfile.MAIN] = main
        if (sub != null && (main == null || !sub.sameSource(main))) {
            sessions[StreamProfile.SUB] = sub
        }
        return sessions
    }

    private fun startManagedSyncLoop() {
        val runnable = object : Runnable {
            override fun run() {
                checkManagedAccess()
                handler.postDelayed(this, MANAGED_SYNC_INTERVAL_MS)
            }
        }
        handler.postDelayed(runnable, MANAGED_SYNC_INTERVAL_MS)
    }

    private fun checkManagedAccess() {
        if (!managedMode || !isForeground || userStopped || playback == null ||
            managedSyncInFlight
        ) {
            return
        }
        val cameraId = managedCameraId ?: return
        managedSyncInFlight = true
        catalogExecutor.execute {
            val outcome = runCatching {
                val snapshot = ManagedRepository(this).sync()
                snapshot.catalog.cameras.firstOrNull { it.id == cameraId && it.enabled }
            }
            handler.post {
                managedSyncInFlight = false
                if (isFinishing || isDestroyed) return@post
                outcome.onSuccess { camera ->
                    if (camera == null) {
                        stopPlayback(userInitiated = true)
                        status(getString(R.string.managed_playback_removed), error = true)
                    }
                }.onFailure { error ->
                    if (error is ManagedAuthException) {
                        if (ManagedAuthPolicy.sessionLost(error.code)) {
                            stopPlayback(userInitiated = true)
                        }
                        status(managedMessage(error), error = true)
                    }
                    // A transient outage does not stop the authorized RTSP session.
                }
            }
        }
    }

    private fun managedMessage(error: Throwable): String = when (error) {
        is ManagedAuthException -> when (error.code) {
            "device_revoked" -> getString(R.string.managed_revoked)
            "refresh_expired", "invalid_refresh", "invalid_token", "unauthorized" ->
                getString(R.string.managed_session_expired)
            "invalid_credentials" -> getString(R.string.managed_invalid_credentials)
            "https_required" -> getString(R.string.managed_https_required)
            else -> error.message ?: getString(R.string.managed_sync_failed)
        }
        is ManagedOfflineException -> getString(R.string.managed_offline_cached)
        is ManagedException -> error.message ?: getString(R.string.managed_sync_failed)
        else -> getString(R.string.managed_sync_failed)
    }

    private fun loadCatalogPlayback() {
        val cameraId = intent.getStringExtra(EXTRA_CAMERA_ID)?.let {
            runCatching { UUID.fromString(it) }.getOrNull()
        }
        if (cameraId == null) {
            status("Câmera inválida", error = true)
            return
        }

        val generation = ++catalogLoadGeneration
        status("Carregando câmera…")
        catalogExecutor.execute {
            val loaded = runCatching {
                StandaloneRepository(this).use { repo ->
                    val camera = repo.cameras().firstOrNull { it.id == cameraId }
                        ?: return@use null
                    val sources = repo.sources(cameraId)
                    fun resolve(source: VideoSource?): RtspSession? {
                        if (source == null || !source.enabled) return null
                        val connection = repo.resolveSource(source.id)
                        return (connection as? SourceConnection.Ready)?.let {
                            RtspSession(it.endpoint, it.credentials)
                        }
                    }
                    val mainSource = sources.firstOrNull { it.role == SourceRole.MAIN }
                        ?: sources.firstOrNull { it.role == SourceRole.SINGLE }
                    val subSource = sources.firstOrNull { it.role == SourceRole.SUB }
                    val main = resolve(mainSource)
                    val sub = resolve(subSource)
                    val sessions = profileSessions(main, sub)
                    if (sessions.isEmpty()) {
                        return@use CatalogLoadFailure(catalogFailure(sources, repo))
                    }
                    CameraPlayback(camera.name, sessions)
                }
            }
            handler.post {
                if (generation != catalogLoadGeneration || isFinishing || isDestroyed) return@post
                if (!isForeground || userStopped) return@post
                loaded.onSuccess { result ->
                    when (result) {
                        null -> status("Câmera não encontrada", error = true)
                        is CatalogLoadFailure -> status(result.message, error = true)
                        is CameraPlayback -> startLoadedPlayback(result)
                    }
                }.onFailure {
                    status("Não foi possível carregar a câmera", error = true)
                }
            }
        }
    }

    private class CatalogLoadFailure(val message: String)

    private fun catalogFailure(
        sources: List<VideoSource>,
        repo: StandaloneRepository
    ): String {
        if (sources.isEmpty()) return "Origem não encontrada"
        if (sources.none { it.enabled }) return "Origem desabilitada"
        if (sources.any {
                it.enabled && repo.resolveSource(it.id) is SourceConnection.UnsupportedTransport
            }
        ) {
            return "RTSPS indisponível. Nenhum downgrade foi aplicado."
        }
        return "Endpoint ou credencial indisponível"
    }

    private fun startLoadedPlayback(loaded: CameraPlayback) {
        playback = loaded
        catalogTitle.text = loaded.name
        userStopped = false
        terminal = false
        pausedForLifecycle = false
        val policy = PlaybackProfilePolicy(PlaybackMode.INDIVIDUAL, loaded.availableProfiles())
        profilePolicy = policy
        val decision = policy.start()
        appendLog(
            "Perfis disponíveis: ${loaded.availableProfiles().joinToString { profileLabel(it) }}."
        )
        handleDecision(decision, resetBackoff = true)
    }

    private fun startCatalogPlayback(connection: SourceConnection.Ready) {
        val sessions = profileSessions(
            RtspSession(connection.endpoint, connection.credentials),
            null
        )
        startLoadedPlayback(CameraPlayback("", sessions))
    }

    private fun bindViews() {
        urlInput = findViewById(R.id.url_input)
        usernameInput = findViewById(R.id.username_input)
        passwordInput = findViewById(R.id.password_input)
        tcpSwitch = findViewById(R.id.tcp_switch)
        connectButton = findViewById(R.id.connect_button)
        disconnectButton = findViewById(R.id.disconnect_button)
        codecsButton = findViewById(R.id.codecs_button)
        clearLogButton = findViewById(R.id.clear_log_button)
        multiButton = findViewById(R.id.multi_button)
        statusText = findViewById(R.id.status_text)
        statsText = findViewById(R.id.stats_text)
        logText = findViewById(R.id.log_text)
        logScroll = findViewById(R.id.log_scroll)
        surfaceView = findViewById(R.id.video_surface)
        catalogBar = findViewById(R.id.catalog_bar)
        catalogTitle = findViewById(R.id.catalog_title)
        catalogStatusText = findViewById(R.id.catalog_status_text)
        audioButton = findViewById(R.id.audio_button)
        audioVolume = findViewById(R.id.audio_volume)
        catalogAudioButton = findViewById(R.id.catalog_audio_button)
        catalogProfileButton = findViewById(R.id.catalog_profile_button)
        catalogStatusDot = findViewById(R.id.catalog_status_dot)
        catalogStatsText = findViewById(R.id.catalog_stats_text)
        catalogMenuButton = findViewById(R.id.catalog_menu_button)
        logText.movementMethod = ScrollingMovementMethod()
    }

    private fun wireUi() {
        urlInput.doAfterTextChanged { clearCredentialInputs() }
        findViewById<Button>(R.id.forget_credentials_button).setOnClickListener {
            val endpoint = parseInput()?.endpoint ?: return@setOnClickListener
            stopPlayback(userInitiated = true)
            if (credStore.remove(endpoint)) {
                status("Credencial da origem removida")
            } else {
                status("Falha ao remover a credencial da origem", error = true)
            }
        }
        connectButton.setOnClickListener { startPlayback() }
        disconnectButton.setOnClickListener { stopPlayback(userInitiated = true) }
        codecsButton.setOnClickListener { enumerateCodecs(log = true) }
        clearLogButton.setOnClickListener { logText.text = "" }
        multiButton.setOnClickListener {
            startActivity(android.content.Intent(this, MultiActivity::class.java))
        }
        urlInput.setOnEditorActionListener { _, actionId, _ ->
            if (actionId == EditorInfo.IME_ACTION_DONE) {
                startPlayback()
                true
            } else {
                false
            }
        }
    }

    private fun startPlayback() {
        val input = parseInput() ?: return
        val endpoint = input.endpoint
        val explicit = try {
            input.credentials ?: credentialsFromFields()
        } catch (_: RtspInputException) {
            status("Credencial inválida ou incompatível com o player", error = true)
            return
        }
        clearCredentialInputs()
        if (input.credentials != null) urlInput.setText(endpoint.url)

        val credentials = if (explicit != null) {
            if (!credStore.save(endpoint, explicit)) {
                stopPlayback(userInitiated = true)
                status("Falha ao salvar a credencial desta origem", error = true)
                return
            }
            explicit
        } else when (val record = credStore.load(endpoint)) {
            CredentialRead.Missing -> null
            CredentialRead.Unavailable -> {
                stopPlayback(userInitiated = true)
                status("Credencial indisponível. Configure a origem novamente.", error = true)
                return
            }
            is CredentialRead.Found -> record.credentials
        }

        currentTcp = tcpSwitch.isChecked
        savePreferences(endpoint, currentTcp)
        hideKeyboard()
        startCatalogPlayback(SourceConnection.Ready(endpoint, credentials))
        appendLog("Conexão manual em ${if (currentTcp) "TCP" else "UDP"}.")
    }

    private fun resetConnectionMetrics() {
        connectStartedAtMs = 0L
        watchdogRenderedCount = 0
        lastFrameProgressAtMs = 0L
        watchdogBufferingSinceMs = 0L
        stableSinceMs = 0L
        connectLatencyMs = -1L
        decoderName = null
        decoderKind = "?"
        videoWidth = 0
        videoHeight = 0
        declaredFps = 0f
        renderedTotal = 0L
        droppedTotal = 0L
        effectiveFps = 0.0
        averageFps = 0.0
        firstFrameMs = -1L
        firstFrameAtMs = 0L
        bufferingCount = 0
        bufferingMs = 0L
        bufferingStartMs = 0L
        isBuffering = false
        lastStatsLogMs = 0L
        lastError = null
        lastCodecs = null
        lastVideoMime = null
        hasAudio = false
        videoCounters = null
        lastRenderedCount = 0
        lastCounterSampleMs = 0L
    }

    private fun startProfile(
        profile: StreamProfile,
        reason: String,
        resetBackoff: Boolean
    ) {
        val session = playback?.session(profile)
        if (session == null) {
            stopTerminal("Perfil ${profileLabel(profile)} indisponível.")
            return
        }
        releasePlayer()
        if (resetBackoff) reconnectBackoff.reset()
        resetConnectionMetrics()
        currentProfile = profile
        updateProfileUi()
        connectStartedAtMs = SystemClock.elapsedRealtime()
        lastFrameProgressAtMs = connectStartedAtMs
        connectStartMs = connectStartedAtMs
        reconnectInProgress = false
        terminal = false
        status("Conectando…")
        appendLog("Conectando ${profileLabel(profile)}, TCP=$currentTcp, motivo=$reason")

        val token = callbackGate.next()
        val listener = createPlayerListener(token)
        val analytics = createAnalyticsListener(token)
        playerListener = listener
        analyticsListener = analytics
        try {
            val newPlayer = ExoPlayer.Builder(this).build()
            player = newPlayer
            newPlayer.setVideoSurfaceView(surfaceView)
            newPlayer.volume = 0f
            newPlayer.addListener(listener)
            newPlayer.addAnalyticsListener(analytics)
            newPlayer.setMediaSource(session.mediaSource(currentTcp))
            newPlayer.prepare()
            newPlayer.playWhenReady = true
        } catch (t: Throwable) {
            lastError = t.javaClass.simpleName
            appendLog("Falha ao criar player: ${t.javaClass.simpleName}")
            val decision = profilePolicy?.onFailure(
                PlaybackFailure.TRANSIENT,
                SystemClock.elapsedRealtime(),
                "Falha ao criar player"
            )
            if (decision != null) handleDecision(decision) else stopTerminal("Falha ao criar player")
        }
    }

    private fun stopPlayback(userInitiated: Boolean) {
        if (userInitiated) {
            userStopped = true
            terminal = false
            pausedForLifecycle = false
            playback = null
            profilePolicy = null
            currentProfile = null
            transitionPending = false
            clearCredentialInputs()
        }
        reconnectRunnable?.let { handler.removeCallbacks(it) }
        reconnectRunnable = null
        reconnectInProgress = false
        watchdogBufferingSinceMs = 0L
        stableSinceMs = 0L
        lastFrameProgressAtMs = 0L
        releasePlayer()
        status("Parado")
        appendLog("Reprodução interrompida; player liberado.")
        updateStats()
        updateAudioUi()
    }

    private fun stopTerminal(message: String) {
        terminal = true
        userStopped = true
        transitionPending = false
        reconnectRunnable?.let { handler.removeCallbacks(it) }
        reconnectRunnable = null
        reconnectInProgress = false
        watchdogBufferingSinceMs = 0L
        stableSinceMs = 0L
        releasePlayer()
        status(message, error = true)
        appendLog(message)
        updateAudioUi()
    }

    private fun releasePlayer() {
        if (videoCounters != null) logStats("release")
        reconnectRunnable?.let { handler.removeCallbacks(it) }
        reconnectRunnable = null
        callbackGate.invalidate()
        player?.let { p ->
            playerListener?.let { runCatching { p.removeListener(it) } }
            analyticsListener?.let { runCatching { p.removeAnalyticsListener(it) } }
            runCatching { p.clearVideoSurfaceView(surfaceView) }
            runCatching { p.release() }
        }
        player = null
        playerListener = null
        analyticsListener = null
        videoCounters = null
        hasAudio = false
        updateAudioUi()
        window.clearFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON)
    }

    private fun handleDecision(decision: PlaybackDecision, resetBackoff: Boolean = false) {
        decision.message?.let { appendLog(it) }
        when (decision.action) {
            PlaybackAction.START,
            PlaybackAction.RESTART,
            PlaybackAction.FALLBACK -> {
                val target = decision.target ?: return
                startProfile(
                    target,
                    decision.reason,
                    resetBackoff = resetBackoff || decision.action == PlaybackAction.START
                )
                decision.message?.let { status(it) }
            }

            PlaybackAction.RETRY -> {
                val target = decision.target ?: return
                scheduleReconnect(decision.reason, target, decision.message)
            }

            PlaybackAction.KEEP -> {
                applyAudioVolume()
                updateAudioUi()
                decision.message?.let { status(it) }
            }

            PlaybackAction.STOP -> stopTerminal(
                decision.message ?: "Reprodução encerrada"
            )
        }
    }

    private fun scheduleReconnect(
        reason: String,
        target: StreamProfile,
        message: String?
    ) {
        if (userStopped || terminal || !isForeground) return
        if (reconnectInProgress || reconnectRunnable != null) return
        reconnectInProgress = true

        val delayMs = reconnectBackoff.nextDelayMs()
        reconnectCount += 1
        val delaySeconds = delayMs / 1000

        releasePlayer()
        status("${message ?: "Reconectando"} em ${delaySeconds}s…")
        appendLog("Reconexão ${reconnectBackoff.attempts} em ${delaySeconds}s ($reason)")

        val runnable = Runnable {
            reconnectRunnable = null
            reconnectInProgress = false
            if (!userStopped && !terminal && isForeground &&
                profilePolicy?.effective == target
            ) {
                startProfile(target, "reconexão ${reconnectBackoff.attempts}", resetBackoff = false)
            }
        }
        reconnectRunnable = runnable
        handler.postDelayed(runnable, delayMs)
    }

    private fun setupAudioControls() {
        audioVolumeValue = prefs.getFloat(KEY_AUDIO_VOLUME, 0.7f).coerceIn(0f, 1f)
        audioVolume.progress = (audioVolumeValue * 100).toInt()
        audioVolume.setOnSeekBarChangeListener(object : SeekBar.OnSeekBarChangeListener {
            override fun onProgressChanged(seekBar: SeekBar?, progress: Int, fromUser: Boolean) {
                if (!fromUser) return
                audioVolumeValue = progress.coerceIn(0, 100) / 100f
                prefs.edit().putFloat(KEY_AUDIO_VOLUME, audioVolumeValue).apply()
                applyAudioVolume()
            }
            override fun onStartTrackingTouch(seekBar: SeekBar?) = Unit
            override fun onStopTrackingTouch(seekBar: SeekBar?) = Unit
        })
        for (button in listOf<View>(audioButton, catalogAudioButton)) {
            button.setOnClickListener { toggleAudio() }
        }
        updateAudioUi()
    }

    private fun toggleAudio() {
        val policy = profilePolicy ?: return
        if (policy.audioRequested) {
            handleDecision(policy.toggleAudio())
            appendLog("Áudio desativado.")
            return
        }
        val request = policy.toggleAudio()
        if (!hasAudio) {
            // The track list is already known and has no compatible audio.
            handleDecision(policy.onTracksChanged(false))
            return
        }
        handleDecision(request)
        appendLog("Áudio ativado no perfil ${currentProfile?.let(::profileLabel) ?: "—"}.")
    }

    private fun applyAudioVolume() {
        val target = player ?: return
        val enabled = profilePolicy?.audioRequested == true && hasAudio
        target.volume = if (enabled) audioVolumeValue else 0f
        val value = (audioVolumeValue * 100).toInt()
        if (audioVolume.progress != value) audioVolume.progress = value
    }

    private fun showVolumeDialog() {
        val seek = SeekBar(this).apply {
            max = 100
            progress = (audioVolumeValue * 100).toInt()
            contentDescription = getString(R.string.audio_volume)
        }
        val container = android.widget.LinearLayout(this).apply {
            orientation = android.widget.LinearLayout.VERTICAL
            val padding = (20 * resources.displayMetrics.density).toInt()
            setPadding(padding, padding / 2, padding, 0)
            addView(seek)
        }
        androidx.appcompat.app.AlertDialog.Builder(this)
            .setTitle(R.string.audio_volume)
            .setView(container)
            .setPositiveButton(R.string.grid_settings_apply) { _, _ ->
                audioVolumeValue = seek.progress.coerceIn(0, 100) / 100f
                prefs.edit().putFloat(KEY_AUDIO_VOLUME, audioVolumeValue).apply()
                applyAudioVolume()
            }
            .setNegativeButton(R.string.camera_form_cancel, null)
            .show()
    }

    private fun updateProfileUi() {
        if (!::catalogProfileButton.isInitialized) return
        val policy = profilePolicy
        val effective = policy?.effective ?: currentProfile
        if (effective == null) {
            catalogProfileButton.visibility = View.GONE
            return
        }
        catalogProfileButton.visibility = View.VISIBLE
        val canToggle = policy?.canToggleProfile() == true
        catalogProfileButton.text = if (canToggle) {
            getString(R.string.grid_profile_toggle, profileLabel(effective))
        } else {
            profileLabel(effective)
        }
        catalogProfileButton.isEnabled = canToggle
        catalogProfileButton.alpha = if (canToggle) 1f else 0.55f
        catalogProfileButton.contentDescription = if (canToggle) {
            getString(R.string.grid_profile_toggle_description, profileLabel(effective))
        } else {
            getString(R.string.grid_profile_single_description, profileLabel(effective))
        }
    }

    private fun updateAudioUi() {
        val requested = profilePolicy?.audioRequested == true && hasAudio
        when {
            requested -> {
                audioButton.text = getString(R.string.audio_off)
                audioButton.contentDescription = getString(R.string.audio_disable_description)
                audioButton.isEnabled = true
            }
            hasAudio -> {
                audioButton.text = getString(R.string.audio_on)
                audioButton.contentDescription = getString(R.string.audio_enable_description)
                audioButton.isEnabled = true
            }
            else -> {
                audioButton.text = getString(R.string.audio_none)
                audioButton.contentDescription = getString(R.string.audio_none_description)
                audioButton.isEnabled = false
            }
        }
        catalogAudioButton.isEnabled = hasAudio
        catalogAudioButton.setImageResource(
            when {
                requested -> R.drawable.ic_audio_on
                hasAudio -> R.drawable.ic_audio_off
                else -> R.drawable.ic_audio_none
            }
        )
        catalogAudioButton.imageTintList = getColorStateList(
            if (hasAudio) R.color.hp_text else R.color.hp_muted
        )
        catalogAudioButton.contentDescription = getString(
            when {
                requested -> R.string.audio_disable_description
                hasAudio -> R.string.audio_enable_description
                else -> R.string.audio_none_description
            }
        )
        applyAudioVolume()
    }

    private fun postDecision(token: Int, decision: PlaybackDecision) {
        transitionPending = true
        handler.post {
            if (!callbackGate.isCurrent(token) || userStopped) {
                transitionPending = false
                return@post
            }
            if (decision.action != PlaybackAction.STOP &&
                profilePolicy?.effective != decision.target
            ) {
                transitionPending = false
                return@post
            }
            transitionPending = false
            handleDecision(decision)
        }
    }

    private fun createPlayerListener(token: Int): Player.Listener = object : Player.Listener {
        override fun onTracksChanged(tracks: androidx.media3.common.Tracks) {
            if (!callbackGate.isCurrent(token)) return
            hasAudio = tracks.groups.any { it.type == C.TRACK_TYPE_AUDIO && it.length > 0 }
            val decision = profilePolicy?.onTracksChanged(hasAudio)
            if (decision != null) postDecision(token, decision)
            updateAudioUi()
        }

        override fun onPlaybackStateChanged(playbackState: Int) {
            if (!callbackGate.isCurrent(token)) return
            val now = SystemClock.elapsedRealtime()
            if (playbackState == Player.STATE_BUFFERING) {
                if (!isBuffering) {
                    isBuffering = true
                    bufferingCount += 1
                    bufferingStartMs = now
                }
            } else if (isBuffering) {
                bufferingMs += (now - bufferingStartMs).coerceAtLeast(0L)
                isBuffering = false
            }
            when (playbackState) {
                Player.STATE_BUFFERING -> {
                    status("Buffering…")
                    window.addFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON)
                }

                Player.STATE_READY -> {
                    if (connectStartMs > 0L) {
                        connectLatencyMs = SystemClock.elapsedRealtime() - connectStartMs
                    }
                    lastError = null
                    status("Reproduzindo")
                    window.addFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON)
                    appendLog("${currentProfile?.let(::profileLabel) ?: "—"} pronto em " +
                        "${connectLatencyMs} ms.")
                    applyAudioVolume()
                    updateStats()
                }

                Player.STATE_ENDED -> {
                    appendLog("Stream encerrado pelo servidor.")
                    val decision = profilePolicy?.onFailure(
                        PlaybackFailure.TRANSIENT,
                        SystemClock.elapsedRealtime()
                    )
                    if (decision != null) postDecision(token, decision)
                }

                Player.STATE_IDLE -> {
                    // Não sobrescreve uma mensagem de erro; o erro já foi registrado.
                }
            }
        }

        override fun onIsPlayingChanged(isPlaying: Boolean) {
            if (!callbackGate.isCurrent(token)) return
            if (isPlaying) {
                window.addFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON)
            }
            updateStats()
        }

        override fun onPlayerError(error: PlaybackException) {
            if (!callbackGate.isCurrent(token)) return
            val code = error.errorCodeName
            errorCount += 1
            lastError = code
            status("Erro: $code", error = true)
            appendLog(
                "Erro de reprodução: $code " +
                    "(perfil=${currentProfile?.let(::profileLabel) ?: "?"}, " +
                    "causa=${error.cause?.javaClass?.simpleName ?: "desconhecida"}" +
                    (sanitizePlaybackError(error.cause?.message)?.let { ": $it" } ?: "") + ")"
            )
            val session = playback?.session(currentProfile)
            val terminal = session?.terminalFailure(error.cause)
            if (terminal != null) {
                if (terminal.failure == PlaybackFailure.AUTHENTICATION &&
                    managedMode && !managedRefreshUsed
                ) {
                    managedRefreshUsed = true
                    releasePlayer()
                    status("Credencial de reprodução expirada; renovando uma vez…")
                    appendLog("RTSP rejeitou a credencial gerenciada; sincronizando uma vez.")
                    handler.postDelayed({
                        if (!userStopped && isForeground) loadManagedPlayback()
                    }, 1_000L)
                    return
                }
                val decision = profilePolicy?.onFailure(
                    terminal.failure,
                    SystemClock.elapsedRealtime(),
                    terminal.message
                ) ?: return
                postDecision(token, decision)
                return
            }
            val kind = playbackFailureKind(error.errorCode, hasCodecException(error.cause))
            val detail = if (kind == PlaybackFailure.UNSUPPORTED) {
                if (isHevcCodec(lastCodecs, lastVideoMime)) {
                    "H.265 sem decoder compatível neste dispositivo; usando o outro perfil quando disponível."
                } else {
                    "Codec ou decoder não suportado neste dispositivo."
                }
            } else {
                null
            }
            val decision = profilePolicy?.onFailure(
                kind,
                SystemClock.elapsedRealtime(),
                detail
            ) ?: return
            postDecision(token, decision)
        }
    }

    private fun createAnalyticsListener(token: Int): AnalyticsListener = object : AnalyticsListener {
        override fun onVideoDecoderInitialized(
            eventTime: AnalyticsListener.EventTime,
            decoderName: String,
            initializedTimestampMs: Long,
            initializationDurationMs: Long
        ) {
            if (!callbackGate.isCurrent(token)) return
            val info = codecInfoByName[decoderName]
            val isVideo = info?.supportedTypes?.any { it in VIDEO_MIME_TYPES } ?: true
            if (!isVideo) return

            this@MainActivity.decoderName = decoderName
            val hardware = info?.isHardwareAccelerated == true
            val software = info?.isSoftwareOnly == true
            val vendor = info?.isVendor == true
            val kind = when {
                hardware -> "HW"
                software -> "SW"
                else -> "?"
            }
            decoderKind = kind
            appendLog("Decoder: $decoderName ($kind, vendor=$vendor, init=${initializationDurationMs}ms)")
            if (software) {
                appendLog("ATENÇÃO: decoder de software selecionado; fallback registrado.")
                if (isHevcCodec(lastCodecs, lastVideoMime)) {
                    status("H.265 em decoder de software; desempenho não homologado.", error = false)
                }
            }
            updateStats()
        }

        override fun onVideoInputFormatChanged(
            eventTime: AnalyticsListener.EventTime,
            format: Format,
            decoderReuseEvaluation: DecoderReuseEvaluation?
        ) {
            if (!callbackGate.isCurrent(token)) return
            if (format.width > 0) videoWidth = format.width
            if (format.height > 0) videoHeight = format.height
            if (format.frameRate > 0f) declaredFps = format.frameRate
            lastCodecs = format.codecs
            lastVideoMime = format.sampleMimeType
            appendLog(
                "Formato: ${format.width}x${format.height} @ " +
                    "${format.frameRate}fps, codecs=${format.codecs ?: "?"}" +
                    (if (isHevcCodec(format.codecs, format.sampleMimeType)) " (H.265)" else "")
            )
            updateStats()
        }

        override fun onAudioDecoderInitialized(
            eventTime: AnalyticsListener.EventTime,
            decoderName: String,
            initializedTimestampMs: Long,
            initializationDurationMs: Long
        ) {
            if (!callbackGate.isCurrent(token)) return
            appendLog("Áudio decoder: $decoderName (init=${initializationDurationMs}ms)")
        }

        override fun onAudioInputFormatChanged(
            eventTime: AnalyticsListener.EventTime,
            format: Format,
            decoderReuseEvaluation: DecoderReuseEvaluation?
        ) {
            if (!callbackGate.isCurrent(token)) return
            appendLog(
                "Áudio formato: ${format.sampleMimeType ?: "?"} " +
                    "${format.sampleRate}Hz ch=${format.channelCount}"
            )
        }

        override fun onVideoSizeChanged(
            eventTime: AnalyticsListener.EventTime,
            width: Int,
            height: Int,
            unappliedRotationDegrees: Int,
            pixelWidthHeightRatio: Float
        ) {
            if (!callbackGate.isCurrent(token)) return
            videoWidth = width
            videoHeight = height
            updateStats()
        }

        override fun onDroppedVideoFrames(
            eventTime: AnalyticsListener.EventTime,
            droppedFrames: Int,
            elapsedMs: Long
        ) {
            if (!callbackGate.isCurrent(token)) return
            // DecoderCounters já acumula droppedBufferCount; apenas atualiza a UI.
            updateStats()
        }

        override fun onVideoEnabled(
            eventTime: AnalyticsListener.EventTime,
            decoderCounters: DecoderCounters
        ) {
            if (!callbackGate.isCurrent(token)) return
            videoCounters = decoderCounters
            lastRenderedCount = decoderCounters.renderedOutputBufferCount
            lastCounterSampleMs = SystemClock.elapsedRealtime()
            lastStatsLogMs = lastCounterSampleMs
            appendLog("Contadores de vídeo habilitados.")
            updateStats()
        }

        override fun onVideoDisabled(
            eventTime: AnalyticsListener.EventTime,
            decoderCounters: DecoderCounters
        ) {
            if (!callbackGate.isCurrent(token)) return
            videoCounters = decoderCounters
            logStats("video-disabled")
            videoCounters = null
            updateStats()
        }

        override fun onVideoDecoderReleased(
            eventTime: AnalyticsListener.EventTime,
            decoderName: String
        ) {
            if (!callbackGate.isCurrent(token)) return
            appendLog("Decoder liberado: $decoderName")
        }

        override fun onRenderedFirstFrame(
            eventTime: AnalyticsListener.EventTime,
            output: Any,
            renderTimeMs: Long
        ) {
            if (!callbackGate.isCurrent(token)) return
            if (firstFrameMs < 0L) {
                val now = SystemClock.elapsedRealtime()
                firstFrameMs = (now - connectStartMs).coerceAtLeast(0L)
                firstFrameAtMs = now
                lastFrameProgressAtMs = now
                appendLog("Primeiro frame renderizado em ${firstFrameMs} ms.")
            }
            updateStats()
        }
    }

    private fun enumerateCodecs(log: Boolean) {
        val infos = MediaCodecList(MediaCodecList.REGULAR_CODECS).codecInfos
        codecInfoByName = infos.associateBy { it.name }
        if (!log) return

        appendLog("=== Codecs de vídeo declarados ===")
        for (info in infos) {
            if (info.isEncoder) continue
            val types = info.supportedTypes.filter { it in VIDEO_MIME_TYPES }
            for (type in types) {
                val caps = runCatching { info.getCapabilitiesForType(type) }.getOrNull() ?: continue
                val vc = caps.videoCapabilities
                val flags = buildString {
                    append(if (info.isHardwareAccelerated) "HW" else "não-HW")
                    if (info.isSoftwareOnly) append(", SW")
                    if (info.isVendor) append(", vendor")
                }
                val size = if (vc != null) {
                    "${vc.supportedWidths} × ${vc.supportedHeights}"
                } else {
                    "—"
                }
                appendLog(
                    "${info.name} | $type | $flags | " +
                        "inst=${caps.maxSupportedInstances} | $size"
                )
            }
        }
        appendLog("Total de codecs no sistema: ${infos.size}")
    }

    private fun fmt(value: Double): String = String.format(Locale.US, "%.1f", value)

    private fun updateStats() {
        if (catalogMode && !showStats) {
            if (::catalogStatsText.isInitialized) {
                catalogStatsText.visibility = View.GONE
            }
            return
        }
        val now = SystemClock.elapsedRealtime()
        val counters = videoCounters
        if (counters != null) {
            val rendered = counters.renderedOutputBufferCount.toLong()
            val dropped = counters.droppedBufferCount.toLong()
            val deltaMs = now - lastCounterSampleMs
            if (deltaMs >= 1_000L) {
                val deltaRendered = (rendered - lastRenderedCount).coerceAtLeast(0L)
                effectiveFps = deltaRendered * 1_000.0 / deltaMs
                lastRenderedCount = rendered.toInt()
                lastCounterSampleMs = now
            }
            renderedTotal = rendered
            droppedTotal = dropped
            if (firstFrameAtMs > 0L) {
                averageFps = rendered * 1_000.0 / (now - firstFrameAtMs).coerceAtLeast(1L)
            }
            if (now - lastStatsLogMs >= 5_000L) {
                logStats("periodic")
                lastStatsLogMs = now
            }
        }

        val state = when (player?.playbackState) {
            Player.STATE_BUFFERING -> "Buffering"
            Player.STATE_READY -> "Pronto"
            Player.STATE_ENDED -> "Encerrado"
            Player.STATE_IDLE -> "Parado"
            else -> "Parado"
        }
        val size = if (videoWidth > 0 && videoHeight > 0) {
            "${videoWidth}x$videoHeight"
        } else {
            "—"
        }
        val fpsDeclared = if (declaredFps > 0f) fmt(declaredFps.toDouble()) else "—"
        val decoder = decoderName ?: "—"
        val connect = if (connectLatencyMs >= 0L) "$connectLatencyMs ms" else "—"
        val error = lastError?.let { " | Erro: $it" } ?: ""
        val totalFrames = renderedTotal + droppedTotal
        val droppedPct = if (totalFrames > 0) droppedTotal * 100.0 / totalFrames else 0.0
        val profile = currentProfile?.let(::profileLabel) ?: "—"

        statusText.text = "Estado: $state | Perfil: $profile$error"
        statsText.text = "Decoder: $decoder ($decoderKind) | $size | " +
            "FPS decl: $fpsDeclared | FPS ef: ${fmt(effectiveFps)} (avg ${fmt(averageFps)}) | " +
            "Frames: $renderedTotal/$droppedTotal (${fmt(droppedPct)}%) | " +
            "1º frame: ${if (firstFrameMs >= 0L) "$firstFrameMs ms" else "—"} | " +
            "Buf: $bufferingCount/${bufferingMs}ms | Recon: $reconnectCount | Erros: $errorCount | " +
            "Conexão: $connect"

        if (catalogMode && showStats) {
            catalogStatsText.text = "Estado: $state · Perfil: $profile · $size · " +
                "FPS ${fmt(effectiveFps)} · drops $droppedTotal · recon $reconnectCount"
            catalogStatsText.visibility = View.VISIBLE
        }
    }

    private fun logStats(reason: String) {
        val counters = videoCounters ?: return
        val rendered = counters.renderedOutputBufferCount.toLong()
        val dropped = counters.droppedBufferCount.toLong()
        val total = rendered + dropped
        val droppedPct = if (total > 0) dropped * 100.0 / total else 0.0
        appendLog(
            "STATS reason=$reason dec=${decoderName ?: "?"} kind=$decoderKind " +
                "profile=${currentProfile?.let(::profileLabel) ?: "?"} " +
                "size=${videoWidth}x$videoHeight fpsDecl=${fmt(declaredFps.toDouble())} " +
                "fpsNow=${fmt(effectiveFps)} fpsAvg=${fmt(averageFps)} " +
                "rendered=$rendered dropped=$dropped droppedPct=${fmt(droppedPct)} " +
                "firstFrameMs=$firstFrameMs bufferingCount=$bufferingCount " +
                "bufferingMs=$bufferingMs reconnect=$reconnectCount errors=$errorCount " +
                "init=${counters.decoderInitCount} releases=${counters.decoderReleaseCount}"
        )
    }

    private fun startWatchdog() {
        val runnable = object : Runnable {
            override fun run() {
                checkWatchdog()
                handler.postDelayed(this, WATCHDOG_INTERVAL_MS)
            }
        }
        watchdogRunnable = runnable
        handler.postDelayed(runnable, WATCHDOG_INTERVAL_MS)
    }

    private fun checkWatchdog() {
        if (!isForeground || userStopped || reconnectInProgress || transitionPending) return
        val p = player ?: return
        val now = SystemClock.elapsedRealtime()
        val state = p.playbackState
        val counters = videoCounters

        if (counters != null) {
            val rendered = counters.renderedOutputBufferCount
            if (rendered > watchdogRenderedCount) {
                watchdogRenderedCount = rendered
                lastFrameProgressAtMs = now
            }
        }

        if (state == Player.STATE_BUFFERING) {
            if (watchdogBufferingSinceMs == 0L) watchdogBufferingSinceMs = now
        } else {
            watchdogBufferingSinceMs = 0L
        }

        val firstFrameRendered = firstFrameMs >= 0L
        val recovery = watchdogRecoveryReason(
            now, firstFrameRendered, connectStartedAtMs, watchdogBufferingSinceMs, lastFrameProgressAtMs
        )
        if (recovery != null) {
            triggerWatchdog(recovery)
            return
        }
        if (!firstFrameRendered) return

        if (state == Player.STATE_READY && watchdogRenderedCount > 0) {
            if (stableSinceMs == 0L) stableSinceMs = now
            if (hasReachedStablePlayback(now, stableSinceMs)) {
                if (reconnectBackoff.attempts > 0) {
                    reconnectBackoff.reset()
                    appendLog("Backoff resetado após ${STABLE_PLAYBACK_MS / 1000}s estável.")
                }
                managedRefreshUsed = false
                val decision = profilePolicy?.onStable(now)
                if (decision != null && decision.action != PlaybackAction.KEEP) {
                    handleDecision(decision)
                }
            }
        } else {
            stableSinceMs = 0L
        }
    }

    private fun triggerWatchdog(reason: String) {
        if (!isForeground || userStopped || reconnectInProgress) return
        val now = SystemClock.elapsedRealtime()
        val frameAge = if (lastFrameProgressAtMs > 0L) now - lastFrameProgressAtMs else -1L
        val bufferingAge = if (watchdogBufferingSinceMs > 0L) now - watchdogBufferingSinceMs else 0L
        appendLog(
            "WATCHDOG: $reason profile=${currentProfile?.let(::profileLabel) ?: "?"} " +
                "state=${player?.playbackState} frameAge=${frameAge}ms bufferingAge=${bufferingAge}ms"
        )
        val decision = profilePolicy?.onFailure(PlaybackFailure.TRANSIENT, now)
        if (decision != null) handleDecision(decision)
    }

    private fun startStatsLoop() {
        val runnable = object : Runnable {
            override fun run() {
                updateStats()
                handler.postDelayed(this, 1_000L)
            }
        }
        statsRunnable = runnable
        handler.post(runnable)
    }

    private fun status(text: String, error: Boolean = false) {
        statusText.text = text
        statusText.setTextColor(getColor(if (error) R.color.hp_error else R.color.hp_accent))
        if (::catalogStatusText.isInitialized) {
            catalogStatusText.text = text
            catalogStatusText.setTextColor(getColor(if (error) R.color.hp_error else R.color.hp_accent))
        }
        if (::catalogStatusDot.isInitialized) {
            val color = when {
                error -> R.color.hp_error
                text.startsWith("Reproduzindo") -> R.color.hp_accent
                text.startsWith("Conectando") ||
                    text.startsWith("Buffering") ||
                    text.contains("Reconect") -> R.color.hp_warn
                else -> R.color.hp_muted
            }
            catalogStatusDot.backgroundTintList = getColorStateList(color)
        }
        Log.i(TAG, text)
    }

    private fun appendLog(message: String) {
        Log.i(TAG, message)
        if (!::logText.isInitialized) return
        val line = "[${dateFormat.format(Date())}] $message\n"
        logText.append(line)
        if (logText.length() > 24_000) {
            logText.text = logText.text.toString().takeLast(18_000)
        }
        logScroll.post { logScroll.fullScroll(View.FOCUS_DOWN) }
    }

    private fun parseInput(): RtspInput? {
        val input = try {
            RtspEndpoint.parse(urlInput.text.toString().trim(' '))
        } catch (_: RtspInputException) {
            status("URL ou credencial RTSP inválida ou incompatível", error = true)
            return null
        }
        if (input.endpoint.scheme != "rtsp") {
            status("RTSPS indisponível neste player. A conexão foi bloqueada.", error = true)
            return null
        }
        return input
    }

    private fun credentialsFromFields(): RtspCredentials? {
        val user = usernameInput.text.toString()
        val password = passwordInput.text.toString()
        return if (user.isEmpty() && password.isEmpty()) null else RtspCredentials(user, password)
    }

    private fun clearCredentialInputs() {
        usernameInput.text.clear()
        passwordInput.text.clear()
    }

    private fun savePreferences(endpoint: RtspEndpoint, tcp: Boolean) {
        val editor = prefs.edit().putBoolean(KEY_TCP, tcp)
        if (endpoint.query == null) editor.putString(KEY_URL, endpoint.storageUrl)
        else editor.remove(KEY_URL)
        editor.apply()
    }

    private fun restorePreferences() {
        urlInput.setText(prefs.getString(KEY_URL, "").orEmpty())
        tcpSwitch.isChecked = prefs.getBoolean(KEY_TCP, true)
    }

    private fun hideKeyboard() {
        val imm = getSystemService(Context.INPUT_METHOD_SERVICE) as InputMethodManager
        imm.hideSoftInputFromWindow(urlInput.windowToken, 0)
    }

    private fun hideSystemUi() {
        WindowCompat.setDecorFitsSystemWindows(window, false)
        val controller = WindowInsetsControllerCompat(window, window.decorView)
        controller.hide(WindowInsetsCompat.Type.systemBars())
        controller.systemBarsBehavior =
            WindowInsetsControllerCompat.BEHAVIOR_SHOW_TRANSIENT_BARS_BY_SWIPE
    }

    override fun onWindowFocusChanged(hasFocus: Boolean) {
        super.onWindowFocusChanged(hasFocus)
        if (hasFocus) hideSystemUi()
    }

    override fun onResume() {
        super.onResume()
        isForeground = true
        if (pausedForLifecycle && !userStopped) {
            pausedForLifecycle = false
            managedRefreshUsed = false
            when {
                managedMode -> loadManagedPlayback()
                catalogMode -> loadCatalogPlayback()
                playback != null -> {
                    terminal = false
                    profilePolicy = PlaybackProfilePolicy(
                        PlaybackMode.INDIVIDUAL,
                        playback!!.availableProfiles()
                    )
                    appendLog("Retomando reprodução ao voltar ao primeiro plano.")
                    handleDecision(profilePolicy!!.start(), resetBackoff = true)
                }
            }
        }
    }

    override fun onStop() {
        isForeground = false
        super.onStop()
        if (!isChangingConfigurations) {
            pausedForLifecycle = true
            transitionPending = false
            reconnectRunnable?.let { handler.removeCallbacks(it) }
            reconnectRunnable = null
            reconnectInProgress = false
            watchdogBufferingSinceMs = 0L
            stableSinceMs = 0L
            releasePlayer()
            appendLog("Reprodução pausada em segundo plano; decoder liberado.")
        }
    }

    override fun onDestroy() {
        catalogLoadGeneration += 1
        catalogExecutor.shutdownNow()
        handler.removeCallbacksAndMessages(null)
        releasePlayer()
        super.onDestroy()
    }

    @Deprecated("Compatibilidade com Android 12")
    override fun onBackPressed() {
        stopPlayback(userInitiated = true)
        super.onBackPressed()
    }
}
