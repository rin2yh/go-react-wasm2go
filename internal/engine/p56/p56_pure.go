package p56

import (
	base "github.com/rin2yh/goreact/internal/engine/base"
	_ "github.com/rin2yh/goreact/internal/engine/p55"
	"math"
	"unsafe"
)

func Fn23(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, c, l, n, o int32
	var p, q, r float64
	var d, s, e, t, f, u, g int64
	h = m.G0
	b = h - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(i-(b+80)) < 131073 {
		goto b
	}
	Fn937(m, b+80)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	c = k + l1
	p = *(*float64)(unsafe.Add(a, uint32(c)+424))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = p
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+432)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	s = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	Fn103(m, b+48, l1, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	q = *(*float64)(unsafe.Add(a, uint32(c)+408))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = q
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+416)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	t = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	Fn103(m, b+48, l1, b+16)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	r = *(*float64)(unsafe.Add(a, uint32(c)+392))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = r
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+400)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	u = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	Fn103(m, b+48, l1, b)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		g = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
		*(*int64)(unsafe.Add(a, uint32(l0))) = g
		m.G0 = b + 2128
		return
	}
a:
	return
}
func Fn27(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, c, l, n, o, p, b, q, e, r, f, g, s, t, u, v int32
	var h, w, i, j, x, y, z int32
	var A, B, C, D, d int64
	k = m.G0
	c = k - 2048
	m.G0 = c
	if 33030144 <= uint32(c) {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(l-c) < 131073 {
		goto a
	}
	Fn937(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
a:
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	b = p + l1
	q = 7
	*(*uint8)(unsafe.Add(a, uint32(b)+2016)) = uint8(q)
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = 0
	e = *(*int32)(unsafe.Add(a, _consts[2]))
	if e == o {
		goto b
	}
	if uint32(l1) < uint32(e) {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, _consts[4]))
	f = int32(uint32(l1) >> 5)
	g = r + f&134217472 + f&224
	A = *(*int64)(unsafe.Add(a, uint32(g)))
	B = *(*int64)(unsafe.Add(a, uint32(g)+16))
	if A&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(B^-1) == 0 {
		goto b
	}
e:
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(s+int32(uint32(l1)>>9)))) = uint8(t)
b:
	u = 7
	*(*uint8)(unsafe.Add(a, uint32(b)+2064)) = uint8(u)
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = 0
	v = 0
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if h == v {
		goto c
	}
	if uint32(l1) < uint32(h) {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, _consts[4]))
	i = int32(uint32(l1) >> 5)
	j = w + i&134217472 + i&224
	C = *(*int64)(unsafe.Add(a, uint32(j)))
	D = *(*int64)(unsafe.Add(a, uint32(j)+16))
	if C&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(D^-1) == 0 {
		goto c
	}
f:
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(x+int32(uint32(l1)>>9)))) = uint8(y)
c:
	z = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+2048)) = uint8(z)
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	m.G0 = c + 2048
	return
d:
	return
}
func Fn42(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, i, c int32
	var d, j, k, l, n, o, p, q int64
	var r float64
	e = m.G0
	b = e - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(f-(b+64)) < 131073 {
		goto b
	}
	Fn937(m, b+64)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	j = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	Fn2649(m, b+32, b+16, 72472, 1200104)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if l != 1 {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if base.F64_eq(r, float64(9)) != 0 {
		c = l1
		goto d
	}
c:
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	Fn2649(m, b+48, b, 94616, 1200176)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = b + 48
d:
	p = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	m.G0 = b + 2112
	return
a:
	return
}
func Fn166(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, l, c, n, d, o, e, p, f, q int32
	var g, r, h, s, t, u, v, w int64
	var x, y float64
	i = m.G0
	b = i - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(j-(b+80)) < 131073 {
		goto b
	}
	Fn937(m, b+80)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	g = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if g == 0 {
		goto d
	}
	if g != 7 {
		goto c
	}
	x = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(x) != 0 {
		goto c
	}
d:
	Fn2538(m, 42, 69496)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	c = 0
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	d = n + l1
	r = int64(*(*uint8)(unsafe.Add(a, uint32(d)+928)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	y = *(*float64)(unsafe.Add(a, uint32(d)+920))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = y
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	e = Fn2518(m, c, 6)
	a = m.M
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	f = e + p
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(f))) = o + 204
	h = 6
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(e)
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	Fn1728(m, l0, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.G0 = b + 2128
	return
}
func Fn192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, h, i, c, d, e int32
	var j, k, l, n, o, p, q, r int64
	var s float64
	f = m.G0
	b = f - 2080
	m.G0 = b
	if 33030144 <= uint32(b+32) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(g-(b+32)) < 131073 {
		goto a
	}
	Fn937(m, b+32)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i == 0 {
		goto d
	}
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto b
	}
	if d&2147483519 == 67 {
		goto b
	}
	s = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(s) != 0) != 0 {
		e = c
		goto e
	}
b:
	e = b
e:
	o = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	p = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
f:
	m.G0 = b + 2080
	return
c:
	return
d:
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	goto f
}
func Fn199(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, d, k, l int32
	var c, e, n, o, p, q, r, f int64
	var s float64
	g = m.G0
	b = g - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(h-(b+96)) < 131073 {
		goto a
	}
	Fn937(m, b+96)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	d = j + l1
	s = *(*float64)(unsafe.Add(a, uint32(d)+792))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = s
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+800)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	n = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	Fn1719(m, b+48, b+32, b+16, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto c
	}
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
d:
	m.G0 = b + 2144
	return
b:
	return
c:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	goto d
}
func Fn203(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, j, k, d, e, f int32
	var c, l, n, o, p, q, r, s, t, u, v int64
	var w float64
	g = m.G0
	b = g - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(h-(b+96)) < 131073 {
		goto a
	}
	Fn937(m, b+96)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	l = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	Fn1727(m, b+80, b+48, b+32)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k == 0 {
		goto d
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto c
	}
	if e&2147483519 == 67 {
		goto c
	}
	w = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(w) != 0) != 0 {
		f = d
		goto e
	}
c:
	f = b
e:
	s = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
f:
	m.G0 = b + 2144
	return
b:
	return
d:
	u = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	goto f
}
func Fn208(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, j, k, c, l, n int32
	var o, p, q float64
	var d, e, f, r, s, t, u, v, g int64
	h = m.G0
	b = h - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(i-(b+112)) < 131073 {
		goto a
	}
	Fn937(m, b+112)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	c = k + l1
	o = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = o
	p = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = p
	q = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = q
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	r = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	Fn207(m, b+48, b+32, b+16, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto c
	}
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
d:
	m.G0 = b + 2160
	return
b:
	return
c:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	goto d
}
func Fn216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var k, b, l, n, o, f, p, g, q, h, i, r, s, t, c, d int32
	var e int32
	var u, v float64
	var j, w, x, y, z, A, B, C, D, E, F int64
	k = m.G0
	b = k - 2080
	m.G0 = b
	if 33030144 <= uint32(b+32) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(l-(b+32)) < 131073 {
		goto b
	}
	Fn937(m, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
b:
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	f = o + l1
	u = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = u
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(j)
	if uint32(base.I32_wrap_i64(j)) < 3 {
		goto a
	}
	p = 0
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	if g == p {
		goto a
	}
	if uint32(l1) < uint32(g) {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	h = int32(uint32(l1) >> 5)
	i = q + h&134217472 + h&224
	w = *(*int64)(unsafe.Add(a, uint32(i)))
	x = *(*int64)(unsafe.Add(a, uint32(i)+16))
	if w&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(x^-1) == 0 {
		goto a
	}
e:
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(r+int32(uint32(l1)>>9)))) = uint8(s)
a:
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if t == 0 {
		goto f
	}
	y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	v = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(v) != 0) != 0 {
		e = c
		goto g
	}
c:
	e = b
g:
	C = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
h:
	m.G0 = b + 2080
	return
d:
	return
f:
	E = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto h
}
func Fn223(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, b, i, j, k, f, l, n, c, d, e int32
	var o, p float64
	var g, q, r, s, t, u, v, w, x, y, z, A int64
	h = m.G0
	b = h - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(i-(b+96)) < 131073 {
		goto a
	}
	Fn937(m, b+96)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	f = k + l1
	o = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = o
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	q = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	Fn1717(m, b+64, b+48, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto d
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	p = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(p) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	x = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
f:
	m.G0 = b + 2144
	return
b:
	return
d:
	z = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	goto f
}
func Fn225(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var u, b, v, w, x, y, i, j, e, d, z, A, B, C, c, D int32
	var k, E, l, F, n, G, o, H, p, q, I, J, K, L, r, N int32
	var s, O, f, g, h int32
	var P, Q float64
	var t, R, S, T, U, V, W, X, Y, Z, aa int64
	u = m.G0
	b = u - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(v-(b+48)) < 131073 {
		goto b
	}
	Fn937(m, b+48)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
b:
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	i = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[7]))))
	e = i * 12
	d = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[8])))
	z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[9])))
	if uint32(z) <= uint32(d) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[8]))) = d + j
	A = *(*int32)(unsafe.Add(a, _consts[10]))
	B = 37
	*(*uint8)(unsafe.Add(a, uint32(A+int32(uint32(d)>>4)))) = uint8(B)
	c = d
f:
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(D+c))) = x
	k = 0
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	l = E + c + k
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(k)
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(F+c)+4)) = 1
	n = y + c
	P = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(n)+8)) = P
	t = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(t)
	if uint32(base.I32_wrap_i64(t)) < 3 {
		goto a
	}
	G = 0
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	if o == G {
		goto a
	}
	if uint32(c) < uint32(o) {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, _consts[4]))
	p = int32(uint32(c) >> 5)
	q = H + p&134217472 + p&224
	R = *(*int64)(unsafe.Add(a, uint32(q)))
	S = *(*int64)(unsafe.Add(a, uint32(q)+16))
	if R&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(S^-1) == 0 {
		goto a
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[3]))
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(I+int32(uint32(c)>>9)))) = uint8(J)
a:
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[5]))
	r = Fn2518(m, K, 6)
	a = m.M
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	s = r + N
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(s))) = L + 73
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(r)
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if O == 0 {
		goto h
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	f = b + 16
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g < 6 {
		goto c
	}
	if g&2147483519 == 67 {
		goto c
	}
	Q = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(Q) != 0) != 0 {
		h = f
		goto i
	}
c:
	h = b
i:
	X = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Y
j:
	m.G0 = b + 2096
	return
d:
	return
e:
	C = Fn2540(m, j, 37)
	a = m.M
	c = C
	goto f
h:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	goto j
}
func Fn233(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var d, a, e, f, g, h int32
	var c, i, j int64
	d = m.G0
	a = d - 2208
	m.G0 = a
	if 33030144 <= uint32(a+160) {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(e-(a+160)) < 131073 {
		goto b
	}
	Fn937(m, a+160)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	Fn1018(m, a+144, a+64, a+48, a+32, a+16)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = i
	j = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = j
	Fn2536(m, a)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn240(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, b, i, j, k, c, d, e int32
	var l, n, f, o, p, q, r, s, t, u, v, w, x, g int64
	var y float64
	h = m.G0
	b = h - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(i-(b+48)) < 131073 {
		goto b
	}
	Fn937(m, b+48)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto d
	}
b:
	l = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	k = Fn2630(m, b+32, 89216, 6)
	a = m.M
	f = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if k == 0 {
		goto e
	}
	if f == 0 {
		goto f
	}
	o = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	y = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(y) != 0) != 0 {
		e = c
		goto g
	}
c:
	e = b
g:
	s = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
a:
	m.G0 = b + 2096
	return
d:
	return
e:
	if f == 0 {
		goto h
	}
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	goto a
f:
	u = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	goto a
h:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	goto a
}
func Fn253(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, j, c, k, l int32
	var n, o float64
	var d, e, p, q, r, s, f int64
	g = m.G0
	b = g - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(h-(b+80)) < 131073 {
		goto a
	}
	Fn937(m, b+80)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	c = j + l1
	n = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = n
	o = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = o
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	p = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	Fn251(m, b+32, b+16, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto c
	}
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	goto d
}
func Fn274(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var d, a, e, f, g, h int32
	var c, i, j int64
	d = m.G0
	a = d - 2208
	m.G0 = a
	if 33030144 <= uint32(a+160) {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(e-(a+160)) < 131073 {
		goto b
	}
	Fn937(m, a+160)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	Fn1018(m, a+144, a+64, a+48, a+32, a+16)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = i
	j = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = j
	Fn2536(m, a)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn279(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, b, i, j, k, f, l, n, c, d, e int32
	var o, p float64
	var g, q, r, s, t, u, v, w, x, y, z, A int64
	h = m.G0
	b = h - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(i-(b+96)) < 131073 {
		goto a
	}
	Fn937(m, b+96)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	f = k + l1
	o = *(*float64)(unsafe.Add(a, uint32(f)+2136))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = o
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+2144)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	q = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	Fn280(m, b+64, l1, b+48, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto d
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	p = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(p) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	x = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
f:
	m.G0 = b + 2144
	return
b:
	return
d:
	z = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	goto f
}
func Fn284(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, d, k, l int32
	var n float64
	var c, e, o, p, q, r, s, f int64
	g = m.G0
	b = g - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(h-(b+96)) < 131073 {
		goto a
	}
	Fn937(m, b+96)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	d = j + l1
	n = *(*float64)(unsafe.Add(a, uint32(d)+3320))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = n
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3328)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	o = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn1716(m, b+48, b+32, b+16, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto c
	}
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
d:
	m.G0 = b + 2144
	return
b:
	return
c:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	goto d
}
func Fn300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, h, i, c, j, k, l int32
	var n float64
	var d, o, p, q, e int64
	f = m.G0
	b = f - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(g-(b+48)) < 131073 {
		goto a
	}
	Fn937(m, b+48)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	c = i + l1
	n = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = n
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	o = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	Fn420(m, b+16, j, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto c
	}
	p = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
d:
	m.G0 = b + 2096
	return
b:
	return
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	goto d
}
func Fn304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, j, k, c, l, n int32
	var o, p float64
	var d, e, f, q, r, s, t, g int64
	h = m.G0
	b = h - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(i-(b+112)) < 131073 {
		goto a
	}
	Fn937(m, b+112)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	c = k + l1
	o = *(*float64)(unsafe.Add(a, uint32(c)+328))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = o
	p = *(*float64)(unsafe.Add(a, uint32(c)+344))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = p
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+336)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+352)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	Fn1716(m, b+48, b+32, b+16, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto c
	}
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
d:
	m.G0 = b + 2160
	return
b:
	return
c:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	goto d
}
func Fn314(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, k, d, e, f int32
	var c, l, n, o, p, q, r, s, t, u, v, w, x int64
	var y float64
	g = m.G0
	b = g - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(h-(b+112)) < 131073 {
		goto a
	}
	Fn937(m, b+112)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	l = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	o = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	Fn1716(m, b+96, b+64, b+48, b+32)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k == 0 {
		goto d
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto c
	}
	if e&2147483519 == 67 {
		goto c
	}
	y = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(y) != 0) != 0 {
		f = d
		goto e
	}
c:
	f = b
e:
	u = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	v = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
f:
	m.G0 = b + 2160
	return
b:
	return
d:
	w = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	goto f
}
func Fn317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, j, k, f, l, c, d, e int32
	var n, o, p, q, r, s, t, u, v int64
	var w, x float64
	g = m.G0
	b = g - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(h-(b+48)) < 131073 {
		goto a
	}
	Fn937(m, b+48)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
a:
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	f = k + l1
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+1216)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	w = *(*float64)(unsafe.Add(a, uint32(f)+1208))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = w
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == j {
		goto d
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto b
	}
	if d&2147483519 == 67 {
		goto b
	}
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(x) != 0) != 0 {
		e = c
		goto e
	}
b:
	e = b
e:
	s = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
f:
	m.G0 = b + 2096
	return
c:
	return
d:
	u = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	goto f
}
func Fn330(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, h, i, j, k, c, d, e int32
	var l, n, o, p, q, r, s, t, u, v int64
	var w float64
	f = m.G0
	b = f - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(g-(b+80)) < 131073 {
		goto b
	}
	Fn937(m, b+80)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	Fn323(m, b+64, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	Fn2649(m, b+48, b+32, 87736, 1276712)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k == 0 {
		goto d
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	w = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(w) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	s = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
f:
	m.G0 = b + 2128
	return
a:
	return
d:
	u = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	goto f
}
func Fn331(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, h, i, j, k, c, d, e int32
	var l, n, o, p, q, r, s, t, u, v int64
	var w float64
	f = m.G0
	b = f - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(g-(b+80)) < 131073 {
		goto b
	}
	Fn937(m, b+80)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	Fn323(m, b+64, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	Fn2649(m, b+48, b+32, 87736, 1277792)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k == 0 {
		goto d
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	w = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(w) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	s = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
f:
	m.G0 = b + 2128
	return
a:
	return
d:
	u = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	goto f
}
func Fn332(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, h, i, j, k, c, d, e int32
	var l, n, o, p, q, r, s, t, u, v int64
	var w float64
	f = m.G0
	b = f - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(g-(b+80)) < 131073 {
		goto b
	}
	Fn937(m, b+80)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	Fn323(m, b+64, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	Fn2649(m, b+48, b+32, 87736, 1278440)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k == 0 {
		goto d
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	w = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(w) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	s = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
f:
	m.G0 = b + 2128
	return
a:
	return
d:
	u = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	goto f
}
func Fn353(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, h, i, j, k, l int32
	var c, d, n, o, p, q, e int64
	f = m.G0
	b = f - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(g-(b+64)) < 131073 {
		goto b
	}
	Fn937(m, b+64)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i == 0 {
		goto c
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	d = 7
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	Fn1565(m, b+48, b+16, 67256, b, 1078352, 1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k == 0 {
		goto d
	}
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
e:
	m.G0 = b + 2112
	return
a:
	return
c:
	Fn2538(m, 42, 67144)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	goto e
}
func Fn358(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var c, a, d, e, f, g, h int32
	var i, j, k, l, n, o, p, q, r, s int64
	c = m.G0
	a = c - 2160
	m.G0 = a
	if 33030144 <= uint32(a+112) {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(d-(a+112)) < 131073 {
		goto b
	}
	Fn937(m, a+112)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
b:
	i = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = i
	j = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = j
	Fn2649(m, a+96, a+64, 69568, 1082312)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = k
	l = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = l
	Fn2649(m, a+80, a+48, 68768, 1082384)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = n
	o = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	q = *(*int64)(unsafe.Add(b, uint32(l3)))
	r = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a))) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+88))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = p
	Fn357(m, l0, l1, a+32, a+16, a)
	b = m.M
	h = m.ExcPending
	if h == 0 {
		m.G0 = a + 2160
		return
	}
a:
	return
}
func Fn395(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var e, a, f, g, h, i int32
	var c, d, j, k, l, n, o, p int64
	e = m.G0
	a = e - 2176
	m.G0 = a
	if 33030144 <= uint32(a+128) {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(f-(a+128)) < 131073 {
		goto a
	}
	Fn937(m, a+128)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	c = 7
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c
	j = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = j
	k = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = c
	l = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = l
	n = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = n
	Fn242(m, a+80, l1, a+64, a+48, a+32, a+16)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	o = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = o
	p = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = p
	Fn734(m, l0, l1, a)
	b = m.M
	i = m.ExcPending
	if i == 0 {
		m.G0 = a + 2176
		return
	}
b:
	return
}
func Fn399(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, f, g, c, h, i, j int32
	var k float64
	var l, n, o, p, q, r int64
	d = m.G0
	b = d - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(e-(b+64)) < 131073 {
		goto a
	}
	Fn937(m, b+64)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	c = g + l1
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2144)))
	if h != 7 {
		goto c
	}
	k = *(*float64)(unsafe.Add(a, uint32(c)+2136))
	if base.I32_trunc_sat_f64_u(k) != 0 {
		goto c
	}
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	Fn111(m, b+48, l1, b+32)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
c:
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	Fn280(m, l0, l1, b+16, b)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		m.G0 = b + 2112
		return
	}
b:
	return
}
func Fn434(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, j, k, f, l, c, d, e int32
	var n, o, p, q, r, s, t, u, v int64
	var w, x float64
	g = m.G0
	b = g - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(h-(b+48)) < 131073 {
		goto a
	}
	Fn937(m, b+48)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
a:
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	f = k + l1
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+288)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	w = *(*float64)(unsafe.Add(a, uint32(f)+280))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = w
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == j {
		goto d
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto b
	}
	if d&2147483519 == 67 {
		goto b
	}
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(x) != 0) != 0 {
		e = c
		goto e
	}
b:
	e = b
e:
	s = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
f:
	m.G0 = b + 2096
	return
c:
	return
d:
	u = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	goto f
}
func Fn456(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, j, k, c, l, n, o int32
	var d, e, f, p, q, r, s, g int64
	var t float64
	h = m.G0
	b = h - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(i-(b+80)) < 131073 {
		goto b
	}
	Fn937(m, b+80)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	c = k + l1
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	t = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = t
	if d == 0 {
		goto c
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	f = 7
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	p = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	Fn1565(m, b+48, b+16, 70904, b, 1135232, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto d
	}
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
e:
	m.G0 = b + 2128
	return
a:
	return
c:
	Fn2538(m, 42, 67144)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	goto e
}
func Fn458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, b, l, n, o, g, p, q, d, e, f int32
	var r, s float64
	var c, h, t, i, j, u, v, w, x int64
	k = m.G0
	b = k - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(l-(b+128)) < 131073 {
		goto a
	}
	Fn937(m, b+128)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	g = o + l1
	r = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[11])))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = r
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	h = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[12]))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	t = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	Fn1727(m, b+80, b+48, b+32)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q == 0 {
		goto d
	}
	i = 7
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	u = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto c
	}
	if e&2147483519 == 67 {
		goto c
	}
	s = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(s) != 0) != 0 {
		f = d
		goto e
	}
c:
	f = b
e:
	w = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
f:
	m.G0 = b + 2176
	return
b:
	return
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto f
}
func Fn467(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, k, c, d, e int32
	var f, g, l, n, o, p int64
	var q float64
	h = m.G0
	b = h - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(i-(b+48)) < 131073 {
		goto a
	}
	Fn937(m, b+48)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
a:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k == 0 {
		goto d
	}
	f = 2
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto b
	}
	if d&2147483519 == 67 {
		goto b
	}
	q = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(q) != 0) != 0 {
		e = c
		goto e
	}
b:
	e = b
e:
	o = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	p = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
f:
	m.G0 = b + 2096
	return
c:
	return
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto f
}
func Fn488(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, b, g, h, i, c, d, e int32
	var j, k, l, n, o, p, q, r int64
	var s float64
	f = m.G0
	b = f - 2080
	m.G0 = b
	if 33030144 <= uint32(b+32) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(g-(b+32)) < 131073 {
		goto a
	}
	Fn937(m, b+32)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i == 0 {
		goto d
	}
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto b
	}
	if d&2147483519 == 67 {
		goto b
	}
	s = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(s) != 0) != 0 {
		e = c
		goto e
	}
b:
	e = b
e:
	o = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	p = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
f:
	m.G0 = b + 2080
	return
c:
	return
d:
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	goto f
}
func Fn521(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, k, c, d, e int32
	var f, g, l, n, o, p int64
	var q float64
	h = m.G0
	b = h - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(i-(b+48)) < 131073 {
		goto a
	}
	Fn937(m, b+48)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
a:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k == 0 {
		goto d
	}
	f = 2
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	g = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto b
	}
	if d&2147483519 == 67 {
		goto b
	}
	q = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(q) != 0) != 0 {
		e = c
		goto e
	}
b:
	e = b
e:
	o = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	p = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
f:
	m.G0 = b + 2096
	return
c:
	return
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto f
}
func Fn526(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, b, g, h, i, j int32
	var c, d, k, l, n, o, e int64
	f = m.G0
	b = f - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(g-(b+64)) < 131073 {
		goto a
	}
	Fn937(m, b+64)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	c = 1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	k = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	Fn527(m, b+32, l1, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
d:
	m.G0 = b + 2112
	return
b:
	return
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	goto d
}
func Fn536(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, b, i, j, k, c, l, n, o, d, e, f int32
	var p, q float64
	var g, r, s, t, u, v, w, x, y, z, A, B int64
	h = m.G0
	b = h - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(i-(b+96)) < 131073 {
		goto a
	}
	Fn937(m, b+96)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	c = k + l1
	p = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = p
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	r = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	Fn531(m, b+64, l, b+48, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto d
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto c
	}
	if e&2147483519 == 67 {
		goto c
	}
	q = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(q) != 0) != 0 {
		f = d
		goto e
	}
c:
	f = b
e:
	y = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
f:
	m.G0 = b + 2144
	return
b:
	return
d:
	A = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	goto f
}
func Fn538(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, b, i, j, k, c, l, n, o, d, e, f int32
	var p, q float64
	var g, r, s, t, u, v, w, x, y, z, A, B int64
	h = m.G0
	b = h - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(i-(b+96)) < 131073 {
		goto a
	}
	Fn937(m, b+96)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	c = k + l1
	p = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = p
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	r = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	Fn531(m, b+64, l, b+48, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto d
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto c
	}
	if e&2147483519 == 67 {
		goto c
	}
	q = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(q) != 0) != 0 {
		f = d
		goto e
	}
c:
	f = b
e:
	y = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
f:
	m.G0 = b + 2144
	return
b:
	return
d:
	A = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	goto f
}
func Fn539(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, b, e, f, g, h, i, j int32
	var k, l, n, o, p, q, c int64
	d = m.G0
	b = d - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(e-(b+48)) < 131073 {
		goto b
	}
	Fn937(m, b+48)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
b:
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g == 0 {
		goto c
	}
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	o = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	Fn1565(m, b+32, b+16, 73720, b, 1278224, 1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i == 0 {
		goto d
	}
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
e:
	m.G0 = b + 2096
	return
a:
	return
c:
	Fn2538(m, 42, 67144)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	goto e
}
func Fn552(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, e, d, n, f, o, p int32
	var q, r float64
	var c, g, h, s, t, u, v, i int64
	j = m.G0
	b = j - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+112)) < 131073 {
		goto a
	}
	Fn937(m, b+112)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	d = e + l1
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	f = e + n
	q = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[13])))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = q
	r = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = r
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	g = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[14]))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	s = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1716(m, b+48, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto c
	}
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
d:
	m.G0 = b + 2160
	return
b:
	return
c:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	goto d
}
func Fn556(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, h, i, c, j, k, l int32
	var n float64
	var d, o, p, q, e int64
	f = m.G0
	b = f - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(g-(b+48)) < 131073 {
		goto a
	}
	Fn937(m, b+48)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	c = i + l1
	n = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = n
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	o = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	Fn420(m, b+16, j, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto c
	}
	p = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
d:
	m.G0 = b + 2096
	return
b:
	return
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	goto d
}
func Fn559(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, d, c, k, e, l int32
	var n, o float64
	var f, g, p, q int64
	h = m.G0
	b = h - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(i-(b+64)) < 131073 {
		goto a
	}
	Fn937(m, b+64)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	c = d + l1
	n = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = n
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	e = d + k
	o = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = o
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	g = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	p = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	q = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	Fn1717(m, l0, b+16, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = b + 2112
		return
	}
b:
	return
}
func Fn563(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, h, i, c, d, e int32
	var j, k, l, n, o, p, q, r int64
	var s float64
	f = m.G0
	b = f - 2080
	m.G0 = b
	if 33030144 <= uint32(b+32) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(g-(b+32)) < 131073 {
		goto a
	}
	Fn937(m, b+32)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i == 0 {
		goto d
	}
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto b
	}
	if d&2147483519 == 67 {
		goto b
	}
	s = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(s) != 0) != 0 {
		e = c
		goto e
	}
b:
	e = b
e:
	o = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	p = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
f:
	m.G0 = b + 2080
	return
c:
	return
d:
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	goto f
}
func Fn573(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, j, k, f, l, c, d, e int32
	var n, o, p, q, r, s, t, u, v int64
	var w, x float64
	g = m.G0
	b = g - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(h-(b+48)) < 131073 {
		goto a
	}
	Fn937(m, b+48)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
a:
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	f = k + l1
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	w = *(*float64)(unsafe.Add(a, uint32(f)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = w
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == j {
		goto d
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto b
	}
	if d&2147483519 == 67 {
		goto b
	}
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(x) != 0) != 0 {
		e = c
		goto e
	}
b:
	e = b
e:
	s = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
f:
	m.G0 = b + 2096
	return
c:
	return
d:
	u = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	goto f
}
func Fn578(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, h, i, j, c, d, e int32
	var k, l, n, o, p, q, r, s, t, u int64
	var v float64
	f = m.G0
	b = f - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(g-(b+64)) < 131073 {
		goto a
	}
	Fn937(m, b+64)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	Fn1745(m, b+48, b+32)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j == 0 {
		goto d
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	v = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(v) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	r = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
f:
	m.G0 = b + 2112
	return
b:
	return
d:
	t = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	goto f
}
func Fn596(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, h, i, c, j, k, l int32
	var n, o float64
	var d, p, q, r, s, t, u, e int64
	f = m.G0
	b = f - 2096
	m.G0 = b
	if 33030144 <= uint32(b+32) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(g-(b+32)) < 131073 {
		goto a
	}
	Fn937(m, b+32)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	c = i + l1
	n = *(*float64)(unsafe.Add(a, uint32(c)+8))
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = n
	if d != 1 {
		goto c
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
d:
	o = *(*float64)(unsafe.Add(a, uint32(b)+16))
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(k)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(o, float64(1))
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto e
	}
	t = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
f:
	m.G0 = b + 2096
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	Fn1023(m, b+16, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto d
e:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	goto f
}
func Fn597(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, k, c, d, e int32
	var f, g, l, n, o, p int64
	var q float64
	h = m.G0
	b = h - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(i-(b+48)) < 131073 {
		goto a
	}
	Fn937(m, b+48)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
a:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k == 0 {
		goto d
	}
	f = 7
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto b
	}
	if d&2147483519 == 67 {
		goto b
	}
	q = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(q) != 0) != 0 {
		e = c
		goto e
	}
b:
	e = b
e:
	o = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	p = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
f:
	m.G0 = b + 2096
	return
c:
	return
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto f
}
func Fn606(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, k, c, d, e int32
	var f, g, l, n, o, p int64
	var q float64
	h = m.G0
	b = h - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(i-(b+48)) < 131073 {
		goto a
	}
	Fn937(m, b+48)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
a:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k == 0 {
		goto d
	}
	f = 2
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto b
	}
	if d&2147483519 == 67 {
		goto b
	}
	q = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(q) != 0) != 0 {
		e = c
		goto e
	}
b:
	e = b
e:
	o = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	p = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
f:
	m.G0 = b + 2096
	return
c:
	return
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto f
}
func Fn617(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, d, k, l int32
	var n float64
	var c, e, o, p, q, r, s, f int64
	g = m.G0
	b = g - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(h-(b+96)) < 131073 {
		goto a
	}
	Fn937(m, b+96)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	d = j + l1
	n = *(*float64)(unsafe.Add(a, uint32(d)+3320))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = n
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3328)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	o = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn1716(m, b+48, b+32, b+16, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto c
	}
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
d:
	m.G0 = b + 2144
	return
b:
	return
c:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	goto d
}
func Fn638(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var d, a, e, f, g, h int32
	var c, i, j int64
	d = m.G0
	a = d - 2208
	m.G0 = a
	if 33030144 <= uint32(a+160) {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(e-(a+160)) < 131073 {
		goto b
	}
	Fn937(m, a+160)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	Fn1018(m, a+144, a+64, a+48, a+32, a+16)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = i
	j = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = j
	Fn2536(m, a)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn662(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, b, i, j, k, c, l, n, o, d, e, f int32
	var p, q float64
	var g, r, s, t, u, v, w, x, y, z, A, B int64
	h = m.G0
	b = h - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(i-(b+96)) < 131073 {
		goto a
	}
	Fn937(m, b+96)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	c = k + l1
	p = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = p
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	t = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	Fn659(m, b+64, l, b+48, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto d
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto c
	}
	if e&2147483519 == 67 {
		goto c
	}
	q = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(q) != 0) != 0 {
		f = d
		goto e
	}
c:
	f = b
e:
	y = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
f:
	m.G0 = b + 2144
	return
b:
	return
d:
	A = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	goto f
}
func Fn667(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, k, c, l int32
	var d, e, f, n, o, p, g int64
	var q float64
	h = m.G0
	b = h - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(i-(b+96)) < 131073 {
		goto a
	}
	Fn937(m, b+96)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	d = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	e = 2
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	c = k + l1
	q = *(*float64)(unsafe.Add(a, uint32(c)+776))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = q
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+784)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	n = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	Fn1719(m, b+48, b+32, b+16, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		g = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
		*(*int64)(unsafe.Add(a, uint32(l0))) = g
		m.G0 = b + 2144
		return
	}
b:
	return
}
func Fn684(m *base.Module, l0 int32) {
	a := m.M
	var D, b, E, F, G, q, r, j, f, H, I, J, K, g, L, N int32
	var h, s, t, u, v, d, O, w, P, Q, c, R, e, k, x, l int32
	var S, T, U, n, o, p, V, W, y, z, X int32
	var Y float64
	var i, A, B, Z, C, aa, ab, ac int64
	D = m.G0
	b = D - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(E-(b+64)) < 131073 {
		goto a
	}
	Fn937(m, b+64)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
a:
	G = 4
	q = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[7]))))
	j = q * 12
	f = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[8])))
	H = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[9])))
	if uint32(H) <= uint32(f) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[8]))) = f + r
	I = *(*int32)(unsafe.Add(a, _consts[10]))
	J = 7
	*(*uint8)(unsafe.Add(a, uint32(I+int32(uint32(f)>>4)))) = uint8(J)
	g = f
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(g)
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	h = N + g
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(G)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(L)
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = 65536
	s = g + 16
	t = 2147483647
	if uint32(s) < uint32(t) {
		goto e
	}
	u = t
f:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = u
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*float64)(unsafe.Add(a, uint32(l0)))
	d = v + base.I32_trunc_sat_f64_u(Y)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 117901063
	i = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = i
	O = 4
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(O)
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[16])))
	if w != 0 {
		goto g
	}
	P = 0
	Q = m.G0
	c = Q - 32
	m.G0 = c
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	e = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[17])))
	k = Fn2609(m, e, e)
	a = m.M
	x = e << 3
	if x == P {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	S = *(*int32)(unsafe.Add(a, uint32(l+k)+4))
	base.MemoryCopy(m, l+S, l+88856, x)
h:
	if e < 1 {
		goto i
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	n = 88856
	o = T
	p = U
j:
	A = *(*int64)(unsafe.Add(a, uint32(p+n)))
	if A&-8796093022208 != -1618481116086272 {
		y = p
		goto k
	}
	V = Fn2618(m, base.I32_wrap_i64(A))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_convert_i32_u(V)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = B
	Z = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = Z
	Fn2615(m, k, o, c)
	a = m.M
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	y = W
k:
	z = o + 1
	if e != z {
		n = n + 8
		o = z
		p = y
		goto j
	}
i:
	m.G0 = c + 32
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(k)
	aa = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	Fn1490(m, b+32, b+16, 1058624, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
l:
	m.G0 = b + 2112
	return
b:
	return
c:
	K = Fn2540(m, r, 7)
	a = m.M
	g = K
	goto d
e:
	u = s
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(w)
	goto l
}
func Fn697(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var d, b, e, f, g, h int32
	var i, j, k, l, n, o, c int64
	d = m.G0
	b = d - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(e-(b+48)) < 131073 {
		goto a
	}
	Fn937(m, b+48)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	i = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	Fn695(m, b+32, l1, float64(8.390656e+06), float64(8), b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
d:
	m.G0 = b + 2096
	return
b:
	return
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	goto d
}
func Fn698(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var d, b, e, f, g, h int32
	var i, j, k, l, n, o, c int64
	d = m.G0
	b = d - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(e-(b+48)) < 131073 {
		goto a
	}
	Fn937(m, b+48)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	i = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	Fn696(m, b+32, l1, float64(2048), float64(8), b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
d:
	m.G0 = b + 2096
	return
b:
	return
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	goto d
}
func Fn701(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var f, b, g, h, i, j, c, d, e int32
	var k, l, n, o, p, q, r, s, t, u, v, w int64
	var x float64
	f = m.G0
	b = f - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(g-(b+80)) < 131073 {
		goto a
	}
	Fn937(m, b+80)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	k = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	Fn696(m, b+64, l1, float64(4), float64(2), b+48, b+32)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto d
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(x) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	t = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
f:
	m.G0 = b + 2128
	return
b:
	return
d:
	v = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	goto f
}
func Fn702(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, b, h, i, j, k, c, d, e int32
	var l, n, o, p, q, r, s, t, u, v, w, x int64
	var f, y float64
	g = m.G0
	b = g - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(h-(b+80)) < 131073 {
		goto a
	}
	Fn937(m, b+80)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	f = float64(4)
	Fn696(m, b+64, l1, f, f, b+48, b+32)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k == 0 {
		goto d
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	t = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	y = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(y) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	u = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	v = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
f:
	m.G0 = b + 2128
	return
b:
	return
d:
	w = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	goto f
}
func Fn710(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var f, b, g, h, i, j, c, d, e int32
	var k, l, n, o, p, q, r, s, t, u, v, w int64
	var x float64
	f = m.G0
	b = f - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(g-(b+80)) < 131073 {
		goto a
	}
	Fn937(m, b+80)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	k = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	Fn695(m, b+64, l1, float64(4.194308e+06), float64(4), b+48, b+32)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto d
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(x) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	t = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
f:
	m.G0 = b + 2128
	return
b:
	return
d:
	v = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	goto f
}
func Fn711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var d, b, e, f, g, h int32
	var i, j, k, l, n, o, c int64
	d = m.G0
	b = d - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(e-(b+48)) < 131073 {
		goto a
	}
	Fn937(m, b+48)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	i = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	Fn695(m, b+32, l1, float64(4), float64(2), b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
d:
	m.G0 = b + 2096
	return
b:
	return
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	goto d
}
func Fn716(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var f, b, g, h, i, j, k, c, d, e int32
	var l, n, o, p, q, r, s, t, u, v, w, x, y, z int64
	var A float64
	f = m.G0
	b = f - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(g-(b+112)) < 131073 {
		goto b
	}
	Fn937(m, b+112)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	Fn683(m, b+96, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	Fn706(m, b+80, l1, b+64, b+48, b+32)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k == 0 {
		goto d
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	A = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(A) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	w = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
f:
	m.G0 = b + 2160
	return
a:
	return
d:
	y = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	goto f
}
func Fn755(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g, h, i int32
	var j, k, l, n, o, p, q, r, s, t, c int64
	d = m.G0
	b = d - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(e-(b+96)) < 131073 {
		goto b
	}
	Fn937(m, b+96)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
b:
	Fn747(m, b+80, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l6)))
	p = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	q = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	r = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	Fn748(m, b+64, l1, b+48, b+32, b+16, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == 0 {
		goto c
	}
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
d:
	m.G0 = b + 2144
	return
a:
	return
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	goto d
}
func Fn904(m *base.Module, l0 float64, l1 int32) float64 {
	var c, d, a float64
	var e, f, g, h, b int32
	if l1 < 1024 {
		if -1023 < l1 {
			a = l0
			b = l1
		} else {
			d = base.F64_mul(l0, float64(2.004168360008973e-292))
			if uint32(l1) <= 4294965304 {
				g = -2960
				if uint32(g) < uint32(l1) {
					h = l1
				} else {
					h = g
				}
				a = base.F64_mul(d, float64(2.004168360008973e-292))
				b = h + 1938
			} else {
				a = d
				b = l1 + 969
			}
		}
	} else {
		c = base.F64_mul(l0, float64(8.98846567431158e+307))
		if 2047 <= uint32(l1) {
			e = 3069
			if uint32(l1) < uint32(e) {
				f = l1
			} else {
				f = e
			}
			a = base.F64_mul(c, float64(8.98846567431158e+307))
			b = f + -2046
		} else {
			a = c
			b = l1 + -1023
		}
	}
	return base.F64_mul(a, base.F64_reinterpret_i64(base.I64_extend_i32_u(b+1023)<<52))
}
func Fn910(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, h, q, i, c, j, r, d, s, f, t, k, l, n, o, p int32
	var g, a int64
	b = 0
b:
	h = b + 1
	q = int32(*(*uint8)(unsafe.Add(e, uint32(l0+b))))
	if q != 0 {
		b = h
		goto b
	}
	o = 0
	i = b + o
	c = o
c:
	j = c + 1
	r = int32(*(*uint8)(unsafe.Add(e, uint32(l1+c))))
	if r != 0 {
		c = j
		goto c
	}
	g = 0
	if h == 1 {
		a = g
		goto a
	}
	if j == 1 {
		a = g
		goto a
	}
	p = 0
	d = p
d:
	s = int32(*(*uint8)(unsafe.Add(e, uint32(l0+d))))
	f = 0
e:
	t = int32(*(*uint8)(unsafe.Add(e, uint32(l1+f))))
	if s&255 == t {
		goto f
	}
	k = f + 1
	if c+p == k {
		goto g
	}
	f = k
	goto e
a:
	if a&4294967296 == 0 {
		goto h
	}
	n = base.I32_wrap_i64(a)
i:
	return n
j:
	a = g
	goto a
g:
	l = d + 1
	if i != l {
		d = l
		goto d
	}
	goto j
f:
	a = base.I64_extend_i32_u(d) | 4294967296
	goto a
h:
	n = i
	goto i
}
func Fn919(m *base.Module, l0 float64) float64 {
	F := m.M
	var aI, G, aJ, H, r, aa, I, k, aK, J, s, ab, K, l, aL, L int32
	var t, ac, N, n int32
	var j, a, ad, ae, y, z, af, f, O, ag, o, ah, ai, aj, u, ak float64
	var P, al, Q, am, g, b, an, ao, A, B, ap, h, R, aq, p, ar float64
	var as, at, v, au, S, av, T, aw, c, d, ax, ay, C, D, az, i float64
	var U, aA, q, aB, aC, aD, w, aE, V, aF, W, aG, e, x, aH float64
	var E, X, Y, Z int64
	aI = m.G0
	G = aI - 16
	m.G0 = G
	j = base.F64_abs(l0)
	E = base.I64_reinterpret_f64(j)
	if uint64(E) < 4603122931675955200 {
		goto k
	}
	if uint64(E) <= 4626322721511309311 {
		goto l
	}
	x = base.F64_add(base.F64_div(math.Float64frombits(uint64(0x8000000000000000)), j), float64(1))
d:
	m.G0 = G + 16
	if base.I64_reinterpret_f64(l0) < 0 {
		goto m
	}
	aH = x
n:
	return aH
k:
	if 4598272728187797503 < uint64(E) {
		goto o
	}
	if uint64(E) < 4503599627370496 {
		goto p
	}
	b = base.F64_mul(j, float64(-2))
	aK = m.G0
	J = aK - 16
	m.G0 = J
	if base.F64_eq(b, b) != 0 {
		goto q
	}
	c = math.Float64frombits(uint64(0x7ff8000000000000))
a:
	m.G0 = J + 16
	x = base.F64_div(base.F64_neg(c), base.F64_add(c, float64(2)))
	goto d
l:
	a = base.F64_add(j, j)
	aJ = m.G0
	H = aJ - 16
	m.G0 = H
	if base.F64_eq(a, a) != 0 {
		goto r
	}
	g = math.Float64frombits(uint64(0x7ff8000000000000))
b:
	m.G0 = H + 16
	x = base.F64_sub(float64(1), base.F64_div(float64(2), base.F64_add(g, float64(2))))
	goto d
r:
	ad = float64(-1)
	if base.F64_eq(a, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		g = ad
		goto b
	}
	X = base.I64_reinterpret_f64(a)
	r = base.I32_wrap_i64(int64(uint64(X)>>32)) & 2147483647
	if 1078159481 < uint32(r) {
		goto s
	}
	if uint32(r) <= 1071001154 {
		goto t
	}
	if 1072734898 <= uint32(r) {
		goto e
	}
	if X <= -1 {
		goto u
	}
	y = base.F64_add(a, float64(-0.6931471803691238))
	I = 1
	z = float64(1.9082149292705877e-10)
f:
	af = base.F64_sub(y, z)
	f = af
	k = I
	O = base.F64_sub(base.F64_sub(y, af), z)
v:
	ag = base.F64_mul(f, float64(0.5))
	o = base.F64_mul(f, ag)
	ah = base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	ai = base.F64_sub(float64(3), base.F64_mul(ag, ah))
	aj = base.F64_mul(o, base.F64_div(base.F64_sub(ah, ai), base.F64_sub(float64(6), base.F64_mul(f, ai))))
	if k != 0 {
		goto w
	}
	g = base.F64_sub(f, base.F64_sub(base.F64_mul(f, aj), o))
	goto b
x:
	if uint32(r) <= 1048575 {
		goto y
	}
	g = a
	goto b
u:
	y = base.F64_add(a, float64(0.6931471803691238))
	I = -1
	z = float64(-1.9082149292705877e-10)
	goto f
e:
	aa = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(a, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), a)))
	ae = base.F64_convert_i32_s(aa)
	y = base.F64_add(a, base.F64_mul(ae, float64(-0.6931471803691238)))
	I = aa
	z = base.F64_mul(ae, float64(1.9082149292705877e-10))
	goto f
t:
	if uint32(r) < 1016070144 {
		goto x
	}
	f = a
	k = 0
	O = float64(0)
	goto v
s:
	if !(uint32(r) <= 2146435072) {
		g = a
		goto b
	}
	if X < 0 {
		g = ad
		goto b
	}
	if base.F64_gt(a, float64(709.782712893384)) == 0 {
		goto e
	}
	g = math.Float64frombits(uint64(0x7ff0000000000000))
	goto b
y:
	*(*float32)(unsafe.Add(F, uint32(H)+12)) = base.F32_demote_f64(a)
	g = a
	goto b
w:
	u = base.F64_sub(base.F64_sub(base.F64_mul(f, base.F64_sub(aj, O)), O), o)
	switch k + 1 {
	case 0:
		goto z
	default:
	case 2:
		goto A
	}
	P = base.F64_reinterpret_i64(base.I64_extend_i32_u(k+1023) << 52)
	if 56 < uint32(k) {
		goto B
	}
	al = base.F64_reinterpret_i64(base.I64_extend_i32_u(1023-k) << 52)
	if 19 < uint32(k) {
		goto C
	}
	g = base.F64_mul(base.F64_add(base.F64_sub(float64(1), al), base.F64_sub(f, u)), P)
	goto b
D:
	g = base.F64_mul(base.F64_sub(u, base.F64_add(f, float64(0.5))), float64(-2))
	goto b
A:
	if base.F64_lt(f, float64(-0.25)) != 0 {
		goto D
	}
	ak = base.F64_sub(f, u)
	g = base.F64_add(base.F64_add(ak, ak), float64(1))
	goto b
z:
	g = base.F64_add(base.F64_mul(base.F64_sub(f, u), float64(0.5)), float64(-0.5))
	goto b
B:
	Q = base.F64_add(base.F64_sub(f, u), float64(1))
	if k == 1024 {
		goto E
	}
	am = base.F64_mul(Q, P)
F:
	g = base.F64_add(am, float64(-1))
	goto b
C:
	g = base.F64_mul(base.F64_add(base.F64_sub(f, base.F64_add(u, al)), float64(1)), P)
	goto b
E:
	am = base.F64_mul(base.F64_add(Q, Q), float64(8.98846567431158e+307))
	goto F
o:
	d = base.F64_add(j, j)
	aL = m.G0
	L = aL - 16
	m.G0 = L
	if base.F64_eq(d, d) != 0 {
		goto G
	}
	e = math.Float64frombits(uint64(0x7ff8000000000000))
c:
	m.G0 = L + 16
	x = base.F64_div(e, base.F64_add(e, float64(2)))
	goto d
p:
	*(*float32)(unsafe.Add(F, uint32(G)+12)) = base.F32_demote_f64(j)
	x = j
	goto d
q:
	an = float64(-1)
	if base.F64_eq(b, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		c = an
		goto a
	}
	Y = base.I64_reinterpret_f64(b)
	s = base.I32_wrap_i64(int64(uint64(Y)>>32)) & 2147483647
	if 1078159481 < uint32(s) {
		goto H
	}
	if uint32(s) <= 1071001154 {
		goto I
	}
	if 1072734898 <= uint32(s) {
		goto g
	}
	if Y <= -1 {
		goto J
	}
	A = base.F64_add(b, float64(-0.6931471803691238))
	K = 1
	B = float64(1.9082149292705877e-10)
h:
	ap = base.F64_sub(A, B)
	h = ap
	l = K
	R = base.F64_sub(base.F64_sub(A, ap), B)
K:
	aq = base.F64_mul(h, float64(0.5))
	p = base.F64_mul(h, aq)
	ar = base.F64_add(base.F64_mul(p, base.F64_add(base.F64_mul(p, base.F64_add(base.F64_mul(p, base.F64_add(base.F64_mul(p, base.F64_add(base.F64_mul(p, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	as = base.F64_sub(float64(3), base.F64_mul(aq, ar))
	at = base.F64_mul(p, base.F64_div(base.F64_sub(ar, as), base.F64_sub(float64(6), base.F64_mul(h, as))))
	if l != 0 {
		goto L
	}
	c = base.F64_sub(h, base.F64_sub(base.F64_mul(h, at), p))
	goto a
M:
	if uint32(s) <= 1048575 {
		goto N
	}
	c = b
	goto a
J:
	A = base.F64_add(b, float64(0.6931471803691238))
	K = -1
	B = float64(-1.9082149292705877e-10)
	goto h
g:
	ab = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(b, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), b)))
	ao = base.F64_convert_i32_s(ab)
	A = base.F64_add(b, base.F64_mul(ao, float64(-0.6931471803691238)))
	K = ab
	B = base.F64_mul(ao, float64(1.9082149292705877e-10))
	goto h
I:
	if uint32(s) < 1016070144 {
		goto M
	}
	h = b
	l = 0
	R = float64(0)
	goto K
H:
	if !(uint32(s) <= 2146435072) {
		c = b
		goto a
	}
	if Y < 0 {
		c = an
		goto a
	}
	if base.F64_gt(b, float64(709.782712893384)) == 0 {
		goto g
	}
	c = math.Float64frombits(uint64(0x7ff0000000000000))
	goto a
N:
	*(*float32)(unsafe.Add(F, uint32(J)+12)) = base.F32_demote_f64(b)
	c = b
	goto a
L:
	v = base.F64_sub(base.F64_sub(base.F64_mul(h, base.F64_sub(at, R)), R), p)
	switch l + 1 {
	case 0:
		goto O
	default:
	case 2:
		goto P
	}
	S = base.F64_reinterpret_i64(base.I64_extend_i32_u(l+1023) << 52)
	if 56 < uint32(l) {
		goto Q
	}
	av = base.F64_reinterpret_i64(base.I64_extend_i32_u(1023-l) << 52)
	if 19 < uint32(l) {
		goto R
	}
	c = base.F64_mul(base.F64_add(base.F64_sub(float64(1), av), base.F64_sub(h, v)), S)
	goto a
S:
	c = base.F64_mul(base.F64_sub(v, base.F64_add(h, float64(0.5))), float64(-2))
	goto a
P:
	if base.F64_lt(h, float64(-0.25)) != 0 {
		goto S
	}
	au = base.F64_sub(h, v)
	c = base.F64_add(base.F64_add(au, au), float64(1))
	goto a
O:
	c = base.F64_add(base.F64_mul(base.F64_sub(h, v), float64(0.5)), float64(-0.5))
	goto a
Q:
	T = base.F64_add(base.F64_sub(h, v), float64(1))
	if l == 1024 {
		goto T
	}
	aw = base.F64_mul(T, S)
U:
	c = base.F64_add(aw, float64(-1))
	goto a
R:
	c = base.F64_mul(base.F64_add(base.F64_sub(h, base.F64_add(v, av)), float64(1)), S)
	goto a
T:
	aw = base.F64_mul(base.F64_add(T, T), float64(8.98846567431158e+307))
	goto U
G:
	ax = float64(-1)
	if base.F64_eq(d, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		e = ax
		goto c
	}
	Z = base.I64_reinterpret_f64(d)
	t = base.I32_wrap_i64(int64(uint64(Z)>>32)) & 2147483647
	if 1078159481 < uint32(t) {
		goto V
	}
	if uint32(t) <= 1071001154 {
		goto W
	}
	if 1072734898 <= uint32(t) {
		goto i
	}
	if Z <= -1 {
		goto X
	}
	C = base.F64_add(d, float64(-0.6931471803691238))
	N = 1
	D = float64(1.9082149292705877e-10)
j:
	az = base.F64_sub(C, D)
	i = az
	n = N
	U = base.F64_sub(base.F64_sub(C, az), D)
Y:
	aA = base.F64_mul(i, float64(0.5))
	q = base.F64_mul(i, aA)
	aB = base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	aC = base.F64_sub(float64(3), base.F64_mul(aA, aB))
	aD = base.F64_mul(q, base.F64_div(base.F64_sub(aB, aC), base.F64_sub(float64(6), base.F64_mul(i, aC))))
	if n != 0 {
		goto Z
	}
	e = base.F64_sub(i, base.F64_sub(base.F64_mul(i, aD), q))
	goto c
aa:
	if uint32(t) <= 1048575 {
		goto ab
	}
	e = d
	goto c
X:
	C = base.F64_add(d, float64(0.6931471803691238))
	N = -1
	D = float64(-1.9082149292705877e-10)
	goto j
i:
	ac = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(d, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), d)))
	ay = base.F64_convert_i32_s(ac)
	C = base.F64_add(d, base.F64_mul(ay, float64(-0.6931471803691238)))
	N = ac
	D = base.F64_mul(ay, float64(1.9082149292705877e-10))
	goto j
W:
	if uint32(t) < 1016070144 {
		goto aa
	}
	i = d
	n = 0
	U = float64(0)
	goto Y
V:
	if !(uint32(t) <= 2146435072) {
		e = d
		goto c
	}
	if Z < 0 {
		e = ax
		goto c
	}
	if base.F64_gt(d, float64(709.782712893384)) == 0 {
		goto i
	}
	e = math.Float64frombits(uint64(0x7ff0000000000000))
	goto c
ab:
	*(*float32)(unsafe.Add(F, uint32(L)+12)) = base.F32_demote_f64(d)
	e = d
	goto c
Z:
	w = base.F64_sub(base.F64_sub(base.F64_mul(i, base.F64_sub(aD, U)), U), q)
	switch n + 1 {
	case 0:
		goto ac
	default:
	case 2:
		goto ad
	}
	V = base.F64_reinterpret_i64(base.I64_extend_i32_u(n+1023) << 52)
	if 56 < uint32(n) {
		goto ae
	}
	aF = base.F64_reinterpret_i64(base.I64_extend_i32_u(1023-n) << 52)
	if 19 < uint32(n) {
		goto af
	}
	e = base.F64_mul(base.F64_add(base.F64_sub(float64(1), aF), base.F64_sub(i, w)), V)
	goto c
ag:
	e = base.F64_mul(base.F64_sub(w, base.F64_add(i, float64(0.5))), float64(-2))
	goto c
ad:
	if base.F64_lt(i, float64(-0.25)) != 0 {
		goto ag
	}
	aE = base.F64_sub(i, w)
	e = base.F64_add(base.F64_add(aE, aE), float64(1))
	goto c
ac:
	e = base.F64_add(base.F64_mul(base.F64_sub(i, w), float64(0.5)), float64(-0.5))
	goto c
ae:
	W = base.F64_add(base.F64_sub(i, w), float64(1))
	if n == 1024 {
		goto ah
	}
	aG = base.F64_mul(W, V)
ai:
	e = base.F64_add(aG, float64(-1))
	goto c
af:
	e = base.F64_mul(base.F64_add(base.F64_sub(i, base.F64_add(w, aF)), float64(1)), V)
	goto c
ah:
	aG = base.F64_mul(base.F64_add(W, W), float64(8.98846567431158e+307))
	goto ai
m:
	aH = base.F64_neg(x)
	goto n
}
func Fn923(m *base.Module, l0 float64, l1 int32) float64 {
	j := m.M
	var e, f, g, h, d, b int32
	var a, i, c int64
	if base.F64_eq(l0, l0) != 0 {
		e = 0
		a = base.I64_reinterpret_f64(l0)
		f = base.I32_wrap_i64(int64(uint64(a) >> 52))
		g = 2047
		h = f & g
		if h == g {
			b = e
			c = a
		} else {
			if h != 0 {
				b = f&2047 + -1022
				c = a&-9218868437227405313 | 4602678819172646912
			} else {
				if a&4503599627370495 == 0 {
					b = e
					c = a
				} else {
					d = base.I32_wrap_i64(base.I64_clz(a << 12))
					if uint32(d&63) < 51 {
						i = a << (uint(base.I64_extend_i32_u(d+1)) % 64) & 4503599627370495
					} else {
						i = 0
					}
					b = -1022 - d
					c = a&int64(-9223372036854775807-1) | i | 4602678819172646912
				}
			}
		}
		*(*int32)(unsafe.Add(j, uint32(l1))) = b
		return base.F64_reinterpret_i64(c)
	}
	*(*int32)(unsafe.Add(j, uint32(l1))) = 0
	return l0
}
func Fn924(m *base.Module, l0 float64) float64 {
	q := m.M
	var K, a, L, N, r, s, O, c, w, P, e, Q, R, S, g, T float64
	var x, U, y, V, b, W, X, d, aq, Y, Z, aa, ab, ac, i, j float64
	var ad, ae, ar, t, u, af, z, as, ag, ah, ai, aj, ak, k, l, al float64
	var am, at, v, n float64
	var A, au, B, h, an, C, f, D, E, F, G, H, I int32
	var J, ao, o, ap, p int64
	K = float64(1)
	if base.F64_eq(l0, float64(0)) != 0 {
		z = K
		goto d
	}
	a = base.F64_abs(l0)
	A = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l0))>>32)) & 2147483647
	if 1072049729 < uint32(A) {
		goto i
	}
	if uint32(A) < 1045430272 {
		z = K
		goto d
	}
	au = m.G0
	B = au - 16
	m.G0 = B
	if base.F64_eq(a, a) != 0 {
		goto j
	}
	b = math.Float64frombits(uint64(0x7ff8000000000000))
a:
	m.G0 = B + 16
	W = float64(1)
	X = base.F64_add(b, W)
	return base.F64_add(base.F64_div(base.F64_mul(b, b), base.F64_add(X, X)), W)
k:
	if base.F64_ne(a, a) != 0 {
		v = a
		goto b
	}
	ap = base.I64_reinterpret_f64(a)
	G = base.I32_wrap_i64(int64(uint64(ap) >> 63))
	p = int64(uint64(ap)>>32) & 2147483647
	if 1082532650 < uint64(p) {
		goto l
	}
	if uint64(p) <= 1071001154 {
		goto m
	}
	if uint64(p) <= 1072734898 {
		goto n
	}
o:
	as = *(*float64)(unsafe.Add(q, uint32(G<<3)+uint32(_consts[18])))
	H = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(a, float64(1.4426950408889634)), as))
p:
	ag = base.F64_convert_i32_s(H)
	ah = base.F64_add(a, base.F64_mul(ag, float64(-0.6931471803691238)))
	ai = base.F64_mul(ag, float64(1.9082149292705877e-10))
	aj = ah
	I = H
	ak = ai
	k = base.F64_sub(ah, ai)
q:
	l = base.F64_mul(k, k)
	al = base.F64_sub(k, base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, float64(4.1381367970572385e-08)), float64(-1.6533902205465252e-06))), float64(6.613756321437934e-05))), float64(-0.0027777777777015593))), float64(0.16666666666666602))))
	am = base.F64_add(base.F64_add(aj, base.F64_sub(base.F64_div(base.F64_mul(k, al), base.F64_sub(float64(2), al)), ak)), float64(1))
	if I == 0 {
		v = am
		goto b
	}
	at = Fn2676(m, am, I)
	q = m.M
	n = at
e:
	return base.F64_mul(base.F64_add(n, base.F64_div(float64(1), n)), float64(0.5))
d:
	return z
i:
	if uint32(A) < 1082535490 {
		goto k
	}
	d = base.F64_add(a, float64(-1416.0996898839683))
	if base.F64_ne(d, d) != 0 {
		t = d
		goto c
	}
	ao = base.I64_reinterpret_f64(d)
	D = base.I32_wrap_i64(int64(uint64(ao) >> 63))
	o = int64(uint64(ao)>>32) & 2147483647
	if 1082532650 < uint64(o) {
		goto r
	}
	if uint64(o) <= 1071001154 {
		goto s
	}
	if uint64(o) <= 1072734898 {
		goto t
	}
u:
	aq = *(*float64)(unsafe.Add(q, uint32(D<<3)+uint32(_consts[18])))
	E = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(d, float64(1.4426950408889634)), aq))
v:
	Y = base.F64_convert_i32_s(E)
	Z = base.F64_add(d, base.F64_mul(Y, float64(-0.6931471803691238)))
	aa = base.F64_mul(Y, float64(1.9082149292705877e-10))
	ab = Z
	F = E
	ac = aa
	i = base.F64_sub(Z, aa)
w:
	j = base.F64_mul(i, i)
	ad = base.F64_sub(i, base.F64_mul(j, base.F64_add(base.F64_mul(j, base.F64_add(base.F64_mul(j, base.F64_add(base.F64_mul(j, base.F64_add(base.F64_mul(j, float64(4.1381367970572385e-08)), float64(-1.6533902205465252e-06))), float64(6.613756321437934e-05))), float64(-0.0027777777777015593))), float64(0.16666666666666602))))
	ae = base.F64_add(base.F64_add(ab, base.F64_sub(base.F64_div(base.F64_mul(i, ad), base.F64_sub(float64(2), ad)), ac)), float64(1))
	if F == 0 {
		t = ae
		goto c
	}
	ar = Fn2676(m, ae, F)
	q = m.M
	u = ar
f:
	af = float64(2.247116418577895e+307)
	z = base.F64_mul(base.F64_mul(u, af), af)
	goto d
j:
	L = float64(-1)
	if base.F64_eq(a, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		b = L
		goto a
	}
	J = base.I64_reinterpret_f64(a)
	h = base.I32_wrap_i64(int64(uint64(J)>>32)) & 2147483647
	if 1078159481 < uint32(h) {
		goto x
	}
	if uint32(h) <= 1071001154 {
		goto y
	}
	if 1072734898 <= uint32(h) {
		goto g
	}
	if J <= -1 {
		goto z
	}
	r = base.F64_add(a, float64(-0.6931471803691238))
	C = 1
	s = float64(1.9082149292705877e-10)
h:
	O = base.F64_sub(r, s)
	c = O
	f = C
	w = base.F64_sub(base.F64_sub(r, O), s)
A:
	P = base.F64_mul(c, float64(0.5))
	e = base.F64_mul(c, P)
	Q = base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	R = base.F64_sub(float64(3), base.F64_mul(P, Q))
	S = base.F64_mul(e, base.F64_div(base.F64_sub(Q, R), base.F64_sub(float64(6), base.F64_mul(c, R))))
	if f != 0 {
		goto B
	}
	b = base.F64_sub(c, base.F64_sub(base.F64_mul(c, S), e))
	goto a
C:
	if uint32(h) <= 1048575 {
		goto D
	}
	b = a
	goto a
z:
	r = base.F64_add(a, float64(0.6931471803691238))
	C = -1
	s = float64(-1.9082149292705877e-10)
	goto h
g:
	an = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(a, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), a)))
	N = base.F64_convert_i32_s(an)
	r = base.F64_add(a, base.F64_mul(N, float64(-0.6931471803691238)))
	C = an
	s = base.F64_mul(N, float64(1.9082149292705877e-10))
	goto h
y:
	if uint32(h) < 1016070144 {
		goto C
	}
	c = a
	f = 0
	w = float64(0)
	goto A
x:
	if !(uint32(h) <= 2146435072) {
		b = a
		goto a
	}
	if J < 0 {
		b = L
		goto a
	}
	if base.F64_gt(a, float64(709.782712893384)) == 0 {
		goto g
	}
	b = math.Float64frombits(uint64(0x7ff0000000000000))
	goto a
D:
	*(*float32)(unsafe.Add(q, uint32(B)+12)) = base.F32_demote_f64(a)
	b = a
	goto a
B:
	g = base.F64_sub(base.F64_sub(base.F64_mul(c, base.F64_sub(S, w)), w), e)
	switch f + 1 {
	case 0:
		goto E
	default:
	case 2:
		goto F
	}
	x = base.F64_reinterpret_i64(base.I64_extend_i32_u(f+1023) << 52)
	if 56 < uint32(f) {
		goto G
	}
	U = base.F64_reinterpret_i64(base.I64_extend_i32_u(1023-f) << 52)
	if 19 < uint32(f) {
		goto H
	}
	b = base.F64_mul(base.F64_add(base.F64_sub(float64(1), U), base.F64_sub(c, g)), x)
	goto a
I:
	b = base.F64_mul(base.F64_sub(g, base.F64_add(c, float64(0.5))), float64(-2))
	goto a
F:
	if base.F64_lt(c, float64(-0.25)) != 0 {
		goto I
	}
	T = base.F64_sub(c, g)
	b = base.F64_add(base.F64_add(T, T), float64(1))
	goto a
E:
	b = base.F64_add(base.F64_mul(base.F64_sub(c, g), float64(0.5)), float64(-0.5))
	goto a
G:
	y = base.F64_add(base.F64_sub(c, g), float64(1))
	if f == 1024 {
		goto J
	}
	V = base.F64_mul(y, x)
K:
	b = base.F64_add(V, float64(-1))
	goto a
H:
	b = base.F64_mul(base.F64_add(base.F64_sub(c, base.F64_add(g, U)), float64(1)), x)
	goto a
J:
	V = base.F64_mul(base.F64_add(y, y), float64(8.98846567431158e+307))
	goto K
c:
	u = t
	goto f
L:
	t = base.F64_add(d, float64(1))
	goto c
t:
	E = D ^ 1 - D
	goto v
s:
	if uint64(o) <= 1043333120 {
		goto L
	}
	ab = d
	F = 0
	ac = float64(0)
	i = d
	goto w
r:
	if 2146435072 < uint64(o) {
		t = d
		goto c
	}
	if base.F64_gt(d, float64(709.782712893384)) != 0 {
		u = math.Float64frombits(uint64(0x7ff0000000000000))
		goto f
	}
	if base.F64_lt(d, float64(-745.1332191019411)) == 0 {
		goto u
	}
	u = float64(0)
	goto f
b:
	n = v
	goto e
M:
	v = base.F64_add(a, float64(1))
	goto b
n:
	H = G ^ 1 - G
	goto p
m:
	if uint64(p) <= 1043333120 {
		goto M
	}
	aj = a
	I = 0
	ak = float64(0)
	k = a
	goto q
l:
	if 2146435072 < uint64(p) {
		v = a
		goto b
	}
	if base.F64_gt(a, float64(709.782712893384)) != 0 {
		n = math.Float64frombits(uint64(0x7ff0000000000000))
		goto e
	}
	if base.F64_lt(a, float64(-745.1332191019411)) == 0 {
		goto o
	}
	n = float64(0)
	goto e
}
func Fn925(m *base.Module, l0 float64) float64 {
	var e, f, g int64
	var d, h, i, j, n int32
	var c, b, a, k, l float64
	e = base.I64_reinterpret_f64(l0)
	d = base.I32_wrap_i64(int64(uint64(e)>>32)) & 2147483647
	if !(uint32(d) < 2146435072) {
		return base.F64_add(l0, l0)
	}
	if uint32(d) < 1048576 {
		goto a
	}
	g = e
	i = d
	j = 715094163
b:
	n = base.I32_div_u_s(i, int32(3))
	c = base.F64_reinterpret_i64(base.I64_extend_i32_u(n+j)<<32 | g&int64(-9223372036854775807-1))
	b = base.F64_mul(base.F64_mul(c, c), base.F64_div(c, l0))
	a = base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_mul(base.F64_add(base.F64_mul(base.F64_mul(b, base.F64_mul(b, b)), base.F64_add(base.F64_mul(b, float64(0.14599619288661245)), float64(-0.758397934778766))), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(1.6214297201053545)), float64(-1.8849797954337717))), float64(1.87595182427177))), c))&-1073741824 + 2147483648)
	k = base.F64_div(l0, base.F64_mul(a, a))
	l = base.F64_add(base.F64_mul(base.F64_div(base.F64_sub(k, a), base.F64_add(base.F64_add(a, a), k)), a), a)
c:
	return l
a:
	f = base.I64_reinterpret_f64(base.F64_mul(l0, float64(1.8014398509481984e+16)))
	h = base.I32_wrap_i64(int64(uint64(f)>>32)) & 2147483647
	if h == 0 {
		l = l0
		goto c
	}
	g = f
	i = h
	j = 696219795
	goto b
}
func Fn932(m *base.Module, l0 int32) {
	a := m.M
	var d int64
	var e, b, c, f, g, k, h, i, j, l int32
	if l0 == 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(a, uint32(l0+-8)))
	e = int32(1) << (uint(base.I32_wrap_i64(d)) % 32)
	b = l0 - e
	c = int32(int64(base.I32_wrap_i64(int64(uint64(d)>>5))) + int64(e))
	if 32768 < uint32(c+4) {
		goto b
	}
	f = 32 - base.I32_clz(c+3)
	g = f & 65535 << 2
	k = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(f)&65535)%64))+-4))) = k
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[20]))) = b
	return
a:
	return
b:
	h = 16
	i = 32 - base.I32_clz(int32(uint32(c+65543)>>(uint(h)%32))+-1)
	j = i & 65535 << 2
	l = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(i)&65535)%64))<<(uint(h)%32)+-4))) = l
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[19]))) = b
	goto a
}
func Fn934(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r int64
	var c, s, g, t, h, u, v, w, x, y, z, i, N, A, B, j int32
	var e, k, O, l, C, n, P, D, E, o, F, b, Q, d, G, H int32
	var p, R, I, J, K, q, L, f int32
	r = base.I64_extend_i32_u(l0) * base.I64_extend_i32_u(l1)
	if base.I32_wrap_i64(int64(uint64(r)>>32)) != 0 {
		goto c
	}
	c = base.I32_wrap_i64(r)
	s = c + 20
	if uint32(s) < uint32(c+16) {
		goto d
	}
	g = s
e:
	t = 16
	if uint32(t) < uint32(g) {
		goto f
	}
	h = t
g:
	u = base.I32_clz(h + -1)
	if u != 0 {
		goto h
	}
	F = 0
i:
	b = F
a:
	if b != 0 {
		goto j
	}
c:
	Q = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = 48
	f = Q
b:
	return f
j:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(c)<<5 | 4
	d = b + 16
	if c == 0 {
		f = d
		goto b
	}
	G = c & 7
	if G == 0 {
		K = d
		goto k
	}
	H = G
	p = d
l:
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(R)
	I = p + 1
	J = H + -1
	if J != 0 {
		H = J
		p = I
		goto l
	}
	K = I
k:
	if uint32(c) < 8 {
		f = d
		goto b
	}
	q = K
m:
	*(*int64)(unsafe.Add(a, uint32(q))) = 0
	L = q + 8
	if L != d+c {
		q = L
		goto m
	}
	f = d
	goto b
h:
	v = 32 - u
	w = v&65535 + -3
	if uint32(w) < 13 {
		goto n
	}
	x = 32 - base.I32_clz(int32(uint32(h+65539)>>16)+-1)
	y = base.I32_wrap_i64(int64(1) << (uint(base.I64_extend_i32_u(x)&65535) % 64))
	z = x & 65535 << 2
	i = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[19])))
	if i == 0 {
		goto o
	}
	N = *(*int32)(unsafe.Add(a, uint32(y<<16+i+-4)))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[19]))) = N
	b = i
	goto a
d:
	g = -1
	goto e
f:
	h = g
	goto g
n:
	j = base.I32_wrap_i64(int64(1) << (uint(base.I64_extend_i32_u(v)&65535) % 64))
	e = w << 2
	k = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[22])))
	if k == 0 {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(j+k+-4)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[22]))) = O
	b = k
	goto a
o:
	A = base.MemoryGrow(m, y)
	a = m.M
	if A == -1 {
		goto q
	}
	B = A << 16
r:
	b = B
	goto a
q:
	B = 0
	goto r
p:
	l = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[23])))
	if l&65535 != 0 {
		goto s
	}
	C = 0
	n = *(*int32)(unsafe.Add(a, _consts[19]))
	if n == C {
		goto t
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, _consts[19])) = P
	o = n
u:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[23]))) = o + j
	b = o
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[23]))) = l + j
	b = l
	goto a
t:
	D = 1
	E = base.MemoryGrow(m, D)
	a = m.M
	if uint32(E+D) < 2 {
		F = C
		goto i
	}
	o = E << 16
	goto u
}
func Fn937(m *base.Module, l0 int32) {
	a := m.M
	var y, z, b, A, j, B, C, D, E, k, F, l, n, f, d, G int32
	var H, I, g, J, K, e, L, o, N, h, p, q, O int32
	var P, Q, r, s, t, u, v, i, w, R int64
	var c, S, x float64
	_, _, _, _ = y, C, D, J
	y = 0
	z = m.G0
	b = z - 48
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = l0
	if uint32(l0) <= uint32(A) {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, _consts[26]))
	if uint32(l0) < uint32(j) {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = j
a:
	m.G0 = b + 48
	return
g:
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[25])) = E + -8388608
	k = 45
	F = 1
	l = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l<<(uint(F)%32))+uint32(_consts[7]))))
	f = l * 12
	d = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[8])))
	G = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[9])))
	if uint32(G) <= uint32(d) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[8]))) = d + n
	H = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(H+int32(uint32(d)>>4)))) = uint8(k)
	g = d
i:
	P = *(*int64)(unsafe.Add(a, _consts[28]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	J = 0
	Q = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	e = b + 16
	r = *(*int64)(unsafe.Add(a, uint32(e)+8))
	s = r + -1
	if 3 < uint64(s) {
		goto b
	}
	switch base.I32_wrap_i64(s) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto j
	}
	t = *(*int64)(unsafe.Add(a, uint32(e)))
	if 18444492273895866367 < uint64(t) {
		goto k
	}
	u = t
l:
	i = u
c:
	*(*int64)(unsafe.Add(a, uint32(g+K))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(g)
	w = 45
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	R = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	Fn2536(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	B = *(*int32)(unsafe.Add(a, _consts[25]))
	if uint32(l0) < uint32(B) {
		goto g
	}
	C = m.Host.Unwind(m)
	a = m.M
	goto a
h:
	I = Fn2540(m, n, k)
	a = m.M
	g = I
	goto i
d:
	i = r<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(x)) | -2251799813685248
	goto c
b:
	S = *(*float64)(unsafe.Add(a, uint32(e)))
	x = S
	goto d
j:
	c = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_ge(c, float64(0)) == 0 {
		goto n
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		x = c
		goto d
	}
n:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto e
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto e
	}
	q = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
o:
	i = base.I64_extend_i32_u(q) | -2212217395085312
	goto c
k:
	u = 9221120237041090560
	goto l
e:
	L = 0
	o = Fn2518(m, L, 4)
	a = m.M
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	h = o + N
	v = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(h))) = base.F64_lt(c, float64(0))
	if uint64(v) < 4294967296 {
		goto p
	}
	p = 2
q:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = p
	q = o
	goto o
p:
	p = 1
	goto q
m:
	return
}
func Fn940(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, i, d, j int32
	var e, c, k, l int64
	var n float64
	f = m.G0
	b = f - 2064
	m.G0 = b
	if 33030144 <= uint32(b+16) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(g-(b+16)) < 131073 {
		goto a
	}
	Fn937(m, b+16)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto d
	}
a:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	i = *(*int32)(unsafe.Add(a, _consts[30]))
	n = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = base.I32_trunc_sat_f64_u(n)
	if uint32(i) <= uint32(d) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[31]))
	c = *(*int64)(unsafe.Add(a, uint32(j+d<<3)))
	if c == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(c) {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = c
c:
	k = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
b:
	m.G0 = b + 2064
	return
d:
	return
e:
	if c&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto c
}
func Fn950(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var e, a, f, g, h, i int32
	var c, d, j, k, l, n int64
	e = m.G0
	a = e - 2128
	m.G0 = a
	if 33030144 <= uint32(a+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(f-(a+80)) < 131073 {
		goto a
	}
	Fn937(m, a+80)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	c = 1
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = d
	j = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = j
	k = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	Fn1717(m, a+64, a+32, a+16)
	b = m.M
	h = m.ExcPending
	if h == 0 {
		l = *(*int64)(unsafe.Add(b, uint32(a)+72))
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = l
		n = *(*int64)(unsafe.Add(b, uint32(a)+64))
		*(*int64)(unsafe.Add(b, uint32(a))) = n
		i = Fn2630(m, a, 64088, 1)
		b = m.M
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
		*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_convert_i32_s(i)
		m.G0 = a + 2128
		return
	}
b:
	return
}
func Fn965(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var e, a, f, g, h, i int32
	var c, d, j, k, l, n int64
	e = m.G0
	a = e - 2128
	m.G0 = a
	if 33030144 <= uint32(a+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(f-(a+80)) < 131073 {
		goto a
	}
	Fn937(m, a+80)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	c = 1
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = d
	j = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = j
	k = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	Fn1717(m, a+64, a+32, a+16)
	b = m.M
	h = m.ExcPending
	if h == 0 {
		l = *(*int64)(unsafe.Add(b, uint32(a)+72))
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = l
		n = *(*int64)(unsafe.Add(b, uint32(a)+64))
		*(*int64)(unsafe.Add(b, uint32(a))) = n
		i = Fn2630(m, a, 64088, 1)
		b = m.M
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
		*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_convert_i32_s(i)
		m.G0 = a + 2128
		return
	}
b:
	return
}
func Fn969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, b, i, j, k, f, l, n, c, d, e int32
	var o, p float64
	var g, q, r, s, t, u, v, w, x, y, z, A, B, C int64
	h = m.G0
	b = h - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(i-(b+112)) < 131073 {
		goto a
	}
	Fn937(m, b+112)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	f = k + l1
	o = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = o
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	Fn1577(m, b+80, b+64, b+48, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto d
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	p = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(p) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	z = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
f:
	m.G0 = b + 2160
	return
b:
	return
d:
	B = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	goto f
}
func Fn978(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, f, g, h, i int32
	var j, k, l, n int64
	var c, d float64
	e = m.G0
	b = e - 2080
	m.G0 = b
	if 33030144 <= uint32(b+32) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(f-(b+32)) < 131073 {
		goto a
	}
	Fn937(m, b+32)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	h = Fn2630(m, b+16, 64976, 7)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	c = base.F64_convert_i32_s(h)
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	d = float64(0)
	if base.F64_gt(c, d)|base.F64_lt(c, d) != 0 {
		goto c
	}
	l = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	i = Fn2630(m, b, 64992, 1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(i)
c:
	m.G0 = b + 2080
	return
b:
	return
}
func Fn981(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, c, s, t, u, v, f, g, e, d, w, x, y, z, b, A int32
	var h, B, i, C, j, D, k, E, l, n, F, G, H, I, o, J int32
	var p int32
	var K float64
	var q, L, N int64
	r = m.G0
	c = r - 2048
	m.G0 = c
	if 33030144 <= uint32(c) {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-c) < 131073 {
		goto b
	}
	Fn937(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
b:
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	f = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(f<<1)+uint32(_consts[7]))))
	e = f * 12
	d = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[8])))
	w = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[9])))
	if uint32(w) <= uint32(d) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[8]))) = d + g
	x = *(*int32)(unsafe.Add(a, _consts[10]))
	y = 37
	*(*uint8)(unsafe.Add(a, uint32(x+int32(uint32(d)>>4)))) = uint8(y)
	b = d
e:
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(A+b))) = u
	h = 0
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	i = B + b + h
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(h)
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(C+b)+4)) = 1
	j = v + b
	K = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(j)+8)) = K
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(q)
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto a
	}
	D = 0
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	if k == D {
		goto a
	}
	if uint32(b) < uint32(k) {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, _consts[4]))
	l = int32(uint32(b) >> 5)
	n = E + l&134217472 + l&224
	L = *(*int64)(unsafe.Add(a, uint32(n)))
	N = *(*int64)(unsafe.Add(a, uint32(n)+16))
	if L&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(b)>>4)))%64))&(N^-1) == 0 {
		goto a
	}
f:
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	G = 1
	*(*uint8)(unsafe.Add(a, uint32(F+int32(uint32(b)>>9)))) = uint8(G)
a:
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[32]))
	o = Fn2518(m, H, 6)
	a = m.M
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	p = o + J
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(p))) = I + 52
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(o)
	m.G0 = c + 2048
	return
c:
	return
d:
	z = Fn2540(m, g, 37)
	a = m.M
	b = z
	goto e
}
func Fn982(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, f, g, h, c, i int32
	var j float64
	var d, k, l, n int64
	e = m.G0
	b = e - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(f-(b+48)) < 131073 {
		goto a
	}
	Fn937(m, b+48)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	j = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = j
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	k = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn983(m, l0, b+16, b)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		m.G0 = b + 2096
		return
	}
b:
	return
}
func Fn992(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, j, k, l int32
	var c, n, o, p, q, d, e, r, s, t, u, f int64
	var v float64
	g = m.G0
	b = g - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(h-(b+112)) < 131073 {
		goto b
	}
	Fn937(m, b+112)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j != 0 {
		goto c
	}
	v = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(v) != 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn1717(m, l0, b+16, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
d:
	m.G0 = b + 2160
	return
a:
	return
c:
	d = 1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	Fn942(m, b+80, b+64, b+48, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	goto d
}
func Fn997(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ac, x, ad, ae, af, y, b, c, ag, z, ah, ai, A, j, aj, ak int32
	var B, C, al, d, k, am, e, an, ao, D, E, ap, F, l, aq, G int32
	var ar, as, n, H, I, o, J, at, f, g, au, K, av, aw, L, p int32
	var ax, ay, N, O, az, h, q, aA, i, aB, aC, P, Q, aD, R, r int32
	var aE, aF, aG, s, S, T, aH, U, t, aI, V, W, aJ, X, u, aK int32
	var aL, Y, v, aM, Z, aa, aN, ab, w int32
	_, _, _, _, _, _, _, _, _, _, _ = ai, ak, am, ao, aw, ay, aA, aC, aE, aH, aK
	ac = 0
	x = *(*int32)(unsafe.Add(a, _consts[35]))
	if x == ac {
		goto a
	}
	if l1 == 4 {
		goto a
	}
	if l1 == 67 {
		goto a
	}
	if l1 == 195 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(l0) < uint32(ad) {
		goto d
	}
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[36]))
	y = af + int32(uint32(l0)>>3)&536870910
	if l2 == ae {
		goto e
	}
	b = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if b == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, _consts[35]))
	if b == c {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, _consts[37]))
	z = ag + b<<2
	ah = *(*int32)(unsafe.Add(a, uint32(z)))
	if ah == c {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = c
	ai = 0
	A = *(*int32)(unsafe.Add(a, _consts[38]))
	j = *(*int32)(unsafe.Add(a, _consts[39]))
	aj = *(*int32)(unsafe.Add(a, _consts[40]))
	if j != aj {
		d = A
		k = j
		goto f
	}
	ak = 0
	B = j<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[40])) = B
	C = Fn933(m, A, B<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[38])) = C
	al = *(*int32)(unsafe.Add(a, _consts[39]))
	d = C
	k = al
f:
	am = 0
	e = k + 1
	*(*int32)(unsafe.Add(a, _consts[39])) = e
	*(*int32)(unsafe.Add(a, uint32(d+k<<2))) = c
	an = *(*int32)(unsafe.Add(a, _consts[40]))
	if e != an {
		F = d
		l = e
		goto g
	}
	ao = 0
	D = e<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[40])) = D
	E = Fn933(m, d, D<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[38])) = E
	ap = *(*int32)(unsafe.Add(a, _consts[39]))
	F = E
	l = ap
g:
	*(*int32)(unsafe.Add(a, _consts[39])) = l + 1
	*(*int32)(unsafe.Add(a, uint32(F+l<<2))) = b
b:
	return
h:
	aH = 33776152
	U = *(*int32)(unsafe.Add(a, _consts[41]))
	t = *(*int32)(unsafe.Add(a, _consts[42]))
	aI = *(*int32)(unsafe.Add(a, _consts[43]))
	if t != aI {
		X = U
		u = t
		goto i
	}
	V = t<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[43])) = V
	W = Fn933(m, U, V<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[41])) = W
	aJ = *(*int32)(unsafe.Add(a, _consts[42]))
	X = W
	u = aJ
i:
	*(*int32)(unsafe.Add(a, _consts[42])) = u + 1
	*(*int32)(unsafe.Add(a, uint32(X+u<<2))) = l0
	aK = 33776152
	aL = *(*int32)(unsafe.Add(a, _consts[35]))
	Y = *(*int32)(unsafe.Add(a, _consts[41]))
	v = *(*int32)(unsafe.Add(a, _consts[42]))
	aM = *(*int32)(unsafe.Add(a, _consts[43]))
	if v != aM {
		ab = Y
		w = v
		goto j
	}
	Z = v<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[43])) = Z
	aa = Fn933(m, Y, Z<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[41])) = aa
	aN = *(*int32)(unsafe.Add(a, _consts[42]))
	ab = aa
	w = aN
j:
	*(*int32)(unsafe.Add(a, _consts[42])) = w + 1
	*(*int32)(unsafe.Add(a, uint32(ab+w<<2))) = aL
	return
a:
	return
d:
	if l1 == 6 {
		goto a
	}
	if l2 == 0 {
		goto h
	}
	aq = 0
	G = *(*int32)(unsafe.Add(a, _consts[42]))
	if G == aq {
		goto a
	}
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[41]))
	n = 4
	H = ar
	I = G
	o = as
k:
	J = o + n
	at = *(*int32)(unsafe.Add(a, uint32(J+-4)))
	if at != l0 {
		s = I
		S = o
		goto l
	}
	f = *(*int32)(unsafe.Add(a, uint32(J)))
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, _consts[35]))
	if f == g {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, _consts[37]))
	K = au + f<<2
	av = *(*int32)(unsafe.Add(a, uint32(K)))
	if av == g {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = g
	aw = 0
	L = *(*int32)(unsafe.Add(a, _consts[38]))
	p = *(*int32)(unsafe.Add(a, _consts[39]))
	ax = *(*int32)(unsafe.Add(a, _consts[40]))
	if p != ax {
		h = L
		q = p
		goto m
	}
	ay = 0
	N = p<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[40])) = N
	O = Fn933(m, L, N<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[38])) = O
	az = *(*int32)(unsafe.Add(a, _consts[39]))
	h = O
	q = az
m:
	aA = 0
	i = q + 1
	*(*int32)(unsafe.Add(a, _consts[39])) = i
	*(*int32)(unsafe.Add(a, uint32(h+q<<2))) = g
	aB = *(*int32)(unsafe.Add(a, _consts[40]))
	if i != aB {
		R = h
		r = i
		goto n
	}
	aC = 0
	P = i<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[40])) = P
	Q = Fn933(m, h, P<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[38])) = Q
	aD = *(*int32)(unsafe.Add(a, _consts[39]))
	R = Q
	r = aD
n:
	*(*int32)(unsafe.Add(a, _consts[39])) = r + 1
	*(*int32)(unsafe.Add(a, uint32(R+r<<2))) = f
c:
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[42]))
	aG = *(*int32)(unsafe.Add(a, _consts[41]))
	s = aF
	S = aG
l:
	T = H + 2
	if uint32(T) < uint32(s) {
		n = n + 8
		H = T
		I = s
		o = S
		goto k
	}
	goto a
e:
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(x)
	return
}
func Fn998(m *base.Module, l0 int32) {
	a := m.M
	var b, p, h, q, r, i, e, s, t, j, k, u, c, f, v, d int32
	var w, x, l, n, y, o, g int32
	_, _, _, _ = r, t, v, x
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, _consts[35]))
		if l0 == b {
		} else {
			p = *(*int32)(unsafe.Add(a, _consts[37]))
			h = p + l0<<2
			q = *(*int32)(unsafe.Add(a, uint32(h)))
			if q == b {
			} else {
				*(*int32)(unsafe.Add(a, uint32(h))) = b
				r = 0
				i = *(*int32)(unsafe.Add(a, _consts[38]))
				e = *(*int32)(unsafe.Add(a, _consts[39]))
				s = *(*int32)(unsafe.Add(a, _consts[40]))
				if e != s {
					c = i
					f = e
				} else {
					t = 0
					j = e<<1 + 64
					*(*int32)(unsafe.Add(a, _consts[40])) = j
					k = Fn933(m, i, j<<2)
					a = m.M
					*(*int32)(unsafe.Add(a, _consts[38])) = k
					u = *(*int32)(unsafe.Add(a, _consts[39]))
					c = k
					f = u
				}
				v = 0
				d = f + 1
				*(*int32)(unsafe.Add(a, _consts[39])) = d
				*(*int32)(unsafe.Add(a, uint32(c+f<<2))) = b
				w = *(*int32)(unsafe.Add(a, _consts[40]))
				if d != w {
					o = c
					g = d
				} else {
					x = 0
					l = d<<1 + 64
					*(*int32)(unsafe.Add(a, _consts[40])) = l
					n = Fn933(m, c, l<<2)
					a = m.M
					*(*int32)(unsafe.Add(a, _consts[38])) = n
					y = *(*int32)(unsafe.Add(a, _consts[39]))
					o = n
					g = y
				}
				*(*int32)(unsafe.Add(a, _consts[39])) = g + 1
				*(*int32)(unsafe.Add(a, uint32(o+g<<2))) = l0
			}
		}
	}
	return
}
func Fn1000(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, p, d, q, b, r, f, s, t, u, c, v, w, x, y, g int32
	var z, h, A, i, B, C, D, j, E, k, l, F int32
	var e, n, G, H float64
	_, _ = z, E
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[35]))
	d = *(*int32)(unsafe.Add(a, _consts[36]))
	if d == o {
		goto a
	}
	e = *(*float64)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != 4 {
		n = e
		goto e
	}
	if base.F64_lt(e, float64(2.251799813685248e+15)) != 0 {
		b = 0
		goto f
	}
	n = base.F64_add(e, float64(-2.251799813685248e+15))
e:
	b = base.I32_trunc_sat_f64_s(n)
f:
	r = 0
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(b) < uint32(f) {
		c = r
		goto c
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[44]))
	if uint32(t) <= uint32(b) {
		c = s
		goto c
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(d+int32(uint32(b)>>3)&536870910))))
	c = u
c:
	*(*int32)(unsafe.Add(a, _consts[35])) = c
	if uint32(l1) < uint32(f) {
		goto a
	}
	if c != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(d+int32(uint32(l1)>>3)&536870910))))
	*(*int32)(unsafe.Add(a, _consts[35])) = v
a:
	G = *(*float64)(unsafe.Add(a, uint32(l2)))
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Fn2553(m, G, w)
	a = m.M
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[36]))
	if y == x {
		goto b
	}
d:
	g = *(*int32)(unsafe.Add(a, _consts[45]))
	if g < 1 {
		goto g
	}
	z = 0
	h = g + -1
	*(*int32)(unsafe.Add(a, _consts[45])) = h
	A = *(*int32)(unsafe.Add(a, _consts[46]))
	i = A + h<<3
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	C = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Fn2552(m, B, C)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, _consts[35])) = p
	return
g:
	D = 0
	j = *(*int32)(unsafe.Add(a, _consts[47]))
	if j == D {
		goto b
	}
	E = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = j + -1
	k = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = (k + 1) & 15
	l = k << 4
	H = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[49])))
	F = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[50])))
	Fn2553(m, H, F)
	a = m.M
	goto d
	goto b
}
func Fn1008(m *base.Module) {
	a := m.M
	var f, b, g, h, i, j, k, c, d, e, l, n int32
	_ = l
	f = m.G0
	b = f - 512
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[51]))
	if g != 0 {
	} else {
		h = 0
		i = *(*int32)(unsafe.Add(a, _consts[52]))
		*(*int32)(unsafe.Add(a, _consts[52])) = i + 1
		*(*int32)(unsafe.Add(a, _consts[53])) = h
		j = 0
		k = *(*int32)(unsafe.Add(a, _consts[54]))
		if k == j {
		} else {
			c = 0
			*(*int32)(unsafe.Add(a, _consts[55])) = 1
			*(*int32)(unsafe.Add(a, _consts[54])) = c
			*(*int32)(unsafe.Add(a, _consts[56])) = c
			d = 33846320
			e = 512
			base.MemoryCopy(m, b, d, e)
			Fn2548(m, c)
			a = m.M
			base.MemoryCopy(m, d, b, e)
			*(*int32)(unsafe.Add(a, _consts[55])) = c
		}
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = n + 1
	m.G0 = b + 512
	return
}
func Fn1011(m *base.Module) {
	b := m.M
	var d, e, a, f, g, h, i int32
	var c, j, k int64
	_, _ = d, h
	d = 0
	e = m.G0
	a = e - 112
	m.G0 = a
	f = *(*int32)(unsafe.Add(b, _consts[51]))
	*(*int32)(unsafe.Add(b, _consts[51])) = f + 1
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = -4611686018427387904
	j = *(*int64)(unsafe.Add(b, _consts[57]))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = j
	k = *(*int64)(unsafe.Add(b, _consts[58]))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(a))) = c
	Fn1752(m, a+48, a+32, a+16, a, 2, a+96)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	h = 0
	i = *(*int32)(unsafe.Add(b, _consts[51]))
	*(*int32)(unsafe.Add(b, _consts[51])) = i + -1
	m.G0 = a + 112
	return
}
func Fn1035(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, i int32
	var j, k, c, d, l, n, o, p, q, r int64
	var s float64
	e = m.G0
	b = e - 80
	m.G0 = b
	j = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != 7 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(s) == 0 {
		goto a
	}
	c = 195
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	d = 4658340495817179136
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	l = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1161(m, b+48, b+32, b+16)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	h = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if h != 1 {
		goto d
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
c:
	m.G0 = b + 80
	return
b:
	return
d:
	q = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	Fn1023(m, l0, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn1046(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, y, b, z, g, n, A, o, j, B, p, c, C, q, h, k int32
	var d, D, E, F, G, H, I, J, e, r, l, K, s, t, L, N int32
	var O, P, Q int32
	var R, f, u, S float64
	var i, T, U, v, w int64
	_, _ = x, L
	x = 0
	y = m.G0
	b = y - 64
	m.G0 = b
	R = *(*float64)(unsafe.Add(a, _consts[59]))
	z = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_s(z)
	i = 1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	T = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	g = b + 48
	n = base.I32_trunc_sat_f64_u(R)
	Fn2623(m, g, n, b+16)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_s(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	U = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = U
	Fn2623(m, g, n, b)
	a = m.M
	A = *(*int32)(unsafe.Add(a, _consts[60]))
	o = A + 4
	j = *(*int32)(unsafe.Add(a, _consts[61]))
	if o <= j {
		goto d
	}
	if j != 0 {
		goto e
	}
	f = float64(4096)
f:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto b
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto b
	}
	p = base.I32_trunc_sat_f64_s(f)
g:
	c = p
h:
	if c < o {
		c = c << 1
		goto h
	}
	if uint32(c) < 8193 {
		goto i
	}
	C = Fn2540(m, c, 0)
	a = m.M
	e = C
a:
	r = 2147483647
	if uint32(e) < uint32(r) {
		goto j
	}
	l = r
k:
	u = *(*float64)(unsafe.Add(a, _consts[62]))
	if base.F64_eq(u, float64(0)) != 0 {
		goto c
	}
	K = 0
	s = *(*int32)(unsafe.Add(a, _consts[60]))
	if s == K {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, t+l, t+base.I32_trunc_sat_f64_u(u), s)
c:
	*(*int64)(unsafe.Add(a, _consts[63])) = 195
	L = 0
	*(*float64)(unsafe.Add(a, _consts[62])) = base.F64_convert_i32_u(l)
	*(*int32)(unsafe.Add(a, _consts[61])) = c
d:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(g))) = v
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	S = *(*float64)(unsafe.Add(a, _consts[62]))
	P = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(O+base.I32_trunc_sat_f64_u(S)+P))) = N
	w = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	Q = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, _consts[60])) = Q + 4
	m.G0 = b + 64
	return
b:
	B = Fn2527(m, f)
	a = m.M
	p = B
	goto g
e:
	f = base.F64_convert_i32_s(j)
	goto f
i:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c+7)>>3))+uint32(_consts[64]))))
	h = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[7]))))
	k = q * 12
	d = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[8])))
	D = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[9])))
	if uint32(D) <= uint32(d) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[8]))) = d + h
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[10]))
	G = 254
	*(*uint8)(unsafe.Add(a, uint32(F+int32(uint32(d)>>4)))) = uint8(G)
	if h == E {
		e = d
		goto a
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, I+d, H, h)
	e = d
	goto a
l:
	J = Fn2540(m, h, 0)
	a = m.M
	e = J
	goto a
j:
	l = e
	goto k
}
func Fn1075(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, g, l int32
	var e, n, d float64
	var f, h, i, o, p, q, c, r, s, t, u int64
	j = m.G0
	b = j - 80
	m.G0 = b
	e = *(*float64)(unsafe.Add(a, uint32(l1)))
	f = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if base.I32_wrap_i64(f) != 7 {
		d = e
		c = f
		goto b
	}
	if base.I32_trunc_sat_f64_u(e) == 0 {
		d = e
		c = f
		goto b
	}
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	i = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	Fn1161(m, b+48, b+32, b+16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+48))
	q = *(*int64)(unsafe.Add(a, uint32(b)+56))
	d = n
	c = q
b:
	g = base.I32_wrap_i64(c)
	if g != 5 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
a:
	m.G0 = b + 80
	return
c:
	return
d:
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = d
	if g&-129 == 67 {
		r = *(*int64)(unsafe.Add(a, uint32(b)+72))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
		s = *(*int64)(unsafe.Add(a, uint32(b)+64))
		*(*int64)(unsafe.Add(a, uint32(l0))) = s
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	Fn1016(m, l0, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	goto a
	goto a
}
func Fn1123(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, j, e, t, f, g, k, c, l, n, d, o, h, p, q, r int32
	var i int32
	var u, b float64
	s = 0
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	u = *(*float64)(unsafe.Add(a, uint32(l0)))
	e = j + base.I32_trunc_sat_f64_u(u)
	t = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	g = *(*int32)(unsafe.Add(a, uint32(j+(t-f)+-4)))
	if !(s <= g) {
		return -1
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if -1 < k {
		i = k
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 83 <= c {
		goto d
	}
	d = 1
b:
	o = -1
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if o < h {
		goto e
	}
	if g < f {
		i = o
		goto a
	}
	b = base.F64_floor(base.F64_div(base.F64_convert_i32_s(g-f), base.F64_convert_i32_u(d)))
	if base.F64_gt(b, float64(-2.147483649e+09)) == 0 {
		goto c
	}
	if base.F64_lt(b, float64(2.147483648e+09)) == 0 {
		goto c
	}
	return base.I32_trunc_sat_f64_s(b)
a:
	return i
d:
	if !(85 <= uint32(c)) {
		d = 2
		goto b
	}
	if !(87 <= uint32(c)) {
		d = 4
		goto b
	}
	if c == 90 {
		goto f
	}
	l = 8
g:
	if c == 89 {
		goto h
	}
	n = l
i:
	d = n
	goto b
f:
	l = 4
	goto g
h:
	n = 2
	goto i
e:
	if g < h*d+f {
		goto j
	}
	r = h
k:
	i = r
	goto a
c:
	if base.F64_lt(b, float64(0)) != 0 {
		goto l
	}
	p = 2147483647
m:
	if base.F64_ne(b, b) != 0 {
		goto n
	}
	q = p
o:
	return q
l:
	p = -2147483648
	goto m
n:
	q = 0
	goto o
j:
	r = -1
	goto k
}
func Fn1125(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, b, A, B, r, h, C, i, j, s, e, t, u, f, n, D int32
	var o, p, E, v int32
	var w, F, G, H, I, J int64
	var K, L, c, q, x, y, g, N, k, d, l float64
	z = m.G0
	b = z - 48
	m.G0 = b
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(w) != 1 {
		l = float64(0)
		goto b
	}
	if w != 1 {
		goto i
	}
	K = *(*float64)(unsafe.Add(a, uint32(l2)))
	c = K
j:
	q = float64(0)
	if base.F64_gt(c, q) == 0 {
		goto e
	}
	if base.F64_le(c, float64(2.147483647e+09)) == 0 {
		goto e
	}
	x = base.F64_trunc(c)
	if base.F64_eq(c, x) != 0 {
		goto c
	}
	if base.F64_eq(base.F64_copysign(base.F64_sub(c, x), c), float64(0)) != 0 {
		goto c
	}
	l = q
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = l
	m.G0 = b + 48
	return
i:
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	Fn1035(m, b+32, b+16)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		L = *(*float64)(unsafe.Add(a, uint32(b)+32))
		c = L
		goto j
	}
	return
c:
	y = *(*float64)(unsafe.Add(a, uint32(l2)))
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	g = float64(0)
	B = 0
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	N = *(*float64)(unsafe.Add(a, uint32(b)))
	h = r + base.I32_trunc_sat_f64_u(N)
	C = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	j = *(*int32)(unsafe.Add(a, uint32(r+(C-i)+-4)))
	if j < B {
		d = g
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if -1 < s {
		p = s
		goto f
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+8))
	e = base.I32_wrap_i64(J)
	if 83 <= e {
		goto k
	}
	f = 1
d:
	n = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if -1 < n {
		goto l
	}
	if j < i {
		d = g
		goto a
	}
	k = base.F64_floor(base.F64_div(base.F64_convert_i32_s(j-i), base.F64_convert_i32_u(f)))
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto g
	}
	o = base.I32_trunc_sat_f64_s(k)
m:
	if o < 0 {
		d = g
		goto a
	}
	p = o
f:
	d = base.F64_convert_i32_u(p)
a:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto h
	}
	v = base.I32_trunc_sat_f64_s(d)
n:
	l = base.F64_convert_i32_u(base.F64_ge(y, g) & base.F64_lt(y, base.F64_convert_i32_s(v)))
	goto b
e:
	if base.F64_ne(base.F64_sub(c, base.F64_trunc(c)), float64(0)) != 0 {
		l = q
		goto b
	}
	goto c
k:
	if !(85 <= uint32(e)) {
		f = 2
		goto d
	}
	if !(87 <= uint32(e)) {
		f = 4
		goto d
	}
	if e == 90 {
		goto o
	}
	t = 8
p:
	if e == 89 {
		goto q
	}
	u = t
r:
	f = u
	goto d
o:
	t = 4
	goto p
q:
	u = 2
	goto r
g:
	D = Fn2527(m, k)
	a = m.M
	o = D
	goto m
l:
	if n*f+i <= j {
		p = n
		goto f
	}
	d = g
	goto a
h:
	E = Fn2527(m, d)
	a = m.M
	v = E
	goto n
}
func Fn1126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var H, c, s, t, u, I, v, h, J, i, j, w, f, x, y, g int32
	var p, K, q, r, L, z, A, N, B, C, D, E, O, P int32
	var k, d, Q, R, l, S, n, b, e, F, G, o float64
	var T, U, V int64
	H = m.G0
	c = H - 16
	m.G0 = c
	k = *(*float64)(unsafe.Add(a, uint32(l2)))
	d = base.F64_add(k, float64(1))
	Q = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(Q, float64(0)) != 0 {
		o = d
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	R = *(*float64)(unsafe.Add(a, uint32(l1)))
	t = base.I32_trunc_sat_f64_u(R)
	u = *(*int32)(unsafe.Add(a, uint32(s+t)))
	if u != -1 {
		A = u
		goto h
	}
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c))) = U
	l = float64(0)
	I = 0
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	S = *(*float64)(unsafe.Add(a, uint32(c)))
	h = v + base.I32_trunc_sat_f64_u(S)
	J = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	j = *(*int32)(unsafe.Add(a, uint32(v+(J-i)+-4)))
	if j < I {
		b = l
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if -1 < w {
		r = w
		goto d
	}
	V = *(*int64)(unsafe.Add(a, uint32(c)+8))
	f = base.I32_wrap_i64(V)
	if 83 <= f {
		goto i
	}
	g = 1
c:
	p = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if -1 < p {
		goto j
	}
	if j < i {
		b = l
		goto a
	}
	n = base.F64_floor(base.F64_div(base.F64_convert_i32_s(j-i), base.F64_convert_i32_u(g)))
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto e
	}
	q = base.I32_trunc_sat_f64_s(n)
k:
	if q < 0 {
		b = l
		goto a
	}
	r = q
d:
	b = base.F64_convert_i32_u(r)
a:
	if base.F64_gt(b, float64(-2.147483649e+09)) == 0 {
		goto f
	}
	if base.F64_lt(b, float64(2.147483648e+09)) == 0 {
		goto f
	}
	z = base.I32_trunc_sat_f64_s(b)
l:
	A = z
h:
	if base.F64_ge(d, base.F64_convert_i32_s(A)) != 0 {
		o = d
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if N != 67 {
		o = d
		goto b
	}
	e = base.F64_add(base.F64_add(k, k), base.F64_convert_i32_u(t))
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto g
	}
	D = base.I32_trunc_sat_f64_s(e)
m:
	E = s + D
	O = int32(*(*uint16)(unsafe.Add(a, uint32(E)+6)))
	if uint32((O+8192)&65535) < 64512 {
		goto n
	}
	F = base.F64_add(k, float64(2))
o:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(E)+4)))
	if P&64512 != 55296 {
		goto p
	}
	G = F
q:
	o = G
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = c + 16
	return
i:
	if !(85 <= uint32(f)) {
		g = 2
		goto c
	}
	if !(87 <= uint32(f)) {
		g = 4
		goto c
	}
	if f == 90 {
		goto r
	}
	x = 8
s:
	if f == 89 {
		goto t
	}
	y = x
u:
	g = y
	goto c
r:
	x = 4
	goto s
t:
	y = 2
	goto u
e:
	K = Fn2527(m, n)
	a = m.M
	q = K
	goto k
j:
	if p*g+i <= j {
		r = p
		goto d
	}
	b = l
	goto a
f:
	L = Fn2527(m, b)
	a = m.M
	z = L
	goto l
g:
	if base.F64_lt(e, float64(0)) != 0 {
		goto v
	}
	B = 2147483647
w:
	if base.F64_ne(e, e) != 0 {
		goto x
	}
	C = B
y:
	D = C
	goto m
v:
	B = -2147483648
	goto w
x:
	C = 0
	goto y
n:
	F = d
	goto o
p:
	G = d
	goto q
}
func Fn1136(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, b, s, F, G, H, I, j, c, d, t, u, J, v, w, k int32
	var f, K, L, N, O, e, x, y, l, n, g, h, i, P, z, Q int32
	var A, R, S, o, p, B, q, r, C, T, D int32
	var U, V, W float64
	var X, Y, Z, aa, ab, ac, ad, ae, af int64
	E = m.G0
	b = E - 48
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch s {
	case 0:
		goto f
	case 1, 2, 3, 4, 5, 6:
		goto b
	case 7:
		goto g
	default:
	}
	if s == 67 {
		goto c
	}
b:
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if X&4294967167 != 67 {
		goto h
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Z
i:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l1))) = ad
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if I != 195 {
		goto c
	}
	V = *(*float64)(unsafe.Add(a, uint32(l1)))
	j = base.I32_trunc_sat_f64_u(V)
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	d = *(*int32)(unsafe.Add(a, uint32(c+j)))
	t = d << 1
	u = t + 6
	if uint32(u) < 8193 {
		goto j
	}
	J = Fn2540(m, u, 67)
	a = m.M
	e = J
d:
	*(*int32)(unsafe.Add(a, uint32(c+e))) = d
	if d == 0 {
		goto e
	}
	x = d & 3
	if uint32(d) < 4 {
		p = 0
		goto k
	}
	y = 0
	l = e
	n = j
l:
	g = c + l
	h = 4
	i = c + n
	P = int32(*(*uint8)(unsafe.Add(a, uint32(i+h))))
	*(*uint16)(unsafe.Add(a, uint32(g+h))) = uint16(P)
	z = 6
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i+5))))
	*(*uint16)(unsafe.Add(a, uint32(g+z))) = uint16(Q)
	A = 8
	R = int32(*(*uint8)(unsafe.Add(a, uint32(i+z))))
	*(*uint16)(unsafe.Add(a, uint32(g+A))) = uint16(R)
	S = int32(*(*uint8)(unsafe.Add(a, uint32(i+7))))
	*(*uint16)(unsafe.Add(a, uint32(g+10))) = uint16(S)
	o = y + h
	if d&-4 != o {
		y = o
		l = l + A
		n = n + h
		goto l
	}
	if x == 0 {
		goto e
	}
	p = o
k:
	B = 4
	q = p + j + c + B
	r = e + p<<1 + c + B
	C = x
m:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(T)
	D = C + -1
	if D != 0 {
		q = q + 1
		r = r + 2
		C = D
		goto m
	}
e:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_u(e)
c:
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	Fn1492(m, b+32, b, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 56
	W = *(*float64)(unsafe.Add(a, uint32(b)+32))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(W))
	m.G0 = b + 48
	return
g:
	U = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(U) != 0 {
		goto b
	}
	Fn2538(m, 42, 40608)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn2538(m, 42, 40608)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	Fn1016(m, b+32, b+16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto i
j:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t+13)>>3))+uint32(_consts[64]))))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[7]))))
	k = v * 12
	f = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[8])))
	K = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[9])))
	if !(uint32(K) <= uint32(f)) {
		*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[8]))) = f + w
		L = *(*int32)(unsafe.Add(a, _consts[10]))
		N = 67
		*(*uint8)(unsafe.Add(a, uint32(L+int32(uint32(f)>>4)))) = uint8(N)
		e = f
		goto d
	}
	O = Fn2540(m, w, 67)
	a = m.M
	e = O
	goto d
}
func Fn1142(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var E, b, s, F, G, H, I, j, c, d, t, u, J, v, w, k int32
	var f, K, L, N, O, e, x, y, l, n, g, h, i, P, z, Q int32
	var A, R, S, o, p, B, q, r, C, T, D, U int32
	var V, W float64
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int64
	E = m.G0
	b = E - 64
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch s {
	case 0:
		goto f
	case 1, 2, 3, 4, 5, 6:
		goto b
	case 7:
		goto g
	default:
	}
	if s == 67 {
		goto c
	}
b:
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if X&4294967167 != 67 {
		goto h
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z
i:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l1))) = ad
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if I != 195 {
		goto c
	}
	W = *(*float64)(unsafe.Add(a, uint32(l1)))
	j = base.I32_trunc_sat_f64_u(W)
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	d = *(*int32)(unsafe.Add(a, uint32(c+j)))
	t = d << 1
	u = t + 6
	if uint32(u) < 8193 {
		goto j
	}
	J = Fn2540(m, u, 67)
	a = m.M
	e = J
d:
	*(*int32)(unsafe.Add(a, uint32(c+e))) = d
	if d == 0 {
		goto e
	}
	x = d & 3
	if uint32(d) < 4 {
		p = 0
		goto k
	}
	y = 0
	l = e
	n = j
l:
	g = c + l
	h = 4
	i = c + n
	P = int32(*(*uint8)(unsafe.Add(a, uint32(i+h))))
	*(*uint16)(unsafe.Add(a, uint32(g+h))) = uint16(P)
	z = 6
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i+5))))
	*(*uint16)(unsafe.Add(a, uint32(g+z))) = uint16(Q)
	A = 8
	R = int32(*(*uint8)(unsafe.Add(a, uint32(i+z))))
	*(*uint16)(unsafe.Add(a, uint32(g+A))) = uint16(R)
	S = int32(*(*uint8)(unsafe.Add(a, uint32(i+7))))
	*(*uint16)(unsafe.Add(a, uint32(g+10))) = uint16(S)
	o = y + h
	if d&-4 != o {
		y = o
		l = l + A
		n = n + h
		goto l
	}
	if x == 0 {
		goto e
	}
	p = o
k:
	B = 4
	q = p + j + c + B
	r = e + p<<1 + c + B
	C = x
m:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(T)
	D = C + -1
	if D != 0 {
		q = q + 1
		r = r + 2
		C = D
		goto m
	}
e:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_u(e)
c:
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah
	Fn1494(m, l0, b+16, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.G0 = b + 64
	return
g:
	V = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(V) != 0 {
		goto b
	}
	Fn2538(m, 42, 37376)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn2538(m, 42, 37376)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	Fn1016(m, b+48, b+32)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto i
j:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t+13)>>3))+uint32(_consts[64]))))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[7]))))
	k = v * 12
	f = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[8])))
	K = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[9])))
	if !(uint32(K) <= uint32(f)) {
		*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[8]))) = f + w
		L = *(*int32)(unsafe.Add(a, _consts[10]))
		N = 67
		*(*uint8)(unsafe.Add(a, uint32(L+int32(uint32(f)>>4)))) = uint8(N)
		e = f
		goto d
	}
	O = Fn2540(m, w, 67)
	a = m.M
	e = O
	goto d
}
func Fn1146(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, b, s, F, G, H, I, j, c, d, t, u, J, v, w, k int32
	var f, K, L, N, O, e, x, y, l, n, g, h, i, P, z, Q int32
	var A, R, S, o, p, B, q, r, C, T, D int32
	var U, V float64
	var W, X, Y, Z, aa, ab, ac, ad, ae int64
	E = m.G0
	b = E - 48
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch s {
	case 0:
		goto f
	case 1, 2, 3, 4, 5, 6:
		goto b
	case 7:
		goto g
	default:
	}
	if s == 67 {
		goto c
	}
b:
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if W&4294967167 != 67 {
		goto h
	}
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
i:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l1))) = ac
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if I != 195 {
		goto c
	}
	V = *(*float64)(unsafe.Add(a, uint32(l1)))
	j = base.I32_trunc_sat_f64_u(V)
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	d = *(*int32)(unsafe.Add(a, uint32(c+j)))
	t = d << 1
	u = t + 6
	if uint32(u) < 8193 {
		goto j
	}
	J = Fn2540(m, u, 67)
	a = m.M
	e = J
d:
	*(*int32)(unsafe.Add(a, uint32(c+e))) = d
	if d == 0 {
		goto e
	}
	x = d & 3
	if uint32(d) < 4 {
		p = 0
		goto k
	}
	y = 0
	l = e
	n = j
l:
	g = c + l
	h = 4
	i = c + n
	P = int32(*(*uint8)(unsafe.Add(a, uint32(i+h))))
	*(*uint16)(unsafe.Add(a, uint32(g+h))) = uint16(P)
	z = 6
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i+5))))
	*(*uint16)(unsafe.Add(a, uint32(g+z))) = uint16(Q)
	A = 8
	R = int32(*(*uint8)(unsafe.Add(a, uint32(i+z))))
	*(*uint16)(unsafe.Add(a, uint32(g+A))) = uint16(R)
	S = int32(*(*uint8)(unsafe.Add(a, uint32(i+7))))
	*(*uint16)(unsafe.Add(a, uint32(g+10))) = uint16(S)
	o = y + h
	if d&-4 != o {
		y = o
		l = l + A
		n = n + h
		goto l
	}
	if x == 0 {
		goto e
	}
	p = o
k:
	B = 4
	q = p + j + c + B
	r = e + p<<1 + c + B
	C = x
m:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(T)
	D = C + -1
	if D != 0 {
		q = q + 1
		r = r + 2
		C = D
		goto m
	}
e:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_u(e)
c:
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	Fn1129(m, l0, b, 0)
	a = m.M
	m.G0 = b + 48
	return
g:
	U = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(U) != 0 {
		goto b
	}
	Fn2538(m, 42, 34040)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn2538(m, 42, 34040)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aa
	Fn1016(m, b+32, b+16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto i
j:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t+13)>>3))+uint32(_consts[64]))))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[7]))))
	k = v * 12
	f = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[8])))
	K = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[9])))
	if !(uint32(K) <= uint32(f)) {
		*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[8]))) = f + w
		L = *(*int32)(unsafe.Add(a, _consts[10]))
		N = 67
		*(*uint8)(unsafe.Add(a, uint32(L+int32(uint32(f)>>4)))) = uint8(N)
		e = f
		goto d
	}
	O = Fn2540(m, w, 67)
	a = m.M
	e = O
	goto d
}
func Fn1147(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, b, s, F, G, H, I, j, c, d, t, u, J, v, w, k int32
	var f, K, L, N, O, e, x, y, l, n, g, h, i, P, z, Q int32
	var A, R, S, o, p, B, q, r, C, T, D int32
	var U, V float64
	var W, X, Y, Z, aa, ab, ac, ad, ae int64
	E = m.G0
	b = E - 48
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch s {
	case 0:
		goto f
	case 1, 2, 3, 4, 5, 6:
		goto b
	case 7:
		goto g
	default:
	}
	if s == 67 {
		goto c
	}
b:
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if W&4294967167 != 67 {
		goto h
	}
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
i:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l1))) = ac
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if I != 195 {
		goto c
	}
	V = *(*float64)(unsafe.Add(a, uint32(l1)))
	j = base.I32_trunc_sat_f64_u(V)
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	d = *(*int32)(unsafe.Add(a, uint32(c+j)))
	t = d << 1
	u = t + 6
	if uint32(u) < 8193 {
		goto j
	}
	J = Fn2540(m, u, 67)
	a = m.M
	e = J
d:
	*(*int32)(unsafe.Add(a, uint32(c+e))) = d
	if d == 0 {
		goto e
	}
	x = d & 3
	if uint32(d) < 4 {
		p = 0
		goto k
	}
	y = 0
	l = e
	n = j
l:
	g = c + l
	h = 4
	i = c + n
	P = int32(*(*uint8)(unsafe.Add(a, uint32(i+h))))
	*(*uint16)(unsafe.Add(a, uint32(g+h))) = uint16(P)
	z = 6
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i+5))))
	*(*uint16)(unsafe.Add(a, uint32(g+z))) = uint16(Q)
	A = 8
	R = int32(*(*uint8)(unsafe.Add(a, uint32(i+z))))
	*(*uint16)(unsafe.Add(a, uint32(g+A))) = uint16(R)
	S = int32(*(*uint8)(unsafe.Add(a, uint32(i+7))))
	*(*uint16)(unsafe.Add(a, uint32(g+10))) = uint16(S)
	o = y + h
	if d&-4 != o {
		y = o
		l = l + A
		n = n + h
		goto l
	}
	if x == 0 {
		goto e
	}
	p = o
k:
	B = 4
	q = p + j + c + B
	r = e + p<<1 + c + B
	C = x
m:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(T)
	D = C + -1
	if D != 0 {
		q = q + 1
		r = r + 2
		C = D
		goto m
	}
e:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_u(e)
c:
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	Fn1129(m, l0, b, 1)
	a = m.M
	m.G0 = b + 48
	return
g:
	U = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(U) != 0 {
		goto b
	}
	Fn2538(m, 42, 38840)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn2538(m, 42, 38840)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aa
	Fn1016(m, b+32, b+16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto i
j:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t+13)>>3))+uint32(_consts[64]))))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[7]))))
	k = v * 12
	f = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[8])))
	K = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[9])))
	if !(uint32(K) <= uint32(f)) {
		*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[8]))) = f + w
		L = *(*int32)(unsafe.Add(a, _consts[10]))
		N = 67
		*(*uint8)(unsafe.Add(a, uint32(L+int32(uint32(f)>>4)))) = uint8(N)
		e = f
		goto d
	}
	O = Fn2540(m, w, 67)
	a = m.M
	e = O
	goto d
}
func Fn1164(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, i, j int32
	var k, c float64
	var d, e, l, n int64
	f = m.G0
	b = f - 48
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g == 195 {
		h = *(*int32)(unsafe.Add(a, _consts[0]))
		k = *(*float64)(unsafe.Add(a, uint32(l1)))
		i = *(*int32)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(k))))
		if i == 6 {
			d = 195
			*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
			e = 4644055640749113344
			*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
			l = *(*int64)(unsafe.Add(a, uint32(l1)))
			*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
			n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
			*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
			*(*int64)(unsafe.Add(a, uint32(b))) = e
			*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
			j = Fn2631(m, b+16, b)
			a = m.M
			*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
			if j != 0 {
				c = float64(1)
			} else {
				c = float64(0)
			}
			*(*float64)(unsafe.Add(a, uint32(l0))) = c
		} else {
			*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
			*(*int64)(unsafe.Add(a, uint32(l0))) = 0
		}
	} else {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
		*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	}
	m.G0 = b + 48
	return
}
func Fn1186(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, e, f, c, i, j int32
	var d, k, l, n, o, g int64
	var p float64
	h = m.G0
	b = h - 48
	m.G0 = b
	d = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if d == 0 {
		goto b
	}
	p = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = base.I32_trunc_sat_f64_u(p)
	if d != 7 {
		goto d
	}
	if e == 0 {
		goto b
	}
d:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f < 6 {
		goto a
	}
	if f&-129 == 67 {
		goto a
	}
	c = base.I32_wrap_i64(d)
	if c&-129 == 67 {
		goto a
	}
	if c < 6 {
		goto a
	}
	if base.B2i32(c == 7)&base.B2i32(e == 0) != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	Fn1167(m, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
a:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	m.G0 = b + 48
	return
b:
	Fn2538(m, 42, 41304)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return
}
func Fn1193(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, f, i, e, g, j, k, h, l, r, s, t, u, v, n int32
	var o, w, p, x, y, q, c int32
	d = 0
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(b+l0)+8))
	i = b + l1
	e = int32(*(*uint16)(unsafe.Add(a, uint32(i)+8)))
	g = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if -1 < j {
		goto c
	}
	if j == -2 {
		k = l0
		goto b
	}
	if g != f {
		goto d
	}
	k = g
b:
	h = b + k
	l = int32(*(*uint16)(unsafe.Add(a, uint32(h)+6)))
	if l != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r <= e {
		c = d
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)+12))
	n = b + s
	o = 20
f:
	w = *(*int32)(unsafe.Add(a, uint32(n+o*e)))
	if w == l2 {
		goto g
	}
	p = 0
h:
	return p
a:
	return c
c:
	x = *(*int32)(unsafe.Add(a, _consts[65]))
	if j != x {
		c = d
		goto a
	}
	if f == 0 {
		goto i
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b+f)+4)))
	if y&16 == 0 {
		c = d
		goto a
	}
i:
	if g != 0 {
		goto j
	}
	q = -1
k:
	c = q
	goto a
d:
	if f != 0 {
		c = d
		goto a
	}
	k = g
	goto b
e:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if uint32(t) <= uint32(e) {
		c = d
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[66]))
	v = *(*int32)(unsafe.Add(a, uint32(b+u+l*24)+8))
	n = b + v + 8
	o = 12
	goto f
g:
	p = e + 1
	goto h
j:
	q = e + 1
	goto k
}
func Fn1208(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var g, a, h, i int32
	var c, d, e, f, j, k, l, n int64
	g = m.G0
	a = g - 144
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	d = 6
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
	e = 4678161391931097088
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = e
	f = 7
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = f
	j = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = j
	k = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	Fn1027(m, a+128, a+64, a+48, a+32, a+16)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = l
	n = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a))) = n
	Fn2536(m, a)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn1210(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var al, am, b, C, D, E, i, an, ao, j, k, F, l, c, d, ap int32
	var aq, n, G, H, I, o, ar, as, p, q, J, r, e, f, at, K int32
	var L, N, O, s, g, P, t, Q, R, u, v, S, w, T, U, V int32
	var W, au, X, Y, Z, aa, x, h, ab, y, ac, ad, z, A, ae, B int32
	var af, ag, ah, ai int32
	var av, aw, ax, ay float64
	var aj, ak int64
	al = 0
	am = m.G0
	b = am - 16
	m.G0 = b
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	D = C + l1*24
	av = *(*float64)(unsafe.Add(a, _consts[67]))
	E = base.I32_trunc_sat_f64_u(av)
	i = D + E
	an = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if an != 6 {
		j = al
		k = 65535
	} else {
		ao = *(*int32)(unsafe.Add(a, uint32(i)+4))
		j = 1
		k = ao
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if F == -1 {
		B = j
		af = k
		ag = E
	} else {
		l = F
		c = j
		d = k
		for {
			ap = 0
			aq = m.G0
			n = aq - 16
			m.G0 = n
			G = *(*int32)(unsafe.Add(a, _consts[0]))
			H = G + l*24
			aw = *(*float64)(unsafe.Add(a, _consts[67]))
			I = base.I32_trunc_sat_f64_u(aw)
			o = H + I
			ar = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
			if ar != 6 {
				p = ap
				q = 65535
			} else {
				as = *(*int32)(unsafe.Add(a, uint32(o)+4))
				p = 1
				q = as
			}
			J = *(*int32)(unsafe.Add(a, uint32(o)+12))
			if J == -1 {
				w = p
				T = q
				U = I
			} else {
				r = J
				e = p
				f = q
				for {
					Fn1210(m, n, r)
					a = m.M
					at = 0
					ax = *(*float64)(unsafe.Add(a, _consts[67]))
					K = base.I32_trunc_sat_f64_u(ax)
					L = G + r*24 + K
					N = *(*int32)(unsafe.Add(a, uint32(L)+20))
					O = int32(uint32(N) >> 16)
					if O == at {
						u = e
						v = f
					} else {
						s = N & 65535
						if s < f {
							g = s
						} else {
							g = f
						}
						P = g + e
						t = s + O
						if t < P {
							Q = P
						} else {
							Q = t
						}
						if e != 0 {
							R = Q
						} else {
							R = t
						}
						u = R - g
						v = g
					}
					S = *(*int32)(unsafe.Add(a, uint32(L)+16))
					if S != -1 {
						r = S
						e = u
						f = v
						continue
					}
					break
					break
				}
				w = u
				T = v
				U = K
			}
			aj = 0
			*(*int64)(unsafe.Add(a, uint32(b))) = aj
			*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
			if w != 0 {
				V = T
			} else {
				V = 0
			}
			W = 16
			*(*int32)(unsafe.Add(a, uint32(H+U)+20)) = V | w<<(uint(W)%32)
			m.G0 = n + W
			au = 0
			ay = *(*float64)(unsafe.Add(a, _consts[67]))
			X = base.I32_trunc_sat_f64_u(ay)
			Y = C + l*24 + X
			Z = *(*int32)(unsafe.Add(a, uint32(Y)+20))
			aa = int32(uint32(Z) >> 16)
			if aa == au {
				z = c
				A = d
			} else {
				x = Z & 65535
				if x < d {
					h = x
				} else {
					h = d
				}
				ab = h + c
				y = x + aa
				if y < ab {
					ac = ab
				} else {
					ac = y
				}
				if c != 0 {
					ad = ac
				} else {
					ad = y
				}
				z = ad - h
				A = h
			}
			ae = *(*int32)(unsafe.Add(a, uint32(Y)+16))
			if ae != -1 {
				l = ae
				c = z
				d = A
				continue
			}
			break
			break
		}
		B = z
		af = A
		ag = X
	}
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = ak
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
	if B != 0 {
		ah = af
	} else {
		ah = 0
	}
	ai = 16
	*(*int32)(unsafe.Add(a, uint32(D+ag)+20)) = ah | B<<(uint(ai)%32)
	m.G0 = b + ai
	return
}
func Fn1249(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, c, d, k, l, n int32
	var e, f, o float64
	var p, q, g, r, s, t, h int64
	i = m.G0
	b = i - 80
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	c = j + l1
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	e = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_extend_i32_u(d) & 255
	if 1 < uint32((d+-1)&255) {
		goto c
	}
	f = float64(0)
	if base.F64_gt(e, f)|base.F64_lt(e, f) != 1 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = b + 80
	return
a:
	l = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(l)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4607182418800017408
	o = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = o
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	r = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	Fn1250(m, b+48, b+16, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	goto b
c:
	if d&255 == 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	k = Fn2524(m, b+32)
	a = m.M
	if k != 0 {
		goto b
	}
	goto a
d:
	return
}
func Fn1271(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, d, g, h int32
	var e, c, i, j, k, l int64
	var n float64
	f = m.G0
	b = f - 80
	m.G0 = b
	e = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if e == 0 {
		goto a
	}
	if e != 7 {
		goto d
	}
	n = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(n) == 0 {
		goto a
	}
d:
	d = base.I32_wrap_i64(e)
	if uint32(d+-1) < 2 {
		goto b
	}
	if d == 195 {
		goto b
	}
	if d != 67 {
		goto e
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	i = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = i
	j = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	Fn1399(m, l0, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
f:
	m.G0 = b + 80
	return
a:
	Fn2538(m, 42, 5200)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	goto f
c:
	return
}
func Fn1284(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, c, e, f, g int32
	var h float64
	var i, j, k, l int64
	d = m.G0
	b = d - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c&-129 == 67 {
		goto a
	}
	if c < 6 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(c == 7)&base.B2i32(base.I32_trunc_sat_f64_u(h) == 0) != 0 {
		goto a
	}
	if c != 33 {
		goto c
	}
	i = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	Fn1042(m, l0, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
d:
	m.G0 = b + 32
	return
a:
	Fn2538(m, 42, 31784)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	Fn1180(m, l0, b+16, 3)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto d
	}
b:
	return
}
func Fn1285(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, b, e, j, k, l, n, f, o, p, q int32
	var c, g, r, s, t, u, v, w, x, d int64
	var y, z, A, h float64
	i = m.G0
	b = i - 64
	m.G0 = b
	c = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if c == 0 {
		goto b
	}
	if c != 7 {
		goto e
	}
	y = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(y) == 0 {
		goto b
	}
e:
	g = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	e = base.I32_wrap_i64(g)
	if e == 7 {
		goto c
	}
	if e != 33 {
		goto f
	}
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	Fn1165(m, b+32, b+16)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+40))
	z = *(*float64)(unsafe.Add(a, uint32(b)+32))
	d = u
	h = z
g:
	if base.I32_wrap_i64(d) == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l0))) = h
h:
	m.G0 = b + 64
	return
b:
	Fn2538(m, 42, 5720)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn1446(m, l0, base.I32_wrap_i64(c))
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto h
c:
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	A = *(*float64)(unsafe.Add(a, uint32(b)+48))
	f = n + base.I32_trunc_sat_f64_u(A)
	x = int64(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	o = *(*int32)(unsafe.Add(a, uint32(f)+8))
	d = x
	h = base.F64_convert_i32_s(o)
	goto g
f:
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	Fn1163(m, b+48, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if l != 7 {
		goto d
	}
	goto c
a:
	return
}
func Fn1287(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, c, g, h, i, j, k, d, l, n int32
	var e, o, p, q, r, s, t, u int64
	var v, w float64
	f = m.G0
	b = f - 64
	m.G0 = b
	e = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	c = base.I32_wrap_i64(e)
	if c == 7 {
		goto c
	}
	if c != 33 {
		goto d
	}
	p = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	Fn1288(m, b+48, b+16)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+48))
	if base.F64_ne(v, float64(0)) != 0 {
		goto b
	}
	Fn2538(m, 42, 56936)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	m.G0 = b + 64
	return
c:
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	w = *(*float64)(unsafe.Add(a, uint32(b)+32))
	d = k + base.I32_trunc_sat_f64_u(w)
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	n = l | 1
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(n)
	goto b
d:
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	Fn1163(m, b+32, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if j != 7 {
		goto b
	}
	goto c
a:
	return
}
func Fn1289(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, f, g, h, i, j, k, e int64
	var l, b, n int32
	c = 0
	l = m.G0
	b = l - 96
	m.G0 = b
	d = 2
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	f = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	g = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn1290(m, b+64, b+48, b+32, b+16, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		return
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 96
	return
}
func Fn1291(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g int32
	var c, d, h, i, j, k, l, n, e int64
	f = m.G0
	b = f - 96
	m.G0 = b
	c = 2
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	d = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	h = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	Fn1290(m, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 96
	return
}
func Fn1297(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, d, g, h int32
	var e, c, i, j, k, l int64
	var n float64
	f = m.G0
	b = f - 80
	m.G0 = b
	e = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if e == 0 {
		goto a
	}
	if e != 7 {
		goto d
	}
	n = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(n) == 0 {
		goto a
	}
d:
	d = base.I32_wrap_i64(e)
	if uint32(d+-1) < 2 {
		goto b
	}
	if d == 195 {
		goto b
	}
	if d != 67 {
		goto e
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	i = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = i
	j = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	Fn1399(m, l0, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
f:
	m.G0 = b + 80
	return
a:
	Fn2538(m, 42, 5200)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	goto f
c:
	return
}
func Fn1300(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, c, g, h, i, j, d, k int32
	var l, n, o, p, q, r, e, s int64
	var t float64
	f = m.G0
	b = f - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c == 7 {
		goto a
	}
	if c != 33 {
		goto d
	}
	l = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	Fn1165(m, l0, b+16)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
c:
	m.G0 = b + 48
	return
a:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	t = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = j + base.I32_trunc_sat_f64_u(t)
	s = int64(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(k)
	goto c
d:
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn1163(m, b+32, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l1))) = r
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i == 7 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	goto c
b:
	return
}
func Fn1335(m *base.Module, l0 float64, l1 int64, l2 int64) float64 {
	var d, c, e, a, b, f, g, h, i float64
	var j int64
	if l2&2147483648 != 0 {
		j = l1 + 4602678819172646912
		c = base.F64_reinterpret_i64(j)
		e = base.F64_mul(c, l0)
		a = base.F64_add(e, c)
		if base.F64_lt(base.F64_abs(a), float64(1)) == 0 {
			i = a
		} else {
			if base.F64_lt(a, float64(0)) != 0 {
				b = float64(-1)
			} else {
				b = float64(1)
			}
			f = base.F64_add(a, b)
			g = base.F64_sub(base.F64_add(f, base.F64_add(base.F64_add(e, base.F64_sub(c, a)), base.F64_add(a, base.F64_sub(b, f)))), b)
			if base.F64_eq(g, float64(0)) != 0 {
				h = base.F64_reinterpret_i64(j & int64(-9223372036854775807-1))
			} else {
				h = g
			}
			i = h
		}
		return base.F64_mul(i, float64(2.2250738585072014e-308))
	}
	d = base.F64_reinterpret_i64(l1 + -4544132024016830464)
	return base.F64_mul(base.F64_add(base.F64_mul(d, l0), d), float64(5.486124068793689e+303))
}
func Fn1338(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, c, d, k, l int32
	var e, f, n float64
	var o, p, g, q, r, s, h int64
	i = m.G0
	b = i - 80
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	c = j + l1
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	e = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_extend_i32_u(d) & 255
	if 1 < uint32((d+-1)&255) {
		goto c
	}
	f = float64(0)
	if base.F64_gt(e, f)|base.F64_lt(e, f) != 1 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = b + 80
	return
a:
	l = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(l)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4607182418800017408
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	n = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	q = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	Fn1073(m, b+64, b+16, b)
	a = m.M
	goto b
c:
	if d&255 == 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	k = Fn2524(m, b+32)
	a = m.M
	if k != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn1384(m *base.Module) int32 {
	b := m.M
	var g, a, h, i, j, k, l int32
	var c, d, e, f, n, o, p, q, r int64
	g = m.G0
	a = g - 144
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	h = *(*int32)(unsafe.Add(b, _consts[68]))
	if h != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[68])) = 1
	d = 4678164690465980416
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = d
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	Fn1163(m, a+128, a+48)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = 4644477853214179328
	j = Fn1385(m)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+80)) = base.F64_convert_i32_u(j)
	f = 7
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = f
	n = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = n
	o = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a))) = r
	Fn1550(m, a+64, a+32, a+16, a, 0)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	m.G0 = a + 144
	return 57712
a:
	return 0
}
func Fn1387(m *base.Module) int32 {
	b := m.M
	var g, a, h, i, j, k, l int32
	var c, d, e, f, n, o, p, q, r int64
	g = m.G0
	a = g - 144
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	h = *(*int32)(unsafe.Add(b, _consts[69]))
	if h != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[69])) = 1
	d = 4678166889489235968
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = d
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	Fn1163(m, a+128, a+48)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = 4644477853214179328
	j = Fn1388(m)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+80)) = base.F64_convert_i32_u(j)
	f = 7
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = f
	n = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = n
	o = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a))) = r
	Fn1550(m, a+64, a+32, a+16, a, 0)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	m.G0 = a + 144
	return 57728
a:
	return 0
}
func Fn1396(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var h, a, i, c, d, j int32
	var e, f, k, l, n, o, p, q, g int64
	var r float64
	h = m.G0
	a = h - 112
	m.G0 = a
	e = 4644477853214179328
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = e
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = f
	k = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = k
	l = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = f
	Fn1173(m, a+96, a+48, a+32, 132808088)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(a)+104))
	if c&-129 == 67 {
		goto a
	}
	if c < 6 {
		goto a
	}
	r = *(*float64)(unsafe.Add(b, uint32(a)+96))
	d = 0
	if base.B2i32(c != 7)|base.B2i32(base.I32_trunc_sat_f64_u(r) != d) == d {
		goto a
	}
	n = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = n
	o = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a))) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = q
	Fn1182(m, a+64, a+16, a)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	g = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(b, uint32(l0))) = g
	m.G0 = a + 112
	return
b:
	return
}
func Fn1397(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, d int32
	var e, f, n, o int64
	var g, c, h, i, j float64
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	e = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	f = e & 4294967295
	if f == 1 {
		goto b
	}
	g = float64(0)
c:
	*(*float64)(unsafe.Add(a, uint32(l0))) = g
	if f != 1 {
		goto d
	}
	if e == 1 {
		d = l1
		goto e
	}
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	Fn1035(m, b+16, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto f
	}
	d = b + 16
e:
	c = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_gt(c, float64(0)) == 0 {
		goto a
	}
	if base.F64_le(c, float64(2.147483647e+09)) == 0 {
		goto a
	}
	if base.F64_eq(c, base.F64_trunc(c)) != 0 {
		j = float64(1)
		goto g
	}
a:
	h = float64(0)
	if base.F64_eq(base.F64_sub(c, base.F64_trunc(c)), h) != 0 {
		goto h
	}
	i = h
i:
	j = i
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = j
d:
	m.G0 = b + 32
	return
b:
	g = float64(1)
	goto c
f:
	return
h:
	i = float64(1)
	goto i
}
func Fn1401(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var K, L, b, N, l, n, j, e, O, P, Q, R, c, S, f, o int32
	var p, T, q, U, r, s, V, g, W, t, X, u, v, Y, Z, aa int32
	var w, x, k, h, ab, ac, ad, ae, d, af, y, i, z, ag, A, B int32
	var ah, C, D, E, ai, F int32
	var G, H, aj, ak, I, al, J, am int64
	var an float64
	K = 0
	L = m.G0
	b = L - 48
	m.G0 = b
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	l = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[7]))))
	j = l * 12
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[8])))
	O = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[9])))
	if uint32(O) <= uint32(e) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[8]))) = e + n
	P = *(*int32)(unsafe.Add(a, _consts[10]))
	Q = 37
	*(*uint8)(unsafe.Add(a, uint32(P+int32(uint32(e)>>4)))) = uint8(Q)
	c = e
c:
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(S+c))) = K
	f = c + 32
	o = 0
d:
	p = 0
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	q = T + f
	*(*uint8)(unsafe.Add(a, uint32(q+-16))) = uint8(p)
	G = 0
	*(*int64)(unsafe.Add(a, uint32(q+-24))) = G
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	r = U + f
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(r+-8))) = G
	s = o + 2
	if 2 != s {
		f = f + 32
		o = s
		goto d
	}
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(V+c)+4)) = 2
	g = N + c
	an = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = an
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(H)
	if uint32(base.I32_wrap_i64(H)) < 3 {
		goto a
	}
	W = 0
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	if t == W {
		goto a
	}
	if uint32(c) < uint32(t) {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, _consts[4]))
	u = int32(uint32(c) >> 5)
	v = X + u&134217472 + u&224
	aj = *(*int64)(unsafe.Add(a, uint32(v)))
	ak = *(*int64)(unsafe.Add(a, uint32(v)+16))
	if aj&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ak^-1) == 0 {
		goto a
	}
e:
	Y = *(*int32)(unsafe.Add(a, _consts[3]))
	Z = 1
	*(*uint8)(unsafe.Add(a, uint32(Y+int32(uint32(c)>>9)))) = uint8(Z)
a:
	aa = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(aa)
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	w = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[7]))))
	k = w * 12
	h = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[8])))
	ab = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[9])))
	if uint32(ab) <= uint32(h) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[8]))) = h + x
	ac = *(*int32)(unsafe.Add(a, _consts[10]))
	ad = 72
	*(*uint8)(unsafe.Add(a, uint32(ac+int32(uint32(h)>>4)))) = uint8(ad)
	d = h
g:
	af = 0
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	i = y + d
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 4
	z = d + 16
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	base.MemoryFill(m, y+z, int32(0), int32(32))
	ag = 0
	A = *(*int32)(unsafe.Add(a, _consts[72]))
	B = Fn2518(m, ag, 6)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	C = B + ah
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(C))) = A + 2
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(B)
	I = 6
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	al = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	D = 0
	Fn2615(m, d, D, b+16)
	a = m.M
	E = Fn2518(m, D, 6)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	F = E + ai
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(F))) = A + 3
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(E)
	J = 6
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	am = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = am
	Fn2615(m, d, 1, b)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(d)
	m.G0 = b + 48
	return
b:
	R = Fn2540(m, n, 37)
	a = m.M
	c = R
	goto c
f:
	ae = Fn2540(m, x, 72)
	a = m.M
	d = ae
	goto g
}
func Fn1404(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n int64
	d = m.G0
	b = d - 80
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e == 11 {
		goto a
	}
	Fn2538(m, 42, 33832)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	Fn1021(m, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		l = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
		n = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = n
		m.G0 = b + 80
		return
	}
b:
	return
}
func Fn1415(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, d, g, h int32
	var i, j, e float64
	var c, k, l int64
	f = m.G0
	b = f - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d == 2 {
		goto b
	}
	if d != 34 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	i = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = *(*int64)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(i))))
	if 18444492273895866367 < uint64(c) {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = c
a:
	k = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = l
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	j = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(j) != 0 {
		goto e
	}
	e = float64(2616)
f:
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 16
	return
c:
	Fn2538(m, 42, 32712)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if c&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto a
e:
	e = float64(2608)
	goto f
g:
	return
}
func Fn1416(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, d, g, h int32
	var i, j, e float64
	var c, k, l int64
	f = m.G0
	b = f - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d == 2 {
		goto b
	}
	if d != 34 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	i = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = *(*int64)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(i))))
	if 18444492273895866367 < uint64(c) {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = c
a:
	k = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = l
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	j = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(j) != 0 {
		goto e
	}
	e = float64(0)
f:
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 16
	return
c:
	Fn2538(m, 42, 40176)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if c&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto a
e:
	e = float64(1)
	goto f
g:
	return
}
func Fn1421(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, d, f, g int32
	var c, h, i, j, k, l, n int64
	e = m.G0
	b = e - 80
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d == 6 {
		goto a
	}
	if d == 33 {
		goto a
	}
	Fn2538(m, 42, 40896)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	l = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn2483(m, l0, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		m.G0 = b + 80
		return
	}
b:
	return
}
func Fn1423(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, f, g, h int32
	var c, i, j, k, l, n, o, p, d int64
	e = m.G0
	b = e - 96
	m.G0 = b
	f = Fn1355(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = 7
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(f)
	i = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	l = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn1547(m, b+64, b+48, b+32, b+16, b)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		d = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(l0))) = d
		m.G0 = b + 96
		return
	}
a:
	return
}
func Fn1425(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, j int32
	var c, d, e, k, l, n, o, p, f int64
	g = m.G0
	b = g - 112
	m.G0 = b
	h = Fn1355(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = 7
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	d = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(h)
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	o = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn1547(m, b+64, b+48, b+32, b+16, b)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		f = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
		*(*int64)(unsafe.Add(a, uint32(l0))) = f
		m.G0 = b + 112
		return
	}
a:
	return
}
func Fn1430(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, d, e, n, o, f, p, q, r int32
	var g, s, h, c float64
	var t, u, i, v, w, x, y, z int64
	j = m.G0
	b = j - 80
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != 12 {
		goto c
	}
	g = float64(0)
	l = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	s = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(s))+8))
	if e == l {
		c = g
		goto b
	}
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	n = Fn1410(m, b+48)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	i = 1
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_s(n)
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	f = Fn1411(m, b+32, b+16, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if f == -1 {
		c = g
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d+e+f<<2)))
	if q != 0 {
		goto d
	}
	h = float64(0)
e:
	c = h
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 80
	return
c:
	Fn2538(m, 42, 3984)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	h = float64(1)
	goto e
}
func Fn1440(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, d int32
	var j, k, l, n, o int64
	var c, e, f float64
	g = m.G0
	b = g - 32
	m.G0 = b
	j = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if j == 1 {
		d = l1
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h != 1 {
		goto b
	}
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	d = b + 16
a:
	c = *(*float64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	e = float64(0)
	if base.F64_gt(c, e)|base.F64_lt(c, e) != 0 {
		goto c
	}
	f = c
d:
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 32
	return
b:
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	Fn1023(m, b+16, b)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		d = b + 16
		goto a
	}
	return
c:
	f = base.F64_copysign(float64(1), c)
	goto d
}
func Fn1450(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var j, a, f, g, c, k, l, n int32
	var o, e float64
	var h, p, d, q, r, s, t, i int64
	j = m.G0
	a = j - 144
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = 72
	o = *(*float64)(unsafe.Add(b, _consts[75]))
	f = base.I32_trunc_sat_f64_u(o)
	*(*float64)(unsafe.Add(b, uint32(a)+128)) = base.F64_convert_i32_u(f)
	e = base.F64_convert_i32_s(l1)
	if -1 < l1 {
		c = l1
		goto b
	}
	if base.F64_gt(e, float64(0)) != 0 {
		goto c
	}
	g = 0
d:
	c = g
b:
	if 2147483646 < uint32(c) {
		goto a
	}
	if base.F64_ne(e, base.F64_convert_i32_u(c)) != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, _consts[60]))
	*(*float64)(unsafe.Add(b, uint32(a)+112)) = base.F64_convert_i32_s(k)
	h = 1
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = h
	p = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a))) = p
	Fn2615(m, f, c, a)
	b = m.M
e:
	i = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(b, uint32(l0))) = i
	m.G0 = a + 144
	return
c:
	g = -1
	goto d
a:
	*(*float64)(unsafe.Add(b, uint32(a)+80)) = e
	l = *(*int32)(unsafe.Add(b, _consts[60]))
	*(*float64)(unsafe.Add(b, uint32(a)+64)) = base.F64_convert_i32_s(l)
	d = 1
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
	q = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = d
	s = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+64))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = t
	Fn1160(m, a+96, a+48, a+32, a+16)
	b = m.M
	n = m.ExcPending
	if n == 0 {
		goto e
	}
	return
}
func Fn1451(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, e int64
	var b, i, j, f, g, k, l, n int32
	var o, h, p float64
	c = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	b = base.I32_wrap_i64(c)
	if b != 9 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	o = *(*float64)(unsafe.Add(a, uint32(l1)))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(i+base.I32_trunc_sat_f64_u(o))+4)))
	if l2&j != 0 {
		goto d
	}
	h = float64(0)
e:
	*(*float64)(unsafe.Add(a, uint32(l0))) = h
	return
c:
	if b&-129 == 67 {
		goto a
	}
	if b < 6 {
		goto a
	}
	d = c & 4294967295
	p = *(*float64)(unsafe.Add(a, uint32(l1)))
	f = base.I32_trunc_sat_f64_u(p)
	g = 0
	if base.B2i32(d != 7)|base.B2i32(f != g) == g {
		goto a
	}
	k = Fn1371(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if d != 7 {
		goto a
	}
	if k != f {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	return
d:
	h = float64(1)
	goto e
a:
	Fn2538(m, 42, 37480)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn1458(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, e, f, g int32
	var h float64
	var i, j, k, l, n, o, p, c int64
	d = m.G0
	b = d - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != 6 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(h) != 57656 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if i&4294967167 != 67 {
		goto b
	}
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
c:
	o = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, _consts[76])) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, _consts[77])) = p
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 32
	return
a:
	Fn2538(m, 42, 44496)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	Fn1016(m, b+16, b)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto c
	}
d:
	return
}
func Fn1459(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, e, f, g int32
	var h float64
	var i, j, k, l, n, o, p, c int64
	d = m.G0
	b = d - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != 6 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(h) != 57656 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if i&4294967167 != 67 {
		goto b
	}
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
c:
	o = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, _consts[76])) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, _consts[77])) = p
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 32
	return
a:
	Fn2538(m, 42, 44496)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	Fn1016(m, b+16, b)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto c
	}
d:
	return
}
func Fn1460(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d float64
	var e, f, g int64
	var b, j, k, h, i, l, n, o int32
	c = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	b = base.I32_wrap_i64(e)
	if b != 9 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(j+base.I32_trunc_sat_f64_u(c))+4)))
	if int32(uint32(k&8)>>3) != 0 {
		goto d
	}
	d = float64(0)
e:
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	return
c:
	if b&-129 == 67 {
		goto a
	}
	if b < 6 {
		goto a
	}
	f = e & 4294967295
	h = base.I32_trunc_sat_f64_u(c)
	i = 0
	if base.B2i32(f != 7)|base.B2i32(h != i) == i {
		goto a
	}
	l = Fn1371(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if f != 7 {
		goto a
	}
	if l != h {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	return
d:
	d = float64(1)
	goto e
a:
	Fn2538(m, 42, 37480)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn1461(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d float64
	var e, f, g int64
	var b, j, k, h, i, l, n, o int32
	c = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	b = base.I32_wrap_i64(e)
	if b != 9 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(j+base.I32_trunc_sat_f64_u(c))+4)))
	if int32(uint32(k&64)>>6) != 0 {
		goto d
	}
	d = float64(0)
e:
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	return
c:
	if b&-129 == 67 {
		goto a
	}
	if b < 6 {
		goto a
	}
	f = e & 4294967295
	h = base.I32_trunc_sat_f64_u(c)
	i = 0
	if base.B2i32(f != 7)|base.B2i32(h != i) == i {
		goto a
	}
	l = Fn1371(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if f != 7 {
		goto a
	}
	if l != h {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	return
d:
	d = float64(1)
	goto e
a:
	Fn2538(m, 42, 37480)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn1462(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d float64
	var e, f, g int64
	var b, j, k, h, i, l, n, o int32
	c = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	b = base.I32_wrap_i64(e)
	if b != 9 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(j+base.I32_trunc_sat_f64_u(c))+4)))
	if int32(uint32(k&2)>>1) != 0 {
		goto d
	}
	d = float64(0)
e:
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	return
c:
	if b&-129 == 67 {
		goto a
	}
	if b < 6 {
		goto a
	}
	f = e & 4294967295
	h = base.I32_trunc_sat_f64_u(c)
	i = 0
	if base.B2i32(f != 7)|base.B2i32(h != i) == i {
		goto a
	}
	l = Fn1371(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if f != 7 {
		goto a
	}
	if l != h {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	return
d:
	d = float64(1)
	goto e
a:
	Fn2538(m, 42, 37480)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn1463(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d float64
	var e, f, g int64
	var b, j, k, h, i, l, n, o int32
	c = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	b = base.I32_wrap_i64(e)
	if b != 9 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(j+base.I32_trunc_sat_f64_u(c))+4)))
	if int32(uint32(k&4)>>2) != 0 {
		goto d
	}
	d = float64(0)
e:
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	return
c:
	if b&-129 == 67 {
		goto a
	}
	if b < 6 {
		goto a
	}
	f = e & 4294967295
	h = base.I32_trunc_sat_f64_u(c)
	i = 0
	if base.B2i32(f != 7)|base.B2i32(h != i) == i {
		goto a
	}
	l = Fn1371(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if f != 7 {
		goto a
	}
	if l != h {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	return
d:
	d = float64(1)
	goto e
a:
	Fn2538(m, 42, 37480)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn1464(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d float64
	var e, f, g int64
	var b, j, k, h, i, l, n, o int32
	c = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	b = base.I32_wrap_i64(e)
	if b != 9 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(j+base.I32_trunc_sat_f64_u(c))+4)))
	if int32(uint32(k&32)>>5) != 0 {
		goto d
	}
	d = float64(0)
e:
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	return
c:
	if b&-129 == 67 {
		goto a
	}
	if b < 6 {
		goto a
	}
	f = e & 4294967295
	h = base.I32_trunc_sat_f64_u(c)
	i = 0
	if base.B2i32(f != 7)|base.B2i32(h != i) == i {
		goto a
	}
	l = Fn1371(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if f != 7 {
		goto a
	}
	if l != h {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	return
d:
	d = float64(1)
	goto e
a:
	Fn2538(m, 42, 37480)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn1465(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d float64
	var e, f, g int64
	var b, j, k, h, i, l, n, o int32
	c = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	b = base.I32_wrap_i64(e)
	if b != 9 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(j+base.I32_trunc_sat_f64_u(c))+4)))
	if int32(uint32(k&16)>>4) != 0 {
		goto d
	}
	d = float64(0)
e:
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	return
c:
	if b&-129 == 67 {
		goto a
	}
	if b < 6 {
		goto a
	}
	f = e & 4294967295
	h = base.I32_trunc_sat_f64_u(c)
	i = 0
	if base.B2i32(f != 7)|base.B2i32(h != i) == i {
		goto a
	}
	l = Fn1371(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if f != 7 {
		goto a
	}
	if l != h {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	return
d:
	d = float64(1)
	goto e
a:
	Fn2538(m, 42, 37480)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn1466(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d float64
	var e, f, g int64
	var b, j, k, h, i, l, n, o int32
	c = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	b = base.I32_wrap_i64(e)
	if b != 9 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(j+base.I32_trunc_sat_f64_u(c))+4)))
	if int32(uint32(k&128)>>7) != 0 {
		goto d
	}
	d = float64(0)
e:
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	return
c:
	if b&-129 == 67 {
		goto a
	}
	if b < 6 {
		goto a
	}
	f = e & 4294967295
	h = base.I32_trunc_sat_f64_u(c)
	i = 0
	if base.B2i32(f != 7)|base.B2i32(h != i) == i {
		goto a
	}
	l = Fn1371(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if f != 7 {
		goto a
	}
	if l != h {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	return
d:
	d = float64(1)
	goto e
a:
	Fn2538(m, 42, 37480)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn1469(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, d, e, n, o, f, p, q, r int32
	var g, s, h, c float64
	var t, u, i, v, w, x, y, z int64
	j = m.G0
	b = j - 80
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != 11 {
		goto c
	}
	g = float64(0)
	l = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	s = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(s))+8))
	if e == l {
		c = g
		goto b
	}
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	n = Fn1410(m, b+48)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	i = 1
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_s(n)
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	f = Fn1411(m, b+32, b+16, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if f == -1 {
		c = g
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d+e+f<<2)))
	if q != 0 {
		goto d
	}
	h = float64(0)
e:
	c = h
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 80
	return
c:
	Fn2538(m, 42, 40736)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	h = float64(1)
	goto e
}
func Fn1474(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, c, d, i, j int32
	var k, l float64
	var e, f, n, o, p int64
	g = m.G0
	b = g - 48
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h != 31 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if c&-129 == 67 {
		goto a
	}
	if c < 5 {
		goto a
	}
	k = *(*float64)(unsafe.Add(a, uint32(l2)))
	d = 0
	if base.B2i32(c == 7)&base.B2i32(base.I32_trunc_sat_f64_u(k) == d) == d {
		goto c
	}
a:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
d:
	m.G0 = b + 48
	return
b:
	Fn2538(m, 42, 3824)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	l = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(l))
	f = 12
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	n = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn1429(m, l0, b+16, b)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto d
	}
e:
	return
}
func Fn1486(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, A, o, B, C, ag, b, e, ah, ai, aj, p, ak, D, q, h int32
	var al, am, E, an, ao, ap, aq, F, G, r, i, ar, as, at, H, au int32
	var c, f, av, aw, ax, s, ay, I, t, j, az, aA, J, aB, aC, aD int32
	var aE, g, aF, aG, k, K, L, N int32
	var aH, aI, O, u, aJ, aK, P, Q, v, R, w, S, T, l, U, V int64
	var W, aL, aM, aN, X, x, aO, aP, Y, Z, y, aa, z, ab, ac, n int64
	var ad, ae, af, aQ int64
	_, _, _, _, _, _ = ai, an, aq, aw, aB, aE
	if 8 < l1 {
		goto f
	}
	d = l1
g:
	A = 9
	if d < A {
		goto h
	}
	o = d * A
i:
	B = o + 16
	if uint32(B) < 8193 {
		goto j
	}
	C = 7
	ag = m.G0
	b = ag - 32
	m.G0 = b
	e = B
b:
	ah = *(*int32)(unsafe.Add(a, _consts[2]))
	if ah != 0 {
		goto k
	}
	Fn2542(m)
	a = m.M
	goto b
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(g)
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[0]))
	k = aG + g
	*(*uint16)(unsafe.Add(a, uint32(k)+2)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(aF)
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = 65536
	K = g + 16
	L = 2147483647
	if uint32(K) < uint32(L) {
		goto l
	}
	N = L
m:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = N
	return
j:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+23)>>3))+uint32(_consts[64]))))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[7]))))
	r = F * 12
	i = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[8])))
	ar = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[9])))
	if uint32(ar) <= uint32(i) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[8]))) = i + G
	as = *(*int32)(unsafe.Add(a, _consts[10]))
	at = 7
	*(*uint8)(unsafe.Add(a, uint32(as+int32(uint32(i)>>4)))) = uint8(at)
	g = i
	goto a
f:
	d = (l1 + 7) & 2147483640
	goto g
h:
	o = d<<3 + 8
	goto i
o:
	g = E
	goto a
p:
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = ao
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	aL = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = int64(uint64(aL) >> 20)
	ap = *(*int32)(unsafe.Add(a, _consts[79]))
	aq = Fn2512(m, ap, 33561962, b)
	a = m.M
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 32
	goto o
q:
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[8]))) = h + D
	am = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(am+int32(uint32(h)>>4)))) = uint8(C)
	E = h
	goto c
k:
	ai = 0
	aH = *(*int64)(unsafe.Add(a, _consts[80]))
	aI = *(*int64)(unsafe.Add(a, _consts[81]))
	O = aH + aI
	u = int64(*(*uint32)(unsafe.Add(a, _consts[82])))
	aJ = *(*int64)(unsafe.Add(a, _consts[83]))
	if aJ < 51 {
		w = u
		goto r
	}
	aK = *(*int64)(unsafe.Add(a, _consts[84]))
	P = aK << 1
	Q = 134217728
	if P < Q {
		goto s
	}
	v = Q
t:
	if u < v {
		goto u
	}
	R = u
v:
	w = R
r:
	S = 134217728
	T = int64(*(*uint32)(unsafe.Add(a, _consts[44])))
	if uint64(T) < uint64(S) {
		goto w
	}
	l = 0
x:
	U = 1048576
	if uint64(U) < uint64(l) {
		goto y
	}
	V = U
z:
	if uint64(l) < uint64(w) {
		goto A
	}
	W = w
B:
	if O < W {
		goto C
	}
	*(*int64)(unsafe.Add(a, _consts[80])) = 0
	Fn2561(m, O)
	a = m.M
C:
	if uint32(e) < 8193 {
		goto D
	}
	aj = Fn2562(m, e, C)
	a = m.M
	E = aj
	goto c
s:
	v = P
	goto t
u:
	R = v
	goto v
w:
	l = int64(uint64(S-T) >> 2)
	goto x
y:
	V = l
	goto z
A:
	W = V
	goto B
D:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e+7)>>3))+uint32(_consts[64]))))
	ak = Fn2560(m, p)
	a = m.M
	if ak == 0 {
		goto p
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[7]))))
	q = p * 12
	h = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[8])))
	al = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[9])))
	if uint32(al) <= uint32(h) {
		e = D
		goto b
	}
	goto q
n:
	H = 7
	au = m.G0
	c = au - 32
	m.G0 = c
	f = G
d:
	av = *(*int32)(unsafe.Add(a, _consts[2]))
	if av != 0 {
		goto E
	}
	Fn2542(m)
	a = m.M
	goto d
F:
	g = J
	goto a
G:
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = aC
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	aQ = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(aQ) >> 20)
	aD = *(*int32)(unsafe.Add(a, _consts[79]))
	aE = Fn2512(m, aD, 33561962, c)
	a = m.M
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = c + 32
	goto F
H:
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[8]))) = j + I
	aA = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(aA+int32(uint32(j)>>4)))) = uint8(H)
	J = j
	goto e
E:
	aw = 0
	aM = *(*int64)(unsafe.Add(a, _consts[80]))
	aN = *(*int64)(unsafe.Add(a, _consts[81]))
	X = aM + aN
	x = int64(*(*uint32)(unsafe.Add(a, _consts[82])))
	aO = *(*int64)(unsafe.Add(a, _consts[83]))
	if aO < 51 {
		z = x
		goto I
	}
	aP = *(*int64)(unsafe.Add(a, _consts[84]))
	Y = aP << 1
	Z = 134217728
	if Y < Z {
		goto J
	}
	y = Z
K:
	if x < y {
		goto L
	}
	aa = x
M:
	z = aa
I:
	ab = 134217728
	ac = int64(*(*uint32)(unsafe.Add(a, _consts[44])))
	if uint64(ac) < uint64(ab) {
		goto N
	}
	n = 0
O:
	ad = 1048576
	if uint64(ad) < uint64(n) {
		goto P
	}
	ae = ad
Q:
	if uint64(n) < uint64(z) {
		goto R
	}
	af = z
S:
	if X < af {
		goto T
	}
	*(*int64)(unsafe.Add(a, _consts[80])) = 0
	Fn2561(m, X)
	a = m.M
T:
	if uint32(f) < 8193 {
		goto U
	}
	ax = Fn2562(m, f, H)
	a = m.M
	J = ax
	goto e
J:
	y = Y
	goto K
L:
	aa = y
	goto M
N:
	n = int64(uint64(ab-ac) >> 2)
	goto O
P:
	ae = n
	goto Q
R:
	af = ae
	goto S
U:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+7)>>3))+uint32(_consts[64]))))
	ay = Fn2560(m, s)
	a = m.M
	if ay == 0 {
		goto G
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[7]))))
	t = s * 12
	j = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[8])))
	az = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[9])))
	if uint32(az) <= uint32(j) {
		f = I
		goto d
	}
	goto H
l:
	N = K
	goto m
}
func Fn1503(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, b, h, i, z, j, k, A, B, l, d, e, c, n, C, D int32
	var o, E, p, F, q, r, s, G, H, t, u, f, v, w, I, g int32
	var J, K, L int32
	var N, O, P, x int64
	_, _, _, _ = z, B, C, K
	y = m.G0
	b = y - 48
	m.G0 = b
	h = -1
	i = 0
e:
	if h == 1 {
		s = i
		goto a
	}
	z = 0
	j = *(*int32)(unsafe.Add(a, _consts[85]))
	k = j + 1
	*(*int32)(unsafe.Add(a, _consts[85])) = k
	A = *(*int32)(unsafe.Add(a, _consts[86]))
	if j < A {
		p = k
		goto b
	}
	B = 0
	l = *(*int32)(unsafe.Add(a, _consts[85]))
	d = *(*int32)(unsafe.Add(a, _consts[86]))
	if l <= d {
		n = d
		goto f
	}
	e = d
g:
	if e != 0 {
		goto h
	}
	c = 8
i:
	if c < l {
		e = c
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[86])) = c
	n = c
f:
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[87]))
	o = Fn933(m, D, n*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[87])) = o
	if o != 0 {
		goto j
	}
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = L + -1
	m.G0 = b + 48
	return
c:
	goto k
l:
	H = int32(m.ExcTag)
	P = int64(m.ExcVals[0])
	m.ExcPending = 0
	if H == 0 {
		goto m
	}
	m.ExcPending = 1
n:
	return
a:
	if s != 0 {
		goto c
	}
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	Fn1017(m, b+32, b+8)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto l
	}
	goto c
b:
	F = *(*int32)(unsafe.Add(a, _consts[87]))
	q = F + p*164 + -164
	r = b + 28
	if r == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	s = 0
	goto a
j:
	E = *(*int32)(unsafe.Add(a, _consts[85]))
	p = E
	goto b
h:
	c = e << 1
	goto i
o:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	t = int32(P)
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(t+4)))
	f = *(*int32)(unsafe.Add(a, uint32(t)))
	v = b + 28
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if w == 0 {
		goto d
	}
	if v == 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if I == v {
		goto p
	}
	g = 0
q:
	if g != 0 {
		goto r
	}
	Fn21(m, f, u)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	h = g
	i = u
	goto e
d:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	g = w
	goto q
}
func Fn1518(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, d, f, g int32
	var h, i float64
	var c, j, k int64
	e = m.G0
	b = e - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d == 1 {
		goto b
	}
	if d != 35 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = *(*int64)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(h))))
	if 18444492273895866367 < uint64(c) {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = c
a:
	j = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = k
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	i = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = b + 16
	return
c:
	Fn2538(m, 42, 40240)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if c&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto a
e:
	return
}
func Fn1520(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k int64
	var l, n float64
	d = m.G0
	b = d - 48
	m.G0 = b
	c = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if c == 0 {
		goto a
	}
	if c != 7 {
		goto c
	}
	l = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(l) == 0 {
		goto a
	}
c:
	if base.I32_wrap_i64(c) != 33 {
		goto d
	}
	h = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	i = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	Fn1040(m, b+32, b, 0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
e:
	n = *(*float64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(n))
	m.G0 = b + 48
	return
a:
	Fn2538(m, 42, 5760)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	j = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	Fn1180(m, b+32, b+16, 5)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto e
	}
b:
	return
}
func Fn1545(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, d int32
	var e float64
	var c, f, i, j int64
	g = m.G0
	b = g - 48
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	d = h + l1
	e = *(*float64)(unsafe.Add(a, uint32(d)+8))
	c = int64(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if c != 58 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
		*(*float64)(unsafe.Add(a, uint32(l0))) = e
	} else {
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*float64)(unsafe.Add(a, uint32(b)+16)) = e
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		f = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
		*(*int64)(unsafe.Add(a, uint32(b))) = f
		Fn2628(m, b+32, b)
		a = m.M
		i = *(*int64)(unsafe.Add(a, uint32(b)+40))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
		j = *(*int64)(unsafe.Add(a, uint32(b)+32))
		*(*int64)(unsafe.Add(a, uint32(l0))) = j
	}
	m.G0 = b + 48
	return
}
func Fn1552(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, e, f, l, d, n, g, h int32
	var o, i, p float64
	var c, j, q, r, s int64
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	o = *(*float64)(unsafe.Add(a, uint32(l1)))
	f = e + base.I32_trunc_sat_f64_u(o)
	l = *(*int32)(unsafe.Add(a, uint32(f)+12))
	d = e + l
	n = int32(*(*uint16)(unsafe.Add(a, uint32(f)+6)))
	if n != 0 {
		h = l2 << 3
		s = int64(*(*uint8)(unsafe.Add(a, uint32(d+l2+h&-64))))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
		p = *(*float64)(unsafe.Add(a, uint32(d+h+l2&-8+8)))
		*(*float64)(unsafe.Add(a, uint32(l0))) = p
	} else {
		g = d + l2*20
		i = *(*float64)(unsafe.Add(a, uint32(g)+8))
		c = int64(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
		if c != 58 {
			*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
			*(*float64)(unsafe.Add(a, uint32(l0))) = i
		} else {
			*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
			*(*float64)(unsafe.Add(a, uint32(b)+16)) = i
			*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
			*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
			j = *(*int64)(unsafe.Add(a, uint32(b)+16))
			*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
			*(*int64)(unsafe.Add(a, uint32(b))) = j
			Fn2628(m, b+32, b)
			a = m.M
			q = *(*int64)(unsafe.Add(a, uint32(b)+40))
			*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
			r = *(*int64)(unsafe.Add(a, uint32(b)+32))
			*(*int64)(unsafe.Add(a, uint32(l0))) = r
		}
	}
	m.G0 = b + 48
	return
}
func Fn1562(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var G, o, H, I, J, b, d, K, L, N, i, O, f, j, c, P int32
	var Q, R, S, T, g, U, V, W, X, Y, p, Z, q, r, s, t int32
	var u, v, e int32
	var aa, ab, w, k, ac, ad, x, y, l, z, n, A, B, h, C, D int64
	var E, ae, F int64
	_, _, _ = L, U, X
	G = 0
	o = *(*int32)(unsafe.Add(a, _consts[88]))
	if o == G {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	q = o
	r = H
e:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	s = 15
	t = l2 ^ l1<<(uint(s)%32)
	u = (int32(uint32(t)>>(uint(s)%32)) ^ t) * -2048144777
	v = (int32(uint32(u)>>13) ^ u) * -1028477379
	e = r + q + (int32(uint32(v)>>16)^v)&4095*20
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l6
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(e))) = l1
	return
d:
	I = 0
	J = m.G0
	b = J - 32
	m.G0 = b
	d = 81920
b:
	K = *(*int32)(unsafe.Add(a, _consts[2]))
	if K != 0 {
		goto f
	}
	Fn2542(m)
	a = m.M
	goto b
g:
	*(*int32)(unsafe.Add(a, _consts[88])) = g
	Y = 0
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, g+p, Y, int32(81920))
	Z = *(*int32)(unsafe.Add(a, _consts[88]))
	q = Z
	r = p
	goto e
h:
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = V
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	ae = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = int64(uint64(ae) >> 20)
	W = *(*int32)(unsafe.Add(a, _consts[79]))
	X = Fn2512(m, W, 33561962, b)
	a = m.M
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 32
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[8]))) = c + f
	Q = *(*int32)(unsafe.Add(a, _consts[10]))
	R = -2
	*(*uint8)(unsafe.Add(a, uint32(Q+int32(uint32(c)>>4)))) = uint8(R)
	if f == 0 {
		g = c
		goto a
	}
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, T+c, S, f)
	g = c
	goto a
f:
	L = 0
	aa = *(*int64)(unsafe.Add(a, _consts[80]))
	ab = *(*int64)(unsafe.Add(a, _consts[81]))
	w = aa + ab
	k = int64(*(*uint32)(unsafe.Add(a, _consts[82])))
	ac = *(*int64)(unsafe.Add(a, _consts[83]))
	if ac < 51 {
		n = k
		goto i
	}
	ad = *(*int64)(unsafe.Add(a, _consts[84]))
	x = ad << 1
	y = 134217728
	if x < y {
		goto j
	}
	l = y
k:
	if k < l {
		goto l
	}
	z = k
m:
	n = z
i:
	A = 134217728
	B = int64(*(*uint32)(unsafe.Add(a, _consts[44])))
	if uint64(B) < uint64(A) {
		goto n
	}
	h = 0
o:
	C = 1048576
	if uint64(C) < uint64(h) {
		goto p
	}
	D = C
q:
	if uint64(h) < uint64(n) {
		goto r
	}
	E = n
s:
	if w < E {
		goto t
	}
	*(*int64)(unsafe.Add(a, _consts[80])) = 0
	Fn2561(m, w)
	a = m.M
t:
	if uint32(d) < 8193 {
		goto u
	}
	N = Fn2562(m, d, I)
	a = m.M
	g = N
	goto a
j:
	l = x
	goto k
l:
	z = l
	goto m
n:
	h = int64(uint64(A-B) >> 2)
	goto o
p:
	D = h
	goto q
r:
	E = D
	goto s
u:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d+7)>>3))+uint32(_consts[64]))))
	O = Fn2560(m, i)
	a = m.M
	if O == 0 {
		goto h
	}
	f = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[7]))))
	j = i * 12
	c = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[8])))
	P = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[9])))
	if uint32(P) <= uint32(c) {
		d = f
		goto b
	}
	goto c
	goto c
}
func Fn1577(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, f, g int32
	var h, i, j, k, c, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if e == 72 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	Fn1070(m, b+96, b+64)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l3))) = k
a:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	l = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	Fn2483(m, l0, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		m.G0 = b + 112
		return
	}
b:
	return
}
func Fn1587(m *base.Module, l0 float64) float64 {
	e := m.M
	var d, Q, a, R, s, S, T, U, t, u, C, av, V, W, aw, ax float64
	var ay, f, X, D, o, Y, p, Z, b, aa, v, ab, ac, ad, w, x float64
	var E, az, ae, af, aA, aB, aC, g, ag, F, q, ah, ai, c, y, aj float64
	var ak, j, al, G, H, am, I, k, l, r, an float64
	var ao, h, ap, J, K, i, aq, L, N, n, z int64
	var O, A, ar, B, as, aD, P, at, au int32
	d = base.F64_abs(l0)
	ao = base.I64_reinterpret_f64(l0)
	O = base.I32_wrap_i64(int64(uint64(ao)>>52)) & 2047
	if uint32(O) < 1049 {
		goto k
	}
	h = base.I64_reinterpret_f64(d)
	if 854320534781951 < uint64(h+-4606619468846596096) {
		goto l
	}
	if h != 4607182418800017408 {
		goto m
	}
	o = float64(0)
b:
	r = base.F64_add(o, float64(0.6931471805599453))
d:
	if ao < 0 {
		goto n
	}
	an = r
o:
	return an
k:
	if uint32(O) < 1024 {
		goto p
	}
	Y = float64(1)
	p = base.F64_add(base.F64_add(d, d), base.F64_div(Y, base.F64_add(d, base.F64_sqrt(base.F64_add(base.F64_mul(l0, l0), Y)))))
	i = base.I64_reinterpret_f64(p)
	if 854320534781951 < uint64(i+-4606619468846596096) {
		goto q
	}
	if i != 4607182418800017408 {
		goto r
	}
	q = float64(0)
c:
	r = q
	goto d
g:
	K = J + -4604367669032910848
	A = base.I32_wrap_i64(int64(uint64(K)>>45)) & 127 << 4
	av = *(*float64)(unsafe.Add(e, uint32(A)+uint32(_consts[89])))
	ar = 20
	V = base.F64_convert_i32_s(base.I32_wrap_i64(int64(uint64(K)>>52)) << (uint(ar) % 32) >> (uint(ar) % 32))
	W = base.F64_add(av, base.F64_mul(V, float64(0.6931471805598903)))
	aw = *(*float64)(unsafe.Add(e, uint32(A)+uint32(_consts[90])))
	ax = *(*float64)(unsafe.Add(e, uint32(A)+uint32(_consts[91])))
	ay = *(*float64)(unsafe.Add(e, uint32(A)+uint32(_consts[92])))
	f = base.F64_mul(aw, base.F64_sub(base.F64_sub(base.F64_reinterpret_i64(J-K&-4503599627370496), ax), ay))
	X = base.F64_add(W, f)
	D = base.F64_mul(f, f)
	o = base.F64_add(X, base.F64_add(base.F64_add(base.F64_add(base.F64_mul(V, float64(5.497923018708371e-14)), base.F64_add(f, base.F64_sub(W, X))), base.F64_mul(D, float64(-0.5000000000000001))), base.F64_mul(base.F64_mul(f, D), base.F64_add(base.F64_add(base.F64_mul(f, float64(-0.2499999999622955)), float64(0.33333333331825593)), base.F64_mul(D, base.F64_add(base.F64_mul(f, float64(-0.16667054827627667)), float64(0.20000304511814496)))))))
	goto b
e:
	o = C
	goto b
m:
	a = base.F64_add(d, float64(-1))
	R = base.F64_mul(a, float64(1.34217728e+08))
	s = base.F64_sub(base.F64_add(a, R), R)
	S = float64(-0.5)
	T = base.F64_mul(base.F64_mul(s, s), S)
	U = base.F64_add(a, T)
	t = base.F64_mul(a, a)
	u = base.F64_mul(a, t)
	C = base.F64_add(U, base.F64_add(base.F64_mul(u, base.F64_add(base.F64_add(base.F64_add(base.F64_mul(a, float64(-0.24999999999998432)), float64(0.3333333333333352)), base.F64_mul(t, float64(0.19999999999320328))), base.F64_mul(u, base.F64_add(base.F64_add(base.F64_add(base.F64_mul(a, float64(0.14285715076560868)), float64(-0.16666666669929706)), base.F64_mul(t, float64(-0.12499997863982555))), base.F64_mul(u, base.F64_add(base.F64_add(base.F64_add(base.F64_mul(a, float64(-0.10000486757818193)), float64(0.11110712032936046)), base.F64_mul(t, float64(0.09181994006195467))), base.F64_mul(u, float64(-0.08328363062289341)))))))), base.F64_add(base.F64_add(T, base.F64_sub(a, U)), base.F64_mul(base.F64_add(a, s), base.F64_mul(base.F64_sub(a, s), S)))))
	goto e
l:
	if 9232379236109516800 <= uint64(h+-9218868437227405312) {
		J = h
		goto g
	}
	if base.F64_ne(d, float64(0)) == 0 {
		o = math.Float64frombits(uint64(0xfff0000000000000))
		goto b
	}
	if h == 9218868437227405312 {
		o = d
		goto b
	}
	Q = math.Float64frombits(uint64(0x7ff8000000000000))
	if h < 0 {
		C = Q
		goto e
	}
	ap = 9218868437227405312
	if h&ap == ap {
		C = Q
		goto e
	}
	J = base.I64_reinterpret_f64(base.F64_mul(d, float64(4.503599627370496e+15))) + -234187180623265792
	goto g
p:
	if uint32(O) < 997 {
		r = d
		goto d
	}
	ah = base.F64_mul(l0, l0)
	ai = float64(1)
	c = base.F64_add(d, base.F64_div(ah, base.F64_add(base.F64_sqrt(base.F64_add(ah, ai)), ai)))
	aD = m.G0
	P = aD - 16
	m.G0 = P
	n = base.I64_reinterpret_f64(c)
	if 4601133429810003968 <= n {
		goto s
	}
	if n != -4616189618054758400 {
		goto t
	}
	l = base.F64_div(c, float64(0))
a:
	m.G0 = P + 16
	r = l
	goto d
h:
	N = L + -4604367669032910848
	B = base.I32_wrap_i64(int64(uint64(N)>>45)) & 127 << 4
	az = *(*float64)(unsafe.Add(e, uint32(B)+uint32(_consts[89])))
	as = 20
	ae = base.F64_convert_i32_s(base.I32_wrap_i64(int64(uint64(N)>>52)) << (uint(as) % 32) >> (uint(as) % 32))
	af = base.F64_add(az, base.F64_mul(ae, float64(0.6931471805598903)))
	aA = *(*float64)(unsafe.Add(e, uint32(B)+uint32(_consts[90])))
	aB = *(*float64)(unsafe.Add(e, uint32(B)+uint32(_consts[91])))
	aC = *(*float64)(unsafe.Add(e, uint32(B)+uint32(_consts[92])))
	g = base.F64_mul(aA, base.F64_sub(base.F64_sub(base.F64_reinterpret_i64(L-N&-4503599627370496), aB), aC))
	ag = base.F64_add(af, g)
	F = base.F64_mul(g, g)
	q = base.F64_add(ag, base.F64_add(base.F64_add(base.F64_add(base.F64_mul(ae, float64(5.497923018708371e-14)), base.F64_add(g, base.F64_sub(af, ag))), base.F64_mul(F, float64(-0.5000000000000001))), base.F64_mul(base.F64_mul(g, F), base.F64_add(base.F64_add(base.F64_mul(g, float64(-0.2499999999622955)), float64(0.33333333331825593)), base.F64_mul(F, base.F64_add(base.F64_mul(g, float64(-0.16667054827627667)), float64(0.20000304511814496)))))))
	goto c
f:
	q = E
	goto c
r:
	b = base.F64_add(p, float64(-1))
	aa = base.F64_mul(b, float64(1.34217728e+08))
	v = base.F64_sub(base.F64_add(b, aa), aa)
	ab = float64(-0.5)
	ac = base.F64_mul(base.F64_mul(v, v), ab)
	ad = base.F64_add(b, ac)
	w = base.F64_mul(b, b)
	x = base.F64_mul(b, w)
	E = base.F64_add(ad, base.F64_add(base.F64_mul(x, base.F64_add(base.F64_add(base.F64_add(base.F64_mul(b, float64(-0.24999999999998432)), float64(0.3333333333333352)), base.F64_mul(w, float64(0.19999999999320328))), base.F64_mul(x, base.F64_add(base.F64_add(base.F64_add(base.F64_mul(b, float64(0.14285715076560868)), float64(-0.16666666669929706)), base.F64_mul(w, float64(-0.12499997863982555))), base.F64_mul(x, base.F64_add(base.F64_add(base.F64_add(base.F64_mul(b, float64(-0.10000486757818193)), float64(0.11110712032936046)), base.F64_mul(w, float64(0.09181994006195467))), base.F64_mul(x, float64(-0.08328363062289341)))))))), base.F64_add(base.F64_add(ac, base.F64_sub(b, ad)), base.F64_mul(base.F64_add(b, v), base.F64_mul(base.F64_sub(b, v), ab)))))
	goto f
q:
	if 9232379236109516800 <= uint64(i+-9218868437227405312) {
		L = i
		goto h
	}
	if base.F64_ne(p, float64(0)) == 0 {
		q = math.Float64frombits(uint64(0xfff0000000000000))
		goto c
	}
	if i == 9218868437227405312 {
		q = p
		goto c
	}
	Z = math.Float64frombits(uint64(0x7ff8000000000000))
	if i < 0 {
		E = Z
		goto f
	}
	aq = 9218868437227405312
	if i&aq == aq {
		E = Z
		goto f
	}
	L = base.I64_reinterpret_f64(base.F64_mul(p, float64(4.503599627370496e+15))) + -234187180623265792
	goto h
i:
	H = base.F64_div(j, base.F64_add(j, float64(2)))
	am = base.F64_mul(j, base.F64_mul(j, float64(0.5)))
	I = base.F64_mul(H, H)
	k = base.F64_mul(I, I)
	l = base.F64_add(base.F64_mul(G, float64(0.6931471803691238)), base.F64_add(j, base.F64_sub(base.F64_add(base.F64_add(al, base.F64_mul(G, float64(1.9082149292705877e-10))), base.F64_mul(H, base.F64_add(am, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(I, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735))))))), am)))
	goto a
j:
	y = base.F64_add(c, float64(1))
	z = base.I64_reinterpret_f64(y)
	au = base.I32_wrap_i64(int64(uint64(z)>>32)) + 614242
	if 4847738649376194560 <= uint64(z) {
		ak = float64(0)
		goto u
	}
	if 4613551468752928767 < uint64(z) {
		goto v
	}
	aj = base.F64_sub(c, base.F64_add(y, float64(-1)))
w:
	ak = base.F64_div(aj, y)
u:
	j = base.F64_add(base.F64_reinterpret_i64(base.I64_extend_i32_u(au&1048575+1072079006)<<32|z&4294967295), float64(-1))
	al = ak
	G = base.F64_convert_i32_s(int32(uint32(au)>>20) + -1023)
	goto i
t:
	if uint64(n) < 13830554455654793216 {
		goto x
	}
	l = base.F64_div(base.F64_sub(c, c), float64(0))
	goto a
s:
	if 9218868437227405311 < uint64(n) {
		l = c
		goto a
	}
	goto j
x:
	at = base.I32_wrap_i64(int64(uint64(n) >> 32))
	if 2034237439 < uint32(at<<1) {
		goto y
	}
	if at&2146435072 != 0 {
		l = c
		goto a
	}
	*(*float32)(unsafe.Add(e, uint32(P)+12)) = base.F32_demote_f64(c)
	l = c
	goto a
y:
	if 13822319959671308288 <= uint64(n) {
		goto j
	}
	j = c
	al = float64(0)
	G = float64(0)
	goto i
v:
	aj = base.F64_add(base.F64_sub(c, y), float64(1))
	goto w
n:
	an = base.F64_neg(r)
	goto o
}
func Fn1606(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, b, t, u, j, v, w, k, l, p, q, h, e, i int32
	var x, y, z, A, B, C, D, E, F, G, r, n int64
	var d, f, H, I, J, g, K, o, c float64
	s = m.G0
	b = s - 48
	m.G0 = b
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if x == 1 {
		j = l1
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t != 1 {
		goto e
	}
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	j = b + 32
b:
	d = *(*float64)(unsafe.Add(a, uint32(j)))
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if C == 1 {
		k = l2
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v != 1 {
		goto f
	}
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	k = b + 32
c:
	f = *(*float64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	if base.F64_eq(f, f)&base.F64_eq(d, d) != 0 {
		goto g
	}
	c = base.F64_add(d, f)
a:
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 48
	return
e:
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	Fn1023(m, b+32, b+16)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		j = b + 32
		goto b
	}
h:
	return
f:
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	Fn1023(m, b+32, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto h
	}
	k = b + 32
	goto c
g:
	r = base.I64_reinterpret_f64(f)
	l = base.I32_wrap_i64(int64(uint64(r) >> 32))
	p = base.I32_wrap_i64(r)
	if l+-1072693248|p == 0 {
		H = Fn926(m, d)
		a = m.M
		c = H
		goto a
	}
	q = int32(uint32(l)>>30) & 2
	n = base.I64_reinterpret_f64(d)
	h = q | base.I32_wrap_i64(int64(uint64(n)>>63))
	e = base.I32_wrap_i64(int64(uint64(n)>>32)) & 2147483647
	if e|base.I32_wrap_i64(n) != 0 {
		goto i
	}
	switch h {
	default:
		o = d
	case 2:
		goto j
	case 3:
		goto k
	}
d:
	c = o
	goto a
i:
	i = l & 2147483647
	if i|p != 0 {
		goto l
	}
	c = base.F64_copysign(float64(1.5707963267948966), d)
	goto a
k:
	c = float64(-3.141592653589793)
	goto a
j:
	c = float64(3.141592653589793)
	goto a
l:
	if i != 2146435072 {
		goto m
	}
	if e == 2146435072 {
		I = *(*float64)(unsafe.Add(a, uint32(h<<3)+uint32(_consts[93])))
		c = I
		goto a
	}
	K = *(*float64)(unsafe.Add(a, uint32(h<<3)+uint32(_consts[94])))
	o = K
	goto d
m:
	if e == 2146435072 {
		goto n
	}
	if uint32(e) <= uint32(i+67108864) {
		goto o
	}
n:
	c = base.F64_copysign(float64(1.5707963267948966), d)
	goto a
o:
	if q == 0 {
		goto p
	}
	if uint32(e+67108864) < uint32(i) {
		g = float64(0)
		goto q
	}
p:
	J = Fn926(m, base.F64_abs(base.F64_div(d, f)))
	a = m.M
	g = J
q:
	switch h {
	default:
		o = g
		goto d
	case 1:
		goto r
	case 2:
		goto s
	case 3:
	}
	c = base.F64_add(base.F64_add(g, float64(-1.2246467991473532e-16)), float64(-3.141592653589793))
	goto a
s:
	c = base.F64_sub(float64(3.141592653589793), base.F64_add(g, float64(-1.2246467991473532e-16)))
	goto a
r:
	c = base.F64_neg(g)
	goto a
}
func Fn1607(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, c int32
	var n, o, p, q, r int64
	var f, d, g, e, h, i float64
	j = m.G0
	b = j - 32
	m.G0 = b
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if n == 1 {
		c = l1
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != 1 {
		goto b
	}
	o = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	c = b + 16
a:
	f = *(*float64)(unsafe.Add(a, uint32(c)))
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		i = float64(32)
		goto c
	}
	d = base.F64_trunc(f)
	g = float64(4.294967296e+09)
	e = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), g)), d)
	if base.F64_lt(e, float64(0)) != 0 {
		goto d
	}
	h = e
e:
	i = base.F64_convert_i32_u(base.I32_clz(base.I32_trunc_sat_f64_u(h)))
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = b + 32
	return
b:
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	Fn1023(m, b+16, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		c = b + 16
		goto a
	}
	return
d:
	h = base.F64_add(e, g)
	goto e
}
func Fn1612(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, c int32
	var j, k, l, n, o int64
	var d, e, f float64
	g = m.G0
	b = g - 32
	m.G0 = b
	j = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if j == 1 {
		c = l1
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h != 1 {
		goto b
	}
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	c = b + 16
a:
	d = *(*float64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	e = base.F64_floor(d)
	if base.F64_ge(base.F64_sub(d, e), float64(0.5)) != 0 {
		goto c
	}
	f = e
d:
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_copysign(f, d)
	m.G0 = b + 32
	return
b:
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	Fn1023(m, b+16, b)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		c = b + 16
		goto a
	}
	return
c:
	f = base.F64_add(e, float64(1))
	goto d
}
func Fn1615(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l int32
	var c, n, o, p, q int64
	var d, r, s, e, f, g, h, i float64
	j = m.G0
	b = j - 64
	m.G0 = b
	c = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if base.I32_wrap_i64(c) != 1 {
		i = float64(0)
		goto a
	}
	if c != 1 {
		goto b
	}
	d = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = d
	f = d
c:
	g = base.F64_sub(f, e)
	if base.F64_eq(g, g) != 0 {
		goto d
	}
	h = float64(0)
e:
	i = h
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = b + 64
	return
b:
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	Fn1035(m, b+48, b+16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto f
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+48))
	p = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn1035(m, b+32, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		s = *(*float64)(unsafe.Add(a, uint32(b)+32))
		e = s
		f = r
		goto c
	}
f:
	return
d:
	h = float64(1)
	goto e
}
func Fn1616(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k int64
	var l, n float64
	d = m.G0
	b = d - 48
	m.G0 = b
	c = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if c == 0 {
		goto a
	}
	if c != 7 {
		goto c
	}
	l = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(l) == 0 {
		goto a
	}
c:
	if base.I32_wrap_i64(c) != 33 {
		goto d
	}
	h = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	i = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	Fn1040(m, b+32, b, 1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
e:
	n = *(*float64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(n))
	m.G0 = b + 48
	return
a:
	Fn2538(m, 42, 5680)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	j = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	Fn1180(m, b+32, b+16, 1)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto e
	}
b:
	return
}
func Fn1622(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, b, c, f, g, h, i, e, d, j, k, l int32
	var o float64
	_ = n
	if l4 <= l0 {
		l = l4
	} else {
		n = 0
		b = *(*int32)(unsafe.Add(a, _consts[0]))
		o = *(*float64)(unsafe.Add(a, _consts[95]))
		c = base.I32_trunc_sat_f64_u(o) + l4<<3 + -8
		f = l4
		for {
			g = 2147483647
			if uint32(c) < uint32(g) {
				h = c
			} else {
				h = g
			}
			i = b + h
			e = *(*int32)(unsafe.Add(a, uint32(i)+4))
			d = *(*int32)(unsafe.Add(a, uint32(i)))
			if 65535 < d {
				j = d << 2
				if 131071 < uint32(d) {
					*(*int32)(unsafe.Add(a, uint32(b+l3+j)+uint32(_consts[96]))) = e
				} else {
					*(*int32)(unsafe.Add(a, uint32(b+l2+j)+uint32(_consts[97]))) = e
				}
			} else {
				*(*int32)(unsafe.Add(a, uint32(b+l1+d<<2))) = e
			}
			k = f + -1
			if l0 < k {
				c = c + -8
				f = k
				continue
			}
			break
			break
		}
		l = l0
	}
	return l
}
func Fn1660(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, s, t, i, j, d, u, v, k, l, w, n, x, o, e int32
	var y, f, z, g, A, B, C, p, h, q, D int32
	var E, F float64
	var c, G, H, I int64
	_, _, _ = v, x, A
	r = m.G0
	b = r - 16
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if s != 28 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	E = *(*float64)(unsafe.Add(a, uint32(l1)))
	i = base.I32_trunc_sat_f64_u(E)
	j = 2147483647
	if uint32(i) < uint32(j) {
		goto d
	}
	d = j
e:
	c = *(*int64)(unsafe.Add(a, uint32(t+d)))
	if 18444492273895866367 < uint64(c) {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = c
a:
	G = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u != 0 {
		goto g
	}
	F = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I32_trunc_sat_f64_u(F) == 0 {
		goto b
	}
g:
	v = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	l = k + d
	w = *(*int32)(unsafe.Add(a, uint32(l)+8))
	n = *(*int32)(unsafe.Add(a, _consts[52]))
	if w == n {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = n
	x = 0
	o = *(*int32)(unsafe.Add(a, _consts[98]))
	e = *(*int32)(unsafe.Add(a, _consts[53]))
	y = *(*int32)(unsafe.Add(a, _consts[99]))
	if e != y {
		p = k
		h = e
		q = o
		goto h
	}
	if e != 0 {
		goto i
	}
	f = 64
j:
	*(*int32)(unsafe.Add(a, _consts[99])) = f
	z = 0
	g = Fn933(m, o, f<<3)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[98])) = g
	if g == z {
		goto k
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[53]))
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	p = C
	h = B
	q = g
h:
	*(*int32)(unsafe.Add(a, _consts[53])) = h + 1
	I = *(*int64)(unsafe.Add(a, uint32(p+d)))
	*(*int64)(unsafe.Add(a, uint32(q+h<<3))) = I
b:
	m.G0 = b + 16
	return
c:
	Fn2538(m, 42, 39176)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if c&4398046511104 == 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
	goto a
d:
	d = i
	goto e
m:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto a
k:
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	f = e << 1
	goto j
l:
	return
}
func Fn1666(m *base.Module) {
	a := m.M
	var B, d, C, D, e, o, E, F, h, i, G, b, H, I, J, K int32
	var f, L, p, j, k, q, N, c, O, r, s, P, Q, t, l, u int32
	var g, n, v, w, R, x, y, z, S int32
	var A int64
	_, _ = K, N
	B = m.G0
	d = B - 16
	m.G0 = d
	C = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
	if C&1 != 0 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
	if D&1 != 0 {
		goto b
	}
	e = 3
j:
	o = Fn1081(m, e, d+8)
	a = m.M
	if o == 0 {
		goto k
	}
	if o != 8 {
		goto c
	}
	E = 1
	*(*uint8)(unsafe.Add(a, _consts[100])) = uint8(E)
b:
	m.G0 = d + 16
	return
d:
	Fn1087(m, 70)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn1087(m, 71)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if F != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = Fn931(m, h+17, 4)
	a = m.M
	if i == 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(h+1)<<5 | 4
	b = i + 16
m:
	if b == 0 {
		goto d
	}
	H = Fn1082(m, e, b, h)
	a = m.M
	if H != 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(b+I))) = uint8(J)
	switch e + 2 {
	case 0, 1:
		goto f
	default:
	}
	if b == 0 {
		goto f
	}
	K = 0
	f = *(*int32)(unsafe.Add(a, _consts[101]))
	L = *(*int32)(unsafe.Add(a, _consts[102]))
	if f != L {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, _consts[103]))
	if f != 0 {
		goto n
	}
	j = 4
o:
	k = Fn934(m, 8, j)
	a = m.M
	if k != 0 {
		goto p
	}
	l = -1
h:
	if l != 0 {
		goto d
	}
	if b == 0 {
		goto i
	}
	A = *(*int64)(unsafe.Add(a, uint32(b+-8)))
	u = int32(1) << (uint(base.I32_wrap_i64(A)) % 32)
	g = b - u
	n = int32(int64(base.I32_wrap_i64(int64(uint64(A)>>5))) + int64(u))
	if 32768 < uint32(n+4) {
		goto q
	}
	v = 32 - base.I32_clz(n+3)
	w = v & 65535 << 2
	R = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(g+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(v)&65535)%64))+-4))) = R
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[20]))) = g
e:
	e = e + 1
	goto j
l:
	G = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = 48
	b = G
	goto m
f:
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	c = b
a:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch O + -46 {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
t:
	s = Fn909(m, c)
	a = m.M
	if s != 0 {
		goto u
	}
	l = -1
	goto h
p:
	q = f << 3
	if q == 0 {
		goto v
	}
	base.MemoryCopy(m, k, p, q)
v:
	N = 0
	*(*int32)(unsafe.Add(a, _consts[102])) = j
	*(*int32)(unsafe.Add(a, _consts[103])) = k
	Fn932(m, p)
	a = m.M
	goto g
n:
	j = f << 1
	goto o
r:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if r == 0 {
		c = c + 1
		goto a
	}
	if r != 47 {
		goto t
	}
	c = c + 2
	goto a
s:
	c = c + 1
	goto a
u:
	P = 0
	*(*int32)(unsafe.Add(a, _consts[101])) = f + 1
	Q = *(*int32)(unsafe.Add(a, _consts[103]))
	t = Q + f<<3
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(t))) = s
	l = P
	goto h
i:
	goto e
q:
	x = 16
	y = 32 - base.I32_clz(int32(uint32(n+65543)>>(uint(x)%32))+-1)
	z = y & 65535 << 2
	S = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(g+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(y)&65535)%64))<<(uint(x)%32)+-4))) = S
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[19]))) = g
	goto i
}
func Fn1667(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, c, L, g, l, d, n, N, e, s, t, o, O, u, v, w int32
	var p, x, f, y, P, z, h, q, A, B, Q, C, D, E, R, b int32
	var S, F, r, i, T, j, k, U, G, V, W, H int32
	var I, J int64
	_ = K
	switch l0 + 2 {
	case 0, 1:
		goto c
	default:
	}
	if l1 == 0 {
		goto c
	}
	K = 0
	c = *(*int32)(unsafe.Add(a, _consts[101]))
	L = *(*int32)(unsafe.Add(a, _consts[102]))
	if c != L {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, _consts[103]))
	if c != 0 {
		goto g
	}
	l = 4
h:
	I = base.I64_extend_i32_u(int32(8)) * base.I64_extend_i32_u(l)
	if base.I32_wrap_i64(int64(uint64(I)>>32)) != 0 {
		goto i
	}
	d = base.I32_wrap_i64(I)
	n = Fn931(m, d+16, 4)
	a = m.M
	if n != 0 {
		goto j
	}
i:
	N = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = 48
	f = N
a:
	if f != 0 {
		goto k
	}
	return -1
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b = l1
b:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch S + -46 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
n:
	r = 0
o:
	i = r + 1
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b+r))))
	if T != 0 {
		r = i
		goto o
	}
	j = Fn930(m, i)
	a = m.M
	if j == 0 {
		goto e
	}
	if i == 0 {
		goto e
	}
	k = 0
p:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b+k))))
	*(*uint8)(unsafe.Add(a, uint32(j+k))) = uint8(U)
	G = k + 1
	if uint32(G) < uint32(i) {
		k = G
		goto p
	}
e:
	if j != 0 {
		goto q
	}
	return -1
k:
	y = c << 3
	if y == 0 {
		goto r
	}
	base.MemoryCopy(m, f, g, y)
r:
	P = 0
	*(*int32)(unsafe.Add(a, _consts[102])) = l
	*(*int32)(unsafe.Add(a, _consts[103])) = f
	if g == P {
		goto f
	}
	J = *(*int64)(unsafe.Add(a, uint32(g+-8)))
	z = int32(1) << (uint(base.I32_wrap_i64(J)) % 32)
	h = g - z
	q = int32(int64(base.I32_wrap_i64(int64(uint64(J)>>5))) + int64(z))
	if 32768 < uint32(q+4) {
		goto s
	}
	A = 32 - base.I32_clz(q+3)
	B = A & 65535 << 2
	Q = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(A)&65535)%64))+-4))) = Q
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[20]))) = h
t:
	goto d
g:
	l = c << 1
	goto h
j:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = base.I64_extend_i32_u(d)<<5 | 4
	e = n + 16
	if d == 0 {
		f = e
		goto a
	}
	s = d & 7
	if s == 0 {
		w = e
		goto u
	}
	t = s
	o = e
v:
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(O)
	u = o + 1
	v = t + -1
	if v != 0 {
		t = v
		o = u
		goto v
	}
	w = u
u:
	if uint32(d) < 8 {
		f = e
		goto a
	}
	p = w
w:
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
	x = p + 8
	if x != e+d {
		p = x
		goto w
	}
	f = e
	goto a
f:
	goto t
s:
	C = 16
	D = 32 - base.I32_clz(int32(uint32(q+65543)>>(uint(C)%32))+-1)
	E = D & 65535 << 2
	R = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(D)&65535)%64))<<(uint(C)%32)+-4))) = R
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[19]))) = h
	goto f
l:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if F == 0 {
		b = b + 1
		goto b
	}
	if F != 47 {
		goto n
	}
	b = b + 2
	goto b
m:
	b = b + 1
	goto b
q:
	V = 0
	*(*int32)(unsafe.Add(a, _consts[101])) = c + 1
	W = *(*int32)(unsafe.Add(a, _consts[103]))
	H = W + c<<3
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(H))) = j
	return V
}
func Fn1670(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, b, e, f, g, h, i, j, p, c int32
	var d, k, l, n int64
	o = m.G0
	b = o - 32
	m.G0 = b
	e = int32(uint32(l2&503316480+-33554432) >> 25)
	if 9 < uint32(e) {
		goto c
	}
	f = int32(1) << (uint(e) % 32)
	if f&642 != 0 {
		goto d
	}
	if f&9 != 0 {
		l = -4211012
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, _consts[21])) = 28
	c = -1
a:
	m.G0 = b + 32
	return c
b:
	g = Fn1079(m, l0, b+8)
	a = m.M
	if g == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = g
	c = -1
	goto a
d:
	if l2&67108864 != 0 {
		goto f
	}
	d = -4211012
g:
	if l2&268435456 != 0 {
		goto h
	}
	k = d
i:
	l = k
	goto b
f:
	d = -4194626
	goto g
h:
	k = d | 4194625
	goto i
e:
	h = -1
	i = 4095
	n = *(*int64)(unsafe.Add(a, uint32(b)+24))
	j = Fn1086(m, l0, int32(uint32(l2^h)>>24)&1, l1, int32(uint32(l2)>>12)&i, n&l, n, l2&i, b+4)
	a = m.M
	if j != 0 {
		*(*int32)(unsafe.Add(a, _consts[21])) = j
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c = p
	goto a
}
func Fn1673(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, c, e, d, j, f, b int32
	var g, h int64
	i = m.G0
	c = i - 32
	m.G0 = c
	switch l1 + -1 {
	case 0:
		b = l1
		goto a
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = 28
b:
	b = -1
a:
	m.G0 = c + 32
	return b
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2 + 4
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = Fn1080(m, l0, j&4095)
	a = m.M
	if f != 0 {
		goto f
	}
	b = 0
	goto a
d:
	e = Fn1079(m, l0, c+8)
	a = m.M
	if e == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = e
	goto b
c:
	b = 0
	goto a
g:
	g = *(*int64)(unsafe.Add(a, uint32(c)+16))
	h = g & 64
	d = int32(*(*uint16)(unsafe.Add(a, uint32(c)+10)))
	if g&16386 == 0 {
		goto h
	}
	if h == 0 {
		goto i
	}
	b = d | 335544320
	goto a
h:
	if h == 0 {
		goto j
	}
	b = d | 268435456
	goto a
i:
	b = d | 67108864
	goto a
j:
	b = d | 134217728
	goto a
f:
	*(*int32)(unsafe.Add(a, _consts[21])) = f
	goto b
}
func Fn1681(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, v, b, g, k, l, n, w, e, o, x, p, y, c, h, q int32
	var z, r, d, s, A, t, u, f, B, C, i int32
	j = 0
	v = m.G0
	b = v - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	k = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	l = l2 - base.B2i32(g != j)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l == j {
		y = m.G0
		c = y - 16
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
		h = Fn1083(m, n, c+8, 1, c+4)
		a = m.M
		if h == 0 {
			z = *(*int32)(unsafe.Add(a, uint32(c)+4))
			r = z
		} else {
			if h == 76 {
				q = 8
			} else {
				q = h
			}
			*(*int32)(unsafe.Add(a, _consts[21])) = q
			r = -1
		}
		m.G0 = c + 16
		d = r
	} else {
		w = m.G0
		e = w - 16
		m.G0 = e
		o = Fn1083(m, n, b, 2, e+12)
		a = m.M
		if o == 0 {
			x = *(*int32)(unsafe.Add(a, uint32(e)+12))
			p = x
		} else {
			*(*int32)(unsafe.Add(a, _consts[21])) = o
			p = -1
		}
		m.G0 = e + 16
		d = p
	}
	s = 0
	if s < d {
		u = *(*int32)(unsafe.Add(a, uint32(b)+4))
		if uint32(u) < uint32(d) {
			f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f + (d - u)
			B = *(*int32)(unsafe.Add(a, uint32(l0)+44))
			if B == 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f + 1
				C = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
				*(*uint8)(unsafe.Add(a, uint32(l1+l2+-1))) = uint8(C)
			}
			i = l2
		} else {
			i = d
		}
	} else {
		A = *(*int32)(unsafe.Add(a, uint32(l0)))
		if d != 0 {
			t = 32
		} else {
			t = 16
		}
		*(*int32)(unsafe.Add(a, uint32(l0))) = A | t
		i = s
	}
	m.G0 = b + 16
	return i
}
func Fn1693(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, c, h, i, j, k int64
	var l, n, d, r, s, e, o, b, f, g, p int32
	q = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	c = q + base.I64_extend_i32_s(l-n)
	h = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if h == 0 {
		goto b
	}
	if h <= c {
		e = l
		o = n
		goto c
	}
b:
	d = Fn1690(m, l0)
	a = m.M
	if -1 < d {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	e = r
	o = s
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = c + base.I64_extend_i32_s(o-e)
	return -1
d:
	i = c + 1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if j == 0 {
		g = f
		goto a
	}
	k = j - i
	if base.I64_extend_i32_s(f-b) <= k {
		g = f
		goto a
	}
	g = b + base.I32_wrap_i64(k)
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = g
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = i + base.I64_extend_i32_s(p-b)
	if uint32(p) < uint32(b) {
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(b+-1))) = uint8(d)
e:
	return d
}
func Fn1724(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, b, z, A, o, B, C, D, p, q, E, r, f, F, g, h int32
	var s, d, t, u, e, k, G, l, n, H, v, w, I int32
	var x, J, K, L, N, O int64
	var P, Q, i, R, j, c float64
	y = m.G0
	b = y - 2080
	m.G0 = b
	if 33030144 <= uint32(b+32) {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(z-(b+32)) < 131073 {
		goto c
	}
	Fn937(m, b+32)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto d
	}
c:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o != 72 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	P = *(*float64)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(B+base.I32_trunc_sat_f64_u(P))))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(C)
e:
	m.G0 = b + 2080
	return
d:
	return
i:
	if o&64 == 0 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = *(*float64)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(D+base.I32_trunc_sat_f64_u(Q))))
	if p != -1 {
		w = p
		goto k
	}
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	q = b + 16
	i = float64(0)
	E = 0
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	R = *(*float64)(unsafe.Add(a, uint32(q)))
	f = r + base.I32_trunc_sat_f64_u(R)
	F = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	h = *(*int32)(unsafe.Add(a, uint32(r+(F-g)+-4)))
	if h < E {
		c = i
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if -1 < s {
		n = s
		goto f
	}
	L = *(*int64)(unsafe.Add(a, uint32(q)+8))
	d = base.I32_wrap_i64(L)
	if 83 <= d {
		goto l
	}
	e = 1
b:
	k = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if -1 < k {
		goto m
	}
	if h < g {
		c = i
		goto a
	}
	j = base.F64_floor(base.F64_div(base.F64_convert_i32_s(h-g), base.F64_convert_i32_u(e)))
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto g
	}
	l = base.I32_trunc_sat_f64_s(j)
n:
	if l < 0 {
		c = i
		goto a
	}
	n = l
f:
	c = base.F64_convert_i32_u(n)
a:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto h
	}
	v = base.I32_trunc_sat_f64_s(c)
o:
	w = v
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(w)
	goto e
j:
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	Fn2649(m, l0, b, 304, 1481552)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto d
	}
	goto e
l:
	if !(85 <= uint32(d)) {
		e = 2
		goto b
	}
	if !(87 <= uint32(d)) {
		e = 4
		goto b
	}
	if d == 90 {
		goto p
	}
	t = 8
q:
	if d == 89 {
		goto r
	}
	u = t
s:
	e = u
	goto b
p:
	t = 4
	goto q
r:
	u = 2
	goto s
g:
	G = Fn2527(m, j)
	a = m.M
	l = G
	goto n
m:
	if k*e+g <= h {
		n = k
		goto f
	}
	c = i
	goto a
h:
	H = Fn2527(m, c)
	a = m.M
	v = H
	goto o
}
func Fn1764(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e int32
	var c, f, g, h, i, j, k, l, n int64
	d = m.G0
	b = d - 96
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	g = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn1015(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2059(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o int64
	f = m.G0
	b = f - 96
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	Fn430(m, l0, b+48, h, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2071(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n int64
	d = m.G0
	b = d - 80
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn513(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn2072(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 96
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn435(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2080(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 96
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn356(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2084(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 96
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn468(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2092(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 96
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn363(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2099(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o int64
	f = m.G0
	b = f - 96
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	Fn309(m, l0, b+48, h, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2100(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 96
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn439(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2113(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n int64
	d = m.G0
	b = d - 80
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn598(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn2116(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 96
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn516(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2117(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n int64
	d = m.G0
	b = d - 80
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn632(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn2120(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n int64
	d = m.G0
	b = d - 80
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn271(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn2121(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n int64
	d = m.G0
	b = d - 80
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn517(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn2124(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 96
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn310(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2125(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n int64
	d = m.G0
	b = d - 80
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn371(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn2126(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n int64
	d = m.G0
	b = d - 80
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn441(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn2127(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n int64
	d = m.G0
	b = d - 80
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn311(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn2128(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n int64
	d = m.G0
	b = d - 80
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn600(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn2129(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 96
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn195(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2132(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 96
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn312(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2140(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n int64
	d = m.G0
	b = d - 80
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn313(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn2142(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n int64
	d = m.G0
	b = d - 80
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn601(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn2143(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n int64
	d = m.G0
	b = d - 80
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn602(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn2144(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n int64
	d = m.G0
	b = d - 80
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn603(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn2145(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n int64
	d = m.G0
	b = d - 80
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn604(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn2148(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 96
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn372(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2153(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o int64
	f = m.G0
	b = f - 96
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	Fn832(m, l0, b+48, h, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2155(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o, p, q, r, s, t, u int64
	f = m.G0
	b = f - 144
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	Fn837(m, l0, b+96, h, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 144
	return
}
func Fn2156(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 96
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn196(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2157(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 96
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn569(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2159(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o int64
	f = m.G0
	b = f - 96
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	Fn315(m, l0, b+48, h, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2177(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 144
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn643(m, l0, f, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 144
	return
}
func Fn2197(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 96
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn277(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2199(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n int64
	d = m.G0
	b = d - 80
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn802(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn2200(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n int64
	d = m.G0
	b = d - 80
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn803(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn2203(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o, p, q int64
	f = m.G0
	b = f - 112
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn145(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn2205(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e int32
	var c, f, g, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	g = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	Fn645(m, l0, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn2221(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o, p, q, r, s int64
	f = m.G0
	b = f - 128
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	Fn403(m, l0, b+80, h, b+64, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 128
	return
}
func Fn2222(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o, p, q, r, s, t, u int64
	f = m.G0
	b = f - 144
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	Fn404(m, l0, b+96, h, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 144
	return
}
func Fn2226(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o, p, q, r, s, t, u int64
	f = m.G0
	b = f - 144
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	Fn406(m, l0, b+96, h, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 144
	return
}
func Fn2227(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	Fn817(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn2236(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 96
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn686(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2237(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	Fn409(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn2238(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 96
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn650(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2240(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 144
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn744(m, l0, f, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 144
	return
}
func Fn2258(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 96
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn703(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2262(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 144
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn746(m, l0, f, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 144
	return
}
func Fn2270(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 96
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn754(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2271(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 96
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn755(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2272(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	Fn756(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn2274(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 96
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn709(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2278(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 96
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn713(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2283(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 96
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn718(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2296(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 96
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn757(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2297(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 96
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn758(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2308(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o, p, q, r, s, t, u int64
	f = m.G0
	b = f - 144
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	Fn826(m, l0, b+96, h, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 144
	return
}
func Fn2309(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o, p, q, r, s, t, u int64
	f = m.G0
	b = f - 144
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	Fn827(m, l0, b+96, h, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 144
	return
}
func Fn2311(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o, p, q int64
	f = m.G0
	b = f - 112
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn52(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn2312(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o int64
	f = m.G0
	b = f - 96
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	Fn53(m, l0, b+48, h, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2313(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o, p, q int64
	f = m.G0
	b = f - 112
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn54(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn2314(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o int64
	f = m.G0
	b = f - 96
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	Fn55(m, l0, b+48, h, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2315(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o int64
	f = m.G0
	b = f - 96
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	Fn56(m, l0, b+48, h, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2316(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o int64
	f = m.G0
	b = f - 96
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	Fn57(m, l0, b+48, h, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2317(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o int64
	f = m.G0
	b = f - 96
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	Fn58(m, l0, b+48, h, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2318(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o int64
	f = m.G0
	b = f - 96
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	Fn59(m, l0, b+48, h, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2319(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o int64
	f = m.G0
	b = f - 96
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	Fn60(m, l0, b+48, h, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2321(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o, p, q int64
	f = m.G0
	b = f - 112
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn61(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn2322(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o, p, q int64
	f = m.G0
	b = f - 112
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn380(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn2323(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o int64
	f = m.G0
	b = f - 96
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	Fn64(m, l0, b+48, h, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2325(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o int64
	f = m.G0
	b = f - 96
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	Fn583(m, l0, b+48, h, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2326(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o, p, q int64
	f = m.G0
	b = f - 112
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn899(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn2327(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o, p, q, r, s int64
	f = m.G0
	b = f - 128
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	Fn895(m, l0, b+80, h, b+64, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 128
	return
}
func Fn2329(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o, p, q int64
	f = m.G0
	b = f - 112
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn71(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn2330(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o int64
	f = m.G0
	b = f - 96
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	Fn546(m, l0, b+48, h, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2343(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 96
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn765(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2347(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o, p, q int64
	f = m.G0
	b = f - 112
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn102(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn2369(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 96
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn847(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2371(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	Fn851(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn2372(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 96
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn852(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2373(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	Fn853(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn2394(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o int64
	f = m.G0
	b = f - 96
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	Fn63(m, l0, b+48, h, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2403(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 96
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn675(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2406(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 96
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn677(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2424(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	Fn215(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn2425(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	Fn588(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn2426(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	Fn421(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn2429(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 96
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn423(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2447(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 96
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn771(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2451(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 96
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn390(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2487(m *base.Module) {
	a := m.M
	var Y, d, Z, r, s, t, j, aa, b, e, k, ab, f, u, v, l int32
	var ac, w, x, y, n, z, c, A, g, o, B, C, ad, D, E, F int32
	var ae, af, G, h, p, H, I, ag, J, K, L, ah, N, i, q, O int32
	var P, ai, Q, R, S, aj, T int32
	var U, V, W, X int64
	Y = m.G0
	d = Y - 16
	m.G0 = d
	Z = Fn1077(m, d+12, d+8)
	a = m.M
	if Z != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if r != 0 {
		goto g
	}
	T = 33778376
h:
	*(*int32)(unsafe.Add(a, _consts[104])) = T
	m.G0 = d + 16
	return
c:
	Fn1087(m, 71)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	s = r + 1
	if s == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	j = Fn931(m, t+16, 4)
	a = m.M
	if j == 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = base.I64_extend_i32_u(t)<<5 | 4
	b = j + 16
j:
	if b == 0 {
		goto a
	}
	U = base.I64_extend_i32_u(s) * base.I64_extend_i32_u(int32(4))
	if base.I32_wrap_i64(int64(uint64(U)>>32)) != 0 {
		goto k
	}
	e = base.I32_wrap_i64(U)
	k = Fn931(m, e+16, 4)
	a = m.M
	if k != 0 {
		goto l
	}
k:
	ab = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = 48
	c = ab
b:
	if c != 0 {
		goto m
	}
	if b == 0 {
		goto d
	}
	V = *(*int64)(unsafe.Add(a, uint32(b+-8)))
	A = int32(1) << (uint(base.I32_wrap_i64(V)) % 32)
	g = b - A
	o = int32(int64(base.I32_wrap_i64(int64(uint64(V)>>5))) + int64(A))
	if 32768 < uint32(o+4) {
		goto n
	}
	B = 32 - base.I32_clz(o+3)
	C = B & 65535 << 2
	ad = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(g+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(B)&65535)%64))+-4))) = ad
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[20]))) = g
a:
	Fn1087(m, 70)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	af = Fn1076(m, c, b)
	a = m.M
	if af == 0 {
		T = c
		goto h
	}
	if b == 0 {
		goto e
	}
	W = *(*int64)(unsafe.Add(a, uint32(b+-8)))
	G = int32(1) << (uint(base.I32_wrap_i64(W)) % 32)
	h = b - G
	p = int32(int64(base.I32_wrap_i64(int64(uint64(W)>>5))) + int64(G))
	if 32768 < uint32(p+4) {
		goto o
	}
	H = 32 - base.I32_clz(p+3)
	I = H & 65535 << 2
	ag = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(H)&65535)%64))+-4))) = ag
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[20]))) = h
p:
	if c == 0 {
		goto f
	}
	X = *(*int64)(unsafe.Add(a, uint32(c+-8)))
	N = int32(1) << (uint(base.I32_wrap_i64(X)) % 32)
	i = c - N
	q = int32(int64(base.I32_wrap_i64(int64(uint64(X)>>5))) + int64(N))
	if 32768 < uint32(q+4) {
		goto q
	}
	O = 32 - base.I32_clz(q+3)
	P = O & 65535 << 2
	ai = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(i+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(O)&65535)%64))+-4))) = ai
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[20]))) = i
r:
	goto c
i:
	aa = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = 48
	b = aa
	goto j
l:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = base.I64_extend_i32_u(e)<<5 | 4
	f = k + 16
	if e == 0 {
		c = f
		goto b
	}
	u = e & 7
	if u == 0 {
		y = f
		goto s
	}
	v = u
	l = f
t:
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(ac)
	w = l + 1
	x = v + -1
	if x != 0 {
		v = x
		l = w
		goto t
	}
	y = w
s:
	if uint32(e) < 8 {
		c = f
		goto b
	}
	n = y
u:
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	z = n + 8
	if z != f+e {
		n = z
		goto u
	}
	c = f
	goto b
d:
	goto a
n:
	D = 16
	E = 32 - base.I32_clz(int32(uint32(o+65543)>>(uint(D)%32))+-1)
	F = E & 65535 << 2
	ae = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(g+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(E)&65535)%64))<<(uint(D)%32)+-4))) = ae
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[19]))) = g
	goto d
e:
	goto p
o:
	J = 16
	K = 32 - base.I32_clz(int32(uint32(p+65543)>>(uint(J)%32))+-1)
	L = K & 65535 << 2
	ah = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(K)&65535)%64))<<(uint(J)%32)+-4))) = ah
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[19]))) = h
	goto e
f:
	goto r
q:
	Q = 16
	R = 32 - base.I32_clz(int32(uint32(q+65543)>>(uint(Q)%32))+-1)
	S = R & 65535 << 2
	aj = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(i+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(R)&65535)%64))<<(uint(Q)%32)+-4))) = aj
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[19]))) = i
	goto f
}
func Fn2488(m *base.Module, l0 int32) int32 {
	a := m.M
	var J, e, p, K, q, f, L, r, s, t, u, g, h, N, O, j int32
	var v, b, k, l, w, x, c, y, z, n, A, B, C, D, E, F int32
	var i, G, P, H, d int32
	var I, o int64
	J = *(*int32)(unsafe.Add(a, _consts[104]))
	if J != -1 {
		goto c
	}
	Fn2487(m)
	a = m.M
c:
	e = 0
d:
	p = e + 1
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0+e))))
	if K != 0 {
		e = p
		goto d
	}
	q = e + 0
	if p == 1 {
		o = 0
		goto e
	}
	f = 0
f:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0+f))))
	if L != 61 {
		goto g
	}
	s = f
	I = 4294967296
h:
	o = I | base.I64_extend_i32_u(s)
e:
	if o&4294967296 == 0 {
		goto i
	}
	t = base.I32_wrap_i64(o)
j:
	u = l0 + t
	if u == l0 {
		return 0
	}
	g = 0
	h = u - l0
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0+h))))
	if N != 0 {
		d = g
		goto a
	}
	O = 0
	j = *(*int32)(unsafe.Add(a, _consts[104]))
	if j == O {
		d = g
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if v == 0 {
		d = g
		goto a
	}
	b = v
	k = j + 4
k:
	if l0 != b {
		goto l
	}
	i = 0
b:
	if i != 0 {
		goto m
	}
	G = b + h
	P = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if P == 61 {
		goto n
	}
m:
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if H != 0 {
		b = H
		k = k + 4
		goto k
	}
	d = g
a:
	return d
o:
	s = 0
	I = 0
	goto h
g:
	r = f + 1
	if q != r {
		f = r
		goto f
	}
	goto o
i:
	t = q
	goto j
n:
	d = G + 1
	goto a
l:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if l == w {
		goto p
	}
	B = 0
	C = l
	D = w
q:
	if uint32(h) <= uint32(B) {
		F = 0
		goto r
	}
	if uint32(C) < uint32(D) {
		goto s
	}
	E = 1
t:
	F = E
r:
	i = F
	goto b
p:
	x = 1
	c = 0
	y = l
u:
	if y&255 != 0 {
		goto v
	}
	i = 0
	goto b
w:
	B = z
	C = n
	D = A
	goto q
v:
	if !(uint32(c) < uint32(h)) {
		i = 0
		goto b
	}
	z = c + 1
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0+x+c))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b+x+c))))
	if n == A {
		c = z
		y = n
		goto u
	}
	goto w
s:
	E = -1
	goto t
}
func Fn2490(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, o, p, i, u, q, v, r, d, w, x, j, y, c, z int32
	var s, e, A, t, B, f, b, g, h, C, k int32
	l = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if l != 0 {
		r = l
		goto c
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, uint32(l2)+60))
	*(*int32)(unsafe.Add(a, uint32(l2)+60)) = o + -1 | o
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	if p&8 == n {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = p | 32
	q = -1
e:
	if q != 0 {
		k = n
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	r = v
c:
	d = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if uint32(l1) <= uint32(r-d) {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, l2, l0, l1)
	a = m.M
	return x
a:
	return k
d:
	*(*int64)(unsafe.Add(a, uint32(l2)+4)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = i
	u = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = i + u
	q = 0
	goto e
f:
	j = 0
	y = *(*int32)(unsafe.Add(a, uint32(l2)+64))
	if y < j {
		f = l0
		b = l1
		g = d
		h = j
		goto b
	}
	if l1 == 0 {
		f = l0
		b = l1
		g = d
		h = j
		goto b
	}
	c = 0
g:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0+l1+c+-1))))
	if z == 10 {
		goto h
	}
	s = c + -1
	if l1+s != 0 {
		c = s
		goto g
	}
	f = l0
	b = l1
	g = d
	h = 0
b:
	if b == 0 {
		goto i
	}
	base.MemoryCopy(m, g, f, b)
i:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = C + b
	k = h + b
	goto a
h:
	e = l1 + c
	A = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	t = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, l2, l0, e)
	a = m.M
	if uint32(t) < uint32(e) {
		k = t
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	f = e + l0
	b = 0 - c
	g = B
	h = e
	goto b
}
func Fn2491(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, l, n, o, p, k, x, q, y, r, f, z, A, s, t, B int32
	var d, C, u, g, D, v, E, h, c, i, j, F, e, w, G int32
	b = l2 * l1
	l = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if l != 0 {
		r = l
		goto c
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, uint32(l3)+60))
	*(*int32)(unsafe.Add(a, uint32(l3)+60)) = o + -1 | o
	p = *(*int32)(unsafe.Add(a, uint32(l3)))
	if p&8 == n {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = p | 32
	q = -1
e:
	if q != 0 {
		e = n
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	r = y
c:
	f = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if uint32(b) <= uint32(r-f) {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, l3, l0, b)
	a = m.M
	e = A
a:
	if e != b {
		goto g
	}
	if l1 != 0 {
		goto h
	}
	w = 0
i:
	return w
d:
	*(*int64)(unsafe.Add(a, uint32(l3)+4)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = k
	x = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = k + x
	q = 0
	goto e
f:
	s = 0
	if b != 0 {
		goto j
	}
	h = l0
	c = b
	i = f
	j = s
b:
	if c == 0 {
		goto k
	}
	base.MemoryCopy(m, i, h, c)
k:
	F = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = F + c
	e = j + c
	goto a
j:
	t = 0
	B = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	if !(t <= B) {
		h = l0
		c = b
		i = f
		j = s
		goto b
	}
	d = t
l:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0+b+d+-1))))
	if C == 10 {
		goto m
	}
	u = d + -1
	if b+u != 0 {
		d = u
		goto l
	}
	h = l0
	c = b
	i = f
	j = 0
	goto b
m:
	g = b + d
	D = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	v = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, l3, l0, g)
	a = m.M
	if uint32(v) < uint32(g) {
		e = v
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	h = g + l0
	c = 0 - d
	i = E
	j = g
	goto b
g:
	G = base.I32_div_u_s(e, l1)
	return G
h:
	w = l2
	goto i
}
func Fn2502(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, h, e, q, i, j, c, r, k, s, l, f, g, d, t, n int32
	var u, o, v, p int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	j = q - i
	if uint32(e) < uint32(j) {
		c = e
	} else {
		c = j
	}
	if c == 0 {
		f = h
		g = e
	} else {
		if c == 0 {
		} else {
			base.MemoryCopy(m, h, i, c)
		}
		r = *(*int32)(unsafe.Add(a, uint32(b)))
		k = r + c
		*(*int32)(unsafe.Add(a, uint32(b))) = k
		s = *(*int32)(unsafe.Add(a, uint32(b)+4))
		l = s - c
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
		f = k
		g = l
	}
	if uint32(g) < uint32(l2) {
		d = g
	} else {
		d = l2
	}
	if d == 0 {
		o = f
	} else {
		if d == 0 {
		} else {
			base.MemoryCopy(m, f, l1, d)
		}
		t = *(*int32)(unsafe.Add(a, uint32(b)))
		n = t + d
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		u = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = u - d
		o = n
	}
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(v)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p
	return l2
}
func Fn2504(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, c, d, j, k, b, l, f, n, g, e, p, q, h, r, o int32
	i = *(*int32)(unsafe.Add(a, uint32(l3)+60))
	*(*int32)(unsafe.Add(a, uint32(l3)+60)) = i + -1 | i
	c = l2 * l1
	d = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d != j {
		goto b
	}
	l = l0
	f = c
c:
	if l1 != 0 {
		goto d
	}
	n = 0
e:
	if f == 0 {
		goto a
	}
	g = l
	e = f
f:
	p = Fn1689(m, l3)
	a = m.M
	if p != 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	h = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, l3, g, e)
	a = m.M
	if h != 0 {
		goto h
	}
g:
	r = base.I32_div_u_s(c-e, l1)
	return r
b:
	k = j - d
	if uint32(k) < uint32(c) {
		goto i
	}
	b = c
j:
	if b == 0 {
		goto k
	}
	base.MemoryCopy(m, l0, d, b)
k:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = d + b
	l = l0 + b
	f = c - b
	goto c
i:
	b = k
	goto j
d:
	n = l2
	goto e
a:
	return n
h:
	o = e - h
	if o != 0 {
		g = g + h
		e = o
		goto f
	}
	goto a
	goto a
}
func Fn2508(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, o, b, g, h, i, e, p, j, q, k, f, r, l, n, s int32
	var t, u, c int32
	d = l1
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(d)
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g != 0 {
		k = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = h + -1 | h
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i&8 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = i | 32
	j = -1
e:
	if j == 0 {
		goto f
	}
	c = -1
a:
	m.G0 = b + 16
	return c
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f == k {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	l = d & 255
	if r == l {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(d)
	c = l
	goto a
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = q
	goto b
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e
	p = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e + p
	j = 0
	goto e
c:
	n = 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, l0, b+15, n)
	a = m.M
	if t != n {
		c = -1
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	c = u
	goto a
}
func Fn2517(m *base.Module, l0 int32) int64 {
	a := m.M
	var f, g, h, i, j int64
	var b, q, k float64
	var r, l, n, c, s, t, u, d, v, e, o, p int32
	_ = r
	f = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	g = f + -1
	if 3 < uint64(g) {
		goto a
	}
	switch base.I32_wrap_i64(g) {
	default:
	case 1, 2:
		goto a
	case 3:
		goto d
	}
	h = *(*int64)(unsafe.Add(a, uint32(l0)))
	if 18444492273895866367 < uint64(h) {
		goto e
	}
	i = h
f:
	return i
b:
	return f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
a:
	q = *(*float64)(unsafe.Add(a, uint32(l0)))
	k = q
	goto b
d:
	b = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.F64_ge(b, float64(0)) == 0 {
		goto g
	}
	if base.F64_lt(b, float64(4.294967296e+09)) != 0 {
		k = b
		goto b
	}
g:
	if base.F64_ge(b, float64(2.251799813685248e+15)) == 0 {
		goto c
	}
	if base.F64_lt(b, float64(2.251804108652544e+15)) == 0 {
		goto c
	}
	p = base.I32_trunc_sat_f64_u(base.F64_add(b, float64(-2.251799813685248e+15)))
h:
	return base.I64_extend_i32_u(p) | -2212217395085312
e:
	i = 9221120237041090560
	goto f
c:
	r = 0
	l = 4
	n = int32(*(*uint16)(unsafe.Add(a, _consts[7])))
	c = *(*int32)(unsafe.Add(a, _consts[8]))
	s = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(s) <= uint32(c) {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = c + n
	t = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(t+int32(uint32(c)>>4)))) = uint8(l)
	d = c
j:
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	e = d + v
	j = base.I64_trunc_sat_f64_u(base.F64_abs(b))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(e))) = base.F64_lt(b, float64(0))
	if uint64(j) < 4294967296 {
		goto k
	}
	o = 2
l:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = o
	p = d
	goto h
i:
	u = Fn2540(m, n, l)
	a = m.M
	d = u
	goto j
k:
	o = 1
	goto l
}
func Fn2531(m *base.Module, l0 float64, l1 int32) float64 {
	a := m.M
	var E, b, F, c, r, j, f, G, s, d, k, H, t, I, u, v int32
	var w, J, g, x, K, L, N, O, l, P, Q, R, e, n, y, S int32
	var T, z, A, o, h, U, B, C, i, V, W int32
	var p, X int64
	var D, q float64
	_, _ = J, Q
	E = m.G0
	b = E - 64
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_trunc_sat_f64_s(base.F64_floor(base.F64_div(l0, float64(1000))))
	F = m.G0
	c = F - 1040
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, _consts[105]))
	if -1 < r {
		e = r
		goto a
	}
	j = 1
	f = Fn2488(m, 33561742)
	a = m.M
	G = 0
	*(*int32)(unsafe.Add(a, _consts[105])) = j
	if f == G {
		e = j
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if s == 0 {
		e = j
		goto a
	}
	if s != 58 {
		d = f
		goto d
	}
	d = f + 1
d:
	k = Fn2488(m, 33561745)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if H == 47 {
		goto e
	}
	t = 33561509
f:
	if k != 0 {
		goto g
	}
	v = 33561517
h:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	w = c + 16
	J = Fn2503(m, w, 1024, t, c)
	a = m.M
	g = Fn1687(m, w, 33561719)
	a = m.M
	if g == 0 {
		goto b
	}
	x = 4
	K = Fn2504(m, c+12, 1, x, g)
	a = m.M
	if K != x {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if L != 1718180436 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[105])) = 1
i:
	Q = Fn1706(m, g)
	a = m.M
	R = *(*int32)(unsafe.Add(a, _consts[105]))
	e = R
a:
	m.G0 = c + 1040
	if e == 0 {
		goto j
	}
	n = b + 8
	p = *(*int64)(unsafe.Add(a, uint32(b+56)))
	if uint64(p+-67908586878892801) < 18310926899920143615 {
		goto k
	}
	y = 0
	Fn2505(m, p, y, b+40, b+44, y, b+48)
	a = m.M
	X = int64(*(*int32)(unsafe.Add(a, uint32(n)+36)))
	S = Fn2506(m, p+X, n)
	a = m.M
	if -1 < S {
		z = n
		goto l
	}
k:
	T = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = 61
	z = T
l:
	if z != 0 {
		goto m
	}
j:
	D = float64(0)
	if l1 == 0 {
		q = D
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 4412501
	q = D
c:
	m.G0 = b + 64
	return q
m:
	if l1 == 0 {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if A != 0 {
		goto o
	}
	o = 33562135
p:
	h = 0
q:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(o+h))))
	if U != 0 {
		h = h + 1
		goto q
	}
	B = h + 0
	C = 31
	if uint32(B) < uint32(C) {
		goto r
	}
	i = C
s:
	if i == 0 {
		goto t
	}
	base.MemoryCopy(m, l1, o, i)
t:
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+i))) = uint8(V)
n:
	W = *(*int32)(unsafe.Add(a, uint32(b)+44))
	q = base.F64_mul(base.F64_convert_i32_s(W), float64(1000))
	goto c
e:
	t = 33561493
	goto f
g:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if I != 0 {
		goto u
	}
	u = 33561517
v:
	v = u
	goto h
u:
	u = k
	goto v
b:
	N = Fn911(m, d, 44)
	a = m.M
	if N != 0 {
		l = 0
		goto w
	}
	O = Fn911(m, d, 47)
	a = m.M
	l = base.B2i32(O == 0)
w:
	P = 0
	*(*int32)(unsafe.Add(a, _consts[105])) = l
	if g == P {
		e = l
		goto a
	}
	goto i
o:
	o = A
	goto p
r:
	i = B
	goto s
}
func Fn2534(m *base.Module, l0 float64, l1 int32) int32 {
	a := m.M
	var w, b, g, j, x, k, l, n, o, p, d, q, e, y, r, s int32
	var z, A, B, C, h, t, c, u, i, v, f, D int32
	var E float64
	w = m.G0
	b = w - 32
	m.G0 = b
	E = Fn2532(m, l0, b)
	a = m.M
	g = base.I32_trunc_sat_f64_s(base.F64_div(E, float64(60000)))
	if g < 0 {
		goto b
	}
	j = 43
c:
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(j)
	x = 10272
	*(*uint16)(unsafe.Add(a, uint32(l1)+5)) = uint16(x)
	k = g >> 31
	l = g ^ k - k
	n = 60
	o = base.I32_div_u_s(l, n)
	p = base.I32_rem_u_s(o, int32(100))
	d = 10
	q = base.I32_div_u_s(p, d)
	e = 48
	y = q | e
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(y)
	r = l - o*n
	s = base.I32_div_u_s(r&255, d)
	z = s | e
	*(*uint8)(unsafe.Add(a, uint32(l1)+3)) = uint8(z)
	A = p - q*d | e
	*(*uint8)(unsafe.Add(a, uint32(l1)+2)) = uint8(A)
	B = r - s*d | e
	*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(B)
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if C != 0 {
		goto d
	}
	h = 33561763
e:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if t != 0 {
		goto f
	}
	f = 7
a:
	D = 41
	*(*uint8)(unsafe.Add(a, uint32(l1+f))) = uint8(D)
	m.G0 = b + 32
	return f + 1
b:
	j = 45
	goto c
f:
	c = 7
	u = t
g:
	*(*uint8)(unsafe.Add(a, uint32(l1+c))) = uint8(u)
	i = c + 1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(h+c+-6))))
	if v == 0 {
		f = i
		goto a
	}
	if uint32(c) < 45 {
		c = i
		u = v
		goto g
	}
	f = i
	goto a
d:
	h = b
	goto e
}
func Fn2539(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var af, e, g, ag, ah, ai, q, aj, i, r, b, ak, al, am, C, D int32
	var E, an, ao, j, ap, aq, ar, as, F, k, s, c, at, au, av, G int32
	var H, I, aw, ax, ay, f, h, az, aA, aB, t, aC, l, u, d, aD int32
	var aE, aF, J, K, L, aG, aH, n, aI, aJ, aK, aL, v int32
	var aM, aN, N, w, aO, aP, O, P, x, Q, y, R, S, o, T, U int64
	var V, aQ, aR, aS, W, z, aT, aU, X, Y, A, Z, B, aa, ab, p int64
	var ac, ad, ae, aV int64
	_, _, _, _, _, _ = ah, ap, as, aA, aI, aL
	if uint32(l0) < 8193 {
		goto f
	}
	af = m.G0
	e = af - 32
	m.G0 = e
	g = l0
d:
	ag = *(*int32)(unsafe.Add(a, _consts[2]))
	if ag != 0 {
		goto g
	}
	Fn2542(m)
	a = m.M
	goto d
f:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l0+7)>>3))+uint32(_consts[64]))))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[7]))))
	s = F * 12
	c = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[8])))
	at = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[9])))
	if uint32(at) <= uint32(c) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[8]))) = c + k
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[10]))
	if l1 == 250 {
		goto i
	}
	G = au
j:
	if uint32(l1) < 196 {
		goto k
	}
	H = G
l:
	if l1 != 0 {
		goto m
	}
	I = -2
n:
	*(*uint8)(unsafe.Add(a, uint32(av+int32(uint32(c)>>4)))) = uint8(I)
	if l1 != 0 {
		v = c
		goto c
	}
	if k == 0 {
		v = c
		goto c
	}
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, ax+c, aw, k)
	return c
o:
	return j
p:
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = aq
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	aQ = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(aQ) >> 20)
	ar = *(*int32)(unsafe.Add(a, _consts[79]))
	as = Fn2512(m, ar, 33561962, e)
	a = m.M
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = e + 32
	goto o
q:
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[8]))) = b + i
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[10]))
	if l1 == 250 {
		goto r
	}
	C = al
s:
	if uint32(l1) < 196 {
		goto t
	}
	D = C
u:
	if l1 != 0 {
		goto v
	}
	E = -2
w:
	*(*uint8)(unsafe.Add(a, uint32(am+int32(uint32(b)>>4)))) = uint8(E)
	if l1 != 0 {
		j = b
		goto a
	}
	if i == 0 {
		j = b
		goto a
	}
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, ao+b, an, i)
	j = b
	goto a
g:
	ah = 0
	aM = *(*int64)(unsafe.Add(a, _consts[80]))
	aN = *(*int64)(unsafe.Add(a, _consts[81]))
	N = aM + aN
	w = int64(*(*uint32)(unsafe.Add(a, _consts[82])))
	aO = *(*int64)(unsafe.Add(a, _consts[83]))
	if aO < 51 {
		y = w
		goto x
	}
	aP = *(*int64)(unsafe.Add(a, _consts[84]))
	O = aP << 1
	P = 134217728
	if O < P {
		goto y
	}
	x = P
z:
	if w < x {
		goto A
	}
	Q = w
B:
	y = Q
x:
	R = 134217728
	S = int64(*(*uint32)(unsafe.Add(a, _consts[44])))
	if uint64(S) < uint64(R) {
		goto C
	}
	o = 0
D:
	T = 1048576
	if uint64(T) < uint64(o) {
		goto E
	}
	U = T
F:
	if uint64(o) < uint64(y) {
		goto G
	}
	V = y
H:
	if N < V {
		goto I
	}
	*(*int64)(unsafe.Add(a, _consts[80])) = 0
	Fn2561(m, N)
	a = m.M
I:
	if uint32(g) < 8193 {
		goto J
	}
	ai = Fn2562(m, g, l1)
	a = m.M
	j = ai
	goto a
y:
	x = O
	goto z
A:
	Q = x
	goto B
C:
	o = int64(uint64(R-S) >> 2)
	goto D
E:
	U = o
	goto F
G:
	V = U
	goto H
J:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+7)>>3))+uint32(_consts[64]))))
	aj = Fn2560(m, q)
	a = m.M
	if aj == 0 {
		goto p
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[7]))))
	r = q * 12
	b = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[8])))
	ak = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[9])))
	if uint32(ak) <= uint32(b) {
		g = i
		goto d
	}
	goto q
r:
	C = l1
	goto s
t:
	D = l1
	goto u
v:
	E = D
	goto w
c:
	return v
h:
	ay = m.G0
	f = ay - 32
	m.G0 = f
	h = k
e:
	az = *(*int32)(unsafe.Add(a, _consts[2]))
	if az != 0 {
		goto K
	}
	Fn2542(m)
	a = m.M
	goto e
i:
	G = l1
	goto j
k:
	H = l1
	goto l
m:
	I = H
	goto n
L:
	v = n
	goto c
M:
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = aJ
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	aV = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(aV) >> 20)
	aK = *(*int32)(unsafe.Add(a, _consts[79]))
	aL = Fn2512(m, aK, 33561962, f)
	a = m.M
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = f + 32
	goto L
N:
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[8]))) = d + l
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[10]))
	if l1 == 250 {
		goto O
	}
	J = aE
P:
	if uint32(l1) < 196 {
		goto Q
	}
	K = J
R:
	if l1 != 0 {
		goto S
	}
	L = -2
T:
	*(*uint8)(unsafe.Add(a, uint32(aF+int32(uint32(d)>>4)))) = uint8(L)
	if l1 != 0 {
		n = d
		goto b
	}
	if l == 0 {
		n = d
		goto b
	}
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, aH+d, aG, l)
	n = d
	goto b
K:
	aA = 0
	aR = *(*int64)(unsafe.Add(a, _consts[80]))
	aS = *(*int64)(unsafe.Add(a, _consts[81]))
	W = aR + aS
	z = int64(*(*uint32)(unsafe.Add(a, _consts[82])))
	aT = *(*int64)(unsafe.Add(a, _consts[83]))
	if aT < 51 {
		B = z
		goto U
	}
	aU = *(*int64)(unsafe.Add(a, _consts[84]))
	X = aU << 1
	Y = 134217728
	if X < Y {
		goto V
	}
	A = Y
W:
	if z < A {
		goto X
	}
	Z = z
Y:
	B = Z
U:
	aa = 134217728
	ab = int64(*(*uint32)(unsafe.Add(a, _consts[44])))
	if uint64(ab) < uint64(aa) {
		goto Z
	}
	p = 0
aa:
	ac = 1048576
	if uint64(ac) < uint64(p) {
		goto ab
	}
	ad = ac
ac:
	if uint64(p) < uint64(B) {
		goto ad
	}
	ae = B
ae:
	if W < ae {
		goto af
	}
	*(*int64)(unsafe.Add(a, _consts[80])) = 0
	Fn2561(m, W)
	a = m.M
af:
	if uint32(h) < 8193 {
		goto ag
	}
	aB = Fn2562(m, h, l1)
	a = m.M
	n = aB
	goto b
V:
	A = X
	goto W
X:
	Z = A
	goto Y
Z:
	p = int64(uint64(aa-ab) >> 2)
	goto aa
ab:
	ad = p
	goto ac
ad:
	ae = ad
	goto ae
ag:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+7)>>3))+uint32(_consts[64]))))
	aC = Fn2560(m, t)
	a = m.M
	if aC == 0 {
		goto M
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[7]))))
	u = t * 12
	d = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[8])))
	aD = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[9])))
	if uint32(aD) <= uint32(d) {
		h = l
		goto e
	}
	goto N
O:
	J = l1
	goto P
Q:
	K = l1
	goto R
S:
	L = K
	goto T
}
func Fn2550(m *base.Module, l0 float64, l1 int32) {
	a := m.M
	var h, c, g, i, d, e, b, j, k, l, f int32
	var n float64
	_ = i
	h = *(*int32)(unsafe.Add(a, _consts[106]))
	if h == 0 {
		Fn2553(m, l0, l1)
		a = m.M
		return
	}
	c = base.I32_trunc_sat_f64_s(l0)
	if c != 0 {
		goto b
	}
	if l1 != 4 {
		goto a
	}
b:
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	if l1&-129 != 67 {
		goto c
	}
	if uint32(c) < uint32(g) {
		goto a
	}
c:
	if c < 1 {
		goto d
	}
	if !(uint32(c) < uint32(g)) {
	}
d:
	i = 0
	d = *(*int32)(unsafe.Add(a, _consts[48]))
	e = *(*int32)(unsafe.Add(a, _consts[47]))
	if e != 16 {
		goto e
	}
	b = d << 4
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = j
	k = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = l1
	n = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = l0
	*(*int32)(unsafe.Add(a, _consts[48])) = (d + 1) & 15
	Fn2553(m, n, k)
	a = m.M
	return
a:
	return
e:
	l = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = e + 1
	f = (d + e) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[107]))) = l
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[50]))) = l1
	*(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[49]))) = l0
	goto a
}
func Fn2551(m *base.Module) {
	a := m.M
	var w, c, x, h, i, y, b, j, z, A, f, B, C, D, E, F int32
	var k, G, H, l, I, e, g, J, n, o, p, K, q, L, r, N int32
	var O, P, s, Q, t, u, R int32
	var d, S, v int64
	var T, U float64
	_, _, _ = B, K, Q
	w = m.G0
	c = w - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	x = *(*int32)(unsafe.Add(a, _consts[108]))
	if uint32(x) <= uint32(c+8) {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[108])) = c + 8
d:
	h = *(*int32)(unsafe.Add(a, _consts[85]))
	if h < 1 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, _consts[87]))
	Fn2605(m, i, i+h*164)
	a = m.M
e:
	y = m.G0
	b = y - 16
	m.G0 = b
	d = *(*int64)(unsafe.Add(a, _consts[109]))
	if uint64(d) < 18444492273895866368 {
		goto b
	}
	if d&4398046511104 == 0 {
		goto f
	}
	Fn2519(m, b, d)
	a = m.M
	S = *(*int64)(unsafe.Add(a, uint32(b)+8))
	v = S
g:
	j = base.I32_wrap_i64(v)
	if uint32(j) < 3 {
		goto b
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)))
	Fn2550(m, T, j)
	a = m.M
b:
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[110]))
	if A == z {
		goto h
	}
	f = 0
i:
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[111]))
	D = *(*int32)(unsafe.Add(a, _consts[112]))
	E = *(*int32)(unsafe.Add(a, _consts[113]))
	F = *(*int32)(unsafe.Add(a, uint32(C+(D+-1)&(f+E)<<2)))
	Fn2580(m, F)
	a = m.M
	k = f + 1
	G = *(*int32)(unsafe.Add(a, _consts[110]))
	if uint32(k) < uint32(G) {
		f = k
		goto i
	}
h:
	m.G0 = b + 16
	H = 0
	l = *(*int32)(unsafe.Add(a, _consts[114]))
	if l == H {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	e = l
j:
	g = *(*int32)(unsafe.Add(a, uint32(e)+116))
	if g == 0 {
		n = e
		goto k
	}
	J = Fn2573(m, g)
	a = m.M
	if J == 0 {
		goto l
	}
	n = I + g
k:
	Fn2658(m, n)
	a = m.M
l:
	o = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if o != 0 {
		e = o
		goto j
	}
a:
	p = *(*int32)(unsafe.Add(a, _consts[45]))
	if p < 1 {
		goto m
	}
	K = 0
	q = p + -1
	*(*int32)(unsafe.Add(a, _consts[45])) = q
	L = *(*int32)(unsafe.Add(a, _consts[46]))
	r = L + q<<3
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	O = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Fn2552(m, N, O)
	a = m.M
	goto a
f:
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	v = int64(uint64(d)>>43) & 255
	goto g
c:
	m.G0 = c + 16
	return
m:
	P = 0
	s = *(*int32)(unsafe.Add(a, _consts[47]))
	if s == P {
		goto c
	}
	Q = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = s + -1
	t = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = (t + 1) & 15
	u = t << 4
	U = *(*float64)(unsafe.Add(a, uint32(u)+uint32(_consts[49])))
	R = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[50])))
	Fn2553(m, U, R)
	a = m.M
	goto a
	goto c
}
func Fn2558(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, h, s, t, c, i, j, k, e, u, v, b, l, n, f, o int32
	var p, d int32
	var w, q, x, y, r int64
	g = int32(uint32(l0) >> 4)
	h = l1 << 1
	if 23 < uint32(l1+-32) {
		goto b
	}
	if uint32(l3) <= uint32(l2) {
		d = l2
		goto a
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(h)+uint32(_consts[7]))))
	t = *(*int32)(unsafe.Add(a, _consts[4]))
	c = l2
c:
	i = g + c
	j = 1
	k = int32(uint32(i) >> (uint(j) % 32))
	w = *(*int64)(unsafe.Add(a, uint32(t+k&2147483392+k&224)))
	if base.I32_wrap_i64(int64(uint64(w)>>(uint(base.I64_extend_i32_u(i))%64)))&j == l4 {
		d = c
		goto a
	}
	e = c + int32(uint32(s)>>4)
	if uint32(e) < uint32(l3) {
		c = e
		goto c
	}
	d = e
a:
	return d
b:
	if !(uint32(l2) < uint32(l3)) {
		return l3
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(h)+uint32(_consts[115]))))
	if l4 != 0 {
		goto d
	}
	q = -1
e:
	v = *(*int32)(unsafe.Add(a, _consts[4]))
	b = l2 & -64
	l = l2
f:
	x = *(*int64)(unsafe.Add(a, uint32(u<<3+33762592+int32(uint32(b)>>3))))
	n = int32(uint32(g+b) >> 1)
	y = *(*int64)(unsafe.Add(a, uint32(v+n&2147483392+n&224)))
	r = x & (int64(-1) << (uint(base.I64_extend_i32_u(l)) % 64)) & (y ^ q)
	if r != 0 {
		goto g
	}
	f = b + 64
	if uint32(f) < uint32(l3) {
		b = f
		l = f
		goto f
	}
	return l3
d:
	q = 0
	goto e
g:
	o = base.I32_wrap_i64(base.I64_ctz(r)) + b
	if uint32(o) < uint32(l3) {
		goto h
	}
	p = l3
i:
	d = p
	goto a
h:
	p = o
	goto i
}
func Fn2564(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, k, e, l, f, g, n, o, p, h, i, q, c, r, s, t int32
	var d, u, v, j, w, x int32
	var y, z int64
	b = l1
	if l0 == 0 {
		goto a
	}
	k = 0
	e = *(*int32)(unsafe.Add(a, _consts[2]))
	if e == k {
		goto a
	}
	if uint32(l0) < uint32(e) {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	f = int32(uint32(l0) >> 5)
	g = l + f&134217472 + f&224
	y = *(*int64)(unsafe.Add(a, uint32(g)))
	z = *(*int64)(unsafe.Add(a, uint32(g)+16))
	if y&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l0)>>4)))%64))&(z^-1) == 0 {
		goto d
	}
c:
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(n+int32(uint32(l0)>>9)))) = uint8(o)
d:
	if b < 1 {
		goto a
	}
	if uint32(b+-196) < 52 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	h = p + int32(uint32(l0)>>4)
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if i == b&255 {
		goto a
	}
	if i == 246 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[116]))
	c = int32(uint32(l0) >> 13)
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q+c))))
	switch r + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
a:
	return
b:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(b)
	goto a
f:
	if l0&8191 != 0 {
		goto a
	}
	goto b
e:
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[117]))
	d = t + c*12
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if u&8 == s {
		j = c
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	j = v
g:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	x = base.I32_rem_u_s(l0-j<<13, w)
	if x == 0 {
		goto b
	}
	goto a
	goto a
}
func Fn2566(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, c, k, d, l, n, o, e, p, q, h, r, s, t, u, v int32
	var w, b, x, f, y, z, A, g, B, C, i, D, E, F, G int32
	_ = t
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[2]))
	if c == j {
		goto a
	}
	if l1 < 1 {
		b = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[116]))
	d = int32(uint32(l1) >> 13)
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k+d))))
	switch l + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
		b = c
	}
b:
	if uint32(l0) < uint32(b) {
		goto a
	}
	if l0 < 1 {
		goto a
	}
	if b == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, _consts[116]))
	f = int32(uint32(l0) >> 13)
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x+f))))
	switch y + -1 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
a:
	return
c:
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[10]))
	v = 250
	*(*uint8)(unsafe.Add(a, uint32(u+int32(uint32(l1)>>4)))) = uint8(v)
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	b = w
	goto b
f:
	if l1&8191 != 0 {
		b = c
		goto b
	}
	goto c
e:
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[117]))
	e = o + d*12
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if p&8 == n {
		h = d
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	h = q
i:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	s = base.I32_rem_u_s(l1-h<<13, r)
	if s == 0 {
		goto c
	}
	b = c
	goto b
d:
	F = *(*int32)(unsafe.Add(a, _consts[10]))
	G = 254
	*(*uint8)(unsafe.Add(a, uint32(F+int32(uint32(l0)>>4)))) = uint8(G)
	goto a
h:
	if l0&8191 != 0 {
		goto a
	}
	goto d
g:
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[117]))
	g = A + f*12
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if B&8 == z {
		i = f
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)+8))
	i = C
j:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	E = base.I32_rem_u_s(l0-i<<13, D)
	if E == 0 {
		goto d
	}
	goto a
	goto a
}
func Fn2569(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, g, h, c, n, o, i, d, p, e, q, r, s, t, u, f int32
	var j, b int32
	var v, k, w int64
	l = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = g + l0
	c = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if c < 1 {
		b = l
		goto a
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	i = int32(uint32(c) >> 5)
	v = *(*int64)(unsafe.Add(a, uint32(o+i&67108608+i&224)))
	if int64(uint64(v)>>(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&1 == 0 {
		b = n
		goto a
	}
	d = 0
	p = *(*int32)(unsafe.Add(a, _consts[116]))
	e = int32(uint32(c) >> 13)
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p+e))))
	switch q + -1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
		b = d
	}
a:
	return b
b:
	if uint32(f) < 80 {
		b = d
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(g+c)+19)))
	if j&224 != 160 {
		b = d
		goto a
	}
	k = base.I64_extend_i32_u(j & 31)
	w = int64(*(*uint32)(unsafe.Add(a, uint32(h))))
	b = base.B2i32(uint64(w) <= uint64(int64(1)<<(uint(k)%64))) & base.B2i32(uint64(int64(20)<<(uint(k)%64)) <= uint64(base.I64_extend_i32_u(f)))
	goto a
d:
	t = *(*int32)(unsafe.Add(a, _consts[117]))
	u = *(*int32)(unsafe.Add(a, uint32(t+e*12)+8))
	f = u << 13
	goto b
c:
	r = *(*int32)(unsafe.Add(a, _consts[117]))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(r+e*12))))
	f = s
	goto b
}
func Fn2575(m *base.Module) {
	a := m.M
	var O, e, f, g, c, j, P, d, p, q, k, Q, r, s, t, l int32
	var u, b, R, v, n, w, x, y, z, A, B, C, D, h, o, E int32
	var F, S, G, H, I, T int32
	var J, i, K, L, U, V, N int64
	_ = O
	O = 0
	e = *(*int32)(unsafe.Add(a, _consts[118]))
	f = *(*int32)(unsafe.Add(a, _consts[119]))
	if f != 0 {
		goto d
	}
	g = 1024
e:
	J = base.I64_extend_i32_u(g) * base.I64_extend_i32_u(int32(8))
	if base.I32_wrap_i64(int64(uint64(J)>>32)) != 0 {
		goto f
	}
	c = base.I32_wrap_i64(J)
	j = Fn931(m, c+16, 4)
	a = m.M
	if j != 0 {
		goto g
	}
f:
	P = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = 48
	b = P
a:
	if b == 0 {
		goto h
	}
	R = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = g
	*(*int32)(unsafe.Add(a, _consts[118])) = b
	if e == R {
		goto b
	}
	if f < 1 {
		goto i
	}
	v = g + -1
	n = 0
j:
	i = *(*int64)(unsafe.Add(a, uint32(e+n<<3)))
	if i == 0 {
		goto k
	}
	K = 33
	L = (int64(uint64(i)>>(uint(K)%64)) ^ i) * -49064778989728563
	w = v & base.I32_wrap_i64(int64(uint64(L)>>(uint(K)%64))^L)
	x = b + w<<3
	U = *(*int64)(unsafe.Add(a, uint32(x)))
	if U == 0 {
		B = x
		goto l
	}
	y = w
m:
	z = (y + 1) & v
	A = b + z<<3
	V = *(*int64)(unsafe.Add(a, uint32(A)))
	if V != 0 {
		y = z
		goto m
	}
	B = A
l:
	*(*int64)(unsafe.Add(a, uint32(B))) = i
k:
	C = n + 1
	if C != f {
		n = C
		goto j
	}
i:
	if e == 0 {
		goto c
	}
	N = *(*int64)(unsafe.Add(a, uint32(e+-8)))
	D = int32(1) << (uint(base.I32_wrap_i64(N)) % 32)
	h = e - D
	o = int32(int64(base.I32_wrap_i64(int64(uint64(N)>>5))) + int64(D))
	if 32768 < uint32(o+4) {
		goto n
	}
	E = 32 - base.I32_clz(o+3)
	F = E & 65535 << 2
	S = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(E)&65535)%64))+-4))) = S
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[20]))) = h
b:
	return
h:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	g = f << 1
	goto e
g:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = base.I64_extend_i32_u(c)<<5 | 4
	d = j + 16
	if c == 0 {
		b = d
		goto a
	}
	p = c & 7
	if p == 0 {
		t = d
		goto o
	}
	q = p
	k = d
p:
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(Q)
	r = k + 1
	s = q + -1
	if s != 0 {
		q = s
		k = r
		goto p
	}
	t = r
o:
	if uint32(c) < 8 {
		b = d
		goto a
	}
	l = t
q:
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	u = l + 8
	if u != d+c {
		l = u
		goto q
	}
	b = d
	goto a
c:
	goto b
n:
	G = 16
	H = 32 - base.I32_clz(int32(uint32(o+65543)>>(uint(G)%32))+-1)
	I = H & 65535 << 2
	T = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(H)&65535)%64))<<(uint(G)%32)+-4))) = T
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[19]))) = h
	goto c
}
func Fn2582(m *base.Module) {
	a := m.M
	var z, c, d, A, h, s, B, k, l, e, C, D, E, n, F, G int32
	var o, H, I, J, K, b, t, u, p, i, L, N, O, P, Q, R int32
	var S, q, T, U, V, r, W, X, v, Y, Z, aa, ab, w, ac int32
	var f, ad, x, ae, g, af, ag, y int64
	var j, ah float64
	_, _ = B, H
	z = m.G0
	c = z - 16
	m.G0 = c
	f = *(*int64)(unsafe.Add(a, _consts[109]))
	if uint64(f) < 18444492273895866368 {
		goto b
	}
	if f&4398046511104 == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(c))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	ad = *(*int64)(unsafe.Add(a, uint32(c)+8))
	x = ad
h:
	d = base.I32_wrap_i64(x)
	if uint32(d) < 3 {
		goto b
	}
	j = *(*float64)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, _consts[106]))
	if A != 0 {
		goto i
	}
	Fn2553(m, j, d)
	a = m.M
b:
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[110]))
	if G == F {
		goto j
	}
	o = 0
k:
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[111]))
	J = *(*int32)(unsafe.Add(a, _consts[112]))
	K = *(*int32)(unsafe.Add(a, _consts[113]))
	b = *(*int32)(unsafe.Add(a, uint32(I+(J+-1)&(o+K)<<2)))
	if b < 1 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[4]))
	u = int32(uint32(b) >> 5)
	ae = *(*int64)(unsafe.Add(a, uint32(t+u&67108608+u&224)))
	p = int32(uint32(b) >> 4)
	g = int64(1) << (uint(base.I64_extend_i32_u(p)) % 64)
	if ae&g == 0 {
		goto c
	}
	i = t + int32(uint32(b)>>8)&8388604<<3
	af = *(*int64)(unsafe.Add(a, uint32(i)))
	if af&g == 0 {
		goto d
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[120]))
	if N == L {
		goto l
	}
	ag = *(*int64)(unsafe.Add(a, uint32(i)+16))
	if ag&g == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[121])) = 1
l:
	y = *(*int64)(unsafe.Add(a, uint32(i)+8))
	if y&g != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = y | g
m:
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[2]))
	if R == Q {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, _consts[116]))
	q = int32(uint32(b) >> 13)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S+q))))
	switch T + -1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
a:
	Fn2581(m, b)
	a = m.M
c:
	w = o + 1
	ac = *(*int32)(unsafe.Add(a, _consts[110]))
	if uint32(w) < uint32(ac) {
		o = w
		goto k
	}
j:
	m.G0 = c + 16
	return
g:
	*(*float64)(unsafe.Add(a, uint32(c))) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	x = int64(uint64(f)>>43) & 255
	goto h
i:
	h = base.I32_trunc_sat_f64_s(j)
	if h != 0 {
		goto p
	}
	if d != 4 {
		goto e
	}
p:
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	if d&-129 != 67 {
		goto q
	}
	if uint32(h) < uint32(s) {
		goto e
	}
q:
	if h < 1 {
		goto r
	}
	if !(uint32(h) < uint32(s)) {
	}
r:
	B = 0
	k = *(*int32)(unsafe.Add(a, _consts[48]))
	l = *(*int32)(unsafe.Add(a, _consts[47]))
	if l != 16 {
		goto s
	}
	e = k << 4
	C = 0
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[107]))) = C
	D = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[50]))) = d
	ah = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[49]))) = j
	*(*int32)(unsafe.Add(a, _consts[48])) = (k + 1) & 15
	Fn2553(m, ah, D)
	a = m.M
	goto b
e:
	goto b
s:
	E = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = l + 1
	n = (k + l) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[107]))) = E
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[50]))) = d
	*(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[49]))) = j
	goto e
d:
	O = *(*int32)(unsafe.Add(a, _consts[10]))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O+p))))
	if P == 248 {
		goto c
	}
	goto m
f:
	aa = *(*int32)(unsafe.Add(a, _consts[10]))
	ab = 248
	*(*uint8)(unsafe.Add(a, uint32(aa+p))) = uint8(ab)
	goto a
o:
	if b&8191 != 0 {
		goto a
	}
	goto f
n:
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[117]))
	r = V + q*12
	W = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	if W&8 == U {
		v = q
		goto t
	}
	X = *(*int32)(unsafe.Add(a, uint32(r)+8))
	v = X
t:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	Z = base.I32_rem_u_s(b-v<<13, Y)
	if Z == 0 {
		goto f
	}
	goto a
	goto a
}
func Fn2586(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, I, R, q, J, K, S, b, T, j, L, U, r, s, d, V int32
	var W, X, t, Y, u, e, Z, N, O, v, aa, w, ab, ac, x, y int32
	var f, ad, ae, af, z, A, ag, B, ah, ai, C, D, g, aj, ak, al int32
	var E, c, am, k, P, an, F, G, h, ao, ap, aq, H, Q int32
	var l, ar, n, as, o, at, p, au float64
	_, _, _, _, _ = R, U, ac, ai, an
	if uint32(l2) <= uint32(l1) {
		goto h
	}
	i = l0 + l1*20
	I = l2 - l1
i:
	R = 0
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	J = q + i
	K = *(*int32)(unsafe.Add(a, uint32(J+4)))
	S = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(K) < uint32(S) {
		u = q
		goto e
	}
	b = int32(*(*uint8)(unsafe.Add(a, uint32(J+18))))
	if uint32(b) < 3 {
		u = q
		goto e
	}
	l = base.F64_convert_i32_u(K)
	T = *(*int32)(unsafe.Add(a, _consts[106]))
	if T != 0 {
		goto j
	}
	Fn2553(m, l, b)
	a = m.M
f:
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	u = Y
e:
	e = u + i
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	if Z&1 == 0 {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(e+12)))
	O = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if O == 0 {
		goto b
	}
	n = base.F64_convert_i32_u(O)
	v = 6
	aa = *(*int32)(unsafe.Add(a, _consts[106]))
	if aa != 0 {
		goto l
	}
	Fn2553(m, n, v)
	a = m.M
b:
	if N == 0 {
		goto a
	}
	o = base.F64_convert_i32_u(N)
	A = 6
	ag = *(*int32)(unsafe.Add(a, _consts[106]))
	if ag != 0 {
		goto m
	}
	Fn2553(m, o, A)
	a = m.M
a:
	Q = I + -1
	if Q != 0 {
		i = i + 20
		I = Q
		goto i
	}
h:
	return
j:
	j = base.I32_trunc_sat_f64_s(l)
	if j != 0 {
		goto n
	}
	if b != 4 {
		goto c
	}
n:
	L = *(*int32)(unsafe.Add(a, _consts[2]))
	if b&-129 != 67 {
		goto o
	}
	if uint32(j) < uint32(L) {
		goto c
	}
o:
	if j < 1 {
		goto p
	}
	if !(uint32(j) < uint32(L)) {
	}
p:
	U = 0
	r = *(*int32)(unsafe.Add(a, _consts[48]))
	s = *(*int32)(unsafe.Add(a, _consts[47]))
	if s != 16 {
		goto q
	}
	d = r << 4
	V = 0
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[107]))) = V
	W = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[50]))) = b
	ar = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[49]))) = l
	*(*int32)(unsafe.Add(a, _consts[48])) = (r + 1) & 15
	Fn2553(m, ar, W)
	a = m.M
	goto f
c:
	goto f
q:
	X = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = s + 1
	t = (r + s) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[107]))) = X
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[50]))) = b
	*(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[49]))) = l
	goto c
k:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(e+17))))
	if uint32(c) < 3 {
		goto a
	}
	p = *(*float64)(unsafe.Add(a, uint32(e+8)))
	am = *(*int32)(unsafe.Add(a, _consts[106]))
	if am != 0 {
		goto r
	}
	Fn2553(m, p, c)
	a = m.M
g:
	goto a
l:
	w = base.I32_trunc_sat_f64_s(n)
	if w != 0 {
		goto s
	}
t:
	goto b
s:
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	if w < 1 {
		goto u
	}
	if !(uint32(w) < uint32(ab)) {
	}
u:
	ac = 0
	x = *(*int32)(unsafe.Add(a, _consts[48]))
	y = *(*int32)(unsafe.Add(a, _consts[47]))
	if y == 16 {
		f = x << 4
		ad = 0
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[107]))) = ad
		ae = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[50])))
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[50]))) = v
		as = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[49])))
		*(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[49]))) = n
		*(*int32)(unsafe.Add(a, _consts[48])) = (x + 1) & 15
		Fn2553(m, as, ae)
		a = m.M
		goto b
	}
	af = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = y + 1
	z = (x + y) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[107]))) = af
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[50]))) = v
	*(*float64)(unsafe.Add(a, uint32(z)+uint32(_consts[49]))) = n
	goto t
m:
	B = base.I32_trunc_sat_f64_s(o)
	if B != 0 {
		goto v
	}
w:
	goto a
v:
	ah = *(*int32)(unsafe.Add(a, _consts[2]))
	if B < 1 {
		goto x
	}
	if !(uint32(B) < uint32(ah)) {
	}
x:
	ai = 0
	C = *(*int32)(unsafe.Add(a, _consts[48]))
	D = *(*int32)(unsafe.Add(a, _consts[47]))
	if D == 16 {
		g = C << 4
		aj = 0
		*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[107]))) = aj
		ak = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[50])))
		*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[50]))) = A
		at = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[49])))
		*(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[49]))) = o
		*(*int32)(unsafe.Add(a, _consts[48])) = (C + 1) & 15
		Fn2553(m, at, ak)
		a = m.M
		goto a
	}
	al = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = D + 1
	E = (C + D) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[107]))) = al
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[50]))) = A
	*(*float64)(unsafe.Add(a, uint32(E)+uint32(_consts[49]))) = o
	goto w
r:
	k = base.I32_trunc_sat_f64_s(p)
	if k != 0 {
		goto y
	}
	if c != 4 {
		goto d
	}
y:
	P = *(*int32)(unsafe.Add(a, _consts[2]))
	if c&-129 != 67 {
		goto z
	}
	if uint32(k) < uint32(P) {
		goto d
	}
z:
	if k < 1 {
		goto A
	}
	if !(uint32(k) < uint32(P)) {
	}
A:
	an = 0
	F = *(*int32)(unsafe.Add(a, _consts[48]))
	G = *(*int32)(unsafe.Add(a, _consts[47]))
	if G != 16 {
		goto B
	}
	h = F << 4
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[107]))) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[50]))) = c
	au = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[49]))) = p
	*(*int32)(unsafe.Add(a, _consts[48])) = (F + 1) & 15
	Fn2553(m, au, ap)
	a = m.M
	goto g
d:
	goto g
B:
	aq = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = G + 1
	H = (F + G) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[107]))) = aq
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[50]))) = c
	*(*float64)(unsafe.Add(a, uint32(H)+uint32(_consts[49]))) = p
	goto d
}
func Fn2593(m *base.Module, l0 int32) {
	a := m.M
	var b, K, B, L, N, O, n, P, f, C, Q, o, p, c, R, S int32
	var T, q, U, V, W, r, X, g, D, Y, s, t, d, Z, aa, ab int32
	var u, E, F, v, ac, h, ad, ae, G, w, af, x, ag, ah, y, z int32
	var e, ai, aj, ak, A, al, H, I int32
	var am, an, i, ao, J int64
	var j, ap, k, aq, l, ar float64
	_, _, _, _, _ = L, Q, U, Y, ah
	if l0 < 1 {
		goto b
	}
	b = l0
h:
	K = *(*int32)(unsafe.Add(a, _consts[4]))
	B = int32(uint32(b) >> 5)
	am = *(*int64)(unsafe.Add(a, uint32(K+B&67108608+B&224)))
	if int64(uint64(am)>>(uint(base.I64_extend_i32_u(int32(uint32(b)>>4)))%64))&1 == 0 {
		goto b
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	O = *(*int32)(unsafe.Add(a, uint32(N+b)+4))
	j = base.F64_convert_i32_u(O)
	n = 195
	P = *(*int32)(unsafe.Add(a, _consts[106]))
	if P != 0 {
		goto i
	}
	Fn2553(m, j, n)
	a = m.M
c:
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	W = *(*int32)(unsafe.Add(a, uint32(V+b)+8))
	k = base.F64_convert_i32_u(W)
	r = 195
	X = *(*int32)(unsafe.Add(a, _consts[106]))
	if X != 0 {
		goto j
	}
	Fn2553(m, k, r)
	a = m.M
d:
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	F = E + b
	v = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if v < 1 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, _consts[4]))
	h = ac + int32(uint32(v)>>5)&67108832
	an = *(*int64)(unsafe.Add(a, uint32(h)))
	i = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(v)>>4))) % 64)
	if an&i == 0 {
		goto a
	}
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[120]))
	if ae == ad {
		goto k
	}
	ao = *(*int64)(unsafe.Add(a, uint32(h)+16))
	if ao&i == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[121])) = 1
k:
	J = *(*int64)(unsafe.Add(a, uint32(h)+8))
	if J&i != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = J | i
a:
	G = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if G == 0 {
		H = E
		goto l
	}
	l = base.F64_convert_i32_s(G)
	w = 72
	af = *(*int32)(unsafe.Add(a, _consts[106]))
	if af != 0 {
		goto m
	}
	Fn2553(m, l, w)
	a = m.M
e:
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	H = al
l:
	I = *(*int32)(unsafe.Add(a, uint32(H+b)))
	if 0 < I {
		b = I
		goto h
	}
b:
	return
i:
	f = base.I32_trunc_sat_f64_s(j)
	if f != 0 {
		goto n
	}
f:
	goto c
n:
	C = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(f) < uint32(C) {
		goto f
	}
	if f < 1 {
		goto o
	}
	if !(uint32(f) < uint32(C)) {
	}
o:
	Q = 0
	o = *(*int32)(unsafe.Add(a, _consts[48]))
	p = *(*int32)(unsafe.Add(a, _consts[47]))
	if p == 16 {
		c = o << 4
		R = 0
		*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[107]))) = R
		S = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[50])))
		*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[50]))) = n
		ap = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[49])))
		*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[49]))) = j
		*(*int32)(unsafe.Add(a, _consts[48])) = (o + 1) & 15
		Fn2553(m, ap, S)
		a = m.M
		goto c
	}
	T = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = p + 1
	q = (o + p) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[107]))) = T
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[50]))) = n
	*(*float64)(unsafe.Add(a, uint32(q)+uint32(_consts[49]))) = j
	goto f
j:
	g = base.I32_trunc_sat_f64_s(k)
	if g != 0 {
		goto p
	}
g:
	goto d
p:
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(g) < uint32(D) {
		goto g
	}
	if g < 1 {
		goto q
	}
	if !(uint32(g) < uint32(D)) {
	}
q:
	Y = 0
	s = *(*int32)(unsafe.Add(a, _consts[48]))
	t = *(*int32)(unsafe.Add(a, _consts[47]))
	if t == 16 {
		d = s << 4
		Z = 0
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[107]))) = Z
		aa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[50])))
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[50]))) = r
		aq = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[49])))
		*(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[49]))) = k
		*(*int32)(unsafe.Add(a, _consts[48])) = (s + 1) & 15
		Fn2553(m, aq, aa)
		a = m.M
		goto d
	}
	ab = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = t + 1
	u = (s + t) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[107]))) = ab
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[50]))) = r
	*(*float64)(unsafe.Add(a, uint32(u)+uint32(_consts[49]))) = k
	goto g
m:
	x = base.I32_trunc_sat_f64_s(l)
	if x != 0 {
		goto r
	}
s:
	goto e
r:
	ag = *(*int32)(unsafe.Add(a, _consts[2]))
	if x < 1 {
		goto t
	}
	if !(uint32(x) < uint32(ag)) {
	}
t:
	ah = 0
	y = *(*int32)(unsafe.Add(a, _consts[48]))
	z = *(*int32)(unsafe.Add(a, _consts[47]))
	if z == 16 {
		e = y << 4
		ai = 0
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[107]))) = ai
		aj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[50])))
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[50]))) = w
		ar = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[49])))
		*(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[49]))) = l
		*(*int32)(unsafe.Add(a, _consts[48])) = (y + 1) & 15
		Fn2553(m, ar, aj)
		a = m.M
		goto e
	}
	ak = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = z + 1
	A = (y + z) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[107]))) = ak
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[50]))) = w
	*(*float64)(unsafe.Add(a, uint32(A)+uint32(_consts[49]))) = l
	goto s
}
func Fn2596(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, k, e, g, h, i, b, l, c, n, o int32
	var p, d, q, j int64
	if l0 == 0 {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		return f
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	e = k + l0
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(g) < uint32(h) {
		goto b
	}
	i = h
c:
	b = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if b == l0+16 {
		goto a
	}
	if b < 1 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	c = l + int32(uint32(b)>>5)&67108832
	p = *(*int64)(unsafe.Add(a, uint32(c)))
	d = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(b)>>4))) % 64)
	if p&d == 0 {
		goto a
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[120]))
	if o == n {
		goto d
	}
	q = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if q&d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[121])) = 1
d:
	j = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if j&d != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = j | d
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	return b
b:
	i = g
	goto c
}
func Fn2600(m *base.Module, l0 int32) {
	a := m.M
	var l, f, g, n, h, o, i, b, p, c, q, d, r, s, t, j int32
	var e, k int32
	var u int64
	_, _, _ = l, o, r
	l = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	g = f + l0
	n = *(*int32)(unsafe.Add(a, uint32(g)+8))
	h = *(*int32)(unsafe.Add(a, _consts[52]))
	if n == h {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = h
	o = 0
	i = *(*int32)(unsafe.Add(a, _consts[98]))
	b = *(*int32)(unsafe.Add(a, _consts[53]))
	p = *(*int32)(unsafe.Add(a, _consts[99]))
	if b != p {
		j = f
		e = b
		k = i
		goto b
	}
	if b != 0 {
		goto c
	}
	c = 64
d:
	*(*int32)(unsafe.Add(a, _consts[99])) = c
	q = 0
	d = Fn933(m, i, c<<3)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[98])) = d
	if d == q {
		goto e
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[53]))
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	j = t
	e = s
	k = d
b:
	*(*int32)(unsafe.Add(a, _consts[53])) = e + 1
	u = *(*int64)(unsafe.Add(a, uint32(j+l0)))
	*(*int64)(unsafe.Add(a, uint32(k+e<<3))) = u
a:
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c = b << 1
	goto d
}
func Fn2609(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, C, h, i, D, E, ai, b, d, aj, ak, al, q, am, F, r int32
	var j, an, ao, G, ap, aq, ar, as, H, I, s, k, at, au, av, J int32
	var aw, c, e, ax, ay, az, t, aA, K, u, l, aB, aC, L, aD, aE int32
	var aF, aG, f, N, O, n, P, aH, v, aI, aJ int32
	var aK, aL, Q, w, aM, aN, R, S, x, T, y, U, V, o, W, X int64
	var Y, aO, aP, aQ, Z, z, aR, aS, aa, ab, A, ac, B, ad, ae, p int64
	var af, ag, ah, aT int64
	_, _, _, _, _, _, _ = ak, ap, as, ay, aD, aG, aJ
	if l0 < l1 {
		goto g
	}
	g = l0
h:
	C = 4
	if C < g {
		goto i
	}
	h = C
j:
	if 16777217 <= g {
		goto k
	}
	i = h << 3
	D = i + 16
	if uint32(D) < 8193 {
		goto l
	}
	E = 72
	ai = m.G0
	b = ai - 32
	m.G0 = b
	d = D
b:
	aj = *(*int32)(unsafe.Add(a, _consts[2]))
	if aj != 0 {
		goto m
	}
	Fn2542(m)
	a = m.M
	goto b
g:
	g = l1
	goto h
i:
	h = g
	goto j
k:
	aH = m.G0
	v = aH - 16
	m.G0 = v
	*(*int64)(unsafe.Add(a, uint32(v))) = base.I64_extend_i32_u(h)
	aI = *(*int32)(unsafe.Add(a, _consts[79]))
	aJ = Fn2512(m, aI, 33562087, v)
	a = m.M
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	n = O + f
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = h
	P = f + 16
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(n))) = l0
	if i == N {
		goto n
	}
	base.MemoryFill(m, O+P, int32(0), i)
n:
	return f
l:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+23)>>3))+uint32(_consts[64]))))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(H<<1)+uint32(_consts[7]))))
	s = H * 12
	k = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[8])))
	at = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[9])))
	if uint32(at) <= uint32(k) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[8]))) = k + I
	au = *(*int32)(unsafe.Add(a, _consts[10]))
	av = 72
	*(*uint8)(unsafe.Add(a, uint32(au+int32(uint32(k)>>4)))) = uint8(av)
	f = k
	goto a
p:
	f = G
	goto a
q:
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = aq
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	aO = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = int64(uint64(aO) >> 20)
	ar = *(*int32)(unsafe.Add(a, _consts[79]))
	as = Fn2512(m, ar, 33561962, b)
	a = m.M
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 32
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[8]))) = j + F
	ao = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(ao+int32(uint32(j)>>4)))) = uint8(E)
	G = j
	goto c
m:
	ak = 0
	aK = *(*int64)(unsafe.Add(a, _consts[80]))
	aL = *(*int64)(unsafe.Add(a, _consts[81]))
	Q = aK + aL
	w = int64(*(*uint32)(unsafe.Add(a, _consts[82])))
	aM = *(*int64)(unsafe.Add(a, _consts[83]))
	if aM < 51 {
		y = w
		goto s
	}
	aN = *(*int64)(unsafe.Add(a, _consts[84]))
	R = aN << 1
	S = 134217728
	if R < S {
		goto t
	}
	x = S
u:
	if w < x {
		goto v
	}
	T = w
w:
	y = T
s:
	U = 134217728
	V = int64(*(*uint32)(unsafe.Add(a, _consts[44])))
	if uint64(V) < uint64(U) {
		goto x
	}
	o = 0
y:
	W = 1048576
	if uint64(W) < uint64(o) {
		goto z
	}
	X = W
A:
	if uint64(o) < uint64(y) {
		goto B
	}
	Y = y
C:
	if Q < Y {
		goto D
	}
	*(*int64)(unsafe.Add(a, _consts[80])) = 0
	Fn2561(m, Q)
	a = m.M
D:
	if uint32(d) < 8193 {
		goto E
	}
	al = Fn2562(m, d, E)
	a = m.M
	G = al
	goto c
t:
	x = R
	goto u
v:
	T = x
	goto w
x:
	o = int64(uint64(U-V) >> 2)
	goto y
z:
	X = o
	goto A
B:
	Y = X
	goto C
E:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d+7)>>3))+uint32(_consts[64]))))
	am = Fn2560(m, q)
	a = m.M
	if am == 0 {
		goto q
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[7]))))
	r = q * 12
	j = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[8])))
	an = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[9])))
	if uint32(an) <= uint32(j) {
		d = F
		goto b
	}
	goto r
o:
	J = 72
	aw = m.G0
	c = aw - 32
	m.G0 = c
	e = I
d:
	ax = *(*int32)(unsafe.Add(a, _consts[2]))
	if ax != 0 {
		goto F
	}
	Fn2542(m)
	a = m.M
	goto d
G:
	f = L
	goto a
H:
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = aE
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	aT = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(aT) >> 20)
	aF = *(*int32)(unsafe.Add(a, _consts[79]))
	aG = Fn2512(m, aF, 33561962, c)
	a = m.M
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = c + 32
	goto G
f:
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[8]))) = l + K
	aC = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(aC+int32(uint32(l)>>4)))) = uint8(J)
	L = l
	goto e
F:
	ay = 0
	aP = *(*int64)(unsafe.Add(a, _consts[80]))
	aQ = *(*int64)(unsafe.Add(a, _consts[81]))
	Z = aP + aQ
	z = int64(*(*uint32)(unsafe.Add(a, _consts[82])))
	aR = *(*int64)(unsafe.Add(a, _consts[83]))
	if aR < 51 {
		B = z
		goto I
	}
	aS = *(*int64)(unsafe.Add(a, _consts[84]))
	aa = aS << 1
	ab = 134217728
	if aa < ab {
		goto J
	}
	A = ab
K:
	if z < A {
		goto L
	}
	ac = z
M:
	B = ac
I:
	ad = 134217728
	ae = int64(*(*uint32)(unsafe.Add(a, _consts[44])))
	if uint64(ae) < uint64(ad) {
		goto N
	}
	p = 0
O:
	af = 1048576
	if uint64(af) < uint64(p) {
		goto P
	}
	ag = af
Q:
	if uint64(p) < uint64(B) {
		goto R
	}
	ah = B
S:
	if Z < ah {
		goto T
	}
	*(*int64)(unsafe.Add(a, _consts[80])) = 0
	Fn2561(m, Z)
	a = m.M
T:
	if uint32(e) < 8193 {
		goto U
	}
	az = Fn2562(m, e, J)
	a = m.M
	L = az
	goto e
J:
	A = aa
	goto K
L:
	ac = A
	goto M
N:
	p = int64(uint64(ad-ae) >> 2)
	goto O
P:
	ag = p
	goto Q
R:
	ah = ag
	goto S
U:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e+7)>>3))+uint32(_consts[64]))))
	aA = Fn2560(m, t)
	a = m.M
	if aA == 0 {
		goto H
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[7]))))
	u = t * 12
	l = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[8])))
	aB = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[9])))
	if uint32(aB) <= uint32(l) {
		e = K
		goto d
	}
	goto f
	goto f
}
func Fn2610(m *base.Module, l0 int32) int32 {
	a := m.M
	var z, ab, b, d, ac, ad, ae, n, af, A, o, g, ag, ah, B, ai int32
	var aj, ak, al, C, D, p, h, am, an, ao, E, ap, c, e, aq, ar int32
	var as, q, at, F, r, i, au, av, G, aw, ax, ay, az, f, H, aA int32
	var j, aB, s, aC, aD int32
	var aE, aF, I, t, aG, aH, J, K, u, L, v, N, O, k, P, Q int64
	var R, aI, aJ, aK, S, w, aL, aM, T, U, x, V, y, W, X, l int64
	var Y, Z, aa, aN int64
	_, _, _, _, _, _, _ = ad, ai, al, ar, aw, az, aD
	if 16777217 <= uint32(l0) {
		goto g
	}
	if uint32(l0) < 1023 {
		goto h
	}
	z = 72
	ab = m.G0
	b = ab - 32
	m.G0 = b
	d = l0<<3 + 16
b:
	ac = *(*int32)(unsafe.Add(a, _consts[2]))
	if ac != 0 {
		goto i
	}
	Fn2542(m)
	a = m.M
	goto b
g:
	aB = m.G0
	s = aB - 16
	m.G0 = s
	*(*int64)(unsafe.Add(a, uint32(s))) = base.I64_extend_i32_s(l0)
	aC = *(*int32)(unsafe.Add(a, _consts[79]))
	aD = Fn2512(m, aC, 33562087, s)
	a = m.M
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	H = 0
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	j = aA + f
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	return f
h:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[122]))))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[7]))))
	p = C * 12
	h = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[8])))
	am = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[9])))
	if uint32(am) <= uint32(h) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[8]))) = h + D
	an = *(*int32)(unsafe.Add(a, _consts[10]))
	ao = 72
	*(*uint8)(unsafe.Add(a, uint32(an+int32(uint32(h)>>4)))) = uint8(ao)
	f = h
	goto a
k:
	f = B
	goto a
l:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = aj
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	aI = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = int64(uint64(aI) >> 20)
	ak = *(*int32)(unsafe.Add(a, _consts[79]))
	al = Fn2512(m, ak, 33561962, b)
	a = m.M
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 32
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[8]))) = g + A
	ah = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(ah+int32(uint32(g)>>4)))) = uint8(z)
	B = g
	goto c
i:
	ad = 0
	aE = *(*int64)(unsafe.Add(a, _consts[80]))
	aF = *(*int64)(unsafe.Add(a, _consts[81]))
	I = aE + aF
	t = int64(*(*uint32)(unsafe.Add(a, _consts[82])))
	aG = *(*int64)(unsafe.Add(a, _consts[83]))
	if aG < 51 {
		v = t
		goto n
	}
	aH = *(*int64)(unsafe.Add(a, _consts[84]))
	J = aH << 1
	K = 134217728
	if J < K {
		goto o
	}
	u = K
p:
	if t < u {
		goto q
	}
	L = t
r:
	v = L
n:
	N = 134217728
	O = int64(*(*uint32)(unsafe.Add(a, _consts[44])))
	if uint64(O) < uint64(N) {
		goto s
	}
	k = 0
t:
	P = 1048576
	if uint64(P) < uint64(k) {
		goto u
	}
	Q = P
v:
	if uint64(k) < uint64(v) {
		goto w
	}
	R = v
x:
	if I < R {
		goto y
	}
	*(*int64)(unsafe.Add(a, _consts[80])) = 0
	Fn2561(m, I)
	a = m.M
y:
	if uint32(d) < 8193 {
		goto z
	}
	ae = Fn2562(m, d, z)
	a = m.M
	B = ae
	goto c
o:
	u = J
	goto p
q:
	L = u
	goto r
s:
	k = int64(uint64(N-O) >> 2)
	goto t
u:
	Q = k
	goto v
w:
	R = Q
	goto x
z:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d+7)>>3))+uint32(_consts[64]))))
	af = Fn2560(m, n)
	a = m.M
	if af == 0 {
		goto l
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[7]))))
	o = n * 12
	g = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[8])))
	ag = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[9])))
	if uint32(ag) <= uint32(g) {
		d = A
		goto b
	}
	goto m
j:
	E = 72
	ap = m.G0
	c = ap - 32
	m.G0 = c
	e = D
d:
	aq = *(*int32)(unsafe.Add(a, _consts[2]))
	if aq != 0 {
		goto A
	}
	Fn2542(m)
	a = m.M
	goto d
B:
	f = G
	goto a
C:
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = ax
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	aN = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(aN) >> 20)
	ay = *(*int32)(unsafe.Add(a, _consts[79]))
	az = Fn2512(m, ay, 33561962, c)
	a = m.M
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = c + 32
	goto B
f:
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[8]))) = i + F
	av = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(av+int32(uint32(i)>>4)))) = uint8(E)
	G = i
	goto e
A:
	ar = 0
	aJ = *(*int64)(unsafe.Add(a, _consts[80]))
	aK = *(*int64)(unsafe.Add(a, _consts[81]))
	S = aJ + aK
	w = int64(*(*uint32)(unsafe.Add(a, _consts[82])))
	aL = *(*int64)(unsafe.Add(a, _consts[83]))
	if aL < 51 {
		y = w
		goto D
	}
	aM = *(*int64)(unsafe.Add(a, _consts[84]))
	T = aM << 1
	U = 134217728
	if T < U {
		goto E
	}
	x = U
F:
	if w < x {
		goto G
	}
	V = w
H:
	y = V
D:
	W = 134217728
	X = int64(*(*uint32)(unsafe.Add(a, _consts[44])))
	if uint64(X) < uint64(W) {
		goto I
	}
	l = 0
J:
	Y = 1048576
	if uint64(Y) < uint64(l) {
		goto K
	}
	Z = Y
L:
	if uint64(l) < uint64(y) {
		goto M
	}
	aa = y
N:
	if S < aa {
		goto O
	}
	*(*int64)(unsafe.Add(a, _consts[80])) = 0
	Fn2561(m, S)
	a = m.M
O:
	if uint32(e) < 8193 {
		goto P
	}
	as = Fn2562(m, e, E)
	a = m.M
	G = as
	goto e
E:
	x = T
	goto F
G:
	V = x
	goto H
I:
	l = int64(uint64(W-X) >> 2)
	goto J
K:
	Z = l
	goto L
M:
	aa = Z
	goto N
P:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e+7)>>3))+uint32(_consts[64]))))
	at = Fn2560(m, q)
	a = m.M
	if at == 0 {
		goto C
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[7]))))
	r = q * 12
	i = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[8])))
	au = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[9])))
	if uint32(au) <= uint32(i) {
		e = F
		goto d
	}
	goto f
	goto f
}
func Fn2613(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, c, g, h, i int32
	var e, b, f int64
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	c = d + l1
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(g) <= uint32(l2) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(l2) < uint32(h) {
		goto b
	}
a:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	return
b:
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b = *(*int64)(unsafe.Add(a, uint32(d+i+l2<<3)))
	if b == 0 {
		f = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
		*(*int64)(unsafe.Add(a, uint32(l0))) = f
		return
	}
	if !(18444492273895866367 < uint64(b)) {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = b
		return
	}
	if b&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(b)), float64(2.251799813685248e+15))
		return
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = int64(uint64(b)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(base.I32_wrap_i64(b))
	return
}
func Fn2618(m *base.Module, l0 int32) int32 {
	a := m.M
	var O, b, P, d, w, g, h, x, Q, y, z, k, i, R, S, T int32
	var U, e, A, B, j, C, D, l, V, W, X, n, o, p, q, Y int32
	var Z, c, aa, f, r, E, s, ab, ac, ad, t, u, v, ae, af, F int32
	var G, ag, H, I int32
	var J, K, L, ah, N, ai int64
	O = m.G0
	b = O - 32
	m.G0 = b
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	d = *(*int32)(unsafe.Add(a, uint32(P+l0)))
	w = 4
	if w < d {
		g = d
	} else {
		g = w
	}
	if 16777217 <= d {
		Fn2608(m, base.I64_extend_i32_u(g))
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		h = g << 3
		x = h + 16
		if uint32(x) < 8193 {
			y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+23)>>3))+uint32(_consts[64]))))
			z = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[7]))))
			k = y * 12
			i = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[8])))
			R = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[9])))
			if uint32(R) <= uint32(i) {
				U = Fn2540(m, z, 72)
				a = m.M
				e = U
			} else {
				*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[8]))) = i + z
				S = *(*int32)(unsafe.Add(a, _consts[10]))
				T = 72
				*(*uint8)(unsafe.Add(a, uint32(S+int32(uint32(i)>>4)))) = uint8(T)
				e = i
			}
		} else {
			Q = Fn2540(m, x, 72)
			a = m.M
			e = Q
		}
		A = 0
		B = *(*int32)(unsafe.Add(a, _consts[0]))
		j = B + e
		*(*int32)(unsafe.Add(a, uint32(j)+12)) = A
		*(*int32)(unsafe.Add(a, uint32(j)+8)) = g
		C = e + 16
		*(*int32)(unsafe.Add(a, uint32(j)+4)) = C
		*(*int32)(unsafe.Add(a, uint32(j))) = d
		if h == A {
		} else {
			base.MemoryFill(m, B+C, int32(0), h)
		}
		D = d << 3
		if D == 0 {
		} else {
			l = *(*int32)(unsafe.Add(a, _consts[0]))
			V = *(*int32)(unsafe.Add(a, uint32(l+e)+4))
			base.MemoryCopy(m, l+V, l+l0+16, D)
		}
		if d < 1 {
		} else {
			W = 0
			X = *(*int32)(unsafe.Add(a, _consts[0]))
			n = l0 + 16
			o = W
			p = X
			for {
				J = *(*int64)(unsafe.Add(a, uint32(p+n)))
				if J&-8796093022208 != -1618481116086272 {
					H = p
				} else {
					q = base.I32_wrap_i64(J)
					Y = 0
					Z = m.G0
					c = Z - 32
					m.G0 = c
					aa = *(*int32)(unsafe.Add(a, _consts[0]))
					f = *(*int32)(unsafe.Add(a, uint32(aa+q)))
					r = Fn2609(m, f, f)
					a = m.M
					E = f << 3
					if E == Y {
					} else {
						s = *(*int32)(unsafe.Add(a, _consts[0]))
						ab = *(*int32)(unsafe.Add(a, uint32(s+r)+4))
						base.MemoryCopy(m, s+ab, s+q+16, E)
					}
					if f < 1 {
					} else {
						ac = 0
						ad = *(*int32)(unsafe.Add(a, _consts[0]))
						t = q + 16
						u = ac
						v = ad
						for {
							K = *(*int64)(unsafe.Add(a, uint32(v+t)))
							if K&-8796093022208 != -1618481116086272 {
								F = v
							} else {
								ae = Fn2618(m, base.I32_wrap_i64(K))
								a = m.M
								*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_convert_i32_u(ae)
								L = 72
								*(*int64)(unsafe.Add(a, uint32(c)+24)) = L
								*(*int64)(unsafe.Add(a, uint32(c)+8)) = L
								ah = *(*int64)(unsafe.Add(a, uint32(c)+16))
								*(*int64)(unsafe.Add(a, uint32(c))) = ah
								Fn2615(m, r, u, c)
								a = m.M
								af = *(*int32)(unsafe.Add(a, _consts[0]))
								F = af
							}
							G = u + 1
							if f != G {
								t = t + 8
								u = G
								v = F
								continue
							}
							break
							break
						}
					}
					m.G0 = c + 32
					*(*float64)(unsafe.Add(a, uint32(b)+16)) = base.F64_convert_i32_u(r)
					N = 72
					*(*int64)(unsafe.Add(a, uint32(b)+24)) = N
					*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
					ai = *(*int64)(unsafe.Add(a, uint32(b)+16))
					*(*int64)(unsafe.Add(a, uint32(b))) = ai
					Fn2615(m, e, o, b)
					a = m.M
					ag = *(*int32)(unsafe.Add(a, _consts[0]))
					H = ag
				}
				I = o + 1
				if d != I {
					n = n + 8
					o = I
					p = H
					continue
				}
				break
				break
			}
		}
		m.G0 = b + 32
		return e
	}
}
func Fn2619(m *base.Module, l0 int32) {
	a := m.M
	var f, g, c, b, d, h, i int32
	var j float64
	var k, l, e, n, o, p int64
	_ = f
	f = 0
	g = m.G0
	c = 48
	b = g - c
	m.G0 = b
	j = *(*float64)(unsafe.Add(a, uint32(l0)))
	k = *(*int64)(unsafe.Add(a, _consts[123]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, _consts[124]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	d = base.I32_trunc_sat_f64_u(j)
	Fn2615(m, d, 4, b+16)
	a = m.M
	h = *(*int32)(unsafe.Add(a, _consts[85]))
	i = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_s(h - i)
	e = 1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	n = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	Fn2615(m, d, 5, b)
	a = m.M
	o = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, _consts[123])) = o
	p = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, _consts[124])) = p
	m.G0 = b + c
	return
}
func Fn2620(m *base.Module) {
	a := m.M
	var h, i, b, e, d, j, k, l, n int32
	var o float64
	var f, c, g, p, q int64
	_, _ = h, n
	h = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	o = *(*float64)(unsafe.Add(a, _consts[124]))
	d = e + base.I32_trunc_sat_f64_u(o)
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(j) < 5 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 4 < uint32(k) {
		goto c
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = f
a:
	n = 0
	p = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, _consts[123])) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, _consts[124])) = q
	m.G0 = b + 16
	return
c:
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = *(*int64)(unsafe.Add(a, uint32(e+l)+32))
	if c == 0 {
		g = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
		*(*int64)(unsafe.Add(a, uint32(b))) = g
		goto a
	}
	if !(18444492273895866367 < uint64(c)) {
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		goto a
	}
	if c&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto a
}
func Fn2625(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	b = *(*int32)(unsafe.Add(a, _consts[126]))
	if b != l0 {
	} else {
		c = 0
		*(*int32)(unsafe.Add(a, _consts[127])) = c
	}
	d = *(*int32)(unsafe.Add(a, _consts[128]))
	if d != l0 {
	} else {
		e = 0
		*(*int32)(unsafe.Add(a, _consts[129])) = e
	}
	f = *(*int32)(unsafe.Add(a, _consts[130]))
	if f != l0 {
	} else {
		g = 0
		*(*int32)(unsafe.Add(a, _consts[131])) = g
	}
	h = *(*int32)(unsafe.Add(a, _consts[132]))
	if h != l0 {
	} else {
		i = 0
		*(*int32)(unsafe.Add(a, _consts[133])) = i
	}
	j = *(*int32)(unsafe.Add(a, _consts[134]))
	if j != l0 {
	} else {
		k = 0
		*(*int32)(unsafe.Add(a, _consts[135])) = k
	}
	l = *(*int32)(unsafe.Add(a, _consts[136]))
	if l != l0 {
	} else {
		n = 0
		*(*int32)(unsafe.Add(a, _consts[137])) = n
	}
	o = *(*int32)(unsafe.Add(a, _consts[138]))
	if o != l0 {
	} else {
		p = 0
		*(*int32)(unsafe.Add(a, _consts[139])) = p
	}
	q = *(*int32)(unsafe.Add(a, _consts[140]))
	if q != l0 {
	} else {
		r = 0
		*(*int32)(unsafe.Add(a, _consts[141])) = r
	}
	return
}
func Fn2630(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, C, D, E, F int64
	var G float64
	var d, H, l, n, I, o, p, e, f, q, J, K, r, s, t, u int32
	var v, b, c, w, L, N, x, O, P, g, h, i, y, z, A, B int32
	var j int32
	k = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if k&-129 != 67 {
		return 0
	}
	G = *(*float64)(unsafe.Add(a, uint32(l0)))
	d = base.I32_trunc_sat_f64_u(G)
	if l1 == d {
		return 1
	}
	H = 0
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	n = l + d
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	if I != l2 {
		j = H
		goto a
	}
	if k == 195 {
		goto c
	}
	if l2 != 0 {
		goto d
	}
	u = 1
e:
	return u
a:
	return j
c:
	v = 4
	b = n + v
	c = l + l1 + v
	if 8 < uint32(l2+-8) {
		goto f
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)))
	D = *(*int64)(unsafe.Add(a, uint32(c)))
	w = -8
	E = *(*int64)(unsafe.Add(a, uint32(b+l2+w)))
	F = *(*int64)(unsafe.Add(a, uint32(c+l2+w)))
	return base.B2i32(C == D) & base.B2i32(E == F)
d:
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	p = 4
	e = o + l1 + p
	f = o + d + p
	q = l2
g:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if J != K {
		goto h
	}
	r = 1
	s = q + -1
	if s == 0 {
		t = r
		goto b
	}
	e = e + r
	f = f + 2
	q = s
	goto g
b:
	u = t
	goto e
h:
	t = 0
	goto b
f:
	if l2&-4 == 4 {
		goto i
	}
	if l2 == 0 {
		return 1
	}
	g = b
	h = c
	i = l2 + -1
j:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	A = base.B2i32(y == z)
	if y != z {
		j = A
		goto a
	}
	B = 1
	if i != 0 {
		g = g + B
		h = h + B
		i = i + -1
		goto j
	}
	j = A
	goto a
i:
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	x = -4
	O = *(*int32)(unsafe.Add(a, uint32(b+l2+x)))
	P = *(*int32)(unsafe.Add(a, uint32(c+l2+x)))
	return base.B2i32(L == N) & base.B2i32(O == P)
}
func Fn2632(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, y, aa, b, d, ab, ac, ad, l, ae, z, n, f, af, ag, A int32
	var ah, ai, aj, ak, B, C, o, g, al, am, an, D, ao, c, e, ap int32
	var aq, ar, p, as, E, q, h, at, au, F, av, aw, ax, ay, i, az int32
	var aA, G int32
	var aB, aC, H, r, aD, aE, I, J, s, K, t, L, N, j, O, P int64
	var Q, aF, aG, aH, R, u, aI, aJ, S, T, v, U, w, V, W, k int64
	var X, Y, Z, aK int64
	_, _, _, _, _, _ = ac, ah, ak, aq, av, ay
	x = l2 + 4
	if uint32(x) < 8193 {
		goto g
	}
	y = 195
	aa = m.G0
	b = aa - 32
	m.G0 = b
	d = x
b:
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	if ab != 0 {
		goto h
	}
	Fn2542(m)
	a = m.M
	goto b
a:
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	G = aA + i
	*(*int32)(unsafe.Add(a, uint32(G))) = l2
	if l2 == az {
		goto i
	}
	base.MemoryCopy(m, G+4, l1, l2)
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(i)
	return
g:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l2+11)>>3))+uint32(_consts[64]))))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[7]))))
	o = B * 12
	g = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[8])))
	al = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[9])))
	if uint32(al) <= uint32(g) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[8]))) = g + C
	am = *(*int32)(unsafe.Add(a, _consts[10]))
	an = 195
	*(*uint8)(unsafe.Add(a, uint32(am+int32(uint32(g)>>4)))) = uint8(an)
	i = g
	goto a
k:
	i = A
	goto a
l:
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = ai
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	aF = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = int64(uint64(aF) >> 20)
	aj = *(*int32)(unsafe.Add(a, _consts[79]))
	ak = Fn2512(m, aj, 33561962, b)
	a = m.M
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 32
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[8]))) = f + z
	ag = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(ag+int32(uint32(f)>>4)))) = uint8(y)
	A = f
	goto c
h:
	ac = 0
	aB = *(*int64)(unsafe.Add(a, _consts[80]))
	aC = *(*int64)(unsafe.Add(a, _consts[81]))
	H = aB + aC
	r = int64(*(*uint32)(unsafe.Add(a, _consts[82])))
	aD = *(*int64)(unsafe.Add(a, _consts[83]))
	if aD < 51 {
		t = r
		goto n
	}
	aE = *(*int64)(unsafe.Add(a, _consts[84]))
	I = aE << 1
	J = 134217728
	if I < J {
		goto o
	}
	s = J
p:
	if r < s {
		goto q
	}
	K = r
r:
	t = K
n:
	L = 134217728
	N = int64(*(*uint32)(unsafe.Add(a, _consts[44])))
	if uint64(N) < uint64(L) {
		goto s
	}
	j = 0
t:
	O = 1048576
	if uint64(O) < uint64(j) {
		goto u
	}
	P = O
v:
	if uint64(j) < uint64(t) {
		goto w
	}
	Q = t
x:
	if H < Q {
		goto y
	}
	*(*int64)(unsafe.Add(a, _consts[80])) = 0
	Fn2561(m, H)
	a = m.M
y:
	if uint32(d) < 8193 {
		goto z
	}
	ad = Fn2562(m, d, y)
	a = m.M
	A = ad
	goto c
o:
	s = I
	goto p
q:
	K = s
	goto r
s:
	j = int64(uint64(L-N) >> 2)
	goto t
u:
	P = j
	goto v
w:
	Q = P
	goto x
z:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d+7)>>3))+uint32(_consts[64]))))
	ae = Fn2560(m, l)
	a = m.M
	if ae == 0 {
		goto l
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[7]))))
	n = l * 12
	f = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[8])))
	af = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[9])))
	if uint32(af) <= uint32(f) {
		d = z
		goto b
	}
	goto m
j:
	D = 195
	ao = m.G0
	c = ao - 32
	m.G0 = c
	e = C
d:
	ap = *(*int32)(unsafe.Add(a, _consts[2]))
	if ap != 0 {
		goto A
	}
	Fn2542(m)
	a = m.M
	goto d
B:
	i = F
	goto a
C:
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = aw
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	aK = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(aK) >> 20)
	ax = *(*int32)(unsafe.Add(a, _consts[79]))
	ay = Fn2512(m, ax, 33561962, c)
	a = m.M
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = c + 32
	goto B
f:
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[8]))) = h + E
	au = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(au+int32(uint32(h)>>4)))) = uint8(D)
	F = h
	goto e
A:
	aq = 0
	aG = *(*int64)(unsafe.Add(a, _consts[80]))
	aH = *(*int64)(unsafe.Add(a, _consts[81]))
	R = aG + aH
	u = int64(*(*uint32)(unsafe.Add(a, _consts[82])))
	aI = *(*int64)(unsafe.Add(a, _consts[83]))
	if aI < 51 {
		w = u
		goto D
	}
	aJ = *(*int64)(unsafe.Add(a, _consts[84]))
	S = aJ << 1
	T = 134217728
	if S < T {
		goto E
	}
	v = T
F:
	if u < v {
		goto G
	}
	U = u
H:
	w = U
D:
	V = 134217728
	W = int64(*(*uint32)(unsafe.Add(a, _consts[44])))
	if uint64(W) < uint64(V) {
		goto I
	}
	k = 0
J:
	X = 1048576
	if uint64(X) < uint64(k) {
		goto K
	}
	Y = X
L:
	if uint64(k) < uint64(w) {
		goto M
	}
	Z = w
N:
	if R < Z {
		goto O
	}
	*(*int64)(unsafe.Add(a, _consts[80])) = 0
	Fn2561(m, R)
	a = m.M
O:
	if uint32(e) < 8193 {
		goto P
	}
	ar = Fn2562(m, e, D)
	a = m.M
	F = ar
	goto e
E:
	v = S
	goto F
G:
	U = v
	goto H
I:
	k = int64(uint64(V-W) >> 2)
	goto J
K:
	Y = k
	goto L
M:
	Z = Y
	goto N
P:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e+7)>>3))+uint32(_consts[64]))))
	as = Fn2560(m, p)
	a = m.M
	if as == 0 {
		goto C
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[7]))))
	q = p * 12
	h = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[8])))
	at = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[9])))
	if uint32(at) <= uint32(h) {
		e = E
		goto d
	}
	goto f
	goto f
}
func Fn2646(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var g, a int32
	var c, d int64
	var h, e, i, f float64
	g = m.G0
	a = g - 16
	m.G0 = a
	c = *(*int64)(unsafe.Add(b, uint32(l0)))
	if 18444492273895866367 < uint64(c) {
		if c&4398046511104 == 0 {
			e = base.F64_convert_i32_u(base.I32_wrap_i64(c))
		} else {
			*(*int64)(unsafe.Add(b, uint32(a)+8)) = 4
			*(*float64)(unsafe.Add(b, uint32(a))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
			h = *(*float64)(unsafe.Add(b, uint32(a)))
			e = h
		}
	} else {
		e = base.F64_reinterpret_i64(c)
	}
	d = *(*int64)(unsafe.Add(b, uint32(l1)))
	if 18444492273895866367 < uint64(d) {
		if d&4398046511104 == 0 {
			f = base.F64_convert_i32_u(base.I32_wrap_i64(d))
		} else {
			*(*int64)(unsafe.Add(b, uint32(a)+8)) = 4
			*(*float64)(unsafe.Add(b, uint32(a))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
			i = *(*float64)(unsafe.Add(b, uint32(a)))
			f = i
		}
	} else {
		f = base.F64_reinterpret_i64(d)
	}
	m.G0 = a + 16
	return base.F64_gt(e, f) - base.F64_lt(e, f)
}
func Fn2647(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, d, e, h, c int32
	var f, i, j, k, l, n int64
	var o, p, q, r float64
	g = m.G0
	b = g - 32
	m.G0 = b
	f = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if f != 1 {
		goto b
	}
	i = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	o = *(*float64)(unsafe.Add(a, uint32(l0)))
	p = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = base.B2i32(i == 1) & base.F64_eq(o, p)
a:
	m.G0 = b + 32
	return c
b:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = base.I32_wrap_i64(f)
	if e&-129 != 67 {
		goto c
	}
	if d&-129 == 67 {
		j = *(*int64)(unsafe.Add(a, uint32(l0)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
		k = *(*int64)(unsafe.Add(a, uint32(l0)))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
		l = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(b))) = l
		n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
		h = Fn2631(m, b+16, b)
		a = m.M
		c = h
		goto a
	}
c:
	if e != d {
		c = 0
		goto a
	}
	q = *(*float64)(unsafe.Add(a, uint32(l0)))
	r = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = base.B2i32(base.I32_trunc_sat_f64_u(q) == base.I32_trunc_sat_f64_u(r))
	goto a
}
func Fn2648(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, k, b, c, d, l, e, f, n, h, i, j, o int32
	var p, q float64
	var r, s, t, u int64
	g = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*float64)(unsafe.Add(a, uint32(l1)))
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if r == 7 {
		goto b
	}
	d = g
c:
	if d == 0 {
		e = g
		goto d
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = l
d:
	if e == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+l3+e<<2&28)))
	if int32(uint32(f)>>16) != e {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + n
	i = f & 65535
	j = i << 3
	s = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	q = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(l0))) = q
e:
	m.G0 = b + 16
	return
b:
	d = base.I32_trunc_sat_f64_u(p)
	goto c
a:
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	m.T0[l4].(func(*base.Module, int32, int32, int32, int32))(m, l0, b, l2, l3)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto e
	}
	return
}
func Fn2649(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, k, b, c, d, l, e, f, n, h, i, j, o int32
	var p, q float64
	var r, s, t, u int64
	g = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*float64)(unsafe.Add(a, uint32(l1)))
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if r == 7 {
		goto b
	}
	d = g
c:
	if d == 0 {
		e = g
		goto d
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = l
d:
	if e == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+l3+e<<2&28)))
	if int32(uint32(f)>>16) != e {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + n
	i = f & 65535
	j = i << 3
	s = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	q = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(l0))) = q
e:
	m.G0 = b + 16
	return
b:
	d = base.I32_trunc_sat_f64_u(p)
	goto c
a:
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	Fn1559(m, l0, b, l2, l3)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto e
	}
	return
}
func Fn2660(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, c, i, j, b, k, d, l, e, f, n, o, p int32
	var q, r, s, t int64
	_ = j
	g = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	switch g {
	case 0:
		goto a
	default:
	case 2:
		goto b
	}
	h = m.G0
	c = h - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 33561659
	*(*int32)(unsafe.Add(a, uint32(c))) = 33561786
	i = *(*int32)(unsafe.Add(a, _consts[79]))
	j = Fn2512(m, i, 33561804, c)
	a = m.M
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	p = Fn2659(m, l0)
	a = m.M
	return p
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+148)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = l2
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = r
	b = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if b == 0 {
		goto a
	}
	k = 0
	d = *(*int32)(unsafe.Add(a, _consts[2]))
	if d == k {
		goto a
	}
	if uint32(b) < uint32(d) {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	e = int32(uint32(b) >> 5)
	f = l + e&134217472 + e&224
	s = *(*int64)(unsafe.Add(a, uint32(f)))
	t = *(*int64)(unsafe.Add(a, uint32(f)+16))
	if s&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(b)>>4)))%64))&(t^-1) == 0 {
		goto a
	}
c:
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(n+int32(uint32(b)>>9)))) = uint8(o)
	goto a
}
func Fn2661(m *base.Module, l0 int32) {
	a := m.M
	var f, g, h, b, i, c, j, d, e, k, l int32
	var n, o, p, q, r, s int64
	f = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, _consts[114])) = g
	n = *(*int64)(unsafe.Add(a, _consts[124]))
	o = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	*(*int64)(unsafe.Add(a, _consts[124])) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = n
	p = *(*int64)(unsafe.Add(a, _consts[123]))
	q = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	*(*int64)(unsafe.Add(a, _consts[123])) = q
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = p
	h = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	*(*int32)(unsafe.Add(a, _consts[125])) = h
	b = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if b == f {
		goto a
	}
	i = 0
	c = *(*int32)(unsafe.Add(a, _consts[2]))
	if c == i {
		goto a
	}
	if uint32(b) < uint32(c) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	d = int32(uint32(b) >> 5)
	e = j + d&134217472 + d&224
	r = *(*int64)(unsafe.Add(a, uint32(e)))
	s = *(*int64)(unsafe.Add(a, uint32(e)+16))
	if r&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(b)>>4)))%64))&(s^-1) == 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[3]))
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(k+int32(uint32(b)>>9)))) = uint8(l)
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = 3
	return
}
func Fn2665(m *base.Module, l0 int32) {
	a := m.M
	var j, k, l, b, c, n, o, p, q, r, d, e, s, t, u, f int32
	var g, v, w, x, h, i, y, z int32
	j = *(*int32)(unsafe.Add(a, _consts[142]))
	if uint32(l0) < uint32(j) {
	} else {
		k = 0
		l = *(*int32)(unsafe.Add(a, _consts[143]))
		b = l0<<1 + 1024
		c = 3
		n = Fn933(m, l, b<<(uint(c)%32))
		a = m.M
		*(*int32)(unsafe.Add(a, _consts[143])) = n
		o = *(*int32)(unsafe.Add(a, _consts[144]))
		p = Fn933(m, o, b)
		a = m.M
		*(*int32)(unsafe.Add(a, _consts[144])) = p
		q = *(*int32)(unsafe.Add(a, _consts[145]))
		r = Fn933(m, q, b<<2)
		a = m.M
		*(*int32)(unsafe.Add(a, _consts[145])) = r
		d = *(*int32)(unsafe.Add(a, _consts[142]))
		e = (b - d) << (uint(c) % 32)
		if e == k {
		} else {
			s = 0
			t = *(*int32)(unsafe.Add(a, _consts[143]))
			base.MemoryFill(m, t+d<<3, s, e)
		}
		u = 0
		f = *(*int32)(unsafe.Add(a, _consts[142]))
		g = b - f
		if g == u {
		} else {
			v = 0
			w = *(*int32)(unsafe.Add(a, _consts[144]))
			base.MemoryFill(m, w+f, v, g)
		}
		x = 0
		h = *(*int32)(unsafe.Add(a, _consts[142]))
		i = (b - h) << 2
		if i == x {
		} else {
			y = 0
			z = *(*int32)(unsafe.Add(a, _consts[145]))
			base.MemoryFill(m, z+h<<2, y, i)
		}
		*(*int32)(unsafe.Add(a, _consts[142])) = b
	}
	return
}
func Fn2695(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32 {
	p := m.M
	var d, e, f, g, h, i, j, a, k int32
	var b, l, c, n, o int64
	d = 33775728
	b = l1 & 9223372036854775807
	l = 9223090561878065152
	if b == l {
		e = base.B2i32(l0 != 0)
	} else {
		e = base.B2i32(uint64(l) < uint64(b))
	}
	if e != 0 {
		a = d
	} else {
		c = l3 & 9223372036854775807
		n = 9223090561878065152
		if c == n {
			f = base.B2i32(l2 != 0)
		} else {
			f = base.B2i32(uint64(n) < uint64(c))
		}
		if f != 0 {
			a = d
		} else {
			if base.B2i32(l2|l0|(c|b) == 0) == 0 {
				if l3&l1 < 0 {
					if l1 == l3 {
						h = base.B2i32(uint64(l2) < uint64(l0))
					} else {
						h = base.B2i32(l3 < l1)
					}
					if h == 0 {
						if l0^l2|(l1^l3) == 0 {
							j = 33775736
						} else {
							j = 33775752
						}
						a = j
					} else {
						a = 33775744
					}
				} else {
					if l1 == l3 {
						g = base.B2i32(uint64(l0) < uint64(l2))
					} else {
						g = base.B2i32(l1 < l3)
					}
					if g == 0 {
						if l0^l2|(l1^l3) == 0 {
							i = 33775736
						} else {
							i = 33775752
						}
						a = i
					} else {
						a = 33775744
					}
				}
			} else {
				a = 33775736
			}
		}
	}
	o = *(*int64)(unsafe.Add(p, uint32(a)))
	if o&4294967296 == 0 {
		k = -1
	} else {
		k = base.I32_wrap_i64(o)
	}
	return k
}
func Fn2696(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32 {
	p := m.M
	var d, e, f, g, h, i, j, a, k int32
	var b, l, c, n, o int64
	d = 33775728
	b = l1 & 9223372036854775807
	l = 9223090561878065152
	if b == l {
		e = base.B2i32(l0 != 0)
	} else {
		e = base.B2i32(uint64(l) < uint64(b))
	}
	if e != 0 {
		a = d
	} else {
		c = l3 & 9223372036854775807
		n = 9223090561878065152
		if c == n {
			f = base.B2i32(l2 != 0)
		} else {
			f = base.B2i32(uint64(n) < uint64(c))
		}
		if f != 0 {
			a = d
		} else {
			if base.B2i32(l2|l0|(c|b) == 0) == 0 {
				if l3&l1 < 0 {
					if l1 == l3 {
						h = base.B2i32(uint64(l2) < uint64(l0))
					} else {
						h = base.B2i32(l3 < l1)
					}
					if h == 0 {
						if l0^l2|(l1^l3) == 0 {
							j = 33775736
						} else {
							j = 33775752
						}
						a = j
					} else {
						a = 33775744
					}
				} else {
					if l1 == l3 {
						g = base.B2i32(uint64(l0) < uint64(l2))
					} else {
						g = base.B2i32(l1 < l3)
					}
					if g == 0 {
						if l0^l2|(l1^l3) == 0 {
							i = 33775736
						} else {
							i = 33775752
						}
						a = i
					} else {
						a = 33775744
					}
				}
			} else {
				a = 33775736
			}
		}
	}
	o = *(*int64)(unsafe.Add(p, uint32(a)))
	if o&4294967296 == 0 {
		k = 1
	} else {
		k = base.I32_wrap_i64(o)
	}
	return k
}
func Fn2698(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var r, a, g, h, i, j, c int32
	var k, d, l, n, e, f, s, o, t, p, q int64
	r = m.G0
	a = r - 16
	m.G0 = a
	if l1 != 0 {
		g = 31
		h = l1 >> (uint(g) % 32)
		i = l1 ^ h - h
		d = base.I64_extend_i32_u(i)
		l = 0
		j = base.I32_clz(i) ^ g
		c = 112 - j
		if c <= 63 {
			if c == 0 {
				e = d
				f = l
			} else {
				n = base.I64_extend_i32_u(c)
				e = d << (uint(n) % 64)
				f = int64(uint64(d)>>(uint(base.I64_extend_i32_u(0-c))%64)) | l<<(uint(n)%64)
			}
		} else {
			e = 0
			f = d << (uint(base.I64_extend_i32_u(c)) % 64)
		}
		*(*int64)(unsafe.Add(b, uint32(a))) = e
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = f
		s = *(*int64)(unsafe.Add(b, uint32(a)+8))
		if l1 < 0 {
			o = int64(-9223372036854775807 - 1)
		} else {
			o = 0
		}
		t = *(*int64)(unsafe.Add(b, uint32(a)))
		p = t
		q = base.I64_extend_i32_u(j)<<48 + (s ^ 281474976710656) + 4611404543450677248 | o
	} else {
		k = 0
		p = k
		q = k
	}
	*(*int64)(unsafe.Add(b, uint32(l0))) = p
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = q
	m.G0 = a + 16
	return
}
func Fn2703(m *base.Module, l0 int32, l1 float64) {
	c := m.M
	var o, b, i, d int32
	var j, a, k, l, n, g, h, p, q, e, f int64
	o = m.G0
	b = o - 16
	m.G0 = b
	j = base.I64_reinterpret_f64(l1)
	a = j & 9223372036854775807
	if 9214364837600034815 < uint64(a+-4503599627370496) {
		if uint64(a) < 9218868437227405312 {
			if base.B2i32(a == 0) == 0 {
				l = 0
				i = base.I32_wrap_i64(base.I64_clz(a))
				d = i + 49
				if d <= 63 {
					if d == 0 {
						g = a
						h = l
					} else {
						n = base.I64_extend_i32_u(d)
						g = a << (uint(n) % 64)
						h = int64(uint64(a)>>(uint(base.I64_extend_i32_u(0-d))%64)) | l<<(uint(n)%64)
					}
				} else {
					g = 0
					h = a << (uint(base.I64_extend_i32_u(d)) % 64)
				}
				*(*int64)(unsafe.Add(c, uint32(b))) = g
				*(*int64)(unsafe.Add(c, uint32(b)+8)) = h
				p = *(*int64)(unsafe.Add(c, uint32(b)+8))
				q = *(*int64)(unsafe.Add(c, uint32(b)))
				e = base.I64_extend_i32_u(15361-(i+117)&127)<<48 | (p ^ 281474976710656)
				f = q
			} else {
				k = 0
				e = k
				f = k
			}
		} else {
			e = int64(uint64(a)>>4) | 9223090561878065152
			f = a << 60
		}
	} else {
		e = int64(uint64(a)>>4) + 4323455642275676160
		f = a << 60
	}
	*(*int64)(unsafe.Add(c, uint32(l0))) = f
	*(*int64)(unsafe.Add(c, uint32(l0)+8)) = e | j&int64(-9223372036854775807-1)
	m.G0 = b + 16
	return
}
func Fn2704(m *base.Module, l0 int32, l1 float32) {
	c := m.M
	var q, b, j, a, k, l, d int32
	var n, e, o, p, h, i, r, s, f, g int64
	q = m.G0
	b = q - 16
	m.G0 = b
	j = base.I32_reinterpret_f32(l1)
	a = j & 2147483647
	if 2130706431 < uint32(a+-8388608) {
		if uint32(a) < 2139095040 {
			if a != 0 {
				e = base.I64_extend_i32_u(a)
				o = 0
				k = 63
				l = (base.I32_clz(a) + 56) & k
				d = l + 89
				if d <= k {
					if d == 0 {
						h = e
						i = o
					} else {
						p = base.I64_extend_i32_u(d)
						h = e << (uint(p) % 64)
						i = int64(uint64(e)>>(uint(base.I64_extend_i32_u(0-d))%64)) | o<<(uint(p)%64)
					}
				} else {
					h = 0
					i = e << (uint(base.I64_extend_i32_u(d)) % 64)
				}
				*(*int64)(unsafe.Add(c, uint32(b))) = h
				*(*int64)(unsafe.Add(c, uint32(b)+8)) = i
				r = *(*int64)(unsafe.Add(c, uint32(b)+8))
				s = *(*int64)(unsafe.Add(c, uint32(b)))
				f = r ^ 281474976710656 | base.I64_extend_i32_u(16257-l)<<48
				g = s
			} else {
				n = 0
				f = n
				g = n
			}
		} else {
			f = base.I64_extend_i32_u(a)<<25 | 9223090561878065152
			g = 0
		}
	} else {
		f = base.I64_extend_i32_u(a)<<25 + 4575657221408423936
		g = 0
	}
	*(*int64)(unsafe.Add(c, uint32(l0))) = g
	*(*int64)(unsafe.Add(c, uint32(l0)+8)) = f | base.I64_extend_i32_u(j&-2147483648)<<32
	m.G0 = b + 16
	return
}
