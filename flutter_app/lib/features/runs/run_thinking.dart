/// What the model thought during a run: what `/api/agents/{id}/thinking` and
/// the `run:thinking` socket event say, and the log that joins the two. Plain
/// data, no widgets.
library;

import 'dart:async';

import 'package:flutter/foundation.dart';

/// Why a run has thoughts to show, or none.
enum RunThinkingStatus {
  available,

  /// The model returned no reasoning.
  none,

  /// The model reasoned, but its provider keeps the text to itself.
  hidden,

  /// Removed by the server's retention period.
  expired,

  /// The run is older than the feature.
  notRecorded,

  /// Saving was switched off for this run.
  off;

  static RunThinkingStatus parse(Object? value) => switch (value) {
    'available' => available,
    'hidden' => hidden,
    'expired' => expired,
    'not_recorded' => notRecorded,
    'off' => off,
    _ => none,
  };
}

int _int(Object? value) => value is num ? value.toInt() : 0;

/// The thinking of one model call.
@immutable
class RunThought {
  const RunThought({
    required this.id,
    required this.afterStep,
    required this.text,
    this.startedAt,
    this.duration = Duration.zero,
    this.live = false,
    this.interrupted = false,
    this.truncated = false,
  });

  factory RunThought.fromJson(Map<dynamic, dynamic> json) => RunThought(
    id: json['id']?.toString() ?? '',
    afterStep: _int(json['afterStep']),
    text: json['text']?.toString() ?? '',
    startedAt: DateTime.tryParse(json['startedAt']?.toString() ?? ''),
    duration: Duration(milliseconds: _int(json['durationMs'])),
    live: json['status'] == 'live',
    interrupted: json['status'] == 'interrupted',
    truncated: json['truncated'] == true,
  );

  final String id;

  /// Index of the last step before the call; the steps after it are what the
  /// thinking led to.
  final int afterStep;
  final String text;
  final DateTime? startedAt;
  final Duration duration;

  /// The model is still thinking.
  final bool live;

  /// The model call was stopped or failed.
  final bool interrupted;

  /// The server cut the text at its size limit.
  final bool truncated;

  RunThought withText(String text) => RunThought(
    id: id,
    afterStep: afterStep,
    text: text,
    startedAt: startedAt,
    duration: duration,
    live: live,
    interrupted: interrupted,
    truncated: truncated,
  );

  static const int _previewLength = 280;
  static final RegExp _heading = RegExp(
    r'^(?:#{1,6}[ \t]+(.+?)|\*\*([^*]+)\*\*)[ \t]*$',
    multiLine: true,
  );
  static final RegExp _markup = RegExp(r'\*\*|`+');
  static final RegExp _space = RegExp(r'\s+');

  /// The text in short: how it begins, or, while the model is still thinking,
  /// where it is now.
  String get preview {
    // Four times the length leaves enough after markup and space are gone.
    const window = _previewLength * 4;
    final part = text.length <= window
        ? text
        : live
        ? text.substring(text.length - window)
        : text.substring(0, window);
    final plain = part
        .replaceAllMapped(_heading, (match) => '${match[1] ?? match[2]}:')
        .replaceAll(_markup, '')
        .replaceAll(_space, ' ')
        .trim();
    if (!live || plain.length <= _previewLength) return plain;
    final tail = plain.substring(plain.length - _previewLength);
    return '… ${tail.substring(tail.indexOf(' ') + 1)}';
  }
}

/// New text of a thought, as the server sends it while the model thinks.
@immutable
class RunThinkingEvent {
  RunThinkingEvent.fromJson(Map<dynamic, dynamic> json)
    : runId = json['runId']?.toString() ?? '',
      offset = _int(json['offset']),
      thought = RunThought.fromJson(json);

  final String runId;

  /// Where in the thought the text of [thought] starts.
  final int offset;
  final RunThought thought;
}

@immutable
class RunThinkingSnapshot {
  const RunThinkingSnapshot({
    required this.status,
    this.reasoningTokens = 0,
    this.thoughts = const <RunThought>[],
  });

  factory RunThinkingSnapshot.fromJson(Map<dynamic, dynamic> json) {
    final thoughts = json['thoughts'];
    return RunThinkingSnapshot(
      status: RunThinkingStatus.parse(json['status']),
      reasoningTokens: _int(json['reasoningTokens']),
      thoughts: thoughts is List
          ? thoughts.whereType<Map>().map(RunThought.fromJson).toList()
          : const <RunThought>[],
    );
  }

  final RunThinkingStatus status;
  final int reasoningTokens;
  final List<RunThought> thoughts;
}

/// The thinking of one run, loaded once and then kept current from events. It
/// loads again only when an event does not fit what is there.
class RunThinkingLog extends ChangeNotifier {
  RunThinkingLog({
    required this.runId,
    required Stream<RunThinkingEvent> events,
    required this._load,
  }) {
    _events = events.where((event) => event.runId == runId).listen(_apply);
    unawaited(refresh());
  }

  final String runId;

  /// Reads the run's thinking; null when that failed.
  final Future<RunThinkingSnapshot?> Function() _load;
  late final StreamSubscription<RunThinkingEvent> _events;

  RunThinkingSnapshot? _snapshot;
  List<RunThought> _thoughts = const <RunThought>[];
  final Set<String> _arrivedLive = <String>{};
  bool _loading = false;
  bool _loadAgain = false;
  bool _disposed = false;

  /// In the order of the run.
  List<RunThought> get thoughts => _thoughts;

  /// Null until the first load.
  RunThinkingStatus? get status =>
      _thoughts.isNotEmpty ? RunThinkingStatus.available : _snapshot?.status;

  int get reasoningTokens => _snapshot?.reasoningTokens ?? 0;

  /// Whether the thought began while this log was watching.
  bool arrivedLive(String id) => _arrivedLive.contains(id);

  Future<void> refresh() async {
    if (_loading) {
      _loadAgain = true;
      return;
    }
    _loading = true;
    do {
      _loadAgain = false;
      final loaded = await _load();
      if (_disposed) return;
      if (loaded != null) {
        _snapshot = loaded;
        _thoughts = _merge(loaded.thoughts);
        notifyListeners();
      }
    } while (_loadAgain);
    _loading = false;
  }

  /// Events that came while the server answered may be ahead of its answer.
  List<RunThought> _merge(List<RunThought> loaded) {
    final known = <String, RunThought>{
      for (final thought in _thoughts) thought.id: thought,
    };
    return <RunThought>[
      for (final thought in loaded) _further(known.remove(thought.id), thought),
      ...known.values,
    ];
  }

  static RunThought _further(RunThought? known, RunThought loaded) {
    if (known == null || known.text.length < loaded.text.length) return loaded;
    if (known.text.length > loaded.text.length) return known;
    return loaded.live ? known : loaded;
  }

  void _apply(RunThinkingEvent event) {
    final index = _thoughts.indexWhere((item) => item.id == event.thought.id);
    final before = index < 0 ? '' : _thoughts[index].text;
    if (event.offset > before.length) {
      unawaited(refresh());
      return;
    }
    if (index >= 0 && !_thoughts[index].live) return;
    final text = before.substring(0, event.offset) + event.thought.text;
    final next = event.thought.withText(
      text.length < before.length ? before : text,
    );
    if (index < 0) {
      _arrivedLive.add(next.id);
      _thoughts = <RunThought>[..._thoughts, next];
    } else {
      _thoughts = <RunThought>[..._thoughts]..[index] = next;
    }
    notifyListeners();
  }

  @override
  void dispose() {
    _disposed = true;
    unawaited(_events.cancel());
    super.dispose();
  }
}
