package app.livedock.android

import android.app.ActivityManager
import android.content.Intent
import android.os.Bundle
import android.view.View
import android.widget.Button
import android.widget.CheckBox
import android.widget.EditText
import android.widget.ImageButton
import android.widget.ImageView
import android.widget.RadioButton
import android.widget.ScrollView
import android.widget.Spinner
import android.widget.ArrayAdapter
import android.widget.TextView
import androidx.appcompat.app.AppCompatActivity
import app.livedock.android.managed.ManagedTransport

class SettingsActivity : AppCompatActivity() {
    companion object {
        const val EXTRA_ALL_IDS = "all_ids"
        const val EXTRA_ALL_NAMES = "all_names"
        const val EXTRA_SELECTED = "selected_ids"
        const val EXTRA_ALLOW_HLS = "allow_hls"
        const val EXTRA_ALLOW_RTSP = "allow_rtsp"
        const val EXTRA_SERVER = "server_name"
        const val EXTRA_CUSTOMIZE_REQUEST = 41
    }

    private lateinit var store: GridPreferenceStore
    private var prefs = GridPreferences()
    private lateinit var selected: MutableList<String>
    private lateinit var allIds: Array<String>
    private lateinit var allNames: Array<String>
    private lateinit var rotationEnabled: CheckBox
    private lateinit var rotationInput: EditText
    private lateinit var performance: Spinner
    private lateinit var kioskPin: KioskPin

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        setContentView(R.layout.activity_settings)
        store = GridPreferenceStore(
            SharedPreferencesGridBackend(getSharedPreferences(GRID_PREFERENCES_NAME, MODE_PRIVATE))
        )
        prefs = store.load()
        kioskPin = KioskPin(this)
        allIds = intent.getStringArrayExtra(EXTRA_ALL_IDS)?.map { it }?.toTypedArray() ?: emptyArray()
        allNames = intent.getStringArrayExtra(EXTRA_ALL_NAMES)?.map { it }?.toTypedArray() ?: emptyArray()
        selected = intent.getStringArrayExtra(EXTRA_SELECTED).orEmpty().toMutableList()
        bind()
    }

    private fun bind() {
        findViewById<ImageButton>(R.id.settings_back).setOnClickListener { finishWithSelection() }
        val tabs = listOf(
            findViewById<Button>(R.id.settings_tab_monitoring) to R.id.settings_scroll_monitoring,
            findViewById<Button>(R.id.settings_tab_dedicated) to R.id.settings_scroll_dedicated,
            findViewById<Button>(R.id.settings_tab_app) to R.id.settings_scroll_app
        )
        for ((button, scrollId) in tabs) {
            button.setOnClickListener { selectTab(tabs, scrollId) }
        }
        selectTab(tabs, R.id.settings_scroll_monitoring)

        findViewById<Button>(R.id.settings_customize).setOnClickListener {
            startActivityForResult(
                Intent(this, CustomizeGridActivity::class.java)
                    .putExtra(CustomizeGridActivity.EXTRA_IDS, allIds)
                    .putExtra(CustomizeGridActivity.EXTRA_NAMES, allNames)
                    .putExtra(CustomizeGridActivity.EXTRA_SELECTED, selected.toTypedArray()),
                EXTRA_CUSTOMIZE_REQUEST
            )
        }

        rotationEnabled = findViewById(R.id.settings_rotation_enabled)
        rotationInput = findViewById(R.id.settings_rotation_input)
        rotationEnabled.isChecked = prefs.rotationSeconds > 0
        rotationInput.setText((prefs.rotationSeconds.takeIf { it > 0 } ?: prefs.rotationValue).toString())
        rotationInput.filters = arrayOf(android.text.InputFilter.LengthFilter(3))
        rotationEnabled.setOnCheckedChangeListener { _, _ -> saveRotation() }
        rotationInput.setOnFocusChangeListener { _, hasFocus -> if (!hasFocus) saveRotation() }
        for ((id, seconds) in listOf(
            R.id.settings_rotation_5 to 5,
            R.id.settings_rotation_15 to 15,
            R.id.settings_rotation_30 to 30,
            R.id.settings_rotation_60 to 60,
            R.id.settings_rotation_120 to 120
        )) {
            findViewById<Button>(id).setOnClickListener {
                rotationEnabled.isChecked = true
                rotationInput.setText(seconds.toString())
                saveRotation()
            }
        }
        updateRotationChips()

        performance = findViewById(R.id.settings_performance)
        performance.adapter = ArrayAdapter.createFromResource(
            this, R.array.grid_performance_profiles, android.R.layout.simple_spinner_item
        ).apply { setDropDownViewResource(android.R.layout.simple_spinner_dropdown_item) }
        performance.setSelection(PERFORMANCE_LIMITS.indexOf(prefs.activeLimit).coerceAtLeast(0))
        performance.onItemSelectedListener = object : android.widget.AdapterView.OnItemSelectedListener {
            override fun onItemSelected(parent: android.widget.AdapterView<*>?, view: View?, position: Int, id: Long) {
                prefs = prefs.copy(activeLimit = PERFORMANCE_LIMITS[position])
                store.save(prefs)
            }
            override fun onNothingSelected(parent: android.widget.AdapterView<*>?) = Unit
        }

        val allowHls = intent.getBooleanExtra(EXTRA_ALLOW_HLS, true)
        val allowRtsp = intent.getBooleanExtra(EXTRA_ALLOW_RTSP, true)
        val hls = findViewById<RadioButton>(R.id.settings_protocol_hls)
        val rtsp = findViewById<RadioButton>(R.id.settings_protocol_rtsp)
        hls.isEnabled = allowHls
        rtsp.isEnabled = allowRtsp
        when (ManagedTransport.load(this)) {
            ManagedTransport.HLS -> hls.isChecked = true
            ManagedTransport.RTSP -> rtsp.isChecked = true
        }
        hls.setOnCheckedChangeListener { _, checked -> if (checked) ManagedTransport.save(this, ManagedTransport.HLS) }
        rtsp.setOnCheckedChangeListener { _, checked -> if (checked) ManagedTransport.save(this, ManagedTransport.RTSP) }
        findViewById<Button>(R.id.settings_protocol_help).setOnClickListener {
            startActivity(Intent(this, ProtocolHelpActivity::class.java))
        }

        val wallmount = prefs.wallmount
        bindCheck(R.id.settings_wallmount_enabled, wallmount.enabled) { prefs = prefs.copy(wallmount = prefs.wallmount.copy(enabled = it)) }
        bindCheck(R.id.settings_wallmount_selection, wallmount.restoreSelection) { prefs = prefs.copy(wallmount = prefs.wallmount.copy(restoreSelection = it)) }
        bindCheck(R.id.settings_wallmount_layout, wallmount.restoreLayout) { prefs = prefs.copy(wallmount = prefs.wallmount.copy(restoreLayout = it)) }
        bindCheck(R.id.settings_wallmount_screen, wallmount.keepScreenOn) { prefs = prefs.copy(wallmount = prefs.wallmount.copy(keepScreenOn = it)) }
        bindCheck(R.id.settings_wallmount_pin_screen, wallmount.pinScreen) { prefs = prefs.copy(wallmount = prefs.wallmount.copy(pinScreen = it)) }
        bindCheck(R.id.settings_wallmount_hide, wallmount.hideControls) { prefs = prefs.copy(wallmount = prefs.wallmount.copy(hideControls = it)) }
        bindCheck(R.id.settings_wallmount_lock, wallmount.blockInteractions) { prefs = prefs.copy(wallmount = prefs.wallmount.copy(blockInteractions = it)) }
        bindCheck(R.id.settings_wallmount_maximize, wallmount.allowMaximize) { prefs = prefs.copy(wallmount = prefs.wallmount.copy(allowMaximize = it)) }
        findViewById<Button>(R.id.settings_wallmount_pin).setOnClickListener { kioskPin.configure() }

        val unlockValues = listOf(0, 30, 60, 300)
        val unlockLabels = listOf(
            R.string.wallmount_unlock_always,
            R.string.wallmount_unlock_30,
            R.string.wallmount_unlock_60,
            R.string.wallmount_unlock_300
        ).map(::getString)
        val unlock = findViewById<Spinner>(R.id.settings_wallmount_unlock)
        unlock.adapter = ArrayAdapter(
            this,
            android.R.layout.simple_spinner_item,
            unlockLabels
        ).apply { setDropDownViewResource(android.R.layout.simple_spinner_dropdown_item) }
        unlock.setSelection(unlockValues.indexOf(wallmount.unlockSeconds).coerceAtLeast(0))
        unlock.onItemSelectedListener = object : android.widget.AdapterView.OnItemSelectedListener {
            override fun onItemSelected(parent: android.widget.AdapterView<*>?, view: View?, position: Int, id: Long) {
                prefs = prefs.copy(wallmount = prefs.wallmount.copy(unlockSeconds = unlockValues[position]))
                store.save(prefs)
            }
            override fun onNothingSelected(parent: android.widget.AdapterView<*>?) = Unit
        }

        val packageInfo = packageManager.getPackageInfo(packageName, 0)
        val versionName = packageInfo.versionName.orEmpty()
        val versionCode = packageInfo.longVersionCode
        val server = intent.getStringExtra(EXTRA_SERVER).orEmpty().ifBlank { "não conectado" }
        findViewById<TextView>(R.id.settings_version).text =
            getString(R.string.settings_version_label, versionName)
        findViewById<TextView>(R.id.settings_technical).text =
            getString(R.string.settings_technical_details, packageName, versionName, versionCode, server)
        bindAppRow(
            R.id.settings_updates, R.drawable.ic_update,
            R.string.update_menu, R.string.settings_updates_subtitle
        ) { startActivity(Intent(this, UpdateActivity::class.java)) }
        bindAppRow(
            R.id.settings_help, R.drawable.ic_help,
            R.string.protocol_help_toggle, R.string.settings_help_subtitle
        ) { startActivity(Intent(this, HelpActivity::class.java)) }
        bindAppRow(
            R.id.settings_about, R.drawable.ic_info,
            R.string.about_title, R.string.settings_about_subtitle
        ) { startActivity(Intent(this, AboutActivity::class.java)) }

        val technical = findViewById<TextView>(R.id.settings_technical)
        val technicalChevron = findViewById<ImageView>(R.id.settings_technical_chevron)
        findViewById<View>(R.id.settings_technical_toggle).setOnClickListener {
            val show = technical.visibility != View.VISIBLE
            technical.visibility = if (show) View.VISIBLE else View.GONE
            technicalChevron.animate().rotation(if (show) 180f else 0f).setDuration(160).start()
        }
    }

    override fun onResume() {
        super.onResume()
        updatePinningStatus()
    }

    private fun updatePinningStatus() {
        val state = getSystemService(ActivityManager::class.java)?.lockTaskModeState
        val text = when (state) {
            ActivityManager.LOCK_TASK_MODE_PINNED -> R.string.kiosk_pinning_active
            ActivityManager.LOCK_TASK_MODE_LOCKED -> R.string.kiosk_pinning_locked
            else -> R.string.kiosk_pinning_inactive
        }
        findViewById<TextView>(R.id.settings_pinning_status).setText(text)
    }

    private fun selectTab(tabs: List<Pair<Button, Int>>, scrollId: Int) {
        for ((button, otherScroll) in tabs) {
            val selected = otherScroll == scrollId
            findViewById<ScrollView>(otherScroll).visibility =
                if (selected) View.VISIBLE else View.GONE
            button.isSelected = selected
            button.setBackgroundResource(
                if (selected) R.drawable.bg_settings_tab_selected else R.drawable.bg_settings_tab
            )
            button.setTextColor(getColor(if (selected) R.color.hp_accent else R.color.hp_muted))
        }
    }

    private fun bindAppRow(rootId: Int, icon: Int, title: Int, subtitle: Int, action: () -> Unit) {
        findViewById<View>(rootId).setOnClickListener { action() }
        findViewById<View>(rootId).findViewById<ImageView>(R.id.settings_row_icon).setImageResource(icon)
        findViewById<View>(rootId).findViewById<TextView>(R.id.settings_row_title).setText(title)
        findViewById<View>(rootId).findViewById<TextView>(R.id.settings_row_subtitle).setText(subtitle)
    }

    private fun updateRotationChips() {
        val current = rotationInput.text.toString().toIntOrNull()
        for ((id, seconds) in listOf(
            R.id.settings_rotation_5 to 5,
            R.id.settings_rotation_15 to 15,
            R.id.settings_rotation_30 to 30,
            R.id.settings_rotation_60 to 60,
            R.id.settings_rotation_120 to 120
        )) {
            val selected = current == seconds
            findViewById<Button>(id).apply {
                isSelected = selected
                setBackgroundResource(
                    if (selected) R.drawable.bg_settings_chip_selected else R.drawable.bg_settings_chip
                )
                setTextColor(getColor(if (selected) R.color.hp_accent_ink else R.color.hp_muted))
            }
        }
    }

    private fun bindCheck(id: Int, checked: Boolean, update: (Boolean) -> Unit) {
        findViewById<CheckBox>(id).apply {
            isChecked = checked
            setOnCheckedChangeListener { _, value ->
                update(value)
                store.save(prefs)
            }
        }
    }

    private fun saveRotation() {
        val value = rotationInput.text.toString().toIntOrNull()
            ?.coerceIn(MIN_ROTATION_SECONDS, MAX_ROTATION_SECONDS)
            ?: DEFAULT_ROTATION_SECONDS
        rotationInput.setText(value.toString())
        prefs = prefs.copy(
            rotationSeconds = if (rotationEnabled.isChecked) value else 0,
            rotationValue = value
        )
        store.save(prefs)
        updateRotationChips()
    }

    @Deprecated("Compatibilidade com Android 12")
    override fun onBackPressed() = finishWithSelection()

    @Deprecated("Compatibilidade com Android 12")
    override fun onActivityResult(requestCode: Int, resultCode: Int, data: Intent?) {
        super.onActivityResult(requestCode, resultCode, data)
        if (requestCode == EXTRA_CUSTOMIZE_REQUEST && resultCode == RESULT_OK) {
            selected = data?.getStringArrayExtra(CustomizeGridActivity.EXTRA_SELECTED)
                ?.toMutableList() ?: selected
        }
    }

    private fun finishWithSelection() {
        setResult(RESULT_OK, Intent().putExtra(EXTRA_SELECTED, selected.toTypedArray()))
        finish()
    }
}
