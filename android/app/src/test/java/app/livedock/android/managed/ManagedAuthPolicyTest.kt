package app.livedock.android.managed

import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class ManagedAuthPolicyTest {
    @Test
    fun temporaryFailuresDoNotEndTheSession() {
        for (code in listOf(
            "token_expired",
            "rate_limited",
            "https_required",
            "invalid_credentials",
            "temporary_gateway_error",
            "unexpected_code"
        )) {
            assertFalse(code, ManagedAuthPolicy.sessionLost(code))
        }
    }

    @Test
    fun permanentAuthenticationFailuresEndTheSession() {
        for (code in listOf(
            "device_revoked",
            "user_disabled",
            "refresh_expired",
            "invalid_refresh",
            "invalid_token",
            "unauthorized",
            "not_connected"
        )) {
            assertTrue(code, ManagedAuthPolicy.sessionLost(code))
        }
    }
}
