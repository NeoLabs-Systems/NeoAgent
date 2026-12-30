import 'dart:async';
import 'dart:io';

import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:neoagent_flutter/main.dart';
import 'package:socket_io_client/socket_io_client.dart' as io;

import '../support/chat_backend.dart';

/// A server that never answers: the socket stays in its handshake, and what
/// the app sends waits in it.
class _SilentServer extends HttpOverrides {
  @override
  HttpClient createHttpClient(SecurityContext? context) => _SilentClient();
}

class _SilentClient implements HttpClient {
  @override
  Future<HttpClientRequest> openUrl(String method, Uri url) =>
      Completer<HttpClientRequest>().future;

  @override
  dynamic noSuchMethod(Invocation invocation) => null;
}

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();
  setUpAll(() {
    HttpOverrides.global = _SilentServer();
    mockChatPlugins();
    TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger
        .setMockMethodCallHandler(
          const MethodChannel('neoagent/voice_audio'),
          (_) async => null,
        );
  });

  late ChatBackend backend;
  late NeoAgentController controller;
  late io.Socket socket;

  setUp(() async {
    io.cache.clear();
    backend = ChatBackend()
      ..chats.addAll(<Map<String, dynamic>>[
        chatJson('home', title: 'Home', updatedAt: '2026-12-30 12:00:00'),
        chatJson('trip', title: 'Trip'),
        chatJson('tg', platform: 'telegram', title: 'Family'),
      ]);
    controller = await chatController(backend);
    controller.backendUrl = 'http://127.0.0.1:1';
    await controller.handleAppResumed();
    controller.socketConnected = true;
    // ignore: avoid_dynamic_calls
    socket = io.cache.values.single.nsps['/'] as io.Socket;
  });

  /// Places a call and gives the chat the app names for it.
  Future<Object?> call({String answeredIn = ''}) async {
    final opened = controller.ensureLiveVoiceSession();
    await pumpEventQueue();
    final request = socket.sendBuffer
        .map((packet) => (packet as Map)['data'] as List<dynamic>)
        .lastWhere((data) => data.first == 'voice:session_open');
    final chat = (request[1] as Map<String, dynamic>)['conversationId'];
    socket.emitReserved('voice:session_ready', <String, dynamic>{
      'sessionId': 'call-1',
      'conversationId': answeredIn.isEmpty ? chat : answeredIn,
    });
    await opened;
    await pumpEventQueue();
    return chat;
  }

  void say(String role, String content) =>
      socket.emitReserved('voice:transcript', <String, dynamic>{
        'sessionId': 'call-1',
        'role': role,
        'content': content,
        'final': true,
      });

  List<String> textsOf(String id) => <String>[
    for (final entry in controller.chatOfConversation(id)!.messages)
      entry.content,
  ];

  test('a call is held in the chat it was started from', () async {
    await controller.openChatById('trip');
    expect(await call(), 'trip');
    await controller.openChatById('home');
    say('user', 'When is the train?');
    say('assistant', 'At nine.');
    expect(textsOf('trip'), <String>['When is the train?', 'At nine.']);
    expect(textsOf('home'), isEmpty);
  });

  test('a call from a new chat makes it', () async {
    await controller.openNewChat();
    expect(await call(), 'new-1');
    expect(backend.requests, contains('POST /api/chats'));
    say('user', 'Hello');
    expect(controller.chatMessages.single.content, 'Hello');
  });

  test(
    'a call from a chat on a messenger is held where the server says',
    () async {
      await controller.openChatById('tg');
      expect(await call(answeredIn: 'home'), isNull);
      say('user', 'Hello');
      expect(textsOf('home'), <String>['Hello']);
      expect(textsOf('tg'), isEmpty);
    },
  );
}
