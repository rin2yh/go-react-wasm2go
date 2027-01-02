//go:build js && wasm

package app

import (
	"fmt"
	"maps"
	"slices"

	"github.com/rin2yh/goreact/examples/playground/project"
	"github.com/rin2yh/goreact/react"
	"github.com/rin2yh/goreact/tag"
)

type catalog struct {
	examples  []project.Project
	toolchain project.Toolchain
}

type progress struct {
	status string
	log    string
	busy   bool
	runs   int
	page   string
}

func loadCatalog() (c catalog, err error) {
	if err = load("examples.json", &c.examples); err != nil {
		return c, err
	}
	if err = load("toolchain/index.json", &c.toolchain); err != nil {
		return c, err
	}
	if len(c.examples) == 0 {
		return c, fmt.Errorf("examples.json lists no example")
	}
	return c, nil
}

func firstFile(p project.Project) string {
	names := slices.Sorted(maps.Keys(p.Files))
	if len(names) == 0 {
		return ""
	}
	return names[0]
}

func show(b *builder, setState react.Setter[progress], t project.Toolchain, p project.Project) {
	if p.Server {
		setState.Set(progress{
			status: "Not run",
			log:    fmt.Sprintf("This example has a server written in Go, which the browser cannot run yet. Run it inside the repository:\n\n    go run ./examples/%s", p.Name),
		})
		return
	}
	plan, err := p.Plan(t)
	if err == nil {
		err = b.send(plan)
	}
	setState.Update(func(s progress) progress {
		if err != nil {
			return progress{status: "Build failed", log: err.Error(), runs: s.runs, page: s.page}
		}
		return progress{status: "Starting", busy: true, runs: s.runs, page: s.page}
	})
}

func renderTree(nodes []node, current string, open func(string)) []react.Node {
	var items []react.Node
	for _, n := range nodes {
		if n.children != nil {
			items = append(items, tag.Li(tag.LiProps{Key: n.path}, tag.Span(n.name+"/"), tag.Ul(renderTree(n.children, current, open))))
			continue
		}
		items = append(items, tag.Li(
			tag.LiProps{Key: n.path},
			tag.Button(tag.ButtonProps{Type: "button", AriaPressed: n.path == current, OnClick: func(*react.Event) { open(n.path) }}, n.name),
		))
	}
	return items
}

var Editor = react.Component(func(c *react.Ctx) react.Node {
	loaded, setLoaded := c.UseState(catalog{})
	p, setProject := c.UseState(project.Project{})
	file, setFile := c.UseState("")
	state, setState := c.UseState(progress{status: "Loading the examples", busy: true})
	worker := c.UseRef[*builder](nil)
	area := c.UseNodeRef()
	caret := c.UseRef(-1)

	open := func(p project.Project) {
		setProject.Set(p)
		setFile.Set(firstFile(p))
		setState.Set(progress{})
		show(worker.Current, setState, loaded.toolchain, p)
	}
	blocked := state.busy || p.Server
	run := func() { show(worker.Current, setState, loaded.toolchain, p) }

	c.UseEffect(func() func() {
		b := startBuilder(
			func(status string) {
				setState.Update(func(s progress) progress {
					if s.busy {
						s.status = status
					}
					return s
				})
			},
			func(r result) {
				setState.Update(func(s progress) progress {
					s.status, s.log, s.busy = "Build failed", r.log, false
					if r.ok {
						s.status = fmt.Sprintf("Built in %.1f s", r.seconds)
						s.runs++
						s.page = r.page
					}
					return s
				})
			},
		)
		worker.Current = b
		go func() {
			found, err := loadCatalog()
			if err != nil {
				setState.Set(progress{status: "Could not start", log: err.Error(), busy: true})
				return
			}
			first := found.examples[max(0, slices.IndexFunc(found.examples, func(p project.Project) bool { return !p.Server }))]
			setLoaded.Set(found)
			setProject.Set(first)
			setFile.Set(firstFile(first))
			setState.Set(progress{status: "Preparing the preview", busy: true})
			if err := b.prepare(); err != nil {
				setState.Set(progress{status: "Could not start", log: err.Error(), busy: true})
				return
			}
			show(b, setState, found.toolchain, first)
		}()
		return b.stop
	}, react.Deps{})

	c.UseLayoutEffect(func() func() {
		if caret.Current >= 0 {
			area.Node().Call("setSelectionRange", caret.Current, caret.Current)
			caret.Current = -1
		}
		return nil
	}, nil)

	edit := func(text string) {
		edited := p
		edited.Files = maps.Clone(p.Files)
		edited.Files[file] = text
		setProject.Set(edited)
	}

	var menu []react.Node
	for _, e := range loaded.examples {
		var files react.Node
		if e.Name == p.Name {
			files = tag.Ul(
				tag.UlProps{ID: "files", AriaLabel: "Files of " + p.Name},
				renderTree(groupFiles("", slices.Collect(maps.Keys(p.Files))), file, setFile.Set),
			)
		}
		menu = append(menu, tag.Li(
			tag.LiProps{Key: e.Name},
			tag.Button(
				tag.ButtonProps{
					Type:        "button",
					Disabled:    state.busy,
					AriaCurrent: e.Name == p.Name,
					AriaBusy:    state.busy && e.Name == p.Name,
					OnClick:     func(*react.Event) { open(e) },
				},
				e.Name,
			),
			files,
		))
	}
	var preview, log react.Node
	if state.runs > 0 {
		frame := tag.IframeProps{Key: state.runs, ID: "preview", Title: "Preview", SrcDoc: state.page}
		if state.page == "" {
			frame.Src = fmt.Sprintf("preview/index.html?run=%d", state.runs)
		}
		preview = tag.Iframe(frame)
	}
	if state.log != "" {
		log = tag.Pre(tag.PreProps{ID: "log"}, state.log)
	}
	return react.Fragment(
		tag.Header(
			tag.H1("goreact playground"),
			tag.Button(
				tag.ButtonProps{
					ID:       "run",
					Type:     "button",
					Disabled: blocked,
					AriaBusy: state.busy,
					OnClick:  func(*react.Event) { run() },
				},
				"Run",
			),
			tag.Output(tag.OutputProps{ID: "status", AriaLive: "polite"}, state.status),
		),
		tag.Main(
			tag.Nav(
				tag.NavProps{ID: "examples", AriaLabel: "Examples"},
				tag.H2("Examples"),
				tag.Ul(menu),
			),
			tag.Section(
				tag.SectionProps{ID: "editor"},
				tag.P(tag.PProps{ID: "path"}, file),
				tag.Textarea(tag.TextareaProps{
					ID:             "source",
					Ref:            area,
					AriaLabel:      file,
					ReadOnly:       file == "",
					Value:          p.Files[file],
					SpellCheck:     false,
					AutoCapitalize: "off",
					Attrs:          react.Props{"wrap": "off"},
					OnChange:       func(e *react.Event) { edit(e.Value()) },
					OnKeyDown: func(e *react.Event) {
						switch {
						case e.Key() == "Enter" && (e.Get("ctrlKey") == true || e.Get("metaKey") == true) && !blocked:
							e.PreventDefault()
							run()
						case e.Key() == "Tab" && e.Get("shiftKey") != true && file != "":
							e.PreventDefault()
							start, _ := e.Get("target", "selectionStart").(float64)
							end, _ := e.Get("target", "selectionEnd").(float64)
							caret.Current = int(start) + 1
							edit(replaceRange(p.Files[file], int(start), int(end), "\t"))
						}
					},
				}),
			),
			tag.Section(
				tag.SectionProps{ID: "result"},
				log,
				preview,
			),
		),
	)
})
