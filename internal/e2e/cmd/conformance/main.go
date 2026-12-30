// conformance は、React本体のテストを、変換したReactと本物のDOM（Chromium）の上で動かす。
//
//	node internal/conformance/pack.mjs <reactのチェックアウト> && internal/conformance/build.sh
//	bin/conformance [-go | -plain] [-run 正規表現] [-v] [-expect ファイル | -write ファイル]
package main

import (
	"cmp"
	_ "embed"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/mxschmitt/playwright-go"

	"github.com/rin2yh/go-react-wasm2go/internal/e2e/web"
)

var (
	match  = flag.String("run", "", "実行するテストファイル名の正規表現")
	detail = flag.Bool("v", false, "失敗の内容を表示する")
	jobs   = flag.Int("j", runtime.NumCPU(), "並列数")
	idle   = flag.Duration("idle", 3*time.Second, "この間、何も起きなければ、待っているテストを失敗にする")
	limit  = flag.Duration("limit", 5*time.Minute, "1つのテストの上限")
	plain  = flag.Bool("plain", false, "変換せずに、ブラウザのJSエンジンで動かす。ブラウザとjsdomの違いを見分けるため")
	expect = flag.String("expect", "", "一覧にあるテストが失敗したら、終了コードを1にする")
	inGo   = flag.Bool("go", false, "Goに変換したものを動かす。付けなければ、その前のwasm")
	write  = flag.String("write", "", "合格したテストの一覧を書き出す")
	dump   = flag.String("json", "", "全結果をJSONで書き出す")
)

//go:embed page.html
var page []byte

type result struct {
	ID     string `json:"id"`
	Status string `json:"status"` // pass、fail、skip
	Error  string `json:"error,omitempty"`
}

type file struct {
	env, name, wasm string   // wasm は、このテストが入っているwasm
	Error           string   `json:"error,omitempty"` // ファイル全体の失敗
	Results         []result `json:"results"`
	took            time.Duration
}

func (f *file) count(status string) (n int) {
	for _, r := range f.Results {
		if r.Status == status {
			n++
		}
	}
	return n
}

func main() {
	flag.Parse()
	root := web.Must(web.Internal())
	dist := filepath.Join(root, "conformance", "dist")
	files := load(dist)
	// テストがタイマーを差し替えても、Goのランタイムは本物を使う
	js := slices.Concat([]byte("{ const setTimeout = window.setTimeout.bind(window), clearTimeout = window.clearTimeout.bind(window);\n"), web.Must(web.WasmExec()), []byte("}"))
	static := http.FileServer(http.Dir(root))
	port := web.Must(web.Serve(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			w.Header().Set("Content-Type", "text/html")
			w.Write(page)
		case "/conformance/dist/wasm_exec.js":
			w.Header().Set("Content-Type", "text/javascript")
			w.Write(js)
		default:
			static.ServeHTTP(w, r)
		}
	})))
	home := fmt.Sprintf("http://localhost:%d/", port)

	begun := time.Now()
	queue := make(chan *file)
	done := make([]chan struct{}, len(files))
	for i := range done {
		done[i] = make(chan struct{})
	}
	index := map[*file]int{}
	for i, f := range files {
		index[f] = i
	}
	for range min(*jobs, len(files)) {
		go func() {
			var args []string
			if !*inGo && !*plain {
				args = append(args, "--js-flags=--stack-size=7000")
			}
			browser := web.Must(web.Launch(args...))
			for f := range queue {
				f.run(browser, home)
				close(done[index[f]])
			}
		}()
	}
	go func() {
		for _, f := range files {
			queue <- f
		}
	}()

	passed, total, out := map[string]bool{}, map[string]int{}, map[string]*file{}
	for i, f := range files {
		<-done[i]
		out[f.name] = f
		for _, r := range f.Results {
			total[r.Status]++
			if r.Status == "pass" {
				passed[f.line(r)] = true
			}
		}
		mark := "ok  "
		if f.Error != "" || f.count("fail") > 0 {
			mark = "FAIL"
		}
		fmt.Printf("%s %-62s pass %4d  fail %4d  skip %3d  %6.1fs\n", mark, f.name, f.count("pass"), f.count("fail"), f.count("skip"), f.took.Seconds())
		if f.Error != "" {
			message := f.Error
			if !*detail {
				message, _, _ = strings.Cut(message, "\n")
			}
			fmt.Println("     ", message)
		}
		if *detail {
			for _, r := range f.Results {
				if r.Status == "fail" {
					fmt.Println("  -", r.ID, "\n      "+strings.ReplaceAll(r.Error, "\n", "\n      "))
				}
			}
		}
	}
	fmt.Printf("\npass %d  fail %d  skip %d  (%d ファイル, %.0f秒)\n", total["pass"], total["fail"], total["skip"], len(files), time.Since(begun).Seconds())
	if *dump != "" {
		web.Do(os.WriteFile(*dump, web.Must(json.Marshal(out)), 0o644))
	}
	if *write != "" {
		lines := make([]string, 0, len(passed))
		for l := range passed {
			lines = append(lines, l)
		}
		slices.Sort(lines)
		web.Do(os.WriteFile(*write, []byte(strings.Join(lines, "\n")+"\n"), 0o644))
	}
	if *expect != "" && behind(passed, out) {
		os.Exit(1)
	}
}

// line は、一覧に書く1行。
func (f *file) line(r result) string {
	return f.name + " › " + strings.ReplaceAll(r.ID, "\n", `\n`)
}

