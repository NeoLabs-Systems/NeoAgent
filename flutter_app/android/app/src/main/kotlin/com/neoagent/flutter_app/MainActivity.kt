package com.neoagent.flutter_app

import android.content.Intent
import android.content.ActivityNotFoundException
import android.content.pm.PackageManager
import android.media.AudioManager
import android.net.Uri
import android.os.BatteryManager
import android.os.Build
import android.provider.Settings
import android.provider.OpenableColumns
import android.util.Log
import android.view.KeyEvent
import androidx.activity.result.ActivityResultLauncher
import androidx.core.content.FileProvider
import androidx.health.connect.client.PermissionController
import androidx.lifecycle.lifecycleScope
import com.neoagent.flutter_app.background.KeepAliveService
import com.neoagent.flutter_app.computer.ComputerBridge
import com.neoagent.flutter_app.call.CallBridge
import com.neoagent.flutter_app.devicesync.DeviceSyncChannel
import com.neoagent.flutter_app.health.HealthConnectGateway
import com.neoagent.flutter_app.health.HealthSyncScheduler
import io.flutter.embedding.android.FlutterFragmentActivity
import io.flutter.embedding.engine.FlutterEngine
import io.flutter.plugin.common.EventChannel
import android.telecom.PhoneAccount
import android.telecom.PhoneAccountHandle
import android.telecom.TelecomManager
import android.content.ComponentName
import android.os.Bundle
import android.telecom.DisconnectCause
import android.content.Context
import com.neoagent.flutter_app.telecom.NeoAgentConnectionService
import com.neoagent.flutter_app.voice.VoicePcmPlayer
import com.neoagent.flutter_app.widgets.CallWidgetProvider
import com.neoagent.flutter_app.widgets.HomeWidgets
import io.flutter.plugin.common.MethodChannel
import io.flutter.embedding.engine.FlutterEngineCache
import io.flutter.embedding.engine.dart.DartExecutor
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import java.io.File
import java.io.IOException
import java.time.Instant

class MainActivity : FlutterFragmentActivity() {

    private lateinit var healthGateway: HealthConnectGateway
    private lateinit var healthSyncScheduler: HealthSyncScheduler
    private lateinit var permissionLauncher: ActivityResultLauncher<Set<String>>
    private var pendingPermissionResult: MethodChannel.Result? = null
    private var callBridge: CallBridge? = null

    private var restoredFromSavedState = false

    companion object {
        private const val ENGINE_ID = "main"

        // Engine-scoped like the engine itself: Dart subscribes to the event
        // channels once, and a call may be playing when the activity goes.
        private var launcherButtonSink: EventChannel.EventSink? = null
        private var appLaunchEventSink: EventChannel.EventSink? = null
        private var pendingLaunchPayload: Map<String, Any?>? = null
        private val voicePlayer = VoicePcmPlayer()
    }

    // The engine, and with it the server connection calls and approvals
    // arrive on, outlives the activity: swiping the app away or Android
    // reclaiming the activity leaves it running under the background service.
    override fun getCachedEngineId(): String {
        val cache = FlutterEngineCache.getInstance()
        if (!cache.contains(ENGINE_ID)) {
            val engine = FlutterEngine(applicationContext)
            engine.dartExecutor.executeDartEntrypoint(DartExecutor.DartEntrypoint.createDefault())
            cache.put(ENGINE_ID, engine)
        }
        return ENGINE_ID
    }

    override fun onResume() {
        super.onResume()
        callBridge?.leftByUser = false
    }

    override fun onUserLeaveHint() {
        super.onUserLeaveHint()
        callBridge?.leftByUser = true
    }

    override fun onDestroy() {
        callBridge?.detach(this)
        super.onDestroy()
    }

