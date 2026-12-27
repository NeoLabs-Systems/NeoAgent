part of 'main.dart';

// The blocks of the routine editor: what starts a routine, what must hold
// then, and how both read as one sentence.

/// Only the icons are coloured, with the accents of the app's own palette.
Color get _triggerTone => _accent;
Color get _conditionTone => _success;

/// How deep groups of conditions nest, the outermost included.
const int _maxConditionDepth = 3;

/// Changes a draft and redraws the editor.
typedef _Edit = void Function(VoidCallback change);

/// One part of a routine; a line leads to the next.
class _RoutineSection extends StatelessWidget {
  const _RoutineSection({
    required this.icon,
    required this.tone,
    required this.title,
    required this.children,
    this.trailing,
    this.last = false,
  });

  final IconData icon;
  final Color tone;
  final String title;
  final Widget? trailing;
  final List<Widget> children;
  final bool last;

  @override
  Widget build(BuildContext context) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: <Widget>[
        Container(
          padding: const EdgeInsets.all(14),
          decoration: BoxDecoration(
            color: _bgSecondary.withValues(alpha: 0.6),
            borderRadius: BorderRadius.circular(18),
            border: Border.all(color: _border),
          ),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: <Widget>[
              Wrap(
                spacing: 8,
                runSpacing: 6,
                crossAxisAlignment: WrapCrossAlignment.center,
                children: <Widget>[
                  Icon(icon, size: 19, color: tone),
                  Text(
                    title,
                    style: const TextStyle(
                      fontSize: 15,
                      fontWeight: FontWeight.w700,
                    ),
                  ),
                  ?trailing,
                ],
              ),
              const SizedBox(height: 12),
              ...children,
            ],
          ),
        ),
        if (!last)
          Center(
            child: Container(width: 2, height: 14, color: _borderLight),
          ),
      ],
    );
  }
}

/// A block with its name, what it is set to, and its settings.
class _RoutineBlock extends StatefulWidget {
  const _RoutineBlock({
    super.key,
    required this.icon,
    required this.tone,
    required this.title,
    required this.onRemove,
    required this.initiallyOpen,
    this.badge,
    required this.child,
  });

  final IconData icon;
  final Color tone;
  final String title;
  final VoidCallback onRemove;

  /// What was just added shows its settings; the rest reads better closed.
  final bool initiallyOpen;
  final Widget? badge;
  final Widget child;

  @override
  State<_RoutineBlock> createState() => _RoutineBlockState();
}

class _RoutineBlockState extends State<_RoutineBlock> {
  late bool _open = widget.initiallyOpen;

  @override
  Widget build(BuildContext context) {
    final _RoutineBlock(:icon, :tone, :title, :badge) = widget;
    return Material(
      color: _bgCard,
      clipBehavior: Clip.antiAlias,
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.circular(14),
        side: BorderSide(color: _open ? _borderLight : _border),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: <Widget>[
          InkWell(
            onTap: () => setState(() => _open = !_open),
            child: Padding(
              padding: const EdgeInsets.fromLTRB(10, 5, 4, 5),
              child: Row(
                children: <Widget>[
                  Container(
                    width: 32,
                    height: 32,
                    decoration: BoxDecoration(
                      color: tone.withValues(alpha: 0.12),
                      borderRadius: BorderRadius.circular(9),
                    ),
                    child: Icon(icon, size: 18, color: tone),
                  ),
                  const SizedBox(width: 12),
                  Expanded(
                    child: Padding(
                      padding: const EdgeInsets.symmetric(vertical: 8),
                      child: Text(
                        title,
                        style: const TextStyle(
                          fontSize: 14,
                          height: 1.3,
                          fontWeight: FontWeight.w600,
                        ),
                      ),
                    ),
                  ),
                  Icon(
                    _open
                        ? Icons.expand_less_rounded
                        : Icons.expand_more_rounded,
                    size: 20,
                    color: _textSecondary,
                  ),
                  IconButton(
                    tooltip: appStrings.remove,
                    onPressed: widget.onRemove,
                    icon: Icon(
                      Icons.close_rounded,
                      size: 18,
                      color: _textSecondary,
                    ),
                  ),
                ],
              ),
            ),
          ),
          if (badge != null)
            Padding(
              padding: const EdgeInsets.fromLTRB(54, 0, 12, 10),
              child: badge,
            ),
          if (_open)
            Container(
              padding: const EdgeInsets.fromLTRB(12, 14, 12, 12),
              decoration: BoxDecoration(
                border: Border(top: BorderSide(color: _border)),
              ),
              child: widget.child,
            ),
        ],
      ),
    );
  }
}

