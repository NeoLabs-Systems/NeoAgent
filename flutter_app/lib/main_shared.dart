part of 'main.dart';

String _formatCaughtError(Object error) => formatCaughtError(error);

// Markdown from the model never loads an image by itself: an image URL built
// from private data leaks it to that host the moment it renders. The image
// shows as a chip naming its host, and opens only when tapped.
Widget _markdownImageLink(MarkdownImageConfig config) {
  final uri = config.uri;
  final alt = config.alt?.trim() ?? '';
  final host = uri.host.isNotEmpty ? uri.host : uri.toString();
  final canOpen = uri.scheme == 'https' || uri.scheme == 'http';
  return ActionChip(
    avatar: const Icon(Icons.image_outlined, size: 16),
    label: Text(alt.isEmpty ? host : '$alt · $host'),
    onPressed: canOpen
        ? () => url_launcher.launchUrl(
            uri,
            mode: url_launcher.LaunchMode.externalApplication,
          )
        : null,
  );
}

String _formatTokenCount(int amount) {
  if (amount >= 1000000) {
    final value = amount / 1000000;
    return '${value == value.truncateToDouble() ? value.toInt() : value.toStringAsFixed(1)}M';
  }
  if (amount >= 1000) {
    final value = amount / 1000;
    return '${value == value.truncateToDouble() ? value.toInt() : value.toStringAsFixed(1)}k';
  }
  return amount.toString();
}

String _durationLabel(Duration remaining) {
  if (remaining.inHours > 0) {
    return appStrings.arg1HArg2M(
      remaining.inHours,
      remaining.inMinutes.remainder(60),
    );
  }
  return '${remaining.inMinutes + 1}m';
}

/// Describes when the window recovers: while the limit is reached that is the
/// moment enough usage ages out to run again, otherwise it is when the window's
/// current usage has fully expired.
String? _usageWindowResetLabel({
  required bool reached,
  required DateTime? recoversAt,
  required DateTime? fullResetAt,
}) {
  final now = DateTime.now();
  if (reached) {
    if (recoversAt == null) return appStrings.availableAgainShortly;
    final remaining = recoversAt.difference(now);
    if (remaining.isNegative) return appStrings.availableAgainShortly;
    return appStrings.availableAgainInArg1(_durationLabel(remaining));
  }
  if (fullResetAt == null) return null;
  final remaining = fullResetAt.difference(now);
  if (remaining.isNegative) return null;
  return appStrings.usageFullyResetsInArg1(_durationLabel(remaining));
}

EdgeInsets _pagePadding(BuildContext context) {
  final width = MediaQuery.sizeOf(context).width;
  if (width >= 1280) {
    return const EdgeInsets.fromLTRB(40, 34, 40, 40);
  }
  if (width >= 900) {
    return const EdgeInsets.fromLTRB(30, 28, 30, 32);
  }
  return const EdgeInsets.fromLTRB(20, 20, 20, 28);
}

final ValueNotifier<bool> _partyModeEnabled = ValueNotifier<bool>(false);

/// Flat page backdrop for auth, setup, and launcher.
class _ControlSurfaceBackdrop extends StatelessWidget {
  const _ControlSurfaceBackdrop({required this.child});

  final Widget child;

  @override
  Widget build(BuildContext context) {
    return DecoratedBox(
      decoration: BoxDecoration(color: _bgPrimary),
      child: child,
    );
  }
}

class _EntranceMotion extends StatefulWidget {
  const _EntranceMotion({required this.child});

  final Widget child;

  @override
  State<_EntranceMotion> createState() => _EntranceMotionState();
}

class _EntranceMotionState extends State<_EntranceMotion> {
  bool _visible = false;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (mounted) {
        setState(() {
          _visible = true;
        });
      }
    });
  }

  @override
  Widget build(BuildContext context) {
    if (MediaQuery.disableAnimationsOf(context)) {
      return widget.child;
    }
    return AnimatedSlide(
      duration: const Duration(milliseconds: 700),
      curve: Curves.easeOutCubic,
      offset: _visible ? Offset.zero : const Offset(0, 0.035),
      child: AnimatedOpacity(
        duration: const Duration(milliseconds: 700),
        curve: Curves.easeOutCubic,
        opacity: _visible ? 1 : 0,
        child: widget.child,
      ),
    );
  }
}

/// Flat control-surface panel: an opaque card on a hairline border.
///
/// Replaces the former glass treatment (backdrop blur + liquid-metal overlay
/// + highlight sheen). Those layers cost a raster pass per card and read as
/// noise at this density; the surface now carries fill, border and radius
/// only, matching the sibling app's finish.
class _PanelSurface extends StatelessWidget {
  const _PanelSurface({
    required this.child,
    this.width,
    this.padding,
    this.borderRadius = const BorderRadius.all(
      Radius.circular(AppRadius.panel),
    ),
    this.fillColor,
    this.borderColor,
    this.boxShadow,
  });

  final Widget child;
  final double? width;
  final EdgeInsetsGeometry? padding;
  final BorderRadius borderRadius;
  final Color? fillColor;
  final Color? borderColor;
  final List<BoxShadow>? boxShadow;

  @override
  Widget build(BuildContext context) {
    return Container(
      width: width,
      padding: padding,
      decoration: BoxDecoration(
        color: fillColor ?? _bgCard,
        borderRadius: borderRadius,
        border: Border.all(color: borderColor ?? _border),
        boxShadow: boxShadow,
      ),
      clipBehavior: Clip.antiAlias,
      child: child,
    );
  }
}

List<AppSection> _mainSections(NeoAgentController controller) {
  return <AppSection>[
    AppSection.chat,
    AppSection.devices,
    AppSection.tasks,
    AppSection.integrations,
    AppSection.memory,
    if (controller.showHealthSection) AppSection.health,
    AppSection.runs,
    AppSection.settings,
    AppSection.team,
    // Shown for admin accounts only; the server enforces it on every request.
    if (controller.isAdmin) AppSection.admin,
  ];
}

/// Sections belonging to [group], in the order the navigation shows them.
List<AppSection> _groupSections(
  NeoAgentController controller,
  SidebarGroup group,
) {
  return _mainSections(
    controller,
  ).where((section) => section.group == group).toList();
}

/// The section a group opens on when it is selected as a whole.
AppSection _groupDefaultSection(
  NeoAgentController controller,
  SidebarGroup group,
) {
  final sections = _groupSections(controller, group);
  return sections.isEmpty ? AppSection.chat : sections.first;
}

/// The rail's navigation. Settings is not listed: the account button at the
/// foot of the rail is its one entry.
List<Widget> _buildSidebarItems(
  NeoAgentController controller, {
  required ValueChanged<AppSection> onSelect,
  required SidebarGroup? expandedGroup,
  required ValueChanged<SidebarGroup> onToggleGroup,
}) {
  final widgets = <Widget>[];
  final mainSections = _mainSections(controller);
  final current = controller.selectedSection.canonicalSection;
  for (final group in SidebarGroup.values) {
    if (group == SidebarGroup.settings) continue;
    final sections = mainSections
        .where((section) => section.group == group)
        .toList();
    if (sections.isEmpty) {
      continue;
    }

    final parentSection = sections.first;
    final hasChildren = sections.length > 1;
    final active = current == parentSection;
    final expanded = expandedGroup == group;

    widgets.add(
      _SidebarButton(
        label: group.label,
        icon: group.icon,
        active: active,
        trailing: hasChildren
            ? Icon(
                expanded ? Icons.expand_less : Icons.expand_more,
                size: 16,
                color: active ? _textSecondary : _textMuted,
              )
            : null,
        onTap: hasChildren
            ? () => onToggleGroup(group)
            : () => onSelect(parentSection),
      ),
    );

    if (!hasChildren || !expanded) {
      continue;
    }

    widgets.add(
      _SidebarSubnav(
        children: sections
            .map(
              (section) => _SidebarButton(
                label: section.label,
                icon: section.icon,
                active: current == section,
                iconSize: 16,
                fontSize: 13,
                compact: true,
                onTap: () => onSelect(section),
              ),
            )
            .toList(growable: false),
      ),
    );
  }
  return widgets;
}

Future<void> _confirmDelete(
  BuildContext context, {
  required String title,
  required String message,
  required Future<void> Function() onConfirm,
  String confirmLabel = 'Delete',
}) async {
  final confirmed = await showDialog<bool>(
    context: context,
    builder: (context) {
      return AlertDialog(
        backgroundColor: _bgCard,
        title: Text(title),
        content: Text(message),
        actions: <Widget>[
          TextButton(
            onPressed: () => Navigator.of(context).pop(false),
            child: Text(appStrings.cancel),
          ),
          FilledButton(
            onPressed: () => Navigator.of(context).pop(true),
            child: Text(confirmLabel),
          ),
        ],
      );
    },
  );
  if (confirmed == true) {
    await onConfirm();
  }
}

Widget _buildHealthSummaryPills(Map<String, dynamic> summary) {
  return Wrap(
    spacing: 10,
    runSpacing: 10,
    children: <Widget>[
      _MetaPill(
        icon: Icons.directions_walk_outlined,
        label: appStrings.stepsArg1(_asInt(summary['stepsTotal'])),
      ),
      _MetaPill(
        icon: Icons.favorite_outline,
        label: appStrings.heartArg1Records(
          _asInt(summary['heartRateRecordCount']),
        ),
      ),
      _MetaPill(
        icon: Icons.bedtime_outlined,
        label: appStrings.sleepArg1Sessions(
          _asInt(summary['sleepSessionCount']),
        ),
      ),
      _MetaPill(
        icon: Icons.fitness_center_outlined,
        label: appStrings.exerciseArg1Sessions(
          _asInt(summary['exerciseSessionCount']),
        ),
      ),
      _MetaPill(
        icon: Icons.monitor_weight_outlined,
        label: appStrings.weightArg1Records(
          _asInt(summary['weightRecordCount']),
        ),
      ),
    ],
  );
}

class _PageTitle extends StatelessWidget {
  const _PageTitle({
    required this.title,
    required this.subtitle,
    this.trailing,
  });

  final String title;
  final String subtitle;
  final Widget? trailing;

  @override
  Widget build(BuildContext context) {
    final compact = MediaQuery.sizeOf(context).width < 760;
    final titleStyle = compact
        ? _displayTitleStyle(22)
        : _displayTitleStyle(32);
    final subtitleStyle = TextStyle(
      color: _textSecondary,
      height: compact ? 1.38 : 1.5,
    );
    return _EntranceMotion(
      child: Padding(
        padding: EdgeInsets.only(bottom: compact ? 16 : 24),
        child: compact
            ? Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: <Widget>[
                  Text(
                    title,
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: titleStyle,
                  ),
                  const SizedBox(height: 8),
                  ConstrainedBox(
                    constraints: const BoxConstraints(maxWidth: 720),
                    child: Text(subtitle, style: subtitleStyle),
                  ),
                  if (trailing != null) ...<Widget>[
                    const SizedBox(height: 12),
                    trailing!,
                  ],
                ],
              )
            : Row(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: <Widget>[
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: <Widget>[
                        Text(title, style: titleStyle),
                        const SizedBox(height: 10),
                        ConstrainedBox(
                          constraints: const BoxConstraints(maxWidth: 760),
                          child: Text(subtitle, style: subtitleStyle),
                        ),
                      ],
                    ),
                  ),
                  if (trailing != null) trailing!,
                ],
              ),
      ),
    );
  }
}

IconData _runPhaseIcon(String phase) {
  switch (phase.toLowerCase()) {
    case 'thinking':
      return Icons.psychology_outlined;
    case 'analyzing':
      return Icons.analytics_outlined;
    case 'planning':
      return Icons.list_alt_outlined;
    case 'verifying':
      return Icons.fact_check_outlined;
    case 'streaming':
    case 'responding':
      return Icons.chat_outlined;
    case 'awaiting approval':
      return Icons.lock_clock_outlined;
    case 'incorporating steering':
      return Icons.tune_outlined;
    case 'completed':
      return Icons.check_circle_outline_rounded;
    case 'stopped':
    case 'stopping':
      return Icons.stop_circle_outlined;
    default:
      return Icons.sync_outlined;
  }
}

Color _runPhaseColor(String phase) {
  switch (phase.toLowerCase()) {
    case 'thinking':
    case 'analyzing':
    case 'planning':
      return _info;
    case 'verifying':
      return _accentAlt;
    case 'awaiting approval':
      return _warning;
    case 'completed':
      return _success;
    case 'stopped':
    case 'stopping':
      return _textSecondary;
    default:
      return _accent;
  }
}

class _RunStatusPanel extends StatelessWidget {
  const _RunStatusPanel({
    required this.run,
    required this.tools,
    this.activeDeviceLabel,
    this.onOpenDevices,
    this.runTree,
  });

  static const double _timelineViewportHeight = 188;

  final ActiveRunState? run;
  final List<ToolEventItem> tools;
  final String? activeDeviceLabel;
  final VoidCallback? onOpenDevices;

  /// The runs this run started, shown under its timeline.
  final Widget? runTree;

