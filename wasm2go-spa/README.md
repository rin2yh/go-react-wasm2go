# wasm2go-spa

React 19.3.1（`react-dom/client`）のSPAを、wasm2goでGoコードに変換して動かす実験です。

    web/*.jsx → esbuild → QuickJS-NGバイトコード → wasm (zig cc) → wasm2go → go/reactvm/reactvm.go

- `web/App.jsx`: アプリ本体。普通のReactコード
- `web/dom.js`: QuickJS内の小さなDOM。変更を操作の列として書き出す
- `c/bridge.c`: QuickJSとGoの橋渡し
- `go/spa`: Goから使うAPIとテスト
- `go/cmd/web`: ブラウザ側。操作の列を本物のDOMへ反映する

## 動かす

変換済みのGoコードを含むので、Go 1.27だけで動きます。

    cd go && go test -bench . ./spa

ブラウザ版:

    cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" site/
    (cd go && GOOS=js GOARCH=wasm go build -trimpath -ldflags='-s -w' -o ../site/app.wasm ./cmd/web)
    python3 -m http.server -d site

## App.jsxを変えて変換し直す

必要なもの: Node.js、Go 1.27、clang、`pip install ziglang`

    npm ci
    ./setup.sh   # QuickJS-NG 0.19.0とwasm2goを取得（初回のみ）
    ./build.sh

## 性能

ヘッドレスChromiumで、クリックからDOM反映までの中央値（2026-12-29、レイアウトと描画は含まない）。

| 操作 | 素のReact | Go版 |
|---|---|---|
| カウンター +1 | 0.4ms | 4.2ms |
| 1000行のうち1行を選択 | 0.8ms | 約95ms |
| 1000行のうち100行を更新 | 1.1ms | 約170ms |
| 1000行を作成 | 7.5ms | 約2.3秒 |

計測に使ったコードは`bench/`にあります。内訳のプロファイルは未取得です。

## 範囲

- GoになったのはQuickJS。ReactとApp.jsxは、バイトコードのデータとしてGoコード内に入り、QuickJSが実行する
- `dom.js`はこのデモに必要な範囲のDOMだけを持つ。レイアウト取得、テキスト選択、`innerHTML`、ルーターが使うhistoryなどは未実装
- Suspenseなどのasync系は未検証

## ライセンス

`go/reactvm/reactvm.go`にはQuickJS-NG（`LICENSE.quickjs`）とReact（MIT）が含まれます。
