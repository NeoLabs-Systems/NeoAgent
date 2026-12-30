part of 'main.dart';

// ─── Work in the background ────────────────────────────────────────────────
//
// Once the agent told the user about longer work, the server moves that run to
// the background and the chat is free again. The run keeps its bubble in the
// chat, with its steps and what it builds; the button under the message field
// leads to all such work of the agent.

extension NeoAgentBackgroundWork on NeoAgentController {
  /// The agent's work that goes on while its chats are free, newest first.
  List<RunSummary> get backgroundTasks {
    final listed = recentRuns
        .where((run) => run.isActive && run.ranInBackground)
        .toList();
    final ids = <String>{for (final run in listed) run.id};
    return <RunSummary>[
      ...listed,
      // The run list ends after the latest ones; long work outlasts that.
      for (final chat in _sessions)
        if (chat.agentId == (selectedAgentId ?? ''))
          for (final work in chat.background.values)
            if (!ids.contains(work.runId))
              work.summary(conversationId: summaryOf(chat)?.id ?? ''),
    ]..sort((a, b) => b.createdAt.compareTo(a.createdAt));
  }

  /// The latest such work that is over.
  List<RunSummary> get finishedBackgroundTasks => recentRuns
      .where((run) => !run.isActive && run.ranInBackground)
      .take(3)
      .toList();

  /// What the app sees of a run that works in one of the chats.
  RunActivity? activityOfRun(String runId) =>
      _sessions.map((chat) => chat.activityOf(runId)).nonNulls.firstOrNull;

  /// Shows a run where it answers, or in the run log when no chat has it.
  Future<void> openBackgroundTask(RunSummary run) =>
      chats[run.conversationId] == null
      ? openRunDetails(run.id)
      : openChatById(run.conversationId);

  /// The background work of the open chat the next message is for.
  RunActivity? get addressedRun =>
      openChat.background[openChat.view.addressedRunId];

  void addressRun(String? runId) {
    openChat.view.addressedRunId = runId;
    _notify();
  }
}

/// Closes the bubble of a run in the background: since when it works, and what
/// the user can do about it.
class _BackgroundRunBar extends StatefulWidget {
  const _BackgroundRunBar({
    required this.run,
    required this.onAdd,
    required this.onStop,
  });

  final RunActivity run;
  final VoidCallback onAdd;
  final VoidCallback onStop;

  @override
  State<_BackgroundRunBar> createState() => _BackgroundRunBarState();
}

class _BackgroundRunBarState extends State<_BackgroundRunBar> {
  final _RunClock _clock = _RunClock();

  @override
  void dispose() {
    _clock.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final run = widget.run;
    final stopping = run.phase == RunActivity.stopping;
    return Padding(
      padding: const EdgeInsets.only(top: 8),
      child: Wrap(
        spacing: 4,
        crossAxisAlignment: WrapCrossAlignment.center,
        children: <Widget>[
          Padding(
            padding: const EdgeInsets.only(left: 5, right: 8),
            child: Row(
              mainAxisSize: MainAxisSize.min,
              children: <Widget>[
                Flexible(
                  child: Text(
                    stopping
                        ? appStrings.backgroundStopping
                        : appStrings.backgroundWorking,
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: TextStyle(color: _textSecondary, fontSize: 12.5),
                  ),
                ),
                const SizedBox(width: 8),
                ValueListenableBuilder<DateTime>(
                  valueListenable: _clock,
                  builder: (context, now, _) => Text(
                    _formatElapsed(now.difference(run.startedAt)),
                    style: _runMonoStyle(size: 11.5),
                  ),
                ),
              ],
            ),
          ),
          if (!stopping) ...<Widget>[
            _BackgroundRunAction(
              icon: Icons.reply_rounded,
              label: appStrings.backgroundAdd,
              onPressed: widget.onAdd,
            ),
            _BackgroundRunAction(
              icon: Icons.stop_circle_outlined,
              label: appStrings.stop,
              onPressed: widget.onStop,
            ),
          ],
        ],
      ),
    );
  }
}

