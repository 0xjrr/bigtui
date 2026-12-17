package sqlparse

import (
	"strings"
	"testing"
)

func TestFormatPreservesLiterals(t *testing.T) {
	input := "select 'a,b;from',`select`,r'foo' -- from here\nfrom `my-project.d.t` where id>=1"
	formatted := Format(input)
	for _, part := range []string{"'a,b;from'", "`select`", "r'foo'", "-- from here\nFROM", "WHERE id>=1"} {
		if !strings.Contains(formatted, part) {
			t.Fatal(formatted)
		}
	}
	if Format(formatted) != formatted {
		t.Fatal("format is not idempotent")
	}
}
