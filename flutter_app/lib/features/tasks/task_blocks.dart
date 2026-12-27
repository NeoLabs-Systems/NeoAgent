import 'package:material_ui/material_ui.dart';

// What a routine is put together from, as the server lists it: triggers with
// their settings and the kinds of conditions. The app knows none of them
// itself, so a new trigger needs no change here.

enum TaskFieldKind {
  text,
  number,
  toggle,
  list,
  choice,
  task,

  /// The path of a value in what the trigger finds, picked from what it finds
  /// right now or typed.
  value,
}

class TaskFieldChoice {
  const TaskFieldChoice(this.value, this.label, {this.triggerOnly = false});

  final String value;
  final String label;
  final bool triggerOnly;
}

/// One setting of a block.
class TaskField {
  const TaskField(
    this.key,
    this.label, {
    this.kind = TaskFieldKind.text,
    this.helper,
    this.required = false,
    this.choices = const <TaskFieldChoice>[],
    this.defaultValue,
    this.triggerOnly = false,
  });

  factory TaskField.fromJson(Map<dynamic, dynamic> json) => TaskField(
    _text(json['key']),
    _text(json['label']),
    kind: TaskFieldKind.values.firstWhere(
      (kind) => kind.name == json['kind'],
      orElse: () => TaskFieldKind.text,
    ),
    helper: _text(json['helper']).isEmpty ? null : _text(json['helper']),
    required: json['required'] == true,
    choices: <TaskFieldChoice>[
      for (final choice in _maps(json['choices']))
        TaskFieldChoice(
          _text(choice['value']),
          _text(choice['label']),
          triggerOnly: choice['triggerOnly'] == true,
        ),
    ],
    defaultValue: json['default'],
    triggerOnly: json['triggerOnly'] == true,
  );

  /// Where the setting goes; "params.x" is x in the params object.
  final String key;
  final String label;
  final TaskFieldKind kind;
  final String? helper;
  final bool required;
  final List<TaskFieldChoice> choices;
  final Object? defaultValue;

  /// Makes no sense in a condition on the present state.
  final bool triggerOnly;

  TaskField forState() => TaskField(
    key,
    label,
    kind: kind,
    helper: helper,
    required: required,
    choices: choices.where((choice) => !choice.triggerOnly).toList(),
    defaultValue: defaultValue,
  );
}

/// A value of a trigger's event that a condition can test.
typedef TaskEventValue = ({String path, String label, bool number});

/// A connected account a trigger can use.
typedef TaskBlockAccount = ({int id, String label});

/// A block to pick: a trigger, a state to check, or a check of the result.
class TaskBlock {
  const TaskBlock({
    required this.type,
    required this.label,
    required this.description,
    required this.icon,
    String? key,
    this.section = '',
    this.needsAccount = false,
    this.accounts = const <TaskBlockAccount>[],
    this.available = true,
    this.byAgent = false,
    this.fixed = const <String, dynamic>{},
    this.fields = const <TaskField>[],
    this.event = const <TaskEventValue>[],
    this.state,
  }) : key = key ?? type;

  factory TaskBlock.fromJson(Map<dynamic, dynamic> json) {
    final fields = <TaskField>[
      for (final field in _maps(json['fields'])) TaskField.fromJson(field),
    ];
    final accounts = <TaskBlockAccount>[
      for (final account in _maps(json['accounts']))
        (
          id: (account['id'] as num?)?.toInt() ?? 0,
          label: _text(account['label']),
        ),
    ];
    final icon = taskBlockIcon(_text(json['icon']));
    final needsAccount = _text(json['providerKey']).isNotEmpty;
    final fixed = Map<String, dynamic>.from(json['fixed'] as Map? ?? {});
    final state = json['state'];
    return TaskBlock(
      key: _text(json['key']),
      type: _text(json['type']),
      section: _text(json['section']),
      label: _text(json['label']),
      description: _text(json['description']),
      icon: icon,
      needsAccount: needsAccount,
      accounts: accounts,
      available: json['available'] != false,
      byAgent: json['byAgent'] == true,
      fixed: fixed,
      fields: fields,
      event: <TaskEventValue>[
        for (final value in _maps(json['event']))
          (
            path: _text(value['path']),
            label: _text(value['label']),
            number: value['kind'] == 'number',
          ),
      ],
      state: state is! Map
          ? null
          : TaskBlock(
              key: _text(json['key']),
              type: _text(json['type']),
              section: _text(json['section']),
              label: _text(state['label']),
              description: _text(state['description']),
              icon: icon,
              needsAccount: needsAccount,
              accounts: accounts,
              available: json['available'] != false,
              fixed: fixed,
              fields: <TaskField>[
                for (final field in fields)
                  if (!field.triggerOnly) field.forState(),
              ],
            ),
    );
  }

  /// Tells blocks of the same type apart.
  final String key;
  final String type;
  final String section;
  final String label;
  final String description;
  final IconData icon;
  final bool needsAccount;
  final List<TaskBlockAccount> accounts;

  /// Nothing has to be connected first.
  final bool available;

  /// Set up by the agent, not in the editor.
  final bool byAgent;

