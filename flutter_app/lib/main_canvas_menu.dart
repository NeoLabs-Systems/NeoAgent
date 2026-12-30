part of 'main.dart';

const double _canvasMenuWidth = 300;

/// In the bar over a chat: the canvases of this chat and of its agents' other
/// chats. It is there once an agent has made one.
class _CanvasMenuButton extends StatelessWidget {
  const _CanvasMenuButton({required this.controller});

  final NeoAgentController controller;

  Future<void> _delete(BuildContext context, CanvasSummary canvas) async {
    final confirmed = await _confirmIntegrationAction(
      context,
      icon: Icons.delete_outline_rounded,
      title: appStrings.canvasDeleteTitle(canvas.title),
      body: appStrings.canvasDeleteBody,
      confirmLabel: appStrings.delete,
    );
    if (!confirmed) return;
    try {
      await controller.deleteCanvas(canvas.id);
    } catch (error) {
      controller.showInlineError(controller.friendlyErrorMessage(error));
    }
  }

  @override
  Widget build(BuildContext context) {
    final (:here, :elsewhere) = controller.reachableCanvases;
    if (here.isEmpty && elsewhere.isEmpty) return const SizedBox.shrink();
    final open = controller.openCanvas?.id;
    return MenuAnchor(
      // Under the button, to the left: over the chat instead of the canvas.
      style: const MenuStyle(alignment: AlignmentDirectional.bottomEnd),
      alignmentOffset: const Offset(-_canvasMenuWidth, 4),
      menuChildren: <Widget>[
        for (final (heading, canvases) in <(String, List<CanvasSummary>)>[
          (appStrings.canvasesHere, here),
          (appStrings.canvasesElsewhere, elsewhere),
        ])
          if (canvases.isNotEmpty) ...<Widget>[
            _CanvasMenuHeading(heading),
            for (final canvas in canvases)
              OverCanvas(
                child: _CanvasMenuItem(
                  canvas: canvas,
                  open: canvas.id == open,
                  isNew: controller.canvases.isNew(canvas),
                  onPressed: () => _CanvasSplit.of(context)?.show(canvas),
                  onDelete: () => _delete(context, canvas),
                ),
              ),
          ],
      ],
      builder: (context, menu, _) => IconButton(
        tooltip: appStrings.canvases,
        onPressed: () => menu.isOpen ? menu.close() : menu.open(),
        icon: Badge(
          isLabelVisible: here.any(controller.canvases.isNew),
          backgroundColor: _accent,
          smallSize: 7,
          child: Icon(
            Icons.view_sidebar_outlined,
            size: 20,
            color: open == null ? _textSecondary : _accent,
          ),
        ),
      ),
    );
  }
}

class _CanvasMenuHeading extends StatelessWidget {
  const _CanvasMenuHeading(this.text);

  final String text;

  @override
  Widget build(BuildContext context) => OverCanvas(
    child: Padding(
      padding: const EdgeInsets.fromLTRB(16, 10, 16, 4),
      child: Text(
        text,
        style: TextStyle(
          color: _textMuted,
          fontSize: 12,
          fontWeight: FontWeight.w700,
        ),
      ),
    ),
  );
}

class _CanvasMenuItem extends StatelessWidget {
  const _CanvasMenuItem({
    required this.canvas,
    required this.open,
    required this.isNew,
    required this.onPressed,
    required this.onDelete,
  });

  final CanvasSummary canvas;
  final bool open;
  final bool isNew;
  final VoidCallback onPressed;
  final VoidCallback onDelete;

  @override
  Widget build(BuildContext context) => SizedBox(
    width: _canvasMenuWidth,
    child: MenuItemButton(
      style: MenuItemButton.styleFrom(
        padding: const EdgeInsets.only(left: 16, right: 6),
        visualDensity: VisualDensity.standard,
      ),
      leadingIcon: Icon(
        _canvasIcon(canvas.kind),
        size: 18,
        color: open ? _accent : _textSecondary,
      ),
      trailingIcon: _ChatRowMenuButton(
        tooltip: appStrings.delete,
        icon: Icons.delete_outline_rounded,
        size: 36,
        onPressed: () {
          MenuController.maybeOf(context)?.close();
          onDelete();
        },
      ),
      onPressed: onPressed,
      child: Row(
        children: <Widget>[
          Flexible(
            child: Text(
              canvas.title,
              maxLines: 1,
              overflow: TextOverflow.ellipsis,
              style: TextStyle(
                fontWeight: open || isNew ? FontWeight.w700 : FontWeight.w600,
              ),
            ),
          ),
          if (isNew) ...<Widget>[
            const SizedBox(width: AppSpacing.xs),
            const _NewCanvasDot(),
          ],
        ],
      ),
    ),
  );
}

/// In a message: what its run built, or is building right now.
class _CanvasCards extends StatelessWidget {
  const _CanvasCards({required this.canvases, required this.atWork});

  final List<CanvasSummary> canvases;
  final bool atWork;

  @override
  Widget build(BuildContext context) => Wrap(
    spacing: 8,
    runSpacing: 8,
    children: <Widget>[
      for (final canvas in canvases)
        _AppLinkCard(
          title: canvas.title,
          subtitle: atWork ? appStrings.inProgress : appStrings.open,
          icon: _canvasIcon(canvas.kind),
          onTap: () => _CanvasSplit.of(context)?.show(canvas),
        ),
    ],
  );
}
