part of 'main.dart';

// Building blocks the Tools page's tabs share: section bars, card grids, chip
// filters and tags. Integrations, skills, the hub and MCP apps all use them,
// so every tab reads the same.

/// Section title with a count on the left and small controls on the right.
class _ToolsSectionBar extends StatelessWidget {
  const _ToolsSectionBar({
    required this.title,
    this.count,
    this.subtitle,
    this.trailing = const <Widget>[],
  });

  final String title;
  final int? count;
  final String? subtitle;
  final List<Widget> trailing;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.only(bottom: 12),
      child: Row(
        children: <Widget>[
          Text(
            title,
            style: TextStyle(
              fontSize: 16,
              fontWeight: FontWeight.w800,
              letterSpacing: -0.3,
              color: _textPrimary,
            ),
          ),
          if (count != null) ...<Widget>[
            const SizedBox(width: 8),
            Text(
              '$count',
              style: TextStyle(
                color: _textMuted,
                fontWeight: FontWeight.w700,
                fontSize: 13,
              ),
            ),
          ],
          if (subtitle != null) ...<Widget>[
            const SizedBox(width: 10),
            Text(
              subtitle!,
              style: _monoStyle(size: 11.5, color: _textMuted),
            ),
          ],
          const SizedBox(width: 12),
          // Filters scroll sideways on phones instead of overflowing.
          Expanded(
            child: Align(
              alignment: Alignment.centerRight,
              child: SingleChildScrollView(
                scrollDirection: Axis.horizontal,
                reverse: true,
                child: Row(
                  mainAxisSize: MainAxisSize.min,
                  children: <Widget>[
                    for (final (index, control) in trailing.indexed) ...<Widget>[
                      if (index > 0) const SizedBox(width: 6),
                      control,
                    ],
                  ],
                ),
              ),
            ),
          ),
        ],
      ),
    );
  }
}

class _ToolsQuietNote extends StatelessWidget {
  const _ToolsQuietNote({required this.icon, required this.text});

  final IconData icon;
  final String text;

  @override
  Widget build(BuildContext context) {
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 14),
      decoration: BoxDecoration(
        borderRadius: BorderRadius.circular(AppRadius.card),
        border: Border.all(color: _border),
      ),
      child: Row(
        children: <Widget>[
          Icon(icon, size: 18, color: _textMuted),
          const SizedBox(width: 12),
          Expanded(
            child: Text(
              text,
              style: TextStyle(color: _textSecondary, fontSize: 13, height: 1.4),
            ),
          ),
        ],
      ),
    );
  }
}


/// Even grid of fixed-height cards: up to three across, one on phones.
class _ToolCardGrid extends StatelessWidget {
  const _ToolCardGrid({required this.children});

  final List<Widget> children;

  static const double _gap = 10;
  static const double _minCardWidth = 260;

  @override
  Widget build(BuildContext context) {
    return LayoutBuilder(
      builder: (context, constraints) {
        final columns = ((constraints.maxWidth + _gap) / (_minCardWidth + _gap))
            .floor()
            .clamp(1, 3);
        final width = (constraints.maxWidth - _gap * (columns - 1)) / columns;
        return Wrap(
          spacing: _gap,
          runSpacing: _gap,
          children: <Widget>[
            for (final child in children) SizedBox(width: width, child: child),
          ],
        );
      },
    );
  }
}

/// Card frame of the Tools tabs: skills, catalog packages and MCP apps.
class _ToolCard extends StatelessWidget {
  const _ToolCard({
    super.key,
    required this.name,
    required this.meta,
    required this.body,
    required this.trailing,
    required this.onTap,
    this.dimmed = false,
  });

  final String name;
  final Widget meta;
  final Widget body;
  final Widget trailing;
  final VoidCallback onTap;
  final bool dimmed;

