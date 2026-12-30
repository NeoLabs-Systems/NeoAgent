part of 'main.dart';

// ─── Library ───────────────────────────────────────────────────────────────
//
// What agents made, captured or mentioned, from every chat and computer. The
// server knows what there is and where; nothing is copied to show it here.

extension NeoAgentLibrary on NeoAgentController {
  void listenToLibrary(io.Socket socket) =>
      socket.on('library:changed', (_) => library.outdated());

  /// Shows what came up in one chat.
  void openLibraryOf(ChatSummary chat) {
    unawaited(library.showChat((id: chat.id, title: chatTitle(chat))));
    setSelectedSection(AppSection.library);
  }

  /// What the user calls a computer, empty for one that was removed.
  String computerName(String target) => switch (target) {
    'cloud' => appStrings.cloudComputer,
    'sandbox' => appStrings.sandboxName,
    _ =>
      computerDevices
              .where((device) => device.target == target)
              .firstOrNull
              ?.label ??
          '',
  };

  Future<Uint8List> fetchLibraryBytes(String path) =>
      _backendClient.fetchBinary(backendUrl, path);

  /// Why something of the library could not be opened, in the app's language.
  String libraryError(Object error) => switch (error) {
    BackendException(code: 'LIBRARY_FILE_GONE') => appStrings.libraryFileGone,
    BackendException(code: 'LIBRARY_COMPUTER_OFF') =>
      appStrings.libraryComputerOutOfReach,
    _ => friendlyErrorMessage(error),
  };

  // ── What can be done with an entry ──

  /// Whether another app can show the entry. Files that a computer would run
  /// instead of show are only for saving.
  bool canOpenElsewhere(LibraryEntry entry) {
    if (entry.url.isNotEmpty) return true;
    if (entry.content.isEmpty) return false;
    final type = entry.contentType;
    final shown =
        type == 'application/pdf' ||
        type.startsWith('audio/') ||
        type.startsWith('video/') ||
        type.startsWith('image/');
    if (kIsWeb) return shown;
    final document =
        type.startsWith('application/vnd.openxmlformats-officedocument.') ||
        type.startsWith('application/vnd.oasis.opendocument.');
    return (shown || document) &&
        const <TargetPlatform>{
          TargetPlatform.macOS,
          TargetPlatform.windows,
          TargetPlatform.linux,
        }.contains(defaultTargetPlatform);
  }

  /// Opens a link or a page in the browser, and a file in the app the computer
  /// has for it.
  Future<void> openElsewhere(LibraryEntry entry) async {
    final Uri address;
    if (entry.url.isNotEmpty) {
      address = _backendClient.resolveAssetUri(backendUrl, entry.url);
    } else if (kIsWeb) {
      address = _backendClient.resolveAssetUri(backendUrl, entry.content);
    } else {
      final file = await _fetchLibraryFile(entry);
      address = await keepTemporaryFile(
        fileName: file.filename,
        bytes: file.bytes,
      );
    }
    await url_launcher.launchUrl(
      address,
      mode: url_launcher.LaunchMode.externalApplication,
    );
  }

  Future<void> downloadLibraryEntry(LibraryEntry entry) async {
    final file = await _fetchLibraryFile(entry);
    await saveBytesFile(
      fileName: file.filename,
      bytes: file.bytes,
      mimeType: file.mimeType,
      dialogTitle: entry.title,
    );
  }

  Future<NeoDownload> _fetchLibraryFile(LibraryEntry entry) async {
    if (entry.content.isEmpty) {
      return NeoDownload(
        bytes: utf8.encode(entry.text),
        filename: entry.name,
        mimeType: entry.contentType,
      );
    }
    final address = Uri.parse(entry.content);
    return _backendClient.fetchFile(
      backendUrl,
      address
          .replace(
            queryParameters: <String, String>{
              ...address.queryParameters,
              'download': '1',
            },
          )
          .toString(),
      fallbackName: entry.name,
    );
  }

