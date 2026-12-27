part of 'main.dart';

// The settings and the picker of the blocks a routine is put together from.
// Both are built from what the server says about a block, see TaskBlocks.

/// The values entered into a block's fields.
class _BlockValues {
  _BlockValues(Map<String, dynamic> savedConfig)
    : _saved = Map<String, dynamic>.from(savedConfig);

  final Map<String, dynamic> _saved;
  final Map<String, TextEditingController> _controllers =
      <String, TextEditingController>{};
  final Map<String, Object?> _picked = <String, Object?>{};

  void dispose() {
    for (final controller in _controllers.values) {
      controller.dispose();
    }
  }

  /// Params that were left empty are left out, so the API applies its own
  /// default.
  static void _write(Map<String, dynamic> config, String key, Object value) {
    if (!key.startsWith(taskParamsPrefix)) {
      config[key] = value;
      return;
    }
    if (value == '' || value == false || value is List && value.isEmpty) return;
    final params =
        config.putIfAbsent('params', () => <String, dynamic>{})
            as Map<String, dynamic>;
    params[key.substring(taskParamsPrefix.length)] = value;
  }

  TextEditingController textFor(TaskField field) {
    return _controllers.putIfAbsent(field.key, () {
      final saved = readTaskSetting(_saved, field.key) ?? field.defaultValue;
      final text = saved is List ? saved.join(', ') : (saved?.toString() ?? '');
      return TextEditingController(text: text);
    });
  }

  Object? valueFor(TaskField field) {
    if (_picked.containsKey(field.key)) return _picked[field.key];
    return readTaskSetting(_saved, field.key) ?? field.defaultValue;
  }

  void pick(TaskField field, Object? value) {
    _picked[field.key] = value;
  }

  /// Writes the fields into [config] and returns the label of the first
  /// field that is missing or not valid, or null when all are fine.
  String? writeTo(List<TaskField> fields, Map<String, dynamic> config) {
    for (final field in fields) {
      switch (field.kind) {
        case TaskFieldKind.toggle:
          _write(config, field.key, valueFor(field) == true);
        case TaskFieldKind.choice:
          final value = valueFor(field)?.toString() ?? '';
          if (value.isEmpty && field.required) return field.label;
          _write(config, field.key, value);
        case TaskFieldKind.task:
          final value = valueFor(field);
          final taskId = value is int ? value : int.tryParse('$value');
          if (taskId == null) {
            if (field.required) return field.label;
            continue;
          }
          config[field.key] = taskId;
        case TaskFieldKind.list:
          final items = textFor(field).text
              .split(',')
              .map((entry) => entry.trim())
              .where((entry) => entry.isNotEmpty)
              .toList();
          if (items.isEmpty && field.required) return field.label;
          _write(config, field.key, items);
        case TaskFieldKind.number:
          final text = textFor(field).text.trim();
          if (text.isEmpty) {
            if (field.required) return field.label;
            continue;
          }
          final number = num.tryParse(text.replaceAll(',', '.'));
          if (number == null) return field.label;
          _write(config, field.key, number);
        case TaskFieldKind.text:
        case TaskFieldKind.value:
          final text = textFor(field).text.trim();
          if (text.isEmpty) {
            if (field.required) return field.label;
            continue;
          }
          _write(config, field.key, text);
      }
    }
    return null;
  }
}

Widget _buildBlockFields({
  required TaskBlock option,
  required _BlockValues draft,
  List<TaskItem> otherTasks = const <TaskItem>[],
  Future<List<TaskTriggerValue>> Function()? loadValues,
  required StateSetter setLocalState,
}) {
  return Column(
    children: <Widget>[
      for (final field in option.fields)
        Padding(
          padding: const EdgeInsets.only(bottom: 12),
          child: _buildBlockField(
            field: field,
            draft: draft,
            otherTasks: otherTasks,
            loadValues: loadValues,
            setLocalState: setLocalState,
          ),
        ),
    ],
  );
}

