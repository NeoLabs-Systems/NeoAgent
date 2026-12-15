import 'package:material_ui/material_ui.dart';

import 'package:neoagent_flutter/src/l10n/app_language.dart';

/// The user's Daytona sandbox as the devices snapshot reports it.
class DaytonaSandbox {
  const DaytonaSandbox({
    this.available = false,
    this.connected = false,
    this.keyHint = '',
    this.region = '',
    this.apiUrl = '',
    this.snapshot = '',
    this.state = 'stopped',
    this.created = false,
    this.lastError = '',
    this.cpu = 0,
    this.memoryGb = 0,
    this.diskGb = 0,
    this.agentActive = false,
  });

  factory DaytonaSandbox.fromJson(Object? raw) {
    if (raw is! Map) return const DaytonaSandbox();
    final status = raw['status'] is Map ? raw['status'] as Map : const {};
    final sandbox = status['sandbox'] is Map ? status['sandbox'] as Map : null;
    final control = raw['control'];
    double number(Object? v) => v is num ? v.toDouble() : 0;
    return DaytonaSandbox(
      available: raw['available'] == true,
      connected: raw['connected'] == true,
      keyHint: raw['keyHint']?.toString() ?? '',
      region: raw['region']?.toString() ?? '',
      apiUrl: raw['apiUrl']?.toString() ?? '',
      snapshot: raw['snapshot']?.toString() ?? '',
      state: status['state']?.toString() ?? 'stopped',
      created: sandbox != null,
      lastError: status['lastError']?.toString() ?? '',
      cpu: number(sandbox?['cpu']),
      memoryGb: number(sandbox?['memoryGb']),
      diskGb: number(sandbox?['diskGb']),
      agentActive: control is Map && control['ownerType'] == 'agent',
    );
  }

  /// The computer target that points at the sandbox.
  static const String target = 'daytona';

  final bool available;
  final bool connected;
  final String keyHint;
  final String region;
  final String apiUrl;
  final String snapshot;

  /// ready, starting, stopping, stopped or error.
  final String state;

  /// False until the first command makes the sandbox.
  final bool created;
  final String lastError;
  final double cpu;
  final double memoryGb;
  final double diskGb;
  final bool agentActive;

  bool get running => state == 'ready';

  String get statusLine {
    switch (state) {
      case 'ready':
        final parts = <String>[appStrings.running];
        if (cpu > 0) {
          parts.add(
            appStrings.daytonaResources(_n(cpu), _n(memoryGb), _n(diskGb)),
          );
        }
        return parts.join(' · ');
      case 'starting':
        return appStrings.daytonaStarting;
      case 'error':
        return lastError.isEmpty
            ? appStrings.daytonaFailed
            : '${appStrings.daytonaFailed}: $lastError';
    }
    return created ? appStrings.daytonaStopped : appStrings.daytonaNotCreated;
  }

  static String _n(double v) =>
      v == v.roundToDouble() ? v.toInt().toString() : v.toStringAsFixed(1);
}

/// One row in the computers list: the sandbox, its state and its actions.
class DaytonaSandboxRow extends StatelessWidget {
  const DaytonaSandboxRow({
    super.key,
    required this.sandbox,
    required this.busy,
    required this.readyColor,
    required this.pendingColor,
    required this.onStop,
    required this.onEdit,
    required this.onRemove,
  });

