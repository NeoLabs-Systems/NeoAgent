import 'dart:async';

import 'package:flutter/foundation.dart';
import 'package:flutter/gestures.dart';
import 'package:material_ui/material_ui.dart';
import 'package:url_launcher/url_launcher.dart';
import 'package:webview_flutter/webview_flutter.dart';

import 'canvas_message.dart';

/// Android, iOS and macOS have a web view; elsewhere a canvas opens in the
/// browser.
bool get canvasPageSupported => WebViewPlatform.instance != null;

/// The page of a canvas, in the web view of the system.
class CanvasPage extends StatefulWidget {
  const CanvasPage({
    super.key,
    required this.address,
    required this.onMessage,
    required this.onLoaded,
    required this.onFailed,
    this.interactive = true,
  });

  final Uri address;
  final ValueChanged<CanvasMessage> onMessage;
  final VoidCallback onLoaded;
  final VoidCallback onFailed;

  /// Only a browser has to be told that something lies over the page.
  final bool interactive;

  @override
  State<CanvasPage> createState() => _CanvasPageState();
}

class _CanvasPageState extends State<CanvasPage> {
  late final WebViewController _web;

  @override
  void initState() {
    super.initState();
    _web = WebViewController()
      ..setJavaScriptMode(JavaScriptMode.unrestricted)
      ..addJavaScriptChannel(
        'CanvasHost',
        onMessageReceived: (received) {
          final message = CanvasMessage.parse(received.message);
          if (message != null && mounted) widget.onMessage(message);
        },
      )
      ..setNavigationDelegate(
        NavigationDelegate(
          onNavigationRequest: _onNavigation,
          onPageFinished: (_) {
            if (mounted) widget.onLoaded();
          },
          onWebResourceError: (error) {
            if (mounted && error.isForMainFrame == true) widget.onFailed();
          },
        ),
      )
      ..loadRequest(widget.address);
  }

  @override
  void didUpdateWidget(CanvasPage oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.address != widget.address) {
      unawaited(_web.loadRequest(widget.address));
    }
  }

  /// Keeps the web view on the page; a link out of it opens in the browser.
  NavigationDecision _onNavigation(NavigationRequest request) {
    if (!request.isMainFrame) return NavigationDecision.navigate;
    final to = Uri.tryParse(request.url);
    if (to == null || !(to.isScheme('https') || to.isScheme('http'))) {
      return NavigationDecision.prevent;
    }
    if (to.origin == widget.address.origin && to.path == widget.address.path) {
      return NavigationDecision.navigate;
    }
    unawaited(launchUrl(to, mode: LaunchMode.externalApplication));
    return NavigationDecision.prevent;
  }

  @override
  Widget build(BuildContext context) => WebViewWidget(
    controller: _web,
    // Turning a part or moving a sheet is for the page alone.
    gestureRecognizers: <Factory<OneSequenceGestureRecognizer>>{
      Factory<OneSequenceGestureRecognizer>(EagerGestureRecognizer.new),
    },
  );
}

/// Something of the app that lies over a canvas; see the browser's version.
class OverCanvas extends StatelessWidget {
  const OverCanvas({super.key, required this.child});

  final Widget child;

  @override
  Widget build(BuildContext context) => child;
}
