package main

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"html"
	"log"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"

	"github.com/rin2yh/goreact/react"
	"github.com/rin2yh/goreact/server"
	"github.com/rin2yh/goreact/site/app"
	"github.com/rin2yh/goreact/site/page"
)

const (
	module  = "github.com/rin2yh/goreact/site"
	goreact = "github.com/rin2yh/goreact/cmd/goreact"
	name    = "<title>goreact</title>"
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
		tmp, err := os.MkdirTemp("", "site")
		if err != nil {
			return err
		}
		defer os.RemoveAll(tmp)
		dist = tmp
	}
	log.Print("Building the site. The first build takes one to two minutes")
	if err := write(ctx, dist); err != nil {
		return err
	}
	if out != "" {
		return nil
	}
	listener := &http.Server{Addr: addr, Handler: http.FileServer(http.Dir(dist))}
	defer context.AfterFunc(ctx, func() { listener.Close() })()
	log.Printf("Open http://%s", addr)
	if err := listener.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func write(ctx context.Context, dist string) error {
	list := exec.CommandContext(ctx, "go", "list", "-f", "{{.Dir}}", module)
	var stderr bytes.Buffer
	list.Stderr = &stderr
	dir, err := list.Output()
	if err != nil {
		return fmt.Errorf("%s: %w\n%s", strings.Join(list.Args, " "), err, stderr.String())
	}
	root := filepath.Dir(strings.TrimSpace(string(dir)))
	build := exec.CommandContext(ctx, "go", "run", goreact, "build", "-o", dist, module+"/web")
	build.Stdout, build.Stderr = os.Stdout, os.Stderr
	if err := build.Run(); err != nil {
		return err
	}
	layout, err := os.ReadFile(filepath.Join(dist, "index.html"))
	if err != nil {
		return err
	}
	pages, err := page.Site{Files: os.DirFS(root), Sources: sources(), Repository: app.Repository}.Convert()
	if err != nil {
		return err
	}
	for _, p := range pages {
		served, err := render(string(layout), p)
		if err != nil {
			return err
		}
		if err := writeFile(filepath.Join(dist, p.Slug+".html"), []byte(served)); err != nil {
			return err
		}
		for _, asset := range p.Assets {
			data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(asset)))
			if err != nil {
				return err
			}
			if err := writeFile(filepath.Join(dist, filepath.FromSlash(asset)), data); err != nil {
				return err
			}
		}
	}
	return nil
}

func sources() map[string]string {
	found := map[string]string{}
	for _, e := range app.Entries {
		found[e.Slug] = "site/content/" + e.Slug + ".md"
	}
	found[app.Home] = "README.md"
	return found
}

func render(layout string, p page.Page) (string, error) {
	if !strings.Contains(layout, name) || !strings.Contains(layout, server.Slot) {
		return "", fmt.Errorf("the page has no %s or no %s", name, server.Slot)
	}
	rendered, err := server.RenderToString(react.CreateElement(app.Page, app.PageProps{Slug: p.Slug, HTML: p.HTML}))
	if err != nil {
		return "", fmt.Errorf("%s: %w", p.Slug, err)
	}
	title := p.Title
	if p.Slug != app.Home {
		title += " - goreact"
	}
	layout = strings.Replace(layout, name, "<title>"+html.EscapeString(title)+"</title>", 1)
	return strings.Replace(layout, server.Slot, rendered, 1), nil
}

func writeFile(to string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		return err
	}
	return os.WriteFile(to, data, 0o644)
}
