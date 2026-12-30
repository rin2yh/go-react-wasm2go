// Package e2e は、変換したReactで動くアプリを、Chromiumで操作して確かめる。先に internal/e2e/test.sh で、動かすページを作る。
package e2e

import (
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/mxschmitt/playwright-go"

	"github.com/rin2yh/go-react-wasm2go/internal/e2e/web"
)

// 1つのシナリオは、画面を操作しながら、比べる値をoutに渡す。
type scenario func(p playwright.Page, out func(...any))

// TestCompare は、同じアプリを素のReactと変換したもので操作し、結果が一致することを確かめる。
// rawは、Goに変換する前のwasm。todoは、JSXで書いたアプリとGoで書いたアプリを比べる。
func TestCompare(t *testing.T) {
	defer failOnPanic(t)
	port := web.Must(web.Serve(http.FileServer(http.Dir(web.Must(web.Internal())))))
	browser := web.Must(web.Launch())
	defer browser.Close()
	scenarios := []struct {
		name string
		run  scenario
	}{{"portal", portal}, {"title", title}, {"events", events}, {"form", form}, {"list", list}, {"layout", layout}, {"bridge", bridge}}
	compare := func(name string, s scenario, plain, converted, ready string) {
		t.Run(name, func(t *testing.T) {
			var got [2][]any
			for i, file := range []string{plain, converted} {
				var errs []string
				got[i], errs = operate(browser, fmt.Sprintf("http://127.0.0.1:%d/e2e/dist/%s.html", port, file), ready, s)
				for _, e := range errs {
					t.Errorf("%s のエラー: %.300s", file, e)
				}
			}
			a, b := got[0], got[1]
			if len(a) == 0 {
				t.Error("比べる値がない")
			}
			t.Logf("%d項目", len(a))
			for i := range max(len(a), len(b)) {
				x, y := at(a, i), at(b, i)
				if !reflect.DeepEqual(x, y) {
					t.Errorf("%s: %v\n%s: %v", plain, x, converted, y)
				}
			}
		})
	}
	for _, kind := range []string{"raw", "go"} {
		for _, s := range scenarios {
			compare(kind+"/"+s.name, s.run, "app-plain", "app-"+kind, "#list")
		}
	}
	compare("todo", todo, "todo-jsx", "todo-go", "#todo-text")
}

func at(l []any, i int) any {
	if i < len(l) {
		return l[i]
	}
	return "なし"
}

func operate(browser playwright.Browser, url, ready string, s scenario) (got []any, errs []string) {
	ctx := web.Must(browser.NewContext(playwright.BrowserNewContextOptions{HasTouch: playwright.Bool(true), Viewport: &playwright.Size{Width: 900, Height: 900}}))
	defer ctx.Close()
	p := web.Must(ctx.NewPage())
	p.SetDefaultTimeout(10000)
	var log web.Log
	p.OnPageError(func(err error) { log.Add(err.Error()) })
	p.OnConsole(func(m playwright.ConsoleMessage) {
		if m.Type() == "error" || strings.Contains(m.Text(), "panic") {
			log.Add(m.Text())
		}
	})
	defer func() {
		errs = log.Lines()
		if r := recover(); r != nil {
			errs = append(errs, fmt.Sprint(r))
		}
	}()
	web.Must(p.Goto(url))
	web.Must(p.WaitForSelector(ready, playwright.PageWaitForSelectorOptions{Timeout: playwright.Float(60000)}))
	p.WaitForTimeout(200)
	s(p, func(v ...any) { got = append(got, v) })
	return got, nil
}

// eval は、引数のないJSの式か関数の値を返す。
func eval(p playwright.Page, js string) any { return web.Must(p.Evaluate(js)) }

func click(p playwright.Page, selectors ...string) {
	for _, s := range selectors {
		web.Do(p.Click(s))
	}
}

func text(p playwright.Page, s string) string  { return web.Must(p.InnerText(s)) }
func html(p playwright.Page, s string) string  { return web.Must(p.InnerHTML(s)) }
func value(p playwright.Page, s string) string { return web.Must(p.InputValue(s)) }
func press(p playwright.Page, key string)      { web.Do(p.Keyboard().Press(key)) }

func decode(s string) (v any) {
	web.Do(json.Unmarshal([]byte(s), &v))
	return v
}

func entries(v any, out func(...any)) {
	m := v.(map[string]any)
	for _, k := range slices.Sorted(maps.Keys(m)) {
		out(k, m[k])
	}
}

func portal(p playwright.Page, out func(...any)) {
	click(p, "#open")
	out(html(p, "#modal"))
	out(eval(p, "document.getElementById('modal').parentNode.nodeName"))
	click(p, "#modal p")
	out(text(p, "#bubbled")) // ポータルの中のクリックは、Reactの親へ伝わる
	click(p, "#close")
	out(web.Must(p.Locator("#modal").Count()), text(p, "#bubbled"))
}

func title(p playwright.Page, out func(...any)) {
	out(web.Must(p.Title()))
	click(p, "#title")
	out(web.Must(p.Title()))
}

