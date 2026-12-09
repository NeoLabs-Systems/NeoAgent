@TestOn('mac-os || linux')
library;

import 'dart:io';

import 'package:flutter_test/flutter_test.dart';
import 'package:neoagent_flutter/src/desktop_background_processes.dart';

void main() {
  late DesktopBackgroundProcesses processes;

  setUp(() {
    processes = DesktopBackgroundProcesses(
      invocation: (command) => (shell: '/bin/sh', args: <String>['-c', command]),
      workingDirectory: (_) async => Directory.systemTemp.path,
      startWait: const Duration(milliseconds: 400),
    );
  });

  tearDown(() => processes.stopAll());

  test('a process runs, answers input and stops', () async {
    final started = await processes.handle(<String, Object?>{
      'action': 'start',
      'command': r'echo ready; while read line; do echo "got $line"; done',
    });
    final id = started['id']! as String;
    expect(started['status'], 'running');
    expect(started['output'], contains('ready'));

    final again = await processes.handle({'action': 'read', 'id': id});
    expect(again['output'], isEmpty, reason: 'a read returns only new output');

    final replied = await processes.handle({
      'action': 'input',
      'id': id,
      'input': 'hello',
    });
    expect(replied['output'], contains('got hello'));

    final killed = await processes.handle({'action': 'kill', 'id': id});
    expect(killed['status'], 'stopped');
  });

  test('an ended process reports how it ended', () async {
    final ok = await processes.handle({'action': 'start', 'command': 'echo hi'});
    expect(ok['status'], 'exited');
    expect(ok['exitCode'], 0);

    final failed = await processes.handle({
      'action': 'start',
      'command': 'echo oops >&2; exit 3',
    });
    expect(failed['status'], 'failed');
    expect(failed['exitCode'], 3);
    expect(failed['output'], contains('oops'));

    final unknown = await processes.handle({'action': 'read', 'id': 'p99'});
    expect(unknown['error'], contains('No background process'));
  });
}
