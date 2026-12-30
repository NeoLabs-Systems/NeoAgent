import 'dart:async';

import 'package:flutter_test/flutter_test.dart';
import 'package:neoagent_flutter/src/library/csv.dart';
import 'package:neoagent_flutter/src/library/library.dart';

Map<String, dynamic> _item(String id, {String type = 'link'}) =>
    <String, dynamic>{
      'id': id,
      'type': type,
      'kind': 'link',
      'title': id,
      'at': '2026-12-01T10:00:00.000Z',
    };

void main() {
  /// What was asked for, and the answers still to be given.
  late List<Uri> asked;
  late List<Completer<Map<String, dynamic>>> answers;
  late Library library;

  setUp(() {
    asked = <Uri>[];
    answers = <Completer<Map<String, dynamic>>>[];
    library = Library((path) {
      asked.add(Uri.parse(path));
      answers.add(Completer<Map<String, dynamic>>());
      return answers.last.future;
    });
  });

  List<String> ids() => <String>[for (final e in library.entries) e.id];

  test('reads what the server says about an entry', () {
    final entry = LibraryEntry.fromJson(<String, dynamic>{
      'id': 'file:cloud:reports/q3.csv',
      'type': 'file',
      'kind': 'file',
      'title': 'q3.csv',
      'at': '2026-12-01T10:00:00.000Z',
      'contentType': 'text/csv; charset=utf-8',
      'size': 12,
      'device': 'cloud',
      'path': 'reports/q3.csv',
      'chat': <String, dynamic>{'id': 'c1', 'title': 'Numbers'},
    });
    expect(entry.type, LibraryType.file);
    expect(entry.contentType, 'text/csv');
    expect(entry.at.toUtc(), DateTime.utc(2026, 12, 1, 10));
    expect(entry.folder, 'reports');
    expect(entry.chat, (id: 'c1', title: 'Numbers'));

    final newer = LibraryEntry.fromJson(_item('x', type: 'hologram'));
    expect(newer.type, LibraryType.file);
  });

  test('asks for what the list is narrowed to, page by page', () async {
    final first = library.narrow(kind: LibraryKind.link, text: 'q 3&4');
    expect(asked.single.queryParameters, <String, String>{
      'kind': 'link',
      'q': 'q 3&4',
      'limit': '40',
    });
    answers[0].complete(<String, dynamic>{
      'items': <dynamic>[_item('a'), _item('b')],
      'next': 'there',
      'computers': <dynamic>[
        <String, dynamic>{'id': 'cloud', 'state': 'off'},
      ],
    });
    await first;
    expect(library.computer('cloud')!.isOpen, isFalse);

    final second = library.loadMore();
    expect(asked[1].queryParameters['after'], 'there');
    answers[1].complete(<String, dynamic>{
      'items': <dynamic>[_item('b'), _item('c')],
    });
    await second;
    expect(ids(), <String>['a', 'b', 'c']);
    expect(library.hasMore, isFalse);
    expect(library.computers, hasLength(1));

    await library.loadMore();
    expect(asked, hasLength(2));
  });

  test('ignores a late answer to an older question', () async {
    final slow = library.load();
    final fast = library.narrow(text: 'x');
    answers[1].complete(<String, dynamic>{
      'items': <dynamic>[_item('new')],
    });
    await fast;
    answers[0].completeError('too late');
    await slow;
    expect(ids(), <String>['new']);
    expect(library.error, isNull);
    expect(library.loading, isFalse);
  });

  test('looks at one chat without the other filters', () async {
    unawaited(library.narrow(kind: LibraryKind.image, device: 'cloud'));
    unawaited(library.showChat((id: 'c1', title: 'Numbers')));
    expect(asked.last.queryParameters, <String, String>{
      'conversationId': 'c1',
      'limit': '40',
    });
    expect(library.isNarrowed, isTrue);
  });

  test('news load the list only while someone looks', () {
    library.outdated();
    expect(asked, isEmpty);
    library.addListener(() {});
    library.outdated();
    expect(asked, hasLength(1));
  });

  test('files need their computer, everything else does not', () async {
    final load = library.load();
    answers[0].complete(<String, dynamic>{
      'items': <dynamic>[],
      'computers': <dynamic>[
        <String, dynamic>{'id': 'cloud', 'state': 'on'},
        <String, dynamic>{'id': 'local:1', 'state': 'on', 'private': true},
      ],
    });
    await load;
    bool reach(String type, String device) => library.isWithinReach(
      LibraryEntry.fromJson(_item('x', type: type)..['device'] = device),
    );
    expect(reach('file', 'cloud'), isTrue);
    expect(reach('file', 'local:1'), isFalse);
    expect(reach('file', 'local:gone'), isFalse);
    expect(reach('artifact', 'local:1'), isTrue);
  });

  test('reads tables', () {
    expect(parseCsv('a,b\r\n"1, 2","say ""hi"""\n\nx,'), <List<String>>[
      <String>['a', 'b'],
      <String>['1, 2', 'say "hi"'],
      <String>['x', ''],
    ]);
    expect(parseCsv('a;b\n1,5;2'), <List<String>>[
      <String>['a', 'b'],
      <String>['1,5', '2'],
    ]);
    expect(parseCsv('a\nb\nc', most: 2), hasLength(2));
    expect(parseCsv(''), isEmpty);
  });
}
