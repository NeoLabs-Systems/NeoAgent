import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:neoagent_flutter/features/tasks/task_blocks.dart';
import 'package:neoagent_flutter/features/tasks/task_schedule.dart';
import 'package:neoagent_flutter/features/tasks/task_sentence.dart';
import 'package:neoagent_flutter/main.dart';
import 'package:neoagent_flutter/src/l10n/app_language.dart';

import '../support/task_blocks.dart';

void main() {
  setUp(() => currentAppLanguage = AppLanguage.english);
  tearDown(() => currentAppLanguage = AppLanguage.english);

  test('a state leaves out what only makes sense for a trigger', () {
    final block = taskBlocks().states.single;
    expect(block.label, 'Temperature');
    expect(block.fields.map((field) => field.key), <String>['above']);
  });

  test('an icon the app does not know yet gets a plain one', () {
    expect(
      taskBlocks().trigger('temperature', const {})!.icon,
      Icons.extension_outlined,
    );
  });

  test('blocks of the same type are told apart by what is fixed', () {
    final blocks = TaskBlocks.fromJson(<String, dynamic>{
      'triggers': <Map<String, dynamic>>[
        for (final name in <String>['new', 'paid'])
          <String, dynamic>{
            'type': 'custom_integration',
            'label': name,
            'fixed': <String, dynamic>{'trigger': name},
          },
      ],
    });
    expect(
      blocks.trigger('custom_integration', {'trigger': 'paid', 'x': 1})!.label,
      'paid',
    );
    expect(blocks.trigger('custom_integration', {'trigger': 'gone'}), isNull);
  });

  test('every way to repeat survives being saved', () {
    const crons = <String>[
      '*/15 * * * *',
      '0 * * * *',
      '15 9 * * *',
      '30 7 * * 1-5',
      '0 18 * * 2,4',
      '0 8 31 * *',
      '7 3 1-5 */2 *',
    ];
    for (final cron in crons) {
      final schedule = TaskSchedule.fromConfig(<String, dynamic>{
        'mode': 'recurring',
        'cronExpression': cron,
      });
      expect(schedule.problem, isNull, reason: cron);
      expect(schedule.toConfig()['cronExpression'], cron);
    }
  });

  test('a routine reads as one sentence', () {
    String sentence(
      List<Map<String, dynamic>> triggers, [
      Map<String, dynamic>? conditions,
    ]) => taskSentence(taskBlocks(), triggers: triggers, conditions: conditions);

    expect(sentence(const []), 'Runs only when you start it.');
    expect(
      sentence(
        <Map<String, dynamic>>[
          <String, dynamic>{
            'type': 'mail',
            'config': <String, dynamic>{'query': 'invoice'},
          },
          <String, dynamic>{
            'type': 'temperature',
            'config': <String, dynamic>{'above': 25},
          },
        ],
        <String, dynamic>{
          'match': 'all',
          'items': <Map<String, dynamic>>[
            <String, dynamic>{
              'kind': 'time',
              'after': '08:00',
              'before': '18:00',
              'days': <String>['mon', 'tue', 'wed', 'thu', 'fri'],
            },
            <String, dynamic>{
              'match': 'any',
              'items': <Map<String, dynamic>>[
                <String, dynamic>{
                  'kind': 'event',
                  'path': 'subject',
                  'contains': 'urgent',
                },
                <String, dynamic>{'kind': 'ai', 'text': 'spam', 'not': true},
              ],
            },
          ],
        },
      ),
      'Runs on: New email (invoice) or Temperature changes (> 25) – but only '
      'while: Mon – Fri, 08:00 – 18:00 and (Subject contains “urgent” or not: '
      '“spam”).',
    );
    // A block this app has never heard of still says what the server says.
    expect(
      sentence(<Map<String, dynamic>>[
        <String, dynamic>{
          'type': 'moon_phase',
          'config': <String, dynamic>{},
          'summary': 'Full moon',
        },
      ]),
      'Runs on: Full moon.',
    );
  });

  test('a routine from an older server has its only trigger', () {
    TaskItem task(String type) => TaskItem.fromJson(<String, dynamic>{
      'id': 1,
      'name': 'A',
      'triggerType': type,
      'triggerConfig': <String, dynamic>{'query': 'x'},
      'triggerSummary': 'Mail',
    });
    expect(task('manual').triggers, isEmpty);
    final trigger = task('mail').triggers.single;
    expect(trigger.type, 'mail');
    expect(trigger.config, <String, dynamic>{'query': 'x'});
    expect(trigger.summary, 'Mail');
  });
}
