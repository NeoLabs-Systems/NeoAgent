package workspace

import "testing"

func TestReplaceLinesKeepsEndings(t *testing.T) {
	for _, c := range []struct {
		name, content string
		start, end    int
		replacement   string
		want          string
		total         int
	}{
		{"middle", "a\nb\nc\n", 2, 2, "B1\nB2", "a\nB1\nB2\nc\n", 4},
		{"crlf stays crlf", "a\r\nb\r\nc\r\n", 2, 2, "B1\nB2\n", "a\r\nB1\r\nB2\r\nc\r\n", 4},
		{"no final newline", "a\nb", 2, 2, "B\n", "a\nB", 2},
		{"delete", "a\nb\nc\n", 2, 2, "", "a\nc\n", 2},
		{"delete the last line without a final newline", "a\r\nb", 2, 2, "", "a", 1},
		{"mixed endings elsewhere are untouched", "a\nb\r\nc\n", 3, 3, "C", "a\nb\r\nC\r\n", 3},
		{"empty file", "", 1, 1, "new", "new", 1},
	} {
		got, err := ReplaceLines(c.content, c.start, c.end, c.replacement)
		if err != nil || got.Content != c.want || got.TotalLines != c.total {
			t.Errorf("%s: %q total %d err %v, want %q total %d", c.name, got.Content, got.TotalLines, err, c.want, c.total)
		}
	}
	if _, err := ReplaceLines("a\nb\n", 2, 9, "x"); err == nil || err.Error() != "line range 2-9 is outside file with 2 lines" {
		t.Errorf("range past the end: %v", err)
	}
}

func TestEditsKeepCRLF(t *testing.T) {
	for _, c := range []struct{ name, content, old, new, want string }{
		{"one line becomes two", "a\r\nb\r\n", "b", "b1\nb2", "a\r\nb1\r\nb2\r\n"},
		{"plain newlines match", "a\r\nb\r\nc", "a\nb", "x\ny", "x\r\ny\r\nc"},
		{"a bare-newline part keeps bare newlines", "a\nb\nc\r\n", "a\nb", "x\ny", "x\ny\nc\r\n"},
	} {
		got := ApplyEdits(c.content, []Edit{{OldText: c.old, NewText: c.new}})
		if !got.Modified || got.Content != c.want {
			t.Errorf("%s: %q, want %q", c.name, got.Content, c.want)
		}
	}
}
