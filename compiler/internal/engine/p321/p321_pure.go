package p321

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p320"
	"math"
	"unsafe"
)

func Fn34(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	u = Fn10113(m, t+4009, f)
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
func Fn59(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var f, a, g, h, i, c, j, k, l, n int32
	var o, p float64
	var d, q, e, r, s, t, u, v, w, x, y, z, A, B, C, D int64
	f = m.G0
	a = f - 2256
	m.G0 = a
	if 33030144 <= uint32(a+208) {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(g-(a+208)) < 131073 {
		goto b
	}
	Fn8678(m, a+208)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	i = *(*int32)(unsafe.Add(b, _consts[0]))
	c = i + l1
	o = *(*float64)(unsafe.Add(b, uint32(c)+uint32(_consts[3])))
	*(*float64)(unsafe.Add(b, uint32(a)+192)) = o
	d = int64(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[4]))))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = d
	q = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = q
	Fn10157(m, a+176, a+112, 181432, 5367192)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	p = *(*float64)(unsafe.Add(b, uint32(c)+uint32(_consts[3])))
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = p
	e = int64(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[4]))))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e
	r = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = r
	Fn10157(m, a+144, a+96, 181480, 5367264)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = v
	w = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = x
	Fn9870(m, a+128, a+80, a+64, a+48)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a))) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = D
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = a + 2256
		return
	}
a:
	return
}
func Fn72(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, b, j, k, l, n, o, p, q, r, s int32
	var t, c, d float64
	var u, v, e, f, w, x, y, z, A, B, g, h, C, D int64
	i = m.G0
	b = i - 2176
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(j-(b+96)) < 131073 {
		goto b
	}
	Fn8678(m, b+96)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l != 72 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	t = *(*float64)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(n+base.I32_trunc_sat_f64_u(t))))
	d = base.F64_convert_i32_u(o)
e:
	if base.F64_gt(d, float64(1)) != 0 {
		goto c
	}
f:
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	Fn9878(m, l0, b+16, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
g:
	m.G0 = b + 2176
	return
a:
	return
c:
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	goto g
h:
	w = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	q = Fn10149(m, b+48, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 1 {
		goto f
	}
	goto c
d:
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	Fn9872(m, b+2160, b+64)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	e = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = 4607182418800017408
	f = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = f
	if e != f {
		goto h
	}
	d = c
	goto e
}
func Fn88(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	u = Fn10113(m, t+4366, f)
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
func Fn143(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	u = Fn10113(m, t+4743, f)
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
func Fn184(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	u = Fn10113(m, t+4644, f)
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
func Fn204(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var i, a, j, k, e, d, l, n, f, o, p int32
	var q, r float64
	var g, s, c, h, t, u, v, w, x, y, z, A, B, C, D int64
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
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	d = e + l1
	q = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+192)) = q
	g = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	s = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = s
	Fn10157(m, a+176, a+112, 721656, 5821800)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	f = e + n
	r = *(*float64)(unsafe.Add(b, uint32(f)+3576))
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = r
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	h = int64(*(*uint8)(unsafe.Add(b, uint32(f)+3584)))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	t = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = v
	w = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = x
	Fn9876(m, a+144, a+96, a+80, a+64, a+48)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = D
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	p = m.ExcPending
	if p == 0 {
		m.G0 = a + 2256
		return
	}
a:
	return
}
func Fn253(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var i, a, j, k, e, d, l, n, f, o, p int32
	var q, r float64
	var g, s, c, h, t, u, v, w, x, y, z, A, B, C, D int64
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
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	d = e + l1
	q = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+192)) = q
	g = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	s = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = s
	Fn10157(m, a+176, a+112, 721656, 5826048)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	f = e + n
	r = *(*float64)(unsafe.Add(b, uint32(f)+3992))
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = r
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	h = int64(*(*uint8)(unsafe.Add(b, uint32(f)+4000)))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	t = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = v
	w = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = x
	Fn9876(m, a+144, a+96, a+80, a+64, a+48)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = D
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	p = m.ExcPending
	if p == 0 {
		m.G0 = a + 2256
		return
	}
a:
	return
}
func Fn292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var i, a, j, k, e, d, l, n, f, o, p int32
	var q, r float64
	var g, s, c, h, t, u, v, w, x, y, z, A, B, C, D int64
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
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	d = e + l1
	q = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+192)) = q
	g = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	s = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = s
	Fn10157(m, a+176, a+112, 721656, 5825472)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	f = e + n
	r = *(*float64)(unsafe.Add(b, uint32(f)+3592))
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = r
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	h = int64(*(*uint8)(unsafe.Add(b, uint32(f)+3600)))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	t = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = v
	w = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = x
	Fn9876(m, a+144, a+96, a+80, a+64, a+48)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = D
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	p = m.ExcPending
	if p == 0 {
		m.G0 = a + 2256
		return
	}
a:
	return
}
func Fn323(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	u = Fn10113(m, t+4466, f)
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
func Fn343(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o int32
	var p, q, r, e, f float64
	var d, g, h, s, t, u, v, w, x, y, z, A int64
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
	c = l + l1
	p = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = p
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	q = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[5])))
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[6]))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = q
	s = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	v = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	Fn9876(m, b+128, b+80, b+64, b+48, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	Fn9879(m, b+96, b+16, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+104))
	r = *(*float64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if base.F64_ne(r, float64(-1)) != 0 {
		goto c
	}
	e = float64(0)
d:
	if A == 1 {
		goto e
	}
	f = float64(1)
f:
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 2224
	return
a:
	return
c:
	e = float64(1)
	goto d
e:
	f = e
	goto f
}
func Fn394(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, n, f, o, g, p, h, q, r int32
	var c, s, t, u, v, i, w, d, x, y, z, A int64
	var e, j, B float64
	k = m.G0
	b = k - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(l-(b+144)) < 131073 {
		goto b
	}
	Fn8678(m, b+144)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	f = Fn10129(m, b+80, 127608, 1)
	a = m.M
	if f != 0 {
		g = f
		goto c
	}
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	o = Fn10129(m, b+64, 6328, 7)
	a = m.M
	g = o
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	e = base.F64_convert_i32_s(g)
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	j = float64(0)
	if base.F64_gt(e, j)|base.F64_lt(e, j) != 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	h = p + l1
	B = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[7])))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = B
	i = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[8]))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	w = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	Fn10157(m, b+112, b+48, 217808, 5868600)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	x = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	m.G0 = b + 2192
	return
a:
	return
}
func Fn441(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var i, a, j, k, e, d, l, n, f, o, p int32
	var q, r float64
	var g, s, c, h, t, u, v, w, x, y, z, A, B, C, D int64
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
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	d = e + l1
	q = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+192)) = q
	g = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	s = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = s
	Fn10157(m, a+176, a+112, 721656, 5825616)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	f = e + n
	r = *(*float64)(unsafe.Add(b, uint32(f)+3576))
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = r
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	h = int64(*(*uint8)(unsafe.Add(b, uint32(f)+3584)))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	t = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = v
	w = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = x
	Fn9876(m, a+144, a+96, a+80, a+64, a+48)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = D
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	p = m.ExcPending
	if p == 0 {
		m.G0 = a + 2256
		return
	}
a:
	return
}
func Fn497(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var i, a, j, k, e, d, l, n, f, o, p int32
	var q, r float64
	var g, s, c, h, t, u, v, w, x, y, z, A, B, C, D int64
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
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	d = e + l1
	q = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+192)) = q
	g = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	s = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = s
	Fn10157(m, a+176, a+112, 721656, 5825760)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	f = e + n
	r = *(*float64)(unsafe.Add(b, uint32(f)+3592))
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = r
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	h = int64(*(*uint8)(unsafe.Add(b, uint32(f)+3600)))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	t = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = v
	w = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = x
	Fn9876(m, a+144, a+96, a+80, a+64, a+48)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = D
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	p = m.ExcPending
	if p == 0 {
		m.G0 = a + 2256
		return
	}
a:
	return
}
func Fn593(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var i, a, j, k, e, l, f, n int32
	var c, o float64
	var g, d, h, p, q, r, s int64
	i = m.G0
	a = i - 2160
	m.G0 = a
	if 33030144 <= uint32(a+112) {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(j-(a+112)) < 131073 {
		goto b
	}
	Fn8678(m, a+112)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
b:
	e = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	switch e {
	case 0:
		goto e
	case 1:
		c = float64(216)
		goto a
	case 2:
		goto f
	case 3:
		goto c
	case 4:
		goto g
	case 5:
		goto h
	case 6:
		goto i
	default:
	}
	if e == 67 {
		goto j
	}
	if e != 195 {
		goto c
	}
j:
	c = float64(2856)
a:
	*(*float64)(unsafe.Add(b, uint32(a)+96)) = c
	l = *(*int32)(unsafe.Add(b, _consts[0]))
	f = l + l1
	o = *(*float64)(unsafe.Add(b, uint32(f)+uint32(_consts[9])))
	*(*float64)(unsafe.Add(b, uint32(a)+80)) = o
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = g
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
	h = int64(*(*uint8)(unsafe.Add(b, uint32(f)+uint32(_consts[10]))))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = g
	p = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = h
	q = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = q
	r = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = r
	s = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = s
	Fn9876(m, l0, a+48, a+32, a+16, a)
	b = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = a + 2160
		return
	}
d:
	return
f:
	c = float64(96584)
	goto a
c:
	c = float64(111656)
	goto a
g:
	c = float64(96632)
	goto a
h:
	c = float64(96616)
	goto a
i:
	c = float64(96600)
	goto a
e:
	c = float64(536)
	goto a
}
func Fn597(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var i, a, j, k, e, d, l, n, f, o, p int32
	var q, r float64
	var g, s, c, h, t, u, v, w, x, y, z, A, B, C, D int64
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
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	d = e + l1
	q = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+192)) = q
	g = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	s = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = s
	Fn10157(m, a+176, a+112, 721656, 5830224)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	f = e + n
	r = *(*float64)(unsafe.Add(b, uint32(f)+4088))
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = r
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	h = int64(*(*uint8)(unsafe.Add(b, uint32(f)+uint32(_consts[11]))))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	t = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = v
	w = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = x
	Fn9876(m, a+144, a+96, a+80, a+64, a+48)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = D
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	p = m.ExcPending
	if p == 0 {
		m.G0 = a + 2256
		return
	}
a:
	return
}
func Fn641(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var n, b, o, p, q, r, c, d, s, h, t, e, u int32
	var i, v, j, w, f float64
	var k, g, x, l, y, z, A, B, C, D, E int64
	n = m.G0
	b = n - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(o-(b+144)) < 131073 {
		goto b
	}
	Fn8678(m, b+144)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto c
	}
b:
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	c = r + l1
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if d == q {
		goto d
	}
	i = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if d != 7 {
		e = d
		f = i
		goto a
	}
	if base.I32_trunc_sat_f64_u(i) != 0 {
		e = d
		f = i
		goto a
	}
d:
	v = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = v
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	x = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x
	Fn9881(m, b+128, b+80, b+64)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+128))
	h = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = j
	if uint32(h) < 3 {
		e = h
		f = j
		goto a
	}
	Fn10056(m, l1)
	a = m.M
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	w = *(*float64)(unsafe.Add(a, uint32(c)+8))
	e = t
	f = w
a:
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = f
	l = base.I64_extend_i32_u(e) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	y = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l
	z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	E = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	Fn9046(m, l0, b+48, b+32, b+16, b)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		m.G0 = b + 2192
		return
	}
c:
	return
}
func Fn688(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var i, a, j, k, e, d, l, n, f, o, p int32
	var q, r float64
	var g, s, c, h, t, u, v, w, x, y, z, A, B, C, D int64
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
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	d = e + l1
	q = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+192)) = q
	g = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	s = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = s
	Fn10157(m, a+176, a+112, 721656, 5825328)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	f = e + n
	r = *(*float64)(unsafe.Add(b, uint32(f)+3592))
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = r
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	h = int64(*(*uint8)(unsafe.Add(b, uint32(f)+3600)))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	t = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = v
	w = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = x
	Fn9876(m, a+144, a+96, a+80, a+64, a+48)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = D
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	p = m.ExcPending
	if p == 0 {
		m.G0 = a + 2256
		return
	}
a:
	return
}
func Fn834(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var i, a, j, k, e, d, l, n, f, o, p int32
	var q, r float64
	var g, s, c, h, t, u, v, w, x, y, z, A, B, C, D int64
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
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	d = e + l1
	q = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+192)) = q
	g = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	s = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = s
	Fn10157(m, a+176, a+112, 721656, 5822376)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	f = e + n
	r = *(*float64)(unsafe.Add(b, uint32(f)+4008))
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = r
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	h = int64(*(*uint8)(unsafe.Add(b, uint32(f)+4016)))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	t = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = v
	w = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = x
	Fn9876(m, a+144, a+96, a+80, a+64, a+48)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = D
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	p = m.ExcPending
	if p == 0 {
		m.G0 = a + 2256
		return
	}
a:
	return
}
func Fn909(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, p, q, h, c, d, r, e, g, s, i, j, k, t, u int32
	var v, w int32
	var f, x, y, z, A, l, n, B, C int64
	var D, E float64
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
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	h = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	D = *(*float64)(unsafe.Add(a, uint32(l2)))
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if x == 7 {
		goto e
	}
	d = h
f:
	if d == 0 {
		e = h
		goto g
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = r
g:
	if e == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[12])))
	if int32(uint32(g)>>16) != e {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	i = c + s
	j = g & 65535
	k = j << 3
	y = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	E = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = E
d:
	l = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	u = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	Fn910(m, b+64, u, b+16)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	Fn10157(m, l0, b, 715680, 5467128)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		m.G0 = b + 2144
		return
	}
a:
	return
e:
	d = base.I32_trunc_sat_f64_u(D)
	goto f
c:
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	Fn9162(m, b+48, b+32, 593440, 5467056)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn912(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, p, q, h, c, d, r, e, g, s, i, j, k, t, u int32
	var v int32
	var f, w, x, y, z, l, n, A, B int64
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
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	h = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	C = *(*float64)(unsafe.Add(a, uint32(l2)))
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if w == 7 {
		goto e
	}
	d = h
f:
	if d == 0 {
		e = h
		goto g
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = r
g:
	if e == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[13])))
	if int32(uint32(g)>>16) != e {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	i = c + s
	j = g & 65535
	k = j << 3
	x = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	D = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = D
d:
	l = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	Fn910(m, b+64, l1, b+16)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	Fn10157(m, l0, b, 715680, 5472024)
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
	Fn9162(m, b+48, b+32, 593440, 5471952)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn977(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, h, i, j, k, l, n int32
	var o, p, q, r, s, t, u, v, c, w, x, y, z int64
	var A, d, e float64
	f = m.G0
	b = f - 2176
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(g-(b+112)) < 131073 {
		goto d
	}
	Fn8678(m, b+112)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
d:
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	Fn10157(m, b+96, b+64, 183536, 5140104)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	Fn10157(m, b+80, b+48, 268120, 5140176)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if k != 7 {
		goto e
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+80))
	if base.I32_trunc_sat_f64_u(A) == 0 {
		goto b
	}
e:
	s = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	Fn978(m, b+2160, b+32, b+16)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	if 1 < uint64(c+-1) {
		goto f
	}
	d = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	e = float64(0)
	if base.F64_gt(d, e)|base.F64_lt(d, e) == 1 {
		goto c
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
g:
	m.G0 = b + 2176
	return
a:
	return
c:
	y = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	goto g
f:
	if c == 0 {
		goto b
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	n = Fn10003(m, b)
	a = m.M
	if n == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn979(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, i, d, j, k, l int32
	var c, n, o, p, q, r, s, t, u, v, w, x, y int64
	e = m.G0
	b = e - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(f-(b+160)) < 131073 {
		goto b
	}
	Fn8678(m, b+160)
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
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	Fn10157(m, b+144, b+80, 97528, 4828848)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	Fn10157(m, b+128, b+64, 139696, 4828920)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	d = Fn10129(m, b+48, 135696, 8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(d)
	if d == 0 {
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	Fn10157(m, b+112, b+32, 97528, 4828992)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	Fn10157(m, b+96, b+16, 607976, 4829064)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	l = Fn10129(m, b, 641400, 20)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(l)
c:
	m.G0 = b + 2208
	return
a:
	return
}
func Fn980(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, i, d, j, k, l int32
	var c, n, o, p, q, r, s, t, u, v, w, x, y int64
	e = m.G0
	b = e - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(f-(b+160)) < 131073 {
		goto b
	}
	Fn8678(m, b+160)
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
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	Fn10157(m, b+144, b+80, 97528, 5069760)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	Fn10157(m, b+128, b+64, 139696, 5069832)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	d = Fn10129(m, b+48, 135696, 8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(d)
	if d == 0 {
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	Fn10157(m, b+112, b+32, 97528, 5069904)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	Fn10157(m, b+96, b+16, 607976, 5069976)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	l = Fn10129(m, b, 670896, 26)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(l)
c:
	m.G0 = b + 2208
	return
a:
	return
}
func Fn981(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, i, d, j, k, l int32
	var c, n, o, p, q, r, s, t, u, v, w, x, y int64
	e = m.G0
	b = e - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(f-(b+160)) < 131073 {
		goto b
	}
	Fn8678(m, b+160)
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
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	Fn10157(m, b+144, b+80, 97528, 5070120)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	Fn10157(m, b+128, b+64, 139696, 5070192)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	d = Fn10129(m, b+48, 135696, 8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(d)
	if d == 0 {
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	Fn10157(m, b+112, b+32, 97528, 5070264)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	Fn10157(m, b+96, b+16, 607976, 5070336)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	l = Fn10129(m, b, 670928, 29)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(l)
c:
	m.G0 = b + 2208
	return
a:
	return
}
func Fn996(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, l, n, o, p, q int32
	var r, s, d, t, u, v, w, c, x, y, z, A, B int64
	var e, f, g, h float64
	i = m.G0
	b = i - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(j-(b+96)) < 131073 {
		goto d
	}
	Fn8678(m, b+96)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
d:
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	Fn979(m, b+80, b+64)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if 1 < uint64(d+-1) {
		goto g
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+80))
	f = float64(0)
	if base.F64_gt(e, f)|base.F64_lt(e, f) != 1 {
		goto c
	}
e:
	c = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	x = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	if 1 < uint64(c+-1) {
		goto h
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+80))
	h = float64(0)
	if base.F64_gt(g, h)|base.F64_lt(g, h) != 1 {
		goto b
	}
f:
	m.G0 = b + 2144
	return
a:
	return
c:
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	Fn980(m, b+80, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto e
g:
	if d == 0 {
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	n = Fn10003(m, b+48)
	a = m.M
	if n != 0 {
		goto e
	}
	goto c
b:
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	Fn981(m, l0, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto f
h:
	if c == 0 {
		goto b
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	p = Fn10003(m, b+16)
	a = m.M
	if p != 0 {
		goto f
	}
	goto b
	goto b
}
func Fn1040(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var i, a, j, k, e, d, l, n, f, o, p int32
	var q, r float64
	var g, s, c, h, t, u, v, w, x, y, z, A, B, C, D int64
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
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	d = e + l1
	q = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+192)) = q
	g = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	s = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = s
	Fn10157(m, a+176, a+112, 721656, 5822520)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	f = e + n
	r = *(*float64)(unsafe.Add(b, uint32(f)+4008))
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = r
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	h = int64(*(*uint8)(unsafe.Add(b, uint32(f)+4016)))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	t = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = v
	w = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = x
	Fn9876(m, a+144, a+96, a+80, a+64, a+48)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = D
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	p = m.ExcPending
	if p == 0 {
		m.G0 = a + 2256
		return
	}
a:
	return
}
func Fn1272(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, g, f, l, c, n, o int32
	var p, q, r float64
	var d, s, t, h, u, e, v, w, x, y, z, A, B, C int64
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
	p = *(*float64)(unsafe.Add(a, uint32(c)+3208))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = p
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	s = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	q = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = q
	t = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = t
	r = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[15])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = r
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3216)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	u = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	Fn9881(m, b+144, b+96, b+80)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	v = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	z = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	B = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		m.G0 = b + 2256
		return
	}
b:
	return
}
func Fn1308(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, b, q, r, s, i, j, h, d, t, u, v, w, c, k, x int32
	var e, y, l, z int32
	var n, o, A, B, C, D, f, g, E, F, G, H, I, J int64
	p = m.G0
	b = p - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(q-(b+192)) < 131073 {
		goto a
	}
	Fn8678(m, b+192)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
a:
	s = 3
	i = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[17]))))
	h = i * 12
	d = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[18])))
	t = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[19])))
	if uint32(t) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[18]))) = d + j
	u = *(*int32)(unsafe.Add(a, _consts[20]))
	v = 72
	*(*uint8)(unsafe.Add(a, uint32(u+int32(uint32(d)>>4)))) = uint8(v)
	c = d
