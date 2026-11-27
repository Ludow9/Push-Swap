package main

import (
	"Push_Swap/internal/parser"
	"Push_Swap/internal/solver"
	"Push_Swap/internal/stack"
	"bufio"
	"fmt"
	"io"
	"os"
)

func main() {
	if err := runChecker(os.Args[1:], os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "Error")
		os.Exit(1)
	}
}

func runChecker(args []string, input io.Reader, output io.Writer) error {
	if len(args) == 0 {
		return nil
	}

	values, err := parser.ParseArgs(args)
	if err != nil {
		return err
	}
	if parser.Doublons(values) {
		return fmt.Errorf("Error")
	}

	stack.Initialize(values)
	if err := applyInstructions(input); err != nil {
		return err
	}

	if solver.IsSorted() {
		fmt.Fprintln(output, "OK")
	} else {
		fmt.Fprintln(output, "KO")
	}
	return nil
}

func applyInstructions(input io.Reader) error {
	instructions := map[string]func(){
		"sa": stack.Sa, "sb": stack.Sb, "ss": stack.Ss,
		"pa": stack.Pa, "pb": stack.Pb,
		"ra": stack.Ra, "rb": stack.Rb, "rr": stack.Rr,
		"rra": stack.Rra, "rrb": stack.Rrb, "rrr": stack.Rrr,
	}

	scanner := bufio.NewScanner(input)
	lineNumber := 0
	for scanner.Scan() {
		lineNumber++
		instruction := scanner.Text()
		operation, ok := instructions[instruction]
		if !ok {
			return fmt.Errorf("Error")
		}
		operation()
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("Error")
	}
	return nil
}
