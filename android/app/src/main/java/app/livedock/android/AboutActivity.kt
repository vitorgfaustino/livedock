package app.livedock.android

import android.content.Intent
import android.net.Uri
import android.os.Bundle
import android.widget.Button
import android.widget.ImageButton
import android.widget.TextView
import android.widget.Toast
import androidx.appcompat.app.AppCompatActivity

class AboutActivity : AppCompatActivity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        setContentView(R.layout.activity_about)
        findViewById<ImageButton>(R.id.about_back).setOnClickListener { finish() }
        val version = runCatching {
            packageManager.getPackageInfo(packageName, 0).versionName.orEmpty()
        }.getOrDefault("")
        findViewById<TextView>(R.id.about_version).text = getString(R.string.about_version, version)
        findViewById<Button>(R.id.about_repository).setOnClickListener {
            val url = getString(R.string.about_repository_url)
            runCatching {
                startActivity(Intent(Intent.ACTION_VIEW, Uri.parse(url)))
            }.onFailure {
                Toast.makeText(this, R.string.about_open_failed, Toast.LENGTH_SHORT).show()
            }
        }
    }
}
