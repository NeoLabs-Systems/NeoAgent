package com.neoagent.flutter_app.computer

import android.accessibilityservice.AccessibilityService
import android.accessibilityservice.GestureDescription
import android.graphics.Path
import android.view.ViewConfiguration
import kotlin.math.abs
import kotlin.math.max
import kotlin.math.min

/**
 * The desktop companion's pointer commands, as touch. A left click is a tap
 * and a right click a long press (the phone's context menu). Scrolling is a
 * swipe at the last pointer position, the way a mouse wheel scrolls what is
 * under the cursor; wheel deltas follow the desktop convention of 120 per
 * notch, negative to scroll down.
 */
internal class Gestures(private val service: AccessibilityService) {

    private var pointerX = -1f
    private var pointerY = -1f

    fun click(x: Float, y: Float, button: String, done: (Result<Unit>) -> Unit) {
        moveTo(x, y)
        val duration = if (button == "right") {
            ViewConfiguration.getLongPressTimeout().toLong() * LONG_PRESS_FACTOR
        } else {
            TAP_MS
        }
        stroke(Path().apply { moveTo(x, y) }, duration, done)
    }

    fun moveTo(x: Float, y: Float) {
        pointerX = x
        pointerY = y
    }

    fun drag(x1: Float, y1: Float, x2: Float, y2: Float, durationMs: Long, done: (Result<Unit>) -> Unit) {
        moveTo(x2, y2)
        val path = Path().apply {
            moveTo(x1, y1)
            lineTo(x2, y2)
        }
        stroke(path, durationMs.coerceIn(MIN_DRAG_MS, MAX_GESTURE_MS), done)
    }

    fun scroll(deltaX: Int, deltaY: Int, width: Int, height: Int, done: (Result<Unit>) -> Unit) {
        val x = if (pointerX in 0f..width.toFloat()) pointerX else width / 2f
        val y = if (pointerY in 0f..height.toFloat()) pointerY else height / 2f
        // Content follows the finger: scrolling down (negative delta) swipes up.
        val dy = swipeDistance(deltaY, height) * if (deltaY < 0) -1 else 1
        val dx = swipeDistance(deltaX, width) * if (deltaX < 0) -1 else 1
        val endX = (x + dx).coerceIn(EDGE_INSET, width - EDGE_INSET)
        val endY = (y + dy).coerceIn(EDGE_INSET, height - EDGE_INSET)
        val path = Path().apply {
            moveTo(x, y)
            lineTo(endX, endY)
        }
        stroke(path, SCROLL_MS, done)
    }

    /** A wheel notch moves a fixed share of the screen, capped so one call stays one swipe. */
    private fun swipeDistance(delta: Int, extent: Int): Float {
        if (delta == 0) return 0f
        val notches = max(1f, abs(delta) / WHEEL_NOTCH)
        return min(notches * NOTCH_SHARE, MAX_SWIPE_SHARE) * extent
    }

    private fun stroke(path: Path, durationMs: Long, done: (Result<Unit>) -> Unit) {
        val gesture = GestureDescription.Builder()
            .addStroke(GestureDescription.StrokeDescription(path, 0, durationMs.coerceIn(1, MAX_GESTURE_MS)))
            .build()
        val sent = service.dispatchGesture(
            gesture,
            object : AccessibilityService.GestureResultCallback() {
                override fun onCompleted(gestureDescription: GestureDescription?) = done(Result.success(Unit))
                override fun onCancelled(gestureDescription: GestureDescription?) =
                    done(Result.failure(IllegalStateException("The gesture was interrupted, most likely by a touch on the screen.")))
            },
            null,
        )
        if (!sent) done(Result.failure(IllegalStateException("Android refused the gesture.")))
    }

    private companion object {
        const val TAP_MS = 60L
        const val LONG_PRESS_FACTOR = 2
        const val MIN_DRAG_MS = 100L
        const val SCROLL_MS = 300L
        val MAX_GESTURE_MS = GestureDescription.getMaxGestureDuration()
        const val WHEEL_NOTCH = 120f
        const val NOTCH_SHARE = 0.2f
        const val MAX_SWIPE_SHARE = 0.6f
        const val EDGE_INSET = 4f
    }
}
