package printer

import (
	"bytes"
	"fmt"
	"go/build/constraint"
	"hash/crc32"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"

	"github.com/tinylib/msgp/gen"
	"github.com/tinylib/msgp/parse"
	"golang.org/x/tools/imports"
)

var Logf func(s string, v ...any)

// Options holds optional settings for PrintFileWithOptions.
type Options struct {
	// TestBuildConstraint, when non-empty, is a build constraint expression
	// (for example "test" or "integration && !race") written as a //go:build
	// line at the top of the generated test file. It is always validated, but
	// only written when tests are generated. A leading "//go:build" prefix is
	// accepted and dropped.
	TestBuildConstraint string
}

// PrintFile prints the methods for the provided list
// of elements to the given file name and canonical
// package path.
func PrintFile(file string, f *parse.FileSet, mode gen.Method) error {
	return PrintFileWithOptions(file, f, mode, Options{})
}

// PrintFileWithOptions is like PrintFile, but applies the given Options.
func PrintFileWithOptions(file string, f *parse.FileSet, mode gen.Method, opts Options) error {
	testBuild, err := normalizeBuildConstraint(opts.TestBuildConstraint)
	if err != nil {
		return err
	}

	out, tests, err := generate(file, f, mode, testBuild)
	if err != nil {
		return err
	}

	// we'll run goimports on the main file
	// in another goroutine, and run it here
	// for the test file. empirically, this
	// takes about the same amount of time as
	// doing them in serial when GOMAXPROCS=1,
	// and faster otherwise.
	res := goformat(file, out.Bytes())
	if tests != nil {
		testfile := strings.TrimSuffix(file, ".go") + "_test.go"
		err = format(testfile, tests.Bytes())
		if err != nil {
			return err
		}
		if Logf != nil {
			Logf("Wrote and formatted \"%s\"\n", testfile)
		}
	}
	err = <-res
	if err != nil {
		os.WriteFile(file+".broken", out.Bytes(), os.ModePerm)
		if Logf != nil {
			Logf("Error: %s. Wrote broken output to %s\n", err, file+".broken")
		}

		return err
	}
	return nil
}

func format(file string, data []byte) error {
	out, err := imports.Process(file, data, nil)
	if err != nil {
		return err
	}
	return os.WriteFile(file, out, 0o600)
}

func goformat(file string, data []byte) <-chan error {
	out := make(chan error, 1)
	go func(file string, data []byte, end chan error) {
		end <- format(file, data)
		if Logf != nil {
			Logf("Wrote and formatted \"%s\"\n", file)
		}
	}(file, data, out)
	return out
}

func dedupImports(imp []string) []string {
	m := make(map[string]struct{})
	for i := range imp {
		m[imp[i]] = struct{}{}
	}
	r := []string{}
	for k := range m {
		r = append(r, k)
	}
	return r
}

// normalizeBuildConstraint validates expr as a build constraint expression,
// as it would appear after "//go:build ", and returns it in canonical form.
// A leading "//go:build" is tolerated, so the whole line may be passed.
// An empty (or all-blank) expr yields an empty result and no error.
func normalizeBuildConstraint(expr string) (string, error) {
	expr = strings.TrimSpace(expr)
	if rest, ok := strings.CutPrefix(expr, "//go:build"); ok && (rest == "" || rest[0] == ' ' || rest[0] == '\t') {
		expr = strings.TrimSpace(rest)
		if expr == "" {
			return "", fmt.Errorf("invalid build constraint %q: empty expression", "//go:build")
		}
	}
	if expr == "" {
		return "", nil
	}

	// constraint.Parse would reject this as well, but with a less helpful
	// message.
	if strings.ContainsAny(expr, "\r\n") {
		return "", fmt.Errorf("invalid build constraint %q: must be a single line", expr)
	}

	x, err := constraint.Parse("//go:build " + expr)
	if err != nil {
		hint := ""
		switch {
		case strings.Contains(expr, "+build"):
			hint = ` ("// +build" syntax is not supported; pass an expression such as "test" or "a && !b")`
		case strings.HasPrefix(expr, "//"):
			hint = ` (pass the expression only, e.g. "test" or "a && !b")`
		case strings.Contains(expr, ","):
			hint = ` (use "&&" or "||" to combine tags, not ",")`
		}
		return "", fmt.Errorf("invalid build constraint %q: %w%s", expr, err, hint)
	}
	return x.String(), nil
}

