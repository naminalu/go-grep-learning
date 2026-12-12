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
// 前回と同じ関数。ファイルを開く処理と切り離してあるので、
// テストでは文字列から読める。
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
type match struct {
	Line int
	Text string
}

// matchingLinesNumbered は matchingLines と同じ探し方で、
// 行番号つきの結果を返す。探す部分は同じ考え方。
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

func main() {
	// 使い方: mygrep [-n] <探したい言葉> <ファイル名>
	// -n をつけると行番号つきで表示する。-n は言葉の前に書く。
	showNumbers := flag.Bool("n", false, "行番号を表示する")
	flag.Parse()
	if flag.NArg() != 2 {
		fmt.Fprintln(os.Stderr, "使い方: mygrep [-n] <探したい言葉> <ファイル名>")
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

	lines, err := matchingLines(file, pattern)
	if err != nil {
		fmt.Fprintln(os.Stderr, "読み込みエラー:", err)
		os.Exit(1)
	}
	for _, line := range lines {
		fmt.Println(line)
	}
}
