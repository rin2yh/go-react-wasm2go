# react-go

React 19.3.1（`react-dom/client`）のSPAを、[goccy/wasm2go](https://github.com/goccy/wasm2go)でGoに変換したQuickJSの上で動かす実験です。

研究用です。APIは予告なく変わります。React、Metaとは関係のない個人のプロジェクトです。

    web/*.jsx  → esbuild → QuickJSバイトコード → internal/cmd/web/app.qjsbc
    React      → esbuild → QuickJSバイトコード → react/react.qjsbc
    QuickJS-NG → wasm (zig cc) → wasm2go → internal/quickjs/

- `web/App.jsx`: アプリ本体。普通のReactコード
- `web/go/runtime.js`: Goのコンポーネントを本物のReactにつなぐ窓口
- `internal/js`: 変換したQuickJSを、GoからJSエンジンとして使うパッケージ
- `react`: コンポーネントをGoで書くためのパッケージ。Reactは本物のまま
- `internal/todo`: `web/App.jsx`をGoで書いたもの
- `browser`: QuickJSとReactを、ブラウザの本物の`window`とDOMにつなぐ
- `internal/cmd/web`, `internal/cmd/goapp`: JSXで書いたアプリと、Goで書いたアプリ
- `conformance/`, `internal/cmd/conformance`: React本体のテストの実行
- `e2e/`: 素のReactとGo版の結果を、本物のブラウザで比べるテスト
- `bench/`, `internal/rows`: ベンチマーク

## Goで書く

```go
func Counter() react.Node {
	n, setN := react.UseState(0)
	return react.H("button", react.P{"onClick": func() { setN.Set(n + 1) }}, "count: ", n)
}

func main() { browser.Render("root", react.C0(Counter)) }
```

`UseState`などは、描画の途中で本物のReactのhookを呼びます。仕組みは[ADR 0008](docs/adr/0008-go-components.md)にあります。JSに触らずに作り直せます。

    GOOS=js GOARCH=wasm go build -trimpath -ldflags='-s -w' -o site/go-app.wasm ./internal/cmd/goapp

ブラウザでは`site/index.html#go`で開きます。

## 動かす

変換済みのGoコードを含むので、Go 1.27だけで作れます。

    cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" site/
    GOOS=js GOARCH=wasm go build -trimpath -ldflags='-s -w' -o site/app.wasm ./internal/cmd/web
    python3 -m http.server -d site

テストは、本物のブラウザ（Chromium）の中で動かします。

    pip install playwright && playwright install chromium
    go test ./internal/js
    GOOS=js GOARCH=wasm go test -exec "$PWD/e2e/gotest.py" ./browser
    node e2e/build.mjs && python3 e2e/test.py

## 変えて作り直す

必要なもの: Node.js、Go 1.27、clang。エンジンを作り直すときは`pip install ziglang`も必要です。

    npm ci
    ./setup.sh          # QuickJS-NG 0.19.0とwasm2goを取得（初回のみ）
    ./build.sh          # web/ を変えたとき
    ./build.sh engine   # QuickJSの版や、internal/js で使う関数を変えたとき

## ドキュメント

- [性能](docs/performance.md): 素のReactとの比較、内訳、測り方
- [互換性](docs/conformance.md): React本体のテストの結果と動かし方
- [ADR](docs/adr/README.md): 設計の判断と理由

## ライセンス

[MIT License](LICENSE)。QuickJS-NGとReactから作ったファイルが含まれます。詳しくは[THIRD_PARTY.md](THIRD_PARTY.md)にあります。
