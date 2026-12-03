package app.livedock.android

import android.content.Intent
import android.os.Bundle
import android.os.Handler
import android.os.Looper
import android.view.LayoutInflater
import android.view.View
import android.view.ViewGroup
import android.widget.BaseAdapter
import android.widget.Button
import android.widget.CheckBox
import android.widget.ImageButton
import android.widget.ListView
import android.widget.PopupMenu
import android.widget.TextView
import android.widget.Toast
import androidx.appcompat.app.AlertDialog
import androidx.appcompat.app.AppCompatActivity
import androidx.media3.common.util.UnstableApi
import app.livedock.android.managed.ManagedRepository
import app.livedock.android.standalone.Camera
import app.livedock.android.standalone.StandaloneRepository
import app.livedock.android.standalone.VideoSource
import app.livedock.android.updates.UPDATE_CHECK_INTERVAL_MS
import app.livedock.android.updates.UpdateAvailability
import java.util.UUID
import java.util.concurrent.Executors

@UnstableApi
class CameraListActivity : AppCompatActivity() {

    companion object {
        const val EXTRA_STANDALONE = "open_standalone"
        private const val MENU_EDIT = 1
        private const val MENU_DELETE = 2
    }

    private data class CameraRow(val camera: Camera, val main: VideoSource?, val sub: VideoSource?) {
        val preferred: VideoSource?
            get() = main?.takeIf { it.enabled } ?: sub?.takeIf { it.enabled } ?: main ?: sub
    }

    private lateinit var listView: ListView
    private lateinit var emptyState: View
    private lateinit var statusText: TextView
    private lateinit var addButton: ImageButton
    private lateinit var gridButton: Button
    private lateinit var updatesButton: ImageButton
    private lateinit var updatesIndicator: View

    private val handler = Handler(Looper.getMainLooper())
    private val updateCheckRunnable = object : Runnable {
        override fun run() {
            refreshUpdateIndicator()
            handler.postDelayed(this, UPDATE_CHECK_INTERVAL_MS)
        }
    }
    private val executor = Executors.newSingleThreadExecutor()
    private val adapter = CameraAdapter()
    private val selectedIds = linkedSetOf<UUID>()
    private var rows: List<CameraRow> = emptyList()
    private var loadGeneration = 0
    private var gridOpening = false
    private val gridPreferences by lazy {
        GridPreferenceStore(SharedPreferencesGridBackend(getSharedPreferences(GRID_PREFERENCES_NAME, MODE_PRIVATE)))
    }

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        if (savedInstanceState == null && !intent.getBooleanExtra(EXTRA_STANDALONE, false)) {
            val managed = runCatching { ManagedRepository(this).loadSession() }.getOrNull()
            if (managed != null) {
                // A new CameraListActivity on top of a live task is a launcher
                // resume, not a new utilization session. Finish it so the
                // existing screen stays in place and no duplicate is created.
                if (!isTaskRoot) {
                    finish()
                    return
                }
                startActivity(
                    Intent(this, ManagedCameraListActivity::class.java).putExtra(
                        ManagedCameraListActivity.EXTRA_AUTO_OPEN,
                        AppLaunchState.canAttempt(taskId)
                    )
                )
                finish()
                return
            }
        }
        setContentView(R.layout.activity_camera_list)

        listView = findViewById(R.id.camera_list)
        emptyState = findViewById(R.id.empty_state)
        statusText = findViewById(R.id.camera_list_status)
        addButton = findViewById(R.id.add_camera_button)
        gridButton = findViewById(R.id.open_grid_button)
        updatesButton = findViewById(R.id.updates_button)
        updatesIndicator = findViewById(R.id.updates_indicator)

        listView.adapter = adapter
        listView.emptyView = emptyState

