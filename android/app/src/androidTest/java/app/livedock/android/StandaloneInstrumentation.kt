package app.livedock.android

import android.content.Context
import android.database.sqlite.SQLiteConstraintException
import android.database.sqlite.SQLiteDatabase
import android.database.sqlite.SQLiteException
import android.os.Bundle
import app.livedock.android.standalone.CredentialEditMode
import app.livedock.android.standalone.PanelItem
import app.livedock.android.standalone.PanelLayout
import app.livedock.android.standalone.SourceConnection
import app.livedock.android.standalone.SourceRole
import app.livedock.android.standalone.SourceSecretsUnavailable
import app.livedock.android.standalone.StandaloneDatabase
import app.livedock.android.standalone.StandaloneRepository
import java.security.KeyStore
import java.util.UUID

internal class StandaloneInstrumentation(private val context: Context) {
    private val endpoint = "rtsp://camera.example/fixture-path-secret?token=fixture-query-secret"
    private val changed = "rtsp://camera.example/fixture-path-secret?token=fixture-replacement"
    private val a = RtspCredentials("fixture-user-main", "fixture-password-main")
    private val b = RtspCredentials("fixture-user-sub", "fixture-password-sub")

    fun exercise(result: Bundle) {
        val isolatedPackage = context.packageName == "app.livedock.android.phase02b"
        check(
            context.packageName == "app.livedock.android.debug" || isolatedPackage
        ) { "Pacote de teste isolado obrigatório" }
        val cases = mutableMapOf<String, (Fixture) -> Unit>()
        cases["modelAndReopen"] = ::modelAndReopen
        cases["panelIntegrityAndRollback"] = ::panelIntegrityAndRollback
        cases["credentialIsolation"] = ::credentialIsolation
        cases["atomicWritesAndMissingKey"] = ::atomicWritesAndMissingKey
        if (isolatedPackage) {
            cases["schemaAndLegacyIsolation"] = ::schemaAndLegacyIsolation
        } else {
            result.putString(
                "schemaAndLegacyIsolation",
                "SKIP/requires the historical isolated package"
            )
        }
        cases["registrationAndReopen"] = ::registrationAndReopen
        cases["editKeepsOrRevokesCredential"] = ::editKeepsOrRevokesCredential
        cases["deleteAndGridSelection"] = ::deleteAndGridSelection
        var passed = 0
        cases.forEach { (name, test) ->
            val outcome = runCatching { test(Fixture(context)) }
            result.putString(
                name,
                if (outcome.isSuccess) {
                    "PASS"
                } else {
                    "FAIL/${outcome.exceptionOrNull()?.javaClass?.simpleName}:" +
                        "${outcome.exceptionOrNull()?.message.orEmpty().take(120)}"
                }
            )
            if (outcome.isSuccess) passed++
        }
        result.putInt("passed", passed)
        check(passed == cases.size)
    }

    private fun modelAndReopen(f: Fixture) = f.use {
        val cameraId = f.repository().use { repo ->
            val camera = repo.createCamera("A", order = 2)
            val first = repo.createCamera("B", order = 1)
            check(repo.cameras().map { it.id } == listOf(first.id, camera.id))
            check(repo.updateCamera(camera.id, "A atualizada", enabled = true, order = 0))
            val updated = repo.cameras().first()
            check(updated.id == camera.id && updated.createdAtMillis == camera.createdAtMillis)
            check(updated.updatedAtMillis >= camera.updatedAtMillis)
            check(repo.sources(first.id).isEmpty() && repo.sources(camera.id).isEmpty())
            expect<IllegalArgumentException> { repo.createCamera("  ") }
            expect<IllegalArgumentException> { repo.createSource(camera.id, endpoint, order = -1) }
            expect<SQLiteConstraintException> { repo.createSource(UUID.randomUUID(), endpoint) }
            val source = repo.createSource(camera.id, endpoint)
            check(repo.sources(camera.id).single().role == SourceRole.SINGLE)
            check(repo.resolveSource(source) is SourceConnection.Ready)
            val main = repo.createSource(camera.id, endpoint, SourceRole.MAIN, order = 2)
            check(source != main)
            check(repo.updateSource(main, SourceRole.SUB, "Secundária", enabled = false, order = 1))
            check(repo.resolveSource(main) == SourceConnection.Disabled)
            check(repo.sources(camera.id).map { it.id } == listOf(source, main))
            check(repo.updateCamera(camera.id, "A atualizada", enabled = false, order = 0))
            check(repo.resolveSource(source) == SourceConnection.Disabled)
            check(repo.updateCamera(camera.id, "A atualizada", enabled = true, order = 0))
            camera.id
        }
        f.repository().use { repo ->
            val camera = repo.cameras().first()
            check(camera.id == cameraId && camera.name == "A atualizada")
            val source = repo.sources(camera.id).first()
            check((repo.resolveSource(source.id) as SourceConnection.Ready).endpoint.url == endpoint)
            check(repo.deleteSource(source.id) && repo.resolveSource(source.id) == SourceConnection.Missing)
            check(!repo.deleteSource(source.id))
        }
    }

