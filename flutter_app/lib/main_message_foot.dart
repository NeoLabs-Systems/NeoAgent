part of 'main.dart';

/// Keeps a message's foot under it out of sight until the mouse is on the
/// message or, on a touch screen, it is tapped. The foot has its place all the
/// time, so nothing moves.
class _WithMessageFoot extends StatefulWidget {
  const _WithMessageFoot({
    required this.foot,
    required this.atEnd,
    required this.child,
  });

  /// Of the foot, which stands for the space between two messages.
  static const double height = 32;

  final _MessageFoot foot;

  /// Whether the message is at the end of the line, as the user's own are.
  final bool atEnd;
  final Widget child;

  @override
  State<_WithMessageFoot> createState() => _WithMessageFootState();
}

class _WithMessageFootState extends State<_WithMessageFoot> {
  bool _hovered = false;
  bool _tapped = false;
  bool _focused = false;

  @override
  Widget build(BuildContext context) {
    final shown =
        _hovered ||
        _tapped ||
        _focused ||
        // A screen reader finds only what is there.
        MediaQuery.accessibleNavigationOf(context);
    return TapRegion(
      onTapOutside: (_) {
        if (_tapped) setState(() => _tapped = false);
      },
      child: MouseRegion(
        onEnter: (_) => setState(() => _hovered = true),
        onExit: (_) => setState(() => _hovered = false),
        child: Column(
          crossAxisAlignment: widget.atEnd
              ? CrossAxisAlignment.end
              : CrossAxisAlignment.start,
          children: <Widget>[
            GestureDetector(
              supportedDevices: const <PointerDeviceKind>{
                PointerDeviceKind.touch,
                PointerDeviceKind.stylus,
              },
              excludeFromSemantics: true,
              onTap: () => setState(() => _tapped = !_tapped),
              child: widget.child,
            ),
            SizedBox(
              height: _WithMessageFoot.height,
              child: Focus(
                canRequestFocus: false,
                skipTraversal: true,
                onFocusChange: (focused) => setState(() => _focused = focused),
                child: IgnorePointer(
                  ignoring: !shown,
                  child: AnimatedOpacity(
                    opacity: shown ? 1 : 0,
                    duration: const Duration(milliseconds: 120),
                    child: widget.foot,
                  ),
                ),
              ),
            ),
          ],
        ),
      ),
    );
  }
}

/// When a message was written, and buttons that copy its text or say it
/// differently.
class _MessageFoot extends StatelessWidget {
  const _MessageFoot({required this.entry, this.onEdit});

  final ChatEntry entry;
  final VoidCallback? onEdit;

  @override
  Widget build(BuildContext context) {
    final color = _textSecondary;
    return Row(
      mainAxisSize: MainAxisSize.min,
      children: <Widget>[
        const SizedBox(width: 8),
        Text(
          entry.createdAtLabel,
          style: Theme.of(context).textTheme.bodySmall?.copyWith(color: color),
        ),
        if (entry.content.trim().isNotEmpty) ...<Widget>[
          const SizedBox(width: 2),
          CopyButton(text: entry.content, color: color),
        ],
        if (onEdit != null)
          IconButton(
            tooltip: appStrings.editMessage,
            onPressed: onEdit,
            visualDensity: VisualDensity.compact,
            constraints: const BoxConstraints.tightFor(width: 32, height: 32),
            padding: EdgeInsets.zero,
            icon: Icon(Icons.edit_outlined, size: 15, color: color),
          ),
      ],
    );
  }
}

/// Over the message field while an earlier message is in it: what sending it
/// does.
class _MessageEditStrip extends StatelessWidget {
  const _MessageEditStrip({required this.onCancel});

  final VoidCallback onCancel;

  @override
  Widget build(BuildContext context) => Padding(
    padding: const EdgeInsets.only(left: 12, bottom: 4),
    child: Row(
      children: <Widget>[
        Icon(Icons.edit_outlined, size: 16, color: _accent),
        const SizedBox(width: 8),
        Expanded(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: <Widget>[
              Text(
                appStrings.editMessage,
                style: TextStyle(
                  color: _textPrimary,
                  fontSize: 13,
                  fontWeight: FontWeight.w600,
                ),
              ),
              Text(
                appStrings.editMessageHint,
                style: TextStyle(color: _textSecondary, fontSize: 12),
              ),
            ],
          ),
        ),
        IconButton(
          tooltip: appStrings.cancel,
          onPressed: onCancel,
          icon: Icon(Icons.close_rounded, size: 18, color: _textSecondary),
        ),
      ],
    ),
  );
}
