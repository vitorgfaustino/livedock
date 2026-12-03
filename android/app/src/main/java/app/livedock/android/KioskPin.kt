package app.livedock.android

import android.app.Activity
import android.app.AlertDialog
import android.app.KeyguardManager
import android.os.SystemClock
import android.content.Context
import android.text.InputFilter
import android.text.InputType
import android.view.WindowManager
import android.widget.EditText
import android.widget.LinearLayout
import android.widget.Toast
import androidx.activity.result.contract.ActivityResultContracts
import androidx.appcompat.app.AppCompatActivity
import androidx.lifecycle.DefaultLifecycleObserver
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.LifecycleOwner
import java.security.MessageDigest
import java.security.SecureRandom
import java.util.Base64
import java.util.concurrent.Executors
import javax.crypto.SecretKeyFactory
import javax.crypto.spec.PBEKeySpec

internal object KioskPinPolicy {
    const val MAX_ATTEMPTS = 5
    const val LOCKOUT_MS = 30_000L

    // 600k iterations took ~30 s on the P80T and made the PIN look inert.
    // 100k keeps the online-attempt limits useful while staying responsive.
    const val ITERATIONS = 100_000
    private const val LEGACY_ITERATIONS = 600_000
    private const val PREFIX = "pbkdf2_v2"

    fun valid(pin: CharArray): Boolean = pin.size in 6..12 && pin.all { it in '0'..'9' }

    fun remainingSeconds(deadline: Long, now: Long): Int {
        val remaining = deadline - now
        return if (remaining in 1..LOCKOUT_MS) ((remaining + 999) / 1000).toInt() else 0
    }

    fun encode(pin: CharArray): String {
        val salt = ByteArray(16).also(SecureRandom()::nextBytes)
        val encoder = Base64.getEncoder()
        return listOf(
            PREFIX,
            ITERATIONS.toString(),
            encoder.encodeToString(salt),
            encoder.encodeToString(derive(pin, salt, ITERATIONS))
        ).joinToString(":")
    }

    fun matches(pin: CharArray, encoded: String): Boolean {
        val parts = encoded.split(':')
        val iterations: Int
        val saltPart: String
        val verifierPart: String
        when {
            parts.size == 2 -> {
                // Records written before the responsive calibration.
                iterations = LEGACY_ITERATIONS
                saltPart = parts[0]
                verifierPart = parts[1]
            }
            parts.size == 4 && parts[0] == PREFIX -> {
                iterations = parts[1].toIntOrNull()?.takeIf { it in 10_000..1_000_000 } ?: return false
                saltPart = parts[2]
                verifierPart = parts[3]
            }
            else -> return false
        }
        val decoder = Base64.getDecoder()
        val salt = runCatching { decoder.decode(saltPart) }.getOrNull() ?: return false
        val verifier = runCatching { decoder.decode(verifierPart) }.getOrNull() ?: return false
        return salt.size == 16 && verifier.size == 32 &&
            MessageDigest.isEqual(verifier, derive(pin, salt, iterations))
    }

    private fun derive(pin: CharArray, salt: ByteArray, iterations: Int): ByteArray {
        val spec = PBEKeySpec(pin, salt, iterations, 256)
        return try {
            SecretKeyFactory.getInstance("PBKDF2WithHmacSHA256").generateSecret(spec).encoded
        } finally {
            spec.clearPassword()
        }
    }
}

internal class KioskPin(private val activity: AppCompatActivity) {
    private val store = activity.getSharedPreferences("livedock_wallmount_pin", Context.MODE_PRIVATE)
    private val keyguard = activity.getSystemService(KeyguardManager::class.java)
    private var recoveryRequested = false
    private var checkingPin = false
    private var progressDialog: AlertDialog? = null
    private var authorizedUntil = 0L
    private val lifecycleObserver = object : DefaultLifecycleObserver {
        override fun onStop(owner: LifecycleOwner) {
            clearAuthorization()
        }
    }

    init {
        activity.lifecycle.addObserver(lifecycleObserver)
    }
    private val recovery = activity.registerForActivityResult(ActivityResultContracts.StartActivityForResult()) { result ->
        val confirmed = recoveryRequested && result.resultCode == Activity.RESULT_OK
        recoveryRequested = false
        if (confirmed) removePin()
    }

    val configured: Boolean get() = store.contains(VERIFIER)

