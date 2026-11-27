package solver

import (
	"Push_Swap/internal/stack"
	"reflect"
	"sort"
	"testing"
)

func TestSort5(t *testing.T) {
	tests := [][]int{
		{},
		{1},
		{2, 1},
		{3, 2, 1},
		{3, 1, 2},
		{2, 3, 1},
		{2, 1, 3},
		{1, 3, 2},
		{1, 2, 3},
		{4, 3, 2, 1},
		{5, 4, 3, 2, 1},
		{2, 5, 1, 4, 3},
		{1, 2, 3, 4, 5},
	}

	for _, input := range tests {
		Sort5(input)

		want := append([]int(nil), input...)
		sort.Ints(want)
		if !reflect.DeepEqual(stack.A, want) {
			t.Errorf("Sort5(%v) left stack A as %v; want %v", input, stack.A, want)
		}
		if len(stack.B) != 0 {
			t.Errorf("Sort5(%v) left stack B as %v", input, stack.B)
		}
		if !IsSorted() {
			t.Errorf("Sort5(%v) did not sort the stack", input)
		}
	}
}
