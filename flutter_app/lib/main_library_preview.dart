part of 'main.dart';

/// One entry: what is in it, where it is from and what can be done with it.
class _LibraryPreview extends StatefulWidget {
  const _LibraryPreview({
    required this.controller,
    required this.entry,
    required this.onClose,
    required this.onShowInWorkspace,
    this.onLeave,
  });

  final NeoAgentController controller;
  final LibraryEntry entry;
  final VoidCallback onClose;
  final ValueChanged<_LibraryPlace> onShowInWorkspace;

  /// Called before the app goes to another page.
  final VoidCallback? onLeave;

  @override
  State<_LibraryPreview> createState() => _LibraryPreviewState();
}

class _LibraryPreviewState extends State<_LibraryPreview> {
  /// The one looked at: the entry, or another picture of its series.
  late LibraryEntry _shown = widget.entry;

  @override
  void didUpdateWidget(_LibraryPreview oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.entry != widget.entry) _shown = widget.entry;
  }

  Future<void> _copy(String text, String said) async {
    await Clipboard.setData(ClipboardData(text: text));
    if (!mounted) return;
    ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text(said)));
  }

  @override
  Widget build(BuildContext context) => Column(
    crossAxisAlignment: CrossAxisAlignment.stretch,
    children: <Widget>[
      Padding(
        padding: const EdgeInsets.fromLTRB(18, 14, 8, 8),
        child: Row(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: <Widget>[
            Expanded(
              child: Padding(
                padding: const EdgeInsets.only(top: 9),
                child: Text(
                  _shown.title,
                  maxLines: 2,
                  overflow: TextOverflow.ellipsis,
                  style: TextStyle(
                    color: _textPrimary,
                    fontSize: 15.5,
                    fontWeight: FontWeight.w700,
                  ),
                ),
              ),
            ),
            IconButton(
              tooltip: appStrings.close,
              onPressed: widget.onClose,
              icon: const Icon(Icons.close_rounded, size: 20),
            ),
          ],
        ),
      ),
      Expanded(
        child: ListView(
          padding: const EdgeInsets.fromLTRB(18, 4, 18, 18),
          children: <Widget>[
            _LibraryContent(
              key: ValueKey<(String, DateTime)>((_shown.id, _shown.at)),
              controller: widget.controller,
              entry: _shown,
            ),
            if (widget.entry.isSeries)
              _LibrarySeries(
                key: ValueKey<String>(widget.entry.id),
                controller: widget.controller,
                entry: widget.entry,
                shown: _shown,
                onPressed: (entry) => setState(() => _shown = entry),
              ),
            const SizedBox(height: 16),
            _LibraryDetails(controller: widget.controller, entry: _shown),
          ],
        ),
      ),
      if (_actions() case final actions when actions.isNotEmpty)
        Container(
          padding: const EdgeInsets.fromLTRB(18, 12, 18, 14),
          decoration: BoxDecoration(
            border: Border(top: BorderSide(color: _border)),
          ),
          child: Wrap(spacing: 8, runSpacing: 8, children: actions),
        ),
    ],
  );

  List<Widget> _actions() {
    final controller = widget.controller;
    final entry = _shown;
    final reachable = controller.library.isWithinReach(entry);
    final saved = entry.content.isNotEmpty || entry.text.isNotEmpty;
    _LibraryButton button(
      IconData icon,
      String label,
      Future<void> Function() onPressed, {
      bool primary = false,
    }) => _LibraryButton(
      controller: controller,
      icon: icon,
      label: label,
      primary: primary,
      onPressed: onPressed,
    );
    return <Widget>[
      if (controller.canvases[entry.canvasId] != null)
        button(_libraryIcon(entry), appStrings.libraryOpenCanvas, () {
          widget.onLeave?.call();
          return controller.openCanvasOf(entry);
        }, primary: true),
      if (saved && reachable)
        button(
          Icons.download_rounded,
          appStrings.libraryDownload,
          () => controller.downloadLibraryEntry(entry),
          primary: true,
        ),
      if (reachable && controller.canOpenElsewhere(entry))
        button(
          Icons.open_in_new_rounded,
          appStrings.open,
          () => controller.openElsewhere(entry),
          primary: entry.url.isNotEmpty,
        ),
      if (entry.url.isNotEmpty)
        button(
          Icons.link_rounded,
          appStrings.copyLink,
          () => _copy(entry.url, appStrings.linkCopied),
        ),
      if (entry.text.isNotEmpty)
        button(
          Icons.copy_rounded,
          appStrings.copy,
          () => _copy(entry.text, appStrings.a2aCopied),
        ),
      if (entry.isInWorkspace && reachable)
        button(
          Icons.folder_open_outlined,
          appStrings.libraryShowInFolder,
          () async => widget.onShowInWorkspace((
            device: entry.device,
            path: entry.folder,
          )),
          primary: entry.type == LibraryType.folder,
        ),
      if (controller.canOpenChatOf(entry))
        button(Icons.chat_bubble_outline, appStrings.uxOpenChat, () {
          widget.onLeave?.call();
          return controller.openChatById(entry.chat!.id);
        }),
    ];
  }
}

