package parser

import (
	"fmt"
	"strconv"
	"strings"
)

func ParseArgs(args []string) ([]int, error) {
	values := make([]int, 0, len(args))
	for _, arg := range args {
		fields := strings.Fields(arg)
		if len(fields) == 0 {
			return nil, fmt.Errorf("Error")
		}
		for _, field := range fields {
			value, err := strconv.Atoi(field)
			if err != nil {
				return nil, fmt.Errorf("Error")
			}
			values = append(values, value)
		}
	}

	return values, nil
}

func Doublons(A []int) bool {
	for x := 0; x < len(A); x++ {
		for y := 0; y < len(A); y++ {
			if A[x] == A[y] && x != y {
				return true
			}
		}
	}
	return false
}
