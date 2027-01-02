import 'dart:async';
import 'dart:convert';
import 'dart:io' show Platform;
import 'dart:isolate';
import 'dart:math' as math;
import 'dart:ui' as ui;
import 'dart:ui' show IsolateNameServer;

import 'package:connectivity_plus/connectivity_plus.dart';
import 'package:hotkey_manager/hotkey_manager.dart';
import 'package:cupertino_ui/cupertino_ui.dart' as cupertino;
import 'package:flutter/foundation.dart';
import 'package:flutter/gestures.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter/rendering.dart';
import 'package:flutter/services.dart';
import 'package:flutter_local_notifications/flutter_local_notifications.dart';
import 'package:file_picker/file_picker.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import 'package:flutter_timezone/flutter_timezone.dart';
import 'package:google_fonts/google_fonts.dart';
import 'package:intl/intl.dart' show DateFormat;
import 'package:mobile_scanner/mobile_scanner.dart';
import 'package:neolabs_flutter/neolabs_flutter.dart'
    show
        NeoAppUpdateBanner,
        NeoAppUpdatePanel,
        NeoAppUpdateStrings,
        NeoAppUpdater,
        NeoBootSplash,
        NeoFestiveController,
        NeoFestiveOverlay,
        NeoFestiveSettingsRow,
        NeoFestiveSurface,
        parseNeoFestiveEnabled,
        NeoSystemGrant,
        NeoSystemGrantNotice,
        NeoSystemGrants,
        NeoSidebarButton,
        NeoAuthQrPlate,
        NeoAuthBackdrop,
        NeoAuthPage,
        NeoAuthCard,
        NeoAuthHeading,
        NeoLabeledField,
        NeoOrDivider,
        NeoQrSignInCard,
        neoAuthInputDecoration,
        neoAuthLinkStyle,
        NeoLabsTheme,
        NeoLogo,
        NeoLogos,
        NeoSettingsLayout,
        NeoCredentialFields,
        NeoCredentialField,
        NeoForgotPasswordDialog,
        NeoHomeBanner,
        NeoQrPolling,
        NeoSettingsBlock,
        NeoSettingsCard,
        NeoSettingsChoice,
        NeoSettingsGroup,
        NeoSettingsListTile,
        NeoSettingsNavRailItem,
        NeoSettingsPageHeader,
        NeoSettingsPageView,
        NeoSettingsRow,
        NeoSettingsSaveStatus,
        NeoSettingsScopePill,
        NeoSettingsSearchField,
        NeoSettingsSignOutRow,
        NeoSettingsTag,
        NeoSensitiveBlur,
        neoSectionEyebrowStyle,
        NeoAccountApi,
        NeoAccountDataGroup,
        NeoAccountDataTexts,
        NeoAccountSession,
        NeoDownload,
        NeoIdentity,
        NeoSessionsController,
        NeoSessionsGroup,
        NeoSessionsTexts,
        NeoUpdateApi,
        NeoUpdateBanner,
        NeoUpdateController,
        NeoUpdateSettings,
        NeoUpdateStrings,
        NeoWebUpdateBanner,
        NeoWebUpdateMonitor,
        NeoWebUpdateStrings;
import 'package:qr_flutter/qr_flutter.dart';
import 'package:shared_preferences/shared_preferences.dart';
import 'package:url_launcher/url_launcher.dart' as url_launcher;
import 'package:socket_io_client/socket_io_client.dart' as io;
import 'package:tray_manager/tray_manager.dart';
import 'package:window_manager/window_manager.dart';

