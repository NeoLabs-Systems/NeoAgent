import 'package:flutter/widgets.dart';
import 'package:webview_flutter_platform_interface/webview_flutter_platform_interface.dart';

/// The system's web view, as far as a canvas uses one.
class CanvasWebViews extends WebViewPlatform {
  /// The web views in the order the app made them.
  final List<CanvasWebView> made = <CanvasWebView>[];

  CanvasWebView get last => made.last;

  @override
  PlatformWebViewController createPlatformWebViewController(
    PlatformWebViewControllerCreationParams params,
  ) {
    final view = CanvasWebView(params);
    made.add(view);
    return view;
  }

  @override
  PlatformNavigationDelegate createPlatformNavigationDelegate(
    PlatformNavigationDelegateCreationParams params,
  ) => _Navigation(params);

  @override
  PlatformWebViewWidget createPlatformWebViewWidget(
    PlatformWebViewWidgetCreationParams params,
  ) => _Widget(params);
}

class CanvasWebView extends PlatformWebViewController {
  CanvasWebView(super.params) : super.implementation();

  final List<Uri> addresses = <Uri>[];
  late JavaScriptChannelParams _channel;
  late _Navigation _navigation;

  /// What the page tells the app.
  void say(String message) =>
      _channel.onMessageReceived(JavaScriptMessage(message: message));

  void finishLoading() => _navigation.finished?.call('${addresses.last}');

  Future<NavigationDecision> follow(String url, {bool isMainFrame = true}) =>
      Future<NavigationDecision>.value(
        _navigation.request!(
          NavigationRequest(url: url, isMainFrame: isMainFrame),
        ),
      );

  @override
  Future<void> loadRequest(LoadRequestParams params) async =>
      addresses.add(params.uri);

  @override
  Future<void> setJavaScriptMode(JavaScriptMode javaScriptMode) async {}

  @override
  Future<void> addJavaScriptChannel(JavaScriptChannelParams params) async =>
      _channel = params;

  @override
  Future<void> setPlatformNavigationDelegate(
    PlatformNavigationDelegate handler,
  ) async => _navigation = handler as _Navigation;
}

class _Navigation extends PlatformNavigationDelegate {
  _Navigation(super.params) : super.implementation();

  NavigationRequestCallback? request;
  PageEventCallback? finished;

  @override
  Future<void> setOnNavigationRequest(
    NavigationRequestCallback callback,
  ) async => request = callback;

  @override
  Future<void> setOnPageFinished(PageEventCallback callback) async =>
      finished = callback;

  @override
  Future<void> setOnWebResourceError(WebResourceErrorCallback callback) async {}
}

class _Widget extends PlatformWebViewWidget {
  _Widget(super.params) : super.implementation();

  @override
  Widget build(BuildContext context) => const SizedBox.expand();
}
