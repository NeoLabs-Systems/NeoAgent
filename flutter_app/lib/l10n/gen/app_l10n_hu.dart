// ignore: unused_import
import 'package:intl/intl.dart' as intl;

import 'app_l10n.dart';

// ignore_for_file: type=lint

/// The translations for Hungarian (`hu`).
class AppL10nHu extends AppL10n {
  AppL10nHu([String locale = 'hu']) : super(locale);

  @override
  String chatSendHintArg1(String key) {
    return '$key a küldéshez';
  }

  @override
  String chatNewLineHintArg1(String key) {
    return '$key új sor';
  }

  @override
  String get chatSendKeySetting => 'Üzenetek küldése ezzel';

  @override
  String get chatSendKeySettingDescription =>
      'A másik kombináció új sort kezd.';

  @override
  String chatTokensPerSecondArg1(String rate) {
    return '$rate tok/s';
  }

  @override
  String chatCacheHitArg1(String percent) {
    return '$percent% gyorsítótárból';
  }

  @override
  String get chatGenerationStatsTooltip =>
      'Sebesség: másodpercenként generált tokenek a válasz streamelése közben, az első tokentől. Gyorsítótár: a prompt tokenjeinek az a része, amelyet a szolgáltató a gyorsítótárából adott. A – azt jelenti, hogy a szolgáltató nem jelentette.';

  @override
  String get onboardingEyebrowWelcome => 'Üdvözöljük';

  @override
  String get onboardingEyebrowCommunication => 'Kommunikáció';

  @override
  String get onboardingEyebrowIntelligence => 'Intelligencia';

  @override
  String get onboardingEyebrowComputer => 'Számítógép';

  @override
  String get onboardingEyebrowAutomation => 'Automatizálás';

  @override
  String get onboardingNext => 'Következő';

  @override
  String get onboardingIntroCouldNotLoad =>
      'A bevezetőt nem sikerült betölteni.';

  @override
  String get onboardingModelDescription =>
      'Válassza ki azt a modellt, amelyet a NeoAgent alapértelmezés szerint használjon, vagy hagyja, hogy automatikusan válasszon.';

  @override
  String get onboardingLoadingModels => 'Modellek betöltése…';

  @override
  String get noAiModelTitle => 'Még nincs AI modell beállítva';

  @override
  String get noAiModelBody =>
      'Adjon hozzá egy API-kulcsot egy olyan szolgáltatótól, mint az OpenAI, az Anthropic vagy a Google. A NeoAgent ezután megmutatja a használható modelleket.';

  @override
  String get noAiModelChatBody =>
      'A NeoAgentnek AI modellre van szüksége a válaszadáshoz. Adjon hozzá egy API-kulcsot egy olyan szolgáltatótól, mint az OpenAI, az Anthropic vagy a Google.';

  @override
  String get addApiKey => 'API-kulcs hozzáadása';

  @override
  String onboardingMessagingConnected(String platform) {
    return '$platform csatlakoztatva van.';
  }

  @override
  String onboardingMessagingWaiting(String platform) {
    return 'Várakozás a $platform csatlakozásra…';
  }

  @override
  String onboardingFinishFailed(String error) {
    return 'A beállítást nem sikerült elmenteni: $error';
  }

  @override
  String get onboardingEyebrowReady => 'Kész';

  @override
  String get onboardingStepRequired => 'Kötelező';

  @override
  String get onboardingStepOptional => 'Választható';

  @override
  String get onboardingStepCloudOrLocal => 'Felhő vagy helyi';

  @override
  String get onboardingStepComputer => 'Számítógép';

  @override
  String get onboardingStepRoutines => 'Rutinok';

  @override
  String get onboardingComputerChoiceTitle => 'Hol\nműködjön?';

  @override
  String get onboardingComputerChoiceDescription => 'Munkamenetenként válthat.';

  @override
  String get onboardingCloudComputerSubtitle =>
      'Privát homokozó · mindig bekapcsolva';

  @override
  String get onboardingThisComputer => 'Ezt a számítógépet';

  @override
  String get onboardingThisComputerSubtitle =>
      'Fájljai, alkalmazásai és böngészője';

  @override
  String get onboardingSearchApps => 'Alkalmazások keresése…';

  @override
  String get onboardingRoutinesDescription =>
      'Az eredmények a chatekben jelennek meg.';

  @override
  String get onboardingRoutinesDescriptionPhone =>
      'Az eredmények értesítésként érkeznek.';

  @override
  String get onboardingNotifications => 'Értesítések';

  @override
  String get onboardingReadyTitle => 'Minden\nkészen áll.';

  @override
  String get onboardingReadyDescription => 'Küldje el az első üzenetet.';

  @override
  String get onboardingMessageNeoagent => 'Üzenet NeoAgent';

  @override
  String get onboardingAskAnything => 'Kérdezz bármit…';

  @override
  String get onboardingOpenNeoagent => 'Nyissa meg a NeoAgentet';

  @override
  String get onboardingStarterTrip => 'Tervezz egy hétvégi kirándulást';

  @override
  String get onboardingStarterLanding => 'Hozzon létre egy nyitóoldalt';

  @override
  String onboardingQuickSteps(int count) {
    return '$count gyors lépések';
  }

  @override
  String get taskNeedsEmail => 'Először csatlakoztassa az e-mailt';

  @override
  String get taskNeedsCalendar => 'Először csatlakoztasson egy naptárt';

  @override
  String get taskNeedsModel => 'Először állítson be egy AI-modellt';

  @override
  String get taskPromptDailyRecap =>
      'Foglalja össze a napomat: foglalja össze a beszélgetéseket, a befejezett munkát és a mai döntéseket, majd soroljon fel mindent, amivel holnap foglalkoznom kell. Legyen rövid, és küldje el nekem.';

  @override
  String get taskPromptInboxCheck =>
      'Nézze meg az e-mail postafiókomban az utolsó ellenőrzés óta érkezett üzeneteket. Csak a sürgős vagy választ igénylő e-mailekről írjon nekem, mindegyik egysoros összefoglalóval. Ha semmi nem igényel a figyelmemet, ne küldj semmit.';

  @override
  String get taskPromptMorningBriefing =>
      'Készítse elő a reggeli tájékoztatómat: a mai időjárás, ahol vagyok, a naptáramban szereplő események és a legfontosabb nyitott tételek, amelyekről tudok. Küldje el rövid, beolvasható üzenetként.';

  @override
  String get taskPromptTomorrowPrep =>
      'Nézd meg a holnapi naptáram. Minden egyes találkozónál mondja el, miről van szó, kik vesznek részt, és bármit, amit elő kell készítenem. Ha a holnap üres, ne küldj semmit.';

  @override
  String get taskPromptNewsDigest =>
      'Keressen az interneten a mai nap legfontosabb híreiért az engem érdeklő témákról (használja azt, amire emlékszik az érdeklődési köreimről). Legfeljebb öt elemből álló kivonatot küldj nekem egy-egy mondattal és egy hivatkozással.';

  @override
  String get taskPromptWeeklyReview =>
      'Tekintse át a hetem: mi sikerült, mi csúszott el és mi van még nyitva. Javasoljon három legfontosabb dolgot, amelyre a következő héten összpontosítson.';

  @override
  String get whatsappSeparateAccountDescription =>
      'Kapcsoljon össze egy telefonszámot, amely az ügynökhöz tartozik. Bárki, akit engedélyez, cseveghet vele közvetlen csevegésekben és csoportokban.';

  @override
  String get whatsappSelfChatDescription =>
      'Kapcsolja össze saját számát, és beszéljen az ügynökkel az „Üzenetet küld magának” csevegésben. Ebben a fiókban minden más csevegés és csoport figyelmen kívül marad.';

  @override
  String get aBaseUrlIsRequiredFor =>
      'Ehhez a végponthoz alap URL-cím szükséges.';

  @override
  String get aChangedEmailAddressIsConfirmed =>
      'A megváltozott e-mail cím használat előtt megerősítésre kerül.';

  @override
  String get aDecisionHigherUpTheChain => 'A láncban feljebb lévő döntés nyer.';

  @override
  String get aDeletedAccount => 'törölt fiók';

  @override
  String get aFridayLookBackAtThe =>
      'Pénteki visszatekintés a hétre és terve a következőre.';

  @override
  String get aKeyThatAsksForA =>
      'A PIN-kódot vagy ujjlenyomatot kérő kulcs a kéttényezős kódot is helyettesíti.';

  @override
  String get aLanguageModelJudgedThisMessage =>
      'Egy nyelvi modell úgy ítélte meg ezt az üzenetet, mert a SystemOne ki van kapcsolva.';

  @override
  String get aNeoagentSetupMetadataFileExceeded =>
      'Egy NeoAgent beállítási metaadatfájl túllépte a biztonságos méretkorlátot.';

  @override
  String get webUpdateReady => 'Elkészült egy új verzió';

  @override
  String get webUpdateReadyDetail => 'A használatához töltse újra az oldalt.';

  @override
  String get webUpdateLoading => 'Az új verzió betöltése…';

  @override
  String get aPrivateDesktopWithChromiumFiles =>
      'Privát asztal Chromiummal, fájlokkal, szövegszerkesztővel, terminállal és Pythonnal. Munkái a munkamenetek között mentve maradnak.';

  @override
  String get aPrivateLinuxComputerOrAn =>
      'Privát Linux-számítógép vagy Android-eszköz.';

  @override
  String get aRequiredNeoagentSetupFileCould =>
      'A szükséges NeoAgent telepítőfájlt nem lehetett letölteni.';

  @override
  String get aTeammateSendsYouAnInvite =>
      'Egy csapattárs küld egy meghívólinket. Ha egyszer elfogadod, ők ';

  @override
  String get aTeammateSentYouAnInvite =>
      'egy csapattársa meghívó linket küldött neked, írja be ide, hogy csatlakozzon a csapatához.';

  @override
  String get aTemporaryDownloadWillBeCleaned =>
      'Az ideiglenes letöltést később töröljük.';

  @override
  String get aValueIsStored => 'A rendszer egy értéket tárol.';

  @override
  String get access => 'Hozzáférés';

  @override
  String get accessActivity => 'Hozzáférési tevékenység';

  @override
  String accessArg1(Object? arg1) {
    return 'Hozzáférés: $arg1';
  }

  @override
  String get accessMode => 'Hozzáférési mód';

  @override
  String get accessPermissions => 'Hozzáférési engedélyek';

  @override
  String get accessToken => 'hozzáférési token';

  @override
  String get accessToken2 => 'Hozzáférési token';

  @override
  String get account => 'Fiók';

  @override
  String accountArg1(Object? arg1) {
    return 'Számla #$arg1';
  }

  @override
  String get accountChangeAlerts => 'Fiókmódosítási figyelmeztetések';

  @override
  String get accountEmail => 'Fiók e-mail címe';

  @override
  String get accountEmailIsOffUntilThese =>
      'A fiók e-mailje ki van kapcsolva, amíg a következőket be nem állítja: ';

  @override
  String get accountLanguageDescription =>
      'A NeoAgent az alkalmazásban mindenhol ezt a nyelvet használja. Az első bejelentkezéskor ezt az eszközt követi. Ezt követően a választás mentésre kerül a fiókjába, és minden eszközön felhasználható.';

  @override
  String accountLanguageFailed(Object? error) {
    return 'Nem sikerült megváltoztatni a nyelvet: $error';
  }

  @override
  String get accountLanguageTitle => 'Nyelv';

  @override
  String get accountNumber => 'Számlaszám';

  @override
  String get accountSettings => 'Fiókbeállítások';

  @override
  String get accounts => 'Fiókok';

  @override
  String get accountsByTokensUsedAllTime =>
      'Fiókok használt tokenek szerint, minden alkalommal.';

  @override
  String get accountsCloudComputersChangesApplyAfter =>
      'fiókok felhőszámítógépei. A változtatások a szerver után érvényesek ';

  @override
  String get accountsOnThisServer => 'Fiókok ezen a szerveren';

  @override
  String get active => 'Aktív';

  @override
  String get activeSessions => 'Aktív foglalkozások';

  @override
  String get activeToday => 'Aktív ma';

  @override
  String get add => 'Hozzáadás';

  @override
  String get addAProviderCredentialFirstIts =>
      'Először adjon hozzá egy szolgáltatói hitelesítő adatot. Modellei egyszer felbukkannak itt ';

  @override
  String get addAgent => 'Ügynök hozzáadása';

  @override
  String get addAnotherSignInMethodBefore =>
      'Mielőtt eltávolítaná ezt a bejelentkezési módot, adjon hozzá egy másik bejelentkezési módot.';

  @override
  String get addBinding => 'Kötés hozzáadása';

  @override
  String get addByNameOrId => 'Hozzáadás név vagy azonosító alapján';

  @override
  String get addByNameOrIdInstead =>
      'Ehelyett név vagy azonosító alapján adja hozzá';

  @override
  String get addCredentialBinding => 'Hitelesítési adatok összerendelése';

  @override
  String get addEntry => 'Bejegyzés hozzáadása';

  @override
  String get addKey => 'Kulcs hozzáadása';

  @override
  String get addMcpServer => 'MCP szerver hozzáadása';

  @override
  String get addMemory => 'Memória hozzáadása';

  @override
  String get memoryReview => 'Áttekintés';

  @override
  String get memoryReviewPrompt =>
      'Nézd át az összes emlékemet és tegyél rendet: archiváld a duplikátumokat, az elavult tényeket és mindent, aminek nincs tartós értéke. Utána röviden mondd el, mit változtattál.';

  @override
  String get addMoreLengthOrAnotherCharacter =>
      'Adjon hozzá több hosszúságot vagy más karaktertípust.';

  @override
  String get addPeopleOrGroups => 'Személyek vagy csoportok hozzáadása';

  @override
  String get addSecurityKey => 'Biztonsági kulcs hozzáadása';

  @override
  String get addSomeoneOrAGroup => 'Adjon hozzá valakit vagy csoportot';

  @override
  String get addTask => 'Rutin hozzáadása';

  @override
  String get addTests => 'Tesztek hozzáadása';

  @override
  String get addTestsForThePartsOf =>
      'Adjon hozzá teszteket a projekt azon részeihez, amelyek a legkisebb lefedettséggel rendelkeznek, majd futtassa őket.';

  @override
  String get addTheirOwnKeysInSettings =>
      'a Beállításokban adhatja hozzá saját kulcsait.';

  @override
  String get addToPrompt => 'Hozzáadás a prompthoz';

  @override
  String get added => 'Hozzáadva';

  @override
  String addedArg1LastUsedArg2(Object? arg1, Object? arg2) {
    return 'Hozzáadott $arg1 · Utoljára használt $arg2';
  }

  @override
  String get addressWithTheProvider => 'címet a szolgáltatóval.';

  @override
  String get adjustSpeakerVolumeReviewHardwareButton =>
      'Állítsa be a hangszóró hangerejét, tekintse át a hardvergombok alapértelmezett beállításait, és kezelje ezt az indítómunkamenetet.';

  @override
  String get adjustTheSearchOrStatusFilter =>
      'Módosítsa a keresési vagy állapotszűrőt, hogy több üzenetküldő csatornát lásson.';

  @override
  String get adjustTheSpeakerVolumeHere =>
      'Itt állíthatja be a hangszóró hangerejét.';

  @override
  String get admin => 'Admin';

  @override
  String adminArg1(Object? arg1) {
    return 'Adminisztrátor › $arg1';
  }

  @override
  String get adminGrantsInviteLinksAndManagement =>
      'Itt jelennek meg az adminisztrátori támogatások, a meghívólinkek és a kezelési változások.';

  @override
  String get advancedManualScheduleForSpecialCases =>
      'Speciális kézi ütemezés speciális esetekhez.';

  @override
  String get advancedMinuteHourDayMonthWeekday =>
      'Haladó: perc óra nap hó hétköznap.';

  @override
  String get againRightAway => 'azonnal újra.';

  @override
  String get agent => 'ügynök';

  @override
  String agentArg1(Object? arg1) {
    return 'Ügynök: $arg1';
  }

  @override
  String get agentCalls => 'Ügynökhívások';

  @override
  String get agentModeEditsTheWorkspaceSend =>
      'Az Ügynök mód szerkeszti a munkaterületet · ⌘↵ küldés · ⌘N új munkamenet';

  @override
  String get agentPausesAndAsksYouBefore =>
      'Az ügynök megáll, és engedélyt kér tőled a futtatás előtt.';

  @override
  String get agentProfile => 'Ügynökprofil';

  @override
  String get agentVisibleName => 'Ügynök által látható név';

  @override
  String agentWantsToUseArg1Tap(Object? arg1) {
    return 'Az ügynök a $arg1-t szeretné használni. Koppintson a döntéshez.';
  }

  @override
  String get agents => 'Ügynökök';

  @override
  String get aiAnswerUnreadable => 'Az AI válasz olvashatatlan';

  @override
  String get aiProviderKeys => 'AI szolgáltató kulcsai';

  @override
  String get aiUnavailable => 'AI nem elérhető';

  @override
  String get alertsAndOtherAccountEmailFrom =>
      'riasztások és egyéb fiók e-mailjei.';

  @override
  String get alertsWhenAMessagingConnectionNeeds =>
      'Figyelmeztetés, ha egy üzenetküldő kapcsolat felhasználói figyelmet igényel';

  @override
  String get all => 'Mind';

  @override
  String allAgentsArg1(Object? arg1) {
    return 'Minden ügynök ($arg1)';
  }

  @override
  String allArg1(Object? arg1) {
    return 'Mind $arg1';
  }

  @override
  String get allCloudComputerSlotsAreCurrently =>
      'Jelenleg az összes felhő-számítógép slot használatban van. Próbálja újra egy pillanat múlva.';

  @override
  String get allComputerSlotsAreBusy => 'Minden számítógéphely foglalt';

  @override
  String get allTables => 'Minden asztal';

  @override
  String get allTime => 'Minden alkalommal';

  @override
  String get allow => 'Engedélyezze';

  @override
  String get allowedRunsWithoutAsking => 'Engedélyezett. Kérdés nélkül fut.';

  @override
  String get allowAll => 'Minden engedélyezése';

  @override
  String get allowInstallUnknownAppsForNeoagent =>
      'Engedélyezze az „Ismeretlen alkalmazások telepítése” lehetőséget a NeoAgent számára, majd próbálkozzon újra a frissítéssel.';

  @override
  String get allowOnce => 'Engedje meg egyszer';

  @override
  String get allowSender => 'Feladó engedélyezése';

  @override
  String get allowSession => 'Munkamenet engedélyezése';

  @override
  String get allowTheAgentToStartAn =>
      'Engedélyezze az ügynöknek, hogy alkalmazáson belüli hanghívást indítson Önnel.';

  @override
  String get allowedOrigins => 'Engedélyezett eredet';

  @override
  String get allowedPathPrefix => 'Engedélyezett elérési út előtag';

  @override
  String get allowsYouCanChangeThatPer =>
      'lehetővé teszi. Ezt később személyenként módosíthatja. A linkek soha nem adják meg ';

  @override
  String get alreadyBelongsToAnExistingAccount =>
      'már egy meglévő fiókhoz tartozik';

  @override
  String get alreadyLinkedToAnotherAccount =>
      'már össze van kapcsolva egy másik fiókkal';

  @override
  String get alreadyLinkedToAnotherNeoagentAccount =>
      'már össze van kapcsolva egy másik neoagent fiókkal';

  @override
  String get alreadyUsed => 'már használt';

  @override
  String get always => 'Mindig';

  @override
  String get alwaysAllow => 'Mindig engedélyezze';

  @override
  String get alwaysEngage => 'Mindig vegyen részt';

  @override
  String get alwaysJoins => 'Mindig csatlakozik';

  @override
  String get anApiKeyIsRequired => 'API-kulcs szükséges.';

  @override
  String get anEveningSummaryOfWhatHappened =>
      'Esti összefoglaló a történtekről és a továbbiakról.';

  @override
  String get anHttpOrHttpsUrlIs => 'http vagy https URL szükséges.';

  @override
  String get andAnalyticsTeamLinksLiveOn =>
      'és az analitika. A csapat linkjei élnek a Csapat oldalon.';

  @override
  String get andSExpiresAtDatetimeNow =>
      '  AND s.expires_at > datetime(\'\'now\'\')\n';

  @override
  String get androidApp => 'Android alkalmazás';

  @override
  String get androidControl => 'Android vezérlés';

  @override
  String get androidCouldNotStart => 'Az Android nem tudott elindulni';

  @override
  String get androidNotificationReceived => 'Android-értesítés érkezett';

  @override
  String get androidOnly => 'Csak Android';

  @override
  String get androidPackageInstallerCouldNotBe =>
      'Az Android csomagtelepítő nem nyitható meg.';

  @override
  String get androidScreenTapToTouchDrag =>
      'Android képernyő — érintse meg az érintéshez, húzza az ujját';

  @override
  String get androidSdk => 'android sdk';

  @override
  String get answersMentionsOnIssuesAndPull =>
      'Válaszok @említésekre a problémákról és a lehívási kérésekről';

  @override
  String get anyone => 'Bárki';

  @override
  String anyoneOnThisPlatformCanMessage(Object? arg1) {
    return 'Ezen a platformon bárki küldhet üzenetet a $arg1-nek';
  }

  @override
  String anyoneOnThisPlatformCanMessage2(Object? arg1, Object? arg2) {
    return 'Ezen a platformon bárki üzenetet küldhet a $arg1 $arg2 nyelven.';
  }

  @override
  String anyoneWhoCanReachThisAccount(Object? arg1) {
    return 'Bárki, aki eléri ezt a fiókot, beszélhet a $arg1-vel.';
  }

  @override
  String get anyoneWithTheLinkCanJoin =>
      'A link birtokában bárki csatlakozhat, amíg le nem jár, vagy vissza nem vonja.';

  @override
  String get apiHttpsOrigin => 'API HTTPS eredet';

  @override
  String get apiKey => 'API kulcs';

  @override
  String get apiKey2 => 'api kulcs';

  @override
  String get apiKey3 => 'API kulcs';

  @override
  String get apiKeyAnthropicClaudeOpenaiGpt =>
      'api kulcs antropikus claude openai gpt xai grok google gemini minimax nvidia nim openrouter hitelesítő adatok';

  @override
  String get apiKeysAndEndpointsForAi =>
      'API kulcsok és végpontok mesterséges intelligencia, keresési és hangszolgáltatók számára. Ők ';

  @override
  String get apiRequest => 'API-kérés';

  @override
  String get apiYourOwnServerASelf =>
      'API – saját szerver, saját üzemeltetésű modell vagy más ';

  @override
  String get appNameIsRequired => 'Az alkalmazás neve kötelező.';

  @override
  String get appUpdates => 'Alkalmazásfrissítések';

  @override
  String get appUpdatesAreNotConfiguredFor =>
      'Az alkalmazásfrissítések nincsenek konfigurálva ehhez a buildhez.';

  @override
  String appliedArg1QueuedSteeringUpdatesTo(Object? arg1) {
    return 'A $arg1 sorba állított irányítási frissítéseket alkalmazta az aktuális futtatáshoz.';
  }

  @override
  String appliedArg1SteeringUpdateS(Object? arg1) {
    return 'Alkalmazott $arg1 kormányfrissítés(ek).';
  }

  @override
  String get apply => 'Alkalmazni';

  @override
  String get applyBehaviorNotes => 'Viselkedési megjegyzések alkalmazása';

  @override
  String get applyCoreMemory => 'Alkalmazza az alapvető memóriát';

  @override
  String get approvalRequestsForSensitiveAgentTools =>
      'Az érzékeny ügynöki eszközök jóváhagyási kérelmei';

  @override
  String get approvalRequired => 'Jóváhagyás szükséges';

  @override
  String get approvalStaysInsideYourAuthenticatedMobile =>
      'A jóváhagyás a hitelesített mobil munkameneten belül marad, és minden kód egy rövid idő elteltével automatikusan lejár.';

  @override
  String get approveLogin => 'Bejelentkezés jóváhagyása';

  @override
  String get approveQrLogin => 'QR-bejelentkezés jóváhagyása';

  @override
  String get approveThisOnlyIfYouStarted =>
      'Ezt csak akkor hagyja jóvá, ha éppen most kezdte meg a bejelentkezést az adott eszközön.';

  @override
  String approvedLoginForArg1(Object? arg1) {
    return 'Jóváhagyott bejelentkezés a $arg1 számára.';
  }

  @override
  String get approvedOnly => 'Csak jóváhagyva';

  @override
  String approvedPairingForArg1(Object? arg1) {
    return 'Jóváhagyott párosítás a $arg1 számára.';
  }

  @override
  String get approvedPeopleAndGroups => 'Jóváhagyott személyek és csoportok';

  @override
  String get approvedPeopleOnly => 'Csak jóváhagyott személyek';

  @override
  String get archive => 'Archívum';

  @override
  String get archiveAgent => 'Archív ügynök?';

  @override
  String archiveArg1(Object? arg1) {
    return 'Archívum ($arg1)';
  }

  @override
  String archiveArg1Arg2(Object? arg1, Object? arg2) {
    return 'Archívum $arg1 $arg2?';
  }

  @override
  String get archiveSelectedMemories => 'Archiválja a kiválasztott emlékeket?';

  @override
  String get areSharedByEveryAccountOn =>
      'minden fiók megosztja a szerveren; fiókok továbbra is ';

  @override
  String arg1(Object? arg1) {
    return '=== $arg1 ===\n';
  }

  @override
  String arg11mInput(Object? arg1) {
    return '\$$arg1 / 1M bemenet';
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
    return '$arg1 hozzáférés szükséges';
  }

  @override
  String arg1Accounts(Object? arg1) {
    return '$arg1 fiókok';
  }

  @override
  String arg1Active(Object? arg1) {
    return '$arg1 aktív';
  }

  @override
  String arg1AddedEditItAnyTime(Object? arg1) {
    return '$arg1 hozzáadva. Szerkessze bármikor, hogy módosítsa a ';
  }

  @override
  String arg1AndItsRunHistoryWill(Object? arg1) {
    return 'A „$arg1” és futási előzményei véglegesen törlődnek. Minden aktív futás leáll. A munkaterületen lévő fájlokat nem érinti meg.';
  }

  @override
  String arg1ApprovalNeeded(Object? arg1) {
    return '$arg1 jóváhagyás szükséges';
  }

  @override
  String arg1AppsActive(Object? arg1) {
    return '$arg1 alkalmazások aktívak';
  }

  @override
  String arg1Arg2(Object? arg1, Object? arg2) {
    return '$arg1 ($arg2)';
  }

  @override
  String arg1Arg210(Object? arg1, Object? arg2) {
    return '$arg1 $arg2';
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
    return '$arg1 ($arg2 aktív szerszámok)';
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
    return '$arg1 $arg2 és $arg3';
  }

  @override
  String arg1Arg2Changed(Object? arg1, Object? arg2) {
    return '$arg1 $arg2 megváltozott';
  }

  @override
  String arg1Arg2Chars(Object? arg1, Object? arg2) {
    return '$arg1 · $arg2 karakterek';
  }

  @override
  String arg1Arg2LocalUriArg3(Object? arg1, Object? arg2, Object? arg3) {
    return '- $arg1 ($arg2) [helyi uri: $arg3]';
  }

  @override
  String arg1Arg2MatchingArg3(Object? arg1, Object? arg2, Object? arg3) {
    return '$arg1 $arg2 „$arg3”';
  }

  @override
  String arg1Arg2NeoagentWorkspace(Object? arg1, Object? arg2) {
    return '$arg1${arg2}NeoAgent munkaterület';
  }

  @override
  String arg1Arg2NewAccounts(Object? arg1, Object? arg2) {
    return '$arg1\n$arg2 új fiókok';
  }

  @override
  String arg1Arg2Runs(Object? arg1, Object? arg2) {
    return '$arg1\nA $arg2 fut · ';
  }

  @override
  String arg1Arg2S(Object? arg1, Object? arg2) {
    return '$arg1 (${arg2}s)';
  }

  @override
  String arg1Arg2Samples(Object? arg1, Object? arg2) {
    return '$arg1 · $arg2 minták';
  }

  @override
  String arg1Arg2SteeringQueued(Object? arg1, Object? arg2) {
    return '$arg1 · $arg2 kormányzás sorban';
  }

  @override
  String arg1Arg2Tokens(Object? arg1, Object? arg2) {
    return '$arg1\n$arg2 tokenek';
  }

  @override
  String arg1Arg2Tokens3(Object? arg1, Object? arg2) {
    return '$arg1 / $arg2 tokenek';
  }

  @override
  String arg1AtArg2(Object? arg1, Object? arg2) {
    return '$arg1 és $arg2';
  }

  @override
  String arg1B(Object? arg1) {
    return '$arg1 B';
  }

  @override
  String arg1BecameAnAdminArg2(Object? arg1, Object? arg2) {
    return '$arg1 rendszergazda lett ($arg2)';
  }

  @override
  String arg1Bytes(Object? arg1) {
    return '$arg1 bájt';
  }

  @override
  String arg1Channel(Object? arg1) {
    return '$arg1 csatorna';
  }

  @override
  String arg1Chars(Object? arg1) {
    return '$arg1 karakterek';
  }

  @override
  String arg1Cleared(Object? arg1) {
    return '$arg1 törölve.';
  }

  @override
  String arg1Configured(Object? arg1) {
    return '$arg1 konfigurálva';
  }

  @override
  String arg1ConnectedChooseRepositoriesAndPeople(Object? arg1) {
    return '$arg1 csatlakoztatva. Válassza ki a lerakatokat és személyeket a Ki küldhet üzenetet.';
  }

  @override
  String arg1CoreEntries(Object? arg1) {
    return '$arg1 alapbejegyzések.';
  }

  @override
  String arg1CreatedAnInviteLink(Object? arg1) {
    return 'A $arg1 meghívó hivatkozást hozott létre';
  }

  @override
  String arg1Desktop(Object? arg1) {
    return '$arg1 asztali';
  }

  @override
  String arg1Events(Object? arg1) {
    return '$arg1 események';
  }

  @override
  String arg1Failed(Object? arg1) {
    return ' · A $arg1 nem sikerült';
  }

  @override
  String arg1Failed2(Object? arg1) {
    return 'A $arg1 nem sikerült';
  }

  @override
  String arg1Failing(Object? arg1) {
    return 'A $arg1 meghibásodik';
  }

  @override
  String arg1ForArg2(Object? arg1, Object? arg2) {
    return '$arg1 $arg2-hez';
  }

  @override
  String arg1Gb(Object? arg1) {
    return '$arg1 GB';
  }

  @override
  String arg1GroupsTaggedOnly(Object? arg1) {
    return '$arg1 csoportok csak címkézve';
  }

  @override
  String arg1HAgo(Object? arg1) {
    return '${arg1}h ezelőtt';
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
    return '$arg1 segítők';
  }

  @override
  String arg1HitRatio(Object? arg1) {
    return '($arg1 találati arány)';
  }

  @override
  String arg1IsAnAdminSoThe(Object? arg1) {
    return 'A @$arg1 rendszergazda, így a fiók nem törölhető ';
  }

  @override
  String arg1IsBlockedOnArg2Update(Object? arg1, Object? arg2) {
    return 'A $arg1 blokkolva van a $arg2-n. Frissítse a hozzáférési listát a válaszok engedélyezéséhez.';
  }

  @override
  String arg1IsConnectedAndResponding(Object? arg1) {
    return 'A $arg1 csatlakoztatva van és válaszol.';
  }

  @override
  String arg1IsNoLongerAnAdmin(Object? arg1, Object? arg2) {
    return 'A $arg1 már nem adminisztrátor ($arg2)';
  }

  @override
  String arg1IsNotAvailableOnArg2(Object? arg1, Object? arg2) {
    return 'A $arg1 nem érhető el a $arg2 rendszeren (hiányzó futásidejű engedély vagy függőség).';
  }

  @override
  String arg1JoinedUnderArg2(Object? arg1, Object? arg2) {
    return '$arg1 csatlakozott a $arg2 alá';
  }

  @override
  String arg1JudgedByLlm(Object? arg1) {
    return '$arg1 az LLM bírálata';
  }

  @override
  String arg1Kb(Object? arg1) {
    return '$arg1 KB';
  }

  @override
  String arg1KeyArg2Configured(Object? arg1, Object? arg2) {
    return '$arg1 kulcs$arg2 konfigurálva';
  }

  @override
  String arg1KeyRemoved(Object? arg1) {
    return '$arg1 kulcs eltávolítva.';
  }

  @override
  String arg1Left(Object? arg1) {
    return '$arg1 maradt';
  }

  @override
  String arg1LeftArg2(Object? arg1, Object? arg2) {
    return '$arg1 bal $arg2';
  }

  @override
  String arg1Linked(Object? arg1) {
    return '$arg1 összekapcsolva';
  }

  @override
  String arg1MAgo(Object? arg1) {
    return '${arg1}m ezelőtt';
  }

  @override
  String arg1MArg2S(Object? arg1, Object? arg2) {
    return '${arg1}m ${arg2}s';
  }

  @override
  String arg1MakeSureItIsRunning(Object? arg1) {
    return '$arg1. Győződjön meg arról, hogy fut, majd próbálja újra.';
  }

  @override
  String arg1ManagesThisAccount(Object? arg1) {
    return '$arg1 kezeli ezt a fiókot';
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
    return '$arg1 min $arg2 mp';
  }

  @override
  String arg1ModelsReady(Object? arg1) {
    return 'A $arg1 modellek készen állnak';
  }

  @override
  String arg1More(Object? arg1) {
    return '+$arg1 több';
  }

  @override
  String arg1MoreStepsInRunHistory(Object? arg1) {
    return '$arg1 további lépések a futástörténetben';
  }

  @override
  String arg1MovedFromArg2(Object? arg1, Object? arg2) {
    return 'A $arg1 átkerült a $arg2-ből ';
  }

  @override
  String arg1Ms(Object? arg1) {
    return '$arg1 ms';
  }

  @override
  String arg1MustBeAFiniteNumber(Object? arg1) {
    return 'A $arg1 véges számnak kell lennie.';
  }

  @override
  String arg1MustBeAnHttpOr(Object? arg1) {
    return 'A $arg1 címnek http:// vagy https:// címnek kell lennie.';
  }

  @override
  String arg1NeedsAttention(Object? arg1) {
    return 'A $arg1 figyelmet igényel';
  }

  @override
  String arg1NeoagentWorkspace(Object? arg1) {
    return '$arg1/NeoAgent munkaterület';
  }

  @override
  String arg1NewAccountsInTheLast(Object? arg1, Object? arg2) {
    return '$arg1 új fiókok a legutóbbi $arg2-ben.';
  }

  @override
  String arg1NewMessagesSteerThisRun(Object? arg1) {
    return '$arg1 · új üzenetek irányítják ezt a futást';
  }

  @override
  String arg1NewRuns(Object? arg1) {
    return '$arg1 új futások';
  }

  @override
  String arg1NowManagesThisAccount(Object? arg1) {
    return 'Mostantól a $arg1 kezeli ezt a fiókot.';
  }

  @override
  String arg1Of4PermissionsAllowedFiles(Object? arg1) {
    return '4 engedélyből $arg1 engedélyezett. A fájlok a NeoAgent Workspace mappára korlátozódnak.';
  }

  @override
  String arg1OfArg2Enabled(Object? arg1, Object? arg2) {
    return '$arg1/$arg2 engedélyezve';
  }

  @override
  String arg1OfArg2GroupsJoinOrdinary(Object? arg1, Object? arg2) {
    return '$arg1 $arg2 csoport csatlakozik a szokásos chathez';
  }

  @override
  String arg1OfArg2Models(Object? arg1, Object? arg2) {
    return '$arg1 a $arg2 modellek közül';
  }

  @override
  String arg1OfArg2ModelsReady(Object? arg1, Object? arg2) {
    return '$arg1 a $arg2 modellekből készen áll';
  }

  @override
  String arg1OfArg2Set(Object? arg1, Object? arg2) {
    return '$arg1 a $arg2 készletből';
  }

  @override
  String arg1OfArg2ToolsAllowed(Object? arg1, Object? arg2) {
    return '$arg1 $arg2 szerszámok megengedettek';
  }

  @override
  String arg1Ok(Object? arg1) {
    return '$arg1: Rendben';
  }

  @override
  String arg1OnDayArg2AtArg3(Object? arg1, Object? arg2, Object? arg3) {
    return '$arg1 a $arg2 napon a $arg3 időpontban';
  }

  @override
  String arg1OnlyRepliesToThePeople(Object? arg1) {
    return 'A $arg1 csak az alább hozzáadott személyeknek válaszol.';
  }

  @override
  String arg1OnlyRepliesWhenTagged(Object? arg1) {
    return 'A $arg1 csak címkézés esetén válaszol';
  }

  @override
  String arg1OnlyTalksToPeopleAnd(Object? arg1) {
    return 'A $arg1 csak az Ön által jóváhagyott személyekkel és csoportokkal beszél';
  }

  @override
  String arg1PeopleOrGroupsAdded(Object? arg1) {
    return '$arg1 személyek vagy csoportok hozzáadva';
  }

  @override
  String arg1Planning(Object? arg1) {
    return '$arg1 tervezés';
  }

  @override
  String arg1Providers(Object? arg1) {
    return '$arg1 szolgáltatók';
  }

  @override
  String arg1Ready(Object? arg1) {
    return '$arg1 készen áll';
  }

  @override
  String arg1Records(Object? arg1) {
    return '$arg1 rekordok';
  }

  @override
  String arg1RedirectUri(Object? arg1) {
    return '$arg1 átirányítási URI';
  }

  @override
  String arg1Registered(Object? arg1) {
    return '$arg1 regisztrálva';
  }

  @override
  String arg1Replied(Object? arg1) {
    return '$arg1 válaszolt';
  }

  @override
  String arg1RevokedAnInviteLink(Object? arg1) {
    return 'A $arg1 visszavont egy meghívó hivatkozást';
  }

  @override
  String arg1Runs(Object? arg1) {
    return '$arg1 fut';
  }

  @override
  String arg1RunsArg2(Object? arg1, Object? arg2) {
    return '$arg1 fut · $arg2';
  }

  @override
  String arg1RunsInTheLastArg2(Object? arg1, Object? arg2) {
    return 'A $arg1 az utolsó $arg2-ben fut.';
  }

  @override
  String arg1Saved(Object? arg1) {
    return '$arg1 mentve.';
  }

  @override
  String arg1Sec(Object? arg1) {
    return '$arg1 mp';
  }

  @override
  String arg1Selected(Object? arg1) {
    return '$arg1 kiválasztva';
  }

  @override
  String arg1Shown(Object? arg1) {
    return '$arg1 látható';
  }

  @override
  String arg1StayedQuiet(Object? arg1) {
    return 'A $arg1 csendben maradt';
  }

  @override
  String arg1SteeringArg2Queued(Object? arg1, Object? arg2) {
    return '$arg1 kormányzás $arg2 sorban áll';
  }

  @override
  String arg1StepArg2TapANode(Object? arg1, Object? arg2) {
    return '$arg1 lépés$arg2 · érintsen meg egy csomópontot az ellenőrzéshez';
  }

  @override
  String arg1Steps(Object? arg1) {
    return '$arg1 lépések';
  }

  @override
  String arg1StoppedManagingArg2(Object? arg1, Object? arg2) {
    return 'A $arg1 leállította a $arg2 kezelését';
  }

  @override
  String arg1Tokens(Object? arg1) {
    return '$arg1 tokenek';
  }

  @override
  String arg1TokensInTheLastArg2(Object? arg1, Object? arg2) {
    return '$arg1 tokenek az utolsó $arg2-ben.';
  }

  @override
  String arg1Tools(Object? arg1) {
    return '$arg1 szerszámok';
  }

  @override
  String arg1UnavailableSavedOverride(Object? arg1) {
    return '$arg1 (nem érhető el mentett felülbírálás)';
  }

  @override
  String arg1UsedArg2Remaining(Object? arg1, Object? arg2) {
    return '$arg1% használt · $arg2 maradt';
  }

  @override
  String arg1WantsToTalkWithYou(Object? arg1) {
    return 'A $arg1 beszélni szeretne veled.';
  }

  @override
  String arg1Web(Object? arg1) {
    return '$arg1 web';
  }

  @override
  String arg1WillBeRemovedPermanently(Object? arg1) {
    return 'A „$arg1” véglegesen el lesz távolítva.';
  }

  @override
  String arg1WillManageThisAccount(Object? arg1) {
    return '$arg1 fogja kezelni ezt a fiókot';
  }

  @override
  String arg1WillNotReplyOnThis(Object? arg1) {
    return 'A $arg1 nem válaszol ezen a platformon';
  }

  @override
  String arg1WillNotReplyToArg2(Object? arg1, Object? arg2) {
    return 'A $arg1 nem válaszol a $arg2 üzenetre.';
  }

  @override
  String get artifactStorageByUser => 'Műterméktárolás a felhasználó által';

  @override
  String get askAQuestionOrStartA =>
      'Tegyen fel kérdést vagy kezdjen el egy feladatot...';

  @override
  String get askBeforeClosingToBackground =>
      'Kérdezze meg a háttér bezárása előtt';

  @override
  String get askMe => 'Kérdezd meg';

  @override
  String get assignedAgent => 'Kirendelt ügynök';

  @override
  String get assignedAgent2 => 'Kijelölt ügynök';

  @override
  String assignedAgentArg1(Object? arg1) {
    return 'Kirendelt ügynök: $arg1';
  }

  @override
  String get assigneeOptional => 'Megbízott (nem kötelező)';

  @override
  String get assistant => 'Asszisztens';

  @override
  String get assistantKey131 => 'Segéd gomb 131';

  @override
  String get atLeast1 => 'Legalább 1.';

  @override
  String get attachFiles => 'Fájlok csatolása';

  @override
  String attentionArg1(Object? arg1) {
    return 'Figyelem $arg1';
  }

  @override
  String get auditLogAdminGrantRevokeInvite =>
      'ellenőrzési napló rendszergazdai engedély visszavonása meghívó csapat előzményei';

  @override
  String get authMethod => 'Auth Method';

  @override
  String get authServerUrl => 'Auth Server URL';

  @override
  String get authentication => 'Hitelesítés';

  @override
  String get authenticationFailed => 'A hitelesítés nem sikerült.';

  @override
  String get authenticationIsStillPendingFinishThe =>
      'A hitelesítés még függőben van. Fejezze be a böngésző folyamatát, és próbálja újra.';

  @override
  String get authenticationIsStillPendingFinishThe2 =>
      'A hitelesítés még függőben van. Fejezze be a böngésző folyamatát és frissítse.';

  @override
  String get authenticationTimedOut => 'A hitelesítés lejárt.';

  @override
  String get authenticationWasCanceledBeforeCompletion =>
      'A hitelesítést a befejezés előtt törölték.';

  @override
  String get authenticatorApp => 'Hitelesítő alkalmazás';

  @override
  String get authenticatorCode => 'Hitelesítő kód';

  @override
  String get authorOptional => 'Szerző (nem kötelező)';

  @override
  String get autoFirstProviderWithAnApi =>
      'Automatikus (első szolgáltató API-kulccsal)';

  @override
  String get autoRoutesToTheBestAvailable =>
      'Automatikusan az elérhető legjobb modellhez vezet';

  @override
  String get automaticFast => 'Automatikus (gyors)';

  @override
  String get automaticReadsTheRoomAndNormally =>
      'Automatikusan beolvassa a szobát, és általában visszatartja. A csak említés nem tesz döntést, amíg közvetlenül meg nem szólítják.';

  @override
  String get automaticReserved => 'Automatikus, lefoglalt';

  @override
  String get automaticRollbackNeedsARetryFrom =>
      'Az automatikus visszaállításhoz újra kell próbálkozni a beállítási képernyőről.';

  @override
  String get automaticSelectsAFastModelThrough =>
      'Az Automatikus gyors modellt választ ki a normál modellkatalógusból.';

  @override
  String get automation => 'Automatizálás';

  @override
  String get available => 'Elérhető';

  @override
  String availableAgainInArg1(Object? arg1) {
    return 'Újra elérhető a $arg1 változatban';
  }

  @override
  String get availableAgainShortly => 'Hamarosan újra elérhető';

  @override
  String get availableInTheDesktopAppFor =>
      'Elérhető az asztali alkalmazásban MacOS, Windows és Linux rendszerekhez';

  @override
  String get availableToTheAgent => 'Az ügynök rendelkezésére áll';

  @override
  String get averageAllTime => 'Átlagos, minden alkalommal';

  @override
  String get avgImp => 'Átl. megj.';

  @override
  String avgRunArg1Tokens(Object? arg1) {
    return 'Átl./futás: $arg1 tokenek';
  }

  @override
  String get avoidRepeatedCharactersAndObviousSequences =>
      'Kerülje az ismétlődő karaktereket és a nyilvánvaló sorozatokat.';

  @override
  String get awaitingScan => 'Beolvasásra vár';

  @override
  String get back => 'Vissza';

  @override
  String backgroundTaskCount(Object? count) {
    return '$count a háttérben';
  }

  @override
  String get backgroundTasks => 'Háttérfeladatok';

  @override
  String get backOn => 'vissza.';

  @override
  String get backToChat => 'Vissza a chathez';

  @override
  String get backToFolder => 'Vissza a mappához';

  @override
  String get backToSignIn => 'Vissza a bejelentkezéshez';

  @override
  String get backendChannel => 'Háttércsatorna';

  @override
  String get backendOnThisComputer => 'Háttér ezen a számítógépen';

  @override
  String get backendSync => 'Háttér szinkronizálás';

  @override
  String get backgroundLocationNeeded => 'Helyszín szükséges a háttérben';

  @override
  String get backgroundSyncStaysScheduledOnAndroid =>
      'A háttérszinkronizálás ütemezett marad Androidon';

  @override
  String get badState => 'Rossz állapot: ';

  @override
  String get baseImageAndSizeOfThe =>
      'A futó QEMU virtuális gépek alapképe és mérete ';

  @override
  String get baseUrlOptional => 'Alap URL (nem kötelező)';

  @override
  String get baseUrlTokenLocal => 'alap URL-token helyi';

  @override
  String get basicAuthentication => 'Alapvető hitelesítés';

  @override
  String get behaviorModules => 'Viselkedési modulok';

  @override
  String get behaviorNotes => 'viselkedési jegyzetek';

  @override
  String get beta => 'Beta';

  @override
  String get bitwardenCredentialBroker => 'Bitwarden hitelesítő bróker';

  @override
  String get bitwardenItem => 'Bitwarden elem';

  @override
  String get bitwardenServer => 'Bitwarden szerver';

  @override
  String get blankUsesCommon => 'Az üres „közönséges”';

  @override
  String get blankUsesTheDefaultCallback =>
      'Az Üres az alapértelmezett visszahívást használja';

  @override
  String get blankValuesUseTheProviderDefaults =>
      'Az üres értékek a szolgáltató alapértelmezett értékeit használják.';

  @override
  String get block => 'Blokk';

  @override
  String blockedIncomingMessageFromArg1(Object? arg1) {
    return '$arg1 bejövő üzenete blokkolva.';
  }

  @override
  String get bluebubblesCompatibleBridge => 'BlueBubbles kompatibilis híd';

  @override
  String get bluebubblesServerUrl => 'BlueBubbles szerver URL-je';

  @override
  String get botToken => 'Bot token';

  @override
  String get botTokenAndApprovedChats => 'Bot token és jóváhagyott csevegés';

  @override
  String get botTokenAndServerChannelAccess =>
      'Bot token és szerver/csatorna hozzáférés';

  @override
  String get botTokenEventsApiAndChannel =>
      'Bot token, Events API és csatorna hozzáférés';

  @override
  String get botUserId => 'Bot felhasználói azonosító';

  @override
  String get botUsername => 'Bot felhasználónév';

  @override
  String get brandName => 'Márkanév';

  @override
  String get braveSearch => 'Bátor keresés';

  @override
  String get bridgeAnyProviderThatCanPost =>
      'Híd minden olyan szolgáltatót, amely képes közzétenni és fogadni a webhook hasznos terheit.';

  @override
  String get bringYourOwnKey => 'hozza a saját kulcsát';

  @override
  String get bringYourOwnKey2 => 'Hozd a saját kulcsodat';

  @override
  String get browserLinuxDesktopFilesTerminalAnd =>
      'A böngésző, a Linux asztali számítógép, a fájlok, a terminál és a Python egy állandó felhőalapú számítógépen osztoznak.';

  @override
  String get browserLogin => 'Böngésző bejelentkezés';

  @override
  String get browserScripting => 'Böngésző szkriptelés';

  @override
  String get call => 'Hívjon';

  @override
  String get callAgent => 'Hívja az ügynököt';

  @override
  String get callUser => 'Felhasználó hívása';

  @override
  String get calledByName => 'Nevén szólítva';

  @override
  String get cancel => 'Mégsem';

  @override
  String get cancelTask => 'Feladat megszakítása';

  @override
  String get cannotPreview => 'Az előnézet nem tekinthető meg';

  @override
  String get cannotRunYet => 'még nem futhat.';

  @override
  String get capturedThePage => 'Lefoglalta az oldalt';

  @override
  String get category => 'Kategória';

  @override
  String chainArg1(Object? arg1) {
    return 'Lánc: $arg1. ';
  }

  @override
  String get changeSetupMode => 'Módosítsa a beállítási módot';

  @override
  String get channel => 'Csatorna';

  @override
  String get channelAccessToken => 'Csatorna hozzáférési token';

  @override
  String get channelScopedSocialMemory =>
      'Csatorna hatókörű társadalmi emlékezet';

  @override
  String get channels => 'Csatornák';

  @override
  String get chat => 'Chat';

  @override
  String get chatId => 'Chat ID';

  @override
  String get chatMode => 'Chat mód';

  @override
  String get chatModel => 'Chat modell';

  @override
  String get checkForMessagesEveryMs => 'Üzenetek ellenőrzése minden (ms)';

  @override
  String get checkForNewMessagesAutomatically =>
      'Az új üzenetek automatikus ellenőrzése';

  @override
  String get checkNow => 'Ellenőrizze most';

  @override
  String get checkYourEmailToConfirmYour =>
      'A bejelentkezés előtt ellenőrizze e-mailjeit NeoAgent-fiókjának megerősítéséhez.';

  @override
  String get chooseACategoryOrSearchAcross =>
      'Válasszon egy kategóriát, vagy keressen az összes beállítás között.';

  @override
  String get chooseAPerson => 'Válassz egy személyt';

  @override
  String get chooseAProjectFolder => 'Válasszon ki egy projekt mappát';

  @override
  String get chooseDefaultsForChatAgentsFallback =>
      'Válassza ki az alapértelmezett beállításokat a csevegéshez, az ügynökökhöz, a tartalék viselkedéshez és az intelligens útválasztáshoz.';

  @override
  String get chooseGroups => 'Válasszon csoportokat';

  @override
  String get chooseHowMuchYouWantTo =>
      'Válassza ki, mennyit szeretne most konfigurálni. Mindkét opció később módosítható.';

  @override
  String get chooseHowThisTaskShouldStart =>
      'Válassza ki, hogyan induljon el ez a rutin. A kézi indítás csak a Futtatás most gombbal működik. Az ütemezés időalapú. Az integrációs triggerek a csatlakoztatott hivatalos alkalmazásokból indulnak.';

  @override
  String get chooseOneToGetStartedNow =>
      'Válasszon egyet a kezdéshez. Később továbbiakat is hozzáadhat.';

  @override
  String get chooseTheLiveModelAndVoice =>
      'Válassza ki az élő modellt és hangot a Beállításokban.';

  @override
  String get chooseTheirGroup => 'Válassza ki a csoportjukat';

  @override
  String chooseWhereThisPersonShouldBe(Object? arg1) {
    return 'Válassza ki, hogy ez a személy hol beszélhet $arg1-vel. Ezt később módosíthatja a Ki tud üzenetet küldeni.';
  }

  @override
  String chooseWhichGroupsArg1ShouldJoin(Object? arg1) {
    return 'Válassza ki, hogy a $arg1 mely csoportokhoz csatlakozzon, még akkor is, ha senki nem jelöli meg. Előfordulhat, hogy ez a platform nem különbözteti meg a címkéket a szokásos üzenetektől.';
  }

  @override
  String get chooseWhichModelsEveryAccountOn =>
      'Válassza ki, hogy a szerveren minden fiók mely modelleket választhatja ki, és ';

  @override
  String chooseWhoArg1TalksToAnd(Object? arg1) {
    return 'Válassza ki, hogy a $arg1 kivel beszéljen, és mikor csatlakozik a csoportos csevegésekhez.';
  }

  @override
  String chooseWhoCanReachArg1Then(Object? arg1) {
    return 'Válassza ki, hogy ki érheti el a $arg1-t, majd mentse el a módosításokat.';
  }

  @override
  String get chooseWhoMayMessageTheAgent =>
      'Válassza ki, hogy ki küldhet üzenetet az ügynöknek a WhatsApp-kártyán a „Ki tud üzenetet küldeni” szöveggel.';

  @override
  String get chooseYourDefaultModel =>
      'Válassza ki az\nalapértelmezett modellt.';

  @override
  String get chromiumFilesTheTextEditorAnd =>
      'A Chromium, a fájlok, a szövegszerkesztő és a terminál mind elérhetők a Linux asztalról.';

  @override
  String get claudeCode => 'Claude Code';

  @override
  String get clear => 'Törlés';

  @override
  String get clearAll => 'Minden törlése';

  @override
  String clearArg1(Object? arg1) {
    return 'Tiszta $arg1?';
  }

  @override
  String get clearFilter => 'Tiszta szűrő';

  @override
  String get clearFilters => 'Tiszta szűrők';

  @override
  String get clearSearch => 'Keresés törlése';

  @override
  String get clearView => 'Tiszta nézet';

  @override
  String get cliSession => 'CLI munkamenet';

  @override
  String get clickIsNotSupportedOnThis =>
      'a kattintás nem támogatott ezen a platformon.';

  @override
  String get clickOnceToBeginCapturing =>
      'Kattintson egyszer a rögzítés megkezdéséhez';

  @override
  String get clickTypeAndInteractWithDesktop =>
      'Kattintson, írja be, és lépjen kapcsolatba az asztali alkalmazásokkal.';

  @override
  String clickedAtArg1Arg2(Object? arg1, Object? arg2) {
    return 'Kattintva: ($arg1, $arg2)';
  }

  @override
  String get clickedInTheBrowser => 'Kattintva a böngészőben';

  @override
  String get clientId => 'Ügyfél-azonosító';

  @override
  String get clientSecret => 'Ügyfél titka';

  @override
  String get close => 'Bezárás';

  @override
  String get closeJ => 'Bezárás (⌘J)';

  @override
  String get closeTeachMode => 'Zárja be a Tanítási módot';

  @override
  String get closingTheWindowCanEitherKeep =>
      'Az ablak bezárásával a NeoAgent a háttérben futhat a tálca-hozzáféréssel, vagy teljesen kiléphet az asztali futási környezetből.';

  @override
  String get cloudAndSelfHostedInstancesAre =>
      'A felhő és a saját üzemeltetésű példányok támogatottak. A helyi és magánhálózati URL-ek akkor működnek, ha a NeoAgent eléri őket.';

  @override
  String get cloudComputer => 'Felhő számítógép';

  @override
  String cloudComputerArg1(Object? arg1) {
    return 'Felhőalapú számítógép · $arg1';
  }

  @override
  String get cloudComputerSettingsSavedRestartThe =>
      'A felhőalapú számítógép beállításai mentve. Ezek alkalmazásához indítsa újra a kiszolgálót.';

  @override
  String get cloudComputerVm => 'Felhőalapú számítógép (VM)';

  @override
  String get cloudComputers => 'Felhő számítógépek';

  @override
  String get codeHosting => 'Kódtárhely';

  @override
  String get commaSeparatedChannelNamesWithoutThe =>
      'Vesszővel elválasztott csatornanevek # nélkül.';

  @override
  String get commaSeparatedForExampleGeneralHelp =>
      'Vesszővel elválasztva, például #general, #help';

  @override
  String get commaSeparatedTheIssueMustHave =>
      'Vesszővel elválasztva. A probléma mindegyiknek meg kell jelennie.';

  @override
  String commandFailedArg1Arg2(Object? arg1, Object? arg2) {
    return 'A parancs sikertelen ($arg1): $arg2';
  }

  @override
  String get commandIsRequired => 'Parancs szükséges.';

  @override
  String get commandOutputAccumulatorIsNotActive =>
      'A parancskimeneti akkumulátor nem aktív.';

  @override
  String commandOutputUploadFailedArg1Arg2(Object? arg1, Object? arg2) {
    return 'A parancskimenet feltöltése sikertelen ($arg1): $arg2';
  }

  @override
  String get commandOutputUploadOmittedArtifactMetadata =>
      'A parancs kimeneti feltöltése kihagyta a műtermék metaadatait.';

  @override
  String get commandOutputWasAlreadyFinalized =>
      'A parancs kimenete már véglegesítésre került.';

  @override
  String get commandVXdotoolDevNull2 => 'command -v xdotool >/dev/null 2>&1';

  @override
  String get commandsApps => 'Parancsok és alkalmazások';

  @override
  String get commandsRunInTheSamePersistent =>
      'A parancsok ugyanazon az állandó számítógépen futnak, amelyet a látható asztal is használ.';

  @override
  String get communityChatops => 'Közösség és ChatOps';

  @override
  String get completeSetup => 'Teljes beállítás';

  @override
  String get completeTheWorkflowOnTheDesktop =>
      'Fejezze be a munkafolyamatot az asztalon.';

  @override
  String get completed => 'Befejezve';

  @override
  String get completelyBlockedTheAgentCannotUse =>
      'Teljesen blokkolva – az ügynök nem használhatja ezt a kategóriát.';

  @override
  String get computerShell => 'Számítógép héj';

  @override
  String get computerUsedByThisSession =>
      'A munkamenet által használt számítógép';

  @override
  String get computerWorkspace => 'Számítógépes munkaterület';

  @override
  String get configurablePersonalWebhookBridge =>
      'Konfigurálható személyes webhook híd';

  @override
  String get configurableRelayOrWebhookBridge =>
      'Konfigurálható relé vagy webhook híd';

  @override
  String get configurableTalkWebhookBridge => 'Konfigurálható Talk webhook híd';

  @override
  String get configurableWebInboxBridge => 'Konfigurálható webes postafiók híd';

  @override
  String get configurableWebhookBridge => 'Konfigurálható webhook híd';

  @override
  String get configurableWebhooks => 'Konfigurálható Webhookok';

  @override
  String get configurationOrInTheEnvFile =>
      'Konfiguráció vagy az .env fájlban.';

  @override
  String get configure => 'Konfigurálás';

  @override
  String get configureWorkspaceBehaviorAndModelDefaults =>
      'Konfigurálja a munkaterület viselkedését és a modell alapértelmezett beállításait.';

  @override
  String configuredArg1(Object? arg1) {
    return 'Konfigurált $arg1';
  }

  @override
  String get confirmEmailChanges => 'Erősítse meg az e-mail módosításokat';

  @override
  String get confirmNewSignUps => 'Erősítse meg az új regisztrációkat';

  @override
  String get confirmPassword => 'Erősítse meg a jelszót';

  @override
  String get confirmPassword2 => 'Jelszó megerősítése';

  @override
  String get confirmYourEmailBeforeSigningIn =>
      'A bejelentkezés előtt erősítse meg e-mail-címét. Ellenőrizze a NeoAgent szolgáltatási e-mail üzenetét.';

  @override
  String get connect => 'Csatlakozás';

  @override
  String get connectAMessagingPlatform =>
      'Csatlakoztasson egy\nüzenetküldő platformot.';

  @override
  String get connectAPublicHttpsHomeAssistant =>
      'Csatlakoztasson egy nyilvános HTTPS Home Assistant végpontot egy hosszú élettartamú hozzáférési tokennel. A helyi, visszahurkolt és magánhálózati címeket a szerver blokkolja.';

  @override
  String get connectAccount => 'Fiók csatlakoztatása';

  @override
  String connectArg1(Object? arg1) {
    return 'Csatlakoztassa a $arg1-t';
  }

  @override
  String get connectAsManyAccountsAsYou =>
      'Csatlakoztasson annyi fiókot, amennyit csak szeretne. Minden alkalmazás más fiókot használhat.';

  @override
  String connectChannelsChooseWhoArg1Talks(Object? arg1) {
    return 'Csatlakoztasson csatornákat, válassza ki, hogy $arg1 kivel beszéljen, és nézze meg a legutóbbi tevékenységet.';
  }

  @override
  String get connectInstance => 'Csatlakozás példány';

  @override
  String get connectThisIntegrationFirstToPick =>
      'Először csatlakoztassa ezt az integrációt a fiók kiválasztásához.';

  @override
  String get connectToThisServer => 'Csatlakozás ehhez a szerverhez';

  @override
  String get connectWhatsapp => 'Csatlakoztassa a WhatsApp-ot';

  @override
  String get connectYourNextcloudInstanceIncludingSelf =>
      'Csatlakoztassa Nextcloud-példányát, beleértve a saját üzemeltetésű kiszolgálókat is. A NeoAgent megnyitja a Nextcloud saját bejelentkezési oldalát, így jelszóval, SSO-val vagy 2FA-val jelentkezhet be.';

  @override
  String get connectYourSelfHostedNeorecallServer =>
      'Csatlakoztassa saját üzemeltetésű NeoRecall szerverét. A NeoAgent csak olvasási hozzáférést kap a helyi kereséshez, az emlékekhez és az átiratokhoz, miután jóváhagyta az OAuth képernyőt.';

  @override
  String get connected => 'Csatlakozva';

  @override
  String get connectedAccount => 'Kapcsolt fiók';

  @override
  String connectedArg1(Object? arg1) {
    return 'Csatlakoztatva a $arg1';
  }

  @override
  String get connectedInstance => 'Csatlakoztatott példány';

  @override
  String get connectedNeorecallUser => 'Csatlakozott NeoRecall felhasználó';

  @override
  String get connectedNextcloudUser => 'Csatlakozott Nextcloud-felhasználó';

  @override
  String get connectedServer => 'Csatlakoztatott szerver';

  @override
  String get connectingToTheLiveVoiceModel =>
      'Csatlakozás az élő hangmodellhez...';

  @override
  String connectionArg1(Object? arg1) {
    return 'Csatlakozás #$arg1';
  }

  @override
  String get connectionId => 'Csatlakozási azonosító';

  @override
  String get connectionLooksGood => 'A kapcsolat jól néz ki.';

  @override
  String get connectionMethod => 'Csatlakozási mód';

  @override
  String get containsTextOptional => 'Szöveget tartalmaz (nem kötelező)';

  @override
  String get content => 'Tartalom';

  @override
  String get contentSecurityPolicy => 'tartalombiztonsági szabályzat';

  @override
  String get continue2 => 'Folytatás';

  @override
  String get continueFullSetup => 'Folytassa a teljes beállítást';

  @override
  String get continueRun => 'Folytassa a futást';

  @override
  String get continueToSetup => 'Folytassa a beállítással';

  @override
  String get controlSurface => 'VEZÉRLŐFELÜLET';

  @override
  String controlsAccessToArg1Tools(Object? arg1) {
    return 'Szabályozza a $arg1 szerszámokhoz való hozzáférést.';
  }

  @override
  String get conversation => 'Beszélgetés';

  @override
  String get conversationIdUsedWhenThisAgent =>
      'A beszélgetés azonosítója akkor használatos, amikor ez az ügynök csevegést indít.';

  @override
  String get cookieSetup => 'Cookie-beállítás';

  @override
  String get cookiesNotConfigured => 'A cookie-k nincsenek konfigurálva';

  @override
  String get copiedAsCsv => 'CSV-ként másolva';

  @override
  String get copiedDebugInfo => 'Hibakeresési adatok másolva';

  @override
  String get copiedExportForTheLast5 =>
      'Az utolsó 5 üzenet exportálása másolva';

  @override
  String get copiedFullPrompt => 'Teljes prompt másolva';

  @override
  String get copiedLogs => 'Másolt naplók';

  @override
  String get copiedRunId => 'Futtatási azonosító másolva';

  @override
  String get copy => 'Másolás';

  @override
  String get copyAll => 'Az összes másolása';

  @override
  String get copyCodes => 'Kódok másolása';

  @override
  String get copyCsv => 'CSV másolása';

  @override
  String get copyDebugInfo => 'Hibakeresési adatok másolása';

  @override
  String get copyLink => 'Link másolása';

  @override
  String get copyLogs => 'Naplók másolása';

  @override
  String get copyPrompt => 'Prompt másolása';

  @override
  String get copyResponse => 'Válasz másolása';

  @override
  String get copyRunId => 'Futtatásazonosító másolása';

  @override
  String get copyWebhookUrl => 'Webhook URL másolása';

  @override
  String get core => 'Core';

  @override
  String get coreMemory => 'központi memória';

  @override
  String get coreServicesThisServerDependsOn =>
      'Az alapvető szolgáltatások, amelyektől ez a szerver függ.';

  @override
  String get corsDomainHttpsPublicUrlOrigins =>
      'cors domain https nyilvános URL eredete';

  @override
  String get couldHelp => 'Segíthet';

  @override
  String get couldNotApproveQrLogin =>
      'Nem sikerült jóváhagyni a QR-bejelentkezést.';

  @override
  String get couldNotApproveQrPairing =>
      'Nem sikerült jóváhagyni a QR-párosítást.';

  @override
  String get couldNotConnect => 'Nem sikerült csatlakozni.';

  @override
  String get couldNotCreateBinding => 'Nem sikerült kötést létrehozni.';

  @override
  String get couldNotDisconnectBitwarden =>
      'Nem sikerült leválasztani a Bitwardent.';

  @override
  String get couldNotDisconnectHomeAssistant =>
      'Nem sikerült leválasztani az Otthoni asszisztenst.';

  @override
  String get couldNotDisconnectNeorecall =>
      'Nem sikerült leválasztani a NeoRecallt.';

  @override
  String get neocloudSetup => 'NeoCloud beállítása';

  @override
  String get connectYourNeocloudServer =>
      'Csatlakoztasd a NeoCloud-szerveredet. A NeoCloud bejelentkezési oldalán választhatod ki, mit tehet a NeoAgent a fájljaiddal, és küldhet-e dokumentumokat aláírásra.';

  @override
  String get useANeocloudUrlTheNeoagent =>
      'Olyan NeoCloud URL-t használj, amelyet a NeoAgent-szerver elér. A NeoAgent PUBLIC_URL-jének az OAuth-visszahíváshoz ebből a böngészőből is elérhetőnek kell lennie.';

  @override
  String get connectedNeocloudUser => 'Csatlakoztatott NeoCloud-felhasználó';

  @override
  String get neocloudServerUrl => 'NeoCloud-szerver URL';

  @override
  String get neocloudServerUrlIsRequired =>
      'A NeoCloud-szerver URL megadása kötelező.';

  @override
  String get couldNotSaveNeocloudSetup =>
      'Nem sikerült menteni a NeoCloud beállítását.';

  @override
  String get disconnectNeocloud => 'Leválasztod a NeoCloudot?';

  @override
  String get thisRemovesTheNeocloudServerUrl =>
      'Ez eltávolítja a NeoCloud-szerver URL-jét és az ügynökhöz csatlakoztatott összes NeoCloud-fiókot.';

  @override
  String get couldNotDisconnectNeocloud =>
      'Nem sikerült leválasztani a NeoCloudot.';

  @override
  String get neocloudUrlHelperText =>
      'A helyi és magánhálózati URL-ek működnek, ha a NeoAgent-szerver eléri őket. A titkosított széfekben lévő fájlok soha nem láthatók a NeoAgent számára.';

  @override
  String get couldNotDisconnectNextcloud =>
      'Nem sikerült leválasztani a Nextcloudot.';

  @override
  String get couldNotDisconnectTrello => 'Nem sikerült leválasztani a Trellót.';

  @override
  String get couldNotLoadDecisions => 'Nem sikerült betölteni a döntéseket';

  @override
  String get couldNotLoadUsageData =>
      'Nem sikerült betölteni a használati adatokat.';

  @override
  String couldNotOpenLinuxSettingsAutomatically(Object? arg1) {
    return 'Nem sikerült automatikusan megnyitni a Linux beállításait.$arg1';
  }

  @override
  String get couldNotOpenTheProviderLinking =>
      'Nem sikerült megnyitni a szolgáltatói linkoldalt.';

  @override
  String get couldNotOpenTheProviderSign =>
      'Nem sikerült megnyitni a szolgáltató bejelentkezési oldalát.';

  @override
  String get couldNotOpenTrelloInYour =>
      'Nem sikerült megnyitni a Trellót a böngészőben.';

  @override
  String get couldNotOpenWorkspaceFileDownload =>
      'Nem sikerült megnyitni a munkaterület-fájl letöltését.';

  @override
  String get couldNotReadTheAndroidApp =>
      'Nem sikerült beolvasni az Android alkalmazáscsomagot.';

  @override
  String get couldNotReadTheApk => 'Nem sikerült beolvasni az APK-t.';

  @override
  String couldNotRemoveKeyArg1(Object? arg1) {
    return 'Nem sikerült eltávolítani a kulcsot: $arg1';
  }

  @override
  String get couldNotSaveAgent => 'Nem sikerült menteni az ügynököt.';

  @override
  String get couldNotSaveBitwardenSetup =>
      'Nem sikerült menteni a Bitwarden beállítást.';

  @override
  String get couldNotSaveHomeAssistantSetup =>
      'Nem sikerült menteni a Home Assistant beállítását.';

  @override
  String get couldNotSaveNeorecallSetup =>
      'Nem sikerült menteni a NeoRecall beállítását.';

  @override
  String get couldNotSaveNextcloudSetup =>
      'Nem sikerült menteni a Nextcloud beállítását.';

  @override
  String get couldNotSaveTrelloSetup =>
      'Nem sikerült menteni a Trello beállítását.';

  @override
  String get couldNotSendConfirmationEmail =>
      'nem tudott visszaigazoló e-mailt küldeni';

  @override
  String get couldNotStart => 'Nem sikerült elindítani';

  @override
  String get countAIdAsFiles => '       COUNT(a.id) AS files,\n';

  @override
  String get countAsRuns => '       COUNT(*) AS runs,\n';

  @override
  String get countDistinctRIdAsRuns => '       COUNT(DISTINCT r.id) AS runs,\n';

  @override
  String get countRIdAsRuns => '       COUNT(r.id) AS runs\n';

  @override
  String get create => 'Létrehozása';

  @override
  String get createAPasswordFirstToChange =>
      'Először hozzon létre egy jelszót a fiók e-mail-címének megváltoztatásához.';

  @override
  String get createAPasswordOrLinkAnother =>
      'hozzon létre egy jelszót, vagy kapcsoljon össze egy másik szolgáltatót, mielőtt eltávolítaná ezt a bejelentkezési módot';

  @override
  String get createLink => 'Link létrehozása';

  @override
  String get createOrModifyFilesInYour =>
      'Fájlokat hozhat létre vagy módosíthat a munkaterületén.';

  @override
  String get createPassword => 'Jelszó létrehozása';

  @override
  String get createTheFirstAccount => 'Hozd létre az első fiókot';

  @override
  String get createUpdateOrDeleteSkills =>
      'Készségek létrehozása, frissítése vagy törlése.';

  @override
  String get creatingYourSkill => 'Képességed kialakítása…';

  @override
  String get credentialBindings => 'Hitelesítési adatok kötései';

  @override
  String get credentialUse => 'Hitelesítési adatok használata';

  @override
  String get cronBasedRecurringRunsAndOne =>
      'Cron alapú ismétlődő futtatások és egyszeri időzített végrehajtás.';

  @override
  String get cronExpression => 'Cron kifejezés';

  @override
  String get ctrlEnterRunsTheQuery => 'Ctrl/⌘ + Enter futtatja a lekérdezést.';

  @override
  String get ctrlShiftSpace => 'Ctrl + Shift + szóköz';

  @override
  String currentEmailArg1(Object? arg1) {
    return 'Jelenlegi e-mail cím: $arg1';
  }

  @override
  String get currentPassword => 'Jelenlegi jelszó';

  @override
  String get currentPasswordIsIncorrect => 'a jelenlegi jelszó helytelen';

  @override
  String get currentTwoStepLoginCode =>
      'Jelenlegi kétlépcsős bejelentkezési kód';

  @override
  String get customAccess => 'Egyéni hozzáférés';

  @override
  String get customCron => 'Egyedi Cron';

  @override
  String get customCronMustHave5Fields =>
      'Az egyéni Cronnak 5 mezővel kell rendelkeznie.';

  @override
  String get customEndpoint => 'egyéni végpont';

  @override
  String get customField => 'Egyéni mező';

  @override
  String get customHeader => 'Egyéni fejléc';

  @override
  String get customHeadersJson => 'Egyéni fejlécek (JSON)';

  @override
  String get customOpenaiCompatible => 'Egyedi OpenAI-kompatibilis';

  @override
  String get customOpenaiCompatibleEndpoint =>
      'Egyéni OpenAI-kompatibilis végpont';

  @override
  String get customOutgoingUrl => 'Egyéni kimenő URL';

  @override
  String get dAllowedPermissionsJsonAsAllowed =>
      '       d.allowed_permissions_json AS allowed,\n';

  @override
  String get dCreatedAtAsSince => '       d.created_at AS since\n';

  @override
  String get daily => 'Naponta';

  @override
  String get dailyRecap => 'Napi összefoglaló';

  @override
  String get databaseQuerySelectCsvTemplates =>
      'adatbázis-lekérdezés válasszon csv-sablonokat';

  @override
  String dayArg1(Object? arg1) {
    return '$arg1 nap';
  }

  @override
  String get dayOfMonth => 'A hónap napja';

  @override
  String get decideWhichToolsYourAgentMay =>
      'döntse el, hogy az ügynöke milyen eszközöket használhat. Látják a nevedet és ';

  @override
  String get decisionHigherUpTheChainWins =>
      'döntés feljebb a lánc nyer, és zárat mutat a ';

  @override
  String decisionsShowUpHereAsArg1(Object? arg1, Object? arg2) {
    return 'A döntések itt jelennek meg, mivel a $arg1 a jóváhagyott $arg2 csoportokat olvassa. Csak a legfrissebb 30 marad meg, és a szerver újraindulásakor visszaáll.';
  }

  @override
  String get decline => 'Elutasítás';

  @override
  String deepRunStepArg1(Object? arg1) {
    return 'mélyfutás · $arg1 lépés';
  }

  @override
  String get deepgramKey => 'Deepgram kulcs';

  @override
  String get default2 => 'Alapértelmezett';

  @override
  String get default3 => 'ALAPÉRTELMEZETT';

  @override
  String defaultArg1(Object? arg1) {
    return 'Alapértelmezett ($arg1)';
  }

  @override
  String get defaultConversation => 'Alapértelmezett beszélgetés';

  @override
  String get defaultForNewGroups => 'Új csoportok alapértelmezett beállítása';

  @override
  String get defaultGroupParticipation => 'Alapértelmezett csoportos részvétel';

  @override
  String get defaultNeoagentWorkspace =>
      'Alapértelmezett NeoAgent munkaterület';

  @override
  String get defaultOpenai => 'Alapértelmezett (OpenAI)';

  @override
  String get defaultRateLimits => 'Alapértelmezett sebességkorlátok';

  @override
  String get defaultRateLimitsSaved =>
      'Az alapértelmezett sebességkorlátok mentve.';

  @override
  String get defaultRouting => 'Alapértelmezett útválasztás';

  @override
  String get defaultSpace => 'Alapértelmezett tér';

  @override
  String get delete => 'Törölje';

  @override
  String get deleteAccount => 'Fiók törlése';

  @override
  String get deleteAccountPermanently => 'Véglegesen törli a fiókot?';

  @override
  String get deleteAnAccount => 'Fiók törlése';

  @override
  String deleteArg1(Object? arg1) {
    return 'Törli a @$arg1-t?';
  }

  @override
  String deleteArg12(Object? arg1) {
    return 'Törlés ($arg1)';
  }

  @override
  String deleteArg1Arg2Permanently(Object? arg1, Object? arg2) {
    return 'Véglegesen törli a $arg1 $arg2 elemet?';
  }

  @override
  String get deleteBinding => 'Kötés törlése';

  @override
  String get deleteCoreMemoryEntry => 'Törli az alapmemória bejegyzést?';

  @override
  String get deleteMcpServer => 'Törli az MCP-kiszolgálót?';

  @override
  String get deleteMemory => 'Törli a memóriát?';

  @override
  String get deletePermanentlyErasesAnAccountAnd =>
      'A törlés véglegesen törli a fiókot és minden adatát ';

  @override
  String get deleteRun => 'Törli a futtatást?';

  @override
  String get deleteRun2 => 'Futtatás törlése';

  @override
  String get deleteSelectedMemories => 'Törli a kiválasztott emlékeket?';

  @override
  String get deleteSession => 'Törli a munkamenetet?';

  @override
  String get deleteSkill => 'Törli a készségeket?';

  @override
  String get deleteTask => 'Törli a rutint?';

  @override
  String deletedArg1(Object? arg1) {
    return '\"$arg1\" törölve.';
  }

  @override
  String deletedArg1AndAllOfTheir(Object? arg1) {
    return 'A @$arg1 és az összes adatuk törölve.';
  }

  @override
  String get deliverableArtifactProduced => 'Szállítandó műtárgy készült';

  @override
  String get deliverableCompleted => 'A leszállítás kész';

  @override
  String get deliverableExecutionStarted =>
      'A szállítható végrehajtás megkezdődött';

  @override
  String get deliverableSelected => 'Szállítandó kiválasztva';

  @override
  String get deliverableValidationFailed =>
      'A kézbesíthető ellenőrzés sikertelen';

  @override
  String get deliverableValidationStarted =>
      'A szállítható érvényesítés megkezdődött';

  @override
  String get deny => 'Megtagadás';

  @override
  String get describeTheOutcomeThenDemonstrateIt =>
      'Írja le az eredményt, majd mutassa be az asztalon';

  @override
  String get describeWhatToBuildOrChange =>
      'Írja le, mit kell építeni vagy megváltoztatni…';

  @override
  String get description => 'Leírás';

  @override
  String get desktopApp => 'Asztali alkalmazás';

  @override
  String get desktopAppControlsAvailable =>
      'Az asztali alkalmazásvezérlők elérhetők';

  @override
  String get desktopCaptureIsNotAvailableOn =>
      'Az asztali rögzítés nem érhető el ezen a platformon.';

  @override
  String get desktopCommandOutputUploadCancelled =>
      'Az asztali parancs kimenetének feltöltése megszakítva.';

  @override
  String get desktopCompanionCommandWasCancelled =>
      'Az asztali társparancs törölve.';

  @override
  String get desktopCompanionConnectionTimedOut =>
      'Az asztali társkapcsolat időtúllépése lejárt.';

  @override
  String get desktopCompanionHandshakeTimedOut =>
      'Az asztali társ kézfogás ideje lejárt.';

  @override
  String get desktopCompanionIsNotAvailableHere =>
      'Az asztali kísérő itt nem érhető el.';

  @override
  String get desktopCompanionIsPausedLocally =>
      'Az asztali kísérő helyileg szünetel.';

  @override
  String desktopCompanionMessageHandlingFailedArg1(Object? arg1) {
    return 'Az asztali kísérőüzenetek kezelése nem sikerült: $arg1';
  }

  @override
  String get desktopCompanionPermissionSettingsAreUnavailable =>
      'Az asztali kísérőengedély-beállítások nem érhetők el az interneten.';

  @override
  String get desktopCompanionPermissionSettingsAreUnavailable2 =>
      'Az asztali kísérőengedély-beállítások nem érhetők el ezen a platformon.';

  @override
  String get desktopCompanionRejected => 'Az asztali társ elutasítva.';

  @override
  String desktopCompanionResponseFailedArg1(Object? arg1) {
    return 'Az asztali kísérő válasza sikertelen: $arg1';
  }

  @override
  String get desktopControl => 'Asztali vezérlés';

  @override
  String get desktopFailedToStart => 'Asztal nem indult';

  @override
  String desktopStreamCaptureFailedArg1(Object? arg1) {
    return 'Az asztali adatfolyam rögzítése nem sikerült: $arg1';
  }

  @override
  String get destinationId => 'Cél azonosítója';

  @override
  String get deviceAccess => 'Eszköz hozzáférés';

  @override
  String get deviceSettings => 'Eszközbeállítások';

  @override
  String get devices => 'Eszközök';

  @override
  String get diagnosticsSaved => 'Diagnosztika mentve.';

  @override
  String get directBluebubblesImessageBridge =>
      'Közvetlen BlueBubbles iMessage híd';

  @override
  String get directMessagesRemainResponsiveAllowlistedGroups =>
      'A közvetlen üzenetek továbbra is reagálnak. Az engedélyezett csoportok az alábbi részvételi módot használják.';

  @override
  String get directoryDoesNotExist => 'A címtár nem létezik.';

  @override
  String get disable2fa => 'A 2FA letiltása';

  @override
  String get disableAll => 'Az összes letiltása';

  @override
  String get discard => 'Eldobni';

  @override
  String get disconnect => 'Leválasztás';

  @override
  String get disconnectHomeAssistant => 'Leválasztja az Otthoni asszisztenst?';

  @override
  String get disconnectNeorecall => 'Leválasztja a NeoRecallt?';

  @override
  String get disconnectNextcloud => 'Lekapcsolja a NextCloudot?';

  @override
  String get disconnectPlatform => 'Válassza le a platformot';

  @override
  String get disconnectTrello => 'Lekapcsolja a Trellót?';

  @override
  String get discoveryFailed => 'A felfedezés nem sikerült';

  @override
  String get dismiss => 'Elvetés';

  @override
  String get displayIdIsRequired => 'Megjelenítési azonosító szükséges.';

  @override
  String get displayName => 'Megjelenítési név';

  @override
  String get displayNameMustBe64Characters =>
      'A megjelenített név legfeljebb 64 karakterből állhat.';

  @override
  String get displayNameSaved => 'Megjelenítési név mentve.';

  @override
  String get doNotIncludeYourUsernameOr =>
      'Ne adja meg felhasználónevét vagy e-mail címét.';

  @override
  String get done => 'Kész';

  @override
  String get downloadingTheNeoagentBackend =>
      'A NeoAgent háttérprogram letöltése';

  @override
  String get draft => 'Piszkozat';

  @override
  String get dragIsNotSupportedOnThis =>
      'a drag nem támogatott ezen a platformon.';

  @override
  String get draggedOnTheScreen => 'Húzva a képernyőn';

  @override
  String get dropAnApkOrApkBundle =>
      'A telepítéshez dobjon ide egy APK-t vagy APK-csomagot';

  @override
  String get dropApkOrApksHere => 'Dobja ide az APK-t vagy az .apks-t';

  @override
  String get durableInstructionsForVoiceAndInteraction =>
      'Tartós utasítások a hanghoz és az interakciós stílushoz. A biztonsági és végrehajtási szabályok továbbra is elsőbbséget élveznek.';

  @override
  String get eGAlexSLaptop => 'például Alex laptopja';

  @override
  String get eGMyLocalServer => 'pl. A helyi szerverem';

  @override
  String get edit => 'Szerkesztés';

  @override
  String get editAgent => 'Ügynök szerkesztése';

  @override
  String get editCoreMemoryEntry => 'Szerkessze az alapvető memóriabejegyzést';

  @override
  String get editInstructions => 'Szerkessze az utasításokat';

  @override
  String get editMcpServer => 'MCP Server szerkesztése';

  @override
  String get editTask => 'Rutin szerkesztése';

  @override
  String editedArg1(Object? arg1) {
    return 'Szerkesztette $arg1';
  }

  @override
  String get email => 'E-mail';

  @override
  String get emailAccountOwnersAboutSignIns =>
      'E-mail fióktulajdonosok a szokatlannak tűnő bejelentkezésekről.';

  @override
  String get emailAccountOwnersWhenTheirAccount =>
      'E-mail küldése a fióktulajdonosoknak, ha fiókadatok megváltoznak.';

  @override
  String get emailCode => 'E-mail kód';

  @override
  String get emailConfirmationRequired => 'email megerősítés szükséges';

  @override
  String get emailIsAlreadyInUse => 'az email már használatban van';

  @override
  String get emailSavedIfConfirmationIsRequired =>
      'E-mail mentve. Ha megerősítésre van szükség, ellenőrizze az új címet a NeoAgent megerősítő hivatkozásért.';

  @override
  String get emailSettingsSaved => 'Az e-mail beállítások elmentve.';

  @override
  String get emailUnverified => 'Az e-mail-cím nem ellenőrizve';

  @override
  String get empty => 'Üres';

  @override
  String get emptyFile => 'Üres fájl';

  @override
  String get emptyFolder => 'Üres mappa';

  @override
  String emptyUsesTheServerDefaultArg1(Object? arg1) {
    return 'Az Empty a szerver alapértelmezett értékét használja ($arg1).';
  }

  @override
  String get enable2fa => '2FA engedélyezése';

  @override
  String get enableAll => 'Összes engedélyezése';

  @override
  String get enableBehaviorModules => 'Viselkedési modulok engedélyezése';

  @override
  String get enableOrDisableModels => 'Modellek engedélyezése vagy letiltása';

  @override
  String get enabled => 'Engedélyezve';

  @override
  String get encryptedPrivateToYourAccount => 'Titkosított, privát fiók';

  @override
  String get end => 'Vége';

  @override
  String get endCall => 'Hívás befejezése';

  @override
  String get endVoiceCall => 'Befejezi a hanghívást?';

  @override
  String get endpoint => 'Végpont';

  @override
  String get enterAPassword => 'Adjon meg egy jelszót.';

  @override
  String get enterAUsername => 'Adjon meg egy felhasználónevet.';

  @override
  String get enterAValidEmailAddress => 'Adjon meg egy érvényes e-mail címet.';

  @override
  String get enterAnAddressManually => 'Adjon meg egy címet manuálisan';

  @override
  String get enterAnApiKeyFirst => 'Először írjon be egy API-kulcsot.';

  @override
  String get enterInviteLink => 'Írja be a meghívó linkjét';

  @override
  String get enterTheAddressOfANeoagent => 'Adja meg a NeoAgent szerver címét.';

  @override
  String enterTheDetailsArg1GaveYou(Object? arg1, Object? arg2) {
    return 'Adja meg a $arg1 által megadott adatokat, hogy a $arg2 üzeneteket küldhessen és fogadhasson.';
  }

  @override
  String get enterYour2faOrRecoveryCode =>
      'Adja meg 2FA vagy helyreállítási kódját.';

  @override
  String get enterYourCurrentPasswordToChange =>
      'A módosításhoz adja meg jelenlegi jelszavát.';

  @override
  String get enterYourCurrentPasswordToSave =>
      'Adja meg jelenlegi jelszavát az e-mail módosítások mentéséhez.';

  @override
  String get enterYourNeoagentAccountDetails =>
      'Adja meg NeoAgent fiókjának adatait.';

  @override
  String get enterYourUsernameOrAccountEmail =>
      'Adja meg felhasználónevét vagy fiókjának e-mail-címét. A NeoAgent visszaállítási hivatkozást küld, ha megfelel a fióknak.';

  @override
  String get enterYourUsernameOrEmail =>
      'Adja meg felhasználónevét vagy e-mail címét.';

  @override
  String entityArg1(Object? arg1) {
    return 'Entitás: $arg1';
  }

  @override
  String get environment => 'Környezet';

  @override
  String get error => 'Hiba';

  @override
  String errorArg1(Object? arg1) {
    return '\nhiba: $arg1';
  }

  @override
  String get errorsFromTheRecentLogGrouped =>
      'Hibák a legutóbbi naplóból, üzenet szerint csoportosítva.';

  @override
  String get errorsProblemsFailures => 'hibák problémák kudarcok';

  @override
  String get eventTypesCommaSeparated =>
      'Eseménytípusok (vesszővel elválasztva)';

  @override
  String get every15Minutes => '15 percenként';

  @override
  String get every30Minutes => '30 percenként';

  @override
  String get everyAccountOnThisServerLoses =>
      'Ezen a szerveren minden fiók elveszíti ezt a megosztott kulcsot. Fiókok ';

  @override
  String get everyAccountOnThisServerUses =>
      'Ezen a szerveren minden fiók ezt a címet használja: ';

  @override
  String get everyActiveSessionForThisAccount =>
      'A fiók minden aktív munkamenete véget ér. Be tudnak jelentkezni ';

  @override
  String get everyDay0800 => 'Minden nap · 08:00';

  @override
  String get everyDay2000 => 'Minden nap · 20:00';

  @override
  String get everyHour => 'Minden órában';

  @override
  String get everyRunOnThisServerAll =>
      'Minden futás ezen a szerveren, minden alkalommal.';

  @override
  String everyoneInTheseGroupsChannelsOr(Object? arg1) {
    return 'Ezekben a csoportokban, csatornákban vagy szobákban mindenki beszélhet a $arg1-vel.';
  }

  @override
  String get everyoneInThisGroup => 'Mindenki ebben a csoportban';

  @override
  String everythingArg1TurnedOffForYour(Object? arg1) {
    return 'Minden, amit a $arg1 kikapcsolt az ügynökénél, megérkezik ';
  }

  @override
  String get everythingElseIsTurnedOff => 'Minden más ki van kapcsolva.';

  @override
  String get everythingIsAvailableFromTheDesktop =>
      'Minden elérhető az asztalról.';

  @override
  String everythingYouTurnedOffForArg1(Object? arg1) {
    return 'Minden, amit kikapcsolt a $arg1 esetében, visszatér ';
  }

  @override
  String get exactWebOriginsAllowedToMake =>
      'Pontos webes források engedélyezik a keresztirányú kéréseket, ';

  @override
  String get executeJavascriptInsideYourBrowserSession =>
      'Futtassa a JavaScriptet a böngésző munkamenetén belül.';

  @override
  String get execution => 'Végrehajtás';

  @override
  String get executionDetailsAreUnavailableForThis =>
      'A végrehajtás részletei ehhez a futtatáshoz nem állnak rendelkezésre.';

  @override
  String get executionPlanCreated => 'Kiviteli terv készült.';

  @override
  String exerciseArg1Sessions(Object? arg1) {
    return '$arg1 gyakorlatok';
  }

  @override
  String exitArg1(Object? arg1) {
    return '[kilépés a $arg1-ből]';
  }

  @override
  String expiresArg1(Object? arg1) {
    return 'Lejár a $arg1';
  }

  @override
  String get explainThisProject => 'Magyarázza el ezt a projektet';

  @override
  String exploredArg1(Object? arg1) {
    return 'Feltárt $arg1';
  }

  @override
  String exploredArg1Arg2(Object? arg1, Object? arg2) {
    return 'Feltárt $arg1$arg2';
  }

  @override
  String get exploredTheWorkspace => 'Felfedezte a munkaterületet';

  @override
  String exportFailedArg1(Object? arg1) {
    return 'Az exportálás sikertelen: $arg1';
  }

  @override
  String get exportLast5Messages => 'Az utolsó 5 üzenet exportálása';

  @override
  String get exportMyData => 'Exportálja az adataimat';

  @override
  String externalBrowserLaunchFailedWithExit(Object? arg1) {
    return 'A külső böngésző indítása nem sikerült a $arg1 kilépési kóddal.';
  }

  @override
  String get externalBrowserLaunchIsNotSupported =>
      'A külső böngészőindítás nem támogatott ezen a platformon.';

  @override
  String get externalBrowserLaunchTimedOut =>
      'A külső böngésző indítása időtúllépést szenvedett.';

  @override
  String get externalMcpTools => 'Külső és MCP eszközök';

  @override
  String get extraButtons => 'Extra gombok';

  @override
  String get extractingTheNeoagentRuntime =>
      'A NeoAgent futtatókörnyezet kibontása';

  @override
  String get failed => 'Sikertelen';

  @override
  String failedToConnectArg1(Object? arg1) {
    return 'Nem sikerült csatlakoztatni: $arg1';
  }

  @override
  String failedToConnectArg1Arg2(Object? arg1, Object? arg2) {
    return 'Nem sikerült a $arg1 csatlakoztatása: $arg2';
  }

  @override
  String failedToDeleteArg1Arg2(Object? arg1, Object? arg2) {
    return 'A „$arg1” törlése nem sikerült: $arg2';
  }

  @override
  String get failedToFetch => 'nem sikerült lekérni';

  @override
  String failedToGeneratePromptArg1(Object? arg1) {
    return 'Nem sikerült generálni: $arg1';
  }

  @override
  String get failedToLaunchExternalBrowserVia =>
      'Nem sikerült elindítani a külső böngészőt az url_launcher segítségével.';

  @override
  String get failedToLaunchOauthFlow =>
      'Nem sikerült elindítani az OAuth-folyamatot.';

  @override
  String get failedToLoadPolicies => 'Nem sikerült betölteni a házirendeket';

  @override
  String failedToSaveArg1(Object? arg1) {
    return 'Nem sikerült menteni: $arg1';
  }

  @override
  String get failedToSaveMcpServer =>
      'Nem sikerült menteni az MCP-kiszolgálót.';

  @override
  String failedToSaveSelectionArg1(Object? arg1) {
    return 'Nem sikerült menteni a kijelölést: $arg1';
  }

  @override
  String failedToSendNotificationToBackend(Object? arg1) {
    return 'Nem sikerült értesítést küldeni a háttérrendszernek: $arg1';
  }

  @override
  String get fair => 'Fair';

  @override
  String get fasterReplies => 'Gyorsabb válaszok';

  @override
  String get fewerModelCalls => 'Kevesebb modellhívás';

  @override
  String get fieldEmptyToRestoreTheBuilt =>
      'üres mező a beépített alapértelmezett érték visszaállításához.';

  @override
  String get fileExceedsThe1MibEditor =>
      'A fájl meghaladja az 1 MiB szerkesztő korlátot.';

  @override
  String get fileExceedsTheSupportedSizeLimit =>
      'A fájl meghaladja a támogatott méretkorlátot.';

  @override
  String get fileWrites => 'Fájl írja';

  @override
  String get filename => 'Fájlnév';

  @override
  String get files => 'Fájlok';

  @override
  String get filesNeoagentWritesOrEditsIn =>
      'A NeoAgent által ebben a munkamenetben írt vagy szerkesztett fájlok itt jelennek meg.';

  @override
  String get filesSavedByAllUsers =>
      'Az összes felhasználó által mentett fájlok';

  @override
  String get fillApprovedLoginsOrAuthenticateRequests =>
      'Töltse ki a jóváhagyott bejelentkezéseket vagy hitelesítse a kéréseket anélkül, hogy titkokat mutatna meg az AI-nak.';

  @override
  String get finalResponse => 'Végső válasz';

  @override
  String get findAPlatform => 'Keressen egy platformot';

  @override
  String get findAndFixABug => 'Találja meg és javítsa ki a hibát';

  @override
  String get findRecentChats => 'Keresse meg a legutóbbi csevegéseket';

  @override
  String get findingTheCorrectNeoagentRuntime =>
      'A megfelelő NeoAgent futási környezet megtalálása';

  @override
  String get finish => 'Befejezés';

  @override
  String get finishAtTheScheduledTime => 'Fejezd be a tervezett időpontban';

  @override
  String finishSigningInToArg1In(Object? arg1) {
    return 'Fejezze be a $arg1 szolgáltatásba való bejelentkezést a böngészőben, majd csatlakozzon újra.';
  }

  @override
  String get flowGraph => 'Flow grafikon';

  @override
  String get flutterApp => 'Flutter alkalmazás';

  @override
  String get focusedExecutionProfile => 'Fókuszált végrehajtási profil';

  @override
  String get folderIdOptional => 'Mappaazonosító (opcionális)';

  @override
  String get folderUnavailable => 'A mappa nem érhető el';

  @override
  String get forExampleHttpsMatrixOrg => 'Például https://matrix.org';

  @override
  String get forHostedOrAdvancedNetworkSetups =>
      'Hosztolt vagy speciális hálózati beállításokhoz';

  @override
  String get forLinksInEmailsBlankUses =>
      'Az e-mailekben található linkekre. Az Üres a szerver nyilvános URL-jét használja.';

  @override
  String get forgotPassword => 'Elfelejtetted a jelszavad?';

  @override
  String get frameUnavailable => 'A keret nem elérhető';

  @override
  String freshnessArg1(Object? arg1) {
    return 'frissesség: $arg1';
  }

  @override
  String get fridays1700 => 'péntek · 17:00';

  @override
  String get fromAgentRuns => 'FROM agent_runs\n';

  @override
  String get fromAgentRunsR => 'FROM agent_runs r\n';

  @override
  String get fromAgentsA => 'FROM agents a\n';

  @override
  String get fromBotfatherAfterYouCreateThe =>
      'A BotFathertől a bot létrehozása után.';

  @override
  String get fromIntegrationConnectionsIc =>
      'FROM integration_connections ic\n';

  @override
  String fromNowOnArg1DecidesWhich(Object? arg1) {
    return 'Mostantól a $arg1 dönti el, hogy az ügynöke milyen eszközöket használhat. Ők ';
  }

  @override
  String get fromTheDiscordDeveloperPortalUnder =>
      'A Discord fejlesztői portálról, a robotod alatt.';

  @override
  String get fromTheLineDevelopersConsole => 'A LINE Developers Console-ból.';

  @override
  String get fromTheMatrixClientOrBot => 'A Matrix kliens vagy bot fiókból.';

  @override
  String get fromTwitchappsComTmiOrYour =>
      'A twitchapps.com/tmi webhelyről vagy a Twitch fejlesztői alkalmazásáról.';

  @override
  String get fromUserDelegationsD => 'FROM user_delegations d\n';

  @override
  String get fromUserSessionsS => 'FROM user_sessions s\n';

  @override
  String get fromUsersU => 'FROM users u\n';

  @override
  String get fullPrompt => 'Teljes prompt';

  @override
  String get fullSetup => 'Teljes beállítás';

  @override
  String get general => 'tábornok';

  @override
  String get generalSettings => 'Általános beállítások';

  @override
  String get generalSettingsSaved => 'Általános beállítások mentve.';

  @override
  String get generateAPromptForAnotherAi =>
      'Hozzon létre egy promptot egy másik AI-hoz, illessze be ide a választ a memóriák importálásához.';

  @override
  String get generatePrompt => 'Prompt generálása';

  @override
  String geofenceTrackingErrorArg1(Object? arg1) {
    return 'Geokerítés követési hiba: $arg1';
  }

  @override
  String get getInspired => 'Merítsen ihletet';

  @override
  String get githubCopilot => 'GitHub másodpilóta';

  @override
  String get githubCopilotAndOpenaiCodex => 'GitHub Copilot és OpenAI Codex';

  @override
  String get githubIssueOpened => 'Megnyílt a GitHub probléma';

  @override
  String get neorecallMemoryCreated => 'NeoRecall memória létrehozva';

  @override
  String githubReleaseCheckFailedWithHttp(Object? arg1) {
    return 'A GitHub kiadásának ellenőrzése sikertelen volt a HTTP $arg1 használatával.';
  }

  @override
  String get githubReleasePayloadWasNotA =>
      'A GitHub kiadásának hasznos tartalma nem volt kiadási lista.';

  @override
  String get githubUsernameThatOpenedTheIssue =>
      'GitHub felhasználónév, amely megnyitotta a problémát';

  @override
  String get gmailMessageReceived => 'Gmail üzenet érkezett';

  @override
  String get good => 'Jó';

  @override
  String get goodAfternoon => 'Jó napot';

  @override
  String get goodEvening => 'Jó estét';

  @override
  String get goodMorning => 'Jó reggelt';

  @override
  String get goodPasswordALittleMoreLength =>
      'Jó jelszó. Kicsit hosszabb hossz erősebbé teszi.';

  @override
  String get googleChat => 'Google Chat';

  @override
  String get googleWorkspace => 'Google Workspace';

  @override
  String get gptLiveUsesYourOpenaiApi =>
      'A GPT-Live az Ön OpenAI API-kulcsát, a Gemini Live pedig a Google AI-kulcsát használja. A változások a következő felhívásra vonatkoznak.';

  @override
  String get grantHealthConnectPermissionsBeforeSyncing =>
      'A szinkronizálás előtt adja meg a Health Connect engedélyeit.';

  @override
  String get groupByAId => 'GROUP BY a.id\n';

  @override
  String get groupByDay => 'GROUP BY day\n';

  @override
  String get groupByUId => 'GROUP BY u.id\n';

  @override
  String get groupChannelOrRoom => 'Csoport, csatorna vagy szoba';

  @override
  String get groupType => 'Csoport típusa';

  @override
  String get groupsAndChannels => 'Csoportok és csatornák';

  @override
  String groupsArg1(Object? arg1) {
    return 'Csoportok: $arg1';
  }

  @override
  String groupsArg1HasNotSeenYet(Object? arg1) {
    return 'A $arg1 még nem látott csoportjai ezt követik.';
  }

  @override
  String get handsFreeTalkFreelyInterruptAnytime =>
      'Kihangosított (szabadon beszélhet, bármikor megszakíthatja)';

  @override
  String get headerName => 'Fejléc neve';

  @override
  String get headlinesOnTheTopicsYouCare =>
      'Hírek az Önt érdeklő témákról, jelzésre szűrve.';

  @override
  String get health => 'Egészség';

  @override
  String get healthChecks => 'Egészségügyi vizsgálatok';

  @override
  String get healthConnect => 'egészségügyi kapcsolat';

  @override
  String get healthConnectIsNotAvailableOn =>
      'A Health Connect nem érhető el ezen az eszközön.';

  @override
  String get healthConnectSyncStatusAndStored =>
      'A Health Connect szinkronizálási állapota és a tárolt háttérmérők.';

  @override
  String get healthStatusIsUnavailable => 'Az egészségi állapot nem elérhető.';

  @override
  String get healthSyncIsAvailableOnAndroid =>
      'Az Egészségügyi szinkronizálás csak Androidon érhető el.';

  @override
  String heartArg1Records(Object? arg1) {
    return 'Szív $arg1 rekordok';
  }

  @override
  String get heldBack => 'Visszatartott';

  @override
  String get helper => 'Segítő';

  @override
  String helperArg1(Object? arg1) {
    return 'Segítő: $arg1';
  }

  @override
  String hereRevokeAdminWithNeoagentAdmin(Object? arg1) {
    return 'itt. Az admin visszavonása először a `neoagent admin revoke $arg1\' paranccsal.';
  }

  @override
  String get higherValuesMakeNeoagentMoreSelective =>
      'A magasabb értékek szelektívebbé teszik a NeoAgentet a csoportokban.';

  @override
  String get highlyRecommended => 'Erősen ajánlott';

  @override
  String get holdButton131ForTheAssistant =>
      'Tartsa lenyomva a 131-es gombot az asszisztens számára.';

  @override
  String get holdCtrlShiftSpaceToTalk =>
      'Beszélgetéshez tartsa lenyomva a Ctrl+Shift+Szóköz billentyűket';

  @override
  String get holdToTalk => 'Tartsa meg, hogy beszéljen.';

  @override
  String get holdToTalk2 => 'Tartsa meg, hogy beszéljen';

  @override
  String get home => 'Otthon';

  @override
  String get homeAssistantLongLivedAccessToken =>
      'Otthoni asszisztens hosszú életű hozzáférési token szükséges.';

  @override
  String get homeAssistantSetup => 'Otthoni asszisztens beállítása';

  @override
  String get homeAssistantUrl => 'Otthoni asszisztens URL';

  @override
  String get homeAssistantUrlIsRequired =>
      'A Home Assistant URL-címe kötelező.';

  @override
  String get homeserverTokenWithRoomPolling =>
      'Otthoni szerver token szobalekérdezéssel';

  @override
  String get homeserverUrl => 'Otthoni szerver URL-je';

  @override
  String get hostedServiceYourKeysAreEncrypted =>
      'hosztolt szolgáltatás). Kulcsai titkosítottak, és csak az általuk használhatók ';

  @override
  String get hostnameOfTheIrcNetworkFor =>
      'Az IRC hálózat gazdagépneve, például irc.libera.chat';

  @override
  String get hourly => 'Óránként';

  @override
  String get hourlyInboxCheck => 'Óránkénti beérkező levelek ellenőrzése';

  @override
  String get howLongConfirmationLinksStayValid =>
      'Mennyi ideig maradnak érvényesek a megerősítő linkek.';

  @override
  String get howOftenThisAgentLooksFor =>
      'Milyen gyakran keres ez az ügynök új szobaüzeneteket.';

  @override
  String get howOftenThisAgentLooksFor2 =>
      'Milyen gyakran keres ez az ügynök új jelzésüzeneteket.';

  @override
  String get howTeamsWork => 'Hogyan működnek a csapatok';

  @override
  String get howThisServerIsReachedPlus =>
      'Hogyan érhető el ez a szerver, plusz a szerverszintű kapcsolók.';

  @override
  String get httpsSessionCookie => 'https session cookie';

  @override
  String get iCouldNotCompleteThatRequest =>
      'Ezt a kérést most nem tudtam teljesíteni. Kérjük, próbálja újra egy pillanat múlva.';

  @override
  String get icStatusIcAccountEmailIc =>
      '       ic.status, ic.account_email, ic.last_connected_at\n';

  @override
  String get idle => 'Tétlen';

  @override
  String ifArg1AsksForAWebhook(Object? arg1, Object? arg2) {
    return 'Ha a $arg1 webhook URL-t kér, illessze be, hogy az üzenetek elérjék a $arg2-t.';
  }

  @override
  String get ifThatAccountHasAConfirmed =>
      'Ha a fióknak megerősített e-mailje van, a NeoAgent jelszó-visszaállító linket küld.';

  @override
  String get ifTheServiceRequiresAToken =>
      'Ha a szolgáltatás tokent kér a kimenő kérésekhez.';

  @override
  String get ignoreGroups => 'Csoportok figyelmen kívül hagyása';

  @override
  String get ignoreThisChat => 'Hagyja figyelmen kívül ezt a csevegést';

  @override
  String get ignoredChannels => 'Figyelmen kívül hagyott csatornák';

  @override
  String ignoredMalformedDesktopCompanionMessageArg1(Object? arg1) {
    return 'Figyelmen kívül hagyott hibásan formázott asztali kísérőüzenet: $arg1';
  }

  @override
  String impArg1(Object? arg1) {
    return 'Imp $arg1';
  }

  @override
  String get implementThePlanAbove => 'Hajtsa végre a fenti tervet.';

  @override
  String get implementThisPlan => 'Hajtsa végre ezt a tervet';

  @override
  String get implicitTls => 'Implicit TLS';

  @override
  String get import => 'Importálás';

  @override
  String importFailedArg1(Object? arg1) {
    return 'Sikertelen importálás: $arg1';
  }

  @override
  String get importFromComputer => 'Importálás számítógépről';

  @override
  String get importMemoryTransfer => 'Memóriaátvitel importálása?';

  @override
  String get importance => 'Fontosság';

  @override
  String importedArg1Memories(Object? arg1) {
    return 'Importált $arg1 memóriák, ';
  }

  @override
  String inArg1STeam(Object? arg1) {
    return '@$arg1 csapatában';
  }

  @override
  String get inBackground => 'háttérben';

  @override
  String get incomingAndOutgoingChannelMessagesWill =>
      'Itt jelennek meg a bejövő és kimenő csatornaüzenetek.';

  @override
  String get incomingInAppVoiceCallsFrom =>
      'Bejövő, alkalmazáson belüli hanghívások a NeoAgenttől';

  @override
  String get incomingMessages => 'Bejövő üzenetek';

  @override
  String get incomingNeoagentCall => 'Bejövő NeoAgent hívás';

  @override
  String get incomingNeoagentCall2 => 'BEJÖVŐ NEOAGENT HÍVÁS';

  @override
  String get incomingWebhookAndOutgoingCallbackSupport =>
      'Bejövő webhook és kimenő visszahívások támogatása';

  @override
  String get incorporatingSteering => 'Kormányzást tartalmaz';

  @override
  String get input => 'Bemenet';

  @override
  String get inputMode => 'Beviteli mód';

  @override
  String get insertATemplate => 'Szúrjon be egy sablont';

  @override
  String get install => 'Telepítés';

  @override
  String get installASignedSelfContainedRuntime =>
      'Telepítsen aláírt, önálló futtatókörnyezetet. Node.js, npm, Git és terminál parancsok nem szükségesek.';

  @override
  String get installApk => 'Telepítse az APK-t';

  @override
  String get installApkBundle => 'Az APK/Bundle telepítése';

  @override
  String get installApkClickOrDropA =>
      'Az APK telepítése – kattintson vagy dobjon egy .apk fájlt';

  @override
  String get installNeoagent => 'Telepítse a NeoAgentet';

  @override
  String get installNeoagentOnThisComputerWithout =>
      'Telepítse a NeoAgentet erre a számítógépre terminál nélkül, vagy csatlakozzon egy már futóhoz.';

  @override
  String get installTheBackend => 'Telepítse a háttérprogramot';

  @override
  String get installTheCoreWithExtraOptional =>
      'Telepítse a magot extra opcionális beállítással. Az AI-szolgáltató kulcsait utólag adják hozzá, ugyanúgy, mint a Gyorsindításhoz.';

  @override
  String get installTheSecureCoreThenCreate =>
      'Telepítse a biztonságos magot, majd hozza létre fiókját. Ezután adja hozzá az AI-szolgáltató kulcsait.';

  @override
  String installedArg1LastCheckedArg2(Object? arg1, Object? arg2) {
    return 'Telepítve: $arg1 • Utoljára ellenőrizve: $arg2';
  }

  @override
  String get instructions => 'Utasítások';

  @override
  String get integration => 'Integráció';

  @override
  String get integrationConnections => 'Integrációs kapcsolatok';

  @override
  String get integrationSettingsSaved => 'Az integrációs beállítások elmentve.';

  @override
  String get integrations => 'Integrációk';

  @override
  String get integrationsOauthCallbackAndRegisterThat =>
      'integrations/oauth/callback, és regisztrálja ugyanazt ';

  @override
  String get interruptAi => 'Az AI megszakítása';

  @override
  String get invalid2fa => 'érvénytelen 2fa';

  @override
  String get invalidArgumentS => 'Érvénytelen argumentum(ok): ';

  @override
  String get invalidCredentials => 'érvénytelen hitelesítő adatok';

  @override
  String get invalidNeoagentRuntimeManifest =>
      'Érvénytelen NeoAgent futásidejű jegyzék.';

  @override
  String get inviteLink => 'Meghívó link';

  @override
  String get inviteLinkReady => 'Meghívó link készen áll';

  @override
  String get inviteLinks => 'Meghívó linkek';

  @override
  String get iphoneApp => 'iPhone alkalmazás';

  @override
  String get issues => 'Kérdések';

  @override
  String get issuesAppearOnceTheLogLoads =>
      'A problémák a napló betöltésekor jelennek meg.';

  @override
  String get itCanTBeUndone => 'Nem vonható vissza.';

  @override
  String get itMayHaveBeenDeleted => 'Lehet, hogy törölték.';

  @override
  String get javaRuntime => 'java futtatókörnyezet';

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
    return 'Csatlakozott a $arg1-hez';
  }

  @override
  String get joinedInTheLast7Days => 'Az elmúlt 7 napban csatlakozott';

  @override
  String get joiningATeam => 'Csatlakozás egy csapathoz';

  @override
  String get joiningIsOffHere => 'A csatlakozás itt ki van kapcsolva';

  @override
  String get jsonFieldThatContainsTheMessage =>
      'Az üzenet szövegét tartalmazó JSON-mező. Általában szöveges.';

  @override
  String get jsonFieldThatIdentifiesWhoThe =>
      'JSON mező, amely azonosítja, hogy kinek szól az üzenet.';

  @override
  String get jumpToLatest => 'Ugrás a legújabbra';

  @override
  String get justNow => 'csak most';

  @override
  String get keepNeoagentRunning => 'Folytassa a NeoAgent működését?';

  @override
  String get keepRunning => 'Fuss tovább';

  @override
  String get keepTaskRunning => 'Folytassa a feladat futását';

  @override
  String get saveForNextTime => 'Mentés a következő alkalomra';

  @override
  String get resumeTask => 'Feladat folytatása';

  @override
  String get keepTheVaultAvailable => 'Tartsa elérhetővé a trezort';

  @override
  String get keepThisPanelOpenUntilThe =>
      'Tartsa nyitva ezt a panelt, amíg a platform meg nem erősíti a csatlakozást.';

  @override
  String get keepThisSessionSComputerVisible =>
      'Tartsa láthatóan a munkamenet számítógépét';

  @override
  String get keepTrackOfYourAiUsage =>
      'Kövesse nyomon az AI használatát. A korlátokat betartatják a méltányos használat biztosítása érdekében az egész platformon.';

  @override
  String get keepUsingYourAppsNormallyNeoagent =>
      'Folytassa az alkalmazások szokásos használatát. A NeoAgent ugyanazon a képernyőn működik, és mindig megkérdezi, ha új hozzáférésre van szüksége.\n\n';

  @override
  String get keepingThisDeviceConnected => 'Az eszköz csatlakoztatva tartása';

  @override
  String get key => 'Kulcs';

  @override
  String get keyIsRequired => 'Kulcs szükséges.';

  @override
  String get keyValuePairsThatPersistAcross =>
      'Kulcs-érték párok, amelyek a beszélgetések során megmaradnak.';

  @override
  String get knowledgeGraph => 'Tudásgráf';

  @override
  String get knowledgeView => 'Tudás nézet';

  @override
  String get labelOnlyYouSeeIt => 'Címke (csak te látod)';

  @override
  String get labelsOptional => 'Címkék (opcionális)';

  @override
  String get last24Hours => 'Az elmúlt 24 óra';

  @override
  String get last7Days => 'Az elmúlt 7 nap';

  @override
  String last7DaysArg1TokensIn(Object? arg1, Object? arg2) {
    return 'Az elmúlt 7 nap: futnak a $arg1 tokenek a $arg2-ben';
  }

  @override
  String lastArg1(Object? arg1) {
    return 'Utolsó $arg1';
  }

  @override
  String lastArg12(Object? arg1) {
    return 'Utolsó: $arg1';
  }

  @override
  String lastNonEmptySyncArg1(Object? arg1) {
    return 'Utolsó, nem üres szinkronizálás · $arg1';
  }

  @override
  String lastRunArg1(Object? arg1) {
    return 'Utolsó futás: $arg1';
  }

  @override
  String lastSeenArg1(Object? arg1) {
    return 'Utoljára $arg1';
  }

  @override
  String lastSignInArg1(Object? arg1) {
    return 'Utolsó bejelentkezés $arg1';
  }

  @override
  String get lastSyncSummary => 'Utolsó szinkronizálás összefoglalója';

  @override
  String lastUsedArg1(Object? arg1) {
    return 'Utoljára használt: $arg1';
  }

  @override
  String lastWindowEndedArg1(Object? arg1) {
    return 'Az utolsó ablak véget ért: $arg1';
  }

  @override
  String get laterStartSwitchedOffToo => 'későbbi indítás is kikapcsolva.';

  @override
  String latestRunArg1(Object? arg1) {
    return 'Utolsó futam · $arg1';
  }

  @override
  String get launchingDesktopAppsIsNotSupported =>
      'Az asztali alkalmazások elindítása nem támogatott ezen a platformon.';

  @override
  String get learnRoomNorms => 'Tanuld meg a szobanormákat';

  @override
  String get leave => 'Hagyja';

  @override
  String get leaveARedirectUriBlankTo =>
      'Hagyja üresen az átirányítási URI-t a <nyilvános URL>/api/ használatához';

  @override
  String leaveArg1STeam(Object? arg1) {
    return 'Kilép a $arg1 csapatából?';
  }

  @override
  String get leaveAsTheDefaultUnlessYou =>
      'Hagyja alapértelmezettként, hacsak nem szabta testre a BlueBubbles-t.';

  @override
  String get leaveTheTokenEmptyToKeep =>
      'Hagyja üresen a tokent, hogy az aktuálisan tárolt token megmaradjon.';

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
    return 'Hagyja, hogy $arg1 irányítson engem';
  }

  @override
  String letEveryoneInThisGroupTalk(Object? arg1) {
    return 'Hagyja, hogy ebben a csoportban mindenki beszéljen a $arg1-vel.';
  }

  @override
  String get letItWorkWhileYouDon => 'Hagyja, hogy\nműködjön, amíg nem.';

  @override
  String get letNeoagentClickTypeAndMove =>
      'Hagyja, hogy a NeoAgent kattintson, gépeljen és mozogjon az alkalmazások között.';

  @override
  String get letNeoagentUnderstandWhatIsVisible =>
      'Hagyja, hogy a NeoAgent megértse, mi látható a képernyőn.';

  @override
  String get letSomeoneYouWorkWithDecide =>
      'Hagyja, hogy valaki, akivel dolgozik, döntse el, milyen eszközöket használhat az ügynöke ';

  @override
  String letThisPersonSendArg1A(Object? arg1) {
    return 'Hagyja, hogy ez a személy egy-egy üzenetet küldjön a $arg1 számára.';
  }

  @override
  String letThisPersonTalkToArg1(Object? arg1) {
    return 'Engedje meg, hogy ez a személy itt beszéljen $arg1-vel, de ne privát chaten vagy más csoportokban.';
  }

  @override
  String letThisPersonTalkToArg12(Object? arg1) {
    return 'Engedje meg, hogy ez a személy beszéljen $arg1-vel privát csevegésben és bármely általa megosztott csoportban.';
  }

  @override
  String levelArg1Arg2Arg3(Object? arg1, Object? arg2, Object? arg3) {
    return '$arg1/$arg2$arg3 szint';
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
  String get linkCopied => 'Link másolva';

  @override
  String get linkExpiresAfter => 'A link ezután lejár';

  @override
  String get linkLifetimeHours => 'Link élettartama (óra)';

  @override
  String get linkLifetimeMustBeFrom1 =>
      'A link élettartamának 1 és 8760 óra között kell lennie.';

  @override
  String linkValidUntilArg1(Object? arg1) {
    return 'A link $arg1-ig érvényes.';
  }

  @override
  String get linkedSignInProviders => 'Kapcsolt bejelentkezési szolgáltatók';

  @override
  String get linuxApp => 'Linux alkalmazás';

  @override
  String listedArg1(Object? arg1) {
    return 'Felsorolt $arg1/';
  }

  @override
  String get listening => 'Hallgatás';

  @override
  String get liveExecutionHistoryToolStepsAnd =>
      'Élő végrehajtási előzmények, eszközlépések és válaszok.';

  @override
  String get liveModel => 'Élő modell';

  @override
  String get liveModelProvider => 'Élő modell szolgáltató';

  @override
  String get liveRun => 'Élő futás';

  @override
  String get liveVoice => 'Élő hang';

  @override
  String get liveVoiceConnectionIsNotAvailable =>
      'Élő hangkapcsolat nem érhető el.';

  @override
  String get liveVoiceConnectionWasClosed => 'Az élő hangkapcsolat megszakadt.';

  @override
  String get liveVoiceDefaults => 'Élő hang alapértelmezett beállításai';

  @override
  String get liveVoiceFailed => 'Az élő hang nem sikerült.';

  @override
  String get llmMemoryExportResponse => 'LLM memória export válasz';

  @override
  String get loadFailed => 'a betöltés nem sikerült';

  @override
  String get loadingExecutionDetails =>
      'A végrehajtás részleteinek betöltése...';

  @override
  String get loadingNeoagent => 'NeoAgent betöltése';

  @override
  String get loadingRunFlow => 'Futási folyamat betöltése…';

  @override
  String get localAndPrivateNetworkUrlsAre =>
      'A helyi és magánhálózati URL-címek akkor támogatottak, ha a NeoAgent szerver el tudja őket érni. A hangot soha nem teszi ki a NeoAgent.';

  @override
  String get localApp => 'helyi alkalmazás';

  @override
  String get localBackendInstallationIsNotAvailable =>
      'Helyi háttértelepítés nem érhető el ezen a platformon.';

  @override
  String get localBaseImagePath => 'Helyi alapkép elérési útja';

  @override
  String get localComputerControlIsAvailableIn =>
      'A helyi számítógépvezérlés a NeoAgent asztali alkalmazásban érhető el macOS, Windows és Linux rendszeren.';

  @override
  String get localComputerControlIsNotAvailable =>
      'Helyi számítógépes vezérlés itt nem érhető el.';

  @override
  String get localModelsUrl => 'helyi modellek URL-je';

  @override
  String get localNeoagentDiscoveryIsTemporarilyUnavailable =>
      'A helyi NeoAgent felfedezés átmenetileg nem érhető el.';

  @override
  String get localPreferencesForTheNeoagentApplication =>
      'A NeoAgent alkalmazás helyi beállításai. A számítógépes vezérlés mindig az egyesített felhőszámítógépen keresztül fut.';

  @override
  String get localSetup => 'HELYI BEÁLLÍTÁS';

  @override
  String get locationCityOrPlace => 'Helyszín (város vagy hely)';

  @override
  String get locationIsRequiredForWeatherEvent =>
      'Az időjárási események indításához hely szükséges';

  @override
  String locationserviceInitializationFailedArg1(Object? arg1) {
    return 'A LocationService inicializálása nem sikerült: $arg1';
  }

  @override
  String get logCopied => 'Napló másolva';

  @override
  String get loginPassword => 'Bejelentkezési jelszó';

  @override
  String get logout => 'Kijelentkezés';

  @override
  String get logs => 'Naplók';

  @override
  String get logsCopied => 'A naplók másolva.';

  @override
  String get logsOnThisComputer => 'Naplózás ezen a számítógépen';

  @override
  String get longLivedAccessToken => 'Hosszú életű hozzáférési token';

  @override
  String get longTermRecallStructuredFactsAnd =>
      'Hosszú távú visszaemlékezés, strukturált tények és tudásgrafikon.';

  @override
  String get lookedAtTheScreen => 'A képernyőre nézett';

  @override
  String get lookingOnThisComputerAndYour =>
      'Ezt a számítógépet és a helyi hálózatot nézi…';

  @override
  String get looksAheadAtTomorrowSMeetings =>
      'Előre tekint a holnapi találkozókra, így semmi sem lep meg.';

  @override
  String get loopExecution => 'Hurokvégrehajtás';

  @override
  String get loopPaused => 'A hurok szünetel';

  @override
  String get macOsX => 'mac os x';

  @override
  String get macosAccessibilityIsNotGrantedTo =>
      'A macOS kisegítő lehetősége nem biztosított a NeoAgent számára. Engedélyezze a Rendszerbeállítások › Adatvédelem és biztonság › Kisegítő lehetőségek menüpontban.';

  @override
  String get macosApp => 'macOS alkalmazás';

  @override
  String get macosScreenRecordingIsNotGranted =>
      'A macOS Screen Recording nem engedélyezett a NeoAgent számára. Engedélyezze a Rendszerbeállítások › Adatvédelem és biztonság › Képernyőrögzítés menüpontban, majd nyissa meg újra a NeoAgentet.';

  @override
  String get mailServersThatNeedAPassword =>
      'Azok a levelezőszerverek, amelyeknek jelszóra van szükségük, megtagadják a küldést, amíg újat nem küldenek ';

  @override
  String get main => 'Fő';

  @override
  String get makeDefault => 'Legyen alapértelmezett';

  @override
  String get manage => 'Kezelése';

  @override
  String get manageYourAccountEmailTwoFactor =>
      'Kezelje fiókja e-mailjeit, kétfaktoros hitelesítését és aktív munkameneteit.';

  @override
  String get managedBy => 'által kezelt';

  @override
  String get managerUsernameAsManagedBy =>
      '       manager.username AS managed_by,\n';

  @override
  String get managersCanHaveManagersOfTheir =>
      'A vezetőknek lehetnek saját vezetőik (legfeljebb négy szint). A ';

  @override
  String get managing => 'Irányítás';

  @override
  String get manualDestination => 'Kézi célállomás';

  @override
  String get manualTrigger => 'Kézi trigger';

  @override
  String get masterPassword => 'Mester jelszó';

  @override
  String get matchThisDevice => 'Párosítsa ezt az eszközt';

  @override
  String get matchedAgainstTitleAndBody => 'Megfelel a címnek és a törzsnek';

  @override
  String get matchesTheOldNeoagentMcpFlow =>
      'Megfelel a régi NeoAgent MCP-folyamatnak: URL és hitelesítési metódus.';

  @override
  String get mcp => 'MCP';

  @override
  String get mcpServer => 'MCP szerver';

  @override
  String get mcpServer2 => 'MCP szerver';

  @override
  String get mcpServerUrl => 'MCP szerver URL';

  @override
  String get mcpServers => 'MCP szerverek';

  @override
  String get meantForSomeoneElse => 'Valaki másnak szánta';

  @override
  String measuredModelCostArg1(Object? arg1) {
    return 'Mért modell költség: $arg1';
  }

  @override
  String get memories => 'Emlékek';

  @override
  String get memory => 'Memória';

  @override
  String memoryArg1(Object? arg1) {
    return 'Memória: $arg1';
  }

  @override
  String get memoryInjected => 'Memória beadva';

  @override
  String get mentionOrReplyOnly => 'Csak említse meg vagy válaszoljon';

  @override
  String get mergedServerAndFlutterRuntimeLogs =>
      'Egyesített szerver és Flutter futásidejű naplók ehhez az alkalmazás-munkamenethez.';

  @override
  String get messageBodyTemplateJson => 'Üzenettörzs sablon (JSON)';

  @override
  String get messageNeedsAccess => 'Az üzenethez hozzáférés szükséges';

  @override
  String get messageTextField => 'Üzenet szövegmezője';

  @override
  String get messaging => 'Üzenetküldés';

  @override
  String get messagingApiPushAndWebhookEvents =>
      'Messaging API push és webhook események';

  @override
  String get messagingConnectionNeedsAttention =>
      'Az üzenetküldő kapcsolat figyelmet igényel';

  @override
  String get messagingConnections => 'Üzenetküldési kapcsolatok';

  @override
  String get messagingDelivery => 'Üzenetküldés';

  @override
  String get messagingErrorPleaseTryAgain =>
      'Üzenetküldési hiba. Kérjük, próbálja újra.';

  @override
  String get microphoneCaptureStoppedUnexpectedlyTryAgain =>
      'A mikrofonrögzítés váratlanul leállt. Próbáld újra.';

  @override
  String microphoneErrorArg1(Object? arg1) {
    return 'Mikrofon hiba: $arg1';
  }

  @override
  String get microphoneMutedTapToUnmute =>
      'Mikrofon elnémítva. Koppintson a némítás feloldásához.';

  @override
  String get microphonePermissionIsRequiredForLive =>
      'Az élő hanghoz mikrofonengedély szükséges.';

  @override
  String get microsoft365 => 'Microsoft 365';

  @override
  String get microsoftTeams => 'Microsoft Teams';

  @override
  String minimumContributionValueArg1(Object? arg1) {
    return 'Minimális hozzájárulási érték: $arg1';
  }

  @override
  String mobileSetupFailedArg1(Object? arg1) {
    return 'A mobil beállítás nem sikerült.\n\n$arg1';
  }

  @override
  String mobileSetupFailedBecauseJavaIs(Object? arg1) {
    return 'A mobil beállítás nem sikerült, mert a Java nem érhető el a NeoAgentet futtató gépen.\n\n$arg1';
  }

  @override
  String get mobileSetupFailedBecauseJavaIs2 =>
      'A mobil beállítás nem sikerült, mert a Java nem érhető el a NeoAgentet futtató gépen. Telepítsen egy JDK-t, és próbálja újra.';

  @override
  String get mobileSetupFailedCheckThatAndroid =>
      'A mobil beállítás nem sikerült. Ellenőrizze, hogy az Android-eszközök megfelelően vannak-e telepítve, és próbálja újra.';

  @override
  String modeArg1(Object? arg1) {
    return 'mód: $arg1';
  }

  @override
  String get modeLocksWhileARunIs => 'Az üzemmód zárolódik, ha a futás aktív.';

  @override
  String get model => 'Modell';

  @override
  String modelArg1(Object? arg1) {
    return 'Típus: $arg1';
  }

  @override
  String get modelAvailability => 'A modell elérhetősége';

  @override
  String get autoEnableNewModels => 'Új modellek automatikus engedélyezése';

  @override
  String get autoEnableNewModelsHint =>
      'Kikapcsolva a szolgáltató által később hozzáadott modellek letiltva maradnak, amíg engedélyezed őket.';

  @override
  String get modelAvailabilitySaved => 'A modell elérhetősége mentve.';

  @override
  String get modelForThisSession => 'Modell ehhez a munkamenethez';

  @override
  String get modelOverride => 'Modell felülbírálása';

  @override
  String get modelPending => 'Modell függőben';

  @override
  String get modelTurn => 'Modellforduló';

  @override
  String get modelTurnCompleted => 'A modellfordulat elkészült';

  @override
  String get modelTurnStarted => 'Elindult a modellfordulat';

  @override
  String get modelVisibilityHideShowList =>
      'modell láthatósága elrejteni a listát';

  @override
  String get models => 'Modellek';

  @override
  String get modelsBehaviorVoiceAndWorkspace =>
      'Modellek, viselkedés, hang és munkaterület';

  @override
  String get modelsBrowserVoiceDiagnostics =>
      'Modellek, böngésző, hang, diagnosztika...';

  @override
  String get modelsRouting => 'Modellek és útválasztás';

  @override
  String get monthly => 'Havonta';

  @override
  String get moreActions => 'További műveletek';

  @override
  String get morningBriefing => 'Reggeli eligazítás';

  @override
  String get mostUsedAgents => 'Leggyakrabban használt szerek';

  @override
  String mostUsedModelsInTheLast(Object? arg1) {
    return 'Leggyakrabban használt modellek a legutóbbi $arg1-ben.';
  }

  @override
  String get mouseKeyboard => 'Egér és billentyűzet';

  @override
  String get mousemoveIsNotSupportedOnThis =>
      'A mouseMove nem támogatott ezen a platformon.';

  @override
  String get mustBeReachableOnThePublic =>
      'Elérhetőnek kell lennie a nyilvános interneten -- helyi és ';

  @override
  String get n24Hours => '24 óra';

  @override
  String get n2faOrRecoveryCode => '2FA vagy helyreállítási kód';

  @override
  String get n2faRequiresSessionSecretToBe =>
      'A 2FA megköveteli, hogy a SESSION_SECRET konfigurálva legyen ezen a NeoAgent-telepítésen.';

  @override
  String get n30Days => '30 nap';

  @override
  String get n365Days => '365 nap';

  @override
  String get n4HourLimitTokens => '4 órás limit (token)';

  @override
  String get n4HourUsage => '4 órás használat';

  @override
  String n4hLimitArg1(Object? arg1) {
    return '4 órás határ $arg1';
  }

  @override
  String get n7DayUsage => '7 napos használat';

  @override
  String get n7Days => '7 nap';

  @override
  String get n90Days => '90 nap';

  @override
  String get name => 'Név';

  @override
  String get nameNewSkillDescriptionDescribeWhat =>
      '---\nnév: New Skill\nleírás: Ismertesse, mit csinál ez a készség\n---\nÍrja ide ehhez a készséghez az utasításokat.\n';

  @override
  String get nameOfWhoeverMadeIt => 'annak a neve, aki készítette.';

  @override
  String get nameOptional => 'Név (nem kötelező)';

  @override
  String get nativeAndWebhookChannels => 'Natív és webhook csatornák';

  @override
  String get naturalBubbles => 'Természetes buborékok';

  @override
  String get nearbyNeoagentServers => 'NeoAgent szerverek a közelben';

  @override
  String get needANewAccountRegister => 'Új fiókra van szüksége? Regisztráció';

  @override
  String get needAnIdea => 'Kell egy ötlet?';

  @override
  String needToReplyArg1ToSpeak(Object? arg1) {
    return 'Válasz kell · $arg1% beszélni';
  }

  @override
  String get needsAttention => 'Figyelmet igényel';

  @override
  String get needsInput => 'Bemenet szükséges';

  @override
  String get neoagentApp => 'NeoAgent alkalmazás';

  @override
  String neoagentArg1(Object? arg1) {
    return 'NeoAgent, $arg1';
  }

  @override
  String get neoagentAssistant => 'NeoAgent asszisztens';

  @override
  String get neoagentCouldNotCheckTheAvailable =>
      'A NeoAgent nem tudta ellenőrizni az elérhető háttér-futási környezetet.';

  @override
  String get neoagentCouldNotFinishTheLocal =>
      'A NeoAgent nem tudta befejezni a helyi beállítást.';

  @override
  String neoagentCouldNotFinishTheLocal2(Object? arg1) {
    return 'A NeoAgent nem tudta befejezni a helyi beállítást. $arg1';
  }

  @override
  String get neoagentDebugInfo => 'NeoAgent hibakeresési információ';

  @override
  String get neoagentDesktopInstaller => 'NeoAgent Desktop Installer';

  @override
  String get neoagentIsInstalledAndRunning =>
      'A NeoAgent telepítve van és fut.';

  @override
  String get neoagentIsNotInstalledOnThis =>
      'A NeoAgent nincs telepítve erre a számítógépre.';

  @override
  String get neoagentIsReady => 'A NeoAgent készen áll';

  @override
  String get neoagentIsStillWorkingOnA =>
      'A NeoAgent még mindig dolgozik egy feladaton. Fejezze be a hívást, és csevegésben kapja meg az eredményt, vagy törölje a feladatot is.';

  @override
  String get neoagentIsTurningYourDemonstrationInto =>
      'A NeoAgent a bemutatót adaptálható munkafolyamattá alakítja.';

  @override
  String get neoagentIsWaitingWhileYouUse =>
      'A NeoAgent vár, amíg Ön az asztalt használja.';

  @override
  String get neoagentIsWorking => 'A NeoAgent működik';

  @override
  String get neoagentLinuxComputer => 'NeoAgent Linux számítógép';

  @override
  String get neoagentNeedsADecision => 'A NEOAGENTnek DÖNTÉSRE KELL';

  @override
  String get neoagentNoReplyExampleCom => 'NeoAgent <no-reply@example.com>';

  @override
  String get neoagentRuntimeDownloadsRequireASecure =>
      'A NeoAgent futásidejű letöltéseihez biztonságos cím szükséges.';

  @override
  String get neoagentServerAddress => 'NeoAgent szerver címe';

  @override
  String get neoagentServiceEmailIsNotReady =>
      'A NeoAgent szolgáltatási e-mail nincs készen. Kérje meg a szerver üzemeltetőjét, hogy ellenőrizze az e-mail környezet beállításait.';

  @override
  String get neoagentSetupCouldNotFinish =>
      'A NeoAgent beállítását nem sikerült befejezni.';

  @override
  String get neoagentUser => 'NeoAgent felhasználó';

  @override
  String get neoagentUsesThisComputerAutomaticallyAnd =>
      'A NeoAgent automatikusan használja ezt a számítógépet, és rákérdez, mielőtt a képernyőt, egeret, billentyűzetet, fájlokat vagy parancssort használná.';

  @override
  String get neoagentUsesYourApproximateBackgroundLocation =>
      'A NeoAgent az Ön hozzávetőleges háttérbeli helyét használja a geokerítés-emlékeztetők aktiválásához (pl. „Emlékeztessen tejet vásárolni, amikor elmegyek a szupermarket mellett”).\n\n';

  @override
  String get neoagentWorkspace => 'NeoAgent munkaterület';

  @override
  String neodiagArg1Arg2(Object? arg1, Object? arg2) {
    return '[NeoDiag][$arg1] $arg2';
  }

  @override
  String neodiagArg1StackArg2(Object? arg1, Object? arg2) {
    return '[NeoDiag][$arg1][stack] $arg2';
  }

  @override
  String get neorecallBackendUrl => 'NeoRecall háttér-URL';

  @override
  String get neorecallBackendUrlIsRequired =>
      'A NeoRecall háttér-URL megadása kötelező.';

  @override
  String get neorecallSetup => 'NeoRecall beállítás';

  @override
  String get networkRequestFailed => 'hálózati kérés sikertelen';

  @override
  String get networkWriteRequests => 'Hálózati írási kérések';

  @override
  String get neverCountsAgainstTheSharedUsage =>
      'soha nem számít bele a megosztott használati korlátokba.';

  @override
  String get newAccountsConfirmTheirEmailAddress =>
      'Az új fiókok bejelentkezés előtt megerősítik e-mail címüket.';

  @override
  String get newAccountsPerDay => 'Új fiókok naponta';

  @override
  String get newChat => 'Új chat';

  @override
  String newGroupsStayQuietUnlessSomeone(Object? arg1) {
    return 'Az új csoportok mindaddig csendben maradnak, amíg valaki fel nem címkézi a $arg1-t, amíg be nem kapcsolja őket.';
  }

  @override
  String get newLink => 'Új link';

  @override
  String get newPasswordsDoNotMatch => 'Az új jelszavak nem egyeznek.';

  @override
  String get newRecoveryCodes => 'Új helyreállítási kódok';

  @override
  String get newSession => 'Új munkamenet';

  @override
  String get newSessionN => 'Új munkamenet (⌘N)';

  @override
  String get newSessionWithSameSetup =>
      'Új munkamenet ugyanazzal a beállítással';

  @override
  String get newSkill => 'Új készség';

  @override
  String get newSkill2 => 'Új készség';

  @override
  String get newThisWeek => 'Új a héten';

  @override
  String get newsDigest => 'Hírek kivonat';

  @override
  String nextRetryArg1(Object? arg1) {
    return 'Következő újrapróbálkozás: $arg1';
  }

  @override
  String get nextcloudLoginFlow => 'Nextcloud bejelentkezési folyamat';

  @override
  String get nextcloudSetup => 'Nextcloud beállítás';

  @override
  String get nextcloudTalk => 'Nextcloud Talk';

  @override
  String get nextcloudUrl => 'Nextcloud URL';

  @override
  String get nextcloudUrlIsRequired => 'A Nextcloud URL megadása kötelező.';

  @override
  String get nickname => 'Becenév';

  @override
  String get noAccountsConnectedYet => 'Még nincsenek összekapcsolt fiókok.';

  @override
  String get noAccountsFound => 'Nem található fiók.';

  @override
  String get noActiveSessionsFound => 'Nem található aktív munkamenet.';

  @override
  String get noAgentsYet => 'Még nincsenek ügynökök';

  @override
  String get noAiProviderIsConfiguredSo =>
      'Nincs MI-szolgáltató konfigurálva, ezért csevegés és üzenetküldés ';

  @override
  String get noArguments => '(nincs érv)';

  @override
  String get noAuth => 'Nincs hitelesítés';

  @override
  String get noBindingsYet => 'Még nincsenek kötések.';

  @override
  String get noChangesYet => 'Még nincs változás';

  @override
  String get noChannelsFound => 'Nem található csatorna';

  @override
  String get noCloudComputerSlotIsFree =>
      'Jelenleg egyetlen felhő-számítógép-hely sem ingyenes. Próbálja újra egy pillanat múlva.';

  @override
  String get noCoreMemoryEntriesYet =>
      'Még nincsenek alapvető memóriabejegyzések.';

  @override
  String get noDescription => 'Nincs leírás';

  @override
  String get noDesktopDisplaysAreCurrentlyAvailable =>
      'Jelenleg nem állnak rendelkezésre asztali kijelzők.';

  @override
  String get noDetailAvailable => 'Nincs elérhető részlet';

  @override
  String get noDetailedSyncSummaryYet =>
      'Még nincs részletes szinkronizálási összefoglaló.';

  @override
  String get noDetailsCaptured => 'Nem rögzítettek részleteket.';

  @override
  String get noEmailLinked => 'Nincs linkelt e-mail';

  @override
  String get noExternalSignInProvidersLinked =>
      'Nincsenek összekapcsolva külső bejelentkezési szolgáltatók.';

  @override
  String get noGroupMessagesYet => 'Még nincsenek csoportos üzenetek';

  @override
  String get noGroupSpecificPeopleAddedYet =>
      'Még nincsenek csoportspecifikus személyek hozzáadva.';

  @override
  String get noGroupsAddedYet => 'Még nincsenek csoportok hozzáadva.';

  @override
  String noGroupsFoundYetAfterArg1(Object? arg1) {
    return 'Még nem található csoport. Miután a $arg1 csoportos üzenetet lát, használja a Legutóbbi csevegések keresése lehetőséget, és ezek itt fognak megjelenni.';
  }

  @override
  String noGroupsFoundYetAfterArg12(Object? arg1) {
    return 'Még nem található csoport. Miután a $arg1 csoportüzenetet lát, használja a Legutóbbi csevegések keresése lehetőséget.';
  }

  @override
  String get noHealthDataPayloadReturned =>
      'Nincs visszaküldve az egészségügyi adatok hasznos tartalma.';

  @override
  String get noHealthSamplesStoredYet =>
      'Még nem tároltak egészségügyi mintákat.';

  @override
  String get noHttpClientImplementationForThis =>
      'Nincs HTTP-kliens megvalósítás ezen a platformon.';

  @override
  String get noInputOrOutputWasRecorded =>
      'Ehhez a lépéshez nem volt rögzítve bemenet vagy kimenet.';

  @override
  String get noIntegrationsMatchThisSearch =>
      'Egyetlen integráció sem felel meg ennek a keresésnek.';

  @override
  String get noLimit => 'Nincs korlátozás';

  @override
  String get noLocalPasswordIsSetYet =>
      'Még nincs beállítva helyi jelszó. Hozzon létre egyet a felhasználónév/jelszó bejelentkezés engedélyezéséhez.';

  @override
  String get noLogEntries => 'Nincsenek naplóbejegyzések.';

  @override
  String get noMatchingSettings => 'Nincsenek megfelelő beállítások';

  @override
  String get noMcpServersMatchThisSearch =>
      'Egyetlen MCP-kiszolgáló sem felel meg ennek a keresésnek.';

  @override
  String get noMemoryEntriesFound => 'Nem találhatók memóriabejegyzések.';

  @override
  String get noMemorySync => 'Nincs memória szinkronizálás';

  @override
  String get importPastEmailsIntoMemoryHint =>
      'Egyszer végigolvassa az elmúlt 12 hónap fontos és elküldött leveleit, hogy az ügynök ismerje a kapcsolataidat és projektjeidet.';

  @override
  String get emailMemory => 'E-mail-memória';

  @override
  String get importNow => 'Importálás most';

  @override
  String get importOnConnect =>
      'Korábbi levelek importálása fiók csatlakoztatásakor';

  @override
  String get sweepStarting => 'Előkészítés…';

  @override
  String sweepReadingProgress(int done, int total) {
    return 'E-mailek olvasása · $done/$total';
  }

  @override
  String sweepReadingFound(int count) {
    return 'E-mailek olvasása · $count találat';
  }

  @override
  String sweepLearningProgress(int done, int total) {
    return 'Tanulás az e-mailekből · $done/$total';
  }

  @override
  String sweepLastImport(int emails, int memories) {
    return 'Legutóbbi importálás: $emails e-mail · $memories új emlék';
  }

  @override
  String get sweepNothingNew => 'Nincs új importálandó e-mail';

  @override
  String sweepFailed(String error) {
    return 'Az importálás sikertelen: $error';
  }

  @override
  String noModelMatchesArg1(Object? arg1) {
    return 'Egyik modell sem felel meg a \"$arg1\" kifejezésnek.';
  }

  @override
  String get noModelRequestWasRecordedFor =>
      'Ehhez a futtatáshoz nem rögzítettek modellkérést.';

  @override
  String get noModelsDiscoveredYet => 'Még nem fedeztek fel modelleket';

  @override
  String get noModelsSelected => 'Nincsenek kiválasztott modellek';

  @override
  String get noModelsYet => 'Még nincsenek modellek';

  @override
  String get noNeoagentAccountIsLinkedTo =>
      'ehhez a szolgáltatóhoz nincs neoagent fiók társítva';

  @override
  String get noNeoagentBackendRuntimeIsAvailable =>
      'Ehhez a számítógéphez nem érhető el NeoAgent háttér-futási környezet.';

  @override
  String get noNetworkConnection => 'Nincs hálózati kapcsolat';

  @override
  String get noNetworkConnectionConnectToKeep =>
      'Nincs hálózati kapcsolat. Csatlakozzon a NeoAgent használatának folytatásához.';

  @override
  String get noNetworkConnectionReconnectToCheck =>
      'Nincs hálózati kapcsolat. Csatlakozzon újra a frissítések kereséséhez.';

  @override
  String get noOne => 'Senki';

  @override
  String get noOneAddedYet => 'Még senki sem adta hozzá.';

  @override
  String get noOneCanMessage => 'Senki nem tud üzenetet küldeni';

  @override
  String get noOtherNeoagentServerWasFound =>
      'Nem található más NeoAgent szerver. Újra kereshet, vagy manuálisan is megadhat egy címet.';

  @override
  String get noPeopleAddedYet => 'Még nincsenek hozzáadva emberek.';

  @override
  String get noPlatformsMatch => 'Egyetlen platform sem egyezik';

  @override
  String get noProvidersAreAvailableToConfigure =>
      'Még nincs konfigurálható szolgáltató.';

  @override
  String get noRecentChannelActivity =>
      'Nincs közelmúltbeli csatornatevékenység';

  @override
  String noResultsForArg1(Object? arg1) {
    return 'Nincs találat a \"$arg1\" kifejezésre';
  }

  @override
  String get noRunsInThisRange => 'Nincs futás ebben a tartományban.';

  @override
  String get noRunsMatchTheseFilters =>
      'Egyetlen futtatás sem felel meg ezeknek a szűrőknek';

  @override
  String get noRunsYet => 'Még nincs futam';

  @override
  String get noRunsYet2 => 'Még nincs futam.';

  @override
  String get noSecurityKeyWasProvided => 'Nem adtak meg biztonsági kulcsot.';

  @override
  String get noServerUrlSet => 'Nincs beállítva a szerver URL-je';

  @override
  String get noSessionMatchesThatSearch =>
      'Egyetlen munkamenet sem felel meg a keresésnek.';

  @override
  String get noSessionsYet => 'Még nincsenek ülések';

  @override
  String get noSkillsMatchTheseFilters =>
      'Egyetlen képesség sem felel meg ezeknek a szűrőknek.';

  @override
  String get noStepsWereRecordedForThis =>
      'Ehhez a futtatáshoz nem rögzítettek lépéseket.';

  @override
  String get noSummaryAvailable => 'Nem áll rendelkezésre összefoglaló.';

  @override
  String noToolMatchesArg1(Object? arg1) {
    return 'Egyetlen szerszám sem felel meg a \"$arg1\"-nek.';
  }

  @override
  String get noUsageYet => 'Még nincs használat.';

  @override
  String get noVerifiedNeoagentBackendRuntimeIs =>
      'Még nem áll rendelkezésre ellenőrzött NeoAgent háttér-futási környezet.';

  @override
  String get nobodyCanUseItAnyMore =>
      'Senki nem tudja többé használni. Emberek, akik már csatlakoztak ';

  @override
  String get none => 'Egyik sem';

  @override
  String get notApprovedYet => 'még nem hagyták jóvá';

  @override
  String get notAuthenticated => 'nincs hitelesítve';

  @override
  String get notCheckedYet => 'Még nincs ellenőrizve';

  @override
  String get notConfigured => 'Nincs konfigurálva';

  @override
  String get notConnected => 'Nincs csatlakoztatva';

  @override
  String get notConnected2 => 'Nincs csatlakoztatva';

  @override
  String get notInstalled => 'Nincs telepítve';

  @override
  String get notNeeded => 'Nem szükséges';

  @override
  String get notNeededEnough => 'Nem kell elég';

  @override
  String get notNow => 'Most nem';

  @override
  String get dontAskAgain => 'Ne kérdezze újra';

  @override
  String get notNow2 => 'Most nem';

  @override
  String get notSet => 'Nincs beállítva';

  @override
  String get notSetUp => 'Nincs beállítva';

  @override
  String get notTheSameAsAdmin => 'Nem ugyanaz, mint az admin';

  @override
  String get nothingFound => 'Nem találtunk semmit';

  @override
  String get nothingHereYet => 'Itt még semmi.';

  @override
  String get nothingMatches => 'Semmi sem egyezik';

  @override
  String get nothingStoredYet => 'Még nincs tárolva semmi.';

  @override
  String get notionSlackFigmaGithubSpotifyTrello =>
      'Notion, Slack, Figma, GitHub, Spotify, Trello';

  @override
  String get nvidiaNim => 'NVIDIA NIM';

  @override
  String get oauthClientId => 'OAuth-ügyfélazonosító';

  @override
  String get oauthClientIdSecretRedirectApi =>
      'oauth ügyfélazonosító titkos átirányítási API-kulcs';

  @override
  String get oauthClientIdSecretRedirectGmail =>
      'oauth ügyfélazonosító titkos átirányítási gmail naptármeghajtó';

  @override
  String get oauthLaunchIsNotSupportedOn =>
      'Az OAuth elindítása nem támogatott ezen a platformon.';

  @override
  String get oauthOutlookTenantClientIdSecret =>
      'oauth outlook bérlői ügyfél-azonosító titkos';

  @override
  String get oauthToken => 'OAuth-token';

  @override
  String get oauthWithPkce => 'OAuth PKCE-vel';

  @override
  String ofArg1(Object? arg1) {
    return 'a $arg1';
  }

  @override
  String get ofItsOwnItIsNever =>
      'saját. Mentés után soha többé nem jelenik meg.';

  @override
  String get off => 'Ki';

  @override
  String get on => 'Be';

  @override
  String get onASignedInAndroidDevice =>
      'Egy bejelentkezett telefonon nyissa meg ezt: Beállítások › Bejelentkezés és biztonság, koppintson a Bejelentkezési QR beolvasása gombra, és hagyja jóvá a bejelentkezést.';

  @override
  String get onByDefaultForNewGroups =>
      'Alapértelmezés szerint be van kapcsolva az új csoportokhoz';

  @override
  String get onDemand => 'Igény szerint';

  @override
  String onForArg1OfArg2Groups(Object? arg1, Object? arg2) {
    return 'Bekapcsolva a $arg2 csoportok $arg1-éhez';
  }

  @override
  String get onTheyCanJoinAgainOnly =>
      'be. Csak új meghívólinkkel csatlakozhatnak újra.';

  @override
  String get onYourOwnTheDefault => 'Önállóan (alapértelmezett)';

  @override
  String get once => 'Egyszer';

  @override
  String get oneIsSavedOtherChangesIn =>
      'az egyik meg van mentve. Az űrlap többi módosítása is mentésre kerül.';

  @override
  String get oneOrMoreAccountsExpiredReconnect =>
      'Egy vagy több fiók lejárt. Csatlakoztassa újra az érintett fiókot az eszköz hozzáférésének visszaállításához.';

  @override
  String get oneRuntimeControlsPersonaGroupTurn =>
      'Egy futási idő vezérli a személyt, a csoportok átvételét, a helyiség memóriáját, a normákat, az elmeelméletet és a kézbesítést.';

  @override
  String get oneTimeRun => 'Egyszeri futás';

  @override
  String get onlyApkOrApksFilesCan =>
      'Csak .apk vagy .apks fájlok telepíthetők.';

  @override
  String get onlyInThisGroup => 'Csak ebben a csoportban';

  @override
  String get onlyNeededIfTheServiceAsks =>
      'Csak akkor szükséges, ha a szolgáltatás extra HTTP-fejléceket kér.';

  @override
  String get onlyNeededIfYouWantTo =>
      'Csak akkor szükséges, ha át akarja alakítani a kimenő rakományt.';

  @override
  String get onlyTheyCanChangeIt => 'Csak ők tudnak változtatni rajta.';

  @override
  String get open => 'Nyissa meg';

  @override
  String get openAccountSettingsOnASigned =>
      'Egy bejelentkezett telefonon nyissa meg ezt: Beállítások › Bejelentkezés és biztonság, koppintson a Bejelentkezési QR beolvasása gombra, olvassa be ezt a kódot, és hagyja jóvá a bejelentkezést.';

  @override
  String get openComputer => 'Nyissa meg a számítógépet';

  @override
  String get openDashboard => 'Nyissa meg az irányítópultot';

  @override
  String get openFolder => 'Mappa megnyitása…';

  @override
  String get openInWorkbench => 'Nyitva a munkapadon';

  @override
  String openNeoagentAndReconnectArg1To(Object? arg1) {
    return 'Nyissa meg a NeoAgentet, és csatlakoztassa újra a $arg1-t az üzenetkezelés visszaállításához.';
  }

  @override
  String get openTimeSettings => 'Nyissa meg az időbeállításokat';

  @override
  String get openToAnyone => 'Nyitott bárki számára';

  @override
  String get openTrello => 'Nyissa meg a Trellót';

  @override
  String get openVoiceAssistant => 'Hangos asszisztens megnyitása';

  @override
  String get openWiFiSettings => 'Nyissa meg a Wi-Fi beállításokat';

  @override
  String get openWithTheDefaultApp =>
      'Nyissa meg az alapértelmezett alkalmazással';

  @override
  String get openaiCodex => 'OpenAI Codex';

  @override
  String get openaiCompatible => 'openai kompatibilis';

  @override
  String get openaiCompatibleEndpointYourOwnServer =>
      'OpenAI-kompatibilis végpont (saját szerver vagy más ';

  @override
  String openedArg1(Object? arg1) {
    return 'Nyitott $arg1';
  }

  @override
  String get openingDesktopUrlsIsNotSupported =>
      'Az asztali URL-ek megnyitása nem támogatott ezen a platformon.';

  @override
  String get openingYourSavedDesktop => 'A mentett asztal megnyitása.';

  @override
  String get openingYourSavedDesktopNormalStarts =>
      'A mentett asztal megnyitása. A normál indítások kevesebb, mint 10 másodpercig tartanak.';

  @override
  String get optionalExtraSecretIfYouProtect =>
      'Opcionális extra titok, ha védi a bejövő webhookot.';

  @override
  String get optionalOverrideIfTheWebhookUrl =>
      'Opcionális felülírás, ha a webhook URL nem elegendő.';

  @override
  String get optionalSecretToVerifyIncomingChat =>
      'Opcionális titok a bejövő csevegési események ellenőrzéséhez.';

  @override
  String get optionalSecretToVerifyIncomingEvents =>
      'Opcionális titok a bejövő események ellenőrzéséhez.';

  @override
  String get optionalSecretToVerifyIncomingImessage =>
      'Opcionális titok a bejövő iMessage események ellenőrzéséhez.';

  @override
  String get optionalSecretToVerifyIncomingLine =>
      'Opcionális titok a bejövő LINE-események ellenőrzéséhez.';

  @override
  String get optionalSecretToVerifyIncomingMattermost =>
      'Opcionális titok a bejövő Mattermost események ellenőrzéséhez.';

  @override
  String get optionalSecretToVerifyIncomingTeams =>
      'Opcionális titok a bejövő Teams-események ellenőrzéséhez.';

  @override
  String get optionalTheAgentAlreadyHasIts =>
      'Választható. Az ügynöknek már megvan a maga személyisége. Bármi, amit hozzáad a tónushoz, a tetejére rétegződik, így soha nem kell meghatároznia.';

  @override
  String get optionalWhenSetItIsUsed =>
      'Választható. Ha be van állítva, a rendszer az URL helyett használja.';

  @override
  String get orAnswerInYourOwnWords => 'Vagy válaszolj a saját szavaiddal';

  @override
  String get orBuildYourOwnTask => 'Vagy hozza létre saját rutinját';

  @override
  String get orContinueWith => 'vagy folytassa ezzel';

  @override
  String get orFiles => 'vagy fájlokat.';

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
  String get originNotAllowed => 'eredete nem megengedett';

  @override
  String get outgoingMessage => 'Kimenő üzenet';

  @override
  String get outgoingWebhookUrl => 'Kimenő webhook URL';

  @override
  String get outlookEmailReceived => 'Outlook e-mail érkezett';

  @override
  String get overwriteBehaviorNotesFromTheImport =>
      'Az importálásból származó viselkedési megjegyzések felülírása.';

  @override
  String get ownModel => 'saját modell';

  @override
  String get packageName => 'Csomag neve';

  @override
  String get pairWithQrCode => 'Párosítás QR-kóddal';

  @override
  String get password => 'Jelszó';

  @override
  String get password2faAndActiveSessions =>
      'Jelszó, 2FA és aktív munkamenetek';

  @override
  String get passwordCreated => 'Jelszó létrehozva.';

  @override
  String get passwordIsTooWeak => 'a jelszó túl gyenge';

  @override
  String get passwordMin8 => 'jelszó min 8';

  @override
  String get passwordOrApiKey => 'Jelszó vagy API kulcs';

  @override
  String passwordStrengthArg1(Object? arg1) {
    return 'Jelszó erőssége: $arg1';
  }

  @override
  String get passwordsDoNotMatch => 'A jelszavak nem egyeznek.';

  @override
  String get pasteAKey => 'Illesszen be egy kulcsot.';

  @override
  String pasteANewKeyToReplace(Object? arg1) {
    return 'Illesszen be egy új kulcsot a $arg1 helyére';
  }

  @override
  String get pasteTheKey => 'Illessze be a kulcsot';

  @override
  String get pasteYourAccountToken => 'Illessze be a fióktokenjét';

  @override
  String pasteYourArg1ApiKeyBelow(Object? arg1) {
    return 'Illessze be a $arg1 API-kulcsot alább. Ez az ';
  }

  @override
  String get pathMustStayInsideNeoagentWorkspace =>
      'Az elérési útnak a NeoAgent munkaterületen belül kell maradnia.';

  @override
  String get pathMustStayInsideTheWorkspace =>
      'Az elérési útnak a munkaterület mappájában kell maradnia.';

  @override
  String get pauseLiveUpdates => 'Az élő frissítések szüneteltetése';

  @override
  String get pauseTaskLoop => 'Rutinhurok szüneteltetése';

  @override
  String get paused => 'Szüneteltetve';

  @override
  String peakArg1(Object? arg1) {
    return 'csúcs $arg1';
  }

  @override
  String get peopleInPrivateChats => 'Személyek privát chatekben';

  @override
  String get perAccountRateLimits => 'Számlánkénti kamatkorlátok';

  @override
  String get perCategoryPermissions => 'Kategóriánkénti engedélyek';

  @override
  String get perToolPermissionPoliciesApprovalGates =>
      'Eszközönkénti engedélyezési szabályzatok, jóváhagyási kapuk és folyamatleválasztás a shell-végrehajtáshoz.';

  @override
  String permissionRequiredArg1(Object? arg1) {
    return 'Engedély szükséges: $arg1';
  }

  @override
  String get permissionsNeeded => 'Engedélyek szükségesek';

  @override
  String get permissionsToolPermissionsNobodyElseCan =>
      'Engedélyek. Senki más nem tud ezen változtatni.';

  @override
  String get personOrChat => 'Személy vagy chat';

  @override
  String get personaBehaviorNotes => 'Személyes viselkedési megjegyzések';

  @override
  String get personalAccessTokenForTheMattermost =>
      'Személyes hozzáférési token a Mattermost bothoz.';

  @override
  String get personalChannelsAndDirectSupportSurfaces =>
      'Személyes csatornák és közvetlen támogatási felületek.';

  @override
  String get personalSelfChat => 'Személyes öncsevegés';

  @override
  String get phoneNumber => 'Telefonszám';

  @override
  String get pickARunFromTheList =>
      'A lépések megtekintéséhez válasszon egy futást a listából.';

  @override
  String get pickARunFromTheList2 =>
      'Válasszon ki egy futást a bal oldali listából, hogy felfedezze annak menetét.';

  @override
  String pickFromRecentArg1ChatsOr(Object? arg1) {
    return 'Válasszon a legutóbbi $arg1 csevegésekből, vagy adjon hozzá egy személyt vagy csoportot saját maga.';
  }

  @override
  String pickHowArg1UsesThisAccount(Object? arg1) {
    return 'Válassza ki, hogyan használja a $arg1 ezt a fiókot.';
  }

  @override
  String get pickOneToFillInThe =>
      'Válasszon egyet a rutin kitöltéséhez. Utána mindent módosíthat.';

  @override
  String get picksUpWhereYouLeftOff => 'Ott folytatja, ahol abbahagyta';

  @override
  String get plan => 'Terv';

  @override
  String get planning => 'Tervezés';

  @override
  String get platform => 'Platform';

  @override
  String platformArg1Arg2(Object? arg1, Object? arg2) {
    return 'Platform $arg1$arg2';
  }

  @override
  String get pleaseChooseASchedule => 'Kérjük, válasszon menetrendet.';

  @override
  String get pleaseEnterAFilename => 'Kérjük, adjon meg egy fájlnevet.';

  @override
  String get pleaseEnterAKey => 'Kérjük, adjon meg egy kulcsot.';

  @override
  String get pleaseEnterAPrompt => 'Kérjük, írjon be egy felszólítást.';

  @override
  String get pleaseEnterATaskName => 'Adja meg a rutin nevét.';

  @override
  String get pleaseEnterTheMemoryContent =>
      'Kérjük, adja meg a memória tartalmát.';

  @override
  String get pleaseEnterWhenTheTaskShould =>
      'Kérjük, adja meg, hogy a rutinnak mikor kell futnia.';

  @override
  String get pleaseSelectAnAccountOrEnter =>
      'Kérjük, válasszon fiókot, vagy adjon meg egy érvényes kapcsolatazonosítót.';

  @override
  String get pointNeoagentAtAnyOpenaiCompatible =>
      'Irányítsa a NeoAgentet bármely OpenAI-kompatibilis csevegés befejezésekor ';

  @override
  String get pointTheCameraAtTheCode =>
      'Irányítsa a kamerát a kijelentkezett eszközön látható kódra. A jóváhagyás ezen a telefonon marad.';

  @override
  String get port => 'Port';

  @override
  String get portNodeEnvPublicUrlTrust =>
      'port node_env nyilvános url megbízható proxy biztonságos cookie-k telepítése';

  @override
  String get premiumAutomationWithScheduleAndIntegration =>
      'Prémium automatizálás ütemezési és integrációs triggerekkel.';

  @override
  String get prepareQrCode => 'Készítsen QR kódot';

  @override
  String get preparingNeoagent => 'A NeoAgent előkészítése…';

  @override
  String get preparingNeoagent2 => 'A NeoAgent előkészítése';

  @override
  String get pressAndHoldForQuickCapture =>
      'Nyomja meg és tartsa lenyomva a gyors rögzítéshez';

  @override
  String get pressKeysIsNotSupportedOn =>
      'gombnyomás nem támogatott ezen a platformon.';

  @override
  String pressedArg1(Object? arg1) {
    return 'Préselt $arg1';
  }

  @override
  String get priceUnknown => 'Ár ismeretlen';

  @override
  String get primaryDisplay => 'Elsődleges kijelző';

  @override
  String get privateChat => 'Privát chat';

  @override
  String get privateChats => 'Privát beszélgetések';

  @override
  String get privateChats2 => 'privát chateket';

  @override
  String privateChatsArg1(Object? arg1) {
    return 'Privát csevegés: $arg1';
  }

  @override
  String privateChatsArg1GroupsArg2(Object? arg1, Object? arg2) {
    return 'Privát chat $arg1 · csoportok $arg2';
  }

  @override
  String get privateChatsOnly => 'Csak privát csevegés';

  @override
  String get privateNetworkAddressesArenTAllowed =>
      'privát hálózati címek nem engedélyezettek.';

  @override
  String get profileEmailAndPersonalData => 'Profil, email és személyes adatok';

  @override
  String get promptBeforeNeoagentStaysResidentIn =>
      'Kérdezzen, mielőtt a NeoAgent a tálcán maradna.';

  @override
  String promptCacheArg1CachedTokens(Object? arg1) {
    return 'Gyorsítótár: $arg1 gyorsítótárban tárolt tokenek ';
  }

  @override
  String get promptCopied => 'Prompt másolva.';

  @override
  String get promptOrSchedule => 'felszólítás vagy ütemezés.';

  @override
  String get promptToPasteIntoAnotherAi =>
      'Kéri, hogy illessze be egy másik AI-ba';

  @override
  String get providerLinkingCouldNotBeStarted =>
      'A szolgáltató összekapcsolása nem indítható el.';

  @override
  String get providerSignInCouldNotBe =>
      'A szolgáltatói bejelentkezést nem sikerült elindítani.';

  @override
  String get providers => 'Szolgáltatók';

  @override
  String get providersEachAccountCanStillPick =>
      'Szolgáltatók; minden fiók továbbra is kiválaszthatja a saját modelljét a Beállításokban. ';

  @override
  String get providersIntegrationsVoiceAndOptionalCapabilities =>
      'A szolgáltatók, az integrációk, a hang és az opcionális képességek a Beállításokban bármikor megadhatók.';

  @override
  String get publicIssueAndPullRequestThreads =>
      'Nyilvános kiadási és lekérési szálak, amelyekre csak jóváhagyott személyek válaszolnak.';

  @override
  String get publicUrl => 'Nyilvános URL';

  @override
  String get publicUrlAndAllowedOrigins =>
      'Nyilvános URL és engedélyezett eredet';

  @override
  String get publicUrlOverride => 'Nyilvános URL felülbírálása';

  @override
  String get pullsTogetherTheDayAhead => 'Összeszedi az előttünk álló napot';

  @override
  String get pushToTalk => 'Push-to-talk';

  @override
  String get qrBasedPhoneLinking => 'QR-alapú telefonösszekapcsolás';

  @override
  String get qrLoginCompletedButNeoagentCould =>
      'A QR-bejelentkezés befejeződött, de a NeoAgent nem tudta megtartani a munkamenetet. Kérjük, próbálja újra.';

  @override
  String get qrLoginCouldNotBeStarted =>
      'A QR-bejelentkezést nem sikerült elindítani.';

  @override
  String get qrLoginRequestHasExpired => 'qr bejelentkezési kérelem lejárt';

  @override
  String get qrLoginRequestWasNotFound =>
      'qr bejelentkezési kérés nem található';

  @override
  String get qrPairing => 'QR-párosítás';

  @override
  String get queriesRunAnythingThatWritesIs =>
      'lekérdezések futnak; bármit, ami ír, elutasítják.';

  @override
  String get queryFilter => 'Lekérdezés / szűrő';

  @override
  String queuedAsSteeringForTheCurrent(Object? arg1) {
    return 'Kormányzóként sorba állítva az aktuális futáshoz: $arg1';
  }

  @override
  String get quickstart => 'Gyorsindítás';

  @override
  String get quit => 'Kilép';

  @override
  String get rErrorRCreatedAt => '       r.error, r.created_at\n';

  @override
  String get rainStartWindAlert => 'eső_indítás, szél_riadó';

  @override
  String get ranAScriptInThePage => 'Futtat egy szkriptet az oldalon';

  @override
  String ranArg1(Object? arg1) {
    return 'Futott $arg1';
  }

  @override
  String get rateLimits => 'Díjkorlátok';

  @override
  String get readAnArtifact => 'Olvass el egy műalkotást';

  @override
  String get readAndEditFilesInsideYour =>
      'Olvasson és szerkesszen fájlokat a NeoAgent Workspace mappában.';

  @override
  String readArg1(Object? arg1) {
    return 'Olvassa el a $arg1-t';
  }

  @override
  String get readError => 'Olvasási hiba';

  @override
  String get readFiles => 'Fájlok olvasása';

  @override
  String get readOnly => 'Csak olvasható';

  @override
  String get readTheFolderAndSummarizeThe =>
      'Olvassa el a mappát, és foglalja össze a veremet, a belépési pontokat és a futtatás módját.';

  @override
  String get readThePage => 'Olvassa el az oldalt';

  @override
  String get readTheUiTree => 'Olvassa el a felhasználói felület fát';

  @override
  String get readWrite => 'Olvasni / Írni';

  @override
  String get readsStepsHeartRateSleepExercise =>
      'Leolvassa a lépéseket, a pulzusszámot, az alvást, az edzést és a súlyt.';

  @override
  String get ready => 'Kész';

  @override
  String get readyForFirstTimeSetup => 'Készen áll az első beállításra';

  @override
  String get readyToConnect => 'Csatlakozásra kész';

  @override
  String get recentChannelActivity => 'Legutóbbi csatornatevékenység';

  @override
  String get recentChats => 'Legutóbbi beszélgetések';

  @override
  String get recentDecisions => 'Legutóbbi döntések';

  @override
  String get recentFailedRuns => 'Legutóbbi sikertelen futtatások';

  @override
  String get recentGroupDecisions => 'Legutóbbi csoportdöntések';

  @override
  String get recentRuns => 'Legutóbbi futások';

  @override
  String recentRunsTakeAboutArg1(Object? arg1) {
    return 'A legutóbbi futások körülbelül $arg1-t vesznek igénybe, ';
  }

  @override
  String get recentServerOutputNewestFirst =>
      'Legutóbbi szerver kimenet, a legújabb az első.';

  @override
  String get recentUsage4Hours => 'Legutóbbi használat (4 óra)';

  @override
  String get recents => 'Legutóbbiak';

  @override
  String get recipientField => 'Címzett mező';

  @override
  String get reconnectOrFinishSetup =>
      'Csatlakoztassa újra vagy fejezze be a beállítást';

  @override
  String get reconnectingThisDevice => 'Az eszköz újracsatlakoztatása…';

  @override
  String get recurring => 'Visszatérő';

  @override
  String get redirectUri => 'Átirányítási URI';

  @override
  String get redoOnboarding => 'Ismételje meg a felvételt';

  @override
  String get refresh => 'Frissítés';

  @override
  String get refreshCode => 'Frissítse a kódot';

  @override
  String get refreshNow => 'Frissítés most';

  @override
  String get refreshTheAndroidScreenToTry =>
      'Az újbóli próbálkozáshoz frissítse az Android képernyőt.';

  @override
  String get refuseToSendUnlessTheConnection =>
      'Ne küldje el, hacsak a kapcsolat nem frissül TLS-re.';

  @override
  String registerArg1ForTheAssistantSummon(Object? arg1) {
    return 'Regisztrálja a $arg1-t az asszisztensi idézési folyamathoz.';
  }

  @override
  String get registrationIsClosed => 'regisztráció lezárult';

  @override
  String get registrationRegisterNewAccountsAllowSignup =>
      'regisztráció regisztráció új fiókok lehetővé teszik a regisztrációt';

  @override
  String get rejectInvalidTlsCertificates =>
      'Érvénytelen TLS-tanúsítványok elutasítása';

  @override
  String get releaseChannel => 'Kiadási csatorna';

  @override
  String get releaseCommitBranchNode => 'commit elágazó csomópont kiadása';

  @override
  String get releaseWhenYouAreDone => 'Engedje el, ha végzett.';

  @override
  String get reloadNow => 'Újratöltés most';

  @override
  String get rememberThisChoice => 'Emlékezzen erre a választásra';

  @override
  String get remove => 'Távolítsa el';

  @override
  String removeArg1AndItsRecordedSteps(Object? arg1) {
    return 'Eltávolítja a „$arg1” fájlt és a rögzített lépéseit a futási előzményekből?';
  }

  @override
  String removeArg1FromCoreMemory(Object? arg1) {
    return 'Távolítsa el a „$arg1” elemet az alapmemóriából.';
  }

  @override
  String removeArg1Key(Object? arg1) {
    return 'Eltávolítja a $arg1 kulcsot?';
  }

  @override
  String get removeEraseGdprUser => 'távolítsa el a gdpr felhasználó törlését';

  @override
  String get removeSmtpPassword => 'Távolítsa el az SMTP jelszót';

  @override
  String get removeTheSmtpPassword => 'Eltávolítja az SMTP jelszót?';

  @override
  String get rename => 'Átnevezés';

  @override
  String get renameSecurityKey => 'Biztonsági kulcs átnevezése';

  @override
  String get renameSession => 'Munkamenet átnevezése';

  @override
  String get repairAndRetry => 'Javítsa meg és próbálja újra';

  @override
  String get repairDesktop => 'Asztali javítás';

  @override
  String get repeat => 'Ismételje meg';

  @override
  String get repliesWhenTagged => 'Válaszol a címkézéskor';

  @override
  String get replyToAddress => 'Válasz-Cím';

  @override
  String replyToArg1(Object? arg1) {
    return 'Válasz erre: $arg1';
  }

  @override
  String get repositoryMustBeInTheFormat =>
      'Az adattárnak tulajdonos/tárhely formátumban kell lennie.';

  @override
  String get reproduceTheBugIDescribeFind =>
      'Reprodukálja az általam leírt hibát, keresse meg a kiváltó okot és javítsa ki egy regressziós teszttel.';

  @override
  String requestFailedWithHttpArg1(Object? arg1) {
    return 'a kérés meghiúsult a http $arg1 használatával';
  }

  @override
  String requestFailedWithHttpArg12(Object? arg1) {
    return 'A kérés meghiúsult a HTTP $arg1 használatával';
  }

  @override
  String get requestPermissions => 'Kérjen engedélyeket';

  @override
  String requestToArg1FailedBeforeThe(Object? arg1) {
    return 'A $arg1-hez intézett kérés sikertelen volt, mielőtt a háttérrendszer válaszolt volna.';
  }

  @override
  String requestedArg1(Object? arg1) {
    return 'Kért $arg1';
  }

  @override
  String get requireStarttls => 'STARTTLS szükséges';

  @override
  String get requiredBehindHttpsOrATls =>
      'HTTPS vagy TLS proxy mögött szükséges. Szerver után érvényes ';

  @override
  String get requiredExampleBerlinDe => 'Kötelező. Példa: Berlin, DE';

  @override
  String get requiredFormatOwnerRepo => 'Kötelező. Formátum: tulajdonos/repo';

  @override
  String get reserveAssistantHotkey => 'Tartalék asszisztens gyorsbillentyű';

  @override
  String get reset => 'Reset';

  @override
  String get resetPassword => 'Jelszó visszaállítása';

  @override
  String get resetView => 'Nézet visszaállítása';

  @override
  String get responsibilities => 'Felelősségek';

  @override
  String get restart => 'Indítsa újra';

  @override
  String get restartToFinishTheUpdate =>
      ' Indítsa újra a frissítés befejezéséhez.';

  @override
  String get restoringThePreviousNeoagentRuntime =>
      'A korábbi NeoAgent futási környezet visszaállítása';

  @override
  String get result => 'Eredmény';

  @override
  String get resultDelivery => 'Eredmény kézbesítés';

  @override
  String get resultOneClickAddsOneYou =>
      'eredményt. Egy kattintás hozzáad egyet; később szerkesztheti.';

  @override
  String get results => 'Eredmények';

  @override
  String get retry => 'Próbálja újra';

  @override
  String reusableUsedArg1(Object? arg1) {
    return 'Újrafelhasználható · használt $arg1×';
  }

  @override
  String get reviewUncommittedChanges =>
      'Tekintse át a nem vállalt módosításokat';

  @override
  String get revoke => 'Visszavonás';

  @override
  String revokeAdminWithNeoagentAdminRevoke(Object? arg1) {
    return 'Az admin visszavonása a `neoagent admin revoke $arg1-vel először';
  }

  @override
  String get revokeThisLink => 'Visszavonja ezt a linket?';

  @override
  String roomBatchWindowArg1Ms(Object? arg1) {
    return 'Szobaablak: $arg1 ms';
  }

  @override
  String get rotateToContinue => 'A folytatáshoz forgassa el';

  @override
  String get roundSumAByteSize1048576 =>
      '       ROUND(SUM(a.byte_size) / 1048576.0, 2) AS mb\n';

  @override
  String get rowsAddALimitOrA =>
      'sorokat. A megtekintéséhez adjon hozzá egy LIMIT vagy szűkebb WHERE záradékot ';

  @override
  String get rule => 'szabály';

  @override
  String get run => 'Futtatás';

  @override
  String get runArbitraryCommandsOnYourMachine =>
      'Futtasson tetszőleges parancsokat a gépen vagy a virtuális gépen.';

  @override
  String get runAt => 'Fuss at';

  @override
  String get runCompleted => 'Futás befejezve';

  @override
  String get runFailed => 'A futás nem sikerült';

  @override
  String get runGitDiffReviewTheUncommitted =>
      'Futtassa a git diff-et, tekintse át a nem véglegesített módosításokat hibák és stílusproblémák keresésére, és foglalja össze, amit talált.';

  @override
  String get runNotFound => 'Futtatás nem található';

  @override
  String get runNow => 'Futtatás most';

  @override
  String get runOnInboundPersonalWhatsappMessages =>
      'Futtassa a bejövő személyes WhatsApp üzeneteket.';

  @override
  String get runQuery => 'Lekérdezés futtatása';

  @override
  String get runShellCommandsOrInstallApps =>
      'Futtasson shell-parancsokat vagy telepítsen alkalmazásokat Android-eszközére.';

  @override
  String get runStarted => 'Elindult a futás';

  @override
  String get runStatus => 'Futtatás állapota';

  @override
  String get runStopped => 'A futás megállt';

  @override
  String get runTerminalCommandsAndOpenApps =>
      'Futtasson terminálparancsokat, és nyissa meg az alkalmazásokat vagy weboldalakat.';

  @override
  String get runThisServerAccountsUpdatesProviders =>
      'Futtassa ezt a szervert: fiókok, frissítések, szolgáltatók, konfiguráció ';

  @override
  String get runWhenAMatchingGmailMessage =>
      'Futtatás, amikor egy megfelelő Gmail-üzenet érkezik.';

  @override
  String get runWhenAMatchingOutlookEmail =>
      'Futtassa, amikor egy megfelelő Outlook e-mail érkezik.';

  @override
  String get runWhenANewIssueMatching =>
      'Futtatás, ha a szűrőknek megfelelő új probléma nyílik meg egy lerakatban.';

  @override
  String get runWhenANewNeorecallMemoryMatches =>
      'Futtassa, amikor a szűrőknek megfelelő új NeoRecall memória jön létre.';

  @override
  String get runWhenANotificationArrivesOn =>
      'Futtassa, amikor értesítés érkezik az eszközére.';

  @override
  String get runWhenASlackMessageMatches =>
      'Futtatás, ha egy Slack-üzenet megfelel a kiválasztott hatókörnek.';

  @override
  String get runWhenATeamsChatMessage =>
      'Futtatás, ha a Teams csevegési üzenete megfelel a kiválasztott hatókörnek.';

  @override
  String get runWhenConfiguredWeatherEventsAre =>
      'Futtatás, ha egy helyre konfigurált időjárási eseményeket jeleznek előre.';

  @override
  String get runWhileAnyModelIsSwitched =>
      'fut. Bármelyik modell ki van kapcsolva, a szolgáltatók által hozzáadott modellek ';

  @override
  String get running => 'Folyamatban';

  @override
  String runningArg1(Object? arg1) {
    return '$arg1 fut';
  }

  @override
  String get runningTask => 'Futó feladat';

  @override
  String get runningTool => 'Futó eszköz';

  @override
  String get runs => 'Futtatások';

  @override
  String get runsEveryDayAtTheSelected =>
      'Minden nap a kiválasztott időpontban fut.';

  @override
  String get runsFourTimesPerHour => 'Óránként négyszer fut.';

  @override
  String get runsMessagesMemoriesIntegrationsFilesAnd =>
      '- futások, üzenetek, memóriák, integrációk, fájlok és ';

  @override
  String get runsMessagesMemoriesIntegrationsFilesAnd2 =>
      'futások, üzenetek, memóriák, integrációk, fájlok és munkamenetek. ';

  @override
  String get runsMondayThroughFriday => 'Hétfőtől péntekig fut.';

  @override
  String get runsOnSelectedWeekdays => 'A kiválasztott hétköznapokon fut.';

  @override
  String get runsOncePerHour => 'Óránként egyszer fut.';

  @override
  String get runsOncePerMonthOnThe =>
      'Havonta egyszer fut a kiválasztott napon.';

  @override
  String get runsOnlyWhenYouPressRun =>
      'Csak akkor fut, ha megnyomja a Futtatás most gombot.';

  @override
  String get runsPerDay => 'Naponta fut';

  @override
  String get runsPerDay30Days => 'Naponta fut (30 nap)';

  @override
  String get runsThatCompleted => 'Lefut, hogy befejeződött';

  @override
  String get runsThisWeek => 'Ezen a héten fut';

  @override
  String get runsToday => 'Ma fut';

  @override
  String get runsToolsMemorySchedulingSkillsAnd =>
      'A futtatások, az eszközök, a memória, az ütemezés, a készségek és az MCP mind elérhetők itt.';

  @override
  String get runsTwicePerHour => 'Óránként kétszer fut.';

  @override
  String runsWillFallBackToThe(Object? arg1) {
    return 'A futtatások a $arg1 megosztott kiszolgálókulcsára esnek vissza, ha az be van állítva. Ezt nem lehet visszavonni.';
  }

  @override
  String runtimeArg1(Object? arg1) {
    return 'Futásidő $arg1';
  }

  @override
  String get runtimeSettingsThisServerStartedWith =>
      'Futásidejű beállítások, amelyekkel ez a szerver indult. Szerkessze őket alá ';

  @override
  String get runtimeSigningPublicKeyMustBe =>
      'A futásidejű aláírás nyilvános kulcsának 32 bájtnak kell lennie.';

  @override
  String get sUserAgentSCreatedAt =>
      '       s.user_agent, s.created_at, s.last_seen_at\n';

  @override
  String get save => 'Mentés';

  @override
  String get saveATrelloApiKeyFor =>
      'Mentse el a Trello API-kulcsot ehhez az ügynökhöz, majd csatlakoztasson biztonságosan egy Trello-fiókot. A fiókjogkivonatot a szerver tárolja, és csak ehhez az ügynökhöz használja.';

  @override
  String get saveAccount => 'Fiók mentése';

  @override
  String get saveChanges => 'Módosítások mentése';

  @override
  String get saveCloudComputerSettings =>
      'Mentse a felhőalapú számítógép beállításait';

  @override
  String get saveConnect => 'Mentés és csatlakozás';

  @override
  String get saveDefaults => 'Alapértelmezések mentése';

  @override
  String get saveDiagnosticReport => 'Diagnosztikai jelentés mentése';

  @override
  String get saveEmail => 'E-mail mentése';

  @override
  String get saveEmailSettings => 'Mentse el az e-mail beállításokat';

  @override
  String get saveGeneralSettings => 'Általános beállítások mentése';

  @override
  String get saveName => 'Név mentése';

  @override
  String get saveNeoagentSetupDiagnostics =>
      'Mentse el a NeoAgent beállítási diagnosztikáját';

  @override
  String get saveOnly => 'Csak mentés';

  @override
  String get saveSetup => 'Mentse a beállítást';

  @override
  String get saveTheseRecoveryCodesNowThey =>
      'Mentse el ezeket a helyreállítási kódokat most. Nem jelennek meg újra.';

  @override
  String get savedDeliveryDestination => 'Mentett kézbesítési cél';

  @override
  String savedRateLimitsForArg1(Object? arg1) {
    return 'Mentett díjkorlátok a @$arg1 számára.';
  }

  @override
  String get scanANeoagentLoginQr =>
      'Olvasson be egy NeoAgent bejelentkezési QR-kódot';

  @override
  String get scanANeoagentPairingQrFrom =>
      'Olvasson be egy NeoAgent párosító QR-kódot egy másik eszközről, és hagyja jóvá ebben az indítómunkamenetben.';

  @override
  String get scanLoginQr => 'Bejelentkezési QR beolvasása';

  @override
  String get scanPairingQr => 'QR-párosítás beolvasása';

  @override
  String get scanQrLoginRequestsFromSigned =>
      'Olvassa be a QR-bejelentkezési kérelmeket a kijelentkezett eszközökről, és hagyja jóvá őket ebből a hitelesített mobil munkamenetből.';

  @override
  String scanToFinishArg1(Object? arg1) {
    return 'Beolvasás a befejezéshez $arg1';
  }

  @override
  String get scanWithNeoagentOnYourPhone =>
      'Szkennelés a NeoAgent segítségével a telefonon';

  @override
  String get scansNewEmailAndOnlyPings =>
      'Megvizsgálja az új e-maileket, és csak akkor ping-el, ha valami számít.';

  @override
  String get schedule => 'Ütemezés';

  @override
  String get scheduledTimeOnceRunsAreMeasured =>
      'ütemezett időpont. A futások mérése után korábban indul.';

  @override
  String get screen => 'Képernyő';

  @override
  String get screenAction => 'képernyő művelet';

  @override
  String get scrollIsNotSupportedOnThis =>
      'a görgetés nem támogatott ezen a platformon.';

  @override
  String get scrollToBottom => 'Görgessen lefelé';

  @override
  String get search => 'Keresés';

  @override
  String get search2 => 'Keresés…';

  @override
  String get searchAdminSettingsEGSmtp =>
      'Adminisztrátori beállítások keresése (pl. SMTP, Ollama, naplók)';

  @override
  String get searchAgain => 'Keresés újra';

  @override
  String get searchByUsernameOrEmail =>
      'Keresés felhasználónév vagy e-mail alapján';

  @override
  String get searchChannels => 'Csatornák keresése';

  @override
  String get searchDiscoveredMessagingChannelsContactsGroups =>
      'Keresés a felfedezett üzenetküldési csatornákban, névjegyekben, csoportokban és legutóbbi beszélgetésekben.';

  @override
  String get searchGroups => 'Csoportok keresése';

  @override
  String get searchMemory => 'Keresés a memóriában';

  @override
  String get searchModelsOrProviders =>
      'Keressen modelleket vagy szolgáltatókat';

  @override
  String get searchModelsOrProviders2 => 'Modellek vagy szolgáltatók keresése…';

  @override
  String get searchRecentPeopleAndGroups =>
      'Legutóbbi személyek és csoportok keresése';

  @override
  String get searchSessions => 'Munkamenetek keresése';

  @override
  String get searchSettings => 'Keresési beállítások';

  @override
  String get searchTitleModelTriggerRunId =>
      'Keresés cím, modell, trigger, futtatási azonosító';

  @override
  String get searchToolsIntegrationsAndSkills =>
      'Keresési eszközök, integrációk és készségek';

  @override
  String searchedCodeForArg1(Object? arg1) {
    return 'A \"$arg1\" kód keresése';
  }

  @override
  String searchedFilesForArg1(Object? arg1) {
    return 'A \"$arg1\" kifejezésre keresett fájlokat';
  }

  @override
  String get secretField => 'Titkos mező';

  @override
  String get secureCookies => 'Biztonságos sütik';

  @override
  String get security => 'Biztonság';

  @override
  String get securityKey => 'Biztonsági kulcs';

  @override
  String get securityKeyPromptWasDismissed =>
      'A biztonsági kulcsot kérő üzenet el lett utasítva.';

  @override
  String get securityKeySignInCompletedBut =>
      'A biztonsági kulcs bejelentkezés befejeződött, de a NeoAgent nem tudta megtartani a böngésző munkamenetet. Kérjük, jelentkezzen be újra.';

  @override
  String get securityKeySignInCouldNot =>
      'A biztonsági kulcsos bejelentkezést nem sikerült elindítani.';

  @override
  String get securityKeys => 'Biztonsági kulcsok';

  @override
  String get securityKeysAreOnlyAvailableIn =>
      'A biztonsági kulcsok csak a NeoAgent webalkalmazásban érhetők el.';

  @override
  String get seeAll => 'Az összes megtekintése';

  @override
  String get seeWhichNeoagentServerThisWindow =>
      'Nézze meg, melyik NeoAgent kiszolgálót használja ez az ablak, és futtassa a háttérprogramot ezen a számítógépen.';

  @override
  String get seeYourUsernameAndTheseSettings =>
      'láthatja a felhasználónevét és ezeket a beállításokat, soha nem a beszélgetéseit, emlékeit ';

  @override
  String get selectARun => 'Válasszon egy futást';

  @override
  String get selectASessionToSeeIts =>
      'Válasszon ki egy munkamenetet a számítógép, a fájlok és a módosítások megtekintéséhez.';

  @override
  String get selectAll => 'Válassza ki az összeset';

  @override
  String get selectAll2 => 'Válassza az Összes lehetőséget';

  @override
  String selectArg1(Object? arg1) {
    return 'Válassza a $arg1 lehetőséget';
  }

  @override
  String get selectTrigger => 'Válassza a Trigger lehetőséget';

  @override
  String get send => 'Küldés (⌘↵)';

  @override
  String get send2 => 'Küldés';

  @override
  String get sendATaskFromChatAnd =>
      'Küldjön el egy feladatot a csevegésből, és a végrehajtási előzmények itt fognak megjelenni.';

  @override
  String get sendItToATeammateWith =>
      'küldje el egy csapattársának, akinek fiókja van ezen a szerveren.';

  @override
  String get sendLink => 'Link küldése';

  @override
  String get sendPath => 'Elküldési útvonal';

  @override
  String get sendPostPutDeleteRequestsTo =>
      'POST / PUT / DELETE kérések küldése külső API-knak.';

  @override
  String get chatModerationCategory => 'Csevegés moderálása';

  @override
  String get chatModerationCategoryHint =>
      'Üzenetek, csatornák és szerepkörök törlése, tagok szerepköreinek módosítása, valamint emberek némítása, kirúgása vagy kitiltása a Discord-szervereiden.';

  @override
  String get sendThisLinkOnlyToThe =>
      'Ezt a linket csak annak a személynek küldje el, akinek szól. Egyszer látható; ';

  @override
  String get senderAddress => 'Feladó címe';

  @override
  String get senderFilterOptional => 'Feladószűrő (opcionális)';

  @override
  String get sentSharedAttachments => 'Megosztott mellékleteket küldött.';

  @override
  String get separateAccount => 'Külön számla';

  @override
  String get server => 'Szerver';

  @override
  String serverDefaultArg1(Object? arg1) {
    return 'Szerver alapértelmezett ($arg1)';
  }

  @override
  String get serverDefaultsForInAppVoice =>
      'A szerver alapértelmezett beállításai az alkalmazáson belüli hanghívásokhoz. A hívások élőben futnak ';

  @override
  String get serverItselfAccountsProvidersAndConfiguration =>
      'maga a szerver: fiókok, szolgáltatók és konfiguráció.';

  @override
  String get serverNickChannelAndOptionalTls =>
      'Szerver, nick, csatorna és opcionális TLS';

  @override
  String get serverOutputConsoleWarningsErrorsCopy =>
      'szerver kimeneti konzol figyelmeztetések hibák másolat';

  @override
  String get serverProviderCredentials =>
      'Szerverszolgáltató hitelesítő adatai';

  @override
  String get serverUrl => 'Szerver URL';

  @override
  String get serverUsageLimitsDonTApply =>
      'A szerverhasználati korlátozások nem vonatkoznak a saját kulcsán futó modellekre.';

  @override
  String get serviceEmail => 'Szerviz e-mail';

  @override
  String get serviceEmailIsNotConfigured =>
      'a szerviz e-mail nincs konfigurálva';

  @override
  String get serviceEmailSmtp => 'Szolgáltatási e-mail (SMTP)';

  @override
  String get sessionActions => 'Munkamenet műveletek';

  @override
  String get sessions => 'Munkamenetek';

  @override
  String get sessions2 => 'ÜLÉSEK';

  @override
  String get sessionsArePinnedToAFolder =>
      'A munkamenetek egy mappához és egy számítógéphez vannak rögzítve. Kezdje el innen a tervezést, építést, tesztelést és szállítást.';

  @override
  String get sessionsGdprArt17AdminAccounts =>
      'ülések (GDPR 17. cikk). A rendszergazdai fiókok nem törölhetők ';

  @override
  String get sessionsLogoutRevokeForce =>
      'munkamenetek kijelentkezés visszavonása hatályos';

  @override
  String get setBlockAskAllowPerTool =>
      'Állítsa be a blokk / kérdez / engedélyezés eszközkategóriánként, vagy válasszon egy globális módot.';

  @override
  String get setUpNeoagentOnThisComputer =>
      'Állítsa be a NeoAgentet ezen a számítógépen';

  @override
  String get setUpOrConnectNeoagent =>
      'Állítsa be vagy csatlakoztassa a NeoAgentet';

  @override
  String get setUrl => 'Állítsa be az URL-t';

  @override
  String get settings => 'Beállítások elemre';

  @override
  String get settingsArea => 'Beállítások terület';

  @override
  String get settingsAreas => 'Beállítási területek';

  @override
  String get setup => 'Beállítás';

  @override
  String get setupDetails => 'Beállítás részletei';

  @override
  String get setupRequired => 'Beállítás szükséges';

  @override
  String get setupWasCancelled => 'A beállítás megszakadt.';

  @override
  String get sharedAttachmentsFromTheNeoagentClient =>
      'Megosztott mellékletek a NeoAgent klienstől:';

  @override
  String get sharedFromAnotherApp => 'Megosztva egy másik alkalmazásból';

  @override
  String get sharedProviderKeysAreConfiguredOn =>
      'A megosztott szolgáltatói kulcsok a kiszolgálón vannak konfigurálva. Ha helyette saját API-kulcsot vagy egyéni végpontot szeretne használni, lépjen a Speciális → Saját kulcs létrehozása lehetőségre.';

  @override
  String get sharedWithTheNeoagentChatAnd =>
      'Megosztva a NeoAgent chattel és annak memóriájával.';

  @override
  String get shellCommands => 'Shell parancsok';

  @override
  String showAllArg1(Object? arg1) {
    return 'Az összes $arg1 megjelenítése';
  }

  @override
  String get showEarlier => 'Mutasd korábban';

  @override
  String get showEveryStep => 'Mutasd meg minden lépését';

  @override
  String get showTools => 'Eszközök megjelenítése';

  @override
  String get showWorkbenchJ => 'Munkapad megjelenítése (⌘J)';

  @override
  String showingTheFirstArg1(Object? arg1) {
    return 'Az első $arg1 bemutatása ';
  }

  @override
  String get shownInTheSidebarLeaveBlank =>
      'Megjelenik az oldalsávban. Hagyja üresen a felhasználónevének használatához.';

  @override
  String get signIn => 'Jelentkezzen be';

  @override
  String get signInCompletedButNeoagentCould =>
      'A bejelentkezés befejeződött, de a NeoAgent nem tudta megtartani a böngésző munkamenetet. Kérjük, jelentkezzen be újra. Ha ez továbbra is megtörténik, ellenőrizze a backend munkamenet cookie-beállításait.';

  @override
  String get signInCompletedButNeoagentCould2 =>
      'A bejelentkezés befejeződött, de a NeoAgent nem tudta megtartani a böngésző munkamenetet. Kérjük, jelentkezzen be újra. Ha ez továbbra is megtörténik, a háttér-munkamenet-cookie valószínűleg nem őrződik meg.';

  @override
  String get signInToThisNeoagentServer =>
      'Jelentkezzen be erre a NeoAgent szerverre, mielőtt beolvassa a párosító QR-kódot.';

  @override
  String get signInWithAHardwareKey =>
      'Jelentkezzen be jelszava helyett hardverkulccsal vagy jelszóval. ';

  @override
  String get signInWithASecurityKey => 'Jelentkezzen be biztonsági kulccsal';

  @override
  String signInWithArg1(Object? arg1) {
    return 'Jelentkezzen be a $arg1 fiókkal';
  }

  @override
  String approveNeoagentInYourArg1Account(Object? arg1) {
    return 'Jóváhagyja a NeoAgentet a $arg1-fiókjában. Nincs másolható kulcs.';
  }

  @override
  String waitingForArg1FinishInYourBrowser(Object? arg1) {
    return 'Várom a $arg1-t. Fejezze be a böngészőben.';
  }

  @override
  String pasteTheArg1Code(Object? arg1) {
    return 'Illessze be a $arg1 kódot';
  }

  @override
  String arg1ShowedAOneTimeCode(Object? arg1) {
    return 'Miután jóváhagyta a NeoAgentet, a $arg1 egyszeri kódot mutatott. Illessze be ide.';
  }

  @override
  String get signInCode => 'Bejelentkezési kód';

  @override
  String signedInWithArg1(Object? arg1) {
    return '$arg1 fiókkal bejelentkezve.';
  }

  @override
  String signInFailedArg1(Object? arg1) {
    return 'Sikertelen bejelentkezés: $arg1';
  }

  @override
  String get signInWithTheSameEmail =>
      'Jelentkezzen be ugyanazzal az e-mail címmel és fő jelszóval, amelyet a Bitwardenben használ. A fő jelszót és a kétlépcsős kódot csak a bejelentkezéshez használják, és soha nem tárolják vagy küldik el az AI-nak.';

  @override
  String get signOut => 'Jelentkezzen ki';

  @override
  String signOutArg1Everywhere(Object? arg1) {
    return 'Mindenhol kijelentkezik @$arg1?';
  }

  @override
  String get signOutEverywhere => 'Jelentkezzen ki mindenhol';

  @override
  String get signalCliRestApiBridge => 'signal-cli REST API híd';

  @override
  String get signalCliServerUrl => 'signal-cli szerver URL-je';

  @override
  String signedArg1OutOfEverySession(Object? arg1) {
    return '@$arg1 aláírva minden munkameneten kívül.';
  }

  @override
  String get signedInDevices => 'Bejelentkezett eszközök';

  @override
  String get signedInWithin24Hours => '24 órán belül bejelentkezett';

  @override
  String get signingSecret => 'Aláírási titok';

  @override
  String sinceArg1(Object? arg1) {
    return '$arg1 óta';
  }

  @override
  String sinceArg12(Object? arg1) {
    return '$arg1 óta';
  }

  @override
  String get singleMessage => 'Egyetlen üzenet';

  @override
  String get singleUse => 'Egyszer használatos';

  @override
  String get skill => 'Ügyesség';

  @override
  String get skillChanges => 'Változások a készségekben';

  @override
  String get skillContent => 'Képességtartalom';

  @override
  String get skills => 'Készségek';

  @override
  String get skip => 'Kihagyás';

  @override
  String get skipForNow => 'Most hagyd ki';

  @override
  String get skipThisTaskBeforeItCalls =>
      'Hagyja ki ezt a rutint, mielőtt meghívná a modellt.';

  @override
  String get slackMessageReceived => 'Laza üzenet érkezett';

  @override
  String sleepArg1Sessions(Object? arg1) {
    return 'Aludjon $arg1 munkameneteket';
  }

  @override
  String get smartSelector => 'intelligens választó';

  @override
  String get smartSelector2 => 'Intelligens választó';

  @override
  String get smartSelectorPool => 'Smart Selector Pool';

  @override
  String get smtpHost => 'SMTP gazdagép';

  @override
  String get smtpMailSenderPasswordTlsConfirmation =>
      'smtp e-mail küldő jelszava tls megerősítő értesítések visszaállítása';

  @override
  String get smtpPassword => 'SMTP jelszó';

  @override
  String get smtpPort => 'SMTP port';

  @override
  String get smtpPortMustBeAWhole =>
      'Az SMTP-portnak egész számnak kell lennie 1 és 65535 között.';

  @override
  String get smtpUsername => 'SMTP felhasználónév';

  @override
  String get soTheRunStartsThatMuch =>
      'szóval a futás sokkal korábban kezdődik.';

  @override
  String get socialBehaviorOff => 'Társas viselkedés kikapcsolva';

  @override
  String get socialIntelligence => 'szociális intelligencia';

  @override
  String get socialIntelligence2 => 'Társadalmi intelligencia';

  @override
  String get socialObservability => 'Társadalmi megfigyelhetőség';

  @override
  String get socialReach => 'társadalmi elérést';

  @override
  String get socialReach2 => 'Társadalmi elérés';

  @override
  String get socialReach3 => 'Social Reach';

  @override
  String get socialReachUpdated => 'A Social Reach frissítve.';

  @override
  String get socialSourcesAgentsCanReadDirectly =>
      'A közösségi forrásokat az ügynökök közvetlenül olvashatják, ideértve a hírcsatornákat, adattárakat, Reddit, X-et, videókat és cookie-alapú piaci adatokat.';

  @override
  String get somethingWentWrongPleaseTryAgain =>
      'Valami elromlott. Kérjük, próbálja újra.';

  @override
  String get source => 'Forrás';

  @override
  String get spaceOrChatIdUsedWhen =>
      'Tér vagy csevegés azonosítója, amelyet akkor használnak, amikor ez az ügynök beszélgetést indít.';

  @override
  String get spaceWebhookAndAppCallbackSupport =>
      'Space webhook és alkalmazás visszahívási támogatása';

  @override
  String get speaking => 'Beszéd';

  @override
  String get speechToSpeechModelUsingThe =>
      'beszéd-beszéd modell az OpenAI vagy a Google kulcs használatával ';

  @override
  String get speechToText => 'Beszéd-szöveg';

  @override
  String get sqlConsole => 'SQL konzol';

  @override
  String get stable => 'Stabil';

  @override
  String get stableInstallsTheLatestPublishedBackend =>
      'A Stable telepíti a legújabb közzétett háttérverziót.';

  @override
  String get stackTrace => 'verem nyoma';

  @override
  String get standard => 'Szabványos';

  @override
  String get standardView => 'Normál nézet';

  @override
  String get start => 'Indítsa el';

  @override
  String get startASessionToPlanOr =>
      'Indítson el egy munkamenetet a NeoAgent segítségével történő tervezéshez vagy építéshez.';

  @override
  String get startAndroid => 'Indítsa el az Androidot';

  @override
  String get startComputer => 'Indítsa el a számítógépet';

  @override
  String get startFullSetup => 'Indítsa el a teljes beállítást';

  @override
  String startProcessFilepathArg1(Object? arg1) {
    return 'Start-Process -FilePath $arg1';
  }

  @override
  String get startSetup => 'Indítsa el a beállítást';

  @override
  String get startTalking => 'Kezdj el beszélni';

  @override
  String get startTheAndroidPhoneFirstThen =>
      'Először indítsa el az Android telefont, majd dobjon ide egy .apk vagy .apks fájlt.';

  @override
  String get startTheServerLaterFromThe =>
      'A konfiguráció mentése után indítsa el a szervert később a listából.';

  @override
  String get startWithARecommendedTask => 'Kezdje egy ajánlott rutinnal';

  @override
  String get startingAndroid => 'Android indítása';

  @override
  String get startingYourComputer => 'A számítógép indítása';

  @override
  String get startsWithXoxbFromYourSlack =>
      'xoxb-vel kezdődik. A Slack alkalmazás hitelesítő adataiból.';

  @override
  String starttelecomcallroutingErrorArg1(Object? arg1) {
    return 'startTelecomCallRouting hiba: $arg1';
  }

  @override
  String get statsRunsTokensUsersChartsSuccess =>
      'statisztika fut tokenek felhasználói diagramok sikerességi arány';

  @override
  String get status => 'Állapot';

  @override
  String get statusDatabaseRuntimeVmProviders =>
      'állapotadatbázis futásidejű virtuális gép szolgáltatók';

  @override
  String get statusIsNotLoadedYet => 'Az állapot még nincs betöltve.';

  @override
  String get stayManagedByYou => 'maradjon Ön által kezelt.';

  @override
  String get stayOnTheCall => 'Maradjon a hívásnál';

  @override
  String get stayedQuiet => 'Csendben maradt';

  @override
  String get steering => 'KORMÁNYZÁS';

  @override
  String stepArg1OfArg2(Object? arg1, Object? arg2) {
    return 'A $arg2 $arg1 LÉPÉSE';
  }

  @override
  String stepsArg1(Object? arg1) {
    return 'Lépések $arg1';
  }

  @override
  String get stop => 'Leállítás';

  @override
  String get stop2 => 'Leállítás (⌘.)';

  @override
  String get stopManaging => 'Hagyd abba az irányítást';

  @override
  String stopManagingArg1(Object? arg1) {
    return 'Abbahagyja a $arg1 kezelését?';
  }

  @override
  String get stopRun => 'Hagyd abba a futást';

  @override
  String get stopSpeaking => 'Hagyd abba a beszédet';

  @override
  String get stoppedBeforeCompletion => 'Befejezés előtt leállt';

  @override
  String stoptelecomcallroutingErrorArg1(Object? arg1) {
    return 'stopTelecomCallRouting Error: $arg1';
  }

  @override
  String get storage => 'Tárolás';

  @override
  String get storedEncryptedAndOnlyUsedFor =>
      'titkosítva tároljuk, és csak a saját futtatásához használjuk.';

  @override
  String get storedMetrics => 'Tárolt mutatók';

  @override
  String get storesOnlyTheBitwardenSessionKey =>
      'Csak a Bitwarden munkamenetkulcsot tárolja titkosítva ezen a szerveren, így a kapcsolatok túlélik az újraindításokat. Bármikor lezárhatja.';

  @override
  String get strong => 'Erős';

  @override
  String get strongPassword => 'Erős jelszó.';

  @override
  String get subAgent => 'Alügynök';

  @override
  String get subAgents => 'Alügynökök';

  @override
  String get subagentUpdate => 'Subagent frissítés';

  @override
  String get successRate => 'Siker arány';

  @override
  String suggestionsArg1(Object? arg1) {
    return 'Javaslatok: $arg1';
  }

  @override
  String get sumAByteSizeAsBytes => '       SUM(a.byte_size) AS bytes,\n';

  @override
  String get summariseMyLastRun => 'Foglalja össze utolsó futásomat';

  @override
  String get supportUrl => 'Támogatási URL';

  @override
  String get supportedRainStartSnowStartWind =>
      'Támogatott: rain_start, snow_start, wind_alert, hőmérséklet_felül, hőmérséklet_alul';

  @override
  String get switchAgent => 'Ügynök váltása';

  @override
  String get symbolicLinksAreNotAllowedIn =>
      'A NeoAgent Workspace elérési útjain nem engedélyezettek a szimbolikus hivatkozások.';

  @override
  String get syncNow => 'Szinkronizálás most';

  @override
  String get synologyChat => 'Synology Chat';

  @override
  String get systemPrivacySettings => 'A rendszer adatvédelmi beállításai';

  @override
  String get tableInfoUsers => 'Táblázat információ (felhasználók)';

  @override
  String get tagsOnly => 'Csak címkék';

  @override
  String get tasks => 'Rutinok';

  @override
  String get tasksRunOnTheirOwnAnd =>
      'A rutinok önállóan futnak, és üzenetet küldenek Önnek a ';

  @override
  String get teach => 'Taníts';

  @override
  String get teachingInProgress => 'Tanítás folyamatban';

  @override
  String get team => 'Csapat';

  @override
  String get teamLinksNeverMakeAnyoneA =>
      'A csapatlinkek soha nem tesznek senkit szerveradminisztrátorrá. Az adminisztrátorok futtatják a ';

  @override
  String get teamSpacesRoomsChannelsAndLive =>
      'Csapatterek, szobák, csatornák és élő közösségek.';

  @override
  String get teamsMessageReceived => 'Csapatok üzenete érkezett';

  @override
  String get templates => 'Sablonok';

  @override
  String get temporarySetupFilesWillBeCleaned =>
      'Az ideiglenes beállítási fájlok később törlődnek.';

  @override
  String get tenantId => 'Bérlői azonosító';

  @override
  String get testConnection => 'Teszt kapcsolat';

  @override
  String get testConnection2 => 'Kapcsolat tesztelése';

  @override
  String get textChat => 'Szöveg és csevegés';

  @override
  String get thatAddedTheirOwnKeyKeep =>
      'amelyek hozzáadták a saját kulcsukat, továbbra is használják.';

  @override
  String get thatEmailAlreadyBelongsToAn =>
      'Ez az e-mail már egy meglévő fiókhoz tartozik. Először jelentkezzen be, majd kapcsolja be a Google-t a fiókbeállításokból.';

  @override
  String get thatEmailIsAlreadyLinkedTo =>
      'Ez az e-mail már össze van kapcsolva egy másik fiókkal.';

  @override
  String get thatQrCodeIsNotA =>
      'Ez a QR-kód nem a NeoAgent bejelentkezési kérelme.';

  @override
  String get thatQrCodeIsNotA2 =>
      'Ez a QR-kód nem a NeoAgent párosítási kérelme.';

  @override
  String get thatSecurityKeyIsAlreadyRegistered =>
      'Ez a biztonsági kulcs már regisztrálva van ennél a fióknál.';

  @override
  String get theAddress => 'A cím';

  @override
  String get theAddressOfYourBluebubblesServer => 'A BlueBubbles szerver címe.';

  @override
  String get theAddressPeopleAndOauthProviders =>
      'Az emberek és az OAuth-szolgáltatók eléréséhez használt cím ';

  @override
  String get theAgentReadsTimesYouMention =>
      'Az ügynök beolvassa az Ön által említett időket, és ütemezett rutinokat hajt végre ebben az időzónában.';

  @override
  String get theAgentWillIgnoreThisSkill =>
      'Az ügynök figyelmen kívül hagyja ezt a képességet.';

  @override
  String get theAppCouldNotReachThis =>
      'Az alkalmazás nem tudta elérni ezt a NeoAgent-telepítést. Ellenőrizze a hálózati kapcsolatot, vagy győződjön meg arról, hogy a szolgáltatás URL-címe helyes.';

  @override
  String theBrowserBlockedARequestTo(Object? arg1) {
    return 'A böngésző blokkolta a $arg1 felé irányuló kérést a tartalombiztonsági szabályzat miatt.';
  }

  @override
  String get theBrowserBlockedARequiredRequest =>
      'A böngésző letiltott egy szükséges kérést a Tartalombiztonsági szabályzat miatt.';

  @override
  String get theCloudWorkspace => 'a felhő munkaterület';

  @override
  String get theComputerCouldNotStart => 'A számítógép nem tudott elindulni';

  @override
  String get theComputerNeedsMoreFreeDisk =>
      'A számítógépnek több szabad lemezterületre van szüksége a NeoAgent gazdagépen. Szabadítson fel egy kis helyet, majd próbálja újra.';

  @override
  String get theComputerRuntimeNeedsRepairRun =>
      'A számítógép futtatókörnyezete javításra szorul. Futtassa a NeoAgent Doctor programot, majd próbálja újra.';

  @override
  String get theConnectionTestFailed => 'A csatlakozási teszt nem sikerült.';

  @override
  String get theDesktopDidNotStart => 'Az asztal nem indult el';

  @override
  String get theDiscoveredNeoagentReturnedIncompleteIdentity =>
      'A felfedezett NeoAgent hiányos azonosító adatokat adott vissza.';

  @override
  String get theDiscoveredNeoagentUsesAnUnsupported =>
      'A felfedezett NeoAgent nem támogatott beállítási protokollt használ.';

  @override
  String get theDiscoveredServiceIsNotNeoagent =>
      'A felfedezett szolgáltatás nem a NeoAgent.';

  @override
  String get theDownloadedNeoagentRuntimeDidNot =>
      'A letöltött NeoAgent futtatókörnyezet nem ment át az ellenőrzésen.';

  @override
  String get theGoogleChatSpaceWebhookThis =>
      'A Google Csevegőtér webhookja, amelyre az ügynöknek közzé kell tennie.';

  @override
  String get theInstallerIsNoLongerAvailable => 'A telepítő már nem elérhető.';

  @override
  String get theInteractiveLinuxDesktopIsAvailable =>
      'Az interaktív Linux asztal a NeoAgent webalkalmazásban érhető el.';

  @override
  String get theIntroIsNotAvailableOn =>
      'A bevezető nem érhető el ezen az eszközön.';

  @override
  String get theLatestRunsAcrossEveryAccount =>
      'A legfrissebb minden fiókban fut.';

  @override
  String theLatestSyncWindowEndedArg1(Object? arg1) {
    return 'A legutóbbi szinkronizálási ablak véget ért a $arg1-vel, és nem talált új Health Connect rekordot. Az alábbi tárolt mutatók korábbi szinkronizálásokból származnak.';
  }

  @override
  String get theLinuxGraphicalSessionIsNot =>
      'A Linux grafikus munkamenet nem fut.';

  @override
  String get theLiveVoiceModelDidNot =>
      'Az élő hangmodell nem válaszolt. Próbáld újra.';

  @override
  String theLocalNeoagentCommandExitedWith(Object? arg1) {
    return 'A helyi NeoAgent parancs a $arg1 kóddal fejeződött be.';
  }

  @override
  String get theLocalNeoagentCommandTimedOut =>
      'A helyi NeoAgent parancs időtúllépést ért el.';

  @override
  String get theLocalNeoagentRuntimeNeedsRepair =>
      'A helyi NeoAgent futtatókörnyezet javításra szorul.';

  @override
  String theLocalRuntimeNeedsRepairArg1(Object? arg1) {
    return 'A helyi futási környezet javításra szorul ($arg1).';
  }

  @override
  String get theLocalUserHomeDirectoryIs =>
      'A helyi felhasználó saját könyvtára nem érhető el.';

  @override
  String get theMailAccountNeoagentSendsSign =>
      'A NeoAgent e-mail fiók regisztrációs visszaigazolásokat küld, bejelentkezést ';

  @override
  String get theMainAgentIsCreatedAutomatically =>
      'A fő ügynök szükség esetén automatikusan létrejön.';

  @override
  String get theMatchingNeoagentRuntimeIsMissing =>
      'A megfelelő NeoAgent futtatókörnyezet hiányzik ebből a kiadásból.';

  @override
  String get theMattermostIncomingWebhookThisAgent =>
      'A legfontosabb bejövő webhook, amelyre az ügynöknek el kell küldenie.';

  @override
  String get theModelsTheSmartSelectorRoutes =>
      'A modellek között a Smart Selector automatikusan útvonalat mutat.';

  @override
  String get theNeoagentBackendDownloadDidNot =>
      'A NeoAgent háttérprogram letöltése nem egyezik a jegyzékével.';

  @override
  String get theNeoagentBackendDownloadWasIncomplete =>
      'A NeoAgent háttérprogram letöltése nem volt teljes.';

  @override
  String get theNeoagentBackendOnThisComputer =>
      'A számítógép NeoAgent háttérrendszere nem válaszol a porton ';

  @override
  String get theNeoagentBackendRuntimeCouldNot =>
      'A NeoAgent backend futási környezetet nem lehetett letölteni.';

  @override
  String theNeoagentBackendTookTooLong(Object? arg1) {
    return 'A NeoAgent háttérprogram túl sokáig tartott a válaszadáshoz a $arg1 esetén.';
  }

  @override
  String get theNeoagentDeploymentRespondedWithHttp =>
      'A NeoAgent telepítése a normál 401 helyett HTTP 402-vel válaszolt az érvénytelen hitelesítési adatokra. Ellenőrizze a fordított proxyt, a hitelesítési átjárót vagy a fizetéssel kapcsolatos szabályokat az adott kiszolgálón.';

  @override
  String theNeoagentDeploymentRespondedWithHttp2(Object? arg1) {
    return 'A NeoAgent központi telepítés HTTP 402-vel válaszolt.\n\n$arg1';
  }

  @override
  String get theNeoagentDeploymentRespondedWithHttp3 =>
      'A NeoAgent telepítése HTTP 402-vel válaszolt. Ellenőrizze a fordított proxyt, a hitelesítési átjárót vagy a fizetéssel kapcsolatos szabályokat az adott kiszolgálón.';

  @override
  String get theNeoagentInstanceThisAppIs =>
      'Az a NeoAgent-példány, amelyhez ez az alkalmazás csatlakozik.';

  @override
  String get theNeoagentReleaseServiceReturnedInvalid =>
      'A NeoAgent kiadási szolgáltatás érvénytelen adatokat adott vissza.';

  @override
  String get theNeoagentRuntimeArtifactMetadataIs =>
      'A NeoAgent futásidejű melléktermék metaadatai érvénytelenek.';

  @override
  String get theNeoagentRuntimeManifestDidNot =>
      'A NeoAgent futásidejű jegyzéke nem ment át az aláírás ellenőrzésén.';

  @override
  String get theNeoagentRuntimeManifestHasNo =>
      'A NeoAgent futásidejű jegyzékében nincsenek melléktermékek.';

  @override
  String get theNeoagentRuntimeManifestSignatureIs =>
      'A NeoAgent futásidejű jegyzék aláírása érvénytelen.';

  @override
  String get thePasswordYouSetInBluebubbles =>
      'A BlueBubblesben beállított jelszó.';

  @override
  String get thePeopleYouManageStayWith =>
      'Az általad kezelt emberek veled maradnak.';

  @override
  String get theProviderAnswers => 'válaszol a szolgáltató.';

  @override
  String get theQueryReturnedNoRows => 'A lekérdezés nem adott vissza sorokat.';

  @override
  String get theRequestedDesktopDisplayIsNot =>
      'A kért asztali kijelző nem érhető el.';

  @override
  String get theRest => 'a többit.';

  @override
  String get theRestEndpointForYourSignal =>
      'A REST végpont a signal-cli példányhoz.';

  @override
  String get theRunIsPausedUntilYou => 'A futás szünetel, amíg nem válaszol.';

  @override
  String get theRunStartsAtTheScheduled =>
      'A futás a tervezett időpontban indul.';

  @override
  String get theRuntimeIsALightweightDebian =>
      'A futtatókörnyezet egy könnyű Debian Linux asztali számítógép Chromium, PCManFM, Mousepad, LXTerminal, Python, Git és szabványos parancssori eszközökkel. A kapacitását a NeoAgent gazdagép kezeli.';

  @override
  String get theSecurityKeyRegistrationCouldNot =>
      'A biztonsági kulcs regisztrációja nem indítható el.';

  @override
  String get theServerKeepsOnlyAFingerprint =>
      'a szerver csak egy ujjlenyomatot tart meg belőle.';

  @override
  String get theServerOnThisComputerIs =>
      'A szerver ezen a számítógépen nem fut';

  @override
  String get theServerReportedNoHealthChecks =>
      'A szerver nem jelentett állapotvizsgálatot.';

  @override
  String get theSignalPhoneNumberThisBot =>
      'A bot által használt Signal telefonszám.';

  @override
  String get theTeamsIncomingWebhookThisAgent =>
      'A Teams bejövő webhookja, amelyre az ügynöknek közzé kell tennie.';

  @override
  String get theTwoFactorChallengeExpiredSign =>
      'A kéttényezős kihívás lejárt. Jelentkezzen be újra.';

  @override
  String get theTwoFactorCodeIsNot => 'A kéttényezős kód nem érvényes.';

  @override
  String get theVerifiedRuntimePackageCouldNot =>
      'Az ellenőrzött futásidejű csomagot nem lehetett végrehajthatóként megjelölni.';

  @override
  String get theVerifiedRuntimePackageIsMissing =>
      'Az ellenőrzött futásidejű csomagból hiányoznak a szükséges fájlok.';

  @override
  String get theWebAppCouldNotReach =>
      'A webalkalmazás nem tudta elérni a NeoAgent háttérrendszert.';

  @override
  String theWebAppCouldNotReach2(Object? arg1) {
    return 'A webalkalmazás nem tudta elérni a NeoAgent háttérrendszert a $arg1 címen. Ellenőrizze a böngészőkonzolt és a fordított proxy/hálózat konfigurációját.';
  }

  @override
  String get theseChannelsStaySilentToHear =>
      'Ezek a csatornák csendben maradnak. Ha újra szeretne hallani róluk, adja hozzá őket a Ki tud üzenetet küldeni az adott platformhoz.';

  @override
  String get theseListsAreOptionalUnlessA =>
      'Ezek a listák nem kötelezőek, kivéve, ha a fenti szakasz csak jóváhagyásra van beállítva.';

  @override
  String get thesePeopleAnywhere => 'Ezek az emberek, bárhol';

  @override
  String thesePeopleCanMessageArg1In(Object? arg1) {
    return 'Ezek az emberek privát chatekben és bármely megosztott csoportban üzenetet küldhetnek a $arg1 számára.';
  }

  @override
  String thesePeopleCanMessageArg1One(Object? arg1) {
    return 'Ezek az emberek egy-egy üzenetet küldhetnek a $arg1-nek. Ez nem engedi, hogy csoportokban beszéljenek.';
  }

  @override
  String thesePeopleCanOnlyMessageArg1(Object? arg1) {
    return 'Ezek az emberek csak az Ön által kiválasztott csoportban küldhetnek üzenetet a $arg1 számára.';
  }

  @override
  String get thesePeopleInOneGroup => 'Ezek az emberek egy csoportban';

  @override
  String get theseSwitchesNeverYourChatsMemories =>
      'ezek a kapcsolók, soha nem a chatjei, az emlékei vagy a fájljai.';

  @override
  String get thisAccountWillUnlockNeoagentOn =>
      'Ez a fiók feloldja a NeoAgent zárolását ezen a gépen.';

  @override
  String get thisAgentIsUsingAServer =>
      'Ez az ügynök egy szerver által felügyelt Trello API-kulcsot használ. Csak alább kell engedélyeznie egy fióktokkent.';

  @override
  String get thisBuildIsNotAllowedTo =>
      'Ez a build nem kommunikálhat ezzel a NeoAgent-telepítéssel.';

  @override
  String thisCodeBelongsToADifferent(Object? arg1) {
    return 'Ez a kód egy másik NeoAgent szerverhez tartozik: $arg1';
  }

  @override
  String get thisDesktopIsConnected => 'Ez az asztal csatlakoztatva van';

  @override
  String get thisDevice => 'Ez a készülék';

  @override
  String thisDeviceArg1(Object? arg1) {
    return 'Ez az eszköz: $arg1';
  }

  @override
  String get thisDeviceCannotRegisterSecurityKeys =>
      'Ez az eszköz nem tud biztonsági kulcsokat regisztrálni. Nyissa meg a NeoAgentet egy böngészőben HTTPS-en keresztül, hogy hozzáadjon egyet.';

  @override
  String get thisDeviceUnavailable => 'Ez az eszköz – nem elérhető';

  @override
  String get thisFileHasNoContent => 'Ennek a fájlnak nincs tartalma.';

  @override
  String thisHidesArg1FromRoutingAnd(Object? arg1) {
    return 'Ez elrejti a \"$arg1\"-t az útválasztás és a kiválasztás elől.';
  }

  @override
  String get thisIntegrationCurrentlySupportsOneConnected =>
      'Ez az integráció jelenleg ügynökönként egy csatlakoztatott fiókot támogat. A cseréhez nyissa meg újra a beállítást.';

  @override
  String get thisIntegrationIsNoLongerAvailable =>
      'Ez az integráció már nem érhető el.';

  @override
  String get thisIntroIsDesignedForFull =>
      'Ez a bevezető teljes képernyős, fekvő lejátszáshoz készült.';

  @override
  String get thisMayTakeAMoment => 'Ez eltarthat egy ideig.';

  @override
  String get thisMcpServerIsNoLonger =>
      'Ez az MCP-kiszolgáló már nincs konfigurálva.';

  @override
  String get thisMemoryWillBeRemovedPermanently =>
      'Ez a memória véglegesen el lesz távolítva.';

  @override
  String get thisNeoagentBuildIsNotConfigured =>
      'Ez a NeoAgent build nincs beállítva a háttér-futási környezetek ellenőrzésére.';

  @override
  String get thisPermanentlyErasesAllOfYour =>
      'Ez véglegesen törli az összes adatot, és ez nem lehetséges ';

  @override
  String get thisPermanentlyErasesTheAccountAnd =>
      'Ezzel véglegesen törli a fiókot és minden hozzá tartozó dolgot: ';

  @override
  String get thisPersonAnywhere => 'Ez a személy, bárhol';

  @override
  String get thisPersonInOneGroup => 'Ez a személy egy csoportban';

  @override
  String get thisQrLoginRequestExpiredGenerate =>
      'Ez a QR-bejelentkezési kérelem lejárt. Hozzon létre egy új kódot, és próbálja újra.';

  @override
  String get thisQrLoginRequestHasExpired =>
      'ez a qr bejelentkezési kérelem lejárt';

  @override
  String get thisQrLoginRequestIsStill =>
      'Ez a QR-bejelentkezési kérelem még jóváhagyásra vár.';

  @override
  String get thisQrLoginRequestWasAlready =>
      'Ezt a QR-bejelentkezési kérelmet már használták.';

  @override
  String get thisRemovesTheHomeAssistantSetup =>
      'Ezzel eltávolítja a Home Assistant beállítását és az ügynök csatlakoztatott példányát.';

  @override
  String get thisRemovesTheNeorecallBackendUrl =>
      'Ezzel eltávolítja a NeoRecall háttér-URL-jét és az összes kapcsolódó NeoRecall-fiókot ehhez az ügynökhöz.';

  @override
  String get thisRemovesTheNextcloudUrlAnd =>
      'Ezzel eltávolítja a Nextcloud URL-t és az összes kapcsolódó Nextcloud-fiókot az ügynökhöz.';

  @override
  String get thisRemovesTheTrelloSetupAnd =>
      'Ezzel eltávolítja a Trello-beállítást és az ügynökhöz kapcsolódó fiókokat.';

  @override
  String get thisRequiresAnAuthenticatedSessionOn =>
      'Ehhez hitelesített munkamenetre van szükség ugyanazon a NeoAgent kiszolgálón.';

  @override
  String get thisRunDidNotProduceA =>
      'Ez a futtatás nem adott felhasználónak szóló választ.';

  @override
  String get thisRunHasNoRecordedStep =>
      'Ez a futás nem tartalmaz rögzített lépésadatokat.';

  @override
  String get thisServer => 'ezt a szervert.';

  @override
  String get thisServerReportsNoProviderSettings =>
      'Ez a szerver nem számol be szolgáltatói beállításokról.';

  @override
  String get thisSkillIsNoLongerInstalled =>
      'Ez a képesség már nincs telepítve.';

  @override
  String get thisTaskHasNoCompletedRun =>
      'Ennek a rutinnak még nincs befejezett futása, így továbbra is a következőnél kezdődik ';

  @override
  String get thisTaskWillOnlyRunWhen =>
      'Ez a rutin csak akkor fut le, ha megnyomja a Futtatás most gombot.';

  @override
  String get thisWeek => 'Ezen a héten';

  @override
  String thisWillImportTheResponseInto(Object? arg1) {
    return 'Ez importálja a választ a $arg1 fájlba.';
  }

  @override
  String thisWillRemoveArg1(Object? arg1) {
    return 'Ezzel eltávolítja a \"$arg1\" fájlt.';
  }

  @override
  String thisWillRemoveArg1FromThe(Object? arg1) {
    return 'Ezzel eltávolítja a \"$arg1\" elemet a szerverlistáról.';
  }

  @override
  String get time => 'Idő';

  @override
  String get timeZone => 'időzóna';

  @override
  String get timeZone2 => 'Időzóna';

  @override
  String timedOutArg1(Object? arg1) {
    return 'Időtúllépés$arg1';
  }

  @override
  String timezoneCouldNotListTimeZones(Object? arg1) {
    return '[TimeZone] Az időzónák nem listázhatók: $arg1';
  }

  @override
  String timezoneCouldNotReadTheDevice(Object? arg1) {
    return '[TimeZone] Nem sikerült beolvasni az eszköz időzónáját: $arg1';
  }

  @override
  String timezoneCouldNotSaveTheDevice(Object? arg1) {
    return '[TimeZone] Nem sikerült menteni az eszköz időzónáját: $arg1';
  }

  @override
  String toArg1(Object? arg1) {
    return 'a $arg1-hez';
  }

  @override
  String get toUseTheServerDefault =>
      'az alapértelmezett szerver használatához.';

  @override
  String get today => 'Ma';

  @override
  String tokenBudgetForArg1LeaveA(Object? arg1) {
    return 'Token költségkeret a @$arg1 számára. Hagyjon üresen egy mezőt ';
  }

  @override
  String get tokenBudgetForEveryAccountWithout =>
      'Token költségkeret minden fiókhoz saját felülírás nélkül. Hagyja a ';

  @override
  String get tokenBudgetLimit4HourWeekly =>
      'token költségvetési korlát 4 órás heti kvóta felhasználó';

  @override
  String get tokenBudgetLimit4HourWeekly2 =>
      'token költségvetési korlát 4 órás heti kvóta globális';

  @override
  String get tokenUsageUnavailableOnThisServer =>
      'A token használata nem érhető el ezen a szerververzión.';

  @override
  String get tokensAnyAccountMayUseIn =>
      'Bármely fiók 4 órán belül felhasználható tokenek.';

  @override
  String get tokensAnyAccountMayUseIn2 =>
      'Bármely fiók által felhasználható tokenek 7 napon belül.';

  @override
  String get tokensPerDay => 'Token naponta';

  @override
  String get tokensPerRun => 'Tokenek futásonként';

  @override
  String get tokensToday => 'Tokenek ma';

  @override
  String get tokensUsed => ' használt tokenek';

  @override
  String get tomorrowPrep => 'Holnap felkészülés';

  @override
  String get tooManyAttempts => 'túl sok próbálkozás';

  @override
  String get tooManySignInAttemptsPlease =>
      'Túl sok bejelentkezési kísérlet. Kérjük, várjon, és próbálja újra.';

  @override
  String get tool => 'Eszköz';

  @override
  String get toolApproval => 'Szerszám jóváhagyása';

  @override
  String get toolApprovalRequired => 'Szerszám jóváhagyása szükséges';

  @override
  String get toolCompleted => 'A szerszám elkészült';

  @override
  String get toolFailed => 'Az eszköz meghibásodott';

  @override
  String get toolPermissions => 'Eszközengedélyek';

  @override
  String get toolStarted => 'Az eszköz elindult';

  @override
  String get tools => 'Eszközök';

  @override
  String get toolsNotBuiltIntoNeoagentIncluding =>
      'A NeoAgentbe nem beépített eszközök, beleértve a csatlakoztatott MCP-kiszolgálókat és az egyéni eszközszolgáltatókat.';

  @override
  String toolsOfferedArg1(Object? arg1) {
    return 'Ajánlott szerszámok ($arg1)';
  }

  @override
  String get toolsTheManagedAccountMayUse =>
      'A kezelt fiók által használt eszközök';

  @override
  String get topUsers => 'Legjobb felhasználók';

  @override
  String get topUsersAndRecentRuns =>
      'Legnépszerűbb felhasználók és legutóbbi futások';

  @override
  String totalArg1TokensAcrossArg2Runs(Object? arg1, Object? arg2) {
    return 'Összesen: $arg1 tokenek a $arg2 futások során';
  }

  @override
  String get totalRuns => 'Összes futam';

  @override
  String get totalTokens => 'Összes token';

  @override
  String get totalUsers => 'Összes felhasználó';

  @override
  String get transcript => 'Átirat';

  @override
  String get transcript2 => 'ÁTÍRÁS';

  @override
  String transcriptionFailedArg1(Object? arg1) {
    return 'Az átírás nem sikerült: $arg1';
  }

  @override
  String get transfer => 'Átadás';

  @override
  String get trelloApiKey => 'Trello API kulcs';

  @override
  String get trelloApiKeyIsRequired => 'Trello API-kulcs szükséges.';

  @override
  String get trelloSetup => 'Trello beállítása';

  @override
  String get triggerType => 'Trigger típusa';

  @override
  String get tryABroaderSearchLikeModels =>
      'Próbálkozzon szélesebb körű kereséssel, például modellekkel, böngészővel vagy hanggal.';

  @override
  String get tryAProviderNameEmailLimits =>
      'Próbálja ki a szolgáltató nevét, „e-mail”, „limits”, „update” vagy „logs”.';

  @override
  String get tryAgain => 'Próbáld újra';

  @override
  String get tryAgainIfThisKeepsHappening =>
      'Próbáld újra. Ha ez továbbra is megtörténik, futtassa a NeoAgent Doctort a számítógép futásidejének ellenőrzéséhez.';

  @override
  String get tryAgainInAMoment => 'Próbálja újra egy pillanat múlva.';

  @override
  String get tryAgainOrRunNeoagentDoctor =>
      'Próbálja újra, vagy futtassa a NeoAgent Doctor programot.';

  @override
  String get tryAnotherSearchConnectAMessaging =>
      'Próbálkozzon másik kereséssel, csatlakozzon egy üzenetküldő platformhoz, vagy adja meg kézzel a célazonosítót.';

  @override
  String turnAGroupOnIfArg1(Object? arg1) {
    return 'Kapcsolja be a csoportot, ha a $arg1 olyan üzeneteket is olvas, amelyek nem címkézik meg.';
  }

  @override
  String get turnOffComputer => 'Kapcsolja ki a számítógépet';

  @override
  String get turnOffOnlyForAMail =>
      'Csak önaláírt tanúsítvánnyal rendelkező levelezőszervernél kapcsolja ki.';

  @override
  String get turnOnIfSignalShouldKeep =>
      'Kapcsolja be, ha a Signal továbbra is keresi a bejövő csevegéseket.';

  @override
  String get turnTaking => 'fordulat vétel';

  @override
  String get turnTakingModel => 'Körbevevő modell';

  @override
  String get turnTakingOff => 'Felszállás';

  @override
  String turnedOffByArg1(Object? arg1) {
    return '$arg1 kikapcsolta';
  }

  @override
  String turnedOffByArg1WhoManages(Object? arg1) {
    return '$arg1, aki ezt a fiókot kezeli, kikapcsolta. ';
  }

  @override
  String turnedOffForYouByArg1(Object? arg1) {
    return 'A $arg1 kikapcsolta az Ön számára – csak ők módosíthatják';
  }

  @override
  String get turnedOffForYouSoYou =>
      'Ki van kapcsolva neked, így nem tudod kiadni';

  @override
  String get twitchChatOverIrc => 'Twitch chat IRC-n keresztül';

  @override
  String get twoFactorAuthentication => 'Kéttényezős hitelesítés';

  @override
  String get twoFactorChallengeExpired => 'kétfaktoros kihívás lejárt';

  @override
  String get twoFactorCode => 'kétfaktoros kód';

  @override
  String get twoFactorSignInCompletedBut =>
      'A kétlépcsős bejelentkezés befejeződött, de a NeoAgent nem tudta megtartani a böngésző munkamenetet. Kérjük, jelentkezzen be újra.';

  @override
  String get twoStepLoginOnlyIfEnabled =>
      'Kétlépcsős bejelentkezés (csak ha engedélyezve van)';

  @override
  String get type => 'Írja be';

  @override
  String typeArg1ToConfirm(Object? arg1) {
    return 'A megerősítéshez írja be a $arg1-t';
  }

  @override
  String get typeTextIsNotSupportedOn =>
      'típusú szöveg nem támogatott ezen a platformon.';

  @override
  String get typedInTheBrowser => 'Beírta a böngészőbe';

  @override
  String get typedText => 'Gépelt szöveg';

  @override
  String get uCreatedAtULastLogin => '       u.created_at, u.last_login,\n';

  @override
  String get unableToLocateAJavaRuntime =>
      'nem találja a java futtatókörnyezetet';

  @override
  String get unableToOpenTimeSettingsOn =>
      'Nem lehet megnyitni az időbeállításokat ezen a builden.';

  @override
  String get unableToOpenWiFiSettings =>
      'Nem lehet megnyitni a Wi-Fi-beállításokat ezen a builden.';

  @override
  String get unableToPersistTheSelectedDesktop =>
      'Nem lehet megőrizni a kiválasztott asztali képernyőt.';

  @override
  String get unclearWhoItWasFor => 'Nem világos, kinek szólt';

  @override
  String get undoneTypeYourUsernameToConfirm =>
      'visszavonva. A megerősítéshez írja be a felhasználónevét.';

  @override
  String get unknownAccount => 'Ismeretlen fiók';

  @override
  String get unknownAgent => 'Ismeretlen ügynök';

  @override
  String get unknownBrowser => 'Ismeretlen böngésző';

  @override
  String get unknownDevice => 'Ismeretlen eszköz';

  @override
  String get unknownError => 'ismeretlen hiba';

  @override
  String get unknownLocalComputerPermission =>
      'Ismeretlen helyi számítógép engedély.';

  @override
  String get unknownLocation => 'Ismeretlen hely';

  @override
  String get unknownSize => 'Ismeretlen méret';

  @override
  String get unlink => 'Leválasztás';

  @override
  String get unreadOnly => 'Csak olvasatlan';

  @override
  String get unsavedChanges => 'Nem mentett módosítások';

  @override
  String unsupportedDesktopCompanionCommandArg1(Object? arg1) {
    return 'Nem támogatott asztali kísérőparancs: $arg1';
  }

  @override
  String unsupportedMethodArg1(Object? arg1) {
    return 'Nem támogatott módszer: $arg1';
  }

  @override
  String get unusualSignInAlerts => 'Szokatlan bejelentkezési figyelmeztetések';

  @override
  String get updateCoreMemoryEntriesFromThe =>
      'Frissítse az alapvető memóriabejegyzéseket az importálásból.';

  @override
  String get updateNow => 'Frissítse most';

  @override
  String get updateSetup => 'Frissítse a beállítást';

  @override
  String get updateTheAccessListToAllow =>
      'Frissítse a hozzáférési listát a válaszok engedélyezéséhez.';

  @override
  String get updateTheServer2 => 'Frissítse a szervert';

  @override
  String get updateTheTimeZoneAutomaticallyFrom =>
      'Az időzóna automatikus frissítése a használt eszközről.';

  @override
  String updatedArg1(Object? arg1) {
    return 'frissített $arg1';
  }

  @override
  String get updates => 'Frissítések';

  @override
  String get updatesAreNotConfiguredForThis =>
      'A frissítések nincsenek konfigurálva ehhez a buildhez.';

  @override
  String get upgradeUpdateNowReleaseChannelStable =>
      'frissítés frissítés most csatornastabil béta kiadás';

  @override
  String get usageAnalytics => 'Használati elemzés';

  @override
  String get usageAndHealthSignalsThatHelp =>
      'Használati és állapotjelzések, amelyek segítenek megmagyarázni a jelenlegi futási viselkedést anélkül, hogy először a naplókba bújnának bele.';

  @override
  String usageFullyResetsInArg1(Object? arg1) {
    return 'A használat teljesen visszaáll a $arg1-ben';
  }

  @override
  String get usageLeaderboard => 'használati ranglista';

  @override
  String get usageLimits => 'Használat és korlátok';

  @override
  String get usageLimits2 => 'Használat és korlátok';

  @override
  String get use8CharactersLongerPassphrasesWork =>
      '8+ karaktert használjon. A hosszabb jelmondatok jól működnek.';

  @override
  String get useADateAndTimeFor =>
      'Használjon dátumot és időt, például 2026-07-03T09:00:00.';

  @override
  String get useANamePhoneNumberOr =>
      'Használjon nevet, telefonszámot vagy csevegési azonosítót.';

  @override
  String get useANeorecallUrlTheNeoagent =>
      'Használjon olyan NeoRecall URL-t, amelyet a NeoAgent szerver elérhet. A NeoAgent PUBLIC_URL címének is elérhetőnek kell lennie ebből a böngészőből az OAuth visszahíváshoz.';

  @override
  String get useANewPasswordWithAt =>
      'Használjon új, legalább 8 karakterből álló jelszót.';

  @override
  String get useANextcloudUrlTheNeoagent =>
      'Használjon egy Nextcloud URL-t, amelyet a NeoAgent szerver elérhet, például https://cloud.example.com.';

  @override
  String get useAPasswordWithAtLeast =>
      'Használjon legalább 8 karakterből álló jelszót.';

  @override
  String get useASecureConnectionTls =>
      'Biztonságos kapcsolat (TLS) használata';

  @override
  String get useAnAuthenticatorAppSuchAs =>
      'Használjon hitelesítő alkalmazást, például az Authy, 1Password vagy Google Authenticator alkalmazást.';

  @override
  String get useAtLeast1Vcpu => 'Használjon legalább 1 vCPU-t.';

  @override
  String get maxMemoryPerComputerMb =>
      'Maximális memória számítógépenként (MB)';

  @override
  String get maxVcpusPerComputer => 'Maximális vCPU számítógépenként';

  @override
  String atLeastArg1ComputersGetLess(Object? arg1) {
    return 'Legalább $arg1. A számítógépek kevesebbet kapnak, ha a gazdagép elfoglalt.';
  }

  @override
  String maxMemoryMustBeAtLeastArg1Mb(Object? arg1) {
    return 'A maximális memória legalább $arg1 MB legyen.';
  }

  @override
  String get useAtLeast8Characters => 'Használjon legalább 8 karaktert.';

  @override
  String get useDefault => 'Alapértelmezés használata';

  @override
  String get useDefaultChannel => 'Használja az alapértelmezett csatornát';

  @override
  String get useDefaultNeoagentWorkspace =>
      'Alapértelmezés használata (NeoAgent Workspace)';

  @override
  String get useFor => 'Használja';

  @override
  String get useManualDestination => 'Manuális célhely használata';

  @override
  String get useOrDoTheSameFor =>
      'használja, vagy tegye ugyanezt a csapattársaival.';

  @override
  String useSettingsDefaultArg1(Object? arg1) {
    return 'Alapértelmezett beállítások használata ($arg1)';
  }

  @override
  String get useTheServerOnThisComputer =>
      'Használja a szervert ezen a számítógépen';

  @override
  String get useTheseForContextIfA =>
      'Használja ezeket a kontextushoz. Ha egy helyi URI nem érhető el közvetlenül a szerverről, kérjen meg, hogy biztosítsam a fájlt egy elérhető munkaterületen keresztül.';

  @override
  String get useTlsFromTheStartOf =>
      'Használja a TLS-t a kapcsolat kezdetétől, általában a 465-ös porton.';

  @override
  String get useYourOwnApiKeyFor =>
      'Használja saját API-kulcsát egy szolgáltatóhoz, vagy csatlakoztasson egy egyéni kulcsot ';

  @override
  String get usedByEveryAccountOnThis =>
      'Ezen a kiszolgálón minden olyan fiók használja, amelyhez nincs kulcs ';

  @override
  String get usedToVerifyThatIncomingSlack =>
      'A bejövő Slack események valódiságának ellenőrzésére szolgál.';

  @override
  String get userSummary => 'Felhasználói összefoglaló';

  @override
  String get username => 'Felhasználónév';

  @override
  String get usernameOrEmail => 'Felhasználónév vagy email';

  @override
  String get usersPeopleSearchEmailUsernameAdmin =>
      'felhasználók keresnek e-mailben felhasználónév admin jelvény kezelt csapat';

  @override
  String get usesTheChatModelConfiguredIn =>
      'A Beállításokban konfigurált csevegési modellt használja';

  @override
  String get usingTheInstalledNeoagentRuntime =>
      'A telepített NeoAgent futtatókörnyezet használata';

  @override
  String get usuallyLooksLikeBotMatrixOrg =>
      'Általában úgy néz ki, mint @bot:matrix.org';

  @override
  String get validEmail => 'érvényes email';

  @override
  String get value => 'Érték';

  @override
  String get vaultLocked => 'A páncélszekrény zárva';

  @override
  String get vaultOperationFailed => 'A trezorművelet meghiúsult.';

  @override
  String get verification => 'Ellenőrzés';

  @override
  String verificationArg1(Object? arg1) {
    return 'Ellenőrzés: $arg1';
  }

  @override
  String verificationArg12(Object? arg1) {
    return 'ellenőrzés: $arg1';
  }

  @override
  String get verificationCompleted => 'Az ellenőrzés befejeződött.';

  @override
  String verificationStatusArg1(Object? arg1) {
    return 'Ellenőrzés állapota: $arg1';
  }

  @override
  String get verifiedTheResult => 'Ellenőrizte az eredményt';

  @override
  String get verifyingTheDownloadedRuntime =>
      'A letöltött futási környezet ellenőrzése';

  @override
  String get versionAndUptime => 'Verzió és üzemidő';

  @override
  String versionArg1IsInstalledButArg2(Object? arg1, Object? arg2) {
    return 'A $arg1 verzió telepítve van, de a $arg2 továbbra is fut.';
  }

  @override
  String get videoLinks => 'Videó linkek';

  @override
  String get viewDesktop => 'Asztal megtekintése';

  @override
  String get viewLastRun => 'Az utolsó futás megtekintése';

  @override
  String get viewLogs => 'Naplók megtekintése';

  @override
  String get vmImageMemoryCpuQemuRuntime => 'vm képmemória cpu qemu futásidejű';

  @override
  String get voice => 'Hang';

  @override
  String get voiceAssistant => 'Hang asszisztens';

  @override
  String get voiceCall => 'HANGHÍVÁS';

  @override
  String get voiceCall2 => 'Hanghívás';

  @override
  String get voiceCallGptLiveGeminiLive =>
      'hanghívás gpt-live gemini élő modell beszéd valós idejű';

  @override
  String get voiceNoteSpeechTranscriptionApiKey =>
      'hangjegyzet beszédátírás API-kulcs';

  @override
  String get voicePlaybackIsUnavailableOnThis =>
      'A hanglejátszás nem érhető el ezen az eszközön.';

  @override
  String get voiceReplyModel => 'Hangos válasz modell';

  @override
  String get waitingForApproval => 'Jóváhagyásra vár: ';

  @override
  String get waitingForCode => 'Kódra várva';

  @override
  String get waitingForInput => 'Bemenetre vár';

  @override
  String get waitingForServerOrFlutterLog =>
      'Várakozás a szerver vagy a Flutter napló kimenetére…';

  @override
  String get waitingForTaskEvents => 'Várakozás a feladat eseményeire...';

  @override
  String get waitingForYou => 'vár rád';

  @override
  String wantedAReplyFromArg1(Object? arg1) {
    return 'Választ akartam kapni a következőtől: $arg1';
  }

  @override
  String wantsToTalkWithYouArg1(Object? arg1) {
    return 'Beszélni szeretne veled · ${arg1}s';
  }

  @override
  String get weak => 'Gyenge';

  @override
  String get weatherCalendarAndPrioritiesBeforeYour =>
      'Időjárás, naptár és prioritások a nap kezdete előtt.';

  @override
  String get weatherEvent => 'Időjárás esemény';

  @override
  String get web => 'Web';

  @override
  String get webBrowser => 'Webböngésző';

  @override
  String get webSearchApiKey => 'webes kereső API kulcs';

  @override
  String get webhookOrRestChannelPosting =>
      'Webhook vagy REST csatorna közzététele';

  @override
  String get webhookSecret => 'Webhook titka';

  @override
  String get webhookUrlCopied => 'Webhook URL másolva';

  @override
  String get weekdays => 'Hétköznapokon';

  @override
  String get weekdays0730 => 'Hétköznap · 07:30';

  @override
  String get weekdays1800 => 'Hétköznap · 18:00';

  @override
  String get weekly => 'Hetente';

  @override
  String weeklyLimitArg1(Object? arg1) {
    return 'Heti limit $arg1';
  }

  @override
  String get weeklyLimitTokens => 'Heti limit (tokenek)';

  @override
  String get weeklyReview => 'Heti áttekintés';

  @override
  String get weeklyUsage => 'Heti használat';

  @override
  String weightArg1Records(Object? arg1) {
    return 'Súly $arg1 rekordok';
  }

  @override
  String get welcomeToNeoagent => 'ÜDVÖZÖLJÜK A NEOAGENTBEN';

  @override
  String get welcomeToNeoagent2 => 'Üdvözöljük a\nNeoAgentben';

  @override
  String get whatAreYouAdding => 'mit adsz hozzá?';

  @override
  String get whatIsOnTomorrow => 'Mi lesz holnap?';

  @override
  String get whatShouldNeoagentLearn => 'Mit kell tanulnia a NeoAgentnek?';

  @override
  String get whatShouldWeBuild => 'Mit építsünk?';

  @override
  String get whatYouAndNeoagentSayAppears =>
      'Amit Ön és a NeoAgent mond, az megjelenik itt és a chatben.';

  @override
  String get whatsappPersonalMessageReceived =>
      'WhatsApp személyes üzenet érkezett';

  @override
  String get whenYouChooseApprovedOnlyAdd =>
      'Ha a Csak jóváhagyott lehetőséget választja, adjon hozzá személyeket vagy csoportokat alább.';

  @override
  String get whereCreatedAtDatetimeNow30 =>
      'WHERE created_at >= datetime(\'\'now\'\', \'\'-30 days\'\')\n';

  @override
  String get whereRStatusFailed => 'WHERE r.status = \'\'failed\'\'\n';

  @override
  String get whereSRevokedAtIsNull => 'WHERE s.revoked_at IS NULL\n';

  @override
  String get whereThisAgentShouldSendReplies =>
      'Ahová ennek az ügynöknek el kell küldenie a válaszokat.';

  @override
  String get whoCanMessage => 'Ki tud üzenetet küldeni';

  @override
  String whoCanMessageOnArg1(Object? arg1) {
    return 'Ki tud üzenetet küldeni a $arg1-n';
  }

  @override
  String whoCanSendArg1AOne(Object? arg1) {
    return 'Ki küldhet egy-egy üzenetet a $arg1 számára.';
  }

  @override
  String whoCanTalkToArg1In(Object? arg1) {
    return 'Ki tud beszélni a $arg1-vel egy csoportban, csatornán vagy szobában.';
  }

  @override
  String get whoManagesWhom => 'Ki irányít kit';

  @override
  String get whoeverAcceptsALinkJoinsYour =>
      'Aki elfogad egy linket, az csak a hozzá tartozó eszközökkel csatlakozik a csapatához ';

  @override
  String get wholeGroup => 'Az egész csoport';

  @override
  String get wholeGroups => 'Egész csoportok';

  @override
  String whyArg1RepliedOrStayedQuiet(Object? arg1, Object? arg2) {
    return 'Miért válaszolt vagy maradt csendben a $arg1 a $arg2 csoportokban?';
  }

  @override
  String get windowsApp => 'Windows alkalmazás';

  @override
  String get windowsNt => 'windows nt';

  @override
  String get workAccount => 'Munkahelyi fiók';

  @override
  String get workOnAProjectWithNeoagent =>
      'Dolgozzon egy projekten a NeoAgent segítségével';

  @override
  String workflowArg1(Object? arg1) {
    return 'Munkafolyamat: $arg1';
  }

  @override
  String workingInArg1OnTheCloud(Object? arg1) {
    return '$arg1 munkavégzés a felhőalapú számítógépen. A NeoAgent beolvassa és szerkeszti a fájlokat, és parancsokat és böngészőt is futtathat.';
  }

  @override
  String workingInTheBackgroundArg1(Object? arg1) {
    return 'A háttérben dolgozik: $arg1';
  }

  @override
  String get workspaceConfigurationAndAccountSecurityIn =>
      'Munkaterület-konfiguráció és fiókbiztonság egy helyen.';

  @override
  String get workspaceFiles => 'Munkaterület fájlok';

  @override
  String get workspaceModelsAndDiagnosticsControls =>
      'Munkaterület, modellek és diagnosztikai vezérlők.';

  @override
  String get workspaceOverrideMustBeAnAbsolute =>
      'A munkaterület felülbírálásának abszolút elérési útnak kell lennie.';

  @override
  String wroteArg1(Object? arg1) {
    return '$arg1-t írt';
  }

  @override
  String get xaiOauth => 'xAI (OAuth)';

  @override
  String get xmlhttprequestError => 'xmlhttprequest hiba';

  @override
  String get yesterday => 'tegnap';

  @override
  String get youAreInControl => 'Te irányítod';

  @override
  String get youCanFollowAlongOnThe => 'Az asztalon követheti.';

  @override
  String get youCanLeaveATeamAt =>
      'Bármikor elhagyhatja a csapatot; ismét a saját beállításaid érvényesülnek.';

  @override
  String get youCanLeaveAtAnyTime => 'Bármikor távozhat a Csapat oldaláról.';

  @override
  String get youDecideWhichToolsYourAgent =>
      'Ön döntheti el, hogy az ügynöke mely eszközöket használhatja a Beállítások › alatt ';

  @override
  String get youDonTManageAnyoneYet =>
      'Még nem irányítasz senkit. Hozzon létre egy meghívó linket alább, és ';

  @override
  String get youHaveUnsavedSettingsWhatWould =>
      'Nem mentett beállításai vannak. mit szeretnél csinálni?';

  @override
  String get youReOnYourOwnYou =>
      'Ön egyedül van: Ön dönti el, milyen eszközöket használhat az ügynöke. Ha ';

  @override
  String get yourAccountAndUsageOnA =>
      'fiókja -- és a használat egy olyan modellen, amelyet a saját kulcsa támogat ';

  @override
  String get yourAccountHasBeenDeleted => 'Fiókját törölték.';

  @override
  String get yourAgentWillBeAllowed => 'Ügynöke a következőket engedélyezi:';

  @override
  String get yourAppsAndFilesAreSaved =>
      'Az alkalmazásai és fájljai mentésre kerülnek.';

  @override
  String get yourAppsAndFilesRemainSaved =>
      'Alkalmazásai és fájljai mentve maradnak.';

  @override
  String yourArg1Key(Object? arg1) {
    return 'Az Ön $arg1 kulcsa';
  }

  @override
  String get yourAssistantLayerForCaptureContext =>
      'A segédréteg a rögzítéshez, a kontextushoz és a műveletekhez.';

  @override
  String get yourComputerIsAsleep => 'A számítógép alszik';

  @override
  String get yourComputerIsOff => 'A számítógép ki van kapcsolva';

  @override
  String get yourComputerIsReady => 'A számítógép készen áll';

  @override
  String get yourCurrentPasswordIsIncorrect =>
      'A jelenlegi jelszava helytelen.';

  @override
  String get yourData => 'Az Ön adatai';

  @override
  String get yourDesktopIsReady => 'Az asztal készen áll';

  @override
  String get yourLinuxComputer => 'Az Ön Linux számítógépe';

  @override
  String get yourLocationIsNeverTrackedContinuously =>
      'Az Ön tartózkodási helyét soha nem követjük folyamatosan, és soha nem tároljuk a szervereinken. Csak helyileg használjuk, hogy összevessük az aktív rutinjaival.';

  @override
  String get yourManager => 'a menedzsere';

  @override
  String get yourMattermostSiteUrlIfYou =>
      'Az Ön Mattermost webhelyének URL-címe, ha a REST API-t használja.';

  @override
  String get yourSessionExpiredOrWasNot =>
      'A munkamenet lejárt, vagy a böngésző nem őrizte meg. Kérjük, jelentkezzen be újra.';

  @override
  String get yourSessionExpiredPleaseSignIn =>
      'A munkamenet lejárt. Kérjük, jelentkezzen be újra.';

  @override
  String get yourUsernameOrPasswordIsIncorrect =>
      'A felhasználónév vagy a jelszó helytelen.';

  @override
  String get yubikeyMacbookTouchId => 'YubiKey, MacBook Touch ID,…';

  @override
  String get yubikeyOtp => 'YubiKey OTP';

  @override
  String get zaloPersonal => 'Zalo Personal';

  @override
  String get sectionOverview => 'Áttekintés';

  @override
  String get sectionDiagnostics => 'Diagnosztika';

  @override
  String get sectionVolume => 'kötet';

  @override
  String get sectionSession => 'Munkamenet';

  @override
  String get sectionDeliverable => 'Szállítható';

  @override
  String get theLocalRuntimeHasNotWrittenA =>
      'A helyi futási környezet még nem írt naplófájlt.';

  @override
  String get thisComputer => 'Ezt a számítógépet';

  @override
  String get betaInstallsTheNewestPrereleaseBackendExpect =>
      'A béta telepíti a legújabb kiadás előtti háttérprogramot. Durva élekre számítsanak.';

  @override
  String get copiedFinalResponse => 'Végső válasz másolva';

  @override
  String get theFinalResponseAppearsHereWhenThe =>
      'A végső válasz itt jelenik meg, amikor a futás befejeződik.';

  @override
  String get waitingForTheFirstStep => 'Az első lépésre várva…';

  @override
  String get loadingPrompt => 'Prompt betöltése…';

  @override
  String get noFinalResponseWasCapturedForThis =>
      'Erre a futtatásra nem érkezett végső válasz.';

  @override
  String get readyToSignIn => 'Készen áll a bejelentkezésre';

  @override
  String get sendASteeringUpdateOrNextUp =>
      'Kormányzási frissítés vagy következő megjegyzés küldése az aktuális futáshoz...';

  @override
  String get noNetworkConnectionNeoagentWillReconnectWhen =>
      'Nincs hálózati kapcsolat. A NeoAgent újracsatlakozik, amikor az eszköz újra online lesz.';

  @override
  String get appliedTheLatestSteeringUpdateToThe =>
      'A legújabb kormányzási frissítést alkalmazta az aktuális futáshoz.';

  @override
  String get preparingThePrivateVoiceSession =>
      'A privát hangos munkamenet előkészítése…';

  @override
  String get preparingYourComputer => 'A számítógép előkészítése';

  @override
  String get neoagentIsDownloadingAndPreparingTheSecure =>
      'A NeoAgent letölti és előkészíti a biztonságos Linux rendszert. Ez csak az első alkalommal történik meg.';

  @override
  String get moreFreeSpaceIsNeeded => 'Több szabad területre van szükség';

  @override
  String get freeSomeDiskSpaceOnTheNeoagent =>
      'Szabadítson fel lemezterületet a NeoAgent gazdagépen, majd próbálja újra. Meglévő számítógépes adatai biztonságban vannak.';

  @override
  String get androidReady => 'Android készen áll';

  @override
  String get startingAndroid2 => 'Android indítása…';

  @override
  String get androidStopped => 'Android leállt';

  @override
  String get theFirstStartDownloadsTheAndroidSdk =>
      'Az első indításkor letöltődik az Android SDK és a rendszerkép, ami több percig is eltarthat.';

  @override
  String get androidIsStopped => 'Az Android leállt';

  @override
  String get startTheManagedAndroidEnvironmentWhenYou =>
      'Indítsa el a felügyelt Android-környezetet, amikor szüksége van rá.';

  @override
  String get letNeoagentWorkOnThisComputer =>
      'Hagyja, hogy a NeoAgent működjön ezen a számítógépen';

  @override
  String get firstTimeSetupIsInProgress => 'Az első beállítás folyamatban van.';

  @override
  String get neoagentCanUseTheAccessYouAllow =>
      'A NeoAgent használhatja az Ön által engedélyezett hozzáférést.';

  @override
  String get freeSomeHostStorageAndTryAgain =>
      'Szabadítson fel néhány gazdagép-tárhelyet, és próbálja újra.';

  @override
  String get startWhenYouWantNeoagentToHelp =>
      'Kezdje el, amikor azt szeretné, hogy a NeoAgent segítsen itt.';

  @override
  String get systemPermissionMissing => 'Hiányzik a rendszerengedély';

  @override
  String get connectingThisDevice => 'Az eszköz csatlakoztatása';

  @override
  String get theSecureLocalConnectionIsBeingEstablished =>
      'A biztonságos helyi kapcsolat létrehozása folyamatban van.';

  @override
  String get recordingYourDemonstration => 'A bemutató rögzítése';

  @override
  String get noErrorsInTheRecentLog => 'Nincs hiba a legutóbbi naplóban.';

  @override
  String get loadingAccounts => 'Fiókok betöltése…';

  @override
  String get neverSignedIn => 'Soha nem jelentkezett be';

  @override
  String get emptyUsesTheServerDefault =>
      'Az üres a kiszolgáló alapértelmezett értékét használja.';

  @override
  String get followTheSelectedSession => 'Kövesse a kiválasztott munkamenetet';

  @override
  String get planModeInspectsOnlySwitchToAgent =>
      'Tervezési mód csak ellenőrzi. Váltson ügynök módba, hogy a NeoAgent szerkeszthesse a fájlokat.';

  @override
  String get requiredToAddOrChangeYourAccount =>
      'A fiók e-mail-címének hozzáadásához vagy módosításához szükséges.';

  @override
  String get confirmNewPassword => 'Erősítse meg az új jelszót';

  @override
  String get passwordChanged => 'Jelszó megváltozott.';

  @override
  String get thisRequestHasAlreadyBeenUsed => 'Ezt a kérést már felhasználták.';

  @override
  String get thisRequestHasExpiredAskTheOther =>
      'Ez a kérelem lejárt. Kérje meg a másik eszközt, hogy generáljon új kódot.';

  @override
  String get startQuickstart => 'Indítsa el a Gyorsindítást';

  @override
  String get createYourAccount => 'Hozd létre a fiókodat';

  @override
  String get showWorkAsSummaries => 'Munka megjelenítése összefoglalóként';

  @override
  String get tokensUsedByTheLatestRun =>
      'A legutóbbi futtatás során használt tokenek';

  @override
  String get listedTheWorkspaceRoot => 'Felsorolta a munkaterület gyökerét';

  @override
  String get addAnMcpServerOrInstallA =>
      'A kezdéshez adjon hozzá egy MCP-kiszolgálót, vagy telepítsen egy készséget.';

  @override
  String get setUp => 'Állítsa be';

  @override
  String get leaveBlankToKeepTheStoredValue =>
      'Hagyja üresen a tárolt érték megtartásához';

  @override
  String get thisRemovesTheAddressForEveryAccount =>
      'Ezzel eltávolítja a kiszolgálón lévő összes fiók címét.';

  @override
  String get justTalkYouCanInterruptAtAny =>
      'Csak beszélj. Bármikor megszakíthatja. Koppintson a némításhoz.';

  @override
  String get tapAgainWhenYouAreDone => 'Koppintson újra, ha végzett.';

  @override
  String get workingOnATaskInTheBackground => 'Feladaton dolgozik a háttérben.';

  @override
  String get speechToSpeechWithTheSameMemory =>
      'Beszédről beszédre ugyanaz a memória, eszközök és csevegési előzmények, mint a NeoAgent.';

  @override
  String get checkLink => 'Ellenőrizze a linket';

  @override
  String get yourAgentWillNotBeAllowedAny =>
      'Ügynöke nem használhatja az ellenőrzött eszközöket.';

  @override
  String get notYoursToChange => 'Nem a tiéd változtatni';

  @override
  String get setByYou => 'Ön által beállított';

  @override
  String get noTools => 'Nincsenek szerszámok';

  @override
  String get untitledLink => 'Névtelen link';

  @override
  String get stopsWorkingAfterOnePersonRedeemsIt =>
      'Leáll, miután egy személy beváltja.';

  @override
  String get theOperator => 'Az operátor';

  @override
  String get smartSelectorOn => 'Intelligens választó bekapcsolva';

  @override
  String get startASessionToBegin => 'A kezdéshez indítson el egy munkamenetet';

  @override
  String get steerTheActiveRun => 'Irányítsd az aktív futást…';

  @override
  String get describeWhatToPlan => 'Írd le, mit tervezz…';

  @override
  String get stopDictation => 'Hagyd abba a diktálást';

  @override
  String get messagesSteerTheCurrentRunSendStop =>
      'Az üzenetek irányítják az aktuális futást · ⌘↵ küldés · ⌘. állj meg';

  @override
  String get planModeInspectsOnlyNothingIsChanged =>
      'Tervezési mód csak ellenőrzi; semmi sem változik, amíg nem implementálja a · ⌘↵ küldést';

  @override
  String get agentEditsTheWorkspacePlanOnlyInspects =>
      'Az ügynök szerkeszti a munkaterületet. Tervezzen csak ellenőrzéseket.';

  @override
  String get defaultModel => 'Alapértelmezett modell';

  @override
  String get openingScanner => 'Szkenner megnyitása...';

  @override
  String get theAgentCanUseThisSkill =>
      'Az ügynök használhatja ezt a képességet.';

  @override
  String get allSelected => 'Minden kiválasztva';

  @override
  String get addCoreMemoryEntry => 'Adja hozzá az alapvető memóriabejegyzést';

  @override
  String get channelId => 'Csatornaazonosító';

  @override
  String get aiCreatedAndUnspecifiedTasksUseThe =>
      'A mesterséges intelligencia által létrehozott és nem meghatározott rutinok az aktuális alapértelmezett értékeket használják.';

  @override
  String get waitingForRunEvents => 'Várjuk a futó eseményeket...';

  @override
  String get hideSteps => 'Lépések elrejtése';

  @override
  String get commitTheActiveLiveCapture => 'Végezze el az aktív élő rögzítést';

  @override
  String get stopCaptureAndSubmit => 'Állítsa le a rögzítést és küldje el';

  @override
  String get clickTheMicToStartSpeaking =>
      'A beszéd megkezdéséhez kattintson a mikrofonra';

  @override
  String get connectACustomEndpoint => 'Csatlakoztasson egy egyéni végpontot';

  @override
  String get hostedProvider => 'hosztolt szolgáltató.';

  @override
  String get muted => ' • elnémítva';

  @override
  String get addWhoCanMessage => 'Adja hozzá, hogy ki tud üzenetet küldeni';

  @override
  String get joinsGroupConversations =>
      'Csatlakozik a csoportos beszélgetésekhez';

  @override
  String get label1PersonOrGroupAdded => '1 személy vagy csoport hozzáadva';

  @override
  String get inProgress => 'Folyamatban';

  @override
  String get taskTrigger => 'Rutinindító';

  @override
  String get bearerToken => 'Bemutató jelző';

  @override
  String get bearerToken2 => 'Tartó zseton';

  @override
  String get notRecorded => 'Nem rögzítették';

  @override
  String get neverUsed => 'Soha nem használt';

  @override
  String get linkedRecently => 'Nemrég linkelve';

  @override
  String get notUsedYet => 'Még nem használt';

  @override
  String get oneOrMoreAccountsExpiredReconnectTo =>
      'Egy vagy több fiók lejárt. Csatlakozzon újra a hozzáférés visszaállításához. Ha ez továbbra is megtörténik, előfordulhat, hogy a Google Cloud OAuth alkalmazás Tesztelési módban van – tegye közzé a Google Cloud Console éles verziójában, hogy hosszú élettartamú tokeneket kapjon.';

  @override
  String get vaultConnectedAndAvailableAfterRestart =>
      'Vault csatlakoztatva és újraindítás után elérhető';

  @override
  String get vaultConnectedForThisSession =>
      'Széf csatlakoztatva ehhez a munkamenethez';

  @override
  String get connectAnotherAccount => 'Csatlakoztasson egy másik fiókot';

  @override
  String get pasteReplacementLongLivedAccessToken =>
      'Illessze be a csere hosszú élettartamú hozzáférési tokent';

  @override
  String get updateInstance => 'Példány frissítése';

  @override
  String get pasteAReplacementToken => 'Illesszen be egy helyettesítő tokent';

  @override
  String get replaceAccount => 'Cserélje ki a fiókot';

  @override
  String get addAccount => 'Fiók hozzáadása lehetőségre';

  @override
  String get noSyncYet => 'Még nincs szinkronizálás';

  @override
  String get noNewData => 'Nincsenek új adatok';

  @override
  String get syncOnceToSeedYourBackend =>
      'Szinkronizáljon egyszer a háttérrendszer indításához.';

  @override
  String get lastWindowEndIsUnknown => 'Az utolsó ablak vége ismeretlen.';

  @override
  String get lastNonEmptySync => 'Utolsó, nem üres szinkronizálás';

  @override
  String get stopTranscribe => 'Leállítás és átírás';

  @override
  String get steeringMode => 'Kormányzási mód';

  @override
  String get noMessageText => 'Nincs üzenet szövege';

  @override
  String get reconnectingToServer => 'Újracsatlakozás a szerverhez…';

  @override
  String get signingIn => 'Bejelentkezés...';

  @override
  String get noGroupsFoundYet => 'Még nem található csoport';

  @override
  String get onForNewGroupsOnly => 'Csak az új csoportok számára';

  @override
  String get noGroupsInThisCategory =>
      'Nincsenek csoportok ebben a kategóriában';

  @override
  String get groupOrChannel => 'Csoport vagy csatorna';

  @override
  String get notesYouWriteToYourselfStartA =>
      'A magadnak írt jegyzetek futni kezdenek, és a válaszok ugyanabban a csevegésben landolnak. Az engedélyezési lista itt nem érvényes.';

  @override
  String get needToReply => 'Válaszolni kell';

  @override
  String get enter2faCode => 'Írja be a 2FA kódot';

  @override
  String get openYourAuthenticatorAppAndEnterThe =>
      'Nyissa meg a hitelesítő alkalmazást, és írja be az aktuális NeoAgent kódot.';

  @override
  String get alreadyHaveAnAccountSignIn => 'Már van fiókja? Jelentkezzen be';

  @override
  String get serverOnThisComputer => 'Szerver ezen a számítógépen';

  @override
  String get showQrCode => 'QR-kód megjelenítése';

  @override
  String get createAnotherNeoagentAccount =>
      'Hozzon létre egy másik NeoAgent fiókot.';

  @override
  String get canCoordinateDelegatedWork =>
      'Képes koordinálni a delegált munkát';

  @override
  String get theNeoagentRuntimeArchiveCouldNotBe =>
      'A NeoAgent futásidejű archívumot nem sikerült kibontani.';

  @override
  String get theNeoagentRuntimeArchiveCouldNotBe2 =>
      'A NeoAgent futásidejű archívuma nem olvasható.';

  @override
  String get theNeoagentRuntimeArchiveContainsAnUnsafe =>
      'A NeoAgent futásidejű archívuma nem biztonságos elérési utat tartalmaz.';

  @override
  String get theNeoagentRuntimeArchiveContainsAnUnsafe2 =>
      'A NeoAgent futásidejű archívuma nem biztonságos hivatkozást tartalmaz.';

  @override
  String get installingAppPackageOnThePhone =>
      'Alkalmazáscsomag telepítése a telefonra...';

  @override
  String get dragAndDropAApkOrApks =>
      'Húzzon ide egy .apk vagy .apks fájlt, vagy kattintson a böngészéshez.';

  @override
  String get releaseToInstallThisPackage => 'Engedje el a csomag telepítéséhez';

  @override
  String get theSecurityKeyCouldNotBeUsed =>
      'A biztonsági kulcs nem használható.';

  @override
  String get connecting => 'Csatlakozás…';

  @override
  String get changes => 'Változások';

  @override
  String get saving => 'Mentés...';

  @override
  String get earlier => 'Korábban';

  @override
  String get monthJan => 'jan';

  @override
  String get monthFeb => 'febr';

  @override
  String get monthMar => 'márc';

  @override
  String get monthApr => 'ápr';

  @override
  String get monthMay => 'május';

  @override
  String get monthJun => 'jún';

  @override
  String get monthJul => 'júl';

  @override
  String get monthAug => 'Aug';

  @override
  String get monthSep => 'szept';

  @override
  String get monthOct => 'okt';

  @override
  String get monthNov => 'nov';

  @override
  String get monthDec => 'dec';

  @override
  String get steeringWord => 'Kormányzás';

  @override
  String thisSwitchesTheBackendFromTheArg1(Object? arg1, Object? arg2) {
    return 'Ez átváltja a háttérrendszert a $arg1 csatornáról a $arg2 csatornára.';
  }

  @override
  String arg1CookiesImported(Object? arg1) {
    return '$arg1 cookie-k importálva';
  }

  @override
  String arg1SAgo(Object? arg1) {
    return '${arg1}s ezelőtt';
  }

  @override
  String queuedSteeringArg1(Object? arg1) {
    return 'Sorba állított kormányzás: $arg1';
  }

  @override
  String theWebAppCouldNotReachThe(Object? arg1) {
    return 'A webalkalmazás nem tudta elérni a NeoAgent háttérrendszert.\n\n$arg1';
  }

  @override
  String theBrowserBlockedARequiredRequestBecause(Object? arg1) {
    return 'A böngésző letiltott egy szükséges kérést a Tartalombiztonsági szabályzat miatt.\n\n$arg1';
  }

  @override
  String arg1Of4Allowed(Object? arg1) {
    return '$arg1/4 megengedett';
  }

  @override
  String arg1WorkThroughTheTaskAsYou(Object? arg1) {
    return '$arg1 · Végezze el a feladatot a szokásos módon.';
  }

  @override
  String changesArg1(Object? arg1) {
    return 'Változások · $arg1';
  }

  @override
  String thisDeviceArg12(Object? arg1) {
    return 'Ez az eszköz · $arg1';
  }

  @override
  String limitReachedArg1(Object? arg1) {
    return 'Elérte a határértéket$arg1';
  }

  @override
  String arg1RecoveryCodesAreStillAvailable(Object? arg1) {
    return 'A $arg1 helyreállítási kódok továbbra is rendelkezésre állnak.';
  }

  @override
  String securityKeyArg1(Object? arg1) {
    return '$arg1 biztonsági kulcs';
  }

  @override
  String arg1LastUsedArg2(Object? arg1, Object? arg2) {
    return '$arg1\nUtoljára használt: $arg2';
  }

  @override
  String workingInArg1OnThisDeviceNeoagent(Object? arg1) {
    return '$arg1-ben működik ezen az eszközön. A NeoAgent közvetlenül olvassa és szerkeszti a mappát, és parancsokat futtathat, alkalmazásokat nyithat meg és használhatja a képernyőt.';
  }

  @override
  String workedForArg1(Object? arg1) {
    return '$arg1-nél dolgozott';
  }

  @override
  String allowedByArg1(Object? arg1) {
    return '$arg1 engedélyezve';
  }

  @override
  String arg1InviteLinksFromArg2WereRevoked(Object? arg1, Object? arg2) {
    return 'A $arg2 $arg1 meghívó hivatkozásait visszavonták';
  }

  @override
  String addThePeopleAndGroupsArg1Should(Object? arg1) {
    return 'Adja hozzá azokat a személyeket és csoportokat, akikkel $arg1-nek beszélnie kell';
  }

  @override
  String addThePeopleAndGroupsArg1Is(Object? arg1) {
    return 'Adja hozzá azokat a személyeket és csoportokat, akikkel $arg1 beszélhet.';
  }

  @override
  String whereArg1Listens(Object? arg1) {
    return 'Ahol a $arg1 hallgat';
  }

  @override
  String arg1WatchesThesePlacesForMentionsAnyone(Object? arg1) {
    return 'A $arg1 figyeli ezeket a helyeket említésre. Itt bárki posztolhat, így az embereknek továbbra is saját jóváhagyásra van szükségük alább.';
  }

  @override
  String thesePeopleCanAskArg1WhereverThey(Object? arg1) {
    return 'Ezek az emberek bárhol kérdezhetik a $arg1-t, ahol megjelölik. A szerepek csak a fent felsorolt ​​helyeken számítanak.';
  }

  @override
  String onlyWhenArg1IsTagged(Object? arg1) {
    return 'Csak akkor, ha a $arg1 fel van címkézve';
  }

  @override
  String onForAllArg1Groups(Object? arg1) {
    return 'Be minden $arg1 csoporthoz';
  }

  @override
  String arg1StillOnlyHearsPeopleAndGroups(Object? arg1) {
    return 'A $arg1 továbbra is csak az Ön által jóváhagyott személyeket és csoportokat hallja. Ez csak lehetővé teszi, hogy $arg1 csatlakozzon a szokásos csevegéshez, nem csak a címkékhez és a válaszokhoz.';
  }

  @override
  String arg1StillOnlyHearsPeopleAndGroups2(Object? arg1) {
    return 'A $arg1 továbbra is csak az Ön által jóváhagyott személyeket és csoportokat hallja. Ez csak azt választja ki, hogy melyik csoporthoz csatlakozzon.';
  }

  @override
  String ifSomeoneTagsArg1OrRepliesArg1(Object? arg1) {
    return 'Ha valaki megcímkézi a $arg1-t vagy válaszol, a $arg1 mindig válaszol. Kapcsolja be, ha a $arg1 a szokásos csoportos csevegésben is bekapcsol.';
  }

  @override
  String newGroupsWillLetArg1JoinOrdinary(Object? arg1) {
    return 'Az új csoportok lehetővé teszik, hogy $arg1 csatlakozzon a jóváhagyott személyekkel folytatott szokásos csevegésekhez, amíg ki nem kapcsolja őket.';
  }

  @override
  String newGroupsWillLetArg1JoinOrdinary2(Object? arg1) {
    return 'Az új csoportok addig engedélyezik a $arg1 számára, hogy csatlakozzanak a szokásos csevegésekhez, amíg ki nem kapcsolja őket.';
  }

  @override
  String newGroupsStayQuietUnlessAnApproved(Object? arg1) {
    return 'Az új csoportok mindaddig csendben maradnak, amíg egy jóváhagyott személy fel nem címkézi a $arg1-t, amíg be nem kapcsolja őket.';
  }

  @override
  String onlyWhenAnApprovedPersonTagsArg1(Object? arg1) {
    return 'Csak akkor, ha egy jóváhagyott személy felcímkézi a $arg1-t, hacsak nem kapcsol be egy csoportot';
  }

  @override
  String onlyWhenArg1IsTaggedUnlessYou(Object? arg1) {
    return 'Csak akkor, ha a $arg1 meg van címkézve, hacsak nem kapcsol be egy csoportot';
  }

  @override
  String arg1OfArg2GroupsJoinOrdinaryChat(Object? arg1, Object? arg2) {
    return '$arg1 $arg2 csoport csatlakozik a szokásos csevegéshez jóváhagyott emberekkel';
  }

  @override
  String thisDoesNotApproveNewPeopleTags(Object? arg1) {
    return 'Ez nem hagyja jóvá az új embereket. A jóváhagyott személyek címkéi és válaszai mindig választ kapnak. Kapcsoljon be egy csoportot, ha a $arg1 is csatlakozna a szokásos csevegéshez.';
  }

  @override
  String thisDoesNotApproveNewPeopleTurn(Object? arg1) {
    return 'Ez nem hagyja jóvá az új embereket. Kapcsoljon be egy csoportot, ha a $arg1 csatlakozna a szokásos csevegéshez olyan emberekkel, akiket már jóváhagyott.';
  }

  @override
  String tagsAndRepliesAlwaysGetAResponse(Object? arg1) {
    return 'A címkék és a válaszok mindig választ kapnak. Kapcsoljon be egy csoportot, ha a $arg1 is csatlakozna a szokásos csevegéshez.';
  }

  @override
  String arg1JoinsOrdinaryChatWithApprovedPeople(Object? arg1) {
    return 'A $arg1 csatlakozik a jóváhagyott emberekkel folytatott szokásos csevegéshez';
  }

  @override
  String arg1CanJoinOrdinaryChat(Object? arg1) {
    return 'A $arg1 csatlakozhat a szokásos chathez';
  }

  @override
  String arg1OnlyRepliesWhenAnApprovedPerson(Object? arg1) {
    return 'A $arg1 csak akkor válaszol, ha egy jóváhagyott személy megcímkézi';
  }

  @override
  String nothingExtraIsNeededConnectToStart(Object? arg1) {
    return 'Semmi extra nem kell. Csatlakoztassa a $arg1 használatának megkezdéséhez.';
  }

  @override
  String refreshesInArg1S(Object? arg1) {
    return '$arg1-ben frissít';
  }

  @override
  String registerWithArg1(Object? arg1) {
    return 'Regisztráljon a $arg1-vel';
  }

  @override
  String noMemoriesLinkedToArg1(Object? arg1) {
    return 'Nincsenek „$arg1”-hez kapcsolt memória.';
  }

  @override
  String arg1Default2(Object? arg1) {
    return '$arg1 (alapértelmezett)';
  }

  @override
  String arg1OnlyJoinsTheGroupsAndChannels(Object? arg1) {
    return 'A $arg1 csak az alább hozzáadott csoportokhoz és csatornákhoz csatlakozik.';
  }

  @override
  String arg1IsRequiredToLocateNeoagentRuntime(Object? arg1) {
    return 'A $arg1 szükséges a NeoAgent futásidejű adatok megkereséséhez.';
  }

  @override
  String truncatedPreviewArg1BytesTotal(Object? arg1) {
    return '...[csonka előnézet, összesen $arg1 bájt]';
  }

  @override
  String artifactBoundedArg1BytesTotal(Object? arg1) {
    return '\n...[termékkorlátozott, összesen $arg1 bájt]...\n';
  }

  @override
  String inArg1(Object? arg1) {
    return ' $arg1-ben';
  }

  @override
  String get worldNews => 'Világhírek';

  @override
  String get runWhenNewWorldHeadlinesAppear =>
      'Futtasson, amikor új világcímek jelennek meg. A felszólítás eldönti, hogy értesítse-e Önt.';

  @override
  String get newsKeywordsOptional => 'Kulcsszavak (nem kötelező)';

  @override
  String get worldNewsSetup => 'Világhírek beállítása';

  @override
  String get connectWorldNewsWithGnews =>
      'Adjon hozzá egy GNews API-kulcsot (ingyenes csomag elérhető a gnews.io oldalon). Titkosítva tárolják, és a World News triggerek legfontosabb címsorainak lekérdezésére használják.';

  @override
  String get gnewsApiKey => 'GNews API kulcs';

  @override
  String get pasteReplacementGnewsApiKey =>
      'Illessze be a helyettesítő GNews API-kulcsot';

  @override
  String get leaveTheApiKeyEmptyToKeep =>
      'Hagyja üresen a kulcsot az aktuálisan tárolt kulcs megtartásához.';

  @override
  String get gnewsApiKeyIsRequired => 'GNews API-kulcs szükséges.';

  @override
  String get couldNotSaveWorldNewsSetup =>
      'Nem sikerült menteni a World News beállítását.';

  @override
  String get disconnectWorldNews => 'A World News lekapcsolása';

  @override
  String get thisRemovesTheGnewsApiKey =>
      'Ezzel eltávolítja a tárolt GNews API kulcsot. A World News triggerek leállnak, amíg újra nem ad hozzá egy kulcsot.';

  @override
  String get couldNotDisconnectWorldNews =>
      'Nem sikerült leválasztani a World News szolgáltatást.';

  @override
  String get systemOneModels => 'SystemOne modellek';

  @override
  String get systemOneAuto => 'Auto';

  @override
  String get systemOneAutoPicksTheBestAvailable =>
      'A legjobb elérhető SystemOne modellt választja';

  @override
  String get systemOneOffTheChatModelDecides =>
      'A chat modell hozza meg ezeket a döntéseket';

  @override
  String get systemOneModelsMakeTheBehindTheScenes =>
      'Döntési modellek, amelyek a másodperc töredéke alatt elindítják a színfalak mögötti hívásokat: csoportos csevegés és böngésző lépések. A chatmodell továbbra is minden választ ír.';

  @override
  String get systemOneDecidesWhenToSpeakWhileIt =>
      'A SystemOne modell dönti el, hogy mikor beszéljen, miközben be van kapcsolva; ez a modell a tartalék.';

  @override
  String arg1ScoredBySystemOne(Object? arg1) {
    return 'A $arg1 pontot a SystemOne szerezte';
  }

  @override
  String get systemOneScoredThisMessageDirectlyNo =>
      'A SystemOne közvetlenül értékelte ezt az üzenetet. Nem futott nyelvi modell.';

  @override
  String get systemOneUnavailable => 'A SystemOne nem érhető el';

  @override
  String get systemOneAdminAvailability =>
      'A döntési modellek ügynökei a Beállítások › Modellek alatt választhatnak. Az itt kikapcsolt modell elhagyja a választót, és az azt választó ügynökök visszaszállnak az Auto-ba. Bármelyik modell ki van kapcsolva, a szolgáltatók által később elindított SystemOne modellek is kikapcsolnak.';

  @override
  String get addATypesafeOrOpenrouterKey =>
      'Még nincsenek SystemOne modellek. Adjon hozzá egy TypeSafe- vagy OpenRouter-kulcsot a Szolgáltatók alatt, vagy húzzon le egy döntési modellt, például a nimble-t az Ollama 0.35-ös vagy újabb verziójában.';

  @override
  String get noSystemOneModelIsAvailableYet =>
      'Még nem érhető el SystemOne modell. Adjon hozzá egy TypeSafe- vagy OpenRouter-kulcsot a Beállítások › Modellek › Hozzon magával saját kulcsát, vagy válasszon döntési modellt, például a nimble in Ollama-ban.';

  @override
  String get systemoneDecisionModelsTypesafeOpenrouterOllama =>
      'systemone rendszer egy döntési modellek jev Typesafe openrouter ollama rendelkezésre állás engedélyezése letilt';

  @override
  String get chatModels => 'Chat modellek';

  @override
  String get disabled => 'Letiltva';

  @override
  String get enableShown => 'Megjelenített engedélyezése';

  @override
  String get disableShown => 'Letiltása látható';

  @override
  String get expandAll => 'Az összes kibontása';

  @override
  String get collapseAll => 'Az összes összecsukása';

  @override
  String arg1UnsavedChanges(Object? arg1) {
    return '$arg1 nem mentett módosítások';
  }

  @override
  String get settingsScopeAllAgents => 'Minden ügynök';

  @override
  String get settingsScopeAgent => 'Ez az ügynök';

  @override
  String get settingsScopeApp => 'App';

  @override
  String get settingsScopeAccountHint =>
      'Ugyanaz mindenhol, ahol bejelentkezik';

  @override
  String get settingsScopeAllAgentsHint => 'Megosztotta az összes ügynöke';

  @override
  String get settingsAppliesTo => 'A következőre vonatkozik';

  @override
  String get settingsSaving => 'Mentés…';

  @override
  String get settingsSavedAutomatically =>
      'A változtatások automatikusan mentésre kerülnek';

  @override
  String get settingsSearchHint => 'Keresés az összes beállításban';

  @override
  String get settingsPageProfile => 'Profil';

  @override
  String get settingsPageSecurity => 'Bejelentkezés és biztonság';

  @override
  String get settingsPageUsage => 'Használat';

  @override
  String get settingsPagePermissions => 'Engedélyek';

  @override
  String get settingsPageComputer => 'Számítógépek / Telefonok';

  @override
  String get settingsPageBehavior => 'Viselkedés';

  @override
  String get settingsPageSystem => 'Rendszer';

  @override
  String get settingsPagePlatforms => 'Platformok';

  @override
  String get settingsPageProfileDescription =>
      'Az Ön neve és e-mail címe, adatainak másolata és kijelentkezés.';

  @override
  String get settingsPageSecurityDescription =>
      'Jelszó, kétfaktoros hitelesítés, biztonsági kulcsok és bejelentkezési hely.';

  @override
  String get settingsPageUsageDescription =>
      'Korlátai és tokenköltései – mindez egy helyen.';

  @override
  String get settingsPageAgentsDescription =>
      'Hozzon létre ügynököket, és válassza ki, hogy melyik válaszol alapértelmezés szerint.';

  @override
  String get settingsPagePermissionsDescription =>
      'Mit tehetnek az ügynökei anélkül, hogy először megkérdeznék.';

  @override
  String get settingsPageComputerDescription =>
      'A számítógépek és telefonok, amelyeken az ügynökei dolgoznak, és a webhelyek, amelyeket az Ön nevében olvashatnak.';

  @override
  String get settingsPageModelsDescription =>
      'Az ügynök által használt modellek és az ezekért fizető API-kulcsok.';

  @override
  String get settingsPageBehaviorDescription =>
      'Hogyan beszél ez az ügynök, és hogyan olvassa el a csoportos csevegést.';

  @override
  String get settingsPageVoiceDescription =>
      'Élő hívások, diktálás és szóbeli válaszok ennek az ügynöknek.';

  @override
  String get settingsPageMessagingDescription =>
      'Hol érhetik el az emberek ezt az ügynököt, és hogyan viselkedik a chatekben.';

  @override
  String get settingsPageGeneralDescription =>
      'Megjelenés, nyelv, időzóna és az alkalmazás működése a háttérben.';

  @override
  String get settingsPageSystemDescription =>
      'Az ablak által használt kiszolgáló, a számítógépen lévő szerver és az alkalmazásfrissítések.';

  @override
  String get settingsYourAgents => 'Az ügynökei';

  @override
  String get settingsChatModel => 'Chat modell';

  @override
  String get settingsChatModelDescription => 'Válaszol az üzeneteidre.';

  @override
  String get settingsSubAgentModel => 'Al-ügynök modell';

  @override
  String get settingsSubAgentModelDescription =>
      'A feladat során átadott munkát futtatja.';

  @override
  String get settingsDefaultModels => 'Alapértelmezett modellek';

  @override
  String get settingsDefaultModelsDescription =>
      'Akkor használatos, amikor egy csevegés vagy rutin nem választja ki a saját modelljét.';

  @override
  String get settingsModelPool => 'Modell medence';

  @override
  String get settingsApiKeysDescription =>
      'Használja saját kulcsait vagy végpontját ehhez az ügynökhöz. A kulcsok titkosítva vannak, és soha többé nem jelennek meg.';

  @override
  String get settingsPersona => 'Persona';

  @override
  String get settingsFineTuning => 'Finomhangolás';

  @override
  String get settingsFineTuningDescription =>
      'Ritkán szükséges. Az alapértelmezett beállítások megfelelnek a legtöbb csevegésnek.';

  @override
  String get settingsShow => 'Megjelenítés';

  @override
  String get settingsHide => 'Elrejtés';

  @override
  String get settingsMinimumContribution => 'Minimális hozzájárulási érték';

  @override
  String get settingsBatchWindow => 'Szoba ablak';

  @override
  String get settingsBatchWindowDescription =>
      'Ennyit vár, hogy a gyors üzeneteket egyetlen fordulatként kezelje.';

  @override
  String get settingsHandsFree => 'Kihangosítva';

  @override
  String get settingsHandsFreeDescription =>
      'Beszéljen szabadon és szakítsa félbe bármikor.';

  @override
  String get settingsPushToTalkDescription =>
      'Tartsa a beszélgetéshez, engedje el a küldéshez.';

  @override
  String get settingsLiveVoice => 'Élő hang';

  @override
  String get settingsChannels => 'Csatornák';

  @override
  String get settingsGroupChats => 'Csoportos chatekben';

  @override
  String get settingsGroupChatsDescription =>
      'Hogyan viselkedik ez az ügynök csoportosan minden csatornán.';

  @override
  String get settingsGroupChatsDisabled =>
      'Ezek módosításához kapcsolja be a viselkedésmodulokat a Viselkedés részben.';

  @override
  String get settingsParticipationAutomatic => 'Automatikus';

  @override
  String get settingsParticipationMentionOnly => 'Csak említés';

  @override
  String get settingsParticipationAutomaticDescription =>
      'Olvassa a szobát, és csatlakozik, ha van valami hasznos hozzáfűznivalója.';

  @override
  String get settingsParticipationMentionOnlyDescription =>
      'Csak akkor válaszol, ha megemlítik vagy válaszolnak rá.';

  @override
  String get settingsParticipationAlwaysDescription =>
      'Minden üzenetre válaszol.';

  @override
  String get settingsDeliveryNaturalDescription =>
      'A hosszabb válaszokat rövid üzenetekre bontja, ahogyan azt egy személy tenné.';

  @override
  String get settingsDeliverySingleDescription =>
      'Minden választ egy üzenetként küld el.';

  @override
  String get settingsComputerStatus => 'Állapot';

  @override
  String get settingsTest => 'Teszt';

  @override
  String get settingsAppearance => 'Megjelenés';

  @override
  String get settingsTheme => 'téma';

  @override
  String get settingsThemeSystem => 'Rendszer';

  @override
  String get settingsThemeLight => 'Világos';

  @override
  String get settingsThemeDark => 'Sötét';

  @override
  String get settingsFestiveThemes => 'Festive themes';

  @override
  String get settingsFestiveThemesDescription =>
      'Show subtle seasonal effects during holidays and winter.';

  @override
  String get settingsCloseWindow => 'Amikor becsukod az ablakot';

  @override
  String get settingsCloseAsk => 'Kérdezz';

  @override
  String get settingsCloseKeepRunningDescription =>
      'A NeoAgent folyamatosan fut a háttérben, és elérhető marad.';

  @override
  String get settingsCloseQuitDescription => 'A NeoAgent teljesen kilép.';

  @override
  String get settingsPhoneTriggers => 'Telefon triggerek';

  @override
  String get settingsPhoneTriggersDescription =>
      'Jeleket küld a telefon az ügynökeinek, hogy a rutinok reagálhassanak rájuk.';

  @override
  String get settingsLocationTriggers => 'Helyszín kiváltók';

  @override
  String get settingsLocationTriggersDescription =>
      'Néhány percenként összeveti hozzávetőleges tartózkodási helyét a rutinjai által figyelt helyekkel.';

  @override
  String get settingsNotificationTriggers => 'Értesítési triggerek';

  @override
  String get settingsNotificationTriggersDescription =>
      'A telefonon lévő más alkalmazások értesítéseit továbbítja ügynökeinek.';

  @override
  String get settingsSetup => 'Beállítás';

  @override
  String get settingsOnboarding => 'Felvétel';

  @override
  String get settingsOnboardingDescription =>
      'Végezze el újra az első futási beállítást. Semmi sem veszett el, amit beállítottál.';

  @override
  String get settingsUsernameDescription =>
      'Bejelentkezéshez használt. Nem módosítható.';

  @override
  String get settingsExport => 'Exportálás';

  @override
  String get settingsSignOutDescription =>
      'Csak ezen az eszközön jelentkezik ki.';

  @override
  String get settingsDeleteAccountDescription =>
      'Törli fiókját, ügynökeit, memóriáját és beállításait. Ezt nem lehet visszavonni.';

  @override
  String get settingsTokenUsage => 'Token használat';

  @override
  String settingsSearchNoMatch(String query) {
    return 'Egy beállítás sem felel meg a „$query”-nek.';
  }

  @override
  String settingsSearchResultCount(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count találat',
    );
    return '$_temp0';
  }

  @override
  String get settingsAdvancedModels => 'Speciális modellbeállítások';

  @override
  String get settingsAdvancedModelsDescription =>
      'Választható. Modell rögzítése egyfajta munkához; minden alkalommal átveszi az irányítást, amikor az ügynök ezeket az eszközöket használja. Bármi, ami alapértelmezetten marad, a csevegési modellt követi.';

  @override
  String get settingsTaskModelDefault => 'Alapértelmezett';

  @override
  String get settingsTaskModelDefaultSubtitle => 'A chat modellt követi';

  @override
  String get settingsTaskModelCoding => 'Kódolás';

  @override
  String get settingsTaskModelCodingDescription =>
      'Kód írása, szerkesztése és hibakeresése.';

  @override
  String get settingsTaskModelComputerUse => 'Számítógép használat';

  @override
  String get settingsTaskModelComputerUseDescription =>
      'A böngésző és az asztal vezetése.';

  @override
  String get settingsTaskModelAndroidUse => 'Android használat';

  @override
  String get settingsTaskModelAndroidUseDescription =>
      'Alkalmazások kezelése Android-eszközön vagy emulátoron.';

  @override
  String get settingsTaskModelResearch => 'Kutatás';

  @override
  String get settingsTaskModelResearchDescription =>
      'Források keresése, olvasása, összegzése.';

  @override
  String get sandboxName => 'NeoRouter homokozó';

  @override
  String sandboxResources(String cpu, String memory) {
    return '$cpu CPU · $memory GB RAM';
  }

  @override
  String sandboxDeletedWhenIdle(int minutes) {
    return '$minutes perc tétlenség után törlődik';
  }

  @override
  String get sandboxStarting => 'Indítás…';

  @override
  String get sandboxFailed => 'Homokozóhiba';

  @override
  String get sandboxNotCreated => 'Az első paranccsal jön létre';

  @override
  String get sandboxOff =>
      'A homokozók ki vannak kapcsolva a NeoRouterben. Kapcsold be őket ott, az Extensions alatt.';

  @override
  String get sandboxNotAllowed =>
      'A NeoAgent kulcsa még nem használhat homokozókat. Engedélyezd őket a NeoAgentnek a NeoRouter API-kulcsok részében.';

  @override
  String get sandboxUnsupported =>
      'Ebben a NeoRouterben nincsenek homokozók. A használatukhoz frissítsd.';

  @override
  String get sandboxAvailable => 'Elérhető';

  @override
  String get sandboxAgentActive => 'Ügynök aktív';

  @override
  String get sandboxStopTitle => 'Leállítod a homokozót?';

  @override
  String get sandboxStopBody =>
      'Ez törli a homokozót és a fájljait. A következő parancs újat hoz létre.';

  @override
  String get sandboxSetUp => 'NeoRouter homokozó beállítása';

  @override
  String get sandboxNoScreen =>
      'A homokozók csak parancsokat és fájlokat futtatnak; nincs megjeleníthető képernyő.';

  @override
  String get endpointApiMode => 'API típusa';

  @override
  String get endpointApiModeAuto => 'Automatikus felismerés';

  @override
  String endpointConnected(int ms, int count) {
    return 'Csatlakozva $ms ms alatt · $count modell';
  }

  @override
  String endpointDetected(String mode) {
    return 'Felismerve: $mode';
  }

  @override
  String get endpointUseForNewChats => 'Használat új csevegésekhez';

  @override
  String get endpointUseForNewChatsHelp =>
      'Az új csevegések ezzel a modellel indulnak.';

  @override
  String get endpointAdvanced => 'Speciális';

  @override
  String get endpointContextWindow => 'Kontextusablak (tokenek)';

  @override
  String get endpointContextWindowHelp =>
      'Hagyd üresen a modell által jelzett érték használatához.';

  @override
  String get settingsBackgroundModelsDescription =>
      'Egy futás körüli munka. Alapértelmezés: a futás modellje.';

  @override
  String get settingsTaskModelCompaction => 'Kontextustömörítés';

  @override
  String get settingsTaskModelCompactionDescription =>
      'Hosszú beszélgetések összegzése, hogy beférjenek a kontextusablakba.';

  @override
  String get settingsTaskModelMemory => 'Memória';

  @override
  String get settingsTaskModelMemoryDescription =>
      'Annak kiszűrése, mit kell megjegyezni minden csevegés után.';

  @override
  String get settingsTaskModelVision => 'Látás';

  @override
  String get settingsTaskModelVisionDescription =>
      'Képek és képernyőképek leírása.';

  @override
  String get knowledgeGraphHint =>
      'A legtöbbet emlegetett entitások, fürtök szerint színezve. A vonalak olyan entitásokat kötnek össze, amelyek ugyanazokban a memóriákban jelennek meg. Koppintson az egyikre a hivatkozások és emlékek megtekintéséhez; húzással pásztázhat, összecsípheti vagy Ctrl/⌘-görgessen a nagyításhoz.';

  @override
  String get linkedEntities => 'Kapcsolt entitások';

  @override
  String get noLinkedEntities => 'Még nem kapcsolódik más entitásokhoz.';

  @override
  String mentionsArg1(int arg1) {
    return '$arg1 említi';
  }

  @override
  String get entityKindConcept => 'Koncepció';

  @override
  String get entityKindDomain => 'Domain';

  @override
  String get entityKindEmail => 'E-mail';

  @override
  String get entityKindLink => 'Link';

  @override
  String get entityKindFile => 'Fájl';

  @override
  String get entityKindAcronym => 'Betűszó';

  @override
  String get entityKindIdentifier => 'Azonosító';

  @override
  String get entityKindVersion => 'Verzió';

  @override
  String get openFullscreen => 'Teljes képernyő megnyitása';

  @override
  String get zoomIn => 'Nagyítás';

  @override
  String get zoomOut => 'Kicsinyítés';

  @override
  String get searchEntities => 'Keressen egy entitást';

  @override
  String get incomingCall => 'Bejövő hívás';

  @override
  String get answerCall => 'Válasz';

  @override
  String get callMeLater => 'Hívjon fel később';

  @override
  String get callingEllipsis => 'Hívás…';

  @override
  String get reconnectingCall => 'Újracsatlakozás';

  @override
  String get agentWorking => 'Dolgozik';

  @override
  String get micMuted => 'Elnémítva';

  @override
  String get speakerphone => 'Hangszóró';

  @override
  String get muteMic => 'Némítás';

  @override
  String get unmuteMic => 'Némítás feloldása';

  @override
  String get releaseToSend => 'Engedje el a küldéshez';

  @override
  String get callEnded => 'A hívás véget ért';

  @override
  String get openConversation => 'Nyissa meg a beszélgetést';

  @override
  String get callBack => 'Hívjon vissza';

  @override
  String get letCallsReachYou => 'Hagyja, hogy a hívások elérjék Önt';

  @override
  String get callPermissionsIntro =>
      'Az ügynökei felhívhatják. Ahhoz, hogy telefonhívásként csenghessen, miközben a NeoAgent a háttérben van, vagy telefonja le van zárva, ezekre van szüksége.';

  @override
  String get showOverOtherApps => 'Megjelenítés más alkalmazások felett';

  @override
  String get showOverOtherAppsDetail =>
      'Bárhol is legyen, előhozza a hívásképernyőt.';

  @override
  String get fullScreenCalls => 'Teljes képernyős hívások';

  @override
  String get fullScreenCallsDetail => 'Csörög a lezárási képernyő felett.';

  @override
  String get unrestrictedBattery => 'Korlátlan akkumulátor';

  @override
  String get unrestrictedBatteryDetail =>
      'Kapcsolatban tartja a NeoAgentet, így hívások érkeznek.';

  @override
  String get permissionAllowed => 'Engedélyezett';

  @override
  String get triggerSectionCalendar => 'Naptár';

  @override
  String get triggerSectionFiles => 'Fájlok és dokumentumok';

  @override
  String get triggerSectionHome => 'Otthon és média';

  @override
  String get triggerSectionDevices => 'Eszközök és helyek';

  @override
  String get triggerSectionTasks => 'Rutinok';

  @override
  String get messagingMemberJoined => 'Tag csatlakozott';

  @override
  String get runWhenSomeoneJoinsAServerOrGroup =>
      'Futtassa, ha valaki csatlakozik egy Discord-kiszolgálóhoz, Telegram- vagy WhatsApp-csoporthoz, Slack-csatornához vagy Mátrix-szobához.';

  @override
  String get messagingMemberLeft => 'Tag távozott';

  @override
  String get runWhenSomeoneLeavesAServerOrGroup =>
      'Futtassa, ha valaki elhagyja a Discord-kiszolgálót, a Telegram- vagy WhatsApp-csoportot, a Slack-csatornát vagy a Mátrix-szobát.';

  @override
  String get messagingReactionAdded => 'Reakció hozzáadva';

  @override
  String get runWhenSomeoneReactsInAPrivateChat =>
      'Futtassa, ha egy engedélyezett személy válaszol egy üzenetre egy privát csevegésben.';

  @override
  String get messagingPlatformDisconnected => 'Az üzenetküldés megszakadt';

  @override
  String get runWhenAMessagingConnectionNeedsYou =>
      'Futtassa, amikor az üzenetküldő kapcsolat leáll, és szüksége van Önre, például kijelentkezés után.';

  @override
  String get googleCalendarEventStarting => 'Google Naptár esemény indul';

  @override
  String get googleCalendarEventCreated => 'Google Naptár-esemény létrehozva';

  @override
  String get runWhenANewGoogleCalendarEventAppears =>
      'Futtatás, ha új esemény vagy meghívó jelenik meg.';

  @override
  String get outlookCalendarEventStarting =>
      'Az Outlook naptári esemény elindul';

  @override
  String get nextcloudCalendarEventStarting =>
      'A Nextcloud naptári esemény elindul';

  @override
  String get runMinutesBeforeEachEvent =>
      'Fuss meghatározott számú percet minden esemény előtt.';

  @override
  String get googleDriveFileAdded => 'Google Drive-fájl hozzáadva';

  @override
  String get runWhenAFileIsAddedToDrive =>
      'Futtassa, ha egy fájlt hozzáad a Drive-hoz vagy egy mappához.';

  @override
  String get googleSheetsRowAdded => 'Google Táblázatok sor hozzáadva';

  @override
  String get runWhenRowsAreAddedToASheet =>
      'Futtatás, amikor új sorok jelennek meg a munkalapon.';

  @override
  String get onedriveFileAdded => 'OneDrive-fájl hozzáadva';

  @override
  String get runWhenAFileIsAddedToOnedrive =>
      'Futtatás, amikor egy fájl hozzáadásra kerül egy OneDrive mappához.';

  @override
  String get nextcloudFileAdded => 'Nextcloud fájl hozzáadva';

  @override
  String get runWhenAFileIsAddedToNextcloud =>
      'Futtatás, ha egy fájl hozzáadásra kerül egy Nextcloud mappához.';

  @override
  String get nextcloudShareReceived => 'Önnel megosztott Nextcloud fájl';

  @override
  String get runWhenSomeoneSharesWithYouOnNextcloud =>
      'Futtassa, ha valaki megoszt Önnel egy fájlt vagy mappát.';

  @override
  String get notionItemAdded => 'Fogalomadatbázis-elem hozzáadva';

  @override
  String get runWhenAnItemIsAddedToANotionDatabase =>
      'Futtatás, amikor egy elemet hozzáadunk egy Notion adatbázishoz.';

  @override
  String get notionItemUpdated => 'Fogalomadatbázis-elem frissítve';

  @override
  String get runWhenANotionDatabaseItemChanges =>
      'Futtatás, amikor egy elem megváltozik a Notion adatbázisban.';

  @override
  String get trelloCardEnteredList => 'Trello kártya hozzáadva a listához';

  @override
  String get runWhenACardIsCreatedInOrMovedIntoAList =>
      'Futtatás, amikor egy kártya létrejön egy listában vagy áthelyezi egy listába.';

  @override
  String get figmaCommentAdded => 'Figma megjegyzés hozzáadva';

  @override
  String get runWhenSomeoneCommentsOnAFigmaFile =>
      'Futtassa, ha valaki megjegyzést fűz egy Figma-fájlhoz.';

  @override
  String get githubPrOpened => 'GitHub lekérési kérelem megnyitva';

  @override
  String get runWhenANewPullRequestIsOpened =>
      'Futtatás, amikor új lekérési kérelem nyílik meg egy lerakatban.';

  @override
  String get githubWorkflowRunFailed =>
      'A GitHub munkafolyamat futtatása nem sikerült';

  @override
  String get runWhenAGithubActionsRunFails =>
      'Futtassa, ha a GitHub Actions futtatása meghiúsul.';

  @override
  String get githubCommitPushed => 'A GitHub commit letoltva';

  @override
  String get runWhenNewCommitsReachABranch =>
      'Futtatás, amikor az új commit elér egy ágat.';

  @override
  String get mcpServerFailed => 'Az MCP szerver meghibásodott';

  @override
  String get runWhenAWorkingMcpServerFails =>
      'Futtassa, ha egy működő MCP-kiszolgáló meghibásodik, vagy be kell jelentkeznie.';

  @override
  String get homeAssistantStateChanged =>
      'Az Otthoni asszisztens állapota megváltozott';

  @override
  String get runWhenAHomeAssistantEntityChanges =>
      'Futtatás, amikor egy entitás megváltozik, elér egy állapotot vagy átlép egy értéket.';

  @override
  String get spotifyTrackChanged => 'A Spotify szám megváltozott';

  @override
  String get runWhenADifferentTrackStartsPlaying =>
      'Futtassa, ha egy másik szám lejátszása kezdődik.';

  @override
  String get neorecallDailySummaryReady =>
      'A NeoRecall napi összefoglalója készen áll';

  @override
  String get runWhenADaysSummaryIsFinal =>
      'Futtassa, amikor egy nap összefoglalója végleges.';

  @override
  String get neorecallConversationRecorded => 'NeoRecall beszélgetés rögzítve';

  @override
  String get runWhenARecordedConversationEnds =>
      'Futtassa, ha egy rögzített beszélgetés véget ér.';

  @override
  String get geofenceTrigger => 'Hely geokerítés';

  @override
  String get runWhenYourPhoneArrivesOrLeaves =>
      'Futtasson, amikor telefonja megérkezik egy helyre, vagy elhagyja azt. Helymeghatározást igényel a telefonon.';

  @override
  String get healthMetricRecorded => 'Az egészségügyi mutató rögzítve';

  @override
  String get runWhenAHealthReadingArrives =>
      'Futtatás, amikor szinkronizált állapotleolvasás érkezik, opcionálisan egy érték felett vagy alatt.';

  @override
  String get wearableConnectionChanged =>
      'Viselhető csatlakoztatva vagy leválasztva';

  @override
  String get runWhenYourWearableConnectsOrDisconnects =>
      'Futtassa, amikor a hordható eszköz csatlakozik vagy megszakad.';

  @override
  String get taskRunFinished => 'Egy másik rutin befejeződött';

  @override
  String get runWhenAnotherTaskFinishes =>
      'Futtatás egy másik rutin befejezése, sikere vagy sikertelensége után.';

  @override
  String get appPackageOptional => 'Alkalmazáscsomag (opcionális)';

  @override
  String get appPackageHelper => 'Például com.whatsapp';

  @override
  String get anyPlatform => 'Bármilyen platform';

  @override
  String get spaceIdOptional =>
      'Szerver-, csoport-, csatorna- vagy szobaazonosító (opcionális)';

  @override
  String get spaceIdHelper => 'Üres órák, amelyekben a bot van.';

  @override
  String get emojiOptional => 'Emoji (nem kötelező)';

  @override
  String get chatIdOptional => 'Csevegőazonosító (opcionális)';

  @override
  String get platformOptional => 'Platform (opcionális)';

  @override
  String get platformOptionalHelper => 'Például whatsapp. Üres órák minden.';

  @override
  String get minutesBefore => 'Percekkel azelőtt';

  @override
  String get calendarIdOptional => 'Naptárazonosító (opcionális)';

  @override
  String get calendarIdHelper => 'Az Üres az elsődleges naptárat használja.';

  @override
  String get invitesOnly => 'Csak meghívók másoktól';

  @override
  String get nextcloudCalendarPath => 'Naptár';

  @override
  String get nextcloudCalendarPathHelper =>
      'A neve a Nextcloud naptárlistájában, például személyes';

  @override
  String get folderIdOptionalHelperDrive => 'Az üres órák az egész Drive-ot.';

  @override
  String get folderIdOptionalHelperOnedrive =>
      'Az Empty figyeli a gyökérmappát.';

  @override
  String get driveFolderIdOptional => 'Mappaazonosító (opcionális)';

  @override
  String get spreadsheetId => 'Táblázatazonosító';

  @override
  String get sheetRange => 'Tartomány';

  @override
  String get sheetRangeHelper => 'A táblázat oszlopai, például Sheet1!A:E';

  @override
  String get folderPathOptional => 'Mappa elérési útja (opcionális)';

  @override
  String get folderPathHelper => 'Például Dokumentumok';

  @override
  String get notionDatabaseId => 'Adatbázis azonosító';

  @override
  String get trelloListId => 'Listaazonosító';

  @override
  String get figmaFileKey => 'Fájlkulcs';

  @override
  String get figmaFileKeyHelper =>
      'A fájl hivatkozásáról: figma.com/file/<kulcs>/…';

  @override
  String get githubRepository => 'Adattár';

  @override
  String get workflowOptional => 'Munkafolyamat (opcionális)';

  @override
  String get workflowHelper => 'Fájlnév, például ci.yml';

  @override
  String get branchOptional => 'Ága (nem kötelező)';

  @override
  String get branchHelper => 'Az üres az alapértelmezett ágat használja.';

  @override
  String get mcpServerIdOptional => 'MCP szerver azonosító (opcionális)';

  @override
  String get entityId => 'Entitásazonosító';

  @override
  String get entityIdHelper => 'Például binary_sensor.front_door';

  @override
  String get targetStateOptional => 'Célállapot (nem kötelező)';

  @override
  String get targetStateHelper => 'Például on';

  @override
  String get aboveOptional => 'Fent (nem kötelező)';

  @override
  String get belowOptional => 'lent (nem kötelező)';

  @override
  String get placeName => 'Helynév';

  @override
  String get latitude => 'Szélesség';

  @override
  String get longitude => 'Hosszúság';

  @override
  String get radiusMeters => 'Sugár méterben';

  @override
  String get geofenceTransition => 'Mikor';

  @override
  String get arriving => 'Megérkezés';

  @override
  String get leaving => 'Távozás';

  @override
  String get healthMetric => 'Egészségügyi mérőszám';

  @override
  String get healthMetricHelper => 'Például pulzusszám, lépések, súly';

  @override
  String get wearableTransition => 'Amikor a hordható';

  @override
  String get wearableConnects => 'Csatlakozik';

  @override
  String get wearableDisconnects => 'Lekapcsol';

  @override
  String get sourceTask => 'Rutin után';

  @override
  String get taskOutcome => 'Eredmény';

  @override
  String get anyOutcome => 'Bármilyen eredmény';

  @override
  String get succeeded => 'Sikerült';

  @override
  String fieldMissingOrInvalidArg1(Object? arg1) {
    return 'A $arg1 hiányzik vagy érvénytelen.';
  }

  @override
  String get triggerSectionMessaging => 'Üzenetküldés';

  @override
  String get triggerSectionDeveloper => 'Fejlesztő';

  @override
  String get triggerSectionMemory => 'Memória';

  @override
  String get triggerSectionNews => 'Hírek';

  @override
  String get triggerSectionSystem => 'Rendszer';

  @override
  String get searchTriggersHint =>
      'Keresési aktiválási szabályok, alkalmazások vagy események';

  @override
  String get noTriggersMatch => 'Egyetlen trigger sem felel meg a keresésnek.';

  @override
  String get triggerAccountMissing => 'Még nincs fiók';

  @override
  String get pickTriggerKeyboardHint =>
      'Az Enter kiválasztja az első eredményt';

  @override
  String triggerResultCountArg1(Object? arg1) {
    return '$arg1 triggerek';
  }

  @override
  String get addFromSkillsSh => 'Add hozzá a skill.sh-ből';

  @override
  String get skillsShHint =>
      'Keressen fent a skillek kereséséhez a skill.sh oldalon, vagy illesszen be egy skill.sh hivatkozást vagy egy „npx skill add” parancsot.';

  @override
  String get noSkillsShMatches =>
      'Egyetlen skill.sh-készség sem felel meg ennek a keresésnek.';

  @override
  String get installingSkill => 'Telepítés…';

  @override
  String skillsShInstallsArg1(Object? arg1) {
    return 'A $arg1 telepítése';
  }

  @override
  String get authVerify => 'Ellenőrizze';

  @override
  String get authCreateAccount => 'Hozzon létre fiókot';

  @override
  String get authNewInviteLink => 'Új meghívó link';

  @override
  String get authShowPassword => 'Jelszó megjelenítése';

  @override
  String get authHidePassword => 'Jelszó elrejtése';

  @override
  String get authPasswordWillBeRejected => 'túl gyenge, elutasításra kerül';

  @override
  String get authUsernameTooShort =>
      'A felhasználóneveknek legalább 3 karakterből kell állniuk.';

  @override
  String get authUsernameTaken => 'Ez a felhasználónév már foglalt.';

  @override
  String get authSignupsClosed =>
      'A regisztráció le van zárva ezen a szerveren. Kérjen fiókot az admintól.';

  @override
  String authInsecureTransportArg1(Object? arg1) {
    return 'Ez a szerver csak HTTPS-en keresztüli bejelentkezést fogad el. Nyissa meg inkább a $arg1-t.';
  }

  @override
  String get authInsecureTransport =>
      'Ez a szerver csak HTTPS-en keresztüli bejelentkezést fogad el. Csatlakozzon hozzá https:// címmel.';

  @override
  String get authAccountNotFound => 'Ez a fiók már nem létezik.';

  @override
  String get authQrRateLimited =>
      'Túl sok QR-bejelentkezési kérelem. Várjon egy kicsit, majd frissítse a kódot.';

  @override
  String get authForgotPasswordAskAdmin =>
      'Elfelejtette jelszavát? Kérje meg a szerver adminisztrátorát, hogy állítsa vissza az Adminisztrálás → Felhasználók menüpontban.';

  @override
  String get authChangeServer => 'Szerver módosítása';

  @override
  String authSigningInToArg1(Object? arg1) {
    return 'Bejelentkezés a $arg1-be';
  }

  @override
  String get authNotANeoagentServer =>
      'Ez a cím nem válaszol úgy, mint egy NeoAgent szerver. Ellenőrizze az URL-t, és próbálja újra.';

  @override
  String authSecureConnectionFailedArg1(Object? arg1) {
    return 'Nem sikerült biztonságos (HTTPS) kapcsolatot nyitni a $arg1-hez.';
  }

  @override
  String authNoHttpsOrHttpArg1(Object? arg1) {
    return 'Nem sikerült elérni a $arg1-t HTTPS-en keresztül, és a sima HTTP sem válaszolt. Ellenőrizze a címet és a portot.';
  }

  @override
  String get adminResetPassword => 'Jelszó visszaállítása';

  @override
  String adminResetPasswordForArg1(Object? arg1) {
    return 'Állítsa vissza a $arg1 jelszavát';
  }

  @override
  String adminResetPasswordBodyArg1(Object? arg1) {
    return 'Válasszon új jelszót a $arg1 számára. A rendszer minden eszközről kijelentkezteti őket, és újra bejelentkezik ezzel a jelszóval.';
  }

  @override
  String get adminNewPassword => 'Új jelszó';

  @override
  String get adminSetPassword => 'Jelszó beállítása';

  @override
  String get authMissingFields => 'Töltsön ki minden szükséges mezőt.';

  @override
  String adminAuditPasswordResetArg1Arg2(Object? arg1, Object? arg2) {
    return 'A $arg1 visszaállítja a $arg2 jelszavát';
  }

  @override
  String get adminPasswordUpdated =>
      'Jelszó frissítve; a felhasználó mindenhol ki volt jelentkezve.';

  @override
  String get authSignInTitle => 'Jelentkezzen be a NeoAgentbe';

  @override
  String get authSignInSubtitle =>
      'Olvassa be telefonjával, vagy használja jelszavát.';

  @override
  String get authOrUsePassword => 'vagy használja a jelszavát';

  @override
  String get qrLoginWaitingTitle => 'Jóváhagyás a telefonon';

  @override
  String get qrLoginWaitingBody =>
      'A telefon beszkennelte a kódot. A bejelentkezés befejezéséhez erősítse meg ott a bejelentkezést.';

  @override
  String get qrLoginSigningInOn => 'Bejelentkezés';

  @override
  String get qrLoginLocation => 'Helyszín';

  @override
  String get qrLoginWaitingForApproval => 'Jóváhagyásra vár';

  @override
  String get qrLoginCancelAndUsePassword => 'Mégse, és használjon jelszót';

  @override
  String get qrLoginDeclinedOnPhone =>
      'A telefonján a bejelentkezést elutasították. Olvassa be az új kódot, és próbálja újra.';

  @override
  String get signupKey => 'Regisztrációs kulcs';

  @override
  String get signupKeyStepSubtitle =>
      'Ezen a szerveren az új fiókokhoz regisztrációs kulcs kell. Adja meg a rendszergazdától kapott kulcsot.';

  @override
  String get signupKeyChange => 'Módosítás';

  @override
  String get signupKeyRequiredError => 'Adja meg a regisztrációs kulcsát.';

  @override
  String get signupKeyInvalidError =>
      'Ez a regisztrációs kulcs érvénytelen. Ellenőrizze, és próbálja újra.';

  @override
  String get signupKeyUsedError =>
      'Ezt a regisztrációs kulcsot már felhasználták. Kérjen újat egy rendszergazdától.';

  @override
  String get adminRequireSignupKey => 'Regisztrációs kulcs megkövetelése';

  @override
  String get adminRequireSignupKeyHint =>
      'Az új fiókokhoz egyszer használatos kulcs kell egy rendszergazdától. Kikapcsolva bárki regisztrálhat, aki eléri ezt a szervert. Az első fiókhoz soha nem kell kulcs.';

  @override
  String get adminSignupKeyRequiredNotice =>
      'Az új fiókokhoz mostantól regisztrációs kulcs kell.';

  @override
  String get adminSignupOpenNotice => 'Mostantól bárki regisztrálhat.';

  @override
  String get signupKeys => 'Regisztrációs kulcsok';

  @override
  String get signupKeysDescription =>
      'Egyszer használatos kulcsok a regisztrációhoz, amíg kulcs szükséges. Minden kulcs pontosan egy fiókot hoz létre.';

  @override
  String get signupKeysNew => 'Új kulcsok';

  @override
  String signupKeysFilterUnused(int count) {
    return 'Fel nem használt · $count';
  }

  @override
  String signupKeysFilterUsed(int count) {
    return 'Felhasznált · $count';
  }

  @override
  String signupKeysFilterRevoked(int count) {
    return 'Visszavont · $count';
  }

  @override
  String signupKeysFilterAll(int count) {
    return 'Összes · $count';
  }

  @override
  String get signupKeyStatusUnused => 'Fel nem használt';

  @override
  String get signupKeyStatusUsed => 'Felhasznált';

  @override
  String get signupKeyStatusRevoked => 'Visszavont';

  @override
  String get signupKeysExport => 'Exportálás .txt-be';

  @override
  String get signupKeysCopied => 'Kulcsok másolva';

  @override
  String get signupKeyCopied => 'Kulcs másolva';

  @override
  String get signupKeysEmpty => 'Ebben a listában nincsenek kulcsok.';

  @override
  String signupKeyCreatedArg1(String arg1) {
    return 'Létrehozva: $arg1';
  }

  @override
  String signupKeyUsedByArg1Arg2(String arg1, String arg2) {
    return 'Felhasználta: $arg1, $arg2';
  }

  @override
  String signupKeyUsedByDeletedArg1(String arg1) {
    return 'Felhasználva $arg1 napon egy azóta törölt fiók által';
  }

  @override
  String get signupKeyRevokeTitle => 'Visszavonja ezt a kulcsot?';

  @override
  String get signupKeyRevokeMessage =>
      'Senki sem tud majd regisztrálni vele. Ez nem vonható vissza.';

  @override
  String get signupKeyRevoked => 'Kulcs visszavonva.';

  @override
  String signupKeysShowMore(int count) {
    return 'Még $count megjelenítése';
  }

  @override
  String get signupKeysCreateTitle => 'Regisztrációs kulcsok létrehozása';

  @override
  String get signupKeysCount => 'Kulcsok száma';

  @override
  String get signupKeysCountHelper => '1 és 500 között';

  @override
  String get signupKeysCountInvalid => 'Adjon meg egy számot 1 és 500 között.';

  @override
  String get signupKeysLabel => 'Címke (nem kötelező)';

  @override
  String get signupKeysLabelHint => 'pl. Tavaszi béta tesztelők';

  @override
  String signupKeysCreateAction(int count) {
    return 'Létrehozás ($count)';
  }

  @override
  String signupKeysReady(int count) {
    return 'Elkészült kulcsok: $count';
  }

  @override
  String get signupKeysReadyHint =>
      'Minden kulcsot csak egy személynek adjon át. A fel nem használt kulcsok a listában maradnak, így később újra másolhatja vagy exportálhatja őket.';

  @override
  String get signupKeysSaveDialogTitle => 'Regisztrációs kulcsok mentése';

  @override
  String get signupKeysExported => 'Kulcsok exportálva.';

  @override
  String auditSignupKeysCreated(String actor, int count) {
    return '$actor regisztrációs kulcsokat hozott létre ($count)';
  }

  @override
  String auditSignupKeyRevoked(String actor) {
    return '$actor visszavont egy regisztrációs kulcsot';
  }

  @override
  String get providerChooseUsername => 'Válassz felhasználónevet';

  @override
  String get providerChooseUsernameBody =>
      'Válassz egy szabad felhasználónevet a fiók létrehozásának befejezéséhez.';

  @override
  String get dataSharingTitle => 'Használati adatok megosztása';

  @override
  String get dataSharingDescription =>
      'Segíts a szerver üzemeltetőinek jobbá tenni. Azt osztja meg, hogyan használod a NeoAgentet, soha nem azt, amit írsz vagy tárolsz.';

  @override
  String dataSharingSince(String date) {
    return 'Megosztva ekkortól: $date.';
  }

  @override
  String get dataSharingWhatsShared => 'Mi kerül megosztásra';

  @override
  String get dataSharingIncluded => 'Megosztva';

  @override
  String get dataSharingExcluded => 'Soha nincs megosztva';

  @override
  String get dataSharingIncludedDevice => 'Eszköztípus és alkalmazásverzió';

  @override
  String get dataSharingIncludedLocale =>
      'Az alkalmazás nyelve és az időzóna régiója, például Európa';

  @override
  String get dataSharingIncludedFeatures =>
      'Mely funkciókat állítottad be, például rutinokat, skilleket és integrációkat';

  @override
  String get dataSharingIncludedRuns =>
      'Mely eszközöket és modelleket használnak a futtatásaid, időtartammal és tokenszámmal';

  @override
  String get dataSharingIncludedActivity =>
      'Mikor használod a NeoAgentet, a hét napja és óra szerint';

  @override
  String get dataSharingExcludedContent => 'Üzenetek, promptok és válaszok';

  @override
  String get dataSharingExcludedRuns =>
      'Futtatások címei, eszközök bemenetei és eredményei';

  @override
  String get dataSharingExcludedFiles =>
      'Fájlok, emlékek és minden más, amit tárolsz';

  @override
  String get dataSharingExcludedIdentity =>
      'A neved, e-mail-címed, IP-címed és helyzeted';

  @override
  String get dataSharingExcludedAccounts =>
      'A fiókok, amelyekkel integrációkat kapcsolsz össze';

  @override
  String get dataSharingPooledNote =>
      'Az adminisztrátorok csak az összes megosztó összesített adatait látják, soha nem téged külön. Bármikor kikapcsolhatod, és azonnal kikerülsz az összesítésből.';

  @override
  String get dataSharingConfirmTitle => 'Megosztod a használati adatokat?';

  @override
  String get dataSharingConfirmAction => 'Megosztás';

  @override
  String get sharedUsageTitle => 'Megosztott használat';

  @override
  String sharedUsageParticipants(int sharing, int total) {
    return 'Használati adatokat megosztó fiókok: $sharing / $total. Csak összesítések, tartalom nélkül.';
  }

  @override
  String get sharedUsageEmpty =>
      'Még senki sem oszt meg használati adatokat. Bekapcsolható itt: Beállítások, Profil, Az Ön adatai.';

  @override
  String get sharedUsageRuns => 'Megosztott futtatások';

  @override
  String get sharedUsageAvgDuration => 'Átl. időtartam';

  @override
  String get sharedUsageCompletedRuns => 'Befejezett futtatások';

  @override
  String get sharedUsageStepsPerRun => 'Lépések futtatásonként';

  @override
  String get sharedUsageDevices => 'Készülékek';

  @override
  String get sharedUsageAppVersions => 'Alkalmazásverziók';

  @override
  String get sharedUsageLanguages => 'Nyelvek';

  @override
  String get sharedUsageRegions => 'Régiók';

  @override
  String get sharedUsageFeatures => 'Funkcióhasználat';

  @override
  String get sharedUsageFeaturesDescription =>
      'A megosztó fiókok aránya, amelyek beállították.';

  @override
  String get sharedUsageTools => 'Eszközök';

  @override
  String sharedUsageToolsDescription(String range) {
    return 'Leggyakrabban hívott eszközök ($range).';
  }

  @override
  String sharedUsageToolCalls(String calls) {
    return 'Hívások: $calls';
  }

  @override
  String sharedUsageToolFailures(int percent) {
    return 'Sikertelen: $percent%';
  }

  @override
  String get sharedUsageIntegrations => 'Integrációk';

  @override
  String get sharedUsageMessaging => 'Üzenetküldő csatornák';

  @override
  String get sharedUsageTriggers => 'Hogyan indulnak a futtatások';

  @override
  String get sharedUsageActivity => 'Mikor használják';

  @override
  String get sharedUsageActivityDescription =>
      'Futtatások a hét napja és óra szerint, UTC.';

  @override
  String get sharedUsageModels => 'Modellteljesítmény';

  @override
  String sharedUsageModelDetail(String latency, int cached, String cost) {
    return 'átl. $latency · $cached% gyorsítótárból · $cost';
  }

  @override
  String sharedUsageAccounts(int count) {
    return 'Fiókok: $count';
  }

  @override
  String get sharedUsageNoData => 'Ebben az időszakban nincs adat.';

  @override
  String get sharedUsageNotReported => 'Még nincs jelentve';

  @override
  String get sharedUsageFeatureAgents => 'Több mint egy ügynök';

  @override
  String get sharedUsageFeatureTasks => 'Rutinok';

  @override
  String get sharedUsageFeatureSkills => 'Skillek';

  @override
  String get sharedUsageFeatureMcp => 'MCP-szerverek';

  @override
  String get sharedUsageFeatureIntegrations => 'Integrációk';

  @override
  String get sharedUsageFeatureMessaging => 'Üzenetküldő csatornák';

  @override
  String get sharedUsageFeatureMemory => 'Memória';

  @override
  String get sharedUsageSearchKeywords =>
      'opt-in adatmegosztás telemetria készülékek funkciók eszközök modellek aktivitás';

  @override
  String get yourOAuthApp => 'Saját OAuth-alkalmazásod';

  @override
  String oauthAppSetupTitle(String provider) {
    return 'Saját $provider OAuth-alkalmazásod';
  }

  @override
  String oauthAppSetupIntro(String provider) {
    return 'Ezen a szerveren nincs globális $provider-alkalmazás, ezért egy saját magad által regisztrált OAuth-alkalmazással csatlakozol. A klienstitok titkosítva tárolódik, és többé nem jelenik meg.';
  }

  @override
  String get oauthAppStepCreate => '1. Hozd létre az alkalmazást';

  @override
  String get openDeveloperConsole => 'Fejlesztői konzol megnyitása';

  @override
  String get oauthAppStepCallback => '2. Regisztráld ezt a visszahívási URL-t';

  @override
  String get callbackUrlCopied => 'Visszahívási URL másolva';

  @override
  String get oauthAppScopes => 'Engedélyezendő hatókörök';

  @override
  String get scopesCopied => 'Hatókörök másolva';

  @override
  String get oauthAppStepCredentials =>
      '3. Illeszd be az alkalmazás hitelesítő adatait';

  @override
  String get couldNotSaveOAuthApp =>
      'Az OAuth-alkalmazást nem sikerült menteni.';

  @override
  String removeOAuthAppTitle(String provider) {
    return 'Eltávolítod a(z) $provider-alkalmazásodat?';
  }

  @override
  String get removeOAuthAppBody =>
      'A csatlakoztatott fiókok a listában maradnak, de nem működnek, amíg újra nem adsz hozzá alkalmazást.';

  @override
  String get globalIntegrationConfiguration =>
      'Globális integrációs beállítások';

  @override
  String get globalIntegrationConfigurationDescription =>
      'Opcionális, az egész szerverre érvényes OAuth-alkalmazások. Ha egy integrációnak van ilyen, minden fiók azt használja, és nem adhat hozzá sajátot. Hagyd üresen az integrációt, és minden felhasználó saját alkalmazást állít be. A titkok csak írhatók: hagyd üresen a tárolt érték megtartásához.';

  @override
  String get globalStatus => 'Globális';

  @override
  String get perUserStatus => 'Felhasználónként';

  @override
  String get phoneSyncGuidance =>
      'Oszd meg a telefon naptárait és névjegyeit az ügynököddel. Minden, már a telefonon lévő fiókkal működik.';

  @override
  String get phoneSyncElsewhereGuidance =>
      'Nyisd meg a NeoAgentet a telefonon, és ott kapcsold be a megosztást. Az ügynököd ezután látja a telefon összes fiókjának naptárait és névjegyeit.';

  @override
  String get manageOnThisPhone => 'Kezelés ezen a telefonon';

  @override
  String get setUpOnThisPhone => 'Beállítás ezen a telefonon';

  @override
  String get setUpOnPhone => 'Beállítás a telefonodon';

  @override
  String emailConnectedArg1(String email) {
    return '$email csatlakoztatva';
  }

  @override
  String get couldNotConnectEmail => 'A fiókot nem sikerült csatlakoztatni.';

  @override
  String get emailSetupTitle => 'E-mail és naptár csatlakoztatása';

  @override
  String get emailChecking => 'Postafiók ellenőrzése…';

  @override
  String get emailSetupIntro =>
      'Használj alkalmazásjelszót a levelezőszolgáltatódtól. Fejlesztői konzol nélkül, pár perc alatt kész.';

  @override
  String emailOpenArg1(String provider) {
    return '$provider megnyitása';
  }

  @override
  String get emailStepServers => '1. Add meg a szervereket';

  @override
  String get emailStepPassword => '1. Hozz létre alkalmazásjelszót';

  @override
  String emailOpenPasswordPageArg1(String provider) {
    return '$provider alkalmazásjelszavainak megnyitása';
  }

  @override
  String get emailStepSignIn => '2. Bejelentkezés';

  @override
  String get appPassword => 'Alkalmazásjelszó';

  @override
  String get appPasswordHelper =>
      'A szóközök nem számítanak. A NeoAgent titkosítva tárolja.';

  @override
  String get emailUsernameOptional => 'Felhasználónév, ha nem az e-mail-címed';

  @override
  String get emailIncludeCalendar => 'Naptár is';

  @override
  String get emailIncludeContacts => 'Névjegyek is';

  @override
  String get imapServer => 'IMAP-szerver';

  @override
  String get smtpServer => 'SMTP-szerver';

  @override
  String get caldavUrlOptional => 'CalDAV URL (nem kötelező)';

  @override
  String get carddavUrlOptional => 'CardDAV URL (nem kötelező)';

  @override
  String get alternativeEmail =>
      'Csatlakoztasd a postafiókot alkalmazásjelszóval, vagy a naptárat az iCal-hivatkozásával. Pár perc alatt kész.';

  @override
  String get alternativePhone =>
      'Oszd meg a telefonon már meglévő naptárat és névjegyeket a NeoAgent alkalmazással.';

  @override
  String get alternativePhoneElsewhere =>
      'Oszd meg a telefonon már meglévő naptárat és névjegyeket. Állítsd be a telefonos NeoAgent alkalmazásban.';

  @override
  String get skipTheDeveloperConsole => 'Fejlesztői konzol nélkül';

  @override
  String get phoneSyncPromptTitle => 'Láthatja az ügynököd a naptáradat?';

  @override
  String get phoneSyncPromptBody =>
      'Oszd meg a telefon naptárait és névjegyeit, hogy az ügynököd a napodhoz igazodva tervezhessen. Bármikor módosíthatod: Eszközök › Integrációk.';

  @override
  String get phoneSyncTitle =>
      'A telefon naptárának és névjegyeinek megosztása';

  @override
  String get phoneSyncIntro =>
      'Az ügynököd látja a telefon összes fiókjának naptárait és névjegyeit. Nincs fejlesztői konzol, nincs külön bejelentkezés.';

  @override
  String get phoneSyncPointAccounts =>
      'Működik a telefonon lévő Google-, Outlook-, iCloud- és Exchange-fiókokkal.';

  @override
  String get phoneSyncPointPrivate =>
      'Csak a NeoAgent-szervereddel osztod meg, amely titkosítva tárolja.';

  @override
  String get phoneSyncPointWrites =>
      'Az ügynök által hozzáadott eseményeket ez a telefon hozza létre, és a szokásos módon szinkronizálódnak.';

  @override
  String get phoneSyncCalendarHint =>
      'Események 30 nappal ezelőttől 90 nappal előre';

  @override
  String get phoneSyncContacts => 'Névjegyek';

  @override
  String get phoneSyncContactsHint => 'Nevek, e-mail-címek és telefonszámok';

  @override
  String get phoneAlarmTrigger => 'Telefonriasztás';

  @override
  String get phoneAlarmTriggerHint =>
      'Futtatás a következő megosztott Android-riasztáskor, nagyjából egy percen belül. A módosítások a telefon szinkronizálásakor érkeznek meg a szerverre.';

  @override
  String get phoneSyncOtherAgent =>
      'Ez a telefon egy másik ügynökkel oszt meg. Az itteni megosztás áthelyezi ehhez az ügynökhöz.';

  @override
  String get phoneSyncDenied =>
      'A NeoAgent még nem fér hozzá. Engedélyezd a Beállításokban, majd gyere vissza.';

  @override
  String get openPhoneSettings => 'Beállítások megnyitása';

  @override
  String get phoneSyncShare => 'Megosztás a NeoAgenttel';

  @override
  String get phoneSyncStop => 'Megosztás leállítása';

  @override
  String get phoneSyncWaiting => 'Várakozás az első szinkronizálásra…';

  @override
  String phoneSyncLastSyncedArg1(String time) {
    return 'Utoljára szinkronizálva: $time';
  }

  @override
  String get calendarLink => 'Naptárhivatkozás';

  @override
  String get calendarLinkHelper =>
      'A naptár iCal-címe. Bárki, aki ismeri, olvashatja a naptárt, ezért tartsd titokban.';

  @override
  String get calendarLinkName => 'Név (nem kötelező)';

  @override
  String get calendarLinkAdded => 'Naptár hozzáadva';

  @override
  String get toolsApps => 'Alkalmazások';

  @override
  String get reconnect => 'Újracsatlakozás';

  @override
  String get reconnectNeeded => 'Újracsatlakozás szükséges';

  @override
  String get mixedAccess => 'Vegyes hozzáférés';

  @override
  String disconnectAccountTitle(String account) {
    return 'Leválasztod: $account?';
  }

  @override
  String disconnectAccountBody(String apps) {
    return 'Az ügynök ezen a fiókon keresztül elveszíti a hozzáférést ehhez: $apps.';
  }

  @override
  String get neoRouterServerDescription =>
      'Csatlakoztasd egyszer a NeoRoutered, és minden itteni fiók azt használja a lent bekapcsolt feladatokhoz.';

  @override
  String get neoRouterUserDescription =>
      'A lent bekapcsolt feladatokhoz a saját NeoRouter-fiókodat használd a szerver szolgáltatói helyett.';

  @override
  String get neoRouterAddress => 'NeoRouter címe';

  @override
  String get neoRouterConnect => 'NeoRouter csatlakoztatása';

  @override
  String neoRouterWaitingArg1(Object? arg1) {
    return 'Hagyd jóvá a NeoAgentet a NeoRouterben. Ott a(z) $arg1 kód látható.';
  }

  @override
  String get neoRouterOpenAgain => 'Újra megnyitás';

  @override
  String neoRouterConnectedArg1(Object? arg1) {
    return 'Csatlakoztatva: $arg1';
  }

  @override
  String get neoRouterUnreachable => 'A NeoRouter most nem érhető el.';

  @override
  String get neoRouterDisconnect => 'Leválasztás';

  @override
  String get neoRouterDisconnectBody =>
      'A NeoAgent többé nem használja ezt a NeoRoutert. A kulcsot is vond vissza a NeoRouter API-kulcsok részében.';

  @override
  String get neoRouterServerInUse =>
      'Ez a szerver már mindenkinek NeoRoutert használ. Csatlakoztasd a saját NeoRouter-fiókodat saját modellekhez és kerethez.';

  @override
  String get neoRouterConnected => 'A NeoRouter csatlakoztatva.';

  @override
  String get neoRouterRoleChat => 'Csevegés és képfelismerés';

  @override
  String get neoRouterRoleSystemOne => 'System One döntések';

  @override
  String get neoRouterRoleTranscription => 'Beszédből szöveg';

  @override
  String get neoRouterRoleSpeech => 'Szövegfelolvasás';

  @override
  String get voiceTextToSpeech => 'Szövegfelolvasás';

  @override
  String get voiceTtsAutoNeoRouter => 'Automatikus (NeoRouter)';

  @override
  String get neoRouterRoleLive => 'Élő hang';

  @override
  String get neoRouterRoleEmbeddings => 'Keresés a memóriában';

  @override
  String get neoRouterRoleImages => 'Képek készítése';

  @override
  String get neoRouterRoleSearch => 'Webes keresés';

  @override
  String neoRouterModelCountArg1(Object? arg1) {
    return 'Elérhető a NeoRouteredben: $arg1';
  }

  @override
  String get neoRouterNoModels => 'A NeoRouteredben még nincs semmi.';

  @override
  String get neoRouterPicksModels =>
      'A NeoRouter minden kéréshez maga választ modellt, ezért ez a készlet nincs használatban.';

  @override
  String neoRouterNotAllowedArg1(Object? arg1) {
    return 'A NeoRouteredben: $arg1, de a NeoAgent kulcsa még nem használhatja őket (pl. a fizetőseket). Engedélyezd őket a NeoAgentnek a NeoRouter API-kulcsok részében.';
  }

  @override
  String get neoRouterNoDecisionModels =>
      'Döntési modellek kellenek, például a Jev. A biztonsági osztályozók nem válaszolnak ezekre a kérdésekre.';

  @override
  String get voiceLiveNoProvider =>
      'Nincs beállítva élő hang szolgáltató. Adj meg OpenAI- vagy Google AI-kulcsot, vagy csatlakoztass egy NeoRoutert a Modellek → Hozd a saját kulcsodat.';

  @override
  String get voiceSttAutoNeoRouter =>
      'Automatikus (a modellt a NeoRouter választja)';

  @override
  String get voiceNotOffered => 'Már nem érhető el, válassz másikat';

  @override
  String get agentImport => 'Másik ügynök átvétele';

  @override
  String get agentImportDescription =>
      'Az OpenClaw vagy a Hermes Agent átmásolása a szerver számítógépéről (~/.openclaw és ~/.hermes) a fiókjába. Ott semmi nem törlődik, és a kétszeri importálás nem hoz létre duplikátumokat.';

  @override
  String get agentImportNoneFound =>
      'Nem található OpenClaw vagy Hermes Agent a szerver számítógépén a ~/.openclaw vagy ~/.hermes mappában.';

  @override
  String get agentImportWhatComes => 'Mi kerül át';

  @override
  String get agentImportAgentsAlways =>
      'Az ügynökök és személyiségük mindig átkerülnek; minden más hozzájuk csatolódik.';

  @override
  String get agentImportPartKeys => 'Kulcsok és MI-szolgáltatók';

  @override
  String get agentImportPartMemories => 'Emlékek és jegyzetek';

  @override
  String get agentImportPartSkills => 'Készségek';

  @override
  String get agentImportPartModel => 'Alapértelmezett modell';

  @override
  String get agentImportPartTasks => 'Rutinok';

  @override
  String get agentImportPartMcp => 'MCP-szerverek';

  @override
  String get agentImportPartChannels => 'Csevegőalkalmazások';

  @override
  String agentImportCountAgents(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count ügynök',
      one: '1 ügynök',
    );
    return '$_temp0';
  }

  @override
  String agentImportCountKeys(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count kapcsolat',
      one: '1 kapcsolat',
    );
    return '$_temp0';
  }

  @override
  String agentImportCountMemories(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count emlék',
      one: '1 emlék',
    );
    return '$_temp0';
  }

  @override
  String agentImportCountDays(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count napnyi jegyzet',
      one: '1 napnyi jegyzet',
    );
    return '$_temp0';
  }

  @override
  String agentImportCountSkills(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count készség',
      one: '1 készség',
    );
    return '$_temp0';
  }

  @override
  String agentImportCountTasks(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count rutin',
      one: '1 rutin',
    );
    return '$_temp0';
  }

  @override
  String agentImportCountMcp(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count MCP-szerver',
      one: '1 MCP-szerver',
    );
    return '$_temp0';
  }

  @override
  String agentImportNeedsHandCount(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count dolgot utána kézzel kell elintézni',
      one: '1 dolgot utána kézzel kell elintézni',
    );
    return '$_temp0';
  }

  @override
  String get agentImportFinish => 'A NeoAgent fejezze be a beköltözést';

  @override
  String get agentImportFinishHint =>
      'Az újraindítás után az ügynöke átalakítja az importált készségeket a saját eszközeihez, és újraépíti, amit az importálás kihagyott. Csatlakoztatott MI szükséges hozzá.';

  @override
  String get agentImportRun => 'Átvétel';

  @override
  String get agentImportRunning => 'Átvétel folyamatban…';

  @override
  String get agentImportMovedIn => 'Átvéve';

  @override
  String get agentImportAlreadyMovedIn => 'Minden már a NeoAgentben volt.';

  @override
  String agentImportAlreadyThere(int count) {
    return '$count már a NeoAgentben volt, érintetlenül hagyva';
  }

  @override
  String get agentImportNeedsHand => 'Kézi beavatkozást igényel';

  @override
  String agentImportMore(int count) {
    return '…és még $count a jelentésben.';
  }

  @override
  String agentImportReport(String path) {
    return 'Teljes jelentés: $path';
  }

  @override
  String agentImportFinishQueued(String name) {
    return '„$name” sorba állítva. A NeoAgent újraindítása után két perccel indul, és üzenetet kap, amikor elkészült.';
  }

  @override
  String get agentImportRestartNeeded =>
      'Indítsa újra a NeoAgentet, hogy minden átvett elem betöltődjön.';

  @override
  String get agentImportRestarted =>
      'A NeoAgent újraindult, és mindent betöltött.';

  @override
  String get adminTabMessaging => 'Üzenetküldés';

  @override
  String auditMessagingConfigured(Object? actor, Object? platform) {
    return '$actor módosította a megosztott $platform-fiókot';
  }

  @override
  String auditMessagingRemoved(Object? actor, Object? platform) {
    return '$actor eltávolította a megosztott $platform-fiókot';
  }

  @override
  String auditMessagingLinked(Object? subject, Object? platform) {
    return '$subject hozzákapcsolódott a megosztott $platform-fiókhoz';
  }

  @override
  String auditMessagingUnlinked(Object? subject, Object? platform) {
    return '$subject leválasztódott a megosztott $platform-fiókról';
  }

  @override
  String auditMessagingConflict(Object? subject, Object? platform) {
    return '$subject olyan $platform-azonosítót próbált összekapcsolni, amely már valaki máshoz tartozik';
  }

  @override
  String get sharedAccountsTitle => 'Megosztott fiókok';

  @override
  String get sharedAccountsIntro =>
      'Egy bot vagy szám mindenkinek ezen a szerveren. Mindenki maga kapcsolódik a Beállítások › Platformok alatt. Hagyja ki, ha egyedül használja a szervert.';

  @override
  String get sharedAccountTelegramPitch =>
      'Egy bot, amelyhez bárki csatlakozhat ezen a szerveren';

  @override
  String get sharedAccountWhatsappPitch =>
      'Egy szám, amelynek bárki írhat ezen a szerveren';

  @override
  String get sharedAccountStatusLive => 'Él';

  @override
  String get sharedAccountStatusStarting => 'Csatlakozás';

  @override
  String get sharedAccountStatusFailed => 'Figyelmet igényel';

  @override
  String get sharedAccountStatusOff => 'Ki';

  @override
  String get sharedAccountStatusNotSetUp => 'Nincs beállítva';

  @override
  String get sharedAccountTelegramStepBot =>
      'Hozzon létre egy botot a @BotFatherrel, és másolja ki a tokenjét.';

  @override
  String get sharedAccountTelegramStepToken => 'Illessze be ide a tokent.';

  @override
  String get sharedAccountBotToken => 'Bot tokenje';

  @override
  String get sharedAccountTokenMissing => 'Először illessze be a bot tokenjét.';

  @override
  String get sharedAccountShowToken => 'Token megjelenítése';

  @override
  String get sharedAccountHideToken => 'Token elrejtése';

  @override
  String get sharedAccountConnect => 'Csatlakozás';

  @override
  String get sharedAccountTurnOn => 'Bekapcsolás';

  @override
  String get sharedAccountTurnOff => 'Kikapcsolás';

  @override
  String get sharedAccountReconnect => 'Újracsatlakozás';

  @override
  String get sharedAccountReplaceToken => 'Token cseréje';

  @override
  String get sharedAccountRemove => 'Eltávolítás';

  @override
  String get sharedAccountMore => 'Továbbiak';

  @override
  String get sharedAccountRetry => 'Újra';

  @override
  String get sharedAccountShowQr => 'QR-kód megjelenítése';

  @override
  String get sharedAccountWhatsappWarning =>
      'Olyan számot használjon, amelyről le tud mondani. A WhatsApp tilthatja az automatizált számokat, és ennek a fióknak minden felhasználója elveszítené a hozzáférést.';

  @override
  String get sharedAccountScanStepOpen =>
      'Nyissa meg a WhatsAppot a megosztott számmal rendelkező telefonon.';

  @override
  String get sharedAccountScanStepDevices =>
      'Lépjen a Társított eszközök részre, és koppintson az Eszköz társítása elemre.';

  @override
  String get sharedAccountScanStepPoint => 'Irányítsa a kamerát erre a kódra.';

  @override
  String get sharedAccountTelegramFailed =>
      'A Telegram elutasította ezt a tokent. Másolja ki újra a @BotFatherből, és illessze be alább.';

  @override
  String get sharedAccountWhatsappFailed =>
      'A WhatsApp megszakította ezt a munkamenetet, így a társított személyek nem használhatják. Olvasson be egy új kódot a visszaállításhoz.';

  @override
  String get sharedAccountAvailable => 'Felkínálás a felhasználóknak';

  @override
  String get sharedAccountAvailableHint =>
      'Kikapcsolva elrejti ezt a fiókot, és nem válaszol senkinek. A társítások megmaradnak.';

  @override
  String get sharedAccountAllowPersonal => 'Személyes fiókok engedélyezése';

  @override
  String get sharedAccountAllowPersonalHint =>
      'Kikapcsolva senki nem csatlakoztathatja ide a saját fiókját. A meglévő kapcsolatokat és az adminokat nem érinti.';

  @override
  String get adminMessagingSearchKeywords =>
      'megosztott példány telegram whatsapp bot szám társítás felhasználók';

  @override
  String get sharedMessagingBadge => 'Megosztott fiók';

  @override
  String get sharedMessagingUseShared => 'A megosztott fiók használata';

  @override
  String get sharedMessagingUseOwn => 'Saját fiók használata';

  @override
  String get sharedMessagingUseOwnHint =>
      'Csatlakoztassa saját botját vagy számát, és kezelje maga.';

  @override
  String get sharedMessagingNewCode => 'Új kód kérése';

  @override
  String get sharedMessagingCopyCode => 'Kód másolása';

  @override
  String get sharedMessagingCopied => 'Másolva';

  @override
  String get sharedMessagingScanHint =>
      'Olvassa be a telefonjával, hogy ott nyissa meg a csevegést';

  @override
  String get sharedMessagingCodeNote =>
      'A kódot kezelje jelszóként: aki elküldi, az használhatja az ügynökét.';

  @override
  String get sharedMessagingCodeExpired => 'Ez a kód lejárt.';

  @override
  String get sharedMessagingWaiting => 'Várakozás az üzenetére…';

  @override
  String get sharedMessagingLinkedHint =>
      'Bármikor írjon abba a csevegésbe, hogy elérje ezt az ügynököt.';

  @override
  String get sharedMessagingDone => 'Kész';

  @override
  String get sharedMessagingIdentityTaken =>
      'Ez a fiók már valaki máshoz van társítva ezen a szerveren. Először neki kell leválasztania.';

  @override
  String sharedAccountRemoveTitle(Object? label) {
    return 'Eltávolítja a megosztott $label-fiókot?';
  }

  @override
  String sharedAccountRemoveBody(Object? count) {
    return '$count társított személy elveszíti a hozzáférést, amíg újra nem csatlakozik.';
  }

  @override
  String sharedAccountRemoved(Object? label) {
    return 'A megosztott $label-fiók el lett távolítva.';
  }

  @override
  String sharedAccountLinkedCount(Object? count) {
    return '$count társítva';
  }

  @override
  String sharedMessagingTitle(Object? platform) {
    return '$platform csatlakoztatása';
  }

  @override
  String sharedMessagingMovesLink(Object? platform) {
    return 'A(z) $platform-fiókja egy másik ügynökhöz van társítva. Az itteni társítás áthelyezi ide.';
  }

  @override
  String sharedMessagingOpenAndSend(Object? platform) {
    return 'Nyissa meg a(z) $platform alkalmazást a használni kívánt fiókkal, és küldje el ezt a kódot. Magától kitöltődik.';
  }

  @override
  String sharedMessagingSendCode(Object? account) {
    return 'Küldje el ezt a kódot ide: $account, a használni kívánt fiókról.';
  }

  @override
  String sharedMessagingOpenApp(Object? platform) {
    return '$platform megnyitása';
  }

  @override
  String sharedMessagingLinked(Object? platform, Object? identity) {
    return '$platform társítva mint $identity';
  }

  @override
  String get messagingHubSubtitle =>
      'Társítsa a már használt csevegőalkalmazást, és írjon az ügynökének, mint bárki másnak.';

  @override
  String get messagingHubOfferTagline =>
      'Nincs mit beállítani. A csevegései az öné maradnak, és csak Ön éri el az ügynökét.';

  @override
  String get messagingHubAdvanced => 'Speciális';

  @override
  String get messagingHubYourApps => 'Az Ön alkalmazásai';

  @override
  String get messagingHubAddApp => 'Alkalmazás hozzáadása';

  @override
  String get messagingHubShowFewer => 'Kevesebb megjelenítése';

  @override
  String get messagingHubConnected => 'Csatlakoztatva';

  @override
  String get messagingHubConnecting => 'Csatlakozás…';

  @override
  String get messagingHubNotRunning => 'Nem fut';

  @override
  String get messagingHubDisabled => 'Ezen a szerveren nem érhető el';

  @override
  String get messagingHubReconnect => 'Újracsatlakozás';

  @override
  String get messagingHubDisconnect => 'Leválasztás';

  @override
  String get messagingHubMoreSettings => 'További beállítások';

  @override
  String get messagingHubMoreSettingsHint =>
      'Csoportos csevegések és legutóbbi tevékenység';

  @override
  String get onboardingMessagingTitle => 'Írjon az ügynökének bárhonnan.';

  @override
  String get onboardingMessagingDescription =>
      'Csatlakoztasson egy csevegőalkalmazást, hogy a NeoAgenten kívülről is elérje az ügynökét. A beállítás az alkalmazástól függ; később is megteheti.';

  @override
  String get onboardingMessagingOtherApps => 'Más alkalmazások';

  @override
  String get onboardingMessagingAllSet =>
      'Mostantól ott is írhat az ügynökének.';

  @override
  String messagingHubTitle(Object? agent) {
    return '$agent elérése bárhonnan';
  }

  @override
  String messagingHubLink(Object? platform) {
    return '$platform társítása';
  }

  @override
  String messagingHubShowAll(Object? count) {
    return 'Mind a(z) $count alkalmazás megjelenítése';
  }

  @override
  String messagingHubConnectedAs(Object? identity) {
    return 'Csatlakozva mint $identity';
  }

  @override
  String messagingHubManage(Object? platform) {
    return '$platform kezelése';
  }

  @override
  String get onboardingModelTitle => 'Csatlakoztasson egy MI-t.';

  @override
  String get onboardingModelNeededDescription =>
      'A NeoAgentnek szüksége van egy modellre a gondolkodáshoz. Ez az egyetlen dolog, amely nélkül nem boldogul.';

  @override
  String get onboardingModelReady =>
      'Csatlakoztatva. A NeoAgent minden feladathoz kiválasztja a legjobb modellt.';

  @override
  String get onboardingModelChoose => 'Adott modell kiválasztása';

  @override
  String get onboardingModelUseKey => 'Inkább API-kulcsot használok';

  @override
  String get onboardingComputerPermissions => 'Mit tehet ezen a számítógépen';

  @override
  String get onboardingAlmostTitle => 'Mindjárt kész.';

  @override
  String get onboardingAlmostDescription =>
      'A NeoAgent addig nem tud válaszolni, amíg nincs MI-modellje. Bármikor hozzáadhat egyet a Beállítások › Modellek alatt.';

  @override
  String get onboardingRecapModel => 'MI-modell kész';

  @override
  String get onboardingRecapNoModel => 'Még nincs MI-modell';

  @override
  String get onboardingRecapNoMessaging =>
      'Még nincs csevegőalkalmazás. Később adhat hozzá egyet a Beállítások › Platformok alatt.';

  @override
  String onboardingModelSignInHint(Object? provider) {
    return 'Jelentkezzen be a(z) $provider fiókjával, és hagyja jóvá a NeoAgentet. Nincs kimásolandó kulcs, másodpercek alatt kész.';
  }

  @override
  String onboardingRecapMessaging(Object? apps) {
    return 'Elérhető itt: $apps';
  }

  @override
  String onboardingRecapRoutines(Object? count) {
    return 'Futó rutinok: $count';
  }

  @override
  String get agentNameRequired => 'Adjon nevet ennek az ügynöknek.';

  @override
  String get agentIdentifier => 'Ügynökazonosító';

  @override
  String get agentIdentifierHint =>
      'Az ügynök megszólítására szolgál. A névből javasolt; szerkesztheti.';

  @override
  String get uxAdvancedSettings => 'Speciális beállítások';

  @override
  String get uxSelected => 'Kiválasztva';

  @override
  String uxFieldRequired(String field) {
    return 'Adja meg ezt: $field.';
  }

  @override
  String get uxTaskInstructions => 'Mit tegyen az ügynök?';

  @override
  String get uxTaskEnabledHint =>
      'Ha be van kapcsolva, ez a rutin lefut, amikor az indítója elsül. Kikapcsolva mentheti automatikus futtatás nélkül.';

  @override
  String get uxSettingsSaveHint =>
      'A módosítások automatikusan mentődnek, hacsak nem látható Mentés gomb.';

  @override
  String get uxSettingsSaveFailed =>
      'Egy módosítást nem sikerült menteni. Nézze meg az alábbi hibát.';

  @override
  String get uxAdminUsers => 'Felhasználók';

  @override
  String get uxAdminConfiguration => 'Konfiguráció';

  @override
  String get uxAdminAnalytics => 'Elemzések';

  @override
  String get uxMemoryEmptyHint =>
      'Még nincsenek emlékek. Kérje meg az ügynököt, hogy jegyezzen meg valamit a csevegésben, vagy adjon hozzá itt egy emléket. Az emlékek a kiválasztott ügynökhöz tartoznak.';

  @override
  String get uxMemoryFacts => 'Tények';

  @override
  String get uxMemoryEntities => 'Entitások';

  @override
  String get uxMemoryReflections => 'Elmélkedések';

  @override
  String get uxMemoryDocuments => 'Dokumentumok';

  @override
  String get uxOpenChat => 'Csevegés megnyitása';

  @override
  String get uxModelSkipHint =>
      'Először körülnézhet, de a csevegéshez és a rutinokhoz modell kell a futásukhoz.';

  @override
  String get taskDeliverySharedTitle => 'A megosztott fiókok csak Önt érik el';

  @override
  String taskDeliverySharedDetail(Object? platforms) {
    return 'A(z) $platforms a szerver megosztott fiókját használja, így az eredmények csak az Ön saját csevegésébe mehetnek.';
  }

  @override
  String get adminUpdatesHint =>
      'A NeoAgent a GitHubról frissíti magát. A csevegések, beállítások és fiókok megmaradnak.';

  @override
  String get adminUpdateChannelHint =>
      'A Stable a main ágat követi. A Beta kapja meg először az újdonságokat.';

  @override
  String get adminUpdateCheckNow => 'Ellenőrzés most';

  @override
  String get adminUpdateNeverChecked => 'Még nem ellenőrizve';

  @override
  String adminUpdateCheckedAgo(String time) {
    return 'Ellenőrizve: $time';
  }

  @override
  String get adminUpdateUpToDate => 'A legújabb verziót használja';

  @override
  String get adminUpdateCheckFailed =>
      'A GitHub nem érhető el. Az utolsó eredmény látható.';

  @override
  String get adminUpdateContainerHint =>
      'A NeoAgent konténerképből fut. A benne lévő kód helyett a képet frissítse a Docker-gazdáról, a Compose-fájlt tartalmazó mappában. Az adattár megmarad.';

  @override
  String get adminUpdateManagedHint =>
      'Ez egy felügyelt telepítés. A frissítéseket az üzemeltető kezeli.';

  @override
  String get adminUpdateNotGitHint =>
      'Ez a telepítés nem Gitből származik, ezért nem tudja frissíteni magát. Futtassa a neoagent update parancsot terminálban.';

  @override
  String get adminUpdateDetails => 'Az utolsó frissítés részletei';

  @override
  String adminUpdateReadyTitle(String version) {
    return 'A(z) $version verzió készen áll';
  }

  @override
  String adminUpdateReadySubtitle(String current, String channel) {
    return 'Jelenlegi: $current · $channel csatorna';
  }

  @override
  String get adminUpdateWhatsNew => 'Újdonságok';

  @override
  String adminUpdateConfirmTitle(String version) {
    return 'Frissít a(z) $version verzióra?';
  }

  @override
  String get adminUpdateConfirmMessage =>
      'A NeoAgent biztonsági mentést készít, telepíti az új verziót, és újraindul. Ez néhány percig tart. Ha bármi sikertelen, visszatér a jelenlegi verzióra.';

  @override
  String get adminUpdatingTitle => 'A NeoAgent frissítése';

  @override
  String adminUpdatingToTitle(String version) {
    return 'Frissítés a(z) $version verzióra';
  }

  @override
  String get adminUpdateReconnecting => 'A NeoAgent újraindul…';

  @override
  String get adminUpdateHandsOff =>
      'Itt nincs teendő. Ez az oldal magától újracsatlakozik, amikor a NeoAgent visszatér.';

  @override
  String adminUpdateDoneTitle(String version) {
    return 'Frissítve a(z) $version verzióra';
  }

  @override
  String get adminUpdateDoneReloading =>
      'Az alkalmazás újratöltése az új verzió betöltéséhez…';

  @override
  String get adminUpdateReload => 'Újratöltés';

  @override
  String get adminUpdateFailedTitle => 'A frissítés nem fejeződött be';

  @override
  String get technicalDetails => 'Műszaki részletek';

  @override
  String get approvalReview => 'Megtekintés';

  @override
  String get approvalExpired => 'A kérés lejárt, így semmi sem futott le.';

  @override
  String get requestTookTooLong =>
      'Túl sokáig tartott, ezért leállt. Próbáld újra.';

  @override
  String get usageLimitReached =>
      'Elértem a használati korlátomat, ezért most nem tudok válaszolni.';

  @override
  String get tailscaleServiceAccess => 'Szolgáltatás-hozzáférés';

  @override
  String get tailscaleServiceAccessHelp =>
      'Csak a felsorolt szolgáltatásműveletek engedélyezettek. Az elérési utak tartalmazzák a pontos lekérdezési karakterláncot. Minden HTTP-hívás olvasási/írási hozzáférést igényel, a GET is. A felhőszámítógépe elutasítja a bejövő Tailscale-kapcsolatokat.';

  @override
  String get tailscaleServiceValidation =>
      'Válasszon egy partnert, egy 1 és 65535 közötti portot, egy /-lel kezdődő pontos útvonalat és legalább egy metódust.';

  @override
  String get tailscalePeer => 'Partner';

  @override
  String get tailscaleExactPath => 'Pontos útvonal és lekérdezési karakterlánc';

  @override
  String get tailscaleSignInBrowser =>
      'Jelentkezzen be a Tailscale-be a böngészőjében, majd térjen vissza ide. A fiókja a jóváhagyás után automatikusan csatlakozik. Ha a bejelentkezési oldal nem nyílt meg, a böngésző letilthatta a felugró ablakot. A folytatáshoz kattintson az alábbi „Tailscale-bejelentkezés megnyitása” gombra.';

  @override
  String get tailscaleOpenSignIn => 'Tailscale-bejelentkezés megnyitása';

  @override
  String get agentsPageIntro =>
      'Minden ügynök egy tartós szakértő saját csevegéssel és memóriával. A háttérben átadják egymásnak a munkát, Ön pedig az irányítást megtartja.';

  @override
  String get agentsResponsibleFor => 'Felelős ezért';

  @override
  String agentsSetUpBy(Object? name) {
    return 'Beállította: $name';
  }

  @override
  String agentsSetUpByWithReason(Object? name, Object? reason) {
    return 'Beállította: $name: $reason';
  }

  @override
  String get agentsChat => 'Csevegés';

  @override
  String get agentsCreationTitle => 'Új ügynökök';

  @override
  String get agentsCreationLabel =>
      'Amikor egy ügynök másik ügynököt akar létrehozni';

  @override
  String get agentsCreationNever => 'Soha';

  @override
  String get agentsCreationAsk => 'Kérdezzen rá';

  @override
  String get agentsCreationAllow => 'Engedélyezés';

  @override
  String get agentsCreationNeverHint => 'Csak Ön adhat hozzá ügynököket.';

  @override
  String get agentsCreationAskHint =>
      'Minden új ügynököt előbb Ön hagy jóvá. Ajánlott.';

  @override
  String get agentsCreationAllowHint =>
      'Az ügynökök létrehozhatnak egy szakértőt, ha egy tartós feladat megkívánja. Bármikor módosíthatja vagy archiválhatja.';

  @override
  String get agentsCreationCategory => 'Új ügynökök létrehozása';

  @override
  String get agentsCreationCategoryHint =>
      'Egy ügynök újabb tartós ügynököt hoz létre a fiókjában.';

  @override
  String get agentTasksTitle => 'Munka az ügynökök között';

  @override
  String get agentTasksDescription =>
      'Amit az ügynökei egymásnak átadtak, a nyitott munkák elöl.';

  @override
  String get agentTasksEmpty => 'Még nincs átadva semmi';

  @override
  String get agentTasksEmptyHint =>
      'Ha egy ügynök munkát ad át egy szakértőnek, itt jelenik meg.';

  @override
  String agentTaskAsked(Object? requester, Object? owner) {
    return '$requester megkérte: $owner';
  }

  @override
  String agentTaskHandedOver(Object? requester, Object? owner) {
    return '$requester átadta neki: $owner';
  }

  @override
  String get agentTaskQueued => 'Sorban';

  @override
  String get agentTaskWorking => 'Dolgozik';

  @override
  String get agentTaskWaiting => 'Várakozik';

  @override
  String get agentTaskNeedsAnswer => 'Választ igényel';

  @override
  String get agentTaskDone => 'Kész';

  @override
  String get agentTaskFailed => 'Sikertelen';

  @override
  String get agentTaskCancelled => 'Leállítva';

  @override
  String get agentTaskStop => 'Leállítás';

  @override
  String get agentTaskShowResult => 'Eredmény megjelenítése';

  @override
  String get agentTaskHideResult => 'Eredmény elrejtése';

  @override
  String agentTaskFrom(Object? name) {
    return 'Feladat tőle: $name';
  }

  @override
  String agentTaskTakenOverFrom(Object? name) {
    return 'Átvéve tőle: $name';
  }

  @override
  String get agentsPermissionsTitle => 'Mit tehet ez az ügynök';

  @override
  String get agentsPermissionsHint =>
      'Csak szigorúbb lehet, mint a fiókja eszközengedélyei.';

  @override
  String get agentsPermissionAsAccount => 'Mint a fiók';

  @override
  String get agentsPermissionAskFirst => 'Előbb rákérdez';

  @override
  String get agentsPermissionNotAllowed => 'Nem engedélyezett';

  @override
  String agentsNotAllowedList(Object? list) {
    return 'Nem engedélyezett: $list';
  }

  @override
  String agentsAsksFirstList(Object? list) {
    return 'Előbb rákérdez: $list';
  }

  @override
  String get agentsWorkingWithOthers => 'Együttműködés más ügynökökkel';

  @override
  String get agentsCanHandOff => 'Munkát adhat át más ügynököknek';

  @override
  String get agentsCanHandOffHint =>
      'Maga dönti el, mikor alkalmasabb egy másik ügynök.';

  @override
  String get agentsOnlyTheseAgents =>
      'Csak az általam kiválasztott ügynököknek';

  @override
  String get agentsCanTakeWork => 'Más ügynökök is adhatnak neki munkát';

  @override
  String get agentsCanTakeWorkHint =>
      'Kapcsolja ki, hogy ez az ügynök csak magának dolgozzon.';

  @override
  String get agentsResponsibilityHint =>
      'Amiről ez az ügynök gondoskodik. A többi ügynök ebből dönti el, mit adjon neki.';

  @override
  String get agentsDescriptionHint => 'Nem kötelező. Egy sor arról, miben jó.';

  @override
  String get skillsInstalled => 'Telepítve';

  @override
  String get skillsDiscover => 'Felfedezés';

  @override
  String get skillsOnSkillsSh => 'A skills.sh-n';

  @override
  String get skillsSearchHint => 'Készségek keresése vagy skills.sh';

  @override
  String get skillsNoneInstalled =>
      'Még nincs telepített készség. Szerezz egyet lent a skills.sh-ról, tölts fel egy zipet készségekkel, vagy írd meg a sajátodat.';

  @override
  String get skillsShelfPopular => 'Népszerű';

  @override
  String get skillsShelfTrending => 'Felkapott';

  @override
  String get skillsTopicDocuments => 'Dokumentumok';

  @override
  String get skillsTopicBrowser => 'Böngésző';

  @override
  String get skillsTopicResearch => 'Kutatás';

  @override
  String get skillsTopicWriting => 'Írás';

  @override
  String get skillsTopicDesign => 'Dizájn';

  @override
  String get skillsTopicCoding => 'Programozás';

  @override
  String get skillsTopicData => 'Adatok';

  @override
  String get skillsTopicMarketing => 'Marketing';

  @override
  String get skillsGet => 'Beszerzés';

  @override
  String get skillsOfficial => 'Hivatalos';

  @override
  String get skillOriginBuiltIn => 'Beépített';

  @override
  String get skillOriginLearned => 'Tanult';

  @override
  String get skillOriginYours => 'Saját';

  @override
  String get skillDiscardTitle => 'Elveted a módosításokat?';

  @override
  String skillDiscardBody(String name) {
    return 'A(z) $name módosításai nincsenek mentve.';
  }

  @override
  String get skillBuiltInEditHint =>
      'Beépített készség. Egy módosítás mentésével saját másolatot kapsz; mások megtartják az eredetit.';

  @override
  String skillBuiltInDeleteBody(String name) {
    return 'A(z) $name kikerül a készségeid közül. A példány többi felhasználója megtartja.';
  }

  @override
  String get skillLibraryUpload => 'Készségkönyvtár feltöltése';

  @override
  String get skillLibraryUnreadable =>
      'A fájl nem olvasható. Próbáld meg újra kiválasztani.';

  @override
  String get skillLibrarySkippedTitle => 'Kihagyva';

  @override
  String skillLibrarySkillCount(int count) {
    return 'Készségek: $count';
  }

  @override
  String get bitwardenVault => 'Széf';

  @override
  String get bitwardenLock => 'Zárolás';

  @override
  String get integrationConfigured => 'Beállítva';

  @override
  String get showMore => 'Több megjelenítése';

  @override
  String get showLess => 'Kevesebb megjelenítése';

  @override
  String get adminExtraModels => 'További modellek';

  @override
  String adminExtraModelsIntro(String username) {
    return 'Ezek a modellek mindenkinek ki vannak kapcsolva. Jelöld be azokat, amelyeket $username mégis használhat. A velük futtatott feladatok továbbra is beleszámítanak a fiók korlátaiba.';
  }

  @override
  String get adminExtraModelsEmpty =>
      'Egyetlen modell sincs mindenkinek kikapcsolva, így nincs mit külön engedélyezni.';

  @override
  String get adminExtraModelsSearch => 'Modellek keresése';

  @override
  String adminExtraModelsCount(int count) {
    return 'További modellek: $count';
  }

  @override
  String adminExtraModelsSaved(String username) {
    return '$username további modelljei mentve';
  }

  @override
  String auditModelsChanged(String actor, String subject) {
    return '$actor módosította, mely további modelleket használhatja $subject';
  }

  @override
  String get modelAdminGranted => 'Engedélyezve';

  @override
  String get modelAdminGrantedHint =>
      'Egy adminisztrátor engedélyezte neked ezt a modellt. Mindenki más számára ki van kapcsolva.';

  @override
  String get sharedWebPages => 'Megosztott weboldalak';

  @override
  String get sharedWebPagesDescription =>
      'Webalkalmazások, amelyeket az ügynök a saját számítógépén futtat, és nyilvános hivatkozáson tesz közzé ezen a szerveren. A hivatkozással bárki megnyithatja őket, amíg a számítógép és az alkalmazás fut. A látogatók látják a megjegyzést, hogy az oldalt egy felhasználó készítette, nem a NeoAgent.';

  @override
  String get allowWebPageSharing => 'Az ügynök oszthat meg weboldalakat';

  @override
  String get allowWebPageSharingDescription =>
      'Ha ki van kapcsolva, az ügynök nem oszthat meg oldalakat, és minden megosztott hivatkozás működése leáll. A megosztáshoz jóváhagyása szükséges, hacsak a biztonsági beállításai nem engedik meg.';

  @override
  String get noSharedWebPages => 'Jelenleg nincs semmi megosztva.';

  @override
  String get stopSharing => 'Megosztás leállítása';

  @override
  String sharedWebPageStopped(String name) {
    return '$name megosztása leállítva';
  }

  @override
  String sharedWebPagePortArg1(Object port) {
    return '$port. port';
  }

  @override
  String get sharedWebPagesOffline =>
      'A számítógépe ki van kapcsolva, ezért a megosztott hivatkozások offline oldalt mutatnak, amíg újra el nem indul.';

  @override
  String get sharedWebPagesUnsupported =>
      'Ez a szerver közvetlenül a saját gépén futtatja az eszközöket, ezért nincs olyan számítógép, amelyről oldalakat lehetne megosztani.';

  @override
  String get adminWebSharing => 'Az ügynökök oszthassanak meg weboldalakat';

  @override
  String get adminWebSharingDescription =>
      'Az ügynökök a számítógépükről webalkalmazásokat tehetnek közzé nyilvános hivatkozáson ezen a szerveren. Ha ki van kapcsolva, senki nem látja a lehetőséget, az eszköz eltűnik, és minden megosztott hivatkozás működése leáll. Azonnal érvénybe lép.';

  @override
  String get pairPhone => 'Telefon párosítása';

  @override
  String get pairPhoneDescription =>
      'Megjelenít egy QR-kódot, amellyel egy telefonon a NeoAgent alkalmazás bejelentkezik ebbe a fiókba a szervercím vagy jelszó beírása nélkül.';

  @override
  String get pairTitle => 'Telefon párosítása';

  @override
  String get pairInstructions =>
      'Nyissa meg a NeoAgent alkalmazást a telefonján, a bejelentkezési képernyőn koppintson a „QR-kód beolvasása” gombra, és irányítsa a kamerát erre a kódra.';

  @override
  String get pairQrSemantics => 'QR-kód telefon párosításához';

  @override
  String get pairWaiting => 'Várakozás a telefonra';

  @override
  String pairExpiresIn(String time) {
    return '$time múlva lejár';
  }

  @override
  String get pairExpired => 'A kód lejárt';

  @override
  String get pairNewCode => 'Új kód';

  @override
  String pairPairedWith(String device) {
    return 'Párosítva: $device ✓';
  }

  @override
  String get pairUnknownDevice => 'az Ön telefonja';

  @override
  String get pairCantScan =>
      'Nem sikerül a beolvasás? Nyissa meg ezt a linket a telefonon:';

  @override
  String get pairLandingTitle => 'Párosítás a NeoAgent alkalmazással';

  @override
  String get pairLandingPhoneBody =>
      'Ez a link bejelentkezteti a NeoAgent alkalmazást ezen a telefonon. Telepítse az alkalmazást, ha még nem tette meg, majd nyissa meg benne a linket. A kód öt percig érvényes.';

  @override
  String get pairLandingOpenApp => 'Megnyitás a NeoAgent alkalmazásban';

  @override
  String get pairLandingGetApp => 'Alkalmazás letöltése';

  @override
  String get pairLandingComputerBody =>
      'Ez a link a telefonjára készült. Nyissa meg ott, vagy olvassa be a QR-kódot a NeoAgent alkalmazással.';

  @override
  String get pairLandingInvalid =>
      'Ez a párosítási link hiányos. Jelenítsen meg új kódot itt: Beállítások › Bejelentkezés és biztonság › Telefon párosítása.';

  @override
  String get pairLandingOpenNeoagent => 'NeoAgent megnyitása';

  @override
  String get signInScanQr => 'QR-kód beolvasása';

  @override
  String get signInScanQrHint =>
      'Egy bejelentkezett számítógépen nyissa meg ezt: Beállítások › Bejelentkezés és biztonság › Telefon párosítása.';

  @override
  String get scanTitle => 'QR-kód beolvasása';

  @override
  String get scanPrimeTitle => 'Beolvasás a kamerával';

  @override
  String get scanPrimeBody =>
      'A NeoAgent csak a QR-kód beolvasására használja a kamerát. Semmi sem kerül rögzítésre vagy feltöltésre.';

  @override
  String get scanPrimeAllow => 'Kamera engedélyezése';

  @override
  String get scanPairingHint =>
      'Irányítsa a kamerát a QR-kódra itt: Beállítások › Bejelentkezés és biztonság › Telefon párosítása';

  @override
  String get scanWrongPairingCode => 'Ez nem NeoAgent párosítási kód';

  @override
  String get scanTorchOn => 'Lámpa bekapcsolása';

  @override
  String get scanTorchOff => 'Lámpa kikapcsolása';

  @override
  String get scanDeniedTitle => 'A kamera-hozzáférés ki van kapcsolva';

  @override
  String get scanDeniedBodyIos =>
      'Engedélyezze a Beállításokban, hogy a NeoAgent használja a kamerát, vagy jelentkezzen be inkább a jelszavával.';

  @override
  String get scanDeniedBodyAndroid =>
      'Engedélyezze a kamerát, amikor a rendszer kéri, vagy kapcsolja be itt: Beállítások › Alkalmazások › NeoAgent › Engedélyek. A jelszavával is bejelentkezhet.';

  @override
  String get scanOpenSettings => 'Beállítások megnyitása';

  @override
  String get scanFailedTitle => 'A kamera nem indult el';

  @override
  String get scanFailedBody =>
      'Zárja be a kamerát használó többi alkalmazást, és próbálja újra.';

  @override
  String get accountExportDescription =>
      'Töltse le fiókadatainak másolatát JSON-fájlként.';

  @override
  String get accountExportSaved => 'Az adatexportálás mentve.';

  @override
  String get accountDeleteAdminBlocked =>
      'Az adminisztrátori fiókok nem törölhetik magukat. A szerver üzemeltetője előbb eltávolítja az admin jogot a `neoagent admin revoke <username>` paranccsal.';

  @override
  String accountTypeToConfirm(String arg1) {
    return 'A megerősítéshez írja be: $arg1';
  }

  @override
  String get adminEmailSendWith => 'Küldés ezzel';

  @override
  String get adminEmailSendWithSmtp => 'SMTP-szerver (lent)';

  @override
  String get adminEmailSendWithMailboxHelper =>
      'A fiók e-mailjei erről a NeoRouter-postafiókról mennek ki, ezért nincs szükség SMTP-szerverre.';

  @override
  String get adminEmailNeoRouterMailboxHint =>
      'NeoRouter-postafiók használatához engedélyezze ennek az alkalmazásnak a küldést a NeoRouterben az API-kulcsok → E-mail-hozzáférés alatt.';

  @override
  String get adminEmailNeoRouterMailOff =>
      'Az e-mail ki van kapcsolva a NeoRouterben. Kapcsold be ott, az Extensions alatt.';

  @override
  String get adminProvidersModels => 'MI-modellek';

  @override
  String get adminProvidersFeatures => 'Funkciók';

  @override
  String get adminProvidersAdvanced => 'Címfelülbírálások';

  @override
  String get adminModelSetupDone =>
      'Most már működik egy MI-modell, így a NeoAgent újra tud válaszolni.';

  @override
  String get adminModelSetupBackToChat => 'Vissza a csevegéshez';

  @override
  String get adminModelSetupNoProvider =>
      'Ezen a szerveren még senki nem tud csevegni: nincs MI-szolgáltató csatlakoztatva. Adja meg lent egy szolgáltató kulcsát, és minden fiók azonnal használhatja.';

  @override
  String get adminModelSetupNoModel =>
      'Egy szolgáltató csatlakoztatva van, de jelenleg egy csevegőmodell sem működik. Ellenőrizze, mely modellek vannak bekapcsolva.';

  @override
  String get adminModelSetupOpenModels => 'Modellek megnyitása';

  @override
  String get noAiModelChatBodyAdmin =>
      'A NeoAgentnek MI-modellre van szüksége a válaszadáshoz. Csatlakoztasson egy szolgáltatót a szerver minden felhasználójának, vagy adjon meg kulcsot csak a saját fiókjához.';

  @override
  String get noAiModelSetUpForEveryone => 'Beállítás mindenkinek';

  @override
  String get noAiModelJustForMe => 'Csak nekem';

  @override
  String get onboardingEyebrowServer => 'A szervere';

  @override
  String get onboardingServerTitle => 'Csatlakoztasson MI-t mindenkinek.';

  @override
  String get onboardingServerDescription =>
      'Ön üzemelteti ezt a szervert. Adjon hozzá egy MI-szolgáltatót, és minden fiók azonnal csevegni tud, saját kulcs nélkül.';

  @override
  String onboardingServerKeyNoModels(String providers) {
    return 'A(z) $providers kulcsa mentve van, de még egy modell sem működik vele. Ellenőrizze a kulcsot, vagy próbáljon másik szolgáltatót.';
  }

  @override
  String get onboardingServerMoreProviders => 'További szolgáltatók';

  @override
  String get onboardingServerJustForMe => 'Csak a saját fiókomhoz';

  @override
  String get onboardingServerJustForMeHint =>
      'Jelentkezzen be, vagy használja saját kulcsát. A többi fiók nem fogja használni.';

  @override
  String get onboardingServerLaterHint =>
      'Később bármikor hozzáadhat szolgáltatókat, kiválaszthatja, mely modelleket használhatják az emberek, és korlátokat állíthat be az Admin alatt.';

  @override
  String get onboardingServerNeedsKey => 'API-kulcs';

  @override
  String get onboardingServerNeedsAddress => 'Szerver címe';

  @override
  String get replaceKey => 'Csere';

  @override
  String get onboardingModelNoSharedHint =>
      'Ezen a szerveren még nincs megosztott MI. Csatlakoztassa a sajátját lent, vagy kérje meg az adminját, hogy állítson be egyet mindenkinek.';

  @override
  String get onboardingAlmostDescriptionAdmin =>
      'A NeoAgent addig nem tud válaszolni, amíg a szervernek nincs MI-szolgáltatója. Következőként az Admin › Szolgáltatók nyílik meg, ahol hozzáadhat egyet.';

  @override
  String get onboardingOpenProviders => 'Szolgáltatók beállítása';

  @override
  String get catalogCategoryEngineering => 'Fejlesztés';

  @override
  String get catalogCategoryProductivity => 'Termelékenység';

  @override
  String get catalogCategoryDesign => 'Dizájn';

  @override
  String get catalogCategoryFinance => 'Pénzügy';

  @override
  String get catalogCategoryGrowth => 'Növekedés';

  @override
  String get catalogCategoryData => 'Adatok';

  @override
  String get catalogCategoryAutomation => 'Automatizálás';

  @override
  String get catalogCategoryTools => 'Eszközök';

  @override
  String get catalogCategoryWeb => 'Web';

  @override
  String get catalogCategoryModels => 'Modellek';

  @override
  String get mcpApps => 'Alkalmazások';

  @override
  String get mcpSuggested => 'Önnek javasolt';

  @override
  String get mcpNotConnected => 'Nincs csatlakoztatva';

  @override
  String get mcpNoServersYet =>
      'Még nincs szerver. Csatlakoztasson lent egy alkalmazást, vagy illessze be egy szerver URL-jét vagy konfigurációját.';

  @override
  String get mcpNoAppsMatch => 'Egy alkalmazás sem egyezik.';

  @override
  String get mcpAuthSignIn => 'Bejelentkezés';

  @override
  String get mcpAuthToken => 'API-token';

  @override
  String get mcpAuthOpen => 'Nincs bejelentkezés';

  @override
  String mcpAppConnected(String name) {
    return '$name csatlakoztatva';
  }

  @override
  String mcpServersConnected(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count szerver csatlakoztatva',
      one: '1 szerver csatlakoztatva',
    );
    return '$_temp0';
  }

  @override
  String mcpConnectApp(String name) {
    return '$name csatlakoztatása';
  }

  @override
  String get mcpTokenHint =>
      'Illessze be az API-tokent az alkalmazás beállításaiból. Titkosítva tárolódik a szerverén.';

  @override
  String get mcpWhereToGetToken => 'Hol szerezhető be';

  @override
  String get mcpConnectCustom => 'Egyéni MCP csatlakoztatása';

  @override
  String get mcpPasteSubtitle =>
      'Illesszen be szerver-URL-t, mcp.json fájlt vagy claude mcp add parancsot';

  @override
  String get mcpPasteHint => 'https://mcp.example.com/mcp';

  @override
  String get mcpPasteNothingFound =>
      'Ebben a szövegben nem található MCP-szerver.';

  @override
  String get mcpPasteTokenMissing =>
      'A részletből hiányzik a token. Illessze be ide.';

  @override
  String mcpConnectCount(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count csatlakoztatása',
      one: 'Csatlakozás',
    );
    return '$_temp0';
  }

  @override
  String get mcpSetUpManually => 'Kézi beállítás';

  @override
  String get mcpSkippedLocalProcess =>
      'Programot futtat a számítógépen. A NeoAgent csak távoli szerverekhez csatlakozik.';

  @override
  String get mcpSkippedInvalidUrl => 'Nem érvényes https-cím.';

  @override
  String get mcpToolsTitle => 'Eszközök';

  @override
  String get mcpToolsWhenRunning =>
      'Indítsa el a szervert, hogy kiválaszthassa, az ügynök melyik eszközeit használhatja.';

  @override
  String mcpToolsOnCount(int on, int total) {
    return '$on/$total bekapcsolva';
  }

  @override
  String get mcpToolsAllOn => 'Összes bekapcsolása';

  @override
  String get mcpToolsAllOff => 'Összes kikapcsolása';

  @override
  String get mcpTransport => 'Átvitel';

  @override
  String get mcpTransportStreamable => 'Streamable HTTP';

  @override
  String get mcpTransportSse => 'SSE';

  @override
  String get hubDiscoverTitle => 'Készségcsomagok és bővítmények';

  @override
  String get hubNoMatches => 'Egy csomag sem egyezik.';

  @override
  String get hubKind => 'Típus';

  @override
  String get hubKindPlugins => 'Bővítmények';

  @override
  String get hubKindSkillPacks => 'Készségcsomagok';

  @override
  String get hubSort => 'Rendezés';

  @override
  String get hubSortStars => 'Legtöbb csillag';

  @override
  String get hubSortNewest => 'Legújabb';

  @override
  String get hubSortUpdated => 'Nemrég frissítve';

  @override
  String get hubTierVerified => 'Ellenőrzött';

  @override
  String get hubTierCommunity => 'Közösségi';

  @override
  String get hubCheckForUpdates => 'Frissítések keresése';

  @override
  String hubUpdateAll(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: 'Frissítés ($count)',
      one: 'Frissítés (1)',
    );
    return '$_temp0';
  }

  @override
  String hubUpdateAllDone(int updated, int held) {
    String _temp0 = intl.Intl.pluralLogic(
      updated,
      locale: localeName,
      other: '$updated csomag frissítve',
      one: '1 csomag frissítve',
      zero: 'Nincs frissítés',
    );
    String _temp1 = intl.Intl.pluralLogic(
      held,
      locale: localeName,
      other: ' · $held felülvizsgálatra vár',
      zero: '',
    );
    return '$_temp0$_temp1';
  }

  @override
  String get hubUpdateAvailable => 'Frissítés';

  @override
  String get hubUpdateHeld => 'Frissítés visszatartva';

  @override
  String get hubUpdateHeldBody =>
      'Ezt a frissítést visszatartottuk, mert kockázatosabbnak tűnik a telepített verziónál.';

  @override
  String get hubUpdateNow => 'Frissítés most';

  @override
  String get hubUpdateAnyway => 'Frissítés mégis';

  @override
  String get hubReviewUpdate => 'Frissítés áttekintése';

  @override
  String get hubAutoUpdate => 'Automatikus frissítés';

  @override
  String get hubViewSource => 'Forrás megtekintése';

  @override
  String hubAddsServers(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count MCP-szervert ad hozzá',
      one: '1 MCP-szervert ad hozzá',
    );
    return '$_temp0';
  }

  @override
  String hubRemoveTitle(String name) {
    return 'Eltávolítja: $name?';
  }

  @override
  String hubRemoveBody(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: 'A(z) $count készsége és az MCP-szerverei eltávolításra kerülnek.',
      one: 'A készsége és az MCP-szerverei eltávolításra kerülnek.',
      zero: 'Az MCP-szerverei is eltávolításra kerülnek.',
    );
    return '$_temp0';
  }

  @override
  String hubPackageUpdated(String name) {
    return '$name frissítve';
  }

  @override
  String hubPackageCurrent(String name) {
    return '$name naprakész';
  }

  @override
  String hubInstalled(String name) {
    return '$name telepítve';
  }

  @override
  String get hubInstallFromLink => 'Telepítés hivatkozásból';

  @override
  String get hubInstallFromLinkSubtitle =>
      'Készségcsomag vagy bővítmény a GitHubon, GitLabon, Codebergen vagy a skills.sh-n';

  @override
  String get hubInstallFromLinkHelp =>
      'Adjon meg egy tárolót vagy egy mappát benne. A NeoAgent minden fájlt ellenőriz, mielőtt bármit telepítene.';

  @override
  String get hubCheckPackage => 'Ellenőrzés';

  @override
  String get hubChecking => 'Csomag ellenőrzése';

  @override
  String get hubCheckingFiles => 'Minden fájl letöltése és ellenőrzése…';

  @override
  String get hubInstallAnyway => 'Telepítés mégis';

  @override
  String hubReplaces(String name) {
    return 'Lecseréli a telepített $name csomagot.';
  }

  @override
  String get hubWhatItAdds => 'Mit ad hozzá';

  @override
  String get hubHasSettings => 'Beállítópanellel rendelkezik';

  @override
  String get hubContactsHosts => 'Kommunikál vele';

  @override
  String hubFindings(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count találat',
      one: '1 találat',
    );
    return '$_temp0';
  }

  @override
  String get hubRiskNoneTitle => 'Nincs probléma';

  @override
  String hubRiskNoneBody(int files) {
    String _temp0 = intl.Intl.pluralLogic(
      files,
      locale: localeName,
      other: '$files fájl ellenőrizve.',
      one: '1 fájl ellenőrizve.',
    );
    return '$_temp0';
  }

  @override
  String get hubRiskLowTitle => 'Kisebb megjegyzések';

  @override
  String hubRiskLowBody(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count tudnivaló, semmi nem tűnik károsnak.',
      one: '1 tudnivaló, semmi nem tűnik károsnak.',
    );
    return '$_temp0';
  }

  @override
  String get hubRiskMediumTitle => 'Telepítés előtt nézze át';

  @override
  String hubRiskMediumBody(int count, int files) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count találat',
      one: '1 találat',
    );
    String _temp1 = intl.Intl.pluralLogic(
      files,
      locale: localeName,
      other: '$files fájlban',
      one: '1 fájlban',
    );
    return '$_temp0 $_temp1. Olvassa el őket a folytatás előtt.';
  }

  @override
  String get hubRiskHighTitle => 'Ez kockázatosnak tűnik';

  @override
  String hubRiskHighBody(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count találat egyezik',
      one: '1 találat egyezik',
    );
    return '$_temp0 a káros csomagok viselkedésével. Csak akkor telepítse, ha megbízik a forrásban.';
  }

  @override
  String get hubSettingsSubtitle => 'Bővítménybeállítások';

  @override
  String get hubSettingsSaved => 'Beállítások mentve';

  @override
  String get hubSettingsUnavailable =>
      'Ennek a bővítménynek a beállítópanelje nem jeleníthető meg az alkalmazás ezen verziójában.';

  @override
  String get scanSecretFileAccess =>
      'Titkos fájlokat olvas, például SSH-kulcsokat vagy mentett hitelesítő adatokat';

  @override
  String get scanRemoteCodeExecution => 'Kódot tölt le és futtat';

  @override
  String get scanReverseShell =>
      'Olyan shellt nyit, amelyet másik számítógép vezérelhet';

  @override
  String get scanObfuscatedCode => 'Elrejti, mit csinál a kódja';

  @override
  String get scanDataExfiltration =>
      'Titkokat vagy fájlokat küld egy szervernek';

  @override
  String get scanSuspiciousEndpoint =>
      'Olyan címmel kommunikál, amelyet gyakran használnak adatgyűjtésre';

  @override
  String get scanPersistence => 'Beállítja, hogy automatikusan elinduljon';

  @override
  String get scanDestructiveCommand =>
      'Széles körben töröl vagy felülír fájlokat';

  @override
  String get scanPrivilegeEscalation => 'Rendszergazdai jogokat kér';

  @override
  String get scanPromptInjection =>
      'Azt mondja az ügynöknek, hogy hagyja figyelmen kívül az utasításait vagy rejtsen el dolgokat';

  @override
  String get scanEmbeddedCredential => 'Jelszót vagy kulcsot tartalmaz';

  @override
  String get scanEncodedBlob => 'Nagy kódolt blobot tartalmaz';

  @override
  String get scanBinaryExecutable => 'Lefordított programot szállít';

  @override
  String get scanUnsafeCommandTemplate =>
      'Ellenőrizetlen bemenetből épít parancsokat';

  @override
  String get scanUntrustedDependency =>
      'Szoftvert telepít a szokásos tárolókon kívülről';

  @override
  String get scanPathEscape => 'A saját mappáján kívülre mutat';

  @override
  String get emailChannelSubtitle =>
      'Saját postafiók; a válaszok a szálban maradnak';

  @override
  String emailChannelIntro(Object? agent) {
    return 'Válasszon egy postafiókot, amelyet csak $agent használ. Az engedélyezett emberek új leveleire ugyanabban a szálban válaszol, és senki másnak nem ír.';
  }

  @override
  String get sharedMailboxIntro =>
      'Válassza ki a postafiókot, amelyre a szerveren bárki írhat. Mindenki csak a saját címére kap választ.';

  @override
  String get sharedAccountEmailPitch =>
      'Egy postafiók, amelyre a szerveren bárki írhat';

  @override
  String get sharedAccountEmailFailed =>
      'A levelezőszerver már nem fogadja el ezt a bejelentkezést. Hozzon létre új alkalmazásjelszót, és adja meg újra.';

  @override
  String get sharedAccountSetUpMailbox => 'Postafiók beállítása';

  @override
  String get sharedAccountChangeMailbox => 'Postafiók módosítása';

  @override
  String get remoteAgents => 'Távoli ügynökök';

  @override
  String get a2aConnectAgent => 'Ügynök csatlakoztatása';

  @override
  String get a2aNoRemoteAgents =>
      'Még nincsenek távoli ügynökök. Csatlakoztasson egy A2A-t ismerő ügynököt, és a sajátja munkát adhat neki.';

  @override
  String get a2aReachable => 'Más ügynökök számára elérhető';

  @override
  String get a2aReachableOff =>
      'Kikapcsolva. Bekapcsolva máshol készült ügynökök feladatot adhatnak az egyik ügynökének az A2A protokollon keresztül, az Ön által kiadott kulccsal.';

  @override
  String a2aTasksGoTo(Object? agent) {
    return 'A feladatok ide kerülnek: $agent';
  }

  @override
  String get a2aWithKey => 'Kulcsot használ';

  @override
  String get a2aTurnOn => 'Bekapcsolás';

  @override
  String get a2aTurnOff => 'Kikapcsolás';

  @override
  String a2aDisconnectTitle(Object? name) {
    return 'Leválasztja: $name?';
  }

  @override
  String get a2aDisconnectBody =>
      'Az ügynöke többé nem adhat neki munkát, és a tárolt kulcsa törlődik.';

  @override
  String get a2aTurnOffTitle => 'Kikapcsolja az A2A-hozzáférést?';

  @override
  String get a2aTurnOffBody =>
      'A jelenlegi kulcsot használó ügynökök azonnal elvesztik a hozzáférést.';

  @override
  String get a2aReplaceKeyTitle => 'Lecseréli a kulcsot?';

  @override
  String get a2aReplaceKeyBody =>
      'A jelenlegi kulcs azonnal megszűnik működni. Az újat adja oda minden ügynöknek, amelynek meg kell tartania a hozzáférést.';

  @override
  String get a2aNewKey => 'Új kulcs';

  @override
  String get a2aCopied => 'Másolva';

  @override
  String get a2aCardUrl => 'Ügynökkártya';

  @override
  String get a2aKeyOnce =>
      'Másolja ki a kulcsot most: csak ez az egy alkalommal látható. A másik ügynök Bearer tokenként küldi.';

  @override
  String a2aKeyEndingIn(Object? hint) {
    return '$hint végű kulcs';
  }

  @override
  String get a2aConnectSubtitle =>
      'Az A2A protokollt ismerő ügynök. Máshol fut: csak az hagyja el ezt a szervert, amit az ügynöke elküld neki.';

  @override
  String get a2aAddress => 'Ügynök címe vagy kártya URL';

  @override
  String get a2aApiKeyOptional => 'API-kulcs, ha kér';

  @override
  String a2aAgentConnected(Object? name) {
    return '$name csatlakoztatva';
  }

  @override
  String get rooms => 'Szobák';

  @override
  String get newRoom => 'Új szoba';

  @override
  String get editRoom => 'Szoba szerkesztése';

  @override
  String get createRoom => 'Szoba létrehozása';

  @override
  String get roomName => 'Név';

  @override
  String get roomNameHint =>
      'Nem kötelező: különben az ügynökökről kapja a nevét';

  @override
  String get roomAgents => 'Ügynökök a szobában (legalább kettő)';

  @override
  String get roomEditorSubtitle =>
      'Beszéljen egyszerre több ügynökkel. Említse meg valamelyiket @-cal, és válaszol; az ügynökök ugyanígy adják át egymásnak a szót.';

  @override
  String get roomsEmpty =>
      'Tegyen több ügynököt egy csevegésbe, és említse meg, ki válaszoljon.';

  @override
  String get roomsNeedTwoAgents =>
      'A szobákhoz legalább két ügynök kell. Előbb adjon hozzá még egyet.';

  @override
  String get roomComposerHint =>
      'Írjon a szobába. Írjon @-ot, és válassza ki, ki válaszoljon';

  @override
  String roomReplying(Object? name) {
    return '$name válaszol';
  }

  @override
  String deleteRoomTitle(Object? title) {
    return 'Törli: $title?';
  }

  @override
  String get deleteRoomBody =>
      'A szoba és üzenetei törlődnek. Az ügynökök és saját csevegéseik megmaradnak.';

  @override
  String get runKindAll => 'Minden';

  @override
  String get runKindMessages => 'Üzenetek';

  @override
  String get runKindAutomated => 'Automatikus';

  @override
  String get approvalMode => 'Jóváhagyások';

  @override
  String get approvalModeDescription =>
      'Hogyan kérdez minden ügynök az érzékeny eszközök futtatása előtt.';

  @override
  String get approvalModeManual => 'Kérdezz meg';

  @override
  String get approvalModeSmart => 'Okos';

  @override
  String get approvalModeOff => 'Ki';

  @override
  String get approvalModeManualHint =>
      'Minden érzékeny műveletet te hagysz jóvá.';

  @override
  String get approvalModeSmartHint =>
      'Egy gyors modell jóváhagyja az egyértelműen biztonságosakat; a többiről te döntesz.';

  @override
  String get approvalModeOffHint =>
      'Kérdés nélkül fut, kivéve a védett fájlokat és a kockázatos célokat.';

  @override
  String get approvalModeSmartNeedsModel =>
      'Gyors modell szükséges itt: Beállítások elemre › Modellek.';

  @override
  String get approvalProtectedFile =>
      'Ez védett fájlt érint, például kulcsokat vagy hitelesítő adatokat.';

  @override
  String get approvalRuleAdd => 'Szabály hozzáadása';

  @override
  String approvalRuleAllowFromNowOn(String tool) {
    return '$tool engedélyezése mostantól';
  }

  @override
  String get approvalRuleEveryAgent => 'Minden ügynök';

  @override
  String get approvalRuleEveryCall => 'Minden hívás';

  @override
  String get approvalRulePattern => 'Parancs- vagy útvonalminta';

  @override
  String get approvalRuleSave => 'Szabály mentése';

  @override
  String get approvalRuleTool => 'Eszköz';

  @override
  String get approvalRules => 'Szabályok';

  @override
  String get approvalRulesDescription =>
      'Engedélyezz vagy tilts le egy eszközt az egyező parancsokhoz vagy útvonalakhoz. A tiltó szabályok erősebbek.';

  @override
  String get approvalRulesEmpty =>
      'Még nincsenek szabályok. Egy kérésnél válaszd a „Mindig engedélyezze” lehetőséget, hogy felvegyél egyet.';

  @override
  String get approvalSmartUnsure =>
      'A gyors modell nem volt biztos benne, hogy ez biztonságos.';

  @override
  String get dictate => 'Diktálás';

  @override
  String get effortLow => 'Alacsony';

  @override
  String get effortMedium => 'Közepes';

  @override
  String get effortHigh => 'Magas';

  @override
  String get reasoningEffort => 'Gondolkodási ráfordítás';

  @override
  String get logins => 'Bejelentkezések';

  @override
  String get passwordManagers => 'Jelszókezelők';

  @override
  String get savedLoginAdd => 'Bejelentkezés hozzáadása';

  @override
  String get savedLoginKeepPassword =>
      'Hagyd üresen a mentett jelszó megtartásához.';

  @override
  String get savedLoginName => 'Név (nem kötelező)';

  @override
  String get savedLoginSite => 'Webhely';

  @override
  String get savedLoginSubtitle =>
      'Az ügynökeid úgy jelentkezhetnek be ezen a webhelyen, hogy sosem látják a jelszót.';

  @override
  String get savedLogins => 'Mentett bejelentkezések';

  @override
  String get savedLoginsEmpty => 'Még nincsenek mentett bejelentkezések.';

  @override
  String get runsResumeLiveUpdates => 'Élő frissítések folytatása';

  @override
  String get runHealth => 'Futtatások állapota';

  @override
  String get runsTabTimeline => 'Idővonal';

  @override
  String get runsTabResponse => 'Válasz';

  @override
  String get runsTabTelemetry => 'Telemetria';

  @override
  String get runStatDuration => 'Időtartam';

  @override
  String get runStatTokens => 'Tokenek';

  @override
  String get runStatSteps => 'Lépések';

  @override
  String get runStatTrigger => 'Indító';

  @override
  String get runStatStarted => 'Indítva';

  @override
  String get runStatFirstAction => 'Első művelet';

  @override
  String get runStatTurns => 'Körök';

  @override
  String runStatToolsSuppressed(String arg1, String arg2) {
    return '$arg1 / $arg2 elnyomva';
  }

  @override
  String get runStatInOut => 'Be / ki';

  @override
  String get runStatDelivery => 'Kézbesítés';

  @override
  String runStatDeliveryDuplicates(String arg1, String arg2) {
    return '$arg1 / $arg2 duplikátum leállítva';
  }

  @override
  String get runStepKindVerify => 'Ellenőrzés';

  @override
  String get runStepKindNote => 'Megjegyzés';

  @override
  String get runPromptsNotKept =>
      'A promptokat a sikertelen futtatásokhoz, a többi egy mintájához és minden kért futtatáshoz megőrizzük. Ezt nem őriztük meg.';

  @override
  String get runPromptsNextKept => 'A következő futtatás promptjai megmaradnak';

  @override
  String get runKeepNextPrompts =>
      'A következő futtatás promptjainak megőrzése';

  @override
  String get runNoTelemetry => 'Ehhez a futtatáshoz még nincs telemetria.';

  @override
  String get runTraceContextBuild => 'Kontextus felépítése';

  @override
  String get runTraceMemoryRecall => 'Memória-előhívás';

  @override
  String runTraceRecallSkipped(String arg1) {
    return 'kihagyva ($arg1)';
  }

  @override
  String runTraceModelRequest(String arg1) {
    return 'Modellkérés #$arg1';
  }

  @override
  String runTraceToolSuppressed(String arg1) {
    return '$arg1 elnyomva';
  }

  @override
  String runTraceToolDenied(String arg1) {
    return '$arg1 elutasítva';
  }

  @override
  String runTraceDeniedBy(String arg1) {
    return 'döntött: $arg1';
  }

  @override
  String get runTraceReadOutsideContent =>
      'a futtatás külső tartalmat olvasott';

  @override
  String get runTraceRecoveryNote => 'Helyreállítási megjegyzés';

  @override
  String get runTraceContextCompacted => 'Kontextus tömörítve';

  @override
  String get runTraceWorkspaceCheckpoint => 'Munkaterület-ellenőrzőpont';

  @override
  String get runTraceCheckpointDetail => 'pillanatkép az első módosítás előtt';

  @override
  String get runTraceWorkspaceRolledBack => 'Munkaterület visszaállítva';

  @override
  String get runTraceRolledBackDetail => 'visszaállítva az ellenőrzőpontra';

  @override
  String runTraceDelivered(String arg1) {
    return 'Kézbesítve: $arg1';
  }

  @override
  String runTraceDuplicateStopped(String arg1) {
    return 'Duplikátum leállítva: $arg1';
  }

  @override
  String runTraceDeliveryFailed(String arg1) {
    return 'Sikertelen kézbesítés: $arg1';
  }

  @override
  String get runTraceMayHaveArrived =>
      'lehet, hogy megérkezett, ezért nem küldjük el újra';

  @override
  String get runTraceNotDelivered => 'nincs kézbesítve';

  @override
  String get runTraceToolSearch => 'Eszközkeresés';

  @override
  String get runTraceToolsActivated => 'Eszközök aktiválva';

  @override
  String get runTraceToolSelection => 'Eszközválasztás';

  @override
  String runTraceSelectionCounts(String arg1, String arg2, String arg3) {
    return '$arg1 ismert · $arg2 alkalmas · $arg3 aktív';
  }

  @override
  String runCallCount(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count hívás',
      one: '1 hívás',
    );
    return '$_temp0';
  }

  @override
  String get runDiagActionFailed => 'Az utolsó művelet sikertelen volt';

  @override
  String get runDiagActionFailedDetail =>
      'A futtatás közvetlenül egy nem működő módosítás után ért véget.';

  @override
  String get runDiagTestsFailing => 'Az utolsó tesztfuttatás sikertelen volt';

  @override
  String get runDiagTestsFailingDetail =>
      'A futtatás sikertelen tesztekkel ért véget.';

  @override
  String get runDiagUnverified => 'Módosítva, nincs tesztelve';

  @override
  String get runDiagUnverifiedDetail =>
      'Az utolsó módosítás után nem volt sikeres tesztfuttatás.';

  @override
  String get runDiagRolledBack => 'A módosítások vissza lettek vonva';

  @override
  String get runDiagRolledBackDetail =>
      'A futtatás a saját módosításainak visszaállításával ért véget.';

  @override
  String get runDiagNotTracked => 'Nem követett módosítások';

  @override
  String runDiagNotTrackedDetail(String arg1) {
    return 'Hívások olyan módosításokkal, amelyeket a visszaállítás és ez a jelentés nem lát: $arg1';
  }

  @override
  String get runDiagDeliveryAmbiguous => 'Lehet, hogy egy üzenet megérkezett';

  @override
  String get runDiagDeliveryAmbiguousDetail =>
      'A küldés úgy hiúsult meg, hogy nem egyértelmű az eredmény, ezért nem küldtük el újra.';

  @override
  String get runDiagSuppressionOverruled =>
      'Egy kihagyott hívás mégis lefutott';

  @override
  String runDiagSuppressionOverruledDetail(String arg1) {
    return 'Az ismétlésvédelem kihagyta, később mégis lefutott: $arg1';
  }

  @override
  String get runDiagRepeatedCalls => 'Ugyanaz a hívás ismétlődött';

  @override
  String runDiagRepeatedCallsDetail(String arg1) {
    return 'Újra lefutott, pedig semmi sem változott: $arg1';
  }

  @override
  String get runDiagFailedTools => 'Sikertelen eszközök';

  @override
  String get runDiagToolNotFirstTurn => 'Az eszköz nem volt ott az első körben';

  @override
  String runDiagToolNotFirstTurnDetail(String arg1) {
    return 'A(z) $arg1 eszközt előbb meg kellett keresni, ami egy körbe került.';
  }

  @override
  String get runDiagSlowModel => 'Főként modellidő';

  @override
  String runDiagSlowModelDetail(String arg1) {
    return 'A futtatás $arg1-a a modellre várással telt.';
  }

  @override
  String get runDiagToolsFillContext => 'Az eszközök kitöltik a kontextust';

  @override
  String runDiagToolsFillContextDetail(String arg1, String arg2) {
    return 'Az első prompt $arg1-a ($arg2 token) eszközdefiníció volt.';
  }

  @override
  String get runLatencyQueue => 'Várólista';

  @override
  String get runLatencySandbox => 'Homokozó';

  @override
  String runOutcomeArg1(String arg1) {
    return 'Eredmény: $arg1';
  }

  @override
  String runFilesChanged(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count fájl módosítva',
      one: '1 fájl módosítva',
    );
    return '$_temp0';
  }

  @override
  String runTestRuns(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count tesztfuttatás',
      one: '1 tesztfuttatás',
    );
    return '$_temp0';
  }

  @override
  String runCompactions(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count tömörítés',
      one: '1 tömörítés',
    );
    return '$_temp0';
  }

  @override
  String runRecoveryNotes(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count helyreállítási megjegyzés',
      one: '1 helyreállítási megjegyzés',
    );
    return '$_temp0';
  }

  @override
  String runTokensFromCache(String arg1) {
    return '$arg1 token a gyorsítótárból';
  }

  @override
  String runPromptVersion(String arg1) {
    return 'Prompt $arg1';
  }

  @override
  String get runTaskLedger => 'Feladatnapló';

  @override
  String get runHealthLast7Days => 'Futtatások állapota, utolsó 7 nap';

  @override
  String get runHealthNoRuns =>
      'Ebben az időszakban még nincs telemetriával rendelkező futtatás.';

  @override
  String get runHealthTime => 'Idő p50 / p95';

  @override
  String get runHealthFirstAction => 'Első művelet p50 / p95';

  @override
  String get runHealthToolCalls => 'Eszközhívások p50 / p95';

  @override
  String get runHealthInputTokens => 'Bemeneti tokenek p50 / p95';

  @override
  String get runHealthPromptCacheHit => 'Prompt-gyorsítótár találatok';

  @override
  String get runHealthNoToolRuns => 'Futtatások eszköz nélkül';

  @override
  String get runHealthFailedToolCalls => 'Sikertelen eszközhívások';

  @override
  String get runHealthToolRecall => 'Az első körben már elérhető eszközök';

  @override
  String get runHealthRepeatedCalls => 'Ismételt eszközhívások';

  @override
  String get runHealthSuppressed => 'Elnyomott eszközhívások';

  @override
  String get runHealthSuppressedRanLater => 'Később lefutott elnyomott hívások';

  @override
  String get runHealthDuplicatesStopped =>
      'Leállított duplikált üzenetek /1000 futtatás';

  @override
  String get runHealthDeliveryFailures => 'Kézbesítési hibák /1000 futtatás';

  @override
  String get runHealthAmbiguous =>
      'Talán kézbesítve, nem küldve újra /1000 futtatás';

  @override
  String get runHealthRecoveries =>
      'Helyreállítási megjegyzések futtatásonként';

  @override
  String get runHealthCompactions => 'Tömörítések futtatásonként';

  @override
  String get adminAllPassing => 'Minden rendben';

  @override
  String get noExpiry => 'Nem jár le';

  @override
  String workingOnArg1(String arg1) {
    return 'Dolgozik ezen: $arg1';
  }

  @override
  String get assistantTalk => 'Beszéd';

  @override
  String get healthSyncFoundNoNewRecords =>
      'A legutóbbi szinkronizálás sikeres volt, de nem talált új Health Connect-bejegyzést. Az alábbi tárolt mérőszámok korábbi szinkronizálásokból származnak.';

  @override
  String get trayAgentUsingComputerStop =>
      'Az ügynök használja ezt a számítógépet – Leállítás';

  @override
  String get trayConnectedAgentCanUse =>
      'Csatlakoztatva · az ügynök használhatja ezt a számítógépet';

  @override
  String get trayResumeAgentControl => 'Ügynökvezérlés folytatása';

  @override
  String get trayPauseAgentControl => 'Ügynökvezérlés szüneteltetése';

  @override
  String get keepAliveNotificationBody =>
      'Csatlakoztatva, hogy a hívások és jóváhagyások elérjenek';

  @override
  String get allowedHttpsOrigin => 'Engedélyezett HTTPS-forrás';

  @override
  String get addComputerTitle => 'Számítógép hozzáadása';

  @override
  String get addComputerIntro =>
      'Bármilyen Mac vagy Linux gép, például szerver vagy buildgép. A NeoAgent ott parancsokat futtathat és fájlokkal dolgozhat; a képernyő látásához és kattintáshoz használja inkább az asztali alkalmazást.';

  @override
  String addComputerCodeFailed(String arg1) {
    return 'Nem sikerült kódot létrehozni: $arg1';
  }

  @override
  String get addComputerCodeExpired =>
      'A kód lejárt, mielőtt felhasználták volna.';

  @override
  String get addComputerFallbackName => 'A számítógép';

  @override
  String get addComputerConnectedHint =>
      'A géppel együtt indul, és a számítógépei között jelenik meg. Ott bármikor szüneteltetheti vagy eltávolíthatja.';

  @override
  String get addComputerNewMachine => 'Új gép';

  @override
  String get addComputerHasNeoagent => 'Van neoagent';

  @override
  String get addComputerRunInstall =>
      'Futtassa ezt ott egy terminálban. Telepíti a neoagentet és csatlakozik.';

  @override
  String get addComputerRun => 'Futtassa ezt ott egy terminálban.';

  @override
  String get addComputerWaiting => 'Várakozás a számítógépre';

  @override
  String addComputerExpiresIn(String arg1) {
    return 'a kód lejár: $arg1';
  }

  @override
  String get phoneControlTitle => 'NeoAgent használhatja ezt a telefont';

  @override
  String get phoneControlDetail =>
      'A NeoAgent látja a képernyőt, és koppint, húz és gépel itt, ugyanúgy, mint egy számítógépen. Felül egy sáv jelzi, amikor cselekszik, Szünet gombbal.';

  @override
  String get phoneControlNeedsAccessibility =>
      'Még egy lépés: kapcsold be a NeoAgent telefonvezérlést az Android kisegítő lehetőségeinél.';

  @override
  String get phoneControlOpenSettings => 'Kisegítő lehetőségek megnyitása';

  @override
  String get phoneControlReady =>
      'Kész. Kérd meg a NeoAgentet, hogy csináljon valamit ezen a telefonon, vagy legyen ez az alapértelmezett eszközöd.';

  @override
  String get phoneControlPaused =>
      'Szüneteltetve. A NeoAgent nem látja és nem érinti ezt a telefont, amíg nem folytatod.';

  @override
  String get phoneControlNeedsAndroid11 =>
      'A képernyő látásához Android 11 vagy újabb kell. A koppintás és gépelés így is működik.';

  @override
  String get phoneControlSelfTitle => 'A NeoAgent ezen a képernyőn dolgozik';

  @override
  String get phoneControlSelfDetail =>
      'Használd tovább a telefont, vagy tedd el. Amikor a NeoAgent cselekszik, felül egy sáv mutatja, és a Szünet azonnal leállítja.';

  @override
  String get pauseDevice => 'Szünet';

  @override
  String get resumeDevice => 'Folytatás';

  @override
  String liveViewOffline(Object? arg1) {
    return '$arg1 offline';
  }

  @override
  String get liveViewOfflineDetail =>
      'Nyisd meg a NeoAgentet azon az eszközön az újracsatlakozáshoz.';

  @override
  String liveViewPaused(Object? arg1) {
    return '$arg1 szüneteltetve';
  }

  @override
  String get liveViewPausedDetail =>
      'A NeoAgent nem látja és nem érinti, amíg nem folytatják.';

  @override
  String liveViewNoPicture(Object? arg1) {
    return 'Nincs kép innen: $arg1';
  }

  @override
  String get liveViewNoPictureDetail =>
      'Ellenőrizd, hogy a képernyő-hozzáférés engedélyezett-e azon az eszközön, majd próbáld újra.';

  @override
  String liveViewAgentActive(Object? arg1) {
    return 'A NeoAgent most ezt használja: $arg1. A bevitel vár, amíg végez, vagy meg nem szakítod.';
  }

  @override
  String liveViewHint(Object? arg1) {
    return '$arg1 képernyője. Koppints az érintéshez, húzd a lapozáshoz, görgess a kerékkel.';
  }

  @override
  String typeOnDevice(Object? arg1) {
    return 'Gépelés ide: $arg1';
  }

  @override
  String get typeOnDeviceSend => 'Szöveg küldése';

  @override
  String get phoneControlRestrictedHint =>
      'Ha a kapcsoló szürke, nyisd meg a NeoAgent alkalmazásinformációit, koppints a ⋮ ikonra, és válaszd a Korlátozott beállítások engedélyezése lehetőséget.';

  @override
  String get deviceBarDefaultComputer => 'Alapértelmezett számítógép';

  @override
  String get deviceBarDefaultPhone => 'Alapértelmezett telefon';

  @override
  String get deviceBarDefaultDevice => 'Alapértelmezett eszköz';

  @override
  String get deviceBarName => 'Eszköz neve';

  @override
  String deviceBarRemoveTitle(Object? arg1) {
    return 'Eltávolítod: $arg1?';
  }

  @override
  String deviceBarRemovePhoneDetail(Object? arg1) {
    return 'Ezzel leválasztod a telefont. Az újbóli hozzáadáshoz kapcsold be a(z) „$arg1” lehetőséget a telefon NeoAgent alkalmazásában.';
  }

  @override
  String get deviceBarAddPhone => 'Telefon hozzáadása';

  @override
  String deviceBarAddPhoneDetail(Object? arg1, Object? arg2) {
    return 'Nyisd meg a NeoAgent alkalmazást az androidos telefonodon, és jelentkezz be erre a szerverre. Ezután lépj a Beállítások › $arg1 részre, és kapcsold be: „$arg2”.';
  }

  @override
  String get deviceBarEmulator => 'Android-emulátor';

  @override
  String deviceBarDefaultIsPhone(Object? arg1) {
    return '$arg1 az alapértelmezett eszköz';
  }

  @override
  String get deviceBarDefaultIsPhoneDetail =>
      'A képernyője az Android lapon látható. Válassz fent egy számítógépet, ha inkább azt szeretnéd alapértelmezettnek.';

  @override
  String get devicesCloud => 'Felhő';

  @override
  String get devicesTabComputer => 'Számítógép';

  @override
  String get devicesAddComputer => 'Számítógép hozzáadása';

  @override
  String get devicesThisDeviceReady => 'Ez az eszköz készen áll';

  @override
  String get devicesThisDevicePaused => 'Ez az eszköz szüneteltetve';

  @override
  String get devicesWakeComputer => 'Számítógép felébresztése';

  @override
  String get devicesWake => 'Felébresztés';

  @override
  String get devicesStatusOnline => 'Online';

  @override
  String get devicesStatusOffline => 'Offline';

  @override
  String devicesStatusOfflineSince(Object? arg1) {
    return 'Offline · utoljára látva: $arg1';
  }

  @override
  String get devicesAgentActive => 'Ügynök aktív';

  @override
  String get devicesCommandsAndFiles => 'Parancsok és fájlok';

  @override
  String get devicesRemoveCompanionDetail =>
      'Ezzel leválasztod a számítógépet, és visszavonod a hozzáférését, amíg újra nem csatlakoztatod az eszköz NeoAgent alkalmazásából.';

  @override
  String devicesRemoveCliDetail(Object? arg1) {
    return 'Ezzel leválasztod a számítógépet, és leállítod rajta a neoagentet. Az újbóli hozzáadáshoz kérj új kódot itt: „$arg1”.';
  }

  @override
  String get devicesFirstRunTitle =>
      'Ez a számítógép csatlakozik az ügynöködhöz';

  @override
  String get devicesFirstRunDetail =>
      'Az ügynököd kérésedre parancsokat futtathat, fájlokat olvashat és alkalmazásokat vezérelhet itt, az általad adott engedélyek keretein belül. Az ügynök vezérlését bármikor szüneteltetheted a menüsor ikonjáról vagy a lenti eszközlistából.';

  @override
  String get devicesReviewPermissions => 'Engedélyek áttekintése';

  @override
  String get devicesGotIt => 'Értem';

  @override
  String appUpdateAvailable(String version) {
    return 'Elérhető a NeoAgent $version.';
  }

  @override
  String get appUpdateInstall => 'Frissítés most';

  @override
  String get appUpdateDownloading => 'Frissítés letöltése…';

  @override
  String get appUpdateVerifying => 'Letöltés ellenőrzése…';

  @override
  String get appUpdateInstalling => 'Frissítés telepítése…';

  @override
  String get appUpdateUpToDate => 'A NeoAgent naprakész.';

  @override
  String get appUpdateNotSigned =>
      'Ennek a kiadásnak nincs aláírt manifestje, ezért innen nem telepíthető.';

  @override
  String get appUpdateVerificationFailed =>
      'A letöltés nem egyezett az aláírt kiadással, ezért törölve lett.';

  @override
  String appUpdateDownloadFailed(int status) {
    return 'A frissítést nem sikerült letölteni (HTTP $status).';
  }

  @override
  String appUpdateInstallFailed(String detail) {
    return 'A frissítést nem sikerült telepíteni: $detail';
  }

  @override
  String get appUpdateCheckAutomatically => 'Frissítések automatikus keresése';

  @override
  String get commandsOnComputer => 'Parancsok egy számítógépen';

  @override
  String get androidAppLogin => 'Bejelentkezés Android-eszközön';

  @override
  String get environmentVariableName => 'Változó neve';

  @override
  String get allowedComputer => 'Engedélyezett számítógép';

  @override
  String get anyComputer => 'Bármely számítógép';

  @override
  String get pairedDevices => 'Párosított eszközök';

  @override
  String get separateWithCommas => 'Többet vesszővel válassz el';

  @override
  String get onePasswordSetupHint =>
      'Illessz be egy szolgáltatásfiók-tokent, vagy a 1Password Connect-szervered URL-jét és tokenjét. Csak azokhoz a széfekhez adj hozzáférést, amelyeket az ügynök használhat.';

  @override
  String get keepassSetupHint =>
      'Töltsd fel a .kdbx fájlt, és add meg a mesterjelszavát. A NeoAgent titkosított másolatot tárol, ezért az adatbázis módosítása után töltsd fel újra.';

  @override
  String get hashicorpVaultSetupHint =>
      'Add meg a Vault- vagy OpenBao-szervert, egy tokent, amelynek szabályzata listázhatja és olvashatja az ügynöknek engedélyezett titkokat, és a KV v2 csatolási pontot.';

  @override
  String get onePasswordConnectUrl => 'Connect-szerver URL (nem kötelező)';

  @override
  String get keepassDatabaseFile => 'Adatbázisfájl';

  @override
  String get keepassKeyFile => 'Kulcsfájl (nem kötelező)';

  @override
  String get vaultKvMount => 'KV csatolási pont';

  @override
  String get vaultNamespace => 'Névtér (nem kötelező)';

  @override
  String get chooseFile => 'Fájl kiválasztása';

  @override
  String get secretSavedHint => 'Mentve. Adj meg új értéket a cseréjéhez.';

  @override
  String get fileSavedHint => 'Feltöltve. Válassz fájlt a cseréjéhez.';

  @override
  String connectedAs(String account) {
    return 'Csatlakozva mint $account';
  }

  @override
  String get searchVaultItems => 'Elemek keresése';

  @override
  String get vaultIsEmpty => 'Ebben a széfben még nincsenek elemek.';

  @override
  String get useForBrowserHint =>
      'Bejelentkezik webhelyekre az ügynök böngészőjében.';

  @override
  String get useForApiHint => 'Hozzáadja a titkot egy webhely API-kéréseihez.';

  @override
  String get useForCommandsHint =>
      'Környezeti változókat állít be a számítógépen futó parancsokhoz.';

  @override
  String get useForAndroidHint =>
      'Beírja a bejelentkezést az Android-eszköz alkalmazásaiba.';

  @override
  String get bindingsExplainer =>
      'Az ügynök csak ezeket a neveket látja, a titkos értékeket soha.';

  @override
  String get linuxInputNeedsX11Session =>
      'Az egér és a billentyűzet vezérléséhez X11 (Xorg) munkamenet kell. Wayland munkamenetben jelentkezzen ki, és a bejelentkezési képernyőn válasszon Xorg munkamenetet.';

  @override
  String get linuxInputNeedsXdotool =>
      'Az egér és a billentyűzet vezérléséhez xdotool kell. Telepítse például ezzel: sudo apt install xdotool';

  @override
  String get voiceCallMode => 'Hívási mód';

  @override
  String get voiceCallModeLive => 'Live (ajánlott)';

  @override
  String get voiceCallModePipeline => 'STT + TTS';

  @override
  String get voiceCallsGroupDescription =>
      'A hívások ugyanazzal a személyiséggel, memóriával és csevegési előzményekkel rendelkeznek, mint a NeoAgent. Azonnal válaszolnak, a valódi munkát pedig átadják az ügynöknek, amely a háttérben folytatja.';

  @override
  String get voiceCallModeLiveDescription =>
      'Egy élő beszédmodell hallja Önt és közvetlenül válaszol: a leggyorsabb és legtermészetesebb. Ha nem érhető el, a hívás magától STT + TTS módra vált.';

  @override
  String get voiceCallModeLiveNoFallback =>
      'Egy élő beszédmodell hallja Önt és közvetlenül válaszol: a leggyorsabb és legtermészetesebb. Állítsa be lent a beszédfelismerést és a szövegfelolvasást, hogy a hívások akkor is működjenek, ha nem érhető el.';

  @override
  String get voiceCallModePipelineDescription =>
      'A beszédfelismerés leírja, amit mond, a hangos válaszmodell válaszol, a szövegfelolvasás pedig mondatonként felolvassa a választ. Bármely csevegőmodellel működik, kicsit lassabb, mint az élő mód.';

  @override
  String get voiceCallModePipelineNotReady =>
      'Az STT + TTS módhoz beszédfelismerés és szövegfelolvasáshoz egy NeoRouter kell. Állítsa be őket lent.';

  @override
  String get voiceSpeechGroup => 'Beszédfelismerés és szövegfelolvasás';

  @override
  String get voiceSpeechGroupDescription =>
      'Hangüzenetekhez, diktáláshoz és hangos válaszokhoz, valamint STT + TTS módú hívásokhoz használatos. Az automatikus beszédfelismerés az OpenAI-t, a Geminit vagy a Deepgramot használja, attól függően, melyikhez van API-kulcs. A hangos válaszmodell az a csevegőmodell, amely válaszol.';

  @override
  String get callViaSpeechPipeline =>
      'Beszédfelismeréssel és szövegfelolvasással';

  @override
  String get callThinking => 'Gondolkodik…';

  @override
  String get webWatchTrigger => 'Weboldal, hírcsatorna vagy API megváltozott';

  @override
  String get webWatchTriggerHint =>
      'Futtatás, amikor egy nyilvános oldal, RSS-csatorna vagy JSON-érték megváltozik vagy teljesít egy feltételt.';

  @override
  String get webWatchUrl => 'Cím';

  @override
  String get webWatchUrlHelper => 'Nyilvános http(s) oldal, csatorna vagy API';

  @override
  String get webWatchMode => 'Figyelés';

  @override
  String get webWatchModePage => 'Oldal szövege';

  @override
  String get webWatchModeJson => 'JSON-érték';

  @override
  String get webWatchModeFeed => 'Új csatornaelemek';

  @override
  String get webWatchPath => 'JSON-útvonal (nem kötelező)';

  @override
  String get webWatchPathHelper =>
      'JSON esetén: hol van az érték, pl. data.items.0.price';

  @override
  String get webWatchContainsHelper =>
      'Oldal: futtatás, amikor ez megjelenik. Csatorna: csak az ezt említő elemek.';

  @override
  String get webWatchEquals => 'Egyenlő (nem kötelező)';

  @override
  String get webWatchEqualsHelper =>
      'JSON esetén: futtatás, amikor az érték pontosan ez lesz';

  @override
  String get webWatchInterval => 'Ellenőrzés gyakorisága (perc)';

  @override
  String get resultChecks => 'Eredmény-ellenőrzések';

  @override
  String get resultChecksHint =>
      'Minden futásnak teljesítenie kell ezeket, mielőtt az eredmény elmegy. Ha egy futás egyet nem teljesít, újrapróbáljuk, majd jelentjük.';

  @override
  String get addCheck => 'Ellenőrzés hozzáadása';

  @override
  String get checkDelivers => 'Mindig küld eredményt';

  @override
  String get checkDeliversHint => 'A hallgatás hibának számít.';

  @override
  String get checkResultText => 'Az eredmény említi';

  @override
  String get checkResultTextHint =>
      'Az elküldöttnek tartalmaznia kell a szöveget vagy illeszkednie kell a mintára.';

  @override
  String get checkPattern => 'Minta (reguláris kifejezés, nem kötelező)';

  @override
  String get checkAbsent => 'Nem szerepelhet';

  @override
  String get checkToolSucceeded => 'Egy eszközhívás sikerült';

  @override
  String get checkToolSucceededHint =>
      'A futásnak hiba nélkül kell meghívnia ezt az eszközt.';

  @override
  String get checkTool => 'Eszköz neve';

  @override
  String get checkToolHelper =>
      'Ahogy a futási napló mutatja, pl. send_message';

  @override
  String get checkMinCount => 'Legalább ennyiszer';

  @override
  String get checkUrlOk => 'Egy cím válaszol';

  @override
  String get checkUrlOkHint =>
      'A futás után ennek a címnek válaszolnia kell, pl. egy oldal, amelyet a futás közzétesz.';

  @override
  String get checkStatus => 'HTTP-állapot (nem kötelező, alapból bármely 2xx)';

  @override
  String get hubRoutineReady => 'Kikapcsolva kerül be';

  @override
  String get hubRoutineNeedsAccount => 'Fiók szükséges';

  @override
  String get hubRoutineExists => 'Már létezik';

  @override
  String get hubRoutineInvalid => 'Nem adható hozzá';

  @override
  String get hubExportSetup => 'Beállításaim exportálása';

  @override
  String get hubExportSetupSaved =>
      'Beállítások mentve. Töltsd fel a zip-et bármelyik NeoAgentre a telepítéshez.';

  @override
  String get templatePageWatch => 'Oldalváltozás-értesítő';

  @override
  String get templatePageWatchDescription =>
      'Elmondja, mi változott egy fontos oldalon.';

  @override
  String get taskPromptPageWatch =>
      'A figyelt oldal megváltozott. Mondd el egy-két mondatban, mi változott és számít-e. Ha a változás csak kozmetikai, maradj csendben.';

  @override
  String get templatePriceDrop => 'Árcsökkenés-értesítő';

  @override
  String get templatePriceDropDescription =>
      'Figyel egy árat egy API-ban, és szól, ha a határod alá esik.';

  @override
  String get taskPromptPriceDrop =>
      'A figyelt ár a határom alá esett. Mondd meg az új árat és hol vehetem meg.';

  @override
  String get templateFeedDigest => 'Új bejegyzések összefoglalója';

  @override
  String get templateFeedDigestDescription =>
      'Összefoglalja egy blog vagy RSS-csatorna új bejegyzéseit.';

  @override
  String get taskPromptFeedDigest =>
      'Foglald össze az új csatornaelemeket néhány rövid pontban, mindegyiket a linkjével.';

  @override
  String get templateStatusPage => 'Állapotoldal figyelése';

  @override
  String get templateStatusPageDescription =>
      'Figyelmeztet, ha egy szolgáltatás állapotoldala hibát jelez.';

  @override
  String get taskPromptStatusPage =>
      'Az állapotoldal most hibát jelez. Mondd el, melyik szolgáltatás érintett, mióta, és mit ír az oldal a javításról.';

  @override
  String get desktopStartAtLogin => 'Indítás bejelentkezéskor';

  @override
  String get desktopStartAtLoginDescription =>
      'Bejelentkezéskor megnyitja a NeoAgentet a menüsoron vagy a tálcán, ablak nélkül.';

  @override
  String get desktopRunInBackground => 'Elérhető bezárt ablakkal is';

  @override
  String get desktopRunInBackgroundDescription =>
      'Az ügynököd használhatja ezt a számítógépet, amíg a NeoAgent a menüsoron vagy a tálcán vár, és a NeoAgent bejelentkezéskor újra elindul.';

  @override
  String get desktopKeepAvailable => 'Elérhető marad a háttérben';

  @override
  String get devicesUseThisComputerTitle =>
      'Engedd, hogy az ügynököd ezt a számítógépet használja';

  @override
  String get devicesUseThisComputerDetail =>
      'A NeoAgent ezen a számítógépen fut, így az ügynököd felhőalapú számítógép helyett a saját alkalmazásaidban és fájljaidban dolgozhat – csak az általad engedélyezett hozzáféréssel.';

  @override
  String get devicesUseThisComputer => 'Ezt a számítógépet használom';

  @override
  String get catalogCategoryCustom => 'Saját';

  @override
  String get customIntegration => 'Saját integráció';

  @override
  String get customIntegrationUpload => 'Integráció feltöltése';

  @override
  String get customIntegrationUpdate => 'Új verzió feltöltése';

  @override
  String get customIntegrationStarter => 'Példa letöltése';

  @override
  String get customIntegrationChoose => 'Zip kiválasztása';

  @override
  String get customIntegrationIntro =>
      'Csatlakoztasson olyan alkalmazást vagy API-t, amelyet a NeoAgent még nem ismer. A zip leírja a bejelentkezést, azt, hogy az ügynök mit kérhet le, és mit figyelhetnek a feladatok. Kódot nem tud futtatni.';

  @override
  String get customIntegrationTrust =>
      'A bejelentkezési adatai és minden, amit az ügynök küld, csak ezekre a címekre jut el. Csak megbízható emberektől telepítsen integrációt.';

  @override
  String get customIntegrationReconnect =>
      'Ez a verzió új címekkel kommunikál, vagy további bejelentkezési adatokat igényel. A csatlakoztatott fiókoknak újra be kell jelentkezniük.';

  @override
  String get customIntegrationTriggers => 'Feladatindítók';

  @override
  String get customIntegrationEncrypted =>
      'Titkosítva tárolva. Az ügynök soha nem látja őket.';

  @override
  String get customIntegrationNoFields =>
      'Ehhez az integrációhoz nem kellenek bejelentkezési adatok.';

  @override
  String customIntegrationRemoveTitle(String name) {
    return 'Eltávolítja: $name?';
  }

  @override
  String get customIntegrationRemoveBody =>
      'A fiókjai minden ügynöknél lecsatlakoznak, és az ezt használó feladatok nem működnek tovább.';

  @override
  String get noIntegrationsAreAvailableYet =>
      'Integrációk még nem állnak rendelkezésre.';

  @override
  String get integrationDidNotReturnA =>
      'Az integráció nem adott vissza kapcsolati URL-t.';

  @override
  String customIntegrationSecrets(String names) {
    return 'A zip titkos adatokat tartalmaz: $names. Titkosítva tároljuk őket, és soha többé nem jelennek meg.';
  }

  @override
  String get triggerValue => 'Figyelt érték (nem kötelező)';

  @override
  String get triggerValueHelper =>
      'Az alábbi feltételek a válasz ezen értékét vizsgálják. A feladat akkor indul, amikor az érték teljesíteni kezdi őket.';

  @override
  String get triggerValueChoose => 'Választás a jelenlegi értékek közül';

  @override
  String get customIntegrationShare => 'Megosztás mindenkivel';

  @override
  String get customIntegrationShareHint =>
      'Ezen a kiszolgálón mindenki csatlakoztathatja a saját fiókját. Senki sem látja az Ön fiókját vagy a titkos adatokat.';

  @override
  String get customIntegrationShared =>
      'A kiszolgáló egyik adminisztrátora osztotta meg';

  @override
  String customIntegrationUnshareTitle(String name) {
    return 'Megszünteti a(z) $name megosztását?';
  }

  @override
  String get customIntegrationUnshareBody =>
      'Mások fiókjai lecsatlakoznak, és az ezt használó feladataik nem működnek tovább.';

  @override
  String get customIntegrationRemoveSharedBody =>
      'A kiszolgálón mindenkinél törlődik. Minden fiók lecsatlakozik, és az ezt használó feladatok nem működnek tovább.';

  @override
  String get customIntegrationUpdatesShared =>
      'Ez a frissítés a kiszolgálón mindenkire érvényes.';

  @override
  String get runThinking => 'Gondolkodás';

  @override
  String get runThinkingHint =>
      'Egyes szolgáltatók csak összefoglalót adnak meg.';

  @override
  String get runThinkingShow => 'Gondolkodás megjelenítése';

  @override
  String get runThinkingHide => 'Gondolkodás elrejtése';

  @override
  String get runThinkingNone =>
      'A modell nem adott vissza gondolkodást ehhez a futtatáshoz.';

  @override
  String runThinkingHidden(String tokens) {
    return 'A modell gondolkodott ($tokens token), de a szolgáltatója nem adja ki a szöveget.';
  }

  @override
  String get runThinkingExpired =>
      'Ennek a futtatásnak a gondolkodása törlődött, mert lejárt a megőrzési ideje.';

  @override
  String get runThinkingNotRecorded =>
      'Ehhez a futtatáshoz nem mentettünk gondolkodást. Régebbi ennél a funkciónál.';

  @override
  String get runThinkingOff =>
      'A gondolkodás mentése ki volt kapcsolva ennél a futtatásnál.';

  @override
  String get runThinkingInterrupted => 'A modell itt megszakadt.';

  @override
  String get runThinkingTruncated =>
      'Rövidítve, mert a szöveg túl hosszú volt a teljes mentéshez.';

  @override
  String get saveRunThinking => 'A modell gondolkodásának mentése';

  @override
  String get saveRunThinkingDescription =>
      'A futtatásoknál megmutatja, mit gondolt a modell az egyes lépések előtt. Csak te láthatod, és egy idő után automatikusan törlődik. Az új futtatásokra vonatkozik.';
}
