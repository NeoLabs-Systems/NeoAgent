import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:neoagent_flutter/main.dart';
import 'package:neoagent_flutter/src/backend_client.dart';
import 'package:neoagent_flutter/src/health_bridge.dart';
import 'package:neoagent_flutter/src/l10n/app_language.dart';

class _CapturingController extends NeoAgentController {
  _CapturingController()
    : super(backendClient: BackendClient(), healthBridge: HealthBridge());

  Map<String, dynamic>? savedTrigger;

  @override
  Future<List<OfficialIntegrationItem>> fetchOfficialIntegrationsForAgent(
    String? agentId,
  ) async => const [];

  @override
  Future<void> saveTask({
    int? id,
    required String name,
    required String triggerType,
    required Map<String, dynamic> triggerConfig,
    required String prompt,
    Map<String, dynamic>? taskConfig,
    String? model,
    bool enabled = true,
    String? agentId,
  }) async {
    savedTrigger = triggerConfig;
  }
}

void main() {
  for (final language in [AppLanguage.estonian, AppLanguage.hungarian]) {
    testWidgets('Daily keeps a five-field cron in ${language.code}', (
      tester,
    ) async {
      final originalLanguage = currentAppLanguage;
      currentAppLanguage = language;
      addTearDown(() => currentAppLanguage = originalLanguage);
      tester.view.physicalSize = const Size(1400, 1400);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.resetPhysicalSize);
      addTearDown(tester.view.resetDevicePixelRatio);

      final controller = _CapturingController();
      addTearDown(controller.dispose);
      controller.taskItems = [
        TaskItem.fromJson({
          'id': 7,
          'name': 'Daily recap',
          'triggerType': 'schedule',
          'triggerConfig': {
            'mode': 'recurring',
            'cronExpression': '15 9 * * *',
          },
          'prompt': 'Check the summary.',
          'enabled': true,
        }),
      ];

      await tester.pumpWidget(
        MaterialApp(
          home: Scaffold(body: TasksPanel(controller: controller)),
        ),
      );
      await tester.tap(find.byTooltip(appStrings.moreActions));
      await tester.pumpAndSettle();
      await tester.tap(find.text(appStrings.edit));
      await tester.pumpAndSettle();
      final save = find.widgetWithText(FilledButton, appStrings.save);
      await tester.ensureVisible(save);
      await tester.tap(save);
      await tester.pumpAndSettle();

      expect(controller.savedTrigger?['cronExpression'], '15 9 * * *');
      expect(controller.savedTrigger?['mode'], 'recurring');
    });
  }
}
