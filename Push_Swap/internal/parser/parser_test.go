package parser

import (
	"reflect"
	"testing"
)

func TestParseArgs(t *testing.T) {
	values, err := ParseArgs([]string{"3", "1 2"})
	if err != nil {
		t.Fatalf("ParseArgs returned an error: %v", err)
	}

	want := []int{3, 1, 2}
	if !reflect.DeepEqual(values, want) {
		t.Fatalf("ParseArgs() = %v, want %v", values, want)
	}
}

func TestParseArgsRejectsInvalidValue(t *testing.T) {
	if _, err := ParseArgs([]string{"3", "abc", "1"}); err == nil {
		t.Fatal("ParseArgs() accepted a non-integer argument")
	}
}

func TestParseArgsRejectsEmptyArgument(t *testing.T) {
	if _, err := ParseArgs([]string{""}); err == nil {
		t.Fatal("ParseArgs() accepted an empty argument")
	}
}

func TestDoublons(t *testing.T) {
	if !Doublons([]int{1, 2, 1}) {
		t.Fatal("Doublons() did not detect a duplicate")
	}
	if Doublons([]int{1, 2, 3}) {
		t.Fatal("Doublons() detected a duplicate where none exists")
	}
}
