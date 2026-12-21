import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:neoagent_flutter/main.dart';
import 'package:neoagent_flutter/src/backend_client.dart';
import 'package:neoagent_flutter/src/health_bridge.dart';

class _FailingRooms extends BackendClient {
  @override
  Future<Map<String, dynamic>> getMap(
    String baseUrl,
    String path, {
    bool allowUnauthorized = false,
  }) async => <String, dynamic>{'messages': <dynamic>[]};

  @override
  Future<Map<String, dynamic>> postMap(
    String baseUrl,
    String path,
    Map<String, dynamic> payload, {
    bool allowUnauthorized = false,
  }) async => throw const BackendException('Unavailable', statusCode: 503);
}

NeoAgentController _controller(BackendClient client) =>
    NeoAgentController(backendClient: client, healthBridge: HealthBridge());

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();
  const channels = <MethodChannel>[
    MethodChannel('com.llfbandit.record/messages'),
    MethodChannel('neoagent/health'),
    MethodChannel('neoagent/device_sync'),
  ];

  setUpAll(() {
    final messenger =
        TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger;
    for (final channel in channels) {
      messenger.setMockMethodCallHandler(channel, (_) async => null);
    }
  });

  tearDownAll(() {
    final messenger =
        TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger;
    for (final channel in channels) {
      messenger.setMockMethodCallHandler(channel, null);
    }
  });

  test(
    'a room message that could not be sent returns to the composer',
    () async {
      final controller = _controller(_FailingRooms());
      addTearDown(controller.dispose);
      await controller.openRoom('a');

      await controller.sendMessage('A long message');

      expect(controller.errorMessage, isNotNull);
      expect(controller.peekPendingChatDraft(), 'A long message');
    },
  );

  test(
    'a room message that hits session expiry is held until re-login',
    () async {
      late NeoAgentController controller;
      final client = _ExpiringRooms(() => controller.handleSessionExpired());
      controller = _controller(client);
      addTearDown(controller.dispose);
      controller.isAuthenticated = true;
      controller.user = <String, dynamic>{'id': 'u1'};
      await controller.openRoom('a');

      await controller.sendMessage('Keep this room draft');

      expect(controller.isAuthenticated, isFalse);
      expect(controller.peekPendingChatDraft(), 'Keep this room draft');
    },
  );
}

class _ExpiringRooms extends _FailingRooms {
  _ExpiringRooms(this.onExpire);
  final void Function() onExpire;

  @override
  Future<Map<String, dynamic>> postMap(
    String baseUrl,
    String path,
    Map<String, dynamic> payload, {
    bool allowUnauthorized = false,
  }) async {
    onExpire();
    throw const BackendException('Unauthorized', statusCode: 401);
  }
}