  @override
  Widget build(BuildContext context) {
    final runningCount = tools.where((tool) => tool.status == 'running').length;
    final helperCount = tools.where((tool) => tool.isHelperRelated).length;
    final webCount = tools.where((tool) => tool.isWebRelated).length;
    final phase = run?.phase ?? '';
    final phaseColor = _runPhaseColor(phase);
    final isDeepRun = (run?.iteration ?? 0) >= 8;

    return Card(
      child: Padding(
        padding: const EdgeInsets.all(18),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: <Widget>[
            Row(
              children: <Widget>[
                if (phase.isNotEmpty) ...<Widget>[
                  _PulseHalo(
                    color: phaseColor,
                    animate:
                        phase.toLowerCase() != 'completed' &&
                        phase.toLowerCase() != 'stopped',
                    child: Container(
                      width: 30,
                      height: 30,
                      decoration: BoxDecoration(
                        color: phaseColor.withValues(alpha: 0.14),
                        shape: BoxShape.circle,
                        border: Border.all(
                          color: phaseColor.withValues(alpha: 0.28),
                        ),
                      ),
                      child: Icon(
                        _runPhaseIcon(phase),
                        size: 16,
                        color: phaseColor,
                      ),
                    ),
                  ),
                  const SizedBox(width: 12),
                ],
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: <Widget>[
                      Text(
                        run?.title ?? appStrings.liveRun,
                        style: TextStyle(
                          fontSize: 16,
                          fontWeight: FontWeight.w700,
                        ),
                      ),
                      const SizedBox(height: 4),
                      Text(
                        run == null
                            ? appStrings.waitingForRunEvents
                            : [
                                '${run!.phase}${run!.iteration > 0 ? ' · step ${run!.iteration}' : ''}',
                                if (run!.pendingSteeringCount > 0)
                                  appStrings.arg1SteeringArg2Queued(
                                    run!.pendingSteeringCount,
                                    run!.pendingSteeringCount == 1
                                        ? 'update'
                                        : 'updates',
                                  ),
                              ].join(' · '),
                        style: TextStyle(
                          color: phase.isNotEmpty
                              ? phaseColor.withValues(alpha: 0.8)
                              : _textSecondary,
                          fontSize: 12.5,
                        ),
                      ),
                    ],
                  ),
                ),
                if (run != null && run!.model.isNotEmpty)
                  _MetaPill(label: run!.model, icon: Icons.memory_outlined),
              ],
            ),
            if (activeDeviceLabel != null &&
                activeDeviceLabel!.trim().isNotEmpty) ...<Widget>[
              const SizedBox(height: 10),
              Wrap(
                spacing: 8,
                runSpacing: 6,
                children: <Widget>[
                  _MetaPill(
                    label: appStrings.workingOnArg1(activeDeviceLabel!.trim()),
                    icon: Icons.laptop_mac_outlined,
                    color: _info,
                  ),
                ],
              ),
            ],
            if (tools.isNotEmpty) ...<Widget>[
              const SizedBox(height: 14),
              Wrap(
                spacing: 10,
                runSpacing: 10,
                children: <Widget>[
                  _MetaPill(
                    label: appStrings.arg1Events(tools.length),
                    icon: Icons.timeline_outlined,
                  ),
                  if (runningCount > 0)
                    _MetaPill(
                      label: appStrings.arg1Active(runningCount),
                      icon: Icons.sync_outlined,
                      color: _warning,
                    ),
                  if (webCount > 0)
                    _MetaPill(
                      label: appStrings.arg1Web(webCount),
                      icon: Icons.language_outlined,
                    ),
                  if (helperCount > 0)
                    _MetaPill(
                      label: appStrings.arg1Helpers(helperCount),
                      icon: Icons.account_tree_outlined,
                    ),
                  if (isDeepRun)
                    _MetaPill(
                      label: appStrings.deepRunStepArg1(run!.iteration),
                      icon: Icons.warning_amber_outlined,
                      color: _warning,
                    ),
                ],
              ),
              const SizedBox(height: 14),
              SizedBox(
                height: _timelineViewportHeight,
                child: ListView.separated(
                  primary: false,
                  padding: EdgeInsets.zero,
                  physics: const ClampingScrollPhysics(),
                  itemCount: tools.length,
                  separatorBuilder: (context, _) => const SizedBox(height: 12),
                  itemBuilder: (context, index) => _ToolEventTimelineRow(
                    tool: tools[index],
                    isLast: index == tools.length - 1,
                    onOpenDevices: onOpenDevices,
                  ),
                ),
              ),
            ] else
              Text(
                appStrings.waitingForTaskEvents,
                style: TextStyle(color: _textSecondary),
              ),
            ?runTree,
          ],
        ),
      ),
    );
  }
}

class _ToolEventTimelineRow extends StatelessWidget {
  const _ToolEventTimelineRow({
    required this.tool,
    required this.isLast,
    this.onOpenDevices,
  });

  final ToolEventItem tool;
  final bool isLast;
  final VoidCallback? onOpenDevices;

  @override
  Widget build(BuildContext context) {
    Color color;
    final running = tool.status == 'running';
    switch (tool.status) {
      case 'running':
        color = _warning;
        break;
      case 'failed':
        color = _danger;
        break;
      default:
        color = _success;
    }
    return Row(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: <Widget>[
        SizedBox(
          width: 28,
          child: Column(
            children: <Widget>[
              _PulseHalo(
                color: color,
                animate: running,
                child: Container(
                  width: 28,
                  height: 28,
                  decoration: BoxDecoration(
                    gradient: LinearGradient(
                      colors: <Color>[
                        color.withValues(alpha: running ? 0.26 : 0.16),
                        color.withValues(alpha: 0.08),
                      ],
                      begin: Alignment.topLeft,
                      end: Alignment.bottomRight,
                    ),
                    shape: BoxShape.circle,
                    border: Border.all(color: color.withValues(alpha: 0.24)),
                  ),
                  child: Icon(tool.laneIcon, size: 16, color: color),
                ),
              ),
              if (!isLast)
                Container(
                  width: 2,
                  height: 62,
                  margin: const EdgeInsets.only(top: 6),
                  decoration: BoxDecoration(
                    color: _border,
                    borderRadius: BorderRadius.circular(999),
                  ),
                ),
            ],
          ),
        ),
        const SizedBox(width: 12),
        Expanded(
          child: Container(
            padding: const EdgeInsets.all(12),
            decoration: BoxDecoration(
              gradient: LinearGradient(
                colors: <Color>[
                  _bgSecondary,
                  if (running) color.withValues(alpha: 0.055) else _bgCard,
                ],
                begin: Alignment.topLeft,
                end: Alignment.bottomRight,
              ),
              borderRadius: BorderRadius.circular(14),
              border: Border.all(
                color: running ? color.withValues(alpha: 0.25) : _border,
              ),
            ),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: <Widget>[
                Row(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: <Widget>[
                    Expanded(
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: <Widget>[
                          Text(
                            tool.toolName,
                            style: TextStyle(fontWeight: FontWeight.w700),
                          ),
                          const SizedBox(height: 4),
                          Wrap(
                            spacing: 6,
                            runSpacing: 4,
                            crossAxisAlignment: WrapCrossAlignment.center,
                            children: <Widget>[
                              Text(
                                tool.laneLabel,
                                style: TextStyle(
                                  color: _textSecondary,
                                  fontSize: 12,
                                  fontWeight: FontWeight.w600,
                                ),
                              ),
                              if (tool.device != null &&
                                  tool.device!.label.isNotEmpty)
                                Container(
                                  padding: const EdgeInsets.symmetric(
                                    horizontal: 7,
                                    vertical: 2,
                                  ),
                                  decoration: BoxDecoration(
                                    color: (tool.device!.isCloud
                                            ? _textSecondary
                                            : _info)
                                        .withValues(alpha: 0.12),
                                    borderRadius: BorderRadius.circular(999),
                                    border: Border.all(
                                      color: (tool.device!.isCloud
                                              ? _textSecondary
                                              : _info)
                                          .withValues(alpha: 0.28),
                                    ),
                                  ),
                                  child: Text(
                                    'on ${tool.device!.label}',
                                    style: TextStyle(
                                      color: tool.device!.isCloud
                                          ? _textSecondary
                                          : _info,
                                      fontSize: 11,
                                      fontWeight: FontWeight.w600,
                                    ),
                                  ),
                                ),
                            ],
                          ),
                        ],
                      ),
                    ),
                    _StatusPill(label: tool.statusLabel, color: color),
                  ],
                ),
                if (tool.summary.isNotEmpty) ...<Widget>[
                  const SizedBox(height: 8),
                  Text(
                    _formatDeviceErrorSummary(tool),
                    style: TextStyle(
                      color: tool.status == 'failed' ? _danger : _textSecondary,
                      height: 1.45,
                    ),
                  ),
                  if (tool.status == 'failed' &&
                      _isDeviceErrorSummary(tool.summary) &&
                      onOpenDevices != null) ...<Widget>[
                    const SizedBox(height: 6),
                    TextButton.icon(
                      onPressed: onOpenDevices,
                      style: TextButton.styleFrom(
                        padding: const EdgeInsets.symmetric(
                          horizontal: 10,
                          vertical: 4,
                        ),
                        minimumSize: Size.zero,
                        tapTargetSize: MaterialTapTargetSize.shrinkWrap,
                      ),
                      icon: const Icon(Icons.devices_outlined, size: 14),
                      label: const Text(
                        'Open Devices',
                        style: TextStyle(fontSize: 12),
                      ),
                    ),
                  ],
                ],
              ],
            ),
          ),
        ),
      ],
    );
  }

  static bool _isDeviceErrorSummary(String text) {
    final lower = text.toLowerCase();
    return lower.contains('is offline') ||
        lower.contains('is paused') ||
        lower.contains('has been revoked') ||
        lower.contains('was not found') ||
        lower.contains('multiple desktop companions') ||
        lower.contains('is ambiguous');
  }

  static String _formatDeviceErrorSummary(ToolEventItem tool) {
    if (tool.status != 'failed' || !_isDeviceErrorSummary(tool.summary)) {
      return tool.compactSummary;
    }
    final match = RegExp(
      r'\(last seen ([^)]+)\)',
      caseSensitive: false,
    ).firstMatch(tool.summary);
    if (match != null) {
      final ts = _parseOptionalTimestamp(match.group(1));
      if (ts != null) {
        final diff = DateTime.now().difference(ts);
        final rel = diff.inSeconds < 60
            ? 'just now'
            : (diff.inMinutes < 60
                ? '${diff.inMinutes}m ago'
                : (diff.inHours < 24
                    ? '${diff.inHours}h ago'
                    : '${diff.inDays}d ago'));
        return tool.summary
            .replaceFirst(match.group(0)!, '· last seen $rel')
            .replaceAll(' .', '');
      }
    }
    return tool.compactSummary;
  }
}

class _SettingToggle extends StatelessWidget {
  const _SettingToggle({
    required this.title,
    required this.subtitle,
    required this.value,
    required this.onChanged,
  });

  final String title;
  final String subtitle;
  final bool value;
  final ValueChanged<bool> onChanged;

  @override
  Widget build(BuildContext context) {
    return SwitchListTile(
      value: value,
      contentPadding: EdgeInsets.zero,
      title: Text(title),
      subtitle: Text(subtitle),
      onChanged: onChanged,
    );
  }
}

class _OverviewCard extends StatelessWidget {
  const _OverviewCard({
    required this.title,
    required this.value,
    required this.helper,
  });

  final String title;
  final String value;
  final String helper;

  @override
  Widget build(BuildContext context) {
    return _EntranceMotion(
      child: Card(
        child: Padding(
          padding: const EdgeInsets.all(22),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: <Widget>[
              Container(
                width: 34,
                height: 4,
                decoration: BoxDecoration(
                  gradient: LinearGradient(
                    colors: <Color>[
                      _accentHover,
                      _accentAlt.withValues(alpha: 0.9),
                    ],
                  ),
                  borderRadius: BorderRadius.circular(999),
                ),
              ),
              const SizedBox(height: 16),
              Text(
                title.toUpperCase(),
                style: TextStyle(
                  color: _textSecondary,
                  fontSize: 11,
                  fontWeight: FontWeight.w700,
                  letterSpacing: 1.2,
                ),
              ),
              const SizedBox(height: 10),
              Text(value, style: _displayTitleStyle(28)),
              const SizedBox(height: 12),
              Text(
                helper,
                style: TextStyle(color: _textSecondary, height: 1.45),
              ),
            ],
          ),
        ),
      ),
    );
  }
}

class _EmptyCard extends StatelessWidget {
  const _EmptyCard({required this.title, required this.subtitle, this.action});

  final String title;
  final String subtitle;
  final Widget? action;

  @override
  Widget build(BuildContext context) {
    return _EntranceMotion(
      child: Card(
        child: Padding(
          padding: const EdgeInsets.all(34),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: <Widget>[
              _EmptyState(title: title, subtitle: subtitle),
              if (action != null) ...<Widget>[
                const SizedBox(height: AppSpacing.md),
                action!,
              ],
            ],
          ),
        ),
      ),
    );
  }
}

class _SectionTitle extends StatelessWidget {
  const _SectionTitle(this.text);

  final String text;

  @override
  Widget build(BuildContext context) {
    return Text(
      text.toUpperCase(),
      style: TextStyle(
        fontSize: 12,
        fontWeight: FontWeight.w800,
        letterSpacing: 1.1,
        color: _textSecondary,
      ),
    );
  }
}

class _DotStatus extends StatelessWidget {
  const _DotStatus({required this.label, required this.color});

  final String label;
  final Color color;

  @override
  Widget build(BuildContext context) {
    return _PulseHalo(
      color: color,
      child: _PanelSurface(
        padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 8),
        borderRadius: BorderRadius.circular(999),
        fillColor: _bgSecondary.withValues(alpha: 0.3),
        borderColor: color.withValues(alpha: 0.24),
        child: Row(
          mainAxisSize: MainAxisSize.min,
          children: <Widget>[
            Container(
              width: 8,
              height: 8,
              decoration: BoxDecoration(
                color: color,
                shape: BoxShape.circle,
                boxShadow: <BoxShadow>[
                  BoxShadow(
                    color: color.withValues(alpha: 0.42),
                    blurRadius: 9,
                    spreadRadius: 1,
                  ),
                ],
              ),
            ),
            const SizedBox(width: 8),
            Text(label),
          ],
        ),
      ),
    );
  }
}

class _PulseHalo extends StatefulWidget {
  const _PulseHalo({
    required this.child,
    required this.color,
    this.animate = true,
  });

