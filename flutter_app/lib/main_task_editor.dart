part of 'main.dart';

/// Creates a routine or changes [task]: what starts it, when it may run, and
/// what the agent does then. What it is put together from comes from the
/// server, see [TaskBlocks].
class _TaskEditor extends StatefulWidget {
  const _TaskEditor({
    required this.controller,
    required this.task,
    required this.agentId,
  });

  final NeoAgentController controller;
  final TaskItem? task;
  final String? agentId;

  @override
  State<_TaskEditor> createState() => _TaskEditorState();
}

class _TaskEditorState extends State<_TaskEditor> {
  final GlobalKey<FormState> _form = GlobalKey<FormState>();
  late final TextEditingController _name = TextEditingController(
    text: task?.name ?? '',
  );
  late final TextEditingController _prompt = TextEditingController(
    text: task?.prompt ?? '',
  );
  late _RoutineRules _rules = _RoutineRules(task);
  late final List<_TaskCheckDraft> _checks = _TaskCheckDraft.listFrom(
    task?.taskConfig['checks'],
  );
  late TaskDeliveryTarget? _delivery = _taskDeliveryTargetFromTask(task);
  late bool _enabled = task?.enabled ?? true;
  late bool _loopPaused = task?.loopPaused ?? false;
  late String _model = _savedModel();
  late String? _agentId = _knownAgent();

  TaskBlocks _blocks = TaskBlocks.empty;
  bool _loadingBlocks = true;
  String _blocksError = '';

  // The last check; any change makes it stale.
  bool _checking = false;
  Map<String, _Verdict> _verdicts = const <String, _Verdict>{};
  String _nextRun = '';
  String _checkProblem = '';

  bool _saving = false;
  String _saveError = '';

  NeoAgentController get controller => widget.controller;
  TaskItem? get task => widget.task;

  @override
  void initState() {
    super.initState();
    unawaited(_loadBlocks());
  }

  @override
  void dispose() {
    _name.dispose();
    _prompt.dispose();
    _rules.dispose();
    for (final check in _checks) {
      check.values.dispose();
    }
    super.dispose();
  }

  /// No saved model means "follow the Settings default"; 'auto' is a real,
  /// explicitly stored override for the smart selector.
  String _savedModel() {
    final saved = task?.model.trim() ?? '';
    return saved.isEmpty
        ? 'default'
        : _ensureModelValue(
            saved,
            controller.supportedModels,
            allowAuto: true,
            preserveUnknown: true,
          );
  }

  String? _knownAgent() {
    final known = controller.agentProfiles.map((agent) => agent.id);
    return <String?>[
          widget.agentId,
          controller.selectedAgentId,
        ].where(known.contains).firstOrNull ??
        known.firstOrNull;
  }

  /// Accounts belong to an agent, so the blocks do as well.
  Future<void> _loadBlocks() async {
    final agentId = _agentId;
    setState(() {
      _loadingBlocks = true;
      _blocksError = '';
    });
    TaskBlocks? blocks;
    String error = '';
    try {
      blocks = await controller.fetchTaskBlocks(agentId: agentId);
    } catch (caught) {
      error = controller.friendlyErrorMessage(caught);
    }
    if (!mounted || agentId != _agentId) return;
    setState(() {
      _blocks = blocks ?? _blocks;
      _blocksError = error;
      _loadingBlocks = false;
    });
  }

  void _edit(VoidCallback change) => setState(() {
    change();
    _verdicts = const <String, _Verdict>{};
    _nextRun = _checkProblem = '';
  });

  void _editTrigger(VoidCallback change) => _edit(() {
    change();
    _rules.triggersTouched = true;
  });

  void _editConditions(VoidCallback change) => _edit(() {
    change();
    _rules.conditionsTouched = true;
  });

  Future<void> _addTrigger() async {
    final offered = _blocks.triggers.where((block) => !block.byAgent);
    final ready = offered.where((block) => block.available).toList();
    final block = await _pickBlock(
      context,
      title: appStrings.selectTrigger,
      subtitle: appStrings.routineTriggerPickerHint,
      blocks: ready,
      more: ready.length < offered.length,
    );
    if (block == null || !mounted) return;
    _edit(() => _rules.add(_BlockDraft.of(block), _blocks));
  }

  void _removeTrigger(_BlockDraft trigger) {
    _editTrigger(() => _rules.triggers.remove(trigger));
    // Its fields let go of their controllers in the next frame.
    WidgetsBinding.instance.addPostFrameCallback((_) => trigger.dispose());
  }

