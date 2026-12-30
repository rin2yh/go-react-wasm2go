package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path"
	"path/filepath"
	"strings"

	"github.com/rin2yh/go-react-wasm2go/examples/fullstack/api"
)

const (
	goreact = "github.com/rin2yh/go-react-wasm2go/cmd/goreact"
	web     = "github.com/rin2yh/go-react-wasm2go/examples/fullstack/web"
)

func main() {
	log.SetFlags(0)
	addr := flag.String("addr", "localhost:8080", "address to listen on")
	dist := flag.String("dist", "", "directory of the UI built with goreact build. If empty, build it on every start")
	flag.Parse()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := run(ctx, *addr, *dist); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context, addr, dist string) error {
	if dist == "" {
		tmp, err := os.MkdirTemp("", "fullstack")
		if err != nil {
			return err
		}
		defer os.RemoveAll(tmp)
		log.Print("Building the UI. The first build takes one to two minutes")
		if err := compile(ctx, tmp); err != nil {
			return err
		}
		dist = tmp
	}
	server := &http.Server{Addr: addr, Handler: handler(dist)}
	defer context.AfterFunc(ctx, func() { server.Close() })()
	log.Printf("Open http://%s", addr)
	if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func compile(ctx context.Context, dist string) error {
	cmd := exec.CommandContext(ctx, "go", "run", goreact, "build", "-o", dist, web)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	return cmd.Run()
}

func handler(dist string) http.Handler {
	files := http.FileServer(http.Dir(dist))
	mux := http.NewServeMux()
	mux.Handle("/api/", api.New())
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		name := path.Clean("/" + r.URL.Path)
		if strings.HasSuffix(r.URL.Path, "/") {
			name = path.Join(name, "index.html")
		}
		if info, err := os.Stat(filepath.Join(dist, filepath.FromSlash(name))); err == nil {
			w.Header().Set("ETag", fmt.Sprintf(`"%x-%x"`, info.ModTime().UnixNano(), info.Size()))
		}
		files.ServeHTTP(w, r)
	})
	return mux
}
