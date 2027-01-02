package p322

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p321"
	"math"
	"unsafe"
)

func Fn113(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var i, b, j, k, l, c, d, n, o, p, q int32
	var r float64
	var e, f, g, h, s, t, u, v, w, x, y, z, A int64
	i = m.G0
	b = i - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(j-(b+128)) < 131073 {
		goto a
	}
	Fn8678(m, b+128)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = Fn10114(m, l1, 1)
	a = m.M
	d = l + c
	r = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = r
	e = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(e)
	if uint32(base.I32_wrap_i64(e)) < 3 {
		goto c
	}
	Fn10056(m, c)
	a = m.M
c:
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	o = Fn10113(m, n+398, c)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(o)
	f = 6
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	g = 4681438486337683456
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	s = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	Fn9183(m, b+80, b+64, b+48, b+32, 583502620)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q == 0 {
		goto d
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	Fn10004(m, l0, b+16, b)
	a = m.M
e:
	m.G0 = b + 2176
	return
b:
	return
d:
	z = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	goto e
}
func Fn318(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var i, b, j, k, l, n, d, o, p, c, q int32
	var r, e, f float64
	var g, s, t, u, h, v, w, x, y, z, A, B, C int64
	i = m.G0
	b = i - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(j-(b+128)) < 131073 {
		goto a
	}
	Fn8678(m, b+128)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	d = n + l1
	r = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = r
	g = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	t = *(*int64)(unsafe.Add(a, uint32(l4)))
	u = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	Fn9906(m, b+80, b+64, b+48)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if 1 < uint64(h+-1) {
		goto d
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+80))
	f = float64(0)
	c = base.F64_gt(e, f) | base.F64_lt(e, f)
c:
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_s(c)
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q == 0 {
		goto e
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2176
	return
b:
	return
d:
	if h == 0 {
		c = l
		goto c
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	p = Fn10003(m, b+32)
	a = m.M
	c = p
	goto c
e:
	B = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	goto f
}
func Fn357(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var h, a, i, j, d, c, k, l, e, n, o, p int32
	var q, r float64
	var f, s, g, t, u, v, w, x, y, z, A, B, C, D int64
	h = m.G0
	a = h - 2240
	m.G0 = a
	if 33030144 <= uint32(a+192) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(i-(a+192)) < 131073 {
		goto b
	}
	Fn8678(m, a+192)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	c = d + l1
	q = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+176)) = q
	f = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = f
	s = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = s
	Fn10155(m, a+160, a+96, 245448, 3313032, 1)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)))
	e = d + l
	r = *(*float64)(unsafe.Add(b, uint32(e)+136))
	*(*float64)(unsafe.Add(b, uint32(a)+144)) = r
	g = int64(*(*uint8)(unsafe.Add(b, uint32(e)+144)))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = g
	t = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = t
	Fn10157(m, a+128, a+80, 242592, 3313104)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = z
	A = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = A
	B = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = B
	Fn9876(m, a+112, a+64, a+48, a+32, a+16)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a))) = D
	Fn10015(m, a)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn376(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, b, n, o, c, f, d, p, q, g, r, h, s, t, u, i int32
	var v, w int32
	var x, y float64
	var e, j, z, k, A, B, C, D, E, F int64
	l = m.G0
	b = l - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(n-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	f = Fn10114(m, l2, 1)
	a = m.M
	d = c + f
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(c+p)))
	g = c + q
	x = *(*float64)(unsafe.Add(a, uint32(g)+2952))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = x
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	j = int64(*(*uint8)(unsafe.Add(a, uint32(g)+2960)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	z = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	Fn9881(m, b+96, b+48, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+96))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = y
	k = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto c
	}
	Fn10056(m, f)
	a = m.M
c:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = Fn10113(m, t+4611, f)
	a = m.M
	i = c + h
	v = 6
	*(*uint8)(unsafe.Add(a, uint32(i)+32)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = base.F64_convert_i32_u(u)
	Fn10056(m, h)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w == s {
		goto d
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
e:
	m.G0 = b + 2160
	return
b:
	return
d:
	E = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto e
}
func Fn428(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, b, n, o, c, f, d, p, q, g, r, h, s, t, u, i int32
	var v, w int32
	var x, y float64
	var e, j, z, k, A, B, C, D, E, F int64
	l = m.G0
	b = l - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(n-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	f = Fn10114(m, l2, 1)
	a = m.M
	d = c + f
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(c+p)))
	g = c + q
	x = *(*float64)(unsafe.Add(a, uint32(g)+2952))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = x
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	j = int64(*(*uint8)(unsafe.Add(a, uint32(g)+2960)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	z = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	Fn9881(m, b+96, b+48, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+96))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = y
	k = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto c
	}
	Fn10056(m, f)
	a = m.M
c:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = Fn10113(m, t+4148, f)
	a = m.M
	i = c + h
	v = 6
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = base.F64_convert_i32_u(u)
	Fn10056(m, h)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w == s {
		goto d
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
e:
	m.G0 = b + 2160
	return
b:
	return
d:
	E = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto e
}
func Fn535(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, b, n, o, c, f, d, p, q, g, r, h, s, t, u, i int32
	var v, w int32
	var x, y float64
	var e, j, z, k, A, B, C, D, E, F int64
	l = m.G0
	b = l - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(n-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	f = Fn10114(m, l2, 1)
	a = m.M
	d = c + f
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(c+p)))
	g = c + q
	x = *(*float64)(unsafe.Add(a, uint32(g)+3288))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = x
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	j = int64(*(*uint8)(unsafe.Add(a, uint32(g)+3296)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	z = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	Fn9881(m, b+96, b+48, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+96))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = y
	k = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto c
	}
	Fn10056(m, f)
	a = m.M
c:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = Fn10113(m, t+4374, f)
	a = m.M
	i = c + h
	v = 6
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = base.F64_convert_i32_u(u)
	Fn10056(m, h)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w == s {
		goto d
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
e:
	m.G0 = b + 2160
	return
b:
	return
d:
	E = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto e
}
func Fn583(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, b, p, q, r, s, f, d, c, t, u, v int32
	var g, h, i, j, e, k, l, n, w int64
	var x, y, z float64
	o = m.G0
	b = o - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(p-(b+96)) < 131073 {
		goto a
	}
	Fn8678(m, b+96)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
a:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	f = 3
	d = Fn10114(m, r, f)
	a = m.M
	c = s + d
	x = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = x
	h = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(h)
	if uint32(base.I32_wrap_i64(h)) < uint32(f) {
		goto c
	}
	Fn10056(m, d)
	a = m.M
c:
	y = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = y
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(i)
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto d
	}
	Fn10056(m, d)
	a = m.M
d:
	z = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = z
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(j)
	if uint32(base.I32_wrap_i64(j)) < 3 {
		goto e
	}
	Fn10056(m, d)
	a = m.M
e:
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = Fn10113(m, t+4852, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(u)
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	k = 4680772182291251200
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	n = 7
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	w = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	Fn8718(m, l0, b+32, b+16, b)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		m.G0 = b + 2144
		return
	}
b:
	return
}
func Fn587(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, q, r, h, c, d, s, e, g, t, i, j, k, u, l int32
	var v int32
	var n, w, x, y, z, A, f, B, C int64
	var D, o float64
	p = m.G0
	b = p - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(q-(b+48)) < 131073 {
		goto b
	}
	Fn8678(m, b+48)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	h = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	D = *(*float64)(unsafe.Add(a, uint32(l1)))
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if w == 7 {
		goto f
	}
	d = h
g:
	if d == 0 {
		e = h
		goto h
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = s
h:
	if e == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[3])))
	if int32(uint32(g)>>16) != e {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	i = c + t
	j = g & 65535
	k = j << 3
	x = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	l = i + k + g&65528 + 8
	f = x
i:
	if f == 0 {
		goto d
	}
	o = *(*float64)(unsafe.Add(a, uint32(l)))
	if f != 7 {
		goto j
	}
	if base.I32_trunc_sat_f64_u(o) == 0 {
		goto d
	}
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*float64)(unsafe.Add(a, uint32(l0))) = o
e:
	m.G0 = b + 2096
	return
a:
	return
f:
	d = base.I32_trunc_sat_f64_u(D)
	goto g
c:
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	Fn9162(m, b+32, b+16, 720872, 5477280)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+40))
	l = b + 32
	f = A
	goto i
d:
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	Fn9896(m, l0, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn651(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var g, a, h, i, j, c, k, l, n int32
	var o, p float64
	var d, e, f, q, r, s, t, u, v, w, x, y, z int64
	g = m.G0
	a = g - 2240
	m.G0 = a
	if 33030144 <= uint32(a+192) {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(h-(a+192)) < 131073 {
		goto b
	}
	Fn8678(m, a+192)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(b, _consts[0]))
	c = j + l1
	o = *(*float64)(unsafe.Add(b, uint32(c)+248))
	*(*float64)(unsafe.Add(b, uint32(a)+176)) = o
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = d
	p = *(*float64)(unsafe.Add(b, uint32(c)+uint32(_consts[4])))
	e = int64(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[5]))))
	f = int64(*(*uint8)(unsafe.Add(b, uint32(c)+256)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = e
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = q
	r = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	s = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	t = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = r
	Fn9876(m, a+144, a+96, a+80, a+64, a+48)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = v
	Fn10157(m, a+128, a+32, 593888, 6129528)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a))) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = z
	Fn9886(m, l0, a+16, a)
	b = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = a + 2240
		return
	}
a:
	return
}
func Fn663(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var d, a, e, f, g, h, i, j, k int32
	var l, n, o, p, q, r, s, t, u, v, w, x, y, z, A, B int64
	var c int64
	d = m.G0
	a = d - 2256
	m.G0 = a
	if 33030144 <= uint32(a+208) {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(e-(a+208)) < 131073 {
		goto b
	}
	Fn8678(m, a+208)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
b:
	l = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = l
	n = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = n
	Fn10157(m, a+192, a+112, 268120, 3707808)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = p
	Fn10157(m, a+176, a+96, 433096, 3707880)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = t
	Fn9881(m, a+160, a+80, a+64)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = v
	Fn10157(m, a+144, a+48, 433072, 3707952)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = z
	A = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = A
	B = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = B
	Fn9870(m, a+128, a+32, a+16, a)
	b = m.M
	k = m.ExcPending
	if k == 0 {
		c = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
		*(*int64)(unsafe.Add(b, uint32(l0))) = c
		m.G0 = a + 2256
		return
	}
a:
	return
}
func Fn674(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, b, n, o, c, f, d, p, q, g, r, h, s, t, u, i int32
	var v, w int32
	var x, y float64
	var e, j, z, k, A, B, C, D, E, F int64
	l = m.G0
	b = l - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(n-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	f = Fn10114(m, l2, 1)
	a = m.M
	d = c + f
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(c+p)))
	g = c + q
	x = *(*float64)(unsafe.Add(a, uint32(g)+3640))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = x
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	j = int64(*(*uint8)(unsafe.Add(a, uint32(g)+3648)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	z = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	Fn9881(m, b+96, b+48, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+96))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = y
	k = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto c
	}
	Fn10056(m, f)
	a = m.M
c:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = Fn10113(m, t+4698, f)
	a = m.M
	i = c + h
	v = 6
	*(*uint8)(unsafe.Add(a, uint32(i)+48)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = base.F64_convert_i32_u(u)
	Fn10056(m, h)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w == s {
		goto d
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
e:
	m.G0 = b + 2160
	return
b:
	return
d:
	E = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto e
}
func Fn725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, b, n, o, c, f, d, p, q, g, r, h, s, t, u, i int32
	var v, w int32
	var x, y float64
	var e, j, z, k, A, B, C, D, E, F int64
	l = m.G0
	b = l - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(n-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	f = Fn10114(m, l2, 1)
	a = m.M
	d = c + f
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(c+p)))
	g = c + q
	x = *(*float64)(unsafe.Add(a, uint32(g)+1560))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = x
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	j = int64(*(*uint8)(unsafe.Add(a, uint32(g)+1568)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	z = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	Fn9881(m, b+96, b+48, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+96))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = y
	k = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto c
	}
	Fn10056(m, f)
	a = m.M
c:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = Fn10113(m, t+4807, f)
	a = m.M
	i = c + h
	v = 6
	*(*uint8)(unsafe.Add(a, uint32(i)+112)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(i)+104)) = base.F64_convert_i32_u(u)
	Fn10056(m, h)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w == s {
		goto d
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
e:
	m.G0 = b + 2160
	return
b:
	return
d:
	E = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto e
}
func Fn813(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, b, n, o, c, f, d, p, q, g, r, h, s, t, u, i int32
	var v, w int32
	var x, y float64
	var e, j, z, k, A, B, C, D, E, F int64
	l = m.G0
	b = l - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(n-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	f = Fn10114(m, l2, 1)
	a = m.M
	d = c + f
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(c+p)))
	g = c + q
	x = *(*float64)(unsafe.Add(a, uint32(g)+2952))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = x
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	j = int64(*(*uint8)(unsafe.Add(a, uint32(g)+2960)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	z = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	Fn9881(m, b+96, b+48, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+96))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = y
	k = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto c
	}
	Fn10056(m, f)
	a = m.M
c:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = Fn10113(m, t+4579, f)
	a = m.M
	i = c + h
	v = 6
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = base.F64_convert_i32_u(u)
	Fn10056(m, h)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w == s {
		goto d
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
e:
	m.G0 = b + 2160
	return
b:
	return
d:
	E = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto e
}
func Fn1021(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, k, e, l, n int32
	var f, c, o, p, q, r, s, t, u, d, v, w, x, y, z, A int64
	var B float64
	g = m.G0
	b = g - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+176)) < 131073 {
		goto b
	}
	Fn8678(m, b+176)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j != 6 {
		goto c
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	e = k + l1
	o = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = o
	B = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = B
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	r = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	Fn9876(m, b+144, b+96, b+80, b+64, b+48)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
d:
	m.G0 = b + 2224
	return
a:
	return
c:
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	goto d
}
func Fn1113(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, b, n, o, c, f, d, p, q, g, r, h, s, t, u, i int32
	var v, w int32
	var x, y float64
	var e, j, z, k, A, B, C, D, E, F int64
	l = m.G0
	b = l - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(n-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	f = Fn10114(m, l2, 1)
	a = m.M
	d = c + f
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(c+p)))
	g = c + q
	x = *(*float64)(unsafe.Add(a, uint32(g)+2952))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = x
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	j = int64(*(*uint8)(unsafe.Add(a, uint32(g)+2960)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	z = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	Fn9881(m, b+96, b+48, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+96))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = y
	k = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto c
	}
	Fn10056(m, f)
	a = m.M
c:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = Fn10113(m, t+4447, f)
	a = m.M
	i = c + h
	v = 6
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = base.F64_convert_i32_u(u)
	Fn10056(m, h)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w == s {
		goto d
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
e:
	m.G0 = b + 2160
	return
b:
	return
d:
	E = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto e
}
func Fn1142(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, d, k, l, n int32
	var o float64
	var e, p, c, f, q, r, s, t, u, v, w, x, y, z int64
	g = m.G0
	b = g - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+192)) < 131073 {
		goto b
	}
	Fn8678(m, b+192)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	d = j + l1
	o = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = o
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	p = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = p
	Fn10157(m, b+160, b+96, 6328, 2904144)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	f = 2
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	q = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	t = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	Fn9876(m, b+144, b+80, b+64, b+48, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto c
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2240
	return
a:
	return
c:
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	goto d
}
func Fn1163(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var g, a, h, i, j, k, c, l, n int32
	var d, e, o, p, q, r, s, t, u, v, w, x, y int64
	var z, f float64
	g = m.G0
	a = g - 2208
	m.G0 = a
	if 33030144 <= uint32(a+144) {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(h-(a+144)) < 131073 {
		goto b
	}
	Fn8678(m, a+144)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = 4625196817309499392
	e = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = e
	o = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if o != e {
		goto c
	}
	z = *(*float64)(unsafe.Add(b, uint32(l1)))
	c = base.F64_lt(z, float64(16))
d:
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = 4625196817309499392
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = 1
	if c != 0 {
		goto e
	}
	f = float64(0)
f:
	*(*float64)(unsafe.Add(b, uint32(a)+128)) = f
	t = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = 4625196817309499392
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = 1
	Fn9904(m, a+112, a+48, a+32)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a))) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = y
	Fn9558(m, l0, a+16, a)
	b = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = a + 2208
		return
	}
a:
	return
c:
	p = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = p
	q = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = s
	j = Fn10149(m, a+80, a+64)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = base.B2i32(j == -1)
	goto d
e:
	f = float64(3016)
	goto f
}
func Fn1345(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var e, a, f, g, h, i, j, k int32
	var c, d, l, n, o, p, q, r, s, t, u, v, w, x, y, z int64
	e = m.G0
	a = e - 2224
	m.G0 = a
	if 33030144 <= uint32(a+176) {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(f-(a+176)) < 131073 {
		goto b
	}
	Fn8678(m, a+176)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	c = 4683747185878106112
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	d = 195
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = d
	l = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = l
	n = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	Fn9900(m, a+160, a+96, a+80)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = p
	Fn10157(m, a+144, a+64, 453800, 4041744)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = t
	Fn9881(m, a+128, a+48, a+32)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if k == 0 {
		goto c
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = v
	w = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = w
	x = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = x
	Fn10004(m, l0, a+16, a)
	b = m.M
d:
	m.G0 = a + 2224
	return
a:
	return
c:
	y = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(l0))) = z
	goto d
}
func Fn1495(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, p, q, g, c, d, r, e, f, s, h, i, j, t, u int32
	var v int32
	var k, w, x, y, z, l, n, A, B int64
	var C, D float64
	o = m.G0
	b = o - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(p-(b+96)) < 131073 {
		goto b
	}
	Fn8678(m, b+96)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	C = *(*float64)(unsafe.Add(a, uint32(l2)))
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if w == 7 {
		goto e
	}
	d = g
f:
	if d == 0 {
		e = g
		goto g
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = r
g:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[6])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + s
	i = f & 65535
	j = i << 3
	x = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	D = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = D
d:
	l = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	Fn10157(m, b+64, b+16, 97528, 3485976)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	Fn1479(m, l0, b)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		m.G0 = b + 2144
		return
	}
a:
	return
e:
	d = base.I32_trunc_sat_f64_u(C)
	goto f
c:
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9162(m, b+48, b+32, 245536, 3485904)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1517(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, r, s, g, c, h, d, t, e, f, u, i, j, k, v int32
	var w int32
	var l, x, y, z, n, o, A, B int64
	var p, C float64
	q = m.G0
	b = q - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(r-(b+96)) < 131073 {
		goto a
	}
	Fn8678(m, b+96)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
a:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	h = c + l1
	l = int64(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	p = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = p
	if l == 7 {
		goto e
	}
	d = g
f:
	if d == 0 {
		e = g
		goto g
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = t
g:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[7])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	i = c + u
	j = f & 65535
	k = j << 3
	x = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	C = *(*float64)(unsafe.Add(a, uint32(i+k+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = C
d:
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	A = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn9881(m, l0, b+16, b)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		m.G0 = b + 2144
		return
	}
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(p)
	goto f
c:
	y = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9162(m, b+48, b+32, 269568, 3581808)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn1532(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, j, c, k, l, n, o, d int32
	var p, q, r, s float64
	var e, t, u, v, f, w, x, y, z, A, B, C, D, E, F, G int64
	g = m.G0
	b = g - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+160)) < 131073 {
		goto c
	}
	Fn8678(m, b+160)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
c:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	c = j + l1
	p = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = p
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	t = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	Fn9878(m, b+128, b+80, b+64)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	q = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = q
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	w = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	Fn9878(m, b+96, b+48, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if z != 1 {
		goto d
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+104))
	if A != 1 {
		goto d
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+128))
	s = *(*float64)(unsafe.Add(a, uint32(b)+96))
	if base.F64_lt(r, s) == 0 {
		goto b
	}
	d = l2
e:
	F = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	m.G0 = b + 2208
	return
a:
	return
b:
	d = l3
	goto e
d:
	B = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	n = Fn10149(m, b+16, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		d = l2
		goto e
	}
	goto b
	goto b
}
func Fn1554(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, d, e, c, l, f, n, o, p int32
	var q, r float64
	var s, g, t, u, v, w, x, y, z, A, B, h int64
	i = m.G0
	b = i - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(j-(b+128)) < 131073 {
		goto a
	}
	Fn8678(m, b+128)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	q = *(*float64)(unsafe.Add(a, uint32(l3)))
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	d = 3
	Fn9120(m, b+112, d)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	r = *(*float64)(unsafe.Add(a, uint32(b)+112))
	c = e + base.I32_trunc_sat_f64_u(r)
	l = 514
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(l)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(s)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = q
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(d)
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[8])))
	if f != 0 {
		goto c
	}
	n = Fn10115(m, 243416)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(n)
	g = 72
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	t = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	Fn9394(m, b+80, b+64, 2201280, b+48)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
d:
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn9304(m, b+80, b+32, b+16, b)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		h = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
		*(*int64)(unsafe.Add(a, uint32(l0))) = h
		m.G0 = b + 2176
		return
	}
b:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(f)
	goto d
}
func Fn1563(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, r, s, g, c, h, d, t, e, f, u, i, j, k, v int32
	var w int32
	var l, x, y, z, n, o, A, B int64
	var p, C float64
	q = m.G0
	b = q - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(r-(b+96)) < 131073 {
		goto a
	}
	Fn8678(m, b+96)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
a:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	h = c + l1
	l = int64(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	p = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = p
	if l == 7 {
		goto e
	}
	d = g
f:
	if d == 0 {
		e = g
		goto g
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = t
g:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[9])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	i = c + u
	j = f & 65535
	k = j << 3
	x = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	C = *(*float64)(unsafe.Add(a, uint32(i+k+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = C
d:
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	A = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn9881(m, l0, b+16, b)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		m.G0 = b + 2144
		return
	}
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(p)
	goto f
c:
	y = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9162(m, b+48, b+32, 279880, 3582096)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn1635(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, f, l, c, n, o int32
	var p, q float64
	var d, g, h, r, s, t, u, e, v, w, x, y int64
	i = m.G0
	b = i - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(j-(b+192)) < 131073 {
		goto a
	}
	Fn8678(m, b+192)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	l = *(*int32)(unsafe.Add(a, uint32(f+l1)))
	c = f + l
	p = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = p
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	q = *(*float64)(unsafe.Add(a, uint32(c)+1576))
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1584)))
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	u = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	Fn9876(m, b+144, b+96, b+80, b+64, b+48)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		m.G0 = b + 2240
		return
	}
b:
	return
}
func Fn1679(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, b, n, o, e, c, p, f, q int32
	var g, h, i, j, d, r, s, t, u, v, w, k int64
	var x, y, z, A float64
	l = m.G0
	b = l - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(n-(b+192)) < 131073 {
		goto a
	}
	Fn8678(m, b+192)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	c = e + l1
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	x = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = x
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	y = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = y
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	z = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = z
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	f = e + p
	j = int64(*(*uint8)(unsafe.Add(a, uint32(f)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	A = *(*float64)(unsafe.Add(a, uint32(f)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = A
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	r = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	s = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	t = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	w = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	Fn9924(m, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		k = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
		*(*int64)(unsafe.Add(a, uint32(l0))) = k
		m.G0 = b + 2240
		return
	}
b:
	return
}
func Fn1737(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, b, i, j, k, c, l, n int32
	var o, p float64
	var d, e, f, q, r, s, t, u, v, w, x, y, z, g int64
	h = m.G0
	b = h - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(i-(b+192)) < 131073 {
		goto a
	}
	Fn8678(m, b+192)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	c = k + l1
	o = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = o
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	p = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[10])))
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[11]))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	t = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	Fn9876(m, b+144, b+96, b+80, b+64, b+48)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	Fn9901(m, b+112, b+32, b+16, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		g = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
		*(*int64)(unsafe.Add(a, uint32(l0))) = g
		m.G0 = b + 2240
		return
	}
b:
	return
}
func Fn1752(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, r, s, g, c, h, d, t, e, f, u, i, j, k, v int32
	var w int32
	var l, x, y, z, n, o, A, B int64
	var p, C float64
	q = m.G0
	b = q - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(r-(b+96)) < 131073 {
		goto a
	}
	Fn8678(m, b+96)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
a:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	h = c + l1
	l = int64(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	p = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = p
	if l == 7 {
		goto e
	}
	d = g
f:
	if d == 0 {
		e = g
		goto g
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = t
g:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[12])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	i = c + u
	j = f & 65535
	k = j << 3
	x = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	C = *(*float64)(unsafe.Add(a, uint32(i+k+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = C
d:
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	A = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn9881(m, l0, b+16, b)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		m.G0 = b + 2144
		return
	}
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(p)
	goto f
c:
	y = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9162(m, b+48, b+32, 308680, 3618312)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn1790(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, p, e, c, d, q, f, r, s, t, u, v int32
	var g, h, i, w, x, y, j, k, z, A, B, l int64
	var C, D, E float64
	n = m.G0
	b = n - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(o-(b+128)) < 131073 {
		goto b
	}
	Fn8678(m, b+128)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	c = Fn10114(m, l1, 1)
	a = m.M
	d = e + c
	C = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = C
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(h)
	if uint32(base.I32_wrap_i64(h)) < 3 {
		goto d
	}
	Fn10056(m, c)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	f = e + q
	D = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = D
	i = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	w = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	Fn9878(m, b+96, b+48, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+104))
	if j == 0 {
		goto e
	}
	if j != 7 {
		goto c
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+96))
	if base.I32_trunc_sat_f64_u(E) != 0 {
		goto c
	}
e:
	Fn10017(m, 42, 97192)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = Fn10113(m, t+459, c)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(u)
	k = 6
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	z = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	Fn9892(m, b+64, b+16, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	m.G0 = b + 2176
	return
}
func Fn1863(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, r, s, g, c, h, d, t, e, f, u, i, j, k, v int32
	var w int32
	var l, x, y, z, n, o, A, B int64
	var p, C float64
	q = m.G0
	b = q - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(r-(b+96)) < 131073 {
		goto a
	}
	Fn8678(m, b+96)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
a:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	h = c + l1
	l = int64(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	p = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = p
	if l == 7 {
		goto e
	}
	d = g
f:
	if d == 0 {
		e = g
		goto g
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = t
g:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[13])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	i = c + u
	j = f & 65535
	k = j << 3
	x = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	C = *(*float64)(unsafe.Add(a, uint32(i+k+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = C
d:
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	A = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn9881(m, l0, b+16, b)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		m.G0 = b + 2144
		return
	}
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(p)
	goto f
c:
	y = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9162(m, b+48, b+32, 293824, 3417720)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn1896(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, p, g, c, d, q, e, f, r, h, i, j, s, t int32
	var u, v float64
	var w, x, y, z, k, l, A, B, C, D int64
	n = m.G0
	b = n - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(o-(b+96)) < 131073 {
		goto a
	}
	Fn8678(m, b+96)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
a:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	u = *(*float64)(unsafe.Add(a, uint32(l1)))
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if w == 7 {
		goto e
	}
	d = g
f:
	if d == 0 {
		e = g
		goto g
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = q
g:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[14])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + r
	i = f & 65535
	j = i << 3
	x = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	v = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = v
d:
	k = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		m.G0 = b + 2144
		return
	}
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(u)
	goto f
c:
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	Fn9162(m, b+64, b+48, 244096, 2960736)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn1912(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, b, s, t, h, c, i, f, d, u, e, g, v, j, k, l int32
	var n, w, x int32
	var o, y float64
	var p, z, A, B, C, q int64
	r = m.G0
	b = r - 2112
	m.G0 = b
	if 33030144 <= uint32(b+32) {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(s-(b+32)) < 131073 {
		goto c
	}
	Fn8678(m, b+32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	h = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	i = c + l1
	f = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if f == h {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = base.I64_extend_i32_u(f)
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = o
	if f == 7 {
		goto f
	}
	d = 0
g:
	if d == 0 {
		e = h
		goto h
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = u
h:
	if e == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[15])))
	if int32(uint32(g)>>16) != e {
		goto d
	}
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	v = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	j = c + v
	k = g & 65535
	l = 3
	n = k << (uint(l) % 32)
	y = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(j+n+g&65528)+8)) = y
	*(*uint8)(unsafe.Add(a, uint32(j+k+n&524224))) = uint8(p)
	if uint32(base.I32_wrap_i64(p)) < uint32(l) {
		goto b
	}
	Fn10056(m, d)
	a = m.M
b:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	m.G0 = b + 2112
	return
a:
	return
e:
	Fn10017(m, 42, 96824)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	d = base.I32_trunc_sat_f64_u(o)
	goto g
d:
	z = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	Fn9166(m, b+2096, b+16, 461784, b, 4346808, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2255(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, b, i, j, k, c, l, n int32
	var o, p float64
	var d, e, f, q, r, s, t, u, v, w, x, y, z, g int64
	h = m.G0
	b = h - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(i-(b+192)) < 131073 {
		goto a
	}
	Fn8678(m, b+192)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	c = k + l1
	o = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = o
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	p = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[16])))
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	t = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	Fn9876(m, b+144, b+96, b+80, b+64, b+48)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	Fn9901(m, b+112, b+32, b+16, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		g = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
		*(*int64)(unsafe.Add(a, uint32(l0))) = g
		m.G0 = b + 2240
		return
	}
b:
	return
}
func Fn2323(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, b, o, p, g, c, d, q, e, f, r, h, i, j, s, t int32
	var u, v float64
	var w, x, y, z, k, l, A, B, C, D int64
	n = m.G0
	b = n - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(o-(b+96)) < 131073 {
		goto a
	}
	Fn8678(m, b+96)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
a:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	u = *(*float64)(unsafe.Add(a, uint32(l1)))
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if w == 7 {
		goto e
	}
	d = g
f:
	if d == 0 {
		e = g
		goto g
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = q
g:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[18])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + r
	i = f & 65535
	j = i << 3
	x = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	v = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = v
d:
	k = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn9873(m, l0, b+32, b+16, b)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		m.G0 = b + 2144
		return
	}
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(u)
	goto f
c:
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	Fn9162(m, b+64, b+48, 433376, 3728040)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn2492(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, b, i, j, k, c, l, n int32
	var o, p float64
	var d, e, f, q, r, s, t, u, v, w, x, y, z, g int64
	h = m.G0
	b = h - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(i-(b+192)) < 131073 {
		goto a
	}
	Fn8678(m, b+192)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	c = k + l1
	o = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = o
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	p = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[20]))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	t = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	Fn9876(m, b+144, b+96, b+80, b+64, b+48)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	Fn9901(m, b+112, b+32, b+16, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		g = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
		*(*int64)(unsafe.Add(a, uint32(l0))) = g
		m.G0 = b + 2240
		return
	}
b:
	return
}
func Fn2541(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, f, e, l, d, n, o, p, q int32
	var r, s, t, c, u, v, w, x, y, z, A, B, g int64
	var C, D, E float64
	_, _ = k, o
	h = m.G0
	b = h - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(i-(b+208)) < 131073 {
		goto a
	}
	Fn8678(m, b+208)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	k = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	e = f + l1
	r = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = r
	C = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = C
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	d = f + l
	s = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	D = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = D
	t = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = t
	E = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = E
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	o = Fn10113(m, n+8261, l1)
	a = m.M
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	w = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	Fn2540(m, b+96, b+80, p, b+64, b+48, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		g = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
		*(*int64)(unsafe.Add(a, uint32(l0))) = g
		m.G0 = b + 2256
		return
	}
b:
	return
}
func Fn2595(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, r, s, g, c, h, d, t, e, f, u, i, j, k, v int32
	var w int32
	var l, x, y, z, n, o, A, B int64
	var p, C float64
	q = m.G0
	b = q - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(r-(b+96)) < 131073 {
		goto a
	}
	Fn8678(m, b+96)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
a:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	h = c + l1
	l = int64(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	p = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = p
	if l == 7 {
		goto e
	}
	d = g
f:
	if d == 0 {
		e = g
		goto g
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = t
g:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[21])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	i = c + u
	j = f & 65535
	k = j << 3
	x = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	C = *(*float64)(unsafe.Add(a, uint32(i+k+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = C
d:
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	A = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn9881(m, l0, b+16, b)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		m.G0 = b + 2144
		return
	}
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(p)
	goto f
c:
	y = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9162(m, b+48, b+32, 293824, 3420024)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn2614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, b, n, o, c, f, d, p, q, g, r, h, s, t, u, i int32
	var v, w int32
	var x, y float64
	var e, j, z, k, A, B, C, D, E, F int64
	l = m.G0
	b = l - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(n-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	f = Fn10114(m, l2, 1)
	a = m.M
	d = c + f
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(c+p)))
	g = c + q
	x = *(*float64)(unsafe.Add(a, uint32(g)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = x
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	j = int64(*(*uint8)(unsafe.Add(a, uint32(g)+576)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	z = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	Fn9881(m, b+96, b+48, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+96))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = y
	k = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto c
	}
	Fn10056(m, f)
	a = m.M
c:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = Fn10113(m, t+4696, f)
	a = m.M
	i = c + h
	v = 6
	*(*uint8)(unsafe.Add(a, uint32(i)+32)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = base.F64_convert_i32_u(u)
	Fn10056(m, h)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w == s {
		goto d
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
e:
	m.G0 = b + 2160
	return
b:
	return
d:
	E = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto e
}
func Fn2688(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, b, i, j, k, c, l, n int32
	var o, p float64
	var d, e, f, q, r, s, t, u, v, w, x, y, z, g int64
	h = m.G0
	b = h - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(i-(b+192)) < 131073 {
		goto a
	}
	Fn8678(m, b+192)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	c = k + l1
	o = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = o
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	p = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[22])))
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	t = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	Fn9876(m, b+144, b+96, b+80, b+64, b+48)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	Fn9901(m, b+112, b+32, b+16, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		g = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
		*(*int64)(unsafe.Add(a, uint32(l0))) = g
		m.G0 = b + 2240
		return
	}
b:
	return
}
func Fn2809(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, r, s, g, c, h, d, t, e, f, u, i, j, k, v int32
	var w int32
	var l, x, y, z, n, o, A, B int64
	var p, C float64
	q = m.G0
	b = q - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(r-(b+96)) < 131073 {
		goto a
	}
	Fn8678(m, b+96)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
a:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	h = c + l1
	l = int64(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	p = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = p
	if l == 7 {
		goto e
	}
	d = g
f:
	if d == 0 {
		e = g
		goto g
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = t
g:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[24])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	i = c + u
	j = f & 65535
	k = j << 3
	x = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	C = *(*float64)(unsafe.Add(a, uint32(i+k+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = C
d:
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	A = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn9881(m, l0, b+16, b)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		m.G0 = b + 2144
		return
	}
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(p)
	goto f
c:
	y = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9162(m, b+48, b+32, 307160, 3521760)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn2841(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, b, i, j, k, c, l, n int32
	var o, p float64
	var d, e, f, q, r, s, t, u, v, w, x, y, z, g int64
	h = m.G0
	b = h - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(i-(b+192)) < 131073 {
		goto a
	}
	Fn8678(m, b+192)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	c = k + l1
	o = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = o
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	p = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[25])))
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	t = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	Fn9876(m, b+144, b+96, b+80, b+64, b+48)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	Fn9901(m, b+112, b+32, b+16, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		g = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
		*(*int64)(unsafe.Add(a, uint32(l0))) = g
		m.G0 = b + 2240
		return
	}
b:
	return
}
func Fn2939(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var i, b, j, k, l, d, n, o, p int32
	var q float64
	var e, r, c, f, g, s, t, u, v, w, x, y, z, h int64
	i = m.G0
	b = i - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(j-(b+176)) < 131073 {
		goto b
	}
	Fn8678(m, b+176)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	d = l + l1
	q = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = q
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	r = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = r
	Fn10157(m, b+144, b+80, 6328, 2905296)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	f = 4683478080407207936
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	s = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	x = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn9933(m, b+96, b+64, b+48, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto c
	}
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
d:
	m.G0 = b + 2224
	return
a:
	return
c:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	goto d
}
func Fn3043(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, b, n, o, c, f, d, p, q, g, r, h, s, t, u, i int32
	var v, w int32
	var x, y float64
	var e, j, z, k, A, B, C, D, E, F int64
	l = m.G0
	b = l - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(n-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	f = Fn10114(m, l2, 1)
	a = m.M
	d = c + f
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(c+p)))
	g = c + q
	x = *(*float64)(unsafe.Add(a, uint32(g)+1816))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = x
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	j = int64(*(*uint8)(unsafe.Add(a, uint32(g)+1824)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	z = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	Fn9881(m, b+96, b+48, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+96))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = y
	k = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto c
	}
	Fn10056(m, f)
	a = m.M
c:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = Fn10113(m, t+4633, f)
	a = m.M
	i = c + h
	v = 6
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = base.F64_convert_i32_u(u)
	Fn10056(m, h)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w == s {
		goto d
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
e:
	m.G0 = b + 2160
	return
b:
	return
d:
	E = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto e
}
func Fn3045(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var i, b, j, k, f, l, c, n, o int32
	var p, q float64
	var d, g, h, r, s, t, u, e, v, w, x, y int64
	i = m.G0
	b = i - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(j-(b+192)) < 131073 {
		goto a
	}
	Fn8678(m, b+192)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	l = *(*int32)(unsafe.Add(a, uint32(f+l1)))
	c = f + l
	p = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = p
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	q = *(*float64)(unsafe.Add(a, uint32(c)+1544))
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1552)))
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	u = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	Fn9876(m, b+144, b+96, b+80, b+64, b+48)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	v = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		m.G0 = b + 2240
		return
	}
b:
	return
}
func Fn3060(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, b, h, i, j, c, k, l int32
	var n, o float64
	var d, e, f, p, q, r, s, t, u, v, w, x, y, z, A int64
	g = m.G0
	b = g - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+176)) < 131073 {
		goto a
	}
	Fn8678(m, b+176)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	c = j + l1
	n = *(*float64)(unsafe.Add(a, uint32(c)+1800))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = n
	o = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = o
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))))
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1808)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	p = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	Fn9933(m, b+128, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto c
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2224
	return
b:
	return
c:
	z = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	goto d
}
func Fn3095(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, b, n, o, c, f, d, p, q, g, r, h, s, t, u, i int32
	var v, w int32
	var x, y float64
	var e, j, z, k, A, B, C, D, E, F int64
	l = m.G0
	b = l - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(n-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	f = Fn10114(m, l2, 1)
	a = m.M
	d = c + f
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(c+p)))
	g = c + q
	x = *(*float64)(unsafe.Add(a, uint32(g)+1704))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = x
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	j = int64(*(*uint8)(unsafe.Add(a, uint32(g)+1712)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	z = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	Fn9881(m, b+96, b+48, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+96))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = y
	k = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto c
	}
	Fn10056(m, f)
	a = m.M
c:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = Fn10113(m, t+4811, f)
	a = m.M
	i = c + h
	v = 6
	*(*uint8)(unsafe.Add(a, uint32(i)+96)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(i)+88)) = base.F64_convert_i32_u(u)
	Fn10056(m, h)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w == s {
		goto d
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
e:
	m.G0 = b + 2160
	return
b:
	return
d:
	E = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto e
}
func Fn3225(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, n, g, c, d, o, e, f, p, h, i, j, q, r int32
	var s, t float64
	var u, v, w, x, y, z, A, B, C, D, E, F int64
	k = m.G0
	b = k - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(l-(b+80)) < 131073 {
		goto a
	}
	Fn8678(m, b+80)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	s = *(*float64)(unsafe.Add(a, uint32(l2)))
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if u == 7 {
		goto d
	}
	d = g
e:
	if d == 0 {
		e = g
		goto f
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = o
f:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[29])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + p
	i = f & 65535
	j = i << 3
	v = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	t = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = t
g:
	y = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r == 0 {
		goto h
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
i:
	m.G0 = b + 2128
	return
b:
	return
d:
	d = base.I32_trunc_sat_f64_u(s)
	goto e
c:
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	Fn9162(m, b+48, b+32, 312776, 4207992)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto g
h:
	E = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto i
}
func Fn3305(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var h, a, i, j, k, c, l, n, o int32
	var p, q float64
	var d, f, r, s, t, e, g, u, v, w, x, y, z, A int64
	h = m.G0
	a = h - 2272
	m.G0 = a
	if 33030144 <= uint32(a+224) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(i-(a+224)) < 131073 {
		goto b
	}
	Fn8678(m, a+224)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(b, _consts[0]))
	c = k + l1
	p = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = p
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = d
	f = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = d
	r = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = r
	s = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = s
	t = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = t
	Fn9870(m, a+192, a+112, a+96, a+80)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	q = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+176)) = q
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = e
	g = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	u = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = v
	w = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = w
	Fn9870(m, a+160, a+64, a+48, a+32)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a))) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = A
	Fn3304(m, l0, a+16, a)
	b = m.M
	o = m.ExcPending
	if o == 0 {
		m.G0 = a + 2272
		return
	}
