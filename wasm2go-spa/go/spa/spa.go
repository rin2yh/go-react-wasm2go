// Package spa は、Goに変換されたReactアプリを動かす。
package spa

import (
	"crypto/rand"
	_ "embed"
	"encoding/binary"
	"encoding/json"
	"errors"
	"time"

	"github.com/rin2yh/react-go/wasm2go-spa/go/quickjs"
	"github.com/rin2yh/react-go/wasm2go-spa/go/react"
)

type Update struct {
	Ops       []Op
	Next      float64 // 次のタイマーまでのミリ秒。なければ負
	Prevented bool
}

// Event はユーザー操作のイベント。TargetなどのIDは操作の列に出てきたもの。
type Event struct {
	Type       string         `json:"type"`
	Target     int            `json:"target"`
	Bubbles    bool           `json:"bubbles"`
	Cancelable bool           `json:"cancelable"`
	Value      *string        `json:"value,omitempty"`
	Checked    *bool          `json:"checked,omitempty"`
	Scroll     *[2]float64    `json:"scroll,omitempty"` // scrollTop, scrollLeft
	Text       *string        `json:"text,omitempty"`   // クリップボードの文字列
	Related    int            `json:"related,omitempty"`
	Submitter  int            `json:"submitter,omitempty"`
	Touches    []Touch        `json:"touches,omitempty"`
	OnTarget   []Touch        `json:"targetTouches,omitempty"`
	Changed    []Touch        `json:"changedTouches,omitempty"`
	Init       map[string]any `json:"init,omitempty"` // そのほかのプロパティ
}

type Touch struct {
	ID      int     `json:"identifier"`
	Target  int     `json:"target"`
	ClientX float64 `json:"clientX"`
	ClientY float64 `json:"clientY"`
	PageX   float64 `json:"pageX"`
	PageY   float64 `json:"pageY"`
	ScreenX float64 `json:"screenX"`
	ScreenY float64 `json:"screenY"`
}

// App は並行に使えない。呼び出しは1つのgoroutineから行う。
type App struct {
	m  *quickjs.Module
	rt *react.Runtime
}

//go:embed app.qjsbc
var bundle []byte

// Start はReactアプリを起動し、最初の描画のDOM操作を返す。
func Start() (*App, *Update, error) {
	a, err := New()
	if err != nil {
		return nil, nil, err
	}
	u, err := a.Load(bundle)
	return a, u, err
}

// New は空のQuickJSを作る。
func New() (*App, error) {
	w := &wasi{start: time.Now()}
	a := &App{}
	a.m = quickjs.New(w, host{a})
	a.rt = react.NewRuntime(engine{a})
	w.m = a.m
	a.m.X_initialize()
	if a.m.Xrg_init() != 0 {
		return nil, errors.New("spa: QuickJSを初期化できない")
	}
	return a, nil
}

// Load はqjscのバイトコードを実行する。
func (a *App) Load(code []byte) (*Update, error) { return a.call(a.m.Xrg_load, code) }

// Limit は、いまから d を過ぎたJSの実行を例外で止める。0以下なら無制限に戻す。
func (a *App) Limit(d time.Duration) { a.m.Xrg_limit(float64(d) / 1e6) }

func (a *App) Dispatch(e Event) (*Update, error) {
	b, err := json.Marshal(e)
	if err != nil {
		return nil, err
	}
	return a.call(a.m.Xrg_event, b)
}

// Set はJSのグローバル変数に値を入れる。
func (a *App) Set(name string, value any) error {
	b, err := json.Marshal(map[string]any{"set": name, "value": value})
	if err == nil {
		_, err = a.call(a.m.Xrg_event, b)
	}
	return err
}

// Tick は期限の来たタイマーを処理する。
func (a *App) Tick() (*Update, error) { return a.call(a.m.Xrg_event, nil) }

func (a *App) call(f func(p, n int32) int32, b []byte) (*Update, error) {
	p := a.m.Xrg_alloc(int32(len(b)))
	if p == 0 {
		return nil, errors.New("spa: out of memory")
	}
	copy((*a.m.Xmemory().Slice())[uint32(p):], b)
	var rc int32
	a.rt.Enter(func() { rc = f(p, int32(len(b))) })
	a.m.Xrg_free(p)
	return a.result(rc)
}

func (a *App) result(rc int32) (*Update, error) {
	p, n := uint32(a.m.Xrg_out()), uint32(a.m.Xrg_out_len())
	b := (*a.m.Xmemory().Slice())[p : p+n]
	if rc != 0 {
		return nil, errors.New("spa: " + string(b))
	}
	ops, err := decode(b, int(a.m.Xrg_op_count()))
	if err != nil {
		return nil, err
	}
	return &Update{Ops: ops, Next: a.m.Xrg_next(), Prevented: a.m.Xrg_prevented() != 0}, nil
}

// wasi はQuickJSが必要とする分だけのWASI実装。
type wasi struct {
	m     *quickjs.Module
	start time.Time
}

const (
	ok    = 0
	ebadf = 8
)

func (w *wasi) mem() []byte { return *w.m.Xmemory().Slice() }

func (w *wasi) Xclock_time_get(id int32, _ int64, p int32) int32 {
	t := time.Now().UnixNano()
	if id != 0 {
		t = int64(time.Since(w.start))
	}
	binary.LittleEndian.PutUint64(w.mem()[uint32(p):], uint64(t))
	return ok
}

func (w *wasi) Xrandom_get(p, n int32) int32 {
	rand.Read(w.mem()[uint32(p) : uint32(p)+uint32(n)])
	return ok
}

func (w *wasi) Xfd_close(int32) int32                       { return ebadf }
func (w *wasi) Xfd_fdstat_get(_, _ int32) int32             { return ebadf }
func (w *wasi) Xfd_seek(_ int32, _ int64, _, _ int32) int32 { return ebadf }
func (w *wasi) Xfd_write(_, _, _, _ int32) int32            { return ebadf }
