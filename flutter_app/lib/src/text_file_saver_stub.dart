import 'dart:convert';
import 'dart:typed_data';

Future<bool> saveTextFile({
  required String fileName,
  required String contents,
  required String dialogTitle,
}) => saveBytesFile(
  fileName: fileName,
  bytes: utf8.encode(contents),
  dialogTitle: dialogTitle,
);

Future<bool> saveBytesFile({
  required String fileName,
  required Uint8List bytes,
  required String dialogTitle,
}) async {
  return false;
}
