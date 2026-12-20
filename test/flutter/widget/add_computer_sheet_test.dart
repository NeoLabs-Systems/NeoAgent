import 'dart:async';

import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:neoagent_flutter/features/computer_devices/add_computer_sheet.dart';
import 'package:neoagent_flutter/src/l10n/app_language.dart';

void main() {
  testWidgets('a late status from an expired code cannot finish its retry', (
    tester,
  ) async {
    final oldStatus = Completer<Map<String, dynamic>>();
    final freshStatus = Completer<Map<String, dynamic>>();
    final polled = <String>[];
    var started = 0;
    var connected = 0;

    await tester.pumpWidget(
      MaterialApp(
        home: Scaffold(
          body: AddComputerSheet(
            start: () async {
              started++;
              if (started == 1) {
                return <String, dynamic>{
                  'code': 'old-fixture',
                  'command': 'old fixture command',
                  'expiresAt': DateTime.utc(2000).toIso8601String(),
                };
              }
              return const <String, dynamic>{
                'code': 'fresh-fixture',
                'command': 'fresh fixture command',
              };
            },
            status: (code) {
              polled.add(code);
              return code == 'old-fixture'
                  ? oldStatus.future
                  : freshStatus.future;
            },
            onConnected: () => connected++,
          ),
        ),
      ),
    );
    await tester.pump();
    await tester.pump(const Duration(milliseconds: 350));
    expect(polled, ['old-fixture']);

    // The local countdown expires before that status response arrives.
    await tester.pump(const Duration(milliseconds: 650));
    await tester.pump(const Duration(milliseconds: 180));
    await tester.tap(find.widgetWithText(FilledButton, appStrings.pairNewCode));
    await tester.pump();
    await tester.pump(const Duration(milliseconds: 350));
    expect(polled, ['old-fixture', 'fresh-fixture']);

    oldStatus.complete({
      'status': 'used',
      'device': {'name': 'Old fixture computer'},
    });
    await tester.pump();
    expect(connected, 0);
    expect(find.textContaining(appStrings.addComputerWaiting), findsOneWidget);

    freshStatus.complete({
      'status': 'used',
      'device': {'name': 'Fresh fixture computer'},
    });
    await tester.pump();
    expect(connected, 1);
    expect(
      find.text(appStrings.mcpAppConnected('Fresh fixture computer')),
      findsOneWidget,
    );
    await tester.pumpWidget(const SizedBox.shrink());
  });
}