    fun authorize(
        action: () -> Unit,
        unlockWindowSeconds: Int = 60,
        forcePrompt: Boolean = false
    ) {
        if (checkingPin) return
        if (!configured) {
            action()
            return
        }
        if (!forcePrompt && isAuthorized()) {
            action()
            return
        }
        pinDialog(R.string.kiosk_pin_title, recoveryAllowed = true) { pin ->
            submit(pin, ::verify, {
                authorizedUntil = if (unlockWindowSeconds > 0) {
                    SystemClock.elapsedRealtime() + unlockWindowSeconds * 1_000L
                } else {
                    0L
                }
                action()
            })
        }
    }

    fun clearAuthorization() {
        authorizedUntil = 0L
    }

    fun isAuthorized(): Boolean =
        authorizedUntil > SystemClock.elapsedRealtime()

    fun configure() {
        authorize({
            if (configured) {
                AlertDialog.Builder(activity)
                    .setTitle(R.string.kiosk_pin_title)
                    .setItems(arrayOf(activity.getString(R.string.kiosk_pin_set), activity.getString(R.string.kiosk_pin_remove))) { _, item ->
                        if (item == 0) setPin() else removePin()
                    }
                    .setNegativeButton(R.string.camera_form_cancel, null)
                    .show()
            } else {
                setPin()
            }
        }, forcePrompt = true)
    }

    private fun setPin() {
        if (keyguard?.isDeviceSecure != true) {
            showMessage(R.string.kiosk_pin_require_device_lock)
            return
        }
        pinDialog(R.string.kiosk_pin_set, confirm = true) { pin ->
            submit(
                pin,
                { value ->
                    val encoded = runCatching { KioskPinCrypto.encode(value) }
                        .getOrElse { KioskPinPolicy.encode(value) }
                    save(encoded)
                },
                {
                    clearAuthorization()
                    showMessage(R.string.kiosk_pin_saved)
                },
                R.string.kiosk_pin_saving
            )
        }
    }

    private fun removePin() {
        submit(
            charArrayOf(),
            { save(null) },
            {
                KioskPinCrypto.deleteKey()
                clearAuthorization()
                showMessage(R.string.kiosk_pin_removed)
            },
            R.string.kiosk_pin_saving
        )
    }

    private fun save(encoded: String?): Int = if (store.edit().putString(VERIFIER, encoded)
            .remove(ATTEMPTS).remove(DEADLINE).commit()) 0 else STORAGE_ERROR

    private fun verify(pin: CharArray): Int {
        val deadline = store.getLong(DEADLINE, 0L)
        val remaining = KioskPinPolicy.remainingSeconds(deadline, System.currentTimeMillis())
        if (remaining > 0) return remaining
        val encoded = store.getString(VERIFIER, null) ?: return STORAGE_ERROR
        val matched = if (KioskPinCrypto.isEncoded(encoded)) {
            runCatching { KioskPinCrypto.matches(pin, encoded) }.getOrElse { return STORAGE_ERROR }
        } else {
            KioskPinPolicy.matches(pin, encoded)
        }
        if (matched) {
            val upgraded = if (KioskPinCrypto.isEncoded(encoded)) {
                encoded
            } else {
                runCatching { KioskPinCrypto.encode(pin) }.getOrNull() ?: encoded
            }
            return if (store.edit().putString(VERIFIER, upgraded).remove(ATTEMPTS).remove(DEADLINE).commit()) {
                0
            } else {
                STORAGE_ERROR
            }
        }
        val attempts = (if (deadline != 0L) 0 else store.getInt(ATTEMPTS, 0)) + 1
        val editor = store.edit()
        if (attempts >= KioskPinPolicy.MAX_ATTEMPTS) {
            editor.remove(ATTEMPTS).putLong(DEADLINE, System.currentTimeMillis() + KioskPinPolicy.LOCKOUT_MS)
            return if (editor.commit()) (KioskPinPolicy.LOCKOUT_MS / 1000).toInt() else STORAGE_ERROR
        }
        return if (editor.remove(DEADLINE).putInt(ATTEMPTS, attempts).commit()) WRONG_PIN else STORAGE_ERROR
    }

