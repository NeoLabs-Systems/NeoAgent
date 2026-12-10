import 'package:flutter_test/flutter_test.dart';
import 'package:neoagent_flutter/src/app_update_source.dart';

// Finding, verifying and installing releases is tested in neolabs_flutter;
// NeoAgent only decides which of its APKs a build updates to.
void main() {
  const standard = 'neoagent-android-3.11.1-beta.23.apk';
  const phoneControl = 'neoagent-android-phone-control-3.11.1-beta.23.apk';
  const launcher = 'neoagent-android-launcher-3.11.1-beta.23.apk';

  bool accepts(String name, {bool launcherMode = false, bool phone = false}) =>
      isAndroidUpdateApk(name, launcherMode: launcherMode, phoneControl: phone);

  test('each Android build only updates to its own kind of APK', () {
    expect(accepts(standard), isTrue);
    expect(accepts(phoneControl), isFalse);
    expect(accepts(launcher), isFalse);

    expect(accepts(phoneControl, phone: true), isTrue);
    expect(accepts(standard, phone: true), isFalse);

    expect(accepts(launcher, launcherMode: true), isTrue);
    expect(accepts(standard, launcherMode: true), isFalse);
  });

  test('desktop installers are never taken for an APK', () {
    expect(accepts('neoagent-windows-x64-setup-3.11.1-beta.23.exe'), isFalse);
  });
}
