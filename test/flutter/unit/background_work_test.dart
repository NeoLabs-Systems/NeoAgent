import 'package:flutter_test/flutter_test.dart';
import 'package:neoagent_flutter/main.dart';

import '../support/chat_backend.dart';

/// A server that lists runs, too.
class _Backend extends ChatBackend {
  List<Map<String, dynamic>> runs = <Map<String, dynamic>>[];

  @override
  Future<Map<String, dynamic>> fetchRuns(
    String baseUrl, {
    String? agentId,
  }) async => <String, dynamic>{'runs': runs};

  @override
  Future<Map<String, dynamic>> fetchTokenUsageSummary(
    String baseUrl, {
    String? agentId,
  }) async => <String, dynamic>{};
}

Map<String, dynamic> _listed(String id, String chat, {String status = 'running'}) =>
    <String, dynamic>{
      'id': id,
      'title': 'Letter opener',
      'status': status,
      'conversation_id': chat,
      'created_at': '2026-12-30T10:00:00Z',
      'metadata_json': '{"background":{"since":"2026-12-30T10:01:00Z"}}',
    };

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();
  setUpAll(mockChatPlugins);

  late _Backend backend;
  late NeoAgentController controller;
  late ServerEvents server;

  setUp(() async {
    backend = _Backend()
      ..chats.addAll(<Map<String, dynamic>>[
        chatJson('home', title: 'Home', state: 'background'),
        chatJson('trip', title: 'Trip', state: 'background'),
      ]);
    controller = await chatController(backend);
    server = ServerEvents(controller);
  });

  void run(String event, String runId, [Map<String, dynamic>? more]) =>
      server.send(event, <String, dynamic>{
        'runId': runId,
        'conversationId': 'home',
        'agentId': 'neo',
        'triggerSource': 'web',
        ...?more,
      });

  void tool(String runId, String step, String name) =>
      run('run:tool_start', runId, <String, dynamic>{
        'stepId': step,
        'toolName': name,
        'type': 'tool',
        'background': true,
      });

  /// What the thread shows, work as the run it belongs to.
  List<String> thread() => <String>[
    for (final entry in controller.visibleChatMessages)
      entry.transient ? '<${entry.runId}>' : entry.content,
  ];

  /// A run that told the user about its work and went to the background.
  void moved(String runId, {String says = 'On it.'}) {
    run('run:start', runId, <String, dynamic>{'title': 'Letter opener'});
    run('run:tool_start', runId, <String, dynamic>{
      'stepId': '$runId-1',
      'toolName': 'canvas_open',
      'type': 'tool',
    });
    run('run:assistant_interim', runId, <String, dynamic>{'content': says});
    run('run:background', runId, <String, dynamic>{'background': true});
  }

  test('work in the background stays in its chat while that goes on', () async {
    moved('r1');
    expect(controller.hasLiveRun, isFalse);
    expect(thread(), <String>['On it.', '<r1>']);

    tool('r1', 'r1-2', 'canvas_edit');
    expect(
      controller.openChat.stepsOf('r1').map((step) => step.title),
      <String>['Canvas open', 'Canvas edit'],
    );

    // The next message has a run of its own, below.
    controller.openChat.append('And the weather?', role: 'user', platform: 'web');
    run('run:start', 'r2');
    run('run:stream', 'r2', <String, dynamic>{'content': 'Sunny'});
    tool('r1', 'r1-3', 'canvas_look');
    expect(thread(), <String>['On it.', '<r1>', 'And the weather?', '<r2>']);
    expect(controller.streamingAssistant, 'Sunny');
    expect(controller.toolEvents, isEmpty);

    run('run:complete', 'r2', <String, dynamic>{'content': 'Sunny.'});
    run('run:complete', 'r1', <String, dynamic>{
      'content': 'Here it is.',
      'background': true,
    });
    expect(thread(), <String>[
      'On it.',
      'And the weather?',
      'Sunny.',
      'Here it is.',
    ]);
    expect(controller.openChat.stepsOf('r1'), hasLength(3));
    // What still arrives of it does not bring it back.
    tool('r1', 'r1-4', 'canvas_look');
    expect(controller.openChat.background, isEmpty);
  });

  test('work met midway shows, whether by an event or by the run list', () async {
    tool('r1', 'r1-7', 'canvas_edit');
    expect(thread(), <String>['<r1>']);

    backend.runs = <Map<String, dynamic>>[
      _listed('r1', 'home'),
      _listed('r2', 'trip'),
      _listed('r3', 'whatsapp'),
    ];
    await controller.refreshRunsOnly();
    expect(controller.backgroundTasks, hasLength(3));
    expect(controller.activityOfRun('r1')!.title, 'Letter opener');
    expect(controller.activityOfRun('r3'), isNull);
    await controller.openChatById('trip');
    expect(thread(), <String>['<r2>']);

    // Its end went missing on the way.
    backend.runs = <Map<String, dynamic>>[
      _listed('r1', 'home', status: 'completed'),
      _listed('r2', 'trip', status: 'stopped'),
    ];
    await controller.refreshRunsOnly();
    expect(controller.backgroundTasks, isEmpty);
    expect(controller.finishedBackgroundTasks, hasLength(2));
    expect(thread(), isEmpty);
  });

  test('a chat the server calls idle has no work left', () async {
    moved('r1');
    server.send('chats:changed', <String, dynamic>{
      'chats': <dynamic>[chatJson('home', title: 'Home', state: 'background')],
    });
    expect(controller.backgroundTasks, hasLength(1));
    server.send('chats:changed', <String, dynamic>{
      'chats': <dynamic>[chatJson('home', title: 'Home')],
    });
    expect(controller.backgroundTasks, isEmpty);
  });

  test('stopped work leaves a message with its steps', () async {
    moved('r1');
    run('run:stopping', 'r1', <String, dynamic>{'background': true});
    expect(controller.activityOfRun('r1')!.phase, RunActivity.stopping);
    run('run:stopped', 'r1', <String, dynamic>{'background': true});
    expect(thread(), hasLength(2));
    expect(controller.chatMessages.last.runId, 'r1');
    expect(controller.openChat.background, isEmpty);
  });

  test('a run is found again after the connection dropped', () async {
    run('run:start', 'r1');
    run('run:tool_start', 'r1', <String, dynamic>{
      'stepId': 's1',
      'toolName': 'web_search',
    });
    controller.openChat.loseSight();
    expect(controller.hasLiveRun, isFalse);

    server.send('chats:changed', <String, dynamic>{
      'chats': <dynamic>[chatJson('home', title: 'Home', state: 'running')],
    });
    run('run:stream', 'r1', <String, dynamic>{'content': 'Found'});
    expect(controller.streamingAssistant, 'Found');
    expect(controller.toolEvents, hasLength(1));
  });

  test('sub-agents and work for other places take no part in the chat', () {
    // A sub-agent has no conversation of its own.
    const child = <String, dynamic>{'conversationId': null, 'parentRunId': 'r1'};
    run('run:start', 'child', child);
    run('run:stream', 'child', <String, dynamic>{...child, 'content': 'x'});
    // Also after a reload, when its start was missed.
    server.send('chats:changed', <String, dynamic>{
      'chats': <dynamic>[chatJson('home', title: 'Home', state: 'running')],
    });
    run('run:stream', 'other', <String, dynamic>{...child, 'content': 'x'});
    expect(thread(), isEmpty);
  });

  test('a task another agent handed over works in its own chat', () {
    run('run:start', 'r2', <String, dynamic>{
      'conversationId': 'trip',
      'parentRunId': 'r1',
      'triggerSource': 'agent_delegation',
    });
    expect(controller.hasLiveRun, isFalse);
    expect(controller.chatOfConversation('trip')?.run?.runId, 'r2');
  });
}
