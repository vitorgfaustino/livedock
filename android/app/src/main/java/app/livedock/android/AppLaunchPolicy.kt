package app.livedock.android

/**
 * Decides whether a new application task should move directly to the managed
 * grid and prunes a persisted selection against the live authorized catalog.
 * The policy is pure so it can be reused by the future Kiosk Mode and tested on
 * the JVM.
 */
internal object AppLaunchPolicy {

    fun resolveSelection(
        selection: List<String>,
        availableIds: Collection<String>,
        limit: Int = MAX_SELECTED_CAMERAS
    ): List<String> {
        val allowed = availableIds.toSet()
        return selection.asSequence()
            .filter { it.isNotEmpty() && it in allowed }
            .distinct()
            .take(limit.coerceAtLeast(0))
            .toList()
    }

    fun shouldAttemptAutoOpen(
        settingEnabled: Boolean,
        taskId: Int,
        lastAttemptedTaskId: Int?
    ): Boolean = settingEnabled && taskId != lastAttemptedTaskId

    fun shouldOpenGrid(
        attemptPending: Boolean,
        liveCatalogLoaded: Boolean,
        resolvedSelection: List<String>
    ): Boolean = attemptPending && liveCatalogLoaded && resolvedSelection.isNotEmpty()
}

/**
 * Task-scoped guard. A new task means a new utilization session even when the
 * Android process remained alive after the user removed the task from Recents.
 * A foreground resume reuses the existing task and therefore never re-opens
 * the grid.
 */
internal object AppLaunchState {
    @Volatile
    private var lastAttemptedTaskId: Int? = null

    fun canAttempt(taskId: Int): Boolean = taskId != lastAttemptedTaskId

    fun consume(taskId: Int) {
        lastAttemptedTaskId = taskId
    }

    fun resetForTest() {
        lastAttemptedTaskId = null
    }
}
