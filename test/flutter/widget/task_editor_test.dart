import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:neoagent_flutter/features/tasks/task_blocks.dart';
import 'package:neoagent_flutter/main.dart';
import 'package:neoagent_flutter/src/backend_client.dart';
import 'package:neoagent_flutter/src/health_bridge.dart';
import 'package:neoagent_flutter/src/l10n/app_language.dart';

import '../support/task_blocks.dart';

class _Controller extends NeoAgentController {
  _Controller()
    : super(backendClient: BackendClient(), healthBridge: HealthBridge());

  bool blocksFail = false;
  Map<String, dynamic>? saved;
  Map<String, dynamic>? checked;
  Map<String, dynamic> answer = const <String, dynamic>{};

  @override
  Future<TaskBlocks> fetchTaskBlocks({String? agentId}) async => blocksFail
      ? throw const BackendException('Not reachable', statusCode: 400)
      : taskBlocks();

  @override
  Future<Map<String, dynamic>> previewTask({
    int? id,
    required Map<String, dynamic> rules,
    String? agentId,
  }) async {
    checked = rules;
    return answer;
  }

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
  }) async => saved = rules;
}

const _mail = <String, dynamic>{
  'id': 11,
  'type': 'mail',
  'config': <String, dynamic>{'connectionId': 3, 'query': 'invoice'},
};

