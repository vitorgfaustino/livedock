package app.livedock.android.standalone

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class CameraFormPolicyTest {

    private fun input(
        name: String = "Câmera sintética",
        endpoint: String = "rtsp://camera.example/live",
        user: String = "",
        password: String = "",
        mode: CredentialEditMode = CredentialEditMode.KEEP,
        stored: Boolean = false,
        changed: Boolean = false
    ) = CameraFormInput(name, endpoint, user, password, mode, stored, changed)

    @Test
    fun newCameraWithoutCredentialIsAccepted() {
        val result = CameraFormPolicy.validate(
            input(mode = CredentialEditMode.REMOVE)
        ) as CameraFormResult.Ready
        assertEquals("rtsp://camera.example/live", result.endpoint.url)
        assertNull(result.credentials)
    }

    @Test
    fun newCameraWithCredentialIsAccepted() {
        val result = CameraFormPolicy.validate(
            input(
                user = "fixture-user",
                password = "fixture-password",
                mode = CredentialEditMode.REPLACE
            )
        ) as CameraFormResult.Ready
        assertEquals("fixture-user", result.credentials?.user)
        assertEquals("fixture-password", result.credentials?.password)
    }

    @Test
    fun endpointsAreCanonicalizedWithoutCredentials() {
        val result = CameraFormPolicy.validate(
            input(endpoint = "RTSP://CAMERA.EXAMPLE:554/live", mode = CredentialEditMode.REMOVE)
        ) as CameraFormResult.Ready
        assertEquals("rtsp://camera.example/live", result.endpoint.url)
    }

    @Test
    fun blankNameAndBlankEndpointAreRejected() {
        assertTrue(CameraFormPolicy.validate(input(name = " ")) is CameraFormResult.Invalid)
        assertTrue(CameraFormPolicy.validate(input(endpoint = "")) is CameraFormResult.Invalid)
    }

    @Test
    fun userInfoInsideUrlIsRejected() {
        assertTrue(
            CameraFormPolicy.validate(
                input(endpoint = "rtsp://fixture:password@camera.example/live")
            ) is CameraFormResult.Invalid
        )
    }

    @Test
    fun rtspsIsRejectedWithoutDowngrade() {
        val result = CameraFormPolicy.validate(
            input(endpoint = "rtsps://camera.example/live")
        )
        assertTrue(result is CameraFormResult.Invalid)
        assertTrue((result as CameraFormResult.Invalid).message.contains("RTSPS"))
    }

    @Test
    fun keepIsRejectedAfterEndpointChange() {
        val result = CameraFormPolicy.validate(
            input(mode = CredentialEditMode.KEEP, stored = true, changed = true)
        )
        assertTrue(result is CameraFormResult.Invalid)
    }

    @Test
    fun keepWithoutEndpointChangeDoesNotNeedCredentialFields() {
        val result = CameraFormPolicy.validate(
            input(mode = CredentialEditMode.KEEP, stored = true, changed = false)
        ) as CameraFormResult.Ready
        assertNull(result.credentials)
    }

    @Test
    fun replaceRequiresUserAndValidSizes() {
        assertTrue(
            CameraFormPolicy.validate(
                input(mode = CredentialEditMode.REPLACE, stored = true)
            ) is CameraFormResult.Invalid
        )
        assertTrue(
            CameraFormPolicy.validate(
                input(
                    user = "u".repeat(1025),
                    password = "fixture",
                    mode = CredentialEditMode.REPLACE
                )
            ) is CameraFormResult.Invalid
        )
        assertTrue(
            CameraFormPolicy.validate(
                input(password = "fixture", mode = CredentialEditMode.REMOVE)
            ) is CameraFormResult.Invalid
        )
    }

    @Test
    fun removeAcceptsAStoredCredentialWithoutPlaintext() {
        val result = CameraFormPolicy.validate(
            input(mode = CredentialEditMode.REMOVE, stored = true)
        ) as CameraFormResult.Ready
        assertNull(result.credentials)
    }

    @Test
    fun selectionStorageAcceptsUpToTwelveCameras() {
        assertEquals(PanelLayout.SINGLE, CameraFormPolicy.gridLayoutForCount(1))
        assertEquals(PanelLayout.TWO, CameraFormPolicy.gridLayoutForCount(2))
        assertEquals(PanelLayout.THREE, CameraFormPolicy.gridLayoutForCount(3))
        assertEquals(PanelLayout.FOUR, CameraFormPolicy.gridLayoutForCount(4))
        assertEquals(PanelLayout.SIX, CameraFormPolicy.gridLayoutForCount(5))
        assertEquals(PanelLayout.SIX, CameraFormPolicy.gridLayoutForCount(6))
        assertEquals(PanelLayout.NINE, CameraFormPolicy.gridLayoutForCount(7))
        assertEquals(PanelLayout.NINE, CameraFormPolicy.gridLayoutForCount(9))
        assertEquals(PanelLayout.TWELVE, CameraFormPolicy.gridLayoutForCount(10))
        assertEquals(PanelLayout.TWELVE, CameraFormPolicy.gridLayoutForCount(12))
        listOf(-1, 0, 13).forEach {
            assertNull(CameraFormPolicy.gridLayoutForCount(it))
        }
    }
}
