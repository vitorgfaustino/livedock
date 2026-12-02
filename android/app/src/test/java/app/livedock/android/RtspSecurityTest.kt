package app.livedock.android

import java.io.ByteArrayInputStream
import java.io.IOException
import java.util.Base64
import javax.crypto.KeyGenerator
import org.junit.Assert.*
import org.junit.Test

class RtspSecurityTest {
    private val a = endpoint("rtsp://camera.example/live?channel=1")
    private val b = endpoint("rtsp://camera.example/live?channel=2")
    private val alice = RtspCredentials("viewer-a", "fictional:+/%")
    private val bob = RtspCredentials("viewer-b", "fixture-password")
    private val key = KeyGenerator.getInstance("AES").apply { init(256) }.generateKey()

    @Test
    fun credentialRecordReturnsOnlyTheAssociatedPair() {
        val records = mapOf(
            a.sourceId to CredentialRecord.encrypt(a, alice, key),
            b.sourceId to CredentialRecord.encrypt(b, bob, key)
        )
        assertEquals(alice.password, CredentialRecord.decrypt(a, records.getValue(a.sourceId), key).password)
        assertEquals(bob.user, CredentialRecord.decrypt(b, records.getValue(b.sourceId), key).user)
        assertNull(records[endpoint("rtsp://other.example/live").sourceId])
        assertThrows(Exception::class.java) {
            CredentialRecord.decrypt(b, records.getValue(a.sourceId), key)
        }
    }

    @Test
    fun normalizesOnlyHostSchemeAndEffectivePort() {
        val canonical = endpoint("RTSP://CAMERA.EXAMPLE:554/live?channel=1")
        assertEquals(a.sourceId, canonical.sourceId)
        assertEquals(a.url, canonical.url)
        val changes = listOf(
            "rtsp://other.example/live?channel=1",
            "rtsp://camera.example:8554/live?channel=1",
            "rtsp://camera.example/Live?channel=1",
            "rtsp://camera.example/live?Channel=1",
            "rtsp://camera.example/live?channel=%31",
            "rtsp://camera.example/live",
            "rtsps://camera.example/live?channel=1"
        )
        changes.forEach { assertNotEquals(a.sourceId, endpoint(it).sourceId) }
        assertEquals("/stream%2Fa;m=1", endpoint("rtsp://192.0.2.1/stream%2Fa;m=1").path)
        assertEquals("rtsp://[2001:db8::1]:8554/live", endpoint("rtsp://[2001:DB8::1]:8554/live").url)
    }

    @Test
    fun userInfoIsDecodedOnceAndStorageOmitsItAndQuery() {
        val input = RtspEndpoint.parse("rtsp://view+er:fictional%3A%2B%25%2F@camera.example/live?token=fixture")
        assertEquals("view+er", input.credentials?.user)
        assertEquals("fictional:+%/", input.credentials?.password)
        assertEquals("rtsp://camera.example/live", input.endpoint.storageUrl)
        val replay = RtspEndpoint.parse(input.endpoint.playableUrl(input.credentials))
        assertEquals(input.endpoint.sourceId, replay.endpoint.sourceId)
        assertEquals(input.credentials?.password, replay.credentials?.password)
        assertEquals(input.endpoint.url, input.endpoint.playableUrl(null))
    }

    @Test
    fun rejectsUnsafeOrAmbiguousInput() {
        listOf(
            "rtsp:///live", "rtsp://camera.example:/live", "rtsp://camera.example:65536/live",
            "rtsp://camera.example:0/live", "rtsp://camera.example/live#fragment",
            "rtsp://camera.example/live%0d", "rtsp://camera.example/live?a=%00",
            "rtsp://camera.example/live preview", "https://camera.example/live",
            "rtsp://view%40er:short@camera.example/live", "rtsp://view%3Aer:short@camera.example/live",
            "rtsp://viewer:pass%40word@camera.example/live",
            "rtsp://viewer:bad%0Avalue@camera.example/live",
            "rtsp://camera.example/" + "a".repeat(8192)
        ).forEach { assertThrows(RtspInputException::class.java) { RtspEndpoint.parse(it) } }
    }

    @Test
    fun encryptsWithFreshIvAndRejectsInvalidVersionsKeysAndTags() {
        val first = CredentialRecord.encrypt(a, alice, key)
        val second = CredentialRecord.encrypt(a, alice, key)
        assertNotEquals(first.split(':')[1], second.split(':')[1])
        assertEquals(12, Base64.getDecoder().decode(first.split(':')[1]).size)
        val parts = first.split(':')
        val body = Base64.getDecoder().decode(parts[2])
        body[body.lastIndex] = (body.last().toInt() xor 1).toByte()
        val corrupt = "${parts[0]}:${parts[1]}:${Base64.getEncoder().encodeToString(body)}"
        listOf(corrupt, "2:${parts[1]}:${parts[2]}", "1:${parts[1]}", "1:eA==:${parts[2]}").forEach {
            assertThrows(Exception::class.java) { CredentialRecord.decrypt(a, it, key) }
        }
        val other = KeyGenerator.getInstance("AES").apply { init(256) }.generateKey()
        assertThrows(Exception::class.java) { CredentialRecord.decrypt(a, first, other) }
    }

