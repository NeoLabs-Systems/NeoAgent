part of 'main.dart';

/// The companion device the computer view is pointed at, if it is one: an
/// explicit `local:<id>` target, or the selected device behind `local`.
ComputerDeviceEntry? _viewedCompanionDevice(
  NeoAgentController controller,
  String? deviceTarget,
) {
  final target = (deviceTarget ?? controller.computerDefaultTarget).trim();
  final devices = controller.computerDevices;
  String? deviceId;
  if (target.toLowerCase().startsWith('local:')) {
    deviceId = target.substring('local:'.length);
  } else if (target.toLowerCase() == 'local') {
    deviceId = controller.computerSelectedDeviceId;
    // The server picks the only device when none is selected.
    if ((deviceId == null || deviceId.isEmpty) && devices.length == 1) {
      return devices.single;
    }
  }
  if (deviceId == null || deviceId.isEmpty) return null;
  for (final device in devices) {
    if (device.deviceId == deviceId) return device;
  }
  return null;
}

bool _isPhonePlatform(String platform) =>
    platform.toLowerCase().contains('android');

/// Another of the user's devices, live: its screen streams in, and a tap,
/// swipe, scroll or typed text goes back to it under the person's own control
/// lease. Desktops and phones share this view; a phone adds its Back, Home
/// and Recents keys underneath.
class _CompanionLiveView extends StatefulWidget {
  const _CompanionLiveView({required this.controller, required this.device});

  final NeoAgentController controller;
  final ComputerDeviceEntry device;

  @override
  State<_CompanionLiveView> createState() => _CompanionLiveViewState();
}

class _CompanionLiveViewState extends State<_CompanionLiveView> {
  static const int _desktopFps = 8;
  static const int _quality = 60;

  final TextEditingController _typing = TextEditingController();
  String? _streamingDeviceId;
  bool _noPicture = false;

  NeoAgentController get _controller => widget.controller;
  ComputerDeviceEntry get _device => widget.device;
  bool get _isPhone => _isPhonePlatform(_device.platform);
  bool get _live => _device.online && !_device.paused;

  @override
  void initState() {
    super.initState();
    _syncStream();
  }

  @override
  void didUpdateWidget(covariant _CompanionLiveView oldWidget) {
    super.didUpdateWidget(oldWidget);
    _syncStream();
  }

  @override
  void dispose() {
    _stopStream();
    _typing.dispose();
    super.dispose();
  }

  /// One stream per viewed device, running only while the device can send.
  void _syncStream() {
    final wanted = _live ? _device.deviceId : null;
    if (wanted == _streamingDeviceId) return;
    _stopStream();
    if (wanted == null) return;
    _streamingDeviceId = wanted;
    _noPicture = false;
    unawaited(
      _controller.startStreamRuntime(
        platform: 'desktop',
        deviceId: wanted,
        // A phone's screenshots are rate-limited by Android; asking for more
        // only queues them.
        fps: _isPhone ? 3 : _desktopFps,
        quality: _quality,
      ),
    );
  }

  void _stopStream() {
    final id = _streamingDeviceId;
    if (id == null) return;
    _streamingDeviceId = null;
    unawaited(
      _controller
          .stopStreamRuntime(platform: 'desktop', deviceId: id)
          .catchError((Object _) {}),
    );
  }

  Future<void> _send(String action, Map<String, Object?> payload) =>
      _controller.sendComputerInput(
        action,
        payload,
        deviceTarget: _device.target,
      );

  void _onPointerSignal(PointerSignalEvent event) {
    if (event is! PointerScrollEvent) return;
    // Wheel deltas go out in the desktop convention: 120 a notch, negative
    // to scroll down.
    unawaited(
      _send('scroll', <String, Object?>{
        'deltaX': -event.scrollDelta.dx.round(),
        'deltaY': -event.scrollDelta.dy.round(),
      }),
    );
  }

