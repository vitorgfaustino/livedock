package app.livedock.android

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class AppLaunchPolicyTest {

    @Test
    fun selectionKeepsOrderAndDropsUnavailableOrDisabledCameras() {
        val resolved = AppLaunchPolicy.resolveSelection(
            selection = listOf("cam-3", "cam-1", "missing", "cam-2", "cam-1"),
            availableIds = listOf("cam-1", "cam-2", "cam-3")
        )

        assertEquals(listOf("cam-3", "cam-1", "cam-2"), resolved)
    }

    @Test
    fun selectionIsLimitedToTheSafePlayerCount() {
        val selection = (1..12).map { "cam-$it" }
        val resolved = AppLaunchPolicy.resolveSelection(selection, selection, limit = 6)

        assertEquals(6, resolved.size)
        assertEquals(selection.take(6), resolved)
    }

    @Test
    fun autoOpenRequiresTheSettingALiveCatalogAndASelection() {
        assertTrue(
            AppLaunchPolicy.shouldOpenGrid(
                attemptPending = true,
                liveCatalogLoaded = true,
                resolvedSelection = listOf("cam-1")
            )
        )
        assertFalse(
            AppLaunchPolicy.shouldOpenGrid(
                attemptPending = false,
                liveCatalogLoaded = true,
                resolvedSelection = listOf("cam-1")
            )
        )
        assertFalse(
            AppLaunchPolicy.shouldOpenGrid(
                attemptPending = true,
                liveCatalogLoaded = false,
                resolvedSelection = listOf("cam-1")
            )
        )
        assertFalse(
            AppLaunchPolicy.shouldOpenGrid(
                attemptPending = true,
                liveCatalogLoaded = true,
                resolvedSelection = emptyList()
            )
        )
    }

    @Test
    fun aNewTaskCanAutoOpenEvenWhenTheProcessStayedAlive() {
        assertTrue(AppLaunchPolicy.shouldAttemptAutoOpen(true, taskId = 42, lastAttemptedTaskId = 41))
        assertFalse(AppLaunchPolicy.shouldAttemptAutoOpen(true, taskId = 42, lastAttemptedTaskId = 42))
        assertFalse(AppLaunchPolicy.shouldAttemptAutoOpen(false, taskId = 42, lastAttemptedTaskId = 41))
        assertTrue(AppLaunchPolicy.shouldAttemptAutoOpen(true, taskId = 42, lastAttemptedTaskId = null))
    }

    @Test
    fun launchStateConsumesOnlyTheCurrentTask() {
        AppLaunchState.resetForTest()
        assertTrue(AppLaunchState.canAttempt(7))
        AppLaunchState.consume(7)
        assertFalse(AppLaunchState.canAttempt(7))
        assertTrue(AppLaunchState.canAttempt(8))
        AppLaunchState.resetForTest()
    }
}
