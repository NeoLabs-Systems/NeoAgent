import 'dart:async';
import 'dart:convert';
import 'dart:js_interop';
import 'dart:typed_data';

import 'package:web/web.dart' as web;

Future<bool> saveTextFile({
  required String fileName,
  required String contents,
  required String dialogTitle,
}) {
  return saveBytesFile(
    fileName: fileName,
    bytes: utf8.encode(contents),
    mimeType: 'text/plain;charset=utf-8',
    dialogTitle: dialogTitle,
  );
}

Future<bool> saveBytesFile({
  required String fileName,
  required Uint8List bytes,
  required String mimeType,
  required String dialogTitle,
}) async {
  final blob = web.Blob(
    <JSAny>[bytes.toJS].toJS,
    web.BlobPropertyBag(type: mimeType),
  );
  final url = web.URL.createObjectURL(blob);
  final anchor = web.HTMLAnchorElement()
    ..href = url
    ..download = fileName;
  anchor.click();
  // The browser reads the blob after this frame; release it a moment later.
  Timer(const Duration(seconds: 5), () => web.URL.revokeObjectURL(url));
  return true;
}

/// A browser has no such place; it shows files itself.
Future<Uri> keepTemporaryFile({
  required String fileName,
  required Uint8List bytes,
}) => throw UnsupportedError('There are no temporary files here.');
