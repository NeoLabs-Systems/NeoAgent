part of 'main.dart';

// ─── Run thinking ──────────────────────────────────────────────────────────
//
// What the model thought, shown in a run's timeline in front of the steps it
// led to: two lines each, the whole text on tap. Data and live updates are in
// features/runs/run_thinking.dart.

const IconData _thinkingIcon = Icons.psychology_outlined;

/// The line above the timeline: what is shown and how to fold it, or why there
/// is nothing to show.
class _RunThinkingBar extends StatelessWidget {
  const _RunThinkingBar({
    required this.log,
    required this.runActive,
    required this.visible,
    required this.allExpanded,
    required this.onToggleVisible,
    required this.onToggleExpanded,
    required this.onOpenSettings,
  });

  final RunThinkingLog log;
  final bool runActive;
  final bool visible;
  final bool allExpanded;
  final VoidCallback onToggleVisible;
  final VoidCallback onToggleExpanded;
  final VoidCallback onOpenSettings;

  String? get _reasonForNone => switch (log.status) {
    // While the run works, thinking may still come.
    RunThinkingStatus.none || RunThinkingStatus.hidden when runActive => null,
    RunThinkingStatus.none => appStrings.runThinkingNone,
    RunThinkingStatus.hidden => appStrings.runThinkingHidden(
      _formatNumber(log.reasoningTokens),
    ),
    RunThinkingStatus.expired => appStrings.runThinkingExpired,
    RunThinkingStatus.notRecorded => appStrings.runThinkingNotRecorded,
    RunThinkingStatus.off => appStrings.runThinkingOff,
    RunThinkingStatus.available || null => null,
  };

  @override
  Widget build(BuildContext context) {
    final available = log.thoughts.isNotEmpty;
    final reason = _reasonForNone;
    if (!available && reason == null) {
      return const SizedBox.shrink();
    }
    return Padding(
      padding: const EdgeInsets.only(bottom: 8),
      child: ConstrainedBox(
        constraints: const BoxConstraints(minHeight: 40),
        child: Row(
          children: <Widget>[
            const SizedBox(width: 8),
            Icon(
              _thinkingIcon,
              size: 18,
              color: available ? _info : _textMuted,
            ),
            const SizedBox(width: 10),
            Expanded(
              child: Text.rich(
                TextSpan(
                  children: <InlineSpan>[
                    if (available)
                      TextSpan(
                        text: '${appStrings.runThinking}  ',
                        style: TextStyle(
                          color: _textPrimary,
                          fontWeight: FontWeight.w600,
                        ),
                      ),
                    TextSpan(text: reason ?? appStrings.runThinkingHint),
                  ],
                ),
                style: TextStyle(
                  color: _textSecondary,
                  fontSize: 12.5,
                  height: 1.4,
                ),
              ),
            ),
            if (available && visible)
              IconButton(
                tooltip: allExpanded
                    ? appStrings.collapseAll
                    : appStrings.expandAll,
                onPressed: onToggleExpanded,
                icon: Icon(
                  allExpanded
                      ? Icons.unfold_less_rounded
                      : Icons.unfold_more_rounded,
                  size: 19,
                ),
              ),
            if (available)
              IconButton(
                tooltip: visible
                    ? appStrings.runThinkingHide
                    : appStrings.runThinkingShow,
                onPressed: onToggleVisible,
                icon: Icon(
                  visible
                      ? Icons.visibility_outlined
                      : Icons.visibility_off_outlined,
                  size: 19,
                ),
              ),
            if (log.status == RunThinkingStatus.off)
              TextButton(
                onPressed: onOpenSettings,
                child: Text(appStrings.settings),
              ),
          ],
        ),
      ),
    );
  }
}

/// One thought in the timeline.
class _RunThoughtRow extends StatelessWidget {
  const _RunThoughtRow({
    super.key,
    required this.thought,
    required this.start,
    required this.end,
    required this.total,
    required this.compact,
    required this.nameWidth,
    required this.isLast,
    required this.expanded,
    required this.animateIn,
    required this.onTap,
  });

  final RunThought thought;
  final Duration start;
  final Duration end;
  final Duration total;
  final bool compact;
  final double nameWidth;
  final bool isLast;
  final bool expanded;
  final bool animateIn;
  final VoidCallback onTap;

  /// Thinking that came in one piece has no duration worth showing.
  String get _durationLabel {
    final length = end - start;
    return length.inSeconds < 1 ? '' : _formatElapsed(length);
  }

  @override
  Widget build(BuildContext context) {
    final body = _RunTimelineCard(
      expanded: expanded,
      onTap: onTap,
      header: compact ? _buildCompactHeader() : _buildWideHeader(),
      details: _RunThoughtDetails(thought: thought, compact: compact),
    );
    return animateIn ? _RunAppear(child: body) : body;
  }

