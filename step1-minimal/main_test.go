package main

import (
	"reflect"
	"strings"
	"testing"
)

func TestMatchingLines_FindsMatches(t *testing.T) {
	input := "Goは楽しい\nPythonも楽しい\nGoでgrepを作る\n"
	got, err := matchingLines(strings.NewReader(input), "Go")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"Goは楽しい", "Goでgrepを作る"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestMatchingLines_NoMatch(t *testing.T) {
	input := "一行目\n二行目\n"
	got, err := matchingLines(strings.NewReader(input), "Go")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Errorf("got %v, want 空", got)
	}
}