/// The word between two blocks.
class _BlockJoin extends StatelessWidget {
  const _BlockJoin(this.text);

  final String text;

  @override
  Widget build(BuildContext context) => Padding(
    padding: const EdgeInsets.symmetric(vertical: 5, horizontal: 14),
    child: Text(
      text,
      style: TextStyle(
        color: _textSecondary,
        fontSize: 12.5,
        fontWeight: FontWeight.w600,
      ),
    ),
  );
}

class _AddBlockChip extends StatelessWidget {
  const _AddBlockChip({required this.label, required this.onPressed});

  final String label;
  final VoidCallback onPressed;

  @override
  Widget build(BuildContext context) => ActionChip(
    avatar: Icon(Icons.add_rounded, size: 18, color: _textSecondary),
    label: Text(label),
    onPressed: onPressed,
  );
}

// ---- triggers ----------------------------------------------------------------

/// The settings of a trigger, or of the state a condition reads.
class _BlockSettings extends StatelessWidget {
  const _BlockSettings({
    required this.draft,
    required this.block,
    required this.edit,
    this.otherTasks = const <TaskItem>[],
    this.averageRunSeconds,
    this.loadValues,
  });

  final _BlockDraft draft;

  /// Null when it is no longer on offer.
  final TaskBlock? block;
  final _Edit edit;
  final List<TaskItem> otherTasks;
  final int? averageRunSeconds;
  final Future<List<TaskTriggerValue>> Function()? loadValues;

  @override
  Widget build(BuildContext context) {
    final block = this.block;
    if (draft.schedule case final schedule?) {
      return _ScheduleSettings(
        schedule: schedule,
        averageRunSeconds: averageRunSeconds,
        edit: edit,
      );
    }
    if (block == null) return _note(appStrings.routineBlockGone);
    if (block.byAgent) return _note(block.description);
    final account = draft.accountOf(block);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: <Widget>[
        if (block.description.isNotEmpty)
          Padding(
            padding: const EdgeInsets.only(bottom: 14),
            child: _note(block.description),
          ),
        if (block.needsAccount && block.accounts.isEmpty)
          Padding(
            padding: const EdgeInsets.only(bottom: 12),
            child: _note(appStrings.routineAccountMissing, color: _warning),
          )
        else if (block.needsAccount)
          Padding(
            padding: const EdgeInsets.only(bottom: 12),
            child: _SelectField<int>(
              label: appStrings.account,
              value: account,
              options: <_SelectOption<int>>[
                for (final entry in block.accounts)
                  _SelectOption<int>(
                    entry.id,
                    entry.label.ifEmpty(appStrings.accountArg1(entry.id)),
                    icon: Icons.account_circle_outlined,
                  ),
              ],
              onChanged: (value) => edit(() => draft.connectionId = value),
            ),
          ),
        _buildBlockFields(
          option: block,
          draft: draft.values,
          otherTasks: otherTasks,
          loadValues: loadValues,
          setLocalState: edit,
        ),
      ],
    );
  }

  static Widget _note(String text, {Color? color}) => Text(
    text,
    style: TextStyle(
      color: color ?? _textSecondary,
      fontSize: 12.5,
      height: 1.4,
    ),
  );
}

class _ScheduleSettings extends StatelessWidget {
  const _ScheduleSettings({
    required this.schedule,
    required this.averageRunSeconds,
    required this.edit,
  });

  final TaskSchedule schedule;
  final int? averageRunSeconds;
  final _Edit edit;

  Future<void> _pickRunAt(BuildContext context) async {
    final now = DateTime.now();
    final current = schedule.runAt ?? now.add(const Duration(hours: 1));
    final date = await showDatePicker(
      context: context,
      initialDate: current.isBefore(now) ? now : current,
      firstDate: now,
      lastDate: now.add(const Duration(days: 3650)),
    );
    if (date == null || !context.mounted) return;
    final time = await _pickClock(context, TimeOfDay.fromDateTime(current));
    if (time == null) return;
    edit(
      () => schedule.runAt = DateTime(
        date.year,
        date.month,
        date.day,
        time.hour,
        time.minute,
      ),
    );
  }

