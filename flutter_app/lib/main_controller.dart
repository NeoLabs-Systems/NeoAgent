part of 'main.dart';

/// Run socket events that change a run's status or recorded steps.
const Set<String> _runActivityEvents = <String>{
  'run:start',
  'run:background',
  'run:analysis',
  'run:plan',
  'run:tool_start',
  'run:tool_end',
  'run:subagent',
  'run:verification',
  'run:input_required',
  'run:paused',
  'run:resumed',
  'run:complete',
  'run:stopped',
  'run:interrupted',
  'run:error',
};

class NeoAgentController extends ChangeNotifier {
  NeoAgentController({
    this.appMode = NeoAgentAppMode.standard,
    required this._backendClient,
    required this._healthBridge,
    OAuthLauncher? oauthLauncher,
    WebAuthnClient? webAuthnClient,
    DesktopBackground? desktopBackground,
  }) : desktopBackground = desktopBackground ?? DesktopBackground(),
       _oauthLauncher = oauthLauncher ?? createOAuthLauncher(),
       _webAuthnClient = webAuthnClient ?? createWebAuthnClient() {
    _backendClient.onSessionExpired = handleSessionExpired;
    ErrorAudience.isAdmin = () => isAdmin;
    _desktopCompanion.addListener(_onDesktopCompanionChanged);
    _AppNotificationService.onCallAction = _handleCallNotificationAction;
    _AppNotificationService.onApprovalAction = _resolveApprovalFromNotification;
    _AppNotificationService.listenForActions();
    _systemCallActions = CallBridge.actions.listen(_handleSystemCallAction);

    _clientLogs = AppDiagnostics.recentEntries
        .map(_logEntryFromDiagnostic)
        .toList(growable: false);
    _rebuildLogs();
    _diagnosticLogSubscription = AppDiagnostics.stream.listen(
      _handleDiagnosticLogEntry,
    );
    pendingPairCode = launchPairCode();
  }

  final NeoAgentAppMode appMode;

  /// The desktop app without its window: hidden to the tray, started at login.
  final DesktopBackground desktopBackground;

  /// From `/app/pair?code=…`: a pairing link opened in a browser instead of
  /// the app. The landing page explains the app and hands the code to it.
  String? pendingPairCode;

  /// Leaves the pairing landing page for the app (or its sign-in).
  void finishPairLanding() {
    pendingPairCode = null;
    leaveLaunchLocation();
    notifyListeners();
  }

  final BackendClient _backendClient;
  final HealthBridge _healthBridge;
  late final PhoneSync phoneSync = PhoneSync(this);
  final OAuthLauncher _oauthLauncher;
  final WebAuthnClient _webAuthnClient;
  final BackendDiscoveryService _backendDiscoveryService =
      BackendDiscoveryService();
  /// This app's own releases: the update banner and settings panel follow
  /// it, and it notifies through this controller.
  late final NeoAppUpdater appUpdater = NeoAppUpdater(
    neoAgentUpdateSource(launcherMode: isLauncherMode),
  )..addListener(notifyListeners);
  final LiveVoiceCapture _liveVoiceCapture = LiveVoiceCapture();
  final DesktopCompanionManager _desktopCompanion = DesktopCompanionManager(
    screenCapture: createDesktopScreenCapture(),
  );
  StreamSubscription<AppDiagnosticEntry>? _diagnosticLogSubscription;
  StreamSubscription<List<ConnectivityResult>>? _connectivitySubscription;
  bool _connectivityPluginAvailable = true;
  static const int _maxVisibleLogs = 400;
  static const int _maxToolEvents =
      500; // separate list from _maxVisibleLogs (chat diagnostics)

  static const String _configuredBackendUrl = String.fromEnvironment(
    'NEOAGENT_BACKEND_URL',
  );
  static const String _selectedSectionPrefsKey = 'ui.selectedSection';
  static const String _selectedAgentPrefsKey = 'ui.selectedAgentId';

  SharedPreferences? _prefs;
  final FlutterSecureStorage _secureStorage = const FlutterSecureStorage();
  io.Socket? _socket;
  late final NeoQrPolling _qrPolling = NeoQrPolling(
    poll: _pollQrLoginChallenge,
    serverHoldsPolls: () => _qrLoginServerHoldsPolls,
    canPoll: () => qrLoginChallenge?.isUsable == true && !isAuthenticated,
  );

  /// The account whose session expired while a chat draft was being typed;
  /// the draft is restored only if that same account signs back in.
  String? _draftHeldForUserId;
  String? _authErrorCode;
  String? _authErrorMessage;
  Timer? _manualRunCooldownTimer;
  final Set<String> _backgroundRunIds = <String>{};
  // Chat runs the server moved to the background: the composer is free again,
  // but their final answer still belongs in this chat.
  final Set<String> _detachedChatRunIds = <String>{};
  final Set<String> _voiceRunIds = <String>{};
  final Set<String> _busyOfficialIntegrationKeys = <String>{};
  (String, String?)? _tailscaleSignIn;
  String? _tailscaleLoginUrl;
  bool get canCancelTailscaleSignIn => _tailscaleSignIn != null;
  final Set<String> _memorySweepOptOutKeys = <String>{};
  final Map<int, MemorySweepProgress> _liveMemorySweeps =
      <int, MemorySweepProgress>{};
  final Set<String> _busyMessagingPlatformKeys = <String>{};
  final Map<String, DateTime> _manualRunCooldowns = <String, DateTime>{};
  final Set<int> _pendingManualTaskRuns = <int>{};
  final Set<String> _addingTaskRecommendations = <String>{};
  static const Duration _manualRunCooldownDuration = Duration(seconds: 10);
  static const int _chatHistoryPageSize = 20;
  int _authCycle = 0;

  /// The challenge whose status check is in flight; a held check for an old
  /// code must not block the new one.
  String? _qrLoginPollingChallengeId;

  /// Whether the server holds status checks open until something changes;
  /// then the next check can follow straight away.
  bool _qrLoginServerHoldsPolls = false;
  bool _socketHasConnectedOnce = false;
  bool _onboardingManuallyReopened = false;
  bool _onboardingCompletedLocally = false;
  List<LogEntry> _clientLogs = const <LogEntry>[];

  bool isBooting = true;
  AppLanguage language = currentAppLanguage;
  int _languageRevision = 0;
  bool showOnboarding = false;
  bool isCompletingOnboarding = false;
  String? onboardingCompletionError;

  /// Set when a run failed because no AI model is set up. The chat shows a
  /// setup card instead of the raw error until a usable model appears.
  bool aiModelsUnavailable = false;

  /// Set when an admin's chat failed for want of a model and NeoAgent took
  /// them to Admin › Providers; that page leads back to chat once one works.
  bool adminReturnToChat = false;

  /// The admin tab to open next. The admin page takes it once.
  String? _pendingAdminTab;
  bool isAuthenticated = false;
  bool isAuthenticating = false;
  String? pendingProviderRegistrationState;
  String pendingRegistrationProvider = '';
  bool get isAwaitingProviderUsername =>
      pendingProviderRegistrationState != null;

  bool isAwaitingTwoFactor = false;
  bool isRefreshing = false;

  /// True from a bot switch until that bot's data has loaded. The switch
  /// clears the previous bot's lists, so pages would otherwise flash their
  /// empty states ("No runs yet") before the new data arrives.
  bool isSwitchingAgent = false;

  /// False from sign-in until the first refresh settles. Every list is empty
  /// until then, which pages would otherwise present as "nothing here".
  bool hasLoadedInitialData = false;
  int _refreshSeq = 0;
  bool isRefreshingDevices = false;
  bool isSendingMessage = false;
  bool isSavingSettings = false;
  String? settingsSaveError;
  int _activeSettingsSaves = 0;
  int _pendingSettingsWrites = 0;
  int _settingsMutationId = 0;
  Future<void> _settingsWriteTail = Future<void>.value();
  bool isSavingBackendUrl = false;
  bool isLoadingAccountSettings = false;
  bool isSavingAccountSettings = false;
  bool isConfiguringTwoFactor = false;
  bool isUsingSecurityKey = false;
  bool isSyncingHealth = false;
  bool isRunningDeviceAction = false;
  bool isLoadingWorkspaceFiles = false;
  bool isSavingWorkspaceFile = false;
  bool isPreparingQrLogin = false;
  bool isApprovingQrLogin = false;
  bool isLoadingAccess = false;
  bool socketConnected = false;
  bool hasNetworkConnection = true;
  bool networkStatusKnown = false;
  bool isDiscoveringBackends = false;

  io.Socket? get streamSocket => socketConnected ? _socket : null;

  bool hasUser = true;

  /// New accounts need a one-time sign-up key from an admin; the first
  /// account on a server never does.
  bool signupKeyRequired = false;
  bool serviceEmailConfigured = false;
  String backendUrl = _defaultBackendUrl;
  String username = '';
  String email = '';
  String password = '';
  String pendingTwoFactorUsername = '';
  String? errorMessage;
  String? authInfoMessage;
  String? qrLoginErrorMessage;
  String appUpdateChannel = 'stable';
  bool appUpdateAutoCheckEnabled = true;
  String? backendDiscoveryErrorMessage;
  List<BackendDiscoveryCandidate> discoveredBackends =
      const <BackendDiscoveryCandidate>[];
  String setupProfile = 'quick';
  bool setupComplete = true;
  List<String> setupOpenSections = const <String>[];

  AppSection selectedSection = AppSection.chat;

  /// The open Settings page. Null on a phone means the page list is showing;
  /// wider layouts show the profile page in its place.
  SettingsPage? settingsPage;

  /// The setting a search result or link pointed at. Its page scrolls to it
  /// and flashes it once.
  SettingsHighlight? settingsHighlight;
  Map<String, dynamic>? user;
  Map<String, dynamic> accountTwoFactor = const <String, dynamic>{};
  AccountUsageAndLimits? usageAndLimits;
  AccessSummary? accessSummary;
  List<AuthProviderCatalogItem> authProviders =
      const <AuthProviderCatalogItem>[];
  List<LinkedAuthProviderItem> linkedAuthProviders =
      const <LinkedAuthProviderItem>[];
  List<SecurityKeyItem> accountSecurityKeys = const <SecurityKeyItem>[];

  /// Opt-in usage data sharing; see `server/services/account/data_sharing.js`.
  bool sharesUsageData = false;
  DateTime? usageDataSharingSince;
  bool isSavingDataSharing = false;
  int? _dataSharingReportedCycle;
  QrLoginChallenge? qrLoginChallenge;

  /// Set while a phone that scanned [qrLoginChallenge] decides on it.
  QrLoginScan? qrLoginScan;
  Map<String, dynamic> settings = const <String, dynamic>{};
  Map<String, dynamic> behaviorConfig = const <String, dynamic>{};
  Map<String, dynamic>? versionInfo;
  Map<String, dynamic>? backendHealthStatus;
  HealthBridgeStatus? deviceHealthStatus;

  List<ChatEntry> chatMessages = const <ChatEntry>[];
  bool chatHistoryHasMore = false;
  bool isLoadingOlderChatHistory = false;
  List<AgentProfile> agentProfiles = const <AgentProfile>[];

  /// Work agents handed to each other, open first.
  List<AgentTask> agentTasks = const <AgentTask>[];

  /// The account's "agent_creation" tool policy: whether agents may set up new
  /// agents ('deny', 'require_approval' or 'allow').
  String agentCreationPolicy = 'require_approval';

  /// The selected agent's approval mode ('manual', 'smart' or 'off') and
  /// whether it has a fast model to run smart mode with.
  String approvalMode = 'manual';
  bool smartApprovalAvailable = false;
  String? selectedAgentId;
  List<ModelMeta> supportedModels = const <ModelMeta>[];

  /// SystemOne decision models, offered only in their own picker.
  List<ModelMeta> systemOneModels = const <ModelMeta>[];
  List<AiProviderMeta> aiProviders = const <AiProviderMeta>[];
  List<Map<String, dynamic>> byokProviders = const <Map<String, dynamic>>[];
  bool isLoadingByokProviders = false;
  List<RunSummary> recentRuns = const <RunSummary>[];
  DateTime? runsRefreshedAt;

  /// Fires on every run lifecycle socket event so open run views can refresh
  /// themselves without the whole app polling.
  final ValueNotifier<({int seq, String runId})> runActivity =
      ValueNotifier<({int seq, String runId})>((seq: 0, runId: ''));
  final _RunTreeStore _runTree = _RunTreeStore();

  /// The runs [runId] started: sub-agents and delegations, oldest first.
  List<RunTreeNode> runChildren(String runId) =>
      _runTree.childrenOf(runId, recentRuns);
  TokenUsageSnapshot? tokenUsage;
  List<LogEntry> logs = const <LogEntry>[];
  Map<String, MessagingPlatformStatus> messagingStatuses =
      const <String, MessagingPlatformStatus>{};
  List<MessagingMessage> messagingMessages = const <MessagingMessage>[];
  Map<String, MessagingAccessCatalog> messagingAccessCatalogs =
      const <String, MessagingAccessCatalog>{};
  MessagingQrState? pendingMessagingQr;
  String? connectingMessagingQrPlatform;
  int _messagingQrRevision = 0;

  /// Active QR panel state: either a live QR code awaiting scan, or a loading
  /// placeholder while a QR-pairing platform (e.g. WhatsApp) is connecting.
  MessagingQrState? get activeMessagingQrState {
    if (pendingMessagingQr != null) return pendingMessagingQr;
    final connecting = connectingMessagingQrPlatform;
    if (connecting != null) {
      return MessagingQrState(platform: connecting, qr: '', isLoading: true);
    }
    if (messagingStatuses['whatsapp']?.status == 'connecting') {
      return const MessagingQrState(
        platform: 'whatsapp',
        qr: '',
        isLoading: true,
      );
    }
    return null;
  }

  Map<String, SharedMessagingOption> sharedMessagingOptions =
      const <String, SharedMessagingOption>{};

  /// Why the code just sent could not link, for the dialog waiting on it.
  String? sharedMessagingLinkFailure;
  ToolApprovalRequest? pendingApproval;
  final List<BlockedSenderNotice> _blockedSenderQueue = <BlockedSenderNotice>[];
  final Set<String> _ignoredChats = <String>{};
  List<SkillItem> skills = const <SkillItem>[];

  /// Skill packs and plugins installed through the hub.
  List<HubPackage> hubPackages = const <HubPackage>[];

  /// Whether this server lets people add integrations of their own.
  bool customIntegrationsEnabled = false;
  List<OfficialIntegrationItem> officialIntegrations =
      const <OfficialIntegrationItem>[];
  MemoryOverview memoryOverview = const MemoryOverview();
  List<MemoryItem> memories = const <MemoryItem>[];
  List<MemoryItem> memoryRecallResults = const <MemoryItem>[];
  List<ConversationItem> memoryConversations = const <ConversationItem>[];
  List<TaskItem> taskItems = const <TaskItem>[];
  List<McpServerItem> mcpServers = const <McpServerItem>[];

  /// Agent2Agent: who may reach this account's agent, and the remote agents
  /// it connected.
  A2AOverview a2a = A2AOverview.empty;

  /// Group rooms; while one is open the chat shows it instead of the
  /// selected agent's chat.
  List<RoomItem> rooms = const <RoomItem>[];
  String? activeRoomId;
  int _roomEpoch = 0;
  List<ChatEntry> _roomMessages = const <ChatEntry>[];
  bool _roomHasMore = false;

  /// The member replying in the open room ('' when nobody).
  String roomSpeakerId = '';

  /// True while a room's first page loads.
  bool isLoadingRoom = false;
  Map<String, dynamic> _computerRuntime = const <String, dynamic>{
    'state': 'stopped',
  };
  final Map<String, Map<String, dynamic>> _computerRuntimeByProvider =
      <String, Map<String, dynamic>>{};
  Timer? _localDisconnectHoldTimer;
  bool _localDisplayConnected = false;

  Map<String, dynamic> get computerRuntime => _computerRuntime;
  set computerRuntime(Map<String, dynamic> value) => _setComputerRuntime(value);
  Map<String, dynamic> teachRuntime = const <String, dynamic>{'status': 'idle'};
  String? computerDisplayUrl;
  String computerTerminalOutput = '';
  Map<String, dynamic> computerBrowserRuntime = const <String, dynamic>{};
  String? computerBrowserScreenshotPath;
  Map<String, dynamic> socialReachStatus = const <String, dynamic>{};
  Map<String, dynamic> webShares = const <String, dynamic>{};
  Map<String, dynamic> androidRuntime = const <String, dynamic>{};
  List<String> androidInstalledApps = const <String>[];
  List<Map<String, dynamic>> androidUiPreview = const <Map<String, dynamic>>[];
  String? androidScreenshotPath;
  String? androidLastResult;
  String? androidUiDumpPath;
  String workspaceCurrentPath = '';
  String? workspaceSelectedFilePath;
  String workspaceEditorContent = '';
  List<Map<String, dynamic>> workspaceEntries = const <Map<String, dynamic>>[];
  final StreamController<RunThinkingEvent> _runThinkingEvents =
      StreamController<RunThinkingEvent>.broadcast();
  final Map<String, RunDetailSnapshot> _runDetailsCache =
      <String, RunDetailSnapshot>{};
  String? _pendingChatDraft;
  List<SharedChatAttachment> _pendingSharedChatAttachments =
      const <SharedChatAttachment>[];
  String? _chatHistoryBeforeCreatedAt;
  String? _chatHistoryBeforeSource;
  String? _chatHistoryBeforeId;
  String? _requestedRunFocusId;
  String? _requestedIntegrationId;

  ActiveRunState? activeRun;
  // The foreground run that last ended in an error, cleared when the next one
  // starts. The mascot plays its blocked face once for it.
  String? _failedForegroundRunId;
  List<ToolEventItem> toolEvents = const <ToolEventItem>[];
  String streamingAssistant = '';
  // Which model turn the live bubble belongs to, so a new turn replaces it
  // rather than appearing to edit the previous one.
  int _streamingIteration = 0;
  bool _isStartingLiveVoice = false;
  bool _liveVoiceCaptureActive = false;
  // Hands-free mute only stops sending microphone audio; the recorder and the
  // call's audio session stay up so the speaker and progress sounds go on.
  bool _liveVoiceMicMuted = false;
  bool _pendingLiveVoiceStop = false;
  bool _liveVoiceTelecomRouting = false;
  DateTime? _liveVoiceSessionStartedAt;
  bool _voiceCallRequested = false;
  bool _returnHomeAfterCall = false;
  final HomeWidgetBridge _homeWidgetBridge = HomeWidgetBridge();
  Timer? _incomingCallExpiryTimer;
  StreamSubscription<({String callId, String action})>? _systemCallActions;

  /// A call answered or declined on the system's call screen before the
  /// server's invitation reached the app.
  ({String callId, String action})? _earlySystemCallAction;
  Completer<void>? _liveVoiceSessionOpenCompleter;
  final LiveVoicePlayer _liveVoicePlayer = LiveVoicePlayer();
  VoiceWorkClicks? _voiceWorkClicks;
  List<Uint8List>? _voiceKeyClickPcm;
  Timer? _voiceWorkClickArm;
  int _voiceWorkClickGeneration = 0;
  bool _liveVoiceHearingSpeech = false;
  VoiceAssistantLiveState voiceAssistantLiveState = VoiceAssistantLiveState();
  IncomingAgentCall? incomingAgentCall;

  /// The call that just ended, shown as a recap until the user moves on.
  EndedAgentCall? lastEndedCall;
  bool callSpeakerphoneOn = false;

  /// Ringing brought the app forward from the background, so a call that is
  /// not answered sends it back there.
  bool _callBroughtAppForward = false;

  /// A call hung up while it was still connecting; its session is closed as
  /// soon as the server reports it ready.
  String? _abandonedCallId;
  bool _desktopAskOnClose = true;
  bool _desktopKeepRunningOnClose = true;
  bool _desktopStartsAtLogin = false;
  bool _desktopAssistantHotkeyEnabled = true;
  ComposerSendKey _composerSendKey = ComposerSendKey.enter;

  /// Speed and cache use of the chat's latest run, live while it works and
  /// kept once it is done.
  GenerationStats? chatGeneration;

  /// Takes the stats of a run event when the run is the chat's own.
  void _noteChatGeneration(Map<String, dynamic> payload, String runId) {
    if (activeRun?.runId != runId) {
      return;
    }
    if (GenerationStats.fromRunEvent(payload) case final stats?) {
      chatGeneration = stats;
    }
  }
  bool _desktopFirstRunCardDismissed = false;
  bool _thisComputerOfferDismissed = false;
  bool _locationTriggersEnabled = true;
  bool _notificationTriggersEnabled = true;

  List<ComputerDeviceEntry> computerDevices = const <ComputerDeviceEntry>[];
  String computerDefaultTarget = 'cloud';
  String? computerSelectedDeviceId;
  Map<String, dynamic> computerLeases = const <String, dynamic>{};
  CloudSandbox cloudSandbox = const CloudSandbox();
  bool isCloudSandboxBusy = false;
  final Set<String> _busyComputerDeviceIds = <String>{};

  bool isComputerDeviceBusy(String deviceId) =>
      _busyComputerDeviceIds.contains(deviceId);

  bool get isLauncherMode => appMode == NeoAgentAppMode.launcher;
  bool get localComputerSupported => _desktopCompanion.supported;

  /// This client is a phone that can be lent to the agent as a device.
  bool get localComputerIsPhone => _desktopCompanion.isPhone;

  /// The access kinds this device can grant (a phone has no shell or files).
  Set<String> get localComputerPermissionKeys =>
      _desktopCompanion.permissionKeys;
  bool get localComputerConnected => _desktopCompanion.connected;
  bool get localComputerDisplayConnected =>
      localComputerSupported &&
      (_desktopCompanion.connected || _localDisplayConnected);
  bool get localComputerConnecting => _desktopCompanion.connecting;
  bool get localComputerEnabled => _desktopCompanion.enabled;
  bool get localComputerPaused => _desktopCompanion.paused;
  String get localComputerDeviceId => _desktopCompanion.deviceId;
  bool get desktopFirstRunCardDismissed => _desktopFirstRunCardDismissed;

  /// Whether Devices offers this computer to the agent: the server runs here,
  /// the agent still works elsewhere, and the offer was not turned down.
  bool get offerThisComputer =>
      !_thisComputerOfferDismissed &&
      localComputerSupported &&
      !localComputerIsPhone &&
      computerProvider != 'local' &&
      _isLoopbackHost(Uri.tryParse(backendUrl)?.host ?? '');
  String? get localComputerError => _desktopCompanion.errorMessage;
  String? get localComputerPendingPermission =>
      _desktopCompanion.pendingPermission;
  Set<String> get localComputerPermissions =>
      _desktopCompanion.grantedPermissions;
  Map<String, Object?> get localComputerStatus => _desktopCompanion.status;
  String get computerProvider => switch (computerRuntime['provider']) {
    'local' => 'local',
    CloudSandbox.target => CloudSandbox.target,
    _ => 'cloud',
  };

  ComputerDeviceEntry? get thisComputerDevice {
    final id = localComputerDeviceId.trim();
    if (id.isEmpty) return null;
    for (final d in computerDevices) {
      if (d.deviceId == id) return d;
    }
    return null;
  }

  bool get isAgentControllingThisDevice =>
      thisComputerDevice?.isAgentControlling == true;

  String? get activeAgentDeviceLabel {
    for (final d in computerDevices) {
      if (d.isAgentControlling) {
        return d.label;
      }
    }
    for (var i = toolEvents.length - 1; i >= 0; i--) {
      final ev = toolEvents[i];
      if (ev.status == 'running' && ev.device != null && !ev.device!.isCloud) {
        return ev.device!.label;
      }
    }
    return null;
  }
  String? get requestedRunFocusId => _requestedRunFocusId;

  /// The integration a link asked to open. The Tools page opens its sheet once
  /// the integration list has it.
  String? get requestedIntegrationId => _requestedIntegrationId;

  bool get hasLiveRun => isSendingMessage && activeRun != null;

  bool isOfficialIntegrationBusy(String key) =>
      _busyOfficialIntegrationKeys.contains(key);
  bool isMessagingPlatformBusy(String platform, String action) =>
      _busyMessagingPlatformKeys.contains('$platform:$action');

  RoomItem? get activeRoom =>
      rooms.where((room) => room.id == activeRoomId).firstOrNull;

  String get chatComposerHint => activeRoom != null
      ? appStrings.roomComposerHint
      : hasLiveRun
      ? appStrings.sendASteeringUpdateOrNextUp
      : appStrings.askAQuestionOrStartA;

  AgentProfile? get activeAgent {
    for (final agent in agentProfiles) {
      if (agent.id == selectedAgentId) {
        return agent;
      }
    }
    return agentProfiles.isEmpty ? null : agentProfiles.first;
  }

  String get activeAgentLabel => activeAgent?.displayName ?? appStrings.main;

  String? get _scopedAgentId => selectedAgentId;

  bool _matchesSelectedAgent(String? agentId) {
    final selected = selectedAgentId?.trim() ?? '';
    if (selected.isEmpty) {
      return true;
    }
    final incoming = agentId?.trim() ?? '';
    if (incoming.isEmpty) {
      // Legacy payloads without agent scope belong to the default/main agent.
      final active = activeAgent;
      return active == null || active.isDefault || active.id == selected;
    }
    return incoming == selected;
  }

  bool get requiresBackendUrlSetup =>
      !kIsWeb &&
      _configuredBackendUrl.trim().isEmpty &&
      backendUrl.trim().isEmpty;

  String agentLabelFor(String? id) {
    if (id == null || id.isEmpty) return appStrings.main;
    for (final agent in agentProfiles) {
      if (agent.id == id) return agent.displayName;
    }
    return appStrings.unknownAgent;
  }

  /// Tasks still running after the server moved them off the chat; the chat
  /// stays free while they work.
  List<RunSummary> get backgroundTasks => recentRuns
      .where((run) => run.isActive && run.ranInBackground)
      .toList(growable: false);

  bool get isAgentWorking =>
      hasLiveRun || backgroundTasks.isNotEmpty || roomSpeakerId.isNotEmpty;

  String get chatStatusLabel {
    if (activeRoom case final room?) {
      final speaker = room.member(roomSpeakerId);
      return speaker == null
          ? room.members.map((member) => '@${member.handle}').join('  ')
          : appStrings.roomReplying(speaker.name);
    }
    final backgroundCount = backgroundTasks.length;
    final background = backgroundCount > 0
        ? appStrings.backgroundTaskCount(backgroundCount)
        : '';
    if (activeRun == null) {
      return background.ifEmpty(appStrings.idle);
    }

    var label = appStrings.arg1Arg2ActiveTools(
      activeRun!.phase,
      toolEvents.where((event) => event.status == 'running').length,
    );
    if (activeRun!.pendingSteeringCount > 0) {
      label = appStrings.arg1Arg2SteeringQueued(
        label,
        activeRun!.pendingSteeringCount,
      );
    } else if (hasLiveRun) {
      label = appStrings.arg1NewMessagesSteerThisRun(label);
    }
    return background.isEmpty ? label : '$label · $background';
  }

  static String get _defaultBackendUrl {
    final configured = _configuredBackendUrl.trim();

    if (kIsWeb) {
      if (configured.isEmpty) {
        return '';
      }

      final configuredUri = Uri.tryParse(configured);
      final currentHost = Uri.base.host;
      final currentIsLoopback = _isLoopbackHost(currentHost);
      final configuredHost = configuredUri?.host ?? '';

      // If a web bundle was accidentally built against localhost and is later
      // served from a real host, prefer same-origin instead of bricking prod.
      if (!currentIsLoopback && _isLoopbackHost(configuredHost)) {
        return '';
      }

      return configured;
    }

    if (configured.isNotEmpty) {
      return configured;
    }

    return '';
  }

  static bool _isLoopbackHost(String host) {
    final normalized = host.trim().toLowerCase();
    return normalized == 'localhost' ||
        normalized == '127.0.0.1' ||
        normalized == '::1' ||
        normalized == '[::1]';
  }

  @override
  void dispose() {
    festive.dispose();
    _AppNotificationService.onCallAction = null;
    _AppNotificationService.onApprovalAction = null;
    _AppNotificationService.stopListeningForActions();
    unawaited(CallBridge.dismiss());
    _qrPolling.dispose();
    _backendClient.onSessionExpired = null;
    _manualRunCooldownTimer?.cancel();
    _incomingCallExpiryTimer?.cancel();
    _systemCallActions?.cancel();
    _socket?.dispose();
    runActivity.dispose();
    unawaited(_runThinkingEvents.close());
    _diagnosticLogSubscription?.cancel();
    _connectivitySubscription?.cancel();
    appUpdater.dispose();
    _backendDiscoveryService.dispose();
    _desktopCompanion.removeListener(_onDesktopCompanionChanged);
    _localDisconnectHoldTimer?.cancel();
    unawaited(_desktopCompanion.disconnect());
    unawaited(_liveVoiceCapture.dispose());
    _haltVoiceWorkClicks();
    unawaited(_liveVoicePlayer.stop());
    _oauthLauncher.dispose();
    super.dispose();
  }

  bool get desktopAskOnClose => _desktopAskOnClose;

  bool get desktopKeepRunningOnClose => _desktopKeepRunningOnClose;

  bool get desktopStartsAtLogin => _desktopStartsAtLogin;

  /// Whether this computer stays available to the agent without its window:
  /// closing keeps the app in the tray and it starts again at login.
  bool get desktopRunsInBackground =>
      _desktopStartsAtLogin &&
      !_desktopAskOnClose &&
      _desktopKeepRunningOnClose;

  bool get desktopAssistantHotkeyEnabled => _desktopAssistantHotkeyEnabled;
  ComposerSendKey get composerSendKey => _composerSendKey;

  ThemeMode get themeMode => _appThemeMode;

  late final NeoFestiveController festive = NeoFestiveController(
    onPersist: (enabled) async {
      await _prefs?.setBool('app.festiveThemes', enabled);
    },
  )..addListener(notifyListeners);

  /// Whether this phone checks its location against the account's geofences.
  bool get locationTriggersEnabled => _locationTriggersEnabled;

  /// Whether this Android phone forwards other apps' notifications as triggers.
  bool get notificationTriggersEnabled => _notificationTriggersEnabled;

  String? get sessionCookie => _backendClient.sessionCookie;

  BackendClient get backendClient => _backendClient;

  /// The approval the user set aside with "Not now". It keeps waiting; only the
  /// sheet stays closed until they come back to it.
  String? approvalSheetDismissedId;

  void dismissApprovalSheet(String approvalId) {
    approvalSheetDismissedId = approvalId;
    notifyListeners();
  }

  void reviewPendingApproval() {
    approvalSheetDismissedId = null;
    notifyListeners();
  }

  void clearPendingApproval() {
    pendingApproval = null;
    notifyListeners();
  }

  /// Allow or Deny tapped on the approval's notification. Allowing there is
  /// always for this once; wider scopes are chosen in the app.
  Future<void> _resolveApprovalFromNotification(
    String approvalId,
    String decision,
  ) async {
    final request = pendingApproval?.approvalId == approvalId
        ? pendingApproval
        : null;
    unawaited(_AppNotificationService.cancelApprovalNotification(approvalId));
    try {
      await _backendClient.resolveToolApproval(
        backendUrl,
        approvalId: approvalId,
        decision: decision,
        scope: 'once',
        runId: request?.runId,
        toolName: request?.toolName,
        toolArgs: request?.toolArgs,
      );
    } catch (error) {
      AppDiagnostics.log(
        'approvals',
        'notification_resolve.failed',
        error: error,
      );
      // Anything but "already answered or expired" leaves the run waiting, so
      // the request stays in the app to be answered there.
      final settled =
          error is BackendException &&
          (error.statusCode == 404 || error.statusCode == 410);
      if (!settled) {
        errorMessage = _friendlyErrorMessage(error);
        notifyListeners();
        return;
      }
    }
    if (pendingApproval?.approvalId == approvalId) {
      pendingApproval = null;
      notifyListeners();
    }
  }

  void clearPendingApprovalForRun(String runId) {
    if (pendingApproval?.runId != runId) return;
    _AppNotificationService.cancelApprovalNotification(
      pendingApproval?.approvalId ?? '',
    );
    pendingApproval = null;
    notifyListeners();
  }

  bool get isLiveVoiceCaptureEngaged =>
      _isStartingLiveVoice || _liveVoiceCaptureActive;

  bool get appUpdaterConfigured => appUpdater.supported;

  bool get showOfflineBanner => networkStatusKnown && !hasNetworkConnection;

  String get offlineBannerMessage => isAuthenticated
      ? appStrings.noNetworkConnectionNeoagentWillReconnectWhen
      : appStrings.noNetworkConnectionConnectToKeep;

  void _appendChatMessage(
    String content, {
    required String role,
    required String platform,
    bool transient = false,
    Map<String, dynamic> metadata = const <String, dynamic>{},
  }) {
    final trimmed = content.trim();
    if (trimmed.isEmpty) {
      return;
    }

    final previous = chatMessages.isNotEmpty ? chatMessages.last : null;
    if (previous != null &&
        previous.role == role &&
        previous.platform == platform &&
        previous.content.trim() == trimmed &&
        metadata.isEmpty) {
      return;
    }

    chatMessages = <ChatEntry>[
      ...chatMessages,
      ChatEntry(
        id: '',
        role: role,
        content: trimmed,
        platform: platform,
        createdAt: DateTime.now(),
        transient: transient,
        metadata: metadata,
      ),
    ];
  }

  void _resetChatHistoryPagination() {
    chatHistoryHasMore = false;
    isLoadingOlderChatHistory = false;
    _chatHistoryBeforeCreatedAt = null;
    _chatHistoryBeforeSource = null;
    _chatHistoryBeforeId = null;
  }

  void _applyChatHistoryCursor(Map<String, dynamic> history) {
    chatHistoryHasMore = history['hasMore'] == true;
    _chatHistoryBeforeCreatedAt = _optionalIdFrom(
      history['nextBeforeCreatedAt'],
    );
    _chatHistoryBeforeSource = _optionalIdFrom(history['nextBeforeSource']);
    _chatHistoryBeforeId = _optionalIdFrom(history['nextBeforeId']);
  }

  String _chatEntryKey(ChatEntry entry) {
    final stableId = entry.id.trim();
    if (stableId.isNotEmpty) {
      return [
        stableId,
        entry.platform,
        entry.role,
        entry.createdAt.toIso8601String(),
      ].join('|');
    }
    return [
      entry.role,
      entry.platform,
      entry.createdAt.toIso8601String(),
      entry.content,
    ].join('|');
  }

  List<ChatEntry> _chatHistoryEntriesFromResponse(
    Map<String, dynamic> history,
  ) {
    return _decodeModelList(
      'chat_history',
      history['messages'],
      ChatEntry.fromJson,
      fallbackToMapValues: true,
    );
  }

  bool get chatHasOlderMessages =>
      activeRoomId != null ? _roomHasMore : chatHistoryHasMore;

  Future<bool> loadOlderChatHistory() async {
    if (activeRoomId != null) {
      return _loadRoomMessages(older: true);
    }
    if (!isAuthenticated ||
        isLoadingOlderChatHistory ||
        !chatHistoryHasMore ||
        _chatHistoryBeforeCreatedAt == null ||
        _chatHistoryBeforeSource == null ||
        _chatHistoryBeforeId == null) {
      return false;
    }

    final agentId = _scopedAgentId;
    final beforeCreatedAt = _chatHistoryBeforeCreatedAt;
    final beforeSource = _chatHistoryBeforeSource;
    final beforeId = _chatHistoryBeforeId;
    isLoadingOlderChatHistory = true;
    notifyListeners();
    try {
      final history = await _backendClient.fetchChatHistory(
        backendUrl,
        agentId: agentId,
        limit: _chatHistoryPageSize,
        beforeCreatedAt: beforeCreatedAt,
        beforeSource: beforeSource,
        beforeId: beforeId,
      );
      if (agentId != _scopedAgentId) {
        return false;
      }
      final olderMessages = _chatHistoryEntriesFromResponse(history);
      _applyChatHistoryCursor(history);
      if (olderMessages.isEmpty) {
        return false;
      }
      final existingKeys = chatMessages.map(_chatEntryKey).toSet();
      final prepended = olderMessages
          .where((entry) => existingKeys.add(_chatEntryKey(entry)))
          .toList(growable: false);
      if (prepended.isEmpty) {
        return false;
      }
      chatMessages = <ChatEntry>[...prepended, ...chatMessages];
      return true;
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
      return false;
    } finally {
      isLoadingOlderChatHistory = false;
      notifyListeners();
    }
  }

  String _settingString(String key, String fallback, {bool lowercase = false}) {
    final value = settings[key]?.toString().trim() ?? '';
    if (value.isEmpty) {
      return fallback;
    }
    return lowercase ? value.toLowerCase() : value;
  }

  BlockedSenderNotice? get pendingBlockedSenderNotice =>
      _blockedSenderQueue.isEmpty ? null : _blockedSenderQueue.first;

  List<String> get ignoredChats => _ignoredChats.toList();

  static LogEntry _logEntryFromDiagnostic(AppDiagnosticEntry entry) {
    final buffer = StringBuffer(appStrings.arg1Arg25(entry.area, entry.event));
    if (entry.data.isNotEmpty) {
      buffer.write(' ${jsonEncode(entry.data)}');
    }
    if (entry.error != null && entry.error!.trim().isNotEmpty) {
      buffer.write(appStrings.errorArg1(entry.error));
    }
    if (entry.stackTrace != null && entry.stackTrace!.trim().isNotEmpty) {
      buffer.write('\n${entry.stackTrace}');
    }
    return LogEntry(
      type: entry.error == null ? 'info' : 'error',
      message: buffer.toString(),
      timestamp: entry.timestamp,
      source: 'flutter',
    );
  }

  void _handleDiagnosticLogEntry(AppDiagnosticEntry entry) {
    final next = <LogEntry>[..._clientLogs, _logEntryFromDiagnostic(entry)];
    _clientLogs = next.length > _maxVisibleLogs
        ? next.sublist(next.length - _maxVisibleLogs)
        : next;
    _rebuildLogs();
    notifyListeners();
  }

  void _rebuildLogs() {
    logs = List<LogEntry>.from(_clientLogs, growable: false);
  }

  Future<void> bootstrap() async {
    _prefs = await SharedPreferences.getInstance();
    await ensureAppLanguageLoaded();
    language = currentAppLanguage;
    _ignoredChats.addAll(
      _prefs?.getStringList('messaging.ignored_chats') ?? <String>[],
    );
    await _desktopCompanion.bootstrap(_prefs!);
    final configured = _configuredBackendUrl.trim();
    final savedBackendUrl = _prefs?.getString('backend_url')?.trim() ?? '';
    backendUrl = configured.isNotEmpty ? _defaultBackendUrl : savedBackendUrl;
    username = _prefs?.getString('username') ?? '';
    password = '';
    _desktopAskOnClose = _prefs?.getBool('desktop.askOnClose') ?? true;
    _desktopKeepRunningOnClose =
        _prefs?.getBool('desktop.keepRunningOnClose') ?? true;
    if (desktopBackground.supported) unawaited(_loadDesktopLoginItem());
    _desktopAssistantHotkeyEnabled =
        _prefs?.getBool('desktop.assistantHotkeyEnabled') ?? true;
    _desktopFirstRunCardDismissed =
        _prefs?.getBool('desktop.firstRunCardDismissed') ?? false;
    _thisComputerOfferDismissed =
        _prefs?.getBool('desktop.thisComputerOfferDismissed') ?? false;
    _composerSendKey = ComposerSendKey.fromName(
      _prefs?.getString(ComposerSendKey.preferenceKey),
    );
    _appThemeMode = ThemeMode.values.firstWhere(
      (mode) => mode.name == _prefs?.getString('app.themeMode'),
      orElse: () => ThemeMode.system,
    );
    festive.hydrateEnabled(
      parseNeoFestiveEnabled(_prefs?.getBool('app.festiveThemes')),
    );
    _locationTriggersEnabled =
        _prefs?.getBool('mobile.locationTriggersEnabled') ?? true;
    _notificationTriggersEnabled =
        _prefs?.getBool('mobile.notificationTriggersEnabled') ?? true;
    _restoreSelectedSectionFromPrefs();
    final launchLink = takeLaunchAppLink();
    if (launchLink != null) openAppLink(launchLink);
    // A beta build follows beta until the user picks a channel.
    appUpdateChannel =
        (_prefs?.getString('app.update.channel') ?? runtimeReleaseChannel)
                .trim()
                .toLowerCase() ==
            'beta'
        ? 'beta'
        : 'stable';
    appUpdateAutoCheckEnabled =
        _prefs?.getBool('app.update.autoCheckEnabled') ?? true;
    await refreshConnectivityStatus();
    if (_connectivityPluginAvailable && _connectivitySubscription == null) {
      try {
        _connectivitySubscription = Connectivity().onConnectivityChanged.listen(
          (results) {
            _applyConnectivityResults(results);
          },
          onError: (Object error, StackTrace stackTrace) {
            if (error is MissingPluginException) {
              _handleMissingConnectivityPlugin();
            }
          },
        );
      } on MissingPluginException {
        _handleMissingConnectivityPlugin();
      }
    }

    final savedCookieBackend =
        _prefs?.getString(_sessionCookieBackendPrefsKey)?.trim() ?? '';
    String savedCookie = '';
    try {
      savedCookie =
          (await _secureStorage.read(
            key: _sessionCookieSecureStorageKey,
          ))?.trim() ??
          '';
    } catch (_) {
      savedCookie = '';
    }
    if (savedCookie.isEmpty) {
      // Legacy fallback for older builds; migrate immediately to secure storage.
      savedCookie = _prefs?.getString(_sessionCookiePrefsKey)?.trim() ?? '';
      if (savedCookie.isNotEmpty) {
        try {
          await _secureStorage.write(
            key: _sessionCookieSecureStorageKey,
            value: savedCookie,
          );
          await _prefs?.remove(_sessionCookiePrefsKey);
        } catch (_) {}
      }
    }
    if (savedCookieBackend == backendUrl && savedCookie.isNotEmpty) {
      _backendClient.restoreSessionCookie(savedCookie);
    } else {
      _backendClient.clearSessionCookie();
    }

    notifyListeners();

    _scheduleAppUpdateChecks();

    if (requiresBackendUrlSetup) {
      isBooting = false;
      errorMessage = null;
      notifyListeners();
      unawaited(discoverBackends());
      _runQueuedPairLink();
      return;
    }

    try {
      final status = await _authStatusStartingLocalBackend();
      hasUser = status['hasUser'] != false;
      signupKeyRequired = status['signupKeyRequired'] == true;
      serviceEmailConfigured =
          (status['email'] is Map &&
          (status['email'] as Map)['configured'] == true);
      final rawAuthProviders = status['providers'];
      final authProviderRows = rawAuthProviders is List
          ? rawAuthProviders
          : rawAuthProviders is Map
          ? rawAuthProviders.values.toList(growable: false)
          : const <dynamic>[];
      authProviders = authProviderRows
          .whereType<Map<dynamic, dynamic>>()
          .map(AuthProviderCatalogItem.fromJson)
          .toList();

      if (status['authenticated'] == true &&
          status['user'] is Map<String, dynamic>) {
        user = Map<String, dynamic>.from(
          status['user'] as Map<String, dynamic>,
        );
        isAuthenticated = true;
        _syncOnboardingFromAccount();
      }
      if (isAuthenticated) {
        unawaited(refresh());
      }
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
    } finally {
      isBooting = false;
      notifyListeners();
      _runQueuedPairLink();
    }
  }

  /// The local runtime is only launched by the installer and by the platform
  /// autostart hook at the next login, so an app launch in between reaches a
  /// backend that is not listening. Start it and retry once instead of
  /// stranding the user on a sign-in screen that cannot reach anything.
  Future<Map<String, dynamic>> _authStatusStartingLocalBackend() async {
    try {
      return await _backendClient.getAuthStatus(backendUrl);
    } on Object {
      if (!await _startLocalBackend()) {
        rethrow;
      }
      return _backendClient.getAuthStatus(backendUrl);
    }
  }

  /// Returns whether the backend this app points at is now running locally.
  Future<bool> _startLocalBackend() async {
    if (!_supportsDesktopShell) {
      return false;
    }
    final target = Uri.tryParse(_normalizeBackendUrl(backendUrl));
    if (target == null) {
      return false;
    }
    try {
      final manager = LocalRuntimeManager();
      final status = await manager.inspect();
      if (!status.installed || status.running) {
        return false;
      }
      final local = Uri.tryParse(_normalizeBackendUrl(status.backendUrl ?? ''));
      if (local == null || !_isSameLoopbackBackend(target, local)) {
        return false;
      }
      final started = await manager.runAction(LocalRuntimeAction.start);
      return started.running;
    } on Object catch (error, stackTrace) {
      AppDiagnostics.log(
        'localRuntime',
        'autostart.failed',
        error: error,
        stackTrace: stackTrace,
      );
      return false;
    }
  }

  /// Whether the selected backend is the runtime installed on this computer.
  ///
  /// [runtimeBackendUrl] comes from the local runtime CLI, never from the
  /// network. Both sides must be loopback, so a remote server can never match
  /// this test no matter what address or metadata it reports.
  bool isLocalRuntimeBackend(String? runtimeBackendUrl) {
    final local = Uri.tryParse(_normalizeBackendUrl(runtimeBackendUrl ?? ''));
    final selected = Uri.tryParse(_normalizeBackendUrl(backendUrl));
    if (local == null || selected == null) {
      return false;
    }
    return _isSameLoopbackBackend(selected, local);
  }

  /// The installer and the manual backend field disagree on loopback spelling
  /// (`localhost` vs `127.0.0.1`), so compare the port on loopback hosts.
  bool _isSameLoopbackBackend(Uri left, Uri right) {
    const loopbackHosts = <String>{'localhost', '127.0.0.1', '::1'};
    return loopbackHosts.contains(left.host.toLowerCase()) &&
        loopbackHosts.contains(right.host.toLowerCase()) &&
        left.port == right.port;
  }

  Future<void> refreshConnectivityStatus() async {
    if (!_connectivityPluginAvailable) {
      if (!networkStatusKnown || !hasNetworkConnection) {
        networkStatusKnown = true;
        hasNetworkConnection = true;
        notifyListeners();
      }
      return;
    }
    try {
      final results = await Connectivity().checkConnectivity();
      _applyConnectivityResults(results);
    } on MissingPluginException {
      _handleMissingConnectivityPlugin();
    } catch (_) {
      if (!networkStatusKnown) {
        networkStatusKnown = true;
        hasNetworkConnection = true;
        notifyListeners();
      }
    }
  }

  void _applyConnectivityResults(List<ConnectivityResult> results) {
    final connected = results.any(
      (result) => result != ConnectivityResult.none,
    );
    final changed = !networkStatusKnown || connected != hasNetworkConnection;
    networkStatusKnown = true;
    hasNetworkConnection = connected;
    if (changed) {
      notifyListeners();
    }
  }

  void _handleMissingConnectivityPlugin() {
    _connectivityPluginAvailable = false;
    unawaited(_connectivitySubscription?.cancel());
    _connectivitySubscription = null;
    if (!networkStatusKnown || !hasNetworkConnection) {
      networkStatusKnown = true;
      hasNetworkConnection = true;
      notifyListeners();
    }
  }

  Future<void> setAppUpdateChannel(String channel) async {
    final normalized = channel.trim().toLowerCase() == 'beta'
        ? 'beta'
        : 'stable';
    if (appUpdateChannel == normalized) {
      return;
    }
    appUpdateChannel = normalized;
    await _prefs?.setString('app.update.channel', normalized);
    notifyListeners();
    unawaited(appUpdater.check(channel: normalized));
  }

  Future<void> setAppUpdateAutoCheckEnabled(bool enabled) async {
    appUpdateAutoCheckEnabled = enabled;
    await _prefs?.setBool('app.update.autoCheckEnabled', enabled);
    _scheduleAppUpdateChecks();
    notifyListeners();
  }

  /// Checks now and every few hours after: the desktop app can stay in the
  /// tray for days.
  void _scheduleAppUpdateChecks() {
    if (appUpdateAutoCheckEnabled) {
      appUpdater.checkAutomatically(() => appUpdateChannel);
    } else {
      appUpdater.stopAutomaticChecks();
    }
  }

  Future<Map<String, dynamic>> testCliRuntime() =>
      _backendClient.testCli(backendUrl);

  Future<void> discoverBackends() async {
    if (isDiscoveringBackends || kIsWeb) return;
    isDiscoveringBackends = true;
    backendDiscoveryErrorMessage = null;
    notifyListeners();
    try {
      discoveredBackends = await _backendDiscoveryService.discover();
    } catch (_) {
      backendDiscoveryErrorMessage =
          appStrings.localNeoagentDiscoveryIsTemporarilyUnavailable;
    } finally {
      isDiscoveringBackends = false;
      notifyListeners();
    }
  }

  Future<bool> saveBackendUrl(
    String rawValue, {
    String? setupClaimToken,
  }) async {
    var normalized = _normalizeBackendUrl(rawValue);
    if (normalized.isEmpty) {
      errorMessage = appStrings.enterTheAddressOfANeoagent;
      notifyListeners();
      return false;
    }

    isSavingBackendUrl = true;
    errorMessage = null;
    notifyListeners();

    try {
      normalized = await _probeBackend(rawValue, normalized);
      await _prefs?.setString('backend_url', normalized);
      if (backendUrl != normalized) {
        _backendClient.clearSessionCookie();
        await _prefs?.remove(_sessionCookiePrefsKey);
        await _prefs?.remove(_sessionCookieBackendPrefsKey);
        try {
          await _secureStorage.delete(key: _sessionCookieSecureStorageKey);
        } catch (_) {}
      }
      backendUrl = normalized;
      isBooting = true;
      notifyListeners();
      await bootstrap();
      final claimToken = setupClaimToken?.trim() ?? '';
      if (claimToken.isNotEmpty) {
        await _backendClient.exchangeSetupClaim(
          baseUrl: normalized,
          token: claimToken,
        );
        final pendingSessionCookie = _backendClient.sessionCookie?.trim() ?? '';
        if (pendingSessionCookie.isNotEmpty) {
          try {
            await _secureStorage.write(
              key: _sessionCookieSecureStorageKey,
              value: pendingSessionCookie,
            );
            await _prefs?.setString(_sessionCookieBackendPrefsKey, normalized);
          } catch (_) {}
        }
      }
      return true;
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
      return false;
    } finally {
      isSavingBackendUrl = false;
      if (requiresBackendUrlSetup) {
        isBooting = false;
      }
      notifyListeners();
    }
  }

  String _normalizeBackendUrl(String rawValue) => normalizeBackendUrl(rawValue);

  /// Probes the typed server and returns the address that answered. When the
  /// user typed no scheme and the guessed https:// fails its TLS handshake,
  /// plain http:// is tried once — an explicit https:// is never downgraded.
  Future<String> _probeBackend(String rawValue, String normalized) async {
    try {
      await _backendClient.probeServer(normalized);
      return normalized;
    } on BackendException catch (error) {
      if (error.code != BackendException.tlsHandshakeFailed ||
          !backendUrlSchemeWasInferred(rawValue) ||
          !normalized.startsWith('https://')) {
        rethrow;
      }
    }
    final plain = normalized.replaceFirst('https://', 'http://');
    try {
      await _backendClient.probeServer(plain);
    } on BackendException catch (error) {
      if (error.code == BackendException.notNeoAgentServer) {
        rethrow;
      }
      throw BackendException(
        appStrings.authNoHttpsOrHttpArg1(Uri.parse(normalized).host),
        code: BackendException.tlsHandshakeFailed,
      );
    }
    return plain;
  }

  /// Native builds whose server address the user entered (not one baked in
  /// at build time) can switch to another server from the sign-in screen.
  bool get canChangeBackend => !kIsWeb && _configuredBackendUrl.trim().isEmpty;

  /// Forgets the saved server and its session and returns to server setup.
  Future<void> changeBackend() async {
    _authCycle += 1;
    _clearAuthenticatedState();
    _backendClient.clearSessionCookie();
    backendUrl = '';
    await _prefs?.remove('backend_url');
    await _persistCredentials();
    notifyListeners();
    unawaited(discoverBackends());
  }

  Map<String, dynamic> _qrLoginClientMetadata() {
    final platformLabel = switch (true) {
      _ when kIsWeb => appStrings.webBrowser,
      _ when defaultTargetPlatform == TargetPlatform.android =>
        appStrings.androidApp,
      _ when defaultTargetPlatform == TargetPlatform.iOS =>
        appStrings.iphoneApp,
      _ when defaultTargetPlatform == TargetPlatform.macOS =>
        appStrings.macosApp,
      _ when defaultTargetPlatform == TargetPlatform.windows =>
        appStrings.windowsApp,
      _ when defaultTargetPlatform == TargetPlatform.linux =>
        appStrings.linuxApp,
      _ => appStrings.neoagentApp,
    };
    final deviceClass = switch (true) {
      _ when kIsWeb => 'desktop',
      _
          when defaultTargetPlatform == TargetPlatform.android ||
              defaultTargetPlatform == TargetPlatform.iOS =>
        'mobile',
      _
          when defaultTargetPlatform == TargetPlatform.macOS ||
              defaultTargetPlatform == TargetPlatform.windows ||
              defaultTargetPlatform == TargetPlatform.linux =>
        'desktop',
      _ => 'unknown',
    };
    return <String, dynamic>{
      'deviceLabel': platformLabel,
      'platformLabel': platformLabel,
      'browserLabel': kIsWeb ? 'Browser' : appStrings.flutterApp,
      'deviceClass': deviceClass,
      'platform': kIsWeb ? 'web' : defaultTargetPlatform.name,
      'appMode': appMode.name,
    };
  }

  /// Pauses status checks while the QR code is hidden.
  void pauseQrLoginPolling() => _qrPolling.pause();

  void _clearQrLoginChallenge() {
    _qrPolling.pause();
    qrLoginChallenge = null;
    qrLoginScan = null;
    qrLoginErrorMessage = null;
  }

  void _ensureQrLoginPolling({bool fresh = false}) {
    if (qrLoginChallenge?.isUsable == true && !isAuthenticated) {
      _qrPolling.start(fresh: fresh);
    } else {
      _qrPolling.pause();
    }
  }

  Future<void> prepareQrLoginChallenge({bool force = false}) async {
    if (requiresBackendUrlSetup || isAuthenticated || isAwaitingTwoFactor) {
      _clearQrLoginChallenge();
      notifyListeners();
      return;
    }
    if (isPreparingQrLogin) return;
    final current = qrLoginChallenge;
    if (!force && current != null && current.isUsable && !current.isExpired) {
      _ensureQrLoginPolling();
      return;
    }

    isPreparingQrLogin = true;
    qrLoginErrorMessage = null;
    if (force) {
      qrLoginChallenge = null;
    }
    qrLoginScan = null;
    notifyListeners();

    try {
      final response = await _backendClient.createQrLoginChallenge(
        baseUrl: backendUrl,
        requestMetadata: _qrLoginClientMetadata(),
      );
      final challenge = QrLoginChallenge.fromJson(response);
      if (!challenge.isUsable) {
        throw Exception(appStrings.qrLoginCouldNotBeStarted);
      }
      qrLoginChallenge = challenge;
      qrLoginErrorMessage = null;
      _ensureQrLoginPolling(fresh: true);
    } catch (error) {
      _clearQrLoginChallenge();
      qrLoginErrorMessage = _qrLoginErrorMessage(error);
    } finally {
      isPreparingQrLogin = false;
      notifyListeners();
    }
  }

  String _qrLoginErrorMessage(Object error) {
    if (error is BackendException && error.statusCode == 429) {
      return appStrings.authQrRateLimited;
    }
    return _friendlyErrorMessage(error);
  }

  /// Returns whether the status check reached the server, or null when it
  /// was skipped or its code was replaced while it waited.
  Future<bool?> _pollQrLoginChallenge() async {
    final challenge = qrLoginChallenge;
    if (challenge == null ||
        !challenge.isUsable ||
        _qrLoginPollingChallengeId == challenge.challengeId) {
      return null;
    }
    _qrLoginPollingChallengeId = challenge.challengeId;
    try {
      final status = await _backendClient.getQrLoginChallengeStatus(
        baseUrl: backendUrl,
        challengeId: challenge.challengeId,
        pollToken: challenge.pollToken,
        knownStatus: qrLoginScan != null ? 'scanned' : 'pending',
      );
      if (qrLoginChallenge?.challengeId != challenge.challengeId) return null;
      _qrLoginServerHoldsPolls = status['longPoll'] == true;
      if (qrLoginErrorMessage != null) {
        qrLoginErrorMessage = null;
        notifyListeners();
      }
      final nextStatus = status['status']?.toString() ?? 'pending';
      if (nextStatus == 'approved') {
        await _claimQrLoginChallenge(challenge);
        return true;
      }
      if (nextStatus == 'scanned') {
        if (qrLoginScan == null) {
          qrLoginScan = QrLoginScan.fromStatus(status);
          notifyListeners();
        }
        return true;
      }
      if (nextStatus == 'declined') {
        await prepareQrLoginChallenge(force: true);
        qrLoginErrorMessage = appStrings.qrLoginDeclinedOnPhone;
        notifyListeners();
        return true;
      }
      if (nextStatus == 'expired' || nextStatus == 'claimed') {
        await prepareQrLoginChallenge(force: true);
      }
      return true;
    } catch (error) {
      if (qrLoginChallenge?.challengeId != challenge.challengeId) return null;
      qrLoginErrorMessage = _qrLoginErrorMessage(error);
      notifyListeners();
      return false;
    } finally {
      if (_qrLoginPollingChallengeId == challenge.challengeId) {
        _qrLoginPollingChallengeId = null;
      }
    }
  }

  Future<void> _claimQrLoginChallenge(QrLoginChallenge challenge) async {
    try {
      final response = await _backendClient.claimQrLoginChallenge(
        baseUrl: backendUrl,
        challengeId: challenge.challengeId,
        pollToken: challenge.pollToken,
      );
      _clearQrLoginChallenge();
      await _completeAuthenticatedResponse(
        response,
        retentionErrorMessage: appStrings.qrLoginCompletedButNeoagentCould,
        authMethod: 'qr',
      );
    } catch (error) {
      final message = _friendlyErrorMessage(error);
      qrLoginErrorMessage = message;
      final loweredMessage = message.toLowerCase();
      if (loweredMessage.contains('expired') ||
          loweredMessage.contains('abgelaufen') ||
          loweredMessage.contains(appStrings.alreadyUsed.toLowerCase())) {
        await prepareQrLoginChallenge(force: true);
      } else {
        notifyListeners();
      }
    }
  }

  /// Signs this device in with a pairing code a signed-in screen showed
  /// (Settings › Sign-in & security › Pair a phone), switching to the code's
  /// server first where this build may.
  Future<void> pairWithLink(PairingLinkData link) async {
    if (isBooting) {
      // Opened from a link at launch: wait for the saved session and server.
      _queuedPairLink = link;
      return;
    }
    if (isAuthenticating || isAuthenticated) return;
    final server = _normalizeBackendUrl(link.server.toString());
    if (server != _normalizeBackendUrl(backendUrl)) {
      if (backendUrl.isNotEmpty && !canChangeBackend) {
        errorMessage = appStrings.thisCodeBelongsToADifferent(server);
        notifyListeners();
        return;
      }
      if (!await saveBackendUrl(server)) return;
      if (isAuthenticated) return;
    }
    isAuthenticating = true;
    errorMessage = null;
    authInfoMessage = null;
    notifyListeners();
    try {
      final response = await _backendClient.redeemPairing(
        baseUrl: backendUrl,
        code: link.code,
        deviceName: _qrLoginClientMetadata()['deviceLabel']?.toString() ?? '',
      );
      await _completeAuthenticatedResponse(
        response,
        retentionErrorMessage: appStrings.qrLoginCompletedButNeoagentCould,
        authMethod: 'qr',
      );
    } catch (error) {
      _setAuthError(error);
    } finally {
      isAuthenticating = false;
      notifyListeners();
    }
  }

  PairingLinkData? _queuedPairLink;

  void _runQueuedPairLink() {
    final link = _queuedPairLink;
    _queuedPairLink = null;
    if (link != null) unawaited(pairWithLink(link));
  }

  /// [error] as the reader should see it (see error_text.dart).
  String friendlyError(Object error) => _friendlyErrorMessage(error);

  /// A pairing code for the Pair a phone dialog.
  Future<PairingTicket> startPairing() async =>
      PairingTicket.fromJson(await _backendClient.startPairing(backendUrl));

  Future<PairingStatus> pairingStatus(String code) async =>
      PairingStatus.fromJson(
        await _backendClient.pairingStatus(backendUrl, code),
      );

  Future<QrLoginApprovalPreview> resolveQrLoginApproval(
    QrLoginScanPayload payload,
  ) async {
    final response = await _backendClient.resolveQrLoginChallenge(
      baseUrl: backendUrl,
      challengeId: payload.challengeId,
      secret: payload.secret,
      scannerMetadata: _qrLoginClientMetadata(),
    );
    return QrLoginApprovalPreview.fromJson(response);
  }

  /// Tells the waiting screen this phone said no, so it stops waiting.
  Future<void> declineQrLogin(QrLoginScanPayload payload) async {
    try {
      await _backendClient.declineQrLoginChallenge(
        baseUrl: backendUrl,
        challengeId: payload.challengeId,
        secret: payload.secret,
      );
    } on Object {
      // The request expires on its own; the waiting screen then moves on.
    }
  }

  /// Gives up on a scanned code and shows a fresh one, so an approval the
  /// phone sends late cannot sign this screen in behind the user's back.
  Future<void> cancelQrLoginScan() async {
    final challenge = qrLoginChallenge;
    if (challenge != null) {
      try {
        await _backendClient.cancelQrLoginChallenge(
          baseUrl: backendUrl,
          challengeId: challenge.challengeId,
          pollToken: challenge.pollToken,
        );
      } on Object {
        // A fresh code replaces it either way; the old one expires.
      }
    }
    await prepareQrLoginChallenge(force: true);
  }

  Future<QrLoginApprovalPreview> approveQrLogin(
    QrLoginScanPayload payload,
  ) async {
    isApprovingQrLogin = true;
    errorMessage = null;
    notifyListeners();
    try {
      final response = await _backendClient.approveQrLoginChallenge(
        baseUrl: backendUrl,
        challengeId: payload.challengeId,
        secret: payload.secret,
        approvalMetadata: _qrLoginClientMetadata(),
      );
      return QrLoginApprovalPreview.fromJson(response);
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
      rethrow;
    } finally {
      isApprovingQrLogin = false;
      notifyListeners();
    }
  }

  Future<void> _completeAuthenticatedResponse(
    Map<String, dynamic> response, {
    String? fallbackUsername,
    String? retentionErrorMessage,
    bool isRegistration = false,
    String authMethod = 'password',
  }) async {
    user = Map<String, dynamic>.from(
      response['user'] as Map<dynamic, dynamic>? ??
          <String, dynamic>{
            if (fallbackUsername != null && fallbackUsername.trim().isNotEmpty)
              'username': fallbackUsername.trim(),
          },
    );
    hasUser = true;
    isAuthenticated = true;
    isAwaitingTwoFactor = false;
    pendingProviderRegistrationState = null;
    pendingRegistrationProvider = '';
    pendingTwoFactorUsername = '';
    password = '';
    if (_draftHeldForUserId != null &&
        _draftHeldForUserId != user?['id']?.toString()) {
      _pendingChatDraft = null;
    }
    _draftHeldForUserId = null;

    _syncOnboardingFromAccount();

    _clearQrLoginChallenge();
    await _persistCredentials();
    await refresh();
    if (!isAuthenticated && retentionErrorMessage != null) {
      errorMessage = retentionErrorMessage;
    }
  }

  Future<void> login({
    required String username,
    required String password,
  }) async {
    this.username = username.trim();
    this.password = password;
    await _authenticate(register: false);
  }

  Future<void> register({
    required String username,
    required String email,
    required String password,
    String? signupKey,
  }) async {
    this.username = username.trim();
    this.email = email.trim();
    this.password = password;
    await _authenticate(register: true, signupKey: signupKey);
  }

  /// Whether [key] can still create an account. On failure the reason is the
  /// inline error, under [authErrorCode].
  Future<bool> checkSignupKey(String key) async {
    isAuthenticating = true;
    errorMessage = null;
    authInfoMessage = null;
    notifyListeners();
    try {
      await _backendClient.checkSignupKey(baseUrl: backendUrl, key: key);
      return true;
    } catch (error) {
      _setAuthError(error);
      return false;
    } finally {
      isAuthenticating = false;
      notifyListeners();
    }
  }

  void _setAuthError(Object error) {
    errorMessage = _friendlyErrorMessage(error);
    _authErrorCode = error is BackendException ? error.code : null;
    _authErrorMessage = errorMessage;
  }

  void cancelProviderRegistration() {
    pendingProviderRegistrationState = null;
    pendingRegistrationProvider = '';
    clearInlineError();
    notifyListeners();
  }

  Future<void> completeProviderRegistration(String username) async {
    final state = pendingProviderRegistrationState;
    if (state == null || isAuthenticating) return;
    isAuthenticating = true;
    clearInlineError();
    notifyListeners();
    try {
      await _backendClient.finishProviderRegistration(
        baseUrl: backendUrl,
        state: state,
        username: username.trim(),
      );
      final response = await _backendClient.completeProviderAuth(
        baseUrl: backendUrl,
        state: state,
      );
      pendingProviderRegistrationState = null;
      pendingRegistrationProvider = '';
      await _completeAuthenticatedResponse(
        response,
        isRegistration: true,
        authMethod: 'oauth',
        retentionErrorMessage: appStrings.signInCompletedButNeoagentCould,
      );
    } catch (error) {
      _setAuthError(error);
      if (error is BackendException &&
          (error.statusCode == 404 || error.statusCode == 403)) {
        pendingProviderRegistrationState = null;
        pendingRegistrationProvider = '';
      }
    } finally {
      isAuthenticating = false;
      notifyListeners();
    }
  }

  Future<void> authenticateWithProvider({
    required String provider,
    required bool register,
    String? signupKey,
  }) async {
    isAuthenticating = true;
    errorMessage = null;
    authInfoMessage = null;
    notifyListeners();

    try {
      final begin = await _backendClient.beginProviderAuth(
        baseUrl: backendUrl,
        provider: provider,
        mode: register ? 'register' : 'login',
        signupKey: signupKey,
      );
      final url = begin['url']?.toString();
      final state = begin['state']?.toString();
      if (url == null || state == null || url.isEmpty || state.isEmpty) {
        throw Exception(appStrings.providerSignInCouldNotBe);
      }
      final launchResult = await _oauthLauncher.launch(
        url: url,
        provider: provider,
      );
      if (!launchResult.launched) {
        throw Exception(
          launchResult.error ?? appStrings.couldNotOpenTheProviderSign,
        );
      }
      final response = await _pollForProviderAuthCompletion(
        state,
        isActive: () => isAuthenticating,
      );
      if (response['requiresUsername'] == true) {
        pendingProviderRegistrationState = state;
        pendingRegistrationProvider = provider;
        return;
      }
      if (response['requiresTwoFactor'] == true) {
        final responseUser =
            response['user'] as Map<dynamic, dynamic>? ??
            const <dynamic, dynamic>{};
        pendingTwoFactorUsername = responseUser['username']?.toString() ?? '';
        isAwaitingTwoFactor = true;
        isAuthenticated = false;
        password = '';
        await _persistCredentials();
        return;
      }
      await _completeAuthenticatedResponse(
        response,
        isRegistration: register,
        authMethod: 'oauth',
        retentionErrorMessage: appStrings.signInCompletedButNeoagentCould,
      );
    } catch (error) {
      _setAuthError(error);
      isAuthenticated = false;
    } finally {
      isAuthenticating = false;
      notifyListeners();
    }
  }

  Future<void> completeTwoFactorLogin({required String code}) async {
    isAuthenticating = true;
    errorMessage = null;
    authInfoMessage = null;
    notifyListeners();

    try {
      final response = await _backendClient.completeTwoFactorLogin(
        baseUrl: backendUrl,
        code: code.trim(),
      );
      await _completeAuthenticatedResponse(
        response,
        fallbackUsername: pendingTwoFactorUsername,
        authMethod: 'two_factor',
        retentionErrorMessage: appStrings.twoFactorSignInCompletedBut,
      );
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
      isAuthenticated = false;
      // The pending sign-in is gone server-side; only a fresh password
      // sign-in can start a new challenge.
      if (error is BackendException &&
          error.message.toLowerCase().contains(
            'two-factor challenge expired',
          )) {
        isAwaitingTwoFactor = false;
        pendingTwoFactorUsername = '';
      }
    } finally {
      isAuthenticating = false;
      notifyListeners();
    }
  }

  Future<bool> requestPasswordReset(String account) async {
    isAuthenticating = true;
    errorMessage = null;
    authInfoMessage = null;
    notifyListeners();
    try {
      final response = await _backendClient.requestPasswordReset(
        baseUrl: backendUrl,
        account: account.trim(),
      );
      authInfoMessage =
          response['message']?.toString() ??
          appStrings.ifThatAccountHasAConfirmed;
      return true;
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
      return false;
    } finally {
      isAuthenticating = false;
      notifyListeners();
    }
  }

  void cancelTwoFactorLogin() {
    isAwaitingTwoFactor = false;
    pendingTwoFactorUsername = '';
    password = '';
    notifyListeners();
  }

  Future<void> _authenticate({
    required bool register,
    String? signupKey,
    bool silent = false,
  }) async {
    isAuthenticating = true;
    errorMessage = null;
    authInfoMessage = null;
    if (!silent) {
      notifyListeners();
    }

    try {
      final response = register
          ? await _backendClient.register(
              baseUrl: backendUrl,
              username: username,
              email: email,
              password: password,
              signupKey: signupKey,
            )
          : await _backendClient.login(
              baseUrl: backendUrl,
              username: username,
              password: password,
            );
      if (response['requiresTwoFactor'] == true) {
        pendingTwoFactorUsername = username;
        isAwaitingTwoFactor = true;
        isAuthenticated = false;
        password = '';
        await _persistCredentials();
        return;
      }
      if (response['requiresEmailConfirmation'] == true) {
        hasUser = true;
        isAuthenticated = false;
        isAwaitingTwoFactor = false;
        pendingTwoFactorUsername = '';
        password = '';
        authInfoMessage =
            response['message']?.toString() ??
            appStrings.checkYourEmailToConfirmYour;
        await _persistCredentials();
        return;
      }
      await _completeAuthenticatedResponse(
        response,
        fallbackUsername: username,
        isRegistration: register,
        authMethod: 'password',
        retentionErrorMessage: appStrings.signInCompletedButNeoagentCould2,
      );
    } catch (error) {
      _setAuthError(error);
      isAuthenticated = false;
    } finally {
      isAuthenticating = false;
      notifyListeners();
    }
  }

  Future<void> logout() async {
    TechnicalErrorDetails.clear();
    final logoutFuture = _backendClient.logout(backendUrl);
    _authCycle += 1;
    _clearAuthenticatedState();
    isAuthenticating = true;
    notifyListeners();

    try {
      await logoutFuture;
    } catch (_) {}
    await _persistCredentials();
    isAuthenticating = false;
    notifyListeners();
  }

  /// The onboarding page to reopen on, so a reload or restart resumes where
  /// the person left off instead of replaying the intro.
  /// Stored by page name; null before the first page was left.
  String? get onboardingResumePage =>
      _prefs?.getString(_onboardingStepPrefsKey);

  /// Per account, so a second person signing in on this device starts fresh.
  String get _onboardingStepPrefsKey => 'onboarding.step.${user?['id'] ?? ''}';

  void rememberOnboardingPage(String page) {
    unawaited(_prefs?.setString(_onboardingStepPrefsKey, page));
  }

  /// Marks onboarding complete on the server. Onboarding stays on screen until
  /// the server confirms, so a failure leaves the person on the last step with
  /// [onboardingCompletionError] instead of restarting the flow.
  Future<void> dismissOnboarding() async {
    if (isCompletingOnboarding) return;
    isCompletingOnboarding = true;
    onboardingCompletionError = null;
    notifyListeners();
    try {
      await _backendClient.completeOnboarding(backendUrl);
      _onboardingCompletedLocally = true;
      if (isAuthenticated && user != null) {
        user!['hasCompletedOnboarding'] = true;
      }
      _onboardingManuallyReopened = false;
      showOnboarding = false;
      errorMessage = null;
      unawaited(_prefs?.remove(_onboardingStepPrefsKey));
    } catch (error) {
      onboardingCompletionError = _friendlyErrorMessage(error);
    } finally {
      isCompletingOnboarding = false;
      notifyListeners();
    }
  }

  void reopenOnboarding() {
    _onboardingManuallyReopened = true;
    showOnboarding = true;
    notifyListeners();
  }

  bool _userHasCompletedOnboarding(Map<String, dynamic>? account) {
    final raw = account?['hasCompletedOnboarding'];
    return raw == true || raw == 1 || raw == '1' || raw == 'true';
  }

  void _syncOnboardingFromAccount() {
    // A refresh that fetched the account before completion was confirmed
    // carries a stale flag; the in-flight or confirmed completion wins.
    if (isCompletingOnboarding) return;
    if (_onboardingCompletedLocally && user != null) {
      user!['hasCompletedOnboarding'] = true;
    }
    final hasCompletedOnboarding = _userHasCompletedOnboarding(user);
    if (hasCompletedOnboarding) {
      if (!_onboardingManuallyReopened) {
        showOnboarding = false;
      }
      return;
    }
    _onboardingManuallyReopened = false;
    showOnboarding = true;
  }

  void _clearAuthenticatedState() {
    unawaited(BackgroundKeepAlive.stop());
    _disconnectSocket();
    _clearQrLoginChallenge();
    isAuthenticated = false;
    isRefreshing = false;
    isSwitchingAgent = false;
    hasLoadedInitialData = false;
    showOnboarding = false;
    _onboardingManuallyReopened = false;
    _onboardingCompletedLocally = false;
    onboardingCompletionError = null;
    aiModelsUnavailable = false;
    adminReturnToChat = false;
    _pendingAdminTab = null;
    _busyMessagingPlatformKeys.clear();
    _busyComputerDeviceIds.clear();
    computerDevices = const <ComputerDeviceEntry>[];
    computerDefaultTarget = 'cloud';
    computerSelectedDeviceId = null;
    computerLeases = const <String, dynamic>{};
    cloudSandbox = const CloudSandbox();
    isAwaitingTwoFactor = false;
    pendingProviderRegistrationState = null;
    pendingRegistrationProvider = '';
    pendingTwoFactorUsername = '';
    errorMessage = null;
    authInfoMessage = null;
    user = null;
    accountTwoFactor = const <String, dynamic>{};
    usageAndLimits = null;
    accessSummary = null;
    linkedAuthProviders = const <LinkedAuthProviderItem>[];
    accountSecurityKeys = const <SecurityKeyItem>[];
    sharesUsageData = false;
    usageDataSharingSince = null;
    settings = const <String, dynamic>{};
    behaviorConfig = const <String, dynamic>{};
    chatMessages = const <ChatEntry>[];
    _resetChatHistoryPagination();
    agentProfiles = const <AgentProfile>[];
    agentTasks = const <AgentTask>[];
    agentCreationPolicy = 'require_approval';
    approvalMode = 'manual';
    smartApprovalAvailable = false;
    selectedAgentId = null;
    unawaited(_persistSelectedAgentId(null));
    supportedModels = const <ModelMeta>[];
    systemOneModels = const <ModelMeta>[];
    aiProviders = const <AiProviderMeta>[];
    recentRuns = const <RunSummary>[];
    _runTree.clear();
    tokenUsage = null;
    _clientLogs = const <LogEntry>[];
    logs = const <LogEntry>[];
    messagingStatuses = const <String, MessagingPlatformStatus>{};
    messagingMessages = const <MessagingMessage>[];
    messagingAccessCatalogs = const <String, MessagingAccessCatalog>{};
    pendingMessagingQr = null;
    connectingMessagingQrPlatform = null;
    _messagingQrRevision += 1;
    sharedMessagingOptions = const <String, SharedMessagingOption>{};
    sharedMessagingLinkFailure = null;
    final approval = pendingApproval;
    if (approval != null) {
      unawaited(
        _AppNotificationService.cancelApprovalNotification(approval.approvalId),
      );
    }
    pendingApproval = null;
    approvalSheetDismissedId = null;
    _blockedSenderQueue.clear();
    skills = const <SkillItem>[];
    customIntegrationsEnabled = false;
    hubPackages = const <HubPackage>[];
    officialIntegrations = const <OfficialIntegrationItem>[];
    setupProfile = 'quick';
    setupComplete = true;
    setupOpenSections = const <String>[];
    memoryOverview = const MemoryOverview();
    memories = const <MemoryItem>[];
    memoryRecallResults = const <MemoryItem>[];
    memoryConversations = const <ConversationItem>[];
    taskItems = const <TaskItem>[];
    taskBlocks = TaskBlocks.empty;
    _taskBlocksFor = null;
    mcpServers = const <McpServerItem>[];
    a2a = A2AOverview.empty;
    rooms = const <RoomItem>[];
    _leaveRoom();
    _computerRuntimeByProvider.clear();
    _computerRuntime = const <String, dynamic>{'state': 'stopped'};
    teachRuntime = const <String, dynamic>{'status': 'idle'};
    computerDisplayUrl = null;
    computerTerminalOutput = '';
    computerBrowserRuntime = const <String, dynamic>{};
    computerBrowserScreenshotPath = null;
    socialReachStatus = const <String, dynamic>{};
    webShares = const <String, dynamic>{};
    workspaceCurrentPath = '';
    workspaceSelectedFilePath = null;
    workspaceEditorContent = '';
    workspaceEntries = const <Map<String, dynamic>>[];
    androidRuntime = const <String, dynamic>{};
    androidInstalledApps = const <String>[];
    androidUiPreview = const <Map<String, dynamic>>[];
    androidScreenshotPath = null;
    androidLastResult = null;
    androidUiDumpPath = null;
    versionInfo = null;
    backendHealthStatus = null;
    activeRun = null;
    isSendingMessage = false;
    _pendingManualTaskRuns.clear();
    _manualRunCooldowns.clear();
    _ensureManualRunCooldownTicker();
    _addingTaskRecommendations.clear();
    _busyOfficialIntegrationKeys.clear();
    _liveMemorySweeps.clear();
    _pendingSharedChatAttachments = const <SharedChatAttachment>[];
    byokProviders = const <Map<String, dynamic>>[];
    _backgroundRunIds.clear();
    _detachedChatRunIds.clear();
    _voiceRunIds.clear();
    _failedForegroundRunId = null;
    runsRefreshedAt = null;
    settingsSaveError = null;
    toolEvents = const <ToolEventItem>[];
    streamingAssistant = '';
    selectedSection = AppSection.chat;
    unawaited(
      _prefs?.setString(_selectedSectionPrefsKey, AppSection.chat.name),
    );
    unawaited(_syncDesktopCompanionSession());
    _pendingChatDraft = null;
    _draftHeldForUserId = null;
    _runDetailsCache.clear();
    unawaited(
      _healthBridge.configureBackgroundSync(
        enabled: false,
        backendUrl: backendUrl,
        sessionCookie: '',
      ),
    );
    unawaited(phoneSync.pause());
  }

  Future<void> _persistCredentials() async {
    await _prefs?.setString('username', username);
    await _prefs?.remove('password');
    final sessionCookie = _backendClient.sessionCookie?.trim() ?? '';
    final shouldPersistSession = isAuthenticated && sessionCookie.isNotEmpty;
    if (shouldPersistSession) {
      var storedSecurely = false;
      try {
        await _secureStorage.write(
          key: _sessionCookieSecureStorageKey,
          value: sessionCookie,
        );
        storedSecurely = true;
      } catch (_) {}
      if (storedSecurely) {
        await _prefs?.remove(_sessionCookiePrefsKey);
      } else {
        await _prefs?.setString(_sessionCookiePrefsKey, sessionCookie);
      }
      await _prefs?.setString(_sessionCookieBackendPrefsKey, backendUrl);
      await _syncDesktopCompanionSession();
      return;
    }
    await _prefs?.remove(_sessionCookiePrefsKey);
    await _prefs?.remove(_sessionCookieBackendPrefsKey);
    try {
      await _secureStorage.delete(key: _sessionCookieSecureStorageKey);
    } catch (_) {}
    await _syncDesktopCompanionSession();
  }

  bool _lastCompanionConnected = false;

  void _setComputerRuntime(Map<String, dynamic> incoming) {
    final snapshot = Map<String, dynamic>.from(incoming);
    final provider = switch (snapshot['provider']) {
      'local' => 'local',
      CloudSandbox.target => CloudSandbox.target,
      _ => 'cloud',
    };
    _computerRuntimeByProvider[provider] = snapshot;
    _computerRuntime = snapshot;
  }

  Map<String, dynamic> computerRuntimeFor(String? target) {
    final provider =
        target == 'local' || target == 'cloud' || target == CloudSandbox.target
        ? target!
        : computerProvider;
    final scoped = _computerRuntimeByProvider[provider];
    if (scoped != null) return scoped;
    if (_computerRuntime['provider']?.toString() == provider) {
      return _computerRuntime;
    }
    return provider == 'cloud'
        ? _computerRuntime
        : <String, dynamic>{'state': 'stopped', 'provider': provider};
  }

  void _onDesktopCompanionChanged() {
    final connected = _desktopCompanion.connected;
    if (connected) {
      _localDisconnectHoldTimer?.cancel();
      _localDisconnectHoldTimer = null;
      _localDisplayConnected = true;
    } else if (_localDisplayConnected && _localDisconnectHoldTimer == null) {
      _localDisconnectHoldTimer = Timer(const Duration(seconds: 2), () {
        _localDisconnectHoldTimer = null;
        if (!_desktopCompanion.connected) {
          _localDisplayConnected = false;
          notifyListeners();
        }
      });
    }
    notifyListeners();
    if (!isAuthenticated) {
      _lastCompanionConnected = connected;
      return;
    }
    if (connected == _lastCompanionConnected) return;
    _lastCompanionConnected = connected;
    if (connected) {
      unawaited(refreshComputerRuntime(silent: true, deviceTarget: 'local'));
    }
  }

  Future<void> _syncDesktopCompanionSession() {
    return _desktopCompanion.updateSession(
      backendUrl: backendUrl,
      sessionCookie: _backendClient.sessionCookie ?? '',
      authenticated: isAuthenticated,
    );
  }

  Future<void> ensureLocalDeviceConnected() async {
    if (!isAuthenticated || !_desktopCompanion.supported || _prefs == null) {
      return;
    }
    // A phone joins only after its owner turns phone control on.
    if (_desktopCompanion.isPhone && !_desktopCompanion.enabled) return;
    if (!_desktopCompanion.enabled) {
      await _desktopCompanion.setEnabled(true, _prefs!);
    }
    await _syncDesktopCompanionSession();
    await _desktopCompanion.reconnectIfNeeded();
  }

  /// Lends this phone to the agent, or takes it back. Turning it on is the
  /// owner's consent to being seen and touched, so both are granted with it;
  /// Android still asks for its own accessibility switch on top.
  Future<void> setThisPhoneControlEnabled(bool enabled) async {
    if (!_desktopCompanion.isPhone || _prefs == null) return;
    errorMessage = null;
    try {
      if (enabled) {
        for (final key in const <String>['screen', 'input']) {
          await _desktopCompanion.grantPermission(key, _prefs!, remember: true);
        }
        await _desktopCompanion.setEnabled(true, _prefs!);
        await _syncDesktopCompanionSession();
        await _desktopCompanion.refreshLocalStatus();
      } else {
        await _desktopCompanion.setEnabled(false, _prefs!);
      }
      await refreshComputerDevices();
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
    }
    notifyListeners();
  }

  Future<void> handleAppResumed() async {
    if (!isAuthenticated) return;
    await _desktopCompanion.reconnectIfNeeded(force: true);
    _ensureSocketConnected();
    unawaited(refreshComputerRuntime(silent: true));
    unawaited(phoneSync.resume());
  }

  void _restoreSelectedSectionFromPrefs() {
    final rawSection =
        _prefs?.getString(_selectedSectionPrefsKey)?.trim() ?? '';
    if (rawSection.isEmpty) {
      return;
    }

    final restoredSection = AppSection.values.firstWhere(
      (section) => section.name == rawSection,
      orElse: () => AppSection.chat,
    );
    selectedSection = restoredSection;
  }

  void setSelectedSection(AppSection section) {
    if (selectedSection != section) {
      errorMessage = null;
    }
    // The way back to chat only makes sense on the detour itself.
    if (section != AppSection.admin) adminReturnToChat = false;
    selectedSection = section;
    unawaited(_prefs?.setString(_selectedSectionPrefsKey, section.name));
    // A room has several agents but these pages edit one: leave the room
    // for one of its members, so the switcher names whose page this is.
    if (activeRoom case final room?
        when section != AppSection.chat && section.isAgentScoped) {
      final member =
          room.member(selectedAgentId ?? '')?.agentId ??
          room.members.firstOrNull?.agentId ??
          selectedAgentId;
      if (member != null) unawaited(switchAgent(member));
    }
    if (section == AppSection.devices) {
      unawaited(refreshDevices());
    }
    if (section == AppSection.settings) {
      unawaited(refreshAiCatalog());
    }
    notifyListeners();
  }

  /// Opens Admin, on the tab named [tab] when one is given. [returnToChat]
  /// marks a detour from a chat that could not run, so the page offers the
  /// way back once it can.
  void openAdmin({String? tab, bool returnToChat = false}) {
    if (!isAdmin) return;
    _pendingAdminTab = tab;
    adminReturnToChat = returnToChat;
    setSelectedSection(AppSection.admin);
  }

  /// The tab [openAdmin] asked for, once.
  String? takePendingAdminTab() {
    final tab = _pendingAdminTab;
    _pendingAdminTab = null;
    return tab;
  }

  void returnToChatFromAdmin() {
    adminReturnToChat = false;
    setSelectedSection(AppSection.chat);
  }

  /// Opens Settings, on [page] when one is given and otherwise on the page
  /// that was open last. [anchor] scrolls to one setting on that page.
  void openSettings([SettingsPage? page, String? anchor]) {
    if (page != null) {
      settingsPage = page;
      settingsHighlight = anchor == null ? null : SettingsHighlight(anchor);
    }
    setSelectedSection(AppSection.settings);
  }

  void setSettingsPage(SettingsPage? page, {String? anchor}) {
    if (settingsPage == page && anchor == null) return;
    settingsPage = page;
    settingsHighlight = anchor == null ? null : SettingsHighlight(anchor);
    errorMessage = null;
    notifyListeners();
  }

  /// Opens the place [link] points at. Returns false when this app has no
  /// such place, so the caller can open the link elsewhere.
  bool openAppLink(AppLink link) {
    if (link.section == AppSection.settings.name) {
      final page = _visibleSettingsPages()
          .where((candidate) => candidate.name == link.page)
          .firstOrNull;
      openSettings(page, page == null ? null : link.focus);
      return true;
    }
    if (link.section == 'team') {
      openSettings(SettingsPage.team, link.focus);
      return true;
    }
    final section = AppSection.values
        .where((candidate) => candidate.name == link.section)
        .firstOrNull;
    if (section == null) return false;
    if (section == AppSection.integrations) {
      _requestedIntegrationId = link.focus;
    }
    setSelectedSection(section);
    return true;
  }

  void clearRequestedIntegration() {
    _requestedIntegrationId = null;
  }

  /// Opens a link from a message: app links navigate in place, web and mail
  /// links open outside the app.
  void openMessageLink(String href) {
    final uri = Uri.tryParse(href.trim());
    if (uri == null) return;
    final link = AppLink.tryParse(uri);
    if (link != null && openAppLink(link)) return;
    if (const <String>{'https', 'http', 'mailto'}.contains(uri.scheme)) {
      unawaited(
        url_launcher.launchUrl(
          uri,
          mode: url_launcher.LaunchMode.externalApplication,
        ),
      );
    }
  }

  Future<void> resumeRun(String runId) async {
    try {
      await _backendClient.resumeAgentRun(backendUrl, runId);
      await refreshRunsOnly();
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
      notifyListeners();
    }
  }

  Future<void> stopRun(String runId) async {
    try {
      await _backendClient.abortAgentRun(backendUrl, runId);
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
      notifyListeners();
    }
  }

  Future<void> openRunDetails(String runId) async {
    final normalized = runId.trim();
    if (normalized.isEmpty) {
      return;
    }
    _requestedRunFocusId = normalized;
    setSelectedSection(AppSection.runs);
    await refreshRunsOnly();
  }

  void clearRequestedRunFocus(String runId) {
    if (_requestedRunFocusId == runId) {
      _requestedRunFocusId = null;
    }
  }

  void _ensureSelectedAgent() {
    if (agentProfiles.isEmpty) {
      selectedAgentId = null;
      return;
    }
    final selectedExists = agentProfiles.any(
      (agent) => agent.id == selectedAgentId,
    );
    if (selectedExists) {
      unawaited(_persistSelectedAgentId(selectedAgentId));
      return;
    }

    final restoredId = _prefs?.getString(_selectedAgentPrefsKey)?.trim() ?? '';
    if (restoredId.isNotEmpty &&
        agentProfiles.any((agent) => agent.id == restoredId)) {
      selectedAgentId = restoredId;
      return;
    }

    selectedAgentId = agentProfiles
        .firstWhere(
          (agent) => agent.isDefault,
          orElse: () => agentProfiles.first,
        )
        .id;
    unawaited(_persistSelectedAgentId(selectedAgentId));
  }

  Future<void> _persistSelectedAgentId(String? id) async {
    final normalized = id?.trim() ?? '';
    if (normalized.isEmpty) {
      await _prefs?.remove(_selectedAgentPrefsKey);
      return;
    }
    await _prefs?.setString(_selectedAgentPrefsKey, normalized);
  }

  Future<void> switchAgent(String id) async {
    final leavingRoom = activeRoomId != null;
    _leaveRoom();
    if (selectedAgentId == id) {
      if (leavingRoom) notifyListeners();
      return;
    }
    selectedAgentId = id;
    unawaited(_persistSelectedAgentId(id));
    isSwitchingAgent = true;
    chatMessages = const <ChatEntry>[];
    _resetChatHistoryPagination();
    recentRuns = const <RunSummary>[];
    _runTree.clear();
    messagingStatuses = const <String, MessagingPlatformStatus>{};
    messagingMessages = const <MessagingMessage>[];
    messagingAccessCatalogs = const <String, MessagingAccessCatalog>{};
    sharedMessagingOptions = const <String, SharedMessagingOption>{};
    officialIntegrations = const <OfficialIntegrationItem>[];
    memoryOverview = const MemoryOverview();
    memories = const <MemoryItem>[];
    memoryRecallResults = const <MemoryItem>[];
    memoryConversations = const <ConversationItem>[];
    _runDetailsCache.clear();
    notifyListeners();
    await refresh();
    // A later switch owns the flag until its own refresh lands.
    if (selectedAgentId == id && isSwitchingAgent) {
      isSwitchingAgent = false;
      notifyListeners();
    }
  }

  Future<bool> saveAgentProfile({
    String? id,
    required String displayName,
    required String slug,
    String description = '',
    String responsibilities = '',
    String instructions = '',
    String status = 'active',
    bool canDelegate = false,
    bool canBeDelegatedTo = true,
    List<String> delegateTargets = const <String>[],
    Map<String, String> toolRestrictions = const <String, String>{},
  }) async {
    final payload = <String, dynamic>{
      'displayName': displayName,
      'slug': slug,
      'description': description,
      'responsibilities': responsibilities,
      'instructions': instructions,
      'status': status,
      'canDelegate': canDelegate,
      'canBeDelegatedTo': canBeDelegatedTo,
      'delegateTargets': delegateTargets,
      'toolRestrictions': toolRestrictions,
    };
    try {
      if (id == null) {
        final created = AgentProfile.fromJson(
          await _backendClient.createAgentProfile(backendUrl, payload),
        );
        selectedAgentId = created.id;
        unawaited(_persistSelectedAgentId(created.id));
      } else {
        await _backendClient.updateAgentProfile(backendUrl, id, payload);
        selectedAgentId = id;
        unawaited(_persistSelectedAgentId(id));
      }
      await refresh();
      return true;
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
      notifyListeners();
      return false;
    }
  }

  Future<void> refreshAgentProfiles() async {
    try {
      final response = await _backendClient.fetchAgentProfiles(backendUrl);
      agentProfiles = _decodeModelList(
        'agent_profiles',
        response['agents'],
        AgentProfile.fromJson,
        fallbackToMapValues: true,
      ).where((agent) => agent.id.isNotEmpty).toList();
      _ensureSelectedAgent();
      notifyListeners();
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
      notifyListeners();
    }
  }

  /// Loads agent tasks and the agent creation policy for the Agents page.
  Future<void> refreshAgentTasks() async {
    try {
      final responses = await Future.wait(<Future<Map<String, dynamic>>>[
        _backendClient.fetchAgentTasks(backendUrl),
        _backendClient.fetchSecurityPolicies(backendUrl),
      ]);
      agentTasks = _decodeModelList(
        'agent_tasks',
        responses[0]['tasks'],
        AgentTask.fromJson,
      ).where((task) => task.id.isNotEmpty).toList();
      final policies = responses[1]['policies'];
      if (policies is Map && policies['agent_creation'] != null) {
        agentCreationPolicy = policies['agent_creation'].toString();
      }
      notifyListeners();
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
      notifyListeners();
    }
  }

  Future<void> cancelAgentTask(String id) async {
    try {
      await _backendClient.cancelAgentTask(backendUrl, id);
      await refreshAgentTasks();
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
      notifyListeners();
    }
  }

  Future<void> setAgentCreationPolicy(String policy) async {
    final previous = agentCreationPolicy;
    agentCreationPolicy = policy;
    notifyListeners();
    try {
      await _backendClient.saveSecurityPolicy(
        backendUrl,
        category: 'agent_creation',
        policy: policy,
      );
    } catch (error) {
      agentCreationPolicy = previous;
      errorMessage = _friendlyErrorMessage(error);
      notifyListeners();
    }
  }

  void _applyApprovalMode(Map<String, dynamic> response) {
    final mode = response['mode']?.toString() ?? '';
    if (_approvalModes.contains(mode)) approvalMode = mode;
    smartApprovalAvailable = response['smartAvailable'] == true;
  }

  static const List<String> _approvalModes = <String>['manual', 'smart', 'off'];

  /// Sets an agent's approval mode, the selected agent's when [agentId] is
  /// null. Returns the stored mode; throws when the server refuses.
  Future<String> setApprovalMode(String mode, {String? agentId}) async {
    final forSelected = agentId == null || agentId == selectedAgentId;
    final previous = approvalMode;
    if (forSelected) {
      approvalMode = mode;
      notifyListeners();
    }
    try {
      final response = await _backendClient.saveApprovalMode(
        backendUrl,
        mode,
        agentId: agentId ?? _scopedAgentId,
      );
      if (forSelected) {
        _applyApprovalMode(response);
        notifyListeners();
      }
      return response['mode']?.toString() ?? mode;
    } catch (_) {
      if (forSelected) {
        approvalMode = previous;
        notifyListeners();
      }
      rethrow;
    }
  }

  Future<void> makeAgentDefault(String id) async {
    try {
      await _backendClient.setDefaultAgentProfile(backendUrl, id);
      selectedAgentId = id;
      await refresh();
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
      notifyListeners();
    }
  }

  Future<void> archiveAgent(String id) async {
    try {
      await _backendClient.archiveAgentProfile(backendUrl, id);
      if (selectedAgentId == id) {
        selectedAgentId = null;
        unawaited(_persistSelectedAgentId(null));
      }
      await refresh();
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
      notifyListeners();
    }
  }

  /// The server's code for the error currently shown, when a password
  /// sign-in or registration produced it; the form shows it on the field it
  /// concerns.
  String? get authErrorCode =>
      errorMessage != null && errorMessage == _authErrorMessage
      ? _authErrorCode
      : null;

  /// A signed-in request came back 401: the server no longer knows this
  /// session (expired, revoked, or the password was reset). Returns to
  /// sign-in once; requests still in flight find the session already gone.
  void handleSessionExpired() {
    if (!isAuthenticated) return;
    final heldUserId = user?['id']?.toString();
    final draft = _pendingChatDraft;
    _authCycle += 1;
    _clearAuthenticatedState();
    _draftHeldForUserId = heldUserId;
    _pendingChatDraft = draft;
    errorMessage = appStrings.yourSessionExpiredPleaseSignIn;
    unawaited(_persistCredentials());
    notifyListeners();
  }

  /// Keeps an unsent chat draft through a session expiry so signing back in
  /// restores it. A deliberate sign-out drops it.
  void holdChatDraftAfterSessionExpiry(String text) {
    final normalized = text.trim();
    if (_draftHeldForUserId == null || normalized.isEmpty) return;
    _pendingChatDraft = normalized;
  }

  void showInlineError(String message) {
    errorMessage = message;
    authInfoMessage = null;
    notifyListeners();
  }

  void clearInlineError() {
    if (errorMessage == null) return;
    errorMessage = null;
    notifyListeners();
  }

  Future<Map<String, dynamic>> _pollForProviderAuthCompletion(
    String state, {
    required bool Function() isActive,
  }) async {
    final deadline = DateTime.now().add(const Duration(minutes: 2));
    final authCycle = _authCycle;
    while (DateTime.now().isBefore(deadline)) {
      if (!isActive() || _authCycle != authCycle) {
        throw Exception(appStrings.authenticationWasCanceledBeforeCompletion);
      }
      final response = await _backendClient.completeProviderAuth(
        baseUrl: backendUrl,
        state: state,
      );
      if (response['status']?.toString() == 'pending') {
        if (!isActive() || _authCycle != authCycle) {
          throw Exception(appStrings.authenticationWasCanceledBeforeCompletion);
        }
        await Future<void>.delayed(const Duration(seconds: 2));
        continue;
      }
      return response;
    }
    throw Exception(appStrings.authenticationIsStillPendingFinishThe);
  }

  void clearLogs() {
    _clientLogs = const <LogEntry>[];
    logs = const <LogEntry>[];
    notifyListeners();
  }

  MessagingAccessCatalog currentMessagingAccessCatalog(String platform) {
    return messagingAccessCatalogs[platform] ??
        MessagingAccessCatalog.empty(platform);
  }

  MessagingAccessPolicy currentMessagingAccessPolicy(String platform) {
    return currentMessagingAccessCatalog(platform).policy;
  }

  List<MessagingAccessRule> _dedupeAccessRules(
    List<MessagingAccessRule> rules,
  ) {
    final seen = <String>{};
    final result = <MessagingAccessRule>[];
    for (final rule in rules) {
      if (rule.value.trim().isEmpty) continue;
      if (!seen.add(rule.id)) continue;
      result.add(rule);
    }
    return result;
  }

  MessagingAccessPolicy _policyWithAddedRule(
    MessagingAccessPolicy policy,
    QuickAllowSuggestion suggestion,
  ) {
    switch (suggestion.bucket) {
      case 'directRules':
        return policy.copyWith(
          directPolicy: policy.directPolicy == 'disabled'
              ? 'allowlist'
              : policy.directPolicy,
          directRules: _dedupeAccessRules(<MessagingAccessRule>[
            ...policy.directRules,
            suggestion.rule,
          ]),
        );
      case 'sharedActorRules':
        return policy.copyWith(
          directPolicy: policy.directPolicy == 'disabled'
              ? 'allowlist'
              : policy.directPolicy,
          sharedPolicy: policy.sharedPolicy == 'disabled'
              ? 'allowlist'
              : policy.sharedPolicy,
          sharedActorRules: _dedupeAccessRules(<MessagingAccessRule>[
            ...policy.sharedActorRules,
            suggestion.rule,
          ]),
        );
      case 'sharedMemberRules':
        return policy.copyWith(
          sharedPolicy: policy.sharedPolicy == 'disabled'
              ? 'allowlist'
              : policy.sharedPolicy,
          sharedMemberRules: _dedupeAccessRules(<MessagingAccessRule>[
            ...policy.sharedMemberRules,
            suggestion.rule,
          ]),
        );
      default:
        return policy.copyWith(
          sharedPolicy: policy.sharedPolicy == 'disabled'
              ? 'allowlist'
              : policy.sharedPolicy,
          sharedSpaceRules: _dedupeAccessRules(<MessagingAccessRule>[
            ...policy.sharedSpaceRules,
            suggestion.rule,
          ]),
        );
    }
  }

  Future<MessagingAccessCatalog> loadMessagingAccessCatalog(
    String platform, {
    bool force = false,
  }) async {
    if (!force && messagingAccessCatalogs.containsKey(platform)) {
      return messagingAccessCatalogs[platform]!;
    }
    final authCycle = _authCycle;
    final agentId = _scopedAgentId;
    final data = await _backendClient.fetchMessagingAccessPolicy(
      backendUrl,
      platform: platform,
      agentId: agentId,
    );
    final catalog = MessagingAccessCatalog.fromJson(platform, data);
    if (authCycle != _authCycle || agentId != _scopedAgentId) return catalog;
    messagingAccessCatalogs = <String, MessagingAccessCatalog>{
      ...messagingAccessCatalogs,
      platform: catalog,
    };
    notifyListeners();
    return catalog;
  }

  Future<List<BehaviorDecisionEntry>> loadBehaviorDecisions(
    String platform,
  ) async {
    final data = await _backendClient.fetchBehaviorDecisions(
      backendUrl,
      platform: platform,
      agentId: _scopedAgentId,
    );
    final items = data['decisions'] is List
        ? data['decisions'] as List
        : const <dynamic>[];
    return items
        .whereType<Map>()
        .map(
          (item) =>
              BehaviorDecisionEntry.fromJson(Map<String, dynamic>.from(item)),
        )
        .toList(growable: false);
  }

  Future<void> allowMessagingSuggestion(
    String platform,
    QuickAllowSuggestion suggestion, {
    String? chatId,
  }) async {
    final authCycle = _authCycle;
    final agentId = _scopedAgentId;
    try {
      // Saving replaces the whole policy, so the rule joins the one the server
      // has now: the local copy may not have loaded yet.
      final catalog = await loadMessagingAccessCatalog(platform, force: true);
      if (authCycle != _authCycle) return;
      await saveMessagingAccessPolicy(
        platform,
        _policyWithAddedRule(catalog.policy, suggestion),
        agentId: agentId,
      );
      if (authCycle != _authCycle || agentId != _scopedAgentId) return;
      if (chatId != null) {
        _blockedSenderQueue.removeWhere(
          (notice) => notice.platform == platform && notice.chatId == chatId,
        );
      }
      errorMessage = null;
      notifyListeners();
    } catch (error) {
      if (authCycle != _authCycle || agentId != _scopedAgentId) return;
      errorMessage = _friendlyErrorMessage(error);
      notifyListeners();
    }
  }

  Future<void> ignoreBlockedSender(BlockedSenderNotice notice) async {
    final key = '${notice.platform}:${notice.chatId ?? notice.sender ?? ''}';
    _ignoredChats.add(key);
    _blockedSenderQueue.removeWhere(
      (n) =>
          n.platform == notice.platform &&
          (n.chatId == notice.chatId || n.sender == notice.sender),
    );
    await _prefs?.setStringList(
      'messaging.ignored_chats',
      _ignoredChats.toList(),
    );
    notifyListeners();
  }

  Future<void> removeIgnoredChat(String key) async {
    _ignoredChats.remove(key);
    await _prefs?.setStringList(
      'messaging.ignored_chats',
      _ignoredChats.toList(),
    );
    notifyListeners();
  }

  void consumeBlockedSenderNotice(String id) {
    if (_blockedSenderQueue.isNotEmpty && _blockedSenderQueue.first.id == id) {
      _blockedSenderQueue.removeAt(0);
    } else {
      _blockedSenderQueue.removeWhere((notice) => notice.id == id);
    }
    notifyListeners();
  }

  void _enqueueBlockedSenderNotice(BlockedSenderNotice notice) {
    final ignoreKey =
        '${notice.platform}:${notice.chatId ?? notice.sender ?? ''}';
    if (_ignoredChats.contains(ignoreKey)) return;
    final exists = _blockedSenderQueue.any((item) => item.id == notice.id);
    if (!exists) {
      _blockedSenderQueue.add(notice);
    }
  }

  MessagingQrState? _derivePendingMessagingQr(
    Map<String, MessagingPlatformStatus> statuses,
  ) {
    for (final entry in statuses.entries) {
      final status = entry.value;
      final qr = status.authInfo['qrCode']?.toString() ?? '';
      if (status.status == 'awaiting_qr' && qr.trim().isNotEmpty) {
        return MessagingQrState(platform: entry.key, qr: qr);
      }
    }
    return null;
  }

  void _applyMessagingStatusesSnapshot(
    Map<String, dynamic> rawStatuses,
    int qrRevision,
  ) {
    final next = rawStatuses.map(
      (key, value) => MapEntry(
        key,
        MessagingPlatformStatus.fromJson(
          key,
          value is Map
              ? Map<String, dynamic>.from(value)
              : const <String, dynamic>{},
        ),
      ),
    );
    if (qrRevision == _messagingQrRevision) {
      messagingStatuses = next;
      final derived = _derivePendingMessagingQr(messagingStatuses);
      pendingMessagingQr = derived;
      if (derived != null &&
          connectingMessagingQrPlatform == derived.platform) {
        connectingMessagingQrPlatform = null;
      }
      final connecting = connectingMessagingQrPlatform;
      if (connecting != null) {
        final status = messagingStatuses[connecting]?.status;
        if (status == 'connected' || status == 'error') {
          connectingMessagingQrPlatform = null;
        }
      }
      return;
    }
    // A newer socket event (e.g. messaging:qr) or connect action arrived while
    // this HTTP snapshot was in flight: keep pendingMessagingQr and preserve
    // awaiting_qr status so the UI never flickers back to disconnected.
    final liveQr = pendingMessagingQr;
    if (liveQr != null) {
      final snapshotStatus = next[liveQr.platform];
      if (snapshotStatus == null ||
          snapshotStatus.status == 'disconnected' ||
          snapshotStatus.status == 'connecting' ||
          snapshotStatus.status == 'not_configured') {
        next[liveQr.platform] = MessagingPlatformStatus(
          platform: liveQr.platform,
          status: 'awaiting_qr',
          lastConnected: snapshotStatus?.lastConnected,
          authInfo: <String, dynamic>{
            ...?snapshotStatus?.authInfo,
            'qrCode': liveQr.qr,
            'status': 'awaiting_qr',
          },
        );
      }
    }
    messagingStatuses = next;
  }

  /// Switches the interface immediately, remembers the choice on this device,
  /// and, once signed in, saves it on the account so the next device follows.
  Future<void> setLanguage(AppLanguage value) async {
    if (value == language) return;
    _languageRevision += 1;
    final revision = _languageRevision;
    language = value;
    currentAppLanguage = value;
    notifyListeners();
    final preferences = _prefs ?? await SharedPreferences.getInstance();
    _prefs = preferences;
    await preferences.setString(appLanguagePreferenceKey, value.code);
    if (revision != _languageRevision || !isAuthenticated) return;
    if (!kIsWeb && backendUrl.trim().isEmpty) return;
    try {
      await _backendClient.saveSettings(backendUrl, <String, dynamic>{
        'ui_language': value.code,
      });
      if (revision != _languageRevision) return;
      settings = <String, dynamic>{...settings, 'ui_language': value.code};
    } catch (_) {
      // The interface is already in the new language and the choice is stored
      // on this device. The next settings read will try the account again.
    }
  }

  /// An account that has chosen a language is authoritative, so the choice
  /// follows somebody to a second device. An account that has never chosen
  /// adopts what this device detected at first launch.
  void _reconcileLanguage(int revision) {
    if (revision != _languageRevision || !isAuthenticated) return;
    final stored = AppLanguage.fromCode(settings['ui_language']?.toString());
    if (stored == null) {
      settings = <String, dynamic>{...settings, 'ui_language': language.code};
      if (!kIsWeb && backendUrl.trim().isEmpty) return;
      unawaited(
        _backendClient
            .saveSettings(backendUrl, <String, dynamic>{
              'ui_language': language.code,
            })
            .catchError((Object _) => <String, dynamic>{}),
      );
      return;
    }
    if (stored == language) return;
    language = stored;
    currentAppLanguage = stored;
    unawaited(_rememberLanguage(stored.code));
  }

  Future<void> _rememberLanguage(String code) async {
    final preferences = _prefs ?? await SharedPreferences.getInstance();
    _prefs = preferences;
    await preferences.setString(appLanguagePreferenceKey, code);
  }

  Future<void> refresh() async {
    if (!isAuthenticated) {
      return;
    }

    final authCycle = _authCycle;
    final languageRevision = _languageRevision;
    final qrRevision = _messagingQrRevision;
    final refreshSeq = ++_refreshSeq;
    isRefreshing = true;
    errorMessage = null;
    notifyListeners();

    try {
      final authStatus = await _backendClient.getAuthStatus(backendUrl);
      if (!_isCurrentAuthCycle(authCycle)) {
        return;
      }
      if (authStatus['authenticated'] != true ||
          authStatus['user'] is! Map<String, dynamic>) {
        final hadAuthenticatedSession = isAuthenticated;
        _authCycle += 1;
        _clearAuthenticatedState();
        if (hadAuthenticatedSession) {
          errorMessage = appStrings.yourSessionExpiredOrWasNot;
          notifyListeners();
        }
        return;
      }

      user = Map<String, dynamic>.from(
        authStatus['user'] as Map<String, dynamic>,
      );
      _syncOnboardingFromAccount();
      sharesUsageData = user?['sharesUsageData'] == true;
      unawaited(_reportDataSharingClient(authCycle));

      final profilesResponse = await _backendClient.fetchAgentProfiles(
        backendUrl,
      );
      if (!_isCurrentAuthCycle(authCycle)) {
        return;
      }
      agentProfiles = _decodeModelList(
        'agent_profiles',
        profilesResponse['agents'],
        AgentProfile.fromJson,
        fallbackToMapValues: true,
      ).where((agent) => agent.id.isNotEmpty).toList();
      _ensureSelectedAgent();
      final agentId = _scopedAgentId;

      final historyFuture = _softRefreshLoad<Map<String, dynamic>>(
        'chat_history',
        _backendClient.fetchChatHistory(
          backendUrl,
          agentId: agentId,
          limit: _chatHistoryPageSize,
        ),
        const <String, dynamic>{'messages': <dynamic>[], 'hasMore': false},
      );
      final modelsFuture = _softRefreshLoad<Map<String, dynamic>>(
        'supported_models',
        _backendClient.fetchSupportedModels(backendUrl, agentId: agentId),
        const <String, dynamic>{'models': <dynamic>[]},
      );
      final providersFuture = _softRefreshLoad<Map<String, dynamic>>(
        'ai_providers',
        _backendClient.fetchAiProviders(backendUrl, agentId: agentId),
        const <String, dynamic>{'providers': <dynamic>[]},
      );
      final systemOneModelsFuture = _softRefreshLoad<Map<String, dynamic>>(
        'system_one_models',
        _backendClient.fetchSystemOneModels(backendUrl, agentId: agentId),
        const <String, dynamic>{'models': <dynamic>[]},
      );
      final approvalModeFuture = _softRefreshLoad<Map<String, dynamic>>(
        'approval_mode',
        _backendClient.fetchApprovalMode(backendUrl, agentId: agentId),
        <String, dynamic>{
          'mode': approvalMode,
          'smartAvailable': smartApprovalAvailable,
        },
      );
      final settingsMutationId = _settingsMutationId;
      final settingsWriteWasPending = _pendingSettingsWrites > 0;
      final settingsFuture = _softRefreshLoad<Map<String, dynamic>>(
        'settings',
        _backendClient.fetchSettings(backendUrl, agentId: agentId),
        Map<String, dynamic>.from(settings),
      );
      final behaviorFuture = _softRefreshLoad<Map<String, dynamic>>(
        'behavior_config',
        _backendClient.fetchBehaviorConfig(backendUrl, agentId: agentId),
        const <String, dynamic>{},
      );
      final runsFuture = _softRefreshLoad<Map<String, dynamic>>(
        'runs',
        _backendClient.fetchRuns(backendUrl, agentId: agentId),
        const <String, dynamic>{'runs': <dynamic>[]},
      );
      final versionFuture = _softRefreshLoad<Map<String, dynamic>>(
        'version',
        _backendClient.fetchVersion(backendUrl),
        const <String, dynamic>{},
      );
      final setupStatusFuture = _softRefreshLoad<Map<String, dynamic>>(
        'setup_status',
        _backendClient.getSetupStatus(backendUrl),
        const <String, dynamic>{'complete': true},
      );
      final tokenFuture = _softRefreshLoad<Map<String, dynamic>>(
        'token_usage',
        _backendClient.fetchTokenUsageSummary(backendUrl, agentId: agentId),
        const <String, dynamic>{},
      );
      final rateLimitFuture = _softRefreshLoad<Map<String, dynamic>>(
        'rate_limits',
        _backendClient.fetchAccountUsage(backendUrl),
        const <String, dynamic>{},
      );
      final messagingFuture = _softRefreshLoad<Map<String, dynamic>>(
        'messaging_status',
        _backendClient.fetchMessagingStatus(backendUrl, agentId: agentId),
        const <String, dynamic>{},
      );
      final sharedMessagingFuture = _softRefreshLoad<Map<String, dynamic>>(
        'shared_messaging',
        _backendClient.fetchSharedMessagingOptions(backendUrl),
        const <String, dynamic>{},
      );
      final messagingMessagesFuture =
          _softRefreshLoad<List<Map<String, dynamic>>>(
            'messaging_messages',
            _backendClient.fetchMessagingMessages(backendUrl, agentId: agentId),
            const <Map<String, dynamic>>[],
          );
      final skillsFuture = _softRefreshLoad<List<Map<String, dynamic>>>(
        'skills',
        _backendClient.fetchSkills(backendUrl),
        const <Map<String, dynamic>>[],
      );
      final officialIntegrationsFuture =
          _softRefreshLoad<List<Map<String, dynamic>>>(
            'official_integrations',
            _backendClient.fetchOfficialIntegrations(
              backendUrl,
              agentId: agentId,
            ),
            const <Map<String, dynamic>>[],
          );
      final memoryFuture = _softRefreshLoad<Map<String, dynamic>>(
        'memory_overview',
        _backendClient.fetchMemoryOverview(backendUrl, agentId: agentId),
        const <String, dynamic>{},
      );
      final memoriesFuture = _softRefreshLoad<List<Map<String, dynamic>>>(
        'memories',
        _backendClient.fetchMemories(backendUrl, agentId: agentId),
        const <Map<String, dynamic>>[],
      );
      final conversationsFuture = _softRefreshLoad<List<Map<String, dynamic>>>(
        'memory_conversations',
        _backendClient.fetchConversations(backendUrl, agentId: agentId),
        const <Map<String, dynamic>>[],
      );
      final tasksFuture = _softRefreshLoad<List<Map<String, dynamic>>>(
        'tasks',
        _backendClient.fetchTasks(backendUrl, agentId: agentId),
        const <Map<String, dynamic>>[],
      );
      final mcpFuture = _softRefreshLoad<List<Map<String, dynamic>>>(
        'mcp_servers',
        _backendClient.fetchMcpServers(backendUrl, agentId: agentId),
        const <Map<String, dynamic>>[],
      );
      final computerFuture = _backendClient
          .fetchComputerStatus(backendUrl)
          .catchError((_) => const <String, dynamic>{});
      final socialReachFuture = _backendClient
          .fetchSocialReachStatus(backendUrl)
          .catchError((_) => const <String, dynamic>{});
      final androidFuture = _backendClient
          .fetchAndroidStatus(backendUrl)
          .catchError((_) => const <String, dynamic>{});
      final teachFuture = _backendClient
          .fetchTeachStatus(backendUrl)
          .catchError((_) => const <String, dynamic>{});

      Map<String, dynamic>? healthResponse;
      try {
        healthResponse = await _softRefreshLoad<Map<String, dynamic>>(
          'health_status',
          _backendClient.fetchHealthStatus(backendUrl),
          const <String, dynamic>{},
        );
      } catch (_) {
        healthResponse = null;
      }
      if (!_isCurrentRefreshScope(authCycle, agentId)) {
        return;
      }

      final officialIntegrationsResponse = await officialIntegrationsFuture;
      if (!_isCurrentRefreshScope(authCycle, agentId)) {
        return;
      }
      officialIntegrations = _decodeModelList(
        'official_integrations',
        officialIntegrationsResponse,
        OfficialIntegrationItem.fromJson,
      );

      final history = await historyFuture;
      final modelsResponse = await modelsFuture;
      final providersResponse = await providersFuture;
      final systemOneModelsResponse = await systemOneModelsFuture;
      final approvalModeResponse = await approvalModeFuture;
      final settingsResponse = await settingsFuture;
      final behaviorResponse = await behaviorFuture;
      final runsResponse = await runsFuture;
      final versionResponse = await versionFuture;
      final setupStatusResponse = await setupStatusFuture;
      final tokenResponse = await tokenFuture;
      final rateLimitResponse = await rateLimitFuture;
      final messagingResponse = await messagingFuture;
      _applySharedMessagingOptions(await sharedMessagingFuture);
      final messagingMessagesResponse = await messagingMessagesFuture;
      final skillsResponse = await skillsFuture;
      final memoryResponse = await memoryFuture;
      final memoriesResponse = await memoriesFuture;
      final conversationsResponse = await conversationsFuture;
      final tasksResponse = await tasksFuture;
      final mcpResponse = await mcpFuture;
      final computerResponse = await computerFuture;
      final socialReachResponse = await socialReachFuture;
      final androidResponse = await androidFuture;
      final teachResponse = await teachFuture;
      if (!_isCurrentRefreshScope(authCycle, agentId)) {
        return;
      }

      chatMessages = _chatHistoryEntriesFromResponse(history);
      _applyChatHistoryCursor(history);

      supportedModels = _decodeModelList(
        'supported_models',
        modelsResponse['models'],
        ModelMeta.fromJson,
        fallbackToMapValues: true,
      );
      systemOneModels = _decodeModelList(
        'system_one_models',
        systemOneModelsResponse['models'],
        ModelMeta.fromJson,
      );
      _applyApprovalMode(approvalModeResponse);

      aiProviders = _decodeModelList(
        'ai_providers',
        providersResponse['providers'],
        AiProviderMeta.fromJson,
        fallbackToMapValues: true,
      );

      if (!settingsWriteWasPending &&
          settingsMutationId == _settingsMutationId &&
          agentId == _scopedAgentId) {
        settings = Map<String, dynamic>.from(settingsResponse);
        _reconcileLanguage(languageRevision);
      }
      behaviorConfig = behaviorResponse['config'] is Map
          ? Map<String, dynamic>.from(behaviorResponse['config'] as Map)
          : const <String, dynamic>{};
      recentRuns = _decodeModelList(
        'runs',
        runsResponse['runs'],
        RunSummary.fromJson,
        fallbackToMapValues: true,
      );
      versionInfo = versionResponse;
      _applySetupProgress(setupStatusResponse);
      backendHealthStatus = healthResponse;
      tokenUsage = TokenUsageSnapshot.fromJson(tokenResponse);
      usageAndLimits = AccountUsageAndLimits.fromJson(rateLimitResponse);
      _applyMessagingStatusesSnapshot(messagingResponse, qrRevision);
      messagingMessages = _decodeModelList(
        'messaging_messages',
        messagingMessagesResponse,
        MessagingMessage.fromJson,
      );
      skills = _decodeModelList('skills', skillsResponse, SkillItem.fromJson);
      memoryOverview = MemoryOverview.fromJson(memoryResponse);
      memories = _decodeModelList(
        'memories',
        memoriesResponse,
        MemoryItem.fromJson,
      );
      memoryConversations = _decodeModelList(
        'memory_conversations',
        conversationsResponse,
        ConversationItem.fromJson,
      );
      taskItems = _decodeModelList('tasks', tasksResponse, TaskItem.fromJson);
      mcpServers = _decodeModelList(
        'mcp_servers',
        mcpResponse,
        McpServerItem.fromJson,
      );
      computerRuntime = Map<String, dynamic>.from(computerResponse);
      teachRuntime = Map<String, dynamic>.from(teachResponse);
      socialReachStatus = Map<String, dynamic>.from(socialReachResponse);
      androidRuntime = Map<String, dynamic>.from(androidResponse);
      deviceHealthStatus = await _healthBridge.getStatus();
      if (!_isCurrentAuthCycle(authCycle)) {
        return;
      }
      await _syncBackgroundHealthConfig();
      if (!_isCurrentAuthCycle(authCycle)) {
        return;
      }
      unawaited(phoneSync.resume());
      await _syncDesktopCompanionSession();
      if (!_isCurrentAuthCycle(authCycle)) return;
      unawaited(ensureLocalDeviceConnected());
      unawaited(_syncDeviceTimeZone());
      _ensureSocketConnected();
    } catch (error) {
      if (_isCurrentAuthCycle(authCycle)) {
        errorMessage = _friendlyErrorMessage(error);
      }
    } finally {
      isRefreshing = false;
      // An older refresh that bailed out for a stale agent has applied
      // nothing; the newest one decides when the first load is done.
      if (refreshSeq == _refreshSeq && _isCurrentAuthCycle(authCycle)) {
        hasLoadedInitialData = true;
      }
      notifyListeners();
    }
  }

  /// Whether [section] has no real data to show yet: nothing has loaded since
  /// sign-in, or a bot switch emptied that bot's lists.
  bool isAwaitingDataFor(AppSection section) =>
      !hasLoadedInitialData || (isSwitchingAgent && section.isAgentScoped);

  bool _isCurrentAuthCycle(int authCycle) =>
      isAuthenticated && _authCycle == authCycle;

  /// A refresh loads everything for the agent selected when it started. Startup
  /// restores the persisted agent while an earlier refresh is still in flight,
  /// so without this the older response can land last and show the selected
  /// agent another agent's integrations, chats and memory.
  bool _isCurrentRefreshScope(int authCycle, String? agentId) =>
      _isCurrentAuthCycle(authCycle) && agentId == _scopedAgentId;

  Future<T> _softRefreshLoad<T>(
    String label,
    Future<T> future,
    T fallback,
  ) async {
    try {
      return await future;
    } catch (error, stackTrace) {
      AppDiagnostics.log(
        'ui.refresh',
        '$label.failed',
        error: error,
        stackTrace: stackTrace,
      );
      return fallback;
    }
  }

  List<T> _decodeModelList<T>(
    String label,
    dynamic raw,
    T Function(Map<dynamic, dynamic> json) fromJson, {
    bool fallbackToMapValues = false,
  }) {
    final rows = _jsonMapList(raw, fallbackToMapValues: fallbackToMapValues);
    if (rows.isEmpty) {
      return <T>[];
    }

    final parsed = <T>[];
    for (var index = 0; index < rows.length; index += 1) {
      final row = rows[index];
      try {
        parsed.add(fromJson(row));
      } catch (error, stackTrace) {
        AppDiagnostics.log(
          'ui.refresh',
          '$label.item_parse_failed',
          data: <String, Object?>{
            'index': index,
            'keys': row.keys.take(16).join(','),
          },
          error: error,
          stackTrace: stackTrace,
        );
      }
    }
    return parsed;
  }

  String? _optionalIdFrom(dynamic value) {
    final normalized = value?.toString().trim() ?? '';
    return normalized.isEmpty || normalized == 'null' ? null : normalized;
  }

  Future<void> refreshRunsOnly() async {
    final agentId = _scopedAgentId;
    try {
      final runsResponse = await _backendClient.fetchRuns(
        backendUrl,
        agentId: agentId,
      );
      // A poll started before a bot switch must not land the old bot's runs.
      if (agentId != _scopedAgentId) return;
      recentRuns = _decodeModelList(
        'runs',
        runsResponse['runs'],
        RunSummary.fromJson,
        fallbackToMapValues: true,
      );
      _runDetailsCache.clear();
      runsRefreshedAt = DateTime.now();
      final usage = await _backendClient.fetchTokenUsageSummary(
        backendUrl,
        agentId: agentId,
      );
      if (agentId != _scopedAgentId) return;
      tokenUsage = TokenUsageSnapshot.fromJson(usage);
      notifyListeners();
    } catch (_) {}
  }

  void _applySharedMessagingOptions(Map<String, dynamic> data) {
    final raw = data['options'];
    sharedMessagingOptions = <String, SharedMessagingOption>{
      if (raw is List)
        for (final entry in raw.whereType<Map>())
          entry['platform'].toString(): SharedMessagingOption.fromJson(
            Map<String, dynamic>.from(entry),
          ),
    };
  }

  /// An admin can set one up while this app is open, so connecting asks again
  /// rather than offering only what was known when the page loaded.
  Future<void> refreshSharedMessagingOptions() async {
    try {
      _applySharedMessagingOptions(
        await _backendClient.fetchSharedMessagingOptions(backendUrl),
      );
    } catch (error) {
      debugPrint('[Messaging] Could not refresh shared accounts: $error');
    }
  }

  Future<void> refreshMessaging() async {
    final authCycle = _authCycle;
    final qrRevision = _messagingQrRevision;
    final agentId = _scopedAgentId;
    try {
      final statuses = await _backendClient.fetchMessagingStatus(
        backendUrl,
        agentId: agentId,
      );
      final sharedOptions = await _backendClient.fetchSharedMessagingOptions(
        backendUrl,
      );
      // A load started before a sign-out or bot switch must not land old data.
      if (authCycle != _authCycle || agentId != _scopedAgentId) return;
      _applySharedMessagingOptions(sharedOptions);
      _applyMessagingStatusesSnapshot(statuses, qrRevision);
      final messages = await _backendClient.fetchMessagingMessages(
        backendUrl,
        agentId: agentId,
      );
      if (authCycle != _authCycle || agentId != _scopedAgentId) return;
      messagingMessages = _decodeModelList(
        'messaging_messages',
        messages,
        MessagingMessage.fromJson,
      );
      final policyResponses = await Future.wait(
        messagingPlatforms.map((platform) async {
          try {
            final data = await _backendClient.fetchMessagingAccessPolicy(
              backendUrl,
              platform: platform.id,
              agentId: agentId,
            );
            return MapEntry(
              platform.id,
              MessagingAccessCatalog.fromJson(platform.id, data),
            );
          } catch (_) {
            return MapEntry(
              platform.id,
              MessagingAccessCatalog.empty(platform.id),
            );
          }
        }),
      );
      if (authCycle != _authCycle || agentId != _scopedAgentId) return;
      messagingAccessCatalogs = Map<String, MessagingAccessCatalog>.fromEntries(
        policyResponses,
      );
      notifyListeners();
    } catch (error) {
      if (authCycle != _authCycle || agentId != _scopedAgentId) return;
      errorMessage = _friendlyErrorMessage(error);
      notifyListeners();
    }
  }

  Future<void> refreshSkills() async {
    final authCycle = _authCycle;
    final agentId = _scopedAgentId;
    final fetchedSkills = await _backendClient.fetchSkills(backendUrl);
    if (authCycle != _authCycle) return;
    skills = _decodeModelList(
      'skills',
      fetchedSkills,
      SkillItem.fromJson,
    );
    try {
      final integrations = await _backendClient.fetchOfficialIntegrations(
        backendUrl,
        agentId: agentId,
      );
      if (authCycle != _authCycle || agentId != _scopedAgentId) return;
      officialIntegrations = _decodeModelList(
        'official_integrations',
        integrations,
        OfficialIntegrationItem.fromJson,
      );
    } catch (_) {
      if (authCycle != _authCycle || agentId != _scopedAgentId) return;
      officialIntegrations = const <OfficialIntegrationItem>[];
    }
    notifyListeners();
  }

  Future<void> refreshMemory() async {
    final authCycle = _authCycle;
    final agentId = _scopedAgentId;
    final overview = await _backendClient.fetchMemoryOverview(
      backendUrl,
      agentId: agentId,
    );
    if (authCycle != _authCycle || agentId != _scopedAgentId) return;
    memoryOverview = MemoryOverview.fromJson(overview);
    final items = await _backendClient.fetchMemories(
      backendUrl,
      agentId: agentId,
    );
    if (authCycle != _authCycle || agentId != _scopedAgentId) return;
    memories = _decodeModelList('memories', items, MemoryItem.fromJson);
    final conversations = await _backendClient.fetchConversations(
      backendUrl,
      agentId: agentId,
    );
    if (authCycle != _authCycle || agentId != _scopedAgentId) return;
    memoryConversations = _decodeModelList(
      'memory_conversations',
      conversations,
      ConversationItem.fromJson,
    );
    notifyListeners();
  }

  Future<MemoryGraph> fetchMemoryGraph({required int limit}) async {
    return MemoryGraph.fromJson(
      await _backendClient.fetchMemoryGraph(
        backendUrl,
        limit: limit,
        agentId: _scopedAgentId,
      ),
    );
  }

  Future<List<MemoryItem>> fetchEntityMemories(String entityId) async {
    return _decodeModelList(
      'entity_memories',
      await _backendClient.fetchEntityMemories(
        backendUrl,
        entityId,
        agentId: _scopedAgentId,
      ),
      MemoryItem.fromJson,
    );
  }

  Future<String> fetchMemoryTransferPrompt() async {
    final response = await _backendClient.fetchMemoryTransferPrompt(
      backendUrl,
      agentId: _scopedAgentId,
    );
    return response['prompt']?.toString() ?? '';
  }

  Future<MemoryTransferImportResult> importMemoryTransfer(
    String text, {
    bool applyBehaviorNotes = true,
    bool applyCoreMemory = true,
  }) async {
    final response = await _backendClient.importMemoryTransfer(
      backendUrl,
      text: text,
      applyBehaviorNotes: applyBehaviorNotes,
      applyCoreMemory: applyCoreMemory,
      agentId: _scopedAgentId,
    );
    final result = MemoryTransferImportResult.fromJson(response);
    await refreshMemory();
    return result;
  }

  Future<void> refreshTasks() async {
    final authCycle = _authCycle;
    final agentId = _scopedAgentId;
    final tasks = await _backendClient.fetchTasks(backendUrl, agentId: agentId);
    if (authCycle != _authCycle || agentId != _scopedAgentId) return;
    taskItems = _decodeModelList('tasks', tasks, TaskItem.fromJson);
    if (taskBlocks.isEmpty) _taskBlocksFor = null;
    notifyListeners();
  }

  Future<List<OfficialIntegrationItem>> fetchOfficialIntegrationsForAgent(
    String? agentId,
  ) async {
    return _decodeModelList(
      'official_integrations',
      await _backendClient.fetchOfficialIntegrations(
        backendUrl,
        agentId: agentId ?? _scopedAgentId,
      ),
      OfficialIntegrationItem.fromJson,
    );
  }

  Future<List<TaskDeliveryTarget>> fetchTaskDeliveryTargets({
    String? query,
    String? platform,
    String? agentId,
  }) async {
    final rows = await _backendClient.fetchTaskDeliveryTargets(
      backendUrl,
      query: query,
      platform: platform,
      agentId: agentId ?? _scopedAgentId,
    );
    return rows
        .map(TaskDeliveryTarget.fromJson)
        .where((target) => target.platform.isNotEmpty && target.to.isNotEmpty)
        .toList(growable: false);
  }

  Future<void> refreshRooms() async {
    final response = await _backendClient.getMap(backendUrl, '/api/rooms');
    rooms = _decodeModelList('rooms', response['rooms'], RoomItem.fromJson);
    if (activeRoomId != null && activeRoom == null) _leaveRoom();
    notifyListeners();
  }

  /// Opens a room in the chat.
  Future<void> openRoom(String id) async {
    // A room is a conversation: it opens in the chat, never on a page that
    // belongs to a single agent.
    if (selectedSection != AppSection.chat) {
      setSelectedSection(AppSection.chat);
    }
    if (activeRoomId == id) return;
    _roomEpoch++;
    activeRoomId = id;
    _roomHasMore = false;
    isLoadingOlderChatHistory = false;
    _roomMessages = const <ChatEntry>[];
    roomSpeakerId = '';
    notifyListeners();
    await _loadRoomMessages();
  }

  void _leaveRoom() {
    _roomEpoch++;
    isLoadingRoom = false;
    isLoadingOlderChatHistory = false;
    activeRoomId = null;
    _roomMessages = const <ChatEntry>[];
    _roomHasMore = false;
    roomSpeakerId = '';
  }

  Future<bool> _loadRoomMessages({bool older = false}) async {
    final roomId = activeRoomId;
    final epoch = _roomEpoch;
    if (roomId == null ||
        (older && (!_roomHasMore || isLoadingOlderChatHistory))) {
      return false;
    }
    final before = older ? _roomMessages.firstOrNull?.id ?? '' : '';
    isLoadingOlderChatHistory = older;
    isLoadingRoom = !older;
    notifyListeners();
    try {
      final response = await _backendClient.getMap(
        backendUrl,
        '/api/rooms/${Uri.encodeComponent(roomId)}/messages?limit=$_roomPageSize'
        '${before.isEmpty ? '' : '&before=$before'}',
      );
      if (epoch != _roomEpoch) return false;
      final page = _decodeModelList(
        'room_messages',
        response['messages'],
        _roomEntry,
      );
      _roomHasMore = page.length >= _roomPageSize;
      _roomMessages = older ? <ChatEntry>[...page, ..._roomMessages] : page;
      if (!older) {
        roomSpeakerId =
            _jsonMap(response['activity'])['agentId']?.toString() ?? '';
      }
      return page.isNotEmpty;
    } catch (error) {
      if (epoch == _roomEpoch) errorMessage = _friendlyErrorMessage(error);
      return false;
    } finally {
      if (epoch == _roomEpoch) {
        isLoadingOlderChatHistory = false;
        isLoadingRoom = false;
        notifyListeners();
      }
    }
  }

  static const int _roomPageSize = 40;

  /// A room message as a chat entry; a member's carries its name.
  ChatEntry _roomEntry(Map<dynamic, dynamic> json) {
    final agentId = json['agentId']?.toString() ?? '';
    final member = activeRoom?.member(agentId);
    return ChatEntry(
      id: json['id']?.toString() ?? '',
      role: agentId.isEmpty ? 'user' : 'assistant',
      content: json['content']?.toString() ?? '',
      platform: 'room',
      createdAt: _parseTimestamp(json['createdAt']?.toString()),
      runId: json['runId']?.toString(),
      senderName: agentId.isEmpty ? null : member?.name ?? appStrings.agent,
    );
  }

  void _addRoomMessage(Map<dynamic, dynamic> json) {
    final entry = _roomEntry(json);
    if (_roomMessages.any((message) => message.id == entry.id)) return;
    _roomMessages = <ChatEntry>[..._roomMessages, entry];
  }

  Future<void> _postRoomMessage(String roomId, String text) async {
    if (text.isEmpty) return;
    final epoch = _roomEpoch;
    try {
      final result = await _backendClient.postMap(
        backendUrl,
        '/api/rooms/${Uri.encodeComponent(roomId)}/messages',
        <String, dynamic>{'content': text},
      );
      if (epoch != _roomEpoch) return;
      _addRoomMessage(result);
    } catch (error) {
      if (epoch != _roomEpoch) {
        if (!isAuthenticated && _draftHeldForUserId != null) {
          holdChatDraftAfterSessionExpiry(text);
          notifyListeners();
        }
        return;
      }
      // The composer is already empty; hand the unsent text back to it.
      _pendingChatDraft = text;
      errorMessage = _friendlyErrorMessage(error);
    }
    notifyListeners();
  }

  Future<void> stopRoom() async {
    final roomId = activeRoomId;
    if (roomId == null) return;
    try {
      await _backendClient.postMap(
        backendUrl,
        '/api/rooms/${Uri.encodeComponent(roomId)}/stop',
        const <String, dynamic>{},
      );
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
      notifyListeners();
    }
  }

  /// Creates a room, or changes one when [id] is given.
  Future<RoomItem> saveRoom({
    String? id,
    required String title,
    required List<String> agentIds,
  }) async {
    final body = <String, dynamic>{'title': title, 'agentIds': agentIds};
    final room = RoomItem.fromJson(
      id == null
          ? await _backendClient.postMap(backendUrl, '/api/rooms', body)
          : await _backendClient.patchMap(
              backendUrl,
              '/api/rooms/${Uri.encodeComponent(id)}',
              body,
            ),
    );
    await refreshRooms();
    return room;
  }

  Future<void> deleteRoom(String id) async {
    await _backendClient.deleteMap(
      backendUrl,
      '/api/rooms/${Uri.encodeComponent(id)}',
    );
    if (activeRoomId == id) _leaveRoom();
    await refreshRooms();
  }

  Future<void> refreshA2A() async {
    a2a = A2AOverview.fromJson(
      await _backendClient.getMap(backendUrl, '/api/a2a'),
    );
    notifyListeners();
  }

  /// Points A2A access at an agent; a new key comes back once when one is
  /// made (first time, or [rotate]).
  Future<String> setA2AAccess(String agentId, {bool rotate = false}) async {
    final result = await _backendClient.putMap(
      backendUrl,
      '/api/a2a/access',
      <String, dynamic>{'agentId': agentId, 'rotate': rotate},
    );
    await refreshA2A();
    return result['key']?.toString() ?? '';
  }

  Future<void> revokeA2AAccess() async {
    await _backendClient.deleteMap(backendUrl, '/api/a2a/access');
    await refreshA2A();
  }

  Future<RemoteAgentItem> connectRemoteAgent(String url, String apiKey) async {
    final agent = RemoteAgentItem.fromJson(
      await _backendClient.postMap(
        backendUrl,
        '/api/a2a/agents',
        <String, dynamic>{'url': url, 'apiKey': apiKey},
      ),
    );
    await refreshA2A();
    return agent;
  }

  Future<void> setRemoteAgentEnabled(String id, bool enabled) async {
    await _backendClient.patchMap(
      backendUrl,
      '/api/a2a/agents/${Uri.encodeComponent(id)}',
      <String, dynamic>{'enabled': enabled},
    );
    await refreshA2A();
  }

  Future<void> disconnectRemoteAgent(String id) async {
    await _backendClient.deleteMap(
      backendUrl,
      '/api/a2a/agents/${Uri.encodeComponent(id)}',
    );
    await refreshA2A();
  }

  Future<void> refreshMcp() async {
    mcpServers = _decodeModelList(
      'mcp_servers',
      await _backendClient.fetchMcpServers(backendUrl, agentId: _scopedAgentId),
      McpServerItem.fromJson,
    );
    notifyListeners();
  }

  Future<void> refreshDevices({String? deviceTarget}) async {
    if (!isAuthenticated || isRefreshingDevices) {
      return;
    }
    isRefreshingDevices = true;
    notifyListeners();
    try {
      // Each surface is refreshed independently: a computer runtime that fails
      // to report must not wipe the Android or Teach state along with it.
      Object? failure;
      Future<void> refresh(
        Future<Map<String, dynamic>> Function() fetch,
        void Function(Map<String, dynamic>) apply,
      ) async {
        try {
          apply(Map<String, dynamic>.from(await fetch()));
        } catch (error) {
          failure ??= error;
        }
      }

      await Future.wait(<Future<void>>[
        refresh(
          () => _backendClient.fetchComputerStatus(
            backendUrl,
            deviceTarget: deviceTarget,
          ),
          (value) => computerRuntime = value,
        ),
        refresh(
          () => _backendClient.fetchAndroidStatus(backendUrl),
          (value) => androidRuntime = value,
        ),
        refresh(
          () => _backendClient.fetchTeachStatus(backendUrl),
          (value) => teachRuntime = value,
        ),
        refresh(
          () => _backendClient.fetchComputerDevices(backendUrl),
          (value) => _applyComputerDevicesPayload(value, notify: false),
        ),
      ]);
      if (_desktopCompanion.enabled) {
        await _desktopCompanion.refreshLocalStatus();
      }
      if (failure != null) errorMessage = _friendlyErrorMessage(failure!);
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
    } finally {
      isRefreshingDevices = false;
      notifyListeners();
    }
  }

  void _applyComputerDevicesPayload(
    Map<String, dynamic> payload, {
    bool notify = true,
  }) {
    final rawDevices = payload['devices'];
    if (rawDevices is List) {
      computerDevices = rawDevices
          .whereType<Map>()
          .map(ComputerDeviceEntry.fromJson)
          .toList(growable: false);
    }
    final defTarget = payload['defaultTarget']?.toString().trim() ?? '';
    if (defTarget.isNotEmpty) {
      computerDefaultTarget = defTarget;
    }
    computerSelectedDeviceId = payload['selectedDeviceId']?.toString();
    final rawLeases = payload['leases'];
    if (rawLeases is Map) {
      computerLeases = Map<String, dynamic>.from(rawLeases);
    }
    if (payload.containsKey(CloudSandbox.target)) {
      cloudSandbox = CloudSandbox.fromJson(payload[CloudSandbox.target]);
    }
    if (notify) {
      notifyListeners();
    }
  }

  Future<void> refreshComputerDevices() async {
    if (backendUrl.trim().isEmpty) return;
    try {
      final data = await _backendClient.fetchComputerDevices(backendUrl);
      _applyComputerDevicesPayload(data);
    } catch (_) {}
  }

  Future<void> selectDefaultComputerTarget(String target) async {
    final trimmed = target.trim();
    if (trimmed.isEmpty || isRunningDeviceAction) return;
    final lower = trimmed.toLowerCase();
    if (lower == computerDefaultTarget.toLowerCase()) return;
    isRunningDeviceAction = true;
    errorMessage = null;
    notifyListeners();
    try {
      if ((lower == 'local' || lower.startsWith('local:')) &&
          _desktopCompanion.supported &&
          !_desktopCompanion.enabled &&
          _prefs != null) {
        await _desktopCompanion.setEnabled(true, _prefs!);
        await _syncDesktopCompanionSession();
      }
      computerRuntime = Map<String, dynamic>.from(
        await _backendClient.setComputerProvider(backendUrl, trimmed),
      );
      computerDefaultTarget = trimmed;
      computerDisplayUrl = null;
      workspaceCurrentPath = '';
      workspaceEntries = const <Map<String, dynamic>>[];
      await refreshComputerDevices();
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
    } finally {
      isRunningDeviceAction = false;
      notifyListeners();
    }
  }

  Future<void> setLocalComputerPaused(bool paused) async {
    if (_prefs == null || !_desktopCompanion.supported) return;
    await _desktopCompanion.setPaused(paused, _prefs!);
    notifyListeners();
  }

  Future<void> pauseComputerDevice(String deviceId, bool paused) async {
    if (deviceId.trim().isEmpty || _busyComputerDeviceIds.contains(deviceId)) {
      return;
    }
    _busyComputerDeviceIds.add(deviceId);
    errorMessage = null;
    notifyListeners();
    final isLocal = deviceId == localComputerDeviceId && _prefs != null;
    try {
      if (isLocal) {
        await _desktopCompanion.setPaused(paused, _prefs!);
      }
      await _backendClient.pauseComputerDevice(backendUrl, deviceId, paused);
      await refreshComputerDevices();
    } catch (error) {
      if (isLocal) {
        await _desktopCompanion.setPaused(!paused, _prefs!);
      }
      errorMessage = _friendlyErrorMessage(error);
    } finally {
      _busyComputerDeviceIds.remove(deviceId);
      notifyListeners();
    }
  }

  Future<void> renameComputerDevice(String deviceId, String label) async {
    final clean = label.trim();
    if (deviceId.trim().isEmpty ||
        clean.isEmpty ||
        _busyComputerDeviceIds.contains(deviceId)) {
      return;
    }
    _busyComputerDeviceIds.add(deviceId);
    errorMessage = null;
    notifyListeners();
    try {
      await _backendClient.renameComputerDevice(backendUrl, deviceId, clean);
      if (deviceId == localComputerDeviceId && _prefs != null) {
        await _desktopCompanion.setLabel(clean, _prefs!);
      }
      await refreshComputerDevices();
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
    } finally {
      _busyComputerDeviceIds.remove(deviceId);
      notifyListeners();
    }
  }

  Future<Map<String, dynamic>> startComputerPairing() =>
      _backendClient.startComputerPairing(backendUrl);

  Future<Map<String, dynamic>> computerPairingStatus(String code) =>
      _backendClient.computerPairingStatus(backendUrl, code);

  Future<void> revokeComputerDevice(String deviceId) async {
    if (deviceId.trim().isEmpty || _busyComputerDeviceIds.contains(deviceId)) {
      return;
    }
    _busyComputerDeviceIds.add(deviceId);
    errorMessage = null;
    notifyListeners();
    try {
      await _backendClient.revokeComputerDevice(backendUrl, deviceId);
      await refreshComputerDevices();
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
    } finally {
      _busyComputerDeviceIds.remove(deviceId);
      notifyListeners();
    }
  }

  /// Ends the sandbox, which deletes its files.
  Future<void> stopCloudSandbox() async {
    if (isCloudSandboxBusy) return;
    isCloudSandboxBusy = true;
    errorMessage = null;
    notifyListeners();
    try {
      await _backendClient.stopComputer(
        backendUrl,
        deviceTarget: CloudSandbox.target,
      );
      await refreshComputerDevices();
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
    } finally {
      isCloudSandboxBusy = false;
      notifyListeners();
    }
  }

  /// Opens the person's own NeoRouter connection in Settings.
  void openNeoRouterSettings() =>
      openSettings(SettingsPage.models, 'neorouter');

  Future<void> stopAgentOnThisDevice() async {
    final dev = thisComputerDevice;
    final target = dev != null ? dev.target : 'local';
    final runId = dev?.agentRunId;
    try {
      await _backendClient.releaseComputerControl(
        backendUrl,
        deviceTarget: target,
        releaseAll: true,
      );
      if (runId != null && runId.isNotEmpty) {
        await _backendClient.abortAgentRun(backendUrl, runId);
      }
      await refreshComputerDevices();
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
      notifyListeners();
    }
  }

  Future<void> dismissDesktopFirstRunCard() async {
    _desktopFirstRunCardDismissed = true;
    await _prefs?.setBool('desktop.firstRunCardDismissed', true);
    notifyListeners();
  }

  Future<void> dismissThisComputerOffer() async {
    _thisComputerOfferDismissed = true;
    await _prefs?.setBool('desktop.thisComputerOfferDismissed', true);
    notifyListeners();
  }

  /// One step from a local install to an agent that works here: this
  /// computer becomes the agent's, and stays available with the window
  /// closed. Each capability is still granted on first use.
  Future<void> useThisComputer() async {
    await selectComputerProvider('local');
    if (computerProvider != 'local') return;
    if (desktopBackground.supported) await setDesktopRunsInBackground(true);
    await dismissThisComputerOffer();
  }

  Future<void> selectComputerProvider(String provider) async {
    final normalized = provider.trim().toLowerCase();
    if (normalized == computerProvider || isRunningDeviceAction) return;
    if (normalized == 'local' && !_desktopCompanion.supported) {
      errorMessage = appStrings.localComputerControlIsAvailableIn;
      notifyListeners();
      return;
    }
    isRunningDeviceAction = true;
    errorMessage = null;
    notifyListeners();
    try {
      if (normalized == 'local' && _desktopCompanion.supported) {
        await _desktopCompanion.setEnabled(true, _prefs!);
        await _syncDesktopCompanionSession();
        await _desktopCompanion.refreshLocalStatus();
      }
      computerRuntime = Map<String, dynamic>.from(
        await _backendClient.setComputerProvider(backendUrl, normalized),
      );
      computerDisplayUrl = null;
      workspaceCurrentPath = '';
      workspaceEntries = const <Map<String, dynamic>>[];
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
    } finally {
      isRunningDeviceAction = false;
      notifyListeners();
    }
  }

  Future<void> grantLocalComputerPermission(
    String capability, {
    required bool remember,
  }) async {
    if (_prefs == null) return;
    await _desktopCompanion.grantPermission(
      capability,
      _prefs!,
      remember: remember,
    );
    await refreshComputerRuntime(silent: true);
    notifyListeners();
  }

  Future<void> denyLocalComputerPermission(String capability) async {
    await _desktopCompanion.denyPermission(capability);
    await refreshComputerRuntime(silent: true);
    notifyListeners();
  }

  Future<void> revokeLocalComputerPermission(String capability) async {
    if (_prefs == null) return;
    await _desktopCompanion.revokePermission(capability, _prefs!);
    await refreshComputerRuntime(silent: true);
    notifyListeners();
  }

  /// Re-reads this device's OS permissions, for example after one was
  /// repaired, so the panel and the server see the change.
  Future<void> refreshLocalComputerStatus() async {
    if (!_desktopCompanion.enabled) return;
    await _desktopCompanion.refreshLocalStatus();
    notifyListeners();
  }

  Future<void> openLocalComputerSystemPermission(String capability) async {
    final key = capability == 'screen' ? 'screencapture' : 'inputcontrol';
    try {
      await _desktopCompanion.openPermissionSettings(key);
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
      notifyListeners();
    }
  }

  Future<void> startComputerRuntime({String? deviceTarget}) async {
    if (isRunningDeviceAction) return;
    isRunningDeviceAction = true;
    errorMessage = null;
    notifyListeners();
    try {
      computerRuntime = Map<String, dynamic>.from(
        await _backendClient.startComputer(
          backendUrl,
          deviceTarget: deviceTarget,
        ),
      );
      if ((deviceTarget ?? computerProvider) == 'cloud') {
        await _backendClient.acquireComputerControl(
          backendUrl,
          deviceTarget: deviceTarget,
        );
        final display = await _backendClient.createComputerDisplaySession(
          backendUrl,
          deviceTarget: deviceTarget,
        );
        final viewPath = display['viewUrl']?.toString().trim() ?? '';
        if (viewPath.isNotEmpty) {
          computerDisplayUrl = Uri.parse(
            _socketOrigin(),
          ).resolve(viewPath).toString();
        }
      }
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
      await refreshComputerRuntime(silent: true, deviceTarget: deviceTarget);
    } finally {
      isRunningDeviceAction = false;
      notifyListeners();
    }
  }

  Future<void> refreshComputerRuntime({
    bool silent = false,
    String? deviceTarget,
  }) async {
    try {
      computerRuntime = Map<String, dynamic>.from(
        await _backendClient.fetchComputerStatus(
          backendUrl,
          deviceTarget: deviceTarget,
        ),
      );
      teachRuntime = Map<String, dynamic>.from(
        await _backendClient.fetchTeachStatus(backendUrl),
      );
      if (!silent) notifyListeners();
    } catch (error) {
      if (!silent) {
        errorMessage = _friendlyErrorMessage(error);
        notifyListeners();
      }
    }
  }

  Future<void> openComputerDisplayRuntime({String? deviceTarget}) async {
    await _connectComputerDisplayRuntime(
      deviceTarget: deviceTarget,
      interruptAgent: false,
    );
  }

  Future<void> interruptComputerAgentRuntime({String? deviceTarget}) async {
    await _connectComputerDisplayRuntime(
      deviceTarget: deviceTarget,
      interruptAgent: true,
    );
  }

  Future<void> _connectComputerDisplayRuntime({
    String? deviceTarget,
    required bool interruptAgent,
  }) async {
    if (isRunningDeviceAction) return;
    isRunningDeviceAction = true;
    errorMessage = null;
    notifyListeners();
    try {
      final provider = deviceTarget ?? computerProvider;
      if (interruptAgent) {
        await _backendClient.acquireComputerControl(
          backendUrl,
          deviceTarget: deviceTarget,
        );
      }
      if (provider == 'local') {
        await refreshComputerRuntime(silent: true, deviceTarget: deviceTarget);
        return;
      }
      if (!interruptAgent && (computerDisplayUrl?.trim().isNotEmpty ?? false)) {
        await refreshComputerRuntime(silent: true, deviceTarget: deviceTarget);
        return;
      }
      final display = await _backendClient.createComputerDisplaySession(
        backendUrl,
        deviceTarget: deviceTarget,
      );
      computerRuntime = Map<String, dynamic>.from(
        await _backendClient.fetchComputerStatus(
          backendUrl,
          deviceTarget: deviceTarget,
        ),
      );
      final viewPath = display['viewUrl']?.toString().trim() ?? '';
      computerDisplayUrl = viewPath.isEmpty
          ? null
          : Uri.parse(_socketOrigin()).resolve(viewPath).toString();
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
    } finally {
      isRunningDeviceAction = false;
      notifyListeners();
    }
  }

  Future<void> stopComputerRuntime({String? deviceTarget}) async {
    if (isRunningDeviceAction) return;
    isRunningDeviceAction = true;
    errorMessage = null;
    notifyListeners();
    try {
      computerRuntime = Map<String, dynamic>.from(
        await _backendClient.stopComputer(
          backendUrl,
          deviceTarget: deviceTarget,
        ),
      );
      computerDisplayUrl = null;
      teachRuntime = const <String, dynamic>{'status': 'idle'};
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
    } finally {
      isRunningDeviceAction = false;
      notifyListeners();
    }
  }

  Future<void> startTeachRuntime(String goal) async {
    final normalizedGoal = goal.trim();
    if (normalizedGoal.isEmpty || isRunningDeviceAction) return;
    isRunningDeviceAction = true;
    errorMessage = null;
    notifyListeners();
    try {
      teachRuntime = Map<String, dynamic>.from(
        await _backendClient.startTeach(
          backendUrl,
          goal: normalizedGoal,
          agentId: _scopedAgentId,
        ),
      );
      final display = await _backendClient.createComputerDisplaySession(
        backendUrl,
      );
      final viewPath = display['viewUrl']?.toString().trim() ?? '';
      computerDisplayUrl = viewPath.isEmpty
          ? null
          : Uri.parse(_socketOrigin()).resolve(viewPath).toString();
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
    } finally {
      isRunningDeviceAction = false;
      notifyListeners();
    }
  }

  Future<void> stopTeachRuntime() async {
    final id = teachRuntime['id']?.toString().trim() ?? '';
    if (id.isEmpty || isRunningDeviceAction) return;
    isRunningDeviceAction = true;
    errorMessage = null;
    notifyListeners();
    try {
      final result = await _backendClient.stopTeach(backendUrl, sessionId: id);
      teachRuntime = <String, dynamic>{'status': 'completed', ...result};
      await refreshSkills();
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
      await refreshComputerRuntime(silent: true);
    } finally {
      isRunningDeviceAction = false;
      notifyListeners();
    }
  }

  Future<void> cancelTeachRuntime() async {
    final id = teachRuntime['id']?.toString().trim() ?? '';
    if (id.isEmpty || isRunningDeviceAction) return;
    isRunningDeviceAction = true;
    notifyListeners();
    try {
      await _backendClient.cancelTeach(backendUrl, sessionId: id);
      teachRuntime = const <String, dynamic>{'status': 'idle'};
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
    } finally {
      isRunningDeviceAction = false;
      notifyListeners();
    }
  }

  Future<void> launchComputerAppRuntime(
    String app, {
    String? deviceTarget,
  }) async {
    if (isRunningDeviceAction) return;
    isRunningDeviceAction = true;
    errorMessage = null;
    notifyListeners();
    try {
      await _withLocalUserControl(
        () => _backendClient.launchComputerApp(
          backendUrl,
          app: app,
          deviceTarget: deviceTarget,
        ),
        deviceTarget: deviceTarget,
      );
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
    } finally {
      isRunningDeviceAction = false;
      notifyListeners();
    }
  }

  Future<void> executeComputerCommandRuntime(
    String command, {
    String? deviceTarget,
  }) async {
    final normalized = command.trim();
    if (normalized.isEmpty || isRunningDeviceAction) return;
    isRunningDeviceAction = true;
    errorMessage = null;
    notifyListeners();
    try {
      final result = await _withLocalUserControl(
        () => _backendClient.executeComputerCommand(
          backendUrl,
          command: normalized,
          deviceTarget: deviceTarget,
        ),
        deviceTarget: deviceTarget,
      );
      final stdout = result['stdout']?.toString() ?? '';
      final stderr = result['stderr']?.toString() ?? '';
      final exitCode = result['exitCode'];
      computerTerminalOutput = <String>[
        appStrings.arg13(normalized),
        if (stdout.isNotEmpty) stdout.trimRight(),
        if (stderr.isNotEmpty) stderr.trimRight(),
        if (exitCode != null) appStrings.exitArg1(exitCode),
      ].join('\n');
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
    } finally {
      isRunningDeviceAction = false;
      notifyListeners();
    }
  }

  Future<void> refreshComputerBrowser({String? deviceTarget}) async {
    if (isRunningDeviceAction) return;
    isRunningDeviceAction = true;
    errorMessage = null;
    notifyListeners();
    try {
      computerBrowserRuntime = Map<String, dynamic>.from(
        await _backendClient.fetchComputerBrowserStatus(
          backendUrl,
          deviceTarget: deviceTarget,
        ),
      );
      final screenshot = await _backendClient.screenshotComputerBrowser(
        backendUrl,
        deviceTarget: deviceTarget,
      );
      computerBrowserScreenshotPath =
          screenshot['screenshotPath']?.toString() ??
          screenshot['path']?.toString();
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
    } finally {
      isRunningDeviceAction = false;
      notifyListeners();
    }
  }

  Future<void> navigateComputerBrowser(
    String url, {
    String? deviceTarget,
  }) async {
    final normalized = url.trim();
    if (normalized.isEmpty || isRunningDeviceAction) return;
    isRunningDeviceAction = true;
    errorMessage = null;
    notifyListeners();
    try {
      final result = await _withLocalUserControl(
        () => _backendClient.navigateComputerBrowser(
          backendUrl,
          url: normalized,
          deviceTarget: deviceTarget,
        ),
        deviceTarget: deviceTarget,
      );
      computerBrowserRuntime = Map<String, dynamic>.from(result);
      computerBrowserScreenshotPath =
          result['screenshotPath']?.toString() ?? result['path']?.toString();
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
    } finally {
      isRunningDeviceAction = false;
      notifyListeners();
    }
  }

  Future<void> refreshAndroidApps({bool includeSystem = false}) async {
    try {
      final response = await _backendClient.fetchAndroidApps(
        backendUrl,
        includeSystem: includeSystem,
      );
      androidInstalledApps = _jsonStringList(
        response['packages'],
        nestedKeys: const <String>[
          'items',
          'data',
          'results',
          'rows',
          'values',
          'list',
          'packages',
        ],
        fallbackToMapValues: true,
      );
      notifyListeners();
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
      notifyListeners();
    }
  }

  Future<void> _runDeviceAction(
    Future<Map<String, dynamic>> Function() action, {
    bool refreshDevicesAfter = true,
    bool refreshAppsAfter = false,
  }) async {
    if (isRunningDeviceAction) {
      return;
    }
    isRunningDeviceAction = true;
    errorMessage = null;
    notifyListeners();
    try {
      final result = await action();
      final pretty = const JsonEncoder.withIndent('  ').convert(result);
      androidLastResult = pretty;
      final screenshot = result['screenshotPath']?.toString();
      if (screenshot != null && screenshot.isNotEmpty) {
        androidScreenshotPath = screenshot;
      }
      final dumpPath = result['uiDumpPath']?.toString();
      if (dumpPath != null && dumpPath.isNotEmpty) {
        androidUiDumpPath = dumpPath;
      }
      final preview = result['preview'];
      if (preview is List) {
        androidUiPreview = preview
            .whereType<Map<dynamic, dynamic>>()
            .map(
              (item) =>
                  item.map((key, value) => MapEntry(key.toString(), value)),
            )
            .toList();
      }
      if (refreshDevicesAfter) {
        await refreshDevices();
      }
      if (refreshAppsAfter) {
        await refreshAndroidApps();
      }
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
    } finally {
      isRunningDeviceAction = false;
      notifyListeners();
    }
  }

  /// Android-only status poll. Kept separate from [refreshDevices] so a failing
  /// computer runtime cannot blank out the Android panel, and so the boot
  /// progress can be polled cheaply while the emulator comes up.
  Future<void> refreshAndroidRuntime() async {
    if (!isAuthenticated) return;
    try {
      androidRuntime = Map<String, dynamic>.from(
        await _backendClient.fetchAndroidStatus(backendUrl),
      );
      notifyListeners();
    } catch (_) {}
  }

  Future<void> startAndroidRuntime() async {
    await _runDeviceAction(
      () => _backendClient.startAndroidEmulator(backendUrl),
      refreshAppsAfter: false,
    );
  }

  Future<void> stopAndroidRuntime() async {
    await _runDeviceAction(
      () => _backendClient.stopAndroidEmulator(backendUrl),
    );
  }

  Future<void> screenshotAndroidRuntime() async {
    await _runDeviceAction(
      () => _backendClient.screenshotAndroid(backendUrl),
      refreshDevicesAfter: false,
    );
  }

  Future<void> refreshAndroidFrameRuntime() async {
    if (isRunningDeviceAction) {
      return;
    }
    final devices = _jsonMapList(
      androidRuntime['devices'],
      fallbackToMapValues: true,
    );
    final online = devices.any(
      (device) => device['status']?.toString() == 'device',
    );
    if (!online) {
      return;
    }
    try {
      final result = await _backendClient.screenshotAndroid(backendUrl);
      final screenshot = result['screenshotPath']?.toString();
      if (screenshot != null && screenshot.isNotEmpty) {
        androidScreenshotPath = screenshot;
      }
      notifyListeners();
    } catch (_) {}
  }

  /// The person's own input on a companion device seen in the live view:
  /// `click`, `drag`, `scroll`, `type` or `key`, in the device's pixels. It
  /// goes through the same user-control lease as every other manual action,
  /// so it never lands in the middle of an agent's step.
  Future<void> sendComputerInput(
    String action,
    Map<String, Object?> payload, {
    required String deviceTarget,
  }) async {
    try {
      await _withLocalUserControl(
        () => _backendClient.sendComputerInput(
          backendUrl,
          action: action,
          payload: payload,
          deviceTarget: deviceTarget,
        ),
        deviceTarget: deviceTarget,
      );
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
      notifyListeners();
    }
  }

  Future<void> startStreamRuntime({
    required String platform,
    required String deviceId,
    int fps = 10,
    int quality = 70,
  }) async {
    final normalizedDeviceId = deviceId.trim();
    if (normalizedDeviceId.isEmpty) {
      return;
    }
    await _backendClient.startStream(
      backendUrl,
      platform: platform,
      deviceId: normalizedDeviceId,
      fps: fps,
      quality: quality,
    );
  }

  Future<void> stopStreamRuntime({
    required String platform,
    required String deviceId,
  }) async {
    final normalizedDeviceId = deviceId.trim();
    if (normalizedDeviceId.isEmpty) {
      return;
    }
    await _backendClient.stopStream(
      backendUrl,
      platform: platform,
      deviceId: normalizedDeviceId,
    );
  }

  Future<void> dumpAndroidUiRuntime() async {
    await _runDeviceAction(
      () => _backendClient.dumpAndroidUi(backendUrl),
      refreshDevicesAfter: false,
    );
  }

  Future<void> openAndroidAppRuntime({
    required String packageName,
    String? activity,
  }) async {
    await _runDeviceAction(
      () => _backendClient.openAndroidApp(
        backendUrl,
        packageName: packageName,
        activity: activity,
        uiDump: false,
        includeNodes: false,
      ),
      refreshDevicesAfter: false,
    );
  }

  Future<void> openAndroidIntentRuntime({
    String? action,
    String? dataUri,
    String? packageName,
    String? component,
  }) async {
    await _runDeviceAction(
      () => _backendClient.openAndroidIntent(
        backendUrl,
        action: action,
        dataUri: dataUri,
        packageName: packageName,
        component: component,
        uiDump: false,
        includeNodes: false,
      ),
      refreshDevicesAfter: false,
    );
  }

  /// Touch input on the live Android surface.
  ///
  /// Deliberately outside [_runDeviceAction]: that flag disables the whole
  /// Devices panel for the duration, which makes rapid taps flicker and drops
  /// every gesture that lands while another one is still in flight.
  Future<void> _runAndroidInput(
    Future<Map<String, dynamic>> Function() action,
  ) async {
    try {
      final result = await action();
      final screenshot = result['screenshotPath']?.toString();
      if (screenshot != null && screenshot.isNotEmpty) {
        androidScreenshotPath = screenshot;
        notifyListeners();
      } else {
        // Key presses answer without a frame; pull one so the surface follows.
        await refreshAndroidFrameRuntime();
      }
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
      notifyListeners();
    }
  }

  Future<void> tapAndroidRuntime(Map<String, dynamic> payload) async {
    await _runAndroidInput(
      () => _backendClient.tapAndroid(backendUrl, <String, dynamic>{
        ...payload,
        'uiDump': false,
        'includeNodes': false,
      }),
    );
  }

  Future<void> typeAndroidRuntime(Map<String, dynamic> payload) async {
    await _runDeviceAction(
      () => _backendClient.typeAndroid(backendUrl, <String, dynamic>{
        ...payload,
        'uiDump': false,
        'includeNodes': false,
      }),
      refreshDevicesAfter: false,
    );
  }

  Future<void> swipeAndroidRuntime(Map<String, dynamic> payload) async {
    await _runAndroidInput(
      () => _backendClient.swipeAndroid(backendUrl, <String, dynamic>{
        ...payload,
        'uiDump': false,
        'includeNodes': false,
      }),
    );
  }

  Future<void> pressAndroidKeyRuntime(String key) async {
    await _runAndroidInput(
      () => _backendClient.pressAndroidKey(
        backendUrl,
        key: key,
        uiDump: false,
        includeNodes: false,
      ),
    );
  }

  Future<void> waitForAndroidRuntime(Map<String, dynamic> payload) async {
    await _runDeviceAction(
      () => _backendClient.waitForAndroid(backendUrl, payload),
      refreshDevicesAfter: false,
    );
  }

  Future<void> installAndroidApkRuntime({
    required String filename,
    required Uint8List bytes,
  }) async {
    await _runDeviceAction(
      () => _backendClient.installAndroidApk(
        backendUrl,
        filename: filename,
        bytes: bytes,
      ),
      refreshAppsAfter: true,
    );
  }

  String workspaceDownloadUrl(String path, {String? deviceTarget}) {
    return '${_socketOrigin()}/${_backendClient.workspaceDownloadPath(path, deviceTarget: deviceTarget).replaceFirst(RegExp(r'^/'), '')}';
  }

  Future<void> refreshWorkspaceFiles({
    String? path,
    String? deviceTarget,
  }) async {
    if (!isAuthenticated || isLoadingWorkspaceFiles) {
      return;
    }
    isLoadingWorkspaceFiles = true;
    errorMessage = null;
    notifyListeners();
    try {
      final response = await _backendClient.fetchWorkspaceDirectory(
        backendUrl,
        path: path ?? workspaceCurrentPath,
        deviceTarget: deviceTarget,
      );
      workspaceCurrentPath = response['path']?.toString() ?? '';
      workspaceEntries = _jsonMapList(
        response['entries'],
        fallbackToMapValues: true,
      );
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
    } finally {
      isLoadingWorkspaceFiles = false;
      notifyListeners();
    }
  }

  Future<void> openWorkspaceDirectory(
    String path, {
    String? deviceTarget,
  }) async {
    workspaceSelectedFilePath = null;
    workspaceEditorContent = '';
    await refreshWorkspaceFiles(path: path, deviceTarget: deviceTarget);
  }

  Future<void> openWorkspaceFile(String path, {String? deviceTarget}) async {
    if (isLoadingWorkspaceFiles) {
      return;
    }
    isLoadingWorkspaceFiles = true;
    errorMessage = null;
    notifyListeners();
    try {
      final response = await _backendClient.fetchWorkspaceFile(
        backendUrl,
        path: path,
        deviceTarget: deviceTarget,
      );
      workspaceSelectedFilePath = response['path']?.toString() ?? path;
      workspaceEditorContent = response['content']?.toString() ?? '';
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
    } finally {
      isLoadingWorkspaceFiles = false;
      notifyListeners();
    }
  }

  Future<void> saveWorkspaceFile(String content, {String? deviceTarget}) async {
    final path = workspaceSelectedFilePath?.trim() ?? '';
    if (path.isEmpty || isSavingWorkspaceFile) {
      return;
    }
    isSavingWorkspaceFile = true;
    errorMessage = null;
    notifyListeners();
    try {
      await _withLocalUserControl(
        () => _backendClient.saveWorkspaceFile(
          backendUrl,
          path: path,
          content: content,
          deviceTarget: deviceTarget,
        ),
        deviceTarget: deviceTarget,
      );
      workspaceEditorContent = content;
      await refreshWorkspaceFiles(
        path: workspaceCurrentPath,
        deviceTarget: deviceTarget,
      );
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
    } finally {
      isSavingWorkspaceFile = false;
      notifyListeners();
    }
  }

  Future<T> _withLocalUserControl<T>(
    Future<T> Function() action, {
    String? deviceTarget,
  }) async {
    final target = deviceTarget ?? computerProvider;
    if (target != 'local' && !target.startsWith('local:')) return action();
    await _backendClient.acquireComputerControl(
      backendUrl,
      deviceTarget: deviceTarget ?? 'local',
    );
    try {
      return await action();
    } finally {
      try {
        await _backendClient.releaseComputerControl(
          backendUrl,
          deviceTarget: deviceTarget ?? 'local',
        );
      } catch (_) {}
    }
  }

  Future<void> downloadWorkspaceFile(
    String path, {
    String? deviceTarget,
  }) async {
    final normalized = path.trim();
    if (normalized.isEmpty) {
      return;
    }
    final result = await _oauthLauncher.openExternal(
      url: workspaceDownloadUrl(normalized, deviceTarget: deviceTarget),
      label: 'neoagent_workspace_file_download',
    );
    if (!result.launched) {
      errorMessage =
          result.error ?? appStrings.couldNotOpenWorkspaceFileDownload;
      notifyListeners();
    }
  }

  Uri resolveRuntimeAsset(String path) {
    final separator = path.contains('?') ? '&' : '?';
    return _backendClient.resolveAssetUri(
      backendUrl,
      '$path${separator}t=${DateTime.now().millisecondsSinceEpoch}',
    );
  }

  Future<Uint8List> fetchRuntimeAssetBytes(String path) {
    final separator = path.contains('?') ? '&' : '?';
    return _backendClient.fetchBinary(
      backendUrl,
      '$path${separator}t=${DateTime.now().millisecondsSinceEpoch}',
    );
  }

  Map<String, String>? get authenticatedImageHeaders {
    final cookie = _backendClient.sessionCookie;
    if (cookie == null || cookie.isEmpty) {
      return null;
    }
    return <String, String>{'Cookie': cookie};
  }

  Future<void> setDesktopClosePreference({
    required bool askOnClose,
    required bool keepRunningOnClose,
  }) async {
    _desktopAskOnClose = askOnClose;
    _desktopKeepRunningOnClose = keepRunningOnClose;
    await _prefs?.setBool('desktop.askOnClose', askOnClose);
    await _prefs?.setBool('desktop.keepRunningOnClose', keepRunningOnClose);
    notifyListeners();
  }

  Future<void> _loadDesktopLoginItem() async {
    try {
      _desktopStartsAtLogin = await desktopBackground.startsAtLogin();
      // The app may have moved or updated since the entry was written.
      if (_desktopStartsAtLogin) await desktopBackground.refreshLoginItem();
    } catch (error, stackTrace) {
      AppDiagnostics.log(
        'desktop.background',
        'login_item.read_failed',
        error: error,
        stackTrace: stackTrace,
      );
    }
    notifyListeners();
  }

  Future<void> setDesktopStartsAtLogin(bool value) async {
    try {
      await desktopBackground.setStartsAtLogin(value);
      _desktopStartsAtLogin = await desktopBackground.startsAtLogin();
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
    }
    notifyListeners();
  }

  /// Keeps this computer available to the agent with the window closed, or
  /// stops starting at login. Closing still keeps the app in the tray after
  /// turning it off: quitting stays a separate choice.
  Future<void> setDesktopRunsInBackground(bool value) async {
    if (value) {
      await setDesktopClosePreference(
        askOnClose: false,
        keepRunningOnClose: true,
      );
    }
    await setDesktopStartsAtLogin(value);
  }

  Future<void> setDesktopAssistantHotkeyEnabled(bool value) async {
    _desktopAssistantHotkeyEnabled = value;
    await _prefs?.setBool('desktop.assistantHotkeyEnabled', value);
    notifyListeners();
  }

  Future<void> setComposerSendKey(ComposerSendKey key) async {
    _composerSendKey = key;
    await _prefs?.setString(ComposerSendKey.preferenceKey, key.name);
    notifyListeners();
  }

  Future<void> setThemeMode(ThemeMode mode) async {
    _appThemeMode = mode;
    await _prefs?.setString('app.themeMode', mode.name);
    notifyListeners();
  }

  Future<void> setLocationTriggersEnabled(bool value) async {
    _locationTriggersEnabled = value;
    await _prefs?.setBool('mobile.locationTriggersEnabled', value);
    notifyListeners();
  }

  Future<void> setNotificationTriggersEnabled(bool value) async {
    _notificationTriggersEnabled = value;
    await _prefs?.setBool('mobile.notificationTriggersEnabled', value);
    notifyListeners();
  }

  Future<bool> _ensureSocketReady({
    Duration timeout = const Duration(seconds: 5),
  }) async {
    _ensureSocketConnected();
    if (socketConnected && _socket != null) {
      return true;
    }
    final deadline = DateTime.now().add(timeout);
    while (DateTime.now().isBefore(deadline)) {
      await Future<void>.delayed(const Duration(milliseconds: 80));
      if (socketConnected && _socket != null) {
        return true;
      }
    }
    return socketConnected && _socket != null;
  }

  Future<void> ensureLiveVoiceSession() async {
    if (voiceAssistantLiveState.hasActiveSession &&
        voiceAssistantLiveState.transportState == 'connected') {
      return;
    }
    if (_liveVoiceSessionOpenCompleter != null) {
      return _liveVoiceSessionOpenCompleter!.future;
    }
    final ready = await _ensureSocketReady();
    if (!ready || _socket == null) {
      throw StateError(appStrings.liveVoiceConnectionIsNotAvailable);
    }
    final completer = Completer<void>();
    _liveVoiceSessionOpenCompleter = completer;
    await _startLiveVoiceTelecomRouting();
    voiceAssistantLiveState = voiceAssistantLiveState.copyWith(
      state: 'connecting',
      clearError: true,
    );
    notifyListeners();
    _socket!.emit('voice:session_open', <String, dynamic>{
      'agentId': _scopedAgentId,
      if (voiceAssistantLiveState.sessionId.trim().isNotEmpty)
        'sessionId': voiceAssistantLiveState.sessionId.trim(),
    });
    try {
      await completer.future.timeout(
        const Duration(seconds: 20),
        onTimeout: () {
          throw StateError(appStrings.theLiveVoiceModelDidNot);
        },
      );
    } catch (error) {
      await _stopLiveVoiceTelecomRouting();
      voiceAssistantLiveState = voiceAssistantLiveState.copyWith(
        state: 'idle',
        error: _friendlyErrorMessage(error),
      );
      notifyListeners();
      rethrow;
    } finally {
      if (identical(_liveVoiceSessionOpenCompleter, completer)) {
        _liveVoiceSessionOpenCompleter = null;
      }
    }
  }

  /// On Android the call runs as a Telecom call: the earpiece unless the
  /// speaker is chosen, the call's echo canceller, and the screen turning off
  /// at the ear.
  Future<void> _startLiveVoiceTelecomRouting() async {
    if (_liveVoiceTelecomRouting) return;
    try {
      _liveVoiceTelecomRouting = await TelecomBridge.instance
          .startTelecomCallRouting();
    } catch (_) {
      // Call routing is an Android nicety; the session works without it.
    }
  }

  void acceptIncomingAgentCall() {
    final call = incomingAgentCall;
    if (call == null || call.accepting || _socket == null) return;
    incomingAgentCall = call.copyWith(accepting: true);
    lastEndedCall = null;
    unawaited(CallBridge.stopRinging());
    unawaited(
      _AppNotificationService.cancelIncomingCallNotification(call.callId),
    );
    _socket!.emit('voice:call_accept', <String, dynamic>{
      'callId': call.callId,
    });
    notifyListeners();
  }

  /// With [later] the agent hears that the user wants a call back.
  void declineIncomingAgentCall({bool later = false}) {
    final call = incomingAgentCall;
    if (call == null) return;
    if (call.accepting) _abandonedCallId = call.callId;
    _socket?.emit('voice:call_decline', <String, dynamic>{
      'callId': call.callId,
      if (later) 'later': true,
    });
    _clearIncomingAgentCall(call.callId);
    notifyListeners();
  }

  void _clearIncomingAgentCall(String? callId, {bool sessionStarted = false}) {
    final current = incomingAgentCall;
    if (current == null || (callId != null && current.callId != callId)) return;
    _incomingCallExpiryTimer?.cancel();
    _incomingCallExpiryTimer = null;
    incomingAgentCall = null;
    cancelIncomingCallBrowserAlert(current.callId);
    unawaited(
      _AppNotificationService.cancelIncomingCallNotification(current.callId),
    );
    // A started call keeps the screen over the lock screen until it ends.
    if (!sessionStarted) _releaseCallPresentation();
  }

  Future<void> _ringIncomingAgentCall(IncomingAgentCall call) async {
    showIncomingCallBrowserAlert(call.callId, call.agentName);
    if (_supportsDesktopShell) unawaited(desktopBackground.show());
    unawaited(
      CallBridge.startRinging(
        callId: call.callId,
        callerName: call.agentName,
        expiresAt: call.expiresAt,
      ),
    );
    if (!CallBridge.showsSystemCallScreen) {
      unawaited(_AppNotificationService.showIncomingCallNotification(call));
    }
    final broughtForward = await CallBridge.present();
    if (incomingAgentCall?.callId == call.callId) {
      _callBroughtAppForward = _callBroughtAppForward || broughtForward;
    } else if (broughtForward) {
      // The call ended while the app was coming forward.
      unawaited(CallBridge.dismiss(moveToBack: true));
    }
  }

  void _releaseCallPresentation() {
    final moveToBack = _callBroughtAppForward;
    _callBroughtAppForward = false;
    unawaited(CallBridge.dismiss(moveToBack: moveToBack));
  }

  void _handleSystemCallAction(({String callId, String action}) event) {
    if (event.action == CallBridge.endAction) {
      if (_liveVoiceSessionStartedAt != null) unawaited(hangUpVoiceCall());
      return;
    }
    if (incomingAgentCall?.callId != event.callId) {
      _earlySystemCallAction = event;
      return;
    }
    _handleCallNotificationAction(event.callId, event.action);
  }

  void _handleCallNotificationAction(String callId, String action) {
    if (incomingAgentCall?.callId != callId) return;
    if (action == _AppNotificationService.callAnswerActionId) {
      acceptIncomingAgentCall();
    } else if (action == _AppNotificationService.callDeclineActionId) {
      declineIncomingAgentCall();
      notifyListeners();
    }
  }

  /// The name on the call screen: the agent that is calling, or the one the
  /// call is with.
  String get callAgentName {
    final ringing = incomingAgentCall?.agentName.trim() ?? '';
    if (ringing.isNotEmpty) return ringing;
    final active = activeAgent?.displayName.trim() ?? '';
    return active.isNotEmpty ? active : 'NeoAgent';
  }

  Future<void> toggleCallSpeakerphone() async {
    callSpeakerphoneOn = !callSpeakerphoneOn;
    notifyListeners();
    await CallBridge.setSpeakerphone(callSpeakerphoneOn);
  }

  void dismissCallRecap() {
    if (lastEndedCall == null) return;
    lastEndedCall = null;
    notifyListeners();
  }

  // The microphone streams straight to the live model, which decides when a
  // turn ends; there is nothing to buffer or commit on the client.
  Future<void> startLiveVoiceCapture() async {
    if (_isStartingLiveVoice || _liveVoiceCaptureActive) {
      return;
    }
    _isStartingLiveVoice = true;
    _liveVoiceMicMuted = false;
    _pendingLiveVoiceStop = false;
    errorMessage = null;
    AppDiagnostics.log(
      'desktop.assistant',
      'ptt.start_request',
      data: <String, Object?>{
        'hasActiveSession': voiceAssistantLiveState.hasActiveSession,
        'socketConnected': socketConnected,
      },
    );
    notifyListeners();
    // Browsers only let audio start from a user gesture, so the player comes
    // up with the press, before the session answers. Both live providers
    // speak 24 kHz PCM.
    unawaited(
      _liveVoicePlayer.start(sampleRate: 24000).catchError((Object error) {
        AppDiagnostics.log('voice', 'playback.start_failed', error: error);
      }),
    );
    try {
      await ensureLiveVoiceSession();
      final sessionId = voiceAssistantLiveState.sessionId.trim();
      if (!voiceAssistantLiveState.isHandsFree) {
        // Talking over the assistant stops it right away.
        await _liveVoicePlayer.flush();
      }
      _socket?.emit('voice:input_start', <String, dynamic>{
        'sessionId': sessionId,
      });
      await _liveVoiceCapture.start(
        sampleRate: voiceAssistantLiveState.inputSampleRate,
        onChunk: _sendLiveVoiceAudio,
        onError: (Object error, StackTrace stackTrace) {
          AppDiagnostics.log(
            'desktop.assistant',
            'ptt.capture_error',
            error: error,
            stackTrace: stackTrace,
          );
          _handleLiveVoiceCaptureLost(_friendlyErrorMessage(error));
        },
        onStoppedUnexpectedly: () => _handleLiveVoiceCaptureLost(
          appStrings.microphoneCaptureStoppedUnexpectedlyTryAgain,
        ),
      );
      _liveVoiceCaptureActive = true;
      AppDiagnostics.log(
        'desktop.assistant',
        'ptt.capture_started',
        data: <String, Object?>{
          'sessionId': voiceAssistantLiveState.sessionId.trim(),
        },
      );
      if (_pendingLiveVoiceStop) {
        _pendingLiveVoiceStop = false;
        await stopLiveVoiceCapture();
      }
    } catch (error) {
      // A denied or missing microphone must be visible, not look like mute.
      voiceAssistantLiveState = voiceAssistantLiveState.copyWith(
        error: _friendlyErrorMessage(error),
      );
      rethrow;
    } finally {
      _isStartingLiveVoice = false;
      notifyListeners();
    }
  }

  void _sendLiveVoiceAudio(Uint8List chunk) {
    if (_liveVoiceMicMuted) return;
    final socket = _socket;
    final sessionId = voiceAssistantLiveState.sessionId.trim();
    if (socket == null || !socketConnected || sessionId.isEmpty) {
      return;
    }
    socket.emit('voice:audio', <String, dynamic>{
      'sessionId': sessionId,
      'audioBase64': base64Encode(chunk),
    });
  }

  void _handleLiveVoiceCaptureLost(String message) {
    if (!_liveVoiceCaptureActive && !_isStartingLiveVoice) {
      return;
    }
    _liveVoiceCaptureActive = false;
    voiceAssistantLiveState = voiceAssistantLiveState.copyWith(error: message);
    notifyListeners();
  }

  Future<void> _stopLiveVoiceTelecomRouting() async {
    if (!_liveVoiceTelecomRouting) return;
    _liveVoiceTelecomRouting = false;
    await TelecomBridge.instance.stopTelecomCallRouting();
  }

  /// Mutes or unmutes the microphone of a hands-free call. Only the outgoing
  /// microphone audio is affected, never playback or work sounds.
  Future<void> toggleLiveVoiceCapture() async {
    if (_liveVoiceCaptureActive) {
      _liveVoiceMicMuted = !_liveVoiceMicMuted;
      notifyListeners();
      return;
    }
    if (_isStartingLiveVoice) return;
    _liveVoiceMicMuted = false;
    await startLiveVoiceCapture();
  }

  /// Push-to-talk release, or muting a hands-free call.
  Future<void> stopLiveVoiceCapture() async {
    if (_isStartingLiveVoice && !_liveVoiceCaptureActive) {
      _pendingLiveVoiceStop = true;
      return;
    }
    if (!_liveVoiceCaptureActive) {
      return;
    }
    _liveVoiceCaptureActive = false;
    await _liveVoiceCapture.stop();
    final sessionId = voiceAssistantLiveState.sessionId.trim();
    if (sessionId.isNotEmpty) {
      _socket?.emit('voice:input_end', <String, dynamic>{
        'sessionId': sessionId,
      });
    }
    AppDiagnostics.log('desktop.assistant', 'ptt.capture_stopped');
    notifyListeners();
  }

  /// Stops the task the call screen shows, the newest one.
  Future<void> cancelLiveVoiceTask() async {
    final sessionId = voiceAssistantLiveState.sessionId.trim();
    if (sessionId.isEmpty || _socket == null) return;
    _socket!.emit('voice:cancel_task', <String, dynamic>{
      'sessionId': sessionId,
      'runId': voiceAssistantLiveState.activeRunId,
    });
  }

  /// The call's running tasks, as a (re)connected session reports them.
  List<VoiceCallTask> _voiceCallTasksFrom(Map<String, dynamic> payload) {
    final listed = payload['tasks'];
    if (listed is List) {
      return <VoiceCallTask>[
        for (final entry in listed.whereType<Map>())
          VoiceCallTask(
            runId: entry['runId']?.toString() ?? '',
            request: entry['request']?.toString() ?? '',
          ),
      ];
    }
    final runId = payload['activeRunId']?.toString() ?? '';
    return runId.isEmpty
        ? const <VoiceCallTask>[]
        : <VoiceCallTask>[VoiceCallTask(runId: runId)];
  }

  /// Keyboard clicks fill the quiet while a handed-off task runs. Speech,
  /// reconnecting, and an idle call stay silent.
  void _syncVoiceWorkClicks() {
    final play =
        !_liveVoiceHearingSpeech && voiceAssistantLiveState.isWorkingSilently;
    if (!play) {
      _haltVoiceWorkClicks();
      return;
    }
    if (_voiceWorkClicks?.isPlaying == true) return;
    _voiceWorkClickArm?.cancel();
    // Typing waits until speech still playing is heard out: the server stops
    // reporting speech once it has sent it, and on Android typing shares the
    // call track, so speech arriving after it would flush both.
    final delay =
        const Duration(milliseconds: 180) + _liveVoicePlayer.speechRemaining;
    _voiceWorkClickArm = Timer(delay, () {
      _voiceWorkClickArm = null;
      if (_liveVoiceHearingSpeech ||
          !voiceAssistantLiveState.isWorkingSilently) {
        return;
      }
      unawaited(_ensureVoiceWorkClicks());
    });
  }

  Future<void> _ensureVoiceWorkClicks() async {
    final generation = ++_voiceWorkClickGeneration;
    if (_liveVoiceHearingSpeech || !voiceAssistantLiveState.isWorkingSilently) {
      return;
    }
    final List<Uint8List> clicks;
    try {
      final cached = _voiceKeyClickPcm;
      if (cached != null) {
        clicks = cached;
      } else {
        clicks = <Uint8List>[
          for (final asset in voiceWorkTypingAssets)
            voiceWorkTypingFromWav(await _loadAssetBytes(asset)),
        ];
        _voiceKeyClickPcm = clicks;
      }
      await _liveVoicePlayer.prepareWorkClicks(clicks);
    } catch (error, stackTrace) {
      AppDiagnostics.log(
        'voice',
        'work_clicks.unavailable',
        error: error,
        stackTrace: stackTrace,
      );
      return;
    }
    if (generation != _voiceWorkClickGeneration ||
        _liveVoiceHearingSpeech ||
        !voiceAssistantLiveState.isWorkingSilently) {
      return;
    }
    final sampleRate = voiceAssistantLiveState.outputSampleRate;
    final existing = _voiceWorkClicks;
    if (existing == null || existing.sampleRate != sampleRate) {
      existing?.dispose();
      _voiceWorkClicks = VoiceWorkClicks(
        sampleRate: sampleRate,
        clicks: clicks,
      );
    }
    _voiceWorkClicks!.start(_liveVoicePlayer.addWorkClick);
  }

  static Future<Uint8List> _loadAssetBytes(String asset) async {
    final data = await rootBundle.load(asset);
    return data.buffer.asUint8List(data.offsetInBytes, data.lengthInBytes);
  }

  void _haltVoiceWorkClicks() {
    _voiceWorkClickArm?.cancel();
    _voiceWorkClickArm = null;
    _voiceWorkClickGeneration++;
    _voiceWorkClicks?.stop();
    unawaited(_liveVoicePlayer.stopWorkClicks());
  }

  /// The state resets before the async teardown, so an error that arrives
  /// meanwhile (a failed connect reports closed, then why) is not wiped.
  /// [error] keeps the reason a server-ended call stopped on screen.
  Future<void> closeLiveVoiceSession({
    bool cancelTask = false,
    bool tasksSaved = false,
    String? error,
  }) async {
    final sessionId = voiceAssistantLiveState.sessionId.trim();
    final startedAt = _liveVoiceSessionStartedAt;
    if (startedAt != null) {
      final request = voiceAssistantLiveState.activeTaskRequest.trim();
      lastEndedCall = EndedAgentCall(
        agentName: callAgentName,
        duration: DateTime.now().difference(startedAt),
        backgroundTask:
            voiceAssistantLiveState.hasActiveTask && !cancelTask && !tasksSaved
            ? request
            : null,
      );
    }
    if (callSpeakerphoneOn) {
      callSpeakerphoneOn = false;
      unawaited(CallBridge.setSpeakerphone(false));
    }
    _callBroughtAppForward = false;
    unawaited(CallBridge.dismiss());
    _liveVoiceHearingSpeech = false;
    _haltVoiceWorkClicks();
    _liveVoiceCaptureActive = false;
    _liveVoiceMicMuted = false;
    _pendingLiveVoiceStop = false;
    _returnHomeAfterCall = false;
    _liveVoiceSessionStartedAt = null;
    voiceAssistantLiveState = VoiceAssistantLiveState(error: error);
    notifyListeners();
    if (sessionId.isNotEmpty) {
      _socket?.emit('voice:session_close', <String, dynamic>{
        'sessionId': sessionId,
        'cancelTask': cancelTask,
      });
    }
    await _liveVoiceCapture.stop();
    await _liveVoicePlayer.stop();
    await _stopLiveVoiceTelecomRouting();
  }

  bool _matchesLiveVoiceSessionPayload(Map<String, dynamic> payload) {
    final payloadSessionId = payload['sessionId']?.toString().trim() ?? '';
    final activeSessionId = voiceAssistantLiveState.sessionId.trim();
    if (payloadSessionId.isEmpty) {
      return activeSessionId.isEmpty;
    }
    if (activeSessionId.isEmpty) {
      return true;
    }
    return payloadSessionId == activeSessionId;
  }

  /// Transcripts stream in as growing partials of the current speaker's turn;
  /// a final one closes the turn and joins the chat like a typed message.
  void _applyLiveVoiceTranscript(Map<String, dynamic> payload) {
    final role = payload['role']?.toString() == 'assistant'
        ? 'assistant'
        : 'user';
    final content = payload['content']?.toString().trim() ?? '';
    if (content.isEmpty) return;
    final isFinal = payload['final'] == true;
    final timeline = voiceAssistantLiveState.timeline.toList(growable: true);
    final last = timeline.isEmpty ? null : timeline.last;
    if (last != null && last.role == role && !last.isFinal) {
      timeline[timeline.length - 1] = last.copyWith(
        content: content,
        isFinal: isFinal,
      );
    } else {
      timeline.add(
        VoiceTimelineItem(
          id: '${voiceAssistantLiveState.sessionId}:${DateTime.now().microsecondsSinceEpoch}',
          role: role,
          content: content,
          isFinal: isFinal,
          createdAt: DateTime.now(),
        ),
      );
    }
    voiceAssistantLiveState = voiceAssistantLiveState.copyWith(
      timeline: timeline.length > 100
          ? timeline.sublist(timeline.length - 100)
          : timeline,
    );
    if (isFinal) {
      _appendChatMessage(content, role: role, platform: 'voice_live');
    }
  }

  void _appendAssistantChatMessage(
    String content, {
    required String platform,
    bool transient = false,
    Map<String, dynamic> metadata = const <String, dynamic>{},
  }) {
    _appendChatMessage(
      content,
      role: 'assistant',
      platform: platform,
      transient: transient,
      metadata: metadata,
    );
  }

  void _appendUserChatMessage(String content, {required String platform}) {
    _appendChatMessage(content, role: 'user', platform: platform);
  }

  List<ToolEventItem> _capToolEvents(List<ToolEventItem> events) {
    if (events.length <= _maxToolEvents) return events;
    return events.sublist(events.length - _maxToolEvents);
  }

  void _appendToolNote(String summary, {String toolName = 'note'}) {
    final trimmed = summary.trim();
    if (trimmed.isEmpty) {
      return;
    }
    toolEvents = _capToolEvents(<ToolEventItem>[
      ...toolEvents,
      ToolEventItem(
        id: 'note-${DateTime.now().microsecondsSinceEpoch}',
        toolName: toolName,
        type: 'note',
        status: 'completed',
        summary: trimmed,
      ),
    ]);
  }

  Future<RunDetailSnapshot> fetchRunDetail(
    String runId, {
    bool force = false,
  }) async {
    final cached = _runDetailsCache[runId];
    if (!force && cached != null && cached.response.trim().isNotEmpty) {
      return cached;
    }
    final response = await _backendClient.fetchRunSteps(backendUrl, runId);
    final detail = RunDetailSnapshot.fromJson(response);
    _runDetailsCache[runId] = detail;
    return detail;
  }

  /// What models are thinking right now, of every run of the account.
  Stream<RunThinkingEvent> get runThinkingEvents => _runThinkingEvents.stream;

  Future<RunThinkingSnapshot> fetchRunThinking(String runId) async {
    return RunThinkingSnapshot.fromJson(
      await _backendClient.fetchRunThinking(backendUrl, runId),
    );
  }

  Future<List<RunPromptTurn>> fetchRunPromptTurns(String runId) async {
    final response = await _backendClient.fetchRunPromptTurns(
      backendUrl,
      runId,
    );
    final turns = response['turns'];
    if (turns is! List) {
      return const <RunPromptTurn>[];
    }
    return turns
        .whereType<Map<dynamic, dynamic>>()
        .map(RunPromptTurn.fromJson)
        .toList();
  }

  Future<Map<String, dynamic>> fetchHarnessReport() {
    return _backendClient.fetchHarnessReport(
      backendUrl,
      agentId: _scopedAgentId,
    );
  }

  Future<void> requestCaptureNextRun() async {
    await _backendClient.requestCaptureNextRun(
      backendUrl,
      agentId: _scopedAgentId,
    );
  }

  Future<RunPromptSnapshot> fetchRunPrompt(
    String runId,
    String requestId,
  ) async {
    return RunPromptSnapshot.fromJson(
      await _backendClient.fetchRunPrompt(backendUrl, runId, requestId),
    );
  }

  Future<void> deleteRun(String runId) async {
    try {
      await _backendClient.deleteRun(backendUrl, runId);
      _runDetailsCache.remove(runId);
      recentRuns = recentRuns.where((run) => run.id != runId).toList();
      notifyListeners();
      await refreshRunsOnly();
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
      notifyListeners();
    }
  }

  Future<String> transcribeDictationAudio({
    required String audioBase64,
    String mimeType = 'audio/pcm;rate=16000;channels=1',
  }) async {
    final result = await _backendClient.transcribeAudio(
      backendUrl,
      audioBase64: audioBase64,
      mimeType: mimeType,
    );
    return result['transcript']?.toString() ?? '';
  }

  Future<void> sendMessage(
    String task, {
    List<SharedChatAttachment> sharedAttachments =
        const <SharedChatAttachment>[],
  }) async {
    if (activeRoomId case final roomId?) {
      return _postRoomMessage(roomId, task.trim());
    }
    final trimmed = task.trim();
    final normalizedAttachments = sharedAttachments
        .where((item) => item.isValid)
        .toList(growable: false);
    final outgoingTask = _taskWithSharedAttachments(
      trimmed,
      normalizedAttachments,
    );
    final canSteerLiveRun = hasLiveRun && _socket != null && socketConnected;
    if (outgoingTask.isEmpty || (isSendingMessage && !canSteerLiveRun)) {
      return;
    }
    final optimistic = ChatEntry(
      id: '',
      role: 'user',
      content: trimmed.isNotEmpty
          ? trimmed
          : (normalizedAttachments.isNotEmpty
                ? 'Sent shared attachments from mobile app.'
                : outgoingTask),
      platform: 'flutter',
      createdAt: DateTime.now(),
      metadata: normalizedAttachments.isEmpty
          ? const <String, dynamic>{}
          : <String, dynamic>{
              'sharedAttachments': normalizedAttachments
                  .map((item) => item.toJson())
                  .toList(growable: false),
            },
    );
    chatMessages = <ChatEntry>[...chatMessages, optimistic];
    errorMessage = null;
    aiModelsUnavailable = false;
    if (!canSteerLiveRun) {
      isSendingMessage = true;
      toolEvents = const <ToolEventItem>[];
      streamingAssistant = '';
      activeRun = ActiveRunState.pending(outgoingTask);
    }
    notifyListeners();

    var sentOverSocket = false;
    try {
      final originDeviceId =
          localComputerSupported &&
              localComputerEnabled &&
              localComputerDeviceId.trim().isNotEmpty
              ? localComputerDeviceId.trim()
              : null;
      if (_socket != null && socketConnected) {
        _socket!.emit('agent:run', <String, dynamic>{
          'task': outgoingTask,
          'agentId': _scopedAgentId,
          'options': <String, dynamic>{
            'agentId': _scopedAgentId,
            if (originDeviceId != null) 'originDeviceId': originDeviceId,
          },
        });
        sentOverSocket = true;
        return;
      }

      final response = await _backendClient.runTask(
        backendUrl,
        outgoingTask,
        agentId: _scopedAgentId,
        originDeviceId: originDeviceId,
      );
      final content = response['content']?.toString().trim();
      if (content != null && content.isNotEmpty) {
        _appendAssistantChatMessage(content, platform: 'web');
      }
      activeRun = null;
      await refreshRunsOnly();
      await refreshRateLimitUsage();
    } catch (error) {
      if (error is BackendException && error.code == _aiModelsUnavailableCode) {
        activeRun = null;
        _showModelSetupNotice(fromChat: true);
        return;
      }
      final friendlyError = _friendlyErrorMessage(error);
      chatMessages = <ChatEntry>[
        ...chatMessages,
        ChatEntry(
          id: '',
          role: 'assistant',
          content: friendlyError,
          platform: 'flutter',
          createdAt: DateTime.now(),
        ),
      ];
      activeRun = null;
      errorMessage = friendlyError;
      if (error is BackendException && error.statusCode == 429) {
        await refreshRateLimitUsage();
      }
    } finally {
      // Run events end a send over the socket. Nothing else ends one over HTTP,
      // even when the socket came back meanwhile.
      if (!sentOverSocket) {
        isSendingMessage = false;
        notifyListeners();
      }
    }
  }

  /// Answers a question the agent asked as an A2UI surface. The server words
  /// the answer from the surface and starts the next run with it.
  void answerSurface(
    Map<String, dynamic> message,
    Map<String, dynamic>? dataModel,
  ) {
    final socket = _socket;
    if (socket == null || !socketConnected) return;
    final canSteerLiveRun = hasLiveRun;
    if (isSendingMessage && !canSteerLiveRun) return;
    final action = _jsonMap(message['action']);
    final task = (action['userMessage'] ?? action['name'])?.toString() ?? '';
    errorMessage = null;
    if (!canSteerLiveRun) {
      isSendingMessage = true;
      toolEvents = const <ToolEventItem>[];
      streamingAssistant = '';
      activeRun = ActiveRunState.pending(task);
    }
    final originDeviceId =
        localComputerSupported &&
            localComputerEnabled &&
            localComputerDeviceId.trim().isNotEmpty
            ? localComputerDeviceId.trim()
            : null;
    socket.emit('agent:run', <String, dynamic>{
      'task': task,
      'agentId': _scopedAgentId,
      'options': <String, dynamic>{
        'agentId': _scopedAgentId,
        if (originDeviceId != null) 'originDeviceId': originDeviceId,
        'a2ui': <String, dynamic>{'message': message, 'dataModel': dataModel},
      },
    });
    notifyListeners();
  }

  /// Merges [patch] into this agent's behavior config and saves it. The change
  /// shows at once; a failed save restores the previous config.
  Future<void> updateBehaviorConfig(Map<String, dynamic> patch) async {
    final previous = behaviorConfig;
    behaviorConfig = <String, dynamic>{...behaviorConfig, ...patch};
    await saveBehaviorConfig(behaviorConfig);
    if (errorMessage != null) {
      behaviorConfig = previous;
      notifyListeners();
    }
  }

  Future<void> saveBehaviorConfig(Map<String, dynamic> config) async {
    _beginSettingsSave();
    try {
      final response = await _backendClient.saveBehaviorConfig(
        backendUrl,
        config,
        agentId: _scopedAgentId,
      );
      behaviorConfig = response['config'] is Map
          ? Map<String, dynamic>.from(response['config'] as Map)
          : Map<String, dynamic>.from(config);
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
      settingsSaveError = errorMessage;
    } finally {
      _finishSettingsSave();
    }
  }

  void _applyAccountResponse(Map<String, dynamic> response) {
    if (response['user'] is Map) {
      user = Map<String, dynamic>.from(response['user'] as Map);
    }
    if (response['twoFactor'] is Map) {
      accountTwoFactor = Map<String, dynamic>.from(
        response['twoFactor'] as Map,
      );
    }
    final securityKeyRows = response['securityKeys'] ?? response['credentials'];
    if (securityKeyRows is List) {
      accountSecurityKeys = securityKeyRows
          .whereType<Map<dynamic, dynamic>>()
          .map(SecurityKeyItem.fromJson)
          .toList();
    }
    final authProviderRows = response['authProviders'];
    if (authProviderRows is List) {
      linkedAuthProviders = authProviderRows
          .whereType<Map<dynamic, dynamic>>()
          .map(LinkedAuthProviderItem.fromJson)
          .toList();
    }
    final dataSharing = response['dataSharing'];
    if (dataSharing is Map) {
      sharesUsageData = dataSharing['enabled'] == true;
      usageDataSharingSince = DateTime.tryParse(
        dataSharing['since']?.toString() ?? '',
      )?.toLocal();
    }
  }

  Future<bool> setUsageDataSharing(bool enabled) async {
    isSavingDataSharing = true;
    errorMessage = null;
    notifyListeners();
    try {
      _applyAccountResponse(
        await _backendClient.updateDataSharing(
          baseUrl: backendUrl,
          enabled: enabled,
          client: enabled ? await describeClientForDataSharing() : null,
        ),
      );
      return true;
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
      return false;
    } finally {
      isSavingDataSharing = false;
      notifyListeners();
    }
  }

  /// Keeps the shared platform and app version current, once per sign-in.
  Future<void> _reportDataSharingClient(int authCycle) async {
    if (!sharesUsageData || _dataSharingReportedCycle == authCycle) return;
    _dataSharingReportedCycle = authCycle;
    try {
      await _backendClient.reportDataSharingClient(
        baseUrl: backendUrl,
        client: await describeClientForDataSharing(),
      );
    } catch (_) {
      // Best effort: the next sign-in reports again.
      _dataSharingReportedCycle = null;
    }
  }

  void _applySetupProgress(Object? raw) {
    if (raw is! Map) return;
    final setup = Map<String, dynamic>.from(raw);
    setupProfile = setup['profile']?.toString() == 'full' ? 'full' : 'quick';
    setupComplete = setup['complete'] != false;
    setupOpenSections = (setup['openSections'] as List? ?? const [])
        .map((section) => section.toString())
        .where((section) => section.isNotEmpty)
        .toList(growable: false);
  }

  static const String _aiModelsUnavailableCode = 'AI_MODELS_UNAVAILABLE';

  /// Whether at least one chat model can actually be used right now.
  bool get hasUsableChatModel => supportedModels.any(
    (model) => model.available && !model.id.startsWith('tool:'),
  );

  /// True when chat cannot work until someone adds an AI provider key.
  bool get needsModelSetup =>
      aiModelsUnavailable || (hasLoadedInitialData && !hasUsableChatModel);

  /// [fromChat] marks a message the person just sent from the chat, as
  /// opposed to a background or voice run.
  void _showModelSetupNotice({bool fromChat = false}) {
    aiModelsUnavailable = true;
    errorMessage = null;
    unawaited(refreshAiCatalog());
    if (fromChat && isAdmin) unawaited(_takeAdminToModelSetup());
  }

  /// An admin whose message could not run because the server has no AI
  /// provider at all is taken to where one is added for everyone. With a
  /// provider already there the cause is model choice, which the chat's own
  /// setup card covers, so they stay put.
  Future<void> _takeAdminToModelSetup() async {
    final providers = await fetchServerProviders().catchError(
      (_) => const <ServerProviderSetting>[],
    );
    final hasProvider = providers.any(
      (provider) => provider.powersChat && provider.configured,
    );
    // Only while they are still looking at the chat the failure came from,
    // and the fetch actually answered.
    if (hasProvider ||
        providers.isEmpty ||
        selectedSection != AppSection.chat ||
        !needsModelSetup) {
      return;
    }
    openAdmin(tab: 'providers', returnToChat: true);
  }

  /// The server-wide AI provider settings. Admins only.
  Future<List<ServerProviderSetting>> fetchServerProviders() async {
    final data = await _backendClient.fetchAdminProviders(backendUrl);
    return _jsonMapList(data['providers'])
        .map(ServerProviderSetting.fromJson)
        .where((provider) => provider.key.isNotEmpty)
        .toList(growable: false);
  }

  /// Whether any connected integration provides one of [appIds], for example
  /// `gmail`/`outlook` for email or `calendar`.
  bool hasConnectedIntegrationApp(Set<String> appIds) =>
      officialIntegrations.any(
        (integration) => integration.apps.any(
          (app) => appIds.contains(app.id) && app.connection.connected,
        ),
      );

  /// Whether the agent's own computer can run: null until the first status
  /// arrives, then whether the runtime reports itself ready.
  bool? get computerRuntimeAvailable {
    if (!hasLoadedInitialData) return null;
    if (computerRuntime['state']?.toString() == 'error') return false;
    if (computerRuntime['provider']?.toString() == 'local') {
      final local = _jsonMap(_jsonMap(computerRuntime['providers'])['local']);
      return local['connected'] == true;
    }
    return _jsonMap(computerRuntime['readiness'])['ready'] == true;
  }

  Future<void> refreshAiCatalog() async {
    if (!isAuthenticated) return;
    try {
      final agentId = _scopedAgentId;
      final modelsResponse = await _backendClient.fetchSupportedModels(
        backendUrl,
        agentId: agentId,
      );
      final providersResponse = await _backendClient.fetchAiProviders(
        backendUrl,
        agentId: agentId,
      );
      final systemOneModelsResponse = await _backendClient.fetchSystemOneModels(
        backendUrl,
        agentId: agentId,
      );
      supportedModels = _decodeModelList(
        'supported_models',
        modelsResponse['models'],
        ModelMeta.fromJson,
        fallbackToMapValues: true,
      );
      systemOneModels = _decodeModelList(
        'system_one_models',
        systemOneModelsResponse['models'],
        ModelMeta.fromJson,
      );
      aiProviders = _decodeModelList(
        'ai_providers',
        providersResponse['providers'],
        AiProviderMeta.fromJson,
        fallbackToMapValues: true,
      );
      notifyListeners();
    } catch (_) {
      // Keep whatever catalog is already in memory rather than clearing it.
    }
  }

  Future<void> refreshAccountSettings() async {
    if (!isAuthenticated) return;
    isLoadingAccountSettings = true;
    errorMessage = null;
    notifyListeners();
    try {
      _applyAccountResponse(await _backendClient.fetchAccount(backendUrl));
      usageAndLimits = AccountUsageAndLimits.fromJson(
        await _backendClient.fetchAccountUsage(backendUrl),
      );
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
    } finally {
      isLoadingAccountSettings = false;
      notifyListeners();
    }
  }

  Future<void> refreshRateLimitUsage() async {
    if (!isAuthenticated) return;
    try {
      usageAndLimits = AccountUsageAndLimits.fromJson(
        await _backendClient.fetchAccountUsage(backendUrl),
      );
      notifyListeners();
    } catch (_) {}
  }

  // ── Delegated access (managed / managing accounts) ───────────────────────

  Future<void> refreshAccess() async {
    if (!isAuthenticated) return;
    isLoadingAccess = true;
    notifyListeners();
    try {
      _applyAccessSummary(await _backendClient.fetchDelegation(backendUrl));
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
    } finally {
      isLoadingAccess = false;
      notifyListeners();
    }
  }

  void _applyAccessSummary(Map<String, dynamic> json) {
    final summary = AccessSummary.fromJson(json);
    accessSummary = summary;
    // Admin is granted and revoked from the operator side; keep the Admin tab
    // in step with what the server just said.
    final current = user;
    if (current != null && (current['isAdmin'] == true) != summary.isAdmin) {
      user = <String, dynamic>{...current, 'isAdmin': summary.isAdmin};
    }
  }

  Future<bool> _changeAccess(
    Future<Map<String, dynamic>> Function() request,
  ) async {
    errorMessage = null;
    try {
      _applyAccessSummary(await request());
      return true;
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
      return false;
    } finally {
      notifyListeners();
    }
  }

  /// Throws [BackendException] carrying the server's reason (expired, revoked,
  /// already used, ...) so the confirmation dialog can show it.
  Future<DelegationInvitePreview> previewDelegationInvite(String link) async {
    return DelegationInvitePreview.fromJson(
      await _backendClient.previewDelegationInvite(backendUrl, link),
    );
  }

  /// Throws like [previewDelegationInvite]: the link can change between the
  /// preview and the confirmation.
  Future<void> redeemDelegationInvite(String link) async {
    _applyAccessSummary(
      await _backendClient.redeemDelegationInvite(backendUrl, link),
    );
    notifyListeners();
  }

  Future<bool> leaveManager() {
    return _changeAccess(() => _backendClient.leaveDelegation(backendUrl));
  }

  /// Returns the shareable link. Throws on failure so the dialog stays open
  /// with the reason.
  Future<String> createDelegationInvite({
    required String label,
    required List<String> permissions,
    required int? expiresInHours,
    required bool singleUse,
  }) async {
    final response = await _backendClient.createDelegationInvite(
      backendUrl,
      label: label,
      permissions: permissions,
      expiresInHours: expiresInHours,
      singleUse: singleUse,
    );
    unawaited(refreshAccess());
    return response['link']?.toString() ?? '';
  }

  Future<bool> revokeDelegationInvite(String inviteId) {
    return _changeAccess(
      () => _backendClient.revokeDelegationInvite(backendUrl, inviteId),
    );
  }

  Future<bool> releaseManagedAccount(int userId) {
    return _changeAccess(
      () => _backendClient.releaseManagedAccount(backendUrl, userId),
    );
  }

  Future<bool> setManagedPermission(int userId, String key, bool allowed) {
    return _changeAccess(
      () => _backendClient.setManagedPermission(
        backendUrl,
        userId: userId,
        permission: key,
        allowed: allowed,
      ),
    );
  }

  /// The shared account routes: export, deletion, email and sessions.
  NeoAccountApi get accountApi => _backendClient.accountApi(backendUrl);

  Future<bool> updateAccountEmail({
    required String email,
    required String currentPassword,
    String code = '',
  }) async {
    isSavingAccountSettings = true;
    settingsSaveError = null;
    errorMessage = null;
    notifyListeners();
    try {
      _applyAccountResponse(
        await accountApi.changeEmail(
          email,
          NeoIdentity(password: currentPassword, code: code),
        ),
      );
      return true;
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
      settingsSaveError = errorMessage;
      return false;
    } finally {
      isSavingAccountSettings = false;
      notifyListeners();
    }
  }

  Future<bool> updateAccountPassword({
    required String currentPassword,
    required String newPassword,
  }) async {
    isSavingAccountSettings = true;
    settingsSaveError = null;
    errorMessage = null;
    notifyListeners();
    try {
      _applyAccountResponse(
        await _backendClient.updateAccountPassword(
          baseUrl: backendUrl,
          currentPassword: currentPassword,
          newPassword: newPassword,
        ),
      );
      return true;
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
      settingsSaveError = errorMessage;
      return false;
    } finally {
      isSavingAccountSettings = false;
      notifyListeners();
    }
  }

  Future<bool> updateAccountDisplayName({required String displayName}) async {
    isSavingAccountSettings = true;
    settingsSaveError = null;
    errorMessage = null;
    notifyListeners();
    try {
      _applyAccountResponse(
        await _backendClient.updateAccountDisplayName(
          baseUrl: backendUrl,
          displayName: displayName,
        ),
      );
      return true;
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
      settingsSaveError = errorMessage;
      return false;
    } finally {
      isSavingAccountSettings = false;
      notifyListeners();
    }
  }

  Future<void> linkAccountProvider(String provider) async {
    isSavingAccountSettings = true;
    settingsSaveError = null;
    errorMessage = null;
    notifyListeners();
    try {
      final begin = await _backendClient.beginProviderAuth(
        baseUrl: backendUrl,
        provider: provider,
        mode: 'link',
      );
      final url = begin['url']?.toString();
      final state = begin['state']?.toString();
      if (url == null || state == null || url.isEmpty || state.isEmpty) {
        throw Exception(appStrings.providerLinkingCouldNotBeStarted);
      }
      final launchResult = await _oauthLauncher.launch(
        url: url,
        provider: provider,
      );
      if (!launchResult.launched) {
        throw Exception(
          launchResult.error ?? appStrings.couldNotOpenTheProviderLinking,
        );
      }
      await _pollForProviderAuthCompletion(
        state,
        isActive: () => isSavingAccountSettings,
      );
      await refreshAccountSettings();
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
      settingsSaveError = errorMessage;
    } finally {
      isSavingAccountSettings = false;
      notifyListeners();
    }
  }

  Future<void> unlinkAccountProvider(int providerLinkId) async {
    isSavingAccountSettings = true;
    settingsSaveError = null;
    errorMessage = null;
    notifyListeners();
    try {
      _applyAccountResponse(
        await _backendClient.unlinkAccountProvider(
          baseUrl: backendUrl,
          providerLinkId: providerLinkId,
        ),
      );
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
      settingsSaveError = errorMessage;
    } finally {
      isSavingAccountSettings = false;
      notifyListeners();
    }
  }

  bool get supportsSecurityKeys => _webAuthnClient.isSupported;

  Map<String, dynamic> _asJsonMap(Object? value) {
    if (value is Map) return Map<String, dynamic>.from(value);
    return const <String, dynamic>{};
  }

  Future<void> registerSecurityKey({required String label}) async {
    isConfiguringTwoFactor = true;
    errorMessage = null;
    notifyListeners();
    try {
      final begin = await _backendClient.beginSecurityKeyRegistration(
        backendUrl,
      );
      final options = _asJsonMap(begin['options']);
      if (options.isEmpty) {
        throw Exception(appStrings.theSecurityKeyRegistrationCouldNot);
      }
      final attestation = await _webAuthnClient.createCredential(options);
      _applyAccountResponse(
        await _backendClient.completeSecurityKeyRegistration(
          baseUrl: backendUrl,
          response: attestation,
          label: label.trim(),
        ),
      );
    } on WebAuthnException catch (error) {
      if (!error.cancelled) {
        errorMessage = error.message;
      }
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
    } finally {
      isConfiguringTwoFactor = false;
      notifyListeners();
    }
  }

  Future<void> renameSecurityKey({
    required int id,
    required String label,
  }) async {
    isConfiguringTwoFactor = true;
    errorMessage = null;
    notifyListeners();
    try {
      _applyAccountResponse(
        await _backendClient.renameSecurityKey(
          baseUrl: backendUrl,
          id: id,
          label: label.trim(),
        ),
      );
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
    } finally {
      isConfiguringTwoFactor = false;
      notifyListeners();
    }
  }

  Future<void> removeSecurityKey(int id) async {
    isConfiguringTwoFactor = true;
    errorMessage = null;
    notifyListeners();
    try {
      _applyAccountResponse(
        await _backendClient.deleteSecurityKey(baseUrl: backendUrl, id: id),
      );
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
    } finally {
      isConfiguringTwoFactor = false;
      notifyListeners();
    }
  }

  Future<void> signInWithSecurityKey({String? username}) async {
    isUsingSecurityKey = true;
    isAuthenticating = true;
    errorMessage = null;
    authInfoMessage = null;
    notifyListeners();

    try {
      final begin = await _backendClient.beginSecurityKeyLogin(
        baseUrl: backendUrl,
        username: username?.trim(),
      );
      final options = _asJsonMap(begin['options']);
      if (options.isEmpty) {
        throw Exception(appStrings.securityKeySignInCouldNot);
      }
      final assertion = await _webAuthnClient.getAssertion(options);
      final response = await _backendClient.completeSecurityKeyLogin(
        baseUrl: backendUrl,
        response: assertion,
      );
      if (response['requiresTwoFactor'] == true) {
        final responseUser = _asJsonMap(response['user']);
        pendingTwoFactorUsername = responseUser['username']?.toString() ?? '';
        isAwaitingTwoFactor = true;
        isAuthenticated = false;
        await _persistCredentials();
        return;
      }
      await _completeAuthenticatedResponse(
        response,
        fallbackUsername: username,
        authMethod: 'security_key',
        retentionErrorMessage: appStrings.securityKeySignInCompletedBut,
      );
    } on WebAuthnException catch (error) {
      if (!error.cancelled) {
        errorMessage = error.message;
      }
      isAuthenticated = false;
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
      isAuthenticated = false;
    } finally {
      isUsingSecurityKey = false;
      isAuthenticating = false;
      notifyListeners();
    }
  }

  Future<Map<String, dynamic>?> beginTwoFactorSetup(
    String currentPassword,
  ) async {
    isConfiguringTwoFactor = true;
    errorMessage = null;
    notifyListeners();
    try {
      final response = await _backendClient.beginTwoFactorSetup(
        baseUrl: backendUrl,
        currentPassword: currentPassword,
      );
      if (response['status'] is Map) {
        accountTwoFactor = Map<String, dynamic>.from(response['status'] as Map);
      }
      return response;
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
      return null;
    } finally {
      isConfiguringTwoFactor = false;
      notifyListeners();
    }
  }

  Future<List<String>> enableTwoFactor(String code) async {
    isConfiguringTwoFactor = true;
    errorMessage = null;
    notifyListeners();
    try {
      final response = await _backendClient.enableTwoFactor(
        baseUrl: backendUrl,
        code: code,
      );
      if (response['status'] is Map) {
        accountTwoFactor = Map<String, dynamic>.from(response['status'] as Map);
      }
      return _jsonStringList(
        response['recoveryCodes'],
        nestedKeys: const <String>[
          'items',
          'data',
          'results',
          'rows',
          'values',
          'list',
          'recoveryCodes',
          'codes',
        ],
        fallbackToMapValues: true,
      );
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
      return const <String>[];
    } finally {
      isConfiguringTwoFactor = false;
      notifyListeners();
    }
  }

  Future<void> disableTwoFactor({
    required String currentPassword,
    required String code,
  }) async {
    isConfiguringTwoFactor = true;
    errorMessage = null;
    notifyListeners();
    try {
      final response = await _backendClient.disableTwoFactor(
        baseUrl: backendUrl,
        currentPassword: currentPassword,
        code: code,
      );
      if (response['status'] is Map) {
        accountTwoFactor = Map<String, dynamic>.from(response['status'] as Map);
      }
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
    } finally {
      isConfiguringTwoFactor = false;
      notifyListeners();
    }
  }

  Future<List<String>> regenerateRecoveryCodes({
    required String currentPassword,
    required String code,
  }) async {
    isConfiguringTwoFactor = true;
    errorMessage = null;
    notifyListeners();
    try {
      final response = await _backendClient.regenerateRecoveryCodes(
        baseUrl: backendUrl,
        currentPassword: currentPassword,
        code: code,
      );
      if (response['status'] is Map) {
        accountTwoFactor = Map<String, dynamic>.from(response['status'] as Map);
      }
      return _jsonStringList(
        response['recoveryCodes'],
        nestedKeys: const <String>[
          'items',
          'data',
          'results',
          'rows',
          'values',
          'list',
          'recoveryCodes',
          'codes',
        ],
        fallbackToMapValues: true,
      );
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
      return const <String>[];
    } finally {
      isConfiguringTwoFactor = false;
      notifyListeners();
    }
  }

  Future<SkillDocument> fetchSkillDocument(String name) async {
    return SkillDocument.fromJson(
      await _backendClient.fetchSkillDocument(backendUrl, name),
    );
  }

  Future<void> saveSkillContent({
    required String name,
    required String content,
  }) async {
    await _backendClient.saveSkillContent(
      backendUrl,
      name: name,
      content: content,
    );
    await refreshSkills();
  }

  Future<void> createSkill({
    required String filename,
    required String content,
  }) async {
    await _backendClient.createSkill(
      backendUrl,
      filename: filename,
      content: content,
    );
    await refreshSkills();
  }

  /// Flips the switch right away; the server's answer settles it.
  Future<void> setSkillEnabled(String name, bool enabled) async {
    skills = skills
        .map((skill) => skill.name == name ? skill.withEnabled(enabled) : skill)
        .toList();
    notifyListeners();
    try {
      await _backendClient.setSkillEnabled(
        backendUrl,
        name: name,
        enabled: enabled,
      );
    } finally {
      await refreshSkills();
    }
  }

  Future<void> deleteSkill(String name) async {
    await _backendClient.deleteSkill(backendUrl, name);
    await refreshSkills();
  }

  Future<List<SkillsShItem>> searchSkillsSh(String query) async {
    final rows = await _backendClient.searchSkillsSh(backendUrl, query);
    return rows.map(SkillsShItem.fromJson).toList();
  }

  Future<List<SkillsShItem>> featuredSkillsSh(String list) async {
    final rows = await _backendClient.featuredSkillsSh(backendUrl, list);
    return rows.map(SkillsShItem.fromJson).toList();
  }

  // ── Custom integrations ───────────────────────────────────────────────

  Future<void> refreshCustomIntegrationStatus() async {
    final authCycle = _authCycle;
    final status = await _backendClient.fetchCustomIntegrationStatus(
      backendUrl,
    );
    if (authCycle != _authCycle) return;
    customIntegrationsEnabled = status['enabled'] == true;
    notifyListeners();
  }

  /// What a zip would add; nothing is installed.
  Future<CustomIntegrationReview> inspectCustomIntegration({
    required String filename,
    required Uint8List bytes,
  }) async => CustomIntegrationReview.fromJson(
    await _backendClient.uploadCustomIntegration(
      backendUrl,
      filename: filename,
      bytes: bytes,
      install: false,
    ),
  );

  /// Installs a zip, or updates the integration of the same name.
  Future<CustomIntegrationReview> installCustomIntegration({
    required String filename,
    required Uint8List bytes,
  }) async {
    final installed = CustomIntegrationReview.fromJson(
      await _backendClient.uploadCustomIntegration(
        backendUrl,
        filename: filename,
        bytes: bytes,
        install: true,
      ),
    );
    await refreshSkills();
    return installed;
  }

  Future<void> removeCustomIntegration(String providerId) async {
    await _backendClient.removeCustomIntegration(
      backendUrl,
      providerId.replaceFirst('custom_', ''),
    );
    await refreshSkills();
  }

  /// Offers an integration to everybody on the server, or takes it back.
  Future<void> shareCustomIntegration(
    String providerId, {
    required bool shared,
  }) async {
    await _backendClient.shareCustomIntegration(
      backendUrl,
      providerId.replaceFirst('custom_', ''),
      shared: shared,
    );
    await refreshSkills();
  }

  Future<NeoDownload> downloadCustomIntegrationStarter() =>
      _backendClient.downloadCustomIntegrationStarter(backendUrl);

  // ── Skills & plugins hub ──────────────────────────────────────────────

  Future<void> refreshHub() async {
    final result = await _backendClient.fetchHubInstalled(backendUrl);
    _setHubPackages(result['packages']);
  }

  void _setHubPackages(Object? rows) {
    hubPackages = HubPackage.list(rows);
    notifyListeners();
  }

  /// A package change touches its skills and the MCP servers it brings.
  Future<void> _refreshInstalled() async {
    await Future.wait(<Future<void>>[
      refreshHub(),
      refreshSkills(),
      refreshMcp(),
    ]);
  }

  Future<List<HubCatalogPackage>> fetchHubCatalog() async {
    final result = await _backendClient.fetchHubCatalog(backendUrl);
    return HubCatalogPackage.list(result['packages']);
  }

  Future<void> checkHubUpdates() async {
    final result = await _backendClient.checkHubUpdates(backendUrl);
    _setHubPackages(result['packages']);
  }

  /// Fetches and scans a package; nothing is installed until [installHub].
  Future<HubInspection> inspectHubSource(String source) async {
    return HubInspection.fromJson(
      await _backendClient.inspectHubSource(
        backendUrl,
        source,
        agentId: _scopedAgentId,
      ),
    );
  }

  Future<HubInspection> inspectHubArchive({
    required String filename,
    required Uint8List bytes,
  }) async {
    return HubInspection.fromJson(
      await _backendClient.inspectHubArchive(
        backendUrl,
        filename: filename,
        bytes: bytes,
        agentId: _scopedAgentId,
      ),
    );
  }

  /// The current agent's setup as a plugin archive.
  Future<NeoDownload> exportHubSetup() {
    return _backendClient.exportHubSetup(backendUrl, agentId: _scopedAgentId);
  }

  /// Installs an inspected package. [accept] confirms a high-risk scan.
  Future<List<HubSkipped>> installHub(String token, {bool accept = false}) async {
    final result = await _backendClient.installHubPackage(
      backendUrl,
      token: token,
      accept: accept,
    );
    await _refreshInstalled();
    return HubSkipped.list(result['skipped']);
  }

  Future<HubUpdateResult> updateHubPackage(
    String id, {
    bool accept = false,
  }) async {
    final result = HubUpdateResult.fromJson(
      await _backendClient.updateHubPackage(backendUrl, id, accept: accept),
    );
    await _refreshInstalled();
    return result;
  }

  Future<List<HubUpdateResult>> updateAllHubPackages() async {
    final result = await _backendClient.updateAllHubPackages(backendUrl);
    await _refreshInstalled();
    return HubUpdateResult.list(result['results']);
  }

  Future<void> setHubPackageSwitches(
    String id, {
    bool? enabled,
    bool? autoUpdate,
  }) async {
    try {
      await _backendClient.setHubPackageSwitches(
        backendUrl,
        id,
        enabled: enabled,
        autoUpdate: autoUpdate,
      );
    } finally {
      await _refreshInstalled();
    }
  }

  Future<void> removeHubPackage(String id) async {
    await _backendClient.removeHubPackage(backendUrl, id);
    await _refreshInstalled();
  }

  Future<HubSettings> fetchHubSettings(String id) async {
    return HubSettings.fromJson(
      await _backendClient.fetchHubSettings(backendUrl, id),
    );
  }

  Future<void> saveHubSettings(String id, Map<String, dynamic> values) async {
    await _backendClient.saveHubSettings(backendUrl, id, values);
  }

  Future<void> connectOfficialIntegration(
    String providerId, {
    required String appId,
  }) async {
    final busyKey = '$providerId:$appId:connect';
    if (_busyOfficialIntegrationKeys.contains(busyKey)) {
      return;
    }

    final before = _findOfficialIntegrationApp(providerId, appId);
    final beforeCount = before?.accounts.length ?? 0;
    final beforeLatest = before?.accounts
        .map((account) => account.lastConnectedAt)
        .whereType<DateTime>()
        .fold<DateTime?>(null, (latest, value) {
          if (latest == null || value.isAfter(latest)) {
            return value;
          }
          return latest;
        });

    _busyOfficialIntegrationKeys.add(busyKey);
    errorMessage = null;
    notifyListeners();

    try {
      final connectingAgentId = _scopedAgentId;
      final response = await _backendClient.connectOfficialIntegration(
        backendUrl,
        providerId,
        appId: appId,
        memorySweep:
            before?.memorySweep == true &&
            isMemorySweepEnabled(providerId, appId),
        agentId: connectingAgentId,
      );
      if (providerId == 'tailscale' &&
          response['status'] == 'interactive_connect') {
        final sessionId = response['sessionId']?.toString() ?? '';
        final loginUrl = response['loginUrl']?.toString() ?? '';
        if (sessionId.isEmpty || loginUrl.isEmpty) {
          throw StateError(appStrings.integrationDidNotReturnA);
        }
        final signIn = (sessionId, connectingAgentId);
        _tailscaleSignIn = signIn;
        _tailscaleLoginUrl = loginUrl;
        notifyListeners();
        var connected = false;
        try {
          await openTailscaleSignIn();
          connected = await TailscaleService(_backendClient).waitForSignIn(
            backendUrl,
            sessionId,
            connectingAgentId,
            () => _tailscaleSignIn == signIn,
          );
          if (connected) await refreshSkills();
        } finally {
          try {
            if (!connected) {
              await TailscaleService(
                _backendClient,
              ).cancelSignIn(backendUrl, sessionId, connectingAgentId);
            }
          } finally {
            if (_tailscaleSignIn == signIn) {
              _tailscaleSignIn = null;
              _tailscaleLoginUrl = null;
            }
          }
        }
        return;
      }
      final url = response['url']?.toString();
      final status = response['status']?.toString() ?? '';
      if ((status != 'oauth_redirect' && status != 'interactive_connect') ||
          url == null ||
          url.isEmpty) {
        throw Exception(appStrings.integrationDidNotReturnA);
      }

      final launchResult = await _oauthLauncher.launch(
        url: url,
        provider: providerId,
        // NeoRecall (and other providers) may require 2FA before consent.
        timeout: const Duration(minutes: 5),
      );
      if (!launchResult.launched) {
        throw Exception(
          launchResult.error ?? appStrings.failedToLaunchOauthFlow,
        );
      }
      if (launchResult.completed) {
        await refreshSkills();
        return;
      }
      if (launchResult.error != null) {
        throw Exception(launchResult.error!);
      }

      await _pollForOfficialIntegrationConnection(
        providerId,
        appId: appId,
        previousAccountCount: beforeCount,
        previousLatestConnectedAt: beforeLatest,
      );
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
    } finally {
      _busyOfficialIntegrationKeys.remove(busyKey);
      notifyListeners();
    }
  }

  /// The latest mail import for this account: live socket updates win over
  /// the state the last integration snapshot carried.
  MemorySweepProgress? memorySweepFor(OfficialIntegrationAccountItem account) =>
      _liveMemorySweeps[account.id] ?? account.memoryCoverage.sweep;

  Future<void> cancelTailscaleSignIn() async {
    final signIn = _tailscaleSignIn;
    if (signIn == null) return;
    await TailscaleService(
      _backendClient,
    ).cancelSignIn(backendUrl, signIn.$1, signIn.$2);
    if (_tailscaleSignIn == signIn) {
      _tailscaleSignIn = null;
      _tailscaleLoginUrl = null;
    }
    notifyListeners();
  }

  Future<void> openTailscaleSignIn() async {
    final url = _tailscaleLoginUrl;
    if (url == null) return;
    final result = await _oauthLauncher.openExternal(
      url: url,
      label: 'Tailscale',
    );
    if (!result.launched) {
      throw StateError(result.error ?? appStrings.failedToLaunchOauthFlow);
    }
  }

  /// Whether connecting this app imports its important past mail into
  /// memory. On unless the user unticked it.
  bool isMemorySweepEnabled(String providerId, String appId) =>
      !_memorySweepOptOutKeys.contains('$providerId:$appId');

  void setMemorySweepEnabled(String providerId, String appId, bool enabled) {
    final key = '$providerId:$appId';
    final changed = enabled
        ? _memorySweepOptOutKeys.remove(key)
        : _memorySweepOptOutKeys.add(key);
    if (changed) notifyListeners();
  }

  /// Imports past mail of every connected account of this app that is not
  /// in memory yet. The server runs it in the background.
  Future<void> importPastEmails(String providerId, String appId) async {
    final busyKey = '$providerId:$appId:sweep';
    if (_busyOfficialIntegrationKeys.contains(busyKey)) {
      return;
    }

    _busyOfficialIntegrationKeys.add(busyKey);
    errorMessage = null;
    notifyListeners();

    try {
      final response = await _backendClient.startMemorySweep(
        backendUrl,
        providerId,
        appId: appId,
        agentId: _scopedAgentId,
      );
      final connectionIds = response['connectionIds'];
      if (connectionIds is List) {
        for (final id in connectionIds) {
          _liveMemorySweeps[_asInt(id)] = const MemorySweepProgress.starting();
        }
      }
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
      rethrow;
    } finally {
      _busyOfficialIntegrationKeys.remove(busyKey);
      notifyListeners();
    }
  }

  Future<Map<String, dynamic>> getOfficialIntegrationConfig(
    String providerId,
  ) async {
    final response = await _backendClient.fetchOfficialIntegrationConfig(
      backendUrl,
      providerId,
      agentId: _scopedAgentId,
    );
    final raw = response['config'];
    if (raw is Map) {
      return Map<String, dynamic>.from(
        raw.map((key, value) => MapEntry(key.toString(), value)),
      );
    }
    return const <String, dynamic>{};
  }

  Future<TailscaleAccess> getTailscaleServiceAccess(int connectionId) =>
      TailscaleService(
        _backendClient,
      ).load(backendUrl, connectionId, _scopedAgentId);

  Future<void> saveTailscaleServiceAccess(
    int connectionId,
    List<TailscaleGrant> grants,
  ) async {
    await TailscaleService(
      _backendClient,
    ).save(backendUrl, connectionId, _scopedAgentId, grants);
    await refreshSkills();
  }

  Future<void> saveOfficialIntegrationConfig(
    String providerId, {
    required Map<String, dynamic> config,
  }) async {
    final busyKey = '$providerId:config:save';
    if (_busyOfficialIntegrationKeys.contains(busyKey)) {
      return;
    }

    _busyOfficialIntegrationKeys.add(busyKey);
    errorMessage = null;
    notifyListeners();

    try {
      await _backendClient.saveOfficialIntegrationConfig(
        backendUrl,
        providerId,
        config: config,
        agentId: _scopedAgentId,
      );
      await refreshSkills();
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
      rethrow;
    } finally {
      _busyOfficialIntegrationKeys.remove(busyKey);
      notifyListeners();
    }
  }

  Future<void> saveVaultSettings(
    String source,
    Map<String, dynamic> config,
  ) async {
    try {
      errorMessage = null;
      await _backendClient.saveVaultSettings(
        backendUrl,
        source,
        config: config,
        agentId: _scopedAgentId,
      );
      await refreshSkills();
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
      rethrow;
    } finally {
      notifyListeners();
    }
  }

  Future<void> clearOfficialIntegrationConfig(String providerId) async {
    final busyKey = '$providerId:config:clear';
    if (_busyOfficialIntegrationKeys.contains(busyKey)) {
      return;
    }

    _busyOfficialIntegrationKeys.add(busyKey);
    errorMessage = null;
    notifyListeners();

    try {
      await _backendClient.clearOfficialIntegrationConfig(
        backendUrl,
        providerId,
        agentId: _scopedAgentId,
      );
      await refreshSkills();
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
      rethrow;
    } finally {
      _busyOfficialIntegrationKeys.remove(busyKey);
      notifyListeners();
    }
  }

  Future<Map<String, dynamic>> unlockBitwarden(
    String masterPassword, {
    required bool persistSession,
    String? twoStepMethod,
    String? twoStepCode,
  }) async {
    try {
      errorMessage = null;
      return await _backendClient.unlockBitwarden(
        backendUrl,
        masterPassword: masterPassword,
        persistSession: persistSession,
        twoStepMethod: twoStepMethod,
        twoStepCode: twoStepCode,
        agentId: _scopedAgentId,
      );
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
      rethrow;
    } finally {
      notifyListeners();
    }
  }

  Future<void> lockBitwarden() async {
    try {
      errorMessage = null;
      await _backendClient.lockBitwarden(backendUrl, agentId: _scopedAgentId);
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
      rethrow;
    } finally {
      notifyListeners();
    }
  }

  Future<List<Map<String, dynamic>>> fetchVaultItems(String source) async {
    final response = await _backendClient.fetchVaultItems(
      backendUrl,
      source: source,
      agentId: _scopedAgentId,
    );
    return _jsonMapList(
      response['items'],
    ).map((row) => Map<String, dynamic>.from(row)).toList();
  }

  Future<Map<String, dynamic>> fetchVaultItem(String source, String ref) async {
    final response = await _backendClient.fetchVaultItem(
      backendUrl,
      source: source,
      ref: ref,
      agentId: _scopedAgentId,
    );
    final item = response['item'];
    return item is Map ? Map<String, dynamic>.from(item) : <String, dynamic>{};
  }

  Future<List<Map<String, dynamic>>> fetchCredentialBindings(
    String source,
  ) async {
    final response = await _backendClient.fetchCredentialBindings(
      backendUrl,
      source: source,
      agentId: _scopedAgentId,
    );
    return _jsonMapList(
      response['bindings'],
    ).map((row) => Map<String, dynamic>.from(row)).toList();
  }

  Future<void> createCredentialBinding(
    String source,
    Map<String, dynamic> binding,
  ) async {
    try {
      errorMessage = null;
      await _backendClient.createCredentialBinding(
        backendUrl,
        source: source,
        binding: binding,
        agentId: _scopedAgentId,
      );
      await refreshSkills();
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
      rethrow;
    }
  }

  Future<void> deleteCredentialBinding(String bindingId) async {
    try {
      errorMessage = null;
      await _backendClient.deleteCredentialBinding(
        backendUrl,
        bindingId,
        agentId: _scopedAgentId,
      );
      await refreshSkills();
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
      rethrow;
    }
  }

  Future<void> disconnectOfficialIntegration(
    String providerId, {
    required int connectionId,
  }) async {
    final busyKey = '$providerId:$connectionId:disconnect';
    if (_busyOfficialIntegrationKeys.contains(busyKey)) {
      return;
    }

    _busyOfficialIntegrationKeys.add(busyKey);
    errorMessage = null;
    notifyListeners();

    try {
      await _backendClient.disconnectOfficialIntegration(
        backendUrl,
        providerId,
        connectionId: connectionId,
        agentId: _scopedAgentId,
      );
      await refreshSkills();
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
    } finally {
      _busyOfficialIntegrationKeys.remove(busyKey);
      notifyListeners();
    }
  }

  Future<Map<String, dynamic>> testOfficialIntegration(
    String providerId, {
    required int connectionId,
  }) async {
    final busyKey = '$providerId:$connectionId:test';
    if (_busyOfficialIntegrationKeys.contains(busyKey)) {
      return const <String, dynamic>{};
    }
    _busyOfficialIntegrationKeys.add(busyKey);
    errorMessage = null;
    notifyListeners();
    try {
      final result = await _backendClient.testOfficialIntegration(
        backendUrl,
        providerId,
        connectionId: connectionId,
        agentId: _scopedAgentId,
      );
      await refreshSkills();
      return result;
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
      rethrow;
    } finally {
      _busyOfficialIntegrationKeys.remove(busyKey);
      notifyListeners();
    }
  }

  Future<void> setOfficialIntegrationAccessMode(
    String providerId, {
    required int connectionId,
    required String accessMode,
  }) async {
    final busyKey = '$providerId:$connectionId:access_mode';
    if (_busyOfficialIntegrationKeys.contains(busyKey)) {
      return;
    }

    _busyOfficialIntegrationKeys.add(busyKey);
    errorMessage = null;
    notifyListeners();

    try {
      await _backendClient.setOfficialIntegrationAccessMode(
        backendUrl,
        providerId,
        connectionId: connectionId,
        accessMode: accessMode,
        agentId: _scopedAgentId,
      );
      await refreshSkills();
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
    } finally {
      _busyOfficialIntegrationKeys.remove(busyKey);
      notifyListeners();
    }
  }

  OfficialIntegrationAppItem? _findOfficialIntegrationApp(
    String providerId,
    String appId,
  ) {
    for (final item in officialIntegrations) {
      if (item.id != providerId) continue;
      for (final app in item.apps) {
        if (app.id == appId) {
          return app;
        }
      }
    }
    return null;
  }

  Future<void> _pollForOfficialIntegrationConnection(
    String providerId, {
    required String appId,
    required int previousAccountCount,
    required DateTime? previousLatestConnectedAt,
  }) async {
    final deadline = DateTime.now().add(const Duration(minutes: 2));
    while (DateTime.now().isBefore(deadline)) {
      try {
        final items = await _backendClient.fetchOfficialIntegrations(
          backendUrl,
          agentId: _scopedAgentId,
        );
        officialIntegrations = items
            .map(OfficialIntegrationItem.fromJson)
            .toList();
      } catch (_) {
        await Future<void>.delayed(const Duration(seconds: 2));
        continue;
      }
      final match = _findOfficialIntegrationApp(providerId, appId);
      final latestConnectedAt = match?.accounts
          .map((account) => account.lastConnectedAt)
          .whereType<DateTime>()
          .fold<DateTime?>(null, (latest, value) {
            if (latest == null || value.isAfter(latest)) {
              return value;
            }
            return latest;
          });
      if (match != null &&
          match.isConnected &&
          (match.accounts.length > previousAccountCount ||
              (previousLatestConnectedAt == null &&
                  latestConnectedAt != null) ||
              (previousLatestConnectedAt != null &&
                  latestConnectedAt != null &&
                  latestConnectedAt.isAfter(previousLatestConnectedAt)))) {
        await refreshSkills();
        notifyListeners();
        return;
      }
      await Future<void>.delayed(const Duration(seconds: 2));
    }

    throw Exception(appStrings.authenticationIsStillPendingFinishThe2);
  }

  Future<SharedMessagingLink> startSharedMessagingLink(String platform) async {
    sharedMessagingLinkFailure = null;
    return SharedMessagingLink.fromJson(
      await _backendClient.startSharedMessagingLink(
        backendUrl,
        platform: platform,
        agentId: _scopedAgentId,
      ),
    );
  }

  Future<void> connectMessagingPlatform({
    required String platform,
    Map<String, dynamic>? config,
    Map<String, dynamic>? configSnapshot,
  }) async {
    final expectsQr = platform == 'whatsapp';
    if (expectsQr) {
      _messagingQrRevision += 1;
      connectingMessagingQrPlatform = platform;
      if (pendingMessagingQr?.platform == platform) {
        pendingMessagingQr = null;
      }
      notifyListeners();
    }
    try {
      if (configSnapshot != null) {
        await saveSettingsPayload(configSnapshot);
      }
      await _backendClient.connectMessagingPlatform(
        backendUrl,
        platform: platform,
        config: config,
        agentId: _scopedAgentId,
      );
      await refreshMessaging();
    } catch (_) {
      if (expectsQr && connectingMessagingQrPlatform == platform) {
        _messagingQrRevision += 1;
        connectingMessagingQrPlatform = null;
        notifyListeners();
      }
      rethrow;
    }
  }

  /// Connects a messaging platform that signs in through an official
  /// integration. The integration's own OAuth flow runs first when this
  /// agent has not connected that app yet; the platform then starts on it.
  Future<void> connectIntegrationMessagingPlatform(
    MessagingPlatformDescriptor platform,
  ) async {
    final providerId = platform.integrationProvider!;
    final appId = platform.integrationApp!;
    await refreshSkills();
    if (_findOfficialIntegrationApp(providerId, appId)?.isConnected != true) {
      await connectOfficialIntegration(providerId, appId: appId);
      final failure = errorMessage;
      if (failure != null) throw Exception(failure);
      if (_findOfficialIntegrationApp(providerId, appId)?.isConnected != true) {
        throw Exception(appStrings.finishSigningInToArg1In(platform.label));
      }
    }
    await connectMessagingPlatform(platform: platform.id);
  }

  Future<void> saveSettingsPayload(Map<String, dynamic> payload) async {
    final agentId = _scopedAgentId;
    final previousSettings = settings;
    final mutationId = ++_settingsMutationId;
    settings = <String, dynamic>{...settings, ...payload};
    _beginSettingsSave();
    try {
      await _queueSettingsWrite(payload, agentId: agentId);
    } catch (error) {
      if (mutationId == _settingsMutationId && agentId == _scopedAgentId) {
        settings = previousSettings;
      }
      errorMessage = _friendlyErrorMessage(error);
      settingsSaveError = errorMessage;
      rethrow;
    } finally {
      _finishSettingsSave();
    }
  }

  /// Re-reads settings someone else changed, such as the assistant. A save
  /// from this app that is still in flight wins over what was read.
  Future<void> _reloadSettingsChangedElsewhere(List<String> keys) async {
    if (!isAuthenticated) return;
    final agentId = _scopedAgentId;
    final mutationId = _settingsMutationId;
    final languageRevision = _languageRevision;
    try {
      final response = await _backendClient.fetchSettings(
        backendUrl,
        agentId: agentId,
      );
      if (_pendingSettingsWrites > 0 ||
          mutationId != _settingsMutationId ||
          agentId != _scopedAgentId) {
        return;
      }
      settings = Map<String, dynamic>.from(response);
      _reconcileLanguage(languageRevision);
      notifyListeners();
      if (keys.contains('assistant_behavior_notes')) {
        unawaited(refreshMemory());
      }
    } catch (error) {
      debugPrint('Reloading changed settings failed: $error');
    }
  }

  void _beginSettingsSave() {
    if (_activeSettingsSaves == 0) settingsSaveError = null;
    _activeSettingsSaves += 1;
    isSavingSettings = true;
    errorMessage = null;
    notifyListeners();
  }

  void _finishSettingsSave() {
    _activeSettingsSaves = math.max(0, _activeSettingsSaves - 1);
    isSavingSettings = _activeSettingsSaves > 0;
    notifyListeners();
  }

  Future<String?> deviceTimeZone() async {
    try {
      final zone = (await FlutterTimezone.getLocalTimezone()).identifier.trim();
      return zone.isEmpty ? null : zone;
    } catch (error) {
      debugPrint(appStrings.timezoneCouldNotReadTheDevice(error));
      return null;
    }
  }

  // Adopts the device zone when the user has none yet, or while they follow
  // whichever device they are using. Runs in the background, so a failure is
  // logged instead of shown.
  Future<void> _syncDeviceTimeZone() async {
    if (!timeZoneFollowsDevice && timeZone.isNotEmpty) return;
    final zone = await deviceTimeZone();
    if (zone == null || zone == timeZone) return;
    final agentId = _scopedAgentId;
    try {
      await _queueSettingsWrite(<String, dynamic>{
        'timezone': zone,
      }, agentId: agentId);
      settings = <String, dynamic>{...settings, 'timezone': zone};
      notifyListeners();
    } catch (error) {
      debugPrint(appStrings.timezoneCouldNotSaveTheDevice(error));
    }
  }

  Future<Map<String, dynamic>> _queueSettingsWrite(
    Map<String, dynamic> payload, {
    required String? agentId,
  }) {
    final settingsBackendUrl = backendUrl;
    _pendingSettingsWrites += 1;
    final request = _settingsWriteTail.then(
      (_) => _backendClient.saveSettings(
        settingsBackendUrl,
        payload,
        agentId: agentId,
      ),
    );
    final write = request.whenComplete(() {
      _pendingSettingsWrites = math.max(0, _pendingSettingsWrites - 1);
    });
    _settingsWriteTail = write.then<void>(
      (_) {},
      onError: (Object _, StackTrace __) {},
    );
    return write;
  }

  Future<void> refreshByokProviders() async {
    isLoadingByokProviders = true;
    notifyListeners();
    try {
      final response = await _backendClient.fetchByokProviders(
        backendUrl,
        agentId: _scopedAgentId,
      );
      final raw = response['providers'];
      byokProviders = raw is List
          ? raw.whereType<Map>().map(Map<String, dynamic>.from).toList()
          : const <Map<String, dynamic>>[];
    } catch (_) {
      // Keep whatever list is already in memory.
    } finally {
      isLoadingByokProviders = false;
      notifyListeners();
    }
  }

  Future<Map<String, dynamic>> saveByokProvider(
    String providerId, {
    required String apiKey,
    String? baseUrl,
    String? label,
    String? apiMode,
    int? contextWindow,
  }) async {
    final response = await _backendClient.saveByokProvider(
      backendUrl,
      providerId,
      apiKey: apiKey,
      baseUrlOverride: baseUrl,
      label: label,
      apiMode: apiMode,
      contextWindow: contextWindow,
      agentId: _scopedAgentId,
    );
    await refreshAfterProviderChange();
    return response;
  }

  /// Re-reads what models work after a provider key, sign-in or server
  /// setting changed.
  Future<void> refreshAfterProviderChange() async {
    aiModelsUnavailable = false;
    await refreshByokProviders();
    await refreshAiCatalog();
  }

  // ---- NeoRouter --------------------------------------------------------

  Future<Map<String, dynamic>> fetchNeoRouter() =>
      _backendClient.fetchNeoRouter(backendUrl, agentId: _scopedAgentId);

  /// Opens NeoRouter's approval page and returns the sign-in to wait for
  /// (`id`) and the code NeoRouter shows (`userCode`).
  Future<Map<String, dynamic>> startNeoRouterConnect(
    String scope,
    String address,
  ) async {
    final begin = await _backendClient.beginNeoRouterConnect(
      backendUrl,
      scope: scope,
      address: address,
      agentId: _scopedAgentId,
    );
    await openNeoRouterApproval(begin['url']?.toString() ?? '');
    return begin;
  }

  Future<void> openNeoRouterApproval(String url) async {
    final launch = await _oauthLauncher.openExternal(
      url: url,
      label: 'neorouter',
    );
    if (!launch.launched) {
      throw Exception(launch.error ?? appStrings.couldNotOpenTheProviderSign);
    }
  }

  /// Waits until the server has the key, then reloads the models.
  Future<void> waitForNeoRouterConnect(
    String id, {
    required bool Function() isActive,
  }) async {
    final deadline = DateTime.now().add(const Duration(minutes: 10));
    while (DateTime.now().isBefore(deadline)) {
      if (!isActive()) {
        throw Exception(appStrings.authenticationWasCanceledBeforeCompletion);
      }
      final response = await _backendClient.fetchNeoRouterConnect(
        backendUrl,
        id,
      );
      switch (response['status']?.toString()) {
        case 'completed':
          await refreshAfterProviderChange();
          await refreshComputerDevices();
          return;
        case 'failed':
          throw Exception(
            response['error']?.toString() ?? appStrings.authenticationFailed,
          );
      }
      await Future<void>.delayed(const Duration(seconds: 2));
    }
    throw Exception(appStrings.authenticationIsStillPendingFinishThe);
  }

  Future<void> saveNeoRouterRoles(String scope, List<String> roles) async {
    await _backendClient.saveNeoRouterRoles(
      backendUrl,
      scope: scope,
      roles: roles,
      agentId: _scopedAgentId,
    );
    await refreshAiCatalog();
    await refreshComputerDevices();
  }

  Future<void> disconnectNeoRouter(String scope) async {
    await _backendClient.disconnectNeoRouter(
      backendUrl,
      scope: scope,
      agentId: _scopedAgentId,
    );
    await refreshAiCatalog();
    await refreshComputerDevices();
  }

  /// Opens the provider's consent page for a provider sign-in. The page opens
  /// without waiting on it; the server says when the sign-in finished.
  Future<ProviderSignIn> startProviderSignIn(String providerId) async {
    final begin = await _backendClient.beginProviderSignIn(
      backendUrl,
      providerId,
      agentId: _scopedAgentId,
    );
    final url = begin['url']?.toString() ?? '';
    final state = begin['state']?.toString() ?? '';
    if (url.isEmpty || state.isEmpty) {
      throw Exception(appStrings.providerSignInCouldNotBe);
    }
    final launch = await _oauthLauncher.openExternal(
      url: url,
      label: providerId,
    );
    if (!launch.launched) {
      throw Exception(launch.error ?? appStrings.couldNotOpenTheProviderSign);
    }
    return ProviderSignIn(state: state, needsCode: begin['mode'] == 'code');
  }

  /// Waits for a redirect sign-in to finish on the server.
  Future<void> waitForProviderSignIn(
    ProviderSignIn signIn, {
    required bool Function() isActive,
  }) async {
    final deadline = DateTime.now().add(const Duration(minutes: 10));
    while (DateTime.now().isBefore(deadline)) {
      if (!isActive()) {
        throw Exception(appStrings.authenticationWasCanceledBeforeCompletion);
      }
      final response = await _backendClient.fetchProviderSignIn(
        backendUrl,
        signIn.state,
      );
      switch (response['status']?.toString()) {
        case 'completed':
          await refreshAfterProviderChange();
          return;
        case 'failed':
          throw Exception(
            response['error']?.toString() ?? appStrings.authenticationFailed,
          );
      }
      await Future<void>.delayed(const Duration(seconds: 2));
    }
    throw Exception(appStrings.authenticationIsStillPendingFinishThe);
  }

  /// Finishes a sign-in with the one-time code the provider showed.
  Future<void> completeProviderSignIn(
    ProviderSignIn signIn,
    String code,
  ) async {
    await _backendClient.submitProviderSignInCode(
      backendUrl,
      signIn.state,
      code.trim(),
    );
    await refreshAfterProviderChange();
  }

  Future<Map<String, dynamic>> clearByokProvider(String providerId) async {
    final response = await _backendClient.clearByokProvider(
      backendUrl,
      providerId,
      agentId: _scopedAgentId,
    );
    await refreshByokProviders();
    await refreshAiCatalog();
    return response;
  }

  Future<Map<String, dynamic>> testByokProvider(
    String providerId, {
    String? apiKey,
    String? baseUrl,
    String? apiMode,
  }) async {
    return _backendClient.testByokProvider(
      backendUrl,
      providerId,
      apiKey: apiKey,
      baseUrlOverride: baseUrl,
      apiMode: apiMode,
      agentId: _scopedAgentId,
    );
  }

  Future<Map<String, dynamic>> refreshSocialReachStatus() async {
    final response = await _backendClient.fetchSocialReachStatus(backendUrl);
    socialReachStatus = Map<String, dynamic>.from(response);
    notifyListeners();
    return socialReachStatus;
  }

  /// Pages the agent shares from its computer, with whether sharing is on.
  Future<void> refreshWebShares() async {
    webShares = Map<String, dynamic>.from(
      await _backendClient.fetchWebShares(backendUrl),
    );
    notifyListeners();
  }

  Future<void> stopWebShare(String id) async {
    await _backendClient.deleteWebShare(backendUrl, id);
    await refreshWebShares();
  }

  /// Whether the agent keeps what the model thinks, for the Runs tab.
  bool get savesRunThinking => settings['save_run_thinking'] != false;

  bool get webSharingEnabled => settings['web_sharing_enabled'] != false;

  Future<Map<String, dynamic>> importSocialReachCookies(String platform) async {
    final response = await _backendClient.importSocialReachCookies(
      backendUrl,
      platform,
    );
    await refreshSocialReachStatus();
    return response;
  }

  Future<Map<String, dynamic>> clearSocialReachCookies(String platform) async {
    final response = await _backendClient.clearSocialReachCookies(
      backendUrl,
      platform,
    );
    await refreshSocialReachStatus();
    return response;
  }

  Future<void> disconnectMessagingPlatform(String platform) async {
    final busyKey = '$platform:disconnect';
    if (_busyMessagingPlatformKeys.contains(busyKey)) {
      return;
    }

    _busyMessagingPlatformKeys.add(busyKey);
    errorMessage = null;
    notifyListeners();

    try {
      await _backendClient.disconnectMessagingPlatform(
        backendUrl,
        platform: platform,
        agentId: _scopedAgentId,
      );
      await refreshMessaging();
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
    } finally {
      _busyMessagingPlatformKeys.remove(busyKey);
      notifyListeners();
    }
  }

  Future<void> logoutMessagingPlatform(String platform) async {
    await _backendClient.logoutMessagingPlatform(
      backendUrl,
      platform: platform,
      agentId: _scopedAgentId,
    );
    await refreshMessaging();
  }

  Future<List<Map<String, dynamic>>> fetchMessagingPlatformDevices(
    String platform,
  ) async {
    final data = await _backendClient.fetchMessagingPlatformDevices(
      backendUrl,
      platform: platform,
      agentId: _scopedAgentId,
    );
    final raw = data['devices'];
    if (raw is List) {
      return raw
          .whereType<Map>()
          .map((entry) => Map<String, dynamic>.from(entry))
          .toList(growable: false);
    }
    return const <Map<String, dynamic>>[];
  }

  Future<void> saveMessagingAccessPolicy(
    String platform,
    MessagingAccessPolicy policy, {
    String? agentId,
  }) async {
    final targetAgentId = agentId ?? _scopedAgentId;
    final response = await _backendClient.saveMessagingAccessPolicy(
      backendUrl,
      platform: platform,
      policy: policy.toJson(),
      agentId: targetAgentId,
    );
    if (targetAgentId != _scopedAgentId) return;
    final saved = MessagingAccessCatalog.fromJson(platform, <String, dynamic>{
      'policy': _jsonMap(response['policy']),
      'capabilities': currentMessagingAccessCatalog(
        platform,
      ).capabilities.toJson(),
      'discoveredTargets': currentMessagingAccessCatalog(
        platform,
      ).discoveredTargets.map((item) => item.toJson()).toList(growable: false),
      'suggestedTargets': currentMessagingAccessCatalog(
        platform,
      ).suggestedTargets.map((item) => item.toJson()).toList(growable: false),
      'summary': response['summary']?.toString() ?? appStrings.whoCanMessage,
    });
    messagingAccessCatalogs = <String, MessagingAccessCatalog>{
      ...messagingAccessCatalogs,
      platform: saved,
    };
    notifyListeners();
  }

  Future<void> createMemory({
    required String content,
    required String category,
    required int importance,
  }) async {
    await _backendClient.createMemory(
      backendUrl,
      content: content,
      category: category,
      importance: importance,
      agentId: _scopedAgentId,
    );
    memoryRecallResults = const <MemoryItem>[];
    await refreshMemory();
  }

  Future<void> deleteMemory(String id) async {
    await deleteMemories(<String>[id]);
  }

  Future<void> deleteMemories(List<String> ids) async {
    final uniqueIds = ids.toSet().where((id) => id.trim().isNotEmpty).toSet();
    if (uniqueIds.isEmpty) {
      return;
    }
    await _backendClient.deleteMemories(
      backendUrl,
      uniqueIds.toList(growable: false),
      agentId: _scopedAgentId,
    );
    memoryRecallResults = memoryRecallResults
        .where((memory) => !uniqueIds.contains(memory.id))
        .toList();
    await refreshMemory();
  }

  Future<void> archiveMemories(List<String> ids) async {
    final uniqueIds = ids.toSet().where((id) => id.trim().isNotEmpty).toSet();
    if (uniqueIds.isEmpty) {
      return;
    }
    await _backendClient.archiveMemories(
      backendUrl,
      uniqueIds.toList(growable: false),
      agentId: _scopedAgentId,
    );
    memoryRecallResults = memoryRecallResults
        .where((memory) => !uniqueIds.contains(memory.id))
        .toList();
    await refreshMemory();
  }

  Future<void> searchMemories(String query) async {
    final authCycle = _authCycle;
    final agentId = _scopedAgentId;
    final results = await _backendClient.recallMemory(
      backendUrl,
      query,
      agentId: agentId,
    );
    if (authCycle != _authCycle || agentId != _scopedAgentId) return;
    memoryRecallResults = results.map(MemoryItem.fromJson).toList();
    notifyListeners();
  }

  void clearMemorySearch() {
    memoryRecallResults = const <MemoryItem>[];
    notifyListeners();
  }

  Future<void> updateAssistantBehaviorNotes(String content) async {
    final agentId = _scopedAgentId;
    _settingsMutationId += 1;
    _beginSettingsSave();
    try {
      await _queueSettingsWrite(<String, dynamic>{
        'assistant_behavior_notes': content,
      }, agentId: agentId);
      await refreshMemory();
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
      settingsSaveError = errorMessage;
    } finally {
      _finishSettingsSave();
    }
  }

  Future<void> updateCoreMemory(String key, String value) async {
    await _backendClient.updateCoreMemory(
      backendUrl,
      key: key,
      value: value,
      agentId: _scopedAgentId,
    );
    await refreshMemory();
  }

  Future<void> deleteCoreMemory(String key) async {
    await _backendClient.deleteCoreMemory(
      backendUrl,
      key,
      agentId: _scopedAgentId,
    );
    await refreshMemory();
  }

  /// Creates a routine, or changes the one with [id]. [rules] says when it
  /// runs: its `triggers` and `conditions`; what is left out stays.
  Future<void> saveTask({
    int? id,
    required String name,
    required Map<String, dynamic> rules,
    required String prompt,
    Map<String, dynamic>? taskConfig,
    String? model,
    bool enabled = true,
    String? agentId,
  }) async {
    await _backendClient.saveTask(
      backendUrl,
      id: id,
      name: name,
      rules: rules,
      prompt: prompt,
      taskConfig: taskConfig,
      model: model,
      enabled: enabled,
      agentId: agentId ?? _scopedAgentId,
    );
    await refreshTasks();
  }

  /// What the triggers and conditions of the scoped agent's routines are
  /// called; empty until [ensureTaskBlocks] loaded them.
  TaskBlocks taskBlocks = TaskBlocks.empty;
  (String?, AppLanguage)? _taskBlocksFor;

  /// Loads [taskBlocks] unless they are there for this agent and language.
  void ensureTaskBlocks() {
    final wanted = (_scopedAgentId, currentAppLanguage);
    if (_taskBlocksFor == wanted) return;
    _taskBlocksFor = wanted;
    unawaited(
      fetchTaskBlocks().then<void>((blocks) {
        if (_taskBlocksFor != wanted) return;
        taskBlocks = blocks;
        notifyListeners();
      }, onError: (Object _) {}),
    );
  }

  /// What a routine of the agent can be put together from.
  Future<TaskBlocks> fetchTaskBlocks({String? agentId}) async =>
      TaskBlocks.fromJson(
        await _backendClient.fetchTaskBlocks(
          backendUrl,
          language: currentAppLanguage.code,
          agentId: agentId ?? _scopedAgentId,
        ),
      );

  /// Checks a routine without saving or running it: its next run, and how its
  /// conditions stand now.
  Future<Map<String, dynamic>> previewTask({
    int? id,
    required Map<String, dynamic> rules,
    String? agentId,
  }) => _backendClient.previewTask(
    backendUrl,
    id: id,
    rules: rules,
    agentId: agentId ?? _scopedAgentId,
  );

  /// The values a trigger finds right now, for a condition to watch one.
  Future<List<TaskTriggerValue>> fetchTaskTriggerValues({
    required String triggerType,
    required Map<String, dynamic> triggerConfig,
    String? agentId,
  }) async => TaskTriggerValue.list(
    (await _backendClient.fetchTaskTriggerValues(
      backendUrl,
      triggerType: triggerType,
      triggerConfig: triggerConfig,
      agentId: agentId ?? _scopedAgentId,
    ))['values'],
  );

  TaskRecommendationStatus taskRecommendationStatus(
    TaskRecommendation recommendation,
  ) {
    if (_addingTaskRecommendations.contains(recommendation.title)) {
      return TaskRecommendationStatus.adding;
    }
    final exists = taskItems.any((task) => task.name == recommendation.title);
    return exists
        ? TaskRecommendationStatus.added
        : TaskRecommendationStatus.idle;
  }

  /// Why [recommendation] cannot run yet, or null when it can be added.
  String? taskRecommendationBlockedReason(TaskRecommendation recommendation) {
    if (hasLoadedInitialData && !hasUsableChatModel) {
      return appStrings.taskNeedsModel;
    }
    return switch (recommendation.requirement) {
      TaskRequirement.email
          when !hasConnectedIntegrationApp(const <String>{
            'gmail',
            'outlook',
          }) =>
        appStrings.taskNeedsEmail,
      TaskRequirement.calendar
          when !hasConnectedIntegrationApp(const <String>{'calendar'}) =>
        appStrings.taskNeedsCalendar,
      _ => null,
    };
  }

  Future<void> addRecommendedTask(TaskRecommendation recommendation) async {
    if (!_addingTaskRecommendations.add(recommendation.title)) return;
    notifyListeners();
    try {
      await saveTask(
        name: recommendation.title,
        rules: <String, dynamic>{
          'triggers': <Map<String, dynamic>>[
            <String, dynamic>{
              'type': recommendation.triggerType,
              'config': recommendation.triggerConfig,
            },
          ],
        },
        prompt: recommendation.prompt,
        taskConfig: <String, dynamic>{'checks': recommendation.checks},
      );
    } finally {
      _addingTaskRecommendations.remove(recommendation.title);
      notifyListeners();
    }
  }

  /// Removes the task an earlier [addRecommendedTask] created.
  Future<void> removeRecommendedTask(TaskRecommendation recommendation) async {
    final task = taskItems
        .where((task) => task.name == recommendation.title)
        .firstOrNull;
    if (task == null || !_addingTaskRecommendations.add(recommendation.title)) {
      return;
    }
    notifyListeners();
    try {
      await deleteTask(task.id);
    } finally {
      _addingTaskRecommendations.remove(recommendation.title);
      notifyListeners();
    }
  }

  /// Asks the OS to let NeoAgent show notifications, where it has to ask.
  Future<void> requestNotificationPermission() =>
      _AppNotificationService.requestPermission();

  String _manualRunCooldownKey(String scope, String id) => '$scope:$id';

  void _pruneManualRunCooldowns() {
    final now = DateTime.now();
    _manualRunCooldowns.removeWhere((_, expiresAt) => !expiresAt.isAfter(now));
  }

  void _ensureManualRunCooldownTicker() {
    if (_manualRunCooldowns.isEmpty) {
      _manualRunCooldownTimer?.cancel();
      _manualRunCooldownTimer = null;
      return;
    }
    _manualRunCooldownTimer ??= Timer.periodic(const Duration(seconds: 1), (_) {
      _pruneManualRunCooldowns();
      if (_manualRunCooldowns.isEmpty) {
        _manualRunCooldownTimer?.cancel();
        _manualRunCooldownTimer = null;
      }
      notifyListeners();
    });
  }

  void _startManualRunCooldown(String scope, String id) {
    _manualRunCooldowns[_manualRunCooldownKey(scope, id)] = DateTime.now().add(
      _manualRunCooldownDuration,
    );
    _ensureManualRunCooldownTicker();
    notifyListeners();
  }

  int _manualRunCooldownSeconds(String scope, String id) {
    _pruneManualRunCooldowns();
    final expiresAt = _manualRunCooldowns[_manualRunCooldownKey(scope, id)];
    if (expiresAt == null) {
      return 0;
    }
    final remaining = expiresAt.difference(DateTime.now()).inSeconds;
    return remaining <= 0 ? 0 : remaining + 1;
  }

  bool canRunTaskNow(int id) =>
      !_pendingManualTaskRuns.contains(id) && taskRunCooldownSeconds(id) == 0;

  int taskRunCooldownSeconds(int id) =>
      _manualRunCooldownSeconds('task', '$id');

  void queueChatDraft(String text) {
    final normalized = text.trim();
    if (normalized.isEmpty) {
      return;
    }
    _pendingChatDraft = normalized;
    _pendingSharedChatAttachments = const <SharedChatAttachment>[];
    if (!_isMobilePlatform) {
      setSelectedSection(AppSection.chat);
    } else {
      notifyListeners();
    }
  }

  void queueSharedChatPayload({
    String? text,
    String? subject,
    List<Map<String, dynamic>> files = const <Map<String, dynamic>>[],
  }) {
    final attachments = files
        .map(SharedChatAttachment.fromJson)
        .where((item) => item.isValid)
        .toList(growable: false);
    final textPart = (text ?? '').toString().trim();
    final subjectPart = (subject ?? '').toString().trim();
    final combined = <String>[
      subjectPart,
      textPart,
    ].where((part) => part.isNotEmpty).join('\n').trim();

    _pendingChatDraft = combined;
    _pendingSharedChatAttachments = attachments;
    setSelectedSection(AppSection.chat);
  }

  bool get hasPendingSharedChatPayload =>
      (_pendingChatDraft?.trim().isNotEmpty ?? false) ||
      _pendingSharedChatAttachments.isNotEmpty;

  bool get _isMobilePlatform =>
      !kIsWeb &&
      (defaultTargetPlatform == TargetPlatform.android ||
          defaultTargetPlatform == TargetPlatform.iOS);

  String? peekPendingChatDraft() {
    final draft = _pendingChatDraft?.trim() ?? '';
    return draft.isEmpty ? null : draft;
  }

  List<SharedChatAttachment> peekPendingSharedChatAttachments() {
    return List<SharedChatAttachment>.unmodifiable(
      _pendingSharedChatAttachments,
    );
  }

  void clearPendingSharedChatPayload() {
    _pendingChatDraft = null;
    _pendingSharedChatAttachments = const <SharedChatAttachment>[];
  }

  String _taskWithSharedAttachments(
    String task,
    List<SharedChatAttachment> attachments,
  ) {
    final base = task.trim();
    if (attachments.isEmpty) {
      return base;
    }
    final lines = attachments
        .map((item) {
          final type = item.mimeType.trim().isEmpty
              ? 'unknown'
              : item.mimeType.trim();
          return appStrings.arg1Arg2LocalUriArg3(item.name, type, item.uri);
        })
        .join('\n');
    final attachmentBlock = [
      appStrings.sharedAttachmentsFromTheNeoagentClient,
      lines,
      appStrings.useTheseForContextIfA,
    ].join('\n');
    if (base.isEmpty) {
      return attachmentBlock;
    }
    return '$base\n\n$attachmentBlock';
  }

  void openVoiceAssistantSurface() {
    setSelectedSection(AppSection.voiceAssistant);
  }

  /// A call asked for from outside the app (the home-screen call widget).
  /// It starts the way the call button does, once signed in and connected:
  /// a cold start has neither yet, so the socket connecting picks it up.
  /// Hanging up then returns to the home screen, as a phone call does.
  void requestVoiceCall() {
    openVoiceAssistantSurface();
    if (voiceAssistantLiveState.hasActiveSession) return;
    _voiceCallRequested = true;
    _returnHomeAfterCall = true;
    _startRequestedVoiceCall();
  }

  void _startRequestedVoiceCall() {
    if (!_voiceCallRequested || !isAuthenticated || !socketConnected) return;
    _voiceCallRequested = false;
    unawaited(
      startVoiceCall().catchError((Object error) {
        // The controller records the error on the live state, which stays on
        // screen rather than leaving the app.
        _returnHomeAfterCall = false;
        AppDiagnostics.log('voice', 'requested_call.failed', error: error);
      }),
    );
  }

  /// Places a call the way the configured input mode expects: hands-free
  /// opens the microphone at once, push-to-talk waits for the first hold.
  Future<void> startVoiceCall() {
    lastEndedCall = null;
    return voiceInputMode == 'hands_free'
        ? startLiveVoiceCapture()
        : ensureLiveVoiceSession();
  }

  /// The user hanging up.
  Future<void> hangUpVoiceCall({
    bool cancelTask = false,
    bool saveForNextTime = false,
  }) async {
    if (saveForNextTime) {
      final tasks = voiceAssistantLiveState.tasks.toList();
      try {
        for (final task in tasks) {
          await _backendClient.pauseAgentRun(backendUrl, task.runId);
        }
      } catch (error) {
        errorMessage = _friendlyErrorMessage(error);
        notifyListeners();
        return;
      }
    }
    final returnHome = _returnHomeAfterCall;
    await closeLiveVoiceSession(
      cancelTask: cancelTask,
      tasksSaved: saveForNextTime,
    );
    if (returnHome) {
      await _homeWidgetBridge.returnToHomeScreen();
    }
  }

  Future<void> toggleTask(TaskItem task) async {
    await _backendClient.updateTask(backendUrl, task.id, <String, dynamic>{
      'enabled': !task.enabled,
      if (task.agentId != null && task.agentId!.isNotEmpty)
        'agentId': task.agentId,
    });
    await refreshTasks();
  }

  Future<void> runTaskNow(int id) async {
    if (!canRunTaskNow(id)) return;
    final authCycle = _authCycle;
    _pendingManualTaskRuns.add(id);
    _startManualRunCooldown('task', '$id');

    var rejected = false;
    try {
      final result = await _backendClient.runSavedTask(backendUrl, id);
      if (result['running'] == false) {
        rejected = true;
        throw StateError(appStrings.tryAgainInAMoment);
      }
    } on BackendException catch (error) {
      // The Run now endpoint returns 400 before dispatching. A transport or
      // server failure may have happened after dispatch; keep its cooldown.
      rejected = error.statusCode == 400;
      rethrow;
    } finally {
      if (authCycle == _authCycle) {
        _pendingManualTaskRuns.remove(id);
        if (rejected) {
          _manualRunCooldowns.remove(_manualRunCooldownKey('task', '$id'));
          _ensureManualRunCooldownTicker();
        }
        notifyListeners();
      }
    }

    if (authCycle != _authCycle) return;
    await refreshTasks();
    await refreshRunsOnly();
  }

  Future<void> deleteTask(int id) async {
    await _backendClient.deleteTask(backendUrl, id);
    await refreshTasks();
  }

  Future<bool> saveMcpServer({
    int? id,
    required String name,
    required String command,
    required Map<String, dynamic> config,
    required bool enabled,
    String? agentId,
  }) async {
    try {
      await _backendClient.saveMcpServer(
        backendUrl,
        id: id,
        name: name,
        command: command,
        config: config,
        enabled: enabled,
        agentId: agentId ?? _scopedAgentId,
      );
      await refreshMcp();
      return true;
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
      notifyListeners();
      return false;
    }
  }

  /// Starts a server. One that signs in with OAuth answers with a sign-in
  /// page; the server connects once the person finishes there.
  Future<void> startMcpServer(int id) async {
    try {
      await _startAndSignIn(id);
      await refreshMcp();
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
      await refreshMcp();
      notifyListeners();
    }
  }

  Future<void> stopMcpServer(int id) async {
    try {
      await _backendClient.stopMcpServer(backendUrl, id);
      await refreshMcp();
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
      await refreshMcp();
      notifyListeners();
    }
  }

  Future<void> _startAndSignIn(int id) async {
    final result = await _backendClient.startMcpServer(backendUrl, id);
    final url = result['url']?.toString() ?? '';
    if (result['status'] == 'oauth_redirect' && url.isNotEmpty) {
      await refreshMcp();
      await _signInMcpServer(id, url);
    }
  }

  Future<void> _signInMcpServer(int id, String url) async {
    final launch = await _oauthLauncher.launch(
      url: url,
      provider: 'mcp_$id',
      timeout: const Duration(minutes: 5),
    );
    if (!launch.launched) {
      throw Exception(launch.error ?? appStrings.failedToLaunchOauthFlow);
    }
    if (launch.completed) return;
    if (launch.error != null) throw Exception(launch.error!);
    // A sign-in in the system browser reports nothing back: watch the server.
    for (var attempt = 0; attempt < 60; attempt++) {
      await Future<void>.delayed(const Duration(seconds: 3));
      await refreshMcp();
      final server = mcpServers.where((item) => item.id == id).firstOrNull;
      if (server == null || server.status == 'running') return;
    }
    throw Exception(appStrings.authenticationTimedOut);
  }

  Future<List<McpCatalogApp>> fetchMcpCatalog() async {
    final result = await _backendClient.fetchMcpCatalog(
      backendUrl,
      agentId: _scopedAgentId,
    );
    return McpCatalogApp.list(result['entries']);
  }

  Future<McpPasteResult> parseMcpPaste(String text) async {
    return McpPasteResult.fromJson(
      await _backendClient.parseMcpPaste(backendUrl, text),
    );
  }

  /// Adds a server from the catalog or a paste and starts it, signing in
  /// when the server asks for it.
  Future<void> connectMcpServer(McpServerDraft draft) async {
    try {
      final saved = await _backendClient.saveMcpServer(
        backendUrl,
        name: draft.name,
        command: draft.url,
        config: draft.config,
        enabled: true,
        agentId: _scopedAgentId,
      );
      await _startAndSignIn(_asInt(saved['id']));
    } finally {
      await refreshMcp();
    }
  }

  Future<List<McpToolItem>> fetchMcpTools(int id) async {
    final rows = await _backendClient.fetchMcpTools(backendUrl, id);
    return rows.map(McpToolItem.fromJson).toList();
  }

  Future<void> setMcpDisabledTools(int id, List<String> disabled) async {
    await _backendClient.setMcpDisabledTools(backendUrl, id, disabled);
  }

  Future<void> deleteMcpServer(int id) async {
    try {
      await _backendClient.deleteMcpServer(backendUrl, id);
      await refreshMcp();
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
      await refreshMcp();
      notifyListeners();
    }
  }

  Future<void> requestHealthPermissions() async {
    try {
      deviceHealthStatus = await _healthBridge.requestPermissions();
      await _syncBackgroundHealthConfig();
      notifyListeners();
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
      notifyListeners();
    }
  }

  Future<void> syncHealthNow() async {
    isSyncingHealth = true;
    errorMessage = null;
    notifyListeners();

    try {
      final deviceStatus = await _healthBridge.getStatus();
      deviceHealthStatus = deviceStatus;
      if (!deviceStatus.available) {
        throw HealthBridgeException(appStrings.healthConnectIsNotAvailableOn);
      }
      if (!deviceStatus.permissionsGranted) {
        throw HealthBridgeException(
          appStrings.grantHealthConnectPermissionsBeforeSyncing,
        );
      }

      final lastRun = _jsonMap(backendHealthStatus?['lastRun']);
      final lastWindowEndRaw = lastRun['sync_window_end']?.toString();
      final windowEnd = DateTime.now().toUtc();
      final windowStart = lastWindowEndRaw == null
          ? windowEnd.subtract(const Duration(hours: 24))
          : DateTime.parse(
              lastWindowEndRaw,
            ).toUtc().subtract(const Duration(minutes: 5));

      final payload = await _healthBridge.collectBatch(
        windowStart: windowStart,
        windowEnd: windowEnd,
      );

      await _backendClient.uploadHealthBatch(backendUrl, payload);
      backendHealthStatus = await _backendClient.fetchHealthStatus(backendUrl);
      await _syncBackgroundHealthConfig();
    } catch (error) {
      errorMessage = _friendlyErrorMessage(error);
    } finally {
      isSyncingHealth = false;
      notifyListeners();
    }
  }

  String _friendlyErrorMessage(Object error) {
    final message = _describeError(error);
    TechnicalErrorDetails.remember(message, error);
    return message;
  }

  /// Known failures read the same for everyone, except that only admins get
  /// server setup advice and raw causes.
  String _describeError(Object error) {
    final admin = isAdmin;
    final text = _normalizeErrorText(error);
    final lower = text.toLowerCase();
    final backendStatusCode = error is BackendException
        ? error.statusCode
        : null;
    final backendCode = error is BackendException ? error.code : null;

    if (backendCode == 'RATE_LIMIT_EXCEEDED' ||
        (backendStatusCode == 429 && lower.startsWith('rate limit exceeded'))) {
      return appStrings.usageLimitReached;
    }
    if (lower.contains('timed out after')) {
      return appStrings.requestTookTooLong;
    }

    if (backendCode == 'COMPUTER_STORAGE_CAPACITY') {
      return appStrings.theComputerNeedsMoreFreeDisk;
    }
    if (backendCode == 'COMPUTER_CAPACITY') {
      return appStrings.allCloudComputerSlotsAreCurrently;
    }
    if (backendCode == 'COMPUTER_RUNTIME_UNAVAILABLE' ||
        backendCode == 'COMPUTER_FIRMWARE_MISSING') {
      return appStrings.theComputerRuntimeNeedsRepairRun;
    }
    final codeMessage = _authCodeMessage(error);
    if (codeMessage != null) {
      return codeMessage;
    }

    if (backendStatusCode == 402) {
      if (!admin) return appStrings.somethingWentWrongPleaseTryAgain;
      final details = _extractMeaningfulErrorDetails(text);
      if (lower.contains('invalid credentials')) {
        return appStrings.theNeoagentDeploymentRespondedWithHttp;
      }
      if (details.isNotEmpty &&
          details.toLowerCase() !=
              'request failed with http $backendStatusCode') {
        return appStrings.theNeoagentDeploymentRespondedWithHttp2(details);
      }
      return appStrings.theNeoagentDeploymentRespondedWithHttp3;
    }

    if (lower.contains('invalid credentials')) {
      return appStrings.yourUsernameOrPasswordIsIncorrect;
    }
    if (lower.contains('registration is closed')) {
      return appStrings.authSignupsClosed;
    }
    if (lower.contains('username is already taken')) {
      return appStrings.authUsernameTaken;
    }
    if (lower.contains('too many attempts')) {
      return appStrings.tooManySignInAttemptsPlease;
    }
    if (lower.contains('qr login request was not found') ||
        lower.contains('qr login request has expired') ||
        lower.contains('this qr login request has expired')) {
      return appStrings.thisQrLoginRequestExpiredGenerate;
    }
    if (lower.contains('already used')) {
      return appStrings.thisQrLoginRequestWasAlready;
    }
    if (lower.contains('not approved yet')) {
      return appStrings.thisQrLoginRequestIsStill;
    }
    if (lower.contains('valid email')) {
      return appStrings.enterAValidEmailAddress;
    }
    if (lower.contains('email is already in use')) {
      return appStrings.thatEmailIsAlreadyLinkedTo;
    }
    if (lower.contains('current password is incorrect')) {
      return appStrings.yourCurrentPasswordIsIncorrect;
    }
    if (lower.contains('email confirmation required')) {
      return appStrings.confirmYourEmailBeforeSigningIn;
    }
    if (lower.contains('could not send confirmation email') ||
        lower.contains('service email is not configured')) {
      return appStrings.neoagentServiceEmailIsNotReady;
    }
    if (lower.contains('password min 8')) {
      return appStrings.useAPasswordWithAtLeast;
    }
    if (lower.contains('password is too weak')) {
      return text;
    }
    if (lower.contains('invalid 2fa') || lower.contains('two-factor code')) {
      return appStrings.theTwoFactorCodeIsNot;
    }
    if (lower.contains('two-factor challenge expired')) {
      return appStrings.theTwoFactorChallengeExpiredSign;
    }
    if (lower.contains('session_secret')) {
      if (!admin) return appStrings.somethingWentWrongPleaseTryAgain;
      return appStrings.n2faRequiresSessionSecretToBe;
    }
    if (lower.contains('cors') ||
        lower.contains('xmlhttprequest error') ||
        lower.contains('failed to fetch') ||
        lower.contains('network request failed') ||
        lower.contains('clientexception') ||
        lower.contains('socketexception')) {
      return appStrings.theAppCouldNotReachThis;
    }
    if (lower.contains('origin not allowed')) {
      return appStrings.thisBuildIsNotAllowedTo;
    }
    if (lower.contains('not authenticated') ||
        (backendStatusCode == 401 && lower == 'unauthorized')) {
      return appStrings.yourSessionExpiredPleaseSignIn;
    }
    if (lower.contains('already belongs to an existing account')) {
      return appStrings.thatEmailAlreadyBelongsToAn;
    }
    if (lower.contains(
      'create a password or link another provider before removing this sign-in method',
    )) {
      return appStrings.addAnotherSignInMethodBefore;
    }
    if (lower.contains('unable to locate a java runtime') ||
        lower.contains('java runtime')) {
      final details = _extractMeaningfulErrorDetails(text);
      if (admin && details.isNotEmpty) {
        return appStrings.mobileSetupFailedBecauseJavaIs(details);
      }
      return appStrings.mobileSetupFailedBecauseJavaIs2;
    }
    if (lower.contains('android sdk') ||
        lower.contains('sdkmanager') ||
        lower.contains('adb') ||
        lower.contains('emulator') ||
        lower.contains('gradle')) {
      final details = _extractMeaningfulErrorDetails(text);
      if (admin && details.isNotEmpty) {
        return appStrings.mobileSetupFailedArg1(details);
      }
      return appStrings.mobileSetupFailedCheckThatAndroid;
    }
    if (lower.contains('health connect')) {
      return text;
    }
    if (lower.contains('xmlhttprequest error') ||
        lower.contains('failed to fetch') ||
        lower.contains('networkerror') ||
        lower.contains('load failed')) {
      final details = _extractMeaningfulErrorDetails(text);
      return admin && details.isNotEmpty
          ? appStrings.theWebAppCouldNotReachThe(details)
          : appStrings.theWebAppCouldNotReach;
    }
    if (lower.contains('content security policy') ||
        lower.contains('connect-src')) {
      final details = _extractMeaningfulErrorDetails(text);
      return admin && details.isNotEmpty
          ? appStrings.theBrowserBlockedARequiredRequestBecause(details)
          : appStrings.theBrowserBlockedARequiredRequest;
    }
    if (!admin) {
      return plainErrorText(error) ??
          appStrings.somethingWentWrongPleaseTryAgain;
    }
    if (_shouldExposeErrorText(text)) {
      return redactSecrets(_extractMeaningfulErrorDetails(text));
    }

    return appStrings.somethingWentWrongPleaseTryAgain;
  }

  String friendlyErrorMessage(Object error) => _friendlyErrorMessage(error);

  /// A streamed event's error field as this reader may see it.
  String? _eventErrorText(Object? error) {
    final text = error?.toString().trim() ?? '';
    return text.isEmpty ? null : formatCaughtError(text);
  }

  /// Localized text for the sign-in, registration and account error codes
  /// the server sends as `{error, code}`.
  String? _authCodeMessage(Object error) {
    if (error is! BackendException) return null;
    switch (error.code) {
      case 'MISSING_FIELDS':
        return appStrings.authMissingFields;
      case 'USERNAME_TOO_SHORT':
        return appStrings.authUsernameTooShort;
      case 'PASSWORD_TOO_SHORT':
        return appStrings.useAPasswordWithAtLeast;
      case 'PASSWORD_WEAK':
        // The server names the specific weakness in the message.
        return error.message;
      case 'USERNAME_TAKEN':
        return appStrings.authUsernameTaken;
      case 'EMAIL_TAKEN':
        return appStrings.thatEmailIsAlreadyLinkedTo;
      case 'INVALID_EMAIL':
        return appStrings.enterAValidEmailAddress;
      case 'SIGNUP_KEY_REQUIRED':
        return appStrings.signupKeyRequiredError;
      case 'SIGNUP_KEY_INVALID':
        return appStrings.signupKeyInvalidError;
      case 'SIGNUP_KEY_USED':
        return appStrings.signupKeyUsedError;
      case 'INVALID_CREDENTIALS':
        return appStrings.yourUsernameOrPasswordIsIncorrect;
      case 'USER_NOT_FOUND':
        return appStrings.authAccountNotFound;
      case 'INSECURE_TRANSPORT':
        final httpsUrl = error.httpsUrl?.trim() ?? '';
        return httpsUrl.isEmpty
            ? appStrings.authInsecureTransport
            : appStrings.authInsecureTransportArg1(httpsUrl);
      case BackendException.notNeoAgentServer:
      case BackendException.tlsHandshakeFailed:
        return error.message;
    }
    return null;
  }

  String _normalizeErrorText(Object error) {
    var text = rawErrorText(error);
    if (text.startsWith('PlatformException(') && text.endsWith(')')) {
      final inner = text.substring(
        'PlatformException('.length,
        text.length - 1,
      );
      final parts = inner.split(', ');
      if (parts.length >= 2) {
        text = parts[1].trim();
      }
    }
    return text;
  }

  String _extractMeaningfulErrorDetails(String text) {
    final lines = text
        .split('\n')
        .map((line) => line.trim())
        .where((line) => line.isNotEmpty)
        .where((line) => !line.startsWith('{') && !line.startsWith('"error"'))
        .toList();
    if (lines.isEmpty) {
      return text.trim();
    }
    return lines.join('\n');
  }

  bool _shouldExposeErrorText(String text) {
    if (text.isEmpty) {
      return false;
    }

    final lower = text.toLowerCase();
    if (lower.contains('stack trace') ||
        lower.contains('typeerror:') ||
        lower.contains('referenceerror:') ||
        lower.contains('syntaxerror:') ||
        looksLikeStackTrace(text) ||
        lower.contains('/users/') ||
        lower.contains('/var/') ||
        lower.contains('/tmp/')) {
      return false;
    }

    final details = _extractMeaningfulErrorDetails(text);
    return details.isNotEmpty &&
        details != 'Something went wrong. Please try again.' &&
        details.length <= 800;
  }

  bool get headlessBrowser => true;

  /// This agent's SystemOne choice: `off`, `auto`, or a model id.
  String get systemOneModel {
    final value = settings['system_one_model']?.toString().trim() ?? '';
    return value.isEmpty ? 'off' : value;
  }

  /// A provider this agent can use (the server's key or its own) serves a
  /// SystemOne model the admin has not switched off.
  bool get systemOneAvailable =>
      systemOneModels.any((model) => model.available);

  String get timeZone => settings['timezone']?.toString().trim() ?? '';

  bool get timeZoneFollowsDevice => settings['timezone_auto'] != false;

  List<String> get enabledModelIds {
    final raw = settings['enabled_models'];
    if (raw is List) {
      final filtered = <String>[];
      for (final item in raw) {
        final savedId = item.toString().trim();
        if (savedId.isEmpty) continue;
        final model = _modelForValue(savedId, supportedModels);
        final id = model?.id ?? savedId;
        // Availability belongs to execution-time routing, not persistence.
        // A saved choice remains selected until the user explicitly changes it.
        if (!filtered.contains(id)) {
          filtered.add(id);
        }
      }
      if (filtered.isNotEmpty) {
        return filtered;
      }
    }
    return supportedModels
        .where((model) => model.available)
        .map((model) => model.id)
        .toList();
  }

  String get defaultChatModel => _ensureModelValue(
    settings['default_chat_model']?.toString() ?? 'auto',
    supportedModels,
    allowAuto: true,
    preserveUnknown: true,
  );

  String get defaultSubagentModel => _ensureModelValue(
    settings['default_subagent_model']?.toString() ?? 'auto',
    supportedModels,
    allowAuto: true,
    preserveUnknown: true,
  );

  /// Models pinned to one kind of work (coding, research, ...). A kind with no
  /// entry follows the chat or sub-agent model.
  Map<String, String> get taskModels {
    final raw = settings['task_models'];
    if (raw is! Map) return const <String, String>{};
    return <String, String>{
      for (final entry in raw.entries)
        if (entry.value.toString().trim().isNotEmpty)
          entry.key.toString(): entry.value.toString(),
    };
  }

  String get defaultSpeechModel => _ensureModelValue(
    settings['default_speech_model']?.toString() ?? 'auto',
    supportedModels,
    allowAuto: true,
    preserveUnknown: true,
  );

  String get voiceSttProvider =>
      _settingString('voice_stt_provider', 'auto', lowercase: true);

  String get voiceSttModel => _settingString('voice_stt_model', '');
  String get voiceSpeechModel => _settingString('voice_speech_model', 'auto');

  /// Empty live voice values follow the server defaults in voiceCapabilities.
  String get voiceLiveProvider =>
      _settingString('voice_live_provider', '', lowercase: true);

  String get voiceLiveModel => _settingString('voice_live_model', '');

  String get voiceLiveVoice => _settingString('voice_live_voice', '');

  String get voiceInputMode =>
      _settingString('voice_input_mode', 'hands_free', lowercase: true);

  Map<String, dynamic> get voiceCapabilities =>
      _jsonMap(settings['voice_capabilities']);

  bool get isLiveVoiceCaptureStarting => _isStartingLiveVoice;

  bool get isLiveVoiceCaptureActive => _liveVoiceCaptureActive;

  bool get isLiveVoiceMicMuted => _liveVoiceMicMuted;

  DateTime? get liveVoiceSessionStartedAt => _liveVoiceSessionStartedAt;

  /// Mirrors the server's per-request admin flag; only decides what the UI
  /// shows. Every admin endpoint re-checks it server-side.
  bool get isAdmin => user?['isAdmin'] == true;

  String get accountLabel {
    final displayName = user?['display_name']?.toString().trim() ?? '';
    if (displayName.isNotEmpty) return displayName;
    return user?['username']?.toString() ??
        username.ifEmpty(appStrings.neoagentUser);
  }

  String get modelIndicator {
    if (defaultChatModel != 'auto') {
      final selected = _modelById(defaultChatModel);
      return selected?.label ?? defaultChatModel;
    }
    return appStrings.smartSelector2;
  }

  bool get showHealthSection =>
      !kIsWeb &&
      (defaultTargetPlatform == TargetPlatform.android ||
          defaultTargetPlatform == TargetPlatform.iOS);

  Future<void> _syncBackgroundHealthConfig() async {
    final cookie = _backendClient.sessionCookie ?? '';
    await _prefs?.setString('health_sync_backend_url', backendUrl);
    await _prefs?.remove('health_sync_session_cookie');
    final enabled =
        isAuthenticated &&
        showHealthSection &&
        (deviceHealthStatus?.permissionsGranted ?? false);
    await _prefs?.setBool('health_sync_enabled', enabled);
    await _healthBridge.configureBackgroundSync(
      enabled: enabled,
      backendUrl: backendUrl,
      sessionCookie: cookie,
    );
  }

  List<ChatEntry> get visibleChatMessages {
    if (activeRoom case final room?) {
      final speaker = room.member(roomSpeakerId);
      return <ChatEntry>[
        ..._roomMessages,
        if (speaker != null)
          ChatEntry(
            id: '',
            role: 'assistant',
            content: '',
            platform: 'room',
            createdAt: DateTime.now(),
            senderName: speaker.name,
            transient: true,
            typing: true,
          ),
      ];
    }
    final entries = <ChatEntry>[...chatMessages];
    if (isSendingMessage &&
        activeRun != null &&
        streamingAssistant.trim().isEmpty) {
      entries.add(
        ChatEntry(
          id: '',
          role: 'assistant',
          content: '',
          platform: 'live',
          createdAt: DateTime.now(),
          transient: true,
          typing: true,
        ),
      );
    } else if (streamingAssistant.trim().isNotEmpty) {
      entries.add(
        ChatEntry(
          id: '',
          role: 'assistant',
          content: streamingAssistant,
          platform: 'live',
          createdAt: DateTime.now(),
          transient: true,
        ),
      );
    }
    return entries;
  }

  ModelMeta? _modelById(String id) {
    return _modelForValue(id, supportedModels);
  }

  void _disconnectSocket() {
    socketConnected = false;
    _socketHasConnectedOnce = false;
    if (_liveVoiceSessionOpenCompleter != null &&
        !_liveVoiceSessionOpenCompleter!.isCompleted) {
      _liveVoiceSessionOpenCompleter!.completeError(
        StateError(appStrings.liveVoiceConnectionWasClosed),
      );
    }
    _liveVoiceSessionOpenCompleter = null;
    _socket?.dispose();
    _socket = null;
  }

  void _ensureSocketConnected() {
    unawaited(
      BackgroundKeepAlive.start(
        title: 'NeoAgent',
        body: appStrings.keepAliveNotificationBody,
      ),
    );
    final origin = _socketOrigin();
    final existing = _socket?.io.uri;
    if (_socket != null && existing == origin) {
      if (!socketConnected) {
        _socket!.connect();
      }
      return;
    }

    _disconnectSocket();

    final options = <String, dynamic>{
      'transports': <String>['websocket', 'polling'],
      'autoConnect': false,
      'reconnection': true,
      'reconnectionDelay': 800,
      'reconnectionDelayMax': 8000,
      'withCredentials': true,
    };

    final cookie = _backendClient.sessionCookie;
    if (!kIsWeb && cookie != null && cookie.isNotEmpty) {
      options['extraHeaders'] = <String, String>{'Cookie': cookie};
    }

    final socket = io.io(origin, options);
    socket.onAny((event, data) {
      if (_runTree.apply(event, _jsonMap(data))) {
        notifyListeners();
      }
      if (!_runActivityEvents.contains(event)) {
        return;
      }
      runActivity.value = (
        seq: runActivity.value.seq + 1,
        runId: _jsonMap(data)['runId']?.toString() ?? '',
      );
    });
    socket.onConnect((_) {
      socketConnected = true;
      unawaited(_AppNotificationService.requestIncomingCallPermission());
      socket.emit('integrations:status');
      if (isAuthenticated) {
        unawaited(refreshComputerDevices());
      }
      if (_socketHasConnectedOnce && isAuthenticated) {
        unawaited(refresh());
      }
      _socketHasConnectedOnce = true;
      _startRequestedVoiceCall();
      // A live call survives a socket drop: reopening the same session id
      // reattaches it on the server.
      if (voiceAssistantLiveState.hasActiveSession) {
        voiceAssistantLiveState = voiceAssistantLiveState.copyWith(
          transportState: 'reconnecting',
        );
        unawaited(
          ensureLiveVoiceSession().catchError((Object error) {
            voiceAssistantLiveState = voiceAssistantLiveState.copyWith(
              transportState: 'disconnected',
              error: _friendlyErrorMessage(error),
            );
            notifyListeners();
          }),
        );
      }
      notifyListeners();
    });
    socket.onDisconnect((_) {
      socketConnected = false;
      if (isSendingMessage && activeRun != null) {
        isSendingMessage = false;
        activeRun = activeRun!.copyWith(
          phase: 'Disconnected',
          pendingSteeringCount: 0,
        );
      }
      if (voiceAssistantLiveState.hasActiveSession) {
        voiceAssistantLiveState = voiceAssistantLiveState.copyWith(
          transportState: hasNetworkConnection
              ? 'reconnecting'
              : 'disconnected',
        );
      }
      notifyListeners();
    });
    socket.onConnectError((dynamic _) {
      socketConnected = false;
      if (voiceAssistantLiveState.hasActiveSession) {
        voiceAssistantLiveState = voiceAssistantLiveState.copyWith(
          transportState: 'reconnecting',
        );
      }
      notifyListeners();
    });
    socket.on('computer:status', (dynamic data) {
      computerRuntime = _jsonMap(data);
      notifyListeners();
    });
    socket.on('computer:devices', (dynamic data) {
      _applyComputerDevicesPayload(_jsonMap(data));
    });
    socket.on('teach:status', (dynamic data) {
      teachRuntime = _jsonMap(data);
      notifyListeners();
    });
    socket.on('messaging:qr', (dynamic data) {
      final payload = _jsonMap(data);
      if (!_matchesSelectedAgent(payload['agentId']?.toString())) return;
      final platform = payload['platform']?.toString() ?? 'whatsapp';
      final qr = payload['qr']?.toString() ?? '';
      if (qr.trim().isEmpty) return;
      _messagingQrRevision += 1;
      pendingMessagingQr = MessagingQrState(platform: platform, qr: qr);
      if (connectingMessagingQrPlatform == platform) {
        connectingMessagingQrPlatform = null;
      }
      final existing = messagingStatuses[platform];
      messagingStatuses = <String, MessagingPlatformStatus>{
        ...messagingStatuses,
        platform: MessagingPlatformStatus(
          platform: platform,
          status: 'awaiting_qr',
          lastConnected: existing?.lastConnected,
          authInfo: <String, dynamic>{
            ...?existing?.authInfo,
            'qrCode': qr,
            'status': 'awaiting_qr',
          },
        ),
      };
      notifyListeners();
    });
    socket.on('messaging:connected', (dynamic data) {
      final payload = _jsonMap(data);
      if (!_matchesSelectedAgent(payload['agentId']?.toString())) return;
      final platform = payload['platform']?.toString() ?? '';
      _messagingQrRevision += 1;
      if (platform.isEmpty || pendingMessagingQr?.platform == platform) {
        pendingMessagingQr = null;
      }
      if (platform.isEmpty || connectingMessagingQrPlatform == platform) {
        connectingMessagingQrPlatform = null;
      }
      notifyListeners();
      unawaited(refreshMessaging());
    });
    socket.on('messaging:disconnected', (dynamic data) {
      final payload = _jsonMap(data);
      if (!_matchesSelectedAgent(payload['agentId']?.toString())) return;
      final platform = payload['platform']?.toString() ?? '';
      var cleared = false;
      if (platform.isEmpty || pendingMessagingQr?.platform == platform) {
        pendingMessagingQr = null;
        cleared = true;
      }
      if (platform.isEmpty || connectingMessagingQrPlatform == platform) {
        connectingMessagingQrPlatform = null;
        cleared = true;
      }
      if (cleared) {
        _messagingQrRevision += 1;
        notifyListeners();
      }
      unawaited(refreshMessaging());
    });
    socket.on('messaging:linked', (dynamic _) {
      sharedMessagingLinkFailure = null;
      unawaited(refreshMessaging());
    });
    socket.on('messaging:link_failed', (dynamic _) {
      sharedMessagingLinkFailure = appStrings.sharedMessagingIdentityTaken;
      notifyListeners();
    });
    socket.on('messaging:logged_out', (dynamic data) {
      final payload = _jsonMap(data);
      if (!_matchesSelectedAgent(payload['agentId']?.toString())) return;
      final platform = payload['platform']?.toString() ?? '';
      var cleared = false;
      if (platform.isEmpty || pendingMessagingQr?.platform == platform) {
        pendingMessagingQr = null;
        cleared = true;
      }
      if (platform.isEmpty || connectingMessagingQrPlatform == platform) {
        connectingMessagingQrPlatform = null;
        cleared = true;
      }
      if (cleared) {
        _messagingQrRevision += 1;
        notifyListeners();
      }
      unawaited(refreshMessaging());
    });
    socket.on('messaging:attention_required', (dynamic data) {
      final payload = _jsonMap(data);
      final platform = payload['platform']?.toString() ?? '';
      if (platform.isEmpty) return;
      if (!kIsWeb && (Platform.isAndroid || Platform.isIOS)) {
        unawaited(
          _AppNotificationService.showMessagingConnectionNotification(platform),
        );
      }
    });
    socket.on('memory:sweep_progress', (dynamic data) {
      final payload = _jsonMap(data);
      final connectionId = _asInt(payload['connectionId']);
      if (connectionId <= 0) return;
      final progress = MemorySweepProgress.fromJson(payload);
      _liveMemorySweeps[connectionId] = progress;
      notifyListeners();
      if (!progress.isRunning) unawaited(refreshSkills());
    });
    socket.on('device_sync:wake', phoneSync.handleWake);
    socket.on('settings:changed', (dynamic data) {
      final keys = _jsonMap(data)['keys'];
      unawaited(
        _reloadSettingsChangedElsewhere(
          keys is List ? keys.map((key) => key.toString()).toList() : const [],
        ),
      );
    });
    socket.on('integrations:status', (dynamic data) {
      officialIntegrations = _decodeModelList(
        'official_integrations.socket',
        data,
        OfficialIntegrationItem.fromJson,
      );
      notifyListeners();
    });
    socket.on('messaging:sent', (dynamic data) {
      final payload = _jsonMap(data);
      final agentId =
          payload['agentId']?.toString() ?? payload['agent_id']?.toString();
      if (!_matchesSelectedAgent(agentId)) {
        return;
      }
      messagingMessages = <MessagingMessage>[
        MessagingMessage.fromSocket(payload, outgoing: true),
        ...messagingMessages,
      ];
      _appendAssistantChatMessage(
        payload['content']?.toString() ?? '',
        platform:
            payload['platform']?.toString().ifEmpty('webchat') ?? 'webchat',
      );
      notifyListeners();
    });
    socket.on('messaging:message', (dynamic data) {
      final payload = _jsonMap(data);
      final agentId =
          payload['agentId']?.toString() ?? payload['agent_id']?.toString();
      if (!_matchesSelectedAgent(agentId)) {
        return;
      }
      messagingMessages = <MessagingMessage>[
        MessagingMessage.fromSocket(payload, outgoing: false),
        ...messagingMessages,
      ];
      _appendUserChatMessage(
        payload['content']?.toString() ?? '',
        platform:
            payload['platform']?.toString().ifEmpty('webchat') ?? 'webchat',
      );
      notifyListeners();
    });
    socket.on('messaging:blocked_sender', (dynamic data) {
      final blockedNotice = BlockedSenderNotice.fromSocket(_jsonMap(data));
      final blocked = MessagingMessage.fromBlockedNotice(blockedNotice);
      messagingMessages = <MessagingMessage>[blocked, ...messagingMessages];
      _enqueueBlockedSenderNotice(blockedNotice);
      errorMessage = appStrings.arg1IsBlockedOnArg2Update(
        blocked.senderLabel,
        blocked.platform.toUpperCase(),
      );
      notifyListeners();
    });
    socket.on('messaging:error', (dynamic data) {
      final payload = _jsonMap(data);
      final messagingError = payload['error']?.toString();
      errorMessage = messagingError == null
          ? appStrings.messagingErrorPleaseTryAgain
          : _friendlyErrorMessage(BackendException(messagingError));
      notifyListeners();
    });
    socket.on('voice:incoming_call', (dynamic data) {
      final call = IncomingAgentCall.fromJson(_jsonMap(data));
      if (call.callId.isEmpty) return;
      incomingAgentCall = call;
      _incomingCallExpiryTimer?.cancel();
      final delay = call.expiresAt.difference(DateTime.now());
      _incomingCallExpiryTimer = Timer(
        delay.isNegative ? Duration.zero : delay,
        () {
          _clearIncomingAgentCall(call.callId);
          notifyListeners();
        },
      );
      lastEndedCall = null;
      unawaited(_ringIncomingAgentCall(call));
      final early = _earlySystemCallAction;
      _earlySystemCallAction = null;
      if (early?.callId == call.callId) {
        _handleCallNotificationAction(early!.callId, early.action);
      }
      notifyListeners();
    });
    socket.on('voice:call_cancelled', (dynamic data) {
      _clearIncomingAgentCall(_jsonMap(data)['callId']?.toString());
      notifyListeners();
    });
    socket.on('voice:call_ended', (dynamic data) {
      _clearIncomingAgentCall(_jsonMap(data)['callId']?.toString());
      notifyListeners();
    });
    socket.on('voice:session_ready', (dynamic data) {
      final payload = _jsonMap(data);
      final readySessionId = payload['sessionId']?.toString();
      if (readySessionId != null && readySessionId == _abandonedCallId) {
        _abandonedCallId = null;
        socket.emit('voice:session_close', <String, dynamic>{
          'sessionId': readySessionId,
          'cancelTask': false,
        });
        return;
      }
      final acceptedCall = incomingAgentCall;
      final acceptedCallId = acceptedCall?.callId;
      final isAcceptedCall =
          acceptedCallId != null &&
          payload['sessionId']?.toString() == acceptedCallId;
      if (isAcceptedCall) {
        if (acceptedCall!.agentId.isNotEmpty &&
            agentProfiles.any((agent) => agent.id == acceptedCall.agentId)) {
          selectedAgentId = acceptedCall.agentId;
          unawaited(_persistSelectedAgentId(acceptedCall.agentId));
        }
        _clearIncomingAgentCall(acceptedCallId, sessionStarted: true);
        setSelectedSection(AppSection.voiceAssistant);
        // The server opened this session, so ensureLiveVoiceSession, which
        // starts call routing for calls the owner places, never ran.
        unawaited(_startLiveVoiceTelecomRouting());
      }
      final outputSampleRate = _asInt(payload['outputSampleRate']) >= 8000
          ? _asInt(payload['outputSampleRate'])
          : 24000;
      _liveVoiceHearingSpeech = false;
      voiceAssistantLiveState = voiceAssistantLiveState.copyWith(
        sessionId: payload['sessionId']?.toString() ?? '',
        inputMode:
            payload['inputMode']?.toString().ifEmpty('hands_free') ??
            'hands_free',
        inputSampleRate: _asInt(payload['inputSampleRate']) >= 8000
            ? _asInt(payload['inputSampleRate'])
            : 24000,
        outputSampleRate: outputSampleRate,
        provider: payload['provider']?.toString() ?? '',
        model: payload['model']?.toString() ?? '',
        voice: payload['voice']?.toString() ?? '',
        tasks: _voiceCallTasksFrom(payload),
        transportState: 'connected',
        state: 'listening',
        clearError: true,
      );
      unawaited(
        _liveVoicePlayer.start(sampleRate: outputSampleRate).catchError((
          Object error,
          StackTrace stackTrace,
        ) {
          AppDiagnostics.log(
            'voice',
            'playback.start_failed',
            error: error,
            stackTrace: stackTrace,
          );
          voiceAssistantLiveState = voiceAssistantLiveState.copyWith(
            error: appStrings.voicePlaybackIsUnavailableOnThis,
          );
          _syncVoiceWorkClicks();
          notifyListeners();
        }),
      );
      _liveVoiceSessionStartedAt ??= DateTime.now();
      _syncVoiceWorkClicks();
      if (_liveVoiceSessionOpenCompleter != null &&
          !_liveVoiceSessionOpenCompleter!.isCompleted) {
        _liveVoiceSessionOpenCompleter!.complete();
      }
      // An answered call is a phone call: in hands-free mode the microphone
      // opens right away.
      if (isAcceptedCall && voiceAssistantLiveState.isHandsFree) {
        unawaited(startLiveVoiceCapture().catchError((Object _) {}));
      }
      notifyListeners();
    });
    socket.on('voice:state', (dynamic data) {
      final payload = _jsonMap(data);
      if (!_matchesLiveVoiceSessionPayload(payload)) return;
      final state = payload['state']?.toString() ?? 'idle';
      if (state == 'closed') {
        unawaited(closeLiveVoiceSession(error: voiceAssistantLiveState.error));
        return;
      }
      if (state == 'listening' && voiceAssistantLiveState.isSpeaking) {
        _liveVoicePlayer.drain();
      }
      _liveVoiceHearingSpeech = state == 'speaking';
      voiceAssistantLiveState = voiceAssistantLiveState.copyWith(state: state);
      _syncVoiceWorkClicks();
      notifyListeners();
    });
    socket.on('voice:audio', (dynamic data) {
      final payload = _jsonMap(data);
      if (!_matchesLiveVoiceSessionPayload(payload)) return;
      final encoded = payload['audioBase64']?.toString() ?? '';
      if (encoded.isEmpty) return;
      _liveVoiceHearingSpeech = true;
      _haltVoiceWorkClicks();
      _liveVoicePlayer.add(base64Decode(encoded));
    });
    socket.on('voice:interrupted', (dynamic data) {
      if (!_matchesLiveVoiceSessionPayload(_jsonMap(data))) return;
      _liveVoiceHearingSpeech = false;
      unawaited(_liveVoicePlayer.flush());
      _syncVoiceWorkClicks();
    });
    socket.on('voice:transcript', (dynamic data) {
      final payload = _jsonMap(data);
      if (!_matchesLiveVoiceSessionPayload(payload)) return;
      _applyLiveVoiceTranscript(payload);
      notifyListeners();
    });
    socket.on('voice:task', (dynamic data) {
      final payload = _jsonMap(data);
      if (!_matchesLiveVoiceSessionPayload(payload)) return;
      final runId = payload['runId']?.toString() ?? '';
      final tasks = voiceAssistantLiveState.tasks
          .where((task) => task.runId != runId)
          .toList();
      if (payload['status']?.toString() == 'running') {
        tasks.add(
          VoiceCallTask(
            runId: runId,
            request: payload['request']?.toString() ?? '',
          ),
        );
      }
      voiceAssistantLiveState = voiceAssistantLiveState.copyWith(tasks: tasks);
      _syncVoiceWorkClicks();
      notifyListeners();
    });
    socket.on('voice:error', (dynamic data) {
      final payload = _jsonMap(data);
      if (!_matchesLiveVoiceSessionPayload(payload)) return;
      // A session-scoped error with no session on this side is a late reply
      // about a call that already ended (trailing audio after hang-up).
      final errorSessionId = payload['sessionId']?.toString().trim() ?? '';
      if (errorSessionId.isNotEmpty &&
          voiceAssistantLiveState.sessionId.trim().isEmpty) {
        return;
      }
      final voiceError = payload['error']?.toString();
      final message = voiceError == null
          ? appStrings.liveVoiceFailed
          : _friendlyErrorMessage(BackendException(voiceError));
      final opening = _liveVoiceSessionOpenCompleter;
      if (payload['recoverable'] != true &&
          opening != null &&
          !opening.isCompleted) {
        opening.completeError(StateError(message));
      }
      voiceAssistantLiveState = voiceAssistantLiveState.copyWith(
        error: message,
      );
      _syncVoiceWorkClicks();
      notifyListeners();
    });
    socket.on('room:message', (dynamic data) {
      final message = _jsonMap(data);
      if (message['roomId'] == activeRoomId) {
        _addRoomMessage(message);
        if (message['agentId'] == roomSpeakerId) roomSpeakerId = '';
        notifyListeners();
      }
    });
    socket.on('room:turn', (dynamic data) {
      final payload = _jsonMap(data);
      if (payload['roomId'] != activeRoomId) return;
      roomSpeakerId = payload['agentId']?.toString() ?? '';
      notifyListeners();
    });
    socket.on('room:turn_failed', (dynamic data) {
      final payload = _jsonMap(data);
      if (payload['roomId'] != activeRoomId) return;
      roomSpeakerId = '';
      errorMessage = payload['error']?.toString();
      notifyListeners();
    });
    socket.on('room:idle', (dynamic data) {
      if (_jsonMap(data)['roomId'] != activeRoomId) return;
      roomSpeakerId = '';
      notifyListeners();
    });
    socket.on('run:start', (dynamic data) {
      final payload = _jsonMap(data);
      final triggerSource = payload['triggerSource']?.toString() ?? '';
      final runId = payload['runId']?.toString() ?? '';
      final agentId =
          payload['agentId']?.toString() ?? payload['agent_id']?.toString();
      if (triggerSource == 'voice_live') {
        _voiceRunIds.add(runId);
        return;
      }
      final pendingSteeringCount = activeRun?.pendingSteeringCount ?? 0;
      // A run another run started lives in its parent's run tree.
      if (_isBackgroundRun(triggerSource) ||
          (payload['parentRunId']?.toString() ?? '').isNotEmpty) {
        _backgroundRunIds.add(runId);
        unawaited(refreshRunsOnly());
        return;
      }
      if (!_matchesSelectedAgent(agentId)) {
        _backgroundRunIds.add(runId);
        return;
      }
      _failedForegroundRunId = null;
      activeRun = ActiveRunState(
        runId: runId,
        title:
            payload['title']?.toString().ifEmpty(appStrings.runningTask) ??
            appStrings.runningTask,
        model: payload['model']?.toString() ?? '',
        triggerSource: triggerSource,
        phase: 'Starting',
        iteration: 0,
        pendingSteeringCount: pendingSteeringCount,
      );
      toolEvents = const <ToolEventItem>[];
      streamingAssistant = '';
      _streamingIteration = 0;
      isSendingMessage = true;
      notifyListeners();
    });
    socket.on('run:background', (dynamic data) {
      final runId = _jsonMap(data)['runId']?.toString() ?? '';
      // Any run moving to the background (chat or messaging) joins the
      // background task list, which comes from the run list.
      unawaited(refreshRunsOnly());
      if (runId.isEmpty || activeRun?.runId != runId) {
        return;
      }
      _backgroundRunIds.add(runId);
      _detachedChatRunIds.add(runId);
      activeRun = null;
      streamingAssistant = '';
      toolEvents = const <ToolEventItem>[];
      isSendingMessage = false;
      notifyListeners();
    });
    socket.on('run:thinking', (dynamic data) {
      final payload = _jsonMap(data);
      _runThinkingEvents.add(RunThinkingEvent.fromJson(payload));
      final runId = payload['runId']?.toString() ?? '';
      if (_voiceRunIds.contains(runId)) {
        return;
      }
      if (_backgroundRunIds.contains(runId)) {
        return;
      }
      // Comes with every bit of thinking; only a change is worth a rebuild.
      final run = activeRun;
      final iteration = _asInt(payload['iteration']);
      if (run?.runId == runId &&
          payload['status'] == 'live' &&
          (run!.phase != 'Thinking' || run.iteration != iteration)) {
        activeRun = run.copyWith(phase: 'Thinking', iteration: iteration);
        notifyListeners();
      }
    });
    socket.on('run:analysis', (dynamic data) {
      final payload = _jsonMap(data);
      final runId = payload['runId']?.toString() ?? '';
      if (_voiceRunIds.contains(runId)) {
        return;
      }
      if (_backgroundRunIds.contains(runId)) {
        return;
      }
      final summary = [
        appStrings.modeArg1(payload['mode']?.toString() ?? 'execute'),
        appStrings.verificationArg12(
          payload['verification_need']?.toString() ?? 'none',
        ),
        appStrings.freshnessArg1(
          payload['freshness_risk']?.toString() ?? 'none',
        ),
      ].join(' | ');
      toolEvents = _capToolEvents(<ToolEventItem>[
        ...toolEvents,
        ToolEventItem(
          id: 'analysis-${DateTime.now().microsecondsSinceEpoch}',
          toolName: 'analysis',
          type: 'analysis',
          status: 'completed',
          summary: summary,
        ),
      ]);
      if (activeRun?.runId == runId) {
        activeRun = activeRun!.copyWith(phase: 'Analyzing');
      }
      notifyListeners();
    });
    socket.on('run:plan', (dynamic data) {
      final payload = _jsonMap(data);
      final runId = payload['runId']?.toString() ?? '';
      if (_voiceRunIds.contains(runId)) {
        return;
      }
      if (_backgroundRunIds.contains(runId)) {
        return;
      }
      final steps = _jsonList(payload['steps'], fallbackToMapValues: true)
          .map((item) {
            if (item is Map) {
              return item['title']?.toString() ?? '';
            }
            return item.toString();
          })
          .where((item) => item.trim().isNotEmpty)
          .take(4)
          .join(' | ');
      toolEvents = _capToolEvents(<ToolEventItem>[
        ...toolEvents,
        ToolEventItem(
          id: 'plan-${DateTime.now().microsecondsSinceEpoch}',
          toolName: 'plan',
          type: 'planning',
          status: 'completed',
          summary: steps.ifEmpty(appStrings.executionPlanCreated),
        ),
      ]);
      if (activeRun?.runId == runId) {
        activeRun = activeRun!.copyWith(phase: 'Planning');
      }
      notifyListeners();
    });
    socket.on('run:stopping', (dynamic data) {
      final payload = _jsonMap(data);
      final runId = payload['runId']?.toString() ?? '';
      if (_voiceRunIds.contains(runId)) {
        return;
      }
      if (_backgroundRunIds.contains(runId)) {
        return;
      }
      if (activeRun?.runId == runId) {
        activeRun = activeRun!.copyWith(phase: 'Stopping');
        notifyListeners();
      }
    });
    socket.on('run:pausing', (dynamic data) {
      final payload = _jsonMap(data);
      final runId = payload['runId']?.toString() ?? '';
      if (activeRun?.runId == runId) {
        activeRun = activeRun!.copyWith(phase: 'Pausing');
        notifyListeners();
      }
    });
    socket.on('run:tool_start', (dynamic data) {
      final payload = _jsonMap(data);
      final runId = payload['runId']?.toString() ?? '';
      if (_voiceRunIds.contains(runId)) {
        return;
      }
      if (_backgroundRunIds.contains(runId)) {
        return;
      }
      final item = ToolEventItem(
        id:
            payload['stepId']?.toString().ifEmpty(
              DateTime.now().microsecondsSinceEpoch.toString(),
            ) ??
            DateTime.now().microsecondsSinceEpoch.toString(),
        toolName: payload['toolName']?.toString() ?? 'tool',
        type: payload['type']?.toString() ?? '',
        status: 'running',
        summary: _summarizeToolArgs(payload['toolArgs']),
        device: ToolDeviceInfo.fromJson(payload['device']),
      );
      toolEvents = _capToolEvents(<ToolEventItem>[
        ...toolEvents.where((event) => event.id != item.id),
        item,
      ]);
      // Text streamed before a tool call was the agent thinking out loud, not
      // its answer. Keep it in the activity timeline and take it out of the live
      // bubble so it cannot be mistaken for a reply that later changed.
      final preamble = streamingAssistant.trim();
      if (preamble.isNotEmpty) {
        _appendToolNote(preamble, toolName: 'reasoning');
        streamingAssistant = '';
      }
      if (activeRun?.runId == runId) {
        activeRun = activeRun!.copyWith(phase: appStrings.runningTool);
      }
      notifyListeners();
    });
    socket.on('run:verification', (dynamic data) {
      final payload = _jsonMap(data);
      final runId = payload['runId']?.toString() ?? '';
      if (_voiceRunIds.contains(runId)) {
        return;
      }
      if (_backgroundRunIds.contains(runId)) {
        return;
      }
      toolEvents = _capToolEvents(<ToolEventItem>[
        ...toolEvents,
        ToolEventItem(
          id: 'verification-${DateTime.now().microsecondsSinceEpoch}',
          toolName: 'verification',
          type: 'verification',
          status: payload['status']?.toString() == 'verified'
              ? 'completed'
              : 'failed',
          summary:
              payload['notes']?.toString().ifEmpty(
                appStrings.verificationStatusArg1(
                  payload['status']?.toString() ?? 'unknown',
                ),
              ) ??
              appStrings.verificationCompleted,
        ),
      ]);
      if (activeRun?.runId == runId) {
        activeRun = activeRun!.copyWith(phase: 'Verifying');
      }
      notifyListeners();
    });
    socket.on('run:tool_end', (dynamic data) {
      final payload = _jsonMap(data);
      final runId = payload['runId']?.toString() ?? '';
      if (_voiceRunIds.contains(runId)) {
        return;
      }
      if (_backgroundRunIds.contains(runId)) {
        return;
      }
      final stepId = payload['stepId']?.toString() ?? '';
      ToolDeviceInfo? eventDevice = ToolDeviceInfo.fromJson(payload['device']);
      if (eventDevice == null) {
        for (final existing in toolEvents) {
          if (existing.id == stepId && existing.device != null) {
            eventDevice = existing.device;
            break;
          }
        }
      }
      final updated = ToolEventItem(
        id: stepId,
        toolName: payload['toolName']?.toString() ?? 'tool',
        type: payload['type']?.toString() ?? '',
        status: payload['status']?.toString() ?? 'completed',
        summary:
            _eventErrorText(payload['error']) ??
            _summarizeToolResult(payload['result']),
        device: eventDevice,
      );
      var replaced = false;
      final next = toolEvents.map((event) {
        if (event.id == stepId) {
          replaced = true;
          return updated;
        }
        return event;
      }).toList();
      if (!replaced) {
        next.add(updated);
      }
      toolEvents = _capToolEvents(next);
      final toolName = payload['toolName']?.toString() ?? '';
      final screenshotPath =
          payload['screenshotPath']?.toString() ??
          (payload['result'] is Map
              ? (payload['result'] as Map)['screenshotPath']?.toString()
              : null);
      if (screenshotPath != null && screenshotPath.isNotEmpty) {
        if (toolName.startsWith('android_')) {
          androidScreenshotPath = screenshotPath;
        }
      }
      if (toolName.startsWith('android_')) {
        unawaited(refreshDevices());
      }
      notifyListeners();
    });
    socket.on('tool:approval_required', (dynamic data) {
      final payload = _jsonMap(data);
      final req = ToolApprovalRequest.fromJson(payload);
      // An already-expired request must not be presented as actionable.
      if (!req.expiresAt.isAfter(DateTime.now())) return;
      pendingApproval = req;
      notifyListeners();
      // Show interactive push notification when app is backgrounded
      if (!kIsWeb && (Platform.isAndroid || Platform.isIOS)) {
        _AppNotificationService.showApprovalNotification(req);
      }
    });
    socket.on('tool:approval_resolved', (dynamic data) {
      final payload = _jsonMap(data);
      final resolvedId = payload['approvalId']?.toString() ?? '';
      if (pendingApproval?.approvalId == resolvedId) {
        _AppNotificationService.cancelApprovalNotification(resolvedId);
        pendingApproval = null;
        notifyListeners();
      }
    });
    socket.on('a2ui:resolved', (dynamic data) {
      final payload = _jsonMap(data);
      final surfaceId = payload['surfaceId']?.toString() ?? '';
      final index = surfaceId.isEmpty
          ? -1
          : chatMessages.indexWhere((e) => e.a2uiSurfaceId == surfaceId);
      if (index < 0) return;
      final entry = chatMessages[index];
      final state = _jsonMap(payload['state']);
      chatMessages = <ChatEntry>[...chatMessages]
        ..[index] = entry.withMetadata(<String, dynamic>{'a2uiState': state});
      // An answer given in the app is the person's next message here; one
      // given in a chat arrives with that chat's messages.
      final answer = state['answer']?.toString() ?? '';
      if (state['status'] == 'answered' && entry.platformTag == null) {
        _appendUserChatMessage(answer, platform: 'flutter');
      }
      notifyListeners();
    });
    socket.on('run:steer_queued', (dynamic data) {
      final payload = _jsonMap(data);
      final runId = payload['runId']?.toString() ?? '';
      if (_voiceRunIds.contains(runId)) {
        return;
      }
      if (_backgroundRunIds.contains(runId)) {
        return;
      }
      toolEvents = _capToolEvents(<ToolEventItem>[
        ...toolEvents,
        ToolEventItem(
          id: 'steer-queued-${DateTime.now().microsecondsSinceEpoch}',
          toolName: 'steering',
          type: 'note',
          status: 'completed',
          summary: appStrings.queuedAsSteeringForTheCurrent(
            payload['content']?.toString() ?? '',
          ),
        ),
      ]);
      if (activeRun?.runId == runId || activeRun?.runId == 'pending') {
        activeRun = activeRun!.copyWith(
          pendingSteeringCount: _asInt(payload['pendingCount']),
        );
      }
      notifyListeners();
    });
    socket.on('run:steer_applied', (dynamic data) {
      final payload = _jsonMap(data);
      final runId = payload['runId']?.toString() ?? '';
      if (_voiceRunIds.contains(runId)) {
        return;
      }
      if (_backgroundRunIds.contains(runId)) {
        return;
      }
      toolEvents = _capToolEvents(<ToolEventItem>[
        ...toolEvents,
        ToolEventItem(
          id: 'steer-applied-${DateTime.now().microsecondsSinceEpoch}',
          toolName: 'steering',
          type: 'note',
          status: 'completed',
          summary: payload['count'] == 1
              ? appStrings.appliedTheLatestSteeringUpdateToThe
              : appStrings.appliedArg1QueuedSteeringUpdatesTo(
                  _asInt(payload['count']),
                ),
        ),
      ]);
      if (activeRun?.runId == runId || activeRun?.runId == 'pending') {
        activeRun = activeRun!.copyWith(
          pendingSteeringCount: _asInt(payload['pendingCount']),
          phase: appStrings.incorporatingSteering,
        );
      }
      notifyListeners();
    });
    socket.on('run:interim', (dynamic data) {
      final payload = _jsonMap(data);
      final runId = payload['runId']?.toString() ?? '';
      if (_voiceRunIds.contains(runId)) {
        return;
      }
      _appendToolNote(payload['message']?.toString() ?? '');
      if (runId.isNotEmpty && activeRun?.runId == runId) {
        final phase = payload['phase']?.toString().trim() ?? '';
        if (phase.isNotEmpty) {
          activeRun = activeRun!.copyWith(phase: phase);
        }
      }
      notifyListeners();
    });
    socket.on('run:assistant_interim', (dynamic data) {
      final payload = _jsonMap(data);
      final runId = payload['runId']?.toString() ?? '';
      if (_voiceRunIds.contains(runId)) {
        return;
      }
      final content = payload['content']?.toString() ?? '';
      final kind =
          payload['kind']?.toString().ifEmpty('progress') ?? 'progress';
      final platform = payload['platform']?.toString().ifEmpty('web') ?? 'web';
      _appendAssistantChatMessage(content, platform: platform);
      _appendToolNote(content, toolName: 'interim_$kind');
      if (activeRun?.runId == runId) {
        activeRun = activeRun!.copyWith(phase: 'Responding');
      }
      notifyListeners();
    });
    socket.on('run:stream', (dynamic data) {
      final payload = _jsonMap(data);
      final runId = payload['runId']?.toString() ?? '';
      if (_voiceRunIds.contains(runId)) {
        return;
      }
      if (_backgroundRunIds.contains(runId)) {
        return;
      }
      // Each model turn restarts its stream from empty, so the payload is the
      // text of that turn alone. Without tracking the turn, a later turn's text
      // overwrote the live bubble in place and the answer appeared to rewrite
      // itself; a new turn now starts a new bubble instead.
      final iteration = _asInt(payload['iteration']);
      if (iteration != _streamingIteration) {
        _streamingIteration = iteration;
        streamingAssistant = '';
      }
      streamingAssistant = payload['content']?.toString() ?? '';
      if (activeRun?.runId == runId) {
        activeRun = activeRun!.copyWith(
          phase: toolEvents.any((event) => event.status == 'running')
              ? appStrings.runningTool
              : 'Streaming',
        );
      }
      notifyListeners();
    });
    socket.on('run:usage', (dynamic data) {
      final payload = _jsonMap(data);
      final runId = payload['runId']?.toString() ?? '';
      if (activeRun?.runId != runId) {
        return;
      }
      _noteChatGeneration(payload, runId);
      notifyListeners();
    });
    socket.on('chat:cleared', (dynamic _) {
      chatMessages = const <ChatEntry>[];
      _resetChatHistoryPagination();
      notifyListeners();
    });
    socket.on('run:complete', (dynamic data) {
      final payload = _jsonMap(data);
      final runId = payload['runId']?.toString() ?? '';
      _noteChatGeneration(payload, runId);
      if (_voiceRunIds.remove(runId)) {
        // A hand-off that finished after the call ended arrives as a chat
        // delivery instead of speech.
        final content = payload['content']?.toString().trim() ?? '';
        if (!voiceAssistantLiveState.hasActiveSession &&
            payload['outboxId'] != null &&
            content.isNotEmpty) {
          _appendAssistantChatMessage(content, platform: 'voice_live');
        }
        unawaited(refreshRateLimitUsage());
        notifyListeners();
        return;
      }
      if (_detachedChatRunIds.remove(runId)) {
        final content = payload['content']?.toString().trim() ?? '';
        if (content.isNotEmpty) {
          _appendAssistantChatMessage(content, platform: 'web');
        }
      }
      if (_backgroundRunIds.remove(runId)) {
        unawaited(refreshRunsOnly());
        unawaited(refreshMemory());
        unawaited(refreshRateLimitUsage());
        notifyListeners();
        return;
      }
      final content = payload['content']?.toString().trim() ?? '';
      if (content.isNotEmpty) {
        final surface = payload['a2ui'];
        _appendAssistantChatMessage(
          content,
          platform: 'web',
          metadata: surface is Map
              ? <String, dynamic>{'a2ui': _jsonMap(surface)}
              : const <String, dynamic>{},
        );
      }
      if (!_isNewerRunActive(runId)) {
        streamingAssistant = '';
        isSendingMessage = false;
      }
      if (activeRun?.runId == runId) {
        activeRun = activeRun!.copyWith(
          phase: 'Completed',
          pendingSteeringCount: 0,
        );
      }
      unawaited(refreshRunsOnly());
      unawaited(refreshRateLimitUsage());
      notifyListeners();
    });
    socket.on('run:stopped', (dynamic data) {
      final payload = _jsonMap(data);
      final runId = payload['runId']?.toString() ?? '';
      clearPendingApprovalForRun(runId);
      if (_voiceRunIds.remove(runId)) {
        return;
      }
      _detachedChatRunIds.remove(runId);
      if (_backgroundRunIds.remove(runId)) {
        unawaited(refreshRunsOnly());
        unawaited(refreshMemory());
        notifyListeners();
        return;
      }
      streamingAssistant = '';
      isSendingMessage = false;
      if (activeRun?.runId == runId) {
        activeRun = activeRun!.copyWith(
          phase: 'Stopped',
          pendingSteeringCount: 0,
        );
      }
      unawaited(refreshRunsOnly());
      notifyListeners();
    });
    socket.on('run:interrupted', (dynamic data) {
      final payload = _jsonMap(data);
      final runId = payload['runId']?.toString() ?? '';
      clearPendingApprovalForRun(runId);
      if (_voiceRunIds.remove(runId)) {
        return;
      }
      _detachedChatRunIds.remove(runId);
      if (_backgroundRunIds.remove(runId)) {
        unawaited(refreshRunsOnly());
        unawaited(refreshMemory());
        notifyListeners();
        return;
      }
      streamingAssistant = '';
      isSendingMessage = false;
      if (activeRun?.runId == runId) {
        activeRun = activeRun!.copyWith(
          phase: 'Interrupted',
          pendingSteeringCount: 0,
        );
      }
      unawaited(refreshRunsOnly());
      notifyListeners();
    });
    socket.on('run:error', (dynamic data) {
      final payload = _jsonMap(data);
      final runId = payload['runId']?.toString();
      if (runId != null && _voiceRunIds.remove(runId)) {
        return;
      }
      if (runId != null) {
        if (_detachedChatRunIds.remove(runId)) {
          if (payload['code'] == _aiModelsUnavailableCode) {
            _showModelSetupNotice(fromChat: true);
          } else {
            errorMessage = _friendlyErrorMessage(
              BackendException(
                payload['error']?.toString().trim() ??
                    appStrings.iCouldNotCompleteThatRequest,
              ),
            );
          }
        }
        if (_backgroundRunIds.remove(runId)) {
          unawaited(refreshRunsOnly());
          notifyListeners();
          return;
        }
      }
      if (_isNewerRunActive(runId ?? '')) {
        unawaited(refreshRunsOnly());
        return;
      }
      streamingAssistant = '';
      _failedForegroundRunId =
          runId ?? DateTime.now().microsecondsSinceEpoch.toString();
      activeRun = null;
      isSendingMessage = false;
      unawaited(refreshRunsOnly());
      if (payload['code'] == _aiModelsUnavailableCode) {
        _showModelSetupNotice(fromChat: true);
        notifyListeners();
        return;
      }
      final message =
          payload['error']?.toString().trim() ??
          appStrings.iCouldNotCompleteThatRequest;
      errorMessage = _friendlyErrorMessage(
        BackendException(
          message,
          statusCode: payload['code'] == 'RATE_LIMIT_EXCEEDED' ? 429 : null,
        ),
      );
      if (payload['code'] == 'RATE_LIMIT_EXCEEDED') {
        unawaited(refreshRateLimitUsage());
      }
      notifyListeners();
    });
    socket.on('tasks:task_complete', (dynamic _) {
      unawaited(refreshTasks());
    });
    socket.on('tasks:task_running', (dynamic _) {
      unawaited(refreshTasks());
    });
    socket.on('tasks:task_error', (dynamic _) {
      unawaited(refreshTasks());
    });
    socket.on('tasks:task_deleted', (dynamic _) {
      unawaited(refreshTasks());
    });
    socket.on('tasks:task_skipped', (dynamic _) {
      unawaited(refreshTasks());
    });
    socket.on('skill:learned', (dynamic _) {
      unawaited(refreshSkills());
    });
    socket.on('agent_task:update', (dynamic _) {
      unawaited(refreshAgentTasks());
    });
    socket.on('agents:changed', (dynamic _) {
      unawaited(refreshAgentProfiles());
    });
    socket.connect();
    _socket = socket;
  }

  // A follow-up sent while a run was finishing starts its own run; the older
  // run's completion or error must not end the newer run's live state.
  bool _isNewerRunActive(String runId) {
    final current = activeRun;
    return runId.isNotEmpty &&
        current != null &&
        current.runId != runId &&
        current.runId != 'pending';
  }

  /// Runs that do not answer the open chat: routines, messaging, group
  /// rooms, and work other agents (A2A) or an editor (ACP) sent.
  bool _isBackgroundRun(String triggerSource) {
    return triggerSource == 'schedule' ||
        triggerSource == 'tasks' ||
        triggerSource == 'messaging' ||
        triggerSource == 'a2a' ||
        triggerSource == 'acp' ||
        triggerSource.startsWith('room');
  }

  String _socketOrigin() {
    final trimmed = backendUrl.trim();
    if (trimmed.isEmpty) {
      final base = Uri.base;
      final port = base.hasPort ? ':${base.port}' : '';
      return '${base.scheme}://${base.host}$port';
    }
    final uri = Uri.parse(trimmed);
    final port = uri.hasPort ? ':${uri.port}' : '';
    return '${uri.scheme}://${uri.host}$port';
  }
}
