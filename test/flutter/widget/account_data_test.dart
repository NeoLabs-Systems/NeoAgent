import 'dart:convert';

import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:neoagent_flutter/main.dart';
import 'package:neoagent_flutter/src/backend_client.dart';
import 'package:neoagent_flutter/src/health_bridge.dart';

import '../support/scripted_http_client.dart';

Map<String, dynamic> _body(Object? raw) => raw == null
    ? const <String, dynamic>{}
    : jsonDecode(raw as String) as Map<String, dynamic>;

Future<NeoAgentController> _signedIn(
  WidgetTester tester,
  ScriptedHttpClient http,
  SettingsPage page,
) async {
  tester.view.physicalSize = const Size(1000, 2400);
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.resetPhysicalSize);
  addTearDown(tester.view.resetDevicePixelRatio);
  final controller = NeoAgentController(
    backendClient: BackendClient(httpClient: http),
    healthBridge: HealthBridge(),
  )..user = <String, dynamic>{'username': 'neo', 'hasPassword': true};
  addTearDown(controller.dispose);
  await tester.pumpWidget(
    MaterialApp(
      home: Scaffold(
        body: SingleChildScrollView(
          child: AccountSettingsPanel(controller: controller, page: page),
        ),
      ),
    ),
  );
  await tester.pumpAndSettle();
  return controller;
}

void main() {
  testWidgets('deleting the account asks for the username and password', (
    tester,
  ) async {
    final http = ScriptedHttpClient((method, uri, body) {
      if (uri.path == '/api/account/delete') {
        final sent = _body(body);
        if (sent['currentPassword'] != 'Tr0ub4dor&3') {
          return jsonResponse(401, <String, dynamic>{
            'error': 'Current password is incorrect.',
            'code': 'WRONG_PASSWORD',
          });
        }
        return jsonResponse(200, <String, dynamic>{
          'ok': true,
          'tablesCleared': 3,
        });
      }
      return jsonResponse(200, <String, dynamic>{});
    });
    await _signedIn(tester, http, SettingsPage.profile);

    await tester.tap(find.widgetWithText(OutlinedButton, 'Delete account'));
    await tester.pumpAndSettle();
    final dialog = find.byType(AlertDialog);
    expect(dialog, findsOneWidget);
    final fields = find.descendant(
      of: dialog,
      matching: find.byType(TextField),
    );
    expect(fields, findsNWidgets(2));

    await tester.enterText(fields.at(0), 'wrong');
    await tester.enterText(fields.at(1), 'neo');
    await tester.pump();
    await tester.tap(
      find.descendant(of: dialog, matching: find.byType(FilledButton)),
    );
    await tester.pumpAndSettle();
    expect(find.text('Current password is incorrect.'), findsOneWidget);

    await tester.enterText(fields.at(0), 'Tr0ub4dor&3');
    await tester.pump();
    await tester.tap(
      find.descendant(of: dialog, matching: find.byType(FilledButton)),
    );
    await tester.pumpAndSettle();
    final deletes = http.requests
        .where((r) => r.$2.path == '/api/account/delete')
        .toList();
    expect(deletes, hasLength(2));
    expect(_body(deletes.last.$3), <String, dynamic>{
      'currentPassword': 'Tr0ub4dor&3',
      'confirmUsername': 'neo',
    });
    expect(find.byType(AlertDialog), findsNothing);
    expect(
      http.requests.any((r) => r.$2.path == '/api/auth/logout'),
      isTrue,
      reason: 'a deleted account signs out',
    );
    await tester.pumpWidget(const SizedBox.shrink());
  });

  testWidgets('the session list ends the other sessions', (tester) async {
    var sessions = <Map<String, dynamic>>[
      <String, dynamic>{
        'id': 1,
        'current': true,
        'userAgent': 'Mozilla/5.0 (Macintosh) Firefox/140.0',
        'location': 'Private network',
        'lastSeenAt': '2026-11-28 10:00:00',
      },
      <String, dynamic>{
        'id': 2,
        'current': false,
        'userAgent': 'Mozilla/5.0 (iPhone) Version/18 Safari/605',
        'location': 'Unknown',
      },
    ];
    final http = ScriptedHttpClient((method, uri, body) {
      if (uri.path == '/api/account/sessions/revoke-all') {
        sessions = sessions.where((s) => s['current'] == true).toList();
      }
      if (uri.path.startsWith('/api/account/sessions')) {
        return jsonResponse(200, <String, dynamic>{'sessions': sessions});
      }
      return jsonResponse(200, <String, dynamic>{});
    });
    await _signedIn(tester, http, SettingsPage.security);

    expect(find.text('macOS · Firefox'), findsOneWidget);
    expect(find.text('iPhone · Safari'), findsOneWidget);
    await tester.tap(find.text('Sign out everywhere'));
    await tester.pumpAndSettle();
    expect(find.byType(AlertDialog), findsOneWidget);
    await tester.tap(
      find.descendant(
        of: find.byType(AlertDialog),
        matching: find.widgetWithText(FilledButton, 'Sign out everywhere'),
      ),
    );
    await tester.pumpAndSettle();
    expect(
      http.requests.where(
        (r) =>
            r.$1 == 'POST' && r.$2.path == '/api/account/sessions/revoke-all',
      ),
      hasLength(1),
    );
    expect(find.text('iPhone · Safari'), findsNothing);
    expect(find.text('macOS · Firefox'), findsOneWidget);
    await tester.pumpWidget(const SizedBox.shrink());
  });
}