d:
	k = 0
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	e = x + c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = o
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	Fn9878(m, b+160, b+96, b+80)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	l = 0
	Fn10112(m, c, l, b+64)
	a = m.M
	f = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	Fn10112(m, c, 1, b+48)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	Fn10112(m, c, 2, b+32)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(c)
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if z == l {
		goto e
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2240
	return
b:
	return
c:
	w = Fn10019(m, j, 72)
	a = m.M
	c = w
	goto d
e:
	I = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	goto f
}
func Fn1318(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, g, f, l, c, n, o int32
	var p, q, r float64
	var d, s, t, h, u, e, v, w, x, y, z, A, B, C int64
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
	p = *(*float64)(unsafe.Add(a, uint32(c)+3208))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = p
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	s = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	q = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = q
	t = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = t
	r = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[15])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = r
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3216)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	u = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	Fn9881(m, b+144, b+96, b+80)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	v = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	z = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	B = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		m.G0 = b + 2256
		return
	}
b:
	return
}
func Fn1341(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[21])))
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
	o = 4632937379169042432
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
	Fn9162(m, b+80, b+48, 264544, 3450696)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn1365(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, g, f, l, c, n, o int32
	var p, q, r float64
	var d, s, t, h, u, e, v, w, x, y, z, A, B, C int64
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
	p = *(*float64)(unsafe.Add(a, uint32(c)+3208))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = p
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	s = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	q = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = q
	t = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = t
	r = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[15])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = r
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3216)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	u = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	Fn9881(m, b+144, b+96, b+80)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	v = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	z = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	B = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		m.G0 = b + 2256
		return
	}
b:
	return
}
func Fn1370(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var j, a, k, l, e, d, n, o, f, p, q int32
	var r, s float64
	var g, t, c, h, i, u, v, w, x, y, z, A, B, C int64
	j = m.G0
	a = j - 2272
	m.G0 = a
	if 33030144 <= uint32(a+224) {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(k-(a+224)) < 131073 {
		goto b
	}
	Fn8678(m, a+224)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	d = e + l1
	r = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = r
	g = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	t = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = t
	Fn10157(m, a+192, a+112, 721656, 5823096)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(d)))
	f = e + o
	s = *(*float64)(unsafe.Add(b, uint32(f)+3592))
	*(*float64)(unsafe.Add(b, uint32(a)+176)) = s
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	h = 1
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = c
	i = int64(*(*uint8)(unsafe.Add(b, uint32(f)+3600)))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	u = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = v
	w = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = w
	Fn9876(m, a+160, a+96, a+80, a+64, a+48)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a))) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = C
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	q = m.ExcPending
	if q == 0 {
		m.G0 = a + 2272
		return
	}
a:
	return
}
func Fn1534(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, o, f, c, g, p, q, d int32
	var r, s, h, t, u, v, w, x, y, z, A int64
	var e, i float64
	j = m.G0
	b = j - 2160
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(k-(b+96)) < 131073 {
		goto b
	}
	Fn8678(m, b+96)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
b:
	r = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	Fn10157(m, b+80, b+64, 587552, 4518816)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	f = o + l1
	e = *(*float64)(unsafe.Add(a, uint32(f)+40))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(f)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = base.I64_extend_i32_u(c)
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = e
	i = *(*float64)(unsafe.Add(a, uint32(b)+80))
	h = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if h != 1 {
		goto d
	}
	d = base.B2i32(c == 1) & base.F64_eq(i, e)
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(d)
	m.G0 = b + 2160
	return
c:
	return
d:
	g = base.I32_wrap_i64(h)
	if g&-129 != 67 {
		goto e
	}
	if c&127 == 67 {
		t = *(*int64)(unsafe.Add(a, uint32(b)+88))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
		u = *(*int64)(unsafe.Add(a, uint32(b)+80))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
		v = *(*int64)(unsafe.Add(a, uint32(b)+2144))
		*(*int64)(unsafe.Add(a, uint32(b))) = v
		w = *(*int64)(unsafe.Add(a, uint32(b)+2152))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
		p = Fn10130(m, b+16, b)
		a = m.M
		d = p
		goto a
	}
e:
	if g != c {
		d = 0
		goto a
	}
	if c == 4 {
		x = *(*int64)(unsafe.Add(a, uint32(b)+88))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
		y = *(*int64)(unsafe.Add(a, uint32(b)+80))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
		z = *(*int64)(unsafe.Add(a, uint32(b)+2144))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
		A = *(*int64)(unsafe.Add(a, uint32(b)+2152))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
		q = Fn10146(m, b+48, b+32)
		a = m.M
		d = base.B2i32(q == 0)
		goto a
	}
	d = base.B2i32(base.I32_trunc_sat_f64_u(i) == base.I32_trunc_sat_f64_u(e))
	goto a
}
func Fn1535(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, o, f, c, g, p, q, d int32
	var r, s, h, t, u, v, w, x, y, z, A int64
	var e, i float64
	j = m.G0
	b = j - 2160
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(k-(b+96)) < 131073 {
		goto b
	}
	Fn8678(m, b+96)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
b:
	r = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	Fn10157(m, b+80, b+64, 587552, 4519032)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	f = o + l1
	e = *(*float64)(unsafe.Add(a, uint32(f)+56))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(f)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = base.I64_extend_i32_u(c)
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = e
	i = *(*float64)(unsafe.Add(a, uint32(b)+80))
	h = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if h != 1 {
		goto d
	}
	d = base.B2i32(c == 1) & base.F64_eq(i, e)
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(d)
	m.G0 = b + 2160
	return
c:
	return
d:
	g = base.I32_wrap_i64(h)
	if g&-129 != 67 {
		goto e
	}
	if c&127 == 67 {
		t = *(*int64)(unsafe.Add(a, uint32(b)+88))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
		u = *(*int64)(unsafe.Add(a, uint32(b)+80))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
		v = *(*int64)(unsafe.Add(a, uint32(b)+2144))
		*(*int64)(unsafe.Add(a, uint32(b))) = v
		w = *(*int64)(unsafe.Add(a, uint32(b)+2152))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
		p = Fn10130(m, b+16, b)
		a = m.M
		d = p
		goto a
	}
e:
	if g != c {
		d = 0
		goto a
	}
	if c == 4 {
		x = *(*int64)(unsafe.Add(a, uint32(b)+88))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
		y = *(*int64)(unsafe.Add(a, uint32(b)+80))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
		z = *(*int64)(unsafe.Add(a, uint32(b)+2144))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
		A = *(*int64)(unsafe.Add(a, uint32(b)+2152))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
		q = Fn10146(m, b+48, b+32)
		a = m.M
		d = base.B2i32(q == 0)
		goto a
	}
	d = base.B2i32(base.I32_trunc_sat_f64_u(i) == base.I32_trunc_sat_f64_u(e))
	goto a
}
func Fn1536(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, o, f, c, g, p, q, d int32
	var r, s, h, t, u, v, w, x, y, z, A int64
	var e, i float64
	j = m.G0
	b = j - 2160
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(k-(b+96)) < 131073 {
		goto b
	}
	Fn8678(m, b+96)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
b:
	r = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	Fn10157(m, b+80, b+64, 587552, 4519248)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	f = o + l1
	e = *(*float64)(unsafe.Add(a, uint32(f)+72))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(f)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = base.I64_extend_i32_u(c)
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = e
	i = *(*float64)(unsafe.Add(a, uint32(b)+80))
	h = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if h != 1 {
		goto d
	}
	d = base.B2i32(c == 1) & base.F64_eq(i, e)
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(d)
	m.G0 = b + 2160
	return
c:
	return
d:
	g = base.I32_wrap_i64(h)
	if g&-129 != 67 {
		goto e
	}
	if c&127 == 67 {
		t = *(*int64)(unsafe.Add(a, uint32(b)+88))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
		u = *(*int64)(unsafe.Add(a, uint32(b)+80))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
		v = *(*int64)(unsafe.Add(a, uint32(b)+2144))
		*(*int64)(unsafe.Add(a, uint32(b))) = v
		w = *(*int64)(unsafe.Add(a, uint32(b)+2152))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
		p = Fn10130(m, b+16, b)
		a = m.M
		d = p
		goto a
	}
e:
	if g != c {
		d = 0
		goto a
	}
	if c == 4 {
		x = *(*int64)(unsafe.Add(a, uint32(b)+88))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
		y = *(*int64)(unsafe.Add(a, uint32(b)+80))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
		z = *(*int64)(unsafe.Add(a, uint32(b)+2144))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
		A = *(*int64)(unsafe.Add(a, uint32(b)+2152))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
		q = Fn10146(m, b+48, b+32)
		a = m.M
		d = base.B2i32(q == 0)
		goto a
	}
	d = base.B2i32(base.I32_trunc_sat_f64_u(i) == base.I32_trunc_sat_f64_u(e))
	goto a
}
func Fn1550(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var j, a, k, l, e, d, n, o, f, p, q int32
	var r, s float64
	var g, t, c, h, i, u, v, w, x, y, z, A, B, C int64
	j = m.G0
	a = j - 2272
	m.G0 = a
	if 33030144 <= uint32(a+224) {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(k-(a+224)) < 131073 {
		goto b
	}
	Fn8678(m, a+224)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	d = e + l1
	r = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = r
	g = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	t = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = t
	Fn10157(m, a+192, a+112, 721656, 5822952)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(d)))
	f = e + o
	s = *(*float64)(unsafe.Add(b, uint32(f)+3576))
	*(*float64)(unsafe.Add(b, uint32(a)+176)) = s
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	h = 1
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = c
	i = int64(*(*uint8)(unsafe.Add(b, uint32(f)+3584)))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	u = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = v
	w = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = w
	Fn9876(m, a+160, a+96, a+80, a+64, a+48)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a))) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = C
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	q = m.ExcPending
	if q == 0 {
		m.G0 = a + 2272
		return
	}
a:
	return
}
func Fn1588(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var j, a, k, l, e, d, n, o, f, p, q int32
	var r, s float64
	var g, t, c, h, i, u, v, w, x, y, z, A, B, C int64
	j = m.G0
	a = j - 2272
	m.G0 = a
	if 33030144 <= uint32(a+224) {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(k-(a+224)) < 131073 {
		goto b
	}
	Fn8678(m, a+224)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	d = e + l1
	r = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = r
	g = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	t = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = t
	Fn10157(m, a+192, a+112, 721656, 5823240)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(d)))
	f = e + o
	s = *(*float64)(unsafe.Add(b, uint32(f)+3992))
	*(*float64)(unsafe.Add(b, uint32(a)+176)) = s
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	h = 1
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = c
	i = int64(*(*uint8)(unsafe.Add(b, uint32(f)+4000)))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	u = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = v
	w = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = w
	Fn9876(m, a+160, a+96, a+80, a+64, a+48)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a))) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = C
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	q = m.ExcPending
	if q == 0 {
		m.G0 = a + 2272
		return
	}
a:
	return
}
func Fn1607(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, q, r, d, e, g, h, f, s, t, u, i, c, v int32
	var w, j, x, y int32
	var k, l, n, z, A, B int64
	var C, D float64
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
	r = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = Fn10114(m, r, 1)
	a = m.M
	g = d + e
	C = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = C
	l = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(l)
	if uint32(base.I32_wrap_i64(l)) < 3 {
		goto c
	}
	Fn10056(m, e)
	a = m.M
c:
	h = 0
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	s = Fn10113(m, f+1272, h)
	a = m.M
	t = Fn10113(m, f+1273, h)
	a = m.M
	u = Fn10113(m, f+1274, e)
	a = m.M
	i = 3
	Fn9120(m, l0, i)
	a = m.M
	D = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = d + base.I32_trunc_sat_f64_u(D)
	v = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(v)
	w = 1542
	*(*uint16)(unsafe.Add(a, uint32(c)+17)) = uint16(w)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = base.F64_convert_i32_u(s)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(t)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = base.F64_convert_i32_u(u)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(i)
	j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[22])))
	if j != 0 {
		goto d
	}
	x = Fn10115(m, 220968)
	a = m.M
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(x)
	z = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn9394(m, b+32, b+16, 2199408, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
e:
	m.G0 = b + 2112
	return
b:
	return
d:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(j)
	goto e
}
func Fn1640(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, o, d, e, p, q, r, g, s, t, h, f, u int32
	var v, w int32
	var x, i, c, j, y, z, A int64
	var B, C, D float64
	_ = o
	k = m.G0
	b = k - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(l-(b+160)) < 131073 {
		goto a
	}
	Fn8678(m, b+160)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	o = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = d + l1
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	q = *(*int32)(unsafe.Add(a, uint32(d+p)))
	r = *(*int32)(unsafe.Add(a, uint32(d+q)))
	g = d + r
	x = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[23]))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = x
	B = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[24])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = B
	C = *(*float64)(unsafe.Add(a, uint32(e)+8))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	D = *(*float64)(unsafe.Add(a, uint32(e)+24))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	h = Fn10114(m, l1, 2)
	a = m.M
	f = d + h
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(t)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = D
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(s)
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = C
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	v = Fn10113(m, u+6160, h)
	a = m.M
	i = 6
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	j = 7
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(v)
	y = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	A = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		m.G0 = b + 2208
		return
	}
b:
	return
}
func Fn1641(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, f, g, l, n, c, o, p int32
	var q, r, h, d, s, e, t, u, v, w, x, y, z, A int64
	var B, C, D float64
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
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	g = f + l1
	q = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = q
	B = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = B
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	n = *(*int32)(unsafe.Add(a, uint32(f+l)))
	c = f + n
	r = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = r
	C = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[15])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = C
	D = *(*float64)(unsafe.Add(a, uint32(c)+3208))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = D
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3216)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	s = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	Fn9881(m, b+144, b+96, b+80)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	t = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	x = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	z = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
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
func Fn1683(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, f, g, l, n, c, o, p int32
	var q, r, h, d, s, e, t, u, v, w, x, y, z, A int64
	var B, C, D float64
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
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	g = f + l1
	q = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = q
	B = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = B
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	n = *(*int32)(unsafe.Add(a, uint32(f+l)))
	c = f + n
	r = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = r
	C = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[15])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = C
	D = *(*float64)(unsafe.Add(a, uint32(c)+3208))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = D
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3216)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	s = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	Fn9881(m, b+144, b+96, b+80)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	t = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	x = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	z = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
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
func Fn1691(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var i, a, j, k, e, d, l, n, f, o, p int32
	var q, r float64
	var g, s, c, h, t, u, v, w, x, y, z, A, B, C, D int64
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
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	d = e + l1
	q = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+192)) = q
	g = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	s = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = s
	Fn10157(m, a+176, a+112, 721656, 5821944)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	f = e + n
	r = *(*float64)(unsafe.Add(b, uint32(f)+3592))
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = r
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	h = int64(*(*uint8)(unsafe.Add(b, uint32(f)+3600)))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	t = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = v
	w = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = x
	Fn9876(m, a+144, a+96, a+80, a+64, a+48)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = D
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	p = m.ExcPending
	if p == 0 {
		m.G0 = a + 2256
		return
	}
a:
	return
}
func Fn1703(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, p, g, c, d, q, e, f, r, h, i, j, s, t int32
	var u int32
	var k, v, w, x, y, z, l, A, B, C, D, E int64
	var F, G float64
	n = m.G0
	b = n - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(o-(b+96)) < 131073 {
		goto b
	}
	Fn8678(m, b+96)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	F = *(*float64)(unsafe.Add(a, uint32(l1)))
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
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[25])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + r
	i = f & 65535
	j = i << 3
	w = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	G = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = G
d:
	z = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	A = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	Fn9881(m, b+80, b+32, b+16)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	Fn10157(m, l0, b, 368, 3622416)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		m.G0 = b + 2144
		return
	}
a:
	return
e:
	d = base.I32_trunc_sat_f64_u(F)
	goto f
c:
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	Fn9162(m, b+64, b+48, 269720, 3622344)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1714(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, b, g, h, i, c, j, k, l int32
	var n, o float64
	var d, p, e, q, r, s, t, u, v, w, x, y, z, A, B, C int64
	f = m.G0
	b = f - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(g-(b+176)) < 131073 {
		goto b
	}
	Fn8678(m, b+176)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	c = i + l1
	n = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = n
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	p = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = p
	Fn10157(m, b+144, b+96, 468616, 4231968)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	o = *(*float64)(unsafe.Add(a, uint32(c)+24))
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	q = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = o
	t = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	v = *(*int64)(unsafe.Add(a, uint32(l4)))
	w = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	Fn9876(m, b+112, b+80, b+64, b+48, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto c
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2224
	return
a:
	return
c:
	B = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	goto d
}
func Fn1726(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, f, g, l, n, c, o, p int32
	var q, r, h, d, s, e, t, u, v, w, x, y, z, A int64
	var B, C, D float64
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
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	g = f + l1
	q = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = q
	B = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = B
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	n = *(*int32)(unsafe.Add(a, uint32(f+l)))
	c = f + n
	r = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = r
	C = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[15])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = C
	D = *(*float64)(unsafe.Add(a, uint32(c)+3208))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = D
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3216)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	s = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	Fn9881(m, b+144, b+96, b+80)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	t = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	x = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	z = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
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
func Fn1883(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var i, a, j, k, e, d, l, n, f, o, p int32
	var q, r float64
	var g, s, c, h, t, u, v, w, x, y, z, A, B, C, D int64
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
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	d = e + l1
	q = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+192)) = q
	g = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	s = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = s
	Fn10157(m, a+176, a+112, 721656, 5822088)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	f = e + n
	r = *(*float64)(unsafe.Add(b, uint32(f)+3592))
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = r
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	h = int64(*(*uint8)(unsafe.Add(b, uint32(f)+3600)))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	t = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = v
	w = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = x
	Fn9876(m, a+144, a+96, a+80, a+64, a+48)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = D
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	p = m.ExcPending
	if p == 0 {
		m.G0 = a + 2256
		return
	}
