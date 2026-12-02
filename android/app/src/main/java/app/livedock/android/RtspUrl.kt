package app.livedock.android

import java.net.URI
import java.net.URISyntaxException

/** Preserva o caminho codificado e descarta os campos que não devem ser persistidos. */
internal fun sanitizeRtspUrlForStorage(raw: String): String {
    val uri = try {
        URI(raw).parseServerAuthority()
    } catch (_: URISyntaxException) {
        return ""
    }
    val authority = uri.rawAuthority ?: return ""
    if ((uri.scheme != "rtsp" && uri.scheme != "rtsps") || uri.host.isNullOrBlank()) return ""
    return "${uri.scheme}://${authority.substringAfterLast('@')}${uri.rawPath.orEmpty()}"
}

internal class RtspEndpoint private constructor(
    val scheme: String,
    val host: String,
    val port: Int,
    val path: String,
    val query: String?,
    private val authority: String
) {
    val url = "$scheme://$authority$path" + (query?.let { "?$it" } ?: "")
    val sourceId: String by lazy {
        val digest = java.security.MessageDigest.getInstance("SHA-256")
        val hash = digest.digest("livedock:standalone:rtsp:v1\u0000$url".toByteArray())
        java.util.Base64.getUrlEncoder().withoutPadding().encodeToString(hash)
    }
    // Keep query strings out of local preferences, as in the previous APK.
    val storageUrl = "$scheme://$authority$path"

    fun playableUrl(credentials: RtspCredentials?): String {
        if (credentials == null) return url
        val userInfo = URI(null, "${credentials.user}:${credentials.password}", "example.invalid", -1, null, null, null)
            .toASCIIString().substringAfter("//").substringBefore('@')
        return "$scheme://$userInfo@$authority$path" + (query?.let { "?$it" } ?: "")
    }

    fun permitsTrack(target: RtspEndpoint): Boolean {
        if (target.scheme != scheme || target.host != host || target.port != port) return false
        if (target.query != query) return false
        if (target.path == path) return true
        // Preserve normal per-track controls without allowing a sibling stream or dot segments.
        if (!target.path.startsWith(path.trimEnd('/') + "/")) return false
        return target.path.split('/').none { segment ->
            segment.replace("%2e", ".", ignoreCase = true) in setOf(".", "..") ||
                "%2f" in segment.lowercase() || "%5c" in segment.lowercase() || "%25" in segment.lowercase()
        }
    }

    companion object {
        private const val DEFAULT_PORT = 554
        private const val MAX_URL_LENGTH = 8192

        fun parse(raw: String): RtspInput {
            if (raw.length > MAX_URL_LENGTH || raw.any(Char::isISOControl)) throw RtspInputException()
            try {
                val uri = URI(URI(raw).toASCIIString()).parseServerAuthority()
                val scheme = uri.scheme?.lowercase() ?: throw RtspInputException()
                if (scheme != "rtsp" && scheme != "rtsps") throw RtspInputException()
                val host = uri.host?.lowercase() ?: throw RtspInputException()
                if ('%' in host) throw RtspInputException()
                val port = uri.port.takeUnless { it == -1 } ?: DEFAULT_PORT
                if (port !in 1..65535) throw RtspInputException()
                val suppliedAuthority = uri.rawAuthority.substringAfterLast('@')
                val portText = suppliedAuthority.drop(host.length)
                if (portText.isNotEmpty() && (uri.port == -1 || !portText.startsWith(':'))) {
                    throw RtspInputException()
                }
                // Reject decoded control characters and fragments before handing a URI to Media3.
                if (uri.fragment != null || uri.path.any(Char::isISOControl) ||
                    uri.query.orEmpty().any(Char::isISOControl)
                ) throw RtspInputException()
                val authority = if (port == DEFAULT_PORT) host else "$host:$port"
                val endpoint = RtspEndpoint(scheme, host, port, uri.rawPath, uri.rawQuery, authority)
                val credentials = uri.rawUserInfo?.let { info ->
                    val delimiter = info.indexOf(':')
                    val user = decodeUserInfo(info.substringBefore(':'))
                    val password = if (delimiter < 0) "" else decodeUserInfo(info.substring(delimiter + 1))
                    RtspCredentials(user, password)
                }
                return RtspInput(endpoint, credentials)
            } catch (_: URISyntaxException) {
                throw RtspInputException()
            }
        }

        private fun decodeUserInfo(value: String): String =
            java.net.URLDecoder.decode(value.replace("+", "%2B"), Charsets.UTF_8.name())
    }
}

internal class RtspInput(val endpoint: RtspEndpoint, val credentials: RtspCredentials?)

internal class RtspInputException : IllegalArgumentException("URL ou credencial RTSP inválida")

internal class RtspCredentials(val user: String, val password: String) {
    init {
        // Media3 1.4.1 splits decoded userinfo at ':' and decodes authority before removing '@'.
        if (user.isBlank() || user.length > 1024 || password.length > 1024 ||
            user.any { it in ":@\"\\" } || '@' in password ||
            (user + password).any { it.isISOControl() || it == '\uFFFD' || it.isSurrogate() } ||
            // Media3 uses Base64.DEFAULT for Basic; keep the header beneath its folding boundary.
            "$user:$password".toByteArray(Charsets.UTF_8).size > 57
        ) throw RtspInputException()
    }
}
