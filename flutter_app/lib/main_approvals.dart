part of 'main.dart';

// ── Approval modes and rules ──────────────────────────────────────────────────

/// One approval mode: how an agent asks before sensitive tool calls.
class _ApprovalModeOption {
  const _ApprovalModeOption(this.value, this.icon);

  final String value;
  final IconData icon;

  String get label => switch (value) {
    'smart' => appStrings.approvalModeSmart,
    'off' => appStrings.approvalModeOff,
    _ => appStrings.approvalModeManual,
  };

  String get hint => switch (value) {
    'smart' => appStrings.approvalModeSmartHint,
    'off' => appStrings.approvalModeOffHint,
    _ => appStrings.approvalModeManualHint,
  };
}

const List<_ApprovalModeOption> _approvalModeOptions = <_ApprovalModeOption>[
  _ApprovalModeOption('manual', Icons.pan_tool_outlined),
  _ApprovalModeOption('smart', Icons.auto_awesome_outlined),
  _ApprovalModeOption('off', Icons.bolt_rounded),
];

_ApprovalModeOption _approvalModeOption(String mode) =>
    _approvalModeOptions.firstWhere(
      (o) => o.value == mode,
      orElse: () => _approvalModeOptions.first,
    );

/// Saves an approval mode; false (after telling the user) when it failed.
Future<bool> _changeApprovalMode(
  BuildContext context,
  NeoAgentController controller,
  String mode, {
  String? agentId,
}) async {
  final messenger = ScaffoldMessenger.of(context);
  try {
    await controller.setApprovalMode(mode, agentId: agentId);
    return true;
  } catch (e) {
    messenger.showSnackBar(
      SnackBar(
        content: Text(appStrings.failedToSaveArg1(_formatCaughtError(e))),
        backgroundColor: _danger,
      ),
    );
    return false;
  }
}

/// The selected agent's approval mode in the chat header; switches it in place.
class _ApprovalModeChip extends StatelessWidget {
  const _ApprovalModeChip({required this.controller});

  final NeoAgentController controller;

  @override
  Widget build(BuildContext context) {
    final current = _approvalModeOption(controller.approvalMode);
    final color = current.value == 'off' ? _warning : _textSecondary;
    return PopupMenuButton<String>(
      tooltip: appStrings.approvalMode,
      initialValue: current.value,
      onSelected: (mode) => _changeApprovalMode(context, controller, mode),
      itemBuilder: (context) => <PopupMenuEntry<String>>[
        for (final option in _approvalModeOptions)
          PopupMenuItem<String>(
            value: option.value,
            child: ConstrainedBox(
              constraints: const BoxConstraints(maxWidth: 280),
              child: Row(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: <Widget>[
                  Icon(option.icon, size: 18, color: _textSecondary),
                  const SizedBox(width: 10),
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: <Widget>[
                        Text(
                          option.label,
                          style: const TextStyle(fontWeight: FontWeight.w600),
                        ),
                        const SizedBox(height: 2),
                        Text(
                          option.value == 'smart' &&
                                  !controller.smartApprovalAvailable
                              ? appStrings.approvalModeSmartNeedsModel
                              : option.hint,
                          style: TextStyle(fontSize: 12, color: _textMuted),
                        ),
                      ],
                    ),
                  ),
                ],
              ),
            ),
          ),
      ],
      child: Container(
        padding: const EdgeInsets.symmetric(horizontal: 9, vertical: 5),
        decoration: BoxDecoration(
          borderRadius: BorderRadius.circular(999),
          border: Border.all(color: _border),
        ),
        child: Row(
          mainAxisSize: MainAxisSize.min,
          children: <Widget>[
            Icon(current.icon, size: 14, color: color),
            const SizedBox(width: 5),
            Text(
              current.label,
              style: TextStyle(
                fontSize: 12,
                fontWeight: FontWeight.w600,
                color: color,
              ),
            ),
          ],
        ),
      ),
    );
  }
}

/// Settings › Permissions: every agent's approval mode.
class _ApprovalModesGroup extends StatefulWidget {
  const _ApprovalModesGroup({required this.controller});

  final NeoAgentController controller;

  @override
  State<_ApprovalModesGroup> createState() => _ApprovalModesGroupState();
}

class _ApprovalModesGroupState extends State<_ApprovalModesGroup> {
  final Map<String, String> _modes = <String, String>{};
  final Map<String, bool> _smart = <String, bool>{};

