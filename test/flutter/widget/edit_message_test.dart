import 'package:flutter/gestures.dart';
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

  /// With a mouse, which has to be on the message for its foot to show.
  Future<void> tapEdit(WidgetTester tester, Finder button) async {
    final mouse = await tester.createGesture(kind: PointerDeviceKind.mouse);
    await mouse.addPointer(location: tester.getCenter(button));
    addTearDown(mouse.removePointer);
    await tester.pumpAndSettle();
    await tester.tap(button, kind: PointerDeviceKind.mouse);
  }

  testWidgets('an edited message takes the chat back to there', (tester) async {
    await show(tester);
    expect(edit, findsNWidgets(2), reason: 'only on what the user wrote');
    await tester.enterText(find.byType(TextField), 'half a thought');

    await tapEdit(tester, edit.last);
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
    await tapEdit(tester, edit.first);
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
    await tapEdit(tester, edit.last);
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

  testWidgets('time and buttons show only while a message is pointed at', (
    tester,
  ) async {
    await show(tester);
    final rome = find.text('Rome', findRichText: true);
    List<double> shown() => tester
        .widgetList<AnimatedOpacity>(
          find.ancestor(
            of: find.byTooltip('Copy'),
            matching: find.byType(AnimatedOpacity),
          ),
        )
        .map((widget) => widget.opacity)
        .toList();
    expect(shown(), <double>[0, 0, 0, 0]);
    final place = tester.getTopLeft(rome);

    final mouse = await tester.createGesture(kind: PointerDeviceKind.mouse);
    await mouse.addPointer(location: tester.getCenter(rome));
    await tester.pumpAndSettle();
    expect(shown(), <double>[0, 0, 1, 0]);
    expect(tester.getTopLeft(rome), place, reason: 'nothing moves');
    await mouse.moveTo(tester.getCenter(find.byTooltip('Copy').at(2)));
    await tester.pumpAndSettle();
    expect(shown(), <double>[0, 0, 1, 0], reason: 'the way to the buttons');
    await mouse.down(tester.getCenter(find.byTooltip('Copy').at(2)));
    await mouse.up();
    await mouse.moveTo(Offset.zero);
    await tester.pump(const Duration(seconds: 3));
    expect(shown(), <double>[0, 0, 0, 0]);
    await mouse.removePointer();

    // A finger taps the message, and anywhere else to put them away.
    await tester.tap(rome);
    await tester.pumpAndSettle();
    expect(shown(), <double>[0, 0, 1, 0]);
    await tester.tap(find.text('Where to?', findRichText: true));
    await tester.pumpAndSettle();
    expect(shown(), <double>[0, 1, 0, 0]);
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