  @override
  Widget build(BuildContext context) {
    return Material(
      color: _bgSecondary,
      borderRadius: BorderRadius.circular(AppRadius.card),
      child: InkWell(
        borderRadius: BorderRadius.circular(AppRadius.card),
        onTap: onTap,
        child: Container(
          height: 112,
          padding: const EdgeInsets.fromLTRB(14, 12, 10, 12),
          decoration: BoxDecoration(
            borderRadius: BorderRadius.circular(AppRadius.card),
            border: Border.all(color: _border),
          ),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: <Widget>[
              Row(
                children: <Widget>[
                  Expanded(
                    child: AnimatedOpacity(
                      duration: const Duration(milliseconds: 160),
                      opacity: dimmed ? 0.55 : 1,
                      child: Row(
                        children: <Widget>[
                          _ToolLetterBadge(name: name, size: 34),
                          const SizedBox(width: 11),
                          Expanded(
                            child: Column(
                              crossAxisAlignment: CrossAxisAlignment.start,
                              mainAxisSize: MainAxisSize.min,
                              children: <Widget>[
                                Text(
                                  name,
                                  maxLines: 1,
                                  overflow: TextOverflow.ellipsis,
                                  style: TextStyle(
                                    fontSize: 14.5,
                                    fontWeight: FontWeight.w700,
                                    color: _textPrimary,
                                  ),
                                ),
                                const SizedBox(height: 2),
                                meta,
                              ],
                            ),
                          ),
                        ],
                      ),
                    ),
                  ),
                  const SizedBox(width: 6),
                  trailing,
                ],
              ),
              const Spacer(),
              AnimatedOpacity(
                duration: const Duration(milliseconds: 160),
                opacity: dimmed ? 0.55 : 1,
                child: body,
              ),
            ],
          ),
        ),
      ),
    );
  }
}

class _ToolLetterBadge extends StatelessWidget {
  const _ToolLetterBadge({required this.name, this.size = 34});

  final String name;
  final double size;

  @override
  Widget build(BuildContext context) {
    final color = _toolAccentFor(name);
    return _ToolIconTile(
      color: color,
      size: size,
      child: Text(
        name.isEmpty ? '?' : name[0].toUpperCase(),
        style: TextStyle(
          color: color,
          fontSize: size * 0.44,
          fontWeight: FontWeight.w800,
        ),
      ),
    );
  }
}


class _ToolTag extends StatelessWidget {
  const _ToolTag({required this.label, required this.color, this.icon});

  final String label;
  final Color color;
  final IconData? icon;

  @override
  Widget build(BuildContext context) {
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 6, vertical: 1.5),
      decoration: BoxDecoration(
        color: color.withValues(alpha: 0.12),
        borderRadius: BorderRadius.circular(AppRadius.pill),
      ),
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: <Widget>[
          if (icon != null) ...<Widget>[
            Icon(icon, size: 11, color: color),
            const SizedBox(width: 3),
          ],
          Text(
            label,
            style: TextStyle(
              color: color,
              fontSize: 10.5,
              fontWeight: FontWeight.w700,
            ),
          ),
        ],
      ),
    );
  }
}


String _formatInstallCount(int count) {
  if (count >= 1000000) return '${(count / 1000000).toStringAsFixed(1)}M';
  if (count >= 1000) return '${(count / 1000).toStringAsFixed(1)}K';
  return '$count';
}


/// One row of pill chips that picks one option. Scrolls sideways on phones;
/// [dividerAfter] draws a hairline after that many options.
class _ToolsChipBar<T> extends StatelessWidget {
  const _ToolsChipBar({
    required this.options,
    required this.selected,
    required this.label,
    required this.onSelected,
    this.icon,
    this.dividerAfter,
  });

  final List<T> options;
  final T selected;
  final String Function(T option) label;
  final IconData? Function(T option)? icon;
  final ValueChanged<T> onSelected;
  final int? dividerAfter;

  @override
  Widget build(BuildContext context) {
    return SingleChildScrollView(
      scrollDirection: Axis.horizontal,
      child: Row(
        children: <Widget>[
          for (final (index, option) in options.indexed) ...<Widget>[
            if (index > 0 && index == dividerAfter)
              Container(
                width: 1,
                height: 18,
                margin: const EdgeInsets.symmetric(horizontal: 8),
                color: _border,
              )
            else if (index > 0)
              const SizedBox(width: 6),
            _ToolsChip(
              label: label(option),
              icon: icon?.call(option),
              selected: option == selected,
              onTap: () => onSelected(option),
            ),
          ],
        ],
      ),
    );
  }
}

