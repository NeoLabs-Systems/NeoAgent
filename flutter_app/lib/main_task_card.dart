part of 'main.dart';

enum _TaskMenuAction { edit, toggle, lastRun, delete }

/// One task as a compact row: status, schedule, a clipped prompt that
/// expands, a run button, and the rest of the actions in a menu.
class _TaskCard extends StatefulWidget {
  const _TaskCard({
    super.key,
    required this.task,
    required this.controller,
    required this.statusColor,
    required this.onEdit,
    required this.onShowLastRun,
  });

  final TaskItem task;
  final NeoAgentController controller;
  final Color statusColor;
  final VoidCallback onEdit;
  final VoidCallback onShowLastRun;

  @override
  State<_TaskCard> createState() => _TaskCardState();
}

class _TaskCardState extends State<_TaskCard> {
  bool _expanded = false;

  static const int _collapsedLines = 2;

  bool _promptOverflows(String text, TextStyle style, double maxWidth) {
    final painter = TextPainter(
      text: TextSpan(text: text, style: style),
      maxLines: _collapsedLines,
      textDirection: TextDirection.ltr,
    )..layout(maxWidth: maxWidth);
    return painter.didExceedMaxLines;
  }

  Future<void> _runNow() async {
    try {
      await widget.controller.runTaskNow(widget.task.id);
    } catch (error) {
      if (!mounted) return;
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(content: Text(widget.controller.friendlyErrorMessage(error))),
      );
    }
  }

  void _onMenu(_TaskMenuAction action) {
    final task = widget.task;
    switch (action) {
      case _TaskMenuAction.edit:
        widget.onEdit();
      case _TaskMenuAction.toggle:
        widget.controller.toggleTask(task);
      case _TaskMenuAction.lastRun:
        widget.onShowLastRun();
      case _TaskMenuAction.delete:
        _confirmDelete(
          context,
          title: appStrings.deleteTask,
          message: appStrings.thisWillRemoveArg1(task.name),
          onConfirm: () => widget.controller.deleteTask(task.id),
        );
    }
  }

  /// The icon of what starts it; several things share the bolt of the editor.
  IconData _icon(TaskBlocks blocks) => switch (widget.task.triggers) {
    [] => Icons.touch_app_outlined,
    [final only] =>
      blocks.trigger(only.type, only.config)?.icon ?? Icons.schedule_rounded,
    _ => Icons.bolt_rounded,
  };

  @override
  Widget build(BuildContext context) {
    final task = widget.task;
    final remaining = widget.controller.taskRunCooldownSeconds(task.id);
    final tone = !task.enabled
        ? _textMuted
        : task.loopPaused
        ? _warning
        : task.lastRunFailed
        ? _danger
        : _success;
    final promptStyle = TextStyle(
      color: _textSecondary,
      fontSize: 13.5,
      height: 1.45,
    );
    final blocks = widget.controller.taskBlocks;
    final nextRun = task.nextRun;
    final meta = <String>[
      if (task.enabled && nextRun != null)
        appStrings.routineNextRunArg1(taskMoment(nextRun)),
      if (task.lastRunLabel.isNotEmpty) appStrings.lastRunArg1(task.lastRunLabel),
    ];
    final sentence = taskSentence(
      blocks,
      triggers: task.triggers.map((trigger) => trigger.toJson()),
      conditions: task.conditions,
      taskNames: <int, String>{
        for (final other in widget.controller.taskItems) other.id: other.name,
      },
    );
    final skip = task.lastSkip;
    return Padding(
      padding: const EdgeInsets.only(bottom: 10),
      child: Material(
        color: _bgCard,
        borderRadius: BorderRadius.circular(AppRadius.card),
        child: InkWell(
          borderRadius: BorderRadius.circular(AppRadius.card),
          onTap: widget.onEdit,
          child: Container(
            padding: const EdgeInsets.fromLTRB(16, 14, 8, 14),
            decoration: BoxDecoration(
              borderRadius: BorderRadius.circular(AppRadius.card),
              border: Border.all(color: _border),
            ),
            child: Opacity(
              opacity: task.enabled ? 1 : 0.65,
              child: Row(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: <Widget>[
                  Container(
                    width: 38,
                    height: 38,
                    decoration: BoxDecoration(
                      color: tone.withValues(alpha: 0.14),
                      borderRadius: BorderRadius.circular(12),
                      border: Border.all(color: tone.withValues(alpha: 0.32)),
                    ),
                    child: Icon(
                      task.enabled
                          ? _icon(blocks)
                          : Icons.pause_rounded,
                      size: 20,
                      color: tone,
                    ),
                  ),
                  const SizedBox(width: 14),
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: <Widget>[
                        Row(
                          children: <Widget>[
                            Flexible(
                              child: Text(
                                task.name,
                                maxLines: 1,
                                overflow: TextOverflow.ellipsis,
                                style: const TextStyle(
                                  fontSize: 15,
                                  fontWeight: FontWeight.w700,
                                ),
                              ),
                            ),
                            if (!task.enabled) ...<Widget>[
                              const SizedBox(width: 8),
                              _StatusPill(label: appStrings.paused, color: _textMuted),
                            ],
                            if (task.loopPaused) ...<Widget>[
                              const SizedBox(width: 8),
                              _StatusPill(
                                label: appStrings.loopPaused,
                                color: _warning,
                              ),
                            ],
                          ],
                        ),
                        const SizedBox(height: 3),
                        Text(
                          sentence,
                          maxLines: 3,
                          overflow: TextOverflow.ellipsis,
                          style: const TextStyle(fontSize: 13, height: 1.4),
                        ),
                        if (meta.isNotEmpty) ...<Widget>[
                          const SizedBox(height: 3),
                          Text(
                            meta.join('  ·  '),
                            maxLines: 2,
                            overflow: TextOverflow.ellipsis,
                            style: TextStyle(color: _textMuted, fontSize: 12.5),
                          ),
                        ],
                        if (skip != null) ...<Widget>[
                          const SizedBox(height: 4),
                          Text(
                            appStrings.routineHeldBackArg1Arg2(
                              skip.at == null ? '' : taskMoment(skip.at!),
                              skip.conditions
                                  .map(
                                    (condition) => describeTaskCondition(
                                      blocks,
                                      condition,
                                    ),
                                  )
                                  .join(', '),
                            ),
                            maxLines: 2,
                            overflow: TextOverflow.ellipsis,
                            style: TextStyle(
                              color: _textSecondary,
                              fontSize: 12.5,
                            ),
                          ),
                        ],
                        if (task.prompt.trim().isNotEmpty) ...<Widget>[
                          const SizedBox(height: 8),
                          LayoutBuilder(
                            builder: (context, constraints) {
                              final overflows = _promptOverflows(
                                task.prompt,
                                promptStyle,
                                constraints.maxWidth,
                              );
                              return Column(
                                crossAxisAlignment: CrossAxisAlignment.start,
                                children: <Widget>[
                                  AnimatedSize(
                                    duration: const Duration(milliseconds: 180),
                                    curve: Curves.easeOut,
                                    alignment: Alignment.topLeft,
                                    child: Text(
                                      task.prompt,
                                      maxLines: _expanded
                                          ? null
                                          : _collapsedLines,
                                      overflow: _expanded
                                          ? TextOverflow.visible
                                          : TextOverflow.ellipsis,
                                      style: promptStyle,
                                    ),
                                  ),
                                  if (overflows || _expanded)
                                    InkWell(
                                      borderRadius: BorderRadius.circular(6),
                                      onTap: () => setState(
                                        () => _expanded = !_expanded,
                                      ),
                                      child: Padding(
                                        padding: const EdgeInsets.symmetric(
                                          vertical: 4,
                                        ),
                                        child: Row(
                                          mainAxisSize: MainAxisSize.min,
                                          children: <Widget>[
                                            Text(
                                              _expanded
                                                  ? appStrings.showLess
                                                  : appStrings.showMore,
                                              style: TextStyle(
                                                color: _accent,
                                                fontSize: 12.5,
                                                fontWeight: FontWeight.w600,
                                              ),
                                            ),
                                            Icon(
                                              _expanded
                                                  ? Icons.expand_less_rounded
                                                  : Icons.expand_more_rounded,
                                              size: 16,
                                              color: _accent,
                                            ),
                                          ],
                                        ),
                                      ),
                                    ),
                                ],
                              );
                            },
                          ),
                        ],
                        if (task.lastRunFailed &&
                            task.lastRunError.trim().isNotEmpty) ...<Widget>[
                          const SizedBox(height: 8),
                          Row(
                            crossAxisAlignment: CrossAxisAlignment.start,
                            children: <Widget>[
                              Icon(
                                Icons.error_outline_rounded,
                                size: 15,
                                color: _danger,
                              ),
                              const SizedBox(width: 6),
                              Expanded(
                                child: Text(
                                  task.lastRunError,
                                  maxLines: 2,
                                  overflow: TextOverflow.ellipsis,
                                  style: TextStyle(
                                    color: _danger,
                                    fontSize: 12.5,
                                  ),
                                ),
                              ),
                            ],
                          ),
                        ],
                      ],
                    ),
                  ),
                  const SizedBox(width: 8),
                  Tooltip(
                    message: _manualRunButtonLabel(appStrings.runNow, remaining),
                    child: IconButton.filledTonal(
                      onPressed: widget.controller.canRunTaskNow(task.id)
                          ? _runNow
                          : null,
                      icon: const Icon(Icons.play_arrow_rounded),
                    ),
                  ),
                  PopupMenuButton<_TaskMenuAction>(
                    tooltip: appStrings.moreActions,
                    icon: Icon(Icons.more_vert_rounded, color: _textSecondary),
                    onSelected: _onMenu,
                    itemBuilder: (context) => <PopupMenuEntry<_TaskMenuAction>>[
                      PopupMenuItem(
                        value: _TaskMenuAction.edit,
                        child: ListTile(
                          dense: true,
                          contentPadding: EdgeInsets.zero,
                          leading: const Icon(Icons.edit_outlined),
                          title: Text(appStrings.edit),
                        ),
                      ),
                      PopupMenuItem(
                        value: _TaskMenuAction.toggle,
                        child: ListTile(
                          dense: true,
                          contentPadding: EdgeInsets.zero,
                          leading: Icon(
                            task.enabled
                                ? Icons.pause_circle_outline_rounded
                                : Icons.play_circle_outline_rounded,
                          ),
                          title: Text(
                            task.enabled
                                ? appStrings.pauseDevice
                                : appStrings.resumeDevice,
                          ),
                        ),
                      ),
                      if (task.lastRunId.trim().isNotEmpty)
                        PopupMenuItem(
                          value: _TaskMenuAction.lastRun,
                          child: ListTile(
                            dense: true,
                            contentPadding: EdgeInsets.zero,
                            leading: Icon(
                              Icons.history_rounded,
                              color: widget.statusColor,
                            ),
                            title: Text(appStrings.viewLastRun),
                          ),
                        ),
                      const PopupMenuDivider(),
                      PopupMenuItem(
                        value: _TaskMenuAction.delete,
                        child: ListTile(
                          dense: true,
                          contentPadding: EdgeInsets.zero,
                          leading: Icon(
                            Icons.delete_outline_rounded,
                            color: _danger,
                          ),
                          title: Text(
                            appStrings.delete,
                            style: TextStyle(color: _danger),
                          ),
                        ),
                      ),
                    ],
                  ),
                ],
              ),
            ),
          ),
        ),
      ),
    );
  }
}

/// Small heading that splits the task editor into its parts.
class _TaskEditorSectionLabel extends StatelessWidget {
  const _TaskEditorSectionLabel(this.text);

  final String text;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.only(top: 20, bottom: 8),
      child: Text(
        text.toUpperCase(),
        style: TextStyle(
          color: _textMuted,
          fontSize: 11.5,
          fontWeight: FontWeight.w700,
          letterSpacing: 0.6,
        ),
      ),
    );
  }
}

/// A slim tappable row in the task editor, in place of a tall input box.
class _TaskEditorTile extends StatelessWidget {
  const _TaskEditorTile({required this.child});

  final Widget child;

  @override
  Widget build(BuildContext context) {
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 10),
      decoration: BoxDecoration(
        color: _bgSecondary.withValues(alpha: 0.7),
        borderRadius: BorderRadius.circular(AppRadius.tag + 2),
        border: Border.all(color: _border),
      ),
      child: child,
    );
  }
}
