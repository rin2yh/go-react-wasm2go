# このリポジトリを変更する

React（JS）を、次の順でGoのコードに変換している。変換器はすべて既存のもの。仕組みは[porffor.md](porffor.md)、ここまでの判断は[ADR](adr/README.md)にある。

    React（JS）→ Porffor → C → zig cc → wasm → goccy/wasm2go → Go → ブラウザ用のwasm

## 変換する

Go 1.27、Node.js、Python 3が要る。アプリをJSXで書き、Reactと一緒にGoへ変換することもできる。

    ./setup.sh                          # 変換の道具をそろえる（初回のみ）
    ./build.sh                          # site/ のデモを作る。約2分
    ./build.sh 入力.jsx 出力.wasm        # JSXで書いたアプリを作る。約1分
    ./build.sh engine                   # internal/engine を作り直す。porffor/ や web/runtime.js を変えたとき
    python3 -m http.server -d site      # デモを開く。index.html はJSX、index.html#go はGoで書いたTODOアプリ

## テスト

本物のブラウザ（Chromium）の中で動かす。

    pip install playwright && playwright install chromium
    GOOS=js GOARCH=wasm go test -exec "$PWD/e2e/gotest.py" ./browser   # Goのコンポーネント
    python3 e2e/start.py                                               # READMEの手順を、外のプロジェクトとして試す
    e2e/test.sh                                                        # 素のReactと同じ操作をして比べ、メモリの漏れも調べる

React本体のテストは[互換性](conformance.md)、ベンチマークは[性能](performance.md)にある。

## 中身

使う人向け:

- `react`: コンポーネントをGoで書く
- `browser`: ブラウザに表示する
- `cmd/goreact`: アプリをビルドし、確認用のサーバーを動かす

内部:

- `internal/engine`: 変換したReact（生成物）
- `porffor/`: 変換のスクリプトと、JSの側の橋渡し
- `web/`、`internal/todo`: 同じTODOアプリを、JSXとGoで書いたもの。`site/`はそのデモのページ
- `conformance/`: React本体のテスト。`e2e/`: 画面のテスト。`bench/`、`internal/rows`: ベンチマーク
