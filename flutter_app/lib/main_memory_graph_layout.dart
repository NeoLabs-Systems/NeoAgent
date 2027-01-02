part of 'main.dart';

// ---------------------------------------------------------------------------
// Memory map geometry. Every memory category is a slice round the mascot:
// entities sit close to the middle, memories in rings further out like the
// rings of a tree, the newest on the outside. _MapView is the camera above it.
// Pure geometry with no widgets.
// ---------------------------------------------------------------------------

/// The categories in the order they go round the map, each with its icon and
/// color group: what Neo knows about you, what you are doing, what it learned.
const Map<String, (IconData, int)> _memoryCategories =
    <String, (IconData, int)>{
      'identity': (Icons.badge_outlined, 0),
      'preferences': (Icons.tune, 0),
      'contacts': (Icons.people_outline, 0),
      'projects': (Icons.folder_outlined, 1),
      'tasks': (Icons.task_alt, 1),
      'events': (Icons.event_outlined, 1),
      'episodic': (Icons.history, 2),
      'procedural': (Icons.menu_book_outlined, 2),
      'assistant_self': (Icons.smart_toy_outlined, 2),
    };

String _memoryCategoryLabel(String category) => switch (category) {
  'identity' => appStrings.memoryCategoryIdentity,
  'preferences' => appStrings.memoryCategoryPreferences,
  'contacts' => appStrings.memoryCategoryContacts,
  'projects' => appStrings.memoryCategoryProjects,
  'tasks' => appStrings.memoryCategoryTasks,
  'events' => appStrings.memoryCategoryEvents,
  'episodic' => appStrings.memoryCategoryEpisodic,
  'procedural' => appStrings.memoryCategoryProcedural,
  'assistant_self' => appStrings.memoryCategoryAssistantSelf,
  _ => category,
};

/// Chosen to stay apart for color-blind readers on both backgrounds.
Color _memoryCategoryColor(String category) {
  final dark = _appBrightness == Brightness.dark;
  return switch (_memoryCategories[category]?.$2) {
    1 => dark ? const Color(0xFF4E9F66) : const Color(0xFF2F7A4D),
    2 => dark ? const Color(0xFF5FA0DC) : const Color(0xFF2C7BB0),
    _ => _accent,
  };
}

/// An entity or a memory on the map.
class _MapDot {
  const _MapDot({
    required this.id,
    required this.slice,
    required this.across,
    required this.distance,
    required this.radius,
    this.entity,
    this.memory,
    this.parent,
  });

  final String id;

  /// Index of its category's slice.
  final int slice;

  /// Where it sits across its slice, -1 to 1.
  final double across;

  /// Distance from the middle of the map.
  final double distance;
  final double radius;
  final MemoryEntity? entity;
  final MemoryGraphItem? memory;

  /// The entity a memory hangs from, when one sits in the same slice.
  final _MapDot? parent;

  String get text => entity?.name ?? memory!.content;
}

/// Where the map is looked at from. The map is a flat disc in space: it can be
/// moved, brought closer, turned, and tilted away from the viewer.
class _MapView {
  const _MapView({
    this.focus = Offset.zero,
    this.zoom = 1,
    this.turn = 0,
    this.tilt = 0,
  });

  static const double maxTilt = 1.1;

  /// The viewer's distance from the disc, in radii of the map.
  static const double _eye = 3;

  /// The point of the disc in the middle of the view, in radii of the map.
  final Offset focus;
  final double zoom;
  final double turn;
  final double tilt;

  bool get isHome => focus == Offset.zero && zoom == 1 && tilt == 0;

  /// Coming closer shows the name of every entity, and closer still what the
  /// memories say. Both 0 to 1.
  double get namesShown => ((zoom - 1.5) * 2).clamp(0.0, 1.0);
  double get memoriesShown => (zoom - 2.6).clamp(0.0, 1.0);

  _MapView copyWith({
    Offset? focus,
    double? zoom,
    double? turn,
    double? tilt,
  }) => _MapView(
    focus: focus ?? this.focus,
    zoom: (zoom ?? this.zoom).clamp(0.6, 9.0),
    // Within half a turn, so that gliding home never spins round.
    turn: ((turn ?? this.turn) + math.pi) % (2 * math.pi) - math.pi,
    tilt: (tilt ?? this.tilt).clamp(0.0, maxTilt),
  );

  _MapView lerp(_MapView to, double t) => _MapView(
    focus: Offset.lerp(focus, to.focus, t)!,
    // Equal steps of zoom look equally large.
    zoom: zoom * math.pow(to.zoom / zoom, t),
    turn: turn + (to.turn - turn) * t,
    tilt: tilt + (to.tilt - tilt) * t,
  );

  /// Where a point of the map shows, from the middle of the view, and how much
  /// larger things look there than in the view at rest.
  (Offset, double) show(Offset point, double radius) {
    final on = _rotated(point / radius - focus, turn) * zoom;
    // What lies behind the viewer ends up far outside the view.
    final depth = math.max(0.3, 1 - on.dy * math.sin(tilt) / _eye);
    return (
      Offset(on.dx, on.dy * math.cos(tilt)) * (radius / depth),
      zoom / depth,
    );
  }

