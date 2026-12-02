package app.livedock.android.standalone

import android.content.ContentValues
import android.content.Context
import android.database.Cursor
import android.database.sqlite.SQLiteDatabase
import androidx.annotation.WorkerThread
import app.livedock.android.RtspCredentials
import app.livedock.android.generateCredentialKey
import java.io.Closeable
import java.security.KeyStore
import java.util.UUID
import javax.crypto.SecretKey

/** Local configuration only. The caller owns the repository and runs its operations off the UI thread. */
@WorkerThread
internal class StandaloneRepository(
    context: Context,
    databaseName: String = "livedock_standalone.db",
    private val keyAlias: String = "livedock_standalone_catalog_v1"
) : Closeable {
    private val database = StandaloneDatabase(context, databaseName)
    private val db get() = database.writableDatabase

    fun createCamera(name: String, enabled: Boolean = true, order: Int = 0): Camera {
        val id = UUID.randomUUID()
        val now = System.currentTimeMillis()
        db.insertOrThrow("cameras", null, cameraValues(name, enabled, order).apply {
            put("id", id.toString())
            put("created_at", now)
            put("updated_at", now)
        })
        return Camera(id, name, enabled, order, now, now)
    }

    /** Registration entry point: camera and its first source become visible together. */
    fun createCameraWithSource(
        name: String,
        rawEndpoint: String,
        credential: RtspCredentials? = null,
        role: SourceRole = SourceRole.SINGLE
    ): UUID {
        val endpoint = catalogEndpoint(rawEndpoint)
        val cameraId = UUID.randomUUID()
        val sourceId = UUID.randomUUID()
        val now = System.currentTimeMillis()
        val cameraRow = cameraValues(name, enabled = true, order = 0).apply {
            put("id", cameraId.toString())
            put("created_at", now)
            put("updated_at", now)
        }
        transaction { sql ->
            sql.insertOrThrow("cameras", null, cameraRow)
            val secrets = withKey(sourceId, sql) {
                sealEndpoint(endpoint) to credential?.let { sealCredential(endpoint, it) }
            }
            sql.insertOrThrow("sources", null, sourceValues(role, null, enabled = true, order = 0).apply {
                put("id", sourceId.toString())
                put("camera_id", cameraId.toString())
                put("endpoint_record", secrets.first)
                put("credential_record", secrets.second)
            })
        }
        return cameraId
    }

    /**
     * Edits the registration name and, optionally, the origin endpoint or credential.
     * Keeping the credential does not open the Keystore. Replacing the endpoint clears
     * the old association in the same transaction.
     */
    fun updateCameraRegistration(
        cameraId: UUID,
        sourceId: UUID?,
        name: String,
        newEndpoint: String?,
        credentialMode: CredentialEditMode,
        credential: RtspCredentials? = null
    ): Boolean {
        val endpoint = newEndpoint?.let(::catalogEndpoint)
        if (credentialMode == CredentialEditMode.REPLACE) requireNotNull(credential)
        if (credentialMode != CredentialEditMode.REPLACE) require(credential == null)

        return transaction { sql ->
            val camera = sql.rows(
                "SELECT enabled, display_order, updated_at FROM cameras WHERE id = ?",
                cameraId.toString()
            ) { Triple(it.getInt(0) == 1, it.getInt(1), it.getLong(2)) }.singleOrNull()
                ?: return@transaction false

            val stored = if (sourceId == null) {
                if (endpoint == null) return@transaction false
                null
            } else {
                val belongs = sql.rows(
                    "SELECT 1 FROM sources WHERE id = ? AND camera_id = ?",
                    sourceId.toString(),
                    cameraId.toString()
                ) { it.getInt(0) }.isNotEmpty()
                if (!belongs) return@transaction false
                if (endpoint != null && credentialMode == CredentialEditMode.KEEP) {
                    return@transaction false
                }
                sql.sourceRecords(sourceId) ?: return@transaction false
            }

            val values = cameraValues(name, camera.first, camera.second).apply {
                put("updated_at", maxOf(camera.third, System.currentTimeMillis()))
            }
            sql.updateRow("cameras", cameraId, values)

            if (sourceId == null) {
                val newSourceId = UUID.randomUUID()
                val requiredEndpoint = checkNotNull(endpoint)
                val secrets = withKey(newSourceId, sql) {
                    sealEndpoint(requiredEndpoint) to
                        credential?.let { sealCredential(requiredEndpoint, it) }
                }
                sql.insertOrThrow("sources", null, sourceValues(SourceRole.SINGLE, null, true, 0).apply {
                    put("id", newSourceId.toString())
                    put("camera_id", cameraId.toString())
                    put("endpoint_record", secrets.first)
                    put("credential_record", secrets.second)
                })
                return@transaction true
            }

            when {
                endpoint != null -> {
                    val secrets = withKey(sourceId) {
                        sealEndpoint(endpoint) to credential?.let { sealCredential(endpoint, it) }
                    }
                    sql.updateRow("sources", sourceId, ContentValues().apply {
                        put("endpoint_record", secrets.first)
                        if (secrets.second == null) putNull("credential_record")
                        else put("credential_record", secrets.second)
                    })
                }

                credentialMode == CredentialEditMode.KEEP -> Unit

                credentialMode == CredentialEditMode.REMOVE -> sql.updateRow(
                    "sources",
                    sourceId,
                    ContentValues().apply { putNull("credential_record") }
                )

                credentialMode == CredentialEditMode.REPLACE -> {
                    val record = withKey(sourceId) {
                        sealCredential(openEndpoint(checkNotNull(stored).endpoint), checkNotNull(credential))
                    }
                    sql.updateRow("sources", sourceId, ContentValues().apply {
                        put("credential_record", record)
                    })
                }
            }
            true
        }
    }

    fun updateCamera(id: UUID, name: String, enabled: Boolean, order: Int): Boolean {
        val values = cameraValues(name, enabled, order)
        return transaction { sql ->
            val current = sql.rows("SELECT updated_at FROM cameras WHERE id = ?", id.toString()) {
                it.getLong(0)
            }.singleOrNull() ?: return@transaction false
            values.put("updated_at", maxOf(current, System.currentTimeMillis()))
            sql.updateRow("cameras", id, values)
        }
    }

    fun cameras(): List<Camera> = db.rows(
        "SELECT id, name, enabled, display_order, created_at, updated_at FROM cameras ORDER BY display_order, id"
    ) {
        Camera(it.uuid(0), it.getString(1), it.getInt(2) == 1, it.getInt(3), it.getLong(4), it.getLong(5))
    }

    fun deleteCamera(id: UUID) = db.deleteRow("cameras", id)

    fun createSource(
        cameraId: UUID,
        rawEndpoint: String,
        role: SourceRole = SourceRole.SINGLE,
        name: String? = null,
        enabled: Boolean = true,
        order: Int = 0,
        credential: RtspCredentials? = null
    ): UUID {
        val endpoint = catalogEndpoint(rawEndpoint)
        val values = sourceValues(role, name, enabled, order)
        val id = UUID.randomUUID()
        transaction { sql ->
            val secrets = withKey(id, sql) {
                sealEndpoint(endpoint) to credential?.let { sealCredential(endpoint, it) }
            }
            values.put("id", id.toString())
            values.put("camera_id", cameraId.toString())
            values.put("endpoint_record", secrets.first)
            values.put("credential_record", secrets.second)
            sql.insertOrThrow("sources", null, values)
        }
        return id
    }

    fun updateSource(id: UUID, role: SourceRole, name: String?, enabled: Boolean, order: Int): Boolean {
        val values = sourceValues(role, name, enabled, order)
        return db.updateRow("sources", id, values)
    }

    /** Explicit replacement clears the association, including on equivalent URL re-entry. */
    fun replaceSourceEndpoint(id: UUID, rawEndpoint: String): Boolean {
        val endpoint = catalogEndpoint(rawEndpoint)
        return transaction { sql ->
            if (sql.sourceRecords(id) == null) return@transaction false
            val record = withKey(id) { sealEndpoint(endpoint) }
            sql.updateRow("sources", id, ContentValues().apply {
                put("endpoint_record", record)
                putNull("credential_record")
            })
        }
    }

    fun replaceSourceCredential(id: UUID, credential: RtspCredentials): Boolean = transaction { sql ->
        val stored = sql.sourceRecords(id) ?: return@transaction false
        val record = withKey(id) { sealCredential(openEndpoint(stored.endpoint), credential) }
        sql.updateRow("sources", id, ContentValues().apply { put("credential_record", record) })
    }

    fun removeSourceCredential(id: UUID) =
        db.updateRow("sources", id, ContentValues().apply { putNull("credential_record") })

    fun sources(cameraId: UUID): List<VideoSource> = db.rows(
        """
        SELECT id, role, name, enabled, display_order, credential_record IS NOT NULL
        FROM sources WHERE camera_id = ? ORDER BY display_order, id
        """.trimIndent(),
        cameraId.toString()
    ) {
        VideoSource(
            it.uuid(0), cameraId, SourceRole.valueOf(it.getString(1)), it.getString(2),
            it.getInt(3) == 1, it.getInt(4), it.getInt(5) == 1
        )
    }

    fun resolveSource(id: UUID): SourceConnection {
        val row = db.sourceRecords(id) ?: return SourceConnection.Missing
        if (!row.enabled) return SourceConnection.Disabled
        return try {
            withKey(id) {
                val endpoint = openEndpoint(row.endpoint)
                if (endpoint.scheme != "rtsp") {
                    SourceConnection.UnsupportedTransport
                } else {
                    SourceConnection.Ready(endpoint, row.credential?.let { openCredential(endpoint, it) })
                }
            }
        } catch (_: SourceSecretsUnavailable) {
            SourceConnection.Unavailable
        }
    }

    fun deleteSource(id: UUID) = db.deleteRow("sources", id)

    /**
     * Saves the camera and its MAIN/SUB streams in one transaction. A stream with
     * an empty endpoint is kept as-is; [StreamEdit.remove] deletes it explicitly.
     */
    fun saveCameraStreams(cameraId: UUID?, name: String, main: StreamEdit, sub: StreamEdit): Boolean =
        transaction { sql ->
            val camera = if (cameraId == null) {
                val id = UUID.randomUUID()
                val now = System.currentTimeMillis()
                sql.insertOrThrow("cameras", null, cameraValues(name, enabled = true, order = 0).apply {
                    put("id", id.toString())
                    put("created_at", now)
                    put("updated_at", now)
                })
                id
            } else {
                val current = sql.rows("SELECT enabled, display_order, updated_at FROM cameras WHERE id = ?", cameraId.toString()) {
                    Triple(it.getInt(0) == 1, it.getInt(1), it.getLong(2))
                }.singleOrNull() ?: return@transaction false
                val values = cameraValues(name, current.first, current.second).apply {
                    put("updated_at", maxOf(current.third, System.currentTimeMillis()))
                }
                sql.updateRow("cameras", cameraId, values)
                cameraId
            }

            if (!sql.applyStreamEdit(camera, SourceRole.MAIN, main) ||
                !sql.applyStreamEdit(camera, SourceRole.SUB, sub)
            ) {
                return@transaction false
            }
            val remaining = sql.rows("SELECT 1 FROM sources WHERE camera_id = ? LIMIT 1", camera.toString()) { it.getInt(0) }
            remaining.isNotEmpty()
        }

    private fun SQLiteDatabase.applyStreamEdit(cameraId: UUID, role: SourceRole, edit: StreamEdit): Boolean {
        val acceptedRoles = if (role == SourceRole.MAIN) listOf(SourceRole.MAIN, SourceRole.SINGLE) else listOf(SourceRole.SUB)
        val placeholders = acceptedRoles.joinToString(",") { "?" }
        val existingId = rows(
            "SELECT id FROM sources WHERE camera_id = ? AND role IN ($placeholders) ORDER BY CASE role WHEN 'MAIN' THEN 0 WHEN 'SINGLE' THEN 1 ELSE 2 END LIMIT 1",
            cameraId.toString(),
            *acceptedRoles.map { it.name }.toTypedArray()
        ) { it.uuid(0) }.singleOrNull()

        if (edit.remove) {
            if (existingId != null) deleteRow("sources", existingId)
            return true
        }
        val endpointText = edit.endpoint.trim()
        if (endpointText.isEmpty()) return existingId != null || edit.sourceId == null
        val endpoint = catalogEndpoint(endpointText)
        val stored = existingId?.let { rawSource(it) }
        val endpointChanged = stored != null && stored.endpoint != endpoint.url
        if (edit.credentialMode == CredentialEditMode.KEEP && endpointChanged && stored?.credential != null) {
            return false
        }

        val sourceId = existingId ?: UUID.randomUUID()
        val secrets = withKey(sourceId, if (existingId == null) this else null) {
            val credential = when (edit.credentialMode) {
                CredentialEditMode.KEEP -> stored?.credential
                CredentialEditMode.REMOVE -> null
                CredentialEditMode.REPLACE -> {
                    val credential = RtspCredentials(edit.user, edit.password)
                    sealCredential(endpoint, credential)
                }
            }
            sealEndpoint(endpoint) to credential
        }
        val values = sourceValues(role, null, enabled = true, order = if (role == SourceRole.MAIN) 0 else 1).apply {
            put("endpoint_record", secrets.first)
            if (secrets.second == null) putNull("credential_record") else put("credential_record", secrets.second)
        }
        if (existingId != null) {
            updateRow("sources", existingId, values)
        } else {
            values.put("id", sourceId.toString())
            values.put("camera_id", cameraId.toString())
            insertOrThrow("sources", null, values)
        }
        return true
    }

    private class StoredRawSource(val endpoint: String, val credential: String?)
    private fun SQLiteDatabase.rawSource(id: UUID): StoredRawSource? = rows(
        "SELECT endpoint_record, credential_record FROM sources WHERE id = ?",
        id.toString()
    ) { StoredRawSource(it.getString(0), it.getString(1)) }.singleOrNull()

    fun createPanel(name: String, layout: PanelLayout): Panel {
        val values = panelValues(name, layout)
        val id = UUID.randomUUID()
        values.put("id", id.toString())
        db.insertOrThrow("panels", null, values)
        return Panel(id, name, layout)
    }

    fun updatePanel(id: UUID, name: String, layout: PanelLayout): Boolean {
        val values = panelValues(name, layout)
        return db.updateRow("panels", id, values)
    }

    fun panels(): List<Panel> = db.rows("SELECT id, name, layout_slots FROM panels ORDER BY name, id") {
        Panel(it.uuid(0), it.getString(1), PanelLayout.fromSlots(it.getInt(2)))
    }

    fun panelItems(panelId: UUID): List<PanelItem> = db.rows(
        "SELECT camera_id, preferred_source_id FROM panel_items WHERE panel_id = ? ORDER BY position",
        panelId.toString()
    ) {
        PanelItem(it.uuid(0), it.getString(1)?.let(UUID::fromString))
    }

    /**
     * Basic persisted grid selection. It reuses the catalog panel schema without
     * introducing an advanced panel management system.
     */
    fun gridSelection(): List<UUID> {
        val panelId = db.rows(
            "SELECT id FROM panels WHERE name = ? ORDER BY id LIMIT 1",
            GRID_PANEL_NAME
        ) { it.uuid(0) }.singleOrNull() ?: return emptyList()
        return panelItems(panelId).map { it.cameraId }
    }

    /** Persists up to twelve selected cameras; the visual layout is separate. */
    fun saveGridSelection(cameraIds: List<UUID>): Boolean {
        if (cameraIds.distinct().size != cameraIds.size) return false
        if (cameraIds.isEmpty()) {
            db.delete("panels", "name = ?", arrayOf(GRID_PANEL_NAME))
            return true
        }
        val layout = CameraFormPolicy.gridLayoutForCount(cameraIds.size) ?: return false
        return transaction { sql ->
            val existing = sql.rows(
                "SELECT id FROM panels WHERE name = ? ORDER BY id LIMIT 1",
                GRID_PANEL_NAME
            ) { it.uuid(0) }.singleOrNull()
            val panelId = existing ?: UUID.randomUUID().also { id ->
                sql.insertOrThrow("panels", null, panelValues(GRID_PANEL_NAME, layout).apply {
                    put("id", id.toString())
                })
            }
            if (existing != null) {
                sql.updateRow("panels", panelId, ContentValues().apply {
                    put("layout_slots", layout.slots)
                })
            }
            sql.delete("panel_items", "panel_id = ?", arrayOf(panelId.toString()))
            cameraIds.forEachIndexed { position, cameraId ->
                sql.insertOrThrow("panel_items", null, ContentValues().apply {
                    put("panel_id", panelId.toString())
                    put("position", position)
                    put("camera_id", cameraId.toString())
                    putNull("preferred_source_id")
                })
            }
            true
        }
    }

    /** The list defines logical position. A failed insert restores the entire old order. */
    fun replacePanelItems(panelId: UUID, items: List<PanelItem>): Boolean = transaction { sql ->
        val id = panelId.toString()
        if (sql.rows("SELECT 1 FROM panels WHERE id = ?", id) { it.getInt(0) }.isEmpty()) {
            return@transaction false
        }
        sql.delete("panel_items", "panel_id = ?", arrayOf(id))
        items.forEachIndexed { position, item ->
            sql.insertOrThrow("panel_items", null, ContentValues().apply {
                put("panel_id", id)
                put("position", position)
                put("camera_id", item.cameraId.toString())
                put("preferred_source_id", item.preferredSourceId?.toString())
            })
        }
        true
    }

    fun deletePanel(id: UUID) = db.deleteRow("panels", id)

    override fun close() = database.close()

    private fun cameraValues(name: String, enabled: Boolean, order: Int) = ContentValues().apply {
        validateCatalogName(name)
        require(order >= 0)
        put("name", name)
        put("enabled", enabled)
        put("display_order", order)
    }

    private fun sourceValues(role: SourceRole, name: String?, enabled: Boolean, order: Int) =
        ContentValues().apply {
            name?.let(::validateCatalogName)
            require(order >= 0)
            put("role", role.name)
            put("name", name)
            put("enabled", enabled)
            put("display_order", order)
        }

    private fun panelValues(name: String, layout: PanelLayout) = ContentValues().apply {
        validateCatalogName(name)
        put("name", name)
        put("layout_slots", layout.slots)
    }

    private fun <T> transaction(action: (SQLiteDatabase) -> T): T {
        val sql = db
        sql.beginTransaction()
        try {
            val result = action(sql)
            sql.setTransactionSuccessful()
            return result
        } finally {
            sql.endTransaction()
        }
    }

    private class StoredSource(val enabled: Boolean, val endpoint: String, val credential: String?)

    private fun SQLiteDatabase.sourceRecords(id: UUID): StoredSource? = rows(
        """
        SELECT sources.enabled AND cameras.enabled, endpoint_record, credential_record
        FROM sources JOIN cameras ON cameras.id = sources.camera_id WHERE sources.id = ?
        """.trimIndent(),
        id.toString()
    ) { StoredSource(it.getInt(0) == 1, it.getString(1), it.getString(2)) }.singleOrNull()

    /** Key creation is possible only while inserting in an empty catalog, under the write transaction. */
    private fun <T> withKey(
        id: UUID,
        creationDatabase: SQLiteDatabase? = null,
        action: SourceSecrets.() -> T
    ): T {
        try {
            val store = KeyStore.getInstance("AndroidKeyStore").apply { load(null) }
            val key = store.getKey(keyAlias, null) as? SecretKey ?: run {
                check(creationDatabase != null && !store.containsAlias(keyAlias))
                val existing = creationDatabase.rows("SELECT 1 FROM sources LIMIT 1") { it.getInt(0) }
                check(existing.isEmpty())
                generateCredentialKey(keyAlias)
            }
            return SourceSecrets(key, id).action()
        } catch (_: Exception) {
            // Do not propagate provider messages or parser details containing configuration data.
            throw SourceSecretsUnavailable()
        }
    }

    private fun Cursor.uuid(index: Int): UUID = UUID.fromString(getString(index))

    private fun SQLiteDatabase.updateRow(table: String, id: UUID, values: ContentValues) =
        update(table, values, "id = ?", arrayOf(id.toString())) == 1

    private fun SQLiteDatabase.deleteRow(table: String, id: UUID) =
        delete(table, "id = ?", arrayOf(id.toString())) == 1

    private fun <T> SQLiteDatabase.rows(
        query: String,
        vararg args: String,
        read: (Cursor) -> T
    ): List<T> = rawQuery(query, args).use { cursor ->
        buildList { while (cursor.moveToNext()) add(read(cursor)) }
    }

    private companion object {
        const val GRID_PANEL_NAME = "Grade"
    }
}

internal class SourceSecretsUnavailable : IllegalStateException("Proteção da origem indisponível")
