package parse

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/tinylib/msgp/gen"
)

func TestTupleDeclarationComments(t *testing.T) {
	const src = `package p
// Point is encoded as a pair.
//msgp:tuple
type Point struct{ X, Y int }

//msgp:tuple
type (
	Plain struct{ X int }

	//msgp:vartuple
	Variable struct{ X int }

	//msgp:tuple
	Fixed struct{ X int }
)

//msgp:tuple

type Detached struct{ X int }

//msgp:tuple Named Other
type Unrelated struct{ X int }
type Named struct{ X int }
type Other struct{ X int }
`
	dir := t.TempDir()
	file := filepath.Join(dir, "p.go")
	if err := os.WriteFile(file, []byte(src), 0600); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{file, dir} {
		fs, err := File(path, false, nil)
		if err != nil {
			t.Fatal(err)
		}
		for name, tuple := range map[string]bool{
			"Point": true, "Plain": false, "Variable": true, "Fixed": true,
			"Detached": false, "Unrelated": false, "Named": true, "Other": true,
		} {
			st, ok := fs.Identities[name].(*gen.Struct)
			if !ok {
				t.Fatalf("%s: missing struct %s", path, name)
			}
			if st.AsTuple != tuple || st.AsVarTuple != (name == "Variable") {
				t.Errorf("%s: %s: tuple=%t, vartuple=%t", path, name, st.AsTuple, st.AsVarTuple)
			}
		}
	}
}

func TestTupleDirectiveTargets(t *testing.T) {
	const src = `package p
//msgp:tuple
type hidden struct{ X int }

//msgp:tuple
type Alias = hidden

//msgp:tuple
type (
	Single struct{ X int }
)

//msgp:tuple
var value Single

//msgp:tuple
type Generic[T any] struct{ X T }

//msgp:ignore Single
`
	file, err := parser.ParseFile(token.NewFileSet(), "p.go", src, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"tuple hidden", "tuple", "tuple", "tuple", "tuple Generic", "ignore Single"}
	if got := yieldComments(file); !slices.Equal(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestNilable(t *testing.T) {
	const src = `package p
type Str string
type Named Str
type St struct{ A int }
type Alias = St
type Bytes []byte
type Arr [4]byte
type Ptr *int
type unexported string
type Cyc1 Cyc2
type Cyc2 Cyc1
`
	f, err := parser.ParseFile(token.NewFileSet(), "p.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	fs := &FileSet{declared: make(map[string]ast.Expr)}
	fs.addDeclared(f)
	ast.FileExports(f)
	for name, want := range map[string]bool{
		"Str": false, "Named": false, "St": false, "Alias": false, "Arr": false,
		"unexported": false, "int": false, "string": false,
		"Bytes": true, "Ptr": true, "any": true, "error": true,
		"Unknown": true, "ext.Bytes": true, "Cyc1": true,
	} {
		if got := fs.nilable(ast.NewIdent(name)); got != want {
			t.Errorf("nilable(%s) = %v, want %v", name, got, want)
		}
	}
}
