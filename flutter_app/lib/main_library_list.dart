part of 'main.dart';

IconData _libraryIcon(LibraryEntry entry) => switch (entry.type) {
  LibraryType.canvas => _canvasIcon(entry.canvasKind),
  LibraryType.folder => Icons.folder_outlined,
  LibraryType.link => Icons.link_rounded,
  LibraryType.page => Icons.public_rounded,
  LibraryType.table => Icons.table_chart_outlined,
  LibraryType.chart => Icons.account_tree_outlined,
  LibraryType.artifact || LibraryType.file => switch (entry.contentType
      .split('/')
      .first) {
    'image' => Icons.image_outlined,
    'audio' => Icons.graphic_eq_rounded,
    'video' => Icons.movie_outlined,
    _ when entry.contentType == 'application/pdf' =>
      Icons.picture_as_pdf_outlined,
    _ when entry.contentType == 'text/csv' => Icons.table_chart_outlined,
    _ => Icons.description_outlined,
  },
};

/// The entries day by day: pictures as tiles, everything else as rows.
class _LibraryList extends StatelessWidget {
  const _LibraryList({
    required this.controller,
    required this.selected,
    required this.onPressed,
  });

  final NeoAgentController controller;
  final LibraryEntry? selected;
  final ValueChanged<LibraryEntry> onPressed;

  static String _dayLabel(BuildContext context, DateTime day) {
    final now = DateTime.now();
    if (day == DateTime(now.year, now.month, now.day)) return appStrings.today;
    if (day == DateTime(now.year, now.month, now.day - 1)) {
      return appStrings.yesterday;
    }
    return MaterialLocalizations.of(context).formatShortDate(day);
  }

  static Map<DateTime, List<LibraryEntry>> _byDay(List<LibraryEntry> entries) {
    final days = <DateTime, List<LibraryEntry>>{};
    for (final entry in entries) {
      final day = DateTime(entry.at.year, entry.at.month, entry.at.day);
      (days[day] ??= <LibraryEntry>[]).add(entry);
    }
    return days;
  }

  @override
  Widget build(BuildContext context) {
    final library = controller.library;
    final computer = library.computer(library.device);
    return SliverMainAxisGroup(
      slivers: <Widget>[
        if (computer != null && !computer.isOpen)
          SliverPadding(
            padding: const EdgeInsets.only(bottom: 16),
            sliver: SliverToBoxAdapter(
              child: _ComputerNote(controller: controller, computer: computer),
            ),
          ),
        for (final MapEntry(key: day, value: entries) in _byDay(
          library.entries,
        ).entries) ...<Widget>[
          SliverToBoxAdapter(
            child: Padding(
              padding: const EdgeInsets.fromLTRB(2, 0, 2, 10),
              child: Text(
                _dayLabel(context, day),
                style: TextStyle(
                  color: _textSecondary,
                  fontSize: 13,
                  fontWeight: FontWeight.w700,
                ),
              ),
            ),
          ),
          if (entries.where((entry) => entry.isPicture).toList()
              case final pictures when pictures.isNotEmpty)
            SliverPadding(
              padding: const EdgeInsets.only(bottom: 14),
              sliver: SliverGrid.builder(
                gridDelegate: const SliverGridDelegateWithMaxCrossAxisExtent(
                  maxCrossAxisExtent: 240,
                  mainAxisExtent: 198,
                  mainAxisSpacing: 12,
                  crossAxisSpacing: 12,
                ),
                itemCount: pictures.length,
                itemBuilder: (_, index) => _LibraryTile(
                  controller: controller,
                  entry: pictures[index],
                  selected: pictures[index].id == selected?.id,
                  onPressed: () => onPressed(pictures[index]),
                ),
              ),
            ),
          if (entries.where((entry) => !entry.isPicture).toList()
              case final others when others.isNotEmpty)
            _LibraryRows(
              controller: controller,
              entries: others,
              selected: selected,
              onPressed: onPressed,
            ),
          const SliverToBoxAdapter(child: SizedBox(height: 22)),
        ],
        SliverList.builder(
          itemCount: 1,
          itemBuilder: (_, _) => _LibraryEnd(
            key: ValueKey<String>(library.next),
            controller: controller,
          ),
        ),
      ],
    );
  }
}

/// What follows the last entry: the next ones as soon as it comes into view,
/// or why there are none.
class _LibraryEnd extends StatefulWidget {
  const _LibraryEnd({super.key, required this.controller});

