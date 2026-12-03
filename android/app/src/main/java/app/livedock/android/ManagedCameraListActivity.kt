package app.livedock.android

import android.content.Intent
import android.net.ConnectivityManager
import android.net.Network
import android.net.NetworkCapabilities
import android.os.Bundle
import android.os.Handler
import android.os.Looper
import android.text.InputType
import android.view.LayoutInflater
import android.view.View
import android.view.ViewGroup
import android.view.WindowManager
import android.widget.BaseAdapter
import android.widget.Button
import android.widget.CheckBox
import android.widget.EditText
import android.widget.ImageButton
import android.widget.ListView
import android.widget.PopupMenu
import android.widget.ProgressBar
import android.widget.TextView
import android.widget.Toast
import androidx.appcompat.app.AlertDialog
import androidx.appcompat.app.AppCompatActivity
import androidx.media3.common.util.UnstableApi
import app.livedock.android.managed.ManagedAuthException
import app.livedock.android.managed.ManagedAuthPolicy
import app.livedock.android.managed.ManagedCamera
import app.livedock.android.managed.ManagedCatalog
import app.livedock.android.managed.ManagedException
import app.livedock.android.managed.ManagedInputException
import app.livedock.android.managed.ManagedOfflineException
import app.livedock.android.managed.ManagedRepository
import app.livedock.android.managed.ManagedTransport
import app.livedock.android.managed.ManagedProtocols
import app.livedock.android.managed.ManagedServer
import app.livedock.android.managed.ManagedSession
import app.livedock.android.updates.UPDATE_CHECK_INTERVAL_MS
import app.livedock.android.updates.UpdateAvailability
import java.util.concurrent.Executors

@UnstableApi
class ManagedCameraListActivity : AppCompatActivity() {

    companion object {
        const val EXTRA_AUTO_OPEN = "auto_open_grid"
        private const val MENU_DISCONNECT = 1
        private const val MENU_STANDALONE = 2
        private const val MENU_ABOUT = 3
        private const val MENU_UPDATES = 4
        private const val MENU_TRANSPORT = 5
        private const val MENU_SETTINGS = 6
        private const val REQUEST_SETTINGS = 31
        private const val SYNC_INTERVAL_MS = 60_000L
    }

    private lateinit var connectScroll: View
    private lateinit var loginContainer: View
    private lateinit var loginCard: View
    private var loginBasePadding = 0
    private lateinit var connectedPanel: View
    private lateinit var serverInput: EditText
    private lateinit var userInput: EditText
    private lateinit var passwordInput: EditText
    private lateinit var showPassword: CheckBox
    private lateinit var nameInput: EditText
    private lateinit var connectButton: Button
    private lateinit var updateButton: ImageButton
    private lateinit var gridButton: Button
    private lateinit var serverTitle: TextView
    private lateinit var serverDetails: TextView
    private lateinit var connectionState: TextView
    private lateinit var statusText: TextView
    private lateinit var progress: ProgressBar
    private lateinit var listView: ListView
    private lateinit var emptyState: View

    private val handler = Handler(Looper.getMainLooper())
    private val executor = Executors.newSingleThreadExecutor()
    private val repository by lazy { ManagedRepository(this) }
    private val gridPreferences by lazy {
        GridPreferenceStore(
            SharedPreferencesGridBackend(getSharedPreferences(GRID_PREFERENCES_NAME, MODE_PRIVATE))
        )
    }
    private lateinit var kioskPin: KioskPin
    private val adapter = ManagedAdapter()

    private var session: ManagedSession? = null
    private var catalog: ManagedCatalog? = null
    private var selectedIds = linkedSetOf<String>()
    private var syncing = false
    private var connecting = false
    private var resumed = false
    private var loadGeneration = 0
    private var autoOpenPending = false
    private var networkCallbackRegistered = false
    private var updateAvailable = false
    private val connectivity by lazy { getSystemService(ConnectivityManager::class.java) }
    private val autoSyncRunnable = Runnable {
        if (autoOpenPending && session != null && !syncing) sync(showCached = true)
    }
    private val networkCallback = object : ConnectivityManager.NetworkCallback() {
        override fun onAvailable(network: Network) {
            scheduleAutoSync()
        }

        override fun onCapabilitiesChanged(
            network: Network,
            networkCapabilities: NetworkCapabilities
        ) {
            scheduleAutoSync()
        }
    }