  final Widget child;
  final Color color;
  final bool animate;

  @override
  State<_PulseHalo> createState() => _PulseHaloState();
}

class _PulseHaloState extends State<_PulseHalo>
    with SingleTickerProviderStateMixin {
  late final AnimationController _controller;

  @override
  void initState() {
    super.initState();
    _controller = AnimationController(
      vsync: this,
      duration: const Duration(milliseconds: 1600),
    );
    if (widget.animate) {
      _controller.repeat(reverse: true);
    }
  }

  @override
  void didUpdateWidget(_PulseHalo oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (widget.animate != oldWidget.animate) {
      if (widget.animate) {
        _controller.repeat(reverse: true);
      } else {
        _controller.stop();
        _controller.value = 0.0;
      }
    }
  }

  @override
  void dispose() {
    _controller.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    if (!widget.animate) {
      return widget.child;
    }
    return AnimatedBuilder(
      animation: _controller,
      builder: (context, child) {
        final t = Curves.easeInOut.transform(_controller.value);
        return DecoratedBox(
          decoration: BoxDecoration(
            borderRadius: BorderRadius.circular(999),
            boxShadow: <BoxShadow>[
              BoxShadow(
                color: widget.color.withValues(alpha: 0.04 + t * 0.08),
                blurRadius: 12 + t * 10,
                spreadRadius: t * 1.5,
              ),
            ],
          ),
          child: child,
        );
      },
      child: widget.child,
    );
  }
}

class _SidebarButton extends StatelessWidget {
  const _SidebarButton({
    required this.label,
    required this.icon,
    this.active = false,
    this.iconSize = 18,
    this.fontSize = 13,
    this.compact = false,
    this.trailing,
    required this.onTap,
  });
  final String label;
  final IconData icon;
  final bool active;
  final double iconSize;
  final double fontSize;
  final bool compact;
  final Widget? trailing;
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) => NeoSidebarButton(
    label: label,
    icon: icon,
    active: active,
    iconSize: iconSize,
    fontSize: fontSize,
    compact: compact,
    trailing: trailing,
    onTap: onTap,
    palette: _palette,
  );
}

class _SidebarSubnav extends StatelessWidget {
  const _SidebarSubnav({required this.children});

  final List<Widget> children;

  @override
  Widget build(BuildContext context) {
    return Container(
      margin: const EdgeInsets.fromLTRB(14, 2, 0, 2),
      padding: const EdgeInsets.only(left: 12),
      decoration: BoxDecoration(
        border: Border(left: BorderSide(color: _border)),
      ),
      child: Column(children: children),
    );
  }
}

class _LogoBadge extends StatefulWidget {
  const _LogoBadge({required this.size});

  final double size;

  @override
  State<_LogoBadge> createState() => _LogoBadgeState();
}

class _LogoBadgeState extends State<_LogoBadge> {
  int _tapCount = 0;
  Timer? _tapResetTimer;
  Timer? _partyResetTimer;

  @override
  void dispose() {
    _tapResetTimer?.cancel();
    if (_partyResetTimer != null && _partyResetTimer!.isActive) {
      _partyResetTimer?.cancel();
      _partyModeEnabled.value = false;
    }
    super.dispose();
  }

