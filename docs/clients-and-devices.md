---
title: Clients and device bridges
sidebar_label: Clients and device bridges
description: Application modes, backend communication, Android bridges, and how local computer control is registered.
---

# Clients and device bridges

**One Flutter codebase builds the web, Android and desktop apps; native code covers what Flutter cannot, and every client talks to the same server API.**

## Targets

| Target | Build | Notes |
|---|---|---|
| Web | `flutter build web` into `server/public` | Served at `/app`; built by the release pipeline only |
| Android | `flutter build apk` | Application ID `com.neoagent.flutter_app` |
| Android launcher | `NEOAGENT_ANDROID_LAUNCHER_MODE=true`, `-t lib/main_launcher_entry.dart` | Application ID `com.neoagent.flutter_app.launcher`; replaces the home screen |
| macOS, Windows, Linux | `flutter build macos`, `windows`, `linux` | Can install a local server and act as the local computer |
| Wearable | `firmware/neoagent_wearable_esp32s3_amoled` (ESP-IDF) | ESP32-S3, push-to-talk voice |

- **No iOS.** There is no iOS build.
- **Release names.** Android releases ship `neoagent-android-<version>.apk`, `neoagent-android-phone-control-<version>.apk` and `neoagent-android-launcher-<version>.apk`. The default APK leaves out phone control and its accessibility service, which Play Protect blocks in apps installed from outside a store. Each APK only updates to its own kind.

## App structure

| Piece | Location |
|---|---|
| Root state | `MainController` in `lib/main_controller.dart`, the only global `ChangeNotifier` |
| Screens | `lib/main_*.dart` (parts of `lib/main.dart`) and `lib/features/` |
| Platform logic | `lib/src/*_bridge.dart` and `lib/src/*_service.dart` |
| Platform variants | `_io`, `_web` and `_stub` files behind conditional exports |
| HTTP | `lib/src/backend_client.dart` on `lib/src/network/app_http_client*.dart` |
| Real time | `socket_io_client`; events update `MainController`, which notifies the UI |
| Strings | `lib/l10n/app_en.arb`, `lib/l10n/app_de.arb`, generated into `lib/l10n/gen/` |

- **Sending.** A message stays in its `ChatSession` as `unconfirmed`, and in the transcript, until the server acknowledged it. After a reconnect it is sent again with the same id.
- **Discovery.** Desktop and mobile apps find servers on the LAN over mDNS (`_neoagent._tcp.local`) and confirm with `GET /api/setup/handshake`.
- **Setup contract.** `lib/src/setup_contract.g.dart` is generated from `lib/setup/contract.json` by `scripts/generate_setup_contract.js`.

## QR pairing

Two directions, both ending in a normal session.

| Direction | Shows the code | Scans it | Server |
|---|---|---|---|
| Pair a phone | A signed-in screen: **Settings › Sign-in & security › Pair a phone** | The phone app's sign-in or server screen, **Scan QR code** | `services/account/pairing.js` |
| QR login | A signed-out screen's sign-in card, or the wearable | A signed-in phone, **Scan login QR** | `services/account/qr_login.js` |

- **Pair a phone.** `POST /api/account/pairing` returns a single-use code that lives five minutes (only its hash is stored) and `neoagent://pair?server=<public URL>&code=<code>`. The server is `PUBLIC_URL` with its base path. The dialog polls `GET /api/account/pairing/:code` until the phone redeems the code at `POST /api/auth/pair`, which signs it in.
- **No camera.** The dialog also shows `<server>/app/pair?code=…`. Opened in a phone browser, it offers to open the app (`neoagent://pair`) or download it; pasted into the server field of the setup screen, it signs in the same way.

## Android native code

Kotlin lives in `android/app/src/main/kotlin/com/neoagent/flutter_app/`.

