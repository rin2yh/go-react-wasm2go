package p319

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p318"
	"math"
	"unsafe"
)

func Fn123(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var g, a, h, i, j, k, l, n, o, d int32
	var c, p, q, e, f, r, s, t, u, v, w, x, y, z, A int64
	var B float64
	g = m.G0
	a = g - 2224
	m.G0 = a
	if 33030144 <= uint32(a+176) {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, _consts[0]))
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
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	p = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = p
	q = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = q
	Fn10157(m, a+160, a+80, 96504, 3763752)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = e
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = f
	r = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = s
	Fn8774(m, a+112, a+64, a+48)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	B = *(*float64)(unsafe.Add(b, uint32(a)+112))
	if base.F64_eq(B, float64(0)) != 0 {
		goto c
	}
	t = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = u
	Fn10157(m, a+144, a+16, 96504, 3763824)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = w
	Fn10157(m, a+128, a, 6328, 3763896)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = a + 128
d:
	z = *(*int64)(unsafe.Add(b, uint32(d)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(b, uint32(d)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = A
	m.G0 = a + 2224
	return
a:
	return
c:
	x = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = x
	y = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = y
	Fn10157(m, a+144, a+32, 96504, 3763968)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = a + 144
	goto d
}
func Fn132(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var h, b, i, j, d, c, k, e, l, n, o int32
	var p, q float64
	var f, r, g, s, t, u, v, w, x, y, z, A, B, C, D, E int64
	var F, G int64
	h = m.G0
	b = h - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+192)) < 131073 {
		goto b
	}
	Fn8678(m, b+192)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	c = d + l1
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	e = d + k
	p = *(*float64)(unsafe.Add(a, uint32(e)+216))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = p
	f = int64(*(*uint8)(unsafe.Add(a, uint32(e)+224)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	r = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	Fn10157(m, b+160, b+112, 468184, 4217136)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	q = *(*float64)(unsafe.Add(a, uint32(c)+8))
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	s = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = q
	u = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	Fn9933(m, b+128, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto c
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2240
	return
a:
	return
c:
	F = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	goto d
}
func Fn156(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, e, c, n, o, p int32
	var d float64
	var f, g, h, q, r, i int64
	_, _ = n, o
	j = m.G0
	b = j - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+48)) < 131073 {
		goto d
	}
	Fn8678(m, b+48)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto f
	}
d:
	d = *(*float64)(unsafe.Add(a, uint32(l1)))
	f = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if f != 1 {
		goto g
	}
	if base.F64_eq(d, float64(0)) != 0 {
		goto e
	}
	if base.F64_eq(d, float64(1)) != 0 {
		goto a
	}
	if base.F64_eq(d, float64(2)) != 0 {
		goto a
	}
	if base.F64_ne(d, float64(4)) != 0 {
		goto b
	}
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4695981520479846400
c:
	m.G0 = b + 2096
	return
f:
	return
i:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	goto c
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4695981108162985984
	goto c
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4695980902004555776
	goto c
b:
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	h = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	p = Fn10154(m, b+16, b)
	a = m.M
	if p == 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4695981864077230080
	goto c
g:
	e = base.I32_trunc_sat_f64_u(d)
	c = base.I32_wrap_i64(f)
	n = base.B2i32(c != 1)
	if c != 1 {
		goto j
	}
	if e == 0 {
		goto e
	}
j:
	if c != 1 {
		goto k
	}
	if e == 1 {
		goto a
	}
k:
	o = base.B2i32(c != 1)
	if c != 1 {
		goto l
	}
	if e == 2 {
		goto a
	}
l:
	if c != 1 {
		goto b
	}
	if e == 4 {
		goto h
	}
	goto b
	goto b
}
func Fn440(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var j, a, k, l, e, d, n, o, f, p, q, r int32
	var s, t float64
	var g, u, h, i, v, c, w, x, y, z, A, B, C, D, E, F int64
	var G, H int64
	j = m.G0
	a = j - 2304
	m.G0 = a
	if 33030144 <= uint32(a+256) {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(k-(a+256)) < 131073 {
		goto b
	}
	Fn8678(m, a+256)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(b, _consts[1]))
	d = e + l1
	s = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+240)) = s
	g = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = g
	u = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = u
	Fn10157(m, a+224, a+128, 721656, 5826480)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = h
	i = 1
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = i
	o = *(*int32)(unsafe.Add(b, uint32(d)))
	f = e + o
	v = int64(*(*uint8)(unsafe.Add(b, uint32(f)+3584)))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = v
	t = *(*float64)(unsafe.Add(b, uint32(f)+3576))
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = i
	Fn9064(m, a+192, a+112)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	w = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = z
	A = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = A
	B = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = B
	Fn9876(m, a+176, a+96, a+80, a+64, a+48)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a))) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = H
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	r = m.ExcPending
	if r == 0 {
		m.G0 = a + 2304
		return
	}
a:
	return
}
func Fn466(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var g, a, h, i, j, k, l, n, o, d int32
	var c, p, q, e, f, r, s, t, u, v, w, x, y, z, A int64
	var B float64
	g = m.G0
	a = g - 2224
	m.G0 = a
	if 33030144 <= uint32(a+176) {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, _consts[0]))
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
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	p = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = p
	q = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = q
	Fn10157(m, a+160, a+80, 96504, 3744168)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = e
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = f
	r = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = s
	Fn8774(m, a+112, a+64, a+48)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	B = *(*float64)(unsafe.Add(b, uint32(a)+112))
	if base.F64_eq(B, float64(0)) != 0 {
		goto c
	}
	t = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = u
	Fn10157(m, a+144, a+16, 96504, 3744240)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = w
	Fn10157(m, a+128, a, 6328, 3744312)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = a + 128
d:
	z = *(*int64)(unsafe.Add(b, uint32(d)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(b, uint32(d)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = A
	m.G0 = a + 2224
	return
a:
	return
c:
	x = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = x
	y = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = y
	Fn10157(m, a+144, a+32, 96504, 3744384)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = a + 144
	goto d
}
func Fn485(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, e, o, p, c, d, q, r, s int32
	var t, u, f, v, w, x, g, h, y, z, i, j, A, B int64
	k = m.G0
	b = k - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(l-(b+192)) < 131073 {
		goto b
	}
	Fn8678(m, b+192)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	Fn9120(m, b+176, 2)
	a = m.M
	e = 0
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	p = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	c = Fn10049(m, p, 72)
	a = m.M
	d = o + c
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	Fn10109(m, c, e, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(c)
	f = 72
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	v = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	Fn9309(m, l0, b+80, b+64)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	h = 4692369418624172032
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = h
	y = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	Fn8736(m, b+128, b+48, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = 4692369143746265088
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	A = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	*(*int64)(unsafe.Add(a, uint32(b))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	Fn8736(m, b+128, b+16, b)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		m.G0 = b + 2240
		return
	}
a:
	return
}
func Fn516(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var h, a, i, j, k, e, l, n, o int32
	var p float64
	var f, q, c, d, g, r, s, t, u, v, w, x, y, z, A int64
	h = m.G0
	a = h - 2272
	m.G0 = a
	if 33030144 <= uint32(a+224) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[0]))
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
	k = *(*int32)(unsafe.Add(b, _consts[1]))
	e = k + l1
	p = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = p
	f = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = f
	q = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = q
	Fn10157(m, a+192, a+112, 6328, 2904576)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = c
	d = 2
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	g = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	r = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = s
	t = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	u = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = g
	Fn9933(m, a+176, a+96, a+80, a+64, a+48, a+32)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if o == 0 {
		goto c
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = x
	y = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = y
	Fn10004(m, l0, a+16, a)
	b = m.M
d:
	m.G0 = a + 2272
	return
a:
	return
c:
	z = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(l0))) = A
	goto d
}
func Fn529(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, b, n, o, d, f, e, c, g, p, q, r int32
	var s, t, h, u, v, w, i, j, x, y, z, A, k int64
	var B, C, D float64
	l = m.G0
	b = l - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(n-(b+160)) < 131073 {
		goto a
	}
	Fn8678(m, b+160)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	f = d + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = s
	B = *(*float64)(unsafe.Add(a, uint32(f)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = B
	C = *(*float64)(unsafe.Add(a, uint32(l3)))
	t = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	e = 2
	Fn9120(m, b+128, e)
	a = m.M
	D = *(*float64)(unsafe.Add(a, uint32(b)+128))
	c = d + base.I32_trunc_sat_f64_u(D)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(e)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = C
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(e)
	g = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[3])))
	if g != 0 {
		goto c
	}
	p = Fn10115(m, 441856)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(p)
	h = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	u = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	Fn9394(m, b+96, b+64, 2261040, b+48)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
d:
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	j = 4681419794640011264
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	z = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	Fn9304(m, b+96, b+32, b+16, b)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		k = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
		*(*int64)(unsafe.Add(a, uint32(l0))) = k
		m.G0 = b + 2208
		return
	}
b:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(g)
	goto d
}
func Fn666(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, n, o, c, p, q, r int32
	var s, f, g, t float64
	var d, h, u, v, w, i, x, y, j, e, z, A, B, C, D int64
	k = m.G0
	b = k - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(l-(b+192)) < 131073 {
		goto c
	}
	Fn8678(m, b+192)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
c:
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	c = o + l1
	s = *(*float64)(unsafe.Add(a, uint32(c)+680))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = s
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+688)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	Fn9870(m, l0, b+96, b+80, b+64)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	i = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 1 < uint64(i+-1) {
		goto e
	}
	f = *(*float64)(unsafe.Add(a, uint32(l0)))
	g = float64(0)
	if base.F64_gt(f, g)|base.F64_lt(f, g) != 1 {
		goto a
	}
d:
	m.G0 = b + 2240
	return
b:
	return
a:
	t = *(*float64)(unsafe.Add(a, uint32(c)+696))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = t
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+704)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	z = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn9870(m, b+128, b+32, b+16, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	goto d
e:
	if i == 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	q = Fn10003(m, b+48)
	a = m.M
	if q != 0 {
		goto d
	}
	goto a
	goto a
}
func Fn737(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var j, a, k, l, e, d, n, o, f, p, q, r int32
	var s, t float64
	var g, u, h, i, v, c, w, x, y, z, A, B, C, D, E, F int64
	var G, H int64
	j = m.G0
	a = j - 2304
	m.G0 = a
	if 33030144 <= uint32(a+256) {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(k-(a+256)) < 131073 {
		goto b
	}
	Fn8678(m, a+256)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(b, _consts[1]))
	d = e + l1
	s = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+240)) = s
	g = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = g
	u = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = u
	Fn10157(m, a+224, a+128, 721656, 5826624)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = h
	i = 1
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = i
	o = *(*int32)(unsafe.Add(b, uint32(d)))
	f = e + o
	v = int64(*(*uint8)(unsafe.Add(b, uint32(f)+4000)))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = v
	t = *(*float64)(unsafe.Add(b, uint32(f)+3992))
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = i
	Fn9064(m, a+192, a+112)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	w = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = z
	A = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = A
	B = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = B
	Fn9876(m, a+176, a+96, a+80, a+64, a+48)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a))) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = H
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	r = m.ExcPending
	if r == 0 {
		m.G0 = a + 2304
		return
	}
a:
	return
}
func Fn1170(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, p, g, c, d, q, e, f, r, h, i, j, s, t int32
	var u, v int32
	var k, w, x, y, z, l, A, B, C, D, E, F, G int64
	var H, I float64
	n = m.G0
	b = n - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(o-(b+96)) < 131073 {
		goto c
	}
	Fn8678(m, b+96)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	H = *(*float64)(unsafe.Add(a, uint32(l1)))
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
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[4])))
	if int32(uint32(f)>>16) != e {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + r
	i = f & 65535
	j = i << 3
	x = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	I = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = I
h:
	l = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	A = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	switch base.I32_wrap_i64(l) + -11 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	Fn10157(m, l0, b, 293344, 5916624)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	m.G0 = b + 2144
	return
a:
	return
e:
	d = base.I32_trunc_sat_f64_u(H)
	goto f
d:
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	Fn9162(m, b+64, b+48, 592120, 5916552)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto h
i:
	D = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	Fn8796(m, l0, b+32)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
j:
	B = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	Fn8760(m, l0, b+16)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1429(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, b, q, r, s, c, h, t, d, u, e, g, v, i, j, k int32
	var w, x int32
	var y, z, A float64
	var l, B, C, D, E, F, n, o, f, G, H int64
	p = m.G0
	b = p - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(q-(b+160)) < 131073 {
		goto b
	}
	Fn8678(m, b+160)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	s = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	h = c + l1
	y = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = y
	l = int64(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	B = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	Fn10157(m, b+128, b+64, 440376, 3772896)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	z = *(*float64)(unsafe.Add(a, uint32(l2)))
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if C == 7 {
		goto e
	}
	d = 0
f:
	if d == 0 {
		e = s
		goto g
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = u
g:
	if e == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[5])))
	if int32(uint32(g)>>16) != e {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	i = c + v
	j = g & 65535
	k = j << 3
	D = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	A = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = A
d:
	n = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = o
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	G = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		m.G0 = b + 2208
		return
	}
a:
	return
e:
	d = base.I32_trunc_sat_f64_u(z)
	goto f
c:
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	Fn9162(m, b+96, b+48, 440760, 3772968)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1591(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var j, a, k, l, n, o, p, f, c, g, q, r, d int32
	var s, t, u, v, h, w, x, y, z, A, B, C, D int64
	var e, i float64
	j = m.G0
	a = j - 2192
	m.G0 = a
	if 33030144 <= uint32(a+128) {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(k-(a+128)) < 131073 {
		goto c
	}
	Fn8678(m, a+128)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
c:
	s = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = s
	t = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = t
	Fn10157(m, a+112, a+80, 183536, 5052768)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = v
	Fn10157(m, a+96, a+64, 111736, 5052840)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, _consts[1]))
	f = p + l1
	e = *(*float64)(unsafe.Add(b, uint32(f)+8))
	c = int32(*(*uint8)(unsafe.Add(b, uint32(f)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = base.I64_extend_i32_u(c)
	*(*float64)(unsafe.Add(b, uint32(a)+2176)) = e
	i = *(*float64)(unsafe.Add(b, uint32(a)+96))
	h = *(*int64)(unsafe.Add(b, uint32(a)+104))
	if h != 1 {
		goto d
	}
	d = base.B2i32(c == 1) & base.F64_eq(i, e)
a:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_convert_i32_s(d)
	m.G0 = a + 2192
	return
b:
	return
d:
	g = base.I32_wrap_i64(h)
	if g&-129 != 67 {
		goto e
	}
	if c&127 == 67 {
		w = *(*int64)(unsafe.Add(b, uint32(a)+104))
		*(*int64)(unsafe.Add(b, uint32(a)+24)) = w
		x = *(*int64)(unsafe.Add(b, uint32(a)+96))
		*(*int64)(unsafe.Add(b, uint32(a)+16)) = x
		y = *(*int64)(unsafe.Add(b, uint32(a)+2176))
		*(*int64)(unsafe.Add(b, uint32(a))) = y
		z = *(*int64)(unsafe.Add(b, uint32(a)+2184))
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = z
		q = Fn10130(m, a+16, a)
		b = m.M
		d = q
		goto a
	}
e:
	if g != c {
		d = 0
		goto a
	}
	if c == 4 {
		A = *(*int64)(unsafe.Add(b, uint32(a)+104))
		*(*int64)(unsafe.Add(b, uint32(a)+56)) = A
		B = *(*int64)(unsafe.Add(b, uint32(a)+96))
		*(*int64)(unsafe.Add(b, uint32(a)+48)) = B
		C = *(*int64)(unsafe.Add(b, uint32(a)+2176))
		*(*int64)(unsafe.Add(b, uint32(a)+32)) = C
		D = *(*int64)(unsafe.Add(b, uint32(a)+2184))
		*(*int64)(unsafe.Add(b, uint32(a)+40)) = D
		r = Fn10146(m, a+48, a+32)
		b = m.M
		d = base.B2i32(r == 0)
		goto a
	}
	d = base.B2i32(base.I32_trunc_sat_f64_u(i) == base.I32_trunc_sat_f64_u(e))
	goto a
}
func Fn1658(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, s, g, c, d, t, e, f, u, h, i, j, v, w int32
	var x int32
	var y, z float64
	var A, B, C, D, k, l, n, o, E, F, G, H, p int64
	q = m.G0
	b = q - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(r-(b+112)) < 131073 {
		goto b
	}
	Fn8678(m, b+112)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	y = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if A == 7 {
		goto d
	}
	d = g
e:
	if d == 0 {
		e = g
		goto f
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = t
f:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[6])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + u
	i = f & 65535
	j = i << 3
	B = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	z = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = z
g:
	k = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	n = 4634063279075885056
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	Fn9870(m, b+80, b+32, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if x == 0 {
		goto h
	}
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
i:
	m.G0 = b + 2160
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(y)
	goto e
c:
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	Fn9162(m, b+80, b+48, 444056, 3905952)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto g
h:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	goto i
}
func Fn1666(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, c, k, l, n int32
	var o, p float64
	var d, q, f, r, s, t, e, u, v, w, x, y, z, A, B, C int64
	var D int64
	g = m.G0
	b = g - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-(b+224)) < 131073 {
		goto b
	}
	Fn8678(m, b+224)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	c = j + l1
	o = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = o
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	p = *(*float64)(unsafe.Add(a, uint32(c)+24))
	q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	r = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	Fn9870(m, b+176, b+112, b+96, b+80)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	u = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	Fn9870(m, b+160, b+64, b+48, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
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
	m.G0 = b + 2272
	return
a:
	return
c:
	C = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	goto d
}
func Fn1695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, b, l, n, o, d, e, p, q, r, s int32
	var f, g, c, h, i, t, u, v, w, x, y, j int64
	var z, A float64
	k = m.G0
	b = k - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(l-(b+176)) < 131073 {
		goto b
	}
	Fn8678(m, b+176)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	f = 4680779329116831744
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	g = 6
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	h = 7
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	d = o + l1
	z = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = z
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = base.I64_extend_i32_u(e) & 255
	Fn9127(m, b+144, b+64, b+48, b+32)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+144))
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = A
	i = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(i)
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto c
	}
	Fn10056(m, l1)
	a = m.M
c:
	if e&255 == 0 {
		goto d
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn9166(m, b+80, b+16, 430584, b, 3699960, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto e
	}
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
f:
	m.G0 = b + 2224
	return
a:
	return
d:
	Fn10017(m, 42, 96824)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	goto f
}
func Fn2013(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var h, c, i, j, d, e, b, k, f, l, n int32
	var o, p, q, r, s, t, u, v float64
	var w, x, y, z, A, B, C, g, D, E, F int64
	h = m.G0
	c = h - 2112
	m.G0 = c
	if 33030144 <= uint32(c+64) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(c+64)) < 131073 {
		goto a
	}
	Fn8678(m, c+64)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	o = *(*float64)(unsafe.Add(a, uint32(l7)))
	p = *(*float64)(unsafe.Add(a, uint32(l6)))
	q = *(*float64)(unsafe.Add(a, uint32(l5)))
	r = *(*float64)(unsafe.Add(a, uint32(l4)))
	s = *(*float64)(unsafe.Add(a, uint32(l3)))
	t = *(*float64)(unsafe.Add(a, uint32(l1)))
	u = *(*float64)(unsafe.Add(a, uint32(l2)))
	w = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	x = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	C = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	d = 8
	Fn9120(m, l0, d)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*float64)(unsafe.Add(a, uint32(l0)))
	b = e + base.I32_trunc_sat_f64_u(v)
	*(*uint8)(unsafe.Add(a, uint32(b)+22)) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(z)
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(b)+21)) = uint8(w)
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(k)
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+40)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+56)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 4619567317775286272
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(d)
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[7])))
	if f != 0 {
		goto c
	}
	l = Fn10115(m, 437096)
	a = m.M
	g = 72
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = g
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = base.F64_convert_i32_u(l)
	D = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c))) = F
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
	Fn9394(m, c+32, c+16, 2257224, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
d:
	m.G0 = c + 2112
	return
b:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(f)
	goto d
}
func Fn2104(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var o, b, p, q, g, c, d, r, e, f, s, h, i, j, t, u int32
	var v, w float64
	var x, y, z, A, k, l, B, C, D, E, F, G, H, I, n int64
	o = m.G0
	b = o - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(p-(b+128)) < 131073 {
		goto a
	}
	Fn8678(m, b+128)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
a:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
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
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[8])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + s
	i = f & 65535
	j = i << 3
	y = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = y
	w = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = w
d:
	k = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	Fn9933(m, b+96, b+64, b+48, b+32, b+16, b)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		n = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
		*(*int64)(unsafe.Add(a, uint32(l0))) = n
		m.G0 = b + 2176
		return
	}
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(v)
	goto f
c:
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	Fn9162(m, b+96, b+80, 871976, 6089640)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn2123(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, b, q, r, s, c, h, t, d, u, e, g, v, i, j, k int32
	var w, x int32
	var y, z, A float64
	var l, B, C, D, E, F, n, o, f, G, H int64
	p = m.G0
	b = p - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(q-(b+160)) < 131073 {
		goto b
	}
	Fn8678(m, b+160)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	s = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	h = c + l1
	y = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = y
	l = int64(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	B = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	Fn10157(m, b+128, b+64, 440360, 3773040)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	z = *(*float64)(unsafe.Add(a, uint32(l2)))
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if C == 7 {
		goto e
	}
	d = 0
f:
	if d == 0 {
		e = s
		goto g
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = u
g:
	if e == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[9])))
	if int32(uint32(g)>>16) != e {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	i = c + v
	j = g & 65535
	k = j << 3
	D = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	A = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = A
d:
	n = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = o
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	G = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		m.G0 = b + 2208
		return
	}
a:
	return
e:
	d = base.I32_trunc_sat_f64_u(z)
	goto f
c:
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	Fn9162(m, b+96, b+48, 440760, 3773112)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn2220(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, p, g, c, d, q, e, f, r, h, i, j, s, t int32
	var u int32
	var k, v, w, x, y, z, A, B, C, D, E, F, G, H, I, l int64
	var J, K float64
	n = m.G0
	b = n - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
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
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = k
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	J = *(*float64)(unsafe.Add(a, uint32(l1)))
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if v == 7 {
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
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[10])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + r
	i = f & 65535
	j = i << 3
	w = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	K = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = K
d:
	z = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	Fn10157(m, b+96, b+48, 368, 3723648)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn9873(m, b+80, b+32, b+16, b)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		l = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
		*(*int64)(unsafe.Add(a, uint32(l0))) = l
		m.G0 = b + 2176
		return
	}
a:
	return
e:
	d = base.I32_trunc_sat_f64_u(J)
	goto f
