package app.livedock.android

internal const val MAX_SELECTED_CAMERAS = 12
internal const val DEFAULT_SIMULTANEOUS_PLAYERS = 6
internal val PERFORMANCE_LIMITS = listOf(2, 4, DEFAULT_SIMULTANEOUS_PLAYERS, 9, 12)
internal val PAGE_ROTATION_SECONDS = listOf(0, 5, 15, 30, 60, 120)
internal const val MIN_ROTATION_SECONDS = 3
internal const val MAX_ROTATION_SECONDS = 600
internal const val DEFAULT_ROTATION_SECONDS = 30

internal enum class GridLayoutMode(val slots: Int) {
    ONE(1),
    TWO(2),
    FOUR(4),
    SIX(6),
    NINE(9),
    TWELVE(12);

    companion object {
        fun fromSlots(slots: Int): GridLayoutMode? = entries.firstOrNull { it.slots == slots }
    }
}

internal data class GridSpec(
    val layout: GridLayoutMode,
    val columns: Int,
    val rows: Int,
    val activeLimit: Int = DEFAULT_SIMULTANEOUS_PLAYERS
) {
    val capacity: Int get() = layout.slots
    val pageSize: Int get() = minOf(capacity, activeLimit.coerceAtLeast(1))
}

internal fun gridSpec(
    layout: GridLayoutMode,
    portrait: Boolean,
    activeLimit: Int = DEFAULT_SIMULTANEOUS_PLAYERS
): GridSpec = when (layout) {
    GridLayoutMode.ONE -> GridSpec(layout, 1, 1, activeLimit)
    GridLayoutMode.TWO -> if (portrait) {
        GridSpec(layout, 1, 2, activeLimit)
    } else {
        GridSpec(layout, 2, 1, activeLimit)
    }
    GridLayoutMode.FOUR -> GridSpec(layout, 2, 2, activeLimit)
    GridLayoutMode.SIX -> if (portrait) {
        GridSpec(layout, 2, 3, activeLimit)
    } else {
        GridSpec(layout, 3, 2, activeLimit)
    }
    GridLayoutMode.NINE -> GridSpec(layout, 3, 3, activeLimit)
    GridLayoutMode.TWELVE -> if (portrait) {
        GridSpec(layout, 3, 4, activeLimit)
    } else {
        GridSpec(layout, 4, 3, activeLimit)
    }
}

internal fun defaultGridLayout(cameraCount: Int): GridLayoutMode = when {
    cameraCount <= 1 -> GridLayoutMode.ONE
    cameraCount == 2 -> GridLayoutMode.TWO
    cameraCount <= 4 -> GridLayoutMode.FOUR
    cameraCount <= 6 -> GridLayoutMode.SIX
    cameraCount <= 9 -> GridLayoutMode.NINE
    else -> GridLayoutMode.TWELVE
}

internal data class GridPage(
    val index: Int,
    val count: Int,
    val size: Int
) {
    val hasPrevious: Boolean get() = index > 0
    val hasNext: Boolean get() = index < count - 1
    val startPosition: Int get() = index * size
}

internal fun gridPage(
    cameraCount: Int,
    layout: GridLayoutMode,
    requestedIndex: Int,
    activeLimit: Int = DEFAULT_SIMULTANEOUS_PLAYERS
): GridPage {
    val size = minOf(layout.slots, activeLimit.coerceAtLeast(1))
    val count = if (cameraCount <= 0) 1 else (cameraCount + size - 1) / size
    return GridPage(requestedIndex.coerceIn(0, count - 1), count, size)
}

internal fun <T> itemsOnPage(items: List<T>, page: GridPage): List<T> =
    items.drop(page.startPosition).take(page.size)

internal fun <T> nextPlayablePage(page: GridPage, items: List<T>, playable: (T) -> Boolean): Int? =
    (1 until page.count).asSequence()
        .map { (page.index + it) % page.count }
        .firstOrNull { target -> itemsOnPage(items, page.copy(index = target)).any(playable) }

internal fun layoutLabel(layout: GridLayoutMode): String = when (layout) {
    GridLayoutMode.ONE -> "1 câmera"
    GridLayoutMode.TWO -> "2 câmeras"
    GridLayoutMode.FOUR -> "4 câmeras"
    GridLayoutMode.SIX -> "6 câmeras"
    GridLayoutMode.NINE -> "9 câmeras"
    GridLayoutMode.TWELVE -> "12 câmeras"
}