  /// The point of the disc that shows at [seen], in radii of the map.
  Offset pointAt(Offset seen, double radius) {
    final at = seen / radius;
    // Kept away from the horizon, where the disc runs to infinity.
    final slope = math.max(0.4, _eye * math.cos(tilt) + at.dy * math.sin(tilt));
    final dy = at.dy * _eye / slope;
    final depth = 1 - dy * math.sin(tilt) / _eye;
    return _rotated(Offset(at.dx * depth, dy) / zoom, -turn) + focus;
  }

  /// This view moved so that [point] of the disc shows at [seen].
  _MapView holding(Offset point, Offset seen, double radius) {
    final moved = focus + point - pointAt(seen, radius);
    return copyWith(focus: moved.distance > 1 ? moved / moved.distance : moved);
  }

  /// How much dots, icons and lines grow with what they sit on: less than the
  /// room between them, so coming closer pulls them apart.
  static double growth(double scale) => math.pow(scale, 0.55).toDouble();

  static Offset _rotated(Offset point, double angle) {
    final (sin, cos) = (math.sin(angle), math.cos(angle));
    return Offset(
      point.dx * cos - point.dy * sin,
      point.dx * sin + point.dy * cos,
    );
  }
}

/// The angles of every slice: resting, with one opened, or on the way.
class _MapPose {
  const _MapPose(this.centers, this.halves, this.open);

  /// Lays the slices round the circle. The opened one, else the first, points
  /// straight up; an opened one takes more than half the circle.
  factory _MapPose.of(List<int> counts, int? opened) {
    const openShare = 0.58;
    const gap = 0.05;
    final weights = <double>[for (final c in counts) math.sqrt(c + 4)];
    final total = weights.fold<double>(0, (sum, w) => sum + w);
    final alone = counts.length == 1;
    double share(int i) {
      if (opened == null || alone) return weights[i] / total;
      // Equal shares keep room for the icons of the others.
      return i == opened ? openShare : (1 - openShare) / (counts.length - 1);
    }

    final centers = <double>[];
    final halves = <double>[];
    var start = 0.0;
    for (var i = 0; i < counts.length; i++) {
      final span = share(i) * 2 * math.pi;
      centers.add(start + span / 2);
      halves.add(span / 2 - gap / 2);
      start += span;
    }
    final turn = counts.isEmpty ? 0.0 : -math.pi / 2 - centers[opened ?? 0];
    return _MapPose(
      <double>[for (final c in centers) c + turn],
      halves,
      <double>[for (var i = 0; i < counts.length; i++) i == opened ? 1 : 0],
    );
  }

  final List<double> centers;
  final List<double> halves;

  /// How far each slice is opened, 0 to 1.
  final List<double> open;

  double get openness => open.fold<double>(0, math.max);

  /// The pose between this and [to], turning the shorter way round.
  _MapPose lerp(_MapPose to, double t) {
    var drift = 0.0;
    for (var i = 0; i < centers.length; i++) {
      drift += (to.centers[i] - centers[i]) / centers.length;
    }
    final turn = (drift / (2 * math.pi)).round() * 2 * math.pi;
    List<double> mix(List<double> a, List<double> b, [double shift = 0]) =>
        <double>[
          for (var i = 0; i < a.length; i++) a[i] + (b[i] - shift - a[i]) * t,
        ];
    return _MapPose(
      mix(centers, to.centers, turn),
      mix(halves, to.halves),
      mix(open, to.open),
    );
  }

  /// The slice an angle falls into.
  int? sliceAt(double angle) {
    for (var i = 0; i < centers.length; i++) {
      final off = (angle - centers[i] + math.pi) % (2 * math.pi) - math.pi;
      if (off.abs() <= halves[i]) return i;
    }
    return null;
  }

  Offset directionOf(_MapDot dot) =>
      Offset.fromDirection(centers[dot.slice] + dot.across * halves[dot.slice]);

  Offset positionOf(_MapDot dot) => directionOf(dot) * dot.distance;
}

class _MemoryMap {
  _MemoryMap._(this.categories, this.counts, this.radius, this.dots, this.links)
    : byId = <String, _MapDot>{for (final dot in dots) dot.id: dot};

  factory _MemoryMap.build(MemoryGraph graph, double radius) {
    String known(String category) =>
        _memoryCategories.containsKey(category) ? category : 'episodic';
    final entities = <String, List<MemoryEntity>>{};
    for (final entity in graph.nodes) {
      (entities[known(entity.category)] ??= <MemoryEntity>[]).add(entity);
    }
    final memories = <String, List<MemoryGraphItem>>{};
    for (final memory in graph.memories) {
      (memories[known(memory.category)] ??= <MemoryGraphItem>[]).add(memory);
    }
    final categories = <String>[
      for (final category in _memoryCategories.keys)
        if (entities.containsKey(category) || memories.containsKey(category))
          category,
    ];
    final counts = <int>[
      for (final c in categories) graph.memoryCounts[c] ?? 0,
    ];
    final halves = _MapPose.of(counts, null).halves;
    final dots = <_MapDot>[
      for (var i = 0; i < categories.length; i++)
        ..._fillSlice(
          i,
          halves[i],
          radius,
          entities[categories[i]] ?? const <MemoryEntity>[],
          memories[categories[i]] ?? const <MemoryGraphItem>[],
        ),
    ];

    final links = <String, Set<String>>{};
    void link(String a, String b) {
      (links[a] ??= <String>{}).add(b);
      (links[b] ??= <String>{}).add(a);
    }

    for (final edge in graph.edges) {
      link(edge.source, edge.target);
    }
    for (final memory in graph.memories) {
      for (final id in memory.entityIds) {
        link(memory.id, id);
      }
    }
    return _MemoryMap._(categories, counts, radius, dots, links);
  }