a:
	return
}
func Fn1959(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, o, f, c, g, p, q, d int32
	var r, s, h, t, u, v, w, x, y, z, A int64
	var e, i float64
	j = m.G0
	b = j - 2160
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(k-(b+96)) < 131073 {
		goto b
	}
	Fn8678(m, b+96)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
b:
	r = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	Fn10157(m, b+80, b+64, 97528, 4160112)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	f = o + l1
	e = *(*float64)(unsafe.Add(a, uint32(f)+24))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = base.I64_extend_i32_u(c)
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = e
	i = *(*float64)(unsafe.Add(a, uint32(b)+80))
	h = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if h != 1 {
		goto d
	}
	d = base.B2i32(c == 1) & base.F64_eq(i, e)
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(d)
	m.G0 = b + 2160
	return
c:
	return
d:
	g = base.I32_wrap_i64(h)
	if g&-129 != 67 {
		goto e
	}
	if c&127 == 67 {
		t = *(*int64)(unsafe.Add(a, uint32(b)+88))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
		u = *(*int64)(unsafe.Add(a, uint32(b)+80))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
		v = *(*int64)(unsafe.Add(a, uint32(b)+2144))
		*(*int64)(unsafe.Add(a, uint32(b))) = v
		w = *(*int64)(unsafe.Add(a, uint32(b)+2152))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
		p = Fn10130(m, b+16, b)
		a = m.M
		d = p
		goto a
	}
e:
	if g != c {
		d = 0
		goto a
	}
	if c == 4 {
		x = *(*int64)(unsafe.Add(a, uint32(b)+88))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
		y = *(*int64)(unsafe.Add(a, uint32(b)+80))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
		z = *(*int64)(unsafe.Add(a, uint32(b)+2144))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
		A = *(*int64)(unsafe.Add(a, uint32(b)+2152))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
		q = Fn10146(m, b+48, b+32)
		a = m.M
		d = base.B2i32(q == 0)
		goto a
	}
	d = base.B2i32(base.I32_trunc_sat_f64_u(i) == base.I32_trunc_sat_f64_u(e))
	goto a
}
func Fn2008(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var j, b, k, l, n, o, d, e, f, g, p, q int32
	var r, s, t, u, h, c, v, w, x, y, z, A, B, C, D, i int64
	var E float64
	j = m.G0
	b = j - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[2]))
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
	r = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	Fn10157(m, b+144, b+96, 131160, 2708880)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	d = o + l1
	e = Fn10129(m, b+80, 123896, 2)
	a = m.M
	if e != 0 {
		goto c
	}
	f = 32
d:
	h = int64(*(*uint8)(unsafe.Add(a, uint32(d+f))))
	if e != 0 {
		goto e
	}
	g = 24
f:
	E = *(*float64)(unsafe.Add(a, uint32(d+g)))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = E
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	v = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn9933(m, b+112, b+64, b+48, b+32, b+16, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q == 0 {
		goto g
	}
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
h:
	m.G0 = b + 2208
	return
a:
	return
c:
	f = 16
	goto d
e:
	g = 8
	goto f
g:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	goto h
}
func Fn2140(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, b, i, j, d, e, c, k, f, l, n, o int32
	var p, q, r float64
	var s, t, g, u, v, w, x, y, z, A, B, C int64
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
	p = *(*float64)(unsafe.Add(a, uint32(l3)))
	q = *(*float64)(unsafe.Add(a, uint32(l4)))
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	d = 3
	Fn9120(m, b+96, d)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	r = *(*float64)(unsafe.Add(a, uint32(b)+96))
	c = e + base.I32_trunc_sat_f64_u(r)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(t)
	k = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(s)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4684398371639656448
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = q
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = p
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(d)
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[26])))
	if f != 0 {
		goto c
	}
	l = Fn10115(m, 507360)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(l)
	g = 72
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	u = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	Fn9394(m, b+64, b+48, 2308920, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o == 0 {
		goto e
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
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
	B = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	goto f
}
func Fn2161(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, n, o, g, c, d, p, e, f, q, h, i, j, r, s int32
	var t int32
	var k, u, v, w, x, y, z, A, B, C, D, E, F int64
	var G, H float64
	l = m.G0
	b = l - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(n-(b+112)) < 131073 {
		goto b
	}
	Fn8678(m, b+112)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	G = *(*float64)(unsafe.Add(a, uint32(l1)))
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if u == 7 {
		goto e
	}
	d = g
f:
	if d == 0 {
		e = g
		goto g
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = p
g:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[27])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + q
	i = f & 65535
	j = i << 3
	v = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	H = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = H
d:
	y = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	Fn10157(m, b+80, b+32, 111736, 5916480)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	Fn9886(m, l0, b+16, b)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		m.G0 = b + 2160
		return
	}
a:
	return
e:
	d = base.I32_trunc_sat_f64_u(G)
	goto f
c:
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	Fn9162(m, b+64, b+48, 592120, 5916408)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn2185(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, j, c, k, l, n int32
	var o, e, p, q, r, s, t, u, v, d, w, x, y, z, A, B int64
	var f int64
	var C, D float64
	g = m.G0
	b = g - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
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
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	c = j + l1
	o = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	C = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = C
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+208)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	D = *(*float64)(unsafe.Add(a, uint32(c)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = D
	p = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = r
	Fn9878(m, b+176, b+112, b+96)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	Fn9900(m, b+160, b+80, b+64)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	w = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	A = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	Fn9876(m, b+128, b+48, b+32, b+16, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		f = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
		*(*int64)(unsafe.Add(a, uint32(l0))) = f
		m.G0 = b + 2272
		return
	}
a:
	return
}
func Fn2271(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, b, o, p, g, c, d, q, e, f, r, h, i, j, s, t int32
	var u, v float64
	var w, x, y, z, k, l, A, B, C, D, E, F int64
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
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[28])))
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
	Fn9870(m, b+64, b+32, b+16, b)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
		F = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = F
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
	Fn9162(m, b+64, b+48, 308856, 3560496)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn2280(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var h, a, i, j, d, c, k, e, l, n, o, p int32
	var q, r float64
	var f, g, s, t, u, v, w, x, y, z, A, B, C, D, E, F int64
	h = m.G0
	a = h - 2256
	m.G0 = a
	if 33030144 <= uint32(a+208) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(i-(a+208)) < 131073 {
		goto b
	}
	Fn8678(m, a+208)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	c = d + l1
	q = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+192)) = q
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	e = d + k
	r = *(*float64)(unsafe.Add(b, uint32(e)+88))
	*(*float64)(unsafe.Add(b, uint32(a)+176)) = r
	f = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = f
	g = int64(*(*uint8)(unsafe.Add(b, uint32(e)+96)))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = f
	s = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = g
	t = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = t
	Fn9878(m, a+160, a+112, a+96)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = v
	Fn10157(m, a+144, a+80, 130592, 4367040)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = x
	Fn10157(m, a+128, a+64, 3152, 4367112)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a))) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = F
	Fn9876(m, l0, a+48, a+32, a+16, a)
	b = m.M
	p = m.ExcPending
	if p == 0 {
		m.G0 = a + 2256
		return
	}
a:
	return
}
func Fn2470(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, b, n, o, p, f, q, r, g, s int32
	var e, h, c, i, t, u, v, d, j, w, x, y, k int64
	var z, A, B float64
	l = m.G0
	b = l - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(n-(b+160)) < 131073 {
		goto b
	}
	Fn8678(m, b+160)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if h == e {
		goto e
	}
	if h != 7 {
		goto c
	}
	z = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(z) != 0 {
		goto c
	}
e:
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	f = p + l1
	A = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = A
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	i = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	t = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn9870(m, b+112, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	m.G0 = b + 2208
	return
a:
	return
c:
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	g = r + l1
	B = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = B
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	j = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	w = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	Fn9870(m, b+112, b+80, b+64, b+48)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn2489(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, n, f, c, o, p, q, g, r, s int32
	var d, h, e, t, i, u, j, v, w, x, y, z int64
	var A, B, C float64
	k = m.G0
	b = k - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(l-(b+160)) < 131073 {
		goto b
	}
	Fn8678(m, b+160)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	c = f + l1
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if o != 6 {
		goto d
	}
	A = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = A
	h = 6
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	t = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	Fn9881(m, l0, b+16, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	m.G0 = b + 2208
	return
a:
	return
d:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	g = f + q
	B = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[29])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = B
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[30]))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	u = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	Fn10157(m, b+128, b+80, 721312, 5483328)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	C = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = C
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	v = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	z = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9870(m, l0, b+64, b+48, b+32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2531(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, b, f, g, h, d, i, j, k, l int32
	var n, o, p, q, r, c, s, t, u, v, w, x, y, z, A, B int64
	var C float64
	e = m.G0
	b = e - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(f-(b+192)) < 131073 {
		goto b
	}
	Fn8678(m, b+192)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	d = h + l1
	n = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[31]))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n
	C = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[32])))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = C
	o = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p
	Fn10157(m, b+160, b+96, 721928, 5510184)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = r
	Fn10157(m, b+144, b+80, 722080, 5510256)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	s = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	Fn9870(m, b+128, b+64, b+48, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto c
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
d:
	m.G0 = b + 2240
	return
a:
	return
c:
	A = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	goto d
}
func Fn2711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var g, a, h, i, j, k, l int32
	var d, e, c, f, n, o, p, q, r, s, t, u, v, w, x, y int64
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
	d = 4680770533023809536
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = d
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = e
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = c
	f = 7
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	Fn9121(m, a+192, a+112, a+96, a+80)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = n
	o = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	q = *(*int64)(unsafe.Add(b, uint32(l4)))
	r = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = p
	s = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = s
	Fn2712(m, a+176, l1, a+64, a+48, a+32)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if l == 0 {
		goto c
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = v
	w = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = w
	Fn10004(m, l0, a+16, a)
	b = m.M
d:
	m.G0 = a + 2256
	return
a:
	return
c:
	x = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(l0))) = y
	goto d
}
func Fn2740(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var i, a, j, k, e, d, l, n, f, o, p int32
	var q, r float64
	var g, s, c, h, t, u, v, w, x, y, z, A, B, C, D int64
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
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	d = e + l1
	q = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+192)) = q
	g = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	s = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = s
	Fn10157(m, a+176, a+112, 721656, 5838216)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	f = e + n
	r = *(*float64)(unsafe.Add(b, uint32(f)+uint32(_consts[33])))
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = r
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	h = int64(*(*uint8)(unsafe.Add(b, uint32(f)+uint32(_consts[34]))))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	t = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = v
	w = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = x
	Fn9876(m, a+144, a+96, a+80, a+64, a+48)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = D
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	p = m.ExcPending
	if p == 0 {
		m.G0 = a + 2256
		return
	}
a:
	return
}
func Fn2930(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var i, a, j, k, e, d, l, n, f, o, p int32
	var q, r float64
	var g, s, c, h, t, u, v, w, x, y, z, A, B, C, D int64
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
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	d = e + l1
	q = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+192)) = q
	g = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	s = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = s
	Fn10157(m, a+176, a+112, 721656, 5838360)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	f = e + n
	r = *(*float64)(unsafe.Add(b, uint32(f)+4056))
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = r
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	h = int64(*(*uint8)(unsafe.Add(b, uint32(f)+4064)))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	t = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = v
	w = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = x
	Fn9876(m, a+144, a+96, a+80, a+64, a+48)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = D
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	p = m.ExcPending
	if p == 0 {
		m.G0 = a + 2256
		return
	}
a:
	return
}
func Fn2957(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, b, i, j, k, l, n, o, p int32
	var c, d, q, r, e, f, s, t, u, v, w, x, y, z, A, B int64
	var g int64
	var C float64
	h = m.G0
	b = h - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(i-(b+144)) < 131073 {
		goto b
	}
	Fn8678(m, b+144)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	d = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if d == c {
		goto c
	}
	if d != 7 {
		goto d
	}
	C = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(C) == 0 {
		goto c
	}
d:
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = r
	Fn10157(m, b+128, b+80, 162928, 3930792)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	f = 4681373615151644672
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	s = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	u = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	Fn2955(m, b+96, b+64, b+48, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	Fn2956(m, b+96, b+16, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto e
	}
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
f:
	m.G0 = b + 2192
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
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	goto f
}
func Fn2958(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, b, i, j, k, l, n, o, p int32
	var c, d, q, r, e, f, s, t, u, v, w, x, y, z, A, B int64
	var g int64
	var C float64
	h = m.G0
	b = h - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(i-(b+144)) < 131073 {
		goto b
	}
	Fn8678(m, b+144)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	d = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if d == c {
		goto c
	}
	if d != 7 {
		goto d
	}
	C = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(C) == 0 {
		goto c
	}
d:
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = r
	Fn10157(m, b+128, b+80, 162928, 3933528)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	f = 4641803840935428096
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	s = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	u = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	Fn2955(m, b+96, b+64, b+48, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	Fn2956(m, b+96, b+16, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto e
	}
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
f:
	m.G0 = b + 2192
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
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	goto f
}
func Fn2959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, b, i, j, k, l, n, o, p int32
	var c, d, q, r, e, f, s, t, u, v, w, x, y, z, A, B int64
	var g int64
	var C float64
	h = m.G0
	b = h - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(i-(b+144)) < 131073 {
		goto b
	}
	Fn8678(m, b+144)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	d = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if d == c {
		goto c
	}
	if d != 7 {
		goto d
	}
	C = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(C) == 0 {
		goto c
	}
d:
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = r
	Fn10157(m, b+128, b+80, 162928, 3933744)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	f = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	s = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	u = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	Fn2955(m, b+96, b+64, b+48, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	Fn2956(m, b+96, b+16, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto e
	}
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
f:
	m.G0 = b + 2192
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
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	goto f
}
func Fn3151(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var i, a, j, k, e, d, l, n, f, o, p int32
	var q, r float64
	var g, s, c, h, t, u, v, w, x, y, z, A, B, C, D int64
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
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	d = e + l1
	q = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+192)) = q
	g = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	s = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = s
	Fn10157(m, a+176, a+112, 721656, 5830656)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	f = e + n
	r = *(*float64)(unsafe.Add(b, uint32(f)+3912))
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = r
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	h = int64(*(*uint8)(unsafe.Add(b, uint32(f)+3920)))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	t = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = v
	w = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = x
	Fn9876(m, a+144, a+96, a+80, a+64, a+48)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = D
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	p = m.ExcPending
	if p == 0 {
		m.G0 = a + 2256
		return
	}
a:
	return
}
func Fn3204(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var j, a, k, l, e, d, n, o, f, p, q int32
	var r, s float64
	var g, t, c, h, i, u, v, w, x, y, z, A, B, C int64
	j = m.G0
	a = j - 2272
	m.G0 = a
	if 33030144 <= uint32(a+224) {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(k-(a+224)) < 131073 {
		goto b
	}
	Fn8678(m, a+224)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	d = e + l1
	r = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = r
	g = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	t = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = t
	Fn10157(m, a+192, a+112, 721656, 5823384)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(d)))
	f = e + o
	s = *(*float64)(unsafe.Add(b, uint32(f)+4008))
	*(*float64)(unsafe.Add(b, uint32(a)+176)) = s
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	h = 1
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = c
	i = int64(*(*uint8)(unsafe.Add(b, uint32(f)+4016)))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	u = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = v
	w = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = w
	Fn9876(m, a+160, a+96, a+80, a+64, a+48)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a))) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = C
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	q = m.ExcPending
	if q == 0 {
		m.G0 = a + 2272
		return
	}
a:
	return
}
func Fn3218(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, s, g, c, h, d, t, e, f, u, i, j, k, v int32
	var w int32
	var l, x, y, z, n, o, A, B, C, D int64
	var p, E float64
	q = m.G0
	b = q - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(r-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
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
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	p = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = p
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
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	E = *(*float64)(unsafe.Add(a, uint32(i+k+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = E
d:
	n = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	A = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		m.G0 = b + 2160
		return
	}
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(p)
	goto f
c:
	y = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	Fn9162(m, b+64, b+48, 245184, 3071400)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn3306(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, b, j, k, l, f, d, n, e, o, p, q, r int32
	var s, t, g, c, u, v, w, x, y, h int64
	var z, A float64
	_ = l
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
	l = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	d = f + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	z = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = z
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	e = f + n
	t = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = t
	A = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = A
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	p = Fn10113(m, o+7452, l1)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(p)
	g = 6
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	u = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn7139(m, b+96, b+80, q, b+64, b+48, b+32, b+16, b)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		h = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
		*(*int64)(unsafe.Add(a, uint32(l0))) = h
		m.G0 = b + 2256
		return
	}
b:
	return
}
func Fn3355(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, b, j, k, l, f, d, n, e, o, p, q, r int32
	var s, t, g, c, u, v, w, x, y, h int64
	var z, A float64
	_ = l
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
	l = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	d = f + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	z = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = z
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	e = f + n
	t = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = t
	A = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = A
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	p = Fn10113(m, o+7452, l1)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(p)
	g = 6
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	u = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn7139(m, b+96, b+80, q, b+64, b+48, b+32, b+16, b)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		h = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
		*(*int64)(unsafe.Add(a, uint32(l0))) = h
		m.G0 = b + 2256
		return
	}
b:
	return
}
func Fn3466(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, o, f, c, g, p, q, d int32
	var r, s, h, t, u, v, w, x, y, z, A int64
	var e, i float64
	j = m.G0
	b = j - 2160
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(k-(b+96)) < 131073 {
		goto b
	}
	Fn8678(m, b+96)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
b:
	r = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	Fn10157(m, b+80, b+64, 3152, 3917256)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	f = o + l1
	e = *(*float64)(unsafe.Add(a, uint32(f)+8))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = base.I64_extend_i32_u(c)
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = e
	i = *(*float64)(unsafe.Add(a, uint32(b)+80))
	h = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if h != 1 {
		goto d
	}
	d = base.B2i32(c == 1) & base.F64_eq(i, e)
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(d)
	m.G0 = b + 2160
	return
c:
	return
d:
	g = base.I32_wrap_i64(h)
	if g&-129 != 67 {
		goto e
	}
	if c&127 == 67 {
		t = *(*int64)(unsafe.Add(a, uint32(b)+88))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
		u = *(*int64)(unsafe.Add(a, uint32(b)+80))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
		v = *(*int64)(unsafe.Add(a, uint32(b)+2144))
		*(*int64)(unsafe.Add(a, uint32(b))) = v
		w = *(*int64)(unsafe.Add(a, uint32(b)+2152))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
		p = Fn10130(m, b+16, b)
		a = m.M
		d = p
		goto a
	}
e:
	if g != c {
		d = 0
		goto a
	}
	if c == 4 {
		x = *(*int64)(unsafe.Add(a, uint32(b)+88))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
		y = *(*int64)(unsafe.Add(a, uint32(b)+80))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
		z = *(*int64)(unsafe.Add(a, uint32(b)+2144))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
		A = *(*int64)(unsafe.Add(a, uint32(b)+2152))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
		q = Fn10146(m, b+48, b+32)
		a = m.M
		d = base.B2i32(q == 0)
		goto a
	}
	d = base.B2i32(base.I32_trunc_sat_f64_u(i) == base.I32_trunc_sat_f64_u(e))
	goto a
}
func Fn3562(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var i, a, j, k, e, d, l, n, f, o, p int32
	var q, r float64
	var g, s, c, h, t, u, v, w, x, y, z, A, B, C, D int64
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
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	d = e + l1
	q = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+192)) = q
	g = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	s = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = s
	Fn10157(m, a+176, a+112, 721656, 5809704)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	f = e + n
	r = *(*float64)(unsafe.Add(b, uint32(f)+uint32(_consts[36])))
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = r
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	h = int64(*(*uint8)(unsafe.Add(b, uint32(f)+uint32(_consts[37]))))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	t = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = v
	w = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = x
	Fn9876(m, a+144, a+96, a+80, a+64, a+48)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = D
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	p = m.ExcPending
	if p == 0 {
		m.G0 = a + 2256
		return
	}
a:
	return
}
func Fn3694(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, g, h, i, c, j, k, l, n, o, p int32
	var q float64
	var d, r, s, t, u, v, w, x, y, z, A, B, C, D, e int64
	f = m.G0
	b = f - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(g-(b+192)) < 131073 {
		goto b
	}
	Fn8678(m, b+192)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	c = i + l1
	q = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = q
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	r = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = r
	Fn10157(m, b+160, b+96, 725520, 5557992)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = t
	Fn10157(m, b+144, b+80, 3152, 5558064)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	Fn9870(m, b+128, b+64, b+48, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if j != 0 {
		goto c
	}
	Fn10017(m, 42, 96824)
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
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn9166(m, b+112, b+16, 3152, b, 5558136, 1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 2240
	return
}
func Fn3846(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, e, c, d, l, f, n, o, p int32
	var q, r, s, g, t, u, v, w, x, y, z, A, B, h int64
	var C, D, E, F float64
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
	c = e + l1
	q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	C = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = C
	r = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = r
	D = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = D
	E = *(*float64)(unsafe.Add(a, uint32(l3)))
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	Fn9120(m, b+112, 2)
	a = m.M
	F = *(*float64)(unsafe.Add(a, uint32(b)+112))
	d = e + base.I32_trunc_sat_f64_u(F)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(s)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = E
	l = 1
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(l)
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[38])))
	if f != 0 {
		goto c
	}
	n = Fn10115(m, 740024)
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
	Fn9394(m, b+80, b+64, 2488992, b+48)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