  /// Whether the chat an entry came up in can be opened. That of an agent in a
  /// room is not a chat of its own.
  bool canOpenChatOf(LibraryEntry entry) => chats[entry.chat?.id] != null;

  /// Opens a canvas beside its chat, or in the browser when that chat is gone.
  Future<void> openCanvasOf(LibraryEntry entry) async {
    final canvas = canvases[entry.canvasId];
    if (canvas == null) return;
    if (!canOpenChatOf(entry)) return openCanvasInBrowser(canvas);
    await openChatById(entry.chat!.id);
    openCanvasHere(canvas.id);
  }
}

/// A folder of a workspace that is looked at.
typedef _LibraryPlace = ({String device, String path});

class LibraryPanel extends StatefulWidget {
  const LibraryPanel({super.key, required this.controller});

  final NeoAgentController controller;

  @override
  State<LibraryPanel> createState() => _LibraryPanelState();
}

class _LibraryPanelState extends State<LibraryPanel> {
  /// From this width on, what is selected is shown beside the list.
  static const double _besideFrom = 940;
  static const double _previewWidth = 380;

  late final Library _library = widget.controller.library;
  late final TextEditingController _search = TextEditingController(
    text: _library.text,
  );
  Timer? _typing;
  LibraryEntry? _selected;
  _LibraryPlace? _place;

  /// Goes up to read the folder again.
  int _folderRound = 0;

  @override
  void initState() {
    super.initState();
    _library.addListener(_libraryChanged);
    unawaited(_library.load());
  }

  @override
  void dispose() {
    _library.removeListener(_libraryChanged);
    _typing?.cancel();
    _search.dispose();
    super.dispose();
  }

  void _libraryChanged() {
    // The list can be narrowed from elsewhere, such as the menu of a chat.
    if (_typing == null && _search.text != _library.text) {
      _search.text = _library.text;
      _place = null;
    }
    setState(() {
      // What is selected may have changed since.
      _selected =
          _library.entries
              .where((entry) => entry.id == _selected?.id)
              .firstOrNull ??
          _selected;
    });
  }

  void _searchFor(String text) {
    _typing?.cancel();
    _typing = Timer(const Duration(milliseconds: 250), () {
      _typing = null;
      unawaited(_library.narrow(text: text.trim()));
    });
    setState(() => _place = null);
  }

  void _clearSearch() {
    _typing?.cancel();
    _typing = null;
    _search.clear();
    unawaited(_library.narrow(text: ''));
  }

  void _show(LibraryEntry entry, {required bool beside}) {
    if (entry.type == LibraryType.folder && _place != null) {
      return _goTo((device: entry.device, path: entry.path));
    }
    if (beside) {
      setState(() => _selected = _selected?.id == entry.id ? null : entry);
      return;
    }
    unawaited(
      Navigator.of(context).push<void>(
        MaterialPageRoute<void>(
          fullscreenDialog: true,
          builder: (context) => Scaffold(
            backgroundColor: _bgPrimary,
            body: SafeArea(
              child: _LibraryPreview(
                controller: widget.controller,
                entry: entry,
                onClose: () => Navigator.of(context).pop(),
                onLeave: () => Navigator.of(context).pop(),
                onShowInWorkspace: (place) {
                  Navigator.of(context).pop();
                  _goTo(place);
                },
              ),
            ),
          ),
        ),
      ),
    );
  }

  void _goTo(_LibraryPlace? place) => setState(() => _place = place);

  void _refresh() {
    if (_place == null) {
      unawaited(_library.load());
    } else {
      setState(() => _folderRound++);
    }
  }