  NeoAgentController get _controller => widget.controller;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    final agents = _controller.agentProfiles;
    final responses = await Future.wait(
      agents.map(
        (agent) => _controller.backendClient
            .fetchApprovalMode(_controller.backendUrl, agentId: agent.id)
            .catchError((_) => <String, dynamic>{}),
      ),
    );
    if (!mounted) return;
    setState(() {
      for (var i = 0; i < agents.length; i++) {
        _modes[agents[i].id] =
            responses[i]['mode']?.toString() ??
            _approvalModeOptions.first.value;
        _smart[agents[i].id] = responses[i]['smartAvailable'] == true;
      }
    });
  }

  Future<void> _set(String agentId, String mode) async {
    final previous = _modes[agentId];
    setState(() => _modes[agentId] = mode);
    final saved = await _changeApprovalMode(
      context,
      _controller,
      mode,
      agentId: agentId,
    );
    if (!saved && mounted && previous != null) {
      setState(() => _modes[agentId] = previous);
    }
  }

  @override
  Widget build(BuildContext context) {
    final agents = _controller.agentProfiles;
    return _SettingsGroup(
      anchor: 'toolPermissions',
      title: appStrings.approvalMode,
      description: appStrings.approvalModeDescription,
      children: <Widget>[
        for (final agent in agents)
          _approvalRow(agent, _modes[agent.id] ?? 'manual'),
      ],
    );
  }

  Widget _approvalRow(AgentProfile agent, String mode) {
    final option = _approvalModeOption(mode);
    final needsModel = mode == 'smart' && _smart[agent.id] == false;
    return _SettingsRow(
      label: agent.displayName,
      description: needsModel
          ? appStrings.approvalModeSmartNeedsModel
          : option.hint,
      control: _SettingsChoice<String>(
        value: mode,
        options: <(String, String)>[
          for (final o in _approvalModeOptions) (o.value, o.label),
        ],
        onChanged: (value) => _set(agent.id, value),
      ),
    );
  }
}

/// Settings › Permissions: the allow and deny rules.
class _ApprovalRulesGroup extends StatefulWidget {
  const _ApprovalRulesGroup({required this.controller});

  final NeoAgentController controller;

  @override
  State<_ApprovalRulesGroup> createState() => _ApprovalRulesGroupState();
}

class _ApprovalRule {
  const _ApprovalRule({
    required this.id,
    required this.agentId,
    required this.effect,
    required this.tool,
    required this.pattern,
  });

  factory _ApprovalRule.fromJson(Map<dynamic, dynamic> json) => _ApprovalRule(
    id: json['id']?.toString() ?? '',
    agentId: json['agentId']?.toString() ?? '',
    effect: json['effect']?.toString() ?? 'allow',
    tool: json['tool']?.toString() ?? '',
    pattern: json['pattern']?.toString() ?? '',
  );

  final String id;
  final String agentId;
  final String effect;
  final String tool;
  final String pattern;
}

class _ApprovalRulesGroupState extends State<_ApprovalRulesGroup> {
  List<_ApprovalRule> _rules = const <_ApprovalRule>[];

  NeoAgentController get _controller => widget.controller;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    try {
      final result = await _controller.backendClient.fetchApprovalRules(
        _controller.backendUrl,
      );
      final raw = result['rules'];
      if (!mounted) return;
      setState(() {
        _rules = raw is List
            ? raw.whereType<Map>().map(_ApprovalRule.fromJson).toList()
            : const <_ApprovalRule>[];
      });
    } catch (e) {
      _showError(e);
    }
  }

  void _showError(Object e) {
    if (!mounted) return;
    ScaffoldMessenger.of(context).showSnackBar(
      SnackBar(
        content: Text(appStrings.failedToSaveArg1(_formatCaughtError(e))),
        backgroundColor: _danger,
      ),
    );
  }

  Future<void> _delete(_ApprovalRule rule) async {
    setState(() => _rules = _rules.where((r) => r.id != rule.id).toList());
    try {
      await _controller.backendClient.deleteApprovalRule(
        _controller.backendUrl,
        rule.id,
      );
    } catch (e) {
      _showError(e);
      await _load();
    }
  }

  Future<void> _add() async {
    final draft = await showDialog<_ApprovalRule>(
      context: context,
      builder: (context) =>
          _ApprovalRuleDialog(agents: _controller.agentProfiles),
    );
    if (draft == null) return;
    try {
      await _controller.backendClient.addApprovalRule(
        _controller.backendUrl,
        effect: draft.effect,
        tool: draft.tool,
        pattern: draft.pattern,
        agentId: draft.agentId,
      );
      await _load();
    } catch (e) {
      _showError(e);
    }
  }

  String _agentLabel(String agentId) {
    if (agentId.isEmpty) return appStrings.approvalRuleEveryAgent;
    for (final agent in _controller.agentProfiles) {
      if (agent.id == agentId) return agent.displayName;
    }
    return appStrings.agent;
  }

  @override
  Widget build(BuildContext context) {
    return _SettingsGroup(
      title: appStrings.approvalRules,
      description: appStrings.approvalRulesDescription,
      trailing: TextButton.icon(
        onPressed: _add,
        icon: const Icon(Icons.add_rounded, size: 18),
        label: Text(appStrings.approvalRuleAdd),
      ),
      children: <Widget>[
        if (_rules.isEmpty)
          _SettingsBlock(
            child: Text(
              appStrings.approvalRulesEmpty,
              style: TextStyle(fontSize: 13, color: _textMuted),
            ),
          ),
        for (final rule in _rules) _ruleRow(rule),
      ],
    );
  }

  Widget _ruleRow(_ApprovalRule rule) {
    final allow = rule.effect == 'allow';
    return Padding(
      padding: const EdgeInsets.fromLTRB(20, 10, 8, 10),
      child: Row(
        children: <Widget>[
          Icon(
            allow ? Icons.check_circle_outline_rounded : Icons.block_rounded,
            size: 18,
            color: allow ? _accentAlt : _danger,
          ),
          const SizedBox(width: 12),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: <Widget>[
                Text(
                  rule.pattern.isEmpty
                      ? rule.tool
                      : '${rule.tool}  ${rule.pattern}',
                  maxLines: 2,
                  overflow: TextOverflow.ellipsis,
                  style: GoogleFonts.geistMono(
                    fontSize: 12.5,
                    color: _textPrimary,
                  ),
                ),
                const SizedBox(height: 2),
                Text(
                  rule.pattern.isEmpty
                      ? '${_agentLabel(rule.agentId)} · ${appStrings.approvalRuleEveryCall}'
                      : _agentLabel(rule.agentId),
                  style: TextStyle(fontSize: 11.5, color: _textMuted),
                ),
              ],
            ),
          ),
          IconButton(
            tooltip: appStrings.delete,
            icon: Icon(Icons.close_rounded, size: 18, color: _textMuted),
            onPressed: () => _delete(rule),
          ),
        ],
      ),
    );
  }
}