/// The other pictures of a series, the newest first.
class _LibrarySeries extends StatefulWidget {
  const _LibrarySeries({
    super.key,
    required this.controller,
    required this.entry,
    required this.shown,
    required this.onPressed,
  });

  final NeoAgentController controller;
  final LibraryEntry entry;
  final LibraryEntry shown;
  final ValueChanged<LibraryEntry> onPressed;

  @override
  State<_LibrarySeries> createState() => _LibrarySeriesState();
}

class _LibrarySeriesState extends State<_LibrarySeries> {
  late final Future<List<LibraryEntry>> _pictures = widget.controller.library
      .series(widget.entry);

  @override
  Widget build(BuildContext context) => Padding(
    padding: const EdgeInsets.only(top: 10),
    child: SizedBox(
      height: 58,
      child: FutureBuilder<List<LibraryEntry>>(
        future: _pictures,
        builder: (context, answer) {
          final pictures = answer.data ?? const <LibraryEntry>[];
          return ListView.separated(
            scrollDirection: Axis.horizontal,
            itemCount: pictures.length,
            separatorBuilder: (_, _) => const SizedBox(width: 6),
            itemBuilder: (context, index) {
              final picture = pictures[index];
              final shown = picture.id == widget.shown.id;
              return Semantics(
                button: true,
                selected: shown,
                label: _libraryOrigin(context, widget.controller, picture),
                child: Material(
                  clipBehavior: Clip.antiAlias,
                  shape: RoundedRectangleBorder(
                    borderRadius: BorderRadius.circular(AppRadius.tag),
                    side: BorderSide(
                      color: shown ? _accent : _border,
                      width: shown ? 2 : 1,
                    ),
                  ),
                  child: InkWell(
                    onTap: () => widget.onPressed(picture),
                    child: SizedBox(
                      width: 78,
                      child: _LibraryThumbnail(
                        controller: widget.controller,
                        entry: picture,
                      ),
                    ),
                  ),
                ),
              );
            },
          );
        },
      ),
    ),
  );
}

/// Where an entry is from, one fact a line.
class _LibraryDetails extends StatelessWidget {
  const _LibraryDetails({required this.controller, required this.entry});

  final NeoAgentController controller;
  final LibraryEntry entry;

  @override
  Widget build(BuildContext context) {
    final words = MaterialLocalizations.of(context);
    final time = words.formatTimeOfDay(
      TimeOfDay.fromDateTime(entry.at),
      alwaysUse24HourFormat: MediaQuery.alwaysUse24HourFormatOf(context),
    );
    final agents = controller.agentProfiles;
    final facts = <(IconData, String)>[
      (Icons.schedule_rounded, '${words.formatShortDate(entry.at)}, $time'),
      if (entry.chat case final chat? when chat.title.isNotEmpty)
        (Icons.chat_bubble_outline, chat.title),
      if (agents.length > 1)
        for (final agent in agents)
          if (agent.id == entry.agentId)
            (Icons.smart_toy_outlined, agent.displayName),
      if (controller.computerName(entry.device) case final name
          when name.isNotEmpty)
        (Icons.devices_other_outlined, name),
      if (entry.path.isNotEmpty) (Icons.folder_outlined, entry.path),
      if (entry.size > 0) (Icons.data_usage_rounded, _formatBytes(entry.size)),
    ];
    return Column(
      children: <Widget>[
        for (final (icon, text) in facts)
          Padding(
            padding: const EdgeInsets.symmetric(vertical: 5),
            child: Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: <Widget>[
                Padding(
                  padding: const EdgeInsets.only(top: 1),
                  child: Icon(icon, size: 16, color: _textMuted),
                ),
                const SizedBox(width: 10),
                Expanded(
                  child: SelectableText(
                    text,
                    style: TextStyle(
                      color: _textSecondary,
                      fontSize: 13,
                      height: 1.35,
                    ),
                  ),
                ),
              ],
            ),
          ),
      ],
    );
  }
}

