package stack

var B []int
var A []int

var gestes []string

func noterGestes(geste string) {
	gestes = append(gestes, geste)
}

func Gestes() []string {
	return append([]string(nil), gestes...)
}

func Initialize(values []int) {
	A = append([]int(nil), values...)
	B = nil
	gestes = nil
}

func Sa()  { sa() }
func Sb()  { sb() }
func Ss()  { ss() }
func Pa()  { pa() }
func Pb()  { pb() }
func Ra()  { ra() }
func Rb()  { rb() }
func Rr()  { rr() }
func Rra() { rra() }
func Rrb() { rrb() }
func Rrr() { rrr() }

func sa() {
	if len(A) >= 2 {
		A[0], A[1] = A[1], A[0]
		noterGestes("sa")
	}
	return
}

func sb() {
	if len(B) >= 2 {
		B[0], B[1] = B[1], B[0]
		noterGestes("sb")
	}
	return
}

func ss() {
	changed := false
	if len(A) >= 2 {
		A[0], A[1] = A[1], A[0]
		changed = true
	}
	if len(B) >= 2 {
		B[0], B[1] = B[1], B[0]
		changed = true
	}
	if changed {
		noterGestes("ss")
	}
}

func pa() {
	if len(B) > 0 {
		haut := B[0]
		B = B[1:]
		A = append([]int{haut}, A...)
		noterGestes("pa")
	}
	return
}

func pb() {
	if len(A) > 0 {
		haut := A[0]
		A = A[1:]
		B = append([]int{haut}, B...)
		noterGestes("pb")
	}
	return
}

func ra() {
	if len(A) >= 2 {
		A = append(A[1:], A[0])
		noterGestes("ra")
	}
	return
}

func rb() {
	if len(B) >= 2 {
		B = append(B[1:], B[0])
		noterGestes("rb")
	}
	return
}

func rr() {
	changed := false
	if len(A) >= 2 {
		A = append(A[1:], A[0])
		changed = true
	}
	if len(B) >= 2 {
		B = append(B[1:], B[0])
		changed = true
	}
	if changed {
		noterGestes("rr")
	}
}

func rra() {
	if len(A) >= 2 {
		fond := A[len(A)-1]
		A = append([]int{fond}, A[:len(A)-1]...)
		noterGestes("rra")
	}
	return
}

func rrb() {
	if len(B) >= 2 {
		fond := B[len(B)-1]
		B = append([]int{fond}, B[:len(B)-1]...)
		noterGestes("rrb")
	}
	return
}

func rrr() {
	changed := false
	if len(A) >= 2 {
		fond := A[len(A)-1]
		A = append([]int{fond}, A[:len(A)-1]...)
		changed = true
	}
	if len(B) >= 2 {
		fond := B[len(B)-1]
		B = append([]int{fond}, B[:len(B)-1]...)
		changed = true
	}
	if changed {
		noterGestes("rrr")
	}
}
