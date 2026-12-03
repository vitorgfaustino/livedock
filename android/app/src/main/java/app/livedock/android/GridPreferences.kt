package app.livedock.android

import android.content.SharedPreferences

internal const val GRID_PREFERENCES_NAME = "livedock"

internal enum class GridOrientationPreference { AUTO, PORTRAIT, LANDSCAPE }

internal enum class GridFitMode { FIT, CROP }

internal data class WallmountPreferences(
    val enabled: Boolean = false,
    val restoreSelection: Boolean = true,
    val restoreLayout: Boolean = true,
    val keepScreenOn: Boolean = true,
    val pinScreen: Boolean = false,
    val unlockSeconds: Int = 60,
    val hideControls: Boolean = true,
    val blockInteractions: Boolean = true,
    val allowMaximize: Boolean = false
)

internal data class GridPreferences(
    val landscapeLayout: Int? = null,
    val portraitLayout: Int? = null,
    val orientation: GridOrientationPreference = GridOrientationPreference.AUTO,
    val showNames: Boolean = false,
    val showIndicators: Boolean = true,
    val showStats: Boolean = false,
    val startFullscreen: Boolean = true,
    val fitMode: GridFitMode = GridFitMode.FIT,
    val autoOpenGrid: Boolean = true,
    val activeLimit: Int = DEFAULT_SIMULTANEOUS_PLAYERS,
    val rotationSeconds: Int = 0,
    val rotationValue: Int = DEFAULT_ROTATION_SECONDS,
    val wallmount: WallmountPreferences = WallmountPreferences()
) {
    val autoOpenAuthorizedSelection: Boolean
        get() = autoOpenGrid && (!wallmount.enabled || wallmount.restoreSelection)

    fun layoutFor(portrait: Boolean): Int? =
        if (portrait) portraitLayout else landscapeLayout

    fun resolvedLayout(portrait: Boolean, cameraCount: Int): GridLayoutMode =
        GridLayoutMode.fromSlots(layoutFor(portrait) ?: 0) ?: defaultGridLayout(cameraCount)
}

internal interface GridPreferenceBackend {
    fun getInt(key: String, fallback: Int): Int
    fun getBoolean(key: String, fallback: Boolean): Boolean
    fun getString(key: String, fallback: String?): String?
    fun putInt(key: String, value: Int)
    fun putBoolean(key: String, value: Boolean)
    fun putString(key: String, value: String)
    fun remove(key: String)
}

internal class SharedPreferencesGridBackend(
    private val preferences: SharedPreferences
) : GridPreferenceBackend {
    override fun getInt(key: String, fallback: Int): Int = preferences.getInt(key, fallback)
    override fun getBoolean(key: String, fallback: Boolean): Boolean =
        preferences.getBoolean(key, fallback)

    override fun getString(key: String, fallback: String?): String? =
        preferences.getString(key, fallback)

    override fun putInt(key: String, value: Int) {
        preferences.edit().putInt(key, value).apply()
    }

    override fun putBoolean(key: String, value: Boolean) {
        preferences.edit().putBoolean(key, value).apply()
    }

    override fun putString(key: String, value: String) {
        preferences.edit().putString(key, value).apply()
    }

    override fun remove(key: String) {
        preferences.edit().remove(key).apply()
    }
}

internal class GridPreferenceStore(private val backend: GridPreferenceBackend) {

