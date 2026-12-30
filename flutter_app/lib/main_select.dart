part of 'main.dart';

// A field to pick one of many: it opens a list in the style of the app, with
// icons, short explanations, sections, and a search once there is a lot.

class _SelectOption<T extends Object> {
  const _SelectOption(
    this.value,
    this.label, {
    this.description = '',
    this.icon,
    this.section = '',
  });

  final T value;
  final String label;
  final String description;
  final IconData? icon;

  /// Options with the same section stand together under its name.
  final String section;

  bool matches(List<String> words) {
    final text = '$label $description $section'.toLowerCase();
    return words.every(text.contains);
  }
}

/// More options than this can be searched.
const int _searchableFrom = 9;

class _SelectField<T extends Object> extends StatelessWidget {
  const _SelectField({
    super.key,
    required this.label,
    required this.value,
    required this.options,
    required this.onChanged,
    this.helper,
  });

  final String? label;
  final String? helper;

  /// What is picked; anything that is not an option shows as empty.
  final T? value;
  final List<_SelectOption<T>> options;
  final ValueChanged<T> onChanged;

  Future<void> _open(BuildContext context) async {
    final picked = await _showSelect<T>(
      context,
      title: label ?? '',
      value: value,
      options: options,
    );
    if (picked != null && picked != value) onChanged(picked);
  }

  @override
  Widget build(BuildContext context) {
    final selected = options
        .where((option) => option.value == value)
        .firstOrNull;
    final enabled = options.isNotEmpty;
    return Semantics(
      button: true,
      enabled: enabled,
      child: InkWell(
        borderRadius: BorderRadius.circular(14),
        onTap: enabled ? () => _open(context) : null,
        child: InputDecorator(
          isEmpty: selected == null,
          decoration: InputDecoration(
            enabled: enabled,
            labelText: label,
            helperText: helper,
            helperMaxLines: 2,
            suffixIcon: Icon(
              Icons.unfold_more_rounded,
              size: 20,
              color: enabled ? _textSecondary : _textMuted,
            ),
          ),
          child: selected == null
              ? null
              : Row(
                  children: <Widget>[
                    if (selected.icon case final icon?) ...<Widget>[
                      Icon(icon, size: 18, color: _textSecondary),
                      const SizedBox(width: 10),
                    ],
                    Expanded(
                      child: Text(
                        selected.section.isEmpty
                            ? selected.label
                            : '${selected.label} · ${selected.section}',
                        maxLines: 1,
                        overflow: TextOverflow.ellipsis,
                      ),
                    ),
                  ],
                ),
        ),
      ),
    );
  }
}

/// Opens the options at the widget of [context]. Null when nothing was picked.
Future<T?> _showSelect<T extends Object>(
  BuildContext context, {
  required String title,
  required T? value,
  required List<_SelectOption<T>> options,
}) => _showByField<T>(
  context,
  // Explanations need more room than most fields have.
  minWidth: options.any((option) => option.description.isNotEmpty) ? 380 : 260,
  builder: (sheet) => _SelectList<T>(
    title: sheet ? title : '',
    value: value,
    options: options,
  ),
);

/// Opens something at the widget of [context], or from the bottom of a phone,
/// which [builder] is told.
Future<T?> _showByField<T>(
  BuildContext context, {
  required double minWidth,
  required Widget Function(bool sheet) builder,
}) {
  if (MediaQuery.sizeOf(context).width < 640) {
    return showModalBottomSheet<T>(
      context: context,
      useRootNavigator: true,
      useSafeArea: true,
      isScrollControlled: true,
      showDragHandle: true,
      backgroundColor: _bgCard,
      builder: (context) => Padding(
        padding: EdgeInsets.only(bottom: MediaQuery.viewInsetsOf(context).bottom),
        child: ConstrainedBox(
          constraints: BoxConstraints(
            maxHeight: MediaQuery.sizeOf(context).height * 0.7,
          ),
          child: builder(true),
        ),
      ),
    );
  }
  final navigator = Navigator.of(context, rootNavigator: true);
  final field = context.findRenderObject()! as RenderBox;
  final page = navigator.context.findRenderObject()! as RenderBox;
  return navigator.push(
    _SelectRoute<T>(
      anchor: field.localToGlobal(Offset.zero, ancestor: page) & field.size,
      themes: InheritedTheme.capture(from: context, to: navigator.context),
      barrierLabel: MaterialLocalizations.of(context).modalBarrierDismissLabel,
      minWidth: minWidth,
      child: OverCanvas(child: builder(false)),
    ),
  );
}

class _SelectRoute<T> extends PopupRoute<T> {
  _SelectRoute({
    required this.anchor,
    required this.themes,
    required this.minWidth,
    required this.barrierLabel,
    required this.child,
  });

  final Rect anchor;
  final CapturedThemes themes;
  final double minWidth;
  final Widget child;

  @override
  final String barrierLabel;

  @override
  Color? get barrierColor => null;

  @override
  bool get barrierDismissible => true;

  @override
  Duration get transitionDuration => const Duration(milliseconds: 140);

  @override
  Widget buildPage(
    BuildContext context,
    Animation<double> animation,
    Animation<double> secondaryAnimation,
  ) => CustomSingleChildLayout(
    delegate: _SelectLayout(
      anchor,
      minWidth,
      MediaQuery.viewInsetsOf(context).bottom,
    ),
    child: themes.wrap(
      FadeTransition(
        opacity: CurvedAnimation(parent: animation, curve: Curves.easeOut),
        child: Material(
          color: _bgCard,
          elevation: 16,
          clipBehavior: Clip.antiAlias,
          shape: RoundedRectangleBorder(
            borderRadius: BorderRadius.circular(16),
            side: BorderSide(color: _borderLight),
          ),
          child: child,
        ),
      ),
    ),
  );
}

