package com.neoagent.flutter_app.widgets

import android.app.Activity
import android.appwidget.AppWidgetManager
import android.content.ComponentName
import android.content.Context
import android.content.Intent
import io.flutter.plugin.common.BinaryMessenger
import io.flutter.plugin.common.MethodCall
import io.flutter.plugin.common.MethodChannel

/** Connects the app (`home_widget_bridge.dart`) with the widgets on the home screen. */
object HomeWidgets {
    fun registerChannel(messenger: BinaryMessenger, activity: Activity) {
        MethodChannel(messenger, "neoagent/home_widgets").setMethodCallHandler { call, result ->
            when (call.method) {
                "publish" -> {
                    publish(activity.applicationContext, call)
                    result.success(null)
                }
                "returnToHomeScreen" -> {
                    activity.moveTaskToBack(true)
                    result.success(null)
                }
                else -> result.notImplemented()
            }
        }
    }

    private fun publish(context: Context, call: MethodCall) {
        val live = call.argument<Boolean>("live") == true
        HomeWidgetStore.publish(
            context,
            mood = call.argument<String>("mood").orEmpty(),
            live = live,
            session = HomeWidgetSession(
                backendUrl = call.argument<String>("backendUrl").orEmpty(),
                cookie = call.argument<String>("sessionCookie").orEmpty(),
                agentId = call.argument<String>("agentId").orEmpty(),
            ),
        )
        redraw(context)
        // Android freezes the app soon after it leaves the screen; from here
        // on the widgets follow the agent through the server.
        if (!live) HomeWidgetRefresh.schedule(context)
    }

    internal fun redraw(context: Context) {
        for ((provider, ids) in placed(context)) {
            context.sendBroadcast(
                Intent(AppWidgetManager.ACTION_APPWIDGET_UPDATE)
                    .setComponent(provider)
                    .putExtra(AppWidgetManager.EXTRA_APPWIDGET_IDS, ids),
            )
        }
    }

    /** The widgets on the home screen, by provider; those the manifest declares. */
    internal fun placed(context: Context): Map<ComponentName, IntArray> {
        val manager = AppWidgetManager.getInstance(context)
        return manager.getInstalledProvidersForPackage(context.packageName, null)
            .associate { it.provider to manager.getAppWidgetIds(it.provider) }
            .filterValues { it.isNotEmpty() }
    }
}
