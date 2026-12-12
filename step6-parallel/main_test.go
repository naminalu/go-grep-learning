package main

import (
	"reflect"
	"strings"
	"testing"
)

const testText = "Goは楽しい\n今日はいい天気\nGoでgrepを作る\nバージョンは2.5です\nabc123xyz\n"

func buildQuery(t *testing.T, or, and, not []string) query {
	t.Helper()
	var q query
	var err error
	if q.Or, err = compileAll(or, false); err != nil {
		t.Fatal(err)
	}
	if q.And, err = compileAll(and, false); err != nil {
		t.Fatal(err)
	}
	if q.Not, err = compileAll(not, false); err != nil {
		t.Fatal(err)
	}
	return q
}

func search(t *testing.T, q query) []string {
	t.Helper()
	got, err := matchingLines(strings.NewReader(testText), q)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func TestOrOnly(t *testing.T) {
	// OR: どれか1つでもマッチすればよい。順番は関係ない。
	q := buildQuery(t, []string{"天気", "Go"}, nil, nil)
	want := []string{"Goは楽しい", "今日はいい天気", "Goでgrepを作る"}
	if got := search(t, q); !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestAndOnly(t *testing.T) {
	// AND: 全部マッチする行だけ。
	q := buildQuery(t, nil, []string{"Go", "grep"}, nil)
	want := []string{"Goでgrepを作る"}
	if got := search(t, q); !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestNotOnly(t *testing.T) {
	// NOTだけ: マッチしない行が全部出る。
	q := buildQuery(t, nil, nil, []string{"Go"})
	want := []string{"今日はいい天気", "バージョンは2.5です", "abc123xyz"}
	if got := search(t, q); !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestCombined(t *testing.T) {
	// (Go か abc) を含み、数字を含み、xyz は含まない行。
	// バージョンは2.5です は OR にマッチしないので出ない。
	// abc123xyz は NOT にマッチするので出ない。結果は空のはず。
	q := buildQuery(t, []string{"Go", "abc"}, []string{"[0-9]"}, []string{"xyz"})
	if got := search(t, q); len(got) != 0 {
		t.Errorf("got %v, want 空", got)
	}
}

func TestCombinedHit(t *testing.T) {
	// (Go か 天気) を含み、grep を含まない行。
	q := buildQuery(t, []string{"Go", "天気"}, nil, []string{"grep"})
	want := []string{"Goは楽しい", "今日はいい天気"}
	if got := search(t, q); !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestNumberedWithQuery(t *testing.T) {
	q := buildQuery(t, nil, []string{"[0-9]+"}, nil)
	got, err := matchingLinesNumbered(strings.NewReader(testText), q)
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

func TestCompileAllInvalid(t *testing.T) {
	if _, err := compileAll([]string{"ok", "["}, false); err == nil {
		t.Error("間違った正規表現が混ざっているのにエラーにならなかった")
	}
}

func TestParallelSameAsSequential(t *testing.T) {
	// 並列でも、順番処理と結果が同じになる。
	q := buildQuery(t, []string{"Go", "天気"}, nil, []string{"grep"})
	lines := strings.Split(strings.TrimSuffix(testText, "\n"), "\n")
	want, err := matchingLinesNumbered(strings.NewReader(testText), q)
	if err != nil {
		t.Fatal(err)
	}
	for _, workers := range []int{1, 2, 3, 4, 10} {
		if got := matchingLinesNumberedParallel(lines, q, workers); !reflect.DeepEqual(got, want) {
			t.Errorf("workers=%d: got %v, want %v", workers, got, want)
		}
	}
}

func TestParallelKeepsOrder(t *testing.T) {
	// 行数が多くても、行番号の順番は崩れない。
	var sb strings.Builder
	for i := 1; i <= 100; i++ {
		if i%10 == 0 {
			sb.WriteString("Goの行\n")
		} else {
			sb.WriteString("ふつうの行\n")
		}
	}
	lines := strings.Split(strings.TrimSuffix(sb.String(), "\n"), "\n")
	q := buildQuery(t, []string{"Go"}, nil, nil)
	got := matchingLinesNumberedParallel(lines, q, 4)
	if len(got) != 10 {
		t.Fatalf("got %d matches, want 10", len(got))
	}
	for i, m := range got {
		if wantLine := (i + 1) * 10; m.Line != wantLine {
			t.Errorf("got line %d at position %d, want %d", m.Line, i, wantLine)
		}
	}
}

func TestParallelWorkersZeroMeansOne(t *testing.T) {
	// -j 0 やマイナスは、1と同じ（順番処理）になる。
	q := buildQuery(t, []string{"Go"}, nil, nil)
	lines := strings.Split(strings.TrimSuffix(testText, "\n"), "\n")
	want := matchingLinesNumberedParallel(lines, q, 1)
	for _, workers := range []int{0, -2} {
		if got := matchingLinesNumberedParallel(lines, q, workers); !reflect.DeepEqual(got, want) {
			t.Errorf("workers=%d: got %v, want %v", workers, got, want)
		}
	}
}
