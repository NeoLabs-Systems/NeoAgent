part of 'main.dart';

enum _DeviceTab { computer, android }

class DevicesPanel extends StatefulWidget {
  const DevicesPanel({
    super.key,
    required this.controller,
    this.deviceTarget,
    this.showProviderPicker = true,
    this.computerOnly = false,
  });

  final NeoAgentController controller;
  final String? deviceTarget;
  final bool showProviderPicker;
  final bool computerOnly;

  @override
  State<DevicesPanel> createState() => _DevicesPanelState();
}

class _DevicesPanelState extends State<DevicesPanel> {
  final TextEditingController _teachGoalController = TextEditingController();
  final TextEditingController _androidAppController = TextEditingController();
  _DeviceTab _device = _DeviceTab.computer;

  /// What the Android tab shows: a phone's device id, [_emulatorPick] for
  /// the emulator, or null to follow the default phone.
  String? _androidPick;
  static const String _emulatorPick = '';
  bool _teachComposerVisible = false;
  bool _showLocalPermissions = false;
  Timer? _androidPollTimer;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (mounted) {
        unawaited(
          widget.controller.refreshDevices(deviceTarget: widget.deviceTarget),
        );
      }
    });
    // The emulator boots asynchronously, so the panel has to poll: without this
    // "Start Android" looks like it does nothing until the page is reloaded.
    _androidPollTimer = Timer.periodic(
      const Duration(seconds: 3),
      (_) => unawaited(_pollAndroid()),
    );
  }

  @override
  void dispose() {
    _androidPollTimer?.cancel();
    _teachGoalController.dispose();
    _androidAppController.dispose();
    super.dispose();
  }

  Future<void> _pollAndroid() async {
    if (!mounted || widget.computerOnly) return;
    if (_device != _DeviceTab.android) return;
    final controller = widget.controller;
    if (controller.isRunningDeviceAction) return;
    await controller.refreshAndroidRuntime();
    // A phone streams its own screen; only the emulator needs frames pulled.
    if (!mounted || _viewedPhone() != null) return;
    await controller.refreshAndroidFrameRuntime();
  }

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    if (widget.computerOnly) {
      return Padding(
        padding: const EdgeInsets.all(10),
        child: _buildComputer(context),
      );
    }
    return Padding(
      padding: const EdgeInsets.fromLTRB(14, 12, 14, 12),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: <Widget>[
          Row(
            children: <Widget>[
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: <Widget>[
                    Text(appStrings.devices, style: _displayTitleStyle(26)),
                    const SizedBox(height: 4),
                    Text(
                      appStrings.aPrivateLinuxComputerOrAn,
                      style: theme.textTheme.bodySmall?.copyWith(
                        color: _textSecondary,
                        height: 1.4,
                      ),
                    ),
                  ],
                ),
              ),
              IconButton(
                tooltip: appStrings.refresh,
                onPressed: widget.controller.isRefreshingDevices
                    ? null
                    : () => widget.controller.refreshDevices(
                        deviceTarget: widget.deviceTarget,
                      ),
                icon: widget.controller.isRefreshingDevices
                    ? const SizedBox.square(
                        dimension: 18,
                        child: CircularProgressIndicator(strokeWidth: 2),
                      )
                    : Icon(Icons.refresh_rounded, color: _textSecondary),
              ),
            ],
          ),
          const SizedBox(height: 14),
          _DeviceSurfaceSwitch(
            value: _device,
            onChanged: (value) => setState(() => _device = value),
          ),
          const SizedBox(height: 12),
          Expanded(
            child: _device == _DeviceTab.computer
                ? _buildComputer(context)
                : _buildAndroid(context),
          ),
        ],
      ),
    );
  }

  Widget _buildComputer(BuildContext context) {
    final controller = widget.controller;
    final provider = widget.deviceTarget ?? controller.computerProvider;
    final local = provider == 'local';
    final runtime = controller.computerRuntimeFor(widget.deviceTarget);
    final rawState = runtime['state']?.toString() ?? 'stopped';
    final localHeld = local && controller.localComputerDisplayConnected;
    final state =
        localHeld &&
            !const <String>{
              'ready',
              'agent_control',
              'user_control',
              'teaching',
              'starting',
            }.contains(rawState)
        ? 'ready'
        : rawState;
    final running =
        <String>{
          'ready',
          'agent_control',
          'user_control',
          'teaching',
        }.contains(state) ||
        localHeld;
    final starting = state == 'starting' || controller.isRunningDeviceAction;
    final teachStatus = controller.teachRuntime['status']?.toString() ?? 'idle';
    final hasOtherComputers =
        controller.computerDevices.any(_isComputerDevice) ||
        controller.daytonaSandbox.connected;
    final teaching = <String>{
      'recording',
      'synthesizing',
    }.contains(teachStatus);

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: <Widget>[
        _ComputerToolbar(
          provider: provider,
          // A phone has no "this computer" to pick; it is lent from its card
          // and chosen like any other device in the device list.
          showProviderPicker:
              widget.showProviderPicker &&
              !hasOtherComputers &&
              !controller.localComputerIsPhone,
          // A phone is lent from its own card below, not picked as a provider.
          localSupported:
              controller.localComputerSupported &&
              !controller.localComputerIsPhone,
          state: state,
          runtime: runtime,
          busy: controller.isRunningDeviceAction,
          onProviderChanged: controller.selectComputerProvider,
          onStart: local || running || starting
              ? null
              : () => controller.startComputerRuntime(
                  deviceTarget: widget.deviceTarget,
                ),
          onStop: !local && running
              ? () => controller.stopComputerRuntime(
                  deviceTarget: widget.deviceTarget,
                )
              : null,
          onInterrupt: state == 'agent_control'
              ? () => controller.interruptComputerAgentRuntime(
                  deviceTarget: widget.deviceTarget,
                )
              : null,
          onTeach: !local && provider != DaytonaSandbox.target && running && !teaching
              ? () => setState(
                  () => _teachComposerVisible = !_teachComposerVisible,
                )
              : null,
        ),
        if (widget.showProviderPicker &&
            !local &&
            controller.offerThisComputer) ...<Widget>[
          const SizedBox(height: 8),
          _ThisComputerOfferCard(controller: controller),
        ],
        if (widget.showProviderPicker &&
            controller.localComputerSupported &&
            !controller.localComputerIsPhone &&
            controller.localComputerConnected &&
            !controller.desktopFirstRunCardDismissed) ...<Widget>[
          const SizedBox(height: 8),
          _DesktopFirstRunCard(
            controller: controller,
            onReviewPermissions: () {
              setState(() => _showLocalPermissions = true);
              controller.dismissDesktopFirstRunCard();
            },
          ),
        ],
        if (widget.showProviderPicker && hasOtherComputers) ...<Widget>[
          const SizedBox(height: 8),
          _buildComputerBar(context),
        ] else if (widget.showProviderPicker) ...<Widget>[
          const SizedBox(height: 4),
          Wrap(spacing: 4, children: _computerAddActions(context)),
        ],
        // Only a client that runs the companion has permissions to show; the
        // web app can be pointed at "This computer" by another client. A
        // phone is lent from Settings › Computer, never from here.
        if (!controller.localComputerIsPhone &&
            controller.localComputerSupported &&
            (local || _showLocalPermissions)) ...<Widget>[
          const SizedBox(height: 8),
          _LocalComputerPermissionPanel(controller: controller),
        ],
        if (!local && (_teachComposerVisible || teaching)) ...<Widget>[
          const SizedBox(height: 8),
          _TeachBar(
            controller: _teachGoalController,
            status: teachStatus,
            runtime: controller.teachRuntime,
            enabled: running && !controller.isRunningDeviceAction,
            onGoalChanged: (_) => setState(() {}),
            onStart: () =>
                controller.startTeachRuntime(_teachGoalController.text),
            onStop: teachStatus == 'recording'
                ? controller.stopTeachRuntime
                : null,
            onCancel: teaching ? controller.cancelTeachRuntime : null,
            onClose: teaching
                ? null
                : () => setState(() => _teachComposerVisible = false),
          ),
        ],
        const SizedBox(height: 8),
        Expanded(
          child: _ComputerActivityGlow(
            active: state == 'agent_control',
            child: _buildDesktop(
              context,
              running: running,
              state: starting && !running ? 'starting' : state,
            ),
          ),
        ),
      ],
    );
  }

  List<Widget> _computerAddActions(BuildContext context) {
    final controller = widget.controller;
    final daytona = controller.daytonaSandbox;
    return <Widget>[
      TextButton.icon(
        onPressed: () => _openAddComputer(context, controller),
        icon: const Icon(Icons.add_rounded, size: 18),
        label: Text(appStrings.devicesAddComputer),
      ),
      if (daytona.available && !daytona.connected)
        TextButton.icon(
          onPressed: () => _openDaytona(context, controller),
          icon: const Icon(Icons.cloud_queue_rounded, size: 18),
          label: Text(appStrings.daytonaConnectTitle),
        ),
    ];
  }

  /// Cloud, a Daytona sandbox, desktops and command-line machines. Phones
  /// live in the Android tab.
  Widget _buildComputerBar(BuildContext context) {
    final controller = widget.controller;
    final daytona = controller.daytonaSandbox;
    return _DeviceBar(
      controller: controller,
      defaultLabel: appStrings.deviceBarDefaultComputer,
      includes: _isComputerDevice,
      targets: <_DeviceBarTarget>[
        _DeviceBarTarget(target: 'cloud', label: appStrings.devicesCloud),
        if (daytona.connected)
          _DeviceBarTarget(
            target: DaytonaSandbox.target,
            label: 'Daytona',
            // A connected sandbox counts as online: it starts on the next
            // command.
            online: daytona.state != 'error',
          ),
      ],
      leadingRows: <Widget>[
        if (daytona.connected)
          DaytonaSandboxRow(
            sandbox: daytona,
            busy: controller.isDaytonaBusy,
            readyColor: _success,
            pendingColor: _warning,
            onStop: controller.stopDaytona,
            onEdit: () => _openDaytona(context, controller),
            onRemove: (deleteSandbox) =>
                controller.disconnectDaytona(deleteSandbox: deleteSandbox),
          ),
      ],
      addActions: _computerAddActions(context),
    );
  }

  Widget _buildDesktop(
    BuildContext context, {
    required bool running,
    required String state,
  }) {
    final controller = widget.controller;
    final provider = widget.deviceTarget ?? controller.computerProvider;
    if (provider == 'local') {
      // Another of the user's devices is watched live; this client itself
      // needs no picture of its own screen.
      final viewed = _viewedCompanionDevice(controller, widget.deviceTarget);
      // A default phone is watched from the Android tab; this tab only
      // says where it went.
      if (viewed != null &&
          widget.deviceTarget == null &&
          !widget.computerOnly &&
          _isPhoneDevice(viewed)) {
        return _ComputerSurface(
          child: _ComputerEmptyState(
            icon: Icons.smartphone_rounded,
            title: appStrings.deviceBarDefaultIsPhone(viewed.label),
            message: appStrings.deviceBarDefaultIsPhoneDetail,
            action: FilledButton.tonalIcon(
              onPressed: () => setState(() {
                _androidPick = viewed.deviceId;
                _device = _DeviceTab.android;
              }),
              icon: const Icon(Icons.android_rounded),
              label: const Text('Android'),
            ),
          ),
        );
      }
      if (viewed != null &&
          viewed.deviceId != controller.localComputerDeviceId &&
          viewed.hasScreen) {
        return _CompanionLiveView(controller: controller, device: viewed);
      }
      if (controller.localComputerIsPhone &&
          viewed?.deviceId == controller.localComputerDeviceId) {
        return _ComputerSurface(
          child: _ComputerEmptyState(
            icon: Icons.smartphone_rounded,
            title: appStrings.phoneControlSelfTitle,
            message: appStrings.phoneControlSelfDetail,
          ),
        );
      }
      return _LocalComputerDesktop(
        controller: controller,
        running: running,
        state: state,
      );
    }
    if (provider == DaytonaSandbox.target) {
      return _ComputerEmptyState(
        icon: Icons.cloud_queue_rounded,
        title: appStrings.daytonaSandbox,
        message: '${controller.daytonaSandbox.statusLine}\n'
            '${appStrings.daytonaNoScreen}',
      );
    }
    final theme = Theme.of(context);
    final displayUrl = controller.computerDisplayUrl;
    final runtime = controller.computerRuntimeFor(widget.deviceTarget);
    final readiness = _jsonMap(runtime['readiness']);
    final firstSetup = _computerNeedsFirstDownload(readiness);
    final busy = state == 'starting' || controller.isRunningDeviceAction;
    final errorCode = runtime['errorCode']?.toString() ?? '';
    final desktop = _jsonMap(runtime['desktop']);
    final desktopDown = desktop['available'] == false;

    // The display surface stays hidden until the computer is up, so nobody watches
    // the guest's boot console instead of their desktop.
    if (displayUrl != null && running && !desktopDown) {
      return DecoratedBox(
        decoration: BoxDecoration(
          color: const Color(0xFF111111),
          border: Border.all(color: theme.colorScheme.outlineVariant),
          borderRadius: BorderRadius.circular(14),
        ),
        child: ComputerDisplay(
          key: ValueKey<String>(displayUrl),
          url: displayUrl,
        ),
      );
    }

    Widget content;
    if (desktopDown) {
      content = _ComputerEmptyState(
        icon: Icons.desktop_access_disabled_rounded,
        title: appStrings.theDesktopDidNotStart,
        message:
            desktop['error']?.toString().ifEmpty(
              appStrings.theLinuxGraphicalSessionIsNot,
            ) ??
            appStrings.theLinuxGraphicalSessionIsNot,
        action: FilledButton.icon(
          onPressed: controller.isRunningDeviceAction
              ? null
              : () => controller.startComputerRuntime(
                  deviceTarget: widget.deviceTarget,
                ),
          icon: Icon(Icons.refresh_rounded),
          label: Text(appStrings.repairDesktop),
        ),
      );
    } else if (running) {
      content = _ComputerEmptyState(
        icon: Icons.desktop_windows_rounded,
        title: appStrings.yourDesktopIsReady,
        message: appStrings.chromiumFilesTheTextEditorAnd,
        action: FilledButton.icon(
          onPressed: controller.isRunningDeviceAction
              ? null
              : () => controller.openComputerDisplayRuntime(
                  deviceTarget: widget.deviceTarget,
                ),
          icon: Icon(Icons.desktop_windows_rounded),
          label: Text(appStrings.viewDesktop),
        ),
      );
    } else if (busy) {
      content = _ComputerEmptyState(
        icon: Icons.cloud_sync_rounded,
        title: firstSetup
            ? appStrings.preparingYourComputer
            : appStrings.startingYourComputer,
        message: firstSetup
            ? appStrings.neoagentIsDownloadingAndPreparingTheSecure
            : appStrings.openingYourSavedDesktopNormalStarts,
        action: const SizedBox(width: 220, child: LinearProgressIndicator()),
      );
    } else if (state == 'capacity_wait') {
      content = _ComputerEmptyState(
        icon: Icons.hourglass_top_rounded,
        title: appStrings.allComputerSlotsAreBusy,
        message: appStrings.noCloudComputerSlotIsFree,
        action: FilledButton.icon(
          onPressed: () => controller.startComputerRuntime(
            deviceTarget: widget.deviceTarget,
          ),
          icon: Icon(Icons.refresh_rounded),
          label: Text(appStrings.tryAgain),
        ),
      );
    } else if (state == 'error') {
      final storageError = errorCode == 'COMPUTER_STORAGE_CAPACITY';
      final lastError = runtime['lastError']?.toString().trim() ?? '';
      content = _ComputerEmptyState(
        icon: storageError ? Icons.storage_rounded : Icons.cloud_off_rounded,
        title: storageError
            ? appStrings.moreFreeSpaceIsNeeded
            : appStrings.theComputerCouldNotStart,
        message: lastError.isNotEmpty
            ? lastError
            : storageError
            ? appStrings.freeSomeDiskSpaceOnTheNeoagent
            : appStrings.tryAgainIfThisKeepsHappening,
        action: FilledButton.icon(
          onPressed: () => controller.startComputerRuntime(
            deviceTarget: widget.deviceTarget,
          ),
          icon: Icon(Icons.refresh_rounded),
          label: Text(appStrings.tryAgain),
        ),
      );
    } else {
      content = _ComputerEmptyState(
        icon: Icons.computer_rounded,
        title: state == 'sleeping'
            ? appStrings.yourComputerIsAsleep
            : appStrings.yourLinuxComputer,
        message: appStrings.aPrivateDesktopWithChromiumFiles,
        action: FilledButton.icon(
          onPressed: () => controller.startComputerRuntime(
            deviceTarget: widget.deviceTarget,
          ),
          icon: Icon(Icons.play_arrow_rounded),
          label: Text(
            state == 'sleeping'
                ? appStrings.devicesWakeComputer
                : appStrings.startComputer,
          ),
        ),
      );
    }

    return ClipRRect(
      borderRadius: BorderRadius.circular(14),
      child: DecoratedBox(
        decoration: BoxDecoration(
          color: theme.colorScheme.surfaceContainerLowest,
          border: Border.all(color: theme.colorScheme.outlineVariant),
          borderRadius: BorderRadius.circular(14),
        ),
        child: content,
      ),
    );
  }

  /// The phone the Android tab shows: the one picked, else the default
  /// phone, else one that is online. Null shows the emulator.
  ComputerDeviceEntry? _viewedPhone() {
    final controller = widget.controller;
    final phones = controller.computerDevices.where(_isPhoneDevice);
    final pick = _androidPick;
    if (pick == _emulatorPick) return null;
    if (pick != null) {
      for (final phone in phones) {
        if (phone.deviceId == pick) return phone;
      }
    }
    for (final phone in phones) {
      if (_defaultTargetIsDevice(
        controller,
        controller.computerDefaultTarget,
        phone,
      )) {
        return phone;
      }
    }
    for (final phone in phones) {
      if (phone.online) return phone;
    }
    return null;
  }

  Widget _buildAndroid(BuildContext context) {
    final controller = widget.controller;
    final theme = Theme.of(context);
    final devices = _jsonMapList(
      controller.androidRuntime['devices'],
      fallbackToMapValues: true,
    );
    final online = devices.any(
      (device) => device['status']?.toString() == 'device',
    );
    final starting = !online && controller.androidRuntime['starting'] == true;
    final startupPhase =
        controller.androidRuntime['startupPhase']?.toString().trim() ?? '';
    final startError =
        controller.androidRuntime['lastStartError']?.toString().trim() ?? '';
    final busy = controller.isRunningDeviceAction;
    final phone = _viewedPhone();

    final emulatorRow = _DeviceBarRowShell(
      status: starting
          ? const SizedBox.square(
              dimension: 8,
              child: CircularProgressIndicator(strokeWidth: 1.5),
            )
          : _DeviceStatusDot(
              color: online
                  ? _success
                  : startError.isEmpty
                  ? theme.colorScheme.outline
                  : theme.colorScheme.error,
            ),
      icon: Icons.android_rounded,
      title: appStrings.deviceBarEmulator,
      subtitle: online
          ? appStrings.androidReady
          : starting
          ? startupPhase.ifEmpty(appStrings.startingAndroid2)
          : startError.ifEmpty(appStrings.androidStopped),
      selected: phone == null,
      onTap: () => setState(() => _androidPick = _emulatorPick),
      actions: <Widget>[
        if (online || starting)
          TextButton(
            onPressed: busy ? null : controller.stopAndroidRuntime,
            child: Text(online ? appStrings.stop : appStrings.cancel),
          )
        else
          TextButton(
            onPressed: busy
                ? null
                : () {
                    setState(() => _androidPick = _emulatorPick);
                    unawaited(controller.startAndroidRuntime());
                  },
            child: Text(appStrings.startAndroid),
          ),
      ],
    );

    final Widget body;
    if (phone != null) {
      body = phone.deviceId == controller.localComputerDeviceId
          ? _ComputerSurface(
              child: _ComputerEmptyState(
                icon: Icons.smartphone_rounded,
                title: appStrings.phoneControlSelfTitle,
                message: appStrings.phoneControlSelfDetail,
              ),
            )
          : _CompanionLiveView(controller: controller, device: phone);
    } else {
      body = _buildEmulator(
        context,
        online: online,
        starting: starting,
        startupPhase: startupPhase,
        startError: startError,
      );
    }

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: <Widget>[
        _DeviceBar(
          controller: controller,
          defaultLabel: appStrings.deviceBarDefaultPhone,
          includes: _isPhoneDevice,
          leadingRows: <Widget>[emulatorRow],
          extraCount: (online: online ? 1 : 0, total: 1),
          onSelectTarget: (target) {
            for (final d in controller.computerDevices) {
              if (d.target == target) {
                setState(() => _androidPick = d.deviceId);
              }
            }
            unawaited(controller.selectDefaultComputerTarget(target));
          },
          viewedDeviceId: phone?.deviceId,
          onViewDevice: (device) =>
              setState(() => _androidPick = device.deviceId),
          addActions: <Widget>[
            TextButton.icon(
              onPressed: () => _showAddPhone(context),
              icon: const Icon(Icons.add_rounded, size: 18),
              label: Text(appStrings.deviceBarAddPhone),
            ),
          ],
        ),
        const SizedBox(height: 8),
        Expanded(child: body),
      ],
    );
  }

  /// The managed Android emulator: open an app, watch and touch its screen.
  Widget _buildEmulator(
    BuildContext context, {
    required bool online,
    required bool starting,
    required String startupPhase,
    required String startError,
  }) {
    final controller = widget.controller;
    final busy = controller.isRunningDeviceAction;
    final ready = online && !busy;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: <Widget>[
        Row(
          children: <Widget>[
            Expanded(
              child: TextField(
                controller: _androidAppController,
                enabled: ready,
                decoration: InputDecoration(
                  labelText: appStrings.packageName,
                  hintText: _androidDefaultLaunchPackage,
                  prefixIcon: Icon(Icons.apps_rounded),
                ),
                onSubmitted: (_) => _openAndroidApp(),
              ),
            ),
            const SizedBox(width: 8),
            FilledButton(
              onPressed: ready ? _openAndroidApp : null,
              child: Text(appStrings.open),
            ),
            IconButton(
              tooltip: appStrings.refresh,
              onPressed: ready ? controller.screenshotAndroidRuntime : null,
              icon: const Icon(Icons.refresh_rounded),
            ),
          ],
        ),
        const SizedBox(height: 12),
        Expanded(
          child: Card(
            margin: EdgeInsets.zero,
            clipBehavior: Clip.antiAlias,
            color: online && !starting
                ? Colors.black
                : Theme.of(context).colorScheme.surfaceContainerLowest,
            child: starting
                ? _ComputerEmptyState(
                    icon: Icons.android_rounded,
                    title: appStrings.startingAndroid,
                    message: startupPhase.isEmpty
                        ? appStrings.theFirstStartDownloadsTheAndroidSdk
                        : startupPhase,
                    action: const SizedBox(
                      width: 220,
                      child: LinearProgressIndicator(),
                    ),
                  )
                : !online
                ? _ComputerEmptyState(
                    icon: Icons.android_rounded,
                    title: startError.isEmpty
                        ? appStrings.androidIsStopped
                        : appStrings.androidCouldNotStart,
                    message: startError.isEmpty
                        ? appStrings.startTheManagedAndroidEnvironmentWhenYou
                        : startError,
                    action: FilledButton.icon(
                      onPressed: busy ? null : controller.startAndroidRuntime,
                      icon: const Icon(Icons.play_arrow_rounded),
                      label: Text(appStrings.startAndroid),
                    ),
                  )
                : _AndroidSurface(
                    controller: controller,
                    screenshotPath: controller.androidScreenshotPath,
                  ),
          ),
        ),
        const SizedBox(height: 8),
        _AndroidKeyBar(
          enabled: ready,
          onKey: controller.pressAndroidKeyRuntime,
        ),
      ],
    );
  }

  Future<void> _openAndroidApp() async {
    final packageName = _androidAppController.text.trim().isEmpty
        ? _androidDefaultLaunchPackage
        : _androidAppController.text.trim();
    await widget.controller.openAndroidAppRuntime(packageName: packageName);
    await widget.controller.screenshotAndroidRuntime();
  }
}

