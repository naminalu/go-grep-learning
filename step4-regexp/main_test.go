package main

import (
	"reflect"
	"strings"
	"testing"
)

const testText = "Goは楽しい\n今日はいい天気\nGoでgrepを作る\nバージョンは2.5です\nabc123xyz\n"

func TestMatchingLinesSimple(t *testing.T) {
	re, err := compilePattern("Go", false)
	if err != nil {
		t.Fatal(err)
	}
	got, err := matchingLines(strings.NewReader(testText), re)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"Goは楽しい", "Goでgrepを作る"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestMatchingLinesDotPlus(t *testing.T) {
	// . は「任意の1文字」、+ は「直前のものの1回以上の繰り返し」。
	// g.+p なら g と p の間に何かがある文字列にマッチする。
	re, err := compilePattern("g.+p", false)
	if err != nil {
		t.Fatal(err)
	}
	got, err := matchingLines(strings.NewReader(testText), re)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"Goでgrepを作る"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestMatchingLinesAnchor(t *testing.T) {
	// ^ は「行の先頭」を表す。^Go なら Go で始まる行だけ。
	re, err := compilePattern("^Go", false)
	if err != nil {
		t.Fatal(err)
	}
	got, err := matchingLines(strings.NewReader(testText), re)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"Goは楽しい", "Goでgrepを作る"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestMatchingLinesDigits(t *testing.T) {
	// [0-9]+ は「数字が1文字以上続く」ことを表す。
	re, err := compilePattern("[0-9]+", false)
	if err != nil {
		t.Fatal(err)
	}
	got, err := matchingLines(strings.NewReader(testText), re)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"バージョンは2.5です", "abc123xyz"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestMatchingLinesIgnoreCase(t *testing.T) {
	// (?i) つきでコンパイルすると、go でも Go にマッチする。
	re, err := compilePattern("go", true)
	if err != nil {
		t.Fatal(err)
	}
	got, err := matchingLines(strings.NewReader(testText), re)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"Goは楽しい", "Goでgrepを作る"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestMatchingLinesNumberedRegexp(t *testing.T) {
	re, err := compilePattern("[0-9]+", false)
	if err != nil {
		t.Fatal(err)
	}
	got, err := matchingLinesNumbered(strings.NewReader(testText), re)
	if err != nil {
		t.Fatal(err)
	}
	want := []match{
		{Line: 4, Text: "バージョンは2.5です"},
		{Line: 5, Text: "abc123xyz"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestCompilePatternInvalid(t *testing.T) {
	// "[" は閉じ括弧がないので、正規表現として間違っている。
	if _, err := compilePattern("[", false); err == nil {
		t.Error("間違った正規表現なのにエラーにならなかった")
	}
}
