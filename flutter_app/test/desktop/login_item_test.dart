import 'dart:io';

import 'package:flutter_test/flutter_test.dart';
import 'package:neoagent_flutter/src/desktop_login_item_io.dart';

void main() {
  late Directory home;

  setUp(() => home = Directory.systemTemp.createTempSync('login-item-'));
  tearDown(() => home.deleteSync(recursive: true));

  DesktopLoginItem item(
    String os, {
    String executable = '/Apps/Neo Agent.app/Contents/MacOS/NeoAgent',
    Map<String, String> environment = const <String, String>{},
    LoginItemRunner? run,
  }) => DesktopLoginItem(
    operatingSystem: os,
    environment: <String, String>{'HOME': home.path, ...environment},
    executable: executable,
    run: run,
  );

  test(
    'macOS writes and removes a LaunchAgent that starts in the background',
    () async {
      final mac = item('macos');
      expect(await mac.isEnabled(), isFalse);
      await mac.setEnabled(true);
      final agent = File(
        '${home.path}/Library/LaunchAgents/com.neoagent.desktop.plist',
      );
      final plist = agent.readAsStringSync();
      expect(
        plist,
        contains(
          '<string>/Apps/Neo Agent.app/Contents/MacOS/NeoAgent</string>',
        ),
      );
      expect(plist, contains('<key>NEOAGENT_BACKGROUND_LAUNCH</key>'));
      expect(plist, contains('<key>RunAtLoad</key>'));
      expect(await mac.isEnabled(), isTrue);
      await mac.setEnabled(false);
      expect(agent.existsSync(), isFalse);
      // Turning off what is already off is fine.
      await mac.setEnabled(false);
    },
  );

  test('the LaunchAgent escapes the executable path', () {
    final plist = item('macos', executable: '/A&B/<Neo>').macLaunchAgent();
    expect(plist, contains('<string>/A&amp;B/&lt;Neo&gt;</string>'));
  });

  test(
    'Linux autostart runs the AppImage, quoted, with --background',
    () async {
      final linux = item(
        'linux',
        executable: '/tmp/.mount_x/neoagent',
        environment: <String, String>{
          'APPIMAGE': r'/home/me/Apps/Neo "$Agent".AppImage',
        },
      );
      await linux.setEnabled(true);
      final entry = File(
        '${home.path}/.config/autostart/neoagent.desktop',
      ).readAsStringSync();
      expect(
        entry,
        contains(r'Exec="/home/me/Apps/Neo \"\$Agent\".AppImage" --background'),
      );
      expect(await linux.isEnabled(), isTrue);
    },
  );

  test('Windows sets and clears the Run value', () async {
    final calls = <List<String>>[];
    var present = false;
    final windows = item(
      'windows',
      executable: r'C:\Program Files\NeoAgent\neoagent.exe',
      run: (executable, arguments) async {
        calls.add(<String>[executable, ...arguments]);
        switch (arguments.first) {
          case 'add':
            present = true;
            return 0;
          case 'delete':
            final existed = present;
            present = false;
            return existed ? 0 : 1;
        }
        return present ? 0 : 1;
      },
    );
    await windows.setEnabled(true);
    expect(
      calls.single,
      containsAllInOrder(<String>[
        'reg',
        'add',
        r'HKCU\Software\Microsoft\Windows\CurrentVersion\Run',
        '/v',
        'NeoAgent',
        '/t',
        'REG_SZ',
        '/d',
        r'"C:\Program Files\NeoAgent\neoagent.exe" --background',
      ]),
    );
    expect(await windows.isEnabled(), isTrue);
    await windows.setEnabled(false);
    expect(await windows.isEnabled(), isFalse);
    // A value that is already gone is not an error.
    await windows.setEnabled(false);
  });

  test('a login launch is recognised by argument or environment', () {
    expect(
      item('linux').launchedInBackground(<String>['--background']),
      isTrue,
    );
    expect(item('linux').launchedInBackground(const <String>[]), isFalse);
    expect(
      item(
        'macos',
        environment: <String, String>{'NEOAGENT_BACKGROUND_LAUNCH': '1'},
      ).launchedInBackground(const <String>[]),
      isTrue,
    );
  });

  test('refresh points an existing entry at this copy of the app', () async {
    await item('macos', executable: '/Old/NeoAgent').setEnabled(true);
    await item('macos', executable: '/New/NeoAgent').refresh();
    final plist = File(
      '${home.path}/Library/LaunchAgents/com.neoagent.desktop.plist',
    ).readAsStringSync();
    expect(plist, contains('/New/NeoAgent'));
    // No entry, nothing to refresh.
    await item('linux').refresh();
    expect(
      File('${home.path}/.config/autostart/neoagent.desktop').existsSync(),
      isFalse,
    );
  });
}
