part of 'main.dart';

/// A target a device bar can make the default that is not one of the user's
/// own devices, such as the cloud computer or a Daytona sandbox. [online]
/// counts it in the bar's online total; null leaves it out of the count.
class _DeviceBarTarget {
  const _DeviceBarTarget({
    required this.target,
    required this.label,
    this.online,
  });

  final String target;
  final String label;
  final bool? online;
}

bool _isPhoneDevice(ComputerDeviceEntry device) =>
    _isPhonePlatform(device.platform);

bool _isComputerDevice(ComputerDeviceEntry device) => !_isPhoneDevice(device);

/// Whether the default target [target] points at [device].
bool _defaultTargetIsDevice(
  NeoAgentController controller,
  String target,
  ComputerDeviceEntry device,
) {
  final lower = target.toLowerCase();
  return lower == device.target.toLowerCase() ||
      (lower == 'local' && device.deviceId == controller.computerSelectedDeviceId);
}

IconData _deviceIconFor(ComputerDeviceEntry device) {
  if (!device.hasScreen) return Icons.terminal_rounded;
  final p = device.platform.toLowerCase();
  if (_isPhonePlatform(p)) return Icons.smartphone_rounded;
  if (p.contains('darwin') || p.contains('mac')) {
    return Icons.laptop_mac_outlined;
  }
  if (p.contains('win')) return Icons.desktop_windows_outlined;
  return Icons.computer_outlined;
}

/// The device bar of one Devices tab: which target is the default, a chip
/// row to change it, the rows of every device the tab covers, and ways to
/// add more. The Computer and Android tabs each build one with their own
/// filter and wording; the bar itself knows no device kinds.
class _DeviceBar extends StatefulWidget {
  const _DeviceBar({
    required this.controller,
    required this.defaultLabel,
    required this.includes,
    this.targets = const <_DeviceBarTarget>[],
    this.leadingRows = const <Widget>[],
    this.extraCount = (online: 0, total: 0),
    this.addActions = const <Widget>[],
    this.onSelectTarget,
    this.viewedDeviceId,
    this.onViewDevice,
  });

  final NeoAgentController controller;

  /// Names the default when it is one of this bar's targets, e.g.
  /// "Default computer".
  final String defaultLabel;

  /// Which of the user's devices this bar lists.
  final bool Function(ComputerDeviceEntry device) includes;

  /// Targets offered as chips before the devices.
  final List<_DeviceBarTarget> targets;

  /// Rows shown above the device rows, for things that are not devices
  /// (a sandbox, an emulator).
  final List<Widget> leadingRows;

  /// What [leadingRows] add to the online count that are not [targets].
  final ({int online, int total}) extraCount;

  /// The add row's buttons.
  final List<Widget> addActions;

  /// Makes a target the default. Defaults to the controller's selection.
  final ValueChanged<String>? onSelectTarget;

  /// The device whose screen the tab shows, when rows are tappable.
  final String? viewedDeviceId;

  /// Shows a device's screen in the tab. Null keeps rows passive.
  final ValueChanged<ComputerDeviceEntry>? onViewDevice;

  @override
  State<_DeviceBar> createState() => _DeviceBarState();
}

class _DeviceBarState extends State<_DeviceBar> {
  bool _expanded = false;

  NeoAgentController get controller => widget.controller;

  void _select(String target) {
    final onSelect = widget.onSelectTarget;
    if (onSelect != null) {
      onSelect(target);
    } else {
      unawaited(controller.selectDefaultComputerTarget(target));
    }
  }

  /// The default target's name wherever it lives, for a bar that does not
  /// hold it.
  String _defaultLabelAnywhere(String defaultTarget) {
    if (defaultTarget.isEmpty || defaultTarget == 'cloud') {
      return appStrings.devicesCloud;
    }
    if (defaultTarget == DaytonaSandbox.target) {
      return appStrings.daytonaSandbox;
    }
    for (final d in controller.computerDevices) {
      if (_defaultTargetIsDevice(controller, defaultTarget, d)) return d.label;
    }
    return defaultTarget;
  }

  Future<void> _promptRename(
    BuildContext context,
    ComputerDeviceEntry device,
  ) async {
    final textController = TextEditingController(text: device.label);
    final next = await showDialog<String>(
      context: context,
      builder: (ctx) => AlertDialog(
        title: Text(appStrings.rename),
        content: TextField(
          controller: textController,
          autofocus: true,
          decoration: InputDecoration(labelText: appStrings.deviceBarName),
          onSubmitted: (v) => Navigator.of(ctx).pop(v),
        ),
        actions: <Widget>[
          TextButton(
            onPressed: () => Navigator.of(ctx).pop(),
            child: Text(appStrings.cancel),
          ),
          FilledButton(
            onPressed: () => Navigator.of(ctx).pop(textController.text),
            child: Text(appStrings.save),
          ),
        ],
      ),
    );
    textController.dispose();
    if (next != null && next.trim().isNotEmpty && next.trim() != device.label) {
      await controller.renameComputerDevice(device.deviceId, next.trim());
    }
  }

