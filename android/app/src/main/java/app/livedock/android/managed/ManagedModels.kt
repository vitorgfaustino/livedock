package app.livedock.android.managed

import java.net.URI
import java.net.URISyntaxException

/** HTTPS-only server address. No fallback to cleartext HTTP is implemented. */
internal class ManagedServer private constructor(val baseUrl: String, val displayHost: String) {
    fun apiUrl(path: String): String = baseUrl + path

    companion object {
        private const val MAX_LENGTH = 2048

        fun parse(raw: String): ManagedServer {
            val value = raw.trim()
            if (value.isEmpty() || value.length > MAX_LENGTH || value.any(Char::isISOControl)) {
                throw ManagedInputException("Informe um endereço HTTPS válido.")
            }
            val uri = try {
                URI(value)
            } catch (_: URISyntaxException) {
                throw ManagedInputException("Informe um endereço HTTPS válido.")
            }
            if (!uri.scheme.equals("https", ignoreCase = true)) {
                throw ManagedInputException("O modo gerenciado exige HTTPS.")
            }
            if (uri.host.isNullOrBlank() || '%' in uri.host || uri.rawUserInfo != null ||
                uri.rawFragment != null || uri.rawQuery != null
            ) {
                throw ManagedInputException("Endereço do servidor inválido.")
            }
            val path = uri.rawPath.orEmpty().trimEnd('/')
            if (path.isNotEmpty()) {
                val lower = path.lowercase()
                if (!path.startsWith('/') || path.contains("..") || path.contains('\\') ||
                    "%2e" in lower || "%2f" in lower || "%5c" in lower ||
                    path.any { it.isWhitespace() || it.isISOControl() }
                ) {
                    throw ManagedInputException("Caminho do servidor inválido.")
                }
            }
            val authority = uri.rawAuthority ?: throw ManagedInputException("Endereço do servidor inválido.")
            val base = "https://$authority$path"
            if (base.length > MAX_LENGTH) throw ManagedInputException("Endereço do servidor inválido.")
            val display = if (uri.port > 0) "${uri.host}:${uri.port}" else uri.host
            return ManagedServer(base, display)
        }
    }
}

internal data class ManagedSession(
    val serverBase: String,
    val deviceId: String,
    val deviceName: String,
    val username: String,
    val accessToken: String,
    val accessExpiresAt: Long,
    val refreshToken: String,
    val refreshExpiresAt: Long,
    val playbackUsername: String,
    val playbackPassword: String,
    val playbackExpiresAt: Long
) {
    fun accessNeedsRefresh(now: Long, marginMs: Long = 90_000L): Boolean =
        accessExpiresAt <= now + marginMs
}

internal data class ManagedStream(
    val path: String,
    val endpoint: String
)

internal data class ManagedCamera(
    val id: String,
    val name: String,
    val enabled: Boolean,
    val path: String,
    val endpoint: String,
    val main: ManagedStream? = null,
    val sub: ManagedStream? = null
) {
    fun gridStream(): ManagedStream? = sub ?: main ?: ManagedStream(path, endpoint)
    fun mainStream(): ManagedStream = main ?: sub ?: ManagedStream(path, endpoint)
}

internal data class ManagedCatalog(
    val version: String,
    val fetchedAtMillis: Long,
    val cameras: List<ManagedCamera>,
    val playbackExpiresAt: Long = 0L,
    val protocols: ManagedProtocols = ManagedProtocols()
) {
    fun activeById(): Map<String, ManagedCamera> =
        cameras.filter { it.enabled }.associateBy { it.id }
}

internal data class ManagedSnapshot(
    val session: ManagedSession,
    val catalog: ManagedCatalog,
    val fromCache: Boolean = false
)

internal open class ManagedException(message: String) : Exception(message)

internal class ManagedInputException(message: String) : ManagedException(message)

internal class ManagedOfflineException(message: String = "Servidor indisponível.") : ManagedException(message)

/** The catalog no longer authorizes this camera/stream for the device. */
internal class ManagedPlaybackRemovedException(message: String) : ManagedException(message)

internal class ManagedAuthException(val code: String, message: String) : ManagedException(message)
