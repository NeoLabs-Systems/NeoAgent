import 'dart:async';
import 'dart:convert';
import 'dart:typed_data';

import 'package:flutter/foundation.dart' show kIsWeb;
import 'package:http/http.dart' as http;
import 'package:neolabs_flutter/neolabs_flutter.dart'
    show
        NeoAccountApi,
        NeoAccountTransport,
        NeoAuthClient,
        NeoDownload,
        QrChallengeAction;

import 'diagnostics_logger.dart';
import 'network/app_http_client.dart';
import 'network/app_http_client_factory.dart';
import 'package:neoagent_flutter/src/l10n/app_language.dart';

class BackendClient {
  BackendClient({
    AppHttpClient? httpClient,
    http.Client Function()? createProbeClient,
  }) : _httpClient = httpClient ?? createAppHttpClient(),
       _createProbeClient = createProbeClient ?? http.Client.new;

  static const Duration _requestTimeout = Duration(seconds: 120);

  final AppHttpClient _httpClient;
  final http.Client Function() _createProbeClient;
  NeoAuthClient get _auth => NeoAuthClient(postMap);

  /// Called when a signed-in request comes back 401 outside `/api/auth/*`,
  /// meaning the server no longer knows this session.
  void Function()? onSessionExpired;

  void _log(
    String event, {
    Map<String, Object?> data = const <String, Object?>{},
    Object? error,
    StackTrace? stackTrace,
  }) {
    AppDiagnostics.log(
      'backend.client',
      event,
      data: data,
      error: error,
      stackTrace: stackTrace,
    );
  }

  String? get sessionCookie => _httpClient.sessionCookie;

  void restoreSessionCookie(String? sessionCookie) {
    _httpClient.restoreSession(sessionCookie);
  }

  void clearSessionCookie() {
    _httpClient.clearSession();
  }

  String? _normalizedAgentId(String? agentId) {
    final normalized = agentId?.trim() ?? '';
    return normalized.isEmpty ? null : normalized;
  }

  String _agentQuery(String? agentId) {
    final normalized = _normalizedAgentId(agentId);
    if (normalized == null) return '';
    return 'agentId=${Uri.encodeQueryComponent(normalized)}';
  }

  String _withAgentQuery(String path, String? agentId) {
    final query = _agentQuery(agentId);
    if (query.isEmpty) return path;
    return path.contains('?') ? '$path&$query' : '$path?$query';
  }

  Map<String, dynamic> _withAgentId(
    Map<String, dynamic> payload,
    String? agentId,
  ) {
    final normalized = _normalizedAgentId(agentId);
    if (normalized == null) return payload;
    return <String, dynamic>{...payload, 'agentId': normalized};
  }

  Future<Map<String, dynamic>> _saveByOptionalId(
    String baseUrl,
    String path,
    int? id,
    Map<String, dynamic> payload,
  ) async {
    if (id == null) {
      return postMap(baseUrl, path, payload);
    }
    return putMap(baseUrl, '$path/$id', payload);
  }

  Future<Map<String, dynamic>> _postEmpty(String baseUrl, String path) {
    return postMap(baseUrl, path, const <String, dynamic>{});
  }

  Future<Map<String, dynamic>> getAuthStatus(String baseUrl) async {
    return getMap(baseUrl, '/api/auth/status', allowUnauthorized: true);
  }

  /// Confirms [baseUrl] is a NeoAgent server before the app commits to it.
  ///
  /// Only a JSON auth status carrying `hasUser` counts: a web page, a proxy
  /// login wall (401) or any other JSON API is rejected with
  /// [BackendException.notNeoAgentServer].
  Future<Map<String, dynamic>> probeServer(String baseUrl) async {
    final uri = _resolveUri(baseUrl, '/api/auth/status');
    if ((uri.scheme != 'http' && uri.scheme != 'https') ||
        uri.host.isEmpty ||
        uri.userInfo.isNotEmpty) {
      throw _notNeoAgentServer();
    }
    // Setup is independent of the account transport, also when a check fails.
    final client = _createProbeClient();
    late final HttpResponseData response;
    try {
      response = await _awaitResponse(
        'GET',
        uri,
        client
            .get(uri)
            .then(
              (r) => HttpResponseData(
                statusCode: r.statusCode,
                body: r.body,
                bodyBytes: r.bodyBytes,
                headers: r.headers,
              ),
            ),
        allowUnauthorized: true,
      );
    } finally {
      client.close();
    }
    if (response.statusCode >= 500) {
      _throwIfError(response);
    }
    if (response.statusCode >= 300) {
      final code = _errorCode(response.body);
      if (code != null) {
        _throwIfError(response);
      }
      throw _notNeoAgentServer();
    }
    final decoded = _decodeJson(response.body);
    if (decoded is! Map || !decoded.containsKey('hasUser')) {
      throw _notNeoAgentServer();
    }
    return Map<String, dynamic>.from(decoded);
  }

  BackendException _notNeoAgentServer() => BackendException(
    appStrings.authNotANeoagentServer,
    code: BackendException.notNeoAgentServer,
  );

  String? _errorCode(String body) {
    try {
      final decoded = jsonDecode(body);
      return decoded is Map ? decoded['code']?.toString() : null;
    } on FormatException {
      return null;
    }
  }

  Future<Map<String, dynamic>> getSetupHandshake(String baseUrl) async {
    return getMap(baseUrl, '/api/setup/handshake', allowUnauthorized: true);
  }

  Future<Map<String, dynamic>> exchangeSetupClaim({
    required String baseUrl,
    required String token,
  }) async {
    return postMap(baseUrl, '/api/setup/claim', <String, dynamic>{
      'token': token,
    }, allowUnauthorized: true);
  }

  Future<Map<String, dynamic>> getSetupStatus(String baseUrl) async {
    return getMap(baseUrl, '/api/setup/status');
  }

  Future<Map<String, dynamic>?> getCurrentUser(String baseUrl) async {
    final response = await _request(
      'GET',
      _resolveUri(baseUrl, '/api/auth/me'),
      allowUnauthorized: true,
    );
    if (response.statusCode == 401) {
      return null;
    }
    _throwIfError(response);
    return _asMap(_decodeJson(response.body));
  }

  Future<Map<String, dynamic>> login({
    required String baseUrl,
    required String username,
    required String password,
  }) async {
    return _auth.login(baseUrl, username, password);
  }

  Future<Map<String, dynamic>> register({
    required String baseUrl,
    required String username,
    required String email,
    required String password,
    String? signupKey,
  }) async {
    return _auth.register(
      baseUrl,
      username,
      email,
      password,
      signupKey: signupKey,
    );
  }

  /// Confirms a sign-up key can still be redeemed, without spending it.
  Future<Map<String, dynamic>> checkSignupKey({
    required String baseUrl,
    required String key,
  }) async {
    return postMap(baseUrl, '/api/auth/signup-key/check', <String, dynamic>{
      'key': key,
    });
  }

  Future<Map<String, dynamic>> beginProviderAuth({
    required String baseUrl,
    required String provider,
    required String mode,
    String? signupKey,
  }) async {
    return postMap(
      baseUrl,
      '/api/auth/providers/$provider/begin',
      <String, dynamic>{
        'mode': mode,
        if (signupKey != null) 'signupKey': signupKey,
      },
      allowUnauthorized: mode != 'link',
    );
  }

  Future<Map<String, dynamic>> completeProviderAuth({
    required String baseUrl,
    required String state,
  }) async {
    return getMap(
      baseUrl,
      '/api/auth/providers/complete?state=${Uri.encodeQueryComponent(state)}',
      allowUnauthorized: true,
    );
  }

  Future<Map<String, dynamic>> finishProviderRegistration({
    required String baseUrl,
    required String state,
    required String username,
  }) => postMap(baseUrl, '/api/auth/providers/register', <String, dynamic>{
    'state': state,
    'username': username,
  }, allowUnauthorized: true);

  Future<Map<String, dynamic>> completeTwoFactorLogin({
    required String baseUrl,
    required String code,
  }) async {
    return postMap(baseUrl, '/api/auth/login/2fa', <String, dynamic>{
      'code': code,
    });
  }

  Future<Map<String, dynamic>> beginSecurityKeyLogin({
    required String baseUrl,
    String? username,
  }) async {
    return postMap(
      baseUrl,
      '/api/auth/webauthn/login/options',
      <String, dynamic>{
        if (username != null && username.isNotEmpty) 'username': username,
      },
      allowUnauthorized: true,
    );
  }

  Future<Map<String, dynamic>> completeSecurityKeyLogin({
    required String baseUrl,
    required Map<String, dynamic> response,
  }) async {
    return postMap(
      baseUrl,
      '/api/auth/webauthn/login/verify',
      <String, dynamic>{'response': response},
      allowUnauthorized: true,
    );
  }

  Future<Map<String, dynamic>> beginSecurityKeyRegistration(
    String baseUrl,
  ) async {
    return postMap(
      baseUrl,
      '/api/account/security-keys/register/options',
      const <String, dynamic>{},
    );
  }

  Future<Map<String, dynamic>> completeSecurityKeyRegistration({
    required String baseUrl,
    required Map<String, dynamic> response,
    required String label,
  }) async {
    return postMap(
      baseUrl,
      '/api/account/security-keys/register/verify',
      <String, dynamic>{'response': response, 'label': label},
    );
  }

  Future<Map<String, dynamic>> renameSecurityKey({
    required String baseUrl,
    required int id,
    required String label,
  }) async {
    return putMap(baseUrl, '/api/account/security-keys/$id', <String, dynamic>{
      'label': label,
    });
  }

  Future<Map<String, dynamic>> deleteSecurityKey({
    required String baseUrl,
    required int id,
  }) async {
    return deleteMap(baseUrl, '/api/account/security-keys/$id');
  }

  Future<Map<String, dynamic>> requestPasswordReset({
    required String baseUrl,
    required String account,
  }) async {
    return _auth.forgotPassword(baseUrl, account);
  }

  Future<Map<String, dynamic>> createQrLoginChallenge({
    required String baseUrl,
    required Map<String, dynamic> requestMetadata,
  }) async {
    return _auth.createQrChallenge(baseUrl, requestMetadata);
  }

  /// With [knownStatus], the server holds the request until the status
  /// differs from it (at most about 25 seconds).
  Future<Map<String, dynamic>> getQrLoginChallengeStatus({
    required String baseUrl,
    required String challengeId,
    required String pollToken,
    String? knownStatus,
  }) async {
    return _auth.qrChallengeAction(
      baseUrl,
      challengeId,
      pollToken,
      QrChallengeAction.status,
      knownStatus: knownStatus,
    );
  }

  Future<Map<String, dynamic>> cancelQrLoginChallenge({
    required String baseUrl,
    required String challengeId,
    required String pollToken,
  }) async {
    return _auth.qrChallengeAction(
      baseUrl,
      challengeId,
      pollToken,
      QrChallengeAction.cancel,
    );
  }

  Future<Map<String, dynamic>> claimQrLoginChallenge({
    required String baseUrl,
    required String challengeId,
    required String pollToken,
  }) async {
    return _auth.qrChallengeAction(
      baseUrl,
      challengeId,
      pollToken,
      QrChallengeAction.claim,
    );
  }

  /// QR pairing: a code this signed-in screen shows for a phone to redeem.
  Future<Map<String, dynamic>> startPairing(String baseUrl) async {
    return _auth.startPairing(baseUrl);
  }

  Future<Map<String, dynamic>> pairingStatus(
    String baseUrl,
    String code,
  ) async {
    return getMap(baseUrl, '/api/account/pairing/${Uri.encodeComponent(code)}');
  }

  /// Signs this device in with a code another, signed-in screen showed.
  Future<Map<String, dynamic>> redeemPairing({
    required String baseUrl,
    required String code,
    required String deviceName,
  }) async {
    return _auth.redeemPairing(baseUrl, code, deviceName);
  }

  Future<void> logout(String baseUrl) async {
    try {
      await postMap(
        baseUrl,
        '/api/auth/logout',
        const <String, dynamic>{},
        allowUnauthorized: true,
      );
    } finally {
      _httpClient.clearSession();
    }
  }

  Future<Map<String, dynamic>> completeOnboarding(String baseUrl) async {
    return postMap(
      baseUrl,
      '/api/auth/onboarding/complete',
      const <String, dynamic>{},
    );
  }

  Future<Map<String, dynamic>> fetchAgentProfiles(String baseUrl) async {
    return getMap(baseUrl, '/api/agent-profiles');
  }

  Future<Map<String, dynamic>> fetchAccount(String baseUrl) async {
    return getMap(baseUrl, '/api/account');
  }

  Future<Map<String, dynamic>> fetchAccountUsage(String baseUrl) async {
    return getMap(baseUrl, '/api/account/usage');
  }

  /// The shared account routes on [baseUrl]: data export, account deletion,
  /// email change and sessions.
  NeoAccountApi accountApi(String baseUrl) =>
      NeoAccountApi(_AccountTransport(this, baseUrl));