Widget _buildBlockField({
  required TaskField field,
  required _BlockValues draft,
  required List<TaskItem> otherTasks,
  Future<List<TaskTriggerValue>> Function()? loadValues,
  required StateSetter setLocalState,
}) {
  final decoration = InputDecoration(
    labelText: field.label,
    helperText: field.helper,
    helperMaxLines: 2,
  );
  switch (field.kind) {
    case TaskFieldKind.toggle:
      return SwitchListTile(
        value: draft.valueFor(field) == true,
        contentPadding: EdgeInsets.zero,
        title: Text(field.label),
        subtitle: field.helper == null ? null : Text(field.helper!),
        onChanged: (value) => setLocalState(() => draft.pick(field, value)),
      );
    case TaskFieldKind.choice:
      return _SelectField<String>(
        label: field.label,
        helper: field.helper,
        value: draft.valueFor(field)?.toString(),
        options: <_SelectOption<String>>[
          for (final choice in field.choices)
            _SelectOption<String>(choice.value, choice.label),
        ],
        onChanged: (value) => setLocalState(() => draft.pick(field, value)),
      );
    case TaskFieldKind.task:
      return _SelectField<int>(
        label: field.label,
        helper: field.helper,
        value: int.tryParse('${draft.valueFor(field)}'),
        options: <_SelectOption<int>>[
          for (final task in otherTasks)
            _SelectOption<int>(
              task.id,
              task.name,
              description: task.prompt,
              icon: Icons.schedule_rounded,
            ),
        ],
        onChanged: (value) => setLocalState(() => draft.pick(field, value)),
      );
    case TaskFieldKind.number:
      return TextField(
        controller: draft.textFor(field),
        onChanged: (_) => setLocalState(() {}),
        keyboardType: const TextInputType.numberWithOptions(
          decimal: true,
          signed: true,
        ),
        decoration: decoration,
      );
    case TaskFieldKind.value:
      return _BlockValuePathField(
        controller: draft.textFor(field),
        decoration: decoration,
        load: loadValues,
        onChanged: () => setLocalState(() {}),
      );
    case TaskFieldKind.list:
    case TaskFieldKind.text:
      return TextField(
        controller: draft.textFor(field),
        onChanged: (_) => setLocalState(() {}),
        decoration: decoration,
      );
  }
}

/// A path that can be typed, or picked from the values [load] finds now, as
/// few people know how an API nests its answers.
class _BlockValuePathField extends StatefulWidget {
  const _BlockValuePathField({
    required this.controller,
    required this.decoration,
    required this.load,
    required this.onChanged,
  });

  final TextEditingController controller;
  final InputDecoration decoration;
  final VoidCallback onChanged;

  /// Null leaves only typing.
  final Future<List<TaskTriggerValue>> Function()? load;

  @override
  State<_BlockValuePathField> createState() => _BlockValuePathFieldState();
}

class _BlockValuePathFieldState extends State<_BlockValuePathField> {
  final FocusNode _focus = FocusNode();
  bool _loading = false;
  String? _error;

  @override
  void dispose() {
    _focus.dispose();
    super.dispose();
  }

  Future<void> _choose(
    Future<List<TaskTriggerValue>> Function() load,
  ) async {
    // Closing the list gives focus back, and the form scrolls to it.
    _focus.requestFocus();
    setState(() {
      _loading = true;
      _error = null;
    });
    List<TaskTriggerValue> values = const <TaskTriggerValue>[];
    String? error;
    try {
      values = await load();
    } catch (caught) {
      error = formatCaughtError(caught);
    }
    if (!mounted) return;
    setState(() {
      _loading = false;
      _error = error;
    });
    if (error != null) return;
    final picked = await showDialog<TaskTriggerValue>(
      context: context,
      builder: (context) => _IntegrationDialog(
        title: appStrings.triggerValueChoose,
        onClose: () => Navigator.of(context).pop(),
        body: <Widget>[
          _IntegrationGroupedList(
            children: <Widget>[
              for (final value in values)
                Material(
                  type: MaterialType.transparency,
                  child: ListTile(
                    title: Text(
                      value.value,
                      maxLines: 2,
                      overflow: TextOverflow.ellipsis,
                    ),
                    subtitle: value.path.isEmpty ? null : Text(value.path),
                    selected: value.path == widget.controller.text.trim(),
                    onTap: () => Navigator.of(context).pop(value),
                  ),
                ),
            ],
          ),
        ],
      ),
    );
    if (picked == null || !mounted) return;
    widget.controller.text = picked.path;
    widget.onChanged();
  }

  @override
  Widget build(BuildContext context) {
    final load = widget.load;
    return TextField(
      controller: widget.controller,
      onChanged: (_) => widget.onChanged(),
      focusNode: _focus,
      autocorrect: false,
      decoration: widget.decoration.copyWith(
        errorText: _error,
        errorMaxLines: 3,
        suffixIcon: _loading
            ? const Padding(
                padding: EdgeInsets.all(14),
                child: SizedBox.square(
                  dimension: 18,
                  child: CircularProgressIndicator(strokeWidth: 2),
                ),
              )
            : load == null
            ? null
            : IconButton(
                tooltip: appStrings.triggerValueChoose,
                icon: const Icon(Icons.manage_search_rounded),
                onPressed: () => _choose(load),
              ),
      ),
    );
  }
}

