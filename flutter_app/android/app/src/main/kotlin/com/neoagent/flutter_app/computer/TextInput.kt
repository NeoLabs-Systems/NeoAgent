package com.neoagent.flutter_app.computer

import android.accessibilityservice.AccessibilityService
import android.os.Build
import android.os.Bundle
import android.view.accessibility.AccessibilityNodeInfo

/**
 * Typing and keys. Text goes into the focused field at its cursor (Android
 * has no key events for an accessibility service). Keys are the phone's own
 * buttons plus the few editing keys a text field understands.
 */
internal class TextInput(private val service: AccessibilityService) {

    fun type(text: String, pressEnter: Boolean) {
        val field = focusedField()
            ?: throw IllegalStateException("No text field is focused. Tap the field first, then type.")
        try {
            if (text.isNotEmpty()) {
                val current = currentText(field)
                val start = field.textSelectionStart.takeIf { it in 0..current.length } ?: current.length
                val end = field.textSelectionEnd.takeIf { it in start..current.length } ?: start
                val updated = current.substring(0, start) + text + current.substring(end)
                setText(field, updated, cursor = start + text.length)
            }
            if (pressEnter) enter(field)
        } finally {
            field.recycleCompat()
        }
    }

    fun press(key: String) {
        val normalized = key.trim().lowercase().replace('-', '_').replace(' ', '_')
        GLOBAL_KEYS[normalized]?.let { action ->
            if (!service.performGlobalAction(action)) throw IllegalStateException("Android refused the $key key.")
            return
        }
        val field = focusedField() ?: throw IllegalStateException(
            "\"$key\" only works in a focused text field here. Keys this phone has: ${supportedKeys.joinToString()}.",
        )
        try {
            when (normalized) {
                in ENTER_KEYS -> enter(field)
                in BACKSPACE_KEYS -> deleteBeforeCursor(field)
                else -> throw IllegalStateException("This phone has no \"$key\" key. Keys: ${supportedKeys.joinToString()}.")
            }
        } finally {
            field.recycleCompat()
        }
    }

    private fun focusedField(): AccessibilityNodeInfo? {
        val node = service.findFocus(AccessibilityNodeInfo.FOCUS_INPUT) ?: return null
        if (node.isEditable) return node
        node.recycleCompat()
        return null
    }

    /** A field that shows its hint is empty. */
    private fun currentText(field: AccessibilityNodeInfo): String =
        if (field.isShowingHintText) "" else field.text?.toString().orEmpty()

    private fun setText(field: AccessibilityNodeInfo, value: String, cursor: Int) {
        val args = Bundle().apply {
            putCharSequence(AccessibilityNodeInfo.ACTION_ARGUMENT_SET_TEXT_CHARSEQUENCE, value)
        }
        if (!field.performAction(AccessibilityNodeInfo.ACTION_SET_TEXT, args)) {
            throw IllegalStateException("The focused field does not accept text.")
        }
        val selection = Bundle().apply {
            putInt(AccessibilityNodeInfo.ACTION_ARGUMENT_SELECTION_START_INT, cursor)
            putInt(AccessibilityNodeInfo.ACTION_ARGUMENT_SELECTION_END_INT, cursor)
        }
        field.performAction(AccessibilityNodeInfo.ACTION_SET_SELECTION, selection)
    }

    private fun deleteBeforeCursor(field: AccessibilityNodeInfo) {
        val current = currentText(field)
        val start = field.textSelectionStart.takeIf { it in 0..current.length } ?: current.length
        val end = field.textSelectionEnd.takeIf { it in start..current.length } ?: start
        if (start == end && start == 0) return
        val from = if (start == end) current.offsetByCodePoints(start, -1) else start
        setText(field, current.substring(0, from) + current.substring(end), cursor = from)
    }

    private fun enter(field: AccessibilityNodeInfo) {
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.R &&
            field.performAction(AccessibilityNodeInfo.AccessibilityAction.ACTION_IME_ENTER.id)
        ) {
            return
        }
        throw IllegalStateException("This field has no Enter action. Tap the app's send or search button instead.")
    }

    companion object {
        private val GLOBAL_KEYS: Map<String, Int> = buildMap {
            put("back", AccessibilityService.GLOBAL_ACTION_BACK)
            put("escape", AccessibilityService.GLOBAL_ACTION_BACK)
            put("esc", AccessibilityService.GLOBAL_ACTION_BACK)
            put("home", AccessibilityService.GLOBAL_ACTION_HOME)
            put("recents", AccessibilityService.GLOBAL_ACTION_RECENTS)
            put("app_switch", AccessibilityService.GLOBAL_ACTION_RECENTS)
            put("overview", AccessibilityService.GLOBAL_ACTION_RECENTS)
            put("notifications", AccessibilityService.GLOBAL_ACTION_NOTIFICATIONS)
            put("quick_settings", AccessibilityService.GLOBAL_ACTION_QUICK_SETTINGS)
            put("power", AccessibilityService.GLOBAL_ACTION_POWER_DIALOG)
            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.P) {
                put("lock", AccessibilityService.GLOBAL_ACTION_LOCK_SCREEN)
            }
        }
        private val ENTER_KEYS = setOf("enter", "return", "kp_enter")
        private val BACKSPACE_KEYS = setOf("backspace", "delete", "del")

        /** The key names this phone understands, for the agent's error messages and status. */
        val supportedKeys: List<String> =
            listOf("back", "home", "recents", "notifications", "quick_settings", "power") +
                (if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.P) listOf("lock") else emptyList()) +
                listOf("enter", "backspace")
    }
}

@Suppress("DEPRECATION")
internal fun AccessibilityNodeInfo.recycleCompat() {
    if (Build.VERSION.SDK_INT < Build.VERSION_CODES.TIRAMISU) recycle()
}