/// Adds a rule by hand: allow or deny, a tool, an optional pattern and the
/// agent it holds for.
class _ApprovalRuleDialog extends StatefulWidget {
  const _ApprovalRuleDialog({required this.agents});

  final List<AgentProfile> agents;

  @override
  State<_ApprovalRuleDialog> createState() => _ApprovalRuleDialogState();
}

class _ApprovalRuleDialogState extends State<_ApprovalRuleDialog> {
  final TextEditingController _tool = TextEditingController(
    text: 'execute_command',
  );
  final TextEditingController _pattern = TextEditingController();
  String _effect = 'deny';
  String _agentId = '';

  @override
  void dispose() {
    _tool.dispose();
    _pattern.dispose();
    super.dispose();
  }

  void _save() {
    final tool = _tool.text.trim();
    if (tool.isEmpty) return;
    Navigator.of(context).pop(
      _ApprovalRule(
        id: '',
        agentId: _agentId,
        effect: _effect,
        tool: tool,
        pattern: _pattern.text.trim(),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final mono = GoogleFonts.geistMono(fontSize: 13);
    return AlertDialog(
      title: Text(appStrings.approvalRuleAdd),
      content: SizedBox(
        width: 420,
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: <Widget>[
            _SettingsChoice<String>(
              value: _effect,
              options: <(String, String)>[
                ('deny', appStrings.deny),
                ('allow', appStrings.allow),
              ],
              onChanged: (v) => setState(() => _effect = v),
            ),
            const SizedBox(height: 14),
            TextField(
              controller: _tool,
              style: mono,
              decoration: InputDecoration(
                labelText: appStrings.approvalRuleTool,
              ),
            ),
            const SizedBox(height: 10),
            TextField(
              controller: _pattern,
              style: mono,
              decoration: InputDecoration(
                labelText: appStrings.approvalRulePattern,
                hintText: 'rm -rf *',
              ),
              onSubmitted: (_) => _save(),
            ),
            const SizedBox(height: 10),
            DropdownButtonFormField<String>(
              initialValue: _agentId,
              decoration: InputDecoration(labelText: appStrings.agent),
              items: <DropdownMenuItem<String>>[
                DropdownMenuItem<String>(
                  value: '',
                  child: Text(appStrings.approvalRuleEveryAgent),
                ),
                for (final agent in widget.agents)
                  DropdownMenuItem<String>(
                    value: agent.id,
                    child: Text(agent.displayName),
                  ),
              ],
              onChanged: (v) => setState(() => _agentId = v ?? ''),
            ),
          ],
        ),
      ),
      actions: <Widget>[
        TextButton(
          onPressed: () => Navigator.of(context).pop(),
          child: Text(appStrings.cancel),
        ),
        FilledButton(onPressed: _save, child: Text(appStrings.save)),
      ],
    );
  }
}
