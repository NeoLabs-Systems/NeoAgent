import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:neoagent_flutter/main.dart';

import '../support/chat_backend.dart';

const Map<String, dynamic> _run = <String, dynamic>{
  'runId': 'r1',
  'conversationId': 'home',
  'agentId': 'neo',
  'triggerSource': 'web',
};

class _Backend extends ChatBackend {
  List<Map<String, dynamic>> steps = <Map<String, dynamic>>[];
  int asked = 0;

  @override
  Future<Map<String, dynamic>> fetchRunSteps(
    String baseUrl,
    String runId,
  ) async {
    asked++;
    return <String, dynamic>{
      'run': <String, dynamic>{'id': runId},
      'steps': steps,
    };
  }
}

Map<String, dynamic> _stored(String id, String tool, String input) =>
    <String, dynamic>{
      'id': id,
      'type': 'tool',
      'tool_name': tool,
      'tool_input': input,
      'status': 'completed',
      'started_at': '2026-12-30T10:00:00Z',
      'completed_at': '2026-12-30T10:00:12Z',
    };

/// A chat in which the agent works.
class _Chat {
  _Chat(this.tester, this.backend, this.controller);

  static Future<_Chat> start(WidgetTester tester) async {
    tester.view.physicalSize = const Size(1000, 1200);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.resetPhysicalSize);
    addTearDown(tester.view.resetDevicePixelRatio);
    mockChatPlugins();
    final backend = _Backend()..chats.add(chatJson('home', title: 'Home'));
    final controller = await chatController(backend);
    await tester.pumpWidget(
      MaterialApp(
        home: Scaffold(
          body: ListenableBuilder(
            listenable: controller,
            builder: (context, _) => ChatPanel(controller: controller),
          ),
        ),
      ),
    );
    final chat = _Chat(tester, backend, controller);
    await chat.settle();
    return chat;
  }

  final WidgetTester tester;
  final _Backend backend;
  final NeoAgentController controller;

  // The dots of a working agent never settle.
  Future<void> settle() async {
    for (var i = 0; i < 6; i++) {
      await tester.pump(const Duration(milliseconds: 100));
    }
  }

  Future<void> send(
    String event, [
    Map<String, dynamic> more = const <String, dynamic>{},
  ]) async {
    ServerEvents(controller).send(event, <String, dynamic>{..._run, ...more});
    await settle();
  }

  Future<void> tool(
    String id,
    String name, {
    Map<String, dynamic> args = const <String, dynamic>{},
    bool ends = true,
    String? error,
  }) async {
    await send('run:tool_start', <String, dynamic>{
      'stepId': id,
      'toolName': name,
      'toolArgs': args,
      'type': 'tool',
    });
    if (!ends) return;
    await send('run:tool_end', <String, dynamic>{
      'stepId': id,
      'toolName': name,
      'result': '{"tool":"$name","guide":"# raw"}',
      'status': error == null ? 'completed' : 'failed',
      'error': error,
    });
  }

  Future<void> tap(String text) async {
    await tester.tap(find.text(text));
    await settle();
  }
}

/// What turns around the mark of a step at work.
final Finder _atWork = find.byWidgetPredicate(
  (widget) => widget is CircularProgressIndicator && widget.strokeWidth == 1.6,
);

void main() {
  testWidgets('a working message names its step and opens to all of them', (
    tester,
  ) async {
    final chat = await _Chat.start(tester);
    await chat.send('run:start');
    // Nothing done yet, nothing to open.
    expect(find.byIcon(Icons.chevron_right_rounded), findsNothing);

    await chat.tool(
      's1',
      'canvas_open',
      args: <String, dynamic>{
        'id': 'c-1',
        'kind': 'cad',
        'title': 'Letter opener',
        'width': 30,
      },
    );
    await chat.tool('s2', 'execute_command', ends: false);
    expect(find.text('Execute command'), findsOneWidget);
    expect(find.text('2'), findsOneWidget);
    expect(find.text('Canvas open'), findsNothing);

    await chat.tap('Execute command');
    expect(find.text('Canvas open'), findsOneWidget);
    expect(find.text('cad · Letter opener'), findsOneWidget);
    expect(find.textContaining('raw'), findsNothing);
    expect(_atWork, findsOneWidget);

    await chat.send('run:tool_end', <String, dynamic>{
      'stepId': 's2',
      'toolName': 'execute_command',
      'status': 'failed',
      'error': 'No such file',
    });
    expect(find.text('No such file'), findsOneWidget);

    // Open steps stay open when the answer takes the place of the dots.
    await chat.send('run:complete', <String, dynamic>{'content': 'Done.'});
    expect(find.text('Steps'), findsOneWidget);
    expect(find.text('Canvas open'), findsOneWidget);
    expect(find.text('No such file'), findsOneWidget);
    await chat.tap('Steps');
    expect(find.text('Canvas open'), findsNothing);
  });

  testWidgets('steps from before the app looked are there, too', (
    tester,
  ) async {
    final chat = await _Chat.start(tester);
    chat.backend.steps = <Map<String, dynamic>>[
      _stored('s1', 'web_search', '{"query":"bearing sizes"}'),
      _stored('s2', 'read_file', '{"path":"notes.md"}'),
    ];
    await chat.send('run:start');
    await chat.tool('s2', 'read_file', ends: false);
    expect(chat.backend.asked, 0);

    await chat.tap('Read file');
    expect(chat.backend.asked, 1);
    expect(find.text('bearing sizes'), findsOneWidget);
    expect(find.text('12s'), findsOneWidget);
    // Once on the line that opens them, once as a step.
    expect(find.text('Read file'), findsNWidgets(2));
  });

  testWidgets('of a long run the latest steps show first', (tester) async {
    final chat = await _Chat.start(tester);
    chat.controller.chatMessages = <ChatEntry>[
      ChatEntry(
        id: 'm1',
        role: 'assistant',
        content: 'On it.',
        platform: 'web',
        runId: 'r1',
        createdAt: DateTime.utc(2026, 12, 30, 10),
      ),
      ChatEntry(
        id: 'm2',
        role: 'assistant',
        content: 'Done.',
        platform: 'web',
        runId: 'r1',
        createdAt: DateTime.utc(2026, 12, 30, 10, 1),
      ),
    ];
    chat.backend.steps = <Map<String, dynamic>>[
      for (var i = 1; i <= 11; i++)
        _stored('s$i', 'read_file', '{"path":"file-$i"}'),
    ];
    chat.controller.notifyListeners();
    await chat.settle();

    // Of two messages of a run the last has them.
    await chat.tap('Steps');
    expect(find.text('file-3'), findsNothing);
    expect(find.text('file-4'), findsOneWidget);
    await chat.tap('Show earlier (3)');
    expect(find.text('file-1'), findsOneWidget);
  });

  testWidgets('a stopped run leaves its steps in the chat', (tester) async {
    final chat = await _Chat.start(tester);
    await chat.send('run:start');
    await chat.tool('s1', 'web_search', ends: false);
    await chat.send('run:stopped');
    expect(
      find.textContaining('Run stopped', findRichText: true),
      findsOneWidget,
    );
    await chat.tap('Steps');
    expect(find.text('Web search'), findsOneWidget);
    // It does not go on for ever.
    expect(_atWork, findsNothing);
  });
}