  void _useTemplate(TaskRecommendation template) {
    final before = _rules;
    _edit(() {
      _name.text = template.title;
      _prompt.text = template.prompt;
      _rules = _RoutineRules(null);
      _rules.add(
        _BlockDraft(
          template.triggerType,
          Map<String, dynamic>.of(template.triggerConfig),
          added: !template.oneClick,
        ),
        _blocks,
      );
      _checks
        ..clear()
        ..addAll(_TaskCheckDraft.listFrom(template.checks));
    });
    WidgetsBinding.instance.addPostFrameCallback((_) => before.dispose());
  }

  Future<List<TaskTriggerValue>> _currentValues(
    _BlockDraft draft,
    TaskBlock block,
  ) async {
    final config = <String, dynamic>{};
    final problem = draft.writeTo(block, config);
    if (problem != null) throw StateError(problem);
    return controller.fetchTaskTriggerValues(
      triggerType: draft.type,
      triggerConfig: config,
      agentId: _agentId,
    );
  }

  Future<void> _check() async {
    final problem = _rules.problem(_blocks);
    if (problem != null) {
      setState(() => _checkProblem = problem);
      return;
    }
    final rules = _rules.toJson(_blocks);
    setState(() => _checking = true);
    Map<String, dynamic> found = const <String, dynamic>{};
    String error = '';
    try {
      found = await controller.previewTask(
        id: task?.id,
        rules: rules,
        agentId: _agentId,
      );
    } catch (caught) {
      error = controller.friendlyErrorMessage(caught);
    }
    if (!mounted) return;
    setState(() {
      _checking = false;
      // Changed while the server was asked: the answer is about something else.
      if (jsonEncode(rules) != jsonEncode(_rules.toJson(_blocks))) return;
      _checkProblem = error;
      final next = _parseOptionalTimestamp(found['nextRun']?.toString());
      _nextRun = next == null
          ? ''
          : appStrings.routineNextRunArg1(taskMoment(next));
      _verdicts = <String, _Verdict>{
        if (found['conditions'] case final List<dynamic> leaves)
          for (final leaf in leaves.whereType<Map<dynamic, dynamic>>())
            '${leaf['path']}': (
              result: '${leaf['result']}',
              // What time it is needs no telling.
              detail: switch (leaf['condition']) {
                {'kind': 'time'} => '',
                _ => '${leaf['detail'] ?? ''}',
              },
            ),
      };
    });
  }

  Future<void> _save() async {
    if (!_validateDialogForm(_form)) return;
    void refuse(String message) => setState(() => _saveError = message);
    final problem = _rules.problem(_blocks);
    if (problem != null) return refuse(problem);
    final checks = <Map<String, dynamic>>[];
    final invalid = _writeTaskChecks(_checks, checks);
    if (invalid != null) {
      return refuse(appStrings.fieldMissingOrInvalidArg1(invalid));
    }
    final delivery = _delivery;
    final config =
        <String, dynamic>{
            ...?task?.taskConfig,
            'loopPaused': _loopPaused,
            'checks': checks,
          }
          ..remove('loopBudget')
          ..remove('loop_paused')
          ..remove('notifyPlatform')
          ..remove('notifyTo');
    if (delivery != null) {
      config['notifyPlatform'] = delivery.platform;
      config['notifyTo'] = delivery.to;
    }
    setState(() {
      _saving = true;
      _saveError = '';
    });
    try {
      await controller.saveTask(
        id: task?.id,
        name: _name.text.trim(),
        rules: _rules.toJson(_blocks),
        prompt: _prompt.text.trim(),
        taskConfig: config,
        model: _model == 'default' ? null : _model,
        enabled: _enabled,
        agentId: _agentId,
      );
    } catch (error) {
      if (!mounted) return;
      setState(() {
        _saving = false;
        _saveError = controller.friendlyErrorMessage(error);
      });
      return;
    }
    if (mounted) Navigator.of(context).pop();
  }

