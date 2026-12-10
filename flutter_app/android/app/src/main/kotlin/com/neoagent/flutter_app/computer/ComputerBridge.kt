package com.neoagent.flutter_app.computer

import android.app.KeyguardManager
import android.content.ComponentName
import android.content.Context
import android.content.Intent
import android.hardware.display.DisplayManager
import android.os.Build
import android.provider.Settings
import android.util.DisplayMetrics
import android.util.Log
import android.view.Display
import io.flutter.plugin.common.BinaryMessenger
import io.flutter.plugin.common.MethodCall
import io.flutter.plugin.common.MethodChannel

/**
 * The Android side of the desktop companion's native channel. The Dart
 * companion talks to this exactly as it talks to the macOS and Windows
 * runners (same channel, same method names, same result shapes), so the
 * connection, permissions, pausing and live view are shared code; only what
 * the phone does with each call lives here.
 */
object ComputerBridge {

    private const val CHANNEL = "neoagent/desktop_companion_native"
    private const val TAG = "NeoComputer"
    private const val DISPLAY_ID = "primary"

    private var channel: MethodChannel? = null
    private lateinit var appContext: Context

    fun register(messenger: BinaryMessenger, context: Context) {
        appContext = context.applicationContext
        channel = MethodChannel(messenger, CHANNEL).also { it.setMethodCallHandler(::handle) }
    }

    /** Tells Dart the service was turned on or off, so status and the UI follow at once. */
    internal fun onServiceChanged() {
        val target = channel ?: return
        appContext.mainLooperHandler().post { target.invokeMethod("serviceChanged", serviceEnabled()) }
    }

    /** The Pause button on the phone's own indicator. */
    internal fun requestPause() {
        val target = channel ?: run {
            Log.w(TAG, "Pause pressed before the app connected")
            return
        }
        appContext.mainLooperHandler().post {
            target.invokeMethod("pauseRequested", null, object : MethodChannel.Result {
                override fun success(result: Any?) = Unit
                override fun error(code: String, message: String?, details: Any?) {
                    Log.w(TAG, "Pause was not delivered: $code $message")
                }
                override fun notImplemented() {
                    Log.w(TAG, "Pause was not delivered: the app is not listening")
                }
            })
        }
    }

    private fun handle(call: MethodCall, result: MethodChannel.Result) {
        val reply = Reply(result)
        try {
            when (call.method) {
                "getStatus" -> reply.ok(status())
                "listDisplays" -> reply.ok(listOf(display()))
                "openAccessibilitySettings" -> reply.ok(openSettings())
                "listApps" -> reply.ok(Apps.list(appContext))
                "launchApp" -> {
                    ComputerAccessService.current?.presence?.touch()
                    reply.ok(Apps.launch(appContext, call.argument<String>("app").orEmpty()))
                }
                "openUri" -> {
                    ComputerAccessService.current?.presence?.touch()
                    reply.ok(Apps.openUri(appContext, call.argument<String>("uri").orEmpty()))
                }
                else -> withService(call, reply)
            }
        } catch (error: Throwable) {
            reply.fail(error)
        }
    }

    /** Everything that acts on the screen needs the accessibility service running. */
    private fun withService(call: MethodCall, reply: Reply) {
        val service = ComputerAccessService.current ?: return reply.fail(
            IllegalStateException("Phone control is off. Turn on NeoAgent in Settings › Accessibility."),
            code = "accessibility_required",
        )
        when (call.method) {
            "captureFrame" -> service.frames.capture(call.argument<Int>("quality") ?: JPEG_QUALITY) { frame ->
                frame.fold(
                    onSuccess = {
                        reply.ok(
                            mapOf(
                                "bytes" to it.jpeg,
                                "mimeType" to "image/jpeg",
                                "width" to it.width,
                                "height" to it.height,
                                "displayId" to DISPLAY_ID,
                                "displays" to listOf(display()),
                            ),
                        )
                    },
                    onFailure = { reply.fail(it, code = "capture_failed") },
                )
            }
            "click" -> {
                service.presence.touch()
                service.gestures.click(call.float("x"), call.float("y"), call.argument<String>("button") ?: "left", reply::done)
            }
            "mouseMove" -> {
                service.gestures.moveTo(call.float("x"), call.float("y"))
                reply.ok(null)
            }
            "drag" -> {
                service.presence.touch()
                service.gestures.drag(
                    call.float("x1"), call.float("y1"), call.float("x2"), call.float("y2"),
                    (call.argument<Number>("durationMs") ?: 280).toLong(),
                    reply::done,
                )
            }
            "scroll" -> {
                service.presence.touch()
                val size = display()
                service.gestures.scroll(
                    (call.argument<Number>("deltaX") ?: 0).toInt(),
                    (call.argument<Number>("deltaY") ?: 0).toInt(),
                    size["width"] as Int,
                    size["height"] as Int,
                    reply::done,
                )
            }
            "typeText" -> {
                service.presence.touch()
                TextInput(service).type(call.argument<String>("text").orEmpty(), call.argument<Boolean>("pressEnter") == true)
                reply.ok(null)
            }
            "pressKey" -> {
                service.presence.touch()
                TextInput(service).press(call.argument<String>("key").orEmpty())
                reply.ok(null)
            }
            "getTree" -> reply.ok(UiTree.snapshot(service))
            else -> reply.notImplemented()
        }
    }