    override fun configureFlutterEngine(flutterEngine: FlutterEngine) {
        super.configureFlutterEngine(flutterEngine)
        KeepAliveService.register(flutterEngine.dartExecutor.binaryMessenger, this)

        healthGateway = HealthConnectGateway(this)
        healthSyncScheduler = HealthSyncScheduler(this)
        DeviceSyncChannel.register(flutterEngine.dartExecutor.binaryMessenger, this)
        ComputerBridge.register(flutterEngine.dartExecutor.binaryMessenger, this)

        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
            val telecomManager = getSystemService(Context.TELECOM_SERVICE) as TelecomManager
            val componentName = ComponentName(this, NeoAgentConnectionService::class.java)
            val phoneAccountHandle = PhoneAccountHandle(componentName, "NeoAgentVoiceId")
            val phoneAccount = PhoneAccount.builder(phoneAccountHandle, "NeoAgent Voice Assistant")
                .setCapabilities(PhoneAccount.CAPABILITY_SELF_MANAGED)
                .setAddress(Uri.fromParts(PhoneAccount.SCHEME_TEL, "NeoAgent", null))
                .addSupportedUriScheme(PhoneAccount.SCHEME_TEL)
                .addSupportedUriScheme(PhoneAccount.SCHEME_SIP)
                .build()
            telecomManager.registerPhoneAccount(phoneAccount)
        }
        permissionLauncher = registerForActivityResult(
            PermissionController.createRequestPermissionResultContract(),
        ) {
            val pending = pendingPermissionResult
            pendingPermissionResult = null
            lifecycleScope.launch {
                pending?.success(buildStatusMap())
            }
        }
        MethodChannel(
            flutterEngine.dartExecutor.binaryMessenger,
            "neoagent/telecom",
        ).setMethodCallHandler { call, result ->
            when (call.method) {
                "startCallRouting" -> {
                    try {
                        if (Build.VERSION.SDK_INT < Build.VERSION_CODES.O) {
                            result.error("UNSUPPORTED", "Self-managed calls require Android O or newer", null)
                            return@setMethodCallHandler
                        }
                        val telecomManager = getSystemService(Context.TELECOM_SERVICE) as TelecomManager
                        val componentName = ComponentName(this, NeoAgentConnectionService::class.java)
                        val phoneAccountHandle = PhoneAccountHandle(componentName, "NeoAgentVoiceId")
                        if (!telecomManager.isOutgoingCallPermitted(phoneAccountHandle)) {
                            result.error(
                                "CALL_NOT_PERMITTED",
                                "Telecom refused a NeoAgent voice call (another call is active or the phone account is disabled)",
                                null,
                            )
                            return@setMethodCallHandler
                        }
                        val extras = Bundle().apply {
                            putParcelable(TelecomManager.EXTRA_PHONE_ACCOUNT_HANDLE, phoneAccountHandle)
                            putInt(TelecomManager.EXTRA_START_CALL_WITH_VIDEO_STATE, android.telecom.VideoProfile.STATE_AUDIO_ONLY)
                        }
                        telecomManager.placeCall(Uri.fromParts(PhoneAccount.SCHEME_TEL, "NeoAgent", null), extras)
                        result.success(true)
                    } catch (e: SecurityException) {
                        result.error("PERMISSION_DENIED", "Missing Manage Own Calls permission", null)
                    } catch (e: Exception) {
                        result.error("ERROR", e.message, null)
                    }
                }
                "stopCallRouting" -> {
                    NeoAgentConnectionService.getAndClearCurrentConnection()?.let {
                        it.setDisconnected(DisconnectCause(DisconnectCause.LOCAL))
                        it.destroy()
                    }
                    KeepAliveService.setInCall(this, false)
                    result.success(true)
                }
                else -> result.notImplemented()
            }
        }

        MethodChannel(
            flutterEngine.dartExecutor.binaryMessenger,
            "neoagent/voice_audio",
        ).setMethodCallHandler { call, result ->
            when (call.method) {
                "start" -> {
                    voicePlayer.start(call.argument<Int>("sampleRate") ?: 24000)
                    result.success(null)
                }
                "write" -> {
                    call.argument<ByteArray>("pcm")?.let(voicePlayer::write)
                    result.success(null)
                }
                "flush" -> {
                    voicePlayer.flush()
                    result.success(null)
                }
                "stop" -> {
                    voicePlayer.stop()
                    result.success(null)
                }
                else -> result.notImplemented()
            }
        }