/// Below the field, or above where there is more room.
class _SelectLayout extends SingleChildLayoutDelegate {
  const _SelectLayout(this.anchor, this.minWidth, this.keyboard);

  static const double _gap = 6;
  static const double _margin = 12;

  final Rect anchor;
  final double minWidth;
  final double keyboard;

  double _below(Size page) =>
      page.height - keyboard - anchor.bottom - _gap - _margin;

  double get _above => anchor.top - _gap - _margin;

  bool _opensBelow(Size page) => _below(page) >= 300 || _below(page) >= _above;

  @override
  BoxConstraints getConstraintsForChild(BoxConstraints constraints) {
    final page = constraints.biggest;
    final room = _opensBelow(page) ? _below(page) : _above;
    final width = math.min(
      math.max(anchor.width, minWidth),
      page.width - 2 * _margin,
    );
    return BoxConstraints(
      minWidth: width,
      maxWidth: width,
      maxHeight: room.clamp(120, 440),
    );
  }

  @override
  Offset getPositionForChild(Size size, Size childSize) => Offset(
    math.max(
      _margin,
      math.min(anchor.left, size.width - childSize.width - _margin),
    ),
    _opensBelow(size)
        ? anchor.bottom + _gap
        : anchor.top - _gap - childSize.height,
  );

  @override
  bool shouldRelayout(_SelectLayout old) =>
      old.anchor != anchor || old.keyboard != keyboard;
}

class _SelectList<T extends Object> extends StatefulWidget {
  const _SelectList({
    required this.value,
    required this.options,
    this.title = '',
  });

  final String title;
  final T? value;
  final List<_SelectOption<T>> options;

  @override
  State<_SelectList<T>> createState() => _SelectListState<T>();
}

class _SelectListState<T extends Object> extends State<_SelectList<T>> {
  final TextEditingController _search = TextEditingController();
  final GlobalKey _selected = GlobalKey();

  bool get _searchable => widget.options.length >= _searchableFrom;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) {
      final selected = _selected.currentContext;
      if (selected != null) Scrollable.ensureVisible(selected, alignment: 0.5);
    });
  }

  @override
  void dispose() {
    _search.dispose();
    super.dispose();
  }

  List<_SelectOption<T>> get _visible {
    final words = _search.text.toLowerCase().split(RegExp(r'\s+'));
    return widget.options.where((option) => option.matches(words)).toList();
  }

  void _pick(_SelectOption<T> option) => Navigator.of(context).pop(option.value);

  @override
  Widget build(BuildContext context) {
    final visible = _visible;
    return Column(
      mainAxisSize: MainAxisSize.min,
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: <Widget>[
        if (widget.title.isNotEmpty)
          Padding(
            padding: const EdgeInsets.fromLTRB(20, 0, 20, 10),
            child: Text(
              widget.title,
              style: const TextStyle(fontSize: 17, fontWeight: FontWeight.w700),
            ),
          ),
        if (_searchable)
          Padding(
            padding: const EdgeInsets.fromLTRB(10, 10, 10, 4),
            child: TextField(
              controller: _search,
              // On a phone the keyboard would cover the list.
              autofocus: widget.title.isEmpty,
              onChanged: (_) => setState(() {}),
              onSubmitted: (_) {
                // Not the list on screen: it may lag behind the last key.
                if (_visible.firstOrNull case final first?) _pick(first);
              },
              decoration: InputDecoration(
                isDense: true,
                hintText: appStrings.search,
                prefixIcon: const Icon(Icons.search_rounded, size: 20),
              ),
            ),
          ),
        Flexible(
          child: SingleChildScrollView(
            padding: const EdgeInsets.all(6),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: <Widget>[
                if (visible.isEmpty)
                  Padding(
                    padding: const EdgeInsets.all(14),
                    child: Text(
                      appStrings.nothingFound,
                      style: TextStyle(color: _textSecondary),
                    ),
                  ),
                for (final (index, option) in visible.indexed) ...<Widget>[
                  if (option.section.isNotEmpty &&
                      (index == 0 ||
                          visible[index - 1].section != option.section))
                    Padding(
                      padding: const EdgeInsets.fromLTRB(12, 10, 12, 4),
                      child: Text(
                        option.section,
                        style: TextStyle(
                          color: _textMuted,
                          fontSize: 12,
                          fontWeight: FontWeight.w600,
                        ),
                      ),
                    ),
                  _row(option),
                ],
              ],
            ),
          ),
        ),
      ],
    );
  }

  Widget _row(_SelectOption<T> option) {
    final selected = option.value == widget.value;
    return Semantics(
      key: selected ? _selected : null,
      selected: selected,
      button: true,
      child: Material(
        color: selected ? _bgTertiary : Colors.transparent,
        borderRadius: BorderRadius.circular(10),
        child: InkWell(
          borderRadius: BorderRadius.circular(10),
          autofocus: selected && !_searchable,
          onTap: () => _pick(option),
          child: Padding(
            padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 10),
            child: Row(
              children: <Widget>[
                if (option.icon case final icon?) ...<Widget>[
                  Icon(icon, size: 19, color: _textSecondary),
                  const SizedBox(width: 12),
                ],
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: <Widget>[
                      Text(option.label, style: const TextStyle(fontSize: 14)),
                      if (option.description.isNotEmpty)
                        Text(
                          option.description,
                          maxLines: 3,
                          overflow: TextOverflow.ellipsis,
                          style: TextStyle(
                            color: _textSecondary,
                            fontSize: 12,
                            height: 1.35,
                          ),
                        ),
                    ],
                  ),
                ),
                if (selected)
                  Icon(Icons.check_rounded, size: 18, color: _accent),
              ],
            ),
          ),
        ),
      ),
    );
  }
}
