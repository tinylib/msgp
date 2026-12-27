package _generated

//go:generate msgp

//msgp:tuple
type Issue131Point struct {
	X, Y int
}

type (
	//msgp:vartuple
	Issue131Variable struct {
		X, Y int
	}

	Issue131Map struct {
		X, Y int
	}
)
