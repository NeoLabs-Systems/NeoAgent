import 'dart:async';

import 'package:flutter/widgets.dart';

import '../mascot/mascot_mood.dart';
import 'home_widget_bridge.dart';

/// Keeps the home-screen widgets on what the in-app mascot shows.
///
/// The app's state changes many times a second while a run streams, so
/// publishing is coalesced and skipped when nothing the widgets use changed.
/// Leaving the foreground publishes at once: the process may be frozen right
/// after, and from then on the widgets follow the server themselves.
class HomeWidgetSync {
  HomeWidgetSync({
    required this._source,
    required this._mood,
    required this._session,
  }) {
    _source.addListener(_onChanged);
    _lifecycle = AppLifecycleListener(onStateChange: _onLifecycleChanged);
    _onChanged();
  }

  static const Duration _coalesce = Duration(milliseconds: 500);

  final Listenable _source;

  /// The mood read straight off live state, and the moment it belongs to.
  final (MascotMood, Object?) Function() _mood;
  final HomeWidgetSession Function() _session;

  final HomeWidgetBridge _bridge = HomeWidgetBridge();
  final MascotMoodStabilizer _stabilizer = MascotMoodStabilizer();
  late final AppLifecycleListener _lifecycle;
  bool _live =
      WidgetsBinding.instance.lifecycleState == AppLifecycleState.resumed;
  Timer? _settleTimer;
  Timer? _publishTimer;
  HomeWidgetStatus? _published;

  void dispose() {
    _source.removeListener(_onChanged);
    _lifecycle.dispose();
    _settleTimer?.cancel();
    _publishTimer?.cancel();
  }

  void _onLifecycleChanged(AppLifecycleState state) {
    final live = state == AppLifecycleState.resumed;
    if (live == _live) return;
    _live = live;
    _publishTimer?.cancel();
    _publish();
  }

  void _onChanged() {
    final (mood, moment) = _mood();
    _settleTimer?.cancel();
    final settleIn = _stabilizer.update(mood, moment: moment);
    if (settleIn != null) {
      _settleTimer = Timer(settleIn, _onChanged);
    }
    _publishTimer ??= Timer(_coalesce, _publish);
  }

  void _publish() {
    _publishTimer = null;
    final status = (mood: _stabilizer.mood, live: _live, session: _session());
    if (status == _published) return;
    _published = status;
    unawaited(_bridge.publish(status));
  }
}
