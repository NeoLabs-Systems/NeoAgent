import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:neoagent_flutter/src/backend_client.dart';

import '../support/scripted_http_client.dart';

void main() {
  test('a 401 outside /api/auth reports the session as expired', () async {
    var expired = 0;
    final client = BackendClient(
      httpClient: ScriptedHttpClient(
        (method, uri, body) =>
            jsonResponse(401, <String, dynamic>{'error': 'Unauthorized'}),
      ),
    )..onSessionExpired = () => expired += 1;

    await expectLater(
      client.getMap('http://localhost:3333', '/api/settings'),
      throwsA(isA<BackendException>()),
    );
    expect(expired, 1);

    await expectLater(
      client.login(
        baseUrl: 'http://localhost:3333',
        username: 'a',
        password: 'b',
      ),
      throwsA(isA<BackendException>()),
    );
    expect(expired, 1, reason: 'a failed sign-in is not an expired session');
  });

  test('probeServer rejects pages and APIs that are not NeoAgent', () async {
    Future<Object?> probe(ScriptedResponder responder) async {
      try {
        await BackendClient(
          createProbeClient: () => MockClient((request) async {
            final result = responder(request.method, request.url, null);
            return http.Response.bytes(
              result.bodyBytes,
              result.statusCode,
              headers: result.headers,
            );
          }),
        ).probeServer('http://localhost:3333');
        return null;
      } on BackendException catch (error) {
        return error.code;
      }
    }

    expect(
      await probe(
        (m, u, b) => textResponse(200, '<!doctype html><html></html>'),
      ),
      BackendException.notNeoAgentServer,
    );
    expect(
      await probe(
        (m, u, b) => jsonResponse(200, <String, dynamic>{'ok': true}),
      ),
      BackendException.notNeoAgentServer,
    );
    expect(
      await probe(
        (m, u, b) => jsonResponse(401, <String, dynamic>{'error': 'Login'}),
      ),
      BackendException.notNeoAgentServer,
    );
    expect(
      await probe(
        (m, u, b) => jsonResponse(200, <String, dynamic>{'hasUser': true}),
      ),
      isNull,
    );
  });

  test('server setup uses an independent, short-lived client', () async {
    final signedIn = ScriptedHttpClient(
      (_, _, _) => throw StateError('not a setup client'),
    )..restoreSession('synthetic');
    var closed = false;
    final client = BackendClient(
      httpClient: signedIn,
      createProbeClient: () => _SetupClient((request) async {
        expect(request.headers.containsKey('cookie'), isFalse);
        expect(request.headers.containsKey('authorization'), isFalse);
        return http.Response('{"hasUser":true}', 200);
      }, () => closed = true),
    );
    expect(
      (await client.probeServer('https://example.invalid'))['hasUser'],
      isTrue,
    );
    expect(signedIn.requests, isEmpty);
    expect(client.sessionCookie, 'synthetic');
    expect(closed, isTrue);
  });

  test(
    'error codes and the https address survive into BackendException',
    () async {
      final client = BackendClient(
        httpClient: ScriptedHttpClient(
          (m, u, b) => jsonResponse(400, <String, dynamic>{
            'error': 'Use HTTPS',
            'code': 'INSECURE_TRANSPORT',
            'httpsUrl': 'https://agent.example.com',
          }),
        ),
      );
      try {
        await client.login(
          baseUrl: 'http://agent.example.com',
          username: 'a',
          password: 'b',
        );
        fail('expected an error');
      } on BackendException catch (error) {
        expect(error.code, 'INSECURE_TRANSPORT');
        expect(error.httpsUrl, 'https://agent.example.com');
      }
    },
  );
}

class _SetupClient extends MockClient {
  _SetupClient(super.handler, this.onClose);
  final void Function() onClose;
  @override
  void close() {
    super.close();
    onClose();
  }
}
