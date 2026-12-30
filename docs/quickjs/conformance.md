# 互換性

> QuickJS版の記録。コードと動かし方は[README](README.md)にある。

React v19.3.1のテストを、Go化したQuickJSと、Chromiumの本物のDOMの上で動かした結果（2026-12-29）。**5747件が通る。**

基準は、同じテストを同じChromiumのJSエンジン（V8）で動かした、素のReactの結果（[ADR: Chromiumの基準](../adr/20261229190054-chromium-baseline.md)）。

| パッケージ | 素のReactで通る | そのうちGo版でも通る | Nodeの環境のテストで通る |
|---|---:|---:|---:|
| react-dom | 4080 | 4079 | 89 |
| react | 346 | 340 | 38 |
| react-reconciler | 547 | 546 | 569 |
| scheduler | 26 | 26 | 37 |
| use-sync-external-store | 18 | 18 | 3 |
| 合計 | 5017 | 5009 | 736 |

ほかに、素のReactでは通らずGo版だけで通るものが2件ある。

Nodeの環境のテスト（55ファイル）はDOMを使わないので、素のReactとChromiumで比べる対象から外した。以前通っていたものは、すべて通っている。

## 差の8件

7件は、JSエンジン自身が出すエラーの文面の違い。例外の種類と起きる場所は同じで、許容する。

| 起きたこと | V8 | QuickJS |
|---|---|---|
| undefinedのプロパティを読んだ（4件） | `Cannot read properties of undefined (reading 'x')` | `cannot read property 'x' of undefined` |
| 関数でないものを呼んだ（3件） | `… is not a function` | `not a function` |

残りの1件は`ReactDOMFloat`の`should preload only once even if you discover a stylesheet, script, or moduleScript late`。`await 0`を2回待つ間に、流し込まれた`<script>`のPromiseが進むことを前提にしている。Go版ではmicrotaskの列がQuickJSとブラウザに分かれているので、まだ進んでいない（[ADR: jsdomとiframe](../adr/20261230075402-jsdom-iframe.md)）。

## jsdomを使うテスト

サーバーからのストリーミング描画とハイドレーションなど、テストの中で`new JSDOM(...)`を呼ぶ13ファイル。`document`を作るたびに本物の`<iframe>`を使う（[ADR: jsdomとiframe](../adr/20261230075402-jsdom-iframe.md)）。Nodeとjsdomで通る501件のうち、493件が通る。

通らない8件のうち1件は上に書いたもの。残りの7件は、素のReactでもChromiumでは通らない。

| 理由 | 件数 |
|---|---:|
| 中断したときのエラーの文面が、NodeとChromiumで違う | 3 |
| `view-transition-name`を、jsdomは知らないがChromiumは`style`に残す | 3 |
| `display: none !important`の`!important`が、jsdomでは表示されない | 1 |

## 素のReactでも通らないもの

- **jsdomに合わせた期待値**: `display: none !important`の`!important`がない、URLが`http://localhost/`であることを前提にする、など

自作のDOMで通っていて、本物のDOMで通らなくなったものは39件ある。すべて素のReactでも通らない。逆に、新しく通るようになったものは45件ある。

## テストの環境

- `expect`、モック、偽タイマーはjestのパッケージをそのまま使う。変換もReactのjest設定を使う
- ユーザー操作を模す`simulateEventDispatch`は、jsdomの内部に依存するため、リスナーを1つ呼ぶたびにmicrotaskを流す形に差し替えている
- 外部のサイトと、テストが作った`document`のCSSや画像は、jsdomと同じく読み込まない
- 設定は本番ビルド相当（`NODE_ENV=production`、stableチャンネル）

## アプリでの確認

同じアプリを素のReactとGo版で動かし、Chromiumで同じ操作をして、結果が一致することを確かめる。

    node e2e/build.mjs && python3 e2e/test.py

| シナリオ | 内容 |
|---|---|
| portal | `document.body`へのポータル、中のクリックの伝わり方 |
| title | コンポーネントの中の`<title>` |
| events | マウス、pointer、touch、wheel、scroll、キー、フォーカス、クリップボード、ドラッグ、アニメーション、読み込み |
| form | 制御された入力、チェックボックス、ラジオ、セレクト、送信ボタンごとの`FormData` |
| list | 並べ替え、削除、SVG、`ref`からのフォーカス、`window`のリスナー |
| layout | `getBoundingClientRect`、`offsetWidth`、`scrollHeight`、`getComputedStyle`などの値 |
| todo | JSXで書いたTODOアプリと、Goで書いた同じアプリの比較 |

確かめていないもの: 日本語入力の変換中の動き、動画や音声の再生状態、Chromium以外のブラウザ。

## 動かし方

Reactのチェックアウトに、jestやBabelなどの依存が`yarn.lock`の版で入っている必要がある（通常は`yarn install`）。

    git clone --depth 1 --branch v19.3.1 https://github.com/react/react ../../react
    node conformance/pack.mjs ../../react                    # 変換。--base を付けると土台だけ作り直す
    python3 conformance/run.py                               # 全件。2コアで約10分
    python3 conformance/run.py -v -run ReactDOMInput         # 絞り込んで、失敗の内容も表示
    python3 conformance/run.py -plain                        # 素のReact。約1分
    python3 conformance/run.py -expect conformance/passing.txt

最後のコマンドは、以前通っていたテストが失敗すると終了コードが1になる。通る数が増えたら`-write conformance/passing.txt`で一覧を更新する。