d:
	w = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+136))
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
		m.G0 = b + 2208
		return
	}
b:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(f)
	goto d
}
func Fn3995(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var i, a, j, k, e, d, l, n, f, o, p int32
	var q, r float64
	var g, s, c, h, t, u, v, w, x, y, z, A, B, C, D int64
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
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	d = e + l1
	q = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+192)) = q
	g = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	s = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = s
	Fn10157(m, a+176, a+112, 721656, 5823528)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	f = e + n
	r = *(*float64)(unsafe.Add(b, uint32(f)+uint32(_consts[39])))
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = r
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	h = int64(*(*uint8)(unsafe.Add(b, uint32(f)+uint32(_consts[40]))))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	t = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = v
	w = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = x
	Fn9876(m, a+144, a+96, a+80, a+64, a+48)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = D
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	p = m.ExcPending
	if p == 0 {
		m.G0 = a + 2256
		return
	}
a:
	return
}
func Fn4119(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, b, l, n, o, d, p, q int32
	var c, i, j, r, s, t, u, v, w, x, y, e, f int64
	var z, A, g, h float64
	k = m.G0
	b = k - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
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
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	d = o + l1
	z = *(*float64)(unsafe.Add(a, uint32(d)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	i = int64(*(*uint8)(unsafe.Add(a, uint32(d)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	A = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[41])))
	j = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[42]))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = A
	r = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	u = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	Fn9876(m, b+128, b+80, b+64, b+48, b+32)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	Fn9900(m, b+96, b+16, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+104))
	if e == 0 {
		goto d
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+96))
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
	m.G0 = b + 2224
	return
a:
	return
}
func Fn4162(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var i, a, j, k, e, d, l, n, f, o, p int32
	var q, r float64
	var g, s, c, h, t, u, v, w, x, y, z, A, B, C, D int64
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
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	d = e + l1
	q = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+192)) = q
	g = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	s = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = s
	Fn10157(m, a+176, a+112, 721656, 5830512)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	f = e + n
	r = *(*float64)(unsafe.Add(b, uint32(f)+4040))
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = r
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	h = int64(*(*uint8)(unsafe.Add(b, uint32(f)+4048)))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	t = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = v
	w = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = x
	Fn9876(m, a+144, a+96, a+80, a+64, a+48)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = D
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	p = m.ExcPending
	if p == 0 {
		m.G0 = a + 2256
		return
	}
a:
	return
}
func Fn4329(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, p, q, g, c, d, r, e, f, s, h, i, j, t, u int32
	var v int32
	var w, x float64
	var y, z, A, B, k, l, C, D, E, F, n int64
	o = m.G0
	b = o - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(p-(b+80)) < 131073 {
		goto b
	}
	Fn8678(m, b+80)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	w = *(*float64)(unsafe.Add(a, uint32(l2)))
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
	r = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = r
f:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[43])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + s
	i = f & 65535
	j = i << 3
	z = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	x = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = x
g:
	k = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn9881(m, b+48, b+16, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v == 0 {
		goto h
	}
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
i:
	m.G0 = b + 2128
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(w)
	goto e
c:
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	Fn9162(m, b+48, b+32, 444040, 3976512)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto g
h:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	goto i
}
func Fn4383(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, n, o, p, g, c, d, q, e, f, r, h, i, j, s int32
	var t, u, v int32
	var w float64
	var x, y, z, A, B, C, D, k int64
	l = m.G0
	b = l - 2112
	m.G0 = b
	if 33030144 <= uint32(b+32) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(n-(b+32)) < 131073 {
		goto b
	}
	Fn8678(m, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = 4607182418800017408
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	w = *(*float64)(unsafe.Add(a, uint32(l2)))
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if x == 7 {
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
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[44])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + r
	i = f & 65535
	j = i << 3
	*(*int64)(unsafe.Add(a, uint32(h+j+f&65528)+8)) = 4607182418800017408
	s = 2
	*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))) = uint8(s)
h:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if u == 0 {
		goto i
	}
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
j:
	m.G0 = b + 2112
	return
a:
	return
d:
	Fn10017(m, 42, 96824)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d = base.I32_trunc_sat_f64_u(w)
	goto f