    private fun panelIntegrityAndRollback(f: Fixture) = f.use {
        f.repository().use { repo ->
            val a = repo.createCamera("A").id
            val b = repo.createCamera("B").id
            val preferred = repo.createSource(a, endpoint)
            val one = repo.createPanel("A", PanelLayout.NINE)
            val two = repo.createPanel("B", PanelLayout.TWELVE)
            check(repo.panels().map { it.layout } == listOf(PanelLayout.NINE, PanelLayout.TWELVE))
            check(repo.panelItems(one.id).isEmpty())
            val item = PanelItem(a, preferred)
            val order = listOf(PanelItem(b), item)
            check(repo.replacePanelItems(one.id, order) && repo.replacePanelItems(two.id, listOf(item)))
            check(repo.updateCamera(a, "A atualizada", enabled = true, order = 1))
            check(repo.updatePanel(one.id, "Editado", PanelLayout.FOUR))
            check(repo.panelItems(one.id) == order && repo.panelItems(two.id) == listOf(item))
            expect<SQLiteConstraintException> {
                repo.replacePanelItems(one.id, listOf(item, PanelItem(b, preferred)))
            }
            expect<SQLiteConstraintException> {
                repo.replacePanelItems(one.id, listOf(PanelItem(UUID.randomUUID())))
            }
            expect<SQLiteConstraintException> { repo.replacePanelItems(one.id, listOf(item, item)) }
            check(repo.panelItems(one.id) == order)
            check(!repo.replacePanelItems(UUID.randomUUID(), listOf(item)))
            check(repo.replacePanelItems(one.id, order.reversed()))
            check(repo.deleteSource(preferred))
            check(repo.panelItems(one.id) == listOf(PanelItem(a), PanelItem(b)))
            val next = repo.createSource(a, endpoint)
            check(repo.replacePanelItems(two.id, listOf(PanelItem(a, next))))
            check(repo.deleteCamera(a) && repo.sources(a).isEmpty())
            check(repo.panelItems(one.id) == listOf(PanelItem(b)) && repo.panelItems(two.id).isEmpty())
            check(repo.deletePanel(one.id) && repo.panelItems(one.id).isEmpty())
        }
        f.sql { db -> db.rawQuery("PRAGMA foreign_key_check", null).use { check(!it.moveToNext()) } }
    }

    private fun credentialIsolation(f: Fixture) = f.use {
        f.repository().use { repo ->
            val camera = repo.createCamera("A").id
            val main = repo.createSource(camera, endpoint, SourceRole.MAIN, credential = a)
            val sub = repo.createSource(camera, endpoint, SourceRole.SUB, credential = b)
            val anonymous = repo.createSource(camera, endpoint)
            check((repo.resolveSource(anonymous) as SourceConnection.Ready).credentials == null)
            check((repo.resolveSource(main) as SourceConnection.Ready).credentials?.password == a.password)
            check((repo.resolveSource(sub) as SourceConnection.Ready).credentials?.password == b.password)
            val tls = repo.createSource(camera, "rtsps://camera.example/live", credential = a)
            check(repo.resolveSource(tls) == SourceConnection.UnsupportedTransport)
            f.sql { db ->
                val endpointRecord = f.record(db, main, "endpoint_record")
                val record = f.record(db, main, "credential_record")
                listOf("camera.example", "fixture-path-secret", "fixture-query-secret", a.user, a.password).forEach {
                    check(it !in endpointRecord && it !in record)
                }
                db.execSQL("UPDATE sources SET credential_record = ? WHERE id = ?", arrayOf(record, sub.toString()))
                check(repo.resolveSource(sub) == SourceConnection.Unavailable)
                check(repo.replaceSourceEndpoint(main, changed))
                val resolved = repo.resolveSource(main) as SourceConnection.Ready
                check(resolved.endpoint.url == changed && resolved.credentials == null)
                db.execSQL("UPDATE sources SET credential_record = ? WHERE id = ?", arrayOf(record, main.toString()))
                check(repo.resolveSource(main) == SourceConnection.Unavailable)
                check(repo.removeSourceCredential(main))
                db.execSQL("UPDATE sources SET endpoint_record = ? WHERE id = ?", arrayOf(endpointRecord, sub.toString()))
                check(repo.resolveSource(sub) == SourceConnection.Unavailable)
            }
            check(repo.replaceSourceCredential(main, b))
            check((repo.resolveSource(main) as SourceConnection.Ready).credentials?.password == b.password)
            check(repo.removeSourceCredential(main))
            check((repo.resolveSource(main) as SourceConnection.Ready).credentials == null)
        }
    }