        MethodChannel(
            flutterEngine.dartExecutor.binaryMessenger,
            "neoagent/shared_files",
        ).setMethodCallHandler { call, result ->
            when (call.method) {
                "read" -> lifecycleScope.launch {
                    try {
                        val uri = Uri.parse(call.arguments as String)
                        result.success(
                            withContext(Dispatchers.IO) {
                                contentResolver.openInputStream(uri)?.use { it.readBytes() }
                                    ?: throw IOException("The file cannot be opened.")
                            },
                        )
                    } catch (error: Exception) {
                        // The other app may have ended its grant.
                        result.error("unreadable", error.message, null)
                    }
                }
                else -> result.notImplemented()
            }
        }

        MethodChannel(
            flutterEngine.dartExecutor.binaryMessenger,
            "neoagent/health",
        ).setMethodCallHandler { call, result ->
            when (call.method) {
                "status" -> lifecycleScope.launch {
                    result.success(buildStatusMap())
                }

                "requestPermissions" -> lifecycleScope.launch {
                    val client = healthGateway.getClientOrNull()
                    if (client == null) {
                        result.error(
                            "health_unavailable",
                            "Health Connect is unavailable on this device.",
                            null,
                        )
                        return@launch
                    }

                    pendingPermissionResult = result
                    permissionLauncher.launch(healthGateway.getRequestedPermissions(client))
                }

                "collectBatch" -> lifecycleScope.launch {
                    try {
                        val client = healthGateway.getClientOrNull()
                        if (client == null) {
                            result.error(
                                "health_unavailable",
                                "Health Connect is unavailable on this device.",
                                null,
                            )
                            return@launch
                        }

                        val required = healthGateway.getRequestedPermissions(client)
                        val granted = client.permissionController.getGrantedPermissions()
                        if (!granted.containsAll(required)) {
                            result.error(
                                "health_permissions",
                                "Grant Health Connect permissions before syncing.",
                                null,
                            )
                            return@launch
                        }

                        val args = call.arguments as? Map<*, *>
                        val windowStartRaw = args?.get("windowStart")?.toString()
                        val windowEndRaw = args?.get("windowEnd")?.toString()
                        if (windowStartRaw.isNullOrBlank() || windowEndRaw.isNullOrBlank()) {
                            result.error(
                                "health_sync_window",
                                "windowStart and windowEnd are required.",
                                null,
                            )
                            return@launch
                        }
                        val windowStart =
                            try {
                                Instant.parse(windowStartRaw)
                            } catch (_: Exception) {
                                result.error(
                                    "health_sync_window",
                                    "windowStart must be an ISO-8601 timestamp.",
                                    null,
                                )
                                return@launch
                            }
                        val windowEnd =
                            try {
                                Instant.parse(windowEndRaw)
                            } catch (_: Exception) {
                                result.error(
                                    "health_sync_window",
                                    "windowEnd must be an ISO-8601 timestamp.",
                                    null,
                                )
                                return@launch
                            }
                        val payload = healthGateway.collectBatch(client, windowStart, windowEnd)
                        result.success(payload.toJson().toString())
                    } catch (err: Exception) {
                        result.error(
                            "health_sync_failed",
                            err.message ?: err.javaClass.simpleName,
                            null,
                        )
                    }
                }

                "configureBackgroundSync" -> {
                    val args = call.arguments as? Map<*, *>
                    val enabled = args?.get("enabled") == true
                    val backendUrl = args?.get("backendUrl")?.toString().orEmpty()
                    val sessionCookie = args?.get("sessionCookie")?.toString().orEmpty()
                    healthSyncScheduler.configure(
                        enabled = enabled,
                        backendUrl = backendUrl,
                        sessionCookie = sessionCookie,
                    )
                    result.success(null)
                }

                else -> result.notImplemented()
            }
        }