c:
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	Fn9162(m, b+80, b+64, 318968, 3723576)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn2346(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var e, a, f, g, h, i, j, k, l, n, o, p, q int32
	var c, r, s, t, u, v, w, x, y, z, A, d, B, C, D, E int64
	var F float64
	e = m.G0
	a = e - 2240
	m.G0 = a
	if 33030144 <= uint32(a+192) {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(f-(a+192)) < 131073 {
		goto b
	}
	Fn8678(m, a+192)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(l0))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = c
	r = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = r
	s = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = s
	Fn9551(m, a+176, a+112)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = 0
	j = *(*int32)(unsafe.Add(b, _consts[11]))
	k = Fn10113(m, j+7581, l1)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = base.F64_convert_i32_u(k)
	l = *(*int32)(unsafe.Add(b, _consts[1]))
	F = *(*float64)(unsafe.Add(b, uint32(a)+176))
	n = *(*int32)(unsafe.Add(b, uint32(l+base.I32_trunc_sat_f64_u(F))+12))
	if n == i {
		goto d
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = u
	Fn10157(m, a+144, a+96, 269488, 5868672)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = A
	Fn9870(m, l0, a+80, a+64, a+48)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	m.G0 = a + 2240
	return
a:
	return
d:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = d
	B = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = E
	*(*int64)(unsafe.Add(b, uint32(a))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = d
	Fn9187(m, l0, a+32, a+16, a)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, e, f, n, c, o, g, p, q, r int32
	var s, t, u float64
	var h, d, v, w, i, x, y, z, A, B, C, D, E, F int64
	j = m.G0
	b = j - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+176)) < 131073 {
		goto b
	}
	Fn8678(m, b+176)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	f = e + l1
	s = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[12])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = s
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[13]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	Fn9881(m, b+144, b+80, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+144))
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	Fn9120(m, b+144, 2)
	a = m.M
	u = *(*float64)(unsafe.Add(a, uint32(b)+144))
	c = e + base.I32_trunc_sat_f64_u(u)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = t
	o = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[14])))
	if g != 0 {
		goto c
	}
	p = Fn10115(m, 758632)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(p)
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9394(m, b+96, b+48, 2505048, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto e
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2224
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(g)
	goto d
e:
	E = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto f
}
func Fn2550(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, g, h, i, j, k, l, n int32
	var c, d, o, p, q, r, s, t, u, v, w, e, x, y, z, A int64
	var B, C int64
	var D, E, F float64
	f = m.G0
	b = f - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(g-(b+144)) < 131073 {
		goto c
	}
	Fn8678(m, b+144)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	d = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if d == c {
		goto d
	}
	if d != 7 {
		goto f
	}
	D = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(D) == 0 {
		goto d
	}
f:
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	Fn10157(m, b+96, b+80, 437744, 3758856)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	E = *(*float64)(unsafe.Add(a, uint32(b)+96))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = E
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	Fn10157(m, b+112, b+64, 437760, 3758928)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	Fn9879(m, l0, b+48, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if e == 1 {
		goto g
	}
	if base.I32_wrap_i64(e) == 1 {
		goto b
	}
e:
	m.G0 = b + 2192
	return
a:
	return
d:
	Fn10017(m, 42, 96968)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	x = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	Fn9879(m, b+96, b+16, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	goto e
g:
	F = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.F64_ne(F, float64(-1)) != 0 {
		goto e
	}
	goto b
	goto b
}
func Fn2572(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, e, f, n, c, o, g, p, q, r int32
	var s, t, u float64
	var h, d, v, w, i, x, y, z, A, B, C, D, E, F int64
	j = m.G0
	b = j - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+176)) < 131073 {
		goto b
	}
	Fn8678(m, b+176)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	f = e + l1
	s = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[15])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = s
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[16]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	Fn9881(m, b+144, b+80, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+144))
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	Fn9120(m, b+144, 2)
	a = m.M
	u = *(*float64)(unsafe.Add(a, uint32(b)+144))
	c = e + base.I32_trunc_sat_f64_u(u)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = t
	o = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[17])))
	if g != 0 {
		goto c
	}
	p = Fn10115(m, 758656)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(p)
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9394(m, b+96, b+48, 2505120, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto e
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2224
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(g)
	goto d
e:
	E = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto f
}
func Fn2606(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var k, b, l, n, d, e, f, g, o, p, q int32
	var r, h, s, t, u, c, i, v, w, x, y, z, A, B, C, D int64
	var E, j float64
	k = m.G0
	b = k - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(l-(b+224)) < 131073 {
		goto b
	}
	Fn8678(m, b+224)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	d = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	f = e + l1
	r = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = r
	E = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = E
	g = Fn10106(m, d, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+g))) = d
	j = base.F64_convert_i32_u(g)
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = j
	h = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	s = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = u
	Fn9212(m, b+192, b+112, b+96)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = j
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	v = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	Fn9894(m, b+192, b+80, b+64, b+48, b+32)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q == 0 {
		goto c
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2272
	return
a:
	return
c:
	C = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	goto d
}
func Fn2628(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, e, f, n, c, o, g, p, q, r int32
	var s, t, u float64
	var h, d, v, w, i, x, y, z, A, B, C, D, E, F int64
	j = m.G0
	b = j - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+176)) < 131073 {
		goto b
	}
	Fn8678(m, b+176)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	f = e + l1
	s = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[18])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = s
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[19]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	Fn9881(m, b+144, b+80, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+144))
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	Fn9120(m, b+144, 2)
	a = m.M
	u = *(*float64)(unsafe.Add(a, uint32(b)+144))
	c = e + base.I32_trunc_sat_f64_u(u)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = t
	o = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[20])))
	if g != 0 {
		goto c
	}
	p = Fn10115(m, 758752)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(p)
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9394(m, b+96, b+48, 2505408, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto e
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2224
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(g)
	goto d
e:
	E = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto f
}
func Fn2661(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, f, e, n, g, o, p, q int32
	var c, r, d, h, s, t, u, i, v, w, x, y, z, A, B, C int64
	var D int64
	var E, F float64
	j = m.G0
	b = j - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+192)) < 131073 {
		goto b
	}
	Fn8678(m, b+192)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if r&4294967167 != 67 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	e = f + l1
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	g = f + n
	E = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = E
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	h = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	s = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	Fn9881(m, b+160, b+96, b+80)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	Fn10157(m, b+144, b+64, 317072, 4409088)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	F = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = F
	i = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	v = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	z = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	m.G0 = b + 2240
	return
a:
	return
c:
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	goto d
}
func Fn2693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, b, s, t, f, g, e, u, h, v int32
	var i, j, k, l, c, n, w float64
	var o, p, d, q, x, y, z int64
	r = m.G0
	b = r - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+80)) < 131073 {
		goto b
	}
	Fn8678(m, b+80)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
b:
	i = *(*float64)(unsafe.Add(a, uint32(l2)))
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if o != 1 {
		goto f
	}
	f = base.F64_eq(i, float64(64))
	if f != 0 {
		goto d
	}
	if f != 0 {
		goto g
	}
	j = float64(0)
h:
	c = j
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	n = float64(0)
	if base.F64_gt(c, n)|base.F64_lt(c, n) != 1 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	h = u + l1
	w = *(*float64)(unsafe.Add(a, uint32(h)+472))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = w
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	q = int64(*(*uint8)(unsafe.Add(a, uint32(h)+480)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	x = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto c
	}
i:
	m.G0 = b + 2128
	return
c:
	return
d:
	l = *(*float64)(unsafe.Add(a, uint32(l3)))
	p = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if p != 1 {
		goto j
	}
	e = base.F64_eq(l, float64(64))
e:
	c = base.F64_convert_i32_u(e)
	goto a
f:
	if base.I32_wrap_i64(o) != 1 {
		c = float64(0)
		goto a
	}
	g = base.I32_trunc_sat_f64_u(i)
	if g == 64 {
		goto d
	}
	if g == 64 {
		goto k
	}
	k = float64(0)
l:
	c = k
	goto a
g:
	j = float64(1)
	goto h
k:
	k = float64(1)
	goto l
j:
	if base.I32_wrap_i64(p) != 1 {
		e = 0
		goto e
	}
	e = base.B2i32(base.I32_trunc_sat_f64_u(l) == 64)
	goto e
}
func Fn2720(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var g, a, h, i, j, k, l, n, o, d int32
	var c, p, q, e, f, r, s, t, u, v, w, x, y, z, A int64
	var B float64
	g = m.G0
	a = g - 2224
	m.G0 = a
	if 33030144 <= uint32(a+176) {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, _consts[0]))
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
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	p = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = p
	q = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = q
	Fn10157(m, a+160, a+80, 96504, 4458552)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = e
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = f
	r = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = s
	Fn8774(m, a+112, a+64, a+48)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	B = *(*float64)(unsafe.Add(b, uint32(a)+112))
	if base.F64_eq(B, float64(0)) != 0 {
		goto c
	}
	t = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = u
	Fn10157(m, a+144, a+16, 96504, 4458624)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = w
	Fn10157(m, a+128, a, 6328, 4458696)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = a + 128
d:
	z = *(*int64)(unsafe.Add(b, uint32(d)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(b, uint32(d)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = A
	m.G0 = a + 2224
	return
a:
	return
c:
	x = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = x
	y = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = y
	Fn10157(m, a+144, a+32, 96504, 4458768)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = a + 144
	goto d
}
func Fn2732(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, e, f, n, c, o, g, p, q, r int32
	var s, t, u float64
	var h, d, v, w, i, x, y, z, A, B, C, D, E, F int64
	j = m.G0
	b = j - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+176)) < 131073 {
		goto b
	}
	Fn8678(m, b+176)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	f = e + l1
	s = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[21])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = s
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[22]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	Fn9881(m, b+144, b+80, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+144))
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	Fn9120(m, b+144, 2)
	a = m.M
	u = *(*float64)(unsafe.Add(a, uint32(b)+144))
	c = e + base.I32_trunc_sat_f64_u(u)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = t
	o = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[23])))
	if g != 0 {
		goto c
	}
	p = Fn10115(m, 758920)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(p)
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9394(m, b+96, b+48, 2505912, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto e
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2224
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(g)
	goto d
e:
	E = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto f
}
func Fn2786(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var j, a, k, l, e, d, n, o, f, p, q, r int32
	var s, t float64
	var g, u, h, i, v, c, w, x, y, z, A, B, C, D, E, F int64
	var G, H int64
	j = m.G0
	a = j - 2304
	m.G0 = a
	if 33030144 <= uint32(a+256) {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(k-(a+256)) < 131073 {
		goto b
	}
	Fn8678(m, a+256)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(b, _consts[1]))
	d = e + l1
	s = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+240)) = s
	g = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = g
	u = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = u
	Fn10157(m, a+224, a+128, 721656, 5826768)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = h
	i = 1
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = i
	o = *(*int32)(unsafe.Add(b, uint32(d)))
	f = e + o
	v = int64(*(*uint8)(unsafe.Add(b, uint32(f)+4016)))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = v
	t = *(*float64)(unsafe.Add(b, uint32(f)+4008))
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = i
	Fn9064(m, a+192, a+112)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	w = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = z
	A = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = A
	B = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = B
	Fn9876(m, a+176, a+96, a+80, a+64, a+48)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a))) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = H
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	r = m.ExcPending
	if r == 0 {
		m.G0 = a + 2304
		return
	}
a:
	return
}
func Fn2833(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, e, f, n, c, o, g, p, q, r int32
	var s, t, u float64
	var h, d, v, w, i, x, y, z, A, B, C, D, E, F int64
	j = m.G0
	b = j - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+176)) < 131073 {
		goto b
	}
	Fn8678(m, b+176)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	f = e + l1
	s = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[24])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = s
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[25]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	Fn9881(m, b+144, b+80, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+144))
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	Fn9120(m, b+144, 2)
	a = m.M
	u = *(*float64)(unsafe.Add(a, uint32(b)+144))
	c = e + base.I32_trunc_sat_f64_u(u)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = t
	o = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[26])))
	if g != 0 {
		goto c
	}
	p = Fn10115(m, 759616)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(p)
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9394(m, b+96, b+48, 2508000, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto e
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2224
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(g)
	goto d
e:
	E = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto f
}
func Fn2854(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var g, a, h, i, j, k, l, n, o, d int32
	var c, p, q, e, f, r, s, t, u, v, w, x, y, z, A int64
	var B float64
	g = m.G0
	a = g - 2224
	m.G0 = a
	if 33030144 <= uint32(a+176) {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, _consts[0]))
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
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	p = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = p
	q = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = q
	Fn10157(m, a+160, a+80, 96504, 3754392)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = e
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = f
	r = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = s
	Fn8774(m, a+112, a+64, a+48)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	B = *(*float64)(unsafe.Add(b, uint32(a)+112))
	if base.F64_eq(B, float64(0)) != 0 {
		goto c
	}
	t = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = u
	Fn10157(m, a+144, a+16, 96504, 3754464)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = w
	Fn10157(m, a+128, a, 6328, 3754536)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = a + 128
d:
	z = *(*int64)(unsafe.Add(b, uint32(d)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(b, uint32(d)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = A
	m.G0 = a + 2224
	return
a:
	return
c:
	x = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = x
	y = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = y
	Fn10157(m, a+144, a+32, 96504, 3754608)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = a + 144
	goto d
}
func Fn2866(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, b, p, q, g, c, d, r, e, f, s, h, i, j, t, u int32
	var v int32
	var k, w, x, y, z, l, n, A, B, C, D, E, F, G, H int64
	var I, J float64
	o = m.G0
	b = o - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(p-(b+128)) < 131073 {
		goto b
	}
	Fn8678(m, b+128)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = k
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	I = *(*float64)(unsafe.Add(a, uint32(l2)))
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if w == 7 {
		goto d
	}
	d = g
e:
	if d == 0 {
		e = g
		goto f
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = r
f:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[27])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + s
	i = f & 65535
	j = i << 3
	x = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	J = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = J
g:
	l = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	Fn9878(m, b+96, b+48, b+32)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v == 0 {
		goto h
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	Fn10004(m, l0, b+16, b)
	a = m.M
i:
	m.G0 = b + 2176
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(I)
	goto e
c:
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	Fn9162(m, b+80, b+64, 521512, 4451640)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto g
h:
	G = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	goto i
}
func Fn2875(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, e, f, n, c, o, g, p, q, r int32
	var s, t, u float64
	var h, d, v, w, i, x, y, z, A, B, C, D, E, F int64
	j = m.G0
	b = j - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+176)) < 131073 {
		goto b
	}
	Fn8678(m, b+176)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	f = e + l1
	s = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[28])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = s
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[29]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	Fn9881(m, b+144, b+80, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+144))
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	Fn9120(m, b+144, 2)
	a = m.M
	u = *(*float64)(unsafe.Add(a, uint32(b)+144))
	c = e + base.I32_trunc_sat_f64_u(u)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = t
	o = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[30])))
	if g != 0 {
		goto c
	}
	p = Fn10115(m, 759640)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(p)
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9394(m, b+96, b+48, 2508072, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto e
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2224
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(g)
	goto d
e:
	E = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto f
}
func Fn2880(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, b, i, j, k, l, c, n, o int32
	var p, q, r, s, d, e, f, t, u, v, w, x, y, z, A, B int64
	var C, g int64
	var D, E float64
	h = m.G0
	b = h - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+240)) < 131073 {
		goto b
	}
	Fn8678(m, b+240)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	p = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s
	Fn9900(m, b+224, b+128, b+112)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	c = l + l1
	D = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = D
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	E = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[31])))
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[32]))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = E
	t = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	w = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	Fn9876(m, b+176, b+96, b+80, b+64, b+48)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	B = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	Fn9901(m, b+144, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		g = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
		*(*int64)(unsafe.Add(a, uint32(l0))) = g
		m.G0 = b + 2288
		return
	}
a:
	return
}
func Fn3087(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, p, q, r, c, d, s, t, u, v int32
	var w, x, e, f, g, h float64
	var i, j, k, y, z, A, B, l, C, D, E, F int64
	n = m.G0
	b = n - 2080
	m.G0 = b
	if 33030144 <= uint32(b+32) {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(o-(b+32)) < 131073 {
		goto c
	}
	Fn8678(m, b+32)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto e
	}
c:
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	c = Fn10114(m, q, 2)
	a = m.M
	d = r + c
	w = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = w
	i = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(i)
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto f
	}
	Fn10056(m, c)
	a = m.M
f:
	x = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = x
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(j)
	if uint32(base.I32_wrap_i64(j)) < 3 {
		goto g
	}
	Fn10056(m, c)
	a = m.M
g:
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(k+-1) {
		goto h
	}
	e = *(*float64)(unsafe.Add(a, uint32(l1)))
	f = float64(0)
	if base.F64_gt(e, f)|base.F64_lt(e, f) != 1 {
		goto b
	}
i:
	l = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(l+-1) {
		goto j
	}
	g = *(*float64)(unsafe.Add(a, uint32(l2)))
	h = float64(0)
	if base.F64_gt(g, h)|base.F64_lt(g, h) != 1 {
		goto a
	}
k:
	u = *(*int32)(unsafe.Add(a, _consts[11]))
	v = Fn10113(m, u+4606, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(v)
d:
	m.G0 = b + 2080
	return
e:
	return
b:
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	goto d
h:
	if k == 0 {
		goto b
	}
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	s = Fn10003(m, b+16)
	a = m.M
	if s != 0 {
		goto i
	}
	goto b
a:
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto d
j:
	if l == 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	t = Fn10003(m, b)
	a = m.M
	if t != 0 {
		goto k
	}
	goto a
	goto a
}
func Fn3113(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var h, a, i, j, k, f, l, n, o int32
	var p float64
	var g, q, c, d, e, r, s, t, u, v, w, x, y, z, A int64
	h = m.G0
	a = h - 2272
	m.G0 = a
	if 33030144 <= uint32(a+224) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[0]))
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
	k = *(*int32)(unsafe.Add(b, _consts[1]))
	f = k + l1
	p = *(*float64)(unsafe.Add(b, uint32(f)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = p
	g = int64(*(*uint8)(unsafe.Add(b, uint32(f)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	q = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = q
	Fn10157(m, a+192, a+112, 6328, 2904432)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = c
	d = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = d
	e = 2
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	r = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = s
	t = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	u = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = d
	Fn9933(m, a+176, a+96, a+80, a+64, a+48, a+32)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if o == 0 {
		goto c
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = x
	y = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = y
	Fn10004(m, l0, a+16, a)
	b = m.M
d:
	m.G0 = a + 2272
	return
a:
	return
c:
	z = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(l0))) = A
	goto d
}
func Fn3179(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, s, g, c, d, t, e, f, u, h, i, j, v, w int32
	var x int32
	var y, z float64
	var A, B, C, D, k, l, n, o, E, F, G, H, p int64
	q = m.G0
	b = q - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(r-(b+112)) < 131073 {
		goto b
	}
	Fn8678(m, b+112)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	y = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if A == 7 {
		goto d
	}
	d = g
e:
	if d == 0 {
		e = g
		goto f
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = t
f:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[33])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + u
	i = f & 65535
	j = i << 3
	B = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	z = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = z
g:
	k = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	n = 4630122629401935872
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	Fn9870(m, b+80, b+32, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if x == 0 {
		goto h
	}
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
i:
	m.G0 = b + 2160
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(y)
	goto e
c:
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	Fn9162(m, b+80, b+48, 444056, 3913944)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto g
h:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	goto i
}
func Fn3202(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var g, a, h, i, j, c, k, l, n, o int32
	var p, q float64
	var d, e, f, r, s, t, u, v, w, x, y, z, A, B, C int64
	g = m.G0
	a = g - 2272
	m.G0 = a
	if 33030144 <= uint32(a+224) {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(h-(a+224)) < 131073 {
		goto b
	}
	Fn8678(m, a+224)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(b, _consts[1]))
	c = j + l1
	p = *(*float64)(unsafe.Add(b, uint32(c)+248))
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = p
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	e = int64(*(*uint8)(unsafe.Add(b, uint32(c)+256)))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = e
	f = int64(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[34]))))
	q = *(*float64)(unsafe.Add(b, uint32(c)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = e
	*(*float64)(unsafe.Add(b, uint32(a)+192)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = f
	r = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = d
	s = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	t = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = f
	u = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = s
	Fn9876(m, a+176, a+112, a+96, a+80, a+64)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = v
	w = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = w
	Fn10157(m, a+160, a+48, 183536, 6129240)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = y
	Fn10157(m, a+144, a+32, 593888, 6129312)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = C
	Fn9886(m, l0, a+16, a)
	b = m.M
	o = m.ExcPending
	if o == 0 {
		m.G0 = a + 2272
		return
	}
a:
	return
}
func Fn3248(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var h, b, i, j, k, l, c, n, o int32
	var e, p, d, f, g, q, r, s, t, u, v, w, x, y, z, A int64
	var B int64
	var C, D, E float64
	h = m.G0
	b = h - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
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
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	k = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if k != 0 {
		goto c
	}
	Fn9120(m, b+160, 2)
	a = m.M
	C = *(*float64)(unsafe.Add(a, uint32(b)+160))
	p = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = p
	*(*float64)(unsafe.Add(a, uint32(l5))) = C
c:
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	c = l + l1
	D = *(*float64)(unsafe.Add(a, uint32(c)+1992))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = D
	E = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = E
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))))
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2000)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	q = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	Fn9933(m, b+128, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto d
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	Fn10004(m, l0, b+16, b)
	a = m.M
e:
	m.G0 = b + 2224
	return
b:
	return
d:
	A = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	goto e
}
func Fn3298(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var j, a, k, l, e, d, n, o, f, p, q, r int32
	var s, t float64
	var g, u, h, i, v, c, w, x, y, z, A, B, C, D, E, F int64
	var G, H int64
	j = m.G0
	a = j - 2304
	m.G0 = a
	if 33030144 <= uint32(a+256) {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(k-(a+256)) < 131073 {
		goto b
	}
	Fn8678(m, a+256)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(b, _consts[1]))
	d = e + l1
	s = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+240)) = s
	g = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = g
	u = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = u
	Fn10157(m, a+224, a+128, 721656, 5826912)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = h
	i = 1
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = i
	o = *(*int32)(unsafe.Add(b, uint32(d)))
	f = e + o
	v = int64(*(*uint8)(unsafe.Add(b, uint32(f)+3600)))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = v
	t = *(*float64)(unsafe.Add(b, uint32(f)+3592))
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = i
	Fn9064(m, a+192, a+112)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	w = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = z
	A = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = A
	B = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = B
	Fn9876(m, a+176, a+96, a+80, a+64, a+48)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a))) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = H
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	r = m.ExcPending
	if r == 0 {
		m.G0 = a + 2304
		return
	}
a:
	return
}
func Fn3474(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, c, k, l, n int32
	var o, p float64
	var d, q, f, r, s, t, e, u, v, w, x, y, z, A, B, C int64
	var D int64
	g = m.G0
	b = g - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-(b+224)) < 131073 {
		goto b
	}
	Fn8678(m, b+224)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	c = j + l1
	o = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = o
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	p = *(*float64)(unsafe.Add(a, uint32(c)+8))
	q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	r = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	Fn9870(m, b+176, b+112, b+96, b+80)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	u = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	Fn9870(m, b+160, b+64, b+48, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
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
	m.G0 = b + 2272
	return
a:
	return
c:
	C = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	goto d
}
func Fn3580(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, b, o, p, f, d, e, q, r, g, s, t, u int32
	var v, h, i, w float64
	var j, k, x, y, z, l, c, A, B, C, D, E, F, G int64
	n = m.G0
	b = n - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(o-(b+144)) < 131073 {
		goto c
	}
	Fn8678(m, b+144)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto d
	}
c:
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	d = Fn10114(m, l1, 1)
	a = m.M
	e = f + d
	v = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = v
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(j)
	if uint32(base.I32_wrap_i64(j)) < 3 {
		goto e
	}
	Fn10056(m, d)
	a = m.M
e:
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(k+-1) {
		goto f
	}
	h = *(*float64)(unsafe.Add(a, uint32(l3)))
	i = float64(0)
	if base.F64_gt(h, i)|base.F64_lt(h, i) == 1 {
		goto a
	}
b:
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	m.G0 = b + 2192
	return
d:
	return
a:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	g = f + r
	z = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	w = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = w
	s = *(*int32)(unsafe.Add(a, _consts[11]))
	t = Fn10113(m, s+3155, d)
	a = m.M
	l = 6
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(t)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	A = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	E = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	Fn9876(m, b+80, b+48, b+32, b+16, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto d
	}
	goto b
