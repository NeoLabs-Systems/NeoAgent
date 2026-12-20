import 'dart:async';

import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:neoagent_flutter/main.dart';
import 'package:neoagent_flutter/src/backend_client.dart';
import 'package:neoagent_flutter/src/health_bridge.dart';

import '../support/scripted_http_client.dart';

const _routine = <String, dynamic>{
  'id': 42,
  'name': 'Test routine',
  'triggerType': 'manual',
  'triggerSummary': 'Manual',
};

class _RunNowBackend extends BackendClient {
  _RunNowBackend()
    : super(
        httpClient: ScriptedHttpClient(
          (_, _, _) => jsonResponse(200, <String, dynamic>{}),
        ),
      );

  final requests = <Completer<Map<String, dynamic>>>[];

  @override
  Future<Map<String, dynamic>> runSavedTask(String baseUrl, int id) {
    final request = Completer<Map<String, dynamic>>();
    requests.add(request);
    return request.future;
  }

  @override
  Future<List<Map<String, dynamic>>> fetchTasks(
    String baseUrl, {
    String? agentId,
  }) async => <Map<String, dynamic>>[_routine];
}

void main() {
  testWidgets('Run now can retry a rejection but debounces an accepted run', (
    tester,
  ) async {
    tester.view.physicalSize = const Size(1200, 900);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    const record = MethodChannel('com.llfbandit.record/messages');
    final messenger = tester.binding.defaultBinaryMessenger;
    messenger.setMockMethodCallHandler(record, (_) async => null);
    addTearDown(() => messenger.setMockMethodCallHandler(record, null));

    final backend = _RunNowBackend();
    final controller = NeoAgentController(
      backendClient: backend,
      healthBridge: HealthBridge(),
    );
    addTearDown(controller.dispose);
    controller.taskItems = <TaskItem>[TaskItem.fromJson(_routine)];

    await tester.pumpWidget(
      MaterialApp(
        home: Scaffold(
          body: ListenableBuilder(
            listenable: controller,
            builder: (_, _) => TasksPanel(controller: controller),
          ),
        ),
      ),
    );
    final runIcon = find.byIcon(Icons.play_arrow_rounded);
    IconButton runButton() => tester.widget<IconButton>(
      find.ancestor(
        of: runIcon,
        matching: find.byWidgetPredicate((widget) => widget is IconButton),
      ),
    );

    await tester.tap(runIcon);
    await tester.pump();
    expect(backend.requests, hasLength(1));
    expect(runButton().onPressed, isNull);

    backend.requests.single.completeError(
      const BackendException('Routine no longer exists.', statusCode: 400),
    );
    await tester.pumpAndSettle();
    expect(find.text('Routine no longer exists.'), findsOneWidget);
    expect(runButton().onPressed, isNotNull);
    expect(controller.taskRunCooldownSeconds(42), 0);

    await tester.tap(runIcon);
    await tester.pump();
    expect(backend.requests, hasLength(2));
    backend.requests.last.complete(<String, dynamic>{'running': true});
    await tester.pumpAndSettle();
    expect(controller.taskRunCooldownSeconds(42), greaterThan(0));
    expect(runButton().onPressed, isNull);
    expect(tester.takeException(), isNull);
  });
}