        MethodChannel(
            flutterEngine.dartExecutor.binaryMessenger,
            "neoagent/app_update",
        ).setMethodCallHandler { call, result ->
            when (call.method) {
                "canRequestPackageInstalls" -> {
                    result.success(canRequestPackageInstalls())
                }

                "openInstallUnknownAppsSettings" -> {
                    if (Build.VERSION.SDK_INT < Build.VERSION_CODES.O) {
                        result.error(
                            "app_update_unknown_sources_unsupported",
                            "Install unknown apps settings require Android 8.0 or newer.",
                            null,
                        )
                        return@setMethodCallHandler
                    }
                    try {
                        val intent = Intent(
                            Settings.ACTION_MANAGE_UNKNOWN_APP_SOURCES,
                            Uri.parse("package:$packageName"),
                        ).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
                        startActivity(intent)
                        result.success(null)
                    } catch (err: ActivityNotFoundException) {
                        result.error(
                            "app_update_unknown_sources_failed",
                            err.message ?: err.javaClass.simpleName,
                            null,
                        )
                    } catch (err: Exception) {
                        result.error(
                            "app_update_unknown_sources_failed",
                            err.message ?: err.javaClass.simpleName,
                            null,
                        )
                    }
                }

                "installApk" -> {
                    try {
                        val args = call.arguments as? Map<*, *>
                        val apkPath = args?.get("apkPath")?.toString().orEmpty()
                        if (apkPath.isBlank()) {
                            result.error(
                                "app_update_invalid_args",
                                "apkPath is required.",
                                null,
                            )
                            return@setMethodCallHandler
                        }
                        result.success(launchApkInstaller(apkPath))
                    } catch (err: Exception) {
                        result.error(
                            "app_update_install_failed",
                            err.message ?: err.javaClass.simpleName,
                            null,
                        )
                    }
                }

                else -> result.notImplemented()
            }
        }

        MethodChannel(
            flutterEngine.dartExecutor.binaryMessenger,
            "neoagent/launcher_device",
        ).setMethodCallHandler { call, result ->
            when (call.method) {
                "getVolumeState" -> {
                    val audioManager = getSystemService(AudioManager::class.java)
                    if (audioManager == null) {
                        result.error(
                            "launcher_audio_unavailable",
                            "Audio manager is unavailable on this device.",
                            null,
                        )
                        return@setMethodCallHandler
                    }
                    result.success(buildVolumeState(audioManager))
                }

                "setVolume" -> {
                    val audioManager = getSystemService(AudioManager::class.java)
                    if (audioManager == null) {
                        result.error(
                            "launcher_audio_unavailable",
                            "Audio manager is unavailable on this device.",
                            null,
                        )
                        return@setMethodCallHandler
                    }
                    val args = call.arguments as? Map<*, *>
                    val target = (args?.get("value") as? Number)?.toInt()
                    if (target == null) {
                        result.error(
                            "launcher_volume_invalid_args",
                            "value is required.",
                            null,
                        )
                        return@setMethodCallHandler
                    }
                    val minVolume =
                        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.P) {
                            audioManager.getStreamMinVolume(AudioManager.STREAM_MUSIC)
                        } else {
                            0
                        }
                    val maxVolume = audioManager.getStreamMaxVolume(AudioManager.STREAM_MUSIC)
                    audioManager.setStreamVolume(
                        AudioManager.STREAM_MUSIC,
                        target.coerceIn(minVolume, maxVolume),
                        0,
                    )
                    result.success(buildVolumeState(audioManager))
                }

                "adjustVolume" -> {
                    val audioManager = getSystemService(AudioManager::class.java)
                    if (audioManager == null) {
                        result.error(
                            "launcher_audio_unavailable",
                            "Audio manager is unavailable on this device.",
                            null,
                        )
                        return@setMethodCallHandler
                    }
                    val args = call.arguments as? Map<*, *>
                    val delta = (args?.get("delta") as? Number)?.toInt() ?: 0
                    val minVolume =
                        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.P) {
                            audioManager.getStreamMinVolume(AudioManager.STREAM_MUSIC)
                        } else {
                            0
                        }
                    val maxVolume = audioManager.getStreamMaxVolume(AudioManager.STREAM_MUSIC)
                    val currentVolume = audioManager.getStreamVolume(AudioManager.STREAM_MUSIC)
                    audioManager.setStreamVolume(
                        AudioManager.STREAM_MUSIC,
                        (currentVolume + delta).coerceIn(minVolume, maxVolume),
                        0,
                    )
                    result.success(buildVolumeState(audioManager))
                }

                "openWifiSettings" -> {
                    try {
                        val intent = Intent(Settings.ACTION_WIFI_SETTINGS).apply {
                            addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
                        }
                        startActivity(intent)
                        result.success(null)
                    } catch (err: Exception) {
                        result.error(
                            "launcher_wifi_settings_failed",
                            err.message ?: err.javaClass.simpleName,
                            null,
                        )
                    }
                }

