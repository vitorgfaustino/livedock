package app.livedock.android.managed

import android.net.Uri
import androidx.media3.common.C
import androidx.media3.common.MediaItem
import androidx.media3.common.util.UnstableApi
import androidx.media3.datasource.BaseDataSource
import androidx.media3.datasource.DataSource
import androidx.media3.datasource.DataSpec
import androidx.media3.exoplayer.hls.HlsMediaSource
import androidx.media3.exoplayer.upstream.DefaultLoadErrorHandlingPolicy
import androidx.media3.exoplayer.upstream.LoadErrorHandlingPolicy
import app.livedock.android.PlaybackFailure
import app.livedock.android.PlaybackSource
import app.livedock.android.TerminalPlaybackFailure
import java.io.EOFException
import java.io.IOException
import java.io.InputStream
import java.net.URI
import javax.net.ssl.HttpsURLConnection

private class HlsResponseException(val status: Int) : IOException("HTTP $status")
private class HlsDestinationException : IOException("Destino de mídia não autorizado.")

internal class ManagedHlsEndpoint(server: ManagedServer, cameraPath: String) {
    private val base = URI(server.baseUrl)
    private val prefix: String
    val playbackUrl: String

    init {
        require(CAMERA_PATH.matches(cameraPath))
        prefix = base.rawPath.trimEnd('/') + "/api/v1/devices/media/hls/$cameraPath/"
        playbackUrl = "https://${base.rawAuthority}${prefix}index.m3u8"
    }

    fun allows(uri: URI): Boolean {
        val rawPath = uri.rawPath ?: return false
        return uri.scheme == "https" && uri.rawAuthority == base.rawAuthority &&
            uri.rawUserInfo == null && uri.rawQuery == null && uri.rawFragment == null &&
            rawPath.startsWith(prefix) && MEDIA_FILE.matches(rawPath.removePrefix(prefix)) &&
            ".." !in rawPath.removePrefix(prefix)
    }

    private companion object {
        val CAMERA_PATH = Regex("livedock-[a-z0-9-]{1,96}")
        val MEDIA_FILE = Regex("[A-Za-z0-9][A-Za-z0-9._-]{0,127}\\.(?:m3u8|mp4|m4s|ts|aac)", RegexOption.IGNORE_CASE)
    }
}

@UnstableApi
internal class ManagedHlsSource(
    private val repository: ManagedRepository,
    private val session: ManagedSession,
    cameraPath: String
) : PlaybackSource {
    private val endpoint = ManagedHlsEndpoint(ManagedServer.parse(session.serverBase), cameraPath)
    @Volatile private var current = session

    override fun mediaSource(tcp: Boolean): HlsMediaSource = HlsMediaSource.Factory(DataSource.Factory {
        ManagedHlsDataSource(endpoint, ::accessToken)
    }).setLoadErrorHandlingPolicy(object : DefaultLoadErrorHandlingPolicy() {
        override fun getRetryDelayMsFor(info: LoadErrorHandlingPolicy.LoadErrorInfo): Long =
            if (terminalFailure(info.exception) != null) C.TIME_UNSET else super.getRetryDelayMsFor(info)
    }).createMediaSource(MediaItem.fromUri(endpoint.playbackUrl))

    override fun sameSource(other: PlaybackSource): Boolean = other is ManagedHlsSource &&
        endpoint.playbackUrl == other.endpoint.playbackUrl && session.deviceId == other.session.deviceId

    private fun accessToken(rejected: String?): String {
        val cached = current
        if (rejected == null && !cached.accessNeedsRefresh(System.currentTimeMillis())) return cached.accessToken
        return try {
            val fresh = repository.sessionForMedia(session)
            current = fresh
            fresh.accessToken
        } catch (_: ManagedAuthException) {
            throw HlsResponseException(401)
        } catch (_: ManagedException) {
            throw IOException("Não foi possível renovar a autorização de mídia.")
        }
    }

    override fun terminalFailure(cause: Throwable?): TerminalPlaybackFailure? {
        val chain = generateSequence(cause) { it.cause }.take(8).toList()
        if (chain.any { it is HlsDestinationException }) {
            return TerminalPlaybackFailure(PlaybackFailure.AUTHORIZATION, "Destino HTTPS bloqueado pela política de mídia.")
        }
        return when (chain.filterIsInstance<HlsResponseException>().firstOrNull()?.status) {
            401 -> TerminalPlaybackFailure(PlaybackFailure.AUTHENTICATION, "Sessão do dispositivo expirada ou revogada.")
            403 -> TerminalPlaybackFailure(PlaybackFailure.AUTHORIZATION, "O servidor bloqueou o acesso HLS a esta câmera.")
            else -> null
        }
    }
}

