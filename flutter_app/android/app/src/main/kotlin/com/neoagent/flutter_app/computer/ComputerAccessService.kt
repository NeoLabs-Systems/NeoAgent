package com.neoagent.flutter_app.computer

import android.accessibilityservice.AccessibilityService
import android.view.accessibility.AccessibilityEvent

/**
 * The phone side of "this device as a computer": while the user has it turned
 * on in Accessibility settings, the agent can see the screen and act on it.
 *
 * The service itself stays thin. The companion connection, permissions and
 * everything the server sees live in the shared Dart companion; this class only
 * lends it what Android reserves for accessibility services (gestures, the
 * window tree, screenshots, an on-screen indicator) through [ComputerBridge].
 */
class ComputerAccessService : AccessibilityService() {

    internal lateinit var frames: ScreenFrames
        private set
    internal lateinit var gestures: Gestures
        private set
    internal lateinit var presence: AgentPresence
        private set

    override fun onServiceConnected() {
        super.onServiceConnected()
        frames = ScreenFrames(this)
        gestures = Gestures(this)
        presence = AgentPresence(this)
        current = this
        ComputerBridge.onServiceChanged()
    }

    override fun onAccessibilityEvent(event: AccessibilityEvent?) = Unit

    override fun onInterrupt() = Unit

    override fun onUnbind(intent: android.content.Intent?): Boolean {
        release()
        return super.onUnbind(intent)
    }

    override fun onDestroy() {
        release()
        super.onDestroy()
    }

    private fun release() {
        if (current === this) {
            current = null
            if (::presence.isInitialized) presence.hide()
            ComputerBridge.onServiceChanged()
        }
    }

    companion object {
        /** The running service, or null while it is turned off. */
        @Volatile
        var current: ComputerAccessService? = null
            private set
    }
}