c:
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn9166(m, b+2096, b+16, 429320, b, 4197264, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto h
i:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	goto j
}
func Fn4460(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, l, d, e, c, n, f, o, p int32
	var q, r, s, t, u, v, g, w, x, y int64
	var z, A, B float64
	h = m.G0
	b = h - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(i-(b+96)) < 131073 {
		goto b
	}
	Fn8678(m, b+96)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	Fn10157(m, b+80, b+48, 430152, 5105688)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+80))
	s = *(*int64)(unsafe.Add(a, uint32(b)+88))
	t = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	Fn10157(m, b+80, b+32, 594416, 5105760)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+80))
	v = *(*int64)(unsafe.Add(a, uint32(b)+88))
	d = 3
	Fn9120(m, l0, d)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	B = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = e + base.I32_trunc_sat_f64_u(B)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(s)
	n = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(v)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4693445015874043904
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = z
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = A
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(d)
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[45])))
	if f != 0 {
		goto c
	}
	o = Fn10115(m, 674288)
	a = m.M
	g = 72
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(o)
	w = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	Fn9394(m, b+80, b+16, 2429376, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
d:
	m.G0 = b + 2144
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(f)
	goto d
}
func Fn4550(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, g, c, d, p, e, f, q, h, i, j, r, s int32
	var t int32
	var u, v float64
	var w, x, y, z, A, B, k, C, D, E, F, G int64
	l = m.G0
	b = l - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(n-(b+96)) < 131073 {
		goto a
	}
	Fn8678(m, b+96)
	a = m.M
	o = m.ExcPending
	if o != 0 {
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
	p = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = p
g:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[46])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + q
	i = f & 65535
	j = i << 3
	x = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	v = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = v
d:
	A = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	s = Fn10115(m, 309160)
	a = m.M
	k = 72
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	C = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(s)
	D = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	G = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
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
	Fn9162(m, b+64, b+48, 304992, 3577056)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn4557(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var h, b, i, j, k, d, l, n int32
	var o float64
	var c, e, f, g, p, q, r, s, t, u, v, w, x, y, z, A int64
	var B int64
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
	d = k + l1
	o = *(*float64)(unsafe.Add(a, uint32(d)+456))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = o
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	f = 4683494023325810688
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	g = int64(*(*uint8)(unsafe.Add(a, uint32(d)+464)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	p = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	u = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	Fn9924(m, b+160, b+112, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto c
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2240
	return
b:
	return
c:
	A = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	goto d
}
func Fn4602(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	D = *(*float64)(unsafe.Add(a, uint32(f)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = D
	i = int64(*(*uint8)(unsafe.Add(a, uint32(f)+208)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	y = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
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
	u = Fn10113(m, t+4270, c)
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
func Fn4698(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var h, a, i, j, k, f, l, n, o int32
	var p float64
	var c, g, q, r, s, d, t, u, v, w, e, x, y, z, A int64
	h = m.G0
	a = h - 2288
	m.G0 = a
	if 33030144 <= uint32(a+240) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(i-(a+240)) < 131073 {
		goto b
	}
	Fn8678(m, a+240)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(b, _consts[0]))
	f = k + l1
	p = *(*float64)(unsafe.Add(b, uint32(f)+104))
	*(*float64)(unsafe.Add(b, uint32(a)+224)) = p
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	g = int64(*(*uint8)(unsafe.Add(b, uint32(f)+112)))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	q = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = q
	r = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = r
	s = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = s
	Fn9870(m, a+208, a+128, a+112, a+96)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
	t = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = v
	w = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = w
	Fn9870(m, a+192, a+80, a+64, a+48)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = e
	x = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = y
	z = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a))) = z
	A = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = A
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	o = m.ExcPending
	if o == 0 {
		m.G0 = a + 2288
		return
	}
a:
	return
}
func Fn4700(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	u = Fn10113(m, t+4809, f)
	a = m.M
	i = c + h
	v = 6
	*(*uint8)(unsafe.Add(a, uint32(i)+176)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(i)+168)) = base.F64_convert_i32_u(u)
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
func Fn4722(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, s, g, c, h, d, t, e, f, u, i, j, k, v int32
	var w int32
	var l, x, y, z, n, o, A, B, C, D int64
	var p, E float64
	q = m.G0
	b = q - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(r-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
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
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	p = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = p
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
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[47])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	i = c + u
	j = f & 65535
	k = j << 3
	x = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	E = *(*float64)(unsafe.Add(a, uint32(i+k+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = E
d:
	n = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	A = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		m.G0 = b + 2160
		return
	}
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(p)
	goto f
c:
	y = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	Fn9162(m, b+64, b+48, 244440, 2964048)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn4937(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, h, i, j, k, l int32
	var c, e, n, o, p, q, d, r, s, t, u, v, w, x, y int64
	var z float64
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
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	e = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if e == c {
		goto d
	}
	if e != 7 {
		goto c
	}
	z = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(z) != 0 {
		goto c
	}
d:
	Fn10017(m, 42, 96968)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o
	Fn10157(m, b+144, b+96, 504008, 4417152)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	Fn10157(m, b+128, b+80, 149184, 4417224)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	s = *(*int64)(unsafe.Add(a, uint32(l3)))
	t = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	v = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.G0 = b + 2208
	return
}
func Fn4985(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	u = Fn10113(m, t+4804, f)
	a = m.M
	i = c + h
	v = 6
	*(*uint8)(unsafe.Add(a, uint32(i)+192)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(i)+184)) = base.F64_convert_i32_u(u)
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
func Fn5078(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, s, g, c, h, d, t, e, f, u, i, j, k, v int32
	var w int32
	var l, x, y, z, n, o, A, B, C, D int64
	var p, E float64
	q = m.G0
	b = q - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(r-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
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
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	p = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = p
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
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[48])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	i = c + u
	j = f & 65535
	k = j << 3
	x = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	E = *(*float64)(unsafe.Add(a, uint32(i+k+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = E
d:
	n = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	A = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		m.G0 = b + 2160
		return
	}
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(p)
	goto f
c:
	y = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	Fn9162(m, b+64, b+48, 279936, 3189552)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn5125(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var n, a, o, p, q, r, s int32
	var d, t, u, e, c, f, g, h, i, v, w, j int64
	var k, l float64
	n = m.G0
	a = n - 2224
	m.G0 = a
	if 33030144 <= uint32(a+176) {
		goto c
	}
	o = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(o-(a+176)) < 131073 {
		goto c
	}
	Fn8678(m, a+176)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
c:
	d = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if 1 < uint64(d+-1) {
		goto d
	}
	k = *(*float64)(unsafe.Add(b, uint32(l1)))
	l = float64(0)
	if base.F64_gt(k, l)|base.F64_lt(k, l) != 1 {
		goto a
	}
e:
	j = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(b, uint32(l0))) = j
	m.G0 = a + 2224
	return
b:
	return
a:
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = e
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	f = 7
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = f
	g = 4689028140226314240
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = g
	h = 195
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c
	i = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	Fn9118(m, a+160, a+64, a+48, a+32, a+16)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a))) = w
	Fn10015(m, a)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if d == 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = u
	q = Fn10003(m, a+80)
	b = m.M
	if q != 0 {
		goto e
	}
	goto a
	goto a
}
func Fn5524(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, i, d, j, k, l int32
	var c, n, o, p, q, r, s, t, u, v, w, x, y int64
	e = m.G0
	b = e - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(f-(b+160)) < 131073 {
		goto b
	}
	Fn8678(m, b+160)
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
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	Fn10157(m, b+144, b+80, 97528, 4856568)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	Fn10157(m, b+128, b+64, 139696, 4856640)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	d = Fn10129(m, b+48, 48096, 6)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(d)
	if d == 0 {
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	Fn10157(m, b+112, b+32, 97528, 4856712)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	Fn10157(m, b+96, b+16, 607976, 4856784)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	l = Fn10129(m, b, 646224, 12)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(l)
c:
	m.G0 = b + 2208
	return
a:
	return
}
func Fn5525(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, i, d, j, k, l int32
	var c, n, o, p, q, r, s, t, u, v, w, x, y int64
	e = m.G0
	b = e - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(f-(b+160)) < 131073 {
		goto b
	}
	Fn8678(m, b+160)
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
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	Fn10157(m, b+144, b+80, 97528, 4857288)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	Fn10157(m, b+128, b+64, 139696, 4857360)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	d = Fn10129(m, b+48, 48096, 6)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(d)
	if d == 0 {
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	Fn10157(m, b+112, b+32, 97528, 4857432)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	Fn10157(m, b+96, b+16, 607976, 4857504)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	l = Fn10129(m, b, 646256, 10)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(l)
c:
	m.G0 = b + 2208
	return
a:
	return
}
func Fn5526(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, i, d, j, k, l int32
	var c, n, o, p, q, r, s, t, u, v, w, x, y int64
	e = m.G0
	b = e - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(f-(b+160)) < 131073 {
		goto b
	}
	Fn8678(m, b+160)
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
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	Fn10157(m, b+144, b+80, 97528, 4856928)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	Fn10157(m, b+128, b+64, 139696, 4857000)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	d = Fn10129(m, b+48, 48096, 6)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(d)
	if d == 0 {
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	Fn10157(m, b+112, b+32, 97528, 4857072)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	Fn10157(m, b+96, b+16, 607976, 4857144)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	l = Fn10129(m, b, 646240, 10)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(l)
c:
	m.G0 = b + 2208
	return
a:
	return
}
func Fn5554(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var f, a, g, h, i, j, k, l, n, o, p, c int32
	var d, q, r, s, t, u, v, w, x, e, y, z, A, B, C int64
	var D float64
	f = m.G0
	a = f - 2192
	m.G0 = a
	if 33030144 <= uint32(a+128) {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(g-(a+128)) < 131073 {
		goto b
	}
	Fn8678(m, a+128)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = d
	q = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = q
	r = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = r
	Fn5556(m, a+112, a+80)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(a)+120))
	switch j + -11 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = x
	Fn10157(m, a+96, a+32, 293344, 4920792)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = 0
	e = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = e
	y = *(*int64)(unsafe.Add(b, uint32(a)+104))
	if y != e {
		goto f
	}
	D = *(*float64)(unsafe.Add(b, uint32(a)+96))
	c = base.F64_gt(D, float64(0))
g:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_convert_i32_u(c)
	m.G0 = a + 2192
	return
a:
	return
d:
	u = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = v
	Fn8796(m, a+96, a+64)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto c
e:
	s = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = t
	Fn8760(m, a+96, a+48)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto c
f:
	z = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a))) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = C
	o = Fn10149(m, a+16, a)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = base.B2i32(o == 1)
	goto g
}
func Fn5563(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, i, d, j, k, l int32
	var c, n, o, p, q, r, s, t, u, v, w, x, y int64
	e = m.G0
	b = e - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(f-(b+160)) < 131073 {
		goto b
	}
	Fn8678(m, b+160)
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
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	Fn10157(m, b+144, b+80, 97528, 5233272)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	Fn10157(m, b+128, b+64, 139696, 5233344)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	d = Fn10129(m, b+48, 135696, 8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(d)
	if d == 0 {
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	Fn10157(m, b+112, b+32, 97528, 5233416)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	Fn10157(m, b+96, b+16, 607976, 5233488)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	l = Fn10129(m, b, 684904, 19)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(l)
c:
	m.G0 = b + 2208
	return
a:
	return
}
func Fn5564(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, i, d, j, k, l int32
	var c, n, o, p, q, r, s, t, u, v, w, x, y int64
	e = m.G0
	b = e - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(f-(b+160)) < 131073 {
		goto b
	}
	Fn8678(m, b+160)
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
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	Fn10157(m, b+144, b+80, 97528, 5233632)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	Fn10157(m, b+128, b+64, 139696, 5233704)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	d = Fn10129(m, b+48, 135696, 8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(d)
	if d == 0 {
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	Fn10157(m, b+112, b+32, 97528, 5233776)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	Fn10157(m, b+96, b+16, 607976, 5233848)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	l = Fn10129(m, b, 684928, 26)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(l)
c:
	m.G0 = b + 2208
	return
a:
	return
}
func Fn5657(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, i, d, j, k, l int32
	var c, n, o, p, q, r, s, t, u, v, w, x, y int64
	e = m.G0
	b = e - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(f-(b+160)) < 131073 {
		goto b
	}
	Fn8678(m, b+160)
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
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	Fn10157(m, b+144, b+80, 97528, 5085888)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	Fn10157(m, b+128, b+64, 139696, 5085960)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	d = Fn10129(m, b+48, 135696, 8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(d)
	if d == 0 {
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	Fn10157(m, b+112, b+32, 97528, 5086032)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	Fn10157(m, b+96, b+16, 607976, 5086104)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	l = Fn10129(m, b, 673040, 18)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(l)
c:
	m.G0 = b + 2208
	return
a:
	return
}
func Fn5699(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, i, d, j, k, l int32
	var c, n, o, p, q, r, s, t, u, v, w, x, y int64
	e = m.G0
	b = e - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(f-(b+160)) < 131073 {
		goto b
	}
	Fn8678(m, b+160)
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
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	Fn10157(m, b+144, b+80, 97528, 4850232)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	Fn10157(m, b+128, b+64, 139696, 4850304)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	d = Fn10129(m, b+48, 48096, 6)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(d)
	if d == 0 {
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	Fn10157(m, b+112, b+32, 97528, 4850376)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	Fn10157(m, b+96, b+16, 607976, 4850448)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	l = Fn10129(m, b, 645024, 12)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(l)
c:
	m.G0 = b + 2208
	return
a:
	return
}
func Fn5700(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, i, d, j, k, l int32
	var c, n, o, p, q, r, s, t, u, v, w, x, y int64
	e = m.G0
	b = e - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(f-(b+160)) < 131073 {
		goto b
	}
	Fn8678(m, b+160)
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
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	Fn10157(m, b+144, b+80, 97528, 4844544)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	Fn10157(m, b+128, b+64, 139696, 4844616)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	d = Fn10129(m, b+48, 135696, 8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(d)
	if d == 0 {
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	Fn10157(m, b+112, b+32, 97528, 4844688)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	Fn10157(m, b+96, b+16, 607976, 4844760)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	l = Fn10129(m, b, 643976, 21)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(l)
c:
	m.G0 = b + 2208
	return
a:
	return
}
func Fn5707(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var i, a, j, k, l, n, o, p int32
	var e, f, d, g, c, h, q, r, s, t, u int64
	i = m.G0
	a = i - 2288
	m.G0 = a
	if 33030144 <= uint32(a+240) {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(j-(a+240)) < 131073 {
		goto a
	}
	Fn8678(m, a+240)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	e = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = e
	f = 6
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = f
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = d
	g = 7
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	Fn8869(m, a+224, a+112, a+96, a+80)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, _consts[1]))
	o = Fn10113(m, n+8393, l1)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = base.F64_convert_i32_u(o)
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	h = 6
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	q = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = q
	r = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = r
	s = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a))) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = u
	Fn5809(m, l0, a+64, l1, a+48, a+32, a+16, a)
	b = m.M
	p = m.ExcPending
	if p == 0 {
		m.G0 = a + 2288
		return
	}
b:
	return
}
func Fn5789(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, i, d, j, k, l int32
	var c, n, o, p, q, r, s, t, u, v, w, x, y int64
	e = m.G0
	b = e - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(f-(b+160)) < 131073 {
		goto b
	}
	Fn8678(m, b+160)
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
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	Fn10157(m, b+144, b+80, 97528, 4884360)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	Fn10157(m, b+128, b+64, 139696, 4884432)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	d = Fn10129(m, b+48, 48096, 6)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(d)
	if d == 0 {
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	Fn10157(m, b+112, b+32, 97528, 4884504)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	Fn10157(m, b+96, b+16, 607976, 4884576)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	l = Fn10129(m, b, 654448, 15)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(l)
c:
	m.G0 = b + 2208
	return
a:
	return
}
func Fn5790(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, i, d, j, k, l int32
	var c, n, o, p, q, r, s, t, u, v, w, x, y int64
	e = m.G0
	b = e - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(f-(b+160)) < 131073 {
		goto b
	}
	Fn8678(m, b+160)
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
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	Fn10157(m, b+144, b+80, 97528, 4884072)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	Fn10157(m, b+128, b+64, 139696, 4884144)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	d = Fn10129(m, b+48, 48096, 6)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(d)
	if d == 0 {
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	Fn10157(m, b+112, b+32, 97528, 4884216)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	Fn10157(m, b+96, b+16, 607976, 4884288)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	l = Fn10129(m, b, 654424, 15)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(l)
c:
	m.G0 = b + 2208
	return
a:
	return
}
func Fn5791(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, i, d, j, k, l int32
	var c, n, o, p, q, r, s, t, u, v, w, x, y int64
	e = m.G0
	b = e - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(f-(b+160)) < 131073 {
		goto b
	}
	Fn8678(m, b+160)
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
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	Fn10157(m, b+144, b+80, 97528, 6116424)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	Fn10157(m, b+128, b+64, 139696, 6116496)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	d = Fn10129(m, b+48, 48096, 6)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(d)
	if d == 0 {
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	Fn10157(m, b+112, b+32, 97528, 6116568)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	Fn10157(m, b+96, b+16, 607976, 6116640)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	l = Fn10129(m, b, 843624, 15)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(l)
c:
	m.G0 = b + 2208
	return
a:
	return
}
func Fn5793(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, i, d, j, k, l int32
	var c, n, o, p, q, r, s, t, u, v, w, x, y int64
	e = m.G0
	b = e - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(f-(b+160)) < 131073 {
		goto b
	}
	Fn8678(m, b+160)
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
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	Fn10157(m, b+144, b+80, 97528, 5044488)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	Fn10157(m, b+128, b+64, 139696, 5044560)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	d = Fn10129(m, b+48, 135696, 8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(d)
	if d == 0 {
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	Fn10157(m, b+112, b+32, 97528, 5044632)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	Fn10157(m, b+96, b+16, 607976, 5044704)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	l = Fn10129(m, b, 669096, 15)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(l)
c:
	m.G0 = b + 2208
	return
a:
	return
}
func Fn5794(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, i, d, j, k, l int32
	var c, n, o, p, q, r, s, t, u, v, w, x, y int64
	e = m.G0
	b = e - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(f-(b+160)) < 131073 {
		goto b
	}
	Fn8678(m, b+160)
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
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	Fn10157(m, b+144, b+80, 97528, 6092736)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	Fn10157(m, b+128, b+64, 139696, 6092808)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	d = Fn10129(m, b+48, 135696, 8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(d)
	if d == 0 {
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	Fn10157(m, b+112, b+32, 97528, 6092880)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	Fn10157(m, b+96, b+16, 607976, 6092952)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	l = Fn10129(m, b, 843808, 22)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(l)
c:
	m.G0 = b + 2208
	return
a:
	return
}
func Fn5795(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, i, d, j, k, l int32
	var c, n, o, p, q, r, s, t, u, v, w, x, y int64
	e = m.G0
	b = e - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(f-(b+160)) < 131073 {
		goto b
	}
	Fn8678(m, b+160)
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
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	Fn10157(m, b+144, b+80, 97528, 6092160)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	Fn10157(m, b+128, b+64, 139696, 6092232)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	d = Fn10129(m, b+48, 135696, 8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(d)
	if d == 0 {
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	Fn10157(m, b+112, b+32, 97528, 6092304)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	Fn10157(m, b+96, b+16, 607976, 6092376)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	l = Fn10129(m, b, 843680, 21)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(l)
c:
	m.G0 = b + 2208
	return
a:
	return
}
func Fn5796(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, i, d, j, k, l int32
	var c, n, o, p, q, r, s, t, u, v, w, x, y int64
	e = m.G0
	b = e - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(f-(b+160)) < 131073 {
		goto b
	}
	Fn8678(m, b+160)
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
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	Fn10157(m, b+144, b+80, 97528, 6116784)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	Fn10157(m, b+128, b+64, 139696, 6116856)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	d = Fn10129(m, b+48, 135696, 8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(d)
	if d == 0 {
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	Fn10157(m, b+112, b+32, 97528, 6116928)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	Fn10157(m, b+96, b+16, 607976, 6117000)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	l = Fn10129(m, b, 843736, 17)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(l)
c:
	m.G0 = b + 2208
	return
a:
	return
}
func Fn5797(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, i, d, j, k, l int32
	var c, n, o, p, q, r, s, t, u, v, w, x, y int64
	e = m.G0
	b = e - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(f-(b+160)) < 131073 {
		goto b
	}
	Fn8678(m, b+160)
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
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	Fn10157(m, b+144, b+80, 97528, 6092448)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	Fn10157(m, b+128, b+64, 139696, 6092520)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	d = Fn10129(m, b+48, 135696, 8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(d)
	if d == 0 {
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	Fn10157(m, b+112, b+32, 97528, 6092592)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	Fn10157(m, b+96, b+16, 607976, 6092664)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	l = Fn10129(m, b, 843760, 15)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(l)
c:
	m.G0 = b + 2208
	return
a:
	return
}
func Fn5916(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, i, j, k, l, n, c int32
	var o, p, q, r, s, t, u, v, d, w, x, y, z, A int64
	var B, C float64
	e = m.G0
	b = e - 2160
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(f-(b+96)) < 131073 {
		goto b
	}
	Fn8678(m, b+96)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	Fn10157(m, l0, b+64, 214592, 4259328)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	Fn10157(m, b+80, b+48, 434784, 4259400)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if j == 1 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = 0
d:
	u = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	B = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.F64_eq(B, float64(0)) != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = 4616189618054758400
	d = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = d
	w = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if w != d {
		goto f
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+80))
	c = base.F64_lt(C, float64(4))
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(c)
e:
	m.G0 = b + 2160
	return
a:
	return
c:
	s = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	Fn8709(m, b+2144, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto d
f:
	x = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	l = Fn10149(m, b+16, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = base.B2i32(l == -1)
	goto g
}
func Fn5923(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, b, p, q, f, d, r, g, e, s, h, i, c, j, t, u int32
	var k, v, w, l, x, y, z int64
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
	n = *(*float64)(unsafe.Add(a, uint32(d)+552))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+544)))
	A = *(*float64)(unsafe.Add(a, uint32(d)+536))
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	B = *(*float64)(unsafe.Add(a, uint32(l3)))
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	C = *(*float64)(unsafe.Add(a, uint32(l2)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d)+560)))
	if g&127 != 67 {
		goto c
	}
	e = -32
d:
	s = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[49])))
	if s != base.I32_trunc_sat_f64_u(n) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[50]))) = 0
e:
	h = e + 4
	if h != 0 {
		e = h
		goto d
	}
c:
	i = 4
	Fn9120(m, l0, i)
	a = m.M
	D = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = f + base.I32_trunc_sat_f64_u(D)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = B
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = C
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = A
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = n
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(i)
	j = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[51])))
	if j != 0 {
		goto f
	}
	t = Fn10115(m, 569880)
	a = m.M
	l = 72
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(t)
	x = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	Fn9394(m, b+32, b+16, 2334624, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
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
func Fn6009(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, q, r, i, c, d, s, e, f, t, j, k, l, u, v int32
	var g int32
	var w, x, n, o float64
	var y, z, A, B, h, C, D, E int64
	p = m.G0
	b = p - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(q-(b+64)) < 131073 {
		goto a
	}
	Fn8678(m, b+64)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
a:
	i = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	w = *(*float64)(unsafe.Add(a, uint32(l1)))
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if y == 7 {
		goto e
	}
	d = i
f:
	if d == 0 {
		e = i
		goto g
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = s
g:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[52])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	j = c + t
	k = f & 65535
	l = k << 3
	z = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	x = *(*float64)(unsafe.Add(a, uint32(j+l+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = x
h:
	h = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	C = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	if 1 < uint64(h+-1) {
		goto i
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+48))
	o = float64(0)
	g = base.F64_gt(n, o) | base.F64_lt(n, o)
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(g)
	m.G0 = b + 2112
	return
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(w)
	goto f
c:
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	Fn9162(m, b+32, b+16, 430920, 4172568)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto h
i:
	if base.B2i32(h == 0) != 0 {
		g = 0
		goto d
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	v = Fn10003(m, b)
	a = m.M
	g = v
	goto d
}
func Fn6016(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var h, a, i, j, k, l, n int32
	var d, c, e, f, g, o, p, q, r, s, t, u, v, w, x int64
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
	d = 4694604519605010432
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = d
	c = 195
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = c
	e = 4686004483249930240
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	Fn9329(m, a+176, a+96, a+80)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = f
	g = 4692555648406126592
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = g
	o = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = f
	Fn9898(m, a+160, a+64, a+48, a+32)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if n == 0 {
		goto c
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = u
	v = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = v
	Fn10004(m, l0, a+16, a)
	b = m.M
d:
	m.G0 = a + 2240
	return
a:
	return
c:
	w = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(l0))) = x
	goto d
}
func Fn6045(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, p, g, c, d, q, e, f, r, h, i, j, s, t int32
	var u int32
	var k, v, w, x, y, l, z, A, B, C, D int64
	var E, F float64
	n = m.G0
	b = n - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(o-(b+80)) < 131073 {
		goto b
	}
	Fn8678(m, b+80)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	E = *(*float64)(unsafe.Add(a, uint32(l1)))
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
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[53])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + r
	i = f & 65535
	j = i << 3
	w = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	F = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = F
h:
	l = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	z = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	if base.I32_wrap_i64(l) != 5 {
		goto i
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	Fn9238(m, l0, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	m.G0 = b + 2128
	return
a:
	return
e:
	d = base.I32_trunc_sat_f64_u(E)
	goto f
c:
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	Fn9162(m, b+48, b+32, 149184, 5466552)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto h
i:
	C = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	Fn10157(m, l0, b+16, 592344, 5466624)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn6129(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var n, b, o, p, g, c, d, q, e, f, r, h, i, j, s, t int32
	var u, v float64
	var w, x, y, z, k, l, A, B, C, D, E, F int64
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
	u = *(*float64)(unsafe.Add(a, uint32(l2)))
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
	q = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = q
g:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[54])))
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
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn9873(m, b+64, b+32, b+16, b)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
		F = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = F
		m.G0 = b + 2144
		return
	}
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(u)
	goto f
c:
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	Fn9162(m, b+64, b+48, 521512, 4451424)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn6241(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, n, o, g, c, d, p, e, f, q, h, i, j, r, s int32
	var t int32
	var u, v float64
	var w, x, y, z, A, B, C, D, E, F, G, H, k int64
	l = m.G0
	b = l - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(n-(b+112)) < 131073 {
		goto b
	}
	Fn8678(m, b+112)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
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
	p = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = p
g:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[55])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + q
	i = f & 65535
	j = i << 3
	x = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	v = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = v
d:
	A = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	Fn9074(m, b+64, b+32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	Fn8736(m, b+80, b+16, b)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		k = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
		*(*int64)(unsafe.Add(a, uint32(l0))) = k
		m.G0 = b + 2160
		return
	}
a:
	return
e:
	d = base.I32_trunc_sat_f64_u(u)
	goto f
c:
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	Fn9162(m, b+80, b+48, 430656, 3738696)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn6271(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, p, q, d, e, f, r, s, t, u int32
	var v float64
	var g, h, c, i, j, k, l, w, x int64
	n = m.G0
	b = n - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(o-(b+160)) < 131073 {
		goto b
	}
	Fn8678(m, b+160)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	d = Fn10114(m, l1, 1)
	a = m.M
	e = q + d
	v = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = v
	g = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(g)
	f = base.I32_wrap_i64(g)
	if uint32(f) < 3 {
		goto c
	}
	Fn10056(m, d)
	a = m.M
	if f == 6 {
		goto d
	}
c:
	h = 6
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	i = 7
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	j = 4694759550744526848
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	l = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	Fn9118(m, b+144, b+64, b+48, b+32, b+16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	Fn10015(m, b)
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
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = Fn10113(m, t+6402, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(u)
	m.G0 = b + 2208
	return
}
func Fn6629(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, p, q, g, c, d, r, e, f, s, h, i, j, t, u int32
	var v int32
	var w, x float64
	var y, z, A, B, k, l, C, D, E, F, n int64
	o = m.G0
	b = o - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(p-(b+80)) < 131073 {
		goto b
	}
	Fn8678(m, b+80)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	w = *(*float64)(unsafe.Add(a, uint32(l2)))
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
	r = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = r
f:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[56])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + s
	i = f & 65535
	j = i << 3
	z = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	x = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = x
g:
	k = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn9881(m, b+48, b+16, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v == 0 {
		goto h
	}
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
i:
	m.G0 = b + 2128
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(w)
	goto e
c:
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	Fn9162(m, b+48, b+32, 445000, 3973416)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto g
h:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	goto i
}
func Fn6647(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var k, b, l, n, f, d, e, o, g, p, q, r, s int32
	var h, i, t, j, c, u, v, w, x, y, z, A, B, C int64
	var D, E float64
	k = m.G0
	b = k - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(l-(b+144)) < 131073 {
		goto a
	}
	Fn8678(m, b+144)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = h
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	d = Fn10114(m, l1, 1)
	a = m.M
	e = f + d
	D = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = D
	i = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(i)
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto c
	}
	Fn10056(m, d)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	g = f + o
	t = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[57]))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	E = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[58])))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = E
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	q = Fn10113(m, p+6782, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(q)
	j = 6
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	u = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	Fn9870(m, b+96, b+64, b+48, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if s == 0 {
		goto d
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
e:
	m.G0 = b + 2192
	return
b:
	return
d:
	B = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	goto e
}
func Fn6676(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, p, q, d, e, f, r, s, t, u int32
	var v float64
	var g, h, c, i, j, k, l, w, x int64
	n = m.G0
	b = n - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(o-(b+160)) < 131073 {
		goto b
	}
	Fn8678(m, b+160)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	d = Fn10114(m, l1, 1)
	a = m.M
	e = q + d
	v = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = v
	g = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(g)
	f = base.I32_wrap_i64(g)
	if uint32(f) < 3 {
		goto c
	}
	Fn10056(m, d)
	a = m.M
	if f == 6 {
		goto d
	}
c:
	h = 6
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	i = 7
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	j = 4694760169219817472
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	l = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	Fn9118(m, b+144, b+64, b+48, b+32, b+16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	Fn10015(m, b)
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
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = Fn10113(m, t+6404, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(u)
	m.G0 = b + 2208
	return
}
func Fn6767(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var i, a, j, k, e, d, l, n, f, o, p int32
	var q, r float64
	var g, s, c, h, t, u, v, w, x, y, z, A, B, C, D int64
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
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	d = e + l1
	q = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+192)) = q
	g = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	s = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = s
	Fn10157(m, a+176, a+112, 721656, 5823672)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	f = e + n
	r = *(*float64)(unsafe.Add(b, uint32(f)+uint32(_consts[39])))
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = r
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	h = int64(*(*uint8)(unsafe.Add(b, uint32(f)+uint32(_consts[40]))))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	t = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = v
	w = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = x
	Fn9876(m, a+144, a+96, a+80, a+64, a+48)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = D
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	p = m.ExcPending
	if p == 0 {
		m.G0 = a + 2256
		return
	}
a:
	return
}
func Fn6799(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, f, c, p, g, q, r int32
	var s, t, u, v float64
	var h, i, j, d, w, x, y, e, k, z, A, B int64
	l = m.G0
	b = l - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(n-(b+224)) < 131073 {
		goto a
	}
	Fn8678(m, b+224)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	c = f + l1
	s = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = s
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	t = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = t
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	g = f + p
	u = *(*float64)(unsafe.Add(a, uint32(g)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = u
	j = int64(*(*uint8)(unsafe.Add(a, uint32(g)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	w = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	x = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	y = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	Fn9876(m, b+160, b+96, b+80, b+64, b+48)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	v = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = v
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	z = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	B = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		m.G0 = b + 2272
		return
	}
b:
	return
}
func Fn6966(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, n, f, c, o, p, q, g, r, s int32
	var d, h, e, t, i, u, j, v, w, x, y, z int64
	var A, B, C float64
	k = m.G0
	b = k - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(l-(b+160)) < 131073 {
		goto b
	}
	Fn8678(m, b+160)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	c = f + l1
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if o != 6 {
		goto d
	}
	A = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = A
	h = 6
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	t = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	Fn9881(m, l0, b+16, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	m.G0 = b + 2208
	return
a:
	return
d:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	g = f + q
	B = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[29])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = B
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[30]))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	u = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	Fn10157(m, b+128, b+80, 721312, 5494632)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	C = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = C
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	v = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	z = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9870(m, l0, b+64, b+48, b+32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn7185(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, p, g, c, d, q, e, f, r, h, i, j, s, t int32
	var u int32
	var k, v, w, x, y, l, z, A, B, C, D int64
	var E, F float64
	n = m.G0
	b = n - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(o-(b+80)) < 131073 {
		goto b
	}
	Fn8678(m, b+80)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	E = *(*float64)(unsafe.Add(a, uint32(l1)))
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
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[59])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + r
	i = f & 65535
	j = i << 3
	w = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	F = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = F
h:
	l = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	z = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	if base.I32_wrap_i64(l) != 5 {
		goto i
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	Fn9238(m, l0, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	m.G0 = b + 2128
	return
a:
	return
e:
	d = base.I32_trunc_sat_f64_u(E)
	goto f
c:
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	Fn9162(m, b+48, b+32, 149184, 5471808)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto h
i:
	C = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	Fn10157(m, l0, b+16, 592344, 5471880)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn7205(m *base.Module, l0 int32, l1 int32) {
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
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[60])))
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
	o = 4624633867356078080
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
	Fn9162(m, b+80, b+48, 279584, 3383304)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn7240(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, f, g, l, n, c, o, p int32
	var q, r, h, d, s, e, t, u, v, w, x, y, z, A int64
	var B, C, D float64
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
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	g = f + l1
	q = int64(*(*uint8)(unsafe.Add(a, uint32(g)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = q
	B = *(*float64)(unsafe.Add(a, uint32(g)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = B
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	n = *(*int32)(unsafe.Add(a, uint32(f+l)))
	c = f + n
	r = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = r
	C = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[15])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = C
	D = *(*float64)(unsafe.Add(a, uint32(c)+3208))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = D
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3216)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	s = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	Fn9881(m, b+144, b+96, b+80)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	t = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	x = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	z = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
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
func Fn7244(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var i, a, j, k, e, d, l, n, f, o, p int32
	var q, r float64
	var g, s, c, h, t, u, v, w, x, y, z, A, B, C, D int64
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
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	d = e + l1
	q = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+192)) = q
	g = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	s = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = s
	Fn10157(m, a+176, a+112, 721656, 5829216)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	f = e + n
	r = *(*float64)(unsafe.Add(b, uint32(f)+4008))
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = r
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	h = int64(*(*uint8)(unsafe.Add(b, uint32(f)+4016)))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	t = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = v
	w = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = x
	Fn9876(m, a+144, a+96, a+80, a+64, a+48)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = D
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	p = m.ExcPending
	if p == 0 {
		m.G0 = a + 2256
		return
	}
a:
	return
}
func Fn7338(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, j, k, c, l, n, o int32
	var p, q float64
	var d, e, f, r, s, t, u, v, w, x, y, z, A, g int64
	h = m.G0
	b = h - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(i-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	c = k + l1
	p = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = p
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	q = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[61])))
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[62]))))
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	Fn9876(m, b+160, b+96, b+80, b+64, b+48)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	Fn10157(m, b+144, b+32, 593888, 6002448)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	Fn9887(m, b+112, b+16, b)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		g = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
		*(*int64)(unsafe.Add(a, uint32(l0))) = g
		m.G0 = b + 2256
		return
	}
a:
	return
}
func Fn7418(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, c, g, l, n, o, d, p, q int32
	var r, s, h, e, t, f, u, v, w, x, y, z, A, B int64
	var C, D, E float64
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
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	g = c + l1
	r = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = r
	C = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = C
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	n = *(*int32)(unsafe.Add(a, uint32(c+l)))
	o = *(*int32)(unsafe.Add(a, uint32(c+n)))
	d = c + o
	s = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[14]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = s
	D = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[15])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = D
	E = *(*float64)(unsafe.Add(a, uint32(d)+3208))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = E
	h = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3216)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	t = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	Fn9881(m, b+144, b+96, b+80)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	u = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	y = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	A = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		m.G0 = b + 2256
		return
	}
b:
	return
}
func Fn7450(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, n, o, p, q, c, r, s, t, d int32
	var u, v, w, x, e, y, z, A, B, f, g int64
	var h, i, C float64
	j = m.G0
	b = j - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(k-(b+112)) < 131073 {
		goto c
	}
	Fn8678(m, b+112)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	u = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	Fn10157(m, b+96, b+48, 214592, 5397648)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	Fn10157(m, b+80, b+32, 141216, 5397720)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if 1 < uint64(e+-1) {
		goto e
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+80))
	i = float64(0)
	if base.F64_gt(h, i)|base.F64_lt(h, i) != 1 {
		goto b
	}
f:
	A = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	Fn7448(m, b+64, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+64))
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	d = t + l1
	f = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = C
	if uint32(base.I32_wrap_i64(f)) < 3 {
		goto d
	}
	Fn10056(m, l1)
	a = m.M
d:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	m.G0 = b + 2160
	return
a:
	return
b:
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	c = q + l1
	r = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4607182418800017408
	goto d
e:
	if e == 0 {
		goto b
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	p = Fn10003(m, b+16)
	a = m.M
	if p != 0 {
		goto f
	}
	goto b
	goto b
}
func Fn7543(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var h, b, i, j, d, e, c, f, k, l int32
	var n, o, p, q, r, s, t float64
	var u, v, w, x, y, z, g, A, B, C int64
	h = m.G0
	b = h - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(i-(b+64)) < 131073 {
		goto a
	}
	Fn8678(m, b+64)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	n = *(*float64)(unsafe.Add(a, uint32(l6)))
	o = *(*float64)(unsafe.Add(a, uint32(l5)))
	p = *(*float64)(unsafe.Add(a, uint32(l4)))
	q = *(*float64)(unsafe.Add(a, uint32(l3)))
	r = *(*float64)(unsafe.Add(a, uint32(l1)))
	s = *(*float64)(unsafe.Add(a, uint32(l2)))
	u = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	z = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	d = 6
	Fn9120(m, l0, d)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	t = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = e + base.I32_trunc_sat_f64_u(t)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(z)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(c)+21)) = uint8(u)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = s
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = r
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = q
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = p
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = o
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = n
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(d)
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[63])))
	if f != 0 {
		goto c
	}
	k = Fn10115(m, 536640)
	a = m.M
	g = 72
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(k)
	A = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	Fn9394(m, b+32, b+16, 2326704, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
d:
	m.G0 = b + 2112
	return
b:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(f)
	goto d
}
func Fn7595(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var d, a, e, f, g, h, i, j, k int32
	var l, n, c, o, p, q, r, s, t, u, v, w, x, y, z, A int64
	var B int64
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
	l = *(*int64)(unsafe.Add(b, _consts[64]))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = l
	n = *(*int64)(unsafe.Add(b, _consts[65]))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = n
	Fn10157(m, a+192, a+112, 521448, 4448616)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	o = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = p
	q = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = q
	r = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = r
	Fn9870(m, a+176, a+96, a+80, a+64)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = t
	Fn8961(m, a+160, a+48)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = v
	Fn9057(m, a+144, a+32)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if k == 0 {
		goto c
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = x
	y = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = y
	z = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = z
	Fn10004(m, l0, a+16, a)
	b = m.M
d:
	m.G0 = a + 2256
	return
a:
	return
c:
	A = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(l0))) = B
	goto d
}
func Fn7668(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var f, a, g, h, i, j, k, l int32
	var c, n, o, d, p, q, r, s, t, u, v, w, x, y int64
	var e float64
	f = m.G0
	a = f - 2192
	m.G0 = a
	if 33030144 <= uint32(a+144) {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(g-(a+144)) < 131073 {
		goto b
	}
	Fn8678(m, a+144)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	n = *(*int64)(unsafe.Add(b, _consts[64]))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = n
	o = *(*int64)(unsafe.Add(b, _consts[65]))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = o
	Fn10157(m, a+96, a+80, 436496, 3901416)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = int64(*(*uint32)(unsafe.Add(b, uint32(a)+104)))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	if d == 6 {
		goto c
	}
	e = float64(0)
d:
	*(*float64)(unsafe.Add(b, uint32(l0))) = e
	if d != 6 {
		goto e
	}
	p = *(*int64)(unsafe.Add(b, _consts[65]))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = p
	q = *(*int64)(unsafe.Add(b, _consts[64]))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = q
	Fn10157(m, a+128, a+64, 436496, 3901488)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = s
	Fn10157(m, a+112, a+48, 446152, 3901560)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a))) = x
	y = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = y
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
e:
	m.G0 = a + 2192
	return
a:
	return
c:
	e = float64(1)
	goto d
}
func Fn7753(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, c, g, l, n, o, d, p, q int32
	var r, s, h, e, t, f, u, v, w, x, y, z, A, B int64
	var C, D, E float64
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
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	g = c + l1
	r = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = r
	C = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = C
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	n = *(*int32)(unsafe.Add(a, uint32(c+l)))
	o = *(*int32)(unsafe.Add(a, uint32(c+n)))
	d = c + o
	s = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[14]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = s
	D = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[15])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = D
	E = *(*float64)(unsafe.Add(a, uint32(d)+3208))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = E
	h = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3216)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	t = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	Fn9881(m, b+144, b+96, b+80)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	u = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	y = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	A = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		m.G0 = b + 2256
		return
	}
