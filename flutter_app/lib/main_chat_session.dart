part of 'main.dart';

/// What is typed into a chat and where it is scrolled to. It belongs to the
/// chat, so it is there again when the user comes back.
class ChatView {
  TextEditingValue composer = TextEditingValue.empty;
  List<SharedChatAttachment> attachments = const <SharedChatAttachment>[];

  /// Null while the chat follows its newest message.
  double? scrollOffset;
}

/// One chat as the app holds it: its transcript and the run going in it. A
/// chat keeps receiving while another one is open.
class ChatSession {
  ChatSession({required this.agentId, this.id = '', required this.main})
    : key = 'chat-${_created++}';

  static int _created = 0;

  /// Stays the same when a new chat gets its [id], so its view is kept.
  final String key;

  /// Empty for the main chat, which the server finds by its agent, and for a
  /// new chat until its first message.
  String id;
  String agentId;
  final bool main;
  final ChatView view = ChatView();

  /// Set while the server makes the chat for its first message.
  Future<void>? creation;

  bool get isNew => !main && id.isEmpty;

  List<ChatEntry> _messages = const <ChatEntry>[];
  List<ChatEntry> get messages => _messages;
  set messages(List<ChatEntry> value) {
    _messages = value;
    revision++;
  }

  /// Counts changes to [messages], so a history that was read before the last
  /// one is not taken for current.
  int revision = 0;

  /// Whether [messages] is what the server has.
  bool loaded = false;
  bool loading = false;
  bool hasMore = false;
  bool isLoadingOlder = false;
  String? beforeCreatedAt;
  String? beforeSource;
  String? beforeId;

  ActiveRunState? run;
  bool sending = false;

  /// The run that last ended in an error, until the next one starts. The
  /// mascot plays its blocked face once for it.
  String? failedRunId;

  /// What went wrong here while another chat was open.
  String? error;
  List<ToolEventItem> toolEvents = const <ToolEventItem>[];
  String streaming = '';

  /// Which model turn [streaming] belongs to, so a new turn replaces it rather
  /// than appearing to edit the previous one.
  int streamingIteration = 0;

  /// Speed and cache use of the latest run, live while it works.
  GenerationStats? generation;

  bool get hasLiveRun => sending && run != null;

  /// What was seen of a run here. The next run starts anew.
  List<ToolEventItem> stepsOf(String runId) =>
      (run?.runId ?? endedRunId) == runId
      ? toolEvents
      : const <ToolEventItem>[];

  /// Leaves a message where a run ended without one, for its steps.
  void appendEnd(String runId, String text) {
    if (stepsOf(runId).isEmpty) return;
    append(text, role: 'assistant', platform: 'web', runId: runId);
  }

  void startSending(String task) {
    sending = true;
    toolEvents = const <ToolEventItem>[];
    streaming = '';
    run = ActiveRunState.pending(task);
  }

  /// Changes the run if it is the one going here.
  void updateRun(
    String runId,
    ActiveRunState Function(ActiveRunState run) change, {
    bool orPending = false,
  }) {
    final current = run;
    if (current == null) return;
    if (current.runId == runId || (orPending && current.runId == 'pending')) {
      run = change(current);
    }
  }

  /// A follow-up sent while a run was finishing starts its own run; the older
  /// run's completion or error must not end the newer run's live state.
  bool isNewerRunActive(String runId) {
    final current = run;
    return runId.isNotEmpty &&
        current != null &&
        current.runId != runId &&
        current.runId != 'pending';
  }

  /// The run that ended here last; whatever still arrives of it is late.
  String? endedRunId;

  void endLive([String runId = '']) {
    streaming = '';
    sending = false;
    if (runId.isNotEmpty) endedRunId = runId;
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

  static const int _maxToolEvents = 500;

  void addToolEvent(ToolEventItem item) {
    final events = <ToolEventItem>[
      ...toolEvents.where((event) => event.id != item.id),
      item,
    ];
    toolEvents = events.length <= _maxToolEvents
        ? events
        : events.sublist(events.length - _maxToolEvents);
  }

  void addNote(
    String summary, {
    String toolName = 'note',
    String type = 'note',
    String status = 'completed',
  }) {
    final trimmed = summary.trim();
    if (trimmed.isEmpty) return;
    addToolEvent(
      ToolEventItem(
        id: '$toolName-${DateTime.now().microsecondsSinceEpoch}',
        toolName: toolName,
        type: type,
        status: status,
        summary: trimmed,
      ),
    );
  }

  void clear() {
    messages = const <ChatEntry>[];
    resetPaging();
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
