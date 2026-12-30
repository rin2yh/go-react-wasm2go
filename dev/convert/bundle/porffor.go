package main

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"

	"github.com/evanw/esbuild/pkg/api"
)

// globals は、Porfforに渡すJSの名前の置き換え。
// Porfforはこれらの名前を自分の組み込みに直接つなぐ。テストが差し替えられるように、必ずグローバル変数を見に行かせる。
var globals = func() map[string]string {
	m := map[string]string{"globalThis": "__g", "Math.random": "__g.Math.random", "Date.now": "__g.Date.now", "AggregateError": "__g.AggregateError"}
	for name := range strings.FieldsSeq(`console performance setTimeout clearTimeout setInterval clearInterval setImmediate clearImmediate process Buffer fetch URL URLSearchParams
		TextEncoder TextDecoder AbortController AbortSignal Event EventTarget CustomEvent MessageChannel MessagePort MessageEvent FormData File Blob Headers Request Response
		ReadableStream WritableStream TransformStream navigator crypto structuredClone reportError DOMException WebSocket Worker atob btoa localStorage sessionStorage scheduler`) {
		m[name] = "__g." + name
	}
	return m
}()

var resize = regexp.MustCompile(`(["\s])resize(["\s])`)

// clean は、"resize" という文字列をなくす。あると、PorfforはNodeの端末の処理を取り込む。
func clean(code string) string { return resize.ReplaceAllString(code, `${1}resi\u007ae${2}`) }

const bridge = "bridge.cjs"

func app(args []string) error {
	define := maps.Clone(globals)
	maps.Copy(define, production)
	code, err := withReact(args[0], api.BuildOptions{Define: define, Charset: api.CharsetUTF8})
	if err != nil {
		return err
	}
	b, err := os.ReadFile("convert/" + bridge)
	if err != nil {
		return err
	}
	if err := empty(args[1]); err != nil {
		return err
	}
	return files(args[1], map[string]string{
		bridge:     string(b),
		"app.cjs":  "__g.__start = () => {\n" + clean(string(code)) + "};\n", // 準備が済んでから、browser.goが呼ぶ
		"main.mjs": "import \"./bridge.cjs\";\nimport \"./app.cjs\";\n",
	})
}

var (
	module   = regexp.MustCompile(`(?m)^__define\("((?:packages|scripts)/.*?)"`)
	runTests = regexp.MustCompile(`__runTests\(("[^"]*")\);\s*$`)
	unsafe   = regexp.MustCompile(`[^\w.-]+`)
)

// split は、環境変数GROUPが1/4なら、テストを大きさがそろうように4つに分けた1つ目だけを使う。
// DISTはconformance/pack.mjsの出力先、MODULESは一部のモジュールだけで試すときの正規表現。
func split(args []string) error {
	out, dist := args[0], cmp.Or(os.Getenv("DIST"), "conformance/dist")
	pick, err := regexp.Compile(strings.Join(args[1:], ""))
	if err != nil {
		return err
	}
	only, err := regexp.Compile(os.Getenv("MODULES"))
	if err != nil {
		return err
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	var names []string
	var wg sync.WaitGroup
	var mu sync.Mutex
	var failed error
	add := func(name, code string) {
		file := unsafe.ReplaceAllString(name, "_") + ".cjs"
		names = append(names, file)
		wg.Go(func() {
			if err := convert(filepath.Join(out, file), code); err != nil {
				mu.Lock()
				defer mu.Unlock()
				failed = errors.Join(failed, err)
			}
		})
	}

	data, err := os.ReadFile(filepath.Join(dist, "base.js"))
	if err != nil {
		return err
	}
	base := string(data)
	at := module.FindAllStringSubmatchIndex(base, -1)
	if len(at) == 0 {
		return errors.New("base.jsにReactのモジュールがありません")
	}
	add("0harness", base[:at[0][0]])
	for i, m := range at {
		end := len(base)
		if i+1 < len(at) {
			end = at[i+1][0]
		}
		if id := base[m[2]:m[3]]; only.MatchString(id) {
			add(id, base[m[0]:end])
		}
	}
	tests, err := choose(dist, pick)
	if err != nil {
		return err
	}
	for _, name := range tests {
		code, err := os.ReadFile(filepath.Join(dist, "tests", name+".js"))
		if err != nil {
			return err
		}
		add("test_"+name, runTests.ReplaceAllString(string(code), fmt.Sprintf("(__g.__tests ??= new Map()).set(%q, ${1});", name)))
	}
	wg.Wait()
	if failed != nil {
		return failed
	}

	b, err := os.ReadFile("convert/" + bridge)
	if err != nil {
		return err
	}
	all := slices.Concat([]string{bridge}, names, []string{"last.cjs"})
	var imports strings.Builder
	for _, f := range all {
		fmt.Fprintf(&imports, "import \"./%s\";\n", f)
	}
	if err := files(out, map[string]string{
		bridge:     string(b),
		"last.cjs": "__g.__start = () => __g.__runTests(__g.__tests.get(__g.__page(\"testName\")));\n",
		"main.mjs": imports.String(),
	}); err != nil {
		return err
	}
	// 前に作って、もう使わないもの
	old, err := os.ReadDir(out)
	if err != nil {
		return err
	}
	for _, f := range old {
		if f.Name() != "main.mjs" && !slices.Contains(all, f.Name()) {
			if err := os.Remove(filepath.Join(out, f.Name())); err != nil {
				return err
			}
		}
	}
	fmt.Println(len(names), "ファイル")
	return os.WriteFile(out+".txt", []byte(strings.Join(tests, "\n")+"\n"), 0o644)
}

// convert は、名前を置き換えて書く。変わらないファイルには触れない。
func convert(path, code string) error {
	r := api.Transform(code, api.TransformOptions{Define: globals, Loader: api.LoaderJS, Charset: api.CharsetUTF8, LogLevel: api.LogLevelError})
	if len(r.Errors) > 0 {
		return fmt.Errorf("%s: esbuildが失敗しました", path)
	}
	code = clean(string(r.Code))
	if old, err := os.ReadFile(path); err == nil && string(old) == code {
		return nil
	}
	return os.WriteFile(path, []byte(code), 0o644)
}

// choose は、動かすテストの名前を返す。
func choose(dist string, pick *regexp.Regexp) ([]string, error) {
	list, err := os.ReadFile(filepath.Join(dist, "tests.txt"))
	if err != nil {
		return nil, err
	}
	var tests []string
	size := map[string]int64{}
	for l := range strings.Lines(string(list)) {
		_, name, _ := strings.Cut(strings.TrimSpace(l), " ")
		if !pick.MatchString(name) {
			continue
		}
		f, err := os.Stat(filepath.Join(dist, "tests", name+".js"))
		if err != nil {
			return nil, err
		}
		tests, size[name] = append(tests, name), f.Size()
	}
	group := os.Getenv("GROUP")
	if group == "" {
		return tests, nil
	}
	var i, n int
	if _, err := fmt.Sscanf(group, "%d/%d", &i, &n); err != nil || i < 1 || i > n {
		return nil, fmt.Errorf("GROUP=%s は 1/4 のように書いてください", group)
	}
	groups, total := make([][]string, n), make([]int64, n)
	slices.SortStableFunc(tests, func(a, b string) int { return cmp.Compare(size[b], size[a]) })
	for _, t := range tests { // 大きいものから、いちばん小さい組に入れる
		g := slices.Index(total, slices.Min(total))
		groups[g], total[g] = append(groups[g], t), total[g]+size[t]
	}
	return groups[i-1], nil
}
