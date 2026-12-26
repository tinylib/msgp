package msgp

import (
	"bytes"
	"io"
	"math"
	"testing"
)

// Lengths of 2 GiB and more don't fit into an int on 32 bit platforms.
func TestHugeLengths(t *testing.T) {
	if math.MaxInt != math.MaxInt32 {
		t.Skip("needs a 32 bit platform, e.g. GOARCH=386")
	}
	inputs := map[string][]byte{
		"str32":       {mstr32, 0xff, 0xff, 0xff, 0xff, 1, 2, 3},
		"str32 2GiB":  {mstr32, 0x80, 0, 0, 0, 1, 2, 3},
		"bin32":       {mbin32, 0xff, 0xff, 0xff, 0xff, 1, 2, 3},
		"bin32 wraps": {mbin32, 0xff, 0xff, 0xff, 0xfe, 1, 2, 3},
		"bin32 2GiB":  {mbin32, 0x80, 0, 0, 0, 1, 2, 3},
		"ext32":       {mext32, 0xff, 0xff, 0xff, 0xff, 5, 1, 2, 3},
		"ext32 2GiB":  {mext32, 0x7f, 0xff, 0xff, 0xfa, 5, 1, 2, 3},
		"map32 wraps": {mmap32, 0x80, 0, 0, 0, 1, 2, 3},
		"array32":     {marray32, 0xff, 0xff, 0xff, 0xff, 1, 2, 3},
	}
	reader := func(b []byte) *Reader { return NewReader(bytes.NewReader(b)) }
	funcs := map[string]func(b []byte) error{
		"ReadIntfBytes":        func(b []byte) error { _, _, err := ReadIntfBytes(b); return err },
		"Skip":                 func(b []byte) error { _, err := Skip(b); return err },
		"UnmarshalAsJSON":      func(b []byte) error { _, err := UnmarshalAsJSON(io.Discard, b); return err },
		"Raw":                  func(b []byte) error { var r Raw; _, err := r.UnmarshalMsg(b); return err },
		"CopyToJSON":           func(b []byte) error { _, err := CopyToJSON(io.Discard, bytes.NewReader(b)); return err },
		"Reader.ReadIntf":      func(b []byte) error { _, err := reader(b).ReadIntf(); return err },
		"Reader.Skip":          func(b []byte) error { return reader(b).Skip() },
		"Reader.ReadMapKeyPtr": func(b []byte) error { _, err := reader(b).ReadMapKeyPtr(); return err },
	}
	for in, b := range inputs {
		for name, f := range funcs {
			t.Run(name+"/"+in, func(t *testing.T) {
				defer func() {
					if r := recover(); r != nil {
						t.Errorf("panic: %v", r)
					}
				}()
				// CopyToJSON accepts truncated input on all platforms.
				if err := f(b); err == nil && name != "CopyToJSON" {
					t.Error("no error")
				}
			})
		}
	}
}
