import 'dart:async';
import 'dart:convert';

import 'package:material_ui/material_ui.dart';
import 'package:http/http.dart' as http;
import 'package:notification_listener_service/notification_listener_service.dart';
import 'package:notification_listener_service/notification_event.dart';

class NotificationInterceptor {
  NotificationInterceptor({
    Future<bool> Function()? permissionGranted,
    Stream<ServiceNotificationEvent> Function()? events,
  }) : _permissionGranted =
           permissionGranted ?? NotificationListenerService.isPermissionGranted,
       _events =
           events ?? (() => NotificationListenerService.notificationsStream);

  static const Duration _perAppCooldown = Duration(seconds: 60);
  final Future<bool> Function() _permissionGranted;
  final Stream<ServiceNotificationEvent> Function() _events;
  StreamSubscription<ServiceNotificationEvent>? _subscription;
  final Map<String, DateTime> _lastTriggerTimes = {};

  Future<void> start(
    String backendUrl,
    String cookie, {
    required bool Function() active,
  }) async {
    try {
      if (!active() || !await _permissionGranted() || !active()) return;
      _subscription = _events().listen(
        (event) {
          if (!active()) return;
          if (event.packageName == null ||
              event.packageName!.contains('android.system')) {
            return;
          }

          // Skip removed notifications and persistent ongoing ones
          if (event.hasRemoved == true) return;
          if (event.onGoing == true) return;

          // Per-app cooldown to avoid flooding the backend
          final pkg = event.packageName!;
          final now = DateTime.now();
          final last = _lastTriggerTimes[pkg];
          if (last != null && now.difference(last) < _perAppCooldown) return;
          _lastTriggerTimes[pkg] = now;

          unawaited(_sendToBackend(event, backendUrl, cookie));
        },
        onError: (Object _) {
          if (active()) debugPrint('Phone notification stream unavailable.');
        },
      );
    } catch (_) {
      if (active()) debugPrint('Phone notification listener unavailable.');
    }
  }

  void stop() {
    final subscription = _subscription;
    _subscription = null;
    _lastTriggerTimes.clear();
    if (subscription != null) {
      unawaited(
        subscription.cancel().catchError((Object _) {
          debugPrint('Phone notification listener cancellation failed.');
        }),
      );
    }
  }

  Future<void> _sendToBackend(
    ServiceNotificationEvent event,
    String backendUrl,
    String cookie,
  ) async {
    try {
      await http.post(
        Uri.parse('$backendUrl/api/triggers/notification'),
        headers: {'Content-Type': 'application/json', 'Cookie': cookie},
        body: jsonEncode({
          'app_package': event.packageName ?? 'unknown',
          'title': event.title ?? '',
          'body': event.content ?? '',
          'action_taken': 'intercepted',
        }),
      );
    } catch (_) {
      debugPrint('Phone notification trigger unavailable.');
    }
  }
}
