package app.livedock.android

import android.content.Context
import android.os.Bundle
import android.security.keystore.KeyInfo
import app.livedock.android.managed.ManagedCamera
import app.livedock.android.managed.ManagedCatalog
import app.livedock.android.managed.ManagedSelectionScope
import app.livedock.android.managed.ManagedSession
import app.livedock.android.managed.ManagedSessionStore
import app.livedock.android.managed.ManagedStream
import java.security.KeyStore
import java.util.UUID
import javax.crypto.SecretKey
import javax.crypto.SecretKeyFactory

/**
 * Uses the real Android Keystore and SharedPreferences to verify that the
 * managed session survives a new store instance, is encrypted at rest, and
 * keeps the MAIN/SUB catalog and grid selection.
 */
internal class ManagedSessionInstrumentation(private val context: Context) {
    fun exercise(result: Bundle) {
        val id = "phase07e_managed_" + UUID.randomUUID()
        val selectionName = id + "_selection"
        val keys = KeyStore.getInstance("AndroidKeyStore").apply { load(null) }
        val store = ManagedSessionStore(context, id, selectionName, id)
        val accountPassword = "fixture-account-password-never-stored"
        val session = ManagedSession(
            serverBase = "https://livedock.example/prefix",
            deviceId = "fixture-device",
            deviceName = "Tablet sintético",
            username = "fixture-viewer",
            accessToken = "fixture-access-token",
            accessExpiresAt = 1_000_000L,
            refreshToken = "fixture-refresh-token",
            refreshExpiresAt = 2_000_000L,
            playbackUsername = "dev#fixture-device",
            playbackPassword = "fixture-playback-password",
            playbackExpiresAt = 3_000_000L
        )
        val catalog = ManagedCatalog(
            version = "fixture-v1",
            fetchedAtMillis = 4_000L,
            cameras = listOf(
                ManagedCamera(
                    id = "fixture-camera",
                    name = "Câmera sintética",
                    enabled = true,
                    path = "livedock-fixture-camera",
                    endpoint = "rtsp://gateway.example/livedock-fixture-camera",
                    main = ManagedStream(
                        "livedock-fixture-camera",
                        "rtsp://gateway.example/livedock-fixture-camera"
                    ),
                    sub = ManagedStream(
                        "livedock-fixture-camera-sub",
                        "rtsp://gateway.example/livedock-fixture-camera-sub"
                    )
                )
            ),
            playbackExpiresAt = 3_000_000L
        )

        try {
            check(store.saveSession(session)) { "managed session was not saved" }
            check(store.saveCatalog(session, catalog)) { "managed catalog was not saved" }
            val scope = ManagedSelectionScope.of(session)
            val otherScope = ManagedSelectionScope.of(session.copy(deviceId = "other-device"))
            check(store.loadSelection(scope).isEmpty())
            context.getSharedPreferences(selectionName, Context.MODE_PRIVATE)
                .edit()
                .putString("managed_selection_v1", "fixture-camera")
                .commit()
            check(store.loadSelection(scope).isEmpty()) {
                "ambiguous legacy selection was reused"
            }
            check(
                !context.getSharedPreferences(selectionName, Context.MODE_PRIVATE)
                    .contains("managed_selection_v1")
            ) { "ambiguous legacy selection was not discarded" }
            store.saveSelection(scope, listOf("fixture-camera"))

            val prefs = context.getSharedPreferences(id, Context.MODE_PRIVATE)
            val raw = prefs.all.values.joinToString("\n")
            listOf(
                session.accessToken,
                session.refreshToken,
                session.playbackPassword,
                accountPassword
            ).forEach { secret ->
                check(!raw.contains(secret)) { "managed secret was stored in plaintext" }
            }

            val reopened = ManagedSessionStore(context, id, selectionName, id)
            check(reopened.loadSession() == session) { "managed session did not survive reopen" }
            check(reopened.loadCatalog(session) == catalog) { "managed catalog did not survive reopen" }
            check(reopened.loadCatalog(session.copy(deviceId = "other-device")) == null) {
                "managed catalog was not bound to the device"
            }
            check(reopened.loadSelection(scope) == listOf("fixture-camera")) {
                "selection was not persisted"
            }
            check(reopened.loadSelection(otherScope).isEmpty()) {
                "selection leaked to another device identity"
            }

            val key = keys.getKey(id, null) as SecretKey
            val info = SecretKeyFactory.getInstance(key.algorithm, "AndroidKeyStore")
                .getKeySpec(key, KeyInfo::class.java) as KeyInfo
            check(key.encoded == null) { "managed key is exportable" }
            check(info.keySize == 256) { "managed key has an unexpected size" }
            result.putInt("managedKeySecurityLevel", info.securityLevel)

            reopened.clearAll()
            check(reopened.loadSession() == null)
            check(reopened.loadCatalog(session) == null)
            check(reopened.loadSelection(scope).isEmpty())
            result.putString("managedSessionPersistence", "PASS")
        } finally {
            context.deleteSharedPreferences(id)
            context.deleteSharedPreferences(selectionName)
            if (keys.containsAlias(id)) keys.deleteEntry(id)
        }
    }
}
