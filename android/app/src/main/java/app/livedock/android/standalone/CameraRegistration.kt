package app.livedock.android.standalone

import app.livedock.android.RtspCredentials
import app.livedock.android.RtspEndpoint
import java.util.UUID

internal enum class CredentialEditMode { KEEP, REPLACE, REMOVE }

internal data class CameraFormInput(
    val name: String,
    val endpoint: String,
    val user: String,
    val password: String,
    val credentialMode: CredentialEditMode,
    val hasStoredCredential: Boolean,
    val endpointChanged: Boolean
)

internal data class StreamEdit(
    val sourceId: UUID?,
    val endpoint: String,
    val user: String,
    val password: String,
    val credentialMode: CredentialEditMode,
    val remove: Boolean
)

internal sealed interface CameraFormResult {
    data class Ready(
        val name: String,
        val endpoint: RtspEndpoint,
        val credentials: RtspCredentials?,
        val credentialMode: CredentialEditMode
    ) : CameraFormResult

    data class Invalid(val message: String) : CameraFormResult
}

/**
 * Registration rules shared by the edit screen and JVM tests. The catalog itself
 * remains the authority for storage; this only prepares a validated draft.
 */
internal object CameraFormPolicy {
    fun validate(input: CameraFormInput): CameraFormResult {
        val name = input.name.trim()
        try {
            validateCatalogName(name)
        } catch (_: IllegalArgumentException) {
            return CameraFormResult.Invalid("Informe um nome de até 120 caracteres.")
        }

        val endpoint = try {
            catalogEndpoint(input.endpoint.trim())
        } catch (_: IllegalArgumentException) {
            return CameraFormResult.Invalid(
                "URL RTSP inválida. Informe usuário e senha nos campos próprios e não use fragmentos."
            )
        }
        if (endpoint.scheme != "rtsp") {
            return CameraFormResult.Invalid(
                "RTSPS não é suportado pelo player atual. Nenhum downgrade para RTSP será feito."
            )
        }

        if (input.credentialMode == CredentialEditMode.KEEP && input.endpointChanged) {
            return CameraFormResult.Invalid(
                "Alterar a URL remove a credencial atual. Escolha substituir ou remover."
            )
        }

        if (input.password.isNotEmpty() && input.user.isBlank()) {
            return CameraFormResult.Invalid("Informe o usuário junto com a senha.")
        }

        val credentials = when (input.credentialMode) {
            CredentialEditMode.KEEP, CredentialEditMode.REMOVE -> null
            CredentialEditMode.REPLACE -> {
                if (input.user.isBlank()) {
                    return CameraFormResult.Invalid("Informe o usuário da credencial ou escolha removê-la.")
                }
                try {
                    RtspCredentials(input.user, input.password)
                } catch (_: IllegalArgumentException) {
                    return CameraFormResult.Invalid(
                        "Credencial inválida para o player. Confira usuário, senha e caracteres especiais."
                    )
                }
            }
        }

        return CameraFormResult.Ready(name, endpoint, credentials, input.credentialMode)
    }

    /**
     * Selection storage accepts up to twelve cameras. The stored panel layout
     * only preserves the selection; the visual layout is a separate grid
     * preference and may paginate the active players.
     */
    fun gridLayoutForCount(count: Int): PanelLayout? = when {
        count == 1 -> PanelLayout.SINGLE
        count == 2 -> PanelLayout.TWO
        count == 3 -> PanelLayout.THREE
        count == 4 -> PanelLayout.FOUR
        count in 5..6 -> PanelLayout.SIX
        count in 7..9 -> PanelLayout.NINE
        count in 10..12 -> PanelLayout.TWELVE
        else -> null
    }
}
