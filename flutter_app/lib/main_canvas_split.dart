part of 'main.dart';

/// The least a chat and a canvas need to stand beside each other.
const double _minChatWidth = 360;
const double _minCanvasWidth = 400;
const double _canvasRailWidth = 44;

/// The chat page with the open canvas at its side. Where the window has no room
/// for both, a canvas gets a screen of its own. Minimized, it leaves a rail.
class _CanvasSplit extends StatefulWidget {
  const _CanvasSplit({required this.controller, required this.child});

  final NeoAgentController controller;
  final Widget child;

  static _CanvasSplitState? of(BuildContext context) =>
      context.findAncestorStateOfType<_CanvasSplitState>();

  @override
  State<_CanvasSplit> createState() => _CanvasSplitState();
}

class _CanvasSplitState extends State<_CanvasSplit> {
  late double _share = widget.controller.canvasShare;
  bool _resizing = false;

  /// Whether an open canvas stands beside the chat.
  bool _hasRoom = false;

  /// Brings a canvas in front of the user, wherever there is room for it.
  void show(CanvasSummary canvas) {
    final controller = widget.controller;
    if (!canvasPageSupported) {
      unawaited(controller.openCanvasInBrowser(canvas));
      return;
    }
    controller.openCanvasHere(canvas.id);
    if (_hasRoom) return;
    unawaited(
      Navigator.of(context).push(
        MaterialPageRoute<void>(
          fullscreenDialog: true,
          builder: (_) => _CanvasScreen(controller: controller),
        ),
      ),
    );
  }

  void _resize(double by, double width) => setState(() {
    final pane = _paneWidth(width) - by;
    _share = pane.clamp(_minCanvasWidth, width - _minChatWidth) / width;
  });

  double _paneWidth(double width) =>
      (width * _share).clamp(_minCanvasWidth, width - _minChatWidth);

  @override
  Widget build(BuildContext context) => LayoutBuilder(
    builder: (context, constraints) {
      final width = constraints.maxWidth;
      _hasRoom =
          canvasPageSupported && width >= _minChatWidth + _minCanvasWidth;
      final controller = widget.controller;
      final open = _hasRoom && controller.openCanvas != null;
      final minimized = open && controller.canvasMinimized;
      final pane = open ? _CanvasDivider.width + _paneWidth(width) : 0.0;
      return ClipRect(
        child: Stack(
          children: <Widget>[
            Positioned.fill(
              right: minimized ? _canvasRailWidth : pane,
              child: widget.child,
            ),
            if (minimized)
              Positioned(
                top: 0,
                bottom: 0,
                right: 0,
                width: _canvasRailWidth,
                child: _CanvasRail(controller: controller, onShow: show),
              ),
            if (open)
              _CanvasDrawer(
                key: const ValueKey<String>('canvas-drawer'),
                width: pane,
                shut: minimized,
                child: Row(
                  children: <Widget>[
                    _CanvasDivider(
                      onResize: (by) => _resize(by, width),
                      onResizing: (resizing) {
                        setState(() => _resizing = resizing);
                        if (!resizing) {
                          unawaited(controller.setCanvasShare(_share));
                        }
                      },
                    ),
                    Expanded(
                      child: _CanvasPane(
                        controller: controller,
                        onClose: controller.closeCanvas,
                        onMinimize: controller.minimizeCanvas,
                        covered: _resizing,
                        away: minimized,
                      ),
                    ),
                  ],
                ),
              ),
          ],
        ),
      );
    },
  );
}

/// Slides the canvas in from the side and out again. Shut, it lies past the
/// edge of the window: taken out of the page, a browser would load it anew and
/// lose the view the user had set.
class _CanvasDrawer extends StatelessWidget {
  const _CanvasDrawer({
    super.key,
    required this.width,
    required this.shut,
    required this.child,
  });

  final double width;
  final bool shut;
  final Widget child;

