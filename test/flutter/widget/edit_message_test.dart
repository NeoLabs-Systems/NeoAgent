import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:neoagent_flutter/main.dart';

import '../support/chat_backend.dart';

void main() {
  setUpAll(mockChatPlugins);

  late ChatBackend backend;
  late NeoAgentController controller;

  Future<void> show(WidgetTester tester) async {
    tester.view.physicalSize = const Size(1000, 1200);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    backend = ChatBackend()
      ..chats.addAll(<Map<String, dynamic>>[
        chatJson('home', updatedAt: '2026-12-30 12:00:00'),
        chatJson('tg', platform: 'telegram'),
      ])
      ..history['home'] = <Map<String, dynamic>>[
        messageJson('user', 'Plan a trip'),
        messageJson('assistant', 'Where to?', id: 2),
        messageJson('user', 'Rome', id: 3),
        messageJson('assistant', 'Rome it is', id: 4),
      ]
      ..history['tg'] = <Map<String, dynamic>>[
        messageJson('user', 'Hi', id: 9),
      ];
    controller = await chatController(backend);
    await tester.pumpWidget(
      MaterialApp(
        home: Scaffold(
          body: ListenableBuilder(
            listenable: controller,
            builder: (context, _) => ChatPanel(
              key: ValueKey<String>(controller.chatPageKey),
              controller: controller,
            ),
          ),
        ),
      ),
    );
    await tester.pumpAndSettle();
  }

  final edit = find.byTooltip('Edit message');
  String typed(WidgetTester tester) =>
      tester.widget<TextField>(find.byType(TextField)).controller!.text;
  List<String> texts() =>
      controller.openChat.messages.map((entry) => entry.content).toList();
  Iterable<double> faded(WidgetTester tester) => tester
      .widgetList<Opacity>(find.byType(Opacity))
      .map((widget) => widget.opacity)
      .where((opacity) => opacity == 0.4);

  testWidgets('an edited message takes the chat back to there', (tester) async {
    await show(tester);
    expect(edit, findsNWidgets(2), reason: 'only on what the user wrote');
    await tester.enterText(find.byType(TextField), 'half a thought');

    await tester.tap(edit.last);
    await tester.pump();
    expect(typed(tester), 'Rome');
    expect(faded(tester), hasLength(2), reason: 'Rome and its answer go');
    await tester.enterText(find.byType(TextField), 'Lisbon');
    await tester.pumpAndSettle();
    await tester.tap(find.byTooltip('Send'));
    await tester.pump();
    await tester.pump();

    expect(backend.requests, contains('POST /api/chats/home/rewind'));
    expect(backend.sent.single.task, 'Lisbon');
    expect(texts(), <String>['Plan a trip', 'Where to?', 'Lisbon']);
    expect(faded(tester), isEmpty);
    expect(typed(tester), 'half a thought', reason: 'the draft is back');
    backend.sent.single.answer('Lisbon it is');
    await tester.pumpAndSettle();
    expect(texts().last, 'Lisbon it is');
  });

  testWidgets('cancelling changes nothing', (tester) async {
    await show(tester);
    await tester.tap(edit.first);
    await tester.pump();
    expect(faded(tester), hasLength(4));
    await tester.tap(find.byTooltip('Cancel'));
    await tester.pumpAndSettle();
    expect(typed(tester), isEmpty);
    expect(faded(tester), isEmpty);
    expect(texts(), hasLength(4));
    expect(backend.requests, isNot(contains('POST /api/chats/home/rewind')));
  });

  testWidgets('when the server cannot go back the text stays', (tester) async {
    await show(tester);
    await tester.tap(edit.last);
    await tester.pump();
    await tester.enterText(find.byType(TextField), 'Lisbon');
    await tester.pumpAndSettle();
    backend.history['home']!.clear();
    await tester.tap(find.byTooltip('Send'));
    await tester.pump();
    await tester.pump();
    expect(backend.sent, isEmpty);
    expect(typed(tester), 'Lisbon');
    expect(texts(), hasLength(4));
    expect(find.byType(SnackBar), findsOneWidget);
  });

  testWidgets('a run that is going does not take the edited message', (
    tester,
  ) async {
    await show(tester);
    final events = ServerEvents(controller);
    final chat = controller.openChat;
    const run = <String, dynamic>{'conversationId': 'home', 'runId': 'r1'};
    events
      ..send('run:start', run)
      ..send('run:tool_start', <String, dynamic>{...run, 'stepId': 's1'});
    expect(chat.sending, isTrue);
    await controller.rewindTo(chat.messages[2]);
    expect(chat.sending, isFalse);
    events.send('run:stopped', run);
    expect(texts(), <String>[
      'Plan a trip',
      'Where to?',
    ], reason: 'what still arrives of it leaves nothing behind');
  });

  testWidgets('messages of a messenger are changed there', (tester) async {
    await show(tester);
    await controller.openChatById('tg');
    await tester.pumpAndSettle();
    expect(find.text('Hi', findRichText: true), findsOneWidget);
    expect(edit, findsNothing);
  });

  testWidgets('a chat taken back on another device is read again', (
    tester,
  ) async {
    await show(tester);
    backend.history['home']!.removeRange(2, 4);
    ServerEvents(controller)
        .send('chat:rewound', <String, dynamic>{'conversationId': 'home'});
    await tester.pumpAndSettle();
    expect(texts(), <String>['Plan a trip', 'Where to?']);
  });
}
