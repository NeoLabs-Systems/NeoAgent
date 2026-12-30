part of 'main.dart';

/// What is typed into a chat and where it is scrolled to. It belongs to the
/// chat, so it is there again when the user comes back.
class ChatView {
  TextEditingValue composer = TextEditingValue.empty;
  List<SharedChatAttachment> attachments = const <SharedChatAttachment>[];

  /// Null while the chat follows its newest message.
  double? scrollOffset;

  /// The background work the next message is for.
  String? addressedRunId;

  /// The message being said differently, and what was typed before.
  MessageEdit? edit;
}

/// An earlier message in the composer. Sending it takes the chat back to there.
class MessageEdit {
  const MessageEdit({
    required this.entry,
    required this.draft,
    required this.attachments,
  });

  final ChatEntry entry;
  final TextEditingValue draft;
  final List<SharedChatAttachment> attachments;
}

/// One chat as the app holds it: its transcript and the runs going in it. A
/// chat keeps receiving while another one is open.
class ChatSession {
  ChatSession({required this.agentId, this.id = ''})
    : key = 'chat-${_created++}',
      loaded = id.isEmpty;

  static int _created = 0;

  /// Stays the same when a new chat gets its [id], so its view is kept.
  final String key;

  /// Empty for a new chat until its first message.
  String id;
  String agentId;
  final ChatView view = ChatView();

  /// Set while the server makes the chat for its first message.
  Future<void>? creation;

  bool get isNew => id.isEmpty;

  /// A new chat the user has not begun anything in.
  bool get isUntouched =>
      isNew &&
      !sending &&
      messages.isEmpty &&
      view.composer.text.isEmpty &&
      view.attachments.isEmpty;

  List<ChatEntry> _messages = const <ChatEntry>[];
  List<ChatEntry> get messages => _messages;
  set messages(List<ChatEntry> value) {
    _messages = value;
    revision++;
  }

  /// Counts changes to [messages], so a history that was read before the last
  /// one is not taken for current.
  int revision = 0;

  /// What was sent over the socket and is not confirmed yet, by message id.
  final Map<String, Map<String, dynamic>> unconfirmed =
      <String, Map<String, dynamic>>{};

  void confirm(String messageId) {
    // A history read before this may lack the message.
    if (unconfirmed.remove(messageId) != null) revision++;
  }

  /// Whether [messages] is what the server has.
  bool loaded;
  bool loading = false;
  bool hasMore = false;
  bool isLoadingOlder = false;
  String? beforeCreatedAt;
  String? beforeSource;
  String? beforeId;

  /// The run the chat waits for; null while it is free.
  RunActivity? run;

  /// Work that goes on while the chat is free, oldest first.
  final Map<String, RunActivity> background = <String, RunActivity>{};

  /// Runs that ended here or were lost sight of, newest last.
  final List<RunActivity> _past = <RunActivity>[];
  static const int _maxPast = 10;

  /// The run that last ended in an error, until the next one starts. The
  /// mascot plays its blocked face once for it.
  String? failedRunId;

  /// What went wrong here while another chat was open.
  String? error;

  bool get sending => run != null;

  /// The run that ended here last.
  RunActivity? get lastRun => _past.lastOrNull;

  /// Speed and cache use of the latest run.
  GenerationStats? get generation => run?.generation ?? lastRun?.generation;

  RunActivity? activityOf(String runId) =>
      background[runId] ?? (run?.runId == runId ? run : null);

  RunActivity? _pastOf(String runId) =>
      _past.where((past) => past.runId == runId).firstOrNull;

  /// What was seen of a run here.
  List<ToolEventItem> stepsOf(String runId) =>
      (activityOf(runId) ?? _pastOf(runId))?.steps ?? const <ToolEventItem>[];

  /// A run met midway: after a reload, a dropped connection, or when a message
  /// joined one the app had lost sight of. Null when it has ended here.
  RunActivity? _takeUp(String runId) {
    final past = _pastOf(runId);
    if (runId.isEmpty || (past?.over ?? false)) return null;
    _past.remove(past);
    return past ?? RunActivity(runId: runId, title: appStrings.runningTask);
  }

