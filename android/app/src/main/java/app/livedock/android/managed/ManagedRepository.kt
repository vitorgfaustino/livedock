package app.livedock.android.managed

import android.content.Context

internal class ManagedRepository(
    private val api: ManagedRemote,
    private val store: ManagedSessionStorage,
    private val clock: () -> Long = System::currentTimeMillis
) {
    @Suppress("DEPRECATION")
    constructor(context: Context) : this(
        ManagedApi(context.packageManager.getPackageInfo(context.packageName, 0).versionName.orEmpty()),
        ManagedSessionStore(context)
    )

    fun loadSession(): ManagedSession? = store.loadSession()

    fun cachedSnapshot(): ManagedSnapshot? {
        val session = store.loadSession() ?: return null
        val catalog = store.loadCatalog(session) ?: return null
        return ManagedSnapshot(session, catalog, fromCache = true)
    }

    fun connect(serverText: String, username: String, password: String, deviceName: String): ManagedSession =
        synchronized(lock) {
            val server = ManagedServer.parse(serverText)
            val user = username.trim()
            if (user.isEmpty()) throw ManagedInputException("Informe o usuário do servidor.")
            if (password.isEmpty()) throw ManagedInputException("Informe a senha do servidor.")
            val name = deviceName.trim().ifEmpty { "LiveDock APP" }
            if (name.length > 120) throw ManagedInputException("Nome do dispositivo muito longo.")
            val session = api.register(server, user, password, name)
            store.clearAll()
            if (!store.saveSession(session)) {
                runCatching { api.disconnect(session) }
                throw ManagedException("Não foi possível proteger as credenciais no dispositivo.")
            }
            session
        }

    fun sync(): ManagedSnapshot = synchronized(lock) {
        var session = store.loadSession()
            ?: throw ManagedAuthException("not_connected", "Conecte-se ao servidor.")
        if (session.refreshExpiresAt <= clock()) {
            store.clearAll()
            throw ManagedAuthException("refresh_expired", "Sessão expirada. Conecte novamente.")
        }
        session = ensureAccess(session, force = false)
        val catalog = try {
            api.catalog(session)
        } catch (error: ManagedAuthException) {
            if (error.code in RETRYABLE_TOKEN_CODES) {
                // An access token can be rejected before its local clock
                // expires. Try one legitimate renewal before treating the
                // session as lost.
                session = ensureAccess(session, force = true)
                try {
                    api.catalog(session)
                } catch (retry: ManagedAuthException) {
                    if (ManagedAuthPolicy.sessionLost(retry.code)) store.clearAll()
                    throw retry
                }
            } else {
                if (ManagedAuthPolicy.sessionLost(error.code)) store.clearAll()
                throw error
            }
        }
        val updated = if (catalog.playbackExpiresAt > 0) {
            session.copy(playbackExpiresAt = catalog.playbackExpiresAt)
        } else {
            session
        }
        if (!store.saveSession(updated)) {
            throw ManagedException("Não foi possível atualizar as credenciais no dispositivo.")
        }
        store.saveCatalog(updated, catalog)
        return ManagedSnapshot(updated, catalog)
    }

    fun syncOrCached(): ManagedSnapshot {
        return try {
            sync()
        } catch (error: ManagedOfflineException) {
            val cached = cachedSnapshot() ?: throw error
            if (cached.session.playbackExpiresAt in 1..clock()) {
                throw ManagedException(
                    "A credencial de reprodução em cache expirou. Conecte-se ao servidor."
                )
            }
            cached
        }
    }

    fun disconnect() {
        synchronized(lock) {
            val session = store.loadSession()
            if (session != null) {
                runCatching { api.disconnect(session) }
            }
            store.clearAll()
        }
    }

    fun clearLocal() = store.clearAll()

    /**
     * Session used by the optional update subsystem. A temporary network or
     * authentication failure returns null without discarding the encrypted
     * session; the normal catalog sync remains the authority for definitive
     * revocation/expiry handling.
     */
    fun sessionForUpdateCheck(): ManagedSession? = synchronized(lock) {
        val session = store.loadSession() ?: return null
        if (session.refreshExpiresAt <= clock()) return null
        runCatching { ensureAccess(session, force = false, clearOnFailure = false) }.getOrNull()
    }

    fun sessionForMedia(original: ManagedSession): ManagedSession = synchronized(lock) {
        val current = store.loadSession()
            ?: throw ManagedAuthException("not_connected", "Conecte-se ao servidor.")
        if (ManagedSelectionScope.of(original) != ManagedSelectionScope.of(current)) {
            throw ManagedAuthException("not_connected", "A sessão de mídia mudou.")
        }
        ensureAccess(current, force = false)
    }

    fun loadSelection(): List<String> {
        val session = store.loadSession() ?: return emptyList()
        return store.loadSelection(ManagedSelectionScope.of(session))
    }

    fun saveSelection(cameraIds: List<String>) {
        val session = store.loadSession() ?: return
        store.saveSelection(ManagedSelectionScope.of(session), cameraIds)
    }

    private fun ensureAccess(session: ManagedSession, force: Boolean, clearOnFailure: Boolean = true): ManagedSession {
        val now = clock()
        if (!force && !session.accessNeedsRefresh(now)) return session
        if (session.refreshExpiresAt <= now) {
            if (clearOnFailure) store.clearAll()
            throw ManagedAuthException("refresh_expired", "Sessão expirada. Conecte novamente.")
        }
        val refreshed = try {
            api.refresh(session)
        } catch (error: ManagedAuthException) {
            if (clearOnFailure && ManagedAuthPolicy.sessionLost(error.code)) store.clearAll()
            throw error
        }
        if (!store.saveSession(refreshed)) {
            throw ManagedException("Não foi possível renovar as credenciais no dispositivo.")
        }
        return refreshed
    }

    private companion object {
        val RETRYABLE_TOKEN_CODES = setOf("token_expired", "unauthorized", "invalid_token")
        val lock = Any()
    }
}
