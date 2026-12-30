/// What a chat is doing, as the server reports it.
enum ChatState {
  idle,

  /// Work goes on that the user need not wait for.
  background,
  running,

  /// The agent asked something and waits for the answer.
  question,

  /// A tool call waits for the user's approval.
  approval;

  static ChatState parse(Object? name) =>
      values.where((state) => state.name == name).firstOrNull ?? idle;

  bool get waitsForUser => this == question || this == approval;
}

/// One of an agent's chats in the list: a chat of the app, or one on a
/// messenger that the app only shows.
class ChatSummary {
  const ChatSummary({
    required this.id,
    required this.agentId,
    this.platform = _appPlatform,
    this.title = '',
    this.state = ChatState.idle,
    this.unread = false,
    required this.updatedAt,
  });

  factory ChatSummary.fromJson(Map<dynamic, dynamic> json) => ChatSummary(
    id: json['id']?.toString() ?? '',
    agentId: json['agentId']?.toString() ?? '',
    platform: json['platform']?.toString() ?? _appPlatform,
    title: json['title']?.toString() ?? '',
    state: ChatState.parse(json['state']),
    unread: json['unread'] == true,
    updatedAt: _utc(json['updatedAt']?.toString() ?? ''),
  );

  static const String _appPlatform = 'web';

  final String id;
  final String agentId;

  /// Where the chat is held.
  final String platform;

  /// Empty until the first message names the chat.
  final String title;
  final ChatState state;

  /// It holds a reply the user has not seen.
  final bool unread;
  final DateTime updatedAt;

  /// Whether the user writes to it here and not on a messenger.
  bool get inApp => platform == _appPlatform;

  ChatSummary seen() => ChatSummary(
    id: id,
    agentId: agentId,
    platform: platform,
    title: title,
    state: state,
    updatedAt: updatedAt,
  );

  /// The server writes SQLite timestamps: UTC without saying so.
  static DateTime _utc(String raw) =>
      DateTime.tryParse(
        raw.contains('T') ? raw : '${raw.replaceFirst(' ', 'T')}Z',
      )?.toUtc() ??
      DateTime.fromMillisecondsSinceEpoch(0, isUtc: true);
}

/// The chats of all the user's agents, kept current by the server's events.
class ChatList {
  final Map<String, ChatSummary> _chats = <String, ChatSummary>{};

  /// Whether the server's list was read.
  bool loaded = false;

  ChatSummary? operator [](String? id) => _chats[id];

  void replaceAll(Iterable<ChatSummary> chats) {
    _chats.clear();
    put(chats);
    loaded = true;
  }

  void put(Iterable<ChatSummary> chats) {
    for (final chat in chats) {
      if (chat.id.isNotEmpty) _chats[chat.id] = chat;
    }
  }

  void remove(String id) => _chats.remove(id);

  void clear() {
    _chats.clear();
    loaded = false;
  }

  /// An agent's chats in the app, the most recently active first.
  List<ChatSummary> of(String agentId) =>
      _byActivity((chat) => chat.inApp && chat.agentId == agentId);

  /// An agent's chats on messengers, the most recently active first.
  List<ChatSummary> onMessengers(String agentId) =>
      _byActivity((chat) => !chat.inApp && chat.agentId == agentId);

  /// Chats of any agent that wait for the user.
  List<ChatSummary> get waiting => _byActivity((chat) => chat.state.waitsForUser);

  List<ChatSummary> _byActivity(bool Function(ChatSummary) keep) =>
      _chats.values.where(keep).toList()..sort((a, b) {
        final recent = b.updatedAt.compareTo(a.updatedAt);
        return recent != 0 ? recent : a.id.compareTo(b.id);
      });
}
