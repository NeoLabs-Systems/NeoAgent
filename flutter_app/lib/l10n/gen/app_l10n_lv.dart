// ignore: unused_import
import 'package:intl/intl.dart' as intl;

import 'app_l10n.dart';

// ignore_for_file: type=lint

/// The translations for Latvian (`lv`).
class AppL10nLv extends AppL10n {
  AppL10nLv([String locale = 'lv']) : super(locale);

  @override
  String chatSendHintArg1(String key) {
    return '$key lai nosūtītu';
  }

  @override
  String chatNewLineHintArg1(String key) {
    return '$key jauna rinda';
  }

  @override
  String get chatSendKeySetting => 'Sūtīt ziņas ar';

  @override
  String get chatSendKeySettingDescription =>
      'Otra kombinācija sāk jaunu rindu.';

  @override
  String chatTokensPerSecondArg1(String rate) {
    return '$rate tok/s';
  }

  @override
  String chatCacheHitArg1(String percent) {
    return '$percent% no kešatmiņas';
  }

  @override
  String get chatGenerationStatsTooltip =>
      'Ātrums: ģenerētie marķieri sekundē, kamēr atbilde tika straumēta, sākot no pirmā marķiera. Kešatmiņa: uzvednes marķieru daļa, ko nodrošinātājs pasniedza no savas kešatmiņas. – nozīmē, ka nodrošinātājs to nav norādījis.';

  @override
  String get onboardingEyebrowWelcome => 'Laipni lūdzam';

  @override
  String get onboardingEyebrowCommunication => 'Komunikācija';

  @override
  String get onboardingEyebrowIntelligence => 'Intelekts';

  @override
  String get onboardingEyebrowComputer => 'Dators';

  @override
  String get onboardingEyebrowAutomation => 'Automatizācija';

  @override
  String get onboardingNext => 'Tālāk';

  @override
  String get onboardingIntroCouldNotLoad => 'Ievadu nevarēja ielādēt.';

  @override
  String get onboardingModelDescription =>
      'Izvēlieties modeli, kas NeoAgent jāizmanto pēc noklusējuma, vai ļaujiet tam izvēlēties automātiski.';

  @override
  String get onboardingLoadingModels => 'Notiek modeļu ielāde…';

  @override
  String get noAiModelTitle =>
      'Neviens mākslīgā intelekta modelis vēl nav iestatīts';

  @override
  String get noAiModelBody =>
      'Pievienojiet API atslēgu no pakalpojumu sniedzēja, piemēram, OpenAI, Anthropic vai Google. Pēc tam NeoAgent parāda modeļus, kurus varat izmantot.';

  @override
  String get noAiModelChatBody =>
      'Lai atbildētu, NeoAgent ir nepieciešams AI modelis. Pievienojiet API atslēgu no pakalpojumu sniedzēja, piemēram, OpenAI, Anthropic vai Google.';

  @override
  String get addApiKey => 'Pievienojiet API atslēgu';

  @override
  String onboardingMessagingConnected(String platform) {
    return '$platform ir pievienots.';
  }

  @override
  String onboardingMessagingWaiting(String platform) {
    return 'Gaida $platform savienojuma izveidi…';
  }

  @override
  String onboardingFinishFailed(String error) {
    return 'Iestatījumu nevarēja saglabāt: $error';
  }

  @override
  String get onboardingEyebrowReady => 'Gatavs';

  @override
  String get onboardingStepRequired => 'Obligāti';

  @override
  String get onboardingStepOptional => 'Pēc izvēles';

  @override
  String get onboardingStepCloudOrLocal => 'Mākonis vai lokāls';

  @override
  String get onboardingStepComputer => 'Dators';

  @override
  String get onboardingStepRoutines => 'Rutīnas';

  @override
  String get onboardingComputerChoiceTitle => 'Kur tam vajadzētu\ndarboties?';

  @override
  String get onboardingComputerChoiceDescription =>
      'Varat pārslēgties katrā sesijā.';

  @override
  String get onboardingCloudComputerSubtitle =>
      'Privātā smilšu kaste · vienmēr ieslēgta';

  @override
  String get onboardingThisComputer => 'Šis dators';

  @override
  String get onboardingThisComputerSubtitle =>
      'Jūsu faili, lietotnes un pārlūkprogramma';

  @override
  String get onboardingSearchApps => 'Meklēt lietotnes…';

  @override
  String get onboardingRoutinesDescription =>
      'Rezultāti tiek parādīti jūsu tērzēšanā.';

  @override
  String get onboardingRoutinesDescriptionPhone =>
      'Rezultāti tiek saņemti kā paziņojumi.';

  @override
  String get onboardingNotifications => 'Paziņojumi';

  @override
  String get onboardingReadyTitle => 'Viss ir\ngatavs.';

  @override
  String get onboardingReadyDescription => 'Nosūtiet savu pirmo ziņojumu.';

  @override
  String get onboardingMessageNeoagent => 'Ziņojums NeoAgent';

  @override
  String get onboardingAskAnything => 'Jautājiet jebko…';

  @override
  String get onboardingOpenNeoagent => 'Atveriet NeoAgent';

  @override
  String get onboardingStarterTrip => 'Plānojiet nedēļas nogales ceļojumu';

  @override
  String get onboardingStarterLanding => 'Izveidojiet galveno lapu';

  @override
  String onboardingQuickSteps(int count) {
    return '$count ātrie soļi';
  }

  @override
  String get taskNeedsEmail => 'Vispirms pievienojiet e-pastu';

  @override
  String get taskNeedsCalendar => 'Vispirms pievienojiet kalendāru';

  @override
  String get taskNeedsModel => 'Vispirms iestatiet AI modeli';

  @override
  String get taskPromptDailyRecap =>
      'Rezumējiet manu dienu: apkopojiet šodien notikušās sarunas, pabeigtos darbus un lēmumus, pēc tam uzskaitiet visu, kas man būtu jāturpina rīt. Saīsiniet to un nosūtiet to man.';

  @override
  String get taskPromptInboxCheck =>
      'Pārbaudiet manu e-pasta iesūtni, vai nav ziņojumu, kas saņemti kopš pēdējās pārbaudes. Sūtiet man ziņojumus tikai par steidzamiem e-pasta ziņojumiem vai uz kuriem ir jāatbild, katram pievienojot vienas rindiņas kopsavilkumu. Ja nekam nav vajadzīga mana uzmanība, nesūtiet neko.';

  @override
  String get taskPromptMorningBriefing =>
      'Sagatavojiet manu rīta instruktāžu: šodienas laikapstākļi, kur es atrodos, notikumi manā kalendārā un svarīgākie atvērtie vienumi, par kuriem es zinu. Nosūtiet to kā īsu, skenējamu ziņojumu.';

  @override
  String get taskPromptTomorrowPrep =>
      'Paskaties manā rītdienas kalendārā. Katrā sanāksmē pastāstiet man, par ko tā ir, kas ir iesaistīts un kas man būtu jāsagatavo. Ja rītdiena ir tukša, nesūtiet neko.';

  @override
  String get taskPromptNewsDigest =>
      'Meklējiet tīmeklī šodienas svarīgākās ziņas par man rūpīgām tēmām (izmantojiet to, ko atceraties par manām interesēm). Nosūtiet man īssavilkumu ar līdz pieciem vienumiem ar vienu teikumu katrā un saiti.';

  @override
  String get taskPromptWeeklyReview =>
      'Pārskatiet manu nedēļu: kas ir paveikts, kas paslīdēja un kas vēl ir atklāts. Iesakiet trīs svarīgākās lietas, kurām nākamnedēļ koncentrēties.';

  @override
  String get whatsappSeparateAccountDescription =>
      'Saistiet tālruņa numuru, kas pieder aģentam. Ikviens, kam atļaujat, var tērzēt ar to tiešajās tērzētavās un grupās.';

  @override
  String get whatsappSelfChatDescription =>
      'Saistiet savu numuru un sarunājieties ar aģentu tērzētavā “Ziņojums pats”. Visas pārējās tērzēšanas sarunas un grupas šajā kontā tiek ignorētas.';

  @override
  String get aBaseUrlIsRequiredFor =>
      'Šim galapunktam ir nepieciešams pamata URL.';

  @override
  String get aChangedEmailAddressIsConfirmed =>
      'Mainītā e-pasta adrese tiek apstiprināta pirms tās izmantošanas.';

  @override
  String get aDecisionHigherUpTheChain =>
      'Uzvar lēmums, kas atrodas augstāk ķēdē.';

  @override
  String get aDeletedAccount => 'dzēsts konts';

  @override
  String get aFridayLookBackAtThe =>
      'Piektdienas atskats uz nedēļu un plāns nākamajai.';

  @override
  String get aKeyThatAsksForA =>
      'Atslēga, kas prasa ievadīt PIN vai pirkstu nospiedumu, arī aizstāj jūsu divu faktoru kodu.';

  @override
  String get aLanguageModelJudgedThisMessage =>
      'Valodas modelis novērtēja šo ziņojumu, jo SystemOne ir izslēgta.';

  @override
  String get aNeoagentSetupMetadataFileExceeded =>
      'NeoAgent iestatīšanas metadatu fails pārsniedza drošā izmēra ierobežojumu.';

  @override
  String get webUpdateReady => 'Ir gatava jauna versija';

  @override
  String get webUpdateReadyDetail => 'Lai to izmantotu, pārlādējiet lapu.';

  @override
  String get webUpdateLoading => 'Notiek jaunās versijas ielāde…';

  @override
  String get aPrivateDesktopWithChromiumFiles =>
      'Privāta darbvirsma ar Chromium, failiem, teksta redaktoru, termināli un Python. Jūsu darbs tiek saglabāts starp sesijām.';

  @override
  String get aPrivateLinuxComputerOrAn =>
      'Privāts Linux dators vai Android ierīce.';

  @override
  String get aRequiredNeoagentSetupFileCould =>
      'Nevarēja lejupielādēt nepieciešamo NeoAgent iestatīšanas failu.';

  @override
  String get aTeammateSendsYouAnInvite =>
      'Komandas biedrs nosūta jums uzaicinājuma saiti. Kad jūs to pieņemat, viņi ';

  @override
  String get aTeammateSentYouAnInvite =>
      'komandas biedrs nosūtīja jums uzaicinājuma saiti, ievadiet to šeit, lai pievienotos viņu komandai.';

  @override
  String get aTemporaryDownloadWillBeCleaned =>
      'Pagaidu lejupielāde tiks dzēsta vēlāk.';

  @override
  String get aValueIsStored => 'Vērtība tiek saglabāta.';

  @override
  String get access => 'Piekļuve';

  @override
  String get accessActivity => 'Piekļuves darbība';

  @override
  String accessArg1(Object? arg1) {
    return 'Piekļuve: $arg1';
  }

  @override
  String get accessMode => 'Piekļuves režīms';

  @override
  String get accessPermissions => 'Piekļuves atļaujas';

  @override
  String get accessToken => 'piekļuves marķieris';

  @override
  String get accessToken2 => 'Piekļuves pilnvara';

  @override
  String get account => 'Konts';

  @override
  String accountArg1(Object? arg1) {
    return 'Konts #$arg1';
  }

  @override
  String get accountChangeAlerts => 'Brīdinājumi par konta maiņu';

  @override
  String get accountEmail => 'Konta e-pasts';

  @override
  String get accountEmailIsOffUntilThese =>
      'Konta e-pasts ir izslēgts, kamēr nav iestatīti: ';

  @override
  String get accountLanguageDescription =>
      'NeoAgent izmanto šo valodu visur lietotnē. Pirmo reizi pierakstoties, tas seko šai ierīcei. Pēc tam izvēle tiek saglabāta jūsu kontā un tiek izmantota katrā ierīcē.';

  @override
  String accountLanguageFailed(Object? error) {
    return 'Nevarēja mainīt valodu: $error';
  }

  @override
  String get accountLanguageTitle => 'Valoda';

  @override
  String get accountNumber => 'Konta numurs';

  @override
  String get accountSettings => 'Konta iestatījumi';

  @override
  String get accounts => 'Konti';

  @override
  String get accountsByTokensUsedAllTime =>
      'Konti pēc izmantotajiem marķieriem, visu laiku.';

  @override
  String get accountsCloudComputersChangesApplyAfter =>
      'kontu mākoņdatoriem. Izmaiņas tiek piemērotas pēc servera ';

  @override
  String get accountsOnThisServer => 'Konti šajā serverī';

  @override
  String get active => 'Aktīvs';

  @override
  String get activeSessions => 'Aktīvās sesijas';

  @override
  String get activeToday => 'Aktīvs šodien';

  @override
  String get add => 'Pievienot';

  @override
  String get addAProviderCredentialFirstIts =>
      'Vispirms pievienojiet pakalpojumu sniedzēja akreditācijas datus. Tās modeļi šeit parādās vienreiz ';

  @override
  String get addAgent => 'Pievienot aģentu';

  @override
  String get addAnotherSignInMethodBefore =>
      'Pirms šīs metodes noņemšanas pievienojiet citu pierakstīšanās metodi.';

  @override
  String get addBinding => 'Pievienojiet iesiešanu';

  @override
  String get addByNameOrId => 'Pievienojiet pēc vārda vai ID';

  @override
  String get addByNameOrIdInstead => 'Pievienojiet pēc vārda vai ID';

  @override
  String get addCredentialBinding =>
      'Pievienojiet akreditācijas datu saistīšanu';

  @override
  String get addEntry => 'Pievienot ierakstu';

  @override
  String get addKey => 'Pievienot atslēgu';

  @override
  String get addMcpServer => 'Pievienojiet MCP serveri';

  @override
  String get addMemory => 'Pievienot atmiņu';

  @override
  String get memoryReview => 'Pārskatīt';

  @override
  String get memoryReviewPrompt =>
      'Pārskati visas manas atmiņas un sakārto tās: arhivē dublikātus, novecojušus faktus un visu, kam nav paliekošas vērtības. Pēc tam īsi pastāsti, ko mainīji.';

  @override
  String get addMoreLengthOrAnotherCharacter =>
      'Pievienojiet vairāk garuma vai cita veida rakstzīmes.';

  @override
  String get addPeopleOrGroups => 'Pievienojiet personas vai grupas';

  @override
  String get addSecurityKey => 'Pievienojiet drošības atslēgu';

  @override
  String get addSomeoneOrAGroup => 'Pievienojiet kādu personu vai grupu';

  @override
  String get addTask => 'Pievienot rutīnu';

  @override
  String get addTests => 'Pievienojiet testus';

  @override
  String get addTestsForThePartsOf =>
      'Pievienojiet testus tām šī projekta daļām, kurām ir vismazākais pārklājums, un pēc tam palaidiet tās.';

  @override
  String get addTheirOwnKeysInSettings =>
      'Iestatījumos pievienojiet savas atslēgas.';

  @override
  String get addToPrompt => 'Pievienot uzvednei';

  @override
  String get added => 'Pievienots';

  @override
  String addedArg1LastUsedArg2(Object? arg1, Object? arg2) {
    return 'Pievienots $arg1 · Pēdējo reizi lietots $arg2';
  }

  @override
  String get addressWithTheProvider => 'adrese ar pakalpojumu sniedzēju.';

  @override
  String get adjustSpeakerVolumeReviewHardwareButton =>
      'Pielāgojiet skaļruņu skaļumu, pārskatiet aparatūras pogu noklusējuma iestatījumus un pārvaldiet šo palaišanas sesiju.';

  @override
  String get adjustTheSearchOrStatusFilter =>
      'Pielāgojiet meklēšanas vai statusa filtru, lai redzētu vairāk ziņojumapmaiņas kanālu.';

  @override
  String get adjustTheSpeakerVolumeHere =>
      'Šeit noregulējiet skaļruņu skaļumu.';

  @override
  String get admin => 'Administrators';

  @override
  String adminArg1(Object? arg1) {
    return 'Administrators › $arg1';
  }

  @override
  String get adminGrantsInviteLinksAndManagement =>
      'Šeit tiek rādītas administratora dotācijas, uzaicinājumu saites un pārvaldības izmaiņas.';

  @override
  String get advancedManualScheduleForSpecialCases =>
      'Uzlabots manuāls grafiks īpašiem gadījumiem.';

  @override
  String get advancedMinuteHourDayMonthWeekday =>
      'Papildu: minūtes stunda diena mēnesis darba diena.';

  @override
  String get againRightAway => 'uzreiz atkal.';

  @override
  String get agent => 'Aģents';

  @override
  String agentArg1(Object? arg1) {
    return 'Aģents: $arg1';
  }

  @override
  String get agentCalls => 'Aģenta zvani';

  @override
  String get agentModeEditsTheWorkspaceSend =>
      'Aģenta režīms rediģē darbvietu · ⌘↵ nosūtīt · ⌘N jauna sesija';

  @override
  String get agentPausesAndAsksYouBefore =>
      'Aģents apstājas un pirms izpildes lūdz tavu atļauju.';

  @override
  String get agentProfile => 'Aģenta profils';

  @override
  String get agentVisibleName => 'Aģentam redzamais vārds';

  @override
  String agentWantsToUseArg1Tap(Object? arg1) {
    return 'Aģents vēlas izmantot $arg1. Pieskarieties, lai izlemtu.';
  }

  @override
  String get agents => 'Aģenti';

  @override
  String get aiAnswerUnreadable => 'AI atbilde nav nolasāma';

  @override
  String get aiProviderKeys => 'AI nodrošinātāja atslēgas';

  @override
  String get aiUnavailable => 'AI nav pieejams';

  @override
  String get alertsAndOtherAccountEmailFrom =>
      'brīdinājumi un citi konta e-pasta ziņojumi no.';

  @override
  String get alertsWhenAMessagingConnectionNeeds =>
      'Brīdina, kad ziņojumapmaiņas savienojumam nepieciešama lietotāja uzmanība';

  @override
  String get all => 'Visi';

  @override
  String allAgentsArg1(Object? arg1) {
    return 'Visi aģenti ($arg1)';
  }

  @override
  String allArg1(Object? arg1) {
    return 'Visi $arg1';
  }

  @override
  String get allCloudComputerSlotsAreCurrently =>
      'Pašlaik tiek izmantoti visi mākoņdatoru sloti. Pēc brīža mēģiniet vēlreiz.';

  @override
  String get allComputerSlotsAreBusy => 'Visi datoru sloti ir aizņemti';

  @override
  String get allTables => 'Visi galdi';

  @override
  String get allTime => 'Visu laiku';

  @override
  String get allow => 'Atļaut';

  @override
  String get allowedRunsWithoutAsking => 'Atļauts. Skrien bez prasīšanas.';

  @override
  String get allowAll => 'Atļaut visu';

  @override
  String get allowInstallUnknownAppsForNeoagent =>
      'Atļaujiet NeoAgent “Instalēt nezināmas lietotnes” un pēc tam mēģiniet vēlreiz atjaunināt.';

  @override
  String get allowOnce => 'Atļaut vienu reizi';

  @override
  String get allowSender => 'Atļaut sūtītāju';

  @override
  String get allowSession => 'Atļaut sesiju';

  @override
  String get allowTheAgentToStartAn =>
      'Ļaujiet aģentam sākt ar jums balss zvanu lietotnē.';

  @override
  String get allowedOrigins => 'Atļautā izcelsme';

  @override
  String get allowedPathPrefix => 'Atļautais ceļa prefikss';

  @override
  String get allowsYouCanChangeThatPer =>
      'ļauj. Vēlāk varat to mainīt katrai personai. Saites nekad nepiešķir ';

  @override
  String get alreadyBelongsToAnExistingAccount => 'jau pieder esošam kontam';

  @override
  String get alreadyLinkedToAnotherAccount => 'jau ir saistīts ar citu kontu';

  @override
  String get alreadyLinkedToAnotherNeoagentAccount =>
      'jau ir saistīts ar citu neoagent kontu';

  @override
  String get alreadyUsed => 'jau lietots';

  @override
  String get always => 'Vienmēr';

  @override
  String get alwaysAllow => 'Vienmēr atļaut';

  @override
  String get alwaysEngage => 'Vienmēr iesaistieties';

  @override
  String get alwaysJoins => 'Vienmēr pievienojas';

  @override
  String get anApiKeyIsRequired => 'Nepieciešama API atslēga.';

  @override
  String get anEveningSummaryOfWhatHappened =>
      'Vakara kopsavilkums par notikušo un turpmākajiem pasākumiem.';

  @override
  String get anHttpOrHttpsUrlIs => 'Nepieciešams http vai https URL.';

  @override
  String get andAnalyticsTeamLinksLiveOn =>
      'un analītika. Komandas saites ir pieejamas komandas lapā.';

  @override
  String get andSExpiresAtDatetimeNow =>
      '  AND s.expires_at > datetime(\'\'now\'\')\n';

  @override
  String get androidApp => 'Android lietotne';

  @override
  String get androidControl => 'Android vadība';

  @override
  String get androidCouldNotStart => 'Android nevarēja startēt';

  @override
  String get androidNotificationReceived => 'Saņemts Android paziņojums';

  @override
  String get androidOnly => 'Tikai Android';

  @override
  String get androidPackageInstallerCouldNotBe =>
      'Android pakotnes instalētāju nevarēja atvērt.';

  @override
  String get androidScreenTapToTouchDrag =>
      'Android ekrāns — pieskarieties, lai pieskarties, velciet, lai velciet';

  @override
  String get androidSdk => 'android sdk';

  @override
  String get answersMentionsOnIssuesAndPull =>
      'Atbildes @minions par problēmām un izvilkšanas pieprasījumiem';

  @override
  String get anyone => 'Jebkurš';

  @override
  String anyoneOnThisPlatformCanMessage(Object? arg1) {
    return 'Ikviens šajā platformā var nosūtīt ziņojumu $arg1';
  }

  @override
  String anyoneOnThisPlatformCanMessage2(Object? arg1, Object? arg2) {
    return 'Ikviens šajā platformā var ziņot par $arg1, izmantojot $arg2.';
  }

  @override
  String anyoneWhoCanReachThisAccount(Object? arg1) {
    return 'Ikviens, kurš var sasniegt šo kontu, var runāt ar $arg1.';
  }

  @override
  String get anyoneWithTheLinkCanJoin =>
      'Ikviens, kam ir saite, var pievienoties, līdz beidzas tās derīguma termiņš vai jūs to atsaucat.';

  @override
  String get apiHttpsOrigin => 'API HTTPS izcelsme';

  @override
  String get apiKey => 'API atslēga';

  @override
  String get apiKey2 => 'api atslēga';

  @override
  String get apiKey3 => 'API atslēga';

  @override
  String get apiKeyAnthropicClaudeOpenaiGpt =>
      'api key anthropic claude openai gpt xai grok google gemini minimax nvidia nim openrouter akreditācijas dati';

  @override
  String get apiKeysAndEndpointsForAi =>
      'API atslēgas un galapunkti AI, meklēšanas un balss pakalpojumu sniedzējiem. Viņi ';

  @override
  String get apiRequest => 'API pieprasījums';

  @override
  String get apiYourOwnServerASelf =>
      'API — jūsu serveris, pašmitināts modelis vai cits ';

  @override
  String get appNameIsRequired => 'Nepieciešams lietotnes nosaukums.';

  @override
  String get appUpdates => 'Lietotņu atjauninājumi';

  @override
  String get appUpdatesAreNotConfiguredFor =>
      'Šai būvei nav konfigurēti lietotņu atjauninājumi.';

  @override
  String appliedArg1QueuedSteeringUpdatesTo(Object? arg1) {
    return 'Pašreizējā skrējienā tika lietoti $arg1 rindas vadības atjauninājumi.';
  }

  @override
  String appliedArg1SteeringUpdateS(Object? arg1) {
    return 'Lietots $arg1 stūres atjauninājums(-i).';
  }

  @override
  String get apply => 'Pieteikties';

  @override
  String get applyBehaviorNotes => 'Lietojiet uzvedības piezīmes';

  @override
  String get applyCoreMemory => 'Izmantojiet galveno atmiņu';

  @override
  String get approvalRequestsForSensitiveAgentTools =>
      'Sensitīvu aģentu rīku apstiprināšanas pieprasījumi';

  @override
  String get approvalRequired => 'Nepieciešams apstiprinājums';

  @override
  String get approvalStaysInsideYourAuthenticatedMobile =>
      'Apstiprinājums paliek jūsu autentificētajā mobilajā sesijā, un katra koda derīguma termiņš beidzas automātiski pēc īsa laika.';

  @override
  String get approveLogin => 'Apstipriniet pieteikšanos';

  @override
  String get approveQrLogin => 'Apstipriniet QR pieteikšanos';

  @override
  String get approveThisOnlyIfYouStarted =>
      'Apstipriniet to tikai tad, ja tikko sākāt pieteikšanos šajā ierīcē.';

  @override
  String approvedLoginForArg1(Object? arg1) {
    return 'Apstiprināta $arg1 pieteikšanās.';
  }

  @override
  String get approvedOnly => 'Tikai apstiprināts';

  @override
  String approvedPairingForArg1(Object? arg1) {
    return 'Apstiprināta savienošana pārī $arg1.';
  }

  @override
  String get approvedPeopleAndGroups => 'Apstiprinātas personas un grupas';

  @override
  String get approvedPeopleOnly => 'Tikai apstiprinātas personas';

  @override
  String get archive => 'Arhīvs';

  @override
  String get archiveAgent => 'Arhīva aģents?';

  @override
  String archiveArg1(Object? arg1) {
    return 'Arhīvs ($arg1)';
  }

  @override
  String archiveArg1Arg2(Object? arg1, Object? arg2) {
    return 'Arhivēt $arg1 $arg2?';
  }

  @override
  String get archiveSelectedMemories => 'Vai arhivēt atlasītās atmiņas?';

  @override
  String get areSharedByEveryAccountOn =>
      'tiek koplietoti katram kontam šajā serverī; konti joprojām var ';

  @override
  String arg1(Object? arg1) {
    return '=== $arg1 ===\n';
  }

  @override
  String arg11mInput(Object? arg1) {
    return '\$$arg1 / 1M ieeja';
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
    return 'Nepieciešama piekļuve $arg1';
  }

  @override
  String arg1Accounts(Object? arg1) {
    return '$arg1 konti';
  }

  @override
  String arg1Active(Object? arg1) {
    return '$arg1 aktīvs';
  }

  @override
  String arg1AddedEditItAnyTime(Object? arg1) {
    return '$arg1 pievienots. Rediģējiet to jebkurā laikā, lai mainītu ';
  }

  @override
  String arg1AndItsRunHistoryWill(Object? arg1) {
    return '“$arg1” un tā darbības vēsture tiks neatgriezeniski dzēsta. Jebkurš aktīvs skrējiens tiks apturēts. Faili darbvietā netiek aizskarti.';
  }

  @override
  String arg1ApprovalNeeded(Object? arg1) {
    return 'Nepieciešams $arg1 apstiprinājums';
  }

  @override
  String arg1AppsActive(Object? arg1) {
    return '$arg1 lietotnes ir aktīvas';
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
    return '$arg1 ($arg2 aktīvie rīki)';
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
    return '$arg1 $arg2 un $arg3';
  }

  @override
  String arg1Arg2Changed(Object? arg1, Object? arg2) {
    return '$arg1 $arg2 mainīts';
  }

  @override
  String arg1Arg2Chars(Object? arg1, Object? arg2) {
    return '$arg1 · $arg2 rakstzīmes';
  }

  @override
  String arg1Arg2LocalUriArg3(Object? arg1, Object? arg2, Object? arg3) {
    return '- $arg1 ($arg2) [vietējais uri: $arg3]';
  }

  @override
  String arg1Arg2MatchingArg3(Object? arg1, Object? arg2, Object? arg3) {
    return '$arg1 $arg2 atbilst “$arg3”';
  }

  @override
  String arg1Arg2NeoagentWorkspace(Object? arg1, Object? arg2) {
    return '$arg1${arg2}NeoAgent darbvieta';
  }

  @override
  String arg1Arg2NewAccounts(Object? arg1, Object? arg2) {
    return '$arg1\n$arg2 jauni konti';
  }

  @override
  String arg1Arg2Runs(Object? arg1, Object? arg2) {
    return '$arg1\n$arg2 darbojas ';
  }

  @override
  String arg1Arg2S(Object? arg1, Object? arg2) {
    return '$arg1 (${arg2}s)';
  }

  @override
  String arg1Arg2Samples(Object? arg1, Object? arg2) {
    return '$arg1 · $arg2 paraugi';
  }

  @override
  String arg1Arg2SteeringQueued(Object? arg1, Object? arg2) {
    return '$arg1 · $arg2 stūrēšana rindā';
  }

  @override
  String arg1Arg2Tokens(Object? arg1, Object? arg2) {
    return '$arg1\n$arg2 žetoni';
  }

  @override
  String arg1Arg2Tokens3(Object? arg1, Object? arg2) {
    return '$arg1 / $arg2 žetoni';
  }

  @override
  String arg1AtArg2(Object? arg1, Object? arg2) {
    return '$arg1 un $arg2';
  }

  @override
  String arg1B(Object? arg1) {
    return '$arg1 B';
  }

  @override
  String arg1BecameAnAdminArg2(Object? arg1, Object? arg2) {
    return '$arg1 kļuva par administratoru ($arg2)';
  }

  @override
  String arg1Bytes(Object? arg1) {
    return '$arg1 baiti';
  }

  @override
  String arg1Channel(Object? arg1) {
    return '$arg1 kanāls';
  }

  @override
  String arg1Chars(Object? arg1) {
    return '$arg1 rakstzīmes';
  }

  @override
  String arg1Cleared(Object? arg1) {
    return '$arg1 notīrīts.';
  }

  @override
  String arg1Configured(Object? arg1) {
    return '$arg1 konfigurēts';
  }

  @override
  String arg1ConnectedChooseRepositoriesAndPeople(Object? arg1) {
    return '$arg1 pievienots. Izvēlieties krātuves un personas sadaļā Kas var ziņot.';
  }

  @override
  String arg1CoreEntries(Object? arg1) {
    return '$arg1 pamata ieraksti.';
  }

  @override
  String arg1CreatedAnInviteLink(Object? arg1) {
    return '$arg1 izveidoja ielūguma saiti';
  }

  @override
  String arg1Desktop(Object? arg1) {
    return '$arg1 galddators';
  }

  @override
  String arg1Events(Object? arg1) {
    return '$arg1 notikumi';
  }

  @override
  String arg1Failed(Object? arg1) {
    return ' · $arg1 neizdevās';
  }

  @override
  String arg1Failed2(Object? arg1) {
    return '$arg1 neizdevās';
  }

  @override
  String arg1Failing(Object? arg1) {
    return '$arg1 neizdodas';
  }

  @override
  String arg1ForArg2(Object? arg1, Object? arg2) {
    return '$arg1 priekš $arg2';
  }

  @override
  String arg1Gb(Object? arg1) {
    return '$arg1 GB';
  }

  @override
  String arg1GroupsTaggedOnly(Object? arg1) {
    return '$arg1 grupas, kas atzīmētas tikai';
  }

  @override
  String arg1HAgo(Object? arg1) {
    return 'Pirms ${arg1}h';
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
    return '$arg1 palīgi';
  }

  @override
  String arg1HitRatio(Object? arg1) {
    return '($arg1 trāpījuma koeficients)';
  }

  @override
  String arg1IsAnAdminSoThe(Object? arg1) {
    return '@$arg1 ir administrators, tāpēc kontu nevar izdzēst ';
  }

  @override
  String arg1IsBlockedOnArg2Update(Object? arg1, Object? arg2) {
    return '$arg1 ir bloķēts $arg2. Atjauniniet piekļuves sarakstu, lai atļautu atbildes.';
  }

  @override
  String arg1IsConnectedAndResponding(Object? arg1) {
    return '$arg1 ir pievienots un reaģē.';
  }

  @override
  String arg1IsNoLongerAnAdmin(Object? arg1, Object? arg2) {
    return '$arg1 vairs nav administrators ($arg2)';
  }

  @override
  String arg1IsNotAvailableOnArg2(Object? arg1, Object? arg2) {
    return '$arg1 nav pieejams $arg2 (trūkst izpildlaika atļaujas vai atkarības).';
  }

  @override
  String arg1JoinedUnderArg2(Object? arg1, Object? arg2) {
    return '$arg1 ir pievienots zem $arg2';
  }

  @override
  String arg1JudgedByLlm(Object? arg1) {
    return '$arg1 vērtē LLM';
  }

  @override
  String arg1Kb(Object? arg1) {
    return '$arg1 KB';
  }

  @override
  String arg1KeyArg2Configured(Object? arg1, Object? arg2) {
    return '$arg1 atslēga$arg2 ir konfigurēta';
  }

  @override
  String arg1KeyRemoved(Object? arg1) {
    return '$arg1 atslēga noņemta.';
  }

  @override
  String arg1Left(Object? arg1) {
    return '$arg1 pa kreisi';
  }

  @override
  String arg1LeftArg2(Object? arg1, Object? arg2) {
    return '$arg1 pa kreisi $arg2';
  }

  @override
  String arg1Linked(Object? arg1) {
    return '$arg1 ir saistīts';
  }

  @override
  String arg1MAgo(Object? arg1) {
    return 'Pirms ${arg1}m';
  }

  @override
  String arg1MArg2S(Object? arg1, Object? arg2) {
    return '${arg1}m ${arg2}s';
  }

  @override
  String arg1MakeSureItIsRunning(Object? arg1) {
    return '$arg1. Pārliecinieties, vai tas darbojas, un pēc tam mēģiniet vēlreiz.';
  }

  @override
  String arg1ManagesThisAccount(Object? arg1) {
    return '$arg1 pārvalda šo kontu';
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
    return '$arg1 min $arg2 sek';
  }

  @override
  String arg1ModelsReady(Object? arg1) {
    return '$arg1 modeļi gatavi';
  }

  @override
  String arg1More(Object? arg1) {
    return '+$arg1 vairāk';
  }

  @override
  String arg1MoreStepsInRunHistory(Object? arg1) {
    return '$arg1 vairāk soļu skrējiena vēsturē';
  }

  @override
  String arg1MovedFromArg2(Object? arg1, Object? arg2) {
    return '$arg1 pārvietots no $arg2 ';
  }

  @override
  String arg1Ms(Object? arg1) {
    return '$arg1 ms';
  }

  @override
  String arg1MustBeAFiniteNumber(Object? arg1) {
    return '$arg1 ir jābūt ierobežotam skaitlim.';
  }

  @override
  String arg1MustBeAnHttpOr(Object? arg1) {
    return '$arg1 ir jābūt http:// vai https:// adresei.';
  }

  @override
  String arg1NeedsAttention(Object? arg1) {
    return '$arg1 ir jāpievērš uzmanība';
  }

  @override
  String arg1NeoagentWorkspace(Object? arg1) {
    return '$arg1/NeoAgent darbvieta';
  }

  @override
  String arg1NewAccountsInTheLast(Object? arg1, Object? arg2) {
    return '$arg1 jauni konti pēdējā $arg2.';
  }

  @override
  String arg1NewMessagesSteerThisRun(Object? arg1) {
    return '$arg1 · Jauni ziņojumi vada šo darbību';
  }

  @override
  String arg1NewRuns(Object? arg1) {
    return '$arg1 jauni braucieni';
  }

  @override
  String arg1NowManagesThisAccount(Object? arg1) {
    return '$arg1 tagad pārvalda šo kontu.';
  }

  @override
  String arg1Of4PermissionsAllowedFiles(Object? arg1) {
    return '$arg1 ir atļautas 4 atļaujas. Faili ir pieejami tikai jūsu NeoAgent Workspace mapē.';
  }

  @override
  String arg1OfArg2Enabled(Object? arg1, Object? arg2) {
    return '$arg1 no $arg2 ir iespējots';
  }

  @override
  String arg1OfArg2GroupsJoinOrdinary(Object? arg1, Object? arg2) {
    return '$arg1 no $arg2 grupām pievienojas parastai tērzēšanai';
  }

  @override
  String arg1OfArg2Models(Object? arg1, Object? arg2) {
    return '$arg1 no $arg2 modeļiem';
  }

  @override
  String arg1OfArg2ModelsReady(Object? arg1, Object? arg2) {
    return '$arg1 no $arg2 modeļiem ir gatavs';
  }

  @override
  String arg1OfArg2Set(Object? arg1, Object? arg2) {
    return '$arg1 no $arg2 komplekta';
  }

  @override
  String arg1OfArg2ToolsAllowed(Object? arg1, Object? arg2) {
    return '$arg1 no $arg2 instrumentiem atļauts';
  }

  @override
  String arg1Ok(Object? arg1) {
    return '$arg1: Labi';
  }

  @override
  String arg1OnDayArg2AtArg3(Object? arg1, Object? arg2, Object? arg3) {
    return '$arg1 dienā $arg2 pie $arg3';
  }

  @override
  String arg1OnlyRepliesToThePeople(Object? arg1) {
    return '$arg1 atbild tikai tām personām, kuras pievienojat tālāk.';
  }

  @override
  String arg1OnlyRepliesWhenTagged(Object? arg1) {
    return '$arg1 atbild tikai tad, ja ir atzīmēts';
  }

  @override
  String arg1OnlyTalksToPeopleAnd(Object? arg1) {
    return '$arg1 runā tikai ar personām un grupām, kuras esat apstiprinājis';
  }

  @override
  String arg1PeopleOrGroupsAdded(Object? arg1) {
    return 'Pievienoti $arg1 cilvēki vai grupas';
  }

  @override
  String arg1Planning(Object? arg1) {
    return '$arg1 plānošana';
  }

  @override
  String arg1Providers(Object? arg1) {
    return '$arg1 pakalpojumu sniedzēji';
  }

  @override
  String arg1Ready(Object? arg1) {
    return '$arg1 gatavs';
  }

  @override
  String arg1Records(Object? arg1) {
    return '$arg1 ieraksti';
  }

  @override
  String arg1RedirectUri(Object? arg1) {
    return '$arg1 novirzīšanas URI';
  }

  @override
  String arg1Registered(Object? arg1) {
    return '$arg1 reģistrēts';
  }

  @override
  String arg1Replied(Object? arg1) {
    return '$arg1 atbildēja';
  }

  @override
  String arg1RevokedAnInviteLink(Object? arg1) {
    return '$arg1 atsauca uzaicinājuma saiti';
  }

  @override
  String arg1Runs(Object? arg1) {
    return '$arg1 darbojas';
  }

  @override
  String arg1RunsArg2(Object? arg1, Object? arg2) {
    return '$arg1 darbojas · $arg2';
  }

  @override
  String arg1RunsInTheLastArg2(Object? arg1, Object? arg2) {
    return '$arg1 darbojas pēdējā $arg2.';
  }

  @override
  String arg1Saved(Object? arg1) {
    return '$arg1 saglabāts.';
  }

  @override
  String arg1Sec(Object? arg1) {
    return '$arg1 sek';
  }

  @override
  String arg1Selected(Object? arg1) {
    return 'Atlasīts $arg1';
  }

  @override
  String arg1Shown(Object? arg1) {
    return 'Parādīts $arg1';
  }

  @override
  String arg1StayedQuiet(Object? arg1) {
    return '$arg1 klusēja';
  }

  @override
  String arg1SteeringArg2Queued(Object? arg1, Object? arg2) {
    return '$arg1 stūre $arg2 rindā';
  }

  @override
  String arg1StepArg2TapANode(Object? arg1, Object? arg2) {
    return '$arg1 solis$arg2 · pieskarieties mezglam, lai pārbaudītu';
  }

  @override
  String arg1Steps(Object? arg1) {
    return '$arg1 soļi';
  }

  @override
  String arg1StoppedManagingArg2(Object? arg1, Object? arg2) {
    return '$arg1 pārtrauca pārvaldīt $arg2';
  }

  @override
  String arg1Tokens(Object? arg1) {
    return '$arg1 žetoni';
  }

  @override
  String arg1TokensInTheLastArg2(Object? arg1, Object? arg2) {
    return '$arg1 marķieri pēdējā $arg2.';
  }

  @override
  String arg1Tools(Object? arg1) {
    return '$arg1 instrumenti';
  }

  @override
  String arg1UnavailableSavedOverride(Object? arg1) {
    return '$arg1 (nav pieejama saglabātā ignorēšana)';
  }

  @override
  String arg1UsedArg2Remaining(Object? arg1, Object? arg2) {
    return '$arg1% izmantots · $arg2 atlikums';
  }

  @override
  String arg1WantsToTalkWithYou(Object? arg1) {
    return '$arg1 vēlas ar jums runāt.';
  }

  @override
  String arg1Web(Object? arg1) {
    return '$arg1 tīmeklis';
  }

  @override
  String arg1WillBeRemovedPermanently(Object? arg1) {
    return '\"$arg1\" tiks neatgriezeniski noņemts.';
  }

  @override
  String arg1WillManageThisAccount(Object? arg1) {
    return '$arg1 pārvaldīs šo kontu';
  }

  @override
  String arg1WillNotReplyOnThis(Object? arg1) {
    return '$arg1 neatbildēs šajā platformā';
  }

  @override
  String arg1WillNotReplyToArg2(Object? arg1, Object? arg2) {
    return '$arg1 neatbildēs uz $arg2.';
  }

  @override
  String get artifactStorageByUser => 'Lietotāja artefaktu glabāšana';

  @override
  String get askAQuestionOrStartA =>
      'Uzdodiet jautājumu vai sāciet uzdevumu...';

  @override
  String get askBeforeClosingToBackground => 'Jautājiet pirms fona aizvēršanas';

  @override
  String get askMe => 'Pajautā man';

  @override
  String get assignedAgent => 'Piešķirtais aģents';

  @override
  String get assignedAgent2 => 'Piešķirtais aģents';

  @override
  String assignedAgentArg1(Object? arg1) {
    return 'Piešķirtais aģents: $arg1';
  }

  @override
  String get assigneeOptional => 'Uzdevuma saņēmējs (neobligāti)';

  @override
  String get assistant => 'Asistents';

  @override
  String get assistantKey131 => 'Asistenta atslēga 131';

  @override
  String get atLeast1 => 'Vismaz 1.';

  @override
  String get attachFiles => 'Pievienojiet failus';

  @override
  String attentionArg1(Object? arg1) {
    return 'Uzmanību $arg1';
  }

  @override
  String get auditLogAdminGrantRevokeInvite =>
      'audita žurnāls admin piešķirt atsaukt uzaicinājumu komandas vēsture';

  @override
  String get authMethod => 'Auth metode';

  @override
  String get authServerUrl => 'Auth servera URL';

  @override
  String get authentication => 'Autentifikācija';

  @override
  String get authenticationFailed => 'Autentifikācija neizdevās.';

  @override
  String get authenticationIsStillPendingFinishThe =>
      'Autentifikācija joprojām tiek gaidīta. Pabeidziet pārlūkprogrammas darbību un mēģiniet vēlreiz.';

  @override
  String get authenticationIsStillPendingFinishThe2 =>
      'Autentifikācija joprojām tiek gaidīta. Pabeidziet pārlūkprogrammas plūsmu un atsvaidziniet.';

  @override
  String get authenticationTimedOut => 'Autentifikācijas noildze.';

  @override
  String get authenticationWasCanceledBeforeCompletion =>
      'Autentifikācija tika atcelta pirms pabeigšanas.';

  @override
  String get authenticatorApp => 'Autentifikatora lietotne';

  @override
  String get authenticatorCode => 'Autentifikatora kods';

  @override
  String get authorOptional => 'Autors (pēc izvēles)';

  @override
  String get autoFirstProviderWithAnApi =>
      'Automātiski (pirmais nodrošinātājs ar API atslēgu)';

  @override
  String get autoRoutesToTheBestAvailable =>
      'Automātiski maršruti uz labāko pieejamo modeli';

  @override
  String get automaticFast => 'Automātiski (ātri)';

  @override
  String get automaticReadsTheRoomAndNormally =>
      'Automātiski nolasa telpu un parasti aiztur. Tikai pieminēšana nepieprasa lēmuma pieņemšanu, kamēr tas nav tieši uzrunāts.';

  @override
  String get automaticReserved => 'Automātiski, rezervēti';

  @override
  String get automaticRollbackNeedsARetryFrom =>
      'Automātiskajai atgriešanai iestatīšanas ekrānā ir jāmēģina vēlreiz.';

  @override
  String get automaticSelectsAFastModelThrough =>
      'Automātiski atlasa ātru modeli, izmantojot parasto modeļu katalogu.';

  @override
  String get automation => 'Automatizācija';

  @override
  String get available => 'Pieejams';

  @override
  String availableAgainInArg1(Object? arg1) {
    return 'Atkal pieejams $arg1 formātā';
  }

  @override
  String get availableAgainShortly => 'Drīzumā atkal pieejams';

  @override
  String get availableInTheDesktopAppFor =>
      'Pieejams darbvirsmas lietotnē MacOS, Windows un Linux';

  @override
  String get availableToTheAgent => 'Pieejams aģentam';

  @override
  String get averageAllTime => 'Vidēji, visu laiku';

  @override
  String get avgImp => 'Vid. sean.';

  @override
  String avgRunArg1Tokens(Object? arg1) {
    return 'Vid./skrējiens: $arg1 marķieri';
  }

  @override
  String get avoidRepeatedCharactersAndObviousSequences =>
      'Izvairieties no atkārtotām rakstzīmēm un acīmredzamām secībām.';

  @override
  String get awaitingScan => 'Gaida skenēšanu';

  @override
  String get back => 'Atpakaļ';

  @override
  String backgroundTaskCount(Object? count) {
    return '$count fonā';
  }

  @override
  String get backgroundTasks => 'Fona uzdevumi';

  @override
  String get backOn => 'atpakaļ ieslēgts.';

  @override
  String get backToChat => 'Atpakaļ uz tērzēšanu';

  @override
  String get backToFolder => 'Atpakaļ uz mapi';

  @override
  String get backToSignIn => 'Atgriezties, lai pierakstītos';

  @override
  String get backendChannel => 'Aizmugurējais kanāls';

  @override
  String get backendOnThisComputer => 'Aizmugursistēma šajā datorā';

  @override
  String get backendSync => 'Aizmugursistēmas sinhronizācija';

  @override
  String get backgroundLocationNeeded => 'Nepieciešama fona atrašanās vieta';

  @override
  String get backgroundSyncStaysScheduledOnAndroid =>
      'Fona sinhronizācija operētājsistēmā Android paliek ieplānota';

  @override
  String get badState => 'Slikts stāvoklis: ';

  @override
  String get baseImageAndSizeOfThe =>
      'Darbojošo QEMU virtuālo mašīnu bāzes attēls un izmērs ';

  @override
  String get baseUrlOptional => 'Pamata URL (neobligāti)';

  @override
  String get baseUrlTokenLocal => 'bāzes url pilnvaras vietējais';

  @override
  String get basicAuthentication => 'Pamata autentifikācija';

  @override
  String get behaviorModules => 'Uzvedības moduļi';

  @override
  String get behaviorNotes => 'uzvedības piezīmes';

  @override
  String get beta => 'Beta';

  @override
  String get bitwardenCredentialBroker => 'Bitwarden akreditācijas brokeris';

  @override
  String get bitwardenItem => 'Bitwarden vienums';

  @override
  String get bitwardenServer => 'Bitwarden serveris';

  @override
  String get blankUsesCommon => 'Tukšs lieto \"parasti\"';

  @override
  String get blankUsesTheDefaultCallback =>
      'Tukšs izmanto noklusējuma atzvanīšanu';

  @override
  String get blankValuesUseTheProviderDefaults =>
      'Tukšās vērtības izmanto nodrošinātāja noklusējuma iestatījumus.';

  @override
  String get block => 'Bloķēt';

  @override
  String blockedIncomingMessageFromArg1(Object? arg1) {
    return 'Bloķēts ienākošais ziņojums no $arg1.';
  }

  @override
  String get bluebubblesCompatibleBridge => 'Ar BlueBubbles saderīgs tilts';

  @override
  String get bluebubblesServerUrl => 'BlueBubbles servera URL';

  @override
  String get botToken => 'Bota marķieris';

  @override
  String get botTokenAndApprovedChats =>
      'Bota marķieris un apstiprinātas tērzēšanas sarunas';

  @override
  String get botTokenAndServerChannelAccess =>
      'Bota marķieris un piekļuve serverim/kanālam';

  @override
  String get botTokenEventsApiAndChannel =>
      'Bota marķieris, notikumu API un piekļuve kanālam';

  @override
  String get botUserId => 'Bota lietotāja ID';

  @override
  String get botUsername => 'Bota lietotājvārds';

  @override
  String get brandName => 'Zīmola nosaukums';

  @override
  String get braveSearch => 'Drosmīga meklēšana';

  @override
  String get bridgeAnyProviderThatCanPost =>
      'Pārvietojiet jebkuru pakalpojumu sniedzēju, kas var izlikt un saņemt tīmekļa aizķeres lietderīgās slodzes.';

  @override
  String get bringYourOwnKey => 'paņem līdzi savu atslēgu';

  @override
  String get bringYourOwnKey2 => 'Paņemiet līdzi savu atslēgu';

  @override
  String get browserLinuxDesktopFilesTerminalAnd =>
      'Pārlūkprogrammai, Linux darbvirsmai, failiem, terminālim un Python ir viens pastāvīgs mākoņa dators.';

  @override
  String get browserLogin => 'Pieteikšanās pārlūkprogrammā';

  @override
  String get browserScripting => 'Pārlūka skriptēšana';

  @override
  String get call => 'Zvaniet';

  @override
  String get callAgent => 'Zvanīt aģentam';

  @override
  String get callUser => 'Zvanīt lietotājam';

  @override
  String get calledByName => 'Sauc vārdā';

  @override
  String get cancel => 'Atcelt';

  @override
  String get cancelTask => 'Atcelt uzdevumu';

  @override
  String get cannotPreview => 'Nevar priekšskatīt';

  @override
  String get cannotRunYet => 'vēl nevar skriet.';

  @override
  String get capturedThePage => 'Uztvēra lapu';

  @override
  String get category => 'Kategorija';

  @override
  String chainArg1(Object? arg1) {
    return 'Ķēde: $arg1. ';
  }

  @override
  String get changeSetupMode => 'Mainiet iestatīšanas režīmu';

  @override
  String get channel => 'Kanāls';

  @override
  String get channelAccessToken => 'Kanāla piekļuves pilnvara';

  @override
  String get channelScopedSocialMemory => 'Kanālu aptveroša sociālā atmiņa';

  @override
  String get channels => 'Kanāli';

  @override
  String get chat => 'Tērzēšana';

  @override
  String get chatId => 'Tērzēšanas ID';

  @override
  String get chatMode => 'Tērzēšanas režīms';

  @override
  String get chatModel => 'Tērzēšanas modelis';

  @override
  String get checkForMessagesEveryMs => 'Pārbaudīt ziņojumus ik pēc (ms)';

  @override
  String get checkForNewMessagesAutomatically =>
      'Automātiski pārbaudiet, vai nav jaunu ziņojumu';

  @override
  String get checkNow => 'Pārbaudiet tūlīt';

  @override
  String get checkYourEmailToConfirmYour =>
      'Pirms pierakstīšanās pārbaudiet savu e-pastu, lai apstiprinātu savu NeoAgent kontu.';

  @override
  String get chooseACategoryOrSearchAcross =>
      'Izvēlieties kategoriju vai meklējiet visos iestatījumos.';

  @override
  String get chooseAPerson => 'Izvēlieties personu';

  @override
  String get chooseAProjectFolder => 'Izvēlieties projekta mapi';

  @override
  String get chooseDefaultsForChatAgentsFallback =>
      'Izvēlieties noklusējuma iestatījumus tērzēšanai, aģentiem, atkāpšanās darbībām un viedajai maršrutēšanai.';

  @override
  String get chooseGroups => 'Izvēlieties grupas';

  @override
  String get chooseHowMuchYouWantTo =>
      'Izvēlieties, cik daudz vēlaties konfigurēt tagad. Abas opcijas var mainīt vēlāk.';

  @override
  String get chooseHowThisTaskShouldStart =>
      'Izvēlieties, kā šai rutīnai jāsākas. Manuāli tā darbojas tikai ar Palaist tūlīt. Grafiks ir balstīts uz laiku. Integrācijas aktivizētāji iedarbojas no pievienotajām oficiālajām lietotnēm.';

  @override
  String get chooseOneToGetStartedNow =>
      'Izvēlieties vienu, lai sāktu tūlīt. Vēlāk varat pievienot vairāk.';

  @override
  String get chooseTheLiveModelAndVoice =>
      'Iestatījumos izvēlieties tiešraides modeli un balsi.';

  @override
  String get chooseTheirGroup => 'Izvēlieties viņu grupu';

  @override
  String chooseWhereThisPersonShouldBe(Object? arg1) {
    return 'Izvēlieties, kur šai personai jāļauj runāt ar $arg1. Vēlāk varat to mainīt sadaļā Kas var ziņot.';
  }

  @override
  String chooseWhichGroupsArg1ShouldJoin(Object? arg1) {
    return 'Izvēlieties, kurām grupām $arg1 jāpievienojas pat tad, ja neviens to nav atzīmējis. Šī platforma var neatšķirt tagus no parastajiem ziņojumiem.';
  }

  @override
  String get chooseWhichModelsEveryAccountOn =>
      'Izvēlieties, kurus modeļus katrs šī servera konts var izvēlēties un ';

  @override
  String chooseWhoArg1TalksToAnd(Object? arg1) {
    return 'Izvēlieties, ar ko $arg1 sarunājas un kad tas pievienojas grupas tērzēšanai.';
  }

  @override
  String chooseWhoCanReachArg1Then(Object? arg1) {
    return 'Izvēlieties, kas var sasniegt $arg1, un pēc tam saglabājiet izmaiņas.';
  }

  @override
  String get chooseWhoMayMessageTheAgent =>
      'Izvēlieties, kas var nosūtīt aģentam ziņojumu WhatsApp kartē ar uzrakstu \"Kas var sūtīt\".';

  @override
  String get chooseYourDefaultModel => 'Izvēlieties savu\nnoklusējuma modeli.';

  @override
  String get chromiumFilesTheTextEditorAnd =>
      'Chromium, faili, teksta redaktors un terminālis ir pieejami no Linux darbvirsmas.';

  @override
  String get claudeCode => 'Klods Kods';

  @override
  String get clear => 'Notīrīt';

  @override
  String get clearAll => 'Notīrīt visu';

  @override
  String clearArg1(Object? arg1) {
    return 'Notīrīt $arg1?';
  }

  @override
  String get clearFilter => 'Notīrīt filtru';

  @override
  String get clearFilters => 'Notīrīt filtrus';

  @override
  String get clearSearch => 'Notīrīt meklēšanu';

  @override
  String get clearView => 'Skaidrs skats';

  @override
  String get cliSession => 'CLI sesija';

  @override
  String get clickIsNotSupportedOnThis =>
      'klikšķis šajā platformā netiek atbalstīts.';

  @override
  String get clickOnceToBeginCapturing =>
      'Noklikšķiniet vienreiz, lai sāktu uzņemšanu';

  @override
  String get clickTypeAndInteractWithDesktop =>
      'Noklikšķiniet, ierakstiet un mijiedarbojieties ar darbvirsmas programmām.';

  @override
  String clickedAtArg1Arg2(Object? arg1, Object? arg2) {
    return 'Noklikšķināts pie ($arg1, $arg2)';
  }

  @override
  String get clickedInTheBrowser => 'Noklikšķināja pārlūkprogrammā';

  @override
  String get clientId => 'Klienta ID';

  @override
  String get clientSecret => 'Klienta noslēpums';

  @override
  String get close => 'Aizvērt';

  @override
  String get closeJ => 'Aizvērt (⌘J)';

  @override
  String get closeTeachMode => 'Aizvērt mācību režīmu';

  @override
  String get closingTheWindowCanEitherKeep =>
      'Aizverot logu, programma NeoAgent var turpināt darboties fonā ar piekļuvi teknei vai pilnībā aizvērt darbvirsmas izpildlaiku.';

  @override
  String get cloudAndSelfHostedInstancesAre =>
      'Tiek atbalstītas mākoņdatošanas un pašmitinātās instances. Vietējie un privātā tīkla vietrāži URL darbojas, kad NeoAgent var tos sasniegt.';

  @override
  String get cloudComputer => 'Mākoņdators';

  @override
  String cloudComputerArg1(Object? arg1) {
    return 'Mākoņdators · $arg1';
  }

  @override
  String get cloudComputerSettingsSavedRestartThe =>
      'Mākoņdatora iestatījumi ir saglabāti. Restartējiet serveri, lai tos lietotu.';

  @override
  String get cloudComputerVm => 'Mākoņdators (VM)';

  @override
  String get cloudComputers => 'Mākoņdatori';

  @override
  String get codeHosting => 'Kodu mitināšana';

  @override
  String get commaSeparatedChannelNamesWithoutThe =>
      'Ar komatu atdalīti kanālu nosaukumi bez #.';

  @override
  String get commaSeparatedForExampleGeneralHelp =>
      'Atdalīts ar komatu, piemēram, #vispārīgi, #palīdzība';

  @override
  String get commaSeparatedTheIssueMustHave =>
      'Atdalīts ar komatu. Jautājumam ir jābūt visiem tiem.';

  @override
  String commandFailedArg1Arg2(Object? arg1, Object? arg2) {
    return 'Komanda neizdevās ($arg1): $arg2';
  }

  @override
  String get commandIsRequired => 'Nepieciešama komanda.';

  @override
  String get commandOutputAccumulatorIsNotActive =>
      'Komandu izvades akumulators nav aktīvs.';

  @override
  String commandOutputUploadFailedArg1Arg2(Object? arg1, Object? arg2) {
    return 'Komandas izvades augšupielāde neizdevās ($arg1): $arg2';
  }

  @override
  String get commandOutputUploadOmittedArtifactMetadata =>
      'Komandas izvades augšupielāde ir izlaisti artefakta metadati.';

  @override
  String get commandOutputWasAlreadyFinalized =>
      'Komandas izvade jau ir pabeigta.';

  @override
  String get commandVXdotoolDevNull2 => 'command -v xdotool >/dev/null 2>&1';

  @override
  String get commandsApps => 'Komandas un lietotnes';

  @override
  String get commandsRunInTheSamePersistent =>
      'Komandas tiek izpildītas tajā pašā pastāvīgā datorā, ko izmanto redzamā darbvirsma.';

  @override
  String get communityChatops => 'Kopiena un ChatOps';

  @override
  String get completeSetup => 'Pabeigt iestatīšanu';

  @override
  String get completeTheWorkflowOnTheDesktop =>
      'Pabeidziet darbplūsmu darbvirsmā.';

  @override
  String get completed => 'Pabeigts';

  @override
  String get completelyBlockedTheAgentCannotUse =>
      'Pilnīgi bloķēts — aģents nevar izmantot šo kategoriju.';

  @override
  String get computerShell => 'Datora apvalks';

  @override
  String get computerUsedByThisSession => 'Šajā sesijā izmantotais dators';

  @override
  String get computerWorkspace => 'Datora darba vieta';

  @override
  String get configurablePersonalWebhookBridge =>
      'Konfigurējams personīgais tīmekļa aizķeres tilts';

  @override
  String get configurableRelayOrWebhookBridge =>
      'Konfigurējams relejs vai tīmekļa aizķeres tilts';

  @override
  String get configurableTalkWebhookBridge =>
      'Konfigurējams Talk tīmekļa aizķeres tilts';

  @override
  String get configurableWebInboxBridge =>
      'Konfigurējams tīmekļa iesūtnes tilts';

  @override
  String get configurableWebhookBridge =>
      'Konfigurējams tīmekļa aizķeres tilts';

  @override
  String get configurableWebhooks => 'Konfigurējamas tīmekļa aizķeres';

  @override
  String get configurationOrInTheEnvFile => 'konfigurācijā vai .env failā.';

  @override
  String get configure => 'Konfigurēt';

  @override
  String get configureWorkspaceBehaviorAndModelDefaults =>
      'Konfigurējiet darbvietas uzvedību un modeļa noklusējuma iestatījumus.';

  @override
  String configuredArg1(Object? arg1) {
    return 'Konfigurēts $arg1';
  }

  @override
  String get confirmEmailChanges => 'Apstipriniet e-pasta izmaiņas';

  @override
  String get confirmNewSignUps => 'Apstipriniet jaunas reģistrācijas';

  @override
  String get confirmPassword => 'Apstipriniet paroli';

  @override
  String get confirmPassword2 => 'Apstipriniet paroli';

  @override
  String get confirmYourEmailBeforeSigningIn =>
      'Pirms pierakstīšanās apstipriniet savu e-pastu. Pārbaudiet pakalpojuma NeoAgent e-pasta ziņojumu.';

  @override
  String get connect => 'Savienot';

  @override
  String get connectAMessagingPlatform =>
      'Pievienojiet\nziņojumapmaiņas platformu.';

  @override
  String get connectAPublicHttpsHomeAssistant =>
      'Pievienojiet publisku HTTPS mājas palīga galapunktu, izmantojot ilgstošas ​​​​piekļuves pilnvaras. Serveris bloķē lokālā, atpakaļcilpas un privātā tīkla adreses.';

  @override
  String get connectAccount => 'Pievienojiet kontu';

  @override
  String connectArg1(Object? arg1) {
    return 'Pievienojiet $arg1';
  }

  @override
  String get connectAsManyAccountsAsYou =>
      'Pievienojiet tik daudz kontu, cik vēlaties. Katra lietotne var izmantot citu kontu.';

  @override
  String connectChannelsChooseWhoArg1Talks(Object? arg1) {
    return 'Savienojiet kanālus, izvēlieties, ar ko $arg1 sarunājas, un skatieties pēdējās darbības.';
  }

  @override
  String get connectInstance => 'Savienojuma instance';

  @override
  String get connectThisIntegrationFirstToPick =>
      'Vispirms pievienojiet šo integrāciju, lai izvēlētos kontu.';

  @override
  String get connectToThisServer => 'Izveidojiet savienojumu ar šo serveri';

  @override
  String get connectWhatsapp => 'Pievienojiet WhatsApp';

  @override
  String get connectYourNextcloudInstanceIncludingSelf =>
      'Pievienojiet savu Nextcloud instanci, tostarp pašmitinātos serverus. NeoAgent atver Nextcloud paša pieteikšanās lapu, lai jūs varētu pierakstīties, izmantojot paroli, SSO vai 2FA.';

  @override
  String get connectYourSelfHostedNeorecallServer =>
      'Pievienojiet savu paša mitināto NeoRecall serveri. Pēc OAuth ekrāna apstiprināšanas NeoAgent saņem tikai lasīšanas piekļuvi vietējai meklēšanai, atmiņām un transkripcijas pierādījumiem.';

  @override
  String get connected => 'Savienots';

  @override
  String get connectedAccount => 'Savienotais konts';

  @override
  String connectedArg1(Object? arg1) {
    return 'Savienots $arg1';
  }

  @override
  String get connectedInstance => 'Savienotā instance';

  @override
  String get connectedNeorecallUser => 'Savienots NeoRecall lietotājs';

  @override
  String get connectedNextcloudUser => 'Pievienots Nextcloud lietotājs';

  @override
  String get connectedServer => 'Savienots serveris';

  @override
  String get connectingToTheLiveVoiceModel =>
      'Notiek savienojuma izveide ar tiešraides balss modeli...';

  @override
  String connectionArg1(Object? arg1) {
    return 'Savienojums #$arg1';
  }

  @override
  String get connectionId => 'Savienojuma ID';

  @override
  String get connectionLooksGood => 'Savienojums izskatās labi.';

  @override
  String get connectionMethod => 'Savienojuma metode';

  @override
  String get containsTextOptional => 'Satur tekstu (pēc izvēles)';

  @override
  String get content => 'Saturs';

  @override
  String get contentSecurityPolicy => 'satura drošības politika';

  @override
  String get continue2 => 'Turpināt';

  @override
  String get continueFullSetup => 'Turpiniet pilnu iestatīšanu';

  @override
  String get continueRun => 'Turpiniet skriet';

  @override
  String get continueToSetup => 'Turpiniet iestatīšanu';

  @override
  String get controlSurface => 'KONTROLES VIRSMA';

  @override
  String controlsAccessToArg1Tools(Object? arg1) {
    return 'Kontrolē piekļuvi $arg1 rīkiem.';
  }

  @override
  String get conversation => 'Saruna';

  @override
  String get conversationIdUsedWhenThisAgent =>
      'Sarunas ID, kas tiek izmantots, kad šis aģents sāk tērzēšanu.';

  @override
  String get cookieSetup => 'Sīkfailu iestatīšana';

  @override
  String get cookiesNotConfigured => 'Sīkfaili nav konfigurēti';

  @override
  String get copiedAsCsv => 'Kopēts kā CSV';

  @override
  String get copiedDebugInfo => 'Kopēta atkļūdošanas informācija';

  @override
  String get copiedExportForTheLast5 =>
      'Nokopēts eksports pēdējiem 5 ziņojumiem';

  @override
  String get copiedFullPrompt => 'Nokopēta pilna uzvedne';

  @override
  String get copiedLogs => 'Kopēti žurnāli';

  @override
  String get copiedRunId => 'Kopēts palaišanas ID';

  @override
  String get copy => 'Kopēt';

  @override
  String get copyAll => 'Kopēt visu';

  @override
  String get copyCodes => 'Kopēt kodus';

  @override
  String get copyCsv => 'Kopēt CSV';

  @override
  String get copyDebugInfo => 'Kopēt atkļūdošanas informāciju';

  @override
  String get copyLink => 'Kopēt saiti';

  @override
  String get copyLogs => 'Kopēt žurnālus';

  @override
  String get copyPrompt => 'Kopēt uzvedni';

  @override
  String get copyResponse => 'Kopēt atbildi';

  @override
  String get copyRunId => 'Kopēt palaišanas ID';

  @override
  String get copyWebhookUrl => 'Kopēt tīmekļa aizķeres URL';

  @override
  String get core => 'Kodols';

  @override
  String get coreMemory => 'galvenā atmiņa';

  @override
  String get coreServicesThisServerDependsOn =>
      'Pamatpakalpojumi, no kuriem ir atkarīgs šis serveris.';

  @override
  String get corsDomainHttpsPublicUrlOrigins =>
      'cors domēna https publiskā URL izcelsme';

  @override
  String get couldHelp => 'Varētu palīdzēt';

  @override
  String get couldNotApproveQrLogin => 'Nevarēja apstiprināt QR pieteikšanos.';

  @override
  String get couldNotApproveQrPairing =>
      'Nevarēja apstiprināt QR savienošanu pārī.';

  @override
  String get couldNotConnect => 'Nevarēja izveidot savienojumu.';

  @override
  String get couldNotCreateBinding => 'Nevarēja izveidot iesiešanu.';

  @override
  String get couldNotDisconnectBitwarden => 'Nevarēja atvienot Bitwarden.';

  @override
  String get couldNotDisconnectHomeAssistant =>
      'Nevarēja atvienot mājas palīgu.';

  @override
  String get couldNotDisconnectNeorecall => 'Nevarēja atvienot NeoRecall.';

  @override
  String get neocloudSetup => 'NeoCloud iestatīšana';

  @override
  String get connectYourNeocloudServer =>
      'Pievienojiet savu NeoCloud serveri. NeoCloud pierakstīšanās lapā jūs izvēlaties, ko NeoAgent drīkst darīt ar jūsu failiem un vai tas drīkst sūtīt dokumentus parakstīšanai.';

  @override
  String get useANeocloudUrlTheNeoagent =>
      'Izmantojiet NeoCloud URL, ko var sasniegt NeoAgent serveris. NeoAgent PUBLIC_URL jābūt sasniedzamam arī no šīs pārlūkprogrammas OAuth atzvanam.';

  @override
  String get connectedNeocloudUser => 'Pievienotais NeoCloud lietotājs';

  @override
  String get neocloudServerUrl => 'NeoCloud servera URL';

  @override
  String get neocloudServerUrlIsRequired => 'NeoCloud servera URL ir obligāts.';

  @override
  String get couldNotSaveNeocloudSetup =>
      'Neizdevās saglabāt NeoCloud iestatījumus.';

  @override
  String get disconnectNeocloud => 'Atvienot NeoCloud?';

  @override
  String get thisRemovesTheNeocloudServerUrl =>
      'Tiks noņemts NeoCloud servera URL un visi šim aģentam pievienotie NeoCloud konti.';

  @override
  String get couldNotDisconnectNeocloud => 'Neizdevās atvienot NeoCloud.';

  @override
  String get neocloudUrlHelperText =>
      'Lokālie un privātā tīkla URL darbojas, ja NeoAgent serveris tos var sasniegt. Faili šifrētās glabātavās NeoAgent nekad netiek parādīti.';

  @override
  String get couldNotDisconnectNextcloud => 'Nevarēja atvienot Nextcloud.';

  @override
  String get couldNotDisconnectTrello => 'Nevarēja atvienot Trello.';

  @override
  String get couldNotLoadDecisions => 'Nevarēja ielādēt lēmumus';

  @override
  String get couldNotLoadUsageData => 'Nevarēja ielādēt lietošanas datus.';

  @override
  String couldNotOpenLinuxSettingsAutomatically(Object? arg1) {
    return 'Nevarēja automātiski atvērt Linux iestatījumus.$arg1';
  }

  @override
  String get couldNotOpenTheProviderLinking =>
      'Nevarēja atvērt pakalpojumu sniedzēja saistīšanas lapu.';

  @override
  String get couldNotOpenTheProviderSign =>
      'Nevarēja atvērt pakalpojumu sniedzēja pierakstīšanās lapu.';

  @override
  String get couldNotOpenTrelloInYour =>
      'Nevarēja atvērt Trello jūsu pārlūkprogrammā.';

  @override
  String get couldNotOpenWorkspaceFileDownload =>
      'Nevarēja atvērt darbvietas faila lejupielādi.';

  @override
  String get couldNotReadTheAndroidApp =>
      'Nevarēja nolasīt Android lietotnes pakotni.';

  @override
  String get couldNotReadTheApk => 'Nevarēja nolasīt APK.';

  @override
  String couldNotRemoveKeyArg1(Object? arg1) {
    return 'Nevarēja noņemt atslēgu: $arg1';
  }

  @override
  String get couldNotSaveAgent => 'Nevarēja saglabāt aģentu.';

  @override
  String get couldNotSaveBitwardenSetup =>
      'Nevarēja saglabāt Bitwarden iestatījumus.';

  @override
  String get couldNotSaveHomeAssistantSetup =>
      'Nevarēja saglabāt mājas palīga iestatījumus.';

  @override
  String get couldNotSaveNeorecallSetup =>
      'Nevarēja saglabāt NeoRecall iestatījumus.';

  @override
  String get couldNotSaveNextcloudSetup =>
      'Nevarēja saglabāt Nextcloud iestatīšanu.';

  @override
  String get couldNotSaveTrelloSetup =>
      'Nevarēja saglabāt Trello iestatījumus.';

  @override
  String get couldNotSendConfirmationEmail =>
      'nevarēja nosūtīt apstiprinājuma e-pastu';

  @override
  String get couldNotStart => 'Nevarēja sākt';

  @override
  String get countAIdAsFiles => '       COUNT(a.id) AS files,\n';

  @override
  String get countAsRuns => '       COUNT(*) AS runs,\n';

  @override
  String get countDistinctRIdAsRuns => '       COUNT(DISTINCT r.id) AS runs,\n';

  @override
  String get countRIdAsRuns => '       COUNT(r.id) AS runs\n';

  @override
  String get create => 'Izveidot';

  @override
  String get createAPasswordFirstToChange =>
      'Vispirms izveidojiet paroli, lai mainītu konta e-pastu.';

  @override
  String get createAPasswordOrLinkAnother =>
      'pirms šīs pierakstīšanās metodes noņemšanas izveidojiet paroli vai izveidojiet saiti ar citu pakalpojumu sniedzēju';

  @override
  String get createLink => 'Izveidot saiti';

  @override
  String get createOrModifyFilesInYour =>
      'Izveidojiet vai modificējiet failus savā darbvietā.';

  @override
  String get createPassword => 'Izveidojiet paroli';

  @override
  String get createTheFirstAccount => 'Izveidojiet pirmo kontu';

  @override
  String get createUpdateOrDeleteSkills =>
      'Izveidojiet, atjauniniet vai dzēsiet prasmes.';

  @override
  String get creatingYourSkill => 'Jūsu prasmes veidošana…';

  @override
  String get credentialBindings => 'Akreditācijas datu stiprinājumi';

  @override
  String get credentialUse => 'Akreditācijas datu izmantošana';

  @override
  String get cronBasedRecurringRunsAndOne =>
      'Uz Cron balstītas atkārtotas darbības un vienreizēja laika izpilde.';

  @override
  String get cronExpression => 'Krona izteiksme';

  @override
  String get ctrlEnterRunsTheQuery => 'Ctrl/⌘+Enter izpilda vaicājumu.';

  @override
  String get ctrlShiftSpace => 'Ctrl + Shift + atstarpe';

  @override
  String currentEmailArg1(Object? arg1) {
    return 'Pašreizējais e-pasts: $arg1';
  }

  @override
  String get currentPassword => 'Pašreizējā parole';

  @override
  String get currentPasswordIsIncorrect => 'pašreizējā parole ir nepareiza';

  @override
  String get currentTwoStepLoginCode =>
      'Pašreizējais divpakāpju pieteikšanās kods';

  @override
  String get customAccess => 'Pielāgota piekļuve';

  @override
  String get customCron => 'Pielāgots Cron';

  @override
  String get customCronMustHave5Fields => 'Custom Cron ir jābūt 5 laukiem.';

  @override
  String get customEndpoint => 'pielāgots galapunkts';

  @override
  String get customField => 'Pielāgots lauks';

  @override
  String get customHeader => 'Pielāgota galvene';

  @override
  String get customHeadersJson => 'Pielāgotas galvenes (JSON)';

  @override
  String get customOpenaiCompatible => 'Pielāgota ar OpenAI saderīga';

  @override
  String get customOpenaiCompatibleEndpoint =>
      'Pielāgots ar OpenAI saderīgs galapunkts';

  @override
  String get customOutgoingUrl => 'Pielāgots izejošais URL';

  @override
  String get dAllowedPermissionsJsonAsAllowed =>
      '       d.allowed_permissions_json AS allowed,\n';

  @override
  String get dCreatedAtAsSince => '       d.created_at AS since\n';

  @override
  String get daily => 'Ikdienas';

  @override
  String get dailyRecap => 'Dienas kopsavilkums';

  @override
  String get databaseQuerySelectCsvTemplates =>
      'datu bāzes vaicājumā atlasiet csv veidnes';

  @override
  String dayArg1(Object? arg1) {
    return 'Diena $arg1';
  }

  @override
  String get dayOfMonth => 'Mēneša diena';

  @override
  String get decideWhichToolsYourAgentMay =>
      'izlemiet, kādus rīkus jūsu aģents var izmantot. Viņi redz tavu vārdu un ';

  @override
  String get decisionHigherUpTheChainWins =>
      'lēmums augstāk ķēde uzvar un parāda slēdzeni ar ';

  @override
  String decisionsShowUpHereAsArg1(Object? arg1, Object? arg2) {
    return 'Šeit tiek parādīti lēmumi, jo $arg1 nolasa apstiprinātās $arg2 grupas. Tiek saglabāti tikai jaunākie 30, un tie tiek atiestatīti, kad serveris restartējas.';
  }

  @override
  String get decline => 'Noraidīt';

  @override
  String deepRunStepArg1(Object? arg1) {
    return 'dziļais skrējiens · solis $arg1';
  }

  @override
  String get deepgramKey => 'Deepgram atslēga';

  @override
  String get default2 => 'Noklusējums';

  @override
  String get default3 => 'NOKLUSĒJUMS';

  @override
  String defaultArg1(Object? arg1) {
    return 'Noklusējums ($arg1)';
  }

  @override
  String get defaultConversation => 'Noklusējuma saruna';

  @override
  String get defaultForNewGroups => 'Noklusējums jaunām grupām';

  @override
  String get defaultGroupParticipation => 'Noklusējuma grupas dalība';

  @override
  String get defaultNeoagentWorkspace => 'Noklusējuma NeoAgent darbvieta';

  @override
  String get defaultOpenai => 'Noklusējums (OpenAI)';

  @override
  String get defaultRateLimits => 'Noklusējuma likmes ierobežojumi';

  @override
  String get defaultRateLimitsSaved =>
      'Noklusējuma ātruma ierobežojumi ir saglabāti.';

  @override
  String get defaultRouting => 'Noklusējuma maršrutēšana';

  @override
  String get defaultSpace => 'Noklusējuma vieta';

  @override
  String get delete => 'Dzēst';

  @override
  String get deleteAccount => 'Dzēst kontu';

  @override
  String get deleteAccountPermanently => 'Vai neatgriezeniski dzēst kontu?';

  @override
  String get deleteAnAccount => 'Dzēst kontu';

  @override
  String deleteArg1(Object? arg1) {
    return 'Vai dzēst @$arg1?';
  }

  @override
  String deleteArg12(Object? arg1) {
    return 'Dzēst ($arg1)';
  }

  @override
  String deleteArg1Arg2Permanently(Object? arg1, Object? arg2) {
    return 'Vai neatgriezeniski dzēst $arg1 $arg2?';
  }

  @override
  String get deleteBinding => 'Dzēst iesiešanu';

  @override
  String get deleteCoreMemoryEntry => 'Vai dzēst pamata atmiņas ierakstu?';

  @override
  String get deleteMcpServer => 'Vai dzēst MCP serveri?';

  @override
  String get deleteMemory => 'Vai dzēst atmiņu?';

  @override
  String get deletePermanentlyErasesAnAccountAnd =>
      'Dzēst neatgriezeniski dzēš kontu un visus tā datus ';

  @override
  String get deleteRun => 'Vai dzēst palaišanu?';

  @override
  String get deleteRun2 => 'Dzēst palaišanu';

  @override
  String get deleteSelectedMemories => 'Vai dzēst atlasītās atmiņas?';

  @override
  String get deleteSession => 'Vai dzēst sesiju?';

  @override
  String get deleteSkill => 'Vai dzēst prasmi?';

  @override
  String get deleteTask => 'Vai dzēst rutīnu?';

  @override
  String deletedArg1(Object? arg1) {
    return 'Svītrots \"$arg1\".';
  }

  @override
  String deletedArg1AndAllOfTheir(Object? arg1) {
    return 'Izdzēsts @$arg1 un visi viņu dati.';
  }

  @override
  String get deliverableArtifactProduced => 'Izgatavots piegādājams artefakts';

  @override
  String get deliverableCompleted => 'Piegāde pabeigta';

  @override
  String get deliverableExecutionStarted => 'Sākta piegādes izpilde';

  @override
  String get deliverableSelected => 'Atlasīts piegādes veids';

  @override
  String get deliverableValidationFailed => 'Piegādājamā validācija neizdevās';

  @override
  String get deliverableValidationStarted => 'Sākta piegādes apstiprināšana';

  @override
  String get deny => 'Noliegt';

  @override
  String get describeTheOutcomeThenDemonstrateIt =>
      'Aprakstiet rezultātu un pēc tam demonstrējiet to uz darbvirsmas';

  @override
  String get describeWhatToBuildOrChange => 'Aprakstiet, ko būvēt vai mainīt…';

  @override
  String get description => 'Apraksts';

  @override
  String get desktopApp => 'Darbvirsmas lietotne';

  @override
  String get desktopAppControlsAvailable =>
      'Pieejamas darbvirsmas lietotņu vadīklas';

  @override
  String get desktopCaptureIsNotAvailableOn =>
      'Darbvirsmas uztveršana šajā platformā nav pieejama.';

  @override
  String get desktopCommandOutputUploadCancelled =>
      'Darbvirsmas komandas izvades augšupielāde ir atcelta.';

  @override
  String get desktopCompanionCommandWasCancelled =>
      'Darbvirsmas pavadošā komanda tika atcelta.';

  @override
  String get desktopCompanionConnectionTimedOut =>
      'Darbvirsmas pavadošā savienojuma noildze.';

  @override
  String get desktopCompanionHandshakeTimedOut =>
      'Darbvirsmas pavadošā rokasspiediena noildze.';

  @override
  String get desktopCompanionIsNotAvailableHere =>
      'Darbvirsmas pavadonis šeit nav pieejams.';

  @override
  String get desktopCompanionIsPausedLocally =>
      'Darbvirsmas pavadonis ir lokāli apturēts.';

  @override
  String desktopCompanionMessageHandlingFailedArg1(Object? arg1) {
    return 'Darbvirsmas pavadošo ziņojumu apstrāde neizdevās: $arg1';
  }

  @override
  String get desktopCompanionPermissionSettingsAreUnavailable =>
      'Darbvirsmas pavadoņu atļauju iestatījumi tīmeklī nav pieejami.';

  @override
  String get desktopCompanionPermissionSettingsAreUnavailable2 =>
      'Darbvirsmas pavadoņu atļauju iestatījumi šajā platformā nav pieejami.';

  @override
  String get desktopCompanionRejected => 'Darbvirsmas pavadonis noraidīts.';

  @override
  String desktopCompanionResponseFailedArg1(Object? arg1) {
    return 'Darbvirsmas pavadošā atbilde neizdevās: $arg1';
  }

  @override
  String get desktopControl => 'Darbvirsmas vadība';

  @override
  String get desktopFailedToStart => 'Darbvirsmu neizdevās startēt';

  @override
  String desktopStreamCaptureFailedArg1(Object? arg1) {
    return 'Darbvirsmas straumes uztveršana neizdevās: $arg1';
  }

  @override
  String get destinationId => 'Galamērķa ID';

  @override
  String get deviceAccess => 'Ierīces piekļuve';

  @override
  String get deviceSettings => 'Ierīces iestatījumi';

  @override
  String get devices => 'Ierīces';

  @override
  String get diagnosticsSaved => 'Diagnostika saglabāta.';

  @override
  String get directBluebubblesImessageBridge =>
      'Tiešais BlueBubbles iMessage tilts';

  @override
  String get directMessagesRemainResponsiveAllowlistedGroups =>
      'Tiešie ziņojumi paliek atsaucīgi. Atļautās grupas izmanto tālāk norādīto dalības režīmu.';

  @override
  String get directoryDoesNotExist => 'Direktorija nepastāv.';

  @override
  String get disable2fa => 'Atspējot 2FA';

  @override
  String get disableAll => 'Atspējot visu';

  @override
  String get discard => 'Izmest';

  @override
  String get disconnect => 'Atvienot';

  @override
  String get disconnectHomeAssistant => 'Atvienot mājas palīgu?';

  @override
  String get disconnectNeorecall => 'Vai atvienot NeoRecall?';

  @override
  String get disconnectNextcloud => 'Vai atvienot Nextcloud?';

  @override
  String get disconnectPlatform => 'Atvienojiet platformu';

  @override
  String get disconnectTrello => 'Vai atvienot Trello?';

  @override
  String get discoveryFailed => 'Atklāšana neizdevās';

  @override
  String get dismiss => 'Atlaist';

  @override
  String get displayIdIsRequired => 'Nepieciešams displeja ID.';

  @override
  String get displayName => 'Parādāmais vārds';

  @override
  String get displayNameMustBe64Characters =>
      'Parādāmajam nosaukumam ir jābūt 64 vai mazāk rakstzīmēm.';

  @override
  String get displayNameSaved => 'Parādāmais vārds ir saglabāts.';

  @override
  String get doNotIncludeYourUsernameOr =>
      'Neiekļaujiet savu lietotājvārdu vai e-pasta adresi.';

  @override
  String get done => 'Gatavs';

  @override
  String get downloadingTheNeoagentBackend =>
      'Notiek NeoAgent aizmugursistēmas lejupielāde';

  @override
  String get draft => 'Melnraksts';

  @override
  String get dragIsNotSupportedOnThis =>
      'vilkšana šajā platformā netiek atbalstīta.';

  @override
  String get draggedOnTheScreen => 'Velkot uz ekrāna';

  @override
  String get dropAnApkOrApkBundle =>
      'Nometiet šeit APK vai APK komplektu, lai to instalētu';

  @override
  String get dropApkOrApksHere => 'Nometiet šeit APK vai .apks';

  @override
  String get durableInstructionsForVoiceAndInteraction =>
      'Izturīgas balss un mijiedarbības stila instrukcijas. Drošības un izpildes noteikumi joprojām ir prioritāte.';

  @override
  String get eGAlexSLaptop => 'piem. Aleksa klēpjdators';

  @override
  String get eGMyLocalServer => 'piem. Mans vietējais serveris';

  @override
  String get edit => 'Rediģēt';

  @override
  String get editAgent => 'Rediģēt aģentu';

  @override
  String get editCoreMemoryEntry => 'Rediģēt galvenās atmiņas ierakstu';

  @override
  String get editInstructions => 'Rediģēt instrukcijas';

  @override
  String get editMcpServer => 'Rediģēt MCP serveri';

  @override
  String get editTask => 'Rediģēt rutīnu';

  @override
  String editedArg1(Object? arg1) {
    return 'Rediģēts $arg1';
  }

  @override
  String get email => 'E-pasts';

  @override
  String get emailAccountOwnersAboutSignIns =>
      'E-pasta kontu īpašniekiem par pierakstīšanos, kas izskatās neparasti.';

  @override
  String get emailAccountOwnersWhenTheirAccount =>
      'Nosūtiet e-pasta ziņojumu kontu īpašniekiem, kad mainās viņu konta informācija.';

  @override
  String get emailCode => 'E-pasta kods';

  @override
  String get emailConfirmationRequired => 'nepieciešams e-pasta apstiprinājums';

  @override
  String get emailIsAlreadyInUse => 'e-pasts jau tiek izmantots';

  @override
  String get emailSavedIfConfirmationIsRequired =>
      'E-pasts saglabāts. Ja ir nepieciešams apstiprinājums, pārbaudiet jauno adresi, lai atrastu NeoAgent apstiprinājuma saiti.';

  @override
  String get emailSettingsSaved => 'E-pasta iestatījumi saglabāti.';

  @override
  String get emailUnverified => 'E-pasts nav apstiprināts';

  @override
  String get empty => 'Tukšs';

  @override
  String get emptyFile => 'Tukšs fails';

  @override
  String get emptyFolder => 'Tukša mape';

  @override
  String emptyUsesTheServerDefaultArg1(Object? arg1) {
    return 'Tukšs izmanto servera noklusējuma iestatījumu ($arg1).';
  }

  @override
  String get enable2fa => 'Iespējot 2FA';

  @override
  String get enableAll => 'Iespējot visu';

  @override
  String get enableBehaviorModules => 'Iespējot uzvedības moduļus';

  @override
  String get enableOrDisableModels => 'Iespējot vai atspējot modeļus';

  @override
  String get enabled => 'Iespējots';

  @override
  String get encryptedPrivateToYourAccount => 'Šifrēts, privāts jūsu kontam';

  @override
  String get end => 'Beigas';

  @override
  String get endCall => 'Beigt zvanu';

  @override
  String get endVoiceCall => 'Vai beigt balss zvanu?';

  @override
  String get endpoint => 'Galapunkts';

  @override
  String get enterAPassword => 'Ievadiet paroli.';

  @override
  String get enterAUsername => 'Ievadiet lietotājvārdu.';

  @override
  String get enterAValidEmailAddress => 'Ievadiet derīgu e-pasta adresi.';

  @override
  String get enterAnAddressManually => 'Ievadiet adresi manuāli';

  @override
  String get enterAnApiKeyFirst => 'Vispirms ievadiet API atslēgu.';

  @override
  String get enterInviteLink => 'Ievadiet uzaicinājuma saiti';

  @override
  String get enterTheAddressOfANeoagent => 'Ievadiet NeoAgent servera adresi.';

  @override
  String enterTheDetailsArg1GaveYou(Object? arg1, Object? arg2) {
    return 'Ievadiet $arg1 sniegto informāciju, lai $arg2 varētu nosūtīt un saņemt ziņas.';
  }

  @override
  String get enterYour2faOrRecoveryCode =>
      'Ievadiet savu 2FA vai atkopšanas kodu.';

  @override
  String get enterYourCurrentPasswordToChange =>
      'Ievadiet savu pašreizējo paroli, lai to mainītu.';

  @override
  String get enterYourCurrentPasswordToSave =>
      'Ievadiet savu pašreizējo paroli, lai saglabātu e-pasta izmaiņas.';

  @override
  String get enterYourNeoagentAccountDetails =>
      'Ievadiet sava NeoAgent konta informāciju.';

  @override
  String get enterYourUsernameOrAccountEmail =>
      'Ievadiet savu lietotājvārdu vai konta e-pastu. NeoAgent nosūtīs atiestatīšanas saiti, ja tā var atbilst kontam.';

  @override
  String get enterYourUsernameOrEmail =>
      'Ievadiet savu lietotājvārdu vai e-pastu.';

  @override
  String entityArg1(Object? arg1) {
    return 'Uzņēmums: $arg1';
  }

  @override
  String get environment => 'Vide';

  @override
  String get error => 'Kļūda';

  @override
  String errorArg1(Object? arg1) {
    return '\nkļūda: $arg1';
  }

  @override
  String get errorsFromTheRecentLogGrouped =>
      'Kļūdas no nesenā žurnāla, grupētas pēc ziņojuma.';

  @override
  String get errorsProblemsFailures => 'kļūdas problēmas neveiksmes';

  @override
  String get eventTypesCommaSeparated => 'Pasākumu veidi (atdalīti ar komatu)';

  @override
  String get every15Minutes => 'Ik pēc 15 minūtēm';

  @override
  String get every30Minutes => 'Ik pēc 30 minūtēm';

  @override
  String get everyAccountOnThisServerLoses =>
      'Katrs konts šajā serverī zaudē šo koplietoto atslēgu. Konti ';

  @override
  String get everyAccountOnThisServerUses =>
      'Katrs konts šajā serverī izmanto šo adresi ';

  @override
  String get everyActiveSessionForThisAccount =>
      'Katra šī konta aktīvā sesija beidzas. Viņi var pierakstīties ';

  @override
  String get everyDay0800 => 'Katru dienu · 08:00';

  @override
  String get everyDay2000 => 'Katru dienu · 20:00';

  @override
  String get everyHour => 'Katru stundu';

  @override
  String get everyRunOnThisServerAll => 'Katru reizi šajā serverī, visu laiku.';

  @override
  String everyoneInTheseGroupsChannelsOr(Object? arg1) {
    return 'Ikviens šo grupu, kanālu vai telpu dalībnieks var runāt ar $arg1.';
  }

  @override
  String get everyoneInThisGroup => 'Visi šajā grupā';

  @override
  String everythingArg1TurnedOffForYour(Object? arg1) {
    return 'Viss, kas $arg1 ir izslēgts jūsu aģentam, nāk ';
  }

  @override
  String get everythingElseIsTurnedOff => 'Viss pārējais ir izslēgts.';

  @override
  String get everythingIsAvailableFromTheDesktop =>
      'Viss ir pieejams no darbvirsmas.';

  @override
  String everythingYouTurnedOffForArg1(Object? arg1) {
    return 'Viss, ko izslēdzāt $arg1, atgriežas ';
  }

  @override
  String get exactWebOriginsAllowedToMake =>
      'Precīza tīmekļa izcelsme ļauj veikt vairāku izcelsmju pieprasījumus, ';

  @override
  String get executeJavascriptInsideYourBrowserSession =>
      'Izpildiet JavaScript pārlūkprogrammas sesijā.';

  @override
  String get execution => 'Izpilde';

  @override
  String get executionDetailsAreUnavailableForThis =>
      'Izpildes informācija šim palaišanai nav pieejama.';

  @override
  String get executionPlanCreated => 'Izpildes plāns izveidots.';

  @override
  String exerciseArg1Sessions(Object? arg1) {
    return 'Vingrinājumu $arg1 sesijas';
  }

  @override
  String exitArg1(Object? arg1) {
    return '[iziet no $arg1]';
  }

  @override
  String expiresArg1(Object? arg1) {
    return 'Beidzas $arg1';
  }

  @override
  String get explainThisProject => 'Izskaidrojiet šo projektu';

  @override
  String exploredArg1(Object? arg1) {
    return 'Izpētīts $arg1';
  }

  @override
  String exploredArg1Arg2(Object? arg1, Object? arg2) {
    return 'Izpētīts $arg1$arg2';
  }

  @override
  String get exploredTheWorkspace => 'Izpētīja darbvietu';

  @override
  String exportFailedArg1(Object? arg1) {
    return 'Eksportēšana neizdevās: $arg1';
  }

  @override
  String get exportLast5Messages => 'Eksportēt pēdējos 5 ziņojumus';

  @override
  String get exportMyData => 'Eksportēt manus datus';

  @override
  String externalBrowserLaunchFailedWithExit(Object? arg1) {
    return 'Ārējās pārlūkprogrammas palaišana neizdevās ar izejas kodu $arg1.';
  }

  @override
  String get externalBrowserLaunchIsNotSupported =>
      'Ārējās pārlūkprogrammas palaišana šajā platformā netiek atbalstīta.';

  @override
  String get externalBrowserLaunchTimedOut =>
      'Ārējās pārlūkprogrammas palaišanas noildze.';

  @override
  String get externalMcpTools => 'Ārējie un MCP rīki';

  @override
  String get extraButtons => 'Papildu pogas';

  @override
  String get extractingTheNeoagentRuntime => 'NeoAgent izpildlaika izvilkšana';

  @override
  String get failed => 'Neizdevās';

  @override
  String failedToConnectArg1(Object? arg1) {
    return 'Neizdevās izveidot savienojumu: $arg1';
  }

  @override
  String failedToConnectArg1Arg2(Object? arg1, Object? arg2) {
    return 'Neizdevās izveidot savienojumu $arg1: $arg2';
  }

  @override
  String failedToDeleteArg1Arg2(Object? arg1, Object? arg2) {
    return 'Neizdevās izdzēst \"$arg1\": $arg2';
  }

  @override
  String get failedToFetch => 'neizdevās atnest';

  @override
  String failedToGeneratePromptArg1(Object? arg1) {
    return 'Neizdevās ģenerēt uzvedni: $arg1';
  }

  @override
  String get failedToLaunchExternalBrowserVia =>
      'Neizdevās palaist ārējo pārlūkprogrammu, izmantojot url_launcher.';

  @override
  String get failedToLaunchOauthFlow => 'Neizdevās palaist OAuth plūsmu.';

  @override
  String get failedToLoadPolicies => 'Neizdevās ielādēt politikas';

  @override
  String failedToSaveArg1(Object? arg1) {
    return 'Neizdevās saglabāt: $arg1';
  }

  @override
  String get failedToSaveMcpServer => 'Neizdevās saglabāt MCP serveri.';

  @override
  String failedToSaveSelectionArg1(Object? arg1) {
    return 'Neizdevās saglabāt atlasi: $arg1';
  }

  @override
  String failedToSendNotificationToBackend(Object? arg1) {
    return 'Neizdevās nosūtīt paziņojumu aizmugursistēmai: $arg1';
  }

  @override
  String get fair => 'Godīgi';

  @override
  String get fasterReplies => 'Ātrākas atbildes';

  @override
  String get fewerModelCalls => 'Mazāk modeļu zvanu';

  @override
  String get fieldEmptyToRestoreTheBuilt =>
      'lauks ir tukšs, lai atjaunotu iebūvēto noklusējuma vērtību.';

  @override
  String get fileExceedsThe1MibEditor =>
      'Fails pārsniedz 1 MiB redaktora ierobežojumu.';

  @override
  String get fileExceedsTheSupportedSizeLimit =>
      'Fails pārsniedz atbalstīto lieluma ierobežojumu.';

  @override
  String get fileWrites => 'Fails raksta';

  @override
  String get filename => 'Faila nosaukums';

  @override
  String get files => 'Faili';

  @override
  String get filesNeoagentWritesOrEditsIn =>
      'Šeit tiek parādīti faili, ko NeoAgent raksta vai rediģē šajā sesijā.';

  @override
  String get filesSavedByAllUsers => 'Visu lietotāju saglabātie faili';

  @override
  String get fillApprovedLoginsOrAuthenticateRequests =>
      'Aizpildiet apstiprinātos pieteikšanās datus vai autentificējiet pieprasījumus, neparādot AI noslēpumus.';

  @override
  String get finalResponse => 'Galīgā atbilde';

  @override
  String get findAPlatform => 'Atrodiet platformu';

  @override
  String get findAndFixABug => 'Atrodiet un izlabojiet kļūdu';

  @override
  String get findRecentChats => 'Atrodiet jaunākās tērzēšanas sarunas';

  @override
  String get findingTheCorrectNeoagentRuntime =>
      'Pareizā NeoAgent izpildlaika atrašana';

  @override
  String get finish => 'Pabeigt';

  @override
  String get finishAtTheScheduledTime => 'Pabeidziet plānotajā laikā';

  @override
  String finishSigningInToArg1In(Object? arg1) {
    return 'Pabeidziet pierakstīšanos pakalpojumā $arg1 savā pārlūkprogrammā un pēc tam vēlreiz izveidojiet savienojumu.';
  }

  @override
  String get flowGraph => 'Plūsmas grafiks';

  @override
  String get flutterApp => 'Lietotne Flutter';

  @override
  String get focusedExecutionProfile => 'Koncentrēts izpildes profils';

  @override
  String get folderIdOptional => 'Mapes ID (pēc izvēles)';

  @override
  String get folderUnavailable => 'Mape nav pieejama';

  @override
  String get forExampleHttpsMatrixOrg => 'Piemēram, https://matrix.org';

  @override
  String get forHostedOrAdvancedNetworkSetups =>
      'Mitinātiem vai uzlabotiem tīkla iestatījumiem';

  @override
  String get forLinksInEmailsBlankUses =>
      'Par saitēm e-pastos. Blank izmanto servera publisko URL.';

  @override
  String get forgotPassword => 'Aizmirsāt paroli?';

  @override
  String get frameUnavailable => 'Rāmis nav pieejams';

  @override
  String freshnessArg1(Object? arg1) {
    return 'svaigums: $arg1';
  }

  @override
  String get fridays1700 => 'Piektdienās · 17:00';

  @override
  String get fromAgentRuns => 'FROM agent_runs\n';

  @override
  String get fromAgentRunsR => 'FROM agent_runs r\n';

  @override
  String get fromAgentsA => 'FROM agents a\n';

  @override
  String get fromBotfatherAfterYouCreateThe =>
      'No BotFather pēc robota izveides.';

  @override
  String get fromIntegrationConnectionsIc =>
      'FROM integration_connections ic\n';

  @override
  String fromNowOnArg1DecidesWhich(Object? arg1) {
    return 'No šī brīža $arg1 izlemj, kādus rīkus jūsu aģents drīkst izmantot. Viņi ';
  }

  @override
  String get fromTheDiscordDeveloperPortalUnder =>
      'No Discord izstrādātāju portāla, kas atrodas zem jūsu robotprogrammatūras.';

  @override
  String get fromTheLineDevelopersConsole => 'No LINE Developers Console.';

  @override
  String get fromTheMatrixClientOrBot => 'No Matrix klienta vai robota konta.';

  @override
  String get fromTwitchappsComTmiOrYour =>
      'No vietnes twitchapps.com/tmi vai jūsu Twitch izstrādātāja lietotnes.';

  @override
  String get fromUserDelegationsD => 'FROM user_delegations d\n';

  @override
  String get fromUserSessionsS => 'FROM user_sessions s\n';

  @override
  String get fromUsersU => 'FROM users u\n';

  @override
  String get fullPrompt => 'Pilna uzvedne';

  @override
  String get fullSetup => 'Pilna iestatīšana';

  @override
  String get general => 'Ģenerālis';

  @override
  String get generalSettings => 'Vispārīgi iestatījumi';

  @override
  String get generalSettingsSaved => 'Vispārīgie iestatījumi ir saglabāti.';

  @override
  String get generateAPromptForAnotherAi =>
      'Ģenerējiet uzvedni citam AI, ielīmējiet atbildi šeit, lai importētu atmiņas.';

  @override
  String get generatePrompt => 'Ģenerēt uzvedni';

  @override
  String geofenceTrackingErrorArg1(Object? arg1) {
    return 'Ģeožoga izsekošanas kļūda: $arg1';
  }

  @override
  String get getInspired => 'Gūstiet iedvesmu';

  @override
  String get githubCopilot => 'GitHub Copilot';

  @override
  String get githubCopilotAndOpenaiCodex => 'GitHub Copilot un OpenAI Codex';

  @override
  String get githubIssueOpened => 'Atvērta GitHub problēma';

  @override
  String get neorecallMemoryCreated => 'NeoRecall atmiņa izveidota';

  @override
  String githubReleaseCheckFailedWithHttp(Object? arg1) {
    return 'GitHub izlaišanas pārbaude neizdevās, izmantojot HTTP $arg1.';
  }

  @override
  String get githubReleasePayloadWasNotA =>
      'GitHub laidiena derīgā slodze nebija laidienu saraksts.';

  @override
  String get githubUsernameThatOpenedTheIssue =>
      'GitHub lietotājvārds, kas atklāja problēmu';

  @override
  String get gmailMessageReceived => 'Gmail ziņa saņemta';

  @override
  String get good => 'Labi';

  @override
  String get goodAfternoon => 'Laba pēcpusdiena';

  @override
  String get goodEvening => 'Labvakar';

  @override
  String get goodMorning => 'Labrīt';

  @override
  String get goodPasswordALittleMoreLength =>
      'Laba parole. Nedaudz lielāks garums padara to stiprāku.';

  @override
  String get googleChat => 'Google tērzēšana';

  @override
  String get googleWorkspace => 'Google Workspace';

  @override
  String get gptLiveUsesYourOpenaiApi =>
      'GPT-Live izmanto jūsu OpenAI API atslēgu, bet Gemini Live jūsu Google AI atslēgu. Izmaiņas attiecas uz nākamo zvanu.';

  @override
  String get grantHealthConnectPermissionsBeforeSyncing =>
      'Pirms sinhronizēšanas piešķiriet Health Connect atļaujas.';

  @override
  String get groupByAId => 'GROUP BY a.id\n';

  @override
  String get groupByDay => 'GROUP BY day\n';

  @override
  String get groupByUId => 'GROUP BY u.id\n';

  @override
  String get groupChannelOrRoom => 'Grupa, kanāls vai telpa';

  @override
  String get groupType => 'Grupas veids';

  @override
  String get groupsAndChannels => 'Grupas un kanāli';

  @override
  String groupsArg1(Object? arg1) {
    return 'Grupas: $arg1';
  }

  @override
  String groupsArg1HasNotSeenYet(Object? arg1) {
    return 'Grupas $arg1, kuras vēl nav redzējušas, sekos tam.';
  }

  @override
  String get handsFreeTalkFreelyInterruptAnytime =>
      'Brīvroku režīms (runājiet brīvi, pārtrauciet jebkurā laikā)';

  @override
  String get headerName => 'Virsraksta nosaukums';

  @override
  String get headlinesOnTheTopicsYouCare =>
      'Virsraksti par jums svarīgām tēmām, filtrēti pēc signāla.';

  @override
  String get health => 'Veselība';

  @override
  String get healthChecks => 'Veselības pārbaudes';

  @override
  String get healthConnect => 'veselība savienot';

  @override
  String get healthConnectIsNotAvailableOn =>
      'Health Connect nav pieejams šajā ierīcē.';

  @override
  String get healthConnectSyncStatusAndStored =>
      'Health Connect sinhronizācijas statuss un saglabātie aizmugursistēmas rādītāji.';

  @override
  String get healthStatusIsUnavailable => 'Veselības stāvoklis nav pieejams.';

  @override
  String get healthSyncIsAvailableOnAndroid =>
      'Veselības sinhronizācija ir pieejama tikai operētājsistēmā Android.';

  @override
  String heartArg1Records(Object? arg1) {
    return 'Sirds $arg1 ieraksti';
  }

  @override
  String get heldBack => 'Atturējās';

  @override
  String get helper => 'Palīgs';

  @override
  String helperArg1(Object? arg1) {
    return 'Palīgs: $arg1';
  }

  @override
  String hereRevokeAdminWithNeoagentAdmin(Object? arg1) {
    return 'šeit. Vispirms atsaukt administratoru ar “neoagent admin revoke $arg1”.';
  }

  @override
  String get higherValuesMakeNeoagentMoreSelective =>
      'Augstākas vērtības padara NeoAgent selektīvāku grupās.';

  @override
  String get highlyRecommended => 'Ļoti ieteicams';

  @override
  String get holdButton131ForTheAssistant => 'Turiet asistenta pogu 131.';

  @override
  String get holdCtrlShiftSpaceToTalk =>
      'Lai runātu, turiet nospiestu taustiņu kombināciju Ctrl+Shift+Space';

  @override
  String get holdToTalk => 'Turiet, lai runātu.';

  @override
  String get holdToTalk2 => 'Turiet, lai runātu';

  @override
  String get home => 'Sākums';

  @override
  String get homeAssistantLongLivedAccessToken =>
      'Nepieciešams mājas palīga ilgstošas ​​piekļuves marķieris.';

  @override
  String get homeAssistantSetup => 'Mājas palīga iestatīšana';

  @override
  String get homeAssistantUrl => 'Mājas palīga URL';

  @override
  String get homeAssistantUrlIsRequired => 'Nepieciešams mājas palīga URL.';

  @override
  String get homeserverTokenWithRoomPolling =>
      'Mājas servera pilnvara ar telpas aptauju';

  @override
  String get homeserverUrl => 'Mājas servera URL';

  @override
  String get hostedServiceYourKeysAreEncrypted =>
      'mitināts pakalpojums). Jūsu atslēgas ir šifrētas, un tās var izmantot tikai ';

  @override
  String get hostnameOfTheIrcNetworkFor =>
      'IRC tīkla resursdatora nosaukums, piemēram, irc.libera.chat';

  @override
  String get hourly => 'Stundu';

  @override
  String get hourlyInboxCheck => 'Stundu iesūtnes pārbaude';

  @override
  String get howLongConfirmationLinksStayValid =>
      'Cik ilgi apstiprinājuma saites paliek spēkā.';

  @override
  String get howOftenThisAgentLooksFor =>
      'Cik bieži šis aģents meklē jaunus telpas ziņojumus.';

  @override
  String get howOftenThisAgentLooksFor2 =>
      'Cik bieži šis aģents meklē jaunus signāla ziņojumus.';

  @override
  String get howTeamsWork => 'Kā komandas strādā';

  @override
  String get howThisServerIsReachedPlus =>
      'Kā tiek sasniegts šis serveris, kā arī servera mēroga slēdži.';

  @override
  String get httpsSessionCookie => 'https sesijas sīkfails';

  @override
  String get iCouldNotCompleteThatRequest =>
      'Es nevarēju šobrīd izpildīt šo pieprasījumu. Lūdzu, pēc brīža mēģiniet vēlreiz.';

  @override
  String get icStatusIcAccountEmailIc =>
      '       ic.status, ic.account_email, ic.last_connected_at\n';

  @override
  String get idle => 'Dīkstāvē';

  @override
  String ifArg1AsksForAWebhook(Object? arg1, Object? arg2) {
    return 'Ja $arg1 pieprasa tīmekļa aizķeres URL, ielīmējiet to, lai ziņojumi varētu sasniegt $arg2.';
  }

  @override
  String get ifThatAccountHasAConfirmed =>
      'Ja šim kontam ir apstiprināts e-pasts, NeoAgent nosūtīs paroles atiestatīšanas saiti.';

  @override
  String get ifTheServiceRequiresAToken =>
      'Ja pakalpojumam ir nepieciešams marķieris izejošajiem pieprasījumiem.';

  @override
  String get ignoreGroups => 'Ignorēt grupas';

  @override
  String get ignoreThisChat => 'Ignorēt šo tērzēšanu';

  @override
  String get ignoredChannels => 'Ignorētie kanāli';

  @override
  String ignoredMalformedDesktopCompanionMessageArg1(Object? arg1) {
    return 'Ignorēts nepareizi veidots darbvirsmas pavadošais ziņojums: $arg1';
  }

  @override
  String impArg1(Object? arg1) {
    return 'Imp $arg1';
  }

  @override
  String get implementThePlanAbove => 'Īstenojiet iepriekš minēto plānu.';

  @override
  String get implementThisPlan => 'Īstenojiet šo plānu';

  @override
  String get implicitTls => 'Netiešs TLS';

  @override
  String get import => 'Importēt';

  @override
  String importFailedArg1(Object? arg1) {
    return 'Importēšana neizdevās: $arg1';
  }

  @override
  String get importFromComputer => 'Importēt no datora';

  @override
  String get importMemoryTransfer => 'Vai importēt atmiņas pārsūtīšanu?';

  @override
  String get importance => 'Svarīgums';

  @override
  String importedArg1Memories(Object? arg1) {
    return 'Importētas $arg1 atmiņas, ';
  }

  @override
  String inArg1STeam(Object? arg1) {
    return '@$arg1 komandā';
  }

  @override
  String get inBackground => 'fons';

  @override
  String get incomingAndOutgoingChannelMessagesWill =>
      'Šeit tiks parādīti ienākošo un izejošo kanālu ziņojumi.';

  @override
  String get incomingInAppVoiceCallsFrom =>
      'Ienākošie balss zvani lietotnē no NeoAgent';

  @override
  String get incomingMessages => 'Ienākošās ziņas';

  @override
  String get incomingNeoagentCall => 'Ienākošais NeoAgent zvans';

  @override
  String get incomingNeoagentCall2 => 'IENĀKŠAIS NEOAGENT ZVANS';

  @override
  String get incomingWebhookAndOutgoingCallbackSupport =>
      'Ienākošo tīmekļa aizķeres un izejošo atzvanīšanas atbalsts';

  @override
  String get incorporatingSteering => 'Ietver stūrēšanu';

  @override
  String get input => 'Ievade';

  @override
  String get inputMode => 'Ievades režīms';

  @override
  String get insertATemplate => 'Ievietojiet veidni';

  @override
  String get install => 'Instalējiet';

  @override
  String get installASignedSelfContainedRuntime =>
      'Instalējiet parakstītu, autonomu izpildlaiku. Node.js, npm, Git un termināļa komandas nav nepieciešamas.';

  @override
  String get installApk => 'Instalējiet APK';

  @override
  String get installApkBundle => 'Instalējiet APK/paku';

  @override
  String get installApkClickOrDropA =>
      'Instalējiet APK — noklikšķiniet uz .apk faila vai nometiet to';

  @override
  String get installNeoagent => 'Instalējiet NeoAgent';

  @override
  String get installNeoagentOnThisComputerWithout =>
      'Instalējiet NeoAgent šajā datorā bez termināļa vai izveidojiet savienojumu ar tādu, kas jau darbojas.';

  @override
  String get installTheBackend => 'Instalējiet aizmuguri';

  @override
  String get installTheCoreWithExtraOptional =>
      'Instalējiet kodolu ar papildu izvēles iestatīšanu. AI nodrošinātāja atslēgas tiek pievienotas pēc tam, tāpat kā Quickstart.';

  @override
  String get installTheSecureCoreThenCreate =>
      'Instalējiet drošo kodolu un pēc tam izveidojiet savu kontu. Pēc tam pievienojiet AI nodrošinātāja atslēgas.';

  @override
  String installedArg1LastCheckedArg2(Object? arg1, Object? arg2) {
    return 'Uzstādīts: $arg1 • Pēdējā pārbaude: $arg2';
  }

  @override
  String get instructions => 'Norādījumi';

  @override
  String get integration => 'Integrācija';

  @override
  String get integrationConnections => 'Integrācijas savienojumi';

  @override
  String get integrationSettingsSaved =>
      'Integrācijas iestatījumi ir saglabāti.';

  @override
  String get integrations => 'Integrācijas';

  @override
  String get integrationsOauthCallbackAndRegisterThat =>
      'integrations/oauth/callback un reģistrējiet to pašu ';

  @override
  String get interruptAi => 'Pārtraukt AI';

  @override
  String get invalid2fa => 'nederīgs 2fa';

  @override
  String get invalidArgumentS => 'Nederīgs(-i) arguments(-i): ';

  @override
  String get invalidCredentials => 'nederīgi akreditācijas dati';

  @override
  String get invalidNeoagentRuntimeManifest =>
      'Nederīgs NeoAgent izpildlaika manifests.';

  @override
  String get inviteLink => 'Uzaicinājuma saite';

  @override
  String get inviteLinkReady => 'Uzaicinājuma saite ir gatava';

  @override
  String get inviteLinks => 'Uzaicinājuma saites';

  @override
  String get iphoneApp => 'iPhone lietotne';

  @override
  String get issues => 'problēmas';

  @override
  String get issuesAppearOnceTheLogLoads =>
      'Tiklīdz žurnāls tiek ielādēts, parādās problēmas.';

  @override
  String get itCanTBeUndone => 'To nevar atsaukt.';

  @override
  String get itMayHaveBeenDeleted => 'Iespējams, tas ir izdzēsts.';

  @override
  String get javaRuntime => 'java izpildlaiks';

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
    return 'Pievienojās $arg1';
  }

  @override
  String get joinedInTheLast7Days => 'Pievienojies pēdējo 7 dienu laikā';

  @override
  String get joiningATeam => 'Pievienošanās komandai';

  @override
  String get joiningIsOffHere => 'Pievienošanās šeit ir izslēgta';

  @override
  String get jsonFieldThatContainsTheMessage =>
      'JSON lauks, kurā ir ziņojuma teksts. Parasti teksts.';

  @override
  String get jsonFieldThatIdentifiesWhoThe =>
      'JSON lauks, kas identificē, kam ziņojums ir paredzēts.';

  @override
  String get jumpToLatest => 'Pāriet uz jaunāko';

  @override
  String get justNow => 'tikai tagad';

  @override
  String get keepNeoagentRunning => 'Vai turpināt darboties NeoAgent?';

  @override
  String get keepRunning => 'Turpini skriet';

  @override
  String get keepTaskRunning => 'Turpiniet darboties';

  @override
  String get saveForNextTime => 'Saglabāt nākamajai reizei';

  @override
  String get resumeTask => 'Atsākt uzdevumu';

  @override
  String get keepTheVaultAvailable => 'Saglabājiet glabātuvi pieejamu';

  @override
  String get keepThisPanelOpenUntilThe =>
      'Turiet šo paneli atvērtu, līdz platforma apstiprina savienojumu.';

  @override
  String get keepThisSessionSComputerVisible =>
      'Saglabājiet šīs sesijas datoru redzamu';

  @override
  String get keepTrackOfYourAiUsage =>
      'Sekojiet savam AI lietojumam. Ierobežojumi tiek piemēroti, lai nodrošinātu godīgu izmantošanu visā platformā.';

  @override
  String get keepUsingYourAppsNormallyNeoagent =>
      'Turpiniet lietot savas lietotnes kā parasti. NeoAgent darbojas tajā pašā ekrānā un jautā ikreiz, kad tai nepieciešama jauna piekļuve.\n\n';

  @override
  String get keepingThisDeviceConnected => 'Notiek šīs ierīces pievienošana';

  @override
  String get key => 'Atslēga';

  @override
  String get keyIsRequired => 'Nepieciešama atslēga.';

  @override
  String get keyValuePairsThatPersistAcross =>
      'Atslēgas vērtību pāri, kas saglabājas sarunās.';

  @override
  String get knowledgeGraph => 'Zināšanu grafiks';

  @override
  String get knowledgeView => 'Zināšanu skats';

  @override
  String get labelOnlyYouSeeIt => 'Etiķete (to redzat tikai jūs)';

  @override
  String get labelsOptional => 'Etiķetes (pēc izvēles)';

  @override
  String get last24Hours => 'Pēdējās 24 stundas';

  @override
  String get last7Days => 'Pēdējās 7 dienas';

  @override
  String last7DaysArg1TokensIn(Object? arg1, Object? arg2) {
    return 'Pēdējās 7 dienas: darbojas $arg1 marķieri $arg2';
  }

  @override
  String lastArg1(Object? arg1) {
    return 'Pēdējais $arg1';
  }

  @override
  String lastArg12(Object? arg1) {
    return 'Pēdējais: $arg1';
  }

  @override
  String lastNonEmptySyncArg1(Object? arg1) {
    return 'Pēdējā sinhronizācija, kas nav tukša · $arg1';
  }

  @override
  String lastRunArg1(Object? arg1) {
    return 'Pēdējais skrējiens: $arg1';
  }

  @override
  String lastSeenArg1(Object? arg1) {
    return 'Pēdējo reizi redzēts $arg1';
  }

  @override
  String lastSignInArg1(Object? arg1) {
    return 'Pēdējā pierakstīšanās $arg1';
  }

  @override
  String get lastSyncSummary => 'Pēdējās sinhronizācijas kopsavilkums';

  @override
  String lastUsedArg1(Object? arg1) {
    return 'Pēdējoreiz lietots: $arg1';
  }

  @override
  String lastWindowEndedArg1(Object? arg1) {
    return 'Pēdējais logs beidzās $arg1';
  }

  @override
  String get laterStartSwitchedOffToo => 'vēlāk arī starts izslēgts.';

  @override
  String latestRunArg1(Object? arg1) {
    return 'Pēdējais skrējiens · $arg1';
  }

  @override
  String get launchingDesktopAppsIsNotSupported =>
      'Darbvirsmas lietotņu palaišana šajā platformā netiek atbalstīta.';

  @override
  String get learnRoomNorms => 'Uzziniet telpu normas';

  @override
  String get leave => 'Aiziet';

  @override
  String get leaveARedirectUriBlankTo =>
      'Atstājiet novirzīšanas URI tukšu, lai izmantotu <publisko URL>/api/';

  @override
  String leaveArg1STeam(Object? arg1) {
    return 'Vai pamest $arg1 komandu?';
  }

  @override
  String get leaveAsTheDefaultUnlessYou =>
      'Atstājiet kā noklusējumu, ja vien neesat pielāgojis BlueBubbles.';

  @override
  String get leaveTheTokenEmptyToKeep =>
      'Atstājiet marķieri tukšu, lai saglabātu pašlaik saglabāto marķieri.';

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
    return 'Ļaujiet $arg1 mani pārvaldīt';
  }

  @override
  String letEveryoneInThisGroupTalk(Object? arg1) {
    return 'Ļaujiet ikvienam šajā grupā runāt ar $arg1.';
  }

  @override
  String get letItWorkWhileYouDon => 'Ļaujiet tai\ndarboties, kamēr ne.';

  @override
  String get letNeoagentClickTypeAndMove =>
      'Ļaujiet NeoAgent noklikšķināt, rakstīt un pārvietoties savās lietotnēs.';

  @override
  String get letNeoagentUnderstandWhatIsVisible =>
      'Ļaujiet NeoAgent saprast, kas ir redzams jūsu ekrānā.';

  @override
  String get letSomeoneYouWorkWithDecide =>
      'Ļaujiet kādam, ar kuru strādājat, izlemt, kādus rīkus drīkst izmantot jūsu aģents ';

  @override
  String letThisPersonSendArg1A(Object? arg1) {
    return 'Ļaujiet šai personai nosūtīt $arg1 individuālu ziņojumu.';
  }

  @override
  String letThisPersonTalkToArg1(Object? arg1) {
    return 'Ļaujiet šai personai runāt ar $arg1 šeit, bet ne privātās tērzēšanas sarunās vai citās grupās.';
  }

  @override
  String letThisPersonTalkToArg12(Object? arg1) {
    return 'Ļaujiet šai personai runāt ar $arg1 privātās tērzētavās un jebkurā grupā, ko tā koplieto.';
  }

  @override
  String levelArg1Arg2Arg3(Object? arg1, Object? arg2, Object? arg3) {
    return 'Līmenis $arg1/$arg2$arg3';
  }

  @override
  String get limit20 => 'LIMIT 20';

  @override
  String get limit50 => 'LIMIT 50';

  @override
  String linkArg1(Object? arg1) {
    return 'Saite $arg1';
  }

  @override
  String get linkCopied => 'Saite nokopēta';

  @override
  String get linkExpiresAfter => 'Saite beidzas pēc';

  @override
  String get linkLifetimeHours => 'Saites kalpošanas laiks (stundas)';

  @override
  String get linkLifetimeMustBeFrom1 =>
      'Saites kalpošanas laikam ir jābūt no 1 līdz 8760 stundām.';

  @override
  String linkValidUntilArg1(Object? arg1) {
    return 'Saite derīga līdz $arg1.';
  }

  @override
  String get linkedSignInProviders => 'Saistītie pierakstīšanās nodrošinātāji';

  @override
  String get linuxApp => 'Linux lietotne';

  @override
  String listedArg1(Object? arg1) {
    return 'Sarakstā iekļauts $arg1/';
  }

  @override
  String get listening => 'Klausīšanās';

  @override
  String get liveExecutionHistoryToolStepsAnd =>
      'Tiešsaistes izpildes vēsture, rīku darbības un atbildes.';

  @override
  String get liveModel => 'Dzīvais modelis';

  @override
  String get liveModelProvider => 'Tiešraides modeļu nodrošinātājs';

  @override
  String get liveRun => 'Tiešraides skrējiens';

  @override
  String get liveVoice => 'Dzīvā balss';

  @override
  String get liveVoiceConnectionIsNotAvailable =>
      'Tiešraides balss savienojums nav pieejams.';

  @override
  String get liveVoiceConnectionWasClosed =>
      'Tiešraides balss savienojums tika aizvērts.';

  @override
  String get liveVoiceDefaults => 'Tiešās balss noklusējuma iestatījumi';

  @override
  String get liveVoiceFailed => 'Tiešraides balss neizdevās.';

  @override
  String get llmMemoryExportResponse => 'LLM atmiņas eksporta atbilde';

  @override
  String get loadFailed => 'ielāde neizdevās';

  @override
  String get loadingExecutionDetails =>
      'Notiek izpildes informācijas ielāde...';

  @override
  String get loadingNeoagent => 'Notiek NeoAgent ielāde';

  @override
  String get loadingRunFlow => 'Notiek darbības plūsmas ielāde…';

  @override
  String get localAndPrivateNetworkUrlsAre =>
      'Vietējie un privātā tīkla URL tiek atbalstīti, ja NeoAgent serveris var tos sasniegt. Audio nekad netiek pakļauts NeoAgent iedarbībai.';

  @override
  String get localApp => 'vietējā lietotne';

  @override
  String get localBackendInstallationIsNotAvailable =>
      'Vietējā aizmugursistēmas instalēšana šajā platformā nav pieejama.';

  @override
  String get localBaseImagePath => 'Vietējā pamata attēla ceļš';

  @override
  String get localComputerControlIsAvailableIn =>
      'Vietējā datora vadība ir pieejama darbvirsmas lietotnē NeoAgent operētājsistēmās macOS, Windows un Linux.';

  @override
  String get localComputerControlIsNotAvailable =>
      'Vietējā datora vadība šeit nav pieejama.';

  @override
  String get localModelsUrl => 'vietējo modeļu url';

  @override
  String get localNeoagentDiscoveryIsTemporarilyUnavailable =>
      'Vietējā NeoAgent atklāšana īslaicīgi nav pieejama.';

  @override
  String get localPreferencesForTheNeoagentApplication =>
      'Vietējās preferences lietojumprogrammai NeoAgent. Datorvadība vienmēr darbojas caur vienoto mākoņdatoru.';

  @override
  String get localSetup => 'LOKĀLĀ IESTATĪŠANA';

  @override
  String get locationCityOrPlace => 'Atrašanās vieta (pilsēta vai vieta)';

  @override
  String get locationIsRequiredForWeatherEvent =>
      'Lai aktivizētu laikapstākļu notikumus, ir nepieciešama atrašanās vieta';

  @override
  String locationserviceInitializationFailedArg1(Object? arg1) {
    return 'Vietas pakalpojuma inicializācija neizdevās: $arg1';
  }

  @override
  String get logCopied => 'Žurnāls nokopēts';

  @override
  String get loginPassword => 'Pieteikšanās parole';

  @override
  String get logout => 'Atteikties';

  @override
  String get logs => 'Baļķi';

  @override
  String get logsCopied => 'Žurnāli nokopēti.';

  @override
  String get logsOnThisComputer => 'Reģistrējas šajā datorā';

  @override
  String get longLivedAccessToken => 'Ilgmūžīgs piekļuves marķieris';

  @override
  String get longTermRecallStructuredFactsAnd =>
      'Ilgtermiņa atsaukšana, strukturēti fakti un zināšanu grafiks.';

  @override
  String get lookedAtTheScreen => 'Paskatījās uz ekrānu';

  @override
  String get lookingOnThisComputerAndYour =>
      'Notiek šī datora un vietējā tīkla skatīšanās...';

  @override
  String get looksAheadAtTomorrowSMeetings =>
      'Skatās uz rītdienas sanāksmēm, tāpēc nekas jūs nepārsteidz.';

  @override
  String get loopExecution => 'Cilpas izpilde';

  @override
  String get loopPaused => 'Cilpa apturēta';

  @override
  String get macOsX => 'mac os x';

  @override
  String get macosAccessibilityIsNotGrantedTo =>
      'MacOS pieejamība netiek piešķirta NeoAgent. Atļaujiet to sadaļā Sistēmas iestatījumi › Privātums un drošība › Pieejamība.';

  @override
  String get macosApp => 'macOS lietotne';

  @override
  String get macosScreenRecordingIsNotGranted =>
      'MacOS ekrāna ierakstīšana netiek piešķirta NeoAgent. Atļaujiet to sadaļā Sistēmas iestatījumi › Privātums un drošība › Ekrāna ierakstīšana, pēc tam atkārtoti atveriet NeoAgent.';

  @override
  String get mailServersThatNeedAPassword =>
      'Pasta serveri, kuriem nepieciešama parole, atsakās sūtīt līdz jaunai ';

  @override
  String get main => 'Galvenā';

  @override
  String get makeDefault => 'Padarīt noklusējumu';

  @override
  String get manage => 'Pārvaldīt';

  @override
  String get manageYourAccountEmailTwoFactor =>
      'Pārvaldiet sava konta e-pastu, divu faktoru autentifikāciju un aktīvās sesijas.';

  @override
  String get managedBy => 'Pārvalda';

  @override
  String get managerUsernameAsManagedBy =>
      '       manager.username AS managed_by,\n';

  @override
  String get managersCanHaveManagersOfTheir =>
      'Vadītājiem var būt savi vadītāji (līdz četriem līmeņiem). A ';

  @override
  String get managing => 'Pārvaldīšana';

  @override
  String get manualDestination => 'Manuālais galamērķis';

  @override
  String get manualTrigger => 'Manuālais trigeris';

  @override
  String get masterPassword => 'Galvenā parole';

  @override
  String get matchThisDevice => 'Saskaņojiet šo ierīci';

  @override
  String get matchedAgainstTitleAndBody => 'Atbilst nosaukumam un pamattekstam';

  @override
  String get matchesTheOldNeoagentMcpFlow =>
      'Atbilst vecajai NeoAgent MCP plūsmai: URL un autentifikācijas metode.';

  @override
  String get mcp => 'MCP';

  @override
  String get mcpServer => 'MCP serveris';

  @override
  String get mcpServer2 => 'MCP serveris';

  @override
  String get mcpServerUrl => 'MCP servera URL';

  @override
  String get mcpServers => 'MCP serveri';

  @override
  String get meantForSomeoneElse => 'Domāts kādam citam';

  @override
  String measuredModelCostArg1(Object? arg1) {
    return 'Izmērītā modeļa cena: $arg1';
  }

  @override
  String get memories => 'Atmiņas';

  @override
  String get memory => 'Atmiņa';

  @override
  String memoryArg1(Object? arg1) {
    return 'Atmiņa: $arg1';
  }

  @override
  String get memoryInjected => 'Atmiņa ievadīta';

  @override
  String get mentionOrReplyOnly => 'Tikai pieminēt vai atbildēt';

  @override
  String get mergedServerAndFlutterRuntimeLogs =>
      'Šai lietotnes sesijai ir apvienoti servera un Flutter izpildlaika žurnāli.';

  @override
  String get messageBodyTemplateJson => 'Ziņojuma pamatteksta veidne (JSON)';

  @override
  String get messageNeedsAccess => 'Ziņojumam ir nepieciešama piekļuve';

  @override
  String get messageTextField => 'Ziņas teksta lauks';

  @override
  String get messaging => 'Ziņapmaiņa';

  @override
  String get messagingApiPushAndWebhookEvents =>
      'Ziņojumapmaiņas API push un tīmekļa aizķeres notikumi';

  @override
  String get messagingConnectionNeedsAttention =>
      'Ziņapmaiņas savienojumam jāpievērš uzmanība';

  @override
  String get messagingConnections => 'Ziņapmaiņas savienojumi';

  @override
  String get messagingDelivery => 'Ziņapmaiņas piegāde';

  @override
  String get messagingErrorPleaseTryAgain =>
      'Ziņapmaiņas kļūda. Lūdzu, mēģiniet vēlreiz.';

  @override
  String get microphoneCaptureStoppedUnexpectedlyTryAgain =>
      'Mikrofona uztveršana negaidīti tika pārtraukta. Mēģiniet vēlreiz.';

  @override
  String microphoneErrorArg1(Object? arg1) {
    return 'Mikrofona kļūda: $arg1';
  }

  @override
  String get microphoneMutedTapToUnmute =>
      'Mikrofons izslēgts. Pieskarieties, lai ieslēgtu skaņu.';

  @override
  String get microphonePermissionIsRequiredForLive =>
      'Tiešraides balsij ir nepieciešama mikrofona atļauja.';

  @override
  String get microsoft365 => 'Microsoft 365';

  @override
  String get microsoftTeams => 'Microsoft Teams';

  @override
  String minimumContributionValueArg1(Object? arg1) {
    return 'Minimālā iemaksas vērtība: $arg1';
  }

  @override
  String mobileSetupFailedArg1(Object? arg1) {
    return 'Mobilā iestatīšana neizdevās.\n\n$arg1';
  }

  @override
  String mobileSetupFailedBecauseJavaIs(Object? arg1) {
    return 'Mobilā iestatīšana neizdevās, jo Java nav pieejama ierīcē, kurā darbojas NeoAgent.\n\n$arg1';
  }

  @override
  String get mobileSetupFailedBecauseJavaIs2 =>
      'Mobilā iestatīšana neizdevās, jo Java nav pieejama ierīcē, kurā darbojas NeoAgent. Instalējiet JDK un mēģiniet vēlreiz.';

  @override
  String get mobileSetupFailedCheckThatAndroid =>
      'Mobilā iestatīšana neizdevās. Pārbaudiet, vai Android rīki ir instalēti pareizi, un mēģiniet vēlreiz.';

  @override
  String modeArg1(Object? arg1) {
    return 'režīms: $arg1';
  }

  @override
  String get modeLocksWhileARunIs =>
      'Režīms tiek bloķēts, kamēr ir aktīvs skrējiens.';

  @override
  String get model => 'Modelis';

  @override
  String modelArg1(Object? arg1) {
    return 'Modelis: $arg1';
  }

  @override
  String get modelAvailability => 'Modeļa pieejamība';

  @override
  String get autoEnableNewModels => 'Automātiski iespējot jaunos modeļus';

  @override
  String get autoEnableNewModelsHint =>
      'Ja izslēgts, modeļi, ko nodrošinātājs pievieno vēlāk, paliek atspējoti, līdz tos iespējosiet.';

  @override
  String get modelAvailabilitySaved => 'Modeļa pieejamība saglabāta.';

  @override
  String get modelForThisSession => 'Šīs sesijas modelis';

  @override
  String get modelOverride => 'Modeļa ignorēšana';

  @override
  String get modelPending => 'Modelis gaida';

  @override
  String get modelTurn => 'Modeļa pagrieziens';

  @override
  String get modelTurnCompleted => 'Modeļa pagrieziens pabeigts';

  @override
  String get modelTurnStarted => 'Sākās modeļu pagrieziens';

  @override
  String get modelVisibilityHideShowList =>
      'modeļa redzamība slēpt rādīt sarakstu';

  @override
  String get models => 'Modeļi';

  @override
  String get modelsBehaviorVoiceAndWorkspace =>
      'Modeļi, uzvedība, balss un darbvieta';

  @override
  String get modelsBrowserVoiceDiagnostics =>
      'Modeļi, pārlūkprogramma, balss, diagnostika...';

  @override
  String get modelsRouting => 'Modeļi un maršrutēšana';

  @override
  String get monthly => 'Ikmēneša';

  @override
  String get moreActions => 'Vairāk darbību';

  @override
  String get morningBriefing => 'Rīta instruktāža';

  @override
  String get mostUsedAgents => 'Visbiežāk izmantotie aģenti';

  @override
  String mostUsedModelsInTheLast(Object? arg1) {
    return 'Visbiežāk izmantotie modeļi pēdējā $arg1.';
  }

  @override
  String get mouseKeyboard => 'Pele un tastatūra';

  @override
  String get mousemoveIsNotSupportedOnThis =>
      'MouseMove šajā platformā netiek atbalstīts.';

  @override
  String get mustBeReachableOnThePublic =>
      'Jābūt sasniedzamam publiskajā internetā — vietējā un ';

  @override
  String get n24Hours => '24 stundas';

  @override
  String get n2faOrRecoveryCode => '2FA vai atkopšanas kods';

  @override
  String get n2faRequiresSessionSecretToBe =>
      '2FA šajā NeoAgent izvietošanā ir jākonfigurē SESSION_SECRET.';

  @override
  String get n30Days => '30 dienas';

  @override
  String get n365Days => '365 dienas';

  @override
  String get n4HourLimitTokens => '4 stundu ierobežojums (žetoni)';

  @override
  String get n4HourUsage => '4 stundu lietošana';

  @override
  String n4hLimitArg1(Object? arg1) {
    return '4h ierobežojums $arg1';
  }

  @override
  String get n7DayUsage => '7 dienu lietošana';

  @override
  String get n7Days => '7 dienas';

  @override
  String get n90Days => '90 dienas';

  @override
  String get name => 'Vārds';

  @override
  String get nameNewSkillDescriptionDescribeWhat =>
      '---\nnosaukums: Jauna prasme\napraksts: Aprakstiet, ko šī prasme dara\n---\nUzrakstiet šīs prasmes norādījumus šeit.\n';

  @override
  String get nameOfWhoeverMadeIt => 'tā autora vārds.';

  @override
  String get nameOptional => 'Vārds (neobligāti)';

  @override
  String get nativeAndWebhookChannels => 'Vietējie un tīmekļa aizķeres kanāli';

  @override
  String get naturalBubbles => 'Dabīgie burbuļi';

  @override
  String get nearbyNeoagentServers => 'Netālu atrodas NeoAgent serveri';

  @override
  String get needANewAccountRegister =>
      'Nepieciešams jauns konts? Reģistrēties';

  @override
  String get needAnIdea => 'Nepieciešama ideja?';

  @override
  String needToReplyArg1ToSpeak(Object? arg1) {
    return 'Nepieciešams atbildēt · $arg1%, lai runātu';
  }

  @override
  String get needsAttention => 'Nepieciešama uzmanība';

  @override
  String get needsInput => 'Nepieciešama ievade';

  @override
  String get neoagentApp => 'NeoAgent lietotne';

  @override
  String neoagentArg1(Object? arg1) {
    return 'NeoAgent, $arg1';
  }

  @override
  String get neoagentAssistant => 'NeoAgent palīgs';

  @override
  String get neoagentCouldNotCheckTheAvailable =>
      'NeoAgent nevarēja pārbaudīt pieejamo aizmugursistēmas izpildlaiku.';

  @override
  String get neoagentCouldNotFinishTheLocal =>
      'NeoAgent nevarēja pabeigt vietējo iestatīšanu.';

  @override
  String neoagentCouldNotFinishTheLocal2(Object? arg1) {
    return 'NeoAgent nevarēja pabeigt vietējo iestatīšanu. $arg1';
  }

  @override
  String get neoagentDebugInfo => 'NeoAgent atkļūdošanas informācija';

  @override
  String get neoagentDesktopInstaller => 'NeoAgent Desktop Installer';

  @override
  String get neoagentIsInstalledAndRunning =>
      'NeoAgent ir instalēts un darbojas.';

  @override
  String get neoagentIsNotInstalledOnThis =>
      'NeoAgent šajā datorā nav instalēts.';

  @override
  String get neoagentIsReady => 'NeoAgent ir gatavs';

  @override
  String get neoagentIsStillWorkingOnA =>
      'NeoAgent joprojām strādā pie uzdevuma. Pabeidziet zvanu un saņemiet rezultātu tērzēšanā vai arī atceliet uzdevumu.';

  @override
  String get neoagentIsTurningYourDemonstrationInto =>
      'NeoAgent pārvērš jūsu demonstrāciju par pielāgojamu darbplūsmu.';

  @override
  String get neoagentIsWaitingWhileYouUse =>
      'NeoAgent gaida, kamēr izmantojat darbvirsmu.';

  @override
  String get neoagentIsWorking => 'NeoAgent strādā';

  @override
  String get neoagentLinuxComputer => 'NeoAgent Linux dators';

  @override
  String get neoagentNeedsADecision => 'NEOAGENT NEPIECIEŠAMS LĒMUMS';

  @override
  String get neoagentNoReplyExampleCom => 'NeoAgent <no-reply@example.com>';

  @override
  String get neoagentRuntimeDownloadsRequireASecure =>
      'NeoAgent izpildlaika lejupielādēm ir nepieciešama droša adrese.';

  @override
  String get neoagentServerAddress => 'NeoAgent servera adrese';

  @override
  String get neoagentServiceEmailIsNotReady =>
      'NeoAgent pakalpojuma e-pasts nav gatavs. Lūdziet servera operatoram pārbaudīt e-pasta vides iestatījumus.';

  @override
  String get neoagentSetupCouldNotFinish =>
      'NeoAgent iestatīšanu nevarēja pabeigt.';

  @override
  String get neoagentUser => 'NeoAgent lietotājs';

  @override
  String get neoagentUsesThisComputerAutomaticallyAnd =>
      'NeoAgent izmanto šo datoru automātiski un jautā, pirms tas izmanto jūsu ekrānu, peli, tastatūru, failus vai komandrindu.';

  @override
  String get neoagentUsesYourApproximateBackgroundLocation =>
      'NeoAgent izmanto jūsu aptuveno atrašanās vietu fonā, lai aktivizētu atgādinājumus par ģeožogu (piemēram, \"Atgādināt man nopirkt pienu, kad eju garām lielveikalam\").\n\n';

  @override
  String get neoagentWorkspace => 'NeoAgent darbvieta';

  @override
  String neodiagArg1Arg2(Object? arg1, Object? arg2) {
    return '[NeoDiag][$arg1] $arg2';
  }

  @override
  String neodiagArg1StackArg2(Object? arg1, Object? arg2) {
    return '[NeoDiag][$arg1][steck] $arg2';
  }

  @override
  String get neorecallBackendUrl => 'NeoRecall aizmugursistēmas URL';

  @override
  String get neorecallBackendUrlIsRequired =>
      'Nepieciešams NeoRecall aizmugursistēmas URL.';

  @override
  String get neorecallSetup => 'NeoRecall iestatīšana';

  @override
  String get networkRequestFailed => 'tīkla pieprasījums neizdevās';

  @override
  String get networkWriteRequests => 'Tīkla rakstīšanas pieprasījumi';

  @override
  String get neverCountsAgainstTheSharedUsage =>
      'nekad netiek ieskaitīts koplietošanas limitos.';

  @override
  String get newAccountsConfirmTheirEmailAddress =>
      'Jaunie konti pirms pierakstīšanās apstiprina savu e-pasta adresi.';

  @override
  String get newAccountsPerDay => 'Jauni konti dienā';

  @override
  String get newChat => 'Jauna tērzēšana';

  @override
  String newGroupsStayQuietUnlessSomeone(Object? arg1) {
    return 'Jaunās grupas paliek klusas, ja vien kāds neatzīmē $arg1, līdz tās ieslēdzat.';
  }

  @override
  String get newLink => 'Jauna saite';

  @override
  String get newPasswordsDoNotMatch => 'Jaunās paroles nesakrīt.';

  @override
  String get newRecoveryCodes => 'Jauni atkopšanas kodi';

  @override
  String get newSession => 'Jauna sesija';

  @override
  String get newSessionN => 'Jauna sesija (⌘N)';

  @override
  String get newSessionWithSameSetup => 'Jauna sesija ar tādu pašu iestatījumu';

  @override
  String get newSkill => 'Jauna prasme';

  @override
  String get newSkill2 => 'Jauna prasme';

  @override
  String get newThisWeek => 'Jaunums šonedēļ';

  @override
  String get newsDigest => 'Ziņu apkopojums';

  @override
  String nextRetryArg1(Object? arg1) {
    return 'Nākamais mēģinājums: $arg1';
  }

  @override
  String get nextcloudLoginFlow => 'Nextcloud pieteikšanās plūsma';

  @override
  String get nextcloudSetup => 'Nextcloud iestatīšana';

  @override
  String get nextcloudTalk => 'Nextcloud Talk';

  @override
  String get nextcloudUrl => 'Nextcloud URL';

  @override
  String get nextcloudUrlIsRequired => 'Nepieciešams Nextcloud URL.';

  @override
  String get nickname => 'Segvārds';

  @override
  String get noAccountsConnectedYet => 'Vēl nav pievienots neviens konts.';

  @override
  String get noAccountsFound => 'Nav atrasts neviens konts.';

  @override
  String get noActiveSessionsFound => 'Nav atrasta neviena aktīva sesija.';

  @override
  String get noAgentsYet => 'Vēl nav aģentu';

  @override
  String get noAiProviderIsConfiguredSo =>
      'Nav konfigurēts neviens AI nodrošinātājs, tāpēc tērzējiet un sūtiet ziņojumus ';

  @override
  String get noArguments => '(nav argumentu)';

  @override
  String get noAuth => 'Nav autorizācijas';

  @override
  String get noBindingsYet => 'Vēl nav saišu.';

  @override
  String get noChangesYet => 'Izmaiņu vēl nav';

  @override
  String get noChannelsFound => 'Nav atrasts neviens kanāls';

  @override
  String get noCloudComputerSlotIsFree =>
      'Pašlaik nav brīva neviena mākoņdatora slota. Pēc brīža mēģiniet vēlreiz.';

  @override
  String get noCoreMemoryEntriesYet => 'Vēl nav pamata atmiņas ierakstu.';

  @override
  String get noDescription => 'Nav apraksta';

  @override
  String get noDesktopDisplaysAreCurrentlyAvailable =>
      'Pašlaik nav pieejams neviens darbvirsmas displejs.';

  @override
  String get noDetailAvailable => 'Sīkāka informācija nav pieejama';

  @override
  String get noDetailedSyncSummaryYet =>
      'Pagaidām nav detalizēta sinhronizācijas kopsavilkuma.';

  @override
  String get noDetailsCaptured => 'Nav tvertas detaļas.';

  @override
  String get noEmailLinked => 'E-pasts nav saistīts';

  @override
  String get noExternalSignInProvidersLinked =>
      'Nav piesaistīti ārējie pierakstīšanās nodrošinātāji.';

  @override
  String get noGroupMessagesYet => 'Vēl nav nevienas grupas ziņas';

  @override
  String get noGroupSpecificPeopleAddedYet =>
      'Vēl nav pievienota neviena grupai noteikta persona.';

  @override
  String get noGroupsAddedYet => 'Vēl nav pievienota neviena grupa.';

  @override
  String noGroupsFoundYetAfterArg1(Object? arg1) {
    return 'Vēl nav atrasta neviena grupa. Kad $arg1 redz grupas ziņojumu, izmantojiet Atrast nesenās tērzēšanas sarunas, un tās tiks parādītas šeit.';
  }

  @override
  String noGroupsFoundYetAfterArg12(Object? arg1) {
    return 'Vēl nav atrasta neviena grupa. Kad $arg1 redz grupas ziņojumu, izmantojiet Atrast nesenās tērzēšanas sarunas.';
  }

  @override
  String get noHealthDataPayloadReturned =>
      'Nav atgriezta veselības datu slodze.';

  @override
  String get noHealthSamplesStoredYet =>
      'Vēl nav saglabāts neviens veselības paraugs.';

  @override
  String get noHttpClientImplementationForThis =>
      'Nav HTTP klienta ieviešanas šai platformai.';

  @override
  String get noInputOrOutputWasRecorded =>
      'Šajā darbībā netika reģistrēta neviena ievade vai izvade.';

  @override
  String get noIntegrationsMatchThisSearch =>
      'Šim meklējumam neatbilst neviena integrācija.';

  @override
  String get noLimit => 'Nav ierobežojumu';

  @override
  String get noLocalPasswordIsSetYet =>
      'Vēl nav iestatīta vietējā parole. Izveidojiet to, lai iespējotu pierakstīšanos ar lietotājvārdu/paroli.';

  @override
  String get noLogEntries => 'Nav žurnāla ierakstu.';

  @override
  String get noMatchingSettings => 'Nav atbilstošu iestatījumu';

  @override
  String get noMcpServersMatchThisSearch =>
      'Šim meklējumam neatbilst neviens MCP serveris.';

  @override
  String get noMemoryEntriesFound => 'Atmiņas ieraksti nav atrasti.';

  @override
  String get noMemorySync => 'Nav atmiņas sinhronizācijas';

  @override
  String get importPastEmailsIntoMemoryHint =>
      'Vienreiz izlasa pēdējo 12 mēnešu svarīgos un nosūtītos e-pastus, lai aģents zinātu jūsu kontaktus un projektus.';

  @override
  String get emailMemory => 'E-pasta atmiņa';

  @override
  String get importNow => 'Importēt tagad';

  @override
  String get importOnConnect =>
      'Pievienojot kontu, importēt iepriekšējos e-pastus';

  @override
  String get sweepStarting => 'Sagatavo…';

  @override
  String sweepReadingProgress(int done, int total) {
    return 'Lasa e-pastus · $done no $total';
  }

  @override
  String sweepReadingFound(int count) {
    return 'Lasa e-pastus · atrasti $count';
  }

  @override
  String sweepLearningProgress(int done, int total) {
    return 'Mācās no e-pastiem · $done no $total';
  }

  @override
  String sweepLastImport(int emails, int memories) {
    return 'Pēdējais imports: $emails e-pasti · $memories jaunas atmiņas';
  }

  @override
  String get sweepNothingNew => 'Nav jaunu e-pastu importēšanai';

  @override
  String sweepFailed(String error) {
    return 'Importēšana neizdevās: $error';
  }

  @override
  String noModelMatchesArg1(Object? arg1) {
    return 'Neviens modelis neatbilst \"$arg1\".';
  }

  @override
  String get noModelRequestWasRecordedFor =>
      'Šim braucienam netika reģistrēts neviens modeļa pieprasījums.';

  @override
  String get noModelsDiscoveredYet => 'Vēl nav atklāts neviens modelis';

  @override
  String get noModelsSelected => 'Nav atlasīts neviens modelis';

  @override
  String get noModelsYet => 'Vēl nav modeļu';

  @override
  String get noNeoagentAccountIsLinkedTo =>
      'ar šo pakalpojumu sniedzēju nav saistīts neviens neoagent konts';

  @override
  String get noNeoagentBackendRuntimeIsAvailable =>
      'Šim datoram nav pieejams neviens NeoAgent aizmugursistēmas izpildlaiks.';

  @override
  String get noNetworkConnection => 'Nav tīkla savienojuma';

  @override
  String get noNetworkConnectionConnectToKeep =>
      'Nav tīkla savienojuma. Izveidojiet savienojumu, lai turpinātu lietot NeoAgent.';

  @override
  String get noNetworkConnectionReconnectToCheck =>
      'Nav tīkla savienojuma. Atkārtoti izveidojiet savienojumu, lai pārbaudītu atjauninājumus.';

  @override
  String get noOne => 'Neviens';

  @override
  String get noOneAddedYet => 'Neviens vēl nav pievienots.';

  @override
  String get noOneCanMessage => 'Neviens nevar nosūtīt ziņojumu';

  @override
  String get noOtherNeoagentServerWasFound =>
      'Cits NeoAgent serveris netika atrasts. Varat meklēt vēlreiz vai ievadīt adresi manuāli.';

  @override
  String get noPeopleAddedYet => 'Vēl nav pievienota neviena persona.';

  @override
  String get noPlatformsMatch => 'Neviena platforma neatbilst';

  @override
  String get noProvidersAreAvailableToConfigure =>
      'Vēl nav pieejams neviens pakalpojumu sniedzējs, ko konfigurēt.';

  @override
  String get noRecentChannelActivity => 'Nav pēdējās darbības kanālā';

  @override
  String noResultsForArg1(Object? arg1) {
    return 'Nav rezultātu vaicājumam \"$arg1\"';
  }

  @override
  String get noRunsInThisRange => 'Šajā diapazonā nav skrējienu.';

  @override
  String get noRunsMatchTheseFilters =>
      'Neviens skrējiens neatbilst šiem filtriem';

  @override
  String get noRunsYet => 'Vēl nav skrējienu';

  @override
  String get noRunsYet2 => 'Vēl nav skrējienu.';

  @override
  String get noSecurityKeyWasProvided => 'Drošības atslēga netika sniegta.';

  @override
  String get noServerUrlSet => 'Nav iestatīts servera URL';

  @override
  String get noSessionMatchesThatSearch =>
      'Neviena sesija neatbilst šim meklēšanas vaicājumam.';

  @override
  String get noSessionsYet => 'Vēl nav sesiju';

  @override
  String get noSkillsMatchTheseFilters =>
      'Neviena prasme neatbilst šiem filtriem.';

  @override
  String get noStepsWereRecordedForThis =>
      'Šim skrējienam netika reģistrēts neviens solis.';

  @override
  String get noSummaryAvailable => 'Nav pieejams kopsavilkums.';

  @override
  String noToolMatchesArg1(Object? arg1) {
    return 'Neviens rīks neatbilst \"$arg1\".';
  }

  @override
  String get noUsageYet => 'Vēl nav lietots.';

  @override
  String get noVerifiedNeoagentBackendRuntimeIs =>
      'Vēl nav pieejams neviens apstiprināts NeoAgent aizmugursistēmas izpildlaiks.';

  @override
  String get nobodyCanUseItAnyMore =>
      'Neviens to vairs nevar izmantot. Cilvēki, kuri jau ir pievienojušies ';

  @override
  String get none => 'Nav';

  @override
  String get notApprovedYet => 'vēl nav apstiprināts';

  @override
  String get notAuthenticated => 'nav autentificēts';

  @override
  String get notCheckedYet => 'Vēl nav pārbaudīts';

  @override
  String get notConfigured => 'Nav konfigurēts';

  @override
  String get notConnected => 'Nav savienots';

  @override
  String get notConnected2 => 'Nav izveidots savienojums';

  @override
  String get notInstalled => 'Nav instalēts';

  @override
  String get notNeeded => 'Nav vajadzīgs';

  @override
  String get notNeededEnough => 'Nepietiekami vajadzīgs';

  @override
  String get notNow => 'Ne tagad';

  @override
  String get dontAskAgain => 'Vairs nejautāt';

  @override
  String get notNow2 => 'Ne tagad';

  @override
  String get notSet => 'Nav iestatīts';

  @override
  String get notSetUp => 'Nav iestatīts';

  @override
  String get notTheSameAsAdmin => 'Nav tas pats, kas admins';

  @override
  String get nothingFound => 'Nekas netika atrasts';

  @override
  String get nothingHereYet => 'Šeit vēl nekas nav.';

  @override
  String get nothingMatches => 'Nekas neatbilst';

  @override
  String get nothingStoredYet => 'Vēl nekas nav saglabāts.';

  @override
  String get notionSlackFigmaGithubSpotifyTrello =>
      'Notion, Slack, Figma, GitHub, Spotify, Trello';

  @override
  String get nvidiaNim => 'NVIDIA NIM';

  @override
  String get oauthClientId => 'OAuth klienta ID';

  @override
  String get oauthClientIdSecretRedirectApi =>
      'oauth klienta ID slepenā novirzīšanas api atslēga';

  @override
  String get oauthClientIdSecretRedirectGmail =>
      'oauth klienta ID slepenais novirzīšanas Gmail kalendāra disks';

  @override
  String get oauthLaunchIsNotSupportedOn =>
      'OAuth palaišana šajā platformā netiek atbalstīta.';

  @override
  String get oauthOutlookTenantClientIdSecret =>
      'oauth outlook nomnieka klienta ID noslēpums';

  @override
  String get oauthToken => 'OAuth pilnvara';

  @override
  String get oauthWithPkce => 'OAuth ar PKCE';

  @override
  String ofArg1(Object? arg1) {
    return 'no $arg1';
  }

  @override
  String get ofItsOwnItIsNever =>
      'savējo. Pēc saglabāšanas tas vairs netiek rādīts.';

  @override
  String get off => 'Izslēgts';

  @override
  String get on => 'Ieslēgts';

  @override
  String get onASignedInAndroidDevice =>
      'Tālrunī, kurā esat pierakstījies, atveriet Iestatījumi › Pierakstīšanās un drošība, pieskarieties Skenēt pieteikšanās QR un apstipriniet pierakstīšanos.';

  @override
  String get onByDefaultForNewGroups =>
      'Ieslēgts pēc noklusējuma jaunām grupām';

  @override
  String get onDemand => 'Pēc pieprasījuma';

  @override
  String onForArg1OfArg2Groups(Object? arg1, Object? arg2) {
    return 'Ieslēgts $arg1 no $arg2 grupām';
  }

  @override
  String get onTheyCanJoinAgainOnly =>
      'ieslēgts. Viņi var atkal pievienoties, tikai izmantojot jaunu uzaicinājuma saiti.';

  @override
  String get onYourOwnTheDefault => 'Viens pats (noklusējums)';

  @override
  String get once => 'Vienreiz';

  @override
  String get oneIsSavedOtherChangesIn =>
      'viens ir izglābts. Tiek saglabātas arī citas izmaiņas šajā veidlapā.';

  @override
  String get oneOrMoreAccountsExpiredReconnect =>
      'Vienam vai vairākiem kontiem ir beidzies derīguma termiņš. Atkārtoti pievienojiet ietekmēto kontu, lai atjaunotu piekļuvi rīkam.';

  @override
  String get oneRuntimeControlsPersonaGroupTurn =>
      'Viens izpildlaiks kontrolē personu, grupu gājienu uzņemšanu, telpas atmiņu, normas, prāta teoriju un piegādi.';

  @override
  String get oneTimeRun => 'Vienreizējs skrējiens';

  @override
  String get onlyApkOrApksFilesCan =>
      'Var instalēt tikai .apk vai .apks failus.';

  @override
  String get onlyInThisGroup => 'Tikai šajā grupā';

  @override
  String get onlyNeededIfTheServiceAsks =>
      'Nepieciešams tikai tad, ja pakalpojums pieprasa papildu HTTP galvenes.';

  @override
  String get onlyNeededIfYouWantTo =>
      'Nepieciešams tikai tad, ja vēlaties pārveidot izejošo lietderīgo slodzi.';

  @override
  String get onlyTheyCanChangeIt => 'Tikai viņi to var mainīt.';

  @override
  String get open => 'Atvērt';

  @override
  String get openAccountSettingsOnASigned =>
      'Tālrunī, kurā esat pierakstījies, atveriet Iestatījumi › Pierakstīšanās un drošība, pieskarieties Skenēt pieteikšanās QR, noskenējiet šo kodu un apstipriniet pierakstīšanos.';

  @override
  String get openComputer => 'Atveriet datoru';

  @override
  String get openDashboard => 'Atveriet informācijas paneli';

  @override
  String get openFolder => 'Atvērt mapi…';

  @override
  String get openInWorkbench => 'Atvērts darbagaldā';

  @override
  String openNeoagentAndReconnectArg1To(Object? arg1) {
    return 'Atveriet NeoAgent un atkārtoti pievienojiet $arg1, lai atjaunotu ziņojumapmaiņu.';
  }

  @override
  String get openTimeSettings => 'Atvērt laika iestatījumus';

  @override
  String get openToAnyone => 'Atvērts ikvienam';

  @override
  String get openTrello => 'Atveriet Trello';

  @override
  String get openVoiceAssistant => 'Atveriet balss palīgu';

  @override
  String get openWiFiSettings => 'Atveriet Wi-Fi iestatījumus';

  @override
  String get openWithTheDefaultApp => 'Atveriet ar noklusējuma lietotni';

  @override
  String get openaiCodex => 'OpenAI kodekss';

  @override
  String get openaiCompatible => 'openai saderīgs';

  @override
  String get openaiCompatibleEndpointYourOwnServer =>
      'Ar OpenAI saderīgs galapunkts (jūsu serveris vai cits ';

  @override
  String openedArg1(Object? arg1) {
    return 'Atvērts $arg1';
  }

  @override
  String get openingDesktopUrlsIsNotSupported =>
      'Darbvirsmas vietrāžu URL atvēršana šajā platformā netiek atbalstīta.';

  @override
  String get openingYourSavedDesktop => 'Saglabātās darbvirsmas atvēršana.';

  @override
  String get openingYourSavedDesktopNormalStarts =>
      'Saglabātās darbvirsmas atvēršana. Parasta iedarbināšana aizņem mazāk nekā 10 sekundes.';

  @override
  String get optionalExtraSecretIfYouProtect =>
      'Izvēles papildu noslēpums, ja aizsargājat ienākošo tīmekļa aizķeri.';

  @override
  String get optionalOverrideIfTheWebhookUrl =>
      'Neobligāta ignorēšana, ja nepietiek ar tīmekļa aizķeres URL.';

  @override
  String get optionalSecretToVerifyIncomingChat =>
      'Izvēles noslēpums, lai pārbaudītu ienākošos tērzēšanas notikumus.';

  @override
  String get optionalSecretToVerifyIncomingEvents =>
      'Izvēles noslēpums, lai pārbaudītu ienākošos notikumus.';

  @override
  String get optionalSecretToVerifyIncomingImessage =>
      'Izvēles noslēpums, lai pārbaudītu ienākošos iMessage notikumus.';

  @override
  String get optionalSecretToVerifyIncomingLine =>
      'Izvēles noslēpums, lai pārbaudītu ienākošos LINE notikumus.';

  @override
  String get optionalSecretToVerifyIncomingMattermost =>
      'Izvēles noslēpums, lai pārbaudītu ienākošos Mattermost notikumus.';

  @override
  String get optionalSecretToVerifyIncomingTeams =>
      'Izvēles noslēpums, lai pārbaudītu ienākošos Teams notikumus.';

  @override
  String get optionalTheAgentAlreadyHasIts =>
      'Pēc izvēles. Aģentam jau ir sava personība. Viss, ko pievienojat par toni, tiek uzklāts virs tā, tāpēc jums tas nekad nav jādefinē.';

  @override
  String get optionalWhenSetItIsUsed =>
      'Pēc izvēles. Kad tas ir iestatīts, tas tiek izmantots URL vietā.';

  @override
  String get orAnswerInYourOwnWords => 'Vai arī atbildiet saviem vārdiem';

  @override
  String get orBuildYourOwnTask => 'Vai arī izveidojiet savu rutīnu';

  @override
  String get orContinueWith => 'vai turpināt ar';

  @override
  String get orFiles => 'vai faili.';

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
  String get originNotAllowed => 'izcelsme nav atļauta';

  @override
  String get outgoingMessage => 'Izejošā ziņa';

  @override
  String get outgoingWebhookUrl => 'Izejošais tīmekļa aizķeres URL';

  @override
  String get outlookEmailReceived => 'Saņemts Outlook e-pasts';

  @override
  String get overwriteBehaviorNotesFromTheImport =>
      'Pārrakstīt uzvedības piezīmes no importēšanas.';

  @override
  String get ownModel => 'savs modelis';

  @override
  String get packageName => 'Pakas nosaukums';

  @override
  String get pairWithQrCode => 'Savienojiet pārī ar QR kodu';

  @override
  String get password => 'Parole';

  @override
  String get password2faAndActiveSessions => 'Parole, 2FA un aktīvās sesijas';

  @override
  String get passwordCreated => 'Parole izveidota.';

  @override
  String get passwordIsTooWeak => 'parole ir pārāk vāja';

  @override
  String get passwordMin8 => 'parole vismaz 8';

  @override
  String get passwordOrApiKey => 'Parole vai API atslēga';

  @override
  String passwordStrengthArg1(Object? arg1) {
    return 'Paroles stiprums: $arg1';
  }

  @override
  String get passwordsDoNotMatch => 'Paroles nesakrīt.';

  @override
  String get pasteAKey => 'Ielīmējiet atslēgu.';

  @override
  String pasteANewKeyToReplace(Object? arg1) {
    return 'Ielīmējiet jaunu atslēgu, lai aizstātu $arg1';
  }

  @override
  String get pasteTheKey => 'Ielīmējiet atslēgu';

  @override
  String get pasteYourAccountToken => 'Ielīmējiet sava konta pilnvaru';

  @override
  String pasteYourArg1ApiKeyBelow(Object? arg1) {
    return 'Tālāk ielīmējiet savu $arg1 API atslēgu. Tas ir ';
  }

  @override
  String get pathMustStayInsideNeoagentWorkspace =>
      'Ceļam jāpaliek NeoAgent darbvietā.';

  @override
  String get pathMustStayInsideTheWorkspace =>
      'Ceļam jāpaliek darbvietas mapē.';

  @override
  String get pauseLiveUpdates => 'Pārtraukt tiešraides atjauninājumus';

  @override
  String get pauseTaskLoop => 'Pauzēt rutīnu cilpu';

  @override
  String get paused => 'Pauzēts';

  @override
  String peakArg1(Object? arg1) {
    return 'maksimums $arg1';
  }

  @override
  String get peopleInPrivateChats => 'Personas privātajā tērzēšanā';

  @override
  String get perAccountRateLimits => 'Likmes ierobežojumi vienam kontam';

  @override
  String get perCategoryPermissions => 'Atļaujas pa kategorijām';

  @override
  String get perToolPermissionPoliciesApprovalGates =>
      'Katra rīka atļauju politikas, apstiprināšanas vārti un procesa izolācija čaulas izpildei.';

  @override
  String permissionRequiredArg1(Object? arg1) {
    return 'Nepieciešama atļauja: $arg1';
  }

  @override
  String get permissionsNeeded => 'Nepieciešamas atļaujas';

  @override
  String get permissionsToolPermissionsNobodyElseCan =>
      'Atļaujas. Neviens cits to nevar mainīt.';

  @override
  String get personOrChat => 'Persona vai tērzēšana';

  @override
  String get personaBehaviorNotes => 'Personas uzvedības piezīmes';

  @override
  String get personalAccessTokenForTheMattermost =>
      'Personiskās piekļuves marķieris Mattermost robotam.';

  @override
  String get personalChannelsAndDirectSupportSurfaces =>
      'Personīgie kanāli un tiešā atbalsta virsmas.';

  @override
  String get personalSelfChat => 'Personīga paštērzēšana';

  @override
  String get phoneNumber => 'Tālruņa numurs';

  @override
  String get pickARunFromTheList =>
      'Izvēlieties skrējienu no saraksta, lai skatītu tā soļus.';

  @override
  String get pickARunFromTheList2 =>
      'Kreisajā pusē esošajā sarakstā izvēlieties skrējienu, lai izpētītu tā plūsmu.';

  @override
  String pickFromRecentArg1ChatsOr(Object? arg1) {
    return 'Izvēlieties kādu no nesenajām $arg1 tērzēšanas sarunām vai pievienojiet personu vai grupu pats.';
  }

  @override
  String pickHowArg1UsesThisAccount(Object? arg1) {
    return 'Izvēlieties, kā $arg1 izmanto šo kontu.';
  }

  @override
  String get pickOneToFillInThe =>
      'Izvēlieties vienu, lai aizpildītu rutīnu. Pēc tam visu var pielāgot.';

  @override
  String get picksUpWhereYouLeftOff => 'Atsāk no vietas, kur pārtraucāt';

  @override
  String get plan => 'Plāns';

  @override
  String get planning => 'Plānošana';

  @override
  String get platform => 'Platforma';

  @override
  String platformArg1Arg2(Object? arg1, Object? arg2) {
    return 'Platforma $arg1$arg2';
  }

  @override
  String get pleaseChooseASchedule => 'Lūdzu, izvēlieties grafiku.';

  @override
  String get pleaseEnterAFilename => 'Lūdzu, ievadiet faila nosaukumu.';

  @override
  String get pleaseEnterAKey => 'Lūdzu, ievadiet atslēgu.';

  @override
  String get pleaseEnterAPrompt => 'Lūdzu, ievadiet uzvedni.';

  @override
  String get pleaseEnterATaskName => 'Lūdzu, ievadiet rutīnas nosaukumu.';

  @override
  String get pleaseEnterTheMemoryContent => 'Lūdzu, ievadiet atmiņas saturu.';

  @override
  String get pleaseEnterWhenTheTaskShould =>
      'Lūdzu, ievadiet rutīnas izpildes laiku.';

  @override
  String get pleaseSelectAnAccountOrEnter =>
      'Lūdzu, atlasiet kontu vai ievadiet derīgu savienojuma ID.';

  @override
  String get pointNeoagentAtAnyOpenaiCompatible =>
      'Norādiet NeoAgent jebkurā ar OpenAI saderīgo tērzēšanas pabeigšanu ';

  @override
  String get pointTheCameraAtTheCode =>
      'Pavērsiet kameru pret kodu, kas parādīts ierīcē, kurā esat izrakstījies. Apstiprinājums paliek šajā tālrunī.';

  @override
  String get port => 'Osta';

  @override
  String get portNodeEnvPublicUrlTrust =>
      'porta node_env publiskā url uzticības starpniekservera drošu sīkfailu izvietošana';

  @override
  String get premiumAutomationWithScheduleAndIntegration =>
      'Augstākās kvalitātes automatizācija ar grafiku un integrācijas aktivizētājiem.';

  @override
  String get prepareQrCode => 'Sagatavojiet QR kodu';

  @override
  String get preparingNeoagent => 'Notiek NeoAgent sagatavošana…';

  @override
  String get preparingNeoagent2 => 'NeoAgent sagatavošana';

  @override
  String get pressAndHoldForQuickCapture =>
      'Nospiediet un turiet, lai ātri uzņemtu';

  @override
  String get pressKeysIsNotSupportedOn =>
      'taustiņu nospiešana šajā platformā netiek atbalstīta.';

  @override
  String pressedArg1(Object? arg1) {
    return 'Nospiests $arg1';
  }

  @override
  String get priceUnknown => 'Cena nav zināma';

  @override
  String get primaryDisplay => 'Primārais displejs';

  @override
  String get privateChat => 'Privātā tērzēšana';

  @override
  String get privateChats => 'Privātas tērzēšanas sarunas';

  @override
  String get privateChats2 => 'privātās tērzēšanas';

  @override
  String privateChatsArg1(Object? arg1) {
    return 'Privātās tērzēšanas sarunas: $arg1';
  }

  @override
  String privateChatsArg1GroupsArg2(Object? arg1, Object? arg2) {
    return 'Privātās tērzēšanas $arg1 · grupas $arg2';
  }

  @override
  String get privateChatsOnly => 'Tikai privātas tērzēšanas';

  @override
  String get privateNetworkAddressesArenTAllowed =>
      'privātā tīkla adreses nav atļautas.';

  @override
  String get profileEmailAndPersonalData => 'Profils, e-pasts un personas dati';

  @override
  String get promptBeforeNeoagentStaysResidentIn =>
      'Uzvedne, pirms NeoAgent paliek sistēmas teknē.';

  @override
  String promptCacheArg1CachedTokens(Object? arg1) {
    return 'Uzvednes kešatmiņa: $arg1 kešatmiņas marķieri ';
  }

  @override
  String get promptCopied => 'Uzvedne ir nokopēta.';

  @override
  String get promptOrSchedule => 'uzvedne vai grafiks.';

  @override
  String get promptToPasteIntoAnotherAi => 'Uzvedne ielīmēt citā AI';

  @override
  String get providerLinkingCouldNotBeStarted =>
      'Pakalpojumu sniedzēja saistīšanu nevarēja sākt.';

  @override
  String get providerSignInCouldNotBe =>
      'Pakalpojumu sniedzēja pierakstīšanos nevarēja sākt.';

  @override
  String get providers => 'Pakalpojumu sniedzēji';

  @override
  String get providersEachAccountCanStillPick =>
      'Pakalpojumu sniedzēji; katrs konts joprojām var izvēlēties savu modeli sadaļā Iestatījumi. ';

  @override
  String get providersIntegrationsVoiceAndOptionalCapabilities =>
      'Pakalpojumu sniedzējus, integrācijas, balss un papildu iespējas jebkurā laikā var pabeigt sadaļā Iestatījumi.';

  @override
  String get publicIssueAndPullRequestThreads =>
      'Publiski izdot un izvilkt pieprasījumu pavedieni, uz kuriem atbildēts tikai apstiprinātām personām.';

  @override
  String get publicUrl => 'Publisks URL';

  @override
  String get publicUrlAndAllowedOrigins => 'Publisks URL un atļautie avoti';

  @override
  String get publicUrlOverride => 'Publiskā URL ignorēšana';

  @override
  String get pullsTogetherTheDayAhead => 'Savelk kopā dienu uz priekšu';

  @override
  String get pushToTalk => 'Push-to-talk';

  @override
  String get qrBasedPhoneLinking => 'Tālruņa saistīšana, pamatojoties uz QR';

  @override
  String get qrLoginCompletedButNeoagentCould =>
      'QR pieteikšanās ir pabeigta, taču NeoAgent nevarēja saglabāt sesiju. Lūdzu, mēģiniet vēlreiz.';

  @override
  String get qrLoginCouldNotBeStarted => 'QR pieteikšanos nevarēja sākt.';

  @override
  String get qrLoginRequestHasExpired =>
      'qr pieteikšanās pieprasījuma termiņš ir beidzies';

  @override
  String get qrLoginRequestWasNotFound =>
      'qr pieteikšanās pieprasījums netika atrasts';

  @override
  String get qrPairing => 'QR savienošana pārī';

  @override
  String get queriesRunAnythingThatWritesIs =>
      'tiek izpildīti vaicājumi; viss, kas raksta, tiek noraidīts.';

  @override
  String get queryFilter => 'Vaicājums / filtrs';

  @override
  String queuedAsSteeringForTheCurrent(Object? arg1) {
    return 'Rindā kā stūrēšana pašreizējam braucienam: $arg1';
  }

  @override
  String get quickstart => 'Ātrā palaišana';

  @override
  String get quit => 'Iziet';

  @override
  String get rErrorRCreatedAt => '       r.error, r.created_at\n';

  @override
  String get rainStartWindAlert => 'rain_start, wind_alert';

  @override
  String get ranAScriptInThePage => 'Palaida skriptu lapā';

  @override
  String ranArg1(Object? arg1) {
    return 'Noskrēja $arg1';
  }

  @override
  String get rateLimits => 'Likmes ierobežojumi';

  @override
  String get readAnArtifact => 'Izlasi artefaktu';

  @override
  String get readAndEditFilesInsideYour =>
      'Lasiet un rediģējiet failus savā NeoAgent Workspace mapē.';

  @override
  String readArg1(Object? arg1) {
    return 'Izlasiet $arg1';
  }

  @override
  String get readError => 'Lasīšanas kļūda';

  @override
  String get readFiles => 'Lasīt failus';

  @override
  String get readOnly => 'Tikai lasāms';

  @override
  String get readTheFolderAndSummarizeThe =>
      'Izlasiet mapi un apkopojiet steku, ievades punktus un to, kā to palaist.';

  @override
  String get readThePage => 'Izlasiet lapu';

  @override
  String get readTheUiTree => 'Izlasiet lietotāja interfeisa koku';

  @override
  String get readWrite => 'Lasīt / Rakstīt';

  @override
  String get readsStepsHeartRateSleepExercise =>
      'Nolasa soļus, sirdsdarbības ātrumu, miegu, vingrinājumus un svaru.';

  @override
  String get ready => 'Gatavs';

  @override
  String get readyForFirstTimeSetup => 'Gatavs pirmajai iestatīšanai';

  @override
  String get readyToConnect => 'Gatavs savienojumam';

  @override
  String get recentChannelActivity => 'Pēdējā kanāla darbība';

  @override
  String get recentChats => 'Pēdējās tērzēšanas sarunas';

  @override
  String get recentDecisions => 'Nesenie lēmumi';

  @override
  String get recentFailedRuns => 'Pēdējās neveiksmīgās darbības';

  @override
  String get recentGroupDecisions => 'Jaunākie grupas lēmumi';

  @override
  String get recentRuns => 'Nesenie skrējieni';

  @override
  String recentRunsTakeAboutArg1(Object? arg1) {
    return 'Nesenie skrējieni aizņem apmēram $arg1, ';
  }

  @override
  String get recentServerOutputNewestFirst =>
      'Jaunākā servera izvade, jaunākie vispirms.';

  @override
  String get recentUsage4Hours => 'Nesenais lietojums (4 stundas)';

  @override
  String get recents => 'Nesen';

  @override
  String get recipientField => 'Saņēmēja lauks';

  @override
  String get reconnectOrFinishSetup =>
      'Atkārtoti pievienojiet vai pabeidziet iestatīšanu';

  @override
  String get reconnectingThisDevice =>
      'Notiek šīs ierīces atkārtota pievienošana…';

  @override
  String get recurring => 'Atkārtojas';

  @override
  String get redirectUri => 'Novirzīt URI';

  @override
  String get redoOnboarding => 'Atkārtot iestāšanos';

  @override
  String get refresh => 'Atsvaidzināt';

  @override
  String get refreshCode => 'Atsvaidzināt kodu';

  @override
  String get refreshNow => 'Atsvaidziniet tūlīt';

  @override
  String get refreshTheAndroidScreenToTry =>
      'Atsvaidziniet Android ekrānu, lai mēģinātu vēlreiz.';

  @override
  String get refuseToSendUnlessTheConnection =>
      'Atteikties sūtīt, ja vien savienojums netiek jaunināts uz TLS.';

  @override
  String registerArg1ForTheAssistantSummon(Object? arg1) {
    return 'Reģistrējiet $arg1 asistenta izsaukuma plūsmai.';
  }

  @override
  String get registrationIsClosed => 'reģistrācija ir slēgta';

  @override
  String get registrationRegisterNewAccountsAllowSignup =>
      'reģistrācija reģistrēt jaunus kontus ļauj reģistrēties';

  @override
  String get rejectInvalidTlsCertificates =>
      'Noraidīt nederīgos TLS sertifikātus';

  @override
  String get releaseChannel => 'Atbrīvošanas kanāls';

  @override
  String get releaseCommitBranchNode => 'atbrīvot commit filiāles mezglu';

  @override
  String get releaseWhenYouAreDone => 'Atlaidiet, kad esat pabeidzis.';

  @override
  String get reloadNow => 'Pārlādēt tūlīt';

  @override
  String get rememberThisChoice => 'Atcerieties šo izvēli';

  @override
  String get remove => 'Noņemt';

  @override
  String removeArg1AndItsRecordedSteps(Object? arg1) {
    return 'Vai noņemt \"$arg1\" un tā reģistrētās darbības no darbības vēstures?';
  }

  @override
  String removeArg1FromCoreMemory(Object? arg1) {
    return 'Noņemiet \"$arg1\" no galvenās atmiņas.';
  }

  @override
  String removeArg1Key(Object? arg1) {
    return 'Vai noņemt atslēgu $arg1?';
  }

  @override
  String get removeEraseGdprUser => 'noņemt dzēst gdpr lietotāju';

  @override
  String get removeSmtpPassword => 'Noņemiet SMTP paroli';

  @override
  String get removeTheSmtpPassword => 'Vai noņemt SMTP paroli?';

  @override
  String get rename => 'Pārdēvēt';

  @override
  String get renameSecurityKey => 'Pārdēvēt drošības atslēgu';

  @override
  String get renameSession => 'Pārdēvēt sesiju';

  @override
  String get repairAndRetry => 'Labojiet un mēģiniet vēlreiz';

  @override
  String get repairDesktop => 'Labot darbvirsmu';

  @override
  String get repeat => 'Atkārtojiet';

  @override
  String get repliesWhenTagged => 'Atbild, kad atzīmēts';

  @override
  String get replyToAddress => 'Atbildēt — adrese';

  @override
  String replyToArg1(Object? arg1) {
    return 'Atbildēt uz $arg1';
  }

  @override
  String get repositoryMustBeInTheFormat =>
      'Repozitorijai ir jābūt šādā formātā: īpašnieks/repo.';

  @override
  String get reproduceTheBugIDescribeFind =>
      'Reproducējiet manis aprakstīto kļūdu, atrodiet galveno cēloni un izlabojiet to ar regresijas testu.';

  @override
  String requestFailedWithHttpArg1(Object? arg1) {
    return 'pieprasījums neizdevās, izmantojot http $arg1';
  }

  @override
  String requestFailedWithHttpArg12(Object? arg1) {
    return 'Pieprasījums neizdevās, izmantojot HTTP $arg1';
  }

  @override
  String get requestPermissions => 'Pieprasīt atļaujas';

  @override
  String requestToArg1FailedBeforeThe(Object? arg1) {
    return 'Pieprasījums $arg1 neizdevās, pirms aizmugursistēma atbildēja.';
  }

  @override
  String requestedArg1(Object? arg1) {
    return 'Pieprasīts $arg1';
  }

  @override
  String get requireStarttls => 'Nepieciešams STARTTLS';

  @override
  String get requiredBehindHttpsOrATls =>
      'Nepieciešams aiz HTTPS vai TLS starpniekservera. Attiecas pēc servera ';

  @override
  String get requiredExampleBerlinDe => 'Obligāti. Piemērs: Berlīne, DE';

  @override
  String get requiredFormatOwnerRepo => 'Obligāti. Formāts: īpašnieks/repo';

  @override
  String get reserveAssistantHotkey => 'Rezerves palīga karstais taustiņš';

  @override
  String get reset => 'Atiestatīt';

  @override
  String get resetPassword => 'Atiestatīt paroli';

  @override
  String get resetView => 'Atiestatīt skatu';

  @override
  String get responsibilities => 'Pienākumi';

  @override
  String get restart => 'Restartēt';

  @override
  String get restartToFinishTheUpdate =>
      ' Restartējiet, lai pabeigtu atjaunināšanu.';

  @override
  String get restoringThePreviousNeoagentRuntime =>
      'Iepriekšējā NeoAgent izpildlaika atjaunošana';

  @override
  String get result => 'Rezultāts';

  @override
  String get resultDelivery => 'Rezultātu piegāde';

  @override
  String get resultOneClickAddsOneYou =>
      'rezultāts. Viens klikšķis pievieno vienu; jūs varat to rediģēt vēlāk.';

  @override
  String get results => 'Rezultāti';

  @override
  String get retry => 'Mēģiniet vēlreiz';

  @override
  String reusableUsedArg1(Object? arg1) {
    return 'Atkārtoti lietojams · lietots $arg1×';
  }

  @override
  String get reviewUncommittedChanges => 'Pārskatiet neizdarītās izmaiņas';

  @override
  String get revoke => 'Atsaukt';

  @override
  String revokeAdminWithNeoagentAdminRevoke(Object? arg1) {
    return 'Vispirms atsaukt administratoru ar `neoagent admin atsaukt $arg1\'';
  }

  @override
  String get revokeThisLink => 'Vai atsaukt šo saiti?';

  @override
  String roomBatchWindowArg1Ms(Object? arg1) {
    return 'Telpas paketes logs: $arg1 ms';
  }

  @override
  String get rotateToContinue => 'Pagrieziet, lai turpinātu';

  @override
  String get roundSumAByteSize1048576 =>
      '       ROUND(SUM(a.byte_size) / 1048576.0, 2) AS mb\n';

  @override
  String get rowsAddALimitOrA =>
      'rindas. Lai skatītu, pievienojiet LIMIT vai šaurāku WHERE klauzulu ';

  @override
  String get rule => 'Noteikums';

  @override
  String get run => 'Izpilde';

  @override
  String get runArbitraryCommandsOnYourMachine =>
      'Palaidiet patvaļīgas komandas savā datorā vai virtuālajā mašīnā.';

  @override
  String get runAt => 'Skrien plkst';

  @override
  String get runCompleted => 'Skrējiens pabeigts';

  @override
  String get runFailed => 'Skrējiens neizdevās';

  @override
  String get runGitDiffReviewTheUncommitted =>
      'Palaidiet git diff, pārskatiet neizdarītās izmaiņas, lai noteiktu kļūdas un stila problēmas, un apkopojiet atrasto.';

  @override
  String get runNotFound => 'Palaist nav atrasts';

  @override
  String get runNow => 'Izpildīt tagad';

  @override
  String get runOnInboundPersonalWhatsappMessages =>
      'Darbiniet ienākošos personīgos WhatsApp ziņojumus.';

  @override
  String get runQuery => 'Palaist vaicājumu';

  @override
  String get runShellCommandsOrInstallApps =>
      'Palaidiet čaulas komandas vai instalējiet lietotnes savā Android ierīcē.';

  @override
  String get runStarted => 'Skrējiens sākās';

  @override
  String get runStatus => 'Palaist statuss';

  @override
  String get runStopped => 'Skrējiens apstājās';

  @override
  String get runTerminalCommandsAndOpenApps =>
      'Palaidiet termināļa komandas un atveriet lietotnes vai tīmekļa lapas.';

  @override
  String get runThisServerAccountsUpdatesProviders =>
      'Palaidiet šo serveri: konti, atjauninājumi, pakalpojumu sniedzēji, konfigurācija ';

  @override
  String get runWhenAMatchingGmailMessage =>
      'Palaist, kad tiek saņemts atbilstošs Gmail ziņojums.';

  @override
  String get runWhenAMatchingOutlookEmail =>
      'Palaist, kad tiek saņemts atbilstošs Outlook e-pasts.';

  @override
  String get runWhenANewIssueMatching =>
      'Palaist, kad krātuvē tiek atvērta jauna problēma, kas atbilst jūsu filtriem.';

  @override
  String get runWhenANewNeorecallMemoryMatches =>
      'Palaist, kad ir izveidota jauna NeoRecall atmiņa, kas atbilst jūsu filtriem.';

  @override
  String get runWhenANotificationArrivesOn =>
      'Palaist, kad ierīcē tiek parādīts paziņojums.';

  @override
  String get runWhenASlackMessageMatches =>
      'Palaist, kad Slack ziņojums atbilst atlasītajam tvērumam.';

  @override
  String get runWhenATeamsChatMessage =>
      'Palaist, kad Teams tērzēšanas ziņojums atbilst atlasītajam tvērumam.';

  @override
  String get runWhenConfiguredWeatherEventsAre =>
      'Palaist, kad vietai tiek prognozēti konfigurēti laikapstākļi.';

  @override
  String get runWhileAnyModelIsSwitched =>
      'palaist. Kamēr jebkurš modelis ir izslēgts, piegādātāju pievienotie modeļi ';

  @override
  String get running => 'Notiek izpilde';

  @override
  String runningArg1(Object? arg1) {
    return 'Darbojas $arg1';
  }

  @override
  String get runningTask => 'Skriešanas uzdevums';

  @override
  String get runningTool => 'Skriešanas rīks';

  @override
  String get runs => 'Izpildes';

  @override
  String get runsEveryDayAtTheSelected =>
      'Darbojas katru dienu izvēlētajā laikā.';

  @override
  String get runsFourTimesPerHour => 'Darbojas četras reizes stundā.';

  @override
  String get runsMessagesMemoriesIntegrationsFilesAnd =>
      '— darbojas, ziņojumi, atmiņas, integrācijas, faili un ';

  @override
  String get runsMessagesMemoriesIntegrationsFilesAnd2 =>
      'darbības, ziņas, atmiņas, integrācijas, faili un sesijas. ';

  @override
  String get runsMondayThroughFriday =>
      'Darbojas no pirmdienas līdz piektdienai.';

  @override
  String get runsOnSelectedWeekdays => 'Darbojas izvēlētajās darba dienās.';

  @override
  String get runsOncePerHour => 'Darbojas reizi stundā.';

  @override
  String get runsOncePerMonthOnThe => 'Darbojas reizi mēnesī izvēlētajā dienā.';

  @override
  String get runsOnlyWhenYouPressRun =>
      'Darbojas tikai tad, kad nospiežat Palaist tūlīt.';

  @override
  String get runsPerDay => 'Darbojas dienā';

  @override
  String get runsPerDay30Days => 'Darbojas dienā (30 dienas)';

  @override
  String get runsThatCompleted => 'Darbojas, kas pabeigta';

  @override
  String get runsThisWeek => 'Darbojas šonedēļ';

  @override
  String get runsToday => 'Skrien šodien';

  @override
  String get runsToolsMemorySchedulingSkillsAnd =>
      'Šeit ir pieejamas darbības, rīki, atmiņa, plānošana, prasmes un MCP.';

  @override
  String get runsTwicePerHour => 'Darbojas divas reizes stundā.';

  @override
  String runsWillFallBackToThe(Object? arg1) {
    return 'Darbojas atpakaļ uz koplietojamo servera atslēgu $arg1, ja tāda ir konfigurēta. To nevar atsaukt.';
  }

  @override
  String runtimeArg1(Object? arg1) {
    return 'Izpildes laiks $arg1';
  }

  @override
  String get runtimeSettingsThisServerStartedWith =>
      'Šis serveris sākās ar izpildlaika iestatījumiem. Rediģējiet tos zem ';

  @override
  String get runtimeSigningPublicKeyMustBe =>
      'Izpildlaika parakstīšanas publiskajai atslēgai jābūt 32 baitiem.';

  @override
  String get sUserAgentSCreatedAt =>
      '       s.user_agent, s.created_at, s.last_seen_at\n';

  @override
  String get save => 'Saglabāt';

  @override
  String get saveATrelloApiKeyFor =>
      'Saglabājiet Trello API atslēgu šim aģentam un pēc tam droši pievienojiet vienu Trello kontu. Konta marķieris tiek glabāts serverī un tiek izmantots tikai šim aģentam.';

  @override
  String get saveAccount => 'Saglabāt kontu';

  @override
  String get saveChanges => 'Saglabāt izmaiņas';

  @override
  String get saveCloudComputerSettings =>
      'Saglabājiet mākoņa datora iestatījumus';

  @override
  String get saveConnect => 'Saglabāt un izveidot savienojumu';

  @override
  String get saveDefaults => 'Saglabāt noklusējuma iestatījumus';

  @override
  String get saveDiagnosticReport => 'Saglabājiet diagnostikas ziņojumu';

  @override
  String get saveEmail => 'Saglabāt e-pastu';

  @override
  String get saveEmailSettings => 'Saglabājiet e-pasta iestatījumus';

  @override
  String get saveGeneralSettings => 'Saglabājiet vispārīgos iestatījumus';

  @override
  String get saveName => 'Saglabāt nosaukumu';

  @override
  String get saveNeoagentSetupDiagnostics =>
      'Saglabājiet NeoAgent iestatīšanas diagnostiku';

  @override
  String get saveOnly => 'Tikai saglabāt';

  @override
  String get saveSetup => 'Saglabāt iestatījumus';

  @override
  String get saveTheseRecoveryCodesNowThey =>
      'Saglabājiet šos atkopšanas kodus tūlīt. Tās vairs netiks rādītas.';

  @override
  String get savedDeliveryDestination => 'Saglabāts piegādes galamērķis';

  @override
  String savedRateLimitsForArg1(Object? arg1) {
    return 'Saglabātie likmes ierobežojumi @$arg1.';
  }

  @override
  String get scanANeoagentLoginQr => 'Skenējiet NeoAgent pieteikšanās QR';

  @override
  String get scanANeoagentPairingQrFrom =>
      'Skenējiet NeoAgent pārī savienoto QR no citas ierīces un apstipriniet to šajā palaišanas sesijā.';

  @override
  String get scanLoginQr => 'Skenēt pieteikšanās QR';

  @override
  String get scanPairingQr => 'Skenēt savienošanas pārī QR';

  @override
  String get scanQrLoginRequestsFromSigned =>
      'Skenējiet QR pieteikšanās pieprasījumus no ierīcēm, kurās esat izrakstījies, un apstipriniet tos no šīs autentificētās mobilās sesijas.';

  @override
  String scanToFinishArg1(Object? arg1) {
    return 'Skenējiet, lai pabeigtu $arg1';
  }

  @override
  String get scanWithNeoagentOnYourPhone =>
      'Skenējiet ar NeoAgent savā tālrunī';

  @override
  String get scansNewEmailAndOnlyPings =>
      'Skenē jaunos e-pasta ziņojumus un nosūta jums ping tikai tad, kad kaut kas ir svarīgs.';

  @override
  String get schedule => 'Grafiks';

  @override
  String get scheduledTimeOnceRunsAreMeasured =>
      'ieplānotais laiks. Kad skrējieni ir izmērīti, tie sāksies agrāk.';

  @override
  String get screen => 'Ekrāns';

  @override
  String get screenAction => 'ekrāna darbība';

  @override
  String get scrollIsNotSupportedOnThis =>
      'ritināšana šajā platformā netiek atbalstīta.';

  @override
  String get scrollToBottom => 'Ritiniet uz leju';

  @override
  String get search => 'Meklēt';

  @override
  String get search2 => 'Meklēt…';

  @override
  String get searchAdminSettingsEGSmtp =>
      'Meklēt administratora iestatījumus (piemēram, SMTP, Ollama, žurnāli)';

  @override
  String get searchAgain => 'Meklēt vēlreiz';

  @override
  String get searchByUsernameOrEmail => 'Meklēt pēc lietotājvārda vai e-pasta';

  @override
  String get searchChannels => 'Meklēt kanālus';

  @override
  String get searchDiscoveredMessagingChannelsContactsGroups =>
      'Meklējiet atklātos ziņojumapmaiņas kanālus, kontaktpersonas, grupas un jaunākās sarunas.';

  @override
  String get searchGroups => 'Meklēt grupas';

  @override
  String get searchMemory => 'Meklēt atmiņā';

  @override
  String get searchModelsOrProviders =>
      'Meklējiet modeļus vai pakalpojumu sniedzējus';

  @override
  String get searchModelsOrProviders2 =>
      'Meklēt modeļus vai pakalpojumu sniedzējus…';

  @override
  String get searchRecentPeopleAndGroups =>
      'Meklēt jaunākos cilvēkus un grupas';

  @override
  String get searchSessions => 'Meklēšanas sesijas';

  @override
  String get searchSettings => 'Meklēšanas iestatījumi';

  @override
  String get searchTitleModelTriggerRunId =>
      'Meklējiet nosaukumu, modeli, aktivizētāju, palaišanas ID';

  @override
  String get searchToolsIntegrationsAndSkills =>
      'Meklēšanas rīki, integrācijas un prasmes';

  @override
  String searchedCodeForArg1(Object? arg1) {
    return 'Meklēts kods \"$arg1\"';
  }

  @override
  String searchedFilesForArg1(Object? arg1) {
    return 'Meklēja failus \"$arg1\"';
  }

  @override
  String get secretField => 'Slepenais lauks';

  @override
  String get secureCookies => 'Droši sīkfaili';

  @override
  String get security => 'Drošība';

  @override
  String get securityKey => 'Drošības atslēga';

  @override
  String get securityKeyPromptWasDismissed =>
      'Drošības atslēgas uzvedne tika noraidīta.';

  @override
  String get securityKeySignInCompletedBut =>
      'Drošības atslēgas pierakstīšanās ir pabeigta, taču NeoAgent nevarēja saglabāt pārlūkprogrammas sesiju. Lūdzu, pierakstieties vēlreiz.';

  @override
  String get securityKeySignInCouldNot =>
      'Drošības atslēgas pierakstīšanos nevarēja sākt.';

  @override
  String get securityKeys => 'Drošības atslēgas';

  @override
  String get securityKeysAreOnlyAvailableIn =>
      'Drošības atslēgas ir pieejamas tikai NeoAgent tīmekļa lietotnē.';

  @override
  String get seeAll => 'Skatīt visu';

  @override
  String get seeWhichNeoagentServerThisWindow =>
      'Skatiet, kuru NeoAgent serveri izmanto šis logs, un palaidiet aizmugursistēmu šajā datorā.';

  @override
  String get seeYourUsernameAndTheseSettings =>
      'redzēt savu lietotājvārdu un šos iestatījumus, nevis savas tērzēšanas sarunas, atmiņas ';

  @override
  String get selectARun => 'Izvēlieties skrējienu';

  @override
  String get selectASessionToSeeIts =>
      'Atlasiet sesiju, lai skatītu tās datoru, failus un izmaiņas.';

  @override
  String get selectAll => 'Atlasiet visu';

  @override
  String get selectAll2 => 'Atlasiet visu';

  @override
  String selectArg1(Object? arg1) {
    return 'Izvēlieties $arg1';
  }

  @override
  String get selectTrigger => 'Atlasiet Trigger';

  @override
  String get send => 'Sūtīt (⌘↵)';

  @override
  String get send2 => 'Sūtīt';

  @override
  String get sendATaskFromChatAnd =>
      'Nosūtiet uzdevumu no tērzēšanas, un šeit tiks parādīta tā izpildes vēsture.';

  @override
  String get sendItToATeammateWith =>
      'nosūtīt to komandas biedram ar kontu šajā serverī.';

  @override
  String get sendLink => 'Nosūtīt saiti';

  @override
  String get sendPath => 'Sūtīt ceļu';

  @override
  String get sendPostPutDeleteRequestsTo =>
      'Nosūtiet POST / PUT / DELETE pieprasījumus ārējām API.';

  @override
  String get chatModerationCategory => 'Tērzēšanas moderēšana';

  @override
  String get chatModerationCategoryHint =>
      'Dzēst ziņas, kanālus un lomas, mainīt dalībnieku lomas un īslaicīgi apklusināt, izmest vai bloķēt cilvēkus tavos Discord serveros.';

  @override
  String get sendThisLinkOnlyToThe =>
      'Nosūtiet šo saiti tikai tai personai, kurai tā ir paredzēta. Tas tiek parādīts vienu reizi; ';

  @override
  String get senderAddress => 'Sūtītāja adrese';

  @override
  String get senderFilterOptional => 'Sūtītāja filtrs (pēc izvēles)';

  @override
  String get sentSharedAttachments => 'Nosūtīti koplietotie pielikumi.';

  @override
  String get separateAccount => 'Atsevišķs konts';

  @override
  String get server => 'Serveris';

  @override
  String serverDefaultArg1(Object? arg1) {
    return 'Servera noklusējuma ($arg1)';
  }

  @override
  String get serverDefaultsForInAppVoice =>
      'Servera noklusējuma iestatījumi balss zvaniem lietotnē. Zvani notiek tiešraidē ';

  @override
  String get serverItselfAccountsProvidersAndConfiguration =>
      'pats serveris: konti, pakalpojumu sniedzēji un konfigurācija.';

  @override
  String get serverNickChannelAndOptionalTls =>
      'Serveris, segvārds, kanāls un izvēles TLS';

  @override
  String get serverOutputConsoleWarningsErrorsCopy =>
      'servera izvades konsoles brīdinājumu kļūdu kopija';

  @override
  String get serverProviderCredentials =>
      'Servera nodrošinātāja akreditācijas dati';

  @override
  String get serverUrl => 'Servera URL';

  @override
  String get serverUsageLimitsDonTApply =>
      'Servera lietošanas ierobežojumi neattiecas uz modeļiem, kas darbojas ar jūsu atslēgu.';

  @override
  String get serviceEmail => 'Pakalpojuma e-pasts';

  @override
  String get serviceEmailIsNotConfigured =>
      'pakalpojuma e-pasts nav konfigurēts';

  @override
  String get serviceEmailSmtp => 'Pakalpojuma e-pasts (SMTP)';

  @override
  String get sessionActions => 'Sesijas darbības';

  @override
  String get sessions => 'Sesijas';

  @override
  String get sessions2 => 'SESIJAS';

  @override
  String get sessionsArePinnedToAFolder =>
      'Sesijas tiek piespraustas mapei un datoram. Sāciet vienu, lai plānotu, izveidotu, pārbaudītu un nosūtītu no šejienes.';

  @override
  String get sessionsGdprArt17AdminAccounts =>
      'sesijas (VDAR 17. pants). Administratora kontus nevar izdzēst ';

  @override
  String get sessionsLogoutRevokeForce => 'sesijas atteikšanās atsaukt spēku';

  @override
  String get setBlockAskAllowPerTool =>
      'Iestatiet bloķēt/jautāt/atļaut katrai rīku kategorijai vai izvēlēties globālo režīmu.';

  @override
  String get setUpNeoagentOnThisComputer => 'Šajā datorā iestatiet NeoAgent';

  @override
  String get setUpOrConnectNeoagent => 'Iestatiet vai pievienojiet NeoAgent';

  @override
  String get setUrl => 'Iestatīt URL';

  @override
  String get settings => 'Iestatījumi';

  @override
  String get settingsArea => 'Iestatījumu apgabals';

  @override
  String get settingsAreas => 'Iestatījumu apgabali';

  @override
  String get setup => 'Iestatīšana';

  @override
  String get setupDetails => 'Iestatīšanas informācija';

  @override
  String get setupRequired => 'Nepieciešama iestatīšana';

  @override
  String get setupWasCancelled => 'Iestatīšana tika atcelta.';

  @override
  String get sharedAttachmentsFromTheNeoagentClient =>
      'Koplietotie pielikumi no NeoAgent klienta:';

  @override
  String get sharedFromAnotherApp => 'Kopīgots no citas lietotnes';

  @override
  String get sharedProviderKeysAreConfiguredOn =>
      'Koplietotās pakalpojumu sniedzēja atslēgas ir konfigurētas serverī. Lai tā vietā izmantotu savu API atslēgu vai pielāgotu galapunktu, atveriet sadaļu Papildu → Atnesiet savu atslēgu.';

  @override
  String get sharedWithTheNeoagentChatAnd =>
      'Kopīgots ar NeoAgent tērzēšanu un tās atmiņu.';

  @override
  String get shellCommands => 'Shell komandas';

  @override
  String showAllArg1(Object? arg1) {
    return 'Rādīt visu $arg1';
  }

  @override
  String get showEarlier => 'Rādīt agrāk';

  @override
  String get showEveryStep => 'Parādiet katru soli';

  @override
  String get showTools => 'Rādīt rīkus';

  @override
  String get showWorkbenchJ => 'Rādīt darbgaldu (⌘J)';

  @override
  String showingTheFirstArg1(Object? arg1) {
    return 'Tiek rādīts pirmais $arg1 ';
  }

  @override
  String get shownInTheSidebarLeaveBlank =>
      'Parādīts sānjoslā. Atstājiet tukšu, lai izmantotu savu lietotājvārdu.';

  @override
  String get signIn => 'Pierakstīties';

  @override
  String get signInCompletedButNeoagentCould =>
      'Pierakstīšanās ir pabeigta, taču NeoAgent nevarēja saglabāt pārlūkprogrammas sesiju. Lūdzu, pierakstieties vēlreiz. Ja tas turpinās, pārbaudiet aizmugursistēmas sesijas sīkfailu iestatījumus.';

  @override
  String get signInCompletedButNeoagentCould2 =>
      'Pierakstīšanās ir pabeigta, taču NeoAgent nevarēja saglabāt pārlūkprogrammas sesiju. Lūdzu, pierakstieties vēlreiz. Ja tas turpinās, aizmugursistēmas sesijas sīkfails, visticamāk, netiks saglabāts.';

  @override
  String get signInToThisNeoagentServer =>
      'Pirms QR koda skenēšanas, pierakstieties šajā NeoAgent serverī.';

  @override
  String get signInWithAHardwareKey =>
      'Pierakstieties ar aparatūras atslēgu vai paroli, nevis paroli. ';

  @override
  String get signInWithASecurityKey => 'Pierakstieties ar drošības atslēgu';

  @override
  String signInWithArg1(Object? arg1) {
    return 'Pierakstieties ar $arg1';
  }

  @override
  String approveNeoagentInYourArg1Account(Object? arg1) {
    return 'Apstipriniet NeoAgent savā $arg1 kontā. Nav atslēgas, ko kopēt.';
  }

  @override
  String waitingForArg1FinishInYourBrowser(Object? arg1) {
    return 'Gaidu $arg1. Pabeidziet savā pārlūkprogrammā.';
  }

  @override
  String pasteTheArg1Code(Object? arg1) {
    return 'Ielīmējiet $arg1 kodu';
  }

  @override
  String arg1ShowedAOneTimeCode(Object? arg1) {
    return 'Pēc NeoAgent apstiprināšanas $arg1 parādīja vienreizēju kodu. Ielīmējiet to šeit.';
  }

  @override
  String get signInCode => 'Pierakstīšanās kods';

  @override
  String signedInWithArg1(Object? arg1) {
    return 'Pierakstījies ar $arg1.';
  }

  @override
  String signInFailedArg1(Object? arg1) {
    return 'Pierakstīšanās neizdevās: $arg1';
  }

  @override
  String get signInWithTheSameEmail =>
      'Pierakstieties ar to pašu e-pastu un galveno paroli, ko izmantojat pakalpojumā Bitwarden. Galvenā parole un divpakāpju kods tiek izmantoti tikai pierakstīšanai, un tie nekad netiek saglabāti vai nosūtīti AI.';

  @override
  String get signOut => 'Izrakstīties';

  @override
  String signOutArg1Everywhere(Object? arg1) {
    return 'Visur izrakstīties @$arg1?';
  }

  @override
  String get signOutEverywhere => 'Izrakstieties visur';

  @override
  String get signalCliRestApiBridge => 'signāls-cli REST API tilts';

  @override
  String get signalCliServerUrl => 'signal-cli servera URL';

  @override
  String signedArg1OutOfEverySession(Object? arg1) {
    return 'Parakstīts @$arg1 ārpus katras sesijas.';
  }

  @override
  String get signedInDevices => 'Pierakstītās ierīces';

  @override
  String get signedInWithin24Hours => 'Pierakstījies 24 stundu laikā';

  @override
  String get signingSecret => 'Paraksta noslēpums';

  @override
  String sinceArg1(Object? arg1) {
    return 'Kopš $arg1';
  }

  @override
  String sinceArg12(Object? arg1) {
    return 'kopš $arg1';
  }

  @override
  String get singleMessage => 'Viena ziņa';

  @override
  String get singleUse => 'Vienreizējai lietošanai';

  @override
  String get skill => 'Prasme';

  @override
  String get skillChanges => 'Prasmju izmaiņas';

  @override
  String get skillContent => 'Prasmju saturs';

  @override
  String get skills => 'Prasmes';

  @override
  String get skip => 'Izlaist';

  @override
  String get skipForNow => 'Pagaidām izlaist';

  @override
  String get skipThisTaskBeforeItCalls =>
      'Izlaidiet šo rutīnu, pirms tā izsauc modeli.';

  @override
  String get slackMessageReceived => 'Saņemta vāja ziņa';

  @override
  String sleepArg1Sessions(Object? arg1) {
    return 'Miega $arg1 sesijas';
  }

  @override
  String get smartSelector => 'viedais atlasītājs';

  @override
  String get smartSelector2 => 'Viedais atlasītājs';

  @override
  String get smartSelectorPool => 'Smart Selector Pool';

  @override
  String get smtpHost => 'SMTP resursdators';

  @override
  String get smtpMailSenderPasswordTlsConfirmation =>
      'smtp pasta sūtītāja parole tls apstiprinājuma paziņojumu atiestatīšana';

  @override
  String get smtpPassword => 'SMTP parole';

  @override
  String get smtpPort => 'SMTP ports';

  @override
  String get smtpPortMustBeAWhole =>
      'SMTP portam ir jābūt veselam skaitlim no 1 līdz 65535.';

  @override
  String get smtpUsername => 'SMTP lietotājvārds';

  @override
  String get soTheRunStartsThatMuch => 'tāpēc skrējiens sākas daudz agrāk.';

  @override
  String get socialBehaviorOff => 'Sociālā uzvedība izslēgta';

  @override
  String get socialIntelligence => 'sociālā inteliģence';

  @override
  String get socialIntelligence2 => 'Sociālā inteliģence';

  @override
  String get socialObservability => 'Sociālā novērojamība';

  @override
  String get socialReach => 'sociālā sasniedzamība';

  @override
  String get socialReach2 => 'Sociālā sasniedzamība';

  @override
  String get socialReach3 => 'Sociālā sasniedzamība';

  @override
  String get socialReachUpdated => 'Sociālā sasniedzamība ir atjaunināta.';

  @override
  String get socialSourcesAgentsCanReadDirectly =>
      'Sociālo avotu aģenti var tieši lasīt, tostarp plūsmas, krātuves, Reddit, X, videoklipus un sīkfailu nodrošinātos tirgus datus.';

  @override
  String get somethingWentWrongPleaseTryAgain =>
      'Kaut kas nogāja greizi. Lūdzu, mēģiniet vēlreiz.';

  @override
  String get source => 'Avots';

  @override
  String get spaceOrChatIdUsedWhen =>
      'Vietas vai tērzēšanas ID tiek izmantots, kad šis aģents sāk sarunu.';

  @override
  String get spaceWebhookAndAppCallbackSupport =>
      'Kosmosa tīmekļa aizķeres un lietotņu atzvanīšanas atbalsts';

  @override
  String get speaking => 'Runājot';

  @override
  String get speechToSpeechModelUsingThe =>
      'runas-runas modeli, izmantojot OpenAI vai Google taustiņu ';

  @override
  String get speechToText => 'Runa pārveido tekstu';

  @override
  String get sqlConsole => 'SQL konsole';

  @override
  String get stable => 'Stabils';

  @override
  String get stableInstallsTheLatestPublishedBackend =>
      'Stable instalē jaunāko publicēto aizmugursistēmas laidienu.';

  @override
  String get stackTrace => 'kaudzes pēdas';

  @override
  String get standard => 'Standarta';

  @override
  String get standardView => 'Standarta skats';

  @override
  String get start => 'Sākt';

  @override
  String get startASessionToPlanOr =>
      'Sāciet sesiju, lai plānotu vai izveidotu ar NeoAgent.';

  @override
  String get startAndroid => 'Startējiet Android';

  @override
  String get startComputer => 'Startējiet datoru';

  @override
  String get startFullSetup => 'Sāciet pilnu iestatīšanu';

  @override
  String startProcessFilepathArg1(Object? arg1) {
    return 'Start-Process -FilePath $arg1';
  }

  @override
  String get startSetup => 'Sāciet iestatīšanu';

  @override
  String get startTalking => 'Sāciet runāt';

  @override
  String get startTheAndroidPhoneFirstThen =>
      'Vispirms palaidiet Android tālruni, pēc tam nometiet šeit .apk vai .apks failu.';

  @override
  String get startTheServerLaterFromThe =>
      'Sāciet serveri vēlāk no saraksta, kad konfigurācija ir saglabāta.';

  @override
  String get startWithARecommendedTask => 'Sāciet ar ieteicamo rutīnu';

  @override
  String get startingAndroid => 'Android palaišana';

  @override
  String get startingYourComputer => 'Datora palaišana';

  @override
  String get startsWithXoxbFromYourSlack =>
      'Sākas ar xoxb-. No jūsu Slack lietotnes akreditācijas datiem.';

  @override
  String starttelecomcallroutingErrorArg1(Object? arg1) {
    return 'startTelecomCallRouting Error: $arg1';
  }

  @override
  String get statsRunsTokensUsersChartsSuccess =>
      'statistika darbojas marķieri lietotāju diagrammas panākumu līmenis';

  @override
  String get status => 'Statuss';

  @override
  String get statusDatabaseRuntimeVmProviders =>
      'statusa datu bāzes izpildlaika VM nodrošinātāji';

  @override
  String get statusIsNotLoadedYet => 'Statuss vēl nav ielādēts.';

  @override
  String get stayManagedByYou => 'pārvaldiet jūs.';

  @override
  String get stayOnTheCall => 'Saglabājiet zvanu';

  @override
  String get stayedQuiet => 'Palika kluss';

  @override
  String get steering => 'STURES';

  @override
  String stepArg1OfArg2(Object? arg1, Object? arg2) {
    return 'SOLIS $arg1 OF $arg2';
  }

  @override
  String stepsArg1(Object? arg1) {
    return 'Soļi $arg1';
  }

  @override
  String get stop => 'Apturēt';

  @override
  String get stop2 => 'Apstāties (⌘.)';

  @override
  String get stopManaging => 'Beidziet pārvaldīt';

  @override
  String stopManagingArg1(Object? arg1) {
    return 'Vai pārtraukt $arg1 pārvaldību?';
  }

  @override
  String get stopRun => 'Beidz skriet';

  @override
  String get stopSpeaking => 'Beidz runāt';

  @override
  String get stoppedBeforeCompletion => 'Apturēts pirms pabeigšanas';

  @override
  String stoptelecomcallroutingErrorArg1(Object? arg1) {
    return 'stopTelecomCallRouting Error: $arg1';
  }

  @override
  String get storage => 'Uzglabāšana';

  @override
  String get storedEncryptedAndOnlyUsedFor =>
      'tiek glabāti šifrēti un izmantoti tikai jūsu pašu skrējieniem.';

  @override
  String get storedMetrics => 'Saglabātie rādītāji';

  @override
  String get storesOnlyTheBitwardenSessionKey =>
      'Saglabā tikai šajā serverī šifrēto Bitwarden sesijas atslēgu, lai savienojumi izdzīvotu pēc restartēšanas. Varat to bloķēt jebkurā laikā.';

  @override
  String get strong => 'Spēcīgs';

  @override
  String get strongPassword => 'Spēcīga parole.';

  @override
  String get subAgent => 'Apakšaģents';

  @override
  String get subAgents => 'Apakšaģenti';

  @override
  String get subagentUpdate => 'Subagent atjauninājums';

  @override
  String get successRate => 'Veiksmes rādītājs';

  @override
  String suggestionsArg1(Object? arg1) {
    return 'Ieteikumi: $arg1';
  }

  @override
  String get sumAByteSizeAsBytes => '       SUM(a.byte_size) AS bytes,\n';

  @override
  String get summariseMyLastRun => 'Apkopojiet manu pēdējo skrējienu';

  @override
  String get supportUrl => 'Atbalsta URL';

  @override
  String get supportedRainStartSnowStartWind =>
      'Atbalstītie: rain_start, snow_start, wind_alert, Temperatūra_augstāk, Temperatūra_zemāk';

  @override
  String get switchAgent => 'Pārslēgt aģentu';

  @override
  String get symbolicLinksAreNotAllowedIn =>
      'Simboliskas saites nav atļautas NeoAgent Workspace ceļos.';

  @override
  String get syncNow => 'Sinhronizēt tūlīt';

  @override
  String get synologyChat => 'Synology Chat';

  @override
  String get systemPrivacySettings => 'Sistēmas konfidencialitātes iestatījumi';

  @override
  String get tableInfoUsers => 'Informācija par tabulu (lietotāji)';

  @override
  String get tagsOnly => 'Tikai atzīmes';

  @override
  String get tasks => 'Rutīnas';

  @override
  String get tasksRunOnTheirOwnAnd =>
      'Rutīnas tiek izpildītas patstāvīgi un ziņo jums ar ';

  @override
  String get teach => 'Mācīt';

  @override
  String get teachingInProgress => 'Notiek mācības';

  @override
  String get team => 'Komanda';

  @override
  String get teamLinksNeverMakeAnyoneA =>
      'Komandas saites nekad nevienu nepadara par servera administratoru. Administratori vada ';

  @override
  String get teamSpacesRoomsChannelsAndLive =>
      'Komandas telpas, telpas, kanāli un dzīvās kopienas.';

  @override
  String get teamsMessageReceived => 'Komandas ziņojums saņemts';

  @override
  String get templates => 'Veidnes';

  @override
  String get temporarySetupFilesWillBeCleaned =>
      'Pagaidu iestatīšanas faili tiks iztīrīti vēlāk.';

  @override
  String get tenantId => 'Īrnieka ID';

  @override
  String get testConnection => 'Pārbaudīt savienojumu';

  @override
  String get testConnection2 => 'Pārbaudīt savienojumu';

  @override
  String get textChat => 'Īsziņas un tērzēšana';

  @override
  String get thatAddedTheirOwnKeyKeep =>
      'kas pievienoja savu atslēgu, turpina to izmantot.';

  @override
  String get thatEmailAlreadyBelongsToAn =>
      'Šis e-pasts jau pieder esošam kontam. Vispirms pierakstieties un pēc tam saistiet Google no konta iestatījumiem.';

  @override
  String get thatEmailIsAlreadyLinkedTo =>
      'Šis e-pasts jau ir saistīts ar citu kontu.';

  @override
  String get thatQrCodeIsNotA =>
      'Šis QR kods nav NeoAgent pieteikšanās pieprasījums.';

  @override
  String get thatQrCodeIsNotA2 =>
      'Šis QR kods nav NeoAgent pieprasījums savienošanai pārī.';

  @override
  String get thatSecurityKeyIsAlreadyRegistered =>
      'Šī drošības atslēga jau ir reģistrēta šajā kontā.';

  @override
  String get theAddress => 'Adrese';

  @override
  String get theAddressOfYourBluebubblesServer =>
      'Jūsu BlueBubbles servera adrese.';

  @override
  String get theAddressPeopleAndOauthProviders =>
      'Adrese, ko cilvēki un OAuth pakalpojumu sniedzēji izmanto, lai sasniegtu ';

  @override
  String get theAgentReadsTimesYouMention =>
      'Aģents nolasa jūsu pieminētos laikus un izpilda ieplānotās rutīnas šajā laika joslā.';

  @override
  String get theAgentWillIgnoreThisSkill => 'Aģents ignorēs šo prasmi.';

  @override
  String get theAppCouldNotReachThis =>
      'Lietotne nevarēja sasniegt šo NeoAgent izvietošanu. Pārbaudiet tīkla savienojumu vai pārliecinieties, ka pakalpojuma URL ir pareizs.';

  @override
  String theBrowserBlockedARequestTo(Object? arg1) {
    return 'Pārlūkprogramma bloķēja pieprasījumu $arg1 satura drošības politikas dēļ.';
  }

  @override
  String get theBrowserBlockedARequiredRequest =>
      'Pārlūkprogramma bloķēja nepieciešamo pieprasījumu satura drošības politikas dēļ.';

  @override
  String get theCloudWorkspace => 'mākoņa darbvieta';

  @override
  String get theComputerCouldNotStart => 'Dators nevarēja startēt';

  @override
  String get theComputerNeedsMoreFreeDisk =>
      'Datoram ir nepieciešams vairāk brīvas vietas diskā NeoAgent resursdatorā. Atbrīvojiet vietu un pēc tam mēģiniet vēlreiz.';

  @override
  String get theComputerRuntimeNeedsRepairRun =>
      'Datora izpildlaikam nepieciešams remonts. Palaidiet NeoAgent Doctor un pēc tam mēģiniet vēlreiz.';

  @override
  String get theConnectionTestFailed => 'Savienojuma pārbaude neizdevās.';

  @override
  String get theDesktopDidNotStart => 'Darbvirsma netika startēta';

  @override
  String get theDiscoveredNeoagentReturnedIncompleteIdentity =>
      'Atklātais NeoAgent atgrieza nepilnīgus identitātes datus.';

  @override
  String get theDiscoveredNeoagentUsesAnUnsupported =>
      'Atklātajā NeoAgent tiek izmantots neatbalstīts iestatīšanas protokols.';

  @override
  String get theDiscoveredServiceIsNotNeoagent =>
      'Atklātais pakalpojums nav NeoAgent.';

  @override
  String get theDownloadedNeoagentRuntimeDidNot =>
      'Lejupielādētais NeoAgent izpildlaiks neizturēja verifikāciju.';

  @override
  String get theGoogleChatSpaceWebhookThis =>
      'Google tērzēšanas vietas tīmekļa aizķere, kurā šim aģentam vajadzētu izlikt ziņas.';

  @override
  String get theInstallerIsNoLongerAvailable =>
      'Instalēšanas programma vairs nav pieejama.';

  @override
  String get theInteractiveLinuxDesktopIsAvailable =>
      'Interaktīvā Linux darbvirsma ir pieejama tīmekļa lietotnē NeoAgent.';

  @override
  String get theIntroIsNotAvailableOn => 'Ievads šajā ierīcē nav pieejams.';

  @override
  String get theLatestRunsAcrossEveryAccount =>
      'Jaunākais ir pieejams katrā kontā.';

  @override
  String theLatestSyncWindowEndedArg1(Object? arg1) {
    return 'Pēdējais sinhronizācijas logs beidzās $arg1, un tajā netika atrasti jauni Health Connect ieraksti. Tālāk saglabātie dati tika iegūti no iepriekšējām sinhronizācijām.';
  }

  @override
  String get theLinuxGraphicalSessionIsNot =>
      'Linux grafiskā sesija nedarbojas.';

  @override
  String get theLiveVoiceModelDidNot =>
      'Tiešraides balss modelis neatbildēja. Mēģiniet vēlreiz.';

  @override
  String theLocalNeoagentCommandExitedWith(Object? arg1) {
    return 'Vietējā NeoAgent komanda tika aizvērta ar kodu $arg1.';
  }

  @override
  String get theLocalNeoagentCommandTimedOut =>
      'Vietējai NeoAgent komandai iestājās noildze.';

  @override
  String get theLocalNeoagentRuntimeNeedsRepair =>
      'Vietējam NeoAgent izpildlaikam ir nepieciešams remonts.';

  @override
  String theLocalRuntimeNeedsRepairArg1(Object? arg1) {
    return 'Vietējam izpildlaikam ir nepieciešams remonts ($arg1).';
  }

  @override
  String get theLocalUserHomeDirectoryIs =>
      'Vietējā lietotāja mājas direktorijs nav pieejams.';

  @override
  String get theMailAccountNeoagentSendsSign =>
      'Pasta konts NeoAgent sūta reģistrēšanās apstiprinājumus, pierakstīšanos ';

  @override
  String get theMainAgentIsCreatedAutomatically =>
      'Galvenais aģents tiek izveidots automātiski, kad nepieciešams.';

  @override
  String get theMatchingNeoagentRuntimeIsMissing =>
      'Šajā laidienā trūkst atbilstošā NeoAgent izpildlaika.';

  @override
  String get theMattermostIncomingWebhookThisAgent =>
      'Visnozīmīgākais ienākošais tīmekļa aizķere, kurā šim aģentam vajadzētu izlikt ziņas.';

  @override
  String get theModelsTheSmartSelectorRoutes =>
      'Modeļi, kurus Smart Selector maršrutē starp automātiski.';

  @override
  String get theNeoagentBackendDownloadDidNot =>
      'NeoAgent aizmugursistēmas lejupielāde neatbilda tās manifestam.';

  @override
  String get theNeoagentBackendDownloadWasIncomplete =>
      'NeoAgent aizmugursistēmas lejupielāde bija nepilnīga.';

  @override
  String get theNeoagentBackendOnThisComputer =>
      'NeoAgent aizmugursistēma šajā datorā neatbild portā ';

  @override
  String get theNeoagentBackendRuntimeCouldNot =>
      'NeoAgent aizmugursistēmas izpildlaiku nevarēja lejupielādēt.';

  @override
  String theNeoagentBackendTookTooLong(Object? arg1) {
    return 'NeoAgent aizmugursistēmai bija nepieciešams pārāk ilgs laiks, lai reaģētu uz $arg1.';
  }

  @override
  String get theNeoagentDeploymentRespondedWithHttp =>
      'NeoAgent izvietošana uz nederīgiem akreditācijas datiem atbildēja ar HTTP 402, nevis parasto 401. Pārbaudiet apgrieztā starpniekservera, autentifikācijas vārtejas vai ar maksājumiem saistītos noteikumus šajā serverī.';

  @override
  String theNeoagentDeploymentRespondedWithHttp2(Object? arg1) {
    return 'NeoAgent izvietošana atbildēja ar HTTP 402.\n\n$arg1';
  }

  @override
  String get theNeoagentDeploymentRespondedWithHttp3 =>
      'NeoAgent izvietošana atbildēja ar HTTP 402. Pārbaudiet reversās starpniekservera, autentifikācijas vārtejas vai ar maksājumiem saistītos noteikumus šajā serverī.';

  @override
  String get theNeoagentInstanceThisAppIs =>
      'NeoAgent instance, ar kuru šī lietotne ir savienota.';

  @override
  String get theNeoagentReleaseServiceReturnedInvalid =>
      'NeoAgent izlaišanas pakalpojums atgrieza nederīgus datus.';

  @override
  String get theNeoagentRuntimeArtifactMetadataIs =>
      'NeoAgent izpildlaika artefakta metadati nav derīgi.';

  @override
  String get theNeoagentRuntimeManifestDidNot =>
      'NeoAgent izpildlaika manifests neizturēja paraksta pārbaudi.';

  @override
  String get theNeoagentRuntimeManifestHasNo =>
      'NeoAgent izpildlaika manifestā nav artefaktu.';

  @override
  String get theNeoagentRuntimeManifestSignatureIs =>
      'NeoAgent izpildlaika manifesta paraksts nav derīgs.';

  @override
  String get thePasswordYouSetInBluebubbles =>
      'Parole, ko iestatījāt pakalpojumā BlueBubbles.';

  @override
  String get thePeopleYouManageStayWith =>
      'Jūsu pārvaldītie cilvēki paliek kopā ar jums.';

  @override
  String get theProviderAnswers => 'sniedz pakalpojumu sniedzējs.';

  @override
  String get theQueryReturnedNoRows => 'Vaicājums neatgrieza nevienu rindu.';

  @override
  String get theRequestedDesktopDisplayIsNot =>
      'Pieprasītais darbvirsmas displejs nav pieejams.';

  @override
  String get theRest => 'pārējais.';

  @override
  String get theRestEndpointForYourSignal =>
      'REST galapunkts jūsu signāla klipa instancei.';

  @override
  String get theRunIsPausedUntilYou =>
      'Skrējiens tiek apturēts, līdz jūs atbildat.';

  @override
  String get theRunStartsAtTheScheduled => 'Skrējiens sākas paredzētajā laikā.';

  @override
  String get theRuntimeIsALightweightDebian =>
      'Izpildlaiks ir viegla Debian Linux darbvirsma ar Chromium, PCManFM, Mousepad, LXTerminal, Python, Git un standarta komandrindas rīkiem. Tās jaudu pārvalda NeoAgent resursdators.';

  @override
  String get theSecurityKeyRegistrationCouldNot =>
      'Nevarēja sākt drošības atslēgas reģistrāciju.';

  @override
  String get theServerKeepsOnlyAFingerprint =>
      'serveris saglabā tikai tā pirkstu nospiedumu.';

  @override
  String get theServerOnThisComputerIs => 'Serveris šajā datorā nedarbojas';

  @override
  String get theServerReportedNoHealthChecks =>
      'Serveris neziņoja par veselības pārbaudēm.';

  @override
  String get theSignalPhoneNumberThisBot =>
      'Signāla tālruņa numurs, ko izmanto šis robots.';

  @override
  String get theTeamsIncomingWebhookThisAgent =>
      'Teams ienākošā tīmekļa aizķere, kurā šim aģentam ir jāpublicē ziņas.';

  @override
  String get theTwoFactorChallengeExpiredSign =>
      'Divu faktoru izaicinājums beidzās. Pierakstieties vēlreiz.';

  @override
  String get theTwoFactorCodeIsNot => 'Divfaktoru kods nav derīgs.';

  @override
  String get theVerifiedRuntimePackageCouldNot =>
      'Verificēto izpildlaika pakotni nevarēja atzīmēt kā izpildāmu.';

  @override
  String get theVerifiedRuntimePackageIsMissing =>
      'Verificētajā izpildlaika pakotnē trūkst nepieciešamo failu.';

  @override
  String get theWebAppCouldNotReach =>
      'Tīmekļa lietotne nevarēja sasniegt NeoAgent aizmugursistēmu.';

  @override
  String theWebAppCouldNotReach2(Object? arg1) {
    return 'Tīmekļa lietotne nevarēja sasniegt NeoAgent aizmugursistēmu vietnē $arg1. Pārbaudiet pārlūkprogrammas konsoli un apgrieztā starpniekservera/tīkla konfigurāciju.';
  }

  @override
  String get theseChannelsStaySilentToHear =>
      'Šie kanāli klusē. Lai vēlreiz sazinātos ar viņiem, pievienojiet to sadaļā Kas var ziņot šai platformai.';

  @override
  String get theseListsAreOptionalUnlessA =>
      'Šie saraksti nav obligāti, ja vien iepriekš minētā sadaļa nav iestatīta kā tikai apstiprināta.';

  @override
  String get thesePeopleAnywhere => 'Šie cilvēki jebkurā vietā';

  @override
  String thesePeopleCanMessageArg1In(Object? arg1) {
    return 'Šīs personas var ziņot $arg1 privātās tērzētavās un jebkurā grupā, ko viņi koplieto.';
  }

  @override
  String thesePeopleCanMessageArg1One(Object? arg1) {
    return 'Šie cilvēki var nosūtīt ziņojumu $arg1 viens pret vienu. Tas neļauj viņiem runāt grupās.';
  }

  @override
  String thesePeopleCanOnlyMessageArg1(Object? arg1) {
    return 'Šīs personas var nosūtīt ziņojumu $arg1 tikai jūsu izvēlētajā grupā.';
  }

  @override
  String get thesePeopleInOneGroup => 'Šie cilvēki vienā grupā';

  @override
  String get theseSwitchesNeverYourChatsMemories =>
      'šie slēdži, nekad jūsu tērzēšanas sarunas, atmiņas vai faili.';

  @override
  String get thisAccountWillUnlockNeoagentOn =>
      'Šis konts atbloķēs NeoAgent šajā ierīcē.';

  @override
  String get thisAgentIsUsingAServer =>
      'Šis aģents izmanto servera pārvaldītu Trello API atslēgu. Tālāk ir jāautorizē tikai konta pilnvara.';

  @override
  String get thisBuildIsNotAllowedTo =>
      'Šai būvei nav atļauts sazināties ar šo NeoAgent izvietošanu.';

  @override
  String thisCodeBelongsToADifferent(Object? arg1) {
    return 'Šis kods pieder citam NeoAgent serverim: $arg1';
  }

  @override
  String get thisDesktopIsConnected => 'Šī darbvirsma ir savienota';

  @override
  String get thisDevice => 'Šī ierīce';

  @override
  String thisDeviceArg1(Object? arg1) {
    return 'Šī ierīce: $arg1';
  }

  @override
  String get thisDeviceCannotRegisterSecurityKeys =>
      'Šī ierīce nevar reģistrēt drošības atslēgas. Atveriet NeoAgent pārlūkprogrammā, izmantojot HTTPS, lai to pievienotu.';

  @override
  String get thisDeviceUnavailable => 'Šī ierīce nav pieejama';

  @override
  String get thisFileHasNoContent => 'Šim failam nav satura.';

  @override
  String thisHidesArg1FromRoutingAnd(Object? arg1) {
    return 'Tas paslēpj \"$arg1\" no maršrutēšanas un atlases.';
  }

  @override
  String get thisIntegrationCurrentlySupportsOneConnected =>
      'Šī integrācija pašlaik atbalsta vienu savienotu kontu katram aģentam. Atkārtoti atveriet iestatīšanu, lai to aizstātu.';

  @override
  String get thisIntegrationIsNoLongerAvailable =>
      'Šī integrācija vairs nav pieejama.';

  @override
  String get thisIntroIsDesignedForFull =>
      'Šis ievads ir paredzēts pilnekrāna ainavas atskaņošanai.';

  @override
  String get thisMayTakeAMoment => 'Tas var ilgt kādu brīdi.';

  @override
  String get thisMcpServerIsNoLonger =>
      'Šis MCP serveris vairs nav konfigurēts.';

  @override
  String get thisMemoryWillBeRemovedPermanently =>
      'Šī atmiņa tiks neatgriezeniski noņemta.';

  @override
  String get thisNeoagentBuildIsNotConfigured =>
      'Šis NeoAgent būvējums nav konfigurēts, lai pārbaudītu aizmugursistēmas izpildlaikus.';

  @override
  String get thisPermanentlyErasesAllOfYour =>
      'Tas neatgriezeniski dzēsīs visus jūsu datus, un to nevar izdarīt ';

  @override
  String get thisPermanentlyErasesTheAccountAnd =>
      'Tādējādi tiek neatgriezeniski izdzēsts konts un viss tam piederošais: ';

  @override
  String get thisPersonAnywhere => 'Šī persona jebkurā vietā';

  @override
  String get thisPersonInOneGroup => 'Šī persona vienā grupā';

  @override
  String get thisQrLoginRequestExpiredGenerate =>
      'Šis QR pieteikšanās pieprasījums ir beidzies. Ģenerējiet jaunu kodu un mēģiniet vēlreiz.';

  @override
  String get thisQrLoginRequestHasExpired =>
      'šis qr pieteikšanās pieprasījums ir beidzies';

  @override
  String get thisQrLoginRequestIsStill =>
      'Šis QR pieteikšanās pieprasījums joprojām gaida apstiprinājumu.';

  @override
  String get thisQrLoginRequestWasAlready =>
      'Šis QR pieteikšanās pieprasījums jau tika izmantots.';

  @override
  String get thisRemovesTheHomeAssistantSetup =>
      'Tādējādi šim aģentam tiek noņemta Home Assistant iestatīšana un pievienotā instance.';

  @override
  String get thisRemovesTheNeorecallBackendUrl =>
      'Tādējādi šim aģentam tiek noņemts NeoRecall aizmugursistēmas URL un visi saistītie NeoRecall konti.';

  @override
  String get thisRemovesTheNextcloudUrlAnd =>
      'Tādējādi šim aģentam tiek noņemts Nextcloud URL un visi saistītie Nextcloud konti.';

  @override
  String get thisRemovesTheTrelloSetupAnd =>
      'Tādējādi šim aģentam tiek noņemti Trello iestatījumi un saistītie konti.';

  @override
  String get thisRequiresAnAuthenticatedSessionOn =>
      'Tam nepieciešama autentificēta sesija tajā pašā NeoAgent serverī.';

  @override
  String get thisRunDidNotProduceA =>
      'Šī izpilde neradīja lietotājam adresētu atbildi.';

  @override
  String get thisRunHasNoRecordedStep =>
      'Šajā skrējienā nav ierakstītu soļu datu.';

  @override
  String get thisServer => 'šis serveris.';

  @override
  String get thisServerReportsNoProviderSettings =>
      'Šis serveris neziņo par pakalpojumu sniedzēja iestatījumiem.';

  @override
  String get thisSkillIsNoLongerInstalled => 'Šī prasme vairs nav instalēta.';

  @override
  String get thisTaskHasNoCompletedRun =>
      'Šai rutīnai vēl nav pabeigtas izpildes, tāpēc tā joprojām sākas plkst ';

  @override
  String get thisTaskWillOnlyRunWhen =>
      'Šī rutīna darbosies tikai tad, kad nospiedīsit Palaist tūlīt.';

  @override
  String get thisWeek => 'Šonedēļ';

  @override
  String thisWillImportTheResponseInto(Object? arg1) {
    return 'Tādējādi atbilde tiks importēta $arg1.';
  }

  @override
  String thisWillRemoveArg1(Object? arg1) {
    return 'Tas noņems \"$arg1\".';
  }

  @override
  String thisWillRemoveArg1FromThe(Object? arg1) {
    return 'Tādējādi \"$arg1\" tiks noņemts no serveru saraksta.';
  }

  @override
  String get time => 'Laiks';

  @override
  String get timeZone => 'laika josla';

  @override
  String get timeZone2 => 'Laika josla';

  @override
  String timedOutArg1(Object? arg1) {
    return 'Noildze $arg1';
  }

  @override
  String timezoneCouldNotListTimeZones(Object? arg1) {
    return '[TimeZone] Nevarēja uzskaitīt laika joslas: $arg1';
  }

  @override
  String timezoneCouldNotReadTheDevice(Object? arg1) {
    return '[TimeZone] Nevarēja nolasīt ierīces laika joslu: $arg1';
  }

  @override
  String timezoneCouldNotSaveTheDevice(Object? arg1) {
    return '[TimeZone] Nevarēja saglabāt ierīces laika joslu: $arg1';
  }

  @override
  String toArg1(Object? arg1) {
    return 'uz $arg1';
  }

  @override
  String get toUseTheServerDefault =>
      'lai izmantotu servera noklusējuma iestatījumus.';

  @override
  String get today => 'Šodien';

  @override
  String tokenBudgetForArg1LeaveA(Object? arg1) {
    return 'Token budžets @$arg1. Atstājiet lauku tukšu ';
  }

  @override
  String get tokenBudgetForEveryAccountWithout =>
      'Marķiera budžets katram kontam bez sava ignorēšanas. Atstājiet a ';

  @override
  String get tokenBudgetLimit4HourWeekly =>
      'marķiera budžeta ierobežojums 4 stundu nedēļas kvotas lietotājs';

  @override
  String get tokenBudgetLimit4HourWeekly2 =>
      'marķiera budžeta ierobežojums 4 stundu nedēļas kvota globālā līmenī';

  @override
  String get tokenUsageUnavailableOnThisServer =>
      'Marķiera lietojums šajā servera versijā nav pieejams.';

  @override
  String get tokensAnyAccountMayUseIn =>
      'Jebkurš konts var izmantot marķieri 4 stundu laikā.';

  @override
  String get tokensAnyAccountMayUseIn2 =>
      'Jebkurš konts var izmantot marķieri 7 dienu laikā.';

  @override
  String get tokensPerDay => 'Žetoni dienā';

  @override
  String get tokensPerRun => 'Žetoni par skrējienu';

  @override
  String get tokensToday => 'Žetoni šodien';

  @override
  String get tokensUsed => ' izmantotie žetoni';

  @override
  String get tomorrowPrep => 'Rīt sagatavošanās';

  @override
  String get tooManyAttempts => 'pārāk daudz mēģinājumu';

  @override
  String get tooManySignInAttemptsPlease =>
      'Pārāk daudz pierakstīšanās mēģinājumu. Lūdzu, uzgaidiet un mēģiniet vēlreiz.';

  @override
  String get tool => 'Rīks';

  @override
  String get toolApproval => 'Instrumenta apstiprināšana';

  @override
  String get toolApprovalRequired => 'Nepieciešams instrumenta apstiprinājums';

  @override
  String get toolCompleted => 'Rīks ir pabeigts';

  @override
  String get toolFailed => 'Rīks neizdevās';

  @override
  String get toolPermissions => 'Rīka atļaujas';

  @override
  String get toolStarted => 'Rīks ir palaists';

  @override
  String get tools => 'Rīki';

  @override
  String get toolsNotBuiltIntoNeoagentIncluding =>
      'Rīki, kas nav iebūvēti NeoAgent, tostarp saistītie MCP serveri un pielāgotu rīku nodrošinātāji.';

  @override
  String toolsOfferedArg1(Object? arg1) {
    return 'Piedāvātie instrumenti ($arg1)';
  }

  @override
  String get toolsTheManagedAccountMayUse =>
      'Rīki, ko var izmantot pārvaldītais konts';

  @override
  String get topUsers => 'Populārākie lietotāji';

  @override
  String get topUsersAndRecentRuns =>
      'Populārākie lietotāji un jaunākie skrējieni';

  @override
  String totalArg1TokensAcrossArg2Runs(Object? arg1, Object? arg2) {
    return 'Kopā: $arg1 marķieri $arg2 skrējienos';
  }

  @override
  String get totalRuns => 'Kopējie skrējieni';

  @override
  String get totalTokens => 'Kopējais žetonu skaits';

  @override
  String get totalUsers => 'Kopējais lietotāju skaits';

  @override
  String get transcript => 'Atšifrējums';

  @override
  String get transcript2 => 'TRANSKRĪTS';

  @override
  String transcriptionFailedArg1(Object? arg1) {
    return 'Transkripcija neizdevās: $arg1';
  }

  @override
  String get transfer => 'Pārsūtīšana';

  @override
  String get trelloApiKey => 'Trello API atslēga';

  @override
  String get trelloApiKeyIsRequired => 'Nepieciešama Trello API atslēga.';

  @override
  String get trelloSetup => 'Trello iestatīšana';

  @override
  String get triggerType => 'Trigera veids';

  @override
  String get tryABroaderSearchLikeModels =>
      'Izmēģiniet plašāku meklēšanu, piemēram, modeļus, pārlūkprogrammu vai balsi.';

  @override
  String get tryAProviderNameEmailLimits =>
      'Izmēģiniet pakalpojumu sniedzēja nosaukumu, “e-pasts”, “limits”, “update” vai “logs”.';

  @override
  String get tryAgain => 'Mēģiniet vēlreiz';

  @override
  String get tryAgainIfThisKeepsHappening =>
      'Mēģiniet vēlreiz. Ja tas turpinās, palaidiet programmu NeoAgent Doctor, lai pārbaudītu datora izpildlaiku.';

  @override
  String get tryAgainInAMoment => 'Pēc brīža mēģiniet vēlreiz.';

  @override
  String get tryAgainOrRunNeoagentDoctor =>
      'Mēģiniet vēlreiz vai palaidiet NeoAgent Doctor.';

  @override
  String get tryAnotherSearchConnectAMessaging =>
      'Izmēģiniet citu meklēšanu, pievienojiet ziņojumapmaiņas platformu vai manuāli ievadiet galamērķa ID.';

  @override
  String turnAGroupOnIfArg1(Object? arg1) {
    return 'Ieslēdziet grupu, ja $arg1 vajadzētu lasīt arī ziņojumus, kuros tā nav atzīmēta.';
  }

  @override
  String get turnOffComputer => 'Izslēdziet datoru';

  @override
  String get turnOffOnlyForAMail =>
      'Izslēgt tikai pasta serverim ar pašparakstītu sertifikātu.';

  @override
  String get turnOnIfSignalShouldKeep =>
      'Ieslēdziet, ja signālam vajadzētu turpināt meklēt ienākošās tērzēšanas sarunas.';

  @override
  String get turnTaking => 'savukārt ņemot';

  @override
  String get turnTakingModel => 'Pagriezienu modelis';

  @override
  String get turnTakingOff => 'Pagrieziena pacelšanās';

  @override
  String turnedOffByArg1(Object? arg1) {
    return 'Izslēdza $arg1';
  }

  @override
  String turnedOffByArg1WhoManages(Object? arg1) {
    return 'Izslēdza $arg1, kurš pārvalda šo kontu. ';
  }

  @override
  String turnedOffForYouByArg1(Object? arg1) {
    return '$arg1 to jums izslēdza — tikai viņi to var mainīt';
  }

  @override
  String get turnedOffForYouSoYou =>
      'Jums ir izslēgts, tāpēc jūs nevarat to izsniegt';

  @override
  String get twitchChatOverIrc => 'Twitch tērzēšana, izmantojot IRC';

  @override
  String get twoFactorAuthentication => 'Divu faktoru autentifikācija';

  @override
  String get twoFactorChallengeExpired => 'divu faktoru izaicinājums beidzās';

  @override
  String get twoFactorCode => 'divu faktoru kods';

  @override
  String get twoFactorSignInCompletedBut =>
      'Divu faktoru pierakstīšanās ir pabeigta, taču NeoAgent nevarēja saglabāt pārlūkprogrammas sesiju. Lūdzu, pierakstieties vēlreiz.';

  @override
  String get twoStepLoginOnlyIfEnabled =>
      'Divpakāpju pieteikšanās (tikai tad, ja ir iespējota)';

  @override
  String get type => 'Tips';

  @override
  String typeArg1ToConfirm(Object? arg1) {
    return 'Ievadiet $arg1, lai apstiprinātu';
  }

  @override
  String get typeTextIsNotSupportedOn =>
      'teksta veida teksts šajā platformā netiek atbalstīts.';

  @override
  String get typedInTheBrowser => 'Ierakstīts pārlūkprogrammā';

  @override
  String get typedText => 'Ierakstīts teksts';

  @override
  String get uCreatedAtULastLogin => '       u.created_at, u.last_login,\n';

  @override
  String get unableToLocateAJavaRuntime => 'nevar atrast Java izpildlaiku';

  @override
  String get unableToOpenTimeSettingsOn =>
      'Šajā būvniecībā nevar atvērt laika iestatījumus.';

  @override
  String get unableToOpenWiFiSettings =>
      'Šajā būvniecībā nevar atvērt Wi-Fi iestatījumus.';

  @override
  String get unableToPersistTheSelectedDesktop =>
      'Nevar saglabāt atlasīto darbvirsmas displeju.';

  @override
  String get unclearWhoItWasFor => 'Nav skaidrs, kam tas bija paredzēts';

  @override
  String get undoneTypeYourUsernameToConfirm =>
      'atsaukts. Ievadiet savu lietotājvārdu, lai apstiprinātu.';

  @override
  String get unknownAccount => 'Nezināms konts';

  @override
  String get unknownAgent => 'Nezināms aģents';

  @override
  String get unknownBrowser => 'Nezināma pārlūkprogramma';

  @override
  String get unknownDevice => 'Nezināma ierīce';

  @override
  String get unknownError => 'nezināma kļūda';

  @override
  String get unknownLocalComputerPermission =>
      'Nezināma vietējā datora atļauja.';

  @override
  String get unknownLocation => 'Nezināma atrašanās vieta';

  @override
  String get unknownSize => 'Nezināms izmērs';

  @override
  String get unlink => 'Atsaistīt';

  @override
  String get unreadOnly => 'Tikai nelasīts';

  @override
  String get unsavedChanges => 'Nesaglabātas izmaiņas';

  @override
  String unsupportedDesktopCompanionCommandArg1(Object? arg1) {
    return 'Neatbalstīta darbvirsmas pavadošā komanda: $arg1';
  }

  @override
  String unsupportedMethodArg1(Object? arg1) {
    return 'Neatbalstīta metode: $arg1';
  }

  @override
  String get unusualSignInAlerts => 'Neparasti pierakstīšanās brīdinājumi';

  @override
  String get updateCoreMemoryEntriesFromThe =>
      'Atjauniniet galvenās atmiņas ierakstus no importēšanas.';

  @override
  String get updateNow => 'Atjauniniet tūlīt';

  @override
  String get updateSetup => 'Atjauniniet iestatījumus';

  @override
  String get updateTheAccessListToAllow =>
      'Atjauniniet piekļuves sarakstu, lai atļautu atbildes.';

  @override
  String get updateTheServer2 => 'Atjauniniet serveri';

  @override
  String get updateTheTimeZoneAutomaticallyFrom =>
      'Automātiski atjauniniet laika joslu no izmantotās ierīces.';

  @override
  String updatedArg1(Object? arg1) {
    return 'atjaunināts $arg1';
  }

  @override
  String get updates => 'Atjauninājumi';

  @override
  String get updatesAreNotConfiguredForThis =>
      'Šim būvējumam atjauninājumi nav konfigurēti.';

  @override
  String get upgradeUpdateNowReleaseChannelStable =>
      'jaunināšanas atjauninājums tagad izlaidiet kanāla stabilu beta versiju';

  @override
  String get usageAnalytics => 'Lietojuma analītika';

  @override
  String get usageAndHealthSignalsThatHelp =>
      'Lietošanas un veselības signāli, kas palīdz izskaidrot pašreizējo izpildlaika uzvedību, vispirms neizpētot žurnālus.';

  @override
  String usageFullyResetsInArg1(Object? arg1) {
    return '$arg1 lietojums tiek pilnībā atiestatīts';
  }

  @override
  String get usageLeaderboard => 'lietošanas līderu saraksts';

  @override
  String get usageLimits => 'Lietošana un ierobežojumi';

  @override
  String get usageLimits2 => 'Lietošana un ierobežojumi';

  @override
  String get use8CharactersLongerPassphrasesWork =>
      'Izmantojiet 8+ rakstzīmes. Garākas ieejas frāzes darbojas labi.';

  @override
  String get useADateAndTimeFor =>
      'Izmantojiet datumu un laiku, piemēram, 2026-07-03T09:00:00.';

  @override
  String get useANamePhoneNumberOr =>
      'Izmantojiet vārdu, tālruņa numuru vai tērzēšanas ID.';

  @override
  String get useANeorecallUrlTheNeoagent =>
      'Izmantojiet NeoRecall URL, ko var sasniegt NeoAgent serveris. Lai veiktu OAuth atzvanīšanu, no šīs pārlūkprogrammas ir jābūt sasniedzamam arī NeoAgent vietnei PUBLIC_URL.';

  @override
  String get useANewPasswordWithAt =>
      'Izmantojiet jaunu paroli, kurā ir vismaz 8 rakstzīmes.';

  @override
  String get useANextcloudUrlTheNeoagent =>
      'Izmantojiet Nextcloud URL, ko NeoAgent serveris var sasniegt, piemēram, https://cloud.example.com.';

  @override
  String get useAPasswordWithAtLeast =>
      'Izmantojiet paroli, kurā ir vismaz 8 rakstzīmes.';

  @override
  String get useASecureConnectionTls => 'Izmantojiet drošu savienojumu (TLS)';

  @override
  String get useAnAuthenticatorAppSuchAs =>
      'Izmantojiet autentifikācijas lietotni, piemēram, Authy, 1Password vai Google Authenticator.';

  @override
  String get useAtLeast1Vcpu => 'Izmantojiet vismaz 1 vCPU.';

  @override
  String get maxMemoryPerComputerMb => 'Maksimālā atmiņa vienam datoram (MB)';

  @override
  String get maxVcpusPerComputer => 'Maksimālais vCPU vienam datoram';

  @override
  String atLeastArg1ComputersGetLess(Object? arg1) {
    return 'Vismaz $arg1. Datori saņem mazāk, ja saimniekdators ir aizņemts.';
  }

  @override
  String maxMemoryMustBeAtLeastArg1Mb(Object? arg1) {
    return 'Maksimālajai atmiņai jābūt vismaz $arg1 MB.';
  }

  @override
  String get useAtLeast8Characters => 'Izmantojiet vismaz 8 rakstzīmes.';

  @override
  String get useDefault => 'Izmantot noklusējumu';

  @override
  String get useDefaultChannel => 'Izmantojiet noklusējuma kanālu';

  @override
  String get useDefaultNeoagentWorkspace =>
      'Izmantot noklusējumu (NeoAgent Workspace)';

  @override
  String get useFor => 'Izmantot priekš';

  @override
  String get useManualDestination => 'Izmantojiet manuālo galamērķi';

  @override
  String get useOrDoTheSameFor =>
      'izmantojiet vai dariet to pašu saviem komandas biedriem.';

  @override
  String useSettingsDefaultArg1(Object? arg1) {
    return 'Izmantot noklusējuma iestatījumus ($arg1)';
  }

  @override
  String get useTheServerOnThisComputer => 'Izmantojiet serveri šajā datorā';

  @override
  String get useTheseForContextIfA =>
      'Izmantojiet tos kontekstam. Ja vietējais URI nav tieši pieejams no servera, lūdziet man nodrošināt failu, izmantojot pieejamu darbvietu.';

  @override
  String get useTlsFromTheStartOf =>
      'Izmantojiet TLS no savienojuma sākuma, parasti portā 465.';

  @override
  String get useYourOwnApiKeyFor =>
      'Izmantojiet savu API atslēgu pakalpojumu sniedzējam vai pievienojiet pielāgotu ';

  @override
  String get usedByEveryAccountOnThis =>
      'To izmanto katrs šī servera konts, kuram nav atslēgas ';

  @override
  String get usedToVerifyThatIncomingSlack =>
      'Izmanto, lai pārbaudītu, vai ienākošie Slack notikumi ir patiesi.';

  @override
  String get userSummary => 'Lietotāja kopsavilkums';

  @override
  String get username => 'Lietotājvārds';

  @override
  String get usernameOrEmail => 'Lietotājvārds vai e-pasts';

  @override
  String get usersPeopleSearchEmailUsernameAdmin =>
      'lietotāji cilvēki meklē e-pastā lietotājvārdu administratora emblēma pārvaldīta komanda';

  @override
  String get usesTheChatModelConfiguredIn =>
      'Izmanto tērzēšanas modeli, kas konfigurēts sadaļā Iestatījumi';

  @override
  String get usingTheInstalledNeoagentRuntime =>
      'Izmantojot instalēto NeoAgent izpildlaiku';

  @override
  String get usuallyLooksLikeBotMatrixOrg =>
      'Parasti izskatās kā @bot:matrix.org';

  @override
  String get validEmail => 'derīgs e-pasts';

  @override
  String get value => 'Vērtība';

  @override
  String get vaultLocked => 'Velve aizslēgta';

  @override
  String get vaultOperationFailed => 'Vault darbība neizdevās.';

  @override
  String get verification => 'Verifikācija';

  @override
  String verificationArg1(Object? arg1) {
    return 'Verifikācija: $arg1';
  }

  @override
  String verificationArg12(Object? arg1) {
    return 'Verifikācija: $arg1';
  }

  @override
  String get verificationCompleted => 'Verifikācija pabeigta.';

  @override
  String verificationStatusArg1(Object? arg1) {
    return 'Verifikācijas statuss: $arg1';
  }

  @override
  String get verifiedTheResult => 'Pārbaudīja rezultātu';

  @override
  String get verifyingTheDownloadedRuntime =>
      'Lejupielādētā izpildlaika pārbaude';

  @override
  String get versionAndUptime => 'Versija un darbības laiks';

  @override
  String versionArg1IsInstalledButArg2(Object? arg1, Object? arg2) {
    return 'Versija $arg1 ir instalēta, bet $arg2 joprojām darbojas.';
  }

  @override
  String get videoLinks => 'Video saites';

  @override
  String get viewDesktop => 'Skatīt darbvirsmu';

  @override
  String get viewLastRun => 'Skatīt pēdējo skrējienu';

  @override
  String get viewLogs => 'Skatīt žurnālus';

  @override
  String get vmImageMemoryCpuQemuRuntime =>
      'vm attēla atmiņas CPU qemu izpildlaiks';

  @override
  String get voice => 'Balss';

  @override
  String get voiceAssistant => 'Balss palīgs';

  @override
  String get voiceCall => 'BALSS ZVANS';

  @override
  String get voiceCall2 => 'Balss zvans';

  @override
  String get voiceCallGptLiveGeminiLive =>
      'balss zvans gpt-live gemini tiešraides modeļa runas reāllaikā';

  @override
  String get voiceNoteSpeechTranscriptionApiKey =>
      'balss piezīme runas transkripcijas API atslēga';

  @override
  String get voicePlaybackIsUnavailableOnThis =>
      'Balss atskaņošana šajā ierīcē nav pieejama.';

  @override
  String get voiceReplyModel => 'Balss atbildes modelis';

  @override
  String get waitingForApproval => 'Gaida apstiprinājumu: ';

  @override
  String get waitingForCode => 'Gaida kodu';

  @override
  String get waitingForInput => 'Gaida ievadi';

  @override
  String get waitingForServerOrFlutterLog =>
      'Gaida servera vai Flutter žurnāla izvadi…';

  @override
  String get waitingForTaskEvents => 'Gaida uzdevumu notikumus...';

  @override
  String get waitingForYou => 'gaida tevi';

  @override
  String wantedAReplyFromArg1(Object? arg1) {
    return 'Vēlējos saņemt atbildi no $arg1';
  }

  @override
  String wantsToTalkWithYouArg1(Object? arg1) {
    return 'Vēlas ar jums runāt · ${arg1}s';
  }

  @override
  String get weak => 'Vāja';

  @override
  String get weatherCalendarAndPrioritiesBeforeYour =>
      'Laikapstākļi, kalendārs un prioritātes pirms dienas sākuma.';

  @override
  String get weatherEvent => 'Laikapstākļi';

  @override
  String get web => 'Web';

  @override
  String get webBrowser => 'Web pārlūkprogramma';

  @override
  String get webSearchApiKey => 'tīmekļa meklēšanas API atslēga';

  @override
  String get webhookOrRestChannelPosting =>
      'Webhook vai REST kanāla publicēšana';

  @override
  String get webhookSecret => 'Web aizķeres noslēpums';

  @override
  String get webhookUrlCopied => 'Tīmekļa aizķeres URL ir nokopēts';

  @override
  String get weekdays => 'Darba dienas';

  @override
  String get weekdays0730 => 'Darba dienās · 07:30';

  @override
  String get weekdays1800 => 'Darba dienās · 18:00';

  @override
  String get weekly => 'Iknedēļas';

  @override
  String weeklyLimitArg1(Object? arg1) {
    return 'Nedēļas limits $arg1';
  }

  @override
  String get weeklyLimitTokens => 'Nedēļas ierobežojums (žetoni)';

  @override
  String get weeklyReview => 'Iknedēļas apskats';

  @override
  String get weeklyUsage => 'Iknedēļas lietošana';

  @override
  String weightArg1Records(Object? arg1) {
    return 'Svara $arg1 rekordi';
  }

  @override
  String get welcomeToNeoagent => 'Laipni lūdzam NEOAGENT';

  @override
  String get welcomeToNeoagent2 => 'Laipni lūdzam\nNeoAgent';

  @override
  String get whatAreYouAdding => 'Ko jūs pievienojat?';

  @override
  String get whatIsOnTomorrow => 'Kas notiks rīt?';

  @override
  String get whatShouldNeoagentLearn => 'Kas NeoAgent būtu jāmācās?';

  @override
  String get whatShouldWeBuild => 'Kas mums jābūvē?';

  @override
  String get whatYouAndNeoagentSayAppears =>
      'Jūsu un NeoAgent teiktais ir redzams šeit un tērzēšanā.';

  @override
  String get whatsappPersonalMessageReceived =>
      'Saņemta WhatsApp personiskā ziņa';

  @override
  String get whenYouChooseApprovedOnlyAdd =>
      'Ja izvēlaties Tikai apstiprināts, tālāk pievienojiet personas vai grupas.';

  @override
  String get whereCreatedAtDatetimeNow30 =>
      'WHERE created_at >= datetime(\'\'now\'\', \'\'-30 days\'\')\n';

  @override
  String get whereRStatusFailed => 'WHERE r.status = \'\'failed\'\'\n';

  @override
  String get whereSRevokedAtIsNull => 'WHERE s.revoked_at IS NULL\n';

  @override
  String get whereThisAgentShouldSendReplies =>
      'Kur šim aģentam būtu jāsūta atbildes.';

  @override
  String get whoCanMessage => 'Kas var ziņot';

  @override
  String whoCanMessageOnArg1(Object? arg1) {
    return 'Kas var ziņot $arg1';
  }

  @override
  String whoCanSendArg1AOne(Object? arg1) {
    return 'Kas var nosūtīt $arg1 individuālu ziņojumu.';
  }

  @override
  String whoCanTalkToArg1In(Object? arg1) {
    return 'Kas var runāt ar $arg1 grupā, kanālā vai telpā.';
  }

  @override
  String get whoManagesWhom => 'Kurš kuru pārvalda';

  @override
  String get whoeverAcceptsALinkJoinsYour =>
      'Ikviens, kurš pieņem saiti, pievienojas jūsu komandai, izmantojot tikai tās rīkus ';

  @override
  String get wholeGroup => 'Visa grupa';

  @override
  String get wholeGroups => 'Veselas grupas';

  @override
  String whyArg1RepliedOrStayedQuiet(Object? arg1, Object? arg2) {
    return 'Kāpēc $arg1 atbildēja vai klusēja $arg2 grupās.';
  }

  @override
  String get windowsApp => 'Windows lietotne';

  @override
  String get windowsNt => 'logi nt';

  @override
  String get workAccount => 'Darba konts';

  @override
  String get workOnAProjectWithNeoagent =>
      'Strādājiet pie projekta ar NeoAgent';

  @override
  String workflowArg1(Object? arg1) {
    return 'Darbplūsma: $arg1';
  }

  @override
  String workingInArg1OnTheCloud(Object? arg1) {
    return 'Darbs $arg1 mākoņdatorā. NeoAgent lasa un rediģē failus un var palaist komandas un pārlūkprogrammu.';
  }

  @override
  String workingInTheBackgroundArg1(Object? arg1) {
    return 'Darbojas fonā: $arg1';
  }

  @override
  String get workspaceConfigurationAndAccountSecurityIn =>
      'Darbvietas konfigurācija un konta drošība vienuviet.';

  @override
  String get workspaceFiles => 'Darbvietas faili';

  @override
  String get workspaceModelsAndDiagnosticsControls =>
      'Darbvieta, modeļi un diagnostikas vadīklas.';

  @override
  String get workspaceOverrideMustBeAnAbsolute =>
      'Darbvietas ignorēšanai ir jābūt absolūtam ceļam.';

  @override
  String wroteArg1(Object? arg1) {
    return 'Uzrakstīja $arg1';
  }

  @override
  String get xaiOauth => 'xAI (OAuth)';

  @override
  String get xmlhttprequestError => 'xmlhttp pieprasījuma kļūda';

  @override
  String get yesterday => 'vakar';

  @override
  String get youAreInControl => 'Jūs kontrolējat';

  @override
  String get youCanFollowAlongOnThe => 'Varat sekot līdzi darbvirsmā.';

  @override
  String get youCanLeaveATeamAt =>
      'Jūs varat atstāt komandu jebkurā laikā; atkal tiek piemēroti jūsu iestatījumi.';

  @override
  String get youCanLeaveAtAnyTime =>
      'Jūs varat iziet jebkurā laikā no komandas lapas.';

  @override
  String get youDecideWhichToolsYourAgent =>
      'Jūs izlemjat, kurus rīkus jūsu aģents drīkst izmantot, sadaļā Iestatījumi › ';

  @override
  String get youDonTManageAnyoneYet =>
      'Jūs vēl nevienu nepārvaldāt. Tālāk izveidojiet uzaicinājuma saiti un ';

  @override
  String get youHaveUnsavedSettingsWhatWould =>
      'Jums ir nesaglabāti iestatījumi. Ko jūs vēlētos darīt?';

  @override
  String get youReOnYourOwnYou =>
      'Jūs esat viens pats: jūs izlemjat, kādus rīkus jūsu aģents drīkst izmantot. Ja ';

  @override
  String get yourAccountAndUsageOnA =>
      'jūsu konts — un lietojums modelī, kas nodrošināts ar jūsu atslēgu ';

  @override
  String get yourAccountHasBeenDeleted => 'Jūsu konts ir izdzēsts.';

  @override
  String get yourAgentWillBeAllowed => 'Jūsu aģentam būs atļauts:';

  @override
  String get yourAppsAndFilesAreSaved =>
      'Jūsu lietotnes un faili ir saglabāti.';

  @override
  String get yourAppsAndFilesRemainSaved =>
      'Jūsu lietotnes un faili paliek saglabāti.';

  @override
  String yourArg1Key(Object? arg1) {
    return 'Jūsu $arg1 atslēga';
  }

  @override
  String get yourAssistantLayerForCaptureContext =>
      'Jūsu palīgslānis tveršanai, kontekstam un darbībai.';

  @override
  String get yourComputerIsAsleep => 'Jūsu dators ir miega režīmā';

  @override
  String get yourComputerIsOff => 'Jūsu dators ir izslēgts';

  @override
  String get yourComputerIsReady => 'Jūsu dators ir gatavs';

  @override
  String get yourCurrentPasswordIsIncorrect =>
      'Jūsu pašreizējā parole nav pareiza.';

  @override
  String get yourData => 'Jūsu dati';

  @override
  String get yourDesktopIsReady => 'Jūsu darbvirsma ir gatava';

  @override
  String get yourLinuxComputer => 'Jūsu Linux dators';

  @override
  String get yourLocationIsNeverTrackedContinuously =>
      'Jūsu atrašanās vieta nekad netiek nepārtraukti izsekota vai saglabāta mūsu serveros. Mēs to izmantojam tikai lokāli, lai pārbaudītu atbilstību jūsu aktīvajām rutīnām.';

  @override
  String get yourManager => 'jūsu menedžeris';

  @override
  String get yourMattermostSiteUrlIfYou =>
      'Jūsu Mattermost vietnes URL, ja izmantojat REST API.';

  @override
  String get yourSessionExpiredOrWasNot =>
      'Jūsu sesija beidzās vai pārlūkprogramma to nesaglabāja. Lūdzu, pierakstieties vēlreiz.';

  @override
  String get yourSessionExpiredPleaseSignIn =>
      'Jūsu sesija beidzās. Lūdzu, pierakstieties vēlreiz.';

  @override
  String get yourUsernameOrPasswordIsIncorrect =>
      'Jūsu lietotājvārds vai parole ir nepareiza.';

  @override
  String get yubikeyMacbookTouchId => 'YubiKey, MacBook Touch ID,…';

  @override
  String get yubikeyOtp => 'YubiKey OTP';

  @override
  String get zaloPersonal => 'Zalo Personal';

  @override
  String get sectionOverview => 'Pārskats';

  @override
  String get sectionDiagnostics => 'Diagnostika';

  @override
  String get sectionVolume => 'Apjoms';

  @override
  String get sectionSession => 'Sesija';

  @override
  String get sectionDeliverable => 'Piegādājams';

  @override
  String get theLocalRuntimeHasNotWrittenA =>
      'Vietējais izpildlaiks vēl nav ierakstījis žurnālfailu.';

  @override
  String get thisComputer => 'Šis dators';

  @override
  String get betaInstallsTheNewestPrereleaseBackendExpect =>
      'Beta instalē jaunāko pirmsizlaides aizmugursistēmu. Gaidiet raupjas malas.';

  @override
  String get copiedFinalResponse => 'Nokopēta galīgā atbilde';

  @override
  String get theFinalResponseAppearsHereWhenThe =>
      'Šeit tiek parādīta galīgā atbilde, kad skrējiens ir beidzies.';

  @override
  String get waitingForTheFirstStep => 'Gaidot pirmo soli…';

  @override
  String get loadingPrompt => 'Notiek uzvednes ielāde…';

  @override
  String get noFinalResponseWasCapturedForThis =>
      'Šim skrējienam netika fiksēta galīgā atbilde.';

  @override
  String get readyToSignIn => 'Gatavs pierakstīties';

  @override
  String get sendASteeringUpdateOrNextUp =>
      'Sūtīt vadības atjauninājumu vai nākamo piezīmi par pašreizējo skrējienu...';

  @override
  String get noNetworkConnectionNeoagentWillReconnectWhen =>
      'Nav tīkla savienojuma. NeoAgent atjaunos savienojumu, kad ierīce atkal būs tiešsaistē.';

  @override
  String get appliedTheLatestSteeringUpdateToThe =>
      'Pašreizējam braucienam tika lietots jaunākais stūrēšanas atjauninājums.';

  @override
  String get preparingThePrivateVoiceSession =>
      'Notiek privātās balss sesijas sagatavošana…';

  @override
  String get preparingYourComputer => 'Datora sagatavošana';

  @override
  String get neoagentIsDownloadingAndPreparingTheSecure =>
      'NeoAgent lejupielādē un sagatavo drošo Linux sistēmu. Tas notiek tikai pirmo reizi.';

  @override
  String get moreFreeSpaceIsNeeded => 'Nepieciešams vairāk brīvas vietas';

  @override
  String get freeSomeDiskSpaceOnTheNeoagent =>
      'Atbrīvojiet vietu diskā NeoAgent resursdatorā un pēc tam mēģiniet vēlreiz. Jūsu esošie datora dati ir drošībā.';

  @override
  String get androidReady => 'Android gatavs';

  @override
  String get startingAndroid2 => 'Notiek Android palaišana…';

  @override
  String get androidStopped => 'Android apstājās';

  @override
  String get theFirstStartDownloadsTheAndroidSdk =>
      'Pirmajā palaišanas reizē tiek lejupielādēts Android SDK un sistēmas attēls, kas var ilgt vairākas minūtes.';

  @override
  String get androidIsStopped => 'Android ir apturēta';

  @override
  String get startTheManagedAndroidEnvironmentWhenYou =>
      'Sāciet pārvaldīto Android vidi, kad tā ir nepieciešama.';

  @override
  String get letNeoagentWorkOnThisComputer =>
      'Ļaujiet NeoAgent strādāt šajā datorā';

  @override
  String get firstTimeSetupIsInProgress => 'Notiek pirmā iestatīšana.';

  @override
  String get neoagentCanUseTheAccessYouAllow =>
      'NeoAgent var izmantot jūsu atļauto piekļuvi.';

  @override
  String get freeSomeHostStorageAndTryAgain =>
      'Atbrīvojiet daļu saimniekdatora krātuves un mēģiniet vēlreiz.';

  @override
  String get startWhenYouWantNeoagentToHelp =>
      'Sāciet, kad vēlaties, lai NeoAgent šeit palīdzētu.';

  @override
  String get systemPermissionMissing => 'Trūkst sistēmas atļaujas';

  @override
  String get connectingThisDevice => 'Šīs ierīces pievienošana';

  @override
  String get theSecureLocalConnectionIsBeingEstablished =>
      'Tiek izveidots drošs vietējais savienojums.';

  @override
  String get recordingYourDemonstration => 'Demonstrācijas ierakstīšana';

  @override
  String get noErrorsInTheRecentLog => 'Nesenajā žurnālā nav kļūdu.';

  @override
  String get loadingAccounts => 'Notiek kontu ielāde…';

  @override
  String get neverSignedIn => 'Nekad nav pierakstījies';

  @override
  String get emptyUsesTheServerDefault =>
      'Tukšs izmanto servera noklusējuma iestatījumus.';

  @override
  String get followTheSelectedSession => 'Sekojiet izvēlētajai sesijai';

  @override
  String get planModeInspectsOnlySwitchToAgent =>
      'Plānošanas režīms pārbauda tikai. Pārslēdzieties uz aģenta režīmu, lai ļautu NeoAgent rediģēt failus.';

  @override
  String get requiredToAddOrChangeYourAccount =>
      'Nepieciešams, lai pievienotu vai mainītu konta e-pasta adresi.';

  @override
  String get confirmNewPassword => 'Apstipriniet jauno paroli';

  @override
  String get passwordChanged => 'Parole mainīta.';

  @override
  String get thisRequestHasAlreadyBeenUsed =>
      'Šis pieprasījums jau ir izmantots.';

  @override
  String get thisRequestHasExpiredAskTheOther =>
      'Šis pieprasījums ir beidzies. Lūdziet otrai ierīcei ģenerēt jaunu kodu.';

  @override
  String get startQuickstart => 'Sāciet Quickstart';

  @override
  String get createYourAccount => 'Izveidojiet savu kontu';

  @override
  String get showWorkAsSummaries => 'Rādīt darbu kā kopsavilkumus';

  @override
  String get tokensUsedByTheLatestRun =>
      'Tokeni, kas izmantoti pēdējā palaišanā';

  @override
  String get listedTheWorkspaceRoot => 'Norādīja darbvietas sakni';

  @override
  String get addAnMcpServerOrInstallA =>
      'Lai sāktu, pievienojiet MCP serveri vai instalējiet prasmi.';

  @override
  String get setUp => 'Iestatīt';

  @override
  String get leaveBlankToKeepTheStoredValue =>
      'Atstājiet tukšu, lai saglabātu saglabāto vērtību';

  @override
  String get thisRemovesTheAddressForEveryAccount =>
      'Tādējādi tiek noņemta katra šī servera konta adrese.';

  @override
  String get justTalkYouCanInterruptAtAny =>
      'Vienkārši runājiet. Jūs varat pārtraukt jebkurā laikā. Pieskarieties, lai izslēgtu skaņu.';

  @override
  String get tapAgainWhenYouAreDone =>
      'Kad esat pabeidzis, pieskarieties vēlreiz.';

  @override
  String get workingOnATaskInTheBackground => 'Darbs pie uzdevuma fonā.';

  @override
  String get speechToSpeechWithTheSameMemory =>
      'Runas pārvēršana runā ar tādu pašu atmiņu, rīkiem un tērzēšanas vēsturi kā NeoAgent.';

  @override
  String get checkLink => 'Pārbaudiet saiti';

  @override
  String get yourAgentWillNotBeAllowedAny =>
      'Jūsu aģentam netiks atļauts neviens no kontrolētajiem rīkiem.';

  @override
  String get notYoursToChange => 'Jums nav jāmaina';

  @override
  String get setByYou => 'Jūsu iestatīts';

  @override
  String get noTools => 'Nav rīku';

  @override
  String get untitledLink => 'Saite bez nosaukuma';

  @override
  String get stopsWorkingAfterOnePersonRedeemsIt =>
      'Pārstāj darboties pēc tam, kad viena persona to izpērk.';

  @override
  String get theOperator => 'Operators';

  @override
  String get smartSelectorOn => 'Viedais atlasītājs ieslēgts';

  @override
  String get startASessionToBegin => 'Sāciet sesiju, lai sāktu';

  @override
  String get steerTheActiveRun => 'Vadi aktīvo skrējienu…';

  @override
  String get describeWhatToPlan => 'Aprakstiet, ko plānot…';

  @override
  String get stopDictation => 'Beidziet diktēt';

  @override
  String get messagesSteerTheCurrentRunSendStop =>
      'Ziņojumi vada pašreizējo palaišanu · ⌘↵ sūtīt · ⌘. stop';

  @override
  String get planModeInspectsOnlyNothingIsChanged =>
      'Plānošanas režīms pārbauda tikai; nekas netiek mainīts, kamēr neieviesīsit · ⌘↵ nosūtīt';

  @override
  String get agentEditsTheWorkspacePlanOnlyInspects =>
      'Aģents rediģē darbvietu. Plānojiet tikai pārbaudes.';

  @override
  String get defaultModel => 'Noklusējuma modelis';

  @override
  String get openingScanner => 'Notiek skenera atvēršana...';

  @override
  String get theAgentCanUseThisSkill => 'Aģents var izmantot šo prasmi.';

  @override
  String get allSelected => 'Visi atlasīti';

  @override
  String get addCoreMemoryEntry => 'Pievienojiet galvenās atmiņas ierakstu';

  @override
  String get channelId => 'Kanāla ID';

  @override
  String get aiCreatedAndUnspecifiedTasksUseThe =>
      'AI izveidotās un nenoteiktās rutīnas izmanto pašreizējo noklusējuma iestatījumu.';

  @override
  String get waitingForRunEvents => 'Gaidām skriešanas pasākumus...';

  @override
  String get hideSteps => 'Slēpt soļus';

  @override
  String get commitTheActiveLiveCapture =>
      'Veiciet aktīvo tiešraides uzņemšanu';

  @override
  String get stopCaptureAndSubmit => 'Pārtrauciet uztveršanu un iesniedziet';

  @override
  String get clickTheMicToStartSpeaking =>
      'Noklikšķiniet uz mikrofona, lai sāktu runāt';

  @override
  String get connectACustomEndpoint => 'Pievienojiet pielāgotu galapunktu';

  @override
  String get hostedProvider => 'mitinātais pakalpojumu sniedzējs.';

  @override
  String get muted => ' • izslēgts';

  @override
  String get addWhoCanMessage => 'Pievienojiet, kas var ziņot';

  @override
  String get joinsGroupConversations => 'Pievienojas grupas sarunām';

  @override
  String get label1PersonOrGroupAdded => 'Pievienota 1 persona vai grupa';

  @override
  String get inProgress => 'Notiek';

  @override
  String get taskTrigger => 'Rutīnas aktivizētājs';

  @override
  String get bearerToken => 'Uzrādītāja žetons';

  @override
  String get bearerToken2 => 'Uzrādītāja žetons';

  @override
  String get notRecorded => 'Nav ierakstīts';

  @override
  String get neverUsed => 'Nekad nav lietots';

  @override
  String get linkedRecently => 'Saistīts nesen';

  @override
  String get notUsedYet => 'Vēl nav lietots';

  @override
  String get oneOrMoreAccountsExpiredReconnectTo =>
      'Vienam vai vairākiem kontiem ir beidzies derīguma termiņš. Atkārtoti izveidojiet savienojumu, lai atjaunotu piekļuvi. Ja tas turpinās, iespējams, jūsu Google Cloud OAuth lietotne ir testēšanas režīmā — publicējiet to Google mākoņkonsoles sadaļā Production, lai iegūtu ilgstošus marķierus.';

  @override
  String get vaultConnectedAndAvailableAfterRestart =>
      'Vault ir pievienots un pieejams pēc restartēšanas';

  @override
  String get vaultConnectedForThisSession => 'Vault ir pievienots šai sesijai';

  @override
  String get connectAnotherAccount => 'Pievienojiet citu kontu';

  @override
  String get pasteReplacementLongLivedAccessToken =>
      'Ielīmējiet aizstājēju Ilgmūžīgas piekļuves marķieri';

  @override
  String get updateInstance => 'Atjaunināt gadījumu';

  @override
  String get pasteAReplacementToken => 'Ielīmējiet aizstājēju marķieri';

  @override
  String get replaceAccount => 'Aizstāt kontu';

  @override
  String get addAccount => 'Pievienot kontu';

  @override
  String get noSyncYet => 'Vēl nav sinhronizācijas';

  @override
  String get noNewData => 'Nav jaunu datu';

  @override
  String get syncOnceToSeedYourBackend =>
      'Sinhronizējiet vienreiz, lai sāktu savu aizmugursistēmu.';

  @override
  String get lastWindowEndIsUnknown => 'Pēdējais loga gals nav zināms.';

  @override
  String get lastNonEmptySync => 'Pēdējā sinhronizācija, kas nav tukša';

  @override
  String get stopTranscribe => 'Apturēt un pārrakstīt';

  @override
  String get steeringMode => 'Stūres režīms';

  @override
  String get noMessageText => 'Nav ziņojuma teksta';

  @override
  String get reconnectingToServer =>
      'Notiek atkārtota savienojuma izveide ar serveri…';

  @override
  String get signingIn => 'Notiek pierakstīšanās...';

  @override
  String get noGroupsFoundYet => 'Vēl nav atrasta neviena grupa';

  @override
  String get onForNewGroupsOnly => 'Ieslēgts tikai jaunām grupām';

  @override
  String get noGroupsInThisCategory => 'Šajā kategorijā nav grupu';

  @override
  String get groupOrChannel => 'Grupa vai kanāls';

  @override
  String get notesYouWriteToYourselfStartA =>
      'Piezīmes, kuras rakstāt sev, sāk skrējienu, un atbildes nonāk tajā pašā tērzēšanā. Atļaušanas saraksts šeit neattiecas.';

  @override
  String get needToReply => 'Vajag atbildēt';

  @override
  String get enter2faCode => 'Ievadiet 2FA kodu';

  @override
  String get openYourAuthenticatorAppAndEnterThe =>
      'Atveriet savu autentifikācijas lietotni un ievadiet pašreizējo NeoAgent kodu.';

  @override
  String get alreadyHaveAnAccountSignIn =>
      'Vai jums jau ir konts? Pierakstīties';

  @override
  String get serverOnThisComputer => 'Serveris šajā datorā';

  @override
  String get showQrCode => 'Rādīt QR kodu';

  @override
  String get createAnotherNeoagentAccount => 'Izveidojiet citu NeoAgent kontu.';

  @override
  String get canCoordinateDelegatedWork => 'Var koordinēt deleģēto darbu';

  @override
  String get theNeoagentRuntimeArchiveCouldNotBe =>
      'NeoAgent izpildlaika arhīvu nevarēja izvilkt.';

  @override
  String get theNeoagentRuntimeArchiveCouldNotBe2 =>
      'NeoAgent izpildlaika arhīvu nevarēja nolasīt.';

  @override
  String get theNeoagentRuntimeArchiveContainsAnUnsafe =>
      'NeoAgent izpildlaika arhīvā ir nedrošs ceļš.';

  @override
  String get theNeoagentRuntimeArchiveContainsAnUnsafe2 =>
      'NeoAgent izpildlaika arhīvā ir nedroša saite.';

  @override
  String get installingAppPackageOnThePhone =>
      'Notiek lietotņu pakotnes instalēšana tālrunī...';

  @override
  String get dragAndDropAApkOrApks =>
      'Velciet un nometiet .apk vai .apks failu šeit vai noklikšķiniet, lai pārlūkotu.';

  @override
  String get releaseToInstallThisPackage =>
      'Atlaidiet, lai instalētu šo pakotni';

  @override
  String get theSecurityKeyCouldNotBeUsed =>
      'Drošības atslēgu nevarēja izmantot.';

  @override
  String get connecting => 'Notiek savienojuma izveide…';

  @override
  String get changes => 'Izmaiņas';

  @override
  String get saving => 'Notiek saglabāšana...';

  @override
  String get earlier => 'Agrāk';

  @override
  String get monthJan => 'janvāris';

  @override
  String get monthFeb => 'febr';

  @override
  String get monthMar => 'marts';

  @override
  String get monthApr => 'apr';

  @override
  String get monthMay => 'maijā';

  @override
  String get monthJun => 'jūnijs';

  @override
  String get monthJul => 'jūl';

  @override
  String get monthAug => 'augusts';

  @override
  String get monthSep => 'sept';

  @override
  String get monthOct => 'okt';

  @override
  String get monthNov => 'nov';

  @override
  String get monthDec => 'decembris';

  @override
  String get steeringWord => 'Stūrēšana';

  @override
  String thisSwitchesTheBackendFromTheArg1(Object? arg1, Object? arg2) {
    return 'Tādējādi aizmugursistēma tiek pārslēgta no kanāla $arg1 uz kanālu $arg2.';
  }

  @override
  String arg1CookiesImported(Object? arg1) {
    return 'Importēti sīkfaili $arg1';
  }

  @override
  String arg1SAgo(Object? arg1) {
    return 'Pirms ${arg1}s';
  }

  @override
  String queuedSteeringArg1(Object? arg1) {
    return 'Rindas stūres iekārta: $arg1';
  }

  @override
  String theWebAppCouldNotReachThe(Object? arg1) {
    return 'Tīmekļa lietotne nevarēja sasniegt NeoAgent aizmugursistēmu.\n\n$arg1';
  }

  @override
  String theBrowserBlockedARequiredRequestBecause(Object? arg1) {
    return 'Pārlūkprogramma bloķēja nepieciešamo pieprasījumu satura drošības politikas dēļ.\n\n$arg1';
  }

  @override
  String arg1Of4Allowed(Object? arg1) {
    return '$arg1 no 4 atļauts';
  }

  @override
  String arg1WorkThroughTheTaskAsYou(Object? arg1) {
    return '$arg1 · Veiciet uzdevumu kā parasti.';
  }

  @override
  String changesArg1(Object? arg1) {
    return 'Izmaiņas · $arg1';
  }

  @override
  String thisDeviceArg12(Object? arg1) {
    return 'Šī ierīce · $arg1';
  }

  @override
  String limitReachedArg1(Object? arg1) {
    return 'Sasniegts ierobežojums$arg1';
  }

  @override
  String arg1RecoveryCodesAreStillAvailable(Object? arg1) {
    return '$arg1 atkopšanas kodi joprojām ir pieejami.';
  }

  @override
  String securityKeyArg1(Object? arg1) {
    return 'Drošības atslēga $arg1';
  }

  @override
  String arg1LastUsedArg2(Object? arg1, Object? arg2) {
    return '$arg1\nPēdējoreiz lietots: $arg2';
  }

  @override
  String workingInArg1OnThisDeviceNeoagent(Object? arg1) {
    return 'Darbs šajā ierīcē $arg1. NeoAgent tieši lasa un rediģē mapi un var palaist komandas, atvērt programmas un izmantot ekrānu.';
  }

  @override
  String workedForArg1(Object? arg1) {
    return 'Strādāja $arg1';
  }

  @override
  String allowedByArg1(Object? arg1) {
    return 'Atļāva $arg1';
  }

  @override
  String arg1InviteLinksFromArg2WereRevoked(Object? arg1, Object? arg2) {
    return '$arg1 uzaicinājuma saites no $arg2 tika atsauktas';
  }

  @override
  String addThePeopleAndGroupsArg1Should(Object? arg1) {
    return 'Pievienojiet personas un grupas, ar kurām $arg1 vajadzētu runāt';
  }

  @override
  String addThePeopleAndGroupsArg1Is(Object? arg1) {
    return 'Pievienojiet personas un grupas, ar kurām $arg1 drīkst runāt.';
  }

  @override
  String whereArg1Listens(Object? arg1) {
    return 'Kur klausās $arg1';
  }

  @override
  String arg1WatchesThesePlacesForMentionsAnyone(Object? arg1) {
    return '$arg1 skatās šīs vietas pieminēšanai. Ikviens var izlikt ziņas šeit, tāpēc tālāk norādītajiem lietotājiem joprojām ir nepieciešams viņu pašu apstiprinājums.';
  }

  @override
  String thesePeopleCanAskArg1WhereverThey(Object? arg1) {
    return 'Šie cilvēki var jautāt $arg1 jebkurā vietā, kur to atzīmē. Lomas tiek skaitītas tikai iepriekš norādītajās vietās.';
  }

  @override
  String onlyWhenArg1IsTagged(Object? arg1) {
    return 'Tikai tad, ja ir atzīmēts $arg1';
  }

  @override
  String onForAllArg1Groups(Object? arg1) {
    return 'Ieslēgts visām $arg1 grupām';
  }

  @override
  String arg1StillOnlyHearsPeopleAndGroups(Object? arg1) {
    return '$arg1 joprojām dzird tikai personas un grupas, kuras jau esat apstiprinājis. Tas tikai ļauj $arg1 pievienoties parastajai tērzēšanai, ne tikai atzīmēm un atbildēm.';
  }

  @override
  String arg1StillOnlyHearsPeopleAndGroups2(Object? arg1) {
    return '$arg1 joprojām dzird tikai personas un grupas, kuras jau esat apstiprinājis. Tas tikai izvēlas, kurai no šīm grupām tai pievienoties.';
  }

  @override
  String ifSomeoneTagsArg1OrRepliesArg1(Object? arg1) {
    return 'Ja kāds atzīmē $arg1 vai atbild, $arg1 vienmēr atbild. Ieslēdziet šo opciju, ja $arg1 vajadzētu piezvanīt arī parastajā grupas tērzēšanā.';
  }

  @override
  String newGroupsWillLetArg1JoinOrdinary(Object? arg1) {
    return 'Jaunās grupas ļaus $arg1 pievienoties parastai tērzēšanai ar apstiprinātām personām, līdz tās izslēgsiet.';
  }

  @override
  String newGroupsWillLetArg1JoinOrdinary2(Object? arg1) {
    return 'Jaunās grupas ļaus $arg1 pievienoties parastajai tērzēšanai, līdz tās izslēgsiet.';
  }

  @override
  String newGroupsStayQuietUnlessAnApproved(Object? arg1) {
    return 'Jaunās grupas paliek klusas, ja vien apstiprināta persona neatzīmē $arg1, līdz tās ieslēdzat.';
  }

  @override
  String onlyWhenAnApprovedPersonTagsArg1(Object? arg1) {
    return 'Tikai tad, ja apstiprināta persona atzīmē $arg1, ja vien neieslēdzat grupu';
  }

  @override
  String onlyWhenArg1IsTaggedUnlessYou(Object? arg1) {
    return 'Tikai tad, kad $arg1 ir atzīmēts, ja vien neieslēdzat grupu';
  }

  @override
  String arg1OfArg2GroupsJoinOrdinaryChat(Object? arg1, Object? arg2) {
    return '$arg1 no $arg2 grupām pievienojas parastai tērzēšanai ar apstiprinātiem cilvēkiem';
  }

  @override
  String thisDoesNotApproveNewPeopleTags(Object? arg1) {
    return 'Tas neapstiprina jaunus cilvēkus. Atzīmes un apstiprināto personu atbildes vienmēr saņem atbildi. Ieslēdziet grupu, ja $arg1 ir jāpievienojas arī parastajai tērzēšanai.';
  }

  @override
  String thisDoesNotApproveNewPeopleTurn(Object? arg1) {
    return 'Tas neapstiprina jaunus cilvēkus. Ieslēdziet grupu, ja $arg1 jāpievienojas parastai tērzēšanai ar personām, kuras jau esat apstiprinājis.';
  }

  @override
  String tagsAndRepliesAlwaysGetAResponse(Object? arg1) {
    return 'Atzīmes un atbildes vienmēr saņem atbildi. Ieslēdziet grupu, ja $arg1 ir jāpievienojas arī parastajai tērzēšanai.';
  }

  @override
  String arg1JoinsOrdinaryChatWithApprovedPeople(Object? arg1) {
    return '$arg1 pievienojas parastai tērzēšanai ar apstiprinātiem cilvēkiem';
  }

  @override
  String arg1CanJoinOrdinaryChat(Object? arg1) {
    return '$arg1 var pievienoties parastai tērzēšanai';
  }

  @override
  String arg1OnlyRepliesWhenAnApprovedPerson(Object? arg1) {
    return '$arg1 atbild tikai tad, kad apstiprināta persona to atzīmē';
  }

  @override
  String nothingExtraIsNeededConnectToStart(Object? arg1) {
    return 'Nekas papildus nav vajadzīgs. Izveidojiet savienojumu, lai sāktu lietot $arg1.';
  }

  @override
  String refreshesInArg1S(Object? arg1) {
    return 'Atsvaidzina ${arg1}s';
  }

  @override
  String registerWithArg1(Object? arg1) {
    return 'Reģistrējieties ar $arg1';
  }

  @override
  String noMemoriesLinkedToArg1(Object? arg1) {
    return 'Nav atmiņas, kas saistītas ar \"$arg1\".';
  }

  @override
  String arg1Default2(Object? arg1) {
    return '$arg1 (noklusējums)';
  }

  @override
  String arg1OnlyJoinsTheGroupsAndChannels(Object? arg1) {
    return '$arg1 pievienojas tikai tām grupām un kanāliem, ko pievienojat tālāk.';
  }

  @override
  String arg1IsRequiredToLocateNeoagentRuntime(Object? arg1) {
    return '$arg1 ir nepieciešams, lai atrastu NeoAgent izpildlaika datus.';
  }

  @override
  String truncatedPreviewArg1BytesTotal(Object? arg1) {
    return '...[saīsināts priekšskatījums, kopā $arg1 baiti]';
  }

  @override
  String artifactBoundedArg1BytesTotal(Object? arg1) {
    return '\n...[artefakts ierobežots, $arg1 baiti kopā]...\n';
  }

  @override
  String inArg1(Object? arg1) {
    return ' $arg1';
  }

  @override
  String get worldNews => 'Pasaules ziņas';

  @override
  String get runWhenNewWorldHeadlinesAppear =>
      'Palaist, kad parādās jauni pasaules virsraksti. Jūsu uzvedne izlemj, vai jums paziņot.';

  @override
  String get newsKeywordsOptional => 'Atslēgvārdi (neobligāti)';

  @override
  String get worldNewsSetup => 'Pasaules ziņu iestatīšana';

  @override
  String get connectWorldNewsWithGnews =>
      'Pievienojiet GNews API atslēgu (bezmaksas plāns pieejams vietnē gnews.io). Tas tiek glabāts šifrēts un izmantots, lai aptaujātu populārākos virsrakstus par World News aktivizētājiem.';

  @override
  String get gnewsApiKey => 'GNews API atslēga';

  @override
  String get pasteReplacementGnewsApiKey =>
      'Ielīmējiet nomaiņas GNews API atslēgu';

  @override
  String get leaveTheApiKeyEmptyToKeep =>
      'Atstājiet atslēgu tukšu, lai saglabātu pašlaik saglabāto atslēgu.';

  @override
  String get gnewsApiKeyIsRequired => 'Nepieciešama GNews API atslēga.';

  @override
  String get couldNotSaveWorldNewsSetup =>
      'Nevarēja saglabāt World News iestatījumu.';

  @override
  String get disconnectWorldNews => 'Atvienojiet World News';

  @override
  String get thisRemovesTheGnewsApiKey =>
      'Tādējādi tiek noņemta saglabātā GNews API atslēga. Pasaules ziņu aktivizētāji pārtrauks darboties, līdz atkal pievienosit atslēgu.';

  @override
  String get couldNotDisconnectWorldNews => 'Nevarēja atvienot World News.';

  @override
  String get systemOneModels => 'SystemOne modeļi';

  @override
  String get systemOneAuto => 'Auto';

  @override
  String get systemOneAutoPicksTheBestAvailable =>
      'Izvēlas labāko pieejamo SystemOne modeli';

  @override
  String get systemOneOffTheChatModelDecides =>
      'Tērzēšanas modelis pieņem šos lēmumus';

  @override
  String get systemOneModelsMakeTheBehindTheScenes =>
      'Lēmumu modeļi, kas veic aizkulišu zvanus sekundes daļā: grupas tērzēšanas pagriezieni un pārlūkprogrammas darbības. Jūsu tērzēšanas modelis joprojām raksta katru atbildi.';

  @override
  String get systemOneDecidesWhenToSpeakWhileIt =>
      'SystemOne modelis izlemj, kad runāt, kamēr tas ir ieslēgts; šis modelis ir rezerves variants.';

  @override
  String arg1ScoredBySystemOne(Object? arg1) {
    return '$arg1 ieguva SystemOne';
  }

  @override
  String get systemOneScoredThisMessageDirectlyNo =>
      'SystemOne tieši novērtēja šo ziņojumu. Netika izmantots neviens valodas modelis.';

  @override
  String get systemOneUnavailable => 'SystemOne nav pieejama';

  @override
  String get systemOneAdminAvailability =>
      'Lēmumu modeļu aģenti var izvēlēties sadaļā Iestatījumi › Modeļi. Šeit izslēgts modelis atstāj šo atlasītāju, un aģenti, kas to izvēlējās, atgriežas pie Automātiskā režīma. Kamēr jebkurš modelis ir izslēgts, tiek izslēgti arī SystemOne modeļi, kurus pakalpojumu sniedzēji pievieno vēlāk.';

  @override
  String get addATypesafeOrOpenrouterKey =>
      'Vēl nav neviena SystemOne modeļa. Sadaļā Providers pievienojiet atslēgu TypeSafe vai OpenRouter vai izvelciet lēmumu pieņemšanas modeli, piemēram, nimble Ollama 0.35 vai jaunākā versijā.';

  @override
  String get noSystemOneModelIsAvailableYet =>
      'Neviens SystemOne modelis vēl nav pieejams. Pievienojiet TypeSafe vai OpenRouter atslēgu sadaļā Iestatījumi › Modeļi › Atnesiet savu atslēgu vai izvelciet lēmumu pieņemšanas modeli, piemēram, nimble in Ollama.';

  @override
  String get systemoneDecisionModelsTypesafeOpenrouterOllama =>
      'systemone sistēma viena lēmuma modeļi jev typesafe openrouter ollama pieejamība iespējot atspējot';

  @override
  String get chatModels => 'Tērzēšanas modeļi';

  @override
  String get disabled => 'Atspējots';

  @override
  String get enableShown => 'Iespējot parādīto';

  @override
  String get disableShown => 'Parādīts atspējots';

  @override
  String get expandAll => 'Izvērst visu';

  @override
  String get collapseAll => 'Sakļaut visu';

  @override
  String arg1UnsavedChanges(Object? arg1) {
    return '$arg1 nesaglabātās izmaiņas';
  }

  @override
  String get settingsScopeAllAgents => 'Visi aģenti';

  @override
  String get settingsScopeAgent => 'Šis aģents';

  @override
  String get settingsScopeApp => 'App';

  @override
  String get settingsScopeAccountHint => 'Tas pats visur, kur pierakstāties';

  @override
  String get settingsScopeAllAgentsHint => 'Kopīgojuši visi jūsu aģenti';

  @override
  String get settingsAppliesTo => 'Attiecas uz';

  @override
  String get settingsSaving => 'Notiek saglabāšana…';

  @override
  String get settingsSavedAutomatically =>
      'Izmaiņas tiek saglabātas automātiski';

  @override
  String get settingsSearchHint => 'Meklēt visus iestatījumus';

  @override
  String get settingsPageProfile => 'Profils';

  @override
  String get settingsPageSecurity => 'Pierakstīšanās un drošība';

  @override
  String get settingsPageUsage => 'Lietošana';

  @override
  String get settingsPagePermissions => 'Atļaujas';

  @override
  String get settingsPageComputer => 'Datori / Tālruņi';

  @override
  String get settingsPageBehavior => 'Uzvedība';

  @override
  String get settingsPageSystem => 'Sistēma';

  @override
  String get settingsPagePlatforms => 'Platformas';

  @override
  String get settingsPageProfileDescription =>
      'Jūsu vārds un e-pasts, jūsu datu kopija un izrakstīšanās.';

  @override
  String get settingsPageSecurityDescription =>
      'Parole, divu faktoru autentifikācija, drošības atslēgas un vieta, kur esat pierakstījies.';

  @override
  String get settingsPageUsageDescription =>
      'Jūsu ierobežojumi un pilnvaru tēriņi — viss vienuviet.';

  @override
  String get settingsPageAgentsDescription =>
      'Izveidojiet aģentus un izvēlieties, kurš no tiem atbild pēc noklusējuma.';

  @override
  String get settingsPagePermissionsDescription =>
      'Ko jūsu aģenti var darīt, jums iepriekš nejautājot.';

  @override
  String get settingsPageComputerDescription =>
      'Datori un tālruņi, kuros strādā jūsu aģenti, un vietnes, kuras viņi var lasīt jūsu vārdā.';

  @override
  String get settingsPageModelsDescription =>
      'Kādus modeļus šis aģents izmanto, un API atslēgas, kas par tiem maksā.';

  @override
  String get settingsPageBehaviorDescription =>
      'Kā šis aģents runā un kā tas lasa grupas tērzēšanu.';

  @override
  String get settingsPageVoiceDescription =>
      'Tiešraides zvani, diktēšana un mutiskas atbildes šim aģentam.';

  @override
  String get settingsPageMessagingDescription =>
      'Kur cilvēki var sasniegt šo aģentu un kā tas darbojas tērzēšanā.';

  @override
  String get settingsPageGeneralDescription =>
      'Izskats, valoda, laika josla un šīs lietotnes darbība fonā.';

  @override
  String get settingsPageSystemDescription =>
      'Serveris, ko izmanto šis logs, serveris, kas atrodas šajā datorā, un lietotņu atjauninājumi.';

  @override
  String get settingsYourAgents => 'Jūsu aģenti';

  @override
  String get settingsChatModel => 'Tērzēšanas modelis';

  @override
  String get settingsChatModelDescription => 'Atbild uz jūsu ziņām.';

  @override
  String get settingsSubAgentModel => 'Apakšaģenta modelis';

  @override
  String get settingsSubAgentModelDescription =>
      'Veic uzdevuma laikā nodoto darbu.';

  @override
  String get settingsDefaultModels => 'Noklusējuma modeļi';

  @override
  String get settingsDefaultModelsDescription =>
      'Izmanto ikreiz, kad tērzēšanai vai rutīnai nav izvēlēts savs modelis.';

  @override
  String get settingsModelPool => 'Modeļa baseins';

  @override
  String get settingsApiKeysDescription =>
      'Šim aģentam izmantojiet savas atslēgas vai galapunktu. Atslēgas ir šifrētas un nekad vairs netiek rādītas.';

  @override
  String get settingsPersona => 'Persona';

  @override
  String get settingsFineTuning => 'Precīza regulēšana';

  @override
  String get settingsFineTuningDescription =>
      'Reti vajag. Noklusējuma iestatījumi ir piemēroti lielākajai daļai tērzēšanas sarunu.';

  @override
  String get settingsShow => 'Rādīt';

  @override
  String get settingsHide => 'Slēpt';

  @override
  String get settingsMinimumContribution => 'Minimālā iemaksas vērtība';

  @override
  String get settingsBatchWindow => 'Telpas paketes logs';

  @override
  String get settingsBatchWindowDescription =>
      'Tik ilgi jāgaida, lai ātros ziņojumus uztvertu kā vienu pagriezienu.';

  @override
  String get settingsHandsFree => 'Brīvroku režīms';

  @override
  String get settingsHandsFreeDescription =>
      'Runājiet brīvi un pārtrauciet jebkurā laikā.';

  @override
  String get settingsPushToTalkDescription =>
      'Turiet, lai runātu, atlaidiet, lai nosūtītu.';

  @override
  String get settingsLiveVoice => 'Dzīvā balss';

  @override
  String get settingsChannels => 'Kanāli';

  @override
  String get settingsGroupChats => 'Grupas tērzēšanas sarunās';

  @override
  String get settingsGroupChatsDescription =>
      'Kā šis aģents darbojas grupās katrā kanālā.';

  @override
  String get settingsGroupChatsDisabled =>
      'Lai tos mainītu, sadaļā Uzvedība ieslēdziet uzvedības moduļus.';

  @override
  String get settingsParticipationAutomatic => 'Automātiski';

  @override
  String get settingsParticipationMentionOnly => 'Tikai pieminēt';

  @override
  String get settingsParticipationAutomaticDescription =>
      'Izlasa telpu un pievienojas, kad tai ir kaut kas noderīgs, ko pievienot.';

  @override
  String get settingsParticipationMentionOnlyDescription =>
      'Atbild tikai tad, kad tiek minēts vai atbildēts.';

  @override
  String get settingsParticipationAlwaysDescription =>
      'Atbild uz katru ziņojumu.';

  @override
  String get settingsDeliveryNaturalDescription =>
      'Sadala garākas atbildes īsziņās, kā to darītu persona.';

  @override
  String get settingsDeliverySingleDescription =>
      'Katru atbildi nosūta kā vienu ziņojumu.';

  @override
  String get settingsComputerStatus => 'Statuss';

  @override
  String get settingsTest => 'Pārbaude';

  @override
  String get settingsAppearance => 'Izskats';

  @override
  String get settingsTheme => 'Tēma';

  @override
  String get settingsThemeSystem => 'Sistēma';

  @override
  String get settingsThemeLight => 'Gaišs';

  @override
  String get settingsThemeDark => 'Tumšs';

  @override
  String get settingsFestiveThemes => 'Festive themes';

  @override
  String get settingsFestiveThemesDescription =>
      'Show subtle seasonal effects during holidays and winter.';

  @override
  String get settingsCloseWindow => 'Kad aizverat logu';

  @override
  String get settingsCloseAsk => 'Jautājiet';

  @override
  String get settingsCloseKeepRunningDescription =>
      'NeoAgent turpina darboties fonā un ir sasniedzams.';

  @override
  String get settingsCloseQuitDescription => 'NeoAgent pilnībā izslēdzas.';

  @override
  String get settingsPhoneTriggers => 'Tālruņa aktivizētāji';

  @override
  String get settingsPhoneTriggersDescription =>
      'Signāli, ko šis tālrunis sūta jūsu aģentiem, lai rutīnas varētu uz tiem reaģēt.';

  @override
  String get settingsLocationTriggers => 'Atrašanās vietas aktivizētāji';

  @override
  String get settingsLocationTriggersDescription =>
      'Ik pēc dažām minūtēm pārbauda jūsu aptuveno atrašanās vietu salīdzinājumā ar vietām, kuras uzrauga jūsu rutīnas.';

  @override
  String get settingsNotificationTriggers => 'Paziņojumu aktivizētāji';

  @override
  String get settingsNotificationTriggersDescription =>
      'Pārsūta paziņojumus no citām šī tālruņa lietotnēm jūsu aģentiem.';

  @override
  String get settingsSetup => 'Iestatīšana';

  @override
  String get settingsOnboarding => 'Uzņemšana';

  @override
  String get settingsOnboardingDescription =>
      'Vēlreiz veiciet pirmās darbības iestatīšanu. Nekas, ko iestatījāt, netiek zaudēts.';

  @override
  String get settingsUsernameDescription =>
      'Izmantota, lai pierakstītos. To nevar mainīt.';

  @override
  String get settingsExport => 'Eksportēt';

  @override
  String get settingsSignOutDescription => 'Izraksta jūs tikai šajā ierīcē.';

  @override
  String get settingsDeleteAccountDescription =>
      'Dzēš jūsu kontu, aģentus, atmiņu un iestatījumus. Šo darbību nevar atsaukt.';

  @override
  String get settingsTokenUsage => 'Token izmantošana';

  @override
  String settingsSearchNoMatch(String query) {
    return 'Neviens iestatījums neatbilst “$query”.';
  }

  @override
  String settingsSearchResultCount(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count rezultāti',
      one: '$count rezultāts',
    );
    return '$_temp0';
  }

  @override
  String get settingsAdvancedModels => 'Papildu modeļa iestatījumi';

  @override
  String get settingsAdvancedModelsDescription =>
      'Pēc izvēles. Piespraust modeli viena veida darbam; tas pārņem ikreiz, kad aģents izmanto šos rīkus. Viss, kas atstāts pēc noklusējuma, atbilst tērzēšanas modelim.';

  @override
  String get settingsTaskModelDefault => 'Noklusējums';

  @override
  String get settingsTaskModelDefaultSubtitle => 'Sekojiet tērzēšanas modelim';

  @override
  String get settingsTaskModelCoding => 'Kodēšana';

  @override
  String get settingsTaskModelCodingDescription =>
      'Koda rakstīšana, rediģēšana un atkļūdošana.';

  @override
  String get settingsTaskModelComputerUse => 'Datora lietošana';

  @override
  String get settingsTaskModelComputerUseDescription =>
      'Pārlūkprogrammas un darbvirsmas vadīšana.';

  @override
  String get settingsTaskModelAndroidUse => 'Android lietošana';

  @override
  String get settingsTaskModelAndroidUseDescription =>
      'Lietotņu darbība Android ierīcē vai emulatorā.';

  @override
  String get settingsTaskModelResearch => 'Pētījumi';

  @override
  String get settingsTaskModelResearchDescription =>
      'Avotu meklēšana, lasīšana un apkopošana.';

  @override
  String get sandboxName => 'NeoRouter smilšu kaste';

  @override
  String sandboxResources(String cpu, String memory) {
    return '$cpu CPU · $memory GB RAM';
  }

  @override
  String sandboxDeletedWhenIdle(int minutes) {
    return 'tiek dzēsta pēc $minutes min dīkstāves';
  }

  @override
  String get sandboxStarting => 'Startē…';

  @override
  String get sandboxFailed => 'Smilšu kastes kļūda';

  @override
  String get sandboxNotCreated => 'Tiek izveidota ar pirmo komandu';

  @override
  String get sandboxOff =>
      'Smilšu kastes NeoRouter ir izslēgtas. Ieslēdziet tās tur, sadaļā Extensions.';

  @override
  String get sandboxNotAllowed =>
      'NeoAgent atslēga vēl nedrīkst izmantot smilšu kastes. Atļaujiet tās NeoAgent NeoRouter sadaļā API atslēgas.';

  @override
  String get sandboxUnsupported =>
      'Šim NeoRouter nav smilšu kastu. Lai tās izmantotu, atjauniniet to.';

  @override
  String get sandboxAvailable => 'Pieejama';

  @override
  String get sandboxAgentActive => 'Aģents aktīvs';

  @override
  String get sandboxStopTitle => 'Vai apturēt smilšu kasti?';

  @override
  String get sandboxStopBody =>
      'Smilšu kaste un tās faili tiks dzēsti. Nākamā komanda izveido jaunu.';

  @override
  String get sandboxSetUp => 'Iestatīt NeoRouter smilšu kasti';

  @override
  String get sandboxNoScreen =>
      'Smilšu kastes izpilda tikai komandas un failus; ekrāna nav.';

  @override
  String get endpointApiMode => 'API veids';

  @override
  String get endpointApiModeAuto => 'Noteikt automātiski';

  @override
  String endpointConnected(int ms, int count) {
    return 'Savienots $ms ms laikā · modeļi: $count';
  }

  @override
  String endpointDetected(String mode) {
    return 'Noteikts: $mode';
  }

  @override
  String get endpointUseForNewChats => 'Izmantot jaunām tērzēšanām';

  @override
  String get endpointUseForNewChatsHelp =>
      'Jaunās tērzēšanas sākas ar šo modeli.';

  @override
  String get endpointAdvanced => 'Papildu';

  @override
  String get endpointContextWindow => 'Konteksta logs (marķieri)';

  @override
  String get endpointContextWindowHelp =>
      'Atstājiet tukšu, lai izmantotu modeļa norādīto vērtību.';

  @override
  String get settingsBackgroundModelsDescription =>
      'Darbs ap izpildi. Pēc noklusējuma izmanto izpildes modeli.';

  @override
  String get settingsTaskModelCompaction => 'Konteksta saspiešana';

  @override
  String get settingsTaskModelCompactionDescription =>
      'Garu sarunu apkopošana, lai tās ietilptu konteksta logā.';

  @override
  String get settingsTaskModelMemory => 'Atmiņa';

  @override
  String get settingsTaskModelMemoryDescription =>
      'Noteikšana, ko atcerēties pēc katras tērzēšanas.';

  @override
  String get settingsTaskModelVision => 'Redze';

  @override
  String get settingsTaskModelVisionDescription =>
      'Attēlu un ekrānuzņēmumu aprakstīšana.';

  @override
  String get knowledgeGraphHint =>
      'Jūsu visbiežāk pieminētās entītijas, kas iekrāsotas pēc kopas. Līnijas savieno entītijas, kas parādās tajās pašās atmiņās. Pieskarieties vienam, lai redzētu tās saites un atmiņas; velciet, lai panoramētu, savelciet vai Ctrl/⌘ - ritiniet, lai tuvinātu.';

  @override
  String get linkedEntities => 'Saistītās entītijas';

  @override
  String get noLinkedEntities => 'Vēl nav saistīts ar citām entītijām.';

  @override
  String mentionsArg1(int arg1) {
    return '$arg1 min';
  }

  @override
  String get entityKindConcept => 'Koncepcija';

  @override
  String get entityKindDomain => 'Domēns';

  @override
  String get entityKindEmail => 'E-pasts';

  @override
  String get entityKindLink => 'Saite';

  @override
  String get entityKindFile => 'Fails';

  @override
  String get entityKindAcronym => 'Akronīms';

  @override
  String get entityKindIdentifier => 'Identifikators';

  @override
  String get entityKindVersion => 'Versija';

  @override
  String get openFullscreen => 'Atvērt pilnekrāna režīmu';

  @override
  String get zoomIn => 'Pietuvināt';

  @override
  String get zoomOut => 'Tālināt';

  @override
  String get searchEntities => 'Atrodiet entītiju';

  @override
  String get incomingCall => 'Ienākošais zvans';

  @override
  String get answerCall => 'Atbilde';

  @override
  String get callMeLater => 'Zvaniet man vēlāk';

  @override
  String get callingEllipsis => 'Zvana…';

  @override
  String get reconnectingCall => 'Notiek savienojuma atjaunošana';

  @override
  String get agentWorking => 'Darbojas';

  @override
  String get micMuted => 'Izslēgts';

  @override
  String get speakerphone => 'Skaļrunis';

  @override
  String get muteMic => 'Izslēgt skaņu';

  @override
  String get unmuteMic => 'Ieslēgt skaņu';

  @override
  String get releaseToSend => 'Atlaidiet, lai nosūtītu';

  @override
  String get callEnded => 'Zvans beidzās';

  @override
  String get openConversation => 'Atvērt sarunu';

  @override
  String get callBack => 'Atzvanīt';

  @override
  String get letCallsReachYou => 'Ļaujiet zvaniem jūs sasniegt';

  @override
  String get callPermissionsIntro =>
      'Jūsu aģenti var jums piezvanīt. Lai zvanītu kā tālruņa zvans, kamēr NeoAgent darbojas fonā vai tālrunis ir bloķēts, tam ir nepieciešami šie.';

  @override
  String get showOverOtherApps => 'Rādīt pāri citām lietotnēm';

  @override
  String get showOverOtherAppsDetail =>
      'Atver zvana ekrānu, lai kur jūs atrastos.';

  @override
  String get fullScreenCalls => 'Pilnekrāna zvani';

  @override
  String get fullScreenCallsDetail => 'Zvani virs bloķēšanas ekrāna.';

  @override
  String get unrestrictedBattery => 'Neierobežots akumulators';

  @override
  String get unrestrictedBatteryDetail =>
      'Saglabā NeoAgent savienojumu, lai pienāk zvani.';

  @override
  String get permissionAllowed => 'Atļauts';

  @override
  String get triggerSectionCalendar => 'Kalendārs';

  @override
  String get triggerSectionFiles => 'Faili un dokumenti';

  @override
  String get triggerSectionHome => 'Mājas un mediji';

  @override
  String get triggerSectionDevices => 'Ierīces un vietas';

  @override
  String get triggerSectionTasks => 'Rutīnas';

  @override
  String get messagingMemberJoined => 'Biedrs pievienojās';

  @override
  String get runWhenSomeoneJoinsAServerOrGroup =>
      'Palaist, kad kāds pievienojas Discord serverim, Telegram vai WhatsApp grupai, Slack kanālam vai Matrix telpai.';

  @override
  String get messagingMemberLeft => 'Biedrs aizgāja';

  @override
  String get runWhenSomeoneLeavesAServerOrGroup =>
      'Palaist, kad kāds atstāj Discord serveri, Telegram vai WhatsApp grupu, Slack kanālu vai Matrix istabu.';

  @override
  String get messagingReactionAdded => 'Pievienota reakcija';

  @override
  String get runWhenSomeoneReactsInAPrivateChat =>
      'Palaist, kad atļautā persona reaģē uz ziņojumu privātā tērzēšanā.';

  @override
  String get messagingPlatformDisconnected => 'Ziņojumapmaiņa ir atvienota';

  @override
  String get runWhenAMessagingConnectionNeedsYou =>
      'Palaist, kad ziņojumapmaiņas savienojums tiek pārtraukts un jums ir nepieciešams, piemēram, pēc atteikšanās.';

  @override
  String get googleCalendarEventStarting => 'Sākas Google kalendāra pasākums';

  @override
  String get googleCalendarEventCreated =>
      'Google kalendāra pasākums ir izveidots';

  @override
  String get runWhenANewGoogleCalendarEventAppears =>
      'Palaist, kad parādās jauns notikums vai ielūgums.';

  @override
  String get outlookCalendarEventStarting => 'Sākas Outlook kalendāra notikums';

  @override
  String get nextcloudCalendarEventStarting =>
      'Sākas Nextcloud kalendāra pasākums';

  @override
  String get runMinutesBeforeEachEvent =>
      'Pirms katra pasākuma palaidiet noteiktu minūšu skaitu.';

  @override
  String get googleDriveFileAdded => 'Pievienots Google diska fails';

  @override
  String get runWhenAFileIsAddedToDrive =>
      'Palaist, kad fails tiek pievienots Diskam vai tajā esošajai mapei.';

  @override
  String get googleSheetsRowAdded => 'Pievienota Google izklājlapu rinda';

  @override
  String get runWhenRowsAreAddedToASheet =>
      'Palaist, kad lapā parādās jaunas rindas.';

  @override
  String get onedriveFileAdded => 'OneDrive fails ir pievienots';

  @override
  String get runWhenAFileIsAddedToOnedrive =>
      'Palaist, kad fails tiek pievienots OneDrive mapei.';

  @override
  String get nextcloudFileAdded => 'Pievienots Nextcloud fails';

  @override
  String get runWhenAFileIsAddedToNextcloud =>
      'Palaist, kad fails tiek pievienots mapei Nextcloud.';

  @override
  String get nextcloudShareReceived => 'Ar jums kopīgots Nextcloud fails';

  @override
  String get runWhenSomeoneSharesWithYouOnNextcloud =>
      'Palaist, kad kāds ar jums koplieto failu vai mapi.';

  @override
  String get notionItemAdded => 'Pievienots jēdzienu datu bāzes vienums';

  @override
  String get runWhenAnItemIsAddedToANotionDatabase =>
      'Palaist, kad vienums tiek pievienots Notion datu bāzei.';

  @override
  String get notionItemUpdated => 'Jēdzienu datu bāzes vienums ir atjaunināts';

  @override
  String get runWhenANotionDatabaseItemChanges =>
      'Palaist, kad tiek mainīts vienums Notion datubāzē.';

  @override
  String get trelloCardEnteredList => 'Trello karte pievienota sarakstam';

  @override
  String get runWhenACardIsCreatedInOrMovedIntoAList =>
      'Palaist, kad kartīte ir izveidota vai pārvietota sarakstā.';

  @override
  String get figmaCommentAdded => 'Pievienots Figma komentārs';

  @override
  String get runWhenSomeoneCommentsOnAFigmaFile =>
      'Palaist, kad kāds komentē Figma failu.';

  @override
  String get githubPrOpened => 'GitHub izvilkšanas pieprasījums ir atvērts';

  @override
  String get runWhenANewPullRequestIsOpened =>
      'Palaist, kad repozitorijā tiek atvērts jauns izvilkšanas pieprasījums.';

  @override
  String get githubWorkflowRunFailed =>
      'GitHub darbplūsmas palaišana neizdevās';

  @override
  String get runWhenAGithubActionsRunFails =>
      'Palaist, kad GitHub darbību izpilde neizdodas.';

  @override
  String get githubCommitPushed => 'GitHub apņemšanās ir nospiesta';

  @override
  String get runWhenNewCommitsReachABranch =>
      'Palaist, kad jaunas saistības sasniedz filiāli.';

  @override
  String get mcpServerFailed => 'MCP serveris neizdevās';

  @override
  String get runWhenAWorkingMcpServerFails =>
      'Palaist, kad MCP serveris, kas darbojās, neizdodas vai ir nepieciešams pierakstīties.';

  @override
  String get homeAssistantStateChanged => 'Mājas palīga statuss ir mainīts';

  @override
  String get runWhenAHomeAssistantEntityChanges =>
      'Palaist, kad entītija mainās, sasniedz stāvokli vai šķērso vērtību.';

  @override
  String get spotifyTrackChanged => 'Spotify celiņš mainīts';

  @override
  String get runWhenADifferentTrackStartsPlaying =>
      'Palaist, kad tiek atskaņots cits celiņš.';

  @override
  String get neorecallDailySummaryReady =>
      'NeoRecall dienas kopsavilkums ir gatavs';

  @override
  String get runWhenADaysSummaryIsFinal =>
      'Palaist, kad dienas kopsavilkums ir galīgs.';

  @override
  String get neorecallConversationRecorded => 'NeoRecall saruna ierakstīta';

  @override
  String get runWhenARecordedConversationEnds =>
      'Palaist, kad beidzas ierakstītā saruna.';

  @override
  String get geofenceTrigger => 'Ģeožoga atrašanās vieta';

  @override
  String get runWhenYourPhoneArrivesOrLeaves =>
      'Skrieniet, kad tālrunis pienāk vietā vai atstāj to. Nepieciešama atrašanās vietas izsekošana tālrunī.';

  @override
  String get healthMetricRecorded => 'Reģistrēts veselības rādītājs';

  @override
  String get runWhenAHealthReadingArrives =>
      'Palaist, kad tiek saņemts sinhronizēts stāvokļa rādījums, pēc izvēles virs vai zem vērtības.';

  @override
  String get wearableConnectionChanged => 'Valkājams pievienots vai atvienots';

  @override
  String get runWhenYourWearableConnectsOrDisconnects =>
      'Palaist, kad jūsu valkājamais savienojums tiek izveidots vai atvienots.';

  @override
  String get taskRunFinished => 'Vēl viena rutīna pabeigta';

  @override
  String get runWhenAnotherTaskFinishes =>
      'Palaist pēc tam, kad cita rutīna ir pabeigta, izdodas vai neizdodas.';

  @override
  String get appPackageOptional => 'Lietotņu pakotne (pēc izvēles)';

  @override
  String get appPackageHelper => 'Piemēram, com.whatsapp';

  @override
  String get anyPlatform => 'Jebkura platforma';

  @override
  String get spaceIdOptional =>
      'Servera, grupas, kanāla vai telpas ID (pēc izvēles)';

  @override
  String get spaceIdHelper => 'Tukši pulksteņi, kuros atrodas robots.';

  @override
  String get emojiOptional => 'Emocijzīmes (neobligāti)';

  @override
  String get chatIdOptional => 'Tērzēšanas ID (neobligāti)';

  @override
  String get platformOptional => 'Platforma (pēc izvēles)';

  @override
  String get platformOptionalHelper =>
      'Piemēram, whatsapp. Tukši pulksteņi visi.';

  @override
  String get minutesBefore => 'Minūtes iepriekš';

  @override
  String get calendarIdOptional => 'Kalendāra ID (neobligāti)';

  @override
  String get calendarIdHelper => 'Tukšs izmanto jūsu primāro kalendāru.';

  @override
  String get invitesOnly => 'Tikai ielūgumi no citiem';

  @override
  String get nextcloudCalendarPath => 'Kalendārs';

  @override
  String get nextcloudCalendarPathHelper =>
      'Tās nosaukums Nextcloud kalendāru sarakstā, piemēram, personisks';

  @override
  String get folderIdOptionalHelperDrive => 'Tukši pulksteņi visam Diskam.';

  @override
  String get folderIdOptionalHelperOnedrive => 'Tukšs skatās saknes mapi.';

  @override
  String get driveFolderIdOptional => 'Mapes ID (pēc izvēles)';

  @override
  String get spreadsheetId => 'Izklājlapas ID';

  @override
  String get sheetRange => 'Diapazons';

  @override
  String get sheetRangeHelper => 'Tabulas kolonnas, piemēram, Sheet1!A:E';

  @override
  String get folderPathOptional => 'Mapes ceļš (pēc izvēles)';

  @override
  String get folderPathHelper => 'Piemēram, dokumenti';

  @override
  String get notionDatabaseId => 'Datu bāzes ID';

  @override
  String get trelloListId => 'Saraksta ID';

  @override
  String get figmaFileKey => 'Faila atslēga';

  @override
  String get figmaFileKeyHelper => 'No faila saites: figma.com/file/<key>/…';

  @override
  String get githubRepository => 'Repozitorijs';

  @override
  String get workflowOptional => 'Darbplūsma (neobligāti)';

  @override
  String get workflowHelper => 'Faila nosaukums, piemēram, ci.yml';

  @override
  String get branchOptional => 'Filiāle (pēc izvēles)';

  @override
  String get branchHelper => 'Tukšs izmanto noklusējuma filiāli.';

  @override
  String get mcpServerIdOptional => 'MCP servera ID (pēc izvēles)';

  @override
  String get entityId => 'Entītijas ID';

  @override
  String get entityIdHelper => 'Piemēram, binary_sensor.front_door';

  @override
  String get targetStateOptional => 'Mērķa stāvoklis (neobligāti)';

  @override
  String get targetStateHelper => 'Piemēram uz';

  @override
  String get aboveOptional => 'Iepriekš (pēc izvēles)';

  @override
  String get belowOptional => 'Zemāk (pēc izvēles)';

  @override
  String get placeName => 'Vietas nosaukums';

  @override
  String get latitude => 'Platums';

  @override
  String get longitude => 'Garums';

  @override
  String get radiusMeters => 'Rādiuss metros';

  @override
  String get geofenceTransition => 'Kad';

  @override
  String get arriving => 'Ierašanās';

  @override
  String get leaving => 'Aizbraukšana';

  @override
  String get healthMetric => 'Veselības metrika';

  @override
  String get healthMetricHelper =>
      'Piemēram, sirdsdarbības ātrums, soļi, svars';

  @override
  String get wearableTransition => 'Kad valkājamas';

  @override
  String get wearableConnects => 'Savieno';

  @override
  String get wearableDisconnects => 'Atvienojas';

  @override
  String get sourceTask => 'Pēc rutīnas';

  @override
  String get taskOutcome => 'Rezultāts';

  @override
  String get anyOutcome => 'Jebkurš rezultāts';

  @override
  String get succeeded => 'Izdevās';

  @override
  String fieldMissingOrInvalidArg1(Object? arg1) {
    return '$arg1 trūkst vai tas nav derīgs.';
  }

  @override
  String get triggerSectionMessaging => 'Ziņapmaiņa';

  @override
  String get triggerSectionDeveloper => 'Izstrādātājs';

  @override
  String get triggerSectionMemory => 'Atmiņa';

  @override
  String get triggerSectionNews => 'Jaunumi';

  @override
  String get triggerSectionSystem => 'Sistēma';

  @override
  String get searchTriggersHint =>
      'Meklējiet aktivizētājus, lietotnes vai notikumus';

  @override
  String get noTriggersMatch =>
      'Neviens aktivizētājs neatbilst jūsu meklēšanas vaicājumam.';

  @override
  String get triggerAccountMissing => 'Vēl nav konta';

  @override
  String get pickTriggerKeyboardHint => 'Enter izvēlas pirmo rezultātu';

  @override
  String triggerResultCountArg1(Object? arg1) {
    return '$arg1 trigeri';
  }

  @override
  String get addFromSkillsSh => 'Pievienot no skill.sh';

  @override
  String get skillsShHint =>
      'Meklējiet iepriekš, lai atrastu prasmes vietnē skill.sh, vai ielīmējiet saiti skill.sh vai komandu \"npx skills add\".';

  @override
  String get noSkillsShMatches =>
      'Šim meklēšanas vaicājumam neatbilst neviena skill.sh prasme.';

  @override
  String get installingSkill => 'Notiek instalēšana…';

  @override
  String skillsShInstallsArg1(Object? arg1) {
    return '$arg1 instalēšana';
  }

  @override
  String get authVerify => 'Pārbaudīt';

  @override
  String get authCreateAccount => 'Izveidot kontu';

  @override
  String get authNewInviteLink => 'Jauna uzaicinājuma saite';

  @override
  String get authShowPassword => 'Rādīt paroli';

  @override
  String get authHidePassword => 'Slēpt paroli';

  @override
  String get authPasswordWillBeRejected => 'pārāk vājš, tiks noraidīts';

  @override
  String get authUsernameTooShort =>
      'Lietotājvārdiem ir jābūt vismaz 3 rakstzīmēm.';

  @override
  String get authUsernameTaken => 'Šis lietotājvārds jau ir aizņemts.';

  @override
  String get authSignupsClosed =>
      'Reģistrēšanās šajā serverī ir slēgta. Jautājiet administratoram kontu.';

  @override
  String authInsecureTransportArg1(Object? arg1) {
    return 'Šis serveris pieņem tikai pierakstīšanos, izmantojot HTTPS. Tā vietā atveriet $arg1.';
  }

  @override
  String get authInsecureTransport =>
      'Šis serveris pieņem tikai pierakstīšanos, izmantojot HTTPS. Izveidojiet savienojumu ar to, izmantojot https:// adresi.';

  @override
  String get authAccountNotFound => 'Šis konts vairs nepastāv.';

  @override
  String get authQrRateLimited =>
      'Pārāk daudz QR pierakstīšanās pieprasījumu. Uzgaidiet brīdi un pēc tam atsvaidziniet kodu.';

  @override
  String get authForgotPasswordAskAdmin =>
      'Aizmirsāt paroli? Lūdziet servera administratoram to atiestatīt sadaļā Administrēšana → Lietotāji.';

  @override
  String get authChangeServer => 'Mainīt serveri';

  @override
  String authSigningInToArg1(Object? arg1) {
    return 'Pierakstīšanās $arg1';
  }

  @override
  String get authNotANeoagentServer =>
      'Šī adrese neatbild kā NeoAgent serveris. Pārbaudiet URL un mēģiniet vēlreiz.';

  @override
  String authSecureConnectionFailedArg1(Object? arg1) {
    return 'Nevarēja atvērt drošu (HTTPS) savienojumu ar $arg1.';
  }

  @override
  String authNoHttpsOrHttpArg1(Object? arg1) {
    return 'Nevarēja sasniegt $arg1, izmantojot HTTPS, un arī vienkāršs HTTP neatbildēja. Pārbaudiet adresi un ostu.';
  }

  @override
  String get adminResetPassword => 'Atiestatīt paroli';

  @override
  String adminResetPasswordForArg1(Object? arg1) {
    return 'Atiestatiet $arg1 paroli';
  }

  @override
  String adminResetPasswordBodyArg1(Object? arg1) {
    return 'Izvēlieties jaunu $arg1 paroli. Viņi tiks izrakstīti katrā ierīcē un atkal pierakstīsies ar šo paroli.';
  }

  @override
  String get adminNewPassword => 'Jauna parole';

  @override
  String get adminSetPassword => 'Iestatiet paroli';

  @override
  String get authMissingFields => 'Aizpildiet katru nepieciešamo lauku.';

  @override
  String adminAuditPasswordResetArg1Arg2(Object? arg1, Object? arg2) {
    return '$arg1 atiestatīja $arg2 paroli';
  }

  @override
  String get adminPasswordUpdated =>
      'Parole atjaunināta; lietotājs visur bija izrakstījies.';

  @override
  String get authSignInTitle => 'Pierakstieties NeoAgent';

  @override
  String get authSignInSubtitle =>
      'Skenējiet ar tālruni vai izmantojiet savu paroli.';

  @override
  String get authOrUsePassword => 'vai izmantojiet savu paroli';

  @override
  String get qrLoginWaitingTitle => 'Apstipriniet savā tālrunī';

  @override
  String get qrLoginWaitingBody =>
      'Jūsu tālrunis skenēja kodu. Apstipriniet pieteikšanos tur, lai pabeigtu pierakstīšanos.';

  @override
  String get qrLoginSigningInOn => 'Pierakstīšanās';

  @override
  String get qrLoginLocation => 'Atrašanās vieta';

  @override
  String get qrLoginWaitingForApproval => 'Gaida apstiprinājumu';

  @override
  String get qrLoginCancelAndUsePassword => 'Atceliet un izmantojiet paroli';

  @override
  String get qrLoginDeclinedOnPhone =>
      'Pieteikšanās jūsu tālrunī tika noraidīta. Skenējiet jauno kodu, lai mēģinātu vēlreiz.';

  @override
  String get signupKey => 'Reģistrācijas atslēga';

  @override
  String get signupKeyStepSubtitle =>
      'Jauniem kontiem šajā serverī ir nepieciešama reģistrācijas atslēga. Ievadiet atslēgu, ko saņēmāt no administratora.';

  @override
  String get signupKeyChange => 'Mainīt';

  @override
  String get signupKeyRequiredError => 'Ievadiet savu reģistrācijas atslēgu.';

  @override
  String get signupKeyInvalidError =>
      'Šī reģistrācijas atslēga nav derīga. Pārbaudiet to un mēģiniet vēlreiz.';

  @override
  String get signupKeyUsedError =>
      'Šī reģistrācijas atslēga jau ir izmantota. Lūdziet administratoram jaunu.';

  @override
  String get adminRequireSignupKey => 'Pieprasīt reģistrācijas atslēgu';

  @override
  String get adminRequireSignupKeyHint =>
      'Jauniem kontiem ir nepieciešama vienreizēja atslēga no administratora. Ja izslēgts, reģistrēties var ikviens, kas var piekļūt šim serverim. Pirmajam kontam atslēga nekad nav vajadzīga.';

  @override
  String get adminSignupKeyRequiredNotice =>
      'Jauniem kontiem tagad ir nepieciešama reģistrācijas atslēga.';

  @override
  String get adminSignupOpenNotice => 'Tagad reģistrēties var ikviens.';

  @override
  String get signupKeys => 'Reģistrācijas atslēgas';

  @override
  String get signupKeysDescription =>
      'Vienreizējas atslēgas reģistrācijai, kamēr atslēga ir obligāta. Katra atslēga izveido tieši vienu kontu.';

  @override
  String get signupKeysNew => 'Jaunas atslēgas';

  @override
  String signupKeysFilterUnused(int count) {
    return 'Neizmantotas · $count';
  }

  @override
  String signupKeysFilterUsed(int count) {
    return 'Izmantotas · $count';
  }

  @override
  String signupKeysFilterRevoked(int count) {
    return 'Atsauktas · $count';
  }

  @override
  String signupKeysFilterAll(int count) {
    return 'Visas · $count';
  }

  @override
  String get signupKeyStatusUnused => 'Neizmantota';

  @override
  String get signupKeyStatusUsed => 'Izmantota';

  @override
  String get signupKeyStatusRevoked => 'Atsaukta';

  @override
  String get signupKeysExport => 'Eksportēt .txt';

  @override
  String get signupKeysCopied => 'Atslēgas nokopētas';

  @override
  String get signupKeyCopied => 'Atslēga nokopēta';

  @override
  String get signupKeysEmpty => 'Šajā sarakstā nav atslēgu.';

  @override
  String signupKeyCreatedArg1(String arg1) {
    return 'Izveidota $arg1';
  }

  @override
  String signupKeyUsedByArg1Arg2(String arg1, String arg2) {
    return 'Izmantoja $arg1, $arg2';
  }

  @override
  String signupKeyUsedByDeletedArg1(String arg1) {
    return 'Izmantota $arg1 kontā, kas kopš tā laika ir dzēsts';
  }

  @override
  String get signupKeyRevokeTitle => 'Vai atsaukt šo atslēgu?';

  @override
  String get signupKeyRevokeMessage =>
      'Neviens ar to vairs nevarēs reģistrēties. To nevar atsaukt.';

  @override
  String get signupKeyRevoked => 'Atslēga atsaukta.';

  @override
  String signupKeysShowMore(int count) {
    return 'Rādīt vēl $count';
  }

  @override
  String get signupKeysCreateTitle => 'Izveidot reģistrācijas atslēgas';

  @override
  String get signupKeysCount => 'Atslēgu skaits';

  @override
  String get signupKeysCountHelper => 'No 1 līdz 500';

  @override
  String get signupKeysCountInvalid => 'Ievadiet skaitli no 1 līdz 500.';

  @override
  String get signupKeysLabel => 'Etiķete (neobligāti)';

  @override
  String get signupKeysLabelHint => 'piem., pavasara beta testētāji';

  @override
  String signupKeysCreateAction(int count) {
    return 'Izveidot ($count)';
  }

  @override
  String signupKeysReady(int count) {
    return 'Atslēgas gatavas: $count';
  }

  @override
  String get signupKeysReadyHint =>
      'Katru atslēgu nododiet tikai vienai personai. Neizmantotās atslēgas paliek sarakstā, tāpēc vēlāk tās var atkal nokopēt vai eksportēt.';

  @override
  String get signupKeysSaveDialogTitle => 'Saglabāt reģistrācijas atslēgas';

  @override
  String get signupKeysExported => 'Atslēgas eksportētas.';

  @override
  String auditSignupKeysCreated(String actor, int count) {
    return '$actor izveidoja reģistrācijas atslēgas ($count)';
  }

  @override
  String auditSignupKeyRevoked(String actor) {
    return '$actor atsauca reģistrācijas atslēgu';
  }

  @override
  String get providerChooseUsername => 'Izvēlieties lietotājvārdu';

  @override
  String get providerChooseUsernameBody =>
      'Izvēlieties brīvu lietotājvārdu, lai pabeigtu konta izveidi.';

  @override
  String get dataSharingTitle => 'Kopīgot lietojuma datus';

  @override
  String get dataSharingDescription =>
      'Palīdziet šī servera uzturētājiem to uzlabot. Tiek kopīgots, kā lietojat NeoAgent, nekad ne tas, ko rakstāt vai glabājat.';

  @override
  String dataSharingSince(String date) {
    return 'Kopīgots kopš $date.';
  }

  @override
  String get dataSharingWhatsShared => 'Kas tiek kopīgots';

  @override
  String get dataSharingIncluded => 'Tiek kopīgots';

  @override
  String get dataSharingExcluded => 'Nekad netiek kopīgots';

  @override
  String get dataSharingIncludedDevice => 'Ierīces veids un lietotnes versija';

  @override
  String get dataSharingIncludedLocale =>
      'Lietotnes valoda un laika joslas reģions, piemēram, Eiropa';

  @override
  String get dataSharingIncludedFeatures =>
      'Kuras funkcijas esat iestatījis, piemēram, rutīnas, prasmes un integrācijas';

  @override
  String get dataSharingIncludedRuns =>
      'Kurus rīkus un modeļus izmanto jūsu palaidieni, ar ilgumu un marķieru skaitu';

  @override
  String get dataSharingIncludedActivity =>
      'Kad lietojat NeoAgent, pa nedēļas dienām un stundām';

  @override
  String get dataSharingExcludedContent => 'Ziņas, uzvednes un atbildes';

  @override
  String get dataSharingExcludedRuns =>
      'Palaidienu nosaukumi, rīku ievade un rezultāti';

  @override
  String get dataSharingExcludedFiles =>
      'Faili, atmiņas un viss pārējais, ko glabājat';

  @override
  String get dataSharingExcludedIdentity =>
      'Jūsu vārds, e-pasts, IP adrese un atrašanās vieta';

  @override
  String get dataSharingExcludedAccounts =>
      'Konti, ar kuriem savienojat integrācijas';

  @override
  String get dataSharingPooledNote =>
      'Administratori redz tikai visu kopīgotāju kopsummas, nekad jūs atsevišķi. Izslēdziet jebkurā laikā, un uzreiz izkrītat no kopsummām.';

  @override
  String get dataSharingConfirmTitle => 'Kopīgot lietojuma datus?';

  @override
  String get dataSharingConfirmAction => 'Kopīgot';

  @override
  String get sharedUsageTitle => 'Kopīgotais lietojums';

  @override
  String sharedUsageParticipants(int sharing, int total) {
    return 'Konti, kas kopīgo lietojuma datus: $sharing no $total. Tikai kopsummas, bez satura.';
  }

  @override
  String get sharedUsageEmpty =>
      'Neviens vēl nekopīgo lietojuma datus. To var ieslēgt šeit: Iestatījumi, Profils, Jūsu dati.';

  @override
  String get sharedUsageRuns => 'Kopīgotie palaidieni';

  @override
  String get sharedUsageAvgDuration => 'Vid. ilgums';

  @override
  String get sharedUsageCompletedRuns => 'Pabeigtie palaidieni';

  @override
  String get sharedUsageStepsPerRun => 'Soļi vienā palaidienā';

  @override
  String get sharedUsageDevices => 'Ierīces';

  @override
  String get sharedUsageAppVersions => 'Lietotnes versijas';

  @override
  String get sharedUsageLanguages => 'Valodas';

  @override
  String get sharedUsageRegions => 'Reģioni';

  @override
  String get sharedUsageFeatures => 'Funkciju izmantošana';

  @override
  String get sharedUsageFeaturesDescription =>
      'To kopīgojošo kontu daļa, kas to ir iestatījuši.';

  @override
  String get sharedUsageTools => 'Rīki';

  @override
  String sharedUsageToolsDescription(String range) {
    return 'Visbiežāk izsauktie rīki ($range).';
  }

  @override
  String sharedUsageToolCalls(String calls) {
    return 'Izsaukumi: $calls';
  }

  @override
  String sharedUsageToolFailures(int percent) {
    return 'Neizdevās: $percent%';
  }

  @override
  String get sharedUsageIntegrations => 'Integrācijas';

  @override
  String get sharedUsageMessaging => 'Ziņojumu kanāli';

  @override
  String get sharedUsageTriggers => 'Kā sākas palaidieni';

  @override
  String get sharedUsageActivity => 'Kad to lieto';

  @override
  String get sharedUsageActivityDescription =>
      'Palaidieni pa nedēļas dienām un stundām, UTC.';

  @override
  String get sharedUsageModels => 'Modeļu veiktspēja';

  @override
  String sharedUsageModelDetail(String latency, int cached, String cost) {
    return 'vid. $latency · $cached% no kešatmiņas · $cost';
  }

  @override
  String sharedUsageAccounts(int count) {
    return 'Konti: $count';
  }

  @override
  String get sharedUsageNoData => 'Šajā periodā nekā nav.';

  @override
  String get sharedUsageNotReported => 'Vēl nav ziņots';

  @override
  String get sharedUsageFeatureAgents => 'Vairāk nekā viens aģents';

  @override
  String get sharedUsageFeatureTasks => 'Rutīnas';

  @override
  String get sharedUsageFeatureSkills => 'Prasmes';

  @override
  String get sharedUsageFeatureMcp => 'MCP serveri';

  @override
  String get sharedUsageFeatureIntegrations => 'Integrācijas';

  @override
  String get sharedUsageFeatureMessaging => 'Ziņojumu kanāli';

  @override
  String get sharedUsageFeatureMemory => 'Atmiņa';

  @override
  String get sharedUsageSearchKeywords =>
      'opt-in datu kopīgošana telemetrija ierīces funkcijas rīki modeļi aktivitāte';

  @override
  String get yourOAuthApp => 'Jūsu OAuth lietotne';

  @override
  String oauthAppSetupTitle(String provider) {
    return 'Jūsu $provider OAuth lietotne';
  }

  @override
  String oauthAppSetupIntro(String provider) {
    return 'Šim serverim nav globālas $provider lietotnes, tāpēc jūs pievienojaties ar paša reģistrētu OAuth lietotni. Klienta noslēpums tiek glabāts šifrēts un vairs netiek rādīts.';
  }

  @override
  String get oauthAppStepCreate => '1. Izveidojiet lietotni';

  @override
  String get openDeveloperConsole => 'Atvērt izstrādātāju konsoli';

  @override
  String get oauthAppStepCallback => '2. Reģistrējiet šo atzvanīšanas URL';

  @override
  String get callbackUrlCopied => 'Atzvanīšanas URL nokopēts';

  @override
  String get oauthAppScopes => 'Atļaujamie tvērumi';

  @override
  String get scopesCopied => 'Tvērumi nokopēti';

  @override
  String get oauthAppStepCredentials =>
      '3. Ielīmējiet lietotnes akreditācijas datus';

  @override
  String get couldNotSaveOAuthApp => 'Neizdevās saglabāt OAuth lietotni.';

  @override
  String removeOAuthAppTitle(String provider) {
    return 'Vai noņemt jūsu $provider lietotni?';
  }

  @override
  String get removeOAuthAppBody =>
      'Pievienotie konti paliek sarakstā, bet pārstāj darboties, līdz atkal pievienosiet lietotni.';

  @override
  String get globalIntegrationConfiguration =>
      'Globālā integrāciju konfigurācija';

  @override
  String get globalIntegrationConfigurationDescription =>
      'Neobligātas visa servera OAuth lietotnes. Ja integrācijai tāda ir, to izmanto katrs konts un nevar pievienot savu. Atstājiet integrāciju neiestatītu, un katrs lietotājs iestatīs savu lietotni. Noslēpumus var tikai ierakstīt: atstājiet tukšu, lai saglabātu esošo vērtību.';

  @override
  String get globalStatus => 'Globāli';

  @override
  String get perUserStatus => 'Katram lietotājam';

  @override
  String get phoneSyncGuidance =>
      'Kopīgojiet šī tālruņa kalendārus un kontaktus ar savu aģentu. Darbojas ar visiem kontiem, kas jau ir tālrunī.';

  @override
  String get phoneSyncElsewhereGuidance =>
      'Atveriet NeoAgent tālrunī un tur ieslēdziet kopīgošanu. Aģents tad redzēs visu šī tālruņa kontu kalendārus un kontaktus.';

  @override
  String get manageOnThisPhone => 'Pārvaldīt šajā tālrunī';

  @override
  String get setUpOnThisPhone => 'Iestatīt šajā tālrunī';

  @override
  String get setUpOnPhone => 'Iestatīt tālrunī';

  @override
  String emailConnectedArg1(String email) {
    return '$email pievienots';
  }

  @override
  String get couldNotConnectEmail => 'Kontu neizdevās pievienot.';

  @override
  String get emailSetupTitle => 'Pievienot e-pastu un kalendāru';

  @override
  String get emailChecking => 'Pārbauda pastkastīti…';

  @override
  String get emailSetupIntro =>
      'Izmantojiet lietotnes paroli no e-pasta pakalpojuma sniedzēja. Bez izstrādātāju konsoles, gatavs pāris minūtēs.';

  @override
  String emailOpenArg1(String provider) {
    return 'Atvērt $provider';
  }

  @override
  String get emailStepServers => '1. Ievadiet serverus';

  @override
  String get emailStepPassword => '1. Izveidojiet lietotnes paroli';

  @override
  String emailOpenPasswordPageArg1(String provider) {
    return 'Atvērt $provider lietotņu paroles';
  }

  @override
  String get emailStepSignIn => '2. Pierakstīšanās';

  @override
  String get appPassword => 'Lietotnes parole';

  @override
  String get appPasswordHelper =>
      'Atstarpēm nav nozīmes. NeoAgent to glabā šifrētu.';

  @override
  String get emailUsernameOptional => 'Lietotājvārds, ja tas nav jūsu e-pasts';

  @override
  String get emailIncludeCalendar => 'Iekļaut kalendāru';

  @override
  String get emailIncludeContacts => 'Iekļaut kontaktus';

  @override
  String get imapServer => 'IMAP serveris';

  @override
  String get smtpServer => 'SMTP serveris';

  @override
  String get caldavUrlOptional => 'CalDAV URL (neobligāti)';

  @override
  String get carddavUrlOptional => 'CardDAV URL (neobligāti)';

  @override
  String get alternativeEmail =>
      'Pievienojiet pastkastīti ar lietotnes paroli vai kalendāru ar tā iCal saiti. Gatavs pāris minūtēs.';

  @override
  String get alternativePhone =>
      'Kopīgojiet tālrunī jau esošo kalendāru un kontaktus ar lietotni NeoAgent.';

  @override
  String get alternativePhoneElsewhere =>
      'Kopīgojiet tālrunī jau esošo kalendāru un kontaktus. Iestatiet to NeoAgent lietotnē tālrunī.';

  @override
  String get skipTheDeveloperConsole => 'Bez izstrādātāju konsoles';

  @override
  String get phoneSyncPromptTitle => 'Ļaut aģentam redzēt jūsu kalendāru?';

  @override
  String get phoneSyncPromptBody =>
      'Kopīgojiet šī tālruņa kalendārus un kontaktus, lai aģents varētu plānot jūsu dienu. To var mainīt jebkurā laikā sadaļā Rīki › Integrācijas.';

  @override
  String get phoneSyncTitle => 'Kopīgot tālruņa kalendāru un kontaktus';

  @override
  String get phoneSyncIntro =>
      'Aģents redz visu šī tālruņa kontu kalendārus un kontaktus. Bez izstrādātāju konsoles un papildu pierakstīšanās.';

  @override
  String get phoneSyncPointAccounts =>
      'Darbojas ar šī tālruņa Google, Outlook, iCloud un Exchange kontiem.';

  @override
  String get phoneSyncPointPrivate =>
      'Kopīgots tikai ar jūsu NeoAgent serveri, kas tos glabā šifrētus.';

  @override
  String get phoneSyncPointWrites =>
      'Aģenta pievienotos notikumus izveido šis tālrunis, un tie sinhronizējas kā parasti.';

  @override
  String get phoneSyncCalendarHint =>
      'Notikumi no 30 dienām atpakaļ līdz 90 dienām uz priekšu';

  @override
  String get phoneSyncContacts => 'Kontakti';

  @override
  String get phoneSyncContactsHint =>
      'Vārdi, e-pasta adreses un tālruņa numuri';

  @override
  String get phoneAlarmTrigger => 'Tālruņa modinātājs';

  @override
  String get phoneAlarmTriggerHint =>
      'Izpilda, kad pienāk nākamā koplietotā Android modinātāja laiks (aptuveni minūtes laikā). Izmaiņas sasniedz serveri, kad tālrunis sinhronizējas.';

  @override
  String get phoneSyncOtherAgent =>
      'Šis tālrunis kopīgo ar citu aģentu. Kopīgojot šeit, tas pāriet pie šī aģenta.';

  @override
  String get phoneSyncDenied =>
      'NeoAgent vēl nav piekļuves. Atļaujiet to iestatījumos un atgriezieties.';

  @override
  String get openPhoneSettings => 'Atvērt iestatījumus';

  @override
  String get phoneSyncShare => 'Kopīgot ar NeoAgent';

  @override
  String get phoneSyncStop => 'Pārtraukt kopīgošanu';

  @override
  String get phoneSyncWaiting => 'Gaida pirmo sinhronizāciju…';

  @override
  String phoneSyncLastSyncedArg1(String time) {
    return 'Pēdējoreiz sinhronizēts $time';
  }

  @override
  String get calendarLink => 'Kalendāra saite';

  @override
  String get calendarLinkHelper =>
      'Kalendāra iCal adrese. Ikviens, kam tā ir, var lasīt kalendāru, tāpēc glabājiet to privāti.';

  @override
  String get calendarLinkName => 'Nosaukums (neobligāti)';

  @override
  String get calendarLinkAdded => 'Kalendārs pievienots';

  @override
  String get toolsApps => 'Lietotnes';

  @override
  String get reconnect => 'Savienot vēlreiz';

  @override
  String get reconnectNeeded => 'Jāsavieno vēlreiz';

  @override
  String get mixedAccess => 'Jaukta piekļuve';

  @override
  String disconnectAccountTitle(String account) {
    return 'Atvienot $account?';
  }

  @override
  String disconnectAccountBody(String apps) {
    return 'Aģents caur šo kontu zaudē piekļuvi $apps.';
  }

  @override
  String get neoRouterServerDescription =>
      'Pievienojiet savu NeoRouter vienreiz, un katrs konts šeit to izmantos tālāk ieslēgtajiem darbiem.';

  @override
  String get neoRouterUserDescription =>
      'Tālāk ieslēgtajiem darbiem izmantojiet savu NeoRouter kontu, nevis šī servera pakalpojumu sniedzējus.';

  @override
  String get neoRouterAddress => 'NeoRouter adrese';

  @override
  String get neoRouterConnect => 'Pievienot NeoRouter';

  @override
  String neoRouterWaitingArg1(Object? arg1) {
    return 'Apstipriniet NeoAgent NeoRouter. Tas rāda kodu $arg1.';
  }

  @override
  String get neoRouterOpenAgain => 'Atvērt vēlreiz';

  @override
  String neoRouterConnectedArg1(Object? arg1) {
    return 'Savienots ar $arg1';
  }

  @override
  String get neoRouterUnreachable => 'NeoRouter pašlaik nav sasniedzams.';

  @override
  String get neoRouterDisconnect => 'Atvienot';

  @override
  String get neoRouterDisconnectBody =>
      'NeoAgent vairs neizmanto šo NeoRouter. Lai atsauktu arī atslēgu, atsauciet to NeoRouter sadaļā API atslēgas.';

  @override
  String get neoRouterServerInUse =>
      'Šis serveris jau izmanto NeoRouter visiem. Pievienojiet savu NeoRouter kontu, lai būtu savi modeļi un budžets.';

  @override
  String get neoRouterConnected => 'NeoRouter ir pievienots.';

  @override
  String get neoRouterRoleChat => 'Tērzēšana un attēlu atpazīšana';

  @override
  String get neoRouterRoleSystemOne => 'System One lēmumi';

  @override
  String get neoRouterRoleTranscription => 'Runa uz tekstu';

  @override
  String get neoRouterRoleSpeech => 'Teksts runā';

  @override
  String get voiceTextToSpeech => 'Teksts runā';

  @override
  String get voiceTtsAutoNeoRouter => 'Automātiski (NeoRouter)';

  @override
  String get neoRouterRoleLive => 'Tiešraides balss';

  @override
  String get neoRouterRoleEmbeddings => 'Meklēšana atmiņā';

  @override
  String get neoRouterRoleImages => 'Attēlu veidošana';

  @override
  String get neoRouterRoleSearch => 'Meklēšana tīmeklī';

  @override
  String neoRouterModelCountArg1(Object? arg1) {
    return 'Jūsu NeoRouter pieejami: $arg1';
  }

  @override
  String get neoRouterNoModels => 'Jūsu NeoRouter vēl nekā nav.';

  @override
  String get neoRouterPicksModels =>
      'NeoRouter izvēlas modeli katram pieprasījumam, tāpēc šī izlase netiek izmantota.';

  @override
  String neoRouterNotAllowedArg1(Object? arg1) {
    return 'Jūsu NeoRouter: $arg1, bet NeoAgent atslēga tos vēl nedrīkst izmantot (piem., maksas). Atļaujiet tos NeoAgent NeoRouter sadaļā API atslēgas.';
  }

  @override
  String get neoRouterNoDecisionModels =>
      'Vajadzīgi lēmumu modeļi, piemēram, Jev. Drošības klasifikatori uz šiem jautājumiem neatbild.';

  @override
  String get voiceLiveNoProvider =>
      'Nav iestatīts neviens tiešraides balss nodrošinātājs. Pievienojiet OpenAI vai Google AI atslēgu vai pievienojiet NeoRouter sadaļā Modeļi → Paņemiet līdzi savu atslēgu.';

  @override
  String get voiceSttAutoNeoRouter => 'Automātiski (modeli izvēlas NeoRouter)';

  @override
  String get voiceNotOffered => 'Vairs netiek piedāvāts, izvēlieties citu';

  @override
  String get agentImport => 'Pārnest citu aģentu';

  @override
  String get agentImportDescription =>
      'Nokopē OpenClaw vai Hermes Agent no servera datora (~/.openclaw un ~/.hermes) uz jūsu kontu. Tur nekas netiek dzēsts, un importēšana divas reizes neko nedublē.';

  @override
  String get agentImportNoneFound =>
      'Servera datorā mapēs ~/.openclaw vai ~/.hermes nav atrasts ne OpenClaw, ne Hermes Agent.';

  @override
  String get agentImportWhatComes => 'Kas tiks pārnests';

  @override
  String get agentImportAgentsAlways =>
      'Aģenti un viņu personība tiek pārnesti vienmēr; viss pārējais tiek piesaistīts tiem.';

  @override
  String get agentImportPartKeys => 'Atslēgas un MI nodrošinātāji';

  @override
  String get agentImportPartMemories => 'Atmiņas un piezīmes';

  @override
  String get agentImportPartSkills => 'Prasmes';

  @override
  String get agentImportPartModel => 'Noklusējuma modelis';

  @override
  String get agentImportPartTasks => 'Rutīnas';

  @override
  String get agentImportPartMcp => 'MCP serveri';

  @override
  String get agentImportPartChannels => 'Tērzēšanas lietotnes';

  @override
  String agentImportCountAgents(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count aģenti',
      one: '$count aģents',
      zero: '$count aģentu',
    );
    return '$_temp0';
  }

  @override
  String agentImportCountKeys(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count savienojumi',
      one: '$count savienojums',
      zero: '$count savienojumu',
    );
    return '$_temp0';
  }

  @override
  String agentImportCountMemories(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count atmiņas',
      one: '$count atmiņa',
      zero: '$count atmiņu',
    );
    return '$_temp0';
  }

  @override
  String agentImportCountDays(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count dienu piezīmes',
      one: '$count dienas piezīmes',
      zero: '$count dienu piezīmes',
    );
    return '$_temp0';
  }

  @override
  String agentImportCountSkills(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count prasmes',
      one: '$count prasme',
      zero: '$count prasmju',
    );
    return '$_temp0';
  }

  @override
  String agentImportCountTasks(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count rutīnas',
      one: '$count rutīna',
      zero: '$count rutīnu',
    );
    return '$_temp0';
  }

  @override
  String agentImportCountMcp(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count MCP serveri',
      one: '$count MCP serveris',
      zero: '$count MCP serveru',
    );
    return '$_temp0';
  }

  @override
  String agentImportNeedsHandCount(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count lietas pēc tam vajag ar roku',
      one: '$count lietu pēc tam vajag ar roku',
      zero: '$count lietu pēc tam vajag ar roku',
    );
    return '$_temp0';
  }

  @override
  String get agentImportFinish => 'Ļaut NeoAgent pabeigt pārcelšanos';

  @override
  String get agentImportFinishHint =>
      'Pēc restartēšanas jūsu aģents pielāgos pārnestās prasmes saviem rīkiem un atjaunos to, ko importētājs atstāja neizdarītu. Nepieciešams pievienots MI.';

  @override
  String get agentImportRun => 'Pārnest';

  @override
  String get agentImportRunning => 'Pārnes…';

  @override
  String get agentImportMovedIn => 'Pārnests';

  @override
  String get agentImportAlreadyMovedIn => 'Viss jau bija NeoAgent.';

  @override
  String agentImportAlreadyThere(int count) {
    return '$count jau ir NeoAgent, atstāts nemainīts';
  }

  @override
  String get agentImportNeedsHand => 'Vajadzīga palīdzība';

  @override
  String agentImportMore(int count) {
    return '…un vēl $count pārskatā.';
  }

  @override
  String agentImportReport(String path) {
    return 'Pilns pārskats: $path';
  }

  @override
  String agentImportFinishQueued(String name) {
    return '“$name” ir ievietots rindā. Tas sāksies divas minūtes pēc NeoAgent restartēšanas, un, kad tas būs gatavs, saņemsiet ziņojumu.';
  }

  @override
  String get agentImportRestartNeeded =>
      'Restartējiet NeoAgent, lai ielādētu visu pārnesto.';

  @override
  String get agentImportRestarted => 'NeoAgent restartējās un ielādēja visu.';

  @override
  String get adminTabMessaging => 'Ziņojumapmaiņa';

  @override
  String auditMessagingConfigured(Object? actor, Object? platform) {
    return '$actor mainīja koplietoto $platform kontu';
  }

  @override
  String auditMessagingRemoved(Object? actor, Object? platform) {
    return '$actor noņēma koplietoto $platform kontu';
  }

  @override
  String auditMessagingLinked(Object? subject, Object? platform) {
    return '$subject piesaistīja koplietoto $platform kontu';
  }

  @override
  String auditMessagingUnlinked(Object? subject, Object? platform) {
    return '$subject atsaistīja koplietoto $platform kontu';
  }

  @override
  String auditMessagingConflict(Object? subject, Object? platform) {
    return '$subject mēģināja piesaistīt $platform identitāti, kas jau ir piesaistīta citam lietotājam';
  }

  @override
  String get sharedAccountsTitle => 'Koplietotie konti';

  @override
  String get sharedAccountsIntro =>
      'Viens bots vai numurs visiem šī servera lietotājiem. Cilvēki piesaista sevi sadaļā Iestatījumi › Platformas. Izlaidiet, ja serveri izmantojat tikai jūs.';

  @override
  String get sharedAccountTelegramPitch =>
      'Viens bots, kuram var piesaistīties jebkurš šī servera lietotājs';

  @override
  String get sharedAccountWhatsappPitch =>
      'Viens numurs, kuram var rakstīt jebkurš šī servera lietotājs';

  @override
  String get sharedAccountStatusLive => 'Darbojas';

  @override
  String get sharedAccountStatusStarting => 'Savienojas';

  @override
  String get sharedAccountStatusFailed => 'Nepieciešama uzmanība';

  @override
  String get sharedAccountStatusOff => 'Izslēgts';

  @override
  String get sharedAccountStatusNotSetUp => 'Nav iestatīts';

  @override
  String get sharedAccountTelegramStepBot =>
      'Izveidojiet botu ar @BotFather un nokopējiet tā pilnvaru.';

  @override
  String get sharedAccountTelegramStepToken => 'Ielīmējiet pilnvaru šeit.';

  @override
  String get sharedAccountBotToken => 'Bota pilnvara';

  @override
  String get sharedAccountTokenMissing => 'Vispirms ielīmējiet bota pilnvaru.';

  @override
  String get sharedAccountShowToken => 'Rādīt pilnvaru';

  @override
  String get sharedAccountHideToken => 'Paslēpt pilnvaru';

  @override
  String get sharedAccountConnect => 'Savienot';

  @override
  String get sharedAccountTurnOn => 'Ieslēgt';

  @override
  String get sharedAccountTurnOff => 'Izslēgt';

  @override
  String get sharedAccountReconnect => 'Savienot atkārtoti';

  @override
  String get sharedAccountReplaceToken => 'Aizstāt pilnvaru';

  @override
  String get sharedAccountRemove => 'Noņemt';

  @override
  String get sharedAccountMore => 'Vairāk';

  @override
  String get sharedAccountRetry => 'Mēģināt vēlreiz';

  @override
  String get sharedAccountShowQr => 'Rādīt QR kodu';

  @override
  String get sharedAccountWhatsappWarning =>
      'Izmantojiet numuru, bez kura varat iztikt. WhatsApp var bloķēt automatizētus numurus, un visi šī konta lietotāji zaudētu piekļuvi.';

  @override
  String get sharedAccountScanStepOpen =>
      'Atveriet WhatsApp tālrunī ar koplietoto numuru.';

  @override
  String get sharedAccountScanStepDevices =>
      'Atveriet Saistītās ierīces un pieskarieties Saistīt ierīci.';

  @override
  String get sharedAccountScanStepPoint => 'Pavērsiet kameru uz šo kodu.';

  @override
  String get sharedAccountTelegramFailed =>
      'Telegram noraidīja šo pilnvaru. Vēlreiz nokopējiet to no @BotFather un ielīmējiet zemāk.';

  @override
  String get sharedAccountWhatsappFailed =>
      'WhatsApp beidza šo sesiju, tāpēc piesaistītie cilvēki to nevar izmantot. Skenējiet jaunu kodu, lai to atjaunotu.';

  @override
  String get sharedAccountAvailable => 'Piedāvāt lietotājiem';

  @override
  String get sharedAccountAvailableHint =>
      'Izslēgšana paslēpj šo kontu un pārtrauc tā atbildes. Saites tiek saglabātas.';

  @override
  String get sharedAccountAllowPersonal => 'Atļaut personiskos kontus';

  @override
  String get sharedAccountAllowPersonalHint =>
      'Izslēgšana neļauj cilvēkiem šeit pievienot savu kontu. Esošie savienojumi un administratori netiek ietekmēti.';

  @override
  String get adminMessagingSearchKeywords =>
      'koplietots serveris telegram whatsapp bots numurs piesaistīt lietotāji';

  @override
  String get sharedMessagingBadge => 'Koplietots konts';

  @override
  String get sharedMessagingUseShared => 'Izmantot koplietoto kontu';

  @override
  String get sharedMessagingUseOwn => 'Izmantot savu kontu';

  @override
  String get sharedMessagingUseOwnHint =>
      'Pievienojiet savu botu vai numuru un pārvaldiet to paši.';

  @override
  String get sharedMessagingNewCode => 'Saņemt jaunu kodu';

  @override
  String get sharedMessagingCopyCode => 'Kopēt kodu';

  @override
  String get sharedMessagingCopied => 'Nokopēts';

  @override
  String get sharedMessagingScanHint =>
      'Skenējiet ar tālruni, lai tur atvērtu tērzēšanu';

  @override
  String get sharedMessagingCodeNote =>
      'Izturieties pret šo kodu kā pret paroli: ikviens, kas to nosūtīs, varēs izmantot jūsu aģentu.';

  @override
  String get sharedMessagingCodeExpired => 'Šī koda derīgums ir beidzies.';

  @override
  String get sharedMessagingWaiting => 'Gaida jūsu ziņu…';

  @override
  String get sharedMessagingLinkedHint =>
      'Rakstiet uz to tērzēšanu jebkurā laikā, lai sazinātos ar šo aģentu.';

  @override
  String get sharedMessagingDone => 'Gatavs';

  @override
  String get sharedMessagingIdentityTaken =>
      'Šis konts jau ir piesaistīts citam šī servera lietotājam. Viņam tas vispirms jāatvieno.';

  @override
  String sharedAccountRemoveTitle(Object? label) {
    return 'Noņemt koplietoto $label kontu?';
  }

  @override
  String sharedAccountRemoveBody(Object? count) {
    return '$count piesaistīto cilvēku zaudēs piekļuvi, kamēr atkal pieslēgsies.';
  }

  @override
  String sharedAccountRemoved(Object? label) {
    return 'Koplietotais $label konts noņemts.';
  }

  @override
  String sharedAccountLinkedCount(Object? count) {
    return 'Piesaistīti: $count';
  }

  @override
  String sharedMessagingTitle(Object? platform) {
    return 'Savienot $platform';
  }

  @override
  String sharedMessagingMovesLink(Object? platform) {
    return 'Jūsu $platform ir piesaistīts citam aģentam. Piesaistot šeit, tas tiks pārcelts uz šo.';
  }

  @override
  String sharedMessagingOpenAndSend(Object? platform) {
    return 'Atveriet $platform kontā, kuru vēlaties izmantot, un nosūtiet šo kodu. Tas aizpildās pats.';
  }

  @override
  String sharedMessagingSendCode(Object? account) {
    return 'Nosūtiet šo kodu uz $account no konta, kuru vēlaties izmantot.';
  }

  @override
  String sharedMessagingOpenApp(Object? platform) {
    return 'Atvērt $platform';
  }

  @override
  String sharedMessagingLinked(Object? platform, Object? identity) {
    return '$platform piesaistīts kā $identity';
  }

  @override
  String get messagingHubSubtitle =>
      'Piesaistiet tērzēšanas lietotni, ko jau izmantojat, un rakstiet savam aģentam kā jebkuram citam.';

  @override
  String get messagingHubOfferTagline =>
      'Nekas nav jāiestata. Jūsu tērzēšanas paliek jūsu, un aģentu sasniedzat tikai jūs.';

  @override
  String get messagingHubAdvanced => 'Papildu';

  @override
  String get messagingHubYourApps => 'Jūsu lietotnes';

  @override
  String get messagingHubAddApp => 'Pievienot lietotni';

  @override
  String get messagingHubShowFewer => 'Rādīt mazāk';

  @override
  String get messagingHubConnected => 'Savienots';

  @override
  String get messagingHubConnecting => 'Savienojas…';

  @override
  String get messagingHubNotRunning => 'Nedarbojas';

  @override
  String get messagingHubDisabled => 'Šajā serverī nav pieejams';

  @override
  String get messagingHubReconnect => 'Savienot atkārtoti';

  @override
  String get messagingHubDisconnect => 'Atvienot';

  @override
  String get messagingHubMoreSettings => 'Citi iestatījumi';

  @override
  String get messagingHubMoreSettingsHint =>
      'Grupu tērzēšanas un nesenā darbība';

  @override
  String get onboardingMessagingTitle => 'Rakstiet savam aģentam jebkur.';

  @override
  String get onboardingMessagingDescription =>
      'Savienojiet tērzēšanas lietotni, lai sasniegtu aģentu arī ārpus NeoAgent. Iestatīšana atkarīga no lietotnes; to varat izdarīt arī vēlāk.';

  @override
  String get onboardingMessagingOtherApps => 'Citas lietotnes';

  @override
  String get onboardingMessagingAllSet =>
      'Tagad varat tur rakstīt savam aģentam.';

  @override
  String messagingHubTitle(Object? agent) {
    return 'Sazinieties ar $agent jebkur';
  }

  @override
  String messagingHubLink(Object? platform) {
    return 'Piesaistīt $platform';
  }

  @override
  String messagingHubShowAll(Object? count) {
    return 'Rādīt visas $count lietotnes';
  }

  @override
  String messagingHubConnectedAs(Object? identity) {
    return 'Savienots kā $identity';
  }

  @override
  String messagingHubManage(Object? platform) {
    return 'Pārvaldīt $platform';
  }

  @override
  String get onboardingModelTitle => 'Pievienojiet MI.';

  @override
  String get onboardingModelNeededDescription =>
      'NeoAgent vajag modeli, ar ko domāt. Tas ir vienīgais, bez kā tas nevar iztikt.';

  @override
  String get onboardingModelReady =>
      'Savienots. NeoAgent katram uzdevumam izvēlas labāko modeli.';

  @override
  String get onboardingModelChoose => 'Izvēlēties konkrētu modeli';

  @override
  String get onboardingModelUseKey => 'Tā vietā izmantot API atslēgu';

  @override
  String get onboardingComputerPermissions => 'Ko tas drīkst darīt šajā datorā';

  @override
  String get onboardingAlmostTitle => 'Gandrīz gatavs.';

  @override
  String get onboardingAlmostDescription =>
      'NeoAgent nevar atbildēt, kamēr tam nav MI modeļa. To varat pievienot jebkurā laikā sadaļā Iestatījumi › Modeļi.';

  @override
  String get onboardingRecapModel => 'MI modelis gatavs';

  @override
  String get onboardingRecapNoModel => 'MI modeļa vēl nav';

  @override
  String get onboardingRecapNoMessaging =>
      'Tērzēšanas lietotnes vēl nav. Pievienojiet to vēlāk sadaļā Iestatījumi › Platformas.';

  @override
  String onboardingModelSignInHint(Object? provider) {
    return 'Pierakstieties pakalpojumā $provider un apstipriniet NeoAgent. Nav jākopē atslēga, gatavs dažās sekundēs.';
  }

  @override
  String onboardingRecapMessaging(Object? apps) {
    return 'Sasniedzams: $apps';
  }

  @override
  String onboardingRecapRoutines(Object? count) {
    return 'Darbojošās rutīnas: $count';
  }

  @override
  String get agentNameRequired => 'Ievadiet šī aģenta nosaukumu.';

  @override
  String get agentIdentifier => 'Aģenta identifikators';

  @override
  String get agentIdentifierHint =>
      'Izmanto, lai uzrunātu šo aģentu. Ieteikts pēc nosaukuma; varat to rediģēt.';

  @override
  String get uxAdvancedSettings => 'Papildu iestatījumi';

  @override
  String get uxSelected => 'Atlasīts';

  @override
  String uxFieldRequired(String field) {
    return 'Ievadiet: $field.';
  }

  @override
  String get uxTaskInstructions => 'Kas aģentam jādara?';

  @override
  String get uxTaskEnabledHint =>
      'Kad ieslēgta, šī rutīna darbojas, kad aktivizējas tās trigeris. Izslēdziet, lai saglabātu to bez automātiskas palaišanas.';

  @override
  String get uxSettingsSaveHint =>
      'Izmaiņas saglabājas automātiski, ja vien nav redzama poga Saglabāt.';

  @override
  String get uxSettingsSaveFailed =>
      'Izmaiņu neizdevās saglabāt. Skatiet kļūdu zemāk.';

  @override
  String get uxAdminUsers => 'Lietotāji';

  @override
  String get uxAdminConfiguration => 'Konfigurācija';

  @override
  String get uxAdminAnalytics => 'Analītika';

  @override
  String get uxMemoryEmptyHint =>
      'Atmiņu vēl nav. Palūdziet aģentam tērzēšanā kaut ko atcerēties vai pievienojiet atmiņu šeit. Atmiņas pieder atlasītajam aģentam.';

  @override
  String get uxMemoryFacts => 'Fakti';

  @override
  String get uxMemoryEntities => 'Entītijas';

  @override
  String get uxMemoryReflections => 'Pārdomas';

  @override
  String get uxMemoryDocuments => 'Dokumenti';

  @override
  String get uxOpenChat => 'Atvērt tērzēšanu';

  @override
  String get uxModelSkipHint =>
      'Vispirms varat paskatīties apkārt, taču tērzēšanai un rutīnām, lai tās darbotos, vajadzīgs modelis.';

  @override
  String get taskDeliverySharedTitle => 'Koplietotie konti sasniedz tikai jūs';

  @override
  String taskDeliverySharedDetail(Object? platforms) {
    return '$platforms izmanto šī servera koplietoto kontu, tāpēc rezultātus var nosūtīt tikai uz jūsu personīgo tērzēšanu tur.';
  }

  @override
  String get adminUpdatesHint =>
      'NeoAgent atjaunina sevi no GitHub. Jūsu tērzēšanas, iestatījumi un konti tiek saglabāti.';

  @override
  String get adminUpdateChannelHint =>
      'Stabilais seko main. Beta jaunās funkcijas saņem pirmā.';

  @override
  String get adminUpdateCheckNow => 'Pārbaudīt tagad';

  @override
  String get adminUpdateNeverChecked => 'Vēl nav pārbaudīts';

  @override
  String adminUpdateCheckedAgo(String time) {
    return 'Pārbaudīts $time';
  }

  @override
  String get adminUpdateUpToDate => 'Jums ir jaunākā versija';

  @override
  String get adminUpdateCheckFailed =>
      'Neizdevās sasniegt GitHub. Rāda pēdējo rezultātu.';

  @override
  String get adminUpdateContainerHint =>
      'NeoAgent darbojas no konteinera attēla. Atjauniniet attēlu, nevis kodu tajā, no Docker resursdatora mapē ar jūsu Compose failu. Datu sējums tiek saglabāts.';

  @override
  String get adminUpdateManagedHint =>
      'Šī ir pārvaldīta izvietošana. Atjauninājumus nodrošina tas, kas to uztur.';

  @override
  String get adminUpdateNotGitHint =>
      'Šī instalācija nav nākusi no Git, tāpēc nevar atjaunināties pati. Palaidiet neoagent update terminālī.';

  @override
  String get adminUpdateDetails => 'Pēdējā atjauninājuma informācija';

  @override
  String adminUpdateReadyTitle(String version) {
    return 'Versija $version ir gatava';
  }

  @override
  String adminUpdateReadySubtitle(String current, String channel) {
    return 'Jums ir $current · kanāls $channel';
  }

  @override
  String get adminUpdateWhatsNew => 'Kas jauns';

  @override
  String adminUpdateConfirmTitle(String version) {
    return 'Atjaunināt uz $version?';
  }

  @override
  String get adminUpdateConfirmMessage =>
      'NeoAgent saglabā dublējumu, instalē jauno versiju un restartējas. Tas aizņem dažas minūtes. Ja kaut kas neizdosies, tiks atjaunota pašreizējā versija.';

  @override
  String get adminUpdatingTitle => 'Atjaunina NeoAgent';

  @override
  String adminUpdatingToTitle(String version) {
    return 'Atjaunina uz $version';
  }

  @override
  String get adminUpdateReconnecting => 'Restartē NeoAgent…';

  @override
  String get adminUpdateHandsOff =>
      'Šeit nekas nav jādara. Šī lapa pieslēgsies pati, kad NeoAgent atkal darbosies.';

  @override
  String adminUpdateDoneTitle(String version) {
    return 'Atjaunināts uz $version';
  }

  @override
  String get adminUpdateDoneReloading =>
      'Pārlādē lietotni, lai ielādētu jauno versiju…';

  @override
  String get adminUpdateReload => 'Pārlādēt';

  @override
  String get adminUpdateFailedTitle => 'Atjaunināšana netika pabeigta';

  @override
  String get technicalDetails => 'Tehniskā informācija';

  @override
  String get approvalReview => 'Pārskatīt';

  @override
  String get approvalExpired =>
      'Pieprasījuma termiņš beidzās, nekas netika izpildīts.';

  @override
  String get requestTookTooLong =>
      'Tas aizņēma pārāk ilgu laiku un tika apturēts. Mēģini vēlreiz.';

  @override
  String get usageLimitReached =>
      'Esmu sasniedzis lietošanas limitu un šobrīd nevaru atbildēt.';

  @override
  String get tailscaleServiceAccess => 'Piekļuve pakalpojumiem';

  @override
  String get tailscaleServiceAccessHelp =>
      'Atļautas tikai uzskaitītās pakalpojumu darbības. Ceļi ietver precīzu vaicājuma virkni. Visiem HTTP izsaukumiem, arī GET, nepieciešama lasīšanas/rakstīšanas piekļuve. Jūsu mākoņdators noraida ienākošos Tailscale savienojumus.';

  @override
  String get tailscaleServiceValidation =>
      'Atlasiet vienādrangu mezglu, portu no 1 līdz 65535, precīzu ceļu, kas sākas ar /, un vismaz vienu metodi.';

  @override
  String get tailscalePeer => 'Vienādrangu mezgls';

  @override
  String get tailscaleExactPath => 'Precīzs ceļš un vaicājuma virkne';

  @override
  String get tailscaleSignInBrowser =>
      'Pierakstieties Tailscale savā pārlūkprogrammā un atgriezieties šeit. Jūsu konts pieslēgsies automātiski pēc apstiprināšanas. Ja pierakstīšanās lapa neatvērās, pārlūkprogramma, iespējams, bloķēja uznirstošo logu. Lai turpinātu, tālāk noklikšķiniet uz “Atvērt Tailscale pierakstīšanos”.';

  @override
  String get tailscaleOpenSignIn => 'Atvērt Tailscale pierakstīšanos';

  @override
  String get agentsPageIntro =>
      'Katrs aģents ir pastāvīgs speciālists ar savu tērzēšanu un atmiņu. Viņi fonā nodod darbu cits citam, un jūs paliekat vadībā.';

  @override
  String get agentsResponsibleFor => 'Atbildīgs par';

  @override
  String agentsSetUpBy(Object? name) {
    return 'Izveidoja $name';
  }

  @override
  String agentsSetUpByWithReason(Object? name, Object? reason) {
    return 'Izveidoja $name: $reason';
  }

  @override
  String get agentsChat => 'Tērzēšana';

  @override
  String get agentsCreationTitle => 'Jauni aģenti';

  @override
  String get agentsCreationLabel => 'Kad aģents vēlas izveidot citu aģentu';

  @override
  String get agentsCreationNever => 'Nekad';

  @override
  String get agentsCreationAsk => 'Jautāt man';

  @override
  String get agentsCreationAllow => 'Atļaut';

  @override
  String get agentsCreationNeverHint => 'Aģentus pievienojat tikai jūs.';

  @override
  String get agentsCreationAskHint =>
      'Katru jauno aģentu vispirms apstiprināt jums. Ieteicams.';

  @override
  String get agentsCreationAllowHint =>
      'Aģenti drīkst izveidot speciālistu, kad pastāvīgam darbam tāds vajadzīgs. Varat to jebkurā laikā mainīt vai arhivēt.';

  @override
  String get agentsCreationCategory => 'Veidot jaunus aģentus';

  @override
  String get agentsCreationCategoryHint =>
      'Aģents jūsu kontā izveido citu pastāvīgu aģentu.';

  @override
  String get agentTasksTitle => 'Darbs starp aģentiem';

  @override
  String get agentTasksDescription =>
      'Ko jūsu aģenti nodevuši cits citam, vispirms atvērtais darbs.';

  @override
  String get agentTasksEmpty => 'Vēl nekas nav nodots';

  @override
  String get agentTasksEmptyHint =>
      'Kad aģents nodod darbu speciālistam, tas parādās šeit.';

  @override
  String agentTaskAsked(Object? requester, Object? owner) {
    return '$requester lūdza $owner';
  }

  @override
  String agentTaskHandedOver(Object? requester, Object? owner) {
    return '$requester nodeva $owner';
  }

  @override
  String get agentTaskQueued => 'Rindā';

  @override
  String get agentTaskWorking => 'Darbojas';

  @override
  String get agentTaskWaiting => 'Gaida';

  @override
  String get agentTaskNeedsAnswer => 'Vajadzīga atbilde';

  @override
  String get agentTaskDone => 'Gatavs';

  @override
  String get agentTaskFailed => 'Neizdevās';

  @override
  String get agentTaskCancelled => 'Apturēts';

  @override
  String get agentTaskStop => 'Apturēt';

  @override
  String get agentTaskShowResult => 'Rādīt rezultātu';

  @override
  String get agentTaskHideResult => 'Paslēpt rezultātu';

  @override
  String agentTaskFrom(Object? name) {
    return 'Uzdevums no $name';
  }

  @override
  String agentTaskTakenOverFrom(Object? name) {
    return 'Pārņemts no $name';
  }

  @override
  String get agentsPermissionsTitle => 'Ko šis aģents drīkst darīt';

  @override
  String get agentsPermissionsHint =>
      'Vienmēr tikai stingrāk nekā jūsu konta rīku atļaujas.';

  @override
  String get agentsPermissionAsAccount => 'Kā kontam';

  @override
  String get agentsPermissionAskFirst => 'Vispirms jautāt';

  @override
  String get agentsPermissionNotAllowed => 'Nav atļauts';

  @override
  String agentsNotAllowedList(Object? list) {
    return 'Nav atļauts: $list';
  }

  @override
  String agentsAsksFirstList(Object? list) {
    return 'Vispirms jautā: $list';
  }

  @override
  String get agentsWorkingWithOthers => 'Darbs ar citiem aģentiem';

  @override
  String get agentsCanHandOff => 'Var nodot darbu citiem aģentiem';

  @override
  String get agentsCanHandOffHint =>
      'Pats izlemj, kad cits aģents ir piemērotāks.';

  @override
  String get agentsOnlyTheseAgents => 'Tikai manis izvēlētiem aģentiem';

  @override
  String get agentsCanTakeWork => 'Citi aģenti var tam dot darbu';

  @override
  String get agentsCanTakeWorkHint =>
      'Izslēdziet, lai šis aģents strādātu tikai pats.';

  @override
  String get agentsResponsibilityHint =>
      'Par ko šis aģents rūpējas. Citi aģenti pēc tā izlemj, ko tam dot.';

  @override
  String get agentsDescriptionHint =>
      'Neobligāti. Viena rindiņa par to, ko tas prot vislabāk.';

  @override
  String get skillsInstalled => 'Instalētas';

  @override
  String get skillsDiscover => 'Atklāt';

  @override
  String get skillsOnSkillsSh => 'Vietnē skills.sh';

  @override
  String get skillsSearchHint => 'Meklēt prasmes vai skills.sh';

  @override
  String get skillsNoneInstalled =>
      'Vēl nav instalēta neviena prasme. Iegūstiet kādu no skills.sh zemāk, augšupielādējiet prasmju zip vai uzrakstiet savu.';

  @override
  String get skillsShelfPopular => 'Populāras';

  @override
  String get skillsShelfTrending => 'Pieaugošas';

  @override
  String get skillsTopicDocuments => 'Dokumenti';

  @override
  String get skillsTopicBrowser => 'Pārlūks';

  @override
  String get skillsTopicResearch => 'Izpēte';

  @override
  String get skillsTopicWriting => 'Rakstīšana';

  @override
  String get skillsTopicDesign => 'Dizains';

  @override
  String get skillsTopicCoding => 'Programmēšana';

  @override
  String get skillsTopicData => 'Dati';

  @override
  String get skillsTopicMarketing => 'Mārketings';

  @override
  String get skillsGet => 'Iegūt';

  @override
  String get skillsOfficial => 'Oficiāla';

  @override
  String get skillOriginBuiltIn => 'Iebūvēta';

  @override
  String get skillOriginLearned => 'Apgūta';

  @override
  String get skillOriginYours => 'Jūsu';

  @override
  String get skillDiscardTitle => 'Atmest izmaiņas?';

  @override
  String skillDiscardBody(String name) {
    return 'Jūsu izmaiņas prasmē $name nav saglabātas.';
  }

  @override
  String get skillBuiltInEditHint =>
      'Iebūvēta prasme. Saglabājot izmaiņu, jūs iegūstat savu kopiju; citi patur oriģinālu.';

  @override
  String skillBuiltInDeleteBody(String name) {
    return '$name tiek noņemta no jūsu prasmēm. Citi šīs instances lietotāji to patur.';
  }

  @override
  String get skillLibraryUpload => 'Augšupielādēt prasmju bibliotēku';

  @override
  String get skillLibraryUnreadable =>
      'Failu nevarēja nolasīt. Mēģiniet to izvēlēties vēlreiz.';

  @override
  String get skillLibrarySkippedTitle => 'Izlaistas';

  @override
  String skillLibrarySkillCount(int count) {
    return 'Prasmes: $count';
  }

  @override
  String get bitwardenVault => 'Seifs';

  @override
  String get bitwardenLock => 'Bloķēt';

  @override
  String get integrationConfigured => 'Konfigurēts';

  @override
  String get showMore => 'Rādīt vairāk';

  @override
  String get showLess => 'Rādīt mazāk';

  @override
  String get adminExtraModels => 'Papildu modeļi';

  @override
  String adminExtraModelsIntro(String username) {
    return 'Šie modeļi ir izslēgti visiem. Atzīmējiet tos, kurus $username tomēr drīkst izmantot. Palaidieni ar tiem joprojām tiek ieskaitīti šī konta limitos.';
  }

  @override
  String get adminExtraModelsEmpty =>
      'Neviens modelis nav izslēgts visiem, tāpēc nav ko papildus piešķirt.';

  @override
  String get adminExtraModelsSearch => 'Meklēt modeļus';

  @override
  String adminExtraModelsCount(int count) {
    return 'Papildu modeļi: $count';
  }

  @override
  String adminExtraModelsSaved(String username) {
    return 'Lietotāja $username papildu modeļi saglabāti';
  }

  @override
  String auditModelsChanged(String actor, String subject) {
    return '$actor mainīja, kurus papildu modeļus var izmantot $subject';
  }

  @override
  String get modelAdminGranted => 'Piešķirts';

  @override
  String get modelAdminGrantedHint =>
      'Administrators jums piešķīra šo modeli. Visiem pārējiem tas ir izslēgts.';

  @override
  String get sharedWebPages => 'Koplietotās tīmekļa lapas';

  @override
  String get sharedWebPagesDescription =>
      'Tīmekļa lietotnes, ko aģents palaiž savā datorā, publicētas publiskā saitē šajā serverī. Ikviens ar saiti var tās atvērt, kamēr darbojas dators un lietotne. Apmeklētāji redz paziņojumu, ka lapu izveidojis lietotājs, nevis NeoAgent.';

  @override
  String get allowWebPageSharing => 'Ļaut aģentam koplietot tīmekļa lapas';

  @override
  String get allowWebPageSharingDescription =>
      'Kad tas ir izslēgts, aģents nevar koplietot lapas un visas koplietotās saites pārstāj darboties. Koplietošanai nepieciešams jūsu apstiprinājums, ja vien drošības iestatījumi to neatļauj.';

  @override
  String get noSharedWebPages => 'Pašlaik nekas netiek koplietots.';

  @override
  String get stopSharing => 'Beigt koplietošanu';

  @override
  String sharedWebPageStopped(String name) {
    return '$name koplietošana beigta';
  }

  @override
  String sharedWebPagePortArg1(Object port) {
    return 'Ports $port';
  }

  @override
  String get sharedWebPagesOffline =>
      'Jūsu dators ir izslēgts, tāpēc koplietotās saites rāda bezsaistes lapu, līdz tas atkal darbosies.';

  @override
  String get sharedWebPagesUnsupported =>
      'Šis serveris palaiž rīkus tieši savā datorā, tāpēc nav datora, no kura koplietot lapas.';

  @override
  String get adminWebSharing => 'Ļaut aģentiem koplietot tīmekļa lapas';

  @override
  String get adminWebSharingDescription =>
      'Aģenti var publicēt tīmekļa lietotnes no saviem datoriem publiskā saitē šajā serverī. Kad tas ir izslēgts, neviens neredz šo opciju, rīks pazūd un visas koplietotās saites pārstāj darboties. Stājas spēkā uzreiz.';

  @override
  String get pairPhone => 'Savienot pārī tālruni';

  @override
  String get pairPhoneDescription =>
      'Parāda QR kodu, ar kuru tālruņa lietotne NeoAgent pierakstās šajā kontā, neievadot servera adresi vai paroli.';

  @override
  String get pairTitle => 'Savienot pārī tālruni';

  @override
  String get pairInstructions =>
      'Atveriet tālrunī lietotni NeoAgent, pierakstīšanās ekrānā pieskarieties “Skenēt QR kodu” un pavērsiet kameru pret šo kodu.';

  @override
  String get pairQrSemantics => 'QR kods tālruņa savienošanai pārī';

  @override
  String get pairWaiting => 'Gaida tālruni';

  @override
  String pairExpiresIn(String time) {
    return 'Beigsies pēc $time';
  }

  @override
  String get pairExpired => 'Koda derīgums beidzies';

  @override
  String get pairNewCode => 'Jauns kods';

  @override
  String pairPairedWith(String device) {
    return 'Savienots pārī ar $device ✓';
  }

  @override
  String get pairUnknownDevice => 'jūsu tālruni';

  @override
  String get pairCantScan => 'Nevarat noskenēt? Atveriet šo saiti tālrunī:';

  @override
  String get pairLandingTitle => 'Savienot pārī ar lietotni NeoAgent';

  @override
  String get pairLandingPhoneBody =>
      'Šī saite pieraksta lietotni NeoAgent šajā tālrunī. Instalējiet lietotni, ja vēl neesat to izdarījis, un pēc tam atveriet saiti tajā. Kods ir derīgs piecas minūtes.';

  @override
  String get pairLandingOpenApp => 'Atvērt lietotnē NeoAgent';

  @override
  String get pairLandingGetApp => 'Iegūt lietotni';

  @override
  String get pairLandingComputerBody =>
      'Šī saite ir paredzēta jūsu tālrunim. Atveriet to tur vai noskenējiet QR kodu ar lietotni NeoAgent.';

  @override
  String get pairLandingInvalid =>
      'Šī savienošanas saite nav pilnīga. Parādiet jaunu kodu sadaļā Iestatījumi › Pierakstīšanās un drošība › Savienot pārī tālruni.';

  @override
  String get pairLandingOpenNeoagent => 'Atvērt NeoAgent';

  @override
  String get signInScanQr => 'Skenēt QR kodu';

  @override
  String get signInScanQrHint =>
      'Datorā, kurā esat pierakstījies, atveriet Iestatījumi › Pierakstīšanās un drošība › Savienot pārī tālruni.';

  @override
  String get scanTitle => 'Skenēt QR kodu';

  @override
  String get scanPrimeTitle => 'Skenēšana ar kameru';

  @override
  String get scanPrimeBody =>
      'NeoAgent izmanto kameru tikai QR koda nolasīšanai. Nekas netiek ierakstīts vai augšupielādēts.';

  @override
  String get scanPrimeAllow => 'Atļaut kameru';

  @override
  String get scanPairingHint =>
      'Pavērsiet kameru pret QR kodu sadaļā Iestatījumi › Pierakstīšanās un drošība › Savienot pārī tālruni';

  @override
  String get scanWrongPairingCode => 'Tas nav NeoAgent savienošanas kods';

  @override
  String get scanTorchOn => 'Ieslēgt gaismu';

  @override
  String get scanTorchOff => 'Izslēgt gaismu';

  @override
  String get scanDeniedTitle => 'Piekļuve kamerai ir izslēgta';

  @override
  String get scanDeniedBodyIos =>
      'Iestatījumos atļaujiet NeoAgent izmantot kameru vai pierakstieties ar paroli.';

  @override
  String get scanDeniedBodyAndroid =>
      'Atļaujiet kameru, kad tiek prasīts, vai ieslēdziet to sadaļā Iestatījumi › Lietotnes › NeoAgent › Atļaujas. Varat arī pierakstīties ar paroli.';

  @override
  String get scanOpenSettings => 'Atvērt iestatījumus';

  @override
  String get scanFailedTitle => 'Kamera netika palaista';

  @override
  String get scanFailedBody =>
      'Aizveriet citas lietotnes, kas izmanto kameru, un mēģiniet vēlreiz.';

  @override
  String get accountExportDescription =>
      'Lejupielādējiet sava konta datu kopiju kā JSON failu.';

  @override
  String get accountExportSaved => 'Jūsu datu eksports ir saglabāts.';

  @override
  String get accountDeleteAdminBlocked =>
      'Administratoru konti nevar dzēst paši sevi. Servera operators vispirms noņem administratora tiesības ar `neoagent admin revoke <username>`.';

  @override
  String accountTypeToConfirm(String arg1) {
    return 'Ierakstiet $arg1, lai apstiprinātu';
  }

  @override
  String get adminEmailSendWith => 'Sūtīt, izmantojot';

  @override
  String get adminEmailSendWithSmtp => 'SMTP serveris (zemāk)';

  @override
  String get adminEmailSendWithMailboxHelper =>
      'Konta e-pasti tiek sūtīti no šīs NeoRouter pastkastes, tāpēc SMTP serveris nav vajadzīgs.';

  @override
  String get adminEmailNeoRouterMailboxHint =>
      'Lai izmantotu NeoRouter pastkasti, NeoRouter sadaļā API atslēgas → E-pasta piekļuve atļaujiet šai lietotnei sūtīt no tās.';

  @override
  String get adminEmailNeoRouterMailOff =>
      'E-pasts NeoRouter ir izslēgts. Ieslēdziet to tur, sadaļā Extensions.';

  @override
  String get adminProvidersModels => 'MI modeļi';

  @override
  String get adminProvidersFeatures => 'Funkcijas';

  @override
  String get adminProvidersAdvanced => 'Adrešu aizvietošana';

  @override
  String get adminModelSetupDone =>
      'MI modelis tagad darbojas, tāpēc NeoAgent atkal var atbildēt.';

  @override
  String get adminModelSetupBackToChat => 'Atpakaļ uz tērzēšanu';

  @override
  String get adminModelSetupNoProvider =>
      'Šajā serverī neviens vēl nevar tērzēt: nav pievienots neviens MI nodrošinātājs. Pievienojiet kāda atslēgu zemāk, un katrs konts to varēs izmantot uzreiz.';

  @override
  String get adminModelSetupNoModel =>
      'Nodrošinātājs ir pievienots, bet pašlaik nedarbojas neviens tērzēšanas modelis. Pārbaudiet, kuri modeļi ir ieslēgti.';

  @override
  String get adminModelSetupOpenModels => 'Atvērt modeļus';

  @override
  String get noAiModelChatBodyAdmin =>
      'NeoAgent vajag MI modeli, lai varētu atbildēt. Pievienojiet nodrošinātāju visiem šī servera lietotājiem vai pievienojiet atslēgu tikai savam kontam.';

  @override
  String get noAiModelSetUpForEveryone => 'Iestatīt visiem';

  @override
  String get noAiModelJustForMe => 'Tikai man';

  @override
  String get onboardingEyebrowServer => 'Jūsu serveris';

  @override
  String get onboardingServerTitle => 'Pievienojiet MI visiem.';

  @override
  String get onboardingServerDescription =>
      'Jūs pārvaldāt šo serveri. Pievienojiet vienu MI nodrošinātāju, un katrs tā konts varēs uzreiz tērzēt bez savas atslēgas.';

  @override
  String onboardingServerKeyNoModels(String providers) {
    return 'Atslēga nodrošinātājam $providers ir saglabāta, bet ar to vēl nedarbojas neviens modelis. Pārbaudiet atslēgu vai izmēģiniet citu nodrošinātāju.';
  }

  @override
  String get onboardingServerMoreProviders => 'Vairāk nodrošinātāju';

  @override
  String get onboardingServerJustForMe => 'Tikai manam kontam';

  @override
  String get onboardingServerJustForMeHint =>
      'Pierakstieties vai izmantojiet savu atslēgu. Citi konti to neizmantos.';

  @override
  String get onboardingServerLaterHint =>
      'Vairāk nodrošinātāju, atļauto modeļu izvēli un ierobežojumus varat iestatīt jebkurā laikā sadaļā Administrēšana.';

  @override
  String get onboardingServerNeedsKey => 'API atslēga';

  @override
  String get onboardingServerNeedsAddress => 'Servera adrese';

  @override
  String get replaceKey => 'Aizstāt';

  @override
  String get onboardingModelNoSharedHint =>
      'Šajā serverī vēl nav koplietota MI. Pievienojiet savu zemāk vai palūdziet administratoram iestatīt vienu visiem.';

  @override
  String get onboardingAlmostDescriptionAdmin =>
      'NeoAgent nevar atbildēt, kamēr šajā serverī nav MI nodrošinātāja. Tālāk atvērsies Administrēšana › Nodrošinātāji, lai varētu to pievienot.';

  @override
  String get onboardingOpenProviders => 'Iestatīt nodrošinātājus';

  @override
  String get catalogCategoryEngineering => 'Inženierija';

  @override
  String get catalogCategoryProductivity => 'Produktivitāte';

  @override
  String get catalogCategoryDesign => 'Dizains';

  @override
  String get catalogCategoryFinance => 'Finanses';

  @override
  String get catalogCategoryGrowth => 'Izaugsme';

  @override
  String get catalogCategoryData => 'Dati';

  @override
  String get catalogCategoryAutomation => 'Automatizācija';

  @override
  String get catalogCategoryTools => 'Rīki';

  @override
  String get catalogCategoryWeb => 'Tīmeklis';

  @override
  String get catalogCategoryModels => 'Modeļi';

  @override
  String get mcpApps => 'Lietotnes';

  @override
  String get mcpSuggested => 'Ieteikts jums';

  @override
  String get mcpNotConnected => 'Nav savienots';

  @override
  String get mcpNoServersYet =>
      'Serveru vēl nav. Savienojiet lietotni zemāk vai ielīmējiet servera URL vai konfigurāciju.';

  @override
  String get mcpNoAppsMatch => 'Neviena lietotne neatbilst.';

  @override
  String get mcpAuthSignIn => 'Pierakstīties';

  @override
  String get mcpAuthToken => 'API pilnvara';

  @override
  String get mcpAuthOpen => 'Bez pierakstīšanās';

  @override
  String mcpAppConnected(String name) {
    return '$name ir savienots';
  }

  @override
  String mcpServersConnected(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: 'Savienoti $count serveri',
      one: 'Savienots $count serveris',
      zero: 'Savienoti $count serveru',
    );
    return '$_temp0';
  }

  @override
  String mcpConnectApp(String name) {
    return 'Savienot $name';
  }

  @override
  String get mcpTokenHint =>
      'Ielīmējiet API pilnvaru no šīs lietotnes iestatījumiem. Tā tiek glabāta šifrēta jūsu serverī.';

  @override
  String get mcpWhereToGetToken => 'Kur to iegūt';

  @override
  String get mcpConnectCustom => 'Savienot pielāgotu MCP';

  @override
  String get mcpPasteSubtitle =>
      'Ielīmējiet servera URL, mcp.json vai komandu claude mcp add';

  @override
  String get mcpPasteHint => 'https://mcp.example.com/mcp';

  @override
  String get mcpPasteNothingFound =>
      'Šajā tekstā nav atrasts neviens MCP serveris.';

  @override
  String get mcpPasteTokenMissing =>
      'Fragmentā pilnvara nav iekļauta. Ielīmējiet to šeit.';

  @override
  String mcpConnectCount(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: 'Savienot $count',
      one: 'Savienot $count',
    );
    return '$_temp0';
  }

  @override
  String get mcpSetUpManually => 'Iestatīt manuāli';

  @override
  String get mcpSkippedLocalProcess =>
      'Palaiž programmu datorā. NeoAgent savienojas tikai ar attāliem serveriem.';

  @override
  String get mcpSkippedInvalidUrl => 'Nederīga https adrese.';

  @override
  String get mcpToolsTitle => 'Rīki';

  @override
  String get mcpToolsWhenRunning =>
      'Palaidiet serveri, lai izvēlētos, kurus tā rīkus aģents drīkst izmantot.';

  @override
  String mcpToolsOnCount(int on, int total) {
    return 'Ieslēgti $on no $total';
  }

  @override
  String get mcpToolsAllOn => 'Ieslēgt visus';

  @override
  String get mcpToolsAllOff => 'Izslēgt visus';

  @override
  String get mcpTransport => 'Transports';

  @override
  String get mcpTransportStreamable => 'Straumējams HTTP';

  @override
  String get mcpTransportSse => 'SSE';

  @override
  String get hubDiscoverTitle => 'Prasmju komplekti un spraudņi';

  @override
  String get hubNoMatches => 'Neviena pakotne neatbilst.';

  @override
  String get hubKind => 'Veids';

  @override
  String get hubKindPlugins => 'Spraudņi';

  @override
  String get hubKindSkillPacks => 'Prasmju komplekti';

  @override
  String get hubSort => 'Kārtot';

  @override
  String get hubSortStars => 'Visvairāk atzīmēto';

  @override
  String get hubSortNewest => 'Jaunākie';

  @override
  String get hubSortUpdated => 'Nesen atjaunināti';

  @override
  String get hubTierVerified => 'Pārbaudīts';

  @override
  String get hubTierCommunity => 'Kopienas';

  @override
  String get hubCheckForUpdates => 'Meklēt atjauninājumus';

  @override
  String hubUpdateAll(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: 'Atjaunināt $count',
      one: 'Atjaunināt $count',
    );
    return '$_temp0';
  }

  @override
  String hubUpdateAllDone(int updated, int held) {
    String _temp0 = intl.Intl.pluralLogic(
      updated,
      locale: localeName,
      other: 'Atjauninātas $updated pakotnes',
      one: 'Atjaunināta $updated pakotne',
      zero: 'Nekas netika atjaunināts',
    );
    String _temp1 = intl.Intl.pluralLogic(
      held,
      locale: localeName,
      other: ' · $held aizturētas pārskatīšanai',
      zero: '',
    );
    return '$_temp0$_temp1';
  }

  @override
  String get hubUpdateAvailable => 'Atjaunināt';

  @override
  String get hubUpdateHeld => 'Atjauninājums aizturēts';

  @override
  String get hubUpdateHeldBody =>
      'Šis atjauninājums tika aizturēts, jo šķiet riskantāks par instalēto versiju.';

  @override
  String get hubUpdateNow => 'Atjaunināt tagad';

  @override
  String get hubUpdateAnyway => 'Tomēr atjaunināt';

  @override
  String get hubReviewUpdate => 'Pārskatīt atjauninājumu';

  @override
  String get hubAutoUpdate => 'Atjaunināt automātiski';

  @override
  String get hubViewSource => 'Skatīt avotu';

  @override
  String hubAddsServers(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: 'Pievieno $count MCP serverus',
      one: 'Pievieno $count MCP serveri',
    );
    return '$_temp0';
  }

  @override
  String hubRemoveTitle(String name) {
    return 'Noņemt $name?';
  }

  @override
  String hubRemoveBody(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: 'Tiks noņemtas tā $count prasmes un MCP serveri.',
      one: 'Tiks noņemta tā prasme un MCP serveri.',
      zero: 'Tiks noņemti arī tā MCP serveri.',
    );
    return '$_temp0';
  }

  @override
  String hubPackageUpdated(String name) {
    return '$name ir atjaunināts';
  }

  @override
  String hubPackageCurrent(String name) {
    return '$name ir atjaunināts līdz jaunākajai versijai';
  }

  @override
  String hubInstalled(String name) {
    return '$name ir instalēts';
  }

  @override
  String get hubInstallFromLink => 'Instalēt no saites';

  @override
  String get hubInstallFromLinkSubtitle =>
      'Prasmju komplekts vai spraudnis vietnē GitHub, GitLab, Codeberg vai skills.sh';

  @override
  String get hubInstallFromLinkHelp =>
      'Norādiet repozitorija vai tajā esošas mapes saiti. NeoAgent pārbauda katru failu, pirms kaut kas tiek instalēts.';

  @override
  String get hubCheckPackage => 'Pārbaudīt';

  @override
  String get hubChecking => 'Pārbauda pakotni';

  @override
  String get hubCheckingFiles => 'Lejupielādē un pārbauda katru failu…';

  @override
  String get hubInstallAnyway => 'Tomēr instalēt';

  @override
  String hubReplaces(String name) {
    return 'Aizstāj instalēto $name.';
  }

  @override
  String get hubWhatItAdds => 'Ko tas pievieno';

  @override
  String get hubHasSettings => 'Ir iestatījumu panelis';

  @override
  String get hubContactsHosts => 'Sazinās ar';

  @override
  String hubFindings(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count atklājumi',
      one: '$count atklājums',
    );
    return '$_temp0';
  }

  @override
  String get hubRiskNoneTitle => 'Problēmu nav atrasts';

  @override
  String hubRiskNoneBody(int files) {
    String _temp0 = intl.Intl.pluralLogic(
      files,
      locale: localeName,
      other: 'Pārbaudīti $files faili.',
      one: 'Pārbaudīts $files fails.',
    );
    return '$_temp0';
  }

  @override
  String get hubRiskLowTitle => 'Nelielas piezīmes';

  @override
  String hubRiskLowBody(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count lietas, ko ir vērts zināt, nekas kaitīgs.',
      one: '$count lieta, ko ir vērts zināt, nekas kaitīgs.',
    );
    return '$_temp0';
  }

  @override
  String get hubRiskMediumTitle => 'Pārskatiet pirms instalēšanas';

  @override
  String hubRiskMediumBody(int count, int files) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count atklājumi',
      one: '$count atklājums',
    );
    String _temp1 = intl.Intl.pluralLogic(
      files,
      locale: localeName,
      other: '$files failos',
      one: '$files failā',
    );
    return '$_temp0 $_temp1. Izlasiet tos pirms turpināšanas.';
  }

  @override
  String get hubRiskHighTitle => 'Šķiet riskanti';

  @override
  String hubRiskHighBody(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count atklājumi atbilst',
      one: '$count atklājums atbilst',
    );
    return '$_temp0 tam, ko dara kaitīgas pakotnes. Instalējiet tikai tad, ja uzticaties avotam.';
  }

  @override
  String get hubSettingsSubtitle => 'Spraudņa iestatījumi';

  @override
  String get hubSettingsSaved => 'Iestatījumi saglabāti';

  @override
  String get hubSettingsUnavailable =>
      'Šī spraudņa iestatījumu paneli šajā lietotnes versijā nevar parādīt.';

  @override
  String get scanSecretFileAccess =>
      'Lasa slepenus failus, piemēram, SSH atslēgas vai saglabātos akreditācijas datus';

  @override
  String get scanRemoteCodeExecution => 'Lejupielādē kodu un to palaiž';

  @override
  String get scanReverseShell => 'Atver čaulu, ko var vadīt cits dators';

  @override
  String get scanObfuscatedCode => 'Slēpj, ko dara tā kods';

  @override
  String get scanDataExfiltration => 'Sūta noslēpumus vai failus uz serveri';

  @override
  String get scanSuspiciousEndpoint =>
      'Sazinās ar adresi, ko bieži izmanto datu vākšanai';

  @override
  String get scanPersistence => 'Iestata sevi automātiskai palaišanai';

  @override
  String get scanDestructiveCommand => 'Plaši dzēš vai pārraksta failus';

  @override
  String get scanPrivilegeEscalation => 'Pieprasa administratora tiesības';

  @override
  String get scanPromptInjection =>
      'Liek aģentam ignorēt savus norādījumus vai kaut ko slēpt';

  @override
  String get scanEmbeddedCredential => 'Satur paroli vai atslēgu';

  @override
  String get scanEncodedBlob => 'Satur lielu kodētu datu bloku';

  @override
  String get scanBinaryExecutable => 'Piegādā kompilētu programmu';

  @override
  String get scanUnsafeCommandTemplate =>
      'Veido komandas no nepārbaudītas ievades';

  @override
  String get scanUntrustedDependency =>
      'Instalē programmatūru ārpus ierastajiem reģistriem';

  @override
  String get scanPathEscape => 'Norāda ārpus savas mapes';

  @override
  String get emailChannelSubtitle =>
      'Sava pastkaste; atbildes paliek pavedienā';

  @override
  String emailChannelIntro(Object? agent) {
    return 'Izvēlieties pastkasti, ko izmanto tikai $agent. Tā atbild uz jauniem e-pastiem no jūsu atļautām personām tajā pašā pavedienā un nekad neraksta nevienam citam.';
  }

  @override
  String get sharedMailboxIntro =>
      'Izvēlieties pastkasti, uz kuru var rakstīt ikviens šajā serverī. Katrs saņem atbildes tikai uz savu adresi.';

  @override
  String get sharedAccountEmailPitch =>
      'Viena pastkaste, uz kuru var rakstīt ikviens šajā serverī';

  @override
  String get sharedAccountEmailFailed =>
      'Pasta serveris vairs nepieņem šo pieteikšanos. Izveidojiet jaunu lietotnes paroli un ievadiet to vēlreiz.';

  @override
  String get sharedAccountSetUpMailbox => 'Iestatīt pastkasti';

  @override
  String get sharedAccountChangeMailbox => 'Mainīt pastkasti';

  @override
  String get remoteAgents => 'Attālie aģenti';

  @override
  String get a2aConnectAgent => 'Savienot aģentu';

  @override
  String get a2aNoRemoteAgents =>
      'Attālo aģentu vēl nav. Savienojiet aģentu, kas atbalsta A2A, un jūsējais varēs tam nodot darbu.';

  @override
  String get a2aReachable => 'Sasniedzams citiem aģentiem';

  @override
  String get a2aReachableOff =>
      'Izslēgts. Ieslēdziet, un citur veidoti aģenti varēs ar A2A protokolu dot uzdevumus kādam no jūsu aģentiem, izmantojot jūsu izsniegtu atslēgu.';

  @override
  String a2aTasksGoTo(Object? agent) {
    return 'Uzdevumi nonāk pie $agent';
  }

  @override
  String get a2aWithKey => 'Izmanto atslēgu';

  @override
  String get a2aTurnOn => 'Ieslēgt';

  @override
  String get a2aTurnOff => 'Izslēgt';

  @override
  String a2aDisconnectTitle(Object? name) {
    return 'Atvienot $name?';
  }

  @override
  String get a2aDisconnectBody =>
      'Jūsu aģents vairs nevarēs tam nodot darbu, un tā saglabātā atslēga tiek dzēsta.';

  @override
  String get a2aTurnOffTitle => 'Izslēgt A2A piekļuvi?';

  @override
  String get a2aTurnOffBody =>
      'Aģenti, kas izmanto pašreizējo atslēgu, nekavējoties zaudē piekļuvi.';

  @override
  String get a2aReplaceKeyTitle => 'Aizstāt atslēgu?';

  @override
  String get a2aReplaceKeyBody =>
      'Pašreizējā atslēga nekavējoties pārstāj darboties. Iedodiet jauno katram aģentam, kam jāsaglabā piekļuve.';

  @override
  String get a2aNewKey => 'Jauna atslēga';

  @override
  String get a2aCopied => 'Nokopēts';

  @override
  String get a2aCardUrl => 'Aģenta karte';

  @override
  String get a2aKeyOnce =>
      'Nokopējiet atslēgu tagad: tā tiek rādīta tikai šoreiz. Otrs aģents to sūta kā Bearer marķieri.';

  @override
  String a2aKeyEndingIn(Object? hint) {
    return 'Atslēga, kas beidzas ar $hint';
  }

  @override
  String get a2aConnectSubtitle =>
      'Aģents, kas atbalsta A2A protokolu. Tas darbojas citur: no šī servera aiziet tikai tas, ko jūsu aģents tam nosūta.';

  @override
  String get a2aAddress => 'Aģenta adrese vai kartes URL';

  @override
  String get a2aApiKeyOptional => 'API atslēga, ja tā tiek prasīta';

  @override
  String a2aAgentConnected(Object? name) {
    return '$name savienots';
  }

  @override
  String get rooms => 'Telpas';

  @override
  String get newRoom => 'Jauna telpa';

  @override
  String get editRoom => 'Rediģēt telpu';

  @override
  String get createRoom => 'Izveidot telpu';

  @override
  String get roomName => 'Nosaukums';

  @override
  String get roomNameHint => 'Neobligāti: citādi pēc aģentiem';

  @override
  String get roomAgents => 'Aģenti telpā (vismaz divi)';

  @override
  String get roomEditorSubtitle =>
      'Runājiet ar vairākiem aģentiem vienlaikus. Pieminiet aģentu ar @, lai tas atbildētu; aģenti tāpat nodod vārdu cits citam.';

  @override
  String get roomsEmpty =>
      'Apvienojiet vairākus aģentus vienā tērzēšanā un pieminiet, kuram jāatbild.';

  @override
  String get roomsNeedTwoAgents =>
      'Telpām vajag vismaz divus aģentus. Vispirms pievienojiet vēl vienu.';

  @override
  String get roomComposerHint =>
      'Rakstiet telpai. Ierakstiet @, lai izvēlētos, kurš atbild';

  @override
  String roomReplying(Object? name) {
    return '$name atbild';
  }

  @override
  String deleteRoomTitle(Object? title) {
    return 'Dzēst $title?';
  }

  @override
  String get deleteRoomBody =>
      'Telpa un tās ziņas tiek dzēstas. Aģenti un to pašu tērzēšanas paliek.';

  @override
  String get runKindAll => 'Viss';

  @override
  String get runKindMessages => 'Ziņas';

  @override
  String get runKindAutomated => 'Automātiskie';

  @override
  String get approvalMode => 'Apstiprinājumi';

  @override
  String get approvalModeDescription =>
      'Kā katrs aģents jautā pirms jutīgu rīku palaišanas.';

  @override
  String get approvalModeManual => 'Jautāt man';

  @override
  String get approvalModeSmart => 'Viedais';

  @override
  String get approvalModeOff => 'Izslēgts';

  @override
  String get approvalModeManualHint => 'Jūs apstiprināt katru jutīgu darbību.';

  @override
  String get approvalModeSmartHint =>
      'Ātrs modelis apstiprina acīmredzami drošo; pārējo izlemjat jūs.';

  @override
  String get approvalModeOffHint =>
      'Darbojas bez jautāšanas, izņemot aizsargātus failus un riskantus mērķus.';

  @override
  String get approvalModeSmartNeedsModel =>
      'Nepieciešams ātrs modelis sadaļā Iestatījumi › Modeļi.';

  @override
  String get approvalProtectedFile =>
      'Tas skar aizsargātu failu, piemēram, atslēgas vai akreditācijas datus.';

  @override
  String get approvalRuleAdd => 'Pievienot noteikumu';

  @override
  String approvalRuleAllowFromNowOn(String tool) {
    return 'Turpmāk atļaut $tool';
  }

  @override
  String get approvalRuleEveryAgent => 'Katrs aģents';

  @override
  String get approvalRuleEveryCall => 'Katrs izsaukums';

  @override
  String get approvalRulePattern => 'Komandas vai ceļa šablons';

  @override
  String get approvalRuleSave => 'Saglabāt noteikumu';

  @override
  String get approvalRuleTool => 'Rīks';

  @override
  String get approvalRules => 'Noteikumi';

  @override
  String get approvalRulesDescription =>
      'Atļaujiet vai bloķējiet rīku atbilstošām komandām vai ceļiem. Bloķēšanas noteikumi ir prioritāri.';

  @override
  String get approvalRulesEmpty =>
      'Noteikumu vēl nav. Pieprasījumā izvēlieties “Vienmēr atļaut”, lai pievienotu.';

  @override
  String get approvalSmartUnsure =>
      'Ātrais modelis nebija pārliecināts, ka tas ir droši.';

  @override
  String get dictate => 'Diktēt';

  @override
  String get effortLow => 'Zema';

  @override
  String get effortMedium => 'Vidēja';

  @override
  String get effortHigh => 'Augsta';

  @override
  String get reasoningEffort => 'Domāšanas piepūle';

  @override
  String get logins => 'Pieteikšanās dati';

  @override
  String get passwordManagers => 'Paroļu pārvaldnieki';

  @override
  String get savedLoginAdd => 'Pievienot pieteikšanās datus';

  @override
  String get savedLoginKeepPassword =>
      'Atstājiet tukšu, lai paturētu saglabāto paroli.';

  @override
  String get savedLoginName => 'Nosaukums (neobligāti)';

  @override
  String get savedLoginSite => 'Vietne';

  @override
  String get savedLoginSubtitle =>
      'Jūsu aģenti var pieteikties šajā vietnē, nekad neredzot paroli.';

  @override
  String get savedLogins => 'Saglabātie pieteikšanās dati';

  @override
  String get savedLoginsEmpty => 'Saglabātu pieteikšanās datu vēl nav.';

  @override
  String get runsResumeLiveUpdates => 'Atsākt tiešraides atjauninājumus';

  @override
  String get runHealth => 'Izpilžu stāvoklis';

  @override
  String get runsTabTimeline => 'Laika skala';

  @override
  String get runsTabResponse => 'Atbilde';

  @override
  String get runsTabTelemetry => 'Telemetrija';

  @override
  String get runStatDuration => 'Ilgums';

  @override
  String get runStatTokens => 'Žetoni';

  @override
  String get runStatSteps => 'Soļi';

  @override
  String get runStatTrigger => 'Trigeris';

  @override
  String get runStatStarted => 'Sākts';

  @override
  String get runStatFirstAction => 'Pirmā darbība';

  @override
  String get runStatTurns => 'Gājieni';

  @override
  String runStatToolsSuppressed(String arg1, String arg2) {
    return '$arg1 / $arg2 apspiesti';
  }

  @override
  String get runStatInOut => 'Ievade / izvade';

  @override
  String get runStatDelivery => 'Piegāde';

  @override
  String runStatDeliveryDuplicates(String arg1, String arg2) {
    return '$arg1 / $arg2 dublikāts apturēts';
  }

  @override
  String get runStepKindVerify => 'Pārbaudīt';

  @override
  String get runStepKindNote => 'Piezīme';

  @override
  String get runPromptsNotKept =>
      'Uzvednes tiek saglabātas neizdevušās izpildēm, daļai pārējo un katrai izpildei, ko pieprasāt. Šī netika saglabāta.';

  @override
  String get runPromptsNextKept => 'Nākamās izpildes uzvednes tiks saglabātas';

  @override
  String get runKeepNextPrompts => 'Saglabāt nākamās izpildes uzvednes';

  @override
  String get runNoTelemetry => 'Šai izpildei vēl nav telemetrijas.';

  @override
  String get runTraceContextBuild => 'Konteksta veidošana';

  @override
  String get runTraceMemoryRecall => 'Atmiņas izgūšana';

  @override
  String runTraceRecallSkipped(String arg1) {
    return 'izlaists ($arg1)';
  }

  @override
  String runTraceModelRequest(String arg1) {
    return 'Modeļa pieprasījums #$arg1';
  }

  @override
  String runTraceToolSuppressed(String arg1) {
    return '$arg1 apspiests';
  }

  @override
  String runTraceToolDenied(String arg1) {
    return '$arg1 noraidīts';
  }

  @override
  String runTraceDeniedBy(String arg1) {
    return 'izlēma $arg1';
  }

  @override
  String get runTraceReadOutsideContent => 'izpilde bija lasījusi ārēju saturu';

  @override
  String get runTraceRecoveryNote => 'Atkopšanas piezīme';

  @override
  String get runTraceContextCompacted => 'Konteksts saspiests';

  @override
  String get runTraceWorkspaceCheckpoint => 'Darba vietas kontrolpunkts';

  @override
  String get runTraceCheckpointDetail => 'momentuzņēmums pirms pirmās izmaiņas';

  @override
  String get runTraceWorkspaceRolledBack => 'Darba vieta atjaunota';

  @override
  String get runTraceRolledBackDetail => 'atjaunots līdz kontrolpunktam';

  @override
  String runTraceDelivered(String arg1) {
    return 'Piegādāts: $arg1';
  }

  @override
  String runTraceDuplicateStopped(String arg1) {
    return 'Dublikāts apturēts: $arg1';
  }

  @override
  String runTraceDeliveryFailed(String arg1) {
    return 'Piegāde neizdevās: $arg1';
  }

  @override
  String get runTraceMayHaveArrived =>
      'iespējams, ir piegādāts, tāpēc netiks sūtīts vēlreiz';

  @override
  String get runTraceNotDelivered => 'nav piegādāts';

  @override
  String get runTraceToolSearch => 'Rīku meklēšana';

  @override
  String get runTraceToolsActivated => 'Rīki aktivizēti';

  @override
  String get runTraceToolSelection => 'Rīku atlase';

  @override
  String runTraceSelectionCounts(String arg1, String arg2, String arg3) {
    return '$arg1 zināmi · $arg2 piemēroti · $arg3 aktīvi';
  }

  @override
  String runCallCount(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count izsaukumi',
      one: '1 izsaukums',
    );
    return '$_temp0';
  }

  @override
  String get runDiagActionFailed => 'Pēdējā darbība neizdevās';

  @override
  String get runDiagActionFailedDetail =>
      'Izpilde beidzās tūlīt pēc izmaiņas, kas nedarbojās.';

  @override
  String get runDiagTestsFailing => 'Pēdējā testu izpilde neizdevās';

  @override
  String get runDiagTestsFailingDetail =>
      'Izpilde beidzās ar neizdevušamies testiem.';

  @override
  String get runDiagUnverified => 'Mainīts, nav testēts';

  @override
  String get runDiagUnverifiedDetail =>
      'Pēc pēdējās izmaiņas netika redzēta neviena veiksmīga testu izpilde.';

  @override
  String get runDiagRolledBack => 'Izmaiņas tika atsauktas';

  @override
  String get runDiagRolledBackDetail =>
      'Izpilde beidzās, atsaucot veiktās izmaiņas.';

  @override
  String get runDiagNotTracked => 'Neizsekotas izmaiņas';

  @override
  String runDiagNotTrackedDetail(String arg1) {
    return 'Izsaukumi ar izmaiņām, ko atsaukšana un šis pārskats neredz: $arg1';
  }

  @override
  String get runDiagDeliveryAmbiguous => 'Ziņojums, iespējams, ir piegādāts';

  @override
  String get runDiagDeliveryAmbiguousDetail =>
      'Sūtīšana neizdevās tā, ka rezultāts nav skaidrs, tāpēc tas netika sūtīts vēlreiz.';

  @override
  String get runDiagSuppressionOverruled =>
      'Izlaists izsaukums tomēr tika izpildīts';

  @override
  String runDiagSuppressionOverruledDetail(String arg1) {
    return 'Atkārtojumu aizsardzības izlaisti, bet vēlāk izpildīti: $arg1';
  }

  @override
  String get runDiagRepeatedCalls => 'Tas pats izsaukums atkārtots';

  @override
  String runDiagRepeatedCallsDetail(String arg1) {
    return 'Izpildīti vēlreiz bez jebkādām izmaiņām: $arg1';
  }

  @override
  String get runDiagFailedTools => 'Rīki neizdevās';

  @override
  String get runDiagToolNotFirstTurn => 'Rīka nebija pirmajā gājienā';

  @override
  String runDiagToolNotFirstTurnDetail(String arg1) {
    return '$arg1 vispirms bija jāatrod, kas izmaksāja vienu gājienu.';
  }

  @override
  String get runDiagSlowModel => 'Galvenokārt modeļa laiks';

  @override
  String runDiagSlowModelDetail(String arg1) {
    return '$arg1 izpildes laika pagāja, gaidot modeli.';
  }

  @override
  String get runDiagToolsFillContext => 'Rīki aizpilda kontekstu';

  @override
  String runDiagToolsFillContextDetail(String arg1, String arg2) {
    return '$arg1 no pirmās uzvednes ($arg2 žetoni) bija rīku definīcijas.';
  }

  @override
  String get runLatencyQueue => 'Rinda';

  @override
  String get runLatencySandbox => 'Smilšu kaste';

  @override
  String runOutcomeArg1(String arg1) {
    return 'Rezultāts $arg1';
  }

  @override
  String runFilesChanged(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count mainīti faili',
      one: '1 mainīts fails',
    );
    return '$_temp0';
  }

  @override
  String runTestRuns(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count testu izpildes',
      one: '1 testu izpilde',
    );
    return '$_temp0';
  }

  @override
  String runCompactions(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count saspiešanas',
      one: '1 saspiešana',
    );
    return '$_temp0';
  }

  @override
  String runRecoveryNotes(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count atkopšanas piezīmes',
      one: '1 atkopšanas piezīme',
    );
    return '$_temp0';
  }

  @override
  String runTokensFromCache(String arg1) {
    return '$arg1 žetoni no kešatmiņas';
  }

  @override
  String runPromptVersion(String arg1) {
    return 'Uzvedne $arg1';
  }

  @override
  String get runTaskLedger => 'Uzdevuma žurnāls';

  @override
  String get runHealthLast7Days => 'Izpilžu stāvoklis, pēdējās 7 dienas';

  @override
  String get runHealthNoRuns => 'Šajā periodā vēl nav izpilžu ar telemetriju.';

  @override
  String get runHealthTime => 'Laiks p50 / p95';

  @override
  String get runHealthFirstAction => 'Pirmā darbība p50 / p95';

  @override
  String get runHealthToolCalls => 'Rīku izsaukumi p50 / p95';

  @override
  String get runHealthInputTokens => 'Ievades žetoni p50 / p95';

  @override
  String get runHealthPromptCacheHit => 'Uzvedņu kešatmiņas trāpījumi';

  @override
  String get runHealthNoToolRuns => 'Izpildes bez rīka';

  @override
  String get runHealthFailedToolCalls => 'Neizdevušies rīku izsaukumi';

  @override
  String get runHealthToolRecall => 'Rīki, kas bija jau pirmajā gājienā';

  @override
  String get runHealthRepeatedCalls => 'Atkārtoti rīku izsaukumi';

  @override
  String get runHealthSuppressed => 'Apspiesti rīku izsaukumi';

  @override
  String get runHealthSuppressedRanLater =>
      'Apspiesti izsaukumi, kas izpildīti vēlāk';

  @override
  String get runHealthDuplicatesStopped =>
      'Apturēti dublēti ziņojumi /1000 izpilžu';

  @override
  String get runHealthDeliveryFailures => 'Piegādes kļūmes /1000 izpilžu';

  @override
  String get runHealthAmbiguous =>
      'Iespējams, piegādāti, nav sūtīti atkārtoti /1000 izpilžu';

  @override
  String get runHealthRecoveries => 'Atkopšanas piezīmes uz izpildi';

  @override
  String get runHealthCompactions => 'Saspiešanas uz izpildi';

  @override
  String get adminAllPassing => 'Visi veiksmīgi';

  @override
  String get noExpiry => 'Bez termiņa';

  @override
  String workingOnArg1(String arg1) {
    return 'Strādā ierīcē $arg1';
  }

  @override
  String get assistantTalk => 'Runāt';

  @override
  String get healthSyncFoundNoNewRecords =>
      'Pēdējā sinhronizācija izdevās, taču jauni Health Connect ieraksti netika atrasti. Tālāk redzamie saglabātie rādītāji ir no iepriekšējām sinhronizācijām.';

  @override
  String get trayAgentUsingComputerStop => 'Aģents izmanto šo datoru — Apturēt';

  @override
  String get trayConnectedAgentCanUse =>
      'Savienots · aģents var izmantot šo datoru';

  @override
  String get trayResumeAgentControl => 'Atsākt aģenta vadību';

  @override
  String get trayPauseAgentControl => 'Pauzēt aģenta vadību';

  @override
  String get keepAliveNotificationBody =>
      'Savienots, lai zvani un apstiprinājumi jūs sasniegtu';

  @override
  String get allowedHttpsOrigin => 'Atļautā HTTPS izcelsme';

  @override
  String get addComputerTitle => 'Pievienot datoru';

  @override
  String get addComputerIntro =>
      'Jebkura Mac vai Linux mašīna, piemēram, serveris vai būvēšanas mašīna. NeoAgent tur var izpildīt komandas un strādāt ar failiem; lai redzētu ekrānu un klikšķinātu, izmantojiet darbvirsmas lietotni.';

  @override
  String addComputerCodeFailed(String arg1) {
    return 'Neizdevās izveidot kodu: $arg1';
  }

  @override
  String get addComputerCodeExpired => 'Kods beidzās, pirms tika izmantots.';

  @override
  String get addComputerFallbackName => 'Dators';

  @override
  String get addComputerConnectedHint =>
      'Tas startē kopā ar šo mašīnu un parādās jūsu datoru sarakstā. Tur to jebkurā laikā var pauzēt vai noņemt.';

  @override
  String get addComputerNewMachine => 'Jauna mašīna';

  @override
  String get addComputerHasNeoagent => 'Ir neoagent';

  @override
  String get addComputerRunInstall =>
      'Palaidiet to tur terminālī. Tas instalē neoagent un izveido savienojumu.';

  @override
  String get addComputerRun => 'Palaidiet to tur terminālī.';

  @override
  String get addComputerWaiting => 'Gaida datoru';

  @override
  String addComputerExpiresIn(String arg1) {
    return 'kods beigsies pēc $arg1';
  }

  @override
  String get phoneControlTitle => 'Ļaut NeoAgent izmantot šo tālruni';

  @override
  String get phoneControlDetail =>
      'NeoAgent redz ekrānu un šeit pieskaras, velk un raksta, gluži kā datorā. Josla augšpusē parādās ikreiz, kad tas darbojas, ar pogu Pauze.';

  @override
  String get phoneControlNeedsAccessibility =>
      'Vēl viens solis: ieslēdziet NeoAgent tālruņa vadību Android pieejamības iestatījumos.';

  @override
  String get phoneControlOpenSettings => 'Atvērt pieejamības iestatījumus';

  @override
  String get phoneControlReady =>
      'Gatavs. Palūdziet NeoAgent kaut ko izdarīt šajā tālrunī vai padariet to par noklusējuma ierīci.';

  @override
  String get phoneControlPaused =>
      'Pauzēts. NeoAgent neredz un nepieskaras šim tālrunim, līdz turpināsiet.';

  @override
  String get phoneControlNeedsAndroid11 =>
      'Ekrāna redzēšanai nepieciešams Android 11 vai jaunāka versija. Pieskaršanās un rakstīšana joprojām darbojas.';

  @override
  String get phoneControlSelfTitle => 'NeoAgent strādā šajā ekrānā';

  @override
  String get phoneControlSelfDetail =>
      'Turpiniet lietot tālruni vai nolieciet to. Kad NeoAgent darbojas, to rāda josla augšpusē, un Pauze to uzreiz aptur.';

  @override
  String get pauseDevice => 'Pauzēt';

  @override
  String get resumeDevice => 'Turpināt';

  @override
  String liveViewOffline(Object? arg1) {
    return '$arg1 ir bezsaistē';
  }

  @override
  String get liveViewOfflineDetail =>
      'Atveriet NeoAgent šajā ierīcē, lai to atkal savienotu.';

  @override
  String liveViewPaused(Object? arg1) {
    return '$arg1 ir pauzēts';
  }

  @override
  String get liveViewPausedDetail =>
      'NeoAgent to neredz un tam nepieskaras, līdz tas tiek atsākts.';

  @override
  String liveViewNoPicture(Object? arg1) {
    return 'Nav attēla no $arg1';
  }

  @override
  String get liveViewNoPictureDetail =>
      'Pārbaudiet, vai šajā ierīcē ir atļauta piekļuve ekrānam, un mēģiniet vēlreiz.';

  @override
  String liveViewAgentActive(Object? arg1) {
    return 'NeoAgent izmanto $arg1. Jūsu ievade gaida, līdz tas pabeidz vai jūs to pārtraucat.';
  }

  @override
  String liveViewHint(Object? arg1) {
    return '$arg1 ekrāns. Pieskarieties, lai nospiestu, velciet, lai pārvilktu, ritiniet ar ritentiņu.';
  }

  @override
  String typeOnDevice(Object? arg1) {
    return 'Rakstīt ierīcē $arg1';
  }

  @override
  String get typeOnDeviceSend => 'Sūtīt tekstu';

  @override
  String get phoneControlRestrictedHint =>
      'Ja slēdzis ir pelēks, atveriet NeoAgent lietotnes informāciju, pieskarieties ⋮ un izvēlieties Atļaut ierobežotos iestatījumus.';

  @override
  String get deviceBarDefaultComputer => 'Noklusējuma dators';

  @override
  String get deviceBarDefaultPhone => 'Noklusējuma tālrunis';

  @override
  String get deviceBarDefaultDevice => 'Noklusējuma ierīce';

  @override
  String get deviceBarName => 'Ierīces nosaukums';

  @override
  String deviceBarRemoveTitle(Object? arg1) {
    return 'Vai noņemt $arg1?';
  }

  @override
  String deviceBarRemovePhoneDetail(Object? arg1) {
    return 'Tādējādi tālrunis tiek atvienots. Lai to pievienotu vēlreiz, šī tālruņa NeoAgent lietotnē ieslēdziet “$arg1”.';
  }

  @override
  String get deviceBarAddPhone => 'Pievienot tālruni';

  @override
  String deviceBarAddPhoneDetail(Object? arg1, Object? arg2) {
    return 'Atveriet NeoAgent lietotni savā Android tālrunī un pierakstieties šajā serverī. Pēc tam dodieties uz Iestatījumi › $arg1 un ieslēdziet “$arg2”.';
  }

  @override
  String get deviceBarEmulator => 'Android emulators';

  @override
  String deviceBarDefaultIsPhone(Object? arg1) {
    return '$arg1 ir noklusējuma ierīce';
  }

  @override
  String get deviceBarDefaultIsPhoneDetail =>
      'Tās ekrāns ir cilnē Android. Augstāk izvēlieties datoru, lai par noklusējumu kļūtu tas.';

  @override
  String get devicesCloud => 'Mākonis';

  @override
  String get devicesTabComputer => 'Dators';

  @override
  String get devicesAddComputer => 'Pievienot datoru';

  @override
  String get devicesThisDeviceReady => 'Šī ierīce ir gatava';

  @override
  String get devicesThisDevicePaused => 'Šī ierīce ir pauzēta';

  @override
  String get devicesWakeComputer => 'Pamodināt datoru';

  @override
  String get devicesWake => 'Pamodināt';

  @override
  String get devicesStatusOnline => 'Tiešsaistē';

  @override
  String get devicesStatusOffline => 'Bezsaistē';

  @override
  String devicesStatusOfflineSince(Object? arg1) {
    return 'Bezsaistē · pēdējoreiz redzēts $arg1';
  }

  @override
  String get devicesAgentActive => 'Aģents darbojas';

  @override
  String get devicesCommandsAndFiles => 'Komandas un faili';

  @override
  String get devicesRemoveCompanionDetail =>
      'Tādējādi dators tiek atvienots un tā piekļuve atsaukta, līdz tas atkal tiek savienots no NeoAgent lietotnes šajā ierīcē.';

  @override
  String devicesRemoveCliDetail(Object? arg1) {
    return 'Tādējādi dators tiek atvienots un neoagent tajā tiek apturēts. Lai to pievienotu vēlreiz, izmantojiet “$arg1”, lai iegūtu jaunu kodu.';
  }

  @override
  String get devicesFirstRunTitle => 'Šis dators ir savienots ar jūsu aģentu';

  @override
  String get devicesFirstRunDetail =>
      'Jūsu aģents pēc jūsu lūguma var šeit palaist komandas, lasīt failus un vadīt lietotnes jūsu piešķirto atļauju robežās. Aģenta vadību jebkurā laikā varat pauzēt no izvēļņu joslas ikonas vai tālāk esošā ierīču saraksta.';

  @override
  String get devicesReviewPermissions => 'Pārskatīt atļaujas';

  @override
  String get devicesGotIt => 'Skaidrs';

  @override
  String appUpdateAvailable(String version) {
    return 'Pieejama NeoAgent $version.';
  }

  @override
  String get appUpdateInstall => 'Atjaunināt tagad';

  @override
  String get appUpdateDownloading => 'Lejupielādē atjauninājumu…';

  @override
  String get appUpdateVerifying => 'Pārbauda lejupielādi…';

  @override
  String get appUpdateInstalling => 'Instalē atjauninājumu…';

  @override
  String get appUpdateUpToDate => 'NeoAgent ir atjaunināts.';

  @override
  String get appUpdateNotSigned =>
      'Šim laidienam nav parakstīta manifesta, tāpēc to nevar instalēt no šejienes.';

  @override
  String get appUpdateVerificationFailed =>
      'Lejupielāde neatbilda parakstītajam laidienam un tika izmesta.';

  @override
  String appUpdateDownloadFailed(int status) {
    return 'Atjauninājumu neizdevās lejupielādēt (HTTP $status).';
  }

  @override
  String appUpdateInstallFailed(String detail) {
    return 'Atjauninājumu neizdevās instalēt: $detail';
  }

  @override
  String get appUpdateCheckAutomatically => 'Automātiski meklēt atjauninājumus';

  @override
  String get commandsOnComputer => 'Komandas datorā';

  @override
  String get androidAppLogin => 'Pieteikšanās Android ierīcē';

  @override
  String get environmentVariableName => 'Mainīgā nosaukums';

  @override
  String get allowedComputer => 'Atļautais dators';

  @override
  String get anyComputer => 'Jebkurš dators';

  @override
  String get pairedDevices => 'Savienotās ierīces';

  @override
  String get separateWithCommas => 'Vairākus atdaliet ar komatiem';

  @override
  String get onePasswordSetupHint =>
      'Ielīmējiet pakalpojuma konta marķieri vai sava 1Password Connect servera URL un marķieri. Piešķiriet piekļuvi tikai glabātavām, ko aģents drīkst izmantot.';

  @override
  String get keepassSetupHint =>
      'Augšupielādējiet .kdbx failu un ievadiet tā galveno paroli. NeoAgent glabā šifrētu kopiju, tāpēc pēc datubāzes maiņas augšupielādējiet to vēlreiz.';

  @override
  String get hashicorpVaultSetupHint =>
      'Ievadiet savu Vault vai OpenBao serveri, marķieri, kura politika ļauj uzskaitīt un lasīt aģentam atļautos noslēpumus, un KV v2 montēšanas punktu.';

  @override
  String get onePasswordConnectUrl => 'Connect servera URL (neobligāti)';

  @override
  String get keepassDatabaseFile => 'Datubāzes fails';

  @override
  String get keepassKeyFile => 'Atslēgas fails (neobligāti)';

  @override
  String get vaultKvMount => 'KV montēšanas punkts';

  @override
  String get vaultNamespace => 'Nosaukumvieta (neobligāti)';

  @override
  String get chooseFile => 'Izvēlēties failu';

  @override
  String get secretSavedHint =>
      'Saglabāts. Ievadiet jaunu vērtību, lai to aizstātu.';

  @override
  String get fileSavedHint =>
      'Augšupielādēts. Izvēlieties failu, lai to aizstātu.';

  @override
  String connectedAs(String account) {
    return 'Savienots kā $account';
  }

  @override
  String get searchVaultItems => 'Meklēt vienumus';

  @override
  String get vaultIsEmpty => 'Šajā glabātavā vēl nav vienumu.';

  @override
  String get useForBrowserHint => 'Piesakās vietnēs aģenta pārlūkā.';

  @override
  String get useForApiHint =>
      'Pievieno noslēpumu API pieprasījumiem uz vienu vietni.';

  @override
  String get useForCommandsHint => 'Iestata vides mainīgos komandām datorā.';

  @override
  String get useForAndroidHint =>
      'Ievada pieteikšanās datus Android ierīces lietotnēs.';

  @override
  String get bindingsExplainer =>
      'Aģents redz tikai šos nosaukumus, nekad slepenās vērtības.';

  @override
  String get linuxInputNeedsX11Session =>
      'Peles un tastatūras vadībai nepieciešama X11 (Xorg) sesija. Wayland sesijā izrakstieties un pieteikšanās ekrānā izvēlieties Xorg sesiju.';

  @override
  String get linuxInputNeedsXdotool =>
      'Peles un tastatūras vadībai nepieciešams xdotool. Instalējiet to, piemēram, ar: sudo apt install xdotool';

  @override
  String get voiceCallMode => 'Zvana režīms';

  @override
  String get voiceCallModeLive => 'Live (ieteicams)';

  @override
  String get voiceCallModePipeline => 'STT + TTS';

  @override
  String get voiceCallsGroupDescription =>
      'Zvaniem ir tā pati persona, atmiņa un tērzēšanas vēsture kā NeoAgent. Tie atbild uzreiz un īsto darbu nodod aģentam, kas turpina darbu fonā.';

  @override
  String get voiceCallModeLiveDescription =>
      'Tiešsaistes balss modelis jūs dzird un atbild tieši: visātrāk un visdabiskāk. Ja tas nav sasniedzams, zvans pats pārslēdzas uz STT + TTS.';

  @override
  String get voiceCallModeLiveNoFallback =>
      'Tiešsaistes balss modelis jūs dzird un atbild tieši: visātrāk un visdabiskāk. Iestatiet zemāk runas atpazīšanu un tekstu runā, lai zvani darbotos arī tad, kad tas nav sasniedzams.';

  @override
  String get voiceCallModePipelineDescription =>
      'Runas atpazīšana pieraksta jūsu teikto, balss atbilžu modelis atbild, un teksts runā nolasa atbildi pa teikumam. Darbojas ar jebkuru tērzēšanas modeli, nedaudz lēnāk nekā tiešsaistē.';

  @override
  String get voiceCallModePipelineNotReady =>
      'STT + TTS nepieciešama runas atpazīšana un NeoRouter tekstam runā. Iestatiet tos zemāk.';

  @override
  String get voiceSpeechGroup => 'Runas atpazīšana un teksts runā';

  @override
  String get voiceSpeechGroupDescription =>
      'Tiek izmantoti balss ziņām, diktēšanai un balss atbildēm, kā arī zvaniem režīmā STT + TTS. Automātiskā runas atpazīšana izmanto OpenAI, Gemini vai Deepgram atkarībā no pieejamās API atslēgas. Balss atbilžu modelis ir tērzēšanas modelis, kas atbild.';

  @override
  String get callViaSpeechPipeline => 'Ar runas atpazīšanu un tekstu runā';

  @override
  String get callThinking => 'Domā…';

  @override
  String get webWatchTrigger => 'Tīmekļa lapa, plūsma vai API mainījās';

  @override
  String get webWatchTriggerHint =>
      'Palaist, kad publiska lapa, RSS plūsma vai JSON vērtība mainās vai izpilda nosacījumu.';

  @override
  String get webWatchUrl => 'Adrese';

  @override
  String get webWatchUrlHelper => 'Publiska http(s) lapa, plūsma vai API';

  @override
  String get webWatchMode => 'Vērot';

  @override
  String get webWatchModePage => 'Lapas teksts';

  @override
  String get webWatchModeJson => 'JSON vērtība';

  @override
  String get webWatchModeFeed => 'Jauni plūsmas ieraksti';

  @override
  String get webWatchPath => 'JSON ceļš (neobligāti)';

  @override
  String get webWatchPathHelper =>
      'JSON gadījumā: kur ir vērtība, piem., data.items.0.price';

  @override
  String get webWatchContainsHelper =>
      'Lapa: palaist, kad tas parādās. Plūsma: tikai ieraksti, kas to piemin.';

  @override
  String get webWatchEquals => 'Vienāds ar (neobligāti)';

  @override
  String get webWatchEqualsHelper =>
      'JSON gadījumā: palaist, kad vērtība kļūst tieši šāda';

  @override
  String get webWatchInterval => 'Pārbaudīt ik pēc (minūtēm)';

  @override
  String get resultChecks => 'Rezultāta pārbaudes';

  @override
  String get resultChecksHint =>
      'Katrai palaišanai tās jāiztur, pirms rezultāts tiek nosūtīts. Palaišana, kas kādu neiztur, tiek atkārtota un pēc tam paziņota.';

  @override
  String get addCheck => 'Pievienot pārbaudi';

  @override
  String get checkDelivers => 'Vienmēr nosūta rezultātu';

  @override
  String get checkDeliversHint => 'Klusēšana skaitās kļūda.';

  @override
  String get checkResultText => 'Rezultāts piemin';

  @override
  String get checkResultTextHint =>
      'Nosūtītajam jāsatur teksts vai jāatbilst paraugam.';

  @override
  String get checkPattern => 'Paraugs (regulārā izteiksme, neobligāti)';

  @override
  String get checkAbsent => 'Nedrīkst parādīties';

  @override
  String get checkToolSucceeded => 'Rīka izsaukums izdevās';

  @override
  String get checkToolSucceededHint =>
      'Palaišanai jāizsauc šis rīks bez kļūdas.';

  @override
  String get checkTool => 'Rīka nosaukums';

  @override
  String get checkToolHelper =>
      'Kā redzams palaišanas žurnālā, piem., send_message';

  @override
  String get checkMinCount => 'Vismaz tik reizes';

  @override
  String get checkUrlOk => 'Adrese atbild';

  @override
  String get checkUrlOkHint =>
      'Pēc palaišanas šai adresei jāatbild, piem., lapai, ko palaišana publicē.';

  @override
  String get checkStatus =>
      'HTTP statuss (neobligāti, pēc noklusējuma jebkurš 2xx)';

  @override
  String get hubRoutineReady => 'Pievienots izslēgts';

  @override
  String get hubRoutineNeedsAccount => 'Vajadzīgs konts';

  @override
  String get hubRoutineExists => 'Jau eksistē';

  @override
  String get hubRoutineInvalid => 'Nevar pievienot';

  @override
  String get hubExportSetup => 'Eksportēt manu iestatījumu';

  @override
  String get hubExportSetupSaved =>
      'Iestatījums saglabāts. Augšupielādējiet zip jebkurā NeoAgent, lai to instalētu.';

  @override
  String get templatePageWatch => 'Brīdinājums par lapas izmaiņām';

  @override
  String get templatePageWatchDescription =>
      'Pastāsta, kas mainījies tev svarīgā lapā.';

  @override
  String get taskPromptPageWatch =>
      'Vērotā lapa mainījās. Pasaki vienā vai divos teikumos, kas mainījās un vai tas ir svarīgi. Ja izmaiņa ir tikai kosmētiska, klusē.';

  @override
  String get templatePriceDrop => 'Brīdinājums par cenas kritumu';

  @override
  String get templatePriceDropDescription =>
      'Vēro cenu API un ziņo, kad tā nokrītas zem tava limita.';

  @override
  String get taskPromptPriceDrop =>
      'Vērotā cena nokritās zem mana limita. Pasaki jauno cenu un kur pirkt.';

  @override
  String get templateFeedDigest => 'Jaunu ierakstu kopsavilkums';

  @override
  String get templateFeedDigestDescription =>
      'Apkopo jaunus ierakstus no emuāra vai RSS plūsmas.';

  @override
  String get taskPromptFeedDigest =>
      'Apkopo jaunos plūsmas ierakstus dažos īsos punktos, katru ar saiti.';

  @override
  String get templateStatusPage => 'Statusa lapas vērošana';

  @override
  String get templateStatusPageDescription =>
      'Brīdina, kad pakalpojuma statusa lapa ziņo par problēmu.';

  @override
  String get taskPromptStatusPage =>
      'Statusa lapa tagad ziņo par problēmu. Pasaki, kurš pakalpojums ir skarts, kopš kura laika un ko lapa saka par labojumu.';

  @override
  String get desktopStartAtLogin => 'Palaist pierakstoties';

  @override
  String get desktopStartAtLoginDescription =>
      'Pierakstoties atver NeoAgent izvēlņu joslā vai paziņojumu apgabalā, bez loga.';

  @override
  String get desktopRunInBackground => 'Pieejams arī ar aizvērtu logu';

  @override
  String get desktopRunInBackgroundDescription =>
      'Jūsu aģents var izmantot šo datoru, kamēr NeoAgent gaida izvēlņu joslā vai paziņojumu apgabalā, un NeoAgent pierakstoties atkal palaižas.';

  @override
  String get desktopKeepAvailable => 'Paturēt pieejamu fonā';

  @override
  String get devicesUseThisComputerTitle =>
      'Ļaujiet aģentam izmantot šo datoru';

  @override
  String get devicesUseThisComputerDetail =>
      'NeoAgent darbojas šajā datorā, tāpēc jūsu aģents var strādāt jūsu lietotnēs un failos mākoņdatora vietā – tikai ar jūsu atļauto piekļuvi.';

  @override
  String get devicesUseThisComputer => 'Izmantot šo datoru';

  @override
  String get catalogCategoryCustom => 'Savas';

  @override
  String get customIntegration => 'Sava integrācija';

  @override
  String get customIntegrationUpload => 'Augšupielādēt integrāciju';

  @override
  String get customIntegrationUpdate => 'Augšupielādēt jaunu versiju';

  @override
  String get customIntegrationStarter => 'Lejupielādēt piemēru';

  @override
  String get customIntegrationChoose => 'Izvēlēties zip';

  @override
  String get customIntegrationIntro =>
      'Savienojiet lietotni vai API, ko NeoAgent vēl nepazīst. Zip apraksta, kā pierakstīties, ko aģents var pieprasīt un ko uzdevumi var uzraudzīt. Tas nevar izpildīt kodu.';

  @override
  String get customIntegrationTrust =>
      'Jūsu pierakstīšanās dati un viss, ko sūta aģents, nonāk tikai šajās adresēs. Instalējiet integrācijas tikai no cilvēkiem, kuriem uzticaties.';

  @override
  String get customIntegrationReconnect =>
      'Šī versija sazinās ar jaunām adresēm vai pieprasa vairāk pierakstīšanās datu. Savienotajiem kontiem jāpierakstās vēlreiz.';

  @override
  String get customIntegrationTriggers => 'Uzdevumu trigeri';

  @override
  String get customIntegrationEncrypted =>
      'Glabājas šifrēti. Jūsu aģents tos nekad neredz.';

  @override
  String get customIntegrationNoFields =>
      'Šai integrācijai nav vajadzīgi pierakstīšanās dati.';

  @override
  String customIntegrationRemoveTitle(String name) {
    return 'Vai noņemt $name?';
  }

  @override
  String get customIntegrationRemoveBody =>
      'Tās konti tiek atvienoti visiem jūsu aģentiem, un uzdevumi, kas to izmanto, pārstāj darboties.';

  @override
  String get noIntegrationsAreAvailableYet =>
      'Neviena integrācija vēl nav pieejama.';

  @override
  String get integrationDidNotReturnA =>
      'Integrācija neatgrieza savienojuma URL.';

  @override
  String customIntegrationSecrets(String names) {
    return 'Zip satur slepenus datus: $names. Tie tiek glabāti šifrēti un vairs nekad netiek rādīti.';
  }

  @override
  String get triggerValue => 'Novērojamā vērtība (nav obligāti)';

  @override
  String get triggerValueHelper =>
      'Tālāk norādītie nosacījumi pārbauda šo atbildes vērtību. Uzdevums sākas, kad tā sāk tiem atbilst.';

  @override
  String get triggerValueChoose => 'Izvēlēties no pašreizējām vērtībām';

  @override
  String get customIntegrationShare => 'Kopīgot ar visiem';

  @override
  String get customIntegrationShareHint =>
      'Ikviens šajā serverī var savienot savu kontu. Neviens neredz jūsu kontu vai slepenos datus.';

  @override
  String get customIntegrationShared => 'Kopīgo šī servera administrators';

  @override
  String customIntegrationUnshareTitle(String name) {
    return 'Vai pārtraukt $name kopīgošanu?';
  }

  @override
  String get customIntegrationUnshareBody =>
      'Citu cilvēku konti tiek atvienoti, un viņu uzdevumi, kas to izmanto, pārstāj darboties.';

  @override
  String get customIntegrationRemoveSharedBody =>
      'Tā tiek noņemta visiem šajā serverī. Visi konti tiek atvienoti, un uzdevumi, kas to izmanto, pārstāj darboties.';

  @override
  String get customIntegrationUpdatesShared =>
      'Šis atjauninājums attiecas uz visiem šajā serverī.';

  @override
  String get runThinking => 'Domu gaita';

  @override
  String get runThinkingHint =>
      'Daži pakalpojumu sniedzēji kopīgo tikai kopsavilkumu.';

  @override
  String get runThinkingShow => 'Rādīt domu gaitu';

  @override
  String get runThinkingHide => 'Slēpt domu gaitu';

  @override
  String get runThinkingNone => 'Modelis šai izpildei neatgrieza domu gaitu.';

  @override
  String runThinkingHidden(String tokens) {
    return 'Modelis domāja (marķieri: $tokens), bet tā nodrošinātājs tekstu nekopīgo.';
  }

  @override
  String get runThinkingExpired =>
      'Šīs izpildes domu gaita ir dzēsta, jo beidzies glabāšanas laiks.';

  @override
  String get runThinkingNotRecorded =>
      'Šai izpildei domu gaita nav saglabāta. Tā ir vecāka par šo funkciju.';

  @override
  String get runThinkingOff =>
      'Domu gaitas saglabāšana šai izpildei bija izslēgta.';

  @override
  String get runThinkingInterrupted => 'Šeit modelis tika pārtraukts.';

  @override
  String get runThinkingTruncated =>
      'Saīsināts, jo teksts bija pārāk garš, lai to saglabātu pilnībā.';

  @override
  String get saveRunThinking => 'Saglabāt modeļa domu gaitu';

  @override
  String get saveRunThinkingDescription =>
      'Izpildēs rāda, ko modelis domāja pirms katra soļa. To redzat tikai jūs, un pēc kāda laika tas tiek automātiski dzēsts. Attiecas uz jaunām izpildēm.';
}