class _ToolsChip extends StatelessWidget {
  const _ToolsChip({
    required this.label,
    required this.selected,
    required this.onTap,
    this.icon,
  });

  final String label;
  final IconData? icon;
  final bool selected;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final foreground = selected ? _accent : _textSecondary;
    return Material(
      color: selected ? _accentMuted : Colors.transparent,
      borderRadius: BorderRadius.circular(AppRadius.pill),
      child: InkWell(
        borderRadius: BorderRadius.circular(AppRadius.pill),
        onTap: onTap,
        child: Container(
          padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 7),
          decoration: BoxDecoration(
            borderRadius: BorderRadius.circular(AppRadius.pill),
            border: Border.all(
              color: selected ? _accent.withValues(alpha: 0.45) : _border,
            ),
          ),
          child: Row(
            mainAxisSize: MainAxisSize.min,
            children: <Widget>[
              if (icon != null) ...<Widget>[
                Icon(icon, size: 15, color: foreground),
                const SizedBox(width: 6),
              ],
              Text(
                label,
                style: TextStyle(
                  color: foreground,
                  fontWeight: FontWeight.w600,
                  fontSize: 12.5,
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}

/// The compact pill button a catalog card ends with: Get, Connect, Open.
class _ToolCardButton extends StatelessWidget {
  const _ToolCardButton({
    required this.label,
    required this.onPressed,
    this.primary = true,
    this.busy = false,
  });

  final String label;
  final VoidCallback? onPressed;
  final bool primary;
  final bool busy;

  static final ButtonStyle _style = ButtonStyle(
    visualDensity: VisualDensity.compact,
    padding: const WidgetStatePropertyAll<EdgeInsets>(
      EdgeInsets.symmetric(horizontal: 14),
    ),
    textStyle: const WidgetStatePropertyAll<TextStyle>(
      TextStyle(fontSize: 12.5, fontWeight: FontWeight.w700),
    ),
  );

  @override
  Widget build(BuildContext context) {
    final child = _IntegrationBusyLabel(busy: busy, label: label);
    final pressed = busy ? null : onPressed;
    return primary
        ? FilledButton.tonal(style: _style, onPressed: pressed, child: child)
        : OutlinedButton(style: _style, onPressed: pressed, child: child);
  }
}

/// A registry category in the words the chips show.
String _catalogCategoryLabel(String id) => switch (id) {
  'engineering' => appStrings.catalogCategoryEngineering,
  'productivity' => appStrings.catalogCategoryProductivity,
  'design' => appStrings.catalogCategoryDesign,
  'finance' => appStrings.catalogCategoryFinance,
  'growth' => appStrings.catalogCategoryGrowth,
  'data' => appStrings.catalogCategoryData,
  'automation' => appStrings.catalogCategoryAutomation,
  'tools' => appStrings.catalogCategoryTools,
  'web' => appStrings.catalogCategoryWeb,
  'models' => appStrings.catalogCategoryModels,
  'custom' => appStrings.catalogCategoryCustom,
  '' => appStrings.all,
  _ => id[0].toUpperCase() + id.substring(1),
};

/// The categories present in a catalog, in the registry's order, after "all"
/// (the empty id).
List<String> _catalogCategories(Iterable<String> categories) => <String>[
  '',
  ...<String>{...categories.where((category) => category.isNotEmpty)},
];

/// Opens a link outside the app.
void _openExternalLink(String url) {
  if (url.isEmpty) return;
  url_launcher.launchUrl(
    Uri.parse(url),
    mode: url_launcher.LaunchMode.externalApplication,
  );
}

/// A dialog that asks for one line of text and returns it, trimmed; the
/// confirm button stays off while the field is empty.
class _ToolsTextPrompt extends StatefulWidget {
  const _ToolsTextPrompt({
    required this.title,
    required this.badge,
    required this.submitLabel,
    this.subtitle,
    this.intro,
    this.hintText,
    this.labelText,
    this.helperText,
    this.obscure = false,
    this.monospace = false,
    this.extraAction,
  });

  final String title;
  final String? subtitle;
  final Widget badge;
  final String submitLabel;
  final String? intro;
  final String? hintText;
  final String? labelText;
  final String? helperText;
  final bool obscure;
  final bool monospace;
  final Widget? extraAction;

  @override
  State<_ToolsTextPrompt> createState() => _ToolsTextPromptState();
}

class _ToolsTextPromptState extends State<_ToolsTextPrompt> {
  final TextEditingController _text = TextEditingController();

  @override
  void initState() {
    super.initState();
    _text.addListener(() => setState(() {}));
  }

  @override
  void dispose() {
    _text.dispose();
    super.dispose();
  }

  void _submit() {
    final value = _text.text.trim();
    if (value.isNotEmpty) Navigator.of(context).pop(value);
  }

  @override
  Widget build(BuildContext context) {
    final mono = widget.monospace
        ? _monoStyle(size: 13, color: _textPrimary)
        : null;
    return _IntegrationDialog(
      title: widget.title,
      subtitle: widget.subtitle,
      badge: widget.badge,
      onClose: () => Navigator.of(context).pop(),
      actions: <Widget>[
        ?widget.extraAction,
        FilledButton(
          onPressed: _text.text.trim().isEmpty ? null : _submit,
          child: Text(widget.submitLabel),
        ),
      ],
      body: <Widget>[
        if (widget.intro != null) _IntegrationHint(widget.intro!),
        TextField(
          controller: _text,
          autofocus: true,
          obscureText: widget.obscure,
          autocorrect: !widget.obscure,
          enableSuggestions: !widget.obscure,
          onSubmitted: (_) => _submit(),
          style: mono,
          decoration: InputDecoration(
            hintText: widget.hintText,
            hintStyle: widget.monospace
                ? _monoStyle(size: 13, color: _textMuted)
                : null,
            labelText: widget.labelText,
            helperText: widget.helperText,
            helperMaxLines: 2,
          ),
        ),
      ],
    );
  }
}

/// Asks for several credential lines at once, for a token provider whose
/// setup needs more than the token (site, email, second key).
class _ToolsFieldsPrompt extends StatefulWidget {
  const _ToolsFieldsPrompt({
    required this.title,
    required this.badge,
    required this.submitLabel,
    required this.fields,
    this.intro,
    this.extraAction,
  });

  final String title;
  final Widget badge;
  final String submitLabel;
  final List<OfficialIntegrationSetupField> fields;
  final String? intro;
  final Widget? extraAction;

  @override
  State<_ToolsFieldsPrompt> createState() => _ToolsFieldsPromptState();
}

class _ToolsFieldsPromptState extends State<_ToolsFieldsPrompt> {
  late final List<TextEditingController> _text = widget.fields
      .map((_) => TextEditingController())
      .toList();

  @override
  void initState() {
    super.initState();
    for (final field in _text) {
      field.addListener(() => setState(() {}));
    }
  }

  @override
  void dispose() {
    for (final field in _text) {
      field.dispose();
    }
    super.dispose();
  }

  bool get _complete => _text.every((field) => field.text.trim().isNotEmpty);

  void _submit() {
    if (!_complete) return;
    Navigator.of(context).pop(<String, String>{
      for (var i = 0; i < widget.fields.length; i++)
        widget.fields[i].key: _text[i].text.trim(),
    });
  }

  @override
  Widget build(BuildContext context) {
    return _IntegrationDialog(
      title: widget.title,
      badge: widget.badge,
      onClose: () => Navigator.of(context).pop(),
      actions: <Widget>[
        ?widget.extraAction,
        FilledButton(
          onPressed: _complete ? _submit : null,
          child: Text(widget.submitLabel),
        ),
      ],
      body: <Widget>[
        if (widget.intro != null) _IntegrationHint(widget.intro!),
        for (var i = 0; i < widget.fields.length; i++)
          TextField(
            controller: _text[i],
            autofocus: i == 0,
            obscureText: widget.fields[i].secret,
            autocorrect: !widget.fields[i].secret,
            enableSuggestions: !widget.fields[i].secret,
            onSubmitted: (_) => _submit(),
            decoration: InputDecoration(
              hintText: widget.fields[i].hint,
              labelText: widget.fields[i].label,
            ),
          ),
      ],
    );
  }
}
