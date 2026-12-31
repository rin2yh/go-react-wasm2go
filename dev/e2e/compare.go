package e2e

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/mxschmitt/playwright-go"

	"github.com/rin2yh/goreact/dev/e2e/web"
)

type scenario func(p playwright.Page, out func(...any))

var scenarios = []struct {
	name string
	run  scenario
	skip map[string]string
}{
	{name: "portal", run: operatePortal},
	{name: "title", run: operateTitle},
	{name: "events", run: operateEvents},
	{name: "form", run: operateForm},
	{name: "list", run: operateList},
	{name: "layout", run: operateLayout},
	{name: "bridge", run: operateBridge},
	{name: "deep", run: operateDeep},
	{name: "ime", run: operateIme, skip: map[string]string{"webkit": "Playwright cannot compose text in WebKit"}},
	{name: "media", run: operateMedia},
}

func operate(browser playwright.Browser, url, ready string, s scenario) (got []any, errs []string) {
	ctx := web.Must(browser.NewContext(playwright.BrowserNewContextOptions{HasTouch: playwright.Bool(true), Viewport: &playwright.Size{Width: 900, Height: 900}}))
	defer ctx.Close()
	p := web.Must(ctx.NewPage())
	p.SetDefaultTimeout(10000)
	log := watch(p, func(m playwright.ConsoleMessage) bool {
		return m.Type() == "error" || strings.Contains(m.Text(), "panic")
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

func watch(p playwright.Page, wanted func(playwright.ConsoleMessage) bool) *web.Log {
	log := &web.Log{}
	p.OnPageError(func(err error) { log.Add(err.Error()) })
	p.OnConsole(func(m playwright.ConsoleMessage) {
		if wanted(m) {
			log.Add(m.Text())
		}
	})
	return log
}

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

func reportEntries(v any, out func(...any)) {
	m := v.(map[string]any)
	for _, k := range slices.Sorted(maps.Keys(m)) {
		out(k, m[k])
	}
}

func operatePortal(p playwright.Page, out func(...any)) {
	click(p, "#open")
	out(html(p, "#modal"))
	out(eval(p, "document.getElementById('modal').parentNode.nodeName"))
	click(p, "#modal p")
	out(text(p, "#bubbled"))
	click(p, "#close")
	out(web.Must(p.Locator("#modal").Count()), text(p, "#bubbled"))
}

func operateTitle(p playwright.Page, out func(...any)) {
	out(web.Must(p.Title()))
	click(p, "#title")
	out(web.Must(p.Title()))
}

func operateEvents(p playwright.Page, out func(...any)) {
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
	reportEntries(decode(text(p, "#seen")), out)
}

func operateForm(p playwright.Page, out func(...any)) {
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

func operateList(p playwright.Page, out func(...any)) {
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

const tooDeep = "RangeError: Maximum call stack size exceeded"

var nativeTooDeep = strings.NewReplacer("InternalError: too much recursion", tooDeep, tooDeep+".", tooDeep)

func operateDeep(p playwright.Page, out func(...any)) {
	for range 3 {
		click(p, "#deep")
	}
	out(decode(nativeTooDeep.Replace(text(p, "#deepest"))))
}

func operateIme(p playwright.Page, out func(...any)) {
	m := newIme(p)
	defer m.close()
	step := func(input func(string), texts ...string) {
		for _, s := range texts {
			input(s)
			p.WaitForTimeout(50)
			out(s, eval(p, "[document.activeElement.value, document.activeElement.selectionStart]"))
		}
	}
	for _, id := range []string{"#ime-plain", "#ime-upper", "#ime-area"} {
		web.Do(p.Focus(id))
		step(m.compose, "ｎ", "に", "にｈ", "にほ", "にほん", "日本")
		step(m.commit, "日本")
		step(m.compose, "ｇ", "ご", "語")
		step(m.commit, "語")
		press(p, "ArrowLeft")
		step(m.compose, "ｋ", "か", "")
		step(m.compose, "ｎ", "の")
		step(m.commit, "の")
		press(p, "a")
	}
	out(decode(text(p, "#ime-log")))
}

func operateMedia(p playwright.Page, out func(...any)) {
	for _, tag := range []string{"audio", "video"} {
		wait := func(event string) {
			web.Must(p.WaitForFunction("([id, event]) => event in JSON.parse(document.getElementById(id).textContent)", []any{tag + "-seen", event}))
		}
		wait("canplaythrough")
		for _, step := range []struct{ action, event string }{
			{"mute", "volumechange"},
			{"quiet", "volumechange"},
			{"slow", "ratechange"},
			{"seek", "seeked"},
			{"play", "playing"},
			{"pause", "pause"},
			{"tail", "seeked"},
			{"play", "ended"},
			{"break", "error"},
		} {
			click(p, "#"+tag+"-"+step.action)
			wait(step.event)
		}
		reportEntries(decode(text(p, "#"+tag+"-seen")), out)
	}
}

func operateLayout(p playwright.Page, out func(...any)) {
	reportEntries(decode(text(p, "#layout")), out)
}

func operateBridge(p playwright.Page, out func(...any)) {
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

func operateTodo(p playwright.Page, out func(...any)) {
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