  /// An account route. A refused password or 2FA code (a 401 with a code)
  /// is not a lost session; only a bare 401 is.
  Future<HttpResponseData> _accountCall(
    String method,
    String baseUrl,
    String path,
    Map<String, dynamic>? body,
  ) async {
    final response = await _request(
      method,
      _resolveUri(baseUrl, path),
      body: body,
      allowUnauthorized: true,
    );
    if (response.statusCode == 401 && _errorCode(response.body) == null) {
      onSessionExpired?.call();
    }
    _throwIfError(response);
    return response;
  }

  Future<Map<String, dynamic>> updateAccountPassword({
    required String baseUrl,
    required String currentPassword,
    required String newPassword,
  }) async {
    return putMap(baseUrl, '/api/account/password', <String, dynamic>{
      'currentPassword': currentPassword,
      'newPassword': newPassword,
    });
  }

  Future<Map<String, dynamic>> updateDataSharing({
    required String baseUrl,
    required bool enabled,
    Map<String, dynamic>? client,
  }) async {
    return putMap(baseUrl, '/api/account/data-sharing', <String, dynamic>{
      'enabled': enabled,
      if (client != null) 'client': client,
    });
  }

  Future<Map<String, dynamic>> reportDataSharingClient({
    required String baseUrl,
    required Map<String, dynamic> client,
  }) async {
    return putMap(
      baseUrl,
      '/api/account/data-sharing/client',
      <String, dynamic>{'client': client},
    );
  }

  Future<Map<String, dynamic>> updateAccountDisplayName({
    required String baseUrl,
    required String displayName,
  }) async {
    return putMap(baseUrl, '/api/account/display-name', <String, dynamic>{
      'displayName': displayName,
    });
  }

  Future<Map<String, dynamic>> beginTwoFactorSetup({
    required String baseUrl,
    required String currentPassword,
  }) async {
    return postMap(baseUrl, '/api/account/2fa/setup', <String, dynamic>{
      'currentPassword': currentPassword,
    });
  }

  Future<Map<String, dynamic>> enableTwoFactor({
    required String baseUrl,
    required String code,
  }) async {
    return postMap(baseUrl, '/api/account/2fa/enable', <String, dynamic>{
      'code': code,
    });
  }

  Future<Map<String, dynamic>> disableTwoFactor({
    required String baseUrl,
    required String currentPassword,
    required String code,
  }) async {
    return postMap(baseUrl, '/api/account/2fa/disable', <String, dynamic>{
      'currentPassword': currentPassword,
      'code': code,
    });
  }

  Future<Map<String, dynamic>> regenerateRecoveryCodes({
    required String baseUrl,
    required String currentPassword,
    required String code,
  }) async {
    return postMap(
      baseUrl,
      '/api/account/2fa/recovery-codes',
      <String, dynamic>{'currentPassword': currentPassword, 'code': code},
    );
  }

  Future<Map<String, dynamic>> resolveQrLoginChallenge({
    required String baseUrl,
    required String challengeId,
    required String secret,
    required Map<String, dynamic> scannerMetadata,
  }) async {
    return _auth.resolveQr(baseUrl, challengeId, secret, scannerMetadata);
  }

  Future<Map<String, dynamic>> declineQrLoginChallenge({
    required String baseUrl,
    required String challengeId,
    required String secret,
  }) async {
    return _auth.declineQr(baseUrl, challengeId, secret);
  }

  Future<Map<String, dynamic>> approveQrLoginChallenge({
    required String baseUrl,
    required String challengeId,
    required String secret,
    required Map<String, dynamic> approvalMetadata,
  }) async {
    return _auth.approveQr(baseUrl, challengeId, secret, approvalMetadata);
  }

  Future<Map<String, dynamic>> unlinkAccountProvider({
    required String baseUrl,
    required int providerLinkId,
  }) async {
    return deleteMap(baseUrl, '/api/account/providers/$providerLinkId');
  }

  // ── Delegation (managed / managing accounts) ─────────────────────────────

  Future<Map<String, dynamic>> fetchDelegation(String baseUrl) async {
    return getMap(baseUrl, '/api/delegation');
  }

  Future<Map<String, dynamic>> createDelegationInvite(
    String baseUrl, {
    required String label,
    required List<String> permissions,
    required int? expiresInHours,
    required bool singleUse,
  }) async {
    return postMap(baseUrl, '/api/delegation/invites', <String, dynamic>{
      'label': label,
      'permissions': permissions,
      'expiresInHours': expiresInHours,
      'maxUses': singleUse ? 1 : null,
    });
  }

  Future<Map<String, dynamic>> revokeDelegationInvite(
    String baseUrl,
    String inviteId,
  ) async {
    return deleteMap(
      baseUrl,
      '/api/delegation/invites/${Uri.encodeComponent(inviteId)}',
    );
  }

  Future<Map<String, dynamic>> previewDelegationInvite(
    String baseUrl,
    String link,
  ) async {
    return postMap(
      baseUrl,
      '/api/delegation/invites/preview',
      <String, dynamic>{'link': link},
    );
  }

  Future<Map<String, dynamic>> redeemDelegationInvite(
    String baseUrl,
    String link,
  ) async {
    return postMap(baseUrl, '/api/delegation/invites/redeem', <String, dynamic>{
      'link': link,
    });
  }

  Future<Map<String, dynamic>> leaveDelegation(String baseUrl) async {
    return postMap(baseUrl, '/api/delegation/leave', const <String, dynamic>{});
  }

  Future<Map<String, dynamic>> releaseManagedAccount(
    String baseUrl,
    int userId,
  ) async {
    return deleteMap(baseUrl, '/api/delegation/managing/$userId');
  }

  Future<Map<String, dynamic>> setManagedPermission(
    String baseUrl, {
    required int userId,
    required String permission,
    required bool allowed,
  }) async {
    return putMap(
      baseUrl,
      '/api/delegation/managing/$userId/permissions',
      <String, dynamic>{'permission': permission, 'allowed': allowed},
    );
  }

  Future<Map<String, dynamic>> fetchAccessAudit(
    String baseUrl, {
    int limit = 100,
  }) async {
    return getMap(baseUrl, '/api/delegation/audit?limit=$limit');
  }

  // ── Admin console (admin accounts only) ──────────────────────────────────

  Future<Map<String, dynamic>> fetchAdminVersion(String baseUrl) async {
    return getMap(baseUrl, '/api/admin/version');
  }

  Future<Map<String, dynamic>> fetchAdminUpdate(String baseUrl) async {
    return getMap(baseUrl, '/api/admin/update');
  }

  Future<Map<String, dynamic>> checkAdminUpdate(String baseUrl) async {
    return _postEmpty(baseUrl, '/api/admin/update/check');
  }

  Future<Map<String, dynamic>> startAdminUpdate(String baseUrl) async {
    return _postEmpty(baseUrl, '/api/admin/update');
  }

  Future<Map<String, dynamic>> setAdminUpdateChannel(
    String baseUrl,
    String channel,
  ) async {
    return putMap(baseUrl, '/api/admin/update/channel', <String, dynamic>{
      'channel': channel,
    });
  }

  Future<Map<String, dynamic>> fetchAdminHealth(String baseUrl) async {
    return getMap(baseUrl, '/api/admin/health');
  }

  Future<Map<String, dynamic>> fetchAdminLogs(String baseUrl) async {
    return getMap(baseUrl, '/api/admin/logs');
  }

  Future<Map<String, dynamic>> fetchAdminAnalytics(
    String baseUrl, {
    required int rangeDays,
  }) async {
    return getMap(baseUrl, '/api/admin/analytics?range=$rangeDays');
  }

  Future<Map<String, dynamic>> fetchAdminUsers(
    String baseUrl, {
    String query = '',
  }) async {
    final trimmed = query.trim();
    final suffix = trimmed.isEmpty
        ? ''
        : '?q=${Uri.encodeQueryComponent(trimmed)}';
    return getMap(baseUrl, '/api/admin/users$suffix');
  }

  Future<Map<String, dynamic>> createAdminUser(
    String baseUrl, {
    required String username,
    String email = '',
    String displayName = '',
    bool isAdmin = false,
    String? password,
  }) async {
    return postMap(baseUrl, '/api/admin/users', <String, dynamic>{
      'username': username,
      if (email.isNotEmpty) 'email': email,
      if (displayName.isNotEmpty) 'displayName': displayName,
      'isAdmin': isAdmin,
      if (password != null && password.isNotEmpty) 'password': password,
    });
  }

  Future<Map<String, dynamic>> deleteAdminUser(
    String baseUrl,
    int userId,
  ) async {
    return deleteMap(baseUrl, '/api/admin/users/$userId');
  }

  Future<Map<String, dynamic>> revokeAdminUserSessions(
    String baseUrl,
    int userId,
  ) async {
    return deleteMap(baseUrl, '/api/admin/users/$userId/sessions');
  }

  Future<Map<String, dynamic>> resetAdminUserPassword(
    String baseUrl,
    int userId, {
    String? password,
    bool? mustChangePassword,
  }) async {
    return postMap(
      baseUrl,
      '/api/admin/users/$userId/password',
      <String, dynamic>{
        if (password != null && password.isNotEmpty) 'password': password,
        if (mustChangePassword != null) 'mustChangePassword': mustChangePassword,
      },
    );
  }

  Future<Map<String, dynamic>> createAdminLoginLink(
    String baseUrl,
    int userId,
  ) async {
    return postMap(
      baseUrl,
      '/api/admin/users/$userId/login-link',
      const <String, dynamic>{},
    );
  }

  Future<Map<String, dynamic>> redeemLoginLink(
    String baseUrl,
    String token,
  ) async {
    return postMap(
      baseUrl,
      '/api/auth/login-link',
      <String, dynamic>{'token': token},
      allowUnauthorized: true,
    );
  }

  Future<Map<String, dynamic>> fetchAdminUserRateLimits(
    String baseUrl,
    int userId,
  ) async {
    return getMap(baseUrl, '/api/admin/users/$userId/rate-limits');
  }

  Future<Map<String, dynamic>> saveAdminUserRateLimits(
    String baseUrl, {
    required int userId,
    required int? fourHour,
    required int? weekly,
  }) async {
    return putMap(
      baseUrl,
      '/api/admin/users/$userId/rate-limits',
      <String, dynamic>{'rate_limit_4h': fourHour, 'rate_limit_weekly': weekly},
    );
  }

  Future<Map<String, dynamic>> fetchAdminUserModelGrants(
    String baseUrl,
    int userId,
  ) async {
    return getMap(baseUrl, '/api/admin/users/$userId/allowed-models');
  }

  /// Replaces the models granted to one account; an empty list clears them.
  Future<Map<String, dynamic>> saveAdminUserModelGrants(
    String baseUrl, {
    required int userId,
    required List<String> modelIds,
  }) async {
    return putMap(
      baseUrl,
      '/api/admin/users/$userId/allowed-models',
      <String, dynamic>{'modelIds': modelIds},
    );
  }

  Future<Map<String, dynamic>> fetchAdminDefaultRateLimits(
    String baseUrl,
  ) async {
    return getMap(baseUrl, '/api/admin/config/rate-limits');
  }

  Future<Map<String, dynamic>> saveAdminDefaultRateLimits(
    String baseUrl, {
    required int? fourHour,
    required int? weekly,
  }) async {
    return putMap(baseUrl, '/api/admin/config/rate-limits', <String, dynamic>{
      'rate_limit_4h': fourHour,
      'rate_limit_weekly': weekly,
    });
  }

  Future<Map<String, dynamic>> runAdminSql(String baseUrl, String query) async {
    return postMap(baseUrl, '/api/admin/sql', <String, dynamic>{
      'query': query,
    });
  }

  Future<Map<String, dynamic>> fetchAdminMessaging(String baseUrl) async {
    return getMap(baseUrl, '/api/admin/messaging');
  }

  Future<Map<String, dynamic>> saveAdminMessaging(
    String baseUrl,
    String platform,
    Map<String, dynamic> changes,
  ) async {
    return putMap(baseUrl, '/api/admin/messaging/$platform', changes);
  }

  Future<Map<String, dynamic>> removeAdminMessaging(
    String baseUrl,
    String platform,
  ) async {
    return deleteMap(baseUrl, '/api/admin/messaging/$platform');
  }

  Future<Map<String, dynamic>> fetchAdminAccess(String baseUrl) async {
    return getMap(baseUrl, '/api/admin/access');
  }

  Future<Map<String, dynamic>> setAdminSignupKeyRequired(
    String baseUrl,
    bool required,
  ) async {
    return putMap(baseUrl, '/api/admin/access/signup', <String, dynamic>{
      'keyRequired': required,
    });
  }

  Future<Map<String, dynamic>> fetchAdminSignupKeys(String baseUrl) async {
    return getMap(baseUrl, '/api/admin/signup-keys');
  }

