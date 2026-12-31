package com.neoagent.flutter_app.widgets

import android.content.Context
import androidx.work.Constraints
import androidx.work.CoroutineWorker
import androidx.work.ExistingWorkPolicy
import androidx.work.NetworkType
import androidx.work.OneTimeWorkRequestBuilder
import androidx.work.WorkManager
import androidx.work.WorkerParameters
import com.neoagent.flutter_app.net.BackendHttp
import org.json.JSONException
import org.json.JSONObject
import java.io.IOException
import java.net.HttpURLConnection
import java.net.URLEncoder
import java.util.concurrent.TimeUnit

/**
 * Keeps the widgets current while the app is closed: a worker asks the server
 * for the agent's mood, and the answer says when to ask again.
 */
internal object HomeWidgetRefresh {
    private const val WORK = "neoagent_widget_mood"

    /** How soon after the app left the screen the server is asked first. */
    private const val FIRST_SECONDS = 60L

    /** Ends by itself once no widget is placed or the app is signed out. */
    fun schedule(
        context: Context,
        afterSeconds: Long = FIRST_SECONDS,
        policy: ExistingWorkPolicy = ExistingWorkPolicy.REPLACE,
    ) {
        if (HomeWidgetStore.session(context) == null || HomeWidgets.placed(context).isEmpty()) return
        WorkManager.getInstance(context).enqueueUniqueWork(
            WORK,
            policy,
            OneTimeWorkRequestBuilder<HomeWidgetWorker>()
                .setInitialDelay(afterSeconds, TimeUnit.SECONDS)
                .setConstraints(Constraints.Builder().setRequiredNetworkType(NetworkType.CONNECTED).build())
                .build(),
        )
    }
}

class HomeWidgetWorker(context: Context, params: WorkerParameters) : CoroutineWorker(context, params) {
    private class Answer(val mood: String, val refreshSeconds: Long)

    override suspend fun doWork(): Result {
        val answer = if (HomeWidgetStore.live) null else ask()
        // The app was left meanwhile and has scheduled its own look.
        if (isStopped) return Result.success()
        if (answer != null) {
            HomeWidgetStore.refresh(applicationContext, answer.mood)
            HomeWidgets.redraw(applicationContext)
        }
        HomeWidgetRefresh.schedule(
            applicationContext,
            afterSeconds = answer?.refreshSeconds ?: UNANSWERED_SECONDS,
            policy = ExistingWorkPolicy.APPEND_OR_REPLACE,
        )
        return Result.success()
    }

    private fun ask(): Answer? {
        val session = HomeWidgetStore.session(applicationContext) ?: return null
        val agent = URLEncoder.encode(session.agentId, "UTF-8")
        return try {
            val response = BackendHttp.request("GET", session.backendUrl, "/api/agents/mood?agentId=$agent", session.cookie)
            when (response.code) {
                HttpURLConnection.HTTP_OK -> JSONObject(response.body).run { Answer(getString("mood"), getLong("refreshSeconds")) }
                HttpURLConnection.HTTP_UNAUTHORIZED -> {
                    HomeWidgetStore.signOut(applicationContext)
                    Answer(MascotFace.ASLEEP.name, UNANSWERED_SECONDS)
                }
                else -> null
            }
        } catch (_: IOException) {
            null
        } catch (_: JSONException) {
            null // A Wi-Fi sign-in page, say.
        }
    }

    private companion object {
        /** When to look again without an answer. */
        const val UNANSWERED_SECONDS = 15 * 60L
    }
}
