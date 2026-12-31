package e2e

import (
	"io"
	"net/http"

	"github.com/rin2yh/goreact/dev/e2e/web"
)

const markServed = `addEventListener("DOMContentLoaded", () => {
	const served = document.querySelectorAll("#root *");
	for (const e of served) e.fromServer = true;
	document.body.dataset.served = served.length;
	document.title = document.getElementById("hello").textContent;
});`

const allServedKept = `[...document.querySelectorAll("#root *")].filter((e) => e.fromServer).length === Number(document.body.dataset.served)`

func fetch(url string) string {
	res := web.Must(http.Get(url))
	defer res.Body.Close()
	return string(web.Must(io.ReadAll(res.Body)))
}
