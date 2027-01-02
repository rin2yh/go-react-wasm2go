package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/rin2yh/goreact/examples/playground/project"
)

const (
	module  = "github.com/rin2yh/goreact"
	goreact = module + "/cmd/goreact"
	web     = module + "/examples/playground/web"
)

var (
	libraries = []string{"std", module + "/react", module + "/tag", module + "/browser"}
	tools     = []string{"compile", "link"}
)

func main() {
	log.SetFlags(0)
	addr := flag.String("addr", "localhost:8080", "address to listen on")
	out := flag.String("o", "", "write the files to serve into this directory and exit. If empty, serve them")
	flag.Parse()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := run(ctx, *addr, *out); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context, addr, out string) error {
	dist := out
	if dist == "" {
		tmp, err := os.MkdirTemp("", "playground")
		if err != nil {
			return err
		}
		defer os.RemoveAll(tmp)
		dist = tmp
	}
	log.Print("Building the editor and the Go tools. The first build takes a few minutes")
	if err := write(ctx, dist); err != nil {
		return err
	}
	if out != "" {
		return nil
	}
	server := &http.Server{Addr: addr, Handler: handler(dist)}
	defer context.AfterFunc(ctx, func() { server.Close() })()
	log.Printf("Open http://%s", addr)
	if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func write(ctx context.Context, dist string) error {
	build := exec.CommandContext(ctx, "go", "run", goreact, "build", "-o", dist, web)
	build.Stdout, build.Stderr = os.Stdout, os.Stderr
	if err := build.Run(); err != nil {
		return err
	}
	if err := copyFile(filepath.Join(dist, "preview", "app.js"), filepath.Join(dist, "app.js")); err != nil {
		return err
	}
	found, err := findExamples(ctx)
	if err != nil {
		return err
	}
	if err := writeJSON(filepath.Join(dist, "examples.json"), found); err != nil {
		return err
	}
	return writeToolchain(ctx, filepath.Join(dist, "toolchain"))
}

func findExamples(ctx context.Context) ([]project.Project, error) {
	own, err := output(ctx, "list", "-f", "{{.Dir}}", web)
	if err != nil {
		return nil, err
	}
	own = filepath.Dir(own)
	examples := filepath.Dir(own)
	all, err := os.ReadDir(examples)
	if err != nil {
		return nil, err
	}
	var found []project.Project
	for _, entry := range all {
		dir := filepath.Join(examples, entry.Name())
		if !entry.IsDir() || dir == own {
			continue
		}
		p := project.Project{Name: entry.Name(), Module: module + "/examples/" + entry.Name(), Files: map[string]string{}}
		err = filepath.WalkDir(dir, func(file string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if strings.HasPrefix(d.Name(), ".") {
				if d.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
			if d.IsDir() {
				return nil
			}
			data, err := os.ReadFile(file)
			if err != nil {
				return err
			}
			if !utf8.Valid(data) {
				log.Printf("Leaving out %s, which is not text", file)
				return nil
			}
			rel, err := filepath.Rel(dir, file)
			p.Files[filepath.ToSlash(rel)] = string(data)
			return err
		})
		if err != nil {
			return nil, err
		}
		p.Server = p.HasServer()
		found = append(found, p)
	}
	return found, nil
}

func writeToolchain(ctx context.Context, dir string) error {
	root, err := output(ctx, "env", "GOROOT")
	if err != nil {
		return err
	}
	if err := copyFile(filepath.Join(dir, "wasm_exec.js"), filepath.Join(root, "lib", "wasm", "wasm_exec.js")); err != nil {
		return err
	}
	tmp, err := os.MkdirTemp("", "playground-tools")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	packed := map[string]string{}
	for _, tool := range tools {
		built := filepath.Join(tmp, tool+".wasm")
		if _, err := output(ctx, "build", "-trimpath", "-ldflags=-s -w", "-o", built, "cmd/"+tool); err != nil {
			return err
		}
		packed[filepath.Join(dir, tool+".wasm.gz")] = built
	}
	version, err := output(ctx, "list", "-m", "-f", "{{.GoVersion}}", module)
	if err != nil {
		return err
	}
	listed, err := output(ctx, append([]string{"list", "-export", "-deps", "-trimpath", "-f", "{{.ImportPath}}\t{{.Export}}\t{{join .Imports \",\"}}"}, libraries...)...)
	if err != nil {
		return err
	}
	t := project.Toolchain{Lang: "go" + langOf(version), Packages: map[string][]string{}}
	imports := map[string][]string{}
	for line := range strings.Lines(listed) {
		fields := strings.Split(strings.TrimRight(line, "\n"), "\t")
		if len(fields) != 3 {
			return fmt.Errorf("go list printed %q", line)
		}
		if fields[1] == "" {
			continue
		}
		imports[fields[0]] = strings.Split(fields[2], ",")
		packed[filepath.Join(dir, "pkg", filepath.FromSlash(fields[0])+".a.gz")] = fields[1]
	}
	for name, all := range imports {
		t.Packages[name] = []string{}
		for _, next := range all {
			if _, ok := imports[next]; ok {
				t.Packages[name] = append(t.Packages[name], next)
			}
		}
	}
	if err := writeJSON(filepath.Join(dir, "index.json"), t); err != nil {
		return err
	}
	return writePacked(packed)
}

func langOf(version string) string {
	parts := strings.SplitN(version, ".", 3)
	return strings.Join(parts[:min(2, len(parts))], ".")
}

func writePacked(files map[string]string) error {
	type job struct{ to, from string }
	jobs := make(chan job)
	failed := make([]error, runtime.GOMAXPROCS(0))
	var wg sync.WaitGroup
	for i := range failed {
		wg.Go(func() {
			for j := range jobs {
				failed[i] = errors.Join(failed[i], writeGzip(j.to, j.from))
			}
		})
	}
	for to, from := range files {
		jobs <- job{to, from}
	}
	close(jobs)
	wg.Wait()
	return errors.Join(failed...)
}

func writeGzip(to, from string) error {
	data, err := os.ReadFile(from)
	if err != nil {
		return err
	}
	var packed bytes.Buffer
	w := gzip.NewWriter(&packed)
	if _, err := w.Write(data); err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	return writeFile(to, packed.Bytes())
}

func copyFile(to, from string) error {
	data, err := os.ReadFile(from)
	if err != nil {
		return err
	}
	return writeFile(to, data)
}

func writeJSON(to string, v any) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return writeFile(to, data)
}

func writeFile(to string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		return err
	}
	return os.WriteFile(to, data, 0o644)
}

func output(ctx context.Context, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "go", args...)
	cmd.Env = append(os.Environ(), "GOOS=js", "GOARCH=wasm")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("%s: %w\n%s", strings.Join(cmd.Args, " "), err, stderr.String())
	}
	return strings.TrimSpace(string(out)), nil
}

func handler(dist string) http.Handler {
	files := http.FileServerFS(os.DirFS(dist))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		files.ServeHTTP(w, r)
	})
}
