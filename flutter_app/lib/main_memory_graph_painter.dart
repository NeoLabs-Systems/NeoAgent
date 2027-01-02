part of 'main.dart';

class _MemoryMapPainter extends CustomPainter {
  _MemoryMapPainter({
    required this.map,
    required this.pose,
    required this.view,
    required this.grown,
    required this.active,
    required this.names,
  });

  /// How far out the arcs of the slices run, where the branches begin.
  static const double _root = 0.36;

  final _MemoryMap map;
  final _MapPose pose;
  final _MapView view;

  /// How far the map has grown out of the middle on arrival, 0 to 1.
  final double grown;

  /// The dot being followed; everything not connected to it fades.
  final _MapDot? active;
  final Map<String, TextPainter> names;

  bool get _following => active != null;

  Offset _see(Offset point) => view.show(point, map.radius).$1;

  /// How visible something in a slice is: an opened slice or a followed dot
  /// pushes the rest back.
  double _presence(int slice, {bool lit = false}) {
    final beside = 1 - 0.72 * pose.openness * (1 - pose.open[slice]);
    return _following ? (lit ? 1 : 0.14 * beside) : beside;
  }

  /// Dots appear from the inside out.
  double _arrival(_MapDot dot) =>
      (grown * 1.6 - 0.6 * dot.distance / map.radius).clamp(0.0, 1.0);

  Path _arc(double distance, double start, double sweep) {
    final steps = math.max(2, (sweep / 0.05).ceil());
    return Path()..addPolygon(<Offset>[
      for (var i = 0; i <= steps; i++)
        _see(
          Offset.fromDirection(
            start + sweep * i / steps,
            distance * map.radius,
          ),
        ),
    ], false);
  }

  @override
  void paint(Canvas canvas, Size size) {
    canvas.translate(size.width / 2, size.height / 2);
    final colors = <Color>[
      for (final category in map.categories) _memoryCategoryColor(category),
    ];
    final lit = <String>{
      if (active case final dot?) ...<String>[dot.id, ...?map.links[dot.id]],
    };
    if (view.tilt > 0) _paintGround(canvas);
    _paintBranches(canvas, colors, lit);
    _paintDots(canvas, colors, lit);
    _paintNames(canvas, size, lit);
  }

  /// The plane the map lies on, which only shows once it is tilted.
  void _paintGround(Canvas canvas) {
    final shown = view.tilt / _MapView.maxTilt * grown;
    canvas.drawPath(
      _arc(0.17, 0, 2 * math.pi),
      Paint()..color = _accent.withValues(alpha: 0.16 * shown),
    );
    for (final (distance, alpha) in const <(double, double)>[
      (1.12, 0.3),
      (1.4, 0.2),
      (1.8, 0.12),
      (2.4, 0.07),
    ]) {
      canvas.drawPath(
        _arc(distance, 0, 2 * math.pi),
        Paint()
          ..style = PaintingStyle.stroke
          ..color = _textMuted.withValues(alpha: alpha * shown),
      );
    }
  }

  void _paintBranches(Canvas canvas, List<Color> colors, Set<String> lit) {
    final thickness = _MapView.growth(view.zoom);
    final line = Paint()
      ..style = PaintingStyle.stroke
      ..strokeCap = StrokeCap.round
      ..strokeWidth = 2 * thickness;
    for (var i = 0; i < map.categories.length; i++) {
      final half = pose.halves[i] * Curves.easeOutCubic.transform(grown);
      canvas.drawPath(
        _arc(_root, pose.centers[i] - half, half * 2),
        line..color = colors[i].withValues(alpha: 0.75 * _presence(i)),
      );
    }

    void branch(Offset start, double from, Offset end, double to) {
      final bend = (from + to) / 2;
      final a = _see(start * from);
      final b = _see(start * bend);
      final c = _see(end * bend);
      final d = _see(end * to);
      canvas.drawPath(
        Path()
          ..moveTo(a.dx, a.dy)
          ..cubicTo(b.dx, b.dy, c.dx, c.dy, d.dx, d.dy),
        line,
      );
    }

    for (final dot in map.dots) {
      // A memory branches off its entity, everything else off its slice's arc.
      final parent = dot.parent;
      final followed =
          active != null &&
          (dot == active || parent == active) &&
          lit.contains(dot.id);
      line
        ..strokeWidth = (followed ? 1.4 : 0.8) * thickness
        ..color = colors[dot.slice].withValues(
          alpha:
              (followed ? 0.85 : 0.26 * _presence(dot.slice)) * _arrival(dot),
        );
      branch(
        parent == null
            ? Offset.fromDirection(
                pose.centers[dot.slice] +
                    dot.across * pose.halves[dot.slice] * 0.35,
              )
            : pose.directionOf(parent),
        parent?.distance ?? map.radius * _root,
        pose.directionOf(dot),
        dot.distance,
      );
    }

    final dot = active;
    if (dot == null) return;
    // Connections that are not already a branch, bowed towards the middle.
    line
      ..strokeWidth = 1.1 * thickness
      ..color = _textSecondary.withValues(alpha: 0.55);
    final start = pose.positionOf(dot);
    for (final id in map.links[dot.id] ?? const <String>{}) {
      final other = map.byId[id];
      if (other == null || other.parent == dot || dot.parent == other) continue;
      final end = pose.positionOf(other);
      final (a, b, c) = (_see(start), _see((start + end) * 0.3), _see(end));
      canvas.drawPath(
        Path()
          ..moveTo(a.dx, a.dy)
          ..quadraticBezierTo(b.dx, b.dy, c.dx, c.dy),
        line,
      );
    }
  }

