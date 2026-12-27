import 'dart:async';
import 'dart:convert';

import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:neoagent_flutter/main.dart';
import 'package:neoagent_flutter/src/backend_client.dart';
import 'package:neoagent_flutter/src/health_bridge.dart';
import 'package:socket_io_client/socket_io_client.dart' as io;

class _Controller extends NeoAgentController {
  _Controller()
    : super(backendClient: BackendClient(), healthBridge: HealthBridge());

  final io.Socket socket = io.io(
    'http://localhost:1',
    io.OptionBuilder()
        .setTransports(<String>['websocket'])
        .disableAutoConnect()
        .build(),
  );
  final List<String> sent = <String>[];

  /// Set to hold the request under way, as a slow network would.
  Completer<void>? gate;

  @override
  io.Socket? get streamSocket => socket;

  @override
  Future<void> startStreamRuntime({
    required String platform,
    required String deviceId,
    int fps = 10,
    int quality = 70,
  }) async {}

  @override
  Future<void> stopStreamRuntime({
    required String platform,
    required String deviceId,
  }) async {}

  @override
  Future<void> sendComputerInput(
    String action,
    Map<String, Object?> payload, {
    required String deviceTarget,
  }) async {
    sent.add(
      action == 'type'
          ? 'type ${payload['text']}${payload['pressEnter'] == true ? '⏎' : ''}'
          : action == 'key'
          ? 'key ${payload['key']}'
          : action,
    );
    await gate?.future;
  }
}

final _pixel = base64Decode(
  'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg==',
);

const _field = ValueKey<String>('companion-keyboard');

Future<_Controller> _open(WidgetTester tester) async {
  tester.view.physicalSize = const Size(1400, 1000);
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.resetPhysicalSize);
  addTearDown(tester.view.resetDevicePixelRatio);
  final controller = _Controller()
    ..computerRuntime = const <String, dynamic>{
      'state': 'ready',
      'provider': 'local',
    }
    ..computerDefaultTarget = 'local:desk'
    ..computerDevices = <ComputerDeviceEntry>[
      ComputerDeviceEntry.fromJson(<String, dynamic>{
        'deviceId': 'desk',
        'label': 'Workstation',
        'platform': 'macos',
        'online': true,
      }),
    ];
  addTearDown(controller.dispose);
  await tester.pumpWidget(
    MaterialApp(
      home: Scaffold(body: DevicesPanel(controller: controller)),
    ),
  );
  await tester.pump();
  return controller;
}

bool _focused(WidgetTester tester) =>
    tester.widget<TextField>(find.byKey(_field)).focusNode!.hasFocus;

void main() {
  // The controller's voice recorder reaches for its plugin once real time runs.
  setUp(() {
    TestWidgetsFlutterBinding.ensureInitialized().defaultBinaryMessenger
        .setMockMethodCallHandler(
          const MethodChannel('com.llfbandit.record/messages'),
          (call) async => null,
        );
  });

  testWidgets('clicking the screen lets the keyboard type on the device', (
    tester,
  ) async {
    final controller = await _open(tester);
    controller.socket.emitEvent(<dynamic>['stream:frame', null, _pixel]);
    await tester.runAsync(
      () => Future<void>.delayed(const Duration(milliseconds: 50)),
    );
    await tester.pump();

    expect(_focused(tester), isFalse);
    await tester.tapAt(tester.getCenter(find.byType(Image).last));
    await tester.pump();
    expect(_focused(tester), isTrue);

    await tester.enterText(find.byKey(_field), 'hä@');
    await tester.sendKeyEvent(LogicalKeyboardKey.enter);
    await tester.sendKeyEvent(LogicalKeyboardKey.backspace);
    await tester.sendKeyEvent(LogicalKeyboardKey.arrowLeft);
    await tester.pump();

    expect(controller.sent, <String>[
      'click',
      'type hä@',
      'key enter',
      'key backspace',
      'key left',
    ]);
    expect(_focused(tester), isTrue);
  }, variant: TargetPlatformVariant.desktop());

  testWidgets('a touch viewer opens its keyboard only on request', (
    tester,
  ) async {
    final controller = await _open(tester);
    controller.socket.emitEvent(<dynamic>['stream:frame', null, _pixel]);
    await tester.runAsync(
      () => Future<void>.delayed(const Duration(milliseconds: 50)),
    );
    await tester.pump();

    await tester.tapAt(tester.getCenter(find.byType(Image).last));
    await tester.pump();
    expect(_focused(tester), isFalse);

    await tester.tap(find.byIcon(Icons.keyboard_rounded));
    await tester.pump();
    expect(_focused(tester), isTrue);
  });

  testWidgets('input typed during a slow request stays in order', (
    tester,
  ) async {
    final controller = await _open(tester);
    await tester.showKeyboard(find.byKey(_field));
    controller.gate = Completer<void>();

    await tester.enterText(find.byKey(_field), 'a');
    await tester.enterText(find.byKey(_field), 'b');
    await tester.enterText(find.byKey(_field), 'c');
    // A touch keyboard's backspace only changes the text.
    await tester.enterText(find.byKey(_field), '');
    await tester.enterText(find.byKey(_field), 'one\ntwo');
    expect(controller.sent, <String>['type a']);

    controller.gate!.complete();
    await tester.pump();
    expect(controller.sent, <String>[
      'type a',
      'type bc',
      'key backspace',
      'type one⏎',
      'type two',
    ]);
  });
}
