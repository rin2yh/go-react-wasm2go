# 0016 GoとJSの値を、16バイトの並びで受け渡す

2026-12-30 / 採用。[0008](0008-go-components.md)の「Goの値の比較」を、Porffor版で実装したときの判断

## 背景

変換したReactのメモリとGoの間では、数しか直接渡せない。要素の木を値ごとに渡すと、行き来が多くなる。

## 判断

1つの値を16バイト（種類4、長さ4、値8）で表し、木をまとめて1回で渡す。配列、オブジェクト、要素は、中身があとに続く。

- 文字列は、ASCIIだけならLatin-1、ほかはUTF-16で渡す。UTF-16は偶数の番地に置く
- propsはキーの順に渡す。Goのmapの順番は毎回変わるため
- 並べるための`writer`は使い回す。並べている途中で別のJSの関数を呼ぶことがあるので、1つに決めず、空いているものを使う
- コンポーネントやハンドラのpanicは、並べかけの値を捨ててから、JSの例外として渡す
- イベントのオブジェクトは、ハンドラが終わればすぐ手放す
- hookは引数に`Runtime`を取らないので、動いているものを`cur`に置く。描画中の`focus()`がイベントを起こすと入れ子になるため、抜けるときに前の値へ戻す

### 値の同一性

JSの`Object.is`にあたる比較を、Goの`==`でできる値（`ident`）に直して行う。

- NaN同士は等しいとみなす。Goの`==`では等しくならないので、専用の値に置き換える。floatを含む構造体も、フィールドごとに調べる
- 関数は、クロージャの番地で比べる。`reflect.Value.Pointer`が返すのはコードの番地で、捕まえた変数の違いが分からない
- `Memo`は、返した関数ごとに別のコンポーネントとして扱う

## 揃えるもの

番号や並びは両側に書いてある。片方を変えたら、もう片方も変える。

| Go | 相手 |
|---|---|
| `react/value.go`の`tag…` | `dev/convert/bridge.cjs`の`GO_…`と値の種類 |
| `react/runtime.go`の`fn…` | `dev/convert/runtime.js`の関数の並び |
| `browser/browser.go`の`tag…`、`op…` | `dev/convert/bridge.cjs`のenum、`dev/convert/entry.c` |
| `browser/sweep.go`の`treeDead`（-3）と、-2、0 | `dev/convert/entry.c`の`tree` |
| `browser/browser.go`の`appMemory`、`conformanceMemory` | `dev/convert/c.sh`の`ARENA`（[0017](0017-gc.md)） |
