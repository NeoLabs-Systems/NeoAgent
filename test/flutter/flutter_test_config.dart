import 'dart:async';

import 'package:flutter/foundation.dart';
import 'package:flutter/painting.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:google_fonts/google_fonts.dart';

/// Pre-loads the bundled Geist / GeistMono font weights before VM widget tests
/// run so `FontLoader`'s `fontsChange` system message does not schedule a late
/// `RelayoutWhenSystemFontsChangeMixin` frame callback during test teardown.
Future<void> testExecutable(FutureOr<void> Function() testMain) async {
  TestWidgetsFlutterBinding.ensureInitialized();
  GoogleFonts.config.allowRuntimeFetching = false;
  if (!kIsWeb) {
    for (final weight in const [
      FontWeight.w300,
      FontWeight.w400,
      FontWeight.w500,
      FontWeight.w600,
      FontWeight.w700,
      FontWeight.w800,
    ]) {
      GoogleFonts.geist(fontWeight: weight);
    }
    for (final weight in const [
      FontWeight.w400,
      FontWeight.w500,
      FontWeight.w600,
      FontWeight.w700,
    ]) {
      GoogleFonts.geistMono(fontWeight: weight);
    }
    await GoogleFonts.pendingFonts();
  }
  await testMain();
}
