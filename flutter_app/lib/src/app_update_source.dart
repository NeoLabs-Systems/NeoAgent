import 'package:neolabs_flutter/neolabs_flutter.dart' show NeoAppUpdateSource;
import 'package:path_provider/path_provider.dart';

import 'build_variant.dart';
import 'local_runtime_app.dart';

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

/// Where NeoAgent's app releases live, for the shared NeoLabs updater.
NeoAppUpdateSource neoAgentUpdateSource({required bool launcherMode}) =>
    NeoAppUpdateSource(
      repository: '$appUpdaterGithubOwner/$appUpdaterGithubRepo',
      manifestPrefix: 'neoagent-release-manifest-',
      publicKey: neoAgentRuntimeApp.publicKey,
      githubToken: appUpdaterGithubToken,
      acceptsAsset: (name) =>
          !name.endsWith('.apk') ||
          isAndroidUpdateApk(
            name,
            launcherMode: launcherMode,
            phoneControl: phoneControlBuild,
          ),
      androidChannel: 'neoagent/app_update',
      // Android's installer may only read files under cache/app_updates.
      downloadDirectory: () async => (await getTemporaryDirectory()).path,
    );

/// Whether [name] is the APK this Android build updates to. The launcher
/// build takes the launcher APK. The default build (no [phoneControl]) never
/// picks up the phone control APK, so an update never brings back what Play
/// Protect blocks, and a phone control build stays one.
bool isAndroidUpdateApk(
  String name, {
  required bool launcherMode,
  required bool phoneControl,
}) {
  if (!name.endsWith('.apk')) return false;
  if (launcherMode) return name.contains('launcher');
  return !name.contains('launcher') &&
      name.contains('-phone-control-') == phoneControl;
}