                "openDateSettings", "openTimeSettings" -> {
                    try {
                        val intent = Intent(Settings.ACTION_DATE_SETTINGS)
                            .addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
                        if (intent.resolveActivity(packageManager) != null) {
                            startActivity(intent)
                        } else {
                            startActivity(
                                Intent(Settings.ACTION_SETTINGS)
                                    .addFlags(Intent.FLAG_ACTIVITY_NEW_TASK),
                            )
                        }
                        result.success(null)
                    } catch (err: Exception) {
                        result.error(
                            "launcher_date_settings_failed",
                            err.message ?: err.javaClass.simpleName,
                            null,
                        )
                    }
                }

                "openSystemSettings" -> {
                    try {
                        startActivity(
                            Intent(Settings.ACTION_SETTINGS)
                                .addFlags(Intent.FLAG_ACTIVITY_NEW_TASK),
                        )
                        result.success(null)
                    } catch (err: Exception) {
                        result.error(
                            "launcher_settings_failed",
                            err.message ?: err.javaClass.simpleName,
                            null,
                        )
                    }
                }

                "getDeviceStatus", "getBatteryState" -> {
                    result.success(buildDeviceStatusMap())
                }

                "getAppMode" -> result.success(currentAppMode())

                else -> result.notImplemented()
            }
        }

        EventChannel(
            flutterEngine.dartExecutor.binaryMessenger,
            "neoagent/launcher_buttons",
        ).setStreamHandler(
            object : EventChannel.StreamHandler {
                override fun onListen(arguments: Any?, events: EventChannel.EventSink?) {
                    launcherButtonSink = events
                }

                override fun onCancel(arguments: Any?) {
                    launcherButtonSink = null
                }
            },
        )

        EventChannel(
            flutterEngine.dartExecutor.binaryMessenger,
            "neoagent/app_launch/events",
        ).setStreamHandler(
            object : EventChannel.StreamHandler {
                override fun onListen(arguments: Any?, events: EventChannel.EventSink?) {
                    appLaunchEventSink = events
                    emitPendingAppLaunchIntent()
                }

                override fun onCancel(arguments: Any?) {
                    appLaunchEventSink = null
                }
            },
        )

        HomeWidgets.registerChannel(flutterEngine.dartExecutor.binaryMessenger, this)
        callBridge = CallBridge.attach(flutterEngine.dartExecutor.binaryMessenger, this)

        // A recreated activity (rotation, theme change, restore after the
        // process was killed) gets the intent that first started it; that
        // widget tap was already handled and must not ring the call again.
        if (!restoredFromSavedState) {
            captureLaunchIntent(intent)
        }
    }

    override fun onCreate(savedInstanceState: Bundle?) {
        restoredFromSavedState = savedInstanceState != null
        super.onCreate(savedInstanceState)
    }

    override fun onNewIntent(intent: Intent) {
        super.onNewIntent(intent)
        setIntent(intent)
        captureLaunchIntent(intent)
    }

    override fun onKeyDown(keyCode: Int, event: KeyEvent): Boolean {
        emitLauncherButtonEvent(event, "down")
        return super.onKeyDown(keyCode, event)
    }

    override fun onKeyUp(keyCode: Int, event: KeyEvent): Boolean {
        emitLauncherButtonEvent(event, "up")
        return super.onKeyUp(keyCode, event)
    }

    private fun currentAppMode(): String {
        return try {
            val appInfo = packageManager.getApplicationInfo(
                packageName,
                PackageManager.GET_META_DATA,
            )
            appInfo.metaData?.getString("com.neoagent.APP_MODE")?.trim().orEmpty()
                .ifBlank { "standard" }
        } catch (_: Exception) {
            "standard"
        }
    }

    private fun canRequestPackageInstalls(): Boolean {
        return if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
            packageManager.canRequestPackageInstalls()
        } else {
            true
        }
    }

    private fun launchApkInstaller(apkPath: String): Boolean {
        val apkFile = File(apkPath)
        if (!apkFile.exists() || !apkFile.isFile) {
            throw IllegalArgumentException("APK not found: $apkPath")
        }
        val contentUri = FileProvider.getUriForFile(
            this,
            "$packageName.fileprovider",
            apkFile,
        )
        val installIntent = Intent(Intent.ACTION_VIEW).apply {
            setDataAndType(contentUri, "application/vnd.android.package-archive")
            addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
            addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION)
            putExtra(Intent.EXTRA_RETURN_RESULT, false)
        }
        if (installIntent.resolveActivity(packageManager) == null) {
            throw IllegalStateException("No Android package installer is available.")
        }
        startActivity(installIntent)
        return true
    }

    private fun shouldEmitLauncherButtonEvent(keyCode: Int): Boolean {
        if (currentAppMode() != "launcher") {
            return false
        }
        return keyCode != KeyEvent.KEYCODE_BACK &&
            keyCode != KeyEvent.KEYCODE_HOME &&
            keyCode != KeyEvent.KEYCODE_VOLUME_DOWN &&
            keyCode != KeyEvent.KEYCODE_VOLUME_UP &&
            keyCode != KeyEvent.KEYCODE_VOLUME_MUTE &&
            keyCode != KeyEvent.KEYCODE_APP_SWITCH &&
            keyCode != KeyEvent.KEYCODE_MENU
    }

    private fun emitLauncherButtonEvent(event: KeyEvent, action: String) {
        if (!shouldEmitLauncherButtonEvent(event.keyCode)) {
            return
        }
        launcherButtonSink?.success(
            mapOf(
                "keyCode" to event.keyCode,
                "scanCode" to event.scanCode,
                "repeatCount" to event.repeatCount,
                "action" to action,
                "eventTimeMs" to event.eventTime,
            ),
        )
    }

    private fun emitPendingAppLaunchIntent() {
        val sink = appLaunchEventSink ?: return
        val payload = pendingLaunchPayload ?: return
        pendingLaunchPayload = null
        sink.success(payload)
    }

    private fun captureLaunchIntent(intent: Intent?) {
        if (intent == null) {
            return
        }
        // Reopening from recents redelivers the intent that started the task;
        // it must not place the call a second time.
        if (intent.flags and Intent.FLAG_ACTIVITY_LAUNCHED_FROM_HISTORY != 0) {
            return
        }
        if (CallWidgetProvider.isStartCall(this, intent)) {
            pendingLaunchPayload = mapOf("action" to "start_call")
            emitPendingAppLaunchIntent()
            return
        }
        val link = intent.data
        if (intent.action == Intent.ACTION_VIEW && link?.scheme == "neoagent" && link.host == "pair") {
            pendingLaunchPayload = mapOf("action" to "pair", "text" to link.toString())
            emitPendingAppLaunchIntent()
            return
        }
        captureShareIntent(intent)
    }

    private fun captureShareIntent(intent: Intent) {
        if (intent.action != Intent.ACTION_SEND && intent.action != Intent.ACTION_SEND_MULTIPLE) {
            return
        }

        val sharedText = intent.getStringExtra(Intent.EXTRA_TEXT)?.trim().orEmpty()
        val subject = intent.getStringExtra(Intent.EXTRA_SUBJECT)?.trim().orEmpty()
        val fileUris = mutableListOf<Uri>()

        @Suppress("DEPRECATION")
        val single = intent.getParcelableExtra<Uri>(Intent.EXTRA_STREAM)
        if (single != null) {
            fileUris.add(single)
        }
        @Suppress("DEPRECATION")
        val multiple = intent.getParcelableArrayListExtra<Uri>(Intent.EXTRA_STREAM)
        if (multiple != null) {
            fileUris.addAll(multiple)
        }
        val clip = intent.clipData
        if (clip != null) {
            for (index in 0 until clip.itemCount) {
                val uri = clip.getItemAt(index)?.uri ?: continue
                fileUris.add(uri)
            }
        }

        val uniqueUris = linkedSetOf<String>()
        val files = mutableListOf<Map<String, Any?>>()
        for (uri in fileUris) {
            val key = uri.toString()
            if (!uniqueUris.add(key)) continue
            files.add(buildSharedFileDescriptor(uri))
        }

        pendingLaunchPayload = mapOf(
            "action" to "share_to_chat",
            "text" to sharedText,
            "subject" to subject,
            "files" to files,
        )
        emitPendingAppLaunchIntent()
    }

    private fun buildSharedFileDescriptor(uri: Uri): Map<String, Any?> {
        var name: String? = null
        var sizeBytes: Long? = null
        var type = ""
        try {
            type = contentResolver.getType(uri)?.trim().orEmpty()
            contentResolver.query(uri, null, null, null, null)?.use { cursor ->
                val nameIndex = cursor.getColumnIndex(OpenableColumns.DISPLAY_NAME)
                val sizeIndex = cursor.getColumnIndex(OpenableColumns.SIZE)
                if (cursor.moveToFirst()) {
                    if (nameIndex >= 0) {
                        name = cursor.getString(nameIndex)?.trim()
                    }
                    if (sizeIndex >= 0 && !cursor.isNull(sizeIndex)) {
                        sizeBytes = cursor.getLong(sizeIndex)
                    }
                }
            }
        } catch (error: Exception) {
            // The sender may not have granted access, or its grant has ended.
            Log.w("MainActivity", "Could not read a shared file's details", error)
        }
        val fallbackName = uri.lastPathSegment?.substringAfterLast('/')?.trim().orEmpty()
        val resolvedName = (name ?: fallbackName).ifBlank { "Attachment" }
        return mapOf(
            "uri" to uri.toString(),
            "name" to resolvedName,
            "mimeType" to if (type.isBlank()) "application/octet-stream" else type,
            "sizeBytes" to sizeBytes,
            "source" to "android_share_intent",
        )
    }

    private fun buildVolumeState(audioManager: AudioManager): Map<String, Any> {
        val minVolume =
            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.P) {
                audioManager.getStreamMinVolume(AudioManager.STREAM_MUSIC)
            } else {
                0
            }
        return mapOf(
            "current" to audioManager.getStreamVolume(AudioManager.STREAM_MUSIC),
            "max" to audioManager.getStreamMaxVolume(AudioManager.STREAM_MUSIC),
            "min" to minVolume,
            "muted" to audioManager.isStreamMute(AudioManager.STREAM_MUSIC),
        )
    }

    private fun buildDeviceStatusMap(): Map<String, Any?> {
        val batteryStateIntent = registerReceiver(
            null,
            android.content.IntentFilter(Intent.ACTION_BATTERY_CHANGED),
        )
        val batteryLevel = batteryStateIntent?.getIntExtra(BatteryManager.EXTRA_LEVEL, -1) ?: -1
        val batteryScale = batteryStateIntent?.getIntExtra(BatteryManager.EXTRA_SCALE, -1) ?: -1
        val batteryPercentFromIntent =
            if (batteryLevel >= 0 && batteryScale > 0) {
                ((batteryLevel * 100f) / batteryScale).toInt().coerceIn(0, 100)
            } else {
                null
            }
        val batteryManager = getSystemService(BatteryManager::class.java)
        val batteryPercentFromManager = batteryManager
            ?.getIntProperty(BatteryManager.BATTERY_PROPERTY_CAPACITY)
            ?.takeIf { it in 0..100 }
        val batteryPercent = batteryPercentFromIntent ?: batteryPercentFromManager
        val batteryStatus = batteryStateIntent?.getIntExtra(BatteryManager.EXTRA_STATUS, -1) ?: -1
        val plugged = batteryStateIntent?.getIntExtra(BatteryManager.EXTRA_PLUGGED, 0) ?: 0
        val charging =
            batteryStatus == BatteryManager.BATTERY_STATUS_CHARGING ||
                batteryStatus == BatteryManager.BATTERY_STATUS_FULL ||
                plugged != 0
        return mapOf(
            "batteryPercent" to batteryPercent,
            "charging" to charging,
        )
    }

    private suspend fun buildStatusMap(): Map<String, Any?> {
        val available = healthGateway.isAvailable()
        val client = healthGateway.getClientOrNull()
        val required = if (client != null) {
            healthGateway.getRequestedPermissions(client).toList()
        } else {
            emptyList()
        }
        val granted = if (client != null) {
            client.permissionController.getGrantedPermissions().toList()
        } else {
            emptyList()
        }

        val message = when {
            !available -> "Health Connect is unavailable on this device."
            !granted.containsAll(required) -> "Permissions are required for sync."
            else -> "Health sync is ready."
        }

        return mapOf(
            "available" to available,
            "permissionsGranted" to granted.containsAll(required),
            "requiredPermissions" to required,
            "grantedPermissions" to granted,
            "message" to message,
        )
    }
}
