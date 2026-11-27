package main

import (
	"Push_Swap/internal/parser"
	"Push_Swap/internal/solver"
	"Push_Swap/internal/stack"
	"fmt"
	"os"
)

func main() {
	A, err := parser.ParseArgs(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error")
		os.Exit(1)
	}
	if parser.Doublons(A) {
		fmt.Fprintln(os.Stderr, "Error")
		os.Exit(1)
	}
	solver.Sort5(A)
	gestes := stack.Gestes()

	for _, geste := range gestes {
		fmt.Println(geste)
	}
}
