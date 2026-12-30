import 'package:flutter_test/flutter_test.dart';
import 'package:neoagent_flutter/main.dart';
import 'package:neoagent_flutter/src/backend_client.dart';
import 'package:neoagent_flutter/src/chats/chat_list.dart';

import '../support/chat_backend.dart';

List<String> _texts(ChatSession chat) =>
    chat.messages.map((entry) => entry.content).toList();

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();
  setUpAll(mockChatPlugins);

  late ChatBackend backend;
  late NeoAgentController controller;
  late ServerEvents server;

  setUp(() async {
    backend = ChatBackend()
      ..chats.addAll(<Map<String, dynamic>>[
        chatJson('main', main: true),
        chatJson('trip', title: 'Trip', updatedAt: '2026-12-30 11:00:00'),
        chatJson('ada-main', agentId: 'ada', main: true),
      ]);
    controller = await chatController(backend);
    server = ServerEvents(controller);
  });

  void run(String event, String runId, String chat, [Map<String, dynamic>? more]) =>
      server.send(event, <String, dynamic>{
        'runId': runId,
        'conversationId': chat,
        'agentId': 'neo',
        'triggerSource': 'web',
        ...?more,
      });

  test('two chats of an agent work at once, each answer in its own', () async {
    final main = controller.openChat;
    final first = controller.sendMessage('long task');
    await controller.openChatById('trip');
    final trip = controller.openChat;
    final second = controller.sendMessage('short task');
    await pumpEventQueue();

    expect(backend.sent.map((task) => task.conversationId), <String>['', 'trip']);
    expect(main.sending && trip.sending, isTrue);

    backend.sent[1].answer('short answer');
    await second;
    expect(trip.sending, isFalse);
    expect(main.sending, isTrue);
    expect(_texts(trip), <String>['short task', 'short answer']);

    backend.sent[0].answer('long answer');
    await first;
    expect(_texts(main), <String>['long task', 'long answer']);
    expect(_texts(trip), <String>['short task', 'short answer']);
  });

  test('run events reach the chat they name, whichever is open', () async {
    await controller.openChatById('trip');
    final trip = controller.openChat;
    await controller.showMainChat();
    final main = controller.openChat;

    run('run:start', 'r1', 'main');
    run('run:start', 'r2', 'trip');
    run('run:stream', 'r1', 'main', <String, dynamic>{'content': 'one'});
    run('run:stream', 'r2', 'trip', <String, dynamic>{'content': 'two'});
    expect((main.run?.streaming, trip.run?.streaming), ('one', 'two'));
    expect(controller.streamingAssistant, 'one');

    run('run:complete', 'r2', 'trip', <String, dynamic>{'content': 'two done'});
    expect(_texts(trip), <String>['two done']);
    expect(trip.sending, isFalse);
    expect(main.sending, isTrue);
    expect(main.run?.streaming, 'one');

    run('run:stopped', 'r1', 'main');
    expect(main.sending, isFalse);
    expect(_texts(main), isEmpty);
  });

  test('conversations no chat shows change no chat', () {
    run('run:stream', 'r9', 'discord', <String, dynamic>{'content': 'x'});
    run('run:complete', 'r9', 'discord', <String, dynamic>{'content': 'x'});
    expect(controller.streamingAssistant, isEmpty);
    expect(controller.chatMessages, isEmpty);
  });

  test('clearing a chat leaves the others', () async {
    backend.history['trip'] = <Map<String, dynamic>>[
      messageJson('user', 'Where to?'),
    ];
    final main = controller.openChat..append('hi', role: 'user', platform: 'web');
    await controller.openChatById('trip');
    server.send('chat:cleared', <String, dynamic>{'conversationId': 'main'});
    expect(_texts(main), isEmpty);
    expect(_texts(controller.openChat), <String>['Where to?']);
  });

  test('a new chat is made with its first message', () async {
    await controller.openNewChat();
    final chat = controller.openChat;
    expect(backend.requests, isEmpty);

    final sending = controller.sendMessage('plan a trip');
    await pumpEventQueue();
    expect(backend.requests, <String>['POST /api/chats']);
    expect(backend.sent.single.conversationId, 'new-1');
    expect(backend.sent.single.agentId, 'neo');
    expect(identical(controller.openChat, chat), isTrue);

    backend.sent.single.answer('done');
    await sending;
    await controller.openNewChat();
    expect(identical(controller.openChat, chat), isFalse);
  });

  test('an error in a chat in the background shows when it is opened', () async {
    await controller.openChatById('trip');
    final sending = controller.sendMessage('go');
    await pumpEventQueue();
    await controller.showMainChat();
    backend.sent.single.fail(
      const BackendException('Broken', statusCode: 500),
    );
    await sending;

    expect(controller.errorMessage, isNull);
    expect(controller.isChatUnread(controller.chats['trip']!), isTrue);
    await controller.openChatById('trip');
    expect(controller.errorMessage, isNotNull);
    expect(controller.isChatUnread(controller.chats['trip']!), isFalse);
  });

  test('a chat deleted elsewhere gives way to the main chat', () async {
    await controller.openChatById('trip');
    server.send('chats:changed', <String, dynamic>{
      'chats': <dynamic>[],
      'deleted': <String>['trip'],
    });
    expect(controller.openChat.main, isTrue);
    expect(controller.chats['trip'], isNull);
  });

  test('news in the open chat is read, elsewhere it stays unread', () {
    server.send('chats:changed', <String, dynamic>{
      'chats': <dynamic>[
        chatJson('main', main: true, unread: true),
        chatJson('trip', title: 'Trip', unread: true),
      ],
      'deleted': <dynamic>[],
    });
    expect(controller.chats['main']!.unread, isFalse);
    expect(controller.chats['trip']!.unread, isTrue);
    expect(backend.requests, <String>['POST /api/chats/main/read']);
  });

  test('opening a chat of another agent switches to that agent', () async {
    await controller.openChatById('ada-main');
    expect(controller.selectedAgentId, 'ada');
    expect(controller.openChatSummary?.id, 'ada-main');
  });

  test('approvals of several chats wait side by side', () async {
    for (final (id, chat) in <(String, String)>[('a1', 'trip'), ('a2', 'main')]) {
      server.send('tool:approval_required', <String, dynamic>{
        'approvalId': id,
        'runId': 'r-$id',
        'conversationId': chat,
        'toolName': 'execute_command',
        'toolArgs': <String, dynamic>{},
        'category': 'shell',
        'expiresAt': DateTime.now()
            .add(const Duration(minutes: 5))
            .toIso8601String(),
      });
    }
    expect(controller.pendingApproval?.approvalId, 'a2');
    controller.dismissApprovalSheet('a2');
    expect(controller.approvalToShow?.approvalId, 'a1');
    expect(controller.approvalChatTitle(controller.approvalToShow!), 'Trip');

    server.send('tool:approval_resolved', <String, dynamic>{'approvalId': 'a2'});
    expect(controller.isApprovalPending('a1'), isTrue);
    expect(controller.isApprovalPending('a2'), isFalse);
  });

  test('chats are listed by activity, times read as UTC', () {
    final list = ChatList()
      ..put(<ChatSummary>[
        for (final json in <Map<String, dynamic>>[
          chatJson('old', updatedAt: '2026-12-30 09:00:00'),
          chatJson('new', updatedAt: '2026-12-30 12:00:00'),
          chatJson('other', agentId: 'ada', state: 'question'),
        ])
          ChatSummary.fromJson(json),
      ]);
    expect(list.furtherOf('neo').map((chat) => chat.id), <String>['new', 'old']);
    expect(list.waiting.single.id, 'other');
    expect(list['old']!.updatedAt, DateTime.utc(2026, 12, 30, 9));
  });
}
