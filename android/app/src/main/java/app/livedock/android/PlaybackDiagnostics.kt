package app.livedock.android

import androidx.media3.common.PlaybackException

/**
 * A player instance receives a token when it is created. Releasing the player
 * or creating a new one invalidates the token, so callbacks posted by an old
 * player are ignored instead of mutating the new session.
 */
internal class CallbackGate {
    private var generation = 0

    fun next(): Int {
        generation = if (generation == Int.MAX_VALUE) 1 else generation + 1
        return generation
    }

    fun isCurrent(token: Int): Boolean = token != 0 && token == generation

    fun invalidate() {
        generation = if (generation == Int.MAX_VALUE) 1 else generation + 1
    }
}

/** MediaCodec failures are not transport failures and must not retry blindly. */
internal fun playbackFailureKind(
    errorCode: Int,
    codecCause: Boolean = false
): PlaybackFailure {
    if (codecCause) return PlaybackFailure.UNSUPPORTED
    return when (errorCode) {
        PlaybackException.ERROR_CODE_DECODER_INIT_FAILED,
        PlaybackException.ERROR_CODE_DECODER_QUERY_FAILED,
        PlaybackException.ERROR_CODE_DECODING_FORMAT_UNSUPPORTED,
        PlaybackException.ERROR_CODE_DECODING_FORMAT_EXCEEDS_CAPABILITIES,
        PlaybackException.ERROR_CODE_NOT_SUPPORTED,
        PlaybackException.ERROR_CODE_PARSING_CONTAINER_UNSUPPORTED,
        PlaybackException.ERROR_CODE_PARSING_MANIFEST_UNSUPPORTED ->
            PlaybackFailure.UNSUPPORTED
        else -> PlaybackFailure.TRANSIENT
    }
}

internal fun isHevcCodec(codecs: String?, sampleMimeType: String? = null): Boolean {
    if (sampleMimeType == "video/hevc") return true
    val value = codecs?.trim()?.lowercase() ?: return false
    return value.startsWith("hvc1") || value.startsWith("hev1") || value.startsWith("hvc3")
}

internal fun hasCodecException(cause: Throwable?): Boolean {
    var current = cause
    repeat(8) {
        val item = current ?: return false
        if (item is android.media.MediaCodec.CodecException) return true
        current = item.cause
    }
    return false
}

/** Keeps diagnostics useful without exposing URL userinfo or query tokens. */
internal fun sanitizePlaybackError(message: String?): String? {
    if (message.isNullOrBlank()) return null
    var value = message.replace(
        Regex("(?i)(rtsps?://)[^\\s/@]+@"),
        "$1***@"
    )
    value = value.replace(
        Regex("(?i)(rtsps?://[^\\s?]+)\\?[^\\s]+"),
        "$1?***"
    )
    return value.take(240)
}
