/// Something an agent builds beside the chat, such as a 3D part or a design.
class CanvasSummary {
  const CanvasSummary({
    required this.id,
    required this.kind,
    required this.title,
    this.version = 0,
    this.agentId = '',
    this.conversationId = '',
    this.runs = const <String>{},
    required this.updatedAt,
  });

  factory CanvasSummary.fromJson(Map<dynamic, dynamic> json) => CanvasSummary(
    id: json['id']?.toString() ?? '',
    kind: json['kind']?.toString() ?? '',
    title: json['title']?.toString() ?? '',
    version: (json['version'] as num?)?.toInt() ?? 0,
    agentId: json['agentId']?.toString() ?? '',
    conversationId: json['conversationId']?.toString() ?? '',
    runs: <String>{
      if (json['runs'] case final List<dynamic> runs)
        for (final run in runs) run.toString(),
    },
    updatedAt:
        DateTime.tryParse(json['updatedAt']?.toString() ?? '') ??
        DateTime.now().toUtc(),
  );

  final String id;
  final String kind;
  final String title;

  /// The newest version, 0 while the agent has not built anything yet.
  final int version;
  final String agentId;
  final String conversationId;

  /// The runs in which an agent worked on it.
  final Set<String> runs;
  final DateTime updatedAt;
}

/// The user's canvases, and which one stands open beside which chat. A place
/// is the id of a conversation or a room.
class CanvasList {
  final Map<String, CanvasSummary> _canvases = <String, CanvasSummary>{};
  final Map<String, String> _openIn = <String, String>{};

  /// Canvases the user closed. They stay closed until the user opens them.
  final Set<String> _closed = <String>{};

  /// Places whose open canvas is put aside.
  final Set<String> _minimized = <String>{};
  final Map<String, int> _seen = <String, int>{};
  bool _loaded = false;

  CanvasSummary? operator [](String? id) => _canvases[id];

  void replaceAll(Iterable<CanvasSummary> canvases) {
    _canvases
      ..clear()
      ..addEntries(
        canvases
            .where((canvas) => canvas.id.isNotEmpty)
            .map((canvas) => MapEntry(canvas.id, canvas)),
      );
    // What was there before the app started is no news.
    if (!_loaded) {
      _seen.addAll(_canvases.map((id, canvas) => MapEntry(id, canvas.version)));
    }
    _loaded = true;
    _openIn.removeWhere((_, id) => !_canvases.containsKey(id));
  }

  /// Takes in what the server says about a canvas, and opens it in [place]
  /// unless the user closed it.
  void changed(CanvasSummary canvas, {String? place}) {
    if (canvas.id.isEmpty) return;
    _canvases[canvas.id] = canvas;
    if (place != null && !_closed.contains(canvas.id)) {
      _openIn[place] = canvas.id;
    }
  }

  void remove(String id) {
    _canvases.remove(id);
    _closed.remove(id);
    _seen.remove(id);
    _openIn.removeWhere((_, open) => open == id);
  }

  void clear() {
    _canvases.clear();
    _openIn.clear();
    _closed.clear();
    _minimized.clear();
    _seen.clear();
    _loaded = false;
  }

  CanvasSummary? openIn(String place) => _canvases[_openIn[place]];

  void open(String id, String place) {
    if (!_canvases.containsKey(id)) return;
    _closed.remove(id);
    _minimized.remove(place);
    _openIn[place] = id;
  }

  void close(String place) {
    final id = _openIn.remove(place);
    _minimized.remove(place);
    if (id != null) _closed.add(id);
  }

  /// Puts the open canvas aside until the user opens one again. Whatever the
  /// agent builds in the meantime waits there, too.
  void minimize(String place) => _minimized.add(place);

  bool isMinimized(String place) => _minimized.contains(place);

  /// Whether a canvas has something to show that the user has not looked at.
  bool isNew(CanvasSummary canvas) => canvas.version > (_seen[canvas.id] ?? 0);

  void see(CanvasSummary canvas) => _seen[canvas.id] = canvas.version;

  /// The canvases an agent worked on in a run, always in the same order.
  List<CanvasSummary> ofRun(String runId) =>
      _canvases.values.where((canvas) => canvas.runs.contains(runId)).toList()
        ..sort((a, b) => a.title.compareTo(b.title));

  /// The canvases of some agents, the last changed first.
  List<CanvasSummary> ofAgents(Set<String> agentIds) =>
      _canvases.values
          .where((canvas) => agentIds.contains(canvas.agentId))
          .toList()
        ..sort((a, b) {
          final recent = b.updatedAt.compareTo(a.updatedAt);
          return recent != 0 ? recent : a.id.compareTo(b.id);
        });
}