b:
	return
}
func Fn7795(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var h, a, i, j, k, f, l, n, o int32
	var p float64
	var c, g, q, r, s, d, t, u, v, w, e, x, y, z, A int64
	h = m.G0
	a = h - 2288
	m.G0 = a
	if 33030144 <= uint32(a+240) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(i-(a+240)) < 131073 {
		goto b
	}
	Fn8678(m, a+240)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(b, _consts[0]))
	f = k + l1
	p = *(*float64)(unsafe.Add(b, uint32(f)+312))
	*(*float64)(unsafe.Add(b, uint32(a)+224)) = p
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	g = int64(*(*uint8)(unsafe.Add(b, uint32(f)+320)))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	q = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = q
	r = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = r
	s = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = s
	Fn9870(m, a+208, a+128, a+112, a+96)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
	t = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = v
	w = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = w
	Fn9870(m, a+192, a+80, a+64, a+48)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = e
	x = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = y
	z = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a))) = z
	A = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = A
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	o = m.ExcPending
	if o == 0 {
		m.G0 = a + 2288
		return
	}
a:
	return
}
func Fn7944(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var i, a, j, k, e, d, l, n, f, o, p int32
	var q, r float64
	var g, s, c, h, t, u, v, w, x, y, z, A, B, C, D int64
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
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	d = e + l1
	q = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+192)) = q
	g = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	s = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = s
	Fn10157(m, a+176, a+112, 721656, 5829072)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	f = e + n
	r = *(*float64)(unsafe.Add(b, uint32(f)+3592))
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = r
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	h = int64(*(*uint8)(unsafe.Add(b, uint32(f)+3600)))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	t = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = v
	w = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = x
	Fn9876(m, a+144, a+96, a+80, a+64, a+48)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = D
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	p = m.ExcPending
	if p == 0 {
		m.G0 = a + 2256
		return
	}
a:
	return
}
func Fn8007(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var i, a, j, k, e, d, l, n, f, o, p int32
	var q, r float64
	var g, s, c, h, t, u, v, w, x, y, z, A, B, C, D int64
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
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	d = e + l1
	q = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+192)) = q
	g = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	s = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = s
	Fn10157(m, a+176, a+112, 721656, 5826192)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	f = e + n
	r = *(*float64)(unsafe.Add(b, uint32(f)+4008))
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = r
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	h = int64(*(*uint8)(unsafe.Add(b, uint32(f)+4016)))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	t = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = v
	w = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = x
	Fn9876(m, a+144, a+96, a+80, a+64, a+48)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = D
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	p = m.ExcPending
	if p == 0 {
		m.G0 = a + 2256
		return
	}
a:
	return
}
func Fn8027(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, p, g, c, d, q, e, f, r, h, i, j, s, t int32
	var u int32
	var v, w float64
	var x, y, z, A, k, B, C, D, E, F, l int64
	n = m.G0
	b = n - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(o-(b+80)) < 131073 {
		goto b
	}
	Fn8678(m, b+80)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	v = *(*float64)(unsafe.Add(a, uint32(l1)))
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if x == 7 {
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
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[66])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + r
	i = f & 65535
	j = i << 3
	y = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	w = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = w
g:
	k = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	B = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	if base.I32_wrap_i64(k) != 0 {
		goto h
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
	d = base.I32_trunc_sat_f64_u(v)
	goto e
c:
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	Fn9162(m, b+48, b+32, 441472, 4004232)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto g
h:
	C = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	Fn9166(m, b+48, b+16, 441504, b, 4004304, 1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	m.G0 = b + 2128
	return
}
func Fn8066(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var i, a, j, k, e, d, l, n, f, o, p int32
	var q, r float64
	var g, s, c, h, t, u, v, w, x, y, z, A, B, C, D int64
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
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	d = e + l1
	q = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+192)) = q
	g = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	s = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = s
	Fn10157(m, a+176, a+112, 721656, 5826336)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	f = e + n
	r = *(*float64)(unsafe.Add(b, uint32(f)+4008))
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = r
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	h = int64(*(*uint8)(unsafe.Add(b, uint32(f)+4016)))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	t = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = v
	w = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = x
	Fn9876(m, a+144, a+96, a+80, a+64, a+48)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = D
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	p = m.ExcPending
	if p == 0 {
		m.G0 = a + 2256
		return
	}
a:
	return
}
func Fn8105(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var i, a, j, k, e, d, l, n, f, o, p int32
	var q, r float64
	var g, s, c, h, t, u, v, w, x, y, z, A, B, C, D int64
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
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	d = e + l1
	q = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+192)) = q
	g = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	s = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = s
	Fn10157(m, a+176, a+112, 721656, 5827056)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	f = e + n
	r = *(*float64)(unsafe.Add(b, uint32(f)+uint32(_consts[39])))
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = r
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	h = int64(*(*uint8)(unsafe.Add(b, uint32(f)+uint32(_consts[40]))))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	t = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = v
	w = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = x
	Fn9876(m, a+144, a+96, a+80, a+64, a+48)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = D
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	p = m.ExcPending
	if p == 0 {
		m.G0 = a + 2256
		return
	}
a:
	return
}
func Fn8157(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, p, q, g, c, d, r, e, f, s, h, i, j, t, u int32
	var v int32
	var k, w, x, y, z, l, n, A, B, C, D int64
	var E, F float64
	o = m.G0
	b = o - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(p-(b+112)) < 131073 {
		goto b
	}
	Fn8678(m, b+112)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	E = *(*float64)(unsafe.Add(a, uint32(l1)))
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
	r = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = r
g:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[67])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + s
	i = f & 65535
	j = i << 3
	x = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	F = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = F
d:
	l = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	Fn10157(m, b+80, b+32, 622128, 5997768)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn9900(m, l0, b+16, b)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		m.G0 = b + 2160
		return
	}
a:
	return
e:
	d = base.I32_trunc_sat_f64_u(E)
	goto f
c:
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	Fn9162(m, b+64, b+48, 874088, 5997696)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn8291(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var h, b, i, j, k, d, l, n int32
	var o float64
	var c, e, f, g, p, q, r, s, t, u, v, w, x, y, z, A int64
	var B int64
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
	d = k + l1
	o = *(*float64)(unsafe.Add(a, uint32(d)+456))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = o
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	f = 4683493473569996800
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	g = int64(*(*uint8)(unsafe.Add(a, uint32(d)+464)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	p = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	u = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	Fn9924(m, b+160, b+112, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto c
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2240
	return
b:
	return
c:
	A = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	goto d
}
func Fn8306(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var i, a, j, k, e, d, l, n, f, o, p int32
	var q, r float64
	var g, s, c, h, t, u, v, w, x, y, z, A, B, C, D int64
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
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	d = e + l1
	q = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+192)) = q
	g = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	s = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = s
	Fn10157(m, a+176, a+112, 721656, 5825904)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	f = e + n
	r = *(*float64)(unsafe.Add(b, uint32(f)+3592))
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = r
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	h = int64(*(*uint8)(unsafe.Add(b, uint32(f)+3600)))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	t = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = v
	w = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = x
	Fn9876(m, a+144, a+96, a+80, a+64, a+48)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = D
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	p = m.ExcPending
	if p == 0 {
		m.G0 = a + 2256
		return
	}
a:
	return
}
func Fn8349(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, f, g, l, n, c, o, p int32
	var q, r, h, d, s, e, t, u, v, w, x, y, z, A int64
	var B, C, D float64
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
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	g = f + l1
	q = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = q
	B = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = B
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	n = *(*int32)(unsafe.Add(a, uint32(f+l)))
	c = f + n
	r = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = r
	C = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[15])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = C
	D = *(*float64)(unsafe.Add(a, uint32(c)+3208))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = D
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3216)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	s = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	Fn9881(m, b+144, b+96, b+80)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	t = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	x = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	z = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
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
func Fn8352(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var i, a, j, k, e, d, l, n, f, o, p int32
	var q, r float64
	var g, s, c, h, t, u, v, w, x, y, z, A, B, C, D int64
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
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	d = e + l1
	q = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+192)) = q
	g = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	s = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = s
	Fn10157(m, a+176, a+112, 721656, 5822232)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	f = e + n
	r = *(*float64)(unsafe.Add(b, uint32(f)+3992))
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = r
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	h = int64(*(*uint8)(unsafe.Add(b, uint32(f)+4000)))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	t = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = v
	w = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = x
	Fn9876(m, a+144, a+96, a+80, a+64, a+48)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = D
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	p = m.ExcPending
	if p == 0 {
		m.G0 = a + 2256
		return
	}
a:
	return
}
func Fn8518(m *base.Module, l0 int32, l1 int32) {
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
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[68])))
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
	o = 4624070917402656768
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
	Fn9162(m, b+80, b+48, 305880, 3527592)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn8722(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, p, q, r, s int32
	var t, u, v, w, x, y, g, h, z, A, B int64
	var i, C, D, c, e, j, k, d, l, f float64
	n = m.G0
	b = n - 112
	m.G0 = b
	t = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	Fn8723(m, b+80, b+64)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	Fn9188(m, b+96, b+48)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+96))
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q != 1 {
		goto c
	}
	C = *(*float64)(unsafe.Add(a, uint32(l2)))
	c = C
d:
	e = float64(0)
	if base.F64_gt(c, e)|base.F64_lt(c, e) != 1 {
		d = e
		goto b
	}
	if base.F64_ne(base.F64_abs(c), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto e
	}
	d = c
b:
	if base.F64_lt(d, float64(0)) != 0 {
		goto f
	}
	l = math.Float64frombits(uint64(0x8000000000000000))
g:
	f = base.F64_add(d, l)
	if base.F64_lt(f, float64(0)) != 0 {
		goto h
	}
	if base.F64_ge(f, i) == 0 {
		goto i
	}
h:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
j:
	m.G0 = b + 112
	return
a:
	return
c:
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	Fn9062(m, b+96, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+96))
	c = D
	goto d
e:
	j = float64(0)
	k = base.F64_trunc(c)
	if base.F64_eq(k, j) != 0 {
		d = j
		goto b
	}
	d = k
	goto b
i:
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = f
	h = 1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	z = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	B = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	Fn9193(m, l0, b+16, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto j
f:
	l = i
	goto g
}
func Fn8920(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, b, l, n, o, p, d, e, f, q int32
	var g, h, r, s, t, u, v, w, c, i, j, x, y, z, A int64
	k = m.G0
	b = k - 192
	m.G0 = b
	g = 4677731482884636672
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	Fn9290(m, b+176, b+112, b+96)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if n == 6 {
		goto b
	}
	Fn10017(m, 42, 57312)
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
b:
	p = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = 2
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[69]))) = e
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[70]))) = 9010257271455744
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	f = 2097848
	Fn10109(m, f, p, b+80)
	a = m.M
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	Fn10109(m, f, 1, b+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[70]))) = e
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	i = 4701759505623416832
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i
	j = 72
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	x = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	Fn9894(m, l0, b+48, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.G0 = b + 192
	return
}
func Fn8978(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, B, b, e, i, C, j, d, D, E, F, k, l, n int32
	var f, G, H, I, J, o, K, L, p, N int64
	var O, q, r, P, s, t, Q, u, v, R, w, x, g, S, c, y float64
	var z, A float64
	h = 0
	B = m.G0
	b = B - 128
	m.G0 = b
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	e = Fn10106(m, h, 6)
	a = m.M
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	Fn10112(m, e, h, b+64)
	a = m.M
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
	Fn10112(m, e, 1, b+48)
	a = m.M
	o = 2
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	Fn10112(m, e, 2, b+32)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i != 54 {
		goto c
	}
	O = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(O) == 89768 {
		goto d
	}
	q = float64(0)
e:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 6 {
		goto f
	}
	r = float64(0)
g:
	c = r
h:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto b
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto b
	}
	n = base.I32_trunc_sat_f64_s(c)
i:
	y = base.F64_convert_i32_s(l3)
	if n&1 != 0 {
		goto j
	}
	z = y
k:
	if l3 != 1 {
		goto l
	}
	A = z
m:
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = A
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	N = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	Fn10112(m, e, 3, b)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(e)
	m.G0 = b + 128
	return
c:
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	j = b + 80
	d = b + 16
	switch i + -53 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	default:
		g = float64(0)
	}
a:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(j))) = g
	S = *(*float64)(unsafe.Add(a, uint32(b)+80))
	c = S
	goto h
d:
	q = float64(1)
	goto e
f:
	r = q
	goto g
n:
	R = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.I32_trunc_sat_f64_u(R) == 89608 {
		goto q
	}
	w = float64(0)
r:
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if F == 6 {
		goto s
	}
	x = float64(0)
t:
	g = x
	goto a
p:
	Q = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.I32_trunc_sat_f64_u(Q) == 89784 {
		goto u
	}
	u = float64(0)
v:
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if E == 6 {
		goto w
	}
	v = float64(0)
x:
	g = v
	goto a
o:
	P = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.I32_trunc_sat_f64_u(P) == 89768 {
		goto y
	}
	s = float64(0)
z:
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if D == 6 {
		goto A
	}
	t = float64(0)
B:
	g = t
	goto a
y:
	s = float64(1)
	goto z
A:
	t = s
	goto B
