import 'dart:convert';

import 'package:flutter/rendering.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:neoagent_flutter/main.dart';
import 'package:neoagent_flutter/src/backend_client.dart';
import 'package:neoagent_flutter/src/health_bridge.dart';
import 'package:neoagent_flutter/src/l10n/app_language.dart';

/// 200 by 100 pixels.
final Uint8List _png = base64.decode(
  'iVBORw0KGgoAAAANSUhEUgAAAMgAAABkAQAAAADr/UKmAAAAIUlEQVR42mNYhQswjMqMyozKjM'
  'qMyozKjMqMyozKjGAZAHNYfINsmQk4AAAAAElFTkSuQmCC',
);

const String _sheet = '/api/library/file?device=cloud&path=maker%2Fsheet.png';

/// A server with one picture, and what was asked of its library.
class _Backend extends BackendClient {
  Object? refusal;
  Uint8List content = _png;
  final List<String> asked = <String>[];

  @override
  Future<Map<String, dynamic>> getMap(
    String baseUrl,
    String path, {
    bool allowUnauthorized = false,
  }) async {
    if (!path.startsWith('/api/library/')) return const <String, dynamic>{};
    asked.add(path);
    if (refusal case final refusal?) throw refusal;
    return <String, dynamic>{
      'id': 'file:cloud:maker/sheet.png',
      'type': 'file',
      'kind': 'image',
      'title': 'sheet.png',
      'name': 'sheet.png',
      'contentType': 'image/png',
      'size': 75,
      'at': '2026-12-01T10:00:00.000Z',
      'device': 'cloud',
      'path': 'maker/sheet.png',
      'content': _sheet,
    };
  }

  @override
  Future<Uint8List> fetchBinary(String baseUrl, String path) async {
    asked.add(path);
    return content;
  }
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
    PaintingBinding.instance.imageCache.clear();
  });

  /// Lets pictures be decoded, which happens outside of the test's clock.
  Future<void> settle(WidgetTester tester) async {
    for (var i = 0; i < 5; i++) {
      await tester.runAsync(
        () => Future<void>.delayed(const Duration(milliseconds: 20)),
      );
      await tester.pump(const Duration(milliseconds: 300));
    }
  }

  Future<_Backend> open(
    WidgetTester tester,
    String message, {
    String role = 'assistant',
    Object? refusal,
    Uint8List? content,
  }) async {
    tester.view.physicalSize = const Size(390, 800);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    final backend = _Backend()
      ..refusal = refusal
      ..content = content ?? _png;
    final controller =
        NeoAgentController(backendClient: backend, healthBridge: HealthBridge())
          ..chatMessages = <ChatEntry>[
            ChatEntry(
              id: '1',
              role: role,
              content: message,
              platform: 'web',
              runId: 'run-1',
              createdAt: DateTime.utc(2026, 12),
            ),
          ];
    addTearDown(controller.dispose);
    await tester.pumpWidget(
      MaterialApp(
        home: Scaffold(body: ChatPanel(controller: controller)),
      ),
    );
    await settle(tester);
    return backend;
  }

  final shown = find.byWidgetPredicate(
    (widget) => widget is RawImage && widget.image != null,
  );

  /// That all lines of a label have room, on the width of a phone.
  void expectWhole(WidgetTester tester, Finder label) {
    final text = tester.renderObject<RenderParagraph>(
      find.descendant(of: label, matching: find.byType(RichText)),
    );
    final needed = text.getMaxIntrinsicHeight(text.size.width);
    expect(text.size.height, greaterThanOrEqualTo(needed));
  }

  testWidgets('a picture of the workspace is in the message and opens', (
    tester,
  ) async {
    final backend = await open(
      tester,
      'Here:\n\n![all 50 renders](/home/neo/workspace/maker/my%20sheet.png)',
    );
    final asked = Uri.parse(backend.asked.first);
    expect(asked.path, '/api/library/named');
    expect(asked.queryParameters, <String, String>{
      'run': 'run-1',
      'path': '/home/neo/workspace/maker/my sheet.png',
    });
    expect(backend.asked.last, _sheet);
    expect(shown, findsOneWidget);
    expect(find.bySemanticsLabel('all 50 renders'), findsOneWidget);

    await tester.tap(shown);
    await settle(tester);
    expect(find.byType(InteractiveViewer), findsOneWidget);
    await tester.tap(find.byTooltip('Close'));
    await settle(tester);
    expect(find.byType(InteractiveViewer), findsNothing);
    expect(backend.asked, hasLength(2));
  });

  testWidgets('a picture from the web waits to be opened', (tester) async {
    final backend = await open(
      tester,
      '![A chart](https://example.com/a.png?secret=1) '
      '![Another](//example.org/b.png)',
    );
    expect(find.text('A chart · example.com'), findsOneWidget);
    expect(find.text('Another · example.org'), findsOneWidget);
    expect(find.byType(Image), findsNothing);
    expect(backend.asked, isEmpty);
  });

  testWidgets('a missing picture says so and is looked for again on a tap', (
    tester,
  ) async {
    final backend = await open(
      tester,
      '![all 50 renders](maker/sheet.png)',
      refusal: const BackendException('Gone', code: 'LIBRARY_FILE_GONE'),
    );
    final label = find.text('all 50 renders · This file is no longer there.');
    expect(label, findsOneWidget);
    expectWhole(tester, label);
    expect(shown, findsNothing);

    backend.refusal = null;
    await tester.tap(label);
    await settle(tester);
    expect(label, findsNothing);
    expect(shown, findsOneWidget);
  });

  testWidgets('a picture on a computer that is off says so', (tester) async {
    await open(
      tester,
      '![](maker/sheet.png)',
      refusal: const BackendException('Off', code: 'LIBRARY_COMPUTER_OFF'),
    );
    expect(
      find.text('sheet.png · This computer is out of reach right now.'),
      findsOneWidget,
    );
  });

  testWidgets('a picture the app cannot draw can be saved', (tester) async {
    await open(
      tester,
      '![A plan](maker/sheet.png)',
      content: utf8.encode('<svg/>'),
    );
    final label = find.text('A plan · There is no preview for this file.');
    expect(label, findsOneWidget);
    expectWhole(tester, label);
    expect(find.byIcon(Icons.download_rounded), findsOneWidget);
  });

  testWidgets('a path the user writes is not looked up', (tester) async {
    final backend = await open(tester, '![x](maker/sheet.png)', role: 'user');
    expect(backend.asked, isEmpty);
  });
}