func events(p playwright.Page, out func(...any)) {
	pad, mouse := p.Locator("#pad"), p.Mouse()
	web.Do(pad.Hover())
	web.Do(mouse.Move(5, 5))
	web.Do(pad.Click(playwright.LocatorClickOptions{Modifiers: []playwright.KeyboardModifier{*playwright.KeyboardModifierShift}}))
	web.Do(pad.Dblclick())
	web.Do(pad.Click(playwright.LocatorClickOptions{Button: playwright.MouseButtonRight}))
	web.Do(pad.Tap())
	web.Do(pad.Hover())
	web.Do(mouse.Wheel(0, 3))
	web.Do(pad.Focus())
	press(p, "a")
	web.Do(p.Click("#key", playwright.PageClickOptions{Force: playwright.Bool(true)}))
	eval(p, "document.getElementById('pad').blur()")
	eval(p, `() => {
	  const pad = document.getElementById('pad'), data = new DataTransfer(); data.setData('text/plain', 'clip');
	  for (const t of ['copy', 'paste']) pad.dispatchEvent(new ClipboardEvent(t, { bubbles: true, clipboardData: data }));
	  for (const t of ['dragstart', 'drop']) pad.dispatchEvent(new DragEvent(t, { bubbles: true, clientX: 7 }));
	  pad.dispatchEvent(new AnimationEvent('animationend', { bubbles: true }));
	  pad.style.opacity = '0.5';
	  document.getElementById('scroller').scrollTop = 30;
	}`)
	p.WaitForTimeout(400)
	entries(decode(text(p, "#seen")), out)
}

func form(p playwright.Page, out func(...any)) {
	web.Do(p.Locator("#text").PressSequentially("abc"))
	out(value(p, "#text"))
	click(p, "#check", "#locked", "#radio-b")
	web.Must(p.SelectOption("#select", playwright.SelectOptionValues{Values: &[]string{"b"}}))
	web.Do(p.Fill("#area", "x\ny"))
	out(decode(text(p, "#values")))
	var checked []any
	for _, s := range []string{"#check", "#locked", "#radio-a", "#radio-b"} {
		checked = append(checked, web.Must(p.IsChecked(s)))
	}
	out(checked...)
	click(p, "#draft")
	out(text(p, "#sent"))
	web.Do(p.Focus("#text"))
	press(p, "Enter")
	out(text(p, "#sent"))
}

func list(p playwright.Page, out func(...any)) {
	click(p, "#reverse")
	out(html(p, "#list"))
	click(p, "#remove")
	out(html(p, "#list"))
	click(p, "#focus")
	out(eval(p, "document.activeElement.id"))
	press(p, "z")
	out(text(p, "#key"), value(p, "#focused"))
	eval(p, "document.activeElement.blur()")
	press(p, "Escape")
	out(text(p, "#key"))
}

func layout(p playwright.Page, out func(...any)) { entries(decode(text(p, "#layout")), out) }

func bridge(p playwright.Page, out func(...any)) {
	eval(p, `() => {
	  const node = document.createElement("link"), frame = document.body.appendChild(document.createElement("iframe"));
	  node._p = 1; frame.contentWindow.__x = 3;
	  document.__reactViewTransition = {};
	  window.page = { node, win: frame.contentWindow, running: document.__reactViewTransition, document, text: "日本語😀é" };
	  document.dispatchEvent(new Event("bridge"));
	}`)
	out(eval(p, `async () => {
	  const { page } = window, c = page.cyclic;
	  return [page.kept, page.fromScript, page.marked, page.frame, page.f === page.f2, page.f(), page.node._reactRetry(), document.__reactViewTransition,
	    page.error instanceof RangeError, page.error.message, c.self === c, c.list[0] === c, c.a, c.text, c.none, c.yes, c.half, await page.thenable];
	}`))
}

func todo(p playwright.Page, out func(...any)) {
	screen := func() any {
		return eval(p, "() => { const f = (n) => n.nodeType === 3 ? n.data : `<${n.nodeName} ${[...n.attributes].map((a) => a.name + '=' + a.value).sort().join(' ')}>${[...n.childNodes].map(f).join('')}</>`; return f(document.getElementById('root')); }")
	}
	out(screen())
	web.Do(p.Locator("#todo-text").PressSequentially("牛乳 & milk"))
	out(screen(), value(p, "#todo-text"))
	press(p, "Enter")
	out(screen(), value(p, "#todo-text"), eval(p, "document.activeElement.id"))
	web.Do(p.Locator("li input").Nth(3).Click())
	click(p, "#filter-done")
	out(screen(), web.Must(p.Locator("li input:checked").Count()))
	web.Do(p.Locator("li button").First().Click())
	click(p, "#filter-all")
	out(screen())
	click(p, "#nav-counter", "#inc", "#inc", "#dec")
	out(screen())
	click(p, "#nav-timer")
	p.WaitForTimeout(2300)
	out(text(p, "#sec"))
	click(p, "#timer")
	p.WaitForTimeout(1200)
	out(screen())
}
