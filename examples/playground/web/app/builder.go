//go:build js && wasm

package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"syscall/js"
	"time"

	"github.com/rin2yh/goreact/examples/playground/project"
)

const (
	patience = 5 * time.Second
	script   = `<script src="app.js"></script>`
	program  = `"app.wasm"`
)

type result struct {
	ok      bool
	log     string
	seconds float64
	page    string
}

type builder struct {
	worker        js.Value
	receive, fail js.Func
	served        bool
	runtime, page string
	index         string
	program       js.Value
}

func startBuilder(onStatus func(string), onBuilt func(result)) *builder {
	b := &builder{worker: js.Global().Get("Worker").New("worker.js")}
	b.receive = js.FuncOf(func(_ js.Value, args []js.Value) any {
		data := args[0].Get("data")
		if data.Get("type").String() == "status" {
			onStatus(data.Get("status").String())
			return nil
		}
		r := result{ok: data.Get("ok").Bool(), log: data.Get("log").String(), seconds: data.Get("seconds").Float()}
		if built := data.Get("program"); r.ok && !built.IsNull() {
			page, err := b.inline(built)
			if err != nil {
				r = result{log: err.Error()}
			}
			r.page = page
		}
		onBuilt(r)
		return nil
	})
	b.fail = js.FuncOf(func(_ js.Value, args []js.Value) any {
		onBuilt(result{log: "The worker that builds stopped: " + args[0].Get("message").String() + "\nReload the page to try again"})
		return nil
	})
	b.worker.Set("onmessage", b.receive)
	b.worker.Set("onerror", b.fail)
	return b
}

func (b *builder) prepare() (err error) {
	if b.served = servePreview(); b.served {
		return nil
	}
	if b.runtime, err = read("preview/app.js"); err != nil {
		return err
	}
	if !strings.Contains(b.runtime, program) {
		return fmt.Errorf("preview/app.js does not load %s, so the preview cannot be shown without a service worker", program)
	}
	b.page, err = read("preview/index.html")
	return err
}

func (b *builder) inline(built js.Value) (string, error) {
	if !strings.Contains(b.index, script) {
		return "", fmt.Errorf("Without a service worker, the preview needs %s in public/index.html", script)
	}
	b.release()
	b.program = js.Global().Get("URL").Call("createObjectURL", built)
	runtime := strings.Replace(b.runtime, program, strconv.Quote(b.program.String()), 1)
	return strings.Replace(b.index, script, "<script>"+runtime+"</script>", 1), nil
}

func (b *builder) release() {
	if b.program.Truthy() {
		js.Global().Get("URL").Call("revokeObjectURL", b.program)
	}
}

func (b *builder) send(plan project.Build) error {
	job, err := json.Marshal(struct {
		project.Build
		Serve bool `json:"serve"`
	}{plan, b.served})
	if err != nil {
		return err
	}
	if page, ok := plan.Public["index.html"]; ok {
		b.index = page
	} else {
		b.index = b.page
	}
	b.worker.Call("postMessage", js.Global().Get("JSON").Call("parse", string(job)))
	return nil
}

func (b *builder) stop() {
	b.worker.Call("terminate")
	b.release()
	b.receive.Release()
	b.fail.Release()
}

func read(url string) (string, error) {
	res, err := await(js.Global().Call("fetch", url))
	if err != nil {
		return "", err
	}
	if !res.Get("ok").Bool() {
		return "", fmt.Errorf("%s: %d %s", url, res.Get("status").Int(), res.Get("statusText").String())
	}
	text, err := await(res.Call("text"))
	return text.String(), err
}

func load(url string, into any) error {
	text, err := read(url)
	if err != nil {
		return err
	}
	return json.Unmarshal([]byte(text), into)
}

func servePreview() (served bool) {
	defer func() {
		if recover() != nil {
			served = false
		}
	}()
	workers := js.Global().Get("navigator").Get("serviceWorker")
	if workers.IsUndefined() {
		return false
	}
	deadline := time.Now().Add(patience)
	if _, err := awaitWithin(workers.Call("register", "sw.js"), patience); err != nil {
		return false
	}
	_, err := awaitWithin(workers.Get("ready"), max(time.Until(deadline), time.Millisecond))
	return err == nil
}

type settled struct {
	value js.Value
	err   error
}

func await(promise js.Value) (js.Value, error) { return awaitWithin(promise, 0) }

func awaitWithin(promise js.Value, limit time.Duration) (js.Value, error) {
	done := make(chan settled, 1)
	resolve := js.FuncOf(func(_ js.Value, args []js.Value) any { done <- settled{value: args[0]}; return nil })
	reject := js.FuncOf(func(_ js.Value, args []js.Value) any {
		done <- settled{err: errors.New(js.Global().Call("String", args[0]).String())}
		return nil
	})
	promise.Call("then", resolve, reject)
	var late <-chan time.Time
	if limit > 0 {
		late = time.After(limit)
	}
	select {
	case s := <-done:
		resolve.Release()
		reject.Release()
		return s.value, s.err
	case <-late:
		return js.Undefined(), fmt.Errorf("no answer within %v", limit)
	}
}
