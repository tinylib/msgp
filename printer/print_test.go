package printer

import "testing"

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

	for _, in := range []string{"a,b", "//go:build", "//go:buildtest", "// +build test", "a\nb", "a\rb"} {
		if got, err := normalizeBuildConstraint(in); err == nil {
			t.Errorf("normalizeBuildConstraint(%q) = %q, want an error", in, got)
		}
	}
}