  final NeoAgentController controller;

  @override
  State<_LibraryEnd> createState() => _LibraryEndState();
}

class _LibraryEndState extends State<_LibraryEnd> {
  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (mounted) unawaited(widget.controller.library.loadMore());
    });
  }

  @override
  Widget build(BuildContext context) {
    final library = widget.controller.library;
    if (library.error case final error?) {
      return _LoadError(
        message: widget.controller.friendlyErrorMessage(error),
        onRetry: () =>
            unawaited(library.hasMore ? library.loadMore() : library.load()),
      );
    }
    if (library.hasMore || !library.loaded) return const _LoadingPlaceholder();
    if (library.entries.isNotEmpty) return const SizedBox.shrink();
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: 48),
      child: Column(
        children: <Widget>[
          _EmptyState(
            title: library.isNarrowed
                ? appStrings.libraryNoMatch
                : appStrings.libraryEmpty,
            subtitle: library.isNarrowed
                ? appStrings.libraryNoMatchBody
                : appStrings.libraryEmptyBody,
          ),
          if (library.isNarrowed)
            Padding(
              padding: const EdgeInsets.only(top: 14),
              child: OutlinedButton(
                onPressed: () => unawaited(library.showEverything()),
                child: Text(appStrings.libraryShowEverything),
              ),
            ),
        ],
      ),
    );
  }
}

/// Why the files of a computer cannot be opened now.
class _ComputerNote extends StatelessWidget {
  const _ComputerNote({required this.controller, required this.computer});

  final NeoAgentController controller;
  final LibraryComputer computer;

  @override
  Widget build(BuildContext context) {
    final name = controller.computerName(computer.id);
    return _InlineNote(
      icon: Icons.power_settings_new_rounded,
      color: _warning,
      message: computer.isPrivate
          ? appStrings.libraryComputerPrivate(name)
          : computer.state == 'off'
          ? appStrings.libraryComputerOff(name)
          : appStrings.libraryComputerAway(name),
    );
  }
}

/// A picture of the server in Flutter's own cache, so that scrolling back does
/// not load it again. [changed] tells two versions of the same file apart.
@immutable
class _LibraryImage extends ImageProvider<_LibraryImage> {
  const _LibraryImage(this.controller, this.path, this.changed);

  final NeoAgentController controller;
  final String path;
  final DateTime changed;

  @override
  Future<_LibraryImage> obtainKey(ImageConfiguration configuration) =>
      SynchronousFuture<_LibraryImage>(this);

  @override
  ImageStreamCompleter loadImage(
    _LibraryImage key,
    ImageDecoderCallback decode,
  ) => MultiFrameImageStreamCompleter(codec: _load(decode), scale: 1);

  Future<ui.Codec> _load(ImageDecoderCallback decode) async {
    try {
      final bytes = await controller.fetchLibraryBytes(path);
      return await decode(await ui.ImmutableBuffer.fromUint8List(bytes));
    } catch (_) {
      // Asked for again, it may be there.
      scheduleMicrotask(() => PaintingBinding.instance.imageCache.evict(this));
      rethrow;
    }
  }

  @override
  bool operator ==(Object other) =>
      other is _LibraryImage && other.path == path && other.changed == changed;

  @override
  int get hashCode => Object.hash(path, changed);
}

/// The small picture of an entry, or what stands for one there is none of.
class _LibraryThumbnail extends StatelessWidget {
  const _LibraryThumbnail({required this.controller, required this.entry});

  final NeoAgentController controller;
  final LibraryEntry entry;

  @override
  Widget build(BuildContext context) {
    final icon = Center(
      child: Icon(_libraryIcon(entry), size: 34, color: _textMuted),
    );
    return ColoredBox(
      color: _bgTertiary,
      child: entry.preview.isEmpty || !controller.library.isWithinReach(entry)
          ? icon
          : Image(
              image: _LibraryImage(controller, entry.preview, entry.at),
              fit: BoxFit.cover,
              alignment: Alignment.topCenter,
              gaplessPlayback: true,
              excludeFromSemantics: true,
              errorBuilder: (_, _, _) => icon,
            ),
    );
  }
}