  /// Categories that hold something, in map order, with their memory counts.
  final List<String> categories;
  final List<int> counts;

  /// Distance of the outermost ring from the middle.
  final double radius;

  /// Entities before the memories that hang from them, slice by slice.
  final List<_MapDot> dots;
  final Map<String, _MapDot> byId;

  /// What each entity and memory is connected to.
  final Map<String, Set<String>> links;

  static List<_MapDot> _fillSlice(
    int slice,
    double half,
    double radius,
    List<MemoryEntity> entities,
    List<MemoryGraphItem> memories,
  ) {
    final busiest = <MemoryEntity>[...entities]
      ..sort((a, b) => b.mentionCount.compareTo(a.mentionCount));
    // Rings fill from the outside in, so reversed the busiest sit innermost.
    final (entityRings, entityPitch) = _rings(
      busiest.length,
      half,
      radius * 0.43,
      radius * 0.63,
      radius * 0.1,
    );
    final hubs = <_MapDot>[];
    for (final ring in entityRings.reversed) {
      for (final across in ring.slots) {
        final entity = busiest[hubs.length];
        final share = entity.mentionCount / busiest.first.mentionCount;
        hubs.add(
          _MapDot(
            id: entity.id,
            slice: slice,
            across: across,
            distance: ring.distance,
            radius: math.min(entityPitch * 0.42, 2.5 + 4 * math.sqrt(share)),
            entity: entity,
          ),
        );
      }
    }

    final byEntity = <String, _MapDot>{for (final hub in hubs) hub.id: hub};
    _MapDot? parentOf(MemoryGraphItem memory) {
      _MapDot? parent;
      for (final id in memory.entityIds) {
        final hub = byEntity[id];
        if (hub == null) continue;
        if (parent == null ||
            hub.entity!.mentionCount > parent.entity!.mentionCount) {
          parent = hub;
        }
      }
      return parent;
    }

    final (memoryRings, memoryPitch) = _rings(
      memories.length,
      half,
      radius * 0.72,
      radius,
      radius * 0.055,
    );
    final leaves = <_MapDot>[];
    for (final ring in memoryRings) {
      // Newest first fills the outer rings; within a ring each memory sits
      // near the entity it hangs from, so the branches do not cross.
      final members = <(MemoryGraphItem, _MapDot?)>[
        for (final memory
            in memories.skip(leaves.length).take(ring.slots.length))
          (memory, parentOf(memory)),
      ]..sort((a, b) => (a.$2?.across ?? 2).compareTo(b.$2?.across ?? 2));
      for (var i = 0; i < members.length; i++) {
        final (memory, parent) = members[i];
        leaves.add(
          _MapDot(
            id: memory.id,
            slice: slice,
            across: ring.slots[i],
            distance: ring.distance,
            radius: math.min(memoryPitch * 0.34, 3.2),
            memory: memory,
            parent: parent,
          ),
        );
      }
    }
    return <_MapDot>[...hubs, ...leaves];
  }

  /// Places [count] dots in rings between two distances, filling from the
  /// outside in, as far apart as [maxPitch] and the room allow.
  static (List<({double distance, List<double> slots})>, double) _rings(
    int count,
    double half,
    double inner,
    double outer,
    double maxPitch,
  ) {
    for (var pitch = maxPitch; ; pitch *= 0.94) {
      final rings = <({double distance, List<double> slots})>[];
      var left = count;
      for (var r = outer; r >= inner && left > 0; r -= pitch) {
        final n = math.min(left, math.max(1, (2 * half * r / pitch).floor()));
        rings.add((
          distance: r,
          slots: <double>[for (var i = 0; i < n; i++) (2 * i + 1) / n - 1],
        ));
        left -= n;
      }
      if (left == 0) return (rings, pitch);
    }
  }
}

/// The entities linked to [id], strongest link first.
List<({MemoryEntity entity, int weight})> _graphNeighbors(
  MemoryGraph graph,
  String id,
) {
  final byId = <String, MemoryEntity>{
    for (final entity in graph.nodes) entity.id: entity,
  };
  return <({MemoryEntity entity, int weight})>[
    for (final edge in graph.edges)
      if (edge.source == id || edge.target == id)
        if (byId[edge.source == id ? edge.target : edge.source]
            case final other?)
          (entity: other, weight: edge.weight),
  ]..sort((a, b) => b.weight.compareTo(a.weight));
}