/// What is in an entry, as far as the app can show it.
class _LibraryContent extends StatelessWidget {
  const _LibraryContent({
    super.key,
    required this.controller,
    required this.entry,
  });

  /// Up to this size a text is loaded to look at.
  static const int _readable = 1 << 20;

  final NeoAgentController controller;
  final LibraryEntry entry;

  bool get _isText =>
      entry.contentType.startsWith('text/') ||
      entry.contentType == 'application/json';

  @override
  Widget build(BuildContext context) {
    final library = controller.library;
    if (!library.isWithinReach(entry)) {
      final computer = library.computer(entry.device);
      return _LibraryIconView(
        entry: entry,
        child: computer == null
            ? null
            : _ComputerNote(controller: controller, computer: computer),
      );
    }
    if (entry.isPicture) {
      return _LibraryPicture(controller: controller, entry: entry);
    }
    if (entry.text.isNotEmpty) {
      return _LibraryText(text: entry.text, contentType: entry.contentType);
    }
    if (entry.url.isNotEmpty) {
      return _LibraryIconView(
        entry: entry,
        child: SelectableText(
          entry.url,
          textAlign: TextAlign.center,
          style: TextStyle(color: _textSecondary, fontSize: 13),
        ),
      );
    }
    if (_isText && entry.content.isNotEmpty && entry.size <= _readable) {
      return _LibraryTextFile(controller: controller, entry: entry);
    }
    final note = switch (entry.type) {
      LibraryType.folder when entry.count > 0 => appStrings.libraryChangedFiles(
        entry.count,
      ),
      LibraryType.folder => '',
      LibraryType.canvas => '',
      _ => appStrings.libraryNoPreview,
    };
    return _LibraryIconView(
      entry: entry,
      child: note.isEmpty
          ? null
          : Text(
              note,
              textAlign: TextAlign.center,
              style: TextStyle(color: _textMuted, fontSize: 13),
            ),
    );
  }
}

/// What stands for content that cannot be shown.
class _LibraryIconView extends StatelessWidget {
  const _LibraryIconView({required this.entry, this.child});

  final LibraryEntry entry;
  final Widget? child;

  @override
  Widget build(BuildContext context) => Container(
    padding: const EdgeInsets.fromLTRB(16, 34, 16, 24),
    decoration: BoxDecoration(
      color: _bgTertiary,
      borderRadius: BorderRadius.circular(AppRadius.card),
    ),
    child: Column(
      spacing: 18,
      children: <Widget>[
        Icon(_libraryIcon(entry), size: 40, color: _textMuted),
        ?child,
      ],
    ),
  );
}

class _LibraryPicture extends StatelessWidget {
  const _LibraryPicture({
    required this.controller,
    required this.entry,
    this.label = '',
    this.notShown,
  });

  final NeoAgentController controller;
  final LibraryEntry entry;

  /// What is on it, when more is known than its title.
  final String label;

  /// Stands for a picture that the app cannot draw.
  final Widget? notShown;

  String get _label => label.ifEmpty(entry.title);

  void _enlarge(BuildContext context, ImageProvider picture) =>
      showDialog<void>(
        context: context,
        builder: (context) => Dialog.fullscreen(
          backgroundColor: Colors.black,
          child: Stack(
            fit: StackFit.expand,
            children: <Widget>[
              InteractiveViewer(
                maxScale: 8,
                child: Image(image: picture, semanticLabel: _label),
              ),
              SafeArea(
                child: Align(
                  alignment: Alignment.topRight,
                  child: IconButton(
                    tooltip: appStrings.close,
                    onPressed: () => Navigator.of(context).pop(),
                    icon: const Icon(Icons.close_rounded, color: Colors.white),
                  ),
                ),
              ),
            ],
          ),
        ),
      );

