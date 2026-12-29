# 互換性

React v19.3.1のテストを、Go化したQuickJSと自作のDOMの上で実行した結果（2026-12-29）。

基準は、同じ設定のNodeとjsdomで通った5823件。

| パッケージ | 基準 | Pass | jsdomが必要 | その他の失敗 |
|---|---:|---:|---:|---:|
| react-dom | 4226 | 3656 | 502 | 68 |
| react-reconciler | 1122 | 1112 | 0 | 10 |
| react | 390 | 378 | 0 | 12 |
| scheduler | 63 | 63 | 0 | 0 |
| use-sync-external-store | 22 | 21 | 0 | 1 |
| 合計 | 5823 | 5230 | 502 | 91 |

全体の89.8%、jsdomが必要なものを除くと98.3%。Suspenseやトランジションなどの非同期機能も、`react-reconciler`のテストに含まれている。

この数字が示すのは、自作DOMの中での互換性だけ。本物のDOMへの反映は、次の「ブラウザでの確認」で見る。

## ブラウザでの確認

同じアプリ（`e2e/App.jsx`）を素のReactとGo版で動かし、Chromiumで同じ操作をして、結果が一致することを確かめる。

    node e2e/build.mjs && python3 e2e/test.py

| シナリオ | 内容 |
|---|---|
| portal | `document.body`へのポータル、中のクリックの伝わり方 |
| title | コンポーネントの中の`<title>` |
| events | マウス、pointer、touch、wheel、scroll、キー、フォーカス、クリップボード、ドラッグ、アニメーション、読み込み |
| form | 制御された入力、チェックボックス、ラジオ、セレクト、送信ボタンごとの`FormData` |
| list | 並べ替え、削除、SVG、`ref`からのフォーカス、`window`のリスナー |

確かめていないもの: 日本語入力の変換中の動き、動画や音声の再生状態、`resize`など`window`だけに届くイベント。`window`だけに届くイベントは転送していない。

## 通っていないもの

- **jsdomが必要（502件）**: 新しい`document`を次々に作る、サーバーからのストリーミング描画とハイドレーションのテスト。[#2](https://github.com/rin2yh/react-go/issues/2)で扱う
- **サーバー描画、HTMLの引き継ぎ、別の`document`（39件）**: Web Streams、`createHTMLDocument`など。ブラウザだけで動くSPAでは使わない
- **例外の文言やテスト側の道具（31件）**: V8の`Cannot read properties of null (reading 'x')`が、QuickJSでは`cannot read property 'x' of null`になるなど。アプリの動作には影響しない
- **対応していないブラウザの機能（18件）**: ViewTransition、Range、Blob、Shadow DOM、iframe
- **クライアントの挙動の差（3件）**: 直していない理由は次のとおり
  - `movementX`の計算（2件）: jsdomのイベントに`movementX`がないことを前提に、Reactの補完を確かめるテスト。自作DOMはブラウザと同じく`movementX`を持つので、補完は使われない
  - `useSyncExternalStore`のReact 17向け互換版（1件）: 直前のテストのeffectが、次のテストの記録に混ざる。原因は特定できていない。React 19では使われない経路なので見送った

ユーザー操作を模す`simulateEventDispatch`は、jsdomの内部に依存するため、本物の操作と同じ経路（リスナーを1つ呼ぶたびにmicrotaskを流す）に差し替えている。

## 動かし方

Reactのチェックアウトに、jestやBabelなどの依存が`yarn.lock`の版で入っている必要がある（通常は`yarn install`）。
この計測では、必要なものだけをnpmで同じ版に揃えて入れた。

    git clone --depth 1 --branch v19.3.1 https://github.com/react/react ../../react
    node conformance/pack.mjs ../../react          # 変換。--base を付けると土台だけ作り直す
    cd go
    go run ./cmd/conformance                       # 全件
    go run ./cmd/conformance -v -run ReactDOMInput # 絞り込んで、失敗の内容も表示
    go run ./cmd/conformance -expect ../conformance/passing.txt

最後のコマンドは、以前通っていたテストが失敗すると終了コードが1になる。通る数が増えたら`-write ../conformance/passing.txt`で一覧を更新する。
