import 'dart:async';

import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:neoagent_flutter/main.dart';
import 'package:neoagent_flutter/src/backend_client.dart';
import 'package:neoagent_flutter/src/health_bridge.dart';

class _DelayedRooms extends BackendClient {
  final reads = <Completer<Map<String, dynamic>>>[];
  final reply = Completer<Map<String, dynamic>>();

  @override
  Future<Map<String, dynamic>> getMap(
    String baseUrl,
    String path, {
    bool allowUnauthorized = false,
  }) {
    final result = Completer<Map<String, dynamic>>();
    reads.add(result);
    return result.future;
  }

  @override
  Future<Map<String, dynamic>> postMap(
    String baseUrl,
    String path,
    Map<String, dynamic> body, {
    bool allowUnauthorized = false,
  }) => reply.future;
}

void main() {
  // The controller's recorder asks its plugin; without an answer the error can
  // land in the test before it ends.
  TestWidgetsFlutterBinding.ensureInitialized();
  TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger
      .setMockMethodCallHandler(
        const MethodChannel('com.llfbandit.record/messages'),
        (_) async => null,
      );

  test('late room POST and history do not affect a newer room view', () async {
    final api = _DelayedRooms();
    final controller = NeoAgentController(
      backendClient: api,
      healthBridge: HealthBridge(),
    );
    addTearDown(controller.dispose);
    controller.rooms = ['a', 'b']
        .map(
          (id) => RoomItem.fromJson({
            'id': id,
            'title': id,
            'members': <dynamic>[],
          }),
        )
        .toList();

    final first = controller.openRoom('a');
    final post = controller.sendMessage('only in a');
    final second = controller.openRoom('b');
    api.reply.complete({'id': 42, 'roomId': 'a', 'content': 'only in a'});
    await post;
    expect(controller.isLoadingRoom, isTrue);
    expect(controller.visibleChatMessages, isEmpty);
    expect(controller.errorMessage, isNull);

    // Revisit A while BOTH earlier requests are still outstanding. Matching
    // the room ID alone would let the first A's stale error win.
    final third = controller.openRoom('a');
    api.reads.first.completeError(StateError('stale room history'));
    api.reads[1].complete({'messages': []});
    await Future.wait([first, second]);
    expect(controller.errorMessage, isNull);
    expect(controller.isLoadingRoom, isTrue);
    api.reads.last.complete({
      'messages': [
        {'id': 42, 'roomId': 'a', 'content': 'only in a'},
      ],
    });
    await third;
    expect(controller.isLoadingRoom, isFalse);
    expect(controller.visibleChatMessages.single.content, 'only in a');
  });
}
