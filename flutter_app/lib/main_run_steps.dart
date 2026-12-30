part of 'main.dart';

/// The messages that show what their run did: of several from one run the last.
Set<ChatEntry> _closingMessages(List<ChatEntry> messages) {
  final runs = <String>{};
  return <ChatEntry>{
    for (final entry in messages.reversed)
      if (entry.role == 'assistant' &&
          (entry.runId ?? '').isNotEmpty &&
          runs.add(entry.runId!))
        entry,
  };
}

/// What the agent did for a message, behind one line that opens it. While the
/// run works, that line names the step it is at.
class _RunSteps extends StatefulWidget {
  const _RunSteps({
    required this.controller,
    required this.runId,
    required this.live,
    required this.open,
    required this.onToggle,
  });

  final NeoAgentController controller;
  final String runId;
  final bool live;

  /// Kept by the chat, so that it outlasts the change from one bubble of the
  /// run to the next.
  final bool open;
  final VoidCallback onToggle;

  @override
  State<_RunSteps> createState() => _RunStepsState();
}

class _RunStepsState extends State<_RunSteps> {
  List<RunStepItem> _stored = const <RunStepItem>[];
  bool _asked = false;
  bool _loading = false;

  @override
  void initState() {
    super.initState();
    if (widget.open) unawaited(_load());
  }

  @override
  void didUpdateWidget(_RunSteps old) {
    super.didUpdateWidget(old);
    // What was stored halfway is not all of it.
    if (old.runId != widget.runId || old.live && !widget.live) _asked = false;
    if (widget.open) unawaited(_load());
  }

  // Asked for when it is opened, so a thread that just loaded asks for nothing.
  Future<void> _load() async {
    if (_asked) return;
    _asked = _loading = true;
    final runId = widget.runId;
    var steps = const <RunStepItem>[];
    try {
      steps = (await widget.controller.fetchRunDetail(runId)).steps;
    } catch (_) {
      // Said below, where there is nothing else to show.
    }
    if (!mounted || runId != widget.runId) return;
    setState(() {
      _loading = false;
      _stored = steps;
    });
  }

  /// The steps seen live, after those from before the app looked.
  List<ToolEventItem> get _steps {
    final live = widget.controller.openChat.stepsOf(widget.runId);
    final seen = <String>{for (final step in live) step.id};
    return <ToolEventItem>[
      for (final step in _stored.takeWhile((step) => !seen.contains(step.id)))
        step.event,
      ...live,
    ];
  }

  @override
  Widget build(BuildContext context) {
    final steps = _steps;
    if (widget.live && steps.isEmpty) return const SizedBox.shrink();
    final calls = steps.where((step) => !step.isNote);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: <Widget>[
        _RunStepsLine(
          label: widget.live && calls.isNotEmpty
              ? calls.last.title
              : appStrings.runStatSteps,
          count: calls.length,
          helpers: widget.live
              ? widget.controller
                    .runChildren(widget.runId)
                    .where((child) => child.isActive)
                    .length
              : 0,
          open: widget.open,
          onTap: widget.onToggle,
        ),
        AnimatedSize(
          duration: MediaQuery.disableAnimationsOf(context)
              ? Duration.zero
              : const Duration(milliseconds: 220),
          curve: Curves.easeOutCubic,
          alignment: Alignment.topLeft,
          child: !widget.open
              ? const SizedBox.shrink()
              : Padding(
                  padding: const EdgeInsets.only(top: 8),
                  child: steps.isEmpty
                      ? _RunStepsMissing(loading: _loading)
                      : _RunStepList(
                          controller: widget.controller,
                          runId: widget.runId,
                          steps: steps,
                          live: widget.live,
                        ),
                ),
        ),
      ],
    );
  }
}

class _RunStepsLine extends StatelessWidget {
  const _RunStepsLine({
    required this.label,
    required this.count,
    required this.helpers,
    required this.open,
    required this.onTap,
  });

  final String label;
  final int count;

