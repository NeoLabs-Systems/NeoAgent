import 'dart:async';

import 'package:flutter_test/flutter_test.dart';
import 'package:neoagent_flutter/features/runs/run_thinking.dart';

RunThinkingEvent _event(
  int offset,
  String text, {
  String status = 'live',
  String id = 'thought-1',
  String runId = 'run-1',
}) => RunThinkingEvent.fromJson(<String, dynamic>{
  'runId': runId,
  'id': id,
  'offset': offset,
  'text': text,
  'status': status,
  'afterStep': 2,
  'startedAt': '2026-08-09T10:00:00.000Z',
});

RunThinkingSnapshot _snapshot(List<Map<String, dynamic>> thoughts) =>
    RunThinkingSnapshot.fromJson(<String, dynamic>{
      'status': thoughts.isEmpty ? 'none' : 'available',
      'thoughts': thoughts,
    });

Map<String, dynamic> _thought(String text, {String status = 'live'}) =>
    <String, dynamic>{'id': 'thought-1', 'text': text, 'status': status};

void main() {
  late StreamController<RunThinkingEvent> events;
  late RunThinkingSnapshot? answer;
  late int loads;
  late RunThinkingLog log;

  void open([List<Map<String, dynamic>> thoughts = const []]) {
    answer = _snapshot(thoughts);
    log = RunThinkingLog(
      runId: 'run-1',
      events: events.stream,
      load: () async {
        loads++;
        return answer;
      },
    );
    addTearDown(log.dispose);
  }

  setUp(() {
    events = StreamController<RunThinkingEvent>.broadcast(sync: true);
    loads = 0;
  });

  tearDown(() => unawaited(events.close()));

  test(
    'live text is appended, and the last event closes the thought',
    () async {
      open();
      await pumpEventQueue();
      expect(log.status, RunThinkingStatus.none);

      events
        ..add(_event(0, 'First '))
        ..add(_event(6, 'second'));
      expect(log.thoughts.single.text, 'First second');
      expect(log.thoughts.single.live, isTrue);
      expect(log.thoughts.single.afterStep, 2);
      expect(log.status, RunThinkingStatus.available);
      expect(log.arrivedLive('thought-1'), isTrue);

      events.add(_event(12, '', status: 'complete'));
      expect(log.thoughts.single.text, 'First second');
      expect(log.thoughts.single.live, isFalse);
      expect(loads, 1);
    },
  );

  test('an event that overlaps what was loaded adds only the rest', () async {
    open(<Map<String, dynamic>>[_thought('First sec')]);
    await pumpEventQueue();
    events.add(_event(6, 'second'));
    expect(log.thoughts.single.text, 'First second');
    // An old event changes nothing.
    events.add(_event(0, 'First '));
    expect(log.thoughts.single.text, 'First second');
  });

  test('missed text is loaded again', () async {
    open();
    await pumpEventQueue();
    answer = _snapshot(<Map<String, dynamic>>[_thought('First second')]);
    events.add(_event(6, 'second'));
    await pumpEventQueue();
    expect(loads, 2);
    expect(log.thoughts.single.text, 'First second');
  });

  test('a slow answer does not take back what came live', () async {
    open(<Map<String, dynamic>>[_thought('First ')]);
    events
      ..add(_event(0, 'First '))
      ..add(_event(6, 'second'));
    await pumpEventQueue();
    expect(log.thoughts.single.text, 'First second');
  });

  test('a finished thought stays finished', () async {
    open(<Map<String, dynamic>>[_thought('Done', status: 'complete')]);
    await pumpEventQueue();
    events.add(_event(0, 'Do'));
    expect(log.thoughts.single.text, 'Done');
    expect(log.thoughts.single.live, isFalse);
  });

  test('other runs and a failed load change nothing', () async {
    open();
    await pumpEventQueue();
    events.add(_event(0, 'Elsewhere', runId: 'run-2'));
    expect(log.thoughts, isEmpty);

    events.add(_event(0, 'Here'));
    answer = null;
    await log.refresh();
    expect(log.thoughts.single.text, 'Here');
  });

  test('the preview is plain text: the start, or live the end', () {
    final done = RunThought.fromJson(<String, dynamic>{
      'text': '## Plan\n\n**First** I check `status`.\nThen I act.',
      'status': 'complete',
    });
    expect(done.preview, 'Plan: First I check status. Then I act.');

    final live = RunThought.fromJson(<String, dynamic>{
      'text': '${'old words ' * 200}and now this',
      'status': 'live',
    });
    expect(live.preview, startsWith('… '));
    expect(live.preview, endsWith('and now this'));
    expect(live.preview.length, lessThan(300));
  });

  test('an unknown status reads as none', () {
    expect(RunThinkingStatus.parse('later'), RunThinkingStatus.none);
    expect(
      RunThinkingStatus.parse('not_recorded'),
      RunThinkingStatus.notRecorded,
    );
  });
}
