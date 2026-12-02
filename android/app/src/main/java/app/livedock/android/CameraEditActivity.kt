package app.livedock.android

import android.os.Bundle
import android.os.Handler
import android.os.Looper
import android.text.InputType
import android.view.View
import android.view.WindowManager
import android.widget.Button
import android.widget.CheckBox
import android.widget.EditText
import android.widget.ImageButton
import android.widget.TextView
import android.widget.Toast
import androidx.appcompat.app.AppCompatActivity
import app.livedock.android.standalone.Camera
import app.livedock.android.standalone.CredentialEditMode
import app.livedock.android.standalone.SourceConnection
import app.livedock.android.standalone.SourceRole
import app.livedock.android.standalone.StandaloneRepository
import app.livedock.android.standalone.StreamEdit
import app.livedock.android.standalone.VideoSource
import app.livedock.android.standalone.catalogEndpoint
import app.livedock.android.standalone.validateCatalogName
import java.util.UUID
import java.util.concurrent.Executors

class CameraEditActivity : AppCompatActivity() {

    companion object {
        const val EXTRA_CAMERA_ID = "camera_id"
    }

    private data class ExistingStream(
        val source: VideoSource,
        val endpoint: RtspEndpoint?,
        val credentials: RtspCredentials?,
        val unavailable: Boolean
    )

    private data class Existing(
        val camera: Camera,
        val main: ExistingStream?,
        val sub: ExistingStream?
    )

    private lateinit var title: TextView
    private lateinit var nameInput: EditText
    private lateinit var mainEndpoint: EditText
    private lateinit var mainUser: EditText
    private lateinit var mainPassword: EditText
    private lateinit var mainState: TextView
    private lateinit var mainRemoveCredentials: CheckBox
    private lateinit var mainRemoveStream: CheckBox
    private lateinit var mainShowPassword: CheckBox
    private lateinit var subEndpoint: EditText
    private lateinit var subUser: EditText
    private lateinit var subPassword: EditText
    private lateinit var subState: TextView
    private lateinit var subRemoveCredentials: CheckBox
    private lateinit var subRemoveStream: CheckBox
    private lateinit var subShowPassword: CheckBox
    private lateinit var statusText: TextView
    private lateinit var saveButton: Button
    private lateinit var cancelButton: ImageButton
    private lateinit var cancelBottomButton: Button

    private val handler = Handler(Looper.getMainLooper())
    private val executor = Executors.newSingleThreadExecutor()

    private var cameraId: UUID? = null
    private var mainExisting: ExistingStream? = null
    private var subExisting: ExistingStream? = null
    private var saving = false
    private var loading = false

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        window.addFlags(WindowManager.LayoutParams.FLAG_SECURE)
        setContentView(R.layout.activity_camera_edit)

        title = findViewById(R.id.form_title)
        nameInput = findViewById(R.id.name_input)
        mainEndpoint = findViewById(R.id.main_endpoint_input)
        mainUser = findViewById(R.id.main_user_input)
        mainPassword = findViewById(R.id.main_password_input)
        mainState = findViewById(R.id.main_state)
        mainRemoveCredentials = findViewById(R.id.main_remove_credentials)
        mainRemoveStream = findViewById(R.id.main_remove_stream)
        mainShowPassword = findViewById(R.id.main_show_password)
        subEndpoint = findViewById(R.id.sub_endpoint_input)
        subUser = findViewById(R.id.sub_user_input)
        subPassword = findViewById(R.id.sub_password_input)
        subState = findViewById(R.id.sub_state)
        subRemoveCredentials = findViewById(R.id.sub_remove_credentials)
        subRemoveStream = findViewById(R.id.sub_remove_stream)
        subShowPassword = findViewById(R.id.sub_show_password)
        statusText = findViewById(R.id.form_status)
        saveButton = findViewById(R.id.save_button)
        cancelButton = findViewById(R.id.cancel_button)
        cancelBottomButton = findViewById(R.id.cancel_button_bottom)

        cameraId = intent.getStringExtra(EXTRA_CAMERA_ID)?.let {
            runCatching { UUID.fromString(it) }.getOrNull()
        }

        cancelButton.setOnClickListener { finish() }
        cancelBottomButton.setOnClickListener { finish() }
        saveButton.setOnClickListener { save() }
        mainShowPassword.setOnCheckedChangeListener { _, checked ->
            setPasswordVisible(mainPassword, checked)
        }
        subShowPassword.setOnCheckedChangeListener { _, checked ->
            setPasswordVisible(subPassword, checked)
        }

