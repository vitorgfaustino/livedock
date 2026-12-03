package app.livedock.android

import android.annotation.SuppressLint
import android.app.ActivityManager
import android.app.AlertDialog
import android.content.Intent
import android.content.pm.ActivityInfo
import android.content.res.Configuration
import android.graphics.Color
import android.os.Bundle
import android.os.Handler
import android.os.Looper
import android.os.SystemClock
import android.text.TextUtils
import android.util.Log
import android.util.TypedValue
import android.view.GestureDetector
import android.view.Gravity
import android.view.MotionEvent
import android.view.SurfaceView
import android.view.View
import android.view.WindowManager
import android.widget.ArrayAdapter
import android.widget.Button
import android.widget.CheckBox
import android.widget.EditText
import android.widget.FrameLayout
import android.widget.GridLayout
import android.widget.ImageButton
import android.widget.LinearLayout
import android.widget.PopupMenu
import android.widget.RadioGroup
import android.widget.SeekBar
import android.widget.Spinner
import android.widget.TextView
import android.widget.Toast
import androidx.appcompat.app.AppCompatActivity
import androidx.core.content.ContextCompat
import androidx.core.view.WindowCompat
import androidx.core.view.WindowInsetsCompat
import androidx.core.view.WindowInsetsControllerCompat
import androidx.media3.common.C
import androidx.media3.common.Format
import androidx.media3.common.PlaybackException
import androidx.media3.common.Player
import androidx.media3.common.util.UnstableApi
import kotlin.math.abs
import androidx.media3.exoplayer.DecoderCounters
import androidx.media3.exoplayer.DecoderReuseEvaluation
import androidx.media3.exoplayer.ExoPlayer
import androidx.media3.exoplayer.analytics.AnalyticsListener
import app.livedock.android.managed.ManagedAuthException
import app.livedock.android.managed.ManagedAuthPolicy
import app.livedock.android.managed.ManagedRepository
import app.livedock.android.managed.ManagedPlayback
import app.livedock.android.managed.ManagedProtocolUnavailableException
import app.livedock.android.managed.ManagedTransport
import app.livedock.android.standalone.SourceConnection
import app.livedock.android.standalone.SourceRole
import app.livedock.android.standalone.StandaloneRepository
import app.livedock.android.standalone.VideoSource
import java.util.Locale
import java.util.UUID
import java.util.concurrent.Executors

@UnstableApi
class MultiActivity : AppCompatActivity() {

    companion object {
        private const val TAG = "LiveDockApp"
        const val EXTRA_CAMERA_IDS = "camera_ids"
        const val EXTRA_MANAGED_CAMERA_IDS = "managed_camera_ids"
        const val EXTRA_MANUAL_URLS = "manual_urls"
        const val EXTRA_START_FULLSCREEN = "start_fullscreen"
        private const val MANAGED_SYNC_INTERVAL_MS = 60_000L
        private const val START_STAGGER_MS = 700L
        private const val CONTROL_HIDE_DELAY_MS = 6_000L
        private const val SUBTITLE_RESET_MS = 5_000L
        private const val PREFS = GRID_PREFERENCES_NAME
        private const val KEY_AUDIO_VOLUME = "audio_volume"
        private const val STATE_PAGE = "grid_page"
        private const val STATE_MAXIMIZED = "grid_maximized"
        private const val STATE_FULLSCREEN = "grid_fullscreen"
        private const val STATE_STOPPED = "grid_stopped"
        private const val STATE_CONFIGURED_LAYOUT = "grid_configured_layout"
        private const val STATE_MANUAL_URLS = "grid_manual_urls"
        private const val MENU_REFRESH = 1
        private const val MENU_STOP = 2
        private const val MENU_SETTINGS = 3
        private const val MENU_STATS = 4
        private const val MENU_MANUAL_URLS = 5
        private const val MENU_VOLUME = 6
        private const val MENU_ABOUT = 7
        private const val MENU_UPDATES = 8
        private const val PAGE_GESTURE_COOLDOWN_MS = 450L
    }

    private lateinit var grid: GridLayout
    private lateinit var topBar: LinearLayout
    private lateinit var statsPanel: LinearLayout
    private lateinit var statsText: TextView
    private lateinit var titleText: TextView
    private lateinit var subtitleText: TextView
    private lateinit var backButton: ImageButton
    private lateinit var layoutButton: ImageButton
    private lateinit var profileButton: TextView
    private lateinit var fullscreenButton: ImageButton
    private lateinit var menuButton: ImageButton
    private lateinit var pagePrev: ImageButton
    private lateinit var pageText: TextView
    private lateinit var pageNext: ImageButton
    private lateinit var emptyState: View
    private lateinit var emptyTitle: TextView
    private lateinit var emptyMessage: TextView
    private lateinit var emptyButton: Button

    private lateinit var credentialStore: CredentialStore
    private lateinit var preferenceStore: GridPreferenceStore
    private var preferences = GridPreferences()
    private lateinit var kioskPin: KioskPin
    private var pinningRequested = false
    private val wallmount: Boolean get() = catalogMode && preferences.wallmount.enabled
    private val wallmountLocksInteractions: Boolean get() = wallmount && preferences.wallmount.blockInteractions
    private val wallmountHidesControls: Boolean get() = wallmount && (wallmountLocksInteractions || preferences.wallmount.hideControls)
    private var useConfiguredLayout = true
    private lateinit var wallmountButton: Button
    private val rotation = Runnable {
        nextRotationPage()?.let { page ->
            pageIndex = page
            applyPage(preservePlayers = false)
        }
    }

    private val handler = Handler(Looper.getMainLooper())
    private val loadExecutor = Executors.newSingleThreadExecutor()
    private val slots = mutableListOf<Slot>()

    private var allSources: List<GridSource> = emptyList()
    private var pageIndex = 0
    private var maximizedIndex = -1
    private var maximizedKey: String? = null
    private var pendingMaximizeKey: String? = null
    private var isFullscreen = false
    private var controlsVisible = true
    private var userStopped = false
    private var resumed = false
    private var resumedBefore = false
    private var pausedForLifecycle = false
    private var pageGeneration = 0
    private var sourceLoadGeneration = 0
    private var lastPageGestureAt = 0L
    private var managedSyncInFlight = false
    private var managedRefreshUsed = false
    private var managedSourcesFromCache = false
    private var audioSlot = -1
    private var audioVolumeValue = 0.7f
    private var lastStatsUpdate = 0L
    private var subtitleOverride: String? = null
    private var subtitleOverrideColor = R.color.hp_muted
    private var subtitleReset: Runnable? = null
    private var autoHide: Runnable? = null
    private var watchdogRunnable: Runnable? = null
    private var uiRunnable: Runnable? = null

    private var catalogMode = false
    private var managedMode = false
    private var managedTransport = ManagedTransport.RTSP
    private var managedIds: List<String> = emptyList()
    private var catalogIds: List<UUID> = emptyList()
    private var manualRawUrls: String = ""

    private val managedSyncRunnable = object : Runnable {
        override fun run() {
            syncManagedAccess()
            handler.postDelayed(this, MANAGED_SYNC_INTERVAL_MS)
        }
    }

    private class GridSource(
        val key: String,
        val label: String,
        val managedId: String? = null,
        val mainSession: PlaybackSource? = null,
        val subSession: PlaybackSource? = null,
        var error: String? = null
    ) {
        fun availableProfiles(): Set<StreamProfile> {
            val profiles = linkedSetOf<StreamProfile>()
            if (mainSession != null) profiles.add(StreamProfile.MAIN)
            if (subSession != null && (mainSession == null || !subSession.sameSource(mainSession))) {
                profiles.add(StreamProfile.SUB)
            }
            return profiles
        }

        fun session(profile: StreamProfile): PlaybackSource? = when (profile) {
            StreamProfile.MAIN -> mainSession
            StreamProfile.SUB -> subSession
        }
    }

    private enum class CellState {
        EMPTY, STOPPED, CONNECTING, BUFFERING, PLAYING, RECONNECTING, ERROR
    }

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        window.addFlags(WindowManager.LayoutParams.FLAG_SECURE)
        WindowCompat.setDecorFitsSystemWindows(window, false)
        setContentView(R.layout.activity_multi)

        preferenceStore = GridPreferenceStore(
            SharedPreferencesGridBackend(getSharedPreferences(PREFS, MODE_PRIVATE))
        )
        preferences = preferenceStore.load()
        credentialStore = CredentialStore(this)
        kioskPin = KioskPin(this)

        bindViews()
        setupBars()
        setupGridAudio()
        buildSlots()

        pageIndex = savedInstanceState?.getInt(STATE_PAGE) ?: 0
        maximizedKey = savedInstanceState?.getString(STATE_MAXIMIZED)
        pendingMaximizeKey = maximizedKey
        isFullscreen = savedInstanceState?.getBoolean(STATE_FULLSCREEN)
            ?: (preferences.startFullscreen || intent.getBooleanExtra(EXTRA_START_FULLSCREEN, false))
        userStopped = savedInstanceState?.getBoolean(STATE_STOPPED) ?: false

        val ids = intent.getStringArrayExtra(EXTRA_CAMERA_IDS)
        managedIds = intent.getStringArrayExtra(EXTRA_MANAGED_CAMERA_IDS)?.toList().orEmpty()
        managedMode = intent.hasExtra(EXTRA_MANAGED_CAMERA_IDS)
        if (managedMode) managedTransport = ManagedTransport.load(this)
        catalogMode = ids != null || managedMode
        manualRawUrls = savedInstanceState?.getString(STATE_MANUAL_URLS)
            ?: intent.getStringExtra(EXTRA_MANUAL_URLS).orEmpty()
        if (catalogMode) {
            catalogIds = ids.orEmpty().mapNotNull {
                runCatching { UUID.fromString(it) }.getOrNull()
            }
        }

        useConfiguredLayout = savedInstanceState?.getBoolean(STATE_CONFIGURED_LAYOUT)
            ?: (!wallmount || preferences.wallmount.restoreLayout)
        if (wallmount) isFullscreen = true
        if (wallmount && !preferences.wallmount.allowMaximize) pendingMaximizeKey = null
        applyOrientationPreference()
        applyLayout(preservePage = true)
        applySystemUi()
        updateBars()
        updateEmptyState()
        if (isFullscreen) showControls(autoHide = true)

