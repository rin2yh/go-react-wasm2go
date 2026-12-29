// Package spa は、Goに変換されたReactアプリを動かす。
package spa

import (
	_ "embed"
	"encoding/json"
	"errors"
	"time"

	"github.com/rin2yh/react-go/wasm2go-spa/go/js"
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
	vm  *js.VM
	rt  *react.Runtime // Goで書いたコンポーネントを使うときだけ
	ops []Op
}

//go:embed app.qjsbc
var bundle []byte

// Start はJSXで書いたReactアプリを起動し、最初の描画のDOM操作を返す。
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
	vm, err := js.New()
	if err != nil {
		return nil, err
	}
	a := &App{vm: vm}
	vm.SetGlobal("__op", vm.Func(a.op))
	// ブラウザは、ユーザー操作のリスナーを1つ呼ぶたびにmicrotaskを流す
	vm.SetGlobal("__jobs", vm.Func(func([]js.Value) (js.Value, bool) {
		if e, ok := vm.Jobs(); !ok {
			return e, true
		}
		return js.Undefined, false
	}))
	return a, nil
}

// op は __op(code, id, ...args)。
func (a *App) op(v []js.Value) (js.Value, bool) {
	fail := func() (js.Value, bool) { return a.vm.Error("不正なDOM操作", nil, nil), true }
	if len(v) < 2 || v[0].Kind() != js.KindNumber || v[1].Kind() != js.KindNumber {
		return fail()
	}
	code := int(v[0].Number())
	if code <= 0 || code >= len(layouts) || len(v) != 2+len(layouts[code].args) {
		return fail()
	}
	o := Op{Code: Code(code), ID: int(v[1].Number())}
	for i, k := range layouts[code].args {
		x := v[2+i]
		if text := k == 'n' || k == 'v'; text && x.Kind() != js.KindString || !text && x.Kind() != js.KindNumber {
			return fail()
		}
		switch k {
		case 'n':
			o.Name = a.vm.Name(x)
		case 'v':
			o.Value = a.vm.Text(x)
		case 'a':
			o.Arg = int(x.Number())
		case 'r':
			o.Ref = int(x.Number())
		}
	}
	a.ops = append(a.ops, o)
	return js.Undefined, false
}

// enter は、Goのhookが今のルートを見つけられるようにしてJSを動かす。
func (a *App) enter(f func()) {
	if a.rt != nil {
		a.rt.Enter(f)
	} else {
		f()
	}
}

// Load はqjscのバイトコードを実行する。
func (a *App) Load(code []byte) (*Update, error) {
	return a.run(func() (js.Value, bool) { return a.vm.Run(code) })
}

// Limit は、いまから d を過ぎたJSの実行を例外で止める。0以下なら無制限に戻す。
func (a *App) Limit(d time.Duration) { a.vm.Limit(d) }

func (a *App) Dispatch(e Event) (*Update, error) { return a.send(e) }

// Set はJSのグローバル変数に値を入れる。
func (a *App) Set(name string, value any) error {
	_, err := a.send(map[string]any{"set": name, "value": value})
	return err
}

// Tick は期限の来たタイマーを処理する。
func (a *App) Tick() (*Update, error) { return a.send(nil) }

func (a *App) send(v any) (*Update, error) {
	var b []byte
	if v != nil {
		var err error
		if b, err = json.Marshal(v); err != nil {
			return nil, err
		}
	}
	return a.run(func() (js.Value, bool) { return a.global("__host", a.vm.String(string(b))) })
}

func (a *App) global(name string, args ...js.Value) (js.Value, bool) {
	f := a.vm.Global(name)
	defer a.vm.Free(f)
	return a.vm.Call(f, args...)
}

// run は f のあと、microtaskとmacrotaskを流し切る。
func (a *App) run(f func() (js.Value, bool)) (u *Update, err error) {
	a.ops = make([]Op, 0, max(16, len(a.ops))) // 前回と同じくらいの量を見込む
	a.enter(func() {
		v, thrown := f()
		if thrown {
			err = a.fail(v)
			return
		}
		u = &Update{Prevented: v.Kind() == js.KindBool && v.Bool()}
		a.vm.Free(v)
		for more := true; more; {
			if e, ok := a.vm.Jobs(); !ok {
				err = a.fail(e)
				return
			}
			if v, thrown = a.global("__macrotask"); thrown {
				err = a.fail(v)
				return
			}
			more = v.Bool()
		}
		if v, thrown = a.global("__next"); thrown {
			err = a.fail(v)
			return
		}
		u.Next = v.Number()
	})
	if err != nil {
		return nil, err
	}
	u.Ops = a.ops
	return u, nil
}

// fail は、投げられた値をGoのエラーにする。
func (a *App) fail(e js.Value) error {
	s := "spa: " + a.vm.Text(e)
	if e.Kind() == js.KindObject {
		st := a.vm.Get(e, "stack")
		if st.Kind() == js.KindString {
			s += "\n" + a.vm.Text(st)
		}
		a.vm.Free(st)
	}
	a.vm.Free(e)
	return errors.New(s)
}
