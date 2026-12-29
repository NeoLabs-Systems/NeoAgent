import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:neoagent_flutter/main.dart';
import 'package:neoagent_flutter/src/backend_client.dart';
import 'package:neoagent_flutter/src/health_bridge.dart';
import 'package:neoagent_flutter/src/l10n/app_language.dart';
import 'package:neolabs_flutter/neolabs_flutter.dart';

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  setUp(() {
    currentAppLanguage = AppLanguage.english;
    TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger
        .setMockMethodCallHandler(
          const MethodChannel('com.llfbandit.record/messages'),
          (_) async => null,
        );
  });

  testWidgets('a settings page opens on every tap in the rail', (tester) async {
    tester.view.physicalSize = const Size(1280, 1400);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    final controller = NeoAgentController(
      backendClient: BackendClient(),
      healthBridge: HealthBridge(),
    )..user = <String, dynamic>{'username': 'test'};
    await tester.pumpWidget(
      MaterialApp(
        home: Scaffold(
          body: ListenableBuilder(
            listenable: controller,
            builder: (context, _) => SettingsPanel(controller: controller),
          ),
        ),
      ),
    );
    await tester.pump(const Duration(seconds: 1));

    for (final page in <SettingsPage>[
      SettingsPage.usage,
      SettingsPage.agents,
      SettingsPage.general,
      SettingsPage.profile,
    ]) {
      await tester.tap(
        find.widgetWithText(NeoSettingsNavRailItem, page.label),
      );
      await tester.pump();
      await tester.pump(const Duration(seconds: 1));
      expect(controller.settingsPage, page);
      expect(find.text(page.description), findsOneWidget);
    }
    await tester.pumpWidget(const SizedBox());
    controller.dispose();
  });
}
