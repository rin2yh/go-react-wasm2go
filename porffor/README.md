# PorfforでReactをGoにする実験

React 19.3.1（react-domを含む）を、JSエンジンに解釈させずにGoの関数にし、ブラウザの本物のDOMにつなぐ。使う変換器はすべて既存のもの。

    JS -> Porffor -> C -> zig cc -> wasm -> goccy/wasm2go -> Go -> (GOOS=js) wasm

    (cd ../wasm2go-spa && ./setup.sh)
    ./setup.sh
    ./build.sh button.jsx o/button.wasm && python3 test.py o/button.wasm   # playwrightが必要
    ./build.sh rows.jsx o/rows.wasm && python3 bench.py o/rows.wasm

生成されるGoは約36MBあるため、リポジトリには入れない。

## 仕組み

- `host.js`: 変換するJSに入れる橋渡し。ブラウザのオブジェクトを`Proxy`で見せ、読み書きと呼び出しを1つの関数`host_op`に頼む。`Porffor.c`でCを直接書く
- `go/browser`: その相手。`host_op`を`syscall/js`で実行する
- `entry.c`: 外から何度も入るための入口
- `c.sh`: 生成されたCを3か所だけ書き換える（GC、`main`、メモリの上限）

**GCは、JSが何も動いていないときにだけ動かす。** PorfforのGCはCのスタックを見て生きている値を探すが、wasmでは途中の値が局所変数にあり、見えないため。

## 結果（2026-12-29、4コア、Go 1.27.5、headless Chromium）

ボタンの表示とクリックでの更新が動く。1000行のリストは、クリックからDOM反映までの中央値（ミリ秒）。同じ機械で続けて1回ずつ測った。

| | QuickJS版 | Porffor版 |
|---|---:|---:|
| カウンター +1 | 3.1 | 3.3 |
| 追加 | 865 | 769 |
| 更新 | 76 | 55 |
| 1行を選択 | 41 | 19 |
| 全行を削除 | 64 | 60 |
| 作り直して表示 | 482 | 623 |
| wasm（gzip） | 3.1MB | 7.3MB |

「作り直して表示」が遅いのは、橋渡しがまだ素朴なためと見ている（未計測）。QuickJS版のように、メソッドを覚えて使い回していない。

## まだのもの

- React本体のテスト
- ブラウザのオブジェクトの番号と、渡した関数を手放していない。使うほどメモリが増える
- `getOwnPropertyDescriptor`、`Symbol`のプロパティ、`_reactRetry`などの共有。入力欄の値の追跡は動かない見込み
- Goで書いたコンポーネント（`go/react`）との接続

## はまった点

- 入力はモジュールとして渡す（`--module`）。スクリプトだと、`setTimeout`などの名前がNode用の実装に差し替わる
- `"resize"`という文字列があると、Nodeの端末の処理（libuv）が取り込まれる
- `Porffor.c`のうち、関数の定義で始まるものだけがCの先頭に置かれる
- `-O0`ではコンパイルが100秒で終わらなかった。`-O1`は約50秒