  Future<void> _confirmRevoke(
    BuildContext context,
    ComputerDeviceEntry device,
  ) async {
    final String detail;
    if (_isPhoneDevice(device)) {
      detail = appStrings.deviceBarRemovePhoneDetail(
        appStrings.phoneControlTitle,
      );
    } else if (device.hasScreen) {
      detail = appStrings.devicesRemoveCompanionDetail;
    } else {
      detail = appStrings.devicesRemoveCliDetail(
        appStrings.devicesAddComputer,
      );
    }
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (ctx) => AlertDialog(
        title: Text(appStrings.deviceBarRemoveTitle(device.label)),
        content: Text(detail),
        actions: <Widget>[
          TextButton(
            onPressed: () => Navigator.of(ctx).pop(false),
            child: Text(appStrings.cancel),
          ),
          FilledButton(
            onPressed: () => Navigator.of(ctx).pop(true),
            child: Text(appStrings.remove),
          ),
        ],
      ),
    );
    if (confirmed == true) {
      await controller.revokeComputerDevice(device.deviceId);
    }
  }

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final devices = controller.computerDevices
        .where(widget.includes)
        .toList(growable: false);
    final defaultTarget = controller.computerDefaultTarget.toLowerCase();
    final busy = controller.isRunningDeviceAction;

    _DeviceBarTarget? activeTarget;
    for (final t in widget.targets) {
      if (t.target.toLowerCase() == defaultTarget) activeTarget = t;
    }
    ComputerDeviceEntry? activeDevice;
    for (final d in devices) {
      if (_defaultTargetIsDevice(controller, defaultTarget, d)) {
        activeDevice = d;
        break;
      }
    }
    final defaultHere = activeTarget != null || activeDevice != null;
    final activeLabel =
        activeTarget?.label ??
        activeDevice?.label ??
        _defaultLabelAnywhere(defaultTarget);
    final Color activeDotColor;
    if (activeTarget != null) {
      activeDotColor = _success;
    } else if (activeDevice != null && activeDevice.online) {
      activeDotColor = activeDevice.paused ? _warning : _success;
    } else {
      activeDotColor = theme.colorScheme.outline;
    }
    final onlineCount =
        devices.where((d) => d.online && !d.paused).length +
        widget.targets.where((t) => t.online == true).length +
        widget.extraCount.online;
    final totalCount =
        devices.length +
        widget.targets.where((t) => t.online != null).length +
        widget.extraCount.total;

    return Container(
      decoration: BoxDecoration(
        color: theme.colorScheme.surfaceContainerLow,
        borderRadius: BorderRadius.circular(12),
        border: Border.all(color: theme.colorScheme.outlineVariant),
      ),
      clipBehavior: Clip.antiAlias,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        mainAxisSize: MainAxisSize.min,
        children: <Widget>[
          InkWell(
            onTap: () => setState(() => _expanded = !_expanded),
            child: Padding(
              padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 8),
              child: Row(
                children: <Widget>[
                  _DeviceStatusDot(color: activeDotColor),
                  const SizedBox(width: 8),
                  Expanded(
                    child: Text.rich(
                      TextSpan(
                        children: <InlineSpan>[
                          TextSpan(
                            text:
                                '${defaultHere ? widget.defaultLabel : appStrings.deviceBarDefaultDevice}: ',
                            style: theme.textTheme.labelMedium?.copyWith(
                              color: theme.colorScheme.onSurfaceVariant,
                              fontWeight: FontWeight.w600,
                            ),
                          ),
                          TextSpan(
                            text: activeLabel,
                            style: theme.textTheme.labelMedium?.copyWith(
                              color: defaultHere
                                  ? theme.colorScheme.onSurface
                                  : theme.colorScheme.onSurfaceVariant,
                              fontWeight: FontWeight.w700,
                            ),
                          ),
                        ],
                      ),
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                    ),
                  ),
                  const SizedBox(width: 8),
                  Container(
                    padding: const EdgeInsets.symmetric(
                      horizontal: 7,
                      vertical: 2,
                    ),
                    decoration: BoxDecoration(
                      color: theme.colorScheme.surfaceContainerHighest,
                      borderRadius: BorderRadius.circular(999),
                    ),
                    child: Text(
                      '$onlineCount/$totalCount',
                      style: theme.textTheme.labelSmall?.copyWith(
                        color: theme.colorScheme.onSurfaceVariant,
                        fontWeight: FontWeight.w600,
                      ),
                    ),
                  ),
                  const SizedBox(width: 4),
                  AnimatedRotation(
                    turns: _expanded ? 0.5 : 0.0,
                    duration: const Duration(milliseconds: 160),
                    child: Icon(
                      Icons.expand_more_rounded,
                      size: 18,
                      color: theme.colorScheme.onSurfaceVariant,
                    ),
                  ),
                ],
              ),
            ),
          ),
          if (_expanded) ...<Widget>[
            const Divider(height: 1),
            Padding(
              padding: const EdgeInsets.fromLTRB(12, 10, 12, 12),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: <Widget>[
                  if (widget.targets.isNotEmpty || devices.isNotEmpty) ...<
                    Widget
                  >[
                    Wrap(
                      spacing: 8,
                      runSpacing: 6,
                      crossAxisAlignment: WrapCrossAlignment.center,
                      children: <Widget>[
                        for (final t in widget.targets)
                          ChoiceChip(
                            label: Text(t.label),
                            selected: identical(t, activeTarget),
                            onSelected: busy ? null : (_) => _select(t.target),
                          ),
                        for (final d in devices)
                          ChoiceChip(
                            label: ConstrainedBox(
                              constraints: const BoxConstraints(maxWidth: 160),
                              child: Text(
                                d.label,
                                maxLines: 1,
                                overflow: TextOverflow.ellipsis,
                              ),
                            ),
                            selected: identical(d, activeDevice),
                            onSelected: busy ? null : (_) => _select(d.target),
                          ),
                      ],
                    ),
                    const SizedBox(height: 10),
                    const Divider(height: 1),
                    const SizedBox(height: 8),
                  ],
                  ConstrainedBox(
                    constraints: const BoxConstraints(maxHeight: 220),
                    child: SingleChildScrollView(
                      child: Column(
                        mainAxisSize: MainAxisSize.min,
                        children: <Widget>[
                          ...widget.leadingRows,
                          for (final d in devices)
                            _DeviceBarDeviceRow(
                              device: d,
                              thisDevice:
                                  controller.localComputerDeviceId.isNotEmpty &&
                                  d.deviceId == controller.localComputerDeviceId,
                              busy: controller.isComputerDeviceBusy(d.deviceId),
                              selected:
                                  widget.onViewDevice != null &&
                                  d.deviceId == widget.viewedDeviceId,
                              onTap: widget.onViewDevice == null
                                  ? null
                                  : () => widget.onViewDevice!(d),
                              onPause: () => controller.pauseComputerDevice(
                                d.deviceId,
                                !d.paused,
                              ),
                              onRename: () => _promptRename(context, d),
                              onRemove: () => _confirmRevoke(context, d),
                            ),
                        ],
                      ),
                    ),
                  ),
                  if (widget.addActions.isNotEmpty) ...<Widget>[
                    const SizedBox(height: 4),
                    Wrap(spacing: 4, children: widget.addActions),
                  ],
                ],
              ),
            ),
          ],
        ],
      ),
    );
  }
}

