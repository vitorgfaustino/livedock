package app.livedock.android

import android.content.Intent
import android.net.Uri
import android.widget.Button
import android.widget.TextView
import android.widget.Toast
import androidx.appcompat.app.AlertDialog
import androidx.appcompat.app.AppCompatActivity

internal object AboutDialog {

    @Suppress("DEPRECATION")
    fun show(activity: AppCompatActivity) {
        val view = activity.layoutInflater.inflate(R.layout.dialog_about, null)
        val packageInfo = runCatching {
            activity.packageManager.getPackageInfo(activity.packageName, 0)
        }.getOrNull()
        val version = packageInfo?.let {
            val code = if (android.os.Build.VERSION.SDK_INT >= 28) it.longVersionCode else it.versionCode.toLong()
            "${it.versionName ?: "—"} ($code)"
        } ?: "—"
        view.findViewById<TextView>(R.id.about_version).text =
            activity.getString(R.string.about_version, version)
        view.findViewById<Button>(R.id.about_repository).setOnClickListener {
            val url = activity.getString(R.string.about_repository_url)
            runCatching {
                activity.startActivity(Intent(Intent.ACTION_VIEW, Uri.parse(url)))
            }.onFailure {
                Toast.makeText(activity, R.string.about_open_failed, Toast.LENGTH_SHORT).show()
            }
        }
        AlertDialog.Builder(activity)
            .setTitle(R.string.about_title)
            .setView(view)
            .setPositiveButton(R.string.about_close, null)
            .show()
    }
}