  void _handleTap() {
    _tapResetTimer?.cancel();
    _tapCount += 1;
    if (_tapCount >= 5) {
      _tapCount = 0;
      _partyModeEnabled.value = true;
      _partyResetTimer?.cancel();
      _partyResetTimer = Timer(const Duration(seconds: 7), () {
        _partyModeEnabled.value = false;
      });
    } else {
      _tapResetTimer = Timer(const Duration(milliseconds: 1250), () {
        _tapCount = 0;
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    final isDark = Theme.of(context).brightness == Brightness.dark;
    return ValueListenableBuilder<bool>(
      valueListenable: _partyModeEnabled,
      builder: (context, partyMode, _) {
        return GestureDetector(
          onTap: _handleTap,
          child: AnimatedScale(
            duration: const Duration(milliseconds: 240),
            curve: Curves.easeOutBack,
            scale: partyMode ? 1.08 : 1,
            child: AnimatedContainer(
              duration: const Duration(milliseconds: 260),
              width: widget.size,
              height: widget.size,
              decoration: BoxDecoration(
                borderRadius: BorderRadius.circular(widget.size * 0.24),
                boxShadow: <BoxShadow>[
                  BoxShadow(
                    color: (partyMode ? _accentAlt : _accent).withValues(
                      alpha: partyMode ? 0.34 : 0.16,
                    ),
                    blurRadius: partyMode ? 28 : 14,
                    spreadRadius: partyMode ? 1 : 0,
                  ),
                ],
              ),
              child: Image.asset(
                isDark
                    ? 'assets/branding/app_icon_1024.png'
                    : 'assets/branding/app_icon_light_1024.png',
                width: widget.size,
                height: widget.size,
                filterQuality: FilterQuality.high,
              ),
            ),
          ),
        );
      },
    );
  }
}

class _BrandLockup extends StatelessWidget {
  const _BrandLockup({required this.logoSize});

  final double logoSize;

  @override
  Widget build(BuildContext context) {
    return Column(
      mainAxisSize: MainAxisSize.min,
      children: <Widget>[
        _LogoBadge(size: logoSize),
        const SizedBox(height: 18),
        Text(
          'NeoAgent',
          style: GoogleFonts.geist(
            fontSize: 28,
            fontWeight: FontWeight.w700,
            color: Theme.of(context).colorScheme.onSurface,
            letterSpacing: -0.4,
          ),
        ),
      ],
    );
  }
}

/// Date eyebrow + time-of-day greeting, left-aligned.
///
/// This is the chat empty state's headline — it shows only while the thread
/// is empty and gives way to the conversation on the first message.
class _GreetingHeader extends StatelessWidget {
  const _GreetingHeader({required this.subtitle});

  final String subtitle;

  static String greetingFor(int hour) {
    if (hour < 5) {
      return appStrings.goodEvening;
    }
    if (hour < 12) {
      return appStrings.goodMorning;
    }
    if (hour < 18) {
      return appStrings.goodAfternoon;
    }
    return appStrings.goodEvening;
  }

  /// Weekday and date in the app language, e.g. "WEDNESDAY · OCT 14" or
  /// "MITTWOCH · 14. OKT.".
  static String dateLabelFor(DateTime moment, String locale) {
    final weekday = DateFormat.EEEE(locale).format(moment);
    final date = DateFormat.MMMd(locale).format(moment);
    return '$weekday · $date'.toUpperCase();
  }

  @override
  Widget build(BuildContext context) {
    final moment = DateTime.now();
    final compact = MediaQuery.sizeOf(context).width < 760;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      mainAxisSize: MainAxisSize.min,
      children: <Widget>[
        Text(
          dateLabelFor(moment, Localizations.localeOf(context).toString()),
          style: GoogleFonts.geistMono(
            fontSize: 11,
            fontWeight: FontWeight.w600,
            letterSpacing: 1.8,
            color: _textMuted,
          ),
        ),
        const SizedBox(height: 8),
        Text(
          greetingFor(moment.hour),
          style: _displayTitleStyle(compact ? 24 : 32),
        ),
        const SizedBox(height: 10),
        ConstrainedBox(
          constraints: const BoxConstraints(maxWidth: 560),
          child: Text(
            subtitle,
            style: TextStyle(
              fontSize: 13.5,
              height: 1.5,
              color: _textSecondary,
            ),
          ),
        ),
      ],
    );
  }
}

/// A prompt starter on the greeting screen. Tapping one types its prompt into
/// the composer; it sends nothing on its own.
class _PromptStarter extends StatefulWidget {
  const _PromptStarter({
    required this.icon,
    required this.prompt,
    required this.caption,
    required this.onTap,
  });

  final IconData icon;
  final String prompt;
  final String caption;
  final VoidCallback onTap;

  @override
  State<_PromptStarter> createState() => _PromptStarterState();
}

class _PromptStarterState extends State<_PromptStarter> {
  bool _hovering = false;

  @override
  Widget build(BuildContext context) {
    final radius = BorderRadius.circular(AppRadius.card);
    return MouseRegion(
      onEnter: (_) => setState(() => _hovering = true),
      onExit: (_) => setState(() => _hovering = false),
      child: Material(
        color: Colors.transparent,
        child: InkWell(
          borderRadius: radius,
          onTap: widget.onTap,
          child: Container(
            padding: const EdgeInsets.fromLTRB(15, 14, 16, 14),
            decoration: BoxDecoration(
              color: _hovering ? _bgTertiary : _bgCard,
              borderRadius: radius,
              border: Border.all(color: _hovering ? _borderLight : _border),
            ),
            child: Row(
              children: <Widget>[
                Icon(widget.icon, size: 18, color: _accentAlt),
                const SizedBox(width: 12),
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    mainAxisSize: MainAxisSize.min,
                    children: <Widget>[
                      Text(
                        widget.prompt,
                        style: GoogleFonts.geist(
                          fontSize: 13,
                          fontWeight: FontWeight.w600,
                          color: _textPrimary,
                        ),
                      ),
                      const SizedBox(height: 3),
                      Text(
                        widget.caption,
                        style: TextStyle(
                          fontSize: 11.5,
                          height: 1.4,
                          color: _textMuted,
                        ),
                      ),
                    ],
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

class _EmptyState extends StatelessWidget {
  const _EmptyState({required this.title, required this.subtitle});

  final String title;
  final String subtitle;

  @override
  Widget build(BuildContext context) {
    return Column(
      mainAxisSize: MainAxisSize.min,
      children: <Widget>[
        Stack(
          alignment: Alignment.center,
          children: <Widget>[
            Container(
              width: 84,
              height: 84,
              decoration: BoxDecoration(
                shape: BoxShape.circle,
                gradient: SweepGradient(
                  colors: <Color>[
                    _accent.withValues(alpha: 0.20),
                    _accentAlt.withValues(alpha: 0.28),
                    Colors.transparent,
                    _accent.withValues(alpha: 0.20),
                  ],
                ),
              ),
            ),
            Container(
              width: 68,
              height: 68,
              decoration: BoxDecoration(
                shape: BoxShape.circle,
                color: _bgCard.withValues(alpha: 0.72),
                border: Border.all(color: _borderLight),
                boxShadow: <BoxShadow>[
                  BoxShadow(
                    color: _accent.withValues(alpha: 0.08),
                    blurRadius: 18,
                    offset: const Offset(0, 8),
                  ),
                ],
              ),
            ),
            const _LogoBadge(size: 48),
          ],
        ),
        const SizedBox(height: 16),
        Text(
          title,
          style: TextStyle(
            fontSize: 18,
            fontWeight: FontWeight.w700,
            letterSpacing: -0.3,
            color: _textPrimary,
          ),
        ),
        const SizedBox(height: 8),
        ConstrainedBox(
          constraints: const BoxConstraints(maxWidth: 360),
          child: Text(
            subtitle,
            textAlign: TextAlign.center,
            style: TextStyle(fontSize: 13.5, height: 1.45, color: _textMuted),
          ),
        ),
      ],
    );
  }
}

class _ChatBubble extends StatelessWidget {
  const _ChatBubble({
    required this.entry,
    this.onLoadRunDetail,
    this.onAnswerSurface,
    this.liveController,
    this.linkController,
  });

  final ChatEntry entry;
  final NeoAgentController? liveController;

  /// Opens the links in the message and names the app places they point at.
  final NeoAgentController? linkController;
  final Future<RunDetailSnapshot> Function(String runId)? onLoadRunDetail;

  /// Sends the answer to a question the agent asked as an A2UI surface.
  final A2uiAnswer? onAnswerSurface;

  Widget _messageMarkdown(BuildContext context, bool isUser) {
    final theme = Theme.of(context);
    return MarkdownBody(
      data: entry.content,
      selectable: false,
      sizedImageBuilder: _markdownImageLink,
      onTapLink: linkController == null
          ? null
          : (_, href, _) {
              if (href != null) {
                linkController!.openMessageLink(href);
              }
            },
      styleSheet: MarkdownStyleSheet.fromTheme(theme).copyWith(
        p: theme.textTheme.bodyMedium?.copyWith(
          color: isUser ? Colors.white : _textPrimary,
          fontSize: 14.5,
          height: 1.62,
        ),
        code: theme.textTheme.bodyMedium?.copyWith(
          fontFamily: GoogleFonts.geistMono().fontFamily,
          backgroundColor: _bgPrimary,
          color: isUser ? Colors.white : _textPrimary,
        ),
        blockquoteDecoration: BoxDecoration(
          borderRadius: BorderRadius.circular(14),
          color: const Color(0x22000000),
        ),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final isUser = entry.role == 'user';
    final isTransient = entry.transient;
    final sharedAttachments = (entry.metadata['sharedAttachments'] is List)
        ? (entry.metadata['sharedAttachments'] as List)
              .whereType<Map>()
              .map((item) => SharedChatAttachment.fromJson(item))
              .where((item) => item.isValid)
              .toList(growable: false)
        : const <SharedChatAttachment>[];

    if (entry.typing) {
      return _TypingIndicatorBubble(speaker: entry.roomSpeaker);
    }
    final roomSpeaker = isUser ? null : entry.roomSpeaker;
    final appLinks = !isUser && linkController != null
        ? _appLinksIn(entry.content)
        : const <AppLink>[];

    return Opacity(
      opacity: isTransient ? 0.92 : 1,
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        mainAxisAlignment: isUser
            ? MainAxisAlignment.end
            : MainAxisAlignment.start,
        children: <Widget>[
          if (!isUser) ...<Widget>[
            if (roomSpeaker != null)
              _ToolLetterBadge(name: roomSpeaker, size: 34)
            else
              _MessageAvatar(assistant: true, liveController: liveController),
            const SizedBox(width: 12),
          ],
          Flexible(
            child: ConstrainedBox(
              constraints: const BoxConstraints(maxWidth: 672),
              child: AnimatedContainer(
                duration: const Duration(milliseconds: 220),
                curve: Curves.easeOutCubic,
                padding: const EdgeInsets.symmetric(
                  horizontal: 20,
                  vertical: 16,
                ),
                decoration: BoxDecoration(
                  gradient: isUser
                      ? LinearGradient(
                          colors: <Color>[
                            _accentAlt,
                            Color.lerp(_accent, _accentAlt, 0.28)!,
                          ],
                          begin: Alignment.topLeft,
                          end: Alignment.bottomRight,
                        )
                      : null,
                  color: isUser ? null : _bgCard,
                  borderRadius: BorderRadius.only(
                    topLeft: Radius.circular(isUser ? 21 : 8),
                    topRight: Radius.circular(isUser ? 8 : 21),
                    bottomLeft: const Radius.circular(21),
                    bottomRight: const Radius.circular(21),
                  ),
                  border: Border.all(
                    color: isUser ? Colors.transparent : _border,
                  ),
                  boxShadow: <BoxShadow>[
                    BoxShadow(
                      color: Colors.black.withValues(alpha: 0.05),
                      blurRadius: 10,
                      offset: const Offset(0, 2),
                    ),
                  ],
                ),
                child: Column(
                  crossAxisAlignment: isUser
                      ? CrossAxisAlignment.end
                      : CrossAxisAlignment.start,
                  children: <Widget>[
                    if (roomSpeaker != null) _RoomSpeakerName(roomSpeaker),
                    if (!isUser && entry.agentTask != null)
                      _AgentTaskHeader(task: entry.agentTask!),
                    if (!isUser && entry.platformTag != null)
                      Padding(
                        padding: const EdgeInsets.only(bottom: 8),
                        child: _StatusPill(
                          label: entry.platformTag!,
                          color: entry.platform == 'live' ? _info : _warning,
                        ),
                      ),
                    if (!isUser && entry.a2uiSurface != null)
                      A2uiQuestion(
                        createSurface: entry.a2uiSurface!,
                        answered: entry.a2uiState != null,
                        // A question asked in a chat is answered there.
                        onAnswer: entry.platformTag == null
                            ? onAnswerSurface
                            : null,
                        fallback: _messageMarkdown(context, isUser),
                      )
                    else
                      _messageMarkdown(context, isUser),
                    if (appLinks.isNotEmpty) ...<Widget>[
                      const SizedBox(height: 12),
                      _AppLinkCards(
                        links: appLinks,
                        controller: linkController!,
                      ),
                    ],
                    if (sharedAttachments.isNotEmpty) ...<Widget>[
                      const SizedBox(height: 10),
                      _SharedAttachmentChipWrap(
                        attachments: sharedAttachments,
                        isUser: isUser,
                      ),
                    ],
                    if (!isUser &&
                        entry.runId?.trim().isNotEmpty == true) ...<Widget>[
                      const SizedBox(height: 6),
                      _MessageRunPreview(
                        runId: entry.runId!.trim(),
                        onLoadRunDetail: onLoadRunDetail,
                      ),
                    ],
                    const SizedBox(height: 10),
                    Text(
                      entry.createdAtLabel,
                      style: Theme.of(context).textTheme.bodySmall?.copyWith(
                        color: isUser
                            ? const Color(0xCCFFFFFF)
                            : _textSecondary,
                      ),
                    ),
                  ],
                ),
              ),
            ),
          ),
        ],
      ),
    );
  }
}

class _SharedAttachmentChipWrap extends StatelessWidget {
  const _SharedAttachmentChipWrap({
    required this.attachments,
    required this.isUser,
  });

  final List<SharedChatAttachment> attachments;
  final bool isUser;

  @override
  Widget build(BuildContext context) {
    return Wrap(
      spacing: 8,
      runSpacing: 8,
      children: attachments
          .map((attachment) {
            final mimeType = attachment.mimeType.toLowerCase();
            final icon = mimeType.startsWith('video/')
                ? Icons.videocam_outlined
                : mimeType.startsWith('image/')
                ? Icons.image_outlined
                : mimeType.startsWith('audio/')
                ? Icons.audiotrack_outlined
                : Icons.attach_file_rounded;
            return Container(
              padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 7),
              decoration: BoxDecoration(
                color: isUser ? const Color(0x1FFFFFFF) : _bgSecondary,
                borderRadius: BorderRadius.circular(999),
                border: Border.all(
                  color: isUser ? const Color(0x40FFFFFF) : _border,
                ),
              ),
              child: Row(
                mainAxisSize: MainAxisSize.min,
                children: <Widget>[
                  Icon(
                    icon,
                    size: 14,
                    color: isUser ? Colors.white : _textSecondary,
                  ),
                  const SizedBox(width: 6),
                  ConstrainedBox(
                    constraints: const BoxConstraints(maxWidth: 180),
                    child: Text(
                      attachment.name,
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                      style: TextStyle(
                        color: isUser ? Colors.white : _textPrimary,
                        fontSize: 12,
                      ),
                    ),
                  ),
                ],
              ),
            );
          })
          .toList(growable: false),
    );
  }
}

class _MessageRunPreview extends StatefulWidget {
  const _MessageRunPreview({
    required this.runId,
    required this.onLoadRunDetail,
  });

  final String runId;
  final Future<RunDetailSnapshot> Function(String runId)? onLoadRunDetail;

  @override
  State<_MessageRunPreview> createState() => _MessageRunPreviewState();
}

class _MessageRunPreviewState extends State<_MessageRunPreview> {
  bool _expanded = false;
  bool _loading = false;
  bool _failed = false;
  RunDetailSnapshot? _detail;

  @override
  void didUpdateWidget(covariant _MessageRunPreview oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.runId != widget.runId ||
        oldWidget.onLoadRunDetail != widget.onLoadRunDetail) {
      _detail = null;
      _failed = false;
      if (_expanded) {
        unawaited(_loadDetail());
      }
    }
  }

  // Details are fetched the first time the disclosure is opened, so a freshly
  // loaded thread issues no run requests at all.
  Future<void> _loadDetail() async {
    final load = widget.onLoadRunDetail;
    if (load == null || _loading) return;
    setState(() => _loading = true);
    try {
      final detail = await load(widget.runId);
      if (!mounted) return;
      setState(() {
        _detail = detail;
        _loading = false;
      });
    } catch (_) {
      if (!mounted) return;
      setState(() {
        _failed = true;
        _loading = false;
      });
    }
  }

  void _toggle() {
    setState(() => _expanded = !_expanded);
    if (_expanded && _detail == null && !_failed) {
      unawaited(_loadDetail());
    }
  }

  @override
  Widget build(BuildContext context) {
    if (widget.onLoadRunDetail == null) {
      return const SizedBox.shrink();
    }
    final detail = _detail;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: <Widget>[
        _MessageRunDisclosureHeader(expanded: _expanded, onTap: _toggle),
        if (_expanded) ...<Widget>[
          const SizedBox(height: 8),
          if (detail != null)
            _MessageRunDetailCard(detail: detail)
          else if (_loading)
            _MessageRunCardShell(
              child: Row(
                children: <Widget>[
                  const SizedBox.square(
                    dimension: 14,
                    child: CircularProgressIndicator(strokeWidth: 2),
                  ),
                  const SizedBox(width: 10),
                  Expanded(
                    child: Text(
                      appStrings.loadingExecutionDetails,
                      style: TextStyle(color: _textSecondary, fontSize: 12),
                    ),
                  ),
                ],
              ),
            )
          else
            _MessageRunCardShell(
              child: Text(
                appStrings.executionDetailsAreUnavailableForThis,
                style: TextStyle(color: _textSecondary, fontSize: 12),
              ),
            ),
        ],
      ],
    );
  }
}

class _MessageRunDisclosureHeader extends StatelessWidget {
  const _MessageRunDisclosureHeader({
    required this.expanded,
    required this.onTap,
  });

  final bool expanded;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    return InkWell(
      onTap: onTap,
      borderRadius: BorderRadius.circular(999),
      child: Padding(
        padding: const EdgeInsets.symmetric(horizontal: 4, vertical: 4),
        child: Row(
          mainAxisSize: MainAxisSize.min,
          children: <Widget>[
            AnimatedRotation(
              turns: expanded ? 0.25 : 0,
              duration: const Duration(milliseconds: 160),
              child: Icon(
                Icons.chevron_right_rounded,
                size: 18,
                color: _textSecondary,
              ),
            ),
            const SizedBox(width: 4),
            Text(
              expanded ? appStrings.hideSteps : 'Steps',
              style: TextStyle(
                color: _textSecondary,
                fontSize: 12,
                fontWeight: FontWeight.w600,
              ),
            ),
          ],
        ),
      ),
    );
  }
}

class _MessageRunDetailCard extends StatelessWidget {
  const _MessageRunDetailCard({required this.detail});

  final RunDetailSnapshot detail;

  @override
  Widget build(BuildContext context) {
    final previewSteps = detail.steps.take(4).toList();
    return _MessageRunCardShell(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: <Widget>[
          Row(
            children: <Widget>[
              Expanded(
                child: Text(
                  detail.run.title.ifEmpty('Execution'),
                  style: TextStyle(
                    fontWeight: FontWeight.w700,
                    color: _textPrimary,
                  ),
                ),
              ),
              _StatusPill(
                label: detail.run.statusLabel,
                color: detail.run.statusColor,
              ),
            ],
          ),
          const SizedBox(height: 10),
          Wrap(
            spacing: 8,
            runSpacing: 8,
            children: <Widget>[
              _MetaPill(
                label: appStrings.arg1Steps(detail.steps.length),
                icon: Icons.timeline_outlined,
              ),
              if (detail.webStepCount > 0)
                _MetaPill(
                  label: appStrings.arg1Web(detail.webStepCount),
                  icon: Icons.language_outlined,
                ),
              if (detail.helperCount > 0)
                _MetaPill(
                  label: appStrings.arg1Helpers(detail.helperCount),
                  icon: Icons.account_tree_outlined,
                ),
              if (detail.planningStepCount > 0)
                _MetaPill(
                  label: appStrings.arg1Planning(detail.planningStepCount),
                  icon: Icons.route_outlined,
                ),
            ],
          ),
          const SizedBox(height: 12),
          ...previewSteps.asMap().entries.map(
            (entry) => Padding(
              padding: EdgeInsets.only(
                bottom: entry.key == previewSteps.length - 1 ? 0 : 10,
              ),
              child: _MessageRunStepRow(
                step: entry.value,
                isLast: entry.key == previewSteps.length - 1,
              ),
            ),
          ),
          if (detail.steps.length > previewSteps.length) ...<Widget>[
            const SizedBox(height: 10),
            Text(
              appStrings.arg1MoreStepsInRunHistory(
                detail.steps.length - previewSteps.length,
              ),
              style: TextStyle(
                color: _textSecondary,
                fontSize: 12,
                fontWeight: FontWeight.w600,
              ),
            ),
          ],
        ],
      ),
    );
  }
}

class _MessageRunCardShell extends StatelessWidget {
  const _MessageRunCardShell({required this.child});

  final Widget child;

  @override
  Widget build(BuildContext context) {
    return _PanelSurface(
      padding: const EdgeInsets.all(12),
      borderRadius: BorderRadius.circular(14),
      fillColor: _bgPrimary.withValues(alpha: 0.34),
      child: child,
    );
  }
}

class _MessageRunStepRow extends StatelessWidget {
  const _MessageRunStepRow({required this.step, required this.isLast});

  final RunStepItem step;
  final bool isLast;

  @override
  Widget build(BuildContext context) {
    return Row(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: <Widget>[
        SizedBox(
          width: 24,
          child: Column(
            children: <Widget>[
              Container(
                width: 24,
                height: 24,
                decoration: BoxDecoration(
                  color: step.statusColor.withValues(alpha: 0.14),
                  shape: BoxShape.circle,
                ),
                child: Icon(step.laneIcon, size: 14, color: step.statusColor),
              ),
              if (!isLast)
                Container(
                  width: 2,
                  height: 34,
                  margin: const EdgeInsets.only(top: 6),
                  decoration: BoxDecoration(
                    color: _border,
                    borderRadius: BorderRadius.circular(999),
                  ),
                ),
            ],
          ),
        ),
        const SizedBox(width: 10),
        Expanded(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: <Widget>[
              Row(
                children: <Widget>[
                  Expanded(
                    child: Text(
                      step.label,
                      style: TextStyle(
                        fontWeight: FontWeight.w600,
                        color: _textPrimary,
                      ),
                    ),
                  ),
                  Text(
                    step.laneLabel,
                    style: TextStyle(
                      color: _textSecondary,
                      fontSize: 11,
                      fontWeight: FontWeight.w700,
                    ),
                  ),
                ],
              ),
              const SizedBox(height: 3),
              Text(
                step.compactSummary,
                style: TextStyle(
                  color: _textSecondary,
                  fontSize: 12,
                  height: 1.4,
                ),
              ),
            ],
          ),
        ),
      ],
    );
  }
}

class _MessageAvatar extends StatelessWidget {
  const _MessageAvatar({required this.assistant, this.liveController});

  final bool assistant;

  /// Set on the newest assistant message: its face follows the agent and
  /// moves at rest like the sidebar mascot. Older messages stay still.
  final NeoAgentController? liveController;

  @override
  Widget build(BuildContext context) {
    if (assistant) {
      final live = liveController;
      return ExcludeSemantics(
        child: live != null
            ? _LiveMascot(controller: live, size: 34)
            : const NeoMascot(mood: MascotMood.idle, size: 34, animate: false),
      );
    }
    return Container(
      width: 30,
      height: 30,
      decoration: BoxDecoration(
        shape: BoxShape.circle,
        color: _bgTertiary,
        border: Border.all(color: _borderLight),
      ),
      child: Icon(Icons.person, size: 16, color: _textSecondary),
    );
  }
}

/// Above a message an agent wrote for a task another agent handed it.
class _AgentTaskHeader extends StatelessWidget {
  const _AgentTaskHeader({required this.task});

  final ({String requester, String goal, bool handoff}) task;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.only(bottom: 10),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: <Widget>[
          Icon(
            task.handoff
                ? Icons.swap_horiz_rounded
                : Icons.subdirectory_arrow_right_rounded,
            size: 16,
            color: _textMuted,
          ),
          const SizedBox(width: 6),
          Expanded(
            child: Text.rich(
              TextSpan(
                children: <InlineSpan>[
                  TextSpan(
                    text: task.handoff
                        ? appStrings.agentTaskTakenOverFrom(task.requester)
                        : appStrings.agentTaskFrom(task.requester),
                    style: const TextStyle(fontWeight: FontWeight.w600),
                  ),
                  if (task.goal.isNotEmpty) TextSpan(text: ' · ${task.goal}'),
                ],
              ),
              maxLines: 2,
              overflow: TextOverflow.ellipsis,
              style: TextStyle(fontSize: 12.5, color: _textSecondary),
            ),
          ),
        ],
      ),
    );
  }
}

class _StatusPill extends StatelessWidget {
  const _StatusPill({required this.label, required this.color});

  final String label;
  final Color color;

  @override
  Widget build(BuildContext context) {
    return AnimatedContainer(
      duration: const Duration(milliseconds: 180),
      padding: const EdgeInsets.fromLTRB(10, 6, 12, 6),
      decoration: BoxDecoration(
        borderRadius: BorderRadius.circular(999),
        gradient: LinearGradient(
          colors: <Color>[
            color.withValues(alpha: 0.18),
            color.withValues(alpha: 0.07),
          ],
          begin: Alignment.topLeft,
          end: Alignment.bottomRight,
        ),
        border: Border.all(color: color.withValues(alpha: 0.26)),
        boxShadow: <BoxShadow>[
          BoxShadow(
            color: color.withValues(alpha: 0.08),
            blurRadius: 12,
            offset: const Offset(0, 4),
          ),
        ],
      ),
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: <Widget>[
          Container(
            width: 7,
            height: 7,
            decoration: BoxDecoration(
              shape: BoxShape.circle,
              color: color,
              boxShadow: <BoxShadow>[
                BoxShadow(color: color.withValues(alpha: 0.35), blurRadius: 8),
              ],
            ),
          ),
          const SizedBox(width: 8),
          Text(
            label,
            style: Theme.of(context).textTheme.bodySmall?.copyWith(
              color: color,
              fontWeight: FontWeight.w700,
              letterSpacing: -0.1,
            ),
          ),
        ],
      ),
    );
  }
}

class _MetaPill extends StatelessWidget {
  const _MetaPill({required this.label, required this.icon, this.color});