class _DeviceStatusDot extends StatelessWidget {
  const _DeviceStatusDot({required this.color});

  final Color color;

  @override
  Widget build(BuildContext context) {
    return Container(
      width: 8,
      height: 8,
      decoration: BoxDecoration(shape: BoxShape.circle, color: color),
    );
  }
}

class _DeviceTag extends StatelessWidget {
  const _DeviceTag({required this.label, required this.color, this.fill});

  final String label;
  final Color color;
  final Color? fill;

  @override
  Widget build(BuildContext context) {
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 6, vertical: 1),
      decoration: BoxDecoration(
        color: fill ?? color.withValues(alpha: 0.14),
        borderRadius: BorderRadius.circular(999),
      ),
      child: Text(
        label,
        style: TextStyle(
          color: color,
          fontSize: 10.5,
          fontWeight: FontWeight.w600,
        ),
      ),
    );
  }
}

/// The layout every row of a device bar shares: status, icon, name with
/// tags, a status line and the row's actions. Tappable rows highlight the
/// one on screen.
class _DeviceBarRowShell extends StatelessWidget {
  const _DeviceBarRowShell({
    required this.status,
    required this.icon,
    required this.title,
    required this.subtitle,
    this.tags = const <Widget>[],
    this.actions = const <Widget>[],
    this.selected = false,
    this.onTap,
  });