  Future<Map<String, dynamic>> createAdminSignupKeys(
    String baseUrl, {
    required int count,
    required String label,
  }) async {
    return postMap(baseUrl, '/api/admin/signup-keys', <String, dynamic>{
      'count': count,
      'label': label,
    });
  }

  Future<Map<String, dynamic>> revokeAdminSignupKey(
    String baseUrl,
    int id,
  ) async {
    return deleteMap(baseUrl, '/api/admin/signup-keys/$id');
  }

  Future<Map<String, dynamic>> fetchAdminProviders(String baseUrl) async {
    return getMap(baseUrl, '/api/admin/providers');
  }

  Future<Map<String, dynamic>> saveAdminProvider(
    String baseUrl, {
    required String key,
    required String value,
  }) async {
    return putMap(baseUrl, '/api/admin/providers', <String, dynamic>{
      'key': key,
      'value': value,
    });
  }

  Future<Map<String, dynamic>> fetchAdminModels(String baseUrl) async {
    return getMap(baseUrl, '/api/admin/models');
  }

  Future<Map<String, dynamic>> saveAdminDisabledModels(
    String baseUrl,
    List<String> disabledModels, {
    required bool autoEnableNewModels,
  }) async {
    return putMap(baseUrl, '/api/admin/models/config', <String, dynamic>{
      'disabledModels': disabledModels,
      'autoEnableNewModels': autoEnableNewModels,
    });
  }

  /// [section] is one of `general`, `vm`, `integrations`, `email` (the
  /// `/api/admin/config/<section>` endpoints).
  Future<Map<String, dynamic>> fetchAdminConfig(
    String baseUrl,
    String section,
  ) async {
    return getMap(baseUrl, '/api/admin/config/$section');
  }

  /// The server NeoRouter's mailboxes that service email may send from:
  /// `{connected, mailboxes: [{id, name, emailAddress, displayName}]}`.
  Future<Map<String, dynamic>> fetchAdminEmailMailboxes(String baseUrl) async {
    return getMap(baseUrl, '/api/admin/config/email/neorouter-mailboxes');
  }

  Future<Map<String, dynamic>> saveAdminConfig(
    String baseUrl,
    String section,
    Map<String, dynamic> payload,
  ) async {
    return putMap(baseUrl, '/api/admin/config/$section', payload);
  }

  // ── Agent profiles ────────────────────────────────────────────────────────

  Future<Map<String, dynamic>> createAgentProfile(
    String baseUrl,
    Map<String, dynamic> payload,
  ) async {
    return postMap(baseUrl, '/api/agent-profiles', payload);
  }

  Future<Map<String, dynamic>> updateAgentProfile(
    String baseUrl,
    String id,
    Map<String, dynamic> payload,
  ) async {
    return putMap(baseUrl, '/api/agent-profiles/$id', payload);
  }

  Future<Map<String, dynamic>> setDefaultAgentProfile(
    String baseUrl,
    String id,
  ) async {
    return postMap(baseUrl, '/api/agent-profiles/$id/default', const {});
  }

  Future<void> archiveAgentProfile(String baseUrl, String id) async {
    await deleteMap(baseUrl, '/api/agent-profiles/$id');
  }

  Future<Map<String, dynamic>> fetchAgentTasks(String baseUrl) async {
    return getMap(baseUrl, '/api/agent-profiles/tasks');
  }

  Future<Map<String, dynamic>> cancelAgentTask(
    String baseUrl,
    String id,
  ) async {
    return postMap(baseUrl, '/api/agent-profiles/tasks/$id/cancel', const {});
  }

  Future<Map<String, dynamic>> fetchChatHistory(
    String baseUrl, {
    String? agentId,
    int limit = 40,
    String? conversationId,
    String? beforeCreatedAt,
    String? beforeSource,
    String? beforeId,
  }) async {
    final params = <String>[
      'limit=$limit',
      if (conversationId != null && conversationId.isNotEmpty)
        'conversationId=${Uri.encodeQueryComponent(conversationId)}',
      if (beforeCreatedAt != null && beforeCreatedAt.trim().isNotEmpty)
        'beforeCreatedAt=${Uri.encodeQueryComponent(beforeCreatedAt.trim())}',
      if (beforeSource != null && beforeSource.trim().isNotEmpty)
        'beforeSource=${Uri.encodeQueryComponent(beforeSource.trim())}',
      if (beforeId != null && beforeId.trim().isNotEmpty)
        'beforeId=${Uri.encodeQueryComponent(beforeId.trim())}',
    ];
    return getMap(
      baseUrl,
      _withAgentQuery('/api/agents/chat-history?${params.join('&')}', agentId),
    );
  }

  Future<Map<String, dynamic>> runTask(
    String baseUrl,
    String task, {
    String? agentId,
    String? conversationId,
    String? originDeviceId,
    List<String> attachmentIds = const <String>[],
  }) async {
    return postMap(baseUrl, '/api/agents', <String, dynamic>{
      'task': task,
      'options': <String, dynamic>{
        if (agentId != null && agentId.trim().isNotEmpty)
          'agentId': agentId.trim(),
        if (conversationId != null && conversationId.isNotEmpty)
          'conversationId': conversationId,
        if (originDeviceId != null && originDeviceId.trim().isNotEmpty)
          'originDeviceId': originDeviceId.trim(),
        if (attachmentIds.isNotEmpty) 'attachmentIds': attachmentIds,
      },
    });
  }

  /// Uploads a file to send with a message, which names it by its id.
  Future<Map<String, dynamic>> uploadAttachment(
    String baseUrl, {
    required String filename,
    required Uint8List bytes,
  }) async {
    final response = await _httpClient.postMultipart(
      _resolveUri(baseUrl, '/api/attachments'),
      fieldName: 'file',
      filename: filename,
      bytes: bytes,
    );
    _throwIfError(response);
    return _asMap(_decodeJson(response.body));
  }

  Future<Map<String, dynamic>> fetchSettings(
    String baseUrl, {
    String? agentId,
  }) async {
    return getMap(baseUrl, _withAgentQuery('/api/settings', agentId));
  }

  Future<Map<String, dynamic>> fetchSupportedModels(
    String baseUrl, {
    String? agentId,
  }) async {
    return getMap(
      baseUrl,
      _withAgentQuery('/api/settings/meta/models', agentId),
    );
  }

  Future<Map<String, dynamic>> fetchSystemOneModels(
    String baseUrl, {
    String? agentId,
  }) async {
    return getMap(
      baseUrl,
      _withAgentQuery('/api/settings/meta/system-one-models', agentId),
    );
  }

  Future<Map<String, dynamic>> fetchAiProviders(
    String baseUrl, {
    String? agentId,
  }) async {
    return getMap(
      baseUrl,
      _withAgentQuery('/api/settings/meta/ai-providers', agentId),
    );
  }

  Future<Map<String, dynamic>> saveSettings(
    String baseUrl,
    Map<String, dynamic> payload, {
    String? agentId,
  }) async {
    return putMap(baseUrl, '/api/settings', _withAgentId(payload, agentId));
  }

  Future<Map<String, dynamic>> fetchByokProviders(
    String baseUrl, {
    String? agentId,
  }) async {
    return getMap(baseUrl, _withAgentQuery('/api/settings/byok', agentId));
  }

  Future<Map<String, dynamic>> saveByokProvider(
    String baseUrl,
    String providerId, {
    required String apiKey,
    String? baseUrlOverride,
    String? label,
    String? apiMode,
    int? contextWindow,
    String? agentId,
  }) async {
    final payload = <String, dynamic>{'apiKey': apiKey};
    if (baseUrlOverride != null) payload['baseUrl'] = baseUrlOverride;
    if (label != null) payload['label'] = label;
    if (apiMode != null) payload['apiMode'] = apiMode;
    if (contextWindow != null) payload['contextWindow'] = contextWindow;
    return putMap(
      baseUrl,
      _withAgentQuery('/api/settings/byok/$providerId', agentId),
      _withAgentId(payload, agentId),
    );
  }

  Future<Map<String, dynamic>> clearByokProvider(
    String baseUrl,
    String providerId, {
    String? agentId,
  }) async {
    return deleteMap(
      baseUrl,
      _withAgentQuery('/api/settings/byok/$providerId', agentId),
    );
  }

  Future<Map<String, dynamic>> testByokProvider(
    String baseUrl,
    String providerId, {
    String? apiKey,
    String? baseUrlOverride,
    String? apiMode,
    String? agentId,
  }) async {
    final payload = <String, dynamic>{};
    if (apiKey != null) payload['apiKey'] = apiKey;
    if (baseUrlOverride != null) payload['baseUrl'] = baseUrlOverride;
    if (apiMode != null) payload['apiMode'] = apiMode;
    return postMap(
      baseUrl,
      _withAgentQuery('/api/settings/byok/$providerId/test', agentId),
      _withAgentId(payload, agentId),
    );
  }

  // "Connect NeoRouter": scope is 'server' (admins) or 'user'.
  Future<Map<String, dynamic>> fetchNeoRouter(
    String baseUrl, {
    String? agentId,
  }) => getMap(baseUrl, _withAgentQuery('/api/neorouter', agentId));

  Future<Map<String, dynamic>> beginNeoRouterConnect(
    String baseUrl, {
    required String scope,
    required String address,
    String? agentId,
  }) => postMap(
    baseUrl,
    _withAgentQuery('/api/neorouter/connect', agentId),
    _withAgentId(<String, dynamic>{
      'scope': scope,
      'address': address,
    }, agentId),
  );

  Future<Map<String, dynamic>> fetchNeoRouterConnect(
    String baseUrl,
    String id,
  ) => getMap(baseUrl, '/api/neorouter/connect/${Uri.encodeComponent(id)}');

  Future<Map<String, dynamic>> saveNeoRouterRoles(
    String baseUrl, {
    required String scope,
    required List<String> roles,
    String? agentId,
  }) => putMap(
    baseUrl,
    _withAgentQuery('/api/neorouter/$scope/roles', agentId),
    _withAgentId(<String, dynamic>{'roles': roles}, agentId),
  );

  Future<Map<String, dynamic>> disconnectNeoRouter(
    String baseUrl, {
    required String scope,
    String? agentId,
  }) => deleteMap(baseUrl, _withAgentQuery('/api/neorouter/$scope', agentId));

  Future<Map<String, dynamic>> beginProviderSignIn(
    String baseUrl,
    String providerId, {
    String? agentId,
  }) async {
    return postMap(
      baseUrl,
      _withAgentQuery('/api/provider-sign-in/$providerId', agentId),
      _withAgentId(<String, dynamic>{}, agentId),
    );
  }

  Future<Map<String, dynamic>> fetchProviderSignIn(
    String baseUrl,
    String state,
  ) async {
    return getMap(baseUrl, '/api/provider-sign-in/$state');
  }

  Future<Map<String, dynamic>> submitProviderSignInCode(
    String baseUrl,
    String state,
    String code,
  ) async {
    return postMap(
      baseUrl,
      '/api/provider-sign-in/$state/code',
      <String, dynamic>{'code': code},
    );
  }

  Future<Map<String, dynamic>> fetchBehaviorConfig(
    String baseUrl, {
    String? agentId,
  }) async {
    return getMap(baseUrl, _withAgentQuery('/api/behavior', agentId));
  }

  Future<Map<String, dynamic>> fetchBehaviorDecisions(
    String baseUrl, {
    required String platform,
    String? agentId,
  }) async {
    return getMap(
      baseUrl,
      _withAgentQuery(
        '/api/behavior/decisions?platform=${Uri.encodeQueryComponent(platform)}',
        agentId,
      ),
    );
  }

  Future<Map<String, dynamic>> saveBehaviorConfig(
    String baseUrl,
    Map<String, dynamic> config, {
    String? agentId,
  }) async {
    return putMap(
      baseUrl,
      '/api/behavior',
      _withAgentId(<String, dynamic>{'config': config}, agentId),
    );
  }

  Future<Map<String, dynamic>> fetchTokenUsageSummary(
    String baseUrl, {
    String? agentId,
  }) async {
    return getMap(
      baseUrl,
      _withAgentQuery('/api/settings/token-usage/summary', agentId),
    );
  }

  Future<Map<String, dynamic>> fetchSocialReachStatus(String baseUrl) async {
    return getMap(baseUrl, '/api/social-reach/status');
  }

  Future<Map<String, dynamic>> fetchWebShares(String baseUrl) async {
    return getMap(baseUrl, '/api/web-shares');
  }

  Future<void> deleteWebShare(String baseUrl, String id) async {
    await deleteMap(baseUrl, '/api/web-shares/${Uri.encodeComponent(id)}');
  }

  Future<Map<String, dynamic>> importSocialReachCookies(
    String baseUrl,
    String platform, {
    String? tokenId,
  }) async {
    return postMap(
      baseUrl,
      '/api/social-reach/cookies/import',
      <String, dynamic>{
        'platform': platform,
        if (tokenId != null && tokenId.trim().isNotEmpty)
          'tokenId': tokenId.trim(),
      },
    );
  }