  final String label;
  final IconData icon;
  final Color? color;

  @override
  Widget build(BuildContext context) {
    final accentColor = color ?? _accentAlt;
    return _PanelSurface(
      padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 8),
      borderRadius: BorderRadius.circular(999),
      fillColor: _bgCard.withValues(alpha: 0.86),
      borderColor: _borderLight,
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: <Widget>[
          Icon(icon, size: 14, color: accentColor),
          const SizedBox(width: 8),
          Flexible(
            child: Text(
              label,
              overflow: TextOverflow.ellipsis,
              softWrap: false,
            ),
          ),
        ],
      ),
    );
  }
}

class _InfoChip extends StatelessWidget {
  const _InfoChip({required this.icon, required this.label});

  final IconData icon;
  final String label;

  @override
  Widget build(BuildContext context) {
    return _PanelSurface(
      width: double.infinity,
      padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 10),
      borderRadius: BorderRadius.circular(16),
      fillColor: _bgCard.withValues(alpha: 0.72),
      borderColor: _borderLight,
      child: Row(
        children: <Widget>[
          Icon(icon, size: 16, color: Colors.white.withValues(alpha: 0.72)),
          const SizedBox(width: 8),
          Expanded(
            child: Text(
              label,
              style: TextStyle(
                color: Colors.white.withValues(alpha: 0.82),
                fontSize: 13,
              ),
            ),
          ),
        ],
      ),
    );
  }
}

class _InlineError extends StatefulWidget {
  const _InlineError({required this.message, this.onDismiss});

  final String message;
  final VoidCallback? onDismiss;

  @override
  State<_InlineError> createState() => _InlineErrorState();
}

class _InlineErrorState extends State<_InlineError> {
  bool _showDetails = false;

  @override
  void didUpdateWidget(_InlineError oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.message != widget.message) _showDetails = false;
  }

  @override
  Widget build(BuildContext context) {
    final details = TechnicalErrorDetails.forMessage(widget.message);
    return Container(
      width: double.infinity,
      padding: const EdgeInsets.all(12),
      decoration: BoxDecoration(
        color: _danger.withValues(alpha: 0.10),
        borderRadius: BorderRadius.circular(AppRadius.tag),
        border: Border.all(color: _danger.withValues(alpha: 0.30)),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: <Widget>[
          Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: <Widget>[
              Expanded(
                child: Text(widget.message, style: TextStyle(color: _danger)),
              ),
              if (widget.onDismiss != null)
                IconButton(
                  tooltip: appStrings.dismiss,
                  visualDensity: VisualDensity.compact,
                  onPressed: widget.onDismiss,
                  icon: Icon(Icons.close_rounded, color: _danger, size: 18),
                ),
            ],
          ),
          if (details != null) ...<Widget>[
            const SizedBox(height: 4),
            _detailsToggle(),
            if (_showDetails) _detailsPanel(details),
          ],
        ],
      ),
    );
  }

  Widget _detailsToggle() {
    return Semantics(
      expanded: _showDetails,
      child: TextButton.icon(
        style: TextButton.styleFrom(
          foregroundColor: _textSecondary,
          padding: const EdgeInsets.symmetric(horizontal: 4),
          minimumSize: const Size(0, 32),
          tapTargetSize: MaterialTapTargetSize.shrinkWrap,
          textStyle: const TextStyle(fontSize: 12.5),
        ),
        onPressed: () => setState(() => _showDetails = !_showDetails),
        icon: AnimatedRotation(
          turns: _showDetails ? 0.25 : 0,
          duration: const Duration(milliseconds: 150),
          child: const Icon(Icons.chevron_right_rounded, size: 18),
        ),
        label: Text(appStrings.technicalDetails),
      ),
    );
  }

  Widget _detailsPanel(String details) {
    return Container(
      width: double.infinity,
      margin: const EdgeInsets.only(top: 4),
      padding: const EdgeInsets.fromLTRB(10, 8, 4, 8),
      decoration: BoxDecoration(
        color: _danger.withValues(alpha: 0.06),
        borderRadius: BorderRadius.circular(AppRadius.tag),
      ),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: <Widget>[
          Expanded(
            child: ConstrainedBox(
              constraints: const BoxConstraints(maxHeight: 180),
              child: SingleChildScrollView(
                child: SelectableText(
                  details,
                  style: GoogleFonts.geistMono(
                    fontSize: 12,
                    height: 1.4,
                    color: _textSecondary,
                  ),
                ),
              ),
            ),
          ),
          IconButton(
            tooltip: appStrings.copy,
            visualDensity: VisualDensity.compact,
            onPressed: () => Clipboard.setData(ClipboardData(text: details)),
            icon: Icon(Icons.copy_rounded, color: _textSecondary, size: 16),
          ),
        ],
      ),
    );
  }
}

class _InlineSuccess extends StatelessWidget {
  const _InlineSuccess({required this.message});

  final String message;

  @override
  Widget build(BuildContext context) {
    return Container(
      width: double.infinity,
      padding: const EdgeInsets.all(12),
      decoration: BoxDecoration(
        color: _success.withValues(alpha: 0.10),
        borderRadius: BorderRadius.circular(8),
        border: Border.all(color: _success.withValues(alpha: 0.28)),
      ),
      child: Row(
        children: <Widget>[
          Icon(Icons.check_circle_outline, color: _success, size: 18),
          const SizedBox(width: 8),
          Expanded(
            child: Text(
              message,
              style: TextStyle(color: _success, fontSize: 13),
            ),
          ),
        ],
      ),
    );
  }
}

/// A tinted explanation box, e.g. that a setting needs a restart.
class _InlineNote extends StatelessWidget {
  const _InlineNote({
    required this.message,
    this.icon = Icons.info_outline,
    this.color,
  });

  final String message;
  final IconData icon;
  final Color? color;

  @override
  Widget build(BuildContext context) {
    final tint = color ?? _info;
    return Container(
      width: double.infinity,
      padding: const EdgeInsets.all(12),
      decoration: BoxDecoration(
        color: tint.withValues(alpha: 0.08),
        borderRadius: BorderRadius.circular(AppRadius.tag),
        border: Border.all(color: tint.withValues(alpha: 0.24)),
      ),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: <Widget>[
          Icon(icon, size: 18, color: tint),
          const SizedBox(width: 10),
          Expanded(
            child: Text(
              message,
              style: TextStyle(
                color: _textSecondary,
                fontSize: 13,
                height: 1.4,
              ),
            ),
          ),
        ],
      ),
    );
  }
}

/// The result of the last save: its error, else its success note, else
/// nothing.
class _SaveFeedback extends StatelessWidget {
  const _SaveFeedback({this.error, this.notice, this.onDismissError});

  final String? error;
  final String? notice;
  final VoidCallback? onDismissError;

  @override
  Widget build(BuildContext context) {
    final error = this.error;
    final notice = this.notice;
    if (error != null) {
      return Padding(
        padding: const EdgeInsets.only(top: 14),
        child: _InlineError(message: error, onDismiss: onDismissError),
      );
    }
    if (notice != null) {
      return Padding(
        padding: const EdgeInsets.only(top: 14),
        child: _InlineSuccess(message: notice),
      );
    }
    return const SizedBox.shrink();
  }
}

/// A failed load, with a way to try again.
class _LoadError extends StatelessWidget {
  const _LoadError({required this.message, required this.onRetry});

  final String message;
  final VoidCallback onRetry;

  @override
  Widget build(BuildContext context) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: <Widget>[
        _InlineError(message: message),
        const SizedBox(height: 12),
        OutlinedButton.icon(
          onPressed: onRetry,
          icon: Icon(Icons.refresh_rounded, size: 18),
          label: Text(appStrings.tryAgain),
        ),
      ],
    );
  }
}

/// A small spinner in place of content that is still loading.
class _LoadingPlaceholder extends StatelessWidget {
  const _LoadingPlaceholder();

  @override
  Widget build(BuildContext context) {
    return const Padding(
      padding: EdgeInsets.symmetric(vertical: 28),
      child: Center(
        child: SizedBox.square(
          dimension: 22,
          child: CircularProgressIndicator(strokeWidth: 2),
        ),
      ),
    );
  }
}

/// What an empty list says instead of rows.
class _EmptyText extends StatelessWidget {
  const _EmptyText(this.text);

  final String text;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: 8),
      child: Text(text, style: TextStyle(fontSize: 13, color: _textMuted)),
    );
  }
}

class _RefreshButton extends StatelessWidget {
  const _RefreshButton({required this.busy, required this.onPressed});

  /// Shows a spinner instead of the icon while a load runs.
  final bool busy;
  final VoidCallback? onPressed;

  @override
  Widget build(BuildContext context) {
    return IconButton(
      tooltip: appStrings.refresh,
      onPressed: busy ? null : onPressed,
      icon: busy
          ? const SizedBox.square(
              dimension: 18,
              child: CircularProgressIndicator(strokeWidth: 2),
            )
          : Icon(Icons.refresh_rounded, size: 20),
    );
  }
}

class _SaveButton extends StatelessWidget {
  const _SaveButton({
    required this.saving,
    required this.onPressed,
    this.label = 'Save',
  });

  final bool saving;
  final VoidCallback? onPressed;
  final String label;

  @override
  Widget build(BuildContext context) {
    return FilledButton.icon(
      onPressed: saving ? null : onPressed,
      icon: saving
          ? const SizedBox.square(
              dimension: 16,
              child: CircularProgressIndicator(strokeWidth: 2),
            )
          : Icon(Icons.check_rounded, size: 18),
      label: Text(saving ? 'Saving…' : label),
    );
  }
}

/// A search box with a clear button once something is typed. The owner
/// rebuilds on [onChanged] so the clear button follows the text.
class _SearchField extends StatelessWidget {
  const _SearchField({
    required this.controller,
    required this.hintText,
    required this.onChanged,
    required this.onClear,
    this.onSubmitted,
  });

  final TextEditingController controller;
  final String hintText;
  final ValueChanged<String> onChanged;
  final VoidCallback onClear;
  final ValueChanged<String>? onSubmitted;

  @override
  Widget build(BuildContext context) {
    return TextField(
      controller: controller,
      onChanged: onChanged,
      onSubmitted: onSubmitted,
      decoration: InputDecoration(
        hintText: hintText,
        prefixIcon: Icon(Icons.search_rounded),
        suffixIcon: controller.text.isEmpty
            ? null
            : IconButton(
                tooltip: appStrings.clearSearch,
                onPressed: onClear,
                icon: Icon(Icons.close_rounded),
              ),
      ),
    );
  }
}

// ── Section cards ────────────────────────────────────────────────────────────
// The titled cards that admin, Team and settings-style pages are built from,
// and the rows, fields and request bookkeeping that go inside them.

/// Names the [_SectionCard] a search result or link should bring into view.
class _SectionFocus extends InheritedWidget {
  const _SectionFocus({required this.title, required super.child});

  /// Title of the card to reveal; null reveals none.
  final String? title;