u:
	u = float64(1)
	goto v
w:
	v = u
	goto x
q:
	w = float64(1)
	goto r
s:
	x = w
	goto t
b:
	if base.F64_lt(c, float64(0)) != 0 {
		goto C
	}
	k = 2147483647
D:
	if base.F64_ne(c, c) != 0 {
		goto E
	}
	l = k
F:
	n = l
	goto i
C:
	k = -2147483648
	goto D
E:
	l = 0
	goto F
j:
	z = float64(4)
	goto k
l:
	A = y
	goto m
}
func Fn8992(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, f, o, g, c, h, i, j, p, q int64
	var r, b, s, k, t, l, d, u, v, w, n, x, y int32
	var z, A float64
	e = 0
	r = m.G0
	b = r - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 != s {
		goto c
	}
	z = *(*float64)(unsafe.Add(a, uint32(l1)))
	k = base.I32_trunc_sat_f64_u(z)
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(k)
	f = 72
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	o = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	Fn9148(m, b+80, b+32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	d = l + k
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(u) < 3 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 2 < uint32(v) {
		goto e
	}
d:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
a:
	i = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	j = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	p = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	Fn8993(m, b+48, b+16, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	A = *(*float64)(unsafe.Add(a, uint32(b)+48))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(A))
	m.G0 = b + 112
	return
c:
	Fn10017(m, 42, 55920)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
e:
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = *(*int64)(unsafe.Add(a, uint32(l+w)+16))
	if c == 0 {
		h = 0
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
		goto a
	}
	if !(18444492273895866367 < uint64(c)) {
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
		goto a
	}
	if c&4398046511104 != 0 {
		n = b + 48
		*(*int64)(unsafe.Add(a, uint32(n)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(n))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto a
}
func Fn9020(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var n, b, c, d, N, O, o, P, Q, p, e, q, f, r, s, t int32
	var g, h, i, R, S, u, T, U, v, z, A, j, B, C, D, k int32
	var E, l, F, G, H, I, w, J, x, y, V, K, L int32
	n = 0
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	c = b + l2
	d = b + l1
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if N == n {
		o = n
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = base.B2i32(O != 0)
b:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if P == 0 {
		p = n
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = base.B2i32(Q != 0)
c:
	e = b + l0
	if l4 == 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = l4
		return
	}
	q = 8
	f = 0
	r = e + q
	s = d + q
	t = c + q
	g = l5
	h = p
	i = o
d:
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(R) <= uint32(f) {
		u = 0
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(s)))
	u = S
e:
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(T) <= uint32(f) {
		v = 0
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	v = U
f:
	if o == 0 {
		j = u
		B = i
		goto g
	}
	z = 0
	A = i + (u ^ -1)
	j = A
	B = base.B2i32(i != z) & base.B2i32(A == z)
g:
	if p == 0 {
		k = v
		E = h
		goto h
	}
	C = 0
	D = h + (v ^ -1)
	k = D
	E = base.B2i32(h != C) & base.B2i32(D == C)
h:
	switch l3 + -6 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	l = k ^ j
a:
	if l5 == 0 {
		H = l
		I = g
		goto k
	}
	F = 0
	G = g + (l ^ -1)
	H = G
	I = base.B2i32(g != F) & base.B2i32(G == F)
k:
	*(*int32)(unsafe.Add(a, uint32(r))) = H
	w = 4
	J = f + 1
	if l4 != J {
		f = J
		r = r + w
		s = s + w
		t = t + w
		g = I
		h = E
		i = B
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l4
	x = l4 + -1
	y = l0 + l4<<2 + b + 4
l:
	V = *(*int32)(unsafe.Add(a, uint32(y)))
	if V != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = x
	K = -1
	L = x + K
	if L != K {
		x = L
		y = y + -4
		goto l
	}
m:
	return
j:
	l = k | j
	goto a
i:
	l = k & j
	goto a
}
func Fn9032(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, aD, aE, b, Z, aF, h, j, E, aG, aH, aI, aa, k, F, aJ int32
	var ab, aK, aL, ac, l, G, aM, ad, aN, aO, ae, n, H, aP, af, aQ int32
	var aR, ag, o, I, aS, ah, aT, aU, ai, p, J, aV, aj, aW, aX, ak int32
	var q, K, aY, al, aZ, a0, am, r, L, a1, N, a2, c, a3, O, a4 int32
	var a5, an, s, P, a6, Q, a7, d, a8, R, a9, ba, ao, t, S, bb int32
	var T, bc, e, bd, U, be, bf, ap, u, V, bg, W, bh, f, bi, X int32
	var bj, bk, aq, v, Y, bl, i int32
	var ar, as, A, bm, bn, at, au, B, bo, bp, av, aw, C, bq, br, ax int64
	var ay, D, bs, bt int64
	var bu, az, bv, w, bw, aA, bx, x, by, aB, bz, y, bA, aC, bB, z float64
	g = l1
	aD = 0
	aE = m.G0
	b = aE - 128
	m.G0 = b
	Z = 92
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	h = Fn9027(m, l0, 1)
	a = m.M
	j = aF + h
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	aG = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aG == aD {
		goto g
	}
	*(*uint16)(unsafe.Add(a, uint32(j+E<<1)+12)) = uint16(Z)
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = E + 1
	switch g + -8 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto b
	case 4:
		goto l
	case 5:
		goto m
	default:
	}
	if g == 92 {
		goto n
	}
	if g != 34 {
		goto b
	}
n:
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = Fn9027(m, h, 1)
	a = m.M
	k = aI + aa
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if aJ == aH {
		goto o
	}
	*(*uint16)(unsafe.Add(a, uint32(k+F<<1)+12)) = uint16(g)
p:
	*(*int32)(unsafe.Add(a, uint32(k))) = F + 1
	i = aa
a:
	m.G0 = b + 128
	return i
g:
	*(*uint8)(unsafe.Add(a, uint32(j+E)+12)) = uint8(Z)
	goto h
b:
	al = 117
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[0]))
	am = Fn9027(m, h, 1)
	a = m.M
	r = a0 + am
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	a1 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if a1 == aZ {
		goto q
	}
	*(*uint16)(unsafe.Add(a, uint32(r+L<<1)+12)) = uint16(al)
r:
	*(*int32)(unsafe.Add(a, uint32(r))) = L + 1
	ar = 2
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ar
	as = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ar
	N = g >> 12
	a2 = m.G0
	c = a2 - 80
	m.G0 = c
	if 9 < N {
		goto s
	}
	w = base.F64_convert_i32_s(N + 48)
t:
	if base.F64_gt(w, float64(-2.147483649e+09)) == 0 {
		goto c
	}
	if base.F64_lt(w, float64(2.147483648e+09)) == 0 {
		goto c
	}
	O = base.I32_trunc_sat_f64_s(w)
u:
	m.G0 = c + 80
	a4 = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
	an = Fn9027(m, am, 1)
	a = m.M
	s = a5 + an
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	a6 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if a6 == a4 {
		goto v
	}
	*(*uint16)(unsafe.Add(a, uint32(s+P<<1)+12)) = uint16(O)
w:
	*(*int32)(unsafe.Add(a, uint32(s))) = P + 1
	at = 2
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = at
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = at
	Q = int32(uint32(g)>>8) & 15
	a7 = m.G0
	d = a7 - 80
	m.G0 = d
	if 9 < Q {
		goto x
	}
	x = base.F64_convert_i32_s(Q + 48)
y:
	if base.F64_gt(x, float64(-2.147483649e+09)) == 0 {
		goto d
	}
	if base.F64_lt(x, float64(2.147483648e+09)) == 0 {
		goto d
	}
	R = base.I32_trunc_sat_f64_s(x)
z:
	m.G0 = d + 80
	a9 = 0
	ba = *(*int32)(unsafe.Add(a, _consts[0]))
	ao = Fn9027(m, an, 1)
	a = m.M
	t = ba + ao
	S = *(*int32)(unsafe.Add(a, uint32(t)))
	bb = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if bb == a9 {
		goto A
	}
	*(*uint16)(unsafe.Add(a, uint32(t+S<<1)+12)) = uint16(R)
B:
	*(*int32)(unsafe.Add(a, uint32(t))) = S + 1
	av = 2
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = av
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = av
	T = int32(uint32(g)>>4) & 15
	bc = m.G0
	e = bc - 80
	m.G0 = e
	if 9 < T {
		goto C
	}
	y = base.F64_convert_i32_s(T + 48)
D:
	if base.F64_gt(y, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(y, float64(2.147483648e+09)) == 0 {
		goto e
	}
	U = base.I32_trunc_sat_f64_s(y)
E:
	m.G0 = e + 80
	be = 0
	bf = *(*int32)(unsafe.Add(a, _consts[0]))
	ap = Fn9027(m, ao, 1)
	a = m.M
	u = bf + ap
	V = *(*int32)(unsafe.Add(a, uint32(u)))
	bg = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if bg == be {
		goto F
	}
	*(*uint16)(unsafe.Add(a, uint32(u+V<<1)+12)) = uint16(U)
G:
	*(*int32)(unsafe.Add(a, uint32(u))) = V + 1
	ax = 2
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	*(*int64)(unsafe.Add(a, uint32(b))) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ax
	W = g & 15
	bh = m.G0
	f = bh - 80
	m.G0 = f
	if 9 < W {
		goto H
	}
	z = base.F64_convert_i32_s(W + 48)
I:
	if base.F64_gt(z, float64(-2.147483649e+09)) == 0 {
		goto f
	}
	if base.F64_lt(z, float64(2.147483648e+09)) == 0 {
		goto f
	}
	X = base.I32_trunc_sat_f64_s(z)
J:
	m.G0 = f + 80
	bj = 0
	bk = *(*int32)(unsafe.Add(a, _consts[0]))
	aq = Fn9027(m, ap, 1)
	a = m.M
	v = bk + aq
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	bl = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if bl == bj {
		goto K
	}
	*(*uint16)(unsafe.Add(a, uint32(v+Y<<1)+12)) = uint16(X)
L:
	*(*int32)(unsafe.Add(a, uint32(v))) = Y + 1
	i = aq
	goto a
m:
	aj = 114
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
	ak = Fn9027(m, h, 1)
	a = m.M
	q = aX + ak
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	aY = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if aY == aW {
		goto M
	}
	*(*uint16)(unsafe.Add(a, uint32(q+K<<1)+12)) = uint16(aj)
N:
	*(*int32)(unsafe.Add(a, uint32(q))) = K + 1
	i = ak
	goto a
l:
	ah = 102
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = Fn9027(m, h, 1)
	a = m.M
	p = aU + ai
	J = *(*int32)(unsafe.Add(a, uint32(p)))
	aV = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if aV == aT {
		goto O
	}
	*(*uint16)(unsafe.Add(a, uint32(p+J<<1)+12)) = uint16(ah)
P:
	*(*int32)(unsafe.Add(a, uint32(p))) = J + 1
	i = ai
	goto a
k:
	af = 110
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	ag = Fn9027(m, h, 1)
	a = m.M
	o = aR + ag
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	aS = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if aS == aQ {
		goto Q
	}
	*(*uint16)(unsafe.Add(a, uint32(o+I<<1)+12)) = uint16(af)
R:
	*(*int32)(unsafe.Add(a, uint32(o))) = I + 1
	i = ag
	goto a
j:
	ad = 116
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = Fn9027(m, h, 1)
	a = m.M
	n = aO + ae
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	aP = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if aP == aN {
		goto S
	}
	*(*uint16)(unsafe.Add(a, uint32(n+H<<1)+12)) = uint16(ad)
T:
	*(*int32)(unsafe.Add(a, uint32(n))) = H + 1
	i = ae
	goto a
i:
	ab = 98
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = Fn9027(m, h, 1)
	a = m.M
	l = aL + ac
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	aM = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if aM == aK {
		goto U
	}
	*(*uint16)(unsafe.Add(a, uint32(l+G<<1)+12)) = uint16(ab)
V:
	*(*int32)(unsafe.Add(a, uint32(l))) = G + 1
	i = ac
	goto a
o:
	*(*uint8)(unsafe.Add(a, uint32(k+F)+12)) = uint8(g)
	goto p
U:
	*(*uint8)(unsafe.Add(a, uint32(l+G)+12)) = uint8(ab)
	goto V
S:
	*(*uint8)(unsafe.Add(a, uint32(n+H)+12)) = uint8(ad)
	goto T
Q:
	*(*uint8)(unsafe.Add(a, uint32(o+I)+12)) = uint8(af)
	goto R
O:
	*(*uint8)(unsafe.Add(a, uint32(p+J)+12)) = uint8(ah)
	goto P
M:
	*(*uint8)(unsafe.Add(a, uint32(q+K)+12)) = uint8(aj)
	goto N
q:
	*(*uint8)(unsafe.Add(a, uint32(r+L)+12)) = uint8(al)
	goto r
s:
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = base.F64_convert_i32_u(N)
	bu = *(*float64)(unsafe.Add(a, uint32(b+48)))
	if base.F64_ne(bu, float64(0)) != 0 {
		goto W
	}
	az = float64(87)
X:
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = az
	A = 1
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = A
	bm = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c))) = bn
	Fn10147(m, c+32, c+16, c)
	a = m.M
	bv = *(*float64)(unsafe.Add(a, uint32(c)+32))
	w = bv
	goto t
W:
	az = float64(55)
	goto X
c:
	a3 = Fn10005(m, w)
	a = m.M
	O = a3
	goto u
v:
	*(*uint8)(unsafe.Add(a, uint32(s+P)+12)) = uint8(O)
	goto w
x:
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = base.F64_convert_i32_u(Q)
	bw = *(*float64)(unsafe.Add(a, uint32(b+32)))
	if base.F64_ne(bw, float64(0)) != 0 {
		goto Y
	}
	aA = float64(87)
Z:
	*(*float64)(unsafe.Add(a, uint32(d)+64)) = aA
	B = 1
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = B
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = B
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = B
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = B
	bo = *(*int64)(unsafe.Add(a, uint32(d)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(d))) = bp
	Fn10147(m, d+32, d+16, d)
	a = m.M
	bx = *(*float64)(unsafe.Add(a, uint32(d)+32))
	x = bx
	goto y
Y:
	aA = float64(55)
	goto Z
d:
	a8 = Fn10005(m, x)
	a = m.M
	R = a8
	goto z
A:
	*(*uint8)(unsafe.Add(a, uint32(t+S)+12)) = uint8(R)
	goto B
C:
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = base.F64_convert_i32_u(T)
	by = *(*float64)(unsafe.Add(a, uint32(b+16)))
	if base.F64_ne(by, float64(0)) != 0 {
		goto aa
	}
	aB = float64(87)
ab:
	*(*float64)(unsafe.Add(a, uint32(e)+64)) = aB
	C = 1
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = C
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = C
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = C
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = C
	bq = *(*int64)(unsafe.Add(a, uint32(e)+48))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(e)+64))
	*(*int64)(unsafe.Add(a, uint32(e))) = br
	Fn10147(m, e+32, e+16, e)
	a = m.M
	bz = *(*float64)(unsafe.Add(a, uint32(e)+32))
	y = bz
	goto D
aa:
	aB = float64(55)
	goto ab
e:
	bd = Fn10005(m, y)
	a = m.M
	U = bd
	goto E
F:
	*(*uint8)(unsafe.Add(a, uint32(u+V)+12)) = uint8(U)
	goto G
H:
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = base.F64_convert_i32_u(W)
	bA = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(bA, float64(0)) != 0 {
		goto ac
	}
	aC = float64(87)
ad:
	*(*float64)(unsafe.Add(a, uint32(f)+64)) = aC
	D = 1
	*(*int64)(unsafe.Add(a, uint32(f)+72)) = D
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = D
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = D
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = D
	bs = *(*int64)(unsafe.Add(a, uint32(f)+48))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(f)+64))
	*(*int64)(unsafe.Add(a, uint32(f))) = bt
	Fn10147(m, f+32, f+16, f)
	a = m.M
	bB = *(*float64)(unsafe.Add(a, uint32(f)+32))
	z = bB
	goto I
ac:
	aC = float64(55)
	goto ad
f:
	bi = Fn10005(m, z)
	a = m.M
	X = bi
	goto J
K:
	*(*uint8)(unsafe.Add(a, uint32(v+Y)+12)) = uint8(X)
	goto L
}
func Fn9337(m *base.Module) int32 {
	b := m.M
	var k, a, l, n, o, p, q, r int32
	var c, d, e, f, g, h, i, s, t, j, u, v, w, x, y int64
	k = m.G0
	a = k - 224
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	l = *(*int32)(unsafe.Add(b, _consts[71]))
	if l != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[71])) = 1
	d = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = d
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e
	Fn9295(m, a+208, a+96)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = f
	g = 4679165246047256576
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = g
	h = 4680827707628453888
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = h
	i = 6
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = i
	s = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = t
	Fn9136(m, a+144, a+80, a+64, a+48, 10)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = 4645322278144311296
	p = Fn9339(m)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+112)) = base.F64_convert_i32_u(p)
	j = 7
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = j
	u = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a))) = y
	Fn9136(m, a+144, a+32, a+16, a, 0)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	m.G0 = a + 224
	return 87784
a:
	return 0
}
func Fn9580(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, c, l, n, o, p int32
	var e, f, q, r, d, s, t, u, v, w, g, x, y, z, A int64
	var B, h float64
	i = m.G0
	b = i - 160
	m.G0 = b
	e = 4676441755745255424
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	Fn8791(m, b+144, b+96, b+80)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if base.I32_wrap_i64(d) != 6 {
		goto d
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+144))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	s = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn9870(m, b+112, b+32, b+16, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+112))
	g = *(*int64)(unsafe.Add(a, uint32(b)+120))
	c = base.I32_wrap_i64(g)
	if c != 7 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(h) == 0 {
		goto f
	}
e:
	if c&-129 == 67 {
		goto b
	}
	if c <= 5 {
		goto b
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*float64)(unsafe.Add(a, uint32(l0))) = h
c:
	m.G0 = b + 160
	return
a:
	return
g:
	Fn10017(m, 42, 45424)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn10017(m, 42, 45352)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l != 9 {
		goto g
	}
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	Fn9568(m, l0, b+64, b+48, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn9843(m *base.Module) {
	a := m.M
	var f, b, u, v, g, w, x, h, i, y, j, z, c, A, B, k int32
	var C, D, l, n, E, F, d, G, H, o, I, J, p, q, K, L int32
	var e, N, O, r, P, Q, s, t, R int32
	var S, T, U, V int64
	_, _, _, _, _, _, _, _ = x, D, J, Q, S, T, U, V
	f = *(*int32)(unsafe.Add(a, _consts[72]))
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
	c = *(*int32)(unsafe.Add(a, _consts[73]))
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
	d = *(*int32)(unsafe.Add(a, _consts[73]))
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
	e = *(*int32)(unsafe.Add(a, _consts[74]))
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
func Fn9924(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, g, h, i, d, e, j, k, l, c, n, o int32
	var p, q, r, s, t, u, v, w, x, y, z, A, B, C, D, E int64
	var F, G, H, I, J, K int64
	var L float64
	_ = o
	f = m.G0
	b = f - 176
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g == 6 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	Fn9923(m, l0, b+160, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
c:
	m.G0 = b + 176
	return
d:
	l = m.G0
	c = l - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 33554442
	*(*int32)(unsafe.Add(a, uint32(c))) = 33554836
	n = *(*int32)(unsafe.Add(a, _consts[75]))
	o = Fn9991(m, n, 33554854, c)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	L = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = base.I32_trunc_sat_f64_u(L)
	e = *(*int32)(unsafe.Add(a, uint32(i+d)))
	if 10033 <= uint32(e) {
		goto d
	}
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	j = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[76])))
	m.T0[j].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, l0, base.I64_extend_i32_u(d)|17179869184, b+64, b+48, b+32, b+16, b)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto c
	}
