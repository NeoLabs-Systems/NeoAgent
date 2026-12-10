import 'package:http/http.dart' as http;

import 'installer_stub.dart' if (dart.library.io) 'installer_io.dart';
import 'release.dart';

enum AppUpdatePhase { downloading, verifying, installing }

class AppUpdateProgress {
  const AppUpdateProgress(this.phase, [this.fraction]);

  final AppUpdatePhase phase;

  /// 0–1 while downloading with a known size, otherwise null.
  final double? fraction;
}

/// What the app has to do once an install has started.
enum AppUpdateHandoff {
  /// The update replaces this app once it exits, then starts it again.
  quitToFinish,

  /// The system installer has taken over and asks the user itself.
  systemInstaller,
}

class AppUpdateException implements Exception {
  const AppUpdateException(this.message);

  final String message;

  @override
  String toString() => message;
}

/// Downloads a release, checks it against the release's signed manifest and
/// installs it the way this platform allows.
abstract class AppUpdateInstaller {
  factory AppUpdateInstaller(http.Client client, {Map<String, String>? headers}) =
      PlatformAppUpdateInstaller;

  /// Asset name tests, best first. Empty when this platform has no app
  /// releases to install.
  List<bool Function(String)> assetMatchers({required bool launcherMode});

  /// Throws [AppUpdateException] with a message for the user on failure.
  Future<AppUpdateHandoff> install(
    AppReleaseInfo release, {
    required void Function(AppUpdateProgress) onProgress,
  });
}
