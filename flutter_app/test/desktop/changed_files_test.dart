import 'dart:io';

import 'package:flutter_test/flutter_test.dart';
import 'package:neoagent_flutter/src/desktop_companion_actions.dart';
import 'package:neoagent_flutter/src/desktop_screen_capture.dart';

void main() {
  test('finds what changed lately, not what programs keep', () async {
    final root = await Directory.systemTemp.createTemp('neoagent-changed-');
    addTearDown(() => root.delete(recursive: true));
    for (final path in <String>[
      'reports/q3.csv',
      '.cache/x',
      'node_modules/y',
      '.env',
    ]) {
      final file = File('${root.path}/$path');
      await file.create(recursive: true);
      await file.writeAsString('1234');
    }
    Future<List<Map<String, Object?>>> changed(Duration within) async {
      final answer =
          await DesktopCompanionActions(
            screenCapture: createDesktopScreenCapture(),
          ).changedFiles(
            path: '.',
            within: within,
            maxResults: 10,
            workspaceRoot: root.path,
          );
      return (answer['results']! as List).cast<Map<String, Object?>>();
    }

    final found = await changed(const Duration(minutes: 1));
    expect(found.single['path'], 'reports/q3.csv');
    expect(found.single['size'], 4);
    expect(DateTime.parse('${found.single['modifiedAt']}').isUtc, isTrue);
    expect(await changed(const Duration(minutes: -1)), isEmpty);
  });
}
