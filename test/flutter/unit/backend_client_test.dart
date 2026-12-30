import 'dart:convert';
import 'dart:typed_data';

import 'package:flutter_test/flutter_test.dart';
import 'package:neoagent_flutter/src/backend_client.dart';
import 'package:neoagent_flutter/src/network/app_http_client.dart';

class FakeHttpClient implements AppHttpClient {
  Uri? lastUri;
  Object? lastBody;

  /// Answers the next GETs in place of the usual reply.
  HttpResponseData? file;
  String? _sessionCookie;

  @override
  String? get sessionCookie => _sessionCookie;

  @override
  void clearSession() {
    _sessionCookie = null;
  }

  @override
  Future<void> close() async {}

  @override
  Future<HttpResponseData> delete(
    Uri uri, {
    Map<String, String>? headers,
    Object? body,
  }) async {
    lastUri = uri;
    return _json(<String, dynamic>{'success': true});
  }

  @override
  Future<HttpResponseData> get(Uri uri, {Map<String, String>? headers}) async {
    lastUri = uri;
    return file ?? _json(<String, dynamic>{'ok': true});
  }

  @override
  Future<HttpResponseData> post(
    Uri uri, {
    Map<String, String>? headers,
    Object? body,
  }) async {
    lastUri = uri;
    lastBody = body;
    return _json(<String, dynamic>{'ok': true});
  }

  @override
  Future<HttpResponseData> patch(
    Uri uri, {
    Map<String, String>? headers,
    Object? body,
  }) async {
    lastUri = uri;
    lastBody = body;
    return _json(<String, dynamic>{'ok': true});
  }

  @override
  Future<HttpResponseData> postMultipart(
    Uri uri, {
    Map<String, String>? headers,
    required String fieldName,
    required String filename,
    required Uint8List bytes,
  }) async {
    lastUri = uri;
    return _json(<String, dynamic>{'ok': true});
  }

  @override
  Future<HttpResponseData> put(
    Uri uri, {
    Map<String, String>? headers,
    Object? body,
  }) async {
    lastUri = uri;
    lastBody = body;
    return _json(<String, dynamic>{'ok': true});
  }

  @override
  void restoreSession(String? sessionCookie) {
    _sessionCookie = sessionCookie;
  }

  HttpResponseData _json(Map<String, dynamic> value) {
    final body = jsonEncode(value);
    return HttpResponseData(
      statusCode: 200,
      body: body,
      bodyBytes: Uint8List.fromList(utf8.encode(body)),
      headers: const <String, String>{'content-type': 'application/json'},
    );
  }
}

void main() {
  test('a downloaded file keeps its name', () async {
    final fake = FakeHttpClient();
    final client = BackendClient(httpClient: fake);
    Future<String> named(String? disposition) async {
      fake.file = HttpResponseData(
        statusCode: 200,
        body: '',
        bodyBytes: Uint8List.fromList(<int>[1, 2]),
        headers: <String, String>{'content-disposition': ?disposition},
      );
      final file = await client.fetchFile(
        'https://neo.test',
        '/canvas/c/export/stl',
        fallbackName: 'canvas.stl',
      );
      expect(file.bytes, <int>[1, 2]);
      return file.filename;
    }

    expect(await named('attachment; filename="Desk tray.stl"'), 'Desk tray.stl');
    expect(
      await named("attachment; filename*=utf-8''Brief%C3%B6ffner.stl"),
      'Brieföffner.stl',
    );
    expect(await named(null), 'canvas.stl');
  });

  test('BackendClient appends encoded agentId query values', () async {
    final fake = FakeHttpClient();
    final client = BackendClient(httpClient: fake);

    await client.fetchRuns('https://neo.test', agentId: 'agent one/two');
    expect(
      fake.lastUri.toString(),
      'https://neo.test/api/agents?limit=20&agentId=agent+one%2Ftwo',
    );

    await client.fetchSettings('https://neo.test', agentId: '   ');
    expect(fake.lastUri.toString(), 'https://neo.test/api/settings');
  });

  test(
    'BackendClient sends user-facing integration test and Bitwarden login requests',
    () async {
      final fake = FakeHttpClient();
      final client = BackendClient(httpClient: fake);

      await client.testOfficialIntegration(
        'https://neo.test',
        'google_workspace',
        connectionId: 42,
        agentId: 'main agent',
      );
      expect(
        fake.lastUri.toString(),
        'https://neo.test/api/integrations/google_workspace/test',
      );
      expect(jsonDecode(fake.lastBody! as String), <String, dynamic>{
        'connectionId': 42,
        'agentId': 'main agent',
      });

      await client.unlockBitwarden(
        'https://neo.test',
        masterPassword: 'master-password',
        persistSession: true,
        twoStepMethod: '0',
        twoStepCode: '123456',
        agentId: 'main agent',
      );
      expect(
        fake.lastUri.toString(),
        'https://neo.test/api/integrations/bitwarden/unlock',
      );
      expect(jsonDecode(fake.lastBody! as String), <String, dynamic>{
        'masterPassword': 'master-password',
        'persistSession': true,
        'twoStepMethod': '0',
        'twoStepCode': '123456',
        'agentId': 'main agent',
      });
    },
  );
}
