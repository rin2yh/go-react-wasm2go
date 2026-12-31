package web

import (
	"cmp"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"

	"github.com/mxschmitt/playwright-go"
)

func Root() (string, error) {
	start, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for dir := start; ; dir = filepath.Dir(dir) {
		if _, err := os.Stat(filepath.Join(dir, "dev", "e2e", "go.mod")); err == nil {
			return dir, nil
		}
		if dir == filepath.Dir(dir) {
			return "", fmt.Errorf("%s is not inside the goreact repository", start)
		}
	}
}

func Dev() (string, error) {
	root, err := Root()
	return filepath.Join(root, "dev"), err
}

func WasmExec() ([]byte, error) {
	root, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		return nil, err
	}
	return os.ReadFile(filepath.Join(strings.TrimSpace(string(root)), "lib", "wasm", "wasm_exec.js"))
}

func Serve(h http.Handler) (int, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	go http.Serve(l, h)
	return l.Addr().(*net.TCPAddr).Port, nil
}

func Launch(args ...string) (playwright.Browser, error) {
	engine := cmp.Or(os.Getenv("ENGINE"), "chromium")
	if engine != "chromium" && len(args) > 0 {
		return nil, fmt.Errorf("ENGINE=%s cannot take the Chromium flags %v", engine, args)
	}
	pw, err := playwright.Run()
	if err != nil {
		return nil, fmt.Errorf("%w\nrun this first: go -C dev/e2e run github.com/mxschmitt/playwright-go/cmd/playwright install --with-deps %s", err, engine)
	}
	switch engine {
	case "chromium":
		o := playwright.BrowserTypeLaunchOptions{Args: args}
		if path := os.Getenv("CHROMIUM"); path != "" {
			o.ExecutablePath = &path
		}
		return pw.Chromium.Launch(o)
	case "firefox":
		return pw.Firefox.Launch(playwright.BrowserTypeLaunchOptions{Args: []string{"--marionette", "-remote-allow-system-access"}})
	case "webkit":
		return pw.WebKit.Launch()
	default:
		return nil, fmt.Errorf("unknown ENGINE %q: use chromium, firefox or webkit", engine)
	}
}

func Must[T any](v T, err error) T {
	Do(err)
	return v
}

func Do(err error) {
	if err != nil {
		panic(err)
	}
}

type Log struct {
	mu    sync.Mutex
	lines []string
}

func (l *Log) Add(s string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.lines = append(l.lines, s)
}

func (l *Log) Lines() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]string(nil), l.lines...)
}
