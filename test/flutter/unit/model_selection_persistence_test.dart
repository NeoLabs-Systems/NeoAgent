import 'dart:async';

import 'package:material_ui/material_ui.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:neoagent_flutter/main.dart';
import 'package:neoagent_flutter/src/backend_client.dart';
import 'package:neoagent_flutter/src/health_bridge.dart';

import '../support/scripted_http_client.dart';

class _DelayedSettingsBackendClient extends BackendClient {
  final behaviorWrite = Completer<Map<String, dynamic>>();
  final List<Completer<Map<String, dynamic>>> settingsWrites = [];
  final List<Map<String, dynamic>> settingsPayloads = [];

  @override
  Future<Map<String, dynamic>> saveSettings(
    String baseUrl,
    Map<String, dynamic> payload, {
    String? agentId,
  }) {
    final write = Completer<Map<String, dynamic>>();
    settingsWrites.add(write);
    settingsPayloads.add(Map<String, dynamic>.from(payload));
    return write.future;
  }

  @override
  Future<Map<String, dynamic>> saveBehaviorConfig(
    String baseUrl,
    Map<String, dynamic> config, {
    String? agentId,
  }) {
    return behaviorWrite.future;
  }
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

  test('configured chat model survives a temporary catalog gap', () {
    final controller = NeoAgentController(
      backendClient: BackendClient(),
      healthBridge: HealthBridge(),
    );
    addTearDown(controller.dispose);

    controller.settings = <String, dynamic>{
      'default_chat_model': 'grok-oauth::grok-4.5',
    };
    controller.supportedModels = const <ModelMeta>[];

    expect(controller.defaultChatModel, 'grok-oauth::grok-4.5');
    expect(controller.modelIndicator, 'grok-oauth::grok-4.5');

    controller.supportedModels = const <ModelMeta>[
      ModelMeta(
        id: 'grok-oauth::grok-4.5',
        modelId: 'grok-4.5',
        label: 'Grok 4.5 (xAI OAuth)',
        provider: 'grok-oauth',
        purpose: 'general',
      ),
    ];

    expect(controller.defaultChatModel, 'grok-oauth::grok-4.5');
    expect(controller.modelIndicator, 'Grok 4.5 (xAI OAuth)');
  });

  test('provider routing survives a partial catalog gap', () {
    final controller = NeoAgentController(
      backendClient: BackendClient(),
      healthBridge: HealthBridge(),
    );
    addTearDown(controller.dispose);

    const modelSelections = <String>[
      'openai::gpt-5.3',
      'openai-compatible::custom-model',
      'anthropic::claude-sonnet-4-6',
      'google::gemini-3.1-pro-preview',
      'grok::grok-4',
      'grok-oauth::grok-4',
      'nvidia::moonshotai/kimi-k2.5',
      'minimax::MiniMax-M2.7',
      'github-copilot::gpt-5.3',
      'openai-codex::gpt-5.5',
      'claude-code::claude-opus-4-8',
      'openrouter::anthropic/claude-sonnet-4.5',
      'ollama::qwen3.5:4b',
    ];
    controller.supportedModels = const <ModelMeta>[
      ModelMeta(
        id: 'openai::gpt-5-nano',
        modelId: 'gpt-5-nano',
        label: 'GPT-5 nano',
        provider: 'openai',
        purpose: 'fast',
      ),
    ];

    controller.settings = <String, dynamic>{'enabled_models': modelSelections};
    expect(controller.enabledModelIds, modelSelections);

    for (final selection in modelSelections) {
      controller.settings = <String, dynamic>{
        'default_chat_model': selection,
        'default_subagent_model': selection,
        'default_speech_model': selection,
      };
      expect(controller.defaultChatModel, selection);
      expect(controller.defaultSubagentModel, selection);
      expect(controller.defaultSpeechModel, selection);
    }
  });

  test('known unavailable models remain selected until explicitly changed', () {
    final controller = NeoAgentController(
      backendClient: BackendClient(),
      healthBridge: HealthBridge(),
    );
    addTearDown(controller.dispose);

    controller.settings = <String, dynamic>{
      'enabled_models': <String>[
        'openrouter::anthropic/claude-sonnet-4.5',
        'openai::gpt-5-nano',
      ],
    };
    controller.supportedModels = const <ModelMeta>[
      ModelMeta(
        id: 'openrouter::anthropic/claude-sonnet-4.5',
        modelId: 'anthropic/claude-sonnet-4.5',
        label: 'Claude Sonnet 4.5 (OpenRouter)',
        provider: 'openrouter',
        purpose: 'general',
        available: false,
      ),
      ModelMeta(
        id: 'openai::gpt-5-nano',
        modelId: 'gpt-5-nano',
        label: 'GPT-5 nano',
        provider: 'openai',
        purpose: 'fast',
      ),
    ];

    expect(controller.enabledModelIds, <String>[
      'openrouter::anthropic/claude-sonnet-4.5',
      'openai::gpt-5-nano',
    ]);
  });