// load は、動かすテストファイルを選ぶ。
func load(dist string) (files []*file) {
	where := map[string]string{} // テストがどのwasmに入っているか。まだ作っていない組のテストは動かさない
	form := "raw"
	if *inGo {
		form = "go"
	}
	for _, wasm := range web.Must(filepath.Glob(filepath.Join(dist, "porffor", "*."+form+".wasm"))) {
		group, _, _ := strings.Cut(filepath.Base(wasm), ".")
		for name := range strings.FieldsSeq(string(web.Must(os.ReadFile(filepath.Join(dist, "porffor", group+".txt"))))) {
			where[name] = "/conformance/dist/porffor/" + filepath.Base(wasm)
		}
	}
	want := regexp.MustCompile(*match)
	for l := range strings.Lines(string(web.Must(os.ReadFile(filepath.Join(dist, "tests.txt"))))) {
		env, name, _ := strings.Cut(strings.TrimSpace(l), " ")
		if !want.MatchString(name) || *plain && env == "node" || !*plain && where[name] == "" { // Nodeの環境のテストにDOMは関係ない
			continue
		}
		files = append(files, &file{env: env, name: name, wasm: where[name], Results: []result{}})
	}
	return files
}

// behind は、一覧にあるのに合格しなかったテストを表示する。
func behind(passed map[string]bool, out map[string]*file) bool {
	want, bad := regexp.MustCompile(*match), 0
	for l := range strings.Lines(string(web.Must(os.ReadFile(*expect)))) {
		l = strings.TrimSuffix(l, "\n")
		name, _, _ := strings.Cut(l, " › ")
		if passed[l] || !want.MatchString(name) {
			continue
		}
		why := ""
		if f := out[name]; f != nil {
			for _, r := range f.Results {
				if f.line(r) == l {
					why = r.Error
				}
			}
		}
		lines := strings.Split(cmp.Or(why, "結果がない"), "\n")
		fmt.Println("以前は合格:", l, "\n      "+strings.Join(lines[:min(len(lines), 12)], "\n      "))
		bad++
	}
	if bad > 0 {
		fmt.Println(bad, "件")
	}
	return bad > 0
}

// run は、ファイルの中のテストを動かす。途中で止まるテストは、飛ばしてやり直す。
func (f *file) run(browser playwright.Browser, home string) {
	begun := time.Now()
	for skip := []string{}; ; {
		hung := f.attempt(browser, home, skip)
		if hung == "" || len(skip) > 5 {
			break
		}
		skip = append(skip, hung)
	}
	f.took = time.Since(begun)
}

// attempt は、結果をfに入れ、時間切れになったテストを返す。
func (f *file) attempt(browser playwright.Browser, home string, skip []string) (running string) {
	f.Results, f.Error = []result{}, ""
	ctx := web.Must(browser.NewContext())
	var mu sync.Mutex
	var held []playwright.Route
	defer func() {
		if r := recover(); r != nil {
			f.Error, _, _ = strings.Cut(fmt.Sprint(r), "\n")
		}
		mu.Lock()
		routes := held
		mu.Unlock()
		for _, r := range routes {
			r.Abort()
		}
		ctx.Close()
	}()
	p := web.Must(ctx.NewPage())
	p.SetDefaultTimeout(float64(limit.Milliseconds()))
	var crash web.Log
	p.OnConsole(func(m playwright.ConsoleMessage) {
		for _, s := range []string{"panic:", "fatal error:", "exit code"} {
			if strings.HasPrefix(m.Text(), s) {
				crash.Add(m.Text())
			}
		}
	})
	// jsdomと同じく、外部のサイトと、テストが作ったdocumentのCSSや画像は読み込まない。失敗にするとerrorイベントが起きるので、返事をしないでおく
	web.Do(ctx.Route(func(url string) bool { return !strings.Contains(url, "/conformance/dist/") }, func(r playwright.Route) {
		if r.Request().Frame().ParentFrame() == nil && strings.HasPrefix(r.Request().URL(), home) {
			r.Continue()
			return
		}
		mu.Lock()
		defer mu.Unlock()
		held = append(held, r)
	}))
	web.Must(p.Goto(home))
	if len(skip) > 0 {
		web.Must(p.Evaluate("(s) => { skipTests = s; }", skip))
	}
	if *plain {
		web.Must(p.Evaluate("(n) => plain(n)", f.name))
	} else {
		web.Must(p.AddScriptTag(playwright.PageAddScriptTagOptions{URL: playwright.String("/conformance/dist/porffor/host.js")}))
		web.Must(p.Evaluate("(a) => void start(...a)", []string{f.env, f.name, f.wasm}))
	}
	begun, since, seen, polls := time.Now(), time.Time{}, -1.0, 0
	for {
		p.WaitForTimeout(50)
		if lines := crash.Lines(); len(lines) > 0 {
			f.Error = lines[0]
			return running
		}
		var got struct {
			Events []struct {
				Kind string
				Data result
			}
			Last float64
		}
		web.Do(json.Unmarshal([]byte(web.Must(p.Evaluate("JSON.stringify(take())")).(string)), &got))
		for _, e := range got.Events {
			begun = time.Now()
			switch e.Kind {
			case "start":
				running = e.Data.ID
			case "result":
				f.Results, running = append(f.Results, e.Data), ""
			case "done":
				f.Error = e.Data.Error
				return ""
			}
		}
		// 変換したJSが動いた時刻が変わらないまま、手すきのページから何度も返事があったときだけ、止まったとみなす。
		// 1回の返事では、長い処理の後始末に時間がかかっただけのことがある。
		if got.Last != seen {
			seen, since, polls = got.Last, time.Now(), 0
		}
		polls++
		if polls > 10 && time.Since(since) > *idle {
			web.Must(p.Evaluate("globalThis.stall?.()"))
			seen = -1
		}
		if time.Since(begun) > *limit {
			f.Error = "途中で止まった"
			return running
		}
	}
}
