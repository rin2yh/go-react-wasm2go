# 0008 コンポーネントをGoで書き、本物のReactに呼ばせる

2026-12-29 / 採用

## 背景

目指しているのは、記述言語も実行もGoでできること。Reactは本物のまま変えない。

## 判断

Goの関数を、Reactの関数コンポーネントとして登録する（`go/react`）。状態の管理、差分の計算、イベントの配送はすべてReactが行う。`react.UseState`などは、描画の途中でReactの同じ名前のhookを呼ぶだけで、Go側に独自の仕組みは持たない。

    React（QuickJS）→ Goのコンポーネント → react.UseState → ReactのuseState → Goに戻る

JS側は`web/go/runtime.js`だけで、アプリを変えても作り直さない。

### Goの値の比較

Reactは`Object.is`で値を比べ、再描画、`deps`、`memo`を判断する。Goの値をJSに渡すときは中身の見えない箱に入れ、等しい値には同じ箱を使う。こうするとReactの判断がそのまま使える。

- 数、文字列は中身で比べる
- ポインタ、スライス、map、関数は、指している先で比べる
- 構造体はフィールドごとに比べる。JSのオブジェクトと違い、作り直しても中身が同じなら等しい

箱がJSのGCで消えると、Goの値も手放す。

### goroutine

`Setter`とdispatchは、どのgoroutineから呼んでもよい。変更は溜めておき、Goのハンドラを抜けるときか、次に手が空いたときにReactへ渡す。ハンドラの中の変更は、JSで書いたときと同じく1回の描画にまとまる。

### panic

コンポーネントやハンドラのpanicは、JSの例外に変えてReactに渡す。`react.ErrorBoundary`で受けられ、元の`error`は`errors.Is`で調べられる。wasm2goのコードをpanicで通り抜けることはない（wasmのスタックポインタが戻らなくなるため）。

## 結果

- `go/todo`は`web/App.jsx`をGoで書き直したもの。同じ操作のあとの画面が、属性まで一致する（`TestSame`、`e2e/test.py`の`todo`）
- 速さは、JSXで書いたものとほぼ同じ（[性能](../quickjs/performance.md)）
- hooksは引数に文脈を取らないので、動いているルートをパッケージの変数に置いている。ブラウザのwasmは1スレッドなので問題ない。サーバーで動かすときは見直しが要る（[#6](https://github.com/rin2yh/go-react-wasm2go/issues/6)）
- JSのGCからは、箱の中のGoの値の大きさが見えない。JSの側で循環しているものは、JSのGCが動くまで残る

## まだないもの

ポータル、Suspense、`use`、transition、`useSyncExternalStore`、サーバーでの描画とhydration（[#6](https://github.com/rin2yh/go-react-wasm2go/issues/6)）。
