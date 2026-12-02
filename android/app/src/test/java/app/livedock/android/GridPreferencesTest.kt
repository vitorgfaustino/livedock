package app.livedock.android

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class GridPreferencesTest {

    private class MemoryBackend : GridPreferenceBackend {
        private val values = mutableMapOf<String, Any>()

        override fun getInt(key: String, fallback: Int): Int = values[key] as? Int ?: fallback
        override fun getBoolean(key: String, fallback: Boolean): Boolean =
            values[key] as? Boolean ?: fallback

        override fun getString(key: String, fallback: String?): String? =
            values[key] as? String ?: fallback

        override fun putInt(key: String, value: Int) {
            values[key] = value
        }

        override fun putBoolean(key: String, value: Boolean) {
            values[key] = value
        }

        override fun putString(key: String, value: String) {
            values[key] = value
        }

        override fun remove(key: String) {
            values.remove(key)
        }

        fun snapshot(): Map<String, Any> = values.toMap()
    }

    @Test
    fun defaultsAreSafeAndStatsAreOff() {
        val preferences = GridPreferenceStore(MemoryBackend()).load()
        assertNull(preferences.landscapeLayout)
        assertNull(preferences.portraitLayout)
        assertEquals(GridOrientationPreference.AUTO, preferences.orientation)
        assertFalse(preferences.showNames)
        assertTrue(preferences.showIndicators)
        assertFalse(preferences.showStats)
        assertTrue(preferences.startFullscreen)
        assertEquals(GridFitMode.FIT, preferences.fitMode)
        assertTrue(preferences.autoOpenGrid)
    }

    @Test
    fun layoutsPersistIndependentlyPerOrientation() {
        val backend = MemoryBackend()
        val store = GridPreferenceStore(backend)
        store.save(
            GridPreferences(
                landscapeLayout = GridLayoutMode.TWELVE.slots,
                portraitLayout = GridLayoutMode.TWO.slots,
                orientation = GridOrientationPreference.LANDSCAPE,
                showNames = false,
                showIndicators = false,
                showStats = true,
                startFullscreen = true,
                fitMode = GridFitMode.CROP,
                autoOpenGrid = false
            )
        )

        val loaded = store.load()
        assertEquals(12, loaded.landscapeLayout)
        assertEquals(2, loaded.portraitLayout)
        assertEquals(GridLayoutMode.TWELVE, loaded.resolvedLayout(portrait = false, cameraCount = 6))
        assertEquals(GridLayoutMode.TWO, loaded.resolvedLayout(portrait = true, cameraCount = 6))
        assertEquals(GridOrientationPreference.LANDSCAPE, loaded.orientation)
        assertFalse(loaded.showNames)
        assertFalse(loaded.showIndicators)
        assertTrue(loaded.showStats)
        assertTrue(loaded.startFullscreen)
        assertEquals(GridFitMode.CROP, loaded.fitMode)
        assertFalse(loaded.autoOpenGrid)
    }

    @Test
    fun firstUseResolvesALayoutFromTheSelectionWithoutOverwritingTheOtherOrientation() {
        val store = GridPreferenceStore(MemoryBackend())
        val initial = store.load()
        assertEquals(GridLayoutMode.SIX, initial.resolvedLayout(portrait = false, cameraCount = 5))
        store.saveLayout(portrait = false, GridLayoutMode.SIX)
        val stored = store.load()
        assertEquals(GridLayoutMode.SIX, stored.resolvedLayout(portrait = false, cameraCount = 2))
        assertEquals(GridLayoutMode.TWO, stored.resolvedLayout(portrait = true, cameraCount = 2))
    }

    @Test
    fun invalidStoredLayoutsFallBackToTheDefault() {
        val backend = MemoryBackend()
        backend.putInt("grid_layout_landscape", 7)
        val preferences = GridPreferenceStore(backend).load()
        assertNull(preferences.landscapeLayout)
        assertEquals(GridLayoutMode.FOUR, preferences.resolvedLayout(portrait = false, cameraCount = 4))
    }

    @Test
    fun resetRestoresDefaults() {
        val backend = MemoryBackend()
        val store = GridPreferenceStore(backend)
        store.save(
            GridPreferences(
                landscapeLayout = 12,
                portraitLayout = 9,
                orientation = GridOrientationPreference.PORTRAIT,
                showNames = false,
                showStats = true
            )
        )
        store.reset()
        val preferences = store.load()
        assertEquals(GridPreferences(), preferences)
        assertTrue(backend.snapshot().isEmpty())
    }

    @Test
    fun maximizedRestoreRequiresAValidAuthorizationAndNoExplicitStop() {
        assertEquals(
            "managed:cam-1",
            restorableMaximizedKey("managed:cam-1", setOf("managed:cam-1"), userStopped = false)
        )
        assertNull(
            restorableMaximizedKey("managed:cam-1", setOf("managed:cam-1"), userStopped = true)
        )
        assertNull(
            restorableMaximizedKey("managed:cam-1", setOf("managed:cam-2"), userStopped = false)
        )
        assertNull(
            restorableMaximizedKey(
                "managed:cam-1",
                setOf("managed:cam-1"),
                userStopped = false,
                revokedKeys = setOf("managed:cam-1")
            )
        )
    }
}
