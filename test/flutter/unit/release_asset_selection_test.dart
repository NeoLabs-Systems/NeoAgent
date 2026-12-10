import 'package:flutter_test/flutter_test.dart';
import 'package:neoagent_flutter/src/app_update_source.dart';

/// Picking a release asset by platform and architecture is covered by the
/// shared NeoLabs updater's tests. What NeoAgent adds is which of its three
/// APKs each Android build updates to.
void main() {
  const names = <String>[
    'neoagent-android-3.4.8.apk',
    'neoagent-android-phone-control-3.4.8.apk',
    'neoagent-android-launcher-3.4.8.apk',
    'neoagent-macos-arm64-3.4.8.dmg',
  ];

  List<String> pick({required bool launcher, required bool phoneControl}) =>
      names
          .where(
            (name) => isAndroidUpdateApk(
              name,
              launcherMode: launcher,
              phoneControl: phoneControl,
            ),
          )
          .toList();

  test('each Android build updates to its own APK', () {
    expect(pick(launcher: false, phoneControl: true), <String>[
      'neoagent-android-phone-control-3.4.8.apk',
    ]);
    expect(pick(launcher: false, phoneControl: false), <String>[
      'neoagent-android-3.4.8.apk',
    ]);
    expect(pick(launcher: true, phoneControl: true), <String>[
      'neoagent-android-launcher-3.4.8.apk',
    ]);
  });

  test('the update source leaves non-APK assets to the shared picker', () {
    final source = neoAgentUpdateSource(launcherMode: false);
    expect(source.acceptsAsset!('neoagent-macos-arm64-3.4.8.dmg'), isTrue);
    expect(
      source.acceptsAsset!('neoagent-android-launcher-3.4.8.apk'),
      isFalse,
    );
  });
}
