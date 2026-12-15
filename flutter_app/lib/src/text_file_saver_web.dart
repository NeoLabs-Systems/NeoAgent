import 'dart:async';
import 'dart:js_interop';

import 'package:web/web.dart' as web;

Future<bool> saveTextFile({
  required String fileName,
  required String contents,
  required String dialogTitle,
}) async {
  final blob = web.Blob(
    <JSAny>[contents.toJS].toJS,
    web.BlobPropertyBag(type: 'text/plain;charset=utf-8'),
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