  Widget get _bar => _RunSpanBar(
    start: start,
    end: end,
    total: total,
    color: _info.withValues(alpha: 0.55),
    running: thought.live,
    height: compact ? 4 : 10,
  );

  Widget get _title => Text(
    appStrings.runThinking,
    maxLines: 1,
    overflow: TextOverflow.ellipsis,
    style: TextStyle(
      fontSize: 13,
      fontWeight: FontWeight.w600,
      color: _textSecondary,
    ),
  );

  Widget get _duration => Text(
    _durationLabel,
    textAlign: TextAlign.right,
    style: _runMonoStyle(color: thought.live ? _info : _textSecondary),
  );

  Widget get _preview {
    final preview = thought.preview;
    // The whole text is open below, or there is nothing yet.
    if (expanded || preview.isEmpty) {
      return const SizedBox.shrink();
    }
    return Padding(
      padding: const EdgeInsets.only(top: 5),
      child: Text(
        preview,
        maxLines: 2,
        overflow: TextOverflow.ellipsis,
        style: TextStyle(fontSize: 13, height: 1.45, color: _textSecondary),
      ),
    );
  }

  Widget _buildWideHeader() {
    return Padding(
      padding: const EdgeInsets.fromLTRB(8, 9, 8, 9),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: <Widget>[
          Row(
            children: <Widget>[
              const SizedBox(width: 22 + 8),
              SizedBox(
                width: 50,
                child: Icon(_thinkingIcon, size: 17, color: _info),
              ),
              const SizedBox(width: 10),
              SizedBox(width: nameWidth, child: _title),
              const SizedBox(width: 12),
              Expanded(child: _bar),
              const SizedBox(width: 12),
              SizedBox(width: _RunWaterfallRow.durationWidth, child: _duration),
            ],
          ),
          Padding(
            padding: const EdgeInsets.only(
              left: _RunWaterfallRow.leadWidth - 8,
              right: _RunWaterfallRow.durationWidth + 12,
            ),
            child: _preview,
          ),
        ],
      ),
    );
  }

  Widget _buildCompactHeader() {
    return _RunCompactHeader(
      marker: thought.live
          ? _RunPulseDot(color: _info, pulsing: true)
          : Icon(_thinkingIcon, size: 14, color: _info),
      isLast: isLast,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: <Widget>[
          Row(
            children: <Widget>[
              Expanded(child: _title),
              const SizedBox(width: 8),
              _duration,
            ],
          ),
          const SizedBox(height: 7),
          _bar,
          _preview,
        ],
      ),
    );
  }
}

/// The whole thought, with what the reader should know about it.
class _RunThoughtDetails extends StatelessWidget {
  const _RunThoughtDetails({required this.thought, required this.compact});

  final RunThought thought;
  final bool compact;

  @override
  Widget build(BuildContext context) {
    final style = TextStyle(fontSize: 13.5, height: 1.6, color: _textPrimary);
    final notes = <String>[
      if (thought.interrupted) appStrings.runThinkingInterrupted,
      if (thought.truncated) appStrings.runThinkingTruncated,
    ];
    return Padding(
      padding: EdgeInsets.fromLTRB(
        compact ? 32 : _RunWaterfallRow.leadWidth,
        0,
        16,
        14,
      ),
      child: Align(
        alignment: Alignment.topLeft,
        child: ConstrainedBox(
          // A line length that stays readable on a wide screen.
          constraints: const BoxConstraints(maxWidth: 720),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: <Widget>[
              if (thought.text.trim().isNotEmpty)
                MarkdownBody(
                  data: thought.text,
                  selectable: true,
                  softLineBreak: true,
                  imageBuilder: _markdownImageLink,
                  styleSheet: MarkdownStyleSheet(
                    p: style,
                    listBullet: style,
                    h1: style.copyWith(fontWeight: FontWeight.w700),
                    h2: style.copyWith(fontWeight: FontWeight.w700),
                    h3: style.copyWith(fontWeight: FontWeight.w700),
                    code: _runMonoStyle(
                      size: 12.5,
                      color: _textPrimary,
                    ).copyWith(backgroundColor: _bgTertiary),
                    codeblockDecoration: BoxDecoration(
                      color: _bgTertiary,
                      borderRadius: BorderRadius.circular(8),
                    ),
                    blockquoteDecoration: BoxDecoration(
                      color: _bgTertiary,
                      borderRadius: BorderRadius.circular(8),
                    ),
                  ),
                ),
              for (final note in notes)
                Padding(
                  padding: const EdgeInsets.only(top: 8),
                  child: Text(
                    note,
                    style: TextStyle(color: _textMuted, fontSize: 12.5),
                  ),
                ),
            ],
          ),
        ),
      ),
    );
  }
}
