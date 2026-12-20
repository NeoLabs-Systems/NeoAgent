import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:neoagent_flutter/main.dart';
import 'package:neoagent_flutter/src/backend_client.dart';
import 'package:neoagent_flutter/src/health_bridge.dart';

NeoAgentController _controller(BackendClient client) =>
    NeoAgentController(backendClient: client, healthBridge: HealthBridge());

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();
  // Signing out also stops the phone's background work.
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

  test('an ended session leaves nothing for the next account', () async {
    final controller = _controller(BackendClient())
      ..isAuthenticated = true
      ..user = <String, dynamic>{'id': 1, 'username': 'first'}
      ..pendingApproval = ToolApprovalRequest.fromJson(<String, dynamic>{
        'approvalId': 'a1',
        'runId': 'r1',
        'toolName': 'execute_command',
        'toolArgs': <String, dynamic>{'command': 'cat private.txt'},
        'category': 'shell',
        'expiresAt': DateTime.now()
            .add(const Duration(minutes: 5))
            .toIso8601String(),
      })
      ..computerRuntime = <String, dynamic>{
        'provider': 'cloud',
        'state': 'running',
      }
      ..computerDisplayUrl = 'http://localhost:3999/view/1'
      ..computerTerminalOutput = 'private output'
      ..workspaceCurrentPath = 'private'
      ..workspaceSelectedFilePath = 'private/notes.txt'
      ..workspaceEditorContent = 'private notes'
      ..workspaceEntries = <Map<String, dynamic>>[
        <String, dynamic>{'name': 'notes.txt'},
      ];
    addTearDown(controller.dispose);

    controller.handleSessionExpired();
    await pumpEventQueue();

    expect(controller.pendingApproval, isNull);
    expect(controller.computerRuntimeFor('cloud')['state'], 'stopped');
    expect(controller.computerDisplayUrl, isNull);
    expect(controller.computerTerminalOutput, isEmpty);
    expect(controller.workspaceCurrentPath, isEmpty);
    expect(controller.workspaceSelectedFilePath, isNull);
    expect(controller.workspaceEditorContent, isEmpty);
    expect(controller.workspaceEntries, isEmpty);
  });
}