/// What an entry says under its title: when, and where it is from, unless that
/// is the same for all that is shown. In a folder the day is not known.
String _libraryOrigin(
  BuildContext context,
  NeoAgentController controller,
  LibraryEntry entry, {
  bool inFolder = false,
}) {
  final words = MaterialLocalizations.of(context);
  final host = Uri.tryParse(entry.url)?.host ?? '';
  final library = controller.library;
  final computer = library.computers.length > 1 && library.device.isEmpty
      ? controller.computerName(entry.device)
      : '';
  return <String>[
    if (inFolder)
      words.formatShortDate(entry.at)
    else
      words.formatTimeOfDay(
        TimeOfDay.fromDateTime(entry.at),
        alwaysUse24HourFormat: MediaQuery.alwaysUse24HourFormatOf(context),
      ),
    if (entry.type == LibraryType.folder && entry.count > 0)
      appStrings.libraryChangedFiles(entry.count),
    if (host.isNotEmpty && !entry.title.startsWith(host)) host,
    if (entry.type == LibraryType.file) _formatBytes(entry.size),
    if (computer.isNotEmpty && !inFolder) computer,
    if (entry.chat case final chat?
        when library.chat == null && chat.title != entry.title)
      chat.title,
  ].join(' · ');
}

class _LibraryTile extends StatelessWidget {
  const _LibraryTile({
    required this.controller,
    required this.entry,
    required this.selected,
    required this.onPressed,
  });

  final NeoAgentController controller;
  final LibraryEntry entry;
  final bool selected;
  final VoidCallback onPressed;

  @override
  Widget build(BuildContext context) => Material(
    color: _bgCard,
    clipBehavior: Clip.antiAlias,
    shape: RoundedRectangleBorder(
      borderRadius: BorderRadius.circular(AppRadius.card),
      side: BorderSide(
        color: selected ? _accent : _border,
        width: selected ? 1.5 : 1,
      ),
    ),
    child: InkWell(
      onTap: onPressed,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: <Widget>[
          Expanded(
            child: Stack(
              fit: StackFit.expand,
              children: <Widget>[
                _LibraryThumbnail(controller: controller, entry: entry),
                if (entry.isSeries)
                  Positioned(
                    top: 8,
                    right: 8,
                    child: _SeriesBadge(count: entry.count),
                  ),
              ],
            ),
          ),
          Padding(
            padding: const EdgeInsets.fromLTRB(12, 9, 12, 10),
            child: _LibraryWords(controller: controller, entry: entry),
          ),
        ],
      ),
    ),
  );
}

/// How many pictures stand behind one tile.
class _SeriesBadge extends StatelessWidget {
  const _SeriesBadge({required this.count});

  final int count;

  @override
  Widget build(BuildContext context) => Container(
    padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 4),
    decoration: BoxDecoration(
      color: const Color(0xB8080C09),
      borderRadius: BorderRadius.circular(AppRadius.pill),
    ),
    child: Row(
      mainAxisSize: MainAxisSize.min,
      children: <Widget>[
        const Icon(Icons.filter_none_rounded, size: 12, color: Colors.white),
        const SizedBox(width: 5),
        Text(
          '$count',
          style: const TextStyle(
            color: Colors.white,
            fontSize: 11.5,
            fontWeight: FontWeight.w700,
          ),
        ),
      ],
    ),
  );
}

class _LibraryWords extends StatelessWidget {
  const _LibraryWords({
    required this.controller,
    required this.entry,
    this.inFolder = false,
  });

  final NeoAgentController controller;
  final LibraryEntry entry;
  final bool inFolder;

  @override
  Widget build(BuildContext context) => Column(
    crossAxisAlignment: CrossAxisAlignment.start,
    children: <Widget>[
      Text(
        entry.title,
        maxLines: 1,
        overflow: TextOverflow.ellipsis,
        style: TextStyle(
          color: _textPrimary,
          fontSize: 13.5,
          fontWeight: FontWeight.w600,
        ),
      ),
      const SizedBox(height: 2),
      Text(
        _libraryOrigin(context, controller, entry, inFolder: inFolder),
        maxLines: 1,
        overflow: TextOverflow.ellipsis,
        style: TextStyle(color: _textMuted, fontSize: 12),
      ),
    ],
  );
}

/// Entries as the rows of one card.
class _LibraryRows extends StatelessWidget {
  const _LibraryRows({
    required this.controller,
    required this.entries,
    required this.selected,
    required this.onPressed,
    this.inFolder = false,
  });

  final NeoAgentController controller;
  final List<LibraryEntry> entries;
  final LibraryEntry? selected;
  final ValueChanged<LibraryEntry> onPressed;