    @Test
    fun controlPolicyAllowsOnlyTheAggregateAndItsTracks() {
        val policy = RtspSocketPolicy(a)
        assertTrue(permits(policy, "DESCRIBE", a.url))
        assertTrue(permits(policy, "SETUP", "rtsp://camera.example/live/track1?channel=1"))
        assertFalse(permits(policy, "DESCRIBE", b.url))
        assertFalse(permits(policy, "SETUP", "rtsp://camera.example/live/track1?channel=2"))
        assertFalse(permits(policy, "SETUP", "rtsp://camera.example/live/%2e%2e/other?channel=1"))
        assertFalse(permits(policy, "SETUP", "rtsp://other.example/live/track1?channel=1"))
        assertFalse(permits(policy, "SETUP", "rtsp://camera.example/live2/track1?channel=1"))
        assertFalse(permits(policy, "OPTIONS", "rtsps://camera.example/live?channel=1"))
        assertThrows(IOException::class.java) { policy.createSocket("other.example", 554) }
        assertTrue(policy.blocked)
    }

    @Test
    fun redirectsAreRejectedBeforeAnyResponseByteIsReadByMedia3() {
        val heading = "RTSP/1.0 302 Moved\r\nCSeq: 1\r\n\r\n"
        assertThrows(IOException::class.java) { guarded(heading.toByteArray()).read() }
    }

    @Test
    fun forwardsSdpAndInterleavedFramesWithoutInterpretingPayloadAsHeaders() {
        val sdp = "v=0\r\n"
        val response = "RTSP/1.0 200 OK\r\nCSeq: 1\r\nContent-Length: ${sdp.length}\r\n\r\n$sdp"
            .toByteArray()
        val data = "RTSP/1.0 302 Moved".toByteArray()
        val rtp = byteArrayOf(36, 0, 0, data.size.toByte()) + data
        val bytes = response + rtp + response
        assertArrayEquals(bytes, guarded(bytes).readBytes())
    }

    @Test
    fun refusesAmbiguousControlFraming() {
        for (headers in listOf("Content-Length: 1\r\nContent-Length: 2", "X-Field: Content-Length: 1")) {
            val response = "RTSP/1.0 200 OK\r\nCSeq: 1\r\n$headers\r\n\r\n"
            assertThrows(IOException::class.java) { guarded(response.toByteArray()).read() }
        }
    }

    @Test
    fun classifiesOnlyConclusiveAuthenticationErrors() {
        val auth = RtspFailure("DESCRIBE 401")
        val forbidden = RtspFailure("DESCRIBE 403")
        val isRtspError: (Throwable) -> Boolean = { it is RtspFailure }
        assertEquals(RtspAuthFailure.UNAUTHORIZED, rtspAuthFailure(IOException(auth), isRtspError))
        assertEquals(RtspAuthFailure.FORBIDDEN, rtspAuthFailure(IOException(forbidden), isRtspError))
        assertEquals(
            RtspAuthFailure.FORBIDDEN,
            rtspAuthFailure(RtspFailure("DESCRIBE 403 Forbidden"), isRtspError)
        )
        assertNull(rtspAuthFailure(IOException("DESCRIBE 401"), isRtspError))
        assertNull(rtspAuthFailure(RtspFailure("Connection reset"), isRtspError))
        assertEquals(
            RtspAuthFailure.CHALLENGE,
            rtspAuthFailure(RtspFailure(null, IOException("Invalid WWW-Authenticate header fixture")), isRtspError)
        )
    }

    @Test
    fun mapsUnauthorizedAndForbiddenToDistinctTerminalOutcomes() {
        val isRtspError: (Throwable) -> Boolean = { it is RtspFailure }
        val unauthorized = rtspTerminalFailure(
            IOException(RtspFailure("PLAY 401")),
            hasCredentials = true,
            blocked = false,
            isRtspError = isRtspError
        )
        assertEquals(PlaybackFailure.AUTHENTICATION, unauthorized?.failure)
        assertTrue(unauthorized?.message.orEmpty().contains("expirada"))

        val forbidden = rtspTerminalFailure(
            IOException(RtspFailure("PLAY 403")),
            hasCredentials = true,
            blocked = false,
            isRtspError = isRtspError
        )
        assertEquals(PlaybackFailure.AUTHORIZATION, forbidden?.failure)
        assertTrue(forbidden?.message.orEmpty().contains("Acesso negado"))

        val blocked = rtspTerminalFailure(
            null,
            hasCredentials = true,
            blocked = true,
            isRtspError = isRtspError
        )
        assertEquals(PlaybackFailure.AUTHORIZATION, blocked?.failure)
    }

    private fun endpoint(url: String) = RtspEndpoint.parse(url).endpoint

    private fun permits(policy: RtspSocketPolicy, method: String, endpoint: String): Boolean {
        val message = "$method $endpoint RTSP/1.0\r\nCSeq: 1\r\n\r\n".toByteArray()
        return policy.permitsRequest(message, 0, message.size)
    }

    private fun guarded(bytes: ByteArray) = RtspControlInput(ByteArrayInputStream(bytes)) {
        throw IOException("blocked")
    }

    private class RtspFailure(message: String?, cause: Throwable? = null) : IOException(message, cause)
}
