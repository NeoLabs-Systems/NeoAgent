part of 'main.dart';

/// The files of one folder of a workspace, with the way back up.
class _LibraryFolder extends StatefulWidget {
  const _LibraryFolder({
    super.key,
    required this.controller,
    required this.place,
    required this.selected,
    required this.onPressed,
    required this.onGoTo,
  });

  final NeoAgentController controller;
  final _LibraryPlace place;
  final LibraryEntry? selected;
  final ValueChanged<LibraryEntry> onPressed;

  /// Goes to another folder, or back to the library.
  final ValueChanged<_LibraryPlace?> onGoTo;

  @override
  State<_LibraryFolder> createState() => _LibraryFolderState();
}

class _LibraryFolderState extends State<_LibraryFolder> {
  late Future<List<LibraryEntry>> _entries = _load();

  Future<List<LibraryEntry>> _load() =>
      widget.controller.library.folder(widget.place.device, widget.place.path);

  void _again() => setState(() => _entries = _load());

  @override
  Widget build(BuildContext context) => SliverMainAxisGroup(
    slivers: <Widget>[
      SliverToBoxAdapter(
        child: _FolderPath(
          computer: widget.controller.computerName(widget.place.device),
          path: widget.place.path,
          onBack: () => widget.onGoTo(null),
          onGoTo: (path) =>
              widget.onGoTo((device: widget.place.device, path: path)),
        ),
      ),
      const SliverToBoxAdapter(child: SizedBox(height: 10)),
      FutureBuilder<List<LibraryEntry>>(
        future: _entries,
        builder: (context, answer) {
          if (answer.connectionState != ConnectionState.done) {
            return const SliverToBoxAdapter(child: _LoadingPlaceholder());
          }
          if (answer.error case final error?) {
            return SliverToBoxAdapter(
              child: _LoadError(
                message: widget.controller.libraryError(error),
                onRetry: _again,
              ),
            );
          }
          final entries = answer.data!;
          if (entries.isEmpty) {
            return SliverToBoxAdapter(
              child: _EmptyText(appStrings.libraryEmptyFolder),
            );
          }
          return _LibraryRows(
            controller: widget.controller,
            entries: entries,
            selected: widget.selected,
            onPressed: widget.onPressed,
            inFolder: true,
          );
        },
      ),
    ],
  );
}

/// The way from the workspace to a folder; every step leads there.
class _FolderPath extends StatelessWidget {
  const _FolderPath({
    required this.computer,
    required this.path,
    required this.onBack,
    required this.onGoTo,
  });

  final String computer;
  final String path;
  final VoidCallback onBack;
  final ValueChanged<String> onGoTo;

  @override
  Widget build(BuildContext context) {
    final names = path.split('/').where((name) => name.isNotEmpty).toList();
    final steps = <(String, String)>[
      (computer, ''),
      for (final (index, name) in names.indexed)
        (name, names.take(index + 1).join('/')),
    ];
    return Row(
      children: <Widget>[
        IconButton(
          tooltip: appStrings.back,
          onPressed: onBack,
          icon: const Icon(Icons.arrow_back_rounded, size: 20),
        ),
        Expanded(
          child: Align(
            alignment: AlignmentDirectional.centerStart,
            child: SingleChildScrollView(
              scrollDirection: Axis.horizontal,
              // The folder itself stays in view when the way there is long.
              reverse: true,
              child: Row(
                children: <Widget>[
                  for (final (index, (name, to)) in steps.indexed) ...<Widget>[
                    if (index > 0)
                      Icon(
                        Icons.chevron_right_rounded,
                        size: 18,
                        color: _textMuted,
                      ),
                    TextButton(
                      onPressed: index == steps.length - 1
                          ? null
                          : () => onGoTo(to),
                      style: TextButton.styleFrom(
                        visualDensity: VisualDensity.compact,
                        foregroundColor: _textSecondary,
                        disabledForegroundColor: _textPrimary,
                      ),
                      child: Text(name),
                    ),
                  ],
                ],
              ),
            ),
          ),
        ),
      ],
    );
  }
}
