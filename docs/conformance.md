# 互換性

React v19.3.1のテスト（261ファイル）を、変換したReactと、Chromiumの本物のDOMの上で動かした結果。ReactもテストもすべてPorfforで変換する。設定は本番ビルド相当（`NODE_ENV=production`、stableチャンネル）。

| | 合格 | 失敗 | 対象外 |
|---|---:|---:|---:|
| Goに変換する前のwasm（2026-12-30） | 5717 | 122 | 22 |
| Goに変換したもの（2026-12-30。下の4件を直す前） | 5712 | 127 | 22 |
| QuickJS版（2026-12-29） | 5747 | 92 | 22 |

QuickJS版で失敗した92件のほとんどは、素のReactでもChromiumでは通らない（[記録](quickjs/conformance.md)）。

## QuickJS版だけが合格する30件

どれもPorffor本体の対応が要る（[#21](https://github.com/rin2yh/go-react-wasm2go/issues/21)）。

| 件数 | 理由 |
|---:|---|
| 28 | Porfforの`Error.stack`に、呼び出し元の関数の一覧がない。Reactがエラーに付ける「どのコンポーネントの中か」が出ない |
| 1 | 関数の`toString()`が`[native code]`になる |
| 1 | 実行中に作った文字列を、コードとして動かせない（`Function(文字列)`） |

ほかに、Goに変換したものだけで落ちるものが1件ある（[#30](https://github.com/rin2yh/go-react-wasm2go/issues/30)）。1万段の再帰のテストで、Goにする前はブラウザのスタックの上限が先に働くが、Goにはその上限がない。下の検査にかかる前に、文字列の連結でJSのメモリを使い切る。

## 深すぎる再帰

関数の呼び出しとメモリの確保のときにスタックの深さを調べ、`RangeError`にする。Reactのサーバー側の描画は、これを捕まえて、浅い所からやり直す。

投げたあとは、受け止める側（`catch`）が後始末を終えるまで、スタックを少しだけ余分に使わせる（`dev/convert/entry.c`）。上限のすぐ下で受け止めると、後始末の途中でもう一度`RangeError`になり、Reactが状態を戻し切れない。

## テストの環境

- `expect`、モック、偽タイマーはjestのパッケージをそのまま使う。変換もReactのjest設定を使う
- jest-mockは、名前のあるモックを`new Function`で作る。変換したものでは動かせないので、同じ働きの関数を返す（`dev/conformance/harness.js`）
- esbuildは、外側と同じ名前の関数やクラスを`Foo2`のように変える。テストのファイルでは、元の名前を付け直させる（`keepNames`）
- ユーザー操作を模す`simulateEventDispatch`は、jsdomの内部に依存するため、`bridge.cjs`の`__asUser`（[変換の仕組み](porffor.md#ブラウザとの受け渡し)）を使う形に差し替えている
- `new JSDOM(...)`を呼ぶテストは、本物の`<iframe>`を使う（[ADR: jsdomとiframe](adr/20261230075402-jsdom-iframe.md)）
- `harness.js`がjestの代わりに、モジュールの管理と`describe` / `it`の実行を受け持つ。`shims.js`は、Node.jsの標準モジュールのうち、テストに要る分だけの代わり。ストリームは流量を制御しない
- サーバーの描画を流し込む`insertNodesAndExecuteScripts`は、ブラウザ側のmicrotaskを流し切ってから先に進む形に差し替えている
- `ReactJSDOM.js`が書き換えるので、`jsdom`は読み込むたびに新しいものを渡す
- 誰も捕まえなかった例外は、jestと同じくテストの失敗にする。テストが`window`の`error`を監視している間と、テストが作った`window`のエラーは除く
- テストが差し替えたタイマーは、流し込まれた`<script>`も使う
- 古いReact（17）は、`resetModules`のたびに作り直せるように、モジュールとして登録する
- 外部のサイトと、テストが作った`document`のCSSや画像は、jsdomと同じく読み込まない

## 動かし方

Reactのチェックアウトに、jestやBabelなどの依存が`yarn.lock`の版で入っている必要がある（通常は`yarn install`）。メモリは約12GB要る。

    git clone --depth 1 --branch v19.3.1 https://github.com/react/react ../react
    node dev/conformance/pack.mjs ../react                       # --base を付けると、環境とharnessだけを作り直す
    dev/conformance/build.sh                                     # 1つのwasmにする。4コアで約3分
    dev/bin/conformance                                          # 全件。4コアで約3分
    dev/bin/conformance -v -run ReactDOMInput                    # 絞り込んで、失敗の内容も表示
    dev/bin/conformance -plain                                   # 変換しないReact
    dev/bin/conformance -expect dev/conformance/passing.txt

    dev/conformance/build.sh go && dev/bin/conformance -go -j 3   # Goに変換したもの。作るのに1組約20分、4組

`-expect`は、以前通っていたテストが失敗すると終了コードが1になる。通る数が増えたら`-write dev/conformance/passing.txt`で一覧を更新する。

1つにまとめたGoのwasmは大きくなりすぎるので、4組に分ける。`split.mjs`が、大きさのそろう組に分ける（`GROUP=1/4`）。`TESTS`と`MODULES`に正規表現を渡すと、一部のテストやモジュールだけで試せる。

## アプリでの確認

同じアプリを素のReactと変換版で動かし、Chromiumで同じ操作をして、結果が一致することを確かめる（`dev/e2e/test.sh`）。

| シナリオ | 内容 |
|---|---|
| portal | `document.body`へのポータル、中のクリックの伝わり方 |
| title | コンポーネントの中の`<title>` |
| events | マウス、pointer、touch、wheel、scroll、キー、フォーカス、クリップボード、ドラッグ、アニメーション、読み込み |
| form | 制御された入力、チェックボックス、ラジオ、セレクト、送信ボタンごとの`FormData` |
| list | 並べ替え、削除、SVG、`ref`からのフォーカス、`window`のリスナー |
| layout | `getBoundingClientRect`、`offsetWidth`、`scrollHeight`、`getComputedStyle`などの値 |
| bridge | 関数、エラー、循環するオブジェクト、`<script>`と共有する値、iframeの受け渡し |
| todo | JSXで書いたTODOアプリと、Goで書いた同じアプリの比較 |

日本語の変換中の入力は、Chromiumで素のReactと比べて一致した（手元での確認）。確かめていないもの: 動画や音声の再生状態、Chromium以外のブラウザ。