/// Live Android frame with touch input. Keep the last decoded frame on screen
/// between polls so the surface does not flicker.
class _AndroidSurface extends StatefulWidget {
  const _AndroidSurface({
    required this.controller,
    required this.screenshotPath,
  });

  final NeoAgentController controller;
  final String? screenshotPath;

  @override
  State<_AndroidSurface> createState() => _AndroidSurfaceState();
}

class _AndroidSurfaceState extends State<_AndroidSurface> {
  Uint8List? _bytes;
  Size? _pixelSize;
  Object? _error;
  String? _loadedPath;
  Offset? _dragStart;
  Offset? _dragEnd;

  @override
  void initState() {
    super.initState();
    unawaited(_load());
  }

  @override
  void didUpdateWidget(covariant _AndroidSurface oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.screenshotPath != widget.screenshotPath) unawaited(_load());
  }

  Future<void> _load() async {
    final path = widget.screenshotPath;
    if (path == null || path.isEmpty || path == _loadedPath) return;
    try {
      final bytes = await widget.controller.fetchRuntimeAssetBytes(path);
      if (!mounted || widget.screenshotPath != path) return;
      setState(() {
        _bytes = bytes;
        _error = null;
        _loadedPath = path;
      });
      final image = await decodeImageFromList(bytes);
      if (!mounted) return;
      setState(
        () =>
            _pixelSize = Size(image.width.toDouble(), image.height.toDouble()),
      );
    } catch (error) {
      if (!mounted || widget.screenshotPath != path) return;
      // A failed poll keeps the last good frame; only report when nothing is shown.
      setState(() => _error = _bytes == null ? error : null);
    }
  }

  /// Maps a position inside the [BoxFit.contain] letterbox onto device pixels.
  Offset? _mapToDevice(Offset local, Size boxSize) {
    final pixelSize = _pixelSize;
    if (pixelSize == null || boxSize.isEmpty) return null;
    final imageAspect = pixelSize.width / pixelSize.height;
    final double renderWidth;
    final double renderHeight;
    if (boxSize.width / boxSize.height > imageAspect) {
      renderHeight = boxSize.height;
      renderWidth = renderHeight * imageAspect;
    } else {
      renderWidth = boxSize.width;
      renderHeight = renderWidth / imageAspect;
    }
    final offsetX = (boxSize.width - renderWidth) / 2;
    final offsetY = (boxSize.height - renderHeight) / 2;
    if (local.dx < offsetX ||
        local.dx > offsetX + renderWidth ||
        local.dy < offsetY ||
        local.dy > offsetY + renderHeight) {
      return null;
    }
    return Offset(
      ((local.dx - offsetX) / renderWidth) * pixelSize.width,
      ((local.dy - offsetY) / renderHeight) * pixelSize.height,
    );
  }

  @override
  Widget build(BuildContext context) {
    final bytes = _bytes;
    if (bytes == null) {
      if (_error != null) {
        return _ComputerEmptyState(
          icon: Icons.broken_image_outlined,
          title: appStrings.frameUnavailable,
          message: appStrings.refreshTheAndroidScreenToTry,
        );
      }
      return const Center(child: CircularProgressIndicator());
    }
    return LayoutBuilder(
      builder: (context, constraints) {
        final boxSize = Size(constraints.maxWidth, constraints.maxHeight);
        return Semantics(
          button: true,
          label: appStrings.androidScreenTapToTouchDrag,
          child: GestureDetector(
            onTapUp: (details) {
              final point = _mapToDevice(details.localPosition, boxSize);
              if (point == null) return;
              unawaited(
                widget.controller.tapAndroidRuntime(<String, dynamic>{
                  'x': point.dx.round(),
                  'y': point.dy.round(),
                }),
              );
            },
            onPanStart: (details) {
              _dragStart = details.localPosition;
              _dragEnd = details.localPosition;
            },
            onPanUpdate: (details) => _dragEnd = details.localPosition,
            onPanEnd: (_) {
              final start = _dragStart;
              final end = _dragEnd;
              _dragStart = null;
              _dragEnd = null;
              if (start == null || end == null) return;
              if ((start - end).distance < 12) return;
              final mappedStart = _mapToDevice(start, boxSize);
              final mappedEnd = _mapToDevice(end, boxSize);
              if (mappedStart == null || mappedEnd == null) return;
              unawaited(
                widget.controller.swipeAndroidRuntime(<String, dynamic>{
                  'x1': mappedStart.dx.round(),
                  'y1': mappedStart.dy.round(),
                  'x2': mappedEnd.dx.round(),
                  'y2': mappedEnd.dy.round(),
                  'durationMs': 280,
                }),
              );
            },
            child: Image.memory(
              bytes,
              fit: BoxFit.contain,
              width: double.infinity,
              height: double.infinity,
              gaplessPlayback: true,
            ),
          ),
        );
      },
    );
  }
}

