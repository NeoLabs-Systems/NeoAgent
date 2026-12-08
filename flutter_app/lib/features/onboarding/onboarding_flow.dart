/// Every page onboarding can show, in flow order. Progress is remembered by
/// name, so pages can be added anywhere without moving anyone's place.
enum OnboardingPage {
  intro,
  server,
  model,
  computer,
  messaging,
  routines,
  ready,
}

/// How this person gets to a working AI model, if they still need one.
enum OnboardingAiSetup {
  /// A model already works; nobody is asked.
  none,

  /// An admin connects a provider for the whole server.
  server,

  /// Anyone else connects one for their own account.
  personal,
}

/// Which AI step a person needs: admins set up the server for everyone,
/// everyone else can only bring their own.
OnboardingAiSetup onboardingAiSetup({
  required bool hasModel,
  required bool isAdmin,
}) {
  if (hasModel) return OnboardingAiSetup.none;
  return isAdmin ? OnboardingAiSetup.server : OnboardingAiSetup.personal;
}

/// The pages this person actually needs: nobody is asked for what is already
/// settled or shown a page where nothing can be done yet.
List<OnboardingPage> onboardingPages({
  required OnboardingAiSetup aiSetup,
  required bool hasComputerChoice,
  required bool hasRoutines,
}) {
  return <OnboardingPage>[
    OnboardingPage.intro,
    if (aiSetup == OnboardingAiSetup.server) OnboardingPage.server,
    if (aiSetup == OnboardingAiSetup.personal) OnboardingPage.model,
    if (hasComputerChoice) OnboardingPage.computer,
    OnboardingPage.messaging,
    if (hasRoutines) OnboardingPage.routines,
    OnboardingPage.ready,
  ];
}

/// Where to reopen: the remembered page, or the next one still in the flow if
/// that page has since dropped out.
OnboardingPage resumeOnboardingPage(
  List<OnboardingPage> pages,
  String? stored,
) {
  OnboardingPage? remembered;
  for (final page in OnboardingPage.values) {
    if (page.name == stored) remembered = page;
  }
  if (remembered == null) return pages.first;
  return pages.firstWhere(
    (page) => page.index >= remembered!.index,
    orElse: () => OnboardingPage.ready,
  );
}
