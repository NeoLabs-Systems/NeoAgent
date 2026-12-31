import SwiftUI
import WidgetKit

/// The widgets on the home screen. A new one is another `Widget` in here; the
/// mascot's mood comes with `MascotTimeline`.
@main
struct NeoAgentWidgets: WidgetBundle {
  var body: some Widget {
    CallWidget()
  }
}
