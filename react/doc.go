//nolint:nocomment // doc comments, until go-rinlint can allow them: https://github.com/rin2yh/goreact/issues/70
/*
Package react is for writing components as Go functions. The real React, converted to Go, runs them, so what React's documentation says about behavior applies here too.

Show a component on the page with package browser, and write HTML tags with package tag.

# Comparing values

[Deps], [Memo] and context values are compared with the previous ones as follows: numbers and strings by content, pointers, slices, maps and functions by what they point to, and structs field by field.
*/
package react
