part of 'main.dart';

IconData _canvasIcon(String kind) => switch (kind) {
  'cad' => Icons.view_in_ar_outlined,
  'pcb' => Icons.developer_board_outlined,
  'design' => Icons.palette_outlined,
  _ => Icons.dashboard_customize_outlined,
};

/// The canvases of the chat. Their order stays while the agent works on one.
List<CanvasSummary> _canvasesInOrder(NeoAgentController controller) =>
    controller.reachableCanvases.here
      ..sort((a, b) => a.title.compareTo(b.title));

/// The open canvas, with tabs when the chat has several.
class _CanvasPane extends StatelessWidget {
  const _CanvasPane({
    required this.controller,
    required this.onClose,
    this.onMinimize,
    this.onMention,
    this.covered = false,
    this.away = false,
  });

  final NeoAgentController controller;
  final VoidCallback onClose;

  /// Puts it aside, where the chat stands next to it.
  final VoidCallback? onMinimize;

  /// Called after something was put into the message field.
  final VoidCallback? onMention;
  final bool covered;

  /// Whether it is put aside just now.
  final bool away;

  @override
  Widget build(BuildContext context) {
    final canvas = controller.openCanvas;
    // Deleted, here or on another device.
    if (canvas == null) return const SizedBox.shrink();
    final here = _canvasesInOrder(controller);
    return Column(
      children: <Widget>[
        if (here.length > 1)
          _CanvasTabs(controller: controller, canvases: here, open: canvas.id),
        Expanded(
          child: _CanvasView(
            key: ValueKey<String>('canvas-${canvas.id}'),
            controller: controller,
            canvas: canvas,
            onClose: onClose,
            onMinimize: onMinimize,
            onMention: onMention,
            covered: covered || away || controller.incomingAgentCall != null,
            away: away,
          ),
        ),
      ],
    );
  }
}

class _CanvasTabs extends StatelessWidget {
  const _CanvasTabs({
    required this.controller,
    required this.canvases,
    required this.open,
  });

  final NeoAgentController controller;
  final List<CanvasSummary> canvases;
  final String open;

  @override
  Widget build(BuildContext context) => Container(
    height: 44,
    decoration: BoxDecoration(
      color: _bgSecondary,
      border: Border(bottom: BorderSide(color: _border)),
    ),
    child: ListView(
      scrollDirection: Axis.horizontal,
      padding: const EdgeInsets.symmetric(horizontal: AppSpacing.xs),
      children: <Widget>[
        for (final canvas in canvases)
          _CanvasTab(
            canvas: canvas,
            active: canvas.id == open,
            isNew: controller.canvases.isNew(canvas),
            onTap: () => controller.openCanvasHere(canvas.id),
          ),
      ],
    ),
  );
}

class _CanvasTab extends StatelessWidget {
  const _CanvasTab({
    required this.canvas,
    required this.active,
    required this.isNew,
    required this.onTap,
  });

  final CanvasSummary canvas;
  final bool active;
  final bool isNew;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) => Padding(
    padding: const EdgeInsets.symmetric(horizontal: 2, vertical: 5),
    child: Semantics(
      selected: active,
      button: true,
      child: Material(
        color: active ? _accentMuted : Colors.transparent,
        borderRadius: BorderRadius.circular(AppRadius.tag),
        child: InkWell(
          borderRadius: BorderRadius.circular(AppRadius.tag),
          onTap: onTap,
          child: Container(
            constraints: const BoxConstraints(maxWidth: 200),
            padding: const EdgeInsets.symmetric(horizontal: 12),
            child: Row(
              mainAxisSize: MainAxisSize.min,
              children: <Widget>[
                Icon(
                  _canvasIcon(canvas.kind),
                  size: 16,
                  color: active ? _accent : _textMuted,
                ),
                const SizedBox(width: AppSpacing.xs),
                Flexible(
                  child: Text(
                    canvas.title,
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: GoogleFonts.geist(
                      fontSize: 13,
                      fontWeight: active || isNew
                          ? FontWeight.w700
                          : FontWeight.w600,
                      color: active ? _textPrimary : _textSecondary,
                    ),
                  ),
                ),
                if (isNew) ...<Widget>[
                  const SizedBox(width: 6),
                  const _NewCanvasDot(),
                ],
              ],
            ),
          ),
        ),
      ),
    ),
  );
}

class _NewCanvasDot extends StatelessWidget {
  const _NewCanvasDot();

  @override
  Widget build(BuildContext context) => Container(
    width: 7,
    height: 7,
    decoration: BoxDecoration(color: _accent, shape: BoxShape.circle),
  );
}

/// The page of one canvas, and what it asks of the app.
class _CanvasView extends StatefulWidget {
  const _CanvasView({
    super.key,
    required this.controller,
    required this.canvas,
    required this.onClose,
    required this.onMinimize,
    required this.onMention,
    required this.covered,
    required this.away,
  });

  final NeoAgentController controller;
  final CanvasSummary canvas;
  final VoidCallback onClose;
  final VoidCallback? onMinimize;
  final VoidCallback? onMention;

