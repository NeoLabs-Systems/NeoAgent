import 'dart:async';

import 'package:flutter_test/flutter_test.dart';
import 'package:neoagent_flutter/main.dart';
import 'package:neoagent_flutter/src/backend_client.dart';
import 'package:neoagent_flutter/src/health_bridge.dart';

class _RoomBackend extends BackendClient {
  final send = Completer<Map<String, dynamic>>();

  @override
  Future<Map<String, dynamic>> getMap(
    String baseUrl,
    String path, {
    bool allowUnauthorized = false,
  }) async {
    return <String, dynamic>{
      'messages': [
        if (path.startsWith('/api/rooms/two/messages?'))
          <String, dynamic>{
            'id': 2,
            'roomId': 'two',
            'content': 'Existing second room message',
          },
      ],
    };
  }

  @override
  Future<Map<String, dynamic>> postMap(
    String baseUrl,
    String path,
    Map<String, dynamic> payload, {
    bool allowUnauthorized = false,
  }) {
    expect(path, '/api/rooms/one/messages');
    expect(payload['content'], 'Sent in the first room');
    return send.future;
  }
}

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  late _RoomBackend backend;
  late NeoAgentController controller;

  const response = <String, dynamic>{
    'id': 1,
    'roomId': 'one',
    'content': 'Sent in the first room',
  };

  setUp(() async {
    backend = _RoomBackend();
    controller = NeoAgentController(
      backendClient: backend,
      healthBridge: HealthBridge(),
    );
    addTearDown(controller.dispose);
    controller.rooms = const [
      RoomItem(id: 'one', title: 'First', members: []),
      RoomItem(id: 'two', title: 'Second', members: []),
    ];
    await controller.openRoom('one');
  });

  test('a delayed send does not appear in the next room', () async {
    final sent = controller.sendMessage('Sent in the first room');
    await controller.openRoom('two');
    backend.send.complete(response);
    await sent;

    expect(controller.visibleChatMessages.map((entry) => entry.content), [
      'Existing second room message',
    ]);
  });

  test('an old send failure does not interrupt the next room', () async {
    final sent = controller.sendMessage('Sent in the first room');
    await controller.openRoom('two');
    backend.send.completeError(StateError('Send failed'));
    await sent;

    expect(controller.errorMessage, isNull);
  });

  test('a send in the open room still becomes visible', () async {
    final sent = controller.sendMessage('Sent in the first room');
    backend.send.complete(response);
    await sent;

    expect(controller.visibleChatMessages.map((entry) => entry.content), [
      'Sent in the first room',
    ]);
  });
}
