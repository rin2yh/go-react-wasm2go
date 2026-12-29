// Package spa は、Goに変換されたReactアプリを動かす。
package spa

import (
	"crypto/rand"
	"encoding/binary"
	"encoding/json"
	"errors"
	"time"

	"github.com/rin2yh/react-go/wasm2go-spa/go/reactvm"
)

// Op は本物のDOMに反映する1操作。[名前, ノードID, 引数...] の形。
type Op []any

func (o Op) Name() string { return o[0].(string) }
func (o Op) ID() int      { return int(o[1].(float64)) }

type Update struct {
	Ops       []Op    `json:"ops"`
	Next      float64 `json:"next"` // 次のタイマーまでのミリ秒。なければ負
	Prevented bool    `json:"prevented"`
}

type Event struct {
	Type    string         `json:"type"`
	Target  int            `json:"target"`
	Value   *string        `json:"value,omitempty"`
	Checked *bool          `json:"checked,omitempty"`
	Init    map[string]any `json:"init,omitempty"`
}

// App は並行に使えない。呼び出しは1つのgoroutineから行う。
type App struct{ m *reactvm.Module }

// Start はReactを起動し、最初の描画のDOM操作を返す。
func Start() (*App, *Update, error) {
	w := &wasi{start: time.Now()}
	a := &App{m: reactvm.New(w)}
	w.m = a.m
	a.m.X_initialize()
	u, err := a.result(a.m.Xrg_init())
	return a, u, err
}

func (a *App) Dispatch(e Event) (*Update, error) {
	b, err := json.Marshal(e)
	if err != nil {
		return nil, err
	}
	return a.send(b)
}

// Tick は期限の来たタイマーを処理する。
func (a *App) Tick() (*Update, error) { return a.send(nil) }

func (a *App) send(b []byte) (*Update, error) {
	p := a.m.Xrg_alloc(int32(len(b)))
	if p == 0 {
		return nil, errors.New("spa: out of memory")
	}
	copy((*a.m.Xmemory().Slice())[uint32(p):], b)
	rc := a.m.Xrg_event(p, int32(len(b)))
	a.m.Xrg_free(p)
	return a.result(rc)
}

func (a *App) result(rc int32) (*Update, error) {
	p, n := uint32(a.m.Xrg_out()), uint32(a.m.Xrg_out_len())
	b := (*a.m.Xmemory().Slice())[p : p+n]
	if rc != 0 {
		return nil, errors.New("spa: " + string(b))
	}
	u := new(Update)
	return u, json.Unmarshal(b, u)
}

// wasi はQuickJSが必要とする分だけのWASI実装。
type wasi struct {
	m     *reactvm.Module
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