        val add = View.OnClickListener {
            startActivity(Intent(this, CameraEditActivity::class.java))
        }
        addButton.setOnClickListener(add)
        findViewById<ImageButton>(R.id.open_managed_button).setOnClickListener { openManaged() }
        findViewById<Button>(R.id.empty_add_button).setOnClickListener(add)
        findViewById<Button>(R.id.empty_managed_button).setOnClickListener { openManaged() }
        gridButton.setOnClickListener { openGrid() }
        updatesButton.setOnClickListener {
            startActivity(Intent(this, UpdateActivity::class.java))
        }
        findViewById<View>(R.id.about_link).setOnClickListener { startActivity(android.content.Intent(this, AboutActivity::class.java)) }
    }

    override fun onResume() {
        super.onResume()
        reload()
        refreshUpdateIndicator()
        handler.removeCallbacks(updateCheckRunnable)
        handler.postDelayed(updateCheckRunnable, UPDATE_CHECK_INTERVAL_MS)
    }

    override fun onPause() {
        handler.removeCallbacks(updateCheckRunnable)
        super.onPause()
    }

    override fun onDestroy() {
        loadGeneration += 1
        handler.removeCallbacksAndMessages(null)
        executor.shutdownNow()
        super.onDestroy()
    }

    private fun refreshUpdateIndicator() {
        UpdateAvailability.refresh(this) { available ->
            if (isFinishing || isDestroyed) return@refresh
            updatesIndicator.visibility = if (available) View.VISIBLE else View.GONE
            updatesButton.contentDescription = getString(
                if (available) R.string.update_menu_available else R.string.update_menu
            )
        }
    }

    private fun reload() {
        val generation = ++loadGeneration
        executor.execute {
            val result = runCatching {
                StandaloneRepository(this).use { repo ->
                    val loaded = repo.cameras().map { camera ->
                        val sources = repo.sources(camera.id)
                        CameraRow(
                            camera,
                            sources.firstOrNull {
                                it.role == app.livedock.android.standalone.SourceRole.MAIN
                            } ?: sources.firstOrNull {
                                it.role == app.livedock.android.standalone.SourceRole.SINGLE
                            },
                            sources.firstOrNull {
                                it.role == app.livedock.android.standalone.SourceRole.SUB
                            }
                        )
                    }
                    loaded to repo.gridSelection()
                }
            }
            handler.post {
                if (generation != loadGeneration || isFinishing || isDestroyed) return@post
                result.onSuccess { (loaded, selection) ->
                    rows = loaded
                    val available = loaded.map { it.camera.id }.toSet()
                    selectedIds.clear()
                    selectedIds.addAll(selection.filter { it in available }.take(MAX_SELECTED_CAMERAS))
                    if (selectedIds.toList() != selection) persistSelection()
                    adapter.notifyDataSetChanged()
                    updateStatus()
                    maybeAutoOpenWallmount()
                }.onFailure {
                    setStatus(getString(R.string.camera_load_failed), error = true)
                }
            }
        }
    }

    private fun updateStatus() {
        val activeLimit = gridPreferences.load().activeLimit
        gridButton.isEnabled = !gridOpening && selectedIds.isNotEmpty()
        gridButton.text = if (selectedIds.isEmpty()) {
            getString(R.string.open_grid)
        } else {
            getString(R.string.open_grid_count, selectedIds.size)
        }
        if (rows.isEmpty()) {
            setStatus(getString(R.string.camera_list_hint), error = false)
            return
        }
        if (selectedIds.isEmpty()) {
            setStatus(getString(R.string.camera_list_hint), error = false)
        } else if (selectedIds.size > activeLimit) {
            setStatus(getString(R.string.camera_list_page_hint, activeLimit), error = false)
        } else {
            setStatus(
                getString(R.string.camera_list_status, rows.size, selectedIds.size),
                error = false
            )
        }
    }

    private fun maybeAutoOpenWallmount() {
        val preferences = gridPreferences.load()
        if (!preferences.wallmount.enabled || !preferences.autoOpenAuthorizedSelection ||
            intent.getBooleanExtra(EXTRA_STANDALONE, false) || !isTaskRoot ||
            !AppLaunchState.canAttempt(taskId) || !lifecycle.currentState.isAtLeast(androidx.lifecycle.Lifecycle.State.RESUMED)
        ) return
        AppLaunchState.consume(taskId)
        val playableIds = rows.filter { it.camera.enabled && it.preferred?.enabled == true }.map { it.camera.id }.toSet()
        val ids = selectedIds.filter { it in playableIds }
        if (ids.isNotEmpty()) startGrid(ids)
    }

    private fun setStatus(message: String, error: Boolean) {
        statusText.text = message
        statusText.setTextColor(getColor(if (error) R.color.hp_error else R.color.hp_muted))
    }

    private fun toggleSelection(cameraId: UUID) {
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
        persistSelection()
        updateStatus()
        adapter.notifyDataSetChanged()
    }

    private fun orderedSelection(): List<UUID> = selectedIds.toList()

    private fun persistSelection() {
        val ids = orderedSelection()
        executor.execute {
            runCatching { StandaloneRepository(this).use { it.saveGridSelection(ids) } }
        }
    }

    private fun openGrid() {
        if (gridOpening) return
        val ids = orderedSelection()
        if (ids.isEmpty()) {
            Toast.makeText(this, R.string.camera_list_hint, Toast.LENGTH_SHORT).show()
            return
        }
        gridOpening = true
        updateStatus()
        setStatus(getString(R.string.saving), error = false)
        executor.execute {
            val saved = runCatching {
                StandaloneRepository(this).use { it.saveGridSelection(ids) }
            }.getOrDefault(false)
            handler.post {
                gridOpening = false
                if (isFinishing || isDestroyed) return@post
                updateStatus()
                if (!saved) {
                    setStatus(getString(R.string.catalog_open_failed), error = true)
                    return@post
                }
                startGrid(ids)
            }
        }
    }

    private fun startGrid(ids: List<UUID>) {
        startActivity(Intent(this, MultiActivity::class.java).apply {
            putExtra(MultiActivity.EXTRA_CAMERA_IDS, ids.map(UUID::toString).toTypedArray())
        })
    }

    private fun openManaged() {
        startActivity(Intent(this, ManagedCameraListActivity::class.java))
    }

    private fun openSingle(row: CameraRow) {
        val source = row.preferred
        if (source == null) {
            Toast.makeText(this, R.string.camera_source_missing, Toast.LENGTH_SHORT).show()
            return
        }
        if (!source.enabled) {
            Toast.makeText(this, R.string.camera_source_disabled, Toast.LENGTH_SHORT).show()
            return
        }
        startActivity(Intent(this, MainActivity::class.java).apply {
            putExtra(MainActivity.EXTRA_CAMERA_ID, row.camera.id.toString())
            putExtra(MainActivity.EXTRA_SOURCE_ID, source.id.toString())
        })
    }

    private fun startEdit(cameraId: UUID) {
        startActivity(Intent(this, CameraEditActivity::class.java).apply {
            putExtra(CameraEditActivity.EXTRA_CAMERA_ID, cameraId.toString())
        })
    }

    private fun confirmDelete(row: CameraRow) {
        AlertDialog.Builder(this)
            .setTitle(R.string.delete_camera_title)
            .setMessage(getString(R.string.delete_camera_message, row.camera.name))
            .setNegativeButton(R.string.camera_form_cancel, null)
            .setPositiveButton(R.string.delete_camera) { _, _ -> deleteCamera(row.camera.id) }
            .show()
    }

    private fun deleteCamera(cameraId: UUID) {
        executor.execute {
            val deleted = runCatching {
                StandaloneRepository(this).use { it.deleteCamera(cameraId) }
            }.getOrDefault(false)
            handler.post {
                if (isFinishing || isDestroyed) return@post
                if (deleted) {
                    selectedIds.remove(cameraId)
                    Toast.makeText(this, R.string.camera_deleted, Toast.LENGTH_SHORT).show()
                    reload()
                } else {
                    setStatus(getString(R.string.delete_failed), error = true)
                }
            }
        }
    }

    private fun showRowMenu(anchor: View, row: CameraRow) {
        val popup = PopupMenu(this, anchor)
        popup.menu.add(0, MENU_EDIT, 0, R.string.edit_camera)
        popup.menu.add(0, MENU_DELETE, 1, R.string.delete_camera)
        popup.setOnMenuItemClickListener { item ->
            when (item.itemId) {
                MENU_EDIT -> startEdit(row.camera.id)
                MENU_DELETE -> confirmDelete(row)
            }
            true
        }
        popup.show()
    }

    private inner class CameraAdapter : BaseAdapter() {
        override fun getCount(): Int = rows.size
        override fun getItem(position: Int): CameraRow = rows[position]
        override fun getItemId(position: Int): Long = rows[position].camera.id.mostSignificantBits

        override fun getView(position: Int, convertView: View?, parent: ViewGroup?): View {
            val view = convertView
                ?: LayoutInflater.from(parent?.context).inflate(R.layout.item_camera, parent, false)
            val row = rows[position]
            val name = view.findViewById<TextView>(R.id.camera_name)
            val details = view.findViewById<TextView>(R.id.camera_details)
            val check = view.findViewById<CheckBox>(R.id.camera_selected)
            val open = view.findViewById<Button>(R.id.open_camera_button)
            val more = view.findViewById<ImageButton>(R.id.more_camera_button)

            name.text = row.camera.name
            details.text = detailsFor(row)
            details.setTextColor(
                getColor(if (row.preferred?.enabled != true) R.color.hp_error else R.color.hp_muted)
            )

            val selected = row.camera.id in selectedIds
            view.setBackgroundResource(
                if (selected) R.drawable.bg_camera_row_selected else R.drawable.bg_camera_row
            )
            view.setOnClickListener { toggleSelection(row.camera.id) }
            check.contentDescription = getString(
                R.string.select_camera_for_grid_named,
                row.camera.name
            )
            check.setOnCheckedChangeListener(null)
            check.isChecked = selected
            check.isEnabled = selected || selectedIds.size < MAX_SELECTED_CAMERAS
            check.setOnCheckedChangeListener { _, isChecked ->
                if (isChecked != (row.camera.id in selectedIds)) {
                    toggleSelection(row.camera.id)
                }
            }

            open.contentDescription = getString(R.string.open_camera_named, row.camera.name)
            open.setOnClickListener { openSingle(row) }
            more.contentDescription = getString(R.string.more_camera_actions, row.camera.name)
            more.setOnClickListener { showRowMenu(more, row) }
            return view
        }

        private fun detailsFor(row: CameraRow): String {
            if (row.main == null && row.sub == null) return getString(R.string.camera_source_missing)
            fun state(label: String, source: VideoSource?): String {
                if (source == null) return "$label: —"
                val status = if (source.enabled) {
                    if (source.hasCredential) getString(R.string.camera_credential_configured)
                    else getString(R.string.camera_credential_absent)
                } else {
                    getString(R.string.camera_source_disabled)
                }
                return "$label: $status"
            }
            return "${state("MAIN", row.main)} • ${state("SUB", row.sub)}"
        }
    }
}
