import 'dart:async';

import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:neoagent_flutter/main.dart';
import 'package:neoagent_flutter/src/backend_client.dart';
import 'package:neoagent_flutter/src/health_bridge.dart';

/// Holds each response open so the selected bot can change meanwhile.
class _PendingClient extends BackendClient {
  final Completer<void> gate = Completer<void>();

  @override
  Future<List<Map<String, dynamic>>> fetchTasks(
    String baseUrl, {
    String? agentId,
  }) async {
    await gate.future;
    return <Map<String, dynamic>>[
      <String, dynamic>{'id': 1, 'name': 'Task of $agentId'},
    ];
  }

  @override
  Future<Map<String, dynamic>> fetchMemoryOverview(
    String baseUrl, {
    String? agentId,
  }) async {
    await gate.future;
    return <String, dynamic>{};
  }

  @override
  Future<List<Map<String, dynamic>>> fetchMemories(
    String baseUrl, {
    String? category,
    String? agentId,
  }) async => <Map<String, dynamic>>[
    <String, dynamic>{'id': 'm1', 'content': 'Memory of $agentId'},
  ];

  @override
  Future<List<Map<String, dynamic>>> fetchConversations(
    String baseUrl, {
    String? agentId,
  }) async => const <Map<String, dynamic>>[];

  @override
  Future<List<Map<String, dynamic>>> recallMemory(
    String baseUrl,
    String query, {
    int limit = 8,
    String? agentId,
  }) async {
    await gate.future;
    return <Map<String, dynamic>>[
      <String, dynamic>{'id': 'm1', 'content': 'Memory of $agentId'},
    ];
  }
}

NeoAgentController _controller(BackendClient client) =>
    NeoAgentController(backendClient: client, healthBridge: HealthBridge());

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();
  const recordChannel = MethodChannel('com.llfbandit.record/messages');

  setUpAll(() {
    TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger
        .setMockMethodCallHandler(recordChannel, (_) async => null);
  });

  tearDownAll(() {
    TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger
        .setMockMethodCallHandler(recordChannel, null);
  });

  test('section loads for one bot never land on another', () async {
    final client = _PendingClient();
    final controller = _controller(client)..selectedAgentId = 'main';
    addTearDown(controller.dispose);

    final loads = <Future<void>>[
      controller.refreshTasks(),
      controller.refreshMemory(),
      controller.searchMemories('anything'),
    ];
    controller.selectedAgentId = 'other';
    client.gate.complete();
    await Future.wait(loads);

    expect(controller.taskItems, isEmpty);
    expect(controller.memories, isEmpty);
    expect(controller.memoryRecallResults, isEmpty);

    await controller.refreshTasks();
    expect(controller.taskItems.single.name, 'Task of other');
  });
}
