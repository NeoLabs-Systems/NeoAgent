import 'dart:async';

import 'package:flutter_markdown_plus/flutter_markdown_plus.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:neoagent_flutter/features/runs/run_thinking.dart';
import 'package:neoagent_flutter/main.dart';
import 'package:neoagent_flutter/src/backend_client.dart';
import 'package:neoagent_flutter/src/health_bridge.dart';

const _tail = 'The last sentence of a long thought.';

class _Backend extends BackendClient {
  _Backend({required this.thinking, this.status = 'completed'});

  /// Null makes the request fail.
  Map<String, dynamic>? thinking;
  String status;

  @override
  Future<Map<String, dynamic>> fetchRunSteps(
    String baseUrl,
    String runId,
  ) async => <String, dynamic>{
    'run': <String, dynamic>{
      'id': runId,
      'title': 'Check the deployment',
      'status': status,
      'model': 'test/model',
      'created_at': '2026-08-09T10:00:00Z',
    },
    'steps': <dynamic>[
      for (final (index, tool) in <String>['read_logs', 'send_mail'].indexed)
        <String, dynamic>{
          'id': 'step-${index + 1}',
          'step_index': index + 1,
          'type': 'tool',
          'tool_name': tool,
          'status': 'completed',
          'started_at': '2026-08-09T10:00:0${index * 4 + 3}Z',
          'completed_at': '2026-08-09T10:00:0${index * 4 + 4}Z',
        },
    ],
    'events': <dynamic>[],
    'response': 'Deployment is healthy.',
  };

  @override
  Future<Map<String, dynamic>> fetchRunThinking(
    String baseUrl,
    String runId,
  ) async => thinking ?? (throw StateError('no such route'));
}

class _Controller extends NeoAgentController {
  _Controller({required super.backendClient})
    : super(healthBridge: HealthBridge());

  final StreamController<RunThinkingEvent> thinkingEvents =
      StreamController<RunThinkingEvent>.broadcast(sync: true);

  @override
  Stream<RunThinkingEvent> get runThinkingEvents => thinkingEvents.stream;

  @override
  void dispose() {
    unawaited(thinkingEvents.close());
    super.dispose();
  }
}

Map<String, dynamic> _none(String status, {int tokens = 0}) =>
    <String, dynamic>{
      'status': status,
      'reasoningTokens': tokens,
      'thoughts': <dynamic>[],
    };

final _available = <String, dynamic>{
  'status': 'available',
  'reasoningTokens': 300,
  'thoughts': <dynamic>[
    <String, dynamic>{
      'id': 'thought-1',
      'afterStep': 0,
      'text': 'I read the **logs** first. ${'More words. ' * 80}\n\n$_tail',
      'status': 'complete',
      'truncated': true,
      'durationMs': 2000,
      'startedAt': '2026-08-09T10:00:00.500Z',
    },
    <String, dynamic>{
      'id': 'thought-2',
      'afterStep': 1,
      'text': 'All healthy, so I report it.',
      'status': 'interrupted',
      'durationMs': 1500,
      'startedAt': '2026-08-09T10:00:05.000Z',
    },
  ],
};

Future<_Controller> _openRun(
  WidgetTester tester,
  _Backend backend, {
  Size size = const Size(1400, 1800),
}) async {
  tester.view.physicalSize = size;
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.reset);
  final controller = _Controller(backendClient: backend);
  addTearDown(controller.dispose);
  controller.recentRuns = <RunSummary>[
    RunSummary(
      id: 'run-1',
      title: 'Check the deployment',
      status: backend.status,
      model: 'test/model',
      triggerSource: 'web',
      totalTokens: 120,
      createdAt: DateTime.utc(2026, 8, 9, 10),
    ),
  ];
  await tester.pumpWidget(
    MaterialApp(
      home: Scaffold(
        body: ListenableBuilder(
          listenable: controller,
          builder: (context, _) => RunsPanel(controller: controller),
        ),
      ),
    ),
  );
  await _settle(tester);
  await tester.tap(find.text('Check the deployment').first);
  await _settle(tester);
  return controller;
}

/// A live run never stops animating, so pumpAndSettle would wait forever.
Future<void> _settle(WidgetTester tester) async {
  for (var i = 0; i < 6; i++) {
    await tester.pump(const Duration(milliseconds: 200));
  }
}

double _top(WidgetTester tester, Finder finder) => tester.getTopLeft(finder).dy;