f:
	if k == 0 {
		goto b
	}
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	q = Fn10003(m, b+64)
	a = m.M
	if q == 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3648(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var j, b, k, l, e, f, c, n, o, g, p, q, r, s int32
	var t, u float64
	var v, d, h, w, x, y, z, A, B, C, D, E, F, G, i int64
	j = m.G0
	b = j - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+128)) < 131073 {
		goto b
	}
	Fn8678(m, b+128)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	t = *(*float64)(unsafe.Add(a, uint32(l5)))
	v = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	e = 4
	Fn9120(m, b+112, e)
	a = m.M
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	u = *(*float64)(unsafe.Add(a, uint32(b)+112))
	c = f + base.I32_trunc_sat_f64_u(u)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(v)
	n = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(n)
	o = 514
	*(*uint16)(unsafe.Add(a, uint32(c)+18)) = uint16(o)
	d = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = d
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(e)
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[38])))
	if g != 0 {
		goto c
	}
	p = Fn10115(m, 739792)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(p)
	h = 72
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	w = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	Fn9394(m, b+80, b+64, 2488776, b+48)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	Fn9304(m, b+80, b+32, b+16, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if s == 0 {
		goto e
	}
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
f:
	m.G0 = b + 2176
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(g)
	goto d
e:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	goto f
}
func Fn3899(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, e, f, n, c, o, g, p, q, r int32
	var s, t, u float64
	var h, d, v, w, i, x, y, z, A, B, C, D, E, F int64
	j = m.G0
	b = j - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+176)) < 131073 {
		goto b
	}
	Fn8678(m, b+176)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	f = e + l1
	s = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[39])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = s
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[40]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	Fn9881(m, b+144, b+80, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+144))
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	Fn9120(m, b+144, 2)
	a = m.M
	u = *(*float64)(unsafe.Add(a, uint32(b)+144))
	c = e + base.I32_trunc_sat_f64_u(u)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = t
	o = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[41])))
	if g != 0 {
		goto c
	}
	p = Fn10115(m, 759448)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(p)
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9394(m, b+96, b+48, 2507496, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto e
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2224
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(g)
	goto d
e:
	E = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto f
}
func Fn3904(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var j, a, k, l, f, e, n, c, o, p, q, r int32
	var s, t, u float64
	var g, h, i, d, v, w, x, y, z, A, B, C, D, E, F int64
	j = m.G0
	a = j - 2288
	m.G0 = a
	if 33030144 <= uint32(a+240) {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(k-(a+240)) < 131073 {
		goto b
	}
	Fn8678(m, a+240)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(b, _consts[1]))
	e = f + l1
	s = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = s
	g = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = g
	n = *(*int32)(unsafe.Add(b, uint32(e)))
	c = f + n
	t = *(*float64)(unsafe.Add(b, uint32(c)+248))
	*(*float64)(unsafe.Add(b, uint32(a)+224)) = t
	h = int64(*(*uint8)(unsafe.Add(b, uint32(c)+256)))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = h
	u = *(*float64)(unsafe.Add(b, uint32(c)+uint32(_consts[42])))
	*(*float64)(unsafe.Add(b, uint32(a)+192)) = u
	i = int64(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[43]))))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = h
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = d
	v = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = g
	w = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = i
	x = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = x
	Fn9876(m, a+176, a+112, a+96, a+80, a+64)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = y
	z = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = z
	Fn10157(m, a+160, a+48, 183536, 6036720)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = B
	Fn10157(m, a+144, a+32, 111736, 6036792)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = F
	Fn9887(m, l0, a+16, a)
	b = m.M
	r = m.ExcPending
	if r == 0 {
		m.G0 = a + 2288
		return
	}
a:
	return
}
func Fn3918(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, s, t, h, d, i, e, u, f, g, v, j, k, l, w int32
	var x int32
	var n, y, z, A, o, p, c, B, C int64
	var q, D float64
	r = m.G0
	b = r - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+160)) < 131073 {
		goto a
	}
	Fn8678(m, b+160)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
a:
	h = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	i = d + l1
	n = int64(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	q = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = q
	if n == 7 {
		goto e
	}
	e = h
f:
	if e == 0 {
		f = h
		goto g
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = u
g:
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[44])))
	if int32(uint32(g)>>16) != f {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	j = d + v
	k = g & 65535
	l = k << 3
	y = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	D = *(*float64)(unsafe.Add(a, uint32(j+l+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = D
d:
	o = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = p
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	B = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		m.G0 = b + 2208
		return
	}
b:
	return
e:
	e = base.I32_trunc_sat_f64_u(q)
	goto f
c:
	z = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	Fn9162(m, b+112, b+64, 279880, 3187608)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn3946(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, e, f, n, c, o, g, p, q, r int32
	var s, t, u float64
	var h, d, v, w, i, x, y, z, A, B, C, D, E, F int64
	j = m.G0
	b = j - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+176)) < 131073 {
		goto b
	}
	Fn8678(m, b+176)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	f = e + l1
	s = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[45])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = s
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[46]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	Fn9881(m, b+144, b+80, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+144))
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	Fn9120(m, b+144, 2)
	a = m.M
	u = *(*float64)(unsafe.Add(a, uint32(b)+144))
	c = e + base.I32_trunc_sat_f64_u(u)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = t
	o = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[47])))
	if g != 0 {
		goto c
	}
	p = Fn10115(m, 759472)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(p)
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9394(m, b+96, b+48, 2507568, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto e
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2224
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(g)
	goto d
e:
	E = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto f
}
func Fn3949(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, c, k, l, n int32
	var o, p float64
	var d, q, f, r, s, t, e, u, v, w, x, y, z, A, B, C int64
	var D int64
	g = m.G0
	b = g - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-(b+224)) < 131073 {
		goto b
	}
	Fn8678(m, b+224)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	c = j + l1
	o = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[48])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = o
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	p = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[49])))
	q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[50]))))
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[51]))))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	r = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	Fn9870(m, b+176, b+112, b+96, b+80)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	u = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	Fn9870(m, b+160, b+64, b+48, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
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
	m.G0 = b + 2272
	return
a:
	return
c:
	C = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	goto d
}
func Fn3967(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, t, u, i, c, j, d, v, e, h, w, k, l, n, x int32
	var y int32
	var o, z, A, B, p, q, f, g, C, D int64
	var r, E float64
	s = m.G0
	b = s - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(t-(b+160)) < 131073 {
		goto a
	}
	Fn8678(m, b+160)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
a:
	i = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	j = c + l1
	o = int64(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = o
	r = *(*float64)(unsafe.Add(a, uint32(j)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = r
	if o == 7 {
		goto e
	}
	d = i
f:
	if d == 0 {
		e = i
		goto g
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = v
g:
	if e == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[52])))
	if int32(uint32(h)>>16) != e {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	k = c + w
	l = h & 65535
	n = l << 3
	z = int64(*(*uint8)(unsafe.Add(a, uint32(k+l+n&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = z
	E = *(*float64)(unsafe.Add(a, uint32(k+n+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = E
d:
	p = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = q
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	g = 2
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	C = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		m.G0 = b + 2208
		return
	}
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(r)
	goto f
c:
	A = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	Fn9162(m, b+112, b+64, 291664, 3409080)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn4028(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, s, g, c, d, t, e, f, u, h, i, j, v, w int32
	var x int32
	var y, z float64
	var A, B, C, D, k, l, n, o, E, F, G, H, p int64
	q = m.G0
	b = q - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(r-(b+112)) < 131073 {
		goto b
	}
	Fn8678(m, b+112)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	y = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if A == 7 {
		goto d
	}
	d = g
e:
	if d == 0 {
		e = g
		goto f
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = t
f:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[53])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + u
	i = f & 65535
	j = i << 3
	B = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	z = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = z
g:
	k = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	n = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	o = 2
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	Fn9870(m, b+80, b+32, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if x == 0 {
		goto h
	}
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
i:
	m.G0 = b + 2160
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(y)
	goto e
c:
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	Fn9162(m, b+80, b+48, 268064, 3804792)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto g
h:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	goto i
}
func Fn4053(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, e, f, n, c, o, g, p, q, r int32
	var s, t, u float64
	var h, d, v, w, i, x, y, z, A, B, C, D, E, F int64
	j = m.G0
	b = j - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+176)) < 131073 {
		goto b
	}
	Fn8678(m, b+176)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	f = e + l1
	s = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[54])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = s
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[55]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	Fn9881(m, b+144, b+80, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+144))
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	Fn9120(m, b+144, 2)
	a = m.M
	u = *(*float64)(unsafe.Add(a, uint32(b)+144))
	c = e + base.I32_trunc_sat_f64_u(u)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = t
	o = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[56])))
	if g != 0 {
		goto c
	}
	p = Fn10115(m, 759496)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(p)
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9394(m, b+96, b+48, 2507640, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto e
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2224
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(g)
	goto d
e:
	E = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto f
}
func Fn4107(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, e, f, n, c, o, g, p, q, r int32
	var s, t, u float64
	var h, d, v, w, i, x, y, z, A, B, C, D, E, F int64
	j = m.G0
	b = j - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+176)) < 131073 {
		goto b
	}
	Fn8678(m, b+176)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	f = e + l1
	s = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[57])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = s
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[58]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	Fn9881(m, b+144, b+80, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+144))
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	Fn9120(m, b+144, 2)
	a = m.M
	u = *(*float64)(unsafe.Add(a, uint32(b)+144))
	c = e + base.I32_trunc_sat_f64_u(u)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = t
	o = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[59])))
	if g != 0 {
		goto c
	}
	p = Fn10115(m, 759400)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(p)
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9394(m, b+96, b+48, 2507352, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto e
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2224
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(g)
	goto d
e:
	E = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto f
}
func Fn4113(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var o, b, p, q, g, c, d, r, e, f, s, h, i, j, t, u int32
	var v, w float64
	var x, y, z, A, k, l, B, C, D, E, F, G, H, I, n int64
	o = m.G0
	b = o - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(p-(b+128)) < 131073 {
		goto a
	}
	Fn8678(m, b+128)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
a:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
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
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[60])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + s
	i = f & 65535
	j = i << 3
	y = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = y
	w = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = w
d:
	k = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	Fn9933(m, b+96, b+64, b+48, b+32, b+16, b)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		n = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
		*(*int64)(unsafe.Add(a, uint32(l0))) = n
		m.G0 = b + 2176
		return
	}
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(v)
	goto f
c:
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	Fn9162(m, b+96, b+80, 872040, 5916768)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn4197(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, p, g, f, d, q, r, h, s, t, u, c, e, i int32
	var j, v int32
	var w float64
	var k, x, y, z, A, B, C, D, l, E, F, G int64
	n = m.G0
	b = n - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(o-(b+176)) < 131073 {
		goto a
	}
	Fn8678(m, b+176)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
a:
	g = 2
	Fn9120(m, b+160, g)
	a = m.M
	Fn9120(m, b+144, g)
	a = m.M
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	w = *(*float64)(unsafe.Add(a, uint32(b)+144))
	d = f + base.I32_trunc_sat_f64_u(w)
	q = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(q)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 0
	r = 1
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(r)
	h = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[61])))
	if h != 0 {
		goto c
	}
	s = Fn10115(m, 536896)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(s)
	k = 72
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	Fn9394(m, b+112, b+80, 2327136, b+64)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	u = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	c = Fn10049(m, u, 72)
	a = m.M
	e = f + c
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	i = 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c + i
	j = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	Fn10109(m, c, j, b+48)
	a = m.M
	C = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	Fn10109(m, c, 1, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(c)
	l = 72
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	E = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	Fn9309(m, l0, b+i, b)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		m.G0 = b + 2224
		return
	}
b:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(h)
	goto d
}
func Fn4252(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, e, f, n, c, o, g, p, q, r int32
	var s, t, u float64
	var h, d, v, w, i, x, y, z, A, B, C, D, E, F int64
	j = m.G0
	b = j - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+176)) < 131073 {
		goto b
	}
	Fn8678(m, b+176)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	f = e + l1
	s = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[62])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = s
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[63]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	Fn9881(m, b+144, b+80, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+144))
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	Fn9120(m, b+144, 2)
	a = m.M
	u = *(*float64)(unsafe.Add(a, uint32(b)+144))
	c = e + base.I32_trunc_sat_f64_u(u)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = t
	o = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[64])))
	if g != 0 {
		goto c
	}
	p = Fn10115(m, 759424)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(p)
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9394(m, b+96, b+48, 2507424, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto e
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2224
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(g)
	goto d
e:
	E = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto f
}
func Fn4306(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var h, a, i, j, k, l, n, o, p, c int32
	var d, q, r, s, t, e, f, u, v, w, x, y, z, A, B int64
	var C, D, g, E float64
	h = m.G0
	a = h - 2208
	m.G0 = a
	if 33030144 <= uint32(a+160) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(i-(a+160)) < 131073 {
		goto b
	}
	Fn8678(m, a+160)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(b, uint32(l0))) = d
	q = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = q
	r = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = r
	Fn10157(m, a+144, a+80, 111736, 5147520)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = s
	t = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = t
	C = *(*float64)(unsafe.Add(b, uint32(a)+144))
	e = *(*int64)(unsafe.Add(b, uint32(a)+152))
	Fn10157(m, a+128, a+64, 111736, 5147592)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if base.I32_wrap_i64(e) == 4 {
		goto c
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+136))
	if f&4294967295 != 4 {
		goto d
	}
c:
	u = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a))) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = x
	Fn9070(m, l0, 1, a+16, a)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
e:
	m.G0 = a + 2208
	return
a:
	return
d:
	if e == 1 {
		g = C
		goto f
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = z
	Fn9067(m, a+112, a+48)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	D = *(*float64)(unsafe.Add(b, uint32(a)+112))
	g = D
f:
	if f == 1 {
		c = a + 128
		goto g
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = B
	Fn9067(m, a+96, a+32)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = a + 96
g:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 1
	E = *(*float64)(unsafe.Add(b, uint32(c)))
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_sub(g, E)
	goto e
}
func Fn4394(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, e, f, n, c, o, g, p, q, r int32
	var s, t, u float64
	var h, d, v, w, i, x, y, z, A, B, C, D, E, F int64
	j = m.G0
	b = j - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+176)) < 131073 {
		goto b
	}
	Fn8678(m, b+176)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	f = e + l1
	s = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[65])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = s
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[66]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	Fn9881(m, b+144, b+80, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+144))
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	Fn9120(m, b+144, 2)
	a = m.M
	u = *(*float64)(unsafe.Add(a, uint32(b)+144))
	c = e + base.I32_trunc_sat_f64_u(u)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = t
	o = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[67])))
	if g != 0 {
		goto c
	}
	p = Fn10115(m, 759352)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(p)
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9394(m, b+96, b+48, 2507208, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto e
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2224
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(g)
	goto d
e:
	E = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto f
}
func Fn4452(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var h, a, i, j, k, l, n, o, p, c int32
	var d, q, r, s, t, e, f, u, v, w, x, y, z, A, B int64
	var C, D, g, E float64
	h = m.G0
	a = h - 2208
	m.G0 = a
	if 33030144 <= uint32(a+160) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(i-(a+160)) < 131073 {
		goto b
	}
	Fn8678(m, a+160)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(b, uint32(l0))) = d
	q = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = q
	r = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = r
	Fn10157(m, a+144, a+80, 111736, 5147880)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = s
	t = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = t
	C = *(*float64)(unsafe.Add(b, uint32(a)+144))
	e = *(*int64)(unsafe.Add(b, uint32(a)+152))
	Fn10157(m, a+128, a+64, 111736, 5147952)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if base.I32_wrap_i64(e) == 4 {
		goto c
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+136))
	if f&4294967295 != 4 {
		goto d
	}
c:
	u = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a))) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = x
	Fn9070(m, l0, 1, a+16, a)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
e:
	m.G0 = a + 2208
	return
a:
	return
d:
	if e == 1 {
		g = C
		goto f
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = z
	Fn9067(m, a+112, a+48)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	D = *(*float64)(unsafe.Add(b, uint32(a)+112))
	g = D
f:
	if f == 1 {
		c = a + 128
		goto g
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = B
	Fn9067(m, a+96, a+32)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = a + 96
g:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 1
	E = *(*float64)(unsafe.Add(b, uint32(c)))
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_sub(g, E)
	goto e
}
func Fn4455(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var h, a, i, j, e, k, c, l, n, o, p int32
	var q, r float64
	var d, f, g, s, t, u, v, w, x, y, z, A, B, C, D int64
	h = m.G0
	a = h - 2272
	m.G0 = a
	if 33030144 <= uint32(a+224) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[0]))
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
	e = *(*int32)(unsafe.Add(b, _consts[1]))
	k = *(*int32)(unsafe.Add(b, uint32(e+l1)))
	c = e + k
	q = *(*float64)(unsafe.Add(b, uint32(c)+248))
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = q
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	f = int64(*(*uint8)(unsafe.Add(b, uint32(c)+256)))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = f
	g = int64(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[68]))))
	r = *(*float64)(unsafe.Add(b, uint32(c)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = f
	*(*float64)(unsafe.Add(b, uint32(a)+192)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = g
	s = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = d
	t = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	u = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = g
	v = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = t
	Fn9876(m, a+176, a+112, a+96, a+80, a+64)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = x
	Fn10157(m, a+160, a+48, 183536, 6063072)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = z
	Fn10157(m, a+144, a+32, 111736, 6063144)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = D
	Fn9886(m, l0, a+16, a)
	b = m.M
	p = m.ExcPending
	if p == 0 {
		m.G0 = a + 2272
		return
	}
a:
	return
}
func Fn4474(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, p, q, r, c, s, e, f, t int32
	var g, h, u, v, w, i, x, y, j, z, A, B int64
	var C, d, k, l, n, D float64
	o = m.G0
	b = o - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(p-(b+128)) < 131073 {
		goto c
	}
	Fn8678(m, b+128)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	c = r + l1
	C = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = C
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	u = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	Fn9886(m, b+80, b+64, b+48)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if 1 < uint64(i+-1) {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	d = float64(0)
	k = *(*float64)(unsafe.Add(a, uint32(b)+80))
	e = base.F64_gt(k, d) | base.F64_lt(k, d)
	if e != 0 {
		goto f
	}
	l = float64(1)
g:
	*(*float64)(unsafe.Add(a, uint32(l0))) = l
	if e == 0 {
		goto b
	}
d:
	m.G0 = b + 2176
	return
a:
	return
b:
	D = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = D
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	z = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn9887(m, l0, b+16, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto d
e:
	if i != 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
f:
	l = d
	goto g
h:
	x = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	f = Fn10003(m, b+32)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if f != 0 {
		goto i
	}
	n = float64(1)
j:
	*(*float64)(unsafe.Add(a, uint32(l0))) = n
	if f != 0 {
		goto d
	}
	goto b
i:
	n = float64(0)
	goto j
}
func Fn4623(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, e, f, n, c, o, g, p, q, r int32
	var s, t, u float64
	var h, d, v, w, i, x, y, z, A, B, C, D, E, F int64
	j = m.G0
	b = j - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+176)) < 131073 {
		goto b
	}
	Fn8678(m, b+176)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	f = e + l1
	s = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[70])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = s
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[71]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	Fn9881(m, b+144, b+80, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+144))
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	Fn9120(m, b+144, 2)
	a = m.M
	u = *(*float64)(unsafe.Add(a, uint32(b)+144))
	c = e + base.I32_trunc_sat_f64_u(u)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = t
	o = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[72])))
	if g != 0 {
		goto c
	}
	p = Fn10115(m, 759376)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(p)
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9394(m, b+96, b+48, 2507280, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto e
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2224
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(g)
	goto d
e:
	E = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto f
}
func Fn4699(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, b, n, o, p, c, d, q, r, s, t int32
	var f, g, h, e, i, j, k, u, v, w, x, y, z, A int64
	var B, C float64
	l = m.G0
	b = l - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(n-(b+144)) < 131073 {
		goto a
	}
	Fn8678(m, b+144)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	c = Fn10114(m, l1, 2)
	a = m.M
	d = p + c
	g = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(g)
	B = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = B
	if uint32(base.I32_wrap_i64(g)) < 3 {
		goto c
	}
	Fn10056(m, c)
	a = m.M
c:
	h = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(h)
	C = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = C
	if uint32(base.I32_wrap_i64(h)) < 3 {
		goto d
	}
	Fn10056(m, c)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, _consts[11]))
	r = Fn10113(m, q+4110, c)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(r)
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	i = 4680772182291251200
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j
	k = 7
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	u = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	Fn8718(m, b+112, b+64, b+48, b+32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if t == 0 {
		goto e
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
f:
	m.G0 = b + 2192
	return
b:
	return
e:
	z = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	goto f
}
func Fn4899(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, e, f, n, c, o, g, p, q, r int32
	var s, t, u float64
	var h, d, v, w, i, x, y, z, A, B, C, D, E, F int64
	j = m.G0
	b = j - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+176)) < 131073 {
		goto b
	}
	Fn8678(m, b+176)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	f = e + l1
	s = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[73])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = s
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[74]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	Fn9881(m, b+144, b+80, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+144))
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	Fn9120(m, b+144, 2)
	a = m.M
	u = *(*float64)(unsafe.Add(a, uint32(b)+144))
	c = e + base.I32_trunc_sat_f64_u(u)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = t
	o = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[75])))
	if g != 0 {
		goto c
	}
	p = Fn10115(m, 759328)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(p)
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9394(m, b+96, b+48, 2507136, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto e
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2224
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(g)
	goto d
e:
	E = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto f
}
func Fn4997(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, e, f, n, c, o, g, p, q, r int32
	var s, t, u float64
	var h, d, v, w, i, x, y, z, A, B, C, D, E, F int64
	j = m.G0
	b = j - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+176)) < 131073 {
		goto b
	}
	Fn8678(m, b+176)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	f = e + l1
	s = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[76])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = s
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[77]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	Fn9881(m, b+144, b+80, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+144))
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	Fn9120(m, b+144, 2)
	a = m.M
	u = *(*float64)(unsafe.Add(a, uint32(b)+144))
	c = e + base.I32_trunc_sat_f64_u(u)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = t
	o = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[78])))
	if g != 0 {
		goto c
	}
	p = Fn10115(m, 759184)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(p)
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9394(m, b+96, b+48, 2506704, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto e
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2224
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(g)
	goto d
e:
	E = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto f
}
func Fn5115(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, d, e, o, p int32
	var f, q, r, s, t, u, v, w, x, y, z, A, g, h, c, i int64
	var B, C int64
	var D float64
	j = m.G0
	b = j - 2224
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+160)) < 131073 {
		goto b
	}
	Fn8678(m, b+160)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	d = n + l1
	D = *(*float64)(unsafe.Add(a, uint32(d)+8))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = base.I64_extend_i32_u(e)
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = D
	if e&127 != 67 {
		goto d
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
e:
	u = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if w&4294967167 != 67 {
		goto f
	}
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = y
c:
	g = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	h = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h
	c = 195
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	B = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 4682408805349195776
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	Fn10143(m, l0, 5, b+32)
	a = m.M
	m.G0 = b + 2224
	return
a:
	return
d:
	s = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	Fn9072(m, b+112, b+16)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto e
f:
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	Fn9072(m, b+2208, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5248(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, e, f, n, c, o, g, p, q, r int32
	var s, t, u float64
	var h, d, v, w, i, x, y, z, A, B, C, D, E, F int64
	j = m.G0
	b = j - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+176)) < 131073 {
		goto b
	}
	Fn8678(m, b+176)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	f = e + l1
	s = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[79])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = s
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[80]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	Fn9881(m, b+144, b+80, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+144))
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	Fn9120(m, b+144, 2)
	a = m.M
	u = *(*float64)(unsafe.Add(a, uint32(b)+144))
	c = e + base.I32_trunc_sat_f64_u(u)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = t
	o = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[81])))
	if g != 0 {
		goto c
	}
	p = Fn10115(m, 759208)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(p)
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9394(m, b+96, b+48, 2506776, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto e
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2224
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(g)
	goto d
e:
	E = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto f
}
func Fn5381(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var n, b, o, p, g, c, d, q, e, f, r, h, i, j, s, t int32
	var u, v int32
	var w, x float64
	var y, z, A, B, k, l, C, D, E, F, G, H, I, J int64
	n = m.G0
	b = n - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(o-(b+112)) < 131073 {
		goto b
	}
	Fn8678(m, b+112)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	w = *(*float64)(unsafe.Add(a, uint32(l3)))
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if y == 7 {
		goto d
	}
	d = g
e:
	if d == 0 {
		e = g
		goto f
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = q
f:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[82])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + r
	i = f & 65535
	j = i << 3
	z = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	x = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = x
g:
	k = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	t = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	C = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	Fn5382(m, b+80, t, b+48, b+32)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto h
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	Fn10004(m, l0, b+16, b)
	a = m.M
i:
	m.G0 = b + 2160
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(w)
	goto e
c:
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	Fn9162(m, b+80, b+64, 149184, 4230744)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto g
h:
	I = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	goto i
}
func Fn5404(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, e, f, n, c, o, g, p, q, r int32
	var s, t, u float64
	var h, d, v, w, i, x, y, z, A, B, C, D, E, F int64
	j = m.G0
	b = j - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+176)) < 131073 {
		goto b
	}
	Fn8678(m, b+176)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	f = e + l1
	s = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[83])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = s
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[84]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	Fn9881(m, b+144, b+80, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+144))
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	Fn9120(m, b+144, 2)
	a = m.M
	u = *(*float64)(unsafe.Add(a, uint32(b)+144))
	c = e + base.I32_trunc_sat_f64_u(u)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = t
	o = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[85])))
	if g != 0 {
		goto c
	}
	p = Fn10115(m, 759232)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(p)
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9394(m, b+96, b+48, 2506848, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto e
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2224
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(g)
	goto d
e:
	E = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto f
}
func Fn5411(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, b, s, t, h, c, d, e, u, f, g, v, i, j, k, w int32
	var x int32
	var l, y, z, A, n, o, p, B, C, D, E, F int64
	var q, G, H float64
	r = m.G0
	b = r - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+128)) < 131073 {
		goto a
	}
	Fn8678(m, b+128)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