class _AndroidKeyBar extends StatelessWidget {
  const _AndroidKeyBar({required this.enabled, required this.onKey});

  final bool enabled;
  final Future<void> Function(String key) onKey;

  // A getter, so the labels follow a language change.
  static List<({String key, IconData icon, String label})> get _keys =>
      <({String key, IconData icon, String label})>[
        (key: 'back', icon: Icons.arrow_back_rounded, label: appStrings.back),
        (key: 'home', icon: Icons.circle_outlined, label: appStrings.home),
        (
          key: 'app_switch',
          icon: Icons.crop_square_rounded,
          label: appStrings.recents,
        ),
      ];

  @override
  Widget build(BuildContext context) {
    return Row(
      mainAxisAlignment: MainAxisAlignment.center,
      children: _keys
          .map(
            (entry) => IconButton(
              tooltip: entry.label,
              onPressed: enabled ? () => unawaited(onKey(entry.key)) : null,
              icon: Icon(entry.icon),
            ),
          )
          .toList(growable: false),
    );
  }
}

class _DeviceSurfaceSwitch extends StatelessWidget {
  const _DeviceSurfaceSwitch({required this.value, required this.onChanged});

  final _DeviceTab value;
  final ValueChanged<_DeviceTab> onChanged;

  @override
  Widget build(BuildContext context) {
    return _PanelSurface(
      borderRadius: BorderRadius.circular(AppRadius.pill),
      fillColor: _bgSecondary.withValues(alpha: 0.78),
      padding: const EdgeInsets.all(4),
      child: Row(
        children: <Widget>[
          Expanded(
            child: _DeviceSurfacePill(
              selected: value == _DeviceTab.computer,
              icon: Icons.computer_rounded,
              label: appStrings.devicesTabComputer,
              onTap: () => onChanged(_DeviceTab.computer),
            ),
          ),
          Expanded(
            child: _DeviceSurfacePill(
              selected: value == _DeviceTab.android,
              icon: Icons.android_rounded,
              label: 'Android',
              onTap: () => onChanged(_DeviceTab.android),
            ),
          ),
        ],
      ),
    );
  }
}

