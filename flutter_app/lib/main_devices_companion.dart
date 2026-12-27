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
/// swipe, scroll or keystroke goes back to it under the person's own control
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

  /// What the unseen keyboard field holds between keystrokes. It gives a
  /// touch keyboard's backspace, which sends no key event, something to erase.
  static const String _typingRest = '\u200b';
  static const TextEditingValue _typingIdle = TextEditingValue(
    text: _typingRest,
    selection: TextSelection.collapsed(offset: _typingRest.length),
  );

  /// Keys that type no character, by the name every companion understands.
  static final Map<LogicalKeyboardKey, String> _namedKeys =
      <LogicalKeyboardKey, String>{
        LogicalKeyboardKey.enter: 'enter',
        LogicalKeyboardKey.numpadEnter: 'enter',
        LogicalKeyboardKey.backspace: 'backspace',
        LogicalKeyboardKey.tab: 'tab',
        LogicalKeyboardKey.escape: 'escape',
        LogicalKeyboardKey.arrowLeft: 'left',
        LogicalKeyboardKey.arrowRight: 'right',
        LogicalKeyboardKey.arrowUp: 'up',
        LogicalKeyboardKey.arrowDown: 'down',
      };

  // A field nobody sees, because only a text field gets composed characters
  // (dead keys, input methods) and opens a phone's on-screen keyboard.
  final TextEditingController _typing = TextEditingController.fromValue(
    _typingIdle,
  );
  late final FocusNode _keyboard = FocusNode(onKeyEvent: _onKey);
  final List<({String target, String action, Map<String, Object?> payload})>
  _outbox = <({String target, String action, Map<String, Object?> payload})>[];
  bool _sending = false;
  String? _streamingDeviceId;
  bool _noPicture = false;

  NeoAgentController get _controller => widget.controller;
  ComputerDeviceEntry get _device => widget.device;
  bool get _isPhone => _isPhonePlatform(_device.platform);
  bool get _live => _device.online && !_device.paused;

  /// Whether focusing the keyboard field covers the screen with a keyboard.
  bool get _onTouchViewer =>
      defaultTargetPlatform == TargetPlatform.android ||
      defaultTargetPlatform == TargetPlatform.iOS;

  @override
  void initState() {
    super.initState();
    _typing.addListener(_onTyped);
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
    _keyboard.dispose();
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

  /// Input leaves one request at a time, so it arrives in the order it was
  /// made. Characters typed while one is under way go out together.
  void _send(String action, Map<String, Object?> payload) {
    final target = _device.target;
    final last = _outbox.lastOrNull;
    if (action == 'type' &&
        last != null &&
        last.action == 'type' &&
        last.target == target &&
        last.payload['pressEnter'] != true) {
      _outbox.removeLast();
      payload = <String, Object?>{
        ...payload,
        'text': '${last.payload['text']}${payload['text']}',
      };
    }
    _outbox.add((target: target, action: action, payload: payload));
    unawaited(_drainOutbox());
  }

  Future<void> _drainOutbox() async {
    if (_sending) return;
    _sending = true;
    while (_outbox.isNotEmpty) {
      final next = _outbox.removeAt(0);
      await _controller.sendComputerInput(
        next.action,
        next.payload,
        deviceTarget: next.target,
      );
    }
    _sending = false;
  }

  void _onPointerSignal(PointerSignalEvent event) {
    if (event is! PointerScrollEvent) return;
    // Wheel deltas go out in the desktop convention: 120 a notch, negative
    // to scroll down.
    _send('scroll', <String, Object?>{
      'deltaX': -event.scrollDelta.dx.round(),
      'deltaY': -event.scrollDelta.dy.round(),
    });
  }

  KeyEventResult _onKey(FocusNode node, KeyEvent event) {
    // While an input method composes, Enter and Backspace belong to it.
    final composing = _typing.value.composing;
    final key = _namedKeys[event.logicalKey];
    if (key == null || (composing.isValid && !composing.isCollapsed)) {
      return KeyEventResult.ignored;
    }
    if (event is! KeyUpEvent) _send('key', <String, Object?>{'key': key});
    return KeyEventResult.handled;
  }

  /// Passes on whatever the keyboard or a paste put into the unseen field.
  void _onTyped() {
    final value = _typing.value;
    if (value.text == _typingRest) return;
    if (value.composing.isValid && !value.composing.isCollapsed) return;
    _typing.value = _typingIdle;
    if (value.text.isEmpty) {
      _send('key', <String, Object?>{'key': 'backspace'});
      return;
    }
    final lines = value.text.replaceAll(_typingRest, '').split('\n');
    for (var i = 0; i < lines.length; i++) {
      final enter = i < lines.length - 1;
      if (lines[i].isEmpty && !enter) continue;
      _send('type', <String, Object?>{'text': lines[i], 'pressEnter': enter});
    }
  }

  void _focusKeyboard() {
    if (!_onTouchViewer) _keyboard.requestFocus();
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
            : (x, y) {
                _focusKeyboard();
                _send('click', <String, Object?>{
                  'x': x.round(),
                  'y': y.round(),
                });
              },
        onSwipe: agentActive
            ? null
            : (x1, y1, x2, y2) {
                _focusKeyboard();
                _send('drag', <String, Object?>{
                  'x1': x1.round(),
                  'y1': y1.round(),
                  'x2': x2.round(),
                  'y2': y2.round(),
                  'durationMs': 280,
                });
              },
        onFrameTimeout: () {
          if (mounted) setState(() => _noPicture = true);
        },
        firstFrameTimeout: const Duration(seconds: 12),
      ),
    );
    // Taps on the picture and the keys below it leave the keyboard focused.
    return TextFieldTapRegion(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: <Widget>[
          Expanded(
            child: Semantics(
              label: appStrings.liveViewHint(device.label),
              child: ListenableBuilder(
                listenable: _keyboard,
                builder: (context, child) => DecoratedBox(
                  position: DecorationPosition.foreground,
                  decoration: BoxDecoration(
                    border: Border.all(
                      color: _keyboard.hasFocus
                          ? theme.colorScheme.primary
                          : theme.colorScheme.outlineVariant,
                    ),
                    borderRadius: BorderRadius.circular(14),
                  ),
                  child: child,
                ),
                child: ClipRRect(
                  borderRadius: BorderRadius.circular(14),
                  child: ColoredBox(
                    color: const Color(0xFF111111),
                    child: Stack(
                      fit: StackFit.expand,
                      children: <Widget>[
                        Positioned(
                          left: 0,
                          top: 0,
                          width: 1,
                          height: 1,
                          child: Opacity(
                            opacity: 0,
                            child: TextField(
                              key: const ValueKey<String>('companion-keyboard'),
                              controller: _typing,
                              focusNode: _keyboard,
                              enabled: !agentActive,
                              maxLines: null,
                              autocorrect: false,
                              enableSuggestions: false,
                              decoration: const InputDecoration.collapsed(
                                hintText: null,
                              ),
                            ),
                          ),
                        ),
                        screen,
                        if (_onTouchViewer && !agentActive)
                          Positioned(
                            right: 8,
                            bottom: 8,
                            child: IconButton.filledTonal(
                              tooltip: appStrings.typeOnDevice(device.label),
                              onPressed: () => _keyboard.hasFocus
                                  ? _keyboard.unfocus()
                                  : _keyboard.requestFocus(),
                              icon: const Icon(Icons.keyboard_rounded),
                            ),
                          ),
                        if (agentActive)
                          Positioned(
                            left: 12,
                            right: 12,
                            bottom: 12,
                            child: _LiveViewNotice(
                              text: appStrings.liveViewAgentActive(
                                device.label,
                              ),
                            ),
                          ),
                      ],
                    ),
                  ),
                ),
              ),
            ),
          ),
          if (_isPhone)
            _AndroidKeyBar(
              enabled: !agentActive,
              onKey: (key) async => _send('key', <String, Object?>{'key': key}),
            ),
        ],
      ),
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
