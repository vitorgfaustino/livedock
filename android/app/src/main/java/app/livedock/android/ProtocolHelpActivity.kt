package app.livedock.android

import android.os.Bundle
import android.view.View
import android.widget.ImageButton
import android.widget.ImageView
import android.widget.TextView
import androidx.appcompat.app.AppCompatActivity

class ProtocolHelpActivity : AppCompatActivity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        setContentView(R.layout.activity_protocol_help)
        findViewById<ImageButton>(R.id.protocol_help_back).setOnClickListener { finish() }
        val technical = findViewById<TextView>(R.id.protocol_help_technical)
        val chevron = findViewById<ImageView>(R.id.protocol_help_technical_chevron)
        findViewById<View>(R.id.protocol_help_technical_row).setOnClickListener {
            val show = technical.visibility != TextView.VISIBLE
            technical.visibility = if (show) TextView.VISIBLE else TextView.GONE
            chevron.animate().rotation(if (show) 180f else 0f).setDuration(160).start()
        }
    }
}
