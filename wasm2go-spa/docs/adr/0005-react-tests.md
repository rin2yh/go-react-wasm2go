# 0005 React本体のテストを互換性の基準にする

2026-12-29 / 採用。基準は[0011](0011-chromium-baseline.md)で改めた

## 背景

自作のDOMとGo化したエンジンが、Reactにとって十分かどうかを確かめる手段が要る。

## 判断

React v19.3.1のテストを、Go化したQuickJSの中で実行する。同じテストをNodeとjsdomで動かした結果を基準にし、通った一覧を`conformance/passing.txt`に残す。チューニングでこの一覧から落ちるものが出たら、不具合として扱う。

- 変換はReact自身のjest設定（Babelのプラグイン）を使う
- `expect`、モック、偽タイマーはjestのパッケージをそのまま使う
- `describe`や`it`、モジュールの管理は`conformance/harness.js`で小さく実装する
- 設定は本番ビルド相当（`NODE_ENV=production`、stableチャンネル）

## 結果

手順と現状は[互換性](../quickjs/conformance.md)にある。導入の過程で、チェックボックスの変更をReactが検知できないなど、自作のテストでは見つからなかった不具合が見つかった。
