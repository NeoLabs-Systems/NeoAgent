part of 'main.dart';

// The checks every run of a routine must pass before its result is delivered;
// a run that fails one is retried with the reason. Each kind lists its fields
// the way a trigger option does, so the editor builds the form and the saved
// check from the same list: a new kind is one entry here and one Check on the
// server.

List<_TaskTriggerOption> get _taskCheckOptions => <_TaskTriggerOption>[
  _TaskTriggerOption(
    type: 'delivers',
    section: appStrings.resultChecks,
    label: appStrings.checkDelivers,
    description: appStrings.checkDeliversHint,
    icon: Icons.mark_chat_read_outlined,
  ),
  _TaskTriggerOption(
    type: 'result_text',
    section: appStrings.resultChecks,
    label: appStrings.checkResultText,
    description: appStrings.checkResultTextHint,
    icon: Icons.text_snippet_outlined,
    fields: <_TaskTriggerField>[
      _TaskTriggerField('contains', appStrings.containsTextOptional),
      _TaskTriggerField('pattern', appStrings.checkPattern),
      _TaskTriggerField(
        'absent',
        appStrings.checkAbsent,
        kind: _TaskTriggerFieldKind.toggle,
      ),
    ],
  ),
  _TaskTriggerOption(
    type: 'tool_succeeded',
    section: appStrings.resultChecks,
    label: appStrings.checkToolSucceeded,
    description: appStrings.checkToolSucceededHint,
    icon: Icons.build_circle_outlined,
    fields: <_TaskTriggerField>[
      _TaskTriggerField(
        'tool',
        appStrings.checkTool,
        helper: appStrings.checkToolHelper,
        required: true,
      ),
      _TaskTriggerField(
        'minCount',
        appStrings.checkMinCount,
        kind: _TaskTriggerFieldKind.number,
        defaultValue: 1,
      ),
    ],
  ),
  _TaskTriggerOption(
    type: 'url_ok',
    section: appStrings.resultChecks,
    label: appStrings.checkUrlOk,
    description: appStrings.checkUrlOkHint,
    icon: Icons.public_rounded,
    fields: <_TaskTriggerField>[
      _TaskTriggerField('url', appStrings.webWatchUrl, required: true),
      _TaskTriggerField(
        'status',
        appStrings.checkStatus,
        kind: _TaskTriggerFieldKind.number,
      ),
      _TaskTriggerField('contains', appStrings.containsTextOptional),
    ],
  ),
];

/// One check being edited: its kind and the values typed into its fields.
class _TaskCheckDraft {
  _TaskCheckDraft(this.option, Map<String, dynamic> saved)
    : values = _TaskTriggerDraft(saved);

  final _TaskTriggerOption option;
  final _TaskTriggerDraft values;

  /// The drafts of saved checks, in their order; a kind this app does not
  /// know is left out.
  static List<_TaskCheckDraft> listFrom(Object? checks) {
    final options = _taskCheckOptions;
    final out = <_TaskCheckDraft>[];
    for (final check in checks is List ? checks : const <Object?>[]) {
      if (check is! Map) continue;
      final saved = Map<String, dynamic>.from(check);
      final option = options
          .where((option) => option.type == saved['type'])
          .firstOrNull;
      if (option != null) out.add(_TaskCheckDraft(option, saved));
    }
    return out;
  }
}

/// Writes [drafts] as the checks a task config stores into [out] and returns
/// the label of the first field that is missing or not valid, or null.
String? _writeTaskChecks(
  List<_TaskCheckDraft> drafts,
  List<Map<String, dynamic>> out,
) {
  for (final draft in drafts) {
    final check = <String, dynamic>{'type': draft.option.type};
    final invalid = draft.values.writeTo(draft.option.fields, check);
    if (invalid != null) return '${draft.option.label}: $invalid';
    out.add(check);
  }
  return null;
}

Widget _buildTaskChecksEditor({
  required List<_TaskCheckDraft> drafts,
  required StateSetter setLocalState,
}) {
  return Column(
    crossAxisAlignment: CrossAxisAlignment.stretch,
    children: <Widget>[
      _TaskEditorSectionLabel(appStrings.resultChecks),
      Padding(
        padding: const EdgeInsets.only(bottom: 10),
        child: Text(
          appStrings.resultChecksHint,
          style: TextStyle(color: _textSecondary, fontSize: 12.5),
        ),
      ),
      for (final draft in drafts) ...<Widget>[
        Container(
          padding: const EdgeInsets.fromLTRB(14, 8, 6, 4),
          decoration: BoxDecoration(
            color: _bgSecondary,
            borderRadius: BorderRadius.circular(16),
            border: Border.all(color: _border),
          ),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: <Widget>[
              Row(
                children: <Widget>[
                  Icon(draft.option.icon, size: 16, color: _accentHover),
                  const SizedBox(width: 8),
                  Expanded(
                    child: Text(
                      draft.option.label,
                      style: const TextStyle(fontWeight: FontWeight.w700),
                    ),
                  ),
                  IconButton(
                    tooltip: appStrings.remove,
                    icon: Icon(Icons.close_rounded, size: 18, color: _textMuted),
                    onPressed: () => setLocalState(() => drafts.remove(draft)),
                  ),
                ],
              ),
              Padding(
                padding: const EdgeInsets.only(right: 8, bottom: 4),
                child: Text(
                  draft.option.description,
                  style: TextStyle(color: _textSecondary, fontSize: 12),
                ),
              ),
              if (draft.option.fields.isNotEmpty)
                Padding(
                  padding: const EdgeInsets.only(top: 8, right: 8),
                  child: _buildTaskTriggerFields(
                    option: draft.option,
                    draft: draft.values,
                    otherTasks: const <TaskItem>[],
                    setLocalState: setLocalState,
                  ),
                ),
            ],
          ),
        ),
        const SizedBox(height: 8),
      ],
      Align(
        alignment: Alignment.centerLeft,
        child: MenuAnchor(
          builder: (context, menu, _) => TextButton.icon(
            onPressed: () => menu.isOpen ? menu.close() : menu.open(),
            icon: const Icon(Icons.add_rounded, size: 18),
            label: Text(appStrings.addCheck),
          ),
          menuChildren: <Widget>[
            for (final option in _taskCheckOptions)
              MenuItemButton(
                leadingIcon: Icon(option.icon, size: 18),
                onPressed: () => setLocalState(
                  () => drafts.add(
                    _TaskCheckDraft(option, const <String, dynamic>{}),
                  ),
                ),
                child: Text(option.label),
              ),
          ],
        ),
      ),
    ],
  );
}