a:
	return
}
func Fn3311(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) {
	a := m.M
	var c, b, d, e, f, g int32
	var h, i, j, k, l, n, o, p, q, r, s, t, u, v, w, x int64
	var y, z, A, B, C, D int64
	c = m.G0
	b = c - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(d-(b+176)) < 131073 {
		goto a
	}
	Fn8678(m, b+176)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	h = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l10)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l11)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l11)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	Fn3310(m, b+160, l1, b+144, b+128, b+112, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if g == 0 {
		goto c
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2224
	return
b:
	return
c:
	C = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	goto d
}
func Fn3333(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, b, n, o, c, f, d, p, q, g, r, h, s, t, u, i int32
	var v, w int32
	var x, y float64
	var e, j, z, k, A, B, C, D, E, F int64
	l = m.G0
	b = l - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(n-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	f = Fn10114(m, l2, 1)
	a = m.M
	d = c + f
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(c+p)))
	g = c + q
	x = *(*float64)(unsafe.Add(a, uint32(g)+2520))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = x
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	j = int64(*(*uint8)(unsafe.Add(a, uint32(g)+2528)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	z = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	Fn9881(m, b+96, b+48, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+96))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = y
	k = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto c
	}
	Fn10056(m, f)
	a = m.M
c:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = Fn10113(m, t+4035, f)
	a = m.M
	i = c + h
	v = 6
	*(*uint8)(unsafe.Add(a, uint32(i)+32)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = base.F64_convert_i32_u(u)
	Fn10056(m, h)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w == s {
		goto d
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
e:
	m.G0 = b + 2160
	return
b:
	return
d:
	E = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto e
}
func Fn3379(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, n, g, c, d, o, e, f, p, h, i, j, q, r int32
	var s, t float64
	var u, v, w, x, y, z, A, B, C, D, E, F int64
	k = m.G0
	b = k - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(l-(b+80)) < 131073 {
		goto a
	}
	Fn8678(m, b+80)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	s = *(*float64)(unsafe.Add(a, uint32(l2)))
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if u == 7 {
		goto d
	}
	d = g
e:
	if d == 0 {
		e = g
		goto f
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = o
f:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[30])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + p
	i = f & 65535
	j = i << 3
	v = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	t = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = t
g:
	y = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r == 0 {
		goto h
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
i:
	m.G0 = b + 2128
	return
b:
	return
d:
	d = base.I32_trunc_sat_f64_u(s)
	goto e
c:
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	Fn9162(m, b+48, b+32, 244576, 4227288)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto g
h:
	E = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto i
}
func Fn3389(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, e, f, c, l, g, n, o, p int32
	var q, r, h, s, t, u, d, v, w, x, y int64
	var z, A, B float64
	i = m.G0
	b = i - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(j-(b+160)) < 131073 {
		goto a
	}
	Fn8678(m, b+160)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = e + l1
	q = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	z = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = z
	A = *(*float64)(unsafe.Add(a, uint32(l2)))
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Fn9120(m, b+128, 2)
	a = m.M
	B = *(*float64)(unsafe.Add(a, uint32(b)+128))
	c = e + base.I32_trunc_sat_f64_u(B)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = A
	l = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(l)
	g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[31])))
	if g != 0 {
		goto c
	}
	n = Fn10115(m, 722992)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(n)
	h = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	s = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	Fn9394(m, b+96, b+64, 2477976, b+48)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	v = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	x = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		m.G0 = b + 2208
		return
	}
b:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(g)
	goto d
}
func Fn3424(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, r, s, g, c, h, d, t, e, f, u, i, j, k, v int32
	var w int32
	var l, x, y, z, n, o, A, B int64
	var p, C float64
	q = m.G0
	b = q - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(r-(b+96)) < 131073 {
		goto a
	}
	Fn8678(m, b+96)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
a:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	h = c + l1
	l = int64(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	p = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = p
	if l == 7 {
		goto e
	}
	d = g
f:
	if d == 0 {
		e = g
		goto g
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = t
g:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[32])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	i = c + u
	j = f & 65535
	k = j << 3
	x = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	C = *(*float64)(unsafe.Add(a, uint32(i+k+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = C
d:
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	A = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn9881(m, l0, b+16, b)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		m.G0 = b + 2144
		return
	}
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(p)
	goto f
c:
	y = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9162(m, b+48, b+32, 306640, 3522264)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn3434(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var k, b, l, n, o, c, d, p, g, q, r, s int32
	var t, u float64
	var h, i, f, e, v, w, x, y, z, j int64
	k = m.G0
	b = k - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(l-(b+128)) < 131073 {
		goto a
	}
	Fn8678(m, b+128)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	c = Fn10114(m, l1, 2)
	a = m.M
	d = o + c
	t = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = t
	h = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(h)
	if uint32(base.I32_wrap_i64(h)) < 3 {
		goto c
	}
	Fn10056(m, c)
	a = m.M
c:
	u = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = u
	i = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(i)
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto d
	}
	Fn10056(m, c)
	a = m.M
d:
	p = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	q = Fn10113(m, g+4705, c)
	a = m.M
	f = 6
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(q)
	r = Fn10113(m, g+4708, p)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(r)
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	v = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	z = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	Fn9876(m, b+64, b+48, b+32, b+16, b)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		j = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
		*(*int64)(unsafe.Add(a, uint32(l0))) = j
		m.G0 = b + 2176
		return
	}
b:
	return
}
func Fn3448(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var g, a, h, i, j, c, k, l, n int32
	var o, p float64
	var d, e, f, q, r, s, t, u, v, w, x, y, z int64
	g = m.G0
	a = g - 2240
	m.G0 = a
	if 33030144 <= uint32(a+192) {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(h-(a+192)) < 131073 {
		goto b
	}
	Fn8678(m, a+192)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(b, _consts[0]))
	c = j + l1
	o = *(*float64)(unsafe.Add(b, uint32(c)+248))
	*(*float64)(unsafe.Add(b, uint32(a)+176)) = o
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = d
	p = *(*float64)(unsafe.Add(b, uint32(c)+uint32(_consts[33])))
	e = int64(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[34]))))
	f = int64(*(*uint8)(unsafe.Add(b, uint32(c)+256)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = e
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = q
	r = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	s = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	t = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = r
	Fn9876(m, a+144, a+96, a+80, a+64, a+48)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = v
	Fn10157(m, a+128, a+32, 593888, 6002520)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a))) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = z
	Fn9886(m, l0, a+16, a)
	b = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = a + 2240
		return
	}
a:
	return
}
func Fn3539(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, r, s, g, c, h, d, t, e, f, u, i, j, k, v int32
	var w int32
	var l, x, y, z, n, o, A, B int64
	var p, C float64
	q = m.G0
	b = q - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(r-(b+96)) < 131073 {
		goto a
	}
	Fn8678(m, b+96)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
a:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	h = c + l1
	l = int64(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	p = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = p
	if l == 7 {
		goto e
	}
	d = g
f:
	if d == 0 {
		e = g
		goto g
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = t
g:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[35])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	i = c + u
	j = f & 65535
	k = j << 3
	x = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	C = *(*float64)(unsafe.Add(a, uint32(i+k+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = C
d:
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	A = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn9881(m, l0, b+16, b)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		m.G0 = b + 2144
		return
	}
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(p)
	goto f
c:
	y = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9162(m, b+48, b+32, 293824, 3398928)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn3551(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, b, n, o, c, f, d, p, q, g, r, h, s, t, u, i int32
	var v, w int32
	var x, y float64
	var e, j, z, k, A, B, C, D, E, F int64
	l = m.G0
	b = l - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(n-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	f = Fn10114(m, l2, 1)
	a = m.M
	d = c + f
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(c+p)))
	g = c + q
	x = *(*float64)(unsafe.Add(a, uint32(g)+1816))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = x
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	j = int64(*(*uint8)(unsafe.Add(a, uint32(g)+1824)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	z = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	Fn9881(m, b+96, b+48, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+96))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = y
	k = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto c
	}
	Fn10056(m, f)
	a = m.M
c:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = Fn10113(m, t+4747, f)
	a = m.M
	i = c + h
	v = 6
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = base.F64_convert_i32_u(u)
	Fn10056(m, h)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w == s {
		goto d
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
e:
	m.G0 = b + 2160
	return
b:
	return
d:
	E = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto e
}
func Fn3587(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, r, s, g, c, h, d, t, e, f, u, i, j, k, v int32
	var w int32
	var l, x, y, z, n, o, A, B int64
	var p, C float64
	q = m.G0
	b = q - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(r-(b+96)) < 131073 {
		goto a
	}
	Fn8678(m, b+96)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
a:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	h = c + l1
	l = int64(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	p = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = p
	if l == 7 {
		goto e
	}
	d = g
f:
	if d == 0 {
		e = g
		goto g
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = t
g:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[36])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	i = c + u
	j = f & 65535
	k = j << 3
	x = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	C = *(*float64)(unsafe.Add(a, uint32(i+k+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = C
d:
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	A = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn9881(m, l0, b+16, b)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		m.G0 = b + 2144
		return
	}
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(p)
	goto f
c:
	y = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9162(m, b+48, b+32, 306640, 3530040)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn3598(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, b, n, o, c, f, d, p, q, g, r, h, s, t, u, i int32
	var v, w int32
	var x, y float64
	var e, j, z, k, A, B, C, D, E, F int64
	l = m.G0
	b = l - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(n-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	f = Fn10114(m, l2, 1)
	a = m.M
	d = c + f
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(c+p)))
	g = c + q
	x = *(*float64)(unsafe.Add(a, uint32(g)+2760))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = x
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	j = int64(*(*uint8)(unsafe.Add(a, uint32(g)+2768)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	z = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	Fn9881(m, b+96, b+48, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+96))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = y
	k = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto c
	}
	Fn10056(m, f)
	a = m.M
c:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = Fn10113(m, t+4566, f)
	a = m.M
	i = c + h
	v = 6
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = base.F64_convert_i32_u(u)
	Fn10056(m, h)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w == s {
		goto d
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
e:
	m.G0 = b + 2160
	return
b:
	return
d:
	E = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto e
}
func Fn3643(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, b, n, o, c, f, d, p, q, g, r, h, s, t, u, i int32
	var v, w int32
	var x, y float64
	var e, j, z, k, A, B, C, D, E, F int64
	l = m.G0
	b = l - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(n-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	f = Fn10114(m, l2, 1)
	a = m.M
	d = c + f
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(c+p)))
	g = c + q
	x = *(*float64)(unsafe.Add(a, uint32(g)+2920))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = x
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	j = int64(*(*uint8)(unsafe.Add(a, uint32(g)+2928)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	z = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	Fn9881(m, b+96, b+48, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+96))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = y
	k = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto c
	}
	Fn10056(m, f)
	a = m.M
c:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = Fn10113(m, t+4548, f)
	a = m.M
	i = c + h
	v = 6
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = base.F64_convert_i32_u(u)
	Fn10056(m, h)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w == s {
		goto d
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
e:
	m.G0 = b + 2160
	return
b:
	return
d:
	E = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto e
}
func Fn3686(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, b, p, q, g, c, d, r, e, f, s, h, i, j, t, u int32
	var v, w float64
	var x, y, z, A, k, l, B, C, D, E, n int64
	o = m.G0
	b = o - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(p-(b+96)) < 131073 {
		goto a
	}
	Fn8678(m, b+96)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
a:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	v = *(*float64)(unsafe.Add(a, uint32(l1)))
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if x == 7 {
		goto e
	}
	d = g
f:
	if d == 0 {
		e = g
		goto g
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = r
g:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[37])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + s
	i = f & 65535
	j = i << 3
	y = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	w = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = w
d:
	k = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	Fn9901(m, b+64, b+32, b+16, b)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		n = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
		*(*int64)(unsafe.Add(a, uint32(l0))) = n
		m.G0 = b + 2144
		return
	}
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(v)
	goto f
c:
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	Fn9162(m, b+64, b+48, 440760, 4443576)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn3687(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, b, n, o, c, f, d, p, q, g, r, h, s, t, u, i int32
	var v, w int32
	var x, y float64
	var e, j, z, k, A, B, C, D, E, F int64
	l = m.G0
	b = l - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(n-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	f = Fn10114(m, l2, 1)
	a = m.M
	d = c + f
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(c+p)))
	g = c + q
	x = *(*float64)(unsafe.Add(a, uint32(g)+1560))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = x
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	j = int64(*(*uint8)(unsafe.Add(a, uint32(g)+1568)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	z = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	Fn9881(m, b+96, b+48, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+96))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = y
	k = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto c
	}
	Fn10056(m, f)
	a = m.M
c:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = Fn10113(m, t+4685, f)
	a = m.M
	i = c + h
	v = 6
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = base.F64_convert_i32_u(u)
	Fn10056(m, h)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w == s {
		goto d
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
e:
	m.G0 = b + 2160
	return
b:
	return
d:
	E = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto e
}
func Fn3762(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, d, n, o int32
	var c, e, p, q, f, r, g, h, s, t, u, v, w, x, y, z int64
	var A, B float64
	i = m.G0
	b = i - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(j-(b+144)) < 131073 {
		goto b
	}
	Fn8678(m, b+144)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	e = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if e == c {
		goto e
	}
	if e != 7 {
		goto c
	}
	A = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(A) != 0 {
		goto c
	}
e:
	p = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
d:
	m.G0 = b + 2192
	return
a:
	return
c:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	d = l + l1
	B = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[38])))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = B
	f = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[39]))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	r = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = r
	Fn10157(m, b+112, b+80, 185784, 5335512)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	h = 4683485776988602368
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	s = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3869(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, r, s, g, c, h, d, t, e, f, u, i, j, k, v int32
	var w int32
	var l, x, y, z, n, o, A, B int64
	var p, C float64
	q = m.G0
	b = q - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(r-(b+96)) < 131073 {
		goto a
	}
	Fn8678(m, b+96)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
a:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	h = c + l1
	l = int64(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	p = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = p
	if l == 7 {
		goto e
	}
	d = g
f:
	if d == 0 {
		e = g
		goto g
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = t
g:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[40])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	i = c + u
	j = f & 65535
	k = j << 3
	x = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	C = *(*float64)(unsafe.Add(a, uint32(i+k+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = C
d:
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	A = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn9881(m, l0, b+16, b)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		m.G0 = b + 2144
		return
	}
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(p)
	goto f
c:
	y = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9162(m, b+48, b+32, 306640, 3530328)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn3902(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var g, a, h, i, j, k, l, n int32
	var c, d, o, p, q, r, e, f, s, t, u, v, w, x, y, z int64
	var A, B float64
	g = m.G0
	a = g - 2240
	m.G0 = a
	if 33030144 <= uint32(a+192) {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(h-(a+192)) < 131073 {
		goto b
	}
	Fn8678(m, a+192)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	d = 1
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	o = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	Fn9916(m, a+176, a+96, a+80)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = r
	Fn9902(m, a+160, a+64)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 1
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = e
	f = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = f
	s = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = s
	t = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = e
	Fn9877(m, a+144, a+48, a+32)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+168))
	if u != 1 {
		goto c
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+152))
	if v != 1 {
		goto c
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 1
	A = *(*float64)(unsafe.Add(b, uint32(a)+160))
	B = *(*float64)(unsafe.Add(b, uint32(a)+144))
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_add(A, B)
d:
	m.G0 = a + 2240
	return
a:
	return
c:
	w = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = z
	Fn9558(m, l0, a+16, a)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3968(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, r, s, g, c, h, d, t, e, f, u, i, j, k, v int32
	var w int32
	var l, x, y, z, n, o, A, B int64
	var p, C float64
	q = m.G0
	b = q - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(r-(b+96)) < 131073 {
		goto a
	}
	Fn8678(m, b+96)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
a:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	h = c + l1
	l = int64(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	p = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = p
	if l == 7 {
		goto e
	}
	d = g
f:
	if d == 0 {
		e = g
		goto g
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = t
g:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[41])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	i = c + u
	j = f & 65535
	k = j << 3
	x = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	C = *(*float64)(unsafe.Add(a, uint32(i+k+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = C
d:
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	A = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn9881(m, l0, b+16, b)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		m.G0 = b + 2144
		return
	}
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(p)
	goto f
c:
	y = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9162(m, b+48, b+32, 293824, 3410736)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn4077(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, r, s, g, c, h, d, t, e, f, u, i, j, k, v int32
	var w int32
	var l, x, y, z, n, o, A, B int64
	var p, C float64
	q = m.G0
	b = q - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(r-(b+96)) < 131073 {
		goto a
	}
	Fn8678(m, b+96)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
a:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	h = c + l1
	l = int64(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	p = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = p
	if l == 7 {
		goto e
	}
	d = g
f:
	if d == 0 {
		e = g
		goto g
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = t
g:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[42])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	i = c + u
	j = f & 65535
	k = j << 3
	x = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	C = *(*float64)(unsafe.Add(a, uint32(i+k+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = C
d:
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	A = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn9881(m, l0, b+16, b)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		m.G0 = b + 2144
		return
	}
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(p)
	goto f
c:
	y = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9162(m, b+48, b+32, 307616, 3529752)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn4219(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var i, a, j, k, l, d, n, o int32
	var p float64
	var c, e, q, r, s, t, u, v, w, x, f, g, h int64
	i = m.G0
	a = i - 2240
	m.G0 = a
	if 33030144 <= uint32(a+192) {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(j-(a+192)) < 131073 {
		goto b
	}
	Fn8678(m, a+192)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(b, _consts[0]))
	d = l + l1
	p = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[43])))
	*(*float64)(unsafe.Add(b, uint32(a)+176)) = p
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	e = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[44]))))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = c
	q = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = q
	r = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = r
	s = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = s
	Fn9870(m, a+160, a+48, a+32, a+16)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+168))
	if t&4294967167 != 67 {
		goto d
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = v
c:
	f = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = f
	g = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = g
	h = 195
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = 4691518808941133824
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = 0
	Fn10143(m, l0, 3, a+64)
	b = m.M
	m.G0 = a + 2240
	return
a:
	return
d:
	w = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a))) = x
	Fn9072(m, a+112, a)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4232(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var h, a, i, j, d, c, k, l, e, n, o, p int32
	var q, r float64
	var f, s, g, t, u, v, w, x, y, z, A, B, C, D int64
	h = m.G0
	a = h - 2240
	m.G0 = a
	if 33030144 <= uint32(a+192) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(i-(a+192)) < 131073 {
		goto b
	}
	Fn8678(m, a+192)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	c = d + l1
	q = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+176)) = q
	f = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = f
	s = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = s
	Fn10155(m, a+160, a+96, 245448, 3301440, 1)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)))
	e = d + l
	r = *(*float64)(unsafe.Add(b, uint32(e)+136))
	*(*float64)(unsafe.Add(b, uint32(a)+144)) = r
	g = int64(*(*uint8)(unsafe.Add(b, uint32(e)+144)))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = g
	t = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = t
	Fn10157(m, a+128, a+80, 242616, 3301512)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = z
	A = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = A
	B = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = B
	Fn9876(m, a+112, a+64, a+48, a+32, a+16)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a))) = D
	Fn10015(m, a)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn4323(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, b, l, n, o, p, c, d, q, g, r, s, t int32
	var u, v float64
	var h, i, f, e, w, x, y, z, A, j int64
	k = m.G0
	b = k - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(l-(b+128)) < 131073 {
		goto a
	}
	Fn8678(m, b+128)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	c = Fn10114(m, o, 2)
	a = m.M
	d = p + c
	u = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = u
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(h)
	if uint32(base.I32_wrap_i64(h)) < 3 {
		goto c
	}
	Fn10056(m, c)
	a = m.M
c:
	v = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = v
	i = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(i)
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto d
	}
	Fn10056(m, c)
	a = m.M
d:
	q = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	r = Fn10113(m, g+2775, c)
	a = m.M
	f = 6
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(r)
	s = Fn10113(m, g+2776, q)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(s)
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	w = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	A = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	Fn9876(m, b+64, b+48, b+32, b+16, b)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		j = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
		*(*int64)(unsafe.Add(a, uint32(l0))) = j
		m.G0 = b + 2176
		return
	}
b:
	return
}
func Fn4341(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, b, n, o, c, f, d, p, q, g, r, h, s, t, u, i int32
	var v, w int32
	var x, y float64
	var e, j, z, k, A, B, C, D, E, F int64
	l = m.G0
	b = l - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(n-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	f = Fn10114(m, l2, 1)
	a = m.M
	d = c + f
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(c+p)))
	g = c + q
	x = *(*float64)(unsafe.Add(a, uint32(g)+2952))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = x
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	j = int64(*(*uint8)(unsafe.Add(a, uint32(g)+2960)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	z = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	Fn9881(m, b+96, b+48, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+96))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = y
	k = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto c
	}
	Fn10056(m, f)
	a = m.M
c:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = Fn10113(m, t+4752, f)
	a = m.M
	i = c + h
	v = 6
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = base.F64_convert_i32_u(u)
	Fn10056(m, h)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w == s {
		goto d
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
e:
	m.G0 = b + 2160
	return
b:
	return
d:
	E = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto e
}
func Fn4558(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, b, n, o, c, f, d, p, q, g, r, h, s, t, u, i int32
	var v, w int32
	var x, y float64
	var e, j, z, k, A, B, C, D, E, F int64
	l = m.G0
	b = l - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(n-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	f = Fn10114(m, l2, 1)
	a = m.M
	d = c + f
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(c+p)))
	g = c + q
	x = *(*float64)(unsafe.Add(a, uint32(g)+2920))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = x
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	j = int64(*(*uint8)(unsafe.Add(a, uint32(g)+2928)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	z = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	Fn9881(m, b+96, b+48, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+96))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = y
	k = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto c
	}
	Fn10056(m, f)
	a = m.M
c:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = Fn10113(m, t+4011, f)
	a = m.M
	i = c + h
	v = 6
	*(*uint8)(unsafe.Add(a, uint32(i)+80)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(i)+72)) = base.F64_convert_i32_u(u)
	Fn10056(m, h)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w == s {
		goto d
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
e:
	m.G0 = b + 2160
	return
b:
	return
d:
	E = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto e
}
func Fn4599(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var h, b, i, j, k, d, l, n int32
	var o float64
	var c, e, f, g, p, q, r, s, t, u, v, w, x, y, z int64
	h = m.G0
	b = h - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(i-(b+176)) < 131073 {
		goto a
	}
	Fn8678(m, b+176)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	d = k + l1
	o = *(*float64)(unsafe.Add(a, uint32(d)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = o
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	e = 2
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	f = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	g = int64(*(*uint8)(unsafe.Add(a, uint32(d)+208)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	p = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	Fn9933(m, b+144, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto c
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2224
	return
b:
	return
c:
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	goto d
}
func Fn4652(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, n, g, c, d, o, e, f, p, h, i, j, q, r int32
	var s, t float64
	var u, v, w, x, y, z, A, B, C, D, E, F int64
	k = m.G0
	b = k - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(l-(b+80)) < 131073 {
		goto a
	}
	Fn8678(m, b+80)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	s = *(*float64)(unsafe.Add(a, uint32(l2)))
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if u == 7 {
		goto d
	}
	d = g
e:
	if d == 0 {
		e = g
		goto f
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = o
f:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[45])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + p
	i = f & 65535
	j = i << 3
	v = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	t = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = t
g:
	y = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r == 0 {
		goto h
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
i:
	m.G0 = b + 2128
	return
b:
	return
d:
	d = base.I32_trunc_sat_f64_u(s)
	goto e
c:
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	Fn9162(m, b+48, b+32, 3152, 4220520)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto g
h:
	E = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto i
}
func Fn4670(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, g, f, l, c, n, o int32
	var p, q, r float64
	var s, t, h, u, d, v, w, e, x, y, z, A, B, C int64
	i = m.G0
	b = i - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(j-(b+208)) < 131073 {
		goto a
	}
	Fn8678(m, b+208)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	f = g + l1
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	c = g + l
	p = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[46])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = p
	s = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[47]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = s
	q = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[48])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = q
	t = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = t
	r = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = r
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[49]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	u = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	Fn9870(m, b+144, b+96, b+80, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	x = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		m.G0 = b + 2256
		return
	}
b:
	return
}
func Fn4679(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, r, s, g, c, h, d, t, e, f, u, i, j, k, v int32
	var w int32
	var l, x, y, z, n, o, A, B int64
	var p, C float64
	q = m.G0
	b = q - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(r-(b+96)) < 131073 {
		goto a
	}
	Fn8678(m, b+96)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
a:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	h = c + l1
	l = int64(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	p = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = p
	if l == 7 {
		goto e
	}
	d = g
f:
	if d == 0 {
		e = g
		goto g
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = t
g:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[50])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	i = c + u
	j = f & 65535
	k = j << 3
	x = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	C = *(*float64)(unsafe.Add(a, uint32(i+k+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = C
d:
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	A = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn9881(m, l0, b+16, b)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		m.G0 = b + 2144
		return
	}
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(p)
	goto f
c:
	y = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9162(m, b+48, b+32, 293824, 3411816)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn4719(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, j, d, e, c, f, k, l, n int32
	var o, p float64
	var q, g, r, s, t, u, v, w, x, y, z int64
	h = m.G0
	b = h - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(i-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	o = *(*float64)(unsafe.Add(a, uint32(l3)))
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	d = 2
	Fn9120(m, b+96, d)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*float64)(unsafe.Add(a, uint32(b)+96))
	c = e + base.I32_trunc_sat_f64_u(p)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(d)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = o
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(d)
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[51])))
	if f != 0 {
		goto c
	}
	k = Fn10115(m, 129936)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(k)
	g = 72
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	r = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	Fn9394(m, b+64, b+48, 2104224, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
d:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if n == 0 {
		goto e
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2160
	return
b:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(f)
	goto d
e:
	y = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	goto f
}
func Fn4768(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var g, a, h, i, j, d, k, l, n, o int32
	var p, q, r, s, t, e, f, u, v, c, w, x, y, z int64
	var A float64
	g = m.G0
	a = g - 2256
	m.G0 = a
	if 33030144 <= uint32(a+208) {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(h-(a+208)) < 131073 {
		goto b
	}
	Fn8678(m, a+208)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(b, _consts[0]))
	d = j + l1
	p = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = p
	A = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+192)) = A
	q = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = q
	r = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = r
	Fn10157(m, a+176, a+96, 134064, 2951088)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = t
	Fn10157(m, a+160, a+80, 127048, 2951160)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 1
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = e
	f = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	u = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = v
	Fn9877(m, a+144, a+64, a+48)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	w = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = z
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	o = m.ExcPending
	if o == 0 {
		m.G0 = a + 2256
		return
	}
a:
	return
}
func Fn4787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, b, n, o, c, f, d, p, q, g, r, h, s, t, u, i int32
	var v, w int32
	var x, y float64
	var e, j, z, k, A, B, C, D, E, F int64
	l = m.G0
	b = l - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(n-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	f = Fn10114(m, l2, 1)
	a = m.M
	d = c + f
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(c+p)))
	g = c + q
	x = *(*float64)(unsafe.Add(a, uint32(g)+2952))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = x
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	j = int64(*(*uint8)(unsafe.Add(a, uint32(g)+2960)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	z = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	Fn9881(m, b+96, b+48, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+96))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = y
	k = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto c
	}
	Fn10056(m, f)
	a = m.M
c:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = Fn10113(m, t+4763, f)
	a = m.M
	i = c + h
	v = 6
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = base.F64_convert_i32_u(u)
	Fn10056(m, h)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w == s {
		goto d
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
e:
	m.G0 = b + 2160
	return
b:
	return
d:
	E = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto e
}
func Fn4795(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var g, a, h, i, j, c, k, l, n, o, p, q int32
	var r, s float64
	var d, t, e, u, v, w, x, y, z, A, f int64
	g = m.G0
	a = g - 2224
	m.G0 = a
	if 33030144 <= uint32(a+176) {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(h-(a+176)) < 131073 {
		goto b
	}
	Fn8678(m, a+176)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(b, _consts[0]))
	c = j + l1
	r = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = r
	d = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
	t = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = t
	Fn10157(m, a+144, a+64, 721928, 5561232)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+128)) = s
	e = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	u = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = u
	l = *(*int32)(unsafe.Add(b, uint32(a)+152))
	Fn10157(m, a+112, a+48, 721928, 5561304)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = w
	Fn10157(m, a+96, a+32, 244040, 5561376)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if l != 0 {
		goto c
	}
	Fn10017(m, 42, 96824)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	x = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a))) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = A
	Fn9166(m, a+80, a+16, 455464, a, 5561448, 1)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(b, uint32(l0))) = f
	m.G0 = a + 2224
	return
}
func Fn4836(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, b, n, o, c, f, d, p, q, g, r, h, s, t, u, i int32
	var v, w int32
	var x, y float64
	var e, j, z, k, A, B, C, D, E, F int64
	l = m.G0
	b = l - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(n-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	f = Fn10114(m, l2, 1)
	a = m.M
	d = c + f
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(c+p)))
	g = c + q
	x = *(*float64)(unsafe.Add(a, uint32(g)+2952))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = x
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	j = int64(*(*uint8)(unsafe.Add(a, uint32(g)+2960)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	z = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	Fn9881(m, b+96, b+48, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+96))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = y
	k = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto c
	}
	Fn10056(m, f)
	a = m.M
c:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = Fn10113(m, t+4770, f)
	a = m.M
	i = c + h
	v = 6
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = base.F64_convert_i32_u(u)
	Fn10056(m, h)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w == s {
		goto d
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
e:
	m.G0 = b + 2160
	return
b:
	return
d:
	E = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto e
}
func Fn4854(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, b, i, j, k, c, l, n int32
	var o, p float64
	var d, e, f, q, r, s, t, u, v, w, x, y, z, g int64
	h = m.G0
	b = h - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(i-(b+192)) < 131073 {
		goto a
	}
	Fn8678(m, b+192)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	c = k + l1
	o = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = o
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	p = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[52])))
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[53]))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	t = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	Fn9876(m, b+144, b+96, b+80, b+64, b+48)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	Fn9901(m, b+112, b+32, b+16, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		g = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
		*(*int64)(unsafe.Add(a, uint32(l0))) = g
		m.G0 = b + 2240
		return
	}
b:
	return
}
func Fn4882(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, b, n, o, c, f, d, p, q, g, r, h, s, t, u, i int32
	var v, w int32
	var x, y float64
	var e, j, z, k, A, B, C, D, E, F int64
	l = m.G0
	b = l - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(n-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	f = Fn10114(m, l2, 1)
	a = m.M
	d = c + f
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(c+p)))
	g = c + q
	x = *(*float64)(unsafe.Add(a, uint32(g)+1816))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = x
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	j = int64(*(*uint8)(unsafe.Add(a, uint32(g)+1824)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	z = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	Fn9881(m, b+96, b+48, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+96))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = y
	k = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto c
	}
	Fn10056(m, f)
	a = m.M
c:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = Fn10113(m, t+4005, f)
	a = m.M
	i = c + h
	v = 6
	*(*uint8)(unsafe.Add(a, uint32(i)+32)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = base.F64_convert_i32_u(u)
	Fn10056(m, h)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w == s {
		goto d
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
e:
	m.G0 = b + 2160
	return
b:
	return
d:
	E = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto e
}
func Fn5021(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, p, q, g, c, d, r, e, f, s, h, i, j, t, u int32
	var v int32
	var k, w, x, y, z, l, n, A, B int64
	var C, D float64
	o = m.G0
	b = o - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(p-(b+96)) < 131073 {
		goto b
	}
	Fn8678(m, b+96)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	C = *(*float64)(unsafe.Add(a, uint32(l2)))
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if w == 7 {
		goto e
	}
	d = g
f:
	if d == 0 {
		e = g
		goto g
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = r
g:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[54])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + s
	i = f & 65535
	j = i << 3
	x = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	D = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = D
d:
	l = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	Fn10157(m, b+64, b+16, 97528, 3086736)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	Fn5020(m, l0, b)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		m.G0 = b + 2144
		return
	}
a:
	return
e:
	d = base.I32_trunc_sat_f64_u(C)
	goto f
c:
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9162(m, b+48, b+32, 245536, 3086664)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn5095(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, b, n, o, c, f, d, p, q, g, r, h, s, t, u, i int32
	var v, w int32
	var x, y float64
	var e, j, z, k, A, B, C, D, E, F int64
	l = m.G0
	b = l - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(n-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	f = Fn10114(m, l2, 1)
	a = m.M
	d = c + f
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(c+p)))
	g = c + q
	x = *(*float64)(unsafe.Add(a, uint32(g)+1576))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = x
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	j = int64(*(*uint8)(unsafe.Add(a, uint32(g)+1584)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	z = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	Fn9881(m, b+96, b+48, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+96))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = y
	k = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto c
	}
	Fn10056(m, f)
	a = m.M
c:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = Fn10113(m, t+4687, f)
	a = m.M
	i = c + h
	v = 6
	*(*uint8)(unsafe.Add(a, uint32(i)+32)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = base.F64_convert_i32_u(u)
	Fn10056(m, h)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w == s {
		goto d
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
e:
	m.G0 = b + 2160
	return
b:
	return
d:
	E = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto e
}
func Fn5228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, b, n, o, c, f, d, p, q, g, r, h, s, t, u, i int32
	var v, w int32
	var x, y float64
	var e, j, z, k, A, B, C, D, E, F int64
	l = m.G0
	b = l - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(n-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	f = Fn10114(m, l2, 1)
	a = m.M
	d = c + f
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(c+p)))
	g = c + q
	x = *(*float64)(unsafe.Add(a, uint32(g)+3640))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = x
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	j = int64(*(*uint8)(unsafe.Add(a, uint32(g)+3648)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	z = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	Fn9881(m, b+96, b+48, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+96))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = y
	k = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto c
	}
	Fn10056(m, f)
	a = m.M
c:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = Fn10113(m, t+4741, f)
	a = m.M
	i = c + h
	v = 6
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = base.F64_convert_i32_u(u)
	Fn10056(m, h)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w == s {
		goto d
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
e:
	m.G0 = b + 2160
	return
b:
	return
d:
	E = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto e
}
func Fn5259(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, q, r, g, c, d, s, e, f, t, h, i, j, u, v int32
	var w, x float64
	var y, z, A, B, k, l, n, o, C, D int64
	p = m.G0
	b = p - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(q-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
a:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	w = *(*float64)(unsafe.Add(a, uint32(l1)))
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if y == 7 {
		goto e
	}
	d = g
f:
	if d == 0 {
		e = g
		goto g
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = s
g:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[55])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + t
	i = f & 65535
	j = i << 3
	z = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	x = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = x
d:
	k = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	n = 7
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		m.G0 = b + 2160
		return
	}
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(w)
	goto f
c:
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	Fn9162(m, b+80, b+48, 244096, 2960880)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn5333(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, b, n, o, c, f, d, p, q, g, r, h, s, t, u, i int32
	var v, w int32
	var x, y float64
	var e, j, z, k, A, B, C, D, E, F int64
	l = m.G0
	b = l - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(n-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	f = Fn10114(m, l2, 1)
	a = m.M
	d = c + f
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(c+p)))
	g = c + q
	x = *(*float64)(unsafe.Add(a, uint32(g)+2952))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = x
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	j = int64(*(*uint8)(unsafe.Add(a, uint32(g)+2960)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	z = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	Fn9881(m, b+96, b+48, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+96))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = y
	k = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto c
	}
	Fn10056(m, f)
	a = m.M
c:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = Fn10113(m, t+4334, f)
	a = m.M
	i = c + h
	v = 6
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = base.F64_convert_i32_u(u)
	Fn10056(m, h)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w == s {
		goto d
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
e:
	m.G0 = b + 2160
	return
b:
	return
d:
	E = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto e
}
func Fn5423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, b, l, n, o, p, c, d, q, g, r, s, t int32
	var u, v float64
	var h, i, f, e, w, x, y, z, A, j int64
	k = m.G0
	b = k - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(l-(b+128)) < 131073 {
		goto a
	}
	Fn8678(m, b+128)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	c = Fn10114(m, o, 2)
	a = m.M
	d = p + c
	u = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = u
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(h)
	if uint32(base.I32_wrap_i64(h)) < 3 {
		goto c
	}
	Fn10056(m, c)
	a = m.M
c:
	v = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = v
	i = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(i)
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto d
	}
	Fn10056(m, c)
	a = m.M
d:
	q = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	r = Fn10113(m, g+2731, c)
	a = m.M
	f = 6
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(r)
	s = Fn10113(m, g+2734, q)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(s)
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	w = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	A = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	Fn9876(m, b+64, b+48, b+32, b+16, b)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		j = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
		*(*int64)(unsafe.Add(a, uint32(l0))) = j
		m.G0 = b + 2176
		return
	}
b:
	return
}
func Fn5454(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var i, b, j, k, l, c, d, n, o, p, q int32
	var e, f, g, h, r, s, t, u, v, w, x, y, z int64
	var A float64
	i = m.G0
	b = i - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(j-(b+128)) < 131073 {
		goto a
	}
	Fn8678(m, b+128)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = Fn10114(m, l1, 1)
	a = m.M
	d = l + c
	e = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(e)
	A = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = A
	if uint32(base.I32_wrap_i64(e)) < 3 {
		goto c
	}
	Fn10056(m, c)
	a = m.M
c:
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	o = Fn10113(m, n+396, c)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(o)
	f = 6
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	g = 4683603974488588288
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	r = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	Fn9183(m, b+80, b+64, b+48, b+32, -1928185504)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q == 0 {
		goto d
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn10004(m, l0, b+16, b)
	a = m.M
e:
	m.G0 = b + 2176
	return
b:
	return
d:
	y = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	goto e
}
func Fn5465(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, r, s, g, c, h, d, t, e, f, u, i, j, k, v int32
	var w int32
	var l, x, y, z, n, o, A, B int64
	var p, C float64
	q = m.G0
	b = q - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(r-(b+96)) < 131073 {
		goto a
	}
	Fn8678(m, b+96)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
a:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	h = c + l1
	l = int64(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	p = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = p
	if l == 7 {
		goto e
	}
	d = g
f:
	if d == 0 {
		e = g
		goto g
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = t
g:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[56])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	i = c + u
	j = f & 65535
	k = j << 3
	x = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	C = *(*float64)(unsafe.Add(a, uint32(i+k+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = C
d:
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	A = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn9881(m, l0, b+16, b)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		m.G0 = b + 2144
		return
	}
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(p)
	goto f
c:
	y = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9162(m, b+48, b+32, 278488, 3228576)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn5490(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, f, l, c, n, o int32
	var p, q float64
	var d, g, h, r, s, t, u, e, v, w, x, y int64
	i = m.G0
	b = i - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(j-(b+192)) < 131073 {
		goto a
	}
	Fn8678(m, b+192)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	l = *(*int32)(unsafe.Add(a, uint32(f+l1)))
	c = f + l
	p = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = p
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	q = *(*float64)(unsafe.Add(a, uint32(c)+1576))
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1584)))
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	u = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	Fn9876(m, b+144, b+96, b+80, b+64, b+48)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		m.G0 = b + 2240
		return
	}
b:
	return
}
func Fn5539(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, p, f, c, q, d, r, g, h, s int32
	var t, u, v, w float64
	var i, j, k, e, x, y, z, l, A, B, C int64
	n = m.G0
	b = n - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(o-(b+192)) < 131073 {
		goto a
	}
	Fn8678(m, b+192)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
a:
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	c = f + l1
	t = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = t
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	d = f + q
	u = *(*float64)(unsafe.Add(a, uint32(d)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = u
	j = int64(*(*uint8)(unsafe.Add(a, uint32(d)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	v = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[57])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = v
	k = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[58]))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	x = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	y = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	z = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9876(m, b+128, b+80, b+64, b+48, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	h = f + g
	w = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[59])))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = w
	l = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[60]))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	A = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	C = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	Fn5528(m, l0, g, b+16, b)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		m.G0 = b + 2240
		return
	}
b:
	return
}
func Fn5868(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, j, k, l, n, o, p int32
	var q, r, s, t, u, v, w, x, y, z, A, B int64
	var d, e, f, c float64
	g = m.G0
	b = g - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+96)) < 131073 {
		goto b
	}
	Fn8678(m, b+96)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
