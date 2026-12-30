import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:neoagent_flutter/main.dart';
import 'package:neoagent_flutter/src/backend_client.dart';
import 'package:neoagent_flutter/src/health_bridge.dart';
import 'package:neoagent_flutter/src/l10n/app_language.dart';
import 'package:neolabs_flutter/neolabs_flutter.dart';

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  setUp(() {
    currentAppLanguage = AppLanguage.english;
    TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger
        .setMockMethodCallHandler(
          const MethodChannel('com.llfbandit.record/messages'),
          (_) async => null,
        );
  });

  testWidgets('a settings page opens on every tap in the rail', (tester) async {
    tester.view.physicalSize = const Size(1280, 1400);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    final controller = NeoAgentController(
      backendClient: BackendClient(),
      healthBridge: HealthBridge(),
    )..user = <String, dynamic>{'username': 'test'};
    await tester.pumpWidget(
      MaterialApp(
        home: Scaffold(
          body: ListenableBuilder(
            listenable: controller,
            builder: (context, _) => SettingsPanel(controller: controller),
          ),
        ),
      ),
    );
    await tester.pump(const Duration(seconds: 1));

    for (final page in <SettingsPage>[
      SettingsPage.usage,
      SettingsPage.team,
      SettingsPage.agents,
      SettingsPage.general,
      SettingsPage.profile,
    ]) {
      await tester.tap(
        find.widgetWithText(NeoSettingsNavRailItem, page.label),
      );
      await tester.pump();
      await tester.pump(const Duration(seconds: 1));
      expect(controller.settingsPage, page);
      expect(find.text(page.description), findsOneWidget);
    }
    await tester.pumpWidget(const SizedBox());
    controller.dispose();
  });

  testWidgets('Teams settings page renders groups and is searchable', (
    tester,
  ) async {
    tester.view.physicalSize = const Size(1280, 1400);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);

    final controller = NeoAgentController(
      backendClient: BackendClient(),
      healthBridge: HealthBridge(),
    )
      ..user = <String, dynamic>{'id': 1, 'username': 'alex', 'display_name': 'Alex'}
      ..accessSummary = AccessSummary(
        isAdmin: false,
        catalog: const <String>['shell', 'file_write', 'network_write'],
        maxDepth: 2,
        permissions: const <AccessPermission>[
          AccessPermission(key: 'shell', allowed: true, editable: true, setBy: null),
          AccessPermission(key: 'file_write', allowed: true, editable: true, setBy: null),
          AccessPermission(key: 'network_write', allowed: true, editable: true, setBy: null),
        ],
        managedBy: null,
        managing: <ManagedAccount>[
          ManagedAccount(
            person: const AccessPerson(id: 2, username: 'sam', displayName: 'Sam'),
            since: DateTime(2026, 12, 1),
            permissions: const <AccessPermission>[
              AccessPermission(
                key: 'shell',
                allowed: false,
                editable: true,
                setBy: AccessPerson(id: 1, username: 'alex', displayName: 'Alex'),
              ),
              AccessPermission(
                key: 'file_write',
                allowed: true,
                editable: true,
                setBy: AccessPerson(id: 1, username: 'alex', displayName: 'Alex'),
              ),
            ],
          ),
        ],
        invites: <DelegationInvite>[
          DelegationInvite(
            id: 'inv-1',
            label: "Sam's laptop",
            permissions: const <String>['file_write'],
            singleUse: true,
            useCount: 0,
            expiresAt: DateTime(2027, 1, 5),
            createdAt: DateTime(2026, 12, 29),
            status: 'active',
          ),
        ],
      );

    controller.openSettings(SettingsPage.team);
    await tester.pumpWidget(
      MaterialApp(
        home: Scaffold(
          body: ListenableBuilder(
            listenable: controller,
            builder: (context, _) => SettingsPanel(controller: controller),
          ),
        ),
      ),
    );
    await tester.pump();
    await tester.pump(const Duration(milliseconds: 200));

    // New Team category and Teams page in the rail & header.
    expect(find.text('TEAM'), findsWidgets);
    expect(find.widgetWithText(NeoSettingsNavRailItem, 'Teams'), findsOneWidget);
    expect(find.text('Managed by'), findsOneWidget);
    expect(find.text('Managing'), findsOneWidget);
    expect(find.text('Invite links'), findsOneWidget);
    expect(find.text('How teams work'), findsOneWidget);
    expect(find.text('Sam'), findsOneWidget);
    expect(find.text("Sam's laptop"), findsOneWidget);
    // Uses Settings groups and cards rather than legacy SectionCard.
    expect(find.byType(NeoSettingsGroup), findsNWidgets(4));

    // Searching "invite" surfaces the Teams Invite links setting.
    await tester.enterText(find.byType(TextField).first, 'invite');
    await tester.pump();
    expect(find.text('Invite links'), findsOneWidget);

    await tester.pumpWidget(const SizedBox());
    controller.dispose();
  });
}
