module github.com/rin2yh/goreact/site

go 1.27

require (
	github.com/mxschmitt/playwright-go v0.6401.0
	github.com/rin2yh/goreact v0.0.0
	github.com/rin2yh/goreact/dev/e2e v0.0.0
	github.com/yuin/goldmark v1.8.8
)

require (
	github.com/deckarep/golang-set/v2 v2.8.0 // indirect
	github.com/go-stack/stack v1.8.1 // indirect
)

replace github.com/rin2yh/goreact => ../

replace github.com/rin2yh/goreact/dev/e2e => ../dev/e2e
