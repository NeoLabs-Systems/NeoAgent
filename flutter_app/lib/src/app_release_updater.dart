import 'dart:convert';

import 'package:http/http.dart' as http;

import 'app_update/app_version.dart';
import 'app_update/installer.dart';
import 'app_update/release.dart';
import 'error_text.dart';
import 'host_architecture.dart';
import 'package:neoagent_flutter/src/l10n/app_language.dart';

export 'app_update/installer.dart'
    show
        AppUpdateException,
        AppUpdateHandoff,
        AppUpdatePhase,
        AppUpdateProgress;
export 'app_update/release.dart';

const String appUpdaterGithubOwner = String.fromEnvironment(
  'NEOAGENT_UPDATES_GITHUB_OWNER',
  defaultValue: 'NeoLabs-Systems',
);
const String appUpdaterGithubRepo = String.fromEnvironment(
  'NEOAGENT_UPDATES_GITHUB_REPO',
  defaultValue: 'NeoAgent',
);
const String appUpdaterGithubToken = String.fromEnvironment(
  'NEOAGENT_UPDATES_GITHUB_TOKEN',
);

bool get appUpdaterConfigured =>
    appUpdaterGithubOwner.trim().isNotEmpty &&
    appUpdaterGithubRepo.trim().isNotEmpty;

class AppUpdateCheckResult {
  const AppUpdateCheckResult({
    required this.currentVersion,
    this.release,
    this.errorMessage,
  });

  final String currentVersion;

  /// The newest installable release, when it is newer than [currentVersion].
  final AppReleaseInfo? release;
  final String? errorMessage;
}

/// Finds app releases on GitHub and hands them to the platform installer.
class AppReleaseUpdater {
  AppReleaseUpdater({http.Client? client})
    : _client = client ?? http.Client() {
    _installer = AppUpdateInstaller(_client, headers: _headers);
  }

  final http.Client _client;
  late final AppUpdateInstaller _installer;

  static final Map<String, String> _headers = <String, String>{
    'User-Agent': 'NeoAgent-Updater',
    if (appUpdaterGithubToken.trim().isNotEmpty)
      'Authorization': 'Bearer ${appUpdaterGithubToken.trim()}',
  };

  void dispose() => _client.close();

  Future<String> currentVersion() => installedAppVersion();

  Future<AppUpdateCheckResult> checkForUpdate({
    required String channel,
    bool launcherMode = false,
  }) async {
    final installed = await installedAppVersion();
    if (!appUpdaterConfigured) {
      return AppUpdateCheckResult(
        currentVersion: installed,
        errorMessage: appStrings.appUpdatesAreNotConfiguredFor,
      );
    }
    try {
      final response = await _client.get(
        Uri.https(
          'api.github.com',
          '/repos/$appUpdaterGithubOwner/$appUpdaterGithubRepo/releases',
          <String, String>{'per_page': '20'},
        ),
        headers: <String, String>{
          ..._headers,
          'Accept': 'application/vnd.github+json',
        },
      );
      if (response.statusCode < 200 || response.statusCode >= 300) {
        return AppUpdateCheckResult(
          currentVersion: installed,
          errorMessage: appStrings.githubReleaseCheckFailedWithHttp(
            response.statusCode,
          ),
        );
      }
      final decoded = jsonDecode(response.body);
      if (decoded is! List) {
        return AppUpdateCheckResult(
          currentVersion: installed,
          errorMessage: appStrings.githubReleasePayloadWasNotA,
        );
      }
      final matchers = _installer.assetMatchers(launcherMode: launcherMode);
      final latest = decoded
          .whereType<Map<dynamic, dynamic>>()
          .map(
            (json) => AppReleaseInfo.fromGithub(
              json,
              channel: channel == 'beta' ? 'beta' : 'stable',
              matchers: matchers,
              architecture: hostArchitecture(),
            ),
          )
          .nonNulls
          .firstOrNull;
      return AppUpdateCheckResult(
        currentVersion: installed,
        release: latest != null && isNewerVersion(latest.version, installed)
            ? latest
            : null,
      );
    } catch (error) {
      return AppUpdateCheckResult(
        currentVersion: installed,
        errorMessage: formatCaughtError(error),
      );
    }
  }

  /// Throws [AppUpdateException] with a message for the user on failure.
  Future<AppUpdateHandoff> install(
    AppReleaseInfo release, {
    required void Function(AppUpdateProgress) onProgress,
  }) => _installer.install(release, onProgress: onProgress);
}