  Future<Map<String, dynamic>> clearSocialReachCookies(
    String baseUrl,
    String platform,
  ) async {
    return deleteMap(
      baseUrl,
      '/api/social-reach/cookies/${Uri.encodeComponent(platform)}',
    );
  }

  Future<Map<String, dynamic>> fetchRuns(
    String baseUrl, {
    String? agentId,
  }) async {
    return getMap(baseUrl, _withAgentQuery('/api/agents?limit=20', agentId));
  }

  Future<Map<String, dynamic>> fetchRunSteps(
    String baseUrl,
    String runId,
  ) async {
    return getMap(baseUrl, '/api/agents/$runId/steps');
  }

  /// What the model thought during a run.
  Future<Map<String, dynamic>> fetchRunThinking(String baseUrl, String runId) {
    return getMap(baseUrl, '/api/agents/$runId/thinking');
  }

  Future<Map<String, dynamic>> fetchHarnessReport(
    String baseUrl, {
    String? agentId,
  }) {
    return getMap(
      baseUrl,
      _withAgentQuery('/api/agents/harness/report', agentId),
    );
  }

  Future<Map<String, dynamic>> requestCaptureNextRun(
    String baseUrl, {
    String? agentId,
  }) {
    return postMap(
      baseUrl,
      _withAgentQuery('/api/agents/capture-next', agentId),
      const <String, dynamic>{},
    );
  }

  Future<Map<String, dynamic>> fetchRunPromptTurns(
    String baseUrl,
    String runId,
  ) async {
    return getMap(baseUrl, '/api/agents/$runId/prompt');
  }

  Future<Map<String, dynamic>> fetchRunPrompt(
    String baseUrl,
    String runId,
    String requestId,
  ) async {
    return getMap(baseUrl, '/api/agents/$runId/prompt/$requestId');
  }

  Future<void> deleteRun(String baseUrl, String runId) async {
    await deleteMap(baseUrl, '/api/agents/$runId');
  }

  Future<Map<String, dynamic>> fetchVersion(String baseUrl) async {
    return getMap(baseUrl, '/api/version');
  }

  Future<Map<String, dynamic>> fetchRuntimeConfig(String baseUrl) async {
    return getMap(baseUrl, '/api/runtime/config', allowUnauthorized: true);
  }

  Future<Map<String, dynamic>> testCli(String baseUrl) async {
    return getMap(baseUrl, '/api/system/test/cli');
  }

  Future<Map<String, dynamic>> testComputer(String baseUrl) async {
    return getMap(baseUrl, '/api/system/test/computer');
  }

  String _withDeviceTarget(
    String path,
    String? deviceTarget, {
    String? workspaceRoot,
  }) {
    var result = path;
    final trimmed = deviceTarget?.trim() ?? '';
    final lower = trimmed.toLowerCase();
    if (lower == 'local' ||
        lower == 'cloud' ||
        (lower.startsWith('local:') && trimmed.length > 6)) {
      final canonical = lower == 'local' || lower == 'cloud'
          ? lower
          : 'local:${trimmed.substring(6).trim()}';
      final query = 'deviceTarget=${Uri.encodeQueryComponent(canonical)}';
      result = result.contains('?') ? '$result&$query' : '$result?$query';
    }
    final root = workspaceRoot?.trim() ?? '';
    if (root.isNotEmpty) {
      final query = 'workspaceRoot=${Uri.encodeQueryComponent(root)}';
      result = result.contains('?') ? '$result&$query' : '$result?$query';
    }
    return result;
  }

  Future<Map<String, dynamic>> fetchComputerStatus(
    String baseUrl, {
    String? deviceTarget,
  }) async {
    return getMap(
      baseUrl,
      _withDeviceTarget('/api/computer/status', deviceTarget),
    );
  }

  Future<Map<String, dynamic>> fetchComputerDevices(String baseUrl) async {
    return getMap(baseUrl, '/api/computer/devices');
  }

  Future<Map<String, dynamic>> renameComputerDevice(
    String baseUrl,
    String deviceId,
    String label,
  ) async {
    return patchMap(
      baseUrl,
      '/api/computer/devices/${Uri.encodeComponent(deviceId)}',
      <String, dynamic>{'label': label},
    );
  }

  Future<Map<String, dynamic>> pauseComputerDevice(
    String baseUrl,
    String deviceId,
    bool paused,
  ) async {
    return postMap(
      baseUrl,
      '/api/computer/devices/${Uri.encodeComponent(deviceId)}/pause',
      <String, dynamic>{'paused': paused},
    );
  }

  Future<Map<String, dynamic>> revokeComputerDevice(
    String baseUrl,
    String deviceId,
  ) async {
    return deleteMap(
      baseUrl,
      '/api/computer/devices/${Uri.encodeComponent(deviceId)}',
    );
  }

  /// A one-time code another machine uses with `neoagent connect`.
  Future<Map<String, dynamic>> startComputerPairing(String baseUrl) {
    return postMap(
      baseUrl,
      '/api/computer/devices/pairing',
      const <String, dynamic>{},
    );
  }

  Future<Map<String, dynamic>> computerPairingStatus(
    String baseUrl,
    String code,
  ) {
    return getMap(
      baseUrl,
      '/api/computer/devices/pairing/${Uri.encodeComponent(code)}',
    );
  }

  Future<Map<String, dynamic>> pauseAgentRun(String baseUrl, String runId) {
    return _postEmpty(
      baseUrl,
      '/api/agents/${Uri.encodeComponent(runId)}/pause',
    );
  }

  Future<Map<String, dynamic>> resumeAgentRun(String baseUrl, String runId) {
    return _postEmpty(
      baseUrl,
      '/api/agents/${Uri.encodeComponent(runId)}/resume',
    );
  }

  Future<Map<String, dynamic>> abortAgentRun(String baseUrl, String runId) {
    return _postEmpty(
      baseUrl,
      '/api/agents/${Uri.encodeComponent(runId)}/abort',
    );
  }

  Future<Map<String, dynamic>> setComputerProvider(
    String baseUrl,
    String provider,
  ) async {
    return putMap(baseUrl, '/api/computer/provider', <String, dynamic>{
      'provider': provider,
    });
  }

  Future<Map<String, dynamic>> startComputer(
    String baseUrl, {
    String? deviceTarget,
  }) async {
    return postMap(baseUrl, '/api/computer/start', <String, dynamic>{
      if (deviceTarget != null) 'deviceTarget': deviceTarget,
    });
  }

  Future<Map<String, dynamic>> stopComputer(
    String baseUrl, {
    String? deviceTarget,
  }) async {
    return postMap(baseUrl, '/api/computer/stop', <String, dynamic>{
      if (deviceTarget != null) 'deviceTarget': deviceTarget,
    });
  }

  Future<Map<String, dynamic>> createComputerDisplaySession(
    String baseUrl, {
    String? deviceTarget,
  }) async {
    return postMap(baseUrl, '/api/computer/display-session', <String, dynamic>{
      if (deviceTarget != null) 'deviceTarget': deviceTarget,
    });
  }

  Future<Map<String, dynamic>> acquireComputerControl(
    String baseUrl, {
    String? deviceTarget,
  }) async {
    return postMap(baseUrl, '/api/computer/control/acquire', <String, dynamic>{
      if (deviceTarget != null) 'deviceTarget': deviceTarget,
    });
  }

  Future<Map<String, dynamic>> releaseComputerControl(
    String baseUrl, {
    String? deviceTarget,
    bool releaseAll = false,
  }) async {
    return postMap(baseUrl, '/api/computer/control/release', <String, dynamic>{
      if (deviceTarget != null) 'deviceTarget': deviceTarget,
      if (releaseAll) 'releaseAll': true,
    });
  }

  /// One manual input on a companion device: [action] is `click`, `drag`,
  /// `scroll`, `type` or `key`, matching /api/computer/desktop/{action}.
  Future<Map<String, dynamic>> sendComputerInput(
    String baseUrl, {
    required String action,
    required Map<String, Object?> payload,
    String? deviceTarget,
  }) async {
    return postMap(baseUrl, '/api/computer/desktop/$action', <String, dynamic>{
      ...payload,
      if (deviceTarget != null) 'deviceTarget': deviceTarget,
    });
  }

  Future<Map<String, dynamic>> launchComputerApp(
    String baseUrl, {
    required String app,
    String? deviceTarget,
  }) async {
    return postMap(baseUrl, '/api/computer/desktop/launch', <String, dynamic>{
      'app': app,
      if (deviceTarget != null) 'deviceTarget': deviceTarget,
    });
  }

  Future<Map<String, dynamic>> executeComputerCommand(
    String baseUrl, {
    required String command,
    String? cwd,
    String? deviceTarget,
  }) async {
    return postMap(baseUrl, '/api/computer/shell/execute', <String, dynamic>{
      'command': command,
      if (cwd?.trim().isNotEmpty == true) 'cwd': cwd!.trim(),
      if (deviceTarget != null) 'deviceTarget': deviceTarget,
    });
  }

  Future<Map<String, dynamic>> fetchComputerBrowserStatus(
    String baseUrl, {
    String? deviceTarget,
  }) {
    return getMap(
      baseUrl,
      _withDeviceTarget('/api/computer/browser/status', deviceTarget),
    );
  }

  Future<Map<String, dynamic>> navigateComputerBrowser(
    String baseUrl, {
    required String url,
    String? deviceTarget,
  }) {
    return postMap(baseUrl, '/api/computer/browser/navigate', <String, dynamic>{
      'url': url,
      if (deviceTarget != null) 'deviceTarget': deviceTarget,
    });
  }

  Future<Map<String, dynamic>> screenshotComputerBrowser(
    String baseUrl, {
    String? deviceTarget,
  }) {
    return postMap(
      baseUrl,
      '/api/computer/browser/screenshot',
      <String, dynamic>{if (deviceTarget != null) 'deviceTarget': deviceTarget},
    );
  }

  Future<Map<String, dynamic>> fetchTeachStatus(String baseUrl) async {
    return getMap(baseUrl, '/api/computer/teach/status');
  }

  Future<Map<String, dynamic>> startTeach(
    String baseUrl, {
    required String goal,
    String? agentId,
  }) async {
    return postMap(baseUrl, '/api/computer/teach/start', <String, dynamic>{
      'goal': goal,
      if (agentId?.trim().isNotEmpty == true) 'agentId': agentId!.trim(),
    });
  }

  Future<Map<String, dynamic>> stopTeach(
    String baseUrl, {
    required String sessionId,
  }) async {
    return _postEmpty(
      baseUrl,
      '/api/computer/teach/${Uri.encodeComponent(sessionId)}/stop',
    );
  }

  Future<Map<String, dynamic>> cancelTeach(
    String baseUrl, {
    required String sessionId,
  }) async {
    return _postEmpty(
      baseUrl,
      '/api/computer/teach/${Uri.encodeComponent(sessionId)}/cancel',
    );
  }

  Future<Map<String, dynamic>> startStream(
    String baseUrl, {
    required String platform,
    required String deviceId,
    int fps = 15,
    int quality = 80,
    String? displayId,
  }) async {
    return postMap(baseUrl, '/api/stream/start', <String, dynamic>{
      'platform': platform,
      'deviceId': deviceId,
      'fps': fps,
      'quality': quality,
      if (displayId != null && displayId.isNotEmpty) 'displayId': displayId,
    });
  }

  Future<Map<String, dynamic>> stopStream(
    String baseUrl, {
    required String platform,
    required String deviceId,
  }) async {
    return postMap(baseUrl, '/api/stream/stop', <String, dynamic>{
      'platform': platform,
      'deviceId': deviceId,
    });
  }

  Future<Map<String, dynamic>> fetchStreamStatus(
    String baseUrl, {
    String? platform,
    String? deviceId,
  }) async {
    final query = <String>[];
    if (platform != null && platform.isNotEmpty) {
      query.add('platform=${Uri.encodeQueryComponent(platform)}');
    }
    if (deviceId != null && deviceId.isNotEmpty) {
      query.add('deviceId=${Uri.encodeQueryComponent(deviceId)}');
    }
    final suffix = query.isEmpty ? '' : '?${query.join('&')}';
    return getMap(baseUrl, '/api/stream/status$suffix');
  }

  Future<Map<String, dynamic>> fetchAndroidStatus(String baseUrl) async {
    return getMap(baseUrl, '/api/android/status');
  }

  Future<Map<String, dynamic>> fetchRateLimitDiagnostics(String baseUrl) async {
    return getMap(baseUrl, '/api/diagnostics/rate-limits');
  }

  Future<Map<String, dynamic>> fetchWorkspaceDirectory(
    String baseUrl, {
    String path = '.',
    String? deviceTarget,
    String? workspaceRoot,
  }) async {
    return getMap(
      baseUrl,
      _withDeviceTarget(
        '/api/computer/files?path=${Uri.encodeQueryComponent(path)}',
        deviceTarget,
        workspaceRoot: workspaceRoot,
      ),
    );
  }

