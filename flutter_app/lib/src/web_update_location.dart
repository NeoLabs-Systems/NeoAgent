/// Only the legacy Flutter worker for this app is ours to retire. A shared
/// origin can have independent workers for other paths; a registration can
/// also have an unrelated worker installing alongside its old active one.
bool ownsLegacyWebWorker({
  required Uri appBase,
  required Uri? scope,
  required Iterable<String> scriptUrls,
}) {
  if ((appBase.scheme != 'https' && appBase.scheme != 'http') ||
      !appBase.hasAuthority ||
      !appBase.path.endsWith('/app/') ||
      scope != appBase ||
      scriptUrls.isEmpty) {
    return false;
  }
  final expected = appBase.resolve('flutter_service_worker.js');
  return scriptUrls.every((value) {
    final uri = Uri.tryParse(value);
    return uri != null &&
        uri.scheme == expected.scheme &&
        uri.authority == expected.authority &&
        uri.path == expected.path;
  });
}

Uri webUpdateReloadLocation(Uri current, String nonce) => current.replace(
  queryParameters: {...current.queryParametersAll, 'reload': nonce},
);
