package com.neoagent.flutter_app.widgets

import android.app.PendingIntent
import android.content.Context
import android.content.Intent
import android.os.Build
import android.util.SizeF
import android.util.TypedValue
import android.widget.RemoteViews
import androidx.annotation.RequiresApi
import com.neoagent.flutter_app.MainActivity
import com.neoagent.flutter_app.R
import java.util.UUID

/** One tap into a voice call: the mascot with a call badge, at any size. */
class CallWidgetProvider : HomeWidgetProvider() {
    override fun render(context: Context, face: MascotFace, bounds: SizeF?) =
        RemoteViews(context.packageName, R.layout.neoagent_widget_call).apply {
            setOnClickPendingIntent(android.R.id.background, startCall(context))
            showFace(context, R.id.neoagent_widget_face, face)
            val side = fitMascot(context, R.id.neoagent_widget_mascot, bounds)
            if (side != null && Build.VERSION.SDK_INT >= Build.VERSION_CODES.S) fitBadge(context, side)
        }

    @RequiresApi(Build.VERSION_CODES.S)
    private fun RemoteViews.fitBadge(context: Context, mascotSide: Float) {
        val badge = (mascotSide * 0.3f).coerceIn(20f, 40f)
        val padding = (badge * 0.24f * context.resources.displayMetrics.density).toInt()
        setViewLayoutWidth(R.id.neoagent_widget_call_badge, badge, TypedValue.COMPLEX_UNIT_DIP)
        setViewLayoutHeight(R.id.neoagent_widget_call_badge, badge, TypedValue.COMPLEX_UNIT_DIP)
        setViewPadding(R.id.neoagent_widget_call_badge, padding, padding, padding, padding)
    }

    companion object {
        private const val ACTION_START_CALL = "com.neoagent.flutter_app.action.START_CALL"
        private const val EXTRA_CALL_TOKEN = "com.neoagent.flutter_app.extra.CALL_TOKEN"
        private const val PREFS_NAME = "neoagent_home_widget_call"
        private const val KEY_CALL_TOKEN = "token"

        /** Any app can open MainActivity, so a call needs the token only this widget holds. */
        fun isStartCall(context: Context, intent: Intent): Boolean =
            intent.action == ACTION_START_CALL &&
                intent.getStringExtra(EXTRA_CALL_TOKEN) == callToken(context)

        private fun startCall(context: Context): PendingIntent =
            PendingIntent.getActivity(
                context,
                0,
                Intent(context, MainActivity::class.java)
                    .setAction(ACTION_START_CALL)
                    .putExtra(EXTRA_CALL_TOKEN, callToken(context))
                    .addFlags(Intent.FLAG_ACTIVITY_NEW_TASK or Intent.FLAG_ACTIVITY_SINGLE_TOP),
                PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE,
            )

        private fun callToken(context: Context): String {
            val prefs = context.getSharedPreferences(PREFS_NAME, Context.MODE_PRIVATE)
            return prefs.getString(KEY_CALL_TOKEN, null)
                ?: UUID.randomUUID().toString().also { prefs.edit().putString(KEY_CALL_TOKEN, it).apply() }
        }
    }
}
