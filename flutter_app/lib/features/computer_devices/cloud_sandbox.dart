import 'package:material_ui/material_ui.dart';

import 'package:neoagent_flutter/src/l10n/app_language.dart';

/// The user's NeoRouter sandbox as the devices snapshot reports it.
class CloudSandbox {
  const CloudSandbox({
    this.connected = false,
    this.refused = '',
    this.state = 'stopped',
    this.lastError = '',
    this.cpu = 0,
    this.memoryMb = 0,
    this.idleSeconds = 0,
    this.agentActive = false,
  });

  factory CloudSandbox.fromJson(Object? raw) {
    if (raw is! Map) return const CloudSandbox();
    final sandbox = raw['sandbox'] is Map ? raw['sandbox'] as Map : const {};
    final control = raw['control'];
    double number(Object? v) => v is num ? v.toDouble() : 0;
    return CloudSandbox(
      connected: raw['connected'] == true,
      refused: raw['refused']?.toString() ?? '',
      state: raw['state']?.toString() ?? 'stopped',
      lastError: raw['lastError']?.toString() ?? '',
      cpu: number(sandbox['cpu']),
      memoryMb: number(sandbox['memoryMb']),
      idleSeconds: number(sandbox['idleSeconds']).round(),
      agentActive: control is Map && control['ownerType'] == 'agent',
    );
  }

  /// The computer target that points at the sandbox.
  static const String target = 'sandbox';

  /// A NeoRouter with its Sandboxes role switched on is connected.
  final bool connected;

  /// Why that NeoRouter gives no sandboxes; see [refusalText]. Empty when it
  /// does.
  final String refused;

  /// ready, starting or stopped. The first command makes the sandbox.
  final String state;
  final String lastError;
  final double cpu;
  final double memoryMb;
  final int idleSeconds;
  final bool agentActive;

  bool get usable => connected && refused.isEmpty;
  bool get running => state == 'ready';

  String get statusLine {
    if (refused.isNotEmpty) return refusalText(refused);
    switch (state) {
      case 'ready':
        return <String>[
          appStrings.running,
          if (cpu > 0 && memoryMb > 0)
            appStrings.sandboxResources(_n(cpu), _n(memoryMb / 1024)),
          if (idleSeconds >= 60)
            appStrings.sandboxDeletedWhenIdle(idleSeconds ~/ 60),
        ].join(' · ');
      case 'starting':
        return appStrings.sandboxStarting;
    }
    return lastError.isEmpty
        ? appStrings.sandboxNotCreated
        : '${appStrings.sandboxFailed}: $lastError';
  }

  /// What to do about a NeoRouter that refuses its sandboxes: they are
  /// switched `off`, the key is `not_allowed` them, or it is too old.
  static String refusalText(String reason) => switch (reason) {
    'off' => appStrings.sandboxOff,
    'not_allowed' => appStrings.sandboxNotAllowed,
    _ => appStrings.sandboxUnsupported,
  };

  static String _n(double v) =>
      v == v.roundToDouble() ? v.toInt().toString() : v.toStringAsFixed(1);
}

/// One row in the computers list: the sandbox, its state and its actions.
class CloudSandboxRow extends StatelessWidget {
  const CloudSandboxRow({
    super.key,
    required this.sandbox,
    required this.busy,
    required this.readyColor,
    required this.pendingColor,
    required this.onStop,
    required this.onManage,
  });

  final CloudSandbox sandbox;
  final bool busy;
  final Color readyColor;
  final Color pendingColor;
  final Future<void> Function() onStop;

  /// Opens the NeoRouter settings the sandbox comes from.
  final VoidCallback onManage;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final muted = theme.colorScheme.onSurfaceVariant;
    final dot = !sandbox.usable
        ? pendingColor
        : switch (sandbox.state) {
            'ready' => readyColor,
            'starting' => pendingColor,
            _ when sandbox.lastError.isNotEmpty => theme.colorScheme.error,
            _ => theme.colorScheme.outline,
          };
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: 4),
      child: Row(
        children: <Widget>[
          Container(
            width: 8,
            height: 8,
            decoration: BoxDecoration(shape: BoxShape.circle, color: dot),
          ),
          const SizedBox(width: 8),
          Icon(Icons.cloud_queue_rounded, size: 18, color: muted),
          const SizedBox(width: 8),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: <Widget>[
                Wrap(
                  spacing: 6,
                  crossAxisAlignment: WrapCrossAlignment.center,
                  children: <Widget>[
                    Text(
                      appStrings.sandboxName,
                      style: theme.textTheme.bodyMedium?.copyWith(
                        fontWeight: FontWeight.w600,
                      ),
                    ),
                    if (sandbox.agentActive)
                      _Badge(
                        label: appStrings.sandboxAgentActive,
                        color: pendingColor,
                      ),
                  ],
                ),
                Text(
                  sandbox.statusLine,
                  maxLines: 3,
                  overflow: TextOverflow.ellipsis,
                  style: theme.textTheme.bodySmall?.copyWith(color: muted),
                ),
              ],
            ),
          ),
          if (sandbox.running)
            TextButton(
              onPressed: busy ? null : () => _confirmStop(context),
              child: Text(appStrings.stop),
            ),
          IconButton(
            icon: const Icon(Icons.tune_rounded, size: 17),
            tooltip: 'NeoRouter',
            visualDensity: VisualDensity.compact,
            onPressed: onManage,
          ),
        ],
      ),
    );
  }

  /// Stopping deletes the files too, so it is asked first.
  Future<void> _confirmStop(BuildContext context) async {
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (ctx) => AlertDialog(
        title: Text(appStrings.sandboxStopTitle),
        content: Text(appStrings.sandboxStopBody),
        actions: <Widget>[
          TextButton(
            onPressed: () => Navigator.of(ctx).pop(false),
            child: Text(appStrings.cancel),
          ),
          FilledButton(
            onPressed: () => Navigator.of(ctx).pop(true),
            child: Text(appStrings.stop),
          ),
        ],
      ),
    );
    if (confirmed == true) await onStop();
  }
}

class _Badge extends StatelessWidget {
  const _Badge({required this.label, required this.color});

  final String label;
  final Color color;

  @override
  Widget build(BuildContext context) {
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 6, vertical: 1),
      decoration: BoxDecoration(
        color: color.withValues(alpha: 0.16),
        borderRadius: BorderRadius.circular(999),
      ),
      child: Text(
        label,
        style: TextStyle(
          color: color,
          fontSize: 10.5,
          fontWeight: FontWeight.w600,
        ),
      ),
    );
  }
}
