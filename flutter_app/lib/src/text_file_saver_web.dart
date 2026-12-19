import 'dart:async';
import 'dart:js_interop';
import 'dart:typed_data';

import 'package:web/web.dart' as web;

Future<bool> saveTextFile({
  required String fileName,
  required String contents,
  required String dialogTitle,
}) => _saveBlob(
  fileName,
  web.Blob(
    <JSAny>[contents.toJS].toJS,
    web.BlobPropertyBag(type: 'text/plain;charset=utf-8'),
  ),
);

Future<bool> saveBytesFile({
  required String fileName,
  required Uint8List bytes,
  required String dialogTitle,
}) => _saveBlob(
  fileName,
  web.Blob(
    <JSAny>[bytes.toJS].toJS,
    web.BlobPropertyBag(type: 'application/octet-stream'),
  ),
);

Future<bool> _saveBlob(String fileName, web.Blob blob) async {
  final url = web.URL.createObjectURL(blob);
  final anchor = web.HTMLAnchorElement()
    ..href = url
    ..download = fileName;
  anchor.click();
  // The browser reads the blob after this frame; release it a moment later.
  Timer(const Duration(seconds: 5), () => web.URL.revokeObjectURL(url));
  return true;
}
