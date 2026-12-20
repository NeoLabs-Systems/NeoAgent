import 'dart:async';
import 'dart:convert';
import 'dart:js_interop';

import 'package:flutter/foundation.dart';
import 'package:http/http.dart' as http;
import 'package:web/web.dart' as web;

import 'web_app_update_monitor.dart';
import 'web_update_location.dart';

const String _currentWebBuildId = String.fromEnvironment(
  'NEOAGENT_WEB_BUILD_ID',
);

WebAppUpdateMonitor createPlatformWebAppUpdateMonitor() =>
    _WebPlatformAppUpdateMonitor();

class _WebPlatformAppUpdateMonitor extends ChangeNotifier
    implements WebAppUpdateMonitor {
  static const Duration _pollInterval = Duration(minutes: 1);

  Timer? _pollTimer;
  bool _updateAvailable = false;
  bool _isReloading = false;

  @override
  bool get isSupported => _currentWebBuildId.trim().isNotEmpty;

  @override
  bool get updateAvailable => _updateAvailable;

  @override
  bool get isReloading => _isReloading;

  @override
  void start() {
    if (!isSupported || _pollTimer != null) {
      return;
    }
    unawaited(_checkForUpdate());
    _pollTimer = Timer.periodic(
      _pollInterval,
      (_) => unawaited(_checkForUpdate()),
    );
  }

  Future<void> _checkForUpdate() async {
    if (_updateAvailable || _isReloading) {
      return;
    }
    try {
      final buildInfoUri = Uri.base.resolve(
        '/app-build.json?ts=${DateTime.now().microsecondsSinceEpoch}',
      );
      final response = await http.get(
        buildInfoUri,
        headers: const <String, String>{
          'cache-control': 'no-cache, no-store, max-age=0',
          'pragma': 'no-cache',
        },
      );
      if (response.statusCode != 200) {
        return;
      }
      final payload = jsonDecode(response.body);
      if (payload is! Map) {
        return;
      }
      final latestBuildId = payload['buildId']?.toString().trim() ?? '';
      if (latestBuildId.isEmpty || latestBuildId == _currentWebBuildId) {
        return;
      }
      _updateAvailable = true;
      notifyListeners();
    } catch (_) {}
  }

  @override
  Future<void> reloadToLatest() async {
    if (!isSupported || _isReloading) {
      return;
    }
    _isReloading = true;
    notifyListeners();

    try {
      final appBase = Uri.parse(web.document.baseURI);
      final registration = await web.window.navigator.serviceWorker
          .getRegistration(appBase.toString())
          .toDart;
      if (registration != null &&
          ownsLegacyWebWorker(
            appBase: appBase,
            scope: Uri.tryParse(registration.scope),
            scriptUrls: [
              if (registration.active case final worker?) worker.scriptURL,
              if (registration.waiting case final worker?) worker.scriptURL,
              if (registration.installing case final worker?) worker.scriptURL,
            ],
          )) {
        await registration.unregister().toDart;
      }
    } catch (_) {
      // The hashed release can still reload without service-worker support.
    }

    // CacheStorage is origin-wide; even Flutter cache names can be shared.
    // Release entrypoints revalidate and immutable assets are content-hashed.
    final reloadUri = webUpdateReloadLocation(
      Uri.base,
      DateTime.now().microsecondsSinceEpoch.toString(),
    );
    web.window.location.replace(reloadUri.toString());
  }

  @override
  void dispose() {
    _pollTimer?.cancel();
    _pollTimer = null;
    super.dispose();
  }
}