  final DaytonaSandbox sandbox;
  final bool busy;
  final Color readyColor;
  final Color pendingColor;
  final VoidCallback onStop;
  final VoidCallback onEdit;
  final Future<void> Function(bool deleteSandbox) onRemove;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final muted = theme.colorScheme.onSurfaceVariant;
    final dot = switch (sandbox.state) {
      'ready' => readyColor,
      'starting' || 'stopping' => pendingColor,
      'error' => theme.colorScheme.error,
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
                      appStrings.daytonaSandbox,
                      style: theme.textTheme.bodyMedium?.copyWith(
                        fontWeight: FontWeight.w600,
                      ),
                    ),
                    if (sandbox.agentActive)
                      _Badge(
                        label: appStrings.daytonaAgentActive,
                        color: pendingColor,
                      ),
                  ],
                ),
                Text(
                  sandbox.statusLine,
                  maxLines: 2,
                  overflow: TextOverflow.ellipsis,
                  style: theme.textTheme.bodySmall?.copyWith(color: muted),
                ),
              ],
            ),
          ),
          if (sandbox.running)
            TextButton(
              onPressed: busy ? null : onStop,
              child: Text(appStrings.stop),
            ),
          IconButton(
            icon: const Icon(Icons.tune_rounded, size: 17),
            tooltip: appStrings.daytonaEdit,
            visualDensity: VisualDensity.compact,
            onPressed: busy ? null : onEdit,
          ),
          IconButton(
            icon: const Icon(Icons.delete_outline, size: 17),
            tooltip: appStrings.remove,
            visualDensity: VisualDensity.compact,
            onPressed: busy ? null : () => _confirmRemove(context),
          ),
        ],
      ),
    );
  }

  Future<void> _confirmRemove(BuildContext context) async {
    var deleteSandbox = false;
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (ctx) => StatefulBuilder(
        builder: (ctx, setState) => AlertDialog(
          title: Text(appStrings.daytonaRemoveTitle),
          content: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.start,
            children: <Widget>[
              Text(appStrings.daytonaRemoveBody),
              if (sandbox.created) ...<Widget>[
                const SizedBox(height: 8),
                CheckboxListTile(
                  value: deleteSandbox,
                  contentPadding: EdgeInsets.zero,
                  controlAffinity: ListTileControlAffinity.leading,
                  title: Text(appStrings.daytonaDeleteSandbox),
                  onChanged: (v) => setState(() => deleteSandbox = v == true),
                ),
              ],
            ],
          ),
          actions: <Widget>[
            TextButton(
              onPressed: () => Navigator.of(ctx).pop(false),
              child: Text(appStrings.cancel),
            ),
            FilledButton(
              onPressed: () => Navigator.of(ctx).pop(true),
              child: Text(appStrings.remove),
            ),
          ],
        ),
      ),
    );
    if (confirmed == true) await onRemove(deleteSandbox);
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

/// Connects (or changes) the user's Daytona account: API key, region and,
/// for a self-hosted Daytona, its API URL and snapshot.
class DaytonaConnectSheet extends StatefulWidget {
  const DaytonaConnectSheet({
    super.key,
    required this.current,
    required this.test,
    required this.connect,
  });

  final DaytonaSandbox current;

  /// Checks the form's connection: `{ok, latencyMs}` or throws.
  final Future<Map<String, dynamic>> Function(Map<String, dynamic>) test;

  /// Saves it; throws with a message when Daytona refuses the key.
  final Future<void> Function(Map<String, dynamic>) connect;

  static Future<void> show(
    BuildContext context, {
    required DaytonaSandbox current,
    required Future<Map<String, dynamic>> Function(Map<String, dynamic>) test,
    required Future<void> Function(Map<String, dynamic>) connect,
  }) {
    return showModalBottomSheet<void>(
      context: context,
      isScrollControlled: true,
      showDragHandle: true,
      builder: (_) =>
          DaytonaConnectSheet(current: current, test: test, connect: connect),
    );
  }

  @override
  State<DaytonaConnectSheet> createState() => _DaytonaConnectSheetState();
}

class _DaytonaConnectSheetState extends State<DaytonaConnectSheet> {
  late final TextEditingController _key = TextEditingController();
  late final TextEditingController _apiUrl = TextEditingController(
    text: widget.current.apiUrl,
  );
  late final TextEditingController _snapshot = TextEditingController(
    text: widget.current.snapshot,
  );
  late String _region = widget.current.region;
  bool _showKey = false;
  bool _working = false;
  String _result = '';
  bool _resultOk = false;

  @override
  void dispose() {
    _key.dispose();
    _apiUrl.dispose();
    _snapshot.dispose();
    super.dispose();
  }

  Map<String, dynamic> get _connection => <String, dynamic>{
    'apiKey': _key.text.trim(),
    'apiUrl': _apiUrl.text.trim(),
    'region': _region,
    'snapshot': _snapshot.text.trim(),
  };

  bool get _ready => _key.text.trim().isNotEmpty && !_working;

  Future<void> _run(Future<void> Function() action) async {
    setState(() {
      _working = true;
      _result = '';
    });
    try {
      await action();
    } catch (error) {
      if (!mounted) return;
      setState(() {
        _result = error.toString().replaceFirst('Exception: ', '');
        _resultOk = false;
      });
    } finally {
      if (mounted) setState(() => _working = false);
    }
  }

  Future<void> _test() => _run(() async {
    final res = await widget.test(_connection);
    if (!mounted) return;
    setState(() {
      _result = appStrings.daytonaKeyWorks(
        (res['latencyMs'] as num?)?.round() ?? 0,
      );
      _resultOk = true;
    });
  });

