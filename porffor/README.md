# PorfforでReactをGoにする

React 19.3.1（react-domを含む）を、JSエンジンに解釈させずにGoの関数にし、ブラウザの本物のDOMにつなぐ。使う変換器はすべて既存のもの。こちらを本命とし、`../wasm2go-spa`（JSエンジンをGoにして、ReactはJSのまま動かす）から置き換えていく。

    JS -> Porffor -> C -> zig cc -> wasm -> goccy/wasm2go -> Go -> (GOOS=js) wasm

    (cd ../wasm2go-spa && ./setup.sh)
    ./setup.sh
    ./build.sh button.jsx o/button.wasm && python3 test.py o/button.wasm   # 約1分。playwrightが必要
    ./test.sh                                                               # 入力欄などの操作を素のReactと比べ、メモリの漏れも調べる。約3分
    ./build.sh rows.jsx o/rows.wasm && python3 bench.py o/rows.wasm

生成されるGoは約36MBあるため、リポジトリには入れない。

## 仕組み

- `bridge.cjs`: 変換するJSに入れる橋渡し。ブラウザのオブジェクトを`Proxy`で見せ、読み書きと呼び出しを1つの関数`host_op`に頼む。`Porffor.c`でCを直接書く。アプリとReact本体のテストで同じものを使う
- `go/browser`: その相手。`host_op`を`syscall/js`で実行する
- `raw.js`: 同じ働きをJSで書いたもの。Goに変換する前のwasmを動かし、不具合がどちらにあるかを見分ける
- `pack.mjs`: JSXを1つのJSにまとめる。`globals.mjs`で、Porfforが自分の組み込みにつなぐ名前（`setTimeout`など）をブラウザのものに変える
- `porf.mjs`: Porfforのコンパイラを、Node用の代替を取り込まない設定で呼ぶ
- `c.sh`: 生成されたCを書き換えてコンパイルする（GC、`main`、メモリの上限、深すぎる再帰の検査）
- `entry.c`: 外から何度も入るための入口

**GCは、JSが何も動いていないときにだけ動かす。** PorfforのGCはCのスタックを見て生きている値を探すが、wasmでは途中の値が局所変数にあり、見えないため。

## 使い終えたものの解放

JSのGCとブラウザのGCは、互いの中を見られない。要素に付けたリスナーがその要素を参照すると、両方にまたがる輪になり、どちらからも回収できない。

- ふだんは、JSから使われていない要素の番号だけを手放す。`_`で始まる情報（Reactの目印）やリスナーを持つ要素は残す
- 番号が前回の倍に増えたら、JSから使われているものと画面にあるものを除いた残りを、参照のつながりごとブラウザに写す（`entry.c`、`go/browser/weak.js`）。ブラウザのGCが輪全体を見られるようになる
- 画面にない要素でも、読み込み中の画像のように、ブラウザが使っている間はリスナーが動く

20組の入力欄と画像の出し入れを360回繰り返したとき（`leak.py`）。漏れていると、60回ごとに要素が約1.2万個ずつ増える。

| | 残る要素 |
|---|---:|
| 素のReact | 160 |
| Porffor版 | 200〜2,500 |

GCが動くまでの分が残るので、数は上下する。

- `WeakRef`の表はGoに置かない。Goは小さい値を2つずつ同じ場所に置くので、長く残る値の隣に置かれたものが道連れで残る
- PorfforのGCは、Cのスタックにある値を参照かもしれないとみなす。古い値を見誤って全部が残ることがあったので、見ないようにした

## 結果（2026-12-29、4コア、Go 1.27.5、headless Chromium）

ポータル、`<title>`、各種イベント、フォーム（入力欄、チェックボックス、ラジオ、選択、複数行、送信）、並べ替え、レイアウトの読み取りが、素のReactと同じ結果になる（`test.sh`。QuickJS版の`e2e`と同じアプリと操作）。日本語の変換中の入力と、文の途中への挿入も、手元で素のReactと比べて一致した。

1000行のリストは、クリックからDOM反映までの中央値（ミリ秒）。QuickJS版は1回、Porffor版は2回の平均。2つは別の時刻に測っている。

| | QuickJS版 | Porffor版 |
|---|---:|---:|
| カウンター +1 | 3.1 | 2.9 |
| 追加 | 865 | 656 |
| 更新 | 76 | 39 |
| 1行を選択 | 41 | 13 |
| 全行を削除 | 64 | 59 |
| 作り直して表示 | 482 | 553 |
| wasm（gzip） | 3.1MB | 6.5MB |

## React本体のテスト

`conformance/`で、QuickJS版と同じ261ファイルのテストを、同じ仕組み（`wasm2go-spa/conformance/run.py`）で動かす。ReactもテストもすべてPorfforで変換する。

    (cd ../wasm2go-spa && node conformance/pack.mjs <reactのチェックアウト>)
    ./conformance/build.sh                                      # 4組。1組に約20分、メモリ約12GB
    (cd ../wasm2go-spa && python3 conformance/run.py -porffor go -j 3)   # rawなら、Goにする前のwasmを動かす

| | 合格 | 失敗 | 対象外 |
|---|---:|---:|---:|
| QuickJS版 | 5747 | 92 | 22 |
| Porffor版（Goにする前のwasm） | 5713 | 126 | 22 |
| Porffor版（Go） | 5710 | 129 | 22 |

Porffor版だけが合格するものはない。Goの数は、その後の橋渡しの修正より前に全件を流したもの。修正で合格に変わった2件（ReactDOMFloat、ReactIncremental）は、その2ファイルだけをGoにして確かめた。これを除くと、Goにしたことによる違いは1件だけだった。Go版の全件は、3並列で約20分。

QuickJS版だけが合格する35件（修正後）の理由:

| 件数 | 理由 |
|---:|---|
| 28 | Porfforの`Error.stack`に、呼び出し元の関数の一覧がない。Reactがエラーに付ける「どのコンポーネントの中か」が出ない |
| 3 | 同じ名前の関数があると`Foo2`のように変わる（2件）。関数の`toString()`が`[native code]`になる（1件） |
| 2 | 深すぎる再帰。うち1件はGo版だけで、300秒で終わらない |
| 2 | 文字列をコードとして動かす機能（`new Function`など）がない |

- 深すぎる再帰は、関数の呼び出しとメモリの確保のときに調べて`RangeError`にする。Reactのサーバー側の描画は、これを捕まえて続ける
- 1つのwasmは約260MB（圧縮前）。変換元に566個のモジュールとテストの約4分の1が入っているため

- Porfforの`Promise.prototype.then`は、`Proxy`を渡すと黙って無視する。ブラウザの関数は`Proxy`で見せているので、`bridge.cjs`で普通の関数に包む。`Promise.resolve(1).then(ブラウザの関数)`のように、変換時に`Promise`とわかる書き方では、この対策が効かない

## まだのもの

- 橋渡しの一部が`new Function`を使う。`unsafe-eval`を禁じるCSPのページでは動かない
- Goで書いたコンポーネント（`go/react`）との接続

## はまった点

- `setTimeout`などの名前はNode用の実装に差し替わる。`porf.mjs`で差し替えの表を空にして呼ぶ
- wasi-libcの`mmap`は`malloc`で代用されていて、2倍の場所を使う。`wasi.h`でwasmのメモリを直接増やす
- `"resize"`という文字列があると、Nodeの端末の処理（libuv）が取り込まれる
- `Porffor.c`のうち、関数の定義で始まるものだけがCの先頭に置かれる
- `-O0`ではコンパイルが100秒で終わらなかった。`-O1`は約50秒
