/// The web app has no login to start at.
class DesktopLoginItem {
  DesktopLoginItem();

  static const String backgroundArgument = '--background';
  static const String backgroundEnvironment = 'NEOAGENT_BACKGROUND_LAUNCH';

  bool get supported => false;

  bool launchedInBackground(List<String> arguments) => false;

  Future<bool> isEnabled() async => false;

  Future<void> setEnabled(bool enabled) async {}

  Future<void> refresh() async {}
}