  /// Sub-agents at work.
  final int helpers;
  final bool open;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) => Semantics(
    button: true,
    expanded: open,
    child: InkWell(
      onTap: onTap,
      borderRadius: BorderRadius.circular(999),
      child: Padding(
        padding: const EdgeInsets.fromLTRB(2, 5, 10, 5),
        child: Row(
          mainAxisSize: MainAxisSize.min,
          children: <Widget>[
            AnimatedRotation(
              turns: open ? 0.25 : 0,
              duration: const Duration(milliseconds: 160),
              child: Icon(
                Icons.chevron_right_rounded,
                size: 18,
                color: _textSecondary,
              ),
            ),
            const SizedBox(width: 4),
            Flexible(
              child: Text(
                label,
                maxLines: 1,
                overflow: TextOverflow.ellipsis,
                style: TextStyle(
                  color: _textSecondary,
                  fontSize: 12.5,
                  fontWeight: FontWeight.w600,
                ),
              ),
            ),
            if (count > 0) ...<Widget>[
              const SizedBox(width: 7),
              Text('$count', style: _runMonoStyle(size: 11.5)),
            ],
            if (helpers > 0) ...<Widget>[
              const SizedBox(width: 10),
              Icon(
                Icons.account_tree_outlined,
                size: 14,
                color: _info,
                semanticLabel: appStrings.subAgents,
              ),
              const SizedBox(width: 4),
              Text('$helpers', style: _runMonoStyle(size: 11.5, color: _info)),
            ],
          ],
        ),
      ),
    ),
  );
}

class _RunStepsMissing extends StatelessWidget {
  const _RunStepsMissing({required this.loading});

  final bool loading;

  @override
  Widget build(BuildContext context) => loading
      ? const Padding(
          padding: EdgeInsets.all(5),
          child: SizedBox.square(
            dimension: 14,
            child: CircularProgressIndicator(strokeWidth: 2),
          ),
        )
      : Text(
          appStrings.executionDetailsAreUnavailableForThis,
          style: TextStyle(color: _textSecondary, fontSize: 12.5),
        );
}

class _RunStepList extends StatefulWidget {
  const _RunStepList({
    required this.controller,
    required this.runId,
    required this.steps,
    required this.live,
  });

  final NeoAgentController controller;
  final String runId;
  final List<ToolEventItem> steps;
  final bool live;

  @override
  State<_RunStepList> createState() => _RunStepListState();
}

class _RunStepListState extends State<_RunStepList> {
  static const int _shown = 8;

  bool _all = false;

  @override
  Widget build(BuildContext context) {
    final controller = widget.controller;
    final steps = widget.steps;
    final hidden = _all ? 0 : math.max(0, steps.length - _shown);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: <Widget>[
        if (hidden > 0)
          Padding(
            padding: const EdgeInsets.only(left: _RunStepRow.indent),
            child: _RunStepsLink(
              label: '${appStrings.showEarlier} ($hidden)',
              onTap: () => setState(() => _all = true),
            ),
          ),
        for (final step in steps.skip(hidden))
          _RunStepRow(
            key: ValueKey<String>(step.id),
            step: step,
            live: widget.live,
            isLast: identical(step, steps.last),
            onOpenDevices: () =>
                controller.setSelectedSection(AppSection.devices),
          ),
        _RunTreeView(
          controller: controller,
          rootRunId: widget.runId,
          padding: const EdgeInsets.only(top: 12),
        ),
        const SizedBox(height: 4),
        Padding(
          padding: const EdgeInsets.only(left: _RunStepRow.indent),
          child: _RunStepsLink(
            label: appStrings.runStepsOpenRun,
            onTap: () => unawaited(controller.openRunDetails(widget.runId)),
          ),
        ),
      ],
    );
  }
}

class _RunStepsLink extends StatelessWidget {
  const _RunStepsLink({required this.label, required this.onTap});

  final String label;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) => TextButton(
    onPressed: onTap,
    style: TextButton.styleFrom(
      padding: const EdgeInsets.symmetric(horizontal: 4),
      minimumSize: const Size(0, 32),
      backgroundColor: Colors.transparent,
      side: BorderSide.none,
      foregroundColor: _accent,
      textStyle: const TextStyle(fontSize: 12, fontWeight: FontWeight.w600),
    ),
    child: Text(label),
  );
}

