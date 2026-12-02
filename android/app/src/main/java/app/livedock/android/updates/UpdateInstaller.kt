package app.livedock.android.updates

import android.content.ActivityNotFoundException
import android.content.ClipData
import android.content.Intent
import android.net.Uri
import android.provider.Settings
import androidx.appcompat.app.AppCompatActivity
import androidx.core.content.FileProvider
import java.io.File

internal object UpdateInstaller {

    const val APK_MIME = "application/vnd.android.package-archive"

    fun canRequestPackageInstalls(activity: AppCompatActivity): Boolean =
        activity.packageManager.canRequestPackageInstalls()

    fun openInstallPermission(activity: AppCompatActivity) {
        val intent = Intent(Settings.ACTION_MANAGE_UNKNOWN_APP_SOURCES).apply {
            data = Uri.parse("package:${activity.packageName}")
        }
        runCatching { activity.startActivity(intent) }
    }

    /** Opens the official Android package installer. Never installs silently. */
    fun requestInstall(activity: AppCompatActivity, file: File): Boolean {
        if (!file.isFile) return false
        val uri = FileProvider.getUriForFile(
            activity,
            "${activity.packageName}.updates",
            file
        )
        val intent = Intent(Intent.ACTION_VIEW).apply {
            setDataAndType(uri, APK_MIME)
            addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION)
            clipData = ClipData.newRawUri("LiveDock update", uri)
        }
        return try {
            activity.startActivity(intent)
            true
        } catch (_: ActivityNotFoundException) {
            false
        } catch (_: SecurityException) {
            false
        }
    }
}
