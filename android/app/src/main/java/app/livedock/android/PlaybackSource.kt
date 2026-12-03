package app.livedock.android

import androidx.media3.common.util.UnstableApi
import androidx.media3.exoplayer.source.MediaSource

@UnstableApi
internal interface PlaybackSource {
    fun mediaSource(tcp: Boolean): MediaSource
    fun sameSource(other: PlaybackSource): Boolean
    fun terminalFailure(cause: Throwable?): TerminalPlaybackFailure?
}

internal data class TerminalPlaybackFailure(val failure: PlaybackFailure, val message: String)
