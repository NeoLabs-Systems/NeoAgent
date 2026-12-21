import 'dart:async';

import 'package:material_ui/material_ui.dart';
import 'package:geolocator/geolocator.dart';

import '../../src/backend_client.dart';
import '../../src/l10n/app_language.dart';

class LocationService {
  Timer? _timer;
  final Set<int> _insideFenceIds = <int>{};

  Future<void> start(
    BuildContext context,
    BackendClient client,
    String backendUrl, {
    required bool Function() active,
  }) async {
    try {
      if (!active() || !await Geolocator.isLocationServiceEnabled()) return;
      if (!active()) return;
      var permission = await Geolocator.checkPermission();
      if (!active()) return;
      if (permission == LocationPermission.denied) {
        if (!context.mounted ||
            !await _showPermissionRationale(context) ||
            !active()) {
          return;
        }
        permission = await Geolocator.requestPermission();
      }
      // Asking again upgrades "while in use" to "always", which the geofence
      // triggers need in the background. A refusal keeps tracking in use.
      if (active() && permission == LocationPermission.whileInUse) {
        permission = await Geolocator.requestPermission();
      }
      if (!active() ||
          (permission != LocationPermission.always &&
              permission != LocationPermission.whileInUse)) {
        return;
      }
      await _poll(client, backendUrl, active);
    } catch (_) {
      if (active()) debugPrint('Phone location trigger unavailable.');
    }
  }

  Future<bool> _showPermissionRationale(BuildContext context) async {
    if (!context.mounted) return false;
    return await showDialog<bool>(
          context: context,
          builder: (context) => AlertDialog(
            shape: RoundedRectangleBorder(
              borderRadius: BorderRadius.circular(20),
            ),
            title: Text(appStrings.backgroundLocationNeeded),
            content: Text(
              appStrings.neoagentUsesYourApproximateBackgroundLocation +
                  appStrings.yourLocationIsNeverTrackedContinuously,
            ),
            actions: [
              TextButton(
                onPressed: () => Navigator.of(context).pop(false),
                child: Text(appStrings.notNow2),
              ),
              ElevatedButton(
                style: ElevatedButton.styleFrom(
                  shape: RoundedRectangleBorder(
                    borderRadius: BorderRadius.circular(10),
                  ),
                ),
                onPressed: () => Navigator.of(context).pop(true),
                child: Text(appStrings.allow),
              ),
            ],
          ),
        ) ??
        false;
  }

  void stop() {
    _timer?.cancel();
    _timer = null;
    _insideFenceIds.clear();
  }

  Future<void> _poll(
    BackendClient client,
    String backendUrl,
    bool Function() active,
  ) async {
    if (!active()) return;
    try {
      final response = await client.fetchGeofences(backendUrl);
      if (!active()) return;
      final raw = response['geofences'];
      final fences = raw is List
          ? raw
                .whereType<Map>()
                .map((item) => Map<String, dynamic>.from(item))
                .toList()
          : const <Map<String, dynamic>>[];
      if (fences.isEmpty) {
        _insideFenceIds.clear();
        return;
      }

      final position = await Geolocator.getCurrentPosition(
        locationSettings: const LocationSettings(
          accuracy: LocationAccuracy.low,
        ),
      );

      for (final fence in fences) {
        if (!active()) return;
        final id = (fence['id'] as num?)?.toInt();
        final latitude = (fence['latitude'] as num?)?.toDouble();
        final longitude = (fence['longitude'] as num?)?.toDouble();
        final radius = (fence['radius_meters'] as num?)?.toDouble() ?? 100;
        if (id == null || latitude == null || longitude == null) continue;

        final distance = Geolocator.distanceBetween(
          position.latitude,
          position.longitude,
          latitude,
          longitude,
        );
        final inside = distance <= radius;
        final crossed = inside
            ? _insideFenceIds.add(id)
            : _insideFenceIds.remove(id);
        if (crossed) {
          await client.triggerGeofenceEvent(
            backendUrl,
            fenceId: id,
            transition: inside ? 'enter' : 'exit',
            latitude: position.latitude,
            longitude: position.longitude,
          );
        }
      }
    } catch (_) {
      if (active()) debugPrint('Phone geofence poll unavailable.');
    } finally {
      if (active()) {
        _timer = Timer(
          const Duration(minutes: 5),
          () => unawaited(_poll(client, backendUrl, active)),
        );
      }
    }
  }
}