  testWidgets('late settings hydration never rewrites a saved model', (
    tester,
  ) async {
    tester.view.physicalSize = const Size(1200, 1000);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.resetPhysicalSize);
    addTearDown(tester.view.resetDevicePixelRatio);

    final backend = _DelayedSettingsBackendClient();
    final controller = NeoAgentController(
      backendClient: backend,
      healthBridge: HealthBridge(),
    );
    addTearDown(controller.dispose);
    controller.settingsPage = SettingsPage.models;

    const savedModel = 'openrouter::anthropic/claude-sonnet-4.5';
    await tester.pumpWidget(
      MaterialApp(
        home: Scaffold(
          body: ListenableBuilder(
            listenable: controller,
            builder: (_, _) => SettingsPanel(controller: controller),
          ),
        ),
      ),
    );

    // The settings page is already mounted when the remote settings and
    // dynamic catalog arrive. This is the lifecycle that once left the page
    // stuck on Auto with an empty Smart Selector pool.
    controller.settings = <String, dynamic>{
      'enabled_models': <String>[savedModel],
      'default_chat_model': savedModel,
      'default_subagent_model': savedModel,
      'default_speech_model': savedModel,
    };
    controller.supportedModels = const <ModelMeta>[
      ModelMeta(
        id: savedModel,
        modelId: 'anthropic/claude-sonnet-4.5',
        label: 'Claude Sonnet 4.5 (OpenRouter)',
        provider: 'openrouter',
        purpose: 'general',
        available: false,
      ),
      ModelMeta(
        id: 'openai::gpt-5-nano',
        modelId: 'gpt-5-nano',
        label: 'GPT-5 nano',
        provider: 'openai',
        purpose: 'fast',
      ),
    ];
    controller.notifyListeners();
    await tester.pump();

    // The chat picker keeps the saved model, and showing it writes nothing
    // back.
    expect(find.text(savedModel), findsOneWidget);
    expect(backend.settingsPayloads, isEmpty);
    expect(controller.enabledModelIds, <String>[savedModel]);
  });

  testWidgets('choosing a model saves just that choice right away', (
    tester,
  ) async {
    tester.view.physicalSize = const Size(1200, 1000);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.resetPhysicalSize);
    addTearDown(tester.view.resetDevicePixelRatio);

    final backend = _DelayedSettingsBackendClient();
    final controller = NeoAgentController(
      backendClient: backend,
      healthBridge: HealthBridge(),
    );
    addTearDown(controller.dispose);
    controller.settingsPage = SettingsPage.models;

    const openRouterModel = 'openrouter::anthropic/claude-sonnet-4.5';
    const openAiModel = 'openai::gpt-5-nano';
    controller.settings = <String, dynamic>{
      'enabled_models': <String>[openRouterModel, openAiModel],
      'default_chat_model': openRouterModel,
      'default_subagent_model': 'auto',
      'default_speech_model': 'auto',
    };
    controller.supportedModels = const <ModelMeta>[
      ModelMeta(
        id: openRouterModel,
        modelId: 'anthropic/claude-sonnet-4.5',
        label: 'Claude Sonnet 4.5 (OpenRouter)',
        provider: 'openrouter',
        purpose: 'general',
      ),
      ModelMeta(
        id: openAiModel,
        modelId: 'gpt-5-nano',
        label: 'GPT-5 nano',
        provider: 'openai',
        purpose: 'fast',
      ),
    ];

    await tester.pumpWidget(
      MaterialApp(
        home: Scaffold(
          body: ListenableBuilder(
            listenable: controller,
            builder: (_, _) => SettingsPanel(controller: controller),
          ),
        ),
      ),
    );
    await tester.tap(find.text('Claude Sonnet 4.5 (OpenRouter)'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('GPT-5 nano').last);
    // The save is still in flight, so its spinner keeps the page animating.
    await tester.pump();
    await tester.pump(const Duration(milliseconds: 400));

    expect(backend.settingsPayloads, <Map<String, dynamic>>[
      <String, dynamic>{'default_chat_model': openAiModel},
    ]);
    // The page shows the choice while the write is still in flight.
    expect(controller.defaultChatModel, openAiModel);

    backend.settingsWrites.single.complete(<String, dynamic>{'success': true});
    await tester.pumpAndSettle();
    expect(controller.defaultChatModel, openAiModel);
  });

  testWidgets('clear all is safe while the model catalog is empty', (
    tester,
  ) async {
    tester.view.physicalSize = const Size(1200, 1000);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.resetPhysicalSize);
    addTearDown(tester.view.resetDevicePixelRatio);

    final writes = <String>[];
    final controller = NeoAgentController(
      backendClient: BackendClient(
        httpClient: ScriptedHttpClient((method, uri, _) {
          if (method == 'PUT') writes.add(uri.path);
          return jsonResponse(200, <String, dynamic>{});
        }),
      ),
      healthBridge: HealthBridge(),
    );
    addTearDown(controller.dispose);
    controller.backendUrl = 'http://localhost:3333';
    controller.settingsPage = SettingsPage.models;

    await tester.pumpWidget(
      MaterialApp(
        home: Scaffold(
          body: ListenableBuilder(
            listenable: controller,
            builder: (_, _) => SettingsPanel(controller: controller),
          ),
        ),
      ),
    );
    await tester.pumpAndSettle();
    expect(controller.enabledModelIds, isEmpty);

    await tester.tap(find.text('Manage'));
    await tester.pumpAndSettle();
    expect(find.text('Smart Selector Pool'), findsOneWidget);
    final clearAll = find.text('Clear all').hitTestable();
    expect(clearAll, findsOneWidget);
    await tester.tap(clearAll);
    await tester.pump();

    expect(tester.takeException(), isNull);
    expect(controller.settings.containsKey('enabled_models'), isFalse);
    expect(writes, isEmpty);
  });

  test(
    'model selection saves while another settings operation is active',
    () async {
      final backend = _DelayedSettingsBackendClient();
      final controller = NeoAgentController(
        backendClient: backend,
        healthBridge: HealthBridge(),
      );
      addTearDown(controller.dispose);
      controller.settings = <String, dynamic>{'default_chat_model': 'auto'};

      final behaviorSave = controller.saveBehaviorConfig(<String, dynamic>{
        'enabled': true,
      });
      await Future<void>.delayed(Duration.zero);
      expect(controller.isSavingSettings, isTrue);

      final modelSave = controller.saveSettingsPayload(<String, dynamic>{
        'default_chat_model': 'grok-oauth::grok-4.5',
      });
      expect(controller.defaultChatModel, 'grok-oauth::grok-4.5');
      await Future<void>.delayed(Duration.zero);
      expect(
        backend.settingsPayloads.single['default_chat_model'],
        'grok-oauth::grok-4.5',
      );

      backend.settingsWrites.single.complete(<String, dynamic>{
        'success': true,
      });
      await modelSave;
      expect(controller.isSavingSettings, isTrue);

      backend.behaviorWrite.complete(<String, dynamic>{
        'config': <String, dynamic>{'enabled': true},
      });
      await behaviorSave;
      expect(controller.isSavingSettings, isFalse);
      expect(controller.defaultChatModel, 'grok-oauth::grok-4.5');
    },
  );

  test(
    'consecutive model selections are serialized and the latest wins',
    () async {
      final backend = _DelayedSettingsBackendClient();
      final controller = NeoAgentController(
        backendClient: backend,
        healthBridge: HealthBridge(),
      );
      addTearDown(controller.dispose);
      controller.settings = <String, dynamic>{'default_chat_model': 'auto'};

      final grokSave = controller.saveSettingsPayload(<String, dynamic>{
        'default_chat_model': 'grok-oauth::grok-4.5',
      });
      final claudeSave = controller.saveSettingsPayload(<String, dynamic>{
        'default_chat_model': 'claude-code::claude-opus-4-8',
      });

      await Future<void>.delayed(Duration.zero);
      expect(backend.settingsPayloads, hasLength(1));
      expect(controller.defaultChatModel, 'claude-code::claude-opus-4-8');

      backend.settingsWrites.first.complete(<String, dynamic>{'success': true});
      await grokSave;
      await Future<void>.delayed(Duration.zero);
      expect(backend.settingsPayloads, hasLength(2));
      expect(
        backend.settingsPayloads.last['default_chat_model'],
        'claude-code::claude-opus-4-8',
      );

      backend.settingsWrites.last.complete(<String, dynamic>{'success': true});
      await claudeSave;
      expect(controller.defaultChatModel, 'claude-code::claude-opus-4-8');
      expect(controller.isSavingSettings, isFalse);
    },
  );
}
