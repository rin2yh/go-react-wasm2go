# 互換性の基準を、同じChromiumで動く素のReactにする

2026-12-29 / 採用。[React本体のテスト](20261229125647-react-tests.md)の基準を改める

## 背景

これまでの基準は、Nodeとjsdomで通ったテストだった。本物のDOMに切り替えると、jsdomに合わせた期待値のために落ちるテストが出る。たとえばReactが付ける`display: none !important`は、jsdomでは`!important`が表示されない。

## 判断

同じテストを、QuickJSを使わずに同じChromiumのV8でも動かす（`conformance/run.py -plain`）。素のReactがそこで通るテストを、すべて通すことを目標にする。

- DOMを使わないテスト（55ファイル）は、これまでどおりNodeとjsdomの結果と比べる
- JSエンジン自身が出すエラーの文面の差は、対象から外す
- 通った一覧は`conformance/passing.txt`に残し、CIで後退を見つける

## 結果

Goの不具合と、環境の違いを区別できるようになった。現状は[互換性](../quickjs/conformance.md)にある。
