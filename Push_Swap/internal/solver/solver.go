package solver

import "Push_Swap/internal/stack"

func Sort5(values []int) {
	stack.Initialize(values)

	for len(stack.A) > 3 {
		minPos := 0
		for i := 1; i < len(stack.A); i++ {
			if stack.A[i] < stack.A[minPos] {
				minPos = i
			}
		}

		if minPos <= len(stack.A)/2 {
			for i := 0; i < minPos; i++ {
				stack.Ra()
			}
		} else {
			for i := len(stack.A) - minPos; i > 0; i-- {
				stack.Rra()
			}
		}
		stack.Pb()
	}

	switch len(stack.A) {
	case 3:
		Sort3()
	case 2:
		Sort2()
	}

	for len(stack.B) > 0 {
		stack.Pa()
	}
}

func IsSorted() bool {
	if len(stack.B) != 0 {
		return false
	}
	for i := 0; i < len(stack.A)-1; i++ {
		if stack.A[i] > stack.A[i+1] {
			return false
		}
	}
	return true
}

func Sort3() {
	if len(stack.A) != 3 || IsSorted() {
		return
	}

	switch {
	case stack.A[0] > stack.A[1] && stack.A[1] > stack.A[2]:
		stack.Sa()
		stack.Rra()
	case stack.A[0] > stack.A[1] && stack.A[1] < stack.A[2] && stack.A[0] < stack.A[2]:
		stack.Sa()
	case stack.A[0] > stack.A[1] && stack.A[1] < stack.A[2] && stack.A[0] > stack.A[2]:
		stack.Ra()
	case stack.A[0] < stack.A[1] && stack.A[1] > stack.A[2] && stack.A[0] < stack.A[2]:
		stack.Sa()
		stack.Ra()
	case stack.A[0] < stack.A[1] && stack.A[1] > stack.A[2] && stack.A[0] > stack.A[2]:
		stack.Rra()
	}
}

func Sort2() {
	if len(stack.A) == 2 && stack.A[0] > stack.A[1] {
		stack.Sa()
	}
}