  /// Something of the app needs the pointer over the page.
  final bool covered;
  final bool away;

  @override
  State<_CanvasView> createState() => _CanvasViewState();
}

class _CanvasViewState extends State<_CanvasView> {
  /// The page takes the look of the app when it opens.
  (Brightness, AppLanguage) get _currentLook =>
      (_appBrightness, currentAppLanguage);

  late (Brightness, AppLanguage) _look;
  Uri? _address;

  /// Runs for a moment after opening the page.
  Timer? _justOpened;
  bool _loaded = false;
  bool _saving = false;
  String? _error;

  @override
  void initState() {
    super.initState();
    unawaited(_open());
    _markSeen();
  }

  @override
  void didUpdateWidget(_CanvasView oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (_look != _currentLook) unawaited(_open());
    if (oldWidget.canvas.version != widget.canvas.version ||
        oldWidget.away != widget.away) {
      _markSeen();
    }
  }

  @override
  void dispose() {
    _justOpened?.cancel();
    super.dispose();
  }

  void _markSeen() => WidgetsBinding.instance.addPostFrameCallback((_) {
    if (mounted && !widget.away) widget.controller.seeCanvas(widget.canvas);
  });

  Future<void> _open() async {
    _look = _currentLook;
    _error = null;
    _loaded = false;
    _justOpened?.cancel();
    _justOpened = Timer(const Duration(seconds: 5), () {});
    try {
      final address = await widget.controller.canvasAddress(
        widget.canvas.id,
        beside: widget.onMinimize != null,
      );
      if (mounted) setState(() => _address = address);
    } catch (error) {
      _fail(widget.controller.friendlyErrorMessage(error));
    }
  }

  void _fail(String message) {
    if (mounted) setState(() => _error = message);
  }

  void _onMessage(CanvasMessage message) {
    switch (message) {
      case CanvasClose():
        widget.onClose();
      case CanvasMinimize():
        widget.onMinimize?.call();
      case CanvasMention(:final text):
        widget.controller.queueChatDraft(text);
        widget.onMention?.call();
      case CanvasSave(:final path):
        unawaited(_save(path));
      case CanvasExpired():
        // Right after opening, another new address would not help either.
        if (_justOpened?.isActive ?? false) {
          _fail(appStrings.yourSessionExpiredPleaseSignIn);
        } else {
          unawaited(_open());
        }
    }
  }

  Future<void> _save(String path) async {
    if (_saving) return;
    setState(() => _saving = true);
    try {
      await widget.controller.saveCanvasFile(widget.canvas, path);
    } catch (error) {
      if (mounted) {
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(
            content: Text(widget.controller.friendlyErrorMessage(error)),
          ),
        );
      }
    } finally {
      if (mounted) setState(() => _saving = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final address = _address;
    final error = _error;
    final inFront = ModalRoute.isCurrentOf(context) ?? true;
    return Stack(
      fit: StackFit.expand,
      children: <Widget>[
        if (address != null && error == null)
          CanvasPage(
            address: address,
            interactive: inFront && !widget.covered,
            onMessage: _onMessage,
            onLoaded: () => setState(() => _loaded = true),
            onFailed: () => _fail(appStrings.canvasUnreachable),
          ),
        AnimatedSwitcher(
          duration: const Duration(milliseconds: 220),
          child: error != null
              ? _CanvasTrouble(
                  message: error,
                  onRetry: () {
                    setState(() => _address = null);
                    unawaited(_open());
                  },
                  onClose: widget.onClose,
                )
              : _loaded
              ? const SizedBox.shrink()
              : ColoredBox(
                  color: _bgPrimary,
                  child: const Center(
                    child: SizedBox.square(
                      dimension: 22,
                      child: CircularProgressIndicator(strokeWidth: 2),
                    ),
                  ),
                ),
        ),
        if (_saving)
          const Align(
            alignment: Alignment.topCenter,
            child: LinearProgressIndicator(minHeight: 2),
          ),
      ],
    );
  }
}

class _CanvasTrouble extends StatelessWidget {
  const _CanvasTrouble({
    required this.message,
    required this.onRetry,
    required this.onClose,
  });

  final String message;
  final VoidCallback onRetry;
  final VoidCallback onClose;

  @override
  Widget build(BuildContext context) => ColoredBox(
    color: _bgPrimary,
    child: Center(
      child: Padding(
        padding: const EdgeInsets.all(AppSpacing.lg),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: <Widget>[
            Text(
              message,
              textAlign: TextAlign.center,
              style: TextStyle(color: _textSecondary, fontSize: 14),
            ),
            const SizedBox(height: AppSpacing.md),
            Wrap(
              spacing: AppSpacing.xs,
              children: <Widget>[
                TextButton(onPressed: onClose, child: Text(appStrings.close)),
                FilledButton(
                  onPressed: onRetry,
                  child: Text(appStrings.tryAgain),
                ),
              ],
            ),
          ],
        ),
      ),
    ),
  );
}
