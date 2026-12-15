# go-grep-learning

小さな `grep` のようなツールを段階的に育てながら、Go を学ぶための記録です。

各ステップは独立した Go モジュールになっています。以前のステップを残したまま、次のステップで機能を少しずつ追加しています。

## ステップ

| フォルダ | 内容 | コード | テスト |
| --- | --- | --- | --- |
| `step1-minimal` | 指定した言葉を含む行を表示する最小版 | [main.go](https://github.com/naminalu/go-grep-learning/blob/main/step1-minimal/main.go?ts=4) | [main_test.go](https://github.com/naminalu/go-grep-learning/blob/main/step1-minimal/main_test.go?ts=4) |
| `step2-line-numbers` | `-n` で行番号を表示 | [main.go](https://github.com/naminalu/go-grep-learning/blob/main/step2-line-numbers/main.go?ts=4) | [main_test.go](https://github.com/naminalu/go-grep-learning/blob/main/step2-line-numbers/main_test.go?ts=4) |
| `step3-ignore-case` | `-i` で大文字・小文字を区別しない検索 | [main.go](https://github.com/naminalu/go-grep-learning/blob/main/step3-ignore-case/main.go?ts=4) | [main_test.go](https://github.com/naminalu/go-grep-learning/blob/main/step3-ignore-case/main_test.go?ts=4) |
| `step4-regexp` | 検索パターンを正規表現として解釈 | [main.go](https://github.com/naminalu/go-grep-learning/blob/main/step4-regexp/main.go?ts=4) | [main_test.go](https://github.com/naminalu/go-grep-learning/blob/main/step4-regexp/main_test.go?ts=4) |
| `step5-and-or-not` | `-or`、`-and`、`-not` による条件の組み合わせ | [main.go](https://github.com/naminalu/go-grep-learning/blob/main/step5-and-or-not/main.go?ts=4) | [main_test.go](https://github.com/naminalu/go-grep-learning/blob/main/step5-and-or-not/main_test.go?ts=4) |
| `step6-parallel` | `-j` で並列数を指定し、行のマッチ判定を並列化 | [main.go](https://github.com/naminalu/go-grep-learning/blob/main/step6-parallel/main.go?ts=4) | [main_test.go](https://github.com/naminalu/go-grep-learning/blob/main/step6-parallel/main_test.go?ts=4) |

コードとテストのリンクは、タブ幅4で表示されるようになっています。会社PCなどログインできない環境でも、ブラウザでこのリポジトリを開いて、表のリンクからそのまま読めます。

## 実行例

各ステップのフォルダへ移動して実行します。

```sh
cd step1-minimal
go run . Go sample.txt
```

最新版では、たとえば次のように実行できます。

```sh
cd step6-parallel
go run . -n -j 4 -and Go -not Python sample.txt
```

## テスト

各ステップのフォルダで実行します。

```sh
go test ./...
```
