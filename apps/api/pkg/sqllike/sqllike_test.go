package sqllike

import "testing"

func TestOpKeepsCaseInsensitiveMatchingWhereCaseExists(t *testing.T) {
	for keyword, want := range map[string]string{
		"萝莉": "LIKE", "さくら": "LIKE", "2077": "LIKE", "\\%": "LIKE",
		"Fate": "ILIKE", "千恋a": "ILIKE", "ＦＡＴＥ": "ILIKE", "é": "ILIKE", "Привет": "ILIKE",
	} {
		if got := Op(keyword); got != want {
			t.Errorf("Op(%q) = %s, want %s", keyword, got, want)
		}
	}
}
