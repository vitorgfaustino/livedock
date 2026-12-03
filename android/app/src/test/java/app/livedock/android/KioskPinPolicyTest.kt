package app.livedock.android

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNotEquals
import org.junit.Assert.assertTrue
import org.junit.Test

class KioskPinPolicyTest {
    @Test
    fun usesSaltedVerifiersAndRejectsWrongOrMalformedValues() {
        val pin = "321678".toCharArray()
        val verifier = KioskPinPolicy.encode(pin)
        assertNotEquals(verifier, KioskPinPolicy.encode(pin))
        assertTrue(KioskPinPolicy.matches(pin, verifier))
        assertFalse(KioskPinPolicy.matches("321679".toCharArray(), verifier))
        assertFalse(KioskPinPolicy.matches(pin, "invalid:record"))
        assertFalse(KioskPinPolicy.valid("12345".toCharArray()))
    }

    @Test
    fun verifiesAndUpgradesLegacyPbkdf2Records() {
        val pin = "321678".toCharArray()
        val legacy = "ABEiM0RVZneImaq7zN3u/w==:SJ8kEfSha9wr81HilJT/mLg7w74ad5C6ErQyNYZTJoo="
        assertTrue(KioskPinPolicy.matches(pin, legacy))
        val current = KioskPinPolicy.encode(pin)
        assertTrue(current.startsWith("pbkdf2_v2:${KioskPinPolicy.ITERATIONS}:"))
        assertFalse(KioskPinPolicy.matches("321679".toCharArray(), current))
    }

    @Test
    fun lockoutIsBoundedAndExpires() {
        assertEquals(30, KioskPinPolicy.remainingSeconds(40_000, 10_000))
        assertEquals(1, KioskPinPolicy.remainingSeconds(40_000, 39_999))
        assertEquals(0, KioskPinPolicy.remainingSeconds(40_000, 40_000))
        assertEquals(0, KioskPinPolicy.remainingSeconds(40_000, 0))
    }
}
