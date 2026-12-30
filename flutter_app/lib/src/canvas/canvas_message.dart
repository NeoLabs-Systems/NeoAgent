import 'dart:convert';

/// What the page of a canvas tells the app around it.
sealed class CanvasMessage {
  const CanvasMessage();

  /// Reads a message, or null for anything the app does not know. What an
  /// agent built can also send some, so nothing in one is taken on trust.
  static CanvasMessage? parse(String raw) {
    final Object? message;
    try {
      message = jsonDecode(raw);
    } on FormatException {
      return null;
    }
    if (message is! Map) return null;
    return switch (message) {
      {'type': 'mention', 'text': final String text} => CanvasMention(text),
      {'type': 'save', 'path': final String path} => CanvasSave(path),
      {'type': 'close'} => const CanvasClose(),
      {'type': 'minimize'} => const CanvasMinimize(),
      {'type': 'expired'} => const CanvasExpired(),
      _ => null,
    };
  }
}

/// The user wants to write about something they picked.
class CanvasMention extends CanvasMessage {
  const CanvasMention(this.text);
  final String text;
}

/// The user wants a file; only sent to an app that has to fetch it itself.
class CanvasSave extends CanvasMessage {
  const CanvasSave(this.path);

  /// Where the file is, from the page's own address.
  final String path;
}

class CanvasClose extends CanvasMessage {
  const CanvasClose();
}

/// The chat gets the room; the canvas waits as it is.
class CanvasMinimize extends CanvasMessage {
  const CanvasMinimize();
}

/// The page may no longer ask the server and has to be opened anew.
class CanvasExpired extends CanvasMessage {
  const CanvasExpired();
}
