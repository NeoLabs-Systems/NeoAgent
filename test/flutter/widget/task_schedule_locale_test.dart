import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:neoagent_flutter/features/tasks/task_blocks.dart';
import 'package:neoagent_flutter/main.dart';
import 'package:neoagent_flutter/src/backend_client.dart';
import 'package:neoagent_flutter/src/health_bridge.dart';
import 'package:neoagent_flutter/src/l10n/app_language.dart';

class _CapturingController extends NeoAgentController {
  _CapturingController()
    : super(backendClient: BackendClient(), healthBridge: HealthBridge());

  Map<String, dynamic>? savedRules;

  @override
  Future<TaskBlocks> fetchTaskBlocks({String? agentId}) async =>
      TaskBlocks.empty;

  @override
  Future<void> saveTask({
    int? id,
    required String name,
    required Map<String, dynamic> rules,
    required String prompt,
    Map<String, dynamic>? taskConfig,
    String? model,
    bool enabled = true,
    String? agentId,
  }) async {
    savedRules = rules;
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
      // What the person did not touch is not sent again, so open and change it.
      await tester.tap(
        find.descendant(
          of: find.byType(Dialog),
          matching: find.byIcon(Icons.schedule_rounded),
        ),
      );
      await tester.pumpAndSettle();
      await tester.tap(find.text(appStrings.finishAtTheScheduledTime));
      await tester.pumpAndSettle();
      final save = find.widgetWithText(FilledButton, appStrings.save);
      await tester.ensureVisible(save);
      await tester.tap(save);
      await tester.pumpAndSettle();

      final triggers = controller.savedRules!['triggers'] as List;
      final config = (triggers.single as Map)['config'] as Map;
      expect(config['cronExpression'], '15 9 * * *');
      expect(config['mode'], 'recurring');
      expect(controller.savedRules!.containsKey('conditions'), isFalse);
    });
  }
}