  static String? of(BuildContext context) =>
      context.dependOnInheritedWidgetOfExactType<_SectionFocus>()?.title;

  @override
  bool updateShouldNotify(_SectionFocus oldWidget) => title != oldWidget.title;
}

/// Reveals its child when the enclosing [_SectionFocus] names [title]: it
/// scrolls into view and is outlined briefly so the eye lands on it.
class _SectionHighlight extends StatefulWidget {
  const _SectionHighlight({required this.title, required this.child});

  final String title;
  final Widget child;

  @override
  State<_SectionHighlight> createState() => _SectionHighlightState();
}

class _SectionHighlightState extends State<_SectionHighlight> {
  bool _handled = false;
  bool _highlight = false;
  Timer? _settle;
  Timer? _fade;

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (_handled || _SectionFocus.of(context) != widget.title) return;
    _handled = true;
    _highlight = true;
    // Cards above this one often finish loading after the first frame and
    // push it down, so settle on it again once they have.
    WidgetsBinding.instance.addPostFrameCallback((_) => _reveal());
    _settle = Timer.periodic(const Duration(milliseconds: 300), (timer) {
      if (timer.tick >= 8) timer.cancel();
      _reveal();
    });
    _fade = Timer(const Duration(milliseconds: 2600), () {
      if (mounted) setState(() => _highlight = false);
    });
  }

  void _reveal() {
    if (!mounted) return;
    Scrollable.ensureVisible(
      context,
      duration: const Duration(milliseconds: 350),
      curve: Curves.easeOutCubic,
      alignment: 0.05,
    );
  }

  @override
  void dispose() {
    _settle?.cancel();
    _fade?.cancel();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return AnimatedContainer(
      duration: const Duration(milliseconds: 400),
      decoration: BoxDecoration(
        borderRadius: BorderRadius.circular(18),
        border: Border.all(
          color: _highlight ? _accent : Colors.transparent,
          width: 2,
        ),
      ),
      child: widget.child,
    );
  }
}

/// A titled card: an uppercase heading with an optional trailing control and
/// description, then the body.
class _SectionCard extends StatelessWidget {
  const _SectionCard({
    required this.title,
    required this.child,
    this.description,
    this.trailing,
  });

  final String title;
  final String? description;
  final Widget? trailing;
  final Widget child;

  @override
  Widget build(BuildContext context) {
    final description = this.description;
    final trailing = this.trailing;
    return _SectionHighlight(
      title: title,
      child: SizedBox(
        width: double.infinity,
        child: Card(
          child: Padding(
            padding: const EdgeInsets.all(20),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: <Widget>[
                Row(
                  children: <Widget>[
                    Expanded(child: _SectionTitle(title)),
                    if (trailing != null) ...<Widget>[
                      const SizedBox(width: 10),
                      trailing,
                    ],
                  ],
                ),
                if (description != null) ...<Widget>[
                  const SizedBox(height: 10),
                  Text(
                    description,
                    style: TextStyle(color: _textSecondary, height: 1.45),
                  ),
                ],
                const SizedBox(height: 16),
                child,
              ],
            ),
          ),
        ),
      ),
    );
  }
}

/// Section cards stacked with the standard gap between them.
class _SectionStack extends StatelessWidget {
  const _SectionStack({required this.children});

  final List<Widget> children;

  @override
  Widget build(BuildContext context) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: <Widget>[
        for (var i = 0; i < children.length; i++) ...<Widget>[
          if (i > 0) const SizedBox(height: 16),
          children[i],
        ],
      ],
    );
  }
}

/// The bordered surface of one entry in a list inside a section card.
class _RowSurface extends StatelessWidget {
  const _RowSurface({required this.child});

  final Widget child;

  @override
  Widget build(BuildContext context) {
    return Container(
      width: double.infinity,
      padding: const EdgeInsets.all(14),
      decoration: BoxDecoration(
        color: _bgSecondary,
        borderRadius: BorderRadius.circular(AppRadius.tag),
        border: Border.all(color: _border),
      ),
      child: child,
    );
  }
}

/// Title, secondary line and a trailing status: the head of a list row.
class _RowHeader extends StatelessWidget {
  const _RowHeader({
    required this.title,
    required this.subtitle,
    required this.trailing,
  });

  final String title;
  final String subtitle;
  final Widget trailing;

  @override
  Widget build(BuildContext context) {
    return Row(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: <Widget>[
        Expanded(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: <Widget>[
              Text(
                title,
                style: TextStyle(
                  color: _textPrimary,
                  fontWeight: FontWeight.w700,
                ),
              ),
              if (subtitle.isNotEmpty) ...<Widget>[
                const SizedBox(height: 3),
                Text(
                  subtitle,
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                  style: TextStyle(color: _textSecondary, fontSize: 12.5),
                ),
              ],
            ],
          ),
        ),
        const SizedBox(width: 10),
        trailing,
      ],
    );
  }
}

/// Lays form fields out two per row on wide screens and stacked on phones.
/// Wrap a field in [_WideField] to give it a whole row.
class _FieldGrid extends StatelessWidget {
  const _FieldGrid({required this.children});

  final List<Widget> children;

  @override
  Widget build(BuildContext context) {
    return LayoutBuilder(
      builder: (context, constraints) {
        const gap = 14.0;
        final full = constraints.maxWidth;
        final half = full >= 620 ? ((full - gap) / 2).floorToDouble() : full;
        return Wrap(
          spacing: gap,
          runSpacing: gap,
          children: <Widget>[
            for (final child in children)
              SizedBox(width: child is _WideField ? full : half, child: child),
          ],
        );
      },
    );
  }
}

class _WideField extends StatelessWidget {
  const _WideField(this.child);

  final Widget child;

  @override
  Widget build(BuildContext context) => child;
}

class _FormTextField extends StatelessWidget {
  const _FormTextField({
    required this.controller,
    required this.label,
    this.hint,
    this.helper,
    this.keyboardType,
    this.wholeNumber = false,
    this.onChanged,
  });

  final TextEditingController controller;
  final String label;
  final String? hint;
  final String? helper;
  final TextInputType? keyboardType;
  final bool wholeNumber;
  final ValueChanged<String>? onChanged;

  @override
  Widget build(BuildContext context) {
    return TextField(
      controller: controller,
      keyboardType: wholeNumber ? TextInputType.number : keyboardType,
      inputFormatters: wholeNumber
          ? <TextInputFormatter>[FilteringTextInputFormatter.digitsOnly]
          : null,
      autocorrect: false,
      onChanged: onChanged,
      decoration: InputDecoration(
        labelText: label,
        hintText: hint,
        helperText: helper,
        helperMaxLines: 3,
      ),
    );
  }
}

/// Load and save bookkeeping for a card or tab backed by the server: a
/// spinner until the first load lands (or its error with a retry), then an
/// inline error or success note per save.
mixin _LoadSaveState<T extends StatefulWidget> on State<T> {
  bool _loading = true;
  String? _loadError;
  bool _saving = false;
  String? _saveError;
  String? _saveNotice;

  NeoAgentController get _controller;

  BackendClient get _client => _controller.backendClient;

  String get _baseUrl => _controller.backendUrl;

  /// Runs [load] with a spinner (or its error) in place of the content.
  Future<void> _runLoad(Future<void> Function() load) async {
    if (!_loading) {
      setState(() {
        _loading = true;
        _loadError = null;
      });
    }
    String? error;
    try {
      await load();
    } catch (caught) {
      error = _controller._friendlyErrorMessage(caught);
    }
    if (!mounted) return;
    setState(() {
      _loading = false;
      _loadError = error;
    });
  }

  /// Runs [save] with the save controls busy; shows [notice] on success.
  Future<bool> _runSave(Future<void> Function() save, String notice) async {
    if (!mounted) return false;
    setState(() {
      _saving = true;
      _saveError = null;
      _saveNotice = null;
    });
    String? error;
    try {
      await save();
    } catch (caught) {
      error = _controller._friendlyErrorMessage(caught);
    }
    if (mounted) {
      setState(() {
        _saving = false;
        _saveError = error;
        _saveNotice = error == null ? notice : null;
      });
    }
    return error == null;
  }

  /// Shows a client-side validation problem where a server error would go.
  void _rejectSave(String problem) {
    setState(() {
      _saveError = problem;
      _saveNotice = null;
    });
  }

  /// Hides the last save's success note once the form is edited again.
  void _onEdited() {
    if (_saveNotice != null) setState(() => _saveNotice = null);
  }

  /// The body while loading or after a failed load; null once loaded.
  Widget? _loadGate(Future<void> Function() load) {
    if (_loading) return const _LoadingPlaceholder();
    final error = _loadError;
    if (error == null) return null;
    return _LoadError(message: error, onRetry: () => _runLoad(load));
  }

  Widget _saveFeedback() {
    return _SaveFeedback(
      error: _saveError,
      notice: _saveNotice,
      onDismissError: () => setState(() => _saveError = null),
    );
  }
}

class _GlobalNetworkBanner extends StatelessWidget {
  const _GlobalNetworkBanner({required this.controller});

  final NeoAgentController controller;

  @override
  Widget build(BuildContext context) {
    return LayoutBuilder(
      builder: (context, constraints) {
        final compact = constraints.maxWidth < 520;
        return Material(
          color: Colors.transparent,
          child: Container(
            width: double.infinity,
            padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 12),
            decoration: BoxDecoration(
              color: _warning.withValues(alpha: 0.14),
              borderRadius: BorderRadius.circular(18),
              border: Border.all(color: _warning.withValues(alpha: 0.32)),
              boxShadow: <BoxShadow>[
                BoxShadow(
                  color: Colors.black.withValues(alpha: 0.12),
                  blurRadius: 18,
                  offset: const Offset(0, 10),
                ),
              ],
            ),
            child: compact
                ? Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: <Widget>[
                      Row(
                        children: <Widget>[
                          Icon(
                            Icons.cloud_off_outlined,
                            color: _warning,
                            size: 18,
                          ),
                          const SizedBox(width: 10),
                          Expanded(
                            child: Text(
                              controller.offlineBannerMessage,
                              style: TextStyle(
                                color: _textPrimary,
                                height: 1.35,
                              ),
                            ),
                          ),
                        ],
                      ),
                      const SizedBox(height: 10),
                      OutlinedButton(
                        onPressed: controller.refreshConnectivityStatus,
                        style: OutlinedButton.styleFrom(
                          foregroundColor: _textPrimary,
                          side: BorderSide(
                            color: _warning.withValues(alpha: 0.38),
                          ),
                        ),
                        child: Text(appStrings.retry),
                      ),
                    ],
                  )
                : Row(
                    children: <Widget>[
                      Icon(Icons.cloud_off_outlined, color: _warning, size: 18),
                      const SizedBox(width: 10),
                      Expanded(
                        child: Text(
                          controller.offlineBannerMessage,
                          style: TextStyle(color: _textPrimary, height: 1.35),
                        ),
                      ),
                      const SizedBox(width: 12),
                      OutlinedButton(
                        onPressed: controller.refreshConnectivityStatus,
                        style: OutlinedButton.styleFrom(
                          foregroundColor: _textPrimary,
                          side: BorderSide(
                            color: _warning.withValues(alpha: 0.38),
                          ),
                        ),
                        child: Text(appStrings.retry),
                      ),
                    ],
                  ),
          ),
        );
      },
    );
  }
}

/// Floats over every screen when a newer build is ready: the web bundle on
/// the server, or an app release this device can install.
class _UpdateBanner extends StatelessWidget {
  const _UpdateBanner({
    required this.message,
    required this.actionLabel,
    required this.onAction,
    this.onDismiss,
    this.busy = false,
    this.progress,
    this.failed = false,
  });

  factory _UpdateBanner.web(WebAppUpdateMonitor monitor) => _UpdateBanner(
    message: appStrings.aNewerWebBuildIsAvailable,
    actionLabel: appStrings.reloadNow,
    onAction: monitor.reloadToLatest,
    busy: monitor.isReloading,
  );

  factory _UpdateBanner.app(NeoAgentController controller) {
    final installing = controller.isInstallingAppUpdate;
    final error = controller.appUpdateErrorMessage;
    return _UpdateBanner(
      message: installing
          ? _appUpdateProgressLabel(controller.appUpdateProgress)
          : error ??
                appStrings.appUpdateAvailable(
                  controller.availableAppUpdate?.version ?? '',
                ),
      actionLabel: error == null ? appStrings.appUpdateInstall : appStrings.retry,
      onAction: controller.installAppUpdate,
      onDismiss: controller.dismissAppUpdate,
      busy: installing,
      progress: controller.appUpdateProgress?.fraction,
      failed: !installing && error != null,
    );
  }

  final String message;
  final String actionLabel;
  final VoidCallback onAction;
  final VoidCallback? onDismiss;
  final bool busy;
  final double? progress;
  final bool failed;

