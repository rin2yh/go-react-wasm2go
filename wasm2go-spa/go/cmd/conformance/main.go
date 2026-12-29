// conformance は、React本体のテストをGo化したQuickJSの中で実行する。
//
//	go run ./cmd/conformance [-run 正規表現] [-v] [-expect ファイル | -write ファイル]
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/rin2yh/react-go/wasm2go-spa/go/spa"
)

type result struct {
	ID     string `json:"id"`
	Status string `json:"status"`
	Error  string `json:"error,omitempty"`
}

type file struct {
	env, name string
	results   []result
	err       string // ファイル全体の失敗
	took      time.Duration
}

var (
	dir     = flag.String("dir", "../conformance/dist", "pack.mjs の出力先")
	run     = flag.String("run", "", "実行するテストファイル名の正規表現")
	verbose = flag.Bool("v", false, "失敗の内容を表示する")
	jobs    = flag.Int("j", runtime.NumCPU(), "並列数")
	limit   = flag.Duration("limit", 120*time.Second, "1回のJS実行の上限")
	write   = flag.String("write", "", "Passしたテストの一覧を書き出す")
	expect  = flag.String("expect", "", "一覧にあるテストが失敗したら、終了コードを1にする")
	out     = flag.String("json", "", "全結果をJSONで書き出す")
)

func read(name string) []byte {
	b, err := os.ReadFile(filepath.Join(*dir, name+".qjsbc"))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	return b
}

// attempt は1ファイルを実行する。JSが上限を超えたときは、実行中だったテストのIDを返す。
func (f *file) attempt(base []byte, env []byte, skip []string) (hung string) {
	f.results, f.err = nil, ""
	defer func() {
		if r := recover(); r != nil {
			f.err = fmt.Sprintf("Goのpanic: %v", r)
		}
	}()
	app, err := spa.New()
	if err != nil {
		f.err = err.Error()
		return ""
	}
	running, done := "", false
	step := func(do func() (*spa.Update, error)) (*spa.Update, bool) {
		app.Limit(*limit)
		u, err := do()
		if err != nil {
			if strings.Contains(err.Error(), "interrupted") && running != "" {
				hung = running
			}
			f.err = err.Error()
			return nil, false
		}
		for _, o := range u.Ops {
			if o.Code != spa.Log {
				continue
			}
			var r result
			switch o.Name {
			case "start":
				json.Unmarshal([]byte(o.Value), &r)
				running = r.ID
			case "result":
				json.Unmarshal([]byte(o.Value), &r)
				f.results, running = append(f.results, r), ""
			case "done":
				json.Unmarshal([]byte(o.Value), &r)
				f.err, done = r.Error, true
			}
		}
		return u, true
	}
	for _, code := range [][]byte{env, base} {
		if _, ok := step(func() (*spa.Update, error) { return app.Load(code) }); !ok {
			return hung
		}
	}
	if len(skip) > 0 {
		if err := app.Set("__skip", skip); err != nil {
			f.err = err.Error()
			return ""
		}
	}
	u, ok := step(func() (*spa.Update, error) { return app.Load(read("tests/" + f.name)) })
	for ok && !done {
		if u.Next >= 0 {
			time.Sleep(time.Duration(u.Next * float64(time.Millisecond)))
			u, ok = step(app.Tick)
			continue
		}
		u, ok = step(func() (*spa.Update, error) { return app.Dispatch(spa.Event{Type: "__stalled"}) })
		if ok && !u.Prevented && !done {
			f.err = "途中で止まった"
			return ""
		}
	}
	return hung
}

func main() {
	flag.Parse()
	base := read("base")
	envs := map[string][]byte{"jsdom": read("env-jsdom"), "node": read("env-node")}
	list, err := os.ReadFile(filepath.Join(*dir, "tests.txt"))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	re := regexp.MustCompile(*run)
	var files []*file
	for l := range strings.Lines(string(list)) {
		env, name, _ := strings.Cut(strings.TrimSpace(l), " ")
		if re.MatchString(name) {
			files = append(files, &file{env: env, name: name})
		}
	}
	start := time.Now()
	queue := make(chan *file)
	var wg sync.WaitGroup
	for range *jobs {
		wg.Go(func() {
			for f := range queue {
				t := time.Now()
				var skip []string
				for {
					hung := f.attempt(base, envs[f.env], skip)
					if hung == "" || slices.Contains(skip, hung) {
						break
					}
					skip = append(skip, hung)
				}
				f.took = time.Since(t)
			}
		})
	}
	for _, f := range files {
		queue <- f
	}
	close(queue)
	wg.Wait()

	passed := map[string]bool{}
	total := map[string]int{}
	for _, f := range files {
		n := map[string]int{}
		for _, r := range f.results {
			n[r.Status]++
			total[r.Status]++
			if r.Status == "pass" {
				passed[f.name+" › "+r.ID] = true
			}
		}
		mark := "ok  "
		if f.err != "" || n["fail"] > 0 {
			mark = "FAIL"
		}
		fmt.Printf("%s %-62s pass %4d  fail %4d  skip %3d  %6.1fs\n", mark, f.name, n["pass"], n["fail"], n["skip"], f.took.Seconds())
		if f.err != "" {
			fmt.Printf("     %s\n", first(f.err, *verbose))
		}
		if *verbose {
			for _, r := range f.results {
				if r.Status == "fail" {
					fmt.Printf("  - %s\n      %s\n", r.ID, strings.ReplaceAll(r.Error, "\n", "\n      "))
				}
			}
		}
	}
	fmt.Printf("\npass %d  fail %d  skip %d  (%d ファイル, %.0f秒)\n", total["pass"], total["fail"], total["skip"], len(files), time.Since(start).Seconds())

	if *out != "" {
		all := map[string]any{}
		for _, f := range files {
			all[f.name] = map[string]any{"error": f.err, "results": f.results}
		}
		b, _ := json.Marshal(all)
		os.WriteFile(*out, b, 0o644)
	}
	if *write != "" {
		w, err := os.Create(*write)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		names := make([]string, 0, len(passed))
		for k := range passed {
			names = append(names, strings.ReplaceAll(k, "\n", "\\n"))
		}
		slices.Sort(names)
		fmt.Fprintln(w, strings.Join(names, "\n"))
		w.Close()
	}
	if *expect != "" {
		r, err := os.Open(*expect)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		bad := 0
		for s := bufio.NewScanner(r); s.Scan(); {
			name, _, _ := strings.Cut(s.Text(), " › ")
			if re.MatchString(name) && !passed[strings.ReplaceAll(s.Text(), "\\n", "\n")] {
				fmt.Println("以前はPass:", s.Text())
				bad++
			}
		}
		if bad > 0 {
			os.Exit(1)
		}
	}
}

func first(s string, all bool) string {
	if !all {
		s, _, _ = strings.Cut(s, "\n")
	}
	return s
}