class _BackgroundRunAction extends StatelessWidget {
  const _BackgroundRunAction({
    required this.icon,
    required this.label,
    required this.onPressed,
  });

  final IconData icon;
  final String label;
  final VoidCallback onPressed;

  @override
  Widget build(BuildContext context) => TextButton.icon(
    onPressed: onPressed,
    style: TextButton.styleFrom(
      padding: const EdgeInsets.symmetric(horizontal: 8),
      minimumSize: const Size(0, 34),
      backgroundColor: Colors.transparent,
      side: BorderSide.none,
      foregroundColor: _textPrimary,
      textStyle: const TextStyle(fontSize: 12.5, fontWeight: FontWeight.w600),
    ),
    icon: Icon(icon, size: 16, color: _textSecondary),
    label: Text(label),
  );
}

/// Over the message field: the next message goes to this work.
class _AddressedRunStrip extends StatelessWidget {
  const _AddressedRunStrip({required this.run, required this.onClear});

  final RunActivity run;
  final VoidCallback onClear;

  @override
  Widget build(BuildContext context) => Padding(
    padding: const EdgeInsets.only(left: 12, bottom: 4),
    child: Row(
      children: <Widget>[
        Icon(Icons.reply_rounded, size: 16, color: _accent),
        const SizedBox(width: 8),
        Expanded(
          child: Text(
            appStrings.backgroundFor(run.title),
            maxLines: 1,
            overflow: TextOverflow.ellipsis,
            style: TextStyle(
              color: _textPrimary,
              fontSize: 13,
              fontWeight: FontWeight.w600,
            ),
          ),
        ),
        IconButton(
          tooltip: appStrings.cancel,
          onPressed: onClear,
          icon: Icon(Icons.close_rounded, size: 18, color: _textSecondary),
        ),
      ],
    ),
  );
}

/// How much the agent does in the background, and the way to all of it.
class _BackgroundTasksButton extends StatelessWidget {
  const _BackgroundTasksButton({
    required this.controller,
    required this.compact,
  });

  final NeoAgentController controller;

  /// Leaves the words to the tooltip.
  final bool compact;

