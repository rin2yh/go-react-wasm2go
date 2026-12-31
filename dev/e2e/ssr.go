package e2e

import (
	"io"
	"net/http"

	"github.com/rin2yh/goreact/dev/e2e/web"
)

const showServed = `addEventListener("DOMContentLoaded", () => { document.title = document.getElementById("hello").textContent; });`

func fetch(url string) string {
	res := web.Must(http.Get(url))
	defer res.Body.Close()
	return string(web.Must(io.ReadAll(res.Body)))
}
