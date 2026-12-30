# 0010 自作のDOMをやめ、本物のDOMを使う

2026-12-29 / 採用。[0002](0002-own-dom.md)を置き換える

## 背景

QuickJSにはDOMがないので、必要な範囲のDOMをJSで自作していた（約1,000行）。しかし、画面を操作するのはブラウザの中だけで、そこには本物のDOMがある。自作のDOMは、ブラウザと挙動を合わせ続ける手間がかかり、レイアウトの結果も読めなかった。

## 判断

QuickJSから、ブラウザのオブジェクトをそのまま読み書きできるようにする（`go/browser/window.go`）。

    React（QuickJS）→ go/browser → 本物のwindowとDOM

QuickJSには、プロパティの読み書きや呼び出しをホストに任せる仕組み（exotic object）がある。これを使い、特定のAPIに限らず、ブラウザのオブジェクトなら何でも扱えるようにした。

- QuickJSで見つからない変数は、本物の`window`から探す。`document`、`setTimeout`、`FormData`などに個別の対応は要らない
- 名前が`_`で始まるプロパティは、QuickJSの中に置く。Reactが要素に付ける目印（`__reactFiber$`など）がこれにあたる。例外は[0013](0013-jsdom-iframe.md)にある
- QuickJSの関数は、ブラウザからは普通の関数に見える。同じ関数には同じものを渡すので、`removeEventListener`も効く
- そのほかのオブジェクトは写しを渡す。戻ってきたら元のオブジェクトになる。配列は両方向とも写し
- イベントはブラウザが直接リスナーを呼ぶ。終わるたびにmicrotaskを流す

### 2つのGCにまたがる輪

Reactは`<input>`などに直接リスナーを付け、そのリスナーが要素を参照する。要素はブラウザ、リスナーはQuickJSにあるので、どちらのGCからも回収できない輪になる。画面から外した`<input>`が残り続けることを、テストで見つけた。

画面から外れ、QuickJSから使われていない木の要素については、リスナーの持ち主をGoからQuickJSの中に移す。輪がQuickJSの中で閉じ、そのGCで回収できる（`go/browser/listener.go`）。

## 結果

- `web/dom/`、操作の列、`go/spa`がなくなった
- 速さは全項目で同じか、速くなった（[性能](../quickjs/performance.md)）
- React本体のテストは、本物のDOMの上で動かす（[0011](0011-chromium-baseline.md)）
- `getBoundingClientRect`などが使える（`e2e/test.py`の`layout`、[#3](https://github.com/rin2yh/go-react-wasm2go/issues/3)）
- ブラウザの外では画面を動かせない。Goのテストも`GOOS=js`でビルドし、Chromiumの中で動かす（`e2e/gotest.py`）

## 制約

- 写しを渡すので、JSで書いたコードが渡したオブジェクトをあとから書き換えても、ブラウザには伝わらない
- TypedArrayやArrayBufferは、中身を渡せない。通信などはGoで行う
- JSのクラスを`customElements.define`に渡せない
- 関数を要素のプロパティに直接入れ、その関数が要素を参照すると、上の輪が残る。`addEventListener`とReactのイベントは対象外
