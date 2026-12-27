import 'dart:convert';
import 'dart:typed_data';

import 'package:file_picker/file_picker.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:neoagent_flutter/features/tasks/task_blocks.dart';
import 'package:neoagent_flutter/main.dart';
import 'package:neoagent_flutter/src/backend_client.dart';
import 'package:neoagent_flutter/src/health_bridge.dart';

import '../support/scripted_http_client.dart';

const _triggers = <Map<String, dynamic>>[
  <String, dynamic>{
    'id': 'new_order',
    'label': 'New order',
    'description': 'Runs when orders appear.',
    'intervalMinutes': 30,
    'parameters': <Map<String, dynamic>>[
      <String, dynamic>{
        'id': 'status',
        'label': 'Order status',
        'type': 'string',
        'required': false,
      },
    ],
  },
];

/// What the server makes of the integration's trigger.
const _blocks = <String, dynamic>{
  'triggers': <Map<String, dynamic>>[
    <String, dynamic>{
      'key': 'custom_shop:new_order',
      'type': 'custom_integration',
      'section': 'Shop',
      'label': 'Shop: New order',
      'description': 'Runs when orders appear.',
      'icon': 'extension',
      'providerKey': 'custom_shop',
      'accounts': <Map<String, dynamic>>[
        <String, dynamic>{'id': 5, 'label': 'ann'},
        <String, dynamic>{'id': 6, 'label': 'bob'},
      ],
      'available': true,
      'fixed': <String, dynamic>{
        'provider': 'custom_shop',
        'trigger': 'new_order',
      },
      'fields': <Map<String, dynamic>>[
        <String, dynamic>{
          'key': 'params.status',
          'label': 'Order status',
          'kind': 'text',
        },
        <String, dynamic>{'key': 'path', 'label': 'Value', 'kind': 'value'},
        <String, dynamic>{'key': 'below', 'label': 'Below', 'kind': 'number'},
        <String, dynamic>{
          'key': 'checkIntervalMinutes',
          'label': 'Interval',
          'kind': 'number',
          'default': 30,
        },
      ],
    },
  ],
  'conditions': <Map<String, dynamic>>[],
};

Map<String, dynamic> _shop({
  required bool connected,
  bool shared = false,
  bool manageable = true,
}) => <String, dynamic>{
  'id': 'custom_shop',
  'label': 'Shop',
  'icon': 'custom',
  'description': 'Orders of the shop.',
  'connectionMethod': 'user_config',
  'custom': true,
  'shared': shared,
  'manageable': manageable,
  'triggers': _triggers,
  'env': <String, dynamic>{'configured': true, 'setupMode': 'user'},
  'connection': <String, dynamic>{
    'status': connected ? 'connected' : 'not_connected',
    'connected': connected,
    'accountCount': connected ? 1 : 0,
  },
  'apps': <Map<String, dynamic>>[
    <String, dynamic>{
      'id': 'api',
      'label': 'Shop',
      'accounts': <Map<String, dynamic>>[
        if (connected)
          <String, dynamic>{
            'id': 5,
            'status': 'connected',
            'connected': true,
            'accountEmail': 'ann',
          },
      ],
      'connection': <String, dynamic>{'connected': connected},
    },
  ],
};

const _review = <String, dynamic>{
  'id': 'custom_shop',
  'name': 'shop',
  'label': 'Shop',
  'description': 'Orders of the shop.',
  'version': '1.0.0',
  'hosts': <String>['api.shop.example'],
  'secrets': <String>['client_secret'],
  'tools': <Map<String, dynamic>>[
    <String, dynamic>{
      'name': 'list_orders',
      'description': 'List orders.',
      'access': 'read',
    },
    <String, dynamic>{
      'name': 'cancel_order',
      'description': 'Cancel an order.',
      'access': 'write',
    },
  ],
  'triggers': _triggers,
  'reconnect': false,
};

class _PicksZip extends FilePicker {
  @override
  Future<FilePickerResult?> pickFiles({
    String? dialogTitle,
    String? initialDirectory,
    FileType type = FileType.any,
    List<String>? allowedExtensions,
    Function(FilePickerStatus)? onFileLoading,
    bool allowCompression = false,
    int compressionQuality = 0,
    bool allowMultiple = false,
    bool withData = false,
    bool withReadStream = false,
    bool lockParentWindow = false,
    bool readSequential = false,
  }) async => FilePickerResult(<PlatformFile>[
    PlatformFile(name: 'shop.zip', size: 3, bytes: Uint8List(3)),
  ]);
}

class _TaskController extends NeoAgentController {
  _TaskController()
    : super(backendClient: BackendClient(), healthBridge: HealthBridge());

