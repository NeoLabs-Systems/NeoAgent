part of 'main.dart';

/// What is seen of one run while it works: where it is, what it did and what
/// it writes.
class RunActivity {
  RunActivity({
    required this.runId,
    this.title = '',
    this.model = '',
    this.triggerSource = 'web',
    this.phase = 'Starting',
    this.pendingSteeringCount = 0,
  });

  /// A message on its way, before the server named its run.
  RunActivity.pending(String task)
    : this(runId: _pendingId, title: task, phase: 'Queued');

  static const String _pendingId = 'pending';
  static const String stopping = 'Stopping';
  static const String completed = 'Completed';

  final String runId;
  String title;
  final String model;
  final String triggerSource;
  DateTime startedAt = DateTime.now();
  String phase;
  int iteration = 0;
  int pendingSteeringCount;
  List<ToolEventItem> steps = const <ToolEventItem>[];
  String streaming = '';

  /// Speed and cache use, live while it works.
  GenerationStats? generation;

  /// The server said it ended; whatever still arrives of it is late.
  bool over = false;

  bool get isPending => runId == _pendingId;

  /// The call it is at or was at last.
  ToolEventItem? get lastCall =>
      steps.where((step) => !step.isNote).lastOrNull;

  /// Its place in the chat while it works.
  ChatEntry get entry => ChatEntry(
    id: '',
    role: 'assistant',
    content: streaming.trim().isEmpty ? '' : streaming,
    platform: 'live',
    runId: runId,
    createdAt: DateTime.now(),
    transient: true,
    typing: streaming.trim().isEmpty,
  );

  /// How the run list would have it.
  RunSummary summary({required String conversationId}) => RunSummary(
    id: runId,
    title: title,
    status: 'running',
    model: model,
    triggerSource: triggerSource,
    totalTokens: 0,
    createdAt: startedAt,
    conversationId: conversationId,
  );

  static const int _maxSteps = 500;

  void addStep(ToolEventItem item) {
    final all = <ToolEventItem>[
      ...steps.where((step) => step.id != item.id),
      item,
    ];
    steps = all.length <= _maxSteps
        ? all
        : all.sublist(all.length - _maxSteps);
  }

  void addNote(
    String summary, {
    String toolName = 'note',
    String type = 'note',
    String status = 'completed',
  }) {
    final trimmed = summary.trim();
    if (trimmed.isEmpty) return;
    addStep(
      ToolEventItem(
        id: '$toolName-${DateTime.now().microsecondsSinceEpoch}',
        toolName: toolName,
        type: type,
        status: status,
        summary: trimmed,
      ),
    );
  }
}
