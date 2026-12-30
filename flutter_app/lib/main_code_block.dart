part of 'main.dart';

/// The code blocks of a message, each with a button that copies it.
class _CodeBlockBuilder extends MarkdownElementBuilder {
  _CodeBlockBuilder(this.style);

  final TextStyle? style;

  @override
  Widget visitText(md.Text text, TextStyle? preferredStyle) =>
      _CodeBlock(code: text.text.trimRight(), style: style);
}

class _CodeBlock extends StatefulWidget {
  const _CodeBlock({required this.code, required this.style});

  final String code;
  final TextStyle? style;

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
            padding: const EdgeInsets.all(8),
            child: Text(widget.code, style: widget.style),
          ),
        ),
      ),
      _CopyButton(
        text: widget.code,
        color: widget.style?.color ?? _textSecondary,
      ),
    ],
  );
}