  @override
  Widget build(BuildContext context) => LayoutBuilder(
    builder: (context, constraints) {
      final beside = constraints.maxWidth >= _besideFrom;
      final selected = beside ? _selected : null;
      final place = _place;
      return Row(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: <Widget>[
          Expanded(
            child: CustomScrollView(
              slivers: <Widget>[
                SliverPadding(
                  padding: _pagePadding(context).copyWith(bottom: 0),
                  sliver: SliverList.list(
                    children: <Widget>[
                      _LibraryHead(
                        library: _library,
                        search: _search,
                        onSearch: _searchFor,
                        onClear: _clearSearch,
                        onRefresh: _refresh,
                      ),
                      _LibraryFilters(
                        controller: widget.controller,
                        browsing: place != null,
                        onNarrowed: () => _goTo(null),
                        onBrowse: (device) => _goTo((device: device, path: '')),
                      ),
                      if (widget.controller.errorMessage case final error?)
                        Padding(
                          padding: const EdgeInsets.only(top: 14),
                          child: _InlineError(
                            message: error,
                            onDismiss: widget.controller.clearInlineError,
                          ),
                        ),
                    ],
                  ),
                ),
                SliverPadding(
                  padding: _pagePadding(context).copyWith(top: 18),
                  sliver: place == null
                      ? _LibraryList(
                          controller: widget.controller,
                          selected: selected,
                          onPressed: (entry) => _show(entry, beside: beside),
                        )
                      : _LibraryFolder(
                          key: ValueKey<Object>((place, _folderRound)),
                          controller: widget.controller,
                          place: place,
                          selected: selected,
                          onPressed: (entry) => _show(entry, beside: beside),
                          onGoTo: _goTo,
                        ),
                ),
              ],
            ),
          ),
          if (selected != null)
            Container(
              width: _previewWidth,
              decoration: BoxDecoration(
                color: _bgSecondary,
                border: Border(left: BorderSide(color: _border)),
              ),
              child: _LibraryPreview(
                controller: widget.controller,
                entry: selected,
                onClose: () => setState(() => _selected = null),
                onShowInWorkspace: _goTo,
              ),
            ),
        ],
      );
    },
  );
}

class _LibraryHead extends StatelessWidget {
  const _LibraryHead({
    required this.library,
    required this.search,
    required this.onSearch,
    required this.onClear,
    required this.onRefresh,
  });

  final Library library;
  final TextEditingController search;
  final ValueChanged<String> onSearch;
  final VoidCallback onClear;
  final VoidCallback onRefresh;

  @override
  Widget build(BuildContext context) {
    final field = _SearchField(
      controller: search,
      hintText: appStrings.librarySearch,
      onChanged: onSearch,
      onClear: onClear,
    );
    final compact = MediaQuery.sizeOf(context).width < 760;
    return _PageTitle(
      title: appStrings.library,
      subtitle: appStrings.librarySubtitle,
      trailing: Row(
        mainAxisSize: MainAxisSize.min,
        children: <Widget>[
          if (compact)
            Expanded(child: field)
          else
            SizedBox(width: 280, child: field),
          const SizedBox(width: 6),
          _RefreshButton(busy: library.loading, onPressed: onRefresh),
        ],
      ),
    );
  }
}

/// The one row the list is narrowed with. The computers and agents are there
/// when there is a choice.
class _LibraryFilters extends StatelessWidget {
  const _LibraryFilters({
    required this.controller,
    required this.browsing,
    required this.onNarrowed,
    required this.onBrowse,
  });

  final NeoAgentController controller;

  /// Whether a folder is shown, which nothing here narrows.
  final bool browsing;
  final VoidCallback onNarrowed;
  final ValueChanged<String> onBrowse;

  static String _kindLabel(LibraryKind kind) => switch (kind) {
    LibraryKind.all => appStrings.all,
    LibraryKind.image => appStrings.libraryImages,
    LibraryKind.file => appStrings.files,
    LibraryKind.link => appStrings.libraryLinks,
  };

  /// Why the files of a computer cannot be opened now, in a word or two.
  static String? _stateLabel(LibraryComputer computer) {
    if (computer.isPrivate) return appStrings.libraryFilesPrivate;
    return switch (computer.state) {
      'on' => null,
      'off' => appStrings.off,
      _ => appStrings.devicesStatusOffline,
    };
  }

  void _narrow({LibraryKind? kind, String? agentId, String? device}) {
    onNarrowed();
    unawaited(
      controller.library.narrow(kind: kind, agentId: agentId, device: device),
    );
  }

