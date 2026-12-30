# ADR

設計上の判断と、その理由の記録です。

| 番号 | 判断 |
|---|---|
| [0001](0001-quickjs-to-go.md) | JSエンジンごとGoに変換する（0014で置き換え） |
| [0002](0002-own-dom.md) | react-domは変えず、DOMを自作する（0010で置き換え） |
| [0003](0003-binary-ops.md) | DOM操作はバイナリの列で渡す（0009で置き換え） |
| [0004](0004-split-engine.md) | エンジンとアプリを分ける（0014で置き換え） |
| [0005](0005-react-tests.md) | React本体のテストを互換性の基準にする |
| [0006](0006-wasm2go-unsafe.md) | wasm2goの`-unsafe`を使う（0012で置き換え） |
| [0007](0007-compare-in-browser.md) | 本物のブラウザで、素のReactと結果を比べる |
| [0008](0008-go-components.md) | コンポーネントをGoで書き、本物のReactに呼ばせる |
| [0009](0009-no-c-bridge.md) | QuickJSとの橋渡しをGoで書く（0014で置き換え） |
| [0010](0010-real-dom.md) | 自作のDOMをやめ、本物のDOMを使う |
| [0011](0011-chromium-baseline.md) | 互換性の基準を、同じChromiumで動く素のReactにする |
| [0012](0012-goccy-wasm2go.md) | 変換にgoccy/wasm2goを使う |
| [0013](0013-jsdom-iframe.md) | テストのjsdomを、本物のiframeで置き換える |
| [0014](0014-porffor.md) | QuickJSをやめ、PorfforでReactそのものをGoにする |

ファイルの場所は、判断した時点のもの。Goのモジュールは、2026-12-30に`wasm2go-spa/go`からリポジトリの一番上に移した。
