part of 'main.dart';

/// This phone's calendar and contacts sharing: which kinds it shares, with
/// which agent, and when it last synced. The native side does the syncing,
/// in the background too; this turns it on, off, and nudges it.
class PhoneSync extends ChangeNotifier {
  PhoneSync(this._controller);

  static const List<String> kinds = <String>['calendar', 'contacts'];
  static const String _deviceIdKey = 'phone_sync_device_id';
  static const String _promptedKey = 'phone_sync_prompted';

  final NeoAgentController _controller;
  final DeviceSyncBridge _bridge = DeviceSyncBridge();

  DeviceSyncStatus status = const DeviceSyncStatus();
  List<String> grantedKinds = const <String>[];
  bool busy = false;

  /// The native status has been read at least once.
  bool loaded = false;

  static bool get supported =>
      !kIsWeb &&
      (defaultTargetPlatform == TargetPlatform.android ||
          defaultTargetPlatform == TargetPlatform.iOS);

  SharedPreferences? get _prefs => _controller._prefs;

  int _revision = 0;
  _PhoneSession? _nativeSession;
  String? _nativeAgent;
  _PhoneSession? _resuming;

  _PhoneSession? get _session {
    if (!_controller.isAuthenticated) return null;
    final backend = _controller.backendUrl;
    final owner = phoneSharingKey(backend, _controller.user?['id']);
    final cookie = _controller.sessionCookie?.trim() ?? '';
    if (owner == null || cookie.isEmpty) return null;
    return (
      owner: owner,
      cycle: _controller._authCycle,
      backend: backend,
      cookie: cookie,
    );
  }

  PhoneSharingPreferences? _stored(_PhoneSession session) =>
      PhoneSharingPreferences.decode(_prefs?.getString(session.owner));

  bool _current(_PhoneSession session, int revision) =>
      _revision == revision && _session == session;

  bool get isSharingWithCurrentAgent =>
      _nativeSession != null &&
      _nativeSession == _session &&
      status.enabled &&
      _nativeAgent == (_controller.selectedAgentId ?? '');

  bool get alarmsEnabled =>
      _nativeSession != null &&
      _nativeSession == _session &&
      status.enabled &&
      status.kinds.contains('alarms');

  /// Asked once per install, after sign-in, while nothing is shared yet.
  bool get shouldOfferSetup =>
      supported &&
      loaded &&
      _controller.isAuthenticated &&
      !_controller.showOnboarding &&
      (!status.enabled || !status.kinds.any(kinds.contains)) &&
      _prefs?.getBool(_promptedKey) != true;

  Future<void> markOffered() async {
    await _prefs?.setBool(_promptedKey, true);
    notifyListeners();
  }

  Future<void> refresh() async {
    if (!supported) return;
    final session = _session;
    if (session == null) return;
    final revision = _revision;
    final next = await _bridge.status();
    final granted = await _bridge.grantedKinds();
    if (!_current(session, revision)) return;
    status = _nativeSession == session ? next : const DeviceSyncStatus();
    grantedKinds = granted;
    loaded = true;
    notifyListeners();
  }

  Future<String> _deviceId() async {
    final stored = _prefs?.getString(_deviceIdKey) ?? '';
    if (stored.isNotEmpty) return stored;
    final random = math.Random.secure();
    final id = List<String>.generate(
      32,
      (_) => random.nextInt(16).toRadixString(16),
    ).join();
    await _prefs?.setString(_deviceIdKey, id);
    return id;
  }

  Future<void> _activate(
    _PhoneSession session,
    int revision,
    PhoneSharingPreferences sharing,
    String deviceId,
  ) async {
    if (!_current(session, revision)) return;
    await _bridge.configure(
      enabled: true,
      backendUrl: session.backend,
      sessionCookie: session.cookie,
      agentId: sharing.agentId,
      deviceId: deviceId,
      kinds: sharing.kinds,
    );
    if (!_current(session, revision)) return;
    _nativeSession = session;
    _nativeAgent = sharing.agentId;
    final next = await _bridge.syncNow();
    if (_current(session, revision)) status = next;
  }

  Future<void> _deactivate() {
    _nativeSession = null;
    _nativeAgent = null;
    status = const DeviceSyncStatus();
    return _bridge.configure(enabled: false);
  }

  Future<bool> _register(
    _PhoneSession session,
    int revision,
    PhoneSharingPreferences sharing,
    String deviceId,
  ) async {
    final name = await _bridge.deviceName();
    if (!_current(session, revision)) return false;
    await _controller._backendClient.registerDeviceSync(
      session.backend,
      deviceId: deviceId,
      deviceName: name,
      platform: defaultTargetPlatform == TargetPlatform.iOS ? 'ios' : 'android',
      kinds: sharing.kinds,
      agentId: sharing.agentId,
    );
    return _current(session, revision);
  }

  Future<T> _edit<T>(
    T inactive,
    Future<T> Function(_PhoneSession, int) work,
  ) async {
    final session = _session;
    if (session == null || busy) return inactive;
    final revision = ++_revision;
    busy = true;
    notifyListeners();
    try {
      return await work(session, revision);
    } finally {
      if (_revision == revision) {
        busy = false;
        notifyListeners();
        if (_session == session) await refresh();
      }
    }
  }

