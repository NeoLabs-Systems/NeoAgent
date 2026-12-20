import 'dart:async';

import 'package:material_ui/material_ui.dart';
import 'package:flutter/services.dart';
import 'package:neolabs_flutter/neolabs_flutter.dart' show NeoQrPolling;

import '../../src/l10n/app_language.dart';

/// Adds another machine as a command-line computer: shows the one-line
/// `neoagent connect` command with a fresh code and waits until the machine
/// has used it.
class AddComputerSheet extends StatefulWidget {
  const AddComputerSheet({
    super.key,
    required this.start,
    required this.status,
    required this.onConnected,
  });

  /// Starts pairing: `{code, expiresAt, command, installCommand}`.
  final Future<Map<String, dynamic>> Function() start;

  /// The code's state: `{status: pending|used|expired, device: {name}}`.
  final Future<Map<String, dynamic>> Function(String code) status;

  final VoidCallback onConnected;

  static Future<void> show(
    BuildContext context, {
    required Future<Map<String, dynamic>> Function() start,
    required Future<Map<String, dynamic>> Function(String code) status,
    required VoidCallback onConnected,
  }) {
    return showModalBottomSheet<void>(
      context: context,
      isScrollControlled: true,
      showDragHandle: true,
      builder: (_) => AddComputerSheet(
        start: start,
        status: status,
        onConnected: onConnected,
      ),
    );
  }

  @override
  State<AddComputerSheet> createState() => _AddComputerSheetState();
}

enum _Phase { loading, waiting, connected, expired, failed }

enum _Machine { fresh, installed }

class _AddComputerSheetState extends State<AddComputerSheet> {
  _Phase _phase = _Phase.loading;
  _Machine _machine = _Machine.fresh;
  String _code = '';
  String _command = '';
  String _installCommand = '';
  String _deviceName = '';
  String _error = '';
  DateTime? _expiresAt;
  bool _copied = false;
  int _challengeRevision = 0;
  Timer? _tick;
  late final NeoQrPolling _polling = NeoQrPolling(
    poll: _poll,
    serverHoldsPolls: () => false,
    canPoll: () => mounted && _phase == _Phase.waiting,
    interval: const Duration(seconds: 2),
  );

  @override
  void initState() {
    super.initState();
    _begin();
  }

  @override
  void dispose() {
    _polling.dispose();
    _tick?.cancel();
    super.dispose();
  }

  Future<void> _begin() async {
    final revision = ++_challengeRevision;
    setState(() {
      _phase = _Phase.loading;
      _copied = false;
    });
    try {
      final started = await widget.start();
      if (!mounted || revision != _challengeRevision) return;
      setState(() {
        _code = started['code']?.toString() ?? '';
        _command = started['command']?.toString() ?? '';
        _installCommand = started['installCommand']?.toString() ?? _command;
        _expiresAt = _parseServerTime(started['expiresAt']?.toString());
        _phase = _Phase.waiting;
      });
      _tick?.cancel();
      _tick = Timer.periodic(const Duration(seconds: 1), (_) {
        if (!mounted) return;
        final left = _remaining;
        if (left != null && left <= Duration.zero) {
          _finish(_Phase.expired);
        } else {
          setState(() {});
        }
      });
      _polling.start(fresh: true);
    } catch (error) {
      if (!mounted || revision != _challengeRevision) return;
      setState(() {
        _error = error.toString();
        _phase = _Phase.failed;
      });
    }
  }

  Future<bool?> _poll() async {
    final code = _code;
    if (code.isEmpty) return null;
    final revision = _challengeRevision;
    bool isCurrent() =>
        mounted && revision == _challengeRevision && _phase == _Phase.waiting;
    try {
      final st = await widget.status(code);
      if (!isCurrent()) return null;
      switch (st['status']?.toString()) {
        case 'used':
          final device = st['device'];
          _deviceName = device is Map ? device['name']?.toString() ?? '' : '';
          _finish(_Phase.connected);
          widget.onConnected();
        case 'expired':
          _finish(_Phase.expired);
      }
      return true;
    } catch (_) {
      return isCurrent() ? false : null;
    }
  }

  void _finish(_Phase phase) {
    _tick?.cancel();
    _polling.pause();
    setState(() => _phase = phase);
  }

  Duration? get _remaining => _expiresAt?.difference(DateTime.now().toUtc());

  /// The server sends SQLite UTC times without a zone.
  static DateTime? _parseServerTime(String? raw) {
    if (raw == null || raw.isEmpty) return null;
    final iso = raw.contains('T') ? raw : raw.replaceFirst(' ', 'T');
    final zoned = RegExp(r'(Z|[+-]\d\d:?\d\d)$').hasMatch(iso) ? iso : '${iso}Z';
    return DateTime.tryParse(zoned)?.toUtc();
  }

  String get _shownCommand =>
      _machine == _Machine.fresh ? _installCommand : _command;

