import 'dart:async';
import 'dart:convert';
import 'dart:io';

/// How a command line runs on this device: the shell and its arguments.
typedef ShellInvocation = ({String shell, List<String> args});

/// Background processes the agent started on this device (dev servers,
/// watchers, long builds), answered with the same requests and records as the
/// server's own computers: `{action: start|list|read|input|kill}`.
class DesktopBackgroundProcesses {
  DesktopBackgroundProcesses({
    required this.invocation,
    required this.workingDirectory,
    this.startWait = const Duration(milliseconds: 1500),
  });

  /// Turns a command line into the shell call that runs it.
  final ShellInvocation Function(String command) invocation;

  /// Resolves a requested working directory.
  final Future<String?> Function(String? cwd) workingDirectory;

  /// How long a start or an input waits for a first reply.
  final Duration startWait;

  static const int maxRunning = 8;
  static const int maxKept = 24;
  static const int outputKeep = 256 * 1024;
  static const int readLimit = 16 * 1024;

  final Map<String, _Background> _byId = <String, _Background>{};
  int _next = 0;

  /// Starts between the check against [maxRunning] and their process
  /// joining [_byId].
  int _starting = 0;

  Future<Map<String, Object?>> handle(Map<String, Object?> request) async {
    final action = request['action']?.toString() ?? '';
    if (action == 'start') {
      return _start(
        request['command']?.toString().trim() ?? '',
        request['cwd']?.toString(),
        request['env'],
        // A program reading another's output line by line needs every
        // line whole.
        readLimit: request['fullReads'] == true ? outputKeep : readLimit,
      );
    }
    if (action == 'list') {
      final all = _byId.values.toList()
        ..sort((a, b) => a.started.compareTo(b.started));
      return <String, Object?>{
        'processes': [for (final p in all) p.summary()],
      };
    }
    final process = _byId[request['id']?.toString().trim() ?? ''];
    if (process == null) {
      return const <String, Object?>{
        'error':
            'No background process has that id. List the processes to see which are known.',
      };
    }
    switch (action) {
      case 'read':
        final wait = request['wait_ms'];
        if (wait is num && wait > 0) {
          await process.awaitOutput(
            Duration(milliseconds: wait.toInt().clamp(0, 20000)),
          );
        }
        return process.read();
      case 'input':
        return _input(process, request['input']?.toString() ?? '');
      case 'kill':
        // An ended process's pid may belong to another process by now.
        if (process.running) {
          process.stopping = true;
          await _killTree(process.process.pid);
          await process.finished.future.timeout(
            const Duration(seconds: 6),
            onTimeout: () {},
          );
        }
        return process.read();
    }
    return <String, Object?>{'error': 'unknown process action "$action"'};
  }

  /// Stops every process; the companion is shutting down.
  Future<void> stopAll() async {
    for (final p in _byId.values.where((p) => p.running)) {
      p.stopping = true;
      await _killTree(p.process.pid);
    }
  }

  Future<Map<String, Object?>> _start(
    String command,
    String? cwd,
    Object? env, {
    required int readLimit,
  }) async {
    if (command.isEmpty) {
      return const <String, Object?>{'error': 'command is required'};
    }
    final running = _starting + _byId.values.where((p) => p.running).length;
    if (running >= maxRunning) {
      return <String, Object?>{
        'error':
            '$running background processes are already running; stop one first',
      };
    }
    _starting++;
    final _Background entry;
    try {
      final call = invocation(command);
      final dir = await workingDirectory(cwd);
      final process = await Process.start(
        call.shell,
        call.args,
        workingDirectory: dir,
        environment: env is Map
            ? env.map((k, v) => MapEntry(k.toString(), v.toString()))
            : null,
      );
      final id = 'p${++_next}';
      entry = _Background(id, command, dir ?? '', process, readLimit);
      _byId[id] = entry;
    } finally {
      _starting--;
    }
    _prune();
    await _settle(entry);
    return entry.read();
  }

  Future<Map<String, Object?>> _input(_Background p, String text) async {
    if (!p.running) {
      return const <String, Object?>{'error': 'the process has already ended'};
    }
    try {
      p.process.stdin.write(text.endsWith('\n') ? text : '$text\n');
      await p.process.stdin.flush().timeout(const Duration(seconds: 5));
    } catch (error) {
      return <String, Object?>{
        'error': 'the process does not read input: $error',
      };
    }
    await p.awaitOutput(startWait);
    return p.read();
  }

  Future<void> _settle(_Background p) =>
      p.finished.future.timeout(startWait, onTimeout: () {});