  void _setRepeat(TaskRepeat repeat) => edit(() {
    // Goes on from what was set, so nobody starts at an empty field.
    if (repeat == TaskRepeat.custom && schedule.cron.isEmpty) {
      schedule.cron = schedule.cronExpression;
    }
    schedule.repeat = repeat;
  });

  @override
  Widget build(BuildContext context) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: <Widget>[
        SegmentedButton<bool>(
          expandedInsets: EdgeInsets.zero,
          segments: <ButtonSegment<bool>>[
            ButtonSegment<bool>(
              value: false,
              icon: const Icon(Icons.repeat_rounded),
              label: Text(appStrings.recurring),
            ),
            ButtonSegment<bool>(
              value: true,
              icon: const Icon(Icons.event_rounded),
              label: Text(appStrings.once),
            ),
          ],
          selected: <bool>{schedule.once},
          onSelectionChanged: (selection) =>
              edit(() => schedule.once = selection.first),
        ),
        const SizedBox(height: 14),
        if (schedule.once)
          _PickerTile(
            icon: Icons.event_rounded,
            label: appStrings.runAt,
            value: schedule.runAt == null ? '–' : schedule.summary,
            onTap: () => _pickRunAt(context),
          )
        else ..._recurring(context),
      ],
    );
  }

  List<Widget> _recurring(BuildContext context) {
    final average = averageRunSeconds;
    return <Widget>[
      _SelectField<TaskRepeat>(
        label: appStrings.repeat,
        value: schedule.repeat,
        options: <_SelectOption<TaskRepeat>>[
          for (final repeat in TaskRepeat.values)
            _SelectOption<TaskRepeat>(repeat, repeat.label),
        ],
        onChanged: _setRepeat,
      ),
      const SizedBox(height: 12),
      if (schedule.repeat == TaskRepeat.custom)
        TextFormField(
          initialValue: schedule.cron,
          autocorrect: false,
          onChanged: (value) => edit(() => schedule.cron = value),
          decoration: InputDecoration(
            labelText: appStrings.cronExpression,
            helperText: appStrings.advancedMinuteHourDayMonthWeekday,
          ),
        ),
      if (schedule.repeat == TaskRepeat.weekly) ...<Widget>[
        _DayChips(
          selected: schedule.days,
          onChanged: (day, selected) => edit(() {
            if (selected) {
              schedule.days.add(day);
            } else if (schedule.days.length > 1) {
              schedule.days.remove(day);
            }
          }),
        ),
        const SizedBox(height: 12),
      ],
      if (schedule.repeat == TaskRepeat.monthly) ...<Widget>[
        _SelectField<int>(
          label: appStrings.dayOfMonth,
          value: schedule.monthDay,
          options: <_SelectOption<int>>[
            for (var day = 1; day <= 31; day += 1)
              _SelectOption<int>(day, appStrings.dayArg1(day)),
          ],
          onChanged: (value) => edit(() => schedule.monthDay = value),
        ),
        const SizedBox(height: 12),
      ],
      if (schedule.repeat.hasTime)
        _PickerTile(
          icon: Icons.access_time_rounded,
          label: appStrings.time,
          value: taskTime(schedule.time),
          onTap: () async {
            final picked = await _pickClock(context, schedule.time);
            if (picked != null) edit(() => schedule.time = picked);
          },
        ),
      SwitchListTile(
        value: schedule.finishOnTime,
        contentPadding: EdgeInsets.zero,
        title: Text(appStrings.finishAtTheScheduledTime),
        subtitle: Text(
          !schedule.finishOnTime
              ? appStrings.theRunStartsAtTheScheduled
              : average == null
              ? appStrings.thisTaskHasNoCompletedRun +
                    appStrings.scheduledTimeOnceRunsAreMeasured
              : appStrings.recentRunsTakeAboutArg1(
                      _formatTaskDuration(average),
                    ) +
                    appStrings.soTheRunStartsThatMuch,
          style: TextStyle(color: _textSecondary, fontSize: 12),
        ),
        onChanged: (value) => edit(() => schedule.finishOnTime = value),
      ),
    ];
  }
}

Future<TimeOfDay?> _pickClock(BuildContext context, TimeOfDay initial) =>
    showTimePicker(
      context: context,
      initialTime: initial,
      builder: (context, child) => MediaQuery(
        data: MediaQuery.of(context).copyWith(alwaysUse24HourFormat: true),
        child: child!,
      ),
    );

