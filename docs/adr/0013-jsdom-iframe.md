# 0013 テストのjsdomを、本物のiframeで置き換える

2026-12-29 / 採用

## 背景

React本体のテストのうち501件は、`new JSDOM(...)`で新しい`document`を作り、サーバーが作ったHTMLを流し込んで、中の`<script>`を実行する。画面は本物のDOMなので（[0010](0010-real-dom.md)）、jsdomは動かない。

## 判断

`new JSDOM(...)`のたびに`<iframe>`を1つ作り、その`window`を返す（`conformance/harness.js`）。`<script>`の実行はブラウザに任せる。素のReact（`run.py -plain`）でも同じものを使う。

jsdomに合わせて、次のようにする。

- `document`の中のタイマーは、jestの偽タイマーで動かす。jestの中のjsdomもそうなっている
- CSSや画像の要求には返事をしない。失敗にすると`error`イベントが起きてしまう
- HTMLは先に解析してから移し、`<script>`を順に入れ直す。直接書くと、Chromiumは`<body>`の中のCSSを待って解析を止める
- `document.startViewTransition`は、ないことにする

## 見つかった不具合

名前が`_`で始まるプロパティは、すべてQuickJSの中に置いていた。しかし`_reactRetry`と`_p`は、サーバーのHTMLに入る`<script>`とReactが、hydrationや読み込みの進み具合を伝え合うのに使う。互いに見えないので、サーバーの描画が遅れて届いた部分がhydrationされなかった。

実行中のView Transitionを伝える`__reactViewTransition`も同じ。

この3つと、ほかのwindowのグローバル変数は、ブラウザに置くようにした（`go/browser/window.go`）。Promiseを渡すときは`then`も渡し、ブラウザから待てるようにした。

## 制約

- microtaskの列は、QuickJSとブラウザに分かれている。QuickJSが動いている間は、ブラウザ側のPromiseが進まない。テストでは、HTMLを流し込んだあとにブラウザ側を流し切る
- `_reactRetry`の関数はブラウザ側から参照されるので、サーバーの描画を待っていた境界の目印は、[0010](0010-real-dom.md)の「2つのGCにまたがる輪」として残ることがある