void main() {
  Future<_Controller> pump(
    WidgetTester tester, {
    Map<String, dynamic>? task,
    bool blocksFail = false,
    Size size = const Size(1200, 2400),
  }) async {
    tester.view.physicalSize = size;
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    tester.binding.defaultBinaryMessenger.setMockMethodCallHandler(
      const MethodChannel('com.llfbandit.record/messages'),
      (_) async => null,
    );
    final controller = _Controller()..blocksFail = blocksFail;
    addTearDown(controller.dispose);
    if (task != null) {
      controller.taskItems = <TaskItem>[
        TaskItem.fromJson(<String, dynamic>{
          'id': 7,
          'name': 'Inbox',
          'prompt': 'Tell me.',
          'enabled': true,
          ...task,
        }),
      ];
    }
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
    await tester.pumpAndSettle();
    return controller;
  }

  Future<void> tap(WidgetTester tester, Finder finder) async {
    await tester.ensureVisible(finder);
    await tester.pumpAndSettle();
    await tester.tap(finder);
    await tester.pumpAndSettle();
  }

  Future<void> edit(WidgetTester tester) async {
    await tap(tester, find.byTooltip('More actions'));
    await tap(tester, find.text('Edit'));
  }

  Future<void> addTrigger(WidgetTester tester, String label) async {
    await tap(tester, find.text('Add trigger'));
    await tester.tap(find.text(label).last);
    await tester.pumpAndSettle();
  }

  Future<void> addCondition(WidgetTester tester, String label) async {
    await tap(tester, find.widgetWithText(ActionChip, 'Add condition').last);
    await tester.tap(find.text(label).last);
    await tester.pumpAndSettle();
  }

  Finder field(String label) => find.widgetWithText(TextField, label);
  Future<void> save(WidgetTester tester) =>
      tap(tester, find.widgetWithText(FilledButton, 'Save'));

  testWidgets('a new routine takes several triggers and conditions', (
    tester,
  ) async {
    final controller = await pump(tester);
    await tap(tester, find.text(appStrings.addTask));
    await tester.enterText(field('Name'), 'Warm day');
    await tester.enterText(field('What should the agent do?'), 'Tell me.');
    expect(find.text('Runs only when you start it.'), findsOneWidget);

    await tap(tester, find.text('Add trigger'));
    // What lacks an account is not on offer, but the list says there is more.
    expect(find.text('New file'), findsNothing);
    expect(
      find.text('More appear once you connect further apps.'),
      findsOneWidget,
    );
    await tester.tap(find.text('New email'));
    await tester.pumpAndSettle();
    await addTrigger(tester, 'Temperature changes');

    // A required setting is named instead of saved without.
    await save(tester);
    expect(controller.saved, isNull);
    expect(find.textContaining('Temperature changes: '), findsWidgets);
    await tester.enterText(field('Above'), '25');

    await addCondition(tester, 'Time window');
    await addCondition(tester, 'In your own words');
    await tester.enterText(field('What must be true?'), 'I am at home');
    await tester.pumpAndSettle();
    await tap(tester, find.text('all of it applies'));
    await tap(tester, find.text('any of it applies').last);
    expect(
      find.text(
        'Runs on: New email or Temperature changes (> 25) – but only while: '
        '08:00 – 18:00 or “I am at home”.',
      ),
      findsOneWidget,
    );

    await save(tester);
    expect(controller.saved, <String, dynamic>{
      'triggers': <Map<String, dynamic>>[
        <String, dynamic>{
          'type': 'mail',
          'config': <String, dynamic>{'connectionId': 3},
        },
        <String, dynamic>{
          'type': 'temperature',
          'config': <String, dynamic>{'above': 25, 'edge': false},
        },
      ],
      'conditions': <String, dynamic>{
        'match': 'any',
        'items': <Map<String, dynamic>>[
          <String, dynamic>{
            'kind': 'time',
            'after': '08:00',
            'before': '18:00',
            'days': <String>[],
          },
          <String, dynamic>{'kind': 'ai', 'text': 'I am at home'},
        ],
      },
    });
    expect(find.byType(Dialog), findsNothing);
  });

  testWidgets('what nobody touched is not sent again', (tester) async {
    final controller = await pump(
      tester,
      task: <String, dynamic>{
        'triggers': <Map<String, dynamic>>[_mail],
        'conditions': <String, dynamic>{
          'match': 'all',
          'items': <Map<String, dynamic>>[
            <String, dynamic>{'kind': 'phase_of_moon', 'phase': 'full'},
          ],
        },
      },
    );
    await edit(tester);
    await save(tester);
    expect(controller.saved, isEmpty);

    // A condition this app does not know stays as it is beside a new one.
    await edit(tester);
    await addCondition(tester, 'Time window');
    await save(tester);
    expect(controller.saved!.containsKey('triggers'), isFalse);
    final items = (controller.saved!['conditions'] as Map)['items'] as List;
    expect(items.first, <String, dynamic>{
      'kind': 'phase_of_moon',
      'phase': 'full',
    });
  });

  testWidgets('a stored trigger keeps its id beside a new one', (tester) async {
    final controller = await pump(
      tester,
      task: <String, dynamic>{
        'triggers': <Map<String, dynamic>>[_mail],
      },
    );
    await edit(tester);
    await addTrigger(tester, 'Schedule');
    await save(tester);
    final triggers = controller.saved!['triggers'] as List;
    expect(triggers.first, _mail);
    expect((triggers.last as Map)['type'], 'schedule');
    expect((triggers.last as Map).containsKey('id'), isFalse);
  });

  testWidgets('removing the last condition clears them', (tester) async {
    final controller = await pump(
      tester,
      task: <String, dynamic>{
        'triggers': <Map<String, dynamic>>[_mail],
        'conditions': <String, dynamic>{
          'match': 'all',
          'items': <Map<String, dynamic>>[
            <String, dynamic>{'kind': 'ai', 'text': 'urgent'},
          ],
        },
      },
    );
    await edit(tester);
    await tap(tester, find.byTooltip('Remove').last);
    await save(tester);
    expect(controller.saved, <String, dynamic>{'conditions': null});
  });

  testWidgets('a condition on the event belongs to the trigger that has it', (
    tester,
  ) async {
    final controller = await pump(
      tester,
      task: <String, dynamic>{
        'triggers': <Map<String, dynamic>>[_mail],
      },
    );
    await edit(tester);
    await addCondition(tester, 'Content of the event');
    await tap(tester, find.text('What to look at'));
    await tap(tester, find.text('Subject').last);
    await tester.enterText(field('Value'), 'urgent');
    await addTrigger(tester, 'Temperature changes');
    await tester.enterText(field('Above'), '25');
    await save(tester);
    final items = (controller.saved!['conditions'] as Map)['items'] as List;
    expect(items.single, <String, dynamic>{
      'kind': 'event',
      'trigger': 'mail',
      'path': 'subject',
      'contains': 'urgent',
    });
  });

  testWidgets('groups nest, and the check says how each condition stands', (
    tester,
  ) async {
    final controller = await pump(
      tester,
      task: <String, dynamic>{
        'triggers': <Map<String, dynamic>>[_mail],
        'conditions': <String, dynamic>{
          'match': 'all',
          'items': <Map<String, dynamic>>[
            <String, dynamic>{'kind': 'time', 'after': '08:00'},
            <String, dynamic>{
              'match': 'any',
              'items': <Map<String, dynamic>>[
                <String, dynamic>{'kind': 'ai', 'text': 'urgent'},
                <String, dynamic>{
                  'kind': 'state',
                  'type': 'temperature',
                  'config': <String, dynamic>{'above': 20},
                },
              ],
            },
          ],
        },
      },
    );
    controller.answer = <String, dynamic>{
      'nextRun': '2030-01-01T08:00:00Z',
      'conditions': <Map<String, dynamic>>[
        <String, dynamic>{
          'path': '0',
          'condition': <String, dynamic>{'kind': 'time'},
          'result': 'met',
          'detail': 'sun 23:17',
        },
        <String, dynamic>{'path': '1.0', 'result': 'not_checked', 'detail': ''},
        <String, dynamic>{'path': '1.1', 'result': 'unmet', 'detail': '18'},
      ],
    };
    await edit(tester);
    await tap(tester, find.text('Check now'));
    expect(controller.checked, isEmpty);
    expect(find.text('Applies right now'), findsOneWidget);
    expect(find.text('Decided when it starts'), findsOneWidget);
    expect(find.text('Does not apply right now · 18'), findsOneWidget);
    expect(find.textContaining('Next run: '), findsWidgets);

    // Any change makes the answer stale.
    await tap(tester, find.text('Temperature (> 20)'));
    await tester.enterText(field('Above'), '21');
    await tester.pumpAndSettle();
    expect(find.text('Applies right now'), findsNothing);
    await save(tester);
    final items = (controller.saved!['conditions'] as Map)['items'] as List;
    expect((items.last as Map)['match'], 'any');
    expect(((items.last as Map)['items'] as List).last, <String, dynamic>{
      'kind': 'state',
      'type': 'temperature',
      'config': <String, dynamic>{'above': 21},
    });
  });

  testWidgets('a routine can be saved while the blocks cannot be loaded', (
    tester,
  ) async {
    final controller = await pump(
      tester,
      task: <String, dynamic>{
        'triggers': <Map<String, dynamic>>[
          <String, dynamic>{..._mail, 'summary': 'New email'},
        ],
      },
      blocksFail: true,
    );
    await edit(tester);
    expect(find.text('New email'), findsWidgets);
    expect(find.textContaining('Not reachable'), findsOneWidget);
    controller.blocksFail = false;
    await tap(tester, find.widgetWithText(TextButton, 'Try again'));
    expect(find.text('Add trigger'), findsOneWidget);
    await save(tester);
    expect(controller.saved, isEmpty);
  });

  testWidgets('the card says when it runs and why it was held back', (
    tester,
  ) async {
    await pump(
      tester,
      task: <String, dynamic>{
        'triggers': <Map<String, dynamic>>[_mail],
        'lastSkip': <String, dynamic>{
          'at': '2026-12-01T10:00:00Z',
          'reason': 'conditions_not_met',
          'conditions': <Map<String, dynamic>>[
            <String, dynamic>{
              'path': '0',
              'condition': <String, dynamic>{'kind': 'time', 'after': '18:00'},
              'result': 'unmet',
            },
          ],
        },
      },
    );
    expect(find.text('Runs on: New email (invoice).'), findsOneWidget);
    expect(find.textContaining('from 18:00'), findsOneWidget);
  });

  for (final size in const <Size>[Size(1200, 900), Size(360, 740)]) {
    testWidgets('a long list of choices can be searched at ${size.width}', (
      tester,
    ) async {
      final controller = await pump(
        tester,
        size: size,
        task: <String, dynamic>{
          'triggers': <Map<String, dynamic>>[
            <String, dynamic>{
              'type': 'schedule',
              'config': <String, dynamic>{
                'mode': 'recurring',
                'cronExpression': '30 7 5 * *',
              },
            },
          ],
        },
      );
      await edit(tester);
      await tap(tester, find.byIcon(Icons.expand_more_rounded).first);
      await tap(tester, find.text('Day 5'));
      await tester.enterText(find.byType(TextField).last, 'nothing like it');
      await tester.pumpAndSettle();
      expect(find.text(appStrings.nothingFound), findsOneWidget);
      await tester.enterText(find.byType(TextField).last, '27');
      await tester.testTextInput.receiveAction(TextInputAction.done);
      await tester.pumpAndSettle();
      expect(find.text('Day 27'), findsOneWidget);
      await save(tester);
      final trigger = (controller.saved!['triggers'] as List).single as Map;
      expect((trigger['config'] as Map)['cronExpression'], '30 7 27 * *');
      expect(tester.takeException(), isNull);
    });
  }

  testWidgets('the editor fits a phone', (tester) async {
    await pump(
      tester,
      size: const Size(360, 740),
      task: <String, dynamic>{
        'triggers': <Map<String, dynamic>>[
          _mail,
          <String, dynamic>{
            'type': 'schedule',
            'config': <String, dynamic>{
              'mode': 'recurring',
              'cronExpression': '30 7 * * 1,3',
            },
          },
        ],
        'conditions': <String, dynamic>{
          'match': 'all',
          'items': <Map<String, dynamic>>[
            <String, dynamic>{'kind': 'time', 'after': '08:00'},
            <String, dynamic>{
              'match': 'any',
              'items': <Map<String, dynamic>>[
                <String, dynamic>{
                  'match': 'all',
                  'items': <Map<String, dynamic>>[
                    <String, dynamic>{
                      'kind': 'event',
                      'path': 'degrees',
                      'above': 1,
                      'below': 5,
                    },
                  ],
                },
              ],
            },
          ],
        },
      },
    );
    await edit(tester);
    final closed = find.descendant(
      of: find.byType(Dialog),
      matching: find.byIcon(Icons.expand_more_rounded),
    );
    // Two triggers and two conditions.
    for (var i = 0; i < 4; i += 1) {
      await tap(tester, closed.first);
    }
    expect(tester.takeException(), isNull);
  });
}