a:
	h = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	d = c + l1
	l = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	q = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = q
	if l == 7 {
		goto e
	}
	e = h
f:
	if e == 0 {
		f = h
		goto g
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = u
g:
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[86])))
	if int32(uint32(g)>>16) != f {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	i = c + v
	j = g & 65535
	k = j << 3
	y = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = y
	G = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = G
d:
	n = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o
	H = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = H
	p = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	B = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	D = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		m.G0 = b + 2176
		return
	}
b:
	return
e:
	e = base.I32_trunc_sat_f64_u(q)
	goto f
c:
	z = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	Fn9162(m, b+80, b+64, 897976, 6159768)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn5442(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, c, d, n, o, e, p, q, r, f, s, t, u int32
	var v, w, x float64
	var g, y, h, z, i, A, B, C, D, E, F, G, H, I, J, K int64
	j = m.G0
	b = j - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+224)) < 131073 {
		goto b
	}
	Fn8678(m, b+224)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	d = c + l1
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(c+n)))
	e = c + o
	v = *(*float64)(unsafe.Add(a, uint32(e)+1672))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = v
	g = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1680)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	y = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = y
	Fn10157(m, b+192, b+112, 188504, 5422344)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(c+q)))
	f = c + r
	w = *(*float64)(unsafe.Add(a, uint32(f)+1672))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = w
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f)+1680)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	z = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = z
	Fn10157(m, b+160, b+96, 183536, 5422416)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	x = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = x
	i = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	A = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	E = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	Fn9870(m, b+128, b+80, b+64, b+48)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		m.G0 = b + 2272
		return
	}
a:
	return
}
func Fn5533(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, n, d, e, o, f, c, p, q, g, r, s int32
	var t, u, v, w, x, y, z, h, A, B, C int64
	var D, E, F float64
	i = m.G0
	b = i - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(j-(b+128)) < 131073 {
		goto b
	}
	Fn8678(m, b+128)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	Fn10157(m, b+112, b+64, 621792, 4642224)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	Fn2987(m, b+96, l1, b+48, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+96))
	z = *(*int64)(unsafe.Add(a, uint32(b)+104))
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	e = d + l1
	E = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[87])))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[88]))))
	f = 5
	Fn9120(m, l0, f)
	a = m.M
	F = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = d + base.I32_trunc_sat_f64_u(F)
	p = 49922
	*(*uint16)(unsafe.Add(a, uint32(c)+18)) = uint16(p)
	q = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(z)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(o)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = D
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681760093488807936
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 4693342142817370112
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = E
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(f)
	g = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[89])))
	if g != 0 {
		goto c
	}
	r = Fn10115(m, 621816)
	a = m.M
	h = 72
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(r)
	A = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	Fn9394(m, b+96, b+16, 2378112, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	m.G0 = b + 2176
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(g)
	goto d
}
func Fn5832(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, n, o, p, e, q, r, c, s, t int32
	var f, g, u, v, w, h, x, y, z, A, B, C, D, E int64
	var F, i, j, d, k float64
	l = m.G0
	b = l - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(n-(b+144)) < 131073 {
		goto b
	}
	Fn8678(m, b+144)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	e = p + l1
	F = *(*float64)(unsafe.Add(a, uint32(e)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = F
	g = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1120)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	w = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	Fn9164(m, b+112, b+80, b+64)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if 1 < uint64(h+-1) {
		goto d
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+112))
	j = float64(0)
	c = base.F64_gt(i, j) | base.F64_lt(i, j) ^ 1
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	d = base.F64_convert_i32_u(c)
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	k = float64(0)
	if base.F64_gt(d, k)|base.F64_lt(d, k) != 0 {
		goto e
	}
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	Fn10157(m, b+128, b+32, 643736, 5384112)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	Fn9881(m, l0, b+16, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
e:
	m.G0 = b + 2192
	return
a:
	return
d:
	if base.B2i32(h == 0) != 0 {
		c = 1
		goto c
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	r = Fn10003(m, b+48)
	a = m.M
	c = base.B2i32(r == 0)
	goto c
}
func Fn5889(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var i, a, j, k, l, n, o, p int32
	var e, f, d, g, c, h, q, r, s, t, u, v, w, x int64
	_ = o
	i = m.G0
	a = i - 2336
	m.G0 = a
	if 33030144 <= uint32(a+288) {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(j-(a+288)) < 131073 {
		goto a
	}
	Fn8678(m, a+288)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	e = 4680770533023809536
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = e
	f = 6
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = f
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = d
	g = 7
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = d
	Fn9121(m, l0, a+144, a+128, a+112)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, _consts[11]))
	o = Fn10113(m, n+8215, l1)
	b = m.M
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = c
	h = 7
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	q = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = r
	s = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = s
	t = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = v
	w = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = h
	*(*int64)(unsafe.Add(b, uint32(a))) = c
	Fn5890(m, a+160, a+96, l1, a+80, a+64, a+48, a+32, a+16, a)
	b = m.M
	p = m.ExcPending
	if p == 0 {
		m.G0 = a + 2336
		return
	}
b:
	return
}
func Fn6007(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, p, q, d, h, c, e, r, f, g, s, i, j, k, t int32
	var u int32
	var v, w float64
	var x, y, z, A, l, n, B, C, D, E, F, G int64
	o = m.G0
	b = o - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(p-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
a:
	d = 0
	h = Fn10106(m, d, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(h)
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(h+c))) = d
	v = *(*float64)(unsafe.Add(a, uint32(l1)))
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if x == 7 {
		goto e
	}
	e = d
f:
	if e == 0 {
		f = d
		goto g
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = r
g:
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[90])))
	if int32(uint32(g)>>16) != f {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	i = c + s
	j = g & 65535
	k = j << 3
	y = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = y
	w = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = w
d:
	l = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn9876(m, b+80, b+48, b+32, b+16, b)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		m.G0 = b + 2160
		return
	}
b:
	return
e:
	e = base.I32_trunc_sat_f64_u(v)
	goto f
c:
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	Fn9162(m, b+80, b+64, 692704, 5941392)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn6183(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, e, f, n, c, o, g, p, q, r int32
	var s, t, u float64
	var h, d, v, w, i, x, y, z, A, B, C, D, E, F int64
	j = m.G0
	b = j - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+176)) < 131073 {
		goto b
	}
	Fn8678(m, b+176)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	f = e + l1
	s = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[91])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = s
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[92]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	Fn9881(m, b+144, b+80, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+144))
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	Fn9120(m, b+144, 2)
	a = m.M
	u = *(*float64)(unsafe.Add(a, uint32(b)+144))
	c = e + base.I32_trunc_sat_f64_u(u)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = t
	o = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[93])))
	if g != 0 {
		goto c
	}
	p = Fn10115(m, 759256)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(p)
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9394(m, b+96, b+48, 2506920, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto e
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2224
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(g)
	goto d
e:
	E = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto f
}
func Fn6235(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var h, a, i, j, k, l, n, o, p, c int32
	var d, q, r, s, t, e, f, u, v, w, x, y, z, A, B int64
	var C, D, g, E float64
	h = m.G0
	a = h - 2208
	m.G0 = a
	if 33030144 <= uint32(a+160) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(i-(a+160)) < 131073 {
		goto b
	}
	Fn8678(m, a+160)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(b, uint32(l0))) = d
	q = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = q
	r = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = r
	Fn10157(m, a+144, a+80, 111736, 5111016)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = s
	t = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = t
	C = *(*float64)(unsafe.Add(b, uint32(a)+144))
	e = *(*int64)(unsafe.Add(b, uint32(a)+152))
	Fn10157(m, a+128, a+64, 111736, 5111088)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if base.I32_wrap_i64(e) == 4 {
		goto c
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+136))
	if f&4294967295 != 4 {
		goto d
	}
c:
	u = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a))) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = x
	Fn9070(m, l0, 1, a+16, a)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
e:
	m.G0 = a + 2208
	return
a:
	return
d:
	if e == 1 {
		g = C
		goto f
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = z
	Fn9067(m, a+112, a+48)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	D = *(*float64)(unsafe.Add(b, uint32(a)+112))
	g = D
f:
	if f == 1 {
		c = a + 128
		goto g
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = B
	Fn9067(m, a+96, a+32)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = a + 96
g:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 1
	E = *(*float64)(unsafe.Add(b, uint32(c)))
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_sub(g, E)
	goto e
}
func Fn6285(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, n, o, e, p, q, r, s, c int32
	var f, g, t, d, u, v, w, x, h, y, z, A, B, C, D int64
	var E, i, j float64
	k = m.G0
	b = k - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(l-(b+176)) < 131073 {
		goto d
	}
	Fn8678(m, b+176)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
d:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	e = o + l1
	E = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = E
	g = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	t = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = t
	Fn10157(m, b+144, b+80, 110200, 2901480)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	u = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	Fn9870(m, b+112, b+64, b+48, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if 1 < uint64(h+-1) {
		goto e
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+112))
	j = float64(0)
	if base.F64_gt(i, j)|base.F64_lt(i, j) == 1 {
		goto b
	}
	c = l2
c:
	C = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	m.G0 = b + 2224
	return
a:
	return
b:
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	Fn10157(m, b+128, b, 127912, 2901552)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = b + 128
	goto c
e:
	if h == 0 {
		c = l2
		goto c
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	r = Fn10003(m, b+16)
	a = m.M
	if r == 0 {
		c = l2
		goto c
	}
	goto b
	goto b
}
func Fn6688(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, l, f, d, n, o, p, q int32
	var c, r, s, t, u, v, w, x, y, z, A, B, C, g int64
	var e, h float64
	i = m.G0
	b = i - 2192
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(j-(b+128)) < 131073 {
		goto d
	}
	Fn8678(m, b+128)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	f = l + l1
	d = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[94]))))
	e = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = base.I64_extend_i32_u(d) & 255
	if 1 < uint32((d+-1)&255) {
		goto e
	}
	h = float64(0)
	if base.F64_gt(e, h)|base.F64_lt(e, h) == 1 {
		goto b
	}
c:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	m.G0 = b + 2192
	return
a:
	return
b:
	t = *(*int64)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	Fn10157(m, b+112, b+64, 97312, 6010584)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	Fn10157(m, b+96, b+48, 434200, 6010656)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	Fn9870(m, b+2176, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto c
e:
	if d&255 == 0 {
		goto c
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	n = Fn10003(m, b+80)
	a = m.M
	if n == 0 {
		goto c
	}
	goto b
	goto b
}
func Fn6723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, e, f, n, c, o, g, p, q, r int32
	var s, t, u float64
	var h, d, v, w, i, x, y, z, A, B, C, D, E, F int64
	j = m.G0
	b = j - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+176)) < 131073 {
		goto b
	}
	Fn8678(m, b+176)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	f = e + l1
	s = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[98])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = s
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[99]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	Fn9881(m, b+144, b+80, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+144))
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	Fn9120(m, b+144, 2)
	a = m.M
	u = *(*float64)(unsafe.Add(a, uint32(b)+144))
	c = e + base.I32_trunc_sat_f64_u(u)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = t
	o = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[100])))
	if g != 0 {
		goto c
	}
	p = Fn10115(m, 759304)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(p)
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9394(m, b+96, b+48, 2507064, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto e
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2224
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(g)
	goto d
e:
	E = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto f
}
func Fn6738(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var o, b, p, q, g, c, d, r, e, f, s, h, i, j, t, u int32
	var v, w float64
	var x, y, z, A, k, l, B, C, D, E, F, G, H, I, n int64
	o = m.G0
	b = o - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(p-(b+128)) < 131073 {
		goto a
	}
	Fn8678(m, b+128)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
a:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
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
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[101])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + s
	i = f & 65535
	j = i << 3
	y = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = y
	w = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = w
d:
	k = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	Fn9933(m, b+96, b+64, b+48, b+32, b+16, b)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		n = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
		*(*int64)(unsafe.Add(a, uint32(l0))) = n
		m.G0 = b + 2176
		return
	}
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(v)
	goto f
c:
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	Fn9162(m, b+96, b+80, 871976, 6028944)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn6759(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, p, q, r, c, s, e, f, t int32
	var g, h, u, v, w, i, x, y, j, z, A, B int64
	var C, d, k, l, n, D float64
	o = m.G0
	b = o - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(p-(b+128)) < 131073 {
		goto c
	}
	Fn8678(m, b+128)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	c = r + l1
	C = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = C
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	u = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	Fn9886(m, b+80, b+64, b+48)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if 1 < uint64(i+-1) {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	d = float64(0)
	k = *(*float64)(unsafe.Add(a, uint32(b)+80))
	e = base.F64_gt(k, d) | base.F64_lt(k, d)
	if e != 0 {
		goto f
	}
	l = float64(1)
g:
	*(*float64)(unsafe.Add(a, uint32(l0))) = l
	if e == 0 {
		goto b
	}
d:
	m.G0 = b + 2176
	return
a:
	return
b:
	D = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = D
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	z = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn9905(m, l0, b+16, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto d
e:
	if i != 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
f:
	l = d
	goto g
h:
	x = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	f = Fn10003(m, b+32)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if f != 0 {
		goto i
	}
	n = float64(1)
j:
	*(*float64)(unsafe.Add(a, uint32(l0))) = n
	if f != 0 {
		goto d
	}
	goto b
i:
	n = float64(0)
	goto j
}
func Fn6833(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, b, n, o, e, c, d, p, f, q, r, s, t, u, v int32
	var g, h, i, w, j, k, x, y, z, A, B, C, D, E, F int64
	var G, H, I float64
	l = m.G0
	b = l - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(n-(b+144)) < 131073 {
		goto b
	}
	Fn8678(m, b+144)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	c = Fn10114(m, l1, 1)
	a = m.M
	d = e + c
	G = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = G
	h = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(h)
	if uint32(base.I32_wrap_i64(h)) < 3 {
		goto d
	}
	Fn10056(m, c)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	f = e + p
	H = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = H
	i = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	w = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	Fn10157(m, b+112, b+64, 126864, 2905872)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if j == 0 {
		goto c
	}
	if j != 7 {
		goto e
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+112))
	if base.I32_trunc_sat_f64_u(I) == 0 {
		goto c
	}
e:
	r = *(*int32)(unsafe.Add(a, _consts[11]))
	s = Fn10113(m, r+1121, c)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(s)
	k = 6
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	x = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9892(m, b+80, b+48, b+32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if u == 0 {
		goto f
	}
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
g:
	m.G0 = b + 2192
	return
a:
	return
c:
	Fn10017(m, 42, 97192)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	E = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto g
}
func Fn6894(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, b, l, n, o, d, e, p, q, r, s int32
	var f, g, c, h, i, t, u, v, w, x, y, j int64
	var z, A float64
	k = m.G0
	b = k - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(l-(b+176)) < 131073 {
		goto b
	}
	Fn8678(m, b+176)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	f = 4680779329116831744
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	g = 6
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	h = 7
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	d = o + l1
	z = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = z
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = base.I64_extend_i32_u(e) & 255
	Fn9127(m, b+144, b+64, b+48, b+32)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+144))
	*(*float64)(unsafe.Add(a, uint32(d)+72)) = A
	i = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*uint8)(unsafe.Add(a, uint32(d)+80)) = uint8(i)
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto c
	}
	Fn10056(m, l1)
	a = m.M
c:
	if e&255 == 0 {
		goto d
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn9166(m, b+80, b+16, 268120, b, 3700032, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto e
	}
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
f:
	m.G0 = b + 2224
	return
a:
	return
d:
	Fn10017(m, 42, 96824)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	goto f
}
func Fn6905(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, b, q, r, g, c, d, s, e, f, t, h, i, j, u, v int32
	var w, x int32
	var k, y, z, A, B, l, n, C, D, E, F, G, H, o int64
	var I, J float64
	p = m.G0
	b = p - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(q-(b+112)) < 131073 {
		goto b
	}
	Fn8678(m, b+112)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	I = *(*float64)(unsafe.Add(a, uint32(l2)))
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if y == 7 {
		goto d
	}
	d = g
e:
	if d == 0 {
		e = g
		goto f
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = s
f:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[102])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + t
	i = f & 65535
	j = i << 3
	z = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	J = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = J
g:
	l = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	Fn10157(m, b+80, b+32, 480824, 4444512)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	Fn9881(m, b+64, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if x == 0 {
		goto h
	}
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
i:
	m.G0 = b + 2160
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(I)
	goto e
c:
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	Fn9162(m, b+64, b+48, 182856, 4444440)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto g
h:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	goto i
}
func Fn6964(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, e, f, n, c, o, g, p, q, r int32
	var s, t, u float64
	var h, d, v, w, i, x, y, z, A, B, C, D, E, F int64
	j = m.G0
	b = j - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+176)) < 131073 {
		goto b
	}
	Fn8678(m, b+176)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	f = e + l1
	s = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[103])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = s
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[104]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	Fn9881(m, b+144, b+80, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+144))
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	Fn9120(m, b+144, 2)
	a = m.M
	u = *(*float64)(unsafe.Add(a, uint32(b)+144))
	c = e + base.I32_trunc_sat_f64_u(u)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = t
	o = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[105])))
	if g != 0 {
		goto c
	}
	p = Fn10115(m, 759592)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(p)
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9394(m, b+96, b+48, 2507928, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto e
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2224
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(g)
	goto d
e:
	E = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto f
}
func Fn7017(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, e, f, n, c, o, g, p, q, r int32
	var s, t, u float64
	var h, d, v, w, i, x, y, z, A, B, C, D, E, F int64
	j = m.G0
	b = j - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+176)) < 131073 {
		goto b
	}
	Fn8678(m, b+176)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	f = e + l1
	s = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = s
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[107]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	Fn9881(m, b+144, b+80, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+144))
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	Fn9120(m, b+144, 2)
	a = m.M
	u = *(*float64)(unsafe.Add(a, uint32(b)+144))
	c = e + base.I32_trunc_sat_f64_u(u)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = t
	o = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[108])))
	if g != 0 {
		goto c
	}
	p = Fn10115(m, 759568)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(p)
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9394(m, b+96, b+48, 2507856, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto e
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2224
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(g)
	goto d
e:
	E = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto f
}
func Fn7104(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, c, k, l, n int32
	var o, p float64
	var d, q, f, r, s, t, e, u, v, w, x, y, z, A, B, C int64
	var D int64
	g = m.G0
	b = g - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-(b+224)) < 131073 {
		goto b
	}
	Fn8678(m, b+224)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	c = j + l1
	o = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = o
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	p = *(*float64)(unsafe.Add(a, uint32(c)+24))
	q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	r = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	Fn9870(m, b+176, b+112, b+96, b+80)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	u = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	Fn9870(m, b+160, b+64, b+48, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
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
	m.G0 = b + 2272
	return
a:
	return
c:
	C = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	goto d
}
func Fn7194(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, e, f, n, c, o, g, p, q, r int32
	var s, t, u float64
	var h, d, v, w, i, x, y, z, A, B, C, D, E, F int64
	j = m.G0
	b = j - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+176)) < 131073 {
		goto b
	}
	Fn8678(m, b+176)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	f = e + l1
	s = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[109])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = s
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[110]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	Fn9881(m, b+144, b+80, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+144))
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	Fn9120(m, b+144, 2)
	a = m.M
	u = *(*float64)(unsafe.Add(a, uint32(b)+144))
	c = e + base.I32_trunc_sat_f64_u(u)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = t
	o = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[111])))
	if g != 0 {
		goto c
	}
	p = Fn10115(m, 759040)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(p)
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9394(m, b+96, b+48, 2506272, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto e
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2224
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(g)
	goto d
e:
	E = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto f
}
func Fn7215(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, l, n, o, p, q, r int32
	var s, t, c, u, v, w, x, y, z, A, B, d, e, C, D, f int64
	var g, h float64
	i = m.G0
	b = i - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(j-(b+144)) < 131073 {
		goto d
	}
	Fn8678(m, b+144)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
d:
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	Fn10157(m, b+128, b+80, 457608, 4094304)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if 1 < uint64(c+-1) {
		goto e
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+128))
	h = float64(0)
	if base.F64_gt(g, h)|base.F64_lt(g, h) == 1 {
		goto b
	}
c:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 2192
	return
a:
	return