  Future<Map<String, dynamic>> fetchWorkspaceFile(
    String baseUrl, {
    required String path,
    String? deviceTarget,
    String? workspaceRoot,
  }) async {
    return getMap(
      baseUrl,
      _withDeviceTarget(
        '/api/computer/files/content?path=${Uri.encodeQueryComponent(path)}',
        deviceTarget,
        workspaceRoot: workspaceRoot,
      ),
    );
  }

  Future<Map<String, dynamic>> saveWorkspaceFile(
    String baseUrl, {
    required String path,
    required String content,
    String? deviceTarget,
    String? workspaceRoot,
  }) async {
    return putMap(baseUrl, '/api/computer/files/content', <String, dynamic>{
      'path': path,
      'content': content,
      if (deviceTarget != null) 'deviceTarget': deviceTarget,
      if (workspaceRoot != null && workspaceRoot.trim().isNotEmpty)
        'workspaceRoot': workspaceRoot,
    });
  }

  String workspaceDownloadPath(String path, {String? deviceTarget}) {
    return _withDeviceTarget(
      '/api/computer/files/download?path=${Uri.encodeQueryComponent(path)}',
      deviceTarget,
    );
  }

  Future<Map<String, dynamic>> fetchAndroidApps(
    String baseUrl, {
    bool includeSystem = false,
  }) async {
    return getMap(baseUrl, '/api/android/apps?includeSystem=$includeSystem');
  }

  Future<Map<String, dynamic>> startAndroidEmulator(
    String baseUrl, {
    bool headless = true,
    int timeoutMs = 240000,
  }) async {
    return postMap(baseUrl, '/api/android/start', <String, dynamic>{
      'headless': headless,
      'timeoutMs': timeoutMs,
    });
  }

  Future<Map<String, dynamic>> stopAndroidEmulator(String baseUrl) async {
    return _postEmpty(baseUrl, '/api/android/stop');
  }

  Future<Map<String, dynamic>> screenshotAndroid(String baseUrl) async {
    return _postEmpty(baseUrl, '/api/android/screenshot');
  }

  Future<Map<String, dynamic>> observeAndroid(
    String baseUrl, {
    bool includeNodes = true,
  }) async {
    return postMap(baseUrl, '/api/android/observe', <String, dynamic>{
      'includeNodes': includeNodes,
    });
  }

  Future<Map<String, dynamic>> dumpAndroidUi(
    String baseUrl, {
    bool includeNodes = true,
  }) async {
    return postMap(baseUrl, '/api/android/ui-dump', <String, dynamic>{
      'includeNodes': includeNodes,
    });
  }

  Future<Map<String, dynamic>> openAndroidApp(
    String baseUrl, {
    required String packageName,
    String? activity,
    bool screenshot = true,
    bool uiDump = true,
    bool includeNodes = true,
  }) async {
    return postMap(baseUrl, '/api/android/open-app', <String, dynamic>{
      'packageName': packageName,
      if (activity != null && activity.isNotEmpty) 'activity': activity,
      'screenshot': screenshot,
      'uiDump': uiDump,
      'includeNodes': includeNodes,
    });
  }

  Future<Map<String, dynamic>> openAndroidIntent(
    String baseUrl, {
    String? action,
    String? dataUri,
    String? packageName,
    String? component,
    bool screenshot = true,
    bool uiDump = true,
    bool includeNodes = true,
  }) async {
    return postMap(baseUrl, '/api/android/open-intent', <String, dynamic>{
      if (action != null && action.isNotEmpty) 'action': action,
      if (dataUri != null && dataUri.isNotEmpty) 'dataUri': dataUri,
      if (packageName != null && packageName.isNotEmpty)
        'packageName': packageName,
      if (component != null && component.isNotEmpty) 'component': component,
      'screenshot': screenshot,
      'uiDump': uiDump,
      'includeNodes': includeNodes,
    });
  }

  Future<Map<String, dynamic>> tapAndroid(
    String baseUrl,
    Map<String, dynamic> payload,
  ) async {
    return postMap(baseUrl, '/api/android/tap', payload);
  }

  Future<Map<String, dynamic>> typeAndroid(
    String baseUrl,
    Map<String, dynamic> payload,
  ) async {
    return postMap(baseUrl, '/api/android/type', payload);
  }

  Future<Map<String, dynamic>> swipeAndroid(
    String baseUrl,
    Map<String, dynamic> payload,
  ) async {
    return postMap(baseUrl, '/api/android/swipe', payload);
  }

  Future<Map<String, dynamic>> pressAndroidKey(
    String baseUrl, {
    required String key,
    bool screenshot = true,
    bool uiDump = true,
    bool includeNodes = true,
  }) async {
    return postMap(baseUrl, '/api/android/press-key', <String, dynamic>{
      'key': key,
      'screenshot': screenshot,
      'uiDump': uiDump,
      'includeNodes': includeNodes,
    });
  }

  Future<Map<String, dynamic>> waitForAndroid(
    String baseUrl,
    Map<String, dynamic> payload,
  ) async {
    return postMap(baseUrl, '/api/android/wait-for', payload);
  }

  Future<Map<String, dynamic>> installAndroidApk(
    String baseUrl, {
    required String filename,
    required Uint8List bytes,
  }) async {
    final response = await _httpClient.postMultipart(
      _resolveUri(baseUrl, '/api/android/install-apk'),
      fieldName: 'apk',
      filename: filename,
      bytes: bytes,
    );
    _throwIfError(response);
    return _asMap(_decodeJson(response.body));
  }

  Future<Map<String, dynamic>> fetchHealthStatus(String baseUrl) async {
    return getMap(baseUrl, '/api/mobile/health/status');
  }

  Future<Map<String, dynamic>> uploadHealthBatch(
    String baseUrl,
    Map<String, dynamic> payload,
  ) async {
    return postMap(baseUrl, '/api/mobile/health/sync', payload);
  }

  /// Starts or updates calendar and contacts sharing from this phone.
  Future<Map<String, dynamic>> registerDeviceSync(
    String baseUrl, {
    required String deviceId,
    required String deviceName,
    required String platform,
    required List<String> kinds,
    String? agentId,
  }) async {
    return postMap(
      baseUrl,
      '/api/mobile/device-sync/register',
      _withAgentId(<String, dynamic>{
        'deviceId': deviceId,
        'deviceName': deviceName,
        'platform': platform,
        'kinds': kinds,
      }, agentId),
    );
  }

  Future<Map<String, dynamic>> unregisterDeviceSync(
    String baseUrl, {
    required String deviceId,
    String? agentId,
  }) async {
    return deleteMap(
      baseUrl,
      _withAgentQuery(
        '/api/mobile/device-sync/register?deviceId=${Uri.encodeQueryComponent(deviceId)}',
        agentId,
      ),
    );
  }

  Future<List<Map<String, dynamic>>> fetchSkills(String baseUrl) async {
    return getList(baseUrl, '/api/skills');
  }

  Future<List<Map<String, dynamic>>> fetchSkillMetrics(String baseUrl) {
    return getList(baseUrl, '/api/skills/metrics/summary');
  }

  Future<List<Map<String, dynamic>>> fetchSkillAudit(String baseUrl) {
    return getList(baseUrl, '/api/skills/audit/summary');
  }

  Future<List<Map<String, dynamic>>> fetchOfficialIntegrations(
    String baseUrl, {
    String? agentId,
  }) async {
    return getList(baseUrl, _withAgentQuery('/api/integrations', agentId));
  }

  Future<Map<String, dynamic>> fetchSkillDocument(
    String baseUrl,
    String name,
  ) async {
    return getMap(baseUrl, '/api/skills/$name');
  }

  Future<Map<String, dynamic>> saveSkillContent(
    String baseUrl, {
    required String name,
    required String content,
  }) async {
    return putMap(baseUrl, '/api/skills/$name', <String, dynamic>{
      'content': content,
    });
  }

  Future<Map<String, dynamic>> setSkillEnabled(
    String baseUrl, {
    required String name,
    required bool enabled,
  }) async {
    return putMap(baseUrl, '/api/skills/$name', <String, dynamic>{
      'enabled': enabled,
    });
  }

  Future<Map<String, dynamic>> createSkill(
    String baseUrl, {
    required String filename,
    required String content,
  }) async {
    return postMap(baseUrl, '/api/skills', <String, dynamic>{
      'filename': filename,
      'content': content,
    });
  }

  Future<void> deleteSkill(String baseUrl, String name) async {
    await deleteMap(baseUrl, '/api/skills/$name');
  }

  Future<List<Map<String, dynamic>>> searchSkillsSh(
    String baseUrl,
    String query,
  ) {
    return getList(
      baseUrl,
      '/api/skills/skills-sh/search?q=${Uri.encodeQueryComponent(query)}',
    );
  }

  /// A skills.sh leaderboard: `popular` (all time) or `trending`.
  Future<List<Map<String, dynamic>>> featuredSkillsSh(
    String baseUrl,
    String list,
  ) {
    return getList(
      baseUrl,
      '/api/skills/skills-sh/featured?list=${Uri.encodeQueryComponent(list)}',
    );
  }

  // ── Custom integrations ───────────────────────────────────────────────

  /// Whether people may add integrations of their own on this server.
  Future<Map<String, dynamic>> fetchCustomIntegrationStatus(String baseUrl) {
    return getMap(baseUrl, '/api/custom-integrations');
  }

  /// Checks an uploaded integration zip and, with [install], installs it.
  /// Both answer what the integration contacts and can do.
  Future<Map<String, dynamic>> uploadCustomIntegration(
    String baseUrl, {
    required String filename,
    required Uint8List bytes,
    required bool install,
  }) async {
    final response = await _httpClient.postMultipart(
      _resolveUri(
        baseUrl,
        install
            ? '/api/custom-integrations'
            : '/api/custom-integrations/inspect',
      ),
      fieldName: 'archive',
      filename: filename,
      bytes: bytes,
    );
    _throwIfError(response);
    return _asMap(_decodeJson(response.body));
  }

  Future<Map<String, dynamic>> removeCustomIntegration(
    String baseUrl,
    String name,
  ) {
    return deleteMap(
      baseUrl,
      '/api/custom-integrations/${Uri.encodeComponent(name)}',
    );
  }

  Future<Map<String, dynamic>> shareCustomIntegration(
    String baseUrl,
    String name, {
    required bool shared,
  }) {
    return putMap(
      baseUrl,
      '/api/custom-integrations/${Uri.encodeComponent(name)}/shared',
      <String, dynamic>{'shared': shared},
    );
  }

  /// An example integration to edit and upload.
  Future<NeoDownload> downloadCustomIntegrationStarter(String baseUrl) =>
      fetchFile(
        baseUrl,
        '/api/custom-integrations/starter',
        fallbackName: 'neoagent-integration.zip',
      );

  // ── Skills & plugins hub ──────────────────────────────────────────────

  Future<Map<String, dynamic>> fetchHubCatalog(String baseUrl) {
    return getMap(baseUrl, '/api/hub/catalog');
  }

  Future<Map<String, dynamic>> fetchHubInstalled(String baseUrl) {
    return getMap(baseUrl, '/api/hub/installed');
  }

  /// Asks every package's source for a newer revision.
  Future<Map<String, dynamic>> checkHubUpdates(String baseUrl) {
    return postMap(baseUrl, '/api/hub/check', const <String, dynamic>{});
  }

  /// Fetches and scans a package from a source (a git URL, `registry:<id>`,
  /// `skills.sh:<ref>`) without installing it.
  Future<Map<String, dynamic>> inspectHubSource(
    String baseUrl,
    String source, {
    String? agentId,
  }) {
    return postMap(
      baseUrl,
      '/api/hub/inspect',
      _withAgentId(<String, dynamic>{'source': source}, agentId),
    );
  }

  /// Scans an uploaded zip of skill folders without installing it.
  Future<Map<String, dynamic>> inspectHubArchive(
    String baseUrl, {
    required String filename,
    required Uint8List bytes,
    String? agentId,
  }) async {
    final response = await _httpClient.postMultipart(
      _resolveUri(baseUrl, _withAgentQuery('/api/hub/inspect', agentId)),
      fieldName: 'archive',
      filename: filename,
      bytes: bytes,
    );
    _throwIfError(response);
    return _asMap(_decodeJson(response.body));
  }

  /// The agent's routines and the person's own skills as a plugin archive
  /// that [inspectHubArchive] installs on any server.
  Future<NeoDownload> exportHubSetup(String baseUrl, {String? agentId}) =>
      fetchFile(
        baseUrl,
        _withAgentQuery('/api/hub/export', agentId),
        fallbackName: 'neoagent-setup.zip',
      );

