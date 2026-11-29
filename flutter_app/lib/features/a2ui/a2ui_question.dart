import 'package:a2ui_core/a2ui_core.dart';
import 'package:a2ui_flutter/a2ui_flutter.dart';
import 'package:a2ui_flutter/basic_catalog.dart';
import 'package:flutter/material.dart';
import 'package:flutter_markdown/flutter_markdown.dart';

/// Called with a renderer-to-agent `action` message and the surface's data
/// model when the person answers a question.
typedef A2uiAnswer =
    void Function(
      Map<String, dynamic> message,
      Map<String, dynamic>? dataModel,
    );

/// A question the agent asked as an A2UI surface, rendered from its
/// `createSurface` message with the basic catalog.
///
/// Once [answered], the surface stays visible with what was picked but takes
/// no more input. A message the renderer cannot process shows [fallback].
class A2uiQuestion extends StatefulWidget {
  const A2uiQuestion({
    super.key,
    required this.createSurface,
    required this.answered,
    required this.fallback,
    this.onAnswer,
  });

  final Map<String, dynamic> createSurface;
  final bool answered;
  final Widget fallback;
  final A2uiAnswer? onAnswer;

  @override
  State<A2uiQuestion> createState() => _A2uiQuestionState();
}

class _A2uiQuestionState extends State<A2uiQuestion> {
  MessageProcessor<ComponentImplementation>? _processor;
  SurfaceModel<ComponentImplementation>? _surface;

  @override
  void initState() {
    super.initState();
    _load();
  }

  @override
  void didUpdateWidget(A2uiQuestion oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (_surfaceId(oldWidget.createSurface) !=
        _surfaceId(widget.createSurface)) {
      _processor?.dispose();
      _surface = null;
      _load();
    }
  }

  static String? _surfaceId(Map<String, dynamic> message) {
    final body = message['createSurface'];
    return body is Map ? body['surfaceId']?.toString() : null;
  }

  void _load() {
    final processor = MessageProcessor<ComponentImplementation>(
      catalogs: [basicCatalog()],
      onAction: _answer,
    );
    _processor = processor;
    processor.model.onSurfaceCreated.subscribe((surface) {
      if (mounted) setState(() => _surface = surface);
    });
    try {
      processor.processMessages([widget.createSurface]);
    } on A2uiError catch (error) {
      debugPrint('A2UI surface rejected: ${error.code}: ${error.message}');
    }
  }

  void _answer(A2uiRendererAction action) {
    final onAnswer = widget.onAnswer;
    if (onAnswer == null || widget.answered) return;
    final model = _surface?.dataModel.get('/');
    onAnswer(<String, dynamic>{
      'version': A2uiProtocolVersion.v1_0.jsonValue,
      'action': action.toJson(),
    }, model is Map ? Map<String, dynamic>.from(model) : null);
  }

  @override
  void dispose() {
    _processor?.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final surface = _surface;
    if (surface == null) return widget.fallback;
    final locked = widget.answered || widget.onAnswer == null;
    return IgnorePointer(
      ignoring: locked,
      child: AnimatedOpacity(
        duration: const Duration(milliseconds: 200),
        opacity: widget.answered ? 0.6 : 1,
        child: A2uiMarkdown(
          builder: (context, markdown, style) => MarkdownBody(
            data: markdown,
            styleSheet: MarkdownStyleSheet.fromTheme(
              Theme.of(context),
            ).copyWith(p: style),
          ),
          child: A2uiSurface(key: ObjectKey(surface), surface: surface),
        ),
      ),
    );
  }
}
