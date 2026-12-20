package socialvideo

import "testing"

func TestSRTKeepsSpokenPunctuationAndDecimalCommas(t *testing.T) {
	for _, s := range []struct{ label, start, end string }{
		{"comma timestamps", "00:00:00,000", "00:00:02,000"},
		{"dot timestamps", "00:00:00.000", "00:00:02.000"},
	} {
		t.Run(s.label, func(t *testing.T) {
			const spoken = "Ja, das sind 2,5 Liter."
			raw := "1\r\n" + s.start + " --> " + s.end + "\r\n" + spoken + "\r\n"
			got, err := ParseCaptionText(raw, "srt")
			if err != nil || got != spoken {
				t.Fatalf("transcript = %q (%v), want %q", got, err, spoken)
			}
		})
	}
}
