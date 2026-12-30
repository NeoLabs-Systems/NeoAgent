import 'package:flutter_markdown_plus/flutter_markdown_plus.dart';
import 'package:markdown/markdown.dart' as md;
import 'package:material_ui/material_ui.dart';

import '../copy_button.dart';

/// The code blocks of a Markdown text, each with a button that copies it.
class CodeBlockBuilder extends MarkdownElementBuilder {
  CodeBlockBuilder({required this.style, required this.selectable});

  final TextStyle style;
  final bool selectable;

  @override
  Widget visitText(md.Text text, TextStyle? preferredStyle) => _CodeBlock(
    code: text.text.trimRight(),
    style: style,
    selectable: selectable,
  );
}

class _CodeBlock extends StatefulWidget {
  const _CodeBlock({
    required this.code,
    required this.style,
    required this.selectable,
  });

  final String code;
  final TextStyle style;
  final bool selectable;

  @override
  State<_CodeBlock> createState() => _CodeBlockState();
}

class _CodeBlockState extends State<_CodeBlock> {
  final ScrollController _scroll = ScrollController();

  @override
  void dispose() {
    _scroll.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => Row(
    mainAxisSize: MainAxisSize.min,
    crossAxisAlignment: CrossAxisAlignment.start,
    children: <Widget>[
      Flexible(
        child: Scrollbar(
          controller: _scroll,
          child: SingleChildScrollView(
            controller: _scroll,
            scrollDirection: Axis.horizontal,
            padding: const EdgeInsets.all(12),
            child: widget.selectable
                ? SelectableText(widget.code, style: widget.style)
                : Text(widget.code, style: widget.style),
          ),
        ),
      ),
      CopyButton(text: widget.code, color: widget.style.color!),
    ],
  );
}
