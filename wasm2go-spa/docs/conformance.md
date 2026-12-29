# 互換性

React v19.3.1のテストを、Go化したQuickJSと自作のDOMの上で実行した結果（2026-12-29）。

基準は、同じ設定のNodeとjsdomで通った5823件。

| パッケージ | 基準 | Pass | jsdomが必要 | その他の失敗 |
|---|---:|---:|---:|---:|
| react-dom | 4226 | 3636 | 501 | 89 |
| react-reconciler | 1122 | 1112 | 0 | 10 |
| react | 390 | 378 | 0 | 12 |
| scheduler | 63 | 63 | 0 | 0 |
| use-sync-external-store | 22 | 21 | 0 | 1 |
| 合計 | 5823 | 5210 | 501 | 112 |

全体の89.5%、jsdomが必要なものを除くと97.9%。Suspenseやトランジションなどの非同期機能も、`react-reconciler`のテストに含まれている。

## 通っていないもの

- **jsdomが必要（501件）**: サーバーからのストリーミング描画とハイドレーションのテストで、新しい`document`を次々に作る。ブラウザで動くSPAでは使わないので、対象外にしている
- **サーバー描画のその他（45件）**: Web Streams、`createHTMLDocument`など
- **クライアント側（67件）**
  - 例外の文言がV8と違う。例: V8は`Cannot read properties of null (reading 'x')`、QuickJSは`cannot read property 'x' of null`
  - iframe、Shadow DOM、Range、ViewTransition、Blob
  - サーバーのHTMLを引き継ぐラジオボタンの初期状態、画像ボタンの座標など、フォームの細かい挙動

本物のブラウザのDOMへの反映は、この一覧では確かめていない。そこは`go test ./spa`とデモで見ている。

`simulateBrowserEventDispatch`（リスナーの合間にmicrotaskを流す、jsdom専用の部品）は、同期の`dispatchEvent`に置き換えている。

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
