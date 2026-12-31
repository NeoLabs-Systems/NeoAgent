package com.neoagent.flutter_app.widgets

import android.appwidget.AppWidgetManager
import android.appwidget.AppWidgetProvider
import android.content.Context
import android.os.Bundle
import android.util.SizeF
import android.widget.RemoteViews

/**
 * A home-screen widget. A new one is a subclass that draws itself, declared as
 * a receiver in the manifest; it is found, kept current and resized from there.
 */
abstract class HomeWidgetProvider : AppWidgetProvider() {
    /**
     * [bounds] is the smallest size the widget takes in either orientation, in
     * dp, or null until the launcher reports one.
     */
    internal abstract fun render(context: Context, face: MascotFace, bounds: SizeF?): RemoteViews

    override fun onUpdate(context: Context, manager: AppWidgetManager, ids: IntArray) {
        val face = HomeWidgetStore.face(context)
        for (id in ids) {
            manager.updateAppWidget(id, render(context, face, bounds(manager.getAppWidgetOptions(id))))
        }
    }

    override fun onAppWidgetOptionsChanged(
        context: Context,
        manager: AppWidgetManager,
        id: Int,
        newOptions: Bundle,
    ) = onUpdate(context, manager, intArrayOf(id))

    override fun onEnabled(context: Context) = HomeWidgetRefresh.schedule(context, afterSeconds = 0)

    private fun bounds(options: Bundle): SizeF? {
        val width = options.getInt(AppWidgetManager.OPTION_APPWIDGET_MIN_WIDTH)
        val height = options.getInt(AppWidgetManager.OPTION_APPWIDGET_MIN_HEIGHT)
        return if (width > 0 && height > 0) SizeF(width.toFloat(), height.toFloat()) else null
    }
}
