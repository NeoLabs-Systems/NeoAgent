import 'dart:async';
import 'dart:js_interop';

import 'package:flutter/widgets.dart';
import 'package:web/web.dart' as web;

import 'paste_files.dart';

/// Hands files and pictures pasted while [focusNode] has the focus to
/// [onFiles]. The browser gives them with its paste event, which needs no
/// permission and works without HTTPS; reading the clipboard would need both.
class PasteFiles extends StatefulWidget {
  const PasteFiles({
    super.key,
    required this.focusNode,
    required this.onFiles,
    required this.child,
  });

  final FocusNode focusNode;

  /// Null where files cannot be sent.
  final PastedFilesCallback? onFiles;
  final Widget child;

  @override
  State<PasteFiles> createState() => _PasteFilesState();
}

class _PasteFilesState extends State<PasteFiles> {
  late final JSFunction _listener = _onPaste.toJS;
  final JSBoolean _beforeTheField = true.toJS;

  @override
  void initState() {
    super.initState();
    web.document.addEventListener('paste', _listener, _beforeTheField);
  }

  @override
  void dispose() {
    web.document.removeEventListener('paste', _listener, _beforeTheField);
    super.dispose();
  }

  void _onPaste(web.ClipboardEvent event) {
    final data = event.clipboardData;
    if (data == null ||
        data.files.length == 0 ||
        widget.onFiles == null ||
        !widget.focusNode.hasFocus) {
      return;
    }
    // Cells copied from a spreadsheet come as text, as HTML and as a picture
    // of them, and mean the text. A copied file has its name as text only.
    final types = data.types.toDart.map((type) => type.toDart);
    if (types.contains('text/plain') && types.contains('text/html')) return;
    event
      ..preventDefault()
      ..stopPropagation();
    // The files are gone from the event once it is over.
    unawaited(
      _read(<web.File>[
        for (var i = 0; i < data.files.length; i++) data.files.item(i)!,
      ]),
    );
  }

  Future<void> _read(List<web.File> files) async {
    final read = <PastedFile>[
      for (final file in files)
        PastedFile.bytes(
          file.name,
          (await file.arrayBuffer().toDart).toDart.asUint8List(),
        ),
    ];
    if (mounted) widget.onFiles?.call(read);
  }

  @override
  Widget build(BuildContext context) => widget.child;
}