  /// Installs what an inspection staged. [accept] confirms a high-risk scan.
  Future<Map<String, dynamic>> installHubPackage(
    String baseUrl, {
    required String token,
    required bool accept,
  }) {
    return postMap(baseUrl, '/api/hub/install', <String, dynamic>{
      'token': token,
      'accept': accept,
    });
  }

  Future<Map<String, dynamic>> updateHubPackage(
    String baseUrl,
    String id, {
    bool accept = false,
  }) {
    return postMap(
      baseUrl,
      '/api/hub/packages/${Uri.encodeComponent(id)}/update',
      <String, dynamic>{'accept': accept},
    );
  }

  Future<Map<String, dynamic>> updateAllHubPackages(String baseUrl) {
    return postMap(baseUrl, '/api/hub/update-all', const <String, dynamic>{});
  }

  Future<Map<String, dynamic>> setHubPackageSwitches(
    String baseUrl,
    String id, {
    bool? enabled,
    bool? autoUpdate,
  }) {
    return putMap(
      baseUrl,
      '/api/hub/packages/${Uri.encodeComponent(id)}',
      <String, dynamic>{
        if (enabled != null) 'enabled': enabled,
        if (autoUpdate != null) 'autoUpdate': autoUpdate,
      },
    );
  }

  Future<void> removeHubPackage(String baseUrl, String id) async {
    await deleteMap(baseUrl, '/api/hub/packages/${Uri.encodeComponent(id)}');
  }

  Future<Map<String, dynamic>> fetchHubSettings(String baseUrl, String id) {
    return getMap(
      baseUrl,
      '/api/hub/packages/${Uri.encodeComponent(id)}/settings',
    );
  }

  Future<Map<String, dynamic>> saveHubSettings(
    String baseUrl,
    String id,
    Map<String, dynamic> values,
  ) {
    return putMap(
      baseUrl,
      '/api/hub/packages/${Uri.encodeComponent(id)}/settings',
      <String, dynamic>{'values': values},
    );
  }

  Future<Map<String, dynamic>> connectOfficialIntegration(
    String baseUrl,
    String providerId, {
    required String appId,
    bool memorySweep = false,
    String? agentId,
  }) async {
    return postMap(
      baseUrl,
      '/api/integrations/$providerId/connect',
      _withAgentId(<String, dynamic>{
        'appId': appId,
        'memorySweep': memorySweep,
      }, agentId),
    );
  }

  Future<Map<String, dynamic>> startMemorySweep(
    String baseUrl,
    String providerId, {
    required String appId,
    String? agentId,
  }) async {
    return postMap(
      baseUrl,
      '/api/memory/ingestion/sweep',
      _withAgentId(<String, dynamic>{
        'providerKey': providerId,
        'appId': appId,
      }, agentId),
    );
  }

  Future<Map<String, dynamic>> disconnectOfficialIntegration(
    String baseUrl,
    String providerId, {
    required int connectionId,
    String? agentId,
  }) async {
    return postMap(
      baseUrl,
      '/api/integrations/$providerId/disconnect',
      _withAgentId(<String, dynamic>{'connectionId': connectionId}, agentId),
    );
  }

  Future<Map<String, dynamic>> testOfficialIntegration(
    String baseUrl,
    String providerId, {
    required int connectionId,
    String? agentId,
  }) async {
    return postMap(
      baseUrl,
      '/api/integrations/$providerId/test',
      _withAgentId(<String, dynamic>{'connectionId': connectionId}, agentId),
    );
  }

  Future<Map<String, dynamic>> setOfficialIntegrationAccessMode(
    String baseUrl,
    String providerId, {
    required int connectionId,
    required String accessMode,
    String? agentId,
  }) async {
    return postMap(
      baseUrl,
      '/api/integrations/$providerId/access-mode',
      _withAgentId(<String, dynamic>{
        'connectionId': connectionId,
        'accessMode': accessMode,
      }, agentId),
    );
  }

  Future<Map<String, dynamic>> fetchOfficialIntegrationConfig(
    String baseUrl,
    String providerId, {
    String? agentId,
  }) async {
    return getMap(
      baseUrl,
      _withAgentQuery('/api/integrations/$providerId/config', agentId),
    );
  }

  Future<Map<String, dynamic>> saveOfficialIntegrationConfig(
    String baseUrl,
    String providerId, {
    required Map<String, dynamic> config,
    String? agentId,
  }) async {
    return putMap(
      baseUrl,
      '/api/integrations/$providerId/config',
      _withAgentId(<String, dynamic>{'config': config}, agentId),
    );
  }

  /// Saves a password manager's settings through its own route, which takes
  /// uploaded files (a KeePass database) larger than the config route allows.
  Future<Map<String, dynamic>> saveVaultSettings(
    String baseUrl,
    String source, {
    required Map<String, dynamic> config,
    String? agentId,
  }) {
    return putMap(
      baseUrl,
      '/api/integrations/${Uri.encodeComponent(source)}/settings',
      _withAgentId(<String, dynamic>{'config': config}, agentId),
    );
  }

  Future<Map<String, dynamic>> clearOfficialIntegrationConfig(
    String baseUrl,
    String providerId, {
    String? agentId,
  }) async {
    final response = await _httpClient.delete(
      _resolveUri(
        baseUrl,
        _withAgentQuery('/api/integrations/$providerId/config', agentId),
      ),
      headers: const <String, String>{'Accept': 'application/json'},
    );
    _throwIfError(response);
    return _asMap(_decodeJson(response.body));
  }

  Future<Map<String, dynamic>> unlockBitwarden(
    String baseUrl, {
    required String masterPassword,
    required bool persistSession,
    String? twoStepMethod,
    String? twoStepCode,
    String? agentId,
  }) {
    return postMap(
      baseUrl,
      '/api/integrations/bitwarden/unlock',
      _withAgentId(<String, dynamic>{
        'masterPassword': masterPassword,
        'persistSession': persistSession,
        if (twoStepMethod != null && twoStepMethod.isNotEmpty)
          'twoStepMethod': twoStepMethod,
        if (twoStepCode != null && twoStepCode.isNotEmpty)
          'twoStepCode': twoStepCode,
      }, agentId),
    );
  }

  Future<Map<String, dynamic>> lockBitwarden(
    String baseUrl, {
    String? agentId,
  }) {
    return postMap(
      baseUrl,
      '/api/integrations/bitwarden/lock',
      _withAgentId(<String, dynamic>{}, agentId),
    );
  }

  /// A password manager's items, without secrets; [source] is its
  /// integration key (bitwarden, onepassword, keepass, hashicorp_vault).
  Future<Map<String, dynamic>> fetchVaultItems(
    String baseUrl, {
    required String source,
    String? agentId,
  }) {
    return getMap(
      baseUrl,
      _withAgentQuery(
        '/api/integrations/${Uri.encodeComponent(source)}/items',
        agentId,
      ),
    );
  }

  /// One vault item with its field names, for items the list left partial.
  Future<Map<String, dynamic>> fetchVaultItem(
    String baseUrl, {
    required String source,
    required String ref,
    String? agentId,
  }) {
    return getMap(
      baseUrl,
      _withAgentQuery(
        '/api/credentials/sources/${Uri.encodeComponent(source)}/items/${Uri.encodeComponent(ref)}',
        agentId,
      ),
    );
  }

  Future<Map<String, dynamic>> fetchCredentialBindings(
    String baseUrl, {
    required String source,
    String? agentId,
  }) {
    return getMap(
      baseUrl,
      _withAgentQuery(
        '/api/integrations/${Uri.encodeComponent(source)}/bindings',
        agentId,
      ),
    );
  }

  Future<Map<String, dynamic>> createCredentialBinding(
    String baseUrl, {
    required String source,
    required Map<String, dynamic> binding,
    String? agentId,
  }) {
    return postMap(
      baseUrl,
      '/api/integrations/${Uri.encodeComponent(source)}/bindings',
      _withAgentId(binding, agentId),
    );
  }

  Future<Map<String, dynamic>> deleteCredentialBinding(
    String baseUrl,
    String bindingId, {
    String? agentId,
  }) async {
    final response = await _httpClient.delete(
      _resolveUri(
        baseUrl,
        _withAgentQuery(
          '/api/credentials/bindings/${Uri.encodeComponent(bindingId)}',
          agentId,
        ),
      ),
      headers: const <String, String>{'Accept': 'application/json'},
    );
    _throwIfError(response);
    return _asMap(_decodeJson(response.body));
  }

  Future<Map<String, dynamic>> fetchMessagingStatus(
    String baseUrl, {
    String? agentId,
  }) async {
    return getMap(baseUrl, _withAgentQuery('/api/messaging/status', agentId));
  }

  Future<List<Map<String, dynamic>>> fetchMessagingMessages(
    String baseUrl, {
    String? platform,
    String? chatId,
    String? agentId,
  }) async {
    final params = <String>[
      if (platform != null && platform.isNotEmpty)
        'platform=${Uri.encodeQueryComponent(platform)}',
      if (chatId != null && chatId.isNotEmpty)
        'chatId=${Uri.encodeQueryComponent(chatId)}',
      if (agentId != null && agentId.isNotEmpty)
        'agentId=${Uri.encodeQueryComponent(agentId)}',
      'limit=60',
    ];
    return getList(baseUrl, '/api/messaging/messages?${params.join('&')}');
  }

  Future<Map<String, dynamic>> fetchSharedMessagingOptions(
    String baseUrl,
  ) async {
    return getMap(baseUrl, '/api/messaging/shared');
  }

  Future<Map<String, dynamic>> startSharedMessagingLink(
    String baseUrl, {
    required String platform,
    String? agentId,
  }) async {
    return postMap(
      baseUrl,
      '/api/messaging/shared/$platform/link',
      _withAgentId(<String, dynamic>{}, agentId),
    );
  }

  Future<Map<String, dynamic>> connectMessagingPlatform(
    String baseUrl, {
    required String platform,
    Map<String, dynamic>? config,
    String? agentId,
  }) async {
    return postMap(
      baseUrl,
      '/api/messaging/connect',
      _withAgentId(<String, dynamic>{
        'platform': platform,
        'config': config ?? const <String, dynamic>{},
      }, agentId),
    );
  }

  Future<Map<String, dynamic>> disconnectMessagingPlatform(
    String baseUrl, {
    required String platform,
    String? agentId,
  }) async {
    return postMap(
      baseUrl,
      '/api/messaging/disconnect',
      _withAgentId(<String, dynamic>{'platform': platform}, agentId),
    );
  }

  Future<Map<String, dynamic>> logoutMessagingPlatform(
    String baseUrl, {
    required String platform,
    String? agentId,
  }) async {
    return postMap(
      baseUrl,
      '/api/messaging/logout',
      _withAgentId(<String, dynamic>{'platform': platform}, agentId),
    );
  }

  Future<Map<String, dynamic>> fetchMessagingPlatformDevices(
    String baseUrl, {
    required String platform,
    String? agentId,
  }) async {
    return getMap(
      baseUrl,
      _withAgentQuery('/api/messaging/$platform/devices', agentId),
    );
  }

  Future<Map<String, dynamic>> fetchMessagingAccessPolicy(
    String baseUrl, {
    required String platform,
    String? agentId,
  }) async {
    return getMap(
      baseUrl,
      _withAgentQuery('/api/messaging/$platform/access-policy', agentId),
    );
  }

  Future<Map<String, dynamic>> saveMessagingAccessPolicy(
    String baseUrl, {
    required String platform,
    required Map<String, dynamic> policy,
    String? agentId,
  }) async {
    return putMap(
      baseUrl,
      '/api/messaging/$platform/access-policy',
      _withAgentId(<String, dynamic>{'policy': policy}, agentId),
    );
  }

  Future<Map<String, dynamic>> saveDiscordWhitelist(
    String baseUrl,
    List<String> ids, {
    String? agentId,
  }) async {
    return putMap(
      baseUrl,
      '/api/messaging/discord/whitelist',
      _withAgentId(<String, dynamic>{'ids': ids}, agentId),
    );
  }

  Future<Map<String, dynamic>> saveTelegramWhitelist(
    String baseUrl,
    List<String> ids, {
    String? agentId,
  }) async {
    return putMap(
      baseUrl,
      '/api/messaging/telegram/whitelist',
      _withAgentId(<String, dynamic>{'ids': ids}, agentId),
    );
  }

  Future<Map<String, dynamic>> saveMessagingWhitelist(
    String baseUrl, {
    required String platform,
    required List<String> ids,
    String? agentId,
  }) async {
    return putMap(
      baseUrl,
      '/api/messaging/$platform/whitelist',
      _withAgentId(<String, dynamic>{'ids': ids}, agentId),
    );
  }

  Future<Map<String, dynamic>> fetchMemoryOverview(
    String baseUrl, {
    String? agentId,
  }) async {
    return getMap(baseUrl, _withAgentQuery('/api/memory', agentId));
  }

  Future<Map<String, dynamic>> fetchMemoryGraph(
    String baseUrl, {
    required int limit,
    String? agentId,
  }) async {
    return getMap(
      baseUrl,
      _withAgentQuery('/api/memory/graph?limit=$limit', agentId),
    );
  }

