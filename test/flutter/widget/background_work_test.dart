import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:neoagent_flutter/main.dart';

import '../support/chat_backend.dart';

const Map<String, dynamic> _run = <String, dynamic>{
  'runId': 'r1',
  'conversationId': 'main',
  'agentId': 'neo',
  'triggerSource': 'web',
  'title': 'Letter opener',
};

class _Backend extends ChatBackend {
  final List<String> stopped = <String>[];

  @override
  Future<Map<String, dynamic>> abortAgentRun(
    String baseUrl,
    String runId,
  ) async {
    stopped.add(runId);
    return <String, dynamic>{};
  }
}

/// A chat whose agent works in the background.
class _Chat {
  _Chat(this.tester, this.backend, this.controller);

  static Future<_Chat> start(
    WidgetTester tester, {
    Size size = const Size(1000, 1200),
  }) async {
    tester.view.physicalSize = size;
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.resetPhysicalSize);
    addTearDown(tester.view.resetDevicePixelRatio);
    mockChatPlugins();
    final backend = _Backend()
      ..chats.addAll(<Map<String, dynamic>>[
        chatJson('main', main: true),
        chatJson('trip', title: 'Trip'),
      ]);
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
    await chat.send('run:start');
    await chat.send('run:assistant_interim', <String, dynamic>{
      'content': 'I am building it.',
    });
    await chat.send('run:background', <String, dynamic>{'background': true});
    await chat.send('run:tool_start', <String, dynamic>{
      'background': true,
      'stepId': 's1',
      'toolName': 'canvas_edit',
      'type': 'tool',
    });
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

  Future<void> tap(Finder finder) async {
    await tester.tap(finder);
    await settle();
  }
}

void main() {
  testWidgets('work in the background shows where it is and can be stopped', (
    tester,
  ) async {
    final chat = await _Chat.start(tester);
    expect(find.text('Working in the background'), findsOneWidget);
    expect(find.text('Canvas edit'), findsOneWidget);

    await chat.tap(find.text('Stop'));
    expect(chat.backend.stopped, <String>['r1']);
    await chat.send('run:stopping', <String, dynamic>{'background': true});
    expect(find.text('Stopping…'), findsOneWidget);
    expect(find.text('Stop'), findsNothing);
    await chat.send('run:stopped', <String, dynamic>{'background': true});
    expect(find.text('Stopping…'), findsNothing);
  });

  testWidgets('the next message can be for the work in the background', (
    tester,
  ) async {
    final chat = await _Chat.start(tester);
    await chat.tap(find.text('Add instructions'));
    expect(find.text('For: Letter opener'), findsOneWidget);
    expect(chat.controller.addressedRun?.runId, 'r1');

    await chat.tap(find.byTooltip('Cancel'));
    expect(find.text('For: Letter opener'), findsNothing);

    // Work that ended takes no more messages.
    await chat.tap(find.text('Add instructions'));
    await chat.send('run:complete', <String, dynamic>{
      'background': true,
      'content': 'Done.',
    });
    expect(find.text('For: Letter opener'), findsNothing);
  });

  for (final (name, size, label) in const <(String, Size, String)>[
    ('window', Size(1000, 1200), '1 in the background'),
    ('phone', Size(360, 780), '1'),
  ]) {
    testWidgets('on a $name the button leads to all such work', (tester) async {
      final chat = await _Chat.start(tester, size: size);
      final button = find.byTooltip('Background tasks');
      expect(
        find.descendant(of: button, matching: find.text(label)),
        findsOneWidget,
      );
      await chat.controller.openChatById('trip');
      await chat.settle();
      expect(find.text('Working in the background'), findsNothing);

      await chat.tap(button);
      expect(find.text('Canvas edit · Main chat'), findsOneWidget);
      expect(tester.takeException(), isNull);
      await chat.tap(find.text('Letter opener'));
      expect(chat.controller.openChat.main, isTrue);
      expect(find.text('Working in the background'), findsOneWidget);
    }, variant: TargetPlatformVariant.only(TargetPlatform.macOS));
  }

  for (final width in const <double>[320, 540, 900]) {
    testWidgets('the button fits under a message field, $width wide', (
      tester,
    ) async {
      final chat = await _Chat.start(tester, size: Size(width, 780));
      expect(tester.takeException(), isNull);
      await chat.send('run:start', <String, dynamic>{'runId': 'r2'});
      expect(tester.takeException(), isNull);
      expect(find.byTooltip('Background tasks'), findsOneWidget);
    }, variant: TargetPlatformVariant.only(TargetPlatform.macOS));
  }
}
