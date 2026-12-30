// bundle は、JSXとReactを、esbuildでPorfforやブラウザに渡せるJSにまとめる。
// esbuildを使うので、ライブラリの依存を増やさないように、別のGoモジュールにしている。dev/ で実行する。
//
//	bundle app 入力.jsx 出力先         c.sh に渡せる形にする
//	bundle e2e                        e2e/dist に、テストのページと、素のReact用のJSを作る
//	bundle bench [reactのチェックアウト]   bench/dist に、ベンチマークを1つのJSにまとめる。渡すと、React本体のscripts/benchも入れる
//	bundle vendor reactのチェックアウト   React本体のテストが使うnpmパッケージをまとめて、標準出力に書く
//	bundle split 出力先 [テスト名の正規表現]  conformance/pack.mjs が作ったJSを、Porfforが1つずつCにできるファイルに分ける
package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/evanw/esbuild/pkg/api"
)

func main() {
	log.SetFlags(0)
	commands := map[string]struct {
		run      func(args []string) error
		min, max int
	}{"app": {app, 2, 2}, "e2e": {e2e, 0, 0}, "bench": {bench, 0, 1}, "vendor": {vendor, 1, 1}, "split": {split, 1, 2}}
	if len(os.Args) < 2 {
		log.Fatal("使い方は dev/convert/bundle/main.go にあります")
	}
	c, args := commands[os.Args[1]], os.Args[2:]
	if c.run == nil || len(args) < c.min || len(args) > c.max {
		log.Fatal("使い方は dev/convert/bundle/main.go にあります")
	}
	if err := c.run(args); err != nil {
		log.Fatal(err)
	}
}

// production は、Reactの本番用のコードを選ぶ。
var production = map[string]string{"process.env.NODE_ENV": `"production"`}

// build は、1つのJSにまとめて返す。
func build(o api.BuildOptions) ([]byte, error) {
	o.Bundle, o.Format, o.JSX, o.LogLevel = true, api.FormatIIFE, api.JSXAutomatic, api.LogLevelWarning
	r := api.Build(o)
	if len(r.Errors) > 0 {
		return nil, errors.New("esbuildが失敗しました")
	}
	return r.OutputFiles[0].Contents, nil
}

// withReact は、entryを、setup.shが取ってきたReactと一緒にまとめる。
func withReact(entry string, o api.BuildOptions) ([]byte, error) {
	entry, err := filepath.Abs(entry)
	if err != nil {
		return nil, err
	}
	// まとめたJSには、ここから見たファイルの場所が名前として残る
	if o.AbsWorkingDir, err = filepath.Abs("convert/tools/react"); err != nil {
		return nil, err
	}
	o.EntryPoints, o.NodePaths = []string{entry}, []string{filepath.Join(o.AbsWorkingDir, "node_modules")}
	return build(o)
}

// plain は、entryを素のReactと一緒に、ブラウザでそのまま動くJSにする。
func plain(entry, out string) error {
	code, err := withReact(entry, api.BuildOptions{Define: production, MinifyWhitespace: true, MinifyIdentifiers: true, MinifySyntax: true})
	if err != nil {
		return err
	}
	return os.WriteFile(out, code, 0o644)
}

// files は、dirに名前と中身の組を書く。
func files(dir string, contents map[string]string) error {
	for name, s := range contents {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(s), 0o644); err != nil {
			return err
		}
	}
	return nil
}

func empty(dir string) error {
	if err := os.RemoveAll(dir); err != nil {
		return err
	}
	return os.MkdirAll(dir, 0o755)
}

func e2e([]string) error {
	const dist = "e2e/dist"
	if err := empty(dist); err != nil {
		return err
	}
	pages := map[string]string{}
	page := func(name, scripts string) {
		pages[name+".html"] = `<!DOCTYPE html><meta charset="utf-8"><title>page</title><body><div id="root"></div>` + scripts
	}
	inGo := func(name, wasm string) {
		page(name, fmt.Sprintf(`<script src="wasm_exec.js"></script><script>
const go = new Go();
WebAssembly.instantiateStreaming(fetch("%s"), go.importObject).then((r) => go.run(r.instance));
</script>`, wasm))
	}
	// app は操作のテスト（compare_test.go）、leak は使い終えたものが残らないことのテスト（leak_test.go）
	for name, entry := range map[string]string{"app": "e2e/main.jsx", "leak": "e2e/leak.jsx"} {
		if err := plain(entry, filepath.Join(dist, name+".js")); err != nil {
			return err
		}
		page(name+"-plain", fmt.Sprintf(`<script src="%s.js"></script>`, name))
		inGo(name+"-go", name+".wasm")
		page(name+"-raw", fmt.Sprintf(`<script src="raw.js"></script><script>startRaw("%s-raw.wasm");</script>`, name)) // Goに変換する前のwasmを、直接動かす
	}
	// 同じTODOアプリの、JSXで書いたものとGoで書いたもの
	inGo("todo-jsx", "todo-jsx.wasm")
	inGo("todo-go", "todo-go.wasm")
	return files(dist, pages)
}

func bench(args []string) error {
	const dist = "bench/dist"
	if err := empty(dist); err != nil {
		return err
	}
	here, err := filepath.Abs("bench")
	if err != nil {
		return err
	}
	// どれを動かすかは、URLの # のあとで選ぶ
	code := "const host = document.getElementById(\"root\");\nconst apps = {\n"
	for _, name := range []string{"rows", "window"} {
		code += fmt.Sprintf("%q: () => require(%q).start(host),\n", name, filepath.Join(here, name+".jsx"))
	}
	if len(args) > 0 {
		react, err := filepath.Abs(args[0])
		if err != nil {
			return err
		}
		for _, name := range []string{"pe-functional-components", "pe-class-components", "pe-no-components", "hacker-news"} {
			dir, data := filepath.Join(react, "scripts/bench/benchmarks", name), ""
			if name == "hacker-news" {
				data = fmt.Sprintf(" require(%q);", filepath.Join(dir, "top-stories.js"))
			}
			code += fmt.Sprintf("%q: () => { require(%q).prepare(host);%s require(%q); },\n", name, filepath.Join(here, "official.js"), data, filepath.Join(dir, "benchmark.js"))
		}
	}
	entry := filepath.Join(dist, "main.js")
	if err := files(dist, map[string]string{"main.js": code + "};\napps[location.hash.slice(1)]();\n"}); err != nil {
		return err
	}
	return plain(entry, filepath.Join(dist, "plain.js"))
}
