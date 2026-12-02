package app.livedock.android

import android.content.Context
import android.security.keystore.KeyGenParameterSpec
import android.security.keystore.KeyProperties
import java.security.KeyStore
import javax.crypto.KeyGenerator
import javax.crypto.SecretKey

internal sealed interface CredentialRead {
    data object Missing : CredentialRead
    data object Unavailable : CredentialRead
    class Found(val credentials: RtspCredentials) : CredentialRead
}

/** O par legado e o alias livedock_rtsp_credentials permanecem intactos e isolados. */
internal class CredentialStore(
    context: Context,
    prefsName: String = "livedock_credentials_by_source_v1",
    private val keyAlias: String = "livedock_rtsp_credentials_by_source_v1",
    legacyPrefsName: String = "livedock_credentials"
) {
    private val prefs = context.getSharedPreferences(prefsName, Context.MODE_PRIVATE)
    private val legacyPrefs = context.getSharedPreferences(legacyPrefsName, Context.MODE_PRIVATE)

    fun hasLegacyRecord() = legacyPrefs.contains("user") || legacyPrefs.contains("password")

    fun save(endpoint: RtspEndpoint, credentials: RtspCredentials): Boolean = synchronized(keyLock) {
        runCatching {
            val store = keyStore()
            val key = readKey(store) ?: run {
                // A chave ausente com registros v1 é falha, inclusive durante uma regravação.
                check(!store.containsAlias(keyAlias) && prefs.all.keys.none { it.startsWith(CredentialRecord.PREFIX) })
                generateCredentialKey(keyAlias)
            }
            prefs.edit().putString(reference(endpoint), CredentialRecord.encrypt(endpoint, credentials, key)).commit()
        }.getOrDefault(false)
    }

    fun load(endpoint: RtspEndpoint): CredentialRead = synchronized(keyLock) {
        runCatching {
            val record = prefs.getString(reference(endpoint), null) ?: return CredentialRead.Missing
            val key = readKey(keyStore()) ?: return CredentialRead.Unavailable
            CredentialRead.Found(CredentialRecord.decrypt(endpoint, record, key))
        }.getOrDefault(CredentialRead.Unavailable)
    }

    fun remove(endpoint: RtspEndpoint): Boolean = synchronized(keyLock) {
        prefs.edit().remove(reference(endpoint)).commit()
    }

    private fun reference(endpoint: RtspEndpoint) = CredentialRecord.PREFIX + endpoint.sourceId

    private fun keyStore() = KeyStore.getInstance("AndroidKeyStore").apply { load(null) }

    private fun readKey(store: KeyStore) = store.getKey(keyAlias, null) as? SecretKey

    private companion object {
        val keyLock = Any()
    }
}

internal fun generateCredentialKey(alias: String): SecretKey {
    val generator = KeyGenerator.getInstance(KeyProperties.KEY_ALGORITHM_AES, "AndroidKeyStore")
    generator.init(
        KeyGenParameterSpec.Builder(alias, KeyProperties.PURPOSE_ENCRYPT or KeyProperties.PURPOSE_DECRYPT)
            .setBlockModes(KeyProperties.BLOCK_MODE_GCM)
            .setEncryptionPaddings(KeyProperties.ENCRYPTION_PADDING_NONE)
            .setKeySize(256)
            .setRandomizedEncryptionRequired(true)
            .build()
    )
    return generator.generateKey()
}
