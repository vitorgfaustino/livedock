package app.livedock.android.managed

import android.content.Context
import app.livedock.android.EncryptedRecord
import app.livedock.android.generateCredentialKey
import org.json.JSONArray
import org.json.JSONObject
import java.security.KeyStore
import javax.crypto.SecretKey

/**
 * Managed credentials live in an encrypted SharedPreferences record isolated
 * from the Standalone catalog and from the per-origin RTSP credentials.
 */
internal class ManagedSessionStore(
    context: Context,
    private val prefsName: String = "livedock_managed_v1",
    private val selectionPrefsName: String = "livedock_managed_selection_v1",
    private val keyAlias: String = "livedock_managed_v1"
) : ManagedSessionStorage {
    private val prefs = context.applicationContext.getSharedPreferences(prefsName, Context.MODE_PRIVATE)
    private val selectionPrefs =
        context.applicationContext.getSharedPreferences(selectionPrefsName, Context.MODE_PRIVATE)

    override fun loadSession(): ManagedSession? = synchronized(keyLock) {
        runCatching {
            val record = prefs.getString(KEY_SESSION, null) ?: return null
            val key = readKey() ?: return null
            val plaintext = EncryptedRecord.open(record, key, SESSION_AAD)
            try {
                parseSession(JSONObject(plaintext.toString(Charsets.UTF_8)))
            } finally {
                plaintext.fill(0)
            }
        }.getOrNull()
    }

    override fun saveSession(session: ManagedSession): Boolean = synchronized(keyLock) {
        runCatching {
            val key = keyForWrite() ?: return false
            val record = EncryptedRecord.seal(
                sessionJson(session).toString().toByteArray(Charsets.UTF_8),
                key,
                SESSION_AAD
            )
            prefs.edit().putString(KEY_SESSION, record).commit()
        }.getOrDefault(false)
    }

    override fun loadCatalog(session: ManagedSession): ManagedCatalog? = synchronized(keyLock) {
        runCatching {
            val record = prefs.getString(KEY_CATALOG, null) ?: return null
            val key = readKey() ?: return null
            val plaintext = EncryptedRecord.open(record, key, catalogAad(session))
            try {
                parseCatalog(JSONObject(plaintext.toString(Charsets.UTF_8)))
            } finally {
                plaintext.fill(0)
            }
        }.getOrNull()
    }

    override fun saveCatalog(session: ManagedSession, catalog: ManagedCatalog): Boolean = synchronized(keyLock) {
        runCatching {
            val key = keyForWrite() ?: return false
            val record = EncryptedRecord.seal(
                catalogJson(catalog).toString().toByteArray(Charsets.UTF_8),
                key,
                catalogAad(session)
            )
            prefs.edit().putString(KEY_CATALOG, record).commit()
        }.getOrDefault(false)
    }

    fun clearCatalog() {
        prefs.edit().remove(KEY_CATALOG).commit()
    }

    override fun clearAll() {
        prefs.edit().remove(KEY_SESSION).remove(KEY_CATALOG).commit()
        selectionPrefs.edit().clear().commit()
    }

    override fun loadSelection(scope: String): List<String> {
        selectionPrefs.getString(selectionKey(scope), null)?.let {
            return decodeSelection(it)
        }
        if (selectionPrefs.contains(KEY_LEGACY_SELECTION)) {
            // The legacy key has no server/user/device provenance. Reusing its
            // camera IDs could cross identities, so discard only the ambiguous
            // selection and keep the encrypted session. The user selects again.
            selectionPrefs.edit().remove(KEY_LEGACY_SELECTION).commit()
        }
        return emptyList()
    }

    override fun saveSelection(scope: String, cameraIds: List<String>) {
        selectionPrefs.edit()
            .putString(selectionKey(scope), cameraIds.joinToString("\n"))
            .remove(KEY_LEGACY_SELECTION)
            .commit()
    }

    private fun selectionKey(scope: String) = "$KEY_SELECTION_PREFIX$scope"

    private fun decodeSelection(value: String): List<String> =
        value.split('\n').filter { it.isNotEmpty() }

    private fun keyForWrite(): SecretKey? = synchronized(keyLock) {
        val store = keyStore()
        readKey(store) ?: run {
            if (prefs.contains(KEY_SESSION) || prefs.contains(KEY_CATALOG)) return null
            generateCredentialKey(keyAlias)
        }
    }

    private fun readKey(): SecretKey? = readKey(keyStore())

    private fun readKey(store: KeyStore): SecretKey? = store.getKey(keyAlias, null) as? SecretKey

    private fun keyStore() = KeyStore.getInstance("AndroidKeyStore").apply { load(null) }

    private fun sessionJson(session: ManagedSession) = JSONObject().apply {
        put("server_base", session.serverBase)
        put("device_id", session.deviceId)
        put("device_name", session.deviceName)
        put("username", session.username)
        put("access_token", session.accessToken)
        put("access_expires_at", session.accessExpiresAt)
        put("refresh_token", session.refreshToken)
        put("refresh_expires_at", session.refreshExpiresAt)
        put("playback_username", session.playbackUsername)
        put("playback_password", session.playbackPassword)
        put("playback_expires_at", session.playbackExpiresAt)
    }

    private fun parseSession(json: JSONObject) = ManagedSession(
        serverBase = json.getString("server_base"),
        deviceId = json.getString("device_id"),
        deviceName = json.getString("device_name"),
        username = json.getString("username"),
        accessToken = json.getString("access_token"),
        accessExpiresAt = json.getLong("access_expires_at"),
        refreshToken = json.getString("refresh_token"),
        refreshExpiresAt = json.getLong("refresh_expires_at"),
        playbackUsername = json.getString("playback_username"),
        playbackPassword = json.getString("playback_password"),
        playbackExpiresAt = json.getLong("playback_expires_at")
    )

    private fun catalogJson(catalog: ManagedCatalog) = JSONObject().apply {
        put("version", catalog.version)
        put("fetched_at", catalog.fetchedAtMillis)
        put("playback_expires_at", catalog.playbackExpiresAt)
        put("protocols", JSONObject().put("hls", catalog.protocols.hls)
            .put("rtsp", catalog.protocols.rtsp).put("webrtc", catalog.protocols.webrtc))
        put("cameras", JSONArray().apply {
            catalog.cameras.forEach { camera ->
                put(JSONObject().apply {
                    put("id", camera.id)
                    put("name", camera.name)
                    put("enabled", camera.enabled)
                    put("path", camera.path)
                    put("endpoint", camera.endpoint)
                    camera.main?.let { put("main", streamJson(it)) }
                    camera.sub?.let { put("sub", streamJson(it)) }
                })
            }
        })
    }

    private fun parseCatalog(json: JSONObject): ManagedCatalog {
        val array = json.optJSONArray("cameras") ?: JSONArray()
        val cameras = buildList {
            for (index in 0 until array.length()) {
                val item = array.optJSONObject(index) ?: continue
                val id = item.optString("id")
                val name = item.optString("name")
                val path = item.optString("path")
                val endpoint = item.optString("endpoint")
                if (id.isEmpty() || name.isEmpty() || path.isEmpty() || endpoint.isEmpty()) continue
                add(
                    ManagedCamera(
                        id = id.take(256),
                        name = name.take(120),
                        enabled = item.optBoolean("enabled", false),
                        path = path.take(256),
                        endpoint = endpoint.take(2048),
                        main = parseStream(item.optJSONObject("main")),
                        sub = parseStream(item.optJSONObject("sub"))
                    )
                )
            }
        }
        return ManagedCatalog(
            version = json.optString("version").take(64),
            fetchedAtMillis = json.optLong("fetched_at", 0L),
            cameras = cameras,
            playbackExpiresAt = json.optLong("playback_expires_at", 0L),
            protocols = parseManagedProtocols(json.optJSONObject("protocols"))
        )
    }

    private fun streamJson(stream: ManagedStream) = JSONObject().apply {
        put("path", stream.path)
        put("endpoint", stream.endpoint)
    }

    private fun parseStream(json: JSONObject?): ManagedStream? {
        if (json == null) return null
        val path = json.optString("path")
        val endpoint = json.optString("endpoint")
        if (path.isEmpty() || endpoint.isEmpty()) return null
        return ManagedStream(path.take(256), endpoint.take(2048))
    }

    private fun catalogAad(session: ManagedSession): ByteArray =
        "livedock:managed:v1:catalog\u0000${session.serverBase}\u0000${session.deviceId}"
            .toByteArray(Charsets.UTF_8)

    private companion object {
        const val KEY_SESSION = "managed_session_v1"
        const val KEY_CATALOG = "managed_catalog_v1"
        const val KEY_LEGACY_SELECTION = "managed_selection_v1"
        const val KEY_SELECTION_PREFIX = "managed_selection_v2_"
        val SESSION_AAD = "livedock:managed:v1:session".toByteArray(Charsets.UTF_8)
        val keyLock = Any()
    }
}
