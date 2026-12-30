import 'dart:typed_data';

Future<bool> saveTextFile({
  required String fileName,
  required String contents,
  required String dialogTitle,
}) async {
  return false;
}

Future<bool> saveBytesFile({
  required String fileName,
  required Uint8List bytes,
  required String mimeType,
  required String dialogTitle,
}) async {
  return false;
}

/// A browser has no such place; it shows files itself.
Future<Uri> keepTemporaryFile({
  required String fileName,
  required Uint8List bytes,
}) => throw UnsupportedError('There are no temporary files here.');
