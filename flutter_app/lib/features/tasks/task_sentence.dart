import '../../src/l10n/app_language.dart';
import 'task_blocks.dart';
import 'task_schedule.dart';

// A routine in words anybody understands, put together from the same blocks
// as its editor.

/// What starts a routine and when it may run, as one sentence.
String taskSentence(
  TaskBlocks blocks, {
  required Iterable<Map<String, dynamic>> triggers,
  required Map<String, dynamic>? conditions,
  Map<int, String> taskNames = const <int, String>{},
}) {
  final starts = <String>[
    for (final trigger in triggers)
      describeTaskTrigger(blocks, trigger, taskNames: taskNames),
  ].join(' ${appStrings.routineOr} ');
  if (starts.isEmpty) return appStrings.routineSentenceOnDemand;
  final only = conditions == null
      ? ''
      : describeTaskCondition(blocks, conditions);
  return only.isEmpty
      ? appStrings.routineSentenceArg1(starts)
      : appStrings.routineSentenceArg1OnlyArg2(starts, only);
}

/// A trigger, `{type, config, summary?}`, in a few words.
String describeTaskTrigger(
  TaskBlocks blocks,
  Map<String, dynamic> trigger, {
  Map<int, String> taskNames = const <int, String>{},
}) {
  final type = trigger['type']?.toString() ?? '';
  final config = _map(trigger['config']);
  if (type == 'schedule') return TaskSchedule.fromConfig(config).summary;
  final block = blocks.trigger(type, config);
  if (block == null) {
    final summary = trigger['summary']?.toString() ?? '';
    return summary.isEmpty ? type.replaceAll('_', ' ') : summary;
  }
  return _withSettings(block, config, taskNames);
}

/// A condition or a group of them in a few words.
String describeTaskCondition(TaskBlocks blocks, Map<String, dynamic> node) {
  final items = node['items'];
  if (items is List) {
    final parts = <String>[
      for (final item in items.whereType<Map<dynamic, dynamic>>())
        if (item['items'] is List && items.length > 1)
          '(${describeTaskCondition(blocks, _map(item))})'
        else
          describeTaskCondition(blocks, _map(item)),
    ];
    final or = node['match'] == 'any';
    return parts.join(' ${or ? appStrings.routineOr : appStrings.routineAnd} ');
  }
  final text = switch (node['kind']) {
    'time' => _time(node),
    'state' => switch (blocks.state('${node['type']}', _map(node['config']))) {
      final block? => _withSettings(block, _map(node['config']), const {}),
      null => '${node['type']}'.replaceAll('_', ' '),
    },
    'event' => _event(blocks, node),
    'ai' => appStrings.routineQuotedArg1('${node['text'] ?? ''}'),
    final kind => '$kind',
  };
  return node['not'] == true ? appStrings.routineNotArg1(text) : text;
}

const Map<String, int> taskDayNumbers = <String, int>{
  'mon': 1,
  'tue': 2,
  'wed': 3,
  'thu': 4,
  'fri': 5,
  'sat': 6,
  'sun': 7,
};

String _time(Map<String, dynamic> node) {
  final after = node['after']?.toString() ?? '';
  final before = node['before']?.toString() ?? '';
  final days = <int>[
    if (node['days'] case final List<dynamic> names)
      for (final name in names) ?taskDayNumbers[name],
  ];
  return <String>[
    if (days.isNotEmpty) taskDays(days),
    if (after.isNotEmpty && before.isNotEmpty)
      '$after – $before'
    else if (after.isNotEmpty)
      appStrings.routineFromArg1(after)
    else if (before.isNotEmpty)
      appStrings.routineUntilArg1(before),
  ].join(', ');
}

String _event(TaskBlocks blocks, Map<String, dynamic> node) {
  final path = node['path']?.toString() ?? '';
  final trigger = node['trigger']?.toString() ?? '';
  final label = blocks.triggers
      .where((block) => trigger.isEmpty || block.type == trigger)
      .expand((block) => block.event)
      .where((value) => value.path == path)
      .firstOrNull
      ?.label;
  return <String>[
    label ?? path,
    if (_said(node['equals'])) appStrings.routineEqualsArg1('${node['equals']}'),
    if (_said(node['contains']))
      appStrings.routineContainsArg1('${node['contains']}'),
    if (node['above'] != null) '> ${node['above']}',
    if (node['below'] != null) '< ${node['below']}',
  ].join(' ');
}

/// The block's name with the settings that say what it is about.
String _withSettings(
  TaskBlock block,
  Map<String, dynamic> config,
  Map<int, String> taskNames,
) {
  final details = <String>[];
  for (final field in block.fields) {
    final value = readTaskSetting(config, field.key);
    if (!_said(value) || value == field.defaultValue) continue;
    final text = switch (field.kind) {
      TaskFieldKind.toggle => null,
      TaskFieldKind.choice =>
        field.choices.where((choice) => choice.value == value).firstOrNull?.label,
      TaskFieldKind.task => taskNames[value],
      TaskFieldKind.list => value is List ? value.join(', ') : '$value',
      TaskFieldKind.number => switch (field.key) {
        'above' => '> $value',
        'below' => '< $value',
        // How often it looks says nothing about what starts it.
        'checkIntervalMinutes' => null,
        _ => '${field.label}: $value',
      },
      TaskFieldKind.text || TaskFieldKind.value => '$value',
    };
    if (text != null) details.add(text);
  }
  if (details.isEmpty) return block.label;
  return '${block.label} (${details.take(3).join(', ')})';
}

/// Starts the keys of settings saved in the config's `params` object.
const String taskParamsPrefix = 'params.';

Object? readTaskSetting(Map<String, dynamic> config, String key) =>
    key.startsWith(taskParamsPrefix)
    ? _map(config['params'])[key.substring(taskParamsPrefix.length)]
    : config[key];

bool _said(Object? value) =>
    value != null && value != '' && !(value is List && value.isEmpty);

Map<String, dynamic> _map(Object? value) =>
    value is Map ? Map<String, dynamic>.from(value) : const <String, dynamic>{};
