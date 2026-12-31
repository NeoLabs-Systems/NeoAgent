import 'package:flutter/foundation.dart';
import 'package:flutter/services.dart';

import '../diagnostics_logger.dart';
import '../mascot/mascot_mood.dart';

/// The sign-in the widgets ask the server with while the app is closed.
/// [cookie] is empty when signed out.
typedef HomeWidgetSession = ({
  String backendUrl,
  String cookie,
  String agentId,
});

/// What the app tells its widgets on the home screen. How they look is up to
/// each platform's native widgets, which run without the app.
typedef HomeWidgetStatus = ({
  MascotMood mood,

  /// The app follows the agent itself right now, so the widgets need not ask
  /// the server.
  bool live,
  HomeWidgetSession session,
});

class HomeWidgetBridge {
  static const MethodChannel _channel = MethodChannel('neoagent/home_widgets');

  static bool get isSupported =>
      !kIsWeb &&
      (defaultTargetPlatform == TargetPlatform.android ||
          defaultTargetPlatform == TargetPlatform.iOS);

  Future<void> publish(HomeWidgetStatus status) =>
      _invoke('publish', <String, Object?>{
        'mood': status.mood.name,
        'live': status.live,
        'backendUrl': status.session.backendUrl,
        'sessionCookie': status.session.cookie,
        'agentId': status.session.agentId,
      });

  /// Sends the app to the background, back to the home screen the call
  /// widget was tapped on. The app keeps running, so the next call is quick.
  /// iOS gives an app no way to leave the screen by itself.
  Future<void> returnToHomeScreen() async {
    if (kIsWeb || defaultTargetPlatform != TargetPlatform.android) return;
    await _invoke('returnToHomeScreen');
  }

  Future<void> _invoke(String method, [Map<String, Object?>? arguments]) async {
    try {
      await _channel.invokeMethod<void>(method, arguments);
    } catch (error) {
      AppDiagnostics.log('home_widgets', '$method.failed', error: error);
    }
  }
}