/// Lets the person pick one of [blocks]; the answer is null when they close it.
/// [more] says how to get further ones, if there are any.
Future<TaskBlock?> _pickBlock(
  BuildContext context, {
  required String title,
  required String subtitle,
  required List<TaskBlock> blocks,
  bool more = false,
}) {
  final compact = MediaQuery.sizeOf(context).width < 640;
  final picker = _BlockPicker(
    title: title,
    subtitle: subtitle,
    blocks: blocks,
    more: more,
    compact: compact,
  );
  return showDialog<TaskBlock>(
    context: context,
    builder: (context) => compact
        ? Dialog.fullscreen(backgroundColor: _bgCard, child: picker)
        : Dialog(
            backgroundColor: _bgCard,
            insetPadding: const EdgeInsets.all(24),
            child: ConstrainedBox(
              constraints: const BoxConstraints(maxWidth: 760, maxHeight: 780),
              child: picker,
            ),
          ),
  );
}

class _BlockPicker extends StatefulWidget {
  const _BlockPicker({
    required this.title,
    required this.subtitle,
    required this.blocks,
    required this.more,
    required this.compact,
  });

  final String title;
  final String subtitle;
  final List<TaskBlock> blocks;
  final bool more;
  final bool compact;

  @override
  State<_BlockPicker> createState() => _BlockPickerState();
}

class _BlockPickerState extends State<_BlockPicker> {
  final TextEditingController _search = TextEditingController();
  late final List<String> _sections = widget.blocks
      .map((option) => option.section)
      .toSet()
      .toList();
  String? _section;

  @override
  void dispose() {
    _search.dispose();
    super.dispose();
  }

  // Every word must appear in the name, description, category, or app.
  bool _matches(TaskBlock option, List<String> words) {
    if (words.isEmpty) return true;
    final haystack = <String>[
      option.label,
      option.description,
      option.section,
      option.type.replaceAll('_', ' '),
    ].join(' ').toLowerCase();
    return words.every(haystack.contains);
  }

  List<String> get _words => _search.text
      .toLowerCase()
      .split(RegExp(r'\s+'))
      .where((word) => word.isNotEmpty)
      .toList();

  List<TaskBlock> _searchResults() {
    final words = _words;
    return widget.blocks.where((option) => _matches(option, words)).toList();
  }

  void _pick(TaskBlock option) {
    Navigator.of(context).pop(option);
  }

  void _pickFirst(List<TaskBlock> visible) {
    if (visible.isNotEmpty) _pick(visible.first);
  }

