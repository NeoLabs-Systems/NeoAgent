package com.neoagent.flutter_app.computer

import android.accessibilityservice.AccessibilityService
import android.graphics.Bitmap
import android.os.Build
import android.os.SystemClock
import android.view.Display
import androidx.annotation.RequiresApi
import java.io.ByteArrayOutputStream
import java.util.concurrent.Executor
import java.util.concurrent.Executors

/** One captured screen: JPEG bytes and the size the agent's coordinates use. */
internal class Frame(val jpeg: ByteArray, val width: Int, val height: Int)

/**
 * Screenshots through the accessibility service: no screen-recording prompt
 * per session, so the agent can look while the user is away. Android allows
 * one capture per [MIN_INTERVAL_MS]; a request inside that window waits for it
 * instead of failing. [done] runs on a background thread.
 */
internal class ScreenFrames(private val service: AccessibilityService) {

    /** Decoding and JPEG encoding stay off the main thread, where gestures run. */
    private val encoder: Executor = Executors.newSingleThreadExecutor()
    private var lastCaptureAt = 0L

    fun capture(quality: Int, done: (Result<Frame>) -> Unit) {
        if (Build.VERSION.SDK_INT < Build.VERSION_CODES.R) {
            done(Result.failure(IllegalStateException("Screenshots need Android 11 or newer.")))
            return
        }
        val wait = lastCaptureAt + MIN_INTERVAL_MS - SystemClock.uptimeMillis()
        if (wait > 0) {
            service.mainLooperHandler().postDelayed({ captureNow(quality, done, retried = false) }, wait)
        } else {
            captureNow(quality, done, retried = false)
        }
    }

    @RequiresApi(Build.VERSION_CODES.R)
    private fun captureNow(quality: Int, done: (Result<Frame>) -> Unit, retried: Boolean) {
        lastCaptureAt = SystemClock.uptimeMillis()
        service.takeScreenshot(
            Display.DEFAULT_DISPLAY,
            encoder,
            object : AccessibilityService.TakeScreenshotCallback {
                override fun onSuccess(result: AccessibilityService.ScreenshotResult) {
                    val buffer = result.hardwareBuffer
                    try {
                        val hardware = Bitmap.wrapHardwareBuffer(buffer, result.colorSpace)
                            ?: return done(Result.failure(IllegalStateException("The screenshot could not be read.")))
                        val bitmap = hardware.copy(Bitmap.Config.ARGB_8888, false)
                        hardware.recycle()
                        val out = ByteArrayOutputStream()
                        bitmap.compress(Bitmap.CompressFormat.JPEG, quality.coerceIn(30, 95), out)
                        done(Result.success(Frame(out.toByteArray(), bitmap.width, bitmap.height)))
                        bitmap.recycle()
                    } finally {
                        buffer.close()
                    }
                }

                override fun onFailure(errorCode: Int) {
                    if (errorCode == AccessibilityService.ERROR_TAKE_SCREENSHOT_INTERVAL_TIME_SHORT && !retried) {
                        service.mainLooperHandler().postDelayed({ captureNow(quality, done, retried = true) }, MIN_INTERVAL_MS)
                        return
                    }
                    done(Result.failure(IllegalStateException(describe(errorCode))))
                }
            },
        )
    }

    private fun describe(errorCode: Int): String = when (errorCode) {
        AccessibilityService.ERROR_TAKE_SCREENSHOT_SECURE_WINDOW -> "The app on screen blocks screenshots."
        AccessibilityService.ERROR_TAKE_SCREENSHOT_NO_ACCESSIBILITY_ACCESS -> "NeoAgent lost its accessibility access."
        AccessibilityService.ERROR_TAKE_SCREENSHOT_INTERVAL_TIME_SHORT -> "Screenshots were requested too quickly."
        else -> "The screenshot failed (error $errorCode)."
    }

    companion object {
        /** Android's minimum time between accessibility screenshots. */
        const val MIN_INTERVAL_MS = 334L

        val supported: Boolean get() = Build.VERSION.SDK_INT >= Build.VERSION_CODES.R

        /** The fastest live view the screenshot limit allows. */
        val maxFps: Int get() = (1000 / MIN_INTERVAL_MS).toInt().coerceAtLeast(1)
    }
}
