package app.livedock.android

import java.util.Base64
import javax.crypto.Cipher
import javax.crypto.SecretKey
import javax.crypto.spec.GCMParameterSpec

internal object CredentialRecord {
    const val PREFIX = "source_v1_"
    private const val VERSION = "1"

    fun encrypt(endpoint: RtspEndpoint, credentials: RtspCredentials, key: SecretKey) =
        encryptBound(credentials, key, aad(endpoint))

    fun decrypt(endpoint: RtspEndpoint, record: String, key: SecretKey) =
        decryptBound(record, key, aad(endpoint))

    fun encryptBound(credentials: RtspCredentials, key: SecretKey, associatedData: ByteArray): String {
        val plaintext = "${credentials.user}\u0000${credentials.password}".toByteArray(Charsets.UTF_8)
        return EncryptedRecord.seal(plaintext, key, associatedData)
    }

    fun decryptBound(record: String, key: SecretKey, associatedData: ByteArray): RtspCredentials {
        require(record.length <= 256)
        val plaintext = EncryptedRecord.open(record, key, associatedData)
        try {
            val pair = plaintext.toString(Charsets.UTF_8).split('\u0000', limit = 2)
            require(pair.size == 2)
            return RtspCredentials(pair[0], pair[1])
        } finally {
            plaintext.fill(0)
        }
    }

    private fun aad(endpoint: RtspEndpoint) =
        "livedock:standalone:credentials\u0000$VERSION\u0000${endpoint.sourceId}\u0000${endpoint.url}"
            .toByteArray(Charsets.UTF_8)
}

/** Shared AES-GCM envelope. Owns and clears the plaintext passed to [seal]. */
internal object EncryptedRecord {
    private const val VERSION = "1"
    private const val TRANSFORMATION = "AES/GCM/NoPadding"
    private const val IV_BYTES = 12
    private const val TAG_BITS = 128

    fun seal(plaintext: ByteArray, key: SecretKey, associatedData: ByteArray): String {
        try {
            val cipher = Cipher.getInstance(TRANSFORMATION)
            cipher.init(Cipher.ENCRYPT_MODE, key)
            val iv = cipher.iv
            check(iv.size == IV_BYTES)
            cipher.updateAAD(associatedData)
            val encoder = Base64.getEncoder()
            return "$VERSION:${encoder.encodeToString(iv)}:${encoder.encodeToString(cipher.doFinal(plaintext))}"
        } finally {
            plaintext.fill(0)
        }
    }

    fun open(record: String, key: SecretKey, associatedData: ByteArray): ByteArray {
        val parts = record.split(':', limit = 3)
        require(parts.size == 3 && parts[0] == VERSION)
        val decoder = Base64.getDecoder()
        val iv = decoder.decode(parts[1])
        val ciphertext = decoder.decode(parts[2])
        require(iv.size == IV_BYTES && ciphertext.size > TAG_BITS / 8)
        val cipher = Cipher.getInstance(TRANSFORMATION)
        cipher.init(Cipher.DECRYPT_MODE, key, GCMParameterSpec(TAG_BITS, iv))
        cipher.updateAAD(associatedData)
        return cipher.doFinal(ciphertext)
    }
}
