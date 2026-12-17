import 'dart:async';
import 'dart:convert';
import 'dart:typed_data';

import 'package:material_ui/material_ui.dart';
import 'package:url_launcher/url_launcher.dart';

import '../../src/error_text.dart';
import '../../src/l10n/app_language.dart';
import '../../src/text_file_saver.dart';
import 'library_data.dart';

/// The stored index never contacts a computer. The workspace is read only
/// after an explicit click and always uses the device pinned by the parent.
class DeviceLibraryView extends StatefulWidget {
  const DeviceLibraryView({super.key, required this.repository});
  final LibraryRepository repository;
  @override
  State<DeviceLibraryView> createState() => _DeviceLibraryState();
}

class _Feed {
  List<LibraryEntry> items = [];
  bool loading = false;
  int? next;
  String? error;
}

class _DeviceLibraryState extends State<DeviceLibraryView> {
  LibraryFilter filter = LibraryFilter.all;
  final search = TextEditingController();
  Timer? debounce;
  DialogRoute<void>? _previewRoute;
  String query = '';
  String? folder, folderDevice;
  int version = 0;
  bool saving = false;
  Map<String, _Feed> feeds = {};

  @override
  void initState() {
    super.initState();
    _reset();
  }

  @override
  void dispose() {
    debounce?.cancel();
    // A dialog lives on the root navigator, not under this account's view.
    // Close only our own route if logout/device replacement removes the owner.
    final route = _previewRoute;
    if (route != null) {
      WidgetsBinding.instance.addPostFrameCallback((_) {
        if (route.isActive) route.navigator?.removeRoute(route);
      });
    }
    search.dispose();
    super.dispose();
  }

  void _reset() {
    version++;
    final names = folder != null
        ? ['workspace']
        : [
            if (filter != LibraryFilter.link) 'artifacts',
            if (filter != LibraryFilter.image) 'history',
            if (filter == LibraryFilter.all || filter == LibraryFilter.link)
              'shares',
          ];
    setState(() => feeds = {for (final n in names) n: _Feed()});
    for (final n in names) {
      unawaited(_load(n));
    }
  }

  Future<void> _load(String source) async {
    final feed = feeds[source]!;
    if (feed.loading) return;
    final generation = version;
    setState(() {
      feed.loading = true;
      feed.error = null;
    });
    try {
      final r = widget.repository;
      final batch = switch (source) {
        'workspace' => LibraryBatch(
          await r.directory(folder!, target: folderDevice),
        ),
        'shares' => await r.shares(filter, query),
        _ => await r.page(source, filter, query, feed.next),
      };
      if (!mounted || generation != version) return;
      setState(() {
        feed.items.addAll(batch.items);
        feed.next = batch.next;
        feed.loading = false;
      });
    } catch (e) {
      if (mounted && generation == version) {
        setState(() {
          feed.loading = false;
          feed.error = formatCaughtError(e);
        });
      }
    }
  }

  void _folder(String? path, {String? target}) {
    if (target != null || path == null) folderDevice = target;
    debounce?.cancel();
    search.clear();
    query = '';
    folder = path;
    filter = LibraryFilter.all;
    _reset();
  }

  void _search(String value) {
    debounce?.cancel();
    debounce = Timer(const Duration(milliseconds: 300), () {
      if (!mounted) return;
      if (folder != null) {
        setState(() => query = value.trim());
      } else {
        query = value.trim();
        _reset();
      }
    });
  }

