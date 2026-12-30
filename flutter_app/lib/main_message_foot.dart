part of 'main.dart';

/// When a message was written, and a button that copies its text.
class _MessageFoot extends StatelessWidget {
  const _MessageFoot({required this.entry});

  final ChatEntry entry;

  @override
  Widget build(BuildContext context) {
    final color = entry.role == 'user'
        ? const Color(0xCCFFFFFF)
        : _textSecondary;
    return Row(
      mainAxisSize: MainAxisSize.min,
      children: <Widget>[
        Text(
          entry.createdAtLabel,
          style: Theme.of(context).textTheme.bodySmall?.copyWith(color: color),
        ),
        if (entry.content.trim().isNotEmpty) ...<Widget>[
          const SizedBox(width: 2),
          _CopyButton(text: entry.content, color: color),
        ],
      ],
    );
  }
}

/// Copies [text], and says for a moment that it did.
class _CopyButton extends StatefulWidget {
  const _CopyButton({required this.text, required this.color});

  final String text;
  final Color color;

  @override
  State<_CopyButton> createState() => _CopyButtonState();
}

class _CopyButtonState extends State<_CopyButton> {
  Timer? _said;

  Future<void> _copy() async {
    await Clipboard.setData(ClipboardData(text: widget.text));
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
  Widget build(BuildContext context) => IconButton(
    tooltip: _said == null ? appStrings.copy : appStrings.sharedMessagingCopied,
    onPressed: _copy,
    visualDensity: VisualDensity.compact,
    constraints: const BoxConstraints.tightFor(width: 32, height: 32),
    padding: EdgeInsets.zero,
    icon: Icon(
      _said == null ? Icons.copy_rounded : Icons.check_rounded,
      size: 15,
      color: widget.color,
    ),
  );
}