    fun load(): GridPreferences = GridPreferences(
        landscapeLayout = storedLayout(KEY_LANDSCAPE_LAYOUT),
        portraitLayout = storedLayout(KEY_PORTRAIT_LAYOUT),
        orientation = enumValue(
            backend.getString(KEY_ORIENTATION, null),
            GridOrientationPreference.AUTO
        ),
        showNames = backend.getBoolean(KEY_SHOW_NAMES, false),
        showIndicators = backend.getBoolean(KEY_SHOW_INDICATORS, true),
        showStats = backend.getBoolean(KEY_SHOW_STATS, false),
        startFullscreen = backend.getBoolean(KEY_START_FULLSCREEN, true),
        fitMode = enumValue(backend.getString(KEY_FIT_MODE, null), GridFitMode.FIT),
        autoOpenGrid = backend.getBoolean(KEY_AUTO_OPEN_GRID, true),
        activeLimit = backend.getInt(KEY_ACTIVE_LIMIT, DEFAULT_SIMULTANEOUS_PLAYERS)
            .takeIf(PERFORMANCE_LIMITS::contains) ?: DEFAULT_SIMULTANEOUS_PLAYERS,
        rotationSeconds = backend.getInt(KEY_ROTATION, 0)
            .takeIf { it == 0 || it in MIN_ROTATION_SECONDS..MAX_ROTATION_SECONDS } ?: 0,
        rotationValue = backend.getInt(KEY_ROTATION_VALUE, DEFAULT_ROTATION_SECONDS)
            .takeIf { it in MIN_ROTATION_SECONDS..MAX_ROTATION_SECONDS } ?: DEFAULT_ROTATION_SECONDS,
        wallmount = WallmountPreferences(
            enabled = backend.getBoolean(KEY_WALLMOUNT, false),
            restoreSelection = backend.getBoolean(KEY_WALLMOUNT_SELECTION, true),
            restoreLayout = backend.getBoolean(KEY_WALLMOUNT_LAYOUT, true),
            keepScreenOn = backend.getBoolean(KEY_WALLMOUNT_SCREEN, true),
            pinScreen = backend.getBoolean(KEY_WALLMOUNT_PIN_SCREEN, false),
            unlockSeconds = backend.getInt(KEY_WALLMOUNT_UNLOCK, 60)
                .takeIf { it in setOf(0, 30, 60, 300) } ?: 60,
            hideControls = backend.getBoolean(KEY_WALLMOUNT_HIDE, true),
            blockInteractions = backend.getBoolean(KEY_WALLMOUNT_LOCK, true),
            allowMaximize = backend.getBoolean(KEY_WALLMOUNT_MAXIMIZE, false)
        )
    )

    fun save(preferences: GridPreferences) {
        saveLayout(portrait = false, preferences.landscapeLayout)
        saveLayout(portrait = true, preferences.portraitLayout)
        backend.putString(KEY_ORIENTATION, preferences.orientation.name)
        backend.putBoolean(KEY_SHOW_NAMES, preferences.showNames)
        backend.putBoolean(KEY_SHOW_INDICATORS, preferences.showIndicators)
        backend.putBoolean(KEY_SHOW_STATS, preferences.showStats)
        backend.putBoolean(KEY_START_FULLSCREEN, preferences.startFullscreen)
        backend.putString(KEY_FIT_MODE, preferences.fitMode.name)
        backend.putBoolean(KEY_AUTO_OPEN_GRID, preferences.autoOpenGrid)
        backend.putInt(KEY_ACTIVE_LIMIT, preferences.activeLimit)
        backend.putInt(KEY_ROTATION, preferences.rotationSeconds)
        backend.putInt(KEY_ROTATION_VALUE, preferences.rotationValue)
        backend.putBoolean(KEY_WALLMOUNT, preferences.wallmount.enabled)
        backend.putBoolean(KEY_WALLMOUNT_SELECTION, preferences.wallmount.restoreSelection)
        backend.putBoolean(KEY_WALLMOUNT_LAYOUT, preferences.wallmount.restoreLayout)
        backend.putBoolean(KEY_WALLMOUNT_SCREEN, preferences.wallmount.keepScreenOn)
        backend.putBoolean(KEY_WALLMOUNT_PIN_SCREEN, preferences.wallmount.pinScreen)
        backend.putInt(KEY_WALLMOUNT_UNLOCK, preferences.wallmount.unlockSeconds)
        backend.putBoolean(KEY_WALLMOUNT_HIDE, preferences.wallmount.hideControls)
        backend.putBoolean(KEY_WALLMOUNT_LOCK, preferences.wallmount.blockInteractions)
        backend.putBoolean(KEY_WALLMOUNT_MAXIMIZE, preferences.wallmount.allowMaximize)
    }

    fun saveLayout(portrait: Boolean, layout: GridLayoutMode?) {
        saveLayout(portrait, layout?.slots)
    }