  String _label(LibraryFilter f) => switch (f) {
    LibraryFilter.all => appStrings.all,
    LibraryFilter.file => appStrings.files,
    LibraryFilter.image => appStrings.deviceLibraryImages,
    LibraryFilter.link => appStrings.deviceLibraryLinks,
  };
  String _source(String s) => switch (s) {
    'workspace' => appStrings.workspaceFiles,
    'artifacts' => appStrings.deviceLibrarySaved,
    'shares' => appStrings.sharedWebPages,
    _ => appStrings.deviceLibraryChat,
  };
  void _notice(String text) {
    if (mounted) {
      ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text(text)));
    }
  }

  Future<void> _download(LibraryEntry entry) async {
    if (saving) return;
    setState(() => saving = true);
    try {
      final data = await widget.repository.bytes(entry);
      if (!mounted) return;
      if (await saveBytesFile(
        fileName: entry.filename,
        bytes: data,
        dialogTitle: appStrings.deviceLibraryDownload,
      )) {
        _notice(appStrings.deviceLibraryDone);
      }
    } catch (e) {
      _notice(formatCaughtError(e));
    } finally {
      if (mounted) setState(() => saving = false);
    }
  }

  Future<void> _open(LibraryEntry entry) async {
    final link = entry.link;
    if (link == null) return;
    try {
      if (!await launchUrl(link, mode: LaunchMode.externalApplication)) {
        _notice(appStrings.somethingWentWrongPleaseTryAgain);
      }
    } catch (e) {
      _notice(formatCaughtError(e));
    }
  }

  Future<void> _preview(LibraryEntry e) async {
    final load =
        e.link == null &&
        e.size <= 4 * 1024 * 1024 &&
        (e.rasterPreview || e.textPreview);
    final bytes = load ? widget.repository.bytes(e) : null;
    final navigator = Navigator.of(context, rootNavigator: true);
    final route = DialogRoute<void>(
      context: context,
      builder: (ctx) => AlertDialog(
        title: Text(e.name, maxLines: 2, overflow: TextOverflow.ellipsis),
        content: SizedBox(
          width: 520,
          child: e.link != null
              ? SelectableText(e.link.toString())
              : bytes == null
              ? Text(appStrings.cannotPreview)
              : FutureBuilder<Uint8List>(
                  future: bytes,
                  builder: (context, snapshot) {
                    if (snapshot.hasError) {
                      return Text(formatCaughtError(snapshot.error!));
                    }
                    final data = snapshot.data;
                    if (data == null) {
                      return const Center(
                        heightFactor: 2,
                        child: CircularProgressIndicator(),
                      );
                    }
                    return e.rasterPreview
                        ? Image.memory(
                            data,
                            fit: BoxFit.contain,
                            cacheWidth: 1000,
                            errorBuilder: (_, _, _) =>
                                Text(appStrings.cannotPreview),
                          )
                        : SingleChildScrollView(
                            child: SelectableText(
                              utf8.decode(
                                    data.take(32768).toList(),
                                    allowMalformed: true,
                                  ) +
                                  (data.length > 32768 ? '…' : ''),
                            ),
                          );
                  },
                ),
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(ctx),
            child: Text(appStrings.close),
          ),
          TextButton(
            onPressed: () {
              Navigator.pop(ctx);
              if (e.link != null) {
                unawaited(_open(e));
              } else {
                unawaited(_download(e));
              }
            },
            child: Text(
              e.link != null
                  ? appStrings.open
                  : appStrings.deviceLibraryDownload,
            ),
          ),
        ],
      ),
    );
    _previewRoute = route;
    try {
      await navigator.push(route);
    } finally {
      if (identical(_previewRoute, route)) _previewRoute = null;
    }
  }

  Widget _tile(LibraryEntry e) {
    final details = [
      if (e.context.isNotEmpty) e.context,
      if (e.link != null) e.link.toString(),
      if (e.size > 0) appStrings.arg1Bytes(e.size),
    ].join(' · ');
    return ListTile(
      leading: Icon(
        e.directory
            ? Icons.folder_outlined
            : e.image
            ? Icons.image_outlined
            : e.link != null
            ? Icons.link
            : Icons.description_outlined,
      ),
      title: Text(e.name, maxLines: 1, overflow: TextOverflow.ellipsis),
      subtitle: details.isEmpty
          ? null
          : Text(details, maxLines: 2, overflow: TextOverflow.ellipsis),
      onTap: e.directory ? () => _folder(e.path) : () => _preview(e),
      trailing: e.directory
          ? null
          : Row(
              mainAxisSize: MainAxisSize.min,
              children: [
                if (e.originPath != null)
                  IconButton(
                    icon: const Icon(Icons.folder_open),
                    tooltip: appStrings.openFolder,
                    onPressed: () {
                      final parts = e.originPath!.split('/')..removeLast();
                      _folder(parts.join('/'), target: e.originDevice);
                    },
                  ),
                IconButton(
                  tooltip: e.link != null
                      ? appStrings.open
                      : appStrings.deviceLibraryDownload,
                  icon: Icon(
                    e.link != null
                        ? Icons.open_in_new
                        : Icons.download_outlined,
                  ),
                  onPressed: e.link != null
                      ? () => _open(e)
                      : saving
                      ? null
                      : () => _download(e),
                ),
              ],
            ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final live = folder != null;
    final entries = <Widget Function()>[];
    for (final pair in feeds.entries) {
      final feed = pair.value;
      final items = live
          ? feed.items.where(
              (e) =>
                  (e.directory ||
                      filter == LibraryFilter.all ||
                      e.kind == filter.name) &&
                  e.name.toLowerCase().contains(query.toLowerCase()),
            )
          : feed.items;
      if (feeds.length > 1 &&
          (items.isNotEmpty ||
              feed.loading ||
              feed.error != null ||
              feed.next != null)) {
        entries.add(
          () => Padding(
            padding: const EdgeInsets.only(top: 12),
            child: Text(
              _source(pair.key),
              style: Theme.of(context).textTheme.titleSmall,
            ),
          ),
        );
      }
      for (final item in items) {
        entries.add(() => _tile(item));
      }
      if (feed.loading) entries.add(() => const LinearProgressIndicator());
      if (feed.error != null) {
        entries.add(
          () => ListTile(
            title: Text(feed.error!),
            trailing: TextButton(
              onPressed: () => _load(pair.key),
              child: Text(appStrings.retry),
            ),
          ),
        );
      }
      if (!feed.loading && feed.error == null && feed.next != null) {
        entries.add(
          () => TextButton(
            onPressed: () => _load(pair.key),
            child: Text(appStrings.showMore),
          ),
        );
      }
    }
    return CustomScrollView(
      slivers: [
        SliverToBoxAdapter(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Wrap(
                alignment: WrapAlignment.spaceBetween,
                crossAxisAlignment: WrapCrossAlignment.center,
                children: [
                  if (live)
                    TextButton.icon(
                      icon: const Icon(Icons.arrow_back),
                      onPressed: () {
                        final parts = folder!.split('/')
                          ..removeWhere((s) => s.isEmpty || s == '.');
                        if (parts.isEmpty) {
                          _folder(null);
                        } else {
                          parts.removeLast();
                          _folder(parts.join('/'));
                        }
                      },
                      label: Text(appStrings.back),
                    ),
                  Text(
                    live
                        ? '${folderDevice ?? widget.repository.device} / ${folder!}'
                        : appStrings.sessions,
                    style: Theme.of(context).textTheme.titleMedium,
                  ),
                  if (!live)
                    TextButton.icon(
                      onPressed: () => _folder(''),
                      icon: const Icon(Icons.folder_open),
                      label: Text(appStrings.deviceLibraryBrowse),
                    ),
                  IconButton(
                    onPressed: _reset,
                    tooltip: appStrings.refresh,
                    icon: const Icon(Icons.refresh),
                  ),
                ],
              ),
              TextField(
                controller: search,
                onChanged: _search,
                decoration: InputDecoration(
                  prefixIcon: const Icon(Icons.search),
                  labelText: appStrings.search,
                ),
              ),
              Wrap(
                spacing: 8,
                children: LibraryFilter.values
                    .where((f) => !live || f != LibraryFilter.link)
                    .map(
                      (f) => ChoiceChip(
                        label: Text(_label(f)),
                        selected: f == filter,
                        onSelected: (_) {
                          filter = f;
                          if (live) {
                            setState(() {});
                          } else {
                            _reset();
                          }
                        },
                      ),
                    )
                    .toList(),
              ),
            ],
          ),
        ),
        if (entries.isEmpty)
          SliverFillRemaining(
            hasScrollBody: false,
            child: Center(child: Text(appStrings.nothingMatches)),
          )
        else
          SliverList.builder(
            itemCount: entries.length,
            itemBuilder: (_, index) => entries[index](),
          ),
      ],
    );
  }
}