  @override
  Widget build(BuildContext context) => TweenAnimationBuilder<double>(
    tween: Tween<double>(begin: 1, end: shut ? 1 : 0),
    duration: MediaQuery.disableAnimationsOf(context)
        ? Duration.zero
        : const Duration(milliseconds: 260),
    curve: Curves.easeOutCubic,
    builder: (_, away, child) => Positioned(
      top: 0,
      bottom: 0,
      right: -width * away,
      width: width,
      child: child!,
    ),
    child: ExcludeSemantics(
      excluding: shut,
      child: ExcludeFocus(excluding: shut, child: child),
    ),
  );
}

/// What a minimized canvas leaves at the edge: this chat's canvases.
class _CanvasRail extends StatelessWidget {
  const _CanvasRail({required this.controller, required this.onShow});

  final NeoAgentController controller;
  final ValueChanged<CanvasSummary> onShow;

  @override
  Widget build(BuildContext context) => DecoratedBox(
    decoration: BoxDecoration(
      color: _bgSecondary,
      border: Border(left: BorderSide(color: _border)),
    ),
    child: ListView(
      padding: const EdgeInsets.symmetric(vertical: AppSpacing.xs),
      children: <Widget>[
        for (final canvas in _canvasesInOrder(controller))
          Tooltip(
            message: appStrings.canvasShow(canvas.title),
            child: RotatedBox(
              quarterTurns: 1,
              child: _CanvasTab(
                canvas: canvas,
                active: canvas.id == controller.openCanvas?.id,
                isNew: controller.canvases.isNew(canvas),
                onTap: () => onShow(canvas),
              ),
            ),
          ),
      ],
    ),
  );
}

/// The line between chat and canvas, which can be dragged.
class _CanvasDivider extends StatefulWidget {
  const _CanvasDivider({required this.onResize, required this.onResizing});

  static const double width = 9;

  final ValueChanged<double> onResize;
  final ValueChanged<bool> onResizing;

  @override
  State<_CanvasDivider> createState() => _CanvasDividerState();
}

class _CanvasDividerState extends State<_CanvasDivider> {
  // The pointer over it shows in the cursor alone: the frame beside it takes
  // the pointer without a word, and the line would stay lit.
  bool _dragging = false;

  void _drag(bool dragging) {
    setState(() => _dragging = dragging);
    widget.onResizing(dragging);
  }

  @override
  Widget build(BuildContext context) => Semantics(
    label: appStrings.canvasResize,
    onIncrease: () => widget.onResize(-40),
    onDecrease: () => widget.onResize(40),
    child: MouseRegion(
      cursor: SystemMouseCursors.resizeColumn,
      child: GestureDetector(
        behavior: HitTestBehavior.opaque,
        dragStartBehavior: DragStartBehavior.down,
        onHorizontalDragStart: (_) => _drag(true),
        onHorizontalDragUpdate: (details) => widget.onResize(details.delta.dx),
        onHorizontalDragEnd: (_) => _drag(false),
        onHorizontalDragCancel: () => _drag(false),
        child: SizedBox(
          width: _CanvasDivider.width,
          height: double.infinity,
          child: Center(
            child: AnimatedContainer(
              duration: const Duration(milliseconds: 160),
              width: _dragging ? 3 : 1,
              color: _dragging ? _accent : _border,
            ),
          ),
        ),
      ),
    ),
  );
}

/// A canvas on a screen of its own.
class _CanvasScreen extends StatelessWidget {
  const _CanvasScreen({required this.controller});

  final NeoAgentController controller;

  @override
  Widget build(BuildContext context) => Scaffold(
    backgroundColor: _bgPrimary,
    body: SafeArea(
      child: ListenableBuilder(
        listenable: controller,
        builder: (context, _) => _CanvasPane(
          controller: controller,
          onClose: () => Navigator.of(context).maybePop(),
          onMention: () => Navigator.of(context).maybePop(),
        ),
      ),
    ),
  );
}
