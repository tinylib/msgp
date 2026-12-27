package _generated

import (
	"testing"

	"github.com/tinylib/msgp/msgp"
)

func TestIssue131TupleWireFormat(t *testing.T) {
	point := Issue131Point{X: 4, Y: 8}
	b, err := point.MarshalMsg(nil)
	if err != nil {
		t.Fatal(err)
	}
	if n, _, err := msgp.ReadArrayHeaderBytes(b); err != nil || n != 2 {
		t.Fatalf("expected a pair, got %x (%v)", b, err)
	}
	var variable Issue131Variable
	if rest, err := variable.UnmarshalMsg(b); err != nil || len(rest) != 0 || variable != Issue131Variable(point) {
		t.Fatalf("decoding pair: %+v, rest %x, error %v", variable, rest, err)
	}
	var short Issue131Variable
	one := msgp.AppendInt(msgp.AppendArrayHeader(nil, 1), point.X)
	if _, err := short.UnmarshalMsg(one); err != nil || short.X != point.X || short.Y != 0 {
		t.Fatalf("decoding shorter tuple: %+v, error %v", short, err)
	}
	b, err = Issue131Map(point).MarshalMsg(nil)
	if err != nil {
		t.Fatal(err)
	}
	if n, _, err := msgp.ReadMapHeaderBytes(b); err != nil || n != 2 {
		t.Fatalf("expected a map, got %x (%v)", b, err)
	}
}
