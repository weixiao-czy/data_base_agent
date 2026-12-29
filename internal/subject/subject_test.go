package subject

import (
	"strings"
	"testing"
)

func TestAliasesRoundTrip(t *testing.T) {
	for _, c := range lexicon {
		for _, s := range []string{c.English, c.Chinese} {
			parts := Split(s)
			if len(parts) != 1 || parts[0].English != c.English {
				t.Errorf("%s: %+v", s, parts)
			}
		}
	}
	for line := range strings.Lines(terms) {
		if strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Split(strings.TrimSpace(line), "\t")
		for _, f := range fields[2:] {
			if FirstConcept(Split(f)).English != fields[1] {
				t.Errorf("invalid alias %s", f)
			}
		}
	}
}
