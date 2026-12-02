package app.livedock.android.updates

import android.content.Context
import android.content.pm.ApplicationInfo
import android.content.pm.PackageManager
import android.os.Build
import java.io.File
import java.security.MessageDigest

internal object UpdateVerifier {

    fun installedApp(context: Context): InstalledApp {
        val packageInfo = context.packageManager.getPackageInfo(
            context.packageName,
            PackageManager.GET_SIGNING_CERTIFICATES
        )
        val certificate = certificateSha256(packageInfo.signingInfo?.apkContentsSigners)
            ?: throw UpdateVerificationException("Não foi possível ler o certificado do aplicativo instalado.")
        return InstalledApp(
            packageName = context.packageName,
            versionName = packageInfo.versionName.orEmpty(),
            versionCode = packageInfo.longVersionCode,
            signingCertificateSha256 = certificate
        )
    }

    fun sha256(file: File): String {
        val digest = MessageDigest.getInstance("SHA-256")
        file.inputStream().use { input ->
            val buffer = ByteArray(64 * 1024)
            while (true) {
                val read = input.read(buffer)
                if (read < 0) break
                digest.update(buffer, 0, read)
            }
        }
        return digest.digest().joinToString("") { "%02x".format(it) }
    }

    fun verify(
        context: Context,
        file: File,
        update: UpdateInfo,
        installed: InstalledApp
    ) {
        if (!file.isFile || file.length() != update.sizeBytes) {
            throw UpdateVerificationException("O arquivo baixado está incompleto.")
        }
        if (sha256(file) != update.sha256) {
            throw UpdateVerificationException("O SHA-256 do arquivo não corresponde ao informado.")
        }
        val packageManager = context.packageManager
        val flags = PackageManager.GET_SIGNING_CERTIFICATES
        val archive = packageManager.getPackageArchiveInfo(file.absolutePath, flags)
            ?: throw UpdateVerificationException("O Android não reconheceu o APK baixado.")
        if (archive.packageName != installed.packageName) {
            throw UpdateVerificationException("O APK pertence a outro aplicativo.")
        }
        if (archive.longVersionCode != update.versionCode) {
            throw UpdateVerificationException("O VersionCode do APK não corresponde ao servidor.")
        }
        if (archive.versionName.orEmpty() != update.versionName) {
            throw UpdateVerificationException("O VersionName do APK não corresponde ao servidor.")
        }
        val archiveInfo = archive.applicationInfo
            ?: throw UpdateVerificationException("O APK não contém informações do aplicativo.")
        if ((archiveInfo.flags and ApplicationInfo.FLAG_DEBUGGABLE) != 0) {
            throw UpdateVerificationException("Um APK de distribuição não pode ser debuggable.")
        }
        if (archiveInfo.minSdkVersion > Build.VERSION.SDK_INT) {
            throw UpdateVerificationException("Esta versão exige Android mais recente.")
        }
        if (!UpdatePolicy.isUpdateAvailable(installed.versionCode, archive.longVersionCode)) {
            throw UpdateVerificationException("O APK não é mais novo que a versão instalada.")
        }
        val archiveCertificate = certificateSha256(archive.signingInfo?.apkContentsSigners)
            ?: throw UpdateVerificationException("O APK não possui assinatura válida.")
        if (archiveCertificate != installed.signingCertificateSha256) {
            throw UpdateVerificationException("O APK foi assinado com um certificado diferente do aplicativo instalado.")
        }
        // PackageManager supplies the current signer identity used for the
        // comparison. The platform installer remains the final cryptographic
        // authority; this check is identity matching, not a full proof that the
        // archive's signature was independently re-verified by this query.
    }

    private fun certificateSha256(signers: Array<android.content.pm.Signature>?): String? {
        if (signers == null || signers.size != 1) return null
        return MessageDigest.getInstance("SHA-256")
            .digest(signers[0].toByteArray())
            .joinToString("") { "%02x".format(it) }
    }
}