    private fun atomicWritesAndMissingKey(f: Fixture) = f.use {
        f.repository().use { repo ->
            val camera = repo.createCamera("A").id
            val id = repo.createSource(camera, endpoint, credential = a)
            check(f.keys.containsAlias(f.alias))
            f.sql { db ->
                db.execSQL("""
                    CREATE TRIGGER fail_update AFTER UPDATE OF endpoint_record ON sources
                    BEGIN SELECT RAISE(ABORT, 'fixture'); END
                """.trimIndent())
                expect<SQLiteConstraintException> { repo.replaceSourceEndpoint(id, changed) }
                db.execSQL("DROP TRIGGER fail_update")
            }
            val old = repo.resolveSource(id) as SourceConnection.Ready
            check(old.endpoint.url == endpoint && old.credentials?.password == a.password)
            f.keys.deleteEntry(f.alias)
            check(repo.resolveSource(id) == SourceConnection.Unavailable)
            expect<SourceSecretsUnavailable> { repo.replaceSourceCredential(id, b) }
            expect<SourceSecretsUnavailable> { repo.createSource(camera, changed) }
            check(!f.keys.containsAlias(f.alias) && repo.sources(camera).size == 1)
            check(repo.deleteSource(id))
            val replacement = repo.createSource(camera, changed)
            check((repo.resolveSource(replacement) as SourceConnection.Ready).credentials == null)
        }
    }

    private fun schemaAndLegacyIsolation(f: Fixture) = f.use {
        val names = listOf("livedock", "livedock_credentials", "livedock_credentials_by_source_v1")
        val prefs = names.map { context.getSharedPreferences(it, Context.MODE_PRIVATE) }
        check(prefs.all { it.all.isEmpty() })
        try {
            check(prefs[0].edit().putString("last_url_sanitized", "rtsp://camera.example/fixture").putBoolean("tcp", false).commit())
            check(prefs[1].edit().putString("password", "fixture-incomplete-record").commit())
            check(prefs[2].edit().putString("source_v1_fixture", "fixture-invalid-envelope").commit())
            val snapshot = prefs.map { it.all }
            repeat(2) {
                f.repository().use { repo -> check(repo.cameras().isEmpty() && repo.panels().isEmpty()) }
                check(prefs.map { it.all } == snapshot)
                check(!f.keys.containsAlias(f.alias))
            }
            f.sql { db ->
                check(db.version == 1)
                db.rawQuery("PRAGMA foreign_keys", null).use { check(it.moveToFirst() && it.getInt(0) == 1) }
            }
            listOf(2, 1).forEach { unsupported ->
                SQLiteDatabase.openDatabase(context.getDatabasePath(f.name).path, null, SQLiteDatabase.OPEN_READWRITE).use {
                    it.version = unsupported
                }
                if (unsupported == 2) {
                    expect<SQLiteException> { f.repository().use { it.cameras() } }
                }
            }
            f.repository().use { check(it.cameras().isEmpty()) }
        } finally {
            names.forEach(context::deleteSharedPreferences)
        }
    }

    private fun registrationAndReopen(f: Fixture) = f.use {
        val cameraId = f.repository().use { repo ->
            val id = repo.createCameraWithSource("Câmera sintética", endpoint, credential = a)
            val camera = repo.cameras().single()
            check(camera.id == id && camera.name == "Câmera sintética")
            val source = repo.sources(id).single()
            val ready = repo.resolveSource(source.id) as SourceConnection.Ready
            check(ready.endpoint.url == endpoint && ready.credentials?.password == a.password)
            check(repo.saveGridSelection(listOf(id)))
            check(repo.gridSelection() == listOf(id))
            check(repo.panels().single().layout == PanelLayout.SINGLE)
            f.sql { db ->
                val endpointRecord = f.record(db, source.id, "endpoint_record")
                val credentialRecord = f.record(db, source.id, "credential_record")
                listOf(
                    "camera.example",
                    "fixture-path-secret",
                    "fixture-query-secret",
                    a.user,
                    a.password
                ).forEach {
                    check(it !in endpointRecord && it !in credentialRecord)
                }
            }
            id
        }
        f.repository().use { repo ->
            check(repo.cameras().single().id == cameraId)
            check(repo.gridSelection() == listOf(cameraId))
            val source = repo.sources(cameraId).single()
            val ready = repo.resolveSource(source.id) as SourceConnection.Ready
            check(ready.endpoint.url == endpoint && ready.credentials?.password == a.password)
        }
    }

