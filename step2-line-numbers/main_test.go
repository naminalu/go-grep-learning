package main

import (
	"reflect"
	"strings"
	"testing"
)

func TestMatchingLinesNumbered_FindsMatches(t *testing.T) {
	input := "Goは楽しい\nPythonも楽しい\nGoでgrepを作る\n今日はいい天気\n"
	got, err := matchingLinesNumbered(strings.NewReader(input), "Go")
	if err != nil {
		t.Fatal(err)
	}
	want := []match{
		{Line: 1, Text: "Goは楽しい"},
		{Line: 3, Text: "Goでgrepを作る"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestMatchingLinesNumbered_NoMatch(t *testing.T) {
	input := "一行目\n二行目\n"
	got, err := matchingLinesNumbered(strings.NewReader(input), "Go")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Errorf("got %v, want 空", got)
	}
}

func TestMatchingLines_StillWorks(t *testing.T) {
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
