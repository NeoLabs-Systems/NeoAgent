import 'dart:async';

import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:neoagent_flutter/main.dart';
import 'package:neoagent_flutter/src/backend_client.dart';
import 'package:neoagent_flutter/src/health_bridge.dart';
import 'package:neoagent_flutter/src/l10n/app_language.dart';
import 'package:socket_io_client/socket_io_client.dart' as io;

/// A task a chat sent, waiting for its answer.
class SentTask {
  SentTask(this.task, this.agentId, this.conversationId, this.attachmentIds);
  final List<String> attachmentIds;
  final String task;
  final String? agentId;
  final String? conversationId;
  final Completer<Map<String, dynamic>> _reply =
      Completer<Map<String, dynamic>>();

  void answer(String content) =>
      _reply.complete(<String, dynamic>{'content': content});
  void fail(Object error) => _reply.completeError(error);
}

/// A server with chats, as far as the app sees one.
class ChatBackend extends BackendClient {
  final List<Map<String, dynamic>> chats = <Map<String, dynamic>>[];

  /// Messages by conversation.
  final Map<String, List<Map<String, dynamic>>> history =
      <String, List<Map<String, dynamic>>>{};
  final List<SentTask> sent = <SentTask>[];
  final List<Map<String, dynamic>> canvases = <Map<String, dynamic>>[];
  int _tickets = 0;
  final List<String> requests = <String>[];
  int _created = 0;

  @override
  Future<Map<String, dynamic>> getMap(
    String baseUrl,
    String path, {
    bool allowUnauthorized = false,
  }) async {
    if (path == '/api/chats') return <String, dynamic>{'chats': chats};
    if (path == '/api/canvases') {
      return <String, dynamic>{'canvases': canvases};
    }
    if (path == '/api/rooms') return <String, dynamic>{'rooms': <dynamic>[]};
    throw BackendException('Not found: $path', statusCode: 404);
  }

  @override
  Future<Map<String, dynamic>> postMap(
    String baseUrl,
    String path,
    Map<String, dynamic> payload, {
    bool allowUnauthorized = false,
  }) async {
    requests.add('POST $path');
    if (path == '/api/chats') {
      final chat = chatJson(
        'new-${++_created}',
        agentId: '${payload['agentId']}',
      );
      chats.add(chat);
      return chat;
    }
    if (path.endsWith('/rewind')) {
      final messages = history[path.split('/')[3]] ?? <Map<String, dynamic>>[];
      final from = messages.indexWhere(
        (message) => message['id'] == payload['historyId'],
      );
      if (from < 0) {
        throw const BackendException('Gone', statusCode: 404);
      }
      messages.removeRange(from, messages.length);
      return <String, dynamic>{};
    }
    if (path.endsWith('/ticket')) {
      final id = path.split('/')[3];
      return <String, dynamic>{'path': '/canvas/$id/?ticket=${++_tickets}'};
    }
    return <String, dynamic>{};
  }

  @override
  Future<Map<String, dynamic>> patchMap(
    String baseUrl,
    String path,
    Map<String, dynamic> payload,
  ) async {
    requests.add('PATCH $path');
    final chat = chats.firstWhere((chat) => path.endsWith('${chat['id']}'));
    return chat..['title'] = payload['title'];
  }

  @override
  Future<Map<String, dynamic>> deleteMap(String baseUrl, String path) async {
    requests.add('DELETE $path');
    return <String, dynamic>{'success': true};
  }

  @override
  Future<Map<String, dynamic>> fetchChatHistory(
    String baseUrl, {
    String? agentId,
    int limit = 40,
    String? conversationId,
    String? beforeCreatedAt,
    String? beforeSource,
    String? beforeId,
  }) async => <String, dynamic>{
    'messages': history[conversationId] ?? const <dynamic>[],
    'hasMore': false,
  };

  /// The files uploaded, by name; [uploadError] refuses them.
  final Map<String, Uint8List> uploads = <String, Uint8List>{};
  Object? uploadError;