class _DeviceSurfacePill extends StatelessWidget {
  const _DeviceSurfacePill({
    required this.selected,
    required this.icon,
    required this.label,
    required this.onTap,
  });

  final bool selected;
  final IconData icon;
  final String label;
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) {
    return Material(
      color: selected ? _accent : Colors.transparent,
      borderRadius: BorderRadius.circular(AppRadius.pill),
      child: InkWell(
        borderRadius: BorderRadius.circular(AppRadius.pill),
        onTap: onTap,
        child: Padding(
          padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 10),
          child: Row(
            mainAxisAlignment: MainAxisAlignment.center,
            children: <Widget>[
              Icon(
                icon,
                size: 17,
                color: selected ? _bgPrimary : _textSecondary,
              ),
              const SizedBox(width: 8),
              Text(
                label,
                style: TextStyle(
                  fontSize: 13.5,
                  fontWeight: FontWeight.w700,
                  color: selected ? _bgPrimary : _textSecondary,
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}

class _ComputerActivityGlow extends StatefulWidget {
  const _ComputerActivityGlow({required this.active, required this.child});

  final bool active;
  final Widget child;

  @override
  State<_ComputerActivityGlow> createState() => _ComputerActivityGlowState();
}

class _ComputerActivityGlowState extends State<_ComputerActivityGlow>
    with SingleTickerProviderStateMixin {
  late final AnimationController _controller;
  late final Animation<double> _pulse;

  @override
  void initState() {
    super.initState();
    _controller = AnimationController(
      vsync: this,
      duration: const Duration(milliseconds: 1400),
    );
    _pulse = CurvedAnimation(parent: _controller, curve: Curves.easeInOutCubic);
    if (widget.active) _controller.repeat(reverse: true);
  }

  @override
  void didUpdateWidget(covariant _ComputerActivityGlow oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (widget.active == oldWidget.active) return;
    if (widget.active) {
      _controller.repeat(reverse: true);
    } else {
      _controller.stop();
      _controller.value = 0;
    }
  }

  @override
  void dispose() {
    _controller.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return AnimatedBuilder(
      animation: _pulse,
      child: widget.child,
      builder: (context, child) {
        final strength = widget.active ? 0.45 + (_pulse.value * 0.55) : 0.0;
        return Container(
          key: widget.active
              ? const ValueKey<String>('computer-ai-activity-glow')
              : null,
          margin: const EdgeInsets.all(5),
          decoration: BoxDecoration(
            borderRadius: BorderRadius.circular(18),
            border: Border.all(
              color: const Color(0xFF7C5CFF).withValues(alpha: 0.28 * strength),
            ),
            boxShadow: <BoxShadow>[
              BoxShadow(
                color: const Color(
                  0xFF4F8CFF,
                ).withValues(alpha: 0.34 * strength),
                blurRadius: 16 + (14 * strength),
                spreadRadius: 1 + (2 * strength),
              ),
              BoxShadow(
                color: const Color(
                  0xFFB45CFF,
                ).withValues(alpha: 0.2 * strength),
                blurRadius: 28 + (18 * strength),
                spreadRadius: -2 + (2 * strength),
              ),
            ],
          ),
          child: child,
        );
      },
    );
  }
}

class _ComputerToolbar extends StatelessWidget {
  const _ComputerToolbar({
    required this.provider,
    required this.showProviderPicker,
    required this.localSupported,
    required this.state,
    required this.runtime,
    required this.busy,
    required this.onProviderChanged,
    required this.onStart,
    required this.onStop,
    required this.onInterrupt,
    required this.onTeach,
  });

  final String provider;
  final bool showProviderPicker;
  final bool localSupported;
  final String state;
  final Map<String, dynamic> runtime;
  final bool busy;
  final ValueChanged<String> onProviderChanged;
  final VoidCallback? onStart;
  final VoidCallback? onStop;
  final VoidCallback? onInterrupt;
  final VoidCallback? onTeach;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final status = _computerStatusPresentation(
      theme,
      provider: provider,
      state: state,
      runtime: runtime,
      busy: busy,
    );
    final statusView = Row(
      mainAxisSize: MainAxisSize.min,
      children: <Widget>[
        Container(
          width: 34,
          height: 34,
          decoration: BoxDecoration(
            color: status.color.withValues(alpha: 0.12),
            borderRadius: BorderRadius.circular(10),
          ),
          child: Icon(status.icon, size: 19, color: status.color),
        ),
        const SizedBox(width: 10),
        Flexible(
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.start,
            children: <Widget>[
              Text(status.title, style: theme.textTheme.titleSmall),
              Text(
                status.subtitle,
                maxLines: 1,
                overflow: TextOverflow.ellipsis,
                style: theme.textTheme.bodySmall?.copyWith(
                  color: theme.colorScheme.onSurfaceVariant,
                ),
              ),
            ],
          ),
        ),
      ],
    );
    final controls = Wrap(
      spacing: 6,
      runSpacing: 6,
      crossAxisAlignment: WrapCrossAlignment.center,
      children: <Widget>[
        if (showProviderPicker)
          _PanelSurface(
            borderRadius: BorderRadius.circular(AppRadius.pill),
            fillColor: _bgSecondary.withValues(alpha: 0.86),
            padding: const EdgeInsets.all(3),
            child: Row(
              mainAxisSize: MainAxisSize.min,
              children: <Widget>[
                _DeviceSurfacePill(
                  selected: provider == 'cloud',
                  icon: Icons.cloud_rounded,
                  label: appStrings.devicesCloud,
                  onTap: busy ? null : () => onProviderChanged('cloud'),
                ),
                Tooltip(
                  message: localSupported
                      ? appStrings.letNeoagentWorkOnThisComputer
                      : appStrings.availableInTheDesktopAppFor,
                  child: Opacity(
                    opacity: localSupported ? 1 : 0.45,
                    child: _DeviceSurfacePill(
                      selected: provider == 'local',
                      icon: Icons.laptop_rounded,
                      label: appStrings.thisDevice,
                      onTap: busy || !localSupported
                          ? null
                          : () => onProviderChanged('local'),
                    ),
                  ),
                ),
              ],
            ),
          ),
        if (onTeach != null)
          OutlinedButton.icon(
            key: const ValueKey<String>('computer-teach-toggle'),
            onPressed: busy ? null : onTeach,
            icon: Icon(Icons.school_outlined, size: 18),
            label: Text(appStrings.teach),
          ),
        if (onInterrupt != null)
          FilledButton.icon(
            key: const ValueKey<String>('computer-interrupt-ai'),
            onPressed: busy ? null : onInterrupt,
            style: FilledButton.styleFrom(
              backgroundColor: theme.colorScheme.error,
              foregroundColor: theme.colorScheme.onError,
            ),
            icon: Icon(Icons.front_hand_rounded, size: 18),
            label: Text(appStrings.interruptAi),
          ),
        if (busy)
          const Padding(
            padding: EdgeInsets.symmetric(horizontal: 10),
            child: SizedBox.square(
              dimension: 18,
              child: CircularProgressIndicator(strokeWidth: 2),
            ),
          ),
        if (onStart != null)
          FilledButton.icon(
            onPressed: busy ? null : onStart,
            icon: Icon(Icons.play_arrow_rounded, size: 18),
            label: Text(
              state == 'sleeping' ? appStrings.devicesWake : appStrings.start,
            ),
          ),
        if (onStop != null)
          IconButton(
            tooltip: appStrings.turnOffComputer,
            onPressed: busy ? null : onStop,
            icon: Icon(Icons.power_settings_new_rounded),
          ),
      ],
    );
    return Card(
      margin: EdgeInsets.zero,
      clipBehavior: Clip.antiAlias,
      child: Padding(
        padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 9),
        child: LayoutBuilder(
          builder: (context, constraints) {
            if (constraints.maxWidth < 760) {
              return Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: <Widget>[
                  statusView,
                  const SizedBox(height: 8),
                  Align(alignment: Alignment.centerLeft, child: controls),
                ],
              );
            }
            return Row(
              children: <Widget>[
                Expanded(child: statusView),
                const SizedBox(width: 12),
                controls,
              ],
            );
          },
        ),
      ),
    );
  }
}

({String title, String subtitle, IconData icon, Color color})
_computerStatusPresentation(
  ThemeData theme, {
  required String provider,
  required String state,
  required Map<String, dynamic> runtime,
  required bool busy,
}) {
  if (busy &&
      !const <String>{
        'ready',
        'agent_control',
        'user_control',
        'teaching',
      }.contains(state) &&
      state != 'starting') {
    return (
      title: appStrings.startingYourComputer,
      subtitle: appStrings.thisMayTakeAMoment,
      icon: Icons.cloud_sync_rounded,
      color: theme.colorScheme.primary,
    );
  }
  final local = provider == 'local';
  switch (state) {
    case 'starting':
      final readiness = _jsonMap(runtime['readiness']);
      final firstSetup = !local && _computerNeedsFirstDownload(readiness);
      return (
        title: firstSetup
            ? appStrings.preparingYourComputer
            : appStrings.startingYourComputer,
        subtitle: firstSetup
            ? appStrings.firstTimeSetupIsInProgress
            : appStrings.openingYourSavedDesktop,
        icon: Icons.cloud_sync_rounded,
        color: theme.colorScheme.primary,
      );
    case 'ready':
    case 'agent_control':
    case 'user_control':
      final desktop = _jsonMap(runtime['desktop']);
      final desktopDown = !local && desktop['available'] == false;
      if (desktopDown) {
        return (
          title: appStrings.desktopFailedToStart,
          subtitle:
              desktop['error']?.toString().ifEmpty(
                appStrings.theLinuxGraphicalSessionIsNot,
              ) ??
              appStrings.theLinuxGraphicalSessionIsNot,
          icon: Icons.desktop_access_disabled_rounded,
          color: theme.colorScheme.error,
        );
      }
      if (state == 'agent_control') {
        return (
          title: appStrings.neoagentIsWorking,
          subtitle: appStrings.youCanFollowAlongOnThe,
          icon: Icons.auto_awesome_rounded,
          color: theme.colorScheme.primary,
        );
      }
      if (state == 'user_control') {
        return (
          title: appStrings.youAreInControl,
          subtitle: appStrings.neoagentIsWaitingWhileYouUse,
          icon: Icons.touch_app_rounded,
          color: Colors.green,
        );
      }
      return (
        title: local
            ? appStrings.devicesThisDeviceReady
            : appStrings.yourComputerIsReady,
        subtitle: local
            ? appStrings.neoagentCanUseTheAccessYouAllow
            : appStrings.everythingIsAvailableFromTheDesktop,
        icon: Icons.check_circle_rounded,
        color: Colors.green,
      );
    case 'teaching':
      return (
        title: appStrings.teachingInProgress,
        subtitle: appStrings.completeTheWorkflowOnTheDesktop,
        icon: Icons.fiber_manual_record_rounded,
        color: Colors.red,
      );
    case 'sleeping':
      return (
        title: appStrings.yourComputerIsAsleep,
        subtitle: appStrings.yourAppsAndFilesAreSaved,
        icon: Icons.bedtime_rounded,
        color: Colors.amber,
      );
    case 'capacity_wait':
      return (
        title: appStrings.allComputerSlotsAreBusy,
        subtitle: appStrings.tryAgainInAMoment,
        icon: Icons.hourglass_top_rounded,
        color: Colors.amber,
      );
    case 'error':
      final storage = runtime['errorCode'] == 'COMPUTER_STORAGE_CAPACITY';
      return (
        title: storage
            ? appStrings.moreFreeSpaceIsNeeded
            : appStrings.couldNotStart,
        subtitle: storage
            ? appStrings.freeSomeHostStorageAndTryAgain
            : appStrings.tryAgainOrRunNeoagentDoctor,
        icon: storage ? Icons.storage_rounded : Icons.error_outline_rounded,
        color: theme.colorScheme.error,
      );
    default:
      return (
        title: local
            ? appStrings.devicesThisDevicePaused
            : appStrings.yourComputerIsOff,
        subtitle: local
            ? appStrings.startWhenYouWantNeoagentToHelp
            : appStrings.yourAppsAndFilesRemainSaved,
        icon: local ? Icons.laptop_rounded : Icons.computer_rounded,
        color: theme.colorScheme.onSurfaceVariant,
      );
  }
}

class _LocalComputerPermissionPanel extends StatelessWidget {
  const _LocalComputerPermissionPanel({required this.controller});

  final NeoAgentController controller;

  // A getter, so the labels follow a language change.
  static Map<String, ({IconData icon, String label, String detail})>
  get _definitions => <String, ({IconData icon, String label, String detail})>{
    'screen': (
      icon: Icons.visibility_rounded,
      label: appStrings.screen,
      detail: appStrings.letNeoagentUnderstandWhatIsVisible,
    ),
    'input': (
      icon: Icons.touch_app_rounded,
      label: appStrings.mouseKeyboard,
      detail: appStrings.letNeoagentClickTypeAndMove,
    ),
    'files': (
      icon: Icons.folder_open_rounded,
      label: appStrings.workspaceFiles,
      detail: appStrings.readAndEditFilesInsideYour,
    ),
    'shell': (
      icon: Icons.terminal_rounded,
      label: appStrings.commandsApps,
      detail: appStrings.runTerminalCommandsAndOpenApps,
    ),
  };

  /// The macOS permission behind each in-app capability. On macOS the shared
  /// notice explains a missing one and repairs a switch left over from a
  /// previous build; elsewhere the gap text below says what to allow.
  static const Map<String, NeoSystemGrant> _macSystemGrants =
      <String, NeoSystemGrant>{
        'screen': NeoSystemGrant.screenRecording,
        'input': NeoSystemGrant.accessibility,
      };

  /// OS-level grants the app permission depends on but cannot give itself.
  /// macOS applies a Screen Recording grant only after the app reopens, so
  /// the hint says so instead of leaving the user re-granting in a loop.
  List<String> _systemPermissionGaps(NeoAgentController controller) {
    final granted = controller.localComputerPermissions;
    final system = _jsonMap(controller.localComputerStatus['permissions']);
    final gaps = <String>[];
    if (granted.contains('screen') && system['screenCapture'] == 'required') {
      gaps.add(appStrings.macosScreenRecordingIsNotGranted);
    }
    if (granted.contains('input') && system['inputControl'] == 'required') {
      gaps.add(appStrings.macosAccessibilityIsNotGrantedTo);
    }
    return gaps;
  }

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final pending = controller.localComputerPendingPermission;
    final permissions = controller.localComputerPermissions;
    final systemGaps = _systemPermissionGaps(controller);
    final permissionControls = Wrap(
      spacing: 8,
      runSpacing: 8,
      children: _definitions.entries
          .map((entry) {
            final granted = permissions.contains(entry.key);
            return FilterChip(
              avatar: Icon(entry.value.icon, size: 18),
              label: Text(entry.value.label),
              tooltip: entry.value.detail,
              selected: granted,
              onSelected: (selected) => selected
                  ? controller.grantLocalComputerPermission(
                      entry.key,
                      remember: true,
                    )
                  : controller.revokeLocalComputerPermission(entry.key),
            );
          })
          .toList(growable: false),
    );
    if (pending != null && _definitions.containsKey(pending)) {
      final request = _definitions[pending]!;
      return Card(
        margin: EdgeInsets.zero,
        color: theme.colorScheme.tertiaryContainer,
        child: Padding(
          padding: const EdgeInsets.all(12),
          child: Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: <Widget>[
              Icon(request.icon, color: theme.colorScheme.onTertiaryContainer),
              const SizedBox(width: 10),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: <Widget>[
                    Text(
                      appStrings.arg1AccessNeeded(request.label),
                      style: theme.textTheme.titleSmall,
                    ),
                    const SizedBox(height: 2),
                    Text(request.detail, style: theme.textTheme.bodySmall),
                    const SizedBox(height: 10),
                    Wrap(
                      spacing: 8,
                      runSpacing: 8,
                      children: <Widget>[
                        FilledButton(
                          onPressed: () =>
                              controller.grantLocalComputerPermission(
                                pending,
                                remember: false,
                              ),
                          child: Text(appStrings.allowOnce),
                        ),
                        FilledButton.tonal(
                          onPressed: () =>
                              controller.grantLocalComputerPermission(
                                pending,
                                remember: true,
                              ),
                          child: Text(appStrings.alwaysAllow),
                        ),
                        TextButton(
                          onPressed: () =>
                              controller.denyLocalComputerPermission(pending),
                          child: Text(appStrings.notNow),
                        ),
                      ],
                    ),
                  ],
                ),
              ),
            ],
          ),
        ),
      );
    }
    return Card(
      margin: EdgeInsets.zero,
      clipBehavior: Clip.antiAlias,
      child: ExpansionTile(
        dense: true,
        leading: Icon(
          controller.localComputerConnected
              ? Icons.shield_outlined
              : Icons.link_off_rounded,
        ),
        title: Text(appStrings.accessPermissions),
        subtitle: Text(
          controller.localComputerConnecting
              ? appStrings.connecting
              : systemGaps.isNotEmpty
              ? appStrings.systemPermissionMissing
              : controller.localComputerConnected
              ? appStrings.arg1Of4Allowed(permissions.length)
              : appStrings.reconnectingThisDevice,
          style: systemGaps.isNotEmpty
              ? TextStyle(color: theme.colorScheme.error)
              : null,
        ),
        childrenPadding: const EdgeInsets.fromLTRB(12, 0, 12, 10),
        children: <Widget>[
          Align(alignment: Alignment.centerLeft, child: permissionControls),
          if (NeoSystemGrants.isSupported)
            ...<Widget>[
              for (final entry in _macSystemGrants.entries)
                if (permissions.contains(entry.key))
                  Padding(
                    padding: const EdgeInsets.only(top: 8),
                    child: Align(
                      alignment: Alignment.centerLeft,
                      child: NeoSystemGrantNotice(
                        grant: entry.value,
                        appName: 'NeoAgent',
                        onStatusChanged: (_) =>
                            controller.refreshLocalComputerStatus(),
                      ),
                    ),
                  ),
            ]
          else
            for (final gap in systemGaps) ...<Widget>[
              const SizedBox(height: 8),
              Align(
                alignment: Alignment.centerLeft,
                child: Text(
                  gap,
                  style: theme.textTheme.bodySmall?.copyWith(
                    color: theme.colorScheme.error,
                    height: 1.4,
                  ),
                ),
              ),
            ],
          if (controller.localComputerError?.isNotEmpty == true) ...<Widget>[
            const SizedBox(height: 8),
            Align(
              alignment: Alignment.centerLeft,
              child: Text(
                controller.localComputerError!,
                style: TextStyle(color: theme.colorScheme.error),
              ),
            ),
          ],
          // The macOS notice brings its own way into System Settings.
          if ((permissions.contains('screen') ||
                  permissions.contains('input')) &&
              !(NeoSystemGrants.isSupported && systemGaps.isNotEmpty))
            Align(
              alignment: Alignment.centerLeft,
              child: TextButton.icon(
                onPressed: () => controller.openLocalComputerSystemPermission(
                  permissions.contains('screen') ? 'screen' : 'input',
                ),
                icon: Icon(Icons.settings_rounded),
                label: Text(appStrings.systemPrivacySettings),
              ),
            ),
          if (controller.desktopBackground.supported)
            SwitchListTile(
              contentPadding: EdgeInsets.zero,
              dense: true,
              secondary: const Icon(Icons.nightlight_outlined),
              title: Text(appStrings.desktopRunInBackground),
              subtitle: Text(appStrings.desktopRunInBackgroundDescription),
              value: controller.desktopRunsInBackground,
              onChanged: controller.setDesktopRunsInBackground,
            ),
        ],
      ),
    );
  }
}