  Future<void> _connect() => _run(() async {
    await widget.connect(_connection);
    if (mounted) Navigator.of(context).maybePop();
  });

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final muted = theme.colorScheme.onSurfaceVariant;
    final hint = widget.current.keyHint;
    return SafeArea(
      child: Padding(
        padding: EdgeInsets.fromLTRB(
          20,
          0,
          20,
          20 + MediaQuery.viewInsetsOf(context).bottom,
        ),
        child: SingleChildScrollView(
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: <Widget>[
              Text(
                appStrings.daytonaConnectTitle,
                style: theme.textTheme.titleLarge,
              ),
              const SizedBox(height: 6),
              Text(
                appStrings.daytonaConnectDescription,
                style: theme.textTheme.bodyMedium?.copyWith(color: muted),
              ),
              const SizedBox(height: 16),
              TextField(
                controller: _key,
                autofocus: true,
                obscureText: !_showKey,
                autocorrect: false,
                enableSuggestions: false,
                onChanged: (_) => setState(() => _result = ''),
                decoration: InputDecoration(
                  labelText: appStrings.apiKey,
                  helperText: hint.isEmpty
                      ? appStrings.daytonaKeyHelp
                      : appStrings.daytonaKeyReplaces(hint),
                  suffixIcon: IconButton(
                    tooltip: _showKey
                        ? appStrings.settingsHide
                        : appStrings.settingsShow,
                    icon: Icon(
                      _showKey
                          ? Icons.visibility_off_outlined
                          : Icons.visibility_outlined,
                    ),
                    onPressed: () => setState(() => _showKey = !_showKey),
                  ),
                ),
              ),
              const SizedBox(height: 14),
              Text(appStrings.daytonaRegion, style: theme.textTheme.labelLarge),
              const SizedBox(height: 6),
              SegmentedButton<String>(
                segments: <ButtonSegment<String>>[
                  ButtonSegment(value: '', label: Text(appStrings.default2)),
                  const ButtonSegment(value: 'us', label: Text('US')),
                  const ButtonSegment(value: 'eu', label: Text('EU')),
                ],
                selected: <String>{_region},
                showSelectedIcon: false,
                onSelectionChanged: (s) => setState(() => _region = s.first),
              ),
              const SizedBox(height: 4),
              Theme(
                data: theme.copyWith(dividerColor: Colors.transparent),
                child: ExpansionTile(
                  tilePadding: EdgeInsets.zero,
                  childrenPadding: const EdgeInsets.only(bottom: 4),
                  initiallyExpanded:
                      widget.current.apiUrl.isNotEmpty ||
                      widget.current.snapshot.isNotEmpty,
                  title: Text(
                    appStrings.daytonaAdvanced,
                    style: theme.textTheme.labelLarge,
                  ),
                  children: <Widget>[
                    TextField(
                      controller: _apiUrl,
                      keyboardType: TextInputType.url,
                      autocorrect: false,
                      decoration: InputDecoration(
                        labelText: appStrings.daytonaApiUrl,
                        hintText: 'https://app.daytona.io/api',
                        helperText: appStrings.daytonaApiUrlHelp,
                      ),
                    ),
                    const SizedBox(height: 10),
                    TextField(
                      controller: _snapshot,
                      autocorrect: false,
                      decoration: InputDecoration(
                        labelText: appStrings.daytonaSnapshot,
                        helperText: appStrings.daytonaSnapshotHelp,
                      ),
                    ),
                  ],
                ),
              ),
              if (_result.isNotEmpty) ...<Widget>[
                const SizedBox(height: 4),
                Row(
                  children: <Widget>[
                    Icon(
                      _resultOk
                          ? Icons.check_circle_rounded
                          : Icons.error_outline_rounded,
                      size: 18,
                      color: _resultOk
                          ? theme.colorScheme.primary
                          : theme.colorScheme.error,
                    ),
                    const SizedBox(width: 8),
                    Expanded(
                      child: Text(
                        _result,
                        style: theme.textTheme.bodySmall?.copyWith(
                          color: _resultOk ? null : theme.colorScheme.error,
                        ),
                      ),
                    ),
                  ],
                ),
              ],
              const SizedBox(height: 16),
              Row(
                mainAxisAlignment: MainAxisAlignment.end,
                children: <Widget>[
                  if (_working)
                    const Padding(
                      padding: EdgeInsets.only(right: 12),
                      child: SizedBox(
                        width: 16,
                        height: 16,
                        child: CircularProgressIndicator(strokeWidth: 2),
                      ),
                    ),
                  OutlinedButton(
                    onPressed: _ready ? _test : null,
                    child: Text(appStrings.testConnection),
                  ),
                  const SizedBox(width: 8),
                  FilledButton(
                    onPressed: _ready ? _connect : null,
                    child: Text(appStrings.connect),
                  ),
                ],
              ),
            ],
          ),
        ),
      ),
    );
  }
}
