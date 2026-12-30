part of 'main.dart';

// ─── Run tree ──────────────────────────────────────────────────────────────
//
// Runs that another run started (sub-agents and delegations to other agents),
// shown under their parent with live status, elapsed time and tokens. The same
// view sits in the chat's live run card and in a run's detail page.

/// A run started by another run.
class RunTreeNode {
  const RunTreeNode({
    required this.runId,
    required this.parentRunId,
    required this.title,
    required this.status,
    required this.startedAt,
    this.completedAt,
    this.totalTokens = 0,
    this.step = '',
  });

  factory RunTreeNode.fromSummary(RunSummary run) => RunTreeNode(
    runId: run.id,
    parentRunId: run.parentRunId,
    title: run.title,
    status: run.status,
    startedAt: run.createdAt,
    completedAt: run.completedAt,
    totalTokens: run.totalTokens,
  );

  final String runId;
  final String parentRunId;
  final String title;
  final String status;
  final DateTime startedAt;
  final DateTime? completedAt;
  final int totalTokens;

  /// What it is doing, as far as the app has seen.
  final String step;

  bool get isActive => status == 'running' || status == 'paused';

  RunTreeNode copyWith({
    String? status,
    int? totalTokens,
    DateTime? completedAt,
    String? step,
  }) => RunTreeNode(
    runId: runId,
    parentRunId: parentRunId,
    title: title,
    status: status ?? this.status,
    startedAt: startedAt,
    completedAt: completedAt ?? this.completedAt,
    totalTokens: totalTokens ?? this.totalTokens,
    step: step ?? this.step,
  );
}

/// Live child runs, kept from run socket events; the run list fills in the
/// ones that started before this session.
class _RunTreeStore {
  static const int _limit = 200;

  final Map<String, RunTreeNode> _live = <String, RunTreeNode>{};

  /// Applies a run event; true when the tree changed.
  bool apply(String event, Map<String, dynamic> payload) {
    final runId = payload['runId']?.toString() ?? '';
    switch (event) {
      case 'run:start':
        final parent = payload['parentRunId']?.toString() ?? '';
        if (parent.isEmpty || runId.isEmpty) return false;
        _live[runId] = RunTreeNode(
          runId: runId,
          parentRunId: parent,
          title: payload['title']?.toString() ?? '',
          status: 'running',
          startedAt: DateTime.now(),
        );
        _trim();
        return true;
      case 'run:tool_start':
        return _update(
          runId,
          (node) => node.copyWith(
            step: toolTitle(payload['toolName']?.toString() ?? ''),
          ),
        );
      case 'run:usage':
        return _update(
          runId,
          (node) => node.copyWith(totalTokens: _asInt(payload['totalTokens'])),
        );
      case 'run:complete' || 'run:error' || 'run:stopped' || 'run:interrupted':
        final tokens = payload['totalTokens'];
        return _finish(runId, switch (event) {
          'run:complete' => 'completed',
          'run:error' => 'failed',
          'run:stopped' => 'stopped',
          _ => 'interrupted',
        }, tokens: tokens == null ? null : _asInt(tokens));
      case 'run:subagent':
        final status = payload['status']?.toString() ?? '';
        if (status == 'running') return false;
        return _finish(
          payload['childRunId']?.toString() ?? '',
          status == 'cancelled' ? 'stopped' : status,
        );
    }
    return false;
  }

  bool _finish(String runId, String status, {int? tokens}) => _update(
    runId,
    (node) => node.isActive
        ? node.copyWith(
            status: status,
            totalTokens: tokens,
            completedAt: DateTime.now(),
          )
        : node,
  );

  bool _update(String runId, RunTreeNode Function(RunTreeNode) change) {
    final node = _live[runId];
    if (node == null) return false;
    final next = change(node);
    if (identical(next, node)) return false;
    _live[runId] = next;
    return true;
  }

  void _trim() {
    while (_live.length > _limit) {
      final oldest = _live.values
          .where((node) => !node.isActive)
          .fold<RunTreeNode?>(
            null,
            (a, b) => a == null || b.startedAt.isBefore(a.startedAt) ? b : a,
          );
      if (oldest == null) return;
      _live.remove(oldest.runId);
    }
  }

  void clear() => _live.clear();

  /// The runs [runId] started, oldest first. A live entry wins over the run
  /// list's copy until the list catches up with a finished run.
  List<RunTreeNode> childrenOf(String runId, List<RunSummary> runs) {
    final byId = <String, RunTreeNode>{
      for (final run in runs)
        if (run.parentRunId == runId) run.id: RunTreeNode.fromSummary(run),
    };
    for (final node in _live.values) {
      if (node.parentRunId != runId) continue;
      final listed = byId[node.runId];
      if (listed == null || listed.isActive) byId[node.runId] = node;
    }
    return byId.values.toList()
      ..sort((a, b) => a.startedAt.compareTo(b.startedAt));
  }
}

/// The runs a run started, nested, with stop and open on each row. Renders
/// nothing while the run has started none.
class _RunTreeView extends StatefulWidget {
  const _RunTreeView({
    required this.controller,
    required this.rootRunId,
    this.padding = EdgeInsets.zero,
  });

  final NeoAgentController controller;
  final String rootRunId;

