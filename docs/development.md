# このリポジトリを変更する

React（JS）を、次の順でGoのコードに変換している。変換器はすべて既存のもの。仕組みは[porffor.md](porffor.md)、ここまでの判断は[ADR](adr/README.md)にある。

    React（JS）→ Porffor → C → zig cc → wasm → goccy/wasm2go → Go → ブラウザ用のwasm

## 変換する

Go 1.27とNode.jsが要る。アプリをJSXで書き、Reactと一緒にGoへ変換することもできる。

    internal/setup.sh                      # 変換の道具をそろえる（初回のみ）
    internal/build.sh                      # internal/site/ のデモを作る。約2分
    internal/build.sh 入力.jsx 出力.wasm    # JSXで書いたアプリを作る。約1分
    internal/build.sh engine               # internal/engine を作り直す。internal/porffor/ や internal/web/runtime.js を変えたとき

`internal/site/`を適当なHTTPサーバーで開くと、`index.html`はJSX、`index.html#go`はGoで書いたTODOアプリになる。

## テスト

本物のブラウザ（Chromium）の中で動かす。

    go -C internal/e2e run github.com/mxschmitt/playwright-go/cmd/playwright install --with-deps chromium
    go -C internal/e2e build -o ../bin/ ./cmd/...
    GOOS=js GOARCH=wasm go test -exec "$PWD/internal/bin/gotest" ./react ./browser   # Goのコンポーネント
    go -C internal/e2e test -v -run Start .                                 # READMEの手順を、外のプロジェクトとして試す
    internal/e2e/test.sh                                                    # 素のReactと同じ操作をして比べ、メモリの漏れも調べる

環境変数`CHROMIUM`に実行ファイルを指定すると、手元のChromiumを使う。

[gomu](https://github.com/sivchari/gomu)で、`react`と`browser`のコードをわざと壊し、テストが気づくかを調べられる。1か所ごとにブラウザを動かすので、数秒ずつかかる。プルリクエストでは、変えた行だけをCIで調べ、結果をコメントとジョブの概要に出す。

    internal/e2e/gomu.sh --changed-lines                    # mainから変えた行だけ
    internal/e2e/gomu.sh --incremental=false --shard 1/4    # 全体を4つに分けた1つ目
    internal/bin/gomu survivors                             # テストが気づかなかったものの一覧

`TestHandles`は1回に15秒かかるので、gomuでは動かさない。

React本体のテストは[互換性](conformance.md)、ベンチマークは[性能](performance.md)にある。

## 中身

使う人向け:

- `react`: コンポーネントをGoで書く
- `browser`: ブラウザに表示する
- `cmd/goreact`: アプリをビルドし、確認用のサーバーを動かす

内部。使う人は見なくてよいものを、すべて`internal/`に置く:

- `internal/engine`: 変換したReact（生成物）
- `internal/porffor/`: 変換のスクリプトと、JSの側の橋渡し
- `internal/web/`、`internal/todo`: 同じTODOアプリを、JSXとGoで書いたもの。`internal/site/`はそのデモのページ
- `internal/conformance/`: React本体のテスト。`internal/bench/`、`internal/rows`: ベンチマーク
- `internal/e2e/`: ブラウザを動かすテストと道具。Playwrightを使うので、ライブラリの依存を増やさないように、別のGoモジュールにしている
- `internal/setup.sh`、`internal/build.sh`、`internal/package.json`: 変換の道具と、もとになるReactをそろえて、変換する
