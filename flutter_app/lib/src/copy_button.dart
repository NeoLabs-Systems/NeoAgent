import 'dart:async';

import 'package:flutter/services.dart';
import 'package:material_ui/material_ui.dart';

import 'l10n/app_language.dart';

/// Copies [text], and says for a moment that it did.
class CopyButton extends StatefulWidget {
  const CopyButton({super.key, required this.text, required this.color});

  final String text;
  final Color color;

  @override
  State<CopyButton> createState() => _CopyButtonState();
}

class _CopyButtonState extends State<CopyButton> {
  Timer? _said;

  Future<void> _copy() async {
    await Clipboard.setData(ClipboardData(text: widget.text));
    if (!mounted) return;
    _said?.cancel();
    setState(() {
      _said = Timer(const Duration(seconds: 2), () {
        if (mounted) setState(() => _said = null);
      });
    });
  }

  @override
  void dispose() {
    _said?.cancel();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => IconButton(
    tooltip: _said == null ? appStrings.copy : appStrings.sharedMessagingCopied,
    onPressed: _copy,
    visualDensity: VisualDensity.compact,
    constraints: const BoxConstraints.tightFor(width: 32, height: 32),
    padding: EdgeInsets.zero,
    icon: Icon(
      _said == null ? Icons.copy_rounded : Icons.check_rounded,
      size: 15,
      color: widget.color,
    ),
  );
}