func generate(file string, f *parse.FileSet, mode gen.Method, testBuild string) (*bytes.Buffer, *bytes.Buffer, error) {
	outbuf := bytes.NewBuffer(make([]byte, 0, 4096))
	writePkgHeader(outbuf, f.Package)

	myImports := []string{"github.com/tinylib/msgp/msgp"}
	for _, imp := range f.Imports {
		if imp.Name != nil {
			// have an alias, include it.
			myImports = append(myImports, imp.Name.Name+` `+imp.Path.Value)
		} else {
			myImports = append(myImports, imp.Path.Value)
		}
	}
	dedup := dedupImports(myImports)
	writeImportHeader(outbuf, dedup...)

	writeLimitConstants(outbuf, file, f)

	var testbuf *bytes.Buffer
	var testwr io.Writer
	if mode&gen.Test == gen.Test {
		testbuf = bytes.NewBuffer(make([]byte, 0, 4096))
		if testBuild != "" {
			// Keep the constraint in its own comment group, separate from the generated-code marker that follows.
			fmt.Fprintf(testbuf, "//go:build %s\n\n", testBuild)
		}
		writePkgHeader(testbuf, f.Package)
		if mode&(gen.Encode|gen.Decode) != 0 {
			writeImportHeader(testbuf, "bytes", "github.com/tinylib/msgp/msgp", "testing")
		} else {
			writeImportHeader(testbuf, "github.com/tinylib/msgp/msgp", "testing")
		}
		testwr = testbuf
	}
	return outbuf, testbuf, f.PrintTo(gen.NewPrinter(mode, outbuf, testwr))
}

func writePkgHeader(b *bytes.Buffer, name string) {
	// write generated code marker
	// https://github.com/tinylib/msgp/issues/229
	// https://golang.org/s/generatedcode
	b.WriteString("// Code generated by github.com/tinylib/msgp DO NOT EDIT.\n\n")
	b.WriteString("package ")
	b.WriteString(name)
	b.WriteString("\n\n")
}

func writeImportHeader(b *bytes.Buffer, imports ...string) {
	b.WriteString("import (\n")
	for _, im := range imports {
		if im[len(im)-1] == '"' {
			// support aliased imports
			fmt.Fprintf(b, "\t%s\n", im)
		} else {
			fmt.Fprintf(b, "\t%q\n", im)
		}
	}
	b.WriteString(")\n\n")
}

// generateFilePrefix creates a deterministic, unique prefix for constants based on the file name
func generateFilePrefix(filename string) string {
	base := filepath.Base(filename)
	hash := crc32.ChecksumIEEE([]byte(base))
	return fmt.Sprintf("z%08x", hash)
}

func writeLimitConstants(b *bytes.Buffer, file string, f *parse.FileSet) {
	if f.ArrayLimit != math.MaxUint32 || f.MapLimit != math.MaxUint32 {
		prefix := generateFilePrefix(file)
		b.WriteString("// Size limits for msgp deserialization\n")
		b.WriteString("const (\n")
		if f.ArrayLimit != math.MaxUint32 {
			fmt.Fprintf(b, "\t%slimitArrays = %d\n", prefix, f.ArrayLimit)
		}
		if f.MapLimit != math.MaxUint32 {
			fmt.Fprintf(b, "\t%slimitMaps = %d\n", prefix, f.MapLimit)
		}
		b.WriteString(")\n\n")

		// Store the prefix in FileSet so generators can use it
		f.LimitPrefix = prefix
	}
}