  /// Space around the tree, left out while there is no tree.
  final EdgeInsetsGeometry padding;

  @override
  State<_RunTreeView> createState() => _RunTreeViewState();
}

class _RunTreeViewState extends State<_RunTreeView> {
  static const int _maxDepth = 4;

  final _RunClock _clock = _RunClock();

  @override
  void dispose() {
    _clock.dispose();
    super.dispose();
  }

  List<(RunTreeNode, int)> _flatten(String runId, int depth) {
    if (depth >= _maxDepth) return const <(RunTreeNode, int)>[];
    return <(RunTreeNode, int)>[
      for (final child in widget.controller.runChildren(
        runId,
      )) ...<(RunTreeNode, int)>[
        (child, depth),
        ..._flatten(child.runId, depth + 1),
      ],
    ];
  }

  @override
  Widget build(BuildContext context) {
    return ListenableBuilder(
      listenable: widget.controller,
      builder: (context, _) {
        final rows = _flatten(widget.rootRunId, 0);
        return AnimatedSize(
          duration: const Duration(milliseconds: 220),
          curve: Curves.easeOutCubic,
          alignment: Alignment.topCenter,
          child: rows.isEmpty
              ? const SizedBox(width: double.infinity)
              : Padding(padding: widget.padding, child: _buildTree(rows)),
        );
      },
    );
  }

  Widget _buildTree(List<(RunTreeNode, int)> rows) {
    final running = rows.where((row) => row.$1.isActive).length;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: <Widget>[
        Row(
          children: <Widget>[
            Icon(Icons.account_tree_outlined, size: 15, color: _textSecondary),
            const SizedBox(width: 8),
            Text(
              appStrings.subAgents,
              style: const TextStyle(fontSize: 13, fontWeight: FontWeight.w700),
            ),
            const SizedBox(width: 8),
            if (running > 0)
              Text(
                appStrings.arg1Active(running),
                style: _runMonoStyle(size: 11.5, color: _info),
              ),
          ],
        ),
        const SizedBox(height: 8),
        for (final (node, depth) in rows)
          KeyedSubtree(
            key: ValueKey<String>(node.runId),
            child: _RunAppear(
              child: _RunTreeRow(
                node: node,
                depth: depth,
                clock: _clock,
                onOpen: () => widget.controller.openRunDetails(node.runId),
                onStop: node.isActive
                    ? () => widget.controller.stopRun(node.runId)
                    : null,
              ),
            ),
          ),
      ],
    );
  }
}

class _RunTreeRow extends StatelessWidget {
  const _RunTreeRow({
    required this.node,
    required this.depth,
    required this.clock,
    required this.onOpen,
    required this.onStop,
  });

  static const double _indent = 18;

  final RunTreeNode node;
  final int depth;
  final ValueListenable<DateTime> clock;
  final VoidCallback onOpen;
  final VoidCallback? onStop;

  @override
  Widget build(BuildContext context) {
    final title = node.title.trim().ifEmpty(appStrings.subAgent);
    return Padding(
      padding: EdgeInsets.only(left: depth * _indent),
      child: Material(
        type: MaterialType.transparency,
        child: InkWell(
          borderRadius: BorderRadius.circular(10),
          onTap: onOpen,
          child: Container(
            padding: const EdgeInsets.fromLTRB(10, 7, 4, 7),
            decoration: BoxDecoration(
              border: Border(
                left: BorderSide(
                  color: node.isActive ? _info.withValues(alpha: 0.6) : _border,
                  width: 2,
                ),
              ),
            ),
            child: Row(
              children: <Widget>[
                _RunStatusGlyph(status: node.status, size: 15),
                const SizedBox(width: 10),
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: <Widget>[
                      Text(
                        title,
                        maxLines: 1,
                        overflow: TextOverflow.ellipsis,
                        style: const TextStyle(fontSize: 13),
                      ),
                      if (node.isActive && node.step.isNotEmpty)
                        Text(
                          node.step,
                          maxLines: 1,
                          overflow: TextOverflow.ellipsis,
                          style: TextStyle(
                            color: _textSecondary,
                            fontSize: 12,
                          ),
                        ),
                    ],
                  ),
                ),
                const SizedBox(width: 10),
                if (node.totalTokens > 0)
                  Text(
                    appStrings.arg1Tokens(_formatNumber(node.totalTokens)),
                    style: _runMonoStyle(size: 11.5, color: _textMuted),
                  ),
                const SizedBox(width: 10),
                ValueListenableBuilder<DateTime>(
                  valueListenable: clock,
                  builder: (context, now, _) => Text(
                    _formatElapsed(
                      (node.completedAt ?? now).difference(node.startedAt),
                    ),
                    style: _runMonoStyle(
                      size: 11.5,
                      color: node.isActive ? _info : _textMuted,
                      weight: node.isActive ? FontWeight.w600 : null,
                    ),
                  ),
                ),
                SizedBox.square(
                  dimension: 32,
                  child: onStop == null
                      ? null
                      : IconButton(
                          tooltip: appStrings.stop,
                          padding: EdgeInsets.zero,
                          iconSize: 16,
                          color: _textSecondary,
                          onPressed: onStop,
                          icon: const Icon(Icons.stop_circle_outlined),
                        ),
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }
}
