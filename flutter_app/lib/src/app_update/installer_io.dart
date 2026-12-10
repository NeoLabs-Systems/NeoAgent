import 'dart:convert';
import 'dart:io';

import 'package:crypto/crypto.dart';
import 'package:flutter/services.dart';
import 'package:http/http.dart' as http;
import 'package:neoagent_flutter/src/l10n/app_language.dart';
import 'package:neolabs_flutter/installer.dart'
    show verifyRuntimeManifestSignature;
import 'package:path_provider/path_provider.dart';

import '../build_variant.dart';
import '../local_runtime_app.dart';
import 'installer.dart';
import 'release.dart';

const MethodChannel _androidChannel = MethodChannel('neoagent/app_update');
const int _manifestLimitBytes = 2 * 1024 * 1024;

class PlatformAppUpdateInstaller implements AppUpdateInstaller {
  PlatformAppUpdateInstaller(this._client, {Map<String, String>? headers})
    : _headers = headers ?? const <String, String>{};

  final http.Client _client;
  final Map<String, String> _headers;

  /// Set when this Linux app runs from an AppImage, which it can replace.
  String? get _appImage {
    final path = Platform.environment['APPIMAGE']?.trim() ?? '';
    return Platform.isLinux && path.isNotEmpty ? path : null;
  }

  @override
  List<bool Function(String)> assetMatchers({required bool launcherMode}) {
    if (Platform.isAndroid) {
      return <bool Function(String)>[
        (name) => isAndroidUpdateApk(
          name,
          launcherMode: launcherMode,
          phoneControl: phoneControlBuild,
        ),
      ];
    }
    if (Platform.isWindows) {
      return <bool Function(String)>[
        (name) => name.endsWith('.exe') && name.contains('setup'),
      ];
    }
    if (Platform.isMacOS) {
      return <bool Function(String)>[(name) => name.endsWith('.dmg')];
    }
    if (Platform.isLinux) {
      bool appImage(String name) => name.endsWith('.appimage');
      return <bool Function(String)>[
        if (_appImage != null) appImage,
        (name) => name.endsWith('.deb'),
        (name) => name.endsWith('.rpm'),
        appImage,
      ];
    }
    return const <bool Function(String)>[];
  }

  @override
  Future<AppUpdateHandoff> install(
    AppReleaseInfo release, {
    required void Function(AppUpdateProgress) onProgress,
  }) async {
    if (Platform.isAndroid) await _ensureAndroidMayInstall();
    onProgress(const AppUpdateProgress(AppUpdatePhase.downloading));
    final expected = await _expectedDigest(release);
    final file = await _download(release.asset, onProgress);
    onProgress(const AppUpdateProgress(AppUpdatePhase.verifying));
    await _verify(file, expected);
    onProgress(const AppUpdateProgress(AppUpdatePhase.installing));
    try {
      if (Platform.isAndroid) return await _installAndroid(file);
      if (Platform.isWindows) return await _installWindows(file);
      if (Platform.isMacOS) return await _installMacOS(file);
      return await _installLinux(file);
    } on AppUpdateException {
      rethrow;
    } on Object catch (error) {
      throw AppUpdateException(appStrings.appUpdateInstallFailed('$error'));
    }
  }

  // ---- Download and verification -------------------------------------------

  /// The asset's digest from the release manifest, once its signature checks
  /// out against the key this build trusts.
  Future<({String sha256, int size})> _expectedDigest(
    AppReleaseInfo release,
  ) async {
    final manifest = release.manifest;
    final signature = release.manifestSignature;
    if (manifest == null || signature == null) {
      throw AppUpdateException(appStrings.appUpdateNotSigned);
    }
    final manifestBytes = await _fetch(manifest.downloadUrl);
    final signatureText = utf8.decode(await _fetch(signature.downloadUrl));
    try {
      await verifyRuntimeManifestSignature(
        app: neoAgentRuntimeApp,
        manifestBytes: manifestBytes,
        signatureBase64: signatureText,
      );
      final decoded = jsonDecode(utf8.decode(manifestBytes)) as Map;
      final entry = (decoded['assets'] as List).whereType<Map>().firstWhere(
        (entry) => entry['name'] == release.asset.name,
      );
      return (
        sha256: (entry['sha256'] as String).toLowerCase(),
        size: (entry['sizeBytes'] as num).toInt(),
      );
    } on Object {
      throw AppUpdateException(appStrings.appUpdateVerificationFailed);
    }
  }

