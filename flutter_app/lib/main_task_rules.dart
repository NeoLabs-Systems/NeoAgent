part of 'main.dart';

// The triggers and conditions of a routine while they are edited. A draft
// knows how it is saved and what it still lacks; its widgets are in
// main_task_blocks.dart.

/// One trigger, or one state a condition reads: a block and its settings.
class _BlockDraft {
  _BlockDraft(
    this.type,
    Map<String, dynamic> config, {
    this.id,
    this.summary = '',
    this.added = false,
  }) : saved = config,
      values = _BlockValues(config),
      connectionId = int.tryParse('${config['connectionId']}'),
      schedule = type == 'schedule' ? TaskSchedule.fromConfig(config) : null;

  _BlockDraft.of(TaskBlock block)
    : this(block.type, block.fixed, added: true);

  /// The id of a stored trigger, which keeps what it has seen so far.
  final int? id;
  final String type;
  final Map<String, dynamic> saved;

  /// The server's words for it, for a block that is no longer on offer.
  final String summary;

  /// It is new, and its settings are still to be made.
  final bool added;
  final _BlockValues values;
  final TaskSchedule? schedule;
  int? connectionId;

  void dispose() => values.dispose();

  /// The account it uses; the only one there is needs no choice.
  int? accountOf(TaskBlock block) =>
      connectionId ??
      (block.accounts.length == 1 ? block.accounts.single.id : null);

  /// Writes its settings into [config] and returns what is missing, or null.
  /// Without its [block] they stay as they were.
  String? writeTo(TaskBlock? block, Map<String, dynamic> config) {
    if (schedule case final schedule?) {
      config.addAll(schedule.toConfig());
      return schedule.problem;
    }
    config.addAll(saved);
    if (block == null || block.byAgent) return null;
    // Settings the editor has no field for are kept.
    for (final field in block.fields) {
      config.remove(field.key);
      if (field.key.startsWith(taskParamsPrefix)) config.remove('params');
    }
    config.addAll(block.fixed);
    String? problem;
    if (block.needsAccount) {
      final account = accountOf(block);
      if (block.accounts.any((entry) => entry.id == account)) {
        config['connectionId'] = account;
      } else {
        problem = appStrings.routineAccountMissing;
      }
    }
    final invalid = values.writeTo(block.fields, config);
    return problem ??
        (invalid == null ? null : appStrings.fieldMissingOrInvalidArg1(invalid));
  }

  Map<String, dynamic> toJson(TaskBlock? block) {
    final config = <String, dynamic>{};
    writeTo(block, config);
    return <String, dynamic>{
      'id': ?id,
      'type': type,
      'config': config,
      if (summary.isNotEmpty) 'summary': summary,
    };
  }
}

/// How a condition compares a value of the event.
enum _ValueTest {
  contains,
  equals,
  above,
  below,
  between;

  bool get isNumber => index >= above.index;

  IconData get icon => switch (this) {
    contains => Icons.manage_search_rounded,
    equals => Icons.drag_handle_rounded,
    above => Icons.arrow_upward_rounded,
    below => Icons.arrow_downward_rounded,
    between => Icons.height_rounded,
  };

  String get label => switch (this) {
    contains => appStrings.routineContains,
    equals => appStrings.routineEquals,
    above => appStrings.routineAbove,
    below => appStrings.routineBelow,
    between => appStrings.routineBetween,
  };
}

sealed class _ConditionNode {
  static _ConditionNode fromJson(Map<String, dynamic> json) =>
      json['items'] is List
      ? _ConditionGroup.fromJson(json)
      : _ConditionDraft(json);

  Map<String, dynamic> toJson(TaskBlocks blocks);

  /// What is missing, or null when it can be saved.
  String? problem(TaskBlocks blocks);

  void dispose();
}

/// Conditions that must all hold, or any of them.
class _ConditionGroup extends _ConditionNode {
  _ConditionGroup();

  factory _ConditionGroup.fromJson(Map<String, dynamic>? json) {
    final group = _ConditionGroup()..any = json?['match'] == 'any';
    if (json?['items'] case final List<dynamic> items) {
      for (final item in items.whereType<Map<dynamic, dynamic>>()) {
        group.items.add(
          _ConditionNode.fromJson(Map<String, dynamic>.from(item)),
        );
      }
    }
    return group;
  }

  bool any = false;
  final List<_ConditionNode> items = <_ConditionNode>[];