b:
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = r
	d = float64(692992)
	j = Fn10129(m, b+80, 692992, 8)
	a = m.M
	if j != 0 {
		c = d
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	k = Fn10129(m, b+64, 692992, 8)
	a = m.M
	if k != 0 {
		c = d
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	e = float64(133264)
	l = Fn10129(m, b+48, 133264, 11)
	a = m.M
	if l != 0 {
		c = e
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	n = Fn10129(m, b+32, 133264, 11)
	a = m.M
	if n != 0 {
		c = e
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	o = Fn10129(m, b+16, 693008, 10)
	a = m.M
	if o != 0 {
		c = float64(693008)
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	p = Fn10129(m, b, 693008, 10)
	a = m.M
	if p != 0 {
		goto d
	}
	f = float64(889296)
e:
	c = f
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 2144
	return
c:
	return
d:
	f = float64(693008)
	goto e
}
func Fn5938(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, j, c, k, l, n, o, p, q, r, s int32
	var t, d float64
	var e, u, v, w, x, y, z, A, f int64
	g = m.G0
	b = g - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+128)) < 131073 {
		goto b
	}
	Fn8678(m, b+128)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	c = j + l1
	t = *(*float64)(unsafe.Add(a, uint32(c)+472))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(l1)
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+480)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	u = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	k = Fn10129(m, b+48, 127608, 1)
	a = m.M
	if k != 0 {
		goto c
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	l = Fn10129(m, b+32, 127592, 1)
	a = m.M
	if l == 0 {
		goto d
	}
	Fn5922(m, b+80, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = float64(569952)
e:
	s = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+416)) = uint8(s)
	*(*float64)(unsafe.Add(a, uint32(c)+408)) = d
	Fn10056(m, l1)
	a = m.M
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 2176
	return
a:
	return
c:
	Fn5922(m, b+80, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = float64(569928)
	goto e
d:
	Fn5922(m, b+96, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	Fn5925(m, b+64, l1, b+16)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	Fn10015(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5977(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, p, g, c, d, q, e, f, r, h, i, j, s, t int32
	var u, v float64
	var w, x, y, z, k, l, A, B, C, D int64
	n = m.G0
	b = n - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(o-(b+96)) < 131073 {
		goto a
	}
	Fn8678(m, b+96)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
a:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	u = *(*float64)(unsafe.Add(a, uint32(l1)))
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if w == 7 {
		goto e
	}
	d = g
f:
	if d == 0 {
		e = g
		goto g
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = q
g:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[61])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + r
	i = f & 65535
	j = i << 3
	x = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	v = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = v
d:
	k = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		m.G0 = b + 2144
		return
	}
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(u)
	goto f
c:
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	Fn9162(m, b+64, b+48, 244096, 2960808)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn5989(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, r, s, g, c, h, d, t, e, f, u, i, j, k, v int32
	var w int32
	var l, x, y, z, n, o, A, B int64
	var p, C float64
	q = m.G0
	b = q - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(r-(b+96)) < 131073 {
		goto a
	}
	Fn8678(m, b+96)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
a:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	h = c + l1
	l = int64(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	p = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = p
	if l == 7 {
		goto e
	}
	d = g
f:
	if d == 0 {
		e = g
		goto g
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = t
g:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[62])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	i = c + u
	j = f & 65535
	k = j << 3
	x = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	C = *(*float64)(unsafe.Add(a, uint32(i+k+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = C
d:
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	A = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn9881(m, l0, b+16, b)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		m.G0 = b + 2144
		return
	}
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(p)
	goto f
c:
	y = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9162(m, b+48, b+32, 307008, 3523056)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn5999(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, b, k, l, f, e, n, g, o, p int32
	var q, r float64
	var c, h, i, s, t, d, u, v, w, x, y, z, A, B int64
	j = m.G0
	b = j - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(k-(b+208)) < 131073 {
		goto a
	}
	Fn8678(m, b+208)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	e = f + l1
	q = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = q
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	g = f + n
	r = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[63])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = r
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	h = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[64]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	s = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = t
	Fn9870(m, b+160, b+112, b+96, b+80)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	u = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		m.G0 = b + 2256
		return
	}
b:
	return
}
func Fn6223(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, b, k, l, f, e, n, g, o, p int32
	var q, r float64
	var c, h, i, s, t, d, u, v, w, x, y, z, A, B int64
	j = m.G0
	b = j - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(k-(b+208)) < 131073 {
		goto a
	}
	Fn8678(m, b+208)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	e = f + l1
	q = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = q
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	g = f + n
	r = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[65])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = r
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	h = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[66]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	s = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = t
	Fn9870(m, b+160, b+112, b+96, b+80)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	u = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		m.G0 = b + 2256
		return
	}
b:
	return
}
func Fn6236(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var i, b, j, k, l, d, n, o, p int32
	var q float64
	var e, r, c, f, g, s, t, u, v, w, x, y, z, h int64
	i = m.G0
	b = i - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(j-(b+176)) < 131073 {
		goto b
	}
	Fn8678(m, b+176)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	d = l + l1
	q = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = q
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	r = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = r
	Fn10157(m, b+144, b+80, 6328, 2905152)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	f = 4683481378942091264
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	s = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	x = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn9933(m, b+96, b+64, b+48, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto c
	}
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
d:
	m.G0 = b + 2224
	return
a:
	return
c:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	goto d
}
func Fn6243(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var e, a, f, g, h, i, j, k int32
	var c, d, l, n, o, p, q, r, s, t, u, v, w, x, y, z int64
	e = m.G0
	a = e - 2224
	m.G0 = a
	if 33030144 <= uint32(a+176) {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(f-(a+176)) < 131073 {
		goto b
	}
	Fn8678(m, a+176)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	c = 4683840094610653184
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	d = 195
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = d
	l = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = l
	n = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	Fn9900(m, a+160, a+96, a+80)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = p
	Fn10157(m, a+144, a+64, 453800, 4045560)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = t
	Fn9881(m, a+128, a+48, a+32)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if k == 0 {
		goto c
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = v
	w = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = w
	x = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = x
	Fn10004(m, l0, a+16, a)
	b = m.M
d:
	m.G0 = a + 2224
	return
a:
	return
c:
	y = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(l0))) = z
	goto d
}
func Fn6290(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, b, n, o, c, f, d, p, q, g, r, h, s, t, u, i int32
	var v, w int32
	var x, y float64
	var e, j, z, k, A, B, C, D, E, F int64
	l = m.G0
	b = l - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(n-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	f = Fn10114(m, l2, 1)
	a = m.M
	d = c + f
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(c+p)))
	g = c + q
	x = *(*float64)(unsafe.Add(a, uint32(g)+2952))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = x
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	j = int64(*(*uint8)(unsafe.Add(a, uint32(g)+2960)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	z = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	Fn9881(m, b+96, b+48, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+96))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = y
	k = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto c
	}
	Fn10056(m, f)
	a = m.M
c:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = Fn10113(m, t+4106, f)
	a = m.M
	i = c + h
	v = 6
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = base.F64_convert_i32_u(u)
	Fn10056(m, h)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w == s {
		goto d
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
e:
	m.G0 = b + 2160
	return
b:
	return
d:
	E = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto e
}
func Fn6625(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var k, b, l, n, o, c, d, p, g, q, r, s int32
	var t, u float64
	var h, i, f, e, v, w, x, y, z, j int64
	k = m.G0
	b = k - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(l-(b+128)) < 131073 {
		goto a
	}
	Fn8678(m, b+128)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	c = Fn10114(m, l1, 2)
	a = m.M
	d = o + c
	t = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = t
	h = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(h)
	if uint32(base.I32_wrap_i64(h)) < 3 {
		goto c
	}
	Fn10056(m, c)
	a = m.M
c:
	u = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = u
	i = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(i)
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto d
	}
	Fn10056(m, c)
	a = m.M
d:
	p = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	q = Fn10113(m, g+2864, c)
	a = m.M
	f = 6
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(q)
	r = Fn10113(m, g+2867, p)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(r)
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	v = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	z = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	Fn9876(m, b+64, b+48, b+32, b+16, b)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		j = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
		*(*int64)(unsafe.Add(a, uint32(l0))) = j
		m.G0 = b + 2176
		return
	}
b:
	return
}
func Fn6641(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var i, b, j, k, f, l, c, n, o int32
	var p, q float64
	var d, g, h, r, s, t, u, e, v, w, x, y int64
	i = m.G0
	b = i - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(j-(b+192)) < 131073 {
		goto a
	}
	Fn8678(m, b+192)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	l = *(*int32)(unsafe.Add(a, uint32(f+l1)))
	c = f + l
	p = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = p
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	q = *(*float64)(unsafe.Add(a, uint32(c)+1544))
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1552)))
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	u = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	Fn9876(m, b+144, b+96, b+80, b+64, b+48)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	v = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		m.G0 = b + 2240
		return
	}
b:
	return
}
func Fn6656(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, p, g, c, d, q, e, f, r, h, i, j, s, t int32
	var u, v float64
	var w, x, y, z, k, l, A, B, C, D int64
	n = m.G0
	b = n - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(o-(b+96)) < 131073 {
		goto a
	}
	Fn8678(m, b+96)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
a:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	u = *(*float64)(unsafe.Add(a, uint32(l1)))
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if w == 7 {
		goto e
	}
	d = g
f:
	if d == 0 {
		e = g
		goto g
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = q
g:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[67])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + r
	i = f & 65535
	j = i << 3
	x = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	v = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = v
d:
	k = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		m.G0 = b + 2144
		return
	}
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(u)
	goto f
c:
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	Fn9162(m, b+64, b+48, 244096, 2960952)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn6868(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, f, l, c, n, o int32
	var p, q float64
	var d, g, h, r, s, t, u, e, v, w, x, y int64
	i = m.G0
	b = i - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(j-(b+192)) < 131073 {
		goto a
	}
	Fn8678(m, b+192)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	l = *(*int32)(unsafe.Add(a, uint32(f+l1)))
	c = f + l
	p = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = p
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	q = *(*float64)(unsafe.Add(a, uint32(c)+1544))
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1552)))
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	u = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	Fn9876(m, b+144, b+96, b+80, b+64, b+48)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		m.G0 = b + 2240
		return
	}
b:
	return
}
func Fn6903(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, b, n, o, c, f, d, p, q, g, r, h, s, t, u, i int32
	var v, w int32
	var x, y float64
	var e, j, z, k, A, B, C, D, E, F int64
	l = m.G0
	b = l - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(n-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	f = Fn10114(m, l2, 1)
	a = m.M
	d = c + f
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(c+p)))
	g = c + q
	x = *(*float64)(unsafe.Add(a, uint32(g)+3720))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = x
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	j = int64(*(*uint8)(unsafe.Add(a, uint32(g)+3728)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	z = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	Fn9881(m, b+96, b+48, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+96))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = y
	k = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto c
	}
	Fn10056(m, f)
	a = m.M
c:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = Fn10113(m, t+4735, f)
	a = m.M
	i = c + h
	v = 6
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = base.F64_convert_i32_u(u)
	Fn10056(m, h)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w == s {
		goto d
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
e:
	m.G0 = b + 2160
	return
b:
	return
d:
	E = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto e
}
func Fn6989(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, p, q, f, d, g, e, r, h, s, t, i, c, j, u int32
	var v int32
	var k, w, l, x, y, z int64
	var n, A, B, C, D float64
	o = m.G0
	b = o - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(p-(b+64)) < 131073 {
		goto a
	}
	Fn8678(m, b+64)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
a:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	d = f + l1
	n = *(*float64)(unsafe.Add(a, uint32(d)+8))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if g&127 != 67 {
		goto c
	}
	e = -32
d:
	r = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[68])))
	if r != base.I32_trunc_sat_f64_u(n) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[69]))) = 0
e:
	h = e + 4
	if h != 0 {
		e = h
		goto d
	}
c:
	A = *(*float64)(unsafe.Add(a, uint32(d)+40))
	B = *(*float64)(unsafe.Add(a, uint32(d)+24))
	C = *(*float64)(unsafe.Add(a, uint32(l2)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	i = 4
	Fn9120(m, l0, i)
	a = m.M
	D = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = f + base.I32_trunc_sat_f64_u(D)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(s)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = C
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = n
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = B
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = A
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(i)
	j = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[70])))
	if j != 0 {
		goto f
	}
	u = Fn10115(m, 266336)
	a = m.M
	l = 72
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(u)
	x = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	Fn9394(m, b+32, b+16, 2212728, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
g:
	m.G0 = b + 2112
	return
b:
	return
f:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(j)
	goto g
}
func Fn7060(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, b, n, o, c, f, d, p, q, g, r, h, s, t, u, i int32
	var v, w int32
	var x, y float64
	var e, j, z, k, A, B, C, D, E, F int64
	l = m.G0
	b = l - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(n-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	f = Fn10114(m, l2, 1)
	a = m.M
	d = c + f
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(c+p)))
	g = c + q
	x = *(*float64)(unsafe.Add(a, uint32(g)+1704))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = x
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	j = int64(*(*uint8)(unsafe.Add(a, uint32(g)+1712)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	z = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	Fn9881(m, b+96, b+48, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+96))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = y
	k = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto c
	}
	Fn10056(m, f)
	a = m.M
c:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = Fn10113(m, t+4037, f)
	a = m.M
	i = c + h
	v = 6
	*(*uint8)(unsafe.Add(a, uint32(i)+48)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = base.F64_convert_i32_u(u)
	Fn10056(m, h)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w == s {
		goto d
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
e:
	m.G0 = b + 2160
	return
b:
	return
d:
	E = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto e
}
func Fn7089(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, e, f, c, l, n, g, o, p, q int32
	var r float64
	var d, h, s, t, u, v, w, x, y, z, A int64
	i = m.G0
	b = i - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(j-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	e = 3
	Fn9120(m, b+96, e)
	a = m.M
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	r = *(*float64)(unsafe.Add(a, uint32(b)+96))
	c = f + base.I32_trunc_sat_f64_u(r)
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(l)
	n = 257
	*(*uint16)(unsafe.Add(a, uint32(c)+17)) = uint16(n)
	d = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(e)
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[71])))
	if g != 0 {
		goto c
	}
	o = Fn10115(m, 437872)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(o)
	h = 72
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	s = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	Fn9394(m, b+64, b+48, 2258088, b+32)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if q == 0 {
		goto e
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2160
	return
b:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(g)
	goto d
e:
	z = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	goto f
}
func Fn7116(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, n, c, d, o, p, q, r int32
	var e, f, g, s, t, h, u, v, w, x, y, i int64
	var z, A float64
	j = m.G0
	b = j - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(k-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	c = Fn10114(m, l1, 2)
	a = m.M
	d = n + c
	z = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = z
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(f)
	if uint32(base.I32_wrap_i64(f)) < 3 {
		goto c
	}
	Fn10056(m, c)
	a = m.M
c:
	A = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = A
	g = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(g)
	if uint32(base.I32_wrap_i64(g)) < 3 {
		goto d
	}
	Fn10056(m, c)
	a = m.M
d:
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	Fn10157(m, b+96, b+48, 711616, 5442360)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	q = Fn10113(m, p+7276, c)
	a = m.M
	h = 6
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(q)
	u = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	y = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	Fn9870(m, b+64, b+32, b+16, b)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		i = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(l0))) = i
		m.G0 = b + 2160
		return
	}
b:
	return
}
func Fn7125(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, d, k, l, n, o, p int32
	var q, r float64
	var s, e, t, c, u, v, w, x, y, z, f int64
	_ = n
	g = m.G0
	b = g - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+208)) < 131073 {
		goto a
	}
	Fn8678(m, b+208)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	d = j + l1
	q = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = q
	s = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = s
	r = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = r
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	t = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = t
	Fn10157(m, b+160, b+80, 127032, 5443296)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	n = Fn10113(m, l+7278, l1)
	a = m.M
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	w = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	Fn7122(m, b+96, b+64, o, b+48, b+32, b+16, b)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		f = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
		*(*int64)(unsafe.Add(a, uint32(l0))) = f
		m.G0 = b + 2256
		return
	}
b:
	return
}
func Fn7126(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, d, k, l, n, o, p int32
	var q, r float64
	var s, e, t, c, u, v, w, x, y, z, f int64
	_ = n
	g = m.G0
	b = g - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+208)) < 131073 {
		goto a
	}
	Fn8678(m, b+208)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	d = j + l1
	q = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = q
	s = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = s
	r = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = r
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	t = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = t
	Fn10157(m, b+160, b+80, 127056, 5443512)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	n = Fn10113(m, l+7278, l1)
	a = m.M
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	w = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	Fn7122(m, b+96, b+64, o, b+48, b+32, b+16, b)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		f = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
		*(*int64)(unsafe.Add(a, uint32(l0))) = f
		m.G0 = b + 2256
		return
	}
b:
	return
}
func Fn7130(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, d, k, l, n, o, p int32
	var q, r float64
	var s, e, t, c, u, v, w, x, y, z, f int64
	_ = n
	g = m.G0
	b = g - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+208)) < 131073 {
		goto a
	}
	Fn8678(m, b+208)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	d = j + l1
	q = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = q
	s = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = s
	r = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = r
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	t = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = t
	Fn10157(m, b+160, b+80, 3152, 5445024)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	n = Fn10113(m, l+7278, l1)
	a = m.M
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	w = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	Fn7122(m, b+96, b+64, o, b+48, b+32, b+16, b)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		f = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
		*(*int64)(unsafe.Add(a, uint32(l0))) = f
		m.G0 = b + 2256
		return
	}
b:
	return
}
func Fn7131(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, d, k, l, n, o, p int32
	var q, r float64
	var s, e, t, c, u, v, w, x, y, z, f int64
	_ = n
	g = m.G0
	b = g - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+208)) < 131073 {
		goto a
	}
	Fn8678(m, b+208)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	d = j + l1
	q = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = q
	s = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = s
	r = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = r
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	t = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = t
	Fn10157(m, b+160, b+80, 97168, 5447688)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	n = Fn10113(m, l+7278, l1)
	a = m.M
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	w = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	Fn7122(m, b+96, b+64, o, b+48, b+32, b+16, b)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		f = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
		*(*int64)(unsafe.Add(a, uint32(l0))) = f
		m.G0 = b + 2256
		return
	}
b:
	return
}
func Fn7132(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, d, k, l, n, o, p int32
	var q, r float64
	var s, e, t, c, u, v, w, x, y, z, f int64
	_ = n
	g = m.G0
	b = g - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+208)) < 131073 {
		goto a
	}
	Fn8678(m, b+208)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	d = j + l1
	q = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = q
	s = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = s
	r = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = r
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	t = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = t
	Fn10157(m, b+160, b+80, 97168, 5448048)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	n = Fn10113(m, l+7278, l1)
	a = m.M
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	w = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	Fn7122(m, b+96, b+64, o, b+48, b+32, b+16, b)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		f = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
		*(*int64)(unsafe.Add(a, uint32(l0))) = f
		m.G0 = b + 2256
		return
	}
b:
	return
}
func Fn7136(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, d, k, l, n, o, p int32
	var q, r float64
	var s, e, t, c, u, v, w, x, y, z, f int64
	_ = n
	g = m.G0
	b = g - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+208)) < 131073 {
		goto a
	}
	Fn8678(m, b+208)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	d = j + l1
	q = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = q
	s = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = s
	r = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = r
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	t = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = t
	Fn10157(m, b+160, b+80, 127168, 5451648)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	n = Fn10113(m, l+7278, l1)
	a = m.M
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	w = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	Fn7122(m, b+96, b+64, o, b+48, b+32, b+16, b)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		f = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
		*(*int64)(unsafe.Add(a, uint32(l0))) = f
		m.G0 = b + 2256
		return
	}
b:
	return
}
func Fn7150(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, g, h, i, j, k, e, l, n int32
	var c, o, p, q, r, s, t, u, d, v, w, x, y, z, A int64
	var B float64
	f = m.G0
	b = f - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(g-(b+160)) < 131073 {
		goto b
	}
	Fn8678(m, b+160)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	o = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	Fn10157(m, b+144, b+80, 97528, 3096600)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	j = Fn10129(m, b+64, 102344, 23)
	a = m.M
	if j == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	e = k + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(e)+880)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = s
	B = *(*float64)(unsafe.Add(a, uint32(e)+872))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = B
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	Fn10157(m, b+112, b+48, 133880, 3096672)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	v = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
d:
	m.G0 = b + 2208
	return
a:
	return
c:
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	goto d
}
func Fn7260(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var k, b, l, n, o, c, d, p, g, q, r, s int32
	var t, u float64
	var h, i, f, e, v, w, x, y, z, j int64
	k = m.G0
	b = k - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(l-(b+128)) < 131073 {
		goto a
	}
	Fn8678(m, b+128)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	c = Fn10114(m, l1, 2)
	a = m.M
	d = o + c
	t = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = t
	h = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(h)
	if uint32(base.I32_wrap_i64(h)) < 3 {
		goto c
	}
	Fn10056(m, c)
	a = m.M
c:
	u = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = u
	i = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(i)
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto d
	}
	Fn10056(m, c)
	a = m.M
d:
	p = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	q = Fn10113(m, g+2791, c)
	a = m.M
	f = 6
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(q)
	r = Fn10113(m, g+2794, p)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(r)
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	v = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	z = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	Fn9876(m, b+64, b+48, b+32, b+16, b)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		j = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
		*(*int64)(unsafe.Add(a, uint32(l0))) = j
		m.G0 = b + 2176
		return
	}
