package com.neoagent.flutter_app.computer

import android.accessibilityservice.AccessibilityService
import android.graphics.Rect
import android.view.accessibility.AccessibilityNodeInfo

/**
 * The on-screen elements an agent can act on, flattened: every node that
 * shows text, has a description or can be tapped, typed into or scrolled,
 * with its bounds in screen pixels (the same space the clicks use). Layout
 * containers without either are skipped so the list stays short enough to
 * read in one look.
 */
internal object UiTree {

    fun snapshot(service: AccessibilityService): Map<String, Any?> {
        val nodes = ArrayList<Map<String, Any?>>()
        val windows = runCatching { service.windows }.getOrNull().orEmpty()
        val roots = windows.mapNotNull { it.root }.ifEmpty { listOfNotNull(service.rootInActiveWindow) }
        val app = service.rootInActiveWindow?.let { root ->
            root.packageName?.toString().also { root.recycleCompat() }
        }
        for (root in roots) {
            collect(root, depth = 0, nodes)
            if (nodes.size >= MAX_NODES) break
        }
        return mapOf(
            "supported" to true,
            "frontmostApp" to app,
            "truncated" to (nodes.size >= MAX_NODES),
            "nodes" to nodes,
        )
    }

    private fun collect(node: AccessibilityNodeInfo, depth: Int, out: MutableList<Map<String, Any?>>) {
        try {
            if (!node.isVisibleToUser || depth > MAX_DEPTH) return
            describe(node)?.let(out::add)
            for (index in 0 until node.childCount) {
                if (out.size >= MAX_NODES) return
                val child = node.getChild(index) ?: continue
                collect(child, depth + 1, out)
            }
        } finally {
            node.recycleCompat()
        }
    }

    private fun describe(node: AccessibilityNodeInfo): Map<String, Any?>? {
        val text = node.text?.toString()?.trim().orEmpty().take(MAX_TEXT)
        val description = node.contentDescription?.toString()?.trim().orEmpty().take(MAX_TEXT)
        val actionable = node.isClickable || node.isLongClickable || node.isEditable ||
            node.isScrollable || node.isCheckable
        if (text.isEmpty() && description.isEmpty() && !actionable) return null
        val bounds = Rect().also(node::getBoundsInScreen)
        if (bounds.isEmpty) return null
        return buildMap {
            put("role", node.className?.toString()?.substringAfterLast('.') ?: "View")
            if (text.isNotEmpty()) put("text", text)
            if (description.isNotEmpty() && description != text) put("description", description)
            node.viewIdResourceName?.substringAfter(":id/")?.let { put("id", it) }
            put("bounds", mapOf("x" to bounds.left, "y" to bounds.top, "width" to bounds.width(), "height" to bounds.height()))
            put("center", mapOf("x" to bounds.centerX(), "y" to bounds.centerY()))
            val states = buildList {
                if (node.isClickable) add("clickable")
                if (node.isLongClickable) add("longClickable")
                if (node.isEditable) add("editable")
                if (node.isScrollable) add("scrollable")
                if (node.isCheckable) add(if (node.isChecked) "checked" else "unchecked")
                if (node.isFocused) add("focused")
                if (node.isSelected) add("selected")
                if (!node.isEnabled) add("disabled")
                if (node.isPassword) add("password")
            }
            if (states.isNotEmpty()) put("states", states)
        }
    }

    private const val MAX_NODES = 400
    private const val MAX_DEPTH = 60
    private const val MAX_TEXT = 200
}
