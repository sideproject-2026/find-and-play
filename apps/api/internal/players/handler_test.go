package players

import "testing"

func TestNormalizeMobile(t *testing.T) {
	for _, in := range []string{"09171234567", "0917 123 4567", "+63 917-123-4567", "639171234567", "(0917) 123.4567"} {
		if got, ok := normalizeMobile(in); !ok || got != "+639171234567" {
			t.Errorf("%q = %q, %v", in, got, ok)
		}
	}
	for _, in := range []string{"", "9171234567", "0281234567", "0917123456", "091712345678", "+1 415 555 0100", "0917123456a"} {
		if got, ok := normalizeMobile(in); ok {
			t.Errorf("%q was accepted as %q", in, got)
		}
	}
}
