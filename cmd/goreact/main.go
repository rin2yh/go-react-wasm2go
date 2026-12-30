// goreact は、Goで書いたアプリをブラウザ用にビルドし、開けるようにする。
//
//	go run github.com/rin2yh/go-react-wasm2go/cmd/goreact dev [-addr localhost:8080] [パッケージ]
//	go run github.com/rin2yh/go-react-wasm2go/cmd/goreact build [-o dist] [パッケージ]
//
// devは確認用のサーバーを動かす。ページを読み直すたびにビルドし、失敗すればその内容をページに出す。
// buildは、そのまま配れるファイルを -o に作る。
//
// パッケージの中に public というディレクトリがあれば、画像やCSSも一緒に配る。public/index.html を置くと、
// 用意してあるページの代わりに使う。その中では、描画先の要素のあとで app.js を読み込む。
package main

import (
	"bytes"
	_ "embed"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
)

var (
	//go:embed index.html
	page []byte
	//go:embed app.js
	loader []byte
)

func main() {
	log.SetFlags(0)
	if len(os.Args) < 2 || os.Args[1] != "dev" && os.Args[1] != "build" {
		log.Fatal("使い方:\n  goreact dev [-addr localhost:8080] [パッケージ]\n  goreact build [-o dist] [パッケージ]")
	}
	flags := flag.NewFlagSet(os.Args[1], flag.ExitOnError)
	run := dev(flags)
	if os.Args[1] == "build" {
		run = build(flags)
	}
	flags.Parse(os.Args[2:])
	pkg := "."
	if flags.NArg() > 0 {
		pkg = flags.Arg(0)
	}
	if err := run(pkg); err != nil {
		log.Fatal(err)
	}
}

func dev(flags *flag.FlagSet) func(string) error {
	addr := flags.String("addr", "localhost:8080", "待ち受けるアドレス")
	return func(pkg string) error {
		public, js, err := prepare(pkg)
		if err != nil {
			return err
		}
		var mu sync.Mutex
		files := http.FileServer(http.Dir(public))
		log.Printf("http://%s を開いてください", *addr)
		return http.ListenAndServe(*addr, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "no-store")
			switch r.URL.Path {
			case "/app.js":
				w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
				w.Write(js)
				return
			case "/app.wasm":
				mu.Lock()
				defer mu.Unlock()
				tmp, err := os.MkdirTemp("", "goreact")
				defer os.RemoveAll(tmp)
				out := filepath.Join(tmp, "app.wasm")
				if err == nil {
					err = compile(pkg, out)
				}
				if err != nil {
					log.Print(err)
					http.Error(w, err.Error(), http.StatusInternalServerError)
					return
				}
				http.ServeFile(w, r, out)
				return
			case "/":
				if _, err := os.Stat(filepath.Join(public, "index.html")); err != nil {
					w.Header().Set("Content-Type", "text/html; charset=utf-8")
					w.Write(page)
					return
				}
			}
			files.ServeHTTP(w, r)
		}))
	}
}

func build(flags *flag.FlagSet) func(string) error {
	out := flags.String("o", "dist", "ファイルを作るディレクトリ")
	return func(pkg string) error {
		public, js, err := prepare(pkg)
		if err != nil {
			return err
		}
		if err := os.MkdirAll(*out, 0o755); err != nil {
			return err
		}
		if err := compile(pkg, filepath.Join(*out, "app.wasm")); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(*out, "app.js"), js, 0o644); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(*out, "index.html"), page, 0o644); err != nil {
			return err
		}
		return copyDir(*out, public)
	}
}

// prepare は、パッケージのpublicの場所と、ページに読み込ませるapp.jsを返す。
func prepare(pkg string) (public string, js []byte, err error) {
	info, err := output("go", "list", "-f", "{{.Name}} {{.Dir}}", pkg)
	if err != nil {
		return "", nil, err
	}
	name, dir, _ := strings.Cut(info, " ")
	if name != "main" {
		return "", nil, fmt.Errorf("%s は package main ではありません（package %s）", pkg, name)
	}
	root, err := output("go", "env", "GOROOT")
	if err != nil {
		return "", nil, err
	}
	js, err = os.ReadFile(filepath.Join(root, "lib", "wasm", "wasm_exec.js"))
	return filepath.Join(dir, "public"), append(js, loader...), err
}

func compile(pkg, out string) error {
	_, err := output("go", "build", "-trimpath", "-ldflags=-s -w", "-o", out, pkg)
	return err
}

func output(name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	cmd.Env = append(os.Environ(), "GOOS=js", "GOARCH=wasm")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("%s: %w\n%s", strings.Join(cmd.Args, " "), err, stderr.String())
	}
	return strings.TrimSpace(string(out)), nil
}

// copyDir は、fromの中身をtoに上書きで写す。fromがなければ何もしない。
func copyDir(to, from string) error {
	return filepath.WalkDir(from, func(p string, d fs.DirEntry, err error) error {
		if errors.Is(err, fs.ErrNotExist) && p == from {
			return nil
		}
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(from, p)
		if err != nil {
			return err
		}
		if d.IsDir() {
			return os.MkdirAll(filepath.Join(to, rel), 0o755)
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(to, rel), data, 0o644)
	})
}
