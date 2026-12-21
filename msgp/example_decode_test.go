package msgp_test

import (
	"bytes"
	"fmt"

	"github.com/tinylib/msgp/msgp"
)

func ExampleDecode_stream() {
	values := []int{7, 21, 42}
	var data []byte
	for _, v := range values {
		data = msgp.AppendInt(data, v)
	}

	// Reuse the reader so bytes read ahead are available to the next call.
	r := msgp.NewReader(bytes.NewReader(data))
	for range values {
		var n msgp.Number
		if err := n.DecodeMsg(r); err != nil {
			fmt.Println(err)
			return
		}
		fmt.Println(n.String())
	}
	// Output:
	// 7
	// 21
	// 42
}
