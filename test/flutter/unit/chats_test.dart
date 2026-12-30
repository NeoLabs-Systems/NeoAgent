import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:neoagent_flutter/main.dart';
import 'package:neoagent_flutter/src/backend_client.dart';
import 'package:neoagent_flutter/src/chats/chat_list.dart';
import 'package:shared_preferences/shared_preferences.dart';

import '../support/chat_backend.dart';

List<String> _texts(ChatSession chat) =>
    chat.messages.map((entry) => entry.content).toList();

Map<String, dynamic> _onTelegram() => chatJson(
  'tg',
  platform: 'telegram',
  title: 'Family',
  updatedAt: '2026-12-30 13:00:00',
);

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();
  setUpAll(mockChatPlugins);

  late ChatBackend backend;
  late NeoAgentController controller;
  late ServerEvents server;

  setUp(() async {
    backend = ChatBackend()
      ..chats.addAll(<Map<String, dynamic>>[
        chatJson('home', title: 'Home', updatedAt: '2026-12-30 12:00:00'),
        chatJson('trip', title: 'Trip', updatedAt: '2026-12-30 11:00:00'),
        chatJson('ada-home', agentId: 'ada', title: 'Home'),
      ]);
    controller = await chatController(backend);
    server = ServerEvents(controller);
  });

  void run(
    String event,
    String runId,
    String? chat, [
    Map<String, dynamic>? more,
  ]) => server.send(event, <String, dynamic>{
    'runId': runId,
    'conversationId': chat,
    'agentId': 'neo',
    'triggerSource': 'web',
    ...?more,
  });

  test('two chats of an agent work at once, each answer in its own', () async {
    final home = controller.openChat;
    final first = controller.sendMessage('long task');
    await controller.openChatById('trip');
    final trip = controller.openChat;
    final second = controller.sendMessage('short task');
    await pumpEventQueue();

    expect(backend.sent.map((task) => task.conversationId), <String>[
      'home',
      'trip',
    ]);
    expect(home.sending && trip.sending, isTrue);

    backend.sent[1].answer('short answer');
    await second;
    expect(trip.sending, isFalse);
    expect(home.sending, isTrue);
    expect(_texts(trip), <String>['short task', 'short answer']);

    backend.sent[0].answer('long answer');
    await first;
    expect(_texts(home), <String>['long task', 'long answer']);
    expect(_texts(trip), <String>['short task', 'short answer']);
  });

  test('run events reach the chat they name, whichever is open', () async {
    await controller.openChatById('trip');
    final trip = controller.openChat;
    await controller.openChatById('home');
    final home = controller.openChat;

    run('run:start', 'r1', 'home');
    run('run:start', 'r2', 'trip');
    run('run:stream', 'r1', 'home', <String, dynamic>{'content': 'one'});
    run('run:stream', 'r2', 'trip', <String, dynamic>{'content': 'two'});
    expect((home.run?.streaming, trip.run?.streaming), ('one', 'two'));
    expect(controller.streamingAssistant, 'one');

    run('run:complete', 'r2', 'trip', <String, dynamic>{'content': 'two done'});
    expect(_texts(trip), <String>['two done']);
    expect(trip.sending, isFalse);
    expect(home.sending, isTrue);
    expect(home.run?.streaming, 'one');

    run('run:stopped', 'r1', 'home');
    expect(home.sending, isFalse);
    expect(_texts(home), isEmpty);
  });

  test('what names no chat of the app changes none', () {
    for (final chat in <String?>[null, '', 'routine']) {
      run('run:start', 'r9', chat);
      run('run:stream', 'r9', chat, <String, dynamic>{'content': 'x'});
      run('run:assistant_interim', 'r9', chat, <String, dynamic>{
        'content': 'x',
      });
      run('run:complete', 'r9', chat, <String, dynamic>{'content': 'x'});
      run('run:error', 'r8', chat, <String, dynamic>{'error': 'x'});
    }
    server.send('chat:cleared', const <String, dynamic>{});
    expect(controller.visibleChatMessages, isEmpty);
    expect(controller.hasLiveRun, isFalse);
    expect(controller.errorMessage, isNull);
  });

  test('clearing a chat leaves the others', () async {
    backend.history['trip'] = <Map<String, dynamic>>[
      messageJson('user', 'Where to?'),
    ];
    final home = controller.openChat
      ..append('hi', role: 'user', platform: 'web');
    await controller.openChatById('trip');
    server.send('chat:cleared', <String, dynamic>{'conversationId': 'home'});
    expect(_texts(home), isEmpty);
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

  test(
    'an error in a chat in the background shows when it is opened',
    () async {
      await controller.openChatById('trip');
      final sending = controller.sendMessage('go');
      await pumpEventQueue();
      await controller.openChatById('home');
      backend.sent.single.fail(
        const BackendException('Broken', statusCode: 500),
      );
      await sending;

      expect(controller.errorMessage, isNull);
      expect(controller.isChatUnread(controller.chats['trip']!), isTrue);
      await controller.openChatById('trip');
      expect(controller.errorMessage, isNotNull);
      expect(controller.isChatUnread(controller.chats['trip']!), isFalse);
    },
  );

  test(
    'a deleted chat gives way to the latest one left, or a new one',
    () async {
      backend.history['trip'] = <Map<String, dynamic>>[
        messageJson('user', 'Where to?'),
      ];
      server.send('chats:changed', <String, dynamic>{
        'chats': <dynamic>[],
        'deleted': <String>['home'],
      });
      await pumpEventQueue();
      expect(controller.openChat.id, 'trip');
      expect(_texts(controller.openChat), <String>['Where to?']);

      await controller.deleteChat('trip');
      expect(controller.openChat.isNew, isTrue);
      expect(controller.chatMessages, isEmpty);
    },
  );

  test('news in the open chat is read, elsewhere it stays unread', () {
    server.send('chats:changed', <String, dynamic>{
      'chats': <dynamic>[
        chatJson('home', title: 'Home', unread: true),
        chatJson('trip', title: 'Trip', unread: true),
      ],
      'deleted': <dynamic>[],
    });
    expect(controller.chats['home']!.unread, isFalse);
    expect(controller.chats['trip']!.unread, isTrue);
    expect(backend.requests, <String>['POST /api/chats/home/read']);
  });

  test('opening a chat of another agent switches to that agent', () async {
    await controller.openChatById('ada-home');
    expect(controller.selectedAgentId, 'ada');
    expect(controller.openChatSummary?.id, 'ada-home');
  });

  test('an agent comes back with the chat that was open', () async {
    await controller.openChatById('trip');
    await controller.switchAgent('ada');
    expect(controller.openChat.id, 'ada-home');
    await controller.switchAgent('neo');
    expect(controller.openChat.id, 'trip');
  });

  group('at the start', () {
    Future<NeoAgentController> start() =>
        chatController(backend, remembers: true);

    test('the chat of last time is open, else the latest', () async {
      SharedPreferences.setMockInitialValues(<String, Object>{});
      final last = await start();
      expect(last.openChat.id, 'home');
      await last.openChatById('trip');
      expect((await start()).openChat.id, 'trip');

      await last.deleteChat('trip');
      expect((await start()).openChat.id, 'home');
    });

    test('a chat begun before the list was there stays', () async {
      final late = await start();
      await late.openNewChat();
      late.openChatView.composer = const TextEditingValue(text: 'half');
      await late.refreshChats();
      expect(late.openChat.isNew, isTrue);
    });

    test('an agent without chats has a new one', () async {
      backend.chats
        ..clear()
        ..add(_onTelegram());
      final controller = await start();
      expect(controller.openChat.isNew, isTrue);
      expect(controller.isLoadingChat, isFalse);
    });
  });

  group('a chat on a messenger', () {
    late ChatSession telegram;

    setUp(() async {
      backend.chats.add(_onTelegram());
      backend.history['tg'] = <Map<String, dynamic>>[
        messageJson('user', 'Ping'),
      ];
      await controller.refreshChats();
      await controller.openChatById('tg');
      telegram = controller.openChat;
    });

    test('is read here', () async {
      expect(controller.openMessengerChat?.platform, 'telegram');
      expect(_texts(telegram), <String>['Ping']);

      backend.history['tg']!.add(messageJson('assistant', 'Pong', id: 2));
      server.send('chats:changed', <String, dynamic>{
        'chats': <dynamic>[_onTelegram()],
      });
      await pumpEventQueue();
      expect(_texts(telegram), <String>['Ping', 'Pong']);
    });

    test('takes no part in runs, which answer there', () {
      run('run:start', 'r1', 'tg', <String, dynamic>{
        'triggerSource': 'messaging',
      });
      run('run:stream', 'r1', 'tg', <String, dynamic>{'content': 'Pong'});
      // One the app met midway.
      run('run:complete', 'r2', 'tg', <String, dynamic>{'content': 'Pong'});
      expect(telegram.sending, isFalse);
      expect(_texts(telegram), <String>['Ping']);
    });

    test('is never written to from here', () async {
      final sending = controller.sendMessage('Look at my memories');
      await pumpEventQueue();
      expect(backend.sent.single.conversationId, 'new-1');
      backend.sent.single.answer('Done');
      await sending;

      await controller.openChatById('tg');
      controller.queueChatDraft('About the part');
      expect(controller.openChat.isNew, isTrue);
    });

    test('is not opened by itself', () async {
      for (final id in <String>['tg', 'home', 'trip']) {
        server.send('chats:changed', <String, dynamic>{
          'deleted': <String>[if (id != 'tg') id],
        });
      }
      expect(controller.openChat, telegram);
      await controller.openNewChat();
      await controller.switchAgent('ada');
      await controller.switchAgent('neo');
      expect(controller.openChat.isNew, isTrue);
    });
  });

  test('approvals of several chats wait side by side', () async {
    for (final (id, chat) in <(String, String)>[
      ('a1', 'trip'),
      ('a2', 'home'),
    ]) {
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

    server.send('tool:approval_resolved', <String, dynamic>{
      'approvalId': 'a2',
    });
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
          _onTelegram(),
        ])
          ChatSummary.fromJson(json),
      ]);
    expect(list.of('neo').map((chat) => chat.id), <String>['new', 'old']);
    expect(list.onMessengers('neo').map((chat) => chat.id), <String>['tg']);
    expect(list.waiting.single.id, 'other');
    expect(list['old']!.updatedAt, DateTime.utc(2026, 12, 30, 9));
  });
}
