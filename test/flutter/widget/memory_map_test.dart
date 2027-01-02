import 'package:flutter/gestures.dart';
import 'package:flutter/services.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:neoagent_flutter/main.dart';
import 'package:neoagent_flutter/src/backend_client.dart';
import 'package:neoagent_flutter/src/health_bridge.dart';
import 'package:neoagent_flutter/src/mascot/neo_mascot.dart';

class _GraphController extends NeoAgentController {
  _GraphController(this.graph)
    : super(backendClient: BackendClient(), healthBridge: HealthBridge()) {
    memoryOverview = const MemoryOverview(
      stats: MemoryStats(active: 1, entities: 37),
    );
  }

  final MemoryGraph graph;

  @override
  Future<MemoryGraph> fetchMemoryGraph({required int limit}) async => graph;

  @override
  Future<List<MemoryItem>> fetchEntityMemories(String entityId) async => [];
}

Future<void> _show(WidgetTester tester, MemoryGraph graph, Size size) async {
  tester.view.physicalSize = size;
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.resetPhysicalSize);
  addTearDown(tester.view.resetDevicePixelRatio);
  final controller = _GraphController(graph);
  addTearDown(controller.dispose);
  await tester.pumpWidget(
    MaterialApp(
      home: Scaffold(body: MemoryPanel(controller: controller)),
    ),
  );
  await tester.pumpAndSettle();
}

/// Taps upwards from the mascot, where a lone category points, until [wanted]
/// shows.
Future<void> _tapOutwards(WidgetTester tester, Finder wanted) async {
  final middle = tester.getCenter(find.byType(NeoMascot));
  for (final across in <double>[0, 12]) {
    for (var away = 60.0; away < 400; away += 5) {
      await tester.tapAt(middle.translate(across, -away));
      await tester.pumpAndSettle();
      if (wanted.evaluate().isNotEmpty) return;
    }
  }
  fail('Nothing on the map showed $wanted');
}

const _maya = MemoryEntity(
  id: 'maya',
  key: 'maya',
  name: 'Maya',
  kind: 'concept',
  mentionCount: 2,
  category: 'contacts',
);