    fun saveLayout(portrait: Boolean, slots: Int?) {
        val key = if (portrait) KEY_PORTRAIT_LAYOUT else KEY_LANDSCAPE_LAYOUT
        if (slots == null || GridLayoutMode.fromSlots(slots) == null) {
            backend.remove(key)
        } else {
            backend.putInt(key, slots)
        }
    }

    fun saveFullscreenOnOpen(enabled: Boolean) {
        backend.putBoolean(KEY_START_FULLSCREEN, enabled)
    }

    fun reset() {
        listOf(
            KEY_LANDSCAPE_LAYOUT,
            KEY_PORTRAIT_LAYOUT,
            KEY_ORIENTATION,
            KEY_SHOW_NAMES,
            KEY_SHOW_INDICATORS,
            KEY_SHOW_STATS,
            KEY_START_FULLSCREEN,
            KEY_FIT_MODE,
            KEY_AUTO_OPEN_GRID,
            KEY_ACTIVE_LIMIT,
            KEY_ROTATION,
            KEY_ROTATION_VALUE,
            KEY_WALLMOUNT,
            KEY_WALLMOUNT_SELECTION,
            KEY_WALLMOUNT_LAYOUT,
            KEY_WALLMOUNT_SCREEN,
            KEY_WALLMOUNT_PIN_SCREEN,
            KEY_WALLMOUNT_UNLOCK,
            KEY_WALLMOUNT_HIDE,
            KEY_WALLMOUNT_LOCK,
            KEY_WALLMOUNT_MAXIMIZE
        ).forEach(backend::remove)
    }

    private fun storedLayout(key: String): Int? =
        backend.getInt(key, 0).takeIf { GridLayoutMode.fromSlots(it) != null }

    private inline fun <reified T : Enum<T>> enumValue(value: String?, fallback: T): T =
        value?.let { runCatching { enumValueOf<T>(it) }.getOrNull() } ?: fallback

    private companion object {
        const val KEY_LANDSCAPE_LAYOUT = "grid_layout_landscape"
        const val KEY_PORTRAIT_LAYOUT = "grid_layout_portrait"
        const val KEY_ORIENTATION = "grid_orientation"
        const val KEY_SHOW_NAMES = "grid_show_names"
        const val KEY_SHOW_INDICATORS = "grid_show_indicators"
        const val KEY_SHOW_STATS = "grid_show_stats"
        const val KEY_START_FULLSCREEN = "grid_start_fullscreen"
        const val KEY_FIT_MODE = "grid_fit_mode"
        const val KEY_AUTO_OPEN_GRID = "grid_auto_open"
        const val KEY_ACTIVE_LIMIT = "grid_active_limit"
        const val KEY_ROTATION = "grid_rotation_seconds"
        const val KEY_ROTATION_VALUE = "grid_rotation_value"
        const val KEY_WALLMOUNT = "wallmount_enabled"
        const val KEY_WALLMOUNT_SELECTION = "wallmount_restore_selection"
        const val KEY_WALLMOUNT_LAYOUT = "wallmount_restore_layout"
        const val KEY_WALLMOUNT_SCREEN = "wallmount_keep_screen_on"
        const val KEY_WALLMOUNT_PIN_SCREEN = "wallmount_pin_screen"
        const val KEY_WALLMOUNT_UNLOCK = "wallmount_unlock_seconds"
        const val KEY_WALLMOUNT_HIDE = "wallmount_hide_controls"
        const val KEY_WALLMOUNT_LOCK = "wallmount_block_interactions"
        const val KEY_WALLMOUNT_MAXIMIZE = "wallmount_allow_maximize"
    }
}

/**
 * Restoring a maximized camera is allowed only while the user has not stopped
 * playback and the camera is still present in the current authorized sources.
 */
internal fun restorableMaximizedKey(
    savedKey: String?,
    availableKeys: Set<String>,
    userStopped: Boolean,
    revokedKeys: Set<String> = emptySet()
): String? = savedKey?.takeIf {
    !userStopped && it in availableKeys && it !in revokedKeys
}
