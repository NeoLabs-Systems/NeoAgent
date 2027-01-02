import 'package:flutter/services.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:neoagent_flutter/main.dart';
import 'package:neoagent_flutter/src/backend_client.dart';
import 'package:neoagent_flutter/src/health_bridge.dart';

void main() {
  testWidgets('a memory is selected by one labeled keyboard control', (
    tester,
  ) async {
    tester.view.physicalSize = const Size(1200, 1000);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.resetPhysicalSize);
    addTearDown(tester.view.resetDevicePixelRatio);

    const memoryText = 'A saved memory';
    final controller = NeoAgentController(
      backendClient: BackendClient(),
      healthBridge: HealthBridge(),
    );
    addTearDown(controller.dispose);
    controller.memories = [
      MemoryItem(
        id: 'memory',
        content: memoryText,
        category: 'fact',
        createdAt: DateTime.utc(2026, 12, 1),
      ),
    ];
    await tester.pumpWidget(
      MaterialApp(home: Scaffold(body: MemoryPanel(controller: controller))),
    );
    await tester.pumpAndSettle();

    final memory = find.text(memoryText);
    await tester.ensureVisible(memory);
    final checkbox = find.byType(Checkbox);
    expect(tester.widget<Checkbox>(checkbox).semanticLabel, memoryText);
    expect(find.byTooltip('Delete'), findsOneWidget);
    final row = tester.widget<InkWell>(
      find.ancestor(of: memory, matching: find.byType(InkWell)),
    );
    expect(row.canRequestFocus, isFalse);
    expect(row.excludeFromSemantics, isTrue);

    bool checkboxHasFocus() =>
        FocusManager.instance.primaryFocus?.context
            ?.findAncestorWidgetOfExactType<Checkbox>() !=
        null;
    for (var i = 0; i < 24 && !checkboxHasFocus(); i++) {
      await tester.sendKeyEvent(LogicalKeyboardKey.tab);
      await tester.pumpAndSettle();
    }
    expect(checkboxHasFocus(), isTrue);
    final place = tester.getTopLeft(memory);
    await tester.sendKeyEvent(LogicalKeyboardKey.space);
    await tester.pumpAndSettle();
    expect(tester.widget<Checkbox>(checkbox).value, isTrue);
    expect(find.text('1 selected'), findsOneWidget);
    expect(tester.getTopLeft(memory), place);

    // Keep clicking the row title as a pointer convenience.
    await tester.tap(memory);
    await tester.pumpAndSettle();
    expect(tester.widget<Checkbox>(checkbox).value, isFalse);
  });
}