import 'src/android_launcher_bridge.dart';
import 'src/app_launch_bridge.dart';
import 'src/app_link.dart';
import 'src/app_update_source.dart';
import 'src/background_keepalive.dart';
import 'src/composer_send_key.dart';
import 'src/generation_stats.dart';
import 'src/scroll_edge_fade.dart';
import 'src/stream_renderer.dart';
import 'src/call/call_bridge.dart';
import 'src/canvas/canvas_list.dart';
import 'src/canvas/canvas_message.dart';
import 'src/canvas/canvas_page.dart';
import 'src/chats/chat_list.dart';
import 'src/library/csv.dart';
import 'src/library/library.dart';
import 'src/client_snapshot.dart';
import 'src/copy_button.dart';
import 'src/backend_client.dart';
import 'src/tailscale_service.dart';
import 'src/backend_url.dart';
import 'src/backend_discovery_service.dart';
import 'src/computer_display.dart';
import 'src/desktop_background.dart';
import 'src/desktop_companion.dart';
import 'src/device_file.dart';
import 'src/error_text.dart';
import 'src/desktop_screen_capture.dart';
import 'src/device_sync_bridge.dart';
import 'src/diagnostics_logger.dart';
import 'src/health_bridge.dart';
import 'src/home_widgets/home_widget_bridge.dart';
import 'src/home_widgets/home_widget_sync.dart';
import 'src/incoming_call_alert.dart';
import 'src/live_voice_capture.dart';
import 'src/live_voice_player.dart';
import 'src/voice_work_clicks.dart';
import 'src/local_backend_installer.dart';
import 'src/local_runtime_manager.dart';
import 'src/loading/page_skeletons.dart';
import 'src/markable_text.dart';
import 'src/markdown/app_markdown.dart';
import 'src/mascot/mascot_mood.dart';
import 'src/mascot/neo_mascot.dart';
import 'src/messaging_access_summary.dart';
import 'src/oauth_launcher.dart';
import 'src/page_reload.dart';
import 'src/pairing/pairing_link.dart';
import 'src/paste_files.dart';
import 'src/auth/auth_provider_icon.dart';
import 'src/security/password_strength.dart';
import 'src/setup_diagnostics_service.dart';
import 'src/signup_keys.dart';
import 'src/smooth_scroll.dart';
import 'src/agent_import_service.dart';
import 'src/telecom_bridge.dart';
import 'src/text_file_saver.dart';
import 'src/theme/palette.dart';
import 'src/webauthn_client.dart';

import 'features/a2ui/a2ui_question.dart';
import 'features/computer_devices/add_computer_sheet.dart';
import 'features/computer_devices/cloud_sandbox.dart';
import 'features/custom_endpoint/endpoint_options.dart';
import 'features/hub/hub_models.dart';
import 'features/integrations/custom_integration.dart';
import 'features/integrations/directory.dart';
import 'features/location/location_service.dart';
import 'features/phone_triggers/phone_trigger_binding.dart';
import 'features/notifications/notification_interceptor.dart';
import 'features/phone_sync/phone_sharing_preferences.dart';
import 'features/onboarding/onboarding_shell.dart';
import 'features/runs/run_thinking.dart';
import 'features/shared_messaging/shared_accounts_panel.dart';
import 'features/shared_messaging/shared_accounts_repository.dart';
import 'features/messaging_hub/messaging_hub.dart';
import 'features/messaging_hub/messaging_hub_models.dart';
import 'features/shared_messaging/shared_link_dialog.dart';
import 'features/shared_messaging/shared_link_flow.dart';
import 'features/shared_messaging/shared_messaging_models.dart';
import 'features/shared_messaging/shared_messaging_widgets.dart'
    show InlineNotice, NoticeTone;
import 'features/tasks/task_blocks.dart';
import 'features/tasks/task_recommendations.dart';
import 'features/tasks/task_schedule.dart';
import 'features/tasks/task_sentence.dart';

import 'package:neoagent_flutter/src/l10n/app_language.dart';
import 'package:neoagent_flutter/src/l10n/widget_localizations.dart';

part 'main_spacing.dart';
part 'main_theme.dart';
part 'main_setup.dart';
part 'main_local_install.dart';
part 'main_app_shell.dart';
part 'main_provider_auth.dart';

