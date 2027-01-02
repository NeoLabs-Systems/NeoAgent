part of 'main.dart';

// ---------------------------------------------------------------------------
// The memory map as something to look around in: a flat disc in space that is
// moved, zoomed, turned and tilted. Hover or tap a dot to follow it, tap a
// category to open it up. Nothing redraws at rest. Painting is in
// main_memory_graph_painter.dart, geometry in main_memory_graph_layout.dart.
// ---------------------------------------------------------------------------

class _MemoryMapCanvas extends StatefulWidget {
  const _MemoryMapCanvas({
    required this.controller,
    required this.graph,
    required this.selectedId,
    required this.onEntityTap,
    this.fillsPage = false,
  });

  final NeoAgentController controller;
  final MemoryGraph graph;
  final String? selectedId;
  final ValueChanged<MemoryEntity> onEntityTap;

  /// Nothing scrolls around the map, so every drag and wheel turn is its own.
  final bool fillsPage;

  @override
  State<_MemoryMapCanvas> createState() => _MemoryMapCanvasState();
}

class _MemoryMapCanvasState extends State<_MemoryMapCanvas>
    with TickerProviderStateMixin {
  /// Room a category label needs beside the map; narrower canvases show only
  /// the opened category's label, which sits above the map.
  static const double _labelRoom = 116;

  late final AnimationController _grow = AnimationController(
    vsync: this,
    duration: const Duration(milliseconds: 1100),
  );
  late final AnimationController _turn = AnimationController(
    vsync: this,
    duration: const Duration(milliseconds: 620),
    value: 1,
  );
  late final AnimationController _fly = AnimationController(
    vsync: this,
    duration: const Duration(milliseconds: 480),
    value: 1,
  );
  final Map<String, TextPainter> _names = <String, TextPainter>{};
  late _MemoryMap _map;
  MemoryGraph? _mapped;
  Brightness? _mappedBrightness;
  Offset _center = Offset.zero;

  late _MapPose _from;
  late _MapPose _to;
  _MapView _viewFrom = const _MapView();
  _MapView _viewTo = const _MapView();

  String? _opened;
  String? _hoveredId;
  String? _tappedMemoryId;

  /// The drag under way: the view it began with, the point of the map under
  /// the pointer, and whether it tilts the map, once that is clear.
  _MapView _grabbedView = const _MapView();
  Offset _grabbedPoint = Offset.zero;
  Offset _grabbedAt = Offset.zero;
  PointerDeviceKind? _grabbedWith;
  bool? _tilting;
  bool _secondaryButton = false;

  bool get _still => MediaQuery.disableAnimationsOf(context);

  _MapPose get _pose =>
      _from.lerp(_to, Curves.easeInOutCubic.transform(_turn.value));

  _MapView get _view =>
      _viewFrom.lerp(_viewTo, Curves.easeInOutCubic.transform(_fly.value));

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (_still) {
      _grow.value = 1;
    } else if (_grow.isDismissed) {
      unawaited(_grow.forward());
    }
  }

  @override
  void dispose() {
    _grow.dispose();
    _turn.dispose();
    _fly.dispose();
    _forgetNames();
    super.dispose();
  }

  void _forgetNames() {
    for (final painter in _names.values) {
      painter.dispose();
    }
    _names.clear();
  }

  void _layOut(double radius) {
    final sameGraph = identical(_mapped, widget.graph);
    if (sameGraph &&
        _map.radius == radius &&
        _mappedBrightness == _appBrightness) {
      return;
    }
    _map = _MemoryMap.build(widget.graph, radius);
    _mapped = widget.graph;
    _mappedBrightness = _appBrightness;
    _forgetNames();
    if (!sameGraph) {
      if (!_map.categories.contains(_opened)) _opened = null;
      _from = _to = _poseFor(_opened);
    }
  }

  _MapPose _poseFor(String? category) => _MapPose.of(
    _map.counts,
    category == null ? null : _map.categories.indexOf(category),
  );

  void _open(String? category) {
    setState(() {
      _from = _pose;
      _opened = category == _opened ? null : category;
      _to = _poseFor(_opened);
      _tappedMemoryId = null;
    });
    _play(_turn);
  }

  /// Looks at the map from [view], at once or gliding there.
  void _look(_MapView view, {bool glide = false}) {
    setState(() {
      _viewFrom = glide ? _view : view;
      _viewTo = view;
    });
    if (glide) _play(_fly);
  }

  void _play(AnimationController motion) {
    if (_still) {
      motion.value = 1;
    } else {
      unawaited(motion.forward(from: 0));
    }
  }

  void _zoomBy(double factor, {Offset at = Offset.zero, bool glide = false}) {
    final view = _view;
    final point = view.pointAt(at, _map.radius);
    _look(
      view.copyWith(zoom: view.zoom * factor).holding(point, at, _map.radius),
      glide: glide,
    );
  }

  void _onPointerSignal(PointerSignalEvent event) {
    final keyboard = HardwareKeyboard.instance;
    final factor = switch (event) {
      PointerScaleEvent(:final scale) => scale,
      // Beside other content a plain wheel scrolls the page.
      PointerScrollEvent(:final scrollDelta)
          when widget.fillsPage ||
              keyboard.isControlPressed ||
              keyboard.isMetaPressed =>
        math.exp(-scrollDelta.dy / 400),
      _ => null,
    };
    if (factor == null) return;
    GestureBinding.instance.pointerSignalResolver.register(
      event,
      (event) => _zoomBy(factor, at: event.localPosition - _center),
    );
  }

  void _onGrab(ScaleStartDetails details) {
    _grabbedView = _view;
    _grabbedAt = details.localFocalPoint - _center;
    _grabbedPoint = _grabbedView.pointAt(_grabbedAt, _map.radius);
    _grabbedWith = details.kind;
    _tilting = _secondaryButton || HardwareKeyboard.instance.isShiftPressed
        ? true
        : null;
  }

  void _onDrag(ScaleUpdateDetails details) {
    final at = details.localFocalPoint - _center;
    final moved = at - _grabbedAt;
    if (_tilting == null) {
      final twoFingers =
          details.pointerCount > 1 && _grabbedWith == PointerDeviceKind.touch;
      // Two fingers never move quite alike, so a little of either is ignored.
      if (!twoFingers ||
          (details.scale - 1).abs() > 0.1 ||
          math.cos(details.rotation) < 0.98 ||
          moved.dx.abs() > 14) {
        _tilting = false;
      } else if (moved.dy.abs() > 14) {
        _tilting = true;
      }
    }
    final view = _grabbedView;
    switch (_tilting) {
      case true:
        _look(
          view.copyWith(
            turn: view.turn - moved.dx * 0.006,
            tilt: view.tilt - moved.dy * 0.006,
          ),
        );
      case false:
        _look(
          view
              .copyWith(
                zoom: view.zoom * details.scale,
                turn: view.turn + details.rotation,
              )
              .holding(_grabbedPoint, at, _map.radius),
        );
      case null:
        break;
    }
  }

  _MapDot? _dotAt(Offset at) {
    final pose = _pose;
    final view = _view;
    _MapDot? best;
    var closest = double.infinity;
    for (final dot in _map.dots) {
      final (seen, scale) = view.show(pose.positionOf(dot), _map.radius);
      final away = (seen - at).distance;
      final reach = math.max(dot.radius * _MapView.growth(scale) + 4, 9);
      if (away < closest && away <= reach) {
        best = dot;
        closest = away;
      }
    }
    return best;
  }

  void _onTap(Offset at) {
    final dot = _dotAt(at);
    if (dot?.entity case final entity?) {
      setState(() => _tappedMemoryId = null);
      widget.onEntityTap(entity);
      return;
    }
    if (dot != null) {
      setState(
        () => _tappedMemoryId = dot.id == _tappedMemoryId ? null : dot.id,
      );
      return;
    }
    final point = _view.pointAt(at, _map.radius);
    final inside = point.distance > 0.2 && point.distance < 1.1;
    final slice = inside ? _pose.sliceAt(point.direction) : null;
    if (slice != null || _opened != null) {
      _open(slice == null ? null : _map.categories[slice]);
    } else {
      setState(() => _tappedMemoryId = null);
    }
  }

  @override
  Widget build(BuildContext context) {
    return DecoratedBox(
      decoration: _graphSurfaceDecoration(),
      child: LayoutBuilder(
        builder: (context, constraints) {
          _center = constraints.biggest.center(Offset.zero);
          final roomy = _center.dx - _labelRoom >= 200;
          _layOut(
            math.max(
              40,
              math.min(_center.dy - 48, _center.dx - (roomy ? _labelRoom : 12)),
            ),
          );
          return ClipRRect(
            borderRadius: BorderRadius.circular(16),
            child: Stack(
              children: <Widget>[
                Positioned.fill(child: _interactive(_scene(roomy))),
                Positioned(
                  right: 8,
                  bottom: 8,
                  child: _MapControls(
                    onZoomIn: () => _zoomBy(1.6, glide: true),
                    onZoomOut: () => _zoomBy(1 / 1.6, glide: true),
                    onTilt: () => _look(
                      _view.copyWith(tilt: _viewTo.tilt > 0.1 ? 0 : 0.9),
                      glide: true,
                    ),
                    onReset: () => _look(const _MapView(), glide: true),
                  ),
                ),
              ],
            ),
          );
        },
      ),
    );
  }

  Widget _interactive(Widget scene) => Listener(
    onPointerDown: (event) =>
        _secondaryButton = event.buttons & kSecondaryButton != 0,
    onPointerSignal: _onPointerSignal,
    child: MouseRegion(
      cursor: _hoveredId == null
          ? SystemMouseCursors.grab
          : SystemMouseCursors.click,
      onHover: (event) {
        final id = _dotAt(event.localPosition - _center)?.id;
        if (id != _hoveredId) setState(() => _hoveredId = id);
      },
      onExit: (_) => setState(() => _hoveredId = null),
      child: MediaQuery(
        // At rest a finger that moves up or down scrolls the page. Once the
        // view has changed the map claims it before the page does, which
        // counts the way of two fingers twice.
        data: widget.fillsPage || _viewTo.isHome
            ? MediaQuery.of(context)
            : MediaQuery.of(context).copyWith(
                gestureSettings: const DeviceGestureSettings(touchSlop: 4),
              ),
        child: GestureDetector(
          behavior: HitTestBehavior.opaque,
          onTapUp: (details) => _onTap(details.localPosition - _center),
          onScaleStart: _onGrab,
          onScaleUpdate: _onDrag,
          child: scene,
        ),
      ),
    ),
  );

  Widget _scene(bool roomy) {
    final pointed = _map.byId[_hoveredId] ?? _map.byId[_tappedMemoryId];
    return AnimatedBuilder(
      animation: Listenable.merge(<Listenable>[_grow, _turn, _fly]),
      builder: (context, _) {
        final pose = _pose;
        final view = _view;
        final (middle, middleScale) = view.show(Offset.zero, _map.radius);
        final mascot = _map.radius * 0.29;
        return Stack(
          children: <Widget>[
            Positioned.fill(
              child: CustomPaint(
                painter: _MemoryMapPainter(
                  map: _map,
                  pose: pose,
                  view: view,
                  grown: _grow.value,
                  active: pointed ?? _map.byId[widget.selectedId],
                  names: _names,
                ),
              ),
            ),
            for (var i = 0; i < _map.categories.length; i++)
              ..._sliceMarks(i, pose, view, roomy),
            _centered(
              // It stands on the tilted map instead of sinking into it.
              _center +
                  middle.translate(
                    0,
                    -mascot * middleScale * math.sin(view.tilt) / 2,
                  ),
              IgnorePointer(
                child: Transform.scale(
                  scale: middleScale,
                  child: _LiveMascot(
                    controller: widget.controller,
                    size: mascot,
                  ),
                ),
              ),
            ),
            if (pointed?.memory case final memory?)
              Positioned.fill(
                child: _MemoryCard(
                  memory: memory,
                  at:
                      _center +
                      view.show(pose.positionOf(pointed!), _map.radius).$1,
                ),
              ),
          ],
        );
      },
    );
  }

  /// A slice's icon near the middle and its name outside the rings.
  List<Widget> _sliceMarks(int i, _MapPose pose, _MapView view, bool roomy) {
    final category = _map.categories[i];
    final direction = Offset.fromDirection(pose.centers[i]);
    final open = pose.open[i];
    // Beside an opened slice the others are too narrow for their names, and
    // from close up the memories take their place.
    final named =
        (roomy ? math.max(1 - 2 * pose.openness, open) : open) *
        (1 - view.memoriesShown);
    final label = _memoryCategoryLabel(category);
    final (icon, iconScale) = view.show(
      direction * (_map.radius * 0.27),
      _map.radius,
    );
    final (edge, _) = view.show(direction * _map.radius, _map.radius);
    final (inner, _) = view.show(direction * (_map.radius * 0.9), _map.radius);
    final outwards = Offset.fromDirection((edge - inner).direction);
    return <Widget>[
      _centered(
        _center + icon,
        Tooltip(
          message: label,
          child: InkResponse(
            radius: 16,
            onTap: () => _open(category),
            child: Padding(
              padding: const EdgeInsets.all(5),
              child: Icon(
                _memoryCategories[category]!.$1,
                size:
                    math.min(18, _map.radius * 0.09) *
                    _MapView.growth(iconScale),
                color: _memoryCategoryColor(category),
              ),
            ),
          ),
        ),
      ),
      if (named > 0)
        _centered(
          _center + edge + outwards * 14,
          align: outwards,
          IgnorePointer(
            child: Opacity(
              opacity: (named * _grow.value).clamp(0.0, 1.0),
              child: Text.rich(
                TextSpan(
                  text: label,
                  children: <InlineSpan>[
                    TextSpan(
                      text: '  ${_map.counts[i]}',
                      style: TextStyle(
                        color: _textMuted,
                        fontWeight: FontWeight.w500,
                      ),
                    ),
                  ],
                ),
                style: TextStyle(
                  color: _textPrimary,
                  fontSize: 13,
                  fontWeight: FontWeight.w600,
                ),
              ),
            ),
          ),
        ),
    ];
  }

  /// Puts [child]'s middle on [at], or its near edge when [align] points away
  /// from the map.
  static Widget _centered(
    Offset at,
    Widget child, {
    Offset align = Offset.zero,
  }) => Positioned(
    left: at.dx,
    top: at.dy,
    child: FractionalTranslation(
      translation: Offset((align.dx - 1) / 2, (align.dy - 1) / 2),
      child: child,
    ),
  );
}