  Future<List<Map<String, dynamic>>> fetchEntityMemories(
    String baseUrl,
    String entityId, {
    String? agentId,
  }) async {
    return getList(
      baseUrl,
      _withAgentQuery(
        '/api/memory/entities/${Uri.encodeComponent(entityId)}/memories',
        agentId,
      ),
    );
  }

  Future<Map<String, dynamic>> fetchMemoryTransferPrompt(
    String baseUrl, {
    String? agentId,
  }) async {
    return getMap(
      baseUrl,
      _withAgentQuery('/api/memory/transfer-prompt', agentId),
    );
  }

  Future<Map<String, dynamic>> importMemoryTransfer(
    String baseUrl, {
    required String text,
    bool applyBehaviorNotes = true,
    bool applyCoreMemory = true,
    String? agentId,
  }) async {
    return postMap(
      baseUrl,
      '/api/memory/transfer-import',
      _withAgentId(<String, dynamic>{
        'text': text,
        'applyBehaviorNotes': applyBehaviorNotes,
        'applyCoreMemory': applyCoreMemory,
      }, agentId),
    );
  }

  Future<List<Map<String, dynamic>>> fetchMemories(
    String baseUrl, {
    String? category,
    String? agentId,
  }) async {
    final params = <String>[
      if (category != null) 'category=${Uri.encodeQueryComponent(category)}',
      if (agentId != null && agentId.isNotEmpty)
        'agentId=${Uri.encodeQueryComponent(agentId)}',
    ];
    final query = params.isEmpty ? '' : '?${params.join('&')}';
    return getList(baseUrl, '/api/memory/memories$query');
  }

  Future<List<Map<String, dynamic>>> recallMemory(
    String baseUrl,
    String query, {
    int limit = 8,
    String? agentId,
  }) async {
    return postList(
      baseUrl,
      _withAgentQuery('/api/memory/memories/recall', agentId),
      {'query': query, 'limit': limit},
    );
  }

  Future<Map<String, dynamic>> createMemory(
    String baseUrl, {
    required String content,
    required String category,
    required int importance,
    String? agentId,
  }) async {
    return postMap(
      baseUrl,
      '/api/memory/memories',
      _withAgentId(<String, dynamic>{
        'content': content,
        'category': category,
        'importance': importance,
      }, agentId),
    );
  }

  Future<void> deleteMemory(String baseUrl, String id) async {
    await deleteMap(baseUrl, '/api/memory/memories/$id');
  }

  Future<Map<String, dynamic>> deleteMemories(
    String baseUrl,
    List<String> ids, {
    String? agentId,
  }) async {
    return postMap(
      baseUrl,
      '/api/memory/memories/bulk-delete',
      _withAgentId(<String, dynamic>{'ids': ids}, agentId),
    );
  }

  Future<Map<String, dynamic>> archiveMemories(
    String baseUrl,
    List<String> ids, {
    bool archived = true,
    String? agentId,
  }) async {
    return postMap(
      baseUrl,
      '/api/memory/memories/bulk-archive',
      _withAgentId(<String, dynamic>{
        'ids': ids,
        'archived': archived,
      }, agentId),
    );
  }

  Future<Map<String, dynamic>> fetchCoreMemory(
    String baseUrl, {
    String? agentId,
  }) async {
    return getMap(baseUrl, _withAgentQuery('/api/memory/core', agentId));
  }

  Future<Map<String, dynamic>> updateCoreMemory(
    String baseUrl, {
    required String key,
    required String value,
    String? agentId,
  }) async {
    return putMap(
      baseUrl,
      '/api/memory/core/$key',
      _withAgentId(<String, dynamic>{'value': value}, agentId),
    );
  }

  Future<void> deleteCoreMemory(
    String baseUrl,
    String key, {
    String? agentId,
  }) async {
    await deleteMap(baseUrl, _withAgentQuery('/api/memory/core/$key', agentId));
  }

  Future<List<Map<String, dynamic>>> fetchConversations(
    String baseUrl, {
    String? agentId,
  }) async {
    return getList(
      baseUrl,
      _withAgentQuery('/api/memory/conversations?limit=12', agentId),
    );
  }

  Future<List<Map<String, dynamic>>> fetchTasks(
    String baseUrl, {
    String? agentId,
  }) async {
    return getList(baseUrl, _withAgentQuery('/api/tasks', agentId));
  }

  Future<List<Map<String, dynamic>>> fetchTaskDeliveryTargets(
    String baseUrl, {
    String? query,
    String? platform,
    String? agentId,
  }) async {
    final params = <String>[
      if (query != null && query.trim().isNotEmpty)
        'q=${Uri.encodeQueryComponent(query.trim())}',
      if (platform != null && platform.trim().isNotEmpty)
        'platform=${Uri.encodeQueryComponent(platform.trim())}',
      if (agentId != null && agentId.trim().isNotEmpty)
        'agentId=${Uri.encodeQueryComponent(agentId.trim())}',
    ];
    final path = params.isEmpty
        ? _withAgentQuery('/api/tasks/delivery-targets', agentId)
        : '/api/tasks/delivery-targets?${params.join('&')}';
    return getList(baseUrl, path);
  }

  Future<Map<String, dynamic>> saveTask(
    String baseUrl, {
    int? id,
    required String name,
    required Map<String, dynamic> rules,
    required String prompt,
    Map<String, dynamic>? taskConfig,
    String? model,
    bool enabled = true,
    String? agentId,
  }) async {
    final payload = _withAgentId(<String, dynamic>{
      'name': name,
      ...rules,
      if (taskConfig != null) 'taskConfig': taskConfig,
      'prompt': prompt,
      'model': model,
      'enabled': enabled,
    }, agentId);
    return _saveByOptionalId(baseUrl, '/api/tasks', id, payload);
  }

  Future<Map<String, dynamic>> updateTask(
    String baseUrl,
    int id,
    Map<String, dynamic> payload,
  ) async {
    return putMap(baseUrl, '/api/tasks/$id', payload);
  }

  /// The triggers and conditions a routine can be put together from.
  Future<Map<String, dynamic>> fetchTaskBlocks(
    String baseUrl, {
    required String language,
    String? agentId,
  }) =>
      getMap(baseUrl, _withAgentQuery('/api/tasks/blocks?lang=$language', agentId));

  /// How a routine with these rules would behave, without saving it.
  Future<Map<String, dynamic>> previewTask(
    String baseUrl, {
    int? id,
    required Map<String, dynamic> rules,
    String? agentId,
  }) => postMap(
    baseUrl,
    '/api/tasks/preview',
    _withAgentId(<String, dynamic>{'taskId': ?id, ...rules}, agentId),
  );

  /// What a trigger with these settings finds right now, value by value.
  Future<Map<String, dynamic>> fetchTaskTriggerValues(
    String baseUrl, {
    required String triggerType,
    required Map<String, dynamic> triggerConfig,
    String? agentId,
  }) {
    return postMap(
      baseUrl,
      '/api/tasks/trigger-values',
      _withAgentId(<String, dynamic>{
        'triggerType': triggerType,
        'triggerConfig': triggerConfig,
      }, agentId),
    );
  }

  Future<Map<String, dynamic>> runSavedTask(String baseUrl, int id) async {
    return _postEmpty(baseUrl, '/api/tasks/$id/run');
  }

  Future<void> deleteTask(String baseUrl, int id) async {
    await deleteMap(baseUrl, '/api/tasks/$id');
  }

  Future<List<Map<String, dynamic>>> fetchMcpServers(
    String baseUrl, {
    String? agentId,
  }) async {
    return getList(baseUrl, _withAgentQuery('/api/mcp', agentId));
  }

  Future<Map<String, dynamic>> transcribeAudio(
    String baseUrl, {
    required String audioBase64,
    String mimeType = 'audio/pcm;rate=16000;channels=1',
  }) {
    return postMap(
      baseUrl,
      '/api/voice-assistant/transcribe',
      <String, dynamic>{'audioBase64': audioBase64, 'mimeType': mimeType},
    );
  }

  Future<Map<String, dynamic>> saveMcpServer(
    String baseUrl, {
    int? id,
    required String name,
    required String command,
    required Map<String, dynamic> config,
    required bool enabled,
    String? agentId,
  }) async {
    final payload = _withAgentId(<String, dynamic>{
      'name': name,
      'command': command,
      'config': config,
      'enabled': enabled,
    }, agentId);
    return _saveByOptionalId(baseUrl, '/api/mcp', id, payload);
  }

  Future<Map<String, dynamic>> startMcpServer(String baseUrl, int id) async {
    return _postEmpty(baseUrl, '/api/mcp/$id/start');
  }

  Future<Map<String, dynamic>> stopMcpServer(String baseUrl, int id) async {
    return _postEmpty(baseUrl, '/api/mcp/$id/stop');
  }

  Future<void> deleteMcpServer(String baseUrl, int id) async {
    await deleteMap(baseUrl, '/api/mcp/$id');
  }

  /// The registry's remote MCP apps, with the agent's connections marked.
  Future<Map<String, dynamic>> fetchMcpCatalog(
    String baseUrl, {
    String? agentId,
  }) {
    return getMap(baseUrl, _withAgentQuery('/api/mcp/catalog', agentId));
  }

  /// The servers a pasted URL, mcp.json or CLI line names.
  Future<Map<String, dynamic>> parseMcpPaste(String baseUrl, String text) {
    return postMap(baseUrl, '/api/mcp/parse', <String, dynamic>{'text': text});
  }

  Future<List<Map<String, dynamic>>> fetchMcpTools(String baseUrl, int id) {
    return getList(baseUrl, '/api/mcp/$id/tools');
  }

  /// Switches tools of a server off for the agent; the rest stay on.
  Future<Map<String, dynamic>> setMcpDisabledTools(
    String baseUrl,
    int id,
    List<String> disabled,
  ) {
    return putMap(baseUrl, '/api/mcp/$id/tools', <String, dynamic>{
      'disabled': disabled,
    });
  }

  Future<Map<String, dynamic>> getMap(
    String baseUrl,
    String path, {
    bool allowUnauthorized = false,
  }) async {
    final response = await _request(
      'GET',
      _resolveUri(baseUrl, path),
      allowUnauthorized: allowUnauthorized,
    );
    if (allowUnauthorized && response.statusCode == 401) {
      return const <String, dynamic>{};
    }
    _throwIfError(response);
    return _asMap(_decodeJson(response.body));
  }

  Future<List<Map<String, dynamic>>> getList(
    String baseUrl,
    String path,
  ) async {
    final response = await _request('GET', _resolveUri(baseUrl, path));
    _throwIfError(response);
    return _asList(_decodeJson(response.body));
  }

  Future<Map<String, dynamic>> postMap(
    String baseUrl,
    String path,
    Map<String, dynamic> payload, {
    bool allowUnauthorized = false,
  }) async {
    final response = await _request(
      'POST',
      _resolveUri(baseUrl, path),
      body: payload,
      allowUnauthorized: allowUnauthorized,
    );
    if (allowUnauthorized && response.statusCode == 401) {
      return const <String, dynamic>{};
    }
    _throwIfError(response);
    return _asMap(_decodeJson(response.body));
  }

  Future<List<Map<String, dynamic>>> postList(
    String baseUrl,
    String path,
    Map<String, dynamic> payload,
  ) async {
    final response = await _request(
      'POST',
      _resolveUri(baseUrl, path),
      body: payload,
    );
    _throwIfError(response);
    return _asList(_decodeJson(response.body));
  }

  Future<Map<String, dynamic>> putMap(
    String baseUrl,
    String path,
    Map<String, dynamic> payload,
  ) async {
    final response = await _request(
      'PUT',
      _resolveUri(baseUrl, path),
      body: payload,
    );
    _throwIfError(response);
    return _asMap(_decodeJson(response.body));
  }

  Future<Map<String, dynamic>> patchMap(
    String baseUrl,
    String path,
    Map<String, dynamic> payload,
  ) async {
    final response = await _request(
      'PATCH',
      _resolveUri(baseUrl, path),
      body: payload,
    );
    _throwIfError(response);
    return _asMap(_decodeJson(response.body));
  }

  Future<Map<String, dynamic>> deleteMap(String baseUrl, String path) async {
    final response = await _request('DELETE', _resolveUri(baseUrl, path));
    _throwIfError(response);
    return _asMap(_decodeJson(response.body));
  }

  Uri _resolveUri(String baseUrl, String path) {
    final trimmed = baseUrl.trim();
    if (trimmed.isEmpty) {
      return Uri.parse(path);
    }
    return Uri.parse(trimmed.replaceFirst(RegExp(r'/$'), '') + path);
  }

  Uri resolveAssetUri(String baseUrl, String path) =>
      _resolveUri(baseUrl, path);

