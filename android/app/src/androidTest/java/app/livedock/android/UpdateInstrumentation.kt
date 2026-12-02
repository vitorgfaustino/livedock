package app.livedock.android

import android.content.Context
import android.os.Bundle
import androidx.core.content.FileProvider
import app.livedock.android.updates.UpdateJson
import app.livedock.android.updates.UpdatePolicy
import app.livedock.android.updates.UpdateVerifier
import org.json.JSONObject
import java.io.File
import java.util.UUID

/** Device-level checks that use the real org.json and Android package parser. */
internal class UpdateInstrumentation(private val context: Context) {
    fun exercise(result: Bundle) {
        val json = JSONObject(
            """
            {
              "id": "update-1",
              "channel": "default",
              "package": "app.livedock.android",
              "version_name": "0.1.0-alpha.4",
              "version_code": 4,
              "sha256": "${"a".repeat(64)}",
              "size": 2000000,
              "min_sdk": 31,
              "target_sdk": 34,
              "release_notes": "Notas",
              "download_path": "/api/v1/devices/updates/update-1/download"
            }
            """.trimIndent()
        )
        val update = checkNotNull(UpdateJson.parse(json)) { "valid metadata was rejected" }
        check(update.versionCode == 4L)
        check(UpdateJson.parse(UpdateJson.toJson(update)) == update)
        check(UpdateJson.parse(JSONObject(json.toString()).put("sha256", "xyz")) == null)
        check(UpdateJson.parse(JSONObject(json.toString()).put("download_path", "https://evil.example/apk")) == null)
        check(UpdateJson.parse(JSONObject(json.toString()).put("download_path", "/api/v1/devices/updates/other/download")) == null)
        result.putString("metadata", "PASS")

        check(UpdatePolicy.isUpdateAvailable(3, 4))
        check(!UpdatePolicy.isUpdateAvailable(4, 4))
        check(UpdatePolicy.isCompatible(31, 31))
        check(!UpdatePolicy.isCompatible(34, 31))
        result.putString("policy", "PASS")

        val installed = UpdateVerifier.installedApp(context)
        check(installed.packageName == context.packageName)
        check(installed.versionCode > 0)
        check(installed.signingCertificateSha256.length == 64)
        result.putString("installedCertificate", "PASS")

        val file = File(context.cacheDir, "update-sha-" + UUID.randomUUID() + ".bin")
        try {
            file.writeBytes("LiveDock update fixture".toByteArray())
            val hash = UpdateVerifier.sha256(file)
            check(hash.length == 64 && hash.all { it in '0'..'9' || it in 'a'..'f' })
        } finally {
            file.delete()
        }
        result.putString("sha256", "PASS")

        val authority = "${context.packageName}.updates"
        val ready = File(context.filesDir, "updates/ready/${UUID.randomUUID()}.apk")
        try {
            check(ready.parentFile?.let { it.isDirectory || it.mkdirs() } == true)
            ready.writeBytes("APK URI fixture".toByteArray())
            val uri = FileProvider.getUriForFile(context, authority, ready)
            check(uri.scheme == "content" && uri.authority == authority)
            check(context.contentResolver.openInputStream(uri)?.use { it.readBytes().contentEquals(ready.readBytes()) } == true)
            for (outside in listOf(
                File(context.filesDir, "updates/staging/disposable.part"),
                File(context.filesDir, "updates/legacy.apk"),
                File(context.filesDir, "unrelated-store.bin"),
                context.getDatabasePath("unrelated-fixture.db"),
                File(context.cacheDir, "unrelated-fixture"),
                File(context.filesDir.parentFile, "shared_prefs/unrelated-fixture.xml")
            )) {
                check(runCatching { FileProvider.getUriForFile(context, authority, outside) }
                    .exceptionOrNull() is IllegalArgumentException)
            }
        } finally {
            ready.delete()
        }
        result.putString("fileProviderScope", "PASS")
    }
}
