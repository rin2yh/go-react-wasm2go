# 互換性

React v19.3.1のテスト（261ファイル）を、変換したReactと、Chromiumの本物のDOMの上で動かした結果。ReactもテストもすべてPorfforで変換する。設定は本番ビルド相当（`NODE_ENV=production`、stableチャンネル）。

| | 合格 | 失敗 | 対象外 |
|---|---:|---:|---:|
| Goに変換する前のwasm（2026-12-30） | 5713 | 126 | 22 |
| Goに変換したもの（2026-12-29） | 5710 | 129 | 22 |
| QuickJS版（2026-12-29） | 5747 | 92 | 22 |

QuickJS版で失敗した92件のほとんどは、素のReactでもChromiumでは通らない（[記録](quickjs/conformance.md)）。

Goに変換したものの数は、橋渡しを直す前に全件を流したもの。直して合格に変わった2件（ReactDOMFloat、ReactIncremental）は、その2ファイルだけをGoにして確かめた。

## QuickJS版だけが合格する34件

ほかに、Goに変換したものだけで落ちるものが1件ある（深すぎる再帰。300秒で終わらない）。対応は[#21](https://github.com/rin2yh/go-react-wasm2go/issues/21)で扱う。

| 件数 | 理由 |
|---:|---|
| 28 | Porfforの`Error.stack`に、呼び出し元の関数の一覧がない。Reactがエラーに付ける「どのコンポーネントの中か」が出ない |
| 3 | 同じ名前の関数があると`Foo2`のように変わる（2件）。関数の`toString()`が`[native code]`になる（1件） |
| 2 | 文字列をコードとして動かす機能（`new Function`など）がない |
| 1 | 深すぎる再帰 |

深すぎる再帰は、関数の呼び出しとメモリの確保のときに調べて`RangeError`にする。Reactのサーバー側の描画は、これを捕まえて続ける。

## テストの環境

- `expect`、モック、偽タイマーはjestのパッケージをそのまま使う。変換もReactのjest設定を使う
- ユーザー操作を模す`simulateEventDispatch`は、jsdomの内部に依存するため、リスナーを1つ呼ぶたびにmicrotaskを流す形に差し替えている
- `new JSDOM(...)`を呼ぶテストは、本物の`<iframe>`を使う（[ADR 0013](adr/0013-jsdom-iframe.md)）
- 外部のサイトと、テストが作った`document`のCSSや画像は、jsdomと同じく読み込まない

## 動かし方

Reactのチェックアウトに、jestやBabelなどの依存が`yarn.lock`の版で入っている必要がある（通常は`yarn install`）。メモリは約12GB要る。

    git clone --depth 1 --branch v19.3.1 https://github.com/react/react ../../react
    node conformance/pack.mjs ../../react
    conformance/build.sh                                     # 1つのwasmにする。4コアで約3分
    python3 conformance/run.py                               # 全件。4コアで約3分
    python3 conformance/run.py -v -run ReactDOMInput         # 絞り込んで、失敗の内容も表示
    python3 conformance/run.py -plain                        # 変換しないReact
    python3 conformance/run.py -expect conformance/passing.txt

    conformance/build.sh go && python3 conformance/run.py -go -j 3   # Goに変換したもの。作るのに1組約20分、4組

`-expect`は、以前通っていたテストが失敗すると終了コードが1になる。通る数が増えたら`-write conformance/passing.txt`で一覧を更新する。

1つにまとめたGoのwasmは大きくなりすぎるので、4組に分ける。

## アプリでの確認

同じアプリを素のReactと変換版で動かし、Chromiumで同じ操作をして、結果が一致することを確かめる（`e2e/test.sh`）。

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
