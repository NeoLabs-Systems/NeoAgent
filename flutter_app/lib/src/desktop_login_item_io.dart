import 'dart:io';

/// Runs a command and reports its exit code.
typedef LoginItemRunner =
    Future<int> Function(String executable, List<String> arguments);

/// Starts the desktop app when the user logs in, without a window: one
/// per-user entry in the form each system reads. macOS gets a LaunchAgent,
/// Windows a value under the Run key, Linux an XDG autostart file. Nothing
/// here needs administrator rights.
class DesktopLoginItem {
  DesktopLoginItem({
    String? operatingSystem,
    Map<String, String>? environment,
    String? executable,
    LoginItemRunner? run,
  }) : _os = operatingSystem ?? Platform.operatingSystem,
       _env = environment ?? Platform.environment,
       _executable = executable,
       _run = run ?? _runProcess;

  /// A launch from the login item carries this argument (Windows, Linux) or
  /// the environment variable (macOS, where launchd sets it).
  static const String backgroundArgument = '--background';
  static const String backgroundEnvironment = 'NEOAGENT_BACKGROUND_LAUNCH';

  static const String _macLabel = 'com.neoagent.desktop';
  static const String _windowsKey =
      r'HKCU\Software\Microsoft\Windows\CurrentVersion\Run';
  static const String _windowsValue = 'NeoAgent';

  final String _os;
  final Map<String, String> _env;
  final String? _executable;
  final LoginItemRunner _run;

  bool get supported => _os == 'macos' || _os == 'windows' || _os == 'linux';

  bool launchedInBackground(List<String> arguments) =>
      arguments.contains(backgroundArgument) ||
      _env[backgroundEnvironment] == '1';

  /// The program the entry starts: the AppImage itself rather than its
  /// mount point, which changes on every run.
  String get executable {
    final appImage = _env['APPIMAGE'];
    if (_os == 'linux' && appImage != null && appImage.isNotEmpty) {
      return appImage;
    }
    return _executable ?? Platform.resolvedExecutable;
  }

  String get _home => _env['HOME'] ?? _env['USERPROFILE'] ?? '';

  File get _macAgent => File('$_home/Library/LaunchAgents/$_macLabel.plist');

  File get _linuxAutostart {
    final config = _env['XDG_CONFIG_HOME'];
    final base = config != null && config.isNotEmpty
        ? config
        : '$_home/.config';
    return File('$base/autostart/neoagent.desktop');
  }

  Future<bool> isEnabled() async {
    switch (_os) {
      case 'macos':
        return _macAgent.existsSync();
      case 'linux':
        return _linuxAutostart.existsSync();
      case 'windows':
        return await _run('reg', <String>[
              'query',
              _windowsKey,
              '/v',
              _windowsValue,
            ]) ==
            0;
    }
    return false;
  }

  Future<void> setEnabled(bool enabled) async {
    switch (_os) {
      case 'macos':
        await _writeOrDelete(_macAgent, enabled ? macLaunchAgent() : null);
      case 'linux':
        await _writeOrDelete(
          _linuxAutostart,
          enabled ? linuxAutostartEntry() : null,
        );
      case 'windows':
        final code = enabled
            ? await _run('reg', <String>[
                'add',
                _windowsKey,
                '/v',
                _windowsValue,
                '/t',
                'REG_SZ',
                '/d',
                '"$executable" $backgroundArgument',
                '/f',
              ])
            : await _run('reg', <String>[
                'delete',
                _windowsKey,
                '/v',
                _windowsValue,
                '/f',
              ]);
        // Deleting a value that is not there is already the wanted state.
        if (code != 0 && (enabled || await isEnabled())) {
          throw const FileSystemException(
            'The Windows login entry could not be changed.',
          );
        }
    }
  }

  /// Points an existing entry at this copy of the app, which may have moved
  /// or been updated since the entry was made.
  Future<void> refresh() async {
    if (await isEnabled()) await setEnabled(true);
  }

  String macLaunchAgent() =>
      '''
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>Label</key>
  <string>$_macLabel</string>
  <key>ProgramArguments</key>
  <array>
    <string>${_xml(executable)}</string>
  </array>
  <key>EnvironmentVariables</key>
  <dict>
    <key>$backgroundEnvironment</key>
    <string>1</string>
  </dict>
  <key>RunAtLoad</key>
  <true/>
  <key>LimitLoadToSessionType</key>
  <string>Aqua</string>
  <key>ProcessType</key>
  <string>Interactive</string>
</dict>
</plist>
''';

  String linuxAutostartEntry() =>
      '''
[Desktop Entry]
Type=Application
Name=NeoAgent
Exec="${_desktopEntryQuoted(executable)}" $backgroundArgument
NoDisplay=true
X-GNOME-Autostart-enabled=true
''';

  static Future<void> _writeOrDelete(File file, String? content) async {
    if (content == null) {
      if (file.existsSync()) await file.delete();
      return;
    }
    await file.parent.create(recursive: true);
    final temporary = File('${file.path}.tmp');
    await temporary.writeAsString(content, flush: true);
    await temporary.rename(file.path);
  }

  static String _xml(String value) => value
      .replaceAll('&', '&amp;')
      .replaceAll('<', '&lt;')
      .replaceAll('>', '&gt;')
      .replaceAll('"', '&quot;');

  /// Escapes a quoted argument of a desktop entry's Exec key.
  static String _desktopEntryQuoted(String value) =>
      value.replaceAllMapped(RegExp(r'["`$\\]'), (match) => '\\${match[0]}');

  static Future<int> _runProcess(
    String executable,
    List<String> arguments,
  ) async {
    try {
      final result = await Process.run(executable, arguments);
      return result.exitCode;
    } on ProcessException {
      return -1;
    }
  }
}