  @override
  Widget build(BuildContext context) {
    final count = controller.backgroundTasks.length;
    final label = appStrings.backgroundTaskCount(count);
    return Tooltip(
      message: appStrings.backgroundTasks,
      child: Semantics(
        button: true,
        label: label,
        excludeSemantics: true,
        child: InkWell(
          borderRadius: BorderRadius.circular(8),
          onTap: () => unawaited(
            _showByField<void>(
              context,
              minWidth: 440,
              builder: (sheet) =>
                  _BackgroundTaskList(controller: controller, touch: sheet),
            ),
          ),
          child: Container(
            padding: const EdgeInsets.symmetric(horizontal: 9, vertical: 4),
            decoration: BoxDecoration(
              color: _bgCard,
              borderRadius: BorderRadius.circular(8),
              border: Border.all(color: _border),
            ),
            child: Row(
              mainAxisSize: MainAxisSize.min,
              children: <Widget>[
                const _RunStatusGlyph(status: 'running', size: 12),
                const SizedBox(width: 7),
                Flexible(
                  child: Text(
                    compact ? '$count' : label,
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: _runMonoStyle(size: 11.5),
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

/// All the agent does in the background, whichever chat it is from.
class _BackgroundTaskList extends StatefulWidget {
  const _BackgroundTaskList({required this.controller, required this.touch});

  final NeoAgentController controller;
  final bool touch;

  @override
  State<_BackgroundTaskList> createState() => _BackgroundTaskListState();
}

class _BackgroundTaskListState extends State<_BackgroundTaskList> {
  final _RunClock _clock = _RunClock();

  @override
  void dispose() {
    _clock.dispose();
    super.dispose();
  }

  Future<void> _open(RunSummary run, {bool address = false}) async {
    Navigator.of(context).pop();
    await widget.controller.openBackgroundTask(run);
    if (address) widget.controller.addressRun(run.id);
  }

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: widget.controller,
    builder: (context, _) {
      final running = widget.controller.backgroundTasks;
      final finished = widget.controller.finishedBackgroundTasks;
      return SingleChildScrollView(
        padding: EdgeInsets.fromLTRB(8, widget.touch ? 0 : 14, 8, 10),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: <Widget>[
            Padding(
              padding: const EdgeInsets.fromLTRB(10, 0, 10, 8),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: <Widget>[
                  Text(
                    appStrings.backgroundTasks,
                    style: const TextStyle(
                      fontSize: 15,
                      fontWeight: FontWeight.w700,
                    ),
                  ),
                  const SizedBox(height: 2),
                  Text(
                    appStrings.backgroundTasksHint,
                    style: TextStyle(color: _textSecondary, fontSize: 12.5),
                  ),
                ],
              ),
            ),
            for (final run in running) _row(run),
            if (finished.isNotEmpty) ...<Widget>[
              Padding(
                padding: const EdgeInsets.fromLTRB(10, 12, 10, 4),
                child: Text(
                  appStrings.backgroundDone,
                  style: TextStyle(
                    color: _textMuted,
                    fontSize: 12,
                    fontWeight: FontWeight.w700,
                  ),
                ),
              ),
              for (final run in finished) _row(run),
            ],
          ],
        ),
      );
    },
  );

  Widget _row(RunSummary run) => _BackgroundTaskRow(
    key: ValueKey<String>(run.id),
    run: run,
    about: _about(run),
    clock: _clock,
    onOpen: () => unawaited(_open(run)),
    onAdd: widget.controller.activityOfRun(run.id) == null
        ? null
        : () => unawaited(_open(run, address: true)),
    onStop: run.isActive
        ? () => unawaited(widget.controller.stopRun(run.id))
        : null,
  );

  /// Where it is from and what it is at.
  String _about(RunSummary run) {
    final controller = widget.controller;
    final chat = controller.chats[run.conversationId];
    final activity = controller.activityOfRun(run.id);
    return <String>[
      if (activity?.phase == RunActivity.stopping)
        appStrings.backgroundStopping
      else
        ?activity?.lastCall?.title,
      if (chat == null) run.triggerLabel else controller.chatTitle(chat),
    ].join(' · ');
  }
}

class _BackgroundTaskRow extends StatelessWidget {
  const _BackgroundTaskRow({
    super.key,
    required this.run,
    required this.about,
    required this.clock,
    required this.onOpen,
    required this.onAdd,
    required this.onStop,
  });

  final RunSummary run;
  final String about;
  final ValueListenable<DateTime> clock;
  final VoidCallback onOpen;
  final VoidCallback? onAdd;
  final VoidCallback? onStop;

  @override
  Widget build(BuildContext context) => InkWell(
    borderRadius: BorderRadius.circular(10),
    onTap: onOpen,
    child: Padding(
      padding: const EdgeInsets.fromLTRB(10, 6, 4, 6),
      child: ConstrainedBox(
        constraints: const BoxConstraints(minHeight: 40),
        child: Row(
          children: <Widget>[
            _RunStatusGlyph(status: run.status),
            const SizedBox(width: 12),
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: <Widget>[
                  Text(
                    run.title,
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: TextStyle(
                      color: _textPrimary,
                      fontSize: 13.5,
                      fontWeight: FontWeight.w600,
                    ),
                  ),
                  Text(
                    about,
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: TextStyle(color: _textSecondary, fontSize: 12.5),
                  ),
                ],
              ),
            ),
            const SizedBox(width: 10),
            _RunTimeLabel(run: run, clock: clock),
            const SizedBox(width: 6),
            if (onAdd != null)
              IconButton(
                tooltip: appStrings.backgroundAdd,
                onPressed: onAdd,
                icon: Icon(
                  Icons.reply_rounded,
                  size: 18,
                  color: _textSecondary,
                ),
              ),
            if (onStop != null)
              IconButton(
                tooltip: appStrings.stop,
                onPressed: onStop,
                icon: Icon(
                  Icons.stop_circle_outlined,
                  size: 18,
                  color: _textSecondary,
                ),
              ),
          ],
        ),
      ),
    ),
  );
}
