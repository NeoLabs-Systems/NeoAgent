import 'package:http/http.dart' as http;
import 'package:neoagent_flutter/src/l10n/app_language.dart';

import 'installer.dart';
import 'release.dart';

/// The web app updates by reloading, so it never installs releases.
class PlatformAppUpdateInstaller implements AppUpdateInstaller {
  PlatformAppUpdateInstaller(http.Client client, {Map<String, String>? headers});

  @override
  List<bool Function(String)> assetMatchers({required bool launcherMode}) =>
      const <bool Function(String)>[];

  @override
  Future<AppUpdateHandoff> install(
    AppReleaseInfo release, {
    required void Function(AppUpdateProgress) onProgress,
  }) async => throw AppUpdateException(appStrings.appUpdatesAreNotConfiguredFor);
}
