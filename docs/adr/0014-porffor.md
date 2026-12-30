# 0014 QuickJSをやめ、PorfforでReactそのものをGoにする

2026-12-30 / 採用。[0001](0001-quickjs-to-go.md)、[0004](0004-split-engine.md)、[0009](0009-no-c-bridge.md)を置き換える

## 背景

目指しているのは、React自体が自動変換でGoになること。QuickJS版でGoになったのはJSエンジンで、ReactはJSのまま解釈されていた。

## 判断

JSをCに変換する[Porffor](https://github.com/CanadaHonk/porffor)を使い、ReactをGoの関数にする。変換器は自作しない。

    React（JS）→ Porffor → C → zig cc → wasm → goccy/wasm2go → Go

- Goで書いたアプリが使うReactは、変換したGoを`go/engine`に入れておく。使う側に要るのはGoだけ
- JSXで書いたアプリは、Reactごと変換する
- Goのコンポーネントを、変換したReactから呼ぶ。[0008](0008-go-components.md)の考え方と、`go/react`の書き方は変えない
- 本物のDOMにつなぐ規則は、[0010](0010-real-dom.md)のものを引き継ぐ

仕組みは[porffor.md](../porffor.md)にある。

## 検討した案

- **Static Hermes**: 同じくJSをCにできる。橋渡しにC++が要り、起動が約1.6秒、gzipで10.9MBになる
- **QuickJS版を残す**: React本体のテストは34件多く通るが、ReactがGoにならない

## 結果

| | QuickJS版 | Porffor版 |
|---|---:|---:|
| 1000行を追加（JSX） | 865ms | 657ms |
| 1行を選択（JSX） | 41ms | 14ms |
| 作り直して表示（JSX） | 482ms | 559ms |
| wasm（gzip） | 3.1MB | 6.6MB |
| React本体のテスト | 5747件 | 5713件 |

2つは別の時刻に測っている。

- Reactの中の計算が多い操作は速くなり、DOMを多く作る操作は遅くなった
- テストの差の34件は、Porffor自身の制約による（[互換性](../conformance.md)）
- JSXで書いたアプリを1行変えると、変換に約1分かかる。Goで書いたアプリは、`go build`だけで済む
- `go/engine`は約34MB、216ファイル（圧縮すると約5MB）

## 注意

- [0012](0012-goccy-wasm2go.md)のとおり、ブラウザ用のビルドではメモリの範囲外アクセスを検出できない
- Porfforは開発中のもの（alpha）。版を固定し、`porffor/c.sh`が生成されたCを書き換える。書き換える場所が見つからなければ、変換を止める
