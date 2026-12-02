package app.livedock.android

import android.net.Uri
import androidx.media3.common.MediaItem
import androidx.media3.common.util.UnstableApi
import androidx.media3.exoplayer.rtsp.RtspMediaSource

@UnstableApi
internal class RtspSession(
    private val endpoint: RtspEndpoint,
    private val credentials: RtspCredentials?
) {
    private val policy = RtspSocketPolicy(endpoint)
    val blocked: Boolean get() = policy.blocked

    init {
        require(endpoint.scheme == "rtsp")
    }

    fun mediaSource(tcp: Boolean): RtspMediaSource = RtspMediaSource.Factory()
        .setSocketFactory(policy)
        .setForceUseRtpTcp(tcp)
        .createMediaSource(MediaItem.fromUri(Uri.parse(endpoint.playableUrl(credentials))))

    /** MAIN and SUB pointing at the same endpoint are one profile, not a fallback. */
    fun sameSource(other: RtspSession): Boolean =
        endpoint.url == other.endpoint.url &&
            credentials?.user == other.credentials?.user &&
            credentials?.password == other.credentials?.password

    fun terminalFailure(cause: Throwable?): RtspTerminalFailure? =
        rtspTerminalFailure(
            cause = cause,
            hasCredentials = credentials != null,
            blocked = blocked,
            isRtspError = { it is RtspMediaSource.RtspPlaybackException }
        )
}

internal data class RtspTerminalFailure(
    val failure: PlaybackFailure,
    val message: String
)

internal enum class RtspAuthFailure { UNAUTHORIZED, FORBIDDEN, CHALLENGE }

/** Only exact diagnostics produced by the typed Media3 exception are conclusive. */
internal fun rtspAuthFailure(cause: Throwable?, isRtspError: (Throwable) -> Boolean): RtspAuthFailure? {
    val rtsp = generateSequence(cause) { it.cause }.take(8).firstOrNull(isRtspError) ?: return null
    val status = STATUS.matchEntire(rtsp.message.orEmpty())?.groupValues?.get(1)?.toIntOrNull()
    if (status == 401) return RtspAuthFailure.UNAUTHORIZED
    if (status == 403) return RtspAuthFailure.FORBIDDEN
    val message = rtsp.cause?.message.orEmpty()
    if (message == "Missing WWW-Authenticate header in a 401 response." ||
        message.startsWith("Invalid WWW-Authenticate header ")
    ) return RtspAuthFailure.CHALLENGE
    return null
}

/**
 * Maps a typed RTSP rejection to an authorization outcome. A 401 is an
 * authentication/credential decision and a 403 is an access decision. Neither
 * is a transport failure and neither may trigger a MAIN/SUB fallback.
 */
internal fun rtspTerminalFailure(
    cause: Throwable?,
    hasCredentials: Boolean,
    blocked: Boolean,
    isRtspError: (Throwable) -> Boolean
): RtspTerminalFailure? {
    if (blocked) {
        return RtspTerminalFailure(
            PlaybackFailure.AUTHORIZATION,
            "Destino ou resposta RTSP bloqueados pela política de segurança."
        )
    }
    return when (rtspAuthFailure(cause, isRtspError)) {
        RtspAuthFailure.UNAUTHORIZED -> RtspTerminalFailure(
            PlaybackFailure.AUTHENTICATION,
            if (hasCredentials) {
                "Credencial rejeitada ou expirada. Confira a credencial da origem."
            } else {
                "Informe as credenciais da origem."
            }
        )
        RtspAuthFailure.FORBIDDEN -> RtspTerminalFailure(
            PlaybackFailure.AUTHORIZATION,
            "Acesso negado a este stream. Verifique a permissão da câmera."
        )
        RtspAuthFailure.CHALLENGE -> RtspTerminalFailure(
            PlaybackFailure.AUTHENTICATION,
            "Desafio de autenticação RTSP incompatível."
        )
        null -> null
    }
}

private val STATUS = Regex("(?:OPTIONS|DESCRIBE|SETUP|PLAY|PAUSE|TEARDOWN) (401|403)(?:\\s.*)?")