  void _submitTyping() {
    final text = _typing.text;
    if (text.isEmpty) return;
    _typing.clear();
    unawaited(
      _send('type', <String, Object?>{'text': text, 'pressEnter': false}),
    );
  }

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final device = _device;
    final socket = _controller.streamSocket;
    if (!device.online) {
      return _ComputerSurface(
        child: _ComputerEmptyState(
          icon: _isPhone
              ? Icons.mobile_off_rounded
              : Icons.desktop_access_disabled_rounded,
          title: appStrings.liveViewOffline(device.label),
          message: appStrings.liveViewOfflineDetail,
        ),
      );
    }
    if (device.paused) {
      return _ComputerSurface(
        child: _ComputerEmptyState(
          icon: Icons.pause_circle_outline_rounded,
          title: appStrings.liveViewPaused(device.label),
          message: appStrings.liveViewPausedDetail,
          action: FilledButton.tonalIcon(
            onPressed: () =>
                _controller.pauseComputerDevice(device.deviceId, false),
            icon: const Icon(Icons.play_arrow_rounded),
            label: Text(appStrings.resumeDevice),
          ),
        ),
      );
    }
    if (socket == null || _noPicture) {
      return _ComputerSurface(
        child: _ComputerEmptyState(
          icon: Icons.image_not_supported_outlined,
          title: appStrings.liveViewNoPicture(device.label),
          message: appStrings.liveViewNoPictureDetail,
          action: socket == null
              ? null
              : OutlinedButton.icon(
                  onPressed: () => setState(() {
                    _noPicture = false;
                    _streamingDeviceId = null;
                    _syncStream();
                  }),
                  icon: const Icon(Icons.refresh_rounded),
                  label: Text(appStrings.tryAgain),
                ),
        ),
      );
    }
    final agentActive = device.isAgentControlling;
    final screen = Listener(
      onPointerSignal: agentActive ? null : _onPointerSignal,
      child: StreamRenderer(
        key: ValueKey<String>('companion-${device.deviceId}'),
        socket: socket,
        deviceId: device.deviceId,
        platform: 'desktop',
        onTap: agentActive
            ? null
            : (x, y) => unawaited(
                _send('click', <String, Object?>{'x': x.round(), 'y': y.round()}),
              ),
        onSwipe: agentActive
            ? null
            : (x1, y1, x2, y2) => unawaited(
                _send('drag', <String, Object?>{
                  'x1': x1.round(),
                  'y1': y1.round(),
                  'x2': x2.round(),
                  'y2': y2.round(),
                  'durationMs': 280,
                }),
              ),
        onFrameTimeout: () {
          if (mounted) setState(() => _noPicture = true);
        },
        firstFrameTimeout: const Duration(seconds: 12),
      ),
    );
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: <Widget>[
        Expanded(
          child: Semantics(
            label: appStrings.liveViewHint(device.label),
            child: DecoratedBox(
              decoration: BoxDecoration(
                color: const Color(0xFF111111),
                border: Border.all(color: theme.colorScheme.outlineVariant),
                borderRadius: BorderRadius.circular(14),
              ),
              child: ClipRRect(
                borderRadius: BorderRadius.circular(13),
                child: Stack(
                  fit: StackFit.expand,
                  children: <Widget>[
                    screen,
                    if (agentActive)
                      Positioned(
                        left: 12,
                        right: 12,
                        bottom: 12,
                        child: _LiveViewNotice(
                          text: appStrings.liveViewAgentActive(device.label),
                        ),
                      ),
                  ],
                ),
              ),
            ),
          ),
        ),
        const SizedBox(height: 6),
        Row(
          children: <Widget>[
            Expanded(
              child: TextField(
                controller: _typing,
                enabled: !agentActive,
                textInputAction: TextInputAction.send,
                onSubmitted: (_) => _submitTyping(),
                decoration: InputDecoration(
                  isDense: true,
                  prefixIcon: const Icon(Icons.keyboard_rounded, size: 18),
                  hintText: appStrings.typeOnDevice(device.label),
                  border: const OutlineInputBorder(),
                ),
              ),
            ),
            const SizedBox(width: 4),
            IconButton(
              tooltip: appStrings.typeOnDeviceSend,
              onPressed: agentActive ? null : _submitTyping,
              icon: const Icon(Icons.send_rounded),
            ),
          ],
        ),
        if (_isPhone)
          _AndroidKeyBar(
            enabled: !agentActive,
            onKey: (key) => _send('key', <String, Object?>{'key': key}),
          ),
      ],
    );
  }
}

