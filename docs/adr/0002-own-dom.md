# 0002 react-domは変えず、DOMを自作する

2026-12-29 / [0010](0010-real-dom.md)で置き換え

## 背景

QuickJSにはDOMがない。Reactの描画結果を本物のDOMへ届ける方法が要る。

## 判断

npmの`react-dom/client`を無改造で使い、QuickJSの中に必要な範囲のDOM（`web/dom/`）を用意する。DOMへの変更は操作の列として書き出し、Goが本物のDOMへ反映する。

`react-reconciler`で専用のレンダラーを書く案もあったが、イベントやフォームの挙動まで作り直すことになるため見送った。

## 設計のポイント

- 子は双方向の連結リストで持つ。挿入と削除は子の数に影響されない
- 要素の直下がテキストだけなら、テキストノードを作らず文字列で持つ。`firstChild`などで参照されたときに本物のノードにする
- チェックボックスなどの既定動作は、内部の値を直接変える。Reactはノードごとに`checked`のsetterを差し替えて変更を検知するため、setterを通すと変更に気づかない
- ユーザー操作の既定動作はブラウザが行う。`dom`側は結果の値だけを受け取る
- イベントは`document`でまとめて受け、対応するノードへ送る。`document.body`へのポータルにも届く
- ブラウザと同じく、ユーザー操作ではリスナーを1つ呼ぶたびにmicrotaskを流す

## 範囲外

レイアウト（`getBoundingClientRect`は常に0。[#3](https://github.com/rin2yh/go-react-wasm2go/issues/3)で扱う）、テキスト選択、history、iframe、Shadow DOM、複数の`document`。HTMLの解析は整ったHTMLだけを対象にする。
