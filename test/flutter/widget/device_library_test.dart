import 'dart:async';
import 'dart:typed_data';

import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:neoagent_flutter/features/device_library/device_library.dart';
import 'package:neoagent_flutter/features/device_library/library_data.dart';
import 'package:neoagent_flutter/src/backend_client.dart';

class _Library implements LibraryRepository {
  @override
  String get device => 'cloud';
  @override
  String get baseUrl => 'https://agent.example';
  @override
  BackendClient get client => throw UnimplementedError();
  int directoryReads = 0;
  bool fail = false;
  final pending = Completer<LibraryBatch>();
  @override
  Future<LibraryBatch> page(
    String source,
    LibraryFilter filter,
    String query,
    int? before,
  ) async {
    if (source == 'history')
      return LibraryBatch(
        filter != LibraryFilter.image && query.isEmpty
            ? [
                LibraryEntry(
                  name: 'Example',
                  link: Uri.parse('https://example.test/guide'),
                  kind: 'link',
                ),
              ]
            : [],
      );
    if (fail) throw StateError('unavailable');
    if (query == 'pending') return pending.future;
    if (filter == LibraryFilter.image || query.isNotEmpty)
      return const LibraryBatch([]);
    if (before != null)
      return const LibraryBatch([
        LibraryEntry(id: 'b', name: 'second.txt', kind: 'file'),
      ]);
    return const LibraryBatch([
      LibraryEntry(
        id: 'a',
        name: 'report.txt',
        kind: 'file',
        inline: 'the report',
        context: 'cloud · Session A',
        originDevice: 'cloud',
        originPath: 'docs/report.txt',
      ),
    ], 42);
  }

  @override
  Future<LibraryBatch> shares(LibraryFilter f, String q) async =>
      const LibraryBatch([]);
  final paths = <String>[];
  @override
  Future<List<LibraryEntry>> directory(String path, {String? target}) async {
    directoryReads++;
    paths.add('${target ?? device}:$path');
    return [
      LibraryEntry(
        path: 'docs/report.txt',
        name: 'report.txt',
        kind: 'file',
        originDevice: target ?? device,
      ),
    ];
  }

  @override
  Future<Uint8List> bytes(LibraryEntry entry) async =>
      Uint8List.fromList('the report'.codeUnits);
}

void main() {
  testWidgets(
    'browse, preview, filter, search and reveal without requesting the live VM on mount',
    (tester) async {
      final repo = _Library();
      await tester.pumpWidget(
        MaterialApp(
          home: Scaffold(body: DeviceLibraryView(repository: repo)),
        ),
      );
      await tester.pumpAndSettle();
      expect(repo.directoryReads, 0);
      expect(find.text('cloud · Session A'), findsOneWidget);
      await tester.tap(find.text('report.txt'));
      await tester.pumpAndSettle();
      expect(find.text('the report'), findsOneWidget);
      await tester.tap(find.text('Close'));
      await tester.pumpAndSettle();
      await tester.tap(find.text('Show more'));
      await tester.pumpAndSettle();
      expect(find.text('second.txt'), findsOneWidget);
      await tester.tap(find.text('Links'));
      await tester.pumpAndSettle();
      expect(find.text('Example'), findsOneWidget);
      expect(find.text('report.txt'), findsNothing);
      await tester.tap(find.text('Images'));
      await tester.pumpAndSettle();
      expect(find.text('Nothing matches'), findsOneWidget);
      await tester.tap(find.text('All'));
      await tester.pumpAndSettle();
      await tester.enterText(find.byType(TextField), 'pending');
      await tester.pump(const Duration(milliseconds: 350));
      await tester.enterText(find.byType(TextField), 'none');
      await tester.pump(const Duration(milliseconds: 350));
      await tester.pump();
      repo.pending.complete(
        const LibraryBatch([LibraryEntry(name: 'stale', kind: 'file')]),
      );
      await tester.pumpAndSettle();
      expect(find.text('stale'), findsNothing);
      await tester.enterText(find.byType(TextField), '');
      await tester.pump(const Duration(milliseconds: 350));
      await tester.pump();
      await tester.tap(find.byIcon(Icons.folder_open).last);
      await tester.pumpAndSettle();
      expect(repo.paths, ['cloud:docs']);
      expect(find.text('cloud / docs'), findsOneWidget);
    },
  );
  testWidgets('a preview cannot outlive its account view', (tester) async {
    final active = ValueNotifier(true);
    addTearDown(active.dispose);
    final repo = _Library();
    await tester.pumpWidget(
      MaterialApp(
        home: Scaffold(
          body: ValueListenableBuilder<bool>(
            valueListenable: active,
            builder: (_, on, _) => on
                ? DeviceLibraryView(repository: repo)
                : const Text('signed out'),
          ),
        ),
      ),
    );
    await tester.pumpAndSettle();
    await tester.tap(find.text('report.txt'));
    await tester.pumpAndSettle();
    expect(find.text('the report'), findsOneWidget);
    active.value = false;
    await tester.pumpAndSettle();
    expect(find.text('the report'), findsNothing);
    expect(find.text('signed out'), findsOneWidget);
  });
  test(
    'external links are explicit http(s) links and local names stay plain',
    () {
      expect(externalLibraryLink('file:///etc/hosts'), isNull);
      expect(externalLibraryLink('//assets.invalid/foo'), isNull);
      expect(externalLibraryLink('https://user:pass@example.org/'), isNull);
      expect(
        externalLibraryLink('https://example.org/help')!.host,
        'example.org',
      );
      expect(
        const LibraryEntry(name: '../notes/test.md', kind: 'file').filename,
        'test.md',
      );
      expect(
        LibraryEntry.workspace({
          'path': 'link',
          'name': 'link',
          'type': 'symlink',
        }, 'cloud'),
        isNull,
      );
    },
  );
}
