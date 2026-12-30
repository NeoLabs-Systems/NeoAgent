part of 'main.dart';

/// When a message was written, and buttons that copy its text or say it
/// differently.
class _MessageFoot extends StatelessWidget {
  const _MessageFoot({required this.entry, this.onEdit});

  final ChatEntry entry;
  final VoidCallback? onEdit;

  @override
  Widget build(BuildContext context) {
    final color = entry.role == 'user'
        ? _onAccent.withValues(alpha: 0.8)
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
