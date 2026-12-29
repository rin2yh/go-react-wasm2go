//go:build js && wasm

package browser

import (
	"strings"
	"syscall/js"

	"github.com/rin2yh/react-go/wasm2go-spa/go/spa"
)

// Reactが扱うイベントのうち、転送するもの。focusとblurは、バブルするfocusinとfocusoutで届く。
// mouseenterとmouseleaveは、Reactがmouseoverとmouseoutから作る。
const forwarded = `click dblclick auxclick contextmenu mousedown mouseup mousemove mouseover mouseout
pointerdown pointerup pointermove pointerover pointerout pointercancel gotpointercapture lostpointercapture
touchstart touchmove touchend touchcancel wheel scroll scrollend
keydown keyup keypress beforeinput input change invalid submit reset
compositionstart compositionupdate compositionend copy cut paste focusin focusout
drag dragstart dragend dragenter dragleave dragover drop
animationstart animationiteration animationend animationcancel transitionrun transitionstart transitionend transitioncancel
load error toggle beforetoggle close cancel`

// 種類ごとに読み取るプロパティ。
var (
	mouse = strings.Fields(`detail screenX screenY clientX clientY pageX pageY movementX movementY button buttons ctrlKey shiftKey altKey metaKey`)
	props = []struct {
		types string
		names []string
	}{
		{"click dblclick auxclick contextmenu mouse drag drop", mouse},
		{"pointer gotpointer lostpointer", append(strings.Fields(`pointerId width height pressure tiltX tiltY pointerType isPrimary`), mouse...)},
		{"wheel", append(strings.Fields(`deltaX deltaY deltaZ deltaMode`), mouse...)},
		{"key", strings.Fields(`key code location repeat isComposing charCode keyCode which ctrlKey shiftKey altKey metaKey`)},
		{"touch", strings.Fields(`ctrlKey shiftKey altKey metaKey`)},
		{"input beforeinput composition", strings.Fields(`data inputType isComposing`)},
		{"animation transition", strings.Fields(`animationName propertyName elapsedTime pseudoElement`)},
		{"toggle beforetoggle", strings.Fields(`oldState newState`)},
	}
)

// listen は、body直下へのポータルにも届くように、documentでイベントを受ける。
// scrollのようにバブルしないものも拾えるように、キャプチャで登録する。
func listen() {
	h := js.FuncOf(onEvent)
	for _, t := range strings.Fields(forwarded) {
		// Reactもこの3つはpassiveで登録する。
		passive := t == "wheel" || t == "touchstart" || t == "touchmove"
		doc.Call("addEventListener", t, h, map[string]any{"capture": true, "passive": passive})
	}
}

func id(v js.Value) int {
	if v.Type() != js.TypeObject {
		return 0
	}
	if r := v.Get("__rid"); r.Type() == js.TypeNumber {
		return r.Int()
	}
	return 0
}

// read はReactの管理下にある要素のイベントを読み取る。
func read(e js.Value) (spa.Event, bool) {
	t := e.Get("target")
	ev := spa.Event{Type: e.Get("type").String(), Target: id(t), Init: map[string]any{}}
	if ev.Target == 0 {
		return ev, false
	}
	ev.Bubbles, ev.Cancelable = e.Get("bubbles").Bool(), e.Get("cancelable").Bool()
	if v := t.Get("value"); v.Type() == js.TypeString {
		s := v.String()
		ev.Value = &s
	}
	if v := t.Get("checked"); v.Type() == js.TypeBoolean {
		b := v.Bool()
		ev.Checked = &b
	}
	ev.Related, ev.Submitter = id(e.Get("relatedTarget")), id(e.Get("submitter"))
	for _, p := range props {
		if !hasPrefix(ev.Type, p.types) {
			continue
		}
		for _, k := range p.names {
			switch v := e.Get(k); v.Type() {
			case js.TypeNumber:
				ev.Init[k] = v.Float()
			case js.TypeString:
				ev.Init[k] = v.String()
			case js.TypeBoolean:
				ev.Init[k] = v.Bool()
			}
		}
	}
	switch {
	case ev.Type == "scroll" || ev.Type == "scrollend":
		ev.Scroll = &[2]float64{t.Get("scrollTop").Float(), t.Get("scrollLeft").Float()}
	case ev.Type == "copy" || ev.Type == "cut" || ev.Type == "paste":
		s := e.Get("clipboardData").Call("getData", "text/plain").String()
		ev.Text = &s
	case strings.HasPrefix(ev.Type, "touch"):
		ev.Touches, ev.OnTarget, ev.Changed = touches(e.Get("touches")), touches(e.Get("targetTouches")), touches(e.Get("changedTouches"))
	}
	return ev, true
}

func hasPrefix(s, prefixes string) bool {
	for p := range strings.FieldsSeq(prefixes) {
		if strings.HasPrefix(s, p) {
			return true
		}
	}
	return false
}

func touches(l js.Value) []spa.Touch {
	out := make([]spa.Touch, l.Length())
	for i := range out {
		t := l.Index(i)
		f := func(k string) float64 { return t.Get(k).Float() }
		out[i] = spa.Touch{ID: t.Get("identifier").Int(), Target: id(t.Get("target")), ClientX: f("clientX"), ClientY: f("clientY"),
			PageX: f("pageX"), PageY: f("pageY"), ScreenX: f("screenX"), ScreenY: f("screenY")}
	}
	return out
}
