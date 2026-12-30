# 0001 JSエンジンごとGoに変換する

2026-12-29 / 採用。変換ツールは[0012](0012-goccy-wasm2go.md)で変えた。[0014](0014-porffor.md)で置き換えた

## 背景

ReactのSPAを、wasm2goでGoに変換して動かしたい。wasm2goの入力はwasmなので、JSのReactは直接変換できない。

## 判断

QuickJS-NG 0.19.0をwasmにし、[ncruces/wasm2go](https://github.com/ncruces/wasm2go)でGoに変換する。Reactとアプリはバイトコードにして、その上で動かす。

ncruces/wasm2goを選んだのは、出力が標準ライブラリだけに依存し、`GOOS=js`のブラウザ用wasmとしてもビルドできたため。

## 検討した案

- **Static Hermes**: JSを直接wasm命令にするので、インタプリタの層がなくなる。未検証。速度をさらに求めるときの次の候補
- **goccy/wasm2go**: WASIの実装やアセンブリ出力を持つ。`GOOS=js`は対応プラットフォームの一覧になく、今回の用途では見送った
- **Ekuma**: Goで書かれたJSエンジン。変換は不要になるが、「wasm2goで変換したものを使う」という目的から外れる

## 結果

- GoになったのはQuickJSで、Reactのロジックはバイトコードのまま残る
- cgoもNodeも要らず、`go test`だけでSPAを操作できる
- 実行時間の大半はQuickJSのインタプリタになる（[性能](../quickjs/performance.md)）