class _LocalComputerDesktop extends StatefulWidget {
  const _LocalComputerDesktop({
    required this.controller,
    required this.running,
    required this.state,
  });

  final NeoAgentController controller;
  final bool running;
  final String state;

  @override
  State<_LocalComputerDesktop> createState() => _LocalComputerDesktopState();
}

class _LocalComputerDesktopState extends State<_LocalComputerDesktop> {
  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (!mounted) return;
      unawaited(widget.controller.ensureLocalDeviceConnected());
    });
  }

  @override
  Widget build(BuildContext context) {
    final controller = widget.controller;
    final running = widget.running;
    final connecting =
        widget.state == 'starting' || controller.localComputerConnecting;
    if (!running) {
      return _ComputerSurface(
        child: _ComputerEmptyState(
          icon: connecting ? Icons.sync_rounded : Icons.laptop_rounded,
          title: connecting
              ? appStrings.connectingThisDevice
              : appStrings.keepingThisDeviceConnected,
          message: connecting
              ? appStrings.theSecureLocalConnectionIsBeingEstablished
              : appStrings.neoagentUsesThisComputerAutomaticallyAnd,
          action: const SizedBox(width: 220, child: LinearProgressIndicator()),
        ),
      );
    }
    final permissions = controller.localComputerPermissions;
    return _ComputerSurface(
      child: _ComputerEmptyState(
        icon: Icons.desktop_windows_rounded,
        title: appStrings.thisDesktopIsConnected,
        message:
            appStrings.keepUsingYourAppsNormallyNeoagent +
            appStrings.arg1Of4PermissionsAllowedFiles(permissions.length),
      ),
    );
  }
}

