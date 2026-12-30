# go-react-wasm2go

ブラウザの画面を、Goだけで書くためのライブラリです。Goの関数がコンポーネントになり、`UseState`などのhooksと画面の更新は、Goに自動変換した本物のReact 19が受け持ちます。

```go
package main

import (
	"github.com/rin2yh/go-react-wasm2go/browser"
	"github.com/rin2yh/go-react-wasm2go/react"
)

func Counter() react.Node {
	n, setN := react.UseState(0)
	return react.H("button", react.P{"onClick": func() { setN.Set(n + 1) }}, "count: ", n)
}

func main() { browser.Render("root", react.C0(Counter)) }
```

<img src="docs/todo.png" alt="Goで書いたTODOアプリ" width="450">

研究用です。APIは予告なく変わります。React、Metaとは関係のない個人のプロジェクトです。

## 試す

要るのはGo 1.27だけです。

1. プロジェクトを作ります

   ```bash
   mkdir hello && cd hello && go mod init hello
   ```

2. 上のコードを`main.go`に保存し、ライブラリを加えます

   ```bash
   go get github.com/rin2yh/go-react-wasm2go@latest
   ```

3. 動かして、<http://localhost:8080> を開きます。初回のビルドは1〜2分かかります

   ```bash
   go run github.com/rin2yh/go-react-wasm2go/cmd/goreact dev
   ```

コードを直してページを読み直すと、ビルドし直します。画像やCSSは`public/`に置きます。

配るファイルを`dist/`に作るには:

```bash
go run github.com/rin2yh/go-react-wasm2go/cmd/goreact build
```

書き方の例は、[`react`](react/example_test.go)と[TODOアプリ](examples/todo)にあります。TODOアプリは、次のコマンドで動かせます。

```bash
go run github.com/rin2yh/go-react-wasm2go/cmd/goreact dev github.com/rin2yh/go-react-wasm2go/examples/todo
```

エディタが`browser`を見つけられないときは、環境変数を`GOOS=js GOARCH=wasm`にします。

## できること、まだできないこと

| できること | まだできないこと |
|---|---|
| state、reducer、effect、memo、ref、context、`UseID` | ポータル、Suspense、`use`、transition、`useSyncExternalStore`（[#9](https://github.com/rin2yh/go-react-wasm2go/issues/9)） |
| イベント、制御された入力、エラーの受け止め | サーバーでの描画とhydration（[#6](https://github.com/rin2yh/go-react-wasm2go/issues/6)） |
| goroutineからの更新 | JSで書かれたReactの部品をGoから使うこと |

使う前に知っておいてほしいこと:

- **大きさ**: ブラウザに送るwasmは、gzipで約6.6MB
- **速さ**: 素のReactより遅く、1000行の一覧を作るのに約0.6秒かかります。画面に見える分だけを描画すると、どの操作も50ms以内です（[計測](docs/performance.md)）
- **確かめたブラウザ**: Chromiumだけです（[#10](https://github.com/rin2yh/go-react-wasm2go/issues/10)）
- **CSP**: `unsafe-eval`を禁じるページでは動きません

## ドキュメント

- [APIの約束](docs/api.md): 名前だけでは分からない、使うときの決まり
- [このリポジトリを変更する](docs/development.md): 変換、テスト、ディレクトリの説明
- [変換の仕組み](docs/porffor.md)、[判断の記録](docs/adr/README.md)
- [性能](docs/performance.md)、[互換性](docs/conformance.md)
- [QuickJS版の記録](docs/quickjs/README.md): 以前の、JSエンジンをGoにする方式

## ライセンス

[MIT License](LICENSE)。ReactやPorfforから作ったファイルが含まれます（[THIRD_PARTY.md](THIRD_PARTY.md)）。