  void _prune() {
    if (_byId.length <= maxKept) return;
    final done = _byId.values.where((p) => !p.running).toList()
      ..sort((a, b) => a.started.compareTo(b.started));
    for (final p in done.take(_byId.length - maxKept)) {
      _byId.remove(p.id);
    }
  }

  /// Ends a process and everything it started: a shell's children outlive
  /// the shell otherwise.
  static Future<void> _killTree(int pid) async {
    if (Platform.isWindows) {
      await Process.run('taskkill', <String>['/T', '/F', '/PID', '$pid']);
      return;
    }
    final tree = await _descendants(pid);
    for (final child in <int>[pid, ...tree]) {
      Process.killPid(child, ProcessSignal.sigterm);
    }
    await Future<void>.delayed(const Duration(seconds: 3));
    for (final child in <int>[pid, ...tree]) {
      Process.killPid(child, ProcessSignal.sigkill);
    }
  }

  static Future<List<int>> _descendants(int root) async {
    final result = await Process.run('ps', <String>['-A', '-o', 'pid=,ppid=']);
    final children = <int, List<int>>{};
    for (final line in LineSplitter.split(result.stdout.toString())) {
      final parts = line.trim().split(RegExp(r'\s+'));
      if (parts.length != 2) continue;
      final pid = int.tryParse(parts[0]);
      final ppid = int.tryParse(parts[1]);
      if (pid == null || ppid == null) continue;
      children.putIfAbsent(ppid, () => <int>[]).add(pid);
    }
    final out = <int>[];
    final queue = <int>[root];
    while (queue.isNotEmpty) {
      for (final child in children[queue.removeLast()] ?? const <int>[]) {
        out.add(child);
        queue.add(child);
      }
    }
    return out;
  }
}

class _Background {
  _Background(this.id, this.command, this.cwd, this.process, this.readLimit) {
    final drained = Future.wait<void>(<Future<void>>[
      process.stdout.listen(_append).asFuture<void>(),
      process.stderr.listen(_append).asFuture<void>(),
    ]).then<void>((_) {}, onError: (Object _) {});
    process.exitCode.then((code) async {
      // The process can end before its last output has been read. A child it
      // left behind keeps the pipes open, so the wait is bounded.
      await drained.timeout(const Duration(seconds: 1), onTimeout: () {});
      exitCode = code;
      ended = DateTime.now();
      finished.complete();
    });
  }

  static final RegExp _ansi = RegExp(r'\x1B\[[0-9;]*[a-zA-Z]');

  final String id;
  final String command;
  final String cwd;
  final Process process;

  /// The most one read returns.
  final int readLimit;
  final DateTime started = DateTime.now();
  final Completer<void> finished = Completer<void>();

  final List<int> _out = <int>[];
  int _total = 0;
  int _seen = 0;
  int? exitCode;
  DateTime? ended;
  bool stopping = false;

  bool get running => !finished.isCompleted;

  /// Completes at the next output, then is replaced.
  Completer<void> _wrote = Completer<void>();

  /// Waits until the process prints something not yet read, ends, or [wait]
  /// is over.
  Future<void> awaitOutput(Duration wait) async {
    if (_total > _seen || !running) return;
    await Future.any(<Future<void>>[
      _wrote.future,
      finished.future,
      Future<void>.delayed(wait),
    ]);
  }

  void _append(List<int> data) {
    _out.addAll(data);
    final over = _out.length - DesktopBackgroundProcesses.outputKeep;
    if (over > 0) _out.removeRange(0, over);
    _total += data.length;
    _wrote.complete();
    _wrote = Completer<void>();
  }

  Map<String, Object?> summary() {
    final end = ended ?? DateTime.now();
    final code = exitCode;
    return <String, Object?>{
      'id': id,
      'command': command,
      'cwd': cwd,
      'pid': process.pid,
      'startedAt': started.toUtc().toIso8601String(),
      'status': running
          ? 'running'
          : stopping
          ? 'stopped'
          : code == 0
          ? 'exited'
          : 'failed',
      if (code != null) 'exitCode': code,
      if (ended != null) 'endedAt': ended!.toUtc().toIso8601String(),
      'runningMs': end.difference(started).inMilliseconds,
    };
  }

  /// The summary and what the process printed since the last read.
  Map<String, Object?> read() {
    final first = _total - _out.length;
    var from = _seen > first ? _seen : first;
    var skipped = from - _seen;
    if (_total - from > readLimit) {
      skipped += _total - from - readLimit;
      from = _total - readLimit;
    }
    final text = utf8
        .decode(_out.sublist(from - first), allowMalformed: true)
        .replaceAll(_ansi, '');
    _seen = _total;
    return <String, Object?>{
      ...summary(),
      'output': text,
      if (skipped > 0) 'skippedBytes': skipped,
    };
  }
}
