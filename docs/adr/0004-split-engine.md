# 0004 エンジンとアプリを分ける

2026-12-29 / 採用

## 背景

当初はReactのバイトコードをCに埋め込み、エンジンと一緒に変換していた。アプリを1行変えるだけで、約7MBのGoコードを作り直す必要があった。

## 判断

- `internal/quickjs`: 汎用のQuickJS。QuickJSの版や、`internal/js`で使う関数を変えたときだけ作り直す（`./build.sh engine`）
- `go/spa/app.qjsbc`: アプリのバイトコード。`go:embed`で取り込む（`./build.sh`）

## 結果

- アプリの変更に、zigとwasm2goが要らなくなった
- デモ、Reactのテスト、ベンチマークが同じエンジンで動く