class _ComputerSurface extends StatelessWidget {
  const _ComputerSurface({required this.child});

  final Widget child;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    return ClipRRect(
      borderRadius: BorderRadius.circular(14),
      child: DecoratedBox(
        decoration: BoxDecoration(
          color: theme.colorScheme.surfaceContainerLowest,
          border: Border.all(color: theme.colorScheme.outlineVariant),
          borderRadius: BorderRadius.circular(14),
        ),
        child: child,
      ),
    );
  }
}

class _TeachBar extends StatelessWidget {
  const _TeachBar({
    required this.controller,
    required this.status,
    required this.runtime,
    required this.enabled,
    required this.onGoalChanged,
    required this.onStart,
    required this.onStop,
    required this.onCancel,
    this.onClose,
  });

  final TextEditingController controller;
  final String status;
  final Map<String, dynamic> runtime;
  final bool enabled;
  final ValueChanged<String> onGoalChanged;
  final VoidCallback onStart;
  final VoidCallback? onStop;
  final VoidCallback? onCancel;
  final VoidCallback? onClose;

  @override
  Widget build(BuildContext context) {
    final active = status == 'recording' || status == 'synthesizing';
    final goal = runtime['goal']?.toString() ?? '';
    final startedAt = DateTime.tryParse(runtime['startedAt']?.toString() ?? '');
    final elapsed = startedAt == null
        ? Duration.zero
        : DateTime.now().difference(startedAt.toLocal());
    final elapsedLabel = elapsed.isNegative
        ? '0:00'
        : '${elapsed.inMinutes}:${(elapsed.inSeconds % 60).toString().padLeft(2, '0')}';
    return Card(
      margin: EdgeInsets.zero,
      child: Padding(
        padding: const EdgeInsets.all(12),
        child: active
            ? Row(
                children: <Widget>[
                  Icon(
                    status == 'recording'
                        ? Icons.fiber_manual_record
                        : Icons.auto_awesome,
                    color: status == 'recording' ? Colors.red : Colors.orange,
                  ),
                  const SizedBox(width: 10),
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: <Widget>[
                        Text(
                          status == 'recording'
                              ? appStrings.recordingYourDemonstration
                              : appStrings.creatingYourSkill,
                          style: Theme.of(context).textTheme.titleSmall,
                        ),
                        if (goal.isNotEmpty)
                          Text(
                            goal,
                            maxLines: 1,
                            overflow: TextOverflow.ellipsis,
                          ),
                        Text(
                          status == 'recording'
                              ? appStrings.arg1WorkThroughTheTaskAsYou(
                                  elapsedLabel,
                                )
                              : appStrings
                                    .neoagentIsTurningYourDemonstrationInto,
                          style: Theme.of(context).textTheme.bodySmall,
                        ),
                      ],
                    ),
                  ),
                  if (onStop != null)
                    FilledButton.icon(
                      onPressed: onStop,
                      icon: Icon(Icons.stop_rounded),
                      label: Text(appStrings.finish),
                    ),
                  if (onCancel != null)
                    TextButton(
                      onPressed: onCancel,
                      child: Text(appStrings.cancel),
                    ),
                ],
              )
            : Row(
                children: <Widget>[
                  Icon(Icons.school_rounded),
                  const SizedBox(width: 10),
                  Expanded(
                    child: TextField(
                      controller: controller,
                      enabled: enabled,
                      maxLength: 1000,
                      buildCounter:
                          (
                            _, {
                            required currentLength,
                            required isFocused,
                            maxLength,
                          }) => null,
                      decoration: InputDecoration(
                        labelText: appStrings.whatShouldNeoagentLearn,
                        hintText:
                            appStrings.describeTheOutcomeThenDemonstrateIt,
                        isDense: true,
                      ),
                      onChanged: onGoalChanged,
                      onSubmitted: (_) =>
                          enabled && controller.text.trim().isNotEmpty
                          ? onStart()
                          : null,
                    ),
                  ),
                  const SizedBox(width: 10),
                  FilledButton.icon(
                    key: const ValueKey<String>('computer-teach-start'),
                    onPressed: enabled && controller.text.trim().isNotEmpty
                        ? onStart
                        : null,
                    icon: Icon(Icons.fiber_manual_record_rounded),
                    label: Text(appStrings.teach),
                  ),
                  if (onClose != null)
                    IconButton(
                      tooltip: appStrings.closeTeachMode,
                      onPressed: onClose,
                      icon: Icon(Icons.close_rounded),
                    ),
                ],
              ),
      ),
    );
  }
}

