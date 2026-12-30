import 'dart:io';

import 'package:flutter_test/flutter_test.dart';
import 'package:neoagent_flutter/main.dart';

import '../support/chat_backend.dart';
import '../support/socket_server.dart';

/// Answers what the app asks for when it is back online.
class _Backend extends ChatBackend {
  @override
  Future<Map<String, dynamic>> getAuthStatus(String baseUrl) async =>
      <String, dynamic>{
        'authenticated': true,
        'user': <String, dynamic>{'id': 1, 'username': 'ada'},
      };

  @override
  Future<Map<String, dynamic>> fetchAgentProfiles(String baseUrl) async =>
      <String, dynamic>{
        'agents': <dynamic>[
          <String, dynamic>{
            'id': 'neo',
            'slug': 'neo',
            'displayName': 'Neo',
            'status': 'active',
            'isDefault': true,
          },
        ],
      };
}

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();
  setUpAll(mockChatPlugins);

  late _Backend backend;
  late SocketServer server;
  late NeoAgentController controller;

  Future<void> until(String what, bool Function() condition) async {
    final deadline = DateTime.now().add(const Duration(seconds: 10));
    while (!condition()) {
      if (DateTime.now().isAfter(deadline)) fail('$what never happened.');
      await Future<void>.delayed(const Duration(milliseconds: 5));
    }
  }

  Future<Map<String, dynamic>> nextMessage() async {
    expect(
      await server.messages.moveNext().timeout(const Duration(seconds: 10)),
      isTrue,
    );
    return server.messages.current;
  }

  /// The app loses its connection and is back with the server's transcript.
  Future<void> reconnect() async {
    await server.drop();
    await until('the drop', () => !controller.socketConnected);
    await until('the reconnect', () => controller.socketConnected);
    await until(
      'the refresh',
      () => controller.openChat.loaded && !controller.isRefreshing,
    );
  }

  List<String> shown() =>
      controller.openChat.messages.map((entry) => entry.content).toList();

  setUp(() async {
    HttpOverrides.global = null;
    server = await SocketServer.start();
    backend = _Backend()..chats.add(chatJson('home'));
    controller = await chatController(backend)
      ..backendUrl = server.url;
    await controller.handleAppResumed();
    await until('the connection', () => controller.socketConnected);
  });

  tearDown(() => server.stop());

  test('a message lost with the connection is sent again', () async {
    await controller.sendMessage('hello');
    final first = await nextMessage();
    server.confirms = false;
    await controller.sendMessage('book the flight');
    final lost = await nextMessage();
    backend.history['home'] = <Map<String, dynamic>>[
      messageJson('user', 'hello')
        ..['metadata'] = <String, dynamic>{'messageId': first['messageId']},
    ];

    server.confirms = true;
    await reconnect();

    expect(await nextMessage(), lost);
    expect(lost['messageId'], isNot(first['messageId']));
    expect(shown(), <String>['hello', 'book the flight']);
  });

  test('a message still on its way stays in the transcript', () async {
    await controller.sendMessage('hello');
    await nextMessage();
    server.confirms = false;
    await controller.sendMessage('book the flight');
    await nextMessage();
    await reconnect();
    expect(shown(), <String>['book the flight']);

    server.confirms = true;
    await reconnect();
    await until(
      'the confirmation',
      () => controller.openChat.unconfirmed.isEmpty,
    );
    await reconnect();
    expect(shown(), isEmpty, reason: 'from here on the server decides');
  });

  test('an older server gets no message twice', () async {
    server.confirms = false;
    await controller.sendMessage('book the flight');
    await nextMessage();
    await reconnect();
    await controller.sendMessage('window seat');
    expect((await nextMessage())['task'], 'window seat');
  });
}
