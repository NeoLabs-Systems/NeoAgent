import 'package:window_manager/window_manager.dart';

import 'desktop_login_item.dart';

/// The desktop app without its window. The tray icon and the connection to
/// the server stay, so the agent can still use this computer; the Dock or
/// taskbar entry goes, so nothing looks open. The app can also start at login
/// straight into this state.
///
/// Window presence and the login entry live here; what the tray offers and
/// what closing the window means stay with the app shell and the controller.
class DesktopBackground {
  DesktopBackground({
    List<String> launchArguments = const <String>[],
    DesktopLoginItem? loginItem,
  }) : loginItem = loginItem ?? DesktopLoginItem() {
    launchedHidden = this.loginItem.launchedInBackground(launchArguments);
  }

  final DesktopLoginItem loginItem;

  /// Whether this run was started by the login entry, so no window is shown.
  late final bool launchedHidden;

  bool get supported => loginItem.supported;

  /// Puts the window away and drops the Dock or taskbar entry.
  Future<void> hide() async {
    await windowManager.hide();
    await windowManager.setSkipTaskbar(true);
  }

  /// Brings the window back in front with its Dock or taskbar entry.
  Future<void> show() async {
    await windowManager.setSkipTaskbar(false);
    await windowManager.show();
    await windowManager.focus();
  }

  Future<bool> startsAtLogin() => loginItem.isEnabled();

  Future<void> setStartsAtLogin(bool enabled) => loginItem.setEnabled(enabled);

  /// Keeps an existing login entry pointing at this copy of the app.
  Future<void> refreshLoginItem() => loginItem.refresh();
}