class _PickerTile extends StatelessWidget {
  const _PickerTile({
    required this.icon,
    required this.label,
    required this.value,
    required this.onTap,
    this.onClear,
  });

  final IconData icon;
  final String label;
  final String value;
  final VoidCallback onTap;
  final VoidCallback? onClear;

  @override
  Widget build(BuildContext context) => InkWell(
    borderRadius: BorderRadius.circular(14),
    onTap: onTap,
    child: _TaskEditorTile(
      child: Row(
        children: <Widget>[
          Icon(icon, size: 20, color: _textSecondary),
          const SizedBox(width: 12),
          Expanded(child: Text(label, style: TextStyle(color: _textSecondary))),
          Text(value, style: const TextStyle(fontWeight: FontWeight.w700)),
          if (onClear != null)
            InkResponse(
              onTap: onClear,
              child: Padding(
                padding: const EdgeInsets.only(left: 8),
                child: Icon(
                  Icons.close_rounded,
                  size: 18,
                  color: _textMuted,
                  semanticLabel: appStrings.clear,
                ),
              ),
            ),
        ],
      ),
    ),
  );
}

class _DayChips extends StatelessWidget {
  const _DayChips({required this.selected, required this.onChanged});

  final Set<int> selected;
  final void Function(int day, bool selected) onChanged;

  @override
  Widget build(BuildContext context) => Wrap(
    spacing: 6,
    runSpacing: 6,
    children: <Widget>[
      for (var day = 1; day <= 7; day += 1)
        FilterChip(
          label: Text(taskDay(day)),
          showCheckmark: false,
          selected: selected.contains(day),
          onSelected: (value) => onChanged(day, value),
        ),
    ],
  );
}

// ---- conditions --------------------------------------------------------------

/// "all of them" or "any of them", as part of a heading.
class _MatchPicker extends StatelessWidget {
  const _MatchPicker({required this.group, required this.edit});

  final _ConditionGroup group;
  final _Edit edit;

  @override
  Widget build(BuildContext context) => Material(
    color: _bgTertiary,
    borderRadius: BorderRadius.circular(20),
    child: Builder(
      builder: (context) => InkWell(
        borderRadius: BorderRadius.circular(20),
        onTap: () => _pick(context),
        child: Padding(
          padding: const EdgeInsets.fromLTRB(12, 5, 8, 5),
          child: Row(
            mainAxisSize: MainAxisSize.min,
            children: <Widget>[
              Flexible(
                child: Text(
                  _label(group.any),
                  style: const TextStyle(
                    fontSize: 13.5,
                    fontWeight: FontWeight.w600,
                  ),
                ),
              ),
              const SizedBox(width: 4),
              Icon(Icons.unfold_more_rounded, size: 16, color: _textSecondary),
            ],
          ),
        ),
      ),
    ),
  );

  Future<void> _pick(BuildContext context) async {
    final any = await _showSelect<bool>(
      context,
      title: appStrings.routineOnlyWhile,
      value: group.any,
      options: <_SelectOption<bool>>[
        for (final any in <bool>[false, true])
          _SelectOption<bool>(any, _label(any)),
      ],
    );
    if (any != null && any != group.any) edit(() => group.any = any);
  }

  static String _label(bool any) =>
      any ? appStrings.routineMatchAny : appStrings.routineMatchAll;
}

/// The conditions of a group, joined by its word, with buttons to add more.
class _ConditionGroupEditor extends StatelessWidget {
  const _ConditionGroupEditor({
    required this.group,
    required this.blocks,
    required this.triggers,
    required this.verdicts,
    required this.edit,
    this.path = '',
    this.depth = 1,
  });

  final _ConditionGroup group;
  final TaskBlocks blocks;

  /// The triggers of the routine; their events can be tested.
  final List<TaskBlock> triggers;

  /// How the conditions stood at the last check, by their place in the tree.
  final Map<String, _Verdict> verdicts;
  final _Edit edit;
  final String path;
  final int depth;

  static const String _groupKind = 'group';

  Future<void> _choose(BuildContext context) async {
    final kind = await _showSelect<String>(
      context,
      title: appStrings.routineAddCondition,
      value: null,
      options: <_SelectOption<String>>[
        for (final block in blocks.conditions)
          _SelectOption<String>(
            block.kind,
            block.label,
            description: block.description,
            icon: block.icon,
          ),
        if (depth < _maxConditionDepth && group.items.isNotEmpty)
          _SelectOption<String>(
            _groupKind,
            appStrings.routineGroup,
            description: appStrings.routineGroupHelp,
            icon: Icons.account_tree_outlined,
          ),
      ],
    );
    if (kind != null && context.mounted) await _add(context, kind);
  }

