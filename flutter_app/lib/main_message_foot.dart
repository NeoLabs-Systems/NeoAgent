part of 'main.dart';

/// When a message was written, and a button that copies its text.
class _MessageFoot extends StatelessWidget {
  const _MessageFoot({required this.entry});

  final ChatEntry entry;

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
      ],
    );
  }
}