  Iterable<_ConditionDraft> get conditions sync* {
    for (final item in items) {
      switch (item) {
        case final _ConditionDraft condition:
          yield condition;
        case final _ConditionGroup group:
          yield* group.conditions;
      }
    }
  }

  @override
  Map<String, dynamic> toJson(TaskBlocks blocks) => <String, dynamic>{
    'match': any ? 'any' : 'all',
    'items': <Map<String, dynamic>>[
      for (final item in items)
        if (item is! _ConditionGroup || item.conditions.isNotEmpty)
          item.toJson(blocks),
    ],
  };

  @override
  String? problem(TaskBlocks blocks) =>
      items.map((item) => item.problem(blocks)).nonNulls.firstOrNull;

  @override
  void dispose() {
    for (final item in items) {
      item.dispose();
    }
  }
}

/// One condition. One the person did not touch is saved as it was, so nothing
/// the agent wrote gets lost here.
class _ConditionDraft extends _ConditionNode {
  _ConditionDraft(this.saved)
    : kind = '${saved['kind']}',
      negated = saved['not'] == true,
      after = _clock(saved['after']),
      before = _clock(saved['before']),
      days = <int>{
        if (saved['days'] case final List<dynamic> names)
          for (final name in names) ?taskDayNumbers[name],
      },
      trigger = '${saved['trigger'] ?? ''}',
      path = TextEditingController(text: '${saved['path'] ?? ''}'),
      text = TextEditingController(text: '${saved['text'] ?? ''}'),
      state = saved['kind'] == 'state'
          ? _BlockDraft(
              '${saved['type']}',
              Map<String, dynamic>.from(saved['config'] as Map? ?? {}),
            )
          : null {
    final above = saved['above'], below = saved['below'];
    if (above != null && below != null) {
      test = _ValueTest.between;
    } else {
      test = _ValueTest.values.firstWhere(
        (test) => '${saved[test.name] ?? ''}'.isNotEmpty,
        orElse: () => _ValueTest.contains,
      );
    }
    final value = test == _ValueTest.between ? above : saved[test.name];
    this.value = TextEditingController(text: '${value ?? ''}');
    upper = TextEditingController(text: '${below ?? ''}');
  }

  factory _ConditionDraft.added(String kind) => _ConditionDraft(
    <String, dynamic>{
      'kind': kind,
      if (kind == 'time') ...<String, dynamic>{
        'after': '08:00',
        'before': '18:00',
      },
    },
  );

  _ConditionDraft.state(TaskBlock block)
    : this(<String, dynamic>{
        'kind': 'state',
        'type': block.type,
        'config': block.fixed,
      });

  final Map<String, dynamic> saved;
  final String kind;
  bool touched = false;
  bool negated;

  // time
  TimeOfDay? after;
  TimeOfDay? before;
  final Set<int> days;

  // event
  /// The type of the only trigger it is about; empty for every one.
  String trigger;
  final TextEditingController path;

  /// The path is typed instead of picked.
  bool typedPath = false;
  late _ValueTest test;
  late final TextEditingController value;
  late final TextEditingController upper;

  // ai
  final TextEditingController text;

  final _BlockDraft? state;

  static TimeOfDay? _clock(Object? value) {
    final parts = '$value'.split(':').map(int.tryParse).toList();
    return parts.length == 2 && !parts.contains(null)
        ? TimeOfDay(hour: parts[0]!, minute: parts[1]!)
        : null;
  }

  static num? _number(TextEditingController controller) =>
      num.tryParse(controller.text.trim().replaceAll(',', '.'));

  TaskBlock? _stateBlock(TaskBlocks blocks) =>
      state == null ? null : blocks.state(state!.type, state!.saved);

  @override
  Map<String, dynamic> toJson(TaskBlocks blocks) {
    if (!touched) return saved;
    return <String, dynamic>{
      'kind': kind,
      if (negated) 'not': true,
      ...switch (kind) {
        'time' => <String, dynamic>{
          if (after != null) 'after': taskTime(after!),
          if (before != null) 'before': taskTime(before!),
          'days': <String>[
            for (final entry in taskDayNumbers.entries)
              if (days.contains(entry.value)) entry.key,
          ],
        },
        'event' => <String, dynamic>{
          if (trigger.isNotEmpty) 'trigger': trigger,
          'path': path.text.trim(),
          ...switch (test) {
            _ValueTest.contains || _ValueTest.equals => <String, dynamic>{
              test.name: value.text.trim(),
            },
            _ValueTest.above || _ValueTest.below => <String, dynamic>{
              test.name: _number(value),
            },
            _ValueTest.between => <String, dynamic>{
              'above': _number(value),
              'below': _number(upper),
            },
          },
        },
        'state' => <String, dynamic>{
          'type': state!.type,
          'config': state!.toJson(_stateBlock(blocks))['config'],
        },
        'ai' => <String, dynamic>{'text': text.text.trim()},
        _ => saved,
      },
    };
  }

