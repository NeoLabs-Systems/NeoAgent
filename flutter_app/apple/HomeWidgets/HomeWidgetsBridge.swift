#if canImport(FlutterMacOS)
import FlutterMacOS
#else
import Flutter
#endif
import WidgetKit

/// Connects the app (`home_widget_bridge.dart`) with its widgets.
enum HomeWidgetsBridge {
  static func register(with messenger: FlutterBinaryMessenger) {
    FlutterMethodChannel(name: "neoagent/home_widgets", binaryMessenger: messenger)
      .setMethodCallHandler { call, result in
        guard call.method == "publish", let args = call.arguments as? [String: Any] else {
          result(FlutterMethodNotImplemented)
          return
        }
        HomeWidgetStore.write(
          HomeWidgetStatus(
            mood: args["mood"] as? String ?? "",
            live: args["live"] as? Bool == true,
            session: HomeWidgetSession(
              backendUrl: args["backendUrl"] as? String ?? "",
              cookie: args["sessionCookie"] as? String ?? "",
              agentId: args["agentId"] as? String ?? ""
            )
          )
        )
        WidgetCenter.shared.reloadAllTimelines()
        result(nil)
      }
  }
}