f:
	Fn10017(m, 42, 96824)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto f
	}
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	Fn9166(m, b+112, b+48, 457624, b+32, 4094376, 1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	d = 2
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	Fn9166(m, b+112, b+16, 457608, b, 4094448, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto c
e:
	if c == 0 {
		goto c
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	n = Fn10003(m, b+64)
	a = m.M
	if n == 0 {
		goto c
	}
	goto b
	goto b
}
func Fn7322(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var k, b, l, n, e, c, o, p, q, r int32
	var d float64
	var f, g, h, s, t, i, j, u, v int64
	_, _ = o, p
	k = m.G0
	b = k - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(l-(b+96)) < 131073 {
		goto c
	}
	Fn8678(m, b+96)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
c:
	d = *(*float64)(unsafe.Add(a, uint32(l5)))
	f = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if f != 1 {
		goto f
	}
	if base.F64_eq(d, float64(4)) != 0 {
		goto a
	}
	if base.F64_eq(d, float64(115)) != 0 {
		goto a
	}
	if base.F64_eq(d, float64(90)) != 0 {
		goto a
	}
	if base.F64_eq(d, float64(239)) != 0 {
		goto a
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r == 0 {
		goto g
	}
	i = 2
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	Fn10004(m, l0, b+48, b+32)
	a = m.M
b:
	m.G0 = b + 2144
	return
e:
	return
a:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if q == 0 {
		goto h
	}
	g = 2
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	h = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto b
f:
	e = base.I32_trunc_sat_f64_u(d)
	c = base.I32_wrap_i64(f)
	o = base.B2i32(c != 1)
	if c != 1 {
		goto i
	}
	if e == 4 {
		goto a
	}
i:
	if c != 1 {
		goto j
	}
	if e == 115 {
		goto a
	}
j:
	p = base.B2i32(c != 1)
	if c != 1 {
		goto k
	}
	if e == 90 {
		goto a
	}
k:
	if c != 1 {
		goto d
	}
	if e != 239 {
		goto d
	}
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
}
func Fn7374(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var i, b, j, k, l, c, d, n, o, p, q int32
	var e, f, r float64
	var s, t, u, v, g, h, w, x, y, z, A, B, C, D, E int64
	i = m.G0
	b = i - 2160
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(j-(b+96)) < 131073 {
		goto c
	}
	Fn8678(m, b+96)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
c:
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	c = l + l1
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	e = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = base.I64_extend_i32_u(d) & 255
	if 1 < uint32((d+-1)&255) {
		goto e
	}
	f = float64(0)
	if base.F64_gt(e, f)|base.F64_lt(e, f) != 1 {
		goto a
	}
f:
	r = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = r
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	w = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	Fn9887(m, b+80, b+48, b+32)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q == 0 {
		goto g
	}
	z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	Fn10004(m, l0, b+16, b)
	a = m.M
b:
	m.G0 = b + 2160
	return
d:
	return
a:
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto h
	}
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	goto b
e:
	if d&255 == 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	n = Fn10003(m, b+64)
	a = m.M
	if n != 0 {
		goto f
	}
	goto a
h:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	goto b
g:
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	goto b
}
func Fn7430(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, b, k, l, e, f, c, n, g, o, p, q, r int32
	var s, t, h, u, v, w, d, x, y, z, A, B, C, i int64
	var D, E, F float64
	j = m.G0
	b = j - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+160)) < 131073 {
		goto b
	}
	Fn8678(m, b+160)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	f = e + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(f)+3216)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = s
	D = *(*float64)(unsafe.Add(a, uint32(f)+3208))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = D
	E = *(*float64)(unsafe.Add(a, uint32(l4)))
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	Fn9120(m, b+128, 2)
	a = m.M
	F = *(*float64)(unsafe.Add(a, uint32(b)+128))
	c = e + base.I32_trunc_sat_f64_u(F)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(t)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = E
	n = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(n)
	g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[112])))
	if g != 0 {
		goto c
	}
	o = Fn10115(m, 726128)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(o)
	h = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	u = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	Fn9394(m, b+96, b+64, 2483160, b+48)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	z = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	Fn9870(m, b+96, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto e
	}
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
f:
	m.G0 = b + 2208
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(g)
	goto d
e:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	goto f
}
func Fn7499(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, s, g, c, d, t, e, f, u, h, i, j, v, w int32
	var x int32
	var y, z float64
	var A, B, C, D, k, l, n, o, E, F, G, H, p int64
	q = m.G0
	b = q - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(r-(b+112)) < 131073 {
		goto b
	}
	Fn8678(m, b+112)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	y = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if A == 7 {
		goto d
	}
	d = g
e:
	if d == 0 {
		e = g
		goto f
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = t
f:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[113])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + u
	i = f & 65535
	j = i << 3
	B = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	z = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = z
g:
	k = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	n = 4631107791820423168
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	Fn9870(m, b+80, b+32, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if x == 0 {
		goto h
	}
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
i:
	m.G0 = b + 2160
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(y)
	goto e
c:
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	Fn9162(m, b+80, b+48, 444056, 3934032)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto g
h:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	goto i
}
func Fn7589(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, b, n, o, d, f, e, c, g, p, q, r int32
	var s, t, h, u, v, w, i, j, x, y, z, A, k int64
	var B, C, D float64
	l = m.G0
	b = l - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(n-(b+160)) < 131073 {
		goto a
	}
	Fn8678(m, b+160)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	f = d + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = s
	B = *(*float64)(unsafe.Add(a, uint32(f)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = B
	C = *(*float64)(unsafe.Add(a, uint32(l3)))
	t = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	e = 2
	Fn9120(m, b+128, e)
	a = m.M
	D = *(*float64)(unsafe.Add(a, uint32(b)+128))
	c = d + base.I32_trunc_sat_f64_u(D)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(e)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = C
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(e)
	g = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[114])))
	if g != 0 {
		goto c
	}
	p = Fn10115(m, 441888)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(p)
	h = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	u = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	Fn9394(m, b+96, b+64, 2261112, b+48)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
d:
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	j = 4691332716598132736
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	z = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	Fn9304(m, b+96, b+32, b+16, b)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		k = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
		*(*int64)(unsafe.Add(a, uint32(l0))) = k
		m.G0 = b + 2208
		return
	}
b:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(g)
	goto d
}
func Fn7701(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, e, f, n, c, o, g, p, q, r int32
	var s, t, u float64
	var h, d, v, w, i, x, y, z, A, B, C, D, E, F int64
	j = m.G0
	b = j - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+176)) < 131073 {
		goto b
	}
	Fn8678(m, b+176)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	f = e + l1
	s = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[115])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = s
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[116]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	Fn9881(m, b+144, b+80, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+144))
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	Fn9120(m, b+144, 2)
	a = m.M
	u = *(*float64)(unsafe.Add(a, uint32(b)+144))
	c = e + base.I32_trunc_sat_f64_u(u)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = t
	o = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[117])))
	if g != 0 {
		goto c
	}
	p = Fn10115(m, 759160)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(p)
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9394(m, b+96, b+48, 2506632, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto e
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2224
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(g)
	goto d
e:
	E = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto f
}
func Fn7757(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, e, f, n, c, o, g, p, q, r int32
	var s, t, u float64
	var h, d, v, w, i, x, y, z, A, B, C, D, E, F int64
	j = m.G0
	b = j - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+176)) < 131073 {
		goto b
	}
	Fn8678(m, b+176)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	f = e + l1
	s = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[118])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = s
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[119]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	Fn9881(m, b+144, b+80, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+144))
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	Fn9120(m, b+144, 2)
	a = m.M
	u = *(*float64)(unsafe.Add(a, uint32(b)+144))
	c = e + base.I32_trunc_sat_f64_u(u)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = t
	o = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[120])))
	if g != 0 {
		goto c
	}
	p = Fn10115(m, 759112)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(p)
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9394(m, b+96, b+48, 2506488, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto e
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2224
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(g)
	goto d
e:
	E = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto f
}
func Fn7855(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, e, f, n, c, o, g, p, q, r int32
	var s, t, u float64
	var h, d, v, w, i, x, y, z, A, B, C, D, E, F int64
	j = m.G0
	b = j - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+176)) < 131073 {
		goto b
	}
	Fn8678(m, b+176)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	f = e + l1
	s = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[121])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = s
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[122]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	Fn9881(m, b+144, b+80, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+144))
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	Fn9120(m, b+144, 2)
	a = m.M
	u = *(*float64)(unsafe.Add(a, uint32(b)+144))
	c = e + base.I32_trunc_sat_f64_u(u)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = t
	o = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[123])))
	if g != 0 {
		goto c
	}
	p = Fn10115(m, 759136)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(p)
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9394(m, b+96, b+48, 2506560, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto e
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2224
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(g)
	goto d
e:
	E = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto f
}
func Fn7857(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, b, n, o, f, d, c, p, g, q, r, s, t int32
	var h, i, u, j, e, v, w, x, k, y, z, A, B, C, D int64
	var E, F, G float64
	l = m.G0
	b = l - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(n-(b+144)) < 131073 {
		goto a
	}
	Fn8678(m, b+144)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	d = Fn10114(m, l1, 2)
	a = m.M
	c = f + d
	E = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = E
	i = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(i)
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto c
	}
	Fn10056(m, d)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	g = f + p
	u = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[124]))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	F = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[125])))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = F
	q = *(*int32)(unsafe.Add(a, _consts[11]))
	r = Fn10113(m, q+6819, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(r)
	j = 6
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	v = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	Fn9870(m, b+128, b+64, b+48, b+32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+128))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = G
	k = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto d
	}
	Fn10056(m, d)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if t == 0 {
		goto e
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2192
	return
b:
	return
e:
	C = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	goto f
}
func Fn7880(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, b, n, o, p, c, d, q, r, s, t int32
	var f, g, h, e, i, j, k, u, v, w, x, y, z, A int64
	var B, C float64
	l = m.G0
	b = l - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(n-(b+144)) < 131073 {
		goto a
	}
	Fn8678(m, b+144)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	c = Fn10114(m, l1, 2)
	a = m.M
	d = p + c
	B = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = B
	g = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(g)
	if uint32(base.I32_wrap_i64(g)) < 3 {
		goto c
	}
	Fn10056(m, c)
	a = m.M
c:
	h = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(h)
	C = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = C
	if uint32(base.I32_wrap_i64(h)) < 3 {
		goto d
	}
	Fn10056(m, c)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, _consts[11]))
	r = Fn10113(m, q+4080, c)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(r)
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	i = 4680772182291251200
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j
	k = 7
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	u = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	Fn8718(m, b+112, b+64, b+48, b+32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if t == 0 {
		goto e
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
f:
	m.G0 = b + 2192
	return
b:
	return
e:
	z = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	goto f
}
func Fn7974(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, p, e, d, f, g, q, r, s, t, u, v int32
	var c, h, w, x, y, z, A, i, j, B, C, D, E, F int64
	var k, G, l float64
	n = m.G0
	b = n - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(o-(b+144)) < 131073 {
		goto b
	}
	Fn8678(m, b+144)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	d = Fn10114(m, l1, 1)
	a = m.M
	f = e + d
	k = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = k
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(h)
	g = base.I32_wrap_i64(h)
	if uint32(g) < 3 {
		goto c
	}
	Fn10056(m, d)
	a = m.M
c:
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	Fn10157(m, b+128, b+64, 368, 4336008)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if g != 72 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(k))))
	l = base.F64_convert_i32_u(r)
	i = 1
e:
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = l
	t = *(*int32)(unsafe.Add(a, _consts[11]))
	u = Fn10113(m, t+4091, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(u)
	j = 6
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	B = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	Fn7971(m, l0, b+32, b+16, b)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		m.G0 = b + 2192
		return
	}
a:
	return
d:
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	Fn9872(m, b+80, b+48)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+88))
	G = *(*float64)(unsafe.Add(a, uint32(b)+80))
	l = G
	i = A
	goto e
}
func Fn8000(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var h, a, i, j, k, l, n, o, c, p, q, r, s int32
	var d, t, u, v, w, x, y, e, f, z, A, B, C, D, g int64
	var E, F float64
	h = m.G0
	a = h - 2224
	m.G0 = a
	if 33030144 <= uint32(a+176) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(i-(a+176)) < 131073 {
		goto b
	}
	Fn8678(m, a+176)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = d
	t = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = u
	Fn10157(m, a+160, a+80, 721928, 5527824)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = w
	Fn10157(m, a+144, a+64, 723760, 5527896)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = y
	Fn10157(m, a+128, a+48, 729160, 5527968)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(b, uint32(a)+136))
	if e == 0 {
		goto d
	}
	if e != 7 {
		goto c
	}
	E = *(*float64)(unsafe.Add(b, uint32(a)+128))
	if base.I32_trunc_sat_f64_u(E) != 0 {
		goto c
	}
d:
	o = *(*int32)(unsafe.Add(b, _consts[1]))
	c = o + l1
	F = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+128)) = F
	f = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = f
	z = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = z
	p = *(*int32)(unsafe.Add(b, uint32(a)+152))
	Fn10157(m, a+112, a+32, 3152, 5528040)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto e
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a))) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = D
	Fn9166(m, a+96, a+16, 729160, a, 5528112, 1)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	g = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(b, uint32(l0))) = g
	m.G0 = a + 2224
	return
a:
	return
e:
	Fn10017(m, 42, 96824)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8004(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, e, f, n, c, o, g, p, q, r int32
	var s, t, u float64
	var h, d, v, w, i, x, y, z, A, B, C, D, E, F int64
	j = m.G0
	b = j - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+176)) < 131073 {
		goto b
	}
	Fn8678(m, b+176)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	f = e + l1
	s = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[126])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = s
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[127]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	Fn9881(m, b+144, b+80, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+144))
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	Fn9120(m, b+144, 2)
	a = m.M
	u = *(*float64)(unsafe.Add(a, uint32(b)+144))
	c = e + base.I32_trunc_sat_f64_u(u)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = t
	o = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[128])))
	if g != 0 {
		goto c
	}
	p = Fn10115(m, 759064)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(p)
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9394(m, b+96, b+48, 2506344, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto e
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2224
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(g)
	goto d
e:
	E = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto f
}
func Fn8066(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, e, f, n, c, o, g, p, q, r int32
	var s, t, u float64
	var h, d, v, w, i, x, y, z, A, B, C, D, E, F int64
	j = m.G0
	b = j - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+176)) < 131073 {
		goto b
	}
	Fn8678(m, b+176)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	f = e + l1
	s = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[129])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = s
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[130]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	Fn9881(m, b+144, b+80, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+144))
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	Fn9120(m, b+144, 2)
	a = m.M
	u = *(*float64)(unsafe.Add(a, uint32(b)+144))
	c = e + base.I32_trunc_sat_f64_u(u)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = t
	o = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[131])))
	if g != 0 {
		goto c
	}
	p = Fn10115(m, 759088)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(p)
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9394(m, b+96, b+48, 2506416, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto e
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2224
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(g)
	goto d
e:
	E = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto f
}
func Fn8103(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, e, f, n, c, o, g, p, q, r int32
	var s, t, u float64
	var h, d, v, w, i, x, y, z, A, B, C, D, E, F int64
	j = m.G0
	b = j - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+176)) < 131073 {
		goto b
	}
	Fn8678(m, b+176)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	f = e + l1
	s = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[132])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = s
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[133]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	Fn9881(m, b+144, b+80, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+144))
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	Fn9120(m, b+144, 2)
	a = m.M
	u = *(*float64)(unsafe.Add(a, uint32(b)+144))
	c = e + base.I32_trunc_sat_f64_u(u)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = t
	o = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[134])))
	if g != 0 {
		goto c
	}
	p = Fn10115(m, 759016)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(p)
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9394(m, b+96, b+48, 2506200, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto e
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2224
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(g)
	goto d
e:
	E = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto f
}
func Fn8135(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, j, k, l, n, o, p, q, x, y, z, A, B int64
	var C, b, D, f, E, r, F, c, G, s, H, g, I, t, u, v int32
	var d, J, w, K, L, N, e, O, P int32
	var Q float64
	_ = P
	h = 0
	C = m.G0
	b = C - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h
	D = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if D != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	if f < 1 {
		c = f
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	i = *(*int64)(unsafe.Add(a, uint32(l1+E)+168))
	j = -2247401767174144
	if i&j != j {
		c = f
		goto a
	}
	r = b + 48
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(r))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	c = F
a:
	if c < 2 {
		g = c
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	k = *(*int64)(unsafe.Add(a, uint32(l1+G)+176))
	l = -2247401767174144
	if k&l != l {
		g = c
		goto b
	}
	s = b + 48
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(s))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	g = H
b:
	if g < 3 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	n = *(*int64)(unsafe.Add(a, uint32(l1+I)+184))
	o = -2247401767174144
	if n&o == o {
		t = b + 48
		*(*int64)(unsafe.Add(a, uint32(t)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(t))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
	}
d:
	u = 2
	Fn9120(m, b+64, u)
	a = m.M
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = *(*float64)(unsafe.Add(a, uint32(b)+64))
	d = v + base.I32_trunc_sat_f64_u(Q)
	J = 1799
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(J)
	p = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = p
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(u)
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[136])))
	if w != 0 {
		goto e
	}
	K = Fn10115(m, 482336)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(K)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	x = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	Fn9394(m, b+48, b+16, 2294304, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto f
	}
g:
	A = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	m.G0 = b + 80
	return
c:
	N = m.G0
	e = N - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 33554495
	*(*int32)(unsafe.Add(a, uint32(e))) = 33554836
	O = *(*int32)(unsafe.Add(a, _consts[135]))
	P = Fn9991(m, O, 33554854, e)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(w)
	goto g
f:
	return
}
func Fn8158(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, p, q, d, r, s int32
	var c, i, j, t, u, v, w, k, l, x, y, e, f int64
	var z, A, g, h float64
	n = m.G0
	b = n - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(o-(b+192)) < 131073 {
		goto b
	}
	Fn8678(m, b+192)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	d = q + l1
	z = *(*float64)(unsafe.Add(a, uint32(d)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	A = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[137])))
	i = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[138]))))
	j = int64(*(*uint8)(unsafe.Add(a, uint32(d)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = A
	t = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	w = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	Fn9876(m, b+144, b+80, b+64, b+48, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	k = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = k
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	Fn9940(m, b+112, b+16, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if e == 0 {
		goto d
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+112))
	if e != 7 {
		h = g
		f = e
		goto c
	}
	if base.I32_trunc_sat_f64_u(g) != 0 {
		h = g
		f = e
		goto c
	}
d:
	h = float64(0)
	f = 7
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*float64)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = b + 2240
	return
a:
	return
}
func Fn8160(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, d, e, o, p int32
	var f, q, r, s, t, u, v, w, x, y, z, A, g, h, c, i int64
	var B, C int64
	var D float64
	j = m.G0
	b = j - 2224
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+160)) < 131073 {
		goto b
	}
	Fn8678(m, b+160)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	d = n + l1
	D = *(*float64)(unsafe.Add(a, uint32(d)+8))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = base.I64_extend_i32_u(e)
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = D
	if e&127 != 67 {
		goto d
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
e:
	u = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if w&4294967167 != 67 {
		goto f
	}
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = y
c:
	g = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	h = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h
	c = 195
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	B = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 4682408805349195776
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	Fn10143(m, l0, 5, b+32)
	a = m.M
	m.G0 = b + 2224
	return
a:
	return
d:
	s = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	Fn9072(m, b+112, b+16)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto e
f:
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	Fn9072(m, b+2208, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn8179(m *base.Module, l0 int32) {
	a := m.M
	var n, b, o, p, q, r, s, g, f, c, t, h, u, v, w, d int32
	var e, i, j, x int32
	var y float64
	var k, z, A, B, C, D, l, E, F, G int64
	n = m.G0
	b = n - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(o-(b+160)) < 131073 {
		goto a
	}
	Fn8678(m, b+160)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
a:
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[11]))
	s = Fn10113(m, r+2579, q)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(s)
	g = 2
	Fn9120(m, b+128, g)
	a = m.M
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	y = *(*float64)(unsafe.Add(a, uint32(b)+128))
	c = f + base.I32_trunc_sat_f64_u(y)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(g)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	t = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(t)
	h = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[139])))
	if h != 0 {
		goto c
	}
	u = Fn10115(m, 428408)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(u)
	k = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	z = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	Fn9394(m, b+96, b+64, 2252112, b+48)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
d:
	w = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	d = Fn10049(m, w, 72)
	a = m.M
	e = f + d
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	i = 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d + i
	j = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	C = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	Fn10109(m, d, j, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(d)
	l = 72
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	E = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	Fn9309(m, l0, b+i, b)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		m.G0 = b + 2208
		return
	}
b:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(h)
	goto d
}
func Fn8250(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var h, b, i, j, d, c, k, e, l, n, o int32
	var p, q float64
	var f, r, g, s, t, u, v, w, x, y, z, A, B, C, D, E int64
	var F, G int64
	h = m.G0
	b = h - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+192)) < 131073 {
		goto b
	}
	Fn8678(m, b+192)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	c = d + l1
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	e = d + k
	p = *(*float64)(unsafe.Add(a, uint32(e)+216))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = p
	f = int64(*(*uint8)(unsafe.Add(a, uint32(e)+224)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	r = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	Fn10157(m, b+160, b+112, 468184, 4216848)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	q = *(*float64)(unsafe.Add(a, uint32(c)+8))
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	s = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = q
	u = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	Fn9933(m, b+128, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto c
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2240
	return
a:
	return
c:
	F = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	goto d
}
func Fn8300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, e, f, n, c, o, g, p, q, r int32
	var s, t, u float64
	var h, d, v, w, i, x, y, z, A, B, C, D, E, F int64
	j = m.G0
	b = j - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+176)) < 131073 {
		goto b
	}
	Fn8678(m, b+176)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	f = e + l1
	s = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[140])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = s
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[141]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	Fn9881(m, b+144, b+80, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+144))
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	Fn9120(m, b+144, 2)
	a = m.M
	u = *(*float64)(unsafe.Add(a, uint32(b)+144))
	c = e + base.I32_trunc_sat_f64_u(u)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = t
	o = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[142])))
	if g != 0 {
		goto c
	}
	p = Fn10115(m, 758992)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(p)
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9394(m, b+96, b+48, 2506128, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto e
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2224
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(g)
	goto d
e:
	E = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto f
}
func Fn8487(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, e, f, n, c, o, g, p, q, r int32
	var s, t, u float64
	var h, d, v, w, i, x, y, z, A, B, C, D, E, F int64
	j = m.G0
	b = j - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+176)) < 131073 {
		goto b
	}
	Fn8678(m, b+176)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	f = e + l1
	s = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[143])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = s
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[144]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	Fn9881(m, b+144, b+80, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+144))
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	Fn9120(m, b+144, 2)
	a = m.M
	u = *(*float64)(unsafe.Add(a, uint32(b)+144))
	c = e + base.I32_trunc_sat_f64_u(u)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = t
	o = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[145])))
	if g != 0 {
		goto c
	}
	p = Fn10115(m, 758608)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(p)
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9394(m, b+96, b+48, 2504976, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto e
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2224
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(g)
	goto d
e:
	E = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto f
}
func Fn8523(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, s, t, u, g, d, c, v, e, f, w, h, i, j int32
	var x, y, z int32
	var k, A, B, l, C, D, E, F, G, n int64
	var o, p, H float64
	q = m.G0
	b = q - 2128
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(r-(b+48)) < 131073 {
		goto d
	}
	Fn8678(m, b+48)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
d:
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(k+-1) {
		goto f
	}
	o = *(*float64)(unsafe.Add(a, uint32(l2)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
a:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	m.G0 = b + 2128
	return
b:
	return
g:
	Fn10017(m, 42, 96824)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if u == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = 0
	l = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = l
	g = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	H = *(*float64)(unsafe.Add(a, uint32(l1)))
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if C == l {
		goto h
	}
	c = g
i:
	if c == 0 {
		e = g
		goto j
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(d+c)+6)))
	e = v
j:
	if e == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(d+e<<2&28)+uint32(_consts[146])))
	if int32(uint32(f)>>16) != e {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(d+c)+12))
	h = d + w
	i = f & 65535
	j = i << 3
	*(*int64)(unsafe.Add(a, uint32(h+j+f&65528)+8)) = 0
	x = 7
	*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))) = uint8(x)
	Fn10056(m, c)
	a = m.M
	goto a
