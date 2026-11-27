package stack

import (
	"reflect"
	"testing"
)

func TestStackOperationsAndRecordedGestes(t *testing.T) {
	Initialize([]int{1, 2, 3})

	Ra()
	Rra()
	Pb()
	Pa()

	if want := []int{1, 2, 3}; !reflect.DeepEqual(A, want) {
		t.Fatalf("stack A = %v, want %v", A, want)
	}
	if len(B) != 0 {
		t.Fatalf("stack B = %v, want empty", B)
	}

	wantGestes := []string{"ra", "rra", "pb", "pa"}
	gestes := Gestes()
	if !reflect.DeepEqual(gestes, wantGestes) {
		t.Fatalf("Gestes() = %v, want %v", gestes, wantGestes)
	}
	gestes[0] = "modified"
	if got := Gestes()[0]; got != "ra" {
		t.Fatalf("changing returned gestes changed internal history: first move = %q", got)
	}
}
