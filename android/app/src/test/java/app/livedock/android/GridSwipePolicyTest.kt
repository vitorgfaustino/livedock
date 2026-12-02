package app.livedock.android

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class GridSwipePolicyTest {
    private fun direction(
        dx: Float,
        dy: Float = 0f,
        elapsedMs: Long = 200L,
        startX: Float = 400f
    ) = GridSwipePolicy.direction(
        dx = dx,
        dy = dy,
        elapsedMs = elapsedMs,
        startX = startX,
        screenWidthPx = 1280,
        edgePx = 20f,
        minimumDistancePx = 64f,
        minimumVelocityPxPerMs = 0.25f
    )

    @Test
    fun rightToLeftGoesNextAndLeftToRightGoesPrevious() {
        assertEquals(1, direction(dx = -180f))
        assertEquals(-1, direction(dx = 180f))
    }

    @Test
    fun smallOrVerticalMovementsAreTapsOrScrolls() {
        assertEquals(0, direction(dx = 20f))
        assertEquals(0, direction(dx = 100f, dy = 100f))
        assertEquals(0, direction(dx = 80f, dy = 180f))
    }

    @Test
    fun slowAndEdgeGesturesAreIgnored() {
        assertEquals(0, direction(dx = -180f, elapsedMs = 1_200L))
        assertEquals(0, direction(dx = -30f, elapsedMs = 300L))
        assertEquals(0, direction(dx = -180f, startX = 10f))
        assertEquals(0, direction(dx = -180f, startX = 1_275f))
    }

    @Test
    fun cooldownBlocksASecondTransitionFromOneGesture() {
        assertTrue(GridSwipePolicy.cooldownElapsed(1_000L, 0L, 450L))
        assertFalse(GridSwipePolicy.cooldownElapsed(1_200L, 1_000L, 450L))
        assertTrue(GridSwipePolicy.cooldownElapsed(1_450L, 1_000L, 450L))
    }
}