  final Widget status;
  final IconData icon;
  final String title;
  final String subtitle;
  final List<Widget> tags;
  final List<Widget> actions;
  final bool selected;
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final row = Padding(
      padding: const EdgeInsets.symmetric(vertical: 4),
      child: Row(
        children: <Widget>[
          status,
          const SizedBox(width: 8),
          Icon(icon, size: 18, color: theme.colorScheme.onSurfaceVariant),
          const SizedBox(width: 8),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: <Widget>[
                Wrap(
                  spacing: 6,
                  crossAxisAlignment: WrapCrossAlignment.center,
                  children: <Widget>[
                    Text(
                      title,
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                      style: theme.textTheme.bodyMedium?.copyWith(
                        fontWeight: FontWeight.w600,
                      ),
                    ),
                    ...tags,
                  ],
                ),
                Text(
                  subtitle,
                  maxLines: 2,
                  overflow: TextOverflow.ellipsis,
                  style: theme.textTheme.bodySmall?.copyWith(
                    color: theme.colorScheme.onSurfaceVariant,
                  ),
                ),
              ],
            ),
          ),
          ...actions,
        ],
      ),
    );
    if (onTap == null) return row;
    return Material(
      color: selected
          ? theme.colorScheme.primary.withValues(alpha: 0.1)
          : Colors.transparent,
      borderRadius: BorderRadius.circular(8),
      child: InkWell(
        borderRadius: BorderRadius.circular(8),
        onTap: onTap,
        child: row,
      ),
    );
  }
}

class _DeviceBarDeviceRow extends StatelessWidget {
  const _DeviceBarDeviceRow({
    required this.device,
    required this.thisDevice,
    required this.busy,
    required this.selected,
    required this.onTap,
    required this.onPause,
    required this.onRename,
    required this.onRemove,
  });

  final ComputerDeviceEntry device;
  final bool thisDevice;
  final bool busy;
  final bool selected;
  final VoidCallback? onTap;
  final VoidCallback onPause;
  final VoidCallback onRename;
  final VoidCallback onRemove;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final d = device;
    final String status;
    if (!d.online) {
      final lastSeen = d.lastSeenAt;
      status = lastSeen == null
          ? appStrings.devicesStatusOffline
          : appStrings.devicesStatusOfflineSince(
              _relativeTime(lastSeen.toLocal()),
            );
    } else {
      status = d.paused ? appStrings.paused : appStrings.devicesStatusOnline;
    }
    return _DeviceBarRowShell(
      status: _DeviceStatusDot(
        color: !d.online
            ? theme.colorScheme.outline
            : (d.paused ? _warning : _success),
      ),
      icon: _deviceIconFor(d),
      title: d.label,
      subtitle: status,
      selected: selected,
      onTap: onTap,
      tags: <Widget>[
        if (thisDevice) _DeviceTag(label: appStrings.thisDevice, color: _info),
        if (d.isAgentControlling)
          _DeviceTag(label: appStrings.devicesAgentActive, color: _warning),
        if (!d.hasScreen)
          _DeviceTag(
            label: appStrings.devicesCommandsAndFiles,
            color: theme.colorScheme.onSurfaceVariant,
            fill: theme.colorScheme.surfaceContainerHighest,
          ),
      ],
      actions: <Widget>[
        if (d.online)
          TextButton(
            onPressed: busy ? null : onPause,
            child: Text(
              d.paused ? appStrings.resumeDevice : appStrings.pauseDevice,
            ),
          ),
        IconButton(
          icon: const Icon(Icons.edit_outlined, size: 17),
          tooltip: appStrings.rename,
          visualDensity: VisualDensity.compact,
          onPressed: busy ? null : onRename,
        ),
        IconButton(
          icon: const Icon(Icons.delete_outline, size: 17),
          tooltip: appStrings.remove,
          visualDensity: VisualDensity.compact,
          onPressed: busy ? null : onRemove,
        ),
      ],
    );
  }
}

/// How to add a phone: the phone lends itself from its own NeoAgent app, so
/// there is no code to pair.
Future<void> _showAddPhone(BuildContext context) {
  return showDialog<void>(
    context: context,
    builder: (ctx) => AlertDialog(
      icon: const Icon(Icons.smartphone_rounded),
      title: Text(appStrings.deviceBarAddPhone),
      content: Text(
        appStrings.deviceBarAddPhoneDetail(
          appStrings.settingsPageComputer,
          appStrings.phoneControlTitle,
        ),
      ),
      actions: <Widget>[
        FilledButton(
          onPressed: () => Navigator.of(ctx).pop(),
          child: Text(appStrings.close),
        ),
      ],
    ),
  );
}
