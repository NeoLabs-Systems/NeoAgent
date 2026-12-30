part of 'main.dart';

/// When a message was written, and a button that copies its text.
class _MessageFoot extends StatefulWidget {
  const _MessageFoot({required this.entry});

  final ChatEntry entry;

  @override
  State<_MessageFoot> createState() => _MessageFootState();
}

class _MessageFootState extends State<_MessageFoot> {
  Timer? _said;

  Future<void> _copy() async {
    await Clipboard.setData(ClipboardData(text: widget.entry.content));
    if (!mounted) return;
    _said?.cancel();
    setState(() {
      _said = Timer(const Duration(seconds: 2), () {
        if (mounted) setState(() => _said = null);
      });
    });
  }

  @override
  void dispose() {
    _said?.cancel();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final color = widget.entry.role == 'user'
        ? const Color(0xCCFFFFFF)
        : _textSecondary;
    return Row(
      mainAxisSize: MainAxisSize.min,
      children: <Widget>[
        Text(
          widget.entry.createdAtLabel,
          style: Theme.of(context).textTheme.bodySmall?.copyWith(color: color),
        ),
        if (widget.entry.content.trim().isNotEmpty) ...<Widget>[
          const SizedBox(width: 2),
          IconButton(
            tooltip: _said == null
                ? appStrings.copy
                : appStrings.sharedMessagingCopied,
            onPressed: _copy,
            visualDensity: VisualDensity.compact,
            constraints: const BoxConstraints.tightFor(width: 32, height: 32),
            padding: EdgeInsets.zero,
            icon: Icon(
              _said == null ? Icons.copy_rounded : Icons.check_rounded,
              size: 15,
              color: color,
            ),
          ),
        ],
      ],
    );
  }
}
