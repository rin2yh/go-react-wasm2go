package p55

import (
	base "github.com/rin2yh/goreact/internal/engine/base"
	_ "github.com/rin2yh/goreact/internal/engine/p54"
	"math"
	"unsafe"
)

func Fn29(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, j, c, k, l, n, o, p int32
	var q, r float64
	var d, s, t, u, v, w, e, x, f int64
	g = m.G0
	b = g - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(h-(b+128)) < 131073 {
		goto b
	}
	Fn937(m, b+128)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	c = j + l1
	q = *(*float64)(unsafe.Add(a, uint32(c)+2120))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = q
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2128)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	s = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	Fn2649(m, b+80, b+48, 70904, 1137896)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto c
	}
	Fn2538(m, 42, 67144)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	Fn1565(m, b+112, b+32, 70640, b+16, 1137968, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	r = *(*float64)(unsafe.Add(a, uint32(c)+2120))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = r
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2128)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	x = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	Fn103(m, b+64, l1, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 2176
	return
}
func Fn30(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, p, q, c, r, s, d, t, e, f, u, v, w, x int32
	var g, h, y, i, z, A, j, B, k, C, l int64
	var D, E, F, G float64
	n = m.G0
	b = n - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(o-(b+96)) < 131073 {
		goto c
	}
	Fn937(m, b+96)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	c = q + l1
	D = *(*float64)(unsafe.Add(a, uint32(c)+2632))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = D
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2640)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	y = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	Fn2649(m, b+48, b+32, 70904, 1138472)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+48))
	i = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*uint8)(unsafe.Add(a, uint32(c)+2624)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(c)+2616)) = E
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto b
	}
	s = 0
	d = *(*int32)(unsafe.Add(a, _consts[2]))
	if d == s {
		goto b
	}
	if uint32(l1) < uint32(d) {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, _consts[4]))
	e = int32(uint32(l1) >> 5)
	f = t + e&134217472 + e&224
	z = *(*int64)(unsafe.Add(a, uint32(f)))
	A = *(*int64)(unsafe.Add(a, uint32(f)+16))
	if z&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(A^-1) == 0 {
		goto b
	}
d:
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = 1
	*(*uint8)(unsafe.Add(a, uint32(u+int32(uint32(l1)>>9)))) = uint8(v)
b:
	F = *(*float64)(unsafe.Add(a, uint32(c)+2648))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = F
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2656)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	B = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	Fn103(m, b+48, l1, b+16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	G = *(*float64)(unsafe.Add(a, uint32(c)+2632))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = G
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2640)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	C = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	Fn103(m, b+48, l1, b)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		l = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
		*(*int64)(unsafe.Add(a, uint32(l0))) = l
		m.G0 = b + 2144
		return
	}
a:
	return
}
func Fn36(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, j, k, l, n, o int32
	var p, c, q, d float64
	var r, s, e, t, u, v, w, x, y, f int64
	g = m.G0
	b = g - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(h-(b+96)) < 131073 {
		goto d
	}
	Fn937(m, b+96)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j != 7 {
		goto b
	}
	p = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(p) == 0 {
		goto e
	}
b:
	r = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	Fn2649(m, b+64, b+32, 87624, 1419776)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	c = *(*float64)(unsafe.Add(a, uint32(b)+64))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = c
	if base.I32_wrap_i64(e) != 7 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(c) == 0 {
		goto c
	}
f:
	t = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	Fn406(m, b+48, l1, b+16)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if n != 7 {
		goto c
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+48))
	if base.I32_trunc_sat_f64_u(q) != 0 {
		goto c
	}
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
c:
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	Fn2649(m, b+64, b, 87608, 1419848)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = *(*float64)(unsafe.Add(a, uint32(b)+64))
	f = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = f
	*(*float64)(unsafe.Add(a, uint32(l2))) = d
	if base.I32_wrap_i64(f) != 7 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(d) != 0 {
		goto b
	}
e:
	m.G0 = b + 2144
	return
a:
	return
}
func Fn48(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, b, p, q, r, s, d, e int32
	var f, t, u, v, w, x, y, c, z, A, B, C, g, D, E, h int64
	var i int64
	var j, F, k, l, n float64
	o = m.G0
	b = o - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(p-(b+80)) < 131073 {
		goto b
	}
	Fn937(m, b+80)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	Fn450(m, b+64, l1, b+48)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l2))) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	Fn450(m, b+64, l1, b+32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = c
	z = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l3))) = z
	if c == 0 {
		goto d
	}
	j = *(*float64)(unsafe.Add(a, uint32(l3)))
	if c != 7 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(j) != 0 {
		goto c
	}
d:
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	d = Fn2630(m, b, 98320, 4)
	a = m.M
	F = *(*float64)(unsafe.Add(a, uint32(l2)))
	if d != 0 {
		goto e
	}
	k = F
f:
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if d != 0 {
		goto g
	}
	g = C
h:
	i = g
	n = k
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*float64)(unsafe.Add(a, uint32(l0))) = n
	m.G0 = b + 2128
	return
a:
	return
c:
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	e = Fn2630(m, b+16, 98320, 4)
	a = m.M
	if e != 0 {
		goto j
	}
	l = j
k:
	if e != 0 {
		goto l
	}
	h = c
m:
	i = h
	n = l
	goto i
e:
	k = float64(0)
	goto f
g:
	g = 7
	goto h
j:
	l = float64(0)
	goto k
l:
	h = 7
	goto m
}
func Fn74(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, j, c, k, l, n, o, p int32
	var q, r, s float64
	var d, e, t, u, v, w, f int64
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
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[5]))))
	if k != 1 {
		goto c
	}
	q = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[6])))
	if base.F64_ne(q, float64(3)) != 0 {
		goto c
	}
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[5]))) = uint8(l)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[6]))) = 0
	r = *(*float64)(unsafe.Add(a, uint32(c)+1624))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = r
	s = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[7])))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = s
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[8]))))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1632)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	t = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	Fn66(m, b+32, l1, b+16, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[5]))) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[6]))) = 4616189618054758400
c:
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto d
	}
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
e:
	m.G0 = b + 2128
	return
b:
	return
d:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	goto e
}
func Fn90(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, n, c, o, p, q int32
	var r, d, s, t, u, e float64
	var h, v, f, i, w, x, y, z, A, B, g int64
	j = m.G0
	b = j - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+96)) < 131073 {
		goto b
	}
	Fn937(m, b+96)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 37
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(l1)
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	c = n + l1
	r = *(*float64)(unsafe.Add(a, uint32(c)+2744))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = r
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2752)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	v = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	Fn2649(m, b+64, b+32, 69016, 1359872)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+72))
	d = *(*float64)(unsafe.Add(a, uint32(b)+64))
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2752)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	s = *(*float64)(unsafe.Add(a, uint32(c)+2744))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = s
	w = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2832)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	t = *(*float64)(unsafe.Add(a, uint32(c)+2824))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = t
	if i == 0 {
		goto d
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	Fn1565(m, b+48, b+16, 69016, b, 1359944, 1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if base.I32_wrap_i64(f) != 7 {
		g = f
		e = d
		goto c
	}
	if base.I32_trunc_sat_f64_u(d) != 0 {
		g = f
		e = d
		goto c
	}
	B = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2832)))
	u = *(*float64)(unsafe.Add(a, uint32(c)+2824))
	g = B
	e = u
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 2144
	return
a:
	return
d:
	Fn2538(m, 42, 67144)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn91(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, i, c, j, k, l int32
	var n, o, p, q float64
	var d, r, s, e, t, u, v, w, x int64
	f = m.G0
	b = f - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(g-(b+96)) < 131073 {
		goto b
	}
	Fn937(m, b+96)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	c = i + l1
	n = *(*float64)(unsafe.Add(a, uint32(c)+2744))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = n
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2752)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	r = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	Fn2649(m, b+64, b+32, 69024, 1360016)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+64))
	s = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*float64)(unsafe.Add(a, uint32(l0))) = o
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2752)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	p = *(*float64)(unsafe.Add(a, uint32(c)+2744))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = p
	t = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[9]))))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	q = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[10])))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = q
	if e != 0 {
		goto c
	}
	Fn2538(m, 42, 67144)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	u = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn1565(m, b+48, b+16, 69024, b, 1360088, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.G0 = b + 2144
	return
}
func Fn93(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, o, c, p, q, r, s int32
	var t, u, e, f, v float64
	var d, g, w, h, x, y, i, z, j int64
	k = m.G0
	b = k - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(l-(b+128)) < 131073 {
		goto c
	}
	Fn937(m, b+128)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
c:
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	c = o + l1
e:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[11]))))
	if p != 7 {
		goto f
	}
	t = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[12])))
	if base.I32_trunc_sat_f64_u(t) == 0 {
		goto d
	}
f:
	u = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[13])))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = u
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	w = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	Fn1727(m, b+96, b+48, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+104))
	if 1 < uint64(h+-1) {
		goto g
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+96))
	f = float64(0)
	if base.F64_gt(e, f)|base.F64_lt(e, f) != 1 {
		goto a
	}
d:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	m.G0 = b + 2176
	return
b:
	return
a:
	v = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[12])))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = v
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[11]))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	z = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	Fn94(m, b+64, l1, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto e
g:
	if h == 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	r = Fn2524(m, b+16)
	a = m.M
	if r != 0 {
		goto d
	}
	goto a
	goto a
}
func Fn111(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, s, t, c, u, d, v, e, f, w, x, y, z, g int32
	var A, h, i, B, C, D, E, F int32
	var G, j float64
	var k, H, I, J, K, L, N, l, n, o, O, P, p int64
	q = m.G0
	b = q - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(r-(b+80)) < 131073 {
		goto c
	}
	Fn937(m, b+80)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	c = t + l1
	G = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+2136)) = G
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+2144)) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto b
	}
	u = 0
	d = *(*int32)(unsafe.Add(a, _consts[2]))
	if d == u {
		goto b
	}
	if uint32(l1) < uint32(d) {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, _consts[4]))
	e = int32(uint32(l1) >> 5)
	f = v + e&134217472 + e&224
	H = *(*int64)(unsafe.Add(a, uint32(f)))
	I = *(*int64)(unsafe.Add(a, uint32(f)+16))
	if H&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(I^-1) == 0 {
		goto b
	}
e:
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(w+int32(uint32(l1)>>9)))) = uint8(x)
b:
	y = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+2160)) = uint8(y)
	*(*int64)(unsafe.Add(a, uint32(c)+2152)) = 0
	z = 0
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	if g == z {
		goto d
	}
	if uint32(l1) < uint32(g) {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, _consts[4]))
	h = int32(uint32(l1) >> 5)
	i = A + h&134217472 + h&224
	J = *(*int64)(unsafe.Add(a, uint32(i)))
	K = *(*int64)(unsafe.Add(a, uint32(i)+16))
	if J&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(K^-1) == 0 {
		goto d
	}
f:
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(B+int32(uint32(l1)>>9)))) = uint8(C)
d:
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn2649(m, b+64, b+32, 87720, 1128464)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+64))
	l = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = l
	*(*float64)(unsafe.Add(a, uint32(l2))) = j
	switch base.I32_wrap_i64(l) {
	case 0:
		goto g
	default:
	case 7:
		goto h
	}
i:
	n = 7
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	Fn1565(m, b+64, b+16, 87856, b, 1128536, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
j:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	m.G0 = b + 2128
	return
a:
	return
h:
	if base.I32_trunc_sat_f64_u(j) == 0 {
		goto j
	}
	goto i
g:
	Fn2538(m, 42, 67144)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn114(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, f, g, h, i, j, k, l int32
	var n, o, p, q, c, r, s, t, u, v, w, x, d int64
	var y float64
	e = m.G0
	b = e - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(f-(b+112)) < 131073 {
		goto b
	}
	Fn937(m, b+112)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	n = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	Fn2649(m, b+96, b+48, 68768, 1117880)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	Fn2649(m, b+80, b+32, 69560, 1117952)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = c
	r = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l2))) = r
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	if base.I32_wrap_i64(c) != 0 {
		goto c
	}
	y = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(y) != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
c:
	j = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if j != 0 {
		goto d
	}
	Fn2538(m, 42, 67144)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn1565(m, b+64, b+16, 69560, b, 1118024, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	m.G0 = b + 2160
	return
}
func Fn115(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, j, k, l, n, o, p, q int32
	var r, s, t, u, v, w, c, d, x, y, e, f, z, A, B, C int64
	g = m.G0
	b = g - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(h-(b+144)) < 131073 {
		goto b
	}
	Fn937(m, b+144)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	k = *(*int32)(unsafe.Add(a, uint32(j+l1)))
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	Fn108(m, b+128, k, b+80, b+64)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l2))) = w
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n != 0 {
		goto c
	}
	Fn2538(m, 42, 67144)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	c = 1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	Fn1565(m, b+128, b+48, 30944, b+32, 1117592, 1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = 7
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	Fn1565(m, b+128, b+16, 87608, b, 1117664, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	m.G0 = b + 2192
	return
}
func Fn120(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o, p int32
	var q, r, e float64
	var f, g, s, t, d, u, v, w, x, y, h int64
	i = m.G0
	b = i - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(j-(b+144)) < 131073 {
		goto b
	}
	Fn937(m, b+144)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = l + l1
	q = *(*float64)(unsafe.Add(a, uint32(c)+2632))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = q
	r = *(*float64)(unsafe.Add(a, uint32(c)+2616))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = r
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2640)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2624)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	s = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	Fn104(m, b+96, l1, b+64, b+48)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = *(*float64)(unsafe.Add(a, uint32(c)+2648))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = e
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2656)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	u = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	Fn2649(m, b+96, b+32, 70904, 1423808)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	Fn104(m, b+80, l1, b+16, b)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		h = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
		*(*int64)(unsafe.Add(a, uint32(l0))) = h
		m.G0 = b + 2192
		return
	}
a:
	return
}
func Fn149(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, p, q, r, s, e, f, g, t, h, u int32
	var i, v, w, x, y, z, A, B, C, j int64
	var D, c, k, d, l float64
	n = m.G0
	b = n - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(o-(b+80)) < 131073 {
		goto b
	}
	Fn937(m, b+80)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	Fn2649(m, b+48, b+32, 87584, 1341800)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+56))
	if x != 1 {
		goto c
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+48))
	if base.F64_eq(D, float64(30)) != 0 {
		goto d
	}
c:
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	Fn2649(m, b+64, b+16, 87808, 1341872)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+72))
	if A == 1 {
		e = b + 64
		goto e
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	Fn1035(m, b+48, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = b + 48
e:
	c = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto f
	}
	g = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
g:
	if g&33554432 == 0 {
		goto h
	}
d:
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	h = t + l1
	u = 2
	*(*uint8)(unsafe.Add(a, uint32(h)+3632)) = uint8(u)
	*(*int64)(unsafe.Add(a, uint32(h)+3624)) = 4607182418800017408
h:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	m.G0 = b + 2128
	return
a:
	return
f:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		f = 0
		goto i
	}
	k = float64(4.294967296e+09)
	d = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), k)), c)
	if base.F64_lt(d, float64(0)) != 0 {
		goto j
	}
	l = d
k:
	f = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
i:
	g = f
	goto g
j:
	l = base.F64_add(d, k)
	goto k
}
func Fn171(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, b, l, n, o, c, p, q, r, s, e, f, g int32
	var t, u, v, w float64
	var h, x, d, i, j, y, z, A, B, C, D, E, F, G, H int64
	k = m.G0
	b = k - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(l-(b+176)) < 131073 {
		goto b
	}
	Fn937(m, b+176)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	c = o + l1
	t = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = t
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x
	Fn172(m, b+160, p, b+80)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	u = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = u
	v = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = v
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	y = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn1716(m, b+112, b+64, b+48, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if s == 0 {
		goto d
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	e = b + 16
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f < 6 {
		goto c
	}
	if f&2147483519 == 67 {
		goto c
	}
	w = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(w) != 0) != 0 {
		g = e
		goto e
	}
c:
	g = b
e:
	E = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
f:
	m.G0 = b + 2224
	return
a:
	return
d:
	G = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	goto f
}
func Fn192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, e, d, l, f, n, o, p, q int32
	var r, s float64
	var t, g, u, v, w, x, y, c, z, A, B, C, D, E, h int64
	i = m.G0
	b = i - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(j-(b+192)) < 131073 {
		goto b
	}
	Fn937(m, b+192)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	d = e + l1
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	f = e + l
	r = *(*float64)(unsafe.Add(a, uint32(f)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = r
	t = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = t
	s = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = s
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	u = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	Fn2649(m, b+144, b+80, 67128, 1077200)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	Fn1727(m, b+128, b+64, b+48)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	z = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	Fn1716(m, b+96, b+32, b+16, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
d:
	m.G0 = b + 2240
	return
a:
	return
c:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	goto d
}
func Fn198(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, j, k, f, l, n, o, p, c, d, e int32
	var q, r float64
	var g, s, t, u, v, w, x, y, z, A, B, C, D, E, F, G int64
	h = m.G0
	b = h - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(i-(b+160)) < 131073 {
		goto b
	}
	Fn937(m, b+160)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	f = k + l1
	q = *(*float64)(unsafe.Add(a, uint32(f)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = q
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	s = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	Fn2649(m, b+128, b+80, 69016, 1093616)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	Fn2649(m, b+112, b+64, 71640, 1093688)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	Fn1727(m, b+96, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto d
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(r) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	D = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
f:
	m.G0 = b + 2208
	return
a:
	return
d:
	F = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	goto f
}
func Fn199(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var H, b, I, J, i, t, K, u, L, v, w, j, f, N, O, P int32
	var Q, g, R, S, h, x, y, z, d, T, A, U, V, c, W, e int32
	var k, B, l, X, Y, Z, n, o, p, aa, ab, C, D, ac, ad, q int32
	var r, s int32
	var ae, af, ag, ah float64
	var ai, E, F, aj, G, ak, al, am, an, ao, ap, aq, ar, as, at, au int64
	H = m.G0
	b = H - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(I-(b+112)) < 131073 {
		goto a
	}
	Fn937(m, b+112)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
a:
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	t = i + l1
	ae = *(*float64)(unsafe.Add(a, uint32(t)+56))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(t)+64)))
	af = *(*float64)(unsafe.Add(a, uint32(l4)))
	ai = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	u = b + 96
	L = 2
	v = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[16]))))
	j = v * 12
	f = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[17])))
	N = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[18])))
	if uint32(N) <= uint32(f) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[17]))) = f + w
	O = *(*int32)(unsafe.Add(a, _consts[19]))
	P = 7
	*(*uint8)(unsafe.Add(a, uint32(O+int32(uint32(f)>>4)))) = uint8(P)
	g = f
e:
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(u))) = base.F64_convert_i32_u(g)
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	h = S + g
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(L)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(R)
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = 65536
	x = g + 16
	y = 2147483647
	if uint32(x) < uint32(y) {
		goto f
	}
	z = y
g:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = z
	ag = *(*float64)(unsafe.Add(a, uint32(b)+96))
	d = i + base.I32_trunc_sat_f64_u(ag)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(K)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(ai)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = af
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = ae
	T = 2
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(T)
	A = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[20])))
	if A != 0 {
		goto h
	}
	U = 0
	V = m.G0
	c = V - 32
	m.G0 = c
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	e = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[21])))
	k = Fn2609(m, e, e)
	a = m.M
	B = e << 3
	if B == U {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	X = *(*int32)(unsafe.Add(a, uint32(l+k)+4))
	base.MemoryCopy(m, l+X, l+72440, B)
i:
	if e < 1 {
		goto j
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	n = 72440
	o = Y
	p = Z
k:
	E = *(*int64)(unsafe.Add(a, uint32(p+n)))
	if E&-8796093022208 != -1618481116086272 {
		C = p
		goto l
	}
	aa = Fn2618(m, base.I32_wrap_i64(E))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_convert_i32_u(aa)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = F
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = F
	aj = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = aj
	Fn2615(m, k, o, c)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	C = ab
l:
	D = o + 1
	if e != D {
		n = n + 8
		o = D
		p = C
		goto k
	}
j:
	m.G0 = c + 32
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(k)
	G = 72
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	ak = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = am
	Fn1490(m, b+64, b+48, 1054736, b+32)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
m:
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ad == 0 {
		goto n
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	q = b + 16
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if r < 6 {
		goto c
	}
	if r&2147483519 == 67 {
		goto c
	}
	ah = *(*float64)(unsafe.Add(a, uint32(q)))
	if base.B2i32(r != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ah) != 0) != 0 {
		s = q
		goto o
	}
c:
	s = b
o:
	ar = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
p:
	m.G0 = b + 2160
	return
b:
	return
d:
	Q = Fn2540(m, w, 7)
	a = m.M
	g = Q
	goto e
f:
	z = x
	goto g
h:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(A)
	goto m
n:
	at = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	goto p
}
func Fn220(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, b, h, i, j, c, k, l, n, o, p int32
	var d, q, r, s, t, e, u, v, w, x, y, z, f int64
	var A, B float64
	g = m.G0
	b = g - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(h-(b+96)) < 131073 {
		goto b
	}
	Fn937(m, b+96)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	c = j + l1
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	A = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = A
	if d == 0 {
		goto c
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	Fn1565(m, b+64, b+48, 98120, b+32, 1304216, 1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	B = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = B
	if e == 0 {
		goto d
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	x = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn1565(m, b+64, b+16, 98136, b, 1304288, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto e
	}
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
f:
	m.G0 = b + 2144
	return
a:
	return
d:
	Fn2538(m, 42, 67144)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
e:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	goto f
}
func Fn222(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, k, l, n, g, e, I, J, K, L, c, N, f int32
	var o, p, O, q, P, r, s, Q, d, R, t, S, u, v, T, U int32
	var V, w, x, W, y, X, z, A, Y, Z, aa, ab, B, ac, C, ad int32
	var h, i, j int32
	var D, E, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int64
	var aq, ar, as float64
	F = m.G0
	b = F - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(G-(b+48)) < 131073 {
		goto c
	}
	Fn937(m, b+48)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto e
	}
c:
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	l = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[16]))))
	g = l * 12
	e = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[17])))
	I = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[18])))
	if uint32(I) <= uint32(e) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[17]))) = e + n
	J = *(*int32)(unsafe.Add(a, _consts[19]))
	K = 37
	*(*uint8)(unsafe.Add(a, uint32(J+int32(uint32(e)>>4)))) = uint8(K)
	c = e
g:
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(N+c))) = l1
	f = c + 32
	o = 0
h:
	p = 0
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	q = O + f
	*(*uint8)(unsafe.Add(a, uint32(q+-16))) = uint8(p)
	D = 0
	*(*int64)(unsafe.Add(a, uint32(q+-24))) = D
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	r = P + f
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(r+-8))) = D
	s = o + 2
	if 2 != s {
		f = f + 32
		o = s
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(Q+c)+4)) = 2
	d = k + c
	aq = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = aq
	E = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(E)
	if uint32(base.I32_wrap_i64(E)) < 3 {
		goto a
	}
	R = 0
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	if t == R {
		goto a
	}
	if uint32(c) < uint32(t) {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, _consts[4]))
	u = int32(uint32(c) >> 5)
	v = S + u&134217472 + u&224
	ae = *(*int64)(unsafe.Add(a, uint32(v)))
	af = *(*int64)(unsafe.Add(a, uint32(v)+16))
	if ae&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(af^-1) == 0 {
		goto a
	}
i:
	T = *(*int32)(unsafe.Add(a, _consts[3]))
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(T+int32(uint32(c)>>9)))) = uint8(U)
a:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	w = k + V
	ar = *(*float64)(unsafe.Add(a, uint32(w)+280))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w)+288)))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(x)
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = ar
	if uint32(x) < 3 {
		goto b
	}
	W = 0
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	if y == W {
		goto b
	}
	if uint32(c) < uint32(y) {
		goto j
	}
	X = *(*int32)(unsafe.Add(a, _consts[4]))
	z = int32(uint32(c) >> 5)
	A = X + z&134217472 + z&224
	ag = *(*int64)(unsafe.Add(a, uint32(A)))
	ah = *(*int64)(unsafe.Add(a, uint32(A)+16))
	if ag&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ah^-1) == 0 {
		goto b
	}
j:
	Y = *(*int32)(unsafe.Add(a, _consts[3]))
	Z = 1
	*(*uint8)(unsafe.Add(a, uint32(Y+int32(uint32(c)>>9)))) = uint8(Z)
b:
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[22]))
	B = Fn2518(m, aa, 6)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	C = B + ac
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(C))) = ab + 31
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(B)
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ad == 0 {
		goto k
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = al
	h = b + 16
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if i < 6 {
		goto d
	}
	if i&2147483519 == 67 {
		goto d
	}
	as = *(*float64)(unsafe.Add(a, uint32(h)))
	if base.B2i32(i != 7)|base.B2i32(base.I32_trunc_sat_f64_u(as) != 0) != 0 {
		j = h
		goto l
	}
d:
	j = b
l:
	am = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = an
m:
	m.G0 = b + 2096
	return
e:
	return
f:
	L = Fn2540(m, n, 37)
	a = m.M
	c = L
	goto g
k:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ap
	goto m
}
func Fn226(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, b, i, j, k, f, l, n, o, p, c, d, e int32
	var q, r float64
	var g, s, t, u, v, w, x, y, z, A, B, C, D, E, F, G int64
	var H, I int64
	h = m.G0
	b = h - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(i-(b+176)) < 131073 {
		goto b
	}
	Fn937(m, b+176)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	f = k + l1
	q = *(*float64)(unsafe.Add(a, uint32(f)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = q
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	s = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	Fn2649(m, b+144, b+96, 69016, 1093184)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	Fn2649(m, b+128, b+80, 71600, 1093256)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	Fn1716(m, b+112, b+64, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto d
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(r) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	F = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
f:
	m.G0 = b + 2224
	return
a:
	return
d:
	H = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	goto f
}
func Fn228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, j, k, f, l, n, o, p, c, d, e int32
	var q, r float64
	var g, s, t, u, v, w, x, y, z, A, B, C, D, E, F, G int64
	h = m.G0
	b = h - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(i-(b+160)) < 131073 {
		goto b
	}
	Fn937(m, b+160)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	f = k + l1
	q = *(*float64)(unsafe.Add(a, uint32(f)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = q
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	s = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	Fn2649(m, b+128, b+80, 69016, 1101104)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	Fn2649(m, b+112, b+64, 73328, 1101176)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	Fn1727(m, b+96, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto d
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(r) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	D = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
f:
	m.G0 = b + 2208
	return
a:
	return
d:
	F = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	goto f
}
func Fn243(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var T, d, U, V, W, j, k, h, f, X, Y, Z, aa, b, ab, g int32
	var l, n, ac, o, ad, p, i, ae, af, q, ag, c, ah, r, ai, s int32
	var t, aj, ak, al, e, u, am, v, an, ao, w, ap, x, y, aq, ar int32
	var as, z, at, A, au, av, B, aw, C, D, ax, ay, az, E, aA, F int32
	var aB, aC, G, aD, H, I, aE, aF, aG, J, aH, K, aI, aJ, L, aK int32
	var N, O, aL, aM, aN, P, aO, Q int32
	var R, S, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int64
	var aZ float64
	T = m.G0
	d = T - 2048
	m.G0 = d
	if 33030144 <= uint32(d) {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(U-d) < 131073 {
		goto b
	}
	Fn937(m, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto g
	}
b:
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	j = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[16]))))
	h = j * 12
	f = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[17])))
	X = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[18])))
	if uint32(X) <= uint32(f) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[17]))) = f + k
	Y = *(*int32)(unsafe.Add(a, _consts[19]))
	Z = 37
	*(*uint8)(unsafe.Add(a, uint32(Y+int32(uint32(f)>>4)))) = uint8(Z)
	b = f
i:
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ab+b))) = l1
	g = b + 32
	l = 0
j:
	n = 0
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	o = ac + g
	*(*uint8)(unsafe.Add(a, uint32(o+-16))) = uint8(n)
	R = 0
	*(*int64)(unsafe.Add(a, uint32(o+-24))) = R
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	p = ad + g
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(n)
	*(*int64)(unsafe.Add(a, uint32(p+-8))) = R
	i = l + 2
	if 4 != i {
		g = g + 32
		l = i
		goto j
	}
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	q = af + b + i<<4
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+16)) = uint8(ae)
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ag+b)+4)) = 5
	c = W + b
	aZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = aZ
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(S)
	if uint32(base.I32_wrap_i64(S)) < 3 {
		goto a
	}
	ah = 0
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	if r == ah {
		goto a
	}
	if uint32(b) < uint32(r) {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, _consts[4]))
	s = int32(uint32(b) >> 5)
	t = ai + s&134217472 + s&224
	aP = *(*int64)(unsafe.Add(a, uint32(t)))
	aQ = *(*int64)(unsafe.Add(a, uint32(t)+16))
	if aP&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(b)>>4)))%64))&(aQ^-1) == 0 {
		goto a
	}
k:
	aj = *(*int32)(unsafe.Add(a, _consts[3]))
	ak = 1
	*(*uint8)(unsafe.Add(a, uint32(aj+int32(uint32(b)>>9)))) = uint8(ak)
a:
	al = 0
	e = *(*int32)(unsafe.Add(a, _consts[22]))
	u = Fn2518(m, al, 6)
	a = m.M
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	v = u + am
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(v))) = e + 356
	an = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(an)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = base.F64_convert_i32_u(u)
	ao = 0
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	if w == ao {
		goto c
	}
	if uint32(b) < uint32(w) {
		goto l
	}
	ap = *(*int32)(unsafe.Add(a, _consts[4]))
	x = int32(uint32(b) >> 5)
	y = ap + x&134217472 + x&224
	aR = *(*int64)(unsafe.Add(a, uint32(y)))
	aS = *(*int64)(unsafe.Add(a, uint32(y)+16))
	if aR&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(b)>>4)))%64))&(aS^-1) == 0 {
		goto c
	}
l:
	aq = *(*int32)(unsafe.Add(a, _consts[3]))
	ar = 1
	*(*uint8)(unsafe.Add(a, uint32(aq+int32(uint32(b)>>9)))) = uint8(ar)
c:
	as = 0
	z = Fn2518(m, as, 6)
	a = m.M
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	A = z + at
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(A))) = e + 357
	au = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(au)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = base.F64_convert_i32_u(z)
	av = 0
	B = *(*int32)(unsafe.Add(a, _consts[2]))
	if B == av {
		goto d
	}
	if uint32(b) < uint32(B) {
		goto m
	}
	aw = *(*int32)(unsafe.Add(a, _consts[4]))
	C = int32(uint32(b) >> 5)
	D = aw + C&134217472 + C&224
	aT = *(*int64)(unsafe.Add(a, uint32(D)))
	aU = *(*int64)(unsafe.Add(a, uint32(D)+16))
	if aT&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(b)>>4)))%64))&(aU^-1) == 0 {
		goto d
	}
m:
	ax = *(*int32)(unsafe.Add(a, _consts[3]))
	ay = 1
	*(*uint8)(unsafe.Add(a, uint32(ax+int32(uint32(b)>>9)))) = uint8(ay)
d:
	az = 0
	E = Fn2518(m, az, 6)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	F = E + aA
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(F))) = e + 358
	aB = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aB)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = base.F64_convert_i32_u(E)
	aC = 0
	G = *(*int32)(unsafe.Add(a, _consts[2]))
	if G == aC {
		goto e
	}
	if uint32(b) < uint32(G) {
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, _consts[4]))
	H = int32(uint32(b) >> 5)
	I = aD + H&134217472 + H&224
	aV = *(*int64)(unsafe.Add(a, uint32(I)))
	aW = *(*int64)(unsafe.Add(a, uint32(I)+16))
	if aV&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(b)>>4)))%64))&(aW^-1) == 0 {
		goto e
	}
n:
	aE = *(*int32)(unsafe.Add(a, _consts[3]))
	aF = 1
	*(*uint8)(unsafe.Add(a, uint32(aE+int32(uint32(b)>>9)))) = uint8(aF)
e:
	aG = 0
	J = Fn2518(m, aG, 6)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, _consts[0]))
	K = J + aH
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(K))) = e + 363
	aI = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(aI)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = base.F64_convert_i32_u(J)
	aJ = 0
	L = *(*int32)(unsafe.Add(a, _consts[2]))
	if L == aJ {
		goto f
	}
	if uint32(b) < uint32(L) {
		goto o
	}
	aK = *(*int32)(unsafe.Add(a, _consts[4]))
	N = int32(uint32(b) >> 5)
	O = aK + N&134217472 + N&224
	aX = *(*int64)(unsafe.Add(a, uint32(O)))
	aY = *(*int64)(unsafe.Add(a, uint32(O)+16))
	if aX&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(b)>>4)))%64))&(aY^-1) == 0 {
		goto f
	}
o:
	aL = *(*int32)(unsafe.Add(a, _consts[3]))
	aM = 1
	*(*uint8)(unsafe.Add(a, uint32(aL+int32(uint32(b)>>9)))) = uint8(aM)
f:
	aN = 0
	P = Fn2518(m, aN, 6)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = P + aO
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(Q))) = e + 364
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(P)
	m.G0 = d + 2048
	return
g:
	return
h:
	aa = Fn2540(m, k, 37)
	a = m.M
	b = aa
	goto i
}
func Fn245(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, n, c, o, p, e, f, g int32
	var q, r, s float64
	var d, h, i, t, u, v, w, x, y, z, A, B, C int64
	j = m.G0
	b = j - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+144)) < 131073 {
		goto a
	}
	Fn937(m, b+144)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	c = n + l1
	q = *(*float64)(unsafe.Add(a, uint32(c)+2984))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = q
	r = *(*float64)(unsafe.Add(a, uint32(c)+440))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = r
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2992)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+448)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	t = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	Fn1716(m, b+96, b+64, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto d
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	e = b + 16
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f < 6 {
		goto c
	}
	if f&2147483519 == 67 {
		goto c
	}
	s = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(s) != 0) != 0 {
		g = e
		goto e
	}
c:
	g = b
e:
	z = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
f:
	m.G0 = b + 2192
	return
b:
	return
d:
	B = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	goto f
}
func Fn254(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, k, l, n int32
	var c, o, p, d, q, r, s, t, u, v, w, x, y, z, e int64
	var f float64
	g = m.G0
	b = g - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(h-(b+128)) < 131073 {
		goto b
	}
	Fn937(m, b+128)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	o = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	Fn2649(m, b+64, b+48, 87736, 1239416)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	d = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	f = *(*float64)(unsafe.Add(a, uint32(b)+64))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = f
	if base.I32_wrap_i64(d) != 7 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(f) == 0 {
		goto d
	}
c:
	q = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	Fn2649(m, b+80, b+32, 96328, 1239488)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
d:
	u = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn416(m, b+64, l1, b+16, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto e
	}
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
f:
	m.G0 = b + 2176
	return
a:
	return
e:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	goto f
}
func Fn270(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var G, b, H, I, s, J, t, u, i, e, K, L, N, O, f, P int32
	var Q, g, v, w, x, y, h, R, S, z, T, U, c, V, d, j int32
	var A, k, W, X, Y, l, n, o, Z, aa, B, C, ab, ac, p, q int32
	var r int32
	var ad, ae float64
	var D, E, af, F, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int64
	G = m.G0
	b = G - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(H-(b+112)) < 131073 {
		goto a
	}
	Fn937(m, b+112)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
a:
	s = b + 96
	J = 2
	t = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[16]))))
	i = t * 12
	e = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[17])))
	K = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[18])))
	if uint32(K) <= uint32(e) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[17]))) = e + u
	L = *(*int32)(unsafe.Add(a, _consts[19]))
	N = 7
	*(*uint8)(unsafe.Add(a, uint32(L+int32(uint32(e)>>4)))) = uint8(N)
	f = e
e:
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(s))) = base.F64_convert_i32_u(f)
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	g = Q + f
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(J)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(P)
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = 65536
	v = f + 16
	w = 2147483647
	if uint32(v) < uint32(w) {
		goto f
	}
	x = w
g:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = x
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = *(*float64)(unsafe.Add(a, uint32(b)+96))
	h = y + base.I32_trunc_sat_f64_u(ad)
	R = 7
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(R)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 0
	S = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(S)
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[24])))
	if z != 0 {
		goto h
	}
	T = 0
	U = m.G0
	c = U - 32
	m.G0 = c
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	d = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[25])))
	j = Fn2609(m, d, d)
	a = m.M
	A = d << 3
	if A == T {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	W = *(*int32)(unsafe.Add(a, uint32(k+j)+4))
	base.MemoryCopy(m, k+W, k+70936, A)
i:
	if d < 1 {
		goto j
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	l = 70936
	n = X
	o = Y
k:
	D = *(*int64)(unsafe.Add(a, uint32(o+l)))
	if D&-8796093022208 != -1618481116086272 {
		B = o
		goto l
	}
	Z = Fn2618(m, base.I32_wrap_i64(D))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_convert_i32_u(Z)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = E
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = E
	af = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = af
	Fn2615(m, j, n, c)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	B = aa
l:
	C = n + 1
	if d != C {
		l = l + 8
		n = C
		o = B
		goto k
	}
j:
	m.G0 = c + 32
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(j)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	ag = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	Fn1490(m, b+64, b+48, 1054088, b+32)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
m:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ac == 0 {
		goto n
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = am
	p = b + 16
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if q < 6 {
		goto c
	}
	if q&2147483519 == 67 {
		goto c
	}
	ae = *(*float64)(unsafe.Add(a, uint32(p)))
	if base.B2i32(q != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ae) != 0) != 0 {
		r = p
		goto o
	}
c:
	r = b
o:
	an = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
p:
	m.G0 = b + 2160
	return
b:
	return
d:
	O = Fn2540(m, u, 7)
	a = m.M
	f = O
	goto e
f:
	x = v
	goto g
h:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(z)
	goto m
n:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aq
	goto p
}
func Fn271(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, j, k, f, l, n, o, p, c, d, e int32
	var q, r float64
	var g, s, t, u, v, w, x, y, z, A, B, C, D, E, F, G int64
	h = m.G0
	b = h - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(i-(b+160)) < 131073 {
		goto b
	}
	Fn937(m, b+160)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	f = k + l1
	q = *(*float64)(unsafe.Add(a, uint32(f)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = q
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	s = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	Fn2649(m, b+128, b+80, 69016, 1089728)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	Fn2649(m, b+112, b+64, 71264, 1089800)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	Fn1727(m, b+96, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto d
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(r) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	D = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
f:
	m.G0 = b + 2208
	return
a:
	return
d:
	F = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	goto f
}
func Fn306(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, b, i, j, k, f, l, n, o, p, c, d, e int32
	var q, r float64
	var g, s, t, u, v, w, x, y, z, A, B, C, D, E, F, G int64
	var H, I int64
	h = m.G0
	b = h - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(i-(b+176)) < 131073 {
		goto b
	}
	Fn937(m, b+176)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	f = k + l1
	q = *(*float64)(unsafe.Add(a, uint32(f)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = q
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	s = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	Fn2649(m, b+144, b+96, 69016, 1090520)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	Fn2649(m, b+128, b+80, 71336, 1090592)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	Fn1716(m, b+112, b+64, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto d
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(r) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	F = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
f:
	m.G0 = b + 2224
	return
a:
	return
d:
	H = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	goto f
}
func Fn307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, b, i, j, k, f, l, n, o, p, c, d, e int32
	var q, r float64
	var g, s, t, u, v, w, x, y, z, A, B, C, D, E, F, G int64
	var H, I int64
	h = m.G0
	b = h - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(i-(b+176)) < 131073 {
		goto b
	}
	Fn937(m, b+176)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	f = k + l1
	q = *(*float64)(unsafe.Add(a, uint32(f)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = q
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	s = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	Fn2649(m, b+144, b+96, 69016, 1091240)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	Fn2649(m, b+128, b+80, 71416, 1091312)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	Fn1716(m, b+112, b+64, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto d
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(r) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	F = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
f:
	m.G0 = b + 2224
	return
a:
	return
d:
	H = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	goto f
}
func Fn316(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, h, i, c, j, k, l, n int32
	var o float64
	var d, p, q, r, s, t, u, v, w, x, e int64
	f = m.G0
	b = f - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(g-(b+128)) < 131073 {
		goto b
	}
	Fn937(m, b+128)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	c = i + l1
	o = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = o
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	p = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	Fn2649(m, b+96, b+48, 99248, 1243808)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	Fn2649(m, b+80, b+32, 87400, 1243880)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn1727(m, b+64, b+16, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto c
	}
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
d:
	m.G0 = b + 2176
	return
a:
	return
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	goto d
}
func Fn327(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, b, i, j, k, l, f, n, o, c, d, e int32
	var p, q float64
	var g, r, s, t, u, v, w, x, y, z, A, B, C, D int64
	h = m.G0
	b = h - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(i-(b+128)) < 131073 {
		goto b
	}
	Fn937(m, b+128)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	Fn325(m, b+112, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	f = l + l1
	p = *(*float64)(unsafe.Add(a, uint32(f)+2840))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = p
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+2848)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	r = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	t = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	Fn328(m, b+80, l1, b+64, b+48, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto d
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	q = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(q) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	A = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
f:
	m.G0 = b + 2176
	return
a:
	return
d:
	C = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	goto f
}
func Fn335(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var f, b, g, h, i, j, k, c, d, e int32
	var l, n, o, p, q, r, s, t, u, v, w, x, y, z, A, B int64
	var C float64
	f = m.G0
	b = f - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(g-(b+144)) < 131073 {
		goto b
	}
	Fn937(m, b+144)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	Fn325(m, b+128, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	Fn330(m, b+96, l1, b+80, b+64, b+48, b+32)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k == 0 {
		goto d
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	C = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(C) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	y = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
f:
	m.G0 = b + 2192
	return
a:
	return
d:
	A = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	goto f
}
func Fn338(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, n, c, o, p, e, f, g int32
	var q, r, s float64
	var d, h, i, t, u, v, w, x, y, z, A, B, C int64
	j = m.G0
	b = j - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+144)) < 131073 {
		goto a
	}
	Fn937(m, b+144)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	c = n + l1
	q = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = q
	r = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = r
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	t = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	Fn1716(m, b+96, b+64, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto d
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	e = b + 16
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f < 6 {
		goto c
	}
	if f&2147483519 == 67 {
		goto c
	}
	s = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(s) != 0) != 0 {
		g = e
		goto e
	}
c:
	g = b
e:
	z = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
f:
	m.G0 = b + 2192
	return
b:
	return
d:
	B = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	goto f
}
func Fn370(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, b, i, j, k, f, l, n, o, c, d, e int32
	var p, q float64
	var g, r, s, t, u, v, w, x, y, z, A, B, C, D int64
	h = m.G0
	b = h - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(i-(b+128)) < 131073 {
		goto b
	}
	Fn937(m, b+128)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	f = k + l1
	p = *(*float64)(unsafe.Add(a, uint32(f)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = p
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	r = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	Fn2649(m, b+96, b+64, 69016, 1089944)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	Fn1731(m, b+80, b+48, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto d
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	q = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(q) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	A = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
f:
	m.G0 = b + 2176
	return
a:
	return
d:
	C = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	goto f
}
func Fn371(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, b, g, h, i, c, j, k, l, n int32
	var o float64
	var d, p, q, r, s, t, u, v, w, x, y, z, e int64
	f = m.G0
	b = f - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(g-(b+144)) < 131073 {
		goto b
	}
	Fn937(m, b+144)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	c = i + l1
	o = *(*float64)(unsafe.Add(a, uint32(c)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = o
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	p = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	Fn2649(m, b+112, b+64, 72208, 1100600)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	Fn2649(m, b+96, b+48, 72064, 1100672)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	x = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn1716(m, b+80, b+32, b+16, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto c
	}
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
d:
	m.G0 = b + 2192
	return
a:
	return
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	goto d
}
func Fn381(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, b, F, G, H, h, i, g, e, I, J, K, L, c, N, f int32
	var j, k, O, l, P, n, o, Q, d, R, p, S, q, r, T, U int32
	var V, W, X, s, Y, t, u, Z, aa, ab, ac, ad, v, ae, w, af int32
	var x, y, z, ag, ah, ai, aj, A, ak, al, B, C, am, an, ao, D int64
	var ap, aq, ar float64
	E = m.G0
	b = E - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(F-(b+80)) < 131073 {
		goto d
	}
	Fn937(m, b+80)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
d:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	h = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[16]))))
	g = h * 12
	e = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[17])))
	I = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[18])))
	if uint32(I) <= uint32(e) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[17]))) = e + i
	J = *(*int32)(unsafe.Add(a, _consts[19]))
	K = 37
	*(*uint8)(unsafe.Add(a, uint32(J+int32(uint32(e)>>4)))) = uint8(K)
	c = e
g:
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(N+c))) = l1
	f = c + 32
	j = 0
h:
	k = 0
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	l = O + f
	*(*uint8)(unsafe.Add(a, uint32(l+-16))) = uint8(k)
	y = 0
	*(*int64)(unsafe.Add(a, uint32(l+-24))) = y
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	n = P + f
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(n+-8))) = y
	o = j + 2
	if 2 != o {
		f = f + 32
		j = o
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(Q+c)+4)) = 2
	d = H + c
	ap = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = ap
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(z)
	if uint32(base.I32_wrap_i64(z)) < 3 {
		goto b
	}
	R = 0
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	if p == R {
		goto b
	}
	if uint32(c) < uint32(p) {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, _consts[4]))
	q = int32(uint32(c) >> 5)
	r = S + q&134217472 + q&224
	ag = *(*int64)(unsafe.Add(a, uint32(r)))
	ah = *(*int64)(unsafe.Add(a, uint32(r)+16))
	if ag&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ah^-1) == 0 {
		goto b
	}
i:
	T = *(*int32)(unsafe.Add(a, _consts[3]))
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(T+int32(uint32(c)>>9)))) = uint8(U)
b:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aj
	Fn380(m, b+48, V, b+32)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+48))
	A = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(A)
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = aq
	if uint32(base.I32_wrap_i64(A)) < 3 {
		goto c
	}
	X = 0
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	if s == X {
		goto c
	}
	if uint32(c) < uint32(s) {
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, _consts[4]))
	t = int32(uint32(c) >> 5)
	u = Y + t&134217472 + t&224
	ak = *(*int64)(unsafe.Add(a, uint32(u)))
	al = *(*int64)(unsafe.Add(a, uint32(u)+16))
	if ak&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(al^-1) == 0 {
		goto c
	}
j:
	Z = *(*int32)(unsafe.Add(a, _consts[3]))
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(Z+int32(uint32(c)>>9)))) = uint8(aa)
c:
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if B == 0 {
		goto k
	}
	if B != 7 {
		goto e
	}
	ar = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(ar) != 0 {
		goto e
	}
k:
	Fn2538(m, 42, 69496)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
f:
	L = Fn2540(m, i, 37)
	a = m.M
	c = L
	goto g
e:
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[22]))
	v = Fn2518(m, ac, 6)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	w = v + ae
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(w))) = ad + 601
	C = 6
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(v)
	am = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	Fn1734(m, b+48, b+16, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	D = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	m.G0 = b + 2128
	return
}
func Fn393(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, s, t, u, f, v, g, h, w int32
	var i, j, x, y, k, d, l int64
	var n, z, c, o, e, p, q float64
	r = m.G0
	b = r - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+112)) < 131073 {
		goto b
	}
	Fn937(m, b+112)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	f = u + l1
	j = int64(*(*uint8)(unsafe.Add(a, uint32(f)+2544)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	n = *(*float64)(unsafe.Add(a, uint32(f)+2536))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = n
	if j == 1 {
		c = n
		goto c
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	Fn1035(m, b+80, b+32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+80))
	c = z
c:
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto d
	}
	h = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
e:
	if h&6 != 0 {
		q = float64(1)
		goto f
	}
	k = 1
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	l = 2
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	Fn99(m, b+80, l1, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	q = float64(0)
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = q
	m.G0 = b + 2160
	return
a:
	return
d:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		g = 0
		goto g
	}
	o = float64(4.294967296e+09)
	e = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), o)), c)
	if base.F64_lt(e, float64(0)) != 0 {
		goto h
	}
	p = e
i:
	g = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p))
g:
	h = g
	goto e
h:
	p = base.F64_add(e, o)
	goto i
}
func Fn395(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, f, g, h, i, j, k int32
	var c, d, l, n, o, p, q, r, s, t, u, v, w, x, y, z int64
	e = m.G0
	b = e - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(f-(b+128)) < 131073 {
		goto b
	}
	Fn937(m, b+128)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	c = 4619567317775286272
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	d = 1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	l = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	Fn809(m, b+112, l1, b+80, b+64, b+48, b+32)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l2))) = t
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i != 0 {
		goto c
	}
	Fn2538(m, 42, 67144)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	x = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn1565(m, b+112, b+16, 87840, b, 1118960, 1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	m.G0 = b + 2176
	return
}
func Fn396(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, k, l, n int32
	var c, d, e, f, o, p, q, r, s, t, u, v, w, x, y, z int64
	g = m.G0
	b = g - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(h-(b+144)) < 131073 {
		goto b
	}
	Fn937(m, b+144)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	c = 4618441417868443648
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	d = 1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	f = 7
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	p = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	Fn809(m, b+128, l1, b+80, b+64, b+48, b+32)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l2))) = t
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k != 0 {
		goto c
	}
	Fn2538(m, 42, 67144)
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
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	x = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn1565(m, b+128, b+16, 87840, b, 1124504, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	m.G0 = b + 2192
	return
}
func Fn397(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var g, a, h, i, j, k, l, n int32
	var d, c, e, f, o, p, q, r int64
	g = m.G0
	a = g - 2224
	m.G0 = a
	if 33030144 <= uint32(a+176) {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(h-(a+176)) < 131073 {
		goto b
	}
	Fn937(m, a+176)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	d = 1
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = d
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = c
	e = 7
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = d
	f = 4625759767262920704
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = c
	Fn809(m, l0, l1, a+80, a+64, a+48, a+32)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if k != 0 {
		goto c
	}
	Fn2538(m, 42, 67144)
	b = m.M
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
	o = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = p
	q = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = q
	r = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = r
	Fn1565(m, a+96, a+16, 87656, a, 1409552, 1)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.G0 = a + 2224
	return
}
func Fn407(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, i, j, k, l int32
	var d, n, o, p, q, r, s, t, u int64
	var c, e float64
	f = m.G0
	b = f - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(g-(b+96)) < 131073 {
		goto b
	}
	Fn937(m, b+96)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	Fn2649(m, b+80, b+48, 73696, 1391984)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	j = Fn2630(m, b+32, 93816, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	c = base.F64_convert_i32_s(j)
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	e = float64(0)
	if base.F64_gt(c, e)|base.F64_lt(c, e) != 0 {
		goto c
	}
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	Fn2649(m, b+64, b+16, 73696, 1392056)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	l = Fn2630(m, b, 93824, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(l)
c:
	m.G0 = b + 2144
	return
a:
	return
}
func Fn410(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, n, c, o, p, q, r, s, t int32
	var u, d, e, v float64
	var f, w, g, x, y, h, z, A, B, i int64
	j = m.G0
	b = j - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+112)) < 131073 {
		goto c
	}
	Fn937(m, b+112)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	c = n + l1
	u = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = u
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	w = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	Fn376(m, b+80, o, b+32)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if 1 < uint64(g+-1) {
		goto e
	}
	d = *(*float64)(unsafe.Add(a, uint32(b)+80))
	e = float64(0)
	if base.F64_gt(d, e)|base.F64_lt(d, e) == 1 {
		goto d
	}
b:
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if t == 0 {
		goto f
	}
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
g:
	m.G0 = b + 2160
	return
a:
	return
d:
	v = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = v
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	z = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	Fn409(m, b+48, r, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
e:
	if g == 0 {
		goto b
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	q = Fn2524(m, b+16)
	a = m.M
	if q == 0 {
		goto b
	}
	goto d
f:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	goto g
}
func Fn422(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var g, b, h, i, j, k, l, n int32
	var o, p, c, q, r, s, t, u, v, w, x, d int64
	var e, f float64
	g = m.G0
	b = g - 2128
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(h-(b+64)) < 131073 {
		goto c
	}
	Fn937(m, b+64)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
c:
	o = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	Fn421(m, b+2112, l1, b+48)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	if 1 < uint64(c+-1) {
		goto e
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	f = float64(0)
	if base.F64_gt(e, f)|base.F64_lt(e, f) == 1 {
		goto d
	}
b:
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto f
	}
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
g:
	m.G0 = b + 2128
	return
a:
	return
d:
	s = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	v = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn1735(m, b+2112, b+16, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
e:
	if c == 0 {
		goto b
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	k = Fn2524(m, b+32)
	a = m.M
	if k == 0 {
		goto b
	}
	goto d
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	goto g
}
func Fn430(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64) {
	a := m.M
	var C, b, D, E, j, k, l, h, e, F, G, H, I, c, J, n int32
	var K, o, L, i, N, p, O, q, r, P, Q, d, f, R, S, s int32
	var T, t, U, V, u, W, v, w, X, Y int32
	var Z, aa, ab float64
	var x, ac, ad, ae, y, z, g, af, ag, ah, ai, A, aj, ak, B int64
	C = m.G0
	b = C - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(D-(b+144)) < 131073 {
		goto c
	}
	Fn937(m, b+144)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto d
	}
c:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	k = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[16]))))
	h = k * 12
	e = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[17])))
	F = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[18])))
	if uint32(F) <= uint32(e) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[17]))) = e + l
	G = *(*int32)(unsafe.Add(a, _consts[19]))
	H = 37
	*(*uint8)(unsafe.Add(a, uint32(G+int32(uint32(e)>>4)))) = uint8(H)
	c = e
f:
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(J+c))) = l1
	n = 0
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	o = K + c + n
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(n)
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(L+c)+4)) = 1
	i = j + c
	Z = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = Z
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(x)
	if uint32(base.I32_wrap_i64(x)) < 3 {
		goto a
	}
	N = 0
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	if p == N {
		goto a
	}
	if uint32(c) < uint32(p) {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, _consts[4]))
	q = int32(uint32(c) >> 5)
	r = O + q&134217472 + q&224
	ac = *(*int64)(unsafe.Add(a, uint32(r)))
	ad = *(*int64)(unsafe.Add(a, uint32(r)+16))
	if ac&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ad^-1) == 0 {
		goto a
	}
g:
	P = *(*int32)(unsafe.Add(a, _consts[3]))
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(P+int32(uint32(c)>>9)))) = uint8(Q)
a:
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	f = j + d
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(f)+384)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ae
	aa = *(*float64)(unsafe.Add(a, uint32(f)+376))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = aa
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[22]))
	s = Fn2518(m, R, 6)
	a = m.M
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	t = s + T
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(t))) = S + 22
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = l3
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(s)
	y = 6
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	af = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ai
	Fn1723(m, b+80, b+48, b+32, b+16, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto d
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+80))
	A = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*uint8)(unsafe.Add(a, uint32(f)+256)) = uint8(A)
	*(*float64)(unsafe.Add(a, uint32(f)+248)) = ab
	if uint32(base.I32_wrap_i64(A)) < 3 {
		goto b
	}
	V = 0
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	if u == V {
		goto b
	}
	if uint32(d) < uint32(u) {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, _consts[4]))
	v = int32(uint32(d) >> 5)
	w = W + v&134217472 + v&224
	aj = *(*int64)(unsafe.Add(a, uint32(w)))
	ak = *(*int64)(unsafe.Add(a, uint32(w)+16))
	if aj&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(ak^-1) == 0 {
		goto b
	}
h:
	X = *(*int32)(unsafe.Add(a, _consts[3]))
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(X+int32(uint32(d)>>9)))) = uint8(Y)
b:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	m.G0 = b + 2192
	return
d:
	return
e:
	I = Fn2540(m, l, 37)
	a = m.M
	c = I
	goto f
}
func Fn437(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var H, b, I, J, i, t, K, u, L, v, w, j, f, N, O, P int32
	var Q, g, R, S, h, x, y, z, d, T, A, U, V, c, W, e int32
	var k, B, l, X, Y, Z, n, o, p, aa, ab, C, D, ac, ad, q int32
	var r, s int32
	var ae, af, ag, ah float64
	var ai, E, F, aj, G, ak, al, am, an, ao, ap, aq, ar, as, at, au int64
	H = m.G0
	b = H - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(I-(b+112)) < 131073 {
		goto a
	}
	Fn937(m, b+112)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
a:
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	t = i + l1
	ae = *(*float64)(unsafe.Add(a, uint32(t)+328))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(t)+336)))
	af = *(*float64)(unsafe.Add(a, uint32(l4)))
	ai = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	u = b + 96
	L = 2
	v = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[16]))))
	j = v * 12
	f = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[17])))
	N = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[18])))
	if uint32(N) <= uint32(f) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[17]))) = f + w
	O = *(*int32)(unsafe.Add(a, _consts[19]))
	P = 7
	*(*uint8)(unsafe.Add(a, uint32(O+int32(uint32(f)>>4)))) = uint8(P)
	g = f
e:
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(u))) = base.F64_convert_i32_u(g)
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	h = S + g
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(L)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(R)
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = 65536
	x = g + 16
	y = 2147483647
	if uint32(x) < uint32(y) {
		goto f
	}
	z = y
g:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = z
	ag = *(*float64)(unsafe.Add(a, uint32(b)+96))
	d = i + base.I32_trunc_sat_f64_u(ag)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(K)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(ai)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = af
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = ae
	T = 2
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(T)
	A = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[27])))
	if A != 0 {
		goto h
	}
	U = 0
	V = m.G0
	c = V - 32
	m.G0 = c
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	e = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[28])))
	k = Fn2609(m, e, e)
	a = m.M
	B = e << 3
	if B == U {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	X = *(*int32)(unsafe.Add(a, uint32(l+k)+4))
	base.MemoryCopy(m, l+X, l+70992, B)
i:
	if e < 1 {
		goto j
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	n = 70992
	o = Y
	p = Z
k:
	E = *(*int64)(unsafe.Add(a, uint32(p+n)))
	if E&-8796093022208 != -1618481116086272 {
		C = p
		goto l
	}
	aa = Fn2618(m, base.I32_wrap_i64(E))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_convert_i32_u(aa)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = F
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = F
	aj = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = aj
	Fn2615(m, k, o, c)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	C = ab
l:
	D = o + 1
	if e != D {
		n = n + 8
		o = D
		p = C
		goto k
	}
j:
	m.G0 = c + 32
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(k)
	G = 72
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	ak = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = am
	Fn1490(m, b+64, b+48, 1054160, b+32)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
m:
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ad == 0 {
		goto n
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	q = b + 16
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if r < 6 {
		goto c
	}
	if r&2147483519 == 67 {
		goto c
	}
	ah = *(*float64)(unsafe.Add(a, uint32(q)))
	if base.B2i32(r != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ah) != 0) != 0 {
		s = q
		goto o
	}
c:
	s = b
o:
	ar = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
p:
	m.G0 = b + 2160
	return
b:
	return
d:
	Q = Fn2540(m, w, 7)
	a = m.M
	g = Q
	goto e
f:
	z = x
	goto g
h:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(A)
	goto m
n:
	at = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	goto p
}
func Fn438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, j, k, f, l, n, o, p, c, d, e int32
	var q, r float64
	var g, s, t, u, v, w, x, y, z, A, B, C, D, E, F, G int64
	h = m.G0
	b = h - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(i-(b+160)) < 131073 {
		goto b
	}
	Fn937(m, b+160)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	f = k + l1
	q = *(*float64)(unsafe.Add(a, uint32(f)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = q
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	s = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	Fn2649(m, b+128, b+80, 69016, 1091456)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	Fn2649(m, b+112, b+64, 71440, 1091528)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	Fn1727(m, b+96, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto d
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(r) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	D = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
f:
	m.G0 = b + 2208
	return
a:
	return
d:
	F = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	goto f
}
func Fn445(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, b, v, w, x, d, y, j, k, l, n, o, p, z int32
	var f, A, B int64
	var g, C, c, q, h, r, e, s, i, t float64
	u = m.G0
	b = u - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(v-(b+48)) < 131073 {
		goto a
	}
	Fn937(m, b+48)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
a:
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	d = x + l1
	f = int64(*(*uint8)(unsafe.Add(a, uint32(d)+656)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	g = *(*float64)(unsafe.Add(a, uint32(d)+648))
	*(*float64)(unsafe.Add(a, uint32(l0))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = g
	if f == 1 {
		c = g
		goto c
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	Fn1035(m, b+16, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+16))
	c = C
c:
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto d
	}
	k = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
e:
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+656)) = uint8(l)
	n = k << (uint(l) % 32)
	e = base.F64_convert_i32_s(n)
	*(*float64)(unsafe.Add(a, uint32(d)+648)) = e
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) != 0 {
		p = n
		goto f
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		o = 0
		goto g
	}
	s = float64(4.294967296e+09)
	i = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), s)), e)
	if base.F64_lt(i, float64(0)) != 0 {
		goto h
	}
	t = i
i:
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(t))
g:
	p = o
f:
	if p&62914560 != 0 {
		goto j
	}
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+656)) = uint8(z)
	*(*int64)(unsafe.Add(a, uint32(d)+648)) = 4706261610602168320
j:
	m.G0 = b + 2096
	return
b:
	return
d:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		j = 0
		goto k
	}
	q = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), q)), c)
	if base.F64_lt(h, float64(0)) != 0 {
		goto l
	}
	r = h
m:
	j = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(r))
k:
	k = j
	goto e
l:
	r = base.F64_add(h, q)
	goto m
h:
	t = base.F64_add(i, s)
	goto i
}
func Fn465(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, j, k, c, l, n, o int32
	var p float64
	var d, q, e, f, r, s, t, u, v, w, g int64
	h = m.G0
	b = h - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(i-(b+128)) < 131073 {
		goto b
	}
	Fn937(m, b+128)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	c = k + l1
	p = *(*float64)(unsafe.Add(a, uint32(c)+360))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = p
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+368)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	q = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	Fn2649(m, b+96, b+48, 67472, 1077848)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 7
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	r = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	Fn1716(m, b+64, b+32, b+16, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto c
	}
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
d:
	m.G0 = b + 2176
	return
a:
	return
c:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	goto d
}
func Fn488(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o, d, e, f int32
	var p, q, r float64
	var g, h, s, t, u, v, w, x, y, z, A, B, C, D int64
	i = m.G0
	b = i - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(j-(b+128)) < 131073 {
		goto a
	}
	Fn937(m, b+128)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = l + l1
	p = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = p
	q = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = q
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	s = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	Fn484(m, b+80, b, b+64, b+48, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto d
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto c
	}
	if e&2147483519 == 67 {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(r) != 0) != 0 {
		f = d
		goto e
	}
c:
	f = b
e:
	A = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
f:
	m.G0 = b + 2176
	return
b:
	return
d:
	C = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	goto f
}
func Fn489(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, n, c, o, p, e, f, g int32
	var q, r, s float64
	var d, h, i, t, u, v, w, x, y, z, A, B, C int64
	j = m.G0
	b = j - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+144)) < 131073 {
		goto a
	}
	Fn937(m, b+144)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	c = n + l1
	q = *(*float64)(unsafe.Add(a, uint32(c)+3288))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = q
	r = *(*float64)(unsafe.Add(a, uint32(c)+3064))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = r
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3296)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3072)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	t = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	Fn1716(m, b+96, b+64, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto d
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	e = b + 16
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f < 6 {
		goto c
	}
	if f&2147483519 == 67 {
		goto c
	}
	s = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(s) != 0) != 0 {
		g = e
		goto e
	}
c:
	g = b
e:
	z = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
f:
	m.G0 = b + 2192
	return
b:
	return
d:
	B = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	goto f
}
func Fn500(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, b, x, y, h, i, j, f, d, z, A, B, C, c, D, k int32
	var E, l, F, g, G, n, H, o, p, I, J, K, q, L, N, r int32
	var O, s, P int32
	var Q, R float64
	var t, S, T, U, u, e, V, W, X, v int64
	w = m.G0
	b = w - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(x-(b+112)) < 131073 {
		goto b
	}
	Fn937(m, b+112)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
b:
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	i = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[16]))))
	f = i * 12
	d = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[17])))
	z = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[18])))
	if uint32(z) <= uint32(d) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[17]))) = d + j
	A = *(*int32)(unsafe.Add(a, _consts[19]))
	B = 37
	*(*uint8)(unsafe.Add(a, uint32(A+int32(uint32(d)>>4)))) = uint8(B)
	c = d
e:
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(D+c))) = l1
	k = 0
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	l = E + c + k
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(k)
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(F+c)+4)) = 1
	g = h + c
	Q = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = Q
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(t)
	if uint32(base.I32_wrap_i64(t)) < 3 {
		goto a
	}
	G = 0
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if n == G {
		goto a
	}
	if uint32(c) < uint32(n) {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, _consts[4]))
	o = int32(uint32(c) >> 5)
	p = H + o&134217472 + o&224
	S = *(*int64)(unsafe.Add(a, uint32(p)))
	T = *(*int64)(unsafe.Add(a, uint32(p)+16))
	if S&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(T^-1) == 0 {
		goto a
	}
f:
	I = *(*int32)(unsafe.Add(a, _consts[3]))
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(I+int32(uint32(c)>>9)))) = uint8(J)
a:
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	q = h + K
	U = int64(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[29]))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = U
	R = *(*float64)(unsafe.Add(a, uint32(q)+uint32(_consts[30])))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = R
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[22]))
	r = Fn2518(m, L, 6)
	a = m.M
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	s = r + O
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(s))) = N + 783
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(r)
	u = 6
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	V = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = X
	Fn1716(m, b+48, b+32, b+16, b)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		v = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
		*(*int64)(unsafe.Add(a, uint32(l0))) = v
		m.G0 = b + 2160
		return
	}
c:
	return
d:
	C = Fn2540(m, j, 37)
	a = m.M
	c = C
	goto e
}
func Fn507(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var f, a, g, h, i, c, j, k, l int32
	var n, o float64
	var p, e, q, r, s, t, u, v, w, d, x, y, z, A, B, C int64
	f = m.G0
	a = f - 2256
	m.G0 = a
	if 33030144 <= uint32(a+208) {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(g-(a+208)) < 131073 {
		goto b
	}
	Fn937(m, a+208)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	i = *(*int32)(unsafe.Add(b, _consts[0]))
	c = i + l1
	n = *(*float64)(unsafe.Add(b, uint32(c)+248))
	*(*float64)(unsafe.Add(b, uint32(a)+176)) = n
	p = int64(*(*uint8)(unsafe.Add(b, uint32(c)+288)))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = p
	o = *(*float64)(unsafe.Add(b, uint32(c)+280))
	*(*float64)(unsafe.Add(b, uint32(a)+192)) = o
	e = int64(*(*uint8)(unsafe.Add(b, uint32(c)+256)))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = e
	q = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = q
	Fn2649(m, a+160, a+112, 71600, 1318688)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = v
	w = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = w
	Fn1716(m, a+144, a+96, a+80, a+64)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = d
	x = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = A
	B = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = B
	C = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = C
	Fn1723(m, l0, a+48, a+32, a+16, a)
	b = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = a + 2256
		return
	}
a:
	return
}
func Fn511(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, d, n, o int32
	var p, q float64
	var c, e, f, g, r, s, t, u, h int64
	i = m.G0
	b = i - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(j-(b+144)) < 131073 {
		goto a
	}
	Fn937(m, b+144)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	d = l + l1
	p = *(*float64)(unsafe.Add(a, uint32(d)+376))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = p
	q = *(*float64)(unsafe.Add(a, uint32(d)+344))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = q
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	e = 1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	f = int64(*(*uint8)(unsafe.Add(a, uint32(d)+384)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	g = int64(*(*uint8)(unsafe.Add(a, uint32(d)+352)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	r = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	s = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn1723(m, b+64, b+48, b+32, b+16, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
d:
	m.G0 = b + 2192
	return
b:
	return
c:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	goto d
}
func Fn527(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, b, F, G, j, k, H, l, n, h, e, I, J, K, L, d int32
	var N, o, f, p, q, O, r, P, i, s, t, Q, R, u, S int32
	var T, c float64
	var v, U, V, W, X, Y, Z, aa, w, x, y, z, A, g, B, C int64
	var ab, ac, ad, D int64
	E = m.G0
	b = E - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(F-(b+128)) < 131073 {
		goto b
	}
	Fn937(m, b+128)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	k = j + l1
	T = *(*float64)(unsafe.Add(a, uint32(k)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = T
	v = int64(*(*uint8)(unsafe.Add(a, uint32(k)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	U = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	Fn1721(m, b+96, b+80, b+64, b+48)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	l = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[16]))))
	h = l * 12
	e = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[17])))
	I = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[18])))
	if uint32(I) <= uint32(e) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[17]))) = e + n
	J = *(*int32)(unsafe.Add(a, _consts[19]))
	K = 72
	*(*uint8)(unsafe.Add(a, uint32(J+int32(uint32(e)>>4)))) = uint8(K)
	d = e
g:
	N = 0
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	f = o + d
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 4
	p = d + 16
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	base.MemoryFill(m, o+p, int32(0), int32(32))
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	q = b + 32
	c = *(*float64)(unsafe.Add(a, uint32(q)))
	w = *(*int64)(unsafe.Add(a, uint32(q)+8))
	x = w + -1
	if 3 < uint64(x) {
		goto a
	}
	switch base.I32_wrap_i64(x) {
	default:
	case 1, 2:
		goto a
	case 3:
		goto h
	}
	y = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(y) {
		goto i
	}
	z = y
j:
	g = z
d:
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	u = R + d
	*(*int32)(unsafe.Add(a, uint32(u))) = 1
	if g == 0 {
		goto k
	}
	B = g
l:
	*(*int64)(unsafe.Add(a, uint32(u+Q)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(j+d))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(d)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = C
	ab = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	Fn518(m, b+96, l1, b+16, b)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		D = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
		*(*int64)(unsafe.Add(a, uint32(l0))) = D
		m.G0 = b + 2176
		return
	}
c:
	return
f:
	L = Fn2540(m, n, 72)
	a = m.M
	d = L
	goto g
a:
	g = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto d
h:
	if base.F64_ge(c, float64(0)) == 0 {
		goto m
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto a
	}
m:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto e
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto e
	}
	t = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
n:
	g = base.I64_extend_i32_u(t) | -2212217395085312
	goto d
i:
	z = 9221120237041090560
	goto j
e:
	O = 0
	r = Fn2518(m, O, 4)
	a = m.M
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	i = r + P
	A = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(i))) = base.F64_lt(c, float64(0))
	if uint64(A) < 4294967296 {
		goto o
	}
	s = 2
p:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = s
	t = r
	goto n
o:
	s = 1
	goto p
k:
	B = -2243003720663040
	goto l
}
func Fn554(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, b, h, i, j, c, k, l, n, o, p int32
	var d, q, r, s, t, e, u, v, w, x, y, z, f int64
	var A, B float64
	g = m.G0
	b = g - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(h-(b+96)) < 131073 {
		goto b
	}
	Fn937(m, b+96)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	c = j + l1
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	A = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = A
	if d == 0 {
		goto c
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	Fn1565(m, b+64, b+48, 98120, b+32, 1210328, 1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	B = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = B
	if e == 0 {
		goto d
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	x = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn1565(m, b+64, b+16, 98136, b, 1210400, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto e
	}
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
f:
	m.G0 = b + 2144
	return
a:
	return
d:
	Fn2538(m, 42, 67144)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
e:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	goto f
}
func Fn556(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, b, s, t, u, g, d, c, v, e, f, w, h, i, j, k int32
	var x, l, y, n, o, z, A, B, C, D int32
	var E, F float64
	var G, p, H, I, J, K, L, N, O, P, q int64
	r = m.G0
	b = r - 2096
	m.G0 = b
	if 33030144 <= uint32(b+32) {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+32)) < 131073 {
		goto c
	}
	Fn937(m, b+32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
c:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if u == 0 {
		goto e
	}
	g = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	E = *(*float64)(unsafe.Add(a, uint32(l2)))
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if G == 7 {
		goto f
	}
	c = g
g:
	if c == 0 {
		e = g
		goto h
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(d+c)+6)))
	e = v
h:
	if e == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(d+e<<2&28)+uint32(_consts[32])))
	if int32(uint32(f)>>16) != e {
		goto d
	}
	p = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	w = *(*int32)(unsafe.Add(a, uint32(d+c)+12))
	h = d + w
	i = f & 65535
	j = 3
	k = i << (uint(j) % 32)
	F = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(h+k+f&65528)+8)) = F
	*(*uint8)(unsafe.Add(a, uint32(h+i+k&524224))) = uint8(p)
	if uint32(base.I32_wrap_i64(p)) < uint32(j) {
		goto a
	}
	x = 0
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	if l == x {
		goto a
	}
	if uint32(c) < uint32(l) {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, _consts[4]))
	n = int32(uint32(c) >> 5)
	o = y + n&134217472 + n&224
	H = *(*int64)(unsafe.Add(a, uint32(o)))
	I = *(*int64)(unsafe.Add(a, uint32(o)+16))
	if H&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(I^-1) == 0 {
		goto a
	}
i:
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(z+int32(uint32(c)>>9)))) = uint8(A)
a:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if C == 0 {
		goto j
	}
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
k:
	m.G0 = b + 2096
	return
b:
	return
e:
	Fn2538(m, 42, 67144)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c = base.I32_trunc_sat_f64_u(E)
	goto g
d:
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	Fn1565(m, b+2080, b+16, 105040, b, 1305224, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	goto a
j:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto k
}
func Fn559(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, j, k, f, l, n, o, c, d, e int32
	var p, q float64
	var g, r, s, t, u, v, w, x, y, z, A, B, C, D int64
	h = m.G0
	b = h - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(i-(b+128)) < 131073 {
		goto b
	}
	Fn937(m, b+128)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	f = k + l1
	p = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = p
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	r = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	Fn2649(m, b+96, b+64, 67200, 1075112)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	Fn1727(m, b+80, b+48, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto d
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	q = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(q) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	A = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
f:
	m.G0 = b + 2176
	return
a:
	return
d:
	C = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	goto f
}
func Fn566(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, b, i, j, k, f, l, n, o, p, c, d, e int32
	var q, r float64
	var g, s, t, u, v, w, x, y, z, A, B, C, D, E, F, G int64
	var H, I int64
	h = m.G0
	b = h - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(i-(b+176)) < 131073 {
		goto b
	}
	Fn937(m, b+176)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	f = k + l1
	q = *(*float64)(unsafe.Add(a, uint32(f)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = q
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	s = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	Fn2649(m, b+144, b+96, 69016, 1085048)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	Fn2649(m, b+128, b+80, 70392, 1085120)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	Fn1716(m, b+112, b+64, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto d
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(r) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	F = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
f:
	m.G0 = b + 2224
	return
a:
	return
d:
	H = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	goto f
}
func Fn569(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, d, k, l, n, o int32
	var c, p, e, q, r, s, t, u, v, w, x, y, z, A, f int64
	var B float64
	g = m.G0
	b = g - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(h-(b+144)) < 131073 {
		goto b
	}
	Fn937(m, b+144)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if p&4294967167 != 67 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	d = j + l1
	B = *(*float64)(unsafe.Add(a, uint32(d)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = B
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	q = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	Fn2649(m, b+112, b+64, 72208, 1095416)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	Fn2649(m, b+96, b+48, 72072, 1095488)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	Fn1716(m, b+80, b+32, b+16, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto d
	}
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
e:
	m.G0 = b + 2192
	return
a:
	return
d:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	goto e
}
func Fn577(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, n, c, o, p, e, f, g int32
	var q, r, s float64
	var d, h, i, t, u, v, w, x, y, z, A, B, C int64
	j = m.G0
	b = j - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+144)) < 131073 {
		goto a
	}
	Fn937(m, b+144)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	c = n + l1
	q = *(*float64)(unsafe.Add(a, uint32(c)+3144))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = q
	r = *(*float64)(unsafe.Add(a, uint32(c)+3064))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = r
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3152)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3072)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	t = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	Fn1716(m, b+96, b+64, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto d
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	e = b + 16
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f < 6 {
		goto c
	}
	if f&2147483519 == 67 {
		goto c
	}
	s = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(s) != 0) != 0 {
		g = e
		goto e
	}
c:
	g = b
e:
	z = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
f:
	m.G0 = b + 2192
	return
b:
	return
d:
	B = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	goto f
}
func Fn582(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var i, b, j, k, l, g, n, o, d, e, f int32
	var p, q float64
	var c, h, r, s, t, u, v, w, x, y, z, A, B int64
	i = m.G0
	b = i - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(j-(b+128)) < 131073 {
		goto a
	}
	Fn937(m, b+128)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	g = l + l1
	p = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = p
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	h = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	r = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	Fn1716(m, b+96, b+64, b+48, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto d
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+96))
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
	m.G0 = b + 2176
	return
b:
	return
d:
	A = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	goto f
}
func Fn596(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, b, i, j, k, f, l, n, o, p, c, d, e int32
	var q, r float64
	var g, s, t, u, v, w, x, y, z, A, B, C, D, E, F, G int64
	var H, I int64
	h = m.G0
	b = h - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(i-(b+176)) < 131073 {
		goto b
	}
	Fn937(m, b+176)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	f = k + l1
	q = *(*float64)(unsafe.Add(a, uint32(f)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = q
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	s = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	Fn2649(m, b+144, b+96, 69016, 1092968)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	Fn2649(m, b+128, b+80, 71584, 1093040)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	Fn1716(m, b+112, b+64, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto d
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(r) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	F = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
f:
	m.G0 = b + 2224
	return
a:
	return
d:
	H = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	goto f
}
func Fn603(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var k, b, l, n, o, p, q, f, r, c, d, e int32
	var g, h, s, t, u, v, w, x, i, y, z, A, B, C, D, E int64
	var F int64
	var G, H, I, j, J float64
	k = m.G0
	b = k - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(l-(b+112)) < 131073 {
		goto b
	}
	Fn937(m, b+112)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	g = 4680414841012224000
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	s = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	Fn1124(m, b+96, b+64, b+48)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+96))
	if base.F64_eq(G, float64(0)) != 0 {
		goto d
	}
	u = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	Fn2649(m, b+96, b+32, 82632, 1106360)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+104))
	H = *(*float64)(unsafe.Add(a, uint32(b)+96))
	i = w
	j = H
e:
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = j
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto f
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+96))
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
	J = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(J) != 0) != 0 {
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
	m.G0 = b + 2160
	return
a:
	return
d:
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	f = q + l1
	x = int64(*(*uint8)(unsafe.Add(a, uint32(f)+1184)))
	I = *(*float64)(unsafe.Add(a, uint32(f)+1176))
	i = x
	j = I
	goto e
f:
	E = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto h
}
func Fn616(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var v, b, w, x, y, z, g, h, f, d, A, B, C, D, c, E int32
	var i, F, j, G, k, H, l, I, n, o, J, K, L, N, O, p int32
	var P, q, Q, R int32
	var r, s, S, T, U, V, t, e, W, X, Y, Z, aa, u int64
	var ab float64
	v = m.G0
	b = v - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(w-(b+128)) < 131073 {
		goto c
	}
	Fn937(m, b+128)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	g = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	h = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[16]))))
	f = g * 12
	d = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[17])))
	A = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[18])))
	if uint32(A) <= uint32(d) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[17]))) = d + h
	B = *(*int32)(unsafe.Add(a, _consts[19]))
	C = 37
	*(*uint8)(unsafe.Add(a, uint32(B+int32(uint32(d)>>4)))) = uint8(C)
	c = d
e:
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(E+c))) = y
	i = 0
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	j = F + c + i
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(i)
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(G+c)+4)) = 1
	k = z + c
	ab = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(k)+8)) = ab
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(s)
	if uint32(base.I32_wrap_i64(s)) < 3 {
		goto b
	}
	H = 0
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	if l == H {
		goto b
	}
	if uint32(c) < uint32(l) {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, _consts[4]))
	n = int32(uint32(c) >> 5)
	o = I + n&134217472 + n&224
	S = *(*int64)(unsafe.Add(a, uint32(o)))
	T = *(*int64)(unsafe.Add(a, uint32(o)+16))
	if S&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(T^-1) == 0 {
		goto b
	}
f:
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	K = 1
	*(*uint8)(unsafe.Add(a, uint32(J+int32(uint32(c)>>9)))) = uint8(K)
b:
	U = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	V = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V
	Fn2649(m, b+112, b+48, 67208, 1282400)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[22]))
	p = Fn2518(m, N, 6)
	a = m.M
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	q = p + P
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(q))) = O + 712
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(p)
	t = 6
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	W = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	Fn1716(m, b+64, b+32, b+16, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if R == 0 {
		goto g
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
h:
	m.G0 = b + 2176
	return
a:
	return
d:
	D = Fn2540(m, h, 37)
	a = m.M
	c = D
	goto e
g:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	goto h
}
func Fn622(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, b, n, o, p, q, g, r, h, s, t, d, e, f int32
	var c, i, j, k, u, v, w, x, y, z, A, B, C int64
	var D float64
	l = m.G0
	b = l - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(n-(b+144)) < 131073 {
		goto a
	}
	Fn937(m, b+144)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[22]))
	g = Fn2518(m, p, 6)
	a = m.M
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	h = g + r
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(h))) = q + 867
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(g)
	c = 6
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	i = 4678152595838074880
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j
	k = 7
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	u = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	Fn1400(m, b+112, b+64, b+48, b+32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if t == 0 {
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
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto c
	}
	if e&2147483519 == 67 {
		goto c
	}
	D = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(D) != 0) != 0 {
		f = d
		goto e
	}
c:
	f = b
e:
	z = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
f:
	m.G0 = b + 2192
	return
b:
	return
d:
	B = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	goto f
}
func Fn624(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, b, s, t, u, g, d, c, v, e, f, w, h, i, j, k int32
	var x, l, y, n, o, z, A, B, C, D int32
	var E, F float64
	var G, p, H, I, J, K, L, N, O, P, q int64
	r = m.G0
	b = r - 2096
	m.G0 = b
	if 33030144 <= uint32(b+32) {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+32)) < 131073 {
		goto c
	}
	Fn937(m, b+32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
c:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if u == 0 {
		goto e
	}
	g = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	E = *(*float64)(unsafe.Add(a, uint32(l2)))
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if G == 7 {
		goto f
	}
	c = g
g:
	if c == 0 {
		e = g
		goto h
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(d+c)+6)))
	e = v
h:
	if e == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(d+e<<2&28)+uint32(_consts[35])))
	if int32(uint32(f)>>16) != e {
		goto d
	}
	p = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	w = *(*int32)(unsafe.Add(a, uint32(d+c)+12))
	h = d + w
	i = f & 65535
	j = 3
	k = i << (uint(j) % 32)
	F = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(h+k+f&65528)+8)) = F
	*(*uint8)(unsafe.Add(a, uint32(h+i+k&524224))) = uint8(p)
	if uint32(base.I32_wrap_i64(p)) < uint32(j) {
		goto a
	}
	x = 0
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	if l == x {
		goto a
	}
	if uint32(c) < uint32(l) {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, _consts[4]))
	n = int32(uint32(c) >> 5)
	o = y + n&134217472 + n&224
	H = *(*int64)(unsafe.Add(a, uint32(o)))
	I = *(*int64)(unsafe.Add(a, uint32(o)+16))
	if H&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(I^-1) == 0 {
		goto a
	}
i:
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(z+int32(uint32(c)>>9)))) = uint8(A)
a:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if C == 0 {
		goto j
	}
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
k:
	m.G0 = b + 2096
	return
b:
	return
e:
	Fn2538(m, 42, 67144)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c = base.I32_trunc_sat_f64_u(E)
	goto g
d:
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	Fn1565(m, b+2080, b+16, 105040, b, 1305368, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	goto a
j:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto k
}
func Fn630(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var w, b, x, y, h, i, j, f, d, z, A, B, C, c, D, k int32
	var E, l, F, g, G, n, H, o, p, I, J, K, q, L, N, r int32
	var O, s, P, Q int32
	var R, S float64
	var t, T, U, V, u, e, W, X, Y, Z, aa, ab, ac, ad, ae, v int64
	w = m.G0
	b = w - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(x-(b+144)) < 131073 {
		goto b
	}
	Fn937(m, b+144)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
b:
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	i = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[16]))))
	f = i * 12
	d = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[17])))
	z = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[18])))
	if uint32(z) <= uint32(d) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[17]))) = d + j
	A = *(*int32)(unsafe.Add(a, _consts[19]))
	B = 37
	*(*uint8)(unsafe.Add(a, uint32(A+int32(uint32(d)>>4)))) = uint8(B)
	c = d
e:
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(D+c))) = l1
	k = 0
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	l = E + c + k
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(k)
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(F+c)+4)) = 1
	g = h + c
	R = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = R
	t = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(t)
	if uint32(base.I32_wrap_i64(t)) < 3 {
		goto a
	}
	G = 0
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if n == G {
		goto a
	}
	if uint32(c) < uint32(n) {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, _consts[4]))
	o = int32(uint32(c) >> 5)
	p = H + o&134217472 + o&224
	T = *(*int64)(unsafe.Add(a, uint32(p)))
	U = *(*int64)(unsafe.Add(a, uint32(p)+16))
	if T&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(U^-1) == 0 {
		goto a
	}
f:
	I = *(*int32)(unsafe.Add(a, _consts[3]))
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(I+int32(uint32(c)>>9)))) = uint8(J)
a:
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	q = h + K
	V = int64(*(*uint8)(unsafe.Add(a, uint32(q)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = V
	S = *(*float64)(unsafe.Add(a, uint32(q)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = S
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[22]))
	r = Fn2518(m, L, 6)
	a = m.M
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	s = r + O
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(s))) = N + 65
	u = 6
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(r)
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	W = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	aa = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	Fn2476(m, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Q == 0 {
		goto g
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ae
h:
	m.G0 = b + 2192
	return
c:
	return
d:
	C = Fn2540(m, j, 37)
	a = m.M
	c = C
	goto e
g:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	goto h
}
func Fn637(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, d, k, l, n, o int32
	var p float64
	var c, e, q, r, s, t, u, f int64
	g = m.G0
	b = g - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(h-(b+128)) < 131073 {
		goto b
	}
	Fn937(m, b+128)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	d = j + l1
	p = *(*float64)(unsafe.Add(a, uint32(d)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = p
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	k = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	q = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	Fn1727(m, b+96, b+48, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto c
	}
	Fn2538(m, 42, 67144)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	Fn1565(m, b+64, b+16, 66984, b, 1093904, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 2176
	return
}
func Fn655(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, f, g, h, i, j int32
	var k, l, n, o, p, q, r, s, t, u, v, w, c int64
	d = m.G0
	b = d - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(e-(b+128)) < 131073 {
		goto b
	}
	Fn937(m, b+128)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
b:
	k = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k
	l = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	Fn2649(m, b+112, b+64, 67736, 1309256)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	Fn2649(m, b+96, b+48, 67752, 1309328)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	Fn1716(m, b+80, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j == 0 {
		goto c
	}
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
d:
	m.G0 = b + 2176
	return
a:
	return
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	goto d
}
func Fn658(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, b, h, i, j, c, k, l, n, o, p int32
	var d, q, r, s, t, e, u, v, w, x, y, z, f int64
	var A, B float64
	g = m.G0
	b = g - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(h-(b+96)) < 131073 {
		goto b
	}
	Fn937(m, b+96)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	c = j + l1
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	A = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = A
	if d == 0 {
		goto c
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	Fn1565(m, b+64, b+48, 98120, b+32, 1325096, 1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	B = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = B
	if e == 0 {
		goto d
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	x = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn1565(m, b+64, b+16, 98136, b, 1325168, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto e
	}
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
f:
	m.G0 = b + 2144
	return
a:
	return
d:
	Fn2538(m, 42, 67144)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
e:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	goto f
}
func Fn664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, d, k, l, n, o int32
	var p float64
	var c, e, q, r, s, t, u, f int64
	g = m.G0
	b = g - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(h-(b+128)) < 131073 {
		goto b
	}
	Fn937(m, b+128)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	d = j + l1
	p = *(*float64)(unsafe.Add(a, uint32(d)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = p
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	k = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	q = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	Fn1727(m, b+96, b+48, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto c
	}
	Fn2538(m, 42, 67144)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	Fn1565(m, b+64, b+16, 66984, b, 1317032, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 2176
	return
}
func Fn665(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var e, a, f, g, h, d, i, j, k int32
	var l, n, o, p, q, c, r, s, t, u, v, w int64
	var x float64
	e = m.G0
	a = e - 2208
	m.G0 = a
	if 33030144 <= uint32(a+160) {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(f-(a+160)) < 131073 {
		goto b
	}
	Fn937(m, a+160)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	h = *(*int32)(unsafe.Add(b, _consts[0]))
	d = h + l1
	l = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = l
	x = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+144)) = x
	n = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = n
	o = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = o
	Fn2649(m, a+128, a+80, 72056, 1318472)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = p
	q = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = q
	Fn2649(m, a+112, a+64, 72216, 1318544)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = c
	r = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a))) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = w
	Fn1723(m, l0, a+48, a+32, a+16, a)
	b = m.M
	k = m.ExcPending
	if k == 0 {
		m.G0 = a + 2208
		return
	}
a:
	return
}
func Fn692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, b, i, j, k, l, f, n, o, c, d, e int32
	var p, q float64
	var g, r, s, t, u, v, w, x, y, z, A, B, C, D int64
	h = m.G0
	b = h - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(i-(b+128)) < 131073 {
		goto b
	}
	Fn937(m, b+128)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	Fn325(m, b+112, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	f = l + l1
	p = *(*float64)(unsafe.Add(a, uint32(f)+2840))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = p
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+2848)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	r = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	t = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	Fn693(m, b+80, l1, b+64, b+48, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto d
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	q = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(q) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	A = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
f:
	m.G0 = b + 2176
	return
a:
	return
d:
	C = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	goto f
}
func Fn723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var h, b, i, j, k, l, f, n, o, p, c, d, e int32
	var q, r float64
	var g, s, t, u, v, w, x, y, z, A, B, C, D, E, F, G int64
	var H, I int64
	h = m.G0
	b = h - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(i-(b+176)) < 131073 {
		goto b
	}
	Fn937(m, b+176)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	Fn325(m, b+160, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	f = l + l1
	q = *(*float64)(unsafe.Add(a, uint32(f)+2840))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = q
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+2848)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	s = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	Fn2649(m, b+128, b+96, 87736, 1277000)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	Fn707(m, b+112, l1, b+80, b+64, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto d
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(r) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	F = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
f:
	m.G0 = b + 2224
	return
a:
	return
d:
	H = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	goto f
}
func Fn741(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, b, E, F, G, q, r, j, f, H, I, J, K, g, L, N int32
	var h, s, t, u, v, c, O, w, P, Q, d, R, e, k, x, l int32
	var S, T, U, n, o, p, V, W, y, z, X int32
	var Y, Z float64
	var aa, i, A, B, ab, C, ac, ad, ae int64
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
	Y = *(*float64)(unsafe.Add(a, uint32(l1)))
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	G = 5
	q = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[16]))))
	j = q * 12
	f = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[17])))
	H = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[18])))
	if uint32(H) <= uint32(f) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[17]))) = f + r
	I = *(*int32)(unsafe.Add(a, _consts[19]))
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
	Z = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = v + base.I32_trunc_sat_f64_u(Z)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(c)+17)) = 117901057
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = Y
	i = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = i
	O = 5
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(O)
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[37])))
	if w != 0 {
		goto g
	}
	P = 0
	Q = m.G0
	d = Q - 32
	m.G0 = d
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	e = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[38])))
	k = Fn2609(m, e, e)
	a = m.M
	x = e << 3
	if x == P {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	S = *(*int32)(unsafe.Add(a, uint32(l+k)+4))
	base.MemoryCopy(m, l+S, l+91224, x)
h:
	if e < 1 {
		goto i
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	n = 91224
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
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_convert_i32_u(V)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = B
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = B
	ab = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = ab
	Fn2615(m, k, o, d)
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
	m.G0 = d + 32
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(k)
	ac = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	Fn1490(m, b+32, b+16, 1059776, b)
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
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(w)
	goto l
}
func Fn792(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, k, l, n, c, d, e int32
	var f, o, p, q, r, s, t, u, v, w, x, y, z, A, B int64
	var C float64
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
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	o = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	Fn2649(m, b+96, b+64, 69568, 1107224)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	k = Fn2630(m, b+48, 84544, 8)
	a = m.M
	if k == 0 {
		goto d
	}
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	Fn790(m, b+80, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
e:
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto f
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	C = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(C) != 0) != 0 {
		e = c
		goto g
	}
c:
	e = b
g:
	y = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
h:
	m.G0 = b + 2160
	return
a:
	return
d:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	goto e
f:
	A = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	goto h
}
func Fn802(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, b, h, i, j, k, l, c, d, e, n int32
	var o, p, q, r, s, t, u, v, w, x, y, z, A, B, f int64
	var C float64
	g = m.G0
	b = g - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(h-(b+80)) < 131073 {
		goto b
	}
	Fn937(m, b+80)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
b:
	o = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	j = Fn2630(m, b+48, 89280, 5)
	a = m.M
	if j == 0 {
		goto e
	}
	q = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	Fn799(m, b+64, b, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto f
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto d
	}
	if d&2147483519 == 67 {
		goto d
	}
	C = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(C) != 0) != 0 {
		e = c
		goto g
	}
d:
	e = b
g:
	w = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
a:
	m.G0 = b + 2128
	return
c:
	return
e:
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto h
	}
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	goto a
f:
	y = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	goto a
h:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	goto a
}
func Fn803(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, b, h, i, j, k, l, n, c, d, e, o int32
	var p, q, r, s, t, u, v, w, x, y, z, A, B, C, D, E int64
	var f int64
	var F float64
	g = m.G0
	b = g - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(h-(b+96)) < 131073 {
		goto b
	}
	Fn937(m, b+96)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
b:
	p = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	j = Fn2630(m, b+64, 30960, 5)
	a = m.M
	if j != 0 {
		goto e
	}
	r = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	k = Fn2630(m, b+48, 89216, 6)
	a = m.M
	if k == 0 {
		goto f
	}
e:
	t = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	Fn799(m, b+80, b, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto g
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
		goto d
	}
	if d&2147483519 == 67 {
		goto d
	}
	F = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(F) != 0) != 0 {
		e = c
		goto h
	}
d:
	e = b
h:
	z = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
a:
	m.G0 = b + 2144
	return
c:
	return
f:
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto i
	}
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	goto a
g:
	B = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	goto a
i:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	goto a
}
func Fn813(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var i, a, j, k, l, n, o, p int32
	var q, r, d, e, s, t, f, c, g, u, v, h int64
	var w float64
	i = m.G0
	a = i - 2208
	m.G0 = a
	if 33030144 <= uint32(a+160) {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(j-(a+160)) < 131073 {
		goto b
	}
	Fn937(m, a+160)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	q = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = q
	r = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = r
	Fn2649(m, a+144, a+80, 4488, 1404584)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(a)+152))
	if n != 7 {
		goto c
	}
	w = *(*float64)(unsafe.Add(b, uint32(a)+144))
	if base.I32_trunc_sat_f64_u(w) == 0 {
		goto d
	}
c:
	d = 1
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	e = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = e
	s = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = s
	t = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = d
	Fn528(m, a+144, l1, a+64, a+48)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = f
	c = 1
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c
	u = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	*(*int64)(unsafe.Add(b, uint32(a))) = g
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = c
	Fn280(m, a+144, l1, a+32, a+16, a)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
d:
	h = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(b, uint32(l0))) = h
	m.G0 = a + 2208
	return
a:
	return
}
func Fn816(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o int32
	var d, e, p, f, g, q, r, s int64
	var t, h, u float64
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
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = l + l1
	t = *(*float64)(unsafe.Add(a, uint32(c)+2376))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = t
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2384)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	p = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	Fn2649(m, b+48, b+16, 70904, 1410560)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+48))
	f = *(*int64)(unsafe.Add(a, uint32(b)+56))
	if base.I32_wrap_i64(f) != 7 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(h) == 0 {
		goto d
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*float64)(unsafe.Add(a, uint32(l0))) = h
e:
	m.G0 = b + 2128
	return
a:
	return
d:
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2400)))
	u = *(*float64)(unsafe.Add(a, uint32(c)+2392))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	q = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	Fn2649(m, b+32, b, 99216, 1410632)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto e
}
func Fn818(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, n, c, d, o, p int32
	var e, f, g float64
	var q, r, h, s, t, i int64
	j = m.G0
	b = j - 2096
	m.G0 = b
	if 33030144 <= uint32(b+32) {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+32)) < 131073 {
		goto c
	}
	Fn937(m, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
	}
c:
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	c = n + l1
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2560)))
	e = *(*float64)(unsafe.Add(a, uint32(c)+2552))
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = base.I64_extend_i32_u(d) & 255
	if 1 < uint32((d+-1)&255) {
		goto e
	}
	f = float64(0)
	if base.F64_gt(e, f)|base.F64_lt(e, f) == 1 {
		goto a
	}
b:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = b + 2096
	return
d:
	return
a:
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2272)))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = h
	g = *(*float64)(unsafe.Add(a, uint32(c)+2264))
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = g
	if h != 7 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(g) == 0 {
		goto b
	}
f:
	s = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	Fn2536(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if d&255 == 0 {
		goto b
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	o = Fn2524(m, b+16)
	a = m.M
	if o == 0 {
		goto b
	}
	goto a
	goto a
}
func Fn851(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var h, b, i, j, k, l, n, o, c, d, e int32
	var p, q, r, s, t, u, v, w, x, y, z, A, B, C, f, g int64
	var D, E, F, G int64
	var H float64
	h = m.G0
	b = h - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(i-(b+208)) < 131073 {
		goto b
	}
	Fn937(m, b+208)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	p = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	Fn838(m, b+192, b, b+128)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	Fn2649(m, b+176, b+112, 81912, 1285496)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	Fn2476(m, b+160, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto d
	}
	f = 2
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	H = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(H) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	F = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
f:
	m.G0 = b + 2256
	return
a:
	return
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto f
}
func Fn853(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var h, b, i, j, k, l, n, o, c, d, e int32
	var p, q, r, s, t, u, v, w, x, y, z, A, B, C, f, g int64
	var D, E, F, G int64
	var H float64
	h = m.G0
	b = h - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(i-(b+208)) < 131073 {
		goto b
	}
	Fn937(m, b+208)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	p = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	Fn838(m, b+192, b, b+128)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	Fn2649(m, b+176, b+112, 81944, 1286216)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	Fn2476(m, b+160, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto d
	}
	f = 2
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	H = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(H) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	F = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
f:
	m.G0 = b + 2256
	return
a:
	return
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto f
}
func Fn888(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, i, j, k int32
	var d, l, n, o, p, q, r, s, t, u int64
	var v, w, c, e, x float64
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
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	l = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	Fn2649(m, b+48, b+32, 87584, 1153304)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+56))
	if o != 1 {
		goto c
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+48))
	if base.F64_eq(v, float64(5)) != 0 {
		c = float64(1)
		goto d
	}
c:
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	Fn2649(m, l0, b+16, 87584, 1153376)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	w = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = base.F64_convert_i32_u(base.B2i32(r == 1) & base.F64_eq(w, float64(3)))
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	e = float64(0)
	if base.F64_gt(c, e)|base.F64_lt(c, e) != 0 {
		goto e
	}
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	Fn2649(m, b+48, b, 87584, 1153448)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+48))
	u = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(base.B2i32(u == 1) & base.F64_eq(x, float64(27)))
e:
	m.G0 = b + 2112
	return
a:
	return
}
func Fn900(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, b, s, t, f, i, e, u, v, c, j, g, w, x, y, k int32
	var z, A int32
	var h, B, C, l, d, n, o, D, E, F, G, H, I, J, K, L int64
	var N, O int64
	var P, p, Q, R, q float64
	r = m.G0
	b = r - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+80)) < 131073 {
		goto c
	}
	Fn937(m, b+80)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
c:
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if h == 0 {
		goto b
	}
	if h != 7 {
		goto g
	}
	P = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(P) == 0 {
		goto b
	}
g:
	f = base.I32_wrap_i64(h)
	switch f + -2 {
	case 0, 3:
		goto b
	case 1, 2:
		goto h
	default:
	}
	if f == 33 {
		goto i
	}
h:
	if f == 6 {
		goto j
	}
	p = float64(0)
k:
	q = p
l:
	if base.F64_eq(q, float64(0)) != 0 {
		goto m
	}
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = J
e:
	N = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
n:
	m.G0 = b + 2128
	return
d:
	return
i:
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	i = 48
	e = b + i
	u = 0
	v = m.G0
	c = v - i
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = *(*float64)(unsafe.Add(a, uint32(b+32)))
	g = j + base.I32_trunc_sat_f64_u(Q)
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if w == u {
		goto o
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if x != 0 {
		goto p
	}
o:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = l
a:
	o = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = o
	D = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = D
	k = base.I32_wrap_i64(o)
	if k == 33 {
		goto q
	}
	if k != 6 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(e))) = 4665131079630323712
f:
	m.G0 = c + 48
	G = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	z = Fn2630(m, b+16, 7648, 8)
	a = m.M
	q = base.F64_convert_i32_s(z)
	goto l
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto n
j:
	p = float64(1)
	goto k
p:
	y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = *(*int64)(unsafe.Add(a, uint32(j+y)))
	if d == 0 {
		n = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = n
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = n
		goto a
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
		goto a
	}
	if d&4398046511104 != 0 {
		Fn2519(m, c+32, d)
		a = m.M
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto a
r:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(e))) = 4665148671816368128
	goto f
q:
	E = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = E
	F = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = F
	Fn1317(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	R = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(R))
	goto f
m:
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	Fn880(m, b+64, l1, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	goto e
	goto e
}
func Fn906(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) {
	b := m.M
	var o, a, f, g, h, i, c int32
	var j, k, p, q, l, n, r, s, d, e, t, u int64
	o = m.G0
	a = o - 80
	m.G0 = a
	if l3 < 16384 {
		if -16383 < l3 {
			d = l1
			e = l2
			c = l3
		} else {
			Fn2690(m, a+64, l1, l2, 0, 32088147345014784)
			b = m.M
			l = *(*int64)(unsafe.Add(b, uint32(a)+72))
			n = *(*int64)(unsafe.Add(b, uint32(a)+64))
			if uint32(l3) <= 4294934644 {
				Fn2690(m, a+48, n, l, 0, 32088147345014784)
				b = m.M
				h = -48920
				if uint32(h) < uint32(l3) {
					i = l3
				} else {
					i = h
				}
				r = *(*int64)(unsafe.Add(b, uint32(a)+56))
				s = *(*int64)(unsafe.Add(b, uint32(a)+48))
				d = s
				e = r
				c = i + 32538
			} else {
				d = n
				e = l
				c = l3 + 16269
			}
		}
	} else {
		Fn2690(m, a+32, l1, l2, 0, 9222809086901354496)
		b = m.M
		j = *(*int64)(unsafe.Add(b, uint32(a)+40))
		k = *(*int64)(unsafe.Add(b, uint32(a)+32))
		if 32767 <= uint32(l3) {
			Fn2690(m, a+16, k, j, 0, 9222809086901354496)
			b = m.M
			f = 49149
			if uint32(l3) < uint32(f) {
				g = l3
			} else {
				g = f
			}
			p = *(*int64)(unsafe.Add(b, uint32(a)+24))
			q = *(*int64)(unsafe.Add(b, uint32(a)+16))
			d = q
			e = p
			c = g + -32766
		} else {
			d = k
			e = j
			c = l3 + -16383
		}
	}
	Fn2690(m, a, d, e, 0, base.I64_extend_i32_u(c+16383)<<48)
	b = m.M
	t = *(*int64)(unsafe.Add(b, uint32(a)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = u
	m.G0 = a + 80
	return
}
func Fn918(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, d, C, k, l, n, e, o, f, p, g, D, q, r, E, s int32
	var t, u, v, w, h, x, i, y, j, F, z, b int32
	var A, B int64
	a = l0
c:
	d = int32(*(*uint8)(unsafe.Add(c, uint32(a))))
	if uint32(d+-9) < 5 {
		goto b
	}
	switch d + -32 {
	case 0:
		goto b
	default:
		s = a
		t = d
	case 11:
		goto d
	case 13:
		goto e
	}
f:
	u = t + -48
	if uint32(u&255) <= 9 {
		goto g
	}
	return 0
a:
	return b
d:
	r = a + 1
	E = int32(*(*uint8)(unsafe.Add(c, uint32(r))))
	s = r
	t = E
	goto f
e:
	C = int32(*(*uint8)(unsafe.Add(c, uint32(a+1))))
	k = C + -48
	if uint32(k&255) <= 9 {
		goto h
	}
	return 0
b:
	a = a + 1
	goto c
h:
	l = 0
	n = k
	e = a + 2
i:
	o = -2147483648
	A = base.I64_extend_i32_s(l) * 10
	f = base.I32_wrap_i64(A)
	if base.I32_wrap_i64(int64(uint64(A)>>32)) != f>>31 {
		b = o
		goto a
	}
	p = n & 255
	g = f - p
	if base.B2i32(0 < p)^base.B2i32(g < f) != 0 {
		b = o
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(c, uint32(e))))
	q = D + -48
	if uint32(q&255) < 10 {
		l = g
		n = q
		e = e + 1
		goto i
	}
	b = g
	goto a
g:
	v = 0
	w = u
	h = s + 1
j:
	x = 2147483647
	B = base.I64_extend_i32_s(v) * 10
	i = base.I32_wrap_i64(B)
	if base.I32_wrap_i64(int64(uint64(B)>>32)) != i>>31 {
		b = x
		goto a
	}
	y = w & 255
	j = i + y
	if base.B2i32(y < 0)^base.B2i32(j < i) != 0 {
		b = x
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(c, uint32(h))))
	z = F + -48
	if uint32(z&255) < 10 {
		v = j
		w = z
		h = h + 1
		goto j
	}
	b = j
	goto a
}
func Fn931(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, l, d, n, o, p, q, r, s, e, z, t, u, f, b int32
	var g, A, h, v, i, B, w, x, j, y int32
	k = l0 + 4
	if uint32(k) < uint32(l0) {
		goto a
	}
	c = k
b:
	l = int32(1) << (uint(l1) % 32)
	if uint32(l) < uint32(c) {
		goto c
	}
	d = l
d:
	n = base.I32_clz(d + -1)
	if n != 0 {
		goto e
	}
	y = 0
f:
	return y
e:
	o = 32 - n
	p = o&65535 + -3
	if uint32(p) < 13 {
		goto g
	}
	q = 32 - base.I32_clz(int32(uint32(d+65539)>>16)+-1)
	r = base.I32_wrap_i64(int64(1) << (uint(base.I64_extend_i32_u(q)&65535) % 64))
	s = q & 65535 << 2
	e = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[41])))
	if e == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(r<<16+e+-4)))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[41]))) = z
	return e
a:
	c = -1
	goto b
c:
	d = c
	goto d
g:
	f = base.I32_wrap_i64(int64(1) << (uint(base.I64_extend_i32_u(o)&65535) % 64))
	b = p << 2
	g = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	if g == 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(f+g+-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = A
	return g
h:
	t = base.MemoryGrow(m, r)
	a = m.M
	if t == -1 {
		goto j
	}
	u = t << 16
k:
	return u
j:
	u = 0
	goto k
i:
	h = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	if h&65535 != 0 {
		goto l
	}
	v = 0
	i = *(*int32)(unsafe.Add(a, _consts[41]))
	if i == v {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, _consts[41])) = B
	j = i
n:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = j + f
	return j
l:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = h + f
	return h
m:
	w = 1
	x = base.MemoryGrow(m, w)
	a = m.M
	if uint32(x+w) < 2 {
		y = v
		goto f
	}
	j = x << 16
	goto n
}
func Fn956(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var J, b, K, L, N, O, l, n, g, e, P, Q, R, S, c, T int32
	var f, o, p, U, q, V, r, h, W, X, s, Y, d, Z, t, aa int32
	var u, v, ab, ac, ad, w, ae, x, y, af, ag, ah, z, ai, A, B int32
	var aj, ak, al, am, C, an, D, ao, i, j, k int32
	var E, F, G, ap, aq, H, ar, as, I, at, au, av, aw, ax, ay, az int64
	var aA, aB, aC int64
	var aD, aE, aF, aG float64
	J = m.G0
	b = J - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(K-(b+48)) < 131073 {
		goto d
	}
	Fn937(m, b+48)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto f
	}
d:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	l = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[16]))))
	g = l * 12
	e = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[17])))
	P = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[18])))
	if uint32(P) <= uint32(e) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[17]))) = e + n
	Q = *(*int32)(unsafe.Add(a, _consts[19]))
	R = 37
	*(*uint8)(unsafe.Add(a, uint32(Q+int32(uint32(e)>>4)))) = uint8(R)
	c = e
h:
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(T+c))) = N
	f = c + 32
	o = 0
i:
	p = 0
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	q = U + f
	*(*uint8)(unsafe.Add(a, uint32(q+-16))) = uint8(p)
	F = 0
	*(*int64)(unsafe.Add(a, uint32(q+-24))) = F
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	r = V + f
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(r+-8))) = F
	h = o + 2
	if 2 != h {
		f = f + 32
		o = h
		goto i
	}
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	s = X + c + h<<4
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+16)) = uint8(W)
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(Y+c)+4)) = 3
	d = O + c
	aD = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = aD
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(G)
	if uint32(base.I32_wrap_i64(G)) < 3 {
		goto a
	}
	Z = 0
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	if t == Z {
		goto a
	}
	if uint32(c) < uint32(t) {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, _consts[4]))
	u = int32(uint32(c) >> 5)
	v = aa + u&134217472 + u&224
	ap = *(*int64)(unsafe.Add(a, uint32(v)))
	aq = *(*int64)(unsafe.Add(a, uint32(v)+16))
	if ap&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aq^-1) == 0 {
		goto a
	}
j:
	ab = *(*int32)(unsafe.Add(a, _consts[3]))
	ac = 1
	*(*uint8)(unsafe.Add(a, uint32(ab+int32(uint32(c)>>9)))) = uint8(ac)
a:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(H)
	aE = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = aE
	if uint32(base.I32_wrap_i64(H)) < 3 {
		goto b
	}
	ad = 0
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	if w == ad {
		goto b
	}
	if uint32(c) < uint32(w) {
		goto k
	}
	ae = *(*int32)(unsafe.Add(a, _consts[4]))
	x = int32(uint32(c) >> 5)
	y = ae + x&134217472 + x&224
	ar = *(*int64)(unsafe.Add(a, uint32(y)))
	as = *(*int64)(unsafe.Add(a, uint32(y)+16))
	if ar&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(as^-1) == 0 {
		goto b
	}
k:
	af = *(*int32)(unsafe.Add(a, _consts[3]))
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(af+int32(uint32(c)>>9)))) = uint8(ag)
b:
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(I)
	aF = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = aF
	if uint32(base.I32_wrap_i64(I)) < 3 {
		goto c
	}
	ah = 0
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	if z == ah {
		goto c
	}
	if uint32(c) < uint32(z) {
		goto l
	}
	ai = *(*int32)(unsafe.Add(a, _consts[4]))
	A = int32(uint32(c) >> 5)
	B = ai + A&134217472 + A&224
	at = *(*int64)(unsafe.Add(a, uint32(B)))
	au = *(*int64)(unsafe.Add(a, uint32(B)+16))
	if at&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(au^-1) == 0 {
		goto c
	}
l:
	aj = *(*int32)(unsafe.Add(a, _consts[3]))
	ak = 1
	*(*uint8)(unsafe.Add(a, uint32(aj+int32(uint32(c)>>9)))) = uint8(ak)
c:
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[44]))
	C = Fn2518(m, al, 6)
	a = m.M
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	D = C + an
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(D))) = am + 27
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(C)
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ao == 0 {
		goto m
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ay
	i = b + 16
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if j < 6 {
		goto e
	}
	if j&2147483519 == 67 {
		goto e
	}
	aG = *(*float64)(unsafe.Add(a, uint32(i)))
	if base.B2i32(j != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aG) != 0) != 0 {
		k = i
		goto n
	}
e:
	k = b
n:
	az = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aA
o:
	m.G0 = b + 2096
	return
f:
	return
g:
	S = Fn2540(m, n, 37)
	a = m.M
	c = S
	goto h
m:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aC
	goto o
}
func Fn961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, b, e, f, g, h, i, j int32
	var k, l, n, o, p, q, r, s, c, t, u, v, w, x, y, z int64
	var A, B, C int64
	_, _ = g, h
	d = m.G0
	b = d - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(e-(b+192)) < 131073 {
		goto a
	}
	Fn937(m, b+192)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = 0
	k = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = k
	h = 8
	l = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l
	n = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = n
	o = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	r = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = r
	s = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = p
	Fn1155(m, b+144, b+112, b+96)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	t = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	Fn2477(m, l0, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		m.G0 = b + 2240
		return
	}
b:
	return
}
func Fn962(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var d, a, e, f, g, h, i, j int32
	var k, l, n, o, p, q, r, s, c, t, u, v, w, x, y, z int64
	var A int64
	_, _ = g, h
	d = m.G0
	a = d - 2256
	m.G0 = a
	if 33030144 <= uint32(a+208) {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(e-(a+208)) < 131073 {
		goto a
	}
	Fn937(m, a+208)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = 0
	k = *(*int64)(unsafe.Add(b, _consts[45]))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = k
	h = 8
	l = *(*int64)(unsafe.Add(b, _consts[46]))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = l
	n = *(*int64)(unsafe.Add(b, _consts[51]))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = n
	o = *(*int64)(unsafe.Add(b, _consts[52]))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	q = *(*int64)(unsafe.Add(b, uint32(l2)))
	r = *(*int64)(unsafe.Add(b, _consts[49]))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = r
	s = *(*int64)(unsafe.Add(b, _consts[50]))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = p
	Fn1155(m, a+160, a+112, a+96)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	t = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	z = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = z
	A = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = A
	Fn2477(m, l0, a+80, a+64, a+48, a+32, a+16, a)
	b = m.M
	j = m.ExcPending
	if j == 0 {
		m.G0 = a + 2256
		return
	}
b:
	return
}
func Fn1062(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, H, s, I, J, K, b, aj, d, i, ak, al, am, t, an, l int32
	var u, e, ao, ap, aq, ar, as, v, at, au, av, aw, L, n, w, f int32
	var ax, ay, az, aA, aB, aC, aD, g, j, aE, aF, aG, x, aH, o, y int32
	var h, aI, aJ, aK, aL, aM, z, aN, aO, aP, aQ, k, N, A, O, aR int32
	var c, P float64
	var aS, aT, Q, B, aU, aV, R, S, C, T, D, U, V, p, W, X int64
	var Y, aW, aX, aY, Z, E, aZ, a0, aa, ab, F, ac, G, ad, ae, q int64
	var af, ag, ah, a1, ai int64
	_, _, _, _, _, _, _ = al, at, aw, aF, aN, aQ, aR
	r = l1 << 3
	H = r + 8
	s = *(*int32)(unsafe.Add(a, _consts[53]))
	if H <= s {
		goto d
	}
	if s != 0 {
		goto i
	}
	c = float64(4096)
j:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto e
	}
	K = base.I32_trunc_sat_f64_s(c)
k:
	b = K
l:
	if b < H {
		b = b << 1
		goto l
	}
	if uint32(b) < 8193 {
		goto m
	}
	aj = m.G0
	d = aj - 32
	m.G0 = d
	i = b
f:
	ak = *(*int32)(unsafe.Add(a, _consts[2]))
	if ak != 0 {
		goto n
	}
	Fn2542(m)
	a = m.M
	goto f
d:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(l0))) = ai
	return
e:
	if base.F64_lt(c, float64(0)) != 0 {
		goto o
	}
	I = 2147483647
p:
	if base.F64_ne(c, c) != 0 {
		goto q
	}
	J = I
r:
	K = J
	goto k
i:
	c = base.F64_convert_i32_s(s)
	goto j
o:
	I = -2147483648
	goto p
q:
	J = 0
	goto r
a:
	N = 2147483647
	if uint32(k) < uint32(N) {
		goto s
	}
	A = N
t:
	P = *(*float64)(unsafe.Add(a, _consts[54]))
	if base.F64_eq(P, float64(0)) != 0 {
		goto g
	}
	if r == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, O+A, O+base.I32_trunc_sat_f64_u(P), r)
g:
	*(*int64)(unsafe.Add(a, _consts[55])) = 195
	aR = 0
	*(*float64)(unsafe.Add(a, _consts[54])) = base.F64_convert_i32_u(A)
	*(*int32)(unsafe.Add(a, _consts[53])) = b
	goto d
m:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b+7)>>3))+uint32(_consts[56]))))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(L<<1)+uint32(_consts[16]))))
	w = L * 12
	f = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[17])))
	ax = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[18])))
	if uint32(ax) <= uint32(f) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[17]))) = f + n
	ay = 0
	az = *(*int32)(unsafe.Add(a, _consts[19]))
	aA = 254
	*(*uint8)(unsafe.Add(a, uint32(az+int32(uint32(f)>>4)))) = uint8(aA)
	if n == ay {
		k = f
		goto a
	}
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, aC+f, aB, n)
	k = f
	goto a
v:
	k = v
	goto a
w:
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = au
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	aW = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(aW) >> 20)
	av = *(*int32)(unsafe.Add(a, _consts[59]))
	aw = Fn2512(m, av, 33561962, d)
	a = m.M
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = d + 32
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[17]))) = e + l
	ap = *(*int32)(unsafe.Add(a, _consts[19]))
	aq = -2
	*(*uint8)(unsafe.Add(a, uint32(ap+int32(uint32(e)>>4)))) = uint8(aq)
	if l == 0 {
		v = e
		goto b
	}
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, as+e, ar, l)
	v = e
	goto b
n:
	al = 0
	aS = *(*int64)(unsafe.Add(a, _consts[60]))
	aT = *(*int64)(unsafe.Add(a, _consts[61]))
	Q = aS + aT
	B = int64(*(*uint32)(unsafe.Add(a, _consts[62])))
	aU = *(*int64)(unsafe.Add(a, _consts[63]))
	if aU < 51 {
		D = B
		goto y
	}
	aV = *(*int64)(unsafe.Add(a, _consts[64]))
	R = aV << 1
	S = 134217728
	if R < S {
		goto z
	}
	C = S
A:
	if B < C {
		goto B
	}
	T = B
C:
	D = T
y:
	U = 134217728
	V = int64(*(*uint32)(unsafe.Add(a, _consts[57])))
	if uint64(V) < uint64(U) {
		goto D
	}
	p = 0
E:
	W = 1048576
	if uint64(W) < uint64(p) {
		goto F
	}
	X = W
G:
	if uint64(p) < uint64(D) {
		goto H
	}
	Y = D
I:
	if Q < Y {
		goto J
	}
	*(*int64)(unsafe.Add(a, _consts[60])) = 0
	Fn2561(m, Q)
	a = m.M
J:
	if uint32(i) < 8193 {
		goto K
	}
	am = Fn2562(m, i, 0)
	a = m.M
	v = am
	goto b
z:
	C = R
	goto A
B:
	T = C
	goto C
D:
	p = int64(uint64(U-V) >> 2)
	goto E
F:
	X = p
	goto G
H:
	Y = X
	goto I
K:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[56]))))
	an = Fn2560(m, t)
	a = m.M
	if an == 0 {
		goto w
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[16]))))
	u = t * 12
	e = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[17])))
	ao = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[18])))
	if uint32(ao) <= uint32(e) {
		i = l
		goto f
	}
	goto x
u:
	aD = m.G0
	g = aD - 32
	m.G0 = g
	j = n
h:
	aE = *(*int32)(unsafe.Add(a, _consts[2]))
	if aE != 0 {
		goto L
	}
	Fn2542(m)
	a = m.M
	goto h
M:
	k = z
	goto a
N:
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = aO
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	a1 = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(a1) >> 20)
	aP = *(*int32)(unsafe.Add(a, _consts[59]))
	aQ = Fn2512(m, aP, 33561962, g)
	a = m.M
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = g + 32
	goto M
O:
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[17]))) = h + o
	aJ = *(*int32)(unsafe.Add(a, _consts[19]))
	aK = -2
	*(*uint8)(unsafe.Add(a, uint32(aJ+int32(uint32(h)>>4)))) = uint8(aK)
	if o == 0 {
		z = h
		goto c
	}
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, aM+h, aL, o)
	z = h
	goto c
L:
	aF = 0
	aX = *(*int64)(unsafe.Add(a, _consts[60]))
	aY = *(*int64)(unsafe.Add(a, _consts[61]))
	Z = aX + aY
	E = int64(*(*uint32)(unsafe.Add(a, _consts[62])))
	aZ = *(*int64)(unsafe.Add(a, _consts[63]))
	if aZ < 51 {
		G = E
		goto P
	}
	a0 = *(*int64)(unsafe.Add(a, _consts[64]))
	aa = a0 << 1
	ab = 134217728
	if aa < ab {
		goto Q
	}
	F = ab
R:
	if E < F {
		goto S
	}
	ac = E
T:
	G = ac
P:
	ad = 134217728
	ae = int64(*(*uint32)(unsafe.Add(a, _consts[57])))
	if uint64(ae) < uint64(ad) {
		goto U
	}
	q = 0
V:
	af = 1048576
	if uint64(af) < uint64(q) {
		goto W
	}
	ag = af
X:
	if uint64(q) < uint64(G) {
		goto Y
	}
	ah = G
Z:
	if Z < ah {
		goto aa
	}
	*(*int64)(unsafe.Add(a, _consts[60])) = 0
	Fn2561(m, Z)
	a = m.M
aa:
	if uint32(j) < 8193 {
		goto ab
	}
	aG = Fn2562(m, j, 0)
	a = m.M
	z = aG
	goto c
Q:
	F = aa
	goto R
S:
	ac = F
	goto T
U:
	q = int64(uint64(ad-ae) >> 2)
	goto V
W:
	ag = q
	goto X
Y:
	ah = ag
	goto Z
ab:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+7)>>3))+uint32(_consts[56]))))
	aH = Fn2560(m, x)
	a = m.M
	if aH == 0 {
		goto N
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[16]))))
	y = x * 12
	h = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[17])))
	aI = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[18])))
	if uint32(aI) <= uint32(h) {
		j = o
		goto h
	}
	goto O
s:
	A = k
	goto t
}
func Fn1081(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = m.Wasi_snapshot_preview1.Fd_prestat_get(m, l0, l1)
	return a & 65535
}
func Fn1093(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, h, t, f, i, j, g, k, l, u, v, w, c int32
	var n, d, x, y, z, o int64
	var p, q, e, r float64
	_ = t
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	n = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if n == 1 {
		goto d
	}
	p = float64(0)
e:
	*(*float64)(unsafe.Add(a, uint32(l0))) = p
	if n != 1 {
		goto f
	}
	q = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	h = Fn2644(m, b+16, b)
	a = m.M
	if h != 2 {
		c = h
		goto a
	}
	t = base.B2i32(base.I32_wrap_i64(d) == 2)
	if base.I32_wrap_i64(d) == 2 {
		goto g
	}
	e = q
h:
	if base.I32_wrap_i64(d) == 2 {
		goto i
	}
	o = d
j:
	f = base.I32_wrap_i64(o)
	i = f & -129
	if i != 67 {
		goto b
	}
	if f != 1 {
		goto b
	}
	if base.F64_eq(e, float64(0)) != 0 {
		goto k
	}
	c = 0
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if c != 0 {
		goto l
	}
	r = float64(1)
m:
	*(*float64)(unsafe.Add(a, uint32(l0))) = r
f:
	m.G0 = b + 32
	return
d:
	p = float64(1)
	goto e
g:
	e = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(q))
	goto h
c:
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	w = *(*int32)(unsafe.Add(a, uint32(v+l)))
	c = base.B2i32(w == u)
	goto a
b:
	g = 0
	if f != 1 {
		c = g
		goto a
	}
	if i != 67 {
		c = g
		goto a
	}
	if base.F64_ne(e, float64(0)) != 0 {
		c = g
		goto a
	}
	k = base.I32_trunc_sat_f64_u(e)
	if k != 0 {
		l = k
		goto c
	}
	c = 1
	goto a
i:
	o = 1
	goto j
k:
	j = base.I32_trunc_sat_f64_u(e)
	if j != 0 {
		l = j
		goto c
	}
	c = 1
	goto a
l:
	r = float64(0)
	goto m
}
func Fn1101(m *base.Module, l0 int32) int32 {
	b := m.M
	var f, v, c, a float64
	var w, n, g, x, h, i, o, d, p, q, e, j, r, s, k, l int32
	var t, u int32
	var y int64
	f = float64(0)
	w = 0
	n = *(*int32)(unsafe.Add(b, _consts[0]))
	v = *(*float64)(unsafe.Add(b, uint32(l0)))
	g = n + base.I32_trunc_sat_f64_u(v)
	x = *(*int32)(unsafe.Add(b, uint32(g)+4))
	h = *(*int32)(unsafe.Add(b, uint32(g)+8))
	i = *(*int32)(unsafe.Add(b, uint32(n+(x-h)+-4)))
	if i < w {
		a = f
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(g)))
	if -1 < o {
		l = o
		goto c
	}
	y = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	d = base.I32_wrap_i64(y)
	if 83 <= d {
		goto f
	}
	e = 1
b:
	j = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if -1 < j {
		goto g
	}
	if i < h {
		a = f
		goto a
	}
	c = base.F64_floor(base.F64_div(base.F64_convert_i32_s(i-h), base.F64_convert_i32_u(e)))
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto d
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto d
	}
	k = base.I32_trunc_sat_f64_s(c)
h:
	if k < 0 {
		a = f
		goto a
	}
	l = k
c:
	a = base.F64_convert_i32_u(l)
a:
	if base.F64_gt(a, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(a, float64(2.147483648e+09)) == 0 {
		goto e
	}
	return base.I32_trunc_sat_f64_s(a)
f:
	if !(85 <= uint32(d)) {
		e = 2
		goto b
	}
	if !(87 <= uint32(d)) {
		e = 4
		goto b
	}
	if d == 90 {
		goto i
	}
	p = 8
j:
	if d == 89 {
		goto k
	}
	q = p
l:
	e = q
	goto b
i:
	p = 4
	goto j
k:
	q = 2
	goto l
d:
	if base.F64_lt(c, float64(0)) != 0 {
		goto m
	}
	r = 2147483647
n:
	if base.F64_ne(c, c) != 0 {
		goto o
	}
	s = r
p:
	k = s
	goto h
g:
	if j*e+h <= i {
		l = j
		goto c
	}
	a = f
	goto a
m:
	r = -2147483648
	goto n
o:
	s = 0
	goto p
e:
	if base.F64_lt(a, float64(0)) != 0 {
		goto q
	}
	t = 2147483647
r:
	if base.F64_ne(a, a) != 0 {
		goto s
	}
	u = t
t:
	return u
q:
	t = -2147483648
	goto r
s:
	u = 0
	goto t
}
func Fn1102(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, I, J, K, as, d, g, at, au, av, r, aw, L, s, i int32
	var ax, ay, N, az, aA, aB, aC, O, P, t, j, aD, aE, aF, Q, aG int32
	var e, h, aH, aI, aJ, u, aK, R, v, k, aL, aM, S, aN, aO, aP int32
	var aQ, f, T, U, w, x, l, n, o, aR, V, aS, W, aT, aU, y int32
	var z, X, A, B, Y, aV, Z int32
	var aW, aX, aa, C, aY, aZ, ab, ac, D, ad, E, ae, af, p, ag, ah int64
	var ai, a0, a1, a2, aj, F, a3, a4, ak, al, G, am, H, an, ao, q int64
	var ap, aq, ar, a5 int64
	_, _, _, _, _, _ = au, az, aC, aI, aN, aQ
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	c = *(*int32)(unsafe.Add(a, uint32(b+l1)))
	I = c << 1
	J = I + 6
	if uint32(J) < 8193 {
		goto h
	}
	K = 67
	as = m.G0
	d = as - 32
	m.G0 = d
	g = J
b:
	at = *(*int32)(unsafe.Add(a, _consts[2]))
	if at != 0 {
		goto i
	}
	Fn2542(m)
	a = m.M
	goto b
a:
	*(*int32)(unsafe.Add(a, uint32(b+f))) = c
	if c == 0 {
		goto c
	}
	T = c & 3
	if uint32(c) < 4 {
		z = 0
		goto j
	}
	U = 0
	w = f
	x = l1
k:
	l = b + w
	n = 4
	o = b + x
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(o+n))))
	*(*uint16)(unsafe.Add(a, uint32(l+n))) = uint16(aR)
	V = 6
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(o+5))))
	*(*uint16)(unsafe.Add(a, uint32(l+V))) = uint16(aS)
	W = 8
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(o+V))))
	*(*uint16)(unsafe.Add(a, uint32(l+W))) = uint16(aT)
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(o+7))))
	*(*uint16)(unsafe.Add(a, uint32(l+10))) = uint16(aU)
	y = U + n
	if c&-4 != y {
		U = y
		w = w + W
		x = x + n
		goto k
	}
	if T == 0 {
		goto c
	}
	z = y
j:
	X = 4
	A = z + l1 + b + X
	B = f + z<<1 + b + X
	Y = T
l:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(aV)
	Z = Y + -1
	if Z != 0 {
		A = A + 1
		B = B + 2
		Y = Z
		goto l
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(f)
	return
h:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(I+13)>>3))+uint32(_consts[56]))))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(O<<1)+uint32(_consts[16]))))
	t = O * 12
	j = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[17])))
	aD = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[18])))
	if uint32(aD) <= uint32(j) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[17]))) = j + P
	aE = *(*int32)(unsafe.Add(a, _consts[19]))
	aF = 67
	*(*uint8)(unsafe.Add(a, uint32(aE+int32(uint32(j)>>4)))) = uint8(aF)
	f = j
	goto a
n:
	f = N
	goto a
o:
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = aA
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	a0 = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(a0) >> 20)
	aB = *(*int32)(unsafe.Add(a, _consts[59]))
	aC = Fn2512(m, aB, 33561962, d)
	a = m.M
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = d + 32
	goto n
p:
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[17]))) = i + L
	ay = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*uint8)(unsafe.Add(a, uint32(ay+int32(uint32(i)>>4)))) = uint8(K)
	N = i
	goto d
i:
	au = 0
	aW = *(*int64)(unsafe.Add(a, _consts[60]))
	aX = *(*int64)(unsafe.Add(a, _consts[61]))
	aa = aW + aX
	C = int64(*(*uint32)(unsafe.Add(a, _consts[62])))
	aY = *(*int64)(unsafe.Add(a, _consts[63]))
	if aY < 51 {
		E = C
		goto q
	}
	aZ = *(*int64)(unsafe.Add(a, _consts[64]))
	ab = aZ << 1
	ac = 134217728
	if ab < ac {
		goto r
	}
	D = ac
s:
	if C < D {
		goto t
	}
	ad = C
u:
	E = ad
q:
	ae = 134217728
	af = int64(*(*uint32)(unsafe.Add(a, _consts[57])))
	if uint64(af) < uint64(ae) {
		goto v
	}
	p = 0
w:
	ag = 1048576
	if uint64(ag) < uint64(p) {
		goto x
	}
	ah = ag
y:
	if uint64(p) < uint64(E) {
		goto z
	}
	ai = E
A:
	if aa < ai {
		goto B
	}
	*(*int64)(unsafe.Add(a, _consts[60])) = 0
	Fn2561(m, aa)
	a = m.M
B:
	if uint32(g) < 8193 {
		goto C
	}
	av = Fn2562(m, g, K)
	a = m.M
	N = av
	goto d
r:
	D = ab
	goto s
t:
	ad = D
	goto u
v:
	p = int64(uint64(ae-af) >> 2)
	goto w
x:
	ah = p
	goto y
z:
	ai = ah
	goto A
C:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+7)>>3))+uint32(_consts[56]))))
	aw = Fn2560(m, r)
	a = m.M
	if aw == 0 {
		goto o
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[16]))))
	s = r * 12
	i = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[17])))
	ax = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[18])))
	if uint32(ax) <= uint32(i) {
		g = L
		goto b
	}
	goto p
m:
	Q = 67
	aG = m.G0
	e = aG - 32
	m.G0 = e
	h = P
e:
	aH = *(*int32)(unsafe.Add(a, _consts[2]))
	if aH != 0 {
		goto D
	}
	Fn2542(m)
	a = m.M
	goto e
E:
	f = S
	goto a
F:
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = aO
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	a5 = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(a5) >> 20)
	aP = *(*int32)(unsafe.Add(a, _consts[59]))
	aQ = Fn2512(m, aP, 33561962, e)
	a = m.M
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = e + 32
	goto E
g:
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[17]))) = k + R
	aM = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*uint8)(unsafe.Add(a, uint32(aM+int32(uint32(k)>>4)))) = uint8(Q)
	S = k
	goto f
D:
	aI = 0
	a1 = *(*int64)(unsafe.Add(a, _consts[60]))
	a2 = *(*int64)(unsafe.Add(a, _consts[61]))
	aj = a1 + a2
	F = int64(*(*uint32)(unsafe.Add(a, _consts[62])))
	a3 = *(*int64)(unsafe.Add(a, _consts[63]))
	if a3 < 51 {
		H = F
		goto G
	}
	a4 = *(*int64)(unsafe.Add(a, _consts[64]))
	ak = a4 << 1
	al = 134217728
	if ak < al {
		goto H
	}
	G = al
I:
	if F < G {
		goto J
	}
	am = F
K:
	H = am
G:
	an = 134217728
	ao = int64(*(*uint32)(unsafe.Add(a, _consts[57])))
	if uint64(ao) < uint64(an) {
		goto L
	}
	q = 0
M:
	ap = 1048576
	if uint64(ap) < uint64(q) {
		goto N
	}
	aq = ap
O:
	if uint64(q) < uint64(H) {
		goto P
	}
	ar = H
Q:
	if aj < ar {
		goto R
	}
	*(*int64)(unsafe.Add(a, _consts[60])) = 0
	Fn2561(m, aj)
	a = m.M
R:
	if uint32(h) < 8193 {
		goto S
	}
	aJ = Fn2562(m, h, Q)
	a = m.M
	S = aJ
	goto f
H:
	G = ak
	goto I
J:
	am = G
	goto K
L:
	q = int64(uint64(an-ao) >> 2)
	goto M
N:
	aq = q
	goto O
P:
	ar = aq
	goto Q
S:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+7)>>3))+uint32(_consts[56]))))
	aK = Fn2560(m, u)
	a = m.M
	if aK == 0 {
		goto F
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[16]))))
	v = u * 12
	k = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[17])))
	aL = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[18])))
	if uint32(aL) <= uint32(k) {
		h = R
		goto e
	}
	goto g
	goto g
}
func Fn1128(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, o, p, q, r, k, d, B, C, D, l, b, s, c, t, E int32
	var e, u, F, f, v, G, g, w, H, h, x, I, i, y, J, j int32
	var z, K, n, L int32
	var N float64
	A = 0
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	p = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	q = 195
	r = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[16]))))
	k = p * 12
	d = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[17])))
	B = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[18])))
	if uint32(B) <= uint32(d) {
		D = Fn2540(m, r, q)
		a = m.M
		l = D
	} else {
		*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[17]))) = d + r
		C = *(*int32)(unsafe.Add(a, _consts[19]))
		*(*uint8)(unsafe.Add(a, uint32(C+int32(uint32(d)>>4)))) = uint8(q)
		l = d
	}
	b = o + l
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	N = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = int32(*(*uint16)(unsafe.Add(a, uint32(o+base.I32_trunc_sat_f64_u(N))+4)))
	if c&64 == s {
		e = A
	} else {
		t = 1
		*(*int32)(unsafe.Add(a, uint32(b))) = t
		E = 100
		*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(E)
		e = t
	}
	if c&1 != 0 {
		u = e + 1
		*(*int32)(unsafe.Add(a, uint32(b))) = u
		F = 103
		*(*uint8)(unsafe.Add(a, uint32(b+e)+4)) = uint8(F)
		f = u
	} else {
		f = e
	}
	if c&2 != 0 {
		v = f + 1
		*(*int32)(unsafe.Add(a, uint32(b))) = v
		G = 105
		*(*uint8)(unsafe.Add(a, uint32(b+f)+4)) = uint8(G)
		g = v
	} else {
		g = f
	}
	if c&4 != 0 {
		w = g + 1
		*(*int32)(unsafe.Add(a, uint32(b))) = w
		H = 109
		*(*uint8)(unsafe.Add(a, uint32(b+g)+4)) = uint8(H)
		h = w
	} else {
		h = g
	}
	if c&8 != 0 {
		x = h + 1
		*(*int32)(unsafe.Add(a, uint32(b))) = x
		I = 115
		*(*uint8)(unsafe.Add(a, uint32(b+h)+4)) = uint8(I)
		i = x
	} else {
		i = h
	}
	if c&16 != 0 {
		y = i + 1
		*(*int32)(unsafe.Add(a, uint32(b))) = y
		J = 117
		*(*uint8)(unsafe.Add(a, uint32(b+i)+4)) = uint8(J)
		j = y
	} else {
		j = i
	}
	if c&128 != 0 {
		z = j + 1
		*(*int32)(unsafe.Add(a, uint32(b))) = z
		K = 118
		*(*uint8)(unsafe.Add(a, uint32(b+j)+4)) = uint8(K)
		n = z
	} else {
		n = j
	}
	if c&32 == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = n + 1
		L = 121
		*(*uint8)(unsafe.Add(a, uint32(b+n)+4)) = uint8(L)
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(l)
	return
}
func Fn1181(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, g, r, h, i, j, e, c, s, t, u, d, f, k, l int32
	var n, v, w, x, y int32
	var o, z float64
	var p, A, B, C, D, E, F, G int64
	q = m.G0
	b = q - 96
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g < 6 {
		goto b
	}
	if g&-129 == 67 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	h = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	i = 7
	j = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[16]))))
	e = h * 12
	c = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[17])))
	s = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[18])))
	if uint32(s) <= uint32(c) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[17]))) = c + j
	t = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*uint8)(unsafe.Add(a, uint32(t+int32(uint32(c)>>4)))) = uint8(i)
	d = c
d:
	f = r + d
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 281474976841728
	k = d + 16
	l = 2147483647
	if uint32(k) < uint32(l) {
		goto e
	}
	n = l
f:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = n
	o = base.F64_convert_i32_u(d)
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = o
	p = 7
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	A = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	Fn1182(m, b+64, b+48, b+32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w != 0 {
		goto g
	}
	z = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(z) == 0 {
		goto h
	}
g:
	D = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn1283(m, b+64, b+16, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = b + 96
	return
b:
	Fn2538(m, 42, 31704)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	u = Fn2540(m, j, i)
	a = m.M
	d = u
	goto d
e:
	n = k
	goto f
a:
	return
}
func Fn1202(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, d, e int32
	var f, g, h, i, j, k, l, n, o, p, q, r, s, t, u, v int64
	var w, x, y, z int64
	c = m.G0
	b = c - 80
	m.G0 = b
	f = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if f&4294967167 == 67 {
		goto b
	}
	g = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if g&4294967167 != 67 {
		goto c
	}
	h = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
d:
	l = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l1))) = n
b:
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if o&4294967167 == 67 {
		goto e
	}
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if p&4294967167 != 67 {
		goto f
	}
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
a:
	u = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l2))) = v
e:
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	Fn1201(m, l0, b+16, b)
	a = m.M
	m.G0 = b + 80
	return
c:
	j = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	Fn1016(m, b+64, b+48)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		goto d
	}
g:
	return
f:
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	Fn1016(m, b+64, b+32)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto g
	}
	goto a
	goto a
}
func Fn1209(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, I, b, l, n, f, J, K, L, o, p, q, j, r, N, O int32
	var c, s, t, g, P, Q, R, u, v, w, k, x, y, z, A int32
	var S, B, C, T, D, E, F, U, V, d, G, W, X, e float64
	var h, Y, Z, i, aa, ab int64
	_, _ = H, N
	H = 0
	I = m.G0
	b = I - 64
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	S = *(*float64)(unsafe.Add(a, _consts[66]))
	n = l1
c:
	B = float64(0)
	f = l + base.I32_trunc_sat_f64_u(S) + n*24
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch J + -4 {
	case 0:
		goto d
	default:
		e = B
	case 2, 5:
		goto e
	case 4:
		goto f
	}
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 64
	return
g:
	e = B
	goto a
e:
	A = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if A != -1 {
		n = A
		goto c
	}
	goto g
f:
	q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if q != -1 {
		goto h
	}
	e = float64(1)
	goto a
d:
	K = *(*int32)(unsafe.Add(a, _consts[67]))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(L)
	if K&4 != 0 {
		goto i
	}
	C = float64(0)
j:
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = C
	h = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	Y = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = Z
	o = Fn2644(m, b+16, b)
	a = m.M
	if o == 2 {
		goto k
	}
	p = o
l:
	e = base.F64_convert_i32_s(p)
	goto a
i:
	C = float64(16)
	goto j
k:
	p = 0
	goto l
h:
	j = q
m:
	r = b + 48
	N = 0
	O = m.G0
	c = O - 64
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	T = *(*float64)(unsafe.Add(a, _consts[66]))
	t = j
n:
	D = float64(0)
	g = s + base.I32_trunc_sat_f64_u(T) + t*24
	P = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch P + -4 {
	case 0:
		goto o
	default:
		d = D
	case 2, 5:
		goto p
	case 4:
		goto q
	}
b:
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(r))) = d
	m.G0 = c + 64
	G = float64(0)
	W = *(*float64)(unsafe.Add(a, uint32(b)+48))
	if base.F64_eq(W, G) != 0 {
		e = G
		goto a
	}
	X = *(*float64)(unsafe.Add(a, _consts[66]))
	z = *(*int32)(unsafe.Add(a, uint32(l+j*24+base.I32_trunc_sat_f64_u(X))+16))
	if z != -1 {
		j = z
		goto m
	}
	e = float64(1)
	goto a
r:
	d = D
	goto b
p:
	y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if y != -1 {
		t = y
		goto n
	}
	goto r
q:
	w = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if w != -1 {
		goto s
	}
	d = float64(1)
	goto b
o:
	Q = *(*int32)(unsafe.Add(a, _consts[67]))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(R)
	if Q&4 != 0 {
		goto t
	}
	E = float64(0)
u:
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = E
	i = 1
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = i
	aa = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c))) = ab
	u = Fn2644(m, c+16, c)
	a = m.M
	if u == 2 {
		goto v
	}
	v = u
w:
	d = base.F64_convert_i32_s(v)
	goto b
t:
	E = float64(16)
	goto u
v:
	v = 0
	goto w
s:
	k = w
x:
	Fn1209(m, c+48, k)
	a = m.M
	F = float64(0)
	U = *(*float64)(unsafe.Add(a, uint32(c)+48))
	if base.F64_eq(U, F) != 0 {
		d = F
		goto b
	}
	V = *(*float64)(unsafe.Add(a, _consts[66]))
	x = *(*int32)(unsafe.Add(a, uint32(s+k*24+base.I32_trunc_sat_f64_u(V))+16))
	if x != -1 {
		k = x
		goto x
	}
	d = float64(1)
	goto b
}
func Fn1211(m *base.Module, l0 int32) int32 {
	a := m.M
	var H, g, I, J, K, d, o, j, L, p, b, N, q, h, k, c int32
	var O, P, Q, R, S, T, U, e, r, l, V, W, s, t, X, Y int32
	var i, Z, u, v, w, x, aa, ab, n, ac, y, z, ad, ae, af, A int32
	var B, C, ag, D, E int32
	var f, F, ah, ai, aj, ak float64
	var G int64
	_, _, _ = K, X, Y
	H = m.G0
	g = H - 16
	m.G0 = g
	I = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if I&2 != 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	C = J
f:
	ag = 0
	D = Fn1052(m, 1, ag)
	a = m.M
	ak = *(*float64)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, uint32(C+D*24+base.I32_trunc_sat_f64_u(ak))+4)) = l0
	E = D
g:
	m.G0 = g + 16
	return E
e:
	K = 0
	d = *(*int32)(unsafe.Add(a, _consts[68]))
	o = (d + 1) << 3
	j = *(*int32)(unsafe.Add(a, _consts[69]))
	if o <= j {
		goto h
	}
	if j != 0 {
		goto i
	}
	f = float64(4096)
j:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto b
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto b
	}
	p = base.I32_trunc_sat_f64_s(f)
k:
	b = p
l:
	if b < o {
		b = b << 1
		goto l
	}
	if uint32(b) < 8193 {
		goto m
	}
	N = Fn2540(m, b, 0)
	a = m.M
	e = N
a:
	r = 2147483647
	if uint32(e) < uint32(r) {
		goto n
	}
	l = r
o:
	F = *(*float64)(unsafe.Add(a, _consts[70]))
	if base.F64_eq(F, float64(0)) != 0 {
		goto c
	}
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[68]))
	s = W << 3
	if s == V {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, t+l, t+base.I32_trunc_sat_f64_u(F), s)
c:
	*(*int64)(unsafe.Add(a, _consts[71])) = 195
	X = 0
	*(*float64)(unsafe.Add(a, _consts[70])) = base.F64_convert_i32_u(l)
	*(*int32)(unsafe.Add(a, _consts[69])) = b
h:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(g))) = G
	Y = 0
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = *(*int32)(unsafe.Add(a, _consts[68]))
	ah = *(*float64)(unsafe.Add(a, _consts[70]))
	u = Z<<3 + base.I32_trunc_sat_f64_u(ah)
	v = 2147483647
	if uint32(u) < uint32(v) {
		goto p
	}
	w = v
q:
	x = i + w
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(x))) = l0
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[68]))
	n = 1
	*(*int32)(unsafe.Add(a, _consts[68])) = ab + n
	ac = *(*int32)(unsafe.Add(a, _consts[67]))
	y = Fn1212(m, d, n, base.B2i32(ac&144 == aa))
	a = m.M
	if n < y {
		goto d
	}
	ai = *(*float64)(unsafe.Add(a, _consts[70]))
	z = i + base.I32_trunc_sat_f64_u(ai) + d<<3
	ad = *(*int32)(unsafe.Add(a, uint32(z)))
	if ad != l0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if ae == l0 {
		goto r
	}
d:
	af = 0
	A = Fn1052(m, 2, af)
	a = m.M
	aj = *(*float64)(unsafe.Add(a, _consts[66]))
	B = i + A*24 + base.I32_trunc_sat_f64_u(aj)
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = d
	E = A
	goto g
b:
	L = Fn2527(m, f)
	a = m.M
	p = L
	goto k
i:
	f = base.F64_convert_i32_s(j)
	goto j
m:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b+7)>>3))+uint32(_consts[56]))))
	h = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[16]))))
	k = q * 12
	c = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[17])))
	O = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[18])))
	if uint32(O) <= uint32(c) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[17]))) = c + h
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[19]))
	R = 254
	*(*uint8)(unsafe.Add(a, uint32(Q+int32(uint32(c)>>4)))) = uint8(R)
	if h == P {
		e = c
		goto a
	}
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, T+c, S, h)
	e = c
	goto a
s:
	U = Fn2540(m, h, 0)
	a = m.M
	e = U
	goto a
n:
	l = e
	goto o
p:
	w = u
	goto q
r:
	*(*int32)(unsafe.Add(a, _consts[68])) = d
	C = i
	goto f
}
func Fn1215(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var an, ao, d, q, ap, C, k, r, s, D, E, F, aq, ar, G, t int32
	var as, H, b, at, I, l, u, e, au, av, aw, ax, ay, az, aA, g int32
	var J, v, aB, aC, K, L, aD, aE, aF, N, O, P, Q, R, aG, aH int32
	var S, n, T, U, w, o, x, aI, aJ, V, y, aK, W, c, aL, X int32
	var p, z, f, aM, aN, aO, aP, aQ, aR, aS, h, Y, A, aT, aU, Z int32
	var aa, aV, aW, aX, aY, ab, ac, ad, ae, aZ, a0, af, ag int32
	var a1, B, i, ah, ai, aj, j, ak, a2 float64
	var al, am int64
	_, _, _, _, _, _, _, _ = aq, aD, aE, aG, aI, aV, aW, aZ
	an = 0
	ao = m.G0
	d = ao - 16
	m.G0 = d
	q = *(*int32)(unsafe.Add(a, _consts[68]))
	if l1 < 1 {
		o = an
		x = q
		goto c
	}
	ap = 0
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	a1 = *(*float64)(unsafe.Add(a, _consts[70]))
	k = C + l0<<3
	r = l0 + 1
	s = ap
	D = q
	B = a1
h:
	E = base.I32_trunc_sat_f64_u(B)
	F = *(*int32)(unsafe.Add(a, uint32(k+E)))
	if F <= s {
		n = D
		aj = B
		T = E
		goto i
	}
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[68]))
	G = (ar + 1) << 3
	t = *(*int32)(unsafe.Add(a, _consts[69]))
	if G <= t {
		goto j
	}
	if t != 0 {
		goto k
	}
	i = float64(4096)
l:
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto d
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto d
	}
	H = base.I32_trunc_sat_f64_s(i)
m:
	b = H
n:
	if b < G {
		b = b << 1
		goto n
	}
	if uint32(b) < 8193 {
		goto o
	}
	at = Fn2540(m, b, 0)
	a = m.M
	g = at
a:
	J = 2147483647
	if uint32(g) < uint32(J) {
		goto p
	}
	v = J
q:
	ah = *(*float64)(unsafe.Add(a, _consts[70]))
	if base.F64_eq(ah, float64(0)) != 0 {
		goto e
	}
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[68]))
	K = aC << 3
	if K == aB {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, L+v, L+base.I32_trunc_sat_f64_u(ah), K)
e:
	*(*int64)(unsafe.Add(a, _consts[71])) = 195
	aD = 0
	*(*float64)(unsafe.Add(a, _consts[70])) = base.F64_convert_i32_u(v)
	*(*int32)(unsafe.Add(a, _consts[69])) = b
j:
	al = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(d))) = al
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[68]))
	ai = *(*float64)(unsafe.Add(a, _consts[70]))
	N = base.I32_trunc_sat_f64_u(ai)
	O = aF<<3 + N
	P = 2147483647
	if uint32(O) < uint32(P) {
		goto r
	}
	Q = P
s:
	R = C + Q
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = F + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = s
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[68]))
	S = aH + 1
	*(*int32)(unsafe.Add(a, _consts[68])) = S
	n = S
	aj = ai
	T = N
i:
	U = *(*int32)(unsafe.Add(a, uint32(k+T+4)))
	w = U + 1
	if l2 <= U {
		o = w
		x = n
		goto c
	}
	if r < l1+l0 {
		k = k + 8
		r = r + 1
		s = w
		D = n
		B = aj
		goto h
	}
	o = w
	x = n
c:
	if l2 < o {
		ag = x
		goto t
	}
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[68]))
	V = (aJ + 1) << 3
	y = *(*int32)(unsafe.Add(a, _consts[69]))
	if V <= y {
		goto u
	}
	if y != 0 {
		goto v
	}
	j = float64(4096)
w:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto f
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto f
	}
	W = base.I32_trunc_sat_f64_s(j)
x:
	c = W
y:
	if c < V {
		c = c << 1
		goto y
	}
	if uint32(c) < 8193 {
		goto z
	}
	aL = Fn2540(m, c, 0)
	a = m.M
	h = aL
b:
	Y = 2147483647
	if uint32(h) < uint32(Y) {
		goto A
	}
	A = Y
B:
	ak = *(*float64)(unsafe.Add(a, _consts[70]))
	if base.F64_eq(ak, float64(0)) != 0 {
		goto g
	}
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[68]))
	Z = aU << 3
	if Z == aT {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, aa+A, aa+base.I32_trunc_sat_f64_u(ak), Z)
g:
	*(*int64)(unsafe.Add(a, _consts[71])) = 195
	aV = 0
	*(*float64)(unsafe.Add(a, _consts[70])) = base.F64_convert_i32_u(A)
	*(*int32)(unsafe.Add(a, _consts[69])) = c
u:
	am = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(d))) = am
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
	aY = *(*int32)(unsafe.Add(a, _consts[68]))
	a2 = *(*float64)(unsafe.Add(a, _consts[70]))
	ab = aY<<3 + base.I32_trunc_sat_f64_u(a2)
	ac = 2147483647
	if uint32(ab) < uint32(ac) {
		goto C
	}
	ad = ac
D:
	ae = aX + ad
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(ae))) = o
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[68]))
	af = a0 + 1
	*(*int32)(unsafe.Add(a, _consts[68])) = af
	ag = af
t:
	m.G0 = d + 16
	return ag - q
d:
	as = Fn2527(m, i)
	a = m.M
	H = as
	goto m
k:
	i = base.F64_convert_i32_s(t)
	goto l
o:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b+7)>>3))+uint32(_consts[56]))))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(I<<1)+uint32(_consts[16]))))
	u = I * 12
	e = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[17])))
	au = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[18])))
	if uint32(au) <= uint32(e) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[17]))) = e + l
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[19]))
	ax = 254
	*(*uint8)(unsafe.Add(a, uint32(aw+int32(uint32(e)>>4)))) = uint8(ax)
	if l == av {
		g = e
		goto a
	}
	ay = 0
	az = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, az+e, ay, l)
	g = e
	goto a
E:
	aA = Fn2540(m, l, 0)
	a = m.M
	g = aA
	goto a
p:
	v = g
	goto q
r:
	Q = O
	goto s
f:
	aK = Fn2527(m, j)
	a = m.M
	W = aK
	goto x
v:
	j = base.F64_convert_i32_s(y)
	goto w
z:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c+7)>>3))+uint32(_consts[56]))))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(X<<1)+uint32(_consts[16]))))
	z = X * 12
	f = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[17])))
	aM = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[18])))
	if uint32(aM) <= uint32(f) {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[17]))) = f + p
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[19]))
	aP = 254
	*(*uint8)(unsafe.Add(a, uint32(aO+int32(uint32(f)>>4)))) = uint8(aP)
	if p == aN {
		h = f
		goto b
	}
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, aR+f, aQ, p)
	h = f
	goto b
F:
	aS = Fn2540(m, p, 0)
	a = m.M
	h = aS
	goto b
A:
	A = h
	goto B
C:
	ad = ab
	goto D
}
func Fn1230(m *base.Module) int32 {
	a := m.M
	var h, d, g, i, j, k, l, n, o, b, p, q, e, r, s, t int32
	var u, v, w, f, c int32
	var x, y, z, A, B, C float64
	_, _, _, _, _ = h, i, l, r, u
	h = 0
	d = *(*int32)(unsafe.Add(a, _consts[72]))
	g = *(*int32)(unsafe.Add(a, _consts[73]))
	if g <= d {
		b = -1
	} else {
		x = *(*float64)(unsafe.Add(a, _consts[74]))
		if base.F64_eq(x, float64(0)) != 0 {
			l = 0
			n = *(*int32)(unsafe.Add(a, _consts[0]))
			z = *(*float64)(unsafe.Add(a, _consts[75]))
			o = int32(*(*uint8)(unsafe.Add(a, uint32(n+base.I32_trunc_sat_f64_u(z)+d)+4)))
			b = o
		} else {
			i = 0
			j = *(*int32)(unsafe.Add(a, _consts[0]))
			y = *(*float64)(unsafe.Add(a, _consts[75]))
			k = int32(*(*uint16)(unsafe.Add(a, uint32(j+base.I32_trunc_sat_f64_u(y)+d<<1)+4)))
			b = k
		}
	}
	*(*int32)(unsafe.Add(a, _consts[76])) = 1
	if b&-1024 != 55296 {
		c = b
	} else {
		p = 0
		q = *(*int32)(unsafe.Add(a, _consts[67]))
		if q&144 == p {
			c = b
		} else {
			e = d + 1
			if g <= e {
				c = b
			} else {
				A = *(*float64)(unsafe.Add(a, _consts[74]))
				if base.F64_eq(A, float64(0)) != 0 {
					u = 0
					v = *(*int32)(unsafe.Add(a, _consts[0]))
					C = *(*float64)(unsafe.Add(a, _consts[75]))
					w = int32(*(*uint8)(unsafe.Add(a, uint32(v+base.I32_trunc_sat_f64_u(C)+e)+4)))
					f = w
				} else {
					r = 0
					s = *(*int32)(unsafe.Add(a, _consts[0]))
					B = *(*float64)(unsafe.Add(a, _consts[75]))
					t = int32(*(*uint16)(unsafe.Add(a, uint32(s+base.I32_trunc_sat_f64_u(B)+e<<1)+4)))
					f = t
				}
				if f&64512 != 56320 {
					c = b
				} else {
					*(*int32)(unsafe.Add(a, _consts[76])) = 2
					c = b<<10 + f + -56613888
				}
			}
		}
	}
	return c
}
func Fn1241(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, f, g, v, w, x, n, o, y, z, A, B, C, D, p, h int32
	var i, X, q, Y, Z, E, r, aa, F, b, ab, G, j, s, c, ac int32
	var ad, ae, af, ag, ah, ai, d, H, t, aj, ak, I, J, al, am, an int32
	var K, L, N, O, ao, ap, P, k, Q, R, l int32
	var aq, u, e, S, T, U float64
	var V int64
	_, _, _, _ = Y, al, am, ao
	W = m.G0
	f = W - 16
	m.G0 = f
	g = *(*int32)(unsafe.Add(a, _consts[68]))
	if l1 < 1 {
		l = g
		goto a
	}
	if l3 < 1 {
		l = g
		goto a
	}
	v = 0
	aq = *(*float64)(unsafe.Add(a, _consts[70]))
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	x = g
	u = aq
	n = v
	o = v
e:
	y = w + base.I32_trunc_sat_f64_u(u)
	z = 3
	A = y + (o+l0)<<(uint(z)%32)
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = y + (n+l2)<<(uint(z)%32)
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D < B {
		goto f
	}
	p = D
g:
	h = *(*int32)(unsafe.Add(a, uint32(A)+4))
	i = *(*int32)(unsafe.Add(a, uint32(C)+4))
	X = base.B2i32(h < i)
	if h < i {
		goto h
	}
	q = i
i:
	if q < p {
		k = x
		U = u
		goto j
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[68]))
	E = (Z + 1) << 3
	r = *(*int32)(unsafe.Add(a, _consts[69]))
	if E <= r {
		goto k
	}
	if r != 0 {
		goto l
	}
	e = float64(4096)
m:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto c
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto c
	}
	F = base.I32_trunc_sat_f64_s(e)
n:
	b = F
o:
	if b < E {
		b = b << 1
		goto o
	}
	if uint32(b) < 8193 {
		goto p
	}
	ab = Fn2540(m, b, 0)
	a = m.M
	d = ab
b:
	H = 2147483647
	if uint32(d) < uint32(H) {
		goto q
	}
	t = H
r:
	S = *(*float64)(unsafe.Add(a, _consts[70]))
	if base.F64_eq(S, float64(0)) != 0 {
		goto d
	}
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[68]))
	I = ak << 3
	if I == aj {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, J+t, J+base.I32_trunc_sat_f64_u(S), I)
d:
	*(*int64)(unsafe.Add(a, _consts[71])) = 195
	al = 0
	*(*float64)(unsafe.Add(a, _consts[70])) = base.F64_convert_i32_u(t)
	*(*int32)(unsafe.Add(a, _consts[69])) = b
k:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(f))) = V
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[68]))
	T = *(*float64)(unsafe.Add(a, _consts[70]))
	K = an<<3 + base.I32_trunc_sat_f64_u(T)
	L = 2147483647
	if uint32(K) < uint32(L) {
		goto s
	}
	N = L
t:
	O = w + N
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(O))) = p
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[68]))
	P = ap + 1
	*(*int32)(unsafe.Add(a, _consts[68])) = P
	k = P
	U = T
j:
	Q = o + X
	if l1 <= Q {
		l = k
		goto a
	}
	R = n + base.B2i32(i <= h)
	if R < l3 {
		x = k
		u = U
		n = R
		o = Q
		goto e
	}
	l = k
a:
	m.G0 = f + 16
	return l - g
f:
	p = B
	goto g
h:
	q = h
	goto i
c:
	aa = Fn2527(m, e)
	a = m.M
	F = aa
	goto n
l:
	e = base.F64_convert_i32_s(r)
	goto m
p:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b+7)>>3))+uint32(_consts[56]))))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(G<<1)+uint32(_consts[16]))))
	s = G * 12
	c = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[17])))
	ac = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[18])))
	if uint32(ac) <= uint32(c) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[17]))) = c + j
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[19]))
	af = 254
	*(*uint8)(unsafe.Add(a, uint32(ae+int32(uint32(c)>>4)))) = uint8(af)
	if j == ad {
		d = c
		goto b
	}
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, ah+c, ag, j)
	d = c
	goto b
u:
	ai = Fn2540(m, j, 0)
	a = m.M
	d = ai
	goto b
q:
	t = d
	goto r
s:
	N = K
	goto t
}
func Fn1252(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b float64
	var u, v, w, x, y, k, V, W, z int64
	var X, A, Y, l, B, C, Z, aa, ab, D, E, ac, F, G, ad, ae int32
	var af, ag, ah, ai, n, aj, ak, al, o, am, an, H, ao, ap, aq, ar int32
	var c, I, as, at, au, i, f, J, d, K, g, L, e, p, j, h int32
	var av, N, aw, ax, ay, q, r, s, O, t, az, P, Q, aA, R, S int32
	var T, U, aB, aC int32
	_, _, _ = ar, as, aB
	b = *(*float64)(unsafe.Add(a, uint32(l2)))
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	v = u + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto g
	}
	w = base.I64_reinterpret_f64(b)
	if 18444492273895866367 < uint64(w) {
		goto h
	}
	x = w
i:
	k = x
c:
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(aa+l1)+16)) = k
	if l1 == Z {
		goto a
	}
	ab = 0
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	if D == ab {
		goto a
	}
	E = int32(uint32(l1) >> 4)
	if uint32(l1) < uint32(D) {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, _consts[4]))
	F = int32(uint32(l1) >> 5)
	G = ac + F&134217472 + F&224
	V = *(*int64)(unsafe.Add(a, uint32(G)))
	W = *(*int64)(unsafe.Add(a, uint32(G)+16))
	if V&(int64(1)<<(uint(base.I64_extend_i32_u(E))%64))&(W^-1) == 0 {
		goto k
	}
j:
	ad = *(*int32)(unsafe.Add(a, _consts[3]))
	ae = 1
	*(*uint8)(unsafe.Add(a, uint32(ad+int32(uint32(l1)>>9)))) = uint8(ae)
k:
	af = *(*int32)(unsafe.Add(a, _consts[19]))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af+E))))
	switch ag + -246 {
	case 0, 2:
		goto a
	default:
	}
	ah = 248
	ai = *(*int32)(unsafe.Add(a, _consts[77]))
	n = int32(uint32(l1) >> 13)
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai+n))))
	switch aj + -1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
a:
	if l1 == 0 {
		goto n
	}
	ar = 0
	c = *(*int32)(unsafe.Add(a, _consts[78]))
	I = *(*int32)(unsafe.Add(a, _consts[79]))
	if c == I {
		goto o
	}
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[80]))
	au = *(*int32)(unsafe.Add(a, _consts[81]))
	R = c
	S = I
	T = at
	U = au
p:
	*(*int32)(unsafe.Add(a, uint32(U+(S+-1)&(R+T)<<2))) = l1
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, _consts[78])) = aC + 1
n:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	return
b:
	k = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(b)) | -2251799813685248
	goto c
g:
	if base.F64_ge(b, float64(0)) == 0 {
		goto q
	}
	if base.F64_lt(b, float64(4.294967296e+09)) != 0 {
		goto b
	}
q:
	if base.F64_ge(b, float64(2.251799813685248e+15)) == 0 {
		goto d
	}
	if base.F64_lt(b, float64(2.251804108652544e+15)) == 0 {
		goto d
	}
	C = base.I32_trunc_sat_f64_u(base.F64_add(b, float64(-2.251799813685248e+15)))
r:
	k = base.I64_extend_i32_u(C) | -2212217395085312
	goto c
h:
	x = 9221120237041090560
	goto i
d:
	X = 0
	A = Fn2518(m, X, 4)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	l = A + Y
	y = base.I64_trunc_sat_f64_u(base.F64_abs(b))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(l))) = base.F64_lt(b, float64(0))
	if uint64(y) < 4294967296 {
		goto s
	}
	B = 2
t:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = B
	C = A
	goto r
s:
	B = 1
	goto t
e:
	aq = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*uint8)(unsafe.Add(a, uint32(aq+int32(uint32(l1)>>4)))) = uint8(ah)
	goto a
m:
	if l1&8191 != 0 {
		goto a
	}
	goto e
l:
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[82]))
	o = al + n*12
	am = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	if am&8 == ak {
		H = n
		goto u
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)+8))
	H = an
u:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	ap = base.I32_rem_u_s(l1-H<<13, ao)
	if ap == 0 {
		goto e
	}
	goto a
v:
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if c != 0 {
		goto w
	}
	i = 64
x:
	f = Fn930(m, i<<2)
	a = m.M
	if f == 0 {
		goto v
	}
	J = 0
	d = *(*int32)(unsafe.Add(a, _consts[81]))
	if c == J {
		goto f
	}
	K = c & 3
	g = c + -1
	L = *(*int32)(unsafe.Add(a, _consts[80]))
	if uint32(c) < 4 {
		r = J
		goto y
	}
	e = f
	p = 0
z:
	j = L + p
	h = 2
	av = *(*int32)(unsafe.Add(a, uint32(d+j&g<<(uint(h)%32))))
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	N = 4
	aw = *(*int32)(unsafe.Add(a, uint32(d+(j+1)&g<<(uint(h)%32))))
	*(*int32)(unsafe.Add(a, uint32(e+N))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(d+(j+h)&g<<(uint(h)%32))))
	*(*int32)(unsafe.Add(a, uint32(e+8))) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(d+(j+3)&g<<(uint(h)%32))))
	*(*int32)(unsafe.Add(a, uint32(e+12))) = ay
	q = p + N
	if c&-4 != q {
		e = e + 16
		p = q
		goto z
	}
	if K == 0 {
		goto f
	}
	r = q
y:
	s = r + L
	O = K
	t = f + r<<2
A:
	az = *(*int32)(unsafe.Add(a, uint32(d+s&g<<2)))
	*(*int32)(unsafe.Add(a, uint32(t))) = az
	P = O + -1
	if P != 0 {
		s = s + 1
		O = P
		t = t + 4
		goto A
	}
f:
	Fn932(m, d)
	a = m.M
	Q = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = i
	*(*int32)(unsafe.Add(a, _consts[81])) = f
	*(*int32)(unsafe.Add(a, _consts[80])) = Q
	aA = *(*int32)(unsafe.Add(a, _consts[78]))
	R = aA
	S = i
	T = Q
	U = f
	goto p
w:
	i = c << 1
	goto x
}
func Fn1255(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, b, h, w, i, f, x, y, z, j, A, c, k, B, l, g int32
	var C, D, E, F, G, H, I, J, K int32
	var L, N, O, P float64
	var n, d, o, p, q, r, e, s, t, u int64
	v = m.G0
	b = v - 48
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h == 6 {
		goto e
	}
	if h != 33 {
		goto f
	}
	w = 0
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	L = *(*float64)(unsafe.Add(a, uint32(l1)))
	f = i + base.I32_trunc_sat_f64_u(L)
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if x == w {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if y != 0 {
		goto h
	}
g:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
a:
	p = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	A = m.G0
	c = A - 48
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if k == 6 {
		goto i
	}
	if k != 33 {
		goto j
	}
	B = 0
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	N = *(*float64)(unsafe.Add(a, uint32(b)))
	g = l + base.I32_trunc_sat_f64_u(N)
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if C == B {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if D != 0 {
		goto l
	}
k:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = r
b:
	t = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(c))) = u
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = t
	Fn1255(m, l0, c)
	a = m.M
c:
	m.G0 = c + 48
d:
	m.G0 = b + 48
	return
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	P = *(*float64)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(I+base.I32_trunc_sat_f64_u(P))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[83]))))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(int32(uint32(K)>>4) & 1)
	goto d
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
h:
	z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = *(*int64)(unsafe.Add(a, uint32(i+z)))
	if d == 0 {
		o = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
		goto a
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
		goto a
	}
	if d&4398046511104 != 0 {
		j = b + 32
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto a
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	O = *(*float64)(unsafe.Add(a, uint32(b)))
	G = *(*int32)(unsafe.Add(a, uint32(F+base.I32_trunc_sat_f64_u(O))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[83]))))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(int32(uint32(H)>>4) & 1)
	goto c
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
l:
	E = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = *(*int64)(unsafe.Add(a, uint32(l+E)))
	if e == 0 {
		s = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = s
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = s
		goto b
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
		goto b
	}
	if e&4398046511104 != 0 {
		Fn2519(m, c+32, e)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto b
}
func Fn1286(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, d, i, j, k, l, n, o int32
	var p, q, e, r, s, t, u, v, w int64
	var f, g, x, c float64
	h = m.G0
	b = h - 64
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d == 7 {
		goto b
	}
	if d != 33 {
		goto d
	}
	p = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	Fn1279(m, b+48, b+32)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+56))
	if 1 < uint64(e+-1) {
		goto e
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+48))
	g = float64(0)
	c = base.F64_convert_i32_u(base.F64_gt(f, g) | base.F64_lt(f, g) ^ 1)
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 64
	return
b:
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	x = *(*float64)(unsafe.Add(a, uint32(l1)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n+base.I32_trunc_sat_f64_u(x))+4)))
	c = base.F64_convert_i32_u(o & 1)
	goto a
d:
	t = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	Fn1163(m, b+48, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l1))) = w
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l != 7 {
		c = float64(0)
		goto a
	}
	goto b
c:
	return
e:
	if base.B2i32(e == 0) != 0 {
		c = base.F64_convert_i32_u(int32(1))
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	j = Fn2524(m, b+16)
	a = m.M
	c = base.F64_convert_i32_u(base.B2i32(j == 0))
	goto a
}
func Fn1303(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, b, g, d, h, i, s, t, u, j, v, w, x, k, y, z int32
	var A, l int32
	var B, C, n, D, E, o, c float64
	var p, F, G, H, I, J, K, L, e, f, q int64
	_ = t
	r = m.G0
	b = r - 64
	m.G0 = b
	B = *(*float64)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	C = *(*float64)(unsafe.Add(a, uint32(l2)))
	n = B
d:
	d = base.I32_trunc_sat_f64_u(n)
	h = g + d
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if i&16 != 0 {
		goto e
	}
	s = i | 16
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(s)
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, _consts[84])) = u + 1
e:
	if d == base.I32_trunc_sat_f64_u(C) {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	j = base.I32_wrap_i64(p)
	if j == 7 {
		goto c
	}
	if j != 33 {
		goto f
	}
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	Fn1165(m, b+32, b+16)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+40))
	D = *(*float64)(unsafe.Add(a, uint32(b)+32))
	o = D
	e = I
g:
	if base.I32_wrap_i64(e) != 0 {
		c = o
		f = e
		goto h
	}
i:
	z = Fn1362(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	c = base.F64_convert_i32_u(z)
	f = 7
h:
	l = base.I32_trunc_sat_f64_u(c)
	if l == d {
		goto a
	}
	if f&4294967295 != 7 {
		goto a
	}
	if l == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = f
	*(*float64)(unsafe.Add(a, uint32(l1))) = c
	n = c
	goto d
j:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	m.G0 = b + 64
	return
a:
	goto j
c:
	E = *(*float64)(unsafe.Add(a, uint32(b)+48))
	k = g + base.I32_trunc_sat_f64_u(E)
	L = int64(*(*uint8)(unsafe.Add(a, uint32(k)+5)))
	y = *(*int32)(unsafe.Add(a, uint32(k)+8))
	o = base.F64_convert_i32_s(y)
	e = L
	goto g
f:
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	Fn1163(m, b+48, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x != 7 {
		goto i
	}
	goto c
b:
	return
}
func Fn1314(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, u, b, h, f, v, w, x, i, j, y, z, c, k, g, A int32
	var B, C, l int32
	var D, E float64
	var n, d, o, p, F, G, H, q, e, r, s, I, J, K int64
	t = 0
	u = m.G0
	b = u - 48
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	D = *(*float64)(unsafe.Add(a, uint32(l1)))
	f = h + base.I32_trunc_sat_f64_u(D)
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if v == t {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if w != 0 {
		goto f
	}
e:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
a:
	p = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	F = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	j = base.I32_wrap_i64(p)
	if j == 33 {
		goto g
	}
	if j != 6 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
c:
	m.G0 = b + 48
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = *(*int64)(unsafe.Add(a, uint32(h+x)))
	if d == 0 {
		o = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
		goto a
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
		goto a
	}
	if d&4398046511104 != 0 {
		i = b + 32
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
g:
	G = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	y = 0
	z = m.G0
	c = z - 48
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	E = *(*float64)(unsafe.Add(a, uint32(b)))
	g = k + base.I32_trunc_sat_f64_u(E)
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if A == y {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if B != 0 {
		goto j
	}
i:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = q
b:
	s = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = s
	I = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = I
	l = base.I32_wrap_i64(s)
	if l == 33 {
		goto k
	}
	if l != 6 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
d:
	m.G0 = c + 48
	goto c
j:
	C = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = *(*int64)(unsafe.Add(a, uint32(k+C)))
	if e == 0 {
		r = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = r
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = r
		goto b
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
		goto b
	}
	if e&4398046511104 != 0 {
		Fn2519(m, c+32, e)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto b
l:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
k:
	J = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = K
	Fn1314(m, l0, c)
	a = m.M
	goto d
}
func Fn1343(m *base.Module) int32 {
	b := m.M
	var i, a, j, k, l, n, o, p, q, r, s int32
	var c, d, e, f, t, u, v, w, x, g, h, y, z int64
	_ = q
	i = m.G0
	a = i - 192
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	j = *(*int32)(unsafe.Add(b, _consts[85]))
	if j != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[85])) = 1
	d = 4678141600721797120
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = d
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = e
	Fn1163(m, a+176, a+80)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = 4644477853214179328
	l = Fn1344(m)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+128)) = base.F64_convert_i32_u(l)
	f = 7
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = f
	t = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = x
	Fn1550(m, a+112, a+64, a+48, a+32, 0)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, _consts[86]))
	if p != 0 {
		goto c
	}
	q = Fn1345(m)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	g = 6
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = g
	h = 4678145998768308224
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = h
	y = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = z
	*(*int64)(unsafe.Add(b, uint32(a))) = h
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = g
	Fn1182(m, a+112, a+16, a)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.G0 = a + 192
	return 57544
a:
	return 0
}
func Fn1365(m *base.Module) int32 {
	b := m.M
	var i, a, j, k, l, n, o, p, q, r, s int32
	var c, d, e, f, t, u, v, w, x, g, h, y, z int64
	_ = q
	i = m.G0
	a = i - 192
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	j = *(*int32)(unsafe.Add(b, _consts[87]))
	if j != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[87])) = 1
	d = 4678154794861330432
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = d
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = e
	Fn1163(m, a+176, a+80)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = 4644477853214179328
	l = Fn1366(m)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+128)) = base.F64_convert_i32_u(l)
	f = 7
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = f
	t = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = x
	Fn1550(m, a+112, a+64, a+48, a+32, 0)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, _consts[86]))
	if p != 0 {
		goto c
	}
	q = Fn1345(m)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	g = 6
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = g
	h = 4678145998768308224
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = h
	y = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = z
	*(*int64)(unsafe.Add(b, uint32(a))) = h
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = g
	Fn1182(m, a+112, a+16, a)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.G0 = a + 192
	return 57640
a:
	return 0
}
func Fn1367(m *base.Module) int32 {
	b := m.M
	var i, a, j, k, l, n, o, p, q, r, s int32
	var c, d, e, f, t, u, v, w, x, g, h, y, z int64
	_ = q
	i = m.G0
	a = i - 192
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	j = *(*int32)(unsafe.Add(b, _consts[88]))
	if j != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[88])) = 1
	d = 4678155894372958208
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = d
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = e
	Fn1163(m, a+176, a+80)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = 4644477853214179328
	l = Fn1368(m)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+128)) = base.F64_convert_i32_u(l)
	f = 7
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = f
	t = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = x
	Fn1550(m, a+112, a+64, a+48, a+32, 0)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, _consts[86]))
	if p != 0 {
		goto c
	}
	q = Fn1345(m)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	g = 6
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = g
	h = 4678145998768308224
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = h
	y = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = z
	*(*int64)(unsafe.Add(b, uint32(a))) = h
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = g
	Fn1182(m, a+112, a+16, a)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.G0 = a + 192
	return 57648
a:
	return 0
}
func Fn1378(m *base.Module) int32 {
	b := m.M
	var i, a, j, k, l, n, o, p, q, r, s int32
	var c, d, e, f, t, u, v, w, x, g, h, y, z int64
	_ = q
	i = m.G0
	a = i - 192
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	j = *(*int32)(unsafe.Add(b, _consts[89]))
	if j != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[89])) = 1
	d = 4678161391931097088
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = d
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = e
	Fn1163(m, a+176, a+80)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = 4644477853214179328
	l = Fn1379(m)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+128)) = base.F64_convert_i32_u(l)
	f = 7
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = f
	t = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = x
	Fn1550(m, a+112, a+64, a+48, a+32, 0)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, _consts[86]))
	if p != 0 {
		goto c
	}
	q = Fn1345(m)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	g = 6
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = g
	h = 4678145998768308224
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = h
	y = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = z
	*(*int64)(unsafe.Add(b, uint32(a))) = h
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = g
	Fn1182(m, a+112, a+16, a)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.G0 = a + 192
	return 57688
a:
	return 0
}
func Fn1380(m *base.Module) int32 {
	b := m.M
	var i, a, j, k, l, n, o, p, q, r, s int32
	var c, d, e, f, t, u, v, w, x, g, h, y, z int64
	_ = q
	i = m.G0
	a = i - 192
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	j = *(*int32)(unsafe.Add(b, _consts[90]))
	if j != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[90])) = 1
	d = 4678162491442724864
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = d
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = e
	Fn1163(m, a+176, a+80)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = 4644477853214179328
	l = Fn1381(m)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+128)) = base.F64_convert_i32_u(l)
	f = 7
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = f
	t = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = x
	Fn1550(m, a+112, a+64, a+48, a+32, 0)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, _consts[86]))
	if p != 0 {
		goto c
	}
	q = Fn1345(m)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	g = 6
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = g
	h = 4678145998768308224
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = h
	y = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = z
	*(*int64)(unsafe.Add(b, uint32(a))) = h
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = g
	Fn1182(m, a+112, a+16, a)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.G0 = a + 192
	return 57696
a:
	return 0
}
func Fn1382(m *base.Module) int32 {
	b := m.M
	var i, a, j, k, l, n, o, p, q, r, s int32
	var c, d, e, f, t, u, v, w, x, g, h, y, z int64
	_ = q
	i = m.G0
	a = i - 192
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	j = *(*int32)(unsafe.Add(b, _consts[91]))
	if j != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[91])) = 1
	d = 4678163590954352640
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = d
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = e
	Fn1163(m, a+176, a+80)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = 4644477853214179328
	l = Fn1383(m)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+128)) = base.F64_convert_i32_u(l)
	f = 7
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = f
	t = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = x
	Fn1550(m, a+112, a+64, a+48, a+32, 0)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, _consts[86]))
	if p != 0 {
		goto c
	}
	q = Fn1345(m)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	g = 6
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = g
	h = 4678145998768308224
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = h
	y = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = z
	*(*int64)(unsafe.Add(b, uint32(a))) = h
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = g
	Fn1182(m, a+112, a+16, a)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.G0 = a + 192
	return 57704
a:
	return 0
}
func Fn1417(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, q, f, F, G, aq, c, g, ar, as, at, r, au, H, s, j int32
	var av, aw, I, ax, ay, az, aA, J, K, t, k, aB, aC, aD, L, aE int32
	var d, h, aF, aG, aH, u, aI, N, v, l, aJ, aK, O, aL, aM, aN int32
	var aO, e, P, w, Q, R, x, n, b, S, T, U, y, V, W, X int32
	var aP float64
	var aQ, aR, Y, z, aS, aT, Z, aa, A, ab, B, ac, ad, o, ae, af int64
	var ag, aU, aV, aW, ah, C, aX, aY, ai, aj, D, ak, E, al, am, p int64
	var an, ao, ap, aZ int64
	_, _, _, _, _, _ = as, ax, aA, aG, aL, aO
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	aP = *(*float64)(unsafe.Add(a, uint32(l1)))
	q = base.I32_trunc_sat_f64_u(aP)
	f = *(*int32)(unsafe.Add(a, uint32(i+q)))
	F = f + 6
	if uint32(F) < 8193 {
		goto g
	}
	G = 195
	aq = m.G0
	c = aq - 32
	m.G0 = c
	g = F
b:
	ar = *(*int32)(unsafe.Add(a, _consts[2]))
	if ar != 0 {
		goto h
	}
	Fn2542(m)
	a = m.M
	goto b
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(e)
	*(*int32)(unsafe.Add(a, uint32(i+e))) = f
	if f < 1 {
		goto i
	}
	P = 2147483647
	if uint32(q) < uint32(P) {
		goto j
	}
	w = P
k:
	Q = 2147483647
	if uint32(e) < uint32(Q) {
		goto l
	}
	R = Q
m:
	x = w
	n = R
n:
	b = int32(*(*uint8)(unsafe.Add(a, uint32(i+4+x))))
	if 90 < uint32(b) {
		goto o
	}
	if 64 < uint32(b) {
		goto p
	}
	S = b
q:
	y = S
c:
	*(*uint8)(unsafe.Add(a, uint32(i+n)+4)) = uint8(y)
	V = n + 1
	if V < n {
		goto r
	}
	W = V
s:
	X = x + 1
	if X < w+f {
		x = X
		n = W
		goto n
	}
i:
	return
g:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+13)>>3))+uint32(_consts[56]))))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1)+uint32(_consts[16]))))
	t = J * 12
	k = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[17])))
	aB = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[18])))
	if uint32(aB) <= uint32(k) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[17]))) = k + K
	aC = *(*int32)(unsafe.Add(a, _consts[19]))
	aD = 195
	*(*uint8)(unsafe.Add(a, uint32(aC+int32(uint32(k)>>4)))) = uint8(aD)
	e = k
	goto a
u:
	e = I
	goto a
v:
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = ay
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	aU = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(aU) >> 20)
	az = *(*int32)(unsafe.Add(a, _consts[59]))
	aA = Fn2512(m, az, 33561962, c)
	a = m.M
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = c + 32
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[17]))) = j + H
	aw = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*uint8)(unsafe.Add(a, uint32(aw+int32(uint32(j)>>4)))) = uint8(G)
	I = j
	goto d
h:
	as = 0
	aQ = *(*int64)(unsafe.Add(a, _consts[60]))
	aR = *(*int64)(unsafe.Add(a, _consts[61]))
	Y = aQ + aR
	z = int64(*(*uint32)(unsafe.Add(a, _consts[62])))
	aS = *(*int64)(unsafe.Add(a, _consts[63]))
	if aS < 51 {
		B = z
		goto x
	}
	aT = *(*int64)(unsafe.Add(a, _consts[64]))
	Z = aT << 1
	aa = 134217728
	if Z < aa {
		goto y
	}
	A = aa
z:
	if z < A {
		goto A
	}
	ab = z
B:
	B = ab
x:
	ac = 134217728
	ad = int64(*(*uint32)(unsafe.Add(a, _consts[57])))
	if uint64(ad) < uint64(ac) {
		goto C
	}
	o = 0
D:
	ae = 1048576
	if uint64(ae) < uint64(o) {
		goto E
	}
	af = ae
F:
	if uint64(o) < uint64(B) {
		goto G
	}
	ag = B
H:
	if Y < ag {
		goto I
	}
	*(*int64)(unsafe.Add(a, _consts[60])) = 0
	Fn2561(m, Y)
	a = m.M
I:
	if uint32(g) < 8193 {
		goto J
	}
	at = Fn2562(m, g, G)
	a = m.M
	I = at
	goto d
y:
	A = Z
	goto z
A:
	ab = A
	goto B
C:
	o = int64(uint64(ac-ad) >> 2)
	goto D
E:
	af = o
	goto F
G:
	ag = af
	goto H
J:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+7)>>3))+uint32(_consts[56]))))
	au = Fn2560(m, r)
	a = m.M
	if au == 0 {
		goto v
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[16]))))
	s = r * 12
	j = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[17])))
	av = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[18])))
	if uint32(av) <= uint32(j) {
		g = H
		goto b
	}
	goto w
t:
	L = 195
	aE = m.G0
	d = aE - 32
	m.G0 = d
	h = K
e:
	aF = *(*int32)(unsafe.Add(a, _consts[2]))
	if aF != 0 {
		goto K
	}
	Fn2542(m)
	a = m.M
	goto e
L:
	e = O
	goto a
M:
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = aM
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	aZ = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(aZ) >> 20)
	aN = *(*int32)(unsafe.Add(a, _consts[59]))
	aO = Fn2512(m, aN, 33561962, d)
	a = m.M
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = d + 32
	goto L
N:
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[17]))) = l + N
	aK = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*uint8)(unsafe.Add(a, uint32(aK+int32(uint32(l)>>4)))) = uint8(L)
	O = l
	goto f
K:
	aG = 0
	aV = *(*int64)(unsafe.Add(a, _consts[60]))
	aW = *(*int64)(unsafe.Add(a, _consts[61]))
	ah = aV + aW
	C = int64(*(*uint32)(unsafe.Add(a, _consts[62])))
	aX = *(*int64)(unsafe.Add(a, _consts[63]))
	if aX < 51 {
		E = C
		goto O
	}
	aY = *(*int64)(unsafe.Add(a, _consts[64]))
	ai = aY << 1
	aj = 134217728
	if ai < aj {
		goto P
	}
	D = aj
Q:
	if C < D {
		goto R
	}
	ak = C
S:
	E = ak
O:
	al = 134217728
	am = int64(*(*uint32)(unsafe.Add(a, _consts[57])))
	if uint64(am) < uint64(al) {
		goto T
	}
	p = 0
U:
	an = 1048576
	if uint64(an) < uint64(p) {
		goto V
	}
	ao = an
W:
	if uint64(p) < uint64(E) {
		goto X
	}
	ap = E
Y:
	if ah < ap {
		goto Z
	}
	*(*int64)(unsafe.Add(a, _consts[60])) = 0
	Fn2561(m, ah)
	a = m.M
Z:
	if uint32(h) < 8193 {
		goto aa
	}
	aH = Fn2562(m, h, L)
	a = m.M
	O = aH
	goto f
P:
	D = ai
	goto Q
R:
	ak = D
	goto S
T:
	p = int64(uint64(al-am) >> 2)
	goto U
V:
	ao = p
	goto W
X:
	ap = ao
	goto Y
aa:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+7)>>3))+uint32(_consts[56]))))
	aI = Fn2560(m, u)
	a = m.M
	if aI == 0 {
		goto M
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[16]))))
	v = u * 12
	l = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[17])))
	aJ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[18])))
	if uint32(aJ) <= uint32(l) {
		h = N
		goto e
	}
	goto N
j:
	w = q
	goto k
l:
	R = e
	goto m
o:
	if uint32(b) < 192 {
		y = b
		goto c
	}
	if b != 215 {
		goto ab
	}
	T = b
ac:
	if uint32(b) < 223 {
		goto ad
	}
	U = b
ae:
	y = U
	goto c
p:
	S = b + 32
	goto q
ab:
	T = b + 32
	goto ac
ad:
	U = T
	goto ae
r:
	W = 2147483647
	goto s
}
func Fn1427(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, d, e, n, o, f, p, g, q, r int32
	var s, c float64
	var t, u, h, v, w, x, y, z, i, A, B, C, D, E int64
	j = m.G0
	b = j - 144
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != 12 {
		goto c
	}
	l = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	s = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(s))+8))
	if e == l {
		goto d
	}
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	n = Fn1410(m, b+96)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_s(n)
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	f = Fn1411(m, b+80, b+64, b+48)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if f != -1 {
		goto e
	}
d:
	c = float64(0)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 144
	return
c:
	Fn2538(m, 42, 37024)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	g = *(*int32)(unsafe.Add(a, uint32(d+e+f<<2)))
	if g != 0 {
		goto f
	}
	c = float64(0)
	goto b
a:
	return
f:
	i = 1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_s(g + -1)
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	Fn1428(m, b+128, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = float64(1)
	goto b
}
func Fn1438(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, d, l, n, e int32
	var o, p, q, r, s, t, u, v, w, x int64
	var f, h, c, y, g float64
	i = m.G0
	b = i - 48
	m.G0 = b
	o = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if o == 1 {
		d = l1
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j != 1 {
		goto d
	}
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	d = b + 32
a:
	f = *(*float64)(unsafe.Add(a, uint32(d)))
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if t == 1 {
		e = l2
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l != 1 {
		goto e
	}
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	e = b + 32
b:
	h = math.Float64frombits(uint64(0x7ff8000000000000))
	c = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_ne(c, c) != 0 {
		g = h
		goto c
	}
	if base.F64_ne(f, float64(1))&base.F64_ne(f, float64(-1)) != 0 {
		goto f
	}
	if base.F64_eq(base.F64_abs(c), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		g = h
		goto c
	}
f:
	y = Fn1333(m, f, c)
	a = m.M
	g = y
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = g
	m.G0 = b + 48
	return
d:
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	Fn1023(m, b+32, b+16)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		d = b + 32
		goto a
	}
g:
	return
e:
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	Fn1023(m, b+32, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto g
	}
	e = b + 32
	goto b
}
func Fn1448(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, c, s, t, u, v, w, x, y, h, z, e, i, j int32
	var d, A, B, f, C, k, l, n, o, g, p int64
	var D, b, q float64
	_, _ = s, v
	r = m.G0
	c = r - 16
	m.G0 = c
	d = *(*int64)(unsafe.Add(a, _consts[92]))
	if 18444492273895866367 < uint64(d) {
		goto e
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	A = *(*int64)(unsafe.Add(a, uint32(t+l1)+40))
	*(*int64)(unsafe.Add(a, _consts[92])) = A
	Fn1449(m, c, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	q = base.F64_reinterpret_i64(d)
f:
	n = base.I64_reinterpret_f64(q)
	if 18444492273895866367 < uint64(n) {
		goto g
	}
	o = n
h:
	g = o
c:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	*(*int64)(unsafe.Add(a, _consts[92])) = g
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	m.G0 = c + 16
	return
e:
	if d&4398046511104 == 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(c))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	B = *(*int64)(unsafe.Add(a, uint32(c)+8))
	D = *(*float64)(unsafe.Add(a, uint32(c)))
	b = D
	f = B
j:
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	C = *(*int64)(unsafe.Add(a, uint32(w+l1)+40))
	*(*int64)(unsafe.Add(a, _consts[92])) = C
	Fn1449(m, c, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	k = f + -1
	if 3 < uint64(k) {
		goto a
	}
	switch base.I32_wrap_i64(k) {
	default:
		q = b
		goto f
	case 1, 2:
		goto a
	case 3:
		goto k
	}
b:
	return
i:
	b = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	f = int64(uint64(d)>>43) & 255
	goto j
a:
	g = f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(b)) | -2251799813685248
	goto c
k:
	if base.F64_ge(b, float64(0)) == 0 {
		goto l
	}
	if base.F64_lt(b, float64(4.294967296e+09)) != 0 {
		goto a
	}
l:
	if base.F64_ge(b, float64(2.251799813685248e+15)) == 0 {
		goto d
	}
	if base.F64_lt(b, float64(2.251804108652544e+15)) == 0 {
		goto d
	}
	j = base.I32_trunc_sat_f64_u(base.F64_add(b, float64(-2.251799813685248e+15)))
m:
	g = base.I64_extend_i32_u(j) | -2212217395085312
	goto c
d:
	y = 0
	h = Fn2518(m, y, 4)
	a = m.M
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	e = h + z
	l = base.I64_trunc_sat_f64_u(base.F64_abs(b))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(e))) = base.F64_lt(b, float64(0))
	if uint64(l) < 4294967296 {
		goto n
	}
	i = 2
o:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
	j = h
	goto m
n:
	i = 1
	goto o
g:
	o = 9221120237041090560
	goto h
}
func Fn1468(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, d, e, n, o, f, p, g, q, r int32
	var s, c float64
	var t, u, h, v, w, x, y, z, i, A, B, C, D, E int64
	j = m.G0
	b = j - 144
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != 11 {
		goto c
	}
	l = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	s = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(s))+8))
	if e == l {
		goto d
	}
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	n = Fn1410(m, b+96)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_s(n)
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	f = Fn1411(m, b+80, b+64, b+48)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if f != -1 {
		goto e
	}
d:
	c = float64(0)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 144
	return
c:
	Fn2538(m, 42, 36968)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	g = *(*int32)(unsafe.Add(a, uint32(d+e+f<<2)))
	if g != 0 {
		goto f
	}
	c = float64(0)
	goto b
a:
	return
f:
	i = 1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_s(g + -1)
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	Fn1428(m, b+128, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = float64(1)
	goto b
}
func Fn1475(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, c, e, f, p, g, h, q, r, i, s, t, u int32
	var v, w, j, k, d float64
	var x, y, l, z, A, B, C, D int64
	n = m.G0
	b = n - 96
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o != 31 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if c&-129 == 67 {
		goto b
	}
	if c < 5 {
		goto b
	}
	v = *(*float64)(unsafe.Add(a, uint32(l2)))
	e = 0
	if base.B2i32(c == 7)&base.B2i32(base.I32_trunc_sat_f64_u(v) == e) == e {
		goto e
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
f:
	m.G0 = b + 96
	return
d:
	Fn2538(m, 42, 3928)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	w = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 12
	f = base.I32_trunc_sat_f64_u(w)
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(f)
	j = float64(0)
	p = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(g+f)+8))
	if h == p {
		d = j
		goto c
	}
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	q = Fn1410(m, b+48)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	z = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_s(q)
	A = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	D = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	i = Fn1411(m, b+32, b+16, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if i == -1 {
		d = j
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(g+h+i<<2)))
	if t != 0 {
		goto g
	}
	k = float64(0)
h:
	d = k
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	goto f
a:
	return
g:
	k = float64(1)
	goto h
}
func Fn1477(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, d, n, e, f, o, p, g, q, r, s int32
	var t, h, i, c float64
	var u, v, j, w, x, y, z, A int64
	k = m.G0
	b = k - 96
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l != 30 {
		goto c
	}
	t = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 11
	d = base.I32_trunc_sat_f64_u(t)
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(d)
	h = float64(0)
	n = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+d)+8))
	if f == n {
		c = h
		goto b
	}
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	o = Fn1410(m, b+48)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	j = 1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	w = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_s(o)
	x = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	A = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	g = Fn1411(m, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if g == -1 {
		c = h
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(e+f+g<<2)))
	if r != 0 {
		goto d
	}
	i = float64(0)
e:
	c = i
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 96
	return
c:
	Fn2538(m, 42, 40784)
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
d:
	i = float64(1)
	goto e
}
func Fn1514(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Q, R, b, z, l, A, n, u, S, T, U, B, V, C, D int32
	var E, W, o, v, w, p, q, F, c, d, x, j, r, X, e, G float64
	var Y, H, Z, aa, y, k, s, ab, f, I, ac, J, ad, ae, af, g float64
	var K, ag, L, ah, ai, h, t, N float64
	var i, O, P, aj, ak, al, am, an int64
	Q = 0
	E = float64(0)
	R = m.G0
	b = R - 48
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	W = *(*float64)(unsafe.Add(a, uint32(l1)))
	l = z + base.I32_trunc_sat_f64_u(W)
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	if A < 1 {
		N = E
		goto e
	}
	n = Q
	o = E
	u = z
f:
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(S) <= uint32(n) {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(T) <= uint32(n) {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)+4))
	i = *(*int64)(unsafe.Add(a, uint32(u+U)))
	if i == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(i) {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
c:
	P = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	aj = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aj
	if base.I32_wrap_i64(P) != 1 {
		goto h
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
i:
	v = *(*float64)(unsafe.Add(a, uint32(b)+16))
	w = math.Float64frombits(uint64(0x7ff0000000000000))
	p = base.F64_abs(o)
	if base.F64_eq(p, w) != 0 {
		h = w
		goto a
	}
	q = base.F64_abs(v)
	if base.F64_eq(q, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		h = w
		goto a
	}
	F = math.Float64frombits(uint64(0x7ff8000000000000))
	if base.F64_ne(o, o) != 0 {
		h = F
		goto a
	}
	if base.F64_ne(v, v) != 0 {
		h = F
		goto a
	}
	C = base.F64_gt(q, p)
	if C != 0 {
		goto j
	}
	c = p
k:
	if C != 0 {
		goto l
	}
	d = q
m:
	if base.F64_eq(d, float64(0)) != 0 {
		h = c
		goto a
	}
	if base.F64_eq(base.F64_sub(c, d), c) != 0 {
		h = c
		goto a
	}
	if base.F64_gt(c, float64(9.480751908109176e+153)) == 0 {
		goto n
	}
	x = float64(4.6841138145405905e-170)
	j = base.F64_mul(c, x)
	r = base.F64_mul(d, x)
	X = Fn905(m, j, j, base.F64_mul(r, r))
	a = m.M
	e = base.F64_sqrt(X)
	G = base.F64_mul(e, e)
	Y = Fn905(m, e, e, base.F64_neg(G))
	a = m.M
	H = base.F64_mul(j, j)
	Z = Fn905(m, base.F64_neg(r), r, base.F64_sub(G, H))
	a = m.M
	aa = Fn905(m, j, j, base.F64_neg(H))
	a = m.M
	t = base.F64_div(base.F64_sub(e, base.F64_div(base.F64_sub(base.F64_add(Y, Z), aa), base.F64_add(e, e))), x)
d:
	D = n + 1
	if A != D {
		n = D
		o = t
		u = u + 8
		goto f
	}
	N = t
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = N
	m.G0 = b + 48
	return
b:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O
	goto c
g:
	if i&4398046511104 != 0 {
		B = b + 16
		*(*int64)(unsafe.Add(a, uint32(B)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto c
h:
	am = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	Fn1023(m, b+16, b)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		goto i
	}
	return
a:
	t = h
	goto d
j:
	c = q
	goto k
l:
	d = p
	goto m
n:
	if base.F64_lt(d, float64(1.4916681462400413e-154)) != 0 {
		y = float64(4.6841138145405905e-170)
		k = base.F64_div(c, y)
		s = base.F64_div(d, y)
		ab = Fn905(m, k, k, base.F64_mul(s, s))
		a = m.M
		f = base.F64_sqrt(ab)
		I = base.F64_mul(f, f)
		ac = Fn905(m, f, f, base.F64_neg(I))
		a = m.M
		J = base.F64_mul(k, k)
		ad = Fn905(m, base.F64_neg(s), s, base.F64_sub(I, J))
		a = m.M
		ae = Fn905(m, k, k, base.F64_neg(J))
		a = m.M
		t = base.F64_mul(base.F64_sub(f, base.F64_div(base.F64_sub(base.F64_add(ac, ad), ae), base.F64_add(f, f))), y)
		goto d
	}
	af = Fn905(m, c, c, base.F64_mul(d, d))
	a = m.M
	g = base.F64_sqrt(af)
	K = base.F64_mul(g, g)
	ag = Fn905(m, g, g, base.F64_neg(K))
	a = m.M
	L = base.F64_mul(c, c)
	ah = Fn905(m, base.F64_neg(d), d, base.F64_sub(K, L))
	a = m.M
	ai = Fn905(m, c, c, base.F64_neg(L))
	a = m.M
	h = base.F64_sub(g, base.F64_div(base.F64_sub(base.F64_add(ag, ah), ai), base.F64_add(g, g)))
	goto a
}
func Fn1515(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, b, s, t, e, u, v, f, i, j, k, l int32
	var w, x, y, z, A, B, C, D, E, F int64
	var c, d, n, g, o, p, h, q float64
	r = m.G0
	b = r - 48
	m.G0 = b
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if w == 1 {
		e = l1
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if s != 1 {
		goto c
	}
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	e = b + 32
a:
	c = *(*float64)(unsafe.Add(a, uint32(e)))
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if B == 1 {
		f = l2
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if u != 1 {
		goto d
	}
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	f = b + 32
b:
	d = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto e
	}
	j = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
f:
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto g
	}
	l = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(l * j)
	m.G0 = b + 48
	return
c:
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	Fn1023(m, b+32, b+16)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		e = b + 32
		goto a
	}
i:
	return
d:
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	Fn1023(m, b+32, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto i
	}
	f = b + 32
	goto b
e:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		i = 0
		goto j
	}
	n = float64(4.294967296e+09)
	g = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), n)), c)
	if base.F64_lt(g, float64(0)) != 0 {
		goto k
	}
	o = g
l:
	i = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o))
j:
	j = i
	goto f
k:
	o = base.F64_add(g, n)
	goto l
g:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		k = 0
		goto m
	}
	p = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), p)), d)
	if base.F64_lt(h, float64(0)) != 0 {
		goto n
	}
	q = h
o:
	k = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
m:
	l = k
	goto h
n:
	q = base.F64_add(h, p)
	goto o
}
func Fn1529(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, q, e, f, d, r, s, t, g, u, v, w int32
	var x float64
	var h, c, i, j, k, l, n int64
	o = m.G0
	b = o - 64
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p != 51 {
		goto c
	}
	q = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	x = *(*float64)(unsafe.Add(a, uint32(l1)))
	f = base.I32_trunc_sat_f64_u(x)
	d = e + f
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if r == q {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if s != 0 {
		goto e
	}
d:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
a:
	j = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	l = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	u = Fn2644(m, b+16, b)
	a = m.M
	switch u {
	case 0, 2:
		goto f
	default:
	}
	Fn2538(m, 42, 42624)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn2538(m, 42, 42560)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = *(*int64)(unsafe.Add(a, uint32(e+t)))
	if c == 0 {
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
		goto a
	}
	if !(18444492273895866367 < uint64(c)) {
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
		goto a
	}
	if c&4398046511104 != 0 {
		g = b + 48
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto a
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(f)
	m.G0 = b + 64
	return
b:
	return
}
func Fn1535(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, k, l int32
	var c, d, e, n, o, p, q, f, g, r, s, t, u, v, w, x int64
	var y, z int64
	h = m.G0
	b = h - 144
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	d = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	Fn1161(m, b+128, b+80, b+64)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l1))) = q
	f = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	r = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	Fn1161(m, b+128, b+48, b+32)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l2))) = u
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k == 5 {
		goto b
	}
	v = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if v != 5 {
		goto c
	}
b:
	Fn2538(m, 42, 56592)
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
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	Fn2641(m, l0, b+16, b)
	a = m.M
	m.G0 = b + 144
	return
}
func Fn1539(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, l, d, z, h, i, e, n, o, p, q, f, j, g, A, r int32
	var c, s, t, B, u, v, C, w, k, D, E int32
	var F, b float64
	var x int64
	y = 0
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	F = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = l + base.I32_trunc_sat_f64_u(F)
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	h = l + z
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+19)))
	e = i & 31
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	o = int32(1) << (uint(i) % 32)
	if o < 16 {
		f = y
		goto b
	}
	if 15 < uint32(e) {
		goto d
	}
	b = base.F64_convert_i32_u(int32(5) << (uint(e) % 32))
e:
	if base.F64_gt(b, float64(-2.147483649e+09)) == 0 {
		goto c
	}
	if base.F64_lt(b, float64(2.147483648e+09)) == 0 {
		goto c
	}
	f = base.I32_trunc_sat_f64_s(b)
b:
	j = int32(int64(h) + int64(int32(20)<<(uint(i)%32)))
	if f == 0 {
		goto f
	}
	base.MemoryFill(m, j, int32(0), f)
f:
	if n < 1 {
		goto g
	}
	g = 0
h:
	A = *(*int32)(unsafe.Add(a, uint32(h+g*20)))
	r = A
i:
	c = r & int32(int64(int32(2)<<(uint(e)%32))+int64(int32(-1)))
	if o < 32769 {
		goto j
	}
	s = 2
	t = j + int32(uint32(c)>>(uint(s)%32))*20 + c<<(uint(s)%32)&12
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if B != 0 {
		goto a
	}
	u = g + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	k = u
k:
	if k != n {
		g = k
		goto h
	}
g:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	E = D & 223
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(E)
	return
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
	f = q
	goto b
d:
	b = base.F64_convert_i32_s(int32(10) << (uint(e) % 32))
	goto e
l:
	p = -2147483648
	goto m
n:
	q = 0
	goto o
p:
	w = g + 1
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(w)
	k = w
	goto k
a:
	r = c + 1
	goto i
j:
	v = j + c>>3*20 + c<<1&14
	C = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if C == 0 {
		goto p
	}
	goto a
	goto a
}
func Fn1566(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, d, c, w, j, k, x, l, n, y, z, A, B, C, D int32
	var e, E, F, G, f, H, I, o, J, K, L, N, p, q, O, r int32
	var s, P, Q, R, t, S, T, g, U, V, W, h, X, Y, u, Z int32
	var aa, ab int32
	var ac float64
	var ad, ae, af, ag, v int64
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = *(*float64)(unsafe.Add(a, uint32(l1)))
	b = base.I32_trunc_sat_f64_u(ac)
	d = i + b
	c = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if c != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l2
b:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l2
	if b == 0 {
		goto a
	}
	N = 0
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	if p == N {
		goto a
	}
	q = int32(uint32(b) >> 4)
	if uint32(b) < uint32(p) {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, _consts[4]))
	r = int32(uint32(b) >> 5)
	s = O + r&134217472 + r&224
	af = *(*int64)(unsafe.Add(a, uint32(s)))
	ag = *(*int64)(unsafe.Add(a, uint32(s)+16))
	if af&(int64(1)<<(uint(base.I64_extend_i32_u(q))%64))&(ag^-1) == 0 {
		goto h
	}
g:
	P = *(*int32)(unsafe.Add(a, _consts[3]))
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(P+int32(uint32(b)>>9)))) = uint8(Q)
h:
	R = *(*int32)(unsafe.Add(a, _consts[19]))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(R+q))))
	if t == 32 {
		goto a
	}
	if t == 246 {
		goto a
	}
	S = 32
	T = *(*int32)(unsafe.Add(a, _consts[77]))
	g = int32(uint32(b) >> 13)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T+g))))
	switch U + -1 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
a:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	return
f:
	*(*int32)(unsafe.Add(a, uint32(i+c)+24)) = l2
	w = 0
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	if j == w {
		goto b
	}
	k = int32(uint32(c) >> 4)
	if uint32(c) < uint32(j) {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, _consts[4]))
	l = int32(uint32(c) >> 5)
	n = x + l&134217472 + l&224
	ad = *(*int64)(unsafe.Add(a, uint32(n)))
	ae = *(*int64)(unsafe.Add(a, uint32(n)+16))
	if ad&(int64(1)<<(uint(base.I64_extend_i32_u(k))%64))&(ae^-1) == 0 {
		goto l
	}
k:
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(y+int32(uint32(c)>>9)))) = uint8(z)
l:
	A = *(*int32)(unsafe.Add(a, _consts[19]))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A+k))))
	switch B + -246 {
	case 0, 2:
		goto b
	default:
	}
	C = 248
	D = *(*int32)(unsafe.Add(a, _consts[77]))
	e = int32(uint32(c) >> 13)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D+e))))
	switch E + -1 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
c:
	goto b
d:
	L = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*uint8)(unsafe.Add(a, uint32(L+int32(uint32(c)>>4)))) = uint8(C)
	goto c
n:
	if c&8191 != 0 {
		goto c
	}
	goto d
m:
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[82]))
	f = G + e*12
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if H&8 == F {
		o = e
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)+8))
	o = I
o:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	K = base.I32_rem_u_s(c-o<<13, J)
	if K == 0 {
		goto d
	}
	goto c
e:
	ab = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*uint8)(unsafe.Add(a, uint32(ab+int32(uint32(b)>>4)))) = uint8(S)
	goto a
j:
	if b&8191 != 0 {
		goto a
	}
	goto e
i:
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[82]))
	h = W + g*12
	X = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if X&8 == V {
		u = g
		goto p
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)+8))
	u = Y
p:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	aa = base.I32_rem_u_s(b-u<<13, Z)
	if aa == 0 {
		goto e
	}
	goto a
	goto a
}
func Fn1579(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, d, n, c, e, o, p, f, g, h, i, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int64
	var I float64
	j = m.G0
	b = j - 96
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != 9 {
		goto b
	}
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if s&4294967167 == 67 {
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if t&4294967167 != 67 {
		goto d
	}
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
e:
	y = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l2))) = z
c:
	d = 0
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	I = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = n + base.I32_trunc_sat_f64_u(I)
	e = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if o == d {
		goto f
	}
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	Fn1227(m, l0, b+48, b+32, 0, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
g:
	m.G0 = b + 96
	return
b:
	Fn2538(m, 42, 30840)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	Fn1016(m, b+80, b+64)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto e
	}
a:
	return
f:
	if e&33 == 0 {
		i = d
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = 0
	if g < f {
		goto i
	}
	h = g
j:
	i = h
h:
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	Fn1048(m, l0, b+16, b, 0, i)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto g
i:
	h = f
	goto j
}
func Fn1588(m *base.Module, l0 float64, l1 float64) float64 {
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
	W = *(*float64)(unsafe.Add(j, uint32(E)+uint32(_consts[93])))
	X = *(*float64)(unsafe.Add(j, uint32(E)+uint32(_consts[94])))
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
		Y = *(*float64)(unsafe.Add(j, uint32(r<<3)+uint32(_consts[95])))
		return Y
	}
	ab = *(*float64)(unsafe.Add(j, uint32(r<<3)+uint32(_consts[96])))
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
	Z = *(*float64)(unsafe.Add(j, uint32(G)+uint32(_consts[93])))
	aa = *(*float64)(unsafe.Add(j, uint32(G)+uint32(_consts[94])))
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
func Fn1593(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn1023(m, c+16, c)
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
func Fn1597(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, d, f, g, h, c, i, j, k int32
	var l float64
	var n, o, p, q, r, s, t, u, v, w int64
	e = m.G0
	b = e - 112
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d&-129 == 67 {
		goto a
	}
	if d < 6 {
		goto a
	}
	l = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(d == 7)&base.B2i32(base.I32_trunc_sat_f64_u(l) == 0) != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	f = Fn2630(m, b+64, 240, 6)
	a = m.M
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	g = Fn2630(m, b+48, 30584, 7)
	a = m.M
	if f|g == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 4642648265865560064
	c = b + 96
d:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 195
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn1598(m, l0, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	m.G0 = b + 112
	return
e:
	Fn2538(m, 42, 40088)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn2538(m, 42, 40024)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	h = Fn2630(m, b+32, 2784, 6)
	a = m.M
	if h == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 4658340495817179136
	c = b + 80
	goto d
b:
	return
}
func Fn1599(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, h, i, c, j, k, l, n, o, p int64
	var q, b, f, g, r, s, t int32
	var u float64
	d = 0
	q = m.G0
	b = q - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f == 6 {
		goto c
	}
	if f != 33 {
		goto d
	}
c:
	e = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if e == 0 {
		goto e
	}
	if e != 7 {
		goto a
	}
	u = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(u) != 0 {
		goto a
	}
e:
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[97]))) = 2
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[98]))) = 4504424261091328
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 72
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 4697255167261671424
f:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	j = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	o = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn2483(m, l0, b+48, b+32, b+16, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	m.G0 = b + 112
	return
d:
	Fn2538(m, 42, 31864)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	Fn1070(m, b+96, b+64)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto f
	}
b:
	return
}
func Fn1610(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, t, u, f, i, j, k, l, n, e, o, p, q int32
	var v, w, x, y, z, g, h int64
	var c, d, r float64
	s = m.G0
	b = s - 32
	m.G0 = b
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if v == 1 {
		f = l1
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t != 1 {
		goto d
	}
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	f = b + 16
b:
	c = *(*float64)(unsafe.Add(a, uint32(f)))
	g = base.I64_reinterpret_f64(c) & 9223372036854775807
	if base.B2i32(g != 0)&base.B2i32(g != 9218868437227405312)&base.B2i32(g < 9218868437227405313) != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
c:
	m.G0 = b + 32
	return
d:
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	Fn1023(m, b+16, b)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		f = b + 16
		goto b
	}
	return
e:
	d = base.F64_abs(c)
	if base.F64_ge(d, float64(65520)) != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_copysign(math.Float64frombits(uint64(0x7ff0000000000000)), c)
		goto c
	}
	i = b + 16
	if base.F64_eq(d, d) != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	p = -13
	if p < o {
		goto h
	}
	q = p
i:
	r = Fn904(m, float64(1), q+-11)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_copysign(base.F64_mul(r, base.F64_nearest(base.F64_div(d, r))), c)
	goto c
f:
	j = 0
	h = base.I64_reinterpret_f64(d)
	k = base.I32_wrap_i64(int64(uint64(h) >> 52))
	l = 2047
	n = k & l
	if n == l {
		e = j
		goto a
	}
	if n != 0 {
		goto j
	}
	if h&4503599627370495 == 0 {
		e = j
		goto a
	}
	e = -1022 - base.I32_wrap_i64(base.I64_clz(h<<12))
a:
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	goto g
j:
	e = k&2047 + -1022
	goto a
h:
	q = o
	goto i
}
func Fn1620(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, d, c, w, j, k, x, l, n, y, z, A, B, C, D int32
	var e, E, F, G, f, H, I, o, J, K, L, N, p, q, O, r int32
	var s, P, Q, R, t, S, T, g, U, V, W, h, X, Y, u, Z int32
	var aa, ab int32
	var ac float64
	var ad, ae, af, ag, v int64
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = *(*float64)(unsafe.Add(a, uint32(l1)))
	b = base.I32_trunc_sat_f64_u(ac)
	d = i + b
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if c != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l2
b:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	if b == 0 {
		goto a
	}
	N = 0
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	if p == N {
		goto a
	}
	q = int32(uint32(b) >> 4)
	if uint32(b) < uint32(p) {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, _consts[4]))
	r = int32(uint32(b) >> 5)
	s = O + r&134217472 + r&224
	af = *(*int64)(unsafe.Add(a, uint32(s)))
	ag = *(*int64)(unsafe.Add(a, uint32(s)+16))
	if af&(int64(1)<<(uint(base.I64_extend_i32_u(q))%64))&(ag^-1) == 0 {
		goto h
	}
g:
	P = *(*int32)(unsafe.Add(a, _consts[3]))
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(P+int32(uint32(b)>>9)))) = uint8(Q)
h:
	R = *(*int32)(unsafe.Add(a, _consts[19]))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(R+q))))
	if t == 32 {
		goto a
	}
	if t == 246 {
		goto a
	}
	S = 32
	T = *(*int32)(unsafe.Add(a, _consts[77]))
	g = int32(uint32(b) >> 13)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T+g))))
	switch U + -1 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
a:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	return
f:
	*(*int32)(unsafe.Add(a, uint32(i+c)+24)) = l2
	w = 0
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	if j == w {
		goto b
	}
	k = int32(uint32(c) >> 4)
	if uint32(c) < uint32(j) {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, _consts[4]))
	l = int32(uint32(c) >> 5)
	n = x + l&134217472 + l&224
	ad = *(*int64)(unsafe.Add(a, uint32(n)))
	ae = *(*int64)(unsafe.Add(a, uint32(n)+16))
	if ad&(int64(1)<<(uint(base.I64_extend_i32_u(k))%64))&(ae^-1) == 0 {
		goto l
	}
k:
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(y+int32(uint32(c)>>9)))) = uint8(z)
l:
	A = *(*int32)(unsafe.Add(a, _consts[19]))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A+k))))
	switch B + -246 {
	case 0, 2:
		goto b
	default:
	}
	C = 248
	D = *(*int32)(unsafe.Add(a, _consts[77]))
	e = int32(uint32(c) >> 13)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D+e))))
	switch E + -1 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
c:
	goto b
d:
	L = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*uint8)(unsafe.Add(a, uint32(L+int32(uint32(c)>>4)))) = uint8(C)
	goto c
n:
	if c&8191 != 0 {
		goto c
	}
	goto d
m:
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[82]))
	f = G + e*12
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if H&8 == F {
		o = e
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)+8))
	o = I
o:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	K = base.I32_rem_u_s(c-o<<13, J)
	if K == 0 {
		goto d
	}
	goto c
e:
	ab = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*uint8)(unsafe.Add(a, uint32(ab+int32(uint32(b)>>4)))) = uint8(S)
	goto a
j:
	if b&8191 != 0 {
		goto a
	}
	goto e
i:
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[82]))
	h = W + g*12
	X = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if X&8 == V {
		u = g
		goto p
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)+8))
	u = Y
p:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	aa = base.I32_rem_u_s(b-u<<13, Z)
	if aa == 0 {
		goto e
	}
	goto a
	goto a
}
func Fn1623(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aD, q, aE, K, aF, L, N, O, P, Q, R, S, T, aG, U, r int32
	var s, V, t, u, aH, h, v, aI, aJ, W, X, i, Y, w, aK, x int32
	var aL, Z, j, y, aa, ab, ac, k, ad, ae, af, ag, z, l, n, ah int32
	var ai, A, aj, ak, o, aM, d int32
	var aN, b, e, al, am, f, an float64
	var g, B, c, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, C, D int64
	var E, F, az, aA, G, H, p, I, aB, J, aC int64
	_, _, _ = aE, aF, aH
	aD = m.G0
	q = aD - 16
	m.G0 = q
	Fn1061(m, q, l0)
	a = m.M
	aE = base.B2i32(l0 == 2)
	if l0 == 2 {
		goto i
	}
	K = 33777416
j:
	aF = base.B2i32(l0 == 1)
	if l0 == 1 {
		goto k
	}
	L = K
l:
	if l0 != 0 {
		goto m
	}
	N = 33777368
n:
	aN = *(*float64)(unsafe.Add(a, uint32(N)))
	O = base.I32_trunc_sat_f64_u(aN)
	if l0 == 2 {
		goto o
	}
	P = 33778264
p:
	if l0 == 1 {
		goto q
	}
	Q = P
r:
	if l0 != 0 {
		goto s
	}
	R = 33778252
t:
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = S + -1
	if T < 1 {
		goto u
	}
	aG = 0
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	r = aG
	s = T
v:
	V = 1
	t = int32(uint32(s+r+V) >> (uint(V) % 32))
	u = *(*int32)(unsafe.Add(a, uint32(U+O+t<<4)))
	aH = base.B2i32(l1 < u)
	if l1 < u {
		goto w
	}
	h = t
x:
	if l1 < u {
		goto y
	}
	v = s
z:
	if h < v {
		r = h
		s = v
		goto v
	}
	W = h << 4
	X = U
A:
	i = X + O + W
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if l1 < Y {
		d = l1
		goto a
	}
	w = l1 - Y
	b = base.F64_convert_i32_s(w)
	aK = *(*int32)(unsafe.Add(a, uint32(i)+4))
	x = *(*int32)(unsafe.Add(a, uint32(i)+8))
	e = base.F64_convert_i32_s(x)
	if w < 1 {
		goto c
	}
	if x < 1 {
		goto c
	}
	aL = base.I32_rem_u_s(w, x)
	an = base.F64_convert_i32_u(aL)
B:
	if base.F64_ne(an, float64(0)) != 0 {
		d = l1
		goto a
	}
	if base.F64_ge(base.F64_div(b, e), base.F64_convert_i32_s(aK)) != 0 {
		d = l1
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = aM + l1
a:
	m.G0 = q + 16
	return d
i:
	K = 33777400
	goto j
k:
	L = 33777384
	goto l
m:
	N = L
	goto n
u:
	if S == 0 {
		d = l1
		goto a
	}
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[0]))
	W = aI
	X = aJ
	goto A
o:
	P = 33778260
	goto p
q:
	Q = 33778256
	goto r
s:
	R = Q
	goto t
w:
	h = r
	goto x
y:
	v = t + -1
	goto z
c:
	g = base.I64_reinterpret_f64(e)
	B = g << 1
	if B == 0 {
		goto d
	}
	if base.F64_ne(e, e) != 0 {
		goto d
	}
	c = base.I64_reinterpret_f64(b)
	Z = 2047
	j = base.I32_wrap_i64(int64(uint64(c)>>52)) & Z
	if j != Z {
		goto C
	}
d:
	al = base.F64_mul(b, e)
	f = base.F64_div(al, al)
b:
	an = f
	goto B
C:
	ao = c << 1
	if uint64(B) < uint64(ao) {
		goto D
	}
	if ao == B {
		goto E
	}
	am = b
F:
	f = am
	goto b
D:
	y = base.I32_wrap_i64(int64(uint64(g)>>52)) & 2047
	if j != 0 {
		goto G
	}
	aa = 0
	ap = c << 12
	if ap < 0 {
		k = aa
		goto H
	}
	aq = ap
	ab = aa
I:
	ac = ab + -1
	ar = aq << 1
	if -1 < ar {
		aq = ar
		ab = ac
		goto I
	}
	k = ac
H:
	as = c << (uint(base.I64_extend_i32_u(1-k)) % 64)
	if y != 0 {
		au = as
		ad = k
		goto e
	}
	av = as
	ae = k
J:
	aw = g << 12
	if 0 <= aw {
		goto K
	}
	z = 0
L:
	C = g << (uint(base.I64_extend_i32_u(1-z)) % 64)
	D = av
	l = ae
	n = z
M:
	if l <= n {
		G = D
		A = l
		goto f
	}
	E = D
	ah = l
N:
	F = E - C
	if F <= -1 {
		az = E
		goto g
	}
	if F != 0 {
		az = F
		goto g
	}
	f = base.F64_mul(b, float64(0))
	goto b
E:
	am = base.F64_mul(b, float64(0))
	goto F
e:
	C = g&4503599627370495 | 4503599627370496
	D = au
	l = ad
	n = y
	goto M
G:
	at = c&4503599627370495 | 4503599627370496
	if y == 0 {
		av = at
		ae = j
		goto J
	}
	au = at
	ad = j
	goto e
K:
	ax = aw
	af = 0
O:
	ag = af + -1
	ay = ax << 1
	if -1 < ay {
		ax = ay
		af = ag
		goto O
	}
	z = ag
	goto L
f:
	H = G - C
	if H <= -1 {
		p = G
		goto h
	}
	if H != 0 {
		p = H
		goto h
	}
	f = base.F64_mul(b, float64(0))
	goto b
P:
	G = aA
	A = n
	goto f
g:
	aA = az << 1
	ai = ah + -1
	if n < ai {
		E = aA
		ah = ai
		goto N
	}
	goto P
h:
	if 4503599627370495 < uint64(p) {
		J = p
		o = A
		goto Q
	}
	I = p
	aj = A
R:
	ak = aj + -1
	aB = I << 1
	if uint64(I) < 2251799813685248 {
		I = aB
		aj = ak
		goto R
	}
	J = aB
	o = ak
Q:
	if o <= 0 {
		goto S
	}
	aC = J + -4503599627370496 | base.I64_extend_i32_u(o)<<52
T:
	f = base.F64_reinterpret_i64(aC | c&int64(-9223372036854775807-1))
	goto b
S:
	aC = int64(uint64(J) >> (uint(base.I64_extend_i32_u(1-o)) % 64))
	goto T
}
func Fn1669(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, c, O, P, f, s, Q, R, t, g, S, T, U, V, u, d int32
	var W, v, w, X, h, o, i, x, k, l, Y, b, y, p, q, z int32
	var Z, aa, A, B, C, D, n, ab, E, F, ac, G, H, ad, j, e int32
	var I, J, r, K, L int32
	N = m.G0
	c = N - 16
	m.G0 = c
	O = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if O&1 != 0 {
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if P&1 != 0 {
		goto b
	}
	f = 3
f:
	s = Fn1081(m, f, c+8)
	a = m.M
	if s == 0 {
		goto g
	}
	if s != 8 {
		goto c
	}
	Q = 1
	*(*uint8)(unsafe.Add(a, _consts[99])) = uint8(Q)
b:
	m.G0 = c + 16
	u = l0 + -1
h:
	d = u + 1
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if W == 47 {
		u = d
		goto h
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[100]))
	if w == v {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, _consts[101]))
	h = v
	o = w
	i = -1
j:
	x = X + o<<3
	k = *(*int32)(unsafe.Add(a, uint32(x+-8)))
	l = 0
k:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(k+l))))
	if Y != 0 {
		l = l + 1
		goto k
	}
	b = l + 0
	if i == -1 {
		goto l
	}
	if uint32(b) <= uint32(h) {
		j = h
		e = i
		goto a
	}
l:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if b != 0 {
		goto m
	}
	if y&255 != 47 {
		goto d
	}
m:
	if b == 0 {
		goto n
	}
	p = d
	q = k
	z = b
o:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	A = Z - aa
	if A != 0 {
		D = A
		goto p
	}
	B = 1
	C = z + -1
	if C != 0 {
		p = p + B
		q = q + B
		z = C
		goto o
	}
n:
	D = 0
p:
	if D != 0 {
		j = h
		e = i
		goto a
	}
	if b == 0 {
		G = y
		goto q
	}
	n = b
r:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(k+-1+n))))
	if ab != 47 {
		F = n
		goto s
	}
	E = n + -1
	if E != 0 {
		n = E
		goto r
	}
	F = 0
s:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d+F))))
	G = ac
q:
	H = G & 255
	if H == 47 {
		goto d
	}
	if H != 0 {
		j = h
		e = i
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	ad = *(*int32)(unsafe.Add(a, uint32(x+-4)))
	j = b
	e = ad
a:
	I = o + -1
	if I != 0 {
		h = j
		o = I
		i = e
		goto j
	}
	if e != -1 {
		goto t
	}
i:
	*(*int32)(unsafe.Add(a, _consts[102])) = 44
	return -1
e:
	Fn1665(m, 70)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn1665(m, 71)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if R != 0 {
		goto u
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = Fn930(m, t+1)
	a = m.M
	if g == 0 {
		goto e
	}
	S = Fn1082(m, f, g, t)
	a = m.M
	if S != 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(g+T))) = uint8(U)
	V = Fn1667(m, f, g)
	a = m.M
	if V != 0 {
		goto e
	}
	Fn932(m, g)
	a = m.M
u:
	f = f + 1
	goto f
t:
	J = d + j + -1
v:
	r = J + 1
	K = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if K == 47 {
		J = r
		goto v
	}
	if K != 0 {
		goto w
	}
	L = 33561767
x:
	*(*int32)(unsafe.Add(a, uint32(l2))) = L
	return e
w:
	L = r
	goto x
}
func Fn1678(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, p, b, q, G, r, s, H, I, f, t, J, j, u, c, d int32
	var k, v, w, K, L, e, N, x, g, O, y, z, A, B, P, C int32
	var Q, l, R, h, D, E, S, i, n, T, o int32
	F = m.G0
	p = 16
	b = F - p
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = G - q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	s = 2
	H = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	I = m.G0
	f = I - p
	m.G0 = f
	t = Fn1085(m, H, b, s, f+12)
	a = m.M
	if t == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[102])) = t
	j = -1
e:
	m.G0 = f + 16
	u = r + l2
	if j == u {
		goto a
	}
	c = j
	d = b
	k = s
	v = u
f:
	if -1 < c {
		goto g
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = K | 32
	if k == 2 {
		o = w
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = l2 - L
b:
	m.G0 = b + 16
	return o
a:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n
	T = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n + T
	o = l2
	goto b
d:
	J = *(*int32)(unsafe.Add(a, uint32(f)+12))
	j = J
	goto e
g:
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = base.B2i32(uint32(e) < uint32(c))
	if uint32(e) < uint32(c) {
		goto h
	}
	x = 0
i:
	g = d + x
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(e) < uint32(c) {
		goto j
	}
	y = 0
k:
	z = c - y
	*(*int32)(unsafe.Add(a, uint32(g))) = O + z
	if uint32(e) < uint32(c) {
		goto l
	}
	A = 4
m:
	B = d + A
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = P - z
	C = v - c
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	l = k - N
	R = m.G0
	h = R - 16
	m.G0 = h
	D = -1
	if D < l {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[102])) = 28
	i = D
c:
	m.G0 = h + 16
	if C != i {
		c = i
		d = g
		k = l
		v = C
		goto f
	}
	goto a
h:
	x = 8
	goto i
j:
	y = e
	goto k
l:
	A = 12
	goto m
n:
	E = Fn1085(m, Q, g, l, h+12)
	a = m.M
	if E != 0 {
		*(*int32)(unsafe.Add(a, _consts[102])) = E
		i = -1
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = S
	goto c
}
func Fn1686(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var af, d, k, i, A, ag, B, C, ah, l, ai, b, D, n, E, o int32
	var aj, p, F, ak, G, q, r, s, t, H, u, al, v, I, am, J int32
	var w, K, an, f, L, ao, N, ap, O, aq, e, P, j, ar, Q, c int32
	var as, g, R, at, S, T, U, au, h, V, W, av, aw, x, ax, X int32
	var Y, y, z int32
	var Z, aa, ab, ac, ad, ae int64
	af = m.G0
	d = af - 32
	m.G0 = d
	k = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	i = 33561722
	A = 4
k:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ag == k&255 {
		goto l
	}
	B = A + -1
	if B == 0 {
		C = 0
		goto f
	}
	i = i + 1
	A = B
	goto k
d:
	m.G0 = d + 32
	return z
m:
	l = Fn931(m, 1160, 4)
	a = m.M
	if l == 0 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = base.I64_extend_i32_u(int32(1144))<<5 | 4
	b = l + 16
o:
	if b != 0 {
		goto p
	}
	z = 0
	goto d
q:
	if C != 0 {
		goto m
	}
	ah = 0
	*(*int32)(unsafe.Add(a, _consts[102])) = 28
	z = ah
	goto d
f:
	goto q
l:
	C = i
	goto f
p:
	D = 0
	base.MemoryFill(m, b, D, int32(112))
	n = -1
r:
	E = 1
	o = n + E
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1+n+E))))
	if aj != 0 {
		n = o
		goto r
	}
	if o != 0 {
		goto s
	}
	q = 0
g:
	if q != 0 {
		s = D
		goto t
	}
	if k == 114 {
		goto u
	}
	r = 4
v:
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	s = r
t:
	t = -1
w:
	H = 1
	u = t + H
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1+t+H))))
	if al != 0 {
		t = u
		goto w
	}
	if u != 0 {
		goto x
	}
	w = 0
h:
	if w == 0 {
		O = k
		goto y
	}
	K = 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = K
	an = m.G0
	f = an - 32
	m.G0 = f
	switch K {
	case 0:
		goto a
	case 1:
		goto a
	case 2:
		goto z
	case 3:
		goto A
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[102])) = 28
a:
	m.G0 = f + 32
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	O = ap
y:
	if O&255 != 97 {
		U = s
		goto B
	}
	aq = m.G0
	e = aq - 32
	m.G0 = e
	switch int32(2) {
	case 0:
		c = 3
		goto c
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[102])) = 28
i:
	c = -1
c:
	m.G0 = e + 32
	if c&1 != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c | 1
	as = m.G0
	g = as - 32
	m.G0 = g
	switch int32(3) {
	case 0:
		goto b
	case 1:
		goto b
	case 2:
		goto G
	case 3:
		goto H
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[102])) = 28
b:
	m.G0 = g + 32
F:
	T = s | 128
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	U = T
B:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 1024
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 120
	if U&8 != 0 {
		goto j
	}
	au = m.G0
	h = au - 32
	m.G0 = h
	V = Fn1079(m, l0, h+8)
	a = m.M
	if V != 0 {
		x = V
		goto e
	}
	W = 59
	av = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if av != 2 {
		x = W
		goto e
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if aw&36 != 0 {
		x = W
		goto e
	}
	X = 1
I:
	m.G0 = h + 32
	if X == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 10
j:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 6
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 7
	Y = Fn1683(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	if y == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y)+48)) = b
J:
	*(*int32)(unsafe.Add(a, uint32(Y))) = b
	Fn1684(m)
	a = m.M
	z = b
	goto d
n:
	ai = 0
	*(*int32)(unsafe.Add(a, _consts[102])) = 48
	b = ai
	goto o
K:
	q = F
	goto g
s:
	p = 0
L:
	F = l1 + p
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if ak == 43 {
		goto K
	}
	G = p + 1
	if o != G {
		p = G
		goto L
	}
	q = 0
	goto g
u:
	r = 8
	goto v
M:
	w = I
	goto h
x:
	v = 0
N:
	I = l1 + v
	am = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if am == 101 {
		goto M
	}
	J = v + 1
	if u != J {
		v = J
		goto N
	}
	w = 0
	goto h
A:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d + 20
	ao = *(*int32)(unsafe.Add(a, uint32(d+16)))
	N = Fn1080(m, l0, ao&4095)
	a = m.M
	if N != 0 {
		goto O
	}
	goto a
z:
	L = Fn1079(m, l0, f+8)
	a = m.M
	if L != 0 {
		*(*int32)(unsafe.Add(a, _consts[102])) = L
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(f)+16))
	aa = Z & 64
	if Z&16386 == 0 {
		goto P
	}
	if aa == 0 {
		goto a
	}
	goto a
P:
	if aa == 0 {
		goto a
	}
	goto a
O:
	*(*int32)(unsafe.Add(a, _consts[102])) = N
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 4
	ar = *(*int32)(unsafe.Add(a, 0))
	Q = Fn1080(m, l0, ar&4095)
	a = m.M
	if Q != 0 {
		goto Q
	}
	c = 0
	goto c
D:
	P = Fn1079(m, l0, e+8)
	a = m.M
	if P == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, _consts[102])) = P
	goto i
C:
	c = 0
	goto c
R:
	ab = *(*int64)(unsafe.Add(a, uint32(e)+16))
	ac = ab & 64
	j = int32(*(*uint16)(unsafe.Add(a, uint32(e)+10)))
	if ab&16386 == 0 {
		goto S
	}
	if ac == 0 {
		goto T
	}
	c = j | 335544320
	goto c
S:
	if ac == 0 {
		goto U
	}
	c = j | 268435456
	goto c
T:
	c = j | 67108864
	goto c
U:
	c = j | 134217728
	goto c
Q:
	*(*int32)(unsafe.Add(a, _consts[102])) = Q
	goto i
H:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = d + 4
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	S = Fn1080(m, l0, at&4095)
	a = m.M
	if S != 0 {
		goto V
	}
	goto b
G:
	R = Fn1079(m, l0, g+8)
	a = m.M
	if R != 0 {
		*(*int32)(unsafe.Add(a, _consts[102])) = R
		goto b
	}
	ad = *(*int64)(unsafe.Add(a, uint32(g)+16))
	ae = ad & 64
	if ad&16386 == 0 {
		goto W
	}
	if ae == 0 {
		goto b
	}
	goto b
W:
	if ae == 0 {
		goto b
	}
	goto b
V:
	*(*int32)(unsafe.Add(a, _consts[102])) = S
	goto b
e:
	ax = 0
	*(*int32)(unsafe.Add(a, _consts[102])) = x
	X = ax
	goto I
}
func Fn1688(m *base.Module) {
	a := m.M
	var f, b, u, v, g, w, x, h, i, y, j, z, c, A, B, k int32
	var C, D, l, n, E, F, d, G, H, o, I, J, p, q, K, L int32
	var e, N, O, r, P, Q, s, t, R int32
	var S, T, U, V int64
	_, _, _, _, _, _, _, _ = x, D, J, Q, S, T, U, V
	f = *(*int32)(unsafe.Add(a, _consts[103]))
	if f == 0 {
	} else {
		b = f
		for {
			u = *(*int32)(unsafe.Add(a, uint32(b)+20))
			v = *(*int32)(unsafe.Add(a, uint32(b)+24))
			if u == v {
			} else {
				g = 0
				w = *(*int32)(unsafe.Add(a, uint32(b)+32))
				x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, b, g, g)
				a = m.M
			}
			h = *(*int32)(unsafe.Add(a, uint32(b)+4))
			i = *(*int32)(unsafe.Add(a, uint32(b)+8))
			if h == i {
			} else {
				y = *(*int32)(unsafe.Add(a, uint32(b)+36))
				S = m.T0[y].(func(*base.Module, int32, int64, int32) int64)(m, b, base.I64_extend_i32_s(h-i), 1)
				a = m.M
			}
			j = *(*int32)(unsafe.Add(a, uint32(b)+52))
			if j != 0 {
				b = j
				continue
			}
			break
			break
		}
	}
	z = 0
	c = *(*int32)(unsafe.Add(a, _consts[104]))
	if c == z {
	} else {
		A = *(*int32)(unsafe.Add(a, uint32(c)+20))
		B = *(*int32)(unsafe.Add(a, uint32(c)+24))
		if A == B {
		} else {
			k = 0
			C = *(*int32)(unsafe.Add(a, uint32(c)+32))
			D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, c, k, k)
			a = m.M
		}
		l = *(*int32)(unsafe.Add(a, uint32(c)+4))
		n = *(*int32)(unsafe.Add(a, uint32(c)+8))
		if l == n {
		} else {
			E = *(*int32)(unsafe.Add(a, uint32(c)+36))
			T = m.T0[E].(func(*base.Module, int32, int64, int32) int64)(m, c, base.I64_extend_i32_s(l-n), 1)
			a = m.M
		}
	}
	F = 0
	d = *(*int32)(unsafe.Add(a, _consts[104]))
	if d == F {
	} else {
		G = *(*int32)(unsafe.Add(a, uint32(d)+20))
		H = *(*int32)(unsafe.Add(a, uint32(d)+24))
		if G == H {
		} else {
			o = 0
			I = *(*int32)(unsafe.Add(a, uint32(d)+32))
			J = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, d, o, o)
			a = m.M
		}
		p = *(*int32)(unsafe.Add(a, uint32(d)+4))
		q = *(*int32)(unsafe.Add(a, uint32(d)+8))
		if p == q {
		} else {
			K = *(*int32)(unsafe.Add(a, uint32(d)+36))
			U = m.T0[K].(func(*base.Module, int32, int64, int32) int64)(m, d, base.I64_extend_i32_s(p-q), 1)
			a = m.M
		}
	}
	L = 0
	e = *(*int32)(unsafe.Add(a, _consts[105]))
	if e == L {
	} else {
		N = *(*int32)(unsafe.Add(a, uint32(e)+20))
		O = *(*int32)(unsafe.Add(a, uint32(e)+24))
		if N == O {
		} else {
			r = 0
			P = *(*int32)(unsafe.Add(a, uint32(e)+32))
			Q = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, e, r, r)
			a = m.M
		}
		s = *(*int32)(unsafe.Add(a, uint32(e)+4))
		t = *(*int32)(unsafe.Add(a, uint32(e)+8))
		if s == t {
		} else {
			R = *(*int32)(unsafe.Add(a, uint32(e)+36))
			V = m.T0[R].(func(*base.Module, int32, int64, int32) int64)(m, e, base.I64_extend_i32_s(s-t), 1)
			a = m.M
		}
	}
	return
}
func Fn1691(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, c, g, d, v, l, n, h, w, E, x, e, o, b, F, i int32
	var j, p, G, H, y, k, z, A, I, B, q, r, s, C, f, D int32
	var J, t int32
	if 1 < l1 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)+60))
	*(*int32)(unsafe.Add(a, uint32(l2)+60)) = u + -1 | u
	if l1 == 1 {
		D = l0
		goto d
	}
	return 0
b:
	return t
d:
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(J)
	t = l0
	goto b
h:
	c = l1 + -1
	g = l0
i:
	d = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d == v {
		y = c
		k = g
		goto e
	}
	l = v - d
	n = 0
	if l == n {
		e = n
		goto c
	}
	h = d
	w = l
j:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if E == 10 {
		goto k
	}
	x = w + -1
	if x == 0 {
		e = n
		goto c
	}
	h = h + 1
	w = x
	goto j
a:
	if l0 != 0 {
		D = f
		goto d
	}
	return 0
l:
	f = s
	goto a
f:
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(r)
	s = q + 1
	if r&255 == 10 {
		f = s
		goto a
	}
	C = B + -1
	if C != 0 {
		c = C
		g = s
		goto i
	}
	goto l
e:
	z = Fn1690(m, l2)
	a = m.M
	if -1 < z {
		B = y
		q = k
		r = z
		goto f
	}
	A = 0
	if k == l0 {
		t = A
		goto b
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if I&16 == 0 {
		t = A
		goto b
	}
	f = k
	goto a
g:
	F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	i = F + b
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = i
	j = g + b
	if e != 0 {
		f = j
		goto a
	}
	p = c - b
	if p == 0 {
		f = j
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == G {
		y = p
		k = j
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = i + 1
	H = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	B = p
	q = j
	r = H
	goto f
m:
	if e != 0 {
		goto n
	}
	o = l
o:
	if uint32(o) < uint32(c) {
		goto p
	}
	b = c
q:
	if b == 0 {
		goto g
	}
	base.MemoryCopy(m, g, d, b)
	goto g
c:
	goto m
k:
	e = h
	goto c
n:
	o = e - d + 1
	goto o
p:
	b = o
	goto q
}
func Fn1698(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, e, f, g, l, n, o, A, p, q, r, h, i, s, t, u int32
	var c, v, w, j, d, x, y, B, k, z int32
	if l3 != 0 {
		goto d
	}
	b = 33776256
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
	*(*int32)(unsafe.Add(a, _consts[102])) = 25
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
	l = *(*int32)(unsafe.Add(a, _consts[106]))
	if l != 0 {
		o = l
		goto n
	}
	n = 33776228
	*(*int32)(unsafe.Add(a, _consts[106])) = n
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
	q = *(*int32)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[107])))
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
func Fn1704(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, u, v, w, d, x, y, z, A, e, h, b, f, B, C, i int32
	var D, E, F, j, k, G, c, l, n, H, I, o, J, K, L, p int32
	var q, N, r int32
	var O, s, P, t int64
	_, _, _, _ = E, K, O, P
	if l0 != 0 {
		goto c
	}
	g = 0
	u = *(*int32)(unsafe.Add(a, _consts[104]))
	if u == g {
		d = g
		goto d
	}
	v = *(*int32)(unsafe.Add(a, _consts[104]))
	w = Fn1704(m, v)
	a = m.M
	d = w
d:
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[105]))
	if y == x {
		e = d
		goto e
	}
	z = *(*int32)(unsafe.Add(a, _consts[105]))
	A = Fn1704(m, z)
	a = m.M
	e = A | d
e:
	h = *(*int32)(unsafe.Add(a, _consts[103]))
	if h == 0 {
		n = e
		goto f
	}
	b = h
	f = e
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+20))
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if B == C {
		c = f
		goto a
	}
	i = 0
	D = *(*int32)(unsafe.Add(a, uint32(b)+32))
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, b, i, i)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if F != 0 {
		goto h
	}
	c = -1
a:
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if l != 0 {
		b = l
		f = c
		goto g
	}
	n = c
f:
	return n
c:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if H == I {
		goto b
	}
	o = 0
	J = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	K = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, l0, o, o)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if L != 0 {
		goto b
	}
	return -1
h:
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j == k {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+36))
	O = m.T0[G].(func(*base.Module, int32, int64, int32) int64)(m, b, base.I64_extend_i32_s(j-k), 1)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = s
	c = f
	goto a
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if p == q {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	P = m.T0[N].(func(*base.Module, int32, int64, int32) int64)(m, l0, base.I64_extend_i32_s(p-q), 1)
	a = m.M
j:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = r
	t = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = t
	return r
}
func Fn1715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, b, q, r, g, s, e, h, i, t, u int32
	var c float64
	var j, k, l, n, o, f, d, v, w, x, y int64
	p = m.G0
	b = p - 80
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if q != 33 {
		goto e
	}
	c = *(*float64)(unsafe.Add(a, uint32(l3)))
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	k = j + -1
	if 3 < uint64(k) {
		goto a
	}
	switch base.I32_wrap_i64(k) {
	default:
	case 1, 2:
		goto a
	case 3:
		goto f
	}
	l = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(l) {
		goto g
	}
	n = l
h:
	f = n
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	Fn1752(m, l0, b+40, b+24, b+8, 1, b+72)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	m.G0 = b + 80
	return
e:
	Fn2538(m, 42, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	f = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto b
f:
	if base.F64_ge(c, float64(0)) == 0 {
		goto i
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto a
	}
i:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto d
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto d
	}
	i = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
j:
	f = base.I64_extend_i32_u(i) | -2212217395085312
	goto b
g:
	n = 9221120237041090560
	goto h
d:
	r = 0
	g = Fn2518(m, r, 4)
	a = m.M
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	e = g + s
	o = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(e))) = base.F64_lt(c, float64(0))
	if uint64(o) < 4294967296 {
		goto k
	}
	h = 2
l:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	i = g
	goto j
k:
	h = 1
	goto l
c:
	return
}
func Fn1716(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, j, e, f, k, l, n, d, o, p int32
	var q, r, s, t, u, v, c, w, x, y, z int64
	var A float64
	_ = p
	g = m.G0
	b = g - 176
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h == 6 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	Fn1715(m, l0, b+112, b+96, b+80)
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
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33561424
	*(*int32)(unsafe.Add(a, uint32(d))) = 33561786
	o = *(*int32)(unsafe.Add(a, _consts[59]))
	p = Fn2512(m, o, 33561804, d)
	a = m.M
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	A = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = base.I32_trunc_sat_f64_u(A)
	f = *(*int32)(unsafe.Add(a, uint32(j+e)))
	if 1846 <= uint32(f) {
		goto d
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	k = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[108])))
	m.T0[k].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, l0, base.I64_extend_i32_u(e)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto c
	}
b:
	return
}
func Fn1723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn1722(m, l0, b+128, b+112, b+96, b+80)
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
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33561424
	*(*int32)(unsafe.Add(a, uint32(d))) = 33561786
	o = *(*int32)(unsafe.Add(a, _consts[59]))
	p = Fn2512(m, o, 33561804, d)
	a = m.M
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	E = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = base.I32_trunc_sat_f64_u(E)
	f = *(*int32)(unsafe.Add(a, uint32(j+e)))
	if 1846 <= uint32(f) {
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
	k = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[108])))
	m.T0[k].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, l0, base.I64_extend_i32_u(e)|8589934592, b+64, b+48, b+32, b+16, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto c
	}
b:
	return
}
func Fn1727(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, j, e, f, k, l, n, d, o, p int32
	var q, r, s, t, c, u, v int64
	var w float64
	_ = p
	g = m.G0
	b = g - 176
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h == 6 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	Fn1726(m, l0, b+96, b+80)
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
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33561424
	*(*int32)(unsafe.Add(a, uint32(d))) = 33561786
	o = *(*int32)(unsafe.Add(a, _consts[59]))
	p = Fn2512(m, o, 33561804, d)
	a = m.M
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	w = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = base.I32_trunc_sat_f64_u(w)
	f = *(*int32)(unsafe.Add(a, uint32(j+e)))
	if 1846 <= uint32(f) {
		goto d
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	k = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[108])))
	m.T0[k].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, l0, base.I64_extend_i32_u(e), b+64, b+48, b+32, b+16, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto c
	}
b:
	return
}
func Fn2090(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o, p, q, r, s, t, u int64
	f = m.G0
	b = f - 176
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn360(m, l0, b+112, h, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 176
	return
}
func Fn2154(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o, p, q, r, s, t, u int64
	f = m.G0
	b = f - 208
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn833(m, l0, b+128, h, b+112, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 208
	return
}
func Fn2223(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o, p, q, r, s, t, u int64
	f = m.G0
	b = f - 176
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn404(m, l0, b+112, h, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 176
	return
}
func Fn2310(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o, p, q, r, s, t, u int64
	f = m.G0
	b = f - 176
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn491(m, l0, b+112, h, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 176
	return
}
func Fn2320(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o, p, q, r, s, t, u int64
	f = m.G0
	b = f - 240
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn495(m, l0, b+144, h, b+128, b+112, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 240
	return
}
func Fn2328(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o, p, q, r, s, t, u int64
	f = m.G0
	b = f - 176
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn72(m, l0, b+112, h, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 176
	return
}
func Fn2353(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o, p, q, r, s, t, u int64
	f = m.G0
	b = f - 208
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn902(m, l0, b+128, h, b+112, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 208
	return
}
func Fn2476(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, b, h, i, j, e, f, k, l, n, c, o, p int32
	var q, r, s, t, u, v, w, x, y, z, d, A, B, C, D, E int64
	var F, G, H int64
	var I float64
	_ = p
	g = m.G0
	b = g - 176
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h == 6 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	Fn2474(m, l0, b+144, b+128, b+112, b+96, b+80)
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
	c = n - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 33561424
	*(*int32)(unsafe.Add(a, uint32(c))) = 33561786
	o = *(*int32)(unsafe.Add(a, _consts[59]))
	p = Fn2512(m, o, 33561804, c)
	a = m.M
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	I = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = base.I32_trunc_sat_f64_u(I)
	f = *(*int32)(unsafe.Add(a, uint32(j+e)))
	if 1846 <= uint32(f) {
		goto d
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	k = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[108])))
	m.T0[k].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, l0, base.I64_extend_i32_u(e)|12884901888, b+64, b+48, b+32, b+16, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto c
	}
b:
	return
}
func Fn2495(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, e, f, g, k, l, n, h, i, o, p, q, c, d, r, s int32
	var t, u, j int32
	a = l1
	if l0 == 0 {
		j = 1
		goto a
	}
	if 127 < uint32(a) {
		goto b
	}
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(a)
	return 1
a:
	return j
b:
	e = *(*int32)(unsafe.Add(b, _consts[106]))
	if e != 0 {
		g = e
		goto c
	}
	f = 33776228
	*(*int32)(unsafe.Add(b, _consts[106])) = f
	g = f
c:
	k = *(*int32)(unsafe.Add(b, uint32(g)))
	if k != 0 {
		goto d
	}
	if a&-128 == 57216 {
		goto e
	}
	*(*int32)(unsafe.Add(b, _consts[102])) = 25
f:
	j = -1
	goto a
d:
	if 2047 < uint32(a) {
		goto g
	}
	l = a&63 | 128
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(l)
	n = int32(uint32(a)>>6) | 192
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(n)
	return 2
e:
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(a)
	return 1
g:
	if uint32(a) < 55296 {
		goto h
	}
	if a&-8192 != 57344 {
		goto i
	}
h:
	h = 63
	i = 128
	o = a&h | i
	*(*uint8)(unsafe.Add(b, uint32(l0)+2)) = uint8(o)
	p = int32(uint32(a)>>12) | 224
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(p)
	q = int32(uint32(a)>>6)&h | i
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(q)
	return 3
i:
	if !(1048575 < uint32(a+-65536)) {
		c = 63
		d = 128
		r = a&c | d
		*(*uint8)(unsafe.Add(b, uint32(l0)+3)) = uint8(r)
		s = int32(uint32(a)>>18) | 240
		*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(s)
		t = int32(uint32(a)>>6)&c | d
		*(*uint8)(unsafe.Add(b, uint32(l0)+2)) = uint8(t)
		u = int32(uint32(a)>>12)&c | d
		*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(u)
		return 4
	}
	*(*int32)(unsafe.Add(b, _consts[102])) = 25
	goto f
}
func Fn2497(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, w, b, x, j, y, z, k, A, e, l, n, o, f, B, p int32
	var q, C, g, h, d, D, E, F, r, s, t, u, v int32
	var c int64
	_ = E
	i = 0
	w = m.G0
	b = w - 288
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = l2
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = l2
	x = Fn2498(m, i, l1, b+280, b+80, b+240)
	a = m.M
	if i <= x {
		goto a
	}
	v = -1
b:
	m.G0 = b + 288
	return v
a:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = j & -33
	y = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if y != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 80
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	e = z
d:
	l = -1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = n + l | n
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o&8 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = o | 32
	p = -1
f:
	if p != 0 {
		g = l
		h = e
		goto g
	}
	q = e
h:
	C = Fn2498(m, l0, l1, b+280, b+80, b+240)
	a = m.M
	g = C
	h = q
g:
	if h == 0 {
		s = g
		goto i
	}
	d = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, l0, d, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	if F != 0 {
		goto j
	}
	r = -1
k:
	s = r
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = t | j&32
	if t&32 != 0 {
		goto l
	}
	u = s
m:
	v = u
	goto b
c:
	k = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if A != 0 {
		q = k
		goto h
	}
	e = k
	goto d
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	B = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f + B
	p = 0
	goto f
j:
	r = g
	goto k
l:
	u = -1
	goto m
}
func Fn2530(m *base.Module) int32 {
	a := m.M
	var ai, b, J, K, i, L, j, o, aj, ak, p, N, q, r, al, O int32
	var am, P, d, e, an, Q, c, k, R, l, s, ao, ap, t, S, u int32
	var v, aq, T, ar, U, f, n, as, V, at, W, X, w, au, x, av int32
	var Y, aw, ax, ay, Z, az, y, aa, aA, z, g, ab, aB, aC, A, ac int32
	var B, aD, C, ad, aE, ae, D, E, af, F, aF, G, ag, aG, ah, H int32
	var I, aH, aI, aJ, h int32
	_, _, _ = av, aA, aI
	ai = m.G0
	b = ai - 1040
	m.G0 = b
	J = *(*int32)(unsafe.Add(a, _consts[109]))
	if -1 < J {
		h = J
		goto a
	}
	K = 1
	i = 33561742
	Fn2486(m)
	a = m.M
	L = Fn907(m, i, 61)
	a = m.M
	if L != i {
		goto h
	}
	e = 0
i:
	an = 0
	*(*int32)(unsafe.Add(a, _consts[109])) = 1
	if e == an {
		h = K
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if Q == 0 {
		h = K
		goto a
	}
	if Q != 58 {
		c = e
		goto j
	}
	c = e + 1
j:
	k = 33561745
	Fn2486(m)
	a = m.M
	R = Fn907(m, k, 61)
	a = m.M
	if R != k {
		goto k
	}
	n = 0
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if as == 47 {
		goto m
	}
	V = 33561509
n:
	if n != 0 {
		goto o
	}
	X = 33561517
p:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	w = 16
	au = m.G0
	x = au - w
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = b
	av = Fn2501(m, b+w, 1024, V, b)
	a = m.M
	m.G0 = x + w
	Y = 33561719
	aw = int32(*(*int8)(unsafe.Add(a, _consts[110])))
	ax = Fn913(m, 33561722, aw, 4)
	a = m.M
	if ax != 0 {
		goto q
	}
	ay = 0
	*(*int32)(unsafe.Add(a, _consts[102])) = 28
	g = ay
r:
	if g == 0 {
		goto d
	}
	ab = 4
	aB = Fn2504(m, b+12, 1, ab, g)
	a = m.M
	if aB != ab {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aC != 1718180436 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[109])) = 1
s:
	aI = Fn1706(m, g)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, _consts[109]))
	h = aJ
a:
	m.G0 = b + 1040
	return h
h:
	j = 0
	o = L - i
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[111]))))
	if aj != 0 {
		d = j
		goto b
	}
	ak = 0
	p = *(*int32)(unsafe.Add(a, _consts[112]))
	if p == ak {
		d = j
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	if N == 0 {
		d = j
		goto b
	}
	q = N
	r = p + 4
t:
	al = Fn912(m, i, q, o)
	a = m.M
	if al != 0 {
		goto u
	}
	O = q + o
	am = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if am == 61 {
		goto v
	}
u:
	P = *(*int32)(unsafe.Add(a, uint32(r)))
	if P != 0 {
		q = P
		r = r + 4
		goto t
	}
	d = j
b:
	e = d
	goto i
v:
	d = O + 1
	goto b
k:
	l = 0
	s = R - k
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[113]))))
	if ao != 0 {
		f = l
		goto c
	}
	ap = 0
	t = *(*int32)(unsafe.Add(a, _consts[112]))
	if t == ap {
		f = l
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(t)))
	if S == 0 {
		f = l
		goto c
	}
	u = S
	v = t + 4
w:
	aq = Fn912(m, k, u, s)
	a = m.M
	if aq != 0 {
		goto x
	}
	T = u + s
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if ar == 61 {
		goto y
	}
x:
	U = *(*int32)(unsafe.Add(a, uint32(v)))
	if U != 0 {
		u = U
		v = v + 4
		goto w
	}
	f = l
c:
	n = f
	goto l
y:
	f = T + 1
	goto c
m:
	V = 33561493
	goto n
o:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if at != 0 {
		goto z
	}
	W = 33561517
A:
	X = W
	goto p
z:
	W = n
	goto A
d:
	A = -1
B:
	ac = 1
	B = A + ac
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c+A+ac))))
	if aD != 0 {
		A = B
		goto B
	}
	if B != 0 {
		goto C
	}
	D = 0
e:
	if D != 0 {
		I = 0
		goto D
	}
	E = -1
E:
	af = 1
	F = E + af
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c+E+af))))
	if aF != 0 {
		E = F
		goto E
	}
	if F != 0 {
		goto F
	}
	H = 0
f:
	I = base.B2i32(H == 0)
D:
	aH = 0
	*(*int32)(unsafe.Add(a, _consts[109])) = I
	if g == aH {
		h = I
		goto a
	}
	goto s
q:
	Z = 0
	az = Fn1664(m, Y)
	a = m.M
	y = Fn1672(m, b+16, az)
	a = m.M
	if y < Z {
		z = Z
		goto g
	}
	aa = Fn1686(m, y, Y)
	a = m.M
	if aa != 0 {
		z = aa
		goto g
	}
	aA = Fn935(m, y)
	a = m.M
	z = 0
g:
	g = z
	goto r
G:
	D = ad
	goto e
C:
	C = 0
H:
	ad = c + C
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if aE == 44 {
		goto G
	}
	ae = C + 1
	if B != ae {
		C = ae
		goto H
	}
	D = 0
	goto e
I:
	H = ag
	goto f
F:
	G = 0
J:
	ag = c + G
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if aG == 47 {
		goto I
	}
	ah = G + 1
	if F != ah {
		G = ah
		goto J
	}
	H = 0
	goto f
}
func Fn2542(m *base.Module) {
	a := m.M
	var n, b, f, o, p, d, g, h, q, i, c, j, r, s, t, u int32
	var k, e, v, l, w, x int32
	_, _, _, _, _ = o, q, s, v, x
	n = m.G0
	b = n - 16
	m.G0 = b
	f = base.MemoryGrow(m, int32(2048))
	a = m.M
	if f == -1 {
		j = 1
		r = *(*int32)(unsafe.Add(a, _consts[59]))
		s = Fn2491(m, 33561890, 33, j, r)
		a = m.M
		Fn2510(m)
		a = m.M
		Fn1688(m)
		a = m.M
		Fn1665(m, j)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		o = 0
		*(*int64)(unsafe.Add(a, _consts[114])) = 134217728
		*(*int32)(unsafe.Add(a, _consts[0])) = f << 16
		p = *(*int32)(unsafe.Add(a, _consts[115]))
		d = (p + 8191) & -8192
		*(*int32)(unsafe.Add(a, _consts[2])) = d
		*(*int32)(unsafe.Add(a, _consts[57])) = d
		g = d + 65536
		if 134217729 <= uint32(g) {
			*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(g&-1048576) + 1048576
			t = *(*int32)(unsafe.Add(a, _consts[59]))
			u = m.G0
			k = 16
			e = u - k
			m.G0 = e
			*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
			v = Fn2497(m, t, 33561924, b)
			a = m.M
			m.G0 = e + k
			Fn2510(m)
			a = m.M
			Fn1688(m)
			a = m.M
			Fn1665(m, 1)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			h = base.MemoryGrow(m, int32(300))
			a = m.M
			if h == -1 {
				l = 1
				w = *(*int32)(unsafe.Add(a, _consts[59]))
				x = Fn2491(m, 33561850, 39, l, w)
				a = m.M
				Fn2510(m)
				a = m.M
				Fn1688(m)
				a = m.M
				Fn1665(m, l)
				a = m.M
				base.Wasm_trap_unreachable()
				for {
				}
			} else {
				q = 0
				i = 16
				c = h << (uint(i) % 32)
				*(*int32)(unsafe.Add(a, _consts[19])) = c
				*(*int32)(unsafe.Add(a, _consts[4])) = c + 8388608
				*(*int32)(unsafe.Add(a, _consts[3])) = c + 12582912
				*(*int32)(unsafe.Add(a, _consts[77])) = c + 12845056
				*(*int32)(unsafe.Add(a, _consts[82])) = c + 13369344
				m.G0 = b + i
				return
			}
		}
	}
}
func Fn2554(m *base.Module) {
	a := m.M
	var H, I, n, o, p, J, h, f, K, i, d, L, N, O, P, b int32
	var g, Q, e, R, S, T, j, q, U, V, r, W, s, X, c, k int32
	var Y, t, u, Z, v, w, aa, ab, x, l, ac, ad, y, z, ae, A int32
	var af, B, ag, ah, ai, C, aj, D, E, ak, al, am, an, F, G int32
	var ao, ap, aq, ar, as int64
	var at float64
	_, _, _, _ = H, ae, aj, al
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[2]))
	n = 9
	o = int32(uint32(I) >> (uint(n) % 32))
	p = o & 8388600
	J = *(*int32)(unsafe.Add(a, _consts[57]))
	h = int32(uint32(J) >> (uint(n) % 32))
	if uint32(h) <= uint32(p) {
		goto c
	}
	f = p
g:
	K = *(*int32)(unsafe.Add(a, _consts[3]))
	ao = *(*int64)(unsafe.Add(a, uint32(K+f)))
	if ao == 0 {
		goto d
	}
	i = 0
h:
	d = i | f
	if uint32(d) < uint32(o) {
		goto b
	}
	if uint32(h) <= uint32(d) {
		goto b
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[3]))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N+d))))
	if O == L {
		goto b
	}
	P = 0
	*(*int32)(unsafe.Add(a, _consts[116])) = P
	b = d << 9
	g = b + 512
	Q = *(*int32)(unsafe.Add(a, _consts[77]))
	e = int32(uint32(b) >> 13)
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q+e))))
	switch R + -1 {
	case 0:
		goto i
	case 1:
		x = e
		goto e
	case 2:
		goto j
	default:
	}
a:
	z = *(*int32)(unsafe.Add(a, _consts[117]))
	if z < 1 {
		goto k
	}
	ae = 0
	A = z + -1
	*(*int32)(unsafe.Add(a, _consts[117])) = A
	af = *(*int32)(unsafe.Add(a, _consts[118]))
	B = af + A<<3
	ag = *(*int32)(unsafe.Add(a, uint32(B)))
	ah = *(*int32)(unsafe.Add(a, uint32(B)+4))
	Fn2552(m, ag, ah)
	a = m.M
	goto a
c:
	return
d:
	G = f + 8
	if uint32(G) < uint32(h) {
		f = G
		goto g
	}
	goto c
b:
	F = i + 1
	if F != 8 {
		i = F
		goto h
	}
	goto d
e:
	l = x << 13
	ac = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(l) < uint32(ac) {
		goto l
	}
	ad = *(*int32)(unsafe.Add(a, _consts[4]))
	y = ad + int32(uint32(l)>>5)
	ar = *(*int64)(unsafe.Add(a, uint32(y)))
	as = *(*int64)(unsafe.Add(a, uint32(y)+16))
	if ar&(as^-1)&1 == 0 {
		goto a
	}
l:
	Fn2606(m, l, b, g)
	a = m.M
	goto a
j:
	aa = *(*int32)(unsafe.Add(a, _consts[82]))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+e*12)+8))
	x = ab
	goto e
i:
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[82]))
	j = T + e*12
	q = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if U&8 == S {
		r = e
		goto m
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)+8))
	r = V
m:
	W = base.I32_rem_u_s(b-r<<13, q)
	s = b - W
	if uint32(g) <= uint32(s) {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, _consts[2]))
	c = s
	k = X
n:
	if uint32(c) < uint32(k) {
		goto o
	}
	Y = *(*int32)(unsafe.Add(a, _consts[4]))
	t = int32(uint32(c) >> 5)
	u = Y + t&134217472 + t&224
	ap = *(*int64)(unsafe.Add(a, uint32(u)))
	aq = *(*int64)(unsafe.Add(a, uint32(u)+16))
	if ap&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aq^-1) == 0 {
		v = k
		goto p
	}
o:
	Fn2606(m, c, b, g)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, _consts[2]))
	v = Z
p:
	w = c + q
	if uint32(w) < uint32(g) {
		c = w
		k = v
		goto n
	}
	goto a
f:
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[3]))
	an = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*uint8)(unsafe.Add(a, uint32(am+d))) = uint8(an)
	goto b
k:
	ai = 0
	C = *(*int32)(unsafe.Add(a, _consts[119]))
	if C == ai {
		goto f
	}
	aj = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = C + -1
	D = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, _consts[120])) = (D + 1) & 15
	E = D << 4
	at = *(*float64)(unsafe.Add(a, uint32(E)+uint32(_consts[121])))
	ak = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[122])))
	Fn2553(m, at, ak)
	a = m.M
	goto a
	goto f
}
func Fn2559(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ad, z, i, ae, e, c, j, b, A, af, ag, k, B, C, D, r int32
	var ah, ai, f, E, F, s, G, H, l, g, aj, I, d, J, K, L int32
	var ak, al, n, N, O, P, t, am, an, h, Q, R, u, S, T, o int32
	var p, v, U, V, W, X, ao, ap, Y, q, aq, w, ar, x, as, y int32
	var Z, aa int32
	var at, au, av, ab, aw, ax, ay, ac int64
	_ = ap
	ad = 0
	z = 1
	i = l1 << 13
	ae = *(*int32)(unsafe.Add(a, _consts[82]))
	e = ae + l1*12
	c = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	j = l0 << (uint(z) % 32)
	b = int32(*(*uint16)(unsafe.Add(a, uint32(j)+uint32(_consts[123]))))
	A = int32(uint32(i) >> 4)
	if 23 < uint32(l0+-32) {
		goto e
	}
	if uint32(b) <= uint32(c) {
		l = c
		goto a
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(j)+uint32(_consts[16]))))
	ag = *(*int32)(unsafe.Add(a, _consts[4]))
	k = c
f:
	B = A + k
	C = 1
	D = int32(uint32(B) >> (uint(C) % 32))
	at = *(*int64)(unsafe.Add(a, uint32(ag+D&2147483392+D&224)))
	if base.I32_wrap_i64(int64(uint64(at)>>(uint(base.I64_extend_i32_u(B))%64)))&C == ad {
		l = k
		goto a
	}
	r = k + int32(uint32(af)>>4)
	if uint32(r) < uint32(b) {
		k = r
		goto f
	}
	l = r
a:
	g = l
c:
	if !(uint32(g) < uint32(b)) {
		*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(b)
		return 0
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(j)+uint32(_consts[16]))))
	I = 4
	d = g + int32(uint32(aj)>>(uint(I)%32))
	J = 1
	K = int32(uint32(i) >> (uint(I) % 32))
	L = l0 << (uint(J) % 32)
	if 23 < uint32(l0+-32) {
		goto g
	}
	if uint32(b) <= uint32(d) {
		o = d
		goto b
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(L)+uint32(_consts[16]))))
	al = *(*int32)(unsafe.Add(a, _consts[4]))
	n = d
h:
	N = K + n
	O = 1
	P = int32(uint32(N) >> (uint(O) % 32))
	aw = *(*int64)(unsafe.Add(a, uint32(al+P&2147483392+P&224)))
	if base.I32_wrap_i64(int64(uint64(aw)>>(uint(base.I64_extend_i32_u(N))%64)))&O == J {
		o = n
		goto b
	}
	t = n + int32(uint32(ak)>>4)
	if uint32(t) < uint32(b) {
		n = t
		goto h
	}
	o = t
b:
	p = o
d:
	v = l0 * 12
	U = 4
	V = g<<(uint(U)%32) + i
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[124]))) = V
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[17]))) = V
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[18]))) = p<<(uint(U)%32) + i
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if W&1 != 0 {
		aa = z
		goto i
	}
	X = 1
	ao = W | X
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(ao)
	ap = 0
	Y = *(*int32)(unsafe.Add(a, _consts[125]))
	q = *(*int32)(unsafe.Add(a, _consts[126]))
	aq = *(*int32)(unsafe.Add(a, _consts[127]))
	if q != aq {
		y = q
		Z = Y
		goto j
	}
	if q != 0 {
		goto k
	}
	w = 64
l:
	*(*int32)(unsafe.Add(a, _consts[127])) = w
	ar = 0
	x = Fn933(m, Y, w<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[125])) = x
	if x == ar {
		goto m
	}
	as = *(*int32)(unsafe.Add(a, _consts[126]))
	y = as
	Z = x
j:
	*(*int32)(unsafe.Add(a, _consts[126])) = y + 1
	*(*int32)(unsafe.Add(a, uint32(Z+y<<2))) = l1
	aa = X
i:
	return aa
e:
	if !(uint32(c) < uint32(b)) {
		g = b
		goto c
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(j)+uint32(_consts[128]))))
	ai = *(*int32)(unsafe.Add(a, _consts[4]))
	f = c & -64
	E = c
n:
	au = *(*int64)(unsafe.Add(a, uint32(ah<<3+33762592+int32(uint32(f)>>3))))
	F = int32(uint32(A+f) >> 1)
	av = *(*int64)(unsafe.Add(a, uint32(ai+F&2147483392+F&224)))
	ab = au & (int64(-1) << (uint(base.I64_extend_i32_u(E)) % 64)) & (av ^ -1)
	if ab != 0 {
		goto o
	}
	s = f + 64
	if uint32(s) < uint32(b) {
		f = s
		E = s
		goto n
	}
	g = b
	goto c
o:
	G = base.I32_wrap_i64(base.I64_ctz(ab)) + f
	if uint32(G) < uint32(b) {
		goto p
	}
	H = b
q:
	l = H
	goto a
p:
	H = G
	goto q
g:
	if !(uint32(d) < uint32(b)) {
		p = b
		goto d
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(L)+uint32(_consts[128]))))
	an = *(*int32)(unsafe.Add(a, _consts[4]))
	h = d & -64
	Q = d
r:
	ax = *(*int64)(unsafe.Add(a, uint32(am<<3+33762592+int32(uint32(h)>>3))))
	R = int32(uint32(K+h) >> 1)
	ay = *(*int64)(unsafe.Add(a, uint32(an+R&2147483392+R&224)))
	ac = ax & (int64(-1) << (uint(base.I64_extend_i32_u(Q)) % 64)) & (ay ^ 0)
	if ac != 0 {
		goto s
	}
	u = h + 64
	if uint32(u) < uint32(b) {
		h = u
		Q = u
		goto r
	}
	p = b
	goto d
s:
	S = base.I32_wrap_i64(base.I64_ctz(ac)) + h
	if uint32(S) < uint32(b) {
		goto t
	}
	T = b
u:
	o = T
	goto b
t:
	T = S
	goto u
m:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	w = q << 1
	goto l
}
func Fn2561(m *base.Module, l0 int64) {
	a := m.M
	var am, u, c, an, e, ao, v, ap, aq, ar, p, w, x, q, f, y int32
	var z, as, A, at, B, au, av, aw, ax, g int32
	var C, D, E, ay, az, aA, F, r, G, H, s, I, J, K, aB, aC int64
	var L, N, aD, aE, O, d, P, t, Q, R, aF, S, T, U, V, W int64
	var X, Y, Z, aa, b, aG, h, ab, aH, i, ac, aI, j, ad, aJ, k int64
	var ae, aK, l, af, aL, n, ag, aM, o, ah, aN, ai, aO, aj, ak, al int64
	_, _, _, _, _ = ap, as, at, au, av
	am = m.G0
	u = 16
	c = am - u
	m.G0 = c
	an = m.G0
	e = an - u
	m.G0 = e
	ao = *(*int32)(unsafe.Add(a, _consts[129]))
	v = Fn1078(m, ao, 1, e+8)
	a = m.M
	if v == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[102])) = v
g:
	m.G0 = e + 16
	ap = 0
	*(*int32)(unsafe.Add(a, _consts[130])) = 1
	az = *(*int64)(unsafe.Add(a, _consts[131]))
	aA = *(*int64)(unsafe.Add(a, uint32(c)))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ar = base.I32_div_s(aq, int32(1000000))
	F = aA*1000 + base.I64_extend_i32_s(ar)
	*(*int64)(unsafe.Add(a, _consts[131])) = F
	r = *(*int64)(unsafe.Add(a, _consts[64]))
	G = r << 3
	H = 1048576
	if uint64(H) < uint64(G) {
		goto h
	}
	s = H
i:
	I = 8388608
	if uint64(s) < uint64(I) {
		goto j
	}
	J = I
k:
	if 8388607 < uint64(r) {
		goto l
	}
	p = base.I32_wrap_i64(J)
m:
	K = F - az
	if 49 < K {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, _consts[62]))
	x = w << 1
	if uint32(p) < uint32(x) {
		f = w
		goto c
	}
	z = x
o:
	*(*int32)(unsafe.Add(a, _consts[62])) = z
a:
	as = 0
	aB = *(*int64)(unsafe.Add(a, _consts[63]))
	A = base.B2i32(8388607 < uint64(r)) & base.B2i32(aB < 51)
	Fn2548(m, A)
	a = m.M
	aC = *(*int64)(unsafe.Add(a, _consts[132]))
	L = 1
	if L < l0 {
		goto p
	}
	N = L
q:
	aD = base.I64_div_s(aC*100, N)
	*(*int64)(unsafe.Add(a, _consts[63])) = aD
	if A != 1 {
		goto d
	}
	at = 0
	B = 1
	aE = *(*int64)(unsafe.Add(a, _consts[133]))
	O = aE + 0
	d = *(*int64)(unsafe.Add(a, _consts[64]))
	P = 134217728
	if uint64(P) < uint64(d) {
		goto r
	}
	t = P
s:
	Q = 268435456
	if uint64(t) < uint64(Q) {
		goto t
	}
	R = Q
u:
	if R < O {
		g = B
		goto b
	}
	au = 0
	aF = *(*int64)(unsafe.Add(a, _consts[134]))
	S = *(*int64)(unsafe.Add(a, _consts[135]))
	T = *(*int64)(unsafe.Add(a, _consts[136]))
	U = *(*int64)(unsafe.Add(a, _consts[137]))
	V = *(*int64)(unsafe.Add(a, _consts[138]))
	W = *(*int64)(unsafe.Add(a, _consts[139]))
	X = *(*int64)(unsafe.Add(a, _consts[140]))
	Y = *(*int64)(unsafe.Add(a, _consts[141]))
	Z = *(*int64)(unsafe.Add(a, _consts[142]))
	if uint64(Z) < uint64(d) {
		goto v
	}
	aa = d
w:
	av = 0
	b = *(*int64)(unsafe.Add(a, _consts[143]))
	aG = *(*int64)(unsafe.Add(a, _consts[144]))
	if b-aG < 8 {
		goto x
	}
	h = d
y:
	if uint64(Y) < uint64(h) {
		goto z
	}
	ab = h
A:
	aH = *(*int64)(unsafe.Add(a, _consts[145]))
	if b-aH < 8 {
		goto B
	}
	i = h
C:
	if uint64(X) < uint64(i) {
		goto D
	}
	ac = i
E:
	aI = *(*int64)(unsafe.Add(a, _consts[146]))
	if b-aI < 8 {
		goto F
	}
	j = i
G:
	if uint64(W) < uint64(j) {
		goto H
	}
	ad = j
I:
	aJ = *(*int64)(unsafe.Add(a, _consts[147]))
	if b-aJ < 8 {
		goto J
	}
	k = j
K:
	if uint64(V) < uint64(k) {
		goto L
	}
	ae = k
M:
	aK = *(*int64)(unsafe.Add(a, _consts[148]))
	if b-aK < 8 {
		goto N
	}
	l = k
O:
	if uint64(U) < uint64(l) {
		goto P
	}
	af = l
Q:
	aL = *(*int64)(unsafe.Add(a, _consts[149]))
	if b-aL < 8 {
		goto R
	}
	n = l
S:
	if uint64(T) < uint64(n) {
		goto T
	}
	ag = n
U:
	aM = *(*int64)(unsafe.Add(a, _consts[150]))
	if b-aM < 8 {
		goto V
	}
	o = n
W:
	if uint64(S) < uint64(o) {
		goto X
	}
	ah = o
Y:
	aN = *(*int64)(unsafe.Add(a, _consts[151]))
	if b-aN < 8 {
		goto Z
	}
	ai = o
aa:
	aO = *(*int64)(unsafe.Add(a, _consts[63]))
	aj = ai << (uint(base.I64_extend_i32_u(base.B2i32(25 < aO))) % 64)
	ak = 268435456
	if uint64(aj) < uint64(ak) {
		goto ab
	}
	al = ak
ac:
	if al < aF {
		g = B
		goto b
	}
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[57]))
	if uint32(ax) < 1073741825 {
		g = aw
		goto b
	}
	g = base.B2i32(67108864 < O)
b:
	if g == 0 {
		goto d
	}
	Fn2548(m, 0)
	a = m.M
d:
	m.G0 = c + 16
	return
f:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	C = *(*int64)(unsafe.Add(a, uint32(e)+8))
	D = 1000000000
	E = base.I64_div_u_s(C, D)
	*(*int64)(unsafe.Add(a, uint32(c))) = E
	ay = C - E*D
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(ay)
	goto g
h:
	s = G
	goto i
j:
	J = s
	goto k
l:
	p = 33554432
	goto m
e:
	z = int32(uint32(y) >> 1)
	goto o
ad:
	if uint32(q) < 1048577 {
		goto a
	}
	y = q
	goto e
c:
	if uint32(f) <= uint32(p) {
		goto a
	}
	if 1048576 < uint32(f) {
		y = f
		goto e
	}
	goto a
n:
	q = *(*int32)(unsafe.Add(a, _consts[62]))
	if 1000 < uint64(K) {
		goto ad
	}
	f = q
	goto c
p:
	N = l0
	goto q
r:
	t = d
	goto s
t:
	R = t
	goto u
v:
	aa = Z
	goto w
x:
	h = aa
	goto y
z:
	ab = Y
	goto A
B:
	i = ab
	goto C
D:
	ac = X
	goto E
F:
	j = ac
	goto G
H:
	ad = W
	goto I
J:
	k = ad
	goto K
L:
	ae = V
	goto M
N:
	l = ae
	goto O
P:
	af = U
	goto Q
R:
	n = af
	goto S
T:
	ag = T
	goto U
V:
	o = ag
	goto W
X:
	ah = S
	goto Y
Z:
	ai = ah
	goto aa
ab:
	al = aj
	goto ac
}
func Fn2565(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, p, e, f, q, r, g, s, h, i, t, u, v, j, k int32
	var w, c, x, y, z, d, A, B, l, C, D, E int32
	var F, n, G, H, I int64
	o = 0
	b = *(*int32)(unsafe.Add(a, _consts[2]))
	if b == o {
		goto a
	}
	if l1&15 != 0 {
		goto b
	}
	if uint32(l1) < uint32(b) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	e = int32(uint32(l1) >> 5)
	f = p + e&134217472 + e&224
	F = *(*int64)(unsafe.Add(a, uint32(f)))
	n = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(l1)>>4))) % 64)
	if F&n == 0 {
		goto b
	}
	G = *(*int64)(unsafe.Add(a, uint32(f)+16))
	if G&n == 0 {
		q = *(*int32)(unsafe.Add(a, _consts[3]))
		r = 1
		*(*uint8)(unsafe.Add(a, uint32(q+int32(uint32(l2)>>9)))) = uint8(r)
		return
	}
a:
	return
b:
	if l0 == 0 {
		goto a
	}
	g = int32(uint32(l0) >> 4)
	if uint32(l0) < uint32(b) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	h = int32(uint32(l0) >> 5)
	i = s + h&134217472 + h&224
	H = *(*int64)(unsafe.Add(a, uint32(i)))
	I = *(*int64)(unsafe.Add(a, uint32(i)+16))
	if H&(int64(1)<<(uint(base.I64_extend_i32_u(g))%64))&(I^-1) == 0 {
		goto e
	}
d:
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(t+int32(uint32(l0)>>9)))) = uint8(u)
e:
	v = *(*int32)(unsafe.Add(a, _consts[19]))
	j = v + g
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if k == 72 {
		goto a
	}
	if k == 246 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[77]))
	c = int32(uint32(l0) >> 13)
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w+c))))
	switch x + -1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		goto a
	}
c:
	E = 72
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(E)
	goto a
g:
	if l0&8191 != 0 {
		goto a
	}
	goto c
f:
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[82]))
	d = z + c*12
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if A&8 == y {
		l = c
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	l = B
h:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	D = base.I32_rem_u_s(l0-l<<13, C)
	if D == 0 {
		goto c
	}
	goto a
	goto a
}
func Fn2576(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var S, b, k, l, n, o, p, T, U, g, c, d, e, V, q, h int32
	var r, s, t, u, v, w, x, W, y, z, A, B, C, D, E, F int32
	var G, X, Y, H int32
	var i, I, J, K, L, N, f, O, P, Z, aa, j, Q, R, ab, ac int64
	_, _ = U, X
	S = 0
	b = *(*int32)(unsafe.Add(a, _consts[152]))
	if b == S {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[153]))
	l = b + -1
	i = base.I64_extend_i32_u(l0)<<8 | base.I64_extend_i32_u(l1&255) | int64(-9223372036854775807-1)
	I = 33
	J = (int64(uint64(i)>>(uint(I)%64)) ^ i) * -49064778989728563
	n = l & base.I32_wrap_i64(int64(uint64(J)>>(uint(I)%64))^J)
	K = *(*int64)(unsafe.Add(a, uint32(k+n<<3)))
	if K == 0 {
		goto a
	}
	L = K
	o = n
b:
	if L != i {
		goto c
	}
	return 0
a:
	T = *(*int32)(unsafe.Add(a, _consts[154]))
	if T<<1 < b {
		y = b
		goto d
	}
	U = 0
	g = *(*int32)(unsafe.Add(a, _consts[153]))
	c = *(*int32)(unsafe.Add(a, _consts[152]))
	if c != 0 {
		goto e
	}
	d = 1024
f:
	e = Fn934(m, d, 8)
	a = m.M
	if e == 0 {
		goto g
	}
	V = 0
	*(*int32)(unsafe.Add(a, _consts[152])) = d
	*(*int32)(unsafe.Add(a, _consts[153])) = e
	if g == V {
		goto h
	}
	if c < 1 {
		goto i
	}
	q = d + -1
	h = 0
j:
	f = *(*int64)(unsafe.Add(a, uint32(g+h<<3)))
	if f == 0 {
		goto k
	}
	O = 33
	P = (int64(uint64(f)>>(uint(O)%64)) ^ f) * -49064778989728563
	r = q & base.I32_wrap_i64(int64(uint64(P)>>(uint(O)%64))^P)
	s = e + r<<3
	Z = *(*int64)(unsafe.Add(a, uint32(s)))
	if Z == 0 {
		w = s
		goto l
	}
	t = r
m:
	u = (t + 1) & q
	v = e + u<<3
	aa = *(*int64)(unsafe.Add(a, uint32(v)))
	if aa != 0 {
		t = u
		goto m
	}
	w = v
l:
	*(*int64)(unsafe.Add(a, uint32(w))) = f
k:
	x = h + 1
	if x != c {
		h = x
		goto j
	}
i:
	Fn932(m, g)
	a = m.M
h:
	W = *(*int32)(unsafe.Add(a, _consts[152]))
	y = W
d:
	z = *(*int32)(unsafe.Add(a, _consts[153]))
	A = y + -1
	j = base.I64_extend_i32_u(l0)<<8 | base.I64_extend_i32_u(l1&255) | int64(-9223372036854775807-1)
	Q = 33
	R = (int64(uint64(j)>>(uint(Q)%64)) ^ j) * -49064778989728563
	B = A & base.I32_wrap_i64(int64(uint64(R)>>(uint(Q)%64))^R)
	C = z + B<<3
	ab = *(*int64)(unsafe.Add(a, uint32(C)))
	if ab == 0 {
		G = C
		goto n
	}
	D = B
o:
	E = (D + 1) & A
	F = z + E<<3
	ac = *(*int64)(unsafe.Add(a, uint32(F)))
	if ac != 0 {
		D = E
		goto o
	}
	G = F
n:
	*(*int64)(unsafe.Add(a, uint32(G))) = j
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[154]))
	H = 1
	*(*int32)(unsafe.Add(a, _consts[154])) = Y + H
	return H
c:
	p = (o + 1) & l
	N = *(*int64)(unsafe.Add(a, uint32(k+p<<3)))
	if N != 0 {
		L = N
		o = p
		goto b
	}
	goto a
g:
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d = c << 1
	goto f
}
func Fn2577(m *base.Module, l0 float64, l1 int32) int32 {
	a := m.M
	var d, c, x, g, h, i, j, k, l, n, o, y, e, p, z, A int32
	var b int32
	var q float64
	var f, r, s, t, u, v, B, w, C, D int64
	d = 1
	if uint32(l1) < 3 {
		b = d
		goto a
	}
	if l1 != 4 {
		q = l0
		goto d
	}
	if base.F64_lt(l0, float64(2.251799813685248e+15)) != 0 {
		b = d
		goto a
	}
	q = base.F64_add(l0, float64(-2.251799813685248e+15))
d:
	c = base.I32_trunc_sat_f64_s(q)
	if c == 0 {
		b = d
		goto a
	}
	if c < 1 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(x) <= uint32(c) {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(a, _consts[152]))
	if h == g {
		b = g
		goto a
	}
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[153]))
	k = h + -1
	f = base.I64_extend_i32_u(c)<<8 | base.I64_extend_i32_u(l1&255) | int64(-9223372036854775807-1)
	r = 33
	s = (int64(uint64(f)>>(uint(r)%64)) ^ f) * -49064778989728563
	l = k & base.I32_wrap_i64(int64(uint64(s)>>(uint(r)%64))^s)
	t = *(*int64)(unsafe.Add(a, uint32(j+l<<3)))
	if t == 0 {
		b = i
		goto a
	}
	n = l
	u = t
e:
	if u != f {
		goto f
	}
	return 1
a:
	return b
b:
	y = *(*int32)(unsafe.Add(a, _consts[4]))
	e = y + int32(uint32(c)>>5)&134217696
	B = *(*int64)(unsafe.Add(a, uint32(e)))
	p = int32(uint32(c) >> 4)
	w = int64(1) << (uint(base.I64_extend_i32_u(p)) % 64)
	if B&w == 0 {
		b = 0
		goto a
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[155]))
	if A == z {
		goto c
	}
	C = *(*int64)(unsafe.Add(a, uint32(e)+16))
	if base.B2i32(C&w == 0) == 0 {
		goto c
	}
	return 1
f:
	o = (n + 1) & k
	v = *(*int64)(unsafe.Add(a, uint32(j+o<<3)))
	if base.B2i32(v == 0) == 0 {
		n = o
		u = v
		goto e
	}
	b = i
	goto a
c:
	D = *(*int64)(unsafe.Add(a, uint32(e)+8))
	b = base.I32_wrap_i64(int64(uint64(D)>>(uint(base.I64_extend_i32_u(p&63))%64))) & 1
	goto a
}
func Fn2585(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var T, g, h, F, l, n, G, H, o, I, J, p, K, q, r, b int32
	var U, V, L, N, O, s, W, t, X, Y, u, v, c, Z, aa, ab int32
	var w, x, ac, y, ad, ae, z, A, d, af, ag, ah, B, ai, i, P int32
	var aj, C, D, e, ak, al, am, E, Q, R, S int32
	var j, an, k, ao, f, ap float64
	_, _, _ = Y, ae, aj
	if uint32(l2) <= uint32(l1) {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, _consts[2]))
	g = l1
f:
	h = g & 7
	F = g & -8
	l = F + 8
	if uint32(l2) < uint32(l) {
		goto g
	}
	n = l
h:
	G = n - F
	if uint32(G) <= uint32(h) {
		goto i
	}
	H = 3
	o = int32(uint32(g)>>(uint(H)%32)) * 72
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	J = h << (uint(H) % 32)
	p = I + l0 + h
	K = h
	q = I + (l0 + 8) + J
	r = l0 + J
j:
	b = int32(*(*uint8)(unsafe.Add(a, uint32(p+o))))
	if uint32(b) < 3 {
		goto a
	}
	if b != 255 {
		goto k
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	L = V + o + r
	N = *(*int32)(unsafe.Add(a, uint32(L+12)))
	O = *(*int32)(unsafe.Add(a, uint32(L+8)))
	if O == U {
		goto b
	}
	j = base.F64_convert_i32_u(O)
	s = 6
	W = *(*int32)(unsafe.Add(a, _consts[156]))
	if W != 0 {
		goto l
	}
	Fn2553(m, j, s)
	a = m.M
b:
	if N == 0 {
		goto a
	}
	k = base.F64_convert_i32_u(N)
	x = 6
	ac = *(*int32)(unsafe.Add(a, _consts[156]))
	if ac != 0 {
		goto m
	}
	Fn2553(m, k, x)
	a = m.M
a:
	Q = 1
	R = 8
	S = K + Q
	if uint32(S) < uint32(G) {
		p = p + Q
		K = S
		q = q + R
		r = r + R
		goto j
	}
i:
	if uint32(l) < uint32(l2) {
		g = n
		goto f
	}
e:
	return
g:
	n = l2
	goto h
k:
	f = *(*float64)(unsafe.Add(a, uint32(q+o)))
	if b&127 != 67 {
		goto n
	}
	if uint32(base.I32_trunc_sat_f64_u(f)) < uint32(T) {
		goto a
	}
n:
	ai = *(*int32)(unsafe.Add(a, _consts[156]))
	if ai != 0 {
		goto o
	}
	Fn2553(m, f, b)
	a = m.M
d:
	goto a
l:
	t = base.I32_trunc_sat_f64_s(j)
	if t != 0 {
		goto p
	}
q:
	goto b
p:
	X = *(*int32)(unsafe.Add(a, _consts[2]))
	if t < 1 {
		goto r
	}
	if !(uint32(t) < uint32(X)) {
	}
r:
	Y = 0
	u = *(*int32)(unsafe.Add(a, _consts[120]))
	v = *(*int32)(unsafe.Add(a, _consts[119]))
	if v == 16 {
		c = u << 4
		Z = 0
		*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[157]))) = Z
		aa = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[122])))
		*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[122]))) = s
		an = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[121])))
		*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[121]))) = j
		*(*int32)(unsafe.Add(a, _consts[120])) = (u + 1) & 15
		Fn2553(m, an, aa)
		a = m.M
		goto b
	}
	ab = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = v + 1
	w = (u + v) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[157]))) = ab
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[122]))) = s
	*(*float64)(unsafe.Add(a, uint32(w)+uint32(_consts[121]))) = j
	goto q
m:
	y = base.I32_trunc_sat_f64_s(k)
	if y != 0 {
		goto s
	}
t:
	goto a
s:
	ad = *(*int32)(unsafe.Add(a, _consts[2]))
	if y < 1 {
		goto u
	}
	if !(uint32(y) < uint32(ad)) {
	}
u:
	ae = 0
	z = *(*int32)(unsafe.Add(a, _consts[120]))
	A = *(*int32)(unsafe.Add(a, _consts[119]))
	if A == 16 {
		d = z << 4
		af = 0
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[157]))) = af
		ag = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[122])))
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[122]))) = x
		ao = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[121])))
		*(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[121]))) = k
		*(*int32)(unsafe.Add(a, _consts[120])) = (z + 1) & 15
		Fn2553(m, ao, ag)
		a = m.M
		goto a
	}
	ah = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = A + 1
	B = (z + A) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[157]))) = ah
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[122]))) = x
	*(*float64)(unsafe.Add(a, uint32(B)+uint32(_consts[121]))) = k
	goto t
o:
	i = base.I32_trunc_sat_f64_s(f)
	if i != 0 {
		goto v
	}
	if b != 4 {
		goto c
	}
v:
	P = *(*int32)(unsafe.Add(a, _consts[2]))
	if b&-129 != 67 {
		goto w
	}
	if uint32(i) < uint32(P) {
		goto c
	}
w:
	if i < 1 {
		goto x
	}
	if !(uint32(i) < uint32(P)) {
	}
x:
	aj = 0
	C = *(*int32)(unsafe.Add(a, _consts[120]))
	D = *(*int32)(unsafe.Add(a, _consts[119]))
	if D != 16 {
		goto y
	}
	e = C << 4
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[157]))) = ak
	al = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[122]))) = b
	ap = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[121])))
	*(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[121]))) = f
	*(*int32)(unsafe.Add(a, _consts[120])) = (C + 1) & 15
	Fn2553(m, ap, al)
	a = m.M
	goto d
c:
	goto d
y:
	am = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = D + 1
	E = (C + D) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[157]))) = am
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[122]))) = b
	*(*float64)(unsafe.Add(a, uint32(E)+uint32(_consts[121]))) = f
	goto c
}
func Fn2590(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, d, A, B, C, k, v, e, f, l, D, g, E, F, n, G int32
	var h, H, I, w, J, b, K, i, x, L, o, p, c, N, O, P int32
	var q, Q, r, y int32
	var R, s, S, T, U, t, V, W, X, u, Y, Z int64
	var j, aa float64
	_ = L
	if l0 == 0 {
		goto e
	}
	if l0 < 1 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[4]))
	d = z + int32(uint32(l0)>>5)&67108832
	R = *(*int64)(unsafe.Add(a, uint32(d)))
	s = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(l0)>>4))) % 64)
	if R&s == 0 {
		goto a
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[155]))
	if B == A {
		goto h
	}
	S = *(*int64)(unsafe.Add(a, uint32(d)+16))
	if S&s == 0 {
		goto a
	}
h:
	T = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = T | s
a:
	if l1 < 5 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	k = l0 + 104
	v = l1 + -4
	e = C
i:
	f = e + k
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if l < 1 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[4]))
	g = D + int32(uint32(l)>>5)&67108832
	U = *(*int64)(unsafe.Add(a, uint32(g)))
	t = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(l)>>4))) % 64)
	if U&t == 0 {
		goto b
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[155]))
	if F == E {
		goto j
	}
	V = *(*int64)(unsafe.Add(a, uint32(g)+16))
	if V&t == 0 {
		goto b
	}
j:
	W = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = W | t
b:
	n = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if n < 1 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[4]))
	h = G + int32(uint32(n)>>5)&67108832
	X = *(*int64)(unsafe.Add(a, uint32(h)))
	u = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(n)>>4))) % 64)
	if X&u == 0 {
		goto c
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[155]))
	if I == H {
		goto k
	}
	Y = *(*int64)(unsafe.Add(a, uint32(h)+16))
	if Y&u == 0 {
		goto c
	}
k:
	Z = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = Z | u
c:
	w = *(*int32)(unsafe.Add(a, uint32(f+8)))
	J = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(w) < uint32(J) {
		r = e
		goto f
	}
	b = int32(*(*uint8)(unsafe.Add(a, uint32(f+13))))
	if uint32(b) < 3 {
		r = e
		goto f
	}
	j = base.F64_convert_i32_u(w)
	K = *(*int32)(unsafe.Add(a, _consts[156]))
	if K != 0 {
		goto l
	}
	Fn2553(m, j, b)
	a = m.M
g:
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	r = Q
f:
	y = v + -1
	if y != 0 {
		k = k + 24
		v = y
		e = r
		goto i
	}
e:
	return
l:
	i = base.I32_trunc_sat_f64_s(j)
	if i != 0 {
		goto m
	}
	if b != 4 {
		goto d
	}
m:
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	if b&-129 != 67 {
		goto n
	}
	if uint32(i) < uint32(x) {
		goto d
	}
n:
	if i < 1 {
		goto o
	}
	if !(uint32(i) < uint32(x)) {
	}
o:
	L = 0
	o = *(*int32)(unsafe.Add(a, _consts[120]))
	p = *(*int32)(unsafe.Add(a, _consts[119]))
	if p != 16 {
		goto p
	}
	c = o << 4
	N = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[157]))) = N
	O = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[122]))) = b
	aa = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[121])))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[121]))) = j
	*(*int32)(unsafe.Add(a, _consts[120])) = (o + 1) & 15
	Fn2553(m, aa, O)
	a = m.M
	goto g
d:
	goto g
p:
	P = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = p + 1
	q = (o + p) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[157]))) = P
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[122]))) = b
	*(*float64)(unsafe.Add(a, uint32(q)+uint32(_consts[121]))) = j
	goto d
}
func Fn2594(m *base.Module, l0 int32) {
	a := m.M
	var A, c, b, n, o, g, B, C, D, E, F, j, G, H, I, k int32
	var J, K, p, L, N, O, P, Q, R, e, S, T, q, d, U, r int32
	var V, W, X, s, Y, Z, t, u, l, aa, h, ab, ac, v, ad, w int32
	var x int32
	var ae, f, af, ag, y, ah, ai, i, aj, z int64
	_, _ = O, V
	if l0 < 1 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, _consts[4]))
	c = A
	b = l0
g:
	n = int32(uint32(b) >> 5)
	ae = *(*int64)(unsafe.Add(a, uint32(c+n&67108608+n&224)))
	o = int32(uint32(b) >> 4)
	f = int64(1) << (uint(base.I64_extend_i32_u(o)) % 64)
	if ae&f == 0 {
		goto d
	}
	g = c + int32(uint32(b)>>8)&8388604<<3
	af = *(*int64)(unsafe.Add(a, uint32(g)))
	if af&f == 0 {
		goto c
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[155]))
	if C == B {
		goto h
	}
	ag = *(*int64)(unsafe.Add(a, uint32(g)+16))
	if ag&f == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[116])) = 1
h:
	y = *(*int64)(unsafe.Add(a, uint32(g)+8))
	if y&f != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = y | f
c:
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[2]))
	if E == D {
		e = c
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[77]))
	j = int32(uint32(b) >> 13)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F+j))))
	switch G + -1 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		e = c
	}
a:
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	q = *(*int32)(unsafe.Add(a, uint32(T+b)))
	if S < q {
		c = e
		b = q
		goto g
	}
d:
	if l0 < 1 {
		goto e
	}
	d = l0
k:
	U = *(*int32)(unsafe.Add(a, _consts[4]))
	r = int32(uint32(d) >> 5)
	ah = *(*int64)(unsafe.Add(a, uint32(U+r&67108608+r&224)))
	if int64(uint64(ah)>>(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&1 == 0 {
		goto e
	}
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	X = *(*int32)(unsafe.Add(a, uint32(W+d)+4))
	s = 195
	Fn2550(m, base.F64_convert_i32_u(X), s)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+d)+8))
	Fn2550(m, base.F64_convert_i32_u(Z), s)
	a = m.M
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	u = t + d
	l = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if l < 1 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, _consts[4]))
	h = aa + int32(uint32(l)>>5)&67108832
	ai = *(*int64)(unsafe.Add(a, uint32(h)))
	i = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(l)>>4))) % 64)
	if ai&i == 0 {
		goto b
	}
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[155]))
	if ac == ab {
		goto l
	}
	aj = *(*int64)(unsafe.Add(a, uint32(h)+16))
	if aj&i == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[116])) = 1
l:
	z = *(*int64)(unsafe.Add(a, uint32(h)+8))
	if z&i != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = z | i
b:
	v = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if v == 0 {
		w = t
		goto m
	}
	Fn2550(m, base.F64_convert_i32_s(v), 72)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	w = ad
m:
	x = *(*int32)(unsafe.Add(a, uint32(w+d)))
	if 0 < x {
		d = x
		goto k
	}
e:
	return
f:
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[19]))
	Q = 253
	*(*uint8)(unsafe.Add(a, uint32(P+o))) = uint8(Q)
	R = *(*int32)(unsafe.Add(a, _consts[4]))
	e = R
	goto a
j:
	if b&8191 != 0 {
		e = c
		goto a
	}
	goto f
i:
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[82]))
	k = I + j*12
	J = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if J&8 == H {
		p = j
		goto n
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)+8))
	p = K
n:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	N = base.I32_rem_u_s(b-p<<13, L)
	if N == 0 {
		goto f
	}
	e = c
	goto a
}
func Fn2606(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var F, G, H, I, j, J, K, L, N, O, k, x, l, y, z, n int32
	var A, P, Q, R, o, B, C, b, e, p, S, q, T, U, r, s int32
	var c, V, W, X, t, Y, f, D, Z, u, v, d, aa, ab, ac, w int32
	var E int32
	var g int64
	var h, ad, i, ae float64
	_, _, _ = P, U, Z
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[19]))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G+int32(uint32(l0)>>4)))))
	switch H + -245 {
	case 0, 1, 4:
		goto b
	default:
	case 5:
		goto f
	}
	Fn2595(m, l0)
	a = m.M
b:
	return
f:
	I = *(*int32)(unsafe.Add(a, _consts[77]))
	j = int32(uint32(l0) >> 13)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I+j))))
	switch J + -1 {
	case 0:
		goto g
	case 1:
		goto h
	default:
		k = F
	}
d:
	x = k + l0
	if uint32(x) < uint32(l2) {
		goto i
	}
	l = l2
j:
	y = l1 - l0
	if uint32(l1) < uint32(y) {
		goto k
	}
	z = y
l:
	n = z&-8 + l0
	if uint32(l) <= uint32(n) {
		goto b
	}
	A = int32(uint32(l-n) >> 3)
	if A == 0 {
		goto b
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	R = *(*int32)(unsafe.Add(a, _consts[2]))
	o = Q + n
	B = A
m:
	g = *(*int64)(unsafe.Add(a, uint32(o)))
	if uint64(g) < 18444492273895866368 {
		goto a
	}
	C = base.I32_wrap_i64(int64(uint64(g) >> 43))
	b = C & 255
	if uint32(b) < 3 {
		goto a
	}
	e = base.I32_wrap_i64(g)
	if b != 4 {
		goto n
	}
	if g&4398046511104 == 0 {
		goto a
	}
	h = base.F64_add(base.F64_convert_i32_u(e), float64(2.251799813685248e+15))
	p = 4
	S = *(*int32)(unsafe.Add(a, _consts[156]))
	if S != 0 {
		goto o
	}
	Fn2553(m, h, p)
	a = m.M
a:
	E = B + -1
	if E != 0 {
		o = o + 8
		B = E
		goto m
	}
	goto b
h:
	N = *(*int32)(unsafe.Add(a, _consts[82]))
	O = *(*int32)(unsafe.Add(a, uint32(N+j*12)+8))
	k = O << 13
	goto d
g:
	K = *(*int32)(unsafe.Add(a, _consts[82]))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(K+j*12))))
	k = L
	goto d
i:
	l = x
	goto j
k:
	z = 0
	goto l
n:
	if e == 0 {
		goto a
	}
	if uint32(R) <= uint32(e) {
		goto p
	}
	if C&127 == 67 {
		goto a
	}
p:
	i = base.F64_convert_i32_u(e)
	Y = *(*int32)(unsafe.Add(a, _consts[156]))
	if Y != 0 {
		goto q
	}
	Fn2553(m, i, b)
	a = m.M
e:
	goto a
o:
	q = base.I32_trunc_sat_f64_s(h)
	if q == 0 {
	}
	T = *(*int32)(unsafe.Add(a, _consts[2]))
	if q < 1 {
		goto r
	}
	if !(uint32(q) < uint32(T)) {
	}
r:
	U = 0
	r = *(*int32)(unsafe.Add(a, _consts[120]))
	s = *(*int32)(unsafe.Add(a, _consts[119]))
	if s == 16 {
		c = r << 4
		V = 0
		*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[157]))) = V
		W = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[122])))
		*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[122]))) = p
		ad = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[121])))
		*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[121]))) = h
		*(*int32)(unsafe.Add(a, _consts[120])) = (r + 1) & 15
		Fn2553(m, ad, W)
		a = m.M
		goto a
	}
	X = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = s + 1
	t = (r + s) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[157]))) = X
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[122]))) = p
	*(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[121]))) = h
	goto a
q:
	f = base.I32_trunc_sat_f64_s(i)
	if f != 0 {
		goto s
	}
	if b != 4 {
		goto c
	}
s:
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	if b&-129 != 67 {
		goto t
	}
	if uint32(f) < uint32(D) {
		goto c
	}
t:
	if f < 1 {
		goto u
	}
	if !(uint32(f) < uint32(D)) {
	}
u:
	Z = 0
	u = *(*int32)(unsafe.Add(a, _consts[120]))
	v = *(*int32)(unsafe.Add(a, _consts[119]))
	if v != 16 {
		goto v
	}
	d = u << 4
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[157]))) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[122]))) = b
	ae = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[121])))
	*(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[121]))) = i
	*(*int32)(unsafe.Add(a, _consts[120])) = (u + 1) & 15
	Fn2553(m, ae, ab)
	a = m.M
	goto e
c:
	goto e
v:
	ac = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = v + 1
	w = (u + v) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[157]))) = ac
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[122]))) = b
	*(*float64)(unsafe.Add(a, uint32(w)+uint32(_consts[121]))) = i
	goto c
}
func Fn2607(m *base.Module, l0 int32) {
	a := m.M
	var c, e, X, f, Y, Z, aa, k, z, ab, ac, A, ad, B, ae, b int32
	var l, af, C, D, ag, ah, ai, aj, n, ak, al, am, an, ao, o, E int32
	var p, F, G, q, H, ap, aq, ar, r, I, J, s, g, K, as, L int32
	var N, at, au, O, d, av, aw, P, ax, ay, az, aA, t, aB, aC, aD int32
	var aE, aF, u, Q, v, R, S, w, T, aG, aH, aI, x, U, V, y int32
	var h, W int32
	var aJ, aK, i, aL, aM, j int64
	_, _ = ap, aG
	c = l0 << 9
	e = c + 512
	X = *(*int32)(unsafe.Add(a, _consts[77]))
	f = int32(uint32(c) >> 13)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X+f))))
	switch Y + -1 {
	case 0:
		goto i
	case 1:
		O = f
		goto f
	case 2:
		goto j
	default:
	}
c:
	return
f:
	d = O << 13
	av = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(d) < uint32(av) {
		goto k
	}
	aw = *(*int32)(unsafe.Add(a, _consts[4]))
	P = aw + int32(uint32(d)>>5)
	aL = *(*int64)(unsafe.Add(a, uint32(P)))
	aM = *(*int64)(unsafe.Add(a, uint32(P)+16))
	if aL&(aM^-1)&1 == 0 {
		goto c
	}
k:
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[19]))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay+int32(uint32(d)>>4)))))
	switch az + -245 {
	case 0, 1, 4:
		goto d
	default:
	case 5:
		goto l
	}
	Fn2595(m, d)
	a = m.M
d:
	goto c
j:
	at = *(*int32)(unsafe.Add(a, _consts[82]))
	au = *(*int32)(unsafe.Add(a, uint32(at+f*12)+8))
	O = au
	goto f
i:
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[82]))
	k = aa + f*12
	z = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if ab&8 == Z {
		A = f
		goto m
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)+8))
	A = ac
m:
	ad = base.I32_rem_u_s(c-A<<13, z)
	B = c - ad
	if uint32(e) <= uint32(B) {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, _consts[2]))
	b = B
	l = ae
n:
	if uint32(b) < uint32(l) {
		goto o
	}
	af = *(*int32)(unsafe.Add(a, _consts[4]))
	C = int32(uint32(b) >> 5)
	D = af + C&134217472 + C&224
	aJ = *(*int64)(unsafe.Add(a, uint32(D)))
	aK = *(*int64)(unsafe.Add(a, uint32(D)+16))
	if aJ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(b)>>4)))%64))&(aK^-1) == 0 {
		L = l
		goto p
	}
o:
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[19]))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah+int32(uint32(b)>>4)))))
	switch ai + -245 {
	case 0, 1, 4:
		goto e
	default:
	case 5:
		goto q
	}
	Fn2595(m, b)
	a = m.M
e:
	as = *(*int32)(unsafe.Add(a, _consts[2]))
	L = as
p:
	N = b + z
	if uint32(N) < uint32(e) {
		b = N
		l = L
		goto n
	}
	goto c
q:
	aj = *(*int32)(unsafe.Add(a, _consts[77]))
	n = int32(uint32(b) >> 13)
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj+n))))
	switch ak + -1 {
	case 0:
		goto r
	case 1:
		goto s
	default:
		o = ag
	}
g:
	E = o + b
	if uint32(E) < uint32(e) {
		goto t
	}
	p = e
u:
	F = c - b
	if uint32(c) < uint32(F) {
		goto v
	}
	G = F
w:
	q = G&-8 + b
	if uint32(p) <= uint32(q) {
		goto e
	}
	H = int32(uint32(p-q) >> 3)
	if H == 0 {
		goto e
	}
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	ar = *(*int32)(unsafe.Add(a, _consts[2]))
	r = aq + q
	I = H
x:
	i = *(*int64)(unsafe.Add(a, uint32(r)))
	if uint64(i) < 18444492273895866368 {
		goto a
	}
	J = base.I32_wrap_i64(int64(uint64(i) >> 43))
	s = J & 255
	if uint32(s) < 3 {
		goto a
	}
	g = base.I32_wrap_i64(i)
	if s != 4 {
		goto y
	}
	if i&4398046511104 == 0 {
		goto a
	}
	Fn2550(m, base.F64_add(base.F64_convert_i32_u(g), float64(2.251799813685248e+15)), 4)
	a = m.M
a:
	K = I + -1
	if K != 0 {
		r = r + 8
		I = K
		goto x
	}
	goto e
s:
	an = *(*int32)(unsafe.Add(a, _consts[82]))
	ao = *(*int32)(unsafe.Add(a, uint32(an+n*12)+8))
	o = ao << 13
	goto g
r:
	al = *(*int32)(unsafe.Add(a, _consts[82]))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(al+n*12))))
	o = am
	goto g
t:
	p = E
	goto u
v:
	G = 0
	goto w
y:
	if g == 0 {
		goto a
	}
	if uint32(ar) <= uint32(g) {
		goto z
	}
	if J&127 == 67 {
		goto a
	}
z:
	Fn2550(m, base.F64_convert_i32_u(g), s)
	a = m.M
	goto a
l:
	aA = *(*int32)(unsafe.Add(a, _consts[77]))
	t = int32(uint32(d) >> 13)
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA+t))))
	switch aB + -1 {
	case 0:
		goto A
	case 1:
		goto B
	default:
		u = ax
	}
h:
	Q = u + d
	if uint32(Q) < uint32(e) {
		goto C
	}
	v = e
D:
	R = c - d
	if uint32(c) < uint32(R) {
		goto E
	}
	S = R
F:
	w = S&-8 + d
	if uint32(v) <= uint32(w) {
		goto d
	}
	T = int32(uint32(v-w) >> 3)
	if T == 0 {
		goto d
	}
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[0]))
	aI = *(*int32)(unsafe.Add(a, _consts[2]))
	x = aH + w
	U = T
G:
	j = *(*int64)(unsafe.Add(a, uint32(x)))
	if uint64(j) < 18444492273895866368 {
		goto b
	}
	V = base.I32_wrap_i64(int64(uint64(j) >> 43))
	y = V & 255
	if uint32(y) < 3 {
		goto b
	}
	h = base.I32_wrap_i64(j)
	if y != 4 {
		goto H
	}
	if j&4398046511104 == 0 {
		goto b
	}
	Fn2550(m, base.F64_add(base.F64_convert_i32_u(h), float64(2.251799813685248e+15)), 4)
	a = m.M
b:
	W = U + -1
	if W != 0 {
		x = x + 8
		U = W
		goto G
	}
	goto d
B:
	aE = *(*int32)(unsafe.Add(a, _consts[82]))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+t*12)+8))
	u = aF << 13
	goto h
A:
	aC = *(*int32)(unsafe.Add(a, _consts[82]))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(aC+t*12))))
	u = aD
	goto h
C:
	v = Q
	goto D
E:
	S = 0
	goto F
H:
	if h == 0 {
		goto b
	}
	if uint32(aI) <= uint32(h) {
		goto I
	}
	if V&127 == 67 {
		goto b
	}
I:
	Fn2550(m, base.F64_convert_i32_u(h), y)
	a = m.M
	goto b
}
func Fn2611(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b float64
	var g, h, i, j, k, c, l int64
	var s, n, o, d, t, u, v, e, w, f, p, q, x, r int32
	_ = s
	b = *(*float64)(unsafe.Add(a, uint32(l2)))
	g = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	h = g + -1
	if 3 < uint64(h) {
		goto a
	}
	switch base.I32_wrap_i64(h) {
	default:
	case 1, 2:
		goto a
	case 3:
		goto d
	}
	i = base.I64_reinterpret_f64(b)
	if 18444492273895866367 < uint64(i) {
		goto e
	}
	j = i
f:
	c = j
b:
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	r = x + l0
	*(*int32)(unsafe.Add(a, uint32(r))) = l1 + 1
	if c == 0 {
		goto g
	}
	l = c
h:
	*(*int64)(unsafe.Add(a, uint32(r+l1<<3)+16)) = l
	return
a:
	c = g<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(b)) | -2251799813685248
	goto b
d:
	if base.F64_ge(b, float64(0)) == 0 {
		goto i
	}
	if base.F64_lt(b, float64(4.294967296e+09)) != 0 {
		goto a
	}
i:
	if base.F64_ge(b, float64(2.251799813685248e+15)) == 0 {
		goto c
	}
	if base.F64_lt(b, float64(2.251804108652544e+15)) == 0 {
		goto c
	}
	q = base.I32_trunc_sat_f64_u(base.F64_add(b, float64(-2.251799813685248e+15)))
j:
	c = base.I64_extend_i32_u(q) | -2212217395085312
	goto b
e:
	j = 9221120237041090560
	goto f
c:
	s = 0
	n = 4
	o = int32(*(*uint16)(unsafe.Add(a, _consts[16])))
	d = *(*int32)(unsafe.Add(a, _consts[17]))
	t = *(*int32)(unsafe.Add(a, _consts[18]))
	if uint32(t) <= uint32(d) {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = d + o
	u = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*uint8)(unsafe.Add(a, uint32(u+int32(uint32(d)>>4)))) = uint8(n)
	e = d
l:
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	f = e + w
	k = base.I64_trunc_sat_f64_u(base.F64_abs(b))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(f))) = base.F64_lt(b, float64(0))
	if uint64(k) < 4294967296 {
		goto m
	}
	p = 2
n:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = p
	q = e
	goto j
k:
	v = Fn2540(m, o, n)
	a = m.M
	e = v
	goto l
m:
	p = 1
	goto n
g:
	l = -2243003720663040
	goto h
}
func Fn2612(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b float64
	var g, h, i, j, k, c, l int64
	var s, n, o, d, t, u, v, e, w, f, p, q, x, r int32
	_ = s
	b = *(*float64)(unsafe.Add(a, uint32(l2)))
	g = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	h = g + -1
	if 3 < uint64(h) {
		goto a
	}
	switch base.I32_wrap_i64(h) {
	default:
	case 1, 2:
		goto a
	case 3:
		goto d
	}
	i = base.I64_reinterpret_f64(b)
	if 18444492273895866367 < uint64(i) {
		goto e
	}
	j = i
f:
	c = j
b:
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	r = x + l0
	*(*int32)(unsafe.Add(a, uint32(r))) = l1 + 1
	if c == 0 {
		goto g
	}
	l = c
h:
	*(*int64)(unsafe.Add(a, uint32(r+l1<<3)+16)) = l
	return
a:
	c = g<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(b)) | -2251799813685248
	goto b
d:
	if base.F64_ge(b, float64(0)) == 0 {
		goto i
	}
	if base.F64_lt(b, float64(4.294967296e+09)) != 0 {
		goto a
	}
i:
	if base.F64_ge(b, float64(2.251799813685248e+15)) == 0 {
		goto c
	}
	if base.F64_lt(b, float64(2.251804108652544e+15)) == 0 {
		goto c
	}
	q = base.I32_trunc_sat_f64_u(base.F64_add(b, float64(-2.251799813685248e+15)))
j:
	c = base.I64_extend_i32_u(q) | -2212217395085312
	goto b
e:
	j = 9221120237041090560
	goto f
c:
	s = 0
	n = 4
	o = int32(*(*uint16)(unsafe.Add(a, _consts[16])))
	d = *(*int32)(unsafe.Add(a, _consts[17]))
	t = *(*int32)(unsafe.Add(a, _consts[18]))
	if uint32(t) <= uint32(d) {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = d + o
	u = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*uint8)(unsafe.Add(a, uint32(u+int32(uint32(d)>>4)))) = uint8(n)
	e = d
l:
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	f = e + w
	k = base.I64_trunc_sat_f64_u(base.F64_abs(b))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(f))) = base.F64_lt(b, float64(0))
	if uint64(k) < 4294967296 {
		goto m
	}
	p = 2
n:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = p
	q = e
	goto j
k:
	v = Fn2540(m, o, n)
	a = m.M
	e = v
	goto l
m:
	p = 1
	goto n
g:
	l = -2243003720663040
	goto h
}
func Fn2617(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, A, al, c, e, am, an, ao, o, ap, B, p, g, aq, ar, C int32
	var as, at, au, av, D, E, q, h, aw, ax, ay, F, az, d, f, aA int32
	var aB, aC, r, aD, G, s, i, aE, aF, H, aG, aH, aI, aJ, b, I int32
	var J, j, K, L, aK, N, aL, O, t, P, aM, aN, Q, aO, R int32
	var aP, aQ, S, u, aR, aS, T, U, v, V, w, W, X, k, Y, Z int64
	var aa, aT, aU, aV, ab, x, aW, aX, ac, ad, y, ae, z, af, ag, l int64
	var ah, ai, aj, aY, ak int64
	_, _, _, _, _, _ = an, as, av, aB, aG, aJ
	n = l1 << 4
	if uint32(n) < 8192 {
		goto g
	}
	A = 37
	al = m.G0
	c = al - 32
	m.G0 = c
	e = n | 8
b:
	am = *(*int32)(unsafe.Add(a, _consts[2]))
	if am != 0 {
		goto h
	}
	Fn2542(m)
	a = m.M
	goto b
a:
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(J+b))) = l0
	if l1 == I {
		R = J
		goto i
	}
	if l1 == 1 {
		P = I
		goto j
	}
	j = b + 32
	K = 0
k:
	L = 0
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	N = aK + j
	*(*uint8)(unsafe.Add(a, uint32(N+-16))) = uint8(L)
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(N+-24))) = ak
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	O = aL + j
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(L)
	*(*int64)(unsafe.Add(a, uint32(O+-8))) = ak
	t = K + 2
	if l1&-2 != t {
		j = j + 32
		K = t
		goto k
	}
	if l1&1 == 0 {
		goto l
	}
	P = t
j:
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = aN + b + P<<4
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(Q)+16)) = uint8(aM)
l:
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	R = aO
i:
	*(*int32)(unsafe.Add(a, uint32(R+b)+4)) = l1
	return b
g:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n)>>3))+uint32(_consts[158]))))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[16]))))
	q = D * 12
	h = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[17])))
	aw = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[18])))
	if uint32(aw) <= uint32(h) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[17]))) = h + E
	ax = *(*int32)(unsafe.Add(a, _consts[19]))
	ay = 37
	*(*uint8)(unsafe.Add(a, uint32(ax+int32(uint32(h)>>4)))) = uint8(ay)
	b = h
	goto a
n:
	b = C
	goto a
o:
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = at
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	aT = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(aT) >> 20)
	au = *(*int32)(unsafe.Add(a, _consts[59]))
	av = Fn2512(m, au, 33561962, c)
	a = m.M
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = c + 32
	goto n
p:
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[17]))) = g + B
	ar = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*uint8)(unsafe.Add(a, uint32(ar+int32(uint32(g)>>4)))) = uint8(A)
	C = g
	goto c
h:
	an = 0
	aP = *(*int64)(unsafe.Add(a, _consts[60]))
	aQ = *(*int64)(unsafe.Add(a, _consts[61]))
	S = aP + aQ
	u = int64(*(*uint32)(unsafe.Add(a, _consts[62])))
	aR = *(*int64)(unsafe.Add(a, _consts[63]))
	if aR < 51 {
		w = u
		goto q
	}
	aS = *(*int64)(unsafe.Add(a, _consts[64]))
	T = aS << 1
	U = 134217728
	if T < U {
		goto r
	}
	v = U
s:
	if u < v {
		goto t
	}
	V = u
u:
	w = V
q:
	W = 134217728
	X = int64(*(*uint32)(unsafe.Add(a, _consts[57])))
	if uint64(X) < uint64(W) {
		goto v
	}
	k = 0
w:
	Y = 1048576
	if uint64(Y) < uint64(k) {
		goto x
	}
	Z = Y
y:
	if uint64(k) < uint64(w) {
		goto z
	}
	aa = w
A:
	if S < aa {
		goto B
	}
	*(*int64)(unsafe.Add(a, _consts[60])) = 0
	Fn2561(m, S)
	a = m.M
B:
	if uint32(e) < 8193 {
		goto C
	}
	ao = Fn2562(m, e, A)
	a = m.M
	C = ao
	goto c
r:
	v = T
	goto s
t:
	V = v
	goto u
v:
	k = int64(uint64(W-X) >> 2)
	goto w
x:
	Z = k
	goto y
z:
	aa = Z
	goto A
C:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e+7)>>3))+uint32(_consts[56]))))
	ap = Fn2560(m, o)
	a = m.M
	if ap == 0 {
		goto o
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(o<<1)+uint32(_consts[16]))))
	p = o * 12
	g = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[17])))
	aq = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[18])))
	if uint32(aq) <= uint32(g) {
		e = B
		goto b
	}
	goto p
m:
	F = 37
	az = m.G0
	d = az - 32
	m.G0 = d
	f = E
d:
	aA = *(*int32)(unsafe.Add(a, _consts[2]))
	if aA != 0 {
		goto D
	}
	Fn2542(m)
	a = m.M
	goto d
E:
	b = H
	goto a
F:
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = aH
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	aY = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(aY) >> 20)
	aI = *(*int32)(unsafe.Add(a, _consts[59]))
	aJ = Fn2512(m, aI, 33561962, d)
	a = m.M
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = d + 32
	goto E
f:
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[17]))) = i + G
	aF = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*uint8)(unsafe.Add(a, uint32(aF+int32(uint32(i)>>4)))) = uint8(F)
	H = i
	goto e
D:
	aB = 0
	aU = *(*int64)(unsafe.Add(a, _consts[60]))
	aV = *(*int64)(unsafe.Add(a, _consts[61]))
	ab = aU + aV
	x = int64(*(*uint32)(unsafe.Add(a, _consts[62])))
	aW = *(*int64)(unsafe.Add(a, _consts[63]))
	if aW < 51 {
		z = x
		goto G
	}
	aX = *(*int64)(unsafe.Add(a, _consts[64]))
	ac = aX << 1
	ad = 134217728
	if ac < ad {
		goto H
	}
	y = ad
I:
	if x < y {
		goto J
	}
	ae = x
K:
	z = ae
G:
	af = 134217728
	ag = int64(*(*uint32)(unsafe.Add(a, _consts[57])))
	if uint64(ag) < uint64(af) {
		goto L
	}
	l = 0
M:
	ah = 1048576
	if uint64(ah) < uint64(l) {
		goto N
	}
	ai = ah
O:
	if uint64(l) < uint64(z) {
		goto P
	}
	aj = z
Q:
	if ab < aj {
		goto R
	}
	*(*int64)(unsafe.Add(a, _consts[60])) = 0
	Fn2561(m, ab)
	a = m.M
R:
	if uint32(f) < 8193 {
		goto S
	}
	aC = Fn2562(m, f, F)
	a = m.M
	H = aC
	goto e
H:
	y = ac
	goto I
J:
	ae = y
	goto K
L:
	l = int64(uint64(af-ag) >> 2)
	goto M
N:
	ai = l
	goto O
P:
	aj = ai
	goto Q
S:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+7)>>3))+uint32(_consts[56]))))
	aD = Fn2560(m, r)
	a = m.M
	if aD == 0 {
		goto F
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[16]))))
	s = r * 12
	i = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[17])))
	aE = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[18])))
	if uint32(aE) <= uint32(i) {
		f = G
		goto d
	}
	goto f
	goto f
}
func Fn2631(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, g, h, t, i, c, j, S, k, T, u, d, e, b, v, U int32
	var V, w, W, X, Y, Z, x, aa, ab, ac, ad, l, n, y, ae, af int32
	var z, A, B, C, D, E, o, p, F, ag, ah, G, H, I, J, K int32
	var L, q, r, N, ai, aj, O, P, Q, R, f int32
	var ak, al float64
	var am, an, ao, ap int64
	s = 1
	ak = *(*float64)(unsafe.Add(a, uint32(l0)))
	g = base.I32_trunc_sat_f64_u(ak)
	al = *(*float64)(unsafe.Add(a, uint32(l1)))
	h = base.I32_trunc_sat_f64_u(al)
	if g == h {
		f = s
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	i = t + g
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	j = t + h
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if c == S {
		goto d
	}
	return 0
a:
	return f
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != T {
		goto e
	}
	u = 4
	d = j + u
	e = i + u
	b = c << (uint(base.B2i32(k == 67)) % 32)
	if 8 < uint32(int32(int64(b)+int64(int32(-8)))) {
		goto f
	}
	am = *(*int64)(unsafe.Add(a, uint32(e)))
	an = *(*int64)(unsafe.Add(a, uint32(d)))
	v = -8
	ao = *(*int64)(unsafe.Add(a, uint32(int32(int64(e)+int64(b))+v)))
	ap = *(*int64)(unsafe.Add(a, uint32(int32(int64(d)+int64(b))+v)))
	return base.B2i32(am == an) & base.B2i32(ao == ap)
e:
	if k != 195 {
		goto g
	}
	if c != 0 {
		goto h
	}
	J = 1
i:
	return J
f:
	if b&-4 == 4 {
		U = *(*int32)(unsafe.Add(a, uint32(e)))
		V = *(*int32)(unsafe.Add(a, uint32(d)))
		w = -4
		W = *(*int32)(unsafe.Add(a, uint32(int32(int64(e)+int64(b))+w)))
		X = *(*int32)(unsafe.Add(a, uint32(int32(int64(d)+int64(b))+w)))
		return base.B2i32(U == V) & base.B2i32(W == X)
	}
	if 3 < uint32(b) {
		goto j
	}
	if b == 0 {
		f = s
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if Y == Z {
		goto k
	}
	return 0
j:
	if b == 0 {
		goto l
	}
	l = e
	n = d
	y = b
m:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	z = ae - af
	if z != 0 {
		C = z
		goto n
	}
	A = 1
	B = y + -1
	if B != 0 {
		l = l + A
		n = n + A
		y = B
		goto m
	}
l:
	C = 0
n:
	return base.B2i32(C == 0)
k:
	x = 1
	if b == x {
		f = x
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(i)+5)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(j)+5)))
	if aa != ab {
		f = 0
		goto a
	}
	if b == 2 {
		f = 1
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(i)+6)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(j)+6)))
	return base.B2i32(ac == ad)
g:
	if c != 0 {
		goto o
	}
	R = 1
p:
	f = R
	goto a
h:
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	E = 4
	o = D + g + E
	p = D + h + E
	F = c
q:
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ag != ah {
		goto r
	}
	G = 1
	H = F + -1
	if H == 0 {
		I = G
		goto b
	}
	o = o + G
	p = p + 2
	F = H
	goto q
b:
	J = I
	goto i
r:
	I = 0
	goto b
o:
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	L = 4
	q = K + h + L
	r = K + g + L
	N = c
s:
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ai != aj {
		goto t
	}
	O = 1
	P = N + -1
	if P == 0 {
		Q = O
		goto c
	}
	q = q + O
	r = r + 2
	N = P
	goto s
c:
	R = Q
	goto p
t:
	Q = 0
	goto c
}
func Fn2645(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, b, e, f, g, h, d, i, j, q, r, s, c int32
	var t, u, v, w, k, l, n, o int64
	var x, y, z, A, B, C float64
	p = m.G0
	b = p - 32
	m.G0 = b
	t = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	e = Fn2644(m, b+16, b)
	a = m.M
	if e != 2 {
		c = e
		goto a
	}
	k = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	if k != 2 {
		l = k
		goto d
	}
	x = *(*float64)(unsafe.Add(a, uint32(l0)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(x))
	l = 1
d:
	n = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if n != 2 {
		o = n
		goto e
	}
	y = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(y))
	o = 1
e:
	f = base.I32_wrap_i64(o)
	g = base.I32_wrap_i64(l)
	if g&-129 != 67 {
		goto b
	}
	if f != 1 {
		goto b
	}
	z = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_eq(z, float64(0)) != 0 {
		goto f
	}
	c = 0
a:
	m.G0 = b + 32
	return c
c:
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	s = *(*int32)(unsafe.Add(a, uint32(r+j)))
	c = base.B2i32(s == q)
	goto a
b:
	d = 0
	if g != 1 {
		c = d
		goto a
	}
	if f&-129 != 67 {
		c = d
		goto a
	}
	B = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.F64_ne(B, float64(0)) != 0 {
		c = d
		goto a
	}
	C = *(*float64)(unsafe.Add(a, uint32(l1)))
	i = base.I32_trunc_sat_f64_u(C)
	if i != 0 {
		j = i
		goto c
	}
	c = 1
	goto a
f:
	A = *(*float64)(unsafe.Add(a, uint32(l0)))
	h = base.I32_trunc_sat_f64_u(A)
	if h != 0 {
		j = h
		goto c
	}
	c = 1
	goto a
}
func Fn2655(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.M
	var c, j, k, d, l, e, f, g, n, o, h, p, i, q, r int32
	var b, s, t, u, v, w, x, y, z, A, B, C int64
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = c
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = b
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	u = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = l8
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = l1
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = c
	if l8 < 1 {
		goto a
	}
	j = l8 & 3
	if uint32(l8) < 4 {
		n = c
		goto b
	}
	k = 0
	d = k
	l = k
c:
	e = l0 + l2 + d
	f = l9 + d
	y = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(e+168))) = y
	z = *(*int64)(unsafe.Add(a, uint32(f+8)))
	*(*int64)(unsafe.Add(a, uint32(e+176))) = z
	A = *(*int64)(unsafe.Add(a, uint32(f+16)))
	*(*int64)(unsafe.Add(a, uint32(e+184))) = A
	B = *(*int64)(unsafe.Add(a, uint32(f+24)))
	*(*int64)(unsafe.Add(a, uint32(e+192))) = B
	g = l + 4
	if l8&2147483644 != g {
		d = d + 32
		l = g
		goto c
	}
	if j == 0 {
		goto a
	}
	n = g
b:
	o = n << 3
	h = l2 + o + l0 + 168
	p = j
	i = l9 + o
d:
	C = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(h))) = C
	q = 8
	r = p + -1
	if r != 0 {
		h = h + q
		p = r
		i = i + q
		goto d
	}
a:
	return
}
func Fn2656(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, F, G, am, g, i, an, ao, ap, s, aq, k, t, d, ar, as int32
	var at, H, I, J, au, av, l, aw, ax, ay, az, K, n, u, e, aA int32
	var aB, aC, L, N, O, aD, aE, aF, h, j, aG, aH, aI, v, aJ, o int32
	var w, f, aK, aL, aM, P, Q, R, aN, aO, p, aP, aQ, aR, aS, c int32
	var aT, aU, aV, x, aW, aX, aY, y, aZ, a0, S, a1, a2, a3, a4, T int32
	var a5, a6, U, z, a7, a8, V, W, A, X, B, Y, Z, q, aa, ab int64
	var ac, a9, ba, bb, ad, C, bc, bd, ae, af, D, ag, E, ah, ai, r int64
	var aj, ak, al, be int64
	_, _, _, _, _, _ = ao, aw, az, aH, aP, aS
	b = l0
	F = l1 + l2<<3
	G = F + 168
	if uint32(G) < 8193 {
		goto h
	}
	am = m.G0
	g = am - 32
	m.G0 = g
	i = G
e:
	an = *(*int32)(unsafe.Add(a, _consts[2]))
	if an != 0 {
		goto i
	}
	Fn2542(m)
	a = m.M
	goto e
b:
	if c < 1 {
		goto a
	}
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[2]))
	if aU == aT {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, _consts[77]))
	x = int32(uint32(c) >> 13)
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV+x))))
	switch aW + -1 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
a:
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	T = a4 + c
	*(*int32)(unsafe.Add(a, uint32(T)+116)) = c
	return T
h:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(F+175)>>3))+uint32(_consts[56]))))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(K<<1)+uint32(_consts[16]))))
	u = K * 12
	e = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[17])))
	aA = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[18])))
	if uint32(aA) <= uint32(e) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[17]))) = e + n
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[19]))
	if b == 250 {
		goto m
	}
	L = aB
n:
	if uint32(b) < 196 {
		goto o
	}
	N = L
p:
	if b != 0 {
		goto q
	}
	O = -2
r:
	*(*uint8)(unsafe.Add(a, uint32(aC+int32(uint32(e)>>4)))) = uint8(O)
	if b != 0 {
		c = e
		goto b
	}
	if n == 0 {
		c = e
		goto b
	}
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, aE+e, aD, n)
	c = e
	goto b
s:
	c = l
	goto b
t:
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = ax
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	a9 = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(a9) >> 20)
	ay = *(*int32)(unsafe.Add(a, _consts[59]))
	az = Fn2512(m, ay, 33561962, g)
	a = m.M
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = g + 32
	goto s
u:
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[17]))) = d + k
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[19]))
	if b == 250 {
		goto v
	}
	H = as
w:
	if uint32(b) < 196 {
		goto x
	}
	I = H
y:
	if b != 0 {
		goto z
	}
	J = -2
A:
	*(*uint8)(unsafe.Add(a, uint32(at+int32(uint32(d)>>4)))) = uint8(J)
	if b != 0 {
		l = d
		goto c
	}
	if k == 0 {
		l = d
		goto c
	}
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, av+d, au, k)
	l = d
	goto c
i:
	ao = 0
	a5 = *(*int64)(unsafe.Add(a, _consts[60]))
	a6 = *(*int64)(unsafe.Add(a, _consts[61]))
	U = a5 + a6
	z = int64(*(*uint32)(unsafe.Add(a, _consts[62])))
	a7 = *(*int64)(unsafe.Add(a, _consts[63]))
	if a7 < 51 {
		B = z
		goto B
	}
	a8 = *(*int64)(unsafe.Add(a, _consts[64]))
	V = a8 << 1
	W = 134217728
	if V < W {
		goto C
	}
	A = W
D:
	if z < A {
		goto E
	}
	X = z
F:
	B = X
B:
	Y = 134217728
	Z = int64(*(*uint32)(unsafe.Add(a, _consts[57])))
	if uint64(Z) < uint64(Y) {
		goto G
	}
	q = 0
H:
	aa = 1048576
	if uint64(aa) < uint64(q) {
		goto I
	}
	ab = aa
J:
	if uint64(q) < uint64(B) {
		goto K
	}
	ac = B
L:
	if U < ac {
		goto M
	}
	*(*int64)(unsafe.Add(a, _consts[60])) = 0
	Fn2561(m, U)
	a = m.M
M:
	if uint32(i) < 8193 {
		goto N
	}
	ap = Fn2562(m, i, b)
	a = m.M
	l = ap
	goto c
C:
	A = V
	goto D
E:
	X = A
	goto F
G:
	q = int64(uint64(Y-Z) >> 2)
	goto H
I:
	ab = q
	goto J
K:
	ac = ab
	goto L
N:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[56]))))
	aq = Fn2560(m, s)
	a = m.M
	if aq == 0 {
		goto t
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[16]))))
	t = s * 12
	d = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[17])))
	ar = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[18])))
	if uint32(ar) <= uint32(d) {
		i = k
		goto e
	}
	goto u
v:
	H = b
	goto w
x:
	I = b
	goto y
z:
	J = I
	goto A
l:
	aF = m.G0
	h = aF - 32
	m.G0 = h
	j = n
f:
	aG = *(*int32)(unsafe.Add(a, _consts[2]))
	if aG != 0 {
		goto O
	}
	Fn2542(m)
	a = m.M
	goto f
m:
	L = b
	goto n
o:
	N = b
	goto p
q:
	O = N
	goto r
P:
	c = p
	goto b
Q:
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = aQ
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	be = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(be) >> 20)
	aR = *(*int32)(unsafe.Add(a, _consts[59]))
	aS = Fn2512(m, aR, 33561962, h)
	a = m.M
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = h + 32
	goto P
R:
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[17]))) = f + o
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[19]))
	if b == 250 {
		goto S
	}
	P = aL
T:
	if uint32(b) < 196 {
		goto U
	}
	Q = P
V:
	if b != 0 {
		goto W
	}
	R = -2
X:
	*(*uint8)(unsafe.Add(a, uint32(aM+int32(uint32(f)>>4)))) = uint8(R)
	if b != 0 {
		p = f
		goto d
	}
	if o == 0 {
		p = f
		goto d
	}
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, aO+f, aN, o)
	p = f
	goto d
O:
	aH = 0
	ba = *(*int64)(unsafe.Add(a, _consts[60]))
	bb = *(*int64)(unsafe.Add(a, _consts[61]))
	ad = ba + bb
	C = int64(*(*uint32)(unsafe.Add(a, _consts[62])))
	bc = *(*int64)(unsafe.Add(a, _consts[63]))
	if bc < 51 {
		E = C
		goto Y
	}
	bd = *(*int64)(unsafe.Add(a, _consts[64]))
	ae = bd << 1
	af = 134217728
	if ae < af {
		goto Z
	}
	D = af
aa:
	if C < D {
		goto ab
	}
	ag = C
ac:
	E = ag
Y:
	ah = 134217728
	ai = int64(*(*uint32)(unsafe.Add(a, _consts[57])))
	if uint64(ai) < uint64(ah) {
		goto ad
	}
	r = 0
ae:
	aj = 1048576
	if uint64(aj) < uint64(r) {
		goto af
	}
	ak = aj
ag:
	if uint64(r) < uint64(E) {
		goto ah
	}
	al = E
ai:
	if ad < al {
		goto aj
	}
	*(*int64)(unsafe.Add(a, _consts[60])) = 0
	Fn2561(m, ad)
	a = m.M
aj:
	if uint32(j) < 8193 {
		goto ak
	}
	aI = Fn2562(m, j, b)
	a = m.M
	p = aI
	goto d
Z:
	D = ae
	goto aa
ab:
	ag = D
	goto ac
ad:
	r = int64(uint64(ah-ai) >> 2)
	goto ae
af:
	ak = r
	goto ag
ah:
	al = ak
	goto ai
ak:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+7)>>3))+uint32(_consts[56]))))
	aJ = Fn2560(m, v)
	a = m.M
	if aJ == 0 {
		goto Q
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[16]))))
	w = v * 12
	f = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[17])))
	aK = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[18])))
	if uint32(aK) <= uint32(f) {
		j = o
		goto f
	}
	goto R
S:
	P = b
	goto T
U:
	Q = b
	goto V
W:
	R = Q
	goto X
g:
	a3 = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*uint8)(unsafe.Add(a, uint32(a3+int32(uint32(c)>>4)))) = uint8(b)
	goto a
k:
	if c&8191 != 0 {
		goto a
	}
	goto g
j:
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[82]))
	y = aY + x*12
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	if aZ&8 == aX {
		S = x
		goto al
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	S = a0
al:
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	a2 = base.I32_rem_u_s(c-S<<13, a1)
	if a2 == 0 {
		goto g
	}
	goto a
	goto a
}
func Fn2666(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, z, A, B, c, h, C, D, E, F, G, i, j, H, I, J int32
	var k, l, K, L, N, n, o, O, P, Q, p, q, d, R, S, T int32
	var e, U, f, r, s, V, W, X int32
	var b float64
	var t, u, v, w, x, g int64
	_, _ = Q, V
	y = l2
	z = *(*int32)(unsafe.Add(a, _consts[159]))
	if uint32(l0) < uint32(z) {
		goto d
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[160]))
	c = l0<<1 + 1024
	h = 3
	C = Fn933(m, B, c<<(uint(h)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[160])) = C
	D = *(*int32)(unsafe.Add(a, _consts[161]))
	E = Fn933(m, D, c)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[161])) = E
	F = *(*int32)(unsafe.Add(a, _consts[162]))
	G = Fn933(m, F, c<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[162])) = G
	i = *(*int32)(unsafe.Add(a, _consts[159]))
	j = (c - i) << (uint(h) % 32)
	if j == A {
		goto e
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[160]))
	base.MemoryFill(m, I+i<<3, H, j)
e:
	J = 0
	k = *(*int32)(unsafe.Add(a, _consts[159]))
	l = c - k
	if l == J {
		goto f
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[161]))
	base.MemoryFill(m, L+k, K, l)
f:
	N = 0
	n = *(*int32)(unsafe.Add(a, _consts[159]))
	o = (c - n) << 2
	if o == N {
		goto g
	}
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[162]))
	base.MemoryFill(m, P+n<<2, O, o)
g:
	*(*int32)(unsafe.Add(a, _consts[159])) = c
d:
	b = *(*float64)(unsafe.Add(a, uint32(l1)))
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	u = t + -1
	if 3 < uint64(u) {
		goto a
	}
	switch base.I32_wrap_i64(u) {
	default:
	case 1, 2:
		goto a
	case 3:
		goto h
	}
	v = base.I64_reinterpret_f64(b)
	if 18444492273895866367 < uint64(v) {
		goto i
	}
	w = v
j:
	g = w
b:
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*int64)(unsafe.Add(a, uint32(W+l0<<3))) = g
	X = *(*int32)(unsafe.Add(a, _consts[161]))
	*(*uint8)(unsafe.Add(a, uint32(X+l0))) = uint8(y)
	return
a:
	g = t<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(b)) | -2251799813685248
	goto b
h:
	if base.F64_ge(b, float64(0)) == 0 {
		goto k
	}
	if base.F64_lt(b, float64(4.294967296e+09)) != 0 {
		goto a
	}
k:
	if base.F64_ge(b, float64(2.251799813685248e+15)) == 0 {
		goto c
	}
	if base.F64_lt(b, float64(2.251804108652544e+15)) == 0 {
		goto c
	}
	s = base.I32_trunc_sat_f64_u(base.F64_add(b, float64(-2.251799813685248e+15)))
l:
	g = base.I64_extend_i32_u(s) | -2212217395085312
	goto b
i:
	w = 9221120237041090560
	goto j
c:
	Q = 0
	p = 4
	q = int32(*(*uint16)(unsafe.Add(a, _consts[16])))
	d = *(*int32)(unsafe.Add(a, _consts[17]))
	R = *(*int32)(unsafe.Add(a, _consts[18]))
	if uint32(R) <= uint32(d) {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = d + q
	S = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*uint8)(unsafe.Add(a, uint32(S+int32(uint32(d)>>4)))) = uint8(p)
	e = d
n:
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	f = e + U
	x = base.I64_trunc_sat_f64_u(base.F64_abs(b))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(f))) = base.F64_lt(b, float64(0))
	if uint64(x) < 4294967296 {
		goto o
	}
	r = 2
p:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = r
	s = e
	goto l
m:
	T = Fn2540(m, q, p)
	a = m.M
	e = T
	goto n
o:
	r = 1
	goto p
}
func Fn2671(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, w, x, d, h, i, j, k, y, l, n, c, z, A, B, e int32
	var C, f, o, p, D int32
	var b float64
	var q, r, s, t, u, g int64
	_ = y
	v = *(*int32)(unsafe.Add(a, _consts[163]))
	if uint32(l0) < uint32(v) {
		goto d
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[164]))
	d = l0<<1 + 64
	h = 3
	i = Fn933(m, x, d<<(uint(h)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[164])) = i
	j = *(*int32)(unsafe.Add(a, _consts[163]))
	k = (d - j) << (uint(h) % 32)
	if k == w {
		goto e
	}
	base.MemoryFill(m, i+j<<3, int32(0), k)
e:
	*(*int32)(unsafe.Add(a, _consts[163])) = d
d:
	b = *(*float64)(unsafe.Add(a, uint32(l1)))
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	r = q + -1
	if 3 < uint64(r) {
		goto a
	}
	switch base.I32_wrap_i64(r) {
	default:
	case 1, 2:
		goto a
	case 3:
		goto f
	}
	s = base.I64_reinterpret_f64(b)
	if 18444492273895866367 < uint64(s) {
		goto g
	}
	t = s
h:
	g = t
b:
	D = *(*int32)(unsafe.Add(a, _consts[164]))
	*(*int64)(unsafe.Add(a, uint32(D+l0<<3))) = g
	return
a:
	g = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(b)) | -2251799813685248
	goto b
f:
	if base.F64_ge(b, float64(0)) == 0 {
		goto i
	}
	if base.F64_lt(b, float64(4.294967296e+09)) != 0 {
		goto a
	}
i:
	if base.F64_ge(b, float64(2.251799813685248e+15)) == 0 {
		goto c
	}
	if base.F64_lt(b, float64(2.251804108652544e+15)) == 0 {
		goto c
	}
	p = base.I32_trunc_sat_f64_u(base.F64_add(b, float64(-2.251799813685248e+15)))
j:
	g = base.I64_extend_i32_u(p) | -2212217395085312
	goto b
g:
	t = 9221120237041090560
	goto h
c:
	y = 0
	l = 4
	n = int32(*(*uint16)(unsafe.Add(a, _consts[16])))
	c = *(*int32)(unsafe.Add(a, _consts[17]))
	z = *(*int32)(unsafe.Add(a, _consts[18]))
	if uint32(z) <= uint32(c) {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = c + n
	A = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*uint8)(unsafe.Add(a, uint32(A+int32(uint32(c)>>4)))) = uint8(l)
	e = c
l:
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	f = e + C
	u = base.I64_trunc_sat_f64_u(base.F64_abs(b))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(f))) = base.F64_lt(b, float64(0))
	if uint64(u) < 4294967296 {
		goto m
	}
	o = 2
n:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	p = e
	goto j
k:
	B = Fn2540(m, n, l)
	a = m.M
	e = B
	goto l
m:
	o = 1
	goto n
}
func Fn2676(m *base.Module, l0 float64, l1 int32) float64 {
	var a, c, f, g, h, i int64
	var b, j, k, d, l, n, o int32
	var e float64
	if base.F64_ne(l0, l0) != 0 {
		e = l0
		goto a
	}
	a = base.I64_reinterpret_f64(l0)
	if 9218868437227405312 <= uint64(a&9223372036854775807) {
		e = l0
		goto a
	}
	c = a & int64(-9223372036854775807-1)
	f = a << 1
	g = int64(uint64(f) >> 53)
	if g == 0 {
		goto b
	}
	b = base.I32_wrap_i64(g)
c:
	if l1 < 0 {
		goto d
	}
	if l1 <= 2046-b {
		goto e
	}
	return base.F64_copysign(math.Float64frombits(uint64(0x7ff0000000000000)), l0)
f:
	return base.F64_reinterpret_i64(a - base.I64_extend_i32_u(d)<<52)
a:
	return e
b:
	b = 11 - base.I32_wrap_i64(base.I64_clz(f))
	goto c
d:
	k = 0
	d = k - l1
	if k-b < l1 {
		goto f
	}
	if -52-b <= l1 {
		goto g
	}
	return base.F64_reinterpret_i64(c)
e:
	j = b + l1
	if !(0 < j) {
		return base.F64_reinterpret_i64(a<<(uint(base.I64_extend_i32_u(l1))%64) | c)
	}
	if !(0 < b) {
		return base.F64_reinterpret_i64(a<<(uint(base.I64_extend_i32_u(1-b))%64)&4503599627370495 | base.I64_extend_i32_u(j)<<52 | c)
	}
	return base.F64_reinterpret_i64(base.I64_extend_i32_u(l1)<<52 + a)
g:
	if 0 < b {
		goto h
	}
	h = 0
i:
	l = 1 - (l1 + b)
	if d < l {
		goto j
	}
	n = l
k:
	o = n + -1
	i = 1
	e = base.F64_copysign(base.F64_reinterpret_i64(int64(uint64(int64(uint64(h|a&4503599627370495)>>(uint(base.I64_extend_i32_u(o))%64))+i)>>(uint(i)%64))&(base.I64_extend_i32_u(base.B2i32(base.I64_ctz(a) == base.I64_extend_i32_u(o&63)))^-1)), l0)
	goto a
h:
	h = 4503599627370496
	goto i
j:
	n = d
	goto k
}
func Fn2687(m *base.Module, l0 float64) float64 {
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
	F = *(*float64)(unsafe.Add(G, uint32(k<<3)+uint32(_consts[165])))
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
