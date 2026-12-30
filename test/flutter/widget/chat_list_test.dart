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
      chatJson('main', main: true),
      chatJson('trip', title: 'Trip to Rome', updatedAt: '2026-12-30 12:00:00'),
      chatJson('tax', title: 'Tax return', updatedAt: '2026-12-30 11:00:00'),
    ]);

  testWidgets('the sidebar lists the chats above the menu', (tester) async {
    final controller = await _pump(tester, backend(), _desktop);

    double top(Finder finder) => tester.getTopLeft(finder.first).dy;
    expect(top(_row('main')), lessThan(top(_row('trip'))));
    expect(top(_row('trip')), lessThan(top(_row('tax'))));
    expect(
      top(_row('tax')),
      lessThan(top(find.text(SidebarGroup.automation.label))),
    );

    await tester.tap(_row('trip'));
    await _settle(tester);
    expect(controller.openChatSummary?.id, 'trip');
  });

  testWidgets('the usage bar is left out of a new chat', (tester) async {
    final server = backend()
      ..history['trip'] = <Map<String, dynamic>>[messageJson('user', 'Hi')];
    final controller = await _pump(tester, server, _desktop);
    controller.usageAndLimits = AccountUsageAndLimits.fromJson(
      <String, dynamic>{
        'limits': <String, dynamic>{'fourHour': 1000, 'weekly': 5000},
      },
    );
    await tester.tap(find.text('New chat').first);
    await _settle(tester);
    expect(find.text('4-hour usage'), findsNothing);
    await tester.tap(_row('trip'));
    await _settle(tester);
    expect(find.text('4-hour usage'), findsOneWidget);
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

    await tester.tap(_row('main'));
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
    for (final id in <String>['', 'trip']) {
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
          'conversationId': 'main',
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

    await tester.tap(_row('main'));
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
        chatJson('ada-main', agentId: 'ada', main: true, state: 'question'),
        chatJson('run', title: 'Report', state: 'running'),
        chatJson('news', title: 'Garden', unread: true),
      ]);
    final controller = await _pump(tester, server, _desktop);

    expect(find.text('Waiting for you'), findsOneWidget);
    expect(
      find.bySemanticsLabel('Main chat · Ada, Has a question for you'),
      findsOneWidget,
    );
    expect(find.bySemanticsLabel('Report, Working'), findsOneWidget);
    expect(find.bySemanticsLabel('Garden, New reply'), findsOneWidget);

    await tester.tap(_row('ada-main'));
    await _settle(tester);
    expect(controller.selectedAgentId, 'ada');
    expect(find.text('Waiting for you'), findsNothing);
    semantics.dispose();
  });

  testWidgets('only a further chat can be deleted', (tester) async {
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

    await openMenu('main');
    expect(find.text('Rename'), findsOneWidget);
    expect(find.text('Delete'), findsNothing);
    await tester.tapAt(const Offset(900, 300));
    await _settle(tester);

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

  testWidgets('many chats scroll and leave the menu in its place', (
    tester,
  ) async {
    final server = ChatBackend()
      ..chats.add(chatJson('main', main: true))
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
      find.ancestor(of: _row('main'), matching: find.byType(ListView)),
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
