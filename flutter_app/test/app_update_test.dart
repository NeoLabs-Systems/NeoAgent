import 'package:flutter_test/flutter_test.dart';
import 'package:neoagent_flutter/src/app_update/app_version.dart';
import 'package:neoagent_flutter/src/app_update/release.dart';

Map<String, Object?> _asset(String name) => <String, Object?>{
  'name': name,
  'browser_download_url': 'https://example.test/$name',
  'size': 10,
};

Map<String, Object?> _release(
  String tag, {
  bool prerelease = true,
  List<String> assets = const <String>[],
}) => <String, Object?>{
  'tag_name': 'v$tag',
  'prerelease': prerelease,
  'html_url': 'https://example.test/$tag',
  'assets': <Object?>[for (final name in assets) _asset(name)],
};

bool _windowsSetup(String name) => name.endsWith('.exe') && name.contains('setup');

void main() {
  group('isNewerVersion', () {
    test('orders betas before their release and by number', () {
      expect(isNewerVersion('3.11.1-beta.23', '3.11.1-beta.22'), isTrue);
      expect(isNewerVersion('3.11.1-beta.10', '3.11.1-beta.9'), isTrue);
      expect(isNewerVersion('3.11.1', '3.11.1-beta.22'), isTrue);
      expect(isNewerVersion('3.11.1-beta.22', '3.11.1'), isFalse);
      expect(isNewerVersion('v3.11.1-beta.22', '3.11.1-beta.22'), isFalse);
      expect(isNewerVersion('3.12.0-beta.1', '3.11.9'), isTrue);
    });
  });

  group('AppReleaseInfo.fromGithub', () {
    test('picks the setup for this architecture and the signed manifest', () {
      final release = AppReleaseInfo.fromGithub(
        _release(
          '3.11.1-beta.22',
          assets: <String>[
            'neoagent-cli-windows-x64-3.11.1-beta.22.exe',
            'neoagent-windows-arm64-setup-3.11.1-beta.22.exe',
            'neoagent-windows-x64-setup-3.11.1-beta.22.exe',
            'neoagent-release-manifest-3.11.1-beta.22.json',
            'neoagent-release-manifest-3.11.1-beta.22.json.sig',
          ],
        ),
        channel: 'beta',
        matchers: <bool Function(String)>[_windowsSetup],
        architecture: 'x64',
      )!;
      expect(release.version, '3.11.1-beta.22');
      expect(release.asset.name, 'neoagent-windows-x64-setup-3.11.1-beta.22.exe');
      expect(release.manifest?.name, 'neoagent-release-manifest-3.11.1-beta.22.json');
      expect(release.manifestSignature?.name, endsWith('.json.sig'));
    });

    test('keeps the stable channel off prereleases', () {
      expect(
        AppReleaseInfo.fromGithub(
          _release('3.11.1-beta.22', assets: <String>['neoagent-windows-x64-setup-3.11.1-beta.22.exe']),
          channel: 'stable',
          matchers: <bool Function(String)>[_windowsSetup],
          architecture: 'x64',
        ),
        isNull,
      );
    });

    test('skips releases without an installable asset', () {
      expect(
        AppReleaseInfo.fromGithub(
          _release('3.11.1-beta.22', assets: <String>['neoagent-cli-windows-x64-3.11.1-beta.22.exe']),
          channel: 'beta',
          matchers: <bool Function(String)>[_windowsSetup],
          architecture: 'x64',
        ),
        isNull,
      );
    });
  });
}
