package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

// matchingLines は、r を1行ずつ読んで、pattern を含む行だけを返す。
// ファイルを開く処理と切り離してあるので、テストでは文字列から読める。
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

func main() {
	// 使い方: mygrep <探したい言葉> <ファイル名>
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "使い方: mygrep <探したい言葉> <ファイル名>")
		os.Exit(2)
	}
	pattern := os.Args[1]
	filename := os.Args[2]

	file, err := os.Open(filename)
	if err != nil {
		fmt.Fprintln(os.Stderr, "ファイルを開けません:", err)
		os.Exit(1)
	}
	defer file.Close()

	lines, err := matchingLines(file, pattern)
	if err != nil {
		fmt.Fprintln(os.Stderr, "読み込みエラー:", err)
		os.Exit(1)
	}

	for _, line := range lines {
		fmt.Println(line)
	}
}
