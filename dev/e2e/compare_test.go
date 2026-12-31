package e2e

import (
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/rin2yh/goreact/dev/e2e/web"
)

func TestE2ECompare(t *testing.T) {
	defer failOnPanic(t)
	port := web.Must(web.Serve(http.FileServer(http.Dir(web.Must(web.Dev())))))
	browser := web.Must(web.Launch())
	defer browser.Close()
	compare := func(name string, s scenario, plain, converted, ready string) {
		t.Run(name, func(t *testing.T) {
			if web.Engine() == "webkit" && strings.HasSuffix(name, "/ime") {
				t.Skip("Playwright cannot compose text in WebKit")
			}
			var got [2][]any
			for i, file := range []string{plain, converted} {
				var errs []string
				got[i], errs = operate(browser, fmt.Sprintf("http://127.0.0.1:%d/e2e/dist/%s.html", port, file), ready, s)
				for _, e := range errs {
					t.Errorf("error in %s: %.300s", file, e)
				}
			}
			a, b := got[0], got[1]
			if len(a) == 0 {
				t.Error("no values to compare")
			}
			t.Logf("%d values", len(a))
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
	compare("todo", operateTodo, "todo-jsx", "todo-go", "#todo-text")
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
