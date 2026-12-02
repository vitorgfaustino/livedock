package app.livedock.android

import kotlin.math.abs

/**
 * Pure horizontal-swipe resolution for the grid. Positive means the next page
 * (right-to-left swipe); negative means the previous page. Zero means the touch
 * was not a page swipe.
 */
internal object GridSwipePolicy {
    fun direction(
        dx: Float,
        dy: Float,
        elapsedMs: Long,
        startX: Float,
        screenWidthPx: Int,
        edgePx: Float,
        minimumDistancePx: Float,
        minimumVelocityPxPerMs: Float
    ): Int {
        if (elapsedMs <= 0L || elapsedMs > MAX_GESTURE_MS) return 0
        if (abs(dx) < minimumDistancePx) return 0
        if (abs(dx) < abs(dy) * HORIZONTAL_DOMINANCE) return 0
        if (abs(dx) / elapsedMs < minimumVelocityPxPerMs) return 0
        if (startX < edgePx || startX > screenWidthPx - edgePx) return 0
        return if (dx < 0f) 1 else -1
    }

    fun cooldownElapsed(now: Long, lastGestureAt: Long, cooldownMs: Long): Boolean =
        lastGestureAt == 0L || now - lastGestureAt >= cooldownMs

    private const val MAX_GESTURE_MS = 900L
    private const val HORIZONTAL_DOMINANCE = 1.5f
}
