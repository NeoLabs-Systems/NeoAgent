import 'dart:js_interop';

import 'package:material_ui/material_ui.dart';
import 'package:web/web.dart' as web;

import 'canvas_message.dart';

bool get canvasPageSupported => true;

/// The page of a canvas, in a frame of the browser.
class CanvasPage extends StatefulWidget {
  const CanvasPage({
    super.key,
    required this.address,
    required this.onMessage,
    required this.onLoaded,
    required this.onFailed,
    this.interactive = true,
  });

  final Uri address;
  final ValueChanged<CanvasMessage> onMessage;
  final VoidCallback onLoaded;

  /// Never called here: a browser does not tell why a frame stays empty.
  final VoidCallback onFailed;

  /// Off while something of the app lies over the page: the frame would take
  /// its clicks.
  final bool interactive;

  @override
  State<CanvasPage> createState() => _CanvasPageState();
}

class _CanvasPageState extends State<CanvasPage> {
  web.HTMLIFrameElement? _frame;
  late final JSFunction _listener = _onMessage.toJS;

  @override
  void initState() {
    super.initState();
    web.window.addEventListener('message', _listener);
  }

  @override
  void didUpdateWidget(CanvasPage oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.address != widget.address) {
      _frame?.src = widget.address.toString();
    }
    _applyInteractive();
  }

  @override
  void dispose() {
    web.window.removeEventListener('message', _listener);
    super.dispose();
  }

  void _applyInteractive() =>
      _frame?.style.pointerEvents = widget.interactive ? 'auto' : 'none';

  void _onMessage(web.MessageEvent event) {
    final frame = _frame?.contentWindow;
    if (frame == null || event.source != frame) return;
    final data = event.data;
    if (!data.isA<JSString>()) return;
    final message = CanvasMessage.parse((data as JSString).toDart);
    if (message != null) widget.onMessage(message);
  }

  @override
  Widget build(BuildContext context) => HtmlElementView.fromTagName(
    tagName: 'iframe',
    onElementCreated: (element) {
      _frame = (element as web.HTMLIFrameElement)
        ..src = widget.address.toString()
        ..allow = 'fullscreen; clipboard-write'
        ..style.border = '0'
        ..style.width = '100%'
        ..style.height = '100%'
        ..onload = ((web.Event _) {
          if (mounted) widget.onLoaded();
        }).toJS;
      _applyInteractive();
    },
  );
}

/// Something of the app that lies over a canvas, such as a menu. An element of
/// its own under it takes the clicks before the frame does.
class OverCanvas extends StatelessWidget {
  const OverCanvas({super.key, required this.child});

  final Widget child;

  @override
  Widget build(BuildContext context) => Stack(
    children: <Widget>[
      Positioned.fill(
        child: ExcludeSemantics(
          child: HtmlElementView.fromTagName(tagName: 'div'),
        ),
      ),
      child,
    ],
  );
}
