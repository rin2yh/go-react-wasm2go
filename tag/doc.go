//nolint:nocomment // doc comments, until go-rinlint can allow them: https://github.com/rin2yh/goreact/issues/70
/*
Package tag has one function per HTML tag, such as Div and Button, that calls [react.CreateElement]. Use CreateElement itself for your own components, SVG and custom elements.

# Arguments

If the first argument is [react.Props] or the struct of a tag, such as [ButtonProps], it becomes the props, and everything else becomes children. When there are no props, leave them out, as in tag.Div("x").

# Structs for props

Every tag has a struct named after it, such as [ButtonProps] for Button. Its fields are the props that React's types (@types/react) allow on that tag, with the first letter in upper case: ClassName, OnClick, AriaLabel. The field for id is ID. The props shared by all tags are in the embedded [HTMLAttributes]. Write them directly:

	tag.ButtonProps{ClassName: "a", Type: "submit"}

A field left at "", false or nil is not passed. Fields where 0, false or "" means something, such as TabIndex, Checked, Value and Alt, are of type any, and only nil leaves them out. To pass "" or false in another field, use Attrs.

Key and Ref are React's key and ref. Attrs takes a [react.Props] for the names that have no field, such as data-*. A field wins over the same name in Attrs.

Event handlers are func(*react.Event). The handlers whose names end in Capture have no field.

A struct is slower to pass than react.Props: about 10 µs per element instead of 2. Use react.Props for rows rendered by the thousand.
*/
package tag
