import 'package:flutter/foundation.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:neoagent_flutter/main.dart';
import 'package:neoagent_flutter/src/backend_client.dart';
import 'package:neoagent_flutter/src/health_bridge.dart';

/// Pumps the app shell at [size] and returns the controller driving it.
Future<NeoAgentController> pumpShell(
  WidgetTester tester,
  Size size, {
  List<AgentProfile> agents = const <AgentProfile>[],
}) async {
  tester.view.physicalSize = size;
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.resetPhysicalSize);
  addTearDown(tester.view.resetDevicePixelRatio);
  // The chat composer's dictation plugin has no implementation under test.
  TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger
      .setMockMethodCallHandler(
        const MethodChannel('com.llfbandit.record/messages'),
        (call) async => null,
      );

  final controller = NeoAgentController(
    backendClient: BackendClient(),
    healthBridge: HealthBridge(),
  );
  controller.agentProfiles = agents;
  controller.isBooting = false;
  controller.hasLoadedInitialData = true;
  addTearDown(controller.dispose);

  await tester.pumpWidget(
    MaterialApp(
      home: ListenableBuilder(
        listenable: controller,
        builder: (context, _) => HomeView(controller: controller),
      ),
    ),
  );
  await tester.pump();
  return controller;
}

void main() {
  testWidgets('one account agent can start a separate named room', (
    tester,
  ) async {
    await pumpShell(
      tester,
      const Size(1440, 900),
      agents: [
        AgentProfile.fromJson({
          'id': 'solo',
          'slug': 'main',
          'displayName': 'My agent',
        }),
      ],
    );
    await tester.tap(find.byTooltip('Switch agent'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('New room'));
    await tester.pumpAndSettle();
    final selected = find.widgetWithText(FilterChip, 'My agent');
    expect(tester.widget<FilterChip>(selected).selected, isTrue);
    final create = find.widgetWithText(FilledButton, 'Create room');
    expect(tester.widget<FilledButton>(create).onPressed, isNotNull);
    await tester.tap(selected);
    await tester.pump();
    expect(tester.widget<FilledButton>(create).onPressed, isNull);
  });

  testWidgets('a phone navigates by the group tabs, not a drawer', (
    tester,
  ) async {
    final controller = await pumpShell(tester, const Size(390, 844));

    expect(find.byType(Drawer), findsNothing);
    expect(find.byIcon(Icons.menu), findsNothing);

    for (final group in SidebarGroup.values) {
      if (group == SidebarGroup.admin) continue;
      expect(
        find.text(group.label),
        findsWidgets,
        reason: '${group.label} should have a tab',
      );
    }
    // The Admin tab is only for admin accounts; this one isn't.
    expect(find.text(SidebarGroup.admin.label), findsNothing);

    await tester.tap(find.text(SidebarGroup.automation.label).last);
    await tester.pumpAndSettle();
    expect(controller.selectedSection, AppSection.devices);
  });

  testWidgets('a group opens its sections as chips on a phone', (tester) async {
    final controller = await pumpShell(tester, const Size(390, 844));

    controller.setSelectedSection(AppSection.devices);
    await tester.pumpAndSettle();

    // Every section in Automation stays reachable from the chip row; the row
    // scrolls when the group is long, so later chips need a drag first.
    expect(find.text('Routines'), findsWidgets);
    await tester.dragUntilVisible(
      find.text('Memory'),
      find.byKey(const ValueKey<String>('mobile-section-chips')),
      const Offset(-120, 0),
    );
    await tester.pumpAndSettle();

    await tester.tap(find.text('Memory').first);
    await tester.pumpAndSettle();
    expect(controller.selectedSection, AppSection.memory);
  });

  testWidgets('every settings page is one tap from the Settings tab', (
    tester,
  ) async {
    final controller = await pumpShell(tester, const Size(390, 844));

    await tester.tap(find.text(SidebarGroup.settings.label).last);
    await tester.pumpAndSettle();
    expect(controller.selectedSection, AppSection.settings);
    // Account and app settings share one list; there is no second menu.
    expect(find.text('Profile'), findsOneWidget);
    expect(find.text('Account settings'), findsNothing);

    await tester.tap(find.text('Sign-in & security'));
    await tester.pumpAndSettle();
    expect(controller.settingsPage, SettingsPage.security);

    // Back returns to the list rather than leaving Settings.
    await tester.tap(find.byIcon(Icons.arrow_back_ios_new_rounded));
    await tester.pumpAndSettle();
    expect(controller.settingsPage, isNull);
    expect(controller.selectedSection, AppSection.settings);
  });

  testWidgets('an account page opened from app settings stays open', (
    tester,
  ) async {
    final controller = await pumpShell(tester, const Size(1440, 900));

    controller.openSettings(SettingsPage.models);
    await tester.pumpAndSettle();

    // Moving between app and account pages once remounted the whole settings
    // screen, which then always reopened on the account page.
    await tester.tap(find.text('Usage'));
    await tester.pumpAndSettle();
    expect(controller.settingsPage, SettingsPage.usage);
    expect(find.text('Usage & limits'), findsOneWidget);

    await tester.tap(find.text('Sign-in & security'));
    await tester.pumpAndSettle();
    expect(controller.settingsPage, SettingsPage.security);
    expect(find.text('Active sessions'), findsOneWidget);
  });

  testWidgets('desktop keeps the sidebar and grows no bottom bar', (
    tester,
  ) async {
    await pumpShell(tester, const Size(1440, 900));

    expect(
      find.text('CONTROL SURFACE'),
      findsOneWidget,
    ); // the rail lockup only
    expect(find.byType(Drawer), findsNothing);
    final scaffold = tester.widget<Scaffold>(find.byType(Scaffold).first);
    expect(scaffold.bottomNavigationBar, isNull);
  });

  testWidgets('desktop settings list the System page', (tester) async {
    debugDefaultTargetPlatformOverride = TargetPlatform.macOS;
    addTearDown(() => debugDefaultTargetPlatformOverride = null);
    final controller = await pumpShell(tester, const Size(1440, 900));

    controller.setSelectedSection(AppSection.settings);
    await tester.pumpAndSettle();

    expect(find.text(SettingsPage.system.label), findsWidgets);
    debugDefaultTargetPlatformOverride = null;
  });

  testWidgets('an empty chat greets with the date', (tester) async {
    await pumpShell(tester, const Size(1440, 900));

    expect(find.textContaining('Good '), findsOneWidget);
    expect(find.text('How can I help?'), findsNothing);
    // A fresh account has no run to pick up yet.
    expect(find.text('Summarise my last run'), findsNothing);
  });
}
