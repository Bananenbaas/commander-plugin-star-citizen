package catalog

import "testing"

func TestCleanDropsWhatTurnsOrBreaksText(t *testing.T) {
	for in, want := range map[string]string{
		"Deliver \u202eograc\u202c to Lorville": "Deliver ograc to Lorville",
		"\u2066Port\u2069 \u200eOlisar\u200f":   "Port Olisar",
		"first\u2028second\u2029third":          "firstsecondthird",
		"Área 18 – 東京":                          "Área 18 – 東京",
	} {
		if got := clean(in); got != want {
			t.Errorf("%q: got %q, want %q", in, got, want)
		}
	}
}