  @override
  Widget build(BuildContext context) {
    final library = controller.library;
    final agents = controller.agentProfiles;
    final computer = library.computer(library.device);
    final chat = library.chat;
    final kinds = _ToolsChipBar<LibraryKind>(
      options: LibraryKind.values,
      selected: browsing ? null : library.kind,
      label: _kindLabel,
      onSelected: (kind) => _narrow(kind: kind),
    );
    final others = <Widget>[
      if (chat != null)
        _ToolsChip(
          icon: Icons.chat_bubble_outline,
          label: chat.title,
          selected: true,
          trailingIcon: Icons.close_rounded,
          onTap: () {
            onNarrowed();
            unawaited(library.showChat(null));
          },
        ),
      if (library.computers.length > 1)
        _LibraryMenu(
          icon: Icons.devices_other_outlined,
          everything: appStrings.libraryAllComputers,
          selected: library.device,
          options: <_LibraryMenuOption>[
            for (final computer in library.computers)
              if (controller.computerName(computer.id) case final name
                  when name.isNotEmpty)
                (id: computer.id, label: name, note: _stateLabel(computer)),
          ],
          onSelected: (device) => _narrow(device: device),
        ),
      if (computer != null && computer.isOpen)
        _ToolsChip(
          icon: Icons.folder_open_outlined,
          label: appStrings.libraryBrowseFiles,
          selected: browsing,
          onTap: () => onBrowse(computer.id),
        ),
      // A chat has the one agent.
      if (agents.length > 1 && chat == null)
        _LibraryMenu(
          icon: Icons.smart_toy_outlined,
          everything: appStrings.settingsScopeAllAgents,
          selected: library.agentId,
          options: <_LibraryMenuOption>[
            for (final agent in agents)
              (id: agent.id, label: agent.displayName, note: null),
          ],
          onSelected: (agent) => _narrow(agentId: agent),
        ),
    ];
    // On a phone all of it is one row to swipe through.
    if (MediaQuery.sizeOf(context).width < 760) {
      return SingleChildScrollView(
        scrollDirection: Axis.horizontal,
        child: Row(spacing: 6, children: <Widget>[kinds, ...others]),
      );
    }
    return Wrap(
      alignment: WrapAlignment.spaceBetween,
      spacing: 16,
      runSpacing: 8,
      children: <Widget>[
        kinds,
        Wrap(spacing: 6, runSpacing: 8, children: others),
      ],
    );
  }
}

typedef _LibraryMenuOption = ({String id, String label, String? note});

/// A menu to choose one thing or, with '', everything.
class _LibraryMenu extends StatelessWidget {
  const _LibraryMenu({
    required this.icon,
    required this.everything,
    required this.options,
    required this.selected,
    required this.onSelected,
  });

  final IconData icon;
  final String everything;
  final List<_LibraryMenuOption> options;
  final String selected;
  final ValueChanged<String> onSelected;

  @override
  Widget build(BuildContext context) {
    final chosen = options.where((option) => option.id == selected).firstOrNull;
    return MenuAnchor(
      menuChildren: <Widget>[
        for (final option in <_LibraryMenuOption>[
          (id: '', label: everything, note: null),
          ...options,
        ])
          MenuItemButton(
            leadingIcon: Icon(
              Icons.check_rounded,
              size: 17,
              color: option.id == selected ? _accent : Colors.transparent,
            ),
            trailingIcon: option.note == null
                ? null
                : Text(
                    option.note!,
                    style: TextStyle(color: _textMuted, fontSize: 12),
                  ),
            onPressed: () => onSelected(option.id),
            child: Text(option.label),
          ),
      ],
      builder: (context, menu, _) => _ToolsChip(
        icon: icon,
        label: chosen?.label ?? everything,
        selected: chosen != null,
        trailingIcon: Icons.expand_more_rounded,
        onTap: () => menu.isOpen ? menu.close() : menu.open(),
      ),
    );
  }
}