f:
	if k == 0 {
		goto c
	}
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	t = Fn10003(m, b+32)
	a = m.M
	if t != 0 {
		goto a
	}
	goto c
h:
	c = base.I32_trunc_sat_f64_u(H)
	goto i
e:
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn9166(m, b+2112, b+16, 430920, b, 4172640, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn8535(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, e, f, n, c, o, g, p, q, r int32
	var s, t, u float64
	var h, d, v, w, i, x, y, z, A, B, C, D, E, F int64
	j = m.G0
	b = j - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+176)) < 131073 {
		goto b
	}
	Fn8678(m, b+176)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	f = e + l1
	s = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[147])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = s
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[148]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	Fn9881(m, b+144, b+80, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+144))
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	Fn9120(m, b+144, 2)
	a = m.M
	u = *(*float64)(unsafe.Add(a, uint32(b)+144))
	c = e + base.I32_trunc_sat_f64_u(u)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = t
	o = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[149])))
	if g != 0 {
		goto c
	}
	p = Fn10115(m, 759544)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(p)
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9394(m, b+96, b+48, 2507784, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto e
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2224
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(g)
	goto d
e:
	E = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto f
}
func Fn8565(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, k, l, d, n, o, p int32
	var c, e, q, r, s, t, u, f, v, w, x, y, z, A, B, C int64
	var D int64
	var E, F, G float64
	g = m.G0
	b = g - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-(b+160)) < 131073 {
		goto b
	}
	Fn8678(m, b+160)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	e = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if e == c {
		goto c
	}
	if e != 7 {
		goto d
	}
	E = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(E) == 0 {
		goto c
	}
d:
	q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = r
	Fn10157(m, b+96, b+80, 317016, 3700320)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = s
	F = *(*float64)(unsafe.Add(a, uint32(b)+96))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = F
	t = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	Fn10157(m, b+128, b+64, 428544, 3700392)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	d = l + l1
	f = int64(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	G = *(*float64)(unsafe.Add(a, uint32(d)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	v = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	Fn9900(m, b+112, b+48, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto e
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2208
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	C = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	goto f
}
func Fn8586(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, e, f, n, c, o, g, p, q, r int32
	var s, t, u float64
	var h, d, v, w, i, x, y, z, A, B, C, D, E, F int64
	j = m.G0
	b = j - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+176)) < 131073 {
		goto b
	}
	Fn8678(m, b+176)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	f = e + l1
	s = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[150])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = s
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[151]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	Fn9881(m, b+144, b+80, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+144))
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	Fn9120(m, b+144, 2)
	a = m.M
	u = *(*float64)(unsafe.Add(a, uint32(b)+144))
	c = e + base.I32_trunc_sat_f64_u(u)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = t
	o = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[152])))
	if g != 0 {
		goto c
	}
	p = Fn10115(m, 759520)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(p)
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9394(m, b+96, b+48, 2507712, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto e
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2224
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(g)
	goto d
e:
	E = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto f
}
func Fn8637(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, b, n, o, f, d, c, p, g, q, r, s, t int32
	var h, i, u, j, e, v, w, x, k, y, z, A, B, C, D int64
	var E, F, G float64
	l = m.G0
	b = l - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(n-(b+144)) < 131073 {
		goto a
	}
	Fn8678(m, b+144)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	d = Fn10114(m, l1, 2)
	a = m.M
	c = f + d
	E = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = E
	i = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(i)
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto c
	}
	Fn10056(m, d)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	g = f + p
	u = int64(*(*uint8)(unsafe.Add(a, uint32(g)+3904)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	F = *(*float64)(unsafe.Add(a, uint32(g)+3896))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = F
	q = *(*int32)(unsafe.Add(a, _consts[11]))
	r = Fn10113(m, q+7190, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(r)
	j = 6
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	v = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	Fn9870(m, b+128, b+64, b+48, b+32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+128))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = G
	k = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto d
	}
	Fn10056(m, d)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if t == 0 {
		goto e
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2192
	return
b:
	return
e:
	C = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	goto f
}
func Fn8663(m *base.Module, l0 float64, l1 float64) float64 {
	var n, i, j, q, a, b, o, g, k, y, c, r, z, s, A, B float64
	var p, h, l, C, d, t, D, u, E, F, G, e, v, H, w, I float64
	var J, f float64
	var x int32
	n = math.Float64frombits(uint64(0x7ff0000000000000))
	i = base.F64_abs(l0)
	if base.F64_eq(i, n) != 0 {
		f = n
		goto a
	}
	j = base.F64_abs(l1)
	if base.F64_eq(j, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		f = n
		goto a
	}
	q = math.Float64frombits(uint64(0x7ff8000000000000))
	if base.F64_ne(l0, l0) != 0 {
		f = q
		goto a
	}
	if base.F64_ne(l1, l1) != 0 {
		f = q
		goto a
	}
	x = base.F64_gt(j, i)
	if x != 0 {
		goto b
	}
	a = i
c:
	if x != 0 {
		goto d
	}
	b = j
e:
	if base.F64_eq(b, float64(0)) != 0 {
		f = a
		goto a
	}
	if base.F64_eq(base.F64_sub(a, b), a) != 0 {
		f = a
		goto a
	}
	if base.F64_gt(a, float64(9.480751908109176e+153)) == 0 {
		goto f
	}
	o = float64(4.6841138145405905e-170)
	g = base.F64_mul(a, o)
	k = base.F64_mul(b, o)
	y = Fn8646(m, g, g, base.F64_mul(k, k))
	c = base.F64_sqrt(y)
	r = base.F64_mul(c, c)
	z = Fn8646(m, c, c, base.F64_neg(r))
	s = base.F64_mul(g, g)
	A = Fn8646(m, base.F64_neg(k), k, base.F64_sub(r, s))
	B = Fn8646(m, g, g, base.F64_neg(s))
	return base.F64_div(base.F64_sub(c, base.F64_div(base.F64_sub(base.F64_add(z, A), B), base.F64_add(c, c))), o)
a:
	return f
b:
	a = j
	goto c
d:
	b = i
	goto e
f:
	if base.F64_lt(b, float64(1.4916681462400413e-154)) != 0 {
		p = float64(4.6841138145405905e-170)
		h = base.F64_div(a, p)
		l = base.F64_div(b, p)
		C = Fn8646(m, h, h, base.F64_mul(l, l))
		d = base.F64_sqrt(C)
		t = base.F64_mul(d, d)
		D = Fn8646(m, d, d, base.F64_neg(t))
		u = base.F64_mul(h, h)
		E = Fn8646(m, base.F64_neg(l), l, base.F64_sub(t, u))
		F = Fn8646(m, h, h, base.F64_neg(u))
		return base.F64_mul(base.F64_sub(d, base.F64_div(base.F64_sub(base.F64_add(D, E), F), base.F64_add(d, d))), p)
	}
	G = Fn8646(m, a, a, base.F64_mul(b, b))
	e = base.F64_sqrt(G)
	v = base.F64_mul(e, e)
	H = Fn8646(m, e, e, base.F64_neg(v))
	w = base.F64_mul(a, a)
	I = Fn8646(m, base.F64_neg(b), b, base.F64_sub(v, w))
	J = Fn8646(m, a, a, base.F64_neg(w))
	f = base.F64_sub(e, base.F64_div(base.F64_sub(base.F64_add(H, I), J), base.F64_add(e, e)))
	goto a
}
func Fn8824(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, o, b, g, h, e, p, q, r, s, i, t int32
	var d, u, v, c, j, f, w, x, y, z, A int64
	var B, k, l float64
	n = 0
	d = 0
	o = m.G0
	b = o - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	g = Fn10106(m, n, 4)
	a = m.M
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	B = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = h + base.I32_trunc_sat_f64_u(B)
e:
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	Fn9207(m, b+64, b+32)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(q) < 3 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(r) <= 2 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = *(*int64)(unsafe.Add(a, uint32(h+s)+16))
	if c == 0 {
		goto a
	}
	if 18444492273895866367 < uint64(c) {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
b:
	f = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	w = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	if 1 < uint64(f+-1) {
		goto h
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+48))
	l = float64(0)
	if base.F64_gt(k, l)|base.F64_lt(k, l) == 1 {
		goto c
	}
d:
	z = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	Fn10120(m, b+80, g, b)
	a = m.M
	goto e
f:
	return
a:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j
	goto b
g:
	if c&4398046511104 != 0 {
		i = b + 80
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto b
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(g)
	m.G0 = b + 96
	return
h:
	if f == 0 {
		goto d
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	t = Fn10003(m, b+16)
	a = m.M
	if t == 0 {
		goto d
	}
	goto c
	goto c
}
func Fn8835(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, x, d, y, j, h, k, l, n, b, z, o, g, i, e, A int32
	var B, C, D, E, F, G, f, p, q, H, I, r, s, J int32
	var c, t, u float64
	var K, v int64
	_, _ = w, J
	w = 0
	x = m.G0
	d = x - 16
	m.G0 = d
	y = *(*int32)(unsafe.Add(a, _consts[153]))
	j = (y + l1) << 3
	h = *(*int32)(unsafe.Add(a, _consts[154]))
	if j <= h {
		goto d
	}
	if h != 0 {
		goto e
	}
	c = float64(4096)
f:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto b
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto b
	}
	n = base.I32_trunc_sat_f64_s(c)
g:
	b = n
h:
	if b < j {
		b = b << 1
		goto h
	}
	if uint32(b) < 8193 {
		goto i
	}
	z = Fn10019(m, b, 0)
	a = m.M
	f = z
a:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 195
	p = 2147483647
	if uint32(f) < uint32(p) {
		goto j
	}
	q = p
k:
	*(*float64)(unsafe.Add(a, uint32(d))) = base.F64_convert_i32_u(q)
	K = *(*int64)(unsafe.Add(a, uint32(d)+8))
	t = *(*float64)(unsafe.Add(a, uint32(d)))
	u = *(*float64)(unsafe.Add(a, _consts[155]))
	if base.F64_eq(u, float64(0)) != 0 {
		goto c
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[153]))
	r = I << 3
	if r == H {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, s+base.I32_trunc_sat_f64_u(t), s+base.I32_trunc_sat_f64_u(u), r)
c:
	*(*int64)(unsafe.Add(a, _consts[156])) = K
	J = 0
	*(*float64)(unsafe.Add(a, _consts[155])) = t
	*(*int32)(unsafe.Add(a, _consts[154])) = b
d:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	m.G0 = d + 16
	return
b:
	if base.F64_lt(c, float64(0)) != 0 {
		goto l
	}
	k = 2147483647
m:
	if base.F64_ne(c, c) != 0 {
		goto n
	}
	l = k
o:
	n = l
	goto g
e:
	c = base.F64_convert_i32_s(h)
	goto f
l:
	k = -2147483648
	goto m
n:
	l = 0
	goto o
i:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b+7)>>3))+uint32(_consts[157]))))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(o<<1)+uint32(_consts[158]))))
	i = o * 12
	e = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[159])))
	A = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[160])))
	if uint32(A) <= uint32(e) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[159]))) = e + g
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[161]))
	D = 254
	*(*uint8)(unsafe.Add(a, uint32(C+int32(uint32(e)>>4)))) = uint8(D)
	if g == B {
		f = e
		goto a
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, F+e, E, g)
	f = e
	goto a
p:
	G = Fn10019(m, g, 0)
	a = m.M
	f = G
	goto a
j:
	q = f
	goto k
}
func Fn8880(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var I, b, d, l, f, c, J, K, n, L, N, O, P, o, p, q int32
	var r, Q, R, S, s, g, t, T, u, v, e, U, V, W, w, x int32
	var y, z, X, Y, Z, A, h, B, C, D, i int32
	var E, aa, ab, F, j, G, ac, ad, k float64
	var H, ae, af, ag, ah int64
	_, _ = O, V
	I = m.G0
	b = I - 32
	m.G0 = b
	E = float64(1)
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	aa = *(*float64)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(aa))))
	if l <= l2 {
		k = E
		goto b
	}
	ab = *(*float64)(unsafe.Add(a, uint32(l3)))
	F = float64(0)
	j = *(*float64)(unsafe.Add(a, uint32(l4)))
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	f = l2
c:
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	c = Fn8881(m, b+16, f)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto d
	}
	if 3 <= uint64(H) {
		goto e
	}
	G = float64(0)
	n = base.B2i32(1 < uint64(H+-1)) | (base.F64_gt(j, G) | base.F64_lt(j, G) ^ 1)
f:
	if 11171 < uint32(c+-44032) {
		goto g
	}
	if n != 0 {
		goto a
	}
g:
	if c < 196608 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, _consts[162]))
	g = L
i:
	t = *(*int32)(unsafe.Add(a, uint32(d+g)))
	if t == 0 {
		goto j
	}
	if base.F64_eq(ab, F)&base.F64_ne(j, F) == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, _consts[162]))
	u = g
	v = t
k:
	if v&768 != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d+u)+4))
	if 196607 < e {
		h = T
		goto l
	}
	if e < 196608 {
		goto m
	}
	U = *(*int32)(unsafe.Add(a, _consts[162]))
	A = U
n:
	h = A
l:
	B = *(*int32)(unsafe.Add(a, uint32(d+h)))
	if B != 0 {
		u = h
		v = B
		goto k
	}
j:
	C = f + base.B2i32(65535 < c)
	D = C + 1
	if D < C {
		goto o
	}
	i = D
p:
	if i < l {
		f = i
		goto c
	}
	k = E
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = k
	m.G0 = b + 32
	return
q:
	k = float64(0)
	goto b
d:
	return
e:
	ag = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	K = Fn10003(m, b)
	a = m.M
	n = base.B2i32(K == 0)
	goto f
a:
	goto q
h:
	if c < 196608 {
		goto r
	}
	N = *(*int32)(unsafe.Add(a, _consts[162]))
	s = N
s:
	g = s
	goto i
r:
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = *(*float64)(unsafe.Add(a, _consts[163]))
	o = base.I32_trunc_sat_f64_u(ac)
	p = 2147483647
	if uint32(o) < uint32(p) {
		goto t
	}
	q = p
u:
	r = P + q
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(r+c>>8))))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(r+Q<<9+c<<1&510+768))))
	S = *(*int32)(unsafe.Add(a, _consts[162]))
	s = R<<2 + S
	goto s
t:
	q = o
	goto u
m:
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[1]))
	ad = *(*float64)(unsafe.Add(a, _consts[163]))
	w = base.I32_trunc_sat_f64_u(ad)
	x = 2147483647
	if uint32(w) < uint32(x) {
		goto v
	}
	y = x
w:
	z = W + y
	X = int32(*(*uint8)(unsafe.Add(a, uint32(z+e>>8))))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(z+X<<9+e<<1&510+768))))
	Z = *(*int32)(unsafe.Add(a, _consts[162]))
	A = Y<<2 + Z
	goto n
v:
	y = w
	goto w
o:
	i = 2147483647
	goto p
}
func Fn8942(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, b, g, u, v, w, h, i, j, x, y, c, d, z, A, k int32
	var l, n, B, C, e, f, D, E, F, G int32
	var o, H, I, J, K, L, N, O, P, Q, R, S, T, p, q, U int64
	var V, W, X, r, s, Y, Z, aa, ab, ac, ad int64
	var ae, af, ag, ah, ai float64
	t = m.G0
	b = t - 224
	m.G0 = b
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = o
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g&-129 == 67 {
		goto b
	}
	if g < 6 {
		goto b
	}
	ae = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(g == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ae) == 0) != 0 {
		goto b
	}
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = I
	Fn9172(m, b+208, b+160)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 6 {
		goto d
	}
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = P
	Fn8920(m, l0, b+144, b+128, b+112)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	m.G0 = b + 224
	return
b:
	Fn10017(m, 42, 60032)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = T
	h = b + 192
	i = b + 96
	j = b + 80
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	c = Fn10114(m, x, 2)
	a = m.M
	d = y + c
	af = *(*float64)(unsafe.Add(a, uint32(i)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = af
	p = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(p)
	if uint32(base.I32_wrap_i64(p)) < 3 {
		goto e
	}
	Fn10056(m, c)
	a = m.M
e:
	ag = *(*float64)(unsafe.Add(a, uint32(j)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = ag
	q = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(q)
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto f
	}
	Fn10056(m, c)
	a = m.M
f:
	z = *(*int32)(unsafe.Add(a, _consts[164]))
	A = Fn10113(m, z+9, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(A)
	U = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	k = b + 176
	l = b + 64
	n = b + 48
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	e = Fn10114(m, B, 2)
	a = m.M
	f = C + e
	ah = *(*float64)(unsafe.Add(a, uint32(l)))
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = ah
	r = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(r)
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto g
	}
	Fn10056(m, e)
	a = m.M
g:
	ai = *(*float64)(unsafe.Add(a, uint32(n)))
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = ai
	s = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(s)
	if uint32(base.I32_wrap_i64(s)) < 3 {
		goto h
	}
	Fn10056(m, e)
	a = m.M
h:
	D = *(*int32)(unsafe.Add(a, _consts[164]))
	E = Fn10113(m, D+11, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_convert_i32_u(E)
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	Fn8920(m, l0, b+32, b+16, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn9229(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var w, b, f, x, y, z, j, k, c, l, n, A, o, p, g, d int32
	var B, C, D, E, e, q, r, h, i, s, F, t, G, H, I, J int32
	var K, L, N, O int32
	var P, Q, R, u float64
	var S, T, U, V, W, X, Y, v, Z, aa, ab, ac, ad, ae, af, ag int64
	var ah, ai int64
	w = m.G0
	b = w - 96
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f == 7 {
		goto e
	}
	if f == 67 {
		goto b
	}
	if f != 0 {
		goto c
	}
	Fn10017(m, 42, 46152)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 46152)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G != 0 {
		goto g
	}
	v = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l3))) = v
g:
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aa
	Fn9439(m, b+80, b+48)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ac
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	R = *(*float64)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(I+base.I32_trunc_sat_f64_u(R))))
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ae
	K = Fn9197(m, b+32, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	N = Fn8935(m, b+16, b, K)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if N != -1 {
		goto h
	}
	u = float64(0)
i:
	*(*float64)(unsafe.Add(a, uint32(l0))) = u
	m.G0 = b + 96
	return
c:
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if S&4294967167 != 67 {
		goto j
	}
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = U
k:
	X = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l1))) = Y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if z != 195 {
		goto b
	}
	Q = *(*float64)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	k = j + base.I32_trunc_sat_f64_u(Q)
	c = *(*int32)(unsafe.Add(a, uint32(k)))
	l = c << 1
	n = l + 6
	if uint32(n) < 8193 {
		goto l
	}
	A = Fn10019(m, n, 67)
	a = m.M
	e = A
d:
	q = j + e
	*(*int32)(unsafe.Add(a, uint32(q))) = c
	if c == 0 {
		goto m
	}
	r = 4
	h = q + r
	i = k + r
	s = c
n:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(F)
	t = s + -1
	if t != 0 {
		h = h + 2
		i = i + 1
		s = t
		goto n
	}
m:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_u(e)
	goto b
e:
	P = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(P) == 0 {
		goto f
	}
	goto c
a:
	return
j:
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	Fn9072(m, b+80, b+64)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto k
l:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l+13)>>3))+uint32(_consts[157]))))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(o<<1)+uint32(_consts[158]))))
	g = o * 12
	d = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[159])))
	B = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[160])))
	if !(uint32(B) <= uint32(d)) {
		*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[159]))) = d + p
		C = *(*int32)(unsafe.Add(a, _consts[161]))
		D = 67
		*(*uint8)(unsafe.Add(a, uint32(C+int32(uint32(d)>>4)))) = uint8(D)
		e = d
		goto d
	}
	E = Fn10019(m, p, 67)
	a = m.M
	e = E
	goto d
h:
	u = float64(1)
	goto i
}
func Fn9260(m *base.Module, l0 int32) int32 {
	a := m.M
	var a3, r, b, s, a4, U, a5, a6, a7, V, W, D, E, a8, t, c int32
	var u, a9, X, ba, bb, bc, Y, Z, F, G, aa, v, ab, bd, ac, H int32
	var ad, be, ae, af, I, ag, ah, ai, bf, bg, aj, ak, al, j, d, w int32
	var am, an, ao, ap, J, aq, bh, x, e, y, bi, ar, bj, bk, bl, as int32
	var at, K, L, au, z, av, bm, aw, N, ax, bn, ay, az, O, aA, aB int32
	var aC, bo, bp, aD, aE, aF, k, g, aG, aH, P, aI, aJ, aK, bq, br int32
	var A, f, B, bs, aL, bt, bu, bv, aM, aN, Q, R, aO, C, aP, bw int32
	var aQ, S, aR, bx, aS, aT, T, aU, aV, aW, by, bz, aX, aY, aZ, l int32
	var h, a0, a1, a2, n int32
	var bA, bB, bC, bD, bE, o, bF, bG, i, bH, bI, bJ, p, bK, bL, bM float64
	var bN, bO, q, bP float64
	_, _, _, _ = a3, a8, bh, br
	a3 = 0
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	bA = *(*float64)(unsafe.Add(a, _consts[165]))
	b = r + l0*24 + base.I32_trunc_sat_f64_u(bA)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch s + -1 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		n = 1
		goto d
	default:
	}
	if s&251 == 0 {
		goto h
	}
	if s&253 == 5 {
		goto h
	}
	switch s + -6 {
	case 0, 3:
		goto v
	default:
		n = 0
	case 2:
		goto w
	case 4:
		goto x
	}
d:
	return n
h:
	return 0
u:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if a5 != 0 {
		goto y
	}
	return 65535
t:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 65535 < a4 {
		goto z
	}
	U = 1
A:
	return U
z:
	U = 2
	goto A
y:
	bB = *(*float64)(unsafe.Add(a, _consts[155]))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(r+base.I32_trunc_sat_f64_u(bB)+a6<<3)))
	if 65535 < a7 {
		goto B
	}
	V = 1
C:
	return V
B:
	V = 2
	goto C
x:
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aK == aJ {
		n = aJ
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	br = 0
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	bM = *(*float64)(unsafe.Add(a, _consts[165]))
	f = A + bq*24 + base.I32_trunc_sat_f64_u(bM)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch B + -1 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		l = 1
		goto e
	default:
	}
	if B&251 == 0 {
		goto i
	}
	if B&253 == 5 {
		goto i
	}
	switch B + -6 {
	case 0, 3:
		goto F
	default:
		l = 0
	case 2:
		goto G
	case 4:
		goto H
	}
e:
	h = l
a:
	a0 = h * aK
	a1 = 65535
	if a0 < a1 {
		goto I
	}
	a2 = a1
J:
	n = a2
	goto d
v:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ap == -1 {
		n = 0
		goto d
	}
	J = ap
	aq = 0
K:
	bh = 0
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	bH = *(*float64)(unsafe.Add(a, _consts[165]))
	e = x + J*24 + base.I32_trunc_sat_f64_u(bH)
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch y + -1 {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		k = 1
		goto f
	default:
	}
	if y&251 == 0 {
		goto j
	}
	if y&253 == 5 {
		goto j
	}
	switch y + -6 {
	case 0, 3:
		goto N
	default:
		k = 0
	case 2:
		goto O
	case 4:
		goto P
	}
f:
	g = k
b:
	aG = g + aq
	aH = 65535
	if aG < aH {
		goto Q
	}
	P = aH
R:
	bL = *(*float64)(unsafe.Add(a, _consts[165]))
	aI = *(*int32)(unsafe.Add(a, uint32(r+J*24+base.I32_trunc_sat_f64_u(bL))+16))
	if aI != -1 {
		J = aI
		aq = P
		goto K
	}
	n = P
	goto d