  Future<List<int>> _fetch(String url) async {
    final response = await _client.send(
      http.Request('GET', Uri.parse(url))..headers.addAll(_headers),
    );
    _requireSuccess(response.statusCode);
    final bytes = <int>[];
    await for (final chunk in response.stream) {
      bytes.addAll(chunk);
      if (bytes.length > _manifestLimitBytes) {
        throw AppUpdateException(appStrings.appUpdateVerificationFailed);
      }
    }
    return bytes;
  }

  Future<File> _download(
    AppUpdateAsset asset,
    void Function(AppUpdateProgress) onProgress,
  ) async {
    // Android's installer may only read files under cache/app_updates.
    final directory = Directory(
      '${(await getTemporaryDirectory()).path}/app_updates',
    );
    if (directory.existsSync()) directory.deleteSync(recursive: true);
    directory.createSync(recursive: true);
    final file = File(
      '${directory.path}/${asset.name.replaceAll(RegExp(r'[^A-Za-z0-9._-]'), '_')}',
    );

    final response = await _client.send(
      http.Request('GET', Uri.parse(asset.downloadUrl))..headers.addAll(_headers),
    );
    _requireSuccess(response.statusCode);
    final total = response.contentLength ?? asset.sizeBytes;
    final sink = file.openWrite();
    var received = 0;
    var reported = 0.0;
    try {
      await for (final chunk in response.stream) {
        sink.add(chunk);
        received += chunk.length;
        if (total != null && total > 0) {
          final fraction = (received / total).clamp(0.0, 1.0);
          if (fraction - reported >= 0.01) {
            reported = fraction;
            onProgress(AppUpdateProgress(AppUpdatePhase.downloading, fraction));
          }
        }
      }
    } finally {
      await sink.close();
    }
    return file;
  }

  Future<void> _verify(File file, ({String sha256, int size}) expected) async {
    final matches =
        await file.length() == expected.size &&
        (await sha256.bind(file.openRead()).first).toString() ==
            expected.sha256;
    if (!matches) {
      await file.delete();
      throw AppUpdateException(appStrings.appUpdateVerificationFailed);
    }
  }

  void _requireSuccess(int status) {
    if (status < 200 || status >= 300) {
      throw AppUpdateException(appStrings.appUpdateDownloadFailed(status));
    }
  }

  // ---- Platform installs ---------------------------------------------------

  Future<void> _ensureAndroidMayInstall() async {
    final allowed = await _androidChannel.invokeMethod<bool>(
      'canRequestPackageInstalls',
    );
    if (allowed == true) return;
    await _androidChannel.invokeMethod<void>('openInstallUnknownAppsSettings');
    throw AppUpdateException(appStrings.allowInstallUnknownAppsForNeoagent);
  }

  Future<AppUpdateHandoff> _installAndroid(File apk) async {
    final launched = await _androidChannel.invokeMethod<bool>(
      'installApk',
      <String, dynamic>{'apkPath': apk.path},
    );
    if (launched != true) {
      throw AppUpdateException(appStrings.androidPackageInstallerCouldNotBe);
    }
    return AppUpdateHandoff.systemInstaller;
  }

