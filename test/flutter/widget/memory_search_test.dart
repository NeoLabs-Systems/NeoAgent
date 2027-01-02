import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:neoagent_flutter/main.dart';
import 'package:neoagent_flutter/src/backend_client.dart';
import 'package:neoagent_flutter/src/health_bridge.dart';

class _Client extends BackendClient {
  @override
  Future<List<Map<String, dynamic>>> recallMemory(
    String baseUrl,
    String query, {
    int limit = 8,
    String? agentId,
  }) async => <Map<String, dynamic>>[
    if (query == 'tea') {'id': 'tea', 'content': 'Maya drinks green tea'},
  ];
}

void main() {
  testWidgets('a search shows what it found, also when that is nothing', (
    tester,
  ) async {
    tester.view.physicalSize = const Size(1200, 1000);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.resetPhysicalSize);
    addTearDown(tester.view.resetDevicePixelRatio);
    final controller = NeoAgentController(
      backendClient: _Client(),
      healthBridge: HealthBridge(),
    );
    addTearDown(controller.dispose);
    controller.memories = [
      for (final text in ['Maya drinks green tea', 'The flight is on Friday'])
        MemoryItem(
          id: text,
          content: text,
          category: 'events',
          createdAt: DateTime.utc(2026, 12, 1),
        ),
    ];
    await tester.pumpWidget(
      MaterialApp(
        home: Scaffold(
          body: ListenableBuilder(
            listenable: controller,
            builder: (_, _) => MemoryPanel(controller: controller),
          ),
        ),
      ),
    );
    await tester.pumpAndSettle();

    Future<void> search(String query) async {
      await tester.enterText(find.byType(TextField).first, query);
      await tester.testTextInput.receiveAction(TextInputAction.search);
      await tester.pumpAndSettle();
    }

    final rows = find.byType(Checkbox);
    expect(rows, findsNWidgets(2));
    await search('tea');
    expect(rows, findsOneWidget);
    await search('zebra');
    expect(rows, findsNothing);
    expect(find.text('No memory entries found.'), findsOneWidget);
    await tester.tap(find.byTooltip('Reset'));
    await tester.pumpAndSettle();
    expect(rows, findsNWidgets(2));
  });
}
