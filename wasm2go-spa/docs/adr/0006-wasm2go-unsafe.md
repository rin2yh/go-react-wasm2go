# 0006 wasm2goの`-unsafe`を使う

2026-12-29 / [0012](0012-goccy-wasm2go.md)で置き換え

## 背景

実行時間の大半はインタプリタで、その中ではメモリの読み書きが目立つ。

## 判断

wasm2goに`-unsafe`を付ける。生成コードは`unsafe.Pointer`で読み書きするが、wasm2goのREADMEによると、範囲の検査は残り、`unsafe`の規則にも従う。

同時に試した次の3つは、効果が誤差の範囲だったので採用しない。

- Cのコンパイルを`-O2`から`-O3`にする
- `wasm-opt -O3`をかける
- GoのPGO

## 結果

- Goネイティブでもブラウザでも約2倍速くなった（[性能](../quickjs/performance.md)）
- Reactのテストの結果は変わらなかった
- `unsafe`を禁止する環境では使えない。その場合は`build.sh`から`-unsafe`を外して作り直す
