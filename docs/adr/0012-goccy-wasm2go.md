# 0012 変換にgoccy/wasm2goを使う

2026-12-29 / 採用。[0001](0001-quickjs-to-go.md)の変換ツールの選択と、[0006](0006-wasm2go-unsafe.md)を置き換える

## 背景

最初はncruces/wasm2goを使っていた。goccy/wasm2goは`GOOS=js`での動作が確かでなかったため見送っていたが、Static Hermesの実験で、ブラウザ用にもビルドでき、Chromiumで動くことを確かめた。

## 判断

goccy/wasm2go（72c98d6）に切り替える。アセンブリはブラウザ用では使えないので、`-pure`でGoのコードだけを出力する。

- `internal/quickjs/`は、`table.go`のほかはすべて生成物
- 公開された関数は`JSCall`のような名前のメソッドになる。`build.sh`がC側の名前（`JS_Call`）に直して公開する
- Cの関数ポインタとして登録するGoの関数は、先頭に`*Module`を取る

## 結果

QuickJSのソース、版、コンパイルの設定は同じ。

- 速さは全項目で同じか向上し、wasmは小さくなった（[性能](../performance.md)）
- React本体のテスト、アプリの一致、メモリの漏れの確認は、結果が変わらない
- 同じ入力からは同じ出力になるので、CIでコミット済みのものと比べられる

## 注意

- **ブラウザ用のビルドでは、QuickJSのメモリの範囲外アクセスを検出できない。** ncruces/wasm2goは、アクセスのたびに範囲を検査していた。goccy/wasm2goはガードページで守るが、これはUnixでだけ使える。`GOOS=js`では、QuickJSの不具合や`internal/js`の使い方の誤りが、panicにならずにGoのメモリを壊すことがある。影響はブラウザのwasmの中に限られる
- 生成物は約11MB、42ファイル。使っていないWASIの実装も含む（リンク時に除かれる）
- 生成コードには`go vet`が到達しないコードを指摘する箇所がある。CIでは`internal/quickjs`を除いて調べる