class _LiveViewNotice extends StatelessWidget {
  const _LiveViewNotice({required this.text});

  final String text;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    return Material(
      color: theme.colorScheme.inverseSurface.withValues(alpha: 0.88),
      borderRadius: BorderRadius.circular(AppRadius.pill),
      child: Padding(
        padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 8),
        child: Row(
          mainAxisSize: MainAxisSize.min,
          children: <Widget>[
            Icon(
              Icons.auto_awesome_rounded,
              size: 16,
              color: theme.colorScheme.onInverseSurface,
            ),
            const SizedBox(width: 8),
            Flexible(
              child: Text(
                text,
                style: theme.textTheme.bodySmall?.copyWith(
                  color: theme.colorScheme.onInverseSurface,
                ),
              ),
            ),
          ],
        ),
      ),
    );
  }
}

/// Settings › Computer on a phone: the one switch that lends this phone to
/// the agent, and what the phone still needs before that works. It is off
/// until the owner turns it on here; nothing else in the app asks for it or
/// opens Android's Accessibility settings on its own.
class _ThisPhoneSettingsGroup extends StatelessWidget {
  const _ThisPhoneSettingsGroup({required this.controller});

  final NeoAgentController controller;

  @override
  Widget build(BuildContext context) {
    final enabled = controller.localComputerEnabled;
    final system = _jsonMap(controller.localComputerStatus['permissions']);
    final needsAccessibility = system['inputControl'] == 'required';
    final noScreenshots = system['screenCapture'] == 'unsupported';
    final paused = controller.localComputerPaused;
    final connected = controller.localComputerConnected;
    final device = controller.thisComputerDevice;
    final error = controller.localComputerError;

    final String status;
    if (!enabled) {
      status = appStrings.phoneControlDetail;
    } else if (needsAccessibility) {
      // Android 13+ greys the service switch out for apps installed outside
      // a store until the owner allows it once in App info.
      status =
          '${appStrings.phoneControlNeedsAccessibility} '
          '${appStrings.phoneControlRestrictedHint}';
    } else if (!connected) {
      status = appStrings.connecting;
    } else if (paused) {
      status = appStrings.phoneControlPaused;
    } else if (noScreenshots) {
      status = appStrings.phoneControlNeedsAndroid11;
    } else {
      status = appStrings.phoneControlReady;
    }

    return _SettingsGroup(
      anchor: 'thisPhone',
      title: appStrings.phoneControlTitle,
      children: <Widget>[
        _SettingsRow(
          label: appStrings.phoneControlTitle,
          description: enabled && error?.isNotEmpty == true ? error : status,
          control: Switch(
            value: enabled,
            onChanged: controller.setThisPhoneControlEnabled,
          ),
        ),
        if (enabled && needsAccessibility)
          _SettingsRow(
            label: appStrings.phoneControlOpenSettings,
            control: OutlinedButton.icon(
              onPressed: () =>
                  controller.openLocalComputerSystemPermission('input'),
              icon: const Icon(Icons.accessibility_new_rounded, size: 18),
              label: Text(appStrings.phoneControlOpenSettings),
            ),
          )
        else if (enabled && connected && device != null)
          _SettingsRow(
            label: paused ? appStrings.resumeDevice : appStrings.pauseDevice,
            control: OutlinedButton.icon(
              onPressed: () =>
                  controller.pauseComputerDevice(device.deviceId, !paused),
              icon: Icon(
                paused ? Icons.play_arrow_rounded : Icons.pause_rounded,
                size: 18,
              ),
              label: Text(
                paused ? appStrings.resumeDevice : appStrings.pauseDevice,
              ),
            ),
          ),
      ],
    );
  }
}
