package app.livedock.android.managed

import android.content.Context
import androidx.media3.common.util.UnstableApi
import app.livedock.android.GRID_PREFERENCES_NAME
import app.livedock.android.PlaybackSource
import app.livedock.android.RtspCredentials
import app.livedock.android.RtspEndpoint
import app.livedock.android.RtspSession
import org.json.JSONObject

internal enum class ManagedTransport {
    RTSP, HLS;

    companion object {
        private const val KEY = "managed_playback_transport"

        fun load(context: Context): ManagedTransport {
            val saved = context.getSharedPreferences(GRID_PREFERENCES_NAME, Context.MODE_PRIVATE).getString(KEY, null)
            return entries.firstOrNull { it.name == saved } ?: RTSP
        }

        fun save(context: Context, transport: ManagedTransport) {
            context.getSharedPreferences(GRID_PREFERENCES_NAME, Context.MODE_PRIVATE)
                .edit().putString(KEY, transport.name).apply()
        }
    }
}

internal data class ManagedProtocols(val hls: Boolean = false, val rtsp: Boolean = true, val webrtc: Boolean = true) {
    fun allows(transport: ManagedTransport): Boolean = when (transport) {
        ManagedTransport.HLS -> hls
        ManagedTransport.RTSP -> rtsp
    }
}

internal fun parseManagedProtocols(json: JSONObject?): ManagedProtocols = if (json == null) {
    ManagedProtocols()
} else {
    ManagedProtocols(json.optBoolean("hls"), json.optBoolean("rtsp"), json.optBoolean("webrtc"))
}

internal class ManagedProtocolUnavailableException : ManagedException(
    "O protocolo selecionado está indisponível no servidor. Escolha outro em Conexão de vídeo."
)

@UnstableApi
internal class ManagedPlayback(
    private val repository: ManagedRepository,
    private val snapshot: ManagedSnapshot,
    private val transport: ManagedTransport
) {
    init {
        if (!snapshot.catalog.protocols.allows(transport)) {
            throw ManagedProtocolUnavailableException()
        }
    }

    fun source(stream: ManagedStream?): PlaybackSource? {
        if (stream == null) return null
        return when (transport) {
            ManagedTransport.RTSP -> {
                val parsed = runCatching { RtspEndpoint.parse(stream.endpoint) }.getOrNull() ?: return null
                if (parsed.endpoint.scheme != "rtsp" || parsed.credentials != null) return null
                RtspSession(parsed.endpoint, RtspCredentials(snapshot.session.playbackUsername, snapshot.session.playbackPassword))
            }
            ManagedTransport.HLS -> ManagedHlsSource(repository, snapshot.session, stream.path)
        }
    }

    fun primary(camera: ManagedCamera): PlaybackSource? = source(
        camera.main ?: if (camera.sub == null) ManagedStream(camera.path, camera.endpoint) else null
    )
}
