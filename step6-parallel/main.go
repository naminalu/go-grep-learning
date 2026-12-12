package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"regexp"
	"sync"
)

// compilePattern は、検索パターンを正規表現としてコンパイルする。
// ignoreCase が true のときは、先頭に (?i) をつけて
// 大文字・小文字を区別しない正規表現にする。step4 と同じ。
func compilePattern(pattern string, ignoreCase bool) (*regexp.Regexp, error) {
	if ignoreCase {
		pattern = "(?i)" + pattern
	}
	return regexp.Compile(pattern)
}

// compileAll は、パターンの集まりをまとめてコンパイルする。
// どれか1つでも正規表現として間違っていたらエラーを返す。
func compileAll(patterns []string, ignoreCase bool) ([]*regexp.Regexp, error) {
	var result []*regexp.Regexp
	for _, p := range patterns {
		re, err := compilePattern(p, ignoreCase)
		if err != nil {
			return nil, fmt.Errorf("パターン %q: %w", p, err)
		}
		result = append(result, re)
	}
	return result, nil
}

// query は検索条件の集まり。
//   - Or:  どれか1つでもマッチすればよい（空なら素通り）
//   - And: 全部マッチしなければならない
//   - Not: どれもマッチしてはいけない
type query struct {
	Or  []*regexp.Regexp
	And []*regexp.Regexp
	Not []*regexp.Regexp
}