/// One step on the line that runs through all of them.
class _RunStepRow extends StatelessWidget {
  const _RunStepRow({
    super.key,
    required this.step,
    required this.live,
    required this.isLast,
    required this.onOpenDevices,
  });

  static const double _markSize = 24;

  /// Where a link has to start for its text to stand under that of the steps.
  static const double indent = _markSize + 6;

  final ToolEventItem step;
  final bool live;
  final bool isLast;
  final VoidCallback onOpenDevices;

  @override
  Widget build(BuildContext context) {
    final failed = step.status == 'failed';
    // A run that was cut off leaves its last step as it was.
    final running = live && step.status == 'running';
    final color = failed
        ? _danger
        : running
        ? _accent
        : _textSecondary;
    final muted = TextStyle(
      color: failed ? _danger : _textSecondary,
      fontSize: 12.5,
      height: 1.45,
    );
    final deviceTrouble = failed && _isDeviceTrouble(step.summary);
    final about = <String>[
      if (step.device case final device? when !device.isCloud) device.label,
      if (deviceTrouble) _deviceTrouble(step.summary) else step.compactSummary,
    ].where((text) => text.isNotEmpty).join(' · ');
    return Stack(
      children: <Widget>[
        if (!isLast)
          Positioned(
            left: _markSize / 2 - 0.5,
            top: _markSize + 3,
            bottom: -1,
            child: SizedBox(width: 1, child: ColoredBox(color: _border)),
          ),
        Row(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: <Widget>[
            _mark(color, running: running),
            const SizedBox(width: 10),
            Expanded(
              child: Padding(
                padding: EdgeInsets.only(top: 2, bottom: isLast ? 0 : 12),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: <Widget>[
                    if (!step.isNote)
                      Row(
                        children: <Widget>[
                          Expanded(
                            child: Text(
                              step.title,
                              style: TextStyle(
                                color: _textPrimary,
                                fontSize: 13,
                                fontWeight: FontWeight.w600,
                              ),
                            ),
                          ),
                          if (step.took case final took?)
                            Text(took, style: _runMonoStyle(size: 11)),
                        ],
                      ),
                    if (about.isNotEmpty)
                      Text(
                        about,
                        maxLines: failed || step.isNote ? 4 : 2,
                        overflow: TextOverflow.ellipsis,
                        style: muted,
                      ),
                    if (deviceTrouble)
                      _RunStepsLink(
                        label: appStrings.devices,
                        onTap: onOpenDevices,
                      ),
                  ],
                ),
              ),
            ),
          ],
        ),
      ],
    );
  }

  Widget _mark(Color color, {required bool running}) => SizedBox.square(
    dimension: _markSize,
    child: Stack(
      alignment: Alignment.center,
      children: <Widget>[
        DecoratedBox(
          decoration: BoxDecoration(
            color: color.withValues(alpha: 0.12),
            shape: BoxShape.circle,
          ),
          child: const SizedBox.expand(),
        ),
        Icon(step.laneIcon, size: 13, color: color),
        if (running)
          SizedBox.expand(
            child: CircularProgressIndicator(strokeWidth: 1.6, color: color),
          ),
      ],
    ),
  );

  static bool _isDeviceTrouble(String text) {
    final lower = text.toLowerCase();
    return lower.contains('is offline') ||
        lower.contains('is paused') ||
        lower.contains('has been revoked') ||
        lower.contains('was not found') ||
        lower.contains('multiple desktop companions') ||
        lower.contains('is ambiguous');
  }

  /// The error, with how long ago the device was seen instead of a timestamp.
  static String _deviceTrouble(String text) {
    final match = RegExp(
      r'\(last seen ([^)]+)\)',
      caseSensitive: false,
    ).firstMatch(text);
    final seen = _parseOptionalTimestamp(match?.group(1));
    if (seen == null) return text;
    final ago = _formatElapsed(DateTime.now().difference(seen));
    return text
        .replaceFirst(match!.group(0)!, '· last seen $ago ago')
        .replaceAll(' .', '');
  }
}
