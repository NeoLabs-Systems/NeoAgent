import 'package:flutter_markdown_plus/flutter_markdown_plus.dart';
import 'package:google_fonts/google_fonts.dart';
import 'package:material_ui/material_ui.dart';
import 'package:url_launcher/url_launcher.dart';

import '../theme/palette.dart';
import 'code_block.dart';

/// Markdown in the app's look. Every Markdown text goes through here, because
/// the package alone gets two things wrong:
///
/// * It looks for the theme of the Flutter SDK's own Material, while the app
///   uses material_ui. It finds none and falls back to dark text on white, so
///   every style is given to it, see [_styleSheet].
/// * It loads images by itself, see [_imageLink].
class AppMarkdown extends StatelessWidget {
  const AppMarkdown(
    this.data, {
    super.key,
    this.style,
    this.selectable = false,
    this.softLineBreak = false,
    this.onOpenLink,
  });

  final String data;

  /// What differs from the app's body text. All else follows from it: headings
  /// from its size, lines and code backgrounds from its color, so that they
  /// show on whatever the text is readable on.
  final TextStyle? style;

  final bool selectable;

  /// Whether a single line break in [data] is one on the screen too.
  final bool softLineBreak;

  final void Function(String link)? onOpenLink;

  @override
  Widget build(BuildContext context) {
    final body = Theme.of(context).textTheme.bodyMedium!
        .copyWith(color: paletteOf(context).textPrimary, height: 1.6)
        .merge(style);
    final code = body.copyWith(
      fontFamily: GoogleFonts.geistMono().fontFamily,
      fontSize: body.fontSize! * 0.92,
    );
    return MarkdownBody(
      data: data,
      selectable: selectable,
      softLineBreak: softLineBreak,
      imageBuilder: _imageLink,
      builders: <String, MarkdownElementBuilder>{
        // The block has a background already, the one that code within a line
        // brings along would show as stripes on it.
        'pre': CodeBlockBuilder(style: code, selectable: selectable),
      },
      onTapLink: onOpenLink == null
          ? null
          : (_, link, _) {
              if (link != null) onOpenLink!(link);
            },
      styleSheet: _styleSheet(body, code),
    );
  }

  static MarkdownStyleSheet _styleSheet(TextStyle body, TextStyle code) {
    final ink = body.color!;
    final line = ink.withValues(alpha: 0.22);
    final well = ink.withValues(alpha: 0.09);
    TextStyle heading(double scale) => body.copyWith(
      fontSize: body.fontSize! * scale,
      fontWeight: FontWeight.w700,
      height: 1.35,
    );
    return MarkdownStyleSheet(
      p: body,
      a: TextStyle(
        color: ink,
        decoration: TextDecoration.underline,
        decorationColor: ink,
      ),
      h1: heading(1.4),
      h2: heading(1.25),
      h3: heading(1.1),
      h4: heading(1),
      h5: heading(1),
      h6: heading(1),
      listBullet: body,
      checkbox: body,
      img: body,
      blockquote: body,
      blockquotePadding: const EdgeInsets.symmetric(horizontal: 12),
      blockquoteDecoration: BoxDecoration(
        border: Border(left: BorderSide(color: line, width: 3)),
      ),
      tableHead: body.copyWith(fontWeight: FontWeight.w700),
      tableBody: body,
      tableBorder: TableBorder.all(color: line),
      tableCellsPadding: const EdgeInsets.symmetric(horizontal: 12, vertical: 6),
      code: code.copyWith(backgroundColor: well),
      codeblockDecoration: BoxDecoration(
        color: well,
        borderRadius: BorderRadius.circular(8),
      ),
      horizontalRuleDecoration: BoxDecoration(
        border: Border(top: BorderSide(color: line)),
      ),
    );
  }

  /// Markdown from the model never loads an image by itself: an image URL
  /// built from private data leaks it to that host the moment it renders. The
  /// image shows as a chip naming its host, and opens only when tapped.
  static Widget _imageLink(Uri uri, String? title, String? alt) {
    final altText = alt?.trim() ?? '';
    final host = uri.host.isNotEmpty ? uri.host : uri.toString();
    final canOpen = uri.scheme == 'https' || uri.scheme == 'http';
    return ActionChip(
      avatar: const Icon(Icons.image_outlined, size: 16),
      label: Text(altText.isEmpty ? host : '$altText · $host'),
      onPressed: canOpen
          ? () => launchUrl(uri, mode: LaunchMode.externalApplication)
          : null,
    );
  }
}
