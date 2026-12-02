package app.livedock.android.managed

/** Remote device API used by [ManagedRepository]; injectable for JVM tests. */
internal interface ManagedRemote {
    fun register(
        server: ManagedServer,
        username: String,
        password: String,
        deviceName: String
    ): ManagedSession

    fun refresh(session: ManagedSession): ManagedSession
    fun catalog(session: ManagedSession): ManagedCatalog
    fun disconnect(session: ManagedSession)
}

/** Local encrypted session/catalog storage; injectable for JVM tests. */
internal interface ManagedSessionStorage {
    fun loadSession(): ManagedSession?
    fun saveSession(session: ManagedSession): Boolean
    fun loadCatalog(session: ManagedSession): ManagedCatalog?
    fun saveCatalog(session: ManagedSession, catalog: ManagedCatalog): Boolean
    fun clearAll()
    fun loadSelection(scope: String): List<String>
    fun saveSelection(scope: String, cameraIds: List<String>)
}
