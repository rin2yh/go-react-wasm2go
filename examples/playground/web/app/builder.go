//go:build js && wasm

package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"syscall/js"

	"github.com/rin2yh/goreact/examples/playground/project"
)

type result struct {
	ok      bool
	log     string
	seconds float64
}

type builder struct {
	worker        js.Value
	receive, fail js.Func
}

func startBuilder(onStatus func(string), onBuilt func(result)) *builder {
	b := &builder{worker: js.Global().Get("Worker").New("worker.js")}
	b.receive = js.FuncOf(func(_ js.Value, args []js.Value) any {
		data := args[0].Get("data")
		if data.Get("type").String() == "status" {
			onStatus(data.Get("status").String())
		} else {
			onBuilt(result{data.Get("ok").Bool(), data.Get("log").String(), data.Get("seconds").Float()})
		}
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

func (b *builder) send(plan project.Build) error {
	job, err := json.Marshal(plan)
	if err != nil {
		return err
	}
	b.worker.Call("postMessage", js.Global().Get("JSON").Call("parse", string(job)))
	return nil
}

func (b *builder) stop() {
	b.worker.Call("terminate")
	b.receive.Release()
	b.fail.Release()
}

func load(url string, into any) error {
	res, err := await(js.Global().Call("fetch", url))
	if err != nil {
		return err
	}
	if !res.Get("ok").Bool() {
		return fmt.Errorf("%s: %d %s", url, res.Get("status").Int(), res.Get("statusText").String())
	}
	text, err := await(res.Call("text"))
	if err != nil {
		return err
	}
	return json.Unmarshal([]byte(text.String()), into)
}

func servePreview() error {
	workers := js.Global().Get("navigator").Get("serviceWorker")
	if workers.IsUndefined() {
		return errors.New("the preview needs a service worker, which this page cannot use. Open it on localhost or over HTTPS")
	}
	if _, err := await(workers.Call("register", "sw.js")); err != nil {
		return err
	}
	_, err := await(workers.Get("ready"))
	return err
}

type settled struct {
	value js.Value
	err   error
}

func await(promise js.Value) (js.Value, error) {
	done := make(chan settled, 1)
	resolve := js.FuncOf(func(_ js.Value, args []js.Value) any { done <- settled{value: args[0]}; return nil })
	defer resolve.Release()
	reject := js.FuncOf(func(_ js.Value, args []js.Value) any {
		done <- settled{err: errors.New(js.Global().Call("String", args[0]).String())}
		return nil
	})
	defer reject.Release()
	promise.Call("then", resolve, reject)
	s := <-done
	return s.value, s.err
}