part 'main_launcher.dart';
part 'main_app_update.dart';
part 'main_integrations.dart';
part 'main_integrations_tailscale.dart';
part 'main_integrations_oauth_app.dart';
part 'main_integrations_email.dart';
part 'main_mailbox_setup.dart';
part 'main_integrations_dialog.dart';
part 'main_integrations_custom.dart';
part 'main_tools_kit.dart';
part 'main_skills.dart';
part 'main_hub.dart';
part 'main_mcp_catalog.dart';
part 'main_phone_sync.dart';
part 'main_phone_sync_setup.dart';
part 'main_models.dart';
part 'main_shared.dart';
part 'main_answer_picture.dart';
part 'main_app_links.dart';
part 'main_mascot.dart';
part 'main_call_screen.dart';
part 'main_call_parts.dart';
part 'main_permission_sheet.dart';
part 'main_call_permissions.dart';
part 'main_navigation.dart';
part 'main_runtime.dart';
part 'main_controller.dart';
part 'main_devices.dart';
part 'main_devices_companion.dart';
part 'main_devices_bar.dart';
part 'main_library.dart';
part 'main_library_folder.dart';
part 'main_library_list.dart';
part 'main_library_preview.dart';
part 'main_canvas.dart';
part 'main_canvas_menu.dart';
part 'main_canvas_pane.dart';
part 'main_canvas_split.dart';
part 'main_chat.dart';
part 'main_chat_events.dart';
part 'main_chat_list.dart';
part 'main_chat_session.dart';
part 'main_chats.dart';
part 'main_chat_composer.dart';
part 'main_messaging_hub.dart';
part 'main_group_decisions.dart';
part 'main_runs.dart';
part 'main_background_work.dart';
part 'main_message_foot.dart';
part 'main_run_activity.dart';
part 'main_run_steps.dart';
part 'main_run_thinking.dart';
part 'main_run_tree.dart';
part 'main_remote_agents.dart';
part 'main_logins.dart';
part 'main_vaults.dart';
part 'main_rooms.dart';
part 'main_account_settings.dart';
part 'main_data_sharing.dart';
part 'main_settings.dart';
part 'main_settings_pages.dart';
part 'main_settings_web_shares.dart';
part 'main_byok_settings.dart';
part 'main_neorouter.dart';
part 'main_security.dart';
part 'main_approvals.dart';
part 'main_model_picker.dart';
part 'main_operations.dart';
part 'main_select.dart';
part 'main_task_block_fields.dart';
part 'main_task_blocks.dart';
part 'main_task_card.dart';
part 'main_task_editor.dart';
part 'main_task_rules.dart';
part 'main_task_checks.dart';
part 'main_memory_graph.dart';
part 'main_memory_graph_canvas.dart';
part 'main_memory_graph_layout.dart';
part 'main_memory_graph_painter.dart';
part 'main_admin.dart';
part 'main_admin_console.dart';
part 'main_delegation.dart';
part 'main_admin_server.dart';
part 'main_admin_update.dart';
part 'main_admin_shared_usage.dart';
part 'main_admin_config.dart';
part 'main_admin_signup_keys.dart';
part 'main_admin_import.dart';
part 'main_unified.dart';
part 'main_install.dart';
part 'main_qr_scanner.dart';
part 'main_pairing_dialog.dart';
part 'main_pair_landing.dart';

Future<void> main(List<String> arguments) async {
  await runNeoAgentApp(
    mode: _appModeFromEnvironment(),
    launchArguments: arguments,
  );
}

Future<void> runNeoAgentApp({
  NeoAgentAppMode mode = NeoAgentAppMode.standard,
  List<String> launchArguments = const <String>[],
}) async {
  WidgetsFlutterBinding.ensureInitialized();
  GoogleFonts.config.allowRuntimeFetching = false;
  await ensureAppLanguageLoaded();
  final background = DesktopBackground(launchArguments: launchArguments);
  if (_supportsDesktopShell) {
    await windowManager.ensureInitialized();
    await hotKeyManager.unregisterAll();
    // Started at login: straight to the tray, before anything is drawn.
    if (background.launchedHidden) await background.hide();
  }
  runApp(NeoAgentApp(mode: mode, desktopBackground: background));
}

const String _androidDefaultLaunchPackage = 'com.android.settings';
String get _desktopAssistantHotkeyLabel => appStrings.ctrlShiftSpace;
const String _desktopWindowIconAsset = 'assets/branding/app_icon_256.png';
const String _desktopTrayTemplateIconAsset =
    'assets/branding/tray_icon_template.png';
const String _desktopTrayWindowsIconAsset =
    'assets/branding/tray_icon_windows.ico';
const String _sessionCookiePrefsKey = 'auth.sessionCookie';
const String _sessionCookieBackendPrefsKey = 'auth.sessionCookieBackend';
const String _sessionCookieSecureStorageKey = 'auth.sessionCookie.secure';

String get _desktopTrayIconAsset => switch (defaultTargetPlatform) {
  TargetPlatform.macOS => _desktopTrayTemplateIconAsset,
  TargetPlatform.windows => _desktopTrayWindowsIconAsset,
  _ => _desktopWindowIconAsset,
};

bool get _supportsDesktopShell =>
    !kIsWeb &&
    (defaultTargetPlatform == TargetPlatform.macOS ||
        defaultTargetPlatform == TargetPlatform.windows ||
        defaultTargetPlatform == TargetPlatform.linux);