        loadSources(initial = true)
        window.decorView.postDelayed({ maybeRequestPinning() }, 600)
    }

    private fun bindViews() {
        grid = findViewById(R.id.video_grid)
        topBar = findViewById(R.id.grid_top_bar)
        statsPanel = findViewById(R.id.grid_stats_panel)
        statsText = findViewById(R.id.grid_stats_text)
        titleText = findViewById(R.id.grid_title)
        subtitleText = findViewById(R.id.grid_subtitle)
        backButton = findViewById(R.id.grid_back)
        layoutButton = findViewById(R.id.grid_layout_button)
        profileButton = findViewById(R.id.grid_profile_button)
        fullscreenButton = findViewById(R.id.grid_fullscreen_button)
        menuButton = findViewById(R.id.grid_menu_button)
        pagePrev = findViewById(R.id.grid_page_prev)
        pageText = findViewById(R.id.grid_page_text)
        pageNext = findViewById(R.id.grid_page_next)
        emptyState = findViewById(R.id.grid_empty_state)
        emptyTitle = findViewById(R.id.grid_empty_title)
        emptyMessage = findViewById(R.id.grid_empty_message)
        emptyButton = findViewById(R.id.grid_empty_button)
        wallmountButton = findViewById(R.id.grid_wallmount_controls)
        androidx.core.view.ViewCompat.setOnApplyWindowInsetsListener(wallmountButton) { view, insets ->
            val safe = insets.getInsets(WindowInsetsCompat.Type.displayCutout() or WindowInsetsCompat.Type.systemBars())
            val params = view.layoutParams as FrameLayout.LayoutParams
            params.topMargin = safe.top + dp(8)
            params.leftMargin = safe.left + dp(8)
            params.rightMargin = safe.right + dp(8)
            view.layoutParams = params
            insets
        }
    }

    private fun setupBars() {
        backButton.setOnClickListener { handleBack() }
        wallmountButton.setOnClickListener { showWallmountControls() }
        layoutButton.setOnClickListener {
            resetAutoHide()
            if (preferences.wallmount.enabled) kioskPin.authorize(::showLayoutDialog, unlockWindowSeconds = preferences.wallmount.unlockSeconds) else showLayoutDialog()
        }
        fullscreenButton.setOnClickListener {
            resetAutoHide()
            if (!wallmount) toggleFullscreen()
        }
        profileButton.setOnClickListener {
            resetAutoHide()
            toggleProfileForCurrentView()
        }
        menuButton.setOnClickListener {
            resetAutoHide()
            if (wallmount) showWallmountControls() else showGridMenu()
        }
        pagePrev.setOnClickListener {
            resetAutoHide()
            changePage(-1)
        }
        pageNext.setOnClickListener {
            resetAutoHide()
            changePage(1)
        }
        emptyButton.setOnClickListener {
            if (manualMode()) showManualDialog() else handleBack()
        }
        emptyState.setOnClickListener {
            if (isFullscreen && !controlsVisible) showControls(autoHide = true)
        }
    }

    @SuppressLint("ClickableViewAccessibility")
    private fun buildSlots() {
        for (i in 0 until MAX_SELECTED_CAMERAS) {
            val gestureDetector = GestureDetector(
                this,
                object : GestureDetector.SimpleOnGestureListener() {
                    override fun onDown(event: MotionEvent): Boolean = true

                    override fun onSingleTapConfirmed(event: MotionEvent): Boolean {
                        onCellSingleTap()
                        return true
                    }

                    override fun onDoubleTap(event: MotionEvent): Boolean {
                        onCellDoubleTap(i)
                        return true
                    }

                }
            )
            val cell = FrameLayout(this).apply {
                setBackgroundColor(ContextCompat.getColor(this@MultiActivity, R.color.hp_bg_dark))
                isClickable = true
                isFocusable = true
                contentDescription = getString(R.string.grid_position_empty)
                setOnClickListener { onCellDoubleTap(i) }
                var downX = 0f
                var downY = 0f
                var downAt = 0L
                var swipeCandidate = false
                setOnTouchListener { _, event ->
                    when (event.actionMasked) {
                        MotionEvent.ACTION_DOWN -> {
                            downX = event.rawX
                            downY = event.rawY
                            downAt = SystemClock.elapsedRealtime()
                            swipeCandidate = false
                        }
                        MotionEvent.ACTION_MOVE -> {
                            if (!swipeCandidate && maximizedIndex < 0) {
                                val dx = event.rawX - downX
                                val dy = event.rawY - downY
                                if (abs(dx) >= dp(24).toFloat() &&
                                    abs(dx) >= abs(dy) * 1.3f
                                ) {
                                    swipeCandidate = true
                                }
                            }
                        }
                        MotionEvent.ACTION_UP -> {
                            if (swipeCandidate) {
                                val dx = event.rawX - downX
                                val dy = event.rawY - downY
                                val now = SystemClock.elapsedRealtime()
                                val direction = GridSwipePolicy.direction(
                                    dx = dx,
                                    dy = dy,
                                    elapsedMs = now - downAt,
                                    startX = downX,
                                    screenWidthPx = resources.displayMetrics.widthPixels,
                                    edgePx = dp(20).toFloat(),
                                    minimumDistancePx = dp(64).toFloat(),
                                    minimumVelocityPxPerMs = 0.25f
                                )
                                if (direction != 0 &&
                                    GridSwipePolicy.cooldownElapsed(
                                        now,
                                        lastPageGestureAt,
                                        PAGE_GESTURE_COOLDOWN_MS
                                    )
                                ) {
                                    lastPageGestureAt = now
                                    changePage(direction)
                                }
                            }
                            swipeCandidate = false
                        }
                        MotionEvent.ACTION_CANCEL -> swipeCandidate = false
                    }
                    gestureDetector.onTouchEvent(event)
                    true
                }
            }
            val aspect = AspectRatioFrameLayout(this).apply {
                setFitMode(preferences.fitMode)
            }
            val surface = SurfaceView(this)
            aspect.addView(
                surface,
                FrameLayout.LayoutParams(
                    FrameLayout.LayoutParams.MATCH_PARENT,
                    FrameLayout.LayoutParams.MATCH_PARENT
                )
            )
            cell.addView(
                aspect,
                FrameLayout.LayoutParams(
                    FrameLayout.LayoutParams.MATCH_PARENT,
                    FrameLayout.LayoutParams.MATCH_PARENT
                )
            )

            val dot = View(this).apply {
                background = ContextCompat.getDrawable(this@MultiActivity, R.drawable.bg_status_dot)
                backgroundTintList = ContextCompat.getColorStateList(
                    this@MultiActivity,
                    R.color.hp_muted
                )
                visibility = View.GONE
            }
            cell.addView(
                dot,
                FrameLayout.LayoutParams(dp(10), dp(10), Gravity.TOP or Gravity.END).apply {
                    topMargin = dp(8)
                    marginEnd = dp(8)
                }
            )

            val overlay = LinearLayout(this).apply {
                orientation = LinearLayout.VERTICAL
                gravity = Gravity.BOTTOM
                background = ContextCompat.getDrawable(
                    this@MultiActivity,
                    R.drawable.bg_cell_label
                )
                setPadding(dp(8), dp(5), dp(8), dp(5))
            }
            val name = TextView(this).apply {
                setTextColor(Color.WHITE)
                textSize = 12f
                setTypeface(typeface, android.graphics.Typeface.BOLD)
                maxLines = 1
                ellipsize = TextUtils.TruncateAt.END
            }
            val state = TextView(this).apply {
                setTextColor(Color.WHITE)
                textSize = 11f
                maxLines = 2
                ellipsize = TextUtils.TruncateAt.END
                visibility = View.GONE
            }
            overlay.addView(name)
            overlay.addView(state)
            cell.addView(
                overlay,
                FrameLayout.LayoutParams(
                    FrameLayout.LayoutParams.WRAP_CONTENT,
                    FrameLayout.LayoutParams.WRAP_CONTENT,
                    Gravity.BOTTOM or Gravity.START
                ).apply {
                    marginStart = dp(8)
                    bottomMargin = dp(8)
                }
            )

            val cellAudio = ImageButton(this).apply {
                setBackgroundResource(R.drawable.bg_overlay_button)
                setImageResource(R.drawable.ic_audio_none)
                imageTintList = ContextCompat.getColorStateList(
                    this@MultiActivity,
                    R.color.hp_muted
                )
                contentDescription = getString(R.string.audio_none_description)
                setPadding(dp(7), dp(7), dp(7), dp(7))
                isEnabled = false
                setOnClickListener { toggleSlotAudio(i) }
            }
            cell.addView(
                cellAudio,
                FrameLayout.LayoutParams(dp(36), dp(36), Gravity.BOTTOM or Gravity.END).apply {
                    marginEnd = dp(8)
                    bottomMargin = dp(8)
                }
            )

            val empty = TextView(this).apply {
                setTextColor(ContextCompat.getColor(this@MultiActivity, R.color.hp_muted))
                textSize = 11f
                gravity = Gravity.CENTER
                text = getString(R.string.grid_position_empty)
                visibility = View.GONE
            }
            cell.addView(
                empty,
                FrameLayout.LayoutParams(
                    FrameLayout.LayoutParams.WRAP_CONTENT,
                    FrameLayout.LayoutParams.WRAP_CONTENT,
                    Gravity.CENTER
                )
            )

            grid.addView(cell)
            slots.add(Slot(i, cell, aspect, surface, overlay, name, state, dot, cellAudio, empty))
        }
    }

    private fun onCellSingleTap() {
        if (SystemClock.elapsedRealtime() - lastPageGestureAt < PAGE_GESTURE_COOLDOWN_MS) return
        if (!isFullscreen || wallmountHidesControls) return
        if (controlsVisible) {
            hideControls()
        } else {
            showControls(autoHide = true)
        }
    }

    private fun onCellDoubleTap(index: Int) {
        if (wallmount && !preferences.wallmount.allowMaximize) return
        if (SystemClock.elapsedRealtime() - lastPageGestureAt < PAGE_GESTURE_COOLDOWN_MS) return
        if (maximizedIndex == index) {
            restoreGrid()
            return
        }
        if (maximizedIndex >= 0) return
        val slot = slots.getOrNull(index) ?: return
        if (slot.state == CellState.EMPTY) {
            if (manualMode() && allSources.isEmpty()) showManualDialog()
            return
        }
        if (!slot.active || slot.player == null) return
        maximize(index)
    }

    private fun maximize(index: Int, restored: Boolean = false) {
        val selected = slots.getOrNull(index) ?: return
        if (!selected.active || selected.player == null) return
        if (audioSlot != index) audioSlot = -1
        maximizedIndex = index
        maximizedKey = selected.source?.key
        pendingMaximizeKey = null
        pageGeneration += 1
        scheduleRotation()
        for (i in slots.indices) {
            if (i != index) {
                slots[i].stop(clearSource = false)
                slots[i].container.visibility = View.GONE
            }
        }
        resetGridParams()
        selected.container.visibility = View.VISIBLE
        grid.columnCount = 1
        grid.rowCount = 1
        selected.container.layoutParams = GridLayout.LayoutParams(
            GridLayout.spec(0, 1f),
            GridLayout.spec(0, 1f)
        ).apply {
            width = 0
            height = 0
        }
        selected.setMode(PlaybackMode.INDIVIDUAL)
        selected.render()
        updateBars()
        showControls(autoHide = isFullscreen)
        Log.i(
            TAG,
            "MULTI: C${index + 1} maximizada${if (restored) " restaurada" else ""}; " +
                "demais players liberados."
        )
    }

    private fun restoreGrid() {
        val previous = maximizedIndex
        val previousKey = maximizedKey ?: slots.getOrNull(previous)?.source?.key
        val previousSlot = slots.getOrNull(previous)
        maximizedIndex = -1
        maximizedKey = null
        pendingMaximizeKey = null
        val layout = currentLayout()
        val pageSize = minOf(layout.slots, preferences.activeLimit)
        val absoluteIndex = previousKey?.let { key ->
            allSources.indexOfFirst { it.key == key }
        } ?: -1
        if (absoluteIndex >= 0) {
            pageIndex = absoluteIndex / pageSize
        }
        applyLayout(preservePage = true)
        pageGeneration += 1
        val gen = pageGeneration
        val page = currentPage()
        val pageSources = itemsOnPage(allSources, page)
        val targetIndex = when {
            absoluteIndex >= 0 -> absoluteIndex % page.size
            previous in pageSources.indices -> previous
            else -> -1
        }
        val targetSource = pageSources.getOrNull(targetIndex)
        if (previousSlot != null && previousSlot.active) {
            if (targetIndex == previous) {
                previousSlot.setMode(PlaybackMode.GRID)
            } else if (targetSource != null) {
                previousSlot.stop(clearSource = true)
                slots[targetIndex].stop(clearSource = true)
                slots[targetIndex].start(targetSource, PlaybackMode.GRID)
            } else {
                previousSlot.stop(clearSource = true)
            }
        } else if (targetSource != null) {
            slots[targetIndex].stop(clearSource = true)
            slots[targetIndex].start(targetSource, PlaybackMode.GRID)
        }
        pageSources.forEachIndexed { index, source ->
            if (index == targetIndex || userStopped) return@forEachIndexed
            val slot = slots.getOrNull(index) ?: return@forEachIndexed
            if (slot.active && slot.source?.key == source.key) {
                slot.updateSource(source)
                return@forEachIndexed
            }
            handler.postDelayed({
                if (gen == pageGeneration && !userStopped && !isFinishing && index < page.size) {
                    slot.start(source, PlaybackMode.GRID)
                }
            }, index * START_STAGGER_MS)
        }
        for (i in pageSources.size until slots.size) {
            val slot = slots[i]
            if (slot.active) slot.stop(clearSource = true)
            if (slot.state != CellState.EMPTY) slot.setEmpty()
        }
        updateBars()
        showControls(autoHide = isFullscreen)
        scheduleRotation()
        Log.i(TAG, "MULTI: mosaico restaurado com reposição escalonada.")
    }

    private fun applyLayout(preservePage: Boolean) {
        val portrait = isPortrait()
        val layout = currentLayout(portrait)
        val spec = gridSpec(layout, portrait, preferences.activeLimit)
        if (!preservePage) pageIndex = 0
        val page = gridPage(allSources.size, layout, pageIndex, preferences.activeLimit)
        if (allSources.isNotEmpty()) pageIndex = page.index

        if (maximizedIndex >= 0) {
            resetGridParams()
            grid.columnCount = 1
            grid.rowCount = 1
            for (i in slots.indices) {
                val slot = slots[i]
                slot.container.visibility = if (i == maximizedIndex) View.VISIBLE else View.GONE
                slot.container.layoutParams = GridLayout.LayoutParams(
                    GridLayout.spec(0, 1f),
                    GridLayout.spec(0, 1f)
                ).apply {
                    width = 0
                    height = 0
                }
            }
            return
        }

        resetGridParams()
        grid.columnCount = spec.columns
        grid.rowCount = spec.rows
        for (i in slots.indices) {
            val slot = slots[i]
            val visible = i < spec.capacity
            slot.container.visibility = if (visible) View.VISIBLE else View.GONE
            if (!visible) slot.stop(clearSource = false)
            val row = if (visible) i / spec.columns else 0
            val col = if (visible) i % spec.columns else 0
            slot.container.layoutParams = GridLayout.LayoutParams(
                GridLayout.spec(row, 1f),
                GridLayout.spec(col, 1f)
            ).apply {
                width = 0
                height = 0
            }
        }
        updatePageBar(page)
        updateSubtitle()
    }

    private fun applyPage(preservePlayers: Boolean = true) {
        val portrait = isPortrait()
        val layout = currentLayout(portrait)
        val page = gridPage(allSources.size, layout, pageIndex, preferences.activeLimit)
        pageIndex = page.index
        val pageSources = itemsOnPage(allSources, page)
        val gen = ++pageGeneration
        if (page.size != 1) {
            slots.forEach { it.clearManualProfile() }
        }

        for (i in pageSources.indices) {
            val source = pageSources[i]
            val slot = slots[i]
            if (source.error != null) {
                slot.stop(clearSource = true)
                slot.showSourceError(source)
                continue
            }
            if (preservePlayers && slot.active && slot.source?.key == source.key) {
                slot.updateSource(source)
                continue
            }
            slot.stop(clearSource = true)
            handler.postDelayed({
                if (gen == pageGeneration && !userStopped && !isFinishing && i < pageSources.size) {
                    slots[i].start(source, PlaybackMode.GRID)
                    if (pendingMaximizeKey == source.key) {
                        handler.postDelayed({ maybeApplyPendingMaximize() }, 350L)
                    }
                }
            }, i * START_STAGGER_MS)
        }
        for (i in pageSources.size until slots.size) {
            val slot = slots[i]
            if (slot.active) slot.stop(clearSource = true)
            if (slot.state != CellState.EMPTY) slot.setEmpty()
        }

        if (userStopped) {
            for (i in pageSources.indices) {
                if (pageSources[i].error == null) slots[i].showStopped(pageSources[i])
            }
        }
        updateEmptyState()
        updatePageBar(page)
        updateSubtitle()
        updateStatsPanel()
        syncScreenOn()
        scheduleRotation()
    }

    private fun changePage(delta: Int) {
        if (maximizedIndex >= 0 || wallmountLocksInteractions) return
        val layout = currentLayout()
        val current = gridPage(allSources.size, layout, pageIndex, preferences.activeLimit)
        if (current.count <= 1) return
        val target = (current.index + delta).coerceIn(0, current.count - 1)
        if (target == current.index) return
        pageIndex = target
        applyPage(preservePlayers = true)
    }

    private fun maybeApplyPendingMaximize() {
        val pending = pendingMaximizeKey ?: return
        if (pausedForLifecycle) return
        val availableKeys = allSources
            .filter { it.error == null }
            .map { it.key }
            .toSet()
        val key = restorableMaximizedKey(pending, availableKeys, userStopped)
        if (key == null) {
            pendingMaximizeKey = null
            return
        }
        val layout = currentLayout()
        val page = gridPage(allSources.size, layout, pageIndex, preferences.activeLimit)
        val absoluteIndex = allSources.indexOfFirst { it.key == key }
        if (absoluteIndex < 0) {
            pendingMaximizeKey = null
            return
        }
        val targetPage = absoluteIndex / page.size
        if (targetPage != page.index) {
            pageIndex = targetPage
            applyPage(preservePlayers = true)
            handler.postDelayed({ maybeApplyPendingMaximize() }, START_STAGGER_MS + 300L)
            return
        }
        val index = absoluteIndex - page.startPosition
        val slot = slots.getOrNull(index) ?: return
        val source = allSources.getOrNull(absoluteIndex) ?: return
        if (source.error != null) {
            pendingMaximizeKey = null
            return
        }
        if (slot.active && slot.player != null) {
            maximize(index, restored = true)
            pendingMaximizeKey = null
        }
    }

    private fun currentLayout(portrait: Boolean = isPortrait()): GridLayoutMode =
        if (useConfiguredLayout) preferences.resolvedLayout(portrait, allSources.size)
        else defaultGridLayout(allSources.size)

    private fun currentPage(): GridPage =
        gridPage(allSources.size, currentLayout(), pageIndex, preferences.activeLimit)

    private fun nextRotationPage(): Int? {
        if (preferences.rotationSeconds == 0 || !resumed || !hasWindowFocus() || userStopped ||
            maximizedIndex >= 0 || pendingMaximizeKey != null || pausedForLifecycle || isFinishing
        ) return null
        val page = currentPage()
        return nextPlayablePage(page, allSources) { it.error == null }
    }

    private fun scheduleRotation() {
        handler.removeCallbacks(rotation)
        if (nextRotationPage() != null) {
            handler.postDelayed(rotation, preferences.rotationSeconds * 1000L)
        }
    }

    private fun syncScreenOn() {
        val keepOn = (!wallmount || preferences.wallmount.keepScreenOn) &&
            resumed && !pausedForLifecycle && !userStopped && slots.any { it.player?.isPlaying == true }
        if (keepOn) window.addFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON)
        else window.clearFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON)
    }

    private fun loadSources(initial: Boolean = false) {
        val generation = ++sourceLoadGeneration
        if (allSources.isEmpty()) {
            updateSubtitleMessage(getString(R.string.grid_subtitle_loading), R.color.hp_muted)
        }
        val requireLiveCatalog = wallmount
        loadExecutor.execute {
            val result = runCatching {
                when {
                    managedMode -> loadManagedSources(requireLiveCatalog)
                    catalogMode -> loadCatalogSources()
                    else -> loadManualSources()
                }
            }
            handler.post {
                if (generation != sourceLoadGeneration || isFinishing || isDestroyed ||
                    pausedForLifecycle
                ) {
                    return@post
                }
                result.onSuccess { sources ->
                    allSources = sources
                    if (managedMode && managedSourcesFromCache) {
                        pendingMaximizeKey = null
                    }
                    ensureInitialLayout()
                    val page = currentPage()
                    pageIndex = page.index
                    updateEmptyState()
                    if (maximizedIndex >= 0) {
                        val slot = slots.getOrNull(maximizedIndex)
                        val source = sources.firstOrNull { it.key == maximizedKey }
                        if (slot == null || source == null || source.error != null || !slot.active) {
                            slot?.stop(clearSource = true)
                            restoreGrid()
                        } else {
                            slot.updateSource(source)
                            applyLayout(preservePage = true)
                            updateBars()
                        }
                        return@post
                    }
                    applyLayout(preservePage = true)
                    applyPage(preservePlayers = !initial)
                    if (sources.isEmpty() && !manualMode()) {
                        updateSubtitleMessage(
                            getString(R.string.grid_empty_catalog),
                            R.color.hp_muted
                        )
                    }
                    if (pendingMaximizeKey != null) {
                        maybeApplyPendingMaximize()
                    }
                }.onFailure { error ->
                    handleSourceLoadFailure(error)
                }
            }
        }
    }

    private fun ensureInitialLayout() {
        if (allSources.isEmpty()) return
        val portrait = isPortrait()
        if (preferences.layoutFor(portrait) == null) {
            val layout = defaultGridLayout(allSources.size)
            preferences = if (portrait) {
                preferences.copy(portraitLayout = layout.slots)
            } else {
                preferences.copy(landscapeLayout = layout.slots)
            }
            preferenceStore.saveLayout(portrait = portrait, layout = layout)
        }
    }

    private fun loadCatalogSources(): List<GridSource> {
        return StandaloneRepository(this).use { repo ->
            val cameras = repo.cameras().associateBy { it.id }
            catalogIds.map { cameraId ->
                val camera = cameras[cameraId]
                if (camera == null) {
                    GridSource(
                        key = "standalone:$cameraId",
                        label = getString(R.string.grid_position_empty),
                        error = getString(R.string.camera_not_found)
                    )
                } else {
                    val available = repo.sources(cameraId)
                    fun resolve(role: SourceRole): RtspSession? {
                        val source = available.firstOrNull { it.role == role && it.enabled }
                            ?: return null
                        val connection = repo.resolveSource(source.id)
                        return (connection as? SourceConnection.Ready)?.let {
                            RtspSession(it.endpoint, it.credentials)
                        }
                    }
                    val main = resolve(SourceRole.MAIN) ?: resolve(SourceRole.SINGLE)
                    val sub = resolve(SourceRole.SUB)
                    val built = GridSource(
                        key = "standalone:$cameraId",
                        label = camera.name,
                        mainSession = main,
                        subSession = sub
                    )
                    if (built.availableProfiles().isEmpty()) {
                        built.error = catalogFailure(available, repo)
                    }
                    built
                }
            }
        }
    }

    private fun loadManagedSources(requireLiveCatalog: Boolean): List<GridSource> {
        val repository = ManagedRepository(this)
        val snapshot = if (requireLiveCatalog || managedTransport == ManagedTransport.HLS) repository.sync() else repository.syncOrCached()
        val managed = ManagedPlayback(repository, snapshot, managedTransport)
        managedSourcesFromCache = snapshot.fromCache
        val active = snapshot.catalog.activeById()
        return managedIds.map { cameraId ->
            val camera = active[cameraId]
            if (camera == null) {
                GridSource(
                    key = "managed:$cameraId",
                    label = getString(R.string.grid_position_empty),
                    managedId = cameraId,
                    error = getString(R.string.managed_access_removed)
                )
            } else {
                val built = GridSource(
                    key = "managed:$cameraId",
                    label = camera.name,
                    managedId = cameraId,
                    mainSession = managed.primary(camera),
                    subSession = managed.source(camera.sub)
                )
                if (built.availableProfiles().isEmpty()) {
                    built.error = getString(R.string.camera_source_missing)
                }
                built
            }
        }
    }

    private fun loadManualSources(): List<GridSource> {
        if (manualRawUrls.isBlank()) return emptyList()
        val urls = manualRawUrls
            .split(Regex("\\r?\\n|[;,](?= *rtsps?://)", RegexOption.IGNORE_CASE))
            .map { it.trim(' ') }
            .filter { it.isNotEmpty() }
        if (urls.size > MAX_SELECTED_CAMERAS) {
            throw IllegalArgumentException(getString(R.string.camera_selection_layout))
        }
        return urls.mapIndexed { index, raw ->
            val input = try {
                RtspEndpoint.parse(raw)
            } catch (_: RtspInputException) {
                return@mapIndexed GridSource(
                    key = "manual:$index",
                    label = getString(R.string.grid_position_empty),
                    error = getString(R.string.camera_endpoint_invalid)
                )
            }
            val endpoint = input.endpoint
            if (endpoint.scheme != "rtsp") {
                return@mapIndexed GridSource(
                    key = "manual:$index",
                    label = endpoint.host,
                    error = getString(R.string.camera_endpoint_invalid)
                )
            }
            val credentials = input.credentials ?: when (val record = credentialStore.load(endpoint)) {
                CredentialRead.Missing -> null
                CredentialRead.Unavailable -> {
                    return@mapIndexed GridSource(
                        key = "manual:$index",
                        label = endpoint.host,
                        error = getString(R.string.camera_credential_invalid)
                    )
                }
                is CredentialRead.Found -> record.credentials
            }
            GridSource(
                key = "manual:$index",
                label = endpoint.host,
                mainSession = RtspSession(endpoint, credentials)
            )
        }
    }

    private fun catalogFailure(
        sources: List<VideoSource>,
        repo: StandaloneRepository
    ): String {
        if (sources.isEmpty()) return getString(R.string.camera_source_missing)
        if (sources.none { it.enabled }) return getString(R.string.camera_source_disabled)
        if (sources.any {
                it.enabled && repo.resolveSource(it.id) is SourceConnection.UnsupportedTransport
            }
        ) {
            return "RTSPS indisponível"
        }
        return getString(R.string.camera_credential_invalid)
    }

    private fun handleSourceLoadFailure(error: Throwable) {
        if (error is ManagedProtocolUnavailableException) {
            showManagedAccessRemoved(error.message ?: getString(R.string.managed_protocol_unavailable))
            return
        }
        if (error is ManagedAuthException && ManagedAuthPolicy.sessionLost(error.code)) {
            showManagedAccessRemoved()
            return
        }
        val message = if (managedMode) {
            if (error is app.livedock.android.managed.ManagedOfflineException) {
                getString(R.string.grid_subtitle_offline)
            } else {
                getString(R.string.multi_load_failed)
            }
        } else {
            getString(R.string.multi_load_failed)
        }
        updateSubtitleMessage(message, R.color.hp_error)
        if (allSources.isEmpty()) {
            emptyTitle.text = getString(R.string.grid_empty_title)
            emptyMessage.text = message
            emptyButton.visibility = if (manualMode()) View.VISIBLE else View.GONE
            emptyState.visibility = View.VISIBLE
        }
        Log.i(TAG, "MULTI: falha ao carregar fontes (${error.javaClass.simpleName}).")
    }

    private fun refreshSources() {
        userStopped = false
        pausedForLifecycle = false
        managedRefreshUsed = false
        loadSources(initial = manualMode())
    }

    private fun syncManagedAccess() {
        if (!managedMode || !resumed || userStopped || allSources.isEmpty() ||
            managedSyncInFlight
        ) {
            return
        }
        managedSyncInFlight = true
        loadExecutor.execute {
            val result = runCatching { ManagedRepository(this).sync() }
            handler.post {
                managedSyncInFlight = false
                if (!resumed || isFinishing || isDestroyed) return@post
                result.onSuccess { snapshot ->
                    if (!snapshot.catalog.protocols.allows(managedTransport)) {
                        showManagedAccessRemoved(getString(R.string.managed_protocol_unavailable))
                        return@post
                    }
                    val active = snapshot.catalog.activeById()
                    var removed = 0
                    allSources.forEach { source ->
                        val cameraId = source.managedId ?: return@forEach
                        if (active.containsKey(cameraId)) return@forEach
                        if (source.error != null) return@forEach
                        source.error = getString(R.string.managed_access_removed_short)
                        removed += 1
                        val slotIndex = slots.indexOfFirst { it.source?.key == source.key }
                        val slot = slots.getOrNull(slotIndex)
                        slot?.revoke(source.error.orEmpty())
                        if (maximizedKey == source.key) {
                            maximizedKey = null
                            pendingMaximizeKey = null
                            restoreGrid()
                        }
                    }
                    if (removed > 0) {
                        updateSubtitleMessage(
                            getString(R.string.managed_selection_removed, removed),
                            R.color.hp_warn
                        )
                        updateEmptyState()
                        scheduleRotation()
                    }
                }.onFailure { error ->
                    if (error is ManagedAuthException &&
                        ManagedAuthPolicy.sessionLost(error.code)
                    ) {
                        showManagedAccessRemoved()
                    } else {
                        updateSubtitleMessage(
                            getString(R.string.grid_subtitle_offline),
                            R.color.hp_warn
                        )
                    }
                }
            }
        }
    }

    private fun showManagedAccessRemoved(message: String = getString(R.string.grid_subtitle_access_removed)) {
        if (wallmount) allSources = emptyList()
        stopAll(userInitiated = true)
        updateSubtitleMessage(message, R.color.hp_error)
        if (wallmount || allSources.isEmpty()) {
            updateEmptyState()
            emptyMessage.text = message
        }
    }

    private fun stopAll(userInitiated: Boolean) {
        pageGeneration += 1
        sourceLoadGeneration += 1
        maximizedIndex = -1
        maximizedKey = null
        pendingMaximizeKey = null
        audioSlot = -1
        slots.forEach { it.stop(clearSource = false) }
        userStopped = true
        window.clearFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON)
        handler.removeCallbacks(rotation)
        applyLayout(preservePage = true)
        if (userInitiated) {
            val page = currentPage()
            val pageSources = itemsOnPage(allSources, page)
            for (i in pageSources.indices) {
                slots[i].showStopped(pageSources[i])
            }
            for (i in pageSources.size until slots.size) {
                slots[i].setEmpty()
            }
            updateBars()
            updateSubtitleMessage(getString(R.string.grid_subtitle_stopped), R.color.hp_muted)
        }
        Log.i(TAG, "MULTI: todos os players foram liberados.")
    }

    private fun releaseForLifecycle() {
        if (maximizedIndex >= 0) {
            pendingMaximizeKey = slots.getOrNull(maximizedIndex)?.source?.key
        }
        maximizedIndex = -1
        maximizedKey = null
        pageGeneration += 1
        slots.forEach { it.stop(clearSource = false) }
        audioSlot = -1
        window.clearFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON)
        applyLayout(preservePage = true)
        Log.i(TAG, "MULTI: players liberados em segundo plano; a grade não reproduz oculta.")
    }

    private fun setupGridAudio() {
        audioVolumeValue = getSharedPreferences(PREFS, MODE_PRIVATE)
            .getFloat(KEY_AUDIO_VOLUME, 0.7f).coerceIn(0f, 1f)
    }

    private fun showVolumeDialog() {
        val seek = SeekBar(this).apply {
            max = 100
            progress = (audioVolumeValue * 100).toInt()
            contentDescription = getString(R.string.audio_volume)
        }
        val container = LinearLayout(this).apply {
            orientation = LinearLayout.VERTICAL
            setPadding(dp(20), dp(8), dp(20), dp(4))
            addView(seek)
        }
        AlertDialog.Builder(this)
            .setTitle(R.string.audio_volume)
            .setView(container)
            .setPositiveButton(R.string.grid_settings_apply) { _, _ ->
                audioVolumeValue = seek.progress.coerceIn(0, 100) / 100f
                getSharedPreferences(PREFS, MODE_PRIVATE).edit()
                    .putFloat(KEY_AUDIO_VOLUME, audioVolumeValue).apply()
                slots.getOrNull(audioSlot)?.applyVolume()
            }
            .setNegativeButton(R.string.camera_form_cancel, null)
            .show()
    }

    private fun toggleSlotAudio(index: Int) {
        val slot = slots.getOrNull(index) ?: return
        resetAutoHide()
        if (audioSlot == index) {
            slot.muteAudio()
            return
        }
        if (slot.source == null) return
        val policy = slot.playbackPolicy() ?: return
        if (!slot.hasAudio && !slot.tracksKnown) {
            Toast.makeText(this, R.string.audio_unavailable_short, Toast.LENGTH_SHORT).show()
            return
        }
        if (!slot.hasAudio && !policy.canFallbackForAudio()) {
            Toast.makeText(this, R.string.audio_unavailable_short, Toast.LENGTH_SHORT).show()
            return
        }
        slots.getOrNull(audioSlot)?.muteAudio()
        audioSlot = -1
        val decision = if (!slot.hasAudio) {
            policy.toggleAudio()
            policy.onTracksChanged(false)
        } else {
            policy.toggleAudio()
        }
        audioSlot = if (policy.audioRequested) index else -1
        slot.applyPublicDecision(decision)
    }

    private fun showGridMenu() {
        val popup = PopupMenu(this, menuButton)
        popup.menu.add(0, MENU_REFRESH, 0, R.string.grid_refresh)
        popup.menu.add(0, MENU_STOP, 1, R.string.grid_stop)
        popup.menu.add(0, MENU_SETTINGS, 2, R.string.grid_settings)
        popup.menu.add(0, MENU_STATS, 3, R.string.grid_stats).apply {
            isCheckable = true
            isChecked = preferences.showStats
        }
        popup.menu.add(0, MENU_VOLUME, 4, R.string.audio_volume)
        if (manualMode()) {
            popup.menu.add(0, MENU_MANUAL_URLS, 5, R.string.grid_manual_title)
        }
        popup.menu.add(0, MENU_ABOUT, 6, R.string.about_title)
        popup.menu.add(0, MENU_UPDATES, 7, R.string.update_menu)
        popup.setOnMenuItemClickListener { item ->
            when (item.itemId) {
                MENU_REFRESH -> refreshSources()
                MENU_STOP -> stopAll(userInitiated = true)
                MENU_SETTINGS -> {
                    if (preferences.wallmount.enabled) kioskPin.authorize(::showSettingsDialog, unlockWindowSeconds = preferences.wallmount.unlockSeconds)
                    else showSettingsDialog()
                }
                MENU_STATS -> toggleStats()
                MENU_VOLUME -> showVolumeDialog()
                MENU_MANUAL_URLS -> showManualDialog()
                MENU_ABOUT -> startActivity(android.content.Intent(this, AboutActivity::class.java))
                MENU_UPDATES -> startActivity(Intent(this, UpdateActivity::class.java))
            }
            true
        }
        popup.show()
    }

    private fun isPinned(): Boolean =
        getSystemService(ActivityManager::class.java)?.lockTaskModeState == ActivityManager.LOCK_TASK_MODE_PINNED

    private fun showWallmountControls() {
        kioskPin.authorize({
            val actions = listOf(
                R.string.grid_settings to ::showSettingsDialog,
                R.string.grid_layout_description to {
                    if (maximizedIndex >= 0) restoreGrid()
                    showLayoutDialog()
                },
                R.string.grid_refresh to ::refreshSources,
                (if (isPinned()) R.string.kiosk_unpin_screen else R.string.kiosk_pin_screen) to ::toggleScreenPinning,
                R.string.wallmount_lock_controls to {
                    kioskPin.clearAuthorization()
                    Toast.makeText(this, R.string.wallmount_controls_locked, Toast.LENGTH_SHORT).show()
                },
                R.string.wallmount_exit to ::exitWallmount
            )
            AlertDialog.Builder(this)
                .setTitle(R.string.wallmount_controls)
                .setItems(actions.map { getString(it.first) }.toTypedArray()) { _, index -> actions[index].second() }
                .setNegativeButton(R.string.camera_form_cancel, null)
                .show()
        }, unlockWindowSeconds = preferences.wallmount.unlockSeconds)
    }

    private fun maybeRequestPinning() {
        if (!wallmount || !preferences.wallmount.pinScreen) return
        val manager = getSystemService(ActivityManager::class.java) ?: return
        if (manager.lockTaskModeState == ActivityManager.LOCK_TASK_MODE_PINNED ||
            manager.lockTaskModeState == ActivityManager.LOCK_TASK_MODE_LOCKED
        ) {
            pinningRequested = true
            return
        }
        if (pinningRequested) return
        pinningRequested = true
        requestScreenPinning()
    }

    private fun requestScreenPinning() {
        val manager = getSystemService(ActivityManager::class.java)
        if (manager?.lockTaskModeState == ActivityManager.LOCK_TASK_MODE_PINNED) {
            Toast.makeText(this, R.string.kiosk_already_pinned, Toast.LENGTH_SHORT).show()
            return
        }
        if (manager == null || manager.lockTaskModeState != ActivityManager.LOCK_TASK_MODE_NONE) {
            Toast.makeText(this, R.string.kiosk_pin_unavailable, Toast.LENGTH_LONG).show()
            return
        }
        // No Device Owner or whitelist is required: this enters Android screen
        // pinning, where the system itself asks for confirmation.
        runCatching { startLockTask() }.onFailure {
            Toast.makeText(this, R.string.kiosk_pin_unavailable, Toast.LENGTH_LONG).show()
        }
    }

    private fun toggleScreenPinning() {
        val manager = getSystemService(ActivityManager::class.java)
        if (manager?.lockTaskModeState == ActivityManager.LOCK_TASK_MODE_PINNED) {
            runCatching { stopLockTask() }.onFailure {
                Toast.makeText(this, R.string.kiosk_unpin_failed, Toast.LENGTH_LONG).show()
            }
        } else {
            // Let the controls dialog finish dismissing before asking the
            // system to enter screen pinning.
            window.decorView.postDelayed({ requestScreenPinning() }, 600)
        }
    }

    private fun exitWallmount() {
        val manager = getSystemService(ActivityManager::class.java)
        if (manager?.lockTaskModeState == ActivityManager.LOCK_TASK_MODE_LOCKED) {
            Toast.makeText(this, R.string.kiosk_unpin_first, Toast.LENGTH_LONG).show()
            return
        }
        if (manager?.lockTaskModeState == ActivityManager.LOCK_TASK_MODE_PINNED) {
            // The PIN dialog already authorized this exit. Leave screen pinning
            // without trapping the user in the app.
            runCatching { stopLockTask() }.onFailure {
                Toast.makeText(this, R.string.kiosk_unpin_failed, Toast.LENGTH_LONG).show()
                return
            }
        }
        kioskPin.clearAuthorization()
        stopAll(userInitiated = true)
        finish()
    }

    private fun toggleStats() {
        preferences = preferences.copy(showStats = !preferences.showStats)
        preferenceStore.save(preferences)
        updateStatsPanel()
        updateBars()
        updateGridPadding()
    }

    private fun showLayoutDialog() {
        if (maximizedIndex >= 0) restoreGrid()
        val view = layoutInflater.inflate(R.layout.dialog_grid_layout, null)
        val orientation = view.findViewById<RadioGroup>(R.id.grid_layout_orientation)
        val landscape = view.findViewById<Spinner>(R.id.grid_layout_landscape)
        val portrait = view.findViewById<Spinner>(R.id.grid_layout_portrait)
        val adapter = ArrayAdapter(
            this,
            android.R.layout.simple_spinner_item,
            GridLayoutMode.entries.map(::layoutLabel)
        ).apply { setDropDownViewResource(android.R.layout.simple_spinner_dropdown_item) }
        landscape.adapter = adapter
        portrait.adapter = adapter
        landscape.setSelection(GridLayoutMode.entries.indexOf(
            preferences.resolvedLayout(portrait = false, allSources.size)
        ))
        portrait.setSelection(GridLayoutMode.entries.indexOf(
            preferences.resolvedLayout(portrait = true, allSources.size)
        ))
        orientation.check(
            when (preferences.orientation) {
                GridOrientationPreference.PORTRAIT -> R.id.grid_orientation_portrait
                GridOrientationPreference.LANDSCAPE -> R.id.grid_orientation_landscape
                GridOrientationPreference.AUTO -> R.id.grid_orientation_auto
            }
        )
        AlertDialog.Builder(this)
            .setTitle(R.string.grid_layout_description)
            .setView(view)
            .setPositiveButton(R.string.grid_settings_apply) { _, _ ->
                val newOrientation = when (orientation.checkedRadioButtonId) {
                    R.id.grid_orientation_portrait -> GridOrientationPreference.PORTRAIT
                    R.id.grid_orientation_landscape -> GridOrientationPreference.LANDSCAPE
                    else -> GridOrientationPreference.AUTO
                }
                preferences = preferences.copy(
                    landscapeLayout = GridLayoutMode.entries[landscape.selectedItemPosition].slots,
                    portraitLayout = GridLayoutMode.entries[portrait.selectedItemPosition].slots,
                    orientation = newOrientation
                )
                preferenceStore.save(preferences)
                useConfiguredLayout = true
                pageIndex = 0
                applyOrientationPreference()
                applyLayout(preservePage = false)
                applyPage(preservePlayers = true)
                updateSubtitleMessage(getString(R.string.grid_settings_saved), R.color.hp_muted)
            }
            .setNegativeButton(R.string.camera_form_cancel, null)
            .show()
    }

    private fun showSettingsDialog() {
        val view = layoutInflater.inflate(R.layout.dialog_grid_settings, null)
        val showNames = view.findViewById<CheckBox>(R.id.settings_show_names)
        val showIndicators = view.findViewById<CheckBox>(R.id.settings_show_indicators)
        val showStats = view.findViewById<CheckBox>(R.id.settings_show_stats)
        val startFullscreen = view.findViewById<CheckBox>(R.id.settings_start_fullscreen)
        val autoOpen = view.findViewById<CheckBox>(R.id.settings_auto_open)
        val fit = view.findViewById<android.widget.RadioButton>(R.id.settings_fit_fit)
        val crop = view.findViewById<android.widget.RadioButton>(R.id.settings_fit_crop)
        val reset = view.findViewById<Button>(R.id.settings_reset)
        val performance = view.findViewById<Spinner>(R.id.settings_performance)
        val rotationEnabled = view.findViewById<CheckBox>(R.id.settings_rotation_enabled)
        val rotationInput = view.findViewById<android.widget.EditText>(R.id.settings_rotation_input)
        val rotationChips = mapOf(
            5 to view.findViewById<Button>(R.id.settings_rotation_5),
            15 to view.findViewById<Button>(R.id.settings_rotation_15),
            30 to view.findViewById<Button>(R.id.settings_rotation_30),
            60 to view.findViewById<Button>(R.id.settings_rotation_60),
            120 to view.findViewById<Button>(R.id.settings_rotation_120)
        )
        val wallmountEnabled = view.findViewById<CheckBox>(R.id.settings_wallmount_enabled)
        val wallmountSelection = view.findViewById<CheckBox>(R.id.settings_wallmount_selection)
        val wallmountLayout = view.findViewById<CheckBox>(R.id.settings_wallmount_layout)
        val wallmountScreen = view.findViewById<CheckBox>(R.id.settings_wallmount_screen)
        val wallmountPinScreen = view.findViewById<CheckBox>(R.id.settings_wallmount_pin_screen)
        val wallmountControls = view.findViewById<CheckBox>(R.id.settings_wallmount_hide)
        val wallmountLock = view.findViewById<CheckBox>(R.id.settings_wallmount_lock)
        val wallmountMaximize = view.findViewById<CheckBox>(R.id.settings_wallmount_maximize)
        view.findViewById<Button>(R.id.settings_wallmount_pin).setOnClickListener { kioskPin.configure() }

        performance.adapter = ArrayAdapter.createFromResource(this, R.array.grid_performance_profiles,
            android.R.layout.simple_spinner_item).apply { setDropDownViewResource(android.R.layout.simple_spinner_dropdown_item) }
        rotationInput.filters = arrayOf(android.text.InputFilter.LengthFilter(3))
        for ((seconds, button) in rotationChips) {
            button.setOnClickListener {
                rotationEnabled.isChecked = true
                rotationInput.setText(seconds.toString())
            }
        }
        fun rotationValue(): Int = rotationInput.text.toString().toIntOrNull()
            ?.coerceIn(MIN_ROTATION_SECONDS, MAX_ROTATION_SECONDS)
            ?: DEFAULT_ROTATION_SECONDS

        fun bindControls(values: GridPreferences) {
            showNames.isChecked = values.showNames
            showIndicators.isChecked = values.showIndicators
            showStats.isChecked = values.showStats
            startFullscreen.isChecked = values.startFullscreen
            autoOpen.isChecked = values.autoOpenGrid
            performance.setSelection(PERFORMANCE_LIMITS.indexOf(values.activeLimit).coerceAtLeast(0))
            rotationEnabled.isChecked = values.rotationSeconds > 0
            rotationInput.setText(
                (values.rotationSeconds.takeIf { it > 0 } ?: values.rotationValue).toString()
            )
            wallmountEnabled.isChecked = values.wallmount.enabled
            wallmountSelection.isChecked = values.wallmount.restoreSelection
            wallmountLayout.isChecked = values.wallmount.restoreLayout
            wallmountScreen.isChecked = values.wallmount.keepScreenOn
            wallmountPinScreen.isChecked = values.wallmount.pinScreen
            wallmountControls.isChecked = values.wallmount.hideControls
            wallmountLock.isChecked = values.wallmount.blockInteractions
            wallmountMaximize.isChecked = values.wallmount.allowMaximize
            if (values.fitMode == GridFitMode.CROP) crop.isChecked = true else fit.isChecked = true
        }

        bindControls(preferences)
        reset.setOnClickListener {
            bindControls(
                GridPreferences(
                    landscapeLayout = preferences.landscapeLayout,
                    portraitLayout = preferences.portraitLayout,
                    orientation = preferences.orientation
                )
            )
        }

        AlertDialog.Builder(this)
            .setTitle(R.string.grid_settings_title)
            .setView(view)
            .setPositiveButton(R.string.grid_settings_apply) { _, _ ->
                val values = GridPreferences(
                    landscapeLayout = preferences.landscapeLayout,
                    portraitLayout = preferences.portraitLayout,
                    orientation = preferences.orientation,
                    showNames = showNames.isChecked,
                    showIndicators = showIndicators.isChecked,
                    showStats = showStats.isChecked,
                    startFullscreen = startFullscreen.isChecked,
                    fitMode = if (crop.isChecked) GridFitMode.CROP else GridFitMode.FIT,
                    autoOpenGrid = autoOpen.isChecked,
                    activeLimit = PERFORMANCE_LIMITS[performance.selectedItemPosition],
                    rotationSeconds = if (rotationEnabled.isChecked) rotationValue() else 0,
                    rotationValue = rotationValue(),
                    wallmount = WallmountPreferences(
                        enabled = wallmountEnabled.isChecked,
                        restoreSelection = wallmountSelection.isChecked,
                        restoreLayout = wallmountLayout.isChecked,
                        keepScreenOn = wallmountScreen.isChecked,
                        pinScreen = wallmountPinScreen.isChecked,
                        unlockSeconds = preferences.wallmount.unlockSeconds,
                        hideControls = wallmountControls.isChecked,
                        blockInteractions = wallmountLock.isChecked,
                        allowMaximize = wallmountMaximize.isChecked
                    )
                )
                val wasWallmount = wallmount
                val wasPinScreen = preferences.wallmount.pinScreen
                preferences = values
                preferenceStore.save(values)
                applyPreferences(wasWallmount, wasPinScreen)
            }
            .setNegativeButton(R.string.camera_form_cancel, null)
            .show()
    }

    private fun applyPreferences(wasWallmount: Boolean, wasPinScreen: Boolean) {
        useConfiguredLayout = !wallmount || preferences.wallmount.restoreLayout
        if (maximizedIndex >= 0) {
            maximizedIndex = -1
            maximizedKey = null
            pendingMaximizeKey = null
            slots.forEach { it.stop(clearSource = true) }
        }
        if (wallmount || wasWallmount) {
            isFullscreen = wallmount || preferences.startFullscreen
            applySystemUi()
            showControls(autoHide = isFullscreen)
        }
        slots.forEach {
            it.setFitMode(preferences.fitMode)
            it.render()
        }
        applyOrientationPreference()
        applyLayout(preservePage = true)
        if (wallmount && !wasWallmount && managedMode) {
            slots.forEach { it.stop(clearSource = true) }
            pageGeneration += 1
            allSources = emptyList()
            updateEmptyState()
            refreshSources()
        } else {
            applyPage(preservePlayers = true)
        }
        updateStatsPanel()
        updateBars()
        updateSubtitleMessage(getString(R.string.grid_settings_saved), R.color.hp_muted)
        if (wallmount && preferences.wallmount.pinScreen && (!wasWallmount || !wasPinScreen)) {
            pinningRequested = false
            window.decorView.postDelayed({ maybeRequestPinning() }, 400)
        }
        scheduleRotation()
    }

    private fun applyOrientationPreference() {
        requestedOrientation = when (preferences.orientation) {
            GridOrientationPreference.AUTO -> ActivityInfo.SCREEN_ORIENTATION_SENSOR
            GridOrientationPreference.PORTRAIT -> ActivityInfo.SCREEN_ORIENTATION_PORTRAIT
            GridOrientationPreference.LANDSCAPE -> ActivityInfo.SCREEN_ORIENTATION_LANDSCAPE
        }
    }

    private fun toggleFullscreen() {
        isFullscreen = !isFullscreen
        controlsVisible = true
        applySystemUi()
        updateBars()
        updateGridPadding()
        updateStatsPanel()
        if (isFullscreen) {
            showControls(autoHide = true)
        } else {
            showControls(autoHide = false)
        }
    }

    private fun showControls(autoHide: Boolean) {
        if (wallmountHidesControls) {
            hideControls()
            return
        }
        if (!isFullscreen) {
            wallmountButton.visibility = View.GONE
            topBar.visibility = View.VISIBLE
            controlsVisible = true
            slots.forEach { it.render() }
            updatePageBar(currentPage())
            updateStatsPanel()
            updateGridPadding()
            return
        }
        controlsVisible = true
        wallmountButton.visibility = View.GONE
        topBar.visibility = View.VISIBLE
        slots.forEach { it.render() }
        updateBars()
        updatePageBar(currentPage())
        updateStatsPanel()
        topBar.requestLayout()
        updateGridPadding()
        handler.post {
            topBar.requestLayout()
            updateGridPadding()
        }
        if (autoHide) scheduleAutoHide()
    }

    private fun hideControls() {
        if (!isFullscreen) return
        autoHide?.let(handler::removeCallbacks)
        autoHide = null
        controlsVisible = false
        wallmountButton.visibility = if (wallmount) View.VISIBLE else View.GONE
        topBar.visibility = View.GONE
        statsPanel.visibility = View.GONE
        updatePageBar(currentPage())
        slots.forEach { it.render() }
        grid.requestLayout()
        updateGridPadding()
    }

    private fun scheduleAutoHide() {
        autoHide?.let(handler::removeCallbacks)
        if (!isFullscreen) return
        val runnable = Runnable {
            if (isFullscreen && controlsVisible) hideControls()
        }
        autoHide = runnable
        handler.postDelayed(runnable, CONTROL_HIDE_DELAY_MS)
    }

    private fun resetAutoHide() {
        autoHide?.let(handler::removeCallbacks)
        if (isFullscreen && controlsVisible) scheduleAutoHide()
    }

    private fun applySystemUi() {
        val controller = WindowInsetsControllerCompat(window, window.decorView)
        if (isFullscreen) {
            WindowCompat.setDecorFitsSystemWindows(window, false)
            controller.hide(WindowInsetsCompat.Type.systemBars())
            controller.systemBarsBehavior =
                WindowInsetsControllerCompat.BEHAVIOR_SHOW_TRANSIENT_BARS_BY_SWIPE
        } else {
            WindowCompat.setDecorFitsSystemWindows(window, true)
            controller.show(WindowInsetsCompat.Type.systemBars())
        }
        window.statusBarColor = getColor(R.color.hp_bg)
        window.navigationBarColor = getColor(R.color.hp_bg)
    }

    private fun updateGridPadding() {
        grid.post {
            grid.setPadding(0, if (isFullscreen) 0 else topBar.height, 0, 0)
        }
    }

    private fun updateBars() {
        fullscreenButton.setImageResource(
            if (isFullscreen) R.drawable.ic_fullscreen_exit else R.drawable.ic_fullscreen
        )
        fullscreenButton.contentDescription = getString(
            if (isFullscreen) R.string.grid_fullscreen_exit else R.string.grid_fullscreen_enter
        )
        val maximized = maximizedIndex >= 0
        wallmountButton.visibility = if (wallmount && !controlsVisible) View.VISIBLE else View.GONE
        fullscreenButton.visibility = if (wallmount) View.GONE else View.VISIBLE
        layoutButton.visibility = if (maximized) View.GONE else View.VISIBLE
        backButton.contentDescription = getString(
            if (maximized) R.string.grid_restore_description else R.string.grid_back_description
        )
        titleText.text = when {
            maximized -> slots.getOrNull(maximizedIndex)?.source?.label
                ?: getString(R.string.grid_title_maximized)
            managedMode -> getString(R.string.grid_title_managed)
            else -> getString(R.string.grid_title)
        }
        updateSubtitle()
        updatePageBar(currentPage())
        updateProfileButton()
        updateStatsPanel()
    }

    private fun profileTargetSlot(): Slot? {
        if (maximizedIndex >= 0) return slots.getOrNull(maximizedIndex)
        if (currentPage().size == 1) return slots.getOrNull(0)
        return null
    }

    private fun updateProfileButton() {
        if (!::profileButton.isInitialized) return
        val slot = profileTargetSlot()?.takeIf { it.active }
        val policy = slot?.playbackPolicy()
        val effective = policy?.effective
        if (slot == null || policy == null || effective == null) {
            profileButton.visibility = View.GONE
            return
        }
        profileButton.visibility = View.VISIBLE
        val canToggle = policy.canToggleProfile()
        profileButton.text = if (canToggle) {
            getString(R.string.grid_profile_toggle, profileLabel(effective))
        } else {
            profileLabel(effective)
        }
        profileButton.isEnabled = canToggle
        profileButton.alpha = if (canToggle) 1f else 0.55f
        profileButton.contentDescription = if (canToggle) {
            getString(R.string.grid_profile_toggle_description, profileLabel(effective))
        } else {
            getString(R.string.grid_profile_single_description, profileLabel(effective))
        }
    }

    private fun toggleProfileForCurrentView() {
        val slot = profileTargetSlot() ?: return
        val policy = slot.playbackPolicy() ?: return
        val current = policy.effective ?: return
        val next = policy.other(current) ?: return
        slot.applyPublicDecision(policy.requestManual(next))
        updateProfileButton()
    }

    private fun updateSubtitle() {
        val override = subtitleOverride
        if (override != null) {
            subtitleText.text = override
            subtitleText.setTextColor(getColor(subtitleOverrideColor))
            return
        }
        val maximized = maximizedIndex >= 0
        subtitleText.text = when {
            maximized -> getString(R.string.grid_restore)
            userStopped -> getString(R.string.grid_subtitle_stopped)
            allSources.isEmpty() -> ""
            else -> {
                val page = currentPage()
                val active = minOf(allSources.size - page.startPosition, page.size)
                    .coerceAtLeast(0)
                if (page.count > 1) {
                    getString(
                        R.string.grid_subtitle_page,
                        cameraCountLabel(allSources.size),
                        page.index + 1,
                        page.count
                    )
                } else {
                    getString(
                        R.string.grid_subtitle_count,
                        cameraCountLabel(allSources.size),
                        activePlayersLabel(active)
                    )
                }
            }
        }
        subtitleText.setTextColor(getColor(R.color.hp_muted))
    }

    private fun updateSubtitleMessage(message: String, colorRes: Int) {
        subtitleOverride = message
        subtitleOverrideColor = colorRes
        subtitleText.text = message
        subtitleText.setTextColor(getColor(colorRes))
        subtitleReset?.let(handler::removeCallbacks)
        val runnable = Runnable {
            subtitleOverride = null
            subtitleReset = null
            updateSubtitle()
        }
        subtitleReset = runnable
        handler.postDelayed(runnable, SUBTITLE_RESET_MS)
    }

    private fun updatePageBar(page: GridPage) {
        val visible = !wallmountLocksInteractions && maximizedIndex < 0 && page.count > 1 &&
            (!isFullscreen || controlsVisible)
        val visibility = if (visible) View.VISIBLE else View.GONE
        pagePrev.visibility = visibility
        pageText.visibility = visibility
        pageNext.visibility = visibility
        if (!visible) return
        pagePrev.isEnabled = page.hasPrevious
        pageNext.isEnabled = page.hasNext
        pagePrev.alpha = if (page.hasPrevious) 1f else 0.3f
        pageNext.alpha = if (page.hasNext) 1f else 0.3f
        pageText.text = getString(R.string.grid_page_status, page.index + 1, page.count)
        val active = minOf(page.size, allSources.size - page.startPosition).coerceAtLeast(0)
        pageText.contentDescription = getString(
            R.string.grid_page_summary,
            page.index + 1,
            page.count,
            activePlayersLabel(active)
        )
        updateProfileButton()
    }

    private fun updateEmptyState() {
        val empty = allSources.isEmpty()
        emptyState.visibility = if (empty) View.VISIBLE else View.GONE
        if (!empty) return
        emptyTitle.text = getString(R.string.grid_empty_title)
        emptyMessage.text = getString(
            if (manualMode()) R.string.grid_empty_manual else R.string.grid_empty_catalog
        )
        emptyButton.visibility = if (manualMode()) View.VISIBLE else View.GONE
    }

    private fun updateStatsPanel() {
        if (!preferences.showStats || (isFullscreen && !controlsVisible)) {
            statsPanel.visibility = View.GONE
            return
        }
        statsPanel.visibility = View.VISIBLE
        val available = resources.displayMetrics.widthPixels - dp(24)
        val targetWidth = minOf(dp(300), available.coerceAtLeast(dp(180)))
        if (statsPanel.layoutParams.width != targetWidth) {
            statsPanel.layoutParams = statsPanel.layoutParams.apply { width = targetWidth }
        }
        val page = currentPage()
        val pageSources = itemsOnPage(allSources, page)
        if (pageSources.isEmpty()) {
            statsText.text = getString(R.string.grid_stats_empty)
            return
        }
        val lines = pageSources.mapIndexedNotNull { index, source ->
            val slot = slots.getOrNull(index) ?: return@mapIndexedNotNull null
            if (maximizedIndex >= 0 && index != maximizedIndex) return@mapIndexedNotNull null
            if (!slot.active && slot.state == CellState.EMPTY) return@mapIndexedNotNull null
            getString(
                R.string.grid_stats_line,
                index + 1,
                source.label,
                slot.profileLabel(),
                slot.stateLabel(),
                slot.codecLabel(),
                slot.averageFps,
                slot.dropped,
                slot.reconnects
            )
        }
        statsText.text = if (lines.isEmpty()) {
            getString(R.string.grid_stats_empty)
        } else {
            lines.joinToString("\n")
        }
    }

    private fun startLoops() {
        if (watchdogRunnable != null || uiRunnable != null) return
        val watchdog = object : Runnable {
            override fun run() {
                val now = SystemClock.elapsedRealtime()
                slots.forEach { it.checkWatchdog(now) }
                handler.postDelayed(this, WATCHDOG_INTERVAL_MS)
            }
        }
        watchdogRunnable = watchdog
        handler.postDelayed(watchdog, WATCHDOG_INTERVAL_MS)

        val ui = object : Runnable {
            override fun run() {
                val now = SystemClock.elapsedRealtime()
                if (preferences.showStats) {
                    if (now - lastStatsUpdate >= 1_000L) {
                        lastStatsUpdate = now
                        updateStatsPanel()
                        slots.forEach { it.maybeLogStats(now) }
                    }
                }
                handler.postDelayed(this, 1_000L)
            }
        }
        uiRunnable = ui
        handler.post(ui)
    }

    private fun stopLoops() {
        watchdogRunnable?.let(handler::removeCallbacks)
        uiRunnable?.let(handler::removeCallbacks)
        watchdogRunnable = null
        uiRunnable = null
    }

    private fun showManualDialog() {
        val input = EditText(this).apply {
            hint = getString(R.string.multi_hint)
            setText(manualRawUrls)
            inputType = android.text.InputType.TYPE_CLASS_TEXT or
                android.text.InputType.TYPE_TEXT_FLAG_MULTI_LINE or
                android.text.InputType.TYPE_TEXT_VARIATION_URI
            minLines = 3
            maxLines = 6
            setTextColor(getColor(R.color.hp_text))
            setHintTextColor(getColor(R.color.hp_muted))
            setPadding(dp(12), dp(10), dp(12), dp(10))
        }
        val container = FrameLayout(this).apply {
            setPadding(dp(20), dp(8), dp(20), 0)
            addView(
                input,
                FrameLayout.LayoutParams(
                    FrameLayout.LayoutParams.MATCH_PARENT,
                    FrameLayout.LayoutParams.WRAP_CONTENT
                )
            )
        }
        AlertDialog.Builder(this)
            .setTitle(R.string.grid_manual_title)
            .setView(container)
            .setPositiveButton(R.string.grid_manual_connect) { _, _ ->
                manualRawUrls = input.text.toString().trim()
                userStopped = false
                pausedForLifecycle = false
                pageIndex = 0
                loadSources(initial = true)
            }
            .setNegativeButton(R.string.camera_form_cancel, null)
            .show()
    }

    private fun handleBack() {
        when {
            maximizedIndex >= 0 -> restoreGrid()
            wallmount -> showWallmountControls()
            isFullscreen -> toggleFullscreen()
            else -> {
                stopAll(userInitiated = true)
                finish()
            }
        }
    }

    override fun onConfigurationChanged(newConfig: Configuration) {
        super.onConfigurationChanged(newConfig)
        applyLayout(preservePage = true)
        if (maximizedIndex < 0) applyPage(preservePlayers = true)
        updateGridPadding()
        updateBars()
    }

    override fun onWindowFocusChanged(hasFocus: Boolean) {
        super.onWindowFocusChanged(hasFocus)
        scheduleRotation()
        if (hasFocus && isFullscreen) {
            val controller = WindowInsetsControllerCompat(window, window.decorView)
            controller.hide(WindowInsetsCompat.Type.systemBars())
            controller.systemBarsBehavior =
                WindowInsetsControllerCompat.BEHAVIOR_SHOW_TRANSIENT_BARS_BY_SWIPE
        }
    }

    override fun onResume() {
        super.onResume()
        resumed = true
        scheduleRotation()
        startLoops()
        if (managedMode) {
            handler.removeCallbacks(managedSyncRunnable)
            handler.postDelayed(managedSyncRunnable, MANAGED_SYNC_INTERVAL_MS)
        }
        if (!resumedBefore) {
            resumedBefore = true
            return
        }
        if (pausedForLifecycle && !userStopped) {
            pausedForLifecycle = false
            managedRefreshUsed = false
            loadSources(initial = false)
        }
    }

    override fun onStop() {
        resumed = false
        handler.removeCallbacks(rotation)
        stopLoops()
        handler.removeCallbacks(managedSyncRunnable)
        if (!isChangingConfigurations) {
            pausedForLifecycle = true
            releaseForLifecycle()
        }
        super.onStop()
    }

    override fun onSaveInstanceState(outState: Bundle) {
        outState.putInt(STATE_PAGE, pageIndex)
        outState.putString(STATE_MAXIMIZED, maximizedKey ?: pendingMaximizeKey)
        outState.putBoolean(STATE_FULLSCREEN, isFullscreen)
        outState.putBoolean(STATE_STOPPED, userStopped)
        outState.putBoolean(STATE_CONFIGURED_LAYOUT, useConfiguredLayout)
        outState.putString(STATE_MANUAL_URLS, sanitizedManualUrls())
        super.onSaveInstanceState(outState)
    }

    override fun onDestroy() {
        pageGeneration += 1
        sourceLoadGeneration += 1
        stopLoops()
        loadExecutor.shutdownNow()
        handler.removeCallbacksAndMessages(null)
        slots.forEach { it.stop(clearSource = true) }
        super.onDestroy()
    }

    @Deprecated("Compatibilidade com Android 12")
    override fun onBackPressed() {
        handleBack()
    }

    private fun manualMode(): Boolean = !catalogMode && !managedMode

    private fun isPortrait(): Boolean =
        resources.configuration.orientation == Configuration.ORIENTATION_PORTRAIT

    /**
     * Saves manual endpoints without inline credentials. Saved credentials stay
     * in the endpoint-scoped CredentialStore; the user may need to re-enter a
     * password that existed only inside the URL.
     */
    private fun sanitizedManualUrls(): String {
        if (!manualMode() || manualRawUrls.isBlank()) return ""
        return manualRawUrls
            .split(Regex("\\r?\\n|[;,](?= *rtsps?://)", RegexOption.IGNORE_CASE))
            .mapNotNull { raw ->
                runCatching { RtspEndpoint.parse(raw.trim(' ')).endpoint.url }.getOrNull()
            }
            .joinToString("\n")
    }

    private fun cameraCountLabel(count: Int): String =
        resources.getQuantityString(R.plurals.grid_cameras_count, count, count)

    private fun activePlayersLabel(count: Int): String =
        resources.getQuantityString(R.plurals.grid_players_active, count, count)

    private fun dp(value: Int): Int = TypedValue.applyDimension(
        TypedValue.COMPLEX_UNIT_DIP,
        value.toFloat(),
        resources.displayMetrics
    ).toInt()

    private fun resetGridParams() {
        for (slot in slots) {
            val params = GridLayout.LayoutParams(
                GridLayout.spec(0, 1f),
                GridLayout.spec(0, 1f)
            )
            params.width = 0
            params.height = 0
            slot.container.layoutParams = params
        }
    }

    private inner class Slot(
        val index: Int,
        val container: FrameLayout,
        val aspect: AspectRatioFrameLayout,
        val surface: SurfaceView,
        val overlay: LinearLayout,
        val name: TextView,
        val stateText: TextView,
        val statusDot: View,
        val audioButton: ImageButton,
        val emptyText: TextView
    ) {
        var player: ExoPlayer? = null
        var source: GridSource? = null
        var active = false
        var hasAudio = false
        var tracksKnown = false
        var state: CellState = CellState.EMPTY
        var stateDetail: String? = null
        var decoder: String? = null
        var counters: DecoderCounters? = null
        var codedWidth = 0
        var codedHeight = 0
        var videoWidth = 0
        var videoHeight = 0
        var rendered = 0L
        var dropped = 0L
        var averageFps = 0.0
        var reconnects = 0
        var errors = 0

        private var lastRendered = 0
        private var firstFrameMs = -1L
        private var firstFrameAt = 0L
        private var lastFrameAt = 0L
        private var connectStartedAt = 0L
        private var bufferingSince = 0L
        private var stableSince = 0L
        private var lastStatsLog = 0L
        private var currentProfile: StreamProfile? = null
        private var policy: PlaybackProfilePolicy? = null
        private var transitionPending = false
        private var playerListener: Player.Listener? = null
        private var analyticsListener: AnalyticsListener? = null
        private val callbackGate = CallbackGate()
        private var reconnectRunnable: Runnable? = null
        private val reconnectBackoff = ReconnectBackoff()
        private var lastCodecs: String? = null
        private var lastVideoMime: String? = null

        fun playbackPolicy(): PlaybackProfilePolicy? = policy

        private fun targetForProfileButton(): Boolean =
            (maximizedIndex >= 0 && maximizedIndex == index) ||
                (maximizedIndex < 0 && currentPage().size == 1 && index == 0)

        fun start(source: GridSource, mode: PlaybackMode) {
            stopPlayer(clearSource = true)
            this.source = source
            name.text = source.label.ifBlank { getString(R.string.grid_position_empty) }
            container.visibility = View.VISIBLE
            aspect.clearVideoAspect()
            resetAllMetrics()
            if (source.error != null) {
                showSourceError(source)
                return
            }
            val profiles = source.availableProfiles()
            if (profiles.isEmpty()) {
                source.error = getString(R.string.camera_source_missing)
                showSourceError(source)
                return
            }
            val created = PlaybackProfilePolicy(mode, profiles)
            policy = created
            reconnectBackoff.reset()
            applyDecision(created.start(), resetBackoff = true)
        }

        fun updateSource(source: GridSource) {
            val oldProfiles = this.source?.availableProfiles() ?: emptySet()
            val newProfiles = source.availableProfiles()
            this.source = source
            name.text = source.label
            if (active && policy != null && oldProfiles != newProfiles) {
                start(
                    source,
                    if (maximizedIndex == index) PlaybackMode.INDIVIDUAL else PlaybackMode.GRID
                )
                return
            }
            render()
        }

        fun setMode(mode: PlaybackMode) {
            val current = policy ?: return
            applyDecision(current.setMode(mode), resetBackoff = true)
        }

        fun clearManualProfile() {
            val current = policy ?: return
            if (current.manualProfile == null) return
            applyDecision(current.clearManual(), resetBackoff = false)
        }

        fun stop(clearSource: Boolean) {
            stopPlayer(clearSource = clearSource)
            if (clearSource) {
                setEmpty()
            } else {
                setState(CellState.STOPPED)
            }
        }

        fun muteAudio() {
            val current = policy ?: run {
                if (audioSlot == index) audioSlot = -1
                updateAudioButton()
                return
            }
            if (audioSlot == index) audioSlot = -1
            applyDecision(current.disableAudio(), resetBackoff = false)
            updateAudioButton()
        }

        fun applyPublicDecision(decision: PlaybackDecision) {
            applyDecision(decision, resetBackoff = false)
            updateAudioButton()
        }

        fun revoke(message: String) {
            active = false
            transitionPending = false
            if (audioSlot == index) audioSlot = -1
            cancelReconnect()
            releasePlayerOnly()
            policy = null
            currentProfile = null
            source?.error = message
            setState(CellState.ERROR, message)
            if (slots.none { it.active }) {
                window.clearFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON)
            }
        }

        fun showSourceError(source: GridSource) {
            this.source = source
            name.text = source.label.ifBlank { getString(R.string.grid_position_empty) }
            setState(CellState.ERROR, source.error)
            updateAudioButton()
        }

        fun showStopped(source: GridSource?) {
            if (source != null) {
                this.source = source
                name.text = source.label.ifBlank { getString(R.string.grid_position_empty) }
            }
            setState(CellState.STOPPED)
            updateAudioButton()
        }

        fun setEmpty() {
            active = false
            cancelReconnect()
            releasePlayerOnly()
            source = null
            policy = null
            currentProfile = null
            name.text = ""
            stateDetail = null
            state = CellState.EMPTY
            render()
            updateAudioButton()
        }

        fun isAudioActive(): Boolean =
            audioSlot == index && policy?.audioRequested == true && hasAudio

        fun applyVolume() {
            val requested = audioSlot == index && policy?.audioRequested == true
            player?.volume = if (requested && hasAudio) audioVolumeValue else 0f
        }

        fun setFitMode(mode: GridFitMode) {
            aspect.setFitMode(mode)
        }

        fun profileLabel(): String = currentProfile?.let(::profileLabel) ?: "—"

        fun stateLabel(): String = when (state) {
            CellState.EMPTY -> getString(R.string.grid_position_empty)
            CellState.STOPPED -> getString(R.string.grid_stopped)
            CellState.CONNECTING -> getString(R.string.grid_connecting)
            CellState.BUFFERING -> getString(R.string.grid_buffering)
            CellState.PLAYING -> getString(R.string.grid_playing)
            CellState.RECONNECTING -> stateDetail ?: getString(R.string.grid_reconnecting, 0)
            CellState.ERROR -> getString(R.string.grid_error)
        }

        fun codecLabel(): String = when {
            isHevcCodec(lastCodecs, lastVideoMime) -> "H.265"
            lastVideoMime == "video/avc" || lastCodecs?.startsWith("avc") == true -> "H.264"
            lastVideoMime == "video/x-motion-jpeg" -> "MJPEG"
            lastVideoMime != null -> lastVideoMime ?: "—"
            else -> "—"
        }

        fun render() {
            if (targetForProfileButton()) updateProfileButton()
            when (state) {
                CellState.EMPTY -> {
                    emptyText.visibility = View.VISIBLE
                    emptyText.text = getString(R.string.grid_position_empty)
                    surface.visibility = View.INVISIBLE
                    overlay.visibility = View.GONE
                    name.visibility = View.GONE
                    stateText.visibility = View.GONE
                    statusDot.visibility = View.GONE
                    audioButton.visibility = View.GONE
                    container.contentDescription = getString(R.string.grid_position_empty)
                }
                else -> {
                    val chromeVisible = !isFullscreen || controlsVisible
                    emptyText.visibility = View.GONE
                    surface.visibility = View.VISIBLE
                    name.visibility =
                        if ((chromeVisible || wallmount) && preferences.showNames) View.VISIBLE else View.GONE
                    statusDot.visibility =
                        if (preferences.showIndicators) View.VISIBLE else View.GONE
                    statusDot.backgroundTintList = ContextCompat.getColorStateList(
                        this@MultiActivity,
                        when (state) {
                            CellState.PLAYING -> R.color.hp_accent
                            CellState.CONNECTING, CellState.BUFFERING, CellState.RECONNECTING ->
                                R.color.hp_warn
                            CellState.ERROR -> R.color.hp_error
                            else -> R.color.hp_muted
                        }
                    )
                    stateText.text = stateDetail ?: stateLabel()
                    stateText.visibility = if (state != CellState.PLAYING && (chromeVisible || (wallmount && state == CellState.ERROR))) {
                        View.VISIBLE
                    } else {
                        View.GONE
                    }
                    overlay.visibility = if (name.visibility == View.VISIBLE ||
                        stateText.visibility == View.VISIBLE
                    ) {
                        View.VISIBLE
                    } else {
                        View.GONE
                    }
                    audioButton.visibility = if (
                        active && !wallmountHidesControls && (chromeVisible || audioSlot == index)
                    ) {
                        View.VISIBLE
                    } else {
                        View.GONE
                    }
                    container.contentDescription = source?.label ?: getString(R.string.grid_title)
                }
            }
            updateAudioButton()
        }

        fun setState(newState: CellState, detail: String? = null) {
            state = newState
            stateDetail = detail
            render()
        }

        private fun stopPlayer(clearSource: Boolean) {
            active = false
            transitionPending = false
            cancelReconnect()
            releasePlayerOnly()
            hasAudio = false
            if (audioSlot == index) audioSlot = -1
            if (clearSource) {
                source = null
                policy = null
                currentProfile = null
            }
            updateAudioButton()
        }

        private fun cancelReconnect() {
            reconnectRunnable?.let { handler.removeCallbacks(it) }
            reconnectRunnable = null
        }

        private fun releasePlayerOnly() {
            callbackGate.invalidate()
            player?.let { p ->
                playerListener?.let { runCatching { p.removeListener(it) } }
                analyticsListener?.let { runCatching { p.removeAnalyticsListener(it) } }
                runCatching { p.clearVideoSurfaceView(surface) }
                runCatching { p.release() }
            }
            player = null
            playerListener = null
            analyticsListener = null
            counters = null
            hasAudio = false
            tracksKnown = false
        }

        private fun resetPlaybackMetrics() {
            decoder = null
            counters = null
            codedWidth = 0
            codedHeight = 0
            videoWidth = 0
            videoHeight = 0
            rendered = 0L
            dropped = 0L
            lastRendered = 0
            firstFrameMs = -1L
            firstFrameAt = 0L
            lastFrameAt = connectStartedAt
            bufferingSince = 0L
            stableSince = 0L
            averageFps = 0.0
            lastStatsLog = 0L
            lastCodecs = null
            lastVideoMime = null
            hasAudio = false
            tracksKnown = false
        }

        private fun resetAllMetrics() {
            resetPlaybackMetrics()
            reconnects = 0
            errors = 0
            reconnectBackoff.reset()
        }

        fun checkWatchdog(now: Long) {
            if (!active || transitionPending || player == null || reconnectRunnable != null) return
            if (container.visibility != View.VISIBLE) return
            val p = player ?: return
            val playbackState = p.playbackState
            val c = counters
            if (c != null) {
                val r = c.renderedOutputBufferCount
                if (r > lastRendered) {
                    lastRendered = r
                    lastFrameAt = now
                    rendered = r.toLong()
                }
                dropped = c.droppedBufferCount.toLong()
                if (firstFrameAt > 0L) {
                    averageFps = rendered * 1_000.0 / (now - firstFrameAt).coerceAtLeast(1L)
                }
            }

            if (playbackState == Player.STATE_BUFFERING) {
                if (bufferingSince == 0L) bufferingSince = now
            } else {
                bufferingSince = 0L
            }

            val firstFrameRendered = firstFrameMs >= 0L
            val recovery = watchdogRecoveryReason(
                now,
                firstFrameRendered,
                connectStartedAt,
                bufferingSince,
                lastFrameAt
            )
            if (recovery != null) {
                triggerFailure(PlaybackFailure.TRANSIENT, "watchdog:$recovery")
                return
            }
            if (!firstFrameRendered) return

            if (playbackState == Player.STATE_READY && rendered > 0) {
                if (stableSince == 0L) stableSince = now
                if (hasReachedStablePlayback(now, stableSince)) {
                    if (reconnectBackoff.attempts > 0) {
                        reconnectBackoff.reset()
                        Log.i(TAG, "MULTI: C${index + 1} backoff resetado após 30s estável.")
                    }
                    managedRefreshUsed = false
                    val decision = policy?.onStable(now)
                    if (decision != null) {
                        applyDecision(decision, resetBackoff = false)
                    }
                }
            } else {
                stableSince = 0L
            }
        }

        private fun applyDecision(decision: PlaybackDecision, resetBackoff: Boolean) {
            transitionPending = false
            decision.message?.let { Log.i(TAG, "MULTI: C${index + 1}: $it") }
            when (decision.action) {
                PlaybackAction.START,
                PlaybackAction.RESTART,
                PlaybackAction.FALLBACK -> {
                    val target = decision.target ?: return
                    startInternal(
                        target,
                        decision.reason,
                        resetBackoff || decision.action == PlaybackAction.START
                    )
                    syncAudioSlot()
                }

                PlaybackAction.RETRY -> {
                    val target = decision.target ?: return
                    scheduleReconnect(target, decision.reason, decision.message)
                    syncAudioSlot()
                }

                PlaybackAction.KEEP -> {
                    syncAudioSlot()
                    applyVolume()
                    updateAudioButton()
                    render()
                }

                PlaybackAction.STOP -> {
                    active = false
                    if (audioSlot == index) audioSlot = -1
                    cancelReconnect()
                    releasePlayerOnly()
                    source?.error = decision.message ?: getString(R.string.grid_stopped)
                    setState(CellState.ERROR, decision.message)
                    updateAudioButton()
                    if (slots.none { it.active }) {
                        window.clearFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON)
                    }
                }
            }
        }

        private fun syncAudioSlot() {
            if (audioSlot == index && policy?.audioRequested != true) {
                audioSlot = -1
            }
        }

        private fun scheduleReconnect(
            target: StreamProfile,
            reason: String,
            message: String?
        ) {
            if (!active || reconnectRunnable != null) return
            val delay = reconnectBackoff.nextDelayMs() + reconnectSlotSpreadMs(index)
            reconnects += 1
            Log.i(
                TAG,
                "MULTI: C${index + 1} ${message ?: "reconexão"} -> ${delay / 1000}s " +
                    "(perfil ${profileLabel(target)}, motivo=$reason)"
            )
            releasePlayerOnly()
            updateAudioButton()
            if (slots.none { it.player != null }) {
                window.clearFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON)
            }
            setState(CellState.RECONNECTING, getString(R.string.grid_reconnecting, delay / 1000))
            val runnable = Runnable {
                reconnectRunnable = null
                if (active && container.visibility == View.VISIBLE && !userStopped &&
                    policy?.effective == target
                ) {
                    startInternal(target, "reconexão ${reconnectBackoff.attempts}", resetBackoff = false)
                }
            }
            reconnectRunnable = runnable
            handler.postDelayed(runnable, delay)
        }

        private fun startInternal(
            profile: StreamProfile,
            reason: String,
            resetBackoff: Boolean
        ) {
            val session = source?.session(profile)
            if (session == null) {
                active = false
                if (audioSlot == index) audioSlot = -1
                cancelReconnect()
                releasePlayerOnly()
                source?.error = getString(R.string.camera_source_missing)
                setState(CellState.ERROR, source?.error)
                updateAudioButton()
                return
            }
            cancelReconnect()
            releasePlayerOnly()
            if (resetBackoff) reconnectBackoff.reset()
            resetPlaybackMetrics()
            active = true
            currentProfile = profile
            connectStartedAt = SystemClock.elapsedRealtime()
            lastFrameAt = connectStartedAt
            setState(CellState.CONNECTING)
            val token = callbackGate.next()
            val listener = createPlayerListener(token)
            val analytics = createAnalyticsListener(token)
            playerListener = listener
            analyticsListener = analytics
            try {
                val p = ExoPlayer.Builder(this@MultiActivity).build()
                player = p
                p.setVideoSurfaceView(surface)
                p.volume = 0f
                p.addListener(listener)
                p.addAnalyticsListener(analytics)
                p.setMediaSource(session.mediaSource(tcp = true))
                p.prepare()
                p.playWhenReady = true
                Log.i(
                    TAG,
                    "MULTI: C${index + 1} connect profile=${profileLabel(profile)} " +
                        "resetBackoff=$resetBackoff motivo=$reason"
                )
                updateAudioButton()
            } catch (t: Throwable) {
                Log.i(TAG, "MULTI: C${index + 1} falha no restart: ${t.javaClass.simpleName}")
                triggerFailure(PlaybackFailure.TRANSIENT, "restart")
            }
        }

        private fun triggerFailure(failure: PlaybackFailure, detail: String?) {
            val current = policy ?: return
            applyDecision(
                current.onFailure(failure, SystemClock.elapsedRealtime(), detail),
                resetBackoff = false
            )
        }

        private fun unsupportedDetail(): String = if (isHevcCodec(lastCodecs, lastVideoMime)) {
            "H.265 sem decoder compatível neste dispositivo."
        } else {
            "Codec ou decoder não suportado neste dispositivo."
        }

        fun maybeLogStats(now: Long) {
            if (!preferences.showStats || !active || counters == null) return
            if (now - lastStatsLog < 5_000L) return
            lastStatsLog = now
            Log.i(
                TAG,
                "MSTATS C${index + 1} profile=${currentProfile?.let(::profileLabel) ?: "?"} " +
                    "dec=${decoder ?: "?"} coded=${codedWidth}x$codedHeight " +
                    "display=${videoWidth}x$videoHeight fpsAvg=${String.format(Locale.US, "%.1f", averageFps)} " +
                    "rendered=$rendered dropped=$dropped firstFrameMs=$firstFrameMs " +
                    "reconnects=$reconnects errors=$errors"
            )
        }

        fun updateAudioButton() {
            val current = policy
            val requested = audioSlot == index && current?.audioRequested == true
            val canTry = tracksKnown && !hasAudio && current?.canFallbackForAudio() == true
            val ready = tracksKnown && (hasAudio || canTry || requested)
            audioButton.isEnabled = active && player != null && ready
            val icon = when {
                requested && hasAudio -> R.drawable.ic_audio_on
                tracksKnown && (hasAudio || canTry) -> R.drawable.ic_audio_off
                else -> R.drawable.ic_audio_none
            }
            audioButton.setImageResource(icon)
            audioButton.imageTintList = ContextCompat.getColorStateList(
                this@MultiActivity,
                if (audioButton.isEnabled) R.color.hp_text else R.color.hp_muted
            )
            audioButton.contentDescription = when {
                requested && hasAudio -> getString(R.string.audio_disable_description)
                tracksKnown && (hasAudio || canTry) -> getString(R.string.audio_enable_description)
                else -> getString(R.string.audio_none_description)
            }
            applyVolume()
        }

        private fun createPlayerListener(token: Int): Player.Listener = object : Player.Listener {
            override fun onTracksChanged(tracks: androidx.media3.common.Tracks) {
                if (!callbackGate.isCurrent(token)) return
                hasAudio = tracks.groups.any {
                    it.type == C.TRACK_TYPE_AUDIO && it.length > 0
                }
                tracksKnown = true
                val decision = policy?.onTracksChanged(hasAudio) ?: return
                transitionPending = true
                handler.post {
                    if (!callbackGate.isCurrent(token) || !active ||
                        policy?.effective != decision.target
                    ) {
                        transitionPending = false
                        return@post
                    }
                    transitionPending = false
                    applyDecision(decision, resetBackoff = false)
                    updateAudioButton()
                }
            }

            override fun onPlaybackStateChanged(playbackState: Int) {
                if (!callbackGate.isCurrent(token)) return
                when (playbackState) {
                    Player.STATE_BUFFERING -> setState(CellState.BUFFERING)
                    Player.STATE_READY -> {
                        setState(CellState.PLAYING)
                        applyVolume()
                    }
                    Player.STATE_ENDED -> handler.post {
                        if (callbackGate.isCurrent(token) && active) {
                            triggerFailure(PlaybackFailure.TRANSIENT, "stream encerrado")
                        }
                    }
                    else -> Unit
                }
            }

            override fun onIsPlayingChanged(isPlaying: Boolean) {
                if (!callbackGate.isCurrent(token)) return
                syncScreenOn()
            }

            override fun onPlayerError(error: PlaybackException) {
                if (!callbackGate.isCurrent(token)) return
                errors += 1
                Log.i(
                    TAG,
                    "MULTI: C${index + 1} erro ${error.errorCodeName} " +
                        "(perfil=${currentProfile?.let(::profileLabel) ?: "?"}, " +
                        "causa=${error.cause?.javaClass?.simpleName ?: "?"})"
                )
                val session = source?.session(currentProfile ?: return)
                val terminal = session?.terminalFailure(error.cause)
                if (terminal != null &&
                    terminal.failure == PlaybackFailure.AUTHENTICATION &&
                    managedMode && !managedRefreshUsed
                ) {
                    managedRefreshUsed = true
                    active = false
                    if (audioSlot == index) audioSlot = -1
                    cancelReconnect()
                    releasePlayerOnly()
                    setState(CellState.ERROR, getString(R.string.managed_session_expired))
                    updateAudioButton()
                    handler.postDelayed({
                        if (resumed && !userStopped) {
                            Log.i(TAG, "MULTI: credencial de reprodução expirada; renovando a grade uma vez.")
                            loadSources(initial = false)
                        }
                    }, 1_000L)
                    return
                }
                val kind = terminal?.failure
                    ?: playbackFailureKind(error.errorCode, hasCodecException(error.cause))
                val detail = terminal?.message ?: if (kind == PlaybackFailure.UNSUPPORTED) {
                    unsupportedDetail()
                } else {
                    null
                }
                handler.post {
                    if (callbackGate.isCurrent(token) && active) {
                        triggerFailure(kind, detail)
                    }
                }
            }
        }

        private fun createAnalyticsListener(token: Int): AnalyticsListener =
            object : AnalyticsListener {
                override fun onVideoEnabled(
                    eventTime: AnalyticsListener.EventTime,
                    decoderCounters: DecoderCounters
                ) {
                    if (!callbackGate.isCurrent(token)) return
                    counters = decoderCounters
                    lastRendered = decoderCounters.renderedOutputBufferCount
                    lastFrameAt = SystemClock.elapsedRealtime()
                }

                override fun onVideoDisabled(
                    eventTime: AnalyticsListener.EventTime,
                    decoderCounters: DecoderCounters
                ) {
                    if (!callbackGate.isCurrent(token)) return
                    counters = null
                }

                override fun onVideoDecoderInitialized(
                    eventTime: AnalyticsListener.EventTime,
                    decoderName: String,
                    initializedTimestampMs: Long,
                    initializationDurationMs: Long
                ) {
                    if (!callbackGate.isCurrent(token)) return
                    decoder = decoderName
                    val info = runCatching {
                        android.media.MediaCodecList(android.media.MediaCodecList.REGULAR_CODECS)
                            .codecInfos.firstOrNull { it.name == decoderName }
                    }.getOrNull()
                    Log.i(
                        TAG,
                        "MULTI: C${index + 1} decoder=$decoderName " +
                            "hw=${info?.isHardwareAccelerated} sw=${info?.isSoftwareOnly} " +
                            "init=${initializationDurationMs}ms"
                    )
                    if (info?.isSoftwareOnly == true && isHevcCodec(lastCodecs, lastVideoMime)) {
                        Log.i(
                            TAG,
                            "MULTI: C${index + 1} H.265 em decoder de software; " +
                                "desempenho não homologado."
                        )
                    }
                }

                override fun onVideoInputFormatChanged(
                    eventTime: AnalyticsListener.EventTime,
                    format: Format,
                    decoderReuseEvaluation: DecoderReuseEvaluation?
                ) {
                    if (!callbackGate.isCurrent(token)) return
                    codedWidth = format.width
                    codedHeight = format.height
                    if (videoWidth == 0) videoWidth = format.width
                    if (videoHeight == 0) videoHeight = format.height
                    lastCodecs = format.codecs
                    lastVideoMime = format.sampleMimeType
                    if (format.width > 0 && format.height > 0) {
                        aspect.setVideoAspect(
                            format.width,
                            format.height,
                            format.rotationDegrees,
                            format.pixelWidthHeightRatio
                        )
                    }
                }

                override fun onAudioDecoderInitialized(
                    eventTime: AnalyticsListener.EventTime,
                    decoderName: String,
                    initializedTimestampMs: Long,
                    initializationDurationMs: Long
                ) {
                    if (!callbackGate.isCurrent(token)) return
                    Log.i(TAG, "MULTI: C${index + 1} áudio decoder=$decoderName")
                }

                override fun onAudioInputFormatChanged(
                    eventTime: AnalyticsListener.EventTime,
                    format: Format,
                    decoderReuseEvaluation: DecoderReuseEvaluation?
                ) {
                    if (!callbackGate.isCurrent(token)) return
                    Log.i(
                        TAG,
                        "MULTI: C${index + 1} áudio formato=${format.sampleMimeType ?: "?"} " +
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
                    aspect.setVideoAspect(
                        width,
                        height,
                        unappliedRotationDegrees,
                        pixelWidthHeightRatio
                    )
                }

                override fun onRenderedFirstFrame(
                    eventTime: AnalyticsListener.EventTime,
                    output: Any,
                    renderTimeMs: Long
                ) {
                    if (!callbackGate.isCurrent(token)) return
                    if (firstFrameMs < 0L) {
                        firstFrameMs = (SystemClock.elapsedRealtime() - connectStartedAt)
                            .coerceAtLeast(0L)
                        firstFrameAt = SystemClock.elapsedRealtime()
                        lastFrameAt = firstFrameAt
                        Log.i(
                            TAG,
                            "MULTI: C${index + 1} primeiro frame em $firstFrameMs ms " +
                                "(perfil ${currentProfile?.let(::profileLabel) ?: "?"})"
                        )
                    }
                }

                override fun onDroppedVideoFrames(
                    eventTime: AnalyticsListener.EventTime,
                    droppedFrames: Int,
                    elapsedMs: Long
                ) {
                    if (!callbackGate.isCurrent(token)) return
                    dropped = (counters?.droppedBufferCount ?: dropped.toInt()).toLong()
                }
            }
    }

}
