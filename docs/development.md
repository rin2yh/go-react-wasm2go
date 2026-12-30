# このリポジトリを変更する

React（JS）を、次の順でGoのコードに変換している。変換器はすべて既存のもの。仕組みは[porffor.md](porffor.md)、ここまでの判断は[ADR](adr/README.md)にある。

    React（JS）→ Porffor → C → zig cc → wasm → goccy/wasm2go → Go → ブラウザ用のwasm

## 変換する

Go 1.27とNode.jsが要る。アプリをJSXで書き、Reactと一緒にGoへ変換することもできる。

    dev/convert/setup.sh                      # 変換の道具をそろえる（初回のみ）
    dev/convert/build.sh engine               # internal/engine を作り直す。dev/convert/ を変えたとき。約1分
    dev/convert/build.sh enginedev            # internal/enginedev（Reactの開発版）を作り直す。engineと一緒に作り直す
    dev/convert/build.sh 入力.jsx 出力.wasm    # JSXで書いたアプリを作る。約1分

`goreact dev`は、ビルドタグ`goreact_dev`を付けて開発版を使う。どちらを使うかは`internal/guest`で決まる。開発版でテストするには、`go test`に`-tags goreact_dev`を付ける。

## 依存を更新する

公開から7日たった版だけを使う。npm、Goのモジュール、GitHub Actionsは、Dependabotが7日待ってから提案する。`setup.sh`と`gomu.sh`、`dev/convert/porffor/zig.go`に版を書いた道具は、手で更新するときに公開日を確かめる。

GitHub Actionsは、`.github/workflows/actions.lock`でコミットに固定している。`uses:`にはタグを書き、足したり変えたりしたら、[gh actions-lock](https://github.com/github/gh-actions-lock)でロックも更新する。Dependabotの提案では、ロックも一緒に更新される。ずれていれば、CIの`verify-lockfile`が失敗する。

    gh extension install github/gh-actions-lock    # 初回のみ
    gh actions-lock

## リリースする

[tagpr](https://github.com/Songmu/tagpr)が、`main`への変更をまとめたリリース用のプルリクエストを作り、`main`が進むたびに更新する。マージすると、タグ（`v0.1.0`など）とGitHubのリリースができ、`go get`の`@latest`がその版になる。

版は、何もしなければ最後の数字が上がる。真ん中の数字を上げるときは、リリース用のプルリクエストに`tagpr:minor`のラベルを付ける（初回はラベルを作る）。変更の一覧は`CHANGELOG.md`に入る。設定は`.tagpr`と`.github/release.yml`にある。

動かすには、リポジトリのSettings > Actions > Generalで「Allow GitHub Actions to create and approve pull requests」を有効にする。

## テスト

本物のブラウザ（Chromium）の中で動かす。

    go -C dev/e2e run github.com/mxschmitt/playwright-go/cmd/playwright install --with-deps chromium
    go -C dev/e2e build -o ../bin/ ./cmd/...
    GOOS=js GOARCH=wasm go test -exec "$PWD/dev/bin/gotest" ./react ./tag ./browser   # Goのコンポーネント
    go -C dev/e2e test -v -run Start .                                 # READMEの手順を、外のプロジェクトとして試す
    go test ./cmd/goreact                                              # goreact fmt
    go test ./examples/fullstack/...                                   # サーバーとつなぐ例の、APIと入力チェック
    go -C dev/e2e test -v -run Fullstack .                             # サーバーとつなぐ例を、ブラウザで操作する
    dev/e2e/test.sh                                                    # 素のReactと同じ操作をして比べ、メモリの漏れも調べる

環境変数`CHROMIUM`に実行ファイルを指定すると、手元のChromiumを使う。

[gomu](https://github.com/sivchari/gomu)で、`react`と`browser`のコードをわざと壊し、テストが気づくかを調べられる。1か所ごとにブラウザを動かすので、数秒ずつかかる。プルリクエストでは、変えた行だけをCIで調べ、結果をコメントとジョブの概要に出す。

    dev/e2e/gomu.sh --changed-lines                    # mainから変えた行だけ
    dev/e2e/gomu.sh --incremental=false --shard 1/4    # 全体を4つに分けた1つ目
    dev/bin/gomu survivors                             # テストが気づかなかったものの一覧

`Test_host_sweep`の「増え続けない」は1回に15秒かかるので、gomuでは動かさない。

## リンター

[go-rinlint](https://github.com/rin2yh/go-rinlint)を、golangci-lintに組み込んで動かす。初回は、組み込んだgolangci-lintを`dev/bin/`に作るので1〜2分かかる。

    dev/lint.sh

JSは、[oxlint](https://oxc.rs)と`dev/oxlint/`のルールで調べる。同じ`dev/lint.sh`から動く（[ADR](adr/20261230162041-oxlint.md)）。

使うリンターは`dev/.custom-gcl.yml`と`.golangci.yml`の両方に書く。関数名の先頭に使える動詞は、`.golangci.yml`の`verbs`に足す。JSでも同じ一覧を使う。GoとJSのコードにコメントは書かず、判断は[ADR](adr/README.md)に、使い方は[APIの約束](api.md)に書く（[go-rinlint](adr/20261230144602-go-rinlint.md)）。JSのルールを止めるときは、理由を添える。

    // oxlint-disable-next-line ルール名 -- 理由

## ほかのテスト

React本体のテストは[互換性](conformance.md)、ベンチマークは[性能](performance.md)にある。

## 中身

使う人向け:

- `react`: コンポーネントをGoで書く
- `tag`: HTMLのタグごとの関数。`react.CreateElement`を呼ぶだけの層
- `browser`: ブラウザに表示する
- `cmd/goreact`: アプリをビルドし、確認用のサーバーを動かす
- `examples/todo`: Goで書いたTODOアプリ
- `examples/fullstack`: サーバーと画面をGoで書いた伝言板

内部のGoのコード（`internal/`）:

- `internal/engine`: 変換したReact（生成物）
- `internal/enginedev`: 変換したReactの開発版（生成物）
- `internal/guest`: 2つのうち、使うほうを選ぶ
- `internal/page`: `react`と`browser`のテストで使う、画面を操作する補助

このリポジトリを変更する人向け（`dev/`）:

- `dev/convert`: 変換に使うものすべて。道具をそろえる`setup.sh`、変換する`build.sh`、JSの側の橋渡しなど
- `dev/e2e`: ブラウザを動かすテストと道具。Playwrightを使うので、ライブラリの依存を増やさないように、別のGoモジュールにしている
  - `build.mjs`: ページと、素のReact用のJSを作る。Go版のwasmは`test.sh`が作る。`-raw`の付くページは、Goに変換する前のwasmを直接動かす
  - `App.jsx`: 操作のテスト（`compare_test.go`）で、素のReactとGo版の両方で動かすアプリ。`bridge.jsx`は、ブラウザとの値の受け渡しを確かめる（`compare.go`の`operateBridge`）
  - `leak.jsx`: 使い終えたものが残らないことのテスト（`leak_test.go`）。リスナーをわざと外さずに要素を消す。画面にある要素の情報が残ることと、画面に出していない画像のリスナーが動くことも確かめる
  - `todo.jsx`: `examples/todo`と同じアプリを、JSXで書いたもの
- `dev/conformance`: React本体のテスト
- `dev/bench`: ベンチマーク
- `dev/oxlint`: JSのリンターのルール
