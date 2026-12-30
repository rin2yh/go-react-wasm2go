# Reactの開発版も、Goに変換できるようにする

2026-12-30 / 採用

## 背景

Reactの開発版は、`onclick`のような属性名の間違いや、`key`の付け忘れをコンソールで知らせる。`Props`は名前を自由に書けるので、この知識を使いたい。そのまま変換すると、`ErrorBoundary`が効かず、正しい画面にも警告が出た。

## 判断

`dev/convert/build.sh engine-dev`で、開発版を`dev/convert/o/engine-dev`に作る。`go build`の`-overlay`で`internal/engine`と差し替えて使う。開発版が動くように、次の3つを変える。

- `console.createTask`を使わない。Reactはコンポーネントをこれ経由で呼ぶが、ブラウザをまたぐので、中で起きた例外がReactに届かない
- 並べて書いた子が2つ以上なら`jsxs`、そのほかは`jsx`で要素を作る。Reactは、`jsx`に渡した配列の子に`key`を求める
- Goの値を包む`Box`が、`current`を持つと答える。Reactは、`ref`に渡したものが`current`を持つかを調べる

本番版でも同じコードを使う。

## 引き換えにしたもの

- 開発者ツールの非同期のスタックに、Reactのコンポーネントは出ない
- CIで開発版の変換とテストも行うので、数分長くなる

## まだ決めていないこと

`goreact dev`で開発版を使うには、変換したコードを配る必要がある。約61MB、圧縮して約8MBある。