  void _paintDots(Canvas canvas, List<Color> colors, Set<String> lit) {
    final now = DateTime.now();
    for (final dot in map.dots) {
      final arrived = _arrival(dot);
      if (arrived == 0) continue;
      final (center, scale) = view.show(pose.positionOf(dot), map.radius);
      final isLit = lit.contains(dot.id);
      final created = dot.memory?.createdAt;
      final days = created == null ? 0 : now.difference(created).inDays;
      // Memories dim with age, down to a floor that still reads, and with
      // distance from the viewer.
      final age = dot.memory == null ? 0.0 : (days / 120).clamp(0.0, 1.0);
      final alpha =
          _presence(dot.slice, lit: isLit) *
          arrived *
          math.min(1, scale / view.zoom) *
          (_following && isLit ? 1 : 1 - 0.5 * age);
      final radius =
          dot.radius *
          _MapView.growth(scale) *
          Curves.easeOutBack.transform(arrived) *
          (1 + 0.45 * pose.open[dot.slice]);
      if (dot.memory != null && days < 7) {
        canvas.drawCircle(
          center,
          radius * 2.1,
          Paint()..color = colors[dot.slice].withValues(alpha: 0.2 * alpha),
        );
      }
      canvas.drawCircle(
        center,
        radius,
        Paint()..color = colors[dot.slice].withValues(alpha: alpha),
      );
      if (dot == active) {
        canvas.drawCircle(
          center,
          radius + 3.5,
          Paint()
            ..style = PaintingStyle.stroke
            ..strokeWidth = 1.6
            ..color = _textPrimary,
        );
      }
    }
  }

  /// Names what is followed, else what an opened slice holds, else the
  /// busiest entity of each slice, and more from close up. What would overlap
  /// or belongs to a slice in the background is left out.
  void _paintNames(Canvas canvas, Size size, Set<String> lit) {
    final screen = Rect.fromCenter(
      center: Offset.zero,
      width: size.width,
      height: size.height,
    );
    final placed = <Rect>[];
    final named = <int>{};
    for (final dot in <_MapDot>[
      if (active?.entity != null) active!,
      ...map.dots.where((dot) => dot.entity != null),
      if (view.memoriesShown > 0)
        ...map.dots.where((dot) => dot.memory != null),
    ]) {
      final isEntity = dot.entity != null;
      final busiest = isEntity && named.add(dot.slice);
      final inFront = 1 - pose.openness + pose.open[dot.slice];
      final double shown;
      if (_following) {
        shown = lit.contains(dot.id) ? (isEntity ? 1 : view.memoriesShown) : 0;
      } else if (isEntity) {
        shown = math.max(
          math.max(view.namesShown * inFront, pose.open[dot.slice]),
          busiest ? 1 - 2 * pose.openness : 0,
        );
      } else {
        shown = view.memoriesShown * inFront;
      }
      if (shown * _arrival(dot) < 0.5) continue;
      final (at, scale) = view.show(pose.positionOf(dot), map.radius);
      if (!screen.contains(at)) continue;
      final text = names.putIfAbsent(dot.id, () => _name(dot));
      // On the far side of the dot, so the middle stays clear.
      final away = Offset.fromDirection(
        (at - _see(pose.positionOf(dot) * 0.95)).direction,
      );
      final edge = at + away * (dot.radius * _MapView.growth(scale) + 6);
      final width = text.width + 10;
      final height = text.height + 3;
      final room = math.max(0.0, (size.width - width) / 2 - 4);
      final box = Rect.fromLTWH(
        (edge.dx + (away.dx - 1) / 2 * width).clamp(
          -room - width / 2,
          room - width / 2,
        ),
        edge.dy + (away.dy - 1) / 2 * height,
        width,
        height,
      );
      if (placed.any((other) => other.overlaps(box))) continue;
      placed.add(box);
      canvas.drawRRect(
        RRect.fromRectAndRadius(box, const Radius.circular(6)),
        Paint()..color = _bgPrimary.withValues(alpha: 0.78),
      );
      text.paint(canvas, box.topLeft + const Offset(5, 1.5));
    }
  }

  static TextPainter _name(_MapDot dot) => TextPainter(
    text: TextSpan(
      text: dot.text,
      style: TextStyle(
        color: dot.entity == null ? _textSecondary : _textPrimary,
        fontSize: 11.5,
        fontWeight: dot.entity == null ? FontWeight.w400 : FontWeight.w600,
      ),
    ),
    textDirection: TextDirection.ltr,
    maxLines: dot.entity == null ? 2 : 1,
    ellipsis: '…',
  )..layout(maxWidth: 150);

  @override
  bool shouldRepaint(_MemoryMapPainter old) =>
      old.map != map ||
      old.pose != pose ||
      old.view != view ||
      old.grown != grown ||
      old.active != active;
}
