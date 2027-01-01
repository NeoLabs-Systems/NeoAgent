import 'package:flutter/foundation.dart';

/// What an entry is. The server may know more types than this app; those are
/// shown like files.
enum LibraryType { artifact, canvas, file, folder, link, page, table, chart }

/// What the library can be narrowed to.
enum LibraryKind { all, image, file, link }

typedef LibraryChat = ({String id, String title});

/// Something an agent made, captured or mentioned.
class LibraryEntry {
  const LibraryEntry({
    required this.id,
    required this.type,
    required this.kind,
    required this.title,
    required this.at,
    this.name = '',
    this.contentType = '',
    this.size = 0,
    this.agentId = '',
    this.chat,
    this.device = '',
    this.path = '',
    this.content = '',
    this.preview = '',
    this.text = '',
    this.url = '',
    this.canvasKind = '',
    this.canvasId = '',
    this.count = 0,
  });

  factory LibraryEntry.fromJson(Map<String, dynamic> json) {
    String text(String key) => json[key]?.toString() ?? '';
    final chat = json['chat'];
    return LibraryEntry(
      id: text('id'),
      type: LibraryType.values.asNameMap()[text('type')] ?? LibraryType.file,
      kind: LibraryKind.values.asNameMap()[text('kind')] ?? LibraryKind.file,
      title: text('title'),
      at: DateTime.tryParse(text('at'))?.toLocal() ?? DateTime(1970),
      name: text('name'),
      contentType: text('contentType').split(';').first.trim(),
      size: (json['size'] as num?)?.toInt() ?? 0,
      agentId: text('agentId'),
      chat: chat is Map
          ? (
              id: chat['id']?.toString() ?? '',
              title: chat['title']?.toString() ?? '',
            )
          : null,
      device: text('device'),
      path: text('path'),
      content: text('content'),
      preview: text('preview'),
      text: text('text'),
      url: text('url'),
      canvasKind: text('canvas'),
      canvasId: text('canvasId'),
      count: (json['count'] as num?)?.toInt() ?? 0,
    );
  }

  final String id;
  final LibraryType type;
  final LibraryKind kind;
  final String title;

  /// When it was made, changed or mentioned.
  final DateTime at;

  /// The file name to save it under.
  final String name;
  final String contentType;
  final int size;
  final String agentId;

  /// Where it came up.
  final LibraryChat? chat;

  /// The computer it is from, and where a file is in its workspace.
  final String device;
  final String path;

  /// The address of its bytes, and that of a small picture of it.
  final String content;
  final String preview;

  /// What is written in the chat and nowhere else.
  final String text;

  /// Where a link leads.
  final String url;
  final String canvasKind;
  final String canvasId;

  /// How many there are, when several are shown as one entry.
  final int count;

  bool get isPicture => kind == LibraryKind.image;

  /// Whether it is still where the agent left it, and needs that computer.
  bool get isInWorkspace =>
      type == LibraryType.file || type == LibraryType.folder;

  /// Whether several pictures of the same thing stand behind it.
  bool get isSeries => type == LibraryType.artifact && count > 1;

  /// The folder of a workspace it is in; a folder is its own.
  String get folder {
    if (type == LibraryType.folder) return path;
    final end = path.lastIndexOf('/');
    return end < 0 ? '' : path.substring(0, end);
  }
}

/// A computer with a workspace.
class LibraryComputer {
  const LibraryComputer({
    required this.id,
    this.state = 'on',
    this.isPrivate = false,
  });

  factory LibraryComputer.fromJson(Map<String, dynamic> json) =>
      LibraryComputer(
        id: json['id']?.toString() ?? '',
        state: json['state']?.toString() ?? '',
        isPrivate: json['private'] == true,
      );

  final String id;

  /// `on`, `off` for one that NeoAgent can start, or `away`.
  final String state;

  /// Its owner keeps its files to themselves.
  final bool isPrivate;

  bool get isOpen => state == 'on' && !isPrivate;
}

typedef LibraryAnswer = Future<Map<String, dynamic>> Function(String path);

/// The list of the Library page: what it is narrowed to and what is loaded of
/// it so far, newest first.
class Library extends ChangeNotifier {
  Library(this._get);

  static const int _pageSize = 40;
  static const int _largestPage = 100;

  final LibraryAnswer _get;

  LibraryKind kind = LibraryKind.all;
  String text = '';
  String agentId = '';
  String device = '';

  /// The one chat that is looked at, or none.
  LibraryChat? chat;

  List<LibraryEntry> entries = const <LibraryEntry>[];
  List<LibraryComputer> computers = const <LibraryComputer>[];
  Object? error;

  /// Whether the server has answered yet.
  bool loaded = false;
  bool loading = false;

  /// Where the next page starts, empty when everything is loaded.
  String next = '';

