import 'dart:async';

import 'package:flutter_test/flutter_test.dart';
import 'package:neoagent_flutter/features/notifications/notification_interceptor.dart';
import 'package:neoagent_flutter/features/phone_triggers/phone_trigger_binding.dart';
import 'package:notification_listener_service/notification_event.dart';

void main() {
  test('unchanged session does not restart; clear then re-enable uses a new binding', () {
    final binding = PhoneTriggerBinding();
    final handles = <bool Function()>[];
    var stops = 0;
    void sync(Object? owner) =>
        binding.sync(owner, start: handles.add, stop: () => stops++);
    sync(('server', 1));
    sync(('server', 1));
    expect(handles, hasLength(1));
    expect(handles.first(), isTrue);
    sync(null);
    binding.clear();
    expect(stops, 1);
    expect(handles.first(), isFalse);
    sync(('server', 1));
    expect(handles.last(), isTrue);
    expect(handles.first(), isFalse);
  });

  test(
    'account replacement invalidates pending permission before listening',
    () async {
      final grants = [Completer<bool>(), Completer<bool>()];
      var requests = 0;
      final streams = <StreamController<ServiceNotificationEvent>>[];
      final interceptor = NotificationInterceptor(
        permissionGranted: () => grants[requests++].future,
        events: () {
          final stream = StreamController<ServiceNotificationEvent>();
          streams.add(stream);
          return stream.stream;
        },
      );
      final binding = PhoneTriggerBinding();
      final pending = <Future<void>>[];
      void sync(int owner) => binding.sync(
        owner,
        start: (active) => pending.add(
          interceptor.start(
            'https://example.invalid',
            'synthetic',
            active: active,
          ),
        ),
        stop: interceptor.stop,
      );
      sync(1);
      sync(2);
      grants[1].complete(true);
      await pending[1];
      grants.first.complete(true);
      await pending.first;
      expect(streams, hasLength(1));
      expect(streams.single.hasListener, isTrue);
      binding.clear();
      expect(streams.single.hasListener, isFalse);
      await streams.single.close();
    },
  );

  test('late grant after stop never attaches a listener', () async {
    final grant = Completer<bool>();
    var subscriptions = 0;
    final interceptor = NotificationInterceptor(
      permissionGranted: () => grant.future,
      events: () {
        subscriptions++;
        return const Stream.empty();
      },
    );
    final binding = PhoneTriggerBinding();
    late Future<void> start;
    binding.sync(
      'A',
      start: (active) {
        start = interceptor.start(
          'https://example.invalid',
          'synthetic',
          active: active,
        );
      },
      stop: interceptor.stop,
    );
    binding.clear();
    grant.complete(true);
    await start;
    expect(subscriptions, 0);
  });
}
