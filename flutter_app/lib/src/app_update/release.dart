import 'package:neoagent_flutter/src/l10n/app_language.dart';

import 'app_version.dart';

const String _releaseManifestPrefix = 'neoagent-release-manifest-';

class AppUpdateAsset {
  const AppUpdateAsset({
    required this.name,
    required this.downloadUrl,
    this.sizeBytes,
  });

  final String name;
  final String downloadUrl;
  final int? sizeBytes;

  String get sizeLabel {
    final size = sizeBytes;
    if (size == null || size <= 0) return appStrings.unknownSize;
    const kb = 1024;
    if (size >= kb * kb * kb) {
      return appStrings.arg1Gb((size / (kb * kb * kb)).toStringAsFixed(1));
    }
    if (size >= kb * kb) {
      return appStrings.arg1Mb((size / (kb * kb)).toStringAsFixed(1));
    }
    if (size >= kb) return appStrings.arg1Kb((size / kb).toStringAsFixed(1));
    return appStrings.arg1B(size);
  }
}

/// A release that has something this device can install.
class AppReleaseInfo {
  const AppReleaseInfo({
    required this.version,
    required this.channel,
    required this.htmlUrl,
    required this.asset,
    this.manifest,
    this.manifestSignature,
  });

  final String version;
  final String channel;
  final String htmlUrl;
  final AppUpdateAsset asset;

  /// The signed digest list every release carries; installs check the
  /// download against it before running anything.
  final AppUpdateAsset? manifest;
  final AppUpdateAsset? manifestSignature;

  /// Reads one entry of GitHub's release list. Null for drafts, releases off
  /// [channel], and releases with nothing [matchers] accept.
  static AppReleaseInfo? fromGithub(
    Map<dynamic, dynamic> json, {
    required String channel,
    required List<bool Function(String)> matchers,
    required String? architecture,
  }) {
    final prerelease = json['prerelease'] == true;
    if (json['draft'] == true || (channel == 'stable' && prerelease)) {
      return null;
    }
    final rawAssets = json['assets'];
    if (rawAssets is! List) return null;
    final assets = <AppUpdateAsset>[
      for (final raw in rawAssets.whereType<Map<dynamic, dynamic>>())
        AppUpdateAsset(
          name: raw['name']?.toString().trim() ?? '',
          downloadUrl: raw['browser_download_url']?.toString().trim() ?? '',
          sizeBytes: raw['size'] is num ? (raw['size'] as num).toInt() : null,
        ),
    ].where((a) => a.name.isNotEmpty && a.downloadUrl.isNotEmpty).toList();

    final asset = selectReleaseAsset(
      assets,
      matchers: matchers,
      architecture: architecture,
    );
    final tag = json['tag_name']?.toString().trim() ?? '';
    final version = normalizeVersionLabel(
      tag.isNotEmpty ? tag : json['name']?.toString() ?? '',
    );
    if (asset == null || version.isEmpty) return null;

    AppUpdateAsset? named(String name) =>
        assets.where((a) => a.name == name).firstOrNull;
    final manifestName = '$_releaseManifestPrefix$version.json';
    return AppReleaseInfo(
      version: version,
      channel: prerelease ? 'beta' : 'stable',
      htmlUrl: json['html_url']?.toString() ?? '',
      asset: asset,
      manifest: named(manifestName),
      manifestSignature: named('$manifestName.sig'),
    );
  }
}

const Map<String, List<String>> _architectureAliases = <String, List<String>>{
  'arm64': <String>['arm64', 'aarch64'],
  'x64': <String>['x64', 'x86_64', 'amd64'],
};

/// Releases also carry the standalone CLI, the signed runtime packages and
/// their metadata. None of those are the app, and an extension match alone
/// happily picks one of them.
bool _isApplicationAsset(String name) {
  const foreign = <String>['neoagent-cli', 'runtime', 'manifest', 'metadata'];
  if (foreign.any(name.contains)) return false;
  return !name.endsWith('.sig') && !name.endsWith('.json');
}

/// An asset tagged for another processor is never a candidate; an untagged one
/// still is, because a universal installer carries no architecture at all.
bool _matchesArchitecture(String name, String? architecture) {
  if (architecture == null) return true;
  final wanted = _architectureAliases[architecture] ?? const <String>[];
  if (wanted.any(name.contains)) return true;
  return !_architectureAliases.entries
      .where((entry) => entry.key != architecture)
      .expand((entry) => entry.value)
      .any(name.contains);
}

/// Picks the asset for this platform, preferring one that names [architecture]
/// over an untagged one. Returns null when the release has nothing installable
/// for the current platform.
AppUpdateAsset? selectReleaseAsset(
  List<AppUpdateAsset> assets, {
  required List<bool Function(String)> matchers,
  required String? architecture,
}) {
  final wanted = _architectureAliases[architecture] ?? const <String>[];
  bool tagged(AppUpdateAsset asset) =>
      wanted.any(asset.name.toLowerCase().contains);
  final candidates =
      assets
          .where((asset) => _isApplicationAsset(asset.name.toLowerCase()))
          .where(
            (asset) =>
                _matchesArchitecture(asset.name.toLowerCase(), architecture),
          )
          .toList()
        ..sort((left, right) {
          if (tagged(left) == tagged(right)) return 0;
          return tagged(left) ? -1 : 1;
        });

  for (final matcher in matchers) {
    for (final asset in candidates) {
      if (matcher(asset.name.toLowerCase())) return asset;
    }
  }
  return null;
}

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
