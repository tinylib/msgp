package printer

import (
	"strings"
	"testing"
)

func TestNormalizeBuildConstraint(t *testing.T) {
	for in, want := range map[string]string{
		"":                 "",
		"   ":              "",
		"test":             "test",
		"!race":            "!race",
		"a&&(b||c)":        "a && (b || c)",
		" linux && amd64":  "linux && amd64",
		"//go:build test":  "test",
		"//go:build\ta||b": "a || b",
	} {
		got, err := normalizeBuildConstraint(in)
		if err != nil {
			t.Errorf("normalizeBuildConstraint(%q): unexpected error: %v", in, err)
			continue
		}
		if got != want {
			t.Errorf("normalizeBuildConstraint(%q) = %q, want %q", in, got, want)
		}
	}

	for in, hint := range map[string]string{
		"a,b":            `not ","`,
		"//go:build":     "empty expression",
		"//go:buildtest": "pass the expression only",
		"// +build test": `"// +build" syntax is not supported`,
		"a\nb":           "single line",
		"a\rb":           "single line",
	} {
		got, err := normalizeBuildConstraint(in)
		if err == nil {
			t.Errorf("normalizeBuildConstraint(%q) = %q, want an error", in, got)
			continue
		}
		if !strings.Contains(err.Error(), hint) {
			t.Errorf("normalizeBuildConstraint(%q) error %q does not contain %q", in, err, hint)
		}
	}
}