  Map<String, dynamic>? savedRules;
  Map<String, dynamic>? sampledConfig;

  @override
  Future<List<TaskTriggerValue>> fetchTaskTriggerValues({
    required String triggerType,
    required Map<String, dynamic> triggerConfig,
    String? agentId,
  }) async {
    sampledConfig = triggerConfig;
    return const <TaskTriggerValue>[
      TaskTriggerValue(path: 'total', value: '42'),
      TaskTriggerValue(path: 'buyer.name', value: 'Bea'),
    ];
  }

  TaskBlocks blocks = TaskBlocks.fromJson(_blocks);

  @override
  Future<TaskBlocks> fetchTaskBlocks({String? agentId}) async => blocks;

  /// The settings of the only trigger that was saved.
  Map<String, dynamic> get savedConfig {
    final trigger = (savedRules!['triggers'] as List).single as Map;
    expect(trigger['type'], 'custom_integration');
    return trigger['config'] as Map<String, dynamic>;
  }

  @override
  Future<void> saveTask({
    int? id,
    required String name,
    required Map<String, dynamic> rules,
    required String prompt,
    Map<String, dynamic>? taskConfig,
    String? model,
    bool enabled = true,
    String? agentId,
  }) async {
    savedRules = rules;
  }
}

final _shareSwitch = find.widgetWithText(SwitchListTile, 'Share with everyone');

void _useWindow(WidgetTester tester) {
  tester.view.physicalSize = const Size(1280, 1800);
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.reset);
  tester.binding.defaultBinaryMessenger.setMockMethodCallHandler(
    const MethodChannel('com.llfbandit.record/messages'),
    (call) async => null,
  );
}

