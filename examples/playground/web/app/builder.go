//go:build js && wasm

package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"syscall/js"
	"time"

	"github.com/rin2yh/goreact/examples/playground/project"
)

const (
	patience = 5 * time.Second
	script   = `<script src="app.js"></script>`
	start    = `
(async () => {
  const go = new Go();
  const { instance } = await WebAssembly.instantiateStreaming(fetch(%q), go.importObject);
  await go.run(instance);
})().catch((e) => {
  const pre = document.createElement("pre");
  pre.textContent = e.message;
  document.body.replaceChildren(pre);
});
`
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
	public        map[string]string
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
		if program := data.Get("program"); r.ok && !program.IsNull() {
			r.page = b.inline(program)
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
	if b.served = servePreview() == nil; b.served {
		return nil
	}
	if b.runtime, err = read("toolchain/wasm_exec.js"); err != nil {
		return err
	}
	b.page, err = read("preview/index.html")
	return err
}

func (b *builder) inline(program js.Value) string {
	urls := js.Global().Get("URL")
	if b.program.Truthy() {
		urls.Call("revokeObjectURL", b.program)
	}
	b.program = urls.Call("createObjectURL", js.Global().Get("Blob").New([]any{program}, map[string]any{"type": "application/wasm"}))
	page, ok := b.public["index.html"]
	if !ok {
		page = b.page
	}
	return strings.Replace(page, script, "<script>"+b.runtime+fmt.Sprintf(start, b.program.String())+"</script>", 1)
}

func (b *builder) send(plan project.Build) error {
	job, err := json.Marshal(struct {
		project.Build
		Serve bool `json:"serve"`
	}{plan, b.served})
	if err != nil {
		return err
	}
	b.public = plan.Public
	b.worker.Call("postMessage", js.Global().Get("JSON").Call("parse", string(job)))
	return nil
}

func (b *builder) stop() {
	b.worker.Call("terminate")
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

func servePreview() (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("this page cannot use a service worker: %v", r)
		}
	}()
	workers := js.Global().Get("navigator").Get("serviceWorker")
	if workers.IsUndefined() {
		return errors.New("this page cannot use a service worker")
	}
	if _, err := awaitWithin(workers.Call("register", "sw.js"), patience); err != nil {
		return err
	}
	_, err = awaitWithin(workers.Get("ready"), patience)
	return err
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