void main() {
  for (final (name, size) in <(String, Size)>[
    ('wide', const Size(1400, 1800)),
    ('phone', const Size(390, 1800)),
  ]) {
    testWidgets('$name: thinking stands before the step it led to', (
      tester,
    ) async {
      await _openRun(tester, _Backend(thinking: _available), size: size);

      final first = find.textContaining('I read the logs first.');
      final second = find.text('All healthy, so I report it.');
      expect(
        _top(tester, first),
        lessThan(_top(tester, find.text('read_logs'))),
      );
      expect(
        _top(tester, second),
        greaterThan(_top(tester, find.text('read_logs'))),
      );
      expect(
        _top(tester, second),
        lessThan(_top(tester, find.text('send_mail'))),
      );
      expect(tester.takeException(), isNull);
    });

    testWidgets('$name: a tap opens the whole thought', (tester) async {
      await _openRun(tester, _Backend(thinking: _available), size: size);
      expect(find.byType(MarkdownBody), findsNothing);

      await tester.tap(find.textContaining('I read the logs first.'));
      await _settle(tester);
      expect(find.byType(MarkdownBody), findsOneWidget);
      expect(find.text(_tail), findsOneWidget);
      expect(find.textContaining('Shortened'), findsOneWidget);
      expect(tester.takeException(), isNull);
    });
  }

  testWidgets('all thinking opens, closes and hides at once', (tester) async {
    await _openRun(tester, _Backend(thinking: _available));

    await tester.tap(find.byTooltip('Expand all'));
    await _settle(tester);
    expect(find.byType(MarkdownBody), findsNWidgets(2));
    expect(find.text('The model was interrupted here.'), findsOneWidget);

    await tester.tap(find.byTooltip('Collapse all'));
    await _settle(tester);
    expect(find.byType(MarkdownBody), findsNothing);

    await tester.tap(find.byTooltip('Hide thinking'));
    await _settle(tester);
    expect(find.text('All healthy, so I report it.'), findsNothing);
    expect(find.text('read_logs'), findsOneWidget);

    await tester.tap(find.byTooltip('Show thinking'));
    await _settle(tester);
    expect(find.text('All healthy, so I report it.'), findsOneWidget);
  });

  for (final (thinking, reason) in <(Map<String, dynamic>, String)>[
    (_none('none'), 'returned no thinking'),
    (_none('hidden', tokens: 512), '512'),
    (_none('expired'), 'storage period is over'),
    (_none('not_recorded'), 'older than this feature'),
    (_none('off'), 'was turned off for this run'),
  ]) {
    testWidgets('says why there is none: ${thinking['status']}', (
      tester,
    ) async {
      await _openRun(tester, _Backend(thinking: thinking));
      expect(find.textContaining(reason), findsOneWidget);
      expect(find.byTooltip('Expand all'), findsNothing);
      expect(
        find.widgetWithText(TextButton, 'Settings'),
        thinking['status'] == 'off' ? findsOneWidget : findsNothing,
      );
      expect(find.text('read_logs'), findsOneWidget);
    });
  }

  testWidgets('a failed request leaves the run as it was', (tester) async {
    await _openRun(tester, _Backend(thinking: null));
    expect(find.text('read_logs'), findsOneWidget);
    expect(find.textContaining('thinking'), findsNothing);
    expect(tester.takeException(), isNull);
  });

  testWidgets('thinking arrives live, and none is not said too early', (
    tester,
  ) async {
    final backend = _Backend(thinking: _none('none'), status: 'running');
    final controller = await _openRun(tester, backend);
    expect(find.textContaining('returned no thinking'), findsNothing);

    void send(int offset, String text, String status) =>
        controller.thinkingEvents.add(
          RunThinkingEvent.fromJson(<String, dynamic>{
            'runId': 'run-1',
            'id': 'live-1',
            'afterStep': 2,
            'offset': offset,
            'text': text,
            'status': status,
            'startedAt': '2026-08-09T10:00:09.000Z',
          }),
        );
    send(0, 'Now I ', 'live');
    await _settle(tester);
    expect(find.text('Now I'), findsOneWidget);
    send(6, 'compare both.', 'live');
    await _settle(tester);
    expect(find.text('Now I compare both.'), findsOneWidget);
    expect(
      _top(tester, find.text('Now I compare both.')),
      greaterThan(_top(tester, find.text('send_mail'))),
    );
    send(19, '', 'complete');
    await _settle(tester);
    expect(find.text('Now I compare both.'), findsOneWidget);

    await tester.pumpWidget(const SizedBox());
  });
}
