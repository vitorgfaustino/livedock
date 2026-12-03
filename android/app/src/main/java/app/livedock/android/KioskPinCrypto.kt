package app.livedock.android

import android.security.keystore.KeyGenParameterSpec
import android.security.keystore.KeyProperties
import java.security.KeyStore
import java.security.MessageDigest
import java.security.SecureRandom
import java.util.Base64
import javax.crypto.KeyGenerator
import javax.crypto.Mac
import javax.crypto.SecretKey

/**
 * Local Wallmount PIN verifier backed by a non-exportable Android Keystore
 * HMAC key. The PIN is never stored, and verifying it is a single HMAC rather
 * than a deliberately expensive password KDF.
 */
internal object KioskPinCrypto {
    const val PREFIX = "keystore_v1"
    private const val ALIAS = "livedock_wallmount_pin_hmac_v1"
    private const val STORE = "AndroidKeyStore"
    private const val MAC = "HmacSHA256"

    class KeyUnavailableException : IllegalStateException("Wallmount PIN key unavailable")

    fun encode(pin: CharArray, alias: String = ALIAS): String {
        val salt = ByteArray(16).also(SecureRandom()::nextBytes)
        val key = keyForWrite(alias)
        return "$PREFIX:${encoder.encodeToString(salt)}:${encoder.encodeToString(mac(pin, salt, key))}"
    }

    fun matches(pin: CharArray, encoded: String, alias: String = ALIAS): Boolean {
        val parts = encoded.split(':')
        if (parts.size != 3 || parts[0] != PREFIX) return false
        val salt = runCatching { decoder.decode(parts[1]) }.getOrNull() ?: return false
        val expected = runCatching { decoder.decode(parts[2]) }.getOrNull() ?: return false
        if (salt.size != 16 || expected.size != 32) return false
        val key = existingKey(alias) ?: throw KeyUnavailableException()
        return MessageDigest.isEqual(expected, mac(pin, salt, key))
    }

    fun isEncoded(value: String): Boolean = value.startsWith("$PREFIX:")

    fun deleteKey(alias: String = ALIAS) {
        runCatching {
            KeyStore.getInstance(STORE).apply { load(null) }.deleteEntry(alias)
        }
    }

    private fun mac(pin: CharArray, salt: ByteArray, key: SecretKey): ByteArray {
        val pinBytes = ByteArray(pin.size) { pin[it].code.toByte() }
        return try {
            Mac.getInstance(MAC).apply {
                init(key)
                update(salt)
                update(pinBytes)
            }.doFinal()
        } finally {
            pinBytes.fill(0)
        }
    }

    private fun keyForWrite(alias: String): SecretKey = existingKey(alias) ?: run {
        val generator = KeyGenerator.getInstance(KeyProperties.KEY_ALGORITHM_HMAC_SHA256, STORE)
        generator.init(
            KeyGenParameterSpec.Builder(alias, KeyProperties.PURPOSE_SIGN)
                .setDigests(KeyProperties.DIGEST_SHA256)
                .build()
        )
        generator.generateKey()
    }

    private fun existingKey(alias: String): SecretKey? = runCatching {
        KeyStore.getInstance(STORE).apply { load(null) }.getKey(alias, null) as? SecretKey
    }.getOrNull()

    private val encoder = Base64.getEncoder()
    private val decoder = Base64.getDecoder()
}
