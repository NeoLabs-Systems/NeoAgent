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

/// One of an agent's chats in the list.
class ChatSummary {
  const ChatSummary({
    required this.id,
    required this.agentId,
    this.title = '',
    this.main = false,
    this.state = ChatState.idle,
    this.unread = false,
    required this.updatedAt,
  });

  factory ChatSummary.fromJson(Map<dynamic, dynamic> json) => ChatSummary(
    id: json['id']?.toString() ?? '',
    agentId: json['agentId']?.toString() ?? '',
    title: json['title']?.toString() ?? '',
    main: json['main'] == true,
    state: ChatState.parse(json['state']),
    unread: json['unread'] == true,
    updatedAt: _utc(json['updatedAt']?.toString() ?? ''),
  );

  final String id;
  final String agentId;

  /// Empty until the first message names the chat; the main chat has one only
  /// when the user gave it a name.
  final String title;

  /// The chat every agent has from the start. It cannot be deleted.
  final bool main;
  final ChatState state;

  /// It holds a reply the user has not seen.
  final bool unread;
  final DateTime updatedAt;

  ChatSummary seen() => ChatSummary(
    id: id,
    agentId: agentId,
    title: title,
    main: main,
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

  bool get isEmpty => _chats.isEmpty;

  ChatSummary? operator [](String? id) => _chats[id];

  void replaceAll(Iterable<ChatSummary> chats) {
    _chats.clear();
    put(chats);
  }

  void put(Iterable<ChatSummary> chats) {
    for (final chat in chats) {
      if (chat.id.isNotEmpty) _chats[chat.id] = chat;
    }
  }

  void remove(String id) => _chats.remove(id);

  void clear() => _chats.clear();

  ChatSummary? mainOf(String agentId) => _chats.values
      .where((chat) => chat.main && chat.agentId == agentId)
      .firstOrNull;

  /// An agent's further chats, the most recently active first.
  List<ChatSummary> furtherOf(String agentId) =>
      _byActivity((chat) => !chat.main && chat.agentId == agentId);

  /// Chats of any agent that wait for the user.
  List<ChatSummary> get waiting => _byActivity((chat) => chat.state.waitsForUser);

  List<ChatSummary> _byActivity(bool Function(ChatSummary) keep) =>
      _chats.values.where(keep).toList()..sort((a, b) {
        final recent = b.updatedAt.compareTo(a.updatedAt);
        return recent != 0 ? recent : a.id.compareTo(b.id);
      });
}
