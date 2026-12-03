package app.livedock.android

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class GridLayoutPolicyTest {

    @Test
    fun performanceProfilesSetCapacityAndRotationWrapsPastEmptyPages() {
        val cameras = (1..12).toList()
        for (limit in PERFORMANCE_LIMITS) {
            val page = gridPage(cameras.size, GridLayoutMode.TWELVE, 0, limit)
            assertEquals(limit, page.size)
            assertEquals(cameras.take(limit), itemsOnPage(cameras, page))
        }
        val page = gridPage(cameras.size, GridLayoutMode.FOUR, 0, 4)
        assertEquals(2, nextPlayablePage(page, cameras) { it > 8 })
        assertEquals(0, nextPlayablePage(page.copy(index = 2), cameras) { it <= 4 })
        assertEquals(null, nextPlayablePage(page, cameras) { it <= 4 })
    }
    @Test
    fun layoutsUseTheExpectedOrientationGrids() {
        assertEquals(1 to 1, gridSpec(GridLayoutMode.ONE, portrait = false).let { it.columns to it.rows })
        assertEquals(2 to 1, gridSpec(GridLayoutMode.TWO, portrait = false).let { it.columns to it.rows })
        assertEquals(1 to 2, gridSpec(GridLayoutMode.TWO, portrait = true).let { it.columns to it.rows })
        assertEquals(2 to 2, gridSpec(GridLayoutMode.FOUR, portrait = false).let { it.columns to it.rows })
        assertEquals(3 to 2, gridSpec(GridLayoutMode.SIX, portrait = false).let { it.columns to it.rows })
        assertEquals(2 to 3, gridSpec(GridLayoutMode.SIX, portrait = true).let { it.columns to it.rows })
        assertEquals(3 to 3, gridSpec(GridLayoutMode.NINE, portrait = false).let { it.columns to it.rows })
        assertEquals(4 to 3, gridSpec(GridLayoutMode.TWELVE, portrait = false).let { it.columns to it.rows })
        assertEquals(3 to 4, gridSpec(GridLayoutMode.TWELVE, portrait = true).let { it.columns to it.rows })
    }

    @Test
    fun visualCapacityAndActivePageSizeAreSeparate() {
        assertEquals(12, gridSpec(GridLayoutMode.TWELVE, portrait = false).capacity)
        assertEquals(6, gridSpec(GridLayoutMode.TWELVE, portrait = false).pageSize)
        assertEquals(9, gridSpec(GridLayoutMode.NINE, portrait = false).capacity)
        assertEquals(6, gridSpec(GridLayoutMode.NINE, portrait = false).pageSize)
        assertEquals(6, gridSpec(GridLayoutMode.SIX, portrait = false).pageSize)
        assertEquals(4, gridSpec(GridLayoutMode.FOUR, portrait = false).pageSize)
    }

    @Test
    fun paginatesOnlyWhenTheSafePlayerLimitIsExceeded() {
        val page = gridPage(cameraCount = 12, layout = GridLayoutMode.TWELVE, requestedIndex = 0)
        assertEquals(2, page.count)
        assertEquals(6, page.size)
        assertFalse(page.hasPrevious)
        assertTrue(page.hasNext)

        val second = gridPage(cameraCount = 12, layout = GridLayoutMode.TWELVE, requestedIndex = 9)
        assertEquals(1, second.index)
        assertTrue(second.hasPrevious)
        assertFalse(second.hasNext)
        assertEquals((6..11).toList(), itemsOnPage((0..11).toList(), second))
    }

    @Test
    fun camerasThatFitTheLayoutStayOnOnePage() {
        listOf(
            GridLayoutMode.ONE to 1,
            GridLayoutMode.TWO to 2,
            GridLayoutMode.FOUR to 4,
            GridLayoutMode.SIX to 6,
            GridLayoutMode.NINE to 6,
            GridLayoutMode.TWELVE to 6
        ).forEach { (layout, cameraCount) ->
            val page = gridPage(cameraCount = cameraCount, layout = layout, requestedIndex = 0)
            assertEquals(1, page.count)
            assertEquals(minOf(layout.slots, DEFAULT_SIMULTANEOUS_PLAYERS), page.size)
        }
    }

    @Test
    fun requestedPageCountsMatchTheSelectionAndLayout() {
        mapOf(
            (4 to GridLayoutMode.ONE) to 4,
            (4 to GridLayoutMode.TWO) to 2,
            (6 to GridLayoutMode.TWO) to 3,
            (8 to GridLayoutMode.FOUR) to 2,
            (12 to GridLayoutMode.SIX) to 2,
            (12 to GridLayoutMode.NINE) to 2,
            (12 to GridLayoutMode.TWELVE) to 2
        ).forEach { (input, expected) ->
            val (cameras, layout) = input
            assertEquals(
                "$cameras cameras in $layout",
                expected,
                gridPage(cameras, layout, requestedIndex = 0).count
            )
        }
    }

    @Test
    fun pageIndexIsClamped() {
        assertEquals(0, gridPage(2, GridLayoutMode.FOUR, -4).index)
        assertEquals(1, gridPage(11, GridLayoutMode.TWELVE, 8).index)
        assertEquals(0, gridPage(0, GridLayoutMode.TWELVE, 0).index)
    }

    @Test
    fun defaultsFollowCameraCount() {
        assertEquals(GridLayoutMode.ONE, defaultGridLayout(0))
        assertEquals(GridLayoutMode.ONE, defaultGridLayout(1))
        assertEquals(GridLayoutMode.TWO, defaultGridLayout(2))
        assertEquals(GridLayoutMode.FOUR, defaultGridLayout(3))
        assertEquals(GridLayoutMode.FOUR, defaultGridLayout(4))
        assertEquals(GridLayoutMode.SIX, defaultGridLayout(6))
        assertEquals(GridLayoutMode.NINE, defaultGridLayout(7))
        assertEquals(GridLayoutMode.NINE, defaultGridLayout(9))
        assertEquals(GridLayoutMode.TWELVE, defaultGridLayout(10))
        assertEquals(GridLayoutMode.TWELVE, defaultGridLayout(12))
    }

    @Test
    fun activePlayerLimitIsSixByDefault() {
        assertEquals(6, DEFAULT_SIMULTANEOUS_PLAYERS)
        assertEquals(12, MAX_SELECTED_CAMERAS)
    }

    @Test
    fun futureConfigurationCanRaiseTheActiveLimitWithoutChangingLayouts() {
        assertEquals(9, gridSpec(GridLayoutMode.TWELVE, portrait = false, activeLimit = 9).pageSize)
        assertEquals(12, gridSpec(GridLayoutMode.TWELVE, portrait = false, activeLimit = 12).pageSize)
        val page = gridPage(
            cameraCount = 12,
            layout = GridLayoutMode.TWELVE,
            requestedIndex = 0,
            activeLimit = 9
        )
        assertEquals(9, page.size)
        assertEquals(2, page.count)
    }
}
