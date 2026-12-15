import 'package:web/web.dart' as web;

Uri? launchLocation() => Uri.base;

void resetLaunchLocation() {
  web.window.history.replaceState(null, '', '${Uri.base.origin}/app/');
}
