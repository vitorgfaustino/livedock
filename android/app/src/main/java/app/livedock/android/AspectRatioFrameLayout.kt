package app.livedock.android

import android.content.Context
import android.util.AttributeSet
import android.widget.FrameLayout
import kotlin.math.roundToInt

/**
 * Centers a single video view while preserving the stream aspect ratio.
 *
 * FIT keeps the whole image visible. CROP scales the surface beyond the cell and
 * lets the parent clip it; the option is explicit in the grid preferences.
 */
internal class AspectRatioFrameLayout @JvmOverloads constructor(
    context: Context,
    attrs: AttributeSet? = null
) : FrameLayout(context, attrs) {

    companion object {
        const val RESIZE_MODE_FIT = 0
        const val RESIZE_MODE_CROP = 1
    }

    var aspectRatio: Float = 0f
        set(value) {
            if (field != value) {
                field = value
                requestLayout()
            }
        }

    var resizeMode: Int = RESIZE_MODE_FIT
        set(value) {
            if (field != value) {
                field = value
                requestLayout()
            }
        }

    init {
        clipChildren = true
        clipToPadding = true
    }

    override fun onMeasure(widthMeasureSpec: Int, heightMeasureSpec: Int) {
        super.onMeasure(widthMeasureSpec, heightMeasureSpec)
        val availableWidth = measuredWidth - paddingLeft - paddingRight
        val availableHeight = measuredHeight - paddingTop - paddingBottom
        val child = if (childCount == 1) getChildAt(0) else null
        if (child == null || aspectRatio <= 0f || availableWidth <= 0 || availableHeight <= 0) {
            return
        }

        val containerRatio = availableWidth.toFloat() / availableHeight
        var childWidth = availableWidth
        var childHeight = availableHeight
        if (resizeMode == RESIZE_MODE_FIT) {
            if (aspectRatio > containerRatio) {
                childHeight = (availableWidth / aspectRatio).roundToInt()
            } else {
                childWidth = (availableHeight * aspectRatio).roundToInt()
            }
        } else {
            if (aspectRatio > containerRatio) {
                childWidth = (availableHeight * aspectRatio).roundToInt()
            } else {
                childHeight = (availableWidth / aspectRatio).roundToInt()
            }
        }
        child.measure(
            MeasureSpec.makeMeasureSpec(childWidth.coerceAtLeast(1), MeasureSpec.EXACTLY),
            MeasureSpec.makeMeasureSpec(childHeight.coerceAtLeast(1), MeasureSpec.EXACTLY)
        )
        setMeasuredDimension(measuredWidth, measuredHeight)
    }

    override fun onLayout(changed: Boolean, left: Int, top: Int, right: Int, bottom: Int) {
        val child = if (childCount == 1) getChildAt(0) else null
        if (child == null) {
            super.onLayout(changed, left, top, right, bottom)
            return
        }
        val width = right - left
        val height = bottom - top
        val childWidth = child.measuredWidth
        val childHeight = child.measuredHeight
        val childLeft = paddingLeft + (width - paddingLeft - paddingRight - childWidth) / 2
        val childTop = paddingTop + (height - paddingTop - paddingBottom - childHeight) / 2
        child.layout(childLeft, childTop, childLeft + childWidth, childTop + childHeight)
    }

    fun setVideoAspect(
        width: Int,
        height: Int,
        rotationDegrees: Int = 0,
        pixelWidthHeightRatio: Float = 1f
    ) {
        if (width <= 0 || height <= 0) return
        val rotated = rotationDegrees % 180 != 0
        val displayWidth = if (rotated) height else width
        val displayHeight = if (rotated) width else height
        val pixelRatio = pixelWidthHeightRatio.takeIf { it > 0f } ?: 1f
        aspectRatio = displayWidth * pixelRatio / displayHeight
    }

    fun setFitMode(mode: GridFitMode) {
        resizeMode = when (mode) {
            GridFitMode.FIT -> RESIZE_MODE_FIT
            GridFitMode.CROP -> RESIZE_MODE_CROP
        }
    }

    fun clearVideoAspect() {
        aspectRatio = 0f
    }
}