    private val syncRunnable = object : Runnable {
        override fun run() {
            if (!resumed || session == null) return
            sync(showCached = true)
            handler.postDelayed(this, SYNC_INTERVAL_MS)
        }
    }

    private val updateCheckRunnable = object : Runnable {
        override fun run() {
            refreshUpdateIndicator()
            handler.postDelayed(this, UPDATE_CHECK_INTERVAL_MS)
        }
    }

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        kioskPin = KioskPin(this)
        window.addFlags(WindowManager.LayoutParams.FLAG_SECURE)
        setContentView(R.layout.activity_managed_cameras)

        connectScroll = findViewById(R.id.managed_connect_scroll)
        loginContainer = findViewById(R.id.managed_login_container)
        loginCard = findViewById(R.id.managed_login_card)
        loginBasePadding = (20 * resources.displayMetrics.density).toInt()
        connectedPanel = findViewById(R.id.managed_connected_panel)
        serverInput = findViewById(R.id.managed_server_input)
        userInput = findViewById(R.id.managed_user_input)
        passwordInput = findViewById(R.id.managed_password_input)
        showPassword = findViewById(R.id.managed_show_password)
        nameInput = findViewById(R.id.managed_name_input)
        connectButton = findViewById(R.id.managed_connect_button)
        updateButton = findViewById(R.id.managed_update_button)
        gridButton = findViewById(R.id.managed_grid_button)
        serverTitle = findViewById(R.id.managed_server_title)
        serverDetails = findViewById(R.id.managed_server_details)
        connectionState = findViewById(R.id.managed_connection_state)
        statusText = findViewById(R.id.managed_status)
        progress = findViewById(R.id.managed_progress)
        listView = findViewById(R.id.managed_camera_list)
        emptyState = findViewById(R.id.managed_empty_state)

        val loginLayoutListener = View.OnLayoutChangeListener { _, _, _, _, _, _, _, _, _ ->
            centerLoginCard()
        }
        connectScroll.addOnLayoutChangeListener(loginLayoutListener)
        loginCard.addOnLayoutChangeListener(loginLayoutListener)
        loginCard.post {
            val max = (420 * resources.displayMetrics.density).toInt()
            if (loginCard.width > max) {
                loginCard.layoutParams = loginCard.layoutParams.apply { width = max }
                loginCard.requestLayout()
            }
            centerLoginCard()
        }

        listView.adapter = adapter
        listView.emptyView = emptyState

        findViewById<Button>(R.id.managed_standalone_link).setOnClickListener { openStandalone() }
        findViewById<ImageButton>(R.id.managed_standalone_button).setOnClickListener {
            openStandalone()
        }
        findViewById<ImageButton>(R.id.managed_menu_button).setOnClickListener {
            showServerMenu()
        }
        findViewById<View>(R.id.managed_about_link).setOnClickListener {
            startActivity(android.content.Intent(this, AboutActivity::class.java))
        }
        connectButton.setOnClickListener { connect() }
        updateButton.setOnClickListener { sync(showCached = true) }
        gridButton.setOnClickListener { openGrid() }

        showPassword.setOnCheckedChangeListener { _, checked ->
            val selection = passwordInput.selectionEnd
            passwordInput.inputType = if (checked) {
                InputType.TYPE_CLASS_TEXT or InputType.TYPE_TEXT_VARIATION_VISIBLE_PASSWORD
            } else {
                InputType.TYPE_CLASS_TEXT or InputType.TYPE_TEXT_VARIATION_PASSWORD
            }
            passwordInput.setSelection(selection.coerceIn(0, passwordInput.text.length))
        }

