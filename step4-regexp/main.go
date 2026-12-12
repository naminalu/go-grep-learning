package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"regexp"
)

// compilePattern は、検索パターンを正規表現としてコンパイルする。
// ignoreCase が true のときは、先頭に (?i) をつけて
// 大文字・小文字を区別しない正規表現にする。
// パターンが正規表現として間違っていたらエラーを返す。
func compilePattern(pattern string, ignoreCase bool) (*regexp.Regexp, error) {
	if ignoreCase {
		pattern = "(?i)" + pattern
	}
	return regexp.Compile(pattern)
}

// matchingLines は、r を1行ずつ読んで、正規表現 re に
// マッチする行だけを返す。
func matchingLines(r io.Reader, re *regexp.Regexp) ([]string, error) {
	var result []string
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := scanner.Text()
		if re.MatchString(line) {
			result = append(result, line)
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return result, nil
}

// match は「何行目か」と「その行の内容」を一緒に持つ型。
// step2 から同じ型。
type match struct {
	Line int
	Text string
}

// matchingLinesNumbered は matchingLines と同じ探し方で、
// 行番号つきの結果を返す。
func matchingLinesNumbered(r io.Reader, re *regexp.Regexp) ([]match, error) {
	var result []match
	scanner := bufio.NewScanner(r)
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		line := scanner.Text()
		if re.MatchString(line) {
			result = append(result, match{Line: lineNo, Text: line})
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return result, nil
}

func main() {
	// 使い方: mygrep [-n] [-i] <正規表現> <ファイル名>
	// step4 では、探したい言葉を「正規表現」として解釈する。
	// -n をつけると行番号つきで表示する。-i をつけると
	// 大文字・小文字を区別しない。
	showNumbers := flag.Bool("n", false, "行番号を表示する")
	ignoreCase := flag.Bool("i", false, "大文字・小文字を区別しない")
	flag.Parse()
	if flag.NArg() != 2 {
		fmt.Fprintln(os.Stderr, "使い方: mygrep [-n] [-i] <正規表現> <ファイル名>")
		os.Exit(2)
	}
	pattern := flag.Arg(0)
	filename := flag.Arg(1)

	// 正規表現は、ファイルを読む前に1回だけコンパイルする。
	// 行ごとにコンパイルし直したりしない（無駄だから）。
	re, err := compilePattern(pattern, *ignoreCase)
	if err != nil {
		fmt.Fprintln(os.Stderr, "正規表現が間違っています:", err)
		os.Exit(2)
	}

	file, err := os.Open(filename)
	if err != nil {
		fmt.Fprintln(os.Stderr, "ファイルを開けません:", err)
		os.Exit(1)
	}
	defer file.Close()

	if *showNumbers {
		lines, err := matchingLinesNumbered(file, re)
		if err != nil {
			fmt.Fprintln(os.Stderr, "読み込みエラー:", err)
			os.Exit(1)
		}
		for _, m := range lines {
			fmt.Printf("%d:%s\n", m.Line, m.Text)
		}
		return
	}

	lines, err := matchingLines(file, re)
	if err != nil {
		fmt.Fprintln(os.Stderr, "読み込みエラー:", err)
		os.Exit(1)
	}
	for _, line := range lines {
		fmt.Println(line)
	}
}
