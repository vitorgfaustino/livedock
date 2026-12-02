package app.livedock.android.standalone

import app.livedock.android.CredentialRecord
import app.livedock.android.EncryptedRecord
import app.livedock.android.RtspCredentials
import app.livedock.android.RtspEndpoint
import java.util.UUID
import javax.crypto.SecretKey

internal fun catalogEndpoint(raw: String): RtspEndpoint {
    val input = RtspEndpoint.parse(raw)
    require(input.credentials == null) { "Forneça a credencial separadamente" }
    // toASCIIString() may expand Unicode beyond the limit applied to the original input.
    require(input.endpoint.url.length <= 8192) { "Endpoint excede o limite do catálogo" }
    return input.endpoint
}

internal class SourceSecrets(private val key: SecretKey, private val sourceId: UUID) {
    fun sealEndpoint(endpoint: RtspEndpoint) =
        EncryptedRecord.seal(endpoint.url.toByteArray(), key, aad("endpoint"))

    fun openEndpoint(record: String): RtspEndpoint {
        require(record.length <= 11000)
        val plaintext = EncryptedRecord.open(record, key, aad("endpoint"))
        try {
            return catalogEndpoint(plaintext.toString(Charsets.UTF_8))
        } finally {
            plaintext.fill(0)
        }
    }

    fun sealCredential(endpoint: RtspEndpoint, credential: RtspCredentials) =
        CredentialRecord.encryptBound(credential, key, credentialAad(endpoint))

    fun openCredential(endpoint: RtspEndpoint, record: String) =
        CredentialRecord.decryptBound(record, key, credentialAad(endpoint))

    private fun credentialAad(endpoint: RtspEndpoint) = aad("credential\u0000${endpoint.url}")

    private fun aad(scope: String) =
        "livedock:standalone:catalog\u00001\u0000$sourceId\u0000$scope".toByteArray(Charsets.UTF_8)
}
