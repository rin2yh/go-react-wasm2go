# go-react-wasm2go

ブラウザの画面を、Goだけで書くためのライブラリです。Goの関数がコンポーネントになり、`UseState`などのhooksと画面の更新は、Goに自動変換した本物のReact 19が受け持ちます。

```go
package main

import (
	"github.com/rin2yh/go-react-wasm2go/browser"
	"github.com/rin2yh/go-react-wasm2go/react"
	"github.com/rin2yh/go-react-wasm2go/tag"
)

func Counter() react.Node {
	n, setN := react.UseState(0)
	return tag.Button(react.Props{"onClick": func() { setN.Set(n + 1) }}, "count: ", n)
}

func main() { browser.Render("root", react.CreateElement(Counter, react.Props{})) }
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

コードを直してページを読み直すと、ビルドし直します。`onclick`のような属性名の間違いは、Reactがブラウザのコンソールで知らせます。画像やCSSは`public/`に置きます。

配るファイルを`dist/`に作るには:

```bash
go run github.com/rin2yh/go-react-wasm2go/cmd/goreact build
```

書き方の例は、[`react`](react/example_test.go)と[TODOアプリ](examples/todo)にあります。TODOアプリは、次のコマンドで動かせます。

```bash
go run github.com/rin2yh/go-react-wasm2go/cmd/goreact dev github.com/rin2yh/go-react-wasm2go/examples/todo
```

エディタが`browser`を見つけられないときは、環境変数を`GOOS=js GOARCH=wasm`にします。

## サーバーもGoで書く

[伝言板の例](examples/fullstack)は、`net/http`のAPIと画面を1つにしたアプリです。このリポジトリの中で次のコマンドを実行すると、画面のビルドからサーバーの起動まで進みます。

```bash
go run ./examples/fullstack
```

自分のアプリも、同じ分け方で作れます。

| 場所 | 役割 |
|---|---|
| [`message/`](examples/fullstack/message/message.go) | サーバーと画面が一緒に使う、型と入力チェック |
| [`api/`](examples/fullstack/api/api.go) | `net/http`のAPI |
| [`web/`](examples/fullstack/web) | 画面。`web/main.go`が入口で、通信は[`web/app/client.go`](examples/fullstack/web/app/client.go) |
| [`main.go`](examples/fullstack/main.go) | `goreact build`で画面を作り、APIと一緒に配るサーバー |

1. この4つを自分のプロジェクトに写し、importのパスと、`main.go`の`web`のパスを自分のモジュールに合わせます
2. 型と入力チェックを`message/`に書き、`api/`と`web/app/`の両方から呼びます
3. 読み込みは`UseEffect`の中のgoroutineで行い、結果を`Setter`で渡します。後始末で`context`を取り消すと、入力が変わったときや画面から外れたときに通信が止まります。書き込みは最後まで送ります（[理由](docs/adr/20261230162614-fullstack.md)）
4. `go run .`で動かします。画面のコードを直したら、起動し直します

配るときは、画面を先に作っておくと、動かす環境にGoが要りません。

```bash
go run github.com/rin2yh/go-react-wasm2go/cmd/goreact build -o dist ./web
go build -o server . && ./server -dist dist
```

`net/http`を画面で使うと、ブラウザに送るwasmがgzipで約2.1MB増えます。圧縮は、手前に置くサーバーやCDNで行います。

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

- [`tag`](docs/api.md#tag): `tag.Div(...)`のように、HTMLの要素を短く書く関数
- [APIの約束](docs/api.md): 名前だけでは分からない、使うときの決まり
- [このリポジトリを変更する](docs/development.md): 変換、テスト、ディレクトリの説明
- [変換の仕組み](docs/porffor.md)、[判断の記録](docs/adr/README.md)
- [性能](docs/performance.md)、[互換性](docs/conformance.md)
- [QuickJS版の記録](docs/quickjs/README.md): 以前の、JSエンジンをGoにする方式

## ライセンス

[MIT License](LICENSE)。ReactやPorfforから作ったファイルが含まれます（[THIRD_PARTY.md](THIRD_PARTY.md)）。
