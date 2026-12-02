package app.livedock.android.updates

internal object UpdatePolicy {

    fun isUpdateAvailable(installedVersionCode: Long, candidateVersionCode: Long): Boolean =
        candidateVersionCode > installedVersionCode

    fun isCompatible(minSdk: Int, deviceSdk: Int): Boolean =
        minSdk in 1..deviceSdk

    fun isSameVersion(installedVersionCode: Long, candidateVersionCode: Long): Boolean =
        installedVersionCode == candidateVersionCode

    /**
     * Metadata checks performed before any download. The cryptographic checks
     * happen again on the downloaded file with Android's package parser.
     */
    fun checkMetadata(update: UpdateInfo, installed: InstalledApp, deviceSdk: Int): String? {
        if (update.packageName != installed.packageName) {
            return "O APK pertence a outro aplicativo."
        }
        if (!isHexSha256(update.sha256)) {
            return "O servidor enviou um SHA-256 inválido."
        }
        if (update.sizeBytes <= 0 || update.sizeBytes > UPDATE_MAX_APK_BYTES) {
            return "O tamanho do APK não é aceito."
        }
        if (!isCompatible(update.minSdk, deviceSdk)) {
            return "Esta versão exige Android mais recente."
        }
        if (!isUpdateAvailable(installed.versionCode, update.versionCode)) {
            return "Não há uma versão mais nova para instalar."
        }
        if (update.versionName.isBlank() || update.versionName.length > 128) {
            return "O servidor enviou uma versão inválida."
        }
        return null
    }

    fun isHexSha256(value: String): Boolean =
        value.length == 64 && value.all { it in '0'..'9' || it in 'a'..'f' }

    fun isSafeId(value: String): Boolean =
        value.length in 1..128 && value.all { it.isLetterOrDigit() || it == '-' || it == '_' }
}