  RunActivity? takeUpRun(String runId) {
    final found = _takeUp(runId);
    return found == null ? null : run = found;
  }

  /// Leaves the chat free while the run works on.
  RunActivity? moveToBackground(String runId) {
    if (background[runId] case final known?) return known;
    final current = run;
    if (current?.runId == runId) run = null;
    final work = current?.runId == runId ? current : _takeUp(runId);
    return work == null ? null : background[runId] = work;
  }

  /// Leaves a message where a run ended without one, for its steps.
  void appendEnd(String runId, String text) {
    if (stepsOf(runId).isEmpty) return;
    append(text, role: 'assistant', platform: 'web', runId: runId);
  }

  void startSending(String task) => run = RunActivity.pending(task);

  /// A follow-up sent while a run was finishing starts its own run; the older
  /// run's completion or error must not end the newer one.
  bool isNewerRunActive(String runId) {
    final current = run;
    return runId.isNotEmpty &&
        current != null &&
        current.runId != runId &&
        !current.isPending;
  }

  /// Ends a run, or without a [runId] the one the chat waits for.
  void end(String runId, String phase) {
    final work = background.remove(runId);
    final current = run;
    if (work == null && !isNewerRunActive(runId)) run = null;
    final id = runId.isEmpty ? current?.runId ?? '' : runId;
    if (id.isEmpty || id == RunActivity._pendingId) return;
    final ended =
        work ??
        (current?.runId == id ? current : _pastOf(id)) ??
        RunActivity(runId: id);
    _remember(
      ended
        ..phase = phase
        ..streaming = ''
        ..pendingSteeringCount = 0
        ..over = true,
    );
  }

  /// The connection dropped: the chat is free, and the run is taken up again
  /// when more of it arrives.
  void loseSight() {
    final current = run;
    run = null;
    if (current != null && !current.isPending) _remember(current);
  }

  void _remember(RunActivity past) {
    _past
      ..remove(past)
      ..add(past);
    if (_past.length > _maxPast) _past.removeAt(0);
  }

  void append(
    String content, {
    required String role,
    required String platform,
    String? runId,
    Map<String, dynamic> metadata = const <String, dynamic>{},
  }) {
    final trimmed = content.trim();
    if (trimmed.isEmpty) return;
    final previous = messages.lastOrNull;
    if (previous != null &&
        previous.role == role &&
        previous.platform == platform &&
        previous.content.trim() == trimmed &&
        metadata.isEmpty) {
      return;
    }
    messages = <ChatEntry>[
      ...messages,
      ChatEntry(
        id: '',
        role: role,
        content: trimmed,
        platform: platform,
        createdAt: DateTime.now(),
        runId: runId,
        metadata: metadata,
      ),
    ];
  }

  /// Drops a message and everything after it, and the run that was going: the
  /// server stopped it, and what still arrives of it belongs to nothing here.
  void rewindTo(ChatEntry entry) {
    final index = messages.indexWhere(entry.isSameMessage);
    if (index >= 0) messages = messages.sublist(0, index);
    run
      ?..over = true
      ..steps = const <ToolEventItem>[];
    loseSight();
    failedRunId = null;
    view.addressedRunId = null;
  }

  void clear() {
    messages = const <ChatEntry>[];
    resetPaging();
  }

  /// The server has more than [messages]; a history being read is outdated,
  /// too.
  void outdate() {
    loaded = isNew;
    revision++;
  }

  void resetPaging() {
    hasMore = false;
    isLoadingOlder = false;
    beforeCreatedAt = beforeSource = beforeId = null;
  }

  void applyCursor(Map<String, dynamic> history) {
    hasMore = history['hasMore'] == true;
    String? cursor(String key) {
      final value = history[key]?.toString().trim() ?? '';
      return value.isEmpty || value == 'null' ? null : value;
    }

    beforeCreatedAt = cursor('nextBeforeCreatedAt');
    beforeSource = cursor('nextBeforeSource');
    beforeId = cursor('nextBeforeId');
  }
}
