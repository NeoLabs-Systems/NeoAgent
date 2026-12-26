import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:neoagent_flutter/features/computer_devices/cloud_sandbox.dart';

const Map<String, Object?> _running = <String, Object?>{
  'connected': true,
  'state': 'ready',
  'control': <String, Object?>{'ownerType': 'agent'},
  'sandbox': <String, Object?>{'cpu': 2, 'memoryMb': 512, 'idleSeconds': 900},
};

Future<void> _pumpRow(
  WidgetTester tester,
  Object? json, {
  Future<void> Function()? onStop,
  VoidCallback? onManage,
}) => tester.pumpWidget(
  MaterialApp(
    home: Scaffold(
      body: CloudSandboxRow(
        sandbox: CloudSandbox.fromJson(json),
        busy: false,
        readyColor: Colors.green,
        pendingColor: Colors.orange,
        onStop: onStop ?? () async {},
        onManage: onManage ?? () {},
      ),
    ),
  ),
);

void main() {
  test('a server without sandboxes reports none', () {
    for (final raw in <Object?>[null, 'x', const <String, Object?>{}]) {
      final sandbox = CloudSandbox.fromJson(raw);
      expect(sandbox.connected, isFalse);
      expect(sandbox.usable, isFalse);
    }
  });

  test('says why NeoRouter gives no sandboxes', () {
    for (final (reason, says) in const <(String, String)>[
      ('off', 'turned off in NeoRouter'),
      ('not_allowed', 'may not use sandboxes yet'),
      ('unsupported', 'has no sandboxes'),
    ]) {
      final sandbox = CloudSandbox.fromJson(<String, Object?>{
        'connected': true,
        'state': 'stopped',
        'refused': reason,
        'lastError': 'raw',
      });
      expect(sandbox.usable, isFalse);
      expect(sandbox.statusLine, contains(says));
    }
  });

  testWidgets('stopping asks first, since it deletes the files', (
    tester,
  ) async {
    var stops = 0;
    await _pumpRow(tester, _running, onStop: () async => stops++);
    expect(
      find.text('Running · 2 CPU · 0.5 GB RAM · deleted after 15 min idle'),
      findsOneWidget,
    );
    expect(find.text('Agent active'), findsOneWidget);

    await tester.tap(find.text('Stop'));
    await tester.pumpAndSettle();
    expect(find.textContaining('deletes the sandbox'), findsOneWidget);
    await tester.tap(find.text('Cancel'));
    await tester.pumpAndSettle();
    expect(stops, 0);

    await tester.tap(find.text('Stop'));
    await tester.pumpAndSettle();
    await tester.tap(find.widgetWithText(FilledButton, 'Stop'));
    await tester.pumpAndSettle();
    expect(stops, 1);
  });

  testWidgets('without a sandbox there is nothing to stop', (tester) async {
    var opened = 0;
    await _pumpRow(tester, const <String, Object?>{
      'connected': true,
      'state': 'stopped',
    }, onManage: () => opened++);
    expect(find.text('Created with the first command'), findsOneWidget);
    expect(find.text('Stop'), findsNothing);
    await tester.tap(find.byTooltip('NeoRouter'));
    expect(opened, 1);
  });
}
