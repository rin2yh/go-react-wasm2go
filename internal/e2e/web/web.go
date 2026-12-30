// Package web は、テストに共通する、確認用のサーバーとChromiumの起動。
package web

import (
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

// Root は、リポジトリの一番上のディレクトリ。その中のどこで実行してもよい。
func Root() (string, error) {
	start, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for dir := start; ; dir = filepath.Dir(dir) {
		if _, err := os.Stat(filepath.Join(dir, "internal", "e2e", "go.mod")); err == nil {
			return dir, nil
		}
		if dir == filepath.Dir(dir) {
			return "", fmt.Errorf("%s はgo-react-wasm2goのリポジトリの中ではありません", start)
		}
	}
}

// Internal は、ライブラリを使う人には関係のないものを入れるディレクトリ。
func Internal() (string, error) {
	root, err := Root()
	return filepath.Join(root, "internal"), err
}

// WasmExec は、Goに付属するwasm_exec.jsを返す。
func WasmExec() ([]byte, error) {
	root, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		return nil, err
	}
	return os.ReadFile(filepath.Join(strings.TrimSpace(string(root)), "lib", "wasm", "wasm_exec.js"))
}

// Serve は、空いているポートでhを動かし、そのポートを返す。
func Serve(h http.Handler) (int, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	go http.Serve(l, h)
	return l.Addr().(*net.TCPAddr).Port, nil
}

// Launch は、Chromiumを動かす。環境変数CHROMIUMがあれば、その実行ファイルを使う。
func Launch(args ...string) (playwright.Browser, error) {
	pw, err := playwright.Run()
	if err != nil {
		return nil, fmt.Errorf("%w\ngo -C internal/e2e run github.com/mxschmitt/playwright-go/cmd/playwright install --with-deps chromium を先に実行してください", err)
	}
	o := playwright.BrowserTypeLaunchOptions{Args: args}
	if path := os.Getenv("CHROMIUM"); path != "" {
		o.ExecutablePath = &path
	}
	return pw.Chromium.Launch(o)
}

// Must は、失敗をpanicにする。操作を続けて書くところで使う。
func Must[T any](v T, err error) T {
	Do(err)
	return v
}

// Do は、失敗をpanicにする。
func Do(err error) {
	if err != nil {
		panic(err)
	}
}

// Log は、ページから別のgoroutineで届く文字列を溜める。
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
