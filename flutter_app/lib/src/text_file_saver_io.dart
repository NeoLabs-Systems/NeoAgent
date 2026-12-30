import 'dart:convert';
import 'dart:io';
import 'dart:typed_data';

import 'package:file_picker/file_picker.dart';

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
  // Mobile pickers write the bytes themselves; desktop ones return a path.
  if (Platform.isAndroid || Platform.isIOS) {
    final saved = await FilePicker.platform.saveFile(
      dialogTitle: dialogTitle,
      fileName: fileName,
      bytes: bytes,
    );
    return saved != null;
  }
  final destination = await FilePicker.platform.saveFile(
    dialogTitle: dialogTitle,
    fileName: fileName,
  );
  if (destination == null) return false;
  await File(destination).writeAsBytes(bytes, flush: true);
  return true;
}

/// Puts a file where another app can open it from, and returns its address. The
/// system clears that place itself.
Future<Uri> keepTemporaryFile({
  required String fileName,
  required Uint8List bytes,
}) async {
  final folder = await Directory.systemTemp.createTemp('neoagent-');
  final name = fileName.replaceAll(RegExp(r'[/\\:*?"<>|\x00-\x1f]'), '_');
  final file = File('${folder.path}${Platform.pathSeparator}$name');
  await file.writeAsBytes(bytes, flush: true);
  return file.uri;
}
