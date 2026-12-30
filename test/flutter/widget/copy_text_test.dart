import 'package:flutter/gestures.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:neoagent_flutter/main.dart';
import 'package:neoagent_flutter/src/backend_client.dart';
import 'package:neoagent_flutter/src/health_bridge.dart';
import 'package:neoagent_flutter/src/markable_text.dart';

/// What the app put on the clipboard.
List<String> _clipboard(WidgetTester tester) {
  final copied = <String>[];
  tester.binding.defaultBinaryMessenger.setMockMethodCallHandler(
    SystemChannels.platform,
    (call) async {
      if (call.method == 'Clipboard.setData') {
        copied.add((call.arguments as Map)['text'] as String);
      }
      return null;
    },
  );
  addTearDown(
    () => tester.binding.defaultBinaryMessenger.setMockMethodCallHandler(
      SystemChannels.platform,
      null,
    ),
  );
  return copied;
}

void main() {
  testWidgets('every message has a button that copies it', (tester) async {
    final copied = _clipboard(tester);
    final controller = NeoAgentController(
      backendClient: BackendClient(),
      healthBridge: HealthBridge(),
    );
    addTearDown(controller.dispose);
    controller.chatMessages = <ChatEntry>[
      for (final (role, content) in <(String, String)>[
        ('user', 'Is it **up**?'),
        ('assistant', 'Yes:\n\n- all `green`'),
      ])
        ChatEntry(
          id: role,
          role: role,
          content: content,
          platform: 'web',
          createdAt: DateTime.utc(2026, 8, 9, 10),
        ),
    ];
    await tester.pumpWidget(
      MaterialApp(
        home: Scaffold(body: ChatPanel(controller: controller)),
      ),
    );
    await tester.pump();

    expect(find.byTooltip('Copy'), findsNWidgets(2));
    await tester.tap(find.textContaining('Yes:', findRichText: true));
    await tester.pumpAndSettle();
    await tester.tap(find.byTooltip('Copy').last);
    await tester.pump();
    expect(copied, <String>['Yes:\n\n- all `green`']);
    expect(find.byTooltip('Copied'), findsOneWidget);
    await tester.pump(const Duration(seconds: 3));
    expect(find.byTooltip('Copy'), findsNWidgets(2));
  });

  testWidgets('a code block is copied without the text around it', (
    tester,
  ) async {
    final copied = _clipboard(tester);
    final controller = NeoAgentController(
      backendClient: BackendClient(),
      healthBridge: HealthBridge(),
    );
    addTearDown(controller.dispose);
    controller.chatMessages = <ChatEntry>[
      ChatEntry(
        id: 'answer',
        role: 'assistant',
        content: 'Run:\n\n```sh\nneoagent status\nneoagent logs\n```\n\nDone?',
        platform: 'web',
        createdAt: DateTime.utc(2026, 8, 9, 10),
      ),
    ];
    await tester.pumpWidget(
      MaterialApp(
        home: Scaffold(body: ChatPanel(controller: controller)),
      ),
    );
    await tester.pump();

    expect(find.byTooltip('Copy'), findsNWidgets(2));
    await tester.tap(find.byTooltip('Copy').first);
    await tester.pump(const Duration(seconds: 3));
    expect(copied, <String>['neoagent status\nneoagent logs']);
  });

  testWidgets('text marked by touch in a browser can be copied', (
    tester,
  ) async {
    final copied = _clipboard(tester);
    await tester.pumpWidget(
      const MaterialApp(
        home: Scaffold(
          body: MarkableText(
            copyLabel: 'Copy',
            inBrowser: true,
            child: Center(child: Text('Remarkable')),
          ),
        ),
      ),
    );
    expect(find.text('Copy'), findsNothing);

    await tester.longPress(find.text('Remarkable'));
    await tester.pumpAndSettle();
    await tester.tap(find.widgetWithText(FilledButton, 'Copy'));
    await tester.pumpAndSettle();
    expect(copied, <String>['Remarkable']);
    expect(find.widgetWithText(FilledButton, 'Copy'), findsNothing);

    // A mouse has the browser's own menu and the keyboard.
    final text = tester.getRect(find.text('Remarkable'));
    final mouse = await tester.startGesture(
      text.centerLeft,
      kind: PointerDeviceKind.mouse,
    );
    await mouse.moveTo(text.centerRight);
    await mouse.up();
    await tester.pumpAndSettle();
    expect(find.widgetWithText(FilledButton, 'Copy'), findsNothing);
  });
}
