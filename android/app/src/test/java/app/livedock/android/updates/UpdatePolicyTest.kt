package app.livedock.android.updates

import app.livedock.android.managed.ManagedSession
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class UpdatePolicyTest {

    private val installed = InstalledApp(
        packageName = "app.livedock.android",
        versionName = "0.1.0-alpha.3",
        versionCode = 3,
        signingCertificateSha256 = "a".repeat(64)
    )

    private fun update(
        versionCode: Long = 4,
        packageName: String = "app.livedock.android",
        sha256: String = "a".repeat(64),
        size: Long = 2_000_000,
        minSdk: Int = 31
    ) = UpdateInfo(
        id = "update-1",
        channel = "default",
        packageName = packageName,
        versionName = "0.1.0-alpha.4",
        versionCode = versionCode,
        sha256 = sha256,
        sizeBytes = size,
        minSdk = minSdk,
        targetSdk = 34,
        releaseNotes = "Notas",
        publishedAt = null,
        downloadPath = "/api/v1/devices/updates/update-1/download"
    )

    @Test
    fun newerVersionCodeIsAnUpdate() {
        assertTrue(UpdatePolicy.isUpdateAvailable(3, 4))
        assertFalse(UpdatePolicy.isUpdateAvailable(4, 4))
        assertFalse(UpdatePolicy.isUpdateAvailable(4, 3))
    }

    @Test
    fun compatibilityUsesMinSdk() {
        assertTrue(UpdatePolicy.isCompatible(31, 31))
        assertTrue(UpdatePolicy.isCompatible(31, 34))
        assertFalse(UpdatePolicy.isCompatible(34, 31))
        assertFalse(UpdatePolicy.isCompatible(0, 31))
    }

    @Test
    fun validMetadataPasses() {
        assertNull(UpdatePolicy.checkMetadata(update(), installed, 31))
    }

    @Test
    fun packageMismatchIsRejected() {
        assertEquals(
            "O APK pertence a outro aplicativo.",
            UpdatePolicy.checkMetadata(update(packageName = "app.other"), installed, 31)
        )
    }

    @Test
    fun invalidHashSizeAndSdkAreRejected() {
        assertEquals(
            "O servidor enviou um SHA-256 inválido.",
            UpdatePolicy.checkMetadata(update(sha256 = "xyz"), installed, 31)
        )
        assertEquals(
            "O tamanho do APK não é aceito.",
            UpdatePolicy.checkMetadata(update(size = 0), installed, 31)
        )
        assertEquals(
            "O tamanho do APK não é aceito.",
            UpdatePolicy.checkMetadata(update(size = UPDATE_MAX_APK_BYTES + 1), installed, 31)
        )
        assertEquals(
            "Esta versão exige Android mais recente.",
            UpdatePolicy.checkMetadata(update(minSdk = 34), installed, 31)
        )
    }

    @Test
    fun updateIdsAreFilenameSafe() {
        assertTrue(UpdatePolicy.isSafeId("0123456789abcdef0123456789abcdef"))
        assertTrue(UpdatePolicy.isSafeId("update-1_A"))
        assertFalse(UpdatePolicy.isSafeId(""))
        assertFalse(UpdatePolicy.isSafeId("../escape"))
        assertFalse(UpdatePolicy.isSafeId("a/b"))
        assertFalse(UpdatePolicy.isSafeId("a".repeat(129)))
    }

    @Test
    fun updateOriginSurvivesTokenRotationButNotAccountOrServerChanges() {
        val session = ManagedSession(
            serverBase = "https://server.example.com",
            deviceId = "device-a",
            deviceName = "Test device",
            username = "viewer",
            accessToken = "access-fixture",
            accessExpiresAt = 0L,
            refreshToken = "refresh-fixture",
            refreshExpiresAt = 0L,
            playbackUsername = "playback-fixture",
            playbackPassword = "playback-fixture",
            playbackExpiresAt = 0L
        )
        assertTrue(session.sameUpdateOrigin(session.copy(accessToken = "rotated", refreshToken = "rotated")))
        assertFalse(session.sameUpdateOrigin(session.copy(serverBase = "https://other.example.com")))
        assertFalse(session.sameUpdateOrigin(session.copy(username = "other")))
        assertFalse(session.sameUpdateOrigin(session.copy(deviceId = "device-b")))
    }

    @Test
    fun sameAndLowerVersionsAreNotUpdates() {
        assertEquals(
            "Não há uma versão mais nova para instalar.",
            UpdatePolicy.checkMetadata(update(versionCode = 3), installed, 31)
        )
        assertEquals(
            "Não há uma versão mais nova para instalar.",
            UpdatePolicy.checkMetadata(update(versionCode = 2), installed, 31)
        )
    }
}
