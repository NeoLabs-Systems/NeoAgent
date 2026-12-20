import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:neoagent_flutter/main.dart';
import 'package:neoagent_flutter/src/backend_client.dart';
import 'package:neoagent_flutter/src/health_bridge.dart';

import '../support/scripted_http_client.dart';

void main() {
  testWidgets(
    'saved logins require an explicit confirmation for the current account',
    (tester) async {
      tester.view.physicalSize = const Size(1280, 1400);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);
      const recorder = MethodChannel('com.llfbandit.record/messages');
      final messenger = tester.binding.defaultBinaryMessenger;
      messenger.setMockMethodCallHandler(recorder, (_) async => null);
      addTearDown(() => messenger.setMockMethodCallHandler(recorder, null));

      const path = '/api/credentials/logins';
      final rows = <Map<String, dynamic>>[
        {
          'id': 'first',
          'label': 'Docs',
          'origin': 'https://docs.example',
          'username': 'demo',
        },
        {
          'id': 'second',
          'label': 'Other',
          'origin': 'https://other.example',
          'username': 'other',
        },
      ];
      final http = ScriptedHttpClient((method, uri, _) {
        if (method == 'GET' && uri.path == path)
          return jsonResponse(200, {'logins': rows});
        if (method == 'DELETE' && uri.path == '$path/first') rows.removeAt(0);
        return jsonResponse(200, {});
      });
      final controller =
          NeoAgentController(
              backendClient: BackendClient(httpClient: http),
              healthBridge: HealthBridge(),
            )
            ..backendUrl = 'http://localhost:3333'
            ..isAuthenticated = true;
      addTearDown(controller.dispose);
      await tester.pumpWidget(
        MaterialApp(
          home: Scaffold(body: ToolsPanel(controller: controller)),
        ),
      );
      await tester.pumpAndSettle();
      await tester.tap(find.text('Logins'));
      await tester.pumpAndSettle();

      Future<void> openPrompt() async {
        await tester.tap(find.byTooltip('Delete').first);
        await tester.pumpAndSettle();
        expect(find.textContaining('Docs (docs.example)'), findsOneWidget);
      }

      Future<void> choose(String label) async {
        await tester.tap(
          find.widgetWithText(
            label == 'Cancel' ? TextButton : FilledButton,
            label,
          ),
        );
        await tester.pumpAndSettle();
      }

      List<String> deleted() => http.requests
          .where((r) => r.$1 == 'DELETE')
          .map((r) => r.$2.path)
          .toList();

      await openPrompt();
      expect(deleted(), isEmpty);
      await choose('Cancel');
      expect(deleted(), isEmpty);
      expect(find.text('Docs'), findsOneWidget);

      await openPrompt();
      controller.isAuthenticated = false;
      await choose('Delete');
      expect(deleted(), isEmpty);

      controller.isAuthenticated = true;
      await openPrompt();
      await choose('Delete');
      expect(deleted(), ['$path/first']);
      expect(find.text('Docs'), findsNothing);
      expect(find.text('Other'), findsOneWidget);
    },
  );
}
