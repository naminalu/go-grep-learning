package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

// matchingLines は、r を1行ずつ読んで、pattern を含む行だけを返す。
// step2 と同じ関数。中身は変えていない。
func matchingLines(r io.Reader, pattern string) ([]string, error) {
	var result []string
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.Contains(line, pattern) {
			result = append(result, line)
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return result, nil
}

// match は「何行目か」と「その行の内容」を一緒に持つ型。
// step2 と同じ型。
type match struct {
	Line int
	Text string
}

// matchingLinesNumbered は matchingLines と同じ探し方で、
// 行番号つきの結果を返す。step2 と同じ関数。
func matchingLinesNumbered(r io.Reader, pattern string) ([]match, error) {
	var result []match
	scanner := bufio.NewScanner(r)
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		line := scanner.Text()
		if strings.Contains(line, pattern) {
			result = append(result, match{Line: lineNo, Text: line})
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return result, nil
}

// containsFold は、大文字・小文字の違いを無視して
// line の中に pattern があるかを調べる。
// 両方を小文字にそろえてから strings.Contains で比べる。
func containsFold(line, pattern string) bool {
	return strings.Contains(strings.ToLower(line), strings.ToLower(pattern))
}

// matchingLinesIgnoreCase は matchingLines と同じ探し方で、
// 大文字・小文字を区別しない。step3 で新しく足した関数。
func matchingLinesIgnoreCase(r io.Reader, pattern string) ([]string, error) {
	var result []string
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := scanner.Text()
		if containsFold(line, pattern) {
			result = append(result, line)
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return result, nil
}

// matchingLinesNumberedIgnoreCase は行番号つきで、
// 大文字・小文字を区別しない。-n と -i を両方つけたとき用。
func matchingLinesNumberedIgnoreCase(r io.Reader, pattern string) ([]match, error) {
	var result []match
	scanner := bufio.NewScanner(r)
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		line := scanner.Text()
		if containsFold(line, pattern) {
			result = append(result, match{Line: lineNo, Text: line})
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return result, nil
}

func main() {
	// 使い方: mygrep [-n] [-i] <探したい言葉> <ファイル名>
	// -n をつけると行番号つきで表示する。-i をつけると
	// 大文字・小文字を区別しない。両方いっしょにも使える。
	showNumbers := flag.Bool("n", false, "行番号を表示する")
	ignoreCase := flag.Bool("i", false, "大文字・小文字を区別しない")
	flag.Parse()
	if flag.NArg() != 2 {
		fmt.Fprintln(os.Stderr, "使い方: mygrep [-n] [-i] <探したい言葉> <ファイル名>")
		os.Exit(2)
	}
	pattern := flag.Arg(0)
	filename := flag.Arg(1)

	file, err := os.Open(filename)
	if err != nil {
		fmt.Fprintln(os.Stderr, "ファイルを開けません:", err)
		os.Exit(1)
	}
	defer file.Close()

	// -n と -i の組み合わせで、使う関数を切り替える。
	if *showNumbers && *ignoreCase {
		lines, err := matchingLinesNumberedIgnoreCase(file, pattern)
		if err != nil {
			fmt.Fprintln(os.Stderr, "読み込みエラー:", err)
			os.Exit(1)
		}
		for _, m := range lines {
			fmt.Printf("%d:%s\n", m.Line, m.Text)
		}
		return
	}
	if *showNumbers {
		lines, err := matchingLinesNumbered(file, pattern)
		if err != nil {
			fmt.Fprintln(os.Stderr, "読み込みエラー:", err)
			os.Exit(1)
		}
		for _, m := range lines {
			fmt.Printf("%d:%s\n", m.Line, m.Text)
		}
		return
	}
	if *ignoreCase {
		lines, err := matchingLinesIgnoreCase(file, pattern)
		if err != nil {
			fmt.Fprintln(os.Stderr, "読み込みエラー:", err)
			os.Exit(1)
		}
		for _, line := range lines {
			fmt.Println(line)
		}
		return
	}

	lines, err := matchingLines(file, pattern)
	if err != nil {
		fmt.Fprintln(os.Stderr, "読み込みエラー:", err)
		os.Exit(1)
	}
	for _, line := range lines {
		fmt.Println(line)
	}
}
