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

func TestMatchingLinesIgnoreCase_FindsMatches(t *testing.T) {
	// "go" で探しても "Go" の行が見つかること。
	input := "Goは楽しい\nPythonも楽しい\nGOでgrepを作る\n"
	got, err := matchingLinesIgnoreCase(strings.NewReader(input), "go")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"Goは楽しい", "GOでgrepを作る"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestMatchingLinesNumberedIgnoreCase_FindsMatches(t *testing.T) {
	// -n と -i を両方つけたとき。行番号も合っていること。
	input := "Goは楽しい\nPythonも楽しい\nGOでgrepを作る\n"
	got, err := matchingLinesNumberedIgnoreCase(strings.NewReader(input), "go")
	if err != nil {
		t.Fatal(err)
	}
	want := []match{
		{Line: 1, Text: "Goは楽しい"},
		{Line: 3, Text: "GOでgrepを作る"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
