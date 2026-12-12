# go-grep-learning

小さな `grep` のようなツールを段階的に育てながら、Go を学ぶための記録です。

各ステップは独立した Go モジュールになっています。以前のステップを残したまま、次のステップで機能を少しずつ追加しています。

## ステップ

| フォルダ | 内容 |
| --- | --- |
| `step1-minimal` | 指定した言葉を含む行を表示する最小版 |
| `step2-line-numbers` | `-n` で行番号を表示 |
| `step3-ignore-case` | `-i` で大文字・小文字を区別しない検索 |
| `step4-regexp` | 検索パターンを正規表現として解釈 |
| `step5-and-or-not` | `-or`、`-and`、`-not` による条件の組み合わせ |
| `step6-parallel` | `-j` で並列数を指定し、行のマッチ判定を並列化 |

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