  /// The Inno Setup installer elevates itself, closes this app through the
  /// Restart Manager and, asked with /RELAUNCH=1, starts it again.
  Future<AppUpdateHandoff> _installWindows(File setup) async {
    await Process.start(setup.path, const <String>[
      '/SILENT',
      '/SUPPRESSMSGBOXES',
      '/NORESTART',
      '/CLOSEAPPLICATIONS',
      '/RELAUNCH=1',
    ], mode: ProcessStartMode.detached);
    return AppUpdateHandoff.quitToFinish;
  }

  /// Copies the new bundle next to the running one, then swaps them once this
  /// app has quit. A bundle it cannot write to (a read-only or translocated
  /// location) gets the disk image opened instead.
  Future<AppUpdateHandoff> _installMacOS(File dmg) async {
    final bundle = _runningMacBundle();
    final parent = bundle?.parent;
    if (bundle == null || parent == null || !await _writable(parent)) {
      await _run('open', <String>[dmg.path]);
      return AppUpdateHandoff.systemInstaller;
    }
    final mount = await Directory.systemTemp.createTemp('neoagent-update-');
    await _run('hdiutil', <String>[
      'attach', dmg.path, '-nobrowse', '-readonly', '-noautoopen', //
      '-mountpoint', mount.path,
    ]);
    final staged = '${parent.path}/.neoagent-update.app';
    try {
      final source = mount
          .listSync()
          .whereType<Directory>()
          .firstWhere((entry) => entry.path.endsWith('.app'));
      if (Directory(staged).existsSync()) {
        Directory(staged).deleteSync(recursive: true);
      }
      await _run('ditto', <String>[source.path, staged]);
    } finally {
      await _run('hdiutil', <String>['detach', mount.path, '-quiet']);
    }
    await _swapAfterExit(
      replace: bundle.path,
      staged: staged,
      relaunch: 'open "\$2"',
    );
    return AppUpdateHandoff.quitToFinish;
  }

  /// An AppImage is replaced in place; installed packages go to the desktop's
  /// software installer, which needs the user's password anyway.
  Future<AppUpdateHandoff> _installLinux(File download) async {
    final appImage = _appImage;
    if (appImage == null || !download.path.toLowerCase().endsWith('.appimage')) {
      await _run('xdg-open', <String>[download.path]);
      return AppUpdateHandoff.systemInstaller;
    }
    final staged = '$appImage.update';
    await download.copy(staged);
    await _run('chmod', <String>['755', staged]);
    await _swapAfterExit(
      replace: appImage,
      staged: staged,
      relaunch: 'nohup "\$2" >/dev/null 2>&1 &',
    );
    return AppUpdateHandoff.quitToFinish;
  }

  Directory? _runningMacBundle() {
    var directory = File(Platform.resolvedExecutable).parent;
    while (directory.path != directory.parent.path) {
      if (directory.path.endsWith('.app')) return directory;
      directory = directory.parent;
    }
    return null;
  }

  Future<bool> _writable(Directory directory) async {
    try {
      final probe = File('${directory.path}/.neoagent-update-probe');
      await probe.writeAsString('');
      await probe.delete();
      return true;
    } on FileSystemException {
      return false;
    }
  }

  /// Waits in a detached shell for this process to exit, moves [staged] over
  /// [replace] and starts the result.
  Future<void> _swapAfterExit({
    required String replace,
    required String staged,
    required String relaunch,
  }) async {
    final script =
        'while kill -0 "\$1" 2>/dev/null; do sleep 0.2; done; '
        'rm -rf "\$2" && mv "\$3" "\$2" && $relaunch';
    await Process.start('/bin/sh', <String>[
      '-c', script, 'neoagent-update', '$pid', replace, staged, //
    ], mode: ProcessStartMode.detached);
  }

  Future<void> _run(String executable, List<String> arguments) async {
    final result = await Process.run(executable, arguments);
    if (result.exitCode != 0) {
      throw AppUpdateException(
        appStrings.appUpdateInstallFailed(
          '$executable: ${'${result.stderr}'.trim()}',
        ),
      );
    }
  }
}
