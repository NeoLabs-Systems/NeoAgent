import 'dart:ui';

import 'package:flutter/foundation.dart';
import 'package:flutter/services.dart';
import 'package:material_ui/material_ui.dart';

/// Lets the text of [child] be marked and copied. In a browser Flutter leaves
/// the menu for marked text to the browser, and on a touch screen the browser
/// shows none. A button takes its place there.
class MarkableText extends StatefulWidget {
  const MarkableText({
    super.key,
    required this.copyLabel,
    required this.child,
    this.inBrowser = kIsWeb,
  });

  final String copyLabel;
  final Widget child;
  final bool inBrowser;

  @override
  State<MarkableText> createState() => _MarkableTextState();
}

class _MarkableTextState extends State<MarkableText> {
  final _area = GlobalKey<SelectionAreaState>();
  bool _touched = false;
  String _marked = '';

  void _mark(String text) {
    final shown = _marked.isNotEmpty;
    _marked = text;
    if (shown != text.isNotEmpty) setState(() {});
  }

  void _copy() {
    Clipboard.setData(ClipboardData(text: _marked));
    _area.currentState?.selectableRegion.clearSelection();
  }

  @override
  Widget build(BuildContext context) {
    final area = SelectionArea(
      key: _area,
      onSelectionChanged: (content) => _mark(content?.plainText ?? ''),
      child: widget.child,
    );
    if (!widget.inBrowser) return area;
    return Listener(
      onPointerDown: (event) =>
          _touched = event.kind == PointerDeviceKind.touch,
      child: Stack(
        fit: StackFit.passthrough,
        children: <Widget>[
          area,
          if (_touched && _marked.isNotEmpty)
            Positioned(
              left: 0,
              right: 0,
              bottom: 14,
              child: Center(
                child: FilledButton.icon(
                  onPressed: _copy,
                  icon: const Icon(Icons.copy_rounded, size: 18),
                  label: Text(widget.copyLabel),
                ),
              ),
            ),
        ],
      ),
    );
  }
}
