package app.livedock.android.managed

/**
 * Authentication outcomes that end the managed session. Only an explicit
 * server confirmation clears local state; unknown or temporary failures keep
 * the encrypted session so a later retry can recover without a new login.
 */
internal object ManagedAuthPolicy {
    private val confirmedLoss = setOf(
        "device_revoked",
        "user_disabled",
        "refresh_expired",
        "invalid_refresh",
        "invalid_token",
        "unauthorized",
        "not_connected"
    )

    fun sessionLost(code: String): Boolean = code in confirmedLoss
}