  @override
  Widget build(BuildContext context) {
    final address = entry.content.isEmpty ? entry.preview : entry.content;
    if (address.isEmpty) return _LibraryIconView(entry: entry);
    final picture = _LibraryImage(controller, address, entry.at);
    return Material(
      color: _bgTertiary,
      borderRadius: BorderRadius.circular(AppRadius.card),
      clipBehavior: Clip.antiAlias,
      child: InkWell(
        onTap: () => _enlarge(context, picture),
        child: ConstrainedBox(
          constraints: const BoxConstraints(maxHeight: 460),
          child: Image(
            image: picture,
            semanticLabel: _label,
            // The small picture is there already.
            frameBuilder: (_, child, frame, _) => frame != null
                ? child
                : SizedBox(
                    height: 220,
                    child: _LibraryThumbnail(
                      controller: controller,
                      entry: entry,
                    ),
                  ),
            errorBuilder: (_, _, _) =>
                notShown ??
                _LibraryIconView(
                  entry: entry,
                  child: Text(
                    appStrings.libraryNoPreview,
                    textAlign: TextAlign.center,
                    style: TextStyle(color: _textMuted, fontSize: 13),
                  ),
                ),
          ),
        ),
      ),
    );
  }
}

class _LibraryTextFile extends StatefulWidget {
  const _LibraryTextFile({required this.controller, required this.entry});

  final NeoAgentController controller;
  final LibraryEntry entry;

  @override
  State<_LibraryTextFile> createState() => _LibraryTextFileState();
}

class _LibraryTextFileState extends State<_LibraryTextFile> {
  late Future<String> _text = _load();

  Future<String> _load() async => utf8.decode(
    await widget.controller.fetchLibraryBytes(widget.entry.content),
    allowMalformed: true,
  );

  @override
  Widget build(BuildContext context) => FutureBuilder<String>(
    future: _text,
    builder: (context, answer) {
      if (answer.connectionState != ConnectionState.done) {
        return const _LoadingPlaceholder();
      }
      if (answer.error case final error?) {
        return _LoadError(
          message: widget.controller.libraryError(error),
          onRetry: () => setState(() => _text = _load()),
        );
      }
      return _LibraryText(
        text: answer.data!,
        contentType: widget.entry.contentType,
      );
    },
  );
}

/// The beginning of a text: a table as one, Markdown laid out, and everything
/// else as it is written.
class _LibraryText extends StatelessWidget {
  const _LibraryText({required this.text, required this.contentType});

  static const int _most = 20000;

  final String text;
  final String contentType;

  @override
  Widget build(BuildContext context) {
    if (contentType == 'text/csv' ||
        contentType == 'text/tab-separated-values') {
      if (parseCsv(text) case final rows when rows.isNotEmpty) {
        return _LibraryTable(rows: rows);
      }
    }
    final shown = text.length > _most ? text.substring(0, _most) : text;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: <Widget>[
        if (contentType == 'text/markdown')
          AppMarkdown(shown, selectable: true)
        else
          Container(
            padding: const EdgeInsets.all(12),
            decoration: BoxDecoration(
              color: _bgCard,
              borderRadius: BorderRadius.circular(AppRadius.control),
              border: Border.all(color: _border),
            ),
            child: SelectableText(shown, style: _monoStyle()),
          ),
        if (shown.length < text.length)
          _EmptyText(appStrings.libraryPreviewCut),
      ],
    );
  }
}

class _LibraryTable extends StatelessWidget {
  const _LibraryTable({required this.rows});

  final List<List<String>> rows;

  @override
  Widget build(BuildContext context) {
    final columns = rows.map((row) => row.length).reduce(math.max);
    return Container(
      clipBehavior: Clip.antiAlias,
      decoration: BoxDecoration(
        color: _bgCard,
        borderRadius: BorderRadius.circular(AppRadius.control),
        border: Border.all(color: _border),
      ),
      child: LayoutBuilder(
        builder: (context, constraints) => SingleChildScrollView(
          scrollDirection: Axis.horizontal,
          child: ConstrainedBox(
            constraints: BoxConstraints(minWidth: constraints.maxWidth),
            child: Table(
              defaultColumnWidth: const IntrinsicColumnWidth(flex: 1),
              border: TableBorder(horizontalInside: BorderSide(color: _border)),
              children: <TableRow>[
                for (final (index, row) in rows.indexed)
                  TableRow(
                    decoration: index == 0
                        ? BoxDecoration(color: _bgTertiary)
                        : null,
                    children: <Widget>[
                      for (var column = 0; column < columns; column++)
                        Padding(
                          padding: const EdgeInsets.symmetric(
                            horizontal: 12,
                            vertical: 8,
                          ),
                          child: Text(
                            column < row.length ? row[column] : '',
                            style: TextStyle(
                              color: index == 0 ? _textPrimary : _textSecondary,
                              fontSize: 12.5,
                              fontWeight: index == 0 ? FontWeight.w700 : null,
                            ),
                          ),
                        ),
                    ],
                  ),
              ],
            ),
          ),
        ),
      ),
    );
  }
}