void main() {
  late ScriptedHttpClient http;
  late bool installed;
  late bool connected;
  late bool shared;

  Future<void> pumpTools(
    WidgetTester tester, {
    bool enabled = true,
    bool alreadyInstalled = false,
    bool sharedByAdmin = false,
    bool admin = false,
  }) async {
    _useWindow(tester);
    installed = alreadyInstalled;
    connected = alreadyInstalled;
    shared = sharedByAdmin;
    Map<String, dynamic> shop() => _shop(
      connected: connected,
      shared: shared,
      manageable: admin || !shared,
    );
    http = ScriptedHttpClient((method, uri, body) {
      switch ((method, uri.path)) {
        case ('GET', '/api/custom-integrations'):
          return jsonResponse(200, <String, dynamic>{'enabled': enabled});
        case ('POST', '/api/custom-integrations/inspect'):
          return jsonResponse(200, _review);
        case ('POST', '/api/custom-integrations'):
          installed = true;
          return jsonResponse(200, _review);
        case ('DELETE', '/api/custom-integrations/shop'):
          installed = false;
          return jsonResponse(200, <String, dynamic>{'removed': true});
        case ('PUT', '/api/custom-integrations/shop/shared'):
          shared = (jsonDecode(body! as String) as Map)['shared'] == true;
          return jsonResponse(200, <String, dynamic>{'shared': shared});
        case ('GET', '/api/integrations/custom_shop/config'):
          return jsonResponse(200, <String, dynamic>{
            'config': <String, dynamic>{
              'fields': <Map<String, dynamic>>[
                <String, dynamic>{'id': 'user', 'label': 'User', 'type': 'text'},
                <String, dynamic>{
                  'id': 'password',
                  'label': 'Password',
                  'type': 'secret',
                },
              ],
            },
          });
        case ('PUT', '/api/integrations/custom_shop/config'):
          connected = true;
          return jsonResponse(200, <String, dynamic>{});
        case ('GET', '/api/skills'):
          return jsonResponse(200, <Object>[]);
        case ('GET', '/api/integrations'):
          return jsonResponse(200, <Object>[
            if (installed) shop(),
          ]);
      }
      return jsonResponse(200, <String, dynamic>{});
    });
    final controller = NeoAgentController(
      backendClient: BackendClient(httpClient: http),
      healthBridge: HealthBridge(),
    );
    controller.backendUrl = 'http://localhost:3333';
    controller.user = <String, dynamic>{'isAdmin': admin};
    if (alreadyInstalled) {
      controller.officialIntegrations = <OfficialIntegrationItem>[
        OfficialIntegrationItem.fromJson(shop()),
      ];
    }
    addTearDown(controller.dispose);
    await tester.pumpWidget(
      ListenableBuilder(
        listenable: controller,
        builder: (context, _) => MaterialApp(
          home: Scaffold(body: ToolsPanel(controller: controller)),
        ),
      ),
    );
    await tester.pumpAndSettle();
  }

  List<String> sent(String method) => <String>[
    for (final (m, uri, _) in http.requests)
      if (m == method) uri.path,
  ];

  testWidgets('a zip is reviewed, installed and connected', (tester) async {
    FilePicker.platform = _PicksZip();
    await pumpTools(tester);
    await tester.tap(find.text('Add'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Upload integration'));
    await tester.pumpAndSettle();
    expect(find.text('Download example'), findsOneWidget);

    await tester.tap(find.text('Choose zip'));
    await tester.pumpAndSettle();
    for (final text in <String>[
      'api.shop.example',
      'list_orders',
      'cancel_order',
      'New order',
    ]) {
      expect(find.text(text), findsOneWidget);
    }
    expect(find.textContaining('client_secret'), findsOneWidget);
    expect(sent('POST'), <String>['/api/custom-integrations/inspect']);

    await tester.tap(find.text('Install'));
    await tester.pumpAndSettle();
    final fields = find.descendant(
      of: find.byType(Dialog),
      matching: find.byType(TextField),
    );
    expect(tester.widget<TextField>(fields.at(0)).obscureText, isFalse);
    expect(tester.widget<TextField>(fields.at(1)).obscureText, isTrue);

    // Nothing is sent while something is missing.
    await tester.enterText(fields.at(0), 'ann');
    await tester.tap(find.text('Save & Connect'));
    await tester.pumpAndSettle();
    expect(sent('PUT'), isEmpty);

    await tester.enterText(fields.at(1), 'pw');
    await tester.tap(find.text('Save & Connect'));
    await tester.pumpAndSettle();
    expect(find.byType(Dialog), findsNothing);
    final (_, _, body) = http.requests.lastWhere((r) => r.$1 == 'PUT');
    expect(
      (jsonDecode(body! as String) as Map<String, dynamic>)['config'],
      <String, dynamic>{'user': 'ann', 'password': 'pw'},
    );
    expect(find.text('ann'), findsOneWidget);
  });

  testWidgets('the upload is not offered while it is switched off', (
    tester,
  ) async {
    await pumpTools(tester, enabled: false);
    await tester.tap(find.text('Add'));
    await tester.pumpAndSettle();
    expect(find.text('Upload integration'), findsNothing);
  });

  testWidgets('an integration is removed from its page', (tester) async {
    await pumpTools(tester, alreadyInstalled: true);
    await tester.tap(find.text('Shop'));
    await tester.pumpAndSettle();
    expect(find.text('Custom integration'), findsOneWidget);
    expect(find.text('New order'), findsOneWidget);

    await tester.tap(find.text('Remove'));
    await tester.pumpAndSettle();
    await tester.tap(find.widgetWithText(FilledButton, 'Remove'));
    await tester.pumpAndSettle();
    expect(sent('DELETE'), <String>['/api/custom-integrations/shop']);
    expect(find.text('Shop'), findsNothing);
  });

  testWidgets('an admin shares an integration and takes it back', (
    tester,
  ) async {
    await pumpTools(tester, alreadyInstalled: true, admin: true);
    await tester.tap(find.text('Shop'));
    await tester.pumpAndSettle();
    bool on() => tester.widget<SwitchListTile>(_shareSwitch).value;
    expect(on(), isFalse);
    expect(find.text('Only admins see this switch.'), findsOneWidget);
    await tester.tap(_shareSwitch);
    await tester.pumpAndSettle();
    expect(on(), isTrue);

    // Taking it back disconnects people, so it asks first.
    await tester.tap(_shareSwitch);
    await tester.pumpAndSettle();
    await tester.tap(find.text('Cancel'));
    await tester.pumpAndSettle();
    expect(on(), isTrue);
    await tester.tap(_shareSwitch);
    await tester.pumpAndSettle();
    await tester.tap(find.widgetWithText(FilledButton, 'Stop sharing'));
    await tester.pumpAndSettle();
    expect(on(), isFalse);
    expect(sent('PUT').length, 2);
  });

  testWidgets('only those in charge can share, update or remove', (
    tester,
  ) async {
    await pumpTools(tester, alreadyInstalled: true, sharedByAdmin: true);
    await tester.tap(find.text('Shop'));
    await tester.pumpAndSettle();
    expect(find.text('Shared by an admin of this server'), findsOneWidget);
    expect(find.text('New order'), findsOneWidget);
    expect(_shareSwitch, findsNothing);
    expect(find.text('Upload new version'), findsNothing);
    expect(find.text('Remove'), findsNothing);
  });

  testWidgets('sharing is not offered to others', (tester) async {
    await pumpTools(tester, alreadyInstalled: true);
    await tester.tap(find.text('Shop'));
    await tester.pumpAndSettle();
    expect(find.text('Remove'), findsOneWidget);
    expect(_shareSwitch, findsNothing);
    expect(find.text('Only admins see this switch.'), findsNothing);
  });

  Future<_TaskController> openTask(
    WidgetTester tester,
    Map<String, dynamic> task, {
    bool removed = false,
  }) async {
    _useWindow(tester);
    final controller = _TaskController();
    addTearDown(controller.dispose);
    if (removed) controller.blocks = TaskBlocks.empty;
    controller.taskItems = <TaskItem>[
      TaskItem.fromJson(<String, dynamic>{
        'id': 7,
        'name': 'Orders',
        'prompt': 'Tell me.',
        'enabled': true,
        ...task,
      }),
    ];
    await tester.pumpWidget(
      MaterialApp(home: Scaffold(body: TasksPanel(controller: controller))),
    );
    await tester.tap(find.byTooltip('More actions'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Edit'));
    await tester.pumpAndSettle();
    return controller;
  }

  Future<void> save(WidgetTester tester) async {
    final button = find.widgetWithText(FilledButton, 'Save');
    await tester.ensureVisible(button);
    await tester.tap(button);
    await tester.pumpAndSettle();
  }

  const saved = <String, dynamic>{
    'connectionId': 5,
    'provider': 'custom_shop',
    'trigger': 'new_order',
    'params': <String, dynamic>{'status': 'open'},
    'checkIntervalMinutes': 15,
  };

  testWidgets('a task picks a trigger of the integration', (tester) async {
    final controller = await openTask(tester, <String, dynamic>{
      'triggerType': 'manual',
      'triggerConfig': <String, dynamic>{},
    });
    await tester.tap(find.text('Add trigger'));
    await tester.pumpAndSettle();
    // The list is lazy; searching brings the trigger into view.
    await tester.enterText(find.byType(TextField).last, 'shop');
    await tester.pumpAndSettle();
    await tester.tap(find.text('Shop: New order'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Account'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('ann').last);
    await tester.pumpAndSettle();
    await tester.enterText(
      find.widgetWithText(TextField, 'Order status'),
      'open',
    );
    await save(tester);
    expect(controller.savedConfig, <String, dynamic>{
      'connectionId': 5,
      'provider': 'custom_shop',
      'trigger': 'new_order',
      'params': <String, dynamic>{'status': 'open'},
      'checkIntervalMinutes': 30,
    });
  });

  Future<void> openTrigger(WidgetTester tester) async {
    final block = find.descendant(
      of: find.byType(Dialog),
      matching: find.textContaining('Shop: New order ('),
    );
    await tester.tap(block.first);
    await tester.pumpAndSettle();
  }

  testWidgets('a saved trigger opens with its settings', (tester) async {
    final controller = await openTask(tester, <String, dynamic>{
      'triggerType': 'custom_integration',
      'triggerConfig': saved,
    });
    await openTrigger(tester);
    expect(find.widgetWithText(TextField, 'open'), findsOneWidget);
    await tester.enterText(find.widgetWithText(TextField, 'open'), 'paid');
    await save(tester);
    expect(controller.savedConfig, <String, dynamic>{
      ...saved,
      'params': <String, dynamic>{'status': 'paid'},
    });
  });

  testWidgets('a condition watches a value picked from the answer', (
    tester,
  ) async {
    final controller = await openTask(tester, <String, dynamic>{
      'triggerType': 'custom_integration',
      'triggerConfig': saved,
    });
    await openTrigger(tester);
    final choose = find.byTooltip('Choose from current values');
    await tester.ensureVisible(choose);
    await tester.tap(choose);
    await tester.pumpAndSettle();
    expect(controller.sampledConfig!['connectionId'], 5);
    expect(controller.sampledConfig!['trigger'], 'new_order');
    expect(find.text('buyer.name'), findsOneWidget);
    await tester.tap(find.text('42'));
    await tester.pumpAndSettle();
    await tester.enterText(
      find.widgetWithText(TextField, 'Below'),
      '20',
    );
    await save(tester);
    expect(controller.savedConfig['path'], 'total');
    expect(controller.savedConfig['below'], 20);
    expect(controller.savedConfig.containsKey('above'), isFalse);
  });

  testWidgets('a trigger keeps its settings without its integration', (
    tester,
  ) async {
    final controller = await openTask(
      tester,
      <String, dynamic>{
        'triggerType': 'custom_integration',
        'triggerConfig': saved,
      },
      removed: true,
    );
    await save(tester);
    expect(controller.savedRules, isEmpty);
  });
}