  Future<List<String>> enable(List<String> wanted, {String? agentOverride}) =>
      _edit(<String>[], (session, revision) async {
        final agentId = agentOverride ?? _controller.selectedAgentId ?? '';
        final granted = (await _bridge.requestPermissions(wanted))
            .where(wanted.contains)
            .where(PhoneSharingPreferences.supportedKinds.contains)
            .toSet()
            .toList();
        if (!_current(session, revision) || granted.isEmpty) return <String>[];
        if (defaultTargetPlatform == TargetPlatform.android &&
            !granted.contains('alarms')) {
          granted.add('alarms');
        }
        final sharing = PhoneSharingPreferences(agentId, granted);
        final deviceId = await _deviceId();
        if (!_current(session, revision)) return <String>[];
        final previous = _stored(session);
        if (previous != null && previous.agentId != agentId) {
          await _forget(session, revision, deviceId, previous.agentId);
        }
        if (!_current(session, revision) ||
            !await _register(session, revision, sharing, deviceId)) {
          return <String>[];
        }
        await _prefs?.setString(session.owner, sharing.encode());
        if (!_current(session, revision)) return <String>[];
        await _prefs?.setBool(_promptedKey, true);
        if (!_current(session, revision)) return <String>[];
        await _activate(session, revision, sharing, deviceId);
        if (!_current(session, revision)) return <String>[];
        await _controller.refreshSkills();
        return granted;
      });

  Future<List<String>> sharePhoneData(List<String> wanted) {
    final selected = <String>[...wanted];
    if (isSharingWithCurrentAgent && alarmsEnabled) selected.add('alarms');
    return enable(selected);
  }

  Future<void> stopPhoneDataSharing() async {
    if (alarmsEnabled && isSharingWithCurrentAgent) {
      await enable(<String>['alarms'], agentOverride: _nativeAgent);
    } else {
      await disable();
    }
  }

  Future<void> disable() => _edit<void>(null, (session, revision) async {
    final deviceId = await _deviceId();
    if (!_current(session, revision)) return;
    final agent = _stored(session)?.agentId ?? _nativeAgent;
    if (agent != null) {
      await _forget(session, revision, deviceId, agent);
    } else {
      await _deactivate();
    }
    if (!_current(session, revision)) return;
    await _prefs?.remove(session.owner);
    if (_current(session, revision)) await _controller.refreshSkills();
  });

  Future<void> _forget(
    _PhoneSession session,
    int revision,
    String deviceId,
    String agent,
  ) async {
    await _deactivate();
    if (!_current(session, revision)) return;
    try {
      await _controller._backendClient.unregisterDeviceSync(
        session.backend,
        deviceId: deviceId,
        agentId: agent,
      );
    } catch (_) {
      // The server may already have forgotten this phone.
    }
  }

  Future<void> syncNow() => _edit<void>(null, (session, revision) async {
    if (_nativeSession != session) return;
    final next = await _bridge.syncNow();
    if (!_current(session, revision)) return;
    status = next;
    if (!status.enabled) await _controller.refreshSkills();
  });

  Future<void> openSettings() => _bridge.openSettings();

  /// Only restore personal data sharing from this verified owner's opt-in.
  /// Android's existing alarm-only capability does not grant access to any
  /// calendar or contacts. Unknown legacy preferences are never promoted.
  Future<void> resume() async {
    if (!supported || busy) return;
    final session = _session;
    if (session == null) {
      await pause();
      return;
    }
    if (_resuming == session) return;
    _resuming = session;
    final revision = _revision;
    try {
      if (_nativeSession != session) await _deactivate();
      if (!_current(session, revision)) return;
      final saved = _stored(session);
      var sharing = saved;
      final deviceId = await _deviceId();
      if (!_current(session, revision)) return;
      if (defaultTargetPlatform == TargetPlatform.android) {
        final alarmSharing = PhoneSharingPreferences(
          saved?.agentId ?? _controller.selectedAgentId ?? '',
          {...?saved?.kinds, 'alarms'}.toList(),
        );
        try {
          if (!await _register(session, revision, alarmSharing, deviceId)) {
            return;
          }
          sharing = alarmSharing;
        } catch (_) {
          // Keep only a previously verified opt-in if registration is offline.
        }
      }
      if (!_current(session, revision)) return;
      if (sharing != null && sharing.kinds.isNotEmpty) {
        await _activate(session, revision, sharing, deviceId);
        if (!_current(session, revision)) return;
        if (defaultTargetPlatform == TargetPlatform.android) {
          await _controller.refreshSkills();
        }
      }
      if (_current(session, revision)) await refresh();
    } finally {
      if (_resuming == session) _resuming = null;
    }
  }

  Future<void> pause() async {
    if (!supported) return;
    ++_revision;
    _resuming = null;
    busy = false;
    loaded = false;
    grantedKinds = const [];
    final stopped = _deactivate();
    notifyListeners();
    await stopped;
  }

  void handleWake(dynamic data) {
    final deviceId = data is Map ? data['deviceId']?.toString() : null;
    if (_nativeSession == null ||
        _nativeSession != _session ||
        deviceId == null ||
        deviceId != _prefs?.getString(_deviceIdKey)) {
      return;
    }
    unawaited(syncNow());
  }
}

typedef _PhoneSession = ({
  String owner,
  int cycle,
  String backend,
  String cookie,
});
