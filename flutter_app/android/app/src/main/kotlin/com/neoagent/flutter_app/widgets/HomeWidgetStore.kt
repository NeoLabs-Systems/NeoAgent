package com.neoagent.flutter_app.widgets

import android.content.Context

/** The app's sign-in, which the widgets ask the server with while it is closed. */
internal class HomeWidgetSession(val backendUrl: String, val cookie: String, val agentId: String)

/** What the widgets go by: the agent's mood and the app's sign-in. */
internal object HomeWidgetStore {
    private const val MOOD_PREFS = "neoagent_home_widgets"
    private const val KEY_MOOD = "mood"
    private const val SESSION_PREFS = "neoagent_home_widget_session"
    private const val KEY_BACKEND_URL = "backend_url"
    private const val KEY_SESSION_COOKIE = "session_cookie"
    private const val KEY_AGENT_ID = "agent_id"

    /**
     * The app is on screen and follows the agent itself. Not stored: in a
     * fresh process there is no app that could.
     */
    @Volatile
    var live = false
        private set

    /** From the app. */
    @Synchronized
    fun publish(context: Context, mood: String, live: Boolean, session: HomeWidgetSession) {
        this.live = live
        saveMood(context, mood)
        saveSession(context, session)
    }

    /** From the server. A live app knows better than an answer that was on its way. */
    @Synchronized
    fun refresh(context: Context, mood: String) {
        if (!live) saveMood(context, mood)
    }

    /** The sign-in expired; the app stores a fresh one when it next runs. */
    fun signOut(context: Context) = saveSession(context, HomeWidgetSession("", "", ""))

    /** Asleep until the app has published once. */
    fun face(context: Context): MascotFace =
        prefs(context, MOOD_PREFS).getString(KEY_MOOD, null)?.let(MascotFace::of) ?: MascotFace.ASLEEP

    fun session(context: Context): HomeWidgetSession? {
        val prefs = prefs(context, SESSION_PREFS)
        val backendUrl = prefs.getString(KEY_BACKEND_URL, null).orEmpty()
        val cookie = prefs.getString(KEY_SESSION_COOKIE, null).orEmpty()
        if (backendUrl.isBlank() || cookie.isBlank()) return null
        return HomeWidgetSession(backendUrl, cookie, prefs.getString(KEY_AGENT_ID, null).orEmpty())
    }

    private fun saveMood(context: Context, mood: String) =
        prefs(context, MOOD_PREFS).edit().clear().putString(KEY_MOOD, mood).apply()

    private fun saveSession(context: Context, session: HomeWidgetSession) =
        prefs(context, SESSION_PREFS)
            .edit()
            .putString(KEY_BACKEND_URL, session.backendUrl.trim())
            .putString(KEY_SESSION_COOKIE, session.cookie.trim())
            .putString(KEY_AGENT_ID, session.agentId.trim())
            .apply()

    private fun prefs(context: Context, name: String) = context.getSharedPreferences(name, Context.MODE_PRIVATE)
}