  @override
  Widget build(BuildContext context) {
    final tint = failed ? _danger : _accent;
    final buttons = <Widget>[
      if (onDismiss != null && !busy)
        TextButton(onPressed: onDismiss, child: Text(appStrings.notNow)),
      if (!busy) FilledButton(onPressed: onAction, child: Text(actionLabel)),
    ];
    return LayoutBuilder(
      builder: (context, constraints) {
        final compact = constraints.maxWidth < 560;
        final lead = <Widget>[
          Icon(
            failed ? Icons.error_outline : Icons.system_update_alt,
            color: tint,
            size: 18,
          ),
          const SizedBox(width: 10),
          Expanded(
            child: Text(
              message,
              style: TextStyle(color: _textPrimary, height: 1.35),
            ),
          ),
        ];
        return Material(
          color: Colors.transparent,
          child: Container(
            width: double.infinity,
            padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 12),
            decoration: BoxDecoration(
              color: tint.withValues(alpha: 0.12),
              borderRadius: BorderRadius.circular(18),
              border: Border.all(color: tint.withValues(alpha: 0.3)),
              boxShadow: <BoxShadow>[
                BoxShadow(
                  color: Colors.black.withValues(alpha: 0.12),
                  blurRadius: 18,
                  offset: const Offset(0, 10),
                ),
              ],
            ),
            child: Column(
              mainAxisSize: MainAxisSize.min,
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: <Widget>[
                if (compact) ...<Widget>[
                  Row(children: lead),
                  if (buttons.isNotEmpty) ...<Widget>[
                    const SizedBox(height: 10),
                    Wrap(
                      alignment: WrapAlignment.end,
                      spacing: 8,
                      children: buttons,
                    ),
                  ],
                ] else
                  Row(
                    children: <Widget>[
                      ...lead,
                      for (final button in buttons) ...<Widget>[
                        const SizedBox(width: 8),
                        button,
                      ],
                    ],
                  ),
                if (busy) ...<Widget>[
                  const SizedBox(height: 10),
                  ClipRRect(
                    borderRadius: BorderRadius.circular(999),
                    child: LinearProgressIndicator(value: progress, minHeight: 3),
                  ),
                ],
              ],
            ),
          ),
        );
      },
    );
  }
}

String _appUpdateProgressLabel(app_release_updater.AppUpdateProgress? progress) =>
    switch (progress?.phase) {
      app_release_updater.AppUpdatePhase.verifying =>
        appStrings.appUpdateVerifying,
      app_release_updater.AppUpdatePhase.installing =>
        appStrings.appUpdateInstalling,
      _ => appStrings.appUpdateDownloading,
    };

class _DesktopCloseDecision {
  const _DesktopCloseDecision({
    required this.keepRunning,
    required this.rememberChoice,
  });

  final bool keepRunning;
  final bool rememberChoice;
}

bool _desktopAssistantUsesToggleControls() {
  if (kIsWeb) {
    return false;
  }
  switch (defaultTargetPlatform) {
    case TargetPlatform.macOS:
    case TargetPlatform.windows:
    case TargetPlatform.linux:
      return true;
    case TargetPlatform.android:
    case TargetPlatform.iOS:
    case TargetPlatform.fuchsia:
      return false;
  }
}

String _desktopAssistantPrimaryLabel(bool isCapturing) {
  if (_desktopAssistantUsesToggleControls()) {
    return isCapturing ? 'Stop and send' : appStrings.startTalking;
  }
  return isCapturing ? 'Release to send' : appStrings.holdToTalk2;
}

String _desktopAssistantPrimaryCaption(bool isCapturing) {
  if (_desktopAssistantUsesToggleControls()) {
    return isCapturing
        ? appStrings.commitTheActiveLiveCapture
        : appStrings.clickOnceToBeginCapturing;
  }
  return isCapturing
      ? appStrings.stopCaptureAndSubmit
      : appStrings.pressAndHoldForQuickCapture;
}

String _desktopAssistantIdleHint() {
  return _desktopAssistantUsesToggleControls()
      ? appStrings.clickTheMicToStartSpeaking
      : appStrings.holdCtrlShiftSpaceToTalk;
}

class _DesktopAssistantControlState {
  const _DesktopAssistantControlState({
    required this.isCapturing,
    required this.isBusy,
    required this.useToggleCapture,
    required this.statusLabel,
    required this.statusColor,
    required this.transcriptPreview,
    required this.primaryLabel,
    required this.primaryCaption,
    required this.primaryIcon,
    required this.primaryColor,
    required this.idleHint,
  });

  factory _DesktopAssistantControlState.fromController(
    NeoAgentController controller,
  ) {
    final liveState = controller.voiceAssistantLiveState;
    final isCapturing = controller.isLiveVoiceCaptureEngaged;
    final useToggleCapture = _desktopAssistantUsesToggleControls();
    final transcriptPreview = liveState.partialTranscript.trim().isEmpty
        ? liveState.finalTranscript.trim()
        : liveState.partialTranscript.trim();
    return _DesktopAssistantControlState(
      isCapturing: isCapturing,
      isBusy: liveState.isSpeaking || liveState.hasActiveTask,
      useToggleCapture: useToggleCapture,
      statusLabel: isCapturing
          ? _desktopAssistantPrimaryLabel(true)
          : _desktopAssistantStatusLabel(liveState.state),
      statusColor: isCapturing ? _success : _accent,
      transcriptPreview: transcriptPreview,
      primaryLabel: _desktopAssistantPrimaryLabel(isCapturing),
      primaryCaption: _desktopAssistantPrimaryCaption(isCapturing),
      primaryIcon: isCapturing ? Icons.stop_rounded : Icons.mic,
      primaryColor: isCapturing ? _warning : _success,
      idleHint: _desktopAssistantIdleHint(),
    );
  }

  final bool isCapturing;
  final bool isBusy;
  final bool useToggleCapture;
  final String statusLabel;
  final Color statusColor;
  final String transcriptPreview;
  final String primaryLabel;
  final String primaryCaption;
  final IconData primaryIcon;
  final Color primaryColor;
  final String idleHint;
}

class _DesktopAssistantPopupShell extends StatelessWidget {
  const _DesktopAssistantPopupShell({
    required this.controller,
    required this.onPrimaryAction,
    required this.onCancel,
  });

  final NeoAgentController controller;
  final Future<void> Function() onPrimaryAction;
  final Future<void> Function() onCancel;

  @override
  Widget build(BuildContext context) {
    final assistantUi = _DesktopAssistantControlState.fromController(
      controller,
    );

    return DecoratedBox(
      decoration: const BoxDecoration(color: Colors.transparent),
      child: Scaffold(
        backgroundColor: Colors.transparent,
        body: SafeArea(
          child: Align(
            alignment: Alignment.bottomCenter,
            child: Padding(
              padding: const EdgeInsets.fromLTRB(16, 16, 16, 18),
              child: Material(
                color: Colors.transparent,
                child: Container(
                  constraints: const BoxConstraints(maxWidth: 430),
                  padding: const EdgeInsets.symmetric(
                    horizontal: 12,
                    vertical: 10,
                  ),
                  decoration: BoxDecoration(
                    gradient: LinearGradient(
                      colors: <Color>[
                        _bgCard.withValues(alpha: 0.99),
                        _bgSecondary.withValues(alpha: 0.97),
                      ],
                    ),
                    borderRadius: BorderRadius.circular(999),
                    border: Border.all(
                      color: _borderLight.withValues(alpha: 0.9),
                    ),
                    boxShadow: <BoxShadow>[
                      BoxShadow(
                        color: Colors.black.withValues(alpha: 0.2),
                        blurRadius: 18,
                        offset: const Offset(0, 8),
                      ),
                    ],
                  ),
                  child: Row(
                    mainAxisSize: MainAxisSize.max,
                    children: <Widget>[
                      _DesktopAssistantPulseDots(
                        color: assistantUi.statusColor,
                        active: assistantUi.isCapturing || assistantUi.isBusy,
                      ),
                      const SizedBox(width: 12),
                      _DesktopAssistantWaveform(
                        color: assistantUi.statusColor,
                        active: assistantUi.isCapturing,
                        busy: assistantUi.isBusy,
                      ),
                      const SizedBox(width: 12),
                      Expanded(
                        child: Column(
                          mainAxisSize: MainAxisSize.min,
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: <Widget>[
                            Text(
                              assistantUi.statusLabel,
                              maxLines: 1,
                              overflow: TextOverflow.ellipsis,
                              style: TextStyle(
                                color: _textPrimary,
                                fontWeight: FontWeight.w700,
                                fontSize: 12.5,
                              ),
                            ),
                            Text(
                              assistantUi.transcriptPreview.isEmpty
                                  ? assistantUi.idleHint
                                  : assistantUi.transcriptPreview,
                              maxLines: 1,
                              overflow: TextOverflow.ellipsis,
                              style: TextStyle(
                                color: _textMuted,
                                fontSize: 11.5,
                                height: 1.35,
                              ),
                            ),
                          ],
                        ),
                      ),
                      const SizedBox(width: 8),
                      FilledButton.icon(
                        onPressed: () {
                          unawaited(onPrimaryAction());
                        },
                        style: FilledButton.styleFrom(
                          visualDensity: VisualDensity.compact,
                          padding: const EdgeInsets.symmetric(
                            horizontal: 12,
                            vertical: 10,
                          ),
                          minimumSize: const Size(0, 38),
                          backgroundColor: assistantUi.statusColor,
                          foregroundColor: Colors.white,
                        ),
                        icon: Icon(
                          assistantUi.isCapturing
                              ? Icons.stop_rounded
                              : Icons.mic_rounded,
                          size: 16,
                        ),
                        label: Text(
                          assistantUi.isCapturing
                              ? appStrings.send2
                              : appStrings.assistantTalk,
                          style: const TextStyle(fontWeight: FontWeight.w700),
                        ),
                      ),
                      IconButton(
                        tooltip: appStrings.cancel,
                        onPressed: () {
                          unawaited(onCancel());
                        },
                        style: IconButton.styleFrom(
                          visualDensity: VisualDensity.compact,
                          padding: const EdgeInsets.all(8),
                          minimumSize: const Size(30, 30),
                          backgroundColor: _bgSecondary.withValues(alpha: 0.9),
                          foregroundColor: _textSecondary,
                        ),
                        icon: Icon(Icons.close_rounded, size: 14),
                      ),
                    ],
                  ),
                ),
              ),
            ),
          ),
        ),
      ),
    );
  }
}

String _desktopAssistantStatusLabel(String state) {
  switch (state.trim().toLowerCase()) {
    case 'transcribing':
      return 'Transcribing';
    case 'thinking':
      return 'Thinking';
    case 'speaking':
      return appStrings.speaking;
    case 'listening':
      return appStrings.listening;
    case 'idle':
    default:
      return appStrings.ready;
  }
}

class _DesktopAssistantPulseDots extends StatelessWidget {
  const _DesktopAssistantPulseDots({required this.color, required this.active});

  final Color color;
  final bool active;

  @override
  Widget build(BuildContext context) {
    return SizedBox(
      width: 26,
      child: Wrap(
        spacing: 3,
        runSpacing: 3,
        children: List<Widget>.generate(6, (index) {
          final opacity = active ? 0.35 + (index % 3) * 0.2 : 0.28;
          return Container(
            width: 5,
            height: 5,
            decoration: BoxDecoration(
              color: color.withValues(alpha: opacity),
              shape: BoxShape.circle,
            ),
          );
        }),
      ),
    );
  }
}

class _DesktopAssistantWaveform extends StatefulWidget {
  const _DesktopAssistantWaveform({
    required this.color,
    required this.active,
    required this.busy,
  });

  final Color color;
  final bool active;
  final bool busy;

  @override
  State<_DesktopAssistantWaveform> createState() =>
      _DesktopAssistantWaveformState();
}

class _DesktopAssistantWaveformState extends State<_DesktopAssistantWaveform>
    with SingleTickerProviderStateMixin {
  late final AnimationController _controller;

  @override
  void initState() {
    super.initState();
    _controller = AnimationController(
      vsync: this,
      duration: const Duration(milliseconds: 980),
    );
    _syncAnimation();
  }

  @override
  void didUpdateWidget(covariant _DesktopAssistantWaveform oldWidget) {
    super.didUpdateWidget(oldWidget);
    _syncAnimation();
  }

  @override
  void dispose() {
    _controller.dispose();
    super.dispose();
  }

  void _syncAnimation() {
    if (widget.active || widget.busy) {
      if (!_controller.isAnimating) {
        _controller.repeat();
      }
      return;
    }
    _controller.stop();
    _controller.value = 0;
  }

  @override
  Widget build(BuildContext context) {
    const barCount = 18;
    return SizedBox(
      width: 116,
      height: 18,
      child: AnimatedBuilder(
        animation: _controller,
        builder: (context, child) {
          return Row(
            children: List<Widget>.generate(barCount, (index) {
              final phase = _controller.value * 2 * math.pi;
              final wave = math.sin(phase + index * 0.55);
              final minHeight = widget.busy ? 3.0 : 2.0;
              final maxHeight = widget.active
                  ? 12.0
                  : (widget.busy ? 7.0 : 3.0);
              final normalized = widget.active || widget.busy
                  ? (wave + 1) / 2
                  : 0.2;
              final height = minHeight + (maxHeight - minHeight) * normalized;
              return Padding(
                padding: const EdgeInsets.only(right: 2),
                child: Align(
                  alignment: Alignment.bottomCenter,
                  child: Container(
                    width: 3,
                    height: height,
                    decoration: BoxDecoration(
                      color: widget.color.withValues(
                        alpha: widget.active ? 0.9 : (widget.busy ? 0.65 : 0.4),
                      ),
                      borderRadius: BorderRadius.circular(99),
                    ),
                  ),
                ),
              );
            }),
          );
        },
      ),
    );
  }
}

String _ensureModelValue(
  String value,
  List<ModelMeta> models, {
  required bool allowAuto,
  bool preserveUnknown = false,
}) {
  if (allowAuto && value == 'auto') {
    return 'auto';
  }
  final model = _modelForValue(value, models);
  if (model != null) return model.id;
  final normalized = value.trim();
  if (preserveUnknown && normalized.isNotEmpty) {
    return normalized;
  }
  if (allowAuto) {
    return 'auto';
  }
  return models.isNotEmpty ? models.first.id : value;
}

ModelMeta? _modelForValue(String value, List<ModelMeta> models) {
  for (final model in models) {
    if (model.id == value) return model;
  }
  for (final model in models) {
    if (model.modelId == value) return model;
  }
  return null;
}

Map<String, dynamic> _jsonMap(dynamic value) {
  if (value is Map<String, dynamic>) {
    return value;
  }
  if (value is Map) {
    return Map<String, dynamic>.from(value);
  }
  return const <String, dynamic>{};
}