  /// Whether they are the files of one folder, not of one day.
  final bool inFolder;

  @override
  Widget build(BuildContext context) => DecoratedSliver(
    decoration: BoxDecoration(
      color: _bgCard,
      borderRadius: BorderRadius.circular(AppRadius.card),
      border: Border.all(color: _border),
    ),
    sliver: SliverPadding(
      padding: const EdgeInsets.all(5),
      sliver: SliverList.builder(
        itemCount: entries.length,
        itemBuilder: (context, index) {
          final entry = entries[index];
          return Material(
            color: entry.id == selected?.id ? _accentMuted : Colors.transparent,
            borderRadius: BorderRadius.circular(AppRadius.control),
            child: InkWell(
              borderRadius: BorderRadius.circular(AppRadius.control),
              onTap: () => onPressed(entry),
              child: Padding(
                padding: const EdgeInsets.symmetric(
                  horizontal: 10,
                  vertical: 8,
                ),
                child: Row(
                  children: <Widget>[
                    SizedBox.square(
                      dimension: 36,
                      child: ClipRRect(
                        borderRadius: BorderRadius.circular(AppRadius.tag),
                        child: entry.isPicture
                            ? _LibraryThumbnail(
                                controller: controller,
                                entry: entry,
                              )
                            : ColoredBox(
                                color: _bgTertiary,
                                child: Icon(
                                  _libraryIcon(entry),
                                  size: 18,
                                  color: _textSecondary,
                                ),
                              ),
                      ),
                    ),
                    const SizedBox(width: 12),
                    Expanded(
                      child: _LibraryWords(
                        controller: controller,
                        entry: entry,
                        inFolder: inFolder,
                      ),
                    ),
                    _LibraryQuickAction(controller: controller, entry: entry),
                  ],
                ),
              ),
            ),
          );
        },
      ),
    ),
  );
}

/// What is most often wanted of a row, in one press.
class _LibraryQuickAction extends StatelessWidget {
  const _LibraryQuickAction({required this.controller, required this.entry});

  final NeoAgentController controller;
  final LibraryEntry entry;

  @override
  Widget build(BuildContext context) {
    if (entry.url.isNotEmpty) {
      return _LibraryButton(
        controller: controller,
        icon: Icons.open_in_new_rounded,
        label: appStrings.open,
        compact: true,
        onPressed: () => controller.openElsewhere(entry),
      );
    }
    if (entry.name.isEmpty ||
        entry.type == LibraryType.folder ||
        !controller.library.isWithinReach(entry)) {
      return const SizedBox.shrink();
    }
    return _LibraryButton(
      controller: controller,
      icon: Icons.download_rounded,
      label: appStrings.libraryDownload,
      compact: true,
      onPressed: () => controller.downloadLibraryEntry(entry),
    );
  }
}

/// A button for something that takes a moment and can fail.
class _LibraryButton extends StatefulWidget {
  const _LibraryButton({
    required this.controller,
    required this.icon,
    required this.label,
    required this.onPressed,
    this.primary = false,
    this.compact = false,
  });

  final NeoAgentController controller;
  final IconData icon;
  final String label;
  final Future<void> Function() onPressed;
  final bool primary;

  /// Shows the icon alone.
  final bool compact;

  @override
  State<_LibraryButton> createState() => _LibraryButtonState();
}

class _LibraryButtonState extends State<_LibraryButton> {
  bool _busy = false;

  Future<void> _press() async {
    setState(() => _busy = true);
    try {
      await widget.onPressed();
    } catch (error) {
      if (mounted) {
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(content: Text(widget.controller.libraryError(error))),
        );
      }
    }
    if (mounted) setState(() => _busy = false);
  }

  @override
  Widget build(BuildContext context) {
    final icon = _busy
        ? const SizedBox.square(
            dimension: 17,
            child: CircularProgressIndicator(strokeWidth: 2),
          )
        : Icon(widget.icon, size: 18);
    final onPressed = _busy ? null : _press;
    if (widget.compact) {
      return IconButton(
        tooltip: widget.label,
        color: _textSecondary,
        onPressed: onPressed,
        icon: icon,
      );
    }
    return widget.primary
        ? FilledButton.icon(
            onPressed: onPressed,
            icon: icon,
            label: Text(widget.label),
          )
        : OutlinedButton.icon(
            onPressed: onPressed,
            icon: icon,
            label: Text(widget.label),
          );
  }
}
