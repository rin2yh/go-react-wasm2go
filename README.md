# go-react-wasm2go

React 19.3.1（`react-dom/client`）をGoのコードに自動変換し、画面をGoで書けるようにする実験です。JSエンジンは使わず、Reactの処理そのものがGoの関数になります。

研究用です。APIは予告なく変わります。React、Metaとは関係のない個人のプロジェクトです。

    React（JS）→ Porffor → C → zig cc → wasm → goccy/wasm2go → Go → ブラウザ用のwasm

変換器はすべて既存のものです。仕組みは[docs/porffor.md](docs/porffor.md)、ここまでの判断は[ADR](docs/adr/README.md)にあります。

## Goで書く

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

`UseState`などは、描画の途中で本物のReactのhookを呼びます（[ADR 0008](docs/adr/0008-go-components.md)）。変換済みのReactが`internal/engine`に入っているので、要るのはGo 1.27だけです。

TODOアプリの例（`internal/todo`）を動かすには:

    cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" site/
    GOOS=js GOARCH=wasm go build -trimpath -ldflags='-s -w' -o site/go-app.wasm ./internal/cmd/goapp
    python3 -m http.server -d site     # index.html#go を開く

## JSXで書く

アプリもReactと一緒にGoへ変換します。Node.jsとPython 3も要ります。

    ./setup.sh                          # 変換の道具をそろえる（初回のみ）
    ./build.sh                          # site/ の2つのアプリを作る。約2分
    ./build.sh 入力.jsx 出力.wasm        # 自分のアプリを作る。約1分
    ./build.sh engine                   # internal/engine を作り直す。porffor/ や web/runtime.js を変えたとき

## テスト

本物のブラウザ（Chromium）の中で動かします。

    pip install playwright && playwright install chromium
    GOOS=js GOARCH=wasm go test -exec "$PWD/e2e/gotest.py" ./browser   # Goのコンポーネント
    e2e/test.sh                                                        # 素のReactと同じ操作をして比べ、メモリの漏れも調べる

## 中身

- `react`: コンポーネントをGoで書くためのパッケージ
- `browser`: 変換したReactを、ブラウザのDOMにつなぐ
- `internal/engine`: 変換したReact（生成物）
- `porffor/`: 変換のスクリプトと、JSの側の橋渡し
- `web/`, `internal/todo`: 同じTODOアプリを、JSXとGoで書いたもの
- `conformance/`: React本体のテスト。`e2e/`: 画面のテスト。`bench/`, `internal/rows`: ベンチマーク

## ドキュメント

- [性能](docs/performance.md)と[互換性](docs/conformance.md)
- [QuickJS版の記録](docs/quickjs/README.md): 以前の、JSエンジンをGoにする方式

## ライセンス

[MIT License](LICENSE)。ReactやPorfforから作ったファイルが含まれます（[THIRD_PARTY.md](THIRD_PARTY.md)）。