List<dynamic> _jsonList(
  dynamic value, {
  List<String> nestedKeys = const <String>[
    'items',
    'data',
    'results',
    'rows',
    'values',
    'list',
  ],
  bool fallbackToMapValues = false,
}) {
  if (value is List) {
    return value;
  }
  if (value is Map) {
    for (final key in nestedKeys) {
      final nested = value[key];
      if (nested is List) {
        return nested;
      }
    }
    if (fallbackToMapValues) {
      return value.values.toList(growable: false);
    }
  }
  return const <dynamic>[];
}

List<Map<String, dynamic>> _jsonMapList(
  dynamic value, {
  List<String> nestedKeys = const <String>[
    'items',
    'data',
    'results',
    'rows',
    'values',
    'list',
  ],
  bool fallbackToMapValues = false,
}) {
  return _jsonList(
    value,
    nestedKeys: nestedKeys,
    fallbackToMapValues: fallbackToMapValues,
  ).whereType<Map>().map((item) => Map<String, dynamic>.from(item)).toList();
}

List<String> _jsonStringList(
  dynamic value, {
  List<String> nestedKeys = const <String>[
    'items',
    'data',
    'results',
    'rows',
    'values',
    'list',
  ],
  bool fallbackToMapValues = false,
}) {
  return _jsonList(
        value,
        nestedKeys: nestedKeys,
        fallbackToMapValues: fallbackToMapValues,
      )
      .map((item) => item?.toString() ?? '')
      .where((item) => item.isNotEmpty)
      .toList();
}

String _normalizeSuggestedWhitelistEntry(String platform, String entry) {
  final trimmed = entry.trim();
  if (trimmed.isEmpty) {
    return '';
  }
  switch (platform) {
    case 'whatsapp':
      return trimmed.replaceAll(RegExp(r'[^0-9]'), '');
    case 'email':
      return trimmed.toLowerCase();
    case 'discord':
    case 'telegram':
      return trimmed.replaceAll(
        RegExp(r'[^0-9a-z:_-]', caseSensitive: false),
        '',
      );
    default:
      return trimmed;
  }
}

int _asInt(dynamic value) {
  if (value is int) {
    return value;
  }
  if (value is double) {
    return value.round();
  }
  return int.tryParse(value?.toString() ?? '') ?? 0;
}

double _asDouble(dynamic value, {double fallback = 0}) {
  if (value is double) {
    return value;
  }
  if (value is int) {
    return value.toDouble();
  }
  return double.tryParse(value?.toString() ?? '') ?? fallback;
}

/// A whole number from JSON or a text field; null when there is none.
int? _asOptionalInt(Object? value) {
  if (value is num) return value.toInt();
  return int.tryParse(value?.toString() ?? '');
}

/// A whole number typed into a form, or null when it isn't one or lies
/// outside [min]..[max].
int? _parseBoundedInt(String text, {required int min, int? max}) {
  final value = int.tryParse(text.trim());
  if (value == null || value < min) return null;
  if (max != null && value > max) return null;
  return value;
}

/// Trimmed text of a JSON value, or [fallback] when it is missing or blank.
String _asText(Object? value, {String fallback = '—'}) {
  final text = value?.toString().trim() ?? '';
  return text.isEmpty ? fallback : text;
}

DateTime _parseTimestamp(String? raw) {
  if (raw == null || raw.isEmpty) {
    return DateTime.now();
  }
  final normalized = raw.contains('T') ? raw : '${raw.replaceFirst(' ', 'T')}Z';
  return DateTime.tryParse(normalized)?.toLocal() ?? DateTime.now();
}

DateTime? _parseOptionalTimestamp(String? raw) {
  if (raw == null || raw.isEmpty) {
    return null;
  }
  return _parseTimestamp(raw);
}

String _formatTimestamp(DateTime value) {
  final hour = value.hour.toString().padLeft(2, '0');
  final minute = value.minute.toString().padLeft(2, '0');
  final month = value.month.toString().padLeft(2, '0');
  final day = value.day.toString().padLeft(2, '0');
  return appStrings.arg1Arg2Arg3Arg4(month, day, hour, minute);
}

const List<String> _monthAbbreviations = <String>[
  'Jan',
  'Feb',
  'Mar',
  'Apr',
  'May',
  'Jun',
  'Jul',
  'Aug',
  'Sep',
  'Oct',
  'Nov',
  'Dec',
];

/// A calendar day such as "Jan 5, 2026" in local time; '—' when unknown.
String _formatDate(DateTime? value) {
  if (value == null) return '—';
  final local = value.toLocal();
  return appStrings.arg1Arg2Arg39(
    _monthAbbreviations[local.month - 1],
    local.day,
    local.year,
  );
}

/// [_formatDate] for an ISO-8601 string; one that doesn't parse shows its
/// first ten characters.
String _formatIsoDate(String? iso) {
  if (iso == null) return '—';
  final parsed = DateTime.tryParse(iso);
  if (parsed == null) return iso.substring(0, 10);
  return _formatDate(parsed);
}

String _formatTimeOnly(DateTime value) {
  final hour = value.hour.toString().padLeft(2, '0');
  final minute = value.minute.toString().padLeft(2, '0');
  final second = value.second.toString().padLeft(2, '0');
  return '$hour:$minute:$second';
}

String _formatDuration(int milliseconds) {
  final totalSeconds = math.max(0, milliseconds ~/ 1000);
  final hours = totalSeconds ~/ 3600;
  final minutes = (totalSeconds % 3600) ~/ 60;
  final seconds = totalSeconds % 60;
  if (hours > 0) {
    return '${hours.toString().padLeft(2, '0')}:${minutes.toString().padLeft(2, '0')}:${seconds.toString().padLeft(2, '0')}';
  }
  return '${minutes.toString().padLeft(2, '0')}:${seconds.toString().padLeft(2, '0')}';
}

String _formatElapsed(Duration value) {
  final totalSeconds = math.max(0, value.inSeconds);
  final hours = totalSeconds ~/ 3600;
  final minutes = (totalSeconds % 3600) ~/ 60;
  final seconds = totalSeconds % 60;
  if (hours > 0) {
    return appStrings.arg1HArg2M(hours, minutes);
  }
  if (minutes > 0) {
    return appStrings.arg1MArg2S(minutes, seconds);
  }
  return '${seconds}s';
}

String _formatNumber(int value) {
  final chars = value.abs().toString().split('').reversed.toList();
  final buffer = StringBuffer();
  for (var i = 0; i < chars.length; i++) {
    if (i > 0 && i % 3 == 0) {
      buffer.write('.');
    }
    buffer.write(chars[i]);
  }
  final formatted = buffer.toString().split('').reversed.join();
  return value < 0 ? '-$formatted' : formatted;
}

String _formatBytes(int bytes) {
  const kb = 1024;
  const mb = kb * 1024;
  const gb = mb * 1024;
  if (bytes >= gb) return appStrings.arg1Gb((bytes / gb).toStringAsFixed(1));
  if (bytes >= mb) return appStrings.arg1Mb((bytes / mb).toStringAsFixed(1));
  if (bytes >= kb) return appStrings.arg1Kb((bytes / kb).toStringAsFixed(1));
  return appStrings.arg1B(bytes);
}

/// Monospace text for ids, logs, keys and query results.
TextStyle _monoStyle({double size = 12, Color? color, FontWeight? weight}) {
  return GoogleFonts.geistMono(
    fontSize: size,
    color: color ?? _textPrimary,
    fontWeight: weight,
    height: 1.45,
  );
}

String _summarizeToolArgs(dynamic raw) {
  if (raw is Map && raw.isNotEmpty) {
    final first = raw.entries.first;
    return appStrings.arg1Arg24(first.key, first.value).trim();
  }
  return '';
}

String _summarizeToolResult(dynamic raw) {
  if (raw == null) {
    return '';
  }
  if (raw is Map) {
    if (raw['timedOut'] == true) {
      final durationMs = _asInt(raw['durationMs']);
      final durationText = durationMs > 0
          ? ' after ${_formatDuration(durationMs)}'
          : '';
      return appStrings.timedOutArg1(durationText);
    }
    if (raw['killed'] == true) {
      return appStrings.stoppedBeforeCompletion;
    }
    if (raw['error'] != null) {
      return raw['error'].toString();
    }
    if (raw['status'] != null && raw['status'].toString() == 'stopped') {
      return 'Stopped';
    }
    if (raw['message'] != null) {
      return raw['message'].toString();
    }
    if (raw['content'] != null) {
      return raw['content'].toString();
    }
    return raw.entries
        .take(2)
        .map((entry) => appStrings.arg1Arg24(entry.key, entry.value))
        .join(' • ');
  }
  final text = raw.toString();
  return text.length > 140 ? '${text.substring(0, 140)}…' : text;
}

String _titleCase(String value) {
  final normalized = value.trim();
  if (normalized.isEmpty) {
    return '';
  }
  return normalized
      .split(RegExp(r'\s+'))
      .map((part) {
        if (part.isEmpty) {
          return part;
        }
        return '${part[0].toUpperCase()}${part.substring(1)}';
      })
      .join(' ');
}

String _truncateRunText(String value, {int maxLength = 1400}) {
  final trimmed = value.trim();
  if (trimmed.length <= maxLength) {
    return trimmed;
  }
  return '${trimmed.substring(0, maxLength)}\n\n…truncated…';
}

extension on String {
  String ifEmpty(String fallback) => trim().isEmpty ? fallback : this;
}

String _relativeTime(DateTime time) {
  final now = DateTime.now();
  final difference = now.difference(time);
  if (difference.inSeconds < 45) return appStrings.justNow;
  if (difference.inMinutes < 60) {
    return appStrings.arg1MAgo(difference.inMinutes);
  }
  if (difference.inHours < 24 && now.day == time.day) {
    return appStrings.arg1HAgo(difference.inHours);
  }
  final yesterday = now.subtract(const Duration(days: 1));
  if (time.year == yesterday.year &&
      time.month == yesterday.month &&
      time.day == yesterday.day) {
    return appStrings.yesterday;
  }
  final months = <String>[
    appStrings.monthJan,
    appStrings.monthFeb,
    appStrings.monthMar,
    appStrings.monthApr,
    appStrings.monthMay,
    appStrings.monthJun,
    appStrings.monthJul,
    appStrings.monthAug,
    appStrings.monthSep,
    appStrings.monthOct,
    appStrings.monthNov,
    appStrings.monthDec,
  ];
  final date = appStrings.arg1Arg23(months[time.month - 1], time.day);
  return time.year == now.year ? date : appStrings.arg1Arg23(date, time.year);
}

/// Dialog content with a persistent scroll affordance and an owned controller.
class _ScrollableDialogBody extends StatefulWidget {
  const _ScrollableDialogBody({required this.width, required this.child});

  final double width;
  final Widget child;

  @override
  State<_ScrollableDialogBody> createState() => _ScrollableDialogBodyState();
}

class _ScrollableDialogBodyState extends State<_ScrollableDialogBody> {
  final ScrollController _scrollController = ScrollController();

  @override
  void dispose() {
    _scrollController.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return SizedBox(
      width: widget.width,
      child: Scrollbar(
        controller: _scrollController,
        thumbVisibility: true,
        child: SingleChildScrollView(
          controller: _scrollController,
          padding: const EdgeInsets.only(right: AppSpacing.md),
          child: widget.child,
        ),
      ),
    );
  }
}

/// Keeps failures above the actions, inside the dialog that needs attention.
class _DialogFormActions extends StatelessWidget {
  const _DialogFormActions({
    required this.onSubmit,
    required this.submitLabel,
    required this.busy,
    this.busyLabel,
    this.error,
  });

  final VoidCallback onSubmit;
  final String submitLabel;
  final bool busy;
  final String? busyLabel;
  final String? error;

  @override
  Widget build(BuildContext context) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      mainAxisSize: MainAxisSize.min,
      children: <Widget>[
        if (error != null) ...<Widget>[
          Semantics(liveRegion: true, child: _InlineError(message: error!)),
          const SizedBox(height: AppSpacing.sm),
        ],
        Align(
          alignment: Alignment.centerRight,
          child: Wrap(
            spacing: AppSpacing.xs,
            runSpacing: AppSpacing.xs,
            crossAxisAlignment: WrapCrossAlignment.center,
            children: <Widget>[
              OutlinedButton(
                onPressed: busy ? null : () => Navigator.of(context).pop(),
                child: Text(appStrings.cancel),
              ),
              FilledButton(
                onPressed: busy ? null : onSubmit,
                child: Text(
                  busy ? busyLabel ?? appStrings.saving : submitLabel,
                ),
              ),
            ],
          ),
        ),
      ],
    );
  }
}

/// Bring the first invalid field into view even when it is below the fold.
bool _validateDialogForm(GlobalKey<FormState> key) {
  final invalid = key.currentState!.validateGranularly();
  if (invalid.isEmpty) return true;
  WidgetsBinding.instance.addPostFrameCallback((_) {
    final field = invalid.first;
    if (field.mounted) {
      unawaited(Scrollable.ensureVisible(field.context, alignment: 0.15));
    }
  });
  return false;
}

/// Ties dialog resources to a dialog's lifetime. The future from showDialog
/// completes when the dialog starts closing, while its fields still animate out
/// and use them; this state is only disposed once the route is really gone.
class _DisposesDialogResources extends StatefulWidget {
  const _DisposesDialogResources({
    required this.resources,
    required this.child,
  });

  final Iterable<ChangeNotifier> resources;
  final Widget child;

  @override
  State<_DisposesDialogResources> createState() =>
      _DisposesDialogResourcesState();
}

class _DisposesDialogResourcesState extends State<_DisposesDialogResources> {
  @override
  void dispose() {
    for (final controller in widget.resources) {
      controller.dispose();
    }
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => widget.child;
}