@UnstableApi
private class ManagedHlsDataSource(
    private val endpoint: ManagedHlsEndpoint,
    private val token: (rejected: String?) -> String
) : BaseDataSource(true) {
    private var connection: HttpsURLConnection? = null
    private var input: InputStream? = null
    private var uri: Uri? = null
    private var remaining = C.LENGTH_UNSET.toLong()

    override fun open(spec: DataSpec): Long {
        val target = runCatching { URI(spec.uri.toString()) }.getOrNull() ?: throw HlsDestinationException()
        if (!endpoint.allows(target) || spec.httpMethod != DataSpec.HTTP_METHOD_GET || spec.position > MAX_RANGE_START) {
            throw HlsDestinationException()
        }
        transferInitializing(spec)
        try {
            val access = token(null)
            var response = startRequest(target, access)
            if (response == 401) {
                val renewed = token(access)
                if (renewed != access) {
                    connection?.disconnect()
                    response = startRequest(target, renewed)
                }
            }
            if (response in 300..399) throw HlsDestinationException()
            if (response != 200) throw HlsResponseException(response)
            val active = requireNotNull(connection)
            val stream = active.inputStream
            input = stream
            // The proxy returns whole fragments. Media3 may resume a fragment
            // after interruption; advance within that authorized response.
            var skip = spec.position
            while (skip > 0) {
                val skipped = stream.skip(skip)
                if (skipped > 0) skip -= skipped
                else {
                    if (stream.read() == -1) throw EOFException()
                    skip--
                }
            }
            remaining = if (spec.length != C.LENGTH_UNSET.toLong()) spec.length
            else active.contentLengthLong.takeIf { it >= 0 }?.minus(spec.position)?.coerceAtLeast(0)
                ?: C.LENGTH_UNSET.toLong()
            uri = spec.uri
            transferStarted(spec)
            return remaining
        } catch (error: Exception) {
            runCatching { close() }
            throw error
        }
    }

    private fun startRequest(target: URI, access: String): Int {
        val active = target.toURL().openConnection() as HttpsURLConnection
        connection = active
        active.instanceFollowRedirects = false
        active.useCaches = false
        active.connectTimeout = 10_000
        active.readTimeout = 15_000
        active.setRequestProperty("Authorization", "Bearer $access")
        active.setRequestProperty("Accept-Encoding", "identity")
        active.setRequestProperty("Cache-Control", "no-store")
        return active.responseCode
    }

    override fun read(buffer: ByteArray, offset: Int, length: Int): Int {
        if (length == 0) return 0
        if (remaining == 0L) return C.RESULT_END_OF_INPUT
        val count = if (remaining < 0) length else minOf(remaining, length.toLong()).toInt()
        val read = requireNotNull(input).read(buffer, offset, count)
        if (read > 0) {
            if (remaining >= 0) remaining -= read
            bytesTransferred(read)
        }
        if (read == -1 && remaining > 0) throw EOFException()
        return read
    }

    override fun getUri(): Uri? = uri

    override fun close() {
        try {
            input?.close()
        } finally {
            input = null
            connection?.disconnect()
            connection = null
            if (uri != null) {
                uri = null
                transferEnded()
            }
        }
    }

    private companion object { const val MAX_RANGE_START = 50L * 1024 * 1024 }
}