  @override
  Future<Map<String, dynamic>> uploadAttachment(
    String baseUrl, {
    required String filename,
    required Uint8List bytes,
  }) async {
    if (uploadError case final error?) throw error;
    uploads[filename] = bytes;
    return <String, dynamic>{
      'id': 'file-${uploads.length}',
      'uri': '/api/artifacts/file-${uploads.length}/content',
      'name': filename,
      'mimeType': 'image/png',
      'sizeBytes': bytes.length,
    };
  }

  @override
  Future<Map<String, dynamic>> runTask(
    String baseUrl,
    String task, {
    String? agentId,
    String? conversationId,
    String? originDeviceId,
    List<String> attachmentIds = const <String>[],
  }) {
    final call = SentTask(task, agentId, conversationId, attachmentIds);
    sent.add(call);
    return call._reply.future;
  }
}

Map<String, dynamic> chatJson(
  String id, {
  String agentId = 'neo',
  String platform = 'web',
  String title = '',
  String state = 'idle',
  bool unread = false,
  String updatedAt = '2026-12-30 10:00:00',
}) => <String, dynamic>{
  'id': id,
  'agentId': agentId,
  'platform': platform,
  'title': title,
  'state': state,
  'unread': unread,
  'updatedAt': updatedAt,
};

Map<String, dynamic> canvasJson(
  String id, {
  String kind = 'cad',
  required String title,
  int version = 1,
  String agentId = 'neo',
  String conversationId = 'home',
  List<String> runs = const <String>[],
}) => <String, dynamic>{
  'id': id,
  'kind': kind,
  'title': title,
  'version': version,
  'agentId': agentId,
  'conversationId': conversationId,
  'runs': runs,
};

Map<String, dynamic> messageJson(String role, String content, {int id = 1}) =>
    <String, dynamic>{
      'id': '$id',
      'role': role,
      'content': content,
      'platform': 'web',
      'created_at': '2026-12-30T10:00:${id.toString().padLeft(2, '0')}Z',
    };

/// Stands in for the channels the app talks to on start.
void mockChatPlugins() {
  for (final name in const <String>[
    'com.llfbandit.record/messages',
    'neoagent/health',
    'neoagent/device_sync',
  ]) {
    TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger
        .setMockMethodCallHandler(MethodChannel(name), (_) async => null);
  }
}

/// A signed-in app with the agents Neo and Ada, showing Neo's most recently
/// active chat, or with [remembers] the one the device's preferences name.
Future<NeoAgentController> chatController(
  ChatBackend backend, {
  bool remembers = false,
}) async {
  final controller = NeoAgentController(
    backendClient: backend,
    healthBridge: HealthBridge(),
  );
  addTearDown(controller.dispose);
  if (remembers) {
    // Choosing a language loads the preferences without a server.
    await controller.setLanguage(AppLanguage.german);
    await controller.setLanguage(AppLanguage.english);
  }
  controller
    ..isBooting = false
    ..hasLoadedInitialData = true
    ..isAuthenticated = true
    ..agentProfiles = <AgentProfile>[
      for (final (id, name) in const <(String, String)>[
        ('neo', 'Neo'),
        ('ada', 'Ada'),
      ])
        AgentProfile.fromJson(<String, dynamic>{
          'id': id,
          'slug': id,
          'displayName': name,
          'status': 'active',
          'isDefault': id == 'neo',
        }),
    ]
    ..selectedAgentId = 'neo';
  await controller.refreshChats();
  await controller.openChatById(controller.openChat.id);
  return controller;
}

/// The server's end of the event connection.
class ServerEvents {
  ServerEvents(NeoAgentController controller) {
    controller
      ..listenToChats(_socket)
      ..listenToCanvases(_socket);
  }

  final io.Socket _socket = io.io(
    'http://localhost:1',
    io.OptionBuilder()
        .setTransports(<String>['websocket'])
        .disableAutoConnect()
        .enableForceNew()
        .build(),
  );

  void send(String event, Map<String, dynamic> payload) =>
      _socket.emitReserved(event, payload);
}
