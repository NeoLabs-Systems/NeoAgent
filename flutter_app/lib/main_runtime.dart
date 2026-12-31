part of 'main.dart';

class NeoAgentApp extends StatefulWidget {
  const NeoAgentApp({
    super.key,
    this.mode = NeoAgentAppMode.standard,
    this.desktopBackground,
  });

  final NeoAgentAppMode mode;
  final DesktopBackground? desktopBackground;

  @override
  State<NeoAgentApp> createState() => _NeoAgentAppState();
}

class _NeoAgentAppState extends State<NeoAgentApp>
    with WindowListener, TrayListener, WidgetsBindingObserver {
  late final NeoAgentController _controller;
  late final NeoWebUpdateMonitor _webUpdateMonitor;
  final AppLaunchBridge _appLaunchBridge = AppLaunchBridge();
  StreamSubscription<AppLaunchRequest>? _appLaunchSubscription;
  HomeWidgetSync? _homeWidgetSync;
  GlobalKey<NavigatorState> _navigatorKey = GlobalKey<NavigatorState>();
  String? _navigatorScopeSignature;
  Brightness? _paintedBrightness;
  Menu? _trayMenu;
  HotKey? _assistantHotKey;
  Timer? _assistantHotKeyHoldTimer;
  bool _desktopShellInitialized = false;
  bool _handlingDesktopClose = false;
  bool _desktopAssistantPopupWindowMode = false;
  bool _assistantHotKeyPressed = false;
  bool _assistantHotKeyHandledAsHold = false;
  bool _assistantPttActive = false;
  bool _desktopAssistantReturnToHidden = false;
  Rect? _desktopNormalWindowBounds;

  static const Size _desktopAssistantPopupWindowSize = Size(460, 112);
  static const Duration _desktopAssistantHoldThreshold = Duration(
    milliseconds: 220,
  );

  @override
  void initState() {
    super.initState();
    final backendClient = BackendClient();
    _controller = NeoAgentController(
      appMode: widget.mode,
      backendClient: backendClient,
      healthBridge: HealthBridge(),
      desktopBackground: widget.desktopBackground,
    )..bootstrap();
    _webUpdateMonitor = NeoWebUpdateMonitor(
      buildId: const String.fromEnvironment('NEOAGENT_WEB_BUILD_ID'),
    )..start();
    _controller.addListener(_handleControllerChanged);
    WidgetsBinding.instance.addObserver(this);
    _appLaunchSubscription = _appLaunchBridge.launchRequests.listen(
      _handleAppLaunchRequest,
    );
    if (HomeWidgetBridge.isSupported) {
      _homeWidgetSync = HomeWidgetSync(
        source: _controller,
        mood: () => _controller._mascotReading,
        session: () => (
          backendUrl: _controller.backendUrl,
          cookie: _controller.isAuthenticated
              ? _controller.sessionCookie ?? ''
              : '',
          agentId: _controller.selectedAgentId ?? '',
        ),
      );
    }
    if (_supportsDesktopShell) {
      _controller.appUpdater.quit = _quitDesktopShell;
      unawaited(_initializeDesktopShell());
    }
  }

  @override
  void dispose() {
    _appLaunchSubscription?.cancel();
    _homeWidgetSync?.dispose();
    WidgetsBinding.instance.removeObserver(this);
    _controller.removeListener(_handleControllerChanged);
    if (_supportsDesktopShell) {
      trayManager.removeListener(this);
      windowManager.removeListener(this);
      _assistantHotKeyHoldTimer?.cancel();
      if (_assistantHotKey != null) {
        unawaited(hotKeyManager.unregister(_assistantHotKey!));
      }
      unawaited(trayManager.destroy());
    }
    _webUpdateMonitor.dispose();
    _controller.dispose();
    super.dispose();
  }

  @override
  void didChangeAppLifecycleState(AppLifecycleState state) {
    if (state == AppLifecycleState.resumed) {
      unawaited(_controller.handleAppResumed());
    }
  }

  void _handleControllerChanged() {
    if (!_supportsDesktopShell) {
      return;
    }
    unawaited(_syncDesktopShell());
  }

  void _handleAppLaunchRequest(AppLaunchRequest request) {
    final action = request.action;
    if (action == AppLaunchBridge.startCallAction) {
      _controller.requestVoiceCall();
      return;
    }
    if (action == AppLaunchBridge.pairAction) {
      final link = parsePairingLink(request.text ?? '');
      if (link != null) unawaited(_controller.pairWithLink(link));
      return;
    }
    if (action == AppLaunchBridge.shareToChatAction) {
      _controller.queueSharedChatPayload(
        text: request.text,
        subject: request.subject,
        files: request.files,
      );
    }
  }

  Future<void> _initializeDesktopShell() async {
    if (_desktopShellInitialized) {
      return;
    }
    var windowListenerAdded = false;
    var trayListenerAdded = false;
    try {
      windowManager.addListener(this);
      windowListenerAdded = true;
      trayManager.addListener(this);
      trayListenerAdded = true;
      await windowManager.setPreventClose(true);
      await windowManager.setTitle('NeoAgent');
      if (defaultTargetPlatform == TargetPlatform.windows) {
        await windowManager.setIcon(_desktopWindowIconAsset);
      }
      await trayManager.setIcon(
        _desktopTrayIconAsset,
        isTemplate: defaultTargetPlatform == TargetPlatform.macOS,
      );
      // tray_manager has no setToolTip on Linux.
      if (defaultTargetPlatform != TargetPlatform.linux) {
        await trayManager.setToolTip('NeoAgent');
      }
      await _syncTrayMenu();
      await _syncAssistantHotkey();
      _desktopShellInitialized = true;
    } catch (error, stackTrace) {
      _desktopShellInitialized = false;
      if (trayListenerAdded) {
        trayManager.removeListener(this);
      }
      if (windowListenerAdded) {
        windowManager.removeListener(this);
      }
      AppDiagnostics.log(
        'desktop.shell',
        'initialize.failed',
        error: error,
        stackTrace: stackTrace,
      );
    }
  }

  Future<void> _syncDesktopShell() async {
    if (!_desktopShellInitialized) {
      return;
    }
    await _syncTrayMenu();
    await _syncAssistantHotkey();
  }

  String _lastTraySignature = '';

  Future<void> _syncTrayMenu() async {
    final agentActive = _controller.isAgentControllingThisDevice;
    final paused = _controller.localComputerPaused;
    final connected = _controller.localComputerConnected;
    final supported = _controller.localComputerSupported;
    final startsAtLogin = _controller.desktopStartsAtLogin;
    final signature =
        '$agentActive|$paused|$connected|$supported|$startsAtLogin|${appStrings.openVoiceAssistant}|${appStrings.quit}';
    if (signature == _lastTraySignature) {
      return;
    }
    _lastTraySignature = signature;
    final statusItem = agentActive
        ? MenuItem(
            key: 'stop_agent_control',
            label: appStrings.trayAgentUsingComputerStop,
          )
        : MenuItem(
            key: 'status_line',
            label: paused
                ? appStrings.paused
                : (connected
                    ? appStrings.trayConnectedAgentCanUse
                    : appStrings.reconnectingCall),
            disabled: true,
          );
    _trayMenu = Menu(
      items: <MenuItem>[
        statusItem,
        if (supported)
          MenuItem(
            key: 'toggle_pause_control',
            label: paused
                ? appStrings.trayResumeAgentControl
                : appStrings.trayPauseAgentControl,
          ),
        MenuItem.separator(),
        MenuItem(key: 'open', label: appStrings.open),
        MenuItem(
          key: 'open_voice_assistant',
          label: appStrings.openVoiceAssistant,
        ),
        MenuItem.separator(),
        if (_controller.desktopBackground.supported)
          MenuItem.checkbox(
            key: 'start_at_login',
            label: appStrings.desktopStartAtLogin,
            checked: startsAtLogin,
          ),
        MenuItem(key: 'quit', label: appStrings.quit),
      ],
    );
    await trayManager.setContextMenu(_trayMenu!);
    if (defaultTargetPlatform != TargetPlatform.linux) {
      try {
        await trayManager.setToolTip(
          agentActive
              ? 'NeoAgent — Agent is using this computer'
              : (paused ? 'NeoAgent — Paused' : 'NeoAgent'),
        );
      } catch (_) {}
    }
  }

  Future<void> _syncAssistantHotkey() async {
    final shouldRegister = _controller.desktopAssistantHotkeyEnabled;
    if (!shouldRegister) {
      if (_assistantHotKey != null) {
        await hotKeyManager.unregister(_assistantHotKey!);
        _assistantHotKey = null;
      }
      return;
    }

    final hotKey = HotKey(
      key: LogicalKeyboardKey.space,
      modifiers: const <HotKeyModifier>[
        HotKeyModifier.control,
        HotKeyModifier.shift,
      ],
      scope: HotKeyScope.system,
    );
    if (_assistantHotKey != null && _hotKeysMatch(_assistantHotKey!, hotKey)) {
      return;
    }
    if (_assistantHotKey != null) {
      await hotKeyManager.unregister(_assistantHotKey!);
    }
    await hotKeyManager.register(
      hotKey,
      keyDownHandler: _handleAssistantHotKeyDown,
      keyUpHandler: _handleAssistantHotKeyUp,
    );
    _assistantHotKey = hotKey;
  }

  Future<void> _handleAssistantHotKeyDown(HotKey hotKey) async {
    if (_assistantHotKeyPressed) {
      return;
    }
    _assistantHotKeyPressed = true;
    _assistantHotKeyHandledAsHold = false;
    _assistantPttActive = false;
    _assistantHotKeyHoldTimer?.cancel();
    _assistantHotKeyHoldTimer = Timer(
      _desktopAssistantHoldThreshold,
      () => unawaited(_activateAssistantPushToTalkMode()),
    );
  }

  Future<void> _handleAssistantHotKeyUp(HotKey hotKey) async {
    _assistantHotKeyPressed = false;
    _assistantHotKeyHoldTimer?.cancel();
    if (_assistantHotKeyHandledAsHold) {
      _assistantHotKeyHandledAsHold = false;
      if (_assistantPttActive ||
          _controller.isLiveVoiceCaptureStarting ||
          _controller.isLiveVoiceCaptureActive) {
        _assistantPttActive = false;
        try {
          await _controller.stopLiveVoiceCapture();
        } catch (_) {}
      }
      await _hideAssistantPopupWindow();
      return;
    }
    if (_desktopAssistantPopupWindowMode) {
      await _hideAssistantPopupWindow();
      return;
    }
    await _showAssistantPopupWindow();
  }

  Future<void> _activateAssistantPushToTalkMode() async {
    if (!_assistantHotKeyPressed) {
      return;
    }
    _assistantHotKeyHandledAsHold = true;
    try {
      await _showAssistantPopupWindow();
      await _controller.startLiveVoiceCapture();
      _assistantPttActive = true;
    } catch (error, stackTrace) {
      _assistantPttActive = false;
      AppDiagnostics.log(
        'desktop.assistant',
        'ptt.start_failed',
        error: error,
        stackTrace: stackTrace,
      );
      await _hideAssistantPopupWindow();
    }
  }

  bool _hotKeysMatch(HotKey first, HotKey second) {
    final firstModifiers = Set<HotKeyModifier>.from(
      first.modifiers ?? const <HotKeyModifier>[],
    );
    final secondModifiers = Set<HotKeyModifier>.from(
      second.modifiers ?? const <HotKeyModifier>[],
    );
    return first.scope == second.scope &&
        first.key == second.key &&
        firstModifiers.length == secondModifiers.length &&
        firstModifiers.containsAll(secondModifiers);
  }

  Future<void> _openMainWindow() async {
    if (_desktopAssistantPopupWindowMode) {
      await _restoreMainWindowPresentation();
    }
    await _controller.desktopBackground.show();
  }

  Future<void> _hideMainWindow() async {
    if (_desktopAssistantPopupWindowMode) {
      await _restoreMainWindowPresentation(
        hideAfterRestore: true,
        focusWindow: false,
      );
      return;
    }
    await _controller.desktopBackground.hide();
  }

  Future<void> _restoreMainWindowPresentation({
    bool hideAfterRestore = false,
    bool focusWindow = true,
  }) async {
    if (mounted && _desktopAssistantPopupWindowMode) {
      setState(() {
        _desktopAssistantPopupWindowMode = false;
      });
    }
    await windowManager.setAlwaysOnTop(false);
    await windowManager.setResizable(true);
    await windowManager.setTitleBarStyle(TitleBarStyle.normal);
    if (!kIsWeb && defaultTargetPlatform == TargetPlatform.macOS) {
      await windowManager.setHasShadow(true);
    }
    await windowManager.setSkipTaskbar(false);
    await windowManager.setTitle('NeoAgent');
    final restoreBounds = _desktopNormalWindowBounds;
    if (restoreBounds != null) {
      await windowManager.setBounds(restoreBounds);
    } else {
      await windowManager.setSize(const Size(1280, 720));
      await windowManager.center();
    }
    if (hideAfterRestore) {
      await _controller.desktopBackground.hide();
      return;
    }
    await windowManager.show();
    if (focusWindow) {
      await windowManager.focus();
    }
  }

  Future<void> _showAssistantPopupWindow() async {
    final isVisible = await windowManager.isVisible();
    _desktopAssistantReturnToHidden = !isVisible;
    if (!_desktopAssistantPopupWindowMode) {
      _desktopNormalWindowBounds = await windowManager.getBounds();
    }
    if (mounted && !_desktopAssistantPopupWindowMode) {
      setState(() {
        _desktopAssistantPopupWindowMode = true;
      });
    }
    await windowManager.setTitle(appStrings.neoagentAssistant);
    await windowManager.setBackgroundColor(Colors.transparent);
    await windowManager.setTitleBarStyle(
      TitleBarStyle.hidden,
      windowButtonVisibility: false,
    );
    if (!kIsWeb && defaultTargetPlatform == TargetPlatform.macOS) {
      await windowManager.setHasShadow(false);
    }
    await windowManager.setResizable(false);
    await windowManager.setAlwaysOnTop(true);
    await windowManager.setSkipTaskbar(true);
    await windowManager.setSize(_desktopAssistantPopupWindowSize);
    await windowManager.setAlignment(const Alignment(0, 0.92));
    await windowManager.show(inactive: false);
    await windowManager.focus();
  }

  Future<void> _hideAssistantPopupWindow() async {
    if (!_desktopAssistantPopupWindowMode) {
      return;
    }
    final shouldHideWindow = _desktopAssistantReturnToHidden;
    _desktopAssistantReturnToHidden = false;
    await _restoreMainWindowPresentation(
      hideAfterRestore: shouldHideWindow,
      focusWindow: !shouldHideWindow,
    );
  }

  Future<void> _cancelAssistantPopupFromUi() async {
    _assistantHotKeyPressed = false;
    _assistantHotKeyHandledAsHold = false;
    _assistantPttActive = false;
    _assistantHotKeyHoldTimer?.cancel();
    if (_controller.isLiveVoiceCaptureActive ||
        _controller.isLiveVoiceCaptureStarting) {
      try {
        await _controller.stopLiveVoiceCapture();
      } catch (_) {}
    }
    await _hideAssistantPopupWindow();
  }

  Future<void> _toggleAssistantPopupCaptureFromUi() async {
    try {
      _assistantPttActive = !_controller.isLiveVoiceCaptureEngaged;
      await _controller.toggleLiveVoiceCapture();
    } catch (error, stackTrace) {
      _assistantPttActive = false;
      AppDiagnostics.log(
        'desktop.assistant',
        'popup.start_failed',
        error: error,
        stackTrace: stackTrace,
      );
    } finally {
      if (!_controller.isLiveVoiceCaptureActive &&
          !_controller.isLiveVoiceCaptureStarting) {
        _assistantPttActive = false;
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    return AnimatedBuilder(
      animation: Listenable.merge(<Listenable>[
        _controller,
        _webUpdateMonitor,
      ]),
      builder: (context, _) {
        // Do not include isRefreshing here — remounting MaterialApp on every
        // refresh tears down onboarding (and other root surfaces) mid-login.
        final rootStateSignature =
            'boot:${_controller.isBooting}'
            '|backend:${_controller.requiresBackendUrlSetup}'
            '|auth:${_controller.isAuthenticated}'
            '|onboarding:${_controller.showOnboarding}'
            '|section:${_controller.selectedSection.name}'
            '|assistantPopupMode:$_desktopAssistantPopupWindowMode'
            '|assistantPttActive:${_controller.isLiveVoiceCaptureActive}'
            '|assistantPttStarting:${_controller.isLiveVoiceCaptureStarting}';
        // Theme is part of the widget key (so palette getters rebuild the whole
        // tree) but not of the navigator scope, so a theme switch keeps the
        // current route instead of resetting to the root screen.
        if (_navigatorScopeSignature != rootStateSignature) {
          _navigatorScopeSignature = rootStateSignature;
          _navigatorKey = GlobalKey<NavigatorState>();
        }
        return MaterialApp(
          key: ValueKey<String>(
            '$rootStateSignature|theme:${_controller.themeMode.name}',
          ),
          navigatorKey: _navigatorKey,
          title: widget.mode == NeoAgentAppMode.launcher
              ? 'NeoAgent Launcher'
              : 'NeoAgent',
          locale: _controller.language.locale,
          localizationsDelegates: appLocalizationsDelegates,
          supportedLocales: AppL10n.supportedLocales,
          debugShowCheckedModeBanner: false,
          theme: _buildNeoAgentTheme(_lightPalette, Brightness.light),
          darkTheme: _buildNeoAgentTheme(_darkPalette, Brightness.dark),
          themeMode: _controller.themeMode,
          builder: (context, child) {
            // Widgets that resolve their palette from the platform brightness
            // follow the theme picked in Settings too.
            final mediaQuery = MediaQuery.of(context);
            final brightness = _appBrightness;
            if (_paintedBrightness != null &&
                _paintedBrightness != brightness) {
              WidgetsBinding.instance.addPostFrameCallback(
                (_) => _repaintNavigatorTree(),
              );
            }
            _paintedBrightness = brightness;
            // Signed-in visitors of the landing page are sent here; offer
            // the way back.
            final content = NeoHomeBanner(
              ready:
                  !_desktopAssistantPopupWindowMode &&
                  !_controller.isBooting &&
                  _controller.isAuthenticated,
              child: Stack(
                children: <Widget>[
                  if (child != null)
                    MediaQuery(
                      data: mediaQuery.copyWith(
                        platformBrightness: _appBrightness,
                      ),
                      child: child,
                    ),
                  if (!_desktopAssistantPopupWindowMode)
                    Positioned(
                      top: 0,
                      left: 0,
                      right: 0,
                      child: SafeArea(
                        bottom: false,
                        child: Center(
                          child: ConstrainedBox(
                            constraints: const BoxConstraints(maxWidth: 980),
                            child: Column(
                              mainAxisSize: MainAxisSize.min,
                              children: <Widget>[
                                for (final banner in <Widget>[
                                  if (_controller.showOfflineBanner)
                                    _GlobalNetworkBanner(
                                      controller: _controller,
                                    ),
                                  if (_webUpdateMonitor.showBanner)
                                    NeoWebUpdateBanner(
                                      palette: _palette,
                                      monitor: _webUpdateMonitor,
                                      strings: NeoWebUpdateStrings(
                                        title: appStrings.webUpdateReady,
                                        detail: appStrings.webUpdateReadyDetail,
                                        reload: appStrings.reloadNow,
                                        reloading: appStrings.webUpdateLoading,
                                        notNow: appStrings.notNow,
                                      ),
                                    ),
                                  if (_controller.appUpdater.showBanner)
                                    NeoAppUpdateBanner(
                                      palette: _palette,
                                      updater: _controller.appUpdater,
                                      strings: _appUpdateStrings(_controller),
                                    ),
                                ])
                                  Padding(
                                    padding: const EdgeInsets.fromLTRB(
                                      12,
                                      12,
                                      12,
                                      0,
                                    ),
                                    child: banner,
                                  ),
                              ],
                            ),
                          ),
                        ),
                      ),
                    ),
                ],
              ),
            );
            if (_desktopAssistantPopupWindowMode) return content;
            return NeoFestiveOverlay(
              controller: _controller.festive,
              child: content,
            );
          },
          home: _desktopAssistantPopupWindowMode
              ? _DesktopAssistantPopupShell(
                  controller: _controller,
                  onPrimaryAction: _toggleAssistantPopupCaptureFromUi,
                  onCancel: _cancelAssistantPopupFromUi,
                )
              : NeoAgentRoot(controller: _controller),
        );
      },
    );
  }

  @override
  void onTrayIconMouseDown() {
    trayManager.popUpContextMenu();
  }

  @override
  void onTrayMenuItemClick(MenuItem menuItem) {
    final key = menuItem.key;
    if (key == null) {
      return;
    }
    switch (key) {
      case 'stop_agent_control':
        unawaited(_controller.stopAgentOnThisDevice());
        break;
      case 'toggle_pause_control':
        unawaited(
          _controller.setLocalComputerPaused(!_controller.localComputerPaused),
        );
        break;
      case 'open':
        unawaited(_openMainWindow());
        break;
      case 'open_voice_assistant':
        unawaited(_openMainWindow());
        _controller.setSelectedSection(AppSection.voiceAssistant);
        break;
      case 'start_at_login':
        unawaited(
          _controller.setDesktopStartsAtLogin(
            !_controller.desktopStartsAtLogin,
          ),
        );
        break;
      case 'quit':
        unawaited(_quitDesktopShell());
        break;
    }
  }

  @override
  void onWindowClose() {
    if (!_supportsDesktopShell || _handlingDesktopClose) {
      return;
    }
    _handlingDesktopClose = true;
    unawaited(_handleDesktopWindowClose());
  }

  // The navigator keeps its GlobalKey across a theme switch, so its routes are
  // moved, not rebuilt, and widgets that read the palette getters (rather than
  // Theme.of) would keep the old colors. Mark every one of them dirty.
  void _repaintNavigatorTree() {
    final navigatorContext = _navigatorKey.currentContext;
    if (navigatorContext is! Element) return;
    void markDirty(Element element) {
      element.markNeedsBuild();
      element.visitChildren(markDirty);
    }

    navigatorContext.visitChildren(markDirty);
  }

  Future<void> _handleDesktopWindowClose() async {
    try {
      final navigatorContext = _navigatorKey.currentContext;
      if (navigatorContext == null) {
        await _quitDesktopShell();
        return;
      }

      final shouldPrompt = _controller.desktopAskOnClose;
      if (!shouldPrompt) {
        if (_controller.desktopKeepRunningOnClose) {
          await _hideMainWindow();
        } else {
          await _quitDesktopShell();
        }
        return;
      }

      final decision = await showDialog<_DesktopCloseDecision>(
        context: navigatorContext,
        builder: (context) {
          var rememberChoice = false;
          return StatefulBuilder(
            builder: (context, setDialogState) {
              return AlertDialog(
                backgroundColor: _bgCard,
                title: Text(appStrings.keepNeoagentRunning),
                content: SizedBox(
                  width: 440,
                  child: Column(
                    mainAxisSize: MainAxisSize.min,
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: <Widget>[
                      Text(
                        appStrings.closingTheWindowCanEitherKeep,
                        style: TextStyle(color: _textSecondary, height: 1.45),
                      ),
                      const SizedBox(height: 16),
                      CheckboxListTile(
                        contentPadding: EdgeInsets.zero,
                        value: rememberChoice,
                        onChanged: (value) {
                          setDialogState(() {
                            rememberChoice = value == true;
                          });
                        },
                        title: Text(appStrings.rememberThisChoice),
                        controlAffinity: ListTileControlAffinity.leading,
                      ),
                    ],
                  ),
                ),
                actions: <Widget>[
                  TextButton(
                    onPressed: () => Navigator.of(context).pop(
                      _DesktopCloseDecision(
                        keepRunning: false,
                        rememberChoice: rememberChoice,
                      ),
                    ),
                    child: Text(appStrings.quit),
                  ),
                  FilledButton(
                    onPressed: () => Navigator.of(context).pop(
                      _DesktopCloseDecision(
                        keepRunning: true,
                        rememberChoice: rememberChoice,
                      ),
                    ),
                    child: Text(appStrings.keepRunning),
                  ),
                ],
              );
            },
          );
        },
      );

      if (decision == null) {
        return;
      }
      if (decision.rememberChoice) {
        await _controller.setDesktopClosePreference(
          askOnClose: false,
          keepRunningOnClose: decision.keepRunning,
        );
      }
      if (decision.keepRunning) {
        await _hideMainWindow();
      } else {
        await _quitDesktopShell();
      }
    } finally {
      _handlingDesktopClose = false;
    }
  }

  Future<void> _quitDesktopShell() async {
    await windowManager.setPreventClose(false);
    await windowManager.destroy();
  }
}

class NeoAgentRoot extends StatelessWidget {
  const NeoAgentRoot({super.key, required this.controller});

  final NeoAgentController controller;

  @override
  Widget build(BuildContext context) {
    if (controller.pendingPairCode != null) {
      return PairLandingView(controller: controller);
    }
    if (controller.isBooting) {
      return const SplashView();
    }
    if (controller.requiresBackendUrlSetup) {
      return BackendSetupView(controller: controller);
    }
    if (!controller.isAuthenticated) {
      return AuthView(controller: controller);
    }
    if (controller.showOnboarding) {
      return OnboardingShell(controller: controller);
    }
    if (controller.isLauncherMode) {
      return LauncherHomeView(controller: controller);
    }
    return HomeView(controller: controller);
  }
}