    private fun submit(
        pin: CharArray,
        operation: (CharArray) -> Int,
        onSuccess: () -> Unit,
        progressMessage: Int = R.string.kiosk_pin_checking
    ) {
        checkingPin = true
        showProgress(progressMessage)
        worker.execute {
            val result = try {
                runCatching { operation(pin) }.getOrDefault(STORAGE_ERROR)
            } finally {
                pin.fill('\u0000')
            }
            activity.runOnUiThread {
                checkingPin = false
                dismissProgress()
                if (activity.isFinishing || !activity.lifecycle.currentState.isAtLeast(Lifecycle.State.RESUMED)) return@runOnUiThread
                when (result) {
                    0 -> onSuccess()
                    WRONG_PIN -> showMessage(R.string.kiosk_pin_incorrect)
                    STORAGE_ERROR -> showMessage(R.string.kiosk_pin_storage_error)
                    else -> Toast.makeText(activity, activity.getString(R.string.kiosk_pin_retry, result), Toast.LENGTH_LONG).show()
                }
            }
        }
    }

    private fun showProgress(message: Int) {
        dismissProgress()
        progressDialog = AlertDialog.Builder(activity)
            .setMessage(message)
            .setCancelable(false)
            .create()
            .also { it.show() }
    }

    private fun dismissProgress() {
        progressDialog?.dismiss()
        progressDialog = null
    }

    private fun pinInput(label: Int) = EditText(activity).apply {
            inputType = InputType.TYPE_CLASS_NUMBER or InputType.TYPE_NUMBER_VARIATION_PASSWORD
            hint = activity.getString(label)
            filters = arrayOf(InputFilter.LengthFilter(12))
            isSaveEnabled = false
            importantForAutofill = EditText.IMPORTANT_FOR_AUTOFILL_NO
    }

    private fun pinDialog(title: Int, recoveryAllowed: Boolean = false, confirm: Boolean = false, accept: (CharArray) -> Unit) {
        val input = pinInput(R.string.kiosk_pin_hint)
        val confirmation = if (confirm) pinInput(R.string.kiosk_pin_repeat) else null
        val fields = LinearLayout(activity).apply {
            orientation = LinearLayout.VERTICAL
            val padding = (24 * resources.displayMetrics.density).toInt()
            setPadding(padding, 0, padding, 0)
            addView(input)
            confirmation?.let { addView(it) }
        }
        val builder = AlertDialog.Builder(activity)
            .setTitle(title)
            .setView(fields)
            .setNegativeButton(R.string.camera_form_cancel, null)
            .setPositiveButton(android.R.string.ok, null)
        if (recoveryAllowed) builder.setNeutralButton(R.string.kiosk_pin_recover) { _, _ -> recover() }
        val dialog = builder.create()
        dialog.window?.addFlags(WindowManager.LayoutParams.FLAG_SECURE)
        dialog.setOnDismissListener {
            input.text.clear()
            confirmation?.text?.clear()
        }
        dialog.show()
        dialog.getButton(AlertDialog.BUTTON_POSITIVE).setOnClickListener {
            val pin = CharArray(input.length())
            input.text.getChars(0, pin.size, pin, 0)
            if (!KioskPinPolicy.valid(pin)) {
                pin.fill('\u0000')
                input.error = activity.getString(R.string.kiosk_pin_hint)
                return@setOnClickListener
            }
            if (confirmation != null && (confirmation.length() != pin.size || pin.indices.any { confirmation.text[it] != pin[it] })) {
                pin.fill('\u0000')
                confirmation.error = activity.getString(R.string.kiosk_pin_mismatch)
                return@setOnClickListener
            }
            dialog.dismiss()
            accept(pin)
        }
    }

    @Suppress("DEPRECATION")
    private fun recover() {
        val intent = keyguard?.createConfirmDeviceCredentialIntent(
            activity.getString(R.string.kiosk_pin_recover), activity.getString(R.string.kiosk_pin_recover_message)
        )
        if (intent == null) {
            showMessage(R.string.kiosk_pin_require_device_lock)
            return
        }
        recoveryRequested = true
        recovery.launch(intent)
    }

    private fun showMessage(message: Int) {
        Toast.makeText(activity, message, Toast.LENGTH_LONG).show()
    }

    private companion object {
        const val VERIFIER = "pbkdf2_v1"
        const val ATTEMPTS = "pin_attempts"
        const val DEADLINE = "pin_retry_after"
        const val WRONG_PIN = -1
        const val STORAGE_ERROR = -2
        val worker = Executors.newSingleThreadExecutor()
    }
}
