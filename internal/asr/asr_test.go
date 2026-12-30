package asr

import "testing"

func TestTranscriptSpacing(t *testing.T) {
	if got := transcript([]Word{{Text: "你"}, {Text: "好", Join: true}, {Text: "world"}, {Text: "!", Join: true}}); got != "你好 world!" {
		t.Fatal(got)
	}
}