w:
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if W == -1 {
		goto k
	}
	D = W
	E = 65535
S:
	a8 = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	bC = *(*float64)(unsafe.Add(a, _consts[165]))
	c = t + D*24 + base.I32_trunc_sat_f64_u(bC)
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch u + -1 {
	case 0:
		goto T
	case 1:
		goto U
	case 2:
		j = 1
		goto g
	default:
	}
	if u&251 == 0 {
		goto l
	}
	if u&253 == 5 {
		goto l
	}
	switch u + -6 {
	case 0, 3:
		goto V
	default:
		j = 0
	case 2:
		goto W
	case 4:
		goto X
	}
g:
	d = j
c:
	if d < E {
		goto Y
	}
	w = E
Z:
	bG = *(*float64)(unsafe.Add(a, _consts[165]))
	am = *(*int32)(unsafe.Add(a, uint32(r+D*24+base.I32_trunc_sat_f64_u(bG))+16))
	if am != -1 {
		D = am
		E = w
		goto S
	}
	if w == 65535 {
		goto k
	}
	i = base.F64_convert_i32_s(w)
aa:
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto m
	}
	return base.I32_trunc_sat_f64_s(i)
k:
	i = float64(0)
	goto aa
l:
	d = 0
	goto c
U:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ba != 0 {
		goto ab
	}
	d = 65535
	goto c
T:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 65535 < a9 {
		goto ac
	}
	X = 1
ad:
	d = X
	goto c
ac:
	X = 2
	goto ad
ab:
	bD = *(*float64)(unsafe.Add(a, _consts[155]))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(t+base.I32_trunc_sat_f64_u(bD)+bb<<3)))
	if 65535 < bc {
		goto ae
	}
	Y = 1
af:
	d = Y
	goto c
ae:
	Y = 2
	goto af
X:
	ah = 0
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ai == ah {
		j = ah
		goto g
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bg = Fn9260(m, bf)
	a = m.M
	aj = bg * ai
	ak = 65535
	if aj < ak {
		goto ag
	}
	al = ak
ah:
	j = al
	goto g
V:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ac == -1 {
		j = 0
		goto g
	}
	H = ac
	ad = 0
ai:
	be = Fn9260(m, H)
	a = m.M
	ae = be + ad
	af = 65535
	if ae < af {
		goto aj
	}
	I = af
ak:
	bF = *(*float64)(unsafe.Add(a, _consts[165]))
	ag = *(*int32)(unsafe.Add(a, uint32(t+H*24+base.I32_trunc_sat_f64_u(bF))+16))
	if ag != -1 {
		H = ag
		ad = I
		goto ai
	}
	j = I
	goto g
W:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Z == -1 {
		goto n
	}
	F = Z
	G = 65535
al:
	aa = Fn9260(m, F)
	a = m.M
	if aa < G {
		goto am
	}
	v = G
an:
	bE = *(*float64)(unsafe.Add(a, _consts[165]))
	ab = *(*int32)(unsafe.Add(a, uint32(t+F*24+base.I32_trunc_sat_f64_u(bE))+16))
	if ab != -1 {
		F = ab
		G = v
		goto al
	}
	if v == 65535 {
		goto n
	}
	o = base.F64_convert_i32_s(v)
ao:
	if base.F64_gt(o, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(o, float64(2.147483648e+09)) == 0 {
		goto o
	}
	d = base.I32_trunc_sat_f64_s(o)
	goto c
n:
	o = float64(0)
	goto ao
am:
	v = aa
	goto an
o:
	bd = Fn10005(m, o)
	a = m.M
	d = bd
	goto c
aj:
	I = ae
	goto ak
ag:
	al = aj
	goto ah
Y:
	w = d
	goto Z
m:
	if base.F64_lt(i, float64(0)) != 0 {
		goto ap
	}
	an = 2147483647
aq:
	if base.F64_ne(i, i) != 0 {
		goto ar
	}
	ao = an
as:
	return ao
ap:
	an = -2147483648
	goto aq
ar:
	ao = 0
	goto as
j:
	g = 0
	goto b
M:
	bj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bj != 0 {
		goto at
	}
	g = 65535
	goto b
L:
	bi = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if 65535 < bi {
		goto au
	}
	ar = 1
av:
	g = ar
	goto b
au:
	ar = 2
	goto av
at:
	bI = *(*float64)(unsafe.Add(a, _consts[155]))
	bk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(x+base.I32_trunc_sat_f64_u(bI)+bk<<3)))
	if 65535 < bl {
		goto aw
	}
	as = 1
ax:
	g = as
	goto b
aw:
	as = 2
	goto ax
P:
	aB = 0
	aC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aC == aB {
		k = aB
		goto f
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bp = Fn9260(m, bo)
	a = m.M
	aD = bp * aC
	aE = 65535
	if aD < aE {
		goto ay
	}
	aF = aE
az:
	k = aF
	goto f
N:
	aw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aw == -1 {
		k = 0
		goto f
	}
	N = aw
	ax = 0
aA:
	bn = Fn9260(m, N)
	a = m.M
	ay = bn + ax
	az = 65535
	if ay < az {
		goto aB
	}
	O = az
aC:
	bK = *(*float64)(unsafe.Add(a, _consts[165]))
	aA = *(*int32)(unsafe.Add(a, uint32(x+N*24+base.I32_trunc_sat_f64_u(bK))+16))
	if aA != -1 {
		N = aA
		ax = O
		goto aA
	}
	k = O
	goto f
O:
	at = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if at == -1 {
		goto p
	}
	K = at
	L = 65535
aD:
	au = Fn9260(m, K)
	a = m.M
	if au < L {
		goto aE
	}
	z = L
aF:
	bJ = *(*float64)(unsafe.Add(a, _consts[165]))
	av = *(*int32)(unsafe.Add(a, uint32(x+K*24+base.I32_trunc_sat_f64_u(bJ))+16))
	if av != -1 {
		K = av
		L = z
		goto aD
	}
	if z == 65535 {
		goto p
	}
	p = base.F64_convert_i32_s(z)
aG:
	if base.F64_gt(p, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(p, float64(2.147483648e+09)) == 0 {
		goto q
	}
	g = base.I32_trunc_sat_f64_s(p)
	goto b
p:
	p = float64(0)
	goto aG
aE:
	z = au
	goto aF
q:
	bm = Fn10005(m, p)
	a = m.M
	g = bm
	goto b
aB:
	O = ay
	goto aC
ay:
	aF = aD
	goto az
Q:
	P = aG
	goto R
i:
	h = 0
	goto a
E:
	bt = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bt != 0 {
		goto aH
	}
	h = 65535
	goto a
D:
	bs = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if 65535 < bs {
		goto aI
	}
	aL = 1
aJ:
	h = aL
	goto a
aI:
	aL = 2
	goto aJ
aH:
	bN = *(*float64)(unsafe.Add(a, _consts[155]))
	bu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(A+base.I32_trunc_sat_f64_u(bN)+bu<<3)))
	if 65535 < bv {
		goto aK
	}
	aM = 1
aL:
	h = aM
	goto a
aK:
	aM = 2
	goto aL
H:
	aV = 0
	aW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aW == aV {
		l = aV
		goto e
	}
	by = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bz = Fn9260(m, by)
	a = m.M
	aX = bz * aW
	aY = 65535
	if aX < aY {
		goto aM
	}
	aZ = aY
aN:
	l = aZ
	goto e
F:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aQ == -1 {
		l = 0
		goto e
	}
	S = aQ
	aR = 0
aO:
	bx = Fn9260(m, S)
	a = m.M
	aS = bx + aR
	aT = 65535
	if aS < aT {
		goto aP
	}
	T = aT
aQ:
	bP = *(*float64)(unsafe.Add(a, _consts[165]))
	aU = *(*int32)(unsafe.Add(a, uint32(A+S*24+base.I32_trunc_sat_f64_u(bP))+16))
	if aU != -1 {
		S = aU
		aR = T
		goto aO
	}
	l = T
	goto e
G:
	aN = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aN == -1 {
		goto r
	}
	Q = aN
	R = 65535
aR:
	aO = Fn9260(m, Q)
	a = m.M
	if aO < R {
		goto aS
	}
	C = R
aT:
	bO = *(*float64)(unsafe.Add(a, _consts[165]))
	aP = *(*int32)(unsafe.Add(a, uint32(A+Q*24+base.I32_trunc_sat_f64_u(bO))+16))
	if aP != -1 {
		Q = aP
		R = C
		goto aR
	}
	if C == 65535 {
		goto r
	}
	q = base.F64_convert_i32_s(C)
aU:
	if base.F64_gt(q, float64(-2.147483649e+09)) == 0 {
		goto s
	}
	if base.F64_lt(q, float64(2.147483648e+09)) == 0 {
		goto s
	}
	h = base.I32_trunc_sat_f64_s(q)
	goto a
r:
	q = float64(0)
	goto aU
aS:
	C = aO
	goto aT
s:
	bw = Fn10005(m, q)
	a = m.M
	h = bw
	goto a
aP:
	T = aS
	goto aQ
aM:
	aZ = aX
	goto aN
I:
	a2 = a0
	goto J
}
func Fn9485(m *base.Module, l0 int32) int32 {
	a := m.M
	var aD, b, aE, e, o, F, s, t, G, u, H, c, I, J, K, L int32
	var N, O, p, v, P, aF, w, x, Q, R, S, y, aG, aH, aI, T int32
	var U, aJ, aK, z, A, aL, V, W, X, Y, Z, q, aa, B, r, f int32
	var aM, aN, ab, aO, aP, aQ, g, aR, ac, C, aS, ad, h, aT, aU, ae int32
	var af, aV, aW, aX, ag, ah, ai, aj, aY, aZ, ak, i, d, al, a0, a1 int32
	var j, a2, am, D, a3, an, k, a4, a5, ao, ap, a6, a7, a8, a9, aq int32
	var ar, as, at, ba, bb, au, E int32
	var bc, bd, av, be, l, aw, ax, bf, n, ay, az, bg float64
	var bh, aA, bi, aB, bj, aC int64
	_, _, _, _, _, _, _, _, _, _, _, _ = aG, aJ, aK, aL, aP, aV, aW, aY, a0, a6, a7, ba
	aD = m.G0
	b = aD - 16
	m.G0 = b
	bc = *(*float64)(unsafe.Add(a, _consts[166]))
	if base.F64_ne(bc, float64(0)) != 0 {
		goto g
	}
	aE = m.G0
	e = aE - 16
	m.G0 = e
	bd = *(*float64)(unsafe.Add(a, _consts[166]))
	if base.F64_ne(bd, float64(0)) != 0 {
		goto h
	}
	o = 0
	*(*int32)(unsafe.Add(a, _consts[167])) = o
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	s = F + 29492
	t = o
	G = o
	u = o
i:
	H = int32(*(*int8)(unsafe.Add(a, uint32(s+t))))
	c = int32(int64(H&127<<(uint(u)%32)) | int64(G))
	I = t + 1
	if H < 0 {
		t = I
		G = c
		u = u + 7
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[167])) = I
	Fn8829(m, e, c*5)
	a = m.M
	bh = *(*int64)(unsafe.Add(a, uint32(e)+8))
	av = *(*float64)(unsafe.Add(a, uint32(e)))
	if c < 1 {
		goto j
	}
	J = base.I32_trunc_sat_f64_u(av)
	K = 2147483647
	if uint32(J) < uint32(K) {
		goto k
	}
	L = K
l:
	N = F + L
	O = 0
	p = O
	v = O
m:
	*(*int32)(unsafe.Add(a, uint32(N+p<<2))) = v
	P = 0
	aF = *(*int32)(unsafe.Add(a, _consts[167]))
	w = P
	x = aF
	Q = P
n:
	R = int32(*(*int8)(unsafe.Add(a, uint32(s+x))))
	S = int32(int64(R&127<<(uint(w)%32)) | int64(Q))
	y = x + 1
	if R < 0 {
		w = w + 7
		x = y
		Q = S
		goto n
	}
	aG = 0
	*(*int32)(unsafe.Add(a, _consts[167])) = y
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(s+y))))
	*(*uint8)(unsafe.Add(a, uint32(N+c<<2+p))) = uint8(aH)
	aI = *(*int32)(unsafe.Add(a, _consts[167]))
	T = 1
	*(*int32)(unsafe.Add(a, _consts[167])) = aI + T
	U = p + T
	if U != c {
		p = U
		v = S + v
		goto m
	}
j:
	*(*int64)(unsafe.Add(a, _consts[168])) = bh
	aJ = 0
	*(*float64)(unsafe.Add(a, _consts[166])) = av
	*(*int32)(unsafe.Add(a, _consts[169])) = c
h:
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aA
	*(*int64)(unsafe.Add(a, uint32(b))) = aA
	m.G0 = e + 16
g:
	aK = 0
	z = *(*int32)(unsafe.Add(a, _consts[153]))
	A = *(*int32)(unsafe.Add(a, _consts[169]))
	if A < 1 {
		E = z
		goto b
	}
	aL = 0
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	be = *(*float64)(unsafe.Add(a, _consts[166]))
	W = base.I32_trunc_sat_f64_u(be)
	X = 2147483647
	if uint32(W) < uint32(X) {
		goto o
	}
	Y = X
p:
	Z = V + Y
	q = z
	aa = A
	B = Z + A<<2
	r = Z
	f = -1
q:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if int32(uint32(l0)>>(uint(aM)%32))&1 == 0 {
		goto r
	}
	if f == -1 {
		goto s
	}
	i = q
	d = f
a:
	al = aa + -1
	if al != 0 {
		q = i
		aa = al
		B = B + 1
		r = r + 4
		f = d
		goto q
	}
	if d == -1 {
		E = i
		goto b
	}
	a0 = 0
	a1 = m.G0
	j = a1 - 16
	m.G0 = j
	a2 = *(*int32)(unsafe.Add(a, _consts[153]))
	am = (a2 + 1) << 3
	D = *(*int32)(unsafe.Add(a, _consts[154]))
	if am <= D {
		goto t
	}
	if D != 0 {
		goto u
	}
	n = float64(4096)
v:
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto c
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto c
	}
	an = base.I32_trunc_sat_f64_s(n)
w:
	k = an
x:
	if k < am {
		k = k << 1
		goto x
	}
	Fn8829(m, j, k)
	a = m.M
	bj = *(*int64)(unsafe.Add(a, uint32(j)+8))
	ay = *(*float64)(unsafe.Add(a, uint32(j)))
	az = *(*float64)(unsafe.Add(a, _consts[155]))
	if base.F64_eq(az, float64(0)) != 0 {
		goto d
	}
	a4 = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[153]))
	ao = a5 << 3
	if ao == a4 {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, ap+base.I32_trunc_sat_f64_u(ay), ap+base.I32_trunc_sat_f64_u(az), ao)
d:
	*(*int64)(unsafe.Add(a, _consts[156])) = bj
	a6 = 0
	*(*float64)(unsafe.Add(a, _consts[155])) = ay
	*(*int32)(unsafe.Add(a, _consts[154])) = k
t:
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aC
	*(*int64)(unsafe.Add(a, uint32(b))) = aC
	m.G0 = j + 16
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[1]))
	a9 = *(*int32)(unsafe.Add(a, _consts[153]))
	bg = *(*float64)(unsafe.Add(a, _consts[155]))
	aq = a9<<3 + base.I32_trunc_sat_f64_u(bg)
	ar = 2147483647
	if uint32(aq) < uint32(ar) {
		goto y
	}
	as = ar
z:
	at = a8 + as
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = 1114111
	*(*int32)(unsafe.Add(a, uint32(at))) = d
	ba = 0
	bb = *(*int32)(unsafe.Add(a, _consts[153]))
	au = bb + 1
	*(*int32)(unsafe.Add(a, _consts[153])) = au
	E = au
b:
	m.G0 = b + 16
	return E - z
k:
	L = J
	goto l
o:
	Y = W
	goto p
r:
	ab = -1
	if f == ab {
		i = q
		d = ab
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(r)))
	aP = 0
	aQ = m.G0
	g = aQ - 16
	m.G0 = g
	aR = *(*int32)(unsafe.Add(a, _consts[153]))
	ac = (aR + 1) << 3
	C = *(*int32)(unsafe.Add(a, _consts[154]))
	if ac <= C {
		goto A
	}
	if C != 0 {
		goto B
	}
	l = float64(4096)
C:
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto e
	}
	ad = base.I32_trunc_sat_f64_s(l)
D:
	h = ad
E:
	if h < ac {
		h = h << 1
		goto E
	}
	Fn8829(m, g, h)
	a = m.M
	bi = *(*int64)(unsafe.Add(a, uint32(g)+8))
	aw = *(*float64)(unsafe.Add(a, uint32(g)))
	ax = *(*float64)(unsafe.Add(a, _consts[155]))
	if base.F64_eq(ax, float64(0)) != 0 {
		goto f
	}
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[153]))
	ae = aU << 3
	if ae == aT {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, af+base.I32_trunc_sat_f64_u(aw), af+base.I32_trunc_sat_f64_u(ax), ae)
f:
	*(*int64)(unsafe.Add(a, _consts[156])) = bi
	aV = 0
	*(*float64)(unsafe.Add(a, _consts[155])) = aw
	*(*int32)(unsafe.Add(a, _consts[154])) = h
A:
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aB
	*(*int64)(unsafe.Add(a, uint32(b))) = aB
	m.G0 = g + 16
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[153]))
	bf = *(*float64)(unsafe.Add(a, _consts[155]))
	ag = aX<<3 + base.I32_trunc_sat_f64_u(bf)
	ah = 2147483647
	if uint32(ag) < uint32(ah) {
		goto F
	}
	ai = ah
G:
	aj = V + ai
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = aO + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = f
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[153]))
	ak = aZ + 1
	*(*int32)(unsafe.Add(a, _consts[153])) = ak
	i = ak
	d = -1
	goto a
s:
	aN = *(*int32)(unsafe.Add(a, uint32(r)))
	i = q
	d = aN
	goto a
e:
	aS = Fn10005(m, l)
	a = m.M
	ad = aS
	goto D
B:
	l = base.F64_convert_i32_s(C)
	goto C
F:
	ai = ag
	goto G
c:
	a3 = Fn10005(m, n)
	a = m.M
	an = a3
	goto w
u:
	n = base.F64_convert_i32_s(D)
	goto v
y:
	as = aq
	goto z
}
func Fn9641(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var l, a, n, o, e, p, q, r int32
	var f float64
	var g, d, h, i, j, k, s, t, c, u, v int64
	l = m.G0
	a = l - 2288
	m.G0 = a
	if 33030144 <= uint32(a+240) {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(n-(a+240)) < 131073 {
		goto c
	}
	Fn8678(m, a+240)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	f = *(*float64)(unsafe.Add(b, uint32(l1)))
	e = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if e == 7 {
		goto e
	}
	if e != 0 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(f) == 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	u = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a))) = u
	v = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = v
	Fn8968(m, l0, a+32, a+16, a)
	b = m.M
	r = m.ExcPending
	if r == 0 {
		m.G0 = a + 2288
		return
	}
a:
	return
b:
	g = 6
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = g
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = d
	h = 7
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = h
	i = 4697652228398252032
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = i
	j = 195
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = d
	k = 4680777130093576192
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = d
	Fn9125(m, a+224, a+112, a+96, a+80, a+64)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = t
	Fn10015(m, a+48)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if base.I32_trunc_sat_f64_u(f) != 0 {
		goto d
	}
	goto b
	goto b
}
func Fn9685(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, a, i, j, k, l, n, o int32
	var d, c, e, p, q, r, s, f, g, t, u, v, w, x, y, z int64
	var A int64
	var B, C float64
	h = m.G0
	a = h - 2272
	m.G0 = a
	if 33030144 <= uint32(a+224) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[0]))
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
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = d
	c = 1
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = c
	e = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = c
	p = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = p
	q = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	Fn9874(m, a+208, a+112, a+96, a+80)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = s
	Fn9769(m, a+192, a+64)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = 1
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = f
	g = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = g
	t = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = f
	Fn9877(m, a+176, a+48, a+32)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+200))
	if v != 1 {
		goto c
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+184))
	if w != 1 {
		goto c
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 1
	B = *(*float64)(unsafe.Add(b, uint32(a)+192))
	C = *(*float64)(unsafe.Add(b, uint32(a)+176))
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_add(B, C)
d:
	m.G0 = a + 2272
	return
a:
	return
c:
	x = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a))) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = A
	Fn9558(m, l0, a+16, a)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn9762(m *base.Module) {
	a := m.M
	var g, h, b, i, j, k, l, n, d, o, p, q, r, s, t, u int32
	var v int32
	var c, e, w, x, y, f, z, A, B int64
	_, _, _ = j, t, u
	g = 0
	h = m.G0
	b = h - 64
	m.G0 = b
	i = Fn10115(m, 1197984)
	a = m.M
	j = 8
	c = 72
	*(*int64)(unsafe.Add(a, _consts[170])) = c
	*(*float64)(unsafe.Add(a, _consts[171])) = base.F64_convert_i32_u(i)
	k = Fn10115(m, 1198208)
	a = m.M
	*(*int64)(unsafe.Add(a, _consts[172])) = c
	*(*float64)(unsafe.Add(a, _consts[173])) = base.F64_convert_i32_u(k)
	l = Fn10115(m, 1198336)
	a = m.M
	*(*int64)(unsafe.Add(a, _consts[174])) = c
	*(*float64)(unsafe.Add(a, _consts[175])) = base.F64_convert_i32_u(l)
	n = Fn10115(m, 1199368)
	a = m.M
	*(*int64)(unsafe.Add(a, _consts[176])) = c
	*(*float64)(unsafe.Add(a, _consts[177])) = base.F64_convert_i32_u(n)
	d = *(*int32)(unsafe.Add(a, _consts[178]))
	o = Fn10113(m, d+130, g)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(o)
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	w = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	Fn9734(m, b+32, b+16)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, _consts[179])) = x
	q = 0
	y = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, _consts[180])) = y
	r = Fn10113(m, d+135, q)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(r)
	f = 6
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	z = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	Fn9734(m, b+32, b)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		t = 8
		A = *(*int64)(unsafe.Add(a, uint32(b)+40))
		*(*int64)(unsafe.Add(a, _consts[181])) = A
		u = 0
		B = *(*int64)(unsafe.Add(a, uint32(b)+32))
		*(*int64)(unsafe.Add(a, _consts[182])) = B
		v = Fn10115(m, 1200000)
		a = m.M
		*(*int64)(unsafe.Add(a, _consts[183])) = 72
		*(*int64)(unsafe.Add(a, _consts[184])) = 1
		*(*int64)(unsafe.Add(a, _consts[185])) = -4548894558632542208
		*(*int64)(unsafe.Add(a, _consts[186])) = 195
		*(*int64)(unsafe.Add(a, _consts[187])) = 4697905012993425408
		*(*float64)(unsafe.Add(a, _consts[188])) = base.F64_convert_i32_u(v)
		m.G0 = b + 64
		return
	}
a:
	return
}
func Fn9875(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, b, r, s, t int32
	var c, d float64
	var h, i, j, k, u, f, l, n, o, p, v, g, e, w, x, y int64
	var z int64
	q = m.G0
	b = q - 80
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r != 33 {
		goto f
	}
	c = *(*float64)(unsafe.Add(a, uint32(l3)))
	h = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	i = h + -1
	if 3 < uint64(i) {
		goto a
	}
	switch base.I32_wrap_i64(i) {
	default:
	case 1, 2:
		goto a
	case 3:
		goto g
	}
	j = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(j) {
		goto h
	}
	k = j
i:
	f = k
c:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	n = l + -1
	if 3 < uint64(n) {
		goto b
	}
	switch base.I32_wrap_i64(n) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto j
	}
	o = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(o) {
		goto k
	}
	p = o
