package app.livedock.android

import android.app.Activity
import android.app.Instrumentation
import android.content.Context
import android.os.Bundle
import android.security.keystore.KeyInfo
import java.security.KeyStore
import java.util.Base64
import java.util.UUID
import javax.crypto.Cipher
import javax.crypto.KeyGenerator
import javax.crypto.SecretKey
import javax.crypto.SecretKeyFactory

/** Runs with the Android provider and randomized, test-only preferences and alias. */
class CredentialInstrumentation : Instrumentation() {
    private var suite: String? = null

    override fun onCreate(arguments: Bundle?) {
        super.onCreate(arguments)
        suite = arguments?.getString("suite")
        start()
    }

    override fun onStart() {
        val result = Bundle()
        val test = runCatching {
            when (suite) {
                "standalone" -> StandaloneInstrumentation(targetContext).exercise(result)
                "managed" -> ManagedSessionInstrumentation(targetContext).exercise(result)
                "updates" -> UpdateInstrumentation(targetContext).exercise(result)
                "kiosk" -> KioskPinCryptoInstrumentation().exercise(result)
                else -> exerciseStore(result)
            }
        }
        result.putString("result", if (test.isSuccess) "PASS" else "FAIL")
        test.exceptionOrNull()?.let {
            result.putString("failure", "${it.javaClass.simpleName}: ${it.message}")
        }
        finish(if (test.isSuccess) Activity.RESULT_OK else Activity.RESULT_CANCELED, result)
    }

    private fun exerciseStore(result: Bundle) {
        val id = "phase01c_fixture_" + UUID.randomUUID()
        val prefs = targetContext.getSharedPreferences(id, Context.MODE_PRIVATE)
        val legacyName = id + "_legacy"
        val legacy = targetContext.getSharedPreferences(legacyName, Context.MODE_PRIVATE)
        val keys = KeyStore.getInstance("AndroidKeyStore").apply { load(null) }
        val store = CredentialStore(targetContext, id, id, legacyName)
        val a = RtspEndpoint.parse("rtsp://camera.example/live?channel=1").endpoint
        val b = RtspEndpoint.parse("rtsp://camera.example/live?channel=2").endpoint
        val aKey = CredentialRecord.PREFIX + a.sourceId
        val bKey = CredentialRecord.PREFIX + b.sourceId
        val aCred = RtspCredentials("sample-a", "fixture-key-a")
        val bCred = RtspCredentials("sample-b", "fixture-key-b")

        val legacyKey = KeyGenerator.getInstance("AES").apply { init(256) }.generateKey()
        val legacyUser = legacyCiphertext(aCred.user, legacyKey)
        val legacyPassword = legacyCiphertext(aCred.password, legacyKey)

        try {
            check(legacy.edit().putString("user", legacyUser).commit())
            repeat(2) {
                check(store.hasLegacyRecord() && store.load(a) == CredentialRead.Missing)
                check(legacy.getString("user", null) == legacyUser)
            }
            check(legacy.edit().putString("password", legacyPassword).commit())
            check(store.load(a) == CredentialRead.Missing && store.load(b) == CredentialRead.Missing)
            check(legacy.getString("password", null) == legacyPassword)
            check(legacy.edit().putString("password", "corrupt-fixture").commit())
            check(store.load(b) == CredentialRead.Missing)
            result.putString("legacyIsolation", "PASS")

            check(store.save(a, aCred) && store.save(b, bCred))
            val firstA = checkNotNull(prefs.getString(aKey, null))
            check(store.save(a, aCred) && prefs.getString(aKey, null) != firstA)
            val reopened = CredentialStore(targetContext, id, id, legacyName)
            check((reopened.load(a) as CredentialRead.Found).credentials.password == aCred.password)
            check((reopened.load(b) as CredentialRead.Found).credentials.password == bCred.password)
            check(prefs.all.values.none { aCred.password in it.toString() || bCred.password in it.toString() })
            check(legacy.getString("password", null) == "corrupt-fixture")
            check(legacy.edit().clear().commit())
            check(!reopened.hasLegacyRecord() && reopened.load(a) is CredentialRead.Found)
            result.putString("persistenceAndIv", "PASS")

            val key = keys.getKey(id, null) as SecretKey
            val factory = SecretKeyFactory.getInstance(key.algorithm, "AndroidKeyStore")
            val info = factory.getKeySpec(key, KeyInfo::class.java) as KeyInfo
            check(key.encoded == null && info.keySize == 256)
            result.putInt("securityLevel", info.securityLevel)

            check(prefs.edit().putString(bKey, firstA).commit())
            check(reopened.load(b) == CredentialRead.Unavailable)
            check(reopened.load(a) is CredentialRead.Found)
            check(prefs.getString(bKey, null) == firstA)
            result.putString("recordSwap", "PASS")

            keys.deleteEntry(id)
            check(reopened.load(a) == CredentialRead.Unavailable)
            check(!reopened.save(a, bCred) && !keys.containsAlias(id))
            check(prefs.contains(aKey))
            check(reopened.remove(a) && !prefs.contains(aKey) && prefs.contains(bKey))
            result.putString("missingKeyAndRemoval", "PASS")
        } finally {
            targetContext.deleteSharedPreferences(id)
            targetContext.deleteSharedPreferences(legacyName)
            if (keys.containsAlias(id)) keys.deleteEntry(id)
        }
    }

    private fun legacyCiphertext(value: String, key: SecretKey): String {
        val cipher = Cipher.getInstance("AES/GCM/NoPadding").apply { init(Cipher.ENCRYPT_MODE, key) }
        val encoder = Base64.getEncoder()
        return "${encoder.encodeToString(cipher.iv)}:${encoder.encodeToString(cipher.doFinal(value.toByteArray()))}"
    }
}
