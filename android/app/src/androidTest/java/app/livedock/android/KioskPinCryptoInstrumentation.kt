package app.livedock.android

import android.os.Bundle
import android.os.SystemClock
import java.util.UUID

/** Test-only Keystore HMAC fixture; never touches the production PIN alias. */
internal class KioskPinCryptoInstrumentation {
    fun exercise(result: Bundle) {
        val alias = "livedock_test_pin_" + UUID.randomUUID()
        val pin = "123456".toCharArray()
        try {
            val encodeStart = SystemClock.elapsedRealtimeNanos()
            val encoded = KioskPinCrypto.encode(pin, alias)
            val encodeMs = (SystemClock.elapsedRealtimeNanos() - encodeStart) / 1_000_000.0

            val verifyStart = SystemClock.elapsedRealtimeNanos()
            check(KioskPinCrypto.matches(pin, encoded, alias)) { "correct PIN rejected" }
            val verifyMs = (SystemClock.elapsedRealtimeNanos() - verifyStart) / 1_000_000.0
            check(!KioskPinCrypto.matches("123457".toCharArray(), encoded, alias)) { "wrong PIN accepted" }

            result.putString("kiosk_encode_ms", "%.2f".format(encodeMs))
            result.putString("kiosk_verify_ms", "%.2f".format(verifyMs))
            result.putString("kiosk_prefix", encoded.substringBefore(':'))
        } finally {
            pin.fill('\u0000')
            KioskPinCrypto.deleteKey(alias)
        }
    }
}
