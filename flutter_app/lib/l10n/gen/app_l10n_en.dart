// ignore: unused_import
import 'package:intl/intl.dart' as intl;

import 'app_l10n.dart';

// ignore_for_file: type=lint

/// The translations for English (`en`).
class AppL10nEn extends AppL10n {
  AppL10nEn([String locale = 'en']) : super(locale);

  @override
  String chatSendHintArg1(String key) {
    return '$key to send';
  }

  @override
  String chatNewLineHintArg1(String key) {
    return '$key new line';
  }

  @override
  String get chatSendKeySetting => 'Send messages with';

  @override
  String get chatSendKeySettingDescription =>
      'The other combination starts a new line.';

  @override
  String chatTokensPerSecondArg1(String rate) {
    return '$rate tok/s';
  }

  @override
  String chatCacheHitArg1(String percent) {
    return '$percent% cached';
  }

  @override
  String get chatGenerationStatsTooltip =>
      'Speed: tokens generated per second while the answer streamed, from the first token on. Cache: share of prompt tokens the provider served from its prompt cache. – means the provider did not report it.';

  @override
  String get onboardingEyebrowWelcome => 'Welcome';

  @override
  String get onboardingEyebrowCommunication => 'Communication';

  @override
  String get onboardingEyebrowIntelligence => 'Intelligence';

  @override
  String get onboardingEyebrowComputer => 'Computer';

  @override
  String get onboardingEyebrowAutomation => 'Automation';

  @override
  String get onboardingNext => 'Next';

  @override
  String get onboardingIntroCouldNotLoad => 'The intro couldn’t be loaded.';

  @override
  String get onboardingModelDescription =>
      'Pick the model NeoAgent should use by default, or let it choose automatically.';

  @override
  String get onboardingLoadingModels => 'Loading models…';

  @override
  String get noAiModelTitle => 'No AI model is set up yet';

  @override
  String get noAiModelBody =>
      'Add an API key from a provider such as OpenAI, Anthropic or Google. NeoAgent then shows the models you can use.';

  @override
  String get noAiModelChatBody =>
      'NeoAgent needs an AI model to answer. Add an API key from a provider such as OpenAI, Anthropic or Google.';

  @override
  String get addApiKey => 'Add API key';

  @override
  String onboardingMessagingConnected(String platform) {
    return '$platform is connected.';
  }

  @override
  String onboardingMessagingWaiting(String platform) {
    return 'Waiting for $platform to connect…';
  }

  @override
  String onboardingFinishFailed(String error) {
    return 'Setup couldn’t be saved: $error';
  }

  @override
  String get onboardingEyebrowReady => 'Ready';

  @override
  String get onboardingStepRequired => 'Required';

  @override
  String get onboardingStepOptional => 'Optional';

  @override
  String get onboardingStepCloudOrLocal => 'Cloud or local';

  @override
  String get onboardingStepComputer => 'Computer';

  @override
  String get onboardingStepRoutines => 'Routines';

  @override
  String get onboardingComputerChoiceTitle => 'Where should\nit work?';

  @override
  String get onboardingComputerChoiceDescription =>
      'You can switch per session.';

  @override
  String get onboardingCloudComputerSubtitle => 'Private sandbox · always on';

  @override
  String get onboardingThisComputer => 'This computer';

  @override
  String get onboardingThisComputerSubtitle => 'Your files, apps and browser';

  @override
  String get onboardingSearchApps => 'Search apps…';

  @override
  String get onboardingRoutinesDescription => 'Results arrive in your chats.';

  @override
  String get onboardingRoutinesDescriptionPhone =>
      'Results arrive as notifications.';

  @override
  String get onboardingNotifications => 'Notifications';

  @override
  String get onboardingReadyTitle => 'You’re\nall set.';

  @override
  String get onboardingReadyDescription => 'Send your first message.';

  @override
  String get onboardingMessageNeoagent => 'Message NeoAgent';

  @override
  String get onboardingAskAnything => 'Ask anything…';

  @override
  String get onboardingOpenNeoagent => 'Open NeoAgent';

  @override
  String get onboardingStarterTrip => 'Plan a weekend trip';

  @override
  String get onboardingStarterLanding => 'Build a landing page';

  @override
  String onboardingQuickSteps(int count) {
    return '$count quick steps';
  }

  @override
  String get taskNeedsEmail => 'Connect email first';

  @override
  String get taskNeedsCalendar => 'Connect a calendar first';

  @override
  String get taskNeedsModel => 'Set up an AI model first';

  @override
  String get taskPromptDailyRecap =>
      'Recap my day: summarize the conversations, finished work and decisions from today, then list anything I should follow up on tomorrow. Keep it short and send it to me.';

  @override
  String get taskPromptInboxCheck =>
      'Check my email inbox for messages that arrived since the last check. Only message me about emails that are urgent or need a reply, with a one-line summary each. If nothing needs my attention, do not send anything.';

  @override
  String get taskPromptMorningBriefing =>
      'Prepare my morning briefing: today’s weather where I am, the events on my calendar, and the most important open items I know about. Send it as a short, scannable message.';

  @override
  String get taskPromptTomorrowPrep =>
      'Look at my calendar for tomorrow. For each meeting, tell me what it is about, who is involved and anything I should prepare. If tomorrow is empty, do not send anything.';

  @override
  String get taskPromptNewsDigest =>
      'Search the web for today’s most important news on the topics I care about (use what you remember about my interests). Send me a digest of up to five items with one sentence each and a link.';

  @override
  String get taskPromptWeeklyReview =>
      'Review my week: what got done, what slipped and what is still open. Suggest the three most important things to focus on next week.';

  @override
  String get whatsappSeparateAccountDescription =>
      'Link a phone number that belongs to the agent. Anyone you allow can chat with it, in direct chats and groups.';

  @override
  String get whatsappSelfChatDescription =>
      'Link your own number and talk to the agent in your “Message yourself” chat. Every other chat and group on this account is ignored.';

  @override
  String get aBaseUrlIsRequiredFor =>
      'A base URL is required for this endpoint.';

  @override
  String get aChangedEmailAddressIsConfirmed =>
      'A changed email address is confirmed before it is used.';

  @override
  String get aDecisionHigherUpTheChain =>
      'A decision higher up the chain wins.';

  @override
  String get aDeletedAccount => 'a deleted account';

  @override
  String get aFridayLookBackAtThe =>
      'A Friday look back at the week and a plan for the next.';

  @override
  String get aKeyThatAsksForA =>
      'A key that asks for a PIN or fingerprint also replaces your two-factor code.';

  @override
  String get aLanguageModelJudgedThisMessage =>
      'A language model judged this message because SystemOne is off.';

  @override
  String get aNeoagentSetupMetadataFileExceeded =>
      'A NeoAgent setup metadata file exceeded its safe size limit.';

  @override
  String get webUpdateReady => 'A new version is ready';

  @override
  String get webUpdateReadyDetail => 'Reload the page to start using it.';

  @override
  String get webUpdateLoading => 'Loading the new version…';

  @override
  String get aPrivateDesktopWithChromiumFiles =>
      'A private desktop with Chromium, files, a text editor, terminal and Python. Your work stays saved between sessions.';

  @override
  String get aPrivateLinuxComputerOrAn =>
      'A private Linux computer or an Android device.';

  @override
  String get aRequiredNeoagentSetupFileCould =>
      'A required NeoAgent setup file could not be downloaded.';

  @override
  String get aTeammateSendsYouAnInvite =>
      'A teammate sends you an invite link. Once you accept it, they ';

  @override
  String get aTeammateSentYouAnInvite =>
      'a teammate sent you an invite link, enter it here to join their team.';

  @override
  String get aTemporaryDownloadWillBeCleaned =>
      'A temporary download will be cleaned up later.';

  @override
  String get aValueIsStored => 'A value is stored.';

  @override
  String get access => 'Access';

  @override
  String get accessActivity => 'Access activity';

  @override
  String accessArg1(Object? arg1) {
    return 'Access: $arg1';
  }

  @override
  String get accessMode => 'Access mode';

  @override
  String get accessPermissions => 'Access permissions';

  @override
  String get accessToken => 'access token';

  @override
  String get accessToken2 => 'Access token';

  @override
  String get account => 'Account';

  @override
  String accountArg1(Object? arg1) {
    return 'Account #$arg1';
  }

  @override
  String get accountChangeAlerts => 'Account change alerts';

  @override
  String get accountEmail => 'Account email';

  @override
  String get accountEmailIsOffUntilThese =>
      'Account email is off until these are set: ';

  @override
  String get accountLanguageDescription =>
      'NeoAgent uses this language everywhere in the app. The first time you sign in, it follows this device. After that, the choice is saved on your account and used on every device.';

  @override
  String accountLanguageFailed(Object? error) {
    return 'Could not change the language: $error';
  }

  @override
  String get accountLanguageTitle => 'Language';

  @override
  String get accountNumber => 'Account number';

  @override
  String get accountSettings => 'Account settings';

  @override
  String get accounts => 'Accounts';

  @override
  String get accountsByTokensUsedAllTime =>
      'Accounts by tokens used, all time.';

  @override
  String get accountsCloudComputersChangesApplyAfter =>
      'accounts’ cloud computers. Changes apply after a server ';

  @override
  String get accountsOnThisServer => 'Accounts on this server';

  @override
  String get active => 'Active';

  @override
  String get activeSessions => 'Active sessions';

  @override
  String get activeToday => 'Active today';

  @override
  String get add => 'Add';

  @override
  String get addAProviderCredentialFirstIts =>
      'Add a provider credential first. Its models show up here once ';

  @override
  String get addAgent => 'Add Agent';

  @override
  String get addAnotherSignInMethodBefore =>
      'Add another sign-in method before removing this one.';

  @override
  String get addBinding => 'Add binding';

  @override
  String get addByNameOrId => 'Add by name or ID';

  @override
  String get addByNameOrIdInstead => 'Add by name or ID instead';

  @override
  String get addCredentialBinding => 'Add credential binding';

  @override
  String get addEntry => 'Add Entry';

  @override
  String get addKey => 'Add key';

  @override
  String get addMcpServer => 'Add MCP server';

  @override
  String get addMemory => 'Add Memory';

  @override
  String get memoryReview => 'Review';

  @override
  String get memoryReviewPrompt =>
      'Review all my memories and clean them up: archive duplicates, outdated facts and anything without lasting value. Then tell me briefly what you changed.';

  @override
  String get addMoreLengthOrAnotherCharacter =>
      'Add more length or another character type.';

  @override
  String get addPeopleOrGroups => 'Add people or groups';

  @override
  String get addSecurityKey => 'Add security key';

  @override
  String get addSomeoneOrAGroup => 'Add someone or a group';

  @override
  String get addTask => 'Add Routine';

  @override
  String get addTests => 'Add tests';

  @override
  String get addTestsForThePartsOf =>
      'Add tests for the parts of this project that have the least coverage, then run them.';

  @override
  String get addTheirOwnKeysInSettings => 'add their own keys in Settings.';

  @override
  String get addToPrompt => 'Add to prompt';

  @override
  String get added => 'Added';

  @override
  String addedArg1LastUsedArg2(Object? arg1, Object? arg2) {
    return 'Added $arg1 · Last used $arg2';
  }

  @override
  String get addressWithTheProvider => 'address with the provider.';

  @override
  String get adjustSpeakerVolumeReviewHardwareButton =>
      'Adjust speaker volume, review hardware button defaults, and manage this launcher session.';

  @override
  String get adjustTheSearchOrStatusFilter =>
      'Adjust the search or status filter to see more messaging channels.';

  @override
  String get adjustTheSpeakerVolumeHere => 'Adjust the speaker volume here.';

  @override
  String get admin => 'Admin';

  @override
  String adminArg1(Object? arg1) {
    return 'Admin › $arg1';
  }

  @override
  String get adminGrantsInviteLinksAndManagement =>
      'Admin grants, invite links and management changes show up here.';

  @override
  String get advancedManualScheduleForSpecialCases =>
      'Advanced manual schedule for special cases.';

  @override
  String get advancedMinuteHourDayMonthWeekday =>
      'Advanced: minute hour day month weekday.';

  @override
  String get againRightAway => 'again right away.';

  @override
  String get agent => 'Agent';

  @override
  String agentArg1(Object? arg1) {
    return 'Agent: $arg1';
  }

  @override
  String get agentCalls => 'Agent Calls';

  @override
  String get agentModeEditsTheWorkspaceSend =>
      'Agent mode edits the workspace · ⌘↵ send · ⌘N new session';

  @override
  String get agentPausesAndAsksYouBefore =>
      'Agent pauses and asks you before running.';

  @override
  String get agentProfile => 'Agent profile';

  @override
  String get agentVisibleName => 'Agent-visible name';

  @override
  String agentWantsToUseArg1Tap(Object? arg1) {
    return 'Agent wants to use $arg1. Tap to decide.';
  }

  @override
  String get agents => 'Agents';

  @override
  String get aiAnswerUnreadable => 'AI answer unreadable';

  @override
  String get aiProviderKeys => 'AI provider keys';

  @override
  String get aiUnavailable => 'AI unavailable';

  @override
  String get alertsAndOtherAccountEmailFrom =>
      'alerts and other account email from.';

  @override
  String get alertsWhenAMessagingConnectionNeeds =>
      'Alerts when a messaging connection needs user attention';

  @override
  String get all => 'All';

  @override
  String allAgentsArg1(Object? arg1) {
    return 'All agents ($arg1)';
  }

  @override
  String allArg1(Object? arg1) {
    return 'All $arg1';
  }

  @override
  String get allCloudComputerSlotsAreCurrently =>
      'All cloud-computer slots are currently in use. Try again in a moment.';

  @override
  String get allComputerSlotsAreBusy => 'All computer slots are busy';

  @override
  String get allTables => 'All tables';

  @override
  String get allTime => 'All time';

  @override
  String get allow => 'Allow';

  @override
  String get allowedRunsWithoutAsking => 'Allowed. Runs without asking.';

  @override
  String get allowAll => 'Allow all';

  @override
  String get allowInstallUnknownAppsForNeoagent =>
      'Allow \"Install unknown apps\" for NeoAgent, then retry the update.';

  @override
  String get allowOnce => 'Allow once';

  @override
  String get allowSender => 'Allow sender';

  @override
  String get allowSession => 'Allow session';

  @override
  String get allowTheAgentToStartAn =>
      'Allow the agent to start an in-app voice call with you.';

  @override
  String get allowedOrigins => 'Allowed origins';

  @override
  String get allowedPathPrefix => 'Allowed path prefix';

  @override
  String get allowsYouCanChangeThatPer =>
      'allows. You can change that per person later. Links never grant ';

  @override
  String get alreadyBelongsToAnExistingAccount =>
      'already belongs to an existing account';

  @override
  String get alreadyLinkedToAnotherAccount =>
      'already linked to another account';

  @override
  String get alreadyLinkedToAnotherNeoagentAccount =>
      'already linked to another neoagent account';

  @override
  String get alreadyUsed => 'already used';

  @override
  String get always => 'Always';

  @override
  String get alwaysAllow => 'Always allow';

  @override
  String get alwaysEngage => 'Always engage';

  @override
  String get alwaysJoins => 'Always joins';

  @override
  String get anApiKeyIsRequired => 'An API key is required.';

  @override
  String get anEveningSummaryOfWhatHappened =>
      'An evening summary of what happened and what to follow up on.';

  @override
  String get anHttpOrHttpsUrlIs => 'An http or https URL is required.';

  @override
  String get andAnalyticsTeamLinksLiveOn =>
      'and analytics. Team links live on the Team page.';

  @override
  String get andSExpiresAtDatetimeNow =>
      '  AND s.expires_at > datetime(\'\'now\'\')\n';

  @override
  String get androidApp => 'Android app';

  @override
  String get androidControl => 'Android Control';

  @override
  String get androidCouldNotStart => 'Android could not start';

  @override
  String get androidNotificationReceived => 'Android Notification Received';

  @override
  String get androidOnly => 'Android only';

  @override
  String get androidPackageInstallerCouldNotBe =>
      'Android package installer could not be opened.';

  @override
  String get androidScreenTapToTouchDrag =>
      'Android screen — tap to touch, drag to swipe';

  @override
  String get androidSdk => 'android sdk';

  @override
  String get answersMentionsOnIssuesAndPull =>
      'Answers @mentions on issues and pull requests';

  @override
  String get anyone => 'Anyone';

  @override
  String anyoneOnThisPlatformCanMessage(Object? arg1) {
    return 'Anyone on this platform can message $arg1';
  }

  @override
  String anyoneOnThisPlatformCanMessage2(Object? arg1, Object? arg2) {
    return 'Anyone on this platform can message $arg1 in $arg2.';
  }

  @override
  String anyoneWhoCanReachThisAccount(Object? arg1) {
    return 'Anyone who can reach this account can talk to $arg1.';
  }

  @override
  String get anyoneWithTheLinkCanJoin =>
      'Anyone with the link can join until it expires or you revoke it.';

  @override
  String get apiHttpsOrigin => 'API HTTPS origin';

  @override
  String get apiKey => 'API key';

  @override
  String get apiKey2 => 'api key';

  @override
  String get apiKey3 => 'API Key';

  @override
  String get apiKeyAnthropicClaudeOpenaiGpt =>
      'api key anthropic claude openai gpt xai grok google gemini minimax nvidia nim openrouter credentials';

  @override
  String get apiKeysAndEndpointsForAi =>
      'API keys and endpoints for AI, search and voice providers. They ';

  @override
  String get apiRequest => 'API request';

  @override
  String get apiYourOwnServerASelf =>
      'API -- your own server, a self-hosted model, or another ';

  @override
  String get appNameIsRequired => 'App name is required.';

  @override
  String get appUpdates => 'App Updates';

  @override
  String get appUpdatesAreNotConfiguredFor =>
      'App updates are not configured for this build.';

  @override
  String appliedArg1QueuedSteeringUpdatesTo(Object? arg1) {
    return 'Applied $arg1 queued steering updates to the current run.';
  }

  @override
  String appliedArg1SteeringUpdateS(Object? arg1) {
    return 'Applied $arg1 steering update(s).';
  }

  @override
  String get apply => 'Apply';

  @override
  String get applyBehaviorNotes => 'Apply behavior notes';

  @override
  String get applyCoreMemory => 'Apply core memory';

  @override
  String get approvalRequestsForSensitiveAgentTools =>
      'Approval requests for sensitive agent tools';

  @override
  String get approvalRequired => 'Approval required';

  @override
  String get approvalStaysInsideYourAuthenticatedMobile =>
      'Approval stays inside your authenticated mobile session, and each code expires automatically after a short window.';

  @override
  String get approveLogin => 'Approve login';

  @override
  String get approveQrLogin => 'Approve QR login';

  @override
  String get approveThisOnlyIfYouStarted =>
      'Approve this only if you started the login on that device just now.';

  @override
  String approvedLoginForArg1(Object? arg1) {
    return 'Approved login for $arg1.';
  }

  @override
  String get approvedOnly => 'Approved only';

  @override
  String approvedPairingForArg1(Object? arg1) {
    return 'Approved pairing for $arg1.';
  }

  @override
  String get approvedPeopleAndGroups => 'Approved people and groups';

  @override
  String get approvedPeopleOnly => 'Approved people only';

  @override
  String get archive => 'Archive';

  @override
  String get archiveAgent => 'Archive agent?';

  @override
  String archiveArg1(Object? arg1) {
    return 'Archive ($arg1)';
  }

  @override
  String archiveArg1Arg2(Object? arg1, Object? arg2) {
    return 'Archive $arg1 $arg2?';
  }

  @override
  String get archiveSelectedMemories => 'Archive selected memories?';

  @override
  String get areSharedByEveryAccountOn =>
      'are shared by every account on this server; accounts can still ';

  @override
  String arg1(Object? arg1) {
    return '=== $arg1 ===\n';
  }

  @override
  String arg11mInput(Object? arg1) {
    return '\$$arg1 / 1M input';
  }

  @override
  String arg12(Object? arg1) {
    return '$arg1 · ';
  }

  @override
  String arg13(Object? arg1) {
    return '\$ $arg1';
  }

  @override
  String arg1AccessNeeded(Object? arg1) {
    return '$arg1 access needed';
  }

  @override
  String arg1Accounts(Object? arg1) {
    return '$arg1 accounts';
  }

  @override
  String arg1Active(Object? arg1) {
    return '$arg1 active';
  }

  @override
  String arg1AddedEditItAnyTime(Object? arg1) {
    return '$arg1 added. Edit it any time to change the ';
  }

  @override
  String arg1AndItsRunHistoryWill(Object? arg1) {
    return '“$arg1” and its run history will be permanently deleted. Any active run will be stopped. Files in the workspace are not touched.';
  }

  @override
  String arg1ApprovalNeeded(Object? arg1) {
    return '$arg1 approval needed';
  }

  @override
  String arg1AppsActive(Object? arg1) {
    return '$arg1 apps active';
  }

  @override
  String arg1Arg2(Object? arg1, Object? arg2) {
    return '$arg1 ($arg2)';
  }

  @override
  String arg1Arg210(Object? arg1, Object? arg2) {
    return '$arg1 $arg2 * * *';
  }

  @override
  String arg1Arg215(Object? arg1, Object? arg2) {
    return '$arg1 $arg2 * * 1-5';
  }

  @override
  String arg1Arg22(Object? arg1, Object? arg2) {
    return '$arg1 · $arg2';
  }

  @override
  String arg1Arg23(Object? arg1, Object? arg2) {
    return '$arg1 $arg2';
  }

  @override
  String arg1Arg24(Object? arg1, Object? arg2) {
    return '$arg1: $arg2';
  }

  @override
  String arg1Arg25(Object? arg1, Object? arg2) {
    return '[$arg1] $arg2';
  }

  @override
  String arg1Arg26(Object? arg1, Object? arg2) {
    return '@$arg1 · $arg2';
  }

  @override
  String arg1Arg27(Object? arg1, Object? arg2) {
    return '$arg1. $arg2';
  }

  @override
  String arg1Arg28(Object? arg1, Object? arg2) {
    return '$arg1 $arg2 ';
  }

  @override
  String arg1Arg2ActiveTools(Object? arg1, Object? arg2) {
    return '$arg1 ($arg2 active tools)';
  }

  @override
  String arg1Arg2Arg310(Object? arg1, Object? arg2, Object? arg3) {
    return '### $arg1 ($arg2)\n$arg3';
  }

  @override
  String arg1Arg2Arg311(Object? arg1, Object? arg2, Object? arg3) {
    return '[$arg1][$arg2] $arg3';
  }

  @override
  String arg1Arg2Arg32(Object? arg1, Object? arg2, Object? arg3) {
    return '$arg1/$arg2 $arg3';
  }

  @override
  String arg1Arg2Arg33(Object? arg1, Object? arg2, Object? arg3) {
    return '[$arg1] [$arg2] $arg3';
  }

  @override
  String arg1Arg2Arg34(Object? arg1, Object? arg2, Object? arg3) {
    return '$arg1 $arg2 * * $arg3';
  }

  @override
  String arg1Arg2Arg35(Object? arg1, Object? arg2, Object? arg3) {
    return '$arg1 $arg2 $arg3 * *';
  }

  @override
  String arg1Arg2Arg36(Object? arg1, Object? arg2, Object? arg3) {
    return '$arg1 · $arg2 · $arg3';
  }

  @override
  String arg1Arg2Arg37(Object? arg1, Object? arg2, Object? arg3) {
    return '$arg1 $arg2 $arg3';
  }

  @override
  String arg1Arg2Arg39(Object? arg1, Object? arg2, Object? arg3) {
    return '$arg1 $arg2, $arg3';
  }

  @override
  String arg1Arg2Arg3Arg4(
    Object? arg1,
    Object? arg2,
    Object? arg3,
    Object? arg4,
  ) {
    return '$arg1/$arg2 $arg3:$arg4';
  }

  @override
  String arg1Arg2Arg3Arg42(
    Object? arg1,
    Object? arg2,
    Object? arg3,
    Object? arg4,
  ) {
    return '$arg1 $arg2 $arg3 $arg4';
  }

  @override
  String arg1Arg2Arg3Arg4Arg5(
    Object? arg1,
    Object? arg2,
    Object? arg3,
    Object? arg4,
    Object? arg5,
  ) {
    return '$arg1-$arg2-$arg3 $arg4:$arg5';
  }

  @override
  String arg1Arg2AtArg3(Object? arg1, Object? arg2, Object? arg3) {
    return '$arg1 $arg2 at $arg3';
  }

  @override
  String arg1Arg2Changed(Object? arg1, Object? arg2) {
    return '$arg1 $arg2 changed';
  }

  @override
  String arg1Arg2Chars(Object? arg1, Object? arg2) {
    return '$arg1 · $arg2 chars';
  }

  @override
  String arg1Arg2LocalUriArg3(Object? arg1, Object? arg2, Object? arg3) {
    return '- $arg1 ($arg2) [local uri: $arg3]';
  }

  @override
  String arg1Arg2MatchingArg3(Object? arg1, Object? arg2, Object? arg3) {
    return '$arg1 $arg2 matching “$arg3”';
  }

  @override
  String arg1Arg2NeoagentWorkspace(Object? arg1, Object? arg2) {
    return '$arg1${arg2}NeoAgent Workspace';
  }

  @override
  String arg1Arg2NewAccounts(Object? arg1, Object? arg2) {
    return '$arg1\n$arg2 new accounts';
  }

  @override
  String arg1Arg2Runs(Object? arg1, Object? arg2) {
    return '$arg1\n$arg2 runs · ';
  }

  @override
  String arg1Arg2S(Object? arg1, Object? arg2) {
    return '$arg1 (${arg2}s)';
  }

  @override
  String arg1Arg2Samples(Object? arg1, Object? arg2) {
    return '$arg1 · $arg2 samples';
  }

  @override
  String arg1Arg2SteeringQueued(Object? arg1, Object? arg2) {
    return '$arg1 · $arg2 steering queued';
  }

  @override
  String arg1Arg2Tokens(Object? arg1, Object? arg2) {
    return '$arg1\n$arg2 tokens';
  }

  @override
  String arg1Arg2Tokens3(Object? arg1, Object? arg2) {
    return '$arg1 / $arg2 tokens';
  }

  @override
  String arg1AtArg2(Object? arg1, Object? arg2) {
    return '$arg1 at $arg2';
  }

  @override
  String arg1B(Object? arg1) {
    return '$arg1 B';
  }

  @override
  String arg1BecameAnAdminArg2(Object? arg1, Object? arg2) {
    return '$arg1 became an admin ($arg2)';
  }

  @override
  String arg1Bytes(Object? arg1) {
    return '$arg1 bytes';
  }

  @override
  String arg1Channel(Object? arg1) {
    return '$arg1 channel';
  }

  @override
  String arg1Chars(Object? arg1) {
    return '$arg1 chars';
  }

  @override
  String arg1Cleared(Object? arg1) {
    return '$arg1 cleared.';
  }

  @override
  String arg1Configured(Object? arg1) {
    return '$arg1 configured';
  }

  @override
  String arg1ConnectedChooseRepositoriesAndPeople(Object? arg1) {
    return '$arg1 connected. Choose repositories and people under Who can message.';
  }

  @override
  String arg1CoreEntries(Object? arg1) {
    return '$arg1 core entries.';
  }

  @override
  String arg1CreatedAnInviteLink(Object? arg1) {
    return '$arg1 created an invite link';
  }

  @override
  String arg1Desktop(Object? arg1) {
    return '$arg1 desktop';
  }

  @override
  String arg1Events(Object? arg1) {
    return '$arg1 events';
  }

  @override
  String arg1Failed(Object? arg1) {
    return ' · $arg1 failed';
  }

  @override
  String arg1Failed2(Object? arg1) {
    return '$arg1 failed';
  }

  @override
  String arg1Failing(Object? arg1) {
    return '$arg1 failing';
  }

  @override
  String arg1ForArg2(Object? arg1, Object? arg2) {
    return '$arg1 for $arg2';
  }

  @override
  String arg1Gb(Object? arg1) {
    return '$arg1 GB';
  }

  @override
  String arg1GroupsTaggedOnly(Object? arg1) {
    return '$arg1 groups tagged-only';
  }

  @override
  String arg1HAgo(Object? arg1) {
    return '${arg1}h ago';
  }

  @override
  String arg1HArg2M(Object? arg1, Object? arg2) {
    return '${arg1}h ${arg2}m';
  }

  @override
  String arg1HArg2Min(Object? arg1, Object? arg2) {
    return '$arg1 h $arg2 min';
  }

  @override
  String arg1Helpers(Object? arg1) {
    return '$arg1 helpers';
  }

  @override
  String arg1HitRatio(Object? arg1) {
    return '($arg1 hit ratio)';
  }

  @override
  String arg1IsAnAdminSoThe(Object? arg1) {
    return '@$arg1 is an admin, so the account can’t be deleted ';
  }

  @override
  String arg1IsBlockedOnArg2Update(Object? arg1, Object? arg2) {
    return '$arg1 is blocked on $arg2. Update the access list to allow replies.';
  }

  @override
  String arg1IsConnectedAndResponding(Object? arg1) {
    return '$arg1 is connected and responding.';
  }

  @override
  String arg1IsNoLongerAnAdmin(Object? arg1, Object? arg2) {
    return '$arg1 is no longer an admin ($arg2)';
  }

  @override
  String arg1IsNotAvailableOnArg2(Object? arg1, Object? arg2) {
    return '$arg1 is not available on $arg2 (missing runtime permission or dependency).';
  }

  @override
  String arg1JoinedUnderArg2(Object? arg1, Object? arg2) {
    return '$arg1 joined under $arg2';
  }

  @override
  String arg1JudgedByLlm(Object? arg1) {
    return '$arg1 judged by LLM';
  }

  @override
  String arg1Kb(Object? arg1) {
    return '$arg1 KB';
  }

  @override
  String arg1KeyArg2Configured(Object? arg1, Object? arg2) {
    return '$arg1 key$arg2 configured';
  }

  @override
  String arg1KeyRemoved(Object? arg1) {
    return '$arg1 key removed.';
  }

  @override
  String arg1Left(Object? arg1) {
    return '$arg1 left';
  }

  @override
  String arg1LeftArg2(Object? arg1, Object? arg2) {
    return '$arg1 left $arg2';
  }

  @override
  String arg1Linked(Object? arg1) {
    return '$arg1 linked';
  }

  @override
  String arg1MAgo(Object? arg1) {
    return '${arg1}m ago';
  }

  @override
  String arg1MArg2S(Object? arg1, Object? arg2) {
    return '${arg1}m ${arg2}s';
  }

  @override
  String arg1MakeSureItIsRunning(Object? arg1) {
    return '$arg1. Make sure it is running, then try again.';
  }

  @override
  String arg1ManagesThisAccount(Object? arg1) {
    return '$arg1 manages this account';
  }

  @override
  String arg1Mb(Object? arg1) {
    return '$arg1 MB';
  }

  @override
  String arg1Min(Object? arg1) {
    return '$arg1 min';
  }

  @override
  String arg1MinArg2Sec(Object? arg1, Object? arg2) {
    return '$arg1 min $arg2 sec';
  }

  @override
  String arg1ModelsReady(Object? arg1) {
    return '$arg1 models ready';
  }

  @override
  String arg1More(Object? arg1) {
    return '+$arg1 more';
  }

  @override
  String arg1MoreStepsInRunHistory(Object? arg1) {
    return '$arg1 more steps in run history';
  }

  @override
  String arg1MovedFromArg2(Object? arg1, Object? arg2) {
    return '$arg1 moved from $arg2 ';
  }

  @override
  String arg1Ms(Object? arg1) {
    return '$arg1 ms';
  }

  @override
  String arg1MustBeAFiniteNumber(Object? arg1) {
    return '$arg1 must be a finite number.';
  }

  @override
  String arg1MustBeAnHttpOr(Object? arg1) {
    return '$arg1 must be an http:// or https:// address.';
  }

  @override
  String arg1NeedsAttention(Object? arg1) {
    return '$arg1 needs attention';
  }

  @override
  String arg1NeoagentWorkspace(Object? arg1) {
    return '$arg1/NeoAgent Workspace';
  }

  @override
  String arg1NewAccountsInTheLast(Object? arg1, Object? arg2) {
    return '$arg1 new accounts in the last $arg2.';
  }

  @override
  String arg1NewMessagesSteerThisRun(Object? arg1) {
    return '$arg1 · new messages steer this run';
  }

  @override
  String arg1NewRuns(Object? arg1) {
    return '$arg1 new runs';
  }

  @override
  String arg1NowManagesThisAccount(Object? arg1) {
    return '$arg1 now manages this account.';
  }

  @override
  String arg1Of4PermissionsAllowedFiles(Object? arg1) {
    return '$arg1 of 4 permissions allowed. Files are limited to your NeoAgent Workspace folder.';
  }

  @override
  String arg1OfArg2Enabled(Object? arg1, Object? arg2) {
    return '$arg1 of $arg2 enabled';
  }

  @override
  String arg1OfArg2GroupsJoinOrdinary(Object? arg1, Object? arg2) {
    return '$arg1 of $arg2 groups join ordinary chat';
  }

  @override
  String arg1OfArg2Models(Object? arg1, Object? arg2) {
    return '$arg1 of $arg2 models';
  }

  @override
  String arg1OfArg2ModelsReady(Object? arg1, Object? arg2) {
    return '$arg1 of $arg2 models ready';
  }

  @override
  String arg1OfArg2Set(Object? arg1, Object? arg2) {
    return '$arg1 of $arg2 set';
  }

  @override
  String arg1OfArg2ToolsAllowed(Object? arg1, Object? arg2) {
    return '$arg1 of $arg2 tools allowed';
  }

  @override
  String arg1Ok(Object? arg1) {
    return '$arg1: OK';
  }

  @override
  String arg1OnDayArg2AtArg3(Object? arg1, Object? arg2, Object? arg3) {
    return '$arg1 on day $arg2 at $arg3';
  }

  @override
  String arg1OnlyRepliesToThePeople(Object? arg1) {
    return '$arg1 only replies to the people you add below.';
  }

  @override
  String arg1OnlyRepliesWhenTagged(Object? arg1) {
    return '$arg1 only replies when tagged';
  }

  @override
  String arg1OnlyTalksToPeopleAnd(Object? arg1) {
    return '$arg1 only talks to people and groups you approve';
  }

  @override
  String arg1PeopleOrGroupsAdded(Object? arg1) {
    return '$arg1 people or groups added';
  }

  @override
  String arg1Planning(Object? arg1) {
    return '$arg1 planning';
  }

  @override
  String arg1Providers(Object? arg1) {
    return '$arg1 providers';
  }

  @override
  String arg1Ready(Object? arg1) {
    return '$arg1 ready';
  }

  @override
  String arg1Records(Object? arg1) {
    return '$arg1 records';
  }

  @override
  String arg1RedirectUri(Object? arg1) {
    return '$arg1 redirect URI';
  }

  @override
  String arg1Registered(Object? arg1) {
    return '$arg1 registered';
  }

  @override
  String arg1Replied(Object? arg1) {
    return '$arg1 replied';
  }

  @override
  String arg1RevokedAnInviteLink(Object? arg1) {
    return '$arg1 revoked an invite link';
  }

  @override
  String arg1Runs(Object? arg1) {
    return '$arg1 runs';
  }

  @override
  String arg1RunsArg2(Object? arg1, Object? arg2) {
    return '$arg1 runs · $arg2';
  }

  @override
  String arg1RunsInTheLastArg2(Object? arg1, Object? arg2) {
    return '$arg1 runs in the last $arg2.';
  }

  @override
  String arg1Saved(Object? arg1) {
    return '$arg1 saved.';
  }

  @override
  String arg1Sec(Object? arg1) {
    return '$arg1 sec';
  }

  @override
  String arg1Selected(Object? arg1) {
    return '$arg1 selected';
  }

  @override
  String arg1Shown(Object? arg1) {
    return '$arg1 shown';
  }

  @override
  String arg1StayedQuiet(Object? arg1) {
    return '$arg1 stayed quiet';
  }

  @override
  String arg1SteeringArg2Queued(Object? arg1, Object? arg2) {
    return '$arg1 steering $arg2 queued';
  }

  @override
  String arg1StepArg2TapANode(Object? arg1, Object? arg2) {
    return '$arg1 step$arg2 · tap a node to inspect';
  }

  @override
  String arg1Steps(Object? arg1) {
    return '$arg1 steps';
  }

  @override
  String arg1StoppedManagingArg2(Object? arg1, Object? arg2) {
    return '$arg1 stopped managing $arg2';
  }

  @override
  String arg1Tokens(Object? arg1) {
    return '$arg1 tokens';
  }

  @override
  String arg1TokensInTheLastArg2(Object? arg1, Object? arg2) {
    return '$arg1 tokens in the last $arg2.';
  }

  @override
  String arg1Tools(Object? arg1) {
    return '$arg1 tools';
  }

  @override
  String arg1UnavailableSavedOverride(Object? arg1) {
    return '$arg1 (unavailable saved override)';
  }

  @override
  String arg1UsedArg2Remaining(Object? arg1, Object? arg2) {
    return '$arg1% used · $arg2 remaining';
  }

  @override
  String arg1WantsToTalkWithYou(Object? arg1) {
    return '$arg1 wants to talk with you.';
  }

  @override
  String arg1Web(Object? arg1) {
    return '$arg1 web';
  }

  @override
  String arg1WillBeRemovedPermanently(Object? arg1) {
    return '\"$arg1\" will be removed permanently.';
  }

  @override
  String arg1WillManageThisAccount(Object? arg1) {
    return '$arg1 will manage this account';
  }

  @override
  String arg1WillNotReplyOnThis(Object? arg1) {
    return '$arg1 will not reply on this platform';
  }

  @override
  String arg1WillNotReplyToArg2(Object? arg1, Object? arg2) {
    return '$arg1 will not reply to $arg2.';
  }

  @override
  String get artifactStorageByUser => 'Artifact storage by user';

  @override
  String get askAQuestionOrStartA => 'Ask a question or start a task...';

  @override
  String get askBeforeClosingToBackground => 'Ask before closing to background';

  @override
  String get askMe => 'Ask me';

  @override
  String get assignedAgent => 'Assigned agent';

  @override
  String get assignedAgent2 => 'Assigned Agent';

  @override
  String assignedAgentArg1(Object? arg1) {
    return 'Assigned agent: $arg1';
  }

  @override
  String get assigneeOptional => 'Assignee (optional)';

  @override
  String get assistant => 'Assistant';

  @override
  String get assistantKey131 => 'Assistant key 131';

  @override
  String get atLeast1 => 'At least 1.';

  @override
  String get attachFiles => 'Attach files';

  @override
  String attentionArg1(Object? arg1) {
    return 'Attention $arg1';
  }

  @override
  String get auditLogAdminGrantRevokeInvite =>
      'audit log admin grant revoke invite team history';

  @override
  String get authMethod => 'Auth Method';

  @override
  String get authServerUrl => 'Auth Server URL';

  @override
  String get authentication => 'Authentication';

  @override
  String get authenticationFailed => 'Authentication failed.';

  @override
  String get authenticationIsStillPendingFinishThe =>
      'Authentication is still pending. Finish the browser flow and try again.';

  @override
  String get authenticationIsStillPendingFinishThe2 =>
      'Authentication is still pending. Finish the browser flow and refresh.';

  @override
  String get authenticationTimedOut => 'Authentication timed out.';

  @override
  String get authenticationWasCanceledBeforeCompletion =>
      'Authentication was canceled before completion.';

  @override
  String get authenticatorApp => 'Authenticator app';

  @override
  String get authenticatorCode => 'Authenticator code';

  @override
  String get authorOptional => 'Author (optional)';

  @override
  String get autoFirstProviderWithAnApi =>
      'Auto (first provider with an API key)';

  @override
  String get autoRoutesToTheBestAvailable =>
      'Auto-routes to the best available model';

  @override
  String get automaticFast => 'Automatic (fast)';

  @override
  String get automaticReadsTheRoomAndNormally =>
      'Automatic reads the room and normally holds back. Mention-only makes no decision call until directly addressed.';

  @override
  String get automaticReserved => 'Automatic, reserved';

  @override
  String get automaticRollbackNeedsARetryFrom =>
      'Automatic rollback needs a retry from the setup screen.';

  @override
  String get automaticSelectsAFastModelThrough =>
      'Automatic selects a fast model through the normal model catalog.';

  @override
  String get automation => 'Automation';

  @override
  String get available => 'Available';

  @override
  String availableAgainInArg1(Object? arg1) {
    return 'Available again in $arg1';
  }

  @override
  String get availableAgainShortly => 'Available again shortly';

  @override
  String get availableInTheDesktopAppFor =>
      'Available in the desktop app for macOS, Windows and Linux';

  @override
  String get availableToTheAgent => 'Available to the agent';

  @override
  String get averageAllTime => 'Average, all time';

  @override
  String get avgImp => 'Avg imp.';

  @override
  String avgRunArg1Tokens(Object? arg1) {
    return 'Avg/run: $arg1 tokens';
  }

  @override
  String get avoidRepeatedCharactersAndObviousSequences =>
      'Avoid repeated characters and obvious sequences.';

  @override
  String get awaitingScan => 'Awaiting scan';

  @override
  String get back => 'Back';

  @override
  String backgroundTaskCount(Object? count) {
    return '$count in the background';
  }

  @override
  String get backgroundTasks => 'Background tasks';

  @override
  String get backOn => 'back on.';

  @override
  String get backToChat => 'Back to chat';

  @override
  String get backToFolder => 'Back to folder';

  @override
  String get backToSignIn => 'Back to sign in';

  @override
  String get backendChannel => 'Backend channel';

  @override
  String get backendOnThisComputer => 'Backend on this computer';

  @override
  String get backendSync => 'Backend sync';

  @override
  String get backgroundLocationNeeded => 'Background Location Needed';

  @override
  String get backgroundSyncStaysScheduledOnAndroid =>
      'Background sync stays scheduled on Android';

  @override
  String get badState => 'Bad state: ';

  @override
  String get baseImageAndSizeOfThe =>
      'Base image and size of the QEMU virtual machines that run ';

  @override
  String get baseUrlOptional => 'Base URL (optional)';

  @override
  String get baseUrlTokenLocal => 'base url token local';

  @override
  String get basicAuthentication => 'Basic authentication';

  @override
  String get behaviorModules => 'Behavior Modules';

  @override
  String get behaviorNotes => 'behavior notes';

  @override
  String get beta => 'Beta';

  @override
  String get bitwardenCredentialBroker => 'Bitwarden credential broker';

  @override
  String get bitwardenItem => 'Bitwarden item';

  @override
  String get bitwardenServer => 'Bitwarden server';

  @override
  String get blankUsesCommon => 'Blank uses \"common\"';

  @override
  String get blankUsesTheDefaultCallback => 'Blank uses the default callback';

  @override
  String get blankValuesUseTheProviderDefaults =>
      'Blank values use the provider defaults.';

  @override
  String get block => 'Block';

  @override
  String blockedIncomingMessageFromArg1(Object? arg1) {
    return 'Blocked incoming message from $arg1.';
  }

  @override
  String get bluebubblesCompatibleBridge => 'BlueBubbles-compatible bridge';

  @override
  String get bluebubblesServerUrl => 'BlueBubbles server URL';

  @override
  String get botToken => 'Bot token';

  @override
  String get botTokenAndApprovedChats => 'Bot token and approved chats';

  @override
  String get botTokenAndServerChannelAccess =>
      'Bot token and server/channel access';

  @override
  String get botTokenEventsApiAndChannel =>
      'Bot token, Events API, and channel access';

  @override
  String get botUserId => 'Bot user ID';

  @override
  String get botUsername => 'Bot username';

  @override
  String get brandName => 'Brand name';

  @override
  String get braveSearch => 'Brave Search';

  @override
  String get bridgeAnyProviderThatCanPost =>
      'Bridge any provider that can post and receive webhook payloads.';

  @override
  String get bringYourOwnKey => 'bring your own key';

  @override
  String get bringYourOwnKey2 => 'Bring your own key';

  @override
  String get browserLinuxDesktopFilesTerminalAnd =>
      'Browser, Linux desktop, files, terminal, and Python share one persistent cloud computer.';

  @override
  String get browserLogin => 'Browser login';

  @override
  String get browserScripting => 'Browser Scripting';

  @override
  String get call => 'Call';

  @override
  String get callAgent => 'Call agent';

  @override
  String get callUser => 'Call User';

  @override
  String get calledByName => 'Called by name';

  @override
  String get cancel => 'Cancel';

  @override
  String get cancelTask => 'Cancel task';

  @override
  String get cannotPreview => 'Cannot preview';

  @override
  String get cannotRunYet => 'cannot run yet.';

  @override
  String get capturedThePage => 'Captured the page';

  @override
  String get category => 'Category';

  @override
  String chainArg1(Object? arg1) {
    return 'Chain: $arg1. ';
  }

  @override
  String get changeSetupMode => 'Change setup mode';

  @override
  String get channel => 'Channel';

  @override
  String get channelAccessToken => 'Channel access token';

  @override
  String get channelScopedSocialMemory => 'Channel-scoped social memory';

  @override
  String get channels => 'Channels';

  @override
  String get chat => 'Chat';

  @override
  String get chatId => 'Chat ID';

  @override
  String get chatMode => 'Chat mode';

  @override
  String get chatModel => 'Chat Model';

  @override
  String get checkForMessagesEveryMs => 'Check for messages every (ms)';

  @override
  String get checkForNewMessagesAutomatically =>
      'Check for new messages automatically';

  @override
  String get checkNow => 'Check now';

  @override
  String get checkYourEmailToConfirmYour =>
      'Check your email to confirm your NeoAgent account before signing in.';

  @override
  String get chooseACategoryOrSearchAcross =>
      'Choose a category or search across all settings.';

  @override
  String get chooseAPerson => 'Choose a person';

  @override
  String get chooseAProjectFolder => 'Choose a project folder';

  @override
  String get chooseDefaultsForChatAgentsFallback =>
      'Choose defaults for chat, agents, fallback behavior, and smart routing.';

  @override
  String get chooseGroups => 'Choose groups';

  @override
  String get chooseHowMuchYouWantTo =>
      'Choose how much you want to configure now. Both options can be changed later.';

  @override
  String get chooseHowThisTaskShouldStart =>
      'Choose how this routine should start. Manual runs only on Run Now. Schedule is time-based. Integration triggers fire from connected official apps.';

  @override
  String get chooseOneToGetStartedNow =>
      'Choose one to get started now. You can add more later.';

  @override
  String get chooseTheLiveModelAndVoice =>
      'Choose the live model and voice in Settings.';

  @override
  String get chooseTheirGroup => 'Choose their group';

  @override
  String chooseWhereThisPersonShouldBe(Object? arg1) {
    return 'Choose where this person should be allowed to talk to $arg1. You can change this later under Who can message.';
  }

  @override
  String chooseWhichGroupsArg1ShouldJoin(Object? arg1) {
    return 'Choose which groups $arg1 should join even when nobody tags it. This platform may not tell tags apart from regular messages.';
  }

  @override
  String get chooseWhichModelsEveryAccountOn =>
      'Choose which models every account on this server can pick and ';

  @override
  String chooseWhoArg1TalksToAnd(Object? arg1) {
    return 'Choose who $arg1 talks to, and when it joins group chats.';
  }

  @override
  String chooseWhoCanReachArg1Then(Object? arg1) {
    return 'Choose who can reach $arg1, then save your changes.';
  }

  @override
  String get chooseWhoMayMessageTheAgent =>
      'Choose who may message the agent with \"Who can message\" on the WhatsApp card.';

  @override
  String get chooseYourDefaultModel => 'Choose your\ndefault model.';

  @override
  String get chromiumFilesTheTextEditorAnd =>
      'Chromium, files, the text editor and terminal are all available from the Linux desktop.';

  @override
  String get claudeCode => 'Claude Code';

  @override
  String get clear => 'Clear';

  @override
  String get clearAll => 'Clear all';

  @override
  String clearArg1(Object? arg1) {
    return 'Clear $arg1?';
  }

  @override
  String get clearFilter => 'Clear filter';

  @override
  String get clearFilters => 'Clear filters';

  @override
  String get clearSearch => 'Clear search';

  @override
  String get clearView => 'Clear view';

  @override
  String get cliSession => 'CLI session';

  @override
  String get clickIsNotSupportedOnThis =>
      'click is not supported on this platform.';

  @override
  String get clickOnceToBeginCapturing => 'Click once to begin capturing';

  @override
  String get clickTypeAndInteractWithDesktop =>
      'Click, type, and interact with desktop apps.';

  @override
  String clickedAtArg1Arg2(Object? arg1, Object? arg2) {
    return 'Clicked at ($arg1, $arg2)';
  }

  @override
  String get clickedInTheBrowser => 'Clicked in the browser';

  @override
  String get clientId => 'Client ID';

  @override
  String get clientSecret => 'Client secret';

  @override
  String get close => 'Close';

  @override
  String get closeJ => 'Close (⌘J)';

  @override
  String get closeTeachMode => 'Close Teach Mode';

  @override
  String get closingTheWindowCanEitherKeep =>
      'Closing the window can either keep NeoAgent running in the background with tray access, or fully quit the desktop runtime.';

  @override
  String get cloudAndSelfHostedInstancesAre =>
      'Cloud and self-hosted instances are supported. Local and private-network URLs work when NeoAgent can reach them.';

  @override
  String get cloudComputer => 'Cloud computer';

  @override
  String cloudComputerArg1(Object? arg1) {
    return 'Cloud computer · $arg1';
  }

  @override
  String get cloudComputerSettingsSavedRestartThe =>
      'Cloud computer settings saved. Restart the server to apply them.';

  @override
  String get cloudComputerVm => 'Cloud computer (VM)';

  @override
  String get cloudComputers => 'Cloud computers';

  @override
  String get codeHosting => 'Code Hosting';

  @override
  String get commaSeparatedChannelNamesWithoutThe =>
      'Comma-separated channel names, without the #.';

  @override
  String get commaSeparatedForExampleGeneralHelp =>
      'Comma-separated, for example #general, #help';

  @override
  String get commaSeparatedTheIssueMustHave =>
      'Comma separated. The issue must have all of them.';

  @override
  String commandFailedArg1Arg2(Object? arg1, Object? arg2) {
    return 'Command failed ($arg1): $arg2';
  }

  @override
  String get commandIsRequired => 'Command is required.';

  @override
  String get commandOutputAccumulatorIsNotActive =>
      'Command output accumulator is not active.';

  @override
  String commandOutputUploadFailedArg1Arg2(Object? arg1, Object? arg2) {
    return 'Command output upload failed ($arg1): $arg2';
  }

  @override
  String get commandOutputUploadOmittedArtifactMetadata =>
      'Command output upload omitted artifact metadata.';

  @override
  String get commandOutputWasAlreadyFinalized =>
      'Command output was already finalized.';

  @override
  String get commandVXdotoolDevNull2 => 'command -v xdotool >/dev/null 2>&1';

  @override
  String get commandsApps => 'Commands & apps';

  @override
  String get commandsRunInTheSamePersistent =>
      'Commands run in the same persistent computer used by the visible desktop.';

  @override
  String get communityChatops => 'Community & ChatOps';

  @override
  String get completeSetup => 'Complete Setup';

  @override
  String get completeTheWorkflowOnTheDesktop =>
      'Complete the workflow on the desktop.';

  @override
  String get completed => 'Completed';

  @override
  String get completelyBlockedTheAgentCannotUse =>
      'Completely blocked — the agent cannot use this category.';

  @override
  String get computerShell => 'Computer shell';

  @override
  String get computerUsedByThisSession => 'Computer used by this session';

  @override
  String get computerWorkspace => 'Computer workspace';

  @override
  String get configurablePersonalWebhookBridge =>
      'Configurable personal webhook bridge';

  @override
  String get configurableRelayOrWebhookBridge =>
      'Configurable relay or webhook bridge';

  @override
  String get configurableTalkWebhookBridge =>
      'Configurable Talk webhook bridge';

  @override
  String get configurableWebInboxBridge => 'Configurable web inbox bridge';

  @override
  String get configurableWebhookBridge => 'Configurable webhook bridge';

  @override
  String get configurableWebhooks => 'Configurable Webhooks';

  @override
  String get configurationOrInTheEnvFile =>
      'Configuration or in the .env file.';

  @override
  String get configure => 'Configure';

  @override
  String get configureWorkspaceBehaviorAndModelDefaults =>
      'Configure workspace behavior and model defaults.';

  @override
  String configuredArg1(Object? arg1) {
    return 'Configured $arg1';
  }

  @override
  String get confirmEmailChanges => 'Confirm email changes';

  @override
  String get confirmNewSignUps => 'Confirm new sign-ups';

  @override
  String get confirmPassword => 'Confirm password';

  @override
  String get confirmPassword2 => 'Confirm Password';

  @override
  String get confirmYourEmailBeforeSigningIn =>
      'Confirm your email before signing in. Check the service email message from NeoAgent.';

  @override
  String get connect => 'Connect';

  @override
  String get connectAMessagingPlatform => 'Connect a\nmessaging platform.';

  @override
  String get connectAPublicHttpsHomeAssistant =>
      'Connect a public HTTPS Home Assistant endpoint with a Long-Lived Access Token. Local, loopback, and private network addresses are blocked by the server.';

  @override
  String get connectAccount => 'Connect Account';

  @override
  String connectArg1(Object? arg1) {
    return 'Connect $arg1';
  }

  @override
  String get connectAsManyAccountsAsYou =>
      'Connect as many accounts as you want. Each app can use a different account.';

  @override
  String connectChannelsChooseWhoArg1Talks(Object? arg1) {
    return 'Connect channels, choose who $arg1 talks to, and watch recent activity.';
  }

  @override
  String get connectInstance => 'Connect Instance';

  @override
  String get connectThisIntegrationFirstToPick =>
      'Connect this integration first to pick an account.';

  @override
  String get connectToThisServer => 'Connect to this server';

  @override
  String get connectWhatsapp => 'Connect WhatsApp';

  @override
  String get connectYourNextcloudInstanceIncludingSelf =>
      'Connect your Nextcloud instance, including self-hosted servers. NeoAgent opens Nextcloud\'\'s own login page so you can sign in with password, SSO, or 2FA.';

  @override
  String get connectYourSelfHostedNeorecallServer =>
      'Connect your self-hosted NeoRecall server. NeoAgent receives read-only access to local search, memories, and transcript evidence after you approve the OAuth screen.';

  @override
  String get connected => 'Connected';

  @override
  String get connectedAccount => 'Connected Account';

  @override
  String connectedArg1(Object? arg1) {
    return 'Connected $arg1';
  }

  @override
  String get connectedInstance => 'Connected Instance';

  @override
  String get connectedNeorecallUser => 'Connected NeoRecall User';

  @override
  String get connectedNextcloudUser => 'Connected Nextcloud User';

  @override
  String get connectedServer => 'Connected server';

  @override
  String get connectingToTheLiveVoiceModel =>
      'Connecting to the live voice model...';

  @override
  String connectionArg1(Object? arg1) {
    return 'Connection #$arg1';
  }

  @override
  String get connectionId => 'Connection ID';

  @override
  String get connectionLooksGood => 'Connection looks good.';

  @override
  String get connectionMethod => 'Connection Method';

  @override
  String get containsTextOptional => 'Contains Text (optional)';

  @override
  String get content => 'Content';

  @override
  String get contentSecurityPolicy => 'content security policy';

  @override
  String get continue2 => 'Continue';

  @override
  String get continueFullSetup => 'Continue full setup';

  @override
  String get continueRun => 'Continue run';

  @override
  String get continueToSetup => 'Continue to setup';

  @override
  String get controlSurface => 'CONTROL SURFACE';

  @override
  String controlsAccessToArg1Tools(Object? arg1) {
    return 'Controls access to $arg1 tools.';
  }

  @override
  String get conversation => 'Conversation';

  @override
  String get conversationIdUsedWhenThisAgent =>
      'Conversation ID used when this agent starts a chat.';

  @override
  String get cookieSetup => 'Cookie setup';

  @override
  String get cookiesNotConfigured => 'Cookies not configured';

  @override
  String get copiedAsCsv => 'Copied as CSV';

  @override
  String get copiedDebugInfo => 'Copied debug info';

  @override
  String get copiedExportForTheLast5 => 'Copied export for the last 5 messages';

  @override
  String get copiedFullPrompt => 'Copied full prompt';

  @override
  String get copiedLogs => 'Copied logs';

  @override
  String get copiedRunId => 'Copied run ID';

  @override
  String get copy => 'Copy';

  @override
  String get copyAll => 'Copy all';

  @override
  String get copyCodes => 'Copy codes';

  @override
  String get copyCsv => 'Copy CSV';

  @override
  String get copyDebugInfo => 'Copy debug info';

  @override
  String get copyLink => 'Copy link';

  @override
  String get copyLogs => 'Copy logs';

  @override
  String get copyPrompt => 'Copy Prompt';

  @override
  String get copyResponse => 'Copy response';

  @override
  String get copyRunId => 'Copy run ID';

  @override
  String get copyWebhookUrl => 'Copy webhook URL';

  @override
  String get core => 'Core';

  @override
  String get coreMemory => 'core memory';

  @override
  String get coreServicesThisServerDependsOn =>
      'Core services this server depends on.';

  @override
  String get corsDomainHttpsPublicUrlOrigins =>
      'cors domain https public url origins';

  @override
  String get couldHelp => 'Could help';

  @override
  String get couldNotApproveQrLogin => 'Could not approve QR login.';

  @override
  String get couldNotApproveQrPairing => 'Could not approve QR pairing.';

  @override
  String get couldNotConnect => 'Could not connect.';

  @override
  String get couldNotCreateBinding => 'Could not create binding.';

  @override
  String get couldNotDisconnectBitwarden => 'Could not disconnect Bitwarden.';

  @override
  String get couldNotDisconnectHomeAssistant =>
      'Could not disconnect Home Assistant.';

  @override
  String get couldNotDisconnectNeorecall => 'Could not disconnect NeoRecall.';

  @override
  String get neocloudSetup => 'NeoCloud Setup';

  @override
  String get connectYourNeocloudServer =>
      'Connect your NeoCloud server. On NeoCloud\'s sign-in page you choose what NeoAgent may do with your files and whether it may send documents for signature.';

  @override
  String get useANeocloudUrlTheNeoagent =>
      'Use a NeoCloud URL the NeoAgent server can reach. NeoAgent\'\'s PUBLIC_URL must also be reachable from this browser for the OAuth callback.';

  @override
  String get connectedNeocloudUser => 'Connected NeoCloud User';

  @override
  String get neocloudServerUrl => 'NeoCloud Server URL';

  @override
  String get neocloudServerUrlIsRequired => 'NeoCloud server URL is required.';

  @override
  String get couldNotSaveNeocloudSetup => 'Could not save NeoCloud setup.';

  @override
  String get disconnectNeocloud => 'Disconnect NeoCloud?';

  @override
  String get thisRemovesTheNeocloudServerUrl =>
      'This removes the NeoCloud server URL and all connected NeoCloud accounts for this agent.';

  @override
  String get couldNotDisconnectNeocloud => 'Could not disconnect NeoCloud.';

  @override
  String get neocloudUrlHelperText =>
      'Local and private-network URLs are supported when the NeoAgent server can reach them. Files in encrypted vaults are never exposed to NeoAgent.';

  @override
  String get couldNotDisconnectNextcloud => 'Could not disconnect Nextcloud.';

  @override
  String get couldNotDisconnectTrello => 'Could not disconnect Trello.';

  @override
  String get couldNotLoadDecisions => 'Could not load decisions';

  @override
  String get couldNotLoadUsageData => 'Could not load usage data.';

  @override
  String couldNotOpenLinuxSettingsAutomatically(Object? arg1) {
    return 'Could not open Linux settings automatically.$arg1';
  }

  @override
  String get couldNotOpenTheProviderLinking =>
      'Could not open the provider linking page.';

  @override
  String get couldNotOpenTheProviderSign =>
      'Could not open the provider sign-in page.';

  @override
  String get couldNotOpenTrelloInYour =>
      'Could not open Trello in your browser.';

  @override
  String get couldNotOpenWorkspaceFileDownload =>
      'Could not open workspace file download.';

  @override
  String get couldNotReadTheAndroidApp =>
      'Could not read the Android app package.';

  @override
  String get couldNotReadTheApk => 'Could not read the APK.';

  @override
  String couldNotRemoveKeyArg1(Object? arg1) {
    return 'Could not remove key: $arg1';
  }

  @override
  String get couldNotSaveAgent => 'Could not save agent.';

  @override
  String get couldNotSaveBitwardenSetup => 'Could not save Bitwarden setup.';

  @override
  String get couldNotSaveHomeAssistantSetup =>
      'Could not save Home Assistant setup.';

  @override
  String get couldNotSaveNeorecallSetup => 'Could not save NeoRecall setup.';

  @override
  String get couldNotSaveNextcloudSetup => 'Could not save Nextcloud setup.';

  @override
  String get couldNotSaveTrelloSetup => 'Could not save Trello setup.';

  @override
  String get couldNotSendConfirmationEmail =>
      'could not send confirmation email';

  @override
  String get couldNotStart => 'Could not start';

  @override
  String get countAIdAsFiles => '       COUNT(a.id) AS files,\n';

  @override
  String get countAsRuns => '       COUNT(*) AS runs,\n';

  @override
  String get countDistinctRIdAsRuns => '       COUNT(DISTINCT r.id) AS runs,\n';

  @override
  String get countRIdAsRuns => '       COUNT(r.id) AS runs\n';

  @override
  String get create => 'Create';

  @override
  String get createAPasswordFirstToChange =>
      'Create a password first to change your account email.';

  @override
  String get createAPasswordOrLinkAnother =>
      'create a password or link another provider before removing this sign-in method';

  @override
  String get createLink => 'Create link';

  @override
  String get createOrModifyFilesInYour =>
      'Create or modify files in your workspace.';

  @override
  String get createPassword => 'Create password';

  @override
  String get createTheFirstAccount => 'Create the first account';

  @override
  String get createUpdateOrDeleteSkills => 'Create, update, or delete skills.';

  @override
  String get creatingYourSkill => 'Creating your skill…';

  @override
  String get credentialBindings => 'Credential bindings';

  @override
  String get credentialUse => 'Credential Use';

  @override
  String get cronBasedRecurringRunsAndOne =>
      'Cron-based recurring runs and one-time timed execution.';

  @override
  String get cronExpression => 'Cron expression';

  @override
  String get ctrlEnterRunsTheQuery => 'Ctrl/⌘ + Enter runs the query.';

  @override
  String get ctrlShiftSpace => 'Ctrl + Shift + Space';

  @override
  String currentEmailArg1(Object? arg1) {
    return 'Current email: $arg1';
  }

  @override
  String get currentPassword => 'Current password';

  @override
  String get currentPasswordIsIncorrect => 'current password is incorrect';

  @override
  String get currentTwoStepLoginCode => 'Current two-step login code';

  @override
  String get customAccess => 'Custom access';

  @override
  String get customCron => 'Custom Cron';

  @override
  String get customCronMustHave5Fields => 'Custom Cron must have 5 fields.';

  @override
  String get customEndpoint => 'custom endpoint';

  @override
  String get customField => 'Custom field';

  @override
  String get customHeader => 'Custom header';

  @override
  String get customHeadersJson => 'Custom headers (JSON)';

  @override
  String get customOpenaiCompatible => 'Custom OpenAI-compatible';

  @override
  String get customOpenaiCompatibleEndpoint =>
      'Custom OpenAI-compatible endpoint';

  @override
  String get customOutgoingUrl => 'Custom outgoing URL';

  @override
  String get dAllowedPermissionsJsonAsAllowed =>
      '       d.allowed_permissions_json AS allowed,\n';

  @override
  String get dCreatedAtAsSince => '       d.created_at AS since\n';

  @override
  String get daily => 'Daily';

  @override
  String get dailyRecap => 'Daily recap';

  @override
  String get databaseQuerySelectCsvTemplates =>
      'database query select csv templates';

  @override
  String dayArg1(Object? arg1) {
    return 'Day $arg1';
  }

  @override
  String get dayOfMonth => 'Day of month';

  @override
  String get decideWhichToolsYourAgentMay =>
      'decide which tools your agent may use. They see your name and ';

  @override
  String get decisionHigherUpTheChainWins =>
      'decision higher up the chain wins and shows a lock with the ';

  @override
  String decisionsShowUpHereAsArg1(Object? arg1, Object? arg2) {
    return 'Decisions show up here as $arg1 reads approved $arg2 groups. Only the latest 30 are kept, and they reset when the server restarts.';
  }

  @override
  String get decline => 'Decline';

  @override
  String deepRunStepArg1(Object? arg1) {
    return 'deep run · step $arg1';
  }

  @override
  String get deepgramKey => 'Deepgram key';

  @override
  String get default2 => 'Default';

  @override
  String get default3 => 'DEFAULT';

  @override
  String defaultArg1(Object? arg1) {
    return 'Default ($arg1)';
  }

  @override
  String get defaultConversation => 'Default conversation';

  @override
  String get defaultForNewGroups => 'Default for new groups';

  @override
  String get defaultGroupParticipation => 'Default group participation';

  @override
  String get defaultNeoagentWorkspace => 'Default NeoAgent Workspace';

  @override
  String get defaultOpenai => 'Default (OpenAI)';

  @override
  String get defaultRateLimits => 'Default rate limits';

  @override
  String get defaultRateLimitsSaved => 'Default rate limits saved.';

  @override
  String get defaultRouting => 'Default Routing';

  @override
  String get defaultSpace => 'Default space';

  @override
  String get delete => 'Delete';

  @override
  String get deleteAccount => 'Delete account';

  @override
  String get deleteAccountPermanently => 'Delete account permanently?';

  @override
  String get deleteAnAccount => 'Delete an account';

  @override
  String deleteArg1(Object? arg1) {
    return 'Delete @$arg1?';
  }

  @override
  String deleteArg12(Object? arg1) {
    return 'Delete ($arg1)';
  }

  @override
  String deleteArg1Arg2Permanently(Object? arg1, Object? arg2) {
    return 'Delete $arg1 $arg2 permanently?';
  }

  @override
  String get deleteBinding => 'Delete binding';

  @override
  String get deleteCoreMemoryEntry => 'Delete core memory entry?';

  @override
  String get deleteMcpServer => 'Delete MCP server?';

  @override
  String get deleteMemory => 'Delete memory?';

  @override
  String get deletePermanentlyErasesAnAccountAnd =>
      'Delete permanently erases an account and all of its data ';

  @override
  String get deleteRun => 'Delete run?';

  @override
  String get deleteRun2 => 'Delete run';

  @override
  String get deleteSelectedMemories => 'Delete selected memories?';

  @override
  String get deleteSession => 'Delete session?';

  @override
  String get deleteSkill => 'Delete skill?';

  @override
  String get deleteTask => 'Delete routine?';

  @override
  String deletedArg1(Object? arg1) {
    return 'Deleted \"$arg1\".';
  }

  @override
  String deletedArg1AndAllOfTheir(Object? arg1) {
    return 'Deleted @$arg1 and all of their data.';
  }

  @override
  String get deliverableArtifactProduced => 'Deliverable artifact produced';

  @override
  String get deliverableCompleted => 'Deliverable completed';

  @override
  String get deliverableExecutionStarted => 'Deliverable execution started';

  @override
  String get deliverableSelected => 'Deliverable selected';

  @override
  String get deliverableValidationFailed => 'Deliverable validation failed';

  @override
  String get deliverableValidationStarted => 'Deliverable validation started';

  @override
  String get deny => 'Deny';

  @override
  String get describeTheOutcomeThenDemonstrateIt =>
      'Describe the outcome, then demonstrate it on the desktop';

  @override
  String get describeWhatToBuildOrChange => 'Describe what to build or change…';

  @override
  String get description => 'Description';

  @override
  String get desktopApp => 'Desktop app';

  @override
  String get desktopAppControlsAvailable => 'Desktop app controls available';

  @override
  String get desktopCaptureIsNotAvailableOn =>
      'Desktop capture is not available on this platform.';

  @override
  String get desktopCommandOutputUploadCancelled =>
      'Desktop command output upload cancelled.';

  @override
  String get desktopCompanionCommandWasCancelled =>
      'Desktop companion command was cancelled.';

  @override
  String get desktopCompanionConnectionTimedOut =>
      'Desktop companion connection timed out.';

  @override
  String get desktopCompanionHandshakeTimedOut =>
      'Desktop companion handshake timed out.';

  @override
  String get desktopCompanionIsNotAvailableHere =>
      'Desktop companion is not available here.';

  @override
  String get desktopCompanionIsPausedLocally =>
      'Desktop companion is paused locally.';

  @override
  String desktopCompanionMessageHandlingFailedArg1(Object? arg1) {
    return 'Desktop companion message handling failed: $arg1';
  }

  @override
  String get desktopCompanionPermissionSettingsAreUnavailable =>
      'Desktop companion permission settings are unavailable on web.';

  @override
  String get desktopCompanionPermissionSettingsAreUnavailable2 =>
      'Desktop companion permission settings are unavailable on this platform.';

  @override
  String get desktopCompanionRejected => 'Desktop companion rejected.';

  @override
  String desktopCompanionResponseFailedArg1(Object? arg1) {
    return 'Desktop companion response failed: $arg1';
  }

  @override
  String get desktopControl => 'Desktop Control';

  @override
  String get desktopFailedToStart => 'Desktop failed to start';

  @override
  String desktopStreamCaptureFailedArg1(Object? arg1) {
    return 'Desktop stream capture failed: $arg1';
  }

  @override
  String get destinationId => 'Destination ID';

  @override
  String get deviceAccess => 'Device access';

  @override
  String get deviceSettings => 'Device Settings';

  @override
  String get devices => 'Devices';

  @override
  String get diagnosticsSaved => 'Diagnostics saved.';

  @override
  String get directBluebubblesImessageBridge =>
      'Direct BlueBubbles iMessage bridge';

  @override
  String get directMessagesRemainResponsiveAllowlistedGroups =>
      'Direct messages remain responsive. Allowlisted groups use the participation mode below.';

  @override
  String get directoryDoesNotExist => 'Directory does not exist.';

  @override
  String get disable2fa => 'Disable 2FA';

  @override
  String get disableAll => 'Disable all';

  @override
  String get discard => 'Discard';

  @override
  String get disconnect => 'Disconnect';

  @override
  String get disconnectHomeAssistant => 'Disconnect Home Assistant?';

  @override
  String get disconnectNeorecall => 'Disconnect NeoRecall?';

  @override
  String get disconnectNextcloud => 'Disconnect Nextcloud?';

  @override
  String get disconnectPlatform => 'Disconnect platform';

  @override
  String get disconnectTrello => 'Disconnect Trello?';

  @override
  String get discoveryFailed => 'Discovery failed';

  @override
  String get dismiss => 'Dismiss';

  @override
  String get displayIdIsRequired => 'Display ID is required.';

  @override
  String get displayName => 'Display name';

  @override
  String get displayNameMustBe64Characters =>
      'Display name must be 64 characters or fewer.';

  @override
  String get displayNameSaved => 'Display name saved.';

  @override
  String get doNotIncludeYourUsernameOr =>
      'Do not include your username or email.';

  @override
  String get done => 'Done';

  @override
  String get downloadingTheNeoagentBackend =>
      'Downloading the NeoAgent backend';

  @override
  String get draft => 'Draft';

  @override
  String get dragIsNotSupportedOnThis =>
      'drag is not supported on this platform.';

  @override
  String get draggedOnTheScreen => 'Dragged on the screen';

  @override
  String get dropAnApkOrApkBundle =>
      'Drop an APK or APK bundle here to install it';

  @override
  String get dropApkOrApksHere => 'Drop APK or .apks Here';

  @override
  String get durableInstructionsForVoiceAndInteraction =>
      'Durable instructions for voice and interaction style. Safety and execution rules still take priority.';

  @override
  String get eGAlexSLaptop => 'e.g. Alex’s laptop';

  @override
  String get eGMyLocalServer => 'e.g. My local server';

  @override
  String get edit => 'Edit';

  @override
  String get editAgent => 'Edit Agent';

  @override
  String get editCoreMemoryEntry => 'Edit Core Memory Entry';

  @override
  String get editInstructions => 'Edit instructions';

  @override
  String get editMcpServer => 'Edit MCP Server';

  @override
  String get editTask => 'Edit Routine';

  @override
  String editedArg1(Object? arg1) {
    return 'Edited $arg1';
  }

  @override
  String get email => 'Email';

  @override
  String get emailAccountOwnersAboutSignIns =>
      'Email account owners about sign-ins that look unusual.';

  @override
  String get emailAccountOwnersWhenTheirAccount =>
      'Email account owners when their account details change.';

  @override
  String get emailCode => 'Email code';

  @override
  String get emailConfirmationRequired => 'email confirmation required';

  @override
  String get emailIsAlreadyInUse => 'email is already in use';

  @override
  String get emailSavedIfConfirmationIsRequired =>
      'Email saved. If confirmation is required, check the new address for a NeoAgent confirmation link.';

  @override
  String get emailSettingsSaved => 'Email settings saved.';

  @override
  String get emailUnverified => 'Email unverified';

  @override
  String get empty => 'Empty';

  @override
  String get emptyFile => 'Empty file';

  @override
  String get emptyFolder => 'Empty folder';

  @override
  String emptyUsesTheServerDefaultArg1(Object? arg1) {
    return 'Empty uses the server default ($arg1).';
  }

  @override
  String get enable2fa => 'Enable 2FA';

  @override
  String get enableAll => 'Enable all';

  @override
  String get enableBehaviorModules => 'Enable behavior modules';

  @override
  String get enableOrDisableModels => 'Enable or disable models';

  @override
  String get enabled => 'Enabled';

  @override
  String get encryptedPrivateToYourAccount =>
      'Encrypted, private to your account';

  @override
  String get end => 'End';

  @override
  String get endCall => 'End call';

  @override
  String get endVoiceCall => 'End voice call?';

  @override
  String get endpoint => 'Endpoint';

  @override
  String get enterAPassword => 'Enter a password.';

  @override
  String get enterAUsername => 'Enter a username.';

  @override
  String get enterAValidEmailAddress => 'Enter a valid email address.';

  @override
  String get enterAnAddressManually => 'Enter an address manually';

  @override
  String get enterAnApiKeyFirst => 'Enter an API key first.';

  @override
  String get enterInviteLink => 'Enter invite link';

  @override
  String get enterTheAddressOfANeoagent =>
      'Enter the address of a NeoAgent server.';

  @override
  String enterTheDetailsArg1GaveYou(Object? arg1, Object? arg2) {
    return 'Enter the details $arg1 gave you so $arg2 can send and receive messages.';
  }

  @override
  String get enterYour2faOrRecoveryCode => 'Enter your 2FA or recovery code.';

  @override
  String get enterYourCurrentPasswordToChange =>
      'Enter your current password to change it.';

  @override
  String get enterYourCurrentPasswordToSave =>
      'Enter your current password to save email changes.';

  @override
  String get enterYourNeoagentAccountDetails =>
      'Enter your NeoAgent account details.';

  @override
  String get enterYourUsernameOrAccountEmail =>
      'Enter your username or account email. NeoAgent will send a reset link if it can match the account.';

  @override
  String get enterYourUsernameOrEmail => 'Enter your username or email.';

  @override
  String entityArg1(Object? arg1) {
    return 'Entity: $arg1';
  }

  @override
  String get environment => 'Environment';

  @override
  String get error => 'Error';

  @override
  String errorArg1(Object? arg1) {
    return '\nerror: $arg1';
  }

  @override
  String get errorsFromTheRecentLogGrouped =>
      'Errors from the recent log, grouped by message.';

  @override
  String get errorsProblemsFailures => 'errors problems failures';

  @override
  String get eventTypesCommaSeparated => 'Event Types (comma separated)';

  @override
  String get every15Minutes => 'Every 15 minutes';

  @override
  String get every30Minutes => 'Every 30 minutes';

  @override
  String get everyAccountOnThisServerLoses =>
      'Every account on this server loses this shared key. Accounts ';

  @override
  String get everyAccountOnThisServerUses =>
      'Every account on this server uses this address for ';

  @override
  String get everyActiveSessionForThisAccount =>
      'Every active session for this account ends. They can sign in ';

  @override
  String get everyDay0800 => 'Every day · 08:00';

  @override
  String get everyDay2000 => 'Every day · 20:00';

  @override
  String get everyHour => 'Every hour';

  @override
  String get everyRunOnThisServerAll => 'Every run on this server, all time.';

  @override
  String everyoneInTheseGroupsChannelsOr(Object? arg1) {
    return 'Everyone in these groups, channels, or rooms can talk to $arg1.';
  }

  @override
  String get everyoneInThisGroup => 'Everyone in this group';

  @override
  String everythingArg1TurnedOffForYour(Object? arg1) {
    return 'Everything $arg1 turned off for your agent comes ';
  }

  @override
  String get everythingElseIsTurnedOff => 'Everything else is turned off.';

  @override
  String get everythingIsAvailableFromTheDesktop =>
      'Everything is available from the desktop.';

  @override
  String everythingYouTurnedOffForArg1(Object? arg1) {
    return 'Everything you turned off for $arg1 comes back ';
  }

  @override
  String get exactWebOriginsAllowedToMake =>
      'Exact web origins allowed to make cross-origin requests, ';

  @override
  String get executeJavascriptInsideYourBrowserSession =>
      'Execute JavaScript inside your browser session.';

  @override
  String get execution => 'Execution';

  @override
  String get executionDetailsAreUnavailableForThis =>
      'Execution details are unavailable for this run.';

  @override
  String get executionPlanCreated => 'Execution plan created.';

  @override
  String exerciseArg1Sessions(Object? arg1) {
    return 'Exercise $arg1 sessions';
  }

  @override
  String exitArg1(Object? arg1) {
    return '[exit $arg1]';
  }

  @override
  String expiresArg1(Object? arg1) {
    return 'Expires $arg1';
  }

  @override
  String get explainThisProject => 'Explain this project';

  @override
  String exploredArg1(Object? arg1) {
    return 'Explored $arg1';
  }

  @override
  String exploredArg1Arg2(Object? arg1, Object? arg2) {
    return 'Explored $arg1$arg2';
  }

  @override
  String get exploredTheWorkspace => 'Explored the workspace';

  @override
  String exportFailedArg1(Object? arg1) {
    return 'Export failed: $arg1';
  }

  @override
  String get exportLast5Messages => 'Export last 5 messages';

  @override
  String get exportMyData => 'Export my data';

  @override
  String externalBrowserLaunchFailedWithExit(Object? arg1) {
    return 'External browser launch failed with exit code $arg1.';
  }

  @override
  String get externalBrowserLaunchIsNotSupported =>
      'External browser launch is not supported on this platform.';

  @override
  String get externalBrowserLaunchTimedOut =>
      'External browser launch timed out.';

  @override
  String get externalMcpTools => 'External & MCP Tools';

  @override
  String get extraButtons => 'Extra Buttons';

  @override
  String get extractingTheNeoagentRuntime => 'Extracting the NeoAgent runtime';

  @override
  String get failed => 'Failed';

  @override
  String failedToConnectArg1(Object? arg1) {
    return 'Failed to connect: $arg1';
  }

  @override
  String failedToConnectArg1Arg2(Object? arg1, Object? arg2) {
    return 'Failed to connect $arg1: $arg2';
  }

  @override
  String failedToDeleteArg1Arg2(Object? arg1, Object? arg2) {
    return 'Failed to delete \"$arg1\": $arg2';
  }

  @override
  String get failedToFetch => 'failed to fetch';

  @override
  String failedToGeneratePromptArg1(Object? arg1) {
    return 'Failed to generate prompt: $arg1';
  }

  @override
  String get failedToLaunchExternalBrowserVia =>
      'Failed to launch external browser via url_launcher.';

  @override
  String get failedToLaunchOauthFlow => 'Failed to launch OAuth flow.';

  @override
  String get failedToLoadPolicies => 'Failed to load policies';

  @override
  String failedToSaveArg1(Object? arg1) {
    return 'Failed to save: $arg1';
  }

  @override
  String get failedToSaveMcpServer => 'Failed to save MCP server.';

  @override
  String failedToSaveSelectionArg1(Object? arg1) {
    return 'Failed to save selection: $arg1';
  }

  @override
  String failedToSendNotificationToBackend(Object? arg1) {
    return 'Failed to send notification to backend: $arg1';
  }

  @override
  String get fair => 'Fair';

  @override
  String get fasterReplies => 'Faster replies';

  @override
  String get fewerModelCalls => 'Fewer model calls';

  @override
  String get fieldEmptyToRestoreTheBuilt =>
      'field empty to restore the built-in default.';

  @override
  String get fileExceedsThe1MibEditor => 'File exceeds the 1 MiB editor limit.';

  @override
  String get fileExceedsTheSupportedSizeLimit =>
      'File exceeds the supported size limit.';

  @override
  String get fileWrites => 'File Writes';

  @override
  String get filename => 'Filename';

  @override
  String get files => 'Files';

  @override
  String get filesNeoagentWritesOrEditsIn =>
      'Files NeoAgent writes or edits in this session show up here.';

  @override
  String get filesSavedByAllUsers => 'Files saved by all users';

  @override
  String get fillApprovedLoginsOrAuthenticateRequests =>
      'Fill approved logins or authenticate requests without showing secrets to the AI.';

  @override
  String get finalResponse => 'Final Response';

  @override
  String get findAPlatform => 'Find a platform';

  @override
  String get findAndFixABug => 'Find and fix a bug';

  @override
  String get findRecentChats => 'Find recent chats';

  @override
  String get findingTheCorrectNeoagentRuntime =>
      'Finding the correct NeoAgent runtime';

  @override
  String get finish => 'Finish';

  @override
  String get finishAtTheScheduledTime => 'Finish at the scheduled time';

  @override
  String finishSigningInToArg1In(Object? arg1) {
    return 'Finish signing in to $arg1 in your browser, then connect again.';
  }

  @override
  String get flowGraph => 'Flow graph';

  @override
  String get flutterApp => 'Flutter app';

  @override
  String get focusedExecutionProfile => 'Focused execution profile';

  @override
  String get folderIdOptional => 'Folder ID (optional)';

  @override
  String get folderUnavailable => 'Folder unavailable';

  @override
  String get forExampleHttpsMatrixOrg => 'For example https://matrix.org';

  @override
  String get forHostedOrAdvancedNetworkSetups =>
      'For hosted or advanced network setups';

  @override
  String get forLinksInEmailsBlankUses =>
      'For links in emails. Blank uses the server public URL.';

  @override
  String get forgotPassword => 'Forgot password?';

  @override
  String get frameUnavailable => 'Frame unavailable';

  @override
  String freshnessArg1(Object? arg1) {
    return 'freshness: $arg1';
  }

  @override
  String get fridays1700 => 'Fridays · 17:00';

  @override
  String get fromAgentRuns => 'FROM agent_runs\n';

  @override
  String get fromAgentRunsR => 'FROM agent_runs r\n';

  @override
  String get fromAgentsA => 'FROM agents a\n';

  @override
  String get fromBotfatherAfterYouCreateThe =>
      'From BotFather after you create the bot.';

  @override
  String get fromIntegrationConnectionsIc =>
      'FROM integration_connections ic\n';

  @override
  String fromNowOnArg1DecidesWhich(Object? arg1) {
    return 'From now on $arg1 decides which tools your agent may use. They ';
  }

  @override
  String get fromTheDiscordDeveloperPortalUnder =>
      'From the Discord Developer Portal, under your bot.';

  @override
  String get fromTheLineDevelopersConsole =>
      'From the LINE Developers Console.';

  @override
  String get fromTheMatrixClientOrBot =>
      'From the Matrix client or bot account.';

  @override
  String get fromTwitchappsComTmiOrYour =>
      'From twitchapps.com/tmi or your Twitch developer app.';

  @override
  String get fromUserDelegationsD => 'FROM user_delegations d\n';

  @override
  String get fromUserSessionsS => 'FROM user_sessions s\n';

  @override
  String get fromUsersU => 'FROM users u\n';

  @override
  String get fullPrompt => 'Full prompt';

  @override
  String get fullSetup => 'Full setup';

  @override
  String get general => 'General';

  @override
  String get generalSettings => 'General settings';

  @override
  String get generalSettingsSaved => 'General settings saved.';

  @override
  String get generateAPromptForAnotherAi =>
      'Generate a prompt for another AI, paste the response here to import memories.';

  @override
  String get generatePrompt => 'Generate Prompt';

  @override
  String geofenceTrackingErrorArg1(Object? arg1) {
    return 'Geofence tracking error: $arg1';
  }

  @override
  String get getInspired => 'Get inspired';

  @override
  String get githubCopilot => 'GitHub Copilot';

  @override
  String get githubCopilotAndOpenaiCodex => 'GitHub Copilot and OpenAI Codex';

  @override
  String get githubIssueOpened => 'GitHub Issue Opened';

  @override
  String get neorecallMemoryCreated => 'NeoRecall Memory Created';

  @override
  String githubReleaseCheckFailedWithHttp(Object? arg1) {
    return 'GitHub release check failed with HTTP $arg1.';
  }

  @override
  String get githubReleasePayloadWasNotA =>
      'GitHub release payload was not a release list.';

  @override
  String get githubUsernameThatOpenedTheIssue =>
      'GitHub username that opened the issue';

  @override
  String get gmailMessageReceived => 'Gmail Message Received';

  @override
  String get good => 'Good';

  @override
  String get goodAfternoon => 'Good afternoon';

  @override
  String get goodEvening => 'Good evening';

  @override
  String get goodMorning => 'Good morning';

  @override
  String get goodPasswordALittleMoreLength =>
      'Good password. A little more length makes it stronger.';

  @override
  String get googleChat => 'Google Chat';

  @override
  String get googleWorkspace => 'Google Workspace';

  @override
  String get gptLiveUsesYourOpenaiApi =>
      'GPT-Live uses your OpenAI API key, Gemini Live your Google AI key. Changes apply to the next call.';

  @override
  String get grantHealthConnectPermissionsBeforeSyncing =>
      'Grant Health Connect permissions before syncing.';

  @override
  String get groupByAId => 'GROUP BY a.id\n';

  @override
  String get groupByDay => 'GROUP BY day\n';

  @override
  String get groupByUId => 'GROUP BY u.id\n';

  @override
  String get groupChannelOrRoom => 'Group, channel, or room';

  @override
  String get groupType => 'Group type';

  @override
  String get groupsAndChannels => 'Groups and channels';

  @override
  String groupsArg1(Object? arg1) {
    return 'Groups: $arg1';
  }

  @override
  String groupsArg1HasNotSeenYet(Object? arg1) {
    return 'Groups $arg1 has not seen yet will follow this.';
  }

  @override
  String get handsFreeTalkFreelyInterruptAnytime =>
      'Hands-free (talk freely, interrupt anytime)';

  @override
  String get headerName => 'Header name';

  @override
  String get headlinesOnTheTopicsYouCare =>
      'Headlines on the topics you care about, filtered for signal.';

  @override
  String get health => 'Health';

  @override
  String get healthChecks => 'Health checks';

  @override
  String get healthConnect => 'health connect';

  @override
  String get healthConnectIsNotAvailableOn =>
      'Health Connect is not available on this device.';

  @override
  String get healthConnectSyncStatusAndStored =>
      'Health Connect sync status and stored backend metrics.';

  @override
  String get healthStatusIsUnavailable => 'Health status is unavailable.';

  @override
  String get healthSyncIsAvailableOnAndroid =>
      'Health sync is available on Android only.';

  @override
  String heartArg1Records(Object? arg1) {
    return 'Heart $arg1 records';
  }

  @override
  String get heldBack => 'Held back';

  @override
  String get helper => 'Helper';

  @override
  String helperArg1(Object? arg1) {
    return 'Helper: $arg1';
  }

  @override
  String hereRevokeAdminWithNeoagentAdmin(Object? arg1) {
    return 'here. Revoke admin with `neoagent admin revoke $arg1` first.';
  }

  @override
  String get higherValuesMakeNeoagentMoreSelective =>
      'Higher values make NeoAgent more selective in groups.';

  @override
  String get highlyRecommended => 'Highly recommended';

  @override
  String get holdButton131ForTheAssistant =>
      'Hold button 131 for the assistant.';

  @override
  String get holdCtrlShiftSpaceToTalk => 'Hold Ctrl+Shift+Space to talk';

  @override
  String get holdToTalk => 'Hold to talk.';

  @override
  String get holdToTalk2 => 'Hold to talk';

  @override
  String get home => 'Home';

  @override
  String get homeAssistantLongLivedAccessToken =>
      'Home Assistant Long-Lived Access Token is required.';

  @override
  String get homeAssistantSetup => 'Home Assistant Setup';

  @override
  String get homeAssistantUrl => 'Home Assistant URL';

  @override
  String get homeAssistantUrlIsRequired => 'Home Assistant URL is required.';

  @override
  String get homeserverTokenWithRoomPolling =>
      'Homeserver token with room polling';

  @override
  String get homeserverUrl => 'Homeserver URL';

  @override
  String get hostedServiceYourKeysAreEncrypted =>
      'hosted service). Your keys are encrypted and only usable by ';

  @override
  String get hostnameOfTheIrcNetworkFor =>
      'Hostname of the IRC network, for example irc.libera.chat';

  @override
  String get hourly => 'Hourly';

  @override
  String get hourlyInboxCheck => 'Hourly inbox check';

  @override
  String get howLongConfirmationLinksStayValid =>
      'How long confirmation links stay valid.';

  @override
  String get howOftenThisAgentLooksFor =>
      'How often this agent looks for new room messages.';

  @override
  String get howOftenThisAgentLooksFor2 =>
      'How often this agent looks for new Signal messages.';

  @override
  String get howTeamsWork => 'How teams work';

  @override
  String get howThisServerIsReachedPlus =>
      'How this server is reached, plus server-wide switches.';

  @override
  String get httpsSessionCookie => 'https session cookie';

  @override
  String get iCouldNotCompleteThatRequest =>
      'I could not complete that request right now. Please try again in a moment.';

  @override
  String get icStatusIcAccountEmailIc =>
      '       ic.status, ic.account_email, ic.last_connected_at\n';

  @override
  String get idle => 'Idle';

  @override
  String ifArg1AsksForAWebhook(Object? arg1, Object? arg2) {
    return 'If $arg1 asks for a webhook URL, paste this so messages can reach $arg2.';
  }

  @override
  String get ifThatAccountHasAConfirmed =>
      'If that account has a confirmed email, NeoAgent will send a password reset link.';

  @override
  String get ifTheServiceRequiresAToken =>
      'If the service requires a token on outgoing requests.';

  @override
  String get ignoreGroups => 'Ignore Groups';

  @override
  String get ignoreThisChat => 'Ignore this chat';

  @override
  String get ignoredChannels => 'Ignored Channels';

  @override
  String ignoredMalformedDesktopCompanionMessageArg1(Object? arg1) {
    return 'Ignored malformed desktop companion message: $arg1';
  }

  @override
  String impArg1(Object? arg1) {
    return 'Imp $arg1';
  }

  @override
  String get implementThePlanAbove => 'Implement the plan above.';

  @override
  String get implementThisPlan => 'Implement this plan';

  @override
  String get implicitTls => 'Implicit TLS';

  @override
  String get import => 'Import';

  @override
  String importFailedArg1(Object? arg1) {
    return 'Import failed: $arg1';
  }

  @override
  String get importFromComputer => 'Import from computer';

  @override
  String get importMemoryTransfer => 'Import memory transfer?';

  @override
  String get importance => 'Importance';

  @override
  String importedArg1Memories(Object? arg1) {
    return 'Imported $arg1 memories, ';
  }

  @override
  String inArg1STeam(Object? arg1) {
    return 'In @$arg1’s team';
  }

  @override
  String get inBackground => 'background';

  @override
  String get incomingAndOutgoingChannelMessagesWill =>
      'Incoming and outgoing channel messages will appear here.';

  @override
  String get incomingInAppVoiceCallsFrom =>
      'Incoming in-app voice calls from NeoAgent';

  @override
  String get incomingMessages => 'Incoming messages';

  @override
  String get incomingNeoagentCall => 'Incoming NeoAgent call';

  @override
  String get incomingNeoagentCall2 => 'INCOMING NEOAGENT CALL';

  @override
  String get incomingWebhookAndOutgoingCallbackSupport =>
      'Incoming webhook and outgoing callback support';

  @override
  String get incorporatingSteering => 'Incorporating steering';

  @override
  String get input => 'Input';

  @override
  String get inputMode => 'Input mode';

  @override
  String get insertATemplate => 'Insert a template';

  @override
  String get install => 'Install';

  @override
  String get installASignedSelfContainedRuntime =>
      'Install a signed, self-contained runtime. Node.js, npm, Git, and terminal commands are not required.';

  @override
  String get installApk => 'Install APK';

  @override
  String get installApkBundle => 'Install APK / Bundle';

  @override
  String get installApkClickOrDropA =>
      'Install APK — click or drop a .apk file';

  @override
  String get installNeoagent => 'Install NeoAgent';

  @override
  String get installNeoagentOnThisComputerWithout =>
      'Install NeoAgent on this computer without a terminal, or connect to one that is already running.';

  @override
  String get installTheBackend => 'Install the backend';

  @override
  String get installTheCoreWithExtraOptional =>
      'Install the core with extra optional setup. AI provider keys are added afterwards, same as Quickstart.';

  @override
  String get installTheSecureCoreThenCreate =>
      'Install the secure core, then create your account. Add AI provider keys afterwards.';

  @override
  String installedArg1LastCheckedArg2(Object? arg1, Object? arg2) {
    return 'Installed: $arg1 • Last checked: $arg2';
  }

  @override
  String get instructions => 'Instructions';

  @override
  String get integration => 'Integration';

  @override
  String get integrationConnections => 'Integration connections';

  @override
  String get integrationSettingsSaved => 'Integration settings saved.';

  @override
  String get integrations => 'Integrations';

  @override
  String get integrationsOauthCallbackAndRegisterThat =>
      'integrations/oauth/callback, and register that same ';

  @override
  String get interruptAi => 'Interrupt AI';

  @override
  String get invalid2fa => 'invalid 2fa';

  @override
  String get invalidArgumentS => 'Invalid argument(s): ';

  @override
  String get invalidCredentials => 'invalid credentials';

  @override
  String get invalidNeoagentRuntimeManifest =>
      'Invalid NeoAgent runtime manifest.';

  @override
  String get inviteLink => 'Invite link';

  @override
  String get inviteLinkReady => 'Invite link ready';

  @override
  String get inviteLinks => 'Invite links';

  @override
  String get iphoneApp => 'iPhone app';

  @override
  String get issues => 'Issues';

  @override
  String get issuesAppearOnceTheLogLoads => 'Issues appear once the log loads.';

  @override
  String get itCanTBeUndone => 'It can’t be undone.';

  @override
  String get itMayHaveBeenDeleted => 'It may have been deleted.';

  @override
  String get javaRuntime => 'java runtime';

  @override
  String get joinUsersManagedOnManagedId =>
      'JOIN users managed ON managed.id = d.managed_user_id\n';

  @override
  String get joinUsersManagerOnManagerId =>
      'JOIN users manager ON manager.id = d.manager_user_id\n';

  @override
  String get joinUsersUOnUId => 'JOIN users u ON u.id = r.user_id\n';

  @override
  String get joinUsersUOnUId2 => 'JOIN users u ON u.id = s.user_id\n';

  @override
  String get joinUsersUOnUId3 => 'JOIN users u ON u.id = a.user_id\n';

  @override
  String get joinUsersUOnUId4 => 'JOIN users u ON u.id = ic.user_id\n';

  @override
  String joinedArg1(Object? arg1) {
    return 'Joined $arg1';
  }

  @override
  String get joinedInTheLast7Days => 'Joined in the last 7 days';

  @override
  String get joiningATeam => 'Joining a team';

  @override
  String get joiningIsOffHere => 'Joining is off here';

  @override
  String get jsonFieldThatContainsTheMessage =>
      'JSON field that contains the message text. Usually text.';

  @override
  String get jsonFieldThatIdentifiesWhoThe =>
      'JSON field that identifies who the message is for.';

  @override
  String get jumpToLatest => 'Jump to latest';

  @override
  String get justNow => 'just now';

  @override
  String get keepNeoagentRunning => 'Keep NeoAgent running?';

  @override
  String get keepRunning => 'Keep running';

  @override
  String get keepTaskRunning => 'Keep task running';

  @override
  String get saveForNextTime => 'Save for next time';

  @override
  String get resumeTask => 'Resume task';

  @override
  String get keepTheVaultAvailable => 'Keep the vault available';

  @override
  String get keepThisPanelOpenUntilThe =>
      'Keep this panel open until the platform confirms the connection.';

  @override
  String get keepThisSessionSComputerVisible =>
      'Keep this session\'\'s computer visible';

  @override
  String get keepTrackOfYourAiUsage =>
      'Keep track of your AI usage. Limits are enforced to ensure fair usage across the platform.';

  @override
  String get keepUsingYourAppsNormallyNeoagent =>
      'Keep using your apps normally. NeoAgent works on the same screen and asks whenever it needs new access.\n\n';

  @override
  String get keepingThisDeviceConnected => 'Keeping this device connected';

  @override
  String get key => 'Key';

  @override
  String get keyIsRequired => 'Key is required.';

  @override
  String get keyValuePairsThatPersistAcross =>
      'Key-value pairs that persist across conversations.';

  @override
  String get knowledgeGraph => 'Knowledge Graph';

  @override
  String get knowledgeView => 'Knowledge view';

  @override
  String get labelOnlyYouSeeIt => 'Label (only you see it)';

  @override
  String get labelsOptional => 'Labels (optional)';

  @override
  String get last24Hours => 'Last 24 hours';

  @override
  String get last7Days => 'Last 7 days';

  @override
  String last7DaysArg1TokensIn(Object? arg1, Object? arg2) {
    return 'Last 7 days: $arg1 tokens in $arg2 runs';
  }

  @override
  String lastArg1(Object? arg1) {
    return 'Last $arg1';
  }

  @override
  String lastArg12(Object? arg1) {
    return 'Last: $arg1';
  }

  @override
  String lastNonEmptySyncArg1(Object? arg1) {
    return 'Last non-empty sync · $arg1';
  }

  @override
  String lastRunArg1(Object? arg1) {
    return 'Last run: $arg1';
  }

  @override
  String lastSeenArg1(Object? arg1) {
    return 'Last seen $arg1';
  }

  @override
  String lastSignInArg1(Object? arg1) {
    return 'Last sign-in $arg1';
  }

  @override
  String get lastSyncSummary => 'Last Sync Summary';

  @override
  String lastUsedArg1(Object? arg1) {
    return 'Last used: $arg1';
  }

  @override
  String lastWindowEndedArg1(Object? arg1) {
    return 'Last window ended $arg1';
  }

  @override
  String get laterStartSwitchedOffToo => 'later start switched off too.';

  @override
  String latestRunArg1(Object? arg1) {
    return 'Latest run · $arg1';
  }

  @override
  String get launchingDesktopAppsIsNotSupported =>
      'Launching desktop apps is not supported on this platform.';

  @override
  String get learnRoomNorms => 'Learn room norms';

  @override
  String get leave => 'Leave';

  @override
  String get leaveARedirectUriBlankTo =>
      'Leave a Redirect URI blank to use <public URL>/api/';

  @override
  String leaveArg1STeam(Object? arg1) {
    return 'Leave $arg1’s team?';
  }

  @override
  String get leaveAsTheDefaultUnlessYou =>
      'Leave as the default unless you customized BlueBubbles.';

  @override
  String get leaveTheTokenEmptyToKeep =>
      'Leave the token empty to keep the currently stored token.';

  @override
  String get leftJoinAgentRunsROn =>
      'LEFT JOIN agent_runs r ON r.user_id = u.id\n';

  @override
  String get leftJoinAgentRunsROn2 =>
      'LEFT JOIN agent_runs r ON r.agent_id = a.id\n';

  @override
  String get leftJoinArtifactsAOnA =>
      'LEFT JOIN artifacts a ON a.user_id = u.id\n';

  @override
  String letArg1ManageMe(Object? arg1) {
    return 'Let $arg1 manage me';
  }

  @override
  String letEveryoneInThisGroupTalk(Object? arg1) {
    return 'Let everyone in this group talk to $arg1.';
  }

  @override
  String get letItWorkWhileYouDon => 'Let it work\nwhile you don\'\'t.';

  @override
  String get letNeoagentClickTypeAndMove =>
      'Let NeoAgent click, type and move through your apps.';

  @override
  String get letNeoagentUnderstandWhatIsVisible =>
      'Let NeoAgent understand what is visible on your screen.';

  @override
  String get letSomeoneYouWorkWithDecide =>
      'Let someone you work with decide which tools your agent may ';

  @override
  String letThisPersonSendArg1A(Object? arg1) {
    return 'Let this person send $arg1 a one-to-one message.';
  }

  @override
  String letThisPersonTalkToArg1(Object? arg1) {
    return 'Let this person talk to $arg1 here, but not in private chats or other groups.';
  }

  @override
  String letThisPersonTalkToArg12(Object? arg1) {
    return 'Let this person talk to $arg1 in private chats and in any group they share.';
  }

  @override
  String levelArg1Arg2Arg3(Object? arg1, Object? arg2, Object? arg3) {
    return 'Level $arg1/$arg2$arg3';
  }

  @override
  String get limit20 => 'LIMIT 20';

  @override
  String get limit50 => 'LIMIT 50';

  @override
  String linkArg1(Object? arg1) {
    return 'Link $arg1';
  }

  @override
  String get linkCopied => 'Link copied';

  @override
  String get linkExpiresAfter => 'Link expires after';

  @override
  String get linkLifetimeHours => 'Link lifetime (hours)';

  @override
  String get linkLifetimeMustBeFrom1 =>
      'Link lifetime must be from 1 to 8760 hours.';

  @override
  String linkValidUntilArg1(Object? arg1) {
    return 'Link valid until $arg1.';
  }

  @override
  String get linkedSignInProviders => 'Linked sign-in providers';

  @override
  String get linuxApp => 'Linux app';

  @override
  String listedArg1(Object? arg1) {
    return 'Listed $arg1/';
  }

  @override
  String get listening => 'Listening';

  @override
  String get liveExecutionHistoryToolStepsAnd =>
      'Live execution history, tool steps, and responses.';

  @override
  String get liveModel => 'Live model';

  @override
  String get liveModelProvider => 'Live model provider';

  @override
  String get liveRun => 'Live run';

  @override
  String get liveVoice => 'Live voice';

  @override
  String get liveVoiceConnectionIsNotAvailable =>
      'Live voice connection is not available.';

  @override
  String get liveVoiceConnectionWasClosed =>
      'Live voice connection was closed.';

  @override
  String get liveVoiceDefaults => 'Live voice defaults';

  @override
  String get liveVoiceFailed => 'Live voice failed.';

  @override
  String get llmMemoryExportResponse => 'LLM memory export response';

  @override
  String get loadFailed => 'load failed';

  @override
  String get loadingExecutionDetails => 'Loading execution details...';

  @override
  String get loadingNeoagent => 'Loading NeoAgent';

  @override
  String get loadingRunFlow => 'Loading run flow…';

  @override
  String get localAndPrivateNetworkUrlsAre =>
      'Local and private-network URLs are supported when the NeoAgent server can reach them. Audio is never exposed to NeoAgent.';

  @override
  String get localApp => 'local app';

  @override
  String get localBackendInstallationIsNotAvailable =>
      'Local backend installation is not available on this platform.';

  @override
  String get localBaseImagePath => 'Local base image path';

  @override
  String get localComputerControlIsAvailableIn =>
      'Local computer control is available in the NeoAgent desktop app on macOS, Windows and Linux.';

  @override
  String get localComputerControlIsNotAvailable =>
      'Local computer control is not available here.';

  @override
  String get localModelsUrl => 'local models url';

  @override
  String get localNeoagentDiscoveryIsTemporarilyUnavailable =>
      'Local NeoAgent discovery is temporarily unavailable.';

  @override
  String get localPreferencesForTheNeoagentApplication =>
      'Local preferences for the NeoAgent application. Computer control always runs through the unified cloud computer.';

  @override
  String get localSetup => 'LOCAL SETUP';

  @override
  String get locationCityOrPlace => 'Location (city or place)';

  @override
  String get locationIsRequiredForWeatherEvent =>
      'Location is required for weather event triggers';

  @override
  String locationserviceInitializationFailedArg1(Object? arg1) {
    return 'LocationService initialization failed: $arg1';
  }

  @override
  String get logCopied => 'Log copied';

  @override
  String get loginPassword => 'Login password';

  @override
  String get logout => 'Logout';

  @override
  String get logs => 'Logs';

  @override
  String get logsCopied => 'Logs copied.';

  @override
  String get logsOnThisComputer => 'Logs on this computer';

  @override
  String get longLivedAccessToken => 'Long-Lived Access Token';

  @override
  String get longTermRecallStructuredFactsAnd =>
      'Long-term recall, structured facts, and knowledge graph.';

  @override
  String get lookedAtTheScreen => 'Looked at the screen';

  @override
  String get lookingOnThisComputerAndYour =>
      'Looking on this computer and your local network…';

  @override
  String get looksAheadAtTomorrowSMeetings =>
      'Looks ahead at tomorrow\'\'s meetings so nothing surprises you.';

  @override
  String get loopExecution => 'Loop execution';

  @override
  String get loopPaused => 'Loop paused';

  @override
  String get macOsX => 'mac os x';

  @override
  String get macosAccessibilityIsNotGrantedTo =>
      'macOS Accessibility is not granted to NeoAgent. Allow it in System Settings › Privacy & Security › Accessibility.';

  @override
  String get macosApp => 'macOS app';

  @override
  String get macosScreenRecordingIsNotGranted =>
      'macOS Screen Recording is not granted to NeoAgent. Allow it in System Settings › Privacy & Security › Screen Recording, then reopen NeoAgent.';

  @override
  String get mailServersThatNeedAPassword =>
      'Mail servers that need a password will refuse to send until a new ';

  @override
  String get main => 'Main';

  @override
  String get makeDefault => 'Make default';

  @override
  String get manage => 'Manage';

  @override
  String get manageYourAccountEmailTwoFactor =>
      'Manage your account email, two-factor authentication, and active sessions.';

  @override
  String get managedBy => 'Managed by';

  @override
  String get managerUsernameAsManagedBy =>
      '       manager.username AS managed_by,\n';

  @override
  String get managersCanHaveManagersOfTheir =>
      'Managers can have managers of their own (up to four levels). A ';

  @override
  String get managing => 'Managing';

  @override
  String get manualDestination => 'Manual destination';

  @override
  String get manualTrigger => 'Manual Trigger';

  @override
  String get masterPassword => 'Master password';

  @override
  String get matchThisDevice => 'Match this device';

  @override
  String get matchedAgainstTitleAndBody => 'Matched against title and body';

  @override
  String get matchesTheOldNeoagentMcpFlow =>
      'Matches the old NeoAgent MCP flow: URL plus auth method.';

  @override
  String get mcp => 'MCP';

  @override
  String get mcpServer => 'MCP server';

  @override
  String get mcpServer2 => 'MCP Server';

  @override
  String get mcpServerUrl => 'MCP Server URL';

  @override
  String get mcpServers => 'MCP servers';

  @override
  String get meantForSomeoneElse => 'Meant for someone else';

  @override
  String measuredModelCostArg1(Object? arg1) {
    return 'Measured model cost: $arg1';
  }

  @override
  String get memories => 'Memories';

  @override
  String get memory => 'Memory';

  @override
  String memoryArg1(Object? arg1) {
    return 'Memory: $arg1';
  }

  @override
  String get memoryInjected => 'Memory injected';

  @override
  String get mentionOrReplyOnly => 'Mention or reply only';

  @override
  String get mergedServerAndFlutterRuntimeLogs =>
      'Merged server and Flutter runtime logs for this app session.';

  @override
  String get messageBodyTemplateJson => 'Message body template (JSON)';

  @override
  String get messageNeedsAccess => 'Message needs access';

  @override
  String get messageTextField => 'Message text field';

  @override
  String get messaging => 'Messaging';

  @override
  String get messagingApiPushAndWebhookEvents =>
      'Messaging API push and webhook events';

  @override
  String get messagingConnectionNeedsAttention =>
      'Messaging connection needs attention';

  @override
  String get messagingConnections => 'Messaging Connections';

  @override
  String get messagingDelivery => 'Messaging delivery';

  @override
  String get messagingErrorPleaseTryAgain =>
      'Messaging error. Please try again.';

  @override
  String get microphoneCaptureStoppedUnexpectedlyTryAgain =>
      'Microphone capture stopped unexpectedly. Try again.';

  @override
  String microphoneErrorArg1(Object? arg1) {
    return 'Microphone error: $arg1';
  }

  @override
  String get microphoneMutedTapToUnmute => 'Microphone muted. Tap to unmute.';

  @override
  String get microphonePermissionIsRequiredForLive =>
      'Microphone permission is required for live voice.';

  @override
  String get microsoft365 => 'Microsoft 365';

  @override
  String get microsoftTeams => 'Microsoft Teams';

  @override
  String minimumContributionValueArg1(Object? arg1) {
    return 'Minimum contribution value: $arg1';
  }

  @override
  String mobileSetupFailedArg1(Object? arg1) {
    return 'Mobile setup failed.\n\n$arg1';
  }

  @override
  String mobileSetupFailedBecauseJavaIs(Object? arg1) {
    return 'Mobile setup failed because Java is not available on the machine running NeoAgent.\n\n$arg1';
  }

  @override
  String get mobileSetupFailedBecauseJavaIs2 =>
      'Mobile setup failed because Java is not available on the machine running NeoAgent. Install a JDK and try again.';

  @override
  String get mobileSetupFailedCheckThatAndroid =>
      'Mobile setup failed. Check that Android tooling is installed correctly and try again.';

  @override
  String modeArg1(Object? arg1) {
    return 'mode: $arg1';
  }

  @override
  String get modeLocksWhileARunIs => 'Mode locks while a run is active.';

  @override
  String get model => 'Model';

  @override
  String modelArg1(Object? arg1) {
    return 'Model: $arg1';
  }

  @override
  String get modelAvailability => 'Model availability';

  @override
  String get autoEnableNewModels => 'Enable new models automatically';

  @override
  String get autoEnableNewModelsHint =>
      'When off, models a provider adds later stay disabled until you enable them.';

  @override
  String get modelAvailabilitySaved => 'Model availability saved.';

  @override
  String get modelForThisSession => 'Model for this session';

  @override
  String get modelOverride => 'Model Override';

  @override
  String get modelPending => 'Model pending';

  @override
  String get modelTurn => 'Model turn';

  @override
  String get modelTurnCompleted => 'Model turn completed';

  @override
  String get modelTurnStarted => 'Model turn started';

  @override
  String get modelVisibilityHideShowList => 'model visibility hide show list';

  @override
  String get models => 'Models';

  @override
  String get modelsBehaviorVoiceAndWorkspace =>
      'Models, behavior, voice, and workspace';

  @override
  String get modelsBrowserVoiceDiagnostics =>
      'Models, browser, voice, diagnostics...';

  @override
  String get modelsRouting => 'Models & routing';

  @override
  String get monthly => 'Monthly';

  @override
  String get moreActions => 'More actions';

  @override
  String get morningBriefing => 'Morning briefing';

  @override
  String get mostUsedAgents => 'Most used agents';

  @override
  String mostUsedModelsInTheLast(Object? arg1) {
    return 'Most used models in the last $arg1.';
  }

  @override
  String get mouseKeyboard => 'Mouse & keyboard';

  @override
  String get mousemoveIsNotSupportedOnThis =>
      'mouseMove is not supported on this platform.';

  @override
  String get mustBeReachableOnThePublic =>
      'Must be reachable on the public internet -- local and ';

  @override
  String get n24Hours => '24 hours';

  @override
  String get n2faOrRecoveryCode => '2FA or recovery code';

  @override
  String get n2faRequiresSessionSecretToBe =>
      '2FA requires SESSION_SECRET to be configured on this NeoAgent deployment.';

  @override
  String get n30Days => '30 days';

  @override
  String get n365Days => '365 days';

  @override
  String get n4HourLimitTokens => '4-hour limit (tokens)';

  @override
  String get n4HourUsage => '4-hour usage';

  @override
  String n4hLimitArg1(Object? arg1) {
    return '4h limit $arg1';
  }

  @override
  String get n7DayUsage => '7-day usage';

  @override
  String get n7Days => '7 days';

  @override
  String get n90Days => '90 days';

  @override
  String get name => 'Name';

  @override
  String get nameNewSkillDescriptionDescribeWhat =>
      '---\nname: New Skill\ndescription: Describe what this skill does\n---\nWrite the instructions for this skill here.\n';

  @override
  String get nameOfWhoeverMadeIt => 'name of whoever made it.';

  @override
  String get nameOptional => 'Name (optional)';

  @override
  String get nativeAndWebhookChannels => 'Native and webhook channels';

  @override
  String get naturalBubbles => 'Natural bubbles';

  @override
  String get nearbyNeoagentServers => 'Nearby NeoAgent servers';

  @override
  String get needANewAccountRegister => 'Need a new account? Register';

  @override
  String get needAnIdea => 'Need an idea?';

  @override
  String needToReplyArg1ToSpeak(Object? arg1) {
    return 'Need to reply · $arg1% to speak';
  }

  @override
  String get needsAttention => 'Needs attention';

  @override
  String get needsInput => 'Needs input';

  @override
  String get neoagentApp => 'NeoAgent app';

  @override
  String neoagentArg1(Object? arg1) {
    return 'NeoAgent, $arg1';
  }

  @override
  String get neoagentAssistant => 'NeoAgent Assistant';

  @override
  String get neoagentCouldNotCheckTheAvailable =>
      'NeoAgent could not check the available backend runtime.';

  @override
  String get neoagentCouldNotFinishTheLocal =>
      'NeoAgent could not finish the local setup.';

  @override
  String neoagentCouldNotFinishTheLocal2(Object? arg1) {
    return 'NeoAgent could not finish the local setup. $arg1';
  }

  @override
  String get neoagentDebugInfo => 'NeoAgent debug info';

  @override
  String get neoagentDesktopInstaller => 'NeoAgent Desktop Installer';

  @override
  String get neoagentIsInstalledAndRunning =>
      'NeoAgent is installed and running.';

  @override
  String get neoagentIsNotInstalledOnThis =>
      'NeoAgent is not installed on this computer.';

  @override
  String get neoagentIsReady => 'NeoAgent is ready';

  @override
  String get neoagentIsStillWorkingOnA =>
      'NeoAgent is still working on tasks. Keep them running and get the results in chat, save them to resume later from Runs, or cancel them.';

  @override
  String get neoagentIsTurningYourDemonstrationInto =>
      'NeoAgent is turning your demonstration into an adaptable workflow.';

  @override
  String get neoagentIsWaitingWhileYouUse =>
      'NeoAgent is waiting while you use the desktop.';

  @override
  String get neoagentIsWorking => 'NeoAgent is working';

  @override
  String get neoagentLinuxComputer => 'NeoAgent Linux computer';

  @override
  String get neoagentNeedsADecision => 'NEOAGENT NEEDS A DECISION';

  @override
  String get neoagentNoReplyExampleCom => 'NeoAgent <no-reply@example.com>';

  @override
  String get neoagentRuntimeDownloadsRequireASecure =>
      'NeoAgent runtime downloads require a secure address.';

  @override
  String get neoagentServerAddress => 'NeoAgent server address';

  @override
  String get neoagentServiceEmailIsNotReady =>
      'NeoAgent service email is not ready. Ask the server operator to check the email environment settings.';

  @override
  String get neoagentSetupCouldNotFinish => 'NeoAgent setup could not finish.';

  @override
  String get neoagentUser => 'NeoAgent User';

  @override
  String get neoagentUsesThisComputerAutomaticallyAnd =>
      'NeoAgent uses this computer automatically and asks before it uses your screen, mouse, keyboard, files or command line.';

  @override
  String get neoagentUsesYourApproximateBackgroundLocation =>
      'NeoAgent uses your approximate background location to trigger geofence reminders (e.g. \"Remind me to buy milk when I walk past the supermarket\").\n\n';

  @override
  String get neoagentWorkspace => 'NeoAgent Workspace';

  @override
  String neodiagArg1Arg2(Object? arg1, Object? arg2) {
    return '[NeoDiag][$arg1] $arg2';
  }

  @override
  String neodiagArg1StackArg2(Object? arg1, Object? arg2) {
    return '[NeoDiag][$arg1][stack] $arg2';
  }

  @override
  String get neorecallBackendUrl => 'NeoRecall Backend URL';

  @override
  String get neorecallBackendUrlIsRequired =>
      'NeoRecall backend URL is required.';

  @override
  String get neorecallSetup => 'NeoRecall Setup';

  @override
  String get networkRequestFailed => 'network request failed';

  @override
  String get networkWriteRequests => 'Network Write Requests';

  @override
  String get neverCountsAgainstTheSharedUsage =>
      'never counts against the shared usage limits.';

  @override
  String get newAccountsConfirmTheirEmailAddress =>
      'New accounts confirm their email address before signing in.';

  @override
  String get newAccountsPerDay => 'New accounts per day';

  @override
  String get newChat => 'New chat';

  @override
  String newGroupsStayQuietUnlessSomeone(Object? arg1) {
    return 'New groups stay quiet unless someone tags $arg1, until you turn them on.';
  }

  @override
  String get newLink => 'New link';

  @override
  String get newPasswordsDoNotMatch => 'New passwords do not match.';

  @override
  String get newRecoveryCodes => 'New recovery codes';

  @override
  String get newSession => 'New session';

  @override
  String get newSessionN => 'New session (⌘N)';

  @override
  String get newSessionWithSameSetup => 'New session with same setup';

  @override
  String get newSkill => 'New skill';

  @override
  String get newSkill2 => 'New Skill';

  @override
  String get newThisWeek => 'New this week';

  @override
  String get newsDigest => 'News digest';

  @override
  String nextRetryArg1(Object? arg1) {
    return 'Next retry: $arg1';
  }

  @override
  String get nextcloudLoginFlow => 'Nextcloud Login Flow';

  @override
  String get nextcloudSetup => 'Nextcloud Setup';

  @override
  String get nextcloudTalk => 'Nextcloud Talk';

  @override
  String get nextcloudUrl => 'Nextcloud URL';

  @override
  String get nextcloudUrlIsRequired => 'Nextcloud URL is required.';

  @override
  String get nickname => 'Nickname';

  @override
  String get noAccountsConnectedYet => 'No accounts connected yet.';

  @override
  String get noAccountsFound => 'No accounts found.';

  @override
  String get noActiveSessionsFound => 'No active sessions found.';

  @override
  String get noAgentsYet => 'No agents yet';

  @override
  String get noAiProviderIsConfiguredSo =>
      'No AI provider is configured, so chat and messaging ';

  @override
  String get noArguments => '(no arguments)';

  @override
  String get noAuth => 'No auth';

  @override
  String get noBindingsYet => 'No bindings yet.';

  @override
  String get noChangesYet => 'No changes yet';

  @override
  String get noChannelsFound => 'No channels found';

  @override
  String get noCloudComputerSlotIsFree =>
      'No cloud-computer slot is free right now. Try again in a moment.';

  @override
  String get noCoreMemoryEntriesYet => 'No core memory entries yet.';

  @override
  String get noDescription => 'No description';

  @override
  String get noDesktopDisplaysAreCurrentlyAvailable =>
      'No desktop displays are currently available.';

  @override
  String get noDetailAvailable => 'No detail available';

  @override
  String get noDetailedSyncSummaryYet => 'No detailed sync summary yet.';

  @override
  String get noDetailsCaptured => 'No details captured.';

  @override
  String get noEmailLinked => 'No email linked';

  @override
  String get noExternalSignInProvidersLinked =>
      'No external sign-in providers linked.';

  @override
  String get noGroupMessagesYet => 'No group messages yet';

  @override
  String get noGroupSpecificPeopleAddedYet =>
      'No group-specific people added yet.';

  @override
  String get noGroupsAddedYet => 'No groups added yet.';

  @override
  String noGroupsFoundYetAfterArg1(Object? arg1) {
    return 'No groups found yet. After $arg1 sees a group message, use Find recent chats and they will show up here.';
  }

  @override
  String noGroupsFoundYetAfterArg12(Object? arg1) {
    return 'No groups found yet. After $arg1 sees a group message, use Find recent chats.';
  }

  @override
  String get noHealthDataPayloadReturned => 'No health data payload returned.';

  @override
  String get noHealthSamplesStoredYet => 'No health samples stored yet.';

  @override
  String get noHttpClientImplementationForThis =>
      'No HTTP client implementation for this platform.';

  @override
  String get noInputOrOutputWasRecorded =>
      'No input or output was recorded for this step.';

  @override
  String get noIntegrationsMatchThisSearch =>
      'No integrations match this search.';

  @override
  String get noLimit => 'No limit';

  @override
  String get noLocalPasswordIsSetYet =>
      'No local password is set yet. Create one to enable username/password sign-in.';

  @override
  String get noLogEntries => 'No log entries.';

  @override
  String get noMatchingSettings => 'No matching settings';

  @override
  String get noMcpServersMatchThisSearch => 'No MCP servers match this search.';

  @override
  String get noMemoryEntriesFound => 'No memory entries found.';

  @override
  String get noMemorySync => 'No memory sync';

  @override
  String get importPastEmailsIntoMemoryHint =>
      'Reads the last 12 months of important and sent mail once, so the agent knows your contacts and projects.';

  @override
  String get emailMemory => 'Email memory';

  @override
  String get importNow => 'Import now';

  @override
  String get importOnConnect => 'Import past mail when connecting an account';

  @override
  String get sweepStarting => 'Getting ready…';

  @override
  String sweepReadingProgress(int done, int total) {
    return 'Reading emails · $done of $total';
  }

  @override
  String sweepReadingFound(int count) {
    return 'Reading emails · $count found';
  }

  @override
  String sweepLearningProgress(int done, int total) {
    return 'Learning from emails · $done of $total';
  }

  @override
  String sweepLastImport(int emails, int memories) {
    return 'Last import: $emails emails · $memories new memories';
  }

  @override
  String get sweepNothingNew => 'No new emails to import';

  @override
  String sweepFailed(String error) {
    return 'Import failed: $error';
  }

  @override
  String noModelMatchesArg1(Object? arg1) {
    return 'No model matches \"$arg1\".';
  }

  @override
  String get noModelRequestWasRecordedFor =>
      'No model request was recorded for this run.';

  @override
  String get noModelsDiscoveredYet => 'No models discovered yet';

  @override
  String get noModelsSelected => 'No models selected';

  @override
  String get noModelsYet => 'No models yet';

  @override
  String get noNeoagentAccountIsLinkedTo =>
      'no neoagent account is linked to this provider';

  @override
  String get noNeoagentBackendRuntimeIsAvailable =>
      'No NeoAgent backend runtime is available for this computer.';

  @override
  String get noNetworkConnection => 'No network connection';

  @override
  String get noNetworkConnectionConnectToKeep =>
      'No network connection. Connect to keep using NeoAgent.';

  @override
  String get noNetworkConnectionReconnectToCheck =>
      'No network connection. Reconnect to check for updates.';

  @override
  String get noOne => 'No one';

  @override
  String get noOneAddedYet => 'No one added yet.';

  @override
  String get noOneCanMessage => 'No one can message';

  @override
  String get noOtherNeoagentServerWasFound =>
      'No other NeoAgent server was found. You can search again or enter an address manually.';

  @override
  String get noPeopleAddedYet => 'No people added yet.';

  @override
  String get noPlatformsMatch => 'No platforms match';

  @override
  String get noProvidersAreAvailableToConfigure =>
      'No providers are available to configure yet.';

  @override
  String get noRecentChannelActivity => 'No recent channel activity';

  @override
  String noResultsForArg1(Object? arg1) {
    return 'No results for \"$arg1\"';
  }

  @override
  String get noRunsInThisRange => 'No runs in this range.';

  @override
  String get noRunsMatchTheseFilters => 'No runs match these filters';

  @override
  String get noRunsYet => 'No runs yet';

  @override
  String get noRunsYet2 => 'No runs yet.';

  @override
  String get noSecurityKeyWasProvided => 'No security key was provided.';

  @override
  String get noServerUrlSet => 'No server URL set';

  @override
  String get noSessionMatchesThatSearch => 'No session matches that search.';

  @override
  String get noSessionsYet => 'No sessions yet';

  @override
  String get noSkillsMatchTheseFilters => 'No skills match these filters.';

  @override
  String get noStepsWereRecordedForThis =>
      'No steps were recorded for this run.';

  @override
  String get noSummaryAvailable => 'No summary available.';

  @override
  String noToolMatchesArg1(Object? arg1) {
    return 'No tool matches \"$arg1\".';
  }

  @override
  String get noUsageYet => 'No usage yet.';

  @override
  String get noVerifiedNeoagentBackendRuntimeIs =>
      'No verified NeoAgent backend runtime is available yet.';

  @override
  String get nobodyCanUseItAnyMore =>
      'Nobody can use it any more. People who already joined ';

  @override
  String get none => 'None';

  @override
  String get notApprovedYet => 'not approved yet';

  @override
  String get notAuthenticated => 'not authenticated';

  @override
  String get notCheckedYet => 'Not checked yet';

  @override
  String get notConfigured => 'Not configured';

  @override
  String get notConnected => 'Not connected';

  @override
  String get notConnected2 => 'Not Connected';

  @override
  String get notInstalled => 'Not installed';

  @override
  String get notNeeded => 'Not needed';

  @override
  String get notNeededEnough => 'Not needed enough';

  @override
  String get notNow => 'Not now';

  @override
  String get dontAskAgain => 'Don\'t ask again';

  @override
  String get notNow2 => 'Not Now';

  @override
  String get notSet => 'Not set';

  @override
  String get notSetUp => 'Not set up';

  @override
  String get notTheSameAsAdmin => 'Not the same as admin';

  @override
  String get nothingFound => 'Nothing found';

  @override
  String get nothingHereYet => 'Nothing here yet.';

  @override
  String get nothingMatches => 'Nothing matches';

  @override
  String get nothingStoredYet => 'Nothing stored yet.';

  @override
  String get notionSlackFigmaGithubSpotifyTrello =>
      'Notion, Slack, Figma, GitHub, Spotify, Trello';

  @override
  String get nvidiaNim => 'NVIDIA NIM';

  @override
  String get oauthClientId => 'OAuth Client ID';

  @override
  String get oauthClientIdSecretRedirectApi =>
      'oauth client id secret redirect api key';

  @override
  String get oauthClientIdSecretRedirectGmail =>
      'oauth client id secret redirect gmail calendar drive';

  @override
  String get oauthLaunchIsNotSupportedOn =>
      'OAuth launch is not supported on this platform.';

  @override
  String get oauthOutlookTenantClientIdSecret =>
      'oauth outlook tenant client id secret';

  @override
  String get oauthToken => 'OAuth token';

  @override
  String get oauthWithPkce => 'OAuth with PKCE';

  @override
  String ofArg1(Object? arg1) {
    return 'of $arg1';
  }

  @override
  String get ofItsOwnItIsNever =>
      'of its own. It is never shown again after saving.';

  @override
  String get off => 'Off';

  @override
  String get on => 'On';

  @override
  String get onASignedInAndroidDevice =>
      'On a signed-in phone, open Settings › Sign-in & security, tap Scan login QR and approve the login.';

  @override
  String get onByDefaultForNewGroups => 'On by default for new groups';

  @override
  String get onDemand => 'On Demand';

  @override
  String onForArg1OfArg2Groups(Object? arg1, Object? arg2) {
    return 'On for $arg1 of $arg2 groups';
  }

  @override
  String get onTheyCanJoinAgainOnly =>
      'on. They can join again only with a new invite link.';

  @override
  String get onYourOwnTheDefault => 'On your own (the default)';

  @override
  String get once => 'Once';

  @override
  String get oneIsSavedOtherChangesIn =>
      'one is saved. Other changes in this form are saved too.';

  @override
  String get oneOrMoreAccountsExpiredReconnect =>
      'One or more accounts expired. Reconnect the affected account to restore tool access.';

  @override
  String get oneRuntimeControlsPersonaGroupTurn =>
      'One runtime controls persona, group turn-taking, room memory, norms, Theory of Mind, and delivery.';

  @override
  String get oneTimeRun => 'One-time run';

  @override
  String get onlyApkOrApksFilesCan =>
      'Only .apk or .apks files can be installed.';

  @override
  String get onlyInThisGroup => 'Only in this group';

  @override
  String get onlyNeededIfTheServiceAsks =>
      'Only needed if the service asks for extra HTTP headers.';

  @override
  String get onlyNeededIfYouWantTo =>
      'Only needed if you want to reshape the outgoing payload.';

  @override
  String get onlyTheyCanChangeIt => 'Only they can change it.';

  @override
  String get open => 'Open';

  @override
  String get openAccountSettingsOnASigned =>
      'On a signed-in phone, open Settings › Sign-in & security, tap Scan login QR, scan this code and approve the login.';

  @override
  String get openComputer => 'Open computer';

  @override
  String get openDashboard => 'Open dashboard';

  @override
  String get openFolder => 'Open folder…';

  @override
  String get openInWorkbench => 'Open in workbench';

  @override
  String openNeoagentAndReconnectArg1To(Object? arg1) {
    return 'Open NeoAgent and reconnect $arg1 to restore messaging.';
  }

  @override
  String get openTimeSettings => 'Open time settings';

  @override
  String get openToAnyone => 'Open to anyone';

  @override
  String get openTrello => 'Open Trello';

  @override
  String get openVoiceAssistant => 'Open voice assistant';

  @override
  String get openWiFiSettings => 'Open Wi-Fi settings';

  @override
  String get openWithTheDefaultApp => 'Open with the default app';

  @override
  String get openaiCodex => 'OpenAI Codex';

  @override
  String get openaiCompatible => 'openai compatible';

  @override
  String get openaiCompatibleEndpointYourOwnServer =>
      'OpenAI-compatible endpoint (your own server, or another ';

  @override
  String openedArg1(Object? arg1) {
    return 'Opened $arg1';
  }

  @override
  String get openingDesktopUrlsIsNotSupported =>
      'Opening desktop URLs is not supported on this platform.';

  @override
  String get openingYourSavedDesktop => 'Opening your saved desktop.';

  @override
  String get openingYourSavedDesktopNormalStarts =>
      'Opening your saved desktop. Normal starts take less than 10 seconds.';

  @override
  String get optionalExtraSecretIfYouProtect =>
      'Optional extra secret if you protect the inbound webhook.';

  @override
  String get optionalOverrideIfTheWebhookUrl =>
      'Optional override if the webhook URL is not enough.';

  @override
  String get optionalSecretToVerifyIncomingChat =>
      'Optional secret to verify incoming Chat events.';

  @override
  String get optionalSecretToVerifyIncomingEvents =>
      'Optional secret to verify incoming events.';

  @override
  String get optionalSecretToVerifyIncomingImessage =>
      'Optional secret to verify incoming iMessage events.';

  @override
  String get optionalSecretToVerifyIncomingLine =>
      'Optional secret to verify incoming LINE events.';

  @override
  String get optionalSecretToVerifyIncomingMattermost =>
      'Optional secret to verify incoming Mattermost events.';

  @override
  String get optionalSecretToVerifyIncomingTeams =>
      'Optional secret to verify incoming Teams events.';

  @override
  String get optionalTheAgentAlreadyHasIts =>
      'Optional. The agent already has its own personality. Anything you add about tone is layered on top of it, so you never have to define one.';

  @override
  String get optionalWhenSetItIsUsed =>
      'Optional. When set, it is used instead of the URL.';

  @override
  String get orAnswerInYourOwnWords => 'Or answer in your own words';

  @override
  String get orBuildYourOwnTask => 'Or build your own routine';

  @override
  String get orContinueWith => 'or continue with';

  @override
  String get orFiles => 'or files.';

  @override
  String get orderByBytesDesc => 'ORDER BY bytes DESC';

  @override
  String get orderByDayDesc => 'ORDER BY day DESC';

  @override
  String get orderByIcLastConnectedAt => 'ORDER BY ic.last_connected_at DESC\n';

  @override
  String get orderByManagerUsernameManagedUsername =>
      'ORDER BY manager.username, managed.username';

  @override
  String get orderByRCreatedAtDesc => 'ORDER BY r.created_at DESC\n';

  @override
  String get orderByRunsDesc => 'ORDER BY runs DESC\n';

  @override
  String get orderBySLastSeenAt => 'ORDER BY s.last_seen_at DESC\n';

  @override
  String get originNotAllowed => 'origin not allowed';

  @override
  String get outgoingMessage => 'Outgoing message';

  @override
  String get outgoingWebhookUrl => 'Outgoing webhook URL';

  @override
  String get outlookEmailReceived => 'Outlook Email Received';

  @override
  String get overwriteBehaviorNotesFromTheImport =>
      'Overwrite behavior notes from the import.';

  @override
  String get ownModel => 'own model';

  @override
  String get packageName => 'Package name';

  @override
  String get pairWithQrCode => 'Pair with QR code';

  @override
  String get password => 'Password';

  @override
  String get password2faAndActiveSessions =>
      'Password, 2FA, and active sessions';

  @override
  String get passwordCreated => 'Password created.';

  @override
  String get passwordIsTooWeak => 'password is too weak';

  @override
  String get passwordMin8 => 'password min 8';

  @override
  String get passwordOrApiKey => 'Password or API key';

  @override
  String passwordStrengthArg1(Object? arg1) {
    return 'Password strength: $arg1';
  }

  @override
  String get passwordsDoNotMatch => 'Passwords do not match.';

  @override
  String get pasteAKey => 'Paste a key.';

  @override
  String pasteANewKeyToReplace(Object? arg1) {
    return 'Paste a new key to replace $arg1';
  }

  @override
  String get pasteTheKey => 'Paste the key';

  @override
  String get pasteYourAccountToken => 'Paste your account token';

  @override
  String pasteYourArg1ApiKeyBelow(Object? arg1) {
    return 'Paste your $arg1 API key below. It\'\'s ';
  }

  @override
  String get pathMustStayInsideNeoagentWorkspace =>
      'Path must stay inside NeoAgent Workspace.';

  @override
  String get pathMustStayInsideTheWorkspace =>
      'Path must stay inside the workspace folder.';

  @override
  String get pauseLiveUpdates => 'Pause live updates';

  @override
  String get pauseTaskLoop => 'Pause routine loop';

  @override
  String get paused => 'Paused';

  @override
  String peakArg1(Object? arg1) {
    return 'peak $arg1';
  }

  @override
  String get peopleInPrivateChats => 'People in private chats';

  @override
  String get perAccountRateLimits => 'Per-account rate limits';

  @override
  String get perCategoryPermissions => 'Per-category permissions';

  @override
  String get perToolPermissionPoliciesApprovalGates =>
      'Per-tool permission policies, approval gates, and process isolation for shell execution.';

  @override
  String permissionRequiredArg1(Object? arg1) {
    return 'Permission required: $arg1';
  }

  @override
  String get permissionsNeeded => 'Permissions needed';

  @override
  String get permissionsToolPermissionsNobodyElseCan =>
      'Permissions. Nobody else can change that.';

  @override
  String get personOrChat => 'Person or chat';

  @override
  String get personaBehaviorNotes => 'Persona behavior notes';

  @override
  String get personalAccessTokenForTheMattermost =>
      'Personal access token for the Mattermost bot.';

  @override
  String get personalChannelsAndDirectSupportSurfaces =>
      'Personal channels and direct support surfaces.';

  @override
  String get personalSelfChat => 'Personal self-chat';

  @override
  String get phoneNumber => 'Phone number';

  @override
  String get pickARunFromTheList =>
      'Pick a run from the list to see its steps.';

  @override
  String get pickARunFromTheList2 =>
      'Pick a run from the list on the left to explore its flow.';

  @override
  String pickFromRecentArg1ChatsOr(Object? arg1) {
    return 'Pick from recent $arg1 chats, or add a person or group yourself.';
  }

  @override
  String pickHowArg1UsesThisAccount(Object? arg1) {
    return 'Pick how $arg1 uses this account.';
  }

  @override
  String get pickOneToFillInThe =>
      'Pick one to fill in the routine. You can tweak everything afterwards.';

  @override
  String get picksUpWhereYouLeftOff => 'Picks up where you left off';

  @override
  String get plan => 'Plan';

  @override
  String get planning => 'Planning';

  @override
  String get platform => 'Platform';

  @override
  String platformArg1Arg2(Object? arg1, Object? arg2) {
    return 'Platform $arg1$arg2';
  }

  @override
  String get pleaseChooseASchedule => 'Please choose a schedule.';

  @override
  String get pleaseEnterAFilename => 'Please enter a filename.';

  @override
  String get pleaseEnterAKey => 'Please enter a key.';

  @override
  String get pleaseEnterAPrompt => 'Please enter a prompt.';

  @override
  String get pleaseEnterATaskName => 'Please enter a routine name.';

  @override
  String get pleaseEnterTheMemoryContent => 'Please enter the memory content.';

  @override
  String get pleaseEnterWhenTheTaskShould =>
      'Please enter when the routine should run.';

  @override
  String get pleaseSelectAnAccountOrEnter =>
      'Please select an account or enter a valid connection ID.';

  @override
  String get pointNeoagentAtAnyOpenaiCompatible =>
      'Point NeoAgent at any OpenAI-compatible Chat Completions ';

  @override
  String get pointTheCameraAtTheCode =>
      'Point the camera at the code shown on the signed-out device. Approval stays on this phone.';

  @override
  String get port => 'Port';

  @override
  String get portNodeEnvPublicUrlTrust =>
      'port node_env public url trust proxy secure cookies deployment';

  @override
  String get premiumAutomationWithScheduleAndIntegration =>
      'Premium automation with schedule and integration triggers.';

  @override
  String get prepareQrCode => 'Prepare QR code';

  @override
  String get preparingNeoagent => 'Preparing NeoAgent…';

  @override
  String get preparingNeoagent2 => 'Preparing NeoAgent';

  @override
  String get pressAndHoldForQuickCapture => 'Press and hold for quick capture';

  @override
  String get pressKeysIsNotSupportedOn =>
      'press keys is not supported on this platform.';

  @override
  String pressedArg1(Object? arg1) {
    return 'Pressed $arg1';
  }

  @override
  String get priceUnknown => 'Price unknown';

  @override
  String get primaryDisplay => 'Primary Display';

  @override
  String get privateChat => 'Private chat';

  @override
  String get privateChats => 'Private chats';

  @override
  String get privateChats2 => 'private chats';

  @override
  String privateChatsArg1(Object? arg1) {
    return 'Private chats: $arg1';
  }

  @override
  String privateChatsArg1GroupsArg2(Object? arg1, Object? arg2) {
    return 'Private chats $arg1 · groups $arg2';
  }

  @override
  String get privateChatsOnly => 'Private chats only';

  @override
  String get privateNetworkAddressesArenTAllowed =>
      'private network addresses aren\'\'t allowed.';

  @override
  String get profileEmailAndPersonalData => 'Profile, email, and personal data';

  @override
  String get promptBeforeNeoagentStaysResidentIn =>
      'Prompt before NeoAgent stays resident in the system tray.';

  @override
  String promptCacheArg1CachedTokens(Object? arg1) {
    return 'Prompt cache: $arg1 cached tokens ';
  }

  @override
  String get promptCopied => 'Prompt copied.';

  @override
  String get promptOrSchedule => 'prompt or schedule.';

  @override
  String get promptToPasteIntoAnotherAi => 'Prompt to paste into another AI';

  @override
  String get providerLinkingCouldNotBeStarted =>
      'Provider linking could not be started.';

  @override
  String get providerSignInCouldNotBe =>
      'Provider sign-in could not be started.';

  @override
  String get providers => 'Providers';

  @override
  String get providersEachAccountCanStillPick =>
      'Providers; each account can still pick its own model in Settings. ';

  @override
  String get providersIntegrationsVoiceAndOptionalCapabilities =>
      'Providers, integrations, voice, and optional capabilities can be completed from Settings at any time.';

  @override
  String get publicIssueAndPullRequestThreads =>
      'Public issue and pull request threads, answered only for approved people.';

  @override
  String get publicUrl => 'Public URL';

  @override
  String get publicUrlAndAllowedOrigins => 'Public URL and allowed origins';

  @override
  String get publicUrlOverride => 'Public URL override';

  @override
  String get pullsTogetherTheDayAhead => 'Pulls together the day ahead';

  @override
  String get pushToTalk => 'Push-to-talk';

  @override
  String get qrBasedPhoneLinking => 'QR-based phone linking';

  @override
  String get qrLoginCompletedButNeoagentCould =>
      'QR login completed, but NeoAgent could not keep the session. Please try again.';

  @override
  String get qrLoginCouldNotBeStarted => 'QR login could not be started.';

  @override
  String get qrLoginRequestHasExpired => 'qr login request has expired';

  @override
  String get qrLoginRequestWasNotFound => 'qr login request was not found';

  @override
  String get qrPairing => 'QR Pairing';

  @override
  String get queriesRunAnythingThatWritesIs =>
      'queries run; anything that writes is rejected.';

  @override
  String get queryFilter => 'Query / Filter';

  @override
  String queuedAsSteeringForTheCurrent(Object? arg1) {
    return 'Queued as steering for the current run: $arg1';
  }

  @override
  String get quickstart => 'Quickstart';

  @override
  String get quit => 'Quit';

  @override
  String get rErrorRCreatedAt => '       r.error, r.created_at\n';

  @override
  String get rainStartWindAlert => 'rain_start, wind_alert';

  @override
  String get ranAScriptInThePage => 'Ran a script in the page';

  @override
  String ranArg1(Object? arg1) {
    return 'Ran $arg1';
  }

  @override
  String get rateLimits => 'Rate limits';

  @override
  String get readAnArtifact => 'Read an artifact';

  @override
  String get readAndEditFilesInsideYour =>
      'Read and edit files inside your NeoAgent Workspace folder.';

  @override
  String readArg1(Object? arg1) {
    return 'Read $arg1';
  }

  @override
  String get readError => 'Read error';

  @override
  String get readFiles => 'Read files';

  @override
  String get readOnly => 'Read Only';

  @override
  String get readTheFolderAndSummarizeThe =>
      'Read the folder and summarize the stack, entry points and how to run it.';

  @override
  String get readThePage => 'Read the page';

  @override
  String get readTheUiTree => 'Read the UI tree';

  @override
  String get readWrite => 'Read / Write';

  @override
  String get readsStepsHeartRateSleepExercise =>
      'Reads steps, heart rate, sleep, exercise, and weight.';

  @override
  String get ready => 'Ready';

  @override
  String get readyForFirstTimeSetup => 'Ready for first-time setup';

  @override
  String get readyToConnect => 'Ready to connect';

  @override
  String get recentChannelActivity => 'Recent Channel Activity';

  @override
  String get recentChats => 'Recent chats';

  @override
  String get recentDecisions => 'Recent decisions';

  @override
  String get recentFailedRuns => 'Recent failed runs';

  @override
  String get recentGroupDecisions => 'Recent group decisions';

  @override
  String get recentRuns => 'Recent runs';

  @override
  String recentRunsTakeAboutArg1(Object? arg1) {
    return 'Recent runs take about $arg1, ';
  }

  @override
  String get recentServerOutputNewestFirst =>
      'Recent server output, newest first.';

  @override
  String get recentUsage4Hours => 'Recent Usage (4 Hours)';

  @override
  String get recents => 'Recents';

  @override
  String get recipientField => 'Recipient field';

  @override
  String get reconnectOrFinishSetup => 'Reconnect or finish setup';

  @override
  String get reconnectingThisDevice => 'Reconnecting this device…';

  @override
  String get recurring => 'Recurring';

  @override
  String get redirectUri => 'Redirect URI';

  @override
  String get redoOnboarding => 'Redo onboarding';

  @override
  String get refresh => 'Refresh';

  @override
  String get refreshCode => 'Refresh code';

  @override
  String get refreshNow => 'Refresh now';

  @override
  String get refreshTheAndroidScreenToTry =>
      'Refresh the Android screen to try again.';

  @override
  String get refuseToSendUnlessTheConnection =>
      'Refuse to send unless the connection upgrades to TLS.';

  @override
  String registerArg1ForTheAssistantSummon(Object? arg1) {
    return 'Register $arg1 for the assistant summon flow.';
  }

  @override
  String get registrationIsClosed => 'registration is closed';

  @override
  String get registrationRegisterNewAccountsAllowSignup =>
      'registration register new accounts allow signup';

  @override
  String get rejectInvalidTlsCertificates => 'Reject invalid TLS certificates';

  @override
  String get releaseChannel => 'Release channel';

  @override
  String get releaseCommitBranchNode => 'release commit branch node';

  @override
  String get releaseWhenYouAreDone => 'Release when you are done.';

  @override
  String get reloadNow => 'Reload now';

  @override
  String get rememberThisChoice => 'Remember this choice';

  @override
  String get remove => 'Remove';

  @override
  String removeArg1AndItsRecordedSteps(Object? arg1) {
    return 'Remove \"$arg1\" and its recorded steps from the run history?';
  }

  @override
  String removeArg1FromCoreMemory(Object? arg1) {
    return 'Remove \"$arg1\" from core memory.';
  }

  @override
  String removeArg1Key(Object? arg1) {
    return 'Remove $arg1 key?';
  }

  @override
  String get removeEraseGdprUser => 'remove erase gdpr user';

  @override
  String get removeSmtpPassword => 'Remove SMTP password';

  @override
  String get removeTheSmtpPassword => 'Remove the SMTP password?';

  @override
  String get rename => 'Rename';

  @override
  String get renameSecurityKey => 'Rename security key';

  @override
  String get renameSession => 'Rename session';

  @override
  String get repairAndRetry => 'Repair and retry';

  @override
  String get repairDesktop => 'Repair desktop';

  @override
  String get repeat => 'Repeat';

  @override
  String get repliesWhenTagged => 'Replies when tagged';

  @override
  String get replyToAddress => 'Reply-To address';

  @override
  String replyToArg1(Object? arg1) {
    return 'Reply to $arg1';
  }

  @override
  String get repositoryMustBeInTheFormat =>
      'Repository must be in the format owner/repo.';

  @override
  String get reproduceTheBugIDescribeFind =>
      'Reproduce the bug I describe, find the root cause and fix it with a regression test.';

  @override
  String requestFailedWithHttpArg1(Object? arg1) {
    return 'request failed with http $arg1';
  }

  @override
  String requestFailedWithHttpArg12(Object? arg1) {
    return 'Request failed with HTTP $arg1';
  }

  @override
  String get requestPermissions => 'Request permissions';

  @override
  String requestToArg1FailedBeforeThe(Object? arg1) {
    return 'Request to $arg1 failed before the backend responded.';
  }

  @override
  String requestedArg1(Object? arg1) {
    return 'Requested $arg1';
  }

  @override
  String get requireStarttls => 'Require STARTTLS';

  @override
  String get requiredBehindHttpsOrATls =>
      'Required behind HTTPS or a TLS proxy. Applies after a server ';

  @override
  String get requiredExampleBerlinDe => 'Required. Example: Berlin, DE';

  @override
  String get requiredFormatOwnerRepo => 'Required. Format: owner/repo';

  @override
  String get reserveAssistantHotkey => 'Reserve assistant hotkey';

  @override
  String get reset => 'Reset';

  @override
  String get resetPassword => 'Reset password';

  @override
  String get resetView => 'Reset view';

  @override
  String get responsibilities => 'Responsibilities';

  @override
  String get restart => 'Restart';

  @override
  String get restartToFinishTheUpdate => ' Restart to finish the update.';

  @override
  String get restoringThePreviousNeoagentRuntime =>
      'Restoring the previous NeoAgent runtime';

  @override
  String get result => 'Result';

  @override
  String get resultDelivery => 'Result Delivery';

  @override
  String get resultOneClickAddsOneYou =>
      'result. One click adds one; you can edit it later.';

  @override
  String get results => 'Results';

  @override
  String get retry => 'Retry';

  @override
  String reusableUsedArg1(Object? arg1) {
    return 'Reusable · used $arg1×';
  }

  @override
  String get reviewUncommittedChanges => 'Review uncommitted changes';

  @override
  String get revoke => 'Revoke';

  @override
  String revokeAdminWithNeoagentAdminRevoke(Object? arg1) {
    return 'Revoke admin with `neoagent admin revoke $arg1` first';
  }

  @override
  String get revokeThisLink => 'Revoke this link?';

  @override
  String roomBatchWindowArg1Ms(Object? arg1) {
    return 'Room batch window: $arg1 ms';
  }

  @override
  String get rotateToContinue => 'Rotate to continue';

  @override
  String get roundSumAByteSize1048576 =>
      '       ROUND(SUM(a.byte_size) / 1048576.0, 2) AS mb\n';

  @override
  String get rowsAddALimitOrA =>
      'rows. Add a LIMIT or a narrower WHERE clause to see ';

  @override
  String get rule => 'Rule';

  @override
  String get run => 'Run';

  @override
  String get runArbitraryCommandsOnYourMachine =>
      'Run arbitrary commands on your machine or VM.';

  @override
  String get runAt => 'Run At';

  @override
  String get runCompleted => 'Run completed';

  @override
  String get runFailed => 'Run failed';

  @override
  String get runGitDiffReviewTheUncommitted =>
      'Run git diff, review the uncommitted changes for bugs and style issues, and summarize what you find.';

  @override
  String get runNotFound => 'Run not found';

  @override
  String get runNow => 'Run Now';

  @override
  String get runOnInboundPersonalWhatsappMessages =>
      'Run on inbound personal WhatsApp messages.';

  @override
  String get runQuery => 'Run query';

  @override
  String get runShellCommandsOrInstallApps =>
      'Run shell commands or install apps on your Android device.';

  @override
  String get runStarted => 'Run started';

  @override
  String get runStatus => 'Run status';

  @override
  String get runStopped => 'Run stopped';

  @override
  String get runTerminalCommandsAndOpenApps =>
      'Run terminal commands and open apps or web pages.';

  @override
  String get runThisServerAccountsUpdatesProviders =>
      'Run this server: accounts, updates, providers, configuration ';

  @override
  String get runWhenAMatchingGmailMessage =>
      'Run when a matching Gmail message arrives.';

  @override
  String get runWhenAMatchingOutlookEmail =>
      'Run when a matching Outlook email arrives.';

  @override
  String get runWhenANewIssueMatching =>
      'Run when a new issue matching your filters is opened in a repository.';

  @override
  String get runWhenANewNeorecallMemoryMatches =>
      'Run when a new NeoRecall memory matching your filters is created.';

  @override
  String get runWhenANotificationArrivesOn =>
      'Run when a notification arrives on your device.';

  @override
  String get runWhenASlackMessageMatches =>
      'Run when a Slack message matches the selected scope.';

  @override
  String get runWhenATeamsChatMessage =>
      'Run when a Teams chat message matches the selected scope.';

  @override
  String get runWhenConfiguredWeatherEventsAre =>
      'Run when configured weather events are forecast for a location.';

  @override
  String get runWhileAnyModelIsSwitched =>
      'run. While any model is switched off, models that providers add ';

  @override
  String get running => 'Running';

  @override
  String runningArg1(Object? arg1) {
    return 'Running $arg1';
  }

  @override
  String get runningTask => 'Running task';

  @override
  String get runningTool => 'Running tool';

  @override
  String get runs => 'Runs';

  @override
  String get runsEveryDayAtTheSelected =>
      'Runs every day at the selected time.';

  @override
  String get runsFourTimesPerHour => 'Runs four times per hour.';

  @override
  String get runsMessagesMemoriesIntegrationsFilesAnd =>
      '— runs, messages, memories, integrations, files and ';

  @override
  String get runsMessagesMemoriesIntegrationsFilesAnd2 =>
      'runs, messages, memories, integrations, files and sessions. ';

  @override
  String get runsMondayThroughFriday => 'Runs Monday through Friday.';

  @override
  String get runsOnSelectedWeekdays => 'Runs on selected weekdays.';

  @override
  String get runsOncePerHour => 'Runs once per hour.';

  @override
  String get runsOncePerMonthOnThe =>
      'Runs once per month on the selected day.';

  @override
  String get runsOnlyWhenYouPressRun => 'Runs only when you press Run Now.';

  @override
  String get runsPerDay => 'Runs per day';

  @override
  String get runsPerDay30Days => 'Runs per day (30 days)';

  @override
  String get runsThatCompleted => 'Runs that completed';

  @override
  String get runsThisWeek => 'Runs this week';

  @override
  String get runsToday => 'Runs today';

  @override
  String get runsToolsMemorySchedulingSkillsAnd =>
      'Runs, tools, memory, scheduling, skills, and MCP are all available here.';

  @override
  String get runsTwicePerHour => 'Runs twice per hour.';

  @override
  String runsWillFallBackToThe(Object? arg1) {
    return 'Runs will fall back to the shared server key for $arg1, if one is configured. This can\'\'t be undone.';
  }

  @override
  String runtimeArg1(Object? arg1) {
    return 'Runtime $arg1';
  }

  @override
  String get runtimeSettingsThisServerStartedWith =>
      'Runtime settings this server started with. Edit them under ';

  @override
  String get runtimeSigningPublicKeyMustBe =>
      'Runtime signing public key must be 32 bytes.';

  @override
  String get sUserAgentSCreatedAt =>
      '       s.user_agent, s.created_at, s.last_seen_at\n';

  @override
  String get save => 'Save';

  @override
  String get saveATrelloApiKeyFor =>
      'Save a Trello API key for this agent, then connect one Trello account securely. The account token is stored on the server and used only for this agent.';

  @override
  String get saveAccount => 'Save account';

  @override
  String get saveChanges => 'Save changes';

  @override
  String get saveCloudComputerSettings => 'Save cloud computer settings';

  @override
  String get saveConnect => 'Save & Connect';

  @override
  String get saveDefaults => 'Save defaults';

  @override
  String get saveDiagnosticReport => 'Save diagnostic report';

  @override
  String get saveEmail => 'Save email';

  @override
  String get saveEmailSettings => 'Save email settings';

  @override
  String get saveGeneralSettings => 'Save general settings';

  @override
  String get saveName => 'Save name';

  @override
  String get saveNeoagentSetupDiagnostics => 'Save NeoAgent setup diagnostics';

  @override
  String get saveOnly => 'Save Only';

  @override
  String get saveSetup => 'Save Setup';

  @override
  String get saveTheseRecoveryCodesNowThey =>
      'Save these recovery codes now. They will not be shown again.';

  @override
  String get savedDeliveryDestination => 'Saved delivery destination';

  @override
  String savedRateLimitsForArg1(Object? arg1) {
    return 'Saved rate limits for @$arg1.';
  }

  @override
  String get scanANeoagentLoginQr => 'Scan a NeoAgent login QR';

  @override
  String get scanANeoagentPairingQrFrom =>
      'Scan a NeoAgent pairing QR from another device and approve it from this launcher session.';

  @override
  String get scanLoginQr => 'Scan login QR';

  @override
  String get scanPairingQr => 'Scan pairing QR';

  @override
  String get scanQrLoginRequestsFromSigned =>
      'Scan QR login requests from signed-out devices and approve them from this authenticated mobile session.';

  @override
  String scanToFinishArg1(Object? arg1) {
    return 'Scan to finish $arg1';
  }

  @override
  String get scanWithNeoagentOnYourPhone => 'Scan with NeoAgent on your phone';

  @override
  String get scansNewEmailAndOnlyPings =>
      'Scans new email and only pings you when something matters.';

  @override
  String get schedule => 'Schedule';

  @override
  String get scheduledTimeOnceRunsAreMeasured =>
      'scheduled time. Once runs are measured it will start earlier.';

  @override
  String get screen => 'Screen';

  @override
  String get screenAction => 'screen action';

  @override
  String get scrollIsNotSupportedOnThis =>
      'scroll is not supported on this platform.';

  @override
  String get scrollToBottom => 'Scroll to bottom';

  @override
  String get search => 'Search';

  @override
  String get search2 => 'Search…';

  @override
  String get searchAdminSettingsEGSmtp =>
      'Search admin settings (e.g. SMTP, Ollama, logs)';

  @override
  String get searchAgain => 'Search again';

  @override
  String get searchByUsernameOrEmail => 'Search by username or email';

  @override
  String get searchChannels => 'Search channels';

  @override
  String get searchDiscoveredMessagingChannelsContactsGroups =>
      'Search discovered messaging channels, contacts, groups, and recent conversations.';

  @override
  String get searchGroups => 'Search groups';

  @override
  String get searchMemory => 'Search memory';

  @override
  String get searchModelsOrProviders => 'Search models or providers';

  @override
  String get searchModelsOrProviders2 => 'Search models or providers…';

  @override
  String get searchRecentPeopleAndGroups => 'Search recent people and groups';

  @override
  String get searchSessions => 'Search sessions';

  @override
  String get searchSettings => 'Search settings';

  @override
  String get searchTitleModelTriggerRunId =>
      'Search title, model, trigger, run ID';

  @override
  String get searchToolsIntegrationsAndSkills =>
      'Search tools, integrations, and skills';

  @override
  String searchedCodeForArg1(Object? arg1) {
    return 'Searched code for \"$arg1\"';
  }

  @override
  String searchedFilesForArg1(Object? arg1) {
    return 'Searched files for \"$arg1\"';
  }

  @override
  String get secretField => 'Secret field';

  @override
  String get secureCookies => 'Secure cookies';

  @override
  String get security => 'Security';

  @override
  String get securityKey => 'Security key';

  @override
  String get securityKeyPromptWasDismissed =>
      'Security key prompt was dismissed.';

  @override
  String get securityKeySignInCompletedBut =>
      'Security key sign-in completed, but NeoAgent could not keep the browser session. Please sign in again.';

  @override
  String get securityKeySignInCouldNot =>
      'Security key sign-in could not be started.';

  @override
  String get securityKeys => 'Security keys';

  @override
  String get securityKeysAreOnlyAvailableIn =>
      'Security keys are only available in the NeoAgent web app.';

  @override
  String get seeAll => 'See all';

  @override
  String get seeWhichNeoagentServerThisWindow =>
      'See which NeoAgent server this window uses, and run the backend on this computer.';

  @override
  String get seeYourUsernameAndTheseSettings =>
      'see your username and these settings, never your chats, memories ';

  @override
  String get selectARun => 'Select a run';

  @override
  String get selectASessionToSeeIts =>
      'Select a session to see its computer, files and changes.';

  @override
  String get selectAll => 'Select all';

  @override
  String get selectAll2 => 'Select All';

  @override
  String selectArg1(Object? arg1) {
    return 'Select $arg1';
  }

  @override
  String get selectTrigger => 'Select Trigger';

  @override
  String get send => 'Send (⌘↵)';

  @override
  String get send2 => 'Send';

  @override
  String get sendATaskFromChatAnd =>
      'Send a task from chat and its execution history will show up here.';

  @override
  String get sendItToATeammateWith =>
      'send it to a teammate with an account on this server.';

  @override
  String get sendLink => 'Send link';

  @override
  String get sendPath => 'Send path';

  @override
  String get sendPostPutDeleteRequestsTo =>
      'Send POST / PUT / DELETE requests to external APIs.';

  @override
  String get chatModerationCategory => 'Chat moderation';

  @override
  String get chatModerationCategoryHint =>
      'Delete messages, channels and roles, change members’ roles, and time out, kick or ban people in your Discord servers.';

  @override
  String get sendThisLinkOnlyToThe =>
      'Send this link only to the person it’s meant for. It is shown once; ';

  @override
  String get senderAddress => 'Sender address';

  @override
  String get senderFilterOptional => 'Sender Filter (optional)';

  @override
  String get sentSharedAttachments => 'Sent shared attachments.';

  @override
  String get separateAccount => 'Separate account';

  @override
  String get server => 'Server';

  @override
  String serverDefaultArg1(Object? arg1) {
    return 'Server default ($arg1)';
  }

  @override
  String get serverDefaultsForInAppVoice =>
      'Server defaults for in-app voice calls. Calls run on a live ';

  @override
  String get serverItselfAccountsProvidersAndConfiguration =>
      'server itself: accounts, providers and configuration.';

  @override
  String get serverNickChannelAndOptionalTls =>
      'Server, nick, channel, and optional TLS';

  @override
  String get serverOutputConsoleWarningsErrorsCopy =>
      'server output console warnings errors copy';

  @override
  String get serverProviderCredentials => 'Server provider credentials';

  @override
  String get serverUrl => 'Server URL';

  @override
  String get serverUsageLimitsDonTApply =>
      'Server usage limits don\'\'t apply to models running on your own key.';

  @override
  String get serviceEmail => 'Service email';

  @override
  String get serviceEmailIsNotConfigured => 'service email is not configured';

  @override
  String get serviceEmailSmtp => 'Service email (SMTP)';

  @override
  String get sessionActions => 'Session actions';

  @override
  String get sessions => 'Sessions';

  @override
  String get sessions2 => 'SESSIONS';

  @override
  String get sessionsArePinnedToAFolder =>
      'Sessions are pinned to a folder and a computer. Start one to plan, build, test and ship from here.';

  @override
  String get sessionsGdprArt17AdminAccounts =>
      'sessions (GDPR Art. 17). Admin accounts can’t be deleted ';

  @override
  String get sessionsLogoutRevokeForce => 'sessions logout revoke force';

  @override
  String get setBlockAskAllowPerTool =>
      'Set block / ask / allow per tool category, or pick a global mode.';

  @override
  String get setUpNeoagentOnThisComputer => 'Set up NeoAgent on this computer';

  @override
  String get setUpOrConnectNeoagent => 'Set up or connect NeoAgent';

  @override
  String get setUrl => 'Set URL';

  @override
  String get settings => 'Settings';

  @override
  String get settingsArea => 'Settings area';

  @override
  String get settingsAreas => 'Settings areas';

  @override
  String get setup => 'Setup';

  @override
  String get setupDetails => 'Setup details';

  @override
  String get setupRequired => 'Setup Required';

  @override
  String get setupWasCancelled => 'Setup was cancelled.';

  @override
  String get sharedAttachmentsFromTheNeoagentClient =>
      'Shared attachments from the NeoAgent client:';

  @override
  String get sharedFromAnotherApp => 'Shared from another app';

  @override
  String get sharedProviderKeysAreConfiguredOn =>
      'Shared provider keys are configured on the server. To use your own API key or a custom endpoint instead, go to Advanced → Bring your own key.';

  @override
  String get sharedWithTheNeoagentChatAnd =>
      'Shared with the NeoAgent chat and its memory.';

  @override
  String get shellCommands => 'Shell Commands';

  @override
  String showAllArg1(Object? arg1) {
    return 'Show all $arg1';
  }

  @override
  String get showEarlier => 'Show earlier';

  @override
  String get showEveryStep => 'Show every step';

  @override
  String get showTools => 'Show tools';

  @override
  String get showWorkbenchJ => 'Show workbench (⌘J)';

  @override
  String showingTheFirstArg1(Object? arg1) {
    return 'Showing the first $arg1 ';
  }

  @override
  String get shownInTheSidebarLeaveBlank =>
      'Shown in the sidebar. Leave blank to use your username.';

  @override
  String get signIn => 'Sign in';

  @override
  String get signInCompletedButNeoagentCould =>
      'Sign-in completed, but NeoAgent could not keep the browser session. Please sign in again. If this keeps happening, check backend session cookie settings.';

  @override
  String get signInCompletedButNeoagentCould2 =>
      'Sign-in completed, but NeoAgent could not keep the browser session. Please sign in again. If this keeps happening, the backend session cookie is likely not being retained.';

  @override
  String get signInToThisNeoagentServer =>
      'Sign in to this NeoAgent server before scanning a pairing QR code.';

  @override
  String get signInWithAHardwareKey =>
      'Sign in with a hardware key or passkey instead of your password. ';

  @override
  String get signInWithASecurityKey => 'Sign in with a security key';

  @override
  String signInWithArg1(Object? arg1) {
    return 'Sign in with $arg1';
  }

  @override
  String approveNeoagentInYourArg1Account(Object? arg1) {
    return 'Approve NeoAgent in your $arg1 account. No key to copy.';
  }

  @override
  String waitingForArg1FinishInYourBrowser(Object? arg1) {
    return 'Waiting for $arg1. Finish in your browser.';
  }

  @override
  String pasteTheArg1Code(Object? arg1) {
    return 'Paste the $arg1 code';
  }

  @override
  String arg1ShowedAOneTimeCode(Object? arg1) {
    return 'After you approved NeoAgent, $arg1 showed a one-time code. Paste it here.';
  }

  @override
  String get signInCode => 'Sign-in code';

  @override
  String signedInWithArg1(Object? arg1) {
    return 'Signed in with $arg1.';
  }

  @override
  String signInFailedArg1(Object? arg1) {
    return 'Sign-in failed: $arg1';
  }

  @override
  String get signInWithTheSameEmail =>
      'Sign in with the same email and master password you use in Bitwarden. The master password and two-step code are used only for sign-in and are never stored or sent to the AI.';

  @override
  String get signOut => 'Sign out';

  @override
  String signOutArg1Everywhere(Object? arg1) {
    return 'Sign out @$arg1 everywhere?';
  }

  @override
  String get signOutEverywhere => 'Sign out everywhere';

  @override
  String get signalCliRestApiBridge => 'signal-cli REST API bridge';

  @override
  String get signalCliServerUrl => 'signal-cli server URL';

  @override
  String signedArg1OutOfEverySession(Object? arg1) {
    return 'Signed @$arg1 out of every session.';
  }

  @override
  String get signedInDevices => 'Signed-in devices';

  @override
  String get signedInWithin24Hours => 'Signed in within 24 hours';

  @override
  String get signingSecret => 'Signing secret';

  @override
  String sinceArg1(Object? arg1) {
    return 'Since $arg1';
  }

  @override
  String sinceArg12(Object? arg1) {
    return 'since $arg1';
  }

  @override
  String get singleMessage => 'Single message';

  @override
  String get singleUse => 'Single use';

  @override
  String get skill => 'Skill';

  @override
  String get skillChanges => 'Skill Changes';

  @override
  String get skillContent => 'Skill Content';

  @override
  String get skills => 'Skills';

  @override
  String get skip => 'Skip';

  @override
  String get skipForNow => 'Skip for now';

  @override
  String get skipThisTaskBeforeItCalls =>
      'Skip this routine before it calls the model.';

  @override
  String get slackMessageReceived => 'Slack Message Received';

  @override
  String sleepArg1Sessions(Object? arg1) {
    return 'Sleep $arg1 sessions';
  }

  @override
  String get smartSelector => 'smart selector';

  @override
  String get smartSelector2 => 'Smart Selector';

  @override
  String get smartSelectorPool => 'Smart Selector Pool';

  @override
  String get smtpHost => 'SMTP host';

  @override
  String get smtpMailSenderPasswordTlsConfirmation =>
      'smtp mail sender password tls confirmation notifications reset';

  @override
  String get smtpPassword => 'SMTP password';

  @override
  String get smtpPort => 'SMTP port';

  @override
  String get smtpPortMustBeAWhole =>
      'SMTP port must be a whole number from 1 to 65535.';

  @override
  String get smtpUsername => 'SMTP username';

  @override
  String get soTheRunStartsThatMuch => 'so the run starts that much earlier.';

  @override
  String get socialBehaviorOff => 'Social behavior off';

  @override
  String get socialIntelligence => 'social intelligence';

  @override
  String get socialIntelligence2 => 'Social intelligence';

  @override
  String get socialObservability => 'Social observability';

  @override
  String get socialReach => 'social reach';

  @override
  String get socialReach2 => 'Social reach';

  @override
  String get socialReach3 => 'Social Reach';

  @override
  String get socialReachUpdated => 'Social Reach updated.';

  @override
  String get socialSourcesAgentsCanReadDirectly =>
      'Social sources agents can read directly, including feeds, repositories, Reddit, X, videos, and cookie-backed market data.';

  @override
  String get somethingWentWrongPleaseTryAgain =>
      'Something went wrong. Please try again.';

  @override
  String get source => 'Source';

  @override
  String get spaceOrChatIdUsedWhen =>
      'Space or chat ID used when this agent starts a conversation.';

  @override
  String get spaceWebhookAndAppCallbackSupport =>
      'Space webhook and app callback support';

  @override
  String get speaking => 'Speaking';

  @override
  String get speechToSpeechModelUsingThe =>
      'speech-to-speech model using the OpenAI or Google key under ';

  @override
  String get speechToText => 'Speech-to-text';

  @override
  String get sqlConsole => 'SQL console';

  @override
  String get stable => 'Stable';

  @override
  String get stableInstallsTheLatestPublishedBackend =>
      'Stable installs the latest published backend release.';

  @override
  String get stackTrace => 'stack trace';

  @override
  String get standard => 'Standard';

  @override
  String get standardView => 'Standard view';

  @override
  String get start => 'Start';

  @override
  String get startASessionToPlanOr =>
      'Start a session to plan or build with NeoAgent.';

  @override
  String get startAndroid => 'Start Android';

  @override
  String get startComputer => 'Start computer';

  @override
  String get startFullSetup => 'Start full setup';

  @override
  String startProcessFilepathArg1(Object? arg1) {
    return 'Start-Process -FilePath $arg1';
  }

  @override
  String get startSetup => 'Start setup';

  @override
  String get startTalking => 'Start talking';

  @override
  String get startTheAndroidPhoneFirstThen =>
      'Start the Android phone first, then drop a .apk or .apks file here.';

  @override
  String get startTheServerLaterFromThe =>
      'Start the server later from the list once the config is saved.';

  @override
  String get startWithARecommendedTask => 'Start with a recommended routine';

  @override
  String get startingAndroid => 'Starting Android';

  @override
  String get startingYourComputer => 'Starting your computer';

  @override
  String get startsWithXoxbFromYourSlack =>
      'Starts with xoxb-. From your Slack app credentials.';

  @override
  String starttelecomcallroutingErrorArg1(Object? arg1) {
    return 'startTelecomCallRouting Error: $arg1';
  }

  @override
  String get statsRunsTokensUsersChartsSuccess =>
      'stats runs tokens users charts success rate';

  @override
  String get status => 'Status';

  @override
  String get statusDatabaseRuntimeVmProviders =>
      'status database runtime vm providers';

  @override
  String get statusIsNotLoadedYet => 'Status is not loaded yet.';

  @override
  String get stayManagedByYou => 'stay managed by you.';

  @override
  String get stayOnTheCall => 'Stay on the call';

  @override
  String get stayedQuiet => 'Stayed quiet';

  @override
  String get steering => 'STEERING';

  @override
  String stepArg1OfArg2(Object? arg1, Object? arg2) {
    return 'STEP $arg1 OF $arg2';
  }

  @override
  String stepsArg1(Object? arg1) {
    return 'Steps $arg1';
  }

  @override
  String get stop => 'Stop';

  @override
  String get stop2 => 'Stop (⌘.)';

  @override
  String get stopManaging => 'Stop managing';

  @override
  String stopManagingArg1(Object? arg1) {
    return 'Stop managing $arg1?';
  }

  @override
  String get stopRun => 'Stop run';

  @override
  String get stopSpeaking => 'Stop speaking';

  @override
  String get stoppedBeforeCompletion => 'Stopped before completion';

  @override
  String stoptelecomcallroutingErrorArg1(Object? arg1) {
    return 'stopTelecomCallRouting Error: $arg1';
  }

  @override
  String get storage => 'Storage';

  @override
  String get storedEncryptedAndOnlyUsedFor =>
      'stored encrypted and only used for your own runs.';

  @override
  String get storedMetrics => 'Stored Metrics';

  @override
  String get storesOnlyTheBitwardenSessionKey =>
      'Stores only the Bitwarden session key encrypted on this server, so connections survive restarts. You can lock it at any time.';

  @override
  String get strong => 'Strong';

  @override
  String get strongPassword => 'Strong password.';

  @override
  String get subAgent => 'Sub-agent';

  @override
  String get subAgents => 'Sub-agents';

  @override
  String get subagentUpdate => 'Subagent update';

  @override
  String get successRate => 'Success rate';

  @override
  String suggestionsArg1(Object? arg1) {
    return 'Suggestions: $arg1';
  }

  @override
  String get sumAByteSizeAsBytes => '       SUM(a.byte_size) AS bytes,\n';

  @override
  String get summariseMyLastRun => 'Summarise my last run';

  @override
  String get supportUrl => 'Support URL';

  @override
  String get supportedRainStartSnowStartWind =>
      'Supported: rain_start, snow_start, wind_alert, temperature_above, temperature_below';

  @override
  String get switchAgent => 'Switch agent';

  @override
  String get symbolicLinksAreNotAllowedIn =>
      'Symbolic links are not allowed in NeoAgent Workspace paths.';

  @override
  String get syncNow => 'Sync now';

  @override
  String get synologyChat => 'Synology Chat';

  @override
  String get systemPrivacySettings => 'System privacy settings';

  @override
  String get tableInfoUsers => 'Table info (users)';

  @override
  String get tagsOnly => 'Tags only';

  @override
  String get tasks => 'Routines';

  @override
  String get tasksRunOnTheirOwnAnd =>
      'Routines run on their own and message you with the ';

  @override
  String get teach => 'Teach';

  @override
  String get teachingInProgress => 'Teaching in progress';

  @override
  String get team => 'Team';

  @override
  String get teamLinksNeverMakeAnyoneA =>
      'Team links never make anyone a server admin. Admins run the ';

  @override
  String get teamSpacesRoomsChannelsAndLive =>
      'Team spaces, rooms, channels, and live communities.';

  @override
  String get teamsMessageReceived => 'Teams Message Received';

  @override
  String get templates => 'Templates';

  @override
  String get temporarySetupFilesWillBeCleaned =>
      'Temporary setup files will be cleaned up later.';

  @override
  String get tenantId => 'Tenant ID';

  @override
  String get testConnection => 'Test connection';

  @override
  String get testConnection2 => 'Test Connection';

  @override
  String get textChat => 'Text & Chat';

  @override
  String get thatAddedTheirOwnKeyKeep =>
      'that added their own key keep using it.';

  @override
  String get thatEmailAlreadyBelongsToAn =>
      'That email already belongs to an existing account. Sign in first, then link Google from account settings.';

  @override
  String get thatEmailIsAlreadyLinkedTo =>
      'That email is already linked to another account.';

  @override
  String get thatQrCodeIsNotA =>
      'That QR code is not a NeoAgent login request.';

  @override
  String get thatQrCodeIsNotA2 =>
      'That QR code is not a NeoAgent pairing request.';

  @override
  String get thatSecurityKeyIsAlreadyRegistered =>
      'That security key is already registered on this account.';

  @override
  String get theAddress => 'The address';

  @override
  String get theAddressOfYourBluebubblesServer =>
      'The address of your BlueBubbles server.';

  @override
  String get theAddressPeopleAndOauthProviders =>
      'The address people and OAuth providers use to reach ';

  @override
  String get theAgentReadsTimesYouMention =>
      'The agent reads times you mention, and runs scheduled routines, in this time zone.';

  @override
  String get theAgentWillIgnoreThisSkill => 'The agent will ignore this skill.';

  @override
  String get theAppCouldNotReachThis =>
      'The app could not reach this NeoAgent deployment. Check your network connection or confirm the service URL is correct.';

  @override
  String theBrowserBlockedARequestTo(Object? arg1) {
    return 'The browser blocked a request to $arg1 because of Content Security Policy.';
  }

  @override
  String get theBrowserBlockedARequiredRequest =>
      'The browser blocked a required request because of Content Security Policy.';

  @override
  String get theCloudWorkspace => 'the cloud workspace';

  @override
  String get theComputerCouldNotStart => 'The computer could not start';

  @override
  String get theComputerNeedsMoreFreeDisk =>
      'The computer needs more free disk space on the NeoAgent host. Free some space, then try again.';

  @override
  String get theComputerRuntimeNeedsRepairRun =>
      'The computer runtime needs repair. Run NeoAgent Doctor, then try again.';

  @override
  String get theConnectionTestFailed => 'The connection test failed.';

  @override
  String get theDesktopDidNotStart => 'The desktop did not start';

  @override
  String get theDiscoveredNeoagentReturnedIncompleteIdentity =>
      'The discovered NeoAgent returned incomplete identity data.';

  @override
  String get theDiscoveredNeoagentUsesAnUnsupported =>
      'The discovered NeoAgent uses an unsupported setup protocol.';

  @override
  String get theDiscoveredServiceIsNotNeoagent =>
      'The discovered service is not NeoAgent.';

  @override
  String get theDownloadedNeoagentRuntimeDidNot =>
      'The downloaded NeoAgent runtime did not pass verification.';

  @override
  String get theGoogleChatSpaceWebhookThis =>
      'The Google Chat space webhook this agent should post to.';

  @override
  String get theInstallerIsNoLongerAvailable =>
      'The installer is no longer available.';

  @override
  String get theInteractiveLinuxDesktopIsAvailable =>
      'The interactive Linux desktop is available in the NeoAgent web app.';

  @override
  String get theIntroIsNotAvailableOn =>
      'The intro is not available on this device.';

  @override
  String get theLatestRunsAcrossEveryAccount =>
      'The latest runs across every account.';

  @override
  String theLatestSyncWindowEndedArg1(Object? arg1) {
    return 'The latest sync window ended $arg1 and did not find any new Health Connect records. Stored metrics below came from earlier syncs.';
  }

  @override
  String get theLinuxGraphicalSessionIsNot =>
      'The Linux graphical session is not running.';

  @override
  String get theLiveVoiceModelDidNot =>
      'The live voice model did not answer. Try again.';

  @override
  String theLocalNeoagentCommandExitedWith(Object? arg1) {
    return 'The local NeoAgent command exited with code $arg1.';
  }

  @override
  String get theLocalNeoagentCommandTimedOut =>
      'The local NeoAgent command timed out.';

  @override
  String get theLocalNeoagentRuntimeNeedsRepair =>
      'The local NeoAgent runtime needs repair.';

  @override
  String theLocalRuntimeNeedsRepairArg1(Object? arg1) {
    return 'The local runtime needs repair ($arg1).';
  }

  @override
  String get theLocalUserHomeDirectoryIs =>
      'The local user home directory is unavailable.';

  @override
  String get theMailAccountNeoagentSendsSign =>
      'The mail account NeoAgent sends sign-up confirmations, sign-in ';

  @override
  String get theMainAgentIsCreatedAutomatically =>
      'The main agent is created automatically when needed.';

  @override
  String get theMatchingNeoagentRuntimeIsMissing =>
      'The matching NeoAgent runtime is missing from this release.';

  @override
  String get theMattermostIncomingWebhookThisAgent =>
      'The Mattermost incoming webhook this agent should post to.';

  @override
  String get theModelsTheSmartSelectorRoutes =>
      'The models the Smart Selector routes between automatically.';

  @override
  String get theNeoagentBackendDownloadDidNot =>
      'The NeoAgent backend download did not match its manifest.';

  @override
  String get theNeoagentBackendDownloadWasIncomplete =>
      'The NeoAgent backend download was incomplete.';

  @override
  String get theNeoagentBackendOnThisComputer =>
      'The NeoAgent backend on this computer is not answering on port ';

  @override
  String get theNeoagentBackendRuntimeCouldNot =>
      'The NeoAgent backend runtime could not be downloaded.';

  @override
  String theNeoagentBackendTookTooLong(Object? arg1) {
    return 'The NeoAgent backend took too long to respond for $arg1.';
  }

  @override
  String get theNeoagentDeploymentRespondedWithHttp =>
      'The NeoAgent deployment responded with HTTP 402 instead of the normal 401 for invalid credentials. Check reverse-proxy, auth gateway, or payment-related rules on that server.';

  @override
  String theNeoagentDeploymentRespondedWithHttp2(Object? arg1) {
    return 'The NeoAgent deployment responded with HTTP 402.\n\n$arg1';
  }

  @override
  String get theNeoagentDeploymentRespondedWithHttp3 =>
      'The NeoAgent deployment responded with HTTP 402. Check reverse-proxy, auth gateway, or payment-related rules on that server.';

  @override
  String get theNeoagentInstanceThisAppIs =>
      'The NeoAgent instance this app is connected to.';

  @override
  String get theNeoagentReleaseServiceReturnedInvalid =>
      'The NeoAgent release service returned invalid data.';

  @override
  String get theNeoagentRuntimeArtifactMetadataIs =>
      'The NeoAgent runtime artifact metadata is invalid.';

  @override
  String get theNeoagentRuntimeManifestDidNot =>
      'The NeoAgent runtime manifest did not pass signature verification.';

  @override
  String get theNeoagentRuntimeManifestHasNo =>
      'The NeoAgent runtime manifest has no artifacts.';

  @override
  String get theNeoagentRuntimeManifestSignatureIs =>
      'The NeoAgent runtime manifest signature is invalid.';

  @override
  String get thePasswordYouSetInBluebubbles =>
      'The password you set in BlueBubbles.';

  @override
  String get thePeopleYouManageStayWith =>
      'The people you manage stay with you.';

  @override
  String get theProviderAnswers => 'the provider answers.';

  @override
  String get theQueryReturnedNoRows => 'The query returned no rows.';

  @override
  String get theRequestedDesktopDisplayIsNot =>
      'The requested desktop display is not available.';

  @override
  String get theRest => 'the rest.';

  @override
  String get theRestEndpointForYourSignal =>
      'The REST endpoint for your signal-cli instance.';

  @override
  String get theRunIsPausedUntilYou => 'The run is paused until you answer.';

  @override
  String get theRunStartsAtTheScheduled =>
      'The run starts at the scheduled time.';

  @override
  String get theRuntimeIsALightweightDebian =>
      'The runtime is a lightweight Debian Linux desktop with Chromium, PCManFM, Mousepad, LXTerminal, Python, Git, and standard command-line tools. Its capacity is managed by the NeoAgent host.';

  @override
  String get theSecurityKeyRegistrationCouldNot =>
      'The security key registration could not be started.';

  @override
  String get theServerKeepsOnlyAFingerprint =>
      'the server keeps only a fingerprint of it.';

  @override
  String get theServerOnThisComputerIs =>
      'The server on this computer is not running';

  @override
  String get theServerReportedNoHealthChecks =>
      'The server reported no health checks.';

  @override
  String get theSignalPhoneNumberThisBot =>
      'The Signal phone number this bot uses.';

  @override
  String get theTeamsIncomingWebhookThisAgent =>
      'The Teams incoming webhook this agent should post to.';

  @override
  String get theTwoFactorChallengeExpiredSign =>
      'The two-factor challenge expired. Sign in again.';

  @override
  String get theTwoFactorCodeIsNot => 'The two-factor code is not valid.';

  @override
  String get theVerifiedRuntimePackageCouldNot =>
      'The verified runtime package could not be marked executable.';

  @override
  String get theVerifiedRuntimePackageIsMissing =>
      'The verified runtime package is missing required files.';

  @override
  String get theWebAppCouldNotReach =>
      'The web app could not reach the NeoAgent backend.';

  @override
  String theWebAppCouldNotReach2(Object? arg1) {
    return 'The web app could not reach the NeoAgent backend at $arg1. Check the browser console and reverse-proxy/network configuration.';
  }

  @override
  String get theseChannelsStaySilentToHear =>
      'These channels stay silent. To hear from them again, add them under Who can message for that platform.';

  @override
  String get theseListsAreOptionalUnlessA =>
      'These lists are optional unless a section above is set to approved only.';

  @override
  String get thesePeopleAnywhere => 'These people, anywhere';

  @override
  String thesePeopleCanMessageArg1In(Object? arg1) {
    return 'These people can message $arg1 in private chats and in any group they share.';
  }

  @override
  String thesePeopleCanMessageArg1One(Object? arg1) {
    return 'These people can message $arg1 one-to-one. This does not let them speak in groups.';
  }

  @override
  String thesePeopleCanOnlyMessageArg1(Object? arg1) {
    return 'These people can only message $arg1 in the group you picked.';
  }

  @override
  String get thesePeopleInOneGroup => 'These people, in one group';

  @override
  String get theseSwitchesNeverYourChatsMemories =>
      'these switches, never your chats, memories or files.';

  @override
  String get thisAccountWillUnlockNeoagentOn =>
      'This is the first account on this server. It will also manage server settings and access.';

  @override
  String get thisAgentIsUsingAServer =>
      'This agent is using a server-managed Trello API key. You only need to authorize an account token below.';

  @override
  String get thisBuildIsNotAllowedTo =>
      'This build is not allowed to talk to this NeoAgent deployment.';

  @override
  String thisCodeBelongsToADifferent(Object? arg1) {
    return 'This code belongs to a different NeoAgent server: $arg1';
  }

  @override
  String get thisDesktopIsConnected => 'This desktop is connected';

  @override
  String get thisDevice => 'This device';

  @override
  String thisDeviceArg1(Object? arg1) {
    return 'This device: $arg1';
  }

  @override
  String get thisDeviceCannotRegisterSecurityKeys =>
      'This device cannot register security keys. Open NeoAgent in a browser over HTTPS to add one.';

  @override
  String get thisDeviceUnavailable => 'This device — unavailable';

  @override
  String get thisFileHasNoContent => 'This file has no content.';

  @override
  String thisHidesArg1FromRoutingAnd(Object? arg1) {
    return 'This hides \"$arg1\" from routing and selection.';
  }

  @override
  String get thisIntegrationCurrentlySupportsOneConnected =>
      'This integration currently supports one connected account per agent. Re-open setup to replace it.';

  @override
  String get thisIntegrationIsNoLongerAvailable =>
      'This integration is no longer available.';

  @override
  String get thisIntroIsDesignedForFull =>
      'This intro is designed for full-screen landscape playback.';

  @override
  String get thisMayTakeAMoment => 'This may take a moment.';

  @override
  String get thisMcpServerIsNoLonger =>
      'This MCP server is no longer configured.';

  @override
  String get thisMemoryWillBeRemovedPermanently =>
      'This memory will be removed permanently.';

  @override
  String get thisNeoagentBuildIsNotConfigured =>
      'This NeoAgent build is not configured to verify backend runtimes.';

  @override
  String get thisPermanentlyErasesAllOfYour =>
      'This permanently erases all of your data and cannot be ';

  @override
  String get thisPermanentlyErasesTheAccountAnd =>
      'This permanently erases the account and everything it owns: ';

  @override
  String get thisPersonAnywhere => 'This person, anywhere';

  @override
  String get thisPersonInOneGroup => 'This person, in one group';

  @override
  String get thisQrLoginRequestExpiredGenerate =>
      'This QR login request expired. Generate a new code and try again.';

  @override
  String get thisQrLoginRequestHasExpired =>
      'this qr login request has expired';

  @override
  String get thisQrLoginRequestIsStill =>
      'This QR login request is still waiting for approval.';

  @override
  String get thisQrLoginRequestWasAlready =>
      'This QR login request was already used.';

  @override
  String get thisRemovesTheHomeAssistantSetup =>
      'This removes the Home Assistant setup and connected instance for this agent.';

  @override
  String get thisRemovesTheNeorecallBackendUrl =>
      'This removes the NeoRecall backend URL and all connected NeoRecall accounts for this agent.';

  @override
  String get thisRemovesTheNextcloudUrlAnd =>
      'This removes the Nextcloud URL and all connected Nextcloud accounts for this agent.';

  @override
  String get thisRemovesTheTrelloSetupAnd =>
      'This removes the Trello setup and connected accounts for this agent.';

  @override
  String get thisRequiresAnAuthenticatedSessionOn =>
      'This requires an authenticated session on the same NeoAgent server.';

  @override
  String get thisRunDidNotProduceA =>
      'This run did not produce a user-facing response.';

  @override
  String get thisRunHasNoRecordedStep => 'This run has no recorded step data.';

  @override
  String get thisServer => 'this server.';

  @override
  String get thisServerReportsNoProviderSettings =>
      'This server reports no provider settings.';

  @override
  String get thisSkillIsNoLongerInstalled =>
      'This skill is no longer installed.';

  @override
  String get thisTaskHasNoCompletedRun =>
      'This routine has no completed run yet, so it still starts at the ';

  @override
  String get thisTaskWillOnlyRunWhen =>
      'This routine will only run when you press Run Now.';

  @override
  String get thisWeek => 'This week';

  @override
  String thisWillImportTheResponseInto(Object? arg1) {
    return 'This will import the response into $arg1.';
  }

  @override
  String thisWillRemoveArg1(Object? arg1) {
    return 'This will remove \"$arg1\".';
  }

  @override
  String thisWillRemoveArg1FromThe(Object? arg1) {
    return 'This will remove \"$arg1\" from the server list.';
  }

  @override
  String get time => 'Time';

  @override
  String get timeZone => 'time zone';

  @override
  String get timeZone2 => 'Time zone';

  @override
  String timedOutArg1(Object? arg1) {
    return 'Timed out$arg1';
  }

  @override
  String timezoneCouldNotListTimeZones(Object? arg1) {
    return '[TimeZone] Could not list time zones: $arg1';
  }

  @override
  String timezoneCouldNotReadTheDevice(Object? arg1) {
    return '[TimeZone] Could not read the device time zone: $arg1';
  }

  @override
  String timezoneCouldNotSaveTheDevice(Object? arg1) {
    return '[TimeZone] Could not save the device time zone: $arg1';
  }

  @override
  String toArg1(Object? arg1) {
    return 'to $arg1';
  }

  @override
  String get toUseTheServerDefault => 'to use the server default.';

  @override
  String get today => 'Today';

  @override
  String tokenBudgetForArg1LeaveA(Object? arg1) {
    return 'Token budget for @$arg1. Leave a field empty ';
  }

  @override
  String get tokenBudgetForEveryAccountWithout =>
      'Token budget for every account without its own override. Leave a ';

  @override
  String get tokenBudgetLimit4HourWeekly =>
      'token budget limit 4 hour weekly quota user';

  @override
  String get tokenBudgetLimit4HourWeekly2 =>
      'token budget limit 4 hour weekly quota global';

  @override
  String get tokenUsageUnavailableOnThisServer =>
      'Token usage unavailable on this server version.';

  @override
  String get tokensAnyAccountMayUseIn =>
      'Tokens any account may use in 4 hours.';

  @override
  String get tokensAnyAccountMayUseIn2 =>
      'Tokens any account may use in 7 days.';

  @override
  String get tokensPerDay => 'Tokens per day';

  @override
  String get tokensPerRun => 'Tokens per run';

  @override
  String get tokensToday => 'Tokens today';

  @override
  String get tokensUsed => ' tokens used';

  @override
  String get tomorrowPrep => 'Tomorrow prep';

  @override
  String get tooManyAttempts => 'too many attempts';

  @override
  String get tooManySignInAttemptsPlease =>
      'Too many sign-in attempts. Please wait and try again.';

  @override
  String get tool => 'Tool';

  @override
  String get toolApproval => 'Tool Approval';

  @override
  String get toolApprovalRequired => 'Tool approval required';

  @override
  String get toolCompleted => 'Tool completed';

  @override
  String get toolFailed => 'Tool failed';

  @override
  String get toolPermissions => 'Tool Permissions';

  @override
  String get toolStarted => 'Tool started';

  @override
  String get tools => 'Tools';

  @override
  String get toolsNotBuiltIntoNeoagentIncluding =>
      'Tools not built into NeoAgent, including connected MCP servers and custom tool providers.';

  @override
  String toolsOfferedArg1(Object? arg1) {
    return 'Tools offered ($arg1)';
  }

  @override
  String get toolsTheManagedAccountMayUse =>
      'Tools the managed account may use';

  @override
  String get topUsers => 'Top users';

  @override
  String get topUsersAndRecentRuns => 'Top users and recent runs';

  @override
  String totalArg1TokensAcrossArg2Runs(Object? arg1, Object? arg2) {
    return 'Total: $arg1 tokens across $arg2 runs';
  }

  @override
  String get totalRuns => 'Total runs';

  @override
  String get totalTokens => 'Total tokens';

  @override
  String get totalUsers => 'Total users';

  @override
  String get transcript => 'Transcript';

  @override
  String get transcript2 => 'TRANSCRIPT';

  @override
  String transcriptionFailedArg1(Object? arg1) {
    return 'Transcription failed: $arg1';
  }

  @override
  String get transfer => 'Transfer';

  @override
  String get trelloApiKey => 'Trello API Key';

  @override
  String get trelloApiKeyIsRequired => 'Trello API Key is required.';

  @override
  String get trelloSetup => 'Trello Setup';

  @override
  String get triggerType => 'Trigger Type';

  @override
  String get tryABroaderSearchLikeModels =>
      'Try a broader search like models, browser, or voice.';

  @override
  String get tryAProviderNameEmailLimits =>
      'Try a provider name, “email”, “limits”, “update” or “logs”.';

  @override
  String get tryAgain => 'Try again';

  @override
  String get tryAgainIfThisKeepsHappening =>
      'Try again. If this keeps happening, run NeoAgent Doctor to check the computer runtime.';

  @override
  String get tryAgainInAMoment => 'Try again in a moment.';

  @override
  String get tryAgainOrRunNeoagentDoctor => 'Try again or run NeoAgent Doctor.';

  @override
  String get tryAnotherSearchConnectAMessaging =>
      'Try another search, connect a messaging platform, or enter a destination ID manually.';

  @override
  String turnAGroupOnIfArg1(Object? arg1) {
    return 'Turn a group on if $arg1 should also read messages that do not tag it.';
  }

  @override
  String get turnOffComputer => 'Turn off computer';

  @override
  String get turnOffOnlyForAMail =>
      'Turn off only for a mail server with a self-signed certificate.';

  @override
  String get turnOnIfSignalShouldKeep =>
      'Turn on if Signal should keep looking for incoming chats.';

  @override
  String get turnTaking => 'turn taking';

  @override
  String get turnTakingModel => 'Turn-taking model';

  @override
  String get turnTakingOff => 'Turn-taking off';

  @override
  String turnedOffByArg1(Object? arg1) {
    return 'Turned off by $arg1';
  }

  @override
  String turnedOffByArg1WhoManages(Object? arg1) {
    return 'Turned off by $arg1, who manages this account. ';
  }

  @override
  String turnedOffForYouByArg1(Object? arg1) {
    return 'Turned off for you by $arg1 — only they can change it';
  }

  @override
  String get turnedOffForYouSoYou =>
      'Turned off for you, so you can’t hand it out';

  @override
  String get twitchChatOverIrc => 'Twitch chat over IRC';

  @override
  String get twoFactorAuthentication => 'Two-factor authentication';

  @override
  String get twoFactorChallengeExpired => 'two-factor challenge expired';

  @override
  String get twoFactorCode => 'two-factor code';

  @override
  String get twoFactorSignInCompletedBut =>
      'Two-factor sign-in completed, but NeoAgent could not keep the browser session. Please sign in again.';

  @override
  String get twoStepLoginOnlyIfEnabled => 'Two-step login (only if enabled)';

  @override
  String get type => 'Type';

  @override
  String typeArg1ToConfirm(Object? arg1) {
    return 'Type $arg1 to confirm';
  }

  @override
  String get typeTextIsNotSupportedOn =>
      'type text is not supported on this platform.';

  @override
  String get typedInTheBrowser => 'Typed in the browser';

  @override
  String get typedText => 'Typed text';

  @override
  String get uCreatedAtULastLogin => '       u.created_at, u.last_login,\n';

  @override
  String get unableToLocateAJavaRuntime => 'unable to locate a java runtime';

  @override
  String get unableToOpenTimeSettingsOn =>
      'Unable to open time settings on this build.';

  @override
  String get unableToOpenWiFiSettings =>
      'Unable to open Wi-Fi settings on this build.';

  @override
  String get unableToPersistTheSelectedDesktop =>
      'Unable to persist the selected desktop display.';

  @override
  String get unclearWhoItWasFor => 'Unclear who it was for';

  @override
  String get undoneTypeYourUsernameToConfirm =>
      'undone. Type your username to confirm.';

  @override
  String get unknownAccount => 'Unknown account';

  @override
  String get unknownAgent => 'Unknown agent';

  @override
  String get unknownBrowser => 'Unknown browser';

  @override
  String get unknownDevice => 'Unknown device';

  @override
  String get unknownError => 'unknown error';

  @override
  String get unknownLocalComputerPermission =>
      'Unknown local computer permission.';

  @override
  String get unknownLocation => 'Unknown location';

  @override
  String get unknownSize => 'Unknown size';

  @override
  String get unlink => 'Unlink';

  @override
  String get unreadOnly => 'Unread Only';

  @override
  String get unsavedChanges => 'Unsaved changes';

  @override
  String unsupportedDesktopCompanionCommandArg1(Object? arg1) {
    return 'Unsupported desktop companion command: $arg1';
  }

  @override
  String unsupportedMethodArg1(Object? arg1) {
    return 'Unsupported method: $arg1';
  }

  @override
  String get unusualSignInAlerts => 'Unusual sign-in alerts';

  @override
  String get updateCoreMemoryEntriesFromThe =>
      'Update core memory entries from the import.';

  @override
  String get updateNow => 'Update now';

  @override
  String get updateSetup => 'Update Setup';

  @override
  String get updateTheAccessListToAllow =>
      'Update the access list to allow replies.';

  @override
  String get updateTheServer2 => 'Update the server';

  @override
  String get updateTheTimeZoneAutomaticallyFrom =>
      'Update the time zone automatically from the device you are using.';

  @override
  String updatedArg1(Object? arg1) {
    return 'updated $arg1';
  }

  @override
  String get updates => 'Updates';

  @override
  String get updatesAreNotConfiguredForThis =>
      'Updates are not configured for this build.';

  @override
  String get upgradeUpdateNowReleaseChannelStable =>
      'upgrade update now release channel stable beta';

  @override
  String get usageAnalytics => 'Usage analytics';

  @override
  String get usageAndHealthSignalsThatHelp =>
      'Usage and health signals that help explain current runtime behavior without digging through logs first.';

  @override
  String usageFullyResetsInArg1(Object? arg1) {
    return 'Usage fully resets in $arg1';
  }

  @override
  String get usageLeaderboard => 'usage leaderboard';

  @override
  String get usageLimits => 'Usage & Limits';

  @override
  String get usageLimits2 => 'Usage & limits';

  @override
  String get use8CharactersLongerPassphrasesWork =>
      'Use 8+ characters. Longer passphrases work well.';

  @override
  String get useADateAndTimeFor =>
      'Use a date and time, for example 2026-07-03T09:00:00.';

  @override
  String get useANamePhoneNumberOr => 'Use a name, phone number, or chat ID.';

  @override
  String get useANeorecallUrlTheNeoagent =>
      'Use a NeoRecall URL the NeoAgent server can reach. NeoAgent\'\'s PUBLIC_URL must also be reachable from this browser for the OAuth callback.';

  @override
  String get useANewPasswordWithAt =>
      'Use a new password with at least 8 characters.';

  @override
  String get useANextcloudUrlTheNeoagent =>
      'Use a Nextcloud URL the NeoAgent server can reach, for example https://cloud.example.com.';

  @override
  String get useAPasswordWithAtLeast =>
      'Use a password with at least 8 characters.';

  @override
  String get useASecureConnectionTls => 'Use a secure connection (TLS)';

  @override
  String get useAnAuthenticatorAppSuchAs =>
      'Use an authenticator app such as Authy, 1Password, or Google Authenticator.';

  @override
  String get useAtLeast1Vcpu => 'Use at least 1 vCPU.';

  @override
  String get maxMemoryPerComputerMb => 'Max memory per computer (MB)';

  @override
  String get maxVcpusPerComputer => 'Max vCPUs per computer';

  @override
  String atLeastArg1ComputersGetLess(Object? arg1) {
    return 'At least $arg1. Computers get less when the host is busy.';
  }

  @override
  String maxMemoryMustBeAtLeastArg1Mb(Object? arg1) {
    return 'Max memory must be at least $arg1 MB.';
  }

  @override
  String get useAtLeast8Characters => 'Use at least 8 characters.';

  @override
  String get useDefault => 'Use default';

  @override
  String get useDefaultChannel => 'Use default channel';

  @override
  String get useDefaultNeoagentWorkspace => 'Use default (NeoAgent Workspace)';

  @override
  String get useFor => 'Use for';

  @override
  String get useManualDestination => 'Use manual destination';

  @override
  String get useOrDoTheSameFor => 'use, or do the same for your teammates.';

  @override
  String useSettingsDefaultArg1(Object? arg1) {
    return 'Use Settings default ($arg1)';
  }

  @override
  String get useTheServerOnThisComputer => 'Use the server on this computer';

  @override
  String get useTheseForContextIfA =>
      'Use these for context. If a local URI is not directly accessible from the server, ask me to provide the file through an accessible workspace.';

  @override
  String get useTlsFromTheStartOf =>
      'Use TLS from the start of the connection, usually on port 465.';

  @override
  String get useYourOwnApiKeyFor =>
      'Use your own API key for a provider, or connect a custom ';

  @override
  String get usedByEveryAccountOnThis =>
      'Used by every account on this server that has no key ';

  @override
  String get usedToVerifyThatIncomingSlack =>
      'Used to verify that incoming Slack events are genuine.';

  @override
  String get userSummary => 'User summary';

  @override
  String get username => 'Username';

  @override
  String get usernameOrEmail => 'Username or email';

  @override
  String get usersPeopleSearchEmailUsernameAdmin =>
      'users people search email username admin badge managed team';

  @override
  String get usesTheChatModelConfiguredIn =>
      'Uses the chat model configured in Settings';

  @override
  String get usingTheInstalledNeoagentRuntime =>
      'Using the installed NeoAgent runtime';

  @override
  String get usuallyLooksLikeBotMatrixOrg =>
      'Usually looks like @bot:matrix.org';

  @override
  String get validEmail => 'valid email';

  @override
  String get value => 'Value';

  @override
  String get vaultLocked => 'Vault locked';

  @override
  String get vaultOperationFailed => 'Vault operation failed.';

  @override
  String get verification => 'Verification';

  @override
  String verificationArg1(Object? arg1) {
    return 'Verification: $arg1';
  }

  @override
  String verificationArg12(Object? arg1) {
    return 'verification: $arg1';
  }

  @override
  String get verificationCompleted => 'Verification completed.';

  @override
  String verificationStatusArg1(Object? arg1) {
    return 'Verification status: $arg1';
  }

  @override
  String get verifiedTheResult => 'Verified the result';

  @override
  String get verifyingTheDownloadedRuntime =>
      'Verifying the downloaded runtime';

  @override
  String get versionAndUptime => 'Version and uptime';

  @override
  String versionArg1IsInstalledButArg2(Object? arg1, Object? arg2) {
    return 'Version $arg1 is installed, but $arg2 is still running.';
  }

  @override
  String get videoLinks => 'Video links';

  @override
  String get viewDesktop => 'View desktop';

  @override
  String get viewLastRun => 'View last run';

  @override
  String get viewLogs => 'View logs';

  @override
  String get vmImageMemoryCpuQemuRuntime => 'vm image memory cpu qemu runtime';

  @override
  String get voice => 'Voice';

  @override
  String get voiceAssistant => 'Voice assistant';

  @override
  String get voiceCall => 'VOICE CALL';

  @override
  String get voiceCall2 => 'Voice call';

  @override
  String get voiceCallGptLiveGeminiLive =>
      'voice call gpt-live gemini live model speech realtime';

  @override
  String get voiceNoteSpeechTranscriptionApiKey =>
      'voice note speech transcription api key';

  @override
  String get voicePlaybackIsUnavailableOnThis =>
      'Voice playback is unavailable on this device.';

  @override
  String get voiceReplyModel => 'Voice reply model';

  @override
  String get waitingForApproval => 'Waiting for approval: ';

  @override
  String get waitingForCode => 'Waiting for code';

  @override
  String get waitingForInput => 'Waiting for input';

  @override
  String get waitingForServerOrFlutterLog =>
      'Waiting for server or Flutter log output…';

  @override
  String get waitingForTaskEvents => 'Waiting for task events...';

  @override
  String get waitingForYou => 'waiting for you';

  @override
  String wantedAReplyFromArg1(Object? arg1) {
    return 'Wanted a reply from $arg1';
  }

  @override
  String wantsToTalkWithYouArg1(Object? arg1) {
    return 'Wants to talk with you · ${arg1}s';
  }

  @override
  String get weak => 'Weak';

  @override
  String get weatherCalendarAndPrioritiesBeforeYour =>
      'Weather, calendar and priorities before your day starts.';

  @override
  String get weatherEvent => 'Weather Event';

  @override
  String get web => 'Web';

  @override
  String get webBrowser => 'Web browser';

  @override
  String get webSearchApiKey => 'web search api key';

  @override
  String get webhookOrRestChannelPosting => 'Webhook or REST channel posting';

  @override
  String get webhookSecret => 'Webhook secret';

  @override
  String get webhookUrlCopied => 'Webhook URL copied';

  @override
  String get weekdays => 'Weekdays';

  @override
  String get weekdays0730 => 'Weekdays · 07:30';

  @override
  String get weekdays1800 => 'Weekdays · 18:00';

  @override
  String get weekly => 'Weekly';

  @override
  String weeklyLimitArg1(Object? arg1) {
    return 'Weekly limit $arg1';
  }

  @override
  String get weeklyLimitTokens => 'Weekly limit (tokens)';

  @override
  String get weeklyReview => 'Weekly review';

  @override
  String get weeklyUsage => 'Weekly Usage';

  @override
  String weightArg1Records(Object? arg1) {
    return 'Weight $arg1 records';
  }

  @override
  String get welcomeToNeoagent => 'WELCOME TO NEOAGENT';

  @override
  String get welcomeToNeoagent2 => 'Welcome to\nNeoAgent';

  @override
  String get whatAreYouAdding => 'What are you adding?';

  @override
  String get whatIsOnTomorrow => 'What is on tomorrow?';

  @override
  String get whatShouldNeoagentLearn => 'What should NeoAgent learn?';

  @override
  String get whatShouldWeBuild => 'What should we build?';

  @override
  String get whatYouAndNeoagentSayAppears =>
      'What you and NeoAgent say appears here and in the chat.';

  @override
  String get whatsappPersonalMessageReceived =>
      'WhatsApp Personal Message Received';

  @override
  String get whenYouChooseApprovedOnlyAdd =>
      'When you choose approved only, add people or groups below.';

  @override
  String get whereCreatedAtDatetimeNow30 =>
      'WHERE created_at >= datetime(\'\'now\'\', \'\'-30 days\'\')\n';

  @override
  String get whereRStatusFailed => 'WHERE r.status = \'\'failed\'\'\n';

  @override
  String get whereSRevokedAtIsNull => 'WHERE s.revoked_at IS NULL\n';

  @override
  String get whereThisAgentShouldSendReplies =>
      'Where this agent should send replies.';

  @override
  String get whoCanMessage => 'Who can message';

  @override
  String whoCanMessageOnArg1(Object? arg1) {
    return 'Who can message on $arg1';
  }

  @override
  String whoCanSendArg1AOne(Object? arg1) {
    return 'Who can send $arg1 a one-to-one message.';
  }

  @override
  String whoCanTalkToArg1In(Object? arg1) {
    return 'Who can talk to $arg1 in a group, channel, or room.';
  }

  @override
  String get whoManagesWhom => 'Who manages whom';

  @override
  String get whoeverAcceptsALinkJoinsYour =>
      'Whoever accepts a link joins your team with only the tools it ';

  @override
  String get wholeGroup => 'Whole group';

  @override
  String get wholeGroups => 'Whole groups';

  @override
  String whyArg1RepliedOrStayedQuiet(Object? arg1, Object? arg2) {
    return 'Why $arg1 replied or stayed quiet in $arg2 groups.';
  }

  @override
  String get windowsApp => 'Windows app';

  @override
  String get windowsNt => 'windows nt';

  @override
  String get workAccount => 'Work account';

  @override
  String get workOnAProjectWithNeoagent => 'Work on a project with NeoAgent';

  @override
  String workflowArg1(Object? arg1) {
    return 'Workflow: $arg1';
  }

  @override
  String workingInArg1OnTheCloud(Object? arg1) {
    return 'Working in $arg1 on the cloud computer. NeoAgent reads and edits files there and can run commands and a browser.';
  }

  @override
  String workingInTheBackgroundArg1(Object? arg1) {
    return 'Working in the background: $arg1';
  }

  @override
  String get workspaceConfigurationAndAccountSecurityIn =>
      'Workspace configuration and account security in one place.';

  @override
  String get workspaceFiles => 'Workspace files';

  @override
  String get workspaceModelsAndDiagnosticsControls =>
      'Workspace, models, and diagnostics controls.';

  @override
  String get workspaceOverrideMustBeAnAbsolute =>
      'Workspace override must be an absolute path.';

  @override
  String wroteArg1(Object? arg1) {
    return 'Wrote $arg1';
  }

  @override
  String get xaiOauth => 'xAI (OAuth)';

  @override
  String get xmlhttprequestError => 'xmlhttprequest error';

  @override
  String get yesterday => 'Yesterday';

  @override
  String get youAreInControl => 'You are in control';

  @override
  String get youCanFollowAlongOnThe => 'You can follow along on the desktop.';

  @override
  String get youCanLeaveATeamAt =>
      'You can leave a team at any time; your own settings apply again.';

  @override
  String get youCanLeaveAtAnyTime =>
      'You can leave at any time from the Team page.';

  @override
  String get youDecideWhichToolsYourAgent =>
      'You decide which tools your agent may use, under Settings › ';

  @override
  String get youDonTManageAnyoneYet =>
      'You don’t manage anyone yet. Create an invite link below and ';

  @override
  String get youHaveUnsavedSettingsWhatWould =>
      'You have unsaved settings. What would you like to do?';

  @override
  String get youReOnYourOwnYou =>
      'You’re on your own: you decide which tools your agent may use. If ';

  @override
  String get yourAccountAndUsageOnA =>
      'your account -- and usage on a model backed by your own key ';

  @override
  String get yourAccountHasBeenDeleted => 'Your account has been deleted.';

  @override
  String get yourAgentWillBeAllowed => 'Your agent will be allowed:';

  @override
  String get yourAppsAndFilesAreSaved => 'Your apps and files are saved.';

  @override
  String get yourAppsAndFilesRemainSaved => 'Your apps and files remain saved.';

  @override
  String yourArg1Key(Object? arg1) {
    return 'Your $arg1 key';
  }

  @override
  String get yourAssistantLayerForCaptureContext =>
      'Your assistant layer for capture, context, and action.';

  @override
  String get yourComputerIsAsleep => 'Your computer is asleep';

  @override
  String get yourComputerIsOff => 'Your computer is off';

  @override
  String get yourComputerIsReady => 'Your computer is ready';

  @override
  String get yourCurrentPasswordIsIncorrect =>
      'Your current password is incorrect.';

  @override
  String get yourData => 'Your data';

  @override
  String get yourDesktopIsReady => 'Your desktop is ready';

  @override
  String get yourLinuxComputer => 'Your Linux computer';

  @override
  String get yourLocationIsNeverTrackedContinuously =>
      'Your location is never tracked continuously or stored on our servers. We only use it locally to check against your active routines.';

  @override
  String get yourManager => 'your manager';

  @override
  String get yourMattermostSiteUrlIfYou =>
      'Your Mattermost site URL, if you use the REST API.';

  @override
  String get yourSessionExpiredOrWasNot =>
      'Your session expired or was not retained by the browser. Please sign in again.';

  @override
  String get yourSessionExpiredPleaseSignIn =>
      'Your session expired. Please sign in again.';

  @override
  String get yourUsernameOrPasswordIsIncorrect =>
      'Your username or password is incorrect.';

  @override
  String get yubikeyMacbookTouchId => 'YubiKey, MacBook Touch ID, …';

  @override
  String get yubikeyOtp => 'YubiKey OTP';

  @override
  String get zaloPersonal => 'Zalo Personal';

  @override
  String get sectionOverview => 'Overview';

  @override
  String get sectionDiagnostics => 'Diagnostics';

  @override
  String get sectionVolume => 'Volume';

  @override
  String get sectionSession => 'Session';

  @override
  String get sectionDeliverable => 'Deliverable';

  @override
  String get theLocalRuntimeHasNotWrittenA =>
      'The local runtime has not written a log file yet.';

  @override
  String get thisComputer => 'This computer';

  @override
  String get betaInstallsTheNewestPrereleaseBackendExpect =>
      'Beta installs the newest prerelease backend. Expect rough edges.';

  @override
  String get copiedFinalResponse => 'Copied final response';

  @override
  String get theFinalResponseAppearsHereWhenThe =>
      'The final response appears here when the run finishes.';

  @override
  String get waitingForTheFirstStep => 'Waiting for the first step…';

  @override
  String get loadingPrompt => 'Loading prompt…';

  @override
  String get noFinalResponseWasCapturedForThis =>
      'No final response was captured for this run.';

  @override
  String get readyToSignIn => 'Ready to sign in';

  @override
  String get sendASteeringUpdateOrNextUp =>
      'Send a steering update or next-up note for the current run...';

  @override
  String get noNetworkConnectionNeoagentWillReconnectWhen =>
      'No network connection. NeoAgent will reconnect when the device is back online.';

  @override
  String get appliedTheLatestSteeringUpdateToThe =>
      'Applied the latest steering update to the current run.';

  @override
  String get preparingThePrivateVoiceSession =>
      'Preparing the private voice session…';

  @override
  String get preparingYourComputer => 'Preparing your computer';

  @override
  String get neoagentIsDownloadingAndPreparingTheSecure =>
      'NeoAgent is downloading and preparing the secure Linux system. This only happens the first time.';

  @override
  String get moreFreeSpaceIsNeeded => 'More free space is needed';

  @override
  String get freeSomeDiskSpaceOnTheNeoagent =>
      'Free some disk space on the NeoAgent host, then try again. Your existing computer data is safe.';

  @override
  String get androidReady => 'Android ready';

  @override
  String get startingAndroid2 => 'Starting Android…';

  @override
  String get androidStopped => 'Android stopped';

  @override
  String get theFirstStartDownloadsTheAndroidSdk =>
      'The first start downloads the Android SDK and system image, which can take several minutes.';

  @override
  String get androidIsStopped => 'Android is stopped';

  @override
  String get startTheManagedAndroidEnvironmentWhenYou =>
      'Start the managed Android environment when you need it.';

  @override
  String get letNeoagentWorkOnThisComputer =>
      'Let NeoAgent work on this computer';

  @override
  String get firstTimeSetupIsInProgress => 'First-time setup is in progress.';

  @override
  String get neoagentCanUseTheAccessYouAllow =>
      'NeoAgent can use the access you allow.';

  @override
  String get freeSomeHostStorageAndTryAgain =>
      'Free some host storage and try again.';

  @override
  String get startWhenYouWantNeoagentToHelp =>
      'Start when you want NeoAgent to help here.';

  @override
  String get systemPermissionMissing => 'System permission missing';

  @override
  String get connectingThisDevice => 'Connecting this device';

  @override
  String get theSecureLocalConnectionIsBeingEstablished =>
      'The secure local connection is being established.';

  @override
  String get recordingYourDemonstration => 'Recording your demonstration';

  @override
  String get noErrorsInTheRecentLog => 'No errors in the recent log.';

  @override
  String get loadingAccounts => 'Loading accounts…';

  @override
  String get neverSignedIn => 'Never signed in';

  @override
  String get emptyUsesTheServerDefault => 'Empty uses the server default.';

  @override
  String get followTheSelectedSession => 'Follow the selected session';

  @override
  String get planModeInspectsOnlySwitchToAgent =>
      'Plan mode inspects only. Switch to Agent mode to let NeoAgent edit files.';

  @override
  String get requiredToAddOrChangeYourAccount =>
      'Required to add or change your account email.';

  @override
  String get confirmNewPassword => 'Confirm new password';

  @override
  String get passwordChanged => 'Password changed.';

  @override
  String get thisRequestHasAlreadyBeenUsed =>
      'This request has already been used.';

  @override
  String get thisRequestHasExpiredAskTheOther =>
      'This request has expired. Ask the other device to generate a new code.';

  @override
  String get startQuickstart => 'Start Quickstart';

  @override
  String get createYourAccount => 'Create your account';

  @override
  String get showWorkAsSummaries => 'Show work as summaries';

  @override
  String get tokensUsedByTheLatestRun => 'Tokens used by the latest run';

  @override
  String get listedTheWorkspaceRoot => 'Listed the workspace root';

  @override
  String get addAnMcpServerOrInstallA =>
      'Add an MCP server or install a skill to get started.';

  @override
  String get setUp => 'Set up';

  @override
  String get leaveBlankToKeepTheStoredValue =>
      'Leave blank to keep the stored value';

  @override
  String get thisRemovesTheAddressForEveryAccount =>
      'This removes the address for every account on this server.';

  @override
  String get justTalkYouCanInterruptAtAny =>
      'Just talk. You can interrupt at any time. Tap to mute.';

  @override
  String get tapAgainWhenYouAreDone => 'Tap again when you are done.';

  @override
  String get workingOnATaskInTheBackground =>
      'Working on a task in the background.';

  @override
  String get speechToSpeechWithTheSameMemory =>
      'Speech-to-speech with the same memory, tools and chat history as NeoAgent.';

  @override
  String get checkLink => 'Check link';

  @override
  String get yourAgentWillNotBeAllowedAny =>
      'Your agent will not be allowed any of the controlled tools.';

  @override
  String get notYoursToChange => 'Not yours to change';

  @override
  String get setByYou => 'Set by you';

  @override
  String get noTools => 'No tools';

  @override
  String get untitledLink => 'Untitled link';

  @override
  String get stopsWorkingAfterOnePersonRedeemsIt =>
      'Stops working after one person redeems it.';

  @override
  String get theOperator => 'The operator';

  @override
  String get smartSelectorOn => 'Smart selector on';

  @override
  String get startASessionToBegin => 'Start a session to begin';

  @override
  String get steerTheActiveRun => 'Steer the active run…';

  @override
  String get describeWhatToPlan => 'Describe what to plan…';

  @override
  String get stopDictation => 'Stop dictation';

  @override
  String get messagesSteerTheCurrentRunSendStop =>
      'Messages steer the current run · ⌘↵ send · ⌘. stop';

  @override
  String get planModeInspectsOnlyNothingIsChanged =>
      'Plan mode inspects only; nothing is changed until you implement · ⌘↵ send';

  @override
  String get agentEditsTheWorkspacePlanOnlyInspects =>
      'Agent edits the workspace. Plan only inspects.';

  @override
  String get defaultModel => 'Default model';

  @override
  String get openingScanner => 'Opening scanner...';

  @override
  String get theAgentCanUseThisSkill => 'The agent can use this skill.';

  @override
  String get allSelected => 'All Selected';

  @override
  String get addCoreMemoryEntry => 'Add Core Memory Entry';

  @override
  String get channelId => 'Channel ID';

  @override
  String get aiCreatedAndUnspecifiedTasksUseThe =>
      'AI-created and unspecified routines use the current default.';

  @override
  String get waitingForRunEvents => 'Waiting for run events...';

  @override
  String get hideSteps => 'Hide steps';

  @override
  String get commitTheActiveLiveCapture => 'Commit the active live capture';

  @override
  String get stopCaptureAndSubmit => 'Stop capture and submit';

  @override
  String get clickTheMicToStartSpeaking => 'Click the mic to start speaking';

  @override
  String get connectACustomEndpoint => 'Connect a custom endpoint';

  @override
  String get hostedProvider => 'hosted provider.';

  @override
  String get muted => ' • muted';

  @override
  String get addWhoCanMessage => 'Add who can message';

  @override
  String get joinsGroupConversations => 'Joins group conversations';

  @override
  String get label1PersonOrGroupAdded => '1 person or group added';

  @override
  String get inProgress => 'In progress';

  @override
  String get taskTrigger => 'Routine trigger';

  @override
  String get bearerToken => 'Bearer token';

  @override
  String get bearerToken2 => 'Bearer Token';

  @override
  String get notRecorded => 'Not recorded';

  @override
  String get neverUsed => 'Never used';

  @override
  String get linkedRecently => 'Linked recently';

  @override
  String get notUsedYet => 'Not used yet';

  @override
  String get oneOrMoreAccountsExpiredReconnectTo =>
      'One or more accounts expired. Reconnect to restore access. If this keeps happening, your Google Cloud OAuth app may be in Testing mode — publish it to Production in Google Cloud Console to get long-lived tokens.';

  @override
  String get vaultConnectedAndAvailableAfterRestart =>
      'Vault connected and available after restart';

  @override
  String get vaultConnectedForThisSession => 'Vault connected for this session';

  @override
  String get connectAnotherAccount => 'Connect Another Account';

  @override
  String get pasteReplacementLongLivedAccessToken =>
      'Paste replacement Long-Lived Access Token';

  @override
  String get updateInstance => 'Update Instance';

  @override
  String get pasteAReplacementToken => 'Paste a replacement token';

  @override
  String get replaceAccount => 'Replace Account';

  @override
  String get addAccount => 'Add Account';

  @override
  String get noSyncYet => 'No sync yet';

  @override
  String get noNewData => 'No new data';

  @override
  String get syncOnceToSeedYourBackend => 'Sync once to seed your backend.';

  @override
  String get lastWindowEndIsUnknown => 'Last window end is unknown.';

  @override
  String get lastNonEmptySync => 'Last non-empty sync';

  @override
  String get stopTranscribe => 'Stop & transcribe';

  @override
  String get steeringMode => 'Steering mode';

  @override
  String get noMessageText => 'No message text';

  @override
  String get reconnectingToServer => 'Reconnecting to server…';

  @override
  String get signingIn => 'Signing in...';

  @override
  String get noGroupsFoundYet => 'No groups found yet';

  @override
  String get onForNewGroupsOnly => 'On for new groups only';

  @override
  String get noGroupsInThisCategory => 'No groups in this category';

  @override
  String get groupOrChannel => 'Group or channel';

  @override
  String get notesYouWriteToYourselfStartA =>
      'Notes you write to yourself start a run, and replies land in the same chat. The allowlist does not apply here.';

  @override
  String get needToReply => 'Need to reply';

  @override
  String get enter2faCode => 'Enter 2FA code';

  @override
  String get openYourAuthenticatorAppAndEnterThe =>
      'Open your authenticator app and enter the current NeoAgent code.';

  @override
  String get alreadyHaveAnAccountSignIn => 'Already have an account? Sign in';

  @override
  String get serverOnThisComputer => 'Server on this computer';

  @override
  String get showQrCode => 'Show QR code';

  @override
  String get createAnotherNeoagentAccount => 'Create another NeoAgent account.';

  @override
  String get canCoordinateDelegatedWork => 'Can coordinate delegated work';

  @override
  String get theNeoagentRuntimeArchiveCouldNotBe =>
      'The NeoAgent runtime archive could not be extracted.';

  @override
  String get theNeoagentRuntimeArchiveCouldNotBe2 =>
      'The NeoAgent runtime archive could not be read.';

  @override
  String get theNeoagentRuntimeArchiveContainsAnUnsafe =>
      'The NeoAgent runtime archive contains an unsafe path.';

  @override
  String get theNeoagentRuntimeArchiveContainsAnUnsafe2 =>
      'The NeoAgent runtime archive contains an unsafe link.';

  @override
  String get installingAppPackageOnThePhone =>
      'Installing app package on the phone...';

  @override
  String get dragAndDropAApkOrApks =>
      'Drag and drop a .apk or .apks file here, or click to browse.';

  @override
  String get releaseToInstallThisPackage => 'Release to install this package';

  @override
  String get theSecurityKeyCouldNotBeUsed =>
      'The security key could not be used.';

  @override
  String get connecting => 'Connecting…';

  @override
  String get changes => 'Changes';

  @override
  String get saving => 'Saving...';

  @override
  String get earlier => 'Earlier';

  @override
  String get monthJan => 'Jan';

  @override
  String get monthFeb => 'Feb';

  @override
  String get monthMar => 'Mar';

  @override
  String get monthApr => 'Apr';

  @override
  String get monthMay => 'May';

  @override
  String get monthJun => 'Jun';

  @override
  String get monthJul => 'Jul';

  @override
  String get monthAug => 'Aug';

  @override
  String get monthSep => 'Sep';

  @override
  String get monthOct => 'Oct';

  @override
  String get monthNov => 'Nov';

  @override
  String get monthDec => 'Dec';

  @override
  String get steeringWord => 'Steering';

  @override
  String thisSwitchesTheBackendFromTheArg1(Object? arg1, Object? arg2) {
    return 'This switches the backend from the $arg1 channel to the $arg2 channel.';
  }

  @override
  String arg1CookiesImported(Object? arg1) {
    return '$arg1 cookies imported';
  }

  @override
  String arg1SAgo(Object? arg1) {
    return '${arg1}s ago';
  }

  @override
  String queuedSteeringArg1(Object? arg1) {
    return 'Queued steering: $arg1';
  }

  @override
  String theWebAppCouldNotReachThe(Object? arg1) {
    return 'The web app could not reach the NeoAgent backend.\n\n$arg1';
  }

  @override
  String theBrowserBlockedARequiredRequestBecause(Object? arg1) {
    return 'The browser blocked a required request because of Content Security Policy.\n\n$arg1';
  }

  @override
  String arg1Of4Allowed(Object? arg1) {
    return '$arg1 of 4 allowed';
  }

  @override
  String arg1WorkThroughTheTaskAsYou(Object? arg1) {
    return '$arg1 · Work through the task as you normally would.';
  }

  @override
  String changesArg1(Object? arg1) {
    return 'Changes · $arg1';
  }

  @override
  String thisDeviceArg12(Object? arg1) {
    return 'This device · $arg1';
  }

  @override
  String limitReachedArg1(Object? arg1) {
    return 'Limit reached$arg1';
  }

  @override
  String arg1RecoveryCodesAreStillAvailable(Object? arg1) {
    return '$arg1 recovery codes are still available.';
  }

  @override
  String securityKeyArg1(Object? arg1) {
    return 'Security key $arg1';
  }

  @override
  String arg1LastUsedArg2(Object? arg1, Object? arg2) {
    return '$arg1\nLast used: $arg2';
  }

  @override
  String workingInArg1OnThisDeviceNeoagent(Object? arg1) {
    return 'Working in $arg1 on this device. NeoAgent reads and edits the folder directly and can run commands, open apps and use the screen.';
  }

  @override
  String workedForArg1(Object? arg1) {
    return 'Worked for $arg1';
  }

  @override
  String allowedByArg1(Object? arg1) {
    return 'Allowed by $arg1';
  }

  @override
  String arg1InviteLinksFromArg2WereRevoked(Object? arg1, Object? arg2) {
    return '$arg1 invite links from $arg2 were revoked';
  }

  @override
  String addThePeopleAndGroupsArg1Should(Object? arg1) {
    return 'Add the people and groups $arg1 should talk to';
  }

  @override
  String addThePeopleAndGroupsArg1Is(Object? arg1) {
    return 'Add the people and groups $arg1 is allowed to talk to.';
  }

  @override
  String whereArg1Listens(Object? arg1) {
    return 'Where $arg1 listens';
  }

  @override
  String arg1WatchesThesePlacesForMentionsAnyone(Object? arg1) {
    return '$arg1 watches these places for mentions. Anyone can post here, so people still need their own approval below.';
  }

  @override
  String thesePeopleCanAskArg1WhereverThey(Object? arg1) {
    return 'These people can ask $arg1 wherever they tag it. Roles count only in the places listed above.';
  }

  @override
  String onlyWhenArg1IsTagged(Object? arg1) {
    return 'Only when $arg1 is tagged';
  }

  @override
  String onForAllArg1Groups(Object? arg1) {
    return 'On for all $arg1 groups';
  }

  @override
  String arg1StillOnlyHearsPeopleAndGroups(Object? arg1) {
    return '$arg1 still only hears people and groups you already approved. This just lets $arg1 join ordinary chat there, not only tags and replies.';
  }

  @override
  String arg1StillOnlyHearsPeopleAndGroups2(Object? arg1) {
    return '$arg1 still only hears people and groups you already approved. This just chooses which of those groups it should join.';
  }

  @override
  String ifSomeoneTagsArg1OrRepliesArg1(Object? arg1) {
    return 'If someone tags $arg1 or replies, $arg1 always answers. Turn this on if $arg1 should also chime in on ordinary group chat.';
  }

  @override
  String newGroupsWillLetArg1JoinOrdinary(Object? arg1) {
    return 'New groups will let $arg1 join ordinary chat with approved people, until you turn them off.';
  }

  @override
  String newGroupsWillLetArg1JoinOrdinary2(Object? arg1) {
    return 'New groups will let $arg1 join ordinary chat until you turn them off.';
  }

  @override
  String newGroupsStayQuietUnlessAnApproved(Object? arg1) {
    return 'New groups stay quiet unless an approved person tags $arg1, until you turn them on.';
  }

  @override
  String onlyWhenAnApprovedPersonTagsArg1(Object? arg1) {
    return 'Only when an approved person tags $arg1, unless you turn a group on';
  }

  @override
  String onlyWhenArg1IsTaggedUnlessYou(Object? arg1) {
    return 'Only when $arg1 is tagged, unless you turn a group on';
  }

  @override
  String arg1OfArg2GroupsJoinOrdinaryChat(Object? arg1, Object? arg2) {
    return '$arg1 of $arg2 groups join ordinary chat with approved people';
  }

  @override
  String thisDoesNotApproveNewPeopleTags(Object? arg1) {
    return 'This does not approve new people. Tags and replies from approved people always get a response. Turn a group on if $arg1 should also join ordinary chat there.';
  }

  @override
  String thisDoesNotApproveNewPeopleTurn(Object? arg1) {
    return 'This does not approve new people. Turn a group on if $arg1 should join ordinary chat with people you already approved.';
  }

  @override
  String tagsAndRepliesAlwaysGetAResponse(Object? arg1) {
    return 'Tags and replies always get a response. Turn a group on if $arg1 should also join ordinary chat there.';
  }

  @override
  String arg1JoinsOrdinaryChatWithApprovedPeople(Object? arg1) {
    return '$arg1 joins ordinary chat with approved people';
  }

  @override
  String arg1CanJoinOrdinaryChat(Object? arg1) {
    return '$arg1 can join ordinary chat';
  }

  @override
  String arg1OnlyRepliesWhenAnApprovedPerson(Object? arg1) {
    return '$arg1 only replies when an approved person tags it';
  }

  @override
  String nothingExtraIsNeededConnectToStart(Object? arg1) {
    return 'Nothing extra is needed. Connect to start using $arg1.';
  }

  @override
  String refreshesInArg1S(Object? arg1) {
    return 'Refreshes in ${arg1}s';
  }

  @override
  String registerWithArg1(Object? arg1) {
    return 'Register with $arg1';
  }

  @override
  String noMemoriesLinkedToArg1(Object? arg1) {
    return 'No memories linked to \"$arg1\".';
  }

  @override
  String arg1Default2(Object? arg1) {
    return '$arg1 (default)';
  }

  @override
  String arg1OnlyJoinsTheGroupsAndChannels(Object? arg1) {
    return '$arg1 only joins the groups and channels you add below.';
  }

  @override
  String arg1IsRequiredToLocateNeoagentRuntime(Object? arg1) {
    return '$arg1 is required to locate NeoAgent runtime data.';
  }

  @override
  String truncatedPreviewArg1BytesTotal(Object? arg1) {
    return '...[truncated preview, $arg1 bytes total]';
  }

  @override
  String artifactBoundedArg1BytesTotal(Object? arg1) {
    return '\n...[artifact bounded, $arg1 bytes total]...\n';
  }

  @override
  String inArg1(Object? arg1) {
    return ' in $arg1';
  }

  @override
  String get worldNews => 'World News';

  @override
  String get runWhenNewWorldHeadlinesAppear =>
      'Run when new world headlines appear. Your prompt decides whether to notify you.';

  @override
  String get newsKeywordsOptional => 'Keywords (optional)';

  @override
  String get worldNewsSetup => 'World News Setup';

  @override
  String get connectWorldNewsWithGnews =>
      'Add a GNews API key (free plan available at gnews.io). It is stored encrypted and used to poll top headlines for World News triggers.';

  @override
  String get gnewsApiKey => 'GNews API key';

  @override
  String get pasteReplacementGnewsApiKey => 'Paste replacement GNews API key';

  @override
  String get leaveTheApiKeyEmptyToKeep =>
      'Leave the key empty to keep the currently stored key.';

  @override
  String get gnewsApiKeyIsRequired => 'A GNews API key is required.';

  @override
  String get couldNotSaveWorldNewsSetup => 'Could not save World News setup.';

  @override
  String get disconnectWorldNews => 'Disconnect World News';

  @override
  String get thisRemovesTheGnewsApiKey =>
      'This removes the stored GNews API key. World News triggers will stop firing until you add a key again.';

  @override
  String get couldNotDisconnectWorldNews => 'Could not disconnect World News.';

  @override
  String get systemOneModels => 'SystemOne models';

  @override
  String get systemOneAuto => 'Auto';

  @override
  String get systemOneAutoPicksTheBestAvailable =>
      'Picks the best available SystemOne model';

  @override
  String get systemOneOffTheChatModelDecides =>
      'The chat model makes these decisions';

  @override
  String get systemOneModelsMakeTheBehindTheScenes =>
      'Decision models that make the behind-the-scenes calls in a fraction of a second: group-chat turn-taking and browser steps. Your chat model still writes every reply.';

  @override
  String get systemOneDecidesWhenToSpeakWhileIt =>
      'The SystemOne model decides when to speak while it is on; this model is the fallback.';

  @override
  String arg1ScoredBySystemOne(Object? arg1) {
    return '$arg1 scored by SystemOne';
  }

  @override
  String get systemOneScoredThisMessageDirectlyNo =>
      'SystemOne scored this message directly. No language model ran.';

  @override
  String get systemOneUnavailable => 'SystemOne unavailable';

  @override
  String get systemOneAdminAvailability =>
      'Decision models agents can pick under Settings › Models. A model switched off here leaves that picker, and agents that chose it fall back to Auto. While any model is switched off, SystemOne models that providers add later start switched off too.';

  @override
  String get addATypesafeOrOpenrouterKey =>
      'No SystemOne models yet. Add a TypeSafe or OpenRouter key under Providers, or pull a decision model such as nimble in Ollama 0.35 or later.';

  @override
  String get noSystemOneModelIsAvailableYet =>
      'No SystemOne model is available yet. Add a TypeSafe or OpenRouter key under Settings › Models › Bring your own key, or pull a decision model such as nimble in Ollama.';

  @override
  String get systemoneDecisionModelsTypesafeOpenrouterOllama =>
      'systemone system one decision models jev typesafe openrouter ollama availability enable disable';

  @override
  String get chatModels => 'Chat models';

  @override
  String get disabled => 'Disabled';

  @override
  String get enableShown => 'Enable shown';

  @override
  String get disableShown => 'Disable shown';

  @override
  String get expandAll => 'Expand all';

  @override
  String get collapseAll => 'Collapse all';

  @override
  String arg1UnsavedChanges(Object? arg1) {
    return '$arg1 unsaved changes';
  }

  @override
  String get settingsScopeAllAgents => 'All agents';

  @override
  String get settingsScopeAgent => 'This agent';

  @override
  String get settingsScopeApp => 'App';

  @override
  String get settingsScopeAccountHint => 'Same everywhere you sign in';

  @override
  String get settingsScopeAllAgentsHint => 'Shared by all your agents';

  @override
  String get settingsAppliesTo => 'Applies to';

  @override
  String get settingsSaving => 'Saving…';

  @override
  String get settingsSavedAutomatically => 'Changes save automatically';

  @override
  String get settingsSearchHint => 'Search all settings';

  @override
  String get settingsPageProfile => 'Profile';

  @override
  String get settingsPageSecurity => 'Sign-in & security';

  @override
  String get settingsPageUsage => 'Usage';

  @override
  String get settingsPagePermissions => 'Permissions';

  @override
  String get settingsPageComputer => 'Computers / Phones';

  @override
  String get settingsPageBehavior => 'Behavior';

  @override
  String get settingsPageSystem => 'System';

  @override
  String get settingsPagePlatforms => 'Platforms';

  @override
  String get settingsPageProfileDescription =>
      'Your name and email, a copy of your data, and signing out.';

  @override
  String get settingsPageSecurityDescription =>
      'Password, two-factor authentication, security keys and where you\'re signed in.';

  @override
  String get settingsPageUsageDescription =>
      'Your limits and token spend, all in one place.';

  @override
  String get settingsPageAgentsDescription =>
      'Create agents and choose which one answers by default.';

  @override
  String get settingsPagePermissionsDescription =>
      'What your agents may do without asking you first.';

  @override
  String get settingsPageComputerDescription =>
      'The computers and phones your agents work on, and the sites they can read as you.';

  @override
  String get settingsPageModelsDescription =>
      'Which models this agent uses, and the API keys that pay for them.';

  @override
  String get settingsPageBehaviorDescription =>
      'How this agent talks and how it reads a group chat.';

  @override
  String get settingsPageVoiceDescription =>
      'Live calls, dictation and spoken replies for this agent.';

  @override
  String get settingsPageMessagingDescription =>
      'Where people can reach this agent and how it behaves in chats.';

  @override
  String get settingsPageGeneralDescription =>
      'Appearance, language, time zone and what this app does in the background.';

  @override
  String get settingsPageSystemDescription =>
      'The server this window uses, the one on this computer, and app updates.';

  @override
  String get settingsYourAgents => 'Your agents';

  @override
  String get settingsChatModel => 'Chat model';

  @override
  String get settingsChatModelDescription => 'Answers your messages.';

  @override
  String get settingsSubAgentModel => 'Sub-agent model';

  @override
  String get settingsSubAgentModelDescription =>
      'Runs work handed off during a task.';

  @override
  String get settingsDefaultModels => 'Default models';

  @override
  String get settingsDefaultModelsDescription =>
      'Used whenever a chat or routine doesn\'t pick its own model.';

  @override
  String get settingsModelPool => 'Model pool';

  @override
  String get settingsApiKeysDescription =>
      'Use your own keys or endpoint for this agent. Keys are encrypted and never shown again.';

  @override
  String get settingsPersona => 'Persona';

  @override
  String get settingsFineTuning => 'Fine-tuning';

  @override
  String get settingsFineTuningDescription =>
      'Rarely needed. The defaults suit most chats.';

  @override
  String get settingsShow => 'Show';

  @override
  String get settingsHide => 'Hide';

  @override
  String get settingsMinimumContribution => 'Minimum contribution value';

  @override
  String get settingsBatchWindow => 'Room batch window';

  @override
  String get settingsBatchWindowDescription =>
      'Waits this long to treat rapid messages as one turn.';

  @override
  String get settingsHandsFree => 'Hands-free';

  @override
  String get settingsHandsFreeDescription =>
      'Talk freely and interrupt at any time.';

  @override
  String get settingsPushToTalkDescription => 'Hold to talk, release to send.';

  @override
  String get settingsLiveVoice => 'Live voice';

  @override
  String get settingsChannels => 'Channels';

  @override
  String get settingsGroupChats => 'In group chats';

  @override
  String get settingsGroupChatsDescription =>
      'How this agent behaves in groups on every channel.';

  @override
  String get settingsGroupChatsDisabled =>
      'Turn on behavior modules in Behavior to change these.';

  @override
  String get settingsParticipationAutomatic => 'Automatic';

  @override
  String get settingsParticipationMentionOnly => 'Mention only';

  @override
  String get settingsParticipationAutomaticDescription =>
      'Reads the room and joins in when it has something useful to add.';

  @override
  String get settingsParticipationMentionOnlyDescription =>
      'Replies only when mentioned or replied to.';

  @override
  String get settingsParticipationAlwaysDescription =>
      'Replies to every message.';

  @override
  String get settingsDeliveryNaturalDescription =>
      'Splits longer replies into short messages, the way a person would.';

  @override
  String get settingsDeliverySingleDescription =>
      'Sends each reply as one message.';

  @override
  String get settingsComputerStatus => 'Status';

  @override
  String get settingsTest => 'Test';

  @override
  String get settingsAppearance => 'Appearance';

  @override
  String get settingsTheme => 'Theme';

  @override
  String get settingsThemeSystem => 'System';

  @override
  String get settingsThemeLight => 'Light';

  @override
  String get settingsThemeDark => 'Dark';

  @override
  String get settingsFestiveThemes => 'Festive themes';

  @override
  String get settingsFestiveThemesDescription =>
      'Show subtle seasonal effects during holidays and winter.';

  @override
  String get settingsCloseWindow => 'When you close the window';

  @override
  String get settingsCloseAsk => 'Ask';

  @override
  String get settingsCloseKeepRunningDescription =>
      'NeoAgent keeps running in the background and stays reachable.';

  @override
  String get settingsCloseQuitDescription => 'NeoAgent quits completely.';

  @override
  String get settingsPhoneTriggers => 'Phone triggers';

  @override
  String get settingsPhoneTriggersDescription =>
      'Signals this phone sends to your agents so routines can react to them.';

  @override
  String get settingsLocationTriggers => 'Location triggers';

  @override
  String get settingsLocationTriggersDescription =>
      'Checks your approximate location every few minutes against the places your routines watch.';

  @override
  String get settingsNotificationTriggers => 'Notification triggers';

  @override
  String get settingsNotificationTriggersDescription =>
      'Forwards notifications from other apps on this phone to your agents.';

  @override
  String get settingsSetup => 'Setup';

  @override
  String get settingsOnboarding => 'Onboarding';

  @override
  String get settingsOnboardingDescription =>
      'Walk through first-run setup again. Nothing you set up is lost.';

  @override
  String get settingsUsernameDescription =>
      'Used to sign in. It can\'t be changed.';

  @override
  String get settingsExport => 'Export';

  @override
  String get settingsSignOutDescription => 'Signs you out on this device only.';

  @override
  String get settingsDeleteAccountDescription =>
      'Erases your account, agents, memory and settings. This can\'t be undone.';

  @override
  String get settingsTokenUsage => 'Token usage';

  @override
  String settingsSearchNoMatch(String query) {
    return 'No setting matches “$query”.';
  }

  @override
  String settingsSearchResultCount(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count matches',
      one: '1 match',
    );
    return '$_temp0';
  }

  @override
  String get settingsAdvancedModels => 'Advanced model settings';

  @override
  String get settingsAdvancedModelsDescription =>
      'Optional. Pin a model to one kind of work; it takes over whenever the agent uses those tools. Anything left on default follows the chat model.';

  @override
  String get settingsTaskModelDefault => 'Default';

  @override
  String get settingsTaskModelDefaultSubtitle => 'Follows the chat model';

  @override
  String get settingsTaskModelCoding => 'Coding';

  @override
  String get settingsTaskModelCodingDescription =>
      'Writing, editing and debugging code.';

  @override
  String get settingsTaskModelComputerUse => 'Computer use';

  @override
  String get settingsTaskModelComputerUseDescription =>
      'Driving the browser and desktop.';

  @override
  String get settingsTaskModelAndroidUse => 'Android use';

  @override
  String get settingsTaskModelAndroidUseDescription =>
      'Operating apps on an Android device or emulator.';

  @override
  String get settingsTaskModelResearch => 'Research';

  @override
  String get settingsTaskModelResearchDescription =>
      'Searching, reading and summarizing sources.';

  @override
  String get sandboxName => 'NeoRouter sandbox';

  @override
  String sandboxResources(String cpu, String memory) {
    return '$cpu CPU · $memory GB RAM';
  }

  @override
  String sandboxDeletedWhenIdle(int minutes) {
    return 'deleted after $minutes min idle';
  }

  @override
  String get sandboxStarting => 'Starting…';

  @override
  String get sandboxFailed => 'Sandbox error';

  @override
  String get sandboxNotCreated => 'Created with the first command';

  @override
  String get sandboxOff =>
      'Sandboxes are turned off in NeoRouter. Turn them on there under Extensions.';

  @override
  String get sandboxNotAllowed =>
      'NeoAgent\'s key may not use sandboxes yet. Allow them for NeoAgent under API keys in NeoRouter.';

  @override
  String get sandboxUnsupported =>
      'This NeoRouter has no sandboxes. Update it to use them.';

  @override
  String get sandboxAvailable => 'Available';

  @override
  String get sandboxAgentActive => 'Agent active';

  @override
  String get sandboxStopTitle => 'Stop the sandbox?';

  @override
  String get sandboxStopBody =>
      'This deletes the sandbox and its files. The next command creates a new one.';

  @override
  String get sandboxSetUp => 'Set up NeoRouter sandbox';

  @override
  String get sandboxNoScreen =>
      'Sandboxes run commands and files only; there is no screen to show.';

  @override
  String get endpointApiMode => 'API type';

  @override
  String get endpointApiModeAuto => 'Auto-detect';

  @override
  String endpointConnected(int ms, int count) {
    return 'Connected in $ms ms · $count models';
  }

  @override
  String endpointDetected(String mode) {
    return 'Detected: $mode';
  }

  @override
  String get endpointUseForNewChats => 'Use for new chats';

  @override
  String get endpointUseForNewChatsHelp => 'New chats start on this model.';

  @override
  String get endpointAdvanced => 'Advanced';

  @override
  String get endpointContextWindow => 'Context window (tokens)';

  @override
  String get endpointContextWindowHelp =>
      'Leave empty to use what the model reports.';

  @override
  String get settingsBackgroundModelsDescription =>
      'Work around a run. Default uses the model the run is on.';

  @override
  String get settingsTaskModelCompaction => 'Context compaction';

  @override
  String get settingsTaskModelCompactionDescription =>
      'Summarizing long conversations so they fit the context window.';

  @override
  String get settingsTaskModelMemory => 'Memory';

  @override
  String get settingsTaskModelMemoryDescription =>
      'Distilling what to remember after each chat.';

  @override
  String get settingsTaskModelVision => 'Vision';

  @override
  String get settingsTaskModelVisionDescription =>
      'Describing images and screenshots.';

  @override
  String get knowledgeGraphHint =>
      'Your most-mentioned entities, colored by cluster. Lines connect entities that appear in the same memories. Tap one to see its links and memories; drag to pan, pinch or Ctrl/⌘-scroll to zoom.';

  @override
  String get linkedEntities => 'Linked entities';

  @override
  String get noLinkedEntities => 'Not linked to other entities yet.';

  @override
  String mentionsArg1(int arg1) {
    return '$arg1 mentions';
  }

  @override
  String get entityKindConcept => 'Concept';

  @override
  String get entityKindDomain => 'Domain';

  @override
  String get entityKindEmail => 'Email';

  @override
  String get entityKindLink => 'Link';

  @override
  String get entityKindFile => 'File';

  @override
  String get entityKindAcronym => 'Acronym';

  @override
  String get entityKindIdentifier => 'Identifier';

  @override
  String get entityKindVersion => 'Version';

  @override
  String get openFullscreen => 'Open fullscreen';

  @override
  String get zoomIn => 'Zoom in';

  @override
  String get zoomOut => 'Zoom out';

  @override
  String get searchEntities => 'Find an entity';

  @override
  String get incomingCall => 'Incoming call';

  @override
  String get answerCall => 'Answer';

  @override
  String get callMeLater => 'Call me later';

  @override
  String get callingEllipsis => 'Calling…';

  @override
  String get reconnectingCall => 'Reconnecting';

  @override
  String get agentWorking => 'Working';

  @override
  String get micMuted => 'Muted';

  @override
  String get speakerphone => 'Speaker';

  @override
  String get muteMic => 'Mute';

  @override
  String get unmuteMic => 'Unmute';

  @override
  String get releaseToSend => 'Release to send';

  @override
  String get callEnded => 'Call ended';

  @override
  String get openConversation => 'Open conversation';

  @override
  String get callBack => 'Call back';

  @override
  String get letCallsReachYou => 'Let calls reach you';

  @override
  String get callPermissionsIntro =>
      'Your agents can call you. To ring like a phone call while NeoAgent is in the background or your phone is locked, it needs these.';

  @override
  String get showOverOtherApps => 'Show over other apps';

  @override
  String get showOverOtherAppsDetail =>
      'Brings the call screen up wherever you are.';

  @override
  String get fullScreenCalls => 'Full-screen calls';

  @override
  String get fullScreenCallsDetail => 'Rings over the lock screen.';

  @override
  String get unrestrictedBattery => 'Unrestricted battery';

  @override
  String get unrestrictedBatteryDetail =>
      'Keeps NeoAgent connected so calls arrive.';

  @override
  String get permissionAllowed => 'Allowed';

  @override
  String get triggerSectionCalendar => 'Calendar';

  @override
  String get triggerSectionFiles => 'Files and documents';

  @override
  String get triggerSectionHome => 'Home and media';

  @override
  String get triggerSectionDevices => 'Devices and places';

  @override
  String get triggerSectionTasks => 'Routines';

  @override
  String get messagingMemberJoined => 'Member joined';

  @override
  String get runWhenSomeoneJoinsAServerOrGroup =>
      'Run when someone joins a Discord server, Telegram or WhatsApp group, Slack channel, or Matrix room.';

  @override
  String get messagingMemberLeft => 'Member left';

  @override
  String get runWhenSomeoneLeavesAServerOrGroup =>
      'Run when someone leaves a Discord server, Telegram or WhatsApp group, Slack channel, or Matrix room.';

  @override
  String get messagingReactionAdded => 'Reaction added';

  @override
  String get runWhenSomeoneReactsInAPrivateChat =>
      'Run when an allowed person reacts to a message in a private chat.';

  @override
  String get messagingPlatformDisconnected => 'Messaging disconnected';

  @override
  String get runWhenAMessagingConnectionNeedsYou =>
      'Run when a messaging connection stops and needs you, such as after a logout.';

  @override
  String get googleCalendarEventStarting => 'Google Calendar event starting';

  @override
  String get googleCalendarEventCreated => 'Google Calendar event created';

  @override
  String get runWhenANewGoogleCalendarEventAppears =>
      'Run when a new event or invitation appears.';

  @override
  String get outlookCalendarEventStarting => 'Outlook Calendar event starting';

  @override
  String get nextcloudCalendarEventStarting =>
      'Nextcloud Calendar event starting';

  @override
  String get runMinutesBeforeEachEvent =>
      'Run a set number of minutes before each event.';

  @override
  String get googleDriveFileAdded => 'Google Drive file added';

  @override
  String get runWhenAFileIsAddedToDrive =>
      'Run when a file is added to Drive or a folder in it.';

  @override
  String get googleSheetsRowAdded => 'Google Sheets row added';

  @override
  String get runWhenRowsAreAddedToASheet =>
      'Run when new rows appear in a sheet.';

  @override
  String get onedriveFileAdded => 'OneDrive file added';

  @override
  String get runWhenAFileIsAddedToOnedrive =>
      'Run when a file is added to a OneDrive folder.';

  @override
  String get nextcloudFileAdded => 'Nextcloud file added';

  @override
  String get runWhenAFileIsAddedToNextcloud =>
      'Run when a file is added to a Nextcloud folder.';

  @override
  String get nextcloudShareReceived => 'Nextcloud file shared with you';

  @override
  String get runWhenSomeoneSharesWithYouOnNextcloud =>
      'Run when someone shares a file or folder with you.';

  @override
  String get notionItemAdded => 'Notion database item added';

  @override
  String get runWhenAnItemIsAddedToANotionDatabase =>
      'Run when an item is added to a Notion database.';

  @override
  String get notionItemUpdated => 'Notion database item updated';

  @override
  String get runWhenANotionDatabaseItemChanges =>
      'Run when an item in a Notion database changes.';

  @override
  String get trelloCardEnteredList => 'Trello card added to list';

  @override
  String get runWhenACardIsCreatedInOrMovedIntoAList =>
      'Run when a card is created in or moved into a list.';

  @override
  String get figmaCommentAdded => 'Figma comment added';

  @override
  String get runWhenSomeoneCommentsOnAFigmaFile =>
      'Run when someone comments on a Figma file.';

  @override
  String get githubPrOpened => 'GitHub pull request opened';

  @override
  String get runWhenANewPullRequestIsOpened =>
      'Run when a new pull request is opened in a repository.';

  @override
  String get githubWorkflowRunFailed => 'GitHub workflow run failed';

  @override
  String get runWhenAGithubActionsRunFails =>
      'Run when a GitHub Actions run fails.';

  @override
  String get githubCommitPushed => 'GitHub commit pushed';

  @override
  String get runWhenNewCommitsReachABranch =>
      'Run when new commits reach a branch.';

  @override
  String get mcpServerFailed => 'MCP server failed';

  @override
  String get runWhenAWorkingMcpServerFails =>
      'Run when an MCP server that was working fails or needs sign-in.';

  @override
  String get homeAssistantStateChanged => 'Home Assistant state changed';

  @override
  String get runWhenAHomeAssistantEntityChanges =>
      'Run when an entity changes, reaches a state, or crosses a value.';

  @override
  String get spotifyTrackChanged => 'Spotify track changed';

  @override
  String get runWhenADifferentTrackStartsPlaying =>
      'Run when a different track starts playing.';

  @override
  String get neorecallDailySummaryReady => 'NeoRecall daily summary ready';

  @override
  String get runWhenADaysSummaryIsFinal =>
      'Run when the summary of a day is final.';

  @override
  String get neorecallConversationRecorded => 'NeoRecall conversation recorded';

  @override
  String get runWhenARecordedConversationEnds =>
      'Run when a recorded conversation ends.';

  @override
  String get geofenceTrigger => 'Location geofence';

  @override
  String get runWhenYourPhoneArrivesOrLeaves =>
      'Run when your phone arrives at or leaves a place. Needs location tracking on the phone.';

  @override
  String get healthMetricRecorded => 'Health metric recorded';

  @override
  String get runWhenAHealthReadingArrives =>
      'Run when a synced health reading arrives, optionally above or below a value.';

  @override
  String get wearableConnectionChanged => 'Wearable connected or disconnected';

  @override
  String get runWhenYourWearableConnectsOrDisconnects =>
      'Run when your wearable connects or disconnects.';

  @override
  String get taskRunFinished => 'Another routine finished';

  @override
  String get runWhenAnotherTaskFinishes =>
      'Run after another routine finishes, succeeds, or fails.';

  @override
  String get appPackageOptional => 'App package (optional)';

  @override
  String get appPackageHelper => 'For example com.whatsapp';

  @override
  String get anyPlatform => 'Any platform';

  @override
  String get spaceIdOptional => 'Server, group, channel, or room ID (optional)';

  @override
  String get spaceIdHelper => 'Empty watches every one the bot is in.';

  @override
  String get emojiOptional => 'Emoji (optional)';

  @override
  String get chatIdOptional => 'Chat ID (optional)';

  @override
  String get platformOptional => 'Platform (optional)';

  @override
  String get platformOptionalHelper =>
      'For example whatsapp. Empty watches all.';

  @override
  String get minutesBefore => 'Minutes before';

  @override
  String get calendarIdOptional => 'Calendar ID (optional)';

  @override
  String get calendarIdHelper => 'Empty uses your primary calendar.';

  @override
  String get invitesOnly => 'Only invitations from others';

  @override
  String get nextcloudCalendarPath => 'Calendar';

  @override
  String get nextcloudCalendarPathHelper =>
      'Its name in the Nextcloud calendar list, for example personal';

  @override
  String get folderIdOptionalHelperDrive => 'Empty watches all of Drive.';

  @override
  String get folderIdOptionalHelperOnedrive => 'Empty watches the root folder.';

  @override
  String get driveFolderIdOptional => 'Folder ID (optional)';

  @override
  String get spreadsheetId => 'Spreadsheet ID';

  @override
  String get sheetRange => 'Range';

  @override
  String get sheetRangeHelper => 'The table\'s columns, for example Sheet1!A:E';

  @override
  String get folderPathOptional => 'Folder path (optional)';

  @override
  String get folderPathHelper => 'For example Documents';

  @override
  String get notionDatabaseId => 'Database ID';

  @override
  String get trelloListId => 'List ID';

  @override
  String get figmaFileKey => 'File key';

  @override
  String get figmaFileKeyHelper => 'From the file link: figma.com/file/<key>/…';

  @override
  String get githubRepository => 'Repository';

  @override
  String get workflowOptional => 'Workflow (optional)';

  @override
  String get workflowHelper => 'File name such as ci.yml';

  @override
  String get branchOptional => 'Branch (optional)';

  @override
  String get branchHelper => 'Empty uses the default branch.';

  @override
  String get mcpServerIdOptional => 'MCP server ID (optional)';

  @override
  String get entityId => 'Entity ID';

  @override
  String get entityIdHelper => 'For example binary_sensor.front_door';

  @override
  String get targetStateOptional => 'Target state (optional)';

  @override
  String get targetStateHelper => 'For example on';

  @override
  String get aboveOptional => 'Above (optional)';

  @override
  String get belowOptional => 'Below (optional)';

  @override
  String get placeName => 'Place name';

  @override
  String get latitude => 'Latitude';

  @override
  String get longitude => 'Longitude';

  @override
  String get radiusMeters => 'Radius in meters';

  @override
  String get geofenceTransition => 'When';

  @override
  String get arriving => 'Arriving';

  @override
  String get leaving => 'Leaving';

  @override
  String get healthMetric => 'Health metric';

  @override
  String get healthMetricHelper => 'For example heart_rate, steps, weight';

  @override
  String get wearableTransition => 'When the wearable';

  @override
  String get wearableConnects => 'Connects';

  @override
  String get wearableDisconnects => 'Disconnects';

  @override
  String get sourceTask => 'After routine';

  @override
  String get taskOutcome => 'Outcome';

  @override
  String get anyOutcome => 'Any outcome';

  @override
  String get succeeded => 'Succeeded';

  @override
  String fieldMissingOrInvalidArg1(Object? arg1) {
    return '$arg1 is missing or not valid.';
  }

  @override
  String get triggerSectionMessaging => 'Messaging';

  @override
  String get triggerSectionDeveloper => 'Developer';

  @override
  String get triggerSectionMemory => 'Memory';

  @override
  String get triggerSectionNews => 'News';

  @override
  String get triggerSectionSystem => 'System';

  @override
  String get searchTriggersHint => 'Search triggers, apps, or events';

  @override
  String get noTriggersMatch => 'No trigger matches your search.';

  @override
  String get triggerAccountMissing => 'No account yet';

  @override
  String get pickTriggerKeyboardHint => 'Enter picks the first result';

  @override
  String triggerResultCountArg1(Object? arg1) {
    return '$arg1 triggers';
  }

  @override
  String get addFromSkillsSh => 'Add from skills.sh';

  @override
  String get skillsShHint =>
      'Search above to find skills on skills.sh, or paste a skills.sh link or an `npx skills add` command.';

  @override
  String get noSkillsShMatches => 'No skills.sh skills match this search.';

  @override
  String get installingSkill => 'Installing…';

  @override
  String skillsShInstallsArg1(Object? arg1) {
    return '$arg1 installs';
  }

  @override
  String get authVerify => 'Verify';

  @override
  String get authCreateAccount => 'Create account';

  @override
  String get authNewInviteLink => 'New invite link';

  @override
  String get authShowPassword => 'Show password';

  @override
  String get authHidePassword => 'Hide password';

  @override
  String get authPasswordWillBeRejected => 'too weak, will be rejected';

  @override
  String get authUsernameTooShort => 'Usernames need at least 3 characters.';

  @override
  String get authUsernameTaken => 'That username is already taken.';

  @override
  String get authSignupsClosed =>
      'Sign-ups are closed on this server. Ask the admin for an account.';

  @override
  String authInsecureTransportArg1(Object? arg1) {
    return 'This server only accepts sign-ins over HTTPS. Open $arg1 instead.';
  }

  @override
  String get authInsecureTransport =>
      'This server only accepts sign-ins over HTTPS. Connect to it with an https:// address.';

  @override
  String get authAccountNotFound => 'That account no longer exists.';

  @override
  String get authQrRateLimited =>
      'Too many QR sign-in requests. Wait a moment, then refresh the code.';

  @override
  String get authForgotPasswordAskAdmin =>
      'Forgot your password? Ask your server admin to reset it in Admin → Users.';

  @override
  String get authChangeServer => 'Change server';

  @override
  String authSigningInToArg1(Object? arg1) {
    return 'Signing in to $arg1';
  }

  @override
  String get authNotANeoagentServer =>
      'This address doesn\'t answer like a NeoAgent server. Check the URL and try again.';

  @override
  String authSecureConnectionFailedArg1(Object? arg1) {
    return 'Couldn\'t open a secure (HTTPS) connection to $arg1.';
  }

  @override
  String authNoHttpsOrHttpArg1(Object? arg1) {
    return 'Couldn\'t reach $arg1 over HTTPS, and plain HTTP didn\'t answer either. Check the address and port.';
  }

  @override
  String get adminResetPassword => 'Reset password';

  @override
  String adminResetPasswordForArg1(Object? arg1) {
    return 'Reset password for $arg1';
  }

  @override
  String adminResetPasswordBodyArg1(Object? arg1) {
    return 'Choose a new password for $arg1. They will be signed out on every device and sign in again with this password.';
  }

  @override
  String get adminNewPassword => 'New password';

  @override
  String get adminSetPassword => 'Set password';

  @override
  String get authMissingFields => 'Fill in every required field.';

  @override
  String adminAuditPasswordResetArg1Arg2(Object? arg1, Object? arg2) {
    return '$arg1 reset the password of $arg2';
  }

  @override
  String get adminPasswordUpdated =>
      'Password updated; the user was signed out everywhere.';

  @override
  String get authSignInTitle => 'Sign in to NeoAgent';

  @override
  String get authSignInSubtitle =>
      'Scan with your phone, or use your password.';

  @override
  String get authOrUsePassword => 'or use your password';

  @override
  String get qrLoginWaitingTitle => 'Approve on your phone';

  @override
  String get qrLoginWaitingBody =>
      'Your phone scanned the code. Confirm the login there to finish signing in.';

  @override
  String get qrLoginSigningInOn => 'Signing in on';

  @override
  String get qrLoginLocation => 'Location';

  @override
  String get qrLoginWaitingForApproval => 'Waiting for approval';

  @override
  String get qrLoginCancelAndUsePassword => 'Cancel and use a password';

  @override
  String get qrLoginDeclinedOnPhone =>
      'The login was declined on your phone. Scan the new code to try again.';

  @override
  String get signupKey => 'Sign-up key';

  @override
  String get signupKeyStepSubtitle =>
      'New accounts on this server need a sign-up key. Enter the one you got from an admin.';

  @override
  String get signupKeyChange => 'Change';

  @override
  String get signupKeyRequiredError => 'Enter your sign-up key.';

  @override
  String get signupKeyInvalidError =>
      'That sign-up key isn’t valid. Check it and try again.';

  @override
  String get signupKeyUsedError =>
      'That sign-up key has already been used. Ask an admin for a new one.';

  @override
  String get adminRequireSignupKey => 'Require a sign-up key';

  @override
  String get adminRequireSignupKeyHint =>
      'New accounts need a one-time key from an admin. When off, anyone who can reach this server can register. The first account never needs a key.';

  @override
  String get adminSignupKeyRequiredNotice =>
      'New accounts now need a sign-up key.';

  @override
  String get adminSignupOpenNotice => 'Anyone can register now.';

  @override
  String get signupKeys => 'Sign-up keys';

  @override
  String get signupKeysDescription =>
      'One-time keys for registering while a key is required. Each key creates exactly one account.';

  @override
  String get signupKeysNew => 'New keys';

  @override
  String signupKeysFilterUnused(int count) {
    return 'Unused · $count';
  }

  @override
  String signupKeysFilterUsed(int count) {
    return 'Used · $count';
  }

  @override
  String signupKeysFilterRevoked(int count) {
    return 'Revoked · $count';
  }

  @override
  String signupKeysFilterAll(int count) {
    return 'All · $count';
  }

  @override
  String get signupKeyStatusUnused => 'Unused';

  @override
  String get signupKeyStatusUsed => 'Used';

  @override
  String get signupKeyStatusRevoked => 'Revoked';

  @override
  String get signupKeysExport => 'Export .txt';

  @override
  String get signupKeysCopied => 'Keys copied';

  @override
  String get signupKeyCopied => 'Key copied';

  @override
  String get signupKeysEmpty => 'No keys in this list.';

  @override
  String signupKeyCreatedArg1(String arg1) {
    return 'Created $arg1';
  }

  @override
  String signupKeyUsedByArg1Arg2(String arg1, String arg2) {
    return 'Used by $arg1 on $arg2';
  }

  @override
  String signupKeyUsedByDeletedArg1(String arg1) {
    return 'Used on $arg1 by an account that has since been deleted';
  }

  @override
  String get signupKeyRevokeTitle => 'Revoke this key?';

  @override
  String get signupKeyRevokeMessage =>
      'Nobody will be able to register with it. This can’t be undone.';

  @override
  String get signupKeyRevoked => 'Key revoked.';

  @override
  String signupKeysShowMore(int count) {
    return 'Show $count more';
  }

  @override
  String get signupKeysCreateTitle => 'Create sign-up keys';

  @override
  String get signupKeysCount => 'Number of keys';

  @override
  String get signupKeysCountHelper => '1 to 500';

  @override
  String get signupKeysCountInvalid => 'Enter a number from 1 to 500.';

  @override
  String get signupKeysLabel => 'Label (optional)';

  @override
  String get signupKeysLabelHint => 'e.g. Spring beta testers';

  @override
  String signupKeysCreateAction(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: 'Create $count keys',
      one: 'Create 1 key',
    );
    return '$_temp0';
  }

  @override
  String signupKeysReady(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count keys are ready',
      one: 'Your key is ready',
    );
    return '$_temp0';
  }

  @override
  String get signupKeysReadyHint =>
      'Give each key to one person. Unused keys stay in the list, so you can copy or export them again later.';

  @override
  String get signupKeysSaveDialogTitle => 'Save sign-up keys';

  @override
  String get signupKeysExported => 'Keys exported.';

  @override
  String auditSignupKeysCreated(String actor, int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$actor created $count sign-up keys',
      one: '$actor created a sign-up key',
    );
    return '$_temp0';
  }

  @override
  String auditSignupKeyRevoked(String actor) {
    return '$actor revoked a sign-up key';
  }

  @override
  String get providerChooseUsername => 'Choose your username';

  @override
  String get providerChooseUsernameBody =>
      'Choose an available username to finish creating your account.';

  @override
  String get dataSharingTitle => 'Share usage data';

  @override
  String get dataSharingDescription =>
      'Help the people running this server improve it. Shares how you use NeoAgent, never what you write or store.';

  @override
  String dataSharingSince(String date) {
    return 'Sharing since $date.';
  }

  @override
  String get dataSharingWhatsShared => 'What\'s shared';

  @override
  String get dataSharingIncluded => 'Shared';

  @override
  String get dataSharingExcluded => 'Never shared';

  @override
  String get dataSharingIncludedDevice => 'Device type and app version';

  @override
  String get dataSharingIncludedLocale =>
      'App language and time zone region, such as Europe';

  @override
  String get dataSharingIncludedFeatures =>
      'Which features you have set up, like routines, skills and integrations';

  @override
  String get dataSharingIncludedRuns =>
      'Which tools and models your runs use, with timings and token counts';

  @override
  String get dataSharingIncludedActivity =>
      'When you use NeoAgent, by weekday and hour';

  @override
  String get dataSharingExcludedContent => 'Messages, prompts and replies';

  @override
  String get dataSharingExcludedRuns => 'Run titles, tool inputs and results';

  @override
  String get dataSharingExcludedFiles =>
      'Files, memories and anything else you store';

  @override
  String get dataSharingExcludedIdentity =>
      'Your name, email, IP address and location';

  @override
  String get dataSharingExcludedAccounts =>
      'The accounts you connect integrations with';

  @override
  String get dataSharingPooledNote =>
      'Admins only see totals across everyone who shares, never you on your own. Turn it off any time and you drop out of the totals right away.';

  @override
  String get dataSharingConfirmTitle => 'Share usage data?';

  @override
  String get dataSharingConfirmAction => 'Share';

  @override
  String get sharedUsageTitle => 'Shared usage';

  @override
  String sharedUsageParticipants(int sharing, int total) {
    return '$sharing of $total accounts share usage data. Totals only, no content.';
  }

  @override
  String get sharedUsageEmpty =>
      'Nobody shares usage data yet. People can turn it on under Settings, Profile, Your data.';

  @override
  String get sharedUsageRuns => 'Shared runs';

  @override
  String get sharedUsageAvgDuration => 'Avg. duration';

  @override
  String get sharedUsageCompletedRuns => 'Completed runs';

  @override
  String get sharedUsageStepsPerRun => 'Steps per run';

  @override
  String get sharedUsageDevices => 'Devices';

  @override
  String get sharedUsageAppVersions => 'App versions';

  @override
  String get sharedUsageLanguages => 'Languages';

  @override
  String get sharedUsageRegions => 'Regions';

  @override
  String get sharedUsageFeatures => 'Feature adoption';

  @override
  String get sharedUsageFeaturesDescription =>
      'Share of sharing accounts that have set each one up.';

  @override
  String get sharedUsageTools => 'Tools';

  @override
  String sharedUsageToolsDescription(String range) {
    return 'Most called tools in the last $range.';
  }

  @override
  String sharedUsageToolCalls(String calls) {
    return '$calls calls';
  }

  @override
  String sharedUsageToolFailures(int percent) {
    return '$percent% failed';
  }

  @override
  String get sharedUsageIntegrations => 'Integrations';

  @override
  String get sharedUsageMessaging => 'Messaging channels';

  @override
  String get sharedUsageTriggers => 'How runs start';

  @override
  String get sharedUsageActivity => 'When people use it';

  @override
  String get sharedUsageActivityDescription => 'Runs by weekday and hour, UTC.';

  @override
  String get sharedUsageModels => 'Model performance';

  @override
  String sharedUsageModelDetail(String latency, int cached, String cost) {
    return '$latency avg · $cached% cached · $cost';
  }

  @override
  String sharedUsageAccounts(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count accounts',
      one: '1 account',
    );
    return '$_temp0';
  }

  @override
  String get sharedUsageNoData => 'Nothing in this range.';

  @override
  String get sharedUsageNotReported => 'Not reported yet';

  @override
  String get sharedUsageFeatureAgents => 'More than one agent';

  @override
  String get sharedUsageFeatureTasks => 'Routines';

  @override
  String get sharedUsageFeatureSkills => 'Skills';

  @override
  String get sharedUsageFeatureMcp => 'MCP servers';

  @override
  String get sharedUsageFeatureIntegrations => 'Integrations';

  @override
  String get sharedUsageFeatureMessaging => 'Messaging channels';

  @override
  String get sharedUsageFeatureMemory => 'Memory';

  @override
  String get sharedUsageSearchKeywords =>
      'opt-in data sharing telemetry devices features tools models activity';

  @override
  String get yourOAuthApp => 'Your OAuth app';

  @override
  String oauthAppSetupTitle(String provider) {
    return 'Your $provider OAuth app';
  }

  @override
  String oauthAppSetupIntro(String provider) {
    return 'This server has no global $provider app, so you connect with an OAuth app you register yourself. The client secret is stored encrypted and is never shown again.';
  }

  @override
  String get oauthAppStepCreate => '1. Create the app';

  @override
  String get openDeveloperConsole => 'Open developer console';

  @override
  String get oauthAppStepCallback => '2. Register this callback URL';

  @override
  String get callbackUrlCopied => 'Callback URL copied';

  @override
  String get oauthAppScopes => 'Scopes to allow';

  @override
  String get scopesCopied => 'Scopes copied';

  @override
  String get oauthAppStepCredentials => '3. Paste the app credentials';

  @override
  String get couldNotSaveOAuthApp => 'Could not save the OAuth app.';

  @override
  String removeOAuthAppTitle(String provider) {
    return 'Remove your $provider app?';
  }

  @override
  String get removeOAuthAppBody =>
      'Connected accounts stay listed but stop working until you add an app again.';

  @override
  String get globalIntegrationConfiguration =>
      'Global integration configuration';

  @override
  String get globalIntegrationConfigurationDescription =>
      'Optional server-wide OAuth apps. When an integration has one, every account uses it and cannot add its own. Leave an integration unset and each user sets up their own app instead. Secrets are write-only: leave one blank to keep what is stored.';

  @override
  String get globalStatus => 'Global';

  @override
  String get perUserStatus => 'Per user';

  @override
  String get phoneSyncGuidance =>
      'Share this phone\'s calendars and contacts with your agent. It works with every account already on the phone.';

  @override
  String get phoneSyncElsewhereGuidance =>
      'Open NeoAgent on your phone and turn on sharing there. Your agent then sees the calendars and contacts of every account on that phone.';

  @override
  String get manageOnThisPhone => 'Manage on this phone';

  @override
  String get setUpOnThisPhone => 'Set up on this phone';

  @override
  String get setUpOnPhone => 'Set up on your phone';

  @override
  String emailConnectedArg1(String email) {
    return 'Connected $email';
  }

  @override
  String get couldNotConnectEmail => 'Could not connect this account.';

  @override
  String get emailSetupTitle => 'Connect email & calendar';

  @override
  String get emailChecking => 'Checking your mailbox…';

  @override
  String get emailSetupIntro =>
      'Use an app password from your mail provider. No developer console, ready in a couple of minutes.';

  @override
  String emailOpenArg1(String provider) {
    return 'Open $provider';
  }

  @override
  String get emailStepServers => '1. Enter your servers';

  @override
  String get emailStepPassword => '1. Create an app password';

  @override
  String emailOpenPasswordPageArg1(String provider) {
    return 'Open $provider app passwords';
  }

  @override
  String get emailStepSignIn => '2. Sign in';

  @override
  String get appPassword => 'App password';

  @override
  String get appPasswordHelper =>
      'Spaces don\'t matter. NeoAgent stores it encrypted.';

  @override
  String get emailUsernameOptional => 'Username, if not your email address';

  @override
  String get emailIncludeCalendar => 'Include calendar';

  @override
  String get emailIncludeContacts => 'Include contacts';

  @override
  String get imapServer => 'IMAP server';

  @override
  String get smtpServer => 'SMTP server';

  @override
  String get caldavUrlOptional => 'CalDAV URL (optional)';

  @override
  String get carddavUrlOptional => 'CardDAV URL (optional)';

  @override
  String get alternativeEmail =>
      'Connect your mailbox with an app password, or your calendar by its iCal link. Ready in a couple of minutes.';

  @override
  String get alternativePhone =>
      'Share the calendar and contacts already on your phone through the NeoAgent app.';

  @override
  String get alternativePhoneElsewhere =>
      'Share the calendar and contacts already on your phone. Set it up in the NeoAgent phone app.';

  @override
  String get skipTheDeveloperConsole => 'Skip the developer console';

  @override
  String get phoneSyncPromptTitle => 'Let your agent see your calendar?';

  @override
  String get phoneSyncPromptBody =>
      'Share this phone\'s calendars and contacts so your agent can plan around your day. You can change this anytime in Tools › Integrations.';

  @override
  String get phoneSyncTitle => 'Share this phone\'s calendar & contacts';

  @override
  String get phoneSyncIntro =>
      'Your agent sees the calendars and contacts of every account already on this phone. No developer console, no extra sign-in.';

  @override
  String get phoneSyncPointAccounts =>
      'Works with the Google, Outlook, iCloud and Exchange accounts on this phone.';

  @override
  String get phoneSyncPointPrivate =>
      'Shared only with your NeoAgent server, where it is stored encrypted.';

  @override
  String get phoneSyncPointWrites =>
      'Events your agent adds are created by this phone and sync on as usual.';

  @override
  String get phoneSyncCalendarHint =>
      'Events from 30 days ago to 90 days ahead';

  @override
  String get phoneSyncContacts => 'Contacts';

  @override
  String get phoneSyncContactsHint =>
      'Names, email addresses and phone numbers';

  @override
  String get phoneAlarmTrigger => 'Phone alarm';

  @override
  String get phoneAlarmTriggerHint =>
      'Run when the next shared Android alarm is due, within about a minute. Changes reach the server when the phone syncs.';

  @override
  String get phoneSyncOtherAgent =>
      'This phone shares with another agent. Sharing here moves it to this agent.';

  @override
  String get phoneSyncDenied =>
      'NeoAgent doesn\'t have access yet. Allow it in Settings, then come back.';

  @override
  String get openPhoneSettings => 'Open Settings';

  @override
  String get phoneSyncShare => 'Share with NeoAgent';

  @override
  String get phoneSyncStop => 'Stop sharing';

  @override
  String get phoneSyncWaiting => 'Waiting for the first sync…';

  @override
  String phoneSyncLastSyncedArg1(String time) {
    return 'Last synced $time';
  }

  @override
  String get calendarLink => 'Calendar link';

  @override
  String get calendarLinkHelper =>
      'The calendar\'s iCal address. Anyone with it can read the calendar, so keep it private.';

  @override
  String get calendarLinkName => 'Name (optional)';

  @override
  String get calendarLinkAdded => 'Calendar added';

  @override
  String get toolsApps => 'Apps';

  @override
  String get reconnect => 'Reconnect';

  @override
  String get reconnectNeeded => 'Reconnect needed';

  @override
  String get mixedAccess => 'Mixed access';

  @override
  String disconnectAccountTitle(String account) {
    return 'Disconnect $account?';
  }

  @override
  String disconnectAccountBody(String apps) {
    return 'The agent loses access to $apps through this account.';
  }

  @override
  String get neoRouterServerDescription =>
      'Connect your NeoRouter once and every account here uses it for the work switched on below.';

  @override
  String get neoRouterUserDescription =>
      'Use your own NeoRouter account for the work switched on below instead of this server\'s providers.';

  @override
  String get neoRouterAddress => 'NeoRouter address';

  @override
  String get neoRouterConnect => 'Connect NeoRouter';

  @override
  String neoRouterWaitingArg1(Object? arg1) {
    return 'Approve NeoAgent in NeoRouter. It shows the code $arg1.';
  }

  @override
  String get neoRouterOpenAgain => 'Open again';

  @override
  String neoRouterConnectedArg1(Object? arg1) {
    return 'Connected to $arg1';
  }

  @override
  String get neoRouterUnreachable => 'NeoRouter cannot be reached right now.';

  @override
  String get neoRouterDisconnect => 'Disconnect';

  @override
  String get neoRouterDisconnectBody =>
      'NeoAgent stops using this NeoRouter. To withdraw its key as well, revoke it under API keys in NeoRouter.';

  @override
  String get neoRouterServerInUse =>
      'This server already uses a NeoRouter for everyone. Connect your own NeoRouter account for your own models and budget.';

  @override
  String get neoRouterConnected => 'NeoRouter is connected.';

  @override
  String get neoRouterRoleChat => 'Chat and vision';

  @override
  String get neoRouterRoleSystemOne => 'System One decisions';

  @override
  String get neoRouterRoleTranscription => 'Speech to text';

  @override
  String get neoRouterRoleSpeech => 'Text to speech';

  @override
  String get voiceTextToSpeech => 'Text to speech';

  @override
  String get voiceTtsAutoNeoRouter => 'Automatic (NeoRouter)';

  @override
  String get neoRouterRoleLive => 'Live voice';

  @override
  String get neoRouterRoleEmbeddings => 'Memory search';

  @override
  String get neoRouterRoleImages => 'Image generation';

  @override
  String get neoRouterRoleSearch => 'Web search';

  @override
  String neoRouterModelCountArg1(Object? arg1) {
    return '$arg1 available in your NeoRouter';
  }

  @override
  String get neoRouterNoModels => 'Nothing available in your NeoRouter yet.';

  @override
  String get neoRouterPicksModels =>
      'NeoRouter picks the model for every request, so this pool is not used.';

  @override
  String neoRouterNotAllowedArg1(Object? arg1) {
    return '$arg1 in your NeoRouter, but NeoAgent\'s key may not use them yet (for example paid ones). Allow them for NeoAgent under API keys in NeoRouter.';
  }

  @override
  String get neoRouterNoDecisionModels =>
      'Needs decision models such as Jev. Safety classifiers cannot answer these questions.';

  @override
  String get voiceLiveNoProvider =>
      'No live voice provider is set up. Add an OpenAI or Google AI key, or connect a NeoRouter, under Models → Bring your own key.';

  @override
  String get voiceSttAutoNeoRouter => 'Auto (NeoRouter picks the model)';

  @override
  String get voiceNotOffered => 'No longer offered, pick another';

  @override
  String get agentImport => 'Bring over another agent';

  @override
  String get agentImportDescription =>
      'Copies OpenClaw or Hermes Agent from the server\'s computer (~/.openclaw and ~/.hermes) into your account. Nothing is removed there, and importing twice does not duplicate anything.';

  @override
  String get agentImportNoneFound =>
      'No OpenClaw or Hermes Agent was found in ~/.openclaw or ~/.hermes on the server\'s computer.';

  @override
  String get agentImportWhatComes => 'What comes over';

  @override
  String get agentImportAgentsAlways =>
      'Agents and their personality always come over; everything else is attached to them.';

  @override
  String get agentImportPartKeys => 'Keys and AI providers';

  @override
  String get agentImportPartMemories => 'Memories and notes';

  @override
  String get agentImportPartSkills => 'Skills';

  @override
  String get agentImportPartModel => 'Default model';

  @override
  String get agentImportPartTasks => 'Routines';

  @override
  String get agentImportPartMcp => 'MCP servers';

  @override
  String get agentImportPartChannels => 'Chat apps';

  @override
  String agentImportCountAgents(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count agents',
      one: '1 agent',
    );
    return '$_temp0';
  }

  @override
  String agentImportCountKeys(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count connections',
      one: '1 connection',
    );
    return '$_temp0';
  }

  @override
  String agentImportCountMemories(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count memories',
      one: '1 memory',
    );
    return '$_temp0';
  }

  @override
  String agentImportCountDays(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count days of notes',
      one: '1 day of notes',
    );
    return '$_temp0';
  }

  @override
  String agentImportCountSkills(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count skills',
      one: '1 skill',
    );
    return '$_temp0';
  }

  @override
  String agentImportCountTasks(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count routines',
      one: '1 routine',
    );
    return '$_temp0';
  }

  @override
  String agentImportCountMcp(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count MCP servers',
      one: '1 MCP server',
    );
    return '$_temp0';
  }

  @override
  String agentImportNeedsHandCount(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count things need a hand afterwards',
      one: '1 thing needs a hand afterwards',
    );
    return '$_temp0';
  }

  @override
  String get agentImportFinish => 'Let NeoAgent finish moving in';

  @override
  String get agentImportFinishHint =>
      'After the restart, your agent reworks imported skills for its own tools and rebuilds what the importer left behind. Needs a connected AI.';

  @override
  String get agentImportRun => 'Bring it over';

  @override
  String get agentImportRunning => 'Bringing it over…';

  @override
  String get agentImportMovedIn => 'Moved in';

  @override
  String get agentImportAlreadyMovedIn => 'Everything was already in NeoAgent.';

  @override
  String agentImportAlreadyThere(int count) {
    return '$count already in NeoAgent, left as they were';
  }

  @override
  String get agentImportNeedsHand => 'Needs a hand';

  @override
  String agentImportMore(int count) {
    return '…and $count more in the report.';
  }

  @override
  String agentImportReport(String path) {
    return 'Full report: $path';
  }

  @override
  String agentImportFinishQueued(String name) {
    return 'Queued \"$name\". It starts two minutes after NeoAgent restarts, and you\'ll get a message when it\'s done.';
  }

  @override
  String get agentImportRestartNeeded =>
      'Restart NeoAgent to load everything that came over.';

  @override
  String get agentImportRestarted =>
      'NeoAgent restarted and loaded everything.';

  @override
  String get adminTabMessaging => 'Messaging';

  @override
  String auditMessagingConfigured(Object? actor, Object? platform) {
    return '$actor changed the shared $platform account';
  }

  @override
  String auditMessagingRemoved(Object? actor, Object? platform) {
    return '$actor removed the shared $platform account';
  }

  @override
  String auditMessagingLinked(Object? subject, Object? platform) {
    return '$subject linked to the shared $platform account';
  }

  @override
  String auditMessagingUnlinked(Object? subject, Object? platform) {
    return '$subject unlinked from the shared $platform account';
  }

  @override
  String auditMessagingConflict(Object? subject, Object? platform) {
    return '$subject tried to link a $platform identity already linked to someone else';
  }

  @override
  String get sharedAccountsTitle => 'Shared accounts';

  @override
  String get sharedAccountsIntro =>
      'One bot or number for everyone on this server. People link themselves under Settings › Platforms. Skip this if you\'re the only one using this server.';

  @override
  String get sharedAccountTelegramPitch =>
      'One bot that anyone on this server can link to';

  @override
  String get sharedAccountWhatsappPitch =>
      'One number that anyone on this server can message';

  @override
  String get sharedAccountStatusLive => 'Live';

  @override
  String get sharedAccountStatusStarting => 'Connecting';

  @override
  String get sharedAccountStatusFailed => 'Needs attention';

  @override
  String get sharedAccountStatusOff => 'Off';

  @override
  String get sharedAccountStatusNotSetUp => 'Not set up';

  @override
  String get sharedAccountTelegramStepBot =>
      'Create a bot with @BotFather and copy its token.';

  @override
  String get sharedAccountTelegramStepToken => 'Paste the token here.';

  @override
  String get sharedAccountBotToken => 'Bot token';

  @override
  String get sharedAccountTokenMissing => 'Paste the bot token first.';

  @override
  String get sharedAccountShowToken => 'Show token';

  @override
  String get sharedAccountHideToken => 'Hide token';

  @override
  String get sharedAccountConnect => 'Connect';

  @override
  String get sharedAccountTurnOn => 'Turn on';

  @override
  String get sharedAccountTurnOff => 'Turn off';

  @override
  String get sharedAccountReconnect => 'Reconnect';

  @override
  String get sharedAccountReplaceToken => 'Replace token';

  @override
  String get sharedAccountRemove => 'Remove';

  @override
  String get sharedAccountMore => 'More';

  @override
  String get sharedAccountRetry => 'Try again';

  @override
  String get sharedAccountShowQr => 'Show QR code';

  @override
  String get sharedAccountWhatsappWarning =>
      'Use a number you can spare. WhatsApp can ban automated numbers, and everyone on this account would lose access.';

  @override
  String get sharedAccountScanStepOpen =>
      'Open WhatsApp on the phone with the shared number.';

  @override
  String get sharedAccountScanStepDevices =>
      'Go to Linked devices and tap Link a device.';

  @override
  String get sharedAccountScanStepPoint => 'Point the camera at this code.';

  @override
  String get sharedAccountTelegramFailed =>
      'Telegram rejected this token. Copy it from @BotFather again and paste it below.';

  @override
  String get sharedAccountWhatsappFailed =>
      'WhatsApp ended this session, so linked people can\'t use it. Scan a new code to bring it back.';

  @override
  String get sharedAccountAvailable => 'Offer to users';

  @override
  String get sharedAccountAvailableHint =>
      'Off hides this account and stops it answering anyone. Links are kept.';

  @override
  String get sharedAccountAllowPersonal => 'Allow personal accounts';

  @override
  String get sharedAccountAllowPersonalHint =>
      'Off stops people connecting their own account here. Existing connections and admins aren\'t affected.';

  @override
  String get adminMessagingSearchKeywords =>
      'shared instance telegram whatsapp bot number link users';

  @override
  String get sharedMessagingBadge => 'Shared account';

  @override
  String get sharedMessagingUseShared => 'Use the shared account';

  @override
  String get sharedMessagingUseOwn => 'Use my own account';

  @override
  String get sharedMessagingUseOwnHint =>
      'Connect your own bot or number and manage it yourself.';

  @override
  String get sharedMessagingNewCode => 'Get a new code';

  @override
  String get sharedMessagingCopyCode => 'Copy code';

  @override
  String get sharedMessagingCopied => 'Copied';

  @override
  String get sharedMessagingScanHint =>
      'Scan with your phone to open the chat there';

  @override
  String get sharedMessagingCodeNote =>
      'Treat this code like a password: whoever sends it can use your agent.';

  @override
  String get sharedMessagingCodeExpired => 'This code has expired.';

  @override
  String get sharedMessagingWaiting => 'Waiting for your message…';

  @override
  String get sharedMessagingLinkedHint =>
      'Message that chat any time to reach this agent.';

  @override
  String get sharedMessagingDone => 'Done';

  @override
  String get sharedMessagingIdentityTaken =>
      'That account is already linked to someone else on this server. They need to disconnect it first.';

  @override
  String sharedAccountRemoveTitle(Object? label) {
    return 'Remove the shared $label account?';
  }

  @override
  String sharedAccountRemoveBody(Object? count) {
    return '$count linked people will lose access until they connect again.';
  }

  @override
  String sharedAccountRemoved(Object? label) {
    return 'Removed the shared $label account.';
  }

  @override
  String sharedAccountLinkedCount(Object? count) {
    return '$count linked';
  }

  @override
  String sharedMessagingTitle(Object? platform) {
    return 'Connect $platform';
  }

  @override
  String sharedMessagingMovesLink(Object? platform) {
    return 'Your $platform is linked to another agent. Linking here moves it to this one.';
  }

  @override
  String sharedMessagingOpenAndSend(Object? platform) {
    return 'Open $platform on the account you want to use and send this code. It fills in by itself.';
  }

  @override
  String sharedMessagingSendCode(Object? account) {
    return 'Send this code to $account from the account you want to use.';
  }

  @override
  String sharedMessagingOpenApp(Object? platform) {
    return 'Open $platform';
  }

  @override
  String sharedMessagingLinked(Object? platform, Object? identity) {
    return '$platform linked as $identity';
  }

  @override
  String get messagingHubSubtitle =>
      'Link the chat app you already use, then message your agent like anyone else.';

  @override
  String get messagingHubOfferTagline =>
      'Nothing to set up. Your chats stay yours, and only you reach your agent.';

  @override
  String get messagingHubAdvanced => 'Advanced';

  @override
  String get messagingHubYourApps => 'Your apps';

  @override
  String get messagingHubAddApp => 'Add an app';

  @override
  String get messagingHubShowFewer => 'Show fewer';

  @override
  String get messagingHubConnected => 'Connected';

  @override
  String get messagingHubConnecting => 'Connecting…';

  @override
  String get messagingHubNotRunning => 'Not running';

  @override
  String get messagingHubDisabled => 'Not available on this server';

  @override
  String get messagingHubReconnect => 'Reconnect';

  @override
  String get messagingHubDisconnect => 'Disconnect';

  @override
  String get messagingHubMoreSettings => 'More settings';

  @override
  String get messagingHubMoreSettingsHint => 'Group chats and recent activity';

  @override
  String get onboardingMessagingTitle => 'Message your agent from anywhere.';

  @override
  String get onboardingMessagingDescription =>
      'Connect a chat app to reach your agent outside NeoAgent. Setup depends on the app; you can do this later.';

  @override
  String get onboardingMessagingOtherApps => 'Other apps';

  @override
  String get onboardingMessagingAllSet =>
      'You can now message your agent there.';

  @override
  String messagingHubTitle(Object? agent) {
    return 'Reach $agent anywhere';
  }

  @override
  String messagingHubLink(Object? platform) {
    return 'Link $platform';
  }

  @override
  String messagingHubShowAll(Object? count) {
    return 'Show all $count apps';
  }

  @override
  String messagingHubConnectedAs(Object? identity) {
    return 'Connected as $identity';
  }

  @override
  String messagingHubManage(Object? platform) {
    return 'Manage $platform';
  }

  @override
  String get onboardingModelTitle => 'Connect an AI.';

  @override
  String get onboardingModelNeededDescription =>
      'NeoAgent needs a model to think with. This is the only thing it can\'t do without.';

  @override
  String get onboardingModelReady =>
      'Connected. NeoAgent picks the best model for each task.';

  @override
  String get onboardingModelChoose => 'Choose a specific model';

  @override
  String get onboardingModelUseKey => 'Use an API key instead';

  @override
  String get onboardingComputerPermissions => 'What it may do on this computer';

  @override
  String get onboardingAlmostTitle => 'Almost there.';

  @override
  String get onboardingAlmostDescription =>
      'NeoAgent can\'t answer until it has an AI model. You can add one any time under Settings › Models.';

  @override
  String get onboardingRecapModel => 'AI model ready';

  @override
  String get onboardingRecapNoModel => 'No AI model yet';

  @override
  String get onboardingRecapNoMessaging =>
      'No chat app yet. Add one later under Settings › Platforms.';

  @override
  String onboardingModelSignInHint(Object? provider) {
    return 'Sign in and approve NeoAgent. No key to copy, ready in seconds.';
  }

  @override
  String onboardingRecapMessaging(Object? apps) {
    return 'Reachable on $apps';
  }

  @override
  String onboardingRecapRoutines(Object? count) {
    return 'Routines running: $count';
  }

  @override
  String get agentNameRequired => 'Enter a name for this agent.';

  @override
  String get agentIdentifier => 'Agent identifier';

  @override
  String get agentIdentifierHint =>
      'Used to address this agent. Suggested from the name; you can edit it.';

  @override
  String get uxAdvancedSettings => 'Advanced settings';

  @override
  String get uxSelected => 'Selected';

  @override
  String uxFieldRequired(String field) {
    return 'Enter $field.';
  }

  @override
  String get uxTaskInstructions => 'What should the agent do?';

  @override
  String get uxTaskEnabledHint =>
      'When enabled, this routine runs when its trigger fires. Switch off to save it without running automatically.';

  @override
  String get uxSettingsSaveHint =>
      'Changes save automatically unless a Save button is shown.';

  @override
  String get uxSettingsSaveFailed =>
      'A change could not be saved. Check the error below.';

  @override
  String get uxAdminUsers => 'Users';

  @override
  String get uxAdminConfiguration => 'Configuration';

  @override
  String get uxAdminAnalytics => 'Analytics';

  @override
  String get uxMemoryEmptyHint =>
      'No memories yet. Ask this agent to remember something in chat, or add a memory here. Memories belong to the selected agent.';

  @override
  String get uxMemoryFacts => 'Facts';

  @override
  String get uxMemoryEntities => 'Entities';

  @override
  String get uxMemoryReflections => 'Reflections';

  @override
  String get uxMemoryDocuments => 'Documents';

  @override
  String get uxOpenChat => 'Open chat';

  @override
  String get uxModelSkipHint =>
      'You can explore first, but chat and routines need a model before they can run.';

  @override
  String get taskDeliverySharedTitle => 'Shared accounts only reach you';

  @override
  String taskDeliverySharedDetail(Object? platforms) {
    return '$platforms uses this server\'s shared account, so results can only go to your own chat there.';
  }

  @override
  String get adminUpdatesHint =>
      'NeoAgent updates itself from GitHub. Your chats, settings and accounts are kept.';

  @override
  String get adminUpdateChannelHint =>
      'Stable follows main. Beta gets new features first.';

  @override
  String get adminUpdateCheckNow => 'Check now';

  @override
  String get adminUpdateNeverChecked => 'Not checked yet';

  @override
  String adminUpdateCheckedAgo(String time) {
    return 'Checked $time';
  }

  @override
  String get adminUpdateUpToDate => 'You have the latest version';

  @override
  String get adminUpdateCheckFailed =>
      'Couldn\'t reach GitHub. Showing the last result.';

  @override
  String get adminUpdateContainerHint =>
      'NeoAgent runs from a container image. Update the image instead of the code inside it, from the Docker host in the folder with your Compose file. The data volume is kept.';

  @override
  String get adminUpdateManagedHint =>
      'This is a managed deployment. Updates are handled by whoever runs it.';

  @override
  String get adminUpdateNotGitHint =>
      'This install did not come from Git, so it cannot update itself. Run neoagent update in a terminal.';

  @override
  String get adminUpdateDetails => 'Details of the last update';

  @override
  String adminUpdateReadyTitle(String version) {
    return 'Version $version is ready';
  }

  @override
  String adminUpdateReadySubtitle(String current, String channel) {
    return 'You have $current · $channel channel';
  }

  @override
  String get adminUpdateWhatsNew => 'What\'s new';

  @override
  String adminUpdateConfirmTitle(String version) {
    return 'Update to $version?';
  }

  @override
  String get adminUpdateConfirmMessage =>
      'NeoAgent saves a backup, installs the new version and restarts. This takes a few minutes. If anything fails, it goes back to the current version.';

  @override
  String get adminUpdatingTitle => 'Updating NeoAgent';

  @override
  String adminUpdatingToTitle(String version) {
    return 'Updating to $version';
  }

  @override
  String get adminUpdateReconnecting => 'Restarting NeoAgent…';

  @override
  String get adminUpdateHandsOff =>
      'Nothing to do here. This page reconnects by itself when NeoAgent is back.';

  @override
  String adminUpdateDoneTitle(String version) {
    return 'Updated to $version';
  }

  @override
  String get adminUpdateDoneReloading =>
      'Reloading the app to load the new version…';

  @override
  String get adminUpdateReload => 'Reload';

  @override
  String get adminUpdateFailedTitle => 'The update did not finish';

  @override
  String get technicalDetails => 'Technical details';

  @override
  String get approvalReview => 'Review';

  @override
  String get approvalExpired => 'This request expired, so nothing was run.';

  @override
  String get requestTookTooLong =>
      'That took too long and was stopped. Please try again.';

  @override
  String get usageLimitReached =>
      'I have reached my usage limit and can’t reply right now.';

  @override
  String get tailscaleServiceAccess => 'Service access';

  @override
  String get tailscaleServiceAccessHelp =>
      'Only listed service operations are allowed. Paths include the exact query string. All HTTP calls require Read/Write access, including GET. Your cloud computer rejects incoming Tailscale connections.';

  @override
  String get tailscaleServiceValidation =>
      'Select a peer, a port from 1 to 65535, an exact path starting with /, and at least one method.';

  @override
  String get tailscalePeer => 'Peer';

  @override
  String get tailscaleExactPath => 'Exact path and query string';

  @override
  String get tailscaleSignInBrowser =>
      'Sign in to Tailscale in your browser, then return here. Your account connects automatically after you approve it. If the sign-in page didn’t open, your browser may have blocked the popup. Click “Open Tailscale sign-in” below to continue.';

  @override
  String get tailscaleOpenSignIn => 'Open Tailscale sign-in';

  @override
  String get agentsPageIntro =>
      'Each agent is a lasting specialist with its own chat and memory. They pass work to each other in the background, and you stay in charge.';

  @override
  String get agentsResponsibleFor => 'Responsible for';

  @override
  String agentsSetUpBy(Object? name) {
    return 'Set up by $name';
  }

  @override
  String agentsSetUpByWithReason(Object? name, Object? reason) {
    return 'Set up by $name: $reason';
  }

  @override
  String get agentsChat => 'Chat';

  @override
  String get agentsCreationTitle => 'New agents';

  @override
  String get agentsCreationLabel =>
      'When an agent wants to set up another agent';

  @override
  String get agentsCreationNever => 'Never';

  @override
  String get agentsCreationAsk => 'Ask me';

  @override
  String get agentsCreationAllow => 'Allow';

  @override
  String get agentsCreationNeverHint => 'Only you add agents.';

  @override
  String get agentsCreationAskHint =>
      'You approve each new agent first. Recommended.';

  @override
  String get agentsCreationAllowHint =>
      'Agents may set up a specialist when a lasting job needs one. You can change or archive it any time.';

  @override
  String get agentsCreationCategory => 'Set up new agents';

  @override
  String get agentsCreationCategoryHint =>
      'An agent creates another lasting agent on your account.';

  @override
  String get agentTasksTitle => 'Work between agents';

  @override
  String get agentTasksDescription =>
      'What your agents handed to each other, open work first.';

  @override
  String get agentTasksEmpty => 'Nothing handed over yet';

  @override
  String get agentTasksEmptyHint =>
      'When an agent passes work to a specialist, it shows up here.';

  @override
  String agentTaskAsked(Object? requester, Object? owner) {
    return '$requester asked $owner';
  }

  @override
  String agentTaskHandedOver(Object? requester, Object? owner) {
    return '$requester handed over to $owner';
  }

  @override
  String get agentTaskQueued => 'Queued';

  @override
  String get agentTaskWorking => 'Working';

  @override
  String get agentTaskWaiting => 'Waiting';

  @override
  String get agentTaskNeedsAnswer => 'Needs an answer';

  @override
  String get agentTaskDone => 'Done';

  @override
  String get agentTaskFailed => 'Failed';

  @override
  String get agentTaskCancelled => 'Stopped';

  @override
  String get agentTaskStop => 'Stop';

  @override
  String get agentTaskShowResult => 'Show result';

  @override
  String get agentTaskHideResult => 'Hide result';

  @override
  String agentTaskFrom(Object? name) {
    return 'Task from $name';
  }

  @override
  String agentTaskTakenOverFrom(Object? name) {
    return 'Taken over from $name';
  }

  @override
  String get agentsPermissionsTitle => 'What this agent may do';

  @override
  String get agentsPermissionsHint =>
      'Only ever stricter than your account\'s tool permissions.';

  @override
  String get agentsPermissionAsAccount => 'As account';

  @override
  String get agentsPermissionAskFirst => 'Ask first';

  @override
  String get agentsPermissionNotAllowed => 'Not allowed';

  @override
  String agentsNotAllowedList(Object? list) {
    return 'Not allowed: $list';
  }

  @override
  String agentsAsksFirstList(Object? list) {
    return 'Asks first: $list';
  }

  @override
  String get agentsWorkingWithOthers => 'Working with other agents';

  @override
  String get agentsCanHandOff => 'Can pass work to other agents';

  @override
  String get agentsCanHandOffHint =>
      'It decides for itself when another agent is the better fit.';

  @override
  String get agentsOnlyTheseAgents => 'Only to the agents I pick';

  @override
  String get agentsCanTakeWork => 'Other agents can give it work';

  @override
  String get agentsCanTakeWorkHint => 'Turn off to keep this agent to itself.';

  @override
  String get agentsResponsibilityHint =>
      'What this agent takes care of. Other agents use it to decide what to give it.';

  @override
  String get agentsDescriptionHint =>
      'Optional. One line on what it is good at.';

  @override
  String get skillsInstalled => 'Installed';

  @override
  String get skillsDiscover => 'Discover';

  @override
  String get skillsOnSkillsSh => 'On skills.sh';

  @override
  String get skillsSearchHint => 'Search skills or skills.sh';

  @override
  String get skillsNoneInstalled =>
      'No skills installed yet. Get one from skills.sh below, upload a zip of skills, or write your own.';

  @override
  String get skillsShelfPopular => 'Popular';

  @override
  String get skillsShelfTrending => 'Trending';

  @override
  String get skillsTopicDocuments => 'Documents';

  @override
  String get skillsTopicBrowser => 'Browser';

  @override
  String get skillsTopicResearch => 'Research';

  @override
  String get skillsTopicWriting => 'Writing';

  @override
  String get skillsTopicDesign => 'Design';

  @override
  String get skillsTopicCoding => 'Coding';

  @override
  String get skillsTopicData => 'Data';

  @override
  String get skillsTopicMarketing => 'Marketing';

  @override
  String get skillsGet => 'Get';

  @override
  String get skillsOfficial => 'Official';

  @override
  String get skillOriginBuiltIn => 'Built-in';

  @override
  String get skillOriginLearned => 'Learned';

  @override
  String get skillOriginYours => 'Yours';

  @override
  String get skillDiscardTitle => 'Discard changes?';

  @override
  String skillDiscardBody(String name) {
    return 'Your edits to $name are not saved.';
  }

  @override
  String get skillBuiltInEditHint =>
      'Built-in skill. Saving an edit gives you your own copy; other people keep the original.';

  @override
  String skillBuiltInDeleteBody(String name) {
    return '$name is removed from your skills. Other people on this instance keep it.';
  }

  @override
  String get skillLibraryUpload => 'Upload skill library';

  @override
  String get skillLibraryUnreadable =>
      'This file could not be read. Try choosing it again.';

  @override
  String get skillLibrarySkippedTitle => 'Skipped';

  @override
  String skillLibrarySkillCount(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count skills',
      one: '1 skill',
    );
    return '$_temp0';
  }

  @override
  String get bitwardenVault => 'Vault';

  @override
  String get bitwardenLock => 'Lock';

  @override
  String get integrationConfigured => 'Configured';

  @override
  String get showMore => 'Show more';

  @override
  String get showLess => 'Show less';

  @override
  String get adminExtraModels => 'Extra models';

  @override
  String adminExtraModelsIntro(String username) {
    return 'These models are switched off for everyone. Tick the ones $username may use anyway. Runs on them still count toward this account\'s rate limits.';
  }

  @override
  String get adminExtraModelsEmpty =>
      'No models are switched off for everyone, so there is nothing extra to grant.';

  @override
  String get adminExtraModelsSearch => 'Search models';

  @override
  String adminExtraModelsCount(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count extra models',
      one: '1 extra model',
    );
    return '$_temp0';
  }

  @override
  String adminExtraModelsSaved(String username) {
    return 'Saved extra models for $username';
  }

  @override
  String auditModelsChanged(String actor, String subject) {
    return '$actor changed which extra models $subject can use';
  }

  @override
  String get modelAdminGranted => 'Granted';

  @override
  String get modelAdminGrantedHint =>
      'An admin granted you this model. It is switched off for everyone else.';

  @override
  String get sharedWebPages => 'Shared web pages';

  @override
  String get sharedWebPagesDescription =>
      'Web apps the agent runs on its computer, published at a public link on this server. Anyone with the link can open them while the computer and the app run. Visitors see a note that a user, not NeoAgent, made the page.';

  @override
  String get allowWebPageSharing => 'Let the agent share web pages';

  @override
  String get allowWebPageSharingDescription =>
      'When this is off, the agent cannot share pages and every shared link stops working. Sharing asks for your approval unless your security settings allow it.';

  @override
  String get noSharedWebPages => 'Nothing is shared right now.';

  @override
  String get stopSharing => 'Stop sharing';

  @override
  String sharedWebPageStopped(String name) {
    return 'Stopped sharing $name';
  }

  @override
  String sharedWebPagePortArg1(Object port) {
    return 'Port $port';
  }

  @override
  String get sharedWebPagesOffline =>
      'Your computer is off, so shared links show an offline page until it runs again.';

  @override
  String get sharedWebPagesUnsupported =>
      'This server runs tools directly on its own machine, so there is no computer to share pages from.';

  @override
  String get adminWebSharing => 'Let agents share web pages';

  @override
  String get adminWebSharingDescription =>
      'Agents can publish web apps from their computers at a public link on this server. When this is off, nobody sees the option, the tool is gone and every shared link stops working. Applies right away.';

  @override
  String get pairPhone => 'Pair a phone';

  @override
  String get pairPhoneDescription =>
      'Show a QR code that signs the NeoAgent app on a phone in to this account, without typing the server address or a password.';

  @override
  String get pairTitle => 'Pair a phone';

  @override
  String get pairInstructions =>
      'Open the NeoAgent app on your phone, tap “Scan QR code” on its sign-in screen and point the camera at this code.';

  @override
  String get pairQrSemantics => 'QR code to pair a phone';

  @override
  String get pairWaiting => 'Waiting for the phone';

  @override
  String pairExpiresIn(String time) {
    return 'Expires in $time';
  }

  @override
  String get pairExpired => 'Code expired';

  @override
  String get pairNewCode => 'New code';

  @override
  String pairPairedWith(String device) {
    return 'Paired with $device ✓';
  }

  @override
  String get pairUnknownDevice => 'your phone';

  @override
  String get pairCantScan => 'Can\'t scan? Open this link on the phone:';

  @override
  String get pairLandingTitle => 'Pair with the NeoAgent app';

  @override
  String get pairLandingPhoneBody =>
      'This link signs in the NeoAgent app on this phone. Install the app if you haven\'t, then open the link in it. The code works for five minutes.';

  @override
  String get pairLandingOpenApp => 'Open in NeoAgent app';

  @override
  String get pairLandingGetApp => 'Get the app';

  @override
  String get pairLandingComputerBody =>
      'This link is meant for your phone. Open it there, or scan the QR code with the NeoAgent app.';

  @override
  String get pairLandingInvalid =>
      'This pairing link is incomplete. Show a new code under Settings › Sign-in & security › Pair a phone.';

  @override
  String get pairLandingOpenNeoagent => 'Open NeoAgent';

  @override
  String get signInScanQr => 'Scan QR code';

  @override
  String get signInScanQrHint =>
      'On a signed-in computer, open Settings › Sign-in & security › Pair a phone.';

  @override
  String get scanTitle => 'Scan QR code';

  @override
  String get scanPrimeTitle => 'Use the camera to scan';

  @override
  String get scanPrimeBody =>
      'NeoAgent uses the camera only to read the QR code. Nothing is recorded or uploaded.';

  @override
  String get scanPrimeAllow => 'Allow camera';

  @override
  String get scanPairingHint =>
      'Point the camera at the QR code under Settings › Sign-in & security › Pair a phone';

  @override
  String get scanWrongPairingCode => 'That\'s not a NeoAgent pairing code';

  @override
  String get scanTorchOn => 'Turn on the light';

  @override
  String get scanTorchOff => 'Turn off the light';

  @override
  String get scanDeniedTitle => 'Camera access is off';

  @override
  String get scanDeniedBodyIos =>
      'Allow NeoAgent to use the camera in Settings, or sign in with your password instead.';

  @override
  String get scanDeniedBodyAndroid =>
      'Allow the camera when asked, or turn it on under Settings › Apps › NeoAgent › Permissions. You can also sign in with your password.';

  @override
  String get scanOpenSettings => 'Open Settings';

  @override
  String get scanFailedTitle => 'The camera didn\'t start';

  @override
  String get scanFailedBody =>
      'Close other apps that use the camera and try again.';

  @override
  String get accountExportDescription =>
      'Download a copy of your account data as a JSON file.';

  @override
  String get accountExportSaved => 'Your data export was saved.';

  @override
  String get accountDeleteAdminBlocked =>
      'Admin accounts can’t delete themselves. The server operator removes admin first with `neoagent admin revoke <username>`.';

  @override
  String accountTypeToConfirm(String arg1) {
    return 'Type $arg1 to confirm';
  }

  @override
  String get adminEmailSendWith => 'Send with';

  @override
  String get adminEmailSendWithSmtp => 'SMTP server (below)';

  @override
  String get adminEmailSendWithMailboxHelper =>
      'Account email is sent from this NeoRouter mailbox, so no SMTP server is needed.';

  @override
  String get adminEmailNeoRouterMailboxHint =>
      'To use a NeoRouter mailbox, allow this app to send from it in NeoRouter under API keys → Email access.';

  @override
  String get adminEmailNeoRouterMailOff =>
      'Email is turned off in NeoRouter. Turn it on there under Extensions.';

  @override
  String get adminProvidersModels => 'AI models';

  @override
  String get adminProvidersFeatures => 'Features';

  @override
  String get adminProvidersAdvanced => 'Address overrides';

  @override
  String get adminModelSetupDone =>
      'An AI model works now, so NeoAgent can answer again.';

  @override
  String get adminModelSetupBackToChat => 'Back to chat';

  @override
  String get adminModelSetupNoProvider =>
      'Nobody on this server can chat yet: no AI provider is connected. Add a key for one below and every account can use it right away.';

  @override
  String get adminModelSetupNoModel =>
      'A provider is connected, but no chat model works right now. Check which models are switched on.';

  @override
  String get adminModelSetupOpenModels => 'Open Models';

  @override
  String get noAiModelChatBodyAdmin =>
      'NeoAgent needs an AI model to answer. Connect a provider for everyone on this server, or add a key just for your account.';

  @override
  String get noAiModelSetUpForEveryone => 'Set up for everyone';

  @override
  String get noAiModelJustForMe => 'Just for me';

  @override
  String get onboardingEyebrowServer => 'Your server';

  @override
  String get onboardingServerTitle => 'Connect an AI for everyone.';

  @override
  String get onboardingServerDescription =>
      'You run this server. Add one AI provider and every account on it can chat right away, without a key of their own.';

  @override
  String onboardingServerKeyNoModels(String providers) {
    return 'A key for $providers is saved, but no model works with it yet. Check the key or try another provider.';
  }

  @override
  String get onboardingServerMoreProviders => 'More providers';

  @override
  String get onboardingServerJustForMe => 'Only for my account';

  @override
  String get onboardingServerJustForMeHint =>
      'Sign in or use your own key. Other accounts won\'t use it.';

  @override
  String get onboardingServerLaterHint =>
      'You can add more providers, choose which models people may use and set limits any time under Admin.';

  @override
  String get onboardingServerNeedsKey => 'API key';

  @override
  String get onboardingServerNeedsAddress => 'Server address';

  @override
  String get replaceKey => 'Replace';

  @override
  String get onboardingModelNoSharedHint =>
      'No AI is shared on this server yet. Connect your own below, or ask your admin to set one up for everyone.';

  @override
  String get onboardingAlmostDescriptionAdmin =>
      'NeoAgent can\'t answer until this server has an AI provider. Admin › Providers opens next so you can add one.';

  @override
  String get onboardingOpenProviders => 'Set up providers';

  @override
  String get catalogCategoryEngineering => 'Engineering';

  @override
  String get catalogCategoryProductivity => 'Productivity';

  @override
  String get catalogCategoryDesign => 'Design';

  @override
  String get catalogCategoryFinance => 'Finance';

  @override
  String get catalogCategoryGrowth => 'Growth';

  @override
  String get catalogCategoryData => 'Data';

  @override
  String get catalogCategoryAutomation => 'Automation';

  @override
  String get catalogCategoryTools => 'Tools';

  @override
  String get catalogCategoryWeb => 'Web';

  @override
  String get catalogCategoryModels => 'Models';

  @override
  String get mcpApps => 'Apps';

  @override
  String get mcpSuggested => 'Suggested for you';

  @override
  String get mcpNotConnected => 'Not connected';

  @override
  String get mcpNoServersYet =>
      'No servers yet. Connect an app below, or paste a server\'s URL or config.';

  @override
  String get mcpNoAppsMatch => 'No apps match.';

  @override
  String get mcpAuthSignIn => 'Sign in';

  @override
  String get mcpAuthToken => 'API token';

  @override
  String get mcpAuthOpen => 'No sign-in';

  @override
  String mcpAppConnected(String name) {
    return '$name is connected';
  }

  @override
  String mcpServersConnected(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count servers connected',
      one: '1 server connected',
    );
    return '$_temp0';
  }

  @override
  String mcpConnectApp(String name) {
    return 'Connect $name';
  }

  @override
  String get mcpTokenHint =>
      'Paste the API token from this app\'s settings. It is stored encrypted on your server.';

  @override
  String get mcpWhereToGetToken => 'Where to get it';

  @override
  String get mcpConnectCustom => 'Connect custom MCP';

  @override
  String get mcpPasteSubtitle =>
      'Paste a server URL, an mcp.json, or a claude mcp add command';

  @override
  String get mcpPasteHint => 'https://mcp.example.com/mcp';

  @override
  String get mcpPasteNothingFound => 'No MCP server found in this text.';

  @override
  String get mcpPasteTokenMissing =>
      'The snippet leaves the token out. Paste it here.';

  @override
  String mcpConnectCount(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: 'Connect $count',
      one: 'Connect',
    );
    return '$_temp0';
  }

  @override
  String get mcpSetUpManually => 'Set up manually';

  @override
  String get mcpSkippedLocalProcess =>
      'Runs a program on the computer. NeoAgent connects to remote servers only.';

  @override
  String get mcpSkippedInvalidUrl => 'Not a valid https address.';

  @override
  String get mcpToolsTitle => 'Tools';

  @override
  String get mcpToolsWhenRunning =>
      'Start the server to choose which of its tools the agent may use.';

  @override
  String mcpToolsOnCount(int on, int total) {
    return '$on of $total on';
  }

  @override
  String get mcpToolsAllOn => 'Turn all on';

  @override
  String get mcpToolsAllOff => 'Turn all off';

  @override
  String get mcpTransport => 'Transport';

  @override
  String get mcpTransportStreamable => 'Streamable HTTP';

  @override
  String get mcpTransportSse => 'SSE';

  @override
  String get hubDiscoverTitle => 'Skill packs & plugins';

  @override
  String get hubNoMatches => 'No packages match.';

  @override
  String get hubKind => 'Kind';

  @override
  String get hubKindPlugins => 'Plugins';

  @override
  String get hubKindSkillPacks => 'Skill packs';

  @override
  String get hubSort => 'Sort';

  @override
  String get hubSortStars => 'Most starred';

  @override
  String get hubSortNewest => 'Newest';

  @override
  String get hubSortUpdated => 'Recently updated';

  @override
  String get hubTierVerified => 'Verified';

  @override
  String get hubTierCommunity => 'Community';

  @override
  String get hubCheckForUpdates => 'Check for updates';

  @override
  String hubUpdateAll(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: 'Update $count',
      one: 'Update 1',
    );
    return '$_temp0';
  }

  @override
  String hubUpdateAllDone(int updated, int held) {
    String _temp0 = intl.Intl.pluralLogic(
      updated,
      locale: localeName,
      other: '$updated packages updated',
      one: '1 package updated',
      zero: 'Nothing updated',
    );
    String _temp1 = intl.Intl.pluralLogic(
      held,
      locale: localeName,
      other: ' · $held held for review',
      zero: '',
    );
    return '$_temp0$_temp1';
  }

  @override
  String get hubUpdateAvailable => 'Update';

  @override
  String get hubUpdateHeld => 'Update held';

  @override
  String get hubUpdateHeldBody =>
      'This update was held because it looks riskier than the installed version.';

  @override
  String get hubUpdateNow => 'Update now';

  @override
  String get hubUpdateAnyway => 'Update anyway';

  @override
  String get hubReviewUpdate => 'Review update';

  @override
  String get hubAutoUpdate => 'Update automatically';

  @override
  String get hubViewSource => 'View source';

  @override
  String hubAddsServers(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: 'Adds $count MCP servers',
      one: 'Adds 1 MCP server',
    );
    return '$_temp0';
  }

  @override
  String hubRemoveTitle(String name) {
    return 'Remove $name?';
  }

  @override
  String hubRemoveBody(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: 'Its $count skills and MCP servers are removed.',
      one: 'Its skill and MCP servers are removed.',
      zero: 'Its MCP servers are removed too.',
    );
    return '$_temp0';
  }

  @override
  String hubPackageUpdated(String name) {
    return '$name is updated';
  }

  @override
  String hubPackageCurrent(String name) {
    return '$name is up to date';
  }

  @override
  String hubInstalled(String name) {
    return '$name is installed';
  }

  @override
  String get hubInstallFromLink => 'Install from link';

  @override
  String get hubInstallFromLinkSubtitle =>
      'A skill pack or plugin on GitHub, GitLab, Codeberg or skills.sh';

  @override
  String get hubInstallFromLinkHelp =>
      'Link a repository, or a folder inside one. NeoAgent checks every file before anything installs.';

  @override
  String get hubCheckPackage => 'Check';

  @override
  String get hubChecking => 'Checking package';

  @override
  String get hubCheckingFiles => 'Downloading and checking every file…';

  @override
  String get hubInstallAnyway => 'Install anyway';

  @override
  String hubReplaces(String name) {
    return 'Replaces the installed $name.';
  }

  @override
  String get hubWhatItAdds => 'What it adds';

  @override
  String get hubHasSettings => 'Has a settings panel';

  @override
  String get hubContactsHosts => 'Talks to';

  @override
  String hubFindings(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count findings',
      one: '1 finding',
    );
    return '$_temp0';
  }

  @override
  String get hubRiskNoneTitle => 'No issues found';

  @override
  String hubRiskNoneBody(int files) {
    String _temp0 = intl.Intl.pluralLogic(
      files,
      locale: localeName,
      other: 'Checked $files files.',
      one: 'Checked 1 file.',
    );
    return '$_temp0';
  }

  @override
  String get hubRiskLowTitle => 'Minor notes';

  @override
  String hubRiskLowBody(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count things worth knowing, nothing that looks harmful.',
      one: '1 thing worth knowing, nothing that looks harmful.',
    );
    return '$_temp0';
  }

  @override
  String get hubRiskMediumTitle => 'Review before installing';

  @override
  String hubRiskMediumBody(int count, int files) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count findings',
      one: '1 finding',
    );
    String _temp1 = intl.Intl.pluralLogic(
      files,
      locale: localeName,
      other: '$files files',
      one: '1 file',
    );
    return '$_temp0 in $_temp1. Read them before you continue.';
  }

  @override
  String get hubRiskHighTitle => 'This looks risky';

  @override
  String hubRiskHighBody(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count findings match',
      one: '1 finding matches',
    );
    return '$_temp0 what harmful packages do. Install only if you trust the source.';
  }

  @override
  String get hubSettingsSubtitle => 'Plugin settings';

  @override
  String get hubSettingsSaved => 'Settings saved';

  @override
  String get hubSettingsUnavailable =>
      'This plugin\'s settings panel can\'t be shown in this version of the app.';

  @override
  String get scanSecretFileAccess =>
      'Reads secret files such as SSH keys or saved credentials';

  @override
  String get scanRemoteCodeExecution => 'Downloads code and runs it';

  @override
  String get scanReverseShell => 'Opens a shell another computer can control';

  @override
  String get scanObfuscatedCode => 'Hides what its code does';

  @override
  String get scanDataExfiltration => 'Sends secrets or files to a server';

  @override
  String get scanSuspiciousEndpoint =>
      'Talks to an address often used to collect data';

  @override
  String get scanPersistence => 'Sets itself to start automatically';

  @override
  String get scanDestructiveCommand => 'Deletes or overwrites files broadly';

  @override
  String get scanPrivilegeEscalation => 'Asks for administrator rights';

  @override
  String get scanPromptInjection =>
      'Tells the agent to ignore its instructions or hide things';

  @override
  String get scanEmbeddedCredential => 'Contains a password or key';

  @override
  String get scanEncodedBlob => 'Contains a large encoded blob';

  @override
  String get scanBinaryExecutable => 'Ships a compiled program';

  @override
  String get scanUnsafeCommandTemplate =>
      'Builds commands from unchecked input';

  @override
  String get scanUntrustedDependency =>
      'Installs software from outside the usual registries';

  @override
  String get scanPathEscape => 'Points outside its own folder';

  @override
  String get emailChannelSubtitle =>
      'A mailbox of its own; replies stay in the thread';

  @override
  String emailChannelIntro(Object? agent) {
    return 'Pick a mailbox only $agent uses. It answers new mail from people you allow, in the same thread, and never writes to anyone else.';
  }

  @override
  String get sharedMailboxIntro =>
      'Pick the mailbox everyone on this server can write to. Each person is answered only at their own address.';

  @override
  String get sharedAccountEmailPitch =>
      'One mailbox that anyone on this server can write to';

  @override
  String get sharedAccountEmailFailed =>
      'The mail server stopped accepting this sign-in. Create a new app password and enter it again.';

  @override
  String get sharedAccountSetUpMailbox => 'Set up mailbox';

  @override
  String get sharedAccountChangeMailbox => 'Change mailbox';

  @override
  String get remoteAgents => 'Remote agents';

  @override
  String get a2aConnectAgent => 'Connect agent';

  @override
  String get a2aNoRemoteAgents =>
      'No remote agents yet. Connect an agent that speaks A2A and yours can hand it work.';

  @override
  String get a2aReachable => 'Reachable by other agents';

  @override
  String get a2aReachableOff =>
      'Off. Turn it on and agents built elsewhere can give one of your agents tasks over the A2A protocol, with a key you hand out.';

  @override
  String a2aTasksGoTo(Object? agent) {
    return 'Tasks go to $agent';
  }

  @override
  String get a2aWithKey => 'Uses a key';

  @override
  String get a2aTurnOn => 'Turn on';

  @override
  String get a2aTurnOff => 'Turn off';

  @override
  String a2aDisconnectTitle(Object? name) {
    return 'Disconnect $name?';
  }

  @override
  String get a2aDisconnectBody =>
      'Your agent can no longer hand it work, and its stored key is deleted.';

  @override
  String get a2aTurnOffTitle => 'Turn off A2A access?';

  @override
  String get a2aTurnOffBody =>
      'Agents using the current key lose access at once.';

  @override
  String get a2aReplaceKeyTitle => 'Replace the key?';

  @override
  String get a2aReplaceKeyBody =>
      'The current key stops working at once. Give the new one to every agent that should keep access.';

  @override
  String get a2aNewKey => 'New key';

  @override
  String get a2aCopied => 'Copied';

  @override
  String get a2aCardUrl => 'Agent card';

  @override
  String get a2aKeyOnce =>
      'Copy the key now: it is shown only this once. The other agent sends it as a Bearer token.';

  @override
  String a2aKeyEndingIn(Object? hint) {
    return 'Key ending in $hint';
  }

  @override
  String get a2aConnectSubtitle =>
      'An agent that speaks the A2A protocol. It runs elsewhere: only what your agent sends it leaves this server.';

  @override
  String get a2aAddress => 'Agent address or card URL';

  @override
  String get a2aApiKeyOptional => 'API key, if it asks for one';

  @override
  String a2aAgentConnected(Object? name) {
    return '$name connected';
  }

  @override
  String get rooms => 'Rooms';

  @override
  String get newRoom => 'New room';

  @override
  String get editRoom => 'Edit room';

  @override
  String get createRoom => 'Create room';

  @override
  String get roomName => 'Name';

  @override
  String get roomNameHint => 'Optional: named after its agents';

  @override
  String get roomAgents => 'Agents in the room (at least two)';

  @override
  String get roomEditorSubtitle =>
      'Talk to several agents at once. Mention one with @ to have it answer; agents can hand the turn to each other the same way.';

  @override
  String get roomsEmpty =>
      'Put several agents in one chat and mention who should answer.';

  @override
  String get roomsNeedTwoAgents =>
      'Rooms need at least two agents. Add another agent first.';

  @override
  String get roomComposerHint =>
      'Message the room. Type @ to choose who answers';

  @override
  String roomReplying(Object? name) {
    return '$name is replying';
  }

  @override
  String deleteRoomTitle(Object? title) {
    return 'Delete $title?';
  }

  @override
  String get deleteRoomBody =>
      'The room and its messages are deleted. The agents and their own chats stay.';

  @override
  String get runKindAll => 'Everything';

  @override
  String get runKindMessages => 'Messages';

  @override
  String get runKindAutomated => 'Automated';

  @override
  String get approvalMode => 'Approvals';

  @override
  String get approvalModeDescription =>
      'How each agent asks before sensitive tools run.';

  @override
  String get approvalModeManual => 'Ask me';

  @override
  String get approvalModeSmart => 'Smart';

  @override
  String get approvalModeOff => 'Off';

  @override
  String get approvalModeManualHint => 'You approve every sensitive action.';

  @override
  String get approvalModeSmartHint =>
      'A fast model approves the clearly safe ones; you decide the rest.';

  @override
  String get approvalModeOffHint =>
      'Runs without asking, except for protected files and risky targets.';

  @override
  String get approvalModeSmartNeedsModel =>
      'Needs a fast model under Settings › Models.';

  @override
  String get approvalProtectedFile =>
      'This touches a protected file, such as keys or credentials.';

  @override
  String get approvalRuleAdd => 'Add rule';

  @override
  String approvalRuleAllowFromNowOn(String tool) {
    return 'Allow $tool from now on';
  }

  @override
  String get approvalRuleEveryAgent => 'Every agent';

  @override
  String get approvalRuleEveryCall => 'Every call';

  @override
  String get approvalRulePattern => 'Command or path pattern';

  @override
  String get approvalRuleSave => 'Save rule';

  @override
  String get approvalRuleTool => 'Tool';

  @override
  String get approvalRules => 'Rules';

  @override
  String get approvalRulesDescription =>
      'Allow or block a tool for matching commands or paths. Block rules win.';

  @override
  String get approvalRulesEmpty =>
      'No rules yet. Choose “Always allow” on a request to add one.';

  @override
  String get approvalSmartUnsure => 'The fast model wasn’t sure this is safe.';

  @override
  String get dictate => 'Dictate';

  @override
  String get effortLow => 'Low';

  @override
  String get effortMedium => 'Medium';

  @override
  String get effortHigh => 'High';

  @override
  String get reasoningEffort => 'Thinking effort';

  @override
  String get logins => 'Logins';

  @override
  String get passwordManagers => 'Password managers';

  @override
  String get savedLoginAdd => 'Add login';

  @override
  String get savedLoginKeepPassword =>
      'Leave empty to keep the saved password.';

  @override
  String get savedLoginName => 'Name (optional)';

  @override
  String get savedLoginSite => 'Website';

  @override
  String get savedLoginSubtitle =>
      'Your agents can sign in to this site without ever seeing the password.';

  @override
  String get savedLogins => 'Saved logins';

  @override
  String get savedLoginsEmpty => 'No saved logins yet.';

  @override
  String get runsResumeLiveUpdates => 'Resume live updates';

  @override
  String get runHealth => 'Run health';

  @override
  String get runsTabTimeline => 'Timeline';

  @override
  String get runsTabResponse => 'Response';

  @override
  String get runsTabTelemetry => 'Telemetry';

  @override
  String get runStatDuration => 'Duration';

  @override
  String get runStatTokens => 'Tokens';

  @override
  String get runStatSteps => 'Steps';

  @override
  String get runStatTrigger => 'Trigger';

  @override
  String get runStatStarted => 'Started';

  @override
  String get runStatFirstAction => 'First action';

  @override
  String get runStatTurns => 'Turns';

  @override
  String runStatToolsSuppressed(String arg1, String arg2) {
    return '$arg1 / $arg2 suppressed';
  }

  @override
  String get runStatInOut => 'In / out';

  @override
  String get runStatDelivery => 'Delivery';

  @override
  String runStatDeliveryDuplicates(String arg1, String arg2) {
    return '$arg1 / $arg2 duplicate stopped';
  }

  @override
  String get runStepKindVerify => 'Verify';

  @override
  String get runStepKindNote => 'Note';

  @override
  String get runPromptsNotKept =>
      'Prompts are kept for failed runs, a sample of the others, and any run you ask for. This one was not kept.';

  @override
  String get runPromptsNextKept => 'The next run\'s prompts will be kept';

  @override
  String get runKeepNextPrompts => 'Keep the next run\'s prompts';

  @override
  String get runNoTelemetry => 'This run has no telemetry yet.';

  @override
  String get runTraceContextBuild => 'Context build';

  @override
  String get runTraceMemoryRecall => 'Memory recall';

  @override
  String runTraceRecallSkipped(String arg1) {
    return 'skipped ($arg1)';
  }

  @override
  String runTraceModelRequest(String arg1) {
    return 'Model request #$arg1';
  }

  @override
  String runTraceToolSuppressed(String arg1) {
    return '$arg1 suppressed';
  }

  @override
  String runTraceToolDenied(String arg1) {
    return '$arg1 denied';
  }

  @override
  String runTraceDeniedBy(String arg1) {
    return 'by $arg1';
  }

  @override
  String get runTraceReadOutsideContent => 'run had read outside content';

  @override
  String get runTraceRecoveryNote => 'Recovery note';

  @override
  String get runTraceContextCompacted => 'Context compacted';

  @override
  String get runTraceWorkspaceCheckpoint => 'Workspace checkpoint';

  @override
  String get runTraceCheckpointDetail => 'snapshot before the first change';

  @override
  String get runTraceWorkspaceRolledBack => 'Workspace rolled back';

  @override
  String get runTraceRolledBackDetail => 'restored to the checkpoint';

  @override
  String runTraceDelivered(String arg1) {
    return 'Delivered: $arg1';
  }

  @override
  String runTraceDuplicateStopped(String arg1) {
    return 'Duplicate stopped: $arg1';
  }

  @override
  String runTraceDeliveryFailed(String arg1) {
    return 'Delivery failed: $arg1';
  }

  @override
  String get runTraceMayHaveArrived =>
      'may have arrived, so it will not be sent again';

  @override
  String get runTraceNotDelivered => 'not delivered';

  @override
  String get runTraceToolSearch => 'Tool search';

  @override
  String get runTraceToolsActivated => 'Tools activated';

  @override
  String get runTraceToolSelection => 'Tool selection';

  @override
  String runTraceSelectionCounts(String arg1, String arg2, String arg3) {
    return '$arg1 known · $arg2 eligible · $arg3 active';
  }

  @override
  String runCallCount(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count calls',
      one: '1 call',
    );
    return '$_temp0';
  }

  @override
  String get runDiagActionFailed => 'The last action failed';

  @override
  String get runDiagActionFailedDetail =>
      'The run ended right after a change that did not work.';

  @override
  String get runDiagTestsFailing => 'The last test run failed';

  @override
  String get runDiagTestsFailingDetail => 'The run ended with failing tests.';

  @override
  String get runDiagUnverified => 'Changed, not tested';

  @override
  String get runDiagUnverifiedDetail =>
      'No passing test run was seen after the last change.';

  @override
  String get runDiagRolledBack => 'Changes were undone';

  @override
  String get runDiagRolledBackDetail =>
      'The run ended by rolling back what it had changed.';

  @override
  String get runDiagNotTracked => 'Changes not tracked';

  @override
  String runDiagNotTrackedDetail(String arg1) {
    return '$arg1 changed things that rollback and this report cannot see.';
  }

  @override
  String get runDiagDeliveryAmbiguous => 'A message may have arrived';

  @override
  String get runDiagDeliveryAmbiguousDetail =>
      'The send failed in a way that leaves it unclear, so it was not sent again.';

  @override
  String get runDiagSuppressionOverruled => 'A skipped call ran anyway';

  @override
  String runDiagSuppressionOverruledDetail(String arg1) {
    return '$arg1 the repeat guard skipped ran later.';
  }

  @override
  String get runDiagRepeatedCalls => 'Same call repeated';

  @override
  String runDiagRepeatedCallsDetail(String arg1) {
    return '$arg1 ran again with nothing changed.';
  }

  @override
  String get runDiagFailedTools => 'Tools failed';

  @override
  String get runDiagToolNotFirstTurn => 'Tool not on the first turn';

  @override
  String runDiagToolNotFirstTurnDetail(String arg1) {
    return '$arg1 had to be found first, which cost a turn.';
  }

  @override
  String get runDiagSlowModel => 'Mostly model time';

  @override
  String runDiagSlowModelDetail(String arg1) {
    return '$arg1 of the run was spent waiting on the model.';
  }

  @override
  String get runDiagToolsFillContext => 'Tools fill the context';

  @override
  String runDiagToolsFillContextDetail(String arg1, String arg2) {
    return '$arg1 of the first prompt ($arg2 tokens) was tool definitions.';
  }

  @override
  String get runLatencyQueue => 'Queue';

  @override
  String get runLatencySandbox => 'Sandbox';

  @override
  String runOutcomeArg1(String arg1) {
    return 'Outcome $arg1';
  }

  @override
  String runFilesChanged(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count files changed',
      one: '1 file changed',
    );
    return '$_temp0';
  }

  @override
  String runTestRuns(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count test runs',
      one: '1 test run',
    );
    return '$_temp0';
  }

  @override
  String runCompactions(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count compactions',
      one: '1 compaction',
    );
    return '$_temp0';
  }

  @override
  String runRecoveryNotes(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count recovery notes',
      one: '1 recovery note',
    );
    return '$_temp0';
  }

  @override
  String runTokensFromCache(String arg1) {
    return '$arg1 tokens from cache';
  }

  @override
  String runPromptVersion(String arg1) {
    return 'Prompt $arg1';
  }

  @override
  String get runTaskLedger => 'Task ledger';

  @override
  String get runHealthLast7Days => 'Run health, last 7 days';

  @override
  String get runHealthNoRuns => 'No runs with telemetry in this period yet.';

  @override
  String get runHealthTime => 'Time p50 / p95';

  @override
  String get runHealthFirstAction => 'First action p50 / p95';

  @override
  String get runHealthToolCalls => 'Tool calls p50 / p95';

  @override
  String get runHealthInputTokens => 'Input tokens p50 / p95';

  @override
  String get runHealthPromptCacheHit => 'Prompt cache hit';

  @override
  String get runHealthNoToolRuns => 'Runs with no tool';

  @override
  String get runHealthFailedToolCalls => 'Failed tool calls';

  @override
  String get runHealthToolRecall => 'Tools already there on the first turn';

  @override
  String get runHealthRepeatedCalls => 'Repeated tool calls';

  @override
  String get runHealthSuppressed => 'Tool calls suppressed';

  @override
  String get runHealthSuppressedRanLater => 'Suppressed calls that ran later';

  @override
  String get runHealthDuplicatesStopped =>
      'Duplicate messages stopped /1000 runs';

  @override
  String get runHealthDeliveryFailures => 'Delivery failures /1000 runs';

  @override
  String get runHealthAmbiguous => 'Possibly delivered, not resent /1000 runs';

  @override
  String get runHealthRecoveries => 'Recovery notes per run';

  @override
  String get runHealthCompactions => 'Compactions per run';

  @override
  String get adminAllPassing => 'All passing';

  @override
  String get noExpiry => 'No expiry';

  @override
  String workingOnArg1(String arg1) {
    return 'Working on $arg1';
  }

  @override
  String get assistantTalk => 'Talk';

  @override
  String get healthSyncFoundNoNewRecords =>
      'The latest sync completed successfully but did not find any new Health Connect records. Stored metrics below came from earlier syncs.';

  @override
  String get trayAgentUsingComputerStop =>
      'Agent is using this computer — Stop';

  @override
  String get trayConnectedAgentCanUse =>
      'Connected · agent can use this computer';

  @override
  String get trayResumeAgentControl => 'Resume agent control';

  @override
  String get trayPauseAgentControl => 'Pause agent control';

  @override
  String get keepAliveNotificationBody =>
      'Connected so calls and approvals can reach you';

  @override
  String get allowedHttpsOrigin => 'Allowed HTTPS origin';

  @override
  String get addComputerTitle => 'Add a computer';

  @override
  String get addComputerIntro =>
      'Any Mac or Linux machine, such as a server or a build box. NeoAgent can run commands and work with files there; to see and click a screen, use the desktop app instead.';

  @override
  String addComputerCodeFailed(String arg1) {
    return 'Could not create a code: $arg1';
  }

  @override
  String get addComputerCodeExpired => 'That code expired before it was used.';

  @override
  String get addComputerFallbackName => 'The computer';

  @override
  String get addComputerConnectedHint =>
      'It starts with that machine and shows up under your computers. Pause or remove it there at any time.';

  @override
  String get addComputerNewMachine => 'New machine';

  @override
  String get addComputerHasNeoagent => 'Has neoagent';

  @override
  String get addComputerRunInstall =>
      'Run this in a terminal there. It installs neoagent and connects.';

  @override
  String get addComputerRun => 'Run this in a terminal there.';

  @override
  String get addComputerWaiting => 'Waiting for the computer';

  @override
  String addComputerExpiresIn(String arg1) {
    return 'code expires in $arg1';
  }

  @override
  String get phoneControlTitle => 'Let NeoAgent use this phone';

  @override
  String get phoneControlDetail =>
      'NeoAgent sees the screen and taps, swipes and types here, the same way it uses a computer. A bar at the top shows whenever it acts, with a Pause button.';

  @override
  String get phoneControlNeedsAccessibility =>
      'One more step: turn on NeoAgent phone control in Android\'s Accessibility settings.';

  @override
  String get phoneControlOpenSettings => 'Open Accessibility settings';

  @override
  String get phoneControlReady =>
      'Ready. Ask NeoAgent to do something on this phone, or make it your default device.';

  @override
  String get phoneControlPaused =>
      'Paused. NeoAgent cannot see or touch this phone until you resume.';

  @override
  String get phoneControlNeedsAndroid11 =>
      'Seeing the screen needs Android 11 or newer. Tapping and typing still work.';

  @override
  String get phoneControlSelfTitle => 'NeoAgent works on this screen';

  @override
  String get phoneControlSelfDetail =>
      'Keep using your phone or put it away. When NeoAgent acts, a bar at the top shows it, and Pause stops it at once.';

  @override
  String get pauseDevice => 'Pause';

  @override
  String get resumeDevice => 'Resume';

  @override
  String liveViewOffline(Object? arg1) {
    return '$arg1 is offline';
  }

  @override
  String get liveViewOfflineDetail =>
      'Open NeoAgent on that device to reconnect it.';

  @override
  String liveViewPaused(Object? arg1) {
    return '$arg1 is paused';
  }

  @override
  String get liveViewPausedDetail =>
      'NeoAgent cannot see or touch it until it is resumed.';

  @override
  String liveViewNoPicture(Object? arg1) {
    return 'No picture from $arg1';
  }

  @override
  String get liveViewNoPictureDetail =>
      'Check that screen access is allowed on that device, then try again.';

  @override
  String liveViewAgentActive(Object? arg1) {
    return 'NeoAgent is using $arg1. Your input waits until it finishes or you interrupt it.';
  }

  @override
  String liveViewHint(Object? arg1) {
    return 'Screen of $arg1. Tap to touch, drag to swipe, scroll with the wheel.';
  }

  @override
  String typeOnDevice(Object? arg1) {
    return 'Type on $arg1';
  }

  @override
  String get typeOnDeviceSend => 'Send text';

  @override
  String get phoneControlRestrictedHint =>
      'If the switch is greyed out, open NeoAgent\'s App info, tap ⋮ and choose Allow restricted settings.';

  @override
  String get deviceBarDefaultComputer => 'Default computer';

  @override
  String get deviceBarDefaultPhone => 'Default phone';

  @override
  String get deviceBarDefaultDevice => 'Default device';

  @override
  String get deviceBarName => 'Device name';

  @override
  String deviceBarRemoveTitle(Object? arg1) {
    return 'Remove $arg1?';
  }

  @override
  String deviceBarRemovePhoneDetail(Object? arg1) {
    return 'This disconnects the phone. To add it again, turn on $arg1 in the NeoAgent app on that phone.';
  }

  @override
  String get deviceBarAddPhone => 'Add a phone';

  @override
  String deviceBarAddPhoneDetail(Object? arg1, Object? arg2) {
    return 'Open the NeoAgent app on your Android phone and sign in to this server. Then go to Settings › $arg1 and turn on $arg2.';
  }

  @override
  String get deviceBarEmulator => 'Android emulator';

  @override
  String deviceBarDefaultIsPhone(Object? arg1) {
    return '$arg1 is the default device';
  }

  @override
  String get deviceBarDefaultIsPhoneDetail =>
      'Its screen is in the Android tab. Pick a computer above to make it the default instead.';

  @override
  String get devicesCloud => 'Cloud';

  @override
  String get devicesTabComputer => 'Computer';

  @override
  String get devicesAddComputer => 'Add a computer';

  @override
  String get devicesThisDeviceReady => 'This device is ready';

  @override
  String get devicesThisDevicePaused => 'This device is paused';

  @override
  String get devicesWakeComputer => 'Wake computer';

  @override
  String get devicesWake => 'Wake';

  @override
  String get devicesStatusOnline => 'Online';

  @override
  String get devicesStatusOffline => 'Offline';

  @override
  String devicesStatusOfflineSince(Object? arg1) {
    return 'Offline · last seen $arg1';
  }

  @override
  String get devicesAgentActive => 'Agent active';

  @override
  String get devicesCommandsAndFiles => 'Commands & files';

  @override
  String get devicesRemoveCompanionDetail =>
      'This disconnects the computer and revokes its access until it is connected again from the NeoAgent app on that device.';

  @override
  String devicesRemoveCliDetail(Object? arg1) {
    return 'This disconnects the computer and stops neoagent there. To add it again, use $arg1 for a new code.';
  }

  @override
  String get devicesFirstRunTitle => 'This computer is connected to your agent';

  @override
  String get devicesFirstRunDetail =>
      'Your agent can run commands, read files and control apps here when you ask, within the permissions you grant. You can pause agent control at any time from the menu bar tray or the device list below.';

  @override
  String get devicesReviewPermissions => 'Review permissions';

  @override
  String get devicesGotIt => 'Got it';

  @override
  String appUpdateAvailable(String version) {
    return 'NeoAgent $version is available.';
  }

  @override
  String get appUpdateInstall => 'Update now';

  @override
  String get appUpdateDownloading => 'Downloading update…';

  @override
  String get appUpdateVerifying => 'Checking the download…';

  @override
  String get appUpdateInstalling => 'Installing update…';

  @override
  String get appUpdateUpToDate => 'NeoAgent is up to date.';

  @override
  String get appUpdateNotSigned =>
      'This release has no signed manifest, so it can\'t be installed from here.';

  @override
  String get appUpdateVerificationFailed =>
      'The download didn\'t match the signed release and was discarded.';

  @override
  String appUpdateDownloadFailed(int status) {
    return 'The update couldn\'t be downloaded (HTTP $status).';
  }

  @override
  String appUpdateInstallFailed(String detail) {
    return 'The update couldn\'t be installed: $detail';
  }

  @override
  String get appUpdateCheckAutomatically => 'Check for updates automatically';

  @override
  String get commandsOnComputer => 'Commands on a computer';

  @override
  String get androidAppLogin => 'Android device login';

  @override
  String get environmentVariableName => 'Variable name';

  @override
  String get allowedComputer => 'Allowed computer';

  @override
  String get anyComputer => 'Any computer';

  @override
  String get pairedDevices => 'Paired devices';

  @override
  String get separateWithCommas => 'Separate several with commas';

  @override
  String get onePasswordSetupHint =>
      'Paste a service account token, or the URL and token of your 1Password Connect server. Give it access only to the vaults the agent may use.';

  @override
  String get keepassSetupHint =>
      'Upload your .kdbx file and enter its master password. NeoAgent keeps an encrypted copy, so upload it again after you change the database.';

  @override
  String get hashicorpVaultSetupHint =>
      'Enter your Vault or OpenBao server, a token whose policy can list and read the secrets the agent may use, and the KV v2 mount.';

  @override
  String get onePasswordConnectUrl => 'Connect server URL (optional)';

  @override
  String get keepassDatabaseFile => 'Database file';

  @override
  String get keepassKeyFile => 'Key file (optional)';

  @override
  String get vaultKvMount => 'KV mount';

  @override
  String get vaultNamespace => 'Namespace (optional)';

  @override
  String get chooseFile => 'Choose file';

  @override
  String get secretSavedHint => 'Saved. Enter a new value to replace it.';

  @override
  String get fileSavedHint => 'Uploaded. Choose a file to replace it.';

  @override
  String connectedAs(String account) {
    return 'Connected as $account';
  }

  @override
  String get searchVaultItems => 'Search items';

  @override
  String get vaultIsEmpty => 'This vault has no items yet.';

  @override
  String get useForBrowserHint =>
      'Signs in to websites in the agent\'s browser.';

  @override
  String get useForApiHint => 'Adds the secret to API requests to one site.';

  @override
  String get useForCommandsHint =>
      'Sets environment variables for commands on a computer.';

  @override
  String get useForAndroidHint =>
      'Types the login into apps on the Android device.';

  @override
  String get bindingsExplainer =>
      'The agent sees only these names, never the secret values.';

  @override
  String get linuxInputNeedsX11Session =>
      'Mouse and keyboard control needs an X11 (Xorg) session. In a Wayland session, sign out and choose an Xorg session on the login screen.';

  @override
  String get linuxInputNeedsXdotool =>
      'Mouse and keyboard control needs xdotool. Install it, for example with: sudo apt install xdotool';

  @override
  String get voiceCallMode => 'Call mode';

  @override
  String get voiceCallModeLive => 'Live (recommended)';

  @override
  String get voiceCallModePipeline => 'STT + TTS';

  @override
  String get voiceCallsGroupDescription =>
      'Calls have the same persona, memory and chat history as NeoAgent. They answer right away and hand real work to the agent, which keeps running in the background.';

  @override
  String get voiceCallModeLiveDescription =>
      'A live speech-to-speech model hears you and answers directly: the fastest and most natural. If it can\'t be reached, the call switches to STT + TTS on its own.';

  @override
  String get voiceCallModeLiveNoFallback =>
      'A live speech-to-speech model hears you and answers directly: the fastest and most natural. Set up speech-to-text and text-to-speech below so calls keep working when it can\'t be reached.';

  @override
  String get voiceCallModePipelineDescription =>
      'Speech-to-text writes down what you say, the voice reply model answers, and text-to-speech reads the answer aloud sentence by sentence. Works with any chat model, a little slower than live.';

  @override
  String get voiceCallModePipelineNotReady =>
      'STT + TTS needs speech-to-text and a NeoRouter for text-to-speech. Set them up below.';

  @override
  String get voiceSpeechGroup => 'Speech-to-text and text-to-speech';

  @override
  String get voiceSpeechGroupDescription =>
      'Used for voice notes, dictation and voice messages, and for calls in STT + TTS mode. Auto speech-to-text uses OpenAI, Gemini or Deepgram, whichever has an API key. The voice reply model is the chat model that answers.';

  @override
  String get callViaSpeechPipeline => 'Via speech-to-text and text-to-speech';

  @override
  String get callThinking => 'Thinking…';

  @override
  String get webWatchTrigger => 'Web Page, Feed or API Changed';

  @override
  String get webWatchTriggerHint =>
      'Run when a public page, RSS feed or JSON value changes or meets a condition.';

  @override
  String get webWatchUrl => 'Address';

  @override
  String get webWatchUrlHelper => 'A public http(s) page, feed or API';

  @override
  String get webWatchMode => 'Watch';

  @override
  String get webWatchModePage => 'Page text';

  @override
  String get webWatchModeJson => 'JSON value';

  @override
  String get webWatchModeFeed => 'New feed items';

  @override
  String get webWatchPath => 'JSON path (optional)';

  @override
  String get webWatchPathHelper =>
      'For JSON: where the value is, e.g. data.items.0.price';

  @override
  String get webWatchContainsHelper =>
      'Page: run when this appears. Feed: only items that mention it.';

  @override
  String get webWatchEquals => 'Equals (optional)';

  @override
  String get webWatchEqualsHelper =>
      'For JSON: run when the value becomes exactly this';

  @override
  String get webWatchInterval => 'Check every (minutes)';

  @override
  String get resultChecks => 'Result checks';

  @override
  String get resultChecksHint =>
      'Every run must pass these before its result is sent. A run that fails one is retried, then reported.';

  @override
  String get addCheck => 'Add check';

  @override
  String get checkDelivers => 'Always sends a result';

  @override
  String get checkDeliversHint => 'Staying silent counts as a failure.';

  @override
  String get checkResultText => 'Result mentions';

  @override
  String get checkResultTextHint =>
      'What is sent must contain the text or match the pattern.';

  @override
  String get checkPattern => 'Pattern (regular expression, optional)';

  @override
  String get checkAbsent => 'Must not appear';

  @override
  String get checkToolSucceeded => 'A tool call succeeded';

  @override
  String get checkToolSucceededHint =>
      'The run must call this tool without an error.';

  @override
  String get checkTool => 'Tool name';

  @override
  String get checkToolHelper => 'As the run log shows it, e.g. send_message';

  @override
  String get checkMinCount => 'At least this many times';

  @override
  String get checkUrlOk => 'An address answers';

  @override
  String get checkUrlOkHint =>
      'After the run, this address must answer, e.g. a page the run publishes.';

  @override
  String get checkStatus => 'HTTP status (optional, default any 2xx)';

  @override
  String get hubRoutineReady => 'Added switched off';

  @override
  String get hubRoutineNeedsAccount => 'Needs an account';

  @override
  String get hubRoutineExists => 'Already there';

  @override
  String get hubRoutineInvalid => 'Can\'t be added';

  @override
  String get hubExportSetup => 'Export my setup';

  @override
  String get hubExportSetupSaved =>
      'Setup saved. Upload the zip on any NeoAgent to install it.';

  @override
  String get templatePageWatch => 'Page change alert';

  @override
  String get templatePageWatchDescription =>
      'Tells you what changed on a page you care about.';

  @override
  String get taskPromptPageWatch =>
      'The watched page changed. Tell me in one or two sentences what changed and whether it matters. If the change is only cosmetic, stay silent.';

  @override
  String get templatePriceDrop => 'Price drop alert';

  @override
  String get templatePriceDropDescription =>
      'Watches a price in an API and pings you below your limit.';

  @override
  String get taskPromptPriceDrop =>
      'The watched price fell below my limit. Tell me the new price and where to buy.';

  @override
  String get templateFeedDigest => 'New posts digest';

  @override
  String get templateFeedDigestDescription =>
      'Sums up new posts from a blog or RSS feed.';

  @override
  String get taskPromptFeedDigest =>
      'Summarize the new feed items in a few short bullets, each with its link.';

  @override
  String get templateStatusPage => 'Status page watch';

  @override
  String get templateStatusPageDescription =>
      'Alerts you when a service\'s status page reports trouble.';

  @override
  String get taskPromptStatusPage =>
      'The status page now reports a problem. Tell me which service is affected, since when, and what the page says about a fix.';

  @override
  String get desktopStartAtLogin => 'Start at login';

  @override
  String get desktopStartAtLoginDescription =>
      'Opens NeoAgent in the menu bar or tray when you log in, without a window.';

  @override
  String get desktopRunInBackground => 'Available with the window closed';

  @override
  String get desktopRunInBackgroundDescription =>
      'Your agent can use this computer while NeoAgent waits in the menu bar or tray, and NeoAgent starts again when you log in.';

  @override
  String get desktopKeepAvailable => 'Keep available in the background';

  @override
  String get devicesUseThisComputerTitle => 'Let your agent use this computer';

  @override
  String get devicesUseThisComputerDetail =>
      'NeoAgent runs on this computer, so your agent can work in your own apps and files instead of a cloud computer, with only the access you allow.';

  @override
  String get devicesUseThisComputer => 'Use this computer';

  @override
  String get catalogCategoryCustom => 'Custom';

  @override
  String get customIntegration => 'Custom integration';

  @override
  String get customIntegrationUpload => 'Upload integration';

  @override
  String get customIntegrationUpdate => 'Upload new version';

  @override
  String get customIntegrationStarter => 'Download example';

  @override
  String get customIntegrationChoose => 'Choose zip';

  @override
  String get customIntegrationIntro =>
      'Connect an app or API that NeoAgent does not know yet. The zip describes how to sign in, what your agent can request and what your tasks can watch. It cannot run any code.';

  @override
  String get customIntegrationTrust =>
      'Your sign-in details and everything your agent sends go only to these addresses. Install integrations only from people you trust.';

  @override
  String get customIntegrationReconnect =>
      'This version contacts new addresses or needs more sign-in details. Connected accounts have to sign in again.';

  @override
  String get customIntegrationTriggers => 'Task triggers';

  @override
  String get customIntegrationEncrypted =>
      'Stored encrypted. Your agent never sees them.';

  @override
  String get customIntegrationNoFields =>
      'This integration needs no sign-in details.';

  @override
  String customIntegrationRemoveTitle(String name) {
    return 'Remove $name?';
  }

  @override
  String get customIntegrationRemoveBody =>
      'Its accounts are disconnected for all your agents, and tasks that use it stop working.';

  @override
  String get noIntegrationsAreAvailableYet =>
      'No integrations are available yet.';

  @override
  String get integrationDidNotReturnA =>
      'The integration did not return a connection URL.';

  @override
  String customIntegrationSecrets(String names) {
    return 'The zip brings secrets: $names. They are stored encrypted and never shown again.';
  }

  @override
  String get triggerValue => 'Value to watch (optional)';

  @override
  String get triggerValueHelper =>
      'The conditions below test this value of the answer. The task starts when it begins to meet them.';

  @override
  String get triggerValueChoose => 'Choose from current values';

  @override
  String get customIntegrationShare => 'Share with everyone';

  @override
  String get customIntegrationShareHint =>
      'Everyone on this server can connect their own account. Nobody sees your account or the secrets.';

  @override
  String get customIntegrationShared => 'Shared by an admin of this server';

  @override
  String customIntegrationUnshareTitle(String name) {
    return 'Stop sharing $name?';
  }

  @override
  String get customIntegrationUnshareBody =>
      'The accounts other people connected are disconnected, and their tasks that use it stop working.';

  @override
  String get customIntegrationRemoveSharedBody =>
      'It is removed for everyone on this server. All accounts are disconnected, and tasks that use it stop working.';

  @override
  String get customIntegrationUpdatesShared =>
      'This update applies to everyone on this server.';

  @override
  String get runThinking => 'Thinking';

  @override
  String get runThinkingHint => 'Some providers share only a summary.';

  @override
  String get runThinkingShow => 'Show thinking';

  @override
  String get runThinkingHide => 'Hide thinking';

  @override
  String get runThinkingNone => 'The model returned no thinking for this run.';

  @override
  String runThinkingHidden(String tokens) {
    return 'The model did think ($tokens tokens), but its provider does not share the text.';
  }

  @override
  String get runThinkingExpired =>
      'The thinking for this run has been deleted because its storage period is over.';

  @override
  String get runThinkingNotRecorded =>
      'No thinking was saved for this run. It is older than this feature.';

  @override
  String get runThinkingOff =>
      'Saving the thinking was turned off for this run.';

  @override
  String get runThinkingInterrupted => 'The model was interrupted here.';

  @override
  String get runThinkingTruncated =>
      'Shortened, because the text was too long to save in full.';

  @override
  String get saveRunThinking => 'Save the model\'s thinking';

  @override
  String get saveRunThinkingDescription =>
      'Shows in Runs what the model thought before each step. Only you can see it, and it is deleted automatically after a while. Applies to new runs.';
}