  Future<void> _add(BuildContext context, String kind) async {
    if (kind == _groupKind) {
      // What a group is for: the other way to join.
      edit(() => group.items.add(_ConditionGroup()..any = !group.any));
      return;
    }
    _ConditionDraft? added;
    if (kind == 'state') {
      final states = blocks.states.where((block) => block.available).toList();
      final block = await _pickBlock(
        context,
        title: blocks.condition(kind)?.label ?? kind,
        subtitle: blocks.condition(kind)?.description ?? '',
        blocks: states,
        more: states.length < blocks.states.length,
      );
      if (block != null) added = _ConditionDraft.state(block);
    } else {
      added = _ConditionDraft.added(kind);
    }
    if (added != null) edit(() => group.items.add(added!..touched = true));
  }

  @override
  Widget build(BuildContext context) {
    final join = group.any ? appStrings.routineOr : appStrings.routineAnd;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: <Widget>[
        for (final (index, item) in group.items.indexed) ...<Widget>[
          if (index > 0) _BlockJoin(join),
          _item(item, path.isEmpty ? '$index' : '$path.$index'),
        ],
        if (group.items.isNotEmpty) const SizedBox(height: 10),
        if (blocks.conditions.isNotEmpty)
          Align(
            alignment: Alignment.centerLeft,
            child: Builder(
              builder: (context) => _AddBlockChip(
                label: appStrings.routineAddCondition,
                onPressed: () => _choose(context),
              ),
            ),
          ),
      ],
    );
  }

  Widget _item(_ConditionNode item, String path) {
    void remove() => edit(() {
      group.items.remove(item);
      // Its fields let go of their controllers in the next frame.
      WidgetsBinding.instance.addPostFrameCallback((_) => item.dispose());
    });
    switch (item) {
      case final _ConditionGroup inner:
        return _RoutineBlock(
          key: ObjectKey(inner),
          icon: Icons.account_tree_outlined,
          tone: _conditionTone,
          title: appStrings.routineGroup,
          onRemove: remove,
          initiallyOpen: true,
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: <Widget>[
              _MatchPicker(group: inner, edit: edit),
              const SizedBox(height: 10),
              _ConditionGroupEditor(
                group: inner,
                blocks: blocks,
                triggers: triggers,
                verdicts: verdicts,
                edit: edit,
                path: path,
                depth: depth + 1,
              ),
            ],
          ),
        );
      case final _ConditionDraft condition:
        final verdict = verdicts[path];
        return _RoutineBlock(
          key: ObjectKey(condition),
          icon: blocks.condition(condition.kind)?.icon ?? Icons.rule_rounded,
          tone: _conditionTone,
          title: describeTaskCondition(blocks, condition.toJson(blocks))
              .ifEmpty(blocks.condition(condition.kind)?.label ?? ''),
          badge: verdict == null ? null : _VerdictLine(verdict),
          onRemove: remove,
          initiallyOpen: condition.touched,
          child: _ConditionSettings(
            condition: condition,
            blocks: blocks,
            triggers: triggers,
            edit: (change) => edit(() {
              change();
              condition.touched = true;
            }),
          ),
        );
    }
  }
}

/// [source] is the trigger that brings it, empty for all of them.
typedef _EventOption = ({String label, String source, bool number});

class _ConditionSettings extends StatelessWidget {
  const _ConditionSettings({
    required this.condition,
    required this.blocks,
    required this.triggers,
    required this.edit,
  });

  final _ConditionDraft condition;
  final TaskBlocks blocks;
  final List<TaskBlock> triggers;
  final _Edit edit;

  @override
  Widget build(BuildContext context) => Column(
    crossAxisAlignment: CrossAxisAlignment.stretch,
    children: <Widget>[
      ...switch (condition.kind) {
        'time' => _time(context),
        'event' => _event(),
        'state' => <Widget>[
          _BlockSettings(
            draft: condition.state!,
            block: blocks.state(condition.state!.type, condition.state!.saved),
            edit: edit,
          ),
        ],
        'ai' => _words(),
        _ => <Widget>[_BlockSettings._note(appStrings.routineBlockGone)],
      },
      const SizedBox(height: 10),
      Align(
        alignment: Alignment.centerLeft,
        child: FilterChip(
          label: Text(appStrings.routineInverted),
          tooltip: appStrings.routineInvertedHelp,
          selected: condition.negated,
          onSelected: (value) => edit(() => condition.negated = value),
        ),
      ),
    ],
  );