  @override
  Widget build(BuildContext context) {
    final results = _searchResults();
    final visible = _section == null
        ? results
        : results.where((option) => option.section == _section).toList();
    final padding = widget.compact ? 16.0 : 24.0;

    return SafeArea(
      child: Padding(
        padding: EdgeInsets.fromLTRB(padding, padding, padding, 12),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: <Widget>[
            _buildHeader(),
            const SizedBox(height: 16),
            TextField(
              controller: _search,
              autofocus: !widget.compact,
              textInputAction: TextInputAction.search,
              onChanged: (_) => setState(() {}),
              onSubmitted: (_) => _pickFirst(visible),
              decoration: InputDecoration(
                hintText: appStrings.searchTriggersHint,
                prefixIcon: Icon(Icons.search_rounded, color: _textMuted),
                suffixIcon: _search.text.isEmpty
                    ? null
                    : IconButton(
                        tooltip: appStrings.clear,
                        icon: Icon(Icons.close_rounded, color: _textMuted),
                        onPressed: () => setState(_search.clear),
                      ),
              ),
            ),
            const SizedBox(height: 12),
            _buildSectionChips(results),
            const SizedBox(height: 8),
            Expanded(
              child: visible.isEmpty
                  ? _buildEmptyState()
                  : _buildResults(visible),
            ),
            _buildFooter(visible.length),
          ],
        ),
      ),
    );
  }

  Widget _buildHeader() {
    return Row(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: <Widget>[
        Expanded(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: <Widget>[
              Text(
                widget.title,
                style: const TextStyle(
                  fontSize: 22,
                  fontWeight: FontWeight.w800,
                ),
              ),
              const SizedBox(height: 6),
              Text(
                widget.subtitle,
                style: TextStyle(color: _textSecondary, height: 1.45),
              ),
            ],
          ),
        ),
        IconButton(
          tooltip: appStrings.close,
          icon: const Icon(Icons.close_rounded),
          onPressed: () => Navigator.of(context).pop(),
        ),
      ],
    );
  }

  Widget _buildSectionChips(List<TaskBlock> results) {
    final counts = <String, int>{};
    for (final option in results) {
      counts[option.section] = (counts[option.section] ?? 0) + 1;
    }
    Widget chip(String? section, String label, int count) {
      final selected = _section == section;
      return Padding(
        padding: const EdgeInsets.only(right: 8),
        child: ChoiceChip(
          selected: selected,
          showCheckmark: false,
          label: Text('$label  $count'),
          labelStyle: TextStyle(
            fontWeight: FontWeight.w600,
            color: count == 0 && !selected ? _textMuted : null,
          ),
          onSelected: count == 0 && !selected
              ? null
              : (_) => setState(() => _section = selected ? null : section),
        ),
      );
    }

    return SizedBox(
      height: 40,
      child: ListView(
        scrollDirection: Axis.horizontal,
        children: <Widget>[
          chip(null, appStrings.all, results.length),
          for (final section in _sections)
            chip(section, section, counts[section] ?? 0),
        ],
      ),
    );
  }

  Widget _buildResults(List<TaskBlock> visible) {
    final grouped = _section == null && _words.isEmpty;
    final items = <Widget>[];
    String? currentSection;
    for (final option in visible) {
      if (grouped && option.section != currentSection) {
        currentSection = option.section;
        items.add(
          Padding(
            padding: EdgeInsets.fromLTRB(4, items.isEmpty ? 4 : 18, 4, 8),
            child: Text(
              option.section.toUpperCase(),
              style: TextStyle(
                color: _textSecondary,
                fontSize: 11.5,
                fontWeight: FontWeight.w700,
                letterSpacing: 1.3,
              ),
            ),
          ),
        );
      }
      items.add(
        _BlockTile(
          option: option,
          showSection: !grouped,
          onTap: () => _pick(option),
        ),
      );
    }
    return ListView(
      padding: const EdgeInsets.only(top: 4, bottom: 8),
      children: items,
    );
  }

  Widget _buildEmptyState() {
    return Center(
      child: Column(
        mainAxisSize: MainAxisSize.min,
        children: <Widget>[
          Icon(Icons.search_off_rounded, size: 40, color: _textMuted),
          const SizedBox(height: 12),
          Text(
            appStrings.noTriggersMatch,
            style: TextStyle(color: _textSecondary),
          ),
          const SizedBox(height: 8),
          TextButton(
            onPressed: () => setState(() {
              _search.clear();
              _section = null;
            }),
            child: Text(appStrings.clear),
          ),
        ],
      ),
    );
  }

  Widget _buildFooter(int count) {
    return Padding(
      padding: const EdgeInsets.only(top: 8),
      child: Row(
        children: <Widget>[
          if (widget.more)
            Flexible(
              child: Text(
                appStrings.routineMoreTriggers,
                style: TextStyle(color: _textMuted, fontSize: 12),
              ),
            ),
          if (!widget.compact && _search.text.isNotEmpty && count > 0) ...[
            if (widget.more) const SizedBox(width: 12),
            Icon(Icons.keyboard_return_rounded, size: 14, color: _textMuted),
            const SizedBox(width: 4),
            Text(
              appStrings.pickTriggerKeyboardHint,
              style: TextStyle(color: _textMuted, fontSize: 12),
            ),
          ],
          const Spacer(),
          TextButton(
            onPressed: () => Navigator.of(context).pop(),
            child: Text(appStrings.cancel),
          ),
        ],
      ),
    );
  }
}

class _BlockTile extends StatelessWidget {
  const _BlockTile({
    required this.option,
    required this.showSection,
    required this.onTap,
  });

  final TaskBlock option;
  final bool showSection;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.only(bottom: 8),
      child: Material(
        color: _bgCard.withValues(alpha: 0.72),
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(16),
          side: BorderSide(color: _border),
        ),
        clipBehavior: Clip.antiAlias,
        child: InkWell(
          onTap: onTap,
          child: Padding(
            padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 12),
            child: Row(
              children: <Widget>[
                Container(
                  width: 40,
                  height: 40,
                  decoration: BoxDecoration(
                    color: _bgTertiary,
                    borderRadius: BorderRadius.circular(12),
                  ),
                  child: Icon(option.icon, size: 21, color: _textSecondary),
                ),
                const SizedBox(width: 14),
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: <Widget>[
                      Wrap(
                        spacing: 8,
                        runSpacing: 4,
                        crossAxisAlignment: WrapCrossAlignment.center,
                        children: <Widget>[
                          Text(
                            option.label,
                            style: const TextStyle(
                              fontWeight: FontWeight.w700,
                              fontSize: 14.5,
                            ),
                          ),
                          if (showSection)
                            Text(
                              option.section,
                              style: TextStyle(
                                color: _textMuted,
                                fontSize: 11.5,
                              ),
                            ),
                        ],
                      ),
                      const SizedBox(height: 3),
                      Text(
                        option.description,
                        maxLines: 2,
                        overflow: TextOverflow.ellipsis,
                        style: TextStyle(
                          color: _textSecondary,
                          fontSize: 12.5,
                          height: 1.35,
                        ),
                      ),
                    ],
                  ),
                ),
                const SizedBox(width: 10),
                Icon(Icons.add_rounded, color: _textMuted),
              ],
            ),
          ),
        ),
      ),
    );
  }
}
