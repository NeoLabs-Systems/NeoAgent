import 'dart:convert';

import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:neoagent_flutter/main.dart';
import 'package:neoagent_flutter/src/backend_client.dart';
import 'package:neoagent_flutter/src/health_bridge.dart';
import 'package:neoagent_flutter/src/l10n/app_language.dart';

/// Answers for the library, with a cloud computer that is on or not.
class _Backend extends BackendClient {
  bool on = true;
  final List<String> asked = <String>[];

  static Map<String, dynamic> _entry(Map<String, dynamic> values) =>
      <String, dynamic>{'at': '2026-12-01T10:00:00.000Z', ...values};

  @override
  Future<Map<String, dynamic>> getMap(
    String baseUrl,
    String path, {
    bool allowUnauthorized = false,
  }) async {
    asked.add(path);
    final uri = Uri.parse(path);
    if (uri.path == '/api/library/folder') {
      return <String, dynamic>{
        'items': <dynamic>[
          _entry(<String, dynamic>{
            'id': 'folder:drafts',
            'type': 'folder',
            'kind': 'file',
            'title': 'drafts',
            'device': 'cloud',
            'path': '${uri.queryParameters['path']}/drafts',
          }),
        ],
      };
    }
    return <String, dynamic>{
      'items': <dynamic>[
        _entry(<String, dynamic>{
          'id': 'file:cloud:reports/q3.csv',
          'type': 'file',
          'kind': 'file',
          'title': 'q3.csv',
          'name': 'q3.csv',
          'contentType': 'text/csv',
          'size': 20,
          'device': 'cloud',
          'path': 'reports/q3.csv',
          'content': '/api/library/file?device=cloud&path=reports%2Fq3.csv',
        }),
        _entry(<String, dynamic>{
          'id': 'link:https://example.com/a',
          'type': 'link',
          'kind': 'link',
          'title': 'A page',
          'url': 'https://example.com/a',
        }),
      ],
      'computers': <dynamic>[
        <String, dynamic>{'id': 'cloud', 'state': on ? 'on' : 'off'},
        <String, dynamic>{'id': 'sandbox', 'state': 'on'},
      ],
    };
  }

  @override
  Future<Uint8List> fetchBinary(String baseUrl, String path) async =>
      utf8.encode('Month,Total\nMay,1200');
}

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

  Future<_Backend> open(
    WidgetTester tester,
    Size size, {
    bool on = true,
  }) async {
    tester.view.physicalSize = size;
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    final backend = _Backend()..on = on;
    final controller = NeoAgentController(
      backendClient: backend,
      healthBridge: HealthBridge(),
    );
    addTearDown(controller.dispose);
    await tester.pumpWidget(
      MaterialApp(
        home: Scaffold(body: LibraryPanel(controller: controller)),
      ),
    );
    await tester.pumpAndSettle();
    return backend;
  }

  testWidgets('shows a table beside the list and leads to its folder', (
    tester,
  ) async {
    final backend = await open(tester, const Size(1400, 900));
    await tester.tap(find.text('q3.csv'));
    await tester.pumpAndSettle();
    expect(find.text('Total'), findsOneWidget);
    expect(find.text('1200'), findsOneWidget);
    expect(find.text('A page'), findsOneWidget);

    await tester.tap(find.text('Show in folder'));
    await tester.pumpAndSettle();
    expect(backend.asked.last, '/api/library/folder?device=cloud&path=reports');
    expect(find.text('A page'), findsNothing);
    await tester.tap(find.text('drafts'));
    await tester.pumpAndSettle();
    expect(backend.asked.last, contains('path=reports%2Fdrafts'));

    // The one button to refresh reads what is shown, here the folder.
    final folderAsked = backend.asked.last;
    backend.asked.clear();
    await tester.tap(find.byIcon(Icons.refresh_rounded));
    await tester.pumpAndSettle();
    expect(backend.asked, <String>[folderAsked]);

    await tester.tap(find.byTooltip('Back'));
    await tester.pumpAndSettle();
    expect(find.text('A page'), findsOneWidget);
  });

  testWidgets('says why a file of a computer that is off stays closed', (
    tester,
  ) async {
    await open(tester, const Size(1400, 900), on: false);
    await tester.tap(find.text('q3.csv'));
    await tester.pumpAndSettle();
    expect(
      find.text('Cloud computer is off. Its files open once it runs.'),
      findsOneWidget,
    );
    expect(find.text('Download'), findsNothing);
    expect(find.text('Show in folder'), findsNothing);
  });

  testWidgets('narrows the list to a computer and a word', (tester) async {
    final backend = await open(tester, const Size(1400, 900));
    await tester.tap(find.text('All computers'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Cloud computer').last);
    await tester.pumpAndSettle();
    expect(backend.asked.last, contains('device=cloud'));

    await tester.enterText(find.byType(TextField), ' q3 ');
    await tester.pump(const Duration(milliseconds: 300));
    await tester.pumpAndSettle();
    expect(backend.asked.last, contains('q=q3&device=cloud'));
  });

  testWidgets('a phone shows an entry on a page of its own', (tester) async {
    await open(tester, const Size(390, 800));
    await tester.tap(find.text('A page'));
    await tester.pumpAndSettle();
    expect(find.text('Copy link'), findsOneWidget);
    expect(find.text('q3.csv'), findsNothing);
    await tester.tap(find.byTooltip('Close'));
    await tester.pumpAndSettle();
    expect(find.text('q3.csv'), findsOneWidget);
  });
}
