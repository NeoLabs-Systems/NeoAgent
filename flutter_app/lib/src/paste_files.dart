import 'dart:typed_data';

export 'paste_files_io.dart'
    if (dart.library.js_interop) 'paste_files_web.dart';

/// A file or picture from the clipboard: a picture copied somewhere is only
/// there as [bytes], a file copied in a file manager has a [path].
class PastedFile {
  const PastedFile.bytes(this.name, Uint8List this.bytes) : path = null;
  const PastedFile.path(this.name, String this.path) : bytes = null;

  final String name;
  final Uint8List? bytes;
  final String? path;
}

typedef PastedFilesCallback = void Function(List<PastedFile> files);
