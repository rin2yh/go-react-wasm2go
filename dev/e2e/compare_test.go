package e2e

import (
	"fmt"
	"net/http"
	"reflect"
	"testing"

	"github.com/rin2yh/goreact/dev/e2e/web"
)

func TestE2ECompare(t *testing.T) {
	defer failOnPanic(t)
	port := web.Must(web.Serve(http.FileServer(http.Dir(web.Must(web.Dev())))))
	browser := web.Must(web.Launch())
	defer browser.Close()
	compare := func(t *testing.T, s scenario, ready, story, plain string, converted ...string) {
		run := func(file string) []any {
			got, errs := operate(browser, fmt.Sprintf("http://127.0.0.1:%d/e2e/dist/%s.html#%s", port, file, story), ready, s)
			for _, e := range errs {
				t.Errorf("error in %s: %.300s", file, e)
			}
			return got
		}
		a := run(plain)
		if len(a) == 0 {
			t.Error("no values to compare")
		}
		t.Logf("%d values", len(a))
		for _, file := range converted {
			b := run(file)
			for i := range max(len(a), len(b)) {
				x, y := at(a, i), at(b, i)
				if !reflect.DeepEqual(x, y) {
					t.Errorf("%s: %v\n%s: %v", plain, x, file, y)
				}
			}
		}
	}
	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			if reason := s.skip[browser.BrowserType().Name()]; reason != "" {
				t.Skip(reason)
			}
			compare(t, s.run, "#root > *", s.name, "app-plain", "app-raw", "app-go")
		})
	}
	for _, app := range []struct {
		name, ready, plain, converted string
		run                           scenario
	}{
		{"todo", "#todo-text", "todo-jsx", "todo-go", operateTodo},
		{"features", "#wait", "features-plain", "features-go", operateFeatures},
	} {
		t.Run(app.name, func(t *testing.T) { compare(t, app.run, app.ready, "", app.plain, app.converted) })
	}
}

func at(l []any, i int) any {
	if i < len(l) {
		return l[i]
	}
	return "none"
}

func failOnPanic(t *testing.T) {
	if r := recover(); r != nil {
		t.Errorf("%v", r)
	}
}