b:
	return
}
func Fn9933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn9932(m, l0, b+144, b+128, b+112, b+96, b+80)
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
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 33554442
	*(*int32)(unsafe.Add(a, uint32(c))) = 33554836
	o = *(*int32)(unsafe.Add(a, _consts[75]))
	p = Fn9991(m, o, 33554854, c)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	I = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = base.I32_trunc_sat_f64_u(I)
	f = *(*int32)(unsafe.Add(a, uint32(j+e)))
	if 10033 <= uint32(f) {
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
	k = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[76])))
	m.T0[k].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, l0, base.I64_extend_i32_u(e)|12884901888, b+64, b+48, b+32, b+16, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto c
	}
b:
	return
}
func Fn10162(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var a0, f, a1, a2, c, a3, a4, J, K, L, a5, b, t, a6, u, j int32
	var a7, v, a8, a9, ba, N, O, bb, P, Q, bc, bd, be, bf, bg, R int32
	var bh, S, T, bi, U, V, bj, bk, bl, bm, bn, bo, w, bp, bq, br int32
	var x, bs, bt, W, bu, bv, bw, bx, g, X, by, bz, bA, q, r, Y int32
	var Z, bB, aa, y, z, bC, ab, bD, bE, ac, ad, ae, af, bF, bG, ag int32
	var ah, d, A, bH, B, k, bI, C, bJ, bK, bL, ai, aj, bM, ak, al int32
	var bN, bO, bP, bQ, am, an, ao, h, bR, ap, aq, bS, ar, as, bT, bU int32
	var bV, bW, bX, bY, bZ, at, au, b0, av, aw, b1, b2, b3, ax, b4, e int32
	var D, b5, E, l, b6, F, b7, b8, b9, ay, az, ca, aA, aB, cb, cc int32
	var cd, ce, aC, aD, aE, i, cf, aF, aG, cg, aH, aI, ch, ci, cj, ck int32
	var cl, cm, cn, aJ, aK, co, aL, aM, cp, cq, cr, aN, cs, s, ct, cu int32
	var cv, cw, cx, cy, aO, aP, aQ, aR, cz, G, cA, cB, cC, cD, cE, cF int64
	var cG, cH, cI, aS, aT, aU, aV, cJ, H, cK, cL, cM, cN, cO, cP, cQ int64
	var cR, cS, cT, aW, aX, aY, aZ, cU, I, cV, cW, cX, cY, cZ, c0, c1 int64
	var c2, n, o, p float64
	_, _, _, _ = bx, by, bF, cu
	a0 = m.G0
	f = a0 - 48
	m.G0 = f
	cv = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if cv != 32 {
		goto q
	}
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[0]))
	c2 = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = base.I32_trunc_sat_f64_u(c2)
	a3 = 1
	*(*uint8)(unsafe.Add(a, uint32(a2+c)+34)) = uint8(a3)
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(a4+c)+32)))
	if J == a1 {
		goto r
	}
	cw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = cx
	K = f + 32
	L = 2
	a5 = 0
	b = Fn10049(m, L, a5)
	a = m.M
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	cy = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+116)))
	*(*int64)(unsafe.Add(a, uint32(b+t))) = cy
	n = *(*float64)(unsafe.Add(a, uint32(K)))
	aO = *(*int64)(unsafe.Add(a, uint32(K)+8))
	aP = aO + -1
	if 3 < uint64(aP) {
		goto d
	}
	switch base.I32_wrap_i64(aP) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto s
	}
	aQ = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(aQ) {
		goto t
	}
	aR = aQ
u:
	u = t
	G = aR
l:
	j = u + b
	a7 = 11
	*(*uint8)(unsafe.Add(a, uint32(j)+32)) = uint8(a7)
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = base.B2i32(J == L)
	v = 0
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = -2251799813685248
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = G
	a8 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*uint8)(unsafe.Add(a, uint32(a8+b)+33)) = uint8(v)
	a9 = *(*int32)(unsafe.Add(a, _consts[0]))
	cA = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(a9+b)+40)) = cA
	if b == v {
		goto e
	}
	ba = 0
	N = *(*int32)(unsafe.Add(a, _consts[78]))
	if N == ba {
		goto e
	}
	O = int32(uint32(b) >> 4)
	if uint32(b) < uint32(N) {
		goto v
	}
	bb = *(*int32)(unsafe.Add(a, _consts[79]))
	P = int32(uint32(b) >> 5)
	Q = bb + P&134217472 + P&224
	cB = *(*int64)(unsafe.Add(a, uint32(Q)))
	cC = *(*int64)(unsafe.Add(a, uint32(Q)+16))
	if cB&(int64(1)<<(uint(base.I64_extend_i32_u(O))%64))&(cC^-1) == 0 {
		goto w
	}
v:
	bc = *(*int32)(unsafe.Add(a, _consts[80]))
	bd = 1
	*(*uint8)(unsafe.Add(a, uint32(bc+int32(uint32(b)>>9)))) = uint8(bd)
w:
	be = *(*int32)(unsafe.Add(a, _consts[20]))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(be+O))))
	switch bf + -246 {
	case 0, 2:
		goto e
	default:
	}
	Fn10053(m, b, 248)
	a = m.M
e:
	bg = 0
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	cD = *(*int64)(unsafe.Add(a, uint32(R+c)))
	*(*int64)(unsafe.Add(a, uint32(b+R)+16)) = cD
	if b == bg {
		goto a
	}
	bh = 0
	S = *(*int32)(unsafe.Add(a, _consts[78]))
	if S == bh {
		goto a
	}
	T = int32(uint32(b) >> 4)
	if uint32(b) < uint32(S) {
		goto x
	}
	bi = *(*int32)(unsafe.Add(a, _consts[79]))
	U = int32(uint32(b) >> 5)
	V = bi + U&134217472 + U&224
	cE = *(*int64)(unsafe.Add(a, uint32(V)))
	cF = *(*int64)(unsafe.Add(a, uint32(V)+16))
	if cE&(int64(1)<<(uint(base.I64_extend_i32_u(T))%64))&(cF^-1) == 0 {
		goto y
	}
x:
	bj = *(*int32)(unsafe.Add(a, _consts[80]))
	bk = 1
	*(*uint8)(unsafe.Add(a, uint32(bj+int32(uint32(b)>>9)))) = uint8(bk)
y:
	bl = *(*int32)(unsafe.Add(a, _consts[20]))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(bl+T))))
	switch bm + -246 {
	case 0, 2:
		goto a
	default:
	}
	bn = 248
	bo = *(*int32)(unsafe.Add(a, _consts[81]))
	w = int32(uint32(b) >> 13)
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(bo+w))))
	switch bp + -1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
a:
	if b == 0 {
		goto m
	}
	bx = 0
	g = *(*int32)(unsafe.Add(a, _consts[82]))
	X = *(*int32)(unsafe.Add(a, _consts[83]))
	if g == X {
		goto B
	}
	by = 0
	bz = *(*int32)(unsafe.Add(a, _consts[84]))
	bA = *(*int32)(unsafe.Add(a, _consts[85]))
	ac = g
	ad = X
	ae = bz
	af = bA
C:
	*(*int32)(unsafe.Add(a, uint32(af+(ad+-1)&(ac+ae)<<2))) = b
	bF = 0
	bG = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, _consts[82])) = bG + 1
m:
	m.G0 = f + 48
	return
q:
	cs = m.G0
	s = cs - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 33554658
	*(*int32)(unsafe.Add(a, uint32(s))) = 33554836
	ct = *(*int32)(unsafe.Add(a, _consts[75]))
	cu = Fn9991(m, ct, 33554854, s)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	cG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cH
	ag = f + 16
	ah = 0
	d = Fn10049(m, 2, ah)
	a = m.M
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	cI = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+116)))
	*(*int64)(unsafe.Add(a, uint32(d+A))) = cI
	o = *(*float64)(unsafe.Add(a, uint32(ag)))
	aS = *(*int64)(unsafe.Add(a, uint32(ag)+8))
	aT = aS + -1
	if 3 < uint64(aT) {
		goto f
	}
	switch base.I32_wrap_i64(aT) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto D
	}
	aU = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(aU) {
		goto E
	}
	aV = aU
F:
	B = A
	H = aV
n:
	k = B + d
	bI = 11
	*(*uint8)(unsafe.Add(a, uint32(k)+32)) = uint8(bI)
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = ah
	C = 0
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = C
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = -2251799813685248
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = H
	bJ = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*uint8)(unsafe.Add(a, uint32(bJ+d)+33)) = uint8(C)
	bK = *(*int32)(unsafe.Add(a, _consts[0]))
	cK = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(bK+d)+40)) = cK
	if d == C {
		goto g
	}
	bL = 0
	ai = *(*int32)(unsafe.Add(a, _consts[78]))
	if ai == bL {
		goto g
	}
	aj = int32(uint32(d) >> 4)
	if uint32(d) < uint32(ai) {
		goto G
	}
	bM = *(*int32)(unsafe.Add(a, _consts[79]))
	ak = int32(uint32(d) >> 5)
	al = bM + ak&134217472 + ak&224
	cL = *(*int64)(unsafe.Add(a, uint32(al)))
	cM = *(*int64)(unsafe.Add(a, uint32(al)+16))
	if cL&(int64(1)<<(uint(base.I64_extend_i32_u(aj))%64))&(cM^-1) == 0 {
		goto H
	}
G:
	bN = *(*int32)(unsafe.Add(a, _consts[80]))
	bO = 1
	*(*uint8)(unsafe.Add(a, uint32(bN+int32(uint32(d)>>9)))) = uint8(bO)
H:
	bP = *(*int32)(unsafe.Add(a, _consts[20]))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(bP+aj))))
	switch bQ + -246 {
	case 0, 2:
		goto g
	default:
	}
	Fn10053(m, d, 248)
	a = m.M
g:
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	an = am + c
	ao = 12
	h = *(*int32)(unsafe.Add(a, uint32(an+ao)))
	if h != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(an+8))) = d
h:
	bX = 0
	bY = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bY+c+ao))) = d
	if c == bX {
		goto b
	}
	bZ = 0
	at = *(*int32)(unsafe.Add(a, _consts[78]))
	if at == bZ {
		goto b
	}
	au = int32(uint32(c) >> 4)
	if uint32(c) < uint32(at) {
		goto J
	}
	b0 = *(*int32)(unsafe.Add(a, _consts[79]))
	av = int32(uint32(c) >> 5)
	aw = b0 + av&134217472 + av&224
	cP = *(*int64)(unsafe.Add(a, uint32(aw)))
	cQ = *(*int64)(unsafe.Add(a, uint32(aw)+16))
	if cP&(int64(1)<<(uint(base.I64_extend_i32_u(au))%64))&(cQ^-1) == 0 {
		goto K
	}
J:
	b1 = *(*int32)(unsafe.Add(a, _consts[80]))
	b2 = 1
	*(*uint8)(unsafe.Add(a, uint32(b1+int32(uint32(c)>>9)))) = uint8(b2)
K:
	b3 = *(*int32)(unsafe.Add(a, _consts[20]))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b3+au))))
	if ax == 32 {
		goto b
	}
	if ax == 246 {
		goto b
	}
	Fn10053(m, c, 32)
	a = m.M
b:
	cR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(f))) = cS
	b4 = 0
	e = Fn10049(m, 2, b4)
	a = m.M
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	cT = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+116)))
	*(*int64)(unsafe.Add(a, uint32(e+D))) = cT
	p = *(*float64)(unsafe.Add(a, uint32(f)))
	aW = *(*int64)(unsafe.Add(a, uint32(f)+8))
	aX = aW + -1
	if 3 < uint64(aX) {
		goto i
	}
	switch base.I32_wrap_i64(aX) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto L
	}
	aY = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(aY) {
		goto M
	}
	aZ = aY
N:
	E = D
	I = aZ
o:
	l = E + e
	b6 = 11
	*(*uint8)(unsafe.Add(a, uint32(l)+32)) = uint8(b6)
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = 1
	F = 0
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = F
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = -2251799813685248
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = I
	b7 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*uint8)(unsafe.Add(a, uint32(b7+e)+33)) = uint8(F)
	b8 = *(*int32)(unsafe.Add(a, _consts[0]))
	cV = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(b8+e)+40)) = cV
	if e == F {
		goto j
	}
	b9 = 0
	ay = *(*int32)(unsafe.Add(a, _consts[78]))
	if ay == b9 {
		goto j
	}
	az = int32(uint32(e) >> 4)
	if uint32(e) < uint32(ay) {
		goto O
	}
	ca = *(*int32)(unsafe.Add(a, _consts[79]))
	aA = int32(uint32(e) >> 5)
	aB = ca + aA&134217472 + aA&224
	cW = *(*int64)(unsafe.Add(a, uint32(aB)))
	cX = *(*int64)(unsafe.Add(a, uint32(aB)+16))
	if cW&(int64(1)<<(uint(base.I64_extend_i32_u(az))%64))&(cX^-1) == 0 {
		goto P
	}
O:
	cb = *(*int32)(unsafe.Add(a, _consts[80]))
	cc = 1
	*(*uint8)(unsafe.Add(a, uint32(cb+int32(uint32(e)>>9)))) = uint8(cc)
P:
	cd = *(*int32)(unsafe.Add(a, _consts[20]))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(cd+az))))
	switch ce + -246 {
	case 0, 2:
		goto j
	default:
	}
	Fn10053(m, e, 248)
	a = m.M
j:
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	aD = aC + c
	aE = 20
	i = *(*int32)(unsafe.Add(a, uint32(aD+aE)))
	if i != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(aD+16))) = e
k:
	cl = 0
	cm = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(cm+c+aE))) = e
	if c == cl {
		goto c
	}
	cn = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[78]))
	if aJ == cn {
		goto c
	}
	aK = int32(uint32(c) >> 4)
	if uint32(c) < uint32(aJ) {
		goto R
	}
	co = *(*int32)(unsafe.Add(a, _consts[79]))
	aL = int32(uint32(c) >> 5)
	aM = co + aL&134217472 + aL&224
	c0 = *(*int64)(unsafe.Add(a, uint32(aM)))
	c1 = *(*int64)(unsafe.Add(a, uint32(aM)+16))
	if c0&(int64(1)<<(uint(base.I64_extend_i32_u(aK))%64))&(c1^-1) == 0 {
		goto S
	}
R:
	cp = *(*int32)(unsafe.Add(a, _consts[80]))
	cq = 1
	*(*uint8)(unsafe.Add(a, uint32(cp+int32(uint32(c)>>9)))) = uint8(cq)
S:
	cr = *(*int32)(unsafe.Add(a, _consts[20]))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(cr+aK))))
	if aN == 32 {
		goto c
	}
	if aN == 246 {
		goto c
	}
	Fn10053(m, c, 32)
	a = m.M
c:
	goto m
d:
	u = t
	G = aO<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto l
s:
	if base.F64_ge(n, float64(0)) == 0 {
		goto T
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto d
	}
T:
	cz = Fn9997(m, n)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, _consts[0]))
	u = a6
	G = cz
	goto l
t:
	aR = 9221120237041090560
	goto u
p:
	bw = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*uint8)(unsafe.Add(a, uint32(bw+int32(uint32(b)>>4)))) = uint8(bn)
	goto a
A:
	if b&8191 != 0 {
		goto a
	}
	goto p
z:
	bq = 0
	br = *(*int32)(unsafe.Add(a, _consts[86]))
	x = br + w*12
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	if bs&8 == bq {
		W = w
		goto U
	}
	bt = *(*int32)(unsafe.Add(a, uint32(x)+8))
	W = bt
U:
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	bv = base.I32_rem_u_s(b-W<<13, bu)
	if bv == 0 {
		goto p
	}
	goto a
V:
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	if g != 0 {
		goto W
	}
	q = 64
X:
	r = Fn8671(m, q<<2)
	a = m.M
	if r == 0 {
		goto V
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[85]))
	if g == Y {
		goto Y
	}
	bB = *(*int32)(unsafe.Add(a, _consts[84]))
	aa = g
	y = bB
	z = r
Z:
	bC = *(*int32)(unsafe.Add(a, uint32(Z+y&(g+-1)<<2)))
	*(*int32)(unsafe.Add(a, uint32(z))) = bC
	ab = aa + -1
	if ab != 0 {
		aa = ab
		y = y + 1
		z = z + 4
		goto Z
	}
Y:
	Fn8673(m, Z)
	a = m.M
	bD = 0
	*(*int32)(unsafe.Add(a, _consts[83])) = q
	*(*int32)(unsafe.Add(a, _consts[85])) = r
	*(*int32)(unsafe.Add(a, _consts[84])) = bD
	bE = *(*int32)(unsafe.Add(a, _consts[82]))
	ac = bE
	ad = q
	ae = Y
	af = r
	goto C
W:
	q = g << 1
	goto X
f:
	B = A
	H = aS<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto n
D:
	if base.F64_ge(o, float64(0)) == 0 {
		goto aa
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto f
	}
aa:
	cJ = Fn9997(m, o)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, _consts[0]))
	B = bH
	H = cJ
	goto n
E:
	aV = 9221120237041090560
	goto F
I:
	*(*int32)(unsafe.Add(a, uint32(am+h)+24)) = d
	bR = 0
	ap = *(*int32)(unsafe.Add(a, _consts[78]))
	if ap == bR {
		goto h
	}
	aq = int32(uint32(h) >> 4)
	if uint32(h) < uint32(ap) {
		goto ab
	}
	bS = *(*int32)(unsafe.Add(a, _consts[79]))
	ar = int32(uint32(h) >> 5)
	as = bS + ar&134217472 + ar&224
	cN = *(*int64)(unsafe.Add(a, uint32(as)))
	cO = *(*int64)(unsafe.Add(a, uint32(as)+16))
	if cN&(int64(1)<<(uint(base.I64_extend_i32_u(aq))%64))&(cO^-1) == 0 {
		goto ac
	}
ab:
	bT = *(*int32)(unsafe.Add(a, _consts[80]))
	bU = 1
	*(*uint8)(unsafe.Add(a, uint32(bT+int32(uint32(h)>>9)))) = uint8(bU)
ac:
	bV = *(*int32)(unsafe.Add(a, _consts[20]))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(bV+aq))))
	switch bW + -246 {
	case 0, 2:
		goto h
	default:
	}
	Fn10053(m, h, 248)
	a = m.M
	goto h
i:
	E = D
	I = aW<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto o
L:
	if base.F64_ge(p, float64(0)) == 0 {
		goto ad
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto i
	}
ad:
	cU = Fn9997(m, p)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, _consts[0]))
	E = b5
	I = cU
	goto o
M:
	aZ = 9221120237041090560
	goto N
Q:
	*(*int32)(unsafe.Add(a, uint32(aC+i)+24)) = e
	cf = 0
	aF = *(*int32)(unsafe.Add(a, _consts[78]))
	if aF == cf {
		goto k
	}
	aG = int32(uint32(i) >> 4)
	if uint32(i) < uint32(aF) {
		goto ae
	}
	cg = *(*int32)(unsafe.Add(a, _consts[79]))
	aH = int32(uint32(i) >> 5)
	aI = cg + aH&134217472 + aH&224
	cY = *(*int64)(unsafe.Add(a, uint32(aI)))
	cZ = *(*int64)(unsafe.Add(a, uint32(aI)+16))
	if cY&(int64(1)<<(uint(base.I64_extend_i32_u(aG))%64))&(cZ^-1) == 0 {
		goto af
	}
ae:
	ch = *(*int32)(unsafe.Add(a, _consts[80]))
	ci = 1
	*(*uint8)(unsafe.Add(a, uint32(ch+int32(uint32(i)>>9)))) = uint8(ci)
af:
	cj = *(*int32)(unsafe.Add(a, _consts[20]))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(cj+aG))))
	switch ck + -246 {
	case 0, 2:
		goto k
	default:
	}
	Fn10053(m, i, 248)
	a = m.M
	goto k
}
