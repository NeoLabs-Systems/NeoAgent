import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:neoagent_flutter/main.dart';
import 'package:neoagent_flutter/src/backend_client.dart';
import 'package:neoagent_flutter/src/health_bridge.dart';

/// The server's stored policies; a save replaces the whole policy.
class _PolicyClient extends BackendClient {
  final Map<String?, Map<String, dynamic>> policies =
      <String?, Map<String, dynamic>>{
        'main': _policy('100'),
        'other': _policy('200'),
      };
  void Function()? onFetch;
  bool failFetch = false;

  static Map<String, dynamic> _policy(String sender) => <String, dynamic>{
    'schemaVersion': 3,
    'directPolicy': 'allowlist',
    'sharedPolicy': 'disabled',
    'directRules': <Map<String, dynamic>>[
      <String, dynamic>{'scope': 'phone_number', 'value': sender},
    ],
  };

  List<String> senders(String agentId) =>
      (policies[agentId]!['directRules'] as List)
          .map((rule) => (rule as Map)['value'].toString())
          .toList();

  @override
  Future<Map<String, dynamic>> fetchMessagingAccessPolicy(
    String baseUrl, {
    required String platform,
    String? agentId,
  }) async {
    if (failFetch) {
      throw const BackendException('Unavailable', statusCode: 503);
    }
    final policy = policies[agentId];
    onFetch?.call();
    return <String, dynamic>{'policy': policy};
  }

  @override
  Future<Map<String, dynamic>> saveMessagingAccessPolicy(
    String baseUrl, {
    required String platform,
    required Map<String, dynamic> policy,
    String? agentId,
  }) async {
    policies[agentId] = policy;
    return <String, dynamic>{'policy': policy};
  }
}

const _allow = QuickAllowSuggestion(
  label: 'Allow',
  bucket: 'directRules',
  rule: MessagingAccessRule(scope: 'phone_number', value: '300'),
);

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

  test('allowing a blocked sender keeps the people already allowed', () async {
    final client = _PolicyClient();
    final controller = _controller(client)..selectedAgentId = 'main';
    addTearDown(controller.dispose);

    // Nothing has loaded this platform's policy since the app started.
    await controller.allowMessagingSuggestion('whatsapp', _allow);

    expect(controller.errorMessage, isNull);
    expect(client.senders('main'), <String>['100', '300']);
    expect(client.policies['main']!['sharedPolicy'], 'disabled');
  });

  test('nothing is saved when the current policy cannot be read', () async {
    final client = _PolicyClient()..failFetch = true;
    final controller = _controller(client)..selectedAgentId = 'main';
    addTearDown(controller.dispose);

    await controller.allowMessagingSuggestion('whatsapp', _allow);

    expect(controller.errorMessage, isNotNull);
    expect(client.senders('main'), <String>['100']);
  });

  test('switching bots meanwhile does not move the rule', () async {
    final client = _PolicyClient();
    final controller = _controller(client)..selectedAgentId = 'main';
    addTearDown(controller.dispose);
    client.onFetch = () => controller.selectedAgentId = 'other';

    await controller.allowMessagingSuggestion('whatsapp', _allow);

    expect(client.senders('main'), <String>['100', '300']);
    expect(client.senders('other'), <String>['200']);
    expect(controller.messagingAccessCatalogs, isEmpty);
  });
}