  @override
  Widget build(BuildContext context) {
    return _IntegrationDialog(
      title: task == null ? appStrings.addTask : appStrings.editTask,
      width: 680,
      error: _saveError,
      onClose: _saving ? null : () => Navigator.of(context).pop(),
      body: <Widget>[
        Form(
          key: _form,
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: <Widget>[
              if (task == null) ...<Widget>[
                Align(
                  alignment: Alignment.centerLeft,
                  child: TaskInspirationButton(onPicked: _useTemplate),
                ),
                const SizedBox(height: 16),
              ],
              TextFormField(
                autovalidateMode: AutovalidateMode.onUserInteraction,
                controller: _name,
                autofocus: task == null,
                validator: (value) => value == null || value.trim().isEmpty
                    ? appStrings.pleaseEnterATaskName
                    : null,
                decoration: InputDecoration(
                  labelText: appStrings.name,
                  isDense: true,
                ),
              ),
              const SizedBox(height: 16),
              _buildTriggers(),
              _buildConditions(),
              _buildInstructions(),
              const SizedBox(height: 14),
              _buildSentence(),
              _TaskEditorSectionLabel(appStrings.resultDelivery),
              _buildDelivery(),
              const SizedBox(height: 8),
              _buildAdvanced(),
            ],
          ),
        ),
      ],
      leading: Row(
        mainAxisSize: MainAxisSize.min,
        children: <Widget>[
          Switch.adaptive(
            value: _enabled,
            onChanged: _saving
                ? null
                : (value) => setState(() => _enabled = value),
          ),
          const SizedBox(width: 6),
          Text(
            appStrings.enabled,
            style: TextStyle(color: _textSecondary, fontSize: 13),
          ),
        ],
      ),
      actions: <Widget>[
        FilledButton(
          onPressed: _saving ? null : _save,
          child: _IntegrationBusyLabel(busy: _saving, label: appStrings.save),
        ),
      ],
    );
  }

  Widget _buildTriggers() {
    final triggers = _rules.triggers;
    return _RoutineSection(
      icon: Icons.bolt_rounded,
      tone: _triggerTone,
      title: appStrings.routineWhen,
      children: <Widget>[
        for (final (index, trigger) in triggers.indexed) ...<Widget>[
          if (index > 0) _BlockJoin(appStrings.routineOr),
          _buildTrigger(trigger),
        ],
        if (triggers.isEmpty)
          Text(
            appStrings.routineNoTriggers,
            style: TextStyle(color: _textSecondary, fontSize: 13, height: 1.4),
          ),
        const SizedBox(height: 10),
        if (_loadingBlocks)
          const LinearProgressIndicator(minHeight: 2)
        else if (_blocksError.isNotEmpty)
          Row(
            children: <Widget>[
              Expanded(
                child: Text(
                  _blocksError,
                  style: TextStyle(color: _danger, fontSize: 12.5),
                ),
              ),
              TextButton(
                onPressed: _loadBlocks,
                child: Text(appStrings.tryAgain),
              ),
            ],
          )
        else
          Align(
            alignment: Alignment.centerLeft,
            child: _AddBlockChip(
              label: appStrings.routineAddTrigger,
              onPressed: _addTrigger,
            ),
          ),
      ],
    );
  }

  Widget _buildTrigger(_BlockDraft trigger) {
    final block = _blocks.trigger(trigger.type, trigger.saved);
    return _RoutineBlock(
      key: ObjectKey(trigger),
      icon:
          block?.icon ??
          (trigger.schedule == null
              ? Icons.extension_outlined
              : Icons.schedule_rounded),
      tone: _triggerTone,
      title: describeTaskTrigger(
        _blocks,
        trigger.toJson(block),
        taskNames: _taskNames,
      ),
      initiallyOpen: trigger.added,
      onRemove: () => _removeTrigger(trigger),
      child: _loadingBlocks && block == null && trigger.schedule == null
          ? const SizedBox.shrink()
          : _BlockSettings(
              draft: trigger,
              block: block,
              edit: _editTrigger,
              otherTasks: <TaskItem>[
                for (final other in controller.taskItems)
                  if (other.id != task?.id) other,
              ],
              averageRunSeconds: task?.averageRunSeconds,
              loadValues: block == null
                  ? null
                  : () => _currentValues(trigger, block),
            ),
    );
  }

  Map<int, String> get _taskNames => <int, String>{
    for (final other in controller.taskItems) other.id: other.name,
  };

  Widget _buildConditions() => _RoutineSection(
    icon: Icons.filter_alt_outlined,
    tone: _conditionTone,
    title: appStrings.routineOnlyWhile,
    trailing: _rules.conditions.items.length > 1
        ? _MatchPicker(group: _rules.conditions, edit: _editConditions)
        : null,
    children: <Widget>[
      if (_rules.conditions.items.isEmpty)
        Padding(
          padding: const EdgeInsets.only(bottom: 10),
          child: Text(
            appStrings.routineNoConditions,
            style: TextStyle(color: _textSecondary, fontSize: 13, height: 1.4),
          ),
        ),
      _ConditionGroupEditor(
        group: _rules.conditions,
        blocks: _blocks,
        triggers: <TaskBlock>[
          for (final trigger in _rules.triggers)
            ?_blocks.trigger(trigger.type, trigger.saved),
        ],
        verdicts: _verdicts,
        edit: _editConditions,
      ),
    ],
  );

  Widget _buildInstructions() => _RoutineSection(
    icon: Icons.auto_awesome_rounded,
    tone: _accent,
    title: appStrings.routineThen,
    last: true,
    children: <Widget>[
      TextFormField(
        autovalidateMode: AutovalidateMode.onUserInteraction,
        controller: _prompt,
        validator: (value) => value == null || value.trim().isEmpty
            ? appStrings.pleaseEnterAPrompt
            : null,
        minLines: 3,
        maxLines: 8,
        style: const TextStyle(fontSize: 14, height: 1.45),
        decoration: InputDecoration(
          labelText: appStrings.uxTaskInstructions,
          alignLabelWithHint: true,
        ),
      ),
    ],
  );

  Widget _buildSentence() => _RoutineSentence(
    sentence: taskSentence(
      _blocks,
      triggers: _rules.triggersJson(_blocks),
      conditions: _rules.conditionsJson(_blocks),
      taskNames: _taskNames,
    ),
    checking: _checking,
    nextRun: _nextRun,
    problem: _checkProblem,
    onCheck: _rules.triggers.isEmpty || _blocks.isEmpty ? null : _check,
  );

  Widget _buildDelivery() {
    final deliveryTarget = _delivery;
    final color = deliveryTarget == null
        ? _textSecondary
        : _taskDeliveryPlatformColor(deliveryTarget.platform);
    return InkWell(
      borderRadius: BorderRadius.circular(14),
      onTap: () async {
        final picked = await _pickTaskDeliveryTarget(
          context,
          controller: controller,
          agentId: _agentId,
          selected: deliveryTarget,
        );
        if (picked == null) return;
        setState(
          () => _delivery = picked.platform.isEmpty ? null : picked,
        );
      },
      child: _TaskEditorTile(
        child: Row(
          children: <Widget>[
            Container(
              width: 34,
              height: 34,
              decoration: BoxDecoration(
                color: color.withValues(alpha: 0.12),
                borderRadius: BorderRadius.circular(12),
              ),
              child: Icon(
                deliveryTarget == null
                    ? Icons.auto_mode_rounded
                    : _taskDeliveryPlatformIcon(
                        deliveryTarget.platform,
                      ),
                color: color,
              ),
            ),
            const SizedBox(width: 12),
            Expanded(
              child: Column(
                crossAxisAlignment:
                    CrossAxisAlignment.start,
                mainAxisSize: MainAxisSize.min,
                children: <Widget>[
                  Text(
                    deliveryTarget == null
                        ? appStrings.useDefaultChannel
                        : deliveryTarget.label,
                    style: const TextStyle(
                      fontWeight: FontWeight.w700,
                    ),
                  ),
                  const SizedBox(height: 4),
                  Text(
                    deliveryTarget == null
                        ? appStrings
                              .aiCreatedAndUnspecifiedTasksUseThe
                        : appStrings.arg1Arg22(
                            deliveryTarget
                                .platformLabel,
                            deliveryTarget.to,
                          ),
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: TextStyle(
                      color: _textSecondary,
                      fontSize: 12,
                    ),
                  ),
                ],
              ),
            ),
            if (deliveryTarget != null)
              IconButton(
                tooltip: appStrings.useDefaultChannel,
                onPressed: () =>
                    setState(() => _delivery = null),
                icon: Icon(
                  Icons.close_rounded,
                  size: 18,
                ),
              )
            else
              Icon(
                Icons.unfold_more_rounded,
                color: _textSecondary,
              ),
          ],
        ),
      ),
    );
  }

  Widget _buildAdvanced() => ExpansionTile(
    tilePadding: EdgeInsets.zero,
    shape: const Border(),
    collapsedShape: const Border(),
    title: Text(
      appStrings.uxAdvancedSettings,
      style: TextStyle(
        fontSize: 13.5,
        fontWeight: FontWeight.w600,
        color: _textSecondary,
      ),
    ),
    children: <Widget>[
      if (controller.agentProfiles.isNotEmpty) ...<Widget>[
        _buildAgent(),
        const SizedBox(height: 10),
      ],
      _RoutingSelectCard(
        label: appStrings.modelOverride,
        icon: Icons.memory_rounded,
        value: _model,
        options: _taskModelOverrideOptions(
          selectedModel: _model,
          models: controller.supportedModels,
        ),
        onChanged: (value) => setState(() => _model = value ?? 'default'),
      ),
      SwitchListTile.adaptive(
        value: _loopPaused,
        contentPadding: EdgeInsets.zero,
        title: Text(appStrings.pauseTaskLoop),
        subtitle: Text(
          appStrings.skipThisTaskBeforeItCalls,
          style: TextStyle(color: _textSecondary, fontSize: 12.5),
        ),
        onChanged: (value) => setState(() => _loopPaused = value),
      ),
      _buildTaskChecksEditor(drafts: _checks, setLocalState: setState),
    ],
  );

  Widget _buildAgent() => _SelectField<String>(
    label: appStrings.assignedAgent,
    value: _agentId,
    options: <_SelectOption<String>>[
      for (final agent in controller.agentProfiles)
        _SelectOption<String>(
          agent.id,
          agent.displayName,
          description: agent.description,
          icon: Icons.smart_toy_outlined,
        ),
    ],
    onChanged: (value) {
      setState(() => _agentId = value);
      unawaited(_loadBlocks());
    },
  );
}
