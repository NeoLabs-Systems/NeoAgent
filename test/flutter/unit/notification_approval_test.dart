import 'dart:async';
import 'dart:ui';

import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:neoagent_flutter/main.dart';
import 'package:neoagent_flutter/src/backend_client.dart';
import 'package:neoagent_flutter/src/health_bridge.dart';

class _ApprovalClient extends BackendClient {
  _ApprovalClient(this.statusCode);

  final int? statusCode;
  final Completer<void> asked = Completer<void>();

  @override
  Future<Map<String, dynamic>> resolveToolApproval(
    String baseUrl, {
    required String approvalId,
    required String decision,
    required String scope,
    String? runId,
    String? toolName,
    Map<String, dynamic>? toolArgs,
    String? rulePattern,
    bool ruleForAllAgents = false,
  }) async {
    asked.complete();
    throw BackendException('Failed', statusCode: statusCode);
  }
}

/// Taps Allow on the approval's notification while the app is in the
/// background, with the server answering [statusCode].
Future<NeoAgentController> _allowFromNotification(int? statusCode) async {
  final client = _ApprovalClient(statusCode);
  final controller = NeoAgentController(
    backendClient: client,
    healthBridge: HealthBridge(),
  );
  controller.pendingApproval = ToolApprovalRequest.fromJson(<String, dynamic>{
    'approvalId': 'a1',
    'runId': 'r1',
    'toolName': 'execute_command',
    'toolArgs': <String, dynamic>{'command': 'ls'},
    'category': 'shell',
    'expiresAt': DateTime.now()
        .add(const Duration(minutes: 5))
        .toIso8601String(),
  });
  IsolateNameServer.lookupPortByName(
    'neoagent.notification_actions',
  )!.send(<String?>['approve', 'approval:a1']);
  await client.asked.future;
  await pumpEventQueue();
  return controller;
}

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

  test('an Allow that did not reach the server can be given again', () async {
    final controller = await _allowFromNotification(null);
    addTearDown(controller.dispose);
    expect(controller.pendingApproval?.approvalId, 'a1');
    expect(controller.errorMessage, isNotNull);
  });

  test('an approval that is already over goes away', () async {
    final controller = await _allowFromNotification(410);
    addTearDown(controller.dispose);
    expect(controller.pendingApproval, isNull);
  });
}