b:
	return
}
func Fn7283(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, n, e, c, o, f, p, q, r int32
	var g, h, i, s, t, d, j, u, v, w, x, y, z int64
	var A, B, C float64
	k = m.G0
	b = k - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(l-(b+128)) < 131073 {
		goto b
	}
	Fn8678(m, b+128)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	c = e + l1
	A = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = A
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	f = e + o
	B = *(*float64)(unsafe.Add(a, uint32(f)+3560))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = B
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	i = int64(*(*uint8)(unsafe.Add(a, uint32(f)+3568)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	s = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	t = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	Fn9900(m, b+112, b+48, b+32)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if d == 0 {
		goto e
	}
	if d != 7 {
		goto c
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+112))
	if base.I32_trunc_sat_f64_u(C) != 0 {
		goto c
	}
e:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
f:
	m.G0 = b + 2176
	return
a:
	return
c:
	if base.I32_wrap_i64(d) != 5 {
		goto g
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	Fn9238(m, b+64, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	y = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	goto f
g:
	w = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	Fn10157(m, b+64, b+16, 592344, 5811216)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn7366(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, b, n, o, c, f, d, p, q, g, r, h, s, t, u, i int32
	var v, w int32
	var x, y float64
	var e, j, z, k, A, B, C, D, E, F int64
	l = m.G0
	b = l - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(n-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	f = Fn10114(m, l2, 1)
	a = m.M
	d = c + f
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(c+p)))
	g = c + q
	x = *(*float64)(unsafe.Add(a, uint32(g)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = x
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	j = int64(*(*uint8)(unsafe.Add(a, uint32(g)+576)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	z = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	Fn9881(m, b+96, b+48, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+96))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = y
	k = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto c
	}
	Fn10056(m, f)
	a = m.M
c:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = Fn10113(m, t+4039, f)
	a = m.M
	i = c + h
	v = 6
	*(*uint8)(unsafe.Add(a, uint32(i)+64)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(i)+56)) = base.F64_convert_i32_u(u)
	Fn10056(m, h)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w == s {
		goto d
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
e:
	m.G0 = b + 2160
	return
b:
	return
d:
	E = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto e
}
func Fn7403(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, b, n, o, c, f, d, p, q, g, r, h, s, t, u, i int32
	var v, w int32
	var x, y float64
	var e, j, z, k, A, B, C, D, E, F int64
	l = m.G0
	b = l - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(n-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	f = Fn10114(m, l2, 1)
	a = m.M
	d = c + f
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(c+p)))
	g = c + q
	x = *(*float64)(unsafe.Add(a, uint32(g)+2904))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = x
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	j = int64(*(*uint8)(unsafe.Add(a, uint32(g)+2912)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	z = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	Fn9881(m, b+96, b+48, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+96))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = y
	k = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto c
	}
	Fn10056(m, f)
	a = m.M
c:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = Fn10113(m, t+4003, f)
	a = m.M
	i = c + h
	v = 6
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = base.F64_convert_i32_u(u)
	Fn10056(m, h)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w == s {
		goto d
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
e:
	m.G0 = b + 2160
	return
b:
	return
d:
	E = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto e
}
func Fn7425(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, p, q, g, c, d, r, e, f, s, h, i, j, t, u int32
	var v, w float64
	var x, y, z, A, k, l, B, C, D, E, n int64
	o = m.G0
	b = o - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(p-(b+96)) < 131073 {
		goto a
	}
	Fn8678(m, b+96)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
a:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	v = *(*float64)(unsafe.Add(a, uint32(l1)))
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if x == 7 {
		goto e
	}
	d = g
f:
	if d == 0 {
		e = g
		goto g
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = r
g:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[72])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + s
	i = f & 65535
	j = i << 3
	y = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	w = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = w
d:
	k = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	Fn9870(m, b+64, b+32, b+16, b)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		n = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
		*(*int64)(unsafe.Add(a, uint32(l0))) = n
		m.G0 = b + 2144
		return
	}
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(v)
	goto f
c:
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	Fn9162(m, b+64, b+48, 435984, 5848656)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn7467(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, p, q, g, c, d, r, e, f, s, h, i, j, t, u int32
	var v int32
	var k, w, x, y, z, l, n, A, B int64
	var C, D float64
	o = m.G0
	b = o - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(p-(b+96)) < 131073 {
		goto b
	}
	Fn8678(m, b+96)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	C = *(*float64)(unsafe.Add(a, uint32(l2)))
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if w == 7 {
		goto e
	}
	d = g
f:
	if d == 0 {
		e = g
		goto g
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = r
g:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[73])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + s
	i = f & 65535
	j = i << 3
	x = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	D = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = D
d:
	l = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	Fn10157(m, b+64, b+16, 97528, 3556104)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	Fn7460(m, l0, b)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		m.G0 = b + 2144
		return
	}
a:
	return
e:
	d = base.I32_trunc_sat_f64_u(C)
	goto f
c:
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9162(m, b+48, b+32, 245536, 3556032)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn7536(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, b, n, o, c, f, d, p, q, g, r, h, s, t, u, i int32
	var v, w int32
	var x, y float64
	var e, j, z, k, A, B, C, D, E, F int64
	l = m.G0
	b = l - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(n-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	f = Fn10114(m, l2, 1)
	a = m.M
	d = c + f
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(c+p)))
	g = c + q
	x = *(*float64)(unsafe.Add(a, uint32(g)+2760))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = x
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	j = int64(*(*uint8)(unsafe.Add(a, uint32(g)+2768)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	z = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	Fn9881(m, b+96, b+48, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+96))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = y
	k = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto c
	}
	Fn10056(m, f)
	a = m.M
c:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = Fn10113(m, t+4441, f)
	a = m.M
	i = c + h
	v = 6
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = base.F64_convert_i32_u(u)
	Fn10056(m, h)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w == s {
		goto d
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
e:
	m.G0 = b + 2160
	return
b:
	return
d:
	E = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto e
}
func Fn7555(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var k, b, l, n, f, d, e, o, g, p, q, r, s, t, u int32
	var v, w float64
	var h, c, x, i, y, z, A, B, j int64
	k = m.G0
	b = k - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(l-(b+112)) < 131073 {
		goto b
	}
	Fn8678(m, b+112)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	d = Fn10114(m, l1, 1)
	a = m.M
	e = f + d
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	g = f + o
	v = *(*float64)(unsafe.Add(a, uint32(g)+824))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = v
	h = int64(*(*uint8)(unsafe.Add(a, uint32(g)+832)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	x = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	Fn9881(m, b+80, b+48, b+32)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+80))
	i = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = w
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto c
	}
	Fn10056(m, d)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = Fn10113(m, r+5033, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(s)
	if q != 0 {
		goto d
	}
	Fn10017(m, 42, 96824)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn9166(m, b+80, b+16, 96504, b, 4498944, 1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	m.G0 = b + 2160
	return
}
func Fn7593(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, b, n, o, c, f, d, p, q, g, r, h, s, t, u, i int32
	var v, w int32
	var x, y float64
	var e, j, z, k, A, B, C, D, E, F int64
	l = m.G0
	b = l - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(n-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	f = Fn10114(m, l2, 1)
	a = m.M
	d = c + f
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(c+p)))
	g = c + q
	x = *(*float64)(unsafe.Add(a, uint32(g)+2760))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = x
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	j = int64(*(*uint8)(unsafe.Add(a, uint32(g)+2768)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	z = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	Fn9881(m, b+96, b+48, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+96))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = y
	k = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto c
	}
	Fn10056(m, f)
	a = m.M
c:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = Fn10113(m, t+4464, f)
	a = m.M
	i = c + h
	v = 6
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = base.F64_convert_i32_u(u)
	Fn10056(m, h)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w == s {
		goto d
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
e:
	m.G0 = b + 2160
	return
b:
	return
d:
	E = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto e
}
func Fn7742(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, q, r, f, g, c, d, s, e, h, t, j, k, l, u int32
	var n, o, v, w int32
	var x, y float64
	var z, A, B, C, D, i int64
	p = m.G0
	b = p - 2080
	m.G0 = b
	if 33030144 <= uint32(b+32) {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(q-(b+32)) < 131073 {
		goto a
	}
	Fn8678(m, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
a:
	f = 0
	g = Fn10114(m, f, 1)
	a = m.M
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	x = *(*float64)(unsafe.Add(a, uint32(l1)))
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if z == 7 {
		goto d
	}
	d = f
e:
	if d == 0 {
		e = f
		goto f
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = s
f:
	if e == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[74])))
	if int32(uint32(h)>>16) != e {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	j = c + t
	k = h & 65535
	l = k << 3
	A = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	n = j + l + h&65528 + 8
	i = A
g:
	y = *(*float64)(unsafe.Add(a, uint32(n)))
	o = c + g
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(o)+8)) = y
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto h
	}
	Fn10056(m, g)
	a = m.M
h:
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	w = Fn10113(m, v+4171, g)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(w)
	m.G0 = b + 2080
	return
b:
	return
d:
	d = base.I32_trunc_sat_f64_u(x)
	goto e
c:
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	Fn9162(m, b+16, b, 486384, 4346376)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+24))
	n = b + 16
	i = D
	goto g
}
func Fn7792(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, b, n, o, c, f, d, p, q, g, r, h, s, t, u, i int32
	var v, w int32
	var x, y float64
	var e, j, z, k, A, B, C, D, E, F int64
	l = m.G0
	b = l - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(n-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	f = Fn10114(m, l2, 1)
	a = m.M
	d = c + f
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(c+p)))
	g = c + q
	x = *(*float64)(unsafe.Add(a, uint32(g)+3288))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = x
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	j = int64(*(*uint8)(unsafe.Add(a, uint32(g)+3296)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	z = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	Fn9881(m, b+96, b+48, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+96))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = y
	k = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto c
	}
	Fn10056(m, f)
	a = m.M
c:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = Fn10113(m, t+4329, f)
	a = m.M
	i = c + h
	v = 6
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = base.F64_convert_i32_u(u)
	Fn10056(m, h)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w == s {
		goto d
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
e:
	m.G0 = b + 2160
	return
b:
	return
d:
	E = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto e
}
func Fn7851(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, b, n, o, c, f, d, p, q, g, r, h, s, t, u, i int32
	var v, w int32
	var x, y float64
	var e, j, z, k, A, B, C, D, E, F int64
	l = m.G0
	b = l - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(n-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	f = Fn10114(m, l2, 1)
	a = m.M
	d = c + f
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(c+p)))
	g = c + q
	x = *(*float64)(unsafe.Add(a, uint32(g)+1816))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = x
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	j = int64(*(*uint8)(unsafe.Add(a, uint32(g)+1824)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	z = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	Fn9881(m, b+96, b+48, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+96))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = y
	k = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto c
	}
	Fn10056(m, f)
	a = m.M
c:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = Fn10113(m, t+4581, f)
	a = m.M
	i = c + h
	v = 6
	*(*uint8)(unsafe.Add(a, uint32(i)+32)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = base.F64_convert_i32_u(u)
	Fn10056(m, h)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w == s {
		goto d
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
e:
	m.G0 = b + 2160
	return
b:
	return
d:
	E = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto e
}
func Fn7928(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, b, n, o, c, f, d, p, q, g, r, h, s, t, u, i int32
	var v, w int32
	var x, y float64
	var e, j, z, k, A, B, C, D, E, F int64
	l = m.G0
	b = l - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(n-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	f = Fn10114(m, l2, 1)
	a = m.M
	d = c + f
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(c+p)))
	g = c + q
	x = *(*float64)(unsafe.Add(a, uint32(g)+1576))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = x
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	j = int64(*(*uint8)(unsafe.Add(a, uint32(g)+1584)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	z = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	Fn9881(m, b+96, b+48, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+96))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = y
	k = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto c
	}
	Fn10056(m, f)
	a = m.M
c:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = Fn10113(m, t+4007, f)
	a = m.M
	i = c + h
	v = 6
	*(*uint8)(unsafe.Add(a, uint32(i)+48)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = base.F64_convert_i32_u(u)
	Fn10056(m, h)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w == s {
		goto d
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
e:
	m.G0 = b + 2160
	return
b:
	return
d:
	E = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto e
}
func Fn8030(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, o, p, q, r, s int32
	var t, d, c, e, f float64
	var g, h, u, v, i, j, w, x int64
	k = m.G0
	b = k - 2128
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(l-(b+64)) < 131073 {
		goto b
	}
	Fn8678(m, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o != 0 {
		goto c
	}
	t = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(t) != 0 {
		goto c
	}
	c = float64(0)
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	e = float64(0)
	if base.F64_gt(c, e)|base.F64_lt(c, e) != 1 {
		goto e
	}
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = i
	j = 4691799596723077120
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = j
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	r = Fn10149(m, b+16, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if r < 1 {
		goto f
	}
	f = float64(0)
g:
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
e:
	m.G0 = b + 2128
	return
a:
	return
c:
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = g
	h = 4658850669212467200
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = h
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	p = Fn10149(m, b+48, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if uint32(p) < 2 {
		goto h
	}
	d = float64(0)
i:
	c = d
	goto d
h:
	d = float64(1)
	goto i
f:
	f = float64(1)
	goto g
}
func Fn8046(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, b, n, o, c, f, d, p, q, g, r, h, s, t, u, i int32
	var v, w int32
	var x, y float64
	var e, j, z, k, A, B, C, D, E, F int64
	l = m.G0
	b = l - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(n-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	f = Fn10114(m, l2, 1)
	a = m.M
	d = c + f
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(c+p)))
	g = c + q
	x = *(*float64)(unsafe.Add(a, uint32(g)+2904))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = x
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	j = int64(*(*uint8)(unsafe.Add(a, uint32(g)+2912)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	z = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	Fn9881(m, b+96, b+48, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+96))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = y
	k = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto c
	}
	Fn10056(m, f)
	a = m.M
c:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = Fn10113(m, t+4033, f)
	a = m.M
	i = c + h
	v = 6
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = base.F64_convert_i32_u(u)
	Fn10056(m, h)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w == s {
		goto d
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
e:
	m.G0 = b + 2160
	return
b:
	return
d:
	E = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto e
}
func Fn8253(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, b, n, o, c, f, d, p, q, g, r, h, s, t, u, i int32
	var v, w int32
	var x, y float64
	var e, j, z, k, A, B, C, D, E, F int64
	l = m.G0
	b = l - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(n-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	f = Fn10114(m, l2, 1)
	a = m.M
	d = c + f
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(c+p)))
	g = c + q
	x = *(*float64)(unsafe.Add(a, uint32(g)+2488))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = x
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	j = int64(*(*uint8)(unsafe.Add(a, uint32(g)+2496)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	z = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	Fn9881(m, b+96, b+48, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+96))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = y
	k = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto c
	}
	Fn10056(m, f)
	a = m.M
c:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = Fn10113(m, t+4694, f)
	a = m.M
	i = c + h
	v = 6
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = base.F64_convert_i32_u(u)
	Fn10056(m, h)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w == s {
		goto d
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
e:
	m.G0 = b + 2160
	return
b:
	return
d:
	E = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto e
}
func Fn8312(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var g, a, h, i, j, c, k, l, n int32
	var o, p float64
	var d, e, f, q, r, s, t, u, v, w, x, y, z int64
	g = m.G0
	a = g - 2240
	m.G0 = a
	if 33030144 <= uint32(a+192) {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(h-(a+192)) < 131073 {
		goto b
	}
	Fn8678(m, a+192)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(b, _consts[0]))
	c = j + l1
	o = *(*float64)(unsafe.Add(b, uint32(c)+248))
	*(*float64)(unsafe.Add(b, uint32(a)+176)) = o
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = d
	p = *(*float64)(unsafe.Add(b, uint32(c)+uint32(_consts[75])))
	e = int64(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[76]))))
	f = int64(*(*uint8)(unsafe.Add(b, uint32(c)+256)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = e
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = q
	r = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	s = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	t = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = r
	Fn9876(m, a+144, a+96, a+80, a+64, a+48)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = v
	Fn10157(m, a+128, a+32, 609056, 6185328)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = z
	Fn9881(m, l0, a+16, a)
	b = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = a + 2240
		return
	}
a:
	return
}
func Fn8355(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, i, j, k, l int32
	var n, o, p, q, r, s, t, u, v, w, x, y, z, A int64
	var c, d float64
	e = m.G0
	b = e - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(f-(b+144)) < 131073 {
		goto b
	}
	Fn8678(m, b+144)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	Fn9919(m, b+112, b+80)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	i = Fn10129(m, b+64, 216696, 5)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 2
	c = base.F64_convert_i32_s(i)
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = c
	d = float64(0)
	if base.F64_gt(c, d)|base.F64_lt(c, d) != 0 {
		goto c
	}
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	Fn9919(m, b+96, b+48)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	k = Fn10129(m, b+32, 870624, 9)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_s(k)
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l == 0 {
		goto d
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	Fn10004(m, l0, b+16, b)
	a = m.M
e:
	m.G0 = b + 2192
	return
a:
	return
d:
	z = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	goto e
}
func Fn8370(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, r, s, g, c, h, d, t, e, f, u, i, j, k, v int32
	var w int32
	var l, x, y, z, n, o, A, B int64
	var p, C float64
	q = m.G0
	b = q - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(r-(b+96)) < 131073 {
		goto a
	}
	Fn8678(m, b+96)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
a:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	h = c + l1
	l = int64(*(*uint8)(unsafe.Add(a, uint32(h)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	p = *(*float64)(unsafe.Add(a, uint32(h)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = p
	if l == 7 {
		goto e
	}
	d = g
f:
	if d == 0 {
		e = g
		goto g
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = t
g:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[77])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	i = c + u
	j = f & 65535
	k = j << 3
	x = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	C = *(*float64)(unsafe.Add(a, uint32(i+k+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = C
d:
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	A = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn9881(m, l0, b+16, b)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		m.G0 = b + 2144
		return
	}
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(p)
	goto f
c:
	y = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9162(m, b+48, b+32, 290344, 3291360)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn8434(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var k, a, l, n, o, c, p, q int32
	var r float64
	var d, e, f, g, h, i, j, s, t, u, v, w, x, y int64
	k = m.G0
	a = k - 2224
	m.G0 = a
	if 33030144 <= uint32(a+176) {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(l-(a+176)) < 131073 {
		goto a
	}
	Fn8678(m, a+176)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	o = *(*int32)(unsafe.Add(b, _consts[0]))
	c = o + l1
	r = *(*float64)(unsafe.Add(b, uint32(c)+uint32(_consts[78])))
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = r
	d = 4680774381314506752
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = d
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = e
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = f
	g = 7
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	h = 4688312220717678592
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = h
	i = 195
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = i
	j = int64(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[79]))))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = i
	s = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = s
	Fn9511(m, a+144, a+80, a+64, a+48, a+32)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if q == 0 {
		goto c
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = v
	w = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = w
	Fn10004(m, l0, a+16, a)
	b = m.M
d:
	m.G0 = a + 2224
	return
b:
	return
c:
	x = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(l0))) = y
	goto d
}
func Fn8469(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, q, r, g, c, d, s, e, f, t, h, i, j, u, v int32
	var w, x float64
	var y, z, A, B, k, l, n, o, C, D int64
	p = m.G0
	b = p - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(q-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
a:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	w = *(*float64)(unsafe.Add(a, uint32(l1)))
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if y == 7 {
		goto e
	}
	d = g
f:
	if d == 0 {
		e = g
		goto g
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = s
g:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[80])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + t
	i = f & 65535
	j = i << 3
	z = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	x = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = x
d:
	k = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		m.G0 = b + 2160
		return
	}
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(w)
	goto f
c:
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	Fn9162(m, b+80, b+48, 279584, 3384096)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn8502(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, n, c, d, o, p, q, r int32
	var e, f, g, h, s, t, u, v, w, x, y, z, A int64
	var B float64
	i = m.G0
	b = i - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(j-(b+128)) < 131073 {
		goto a
	}
	Fn8678(m, b+128)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	c = Fn10114(m, l, 1)
	a = m.M
	d = n + c
	e = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(e)
	B = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = B
	if uint32(base.I32_wrap_i64(e)) < 3 {
		goto c
	}
	Fn10056(m, c)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	p = Fn10113(m, o+392, c)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(p)
	f = 6
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	g = 4683611671069982720
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	s = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	Fn9183(m, b+80, b+64, b+48, b+32, 149226203)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r == 0 {
		goto d
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	Fn10004(m, l0, b+16, b)
	a = m.M
e:
	m.G0 = b + 2176
	return
b:
	return
d:
	z = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	goto e
}
func Fn8553(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, p, q, f, d, g, e, r, h, s, t, i, c, j, u int32
	var v int32
	var k, w, l, x, y, z int64
	var n, A, B, C, D float64
	o = m.G0
	b = o - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(p-(b+64)) < 131073 {
		goto a
	}
	Fn8678(m, b+64)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
a:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	d = f + l1
	n = *(*float64)(unsafe.Add(a, uint32(d)+8))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if g&127 != 67 {
		goto c
	}
	e = -32
d:
	r = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[68])))
	if r != base.I32_trunc_sat_f64_u(n) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[69]))) = 0
e:
	h = e + 4
	if h != 0 {
		e = h
		goto d
	}
c:
	A = *(*float64)(unsafe.Add(a, uint32(d)+40))
	B = *(*float64)(unsafe.Add(a, uint32(d)+24))
	C = *(*float64)(unsafe.Add(a, uint32(l2)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	i = 4
	Fn9120(m, l0, i)
	a = m.M
	D = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = f + base.I32_trunc_sat_f64_u(D)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(s)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = C
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = n
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = B
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = A
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(i)
	j = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[81])))
	if j != 0 {
		goto f
	}
	u = Fn10115(m, 125912)
	a = m.M
	l = 72
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(u)
	x = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	Fn9394(m, b+32, b+16, 2103144, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
g:
	m.G0 = b + 2112
	return
b:
	return
f:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(j)
	goto g
}
func Fn8614(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var e, a, f, g, h, i, j, k int32
	var c, d, l, n, o, p, q, r, s, t, u, v, w, x, y, z int64
	e = m.G0
	a = e - 2224
	m.G0 = a
	if 33030144 <= uint32(a+176) {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(f-(a+176)) < 131073 {
		goto b
	}
	Fn8678(m, a+176)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	c = 4683840094610653184
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	d = 195
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = d
	l = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = l
	n = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	Fn9900(m, a+160, a+96, a+80)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = p
	Fn10157(m, a+144, a+64, 453800, 4044840)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = t
	Fn9881(m, a+128, a+48, a+32)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if k == 0 {
		goto c
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = v
	w = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = w
	x = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = x
	Fn10004(m, l0, a+16, a)
	b = m.M
d:
	m.G0 = a + 2224
	return
a:
	return
c:
	y = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(l0))) = z
	goto d
}
func Fn8812(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, e, f, g int32
	var h float64
	var c, i, j, k int64
	d = m.G0
	b = d - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e == 30 {
		goto a
	}
	Fn10017(m, 42, 60184)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(h))
	c = 11
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	i = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn8801(m, l0, b+16, b)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		m.G0 = b + 48
		return
	}
b:
	return
}
func Fn8876(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var u, c, j, f, k, v, l, n, w, x, y int32
	var z, b, o, g, p, A, B, d, h, q, r, e, s, t, i float64
	var C, D int64
	u = m.G0
	c = u - 32
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	z = *(*float64)(unsafe.Add(a, uint32(l1)))
	f = base.I32_trunc_sat_f64_u(z)
	k = *(*int32)(unsafe.Add(a, uint32(j+f)))
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v != 1 {
		goto a
	}
	b = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_ge(b, float64(0)) == 0 {
		goto a
	}
	if base.F64_lt(b, base.F64_convert_i32_s(k)) == 0 {
		goto a
	}
	if base.F64_lt(base.F64_abs(b), float64(9.223372036854776e+18)) == 0 {
		goto d
	}
	n = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b))
e:
	t = base.F64_add(base.F64_convert_i32_u(f), base.F64_convert_i32_s(n))
f:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(j+base.I32_trunc_sat_f64_u(t))+4)))
	i = base.F64_convert_i32_u(y)
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = c + 32
	return
a:
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w != 1 {
		goto g
	}
	A = *(*float64)(unsafe.Add(a, uint32(l2)))
	d = A
h:
	h = float64(0)
	if base.F64_gt(d, h)|base.F64_lt(d, h) != 1 {
		e = h
		goto b
	}
	if base.F64_ne(base.F64_abs(d), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto i
	}
	e = d
b:
	s = math.Float64frombits(uint64(0x7ff8000000000000))
	if base.F64_lt(e, float64(0)) != 0 {
		i = s
		goto c
	}
	if base.F64_ge(e, base.F64_convert_i32_s(k)) != 0 {
		i = s
		goto c
	}
	t = base.F64_add(e, base.F64_convert_i32_u(f))
	goto f
d:
	if 9218868437227405311 < base.I64_reinterpret_f64(b)&9223372036854775807 {
		l = 0
		goto j
	}
	o = float64(4.294967296e+09)
	g = base.F64_copysign(base.F64_sub(b, base.F64_mul(base.F64_trunc(base.F64_mul(b, float64(2.3283064365386963e-10))), o)), b)
	if base.F64_lt(g, float64(0)) != 0 {
		goto k
	}
	p = g
l:
	l = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p))
