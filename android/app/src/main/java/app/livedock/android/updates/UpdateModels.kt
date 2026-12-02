package app.livedock.android.updates

/** Initial automatic interval. Manual checks always bypass the interval. */
internal const val UPDATE_CHECK_INTERVAL_MS = 24L * 60L * 60L * 1000L
internal const val UPDATE_RETRY_BASE_MS = 6L * 60L * 60L * 1000L
internal const val UPDATE_MAX_APK_BYTES = 128L * 1024L * 1024L
internal const val UPDATE_MAX_RESPONSE_BYTES = 512L * 1024L

internal data class InstalledApp(
    val packageName: String,
    val versionName: String,
    val versionCode: Long,
    val signingCertificateSha256: String
)

internal data class UpdateInfo(
    val id: String,
    val channel: String,
    val packageName: String,
    val versionName: String,
    val versionCode: Long,
    val sha256: String,
    val sizeBytes: Long,
    val minSdk: Int,
    val targetSdk: Int,
    val releaseNotes: String,
    val publishedAt: String?,
    val downloadPath: String?
)

internal enum class UpdatePhase {
    IDLE,
    CHECKING,
    UP_TO_DATE,
    AVAILABLE,
    DOWNLOADING,
    READY,
    INSTALL_REQUESTED,
    UNSUPPORTED,
    STANDALONE,
    ERROR
}

internal data class UpdateState(
    val phase: UpdatePhase = UpdatePhase.IDLE,
    val installed: InstalledApp? = null,
    val update: UpdateInfo? = null,
    val compatible: Boolean = true,
    val message: String = "",
    val canRetry: Boolean = true
)

internal class UpdateUnsupportedException(message: String = "Servidor sem suporte à API de atualizações.") :
    Exception(message)

internal class UpdateUnavailableException(message: String) : Exception(message)

internal class UpdateCancelledException : Exception("Download cancelado.")

internal class UpdateVerificationException(message: String) : Exception(message)
