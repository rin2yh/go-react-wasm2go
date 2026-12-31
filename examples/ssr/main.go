package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"

	"github.com/rin2yh/goreact/examples/ssr/web/app"
	"github.com/rin2yh/goreact/react"
	"github.com/rin2yh/goreact/server"
)

const (
	goreact = "github.com/rin2yh/goreact/cmd/goreact"
	web     = "github.com/rin2yh/goreact/examples/ssr/web"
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
		tmp, err := os.MkdirTemp("", "ssr")
		if err != nil {
			return err
		}
		defer os.RemoveAll(tmp)
		log.Print("Building the UI. The first build takes one to two minutes")
		cmd := exec.CommandContext(ctx, "go", "run", goreact, "build", "-o", tmp, web)
		cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
		if err := cmd.Run(); err != nil {
			return err
		}
		dist = tmp
	}
	h, err := handler(dist)
	if err != nil {
		return err
	}
	listener := &http.Server{Addr: addr, Handler: h}
	defer context.AfterFunc(ctx, func() { listener.Close() })()
	log.Printf("Open http://%s", addr)
	if err := listener.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func handler(dist string) (http.Handler, error) {
	page, err := os.ReadFile(filepath.Join(dist, "index.html"))
	if err != nil {
		return nil, err
	}
	mux := http.NewServeMux()
	mux.Handle("/", http.FileServer(http.Dir(dist)))
	mux.Handle("/{$}", server.Handler(string(page), func(*http.Request) react.Node {
		return react.CreateElement(app.Page, react.Props{})
	}))
	return mux, nil
}
