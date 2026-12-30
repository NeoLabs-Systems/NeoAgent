/// The rows of a table of comma, semicolon or tab separated values, at most
/// [most] of them.
List<List<String>> parseCsv(String text, {int most = 200}) {
  final separator = _separator(text);
  final rows = <List<String>>[];
  var row = <String>[];
  final cell = StringBuffer();
  var quoted = false;

  void endCell() {
    row.add(cell.toString());
    cell.clear();
  }

  void endRow() {
    endCell();
    if (row.length > 1 || row.first.isNotEmpty) rows.add(row);
    row = <String>[];
  }

  for (var i = 0; i < text.length && rows.length < most; i++) {
    final char = text[i];
    if (quoted) {
      if (char != '"') {
        cell.write(char);
      } else if (i + 1 < text.length && text[i + 1] == '"') {
        cell.write('"');
        i++;
      } else {
        quoted = false;
      }
    } else if (char == '"' && cell.isEmpty) {
      quoted = true;
    } else if (char == separator) {
      endCell();
    } else if (char == '\n') {
      endRow();
    } else if (char != '\r') {
      cell.write(char);
    }
  }
  if (rows.length < most && (cell.isNotEmpty || row.isNotEmpty)) endRow();
  return rows;
}

/// The separator the first line has most of.
String _separator(String text) {
  final end = text.indexOf('\n');
  final line = end < 0 ? text : text.substring(0, end);
  var best = ',';
  for (final separator in const <String>[';', '\t']) {
    if (separator.allMatches(line).length > best.allMatches(line).length) {
      best = separator;
    }
  }
  return best;
}
