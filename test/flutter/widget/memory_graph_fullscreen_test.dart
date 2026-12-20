import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:neoagent_flutter/main.dart';
import 'package:neoagent_flutter/src/backend_client.dart';
import 'package:neoagent_flutter/src/health_bridge.dart';

class _GraphController extends NeoAgentController {
  _GraphController()
    : super(backendClient: BackendClient(), healthBridge: HealthBridge()) {
    memoryOverview = const MemoryOverview(stats: MemoryStats(entities: 37));
  }

  @override
  Future<MemoryGraph> fetchMemoryGraph({required int limit}) async {
    return MemoryGraph(
      nodes: [
        const MemoryEntity(
          id: 'hub',
          key: 'hub',
          name: 'Selected hub',
          kind: 'concept',
          mentionCount: 100,
        ),
        for (var i = 1; i <= 36; i++)
          MemoryEntity(
            id: 'link-$i',
            key: 'link-$i',
            name: 'Linked entity $i with a longer name',
            kind: 'concept',
            mentionCount: 1,
          ),
      ],
      edges: [
        for (var i = 1; i <= 36; i++)
          MemoryGraphEdge(source: 'hub', target: 'link-$i', weight: 37 - i),
      ],
    );
  }

  @override
  Future<List<MemoryItem>> fetchEntityMemories(String entityId) async => [];
}

void main() {
  testWidgets('short fullscreen graph can scroll through many neighbors', (
    tester,
  ) async {
    tester.view.physicalSize = const Size(980, 920);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.resetPhysicalSize);
    addTearDown(tester.view.resetDevicePixelRatio);

    final controller = _GraphController();
    addTearDown(controller.dispose);
    await tester.pumpWidget(
      MaterialApp(home: Scaffold(body: MemoryPanel(controller: controller))),
    );
    await tester.pumpAndSettle();

    final search = find.byWidgetPredicate(
      (widget) =>
          widget is TextField && widget.decoration?.hintText == 'Find an entity',
    );
    await tester.ensureVisible(search);
    await tester.enterText(search, 'Selected hub');
    await tester.testTextInput.receiveAction(TextInputAction.done);
    await tester.pumpAndSettle();

    FocusManager.instance.primaryFocus?.unfocus();
    await tester.pumpAndSettle();
    final fullscreen = find.widgetWithIcon(IconButton, Icons.open_in_full);
    await tester.ensureVisible(fullscreen);
    await tester.pumpAndSettle();
    expect(fullscreen.hitTestable(), findsOneWidget);
    await tester.tap(fullscreen);
    await tester.pumpAndSettle();
    expect(find.byType(AppBar), findsOneWidget);

    tester.view.physicalSize = const Size(520, 600);
    await tester.pumpAndSettle();

    expect(tester.takeException(), isNull);
    final zoom = find.widgetWithIcon(
      IconButton,
      Icons.center_focus_strong_outlined,
    );
    expect(zoom.hitTestable(), findsOneWidget);
    final lastNeighbor = find.widgetWithText(
      ActionChip,
      'Linked entity 36 with a longer name · 1',
    );
    expect(lastNeighbor.hitTestable(), findsNothing);
    await tester.ensureVisible(lastNeighbor);
    await tester.pumpAndSettle();
    expect(lastNeighbor.hitTestable(), findsOneWidget);
    expect(zoom.hitTestable(), findsOneWidget);
  });
}