class _ComputerEmptyState extends StatelessWidget {
  const _ComputerEmptyState({
    required this.icon,
    required this.title,
    required this.message,
    this.action,
  });

  final IconData icon;
  final String title;
  final String message;
  final Widget? action;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    // Scrollable so the block never overflows in a short viewport — a phone in
    // landscape, or a section that carries a chip row above the content.
    return Center(
      child: SingleChildScrollView(
        child: ConstrainedBox(
          constraints: const BoxConstraints(maxWidth: 460),
          child: Padding(
            padding: const EdgeInsets.all(24),
            child: Column(
              mainAxisSize: MainAxisSize.min,
              children: <Widget>[
                Icon(icon, size: 42, color: theme.colorScheme.onSurfaceVariant),
                const SizedBox(height: 12),
                Text(
                  title,
                  style: theme.textTheme.titleMedium,
                  textAlign: TextAlign.center,
                ),
                const SizedBox(height: 6),
                Text(
                  message,
                  style: theme.textTheme.bodyMedium?.copyWith(
                    color: theme.colorScheme.onSurfaceVariant,
                  ),
                  textAlign: TextAlign.center,
                ),
                if (action != null) ...<Widget>[
                  const SizedBox(height: 16),
                  action!,
                ],
              ],
            ),
          ),
        ),
      ),
    );
  }
}

