part of 'main.dart';

/// A picture that an agent put into an answer by its path: a file of its
/// workspace, or one the server keeps. It is the entry the library has of it,
/// and looks and opens the same.
class _AnswerPicture extends StatefulWidget {
  const _AnswerPicture({
    required this.controller,
    required this.runId,
    required this.path,
    required this.alt,
  });

  final NeoAgentController controller;

  /// The run that answered; it knows on which computer the path is.
  final String runId;
  final String path;
  final String alt;

  @override
  State<_AnswerPicture> createState() => _AnswerPictureState();
}

class _AnswerPictureState extends State<_AnswerPicture>
    with AutomaticKeepAliveClientMixin {
  late Future<LibraryEntry> _entry = _find();

  /// Scrolling away and back neither asks again nor moves the messages.
  @override
  bool get wantKeepAlive => true;

  Future<LibraryEntry> _find() =>
      widget.controller.library.named(widget.path, runId: widget.runId);

  @override
  void didUpdateWidget(_AnswerPicture oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.path != widget.path || oldWidget.runId != widget.runId) {
      _entry = _find();
    }
  }

  String _label(String why) =>
      '${widget.alt.ifEmpty(widget.path.split('/').last)} · $why';

  @override
  Widget build(BuildContext context) {
    super.build(context);
    final controller = widget.controller;
    return FutureBuilder<LibraryEntry>(
      future: _entry,
      builder: (context, answer) {
        if (answer.connectionState != ConnectionState.done) {
          return const _LoadingPlaceholder();
        }
        if (answer.error case final error?) {
          return Tooltip(
            message: appStrings.retry,
            child: _LibraryButton(
              controller: controller,
              icon: Icons.broken_image_outlined,
              label: _label(controller.libraryError(error)),
              onPressed: () async => setState(() {
                _entry = _find();
              }),
            ),
          );
        }
        final entry = answer.data!;
        return _LibraryPicture(
          controller: controller,
          entry: entry,
          label: widget.alt,
          notShown: _LibraryButton(
            controller: controller,
            icon: Icons.download_rounded,
            label: _label(appStrings.libraryNoPreview),
            onPressed: () => controller.downloadLibraryEntry(entry),
          ),
        );
      },
    );
  }
}
