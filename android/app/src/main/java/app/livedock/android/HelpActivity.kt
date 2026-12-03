package app.livedock.android

import android.content.Intent
import android.os.Bundle
import android.widget.Button
import android.widget.ImageButton
import androidx.appcompat.app.AppCompatActivity

class HelpActivity : AppCompatActivity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        setContentView(R.layout.activity_help)
        findViewById<ImageButton>(R.id.help_back).setOnClickListener { finish() }
        findViewById<Button>(R.id.help_protocol_action).setOnClickListener {
            startActivity(Intent(this, ProtocolHelpActivity::class.java))
        }
    }
}