/// The first start downloads what is missing: the guest image, and QEMU
/// itself on a server installed without it.
bool _computerNeedsFirstDownload(Map<String, dynamic> readiness) =>
    readiness['imageReady'] == false ||
    readiness['qemuDownloadsOnStart'] == true;

/// Shown when the server runs on this computer but the agent still works on
/// another one: lending this computer is one step.
class _ThisComputerOfferCard extends StatelessWidget {
  const _ThisComputerOfferCard({required this.controller});

  final NeoAgentController controller;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    return Container(
      padding: const EdgeInsets.all(14),
      decoration: BoxDecoration(
        color: _accent.withValues(alpha: 0.08),
        borderRadius: BorderRadius.circular(14),
        border: Border.all(color: _accent.withValues(alpha: 0.28)),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: <Widget>[
          Row(
            children: <Widget>[
              Icon(Icons.computer_rounded, size: 18, color: _accent),
              const SizedBox(width: 8),
              Expanded(
                child: Text(
                  appStrings.devicesUseThisComputerTitle,
                  style: theme.textTheme.titleSmall?.copyWith(
                    fontWeight: FontWeight.w700,
                  ),
                ),
              ),
            ],
          ),
          const SizedBox(height: 6),
          Text(
            appStrings.devicesUseThisComputerDetail,
            style: theme.textTheme.bodySmall?.copyWith(
              color: theme.colorScheme.onSurfaceVariant,
              height: 1.4,
            ),
          ),
          const SizedBox(height: 10),
          Wrap(
            spacing: 8,
            runSpacing: 6,
            children: <Widget>[
              FilledButton.icon(
                onPressed: controller.isRunningDeviceAction
                    ? null
                    : controller.useThisComputer,
                icon: const Icon(Icons.check_rounded, size: 16),
                label: Text(appStrings.devicesUseThisComputer),
              ),
              TextButton(
                onPressed: controller.dismissThisComputerOffer,
                child: Text(appStrings.notNow),
              ),
            ],
          ),
        ],
      ),
    );
  }
}

class _DesktopFirstRunCard extends StatelessWidget {
  const _DesktopFirstRunCard({
    required this.controller,
    required this.onReviewPermissions,
  });

  final NeoAgentController controller;
  final VoidCallback onReviewPermissions;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    return Container(
      padding: const EdgeInsets.all(14),
      decoration: BoxDecoration(
        color: _info.withValues(alpha: 0.08),
        borderRadius: BorderRadius.circular(14),
        border: Border.all(color: _info.withValues(alpha: 0.28)),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: <Widget>[
          Row(
            children: <Widget>[
              Icon(Icons.laptop_mac_outlined, size: 18, color: _info),
              const SizedBox(width: 8),
              Expanded(
                child: Text(
                  appStrings.devicesFirstRunTitle,
                  style: theme.textTheme.titleSmall?.copyWith(
                    fontWeight: FontWeight.w700,
                  ),
                ),
              ),
              IconButton(
                icon: const Icon(Icons.close, size: 16),
                tooltip: appStrings.dismiss,
                visualDensity: VisualDensity.compact,
                onPressed: controller.dismissDesktopFirstRunCard,
              ),
            ],
          ),
          const SizedBox(height: 6),
          Text(
            appStrings.devicesFirstRunDetail,
            style: theme.textTheme.bodySmall?.copyWith(
              color: theme.colorScheme.onSurfaceVariant,
            ),
          ),
          const SizedBox(height: 10),
          Wrap(
            spacing: 8,
            runSpacing: 6,
            children: <Widget>[
              if (controller.desktopBackground.supported &&
                  !controller.desktopRunsInBackground)
                FilledButton.tonalIcon(
                  onPressed: () =>
                      controller.setDesktopRunsInBackground(true),
                  icon: const Icon(Icons.nightlight_outlined, size: 15),
                  label: Text(appStrings.desktopKeepAvailable),
                ),
              OutlinedButton.icon(
                onPressed: onReviewPermissions,
                icon: const Icon(Icons.shield_outlined, size: 15),
                label: Text(appStrings.devicesReviewPermissions),
              ),
              TextButton(
                onPressed: controller.dismissDesktopFirstRunCard,
                child: Text(appStrings.devicesGotIt),
              ),
            ],
          ),
        ],
      ),
    );
  }
}

Future<void> _openAddComputer(
  BuildContext context,
  NeoAgentController controller,
) {
  return AddComputerSheet.show(
    context,
    start: controller.startComputerPairing,
    status: controller.computerPairingStatus,
    onConnected: controller.refreshComputerDevices,
  );
}

Future<void> _openDaytona(
  BuildContext context,
  NeoAgentController controller,
) {
  return DaytonaConnectSheet.show(
    context,
    current: controller.daytonaSandbox,
    test: controller.testDaytona,
    connect: controller.connectDaytona,
  );
}
