import 'dart:convert';

import 'package:flutter/foundation.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:neoagent_flutter/main.dart';

import '../support/chat_backend.dart';

const Size _desktop = Size(1440, 900);
const Size _phone = Size(390, 844);

Future<NeoAgentController> _pump(
  WidgetTester tester,
  ChatBackend backend,
  Size size,
) async {
  tester.view.physicalSize = size;
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.resetPhysicalSize);
  addTearDown(tester.view.resetDevicePixelRatio);
  mockChatPlugins();
  final controller = await chatController(backend);
  await tester.pumpWidget(
    MaterialApp(
      home: ListenableBuilder(
        listenable: controller,
        builder: (context, _) => HomeView(controller: controller),
      ),
    ),
  );
  await tester.pump();
  return controller;
}

/// As the server sends one: one choice of two, and a button.
const String _question = '''
{"version": "1.0", "createSurface": {"surfaceId": "s1",
 "catalogId": "https://a2ui.org/specification/v1_0/catalogs/basic/catalog.json",
 "components": [
  {"id": "root", "component": "Column", "children": ["q", "pick", "send"]},
  {"id": "q", "component": "Text", "text": "Which table?"},
  {"id": "pick", "component": "ChoicePicker", "value": {"@path": "/table"},
   "options": [{"label": "Window", "value": "window"},
               {"label": "Bar", "value": "bar"}]},
  {"id": "send", "component": "Button", "variant": "primary",
   "child": "sendLabel", "action": {"event": {"name": "answer",
   "context": {"table": {"@path": "/table"}}}}},
  {"id": "sendLabel", "component": "Text", "text": "Book"}],
 "dataModel": {"table": ["window"]}}}
''';

Finder _row(String id) => find.byKey(ValueKey<String>('chat-row-$id'));

Future<void> _settle(WidgetTester tester) async {
  // Spinners of working chats never settle.
  for (var i = 0; i < 8; i++) {
    await tester.pump(const Duration(milliseconds: 100));
  }
}