j:
	n = l
	goto e
k:
	p = base.F64_add(g, o)
	goto l
g:
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = D
	Fn9062(m, c+16, c)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		B = *(*float64)(unsafe.Add(a, uint32(c)+16))
		d = B
		goto h
	}
	return
i:
	q = float64(0)
	r = base.F64_trunc(d)
	if base.F64_eq(r, q) != 0 {
		e = q
		goto b
	}
	e = r
	goto b
}
func Fn8913(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, b, h, t, i, e, j, f, u, v, w, k, l, d, n, g int32
	var o, p, q, x, y int32
	var z, A, c float64
	var B, r, C, D, E int64
	s = m.G0
	b = s - 64
	m.G0 = b
	if l2 <= l1+4 {
		goto e
	}
	h = 0
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	z = *(*float64)(unsafe.Add(a, uint32(l0)))
	i = t + base.I32_trunc_sat_f64_u(z)
	B = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	e = h
	j = h
f:
	f = l1 + e
	if B != 195 {
		goto a
	}
	if f < 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u <= f {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i+l1+4+e))))
	c = base.F64_convert_i32_u(v)
g:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto b
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto b
	}
	d = base.I32_trunc_sat_f64_s(c)
h:
	n = d + -48
	if uint32(n) < 10 {
		g = n
		goto c
	}
	if 5 < uint32(d+-65) {
		goto i
	}
	g = d + -55
c:
	o = 4
	p = g | j<<(uint(o)%32)
	q = e + 1
	if q != o {
		e = q
		j = p
		goto f
	}
	m.G0 = b + 64
	return p
j:
	Fn10017(m, 44, 53784)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 44, 53784)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_s(f)
	C = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	D = *(*int64)(unsafe.Add(a, uint32(l0)))
	E = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	Fn8876(m, b+48, b+16, b)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		A = *(*float64)(unsafe.Add(a, uint32(b)+48))
		c = A
		goto g
	}
d:
	return 0
b:
	if base.F64_lt(c, float64(0)) != 0 {
		goto k
	}
	k = 2147483647
l:
	if base.F64_ne(c, c) != 0 {
		goto m
	}
	l = k
n:
	d = l
	goto h
k:
	k = -2147483648
	goto l
m:
	l = 0
	goto n
i:
	if 5 < uint32(d+-97) {
		goto j
	}
	g = d + -87
	goto c
}
func Fn9082(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, d, H, I, s, J, K, L, N int64
	var O, b, t, P, u, Q, g, R, c, S, T, v, w, x, h, j int32
	var y, k, l, n, z, o, A, B, p, U, C, D, V, W, f, E int32
	var X, Y, Z int32
	var aa, i, ab, ac, F, q, G, e float64
	r = 0
	O = m.G0
	b = O - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t == 1 {
		goto e
	}
	if t != 35 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = *(*int64)(unsafe.Add(a, uint32(P+base.I32_trunc_sat_f64_u(aa))))
	if 18444492273895866367 < uint64(d) {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
a:
	H = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l1))) = I
e:
	i = *(*float64)(unsafe.Add(a, uint32(l1)))
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if s != 1 {
		goto h
	}
	ab = *(*float64)(unsafe.Add(a, uint32(l2)))
	F = ab
i:
	q = base.F64_trunc(F)
	if base.F64_lt(q, float64(0)) != 0 {
		goto b
	}
	if base.F64_gt(q, float64(100)) != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	g = base.I32_trunc_sat_f64_s(q)
	R = m.G0
	c = R - 160
	m.G0 = c
	if base.F64_lt(base.F64_abs(i), float64(1e+21)) != 0 {
		goto j
	}
	Fn10136(m, l0, i)
	a = m.M
k:
	m.G0 = c + 160
	m.G0 = b + 32
	return
b:
	Fn10017(m, 45, 58584)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 58520)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if d&4398046511104 != 0 {
		u = b + 16
		*(*int64)(unsafe.Add(a, uint32(u)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(u))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto a
h:
	if base.I32_wrap_i64(s) != 1 {
		goto l
	}
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = K
m:
	ac = *(*float64)(unsafe.Add(a, uint32(b)+16))
	F = ac
	goto i
l:
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	Fn9062(m, b+16, b)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		goto m
	}
c:
	return
j:
	G = float64(0)
	if base.F64_eq(i, G) != 0 {
		goto n
	}
	e = i
o:
	S = Fn10132(m, e, g)
	a = m.M
	if S != 0 {
		goto p
	}
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	T = Fn9982(m, c+32, 128, 33554642, c)
	a = m.M
	f = T
d:
	E = Fn10121(m, f)
	a = m.M
	if f == 0 {
		goto q
	}
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, X+E+4, c+32, f)
q:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(E)
	goto k
p:
	v = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g + v
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = e
	w = c + 32
	x = w | v
	h = base.F64_lt(e, float64(0))
	if h != 0 {
		goto r
	}
	j = w
s:
	y = Fn9982(m, c+32, 128, 33554642, c+16)
	a = m.M
	if g != 0 {
		goto t
	}
	k = -2
u:
	l = y + k
	n = l - h
	if n < 1 {
		goto v
	}
	if h != 0 {
		goto w
	}
	z = 0
x:
	o = y + k + z + 1
y:
	A = j + o
	B = A + -2
	p = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if p == 46 {
		goto z
	}
	if p != 57 {
		goto A
	}
	U = 48
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(U)
z:
	C = o + -1
	if 1 < uint32(C) {
		o = C
		goto y
	}
v:
	if n == 0 {
		goto B
	}
	if base.F64_lt(e, float64(0)) != 0 {
		goto C
	}
	D = x
D:
	base.MemoryCopy(m, D, j, n)
B:
	V = 49
	*(*uint8)(unsafe.Add(a, uint32(c+32|h))) = uint8(V)
	f = l + 1
	goto d
n:
	e = G
	goto o
r:
	j = x
	goto s
A:
	W = p + 1
	*(*uint8)(unsafe.Add(a, uint32(A+-2))) = uint8(W)
	f = l
	goto d
t:
	k = -1
	goto u
w:
	z = -1
	goto x
C:
	D = c + 32 | 2
	goto D
}
func Fn9250(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ad, ae, b, l, af, u, i, n, o, v, w, x, ag, ah, c, ai int32
	var y, p, aj, z, d, ak, al, A, B, am, an, ao, C, D, E, F int32
	var G, ap, aq, H, j, I, J, q, k, r, ar, as, e, at, K, s int32
	var au, L, f, av, aw, N, O, ax, ay, az, aA, P, Q, R, S, aB int32
	var aC, T, U int32
	var aD, t, g, V, W, X, Y, h, Z, aa, aE float64
	var aF, ab, aG, ac int64
	_, _, _, _, _, _, _, _ = ag, am, an, ap, ar, ax, ay, aB
	ad = 0
	ae = m.G0
	b = ae - 16
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, _consts[82]))
	if l1 < 1 {
		k = ad
		r = l
		goto a
	}
	af = 0
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	aD = *(*float64)(unsafe.Add(a, _consts[83]))
	i = u + l0<<3
	n = l0 + 1
	o = af
	v = l
	t = aD
f:
	w = base.I32_trunc_sat_f64_u(t)
	x = *(*int32)(unsafe.Add(a, uint32(i+w)))
	if x <= o {
		j = v
		Y = t
		I = w
		goto g
	}
	ag = 0
	ah = m.G0
	c = ah - 16
	m.G0 = c
	ai = *(*int32)(unsafe.Add(a, _consts[82]))
	y = (ai + 1) << 3
	p = *(*int32)(unsafe.Add(a, _consts[84]))
	if y <= p {
		goto h
	}
	if p != 0 {
		goto i
	}
	g = float64(4096)
j:
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto b
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto b
	}
	z = base.I32_trunc_sat_f64_s(g)
k:
	d = z
l:
	if d < y {
		d = d << 1
		goto l
	}
	Fn8829(m, c, d)
	a = m.M
	aF = *(*int64)(unsafe.Add(a, uint32(c)+8))
	V = *(*float64)(unsafe.Add(a, uint32(c)))
	W = *(*float64)(unsafe.Add(a, _consts[83]))
	if base.F64_eq(W, float64(0)) != 0 {
		goto c
	}
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[82]))
	A = al << 3
	if A == ak {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, B+base.I32_trunc_sat_f64_u(V), B+base.I32_trunc_sat_f64_u(W), A)
c:
	*(*int64)(unsafe.Add(a, _consts[85])) = aF
	am = 0
	*(*float64)(unsafe.Add(a, _consts[83])) = V
	*(*int32)(unsafe.Add(a, _consts[84])) = d
h:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(b))) = ab
	m.G0 = c + 16
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[82]))
	X = *(*float64)(unsafe.Add(a, _consts[83]))
	C = base.I32_trunc_sat_f64_u(X)
	D = ao<<3 + C
	E = 2147483647
	if uint32(D) < uint32(E) {
		goto m
	}
	F = E
n:
	G = u + F
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = x + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = o
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[82]))
	H = aq + 1
	*(*int32)(unsafe.Add(a, _consts[82])) = H
	j = H
	Y = X
	I = C
g:
	J = *(*int32)(unsafe.Add(a, uint32(i+I+4)))
	q = J + 1
	if l2 <= J {
		k = q
		r = j
		goto a
	}
	if n < l1+l0 {
		i = i + 8
		n = n + 1
		o = q
		v = j
		t = Y
		goto f
	}
	k = q
	r = j
a:
	if l2 < k {
		U = r
		goto o
	}
	ar = 0
	as = m.G0
	e = as - 16
	m.G0 = e
	at = *(*int32)(unsafe.Add(a, _consts[82]))
	K = (at + 1) << 3
	s = *(*int32)(unsafe.Add(a, _consts[84]))
	if K <= s {
		goto p
	}
	if s != 0 {
		goto q
	}
	h = float64(4096)
r:
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto d
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto d
	}
	L = base.I32_trunc_sat_f64_s(h)
s:
	f = L
t:
	if f < K {
		f = f << 1
		goto t
	}
	Fn8829(m, e, f)
	a = m.M
	aG = *(*int64)(unsafe.Add(a, uint32(e)+8))
	Z = *(*float64)(unsafe.Add(a, uint32(e)))
	aa = *(*float64)(unsafe.Add(a, _consts[83]))
	if base.F64_eq(aa, float64(0)) != 0 {
		goto e
	}
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[82]))
	N = aw << 3
	if N == av {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, O+base.I32_trunc_sat_f64_u(Z), O+base.I32_trunc_sat_f64_u(aa), N)
e:
	*(*int64)(unsafe.Add(a, _consts[85])) = aG
	ax = 0
	*(*float64)(unsafe.Add(a, _consts[83])) = Z
	*(*int32)(unsafe.Add(a, _consts[84])) = f
p:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	m.G0 = e + 16
	ay = 0
	az = *(*int32)(unsafe.Add(a, _consts[0]))
	aA = *(*int32)(unsafe.Add(a, _consts[82]))
	aE = *(*float64)(unsafe.Add(a, _consts[83]))
	P = aA<<3 + base.I32_trunc_sat_f64_u(aE)
	Q = 2147483647
	if uint32(P) < uint32(Q) {
		goto u
	}
	R = Q
v:
	S = az + R
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(S))) = k
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[82]))
	T = aC + 1
	*(*int32)(unsafe.Add(a, _consts[82])) = T
	U = T
o:
	m.G0 = b + 16
	return U - l
b:
	aj = Fn10005(m, g)
	a = m.M
	z = aj
	goto k
i:
	g = base.F64_convert_i32_s(p)
	goto j
m:
	F = D
	goto n
d:
	au = Fn10005(m, h)
	a = m.M
	L = au
	goto s
q:
	h = base.F64_convert_i32_s(s)
	goto r
u:
	R = P
	goto v
}
func Fn9330(m *base.Module, l0 float64, l1 float64) float64 {
	j := m.M
	var C, t, u, v int64
	var w, D, U, x, f, k, E, F, r, l, s, V, y, g, n, G int32
	var H, I, h, a, z, b, J, K, W, X, L, N, o, Y, e, O float64
	var P, i, c, A, d, Q, R, Z, aa, S, T, p, q, ab, B float64
	if base.F64_eq(l1, l1)&base.F64_eq(l0, l0) == 0 {
		return base.F64_add(l0, l1)
	}
	C = base.I64_reinterpret_f64(l1)
	w = base.I32_wrap_i64(int64(uint64(C) >> 32))
	D = base.I32_wrap_i64(C)
	if w+-1072693248|D != 0 {
		goto f
	}
	U = m.G0
	x = U - 16
	m.G0 = x
	t = base.I64_reinterpret_f64(l0)
	f = base.I32_wrap_i64(int64(uint64(t)>>32)) & 2147483647
	if uint32(f) < 1141899264 {
		goto g
	}
	if -1 < t {
		goto h
	}
	H = float64(-1.5707963267948966)
i:
	if base.F64_ne(l0, l0) != 0 {
		goto j
	}
	I = H
k:
	o = I
a:
	m.G0 = x + 16
	return o
f:
	F = int32(uint32(w)>>30) & 2
	u = base.I64_reinterpret_f64(l0)
	r = F | base.I32_wrap_i64(int64(uint64(u)>>63))
	l = base.I32_wrap_i64(int64(uint64(u)>>32)) & 2147483647
	if l|base.I32_wrap_i64(u) != 0 {
		goto l
	}
	switch r {
	default:
		B = l0
	case 2:
		goto m
	case 3:
		goto n
	}
e:
	return B
g:
	if 1071382527 < uint32(f) {
		goto o
	}
	if uint32(f) < 1044381696 {
		goto p
	}
	a = l0
	k = 0
b:
	z = base.F64_mul(a, a)
	b = base.F64_mul(z, z)
	J = base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(-0.036531572744216916)), float64(-0.058335701337905735))), float64(-0.0769187620504483))), float64(-0.11111110405462356))), float64(-0.19999999999876483)))
	K = base.F64_mul(z, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(0.016285820115365782)), float64(0.049768779946159324))), float64(0.06661073137387531))), float64(0.09090887133436507))), float64(0.14285714272503466))), float64(0.3333333333333293)))
	if uint32(f) <= 1071382527 {
		goto q
	}
	E = k << 3
	W = *(*float64)(unsafe.Add(j, uint32(E)+uint32(_consts[86])))
	X = *(*float64)(unsafe.Add(j, uint32(E)+uint32(_consts[87])))
	L = base.F64_sub(W, base.F64_sub(base.F64_sub(base.F64_mul(a, base.F64_add(J, K)), X), a))
	if -1 < t {
		goto r
	}
	N = base.F64_neg(L)
s:
	o = N
	goto a
h:
	H = float64(1.5707963267948966)
	goto i
j:
	I = l0
	goto k
o:
	h = base.F64_abs(l0)
	if uint32(f) < 1072889856 {
		goto t
	}
	if 1073971200 <= uint32(f) {
		goto u
	}
	a = base.F64_div(base.F64_add(h, float64(-1.5)), base.F64_add(base.F64_mul(h, float64(1.5)), float64(1)))
	k = 2
	goto b
p:
	if 1048575 < uint32(f) {
		o = l0
		goto a
	}
	*(*float32)(unsafe.Add(j, uint32(x)+12)) = base.F32_demote_f64(l0)
	o = l0
	goto a
v:
	a = base.F64_div(base.F64_add(base.F64_add(h, h), float64(-1)), base.F64_add(h, float64(2)))
	k = 0
	goto b
u:
	a = base.F64_div(float64(-1), h)
	k = 3
	goto b
t:
	if uint32(f) < 1072037888 {
		goto v
	}
	a = base.F64_div(base.F64_add(h, float64(-1)), base.F64_add(h, float64(1)))
	k = 1
	goto b
q:
	o = base.F64_sub(a, base.F64_mul(a, base.F64_add(J, K)))
	goto a
r:
	N = L
	goto s
l:
	s = w & 2147483647
	if s|D != 0 {
		goto w
	}
	return base.F64_copysign(float64(1.5707963267948966), l0)
n:
	return float64(-3.141592653589793)
m:
	return float64(3.141592653589793)
w:
	if s != 2146435072 {
		goto x
	}
	if l == 2146435072 {
		Y = *(*float64)(unsafe.Add(j, uint32(r<<3)+uint32(_consts[88])))
		return Y
	}
	ab = *(*float64)(unsafe.Add(j, uint32(r<<3)+uint32(_consts[89])))
	B = ab
	goto e
x:
	if l == 2146435072 {
		goto y
	}
	if uint32(l) <= uint32(s+67108864) {
		goto z
	}
y:
	return base.F64_copysign(float64(1.5707963267948966), l0)
z:
	if F == 0 {
		goto A
	}
	if uint32(l+67108864) < uint32(s) {
		q = float64(0)
		goto B
	}
A:
	e = base.F64_abs(base.F64_div(l0, l1))
	V = m.G0
	y = V - 16
	m.G0 = y
	v = base.I64_reinterpret_f64(e)
	g = base.I32_wrap_i64(int64(uint64(v)>>32)) & 2147483647
	if uint32(g) < 1141899264 {
		goto C
	}
	if -1 < v {
		goto D
	}
	O = float64(-1.5707963267948966)
E:
	if base.F64_ne(e, e) != 0 {
		goto F
	}
	P = O
G:
	p = P
c:
	m.G0 = y + 16
	q = p
