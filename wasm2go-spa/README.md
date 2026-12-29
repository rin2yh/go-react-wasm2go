# wasm2go-spa

React 19.3.1（`react-dom/client`）のSPAを、wasm2goでGoに変換したQuickJSの上で動かす実験です。

    web/*.jsx  → esbuild → QuickJSバイトコード → go/spa/app.qjsbc
    QuickJS-NG → wasm (zig cc) → wasm2go → go/quickjs/quickjs.go

- `web/App.jsx`: アプリ本体。普通のReactコード
- `web/dom/`: QuickJSの中で動く小さなDOM
- `go/js`: 変換したQuickJSを、GoからJSエンジンとして使うパッケージ
- `go/spa`: Goから使うAPIとテスト
- `go/react`: コンポーネントをGoで書くためのパッケージ。Reactは本物のまま
- `go/todo`: `web/App.jsx`をGoで書いたもの
- `go/browser`: ブラウザ側。DOM操作を本物のDOMへ反映する
- `go/cmd/web`, `go/cmd/goapp`: JSXで書いたアプリと、Goで書いたアプリ
- `conformance/`, `go/cmd/conformance`: React本体のテストの実行
- `e2e/`: 素のReactとGo版の結果を、本物のブラウザで比べるテスト
- `bench/`, `go/cmd/bench`: ベンチマーク

## Goで書く

```go
func Counter() react.Node {
	n, setN := react.UseState(0)
	return react.H("button", react.P{"onClick": func() { setN.Set(n + 1) }}, "count: ", n)
}

app, update, err := spa.Render(react.C0(Counter))                               // ネイティブ
browser.Run(func() (*spa.App, *spa.Update, error) { return spa.Render(react.C0(Counter)) }) // ブラウザ
```

`UseState`などは、描画の途中で本物のReactのhookを呼びます。仕組みは[ADR 0008](docs/adr/0008-go-components.md)にあります。JSに触らずに作り直せます。

    (cd go && GOOS=js GOARCH=wasm go build -trimpath -ldflags='-s -w' -o ../site/go-app.wasm ./cmd/goapp)

ブラウザでは`site/index.html#go`で開きます。

## 動かす

変換済みのGoコードを含むので、Go 1.27だけで動きます。

    cd go && go test ./spa

ブラウザ版:

    cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" site/
    (cd go && GOOS=js GOARCH=wasm go build -trimpath -ldflags='-s -w' -o ../site/app.wasm ./cmd/web)
    python3 -m http.server -d site

## 変えて作り直す

必要なもの: Node.js、Go 1.27、clang。エンジンを作り直すときは`pip install ziglang`も必要です。

    npm ci
    ./setup.sh          # QuickJS-NG 0.19.0とwasm2goを取得（初回のみ）
    ./build.sh          # web/ を変えたとき
    ./build.sh engine   # QuickJSの版や、go/js で使う関数を変えたとき

## ドキュメント

- [性能](docs/performance.md): 素のReactとの比較、内訳、測り方
- [互換性](docs/conformance.md): React本体のテストの結果と動かし方
- [ADR](docs/adr/README.md): 設計の判断と理由

## ライセンス

`go/quickjs/quickjs.go`はQuickJS-NG（`LICENSE.quickjs`）から変換したものです。`go/spa/*.qjsbc`にはReact（MIT）が含まれます。
