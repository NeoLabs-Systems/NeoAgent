import 'package:flutter_test/flutter_test.dart';
import 'package:neoagent_flutter/src/canvas/canvas_list.dart';
import 'package:neoagent_flutter/src/canvas/canvas_message.dart';

CanvasSummary _canvas(String id, {int version = 1, String agentId = 'neo'}) =>
    CanvasSummary(
      id: id,
      kind: 'cad',
      title: id,
      version: version,
      agentId: agentId,
      updatedAt: DateTime.utc(2026, 12, 30, version),
    );

void main() {
  test('a canvas opens where it was made, unless the user closed it', () {
    final canvases = CanvasList()..changed(_canvas('tray'), place: 'chat');
    expect(canvases.openIn('chat')?.id, 'tray');
    expect(canvases.openIn('other'), isNull);

    canvases
      ..close('chat')
      ..changed(_canvas('tray', version: 2), place: 'chat');
    expect(canvases.openIn('chat'), isNull);

    canvases
      ..open('tray', 'chat')
      ..changed(_canvas('tray', version: 3), place: 'chat');
    expect(canvases.openIn('chat')?.version, 3);

    canvases.remove('tray');
    expect(canvases.openIn('chat'), isNull);
  });

  test('only what came after the start and was not looked at is new', () {
    final canvases = CanvasList()..replaceAll(<CanvasSummary>[_canvas('old')]);
    expect(canvases.isNew(canvases['old']!), isFalse);

    canvases
      ..changed(_canvas('old', version: 2))
      // Opened by the agent, with nothing in it yet.
      ..changed(_canvas('empty', version: 0));
    expect(canvases.isNew(canvases['old']!), isTrue);
    expect(canvases.isNew(canvases['empty']!), isFalse);

    canvases.see(canvases['old']!);
    expect(canvases.isNew(canvases['old']!), isFalse);

    // Missed while the connection was gone.
    canvases.replaceAll(<CanvasSummary>[_canvas('old', version: 3)]);
    expect(canvases.isNew(canvases['old']!), isTrue);
    expect(canvases['empty'], isNull);
  });

  test('an agent sees its own canvases, the last changed first', () {
    final canvases = CanvasList()
      ..replaceAll(<CanvasSummary>[
        _canvas('a'),
        _canvas('b', version: 4),
        _canvas('c', version: 9, agentId: 'ada'),
      ]);
    expect(canvases.ofAgents({'neo'}).map((c) => c.id), <String>['b', 'a']);
  });

  test('a message is read only in a form the app knows', () {
    expect(
      CanvasMessage.parse('{"type":"mention","text":"the lid: "}'),
      isA<CanvasMention>().having((m) => m.text, 'text', 'the lid: '),
    );
    expect(
      CanvasMessage.parse('{"type":"save","path":"export/stl"}'),
      isA<CanvasSave>().having((m) => m.path, 'path', 'export/stl'),
    );
    expect(CanvasMessage.parse('{"type":"close"}'), isA<CanvasClose>());
    expect(CanvasMessage.parse('{"type":"expired"}'), isA<CanvasExpired>());
    for (final other in const <String>[
      'hello',
      '3',
      '{"type":"mention"}',
      '{"type":"save","path":7}',
      '{"type":"run"}',
    ]) {
      expect(CanvasMessage.parse(other), isNull, reason: other);
    }
  });
}