  /// Settings that belong to the block and are saved as they are.
  final Map<String, dynamic> fixed;
  final List<TaskField> fields;
  final List<TaskEventValue> event;

  /// The same block as a condition on how things are, when it can be one.
  final TaskBlock? state;

  /// Whether a saved trigger of [type] with [config] is this block.
  bool matches(String type, Map<String, dynamic> config) =>
      this.type == type &&
      fixed.entries.every((entry) => config[entry.key] == entry.value);
}

/// One kind of condition.
class TaskConditionBlock {
  const TaskConditionBlock({
    required this.kind,
    required this.label,
    required this.description,
    required this.icon,
  });

  final String kind;
  final String label;
  final String description;
  final IconData icon;
}

/// Everything a routine can be put together from.
class TaskBlocks {
  const TaskBlocks({
    this.triggers = const <TaskBlock>[],
    this.conditions = const <TaskConditionBlock>[],
  });

  factory TaskBlocks.fromJson(Map<dynamic, dynamic> json) => TaskBlocks(
    triggers: <TaskBlock>[
      for (final block in _maps(json['triggers'])) TaskBlock.fromJson(block),
    ],
    conditions: <TaskConditionBlock>[
      for (final block in _maps(json['conditions']))
        TaskConditionBlock(
          kind: _text(block['kind']),
          label: _text(block['label']),
          description: _text(block['description']),
          icon: taskBlockIcon(_text(block['icon'])),
        ),
    ],
  );

  static const TaskBlocks empty = TaskBlocks();

  final List<TaskBlock> triggers;
  final List<TaskConditionBlock> conditions;

  bool get isEmpty => triggers.isEmpty;

  /// The triggers that can also be asked how things are.
  List<TaskBlock> get states => <TaskBlock>[
    for (final block in triggers) ?block.state,
  ];

  TaskBlock? trigger(String type, Map<String, dynamic> config) =>
      triggers.where((block) => block.matches(type, config)).firstOrNull;

  TaskBlock? state(String type, Map<String, dynamic> config) =>
      states.where((block) => block.matches(type, config)).firstOrNull;

  TaskConditionBlock? condition(String kind) =>
      conditions.where((block) => block.kind == kind).firstOrNull;
}

/// The icon a block names; one this app does not know yet gets a plain one.
/// Icons have to be listed, as the build leaves out all that code never names.
IconData taskBlockIcon(String name) =>
    _icons[name] ?? Icons.extension_outlined;

const Map<String, IconData> _icons = <String, IconData>{
  'account_tree': Icons.account_tree_rounded,
  'add_reaction': Icons.add_reaction_rounded,
  'alarm': Icons.alarm_rounded,
  'auto_awesome': Icons.auto_awesome_rounded,
  'bug_report': Icons.bug_report_rounded,
  'calendar_month': Icons.calendar_month_rounded,
  'chat_bubble': Icons.chat_bubble_rounded,
  'cloud_upload': Icons.cloud_upload_rounded,
  'cloudy_snowing': Icons.cloudy_snowing,
  'commit': Icons.commit_rounded,
  'edit_note': Icons.edit_note_rounded,
  'error': Icons.error_rounded,
  'event': Icons.event_rounded,
  'event_available': Icons.event_available_rounded,
  'event_note': Icons.event_note_rounded,
  'extension': Icons.extension_rounded,
  'folder_shared': Icons.folder_shared_rounded,
  'forum': Icons.forum_rounded,
  'groups': Icons.groups_rounded,
  'link_off': Icons.link_off_rounded,
  'mail': Icons.mail_rounded,
  'markunread': Icons.markunread_rounded,
  'merge_type': Icons.merge_type_rounded,
  'mode_comment': Icons.mode_comment_rounded,
  'monitor_heart': Icons.monitor_heart_rounded,
  'music_note': Icons.music_note_rounded,
  'note_add': Icons.note_add_rounded,
  'notifications_active': Icons.notifications_active_rounded,
  'person_add_alt_1': Icons.person_add_alt_1_rounded,
  'person_remove_alt_1': Icons.person_remove_alt_1_rounded,
  'place': Icons.place_rounded,
  'post_add': Icons.post_add_rounded,
  'power_off': Icons.power_off_rounded,
  'psychology_alt': Icons.psychology_alt_rounded,
  'public': Icons.public_rounded,
  'record_voice_over': Icons.record_voice_over_rounded,
  'rule': Icons.rule_rounded,
  'schedule': Icons.schedule_rounded,
  'sensors': Icons.sensors_rounded,
  'summarize': Icons.summarize_rounded,
  'table_rows': Icons.table_rows_rounded,
  'travel_explore': Icons.travel_explore_rounded,
  'upload_file': Icons.upload_file_rounded,
  'view_kanban': Icons.view_kanban_rounded,
  'watch': Icons.watch_rounded,
  'webhook': Icons.webhook_rounded,
};

String _text(Object? value) => value?.toString() ?? '';

Iterable<Map<dynamic, dynamic>> _maps(Object? value) =>
    value is List ? value.whereType<Map<dynamic, dynamic>>() : const [];
