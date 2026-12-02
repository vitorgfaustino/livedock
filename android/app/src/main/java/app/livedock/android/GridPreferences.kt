package app.livedock.android

import android.content.SharedPreferences

internal const val GRID_PREFERENCES_NAME = "livedock"

internal enum class GridOrientationPreference { AUTO, PORTRAIT, LANDSCAPE }

internal enum class GridFitMode { FIT, CROP }

/**
 * Persistent grid preferences. They are intentionally separate from managed
 * credentials and from the temporary MAIN/SUB fallback. The same values can be
 * reused by the future Kiosk Mode.
 */
internal data class GridPreferences(
    val landscapeLayout: Int? = null,
    val portraitLayout: Int? = null,
    val orientation: GridOrientationPreference = GridOrientationPreference.AUTO,
    val showNames: Boolean = false,
    val showIndicators: Boolean = true,
    val showStats: Boolean = false,
    val startFullscreen: Boolean = true,
    val fitMode: GridFitMode = GridFitMode.FIT,
    val autoOpenGrid: Boolean = true
) {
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
        autoOpenGrid = backend.getBoolean(KEY_AUTO_OPEN_GRID, true)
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
            KEY_AUTO_OPEN_GRID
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