        if (cameraId == null) {
            title.setText(R.string.new_camera)
            setFormEnabled(true)
            setStatus(getString(R.string.camera_form_required_note), error = false)
        } else {
            title.setText(R.string.edit_camera_title)
            loading = true
            setFormEnabled(false)
            loadExisting(checkNotNull(cameraId))
        }
    }

    override fun onDestroy() {
        executor.shutdownNow()
        super.onDestroy()
    }

    private fun loadExisting(id: UUID) {
        executor.execute {
            val result = runCatching {
                StandaloneRepository(this).use { repo ->
                    val camera = repo.cameras().firstOrNull { it.id == id } ?: return@use null
                    val sources = repo.sources(id)
                    val main = pickSource(sources, main = true)?.let { source ->
                        val connection = repo.resolveSource(source.id)
                        ExistingStream(
                            source,
                            (connection as? SourceConnection.Ready)?.endpoint,
                            (connection as? SourceConnection.Ready)?.credentials,
                            connection !is SourceConnection.Ready
                        )
                    }
                    val sub = pickSource(sources, main = false)?.let { source ->
                        val connection = repo.resolveSource(source.id)
                        ExistingStream(
                            source,
                            (connection as? SourceConnection.Ready)?.endpoint,
                            (connection as? SourceConnection.Ready)?.credentials,
                            connection !is SourceConnection.Ready
                        )
                    }
                    Existing(camera, main, sub)
                }
            }
            handler.post {
                if (isFinishing || isDestroyed) return@post
                val existing = result.getOrNull()
                if (existing == null) {
                    Toast.makeText(this, R.string.camera_not_found, Toast.LENGTH_SHORT).show()
                    finish()
                    return@post
                }
                bindExisting(existing)
            }
        }
    }

    private fun pickSource(sources: List<VideoSource>, main: Boolean): VideoSource? {
        return if (main) {
            sources.firstOrNull { it.role == SourceRole.MAIN }
                ?: sources.firstOrNull { it.role == SourceRole.SINGLE }
        } else {
            sources.firstOrNull { it.role == SourceRole.SUB }
        }
    }

    private fun bindExisting(existing: Existing) {
        mainExisting = existing.main
        subExisting = existing.sub
        nameInput.setText(existing.camera.name)
        mainShowPassword.isChecked = false
        subShowPassword.isChecked = false
        setFormEnabled(true)
        bindStream(mainExisting, mainEndpoint, mainUser, mainPassword, mainRemoveCredentials, mainRemoveStream, mainState, "MAIN")
        bindStream(subExisting, subEndpoint, subUser, subPassword, subRemoveCredentials, subRemoveStream, subState, "SUB")
        loading = false
        setStatus(getString(R.string.camera_form_required_note), error = false)
    }

    private fun bindStream(
        stream: ExistingStream?,
        endpoint: EditText,
        user: EditText,
        password: EditText,
        removeCredentials: CheckBox,
        removeStream: CheckBox,
        state: TextView,
        label: String
    ) {
        if (stream == null) {
            endpoint.setText("")
            user.setText("")
            password.setText("")
            removeCredentials.visibility = View.GONE
            removeStream.visibility = View.GONE
            state.setText(R.string.camera_stream_optional)
            return
        }
        endpoint.setText(stream.endpoint?.url.orEmpty())
        user.setText(stream.credentials?.user.orEmpty())
        password.setText("")
        endpoint.isEnabled = !stream.unavailable
        removeCredentials.visibility = if (stream.source.hasCredential) View.VISIBLE else View.GONE
        removeStream.visibility = View.VISIBLE
        state.text = when {
            stream.unavailable -> getString(R.string.camera_stream_unavailable, label)
            stream.source.hasCredential -> getString(R.string.camera_stream_configured_credential, label)
            else -> getString(R.string.camera_stream_configured, label)
        }
    }

    private fun save() {
        if (saving || loading) return
        clearFieldErrors()
        val name = nameInput.text.toString().trim()
        try {
            validateCatalogName(name)
        } catch (_: IllegalArgumentException) {
            nameInput.error = getString(R.string.camera_name_invalid)
            nameInput.requestFocus()
            setStatus(getString(R.string.camera_name_invalid), error = true)
            return
        }
        val main = buildEdit(mainExisting, mainEndpoint, mainUser, mainPassword, mainRemoveCredentials, mainRemoveStream)
        if (main is EditResult.Invalid) {
            mainEndpoint.error = main.message
            setStatus(main.message, error = true)
            return
        }
        val sub = buildEdit(subExisting, subEndpoint, subUser, subPassword, subRemoveCredentials, subRemoveStream)
        if (sub is EditResult.Invalid) {
            subEndpoint.error = sub.message
            setStatus(sub.message, error = true)
            return
        }
        val mainEdit = (main as EditResult.Valid).edit
        val subEdit = (sub as EditResult.Valid).edit
        if (!streamWillRemain(mainEdit, mainExisting) && !streamWillRemain(subEdit, subExisting)) {
            setStatus(getString(R.string.camera_stream_required), error = true)
            return
        }

        saving = true
        setFormEnabled(false)
        setStatus(getString(R.string.saving), error = false)
        executor.execute {
            val saved = runCatching {
                StandaloneRepository(this).use { repo ->
                    repo.saveCameraStreams(cameraId, name, mainEdit, subEdit)
                }
            }.getOrDefault(false)
            handler.post {
                if (isFinishing || isDestroyed) return@post
                saving = false
                setFormEnabled(true)
                if (!saved) {
                    setStatus(getString(R.string.save_failed), error = true)
                    return@post
                }
                Toast.makeText(this, R.string.camera_saved, Toast.LENGTH_SHORT).show()
                setResult(RESULT_OK)
                finish()
            }
        }
    }

    private sealed interface EditResult {
        data class Valid(val edit: StreamEdit) : EditResult
        data class Invalid(val message: String) : EditResult
    }

    private fun buildEdit(
        existing: ExistingStream?,
        endpointInput: EditText,
        userInput: EditText,
        passwordInput: EditText,
        removeCredentials: CheckBox,
        removeStream: CheckBox
    ): EditResult {
        if (removeStream.isChecked) {
            return EditResult.Valid(
                StreamEdit(existing?.source?.id, "", "", "", CredentialEditMode.KEEP, remove = true)
            )
        }
        val rawEndpoint = endpointInput.text.toString().trim()
        if (rawEndpoint.isEmpty()) {
            return EditResult.Valid(
                StreamEdit(existing?.source?.id, "", "", "", CredentialEditMode.KEEP, remove = false)
            )
        }
        val endpoint = runCatching { catalogEndpoint(rawEndpoint) }.getOrElse {
            return EditResult.Invalid(getString(R.string.camera_endpoint_invalid))
        }
        val changed = existing?.endpoint?.url != null && existing.endpoint.url != endpoint.url
        val removeCredential = removeCredentials.isChecked
        val user = userInput.text.toString()
        val password = passwordInput.text.toString()
        if (changed && existing?.source?.hasCredential == true && !removeCredential && password.isEmpty()) {
            return EditResult.Invalid(getString(R.string.camera_endpoint_credential_required))
        }
        val mode = when {
            removeCredential -> CredentialEditMode.REMOVE
            password.isNotEmpty() || (existing?.source?.hasCredential != true && user.isNotBlank()) ->
                CredentialEditMode.REPLACE
            else -> CredentialEditMode.KEEP
        }
        if (mode == CredentialEditMode.REPLACE) {
            runCatching { RtspCredentials(user, password) }.getOrElse {
                return EditResult.Invalid(getString(R.string.camera_credential_invalid))
            }
        }
        return EditResult.Valid(
            StreamEdit(existing?.source?.id, endpoint.url, user, password, mode, remove = false)
        )
    }

    private fun streamWillRemain(edit: StreamEdit, existing: ExistingStream?): Boolean {
        if (edit.remove) return false
        if (edit.endpoint.isNotBlank()) return true
        return existing != null
    }

    private fun setFormEnabled(enabled: Boolean) {
        nameInput.isEnabled = enabled
        for (view in listOf(mainEndpoint, mainUser, mainPassword, subEndpoint, subUser, subPassword)) {
            view.isEnabled = enabled
        }
        for (view in listOf(
            mainRemoveCredentials,
            mainRemoveStream,
            subRemoveCredentials,
            subRemoveStream,
            mainShowPassword,
            subShowPassword
        )) {
            view.isEnabled = enabled
        }
        saveButton.isEnabled = enabled
        cancelButton.isEnabled = enabled
        cancelBottomButton.isEnabled = enabled
    }

    private fun setPasswordVisible(field: EditText, visible: Boolean) {
        val selection = field.selectionEnd
        field.inputType = if (visible) {
            InputType.TYPE_CLASS_TEXT or InputType.TYPE_TEXT_VARIATION_VISIBLE_PASSWORD
        } else {
            InputType.TYPE_CLASS_TEXT or InputType.TYPE_TEXT_VARIATION_PASSWORD
        }
        field.setSelection(selection.coerceIn(0, field.text.length))
    }

    private fun clearFieldErrors() {
        nameInput.error = null
        mainEndpoint.error = null
        subEndpoint.error = null
    }

    private fun setStatus(message: String, error: Boolean) {
        statusText.text = message
        statusText.setTextColor(getColor(if (error) R.color.hp_error else R.color.hp_accent))
    }
}