  List<Widget> _time(BuildContext context) {
    Widget clock(String label, TimeOfDay? value, void Function(TimeOfDay?) set) =>
        _PickerTile(
          icon: Icons.access_time_rounded,
          label: label,
          value: value == null ? '–' : taskTime(value),
          onTap: () async {
            final picked = await _pickClock(
              context,
              value ?? const TimeOfDay(hour: 12, minute: 0),
            );
            if (picked != null) edit(() => set(picked));
          },
          onClear: value == null ? null : () => edit(() => set(null)),
        );
    return <Widget>[
      clock(
        appStrings.routineFrom,
        condition.after,
        (value) => condition.after = value,
      ),
      const SizedBox(height: 8),
      clock(
        appStrings.routineUntil,
        condition.before,
        (value) => condition.before = value,
      ),
      const SizedBox(height: 12),
      _DayChips(
        selected: condition.days,
        onChanged: (day, selected) => edit(
          () => selected ? condition.days.add(day) : condition.days.remove(day),
        ),
      ),
      if (condition.days.isEmpty) _IntegrationHint(appStrings.routineEveryDay),
    ];
  }

  /// The values the triggers bring: once where all of them have it, otherwise
  /// for each trigger that does.
  Map<(String, String), _EventOption> _values() {
    final eventful = <String, TaskBlock>{
      for (final block in triggers)
        if (block.event.isNotEmpty) block.type: block,
    }.values.toList();
    final out = <(String, String), _EventOption>{};
    for (final block in eventful) {
      for (final value in block.event) {
        final shared = eventful.every(
          (other) => other.event.any((entry) => entry.path == value.path),
        );
        out.putIfAbsent(
          (shared ? '' : block.type, value.path),
          () => (
            label: value.label,
            source: shared ? '' : block.label,
            number: value.number,
          ),
        );
      }
    }
    return out;
  }

  List<Widget> _event() {
    final options = _values();
    final current = (condition.trigger, condition.path.text.trim());
    // Chosen while another trigger was there, or written by the agent.
    if (current.$2.isNotEmpty && !condition.typedPath) {
      options.putIfAbsent(
        current,
        () => (label: current.$2, source: '', number: false),
      );
    }
    const typed = ('', '');
    final selected = condition.typedPath
        ? typed
        : options.containsKey(current)
        ? current
        : null;
    final tests = <_ValueTest>[
      for (final test in _ValueTest.values)
        if (options[current]?.number != true || test != _ValueTest.contains)
          test,
    ];
    final test = tests.contains(condition.test) ? condition.test : tests.first;
    Widget number(TextEditingController controller, String label) => TextField(
      controller: controller,
      onChanged: (_) => edit(() {}),
      keyboardType: test.isNumber
          ? const TextInputType.numberWithOptions(decimal: true, signed: true)
          : null,
      decoration: InputDecoration(labelText: label),
    );
    return <Widget>[
      if (options.isEmpty)
        Padding(
          padding: const EdgeInsets.only(bottom: 12),
          child: _BlockSettings._note(appStrings.routineEventNeedsTrigger),
        ),
      _SelectField<(String, String)>(
        label: appStrings.routineEventValue,
        value: selected,
        options: <_SelectOption<(String, String)>>[
          for (final MapEntry(:key, :value) in options.entries)
            _SelectOption<(String, String)>(
              key,
              value.label,
              icon: value.number ? Icons.tag_rounded : Icons.notes_rounded,
              section: value.source,
            ),
          _SelectOption<(String, String)>(
            typed,
            appStrings.routineEventOther,
            icon: Icons.edit_outlined,
          ),
        ],
        onChanged: (value) => edit(() {
          condition.typedPath = value == typed;
          condition.trigger = value.$1;
          condition.path.text = value.$2;
          if (options[value]?.number == true &&
              condition.test == _ValueTest.contains) {
            condition.test = _ValueTest.equals;
          }
        }),
      ),
      const SizedBox(height: 12),
      if (condition.typedPath) ...<Widget>[
        TextField(
          controller: condition.path,
          autocorrect: false,
          onChanged: (_) => edit(() {}),
          decoration: InputDecoration(
            labelText: appStrings.routineEventPath,
            helperText: appStrings.routineEventPathHelp,
            helperMaxLines: 2,
          ),
        ),
        const SizedBox(height: 12),
      ],
      _SelectField<_ValueTest>(
        label: appStrings.routineComparison,
        value: test,
        options: <_SelectOption<_ValueTest>>[
          for (final entry in tests)
            _SelectOption<_ValueTest>(entry, entry.label, icon: entry.icon),
        ],
        onChanged: (value) => edit(() => condition.test = value),
      ),
      const SizedBox(height: 12),
      if (test == _ValueTest.between)
        Row(
          children: <Widget>[
            Expanded(child: number(condition.value, appStrings.routineFrom)),
            const SizedBox(width: 12),
            Expanded(child: number(condition.upper, appStrings.routineUntil)),
          ],
        )
      else
        number(condition.value, appStrings.routineValue),
    ];
  }