  /// Counts the questions, so that a late answer to an old one is ignored.
  int _question = 0;

  bool get hasMore => next.isNotEmpty;

  bool get isNarrowed =>
      kind != LibraryKind.all ||
      text.isNotEmpty ||
      agentId.isNotEmpty ||
      device.isNotEmpty ||
      chat != null;

  LibraryComputer? computer(String id) =>
      computers.where((computer) => computer.id == id).firstOrNull;

  /// Whether an entry can be opened now. What is in a workspace needs its
  /// computer; everything else is on the server.
  bool isWithinReach(LibraryEntry entry) =>
      !entry.isInWorkspace || (computer(entry.device)?.isOpen ?? false);

  /// Narrows the list; what is not given stays as it is.
  Future<void> narrow({
    LibraryKind? kind,
    String? text,
    String? agentId,
    String? device,
  }) {
    this.kind = kind ?? this.kind;
    this.text = text ?? this.text;
    this.agentId = agentId ?? this.agentId;
    this.device = device ?? this.device;
    return load();
  }

  /// Looks at what came up in [chat] only, or at everything again.
  Future<void> showChat(LibraryChat? chat) {
    if (chat != null) _showEverything();
    this.chat = chat;
    return load();
  }

  Future<void> showEverything() {
    _showEverything();
    return load();
  }

  void _showEverything() {
    kind = LibraryKind.all;
    text = agentId = device = '';
    chat = null;
  }

  /// Loads the list from its start. What is there stays until the answer comes.
  Future<void> load() => _ask(first: true);

  Future<void> loadMore() async {
    if (hasMore && !loading) await _ask(first: false);
  }

  /// Something new may be there. Without anyone looking it can wait until the
  /// page is opened, which loads it anyway.
  void outdated() {
    if (hasListeners) load();
  }

  Future<void> _ask({required bool first}) async {
    final question = ++_question;
    loading = true;
    error = null;
    notifyListeners();
    try {
      final answer = await _get(
        Uri(
          path: '/api/library',
          queryParameters: <String, String>{
            if (kind != LibraryKind.all) 'kind': kind.name,
            if (text.isNotEmpty) 'q': text,
            if (agentId.isNotEmpty) 'agentId': agentId,
            if (device.isNotEmpty) 'device': device,
            if (chat case final chat?) 'conversationId': chat.id,
            if (!first) 'after': next,
            // Loading again must not take away what was scrolled to.
            'limit':
                '${first ? entries.length.clamp(_pageSize, _largestPage) : _pageSize}',
          },
        ).toString(),
      );
      if (question != _question) return;
      final known = <String>{
        if (!first)
          for (final entry in entries) entry.id,
      };
      entries = <LibraryEntry>[
        if (!first) ...entries,
        // The same link can come up in many messages.
        for (final entry in _entries(answer))
          if (known.add(entry.id)) entry,
      ];
      next = answer['next']?.toString() ?? '';
      if (first) {
        computers = <LibraryComputer>[
          for (final computer in answer['computers'] as List? ?? const [])
            if (computer is Map<String, dynamic>)
              LibraryComputer.fromJson(computer),
        ];
      }
      loaded = true;
    } catch (caught) {
      if (question != _question) return;
      error = caught;
    }
    loading = false;
    notifyListeners();
  }

  /// All the pictures that stand behind an entry, the newest first.
  Future<List<LibraryEntry>> series(LibraryEntry entry) async => _entries(
    await _get(
      '/api/library/series/${Uri.encodeComponent(entry.id.split(':').last)}',
    ),
  );

  /// What is in a folder of a workspace, '' being the workspace itself.
  Future<List<LibraryEntry>> folder(String device, String path) async =>
      _entries(
        await _get(
          Uri(
            path: '/api/library/folder',
            queryParameters: <String, String>{'device': device, 'path': path},
          ).toString(),
        ),
      );

  /// The file an answer of a run names by [path]: where it is in the workspace,
  /// or the address of one the server keeps.
  Future<LibraryEntry> named(String path, {required String runId}) async =>
      LibraryEntry.fromJson(
        await _get(
          Uri(
            path: '/api/library/named',
            queryParameters: <String, String>{'run': runId, 'path': path},
          ).toString(),
        ),
      );

  static List<LibraryEntry> _entries(Map<String, dynamic> answer) =>
      <LibraryEntry>[
        for (final item in answer['items'] as List? ?? const [])
          if (item is Map<String, dynamic>) LibraryEntry.fromJson(item),
      ];

  /// Forgets everything, for the next account.
  void clear() {
    _question++;
    _showEverything();
    entries = const <LibraryEntry>[];
    computers = const <LibraryComputer>[];
    error = null;
    loaded = loading = false;
    next = '';
    notifyListeners();
  }
}
