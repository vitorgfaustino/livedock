package app.livedock.android

internal const val WATCHDOG_INTERVAL_MS = 2_000L
internal const val STABLE_PLAYBACK_MS = 30_000L
private const val NO_FRAME_TIMEOUT_MS = 10_000L
private const val PLAYBACK_BUFFERING_TIMEOUT_MS = 15_000L
private const val CONNECT_TIMEOUT_MS = 30_000L

internal fun reconnectDelayMs(attempt: Int): Long {
    val exponent = attempt.coerceIn(1, 5) - 1
    return (2_000L shl exponent).coerceAtMost(30_000L)
}

internal const val RECONNECT_SLOT_SPREAD_MS = 250L
internal const val RECONNECT_SLOT_SPREAD_MAX_MS = 1_500L

internal fun reconnectSlotSpreadMs(slotIndex: Int): Long =
    (slotIndex.coerceAtLeast(0) * RECONNECT_SLOT_SPREAD_MS)
        .coerceAtMost(RECONNECT_SLOT_SPREAD_MAX_MS)

/**
 * Spreads grid reconnect attempts so six slots that lost the same network do
 * not open six RTSP sessions in the same tick. Individual playback keeps the
 * exact 2/4/8/16/30 s progression.
 */
internal fun reconnectDelayMsForSlot(attempt: Int, slotIndex: Int): Long =
    reconnectDelayMs(attempt) + reconnectSlotSpreadMs(slotIndex)

internal class ReconnectBackoff {
    var attempts: Int = 0
        private set

    fun nextDelayMs(): Long {
        if (attempts < Int.MAX_VALUE) attempts++
        return reconnectDelayMs(attempts)
    }

    fun reset() {
        attempts = 0
    }
}

internal fun watchdogRecoveryReason(
    now: Long,
    firstFrameRendered: Boolean,
    connectStartedAt: Long,
    bufferingSince: Long,
    lastFrameAt: Long
): String? {
    val bufferingTimeout = if (firstFrameRendered) PLAYBACK_BUFFERING_TIMEOUT_MS else CONNECT_TIMEOUT_MS
    if (bufferingSince > 0L && now - bufferingSince > bufferingTimeout) {
        return "buffering-${bufferingTimeout / 1000}s"
    }
    if (!firstFrameRendered) {
        return if (connectStartedAt > 0L && now - connectStartedAt > CONNECT_TIMEOUT_MS) {
            "connect-timeout"
        } else {
            null
        }
    }
    return if (lastFrameAt > 0L && now - lastFrameAt > NO_FRAME_TIMEOUT_MS) "no-new-frames" else null
}

internal fun hasReachedStablePlayback(now: Long, stableSince: Long): Boolean =
    stableSince > 0L && now - stableSince >= STABLE_PLAYBACK_MS