// matches は、1行が検索条件を満たすかどうかを判定する。
func (q query) matches(line string) bool {
	if len(q.Or) > 0 {
		found := false
		for _, re := range q.Or {
			if re.MatchString(line) {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	for _, re := range q.And {
		if !re.MatchString(line) {
			return false
		}
	}
	for _, re := range q.Not {
		if re.MatchString(line) {
			return false
		}
	}
	return true
}

// matchingLines は、r を1行ずつ読んで、検索条件 q を
// 満たす行だけを返す。
func matchingLines(r io.Reader, q query) ([]string, error) {
	var result []string
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := scanner.Text()
		if q.matches(line) {
			result = append(result, line)
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return result, nil
}

// match は「何行目か」と「その行の内容」を一緒に持つ型。
type match struct {
	Line int
	Text string
}

// matchingLinesNumbered は matchingLines と同じ探し方で、
// 行番号つきの結果を返す。
func matchingLinesNumbered(r io.Reader, q query) ([]match, error) {
	var result []match
	scanner := bufio.NewScanner(r)
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		line := scanner.Text()
		if q.matches(line) {
			result = append(result, match{Line: lineNo, Text: line})
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return result, nil
}

// readAllLines は、r を1行ずつ読んで、全部スライスに入れて返す。
// step6 では、行を先に全部読んでから、チャンク（かたまり）に分けて
// 複数のゴルーチンに渡すため、この形にしている。
func readAllLines(r io.Reader) ([]string, error) {
	var lines []string
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return lines, nil
}

// matchingLinesNumberedParallel は、行番号つきの検索を
// workers 個のゴルーチンで並列に行う。
// 行を workers 個のチャンクに分け、各ゴルーチンが自分の
// チャンクだけを調べる。結果はチャンクの順番に並べ直すので、
// 並列にしても行番号の順番は崩れない（grep の大事な性質）。
// workers が 1 以下のときは、1つで順番に調べるのと同じになる。
func matchingLinesNumberedParallel(lines []string, q query, workers int) []match {
	if workers <= 1 || len(lines) == 0 {
		var result []match
		for i, line := range lines {
			if q.matches(line) {
				result = append(result, match{Line: i + 1, Text: line})
			}
		}
		return result
	}
	if workers > len(lines) {
		workers = len(lines)
	}
	// チャンクの大きさ：行数を workers で割って切り上げる。
	chunkSize := (len(lines) + workers - 1) / workers
	results := make([][]match, workers)

	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		start := w * chunkSize
		end := start + chunkSize
		if end > len(lines) {
			end = len(lines)
		}
		wg.Add(1)
		// w, start, end はループごとに変わるので、引数として渡す。
		// こうしないと、全ゴルーチンが最後の値を見てしまう。
		go func(w, start, end int) {
			defer wg.Done()
			var found []match
			for i := start; i < end; i++ {
				if q.matches(lines[i]) {
					found = append(found, match{Line: i + 1, Text: lines[i]})
				}
			}
			results[w] = found
		}(w, start, end)
	}
	wg.Wait()

	var result []match
	for _, chunk := range results {
		result = append(result, chunk...)
	}
	return result
}

func main() {
	// 使い方（新しい書き方）:
	//   mygrep [-n] [-i] [-j 数] [-or パターン]... [-and パターン]... [-not パターン]... <ファイル名>
	// -or / -and / -not は何回でも繰り返して書ける。
	// 使い方（今までの書き方も使える）:
	//   mygrep [-n] [-i] [-j 数] <パターン> <ファイル名>
	//   この場合は、そのパターン1つが -or と同じ扱いになる。
	showNumbers := flag.Bool("n", false, "行番号を表示する")
	ignoreCase := flag.Bool("i", false, "大文字・小文字を区別しない")
	workers := flag.Int("j", 1, "並列で処理する数（1なら今までと同じ順番処理）")

	// flag.Func を使うと、同じフラグを繰り返し書くたびに
	// 関数が呼ばれて、スライスにためていける。
	var orPatterns, andPatterns, notPatterns []string
	flag.Func("or", "どれか1つでもマッチするパターン（繰り返し可）", func(s string) error {
		orPatterns = append(orPatterns, s)
		return nil
	})
	flag.Func("and", "全部マッチするパターン（繰り返し可）", func(s string) error {
		andPatterns = append(andPatterns, s)
		return nil
	})
	flag.Func("not", "マッチしたら除外するパターン（繰り返し可）", func(s string) error {
		notPatterns = append(notPatterns, s)
		return nil
	})
	flag.Parse()

	var filename string
	switch {
	case len(orPatterns)+len(andPatterns)+len(notPatterns) > 0:
		// 新しい書き方: 引数はファイル名だけ。
		if flag.NArg() != 1 {
			fmt.Fprintln(os.Stderr, "使い方: mygrep [-n] [-i] [-j 数] [-or P]... [-and P]... [-not P]... <ファイル名>")
			os.Exit(2)
		}
		filename = flag.Arg(0)
	default:
		// 今までの書き方: 引数はパターンとファイル名。
		if flag.NArg() != 2 {
			fmt.Fprintln(os.Stderr, "使い方: mygrep [-n] [-i] [-j 数] <パターン> <ファイル名>")
			os.Exit(2)
		}
		orPatterns = []string{flag.Arg(0)}
		filename = flag.Arg(1)
	}

	// パターンは、ファイルを読む前に全部コンパイルしておく。
	var q query
	var err error
	if q.Or, err = compileAll(orPatterns, *ignoreCase); err != nil {
		fmt.Fprintln(os.Stderr, "正規表現が間違っています:", err)
		os.Exit(2)
	}
	if q.And, err = compileAll(andPatterns, *ignoreCase); err != nil {
		fmt.Fprintln(os.Stderr, "正規表現が間違っています:", err)
		os.Exit(2)
	}
	if q.Not, err = compileAll(notPatterns, *ignoreCase); err != nil {
		fmt.Fprintln(os.Stderr, "正規表現が間違っています:", err)
		os.Exit(2)
	}

	file, err := os.Open(filename)
	if err != nil {
		fmt.Fprintln(os.Stderr, "ファイルを開けません:", err)
		os.Exit(1)
	}
	defer file.Close()

	// step6: 行を全部読んでから、-j の数で並列に調べる。
	// -j 1（初期値）なら、step5までと同じ順番処理になる。
	lines, err := readAllLines(file)
	if err != nil {
		fmt.Fprintln(os.Stderr, "読み込みエラー:", err)
		os.Exit(1)
	}
	matches := matchingLinesNumberedParallel(lines, q, *workers)

	if *showNumbers {
		for _, m := range matches {
			fmt.Printf("%d:%s\n", m.Line, m.Text)
		}
		return
	}

	for _, m := range matches {
		fmt.Println(m.Text)
	}
}
