import 'dart:convert';
import 'dart:typed_data';

import '../../src/backend_client.dart';

enum LibraryFilter { all, image, file, link }

Uri? externalLibraryLink(String value) {
  final uri = Uri.tryParse(value);
  return uri != null &&
          {'http', 'https'}.contains(uri.scheme) &&
          uri.host.isNotEmpty &&
          uri.userInfo.isEmpty
      ? uri
      : null;
}

class LibraryEntry {
  const LibraryEntry({
    required this.name,
    required this.kind,
    this.id = '',
    this.mime = '',
    this.size = 0,
    this.context = '',
    this.link,
    this.inline,
    this.path,
    this.originPath,
    this.originDevice,
  });
  final String name, kind, id, mime, context;
  final int size;
  final Uri? link;
  final String? inline, path, originPath, originDevice;
  bool get directory => kind == 'directory';
  bool get image => kind == 'image';
  bool get textPreview =>
      inline != null ||
      mime.startsWith('text/') ||
      RegExp(
        r'\.(txt|md|csv|json|yaml|yml|log|mmd)$',
        caseSensitive: false,
      ).hasMatch(name);
  bool get rasterPreview =>
      image && !name.toLowerCase().endsWith('.svg') && mime != 'image/svg+xml';
  String get filename {
    final safe = name
        .split(RegExp(r'[/\\]'))
        .last
        .replaceAll(RegExp(r'[\x00-\x1f<>:"|?*]'), '_')
        .trim();
    return safe.isEmpty || safe == '.' || safe == '..' ? 'download' : safe;
  }

  static LibraryEntry? fromJson(Map row) {
    final id = row['id'], name = row['name'], kind = row['kind'];
    if (id is! String ||
        name is! String ||
        !{'link', 'file', 'image'}.contains(kind)) {
      return null;
    }
    final uri = kind == 'link'
        ? externalLibraryLink(row['link']?.toString() ?? '')
        : null;
    if (kind == 'link' && uri == null) return null;
    return LibraryEntry(
      id: id,
      name: name,
      kind: kind as String,
      link: uri,
      inline: row['text'] as String?,
      mime: row['mime']?.toString() ?? '',
      size: row['size'] as int? ?? 0,
      originPath: row['workspacePath'] as String?,
      originDevice: row['workspaceDevice'] as String?,
      context: [
        row['device'],
        row['session'],
      ].whereType<String>().where((s) => s.isNotEmpty).join(' · '),
    );
  }

  static LibraryEntry? workspace(Map row, String target) {
    final path = row['path'], name = row['name'], type = row['type'];
    if (path is! String ||
        name is! String ||
        !{'directory', 'file'}.contains(type)) {
      return null;
    }
    final image = RegExp(
      r'\.(png|jpe?g|gif|webp|bmp|svg)$',
      caseSensitive: false,
    ).hasMatch(name);
    return LibraryEntry(
      path: path,
      originDevice: target,
      name: name,
      kind: type == 'directory'
          ? 'directory'
          : image
          ? 'image'
          : 'file',
      size: row['size'] as int? ?? 0,
      context: '$target · $path',
    );
  }
}

class LibraryBatch {
  const LibraryBatch(this.items, [this.next]);
  final List<LibraryEntry> items;
  final int? next;
}

class LibraryRepository {
  const LibraryRepository(this.client, this.baseUrl, this.device);
  final BackendClient client;
  final String baseUrl, device;

  Future<LibraryBatch> page(
    String source,
    LibraryFilter filter,
    String query,
    int? before,
  ) async {
    final uri = Uri(
      path: '/api/artifacts/library',
      queryParameters: {
        'source': source,
        'kind': filter.name,
        'q': query,
        if (before != null) 'before': before.toString(),
      },
    );
    final result = await client.getMap(baseUrl, uri.toString());
    return LibraryBatch(
      (result['items'] as List)
          .whereType<Map>()
          .map(LibraryEntry.fromJson)
          .whereType<LibraryEntry>()
          .toList(),
      result['next'] as int?,
    );
  }

  Future<LibraryBatch> shares(LibraryFilter filter, String query) async {
    if (filter != LibraryFilter.all && filter != LibraryFilter.link) {
      return const LibraryBatch([]);
    }
    final result = await client.fetchWebShares(baseUrl);
    final items = <LibraryEntry>[];
    if (result['enabled'] == true && result['allowed'] == true) {
      for (final share in (result['shares'] as List? ?? []).whereType<Map>()) {
        final uri = externalLibraryLink(share['url']?.toString() ?? '');
        if (uri == null) continue;
        final name = share['name']?.toString() ?? uri.host;
        if (!('$name $uri').toLowerCase().contains(query.toLowerCase())) {
          continue;
        }
        items.add(LibraryEntry(name: name, kind: 'link', link: uri));
      }
    }
    return LibraryBatch(items);
  }

  Future<List<LibraryEntry>> directory(String path, {String? target}) async {
    final result = await client.fetchWorkspaceDirectory(
      baseUrl,
      path: path,
      deviceTarget: target ?? device,
    );
    return (result['entries'] as List)
        .whereType<Map>()
        .map((row) => LibraryEntry.workspace(row, target ?? device))
        .whereType<LibraryEntry>()
        .toList();
  }

  Future<Uint8List> bytes(LibraryEntry item) {
    final inline = item.inline;
    if (inline != null) return Future.value(utf8.encode(inline));
    // Both routes are constructed locally; never send an authenticated
    // request to a URL from a message or the listing response.
    if (item.link != null || item.directory) throw StateError('Not a file');
    final path = item.path;
    return client.fetchBinary(
      baseUrl,
      path == null
          ? '/api/artifacts/${Uri.encodeComponent(item.id)}/content'
          : client.workspaceDownloadPath(
              path,
              deviceTarget: item.originDevice ?? device,
            ),
    );
  }
}