        autoOpenPending = savedInstanceState == null &&
            intent.getBooleanExtra(EXTRA_AUTO_OPEN, false) &&
            AppLaunchState.canAttempt(taskId)
        val stored = runCatching { repository.loadSession() }.getOrNull()
        if (stored == null) {
            showConnect()
            return
        }
        session = stored
        selectedIds = linkedSetOf<String>().apply {
            addAll(repository.loadSelection().take(MAX_SELECTED_CAMERAS))
        }
        showConnected()
        runCatching { repository.cachedSnapshot() }.getOrNull()?.let { snapshot ->
            session = snapshot.session
            applyCatalog(snapshot.catalog, fromCache = true)
        }
        sync(showCached = true)
    }

    override fun onResume() {
        super.onResume()
        resumed = true
        registerConnectivityCallback()
        val stored = runCatching { repository.loadSession() }.getOrNull()
        if (stored == null) {
            if (session != null) {
                session = null
                catalog = null
                selectedIds.clear()
                showConnect(getString(R.string.managed_session_expired), error = true)
            }
            return
        }
        session = stored
        if (connectedPanel.visibility != View.VISIBLE) showConnected()
        sync(showCached = true)
        handler.removeCallbacks(syncRunnable)
        handler.postDelayed(syncRunnable, SYNC_INTERVAL_MS)
        refreshUpdateIndicator()
        handler.removeCallbacks(updateCheckRunnable)
        handler.postDelayed(updateCheckRunnable, UPDATE_CHECK_INTERVAL_MS)
    }

    override fun onPause() {
        // Returning from the background must keep the current navigation; an
        // auto-open intent that has not fired yet is only valid while this
        // launch screen is in the foreground.
        cancelAutoOpen()
        resumed = false
        handler.removeCallbacks(syncRunnable)
        handler.removeCallbacks(updateCheckRunnable)
        unregisterConnectivityCallback()
        super.onPause()
    }

    private fun refreshUpdateIndicator() {
        if (session == null) {
            updateAvailable = false
            return
        }
        UpdateAvailability.refresh(this) { available ->
            if (isFinishing || isDestroyed) return@refresh
            updateAvailable = available
        }
    }

    override fun onDestroy() {
        loadGeneration += 1
        handler.removeCallbacksAndMessages(null)
        executor.shutdownNow()
        super.onDestroy()
    }

    private fun connect() {
        if (connecting) return
        cancelAutoOpen()
        val serverText = serverInput.text.toString().trim()
        val username = userInput.text.toString().trim()
        val password = passwordInput.text.toString()
        val deviceName = nameInput.text.toString().trim()
        passwordInput.text.clear()
        if (serverText.isEmpty() || username.isEmpty() || password.isEmpty()) {
            setStatus(getString(R.string.managed_invalid_credentials), error = true)
            return
        }
        connecting = true
        connectButton.isEnabled = false
        setBusy(true)
        setStatus(getString(R.string.managed_connecting), error = false)
        val generation = ++loadGeneration
        executor.execute {
            val result = runCatching { repository.connect(serverText, username, password, deviceName) }
            handler.post {
                if (generation != loadGeneration || isFinishing || isDestroyed) return@post
                connecting = false
                connectButton.isEnabled = true
                setBusy(false)
                result.onSuccess { created ->
                    session = created
                    catalog = null
                    selectedIds.clear()
                    showConnected()
                    setStatus(getString(R.string.managed_connected), error = false)
                    sync(showCached = true)
                    handler.removeCallbacks(syncRunnable)
                    handler.postDelayed(syncRunnable, SYNC_INTERVAL_MS)
                }.onFailure { error ->
                    setStatus(messageFor(error), error = true)
                    setConnectionState(
                        getString(R.string.managed_state_attention),
                        R.color.hp_error
                    )
                }
            }
        }
    }

    private fun sync(showCached: Boolean) {
        if (syncing || session == null) return
        syncing = true
        updateButton.isEnabled = false
        setBusy(true)
        setConnectionState(getString(R.string.managed_state_syncing), R.color.hp_warn)
        setStatus(getString(R.string.managed_syncing), error = false)
        val generation = ++loadGeneration
        executor.execute {
            val result = runCatching { repository.sync() }
            handler.post {
                if (generation != loadGeneration || isFinishing || isDestroyed) return@post
                syncing = false
                updateButton.isEnabled = true
                setBusy(false)
                result.onSuccess { snapshot ->
                    session = snapshot.session
                    setConnectionState(getString(R.string.managed_state_connected), R.color.hp_accent)
                    applyCatalog(snapshot.catalog, fromCache = false)
                    maybeAutoOpenGrid()
                }.onFailure { error ->
                    val lost = error is ManagedAuthException &&
                        ManagedAuthPolicy.sessionLost(error.code)
                    if (lost) cancelAutoOpen()
                    if (lost) {
                        val lost = session
                        session = null
                        catalog = null
                        selectedIds.clear()
                        repository.clearLocal()
                        showConnect(messageFor(error), error = true)
                        lost?.let {
                            serverInput.setText(it.serverBase)
                            userInput.setText(it.username)
                            nameInput.setText(it.deviceName)
                        }
                    } else if (error is ManagedOfflineException) {
                        setConnectionState(getString(R.string.managed_state_offline), R.color.hp_warn)
                        if (showCached && catalog != null) {
                            setStatus(getString(R.string.managed_offline_cached), error = false)
                            updateSelectionUi()
                        } else {
                            setStatus(getString(R.string.managed_sync_failed), error = true)
                        }
                    } else {
                        setConnectionState(getString(R.string.managed_state_attention), R.color.hp_error)
                        setStatus(messageFor(error), error = true)
                    }
                }
            }
        }
    }

    private fun maybeAutoOpenGrid() {
        if (!autoOpenPending) return
        val active = catalog?.activeById()?.keys.orEmpty()
        val resolved = AppLaunchPolicy.resolveSelection(selectedIds.toList(), active)
        if (resolved != selectedIds.toList()) {
            selectedIds = linkedSetOf<String>().apply { addAll(resolved) }
            repository.saveSelection(resolved)
            adapter.notifyDataSetChanged()
            updateSelectionUi()
        }
        if (!gridPreferences.load().autoOpenAuthorizedSelection || resolved.isEmpty()) {
            cancelAutoOpen()
            return
        }
        if (AppLaunchPolicy.shouldOpenGrid(
                attemptPending = autoOpenPending,
                liveCatalogLoaded = true,
                resolvedSelection = resolved
            )
        ) {
            autoOpenPending = false
            AppLaunchState.consume(taskId)
            openGrid()
        }
    }

    private fun cancelAutoOpen() {
        if (!autoOpenPending) return
        autoOpenPending = false
        AppLaunchState.consume(taskId)
    }

    private fun registerConnectivityCallback() {
        if (networkCallbackRegistered) return
        runCatching {
            connectivity.registerDefaultNetworkCallback(networkCallback)
            networkCallbackRegistered = true
        }
    }

    private fun unregisterConnectivityCallback() {
        if (!networkCallbackRegistered) return
        runCatching { connectivity.unregisterNetworkCallback(networkCallback) }
        networkCallbackRegistered = false
        handler.removeCallbacks(autoSyncRunnable)
    }

    private fun scheduleAutoSync() {
        if (!autoOpenPending || session == null) return
        handler.removeCallbacks(autoSyncRunnable)
        // Debounce bursts of capability callbacks without polling the network.
        handler.postDelayed(autoSyncRunnable, 1200L)
    }

    private fun applyCatalog(catalog: ManagedCatalog, fromCache: Boolean) {
        val previous = selectedIds.size
        this.catalog = catalog
        if (!fromCache) {
            val active = catalog.activeById().keys
            selectedIds.retainAll(active)
            repository.saveSelection(selectedIds.toList())
        }
        adapter.notifyDataSetChanged()
        listView.invalidate()
        updateSelectionUi()
        val removed = previous - selectedIds.size
        when {
            fromCache -> setStatus(getString(R.string.managed_offline_cached), error = false)
            removed > 0 -> setStatus(getString(R.string.managed_selection_removed, removed), error = false)
            else -> setStatus(getString(R.string.managed_synced, catalog.cameras.size), error = false)
        }
    }

    private fun updateSelectionUi() {
        val current = session ?: return
        val server = runCatching { ManagedServer.parse(current.serverBase).displayHost }
            .getOrDefault(current.serverBase)
        val total = catalog?.cameras?.size ?: 0
        serverTitle.text = getString(R.string.managed_title)
        serverDetails.text = getString(
            R.string.managed_details_with_host,
            server,
            current.deviceName,
            current.username,
            selectedIds.size,
            total
        )
        gridButton.isEnabled = selectedIds.isNotEmpty() && !syncing
        gridButton.text = if (selectedIds.isEmpty()) {
            getString(R.string.managed_open_grid)
        } else {
            getString(R.string.managed_open_grid_count, selectedIds.size)
        }
    }

    private fun centerLoginCard() {
        if (!::loginContainer.isInitialized || !::connectScroll.isInitialized ||
            !::loginCard.isInitialized
        ) {
            return
        }
        val viewport = connectScroll.height
        val cardHeight = loginCard.height
        if (viewport <= 0 || cardHeight <= 0) return
        val vertical = ((viewport - cardHeight) / 2).coerceAtLeast(loginBasePadding)
        if (loginContainer.paddingTop != vertical ||
            loginContainer.paddingBottom != vertical
        ) {
            loginContainer.setPadding(loginBasePadding, vertical, loginBasePadding, vertical)
        }
    }

    private fun showConnect(message: String? = null, error: Boolean = true) {
        handler.removeCallbacks(syncRunnable)
        connectedPanel.visibility = View.GONE
        connectScroll.visibility = View.VISIBLE
        updateButton.isEnabled = true
        gridButton.isEnabled = false
        val current = session
        if (current != null) {
            serverInput.setText(current.serverBase)
            userInput.setText(current.username)
            nameInput.setText(current.deviceName)
        }
        setBusy(false)
        setStatus(message ?: getString(R.string.managed_status_idle), error = !message.isNullOrEmpty() && error)
        connectScroll.post { centerLoginCard() }
    }

    private fun showConnected() {
        connectScroll.visibility = View.GONE
        connectedPanel.visibility = View.VISIBLE
        setConnectionState(getString(R.string.managed_state_connected), R.color.hp_accent)
        updateSelectionUi()
    }

    private fun showServerMenu() {
        val popup = PopupMenu(this, findViewById(R.id.managed_menu_button))
        popup.menu.add(0, MENU_UPDATES, 0, if (updateAvailable) R.string.update_menu_available else R.string.update_menu)
        popup.menu.add(0, MENU_DISCONNECT, 1, R.string.managed_disconnect)
        popup.menu.add(0, MENU_STANDALONE, 2, R.string.managed_back_standalone)
        popup.menu.add(0, MENU_ABOUT, 3, R.string.about_title)
        popup.menu.add(0, MENU_SETTINGS, 4, R.string.settings_title)
        popup.setOnMenuItemClickListener { item ->
            when (item.itemId) {
                MENU_UPDATES -> startActivity(Intent(this, UpdateActivity::class.java))
                MENU_DISCONNECT -> {
                    if (gridPreferences.load().wallmount.enabled) kioskPin.authorize(::confirmDisconnect, unlockWindowSeconds = gridPreferences.load().wallmount.unlockSeconds)
                    else confirmDisconnect()
                }
                MENU_STANDALONE -> openStandalone()
                MENU_ABOUT -> startActivity(android.content.Intent(this, AboutActivity::class.java))
                MENU_SETTINGS -> openSettings()
            }
            true
        }
        popup.show()
    }

    private fun openSettings() {
        val active = catalog?.activeById().orEmpty()
        val ids = selectedIds.filter { active.containsKey(it) }
        val cameras = catalog?.cameras.orEmpty()
        startActivityForResult(
            Intent(this, SettingsActivity::class.java)
                .putExtra(SettingsActivity.EXTRA_ALL_IDS, cameras.map { it.id }.toTypedArray())
                .putExtra(SettingsActivity.EXTRA_ALL_NAMES, cameras.map { it.name }.toTypedArray())
                .putExtra(SettingsActivity.EXTRA_SELECTED, ids.toTypedArray())
                .putExtra(SettingsActivity.EXTRA_ALLOW_HLS, catalog?.protocols?.hls ?: true)
                .putExtra(SettingsActivity.EXTRA_ALLOW_RTSP, catalog?.protocols?.rtsp ?: true)
                .putExtra(SettingsActivity.EXTRA_SERVER, session?.serverBase.orEmpty()),
            REQUEST_SETTINGS
        )
    }

    @Deprecated("Compatibilidade com Android 12")
    override fun onActivityResult(requestCode: Int, resultCode: Int, data: Intent?) {
        super.onActivityResult(requestCode, resultCode, data)
        if (requestCode == REQUEST_SETTINGS && resultCode == RESULT_OK) {
            selectedIds = linkedSetOf<String>().apply {
                addAll(data?.getStringArrayExtra(SettingsActivity.EXTRA_SELECTED).orEmpty())
            }
            repository.saveSelection(selectedIds.toList())
            updateSelectionUi()
            adapter.notifyDataSetChanged()
        }
    }

    private fun showTransportSettings() {
        val options = ManagedTransport.entries
        val protocols = catalog?.protocols ?: ManagedProtocols()
        val labels = options.map { transport ->
            val label = getString(when (transport) {
                ManagedTransport.HLS -> R.string.managed_transport_hls
                ManagedTransport.RTSP -> R.string.managed_transport_rtsp
            })
            if (protocols.allows(transport)) label else getString(R.string.managed_transport_disabled, label)
        }.toTypedArray()
        var selection = options.indexOf(ManagedTransport.load(this))
        AlertDialog.Builder(this)
            .setTitle(R.string.managed_transport_title)
            .setSingleChoiceItems(labels, selection) { _, which -> selection = which }
            .setNegativeButton(R.string.camera_form_cancel, null)
            .setNeutralButton(R.string.managed_transport_info) { _, _ ->
                startActivity(android.content.Intent(this, ProtocolHelpActivity::class.java))
            }
            .setPositiveButton(R.string.grid_settings_apply) { _, _ ->
                val selected = options[selection]
                if (protocols.allows(selected)) ManagedTransport.save(this, selected)
                else Toast.makeText(this, R.string.managed_protocol_unavailable, Toast.LENGTH_LONG).show()
            }
            .show()
    }

    private fun confirmDisconnect() {
        AlertDialog.Builder(this)
            .setTitle(R.string.managed_disconnect)
            .setMessage(R.string.managed_disconnect_message)
            .setNegativeButton(R.string.camera_form_cancel, null)
            .setPositiveButton(R.string.managed_disconnect) { _, _ -> disconnect() }
            .show()
    }

    private fun disconnect() {
        cancelAutoOpen()
        loadGeneration += 1
        syncing = false
        connecting = false
        handler.removeCallbacks(syncRunnable)
        session = null
        catalog = null
        selectedIds.clear()
        passwordInput.text.clear()
        executor.execute {
            repository.disconnect()
        }
        showConnect()
        setStatus(getString(R.string.managed_disconnected_local), error = false)
    }

    private fun openStandalone() {
        cancelAutoOpen()
        if (isTaskRoot) {
            startActivity(
                Intent(this, CameraListActivity::class.java)
                    .putExtra(CameraListActivity.EXTRA_STANDALONE, true)
            )
        }
        finish()
    }

    private fun openSingle(camera: ManagedCamera) {
        cancelAutoOpen()
        if (!camera.enabled) {
            Toast.makeText(this, R.string.managed_camera_disabled, Toast.LENGTH_SHORT).show()
            return
        }
        startActivity(Intent(this, MainActivity::class.java).apply {
            putExtra(MainActivity.EXTRA_MANAGED_CAMERA_ID, camera.id)
        })
    }

    private fun openGrid() {
        val active = catalog?.activeById().orEmpty()
        val ids = selectedIds.filter { active.containsKey(it) }
        if (ids.isEmpty()) {
            Toast.makeText(this, R.string.managed_selection_hint, Toast.LENGTH_SHORT).show()
            return
        }
        repository.saveSelection(ids)
        startActivity(Intent(this, MultiActivity::class.java).apply {
            putExtra(MultiActivity.EXTRA_MANAGED_CAMERA_IDS, ids.toTypedArray())
        })
    }

    private fun toggleSelection(cameraId: String, enabled: Boolean) {
        if (!enabled) return
        cancelAutoOpen()
        if (cameraId in selectedIds) {
            selectedIds.remove(cameraId)
        } else {
            if (selectedIds.size >= MAX_SELECTED_CAMERAS) {
                Toast.makeText(this, R.string.camera_selection_limit, Toast.LENGTH_SHORT).show()
                adapter.notifyDataSetChanged()
                return
            }
            selectedIds.add(cameraId)
        }
        repository.saveSelection(selectedIds.toList())
        updateSelectionUi()
        adapter.notifyDataSetChanged()
    }

    private fun setBusy(busy: Boolean) {
        progress.visibility = if (busy) View.VISIBLE else View.GONE
    }

    private fun setConnectionState(label: String, colorRes: Int) {
        connectionState.text = label
        connectionState.backgroundTintList = getColorStateList(colorRes)
        connectionState.setTextColor(getColor(R.color.hp_accent_ink))
    }

    private fun setStatus(message: String, error: Boolean) {
        statusText.text = message
        statusText.setTextColor(getColor(if (error) R.color.hp_error else R.color.hp_muted))
    }

    private fun messageFor(error: Throwable): String = when (error) {
        is ManagedInputException -> error.message ?: getString(R.string.managed_connect_failed)
        is ManagedOfflineException -> getString(R.string.managed_offline_cached)
        is ManagedAuthException -> when (error.code) {
            "device_revoked" -> getString(R.string.managed_revoked)
            "refresh_expired", "invalid_refresh", "invalid_token", "unauthorized" ->
                getString(R.string.managed_session_expired)
            "invalid_credentials" -> getString(R.string.managed_invalid_credentials)
            "https_required" -> getString(R.string.managed_https_required)
            else -> error.message ?: getString(R.string.managed_connect_failed)
        }
        is ManagedException -> error.message ?: getString(R.string.managed_connect_failed)
        else -> getString(R.string.managed_connect_failed)
    }

    @Deprecated("Compatibilidade com Android 12")
    override fun onBackPressed() {
        openStandalone()
    }

    private inner class ManagedAdapter : BaseAdapter() {
        override fun getCount(): Int = catalog?.cameras?.size ?: 0
        override fun getItem(position: Int): ManagedCamera = catalog!!.cameras[position]
        override fun getItemId(position: Int): Long =
            catalog?.cameras?.getOrNull(position)?.id?.hashCode()?.toLong() ?: 0L

        override fun getView(position: Int, convertView: View?, parent: ViewGroup?): View {
            val view = convertView
                ?: LayoutInflater.from(parent?.context).inflate(R.layout.item_camera, parent, false)
            val camera = getItem(position)
            val name = view.findViewById<TextView>(R.id.camera_name)
            val details = view.findViewById<TextView>(R.id.camera_details)
            val check = view.findViewById<CheckBox>(R.id.camera_selected)
            val open = view.findViewById<Button>(R.id.open_camera_button)
            val more = view.findViewById<ImageButton>(R.id.more_camera_button)
            more.visibility = View.GONE

            name.text = camera.name
            val state = getString(
                if (camera.enabled) R.string.managed_camera_active else R.string.managed_camera_disabled
            )
            details.text = getString(R.string.managed_camera_profiles, state, profileLabel(camera))
            details.setTextColor(getColor(if (camera.enabled) R.color.hp_muted else R.color.hp_error))
            check.contentDescription = getString(R.string.select_camera_for_grid_named, camera.name)
            val selected = camera.id in selectedIds
            view.setBackgroundResource(
                if (selected) R.drawable.bg_camera_row_selected else R.drawable.bg_camera_row
            )
            view.isEnabled = camera.enabled
            view.alpha = if (camera.enabled) 1f else 0.55f
            view.setOnClickListener { toggleSelection(camera.id, camera.enabled) }
            check.setOnCheckedChangeListener(null)
            check.isChecked = selected
            check.isEnabled = camera.enabled &&
                (selected || selectedIds.size < MAX_SELECTED_CAMERAS)
            check.setOnCheckedChangeListener { _, isChecked ->
                if (isChecked != (camera.id in selectedIds)) {
                    toggleSelection(camera.id, camera.enabled)
                }
            }
            open.isEnabled = camera.enabled
            open.contentDescription = getString(R.string.open_camera_named, camera.name)
            open.setOnClickListener { openSingle(camera) }
            return view
        }

        private fun profileLabel(camera: ManagedCamera): String = when {
            camera.main != null && camera.sub != null -> getString(R.string.managed_profile_both)
            camera.main != null -> getString(R.string.managed_profile_main)
            camera.sub != null -> getString(R.string.managed_profile_sub)
            else -> getString(R.string.managed_profile_main)
        }
    }

}
