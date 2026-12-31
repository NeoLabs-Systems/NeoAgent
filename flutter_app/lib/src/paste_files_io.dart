import 'dart:async';

import 'package:flutter/foundation.dart';
import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';
import 'package:pasteboard/pasteboard.dart';

import 'paste_files.dart';

/// Hands files and pictures pasted into [child]'s text field to [onFiles].
/// Text is pasted by the field as ever.
class PasteFiles extends StatelessWidget {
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
  Widget build(BuildContext context) => Actions(
    actions: <Type, Action<Intent>>{
      if (onFiles case final onFiles?) PasteTextIntent: _PasteAction(onFiles),
    },
    child: child,
  );
}

class _PasteAction extends Action<PasteTextIntent> {
  _PasteAction(this.onFiles);

  final PastedFilesCallback onFiles;

  @override
  void invoke(PasteTextIntent intent) {
    final field = callingAction;
    unawaited(
      _files().then((files) {
        files.isEmpty ? field?.invoke(intent) : onFiles(files);
      }),
    );
  }

  /// Files come first, because a copied file is on the clipboard with its name
  /// as text. A picture comes after text: cells copied from a spreadsheet are
  /// there as both, and mean the text.
  Future<List<PastedFile>> _files() async {
    try {
      final paths = switch (defaultTargetPlatform) {
        TargetPlatform.macOS ||
        TargetPlatform.windows ||
        TargetPlatform.linux => await Pasteboard.files(),
        _ => const <String>[],
      };
      if (paths.isNotEmpty) {
        return <PastedFile>[
          for (final path in paths)
            PastedFile.path(path.split(RegExp(r'[/\\]')).last, path),
        ];
      }
      if (await Clipboard.hasStrings()) return const <PastedFile>[];
      final picture = await Pasteboard.image;
      return <PastedFile>[
        if (picture != null && picture.isNotEmpty)
          PastedFile.bytes('image.png', picture),
      ];
    } on Exception catch (error) {
      debugPrint('Could not read files from the clipboard: $error');
      return const <PastedFile>[];
    }
  }
}
