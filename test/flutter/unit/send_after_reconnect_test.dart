import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:neoagent_flutter/main.dart';
import 'package:neoagent_flutter/src/backend_client.dart';
import 'package:neoagent_flutter/src/health_bridge.dart';

class _FailingRuns extends BackendClient {
  void Function()? onRunTask;

  @override
  Future<Map<String, dynamic>> getMap(
    String baseUrl,
    String path, {
    bool allowUnauthorized = false,
  }) async => <String, dynamic>{};

  @override
  Future<Map<String, dynamic>> postMap(
    String baseUrl,
    String path,
    Map<String, dynamic> payload, {
    bool allowUnauthorized = false,
  }) async {
    if (path == '/api/agents') onRunTask?.call();
    throw const BackendException('Unavailable', statusCode: 503);
  }
}

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();
  const channels = <MethodChannel>[
    MethodChannel('com.llfbandit.record/messages'),
    MethodChannel('neoagent/health'),
    MethodChannel('neoagent/device_sync'),
  ];

  setUpAll(() {
    for (final channel in channels) {
      TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger
          .setMockMethodCallHandler(channel, (_) async => null);
    }
  });

  tearDownAll(() {
    for (final channel in channels) {
      TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger
          .setMockMethodCallHandler(channel, null);
    }
  });

  test('a failed send ends although the socket came back meanwhile', () async {
    final client = _FailingRuns();
    final controller =
        NeoAgentController(backendClient: client, healthBridge: HealthBridge())
          ..isAuthenticated = true
          ..backendUrl = 'http://127.0.0.1:1';
    addTearDown(controller.dispose);
    // Creates the socket, which cannot connect to this address by itself.
    await controller.handleAppResumed();
    expect(controller.socketConnected, isFalse);
    client.onRunTask = () => controller.socketConnected = true;

    await controller.sendMessage('First message');

    expect(controller.errorMessage, isNotNull);
    expect(controller.isSendingMessage, isFalse);
  });
}
