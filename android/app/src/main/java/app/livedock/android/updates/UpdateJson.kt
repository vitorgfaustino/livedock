package app.livedock.android.updates

import org.json.JSONObject

internal object UpdateJson {

    fun parse(json: JSONObject): UpdateInfo? {
        val id = json.optString("id")
        val packageName = json.optString("package")
        val versionName = json.optString("version_name")
        val versionCode = json.optLong("version_code", 0L)
        val sha256 = json.optString("sha256").lowercase()
        val size = json.optLong("size", 0L)
        val minSdk = json.optInt("min_sdk", 0)
        val targetSdk = json.optInt("target_sdk", 0)
        val downloadPath = json.optString("download_path").takeIf { it.isNotEmpty() }
        if (!UpdatePolicy.isSafeId(id) || packageName.isEmpty() || versionName.isEmpty() ||
            versionCode <= 0 || !UpdatePolicy.isHexSha256(sha256) ||
            size <= 0 || size > UPDATE_MAX_APK_BYTES || minSdk <= 0 || targetSdk < minSdk
        ) {
            return null
        }
        if (downloadPath != null && downloadPath != "/api/v1/devices/updates/$id/download") return null
        return UpdateInfo(
            id = id,
            channel = json.optString("channel", "default").take(32),
            packageName = packageName.take(255),
            versionName = versionName.take(128),
            versionCode = versionCode,
            sha256 = sha256,
            sizeBytes = size,
            minSdk = minSdk,
            targetSdk = targetSdk,
            releaseNotes = json.optString("release_notes").take(4000),
            publishedAt = json.optString("published_at").takeIf { it.isNotEmpty() },
            downloadPath = downloadPath
        )
    }

    fun toJson(update: UpdateInfo): JSONObject = JSONObject().apply {
        put("id", update.id)
        put("channel", update.channel)
        put("package", update.packageName)
        put("version_name", update.versionName)
        put("version_code", update.versionCode)
        put("sha256", update.sha256)
        put("size", update.sizeBytes)
        put("min_sdk", update.minSdk)
        put("target_sdk", update.targetSdk)
        put("release_notes", update.releaseNotes)
        put("published_at", update.publishedAt.orEmpty())
        put("download_path", update.downloadPath.orEmpty())
    }
}
