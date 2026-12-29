// bench は、bench/build.mjs で作ったベンチマークをブラウザなしで測る。
//
//	go run ./cmd/bench [-n 回数] [-cpuprofile ファイル] [名前...]
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime/pprof"
	"slices"
	"strings"
	"time"

	"github.com/rin2yh/react-go/wasm2go-spa/go/react"
	"github.com/rin2yh/react-go/wasm2go-spa/go/rows"
	"github.com/rin2yh/react-go/wasm2go-spa/go/spa"
)

var (
	dir     = flag.String("dir", "../bench/dist", "ベンチマークの場所")
	n       = flag.Int("n", 15, "測る回数")
	profile = flag.String("cpuprofile", "", "CPUプロファイルの出力先")
)

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func open(name string) (*spa.App, *spa.Update, error) {
	if name == "rows-go" { // Goで書いたもの
		return spa.Render(react.C0(rows.App))
	}
	code, err := os.ReadFile(filepath.Join(*dir, name+".qjsbc"))
	if err != nil {
		return nil, nil, err
	}
	app, err := spa.New()
	if err != nil {
		return nil, nil, err
	}
	u, err := app.Load(code)
	return app, u, err
}

func main() {
	flag.Parse()
	names := flag.Args()
	if len(names) == 0 {
		names = []string{"rows", "rows-go", "pe-functional-components", "pe-class-components", "pe-no-components", "hacker-news"}
	}
	if *profile != "" {
		f, err := os.Create(*profile)
		check(err)
		check(pprof.StartCPUProfile(f))
		defer pprof.StopCPUProfile()
	}
	for _, name := range names {
		app, u, err := open(name)
		check(err)
		steps := []string{"mount", "update", "unmount"}
		if strings.HasPrefix(name, "rows") {
			steps = []string{"inc", "create", "update", "select", "clear", "mount", "clear"}
		}
		ids := map[string]int{}
		for _, o := range u.Ops {
			if o.Code == spa.Attr && o.Name == "id" {
				ids[o.Value] = o.ID
			}
		}
		took, ops := map[string][]time.Duration{}, map[string]int{}
		for i := range *n + 2 {
			for _, s := range steps {
				t := time.Now()
				u, err := app.Dispatch(spa.Event{Type: "click", Target: ids[s], Bubbles: true})
				check(err)
				if i >= 2 {
					took[s] = append(took[s], time.Since(t))
				}
				ops[s] = len(u.Ops)
			}
		}
		for i, s := range steps {
			if slices.Contains(steps[:i], s) {
				continue
			}
			slices.Sort(took[s])
			fmt.Printf("%-26s %-8s %9.2f ms  %6d ops\n", name, s, float64(took[s][len(took[s])/2])/1e6, ops[s])
		}
	}
}