    private fun status(): Map<String, Any?> {
        val enabled = serviceEnabled()
        val screenshots = Build.VERSION.SDK_INT >= Build.VERSION_CODES.R
        val service = ComputerAccessService.current
        val keyguard = appContext.getSystemService(Context.KEYGUARD_SERVICE) as KeyguardManager
        return buildMap {
            put(
                "permissions",
                mapOf(
                    "screenCapture" to when {
                        !screenshots -> "unsupported"
                        enabled -> "available"
                        else -> "required"
                    },
                    "inputControl" to if (enabled) "available" else "required",
                    "accessibility" to if (enabled) "available" else "required",
                ),
            )
            put("displays", listOf(display()))
            put("activeDisplayId", DISPLAY_ID)
            put("sessionLocked", keyguard.isKeyguardLocked)
            put("deviceName", deviceName())
            put("keys", TextInput.supportedKeys)
            put("maxFps", ScreenFrames.maxFps)
            service?.rootInActiveWindow?.let { root ->
                root.packageName?.toString()?.let { put("frontmostApp", it) }
                root.recycleCompat()
            }
        }
    }

    /** The phone's one screen, in the pixel space screenshots and gestures share. */
    private fun display(): Map<String, Any?> {
        val manager = appContext.getSystemService(Context.DISPLAY_SERVICE) as DisplayManager
        val display = manager.getDisplay(Display.DEFAULT_DISPLAY)
        val metrics = DisplayMetrics()
        @Suppress("DEPRECATION")
        display.getRealMetrics(metrics)
        return mapOf(
            "id" to DISPLAY_ID,
            "label" to deviceName(),
            "x" to 0,
            "y" to 0,
            "width" to metrics.widthPixels,
            "height" to metrics.heightPixels,
            "scaleFactor" to metrics.density,
            "primary" to true,
        )
    }

    private fun deviceName(): String =
        Settings.Global.getString(appContext.contentResolver, Settings.Global.DEVICE_NAME)?.takeIf { it.isNotBlank() }
            ?: listOf(Build.MANUFACTURER.replaceFirstChar { it.uppercase() }, Build.MODEL)
                .distinct().joinToString(" ").trim()

    /** Whether the user has the service turned on, even before Android has bound it. */
    private fun serviceEnabled(): Boolean {
        if (ComputerAccessService.current != null) return true
        val component = ComponentName(appContext, ComputerAccessService::class.java)
        val enabled = Settings.Secure.getString(
            appContext.contentResolver,
            Settings.Secure.ENABLED_ACCESSIBILITY_SERVICES,
        ).orEmpty()
        return enabled.split(':').any { ComponentName.unflattenFromString(it) == component }
    }

    /** Opens the service's own page in Accessibility settings where Android allows it. */
    private fun openSettings(): Boolean {
        val component = ComponentName(appContext, ComputerAccessService::class.java).flattenToString()
        val detail = Intent("android.settings.ACCESSIBILITY_DETAILS_SETTINGS")
            .putExtra(Intent.EXTRA_COMPONENT_NAME, component)
            .addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
        val fallback = Intent(Settings.ACTION_ACCESSIBILITY_SETTINGS).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
        return runCatching { appContext.startActivity(detail) }.isSuccess ||
            runCatching { appContext.startActivity(fallback) }.isSuccess
    }

    private fun MethodCall.float(key: String): Float =
        (argument<Number>(key) ?: throw IllegalArgumentException("$key is required.")).toFloat()

    private const val JPEG_QUALITY = 70

    /** Results may come from gesture and screenshot callbacks; Flutter wants them on the main thread, once. */
    private class Reply(private val result: MethodChannel.Result) {
        private var sent = false
        private val main = android.os.Handler(android.os.Looper.getMainLooper())

        fun ok(value: Any?) = send { result.success(value) }
        fun done(outcome: Result<Unit>) = outcome.fold(onSuccess = { ok(null) }, onFailure = { fail(it) })
        fun notImplemented() = send { result.notImplemented() }
        fun fail(error: Throwable, code: String = "android_error") =
            send { result.error(code, error.message ?: error.toString(), null) }

        private fun send(block: () -> Unit) {
            main.post {
                if (!sent) {
                    sent = true
                    block()
                }
            }
        }
    }
}