  Future<void> _copy() async {
    await Clipboard.setData(ClipboardData(text: _shownCommand));
    if (!mounted) return;
    setState(() => _copied = true);
  }

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    return SafeArea(
      child: Padding(
        padding: EdgeInsets.fromLTRB(
          20,
          0,
          20,
          20 + MediaQuery.viewInsetsOf(context).bottom,
        ),
        child: AnimatedSize(
          duration: const Duration(milliseconds: 180),
          alignment: Alignment.topCenter,
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: <Widget>[
              Text(
                appStrings.addComputerTitle,
                style: theme.textTheme.titleLarge,
              ),
              const SizedBox(height: 6),
              Text(
                appStrings.addComputerIntro,
                style: theme.textTheme.bodyMedium?.copyWith(
                  color: theme.colorScheme.onSurfaceVariant,
                ),
              ),
              const SizedBox(height: 16),
              ..._body(theme),
            ],
          ),
        ),
      ),
    );
  }

  List<Widget> _body(ThemeData theme) {
    switch (_phase) {
      case _Phase.loading:
        return const <Widget>[
          Center(
            child: Padding(
              padding: EdgeInsets.all(24),
              child: CircularProgressIndicator(),
            ),
          ),
        ];
      case _Phase.failed:
        return <Widget>[
          Text(
            appStrings.addComputerCodeFailed(_error),
            style: TextStyle(color: theme.colorScheme.error),
          ),
          const SizedBox(height: 12),
          Align(
            alignment: Alignment.centerLeft,
            child: FilledButton.tonal(
              onPressed: _begin,
              child: Text(appStrings.tryAgain),
            ),
          ),
        ];
      case _Phase.expired:
        return <Widget>[
          Text(
            appStrings.addComputerCodeExpired,
            style: theme.textTheme.bodyMedium,
          ),
          const SizedBox(height: 12),
          Align(
            alignment: Alignment.centerLeft,
            child: FilledButton(
              onPressed: _begin,
              child: Text(appStrings.pairNewCode),
            ),
          ),
        ];
      case _Phase.connected:
        final name = _deviceName.isEmpty
            ? appStrings.addComputerFallbackName
            : _deviceName;
        return <Widget>[
          Row(
            children: <Widget>[
              Icon(Icons.check_circle_rounded, color: theme.colorScheme.primary),
              const SizedBox(width: 10),
              Expanded(
                child: Text(
                  appStrings.mcpAppConnected(name),
                  style: theme.textTheme.titleMedium,
                ),
              ),
            ],
          ),
          const SizedBox(height: 6),
          Text(
            appStrings.addComputerConnectedHint,
            style: theme.textTheme.bodySmall?.copyWith(
              color: theme.colorScheme.onSurfaceVariant,
            ),
          ),
          const SizedBox(height: 16),
          Align(
            alignment: Alignment.centerRight,
            child: FilledButton(
              onPressed: () => Navigator.of(context).maybePop(),
              child: Text(appStrings.done),
            ),
          ),
        ];
      case _Phase.waiting:
        return _waiting(theme);
    }
  }

  List<Widget> _waiting(ThemeData theme) {
    final left = _remaining;
    final countdown = left == null || left.isNegative
        ? ''
        : ' · ${appStrings.addComputerExpiresIn('${left.inMinutes}:${(left.inSeconds % 60).toString().padLeft(2, '0')}')}';
    return <Widget>[
      SegmentedButton<_Machine>(
        segments: <ButtonSegment<_Machine>>[
          ButtonSegment(
            value: _Machine.fresh,
            label: Text(appStrings.addComputerNewMachine),
            icon: const Icon(Icons.download_rounded),
          ),
          ButtonSegment(
            value: _Machine.installed,
            label: Text(appStrings.addComputerHasNeoagent),
            icon: const Icon(Icons.terminal_rounded),
          ),
        ],
        selected: <_Machine>{_machine},
        showSelectedIcon: false,
        onSelectionChanged: (s) => setState(() {
          _machine = s.first;
          _copied = false;
        }),
      ),
      const SizedBox(height: 12),
      Text(
        _machine == _Machine.fresh
            ? appStrings.addComputerRunInstall
            : appStrings.addComputerRun,
        style: theme.textTheme.bodySmall?.copyWith(
          color: theme.colorScheme.onSurfaceVariant,
        ),
      ),
      const SizedBox(height: 6),
      Container(
        padding: const EdgeInsets.fromLTRB(12, 10, 4, 10),
        decoration: BoxDecoration(
          color: theme.colorScheme.surfaceContainerHighest,
          borderRadius: BorderRadius.circular(10),
        ),
        child: Row(
          children: <Widget>[
            Expanded(
              child: SelectableText(
                _shownCommand,
                key: const ValueKey('add-computer-command'),
                style: theme.textTheme.bodySmall?.copyWith(
                  fontFamily: 'monospace',
                  height: 1.4,
                ),
              ),
            ),
            IconButton(
              tooltip: _copied
                  ? appStrings.sharedMessagingCopied
                  : appStrings.copy,
              icon: Icon(
                _copied ? Icons.check_rounded : Icons.copy_rounded,
                size: 18,
              ),
              onPressed: _copy,
            ),
          ],
        ),
      ),
      const SizedBox(height: 14),
      Row(
        children: <Widget>[
          const SizedBox(
            width: 14,
            height: 14,
            child: CircularProgressIndicator(strokeWidth: 2),
          ),
          const SizedBox(width: 10),
          Expanded(
            child: Text(
              '${appStrings.addComputerWaiting}$countdown',
              style: theme.textTheme.bodySmall?.copyWith(
                color: theme.colorScheme.onSurfaceVariant,
              ),
            ),
          ),
        ],
      ),
    ];
  }
}
