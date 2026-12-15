import 'dart:convert';

import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:neoagent_flutter/main.dart';
import 'package:neoagent_flutter/src/backend_client.dart';
import 'package:neoagent_flutter/src/health_bridge.dart';

import '../support/scripted_http_client.dart';

const _hint =
    'To use a NeoRouter mailbox, allow this app to send from it in NeoRouter '
    'under API keys → Email access.';

Map<String, dynamic> _emailView({
  required bool connected,
  String mailbox = '',
}) {
  return <String, dynamic>{
    'configured': mailbox.isNotEmpty,
    'missing': mailbox.isEmpty
        ? <String>['Sender address', 'SMTP host']
        : <String>[],
    'settings': <String, dynamic>{
      'smtpPort': 587,
      'tokenTtlHours': 24,
      'smtpPasswordConfigured': false,
      'from': '',
      'smtpHost': '',
      if (mailbox.isNotEmpty) 'neorouterMailbox': mailbox,
    },
    if (connected) 'neorouterConnected': true,
  };
}

Future<void> _openConfig(WidgetTester tester, ScriptedHttpClient http) async {
  tester.view.physicalSize = const Size(1400, 4000);
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.resetPhysicalSize);
  addTearDown(tester.view.resetDevicePixelRatio);
  final controller = NeoAgentController(
    backendClient: BackendClient(httpClient: http),
    healthBridge: HealthBridge(),
  );
  controller.backendUrl = 'http://localhost:3333';
  addTearDown(controller.dispose);
  await tester.pumpWidget(
    MaterialApp(
      home: Scaffold(body: AdminPanel(controller: controller)),
    ),
  );
  await tester.pumpAndSettle();
  await tester.tap(find.text('Configuration'));
  await tester.pump();
  await tester.pump(const Duration(milliseconds: 500));
  await tester.pumpAndSettle();
}

void main() {
  testWidgets('without NeoRouter the email card shows only SMTP', (
    tester,
  ) async {
    final http = ScriptedHttpClient((method, uri, body) {
      if (uri.path == '/api/admin/config/email') {
        return jsonResponse(200, _emailView(connected: false));
      }
      return jsonResponse(200, <String, dynamic>{});
    });
    await _openConfig(tester, http);
    expect(find.text('SMTP host'), findsOneWidget);
    expect(find.text('Send with'), findsNothing);
    expect(find.text(_hint), findsNothing);
    expect(
      http.requests.where((r) => r.$2.path.endsWith('/neorouter-mailboxes')),
      isEmpty,
    );
    await tester.pumpWidget(const SizedBox.shrink());
  });

  testWidgets('NeoRouter without an allowed mailbox shows the hint', (
    tester,
  ) async {
    final http = ScriptedHttpClient((method, uri, body) {
      switch (uri.path) {
        case '/api/admin/config/email':
          return jsonResponse(200, _emailView(connected: true));
        case '/api/admin/config/email/neorouter-mailboxes':
          return jsonResponse(200, <String, dynamic>{
            'connected': true,
            'mailboxes': <Object>[],
          });
      }
      return jsonResponse(200, <String, dynamic>{});
    });
    await _openConfig(tester, http);
    expect(find.text(_hint), findsOneWidget);
    expect(find.text('Send with'), findsNothing);
    expect(find.text('SMTP host'), findsOneWidget);
    await tester.pumpWidget(const SizedBox.shrink());
  });

  testWidgets('picking a NeoRouter mailbox hides SMTP and saves its id', (
    tester,
  ) async {
    final saves = <Map<String, dynamic>>[];
    final http = ScriptedHttpClient((method, uri, body) {
      switch (uri.path) {
        case '/api/admin/config/email':
          if (method == 'PUT') {
            final payload = jsonDecode(body! as String) as Map<String, dynamic>;
            saves.add(payload);
            return jsonResponse(200, <String, dynamic>{
              'ok': true,
              ..._emailView(
                connected: true,
                mailbox: payload['neorouterMailbox'] as String,
              ),
            });
          }
          return jsonResponse(200, _emailView(connected: true));
        case '/api/admin/config/email/neorouter-mailboxes':
          return jsonResponse(200, <String, dynamic>{
            'connected': true,
            'mailboxes': <Map<String, dynamic>>[
              <String, dynamic>{
                'id': 'mb_team',
                'name': 'Team',
                'emailAddress': 'team@example.com',
                'displayName': 'Team',
              },
            ],
          });
      }
      return jsonResponse(200, <String, dynamic>{});
    });
    await _openConfig(tester, http);
    expect(find.text('Send with'), findsOneWidget);
    expect(find.text('SMTP server (below)'), findsOneWidget);
    expect(find.text(_hint), findsNothing);
    expect(find.text('SMTP host'), findsOneWidget);

    await tester.tap(find.text('SMTP server (below)'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Team (team@example.com)').last);
    await tester.pumpAndSettle();
    expect(find.text('SMTP host'), findsNothing);
    expect(find.text('Sender address'), findsNothing);
    expect(
      find.text(
        'Account email is sent from this NeoRouter mailbox, so no SMTP server '
        'is needed.',
      ),
      findsOneWidget,
    );

    await tester.tap(find.text('Save email settings'));
    await tester.pumpAndSettle();
    expect(saves, hasLength(1));
    expect(saves.single['neorouterMailbox'], 'mb_team');
    expect(find.text('SMTP host'), findsNothing);
    expect(find.text('Team (team@example.com)'), findsOneWidget);
    await tester.pumpWidget(const SizedBox.shrink());
  });
}