    private fun editKeepsOrRevokesCredential(f: Fixture) = f.use {
        f.repository().use { repo ->
            val cameraId = repo.createCameraWithSource("Original", endpoint, credential = a)
            val sourceId = repo.sources(cameraId).single().id

            check(repo.updateCameraRegistration(cameraId, sourceId, "Somente nome", null, CredentialEditMode.KEEP))
            val kept = repo.resolveSource(sourceId) as SourceConnection.Ready
            check(repo.cameras().single().name == "Somente nome")
            check(kept.endpoint.url == endpoint && kept.credentials?.password == a.password)

            check(!repo.updateCameraRegistration(cameraId, sourceId, "Inválido", changed, CredentialEditMode.KEEP))
            val unchanged = repo.resolveSource(sourceId) as SourceConnection.Ready
            check(unchanged.endpoint.url == endpoint && unchanged.credentials?.password == a.password)

            check(repo.updateCameraRegistration(cameraId, sourceId, "Endpoint novo", changed, CredentialEditMode.REMOVE))
            val revoked = repo.resolveSource(sourceId) as SourceConnection.Ready
            check(revoked.endpoint.url == changed && revoked.credentials == null)
            f.sql { db ->
                db.rawQuery("SELECT credential_record FROM sources WHERE id = ?", arrayOf(sourceId.toString())).use {
                    check(it.moveToFirst() && it.isNull(0))
                }
            }

            check(repo.updateCameraRegistration(cameraId, sourceId, "Endpoint novo", null, CredentialEditMode.REPLACE, b))
            check((repo.resolveSource(sourceId) as SourceConnection.Ready).credentials?.password == b.password)

            check(repo.updateCameraRegistration(cameraId, sourceId, "Endpoint novo", null, CredentialEditMode.REMOVE))
            check((repo.resolveSource(sourceId) as SourceConnection.Ready).credentials == null)
        }
    }

    private fun deleteAndGridSelection(f: Fixture) = f.use {
        f.repository().use { repo ->
            val first = repo.createCameraWithSource("A", endpoint, credential = a)
            val second = repo.createCameraWithSource("B", endpoint, credential = b)
            val third = repo.createCameraWithSource("C", changed)
            val fourth = repo.createCameraWithSource("D", "rtsp://camera.example/live/four")
            val fifth = repo.createCameraWithSource("E", "rtsp://camera.example/live/five")

            check((repo.resolveSource(repo.sources(first).single().id) as SourceConnection.Ready).credentials?.password == a.password)
            check((repo.resolveSource(repo.sources(second).single().id) as SourceConnection.Ready).credentials?.password == b.password)

            check(repo.saveGridSelection(listOf(first, second)))
            check(repo.gridSelection() == listOf(first, second))
            check(repo.panels().single().layout == PanelLayout.TWO)
            check(repo.saveGridSelection(listOf(first, second, third, fourth, fifth)))
            check(repo.gridSelection() == listOf(first, second, third, fourth, fifth))
            check(repo.panels().single().layout == PanelLayout.SIX)
            check(!repo.saveGridSelection(listOf(first, first)))
            check(repo.gridSelection() == listOf(first, second, third, fourth, fifth))

            check(repo.deleteCamera(first))
            check(repo.sources(first).isEmpty())
            check(repo.gridSelection() == listOf(second, third, fourth, fifth))

            check(repo.saveGridSelection(emptyList()))
            check(repo.gridSelection().isEmpty())
        }
    }

    private inline fun <reified T : Exception> expect(action: () -> Unit) {
        val failure = runCatching(action).exceptionOrNull()
        check(failure is T)
    }

    private class Fixture(private val context: Context) : AutoCloseable {
        val name = "phase02a_${UUID.randomUUID()}.db"
        val alias = name.removeSuffix(".db")
        val keys = KeyStore.getInstance("AndroidKeyStore").apply { load(null) }

        fun repository() = StandaloneRepository(context, name, alias)

        fun sql(action: (SQLiteDatabase) -> Unit) =
            StandaloneDatabase(context, name).use { action(it.writableDatabase) }

        fun record(db: SQLiteDatabase, id: UUID, column: String): String =
            db.rawQuery("SELECT $column FROM sources WHERE id = ?", arrayOf(id.toString())).use {
                check(it.moveToFirst())
                it.getString(0)
            }

        override fun close() {
            context.deleteDatabase(name)
            if (keys.containsAlias(alias)) keys.deleteEntry(alias)
        }
    }
}