l:
	g = p
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	Fn9895(m, l0, b+32, b+16, b, 2, b+64)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto e
	}
	m.G0 = b + 80
	return
f:
	Fn10017(m, 42, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	f = h<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto c
g:
	if base.F64_ge(c, float64(0)) == 0 {
		goto m
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto a
	}
m:
	u = Fn9997(m, c)
	a = m.M
	f = u
	goto c
h:
	k = 9221120237041090560
	goto i
b:
	g = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto d
j:
	if base.F64_ge(d, float64(0)) == 0 {
		goto n
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto b
	}
n:
	v = Fn9997(m, d)
	a = m.M
	g = v
	goto d
k:
	p = 9221120237041090560
	goto l
e:
	return
}
func Fn9888(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, f, j, k, l, n int32
	var c, d, o, p, q, r, e, s, t, u, v, w, x, y, z, A int64
	var B, C, D int64
	g = m.G0
	b = g - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-(b+208)) < 131073 {
		goto c
	}
	Fn8678(m, b+208)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f == 195 {
		goto d
	}
	if f != 67 {
		goto e
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	Fn8857(m, l0, b+96, b+80, b+64)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	m.G0 = b + 2256
	return
a:
	return
e:
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	Fn10157(m, b+192, b+48, 1236760, 6358712)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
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
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	Fn8815(m, l0, b+144, b+128, b+112)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9903(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, f, j, k, l, n int32
	var c, d, o, p, q, r, e, s, t, u, v, w, x, y, z, A int64
	var B, C, D int64
	g = m.G0
	b = g - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-(b+208)) < 131073 {
		goto c
	}
	Fn8678(m, b+208)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f == 195 {
		goto d
	}
	if f != 67 {
		goto e
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	Fn9231(m, l0, b+96, b+80, b+64)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	m.G0 = b + 2256
	return
a:
	return
e:
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	Fn10157(m, b+192, b+48, 1236808, 6360080)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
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
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	Fn9205(m, l0, b+144, b+128, b+112)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9913(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, f, j, k, l, n int32
	var c, d, o, p, q, r, e, s, t, u, v, w, x, y, z, A int64
	var B, C, D int64
	g = m.G0
	b = g - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-(b+208)) < 131073 {
		goto c
	}
	Fn8678(m, b+208)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f == 195 {
		goto d
	}
	if f != 67 {
		goto e
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	Fn9228(m, l0, b+96, b+80, b+64)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	m.G0 = b + 2256
	return
a:
	return
e:
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	Fn10157(m, b+192, b+48, 1236856, 6360944)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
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
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	Fn9196(m, l0, b+144, b+128, b+112)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9937(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, f, j, k, l, n int32
	var c, d, o, p, q, r, e, s, t, u, v, w, x, y, z, A int64
	var B, C, D int64
	g = m.G0
	b = g - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-(b+208)) < 131073 {
		goto c
	}
	Fn8678(m, b+208)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f == 195 {
		goto d
	}
	if f != 67 {
		goto e
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	Fn9566(m, l0, b+96, b+80, b+64)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	m.G0 = b + 2256
	return
a:
	return
e:
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	Fn10157(m, b+192, b+48, 1236944, 6362240)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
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
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	Fn9531(m, l0, b+144, b+128, b+112)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10030(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, t, V, W, d, X, u, j, v, e, Y, w, x, Z, y, z int32
	var A, B, aa, ab, C, ac, k, ad, D, f, ae, E, F, l, n, G int32
	var o, p, H, b, q, g, I, J, r, K, L, N, O, P, c, Q int32
	var h, R, S, T, U int32
	var i, af, ag, ah int64
	_, _ = Y, ac
	if l0 != 1 {
		goto f
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[189]))
	if t == s {
		y = s
		goto a
	}
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[190]))
	d = int32(uint32(W) >> 6)
	X = *(*int32)(unsafe.Add(a, _consts[191]))
	u = int32(uint32(X) >> 19)
	if uint32(u) < uint32(d) {
		goto b
	}
	j = 0 - d<<6
	v = u - d + 1
	e = d<<3 + 35132768
g:
	i = *(*int64)(unsafe.Add(a, uint32(e)))
	if i == 0 {
		goto h
	}
	Y = 0
	*(*int32)(unsafe.Add(a, _consts[189])) = t + -1
	*(*int64)(unsafe.Add(a, uint32(e))) = (i + -1) & i
	w = base.I32_wrap_i64(base.I64_ctz(i)) - j
	*(*int32)(unsafe.Add(a, _consts[190])) = w + 1
	z = w
i:
	return z
f:
	if 16 < uint32(l0) {
		goto c
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[192]))))
	if A == 0 {
		goto c
	}
	B = A + -1
	*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[192]))) = uint8(B)
	aa = *(*int32)(unsafe.Add(a, uint32(l0<<5+B&255<<2)+uint32(_consts[193])))
	U = aa
j:
	return U
a:
	z = y
	goto i
b:
	Z = 0
	*(*int32)(unsafe.Add(a, _consts[189])) = Z
	y = V
	goto a
h:
	x = v + -1
	if x != 0 {
		j = j + -64
		v = x
		e = e + 8
		goto g
	}
	goto b
c:
	ab = 0
	C = *(*int32)(unsafe.Add(a, _consts[189]))
	if uint32(C) < uint32(l0) {
		U = ab
		goto j
	}
	ac = 0
	k = *(*int32)(unsafe.Add(a, _consts[194]))
	ad = *(*int32)(unsafe.Add(a, _consts[195]))
	D = 13
	f = int32(uint32(ad) >> (uint(D) % 32))
	ae = *(*int32)(unsafe.Add(a, _consts[191]))
	E = int32(uint32(ae) >> (uint(D) % 32))
	if uint32(k) < uint32(E) {
		goto k
	}
	F = f
l:
	if uint32(f) <= uint32(k) {
		goto m
	}
	l = f
n:
	n = 1
o:
	G = n & 1
	if G != 0 {
		goto p
	}
	o = f
q:
	if G != 0 {
		goto r
	}
	p = l
s:
	if uint32(p) <= uint32(o) {
		c = 0
		goto d
	}
	H = 0
	b = o
	q = H
	g = H
t:
	I = b & 63
	if I|g != 0 {
		goto e
	}
	af = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b)>>3))+uint32(_consts[196])))
	if af != 0 {
		goto e
	}
	J = b | 63
u:
	L = J
	N = q
	O = 0
v:
	P = L + 1
	if uint32(P) < uint32(p) {
		b = P
		q = N
		g = O
		goto t
	}
	c = 0
d:
	Q = 0
	if n&base.B2i32(c == Q) != 0 {
		n = Q
		goto o
	}
	if c != 0 {
		goto w
	}
	return 0
k:
	F = k
	goto l
m:
	l = F
	goto n
p:
	o = l
	goto q
r:
	p = E
	goto s
x:
	if g != 0 {
		goto y
	}
	r = b
z:
	K = g + 1
	if K == l0 {
		c = r
		goto d
	}
	L = b
	N = r
	O = K
	goto v
e:
	ag = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b)>>3)&536870904)+uint32(_consts[196])))
	if base.B2i32(int64(uint64(ag)>>(uint(base.I64_extend_i32_u(I))%64))&1 == 0) == 0 {
		goto x
	}
	J = b
	goto u
y:
	r = q
	goto z
w:
	if l0 == 0 {
		goto A
	}
	h = c
	R = l0
B:
	S = int32(uint32(h)>>3) & 536870904
	ah = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[196]))) = ah & base.I64_rotl(int64(-2), base.I64_extend_i32_u(h))
	T = R + -1
	if T != 0 {
		h = h + 1
		R = T
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[189])) = C - l0
A:
	*(*int32)(unsafe.Add(a, _consts[194])) = c + l0
	return c
}
func Fn10059(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, i, j, y, c, z, A, B, C, D, d, E, k, F, e, l int32
	var n, o, b, G, p, H, I, f, J, K, L, N, O, g, q, r int32
	var P, h, s, Q, t, u, v, w int64
	_ = G
	if l0 < 1 {
		goto a
	}
	x = 0
	i = *(*int32)(unsafe.Add(a, _consts[197]))
	j = int32(uint32(l0) >> 5)
	P = *(*int64)(unsafe.Add(a, uint32(i+j&67108608+j&224)))
	if int64(uint64(P)>>(uint(base.I64_extend_i32_u(int32(uint32(l0)>>4)))%64))&1 == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, _consts[198]))
	c = int32(uint32(l0) >> 13)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y+c))))
	switch z + -1 {
	case 0:
		goto g
	case 1:
		goto h
	default:
		d = x
	}
b:
	h = base.I64_extend_i32_u(d)
i:
	if h < 16 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	e = F + l0
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(l) < uint32(n) {
		goto j
	}
	o = n
k:
	s = base.I64_extend_i32_u(o) << 3
	b = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if b != l0+16 {
		goto l
	}
	return base.B2i32(uint64(s+16) <= uint64(h))
a:
	return 0
c:
	return r
f:
	E = 0
	k = *(*int32)(unsafe.Add(a, _consts[195]))
	if uint32(k) <= uint32(l0) {
		r = E
		goto c
	}
	h = base.I64_extend_i32_u(k) - base.I64_extend_i32_u(l0)
	goto i
h:
	C = *(*int32)(unsafe.Add(a, _consts[199]))
	D = *(*int32)(unsafe.Add(a, uint32(C+c*12)+8))
	d = D << 13
	goto b
g:
	A = *(*int32)(unsafe.Add(a, _consts[199]))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(A+c*12))))
	d = B
	goto b
j:
	o = l
	goto k
l:
	G = base.B2i32(b < 1)
	if b < 1 {
		goto d
	}
	p = int32(uint32(b) >> 5)
	Q = *(*int64)(unsafe.Add(a, uint32(i+p&67108608+p&224)))
	if int64(uint64(Q)>>(uint(base.I64_extend_i32_u(int32(uint32(b)>>4)))%64))&1 == 0 {
		goto d
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[198]))
	f = int32(uint32(b) >> 13)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I+f))))
	switch J + -1 {
	case 0:
		goto m
	case 1:
		goto n
	default:
		g = H
	}
e:
	w = base.I64_extend_i32_u(g)
o:
	r = base.B2i32(s <= w)
	goto c
d:
	t = -1
	q = *(*int32)(unsafe.Add(a, _consts[195]))
	if uint32(q) <= uint32(b) {
		goto p
	}
	u = base.I64_extend_i32_u(q) - base.I64_extend_i32_s(b)
q:
	if b < 1 {
		goto r
	}
	v = u
s:
	w = v
	goto o
n:
	N = *(*int32)(unsafe.Add(a, _consts[199]))
	O = *(*int32)(unsafe.Add(a, uint32(N+f*12)+8))
	g = O << 13
	goto e
m:
	K = *(*int32)(unsafe.Add(a, _consts[199]))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(K+f*12))))
	g = L
	goto e
p:
	u = t
	goto q
r:
	v = t
	goto s
}
func Fn10137(m *base.Module, l0 int32, l1 float64, l2 int32) {
	a := m.M
	var ab, b, ac, f, ad, A, ae, j, af, ag, ah, B, ai, C, aj, D int32
	var ak, k, al, l, E, am, n, F, G, o, H, an, I, p, ao, J int32
	var K, L, g, q, r, N, ap, s, O, t, u, v, P, w, Q, R int32
	var x, aq, S, T, ar, as, c, U, at, V, W, y, h, au, av, aw int32
	var ax, e, ay, az int32
	var aA int64
	var X, d, Y, i, Z, aa, z, aB float64
	ab = m.G0
	b = ab - 160
	m.G0 = b
	if base.F64_lt(base.F64_abs(l1), float64(1e+21)) != 0 {
		goto e
	}
	ac = m.G0
	f = ac - 32
	m.G0 = f
	if base.F64_eq(l1, l1) != 0 {
		goto f
	}
	ad = 0
	A = Fn10049(m, ad, 195)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(A)
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	j = A + ae
	*(*int32)(unsafe.Add(a, uint32(j))) = 3
	af = int32(*(*uint16)(unsafe.Add(a, _consts[200])))
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(af)
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[201])))
	*(*uint8)(unsafe.Add(a, uint32(j)+6)) = uint8(ag)
a:
	m.G0 = f + 32
g:
	m.G0 = b + 160
	return
e:
	X = float64(0)
	if base.F64_eq(l1, X) != 0 {
		goto h
	}
	d = l1
i:
	n = 0
	Y = base.F64_abs(d)
	if l2 < n {
		goto j
	}
	i = Fn8859(m, Y, l2+1)
	a = m.M
	if base.F64_ne(i, base.F64_trunc(i)) != 0 {
		o = n
		goto b
	}
	Z = base.F64_trunc(base.F64_mul(i, float64(0.5)))
	H = base.F64_eq(base.F64_sub(i, base.F64_add(Z, Z)), float64(1))
k:
	if H != 0 {
		goto l
	}
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	an = m.G0
	I = 16
	p = an - I
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = b
	ao = Fn9980(m, b+32, 128, 33554642, b)
	a = m.M
	m.G0 = p + I
	c = ao
c:
	U = c + 4
	if uint32(U) < 8193 {
		goto m
	}
	at = Fn10019(m, U, 195)
	a = m.M
	e = at
d:
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ay+e))) = c
	if c == 0 {
		goto n
	}
	az = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, az+e+4, b+32, c)
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(e)
	goto g
f:
	if base.F64_ne(l1, math.Float64frombits(uint64(0x7ff0000000000000))) == 0 {
		ah = 0
		B = Fn10049(m, ah, 195)
		a = m.M
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
		*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(B)
		ai = *(*int32)(unsafe.Add(a, _consts[1]))
		C = B + ai
		*(*int64)(unsafe.Add(a, uint32(C)+4)) = 8751735898823355977
		*(*int32)(unsafe.Add(a, uint32(C))) = 8
		goto a
	}
	if base.F64_ne(l1, math.Float64frombits(uint64(0xfff0000000000000))) == 0 {
		aj = 0
		D = Fn10049(m, aj, 195)
		a = m.M
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
		*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(D)
		ak = *(*int32)(unsafe.Add(a, _consts[1]))
		k = D + ak
		*(*int32)(unsafe.Add(a, uint32(k))) = 9
		aA = *(*int64)(unsafe.Add(a, _consts[202]))
		*(*int64)(unsafe.Add(a, uint32(k)+4)) = aA
		al = int32(*(*uint8)(unsafe.Add(a, _consts[203])))
		*(*uint8)(unsafe.Add(a, uint32(k)+12)) = uint8(al)
		goto a
	}
	l = Fn10135(m, f, l1)
	a = m.M
	E = Fn10121(m, l)
	a = m.M
	if l == 0 {
		goto o
	}
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, am+E+4, f, l)
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(E)
	goto a
l:
	J = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2 + J
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = d
	K = b + 32
	L = K | J
	g = base.F64_lt(d, float64(0))
	if g != 0 {
		goto p
	}
	q = K
q:
	r = 16
	N = b + r
	ap = m.G0
	s = ap - r
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = N
	O = Fn9980(m, b+32, 128, 33554642, N)
	a = m.M
	m.G0 = s + r
	if l2 != 0 {
		goto r
	}
	t = -2
s:
	u = O + t
	v = u - g
	if v < 1 {
		goto t
	}
	if g != 0 {
		goto u
	}
	P = 0
v:
	w = O + t + P + 1
w:
	Q = q + w
	R = Q + -2
	x = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if x == 46 {
		goto x
	}
	if x != 57 {
		goto y
	}
	aq = 48
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(aq)
x:
	S = w + -1
	if 1 < uint32(S) {
		w = S
		goto w
	}
t:
	if v == 0 {
		goto z
	}
	if base.F64_lt(d, float64(0)) != 0 {
		goto A
	}
	T = L
B:
	base.MemoryCopy(m, T, q, v)
z:
	ar = 49
	*(*uint8)(unsafe.Add(a, uint32(b+32|g))) = uint8(ar)
	c = u + 1
	goto c
h:
	d = X
	goto i
b:
	H = o
	goto k
j:
	if uint32(l2) < 4294967274 {
		o = n
		goto b
	}
	aa = float64(1)
	F = l2
C:
	z = base.F64_mul(aa, float64(10))
	G = F + 1
	if G != 0 {
		aa = z
		F = G
		goto C
	}
	aB = Fn17962(m, Y, z)
	a = m.M
	o = base.F64_eq(aB, base.F64_mul(z, float64(0.5)))
	goto b
p:
	q = L
	goto q
y:
	as = x + 1
	*(*uint8)(unsafe.Add(a, uint32(Q+-2))) = uint8(as)
	c = u
	goto c
r:
	t = -1
	goto s
u:
	P = -1
	goto v
A:
	T = b + 32 | 2
	goto B
m:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c+11)>>3))+uint32(_consts[157]))))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(V<<1)+uint32(_consts[158]))))
	y = V * 12
	h = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[159])))
	au = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[160])))
	if !(uint32(au) <= uint32(h)) {
		*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[159]))) = h + W
		av = *(*int32)(unsafe.Add(a, _consts[161]))
		aw = 195
		*(*uint8)(unsafe.Add(a, uint32(av+int32(uint32(h)>>4)))) = uint8(aw)
		e = h
		goto d
	}
	ax = Fn10019(m, W, 195)
	a = m.M
	e = ax
	goto d
}
func Fn17957(m *base.Module, l0 float64) float64 {
	var a, e, f, g, h int64
	var p, q, i, r int32
	var j, d, b, k, l, s, t, u, v, n, o, c, w float64
	a = base.I64_reinterpret_f64(l0)
	if 4503599627370496 <= a {
		goto c
	}
	p = base.F64_eq(l0, float64(0))
	if p != 0 {
		goto d
	}
	j = math.Float64frombits(uint64(0x7ff8000000000000))
e:
	if p != 0 {
		d = j
		goto a
	}
	if a < 0 {
		d = j
		goto a
	}
	g = int64(uint64(base.I64_reinterpret_f64(base.F64_mul(l0, float64(1.8014398509481984e+16)))) >> 32)
	i = -1077
	h = a & 4294967295
b:
	r = base.I32_wrap_i64(g) + 614242
	b = base.F64_add(base.F64_reinterpret_i64(base.I64_extend_i32_u(r&1048575+1072079006)<<32|h), float64(-1))
	k = base.F64_mul(b, base.F64_mul(b, float64(0.5)))
	l = base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_sub(b, k)) & -4294967296)
	s = float64(1.4426950407214463)
	t = base.F64_mul(l, s)
	u = base.F64_convert_i32_s(int32(uint32(r)>>20) + i)
	v = base.F64_add(t, u)
	n = base.F64_div(b, base.F64_add(b, float64(2)))
	o = base.F64_mul(n, n)
	c = base.F64_mul(o, o)
	w = base.F64_add(base.F64_sub(base.F64_sub(b, l), k), base.F64_mul(n, base.F64_add(k, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(o, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))))
	return base.F64_add(v, base.F64_add(base.F64_add(t, base.F64_sub(u, v)), base.F64_add(base.F64_mul(w, s), base.F64_mul(base.F64_add(w, l), float64(1.6751713164886512e-10)))))
a:
	return d
c:
	if 9218868437227405311 < uint64(a) {
		d = l0
		goto a
	}
	e = a & 4294967295
	q = -1023
	f = int64(uint64(a) >> 32)
	if f != 1072693248 {
		g = f
		i = q
		h = e
		goto b
	}
	if e != 0 {
		g = f
		i = q
		h = e
		goto b
	}
	d = float64(0)
	goto a
d:
	j = math.Float64frombits(uint64(0xfff0000000000000))
	goto e
}
func Fn17979(m *base.Module, l0 int64, l1 int64) float32 {
	d := m.M
	var E, a, i, q, r, s, t, e, u, g, h, v, b int32
	var c, j, w, x, f, y, k, l, z, n, o, A, F, G, H, B int64
	var C, p, D int64
	E = m.G0
	a = E - 32
	m.G0 = a
	c = l1 & 9223372036854775807
	if uint64(c+-4647433340469641216) <= uint64(c+-4575938696385134592) {
		x = 9223090561878065152
		if c == x {
			s = base.B2i32(l0 != 0)
		} else {
			s = base.B2i32(uint64(x) < uint64(c))
		}
		if s != 0 {
			b = base.I32_wrap_i64(int64(uint64(c)>>25))&4194303 | 2143289344
		} else {
			if uint64(c) <= 4647433340469641215 {
				t = base.I32_wrap_i64(int64(uint64(c) >> 48))
				e = 16257 - t
				if uint32(e) <= 112 {
					u = a + 16
					f = l1&281474976710655 | 281474976710656
					g = (t + -1) & 127
					if g <= 63 {
						if g == 0 {
							k = l0
							l = f
						} else {
							y = base.I64_extend_i32_u(g)
							k = l0 << (uint(y) % 64)
							l = int64(uint64(l0)>>(uint(base.I64_extend_i32_u(0-g))%64)) | f<<(uint(y)%64)
						}
					} else {
						k = 0
						l = l0 << (uint(base.I64_extend_i32_u(g)) % 64)
					}
					*(*int64)(unsafe.Add(d, uint32(u))) = k
					*(*int64)(unsafe.Add(d, uint32(u)+8)) = l
					if e <= 63 {
						if e == 0 {
							n = l0
							o = f
						} else {
							z = base.I64_extend_i32_u(e)
							n = f<<(uint(base.I64_extend_i32_u(0-e))%64) | int64(uint64(l0)>>(uint(z)%64))
							o = int64(uint64(f) >> (uint(z) % 64))
						}
					} else {
						n = int64(uint64(f) >> (uint(base.I64_extend_i32_u(e)) % 64))
						o = 0
					}
					*(*int64)(unsafe.Add(d, uint32(a))) = n
					*(*int64)(unsafe.Add(d, uint32(a)+8)) = o
					A = *(*int64)(unsafe.Add(d, uint32(a)+8))
					h = base.I32_wrap_i64(int64(uint64(A) >> 25))
					F = *(*int64)(unsafe.Add(d, uint32(a)))
					G = *(*int64)(unsafe.Add(d, uint32(a)+16))
					H = *(*int64)(unsafe.Add(d, uint32(a)+24))
					B = 0
					C = F | base.I64_extend_i32_u(base.B2i32(G|H != B))
					p = A & 33554431
					D = 16777216
					if p == D {
						v = base.B2i32(C == B)
					} else {
						v = base.B2i32(uint64(p) < uint64(D))
					}
					if v != 0 {
						if C|(p^16777216) != 0 {
							b = h
						} else {
							b = h&1 + h
						}
					} else {
						b = h + 1
					}
				} else {
					b = 0
				}
			} else {
				b = 2139095040
			}
		}
	} else {
		i = base.I32_wrap_i64(int64(uint64(c) >> 25))
		j = c & 33554431
		w = 16777216
		if j == w {
			q = base.B2i32(l0 != 0)
		} else {
			q = base.B2i32(uint64(w) < uint64(j))
		}
		if q == 0 {
			r = i + 1073741824
			if l0|(j^16777216) != 0 {
				b = r
			} else {
				b = r + i&1
			}
		} else {
			b = i + 1073741825
		}
	}
	m.G0 = a + 32
	return base.F32_reinterpret_i32(b | base.I32_wrap_i64(int64(uint64(l1)>>32))&-2147483648)
}
