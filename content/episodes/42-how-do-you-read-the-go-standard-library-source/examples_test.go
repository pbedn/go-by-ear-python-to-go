package episode42

import (
	"strings"
	"testing"
)

func TestConfigurationCut(t *testing.T) {
	for _, c := range []struct {
		input, sep, before, after string
		found                     bool
	}{
		{"mode=", "=", "mode", "", true},
		{"mode", "=", "mode", "", false},
		{"url=a=b", "=", "url", "a=b", true},
		{"mode", "", "", "mode", true},
		{"", "", "", "", true},
		{"żółć=tak", "=", "żółć", "tak", true},
	} {
		a, b, ok := strings.Cut(c.input, c.sep)
		if a != c.before || b != c.after || ok != c.found {
			t.Errorf("Cut(%q,%q) = %q,%q,%t; want %q,%q,%t", c.input, c.sep, a, b, ok, c.before, c.after, c.found)
		}
	}
}
