package app.livedock.android.managed

import java.security.MessageDigest

/**
 * Binds a persisted managed grid selection to the server, account and device
 * that produced it. The scope is stored as a SHA-256 digest so the selection
 * preferences never contain the server URL or any credential.
 */
internal object ManagedSelectionScope {
    fun of(session: ManagedSession): String {
        val material = buildString {
            append("livedock:managed:v1:selection\u0000")
            append(session.serverBase)
            append('\u0000')
            append(session.username)
            append('\u0000')
            append(session.deviceId)
        }
        return MessageDigest.getInstance("SHA-256")
            .digest(material.toByteArray(Charsets.UTF_8))
            .joinToString("") { "%02x".format(it) }
    }
}