  @override
  String? problem(TaskBlocks blocks) {
    if (!touched) return null;
    final label = blocks.condition(kind)?.label ?? kind;
    final missing = switch (kind) {
      'time' =>
        after == null && before == null && days.isEmpty ||
            after != null && after == before
        ? appStrings.routineTimeMissing
        : null,
      'event' =>
        path.text.trim().isEmpty ||
            value.text.trim().isEmpty ||
            test.isNumber && _number(value) == null ||
            test == _ValueTest.between && _number(upper) == null
        ? appStrings.routineValueMissing
        : null,
      'state' => state!.writeTo(_stateBlock(blocks), <String, dynamic>{}),
      'ai' => text.text.trim().isEmpty ? appStrings.routineWordsMissing : null,
      _ => null,
    };
    return missing == null ? null : '$label: $missing';
  }

  @override
  void dispose() {
    for (final controller in <TextEditingController>[path, value, upper, text]) {
      controller.dispose();
    }
    state?.dispose();
  }
}

/// Everything that decides when a routine runs, while it is edited.
class _RoutineRules {
  _RoutineRules(TaskItem? task)
    : triggers = <_BlockDraft>[
        for (final trigger in task?.triggers ?? const <TaskTrigger>[])
          _BlockDraft(
            trigger.type,
            trigger.config,
            id: trigger.id,
            summary: trigger.summary,
          ),
      ],
      conditions = _ConditionGroup.fromJson(task?.conditions),
      triggersTouched = task == null,
      conditionsTouched = task == null;

  final List<_BlockDraft> triggers;
  final _ConditionGroup conditions;

  /// What was not touched is not sent, so a routine can be renamed although
  /// one of its triggers lost its account.
  bool triggersTouched;
  bool conditionsTouched;

  void add(_BlockDraft trigger, TaskBlocks blocks) {
    triggers.add(trigger);
    triggersTouched = true;
    _narrowConditions(blocks);
  }

  /// A condition on a value only one of the triggers brings is about that
  /// trigger, and must not hold back the others.
  void _narrowConditions(TaskBlocks blocks) {
    final events = <String, Set<String>>{
      for (final trigger in triggers)
        if (blocks.trigger(trigger.type, trigger.saved)?.event
            case final event? when event.isNotEmpty)
          trigger.type: <String>{for (final value in event) value.path},
    };
    for (final condition in conditions.conditions) {
      if (condition.kind != 'event' || condition.trigger.isNotEmpty) continue;
      final owners = events.keys.where(
        (type) => events[type]!.contains(condition.path.text),
      );
      if (events.length > 1 && owners.length == 1) {
        condition
          ..trigger = owners.single
          ..touched = true;
        conditionsTouched = true;
      }
    }
  }

  List<Map<String, dynamic>> triggersJson(TaskBlocks blocks) =>
      <Map<String, dynamic>>[
        for (final trigger in triggers)
          trigger.toJson(blocks.trigger(trigger.type, trigger.saved)),
      ];

  Map<String, dynamic>? conditionsJson(TaskBlocks blocks) =>
      conditions.conditions.isEmpty ? null : conditions.toJson(blocks);

  Map<String, dynamic> toJson(TaskBlocks blocks) => <String, dynamic>{
    if (triggersTouched) 'triggers': triggersJson(blocks),
    if (conditionsTouched) 'conditions': conditionsJson(blocks),
  };

  /// What is missing, or null when it can be saved.
  String? problem(TaskBlocks blocks) {
    if (triggersTouched) {
      for (final trigger in triggers) {
        final block = blocks.trigger(trigger.type, trigger.saved);
        final problem = trigger.writeTo(block, <String, dynamic>{});
        if (problem != null) {
          return block == null ? problem : '${block.label}: $problem';
        }
      }
    }
    return conditionsTouched ? conditions.problem(blocks) : null;
  }

  void dispose() {
    for (final trigger in triggers) {
      trigger.dispose();
    }
    conditions.dispose();
  }
}
