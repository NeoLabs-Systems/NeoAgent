import 'dart:io';

import 'package:flutter/services.dart';

const MethodChannel _shared = MethodChannel('neoagent/shared_files');

/// Reads a file of this device: a path, or on Android the address another app
/// shared it under.
Future<Uint8List> readDeviceFile(String uri) async {
  if (!uri.startsWith('content://')) return File(uri).readAsBytes();
  return (await _shared.invokeMethod<Uint8List>('read', uri))!;
}