  List<Widget> _words() => <Widget>[
    TextField(
      controller: condition.text,
      minLines: 2,
      maxLines: 5,
      onChanged: (_) => edit(() {}),
      decoration: InputDecoration(
        labelText: appStrings.routineWords,
        hintText: appStrings.routineWordsExample,
        alignLabelWithHint: true,
      ),
    ),
    if (blocks.condition('ai') case final block?)
      _IntegrationHint(block.description),
  ];
}

// ---- trying it out -------------------------------------------------------------

/// How a condition stood when the editor asked the server.
typedef _Verdict = ({String result, String detail});

class _VerdictLine extends StatelessWidget {
  const _VerdictLine(this.verdict);

  final _Verdict verdict;

  @override
  Widget build(BuildContext context) {
    final (icon, color, text) = switch (verdict.result) {
      'met' => (
        Icons.check_circle_rounded,
        _success,
        appStrings.routineCheckMet,
      ),
      'unmet' => (Icons.cancel_rounded, _danger, appStrings.routineCheckUnmet),
      'unknown' => (
        Icons.help_rounded,
        _warning,
        appStrings.routineCheckUnknown,
      ),
      _ => (
        Icons.hourglass_empty_rounded,
        _textSecondary,
        appStrings.routineCheckLater,
      ),
    };
    return Row(
      children: <Widget>[
        Icon(icon, size: 15, color: color),
        const SizedBox(width: 6),
        Expanded(
          child: Text(
            verdict.detail.isEmpty ? text : '$text · ${verdict.detail}',
            style: TextStyle(color: color, fontSize: 12.5),
          ),
        ),
      ],
    );
  }
}

/// The routine in one sentence, and a button that checks it right now.
class _RoutineSentence extends StatelessWidget {
  const _RoutineSentence({
    required this.sentence,
    required this.checking,
    required this.nextRun,
    required this.problem,
    required this.onCheck,
  });

  final String sentence;
  final bool checking;

  /// What the last check said, empty before one.
  final String nextRun;
  final String problem;

  /// Null while there is nothing to check.
  final VoidCallback? onCheck;

  @override
  Widget build(BuildContext context) => Container(
    padding: const EdgeInsets.fromLTRB(14, 12, 14, 12),
    decoration: BoxDecoration(
      color: _bgSecondary,
      borderRadius: BorderRadius.circular(16),
      border: Border.all(color: _border),
    ),
    child: Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: <Widget>[
        Semantics(
          liveRegion: true,
          child: Text(
            sentence,
            style: const TextStyle(fontSize: 14, height: 1.5),
          ),
        ),
        if (problem.isNotEmpty || nextRun.isNotEmpty)
          Padding(
            padding: const EdgeInsets.only(top: 6),
            child: Text(
              problem.isNotEmpty ? problem : nextRun,
              style: TextStyle(
                color: problem.isNotEmpty ? _danger : _textSecondary,
                fontSize: 12.5,
              ),
            ),
          ),
        if (onCheck != null)
          TextButton.icon(
            style: TextButton.styleFrom(padding: EdgeInsets.zero),
            onPressed: checking ? null : onCheck,
            icon: checking
                ? const SizedBox.square(
                    dimension: 14,
                    child: CircularProgressIndicator(strokeWidth: 2),
                  )
                : const Icon(Icons.fact_check_outlined, size: 18),
            label: Text(appStrings.routineCheckNow),
          ),
      ],
    ),
  );
}
