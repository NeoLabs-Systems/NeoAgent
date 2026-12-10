package com.neoagent.flutter_app.computer

import android.content.ActivityNotFoundException
import android.content.Context
import android.content.Intent
import android.content.pm.PackageManager
import android.net.Uri

/**
 * Opening apps and links on the phone. An app can be named by its package
 * ("com.android.chrome") or by the label on the home screen ("Chrome"); the
 * label match is case-insensitive and prefers an exact name over a prefix.
 */
internal object Apps {

    fun launch(context: Context, app: String): Map<String, Any?> {
        val query = app.trim()
        require(query.isNotEmpty()) { "Name the app to open." }
        val target = resolve(context, query) ?: throw IllegalArgumentException(
            "No installed app matches \"$query\". Use the name shown on the home screen or the package name.",
        )
        val intent = context.packageManager.getLaunchIntentForPackage(target.packageName)
            ?: throw IllegalStateException("${target.label} cannot be opened directly.")
        intent.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK or Intent.FLAG_ACTIVITY_RESET_TASK_IF_NEEDED)
        context.startActivity(intent)
        return mapOf("success" to true, "app" to target.label, "package" to target.packageName)
    }

    fun openUri(context: Context, uri: String): Map<String, Any?> {
        val parsed = Uri.parse(uri.trim())
        require(!parsed.scheme.isNullOrBlank()) { "Give a full link, such as https://example.com." }
        val intent = Intent(Intent.ACTION_VIEW, parsed).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
        try {
            context.startActivity(intent)
        } catch (_: ActivityNotFoundException) {
            throw IllegalStateException("No app on this phone opens ${parsed.scheme} links.")
        }
        return mapOf("success" to true, "url" to parsed.toString())
    }

    /** Apps with a launcher entry, for the agent to choose from. */
    fun list(context: Context): List<Map<String, Any?>> = launchable(context)
        .sortedBy { it.label.lowercase() }
        .map { mapOf("label" to it.label, "package" to it.packageName) }

    private data class Launchable(val label: String, val packageName: String)

    private fun launchable(context: Context): List<Launchable> {
        val pm = context.packageManager
        val intent = Intent(Intent.ACTION_MAIN).addCategory(Intent.CATEGORY_LAUNCHER)
        @Suppress("DEPRECATION")
        return pm.queryIntentActivities(intent, PackageManager.MATCH_ALL)
            .map { Launchable(it.loadLabel(pm).toString(), it.activityInfo.packageName) }
            .distinctBy { it.packageName }
    }

    private fun resolve(context: Context, query: String): Launchable? {
        val apps = launchable(context)
        apps.firstOrNull { it.packageName.equals(query, ignoreCase = true) }?.let { return it }
        apps.firstOrNull { it.label.equals(query, ignoreCase = true) }?.let { return it }
        return apps.filter { it.label.startsWith(query, ignoreCase = true) }.minByOrNull { it.label.length }
            ?: apps.filter { it.label.contains(query, ignoreCase = true) }.minByOrNull { it.label.length }
    }
}
