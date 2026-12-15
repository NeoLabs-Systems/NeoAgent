import 'dart:js_interop';

import 'package:neoagent_flutter/src/l10n/app_language.dart';
import 'package:web/web.dart' as web;

final Map<String, web.Notification> _incomingCallNotifications =
    <String, web.Notification>{};

void showPlatformIncomingCallBrowserAlert(String callId, String agentName) {
  if (web.Notification.permission != 'granted') return;
  cancelPlatformIncomingCallBrowserAlert(callId);
  final notification = web.Notification(
    appStrings.incomingNeoagentCall,
    web.NotificationOptions(
      body: appStrings.arg1WantsToTalkWithYou(agentName),
      icon: '/icons/Icon-192.png',
      tag: 'agent-call-$callId',
    ),
  );
  notification.onclick = ((web.Event _) {
    notification.close();
  }).toJS;
  _incomingCallNotifications[callId] = notification;
}

void cancelPlatformIncomingCallBrowserAlert(String callId) {
  _incomingCallNotifications.remove(callId)?.close();
}