class _MapControls extends StatelessWidget {
  const _MapControls({
    required this.onZoomIn,
    required this.onZoomOut,
    required this.onTilt,
    required this.onReset,
  });

  final VoidCallback onZoomIn;
  final VoidCallback onZoomOut;
  final VoidCallback onTilt;
  final VoidCallback onReset;

  @override
  Widget build(BuildContext context) {
    return _PanelSurface(
      padding: const EdgeInsets.all(2),
      borderRadius: BorderRadius.circular(12),
      fillColor: _bgCard.withValues(alpha: 0.9),
      borderColor: _borderLight,
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: <Widget>[
          for (final (icon, tooltip, onPressed)
              in <(IconData, String, VoidCallback)>[
                (Icons.add, appStrings.zoomIn, onZoomIn),
                (Icons.remove, appStrings.zoomOut, onZoomOut),
                (Icons.threed_rotation, appStrings.tiltView, onTilt),
                (
                  Icons.center_focus_strong_outlined,
                  appStrings.resetView,
                  onReset,
                ),
              ])
            IconButton(
              visualDensity: VisualDensity.compact,
              iconSize: 18,
              tooltip: tooltip,
              icon: Icon(icon, color: _textSecondary),
              onPressed: onPressed,
            ),
        ],
      ),
    );
  }
}