B:
	switch r {
	default:
		B = q
		goto e
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto J
	}
C:
	if 1071382527 < uint32(g) {
		goto K
	}
	if uint32(g) < 1044381696 {
		goto L
	}
	c = e
	n = 0
d:
	A = base.F64_mul(c, c)
	d = base.F64_mul(A, A)
	Q = base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(-0.036531572744216916)), float64(-0.058335701337905735))), float64(-0.0769187620504483))), float64(-0.11111110405462356))), float64(-0.19999999999876483)))
	R = base.F64_mul(A, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(0.016285820115365782)), float64(0.049768779946159324))), float64(0.06661073137387531))), float64(0.09090887133436507))), float64(0.14285714272503466))), float64(0.3333333333333293)))
	if uint32(g) <= 1071382527 {
		goto M
	}
	G = n << 3
	Z = *(*float64)(unsafe.Add(j, uint32(G)+uint32(_consts[86])))
	aa = *(*float64)(unsafe.Add(j, uint32(G)+uint32(_consts[87])))
	S = base.F64_sub(Z, base.F64_sub(base.F64_sub(base.F64_mul(c, base.F64_add(Q, R)), aa), c))
	if -1 < v {
		goto N
	}
	T = base.F64_neg(S)
O:
	p = T
	goto c
D:
	O = float64(1.5707963267948966)
	goto E
F:
	P = e
	goto G
K:
	i = base.F64_abs(e)
	if uint32(g) < 1072889856 {
		goto P
	}
	if 1073971200 <= uint32(g) {
		goto Q
	}
	c = base.F64_div(base.F64_add(i, float64(-1.5)), base.F64_add(base.F64_mul(i, float64(1.5)), float64(1)))
	n = 2
	goto d
L:
	if 1048575 < uint32(g) {
		p = e
		goto c
	}
	*(*float32)(unsafe.Add(j, uint32(y)+12)) = base.F32_demote_f64(e)
	p = e
	goto c
R:
	c = base.F64_div(base.F64_add(base.F64_add(i, i), float64(-1)), base.F64_add(i, float64(2)))
	n = 0
	goto d
Q:
	c = base.F64_div(float64(-1), i)
	n = 3
	goto d
P:
	if uint32(g) < 1072037888 {
		goto R
	}
	c = base.F64_div(base.F64_add(i, float64(-1)), base.F64_add(i, float64(1)))
	n = 1
	goto d
M:
	p = base.F64_sub(c, base.F64_mul(c, base.F64_add(Q, R)))
	goto c
N:
	T = S
	goto O
J:
	return base.F64_add(base.F64_add(q, float64(-1.2246467991473532e-16)), float64(-3.141592653589793))
I:
	return base.F64_sub(float64(3.141592653589793), base.F64_add(q, float64(-1.2246467991473532e-16)))
H:
	return base.F64_neg(q)
}
func Fn9771(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var i, a, j, k, l, n, o, p, q int32
	var r, s, d, c, e, f, g, h, t, u, v, w int64
	var x float64
	i = m.G0
	a = i - 2256
	m.G0 = a
	if 33030144 <= uint32(a+208) {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(j-(a+208)) < 131073 {
		goto b
	}
	Fn8678(m, a+208)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	r = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = r
	s = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = s
	Fn9691(m, a+192, a+96)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(a)+200))
	if n != 7 {
		goto c
	}
	x = *(*float64)(unsafe.Add(b, uint32(a)+192))
	if base.I32_trunc_sat_f64_u(x) != 0 {
		goto c
	}
	d = 6
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = d
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = c
	e = 7
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = e
	f = 4697521936270360576
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = f
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	h = 4680773281802878976
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	Fn9122(m, a+176, a+64, a+48, a+32, a+16)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a))) = u
	Fn10015(m, a)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	v = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = w
	Fn9770(m, l0, a+80)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.G0 = a + 2256
	return
}
func Fn9807(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, i, j, k, l, n, o, p int32
	var c, d, q, r, s, t, u, v, w, x, y, z int64
	var A, B float64
	e = m.G0
	b = e - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(f-(b+128)) < 131073 {
		goto b
	}
	Fn8678(m, b+128)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	d = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if d == c {
		goto c
	}
	if d != 7 {
		goto e
	}
	A = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(A) == 0 {
		goto c
	}
e:
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	Fn9691(m, b+112, b+64)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	Fn9692(m, b+96, b+48)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if j != 72 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 1
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	B = *(*float64)(unsafe.Add(a, uint32(b)+96))
	l = *(*int32)(unsafe.Add(a, uint32(k+base.I32_trunc_sat_f64_u(B))))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(l)
d:
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	Fn9877(m, l0, b+16, b)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		m.G0 = b + 2176
		return
	}
a:
	return
c:
	Fn10017(m, 42, 1110960)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	u = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	Fn9872(m, b+80, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn9853(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, e, f, g, l, n, o, A, p, q, r, h, i, s, t, u int32
	var c, v, w, j, d, x, y, B, k, z int32
	if l3 != 0 {
		goto d
	}
	b = 35128732
e:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if l1 != 0 {
		goto f
	}
	if e != 0 {
		goto a
	}
	return 0
d:
	b = l3
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	return -2
b:
	return k
a:
	B = 0
	*(*int32)(unsafe.Add(a, _consts[90])) = 25
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	k = -1
	goto b
f:
	if l2 == 0 {
		k = -2
		goto b
	}
	if e == 0 {
		goto g
	}
	h = l1
	i = e
	s = l2
h:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	u = int32(uint32(t) >> 3)
	if 7 < uint32(u+-16|(i>>26+u)) {
		goto a
	}
	c = s + -1
	v = i
	w = t
	j = h + 1
i:
	d = w&255 + -128 | v<<6
	if d < 0 {
		goto j
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if l0 == x {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
k:
	return l2 - c
g:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	g = base.I32_extend8_s(f)
	if g < 0 {
		goto l
	}
	if l0 == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
m:
	return base.B2i32(g != 0)
l:
	l = *(*int32)(unsafe.Add(a, _consts[91]))
	if l != 0 {
		o = l
		goto n
	}
	n = 35128704
	*(*int32)(unsafe.Add(a, _consts[91])) = n
	o = n
n:
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if A != 0 {
		goto o
	}
	if l0 == 0 {
		k = 1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g & 57343
	return 1
o:
	p = f + -194
	if 50 < uint32(p) {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[92])))
	r = l2 + -1
	if r == 0 {
		z = q
		goto c
	}
	h = l1 + 1
	i = q
	s = r
	goto h
j:
	if c == 0 {
		z = d
		goto c
	}
	y = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	if y < -64 {
		c = c + -1
		v = d
		w = y
		j = j + 1
		goto i
	}
	goto a
	goto a
}
func Fn9869(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, f, g, d, h, i, j, k int32
	var c, l, n, o, p, q, r, s, t, u, v, w, x, y, z, A int64
	var B int64
	e = m.G0
	b = e - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(f-(b+144)) < 131073 {
		goto c
	}
	Fn8678(m, b+144)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d == 195 {
		goto d
	}
	if d != 67 {
		goto e
	}
	l = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	Fn8877(m, l0, b+80, b+64)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	m.G0 = b + 2192
	return
a:
	return
e:
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	Fn10157(m, b+128, b+48, 1236688, 6357488)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
d:
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	Fn8876(m, l0, b+112, b+96)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9876(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, e, f, k, l, n, d, o, p int32
	var q, r, s, t, u, v, w, x, c, y, z, A, B, C, D int64
	var E float64
	_ = p
	g = m.G0
	b = g - 176
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h == 6 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	Fn9875(m, l0, b+128, b+112, b+96, b+80)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
c:
	m.G0 = b + 176
	return
d:
	n = m.G0
	d = n - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33554442
	*(*int32)(unsafe.Add(a, uint32(d))) = 33554836
	o = *(*int32)(unsafe.Add(a, _consts[93]))
	p = Fn9991(m, o, 33554854, d)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	E = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = base.I32_trunc_sat_f64_u(E)
	f = *(*int32)(unsafe.Add(a, uint32(j+e)))
	if 10033 <= uint32(f) {
		goto d
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	k = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[94])))
	m.T0[k].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, l0, base.I64_extend_i32_u(e)|8589934592, b+64, b+48, b+32, b+16, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto c
	}
b:
	return
}
func Fn9884(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, f, g, d, h, i, j, k int32
	var c, l, n, o, p, q, r, s, t, u, v, w, x, y, z, A int64
	var B int64
	e = m.G0
	b = e - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(f-(b+144)) < 131073 {
		goto c
	}
	Fn8678(m, b+144)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d == 195 {
		goto d
	}
	if d != 67 {
		goto e
	}
	l = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	Fn8953(m, l0, b+80, b+64)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	m.G0 = b + 2192
	return
a:
	return
e:
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	Fn10157(m, b+128, b+48, 1236720, 6358208)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
d:
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	Fn8878(m, l0, b+112, b+96)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9885(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, f, g, d, h, i, j, k int32
	var c, l, n, o, p, q, r, s, t, u, v, w, x, y, z, A int64
	var B int64
	e = m.G0
	b = e - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(f-(b+144)) < 131073 {
		goto c
	}
	Fn8678(m, b+144)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d == 195 {
		goto d
	}
	if d != 67 {
		goto e
	}
	l = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	Fn9498(m, l0, b+80, b+64)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	m.G0 = b + 2192
	return
a:
	return
e:
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	Fn10157(m, b+128, b+48, 1236736, 6358280)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
d:
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	Fn9459(m, l0, b+112, b+96)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9911(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, f, g, d, h, i, j, k int32
	var c, l, n, o, p, q, r, s, t, u, v, w, x, y, z, A int64
	var B int64
	e = m.G0
	b = e - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(f-(b+144)) < 131073 {
		goto c
	}
	Fn8678(m, b+144)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d == 195 {
		goto d
	}
	if d != 67 {
		goto e
	}
	l = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	Fn9050(m, l0, b+80, b+64)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	m.G0 = b + 2192
	return
a:
	return
e:
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	Fn10157(m, b+128, b+48, 1236832, 6360800)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
d:
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	Fn8883(m, l0, b+112, b+96)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9916(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, f, g, d, h, i, j, k int32
	var c, l, n, o, p, q, r, s, t, u, v, w, x, y, z, A int64
	var B int64
	e = m.G0
	b = e - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(f-(b+144)) < 131073 {
		goto c
	}
	Fn8678(m, b+144)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d == 195 {
		goto d
	}
	if d != 67 {
		goto e
	}
	l = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	Fn9497(m, l0, b+80, b+64)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	m.G0 = b + 2192
	return
a:
	return
e:
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	Fn10157(m, b+128, b+48, 1236880, 6361160)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
d:
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	Fn9077(m, l0, b+112, b+96)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9947(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, f, g, d, h, i, j, k int32
	var c, l, n, o, p, q, r, s, t, u, v, w, x, y, z, A int64
	var B int64
	e = m.G0
	b = e - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(f-(b+144)) < 131073 {
		goto c
	}
	Fn8678(m, b+144)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d == 35 {
		goto d
	}
	if d != 1 {
		goto e
	}
	l = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	Fn9082(m, l0, b+80, b+64)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	m.G0 = b + 2192
	return
a:
	return
e:
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	Fn10157(m, b+128, b+48, 1237008, 6362960)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
d:
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	Fn9082(m, l0, b+112, b+96)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10141(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var X, d, Y, z, e, Z, b, A, p, q, r, B, C, aa, ab, s int32
	var D, E, F, G, ac, i, f, ad, t, ae, H, I, j, g, h, k int32
	var u, v, J, K, l, af, ag, c, L, N, ah, w, O, n, x, P int32
	var Q, ai, R, S, T, aj int32
	var ak, al, am, an, ao, U int64
	var ap, y, aq, o, V, W float64
	_ = ae
	X = m.G0
	d = X - 272
	m.G0 = d
	ak = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(d))) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = al
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	ap = *(*float64)(unsafe.Add(a, uint32(d)))
	z = base.I32_trunc_sat_f64_u(ap)
	e = *(*int32)(unsafe.Add(a, uint32(Y+z)))
	if uint32(e) < 256 {
		b = d + 16
		goto g
	}
	Z = Fn8671(m, e+1)
	a = m.M
	b = Z
g:
	if e == 0 {
		goto h
	}
	am = *(*int64)(unsafe.Add(a, uint32(d)+8))
	A = z + 4
	p = b
	q = A
	r = A
	B = e
i:
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	if am != 67 {
		goto j
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(C+r))))
	s = aa
k:
	D = 127
	if uint32(s) < uint32(D) {
		goto l
	}
	E = D
m:
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(E)
	F = 1
	G = B + -1
	if G != 0 {
		p = p + F
		q = q + F
		r = r + 2
		B = G
		goto i
	}
h:
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(b+e))) = uint8(ac)
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	f = b + (base.B2i32(i == 43) | base.B2i32(i == 45))
	if l1&-17 != 0 {
		j = l1
		g = f
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ad != 48 {
		j = l1
		g = f
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	ae = base.B2i32(t&223 == 88)
	if t&223 == 88 {
		goto n
	}
	H = l1
o:
	if t&223 == 88 {
		goto p
	}
	I = 0
q:
	j = H
	g = f + I
a:
	if j != 0 {
		goto r
	}
	h = 10
s:
	if 34 < uint32(h+-2) {
		W = math.Float64frombits(uint64(0x7ff8000000000000))
		goto b
	}
	k = 0
	y = float64(0)
t:
	u = g + k
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	J = (v + -48) & 255
	if uint32(J) <= 9 {
		l = J
		goto c
	}
	K = v | 32
	if 25 < uint32((K+-97)&255) {
		l = 36
		goto c
	}
	l = K&255 + -87
c:
	if uint32(h) <= uint32(l) {
		goto u
	}
	k = k + 1
	y = base.F64_add(base.F64_mul(y, base.F64_convert_i32_u(h)), base.F64_convert_i32_u(l))
	goto t
j:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(C+q))))
	s = ab
	goto k
l:
	E = s
	goto m
n:
	H = 16
	goto o
p:
	I = 2
	goto q
b:
	if b == d+16 {
		goto d
	}
	if b == 0 {
		goto e
	}
	U = *(*int64)(unsafe.Add(a, uint32(b+-8)))
	O = int32(1) << (uint(base.I32_wrap_i64(U)) % 32)
	n = b - O
	x = int32(int64(base.I32_wrap_i64(int64(uint64(U)>>5))) + int64(O))
	if 32768 < uint32(x+4) {
		goto v
	}
	P = 32 - base.I32_clz(x+3)
	Q = P & 65535 << 2
	ai = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(n+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(P)&65535)%64))+-4))) = ai
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[96]))) = n
d:
	m.G0 = d + 272
	return W
r:
	h = j
	goto s
u:
	if k != 0 {
		goto w
	}
	w = i
	o = math.Float64frombits(uint64(0x7ff8000000000000))
f:
	if w&255 == 45 {
		goto x
	}
	V = o
y:
	W = V
	goto b
w:
	if h != 10 {
		w = i
		o = y
		goto f
	}
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(af)
	ag = m.G0
	c = ag - 128
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = -1
	L = c + 16
	Fn9847(m, L, 0)
	a = m.M
	N = 1
	Fn9850(m, c, L, N, N)
	a = m.M
	an = *(*int64)(unsafe.Add(a, uint32(c)+8))
	ao = *(*int64)(unsafe.Add(a, uint32(c)))
	aq = Fn17978(m, ao, an)
	a = m.M
	m.G0 = c + 128
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(v)
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	w = ah
	o = aq
	goto f
x:
	V = base.F64_neg(o)
	goto y
e:
	goto d
v:
	R = 16
	S = 32 - base.I32_clz(int32(uint32(x+65543)>>(uint(R)%32))+-1)
	T = S & 65535 << 2
	aj = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(n+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(S)&65535)%64))<<(uint(R)%32)+-4))) = aj
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[95]))) = n
	goto e
}
func Fn11097(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 240
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn7911(m, l0, f, b+144, b+128, b+112, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 240
	return
}
func Fn13470(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 240
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn3311(m, l0, f, b+144, b+128, b+112, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 240
	return
}
func Fn15603(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 240
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn7473(m, l0, f, b+144, b+128, b+112, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 240
	return
}
func Fn17340(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 240
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn3229(m, l0, f, b+144, b+128, b+112, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 240
	return
}
func Fn17964(m *base.Module, l0 float64) float64 {
	G := m.M
	var p, f, b, j, q, r, s, t int64
	var k, l, a, c, u, v, n, w, x, y int32
	var F, z, A, B, C, D, g, h, E, d, o, e, i float64
	if base.F64_ne(l0, l0) != 0 {
		i = l0
		goto b
	}
	p = base.I64_reinterpret_f64(l0)
	k = base.I32_wrap_i64(int64(uint64(p) >> 63))
	f = int64(uint64(p)>>32) & 2147483647
	if 1082532650 < uint64(f) {
		goto d
	}
	if uint64(f) <= 1071001154 {
		goto e
	}
	if uint64(f) <= 1072734898 {
		goto f
	}
g:
	F = *(*float64)(unsafe.Add(G, uint32(k<<3)+uint32(_consts[97])))
	l = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(l0, float64(1.4426950408889634)), F))
h:
	z = base.F64_convert_i32_s(l)
	A = base.F64_add(l0, base.F64_mul(z, float64(-0.6931471803691238)))
	B = base.F64_mul(z, float64(1.9082149292705877e-10))
	C = A
	a = l
	D = B
	g = base.F64_sub(A, B)
i:
	h = base.F64_mul(g, g)
	E = base.F64_sub(g, base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, float64(4.1381367970572385e-08)), float64(-1.6533902205465252e-06))), float64(6.613756321437934e-05))), float64(-0.0027777777777015593))), float64(0.16666666666666602))))
	d = base.F64_add(base.F64_add(C, base.F64_sub(base.F64_div(base.F64_mul(g, E), base.F64_sub(float64(2), E)), D)), float64(1))
	if a == 0 {
		i = d
		goto b
	}
	if base.F64_ne(d, d) != 0 {
		o = d
		goto c
	}
	b = base.I64_reinterpret_f64(d)
	if 9218868437227405312 <= uint64(b&9223372036854775807) {
		o = d
		goto c
	}
	j = b & int64(-9223372036854775807-1)
	q = b << 1
	r = int64(uint64(q) >> 53)
	if r == 0 {
		goto j
	}
	c = base.I32_wrap_i64(r)
k:
	if a < 0 {
		goto l
	}
	if a <= 2046-c {
		goto m
	}
	e = base.F64_copysign(math.Float64frombits(uint64(0x7ff0000000000000)), d)
a:
	return e
b:
	return i
n:
	i = base.F64_add(l0, float64(1))
	goto b
f:
	l = k ^ 1 - k
	goto h
e:
	if uint64(f) <= 1043333120 {
		goto n
	}
	C = l0
	a = 0
	D = float64(0)
	g = l0
	goto i
d:
	if 2146435072 < uint64(f) {
		i = l0
		goto b
	}
	if base.F64_gt(l0, float64(709.782712893384)) != 0 {
		return math.Float64frombits(uint64(0x7ff0000000000000))
	}
	if base.F64_lt(l0, float64(-745.1332191019411)) == 0 {
		goto g
	}
	return float64(0)
o:
	e = base.F64_reinterpret_i64(b - base.I64_extend_i32_u(n)<<52)
	goto a
c:
	e = o
	goto a
j:
	c = 11 - base.I32_wrap_i64(base.I64_clz(q))
	goto k
l:
	v = 0
	n = v - a
	if v-c < a {
		goto o
	}
	if -52-c <= a {
		goto p
	}
	e = base.F64_reinterpret_i64(j)
	goto a
m:
	u = c + a
	if !(0 < u) {
		e = base.F64_reinterpret_i64(b<<(uint(base.I64_extend_i32_u(a))%64) | j)
		goto a
	}
	if !(0 < c) {
		e = base.F64_reinterpret_i64(b<<(uint(base.I64_extend_i32_u(1-c))%64)&4503599627370495 | base.I64_extend_i32_u(u)<<52 | j)
		goto a
	}
	e = base.F64_reinterpret_i64(base.I64_extend_i32_u(a)<<52 + b)
	goto a
p:
	if 0 < c {
		goto q
	}
	s = 0
r:
	w = 1 - (a + c)
	if n < w {
		goto s
	}
	x = w
t:
	y = x + -1
	t = 1
	o = base.F64_copysign(base.F64_reinterpret_i64(int64(uint64(int64(uint64(s|b&4503599627370495)>>(uint(base.I64_extend_i32_u(y))%64))+t)>>(uint(t)%64))&(base.I64_extend_i32_u(base.B2i32(base.I64_ctz(b) == base.I64_extend_i32_u(y&63)))^-1)), d)
	goto c
q:
	s = 4503599627370496
	goto r
s:
	x = n
	goto t
}
