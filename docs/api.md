# APIの約束

名前と型だけでは分からない、使うときの決まり。書き方の例は[`react/example_test.go`](../react/example_test.go)にある。

## react

| 名前 | 決まり |
|---|---|
| `Node` | 描画できる値。nil、文字列、数、`*Element`、それらのスライス |
| `CreateElement` | タグか、Goの関数のコンポーネントから要素を作る。タグと、propsを取らないコンポーネントには`Props`、propsを取るコンポーネントにはその型の値を渡す。空のときは`nil`でなく`Props{}`と書く。型は渡した値から決まるので、`float64`を取るなら`1.0`、`Node`を取るなら`react.Node("x")`、空のスライスなら`[]string(nil)`のように、型の合う値を渡す。`children`を渡せるのはタグだけ。関数ごとに別のコンポーネントになる |
| `Props` | HTML要素のprops。名前はReactと同じ（`className`、`onClick`など）。propsを取らないコンポーネントには、`key`だけを渡せる |
| `Element.Key` | 並べ替えても同じ要素と見分けるためのkeyを付ける |
| `Memo`、`CreateContext` | 返す値を、パッケージの変数に入れて使う |
| `ErrorBoundary` | 中で起きたpanicとJSの例外を受け止める。元の`error`は`errors.Is`で調べられる |
| `Deps` | 前回と比べる値。nilなら毎回、空なら最初だけ実行する |
| `UseState`の`Setter`、`UseReducer`のdispatch | どのgoroutineから呼んでもよい。描画のたびに変わらないので、`Memo`したコンポーネントにそのまま渡せる。画面から外れたあとに呼ぶと、無視される |
| `Setter.Update` | 最新の値から次の値を作る |
| `UseEffect` | 画面に反映されたあとに実行する。返した関数は後始末になる。なければnilを返す |
| `UseCallback` | `Deps`が変わるまで同じ関数を返す |
| `Ref` | 変えても再描画されない |
| `NodeRef` | propsの`ref`に渡す。`Node`は、画面にある間だけDOMの要素を返し、なければnil |
| `Event` | ハンドラの中でだけ使える |
| `Object` | JSの値への参照。Goから参照されなくなると手放される |
| `Object.Get` | プロパティをたどる。途中がundefinedならnil。数は`float64`、オブジェクトは`*Object`、配列は`[]any`になる |

前回の値と比べるとき、数と文字列は中身、ポインタ、スライス、map、関数は指している先、構造体はフィールドごとに比べる。

`NewRuntime`、`Link`、`Runtime`は`browser`のためのもので、アプリからは使わない。

## tag

`tag.Div`や`tag.Button`のように、HTMLのタグごとに`CreateElement`を呼ぶ関数がある。

- 最初の引数が`react.Props`なら属性、そのほかは子になる。属性がないときは`tag.Div("x")`と、`Props{}`を省ける
- 自分で書いたコンポーネント、SVG、独自の要素には`react.CreateElement`を使う

## browser

- `Render`: `id`の要素の中に描画する。戻らないので、`main`の最後で使う
- `Mount`: 描画して戻る。1つのページで何度呼んでも、同じReactを使う
- `Run`、`RunConformance`: 変換したJSを動かすためのもので、アプリからは使わない

## cmd/goreact

    goreact dev [-addr localhost:8080] [パッケージ]
    goreact build [-o dist] [パッケージ]
    goreact fmt [ファイルかディレクトリ]

- `dev`は、ページを読み直すたびにビルドする。失敗すると、その内容をページに出す
- `dev`はReactの開発版を使い、属性名の間違いや`key`の付け忘れをブラウザのコンソールに出す。そのぶん遅いので、速さは`build`で作ったもので測る
- パッケージの中の`public/`にあるファイルも一緒に配る
- `public/index.html`を置くと、用意してあるページの代わりに使う。描画先の要素のあとで`app.js`を読み込む
- `fmt`は、複数行にわたる要素の子と閉じ括弧を1行ずつに分け、変えたファイルの名前を出す。残りは`gofmt`と同じ