  Future<Uint8List> fetchBinary(String baseUrl, String path) async {
    final response = await _httpClient
        .get(_resolveUri(baseUrl, path))
        .timeout(_requestTimeout);
    _throwIfError(response);
    return response.bodyBytes;
  }

  /// A file for the user to save. [fallbackName] is for one without a name.
  Future<NeoDownload> fetchFile(
    String baseUrl,
    String path, {
    required String fallbackName,
  }) async {
    final response = await _request('GET', _resolveUri(baseUrl, path));
    _throwIfError(response);
    // A name beyond ASCII comes percent-encoded.
    final disposition = response.headers['content-disposition']
        ?.replaceFirstMapped(
          RegExp(r"filename\*=utf-8''([^;]+)", caseSensitive: false),
          (name) => 'filename="${Uri.decodeComponent(name[1]!)}"',
        );
    return NeoDownload(
      bytes: response.bodyBytes,
      filename: NeoDownload.filenameFrom(disposition, fallbackName),
      mimeType: response.headers['content-type'] ?? 'application/octet-stream',
    );
  }

  Future<HttpResponseData> _request(
    String method,
    Uri uri, {
    Map<String, dynamic>? body,
    bool allowUnauthorized = false,
  }) async {
    final headers = <String, String>{
      'Content-Type': 'application/json',
      // Lets the server count API usage by client (web or app); see
      // docs/analytics.md.
      'X-NeoLabs-Client': kIsWeb ? 'web' : 'native',
    };
    final encodedBody = body == null ? null : jsonEncode(body);
    late final Future<HttpResponseData> request;
    switch (method) {
      case 'GET':
        request = _httpClient.get(uri, headers: headers);
      case 'POST':
        request = _httpClient.post(uri, headers: headers, body: encodedBody);
      case 'PUT':
        request = _httpClient.put(uri, headers: headers, body: encodedBody);
      case 'PATCH':
        request = _httpClient.patch(uri, headers: headers, body: encodedBody);
      case 'DELETE':
        request = _httpClient.delete(uri, headers: headers, body: encodedBody);
      default:
        throw BackendException(appStrings.unsupportedMethodArg1(method));
    }
    return _awaitResponse(
      method,
      uri,
      request,
      allowUnauthorized: allowUnauthorized,
    );
  }

  Future<HttpResponseData> _awaitResponse(
    String method,
    Uri uri,
    Future<HttpResponseData> request, {
    required bool allowUnauthorized,
  }) async {
    try {
      final response = await request.timeout(_requestTimeout);
      if (response.statusCode == 401 &&
          !allowUnauthorized &&
          !uri.path.contains('/api/auth/')) {
        onSessionExpired?.call();
      }
      if (response.statusCode >= 400) {
        _log(
          'request.error',
          data: <String, Object?>{
            'method': method,
            'uri': uri.toString(),
            'statusCode': response.statusCode,
          },
        );
      }
      return response;
    } on TimeoutException catch (error, stackTrace) {
      _log(
        'request.timeout',
        data: <String, Object?>{
          'method': method,
          'uri': uri.toString(),
          'allowUnauthorized': allowUnauthorized,
          'timeoutMs': _requestTimeout.inMilliseconds,
        },
        error: error,
        stackTrace: stackTrace,
      );
      throw BackendException(
        appStrings.theNeoagentBackendTookTooLong(uri.path),
      );
    } catch (error, stackTrace) {
      _log(
        'request.failed',
        data: <String, Object?>{
          'method': method,
          'uri': uri.toString(),
          'allowUnauthorized': allowUnauthorized,
        },
        error: error,
        stackTrace: stackTrace,
      );
      final tlsFailure = isTlsHandshakeFailure(error);
      throw BackendException(
        tlsFailure
            ? appStrings.authSecureConnectionFailedArg1(uri.host)
            : _describeTransportError(error, uri),
        code: tlsFailure ? BackendException.tlsHandshakeFailed : null,
      );
    }
  }

  /// Whether [error] is an HTTPS handshake that failed, for example because
  /// the server only speaks plain HTTP on that port.
  static bool isTlsHandshakeFailure(Object error) {
    final lower = error.toString().toLowerCase();
    return lower.contains('handshakeexception') ||
        lower.contains('handshake error') ||
        lower.contains('wrong_version_number') ||
        lower.contains('certificate_verify_failed');
  }

  String _describeTransportError(Object error, Uri uri) {
    final text = error.toString().trim();
    final lower = text.toLowerCase();
    if (lower.contains('xmlhttprequest error') ||
        lower.contains('failed to fetch') ||
        lower.contains('networkerror') ||
        lower.contains('load failed')) {
      return appStrings.theWebAppCouldNotReach2(uri.path);
    }
    if (lower.contains('content security policy') ||
        lower.contains('connect-src')) {
      return appStrings.theBrowserBlockedARequestTo(uri.path);
    }
    if (uri.host == 'localhost' ||
        uri.host == '127.0.0.1' ||
        uri.host == '::1') {
      return appStrings.theNeoagentBackendOnThisComputer +
          appStrings.arg1MakeSureItIsRunning(uri.port);
    }
    return appStrings.requestToArg1FailedBeforeThe(uri.path);
  }

  dynamic _decodeJson(String body) {
    if (body.trim().isEmpty) {
      return const <String, dynamic>{};
    }
    try {
      return jsonDecode(body);
    } on FormatException {
      // An HTML page or other non-JSON answer: wrong address or a proxy page.
      throw _notNeoAgentServer();
    }
  }

  Map<String, dynamic> _asMap(dynamic decoded) {
    if (decoded is Map<String, dynamic>) {
      return decoded;
    }
    if (decoded is Map) {
      return Map<String, dynamic>.from(decoded);
    }
    if (decoded is List) {
      return <String, dynamic>{
        'items': decoded
            .whereType<Object?>()
            .map(
              (item) => item is Map
                  ? Map<String, dynamic>.from(item)
                  : <String, dynamic>{'value': item},
            )
            .toList(),
      };
    }
    return <String, dynamic>{'value': decoded};
  }

  List<Map<String, dynamic>> _asList(dynamic decoded) {
    if (decoded is List) {
      return decoded
          .map(
            (item) => item is Map
                ? Map<String, dynamic>.from(item)
                : <String, dynamic>{'value': item},
          )
          .toList();
    }
    if (decoded is Map<String, dynamic>) {
      final items = decoded['items'];
      if (items is List) {
        return items
            .map(
              (item) => item is Map
                  ? Map<String, dynamic>.from(item)
                  : <String, dynamic>{'value': item},
            )
            .toList();
      }
    }
    return const <Map<String, dynamic>>[];
  }

  void _throwIfError(HttpResponseData response) {
    if (response.statusCode >= 200 && response.statusCode < 300) {
      return;
    }

    var message = appStrings.requestFailedWithHttpArg12(response.statusCode);
    String? code;
    String? httpsUrl;
    try {
      final decoded = _asMap(_decodeJson(response.body));
      message = decoded['error']?.toString() ?? message;
      code = decoded['code']?.toString();
      httpsUrl = decoded['httpsUrl']?.toString();
    } catch (_) {}

    throw BackendException(
      message,
      statusCode: response.statusCode,
      code: code,
      httpsUrl: httpsUrl,
    );
  }

  // ── Tool security ──────────────────────────────────────────────────────────

  Future<Map<String, dynamic>> fetchSecurityPolicies(String baseUrl) async {
    return getMap(baseUrl, '/api/security/policies');
  }

  /// An agent's approval mode: `{agentId, mode, smartAvailable}`.
  Future<Map<String, dynamic>> fetchApprovalMode(
    String baseUrl, {
    String? agentId,
  }) {
    return getMap(baseUrl, _withAgentQuery('/api/security/mode', agentId));
  }

  Future<Map<String, dynamic>> saveApprovalMode(
    String baseUrl,
    String mode, {
    String? agentId,
  }) {
    return putMap(
      baseUrl,
      '/api/security/mode',
      _withAgentId(<String, dynamic>{'mode': mode}, agentId),
    );
  }

  Future<Map<String, dynamic>> fetchApprovalRules(String baseUrl) {
    return getMap(baseUrl, '/api/security/rules');
  }

  /// Saves an allow or deny rule; an empty [agentId] makes it hold for every
  /// agent.
  Future<Map<String, dynamic>> addApprovalRule(
    String baseUrl, {
    required String effect,
    required String tool,
    String pattern = '',
    String agentId = '',
  }) {
    return postMap(baseUrl, '/api/security/rules', <String, dynamic>{
      'effect': effect,
      'tool': tool,
      'pattern': pattern,
      'agentId': agentId,
    });
  }

  Future<Map<String, dynamic>> deleteApprovalRule(String baseUrl, String id) {
    return deleteMap(
      baseUrl,
      '/api/security/rules/${Uri.encodeComponent(id)}',
    );
  }

  /// The owner's website logins kept in NeoAgent; never their passwords.
  Future<Map<String, dynamic>> fetchSavedLogins(String baseUrl) {
    return getMap(baseUrl, '/api/credentials/logins');
  }

  /// Creates a login ([id] empty) or changes one; an empty [password] keeps
  /// the stored one.
  Future<Map<String, dynamic>> saveSavedLogin(
    String baseUrl, {
    String id = '',
    required String url,
    required String username,
    String password = '',
    String label = '',
  }) {
    final payload = <String, dynamic>{
      'url': url,
      'username': username,
      'label': label,
      if (password.isNotEmpty) 'password': password,
    };
    if (id.isEmpty) return postMap(baseUrl, '/api/credentials/logins', payload);
    return putMap(
      baseUrl,
      '/api/credentials/logins/${Uri.encodeComponent(id)}',
      payload,
    );
  }

  Future<Map<String, dynamic>> deleteSavedLogin(String baseUrl, String id) {
    return deleteMap(
      baseUrl,
      '/api/credentials/logins/${Uri.encodeComponent(id)}',
    );
  }

  Future<Map<String, dynamic>> saveSecurityPolicy(
    String baseUrl, {
    required String category,
    required String policy,
  }) async {
    return putMap(baseUrl, '/api/security/policies', <String, dynamic>{
      'category': category,
      'policy': policy,
    });
  }

  Future<Map<String, dynamic>> resolveToolApproval(
    String baseUrl, {
    required String approvalId,
    required String decision,
    required String scope,
    String? runId,
    String? toolName,
    Map<String, dynamic>? toolArgs,
    String? rulePattern,
    bool ruleForAllAgents = false,
  }) async {
    return postMap(
      baseUrl,
      '/api/security/approvals/$approvalId',
      <String, dynamic>{
        'decision': decision,
        'scope': scope,
        if (runId != null) 'runId': runId,
        if (toolName != null) 'toolName': toolName,
        if (toolArgs != null) 'toolArgs': toolArgs,
        if (rulePattern != null) 'pattern': rulePattern,
        if (ruleForAllAgents) 'allAgents': true,
      },
    );
  }

  Future<Map<String, dynamic>> fetchGeofences(String baseUrl) {
    return getMap(baseUrl, '/api/triggers/geofences');
  }

  Future<Map<String, dynamic>> triggerGeofenceEvent(
    String baseUrl, {
    required int fenceId,
    required String transition,
    required double latitude,
    required double longitude,
  }) {
    return postMap(baseUrl, '/api/triggers/geofence', <String, dynamic>{
      'fence_id': fenceId,
      'transition': transition,
      'latitude': latitude,
      'longitude': longitude,
    });
  }
}

class BackendException implements Exception {
  const BackendException(
    this.message, {
    this.statusCode,
    this.code,
    this.httpsUrl,
  });

  /// Client-side codes for failures the server never got to answer.
  static const String notNeoAgentServer = 'NOT_NEOAGENT_SERVER';
  static const String tlsHandshakeFailed = 'TLS_HANDSHAKE_FAILED';

  final String message;
  final int? statusCode;
  final String? code;

  /// Where to sign in instead when the server rejects plain HTTP
  /// (`INSECURE_TRANSPORT`).
  final String? httpsUrl;

  @override
  String toString() => message;
}

/// [NeoAccountTransport] over the app's session and error handling.
class _AccountTransport implements NeoAccountTransport {
  const _AccountTransport(this._client, this._baseUrl);

  final BackendClient _client;
  final String _baseUrl;

  @override
  Future<Map<String, dynamic>> json(
    String method,
    String path, {
    Map<String, dynamic>? body,
  }) async {
    final response = await _client._accountCall(method, _baseUrl, path, body);
    return _client._asMap(_client._decodeJson(response.body));
  }

  @override
  Future<NeoDownload> download(
    String method,
    String path, {
    Map<String, dynamic>? body,
  }) async {
    final response = await _client._accountCall(method, _baseUrl, path, body);
    return NeoDownload(
      bytes: response.bodyBytes,
      filename: NeoDownload.filenameFrom(
        response.headers['content-disposition'],
        'neoagent-data-export.json',
      ),
      mimeType: response.headers['content-type'] ?? 'application/json',
    );
  }
}