void main() {
  ChatBackend backend() => ChatBackend()
    ..chats.addAll(<Map<String, dynamic>>[
      chatJson('home', title: 'Home', updatedAt: '2026-12-30 13:00:00'),
      chatJson('trip', title: 'Trip to Rome', updatedAt: '2026-12-30 12:00:00'),
      chatJson('tax', title: 'Tax return', updatedAt: '2026-12-30 11:00:00'),
    ]);

  testWidgets('the sidebar lists the chats above the menu', (tester) async {
    final controller = await _pump(tester, backend(), _desktop);

    double top(Finder finder) => tester.getTopLeft(finder.first).dy;
    expect(top(_row('home')), lessThan(top(_row('trip'))));
    expect(top(_row('trip')), lessThan(top(_row('tax'))));
    expect(
      top(_row('tax')),
      lessThan(top(find.text(SidebarGroup.automation.label))),
    );

    // The rows lead back to the chat from any other page.
    controller.setSelectedSection(AppSection.devices);
    await _settle(tester);
    await tester.tap(_row('trip'));
    await _settle(tester);
    expect(controller.selectedSection, AppSection.chat);
    expect(controller.openChatSummary?.id, 'trip');
  });

  testWidgets('chats on messengers are read here and answered there', (
    tester,
  ) async {
    final server = backend()
      ..chats.add(chatJson('tg', platform: 'telegram', title: 'Family'))
      ..history['tg'] = <Map<String, dynamic>>[
        messageJson('user', 'Dinner?')..['platform'] = 'telegram',
        messageJson('assistant', 'At seven.', id: 2)..['platform'] = 'telegram',
      ];
    await _pump(tester, server, _desktop);
    final composer = find.descendant(
      of: find.byType(ChatPanel),
      matching: find.byType(EditableText),
    );
    expect(composer, findsOneWidget);
    expect(_row('tg'), findsNothing);

    await tester.tap(find.text('Messaging').first);
    await _settle(tester);
    await tester.tap(_row('tg'));
    await _settle(tester);
    expect(find.text('Dinner?'), findsOneWidget);
    expect(find.text('This chat is on Telegram. Reply there.'), findsOneWidget);
    // Nobody needs to be told with every message.
    expect(find.text('TELEGRAM'), findsNothing);
    expect(composer, findsNothing);
    expect(find.byTooltip('Call agent'), findsNothing);
    final menu = find.byIcon(Icons.more_horiz_rounded);
    expect(find.descendant(of: _row('tg'), matching: menu), findsNothing);
    expect(
      find.descendant(of: find.byType(ChatPanel), matching: menu),
      findsNothing,
    );

    await tester.tap(_row('home'));
    await _settle(tester);
    expect(composer, findsOneWidget);
  });

  testWidgets('every chat can be called from', (tester) async {
    final controller = await _pump(tester, backend(), _desktop);
    for (final open in <Future<void> Function()>[
      () => controller.openChatById('trip'),
      controller.openNewChat,
    ]) {
      await open();
      await _settle(tester);
      expect(find.byIcon(Icons.call_rounded), findsOneWidget);
    }
  });

  testWidgets('a draft stays with its chat', (tester) async {
    await _pump(tester, backend(), _desktop);
    final composer = find.descendant(
      of: find.byType(ChatPanel),
      matching: find.byType(EditableText),
    );
    String typed() => tester.widget<EditableText>(composer).controller.text;

    await tester.enterText(composer, 'half a thought');
    await tester.tap(_row('trip'));
    await _settle(tester);
    expect(typed(), isEmpty);
    await tester.enterText(composer, 'about Rome');

    await tester.tap(_row('home'));
    await _settle(tester);
    expect(typed(), 'half a thought');
    await tester.tap(_row('trip'));
    await _settle(tester);
    expect(typed(), 'about Rome');
  });

  testWidgets('a chat is where the user left it, the rest at its end', (
    tester,
  ) async {
    final server = backend();
    for (final id in <String>['home', 'trip']) {
      server.history[id] = <Map<String, dynamic>>[
        for (var i = 1; i < 50; i++)
          messageJson(i.isOdd ? 'user' : 'assistant', 'Line $i of $id', id: i),
      ];
    }
    final controller = await _pump(tester, server, _desktop);
    await controller.openChatById('trip');
    await _settle(tester);
    ScrollPosition position() => tester
        .state<ScrollableState>(
          find
              .descendant(
                of: find.byType(ChatPanel),
                matching: find.byWidgetPredicate(
                  (widget) =>
                      widget is Scrollable &&
                      widget.axisDirection == AxisDirection.down &&
                      widget.controller != null,
                ),
              )
              .first,
        )
        .position;
    expect(position().maxScrollExtent, greaterThan(400));
    expect(position().pixels, closeTo(position().maxScrollExtent, 2));

    position().jumpTo(300);
    await _settle(tester);
    await tester.tap(_row('tax'));
    await _settle(tester);
    await tester.tap(_row('trip'));
    await _settle(tester);
    expect(position().pixels, closeTo(300, 2));
  });

  testWidgets('a stream goes on while another chat is open', (tester) async {
    final controller = await _pump(tester, backend(), _desktop);
    final server = ServerEvents(controller);
    void send(String event, String content) =>
        server.send(event, <String, dynamic>{
          'runId': 'r1',
          'conversationId': 'home',
          'agentId': 'neo',
          'triggerSource': 'web',
          'content': content,
        });
    send('run:start', '');
    send('run:stream', 'Looking');
    await _settle(tester);
    await tester.tap(_row('trip'));
    await _settle(tester);
    send('run:stream', 'Looking at the numbers');
    await _settle(tester);
    expect(find.textContaining('Looking', findRichText: true), findsNothing);

    await tester.tap(_row('home'));
    await _settle(tester);
    expect(
      find.textContaining('Looking at the numbers', findRichText: true),
      findsOneWidget,
    );
    send('run:complete', 'Done.');
    await _settle(tester);
  });

  testWidgets('a chat that waits stands out, also for screen readers', (
    tester,
  ) async {
    final semantics = tester.ensureSemantics();
    final server = backend()
      ..chats.addAll(<Map<String, dynamic>>[
        chatJson('ada-home', agentId: 'ada', title: 'Home', state: 'question'),
        chatJson('run', title: 'Report', state: 'running'),
        chatJson('news', title: 'Garden', unread: true),
      ]);
    final controller = await _pump(tester, server, _desktop);

    expect(find.text('Waiting for you'), findsOneWidget);
    expect(
      find.bySemanticsLabel('Home · Ada, Has a question for you'),
      findsOneWidget,
    );
    expect(find.bySemanticsLabel('Report, Working'), findsOneWidget);
    expect(find.bySemanticsLabel('Garden, New reply'), findsOneWidget);

    await tester.tap(_row('ada-home'));
    await _settle(tester);
    expect(controller.selectedAgentId, 'ada');
    expect(find.text('Waiting for you'), findsNothing);
    semantics.dispose();
  });

  testWidgets('every chat can be deleted', (tester) async {
    final server = backend();
    final controller = await _pump(tester, server, _desktop);
    Future<void> openMenu(String id) async {
      await tester.tap(
        find.descendant(
          of: _row(id),
          matching: find.byIcon(Icons.more_horiz_rounded),
        ),
      );
      await _settle(tester);
    }

    await openMenu('trip');
    await tester.tap(find.text('Delete'));
    await _settle(tester);
    expect(find.text('Delete Trip to Rome?'), findsOneWidget);
    await tester.tap(find.widgetWithText(FilledButton, 'Delete'));
    await _settle(tester);
    expect(server.requests, contains('DELETE /api/chats/trip'));
    expect(controller.chats['trip'], isNull);
    expect(_row('trip'), findsNothing);
  });

  testWidgets('a chat gets the name the user gives it', (tester) async {
    await _pump(tester, backend(), _desktop);
    await tester.tap(
      find.descendant(
        of: _row('tax'),
        matching: find.byIcon(Icons.more_horiz_rounded),
      ),
    );
    await _settle(tester);
    await tester.tap(find.text('Rename'));
    await _settle(tester);
    await tester.enterText(
      find.descendant(
        of: find.byType(AlertDialog),
        matching: find.byType(EditableText),
      ),
      'Taxes 2026',
    );
    await tester.pump();
    await tester.tap(find.text('Save'));
    await _settle(tester);
    expect(find.text('Taxes 2026'), findsOneWidget);
  });

  testWidgets('a phone has the chats in a drawer', (tester) async {
    final server = backend()
      ..chats.add(chatJson('ask', title: 'Flat', state: 'question'));
    final controller = await _pump(tester, server, _phone);
    expect(find.byType(Drawer), findsNothing);
    // Over the composer, for a user who does not open the drawer.
    expect(find.text('Flat has a question for you'), findsOneWidget);

    await tester.tap(find.byTooltip('Chats, 1 chat is waiting for you'));
    await _settle(tester);
    expect(find.byType(Drawer), findsOneWidget);
    expect(tester.getSize(_row('trip')).height, greaterThanOrEqualTo(44));

    await tester.tap(_row('trip'));
    await _settle(tester);
    expect(find.byType(Drawer), findsNothing);
    expect(controller.openChatSummary?.id, 'trip');
  });

  testWidgets('the composer fits a phone while a run works', (tester) async {
    // A browser on a computer, made as narrow as a phone.
    debugDefaultTargetPlatformOverride = TargetPlatform.macOS;
    final controller = await _pump(tester, backend(), const Size(360, 780));
    final server = ServerEvents(controller);
    final run = <String, dynamic>{
      'runId': 'r1',
      'conversationId': 'home',
      'agentId': 'neo',
      'triggerSource': 'web',
    };
    server
      ..send('run:start', run)
      ..send('run:usage', <String, dynamic>{
        ...run,
        'generation': <String, dynamic>{
          'tokensPerSecond': 133.3,
          'cacheHitRate': 0.9,
        },
      });
    await _settle(tester);
    expect(tester.takeException(), isNull);
    server.send('run:complete', <String, dynamic>{...run, 'content': 'Done.'});
    await _settle(tester);
    expect(tester.takeException(), isNull);
    debugDefaultTargetPlatformOverride = null;
  });

  testWidgets('a question can be answered by picking a choice', (tester) async {
    final controller = await _pump(tester, backend(), _desktop);
    ServerEvents(controller).send('run:complete', <String, dynamic>{
      'runId': 'r1',
      'conversationId': 'home',
      'content': 'Which table?',
      'a2ui': jsonDecode(_question),
    });
    await _settle(tester);
    expect(tester.takeException(), isNull);
    expect(find.text('Window'), findsOneWidget);
    await tester.tap(find.text('Bar'));
    await _settle(tester);
    expect(tester.takeException(), isNull);
  });

  testWidgets('many chats scroll and leave the menu in its place', (
    tester,
  ) async {
    final server = ChatBackend()
      ..chats.add(
        chatJson('home', title: 'Home', updatedAt: '2026-12-30 11:00:00'),
      )
      ..chats.addAll(<Map<String, dynamic>>[
        for (var i = 10; i < 50; i++)
          chatJson('c$i', title: 'Chat $i', updatedAt: '2026-12-30 10:00:$i'),
      ]);
    await _pump(tester, server, const Size(1440, 700));
    final menu = find.text(SidebarGroup.automation.label);
    final before = tester.getTopLeft(menu);
    expect(before.dy, greaterThan(350));

    await tester.dragUntilVisible(
      _row('c10'),
      find.ancestor(of: _row('home'), matching: find.byType(ListView)),
      const Offset(0, -300),
    );
    await _settle(tester);
    expect(tester.getTopLeft(menu), before);

    // An open group stays within its share of a low window.
    await tester.tap(menu);
    await _settle(tester);
    expect(tester.takeException(), isNull);
    expect(tester.getBottomLeft(_row('c10')).dy, greaterThan(150));
  });
}
