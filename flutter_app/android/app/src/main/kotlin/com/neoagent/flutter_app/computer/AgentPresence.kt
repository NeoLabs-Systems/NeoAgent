package com.neoagent.flutter_app.computer

import android.accessibilityservice.AccessibilityService
import android.content.Context
import android.graphics.Color
import android.graphics.PixelFormat
import android.graphics.drawable.GradientDrawable
import android.view.Gravity
import android.view.View
import android.view.WindowManager
import android.widget.ImageView
import android.widget.LinearLayout
import android.widget.TextView
import com.neoagent.flutter_app.R

/**
 * What the person holding the phone sees while the agent acts: a thin glow
 * around the screen (it never takes touches) and a compact chip in the status
 * bar with the mascot and a Pause button, where Android shows its own call
 * and recording chips, so it covers no app content. It appears with the
 * agent's first action and goes once the agent has been idle for [IDLE_MS],
 * the same cue the desktop app gives with its activity glow.
 */
internal class AgentPresence(private val service: AccessibilityService) {

    private val windows = service.getSystemService(Context.WINDOW_SERVICE) as WindowManager
    private val handler = service.mainLooperHandler()
    private val hideRunnable = Runnable { hide() }
    private var edge: View? = null
    private var pill: View? = null

    /** Shows the indicator, or keeps it up, after an agent action. */
    fun touch() {
        handler.post {
            if (edge == null) show()
            handler.removeCallbacks(hideRunnable)
            handler.postDelayed(hideRunnable, IDLE_MS)
        }
    }

    fun hide() {
        handler.removeCallbacks(hideRunnable)
        handler.post {
            edge?.let { runCatching { windows.removeView(it) } }
            pill?.let { runCatching { windows.removeView(it) } }
            edge = null
            pill = null
        }
    }

    private fun show() {
        val accent = service.getColor(R.color.neoagent_widget_accent)
        val density = service.resources.displayMetrics.density
        val edgeView = View(service).apply {
            background = GradientDrawable().apply {
                setColor(Color.TRANSPARENT)
                setStroke((EDGE_DP * density).toInt(), accent)
            }
        }
        val edgeParams = overlayParams(
            WindowManager.LayoutParams.MATCH_PARENT,
            WindowManager.LayoutParams.MATCH_PARENT,
            touchable = false,
        )
        val pillView = buildPill(accent, density)
        val pillParams = overlayParams(
            WindowManager.LayoutParams.WRAP_CONTENT,
            WindowManager.LayoutParams.WRAP_CONTENT,
            touchable = true,
        ).apply {
            gravity = Gravity.TOP or Gravity.START
            x = (CHIP_INSET_DP * density).toInt()
            y = ((statusBarHeight() - CHIP_HEIGHT_DP * density) / 2).toInt().coerceAtLeast(0)
        }
        runCatching {
            windows.addView(edgeView, edgeParams)
            edge = edgeView
            windows.addView(pillView, pillParams)
            pill = pillView
        }
    }

    /** Mascot and a Pause button; the whole chip is the button, so it is easy to hit. */
    private fun buildPill(accent: Int, density: Float): View {
        val pad = (8 * density).toInt()
        return LinearLayout(service).apply {
            orientation = LinearLayout.HORIZONTAL
            gravity = Gravity.CENTER_VERTICAL
            minimumHeight = (CHIP_HEIGHT_DP * density).toInt()
            setPadding(pad / 2, 0, pad, 0)
            background = GradientDrawable().apply {
                cornerRadius = 100 * density
                setColor(service.getColor(R.color.neoagent_widget_surface_top))
                setStroke((1 * density).toInt(), accent)
            }
            contentDescription = service.getString(R.string.neoagent_computer_presence)
            isClickable = true
            setOnClickListener {
                hide()
                ComputerBridge.requestPause()
            }
            addView(ImageView(service).apply {
                setImageResource(R.drawable.neoagent_face_working)
                layoutParams = LinearLayout.LayoutParams((18 * density).toInt(), (18 * density).toInt())
            })
            addView(TextView(service).apply {
                text = service.getString(R.string.neoagent_computer_pause)
                setTextColor(accent)
                textSize = 12f
                setTypeface(typeface, android.graphics.Typeface.BOLD)
                setPadding(pad / 2, 0, 0, 0)
            })
        }
    }

    private fun statusBarHeight(): Int {
        val id = service.resources.getIdentifier("status_bar_height", "dimen", "android")
        return if (id > 0) service.resources.getDimensionPixelSize(id) else 0
    }

    private fun overlayParams(width: Int, height: Int, touchable: Boolean) = WindowManager.LayoutParams(
        width,
        height,
        WindowManager.LayoutParams.TYPE_ACCESSIBILITY_OVERLAY,
        WindowManager.LayoutParams.FLAG_NOT_FOCUSABLE or
            WindowManager.LayoutParams.FLAG_LAYOUT_IN_SCREEN or
            (if (touchable) 0 else WindowManager.LayoutParams.FLAG_NOT_TOUCHABLE),
        PixelFormat.TRANSLUCENT,
    )

    private companion object {
        const val IDLE_MS = 6_000L
        const val EDGE_DP = 3
        const val CHIP_INSET_DP = 8
        const val CHIP_HEIGHT_DP = 24
    }
}