void main() {
  testWidgets('a tapped dot says what it is', (tester) async {
    await _show(
      tester,
      const MemoryGraph(
        nodes: [_maya],
        memories: [
          MemoryGraphItem(
            id: 'm1',
            category: 'contacts',
            content: 'Maya plays the cello',
            entityIds: ['maya'],
          ),
        ],
        memoryCounts: {'contacts': 1},
      ),
      const Size(1000, 1400),
    );

    await _tapOutwards(tester, find.text('Not linked to other entities yet.'));
    expect(find.text('Maya'), findsWidgets);
    await _tapOutwards(tester, find.text('Maya plays the cello'));
  });

  testWidgets('a narrow map names only the opened category', (tester) async {
    await _show(
      tester,
      const MemoryGraph(
        nodes: [_maya],
        memories: [
          MemoryGraphItem(id: 'm1', category: 'projects', content: 'Shed'),
        ],
        memoryCounts: {'contacts': 1, 'projects': 1},
      ),
      const Size(400, 1400),
    );
    final projects = find.textContaining('Projects');
    final contacts = find.textContaining('Contacts');
    expect(projects, findsNothing);

    await tester.tap(find.byIcon(Icons.folder_outlined));
    await tester.pumpAndSettle();
    expect(projects, findsOneWidget);
    expect(contacts, findsNothing);

    await tester.tap(find.byIcon(Icons.folder_outlined));
    await tester.pumpAndSettle();
    expect(projects, findsNothing);
  });

  group('looking around', () {
    // Three equal slices: the first points up, the others down to the sides.
    final top = find.byIcon(Icons.tune);
    final right = find.byIcon(Icons.people_outline);
    final left = find.byIcon(Icons.folder_outlined);
    final mascot = find.byType(NeoMascot);

    Size spread(WidgetTester tester) => Size(
      tester.getCenter(right).dx - tester.getCenter(left).dx,
      tester.getCenter(left).dy - tester.getCenter(top).dy,
    );

    Future<void> show(WidgetTester tester, Size size) async {
      await _show(
        tester,
        const MemoryGraph(
          memories: [
            MemoryGraphItem(id: 'a', category: 'preferences', content: 'Tea'),
            MemoryGraphItem(id: 'b', category: 'contacts', content: 'Maya'),
            MemoryGraphItem(id: 'c', category: 'projects', content: 'Shed'),
          ],
          memoryCounts: {'preferences': 1, 'contacts': 1, 'projects': 1},
        ),
        size,
      );
      await tester.ensureVisible(mascot);
      await tester.pumpAndSettle();
    }

    Future<void> press(WidgetTester tester, IconData icon) async {
      await tester.tap(find.widgetWithIcon(IconButton, icon));
      await tester.pumpAndSettle();
    }

    testWidgets('a drag moves the map, buttons zoom, tilt and reset it', (
      tester,
    ) async {
      await show(tester, const Size(1000, 1400));
      final home = tester.getCenter(mascot);
      final atHome = spread(tester);

      await tester.dragFrom(
        home.translate(150, 150),
        const Offset(120, 90),
        kind: PointerDeviceKind.mouse,
      );
      await tester.pumpAndSettle();
      // All of the way but what it takes to recognize a drag.
      final moved = tester.getCenter(mascot) - home;
      expect(moved.dx, inInclusiveRange(90, 120));
      expect(moved.dy, inInclusiveRange(65, 90));

      await press(tester, Icons.add);
      expect(spread(tester).width, closeTo(atHome.width * 1.6, 1));
      await press(tester, Icons.center_focus_strong_outlined);
      expect(tester.getCenter(mascot), home);
      expect(spread(tester).width, closeTo(atHome.width, 0.1));

      await press(tester, Icons.threed_rotation);
      expect(spread(tester).height, lessThan(atHome.height * 0.8));
      await press(tester, Icons.threed_rotation);
      expect(spread(tester).height, closeTo(atHome.height, 0.1));

      await tester.sendKeyDownEvent(LogicalKeyboardKey.shiftLeft);
      await tester.dragFrom(
        home.translate(150, 150),
        const Offset(0, -120),
        kind: PointerDeviceKind.mouse,
      );
      await tester.sendKeyUpEvent(LogicalKeyboardKey.shiftLeft);
      await tester.pumpAndSettle();
      expect(spread(tester).height, lessThan(atHome.height * 0.9));
    });

    testWidgets('two fingers apart zoom the map, two fingers up tilt it', (
      tester,
    ) async {
      await show(tester, const Size(400, 1400));
      final home = tester.getCenter(mascot);
      final atHome = spread(tester);
      Future<void> fingers(Offset first, Offset second) async {
        final a = await tester.startGesture(home.translate(-60, 90));
        final b = await tester.startGesture(home.translate(60, 90));
        for (var i = 0; i < 10; i++) {
          await a.moveBy(first / 10);
          await b.moveBy(second / 10);
          await tester.pump();
        }
        await a.up();
        await b.up();
        await tester.pumpAndSettle();
      }

      await fingers(const Offset(-60, 0), const Offset(60, 0));
      final near = spread(tester);
      expect(near.width, greaterThan(atHome.width * 1.3));
      expect(near.aspectRatio, closeTo(atHome.aspectRatio, 0.01));

      await fingers(const Offset(0, -140), const Offset(0, -140));
      expect(spread(tester).aspectRatio, greaterThan(atHome.aspectRatio * 1.1));
    });

    testWidgets('a finger scrolls the page until the view has changed', (
      tester,
    ) async {
      await show(tester, const Size(400, 700));
      final title = find.text('KNOWLEDGE GRAPH');
      final before = tester.getTopLeft(title).dy;
      await tester.drag(mascot, const Offset(0, 120), warnIfMissed: false);
      await tester.pumpAndSettle();
      final scrolled = tester.getTopLeft(title).dy;
      expect(scrolled, greaterThan(before + 60));

      await tester.ensureVisible(find.widgetWithIcon(IconButton, Icons.add));
      await press(tester, Icons.add);
      final page = tester.getTopLeft(title).dy;
      final map = tester.getCenter(mascot).dy;
      await tester.dragFrom(
        tester.getCenter(find.byIcon(Icons.add)).translate(-90, 0),
        const Offset(0, 120),
      );
      await tester.pumpAndSettle();
      expect(tester.getTopLeft(title).dy, page);
      expect(tester.getCenter(mascot).dy, greaterThan(map + 60));
    });
  });

  testWidgets('short fullscreen map can scroll through many neighbors', (
    tester,
  ) async {
    await _show(
      tester,
      MemoryGraph(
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
      ),
      const Size(980, 920),
    );

    await tester.ensureVisible(find.byType(NeoMascot));
    // Whatever is tapped first is linked to the hub, which is one chip away.
    final hub = find.textContaining('Selected hub · ');
    await _tapOutwards(tester, find.byType(ActionChip));
    await tester.ensureVisible(hub);
    await tester.tap(hub);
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
    final category = find.byIcon(Icons.history).hitTestable();
    expect(category, findsOneWidget);
    final lastNeighbor = find.widgetWithText(
      ActionChip,
      'Linked entity 36 with a longer name · 1',
    );
    expect(lastNeighbor.hitTestable(), findsNothing);
    await tester.ensureVisible(lastNeighbor);
    await tester.pumpAndSettle();
    expect(lastNeighbor.hitTestable(), findsOneWidget);
    expect(category, findsOneWidget);
  });
}
