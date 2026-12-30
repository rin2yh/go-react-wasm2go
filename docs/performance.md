# 性能

2026-12-30に計測。React 19.3.1、Go 1.27.5、4コア、ヘッドレスChromium。クリックからDOM反映までの中央値（ミリ秒）で、レイアウトと描画は含まない。1回の計測。

| 1000行のリスト | 素のReact | JSXで書いたもの | Goで書いたもの |
|---|---:|---:|---:|
| カウンター +1 | 0.3 | 3.0 | 3.3 |
| 既存の`ul`に1000行を追加 | 5 | 657 | 752 |
| `ul`ごと作り直して1000行を表示 | 3 | 559 | 648 |
| 100行を更新 | 1.1 | 39 | 47 |
| 1行を選択 | 0.7 | 14 | 17 |
| 全行を削除 | 4.3 | 62 | 63 |

見える分（30行と上下5行ずつ）だけを描画すると、どの操作も50ms以内に収まる。

| 見える分だけ | 素のReact | JSXで書いたもの | Goで書いたもの |
|---|---:|---:|---:|
| 追加 | 0.6 | 24 | 28 |
| 作り直して表示 | 0.6 | 25 | 29 |
| 更新 | 0.4 | 4.7 | 5.2 |
| 選択 | 0.3 | 3.9 | 4.6 |
| 3行分スクロール | 0.5 | 6.3 | 7.8 |
| 500行分ジャンプ | 1.4 | 29 | 33 |

| React本体の`scripts/bench` | 素のReact 表示 / 更新 / 削除 | 変換版 表示 / 更新 / 削除 |
|---|---:|---:|
| pe-functional-components | 6.7 / 1.0 / 1.8 | 218 / 58 / 23 |
| pe-class-components | 7.7 / 1.4 / 2.1 | 238 / 76 / 22 |
| pe-no-components | 7.4 / 0.8 / 1.9 | 177 / 41 / 14 |
| hacker-news | 2.2 / 0.8 / 1.2 | 183 / 42 / 17 |

起動（ページを開いてから最初の描画まで、通信時間をほぼ含まない）は約0.5秒。wasmは、gzipで6.6MB。

QuickJS版の値は[記録](quickjs/performance.md)にある。

## 測り方

- 「追加」は既存の`ul`に行を足し、「作り直して表示」は`ul`ごと作り直す。行は`memo`にしてある（`dev/bench/rows.jsx`）
- 見える分だけのものは、高さ600pxの枠に20pxの行を並べる（`dev/bench/window.jsx`）
- React本体の`scripts/bench`は`ReactDOM.render`を使うので、`createRoot`と`flushSync`につなぐ（`dev/bench/official.js`）

    git clone --depth 1 --branch v19.3.1 https://github.com/react/react ../react
    dev/bench/build.sh ../react
    dev/bin/bench                   # 準備は development.md の「テスト」
    dev/bin/bench rows rows-go      # 絞り込み。-go はGoで書いたもの。window は見える分だけを描画する