| Feature | Native side | Flutter side |
|---|---|---|
| Agent calls | `telecom/NeoAgentConnectionService.kt`, `call/CallBridge.kt` (channel `neoagent/telecom`) | `lib/src/call/call_bridge.dart`, `lib/src/telecom_bridge.dart` |
| Health Connect | `health/HealthSyncWorker.kt` posts to `/api/mobile/health/sync` | `lib/src/health_bridge.dart` |
| Home widgets | `widgets/` (channel `neoagent/home_widgets`), see [Home-screen widgets](#home-screen-widgets) | `lib/src/home_widgets/` |
| Launcher | Channels `neoagent/launcher_device`, `neoagent/launcher_buttons` | `lib/src/android_launcher_bridge.dart` |
| Live voice audio | `voice/VoicePcmPlayer.kt` (channel `neoagent/voice_audio`) | `lib/src/live_voice_player.dart` |
| Notifications | `notification_listener_service` plugin | `lib/features/notifications/` posts to `/api/triggers/notification` |
| Location | `geolocator` plugin | Geofence events post to `/api/triggers/geofence` |

- **Background work.** Health sync and widget refresh run in WorkManager jobs and call the server natively while the app is closed.
- **Calls.** `call_user` emits `voice:incoming_call`; Android rings through the Telecom `ConnectionService`, and accepting opens a live voice session.

## Home-screen widgets

Widgets run without Flutter, so each platform draws its own. What they show comes from one place:

| Piece | Where | Does |
|---|---|---|
| Mood | `GET /api/agents/mood` | Answers `{"mood":"working","refreshSeconds":60}`: the mascot's mood for the agent and when to ask again |
| App | `lib/src/home_widgets/` | Publishes the mood on screen, whether the app is live, and the sign-in |
| Faces | `tool/render_widget_faces.dart` | Renders the mascot's faces for every platform from the Dart frames |
| Android | `widgets/` in the Kotlin sources | `HomeWidgetProvider` keeps a widget current and resized; a subclass only draws |
| iOS | `flutter_app/apple/` | WidgetKit extension and its bridge to the app. Nothing in it is specific to iOS, so a macOS target can use the same files |

While the app is live, its word stands. Once it leaves the screen or is closed, the widgets ask the server.

**Add a widget:**

- **Android.** Subclass `HomeWidgetProvider`, then declare it as a receiver in `AndroidManifest.xml` with its `appwidget-provider` XML. Everything else finds it from there.
- **Apple.** Add a `Widget` with `MascotTimeline` as its provider to `NeoAgentWidgets.swift`.
- **Keep the names.** A placed widget is tied to its Android class name and its WidgetKit `kind`; renaming either removes it from people's home screens.

## Cloud computer display

1. The app asks for a display session; the server issues a token valid for 5 minutes.
2. The noVNC client loads from `/api/computer/novnc`.
3. It connects to `/api/computer/display-ws` with the token and the session cookie.
4. Input is accepted only while the user holds the control lease.

## Local computer

- **Registration.** Desktop apps connect outbound to `/api/computer/local/ws` with the signed-in session.
- **Implementation.** `lib/src/desktop_companion_io.dart`; screen capture in `lib/src/desktop_screen_capture_io.dart`.
- **Permissions.** `screen`, `input`, `files` and `shell`, each granted once or always, denied or revoked in the app.
- **Background.** `lib/src/desktop_background.dart` hides to the tray and starts hidden at login; `lib/src/desktop_login_item_io.dart` writes the login entry (a LaunchAgent with `NEOAGENT_BACKGROUND_LAUNCH=1` on macOS, `~/.config/autostart` with `--background` on Linux, the `Run` key with `--background` on Windows). The runners skip the first window on `--background`.
- **Limits.** Web and mobile clients can select or watch the cloud computer but cannot register as the local computer.
- **Details.** See [Runtime and tool execution](runtime-and-tools.md#local-computer).

## Local server install

Desktop apps can install the server on the same machine from the signed runtime; see [Runtime packaging and trust](runtime-packaging.md). QEMU is not part of it: it downloads the first time a cloud computer starts ([details](runtime-packaging.md#computer-runtime-on-demand)).

## Wearable

- **Gateway.** The ESP32-S3 wearable connects to `/api/wearable/ws` with a session and streams push-to-talk audio into a live voice session.
- **Firmware updates.** `services/wearable/firmware_manifest.js` reads `neoagent-wearable-firmware.bin` from GitHub releases.
- **Flashing.** `scripts/flash_wearable.sh` builds and flashes a connected board with ESP-IDF.

## ADB device control

ADB control is a server capability that drives an emulator or a device attached to the NeoAgent host, independent of the Flutter Android app ([details](runtime-and-tools.md#android)).

## Mascot

The live mascot ([user guide](mascot.md)) is a 9×9 dot-matrix face drawn from one frame table.

| File | Role |
|---|---|
| `lib/src/mascot/mascot_frames.dart` | Frames and clips for each mood (source of truth) |
| `lib/src/mascot/mascot_mood.dart` | `MascotMood` and `MascotMoodStabilizer` (dwell times, one-shot done and blocked) |
| `lib/src/mascot/neo_mascot.dart` | `NeoMascot` widget: frames step on timers, only cross-fades use the ticker |
| `lib/main_mascot.dart` | Maps controller state to a mood and drives `_LiveMascot` |
| `tool/render_widget_faces.dart` | Renders the home-screen widget faces from the Dart frames |

:::warning Frame tables are duplicated
`landing/js/mascot.js` (landing page) and `firmware/neoagent_wearable_esp32s3_amoled/components/mascot/mascot_frames.c` (wearable) copy the Dart frames, so change all three together.
:::