/// The memory under the pointer, next to its dot.
class _MemoryCard extends StatelessWidget {
  const _MemoryCard({required this.memory, required this.at});

  final MemoryGraphItem memory;
  final Offset at;

  @override
  Widget build(BuildContext context) {
    final created = memory.createdAt;
    return IgnorePointer(
      child: CustomSingleChildLayout(
        delegate: _BesideDot(at),
        child: _PanelSurface(
          padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 9),
          borderRadius: BorderRadius.circular(10),
          fillColor: _bgCard,
          borderColor: _borderLight,
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.start,
            children: <Widget>[
              Text(
                memory.content,
                maxLines: 5,
                overflow: TextOverflow.ellipsis,
                style: TextStyle(color: _textPrimary, fontSize: 13),
              ),
              const SizedBox(height: 3),
              Text(
                <String>[
                  _memoryCategoryLabel(memory.category),
                  if (created != null) _relativeTime(created),
                ].join(' · '),
                style: TextStyle(color: _textMuted, fontSize: 11),
              ),
            ],
          ),
        ),
      ),
    );
  }
}

/// Above the dot, or below it near the top edge, and always inside the map.
class _BesideDot extends SingleChildLayoutDelegate {
  const _BesideDot(this.dot);

  static const double _clearance = 14;

  final Offset dot;

  @override
  BoxConstraints getConstraintsForChild(BoxConstraints constraints) =>
      BoxConstraints(maxWidth: math.min(280, constraints.maxWidth - 16));

  @override
  Offset getPositionForChild(Size size, Size childSize) {
    final above = dot.dy - _clearance - childSize.height;
    return Offset(
      (dot.dx - childSize.width / 2).clamp(
        8,
        math.max(8, size.width - childSize.width - 8),
      ),
      above >= 8 ? above : dot.dy + _clearance,
    );
  }

  @override
  bool shouldRelayout(_BesideDot old) => old.dot != dot;
}
