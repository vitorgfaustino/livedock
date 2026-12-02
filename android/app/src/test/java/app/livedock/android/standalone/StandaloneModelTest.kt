package app.livedock.android.standalone

import app.livedock.android.RtspCredentials
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNotEquals
import org.junit.Assert.assertThrows
import org.junit.Test
import java.security.GeneralSecurityException
import java.util.UUID
import javax.crypto.KeyGenerator

class StandaloneModelTest {
    private val key = KeyGenerator.getInstance("AES").apply { init(256) }.generateKey()
    private val id = UUID.randomUUID()
    private val secrets = SourceSecrets(key, id)
    private val main = catalogEndpoint("rtsp://camera.example/live/main?token=fixture-main")
    private val sub = catalogEndpoint("rtsp://camera.example/live/main?token=fixture-sub")
    private val credential = RtspCredentials("fixture-user", "fixture-password")

    @Test
    fun catalogPreservesCanonicalEndpointAndRejectsUserInfo() {
        assertEquals(main.url, catalogEndpoint("RTSP://CAMERA.EXAMPLE:554/live/main?token=fixture-main").url)
        assertThrows(IllegalArgumentException::class.java) {
            catalogEndpoint("rtsp://fixture:password@camera.example/live")
        }
        assertThrows(IllegalArgumentException::class.java) {
            catalogEndpoint("rtsp://camera.example/${"é".repeat(1800)}")
        }
    }

    @Test
    fun endpointsWithPathAndQuerySecretsAreEncryptedAndBoundToSource() {
        val endpoint = catalogEndpoint("rtsp://camera.example/fixture-path-secret?token=fixture-query-secret")
        val record = secrets.sealEndpoint(endpoint)
        assertNotEquals(record, secrets.sealEndpoint(endpoint))
        assertFalse("camera.example" in record || "fixture-path-secret" in record || "fixture-query-secret" in record)
        assertEquals(endpoint.url, secrets.openEndpoint(record).url)
        assertThrows(GeneralSecurityException::class.java) {
            SourceSecrets(key, UUID.randomUUID()).openEndpoint(record)
        }
    }

    @Test
    fun credentialsAuthenticateOnlySameSourceAndCompleteEndpoint() {
        val record = secrets.sealCredential(main, credential)
        assertEquals(credential.password, secrets.openCredential(main, record).password)
        assertFalse(credential.password in record || credential.user in record)
        assertThrows(GeneralSecurityException::class.java) { secrets.openCredential(sub, record) }
        assertThrows(GeneralSecurityException::class.java) {
            SourceSecrets(key, UUID.randomUUID()).openCredential(main, record)
        }
    }

    @Test
    fun envelopesCannotCrossPurposesOrUseUnknownVersions() {
        assertThrows(GeneralSecurityException::class.java) {
            secrets.openCredential(main, secrets.sealEndpoint(main))
        }
        assertThrows(IllegalArgumentException::class.java) {
            secrets.openEndpoint("2:" + secrets.sealEndpoint(main).substringAfter(':'))
        }
    }

    @Test
    fun namesRejectEmptyControlAndOversizeValues() {
        validateCatalogName("Câmera sintética")
        listOf("", "   ", "Cam\n01", "a".repeat(121)).forEach { name ->
            assertThrows(IllegalArgumentException::class.java) { validateCatalogName(name) }
        }
    }

    @Test
    fun layoutCodesAreStableAndIndependentOfPlaybackCapacity() {
        assertEquals(listOf(1, 2, 3, 4, 6, 9, 12), PanelLayout.entries.map { it.slots })
        PanelLayout.entries.forEach { assertEquals(it, PanelLayout.fromSlots(it.slots)) }
    }
}
