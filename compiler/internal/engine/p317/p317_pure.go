package p317

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p316"
	"math"
	"unsafe"
)

func Fn391(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o, p, q int32
	var r, s float64
	var d, t, u, v, w, x, y, z, A, B, e, C, f, g, D, E int64
	var F, G, H, I, h int64
	i = m.G0
	b = i - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(j-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = l + l1
	r = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[1])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = r
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	Fn10157(m, b+176, b+144, 127168, 5819064)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	Fn9876(m, b+160, b+128, b+112, b+96, b+80)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(c)+2712))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = s
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2720)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	C = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	Fn10157(m, b+160, b+64, 127168, 5819136)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	D = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn9876(m, b+160, b+48, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		h = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
		*(*int64)(unsafe.Add(a, uint32(l0))) = h
		m.G0 = b + 2256
		return
	}
a:
	return
}
func Fn454(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var i, b, j, k, l, d, n, o, p, q int32
	var r, e, f float64
	var c, g, s, t, u, v, w, h, x, y, z, A, B, C, D, E int64
	var F, G, H, I int64
	i = m.G0
	b = i - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(j-(b+192)) < 131073 {
		goto c
	}
	Fn8678(m, b+192)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	d = l + l1
	r = *(*float64)(unsafe.Add(a, uint32(d)+440))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = r
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	g = int64(*(*uint8)(unsafe.Add(a, uint32(d)+448)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	s = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	Fn9876(m, b+160, b+112, b+96, b+80, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if 1 < uint64(h+-1) {
		goto e
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+160))
	f = float64(0)
	if base.F64_gt(e, f)|base.F64_lt(e, f) != 1 {
		goto b
	}
d:
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q == 0 {
		goto f
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
g:
	m.G0 = b + 2240
	return
a:
	return
b:
	z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	Fn453(m, b+128, l1, b+32)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = C
	goto d
e:
	if h == 0 {
		goto b
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	o = Fn10003(m, b+48)
	a = m.M
	if o != 0 {
		goto d
	}
	goto b
f:
	H = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	goto g
}
func Fn480(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, b, l, n, e, g, f, c, h, o, p, q, r int32
	var i, s, t, j, u, v, w, x, d, y, z, A, B, C, D, E int64
	var F, G, H float64
	k = m.G0
	b = k - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(l-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	g = e + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(g)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	F = *(*float64)(unsafe.Add(a, uint32(g)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = F
	G = *(*float64)(unsafe.Add(a, uint32(l3)))
	t = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	f = 2
	Fn9120(m, b+160, f)
	a = m.M
	H = *(*float64)(unsafe.Add(a, uint32(b)+160))
	c = e + base.I32_trunc_sat_f64_u(H)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(t)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = G
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(f)
	h = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[4])))
	if h != 0 {
		goto c
	}
	o = Fn10115(m, 502432)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(o)
	j = 72
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	u = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	Fn9394(m, b+128, b+96, 2305320, b+80)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
d:
	x = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	y = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	B = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	Fn9876(m, b+192, b+64, b+48, b+32, b+16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	Fn474(m, l0, l1, b)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		m.G0 = b + 2256
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(h)
	goto d
}
func Fn501(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o, p, q, r int32
	var d, s, t, u, v, w, x, y, e, z, A, B, C, D, E, F int64
	var G, H, f int64
	var I, g, h, J float64
	i = m.G0
	b = i - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(j-(b+208)) < 131073 {
		goto d
	}
	Fn8678(m, b+208)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = l + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = s
	I = *(*float64)(unsafe.Add(a, uint32(c)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = I
	t = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = u
	Fn10157(m, b+176, b+96, 214592, 4613928)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	Fn9886(m, b+128, b+80, b+64)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if 1 < uint64(e+-1) {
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
	m.G0 = b + 2256
	return
a:
	return
b:
	B = int64(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B
	J = *(*float64)(unsafe.Add(a, uint32(c)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = J
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	Fn10157(m, b+144, b+32, 214592, 4614000)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	Fn9905(m, b+112, b+16, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto c
e:
	if e == 0 {
		goto c
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	p = Fn10003(m, b+48)
	a = m.M
	if p == 0 {
		goto c
	}
	goto b
	goto b
}
func Fn550(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o, p, q int32
	var r, s float64
	var d, t, u, v, w, x, y, z, A, B, e, C, f, g, D, E int64
	var F, G, H, I, h int64
	i = m.G0
	b = i - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(j-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = l + l1
	r = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = r
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[6]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	Fn10157(m, b+176, b+144, 127168, 5819208)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	Fn9876(m, b+160, b+128, b+112, b+96, b+80)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(c)+2712))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = s
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2720)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	C = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	Fn10157(m, b+160, b+64, 127168, 5819280)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	D = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn9876(m, b+160, b+48, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		h = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
		*(*int64)(unsafe.Add(a, uint32(l0))) = h
		m.G0 = b + 2256
		return
	}
a:
	return
}
func Fn654(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	j = *(*int32)(unsafe.Add(a, _consts[3]))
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
	Fn10157(m, b+144, b+80, 6328, 2905440)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	f = 4683479729674649600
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
func Fn686(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var p, b, q, r, g, h, e, d, s, t, i, u, v, w int32
	var f, j, k, l, x, n, c, o, y, z, A int64
	var B, C, D, E float64
	p = m.G0
	b = p - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(q-(b+160)) < 131073 {
		goto a
	}
	Fn8678(m, b+160)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
a:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = 3
	e = Fn10114(m, l1, h)
	a = m.M
	d = g + e
	B = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = B
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(j)
	if uint32(base.I32_wrap_i64(j)) < uint32(h) {
		goto c
	}
	Fn10056(m, e)
	a = m.M
c:
	C = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = C
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto d
	}
	Fn10056(m, e)
	a = m.M
d:
	D = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = D
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(l)
	if uint32(base.I32_wrap_i64(l)) < 3 {
		goto e
	}
	Fn10056(m, e)
	a = m.M
e:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(g+s)))
	i = g + t
	x = int64(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[7]))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = x
	E = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[8])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = E
	u = *(*int32)(unsafe.Add(a, _consts[9]))
	v = Fn10113(m, u+6012, e)
	a = m.M
	n = 6
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	o = 7
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(v)
	y = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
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
func Fn789(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, p, d, e, q, r, f, s, t, g, c, u, h, v int32
	var w int32
	var i, j, x, y, z, A, B, k, C, D, E int64
	var l, F, G float64
	n = m.G0
	b = n - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[3]))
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
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	Fn9120(m, b+112, 2)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	l = *(*float64)(unsafe.Add(a, uint32(b)+112))
	e = d + base.I32_trunc_sat_f64_u(l)
	q = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(q)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4676855172117299200
	r = 1
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(r)
	f = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[10])))
	if f != 0 {
		goto c
	}
	s = Fn10115(m, 863696)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(s)
	j = 72
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	x = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9394(m, b+80, b+48, 2570064, b+32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	F = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	B = *(*int64)(unsafe.Add(a, uint32(b)+120))
	g = 3
	Fn9120(m, l0, g)
	a = m.M
	G = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = d + base.I32_trunc_sat_f64_u(G)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(B)
	u = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(A)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4695665067289477120
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = l
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = F
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(g)
	h = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[11])))
	if h != 0 {
		goto e
	}
	v = Fn10115(m, 863720)
	a = m.M
	k = 72
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(v)
	C = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn9394(m, b+80, b+16, 2570136, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
f:
	m.G0 = b + 2176
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(f)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(h)
	goto f
}
func Fn835(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, p, d, e, q, r, f, s, t, g, c, u, h, v int32
	var w int32
	var i, j, x, y, z, A, B, k, C, D, E int64
	var l, F, G float64
	n = m.G0
	b = n - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[3]))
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
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	Fn9120(m, b+112, 2)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	l = *(*float64)(unsafe.Add(a, uint32(b)+112))
	e = d + base.I32_trunc_sat_f64_u(l)
	q = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(q)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4695667953507500032
	r = 1
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(r)
	f = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[12])))
	if f != 0 {
		goto c
	}
	s = Fn10115(m, 863896)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(s)
	j = 72
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	x = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9394(m, b+80, b+48, 2570496, b+32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	F = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	B = *(*int64)(unsafe.Add(a, uint32(b)+120))
	g = 3
	Fn9120(m, l0, g)
	a = m.M
	G = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = d + base.I32_trunc_sat_f64_u(G)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(B)
	u = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(A)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4695665067289477120
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = l
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = F
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(g)
	h = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[13])))
	if h != 0 {
		goto e
	}
	v = Fn10115(m, 863920)
	a = m.M
	k = 72
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(v)
	C = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn9394(m, b+80, b+16, 2570568, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
f:
	m.G0 = b + 2176
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(f)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(h)
	goto f
}
func Fn930(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, p, q, h, c, d, r, e, g, s, i, j, k, t, u int32
	var v int32
	var f, w, x, y, z, A, l, B, C, D, n, E, F, G, H int64
	var I, J, K float64
	o = m.G0
	b = o - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[3]))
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
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	h = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	I = *(*float64)(unsafe.Add(a, uint32(l1)))
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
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
	g = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[14])))
	if int32(uint32(g)>>16) != e {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	i = c + s
	j = g & 65535
	k = j << 3
	x = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	J = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = J
h:
	A = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	B = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	Fn9900(m, b+96, b+32, b+16)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+104))
	if n == 0 {
		goto d
	}
	if n != 7 {
		goto i
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+96))
	if base.I32_trunc_sat_f64_u(K) == 0 {
		goto d
	}
i:
	E = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	Fn10157(m, b+80, b, 673064, 6119160)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
j:
	m.G0 = b + 2160
	return
a:
	return
e:
	d = base.I32_trunc_sat_f64_u(I)
	goto f
c:
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	Fn9162(m, b+64, b+48, 97256, 6119088)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto h
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto j
}
func Fn973(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o, p, q int32
	var r, s float64
	var d, t, u, v, w, x, y, z, A, B, e, C, f, g, D, E int64
	var F, G, H, I, h int64
	i = m.G0
	b = i - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(j-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = l + l1
	r = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[15])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = r
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[16]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	Fn10157(m, b+176, b+144, 127168, 5819352)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	Fn9876(m, b+160, b+128, b+112, b+96, b+80)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(c)+2712))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = s
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2720)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	C = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	Fn10157(m, b+160, b+64, 127168, 5819424)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	D = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn9876(m, b+160, b+48, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		h = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
		*(*int64)(unsafe.Add(a, uint32(l0))) = h
		m.G0 = b + 2256
		return
	}
a:
	return
}
func Fn1030(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, e, c, p, f, q, r, s int32
	var d, g, h, i, t, u, v, w, x, y, j, k, z, A, B, C int64
	var D, E int64
	var F, G, H, I, J float64
	l = m.G0
	b = l - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(n-(b+192)) < 131073 {
		goto b
	}
	Fn8678(m, b+192)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	c = e + l1
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	f = e + p
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	F = *(*float64)(unsafe.Add(a, uint32(f)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = F
	if g != 6 {
		goto d
	}
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	G = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	H = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = H
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	t = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	w = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	Fn8974(m, l0, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	m.G0 = b + 2240
	return
a:
	return
d:
	x = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = y
	Fn10157(m, b+160, b+112, 26152, 6251280)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	I = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = I
	J = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = J
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	z = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k
	D = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	Fn9876(m, l0, b+96, b+80, b+64, b+48)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1136(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, p, d, e, q, r, f, s, t, g, c, u, h, v int32
	var w int32
	var i, j, x, y, z, A, B, k, C, D, E int64
	var l, F, G float64
	n = m.G0
	b = n - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[3]))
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
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	Fn9120(m, b+112, 2)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	l = *(*float64)(unsafe.Add(a, uint32(b)+112))
	e = d + base.I32_trunc_sat_f64_u(l)
	q = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(q)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4676859570163810304
	r = 1
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(r)
	f = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[17])))
	if f != 0 {
		goto c
	}
	s = Fn10115(m, 863632)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(s)
	j = 72
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	x = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9394(m, b+80, b+48, 2569920, b+32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	F = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	B = *(*int64)(unsafe.Add(a, uint32(b)+120))
	g = 3
	Fn9120(m, l0, g)
	a = m.M
	G = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = d + base.I32_trunc_sat_f64_u(G)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(B)
	u = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(A)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4695665067289477120
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = l
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = F
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(g)
	h = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[18])))
	if h != 0 {
		goto e
	}
	v = Fn10115(m, 863656)
	a = m.M
	k = 72
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(v)
	C = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn9394(m, b+80, b+16, 2569992, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
f:
	m.G0 = b + 2176
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(f)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(h)
	goto f
}
func Fn1151(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, b, s, t, h, c, d, u, e, f, v, i, j, k, w, x int32
	var y, g int32
	var z, A, l, n float64
	var B, C, D, E, o, p, F, G, H, I, q, J, K int64
	r = m.G0
	b = r - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(s-(b+128)) < 131073 {
		goto b
	}
	Fn8678(m, b+128)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	h = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	z = *(*float64)(unsafe.Add(a, uint32(l1)))
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if B == 7 {
		goto e
	}
	d = h
f:
	if d == 0 {
		e = h
		goto g
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = u
g:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[19])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	i = c + v
	j = f & 65535
	k = j << 3
	C = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	A = *(*float64)(unsafe.Add(a, uint32(i+k+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = A
h:
	o = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	Fn9870(m, b+80, b+48, b+32, b+16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if 1 < uint64(q+-1) {
		goto i
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+80))
	n = float64(0)
	g = base.F64_gt(l, n) | base.F64_lt(l, n)
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(g)
	m.G0 = b + 2176
	return
a:
	return
e:
	d = base.I32_trunc_sat_f64_u(z)
	goto f
c:
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	Fn9162(m, b+96, b+64, 430216, 3737544)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto h
i:
	if base.B2i32(q == 0) != 0 {
		g = 0
		goto d
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	y = Fn10003(m, b)
	a = m.M
	g = y
	goto d
}
func Fn1222(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o, p, q int32
	var r, s float64
	var d, t, u, v, w, x, y, z, A, B, e, C, f, g, D, E int64
	var F, G, H, I, h int64
	i = m.G0
	b = i - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(j-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = l + l1
	r = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[20])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = r
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[21]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	Fn10157(m, b+176, b+144, 127168, 5582616)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	Fn9876(m, b+160, b+128, b+112, b+96, b+80)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[22])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = s
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	C = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	Fn10157(m, b+160, b+64, 127168, 5582688)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	D = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn9876(m, b+160, b+48, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		h = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
		*(*int64)(unsafe.Add(a, uint32(l0))) = h
		m.G0 = b + 2256
		return
	}
a:
	return
}
func Fn1274(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o, p, q int32
	var r, s float64
	var d, t, u, v, w, x, y, z, A, B, e, C, f, g, D, E int64
	var F, G, H, I, h int64
	i = m.G0
	b = i - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(j-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = l + l1
	r = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = r
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[25]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	Fn10157(m, b+176, b+144, 127168, 5806824)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	Fn9876(m, b+160, b+128, b+112, b+96, b+80)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(c)+2712))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = s
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2720)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	C = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	Fn10157(m, b+160, b+64, 127168, 5806896)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	D = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn9876(m, b+160, b+48, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		h = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
		*(*int64)(unsafe.Add(a, uint32(l0))) = h
		m.G0 = b + 2256
		return
	}
a:
	return
}
func Fn1326(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o, p, q int32
	var r, s float64
	var d, t, u, v, w, x, y, z, A, B, e, C, f, g, D, E int64
	var F, G, H, I, h int64
	i = m.G0
	b = i - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(j-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = l + l1
	r = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[26])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = r
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	Fn10157(m, b+176, b+144, 127168, 5824896)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	Fn9876(m, b+160, b+128, b+112, b+96, b+80)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(c)+2520))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = s
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2528)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	C = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	Fn10157(m, b+160, b+64, 127168, 5824968)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	D = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn9876(m, b+160, b+48, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		h = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
		*(*int64)(unsafe.Add(a, uint32(l0))) = h
		m.G0 = b + 2256
		return
	}
a:
	return
}
func Fn1369(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o, p, q int32
	var r, s float64
	var d, t, u, v, w, x, y, z, A, B, e, C, f, g, D, E int64
	var F, G, H, I, h int64
	i = m.G0
	b = i - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(j-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = l + l1
	r = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[28])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = r
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	Fn10157(m, b+176, b+144, 127168, 5821368)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	Fn9876(m, b+160, b+128, b+112, b+96, b+80)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(c)+2712))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = s
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2720)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	C = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	Fn10157(m, b+160, b+64, 127168, 5821440)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	D = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn9876(m, b+160, b+48, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		h = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
		*(*int64)(unsafe.Add(a, uint32(l0))) = h
		m.G0 = b + 2256
		return
	}
a:
	return
}
func Fn1463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o, p, q int32
	var r, s float64
	var d, t, u, v, w, x, y, z, A, B, e, C, f, g, D, E int64
	var F, G, H, I, h int64
	i = m.G0
	b = i - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(j-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = l + l1
	r = *(*float64)(unsafe.Add(a, uint32(c)+2584))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = r
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2592)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	Fn10157(m, b+176, b+144, 127168, 5844624)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	Fn9876(m, b+160, b+128, b+112, b+96, b+80)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[30])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = s
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[31]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	C = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	Fn10157(m, b+160, b+64, 127168, 5844696)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	D = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn9876(m, b+160, b+48, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		h = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
		*(*int64)(unsafe.Add(a, uint32(l0))) = h
		m.G0 = b + 2256
		return
	}
a:
	return
}
func Fn1549(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o, p, q int32
	var r, s float64
	var d, t, u, v, w, x, y, z, A, B, e, C, f, g, D, E int64
	var F, G, H, I, h int64
	i = m.G0
	b = i - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(j-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = l + l1
	r = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[32])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = r
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[33]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	Fn10157(m, b+176, b+144, 127168, 5821512)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	Fn9876(m, b+160, b+128, b+112, b+96, b+80)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(c)+2712))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = s
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2720)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	C = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	Fn10157(m, b+160, b+64, 127168, 5821584)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	D = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn9876(m, b+160, b+48, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		h = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
		*(*int64)(unsafe.Add(a, uint32(l0))) = h
		m.G0 = b + 2256
		return
	}
a:
	return
}
func Fn1589(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o, p, q int32
	var r, s float64
	var d, t, u, v, w, x, y, z, A, B, e, C, f, g, D, E int64
	var F, G, H, I, h int64
	i = m.G0
	b = i - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(j-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = l + l1
	r = *(*float64)(unsafe.Add(a, uint32(c)+2888))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = r
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2896)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	Fn10157(m, b+176, b+144, 127168, 5834256)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	Fn9876(m, b+160, b+128, b+112, b+96, b+80)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[34])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = s
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	C = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	Fn10157(m, b+160, b+64, 127168, 5834328)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	D = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn9876(m, b+160, b+48, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		h = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
		*(*int64)(unsafe.Add(a, uint32(l0))) = h
		m.G0 = b + 2256
		return
	}
a:
	return
}
func Fn1647(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o, p, q int32
	var r, s float64
	var d, t, u, v, w, x, y, z, A, B, e, C, f, g, D, E int64
	var F, G, H, I, h int64
	i = m.G0
	b = i - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(j-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = l + l1
	r = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = r
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	Fn10157(m, b+176, b+144, 127168, 5825040)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	Fn9876(m, b+160, b+128, b+112, b+96, b+80)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(c)+2808))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = s
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2816)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	C = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	Fn10157(m, b+160, b+64, 127168, 5825112)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	D = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn9876(m, b+160, b+48, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		h = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
		*(*int64)(unsafe.Add(a, uint32(l0))) = h
		m.G0 = b + 2256
		return
	}
a:
	return
}
func Fn1731(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o, p, q int32
	var r, s float64
	var d, t, u, v, w, x, y, z, A, B, e, C, f, g, D, E int64
	var F, G, H, I, h int64
	i = m.G0
	b = i - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(j-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = l + l1
	r = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = r
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	Fn10157(m, b+176, b+144, 127168, 5819496)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	Fn9876(m, b+160, b+128, b+112, b+96, b+80)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(c)+2712))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = s
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2720)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	C = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	Fn10157(m, b+160, b+64, 127168, 5819568)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	D = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn9876(m, b+160, b+48, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		h = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
		*(*int64)(unsafe.Add(a, uint32(l0))) = h
		m.G0 = b + 2256
		return
	}
a:
	return
}
func Fn1886(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o, p, q int32
	var r, s float64
	var d, t, u, v, w, x, y, z, A, B, e, C, f, g, D, E int64
	var F, G, H, I, h int64
	i = m.G0
	b = i - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(j-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = l + l1
	r = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = r
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	Fn10157(m, b+176, b+144, 127168, 5845200)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	Fn9876(m, b+160, b+128, b+112, b+96, b+80)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(c)+2808))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = s
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2816)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	C = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	Fn10157(m, b+160, b+64, 127168, 5845272)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	D = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn9876(m, b+160, b+48, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		h = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
		*(*int64)(unsafe.Add(a, uint32(l0))) = h
		m.G0 = b + 2256
		return
	}
a:
	return
}
func Fn2432(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var k, a, l, n, o, p, q, r, s, t int32
	var d, e, c, f, g, h, i, u, v, w, x, y, z, A, B, C int64
	var j float64
	k = m.G0
	a = k - 2288
	m.G0 = a
	if 33030144 <= uint32(a+240) {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, _consts[3]))
	if uint32(l-(a+240)) < 131073 {
		goto b
	}
	Fn8678(m, a+240)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	d = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = d
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = e
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	f = 7
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = f
	g = 4692867634830508032
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = g
	h = 195
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	Fn9118(m, a+224, a+112, a+96, a+80, a+64)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, _consts[42]))
	if p != 0 {
		j = float64(87832)
		goto c
	}
	q = Fn9365(m)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = base.F64_convert_i32_u(q)
c:
	*(*float64)(unsafe.Add(b, uint32(a)+128)) = j
	i = 6
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = i
	u = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = w
	Fn9490(m, a+208, a+48, a+32)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if t == 0 {
		goto d
	}
	x = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = y
	z = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = z
	A = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = A
	Fn10004(m, l0, a+16, a)
	b = m.M
e:
	m.G0 = a + 2288
	return
a:
	return
d:
	B = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(l0))) = C
	goto e
}
func Fn2459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, b, r, s, t, u, v, g, d, c, w, e, f, x, h, i int32
	var j, k, y, z, A int32
	var l, B, C, D, n, E, F, G, H, I, J int64
	var o, p, K, L float64
	q = m.G0
	b = q - 2112
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(r-(b+48)) < 131073 {
		goto c
	}
	Fn8678(m, b+48)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	l = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(l+-1) {
		goto g
	}
	o = *(*float64)(unsafe.Add(a, uint32(l1)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) == 1 {
		goto d
	}
e:
	Fn10017(m, 42, 267128)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u != 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
h:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	g = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	K = *(*float64)(unsafe.Add(a, uint32(l2)))
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if D == 7 {
		goto j
	}
	c = g
k:
	if c == 0 {
		e = g
		goto l
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(d+c)+6)))
	e = w
l:
	if e == 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(d+e<<2&28)+uint32(_consts[43])))
	if int32(uint32(f)>>16) != e {
		goto f
	}
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	x = *(*int32)(unsafe.Add(a, uint32(d+c)+12))
	h = d + x
	i = f & 65535
	j = 3
	k = i << (uint(j) % 32)
	L = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(h+k+f&65528)+8)) = L
	*(*uint8)(unsafe.Add(a, uint32(h+i+k&524224))) = uint8(n)
	if uint32(base.I32_wrap_i64(n)) < uint32(j) {
		goto b
	}
	Fn10056(m, c)
	a = m.M
b:
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	m.G0 = b + 2112
	return
g:
	if l == 0 {
		goto e
	}
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	t = Fn10003(m, b+32)
	a = m.M
	if t == 0 {
		goto e
	}
	goto d
i:
	Fn10017(m, 42, 96824)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	c = base.I32_trunc_sat_f64_u(K)
	goto k
f:
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	Fn9166(m, b+2096, b+16, 97528, b, 3074496, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2520(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var h, b, i, j, k, d, l, n, o, e, p int32
	var q, r float64
	var c, f, s, t, u, v, w, x, y, g, z, A, B, C, D, E int64
	var F, G, H, I, J int64
	h = m.G0
	b = h - 2272
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[3]))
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
	d = k + l1
	q = *(*float64)(unsafe.Add(a, uint32(d)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = q
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	f = int64(*(*uint8)(unsafe.Add(a, uint32(d)+208)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	s = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	Fn9933(m, b+160, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = 0
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = g
	z = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if z != g {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+160))
	e = base.F64_le(r, float64(0))
d:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(e)
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto e
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2272
	return
a:
	return
c:
	A = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	n = Fn10149(m, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = base.B2i32(n < 1)
	goto d
e:
	I = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	goto f
}
func Fn2539(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, b, u, v, h, d, c, e, w, f, g, x, i, j, k, y int32
	var z int32
	var l, A, B, C, n, o, p, q, D, E, F, G, r int64
	var s, H, I, J float64
	t = m.G0
	b = t - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(u-(b+160)) < 131073 {
		goto a
	}
	Fn8678(m, b+160)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
a:
	h = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	c = d + l1
	l = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	s = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = s
	if l == 7 {
		goto e
	}
	e = h
f:
	if e == 0 {
		f = h
		goto g
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = w
g:
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[44])))
	if int32(uint32(g)>>16) != f {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	i = d + x
	j = g & 65535
	k = j << 3
	A = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	H = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = H
d:
	n = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = o
	I = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = I
	J = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = J
	p = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = p
	q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	D = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	Fn9876(m, b+80, b+48, b+32, b+16, b)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		r = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
		*(*int64)(unsafe.Add(a, uint32(l0))) = r
		m.G0 = b + 2208
		return
	}
b:
	return
e:
	e = base.I32_trunc_sat_f64_u(s)
	goto f
c:
	B = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	Fn9162(m, b+112, b+64, 692520, 6101088)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn2636(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o, p, q int32
	var r, s float64
	var d, t, u, v, w, x, y, z, A, B, e, C, f, g, D, E int64
	var F, G, H, I, h int64
	i = m.G0
	b = i - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(j-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = l + l1
	r = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[45])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = r
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[46]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	Fn10157(m, b+176, b+144, 127168, 5846208)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	Fn9876(m, b+160, b+128, b+112, b+96, b+80)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(c)+2808))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = s
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2816)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	C = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	Fn10157(m, b+160, b+64, 127168, 5846280)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	D = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn9876(m, b+160, b+48, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		h = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
		*(*int64)(unsafe.Add(a, uint32(l0))) = h
		m.G0 = b + 2256
		return
	}
a:
	return
}
func Fn2679(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o, p, q int32
	var r, s float64
	var d, t, u, v, w, x, y, z, A, B, e, C, f, g, D, E int64
	var F, G, H, I, h int64
	i = m.G0
	b = i - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(j-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = l + l1
	r = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[47])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = r
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[48]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	Fn10157(m, b+176, b+144, 127168, 5827776)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	Fn9876(m, b+160, b+128, b+112, b+96, b+80)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(c)+1848))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = s
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1856)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	C = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	Fn10157(m, b+160, b+64, 127168, 5827848)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	D = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn9876(m, b+160, b+48, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		h = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
		*(*int64)(unsafe.Add(a, uint32(l0))) = h
		m.G0 = b + 2256
		return
	}
a:
	return
}
func Fn2682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, b, o, p, g, c, d, q, e, f, r, h, i, j, s, t int32
	var u int32
	var k, v, w, x, y, z, A, B, C, D, E, F, G, H, I, J int64
	var K, l int64
	var L, N float64
	n = m.G0
	b = n - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[3]))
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
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = k
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	L = *(*float64)(unsafe.Add(a, uint32(l1)))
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
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[49])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + r
	i = f & 65535
	j = i << 3
	w = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = w
	N = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = N
d:
	z = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	Fn10157(m, b+112, b+64, 622176, 5924184)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	H = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	Fn9876(m, b+96, b+48, b+32, b+16, b)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		l = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
		*(*int64)(unsafe.Add(a, uint32(l0))) = l
		m.G0 = b + 2192
		return
	}
a:
	return
e:
	d = base.I32_trunc_sat_f64_u(L)
	goto f
c:
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y
	Fn9162(m, b+96, b+80, 692704, 5924112)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn2741(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o, p, q int32
	var r, s float64
	var d, t, u, v, w, x, y, z, A, B, e, C, f, g, D, E int64
	var F, G, H, I, h int64
	i = m.G0
	b = i - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(j-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = l + l1
	r = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[50])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = r
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[51]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	Fn10157(m, b+176, b+144, 127168, 5846352)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	Fn9876(m, b+160, b+128, b+112, b+96, b+80)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(c)+2808))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = s
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2816)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	C = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	Fn10157(m, b+160, b+64, 127168, 5846424)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	D = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn9876(m, b+160, b+48, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		h = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
		*(*int64)(unsafe.Add(a, uint32(l0))) = h
		m.G0 = b + 2256
		return
	}
a:
	return
}
func Fn2867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, b, o, p, g, c, d, q, e, f, r, h, i, j, s, t int32
	var u, v int32
	var k, w, x, y, z, A, B, C, D, E, F, G, H, I, J, K int64
	var L, l int64
	var N, O float64
	n = m.G0
	b = n - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[3]))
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
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	N = *(*float64)(unsafe.Add(a, uint32(l2)))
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
	q = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = q
f:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[52])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + r
	i = f & 65535
	j = i << 3
	x = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	O = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = O
g:
	A = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	Fn10157(m, b+96, b+48, 133880, 3914160)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	I = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	Fn9870(m, b+80, b+32, b+16, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v == 0 {
		goto h
	}
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
i:
	m.G0 = b + 2176
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(N)
	goto e
c:
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	Fn9162(m, b+80, b+64, 443768, 3914088)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto g
h:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	goto i
}
func Fn2942(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, b, o, p, g, c, d, q, e, f, r, h, i, j, s, t int32
	var u int32
	var k, v, w, x, y, z, A, B, C, D, E, F, G, H, I, J int64
	var K, l int64
	var L, N float64
	n = m.G0
	b = n - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[3]))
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
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = k
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	L = *(*float64)(unsafe.Add(a, uint32(l1)))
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
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = w
	N = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = N
d:
	z = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	Fn10157(m, b+112, b+64, 124488, 3305400)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	H = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	Fn9876(m, b+96, b+48, b+32, b+16, b)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		l = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
		*(*int64)(unsafe.Add(a, uint32(l0))) = l
		m.G0 = b + 2192
		return
	}
a:
	return
e:
	d = base.I32_trunc_sat_f64_u(L)
	goto f
c:
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y
	Fn9162(m, b+96, b+80, 269528, 3305328)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3152(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o, p, q int32
	var r, s float64
	var d, t, u, v, w, x, y, z, A, B, e, C, f, g, D, E int64
	var F, G, H, I, h int64
	i = m.G0
	b = i - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(j-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = l + l1
	r = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[54])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = r
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[55]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	Fn10157(m, b+176, b+144, 127168, 5834400)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	Fn9876(m, b+160, b+128, b+112, b+96, b+80)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(c)+2808))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = s
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2816)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	C = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	Fn10157(m, b+160, b+64, 127168, 5834472)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	D = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn9876(m, b+160, b+48, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		h = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
		*(*int64)(unsafe.Add(a, uint32(l0))) = h
		m.G0 = b + 2256
		return
	}
a:
	return
}
func Fn3301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o, p, q int32
	var r, s float64
	var d, t, u, v, w, x, y, z, A, B, e, C, f, g, D, E int64
	var F, G, H, I, h int64
	i = m.G0
	b = i - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(j-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = l + l1
	r = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[56])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = r
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[57]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	Fn10157(m, b+176, b+144, 127168, 5827920)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	Fn9876(m, b+160, b+128, b+112, b+96, b+80)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(c)+2808))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = s
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2816)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	C = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	Fn10157(m, b+160, b+64, 127168, 5827992)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	D = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn9876(m, b+160, b+48, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		h = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
		*(*int64)(unsafe.Add(a, uint32(l0))) = h
		m.G0 = b + 2256
		return
	}
a:
	return
}
func Fn3338(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var o, b, p, q, g, c, d, r, e, f, s, h, i, j, t, u int32
	var v int32
	var k, w, x, y, z, l, n, A, B, C, D, E, F, G, H, I int64
	var J int64
	var K, L float64
	o = m.G0
	b = o - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(p-(b+160)) < 131073 {
		goto b
	}
	Fn8678(m, b+160)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = k
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	K = *(*float64)(unsafe.Add(a, uint32(l1)))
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
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[58])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + s
	i = f & 65535
	j = i << 3
	x = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	L = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = L
d:
	l = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	Fn10157(m, b+128, b+80, 454800, 4444080)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	J = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		m.G0 = b + 2208
		return
	}
a:
	return
e:
	d = base.I32_trunc_sat_f64_u(K)
	goto f
c:
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = z
	Fn9162(m, b+112, b+96, 182856, 4444008)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3353(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o, p, q int32
	var r, s float64
	var d, t, u, v, w, x, y, z, A, B, e, C, f, g, D, E int64
	var F, G, H, I, h int64
	i = m.G0
	b = i - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(j-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = l + l1
	r = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[59])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = r
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[60]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	Fn10157(m, b+176, b+144, 127168, 5828064)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	Fn9876(m, b+160, b+128, b+112, b+96, b+80)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(c)+2808))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = s
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2816)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	C = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	Fn10157(m, b+160, b+64, 127168, 5828136)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	D = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn9876(m, b+160, b+48, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		h = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
		*(*int64)(unsafe.Add(a, uint32(l0))) = h
		m.G0 = b + 2256
		return
	}
a:
	return
}
func Fn3372(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, b, o, p, g, c, d, q, e, f, r, h, i, j, s, t int32
	var u, v int32
	var k, w, x, y, z, A, B, C, D, E, F, G, H, I, J, K int64
	var L, l int64
	var N, O float64
	n = m.G0
	b = n - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[3]))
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
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	N = *(*float64)(unsafe.Add(a, uint32(l2)))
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
	q = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = q
f:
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
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	O = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = O
g:
	A = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	Fn10157(m, b+96, b+48, 153424, 3942960)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	I = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	Fn9870(m, b+80, b+32, b+16, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v == 0 {
		goto h
	}
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
i:
	m.G0 = b + 2176
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(N)
	goto e
c:
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	Fn9162(m, b+80, b+64, 443768, 3942888)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto g
h:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	goto i
}
func Fn3469(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var h, b, i, j, k, d, l, n, o, e, p int32
	var q, r float64
	var c, f, s, t, u, v, w, x, y, g, z, A, B, C, D, E int64
	var F, G, H, I, J int64
	h = m.G0
	b = h - 2272
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[3]))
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
	d = k + l1
	q = *(*float64)(unsafe.Add(a, uint32(d)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = q
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	f = int64(*(*uint8)(unsafe.Add(a, uint32(d)+208)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	s = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	Fn9933(m, b+160, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = 0
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = g
	z = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if z != g {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+160))
	e = base.F64_ge(r, float64(0))
d:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(e)
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto e
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2272
	return
a:
	return
c:
	A = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	n = Fn10149(m, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = base.B2i32(uint32(n) < 2)
	goto d
e:
	I = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	goto f
}
func Fn3486(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var p, b, q, r, g, h, e, d, s, t, i, u, v, w int32
	var f, j, k, l, x, n, c, o, y, z, A int64
	var B, C, D, E float64
	p = m.G0
	b = p - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(q-(b+160)) < 131073 {
		goto a
	}
	Fn8678(m, b+160)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
a:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = 3
	e = Fn10114(m, l1, h)
	a = m.M
	d = g + e
	B = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = B
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(j)
	if uint32(base.I32_wrap_i64(j)) < uint32(h) {
		goto c
	}
	Fn10056(m, e)
	a = m.M
c:
	C = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = C
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto d
	}
	Fn10056(m, e)
	a = m.M
d:
	D = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = D
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(l)
	if uint32(base.I32_wrap_i64(l)) < 3 {
		goto e
	}
	Fn10056(m, e)
	a = m.M
e:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(g+s)))
	i = g + t
	x = int64(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[7]))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = x
	E = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[8])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = E
	u = *(*int32)(unsafe.Add(a, _consts[9]))
	v = Fn10113(m, u+6015, e)
	a = m.M
	n = 6
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	o = 7
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(v)
	y = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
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
func Fn3495(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o, p, q int32
	var r, s float64
	var d, t, u, v, w, x, y, z, A, B, e, C, f, g, D, E int64
	var F, G, H, I, h int64
	i = m.G0
	b = i - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(j-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = l + l1
	r = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[62])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = r
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[63]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	Fn10157(m, b+176, b+144, 127168, 5819640)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	Fn9876(m, b+160, b+128, b+112, b+96, b+80)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(c)+2712))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = s
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2720)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	C = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	Fn10157(m, b+160, b+64, 127168, 5819712)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	D = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn9876(m, b+160, b+48, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		h = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
		*(*int64)(unsafe.Add(a, uint32(l0))) = h
		m.G0 = b + 2256
		return
	}
a:
	return
}
func Fn3535(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, o, p, q, r, s, e int32
	var c, t, u, v, w, x, y, z, A, B, C, f, D, E int64
	var d, g, h, i float64
	j = m.G0
	b = j - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[3]))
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
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	Fn10157(m, b+112, b+80, 97528, 2973912)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	o = Fn10129(m, b+64, 136568, 8)
	a = m.M
	if o == 0 {
		d = float64(0)
		goto d
	}
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	Fn10157(m, l0, b+48, 139696, 2973984)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	q = Fn10129(m, b+32, 127168, 4)
	a = m.M
	d = base.F64_convert_i32_s(q)
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	g = float64(0)
	if base.F64_gt(d, g)|base.F64_lt(d, g) != 1 {
		goto e
	}
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	Fn10157(m, b+96, b+16, 139872, 2974056)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+104))
	if 1 < uint64(f+-1) {
		goto f
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+96))
	i = float64(0)
	e = base.F64_gt(h, i) | base.F64_lt(h, i) ^ 1
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(e)
e:
	m.G0 = b + 2176
	return
a:
	return
f:
	if base.B2i32(f == 0) != 0 {
		e = 1
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	s = Fn10003(m, b)
	a = m.M
	e = base.B2i32(s == 0)
	goto c
}
func Fn3624(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, b, r, s, h, c, d, t, e, g, u, i, j, k, v, w int32
	var x int32
	var f, y, z, A, B, l, n, C, D, o, p, E, F, G, H int64
	var I, J, K float64
	q = m.G0
	b = q - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(r-(b+128)) < 131073 {
		goto b
	}
	Fn8678(m, b+128)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	h = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	I = *(*float64)(unsafe.Add(a, uint32(l1)))
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if y == 7 {
		goto f
	}
	d = h
g:
	if d == 0 {
		e = h
		goto h
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = t
h:
	if e == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[64])))
	if int32(uint32(g)>>16) != e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	i = c + u
	j = g & 65535
	k = j << 3
	z = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	J = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = J
i:
	l = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	Fn9900(m, b+112, b+48, b+32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if o == 0 {
		goto j
	}
	if o != 7 {
		goto d
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+112))
	if base.I32_trunc_sat_f64_u(K) != 0 {
		goto d
	}
j:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
e:
	m.G0 = b + 2176
	return
a:
	return
f:
	d = base.I32_trunc_sat_f64_u(I)
	goto g
c:
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	Fn9162(m, b+80, b+64, 262352, 2989320)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto i
d:
	E = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	Fn9878(m, l0, b+16, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn3662(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o, p, q int32
	var r, s float64
	var d, t, u, v, w, x, y, z, A, B, e, C, f, g, D, E int64
	var F, G, H, I, h int64
	i = m.G0
	b = i - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(j-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = l + l1
	r = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[65])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = r
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[66]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	Fn10157(m, b+176, b+144, 127168, 5828208)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	Fn9876(m, b+160, b+128, b+112, b+96, b+80)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(c)+2808))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = s
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2816)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	C = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	Fn10157(m, b+160, b+64, 127168, 5828280)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	D = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn9876(m, b+160, b+48, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		h = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
		*(*int64)(unsafe.Add(a, uint32(l0))) = h
		m.G0 = b + 2256
		return
	}
a:
	return
}
func Fn3680(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, b, o, p, g, c, d, q, e, f, r, h, i, j, s, t int32
	var u, v int32
	var k, w, x, y, z, A, B, C, D, E, F, G, H, I, J, K int64
	var L, l int64
	var N, O float64
	n = m.G0
	b = n - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[3]))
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
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	N = *(*float64)(unsafe.Add(a, uint32(l2)))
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
	q = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = q
f:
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
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	O = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = O
g:
	A = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	Fn10157(m, b+96, b+48, 174056, 3862824)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	I = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	Fn9870(m, b+80, b+32, b+16, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v == 0 {
		goto h
	}
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
i:
	m.G0 = b + 2176
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(N)
	goto e
c:
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	Fn9162(m, b+80, b+64, 443768, 3862752)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto g
h:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	goto i
}
func Fn3759(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o, p, q int32
	var r, s float64
	var d, t, u, v, w, x, y, z, A, B, e, C, f, g, D, E int64
	var F, G, H, I, h int64
	i = m.G0
	b = i - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(j-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = l + l1
	r = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[68])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = r
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[69]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	Fn10157(m, b+176, b+144, 127168, 5828352)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	Fn9876(m, b+160, b+128, b+112, b+96, b+80)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(c)+2808))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = s
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2816)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	C = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	Fn10157(m, b+160, b+64, 127168, 5828424)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	D = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn9876(m, b+160, b+48, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		h = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
		*(*int64)(unsafe.Add(a, uint32(l0))) = h
		m.G0 = b + 2256
		return
	}
a:
	return
}
func Fn3802(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o, p, q int32
	var r, s float64
	var d, t, u, v, w, x, y, z, A, B, e, C, f, g, D, E int64
	var F, G, H, I, h int64
	i = m.G0
	b = i - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(j-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = l + l1
	r = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[70])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = r
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[71]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	Fn10157(m, b+176, b+144, 127168, 5828496)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	Fn9876(m, b+160, b+128, b+112, b+96, b+80)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(c)+2808))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = s
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2816)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	C = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	Fn10157(m, b+160, b+64, 127168, 5828568)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	D = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn9876(m, b+160, b+48, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		h = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
		*(*int64)(unsafe.Add(a, uint32(l0))) = h
		m.G0 = b + 2256
		return
	}
a:
	return
}
func Fn3821(m *base.Module, l0 int32) {
	a := m.M
	var o, d, p, q, g, e, h, i, j, b, k, r, s, l, t, u int32
	var v float64
	var c, f, n, w, x, y int64
	o = m.G0
	d = o - 2112
	m.G0 = d
	if 33030144 <= uint32(d+64) {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(p-(d+64)) < 131073 {
		goto a
	}
	Fn8678(m, d+64)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
a:
	g = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	h = 2
	i = Fn10106(m, g, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+i))) = g
	j = 21
	Fn9120(m, l0, j)
	a = m.M
	v = *(*float64)(unsafe.Add(a, uint32(l0)))
	b = e + base.I32_trunc_sat_f64_u(v)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 4684026736709468160
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	f = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 144680341364342979
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	k = 33686018
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(i)
	r = 72
	*(*uint16)(unsafe.Add(a, uint32(b)+92)) = uint16(r)
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	s = 514
	*(*uint16)(unsafe.Add(a, uint32(b)+94)) = uint16(s)
	*(*uint8)(unsafe.Add(a, uint32(b)+160)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+161)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(j)
	l = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[72])))
	if l != 0 {
		goto c
	}
	t = Fn10115(m, 311088)
	a = m.M
	n = 72
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = n
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = base.F64_convert_i32_u(t)
	w = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(d)+48))
	*(*int64)(unsafe.Add(a, uint32(d))) = y
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = n
	Fn9394(m, d+32, d+16, 2225328, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
d:
	m.G0 = d + 2112
	return
b:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(l)
	goto d
}
func Fn3849(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o, p, q int32
	var r, s float64
	var d, t, u, v, w, x, y, z, A, B, e, C, f, g, D, E int64
	var F, G, H, I, h int64
	i = m.G0
	b = i - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(j-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = l + l1
	r = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[73])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = r
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[74]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	Fn10157(m, b+176, b+144, 127168, 5828640)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	Fn9876(m, b+160, b+128, b+112, b+96, b+80)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(c)+2808))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = s
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2816)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	C = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	Fn10157(m, b+160, b+64, 127168, 5828712)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	D = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn9876(m, b+160, b+48, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		h = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
		*(*int64)(unsafe.Add(a, uint32(l0))) = h
		m.G0 = b + 2256
		return
	}
a:
	return
}
func Fn3855(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, b, o, p, g, c, d, q, e, f, r, h, i, j, s, t int32
	var u int32
	var k, v, w, x, y, z, A, B, C, D, E, F, G, H, I, J int64
	var K, l int64
	var L, N float64
	n = m.G0
	b = n - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[3]))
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
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = k
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	L = *(*float64)(unsafe.Add(a, uint32(l1)))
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
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[75])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + r
	i = f & 65535
	j = i << 3
	w = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = w
	N = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = N
d:
	z = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	Fn10157(m, b+112, b+64, 622176, 5924400)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	H = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	Fn9876(m, b+96, b+48, b+32, b+16, b)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		l = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
		*(*int64)(unsafe.Add(a, uint32(l0))) = l
		m.G0 = b + 2192
		return
	}
a:
	return
e:
	d = base.I32_trunc_sat_f64_u(L)
	goto f
c:
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y
	Fn9162(m, b+96, b+80, 692704, 5924328)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3943(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o, p, q int32
	var r, s float64
	var d, t, u, v, w, x, y, z, A, B, e, C, f, g, D, E int64
	var F, G, H, I, h int64
	i = m.G0
	b = i - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(j-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = l + l1
	r = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[76])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = r
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[77]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	Fn10157(m, b+176, b+144, 127168, 5566056)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	Fn9876(m, b+160, b+128, b+112, b+96, b+80)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[78])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = s
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[79]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	C = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	Fn10157(m, b+160, b+64, 127168, 5566128)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	D = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn9876(m, b+160, b+48, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		h = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
		*(*int64)(unsafe.Add(a, uint32(l0))) = h
		m.G0 = b + 2256
		return
	}
a:
	return
}
func Fn4216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o, p, q int32
	var r, s float64
	var d, t, u, v, w, x, y, z, A, B, e, C, f, g, D, E int64
	var F, G, H, I, h int64
	i = m.G0
	b = i - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(j-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = l + l1
	r = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[80])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = r
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[81]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	Fn10157(m, b+176, b+144, 127168, 5828784)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	Fn9876(m, b+160, b+128, b+112, b+96, b+80)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(c)+2808))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = s
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2816)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	C = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	Fn10157(m, b+160, b+64, 127168, 5828856)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	D = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn9876(m, b+160, b+48, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		h = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
		*(*int64)(unsafe.Add(a, uint32(l0))) = h
		m.G0 = b + 2256
		return
	}
a:
	return
}
func Fn4322(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, b, q, r, h, c, d, s, e, g, t, i, j, k, u, v int32
	var w int32
	var f, x, y, z, A, B, l, C, D, E, n, o, F, G, H, I int64
	var J, K, L float64
	p = m.G0
	b = p - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[3]))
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
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	h = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	J = *(*float64)(unsafe.Add(a, uint32(l1)))
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if x == 7 {
		goto e
	}
	d = h
f:
	if d == 0 {
		e = h
		goto g
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = s
g:
	if e == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[82])))
	if int32(uint32(g)>>16) != e {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	i = c + t
	j = g & 65535
	k = j << 3
	y = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	K = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = K
h:
	B = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	C = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	Fn9878(m, b+96, b+32, b+16)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+104))
	if n == 0 {
		goto i
	}
	if n != 7 {
		goto d
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+96))
	if base.I32_trunc_sat_f64_u(L) != 0 {
		goto d
	}
i:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
j:
	m.G0 = b + 2160
	return
a:
	return
e:
	d = base.I32_trunc_sat_f64_u(J)
	goto f
c:
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	Fn9162(m, b+64, b+48, 430656, 3737400)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto h
d:
	F = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	Fn10157(m, b+80, b, 183536, 3737472)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	goto j
}
func Fn4454(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o, p, q int32
	var r, s float64
	var d, t, u, v, w, x, y, z, A, B, e, C, f, g, D, E int64
	var F, G, H, I, h int64
	i = m.G0
	b = i - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(j-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = l + l1
	r = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[83])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = r
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[84]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	Fn10157(m, b+176, b+144, 127168, 5819784)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	Fn9876(m, b+160, b+128, b+112, b+96, b+80)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(c)+2712))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = s
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2720)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	C = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	Fn10157(m, b+160, b+64, 127168, 5819856)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	D = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn9876(m, b+160, b+48, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		h = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
		*(*int64)(unsafe.Add(a, uint32(l0))) = h
		m.G0 = b + 2256
		return
	}
a:
	return
}
func Fn4605(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, b, r, s, g, c, d, t, e, f, u, h, i, j, v, w int32
	var x int32
	var k, y, z, A, B, l, n, o, p, C, D, E, F, G, H, I int64
	var J int64
	var K, L float64
	q = m.G0
	b = q - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(r-(b+160)) < 131073 {
		goto b
	}
	Fn8678(m, b+160)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = k
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	K = *(*float64)(unsafe.Add(a, uint32(l2)))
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
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = t
f:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[85])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + u
	i = f & 65535
	j = i << 3
	z = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = z
	L = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = L
g:
	l = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = n
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o
	p = 7
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	Fn8818(m, b+128, b+64, b+48, b+32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if x == 0 {
		goto h
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	Fn10004(m, l0, b+16, b)
	a = m.M
i:
	m.G0 = b + 2208
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(K)
	goto e
c:
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	Fn9162(m, b+112, b+80, 521512, 4449264)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto g
h:
	I = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	goto i
}
func Fn4624(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, b, h, i, j, c, k, l, n, o, p int32
	var e, q, r, f, s, t, u, v, d, w, x, y, z, A, B, C int64
	var D, E, F, G, H int64
	var I, J, K float64
	g = m.G0
	b = g - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(h-(b+192)) < 131073 {
		goto a
	}
	Fn8678(m, b+192)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	c = j + l1
	q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[86]))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = q
	I = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[87])))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = I
	r = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2000)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = r
	J = *(*float64)(unsafe.Add(a, uint32(c)+1992))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = J
	f = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if f == e {
		goto c
	}
	if f != 7 {
		goto d
	}
	K = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(K) == 0 {
		goto c
	}
d:
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
e:
	u = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	w = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	y = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	Fn9933(m, b+128, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto f
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	Fn10004(m, l0, b+16, b)
	a = m.M
g:
	m.G0 = b + 2240
	return
b:
	return
c:
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[9]))
	n = Fn10113(m, l+7183, k)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(n)
	goto e
f:
	G = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	goto g
}
func Fn4647(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, b, o, p, g, c, d, q, e, f, r, h, i, j, s, t int32
	var u, v int32
	var k, w, x, y, z, A, B, C, D, E, F, G, H, I, J, K int64
	var L, l int64
	var N, O float64
	n = m.G0
	b = n - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[3]))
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
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	N = *(*float64)(unsafe.Add(a, uint32(l2)))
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
	q = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = q
f:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[88])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + r
	i = f & 65535
	j = i << 3
	x = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	O = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = O
g:
	A = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	Fn10157(m, b+96, b+48, 129200, 3913800)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	I = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	Fn9870(m, b+80, b+32, b+16, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v == 0 {
		goto h
	}
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
i:
	m.G0 = b + 2176
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(N)
	goto e
c:
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	Fn9162(m, b+80, b+64, 443768, 3913728)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto g
h:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	goto i
}
func Fn5100(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var p, b, q, r, g, h, e, d, s, t, i, u, v, w int32
	var f, j, k, l, x, n, c, o, y, z, A int64
	var B, C, D, E float64
	p = m.G0
	b = p - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(q-(b+160)) < 131073 {
		goto a
	}
	Fn8678(m, b+160)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
a:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = 3
	e = Fn10114(m, l1, h)
	a = m.M
	d = g + e
	B = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = B
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(j)
	if uint32(base.I32_wrap_i64(j)) < uint32(h) {
		goto c
	}
	Fn10056(m, e)
	a = m.M
c:
	C = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = C
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto d
	}
	Fn10056(m, e)
	a = m.M
d:
	D = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = D
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(l)
	if uint32(base.I32_wrap_i64(l)) < 3 {
		goto e
	}
	Fn10056(m, e)
	a = m.M
e:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(g+s)))
	i = g + t
	x = int64(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[7]))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = x
	E = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[8])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = E
	u = *(*int32)(unsafe.Add(a, _consts[9]))
	v = Fn10113(m, u+5994, e)
	a = m.M
	n = 6
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	o = 7
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(v)
	y = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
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
func Fn5197(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o, p, q int32
	var r, s float64
	var d, t, u, v, w, x, y, z, A, B, e, C, f, g, D, E int64
	var F, G, H, I, h int64
	i = m.G0
	b = i - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(j-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = l + l1
	r = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[89])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = r
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[90]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	Fn10157(m, b+176, b+144, 127168, 5819928)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	Fn9876(m, b+160, b+128, b+112, b+96, b+80)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(c)+2712))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = s
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2720)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	C = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	Fn10157(m, b+160, b+64, 127168, 5820000)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	D = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn9876(m, b+160, b+48, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		h = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
		*(*int64)(unsafe.Add(a, uint32(l0))) = h
		m.G0 = b + 2256
		return
	}
a:
	return
}
func Fn5199(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, p, d, e, q, r, f, s, t, g, c, u, h, v int32
	var w int32
	var i, j, x, y, z, A, B, k, C, D, E int64
	var l, F, G float64
	n = m.G0
	b = n - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[3]))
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
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	Fn9120(m, b+112, 2)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	l = *(*float64)(unsafe.Add(a, uint32(b)+112))
	e = d + base.I32_trunc_sat_f64_u(l)
	q = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(q)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4693584860009201664
	r = 1
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(r)
	f = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[91])))
	if f != 0 {
		goto c
	}
	s = Fn10115(m, 863760)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(s)
	j = 72
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	x = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9394(m, b+80, b+48, 2570208, b+32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	F = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	B = *(*int64)(unsafe.Add(a, uint32(b)+120))
	g = 3
	Fn9120(m, l0, g)
	a = m.M
	G = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = d + base.I32_trunc_sat_f64_u(G)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(B)
	u = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(A)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4695665067289477120
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = l
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = F
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(g)
	h = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[92])))
	if h != 0 {
		goto e
	}
	v = Fn10115(m, 863784)
	a = m.M
	k = 72
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(v)
	C = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn9394(m, b+80, b+16, 2570280, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
f:
	m.G0 = b + 2176
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(f)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(h)
	goto f
}
func Fn5238(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var p, b, q, r, g, h, e, d, s, t, i, u, v, w int32
	var f, j, k, l, x, n, c, o, y, z, A int64
	var B, C, D, E float64
	p = m.G0
	b = p - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(q-(b+160)) < 131073 {
		goto a
	}
	Fn8678(m, b+160)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
a:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = 3
	e = Fn10114(m, l1, h)
	a = m.M
	d = g + e
	B = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = B
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(j)
	if uint32(base.I32_wrap_i64(j)) < uint32(h) {
		goto c
	}
	Fn10056(m, e)
	a = m.M
c:
	C = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = C
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto d
	}
	Fn10056(m, e)
	a = m.M
d:
	D = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = D
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(l)
	if uint32(base.I32_wrap_i64(l)) < 3 {
		goto e
	}
	Fn10056(m, e)
	a = m.M
e:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(g+s)))
	i = g + t
	x = int64(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[7]))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = x
	E = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[8])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = E
	u = *(*int32)(unsafe.Add(a, _consts[9]))
	v = Fn10113(m, u+6002, e)
	a = m.M
	n = 6
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	o = 7
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(v)
	y = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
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
func Fn5245(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o, p, q int32
	var r, s float64
	var d, t, u, v, w, x, y, z, A, B, e, C, f, g, D, E int64
	var F, G, H, I, h int64
	i = m.G0
	b = i - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(j-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = l + l1
	r = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[93])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = r
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[94]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	Fn10157(m, b+176, b+144, 127168, 5818632)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	Fn9876(m, b+160, b+128, b+112, b+96, b+80)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(c)+2952))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = s
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2960)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	C = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	Fn10157(m, b+160, b+64, 127168, 5818704)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	D = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn9876(m, b+160, b+48, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		h = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
		*(*int64)(unsafe.Add(a, uint32(l0))) = h
		m.G0 = b + 2256
		return
	}
a:
	return
}
func Fn5348(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, p, d, e, q, r, f, s, t, g, c, u, h, v int32
	var w int32
	var i, j, x, y, z, A, B, k, C, D, E int64
	var l, F, G float64
	n = m.G0
	b = n - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[3]))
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
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	Fn9120(m, b+112, 2)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	l = *(*float64)(unsafe.Add(a, uint32(b)+112))
	e = d + base.I32_trunc_sat_f64_u(l)
	q = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(q)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4676857371140554752
	r = 1
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(r)
	f = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[95])))
	if f != 0 {
		goto c
	}
	s = Fn10115(m, 863568)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(s)
	j = 72
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	x = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9394(m, b+80, b+48, 2569776, b+32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	F = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	B = *(*int64)(unsafe.Add(a, uint32(b)+120))
	g = 3
	Fn9120(m, l0, g)
	a = m.M
	G = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = d + base.I32_trunc_sat_f64_u(G)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(B)
	u = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(A)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4695665067289477120
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = l
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = F
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(g)
	h = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[96])))
	if h != 0 {
		goto e
	}
	v = Fn10115(m, 863592)
	a = m.M
	k = 72
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(v)
	C = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn9394(m, b+80, b+16, 2569848, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
f:
	m.G0 = b + 2176
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(f)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(h)
	goto f
}
func Fn5396(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, h, i, j, k, d, l, n, o, p int32
	var c, q, r, s, t, e, u, v, w, x, y, z, A, B, C, D int64
	var E, F, G int64
	var H, I float64
	f = m.G0
	b = f - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[3]))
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
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
	Fn10157(m, b+176, b+112, 3152, 5624160)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if j != 7 {
		goto c
	}
	H = *(*float64)(unsafe.Add(a, uint32(b)+176))
	if base.I32_trunc_sat_f64_u(H) != 0 {
		goto c
	}
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
d:
	m.G0 = b + 2240
	return
a:
	return
c:
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	d = k + l1
	I = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = I
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	Fn10157(m, b+160, b+96, 721248, 5624232)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	Fn10157(m, b+144, b+80, 721928, 5624304)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	Fn10157(m, b+128, b+64, 455464, 5624376)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn5444(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o, p, q int32
	var r, s float64
	var d, t, u, v, w, x, y, z, A, B, e, C, f, g, D, E int64
	var F, G, H, I, h int64
	i = m.G0
	b = i - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(j-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = l + l1
	r = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[97])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = r
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[98]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	Fn10157(m, b+176, b+144, 127168, 5820072)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	Fn9876(m, b+160, b+128, b+112, b+96, b+80)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(c)+2712))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = s
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2720)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	C = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	Fn10157(m, b+160, b+64, 127168, 5820144)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	D = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn9876(m, b+160, b+48, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		h = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
		*(*int64)(unsafe.Add(a, uint32(l0))) = h
		m.G0 = b + 2256
		return
	}
a:
	return
}
func Fn5518(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, d, o, p, q int32
	var r float64
	var e, f, s, t, u, v, w, x, y, z, A, B, C, D, E, g int64
	var h, c, i, F, G int64
	j = m.G0
	b = j - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(k-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	d = n + l1
	r = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = r
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	f = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	s = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	Fn5507(m, b+176, b, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if t&4294967167 != 67 {
		goto d
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = v
e:
	y = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if A&4294967167 != 67 {
		goto f
	}
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = C
c:
	g = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	h = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = h
	c = 195
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	F = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 4682408805349195776
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	Fn10143(m, l0, 5, b+48)
	a = m.M
	m.G0 = b + 2256
	return
a:
	return
d:
	w = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	Fn9072(m, b+128, b+16)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto e
f:
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	Fn9072(m, b+128, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5601(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, o, c, p, q, d, r, s, t int32
	var e, f, u, g, h, i, v, w, x, y, z, j, A, B int64
	var C, D, E, F float64
	k = m.G0
	b = k - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[3]))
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
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	c = o + l1
	C = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[99])))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = C
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[100]))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	u = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	Fn9067(m, b+144, b+64)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+144))
	g = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if base.I32_wrap_i64(g) != 4 {
		goto e
	}
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	i = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	Fn9085(m, b+112, b+48)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+120))
	d = base.B2i32(v == 1)
f:
	if g != 1 {
		goto c
	}
	if d == 0 {
		goto c
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+112))
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[100]))) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[99]))) = base.F64_add(D, E)
d:
	A = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	Fn5600(m, l0, l1, b)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		m.G0 = b + 2208
		return
	}
a:
	return
e:
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 4607182418800017408
	d = 1
	goto f
c:
	w = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	Fn9558(m, b+80, b+32, b+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+80))
	j = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[100]))) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[99]))) = F
	if uint32(base.I32_wrap_i64(j)) < 3 {
		goto d
	}
	Fn10056(m, l1)
	a = m.M
	goto d
}
func Fn5846(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, o, p, q, r int32
	var g, s, t, u, v, w, x, h, y, z, A, B, C, i, D, E int64
	var c, d int64
	var F, G, f, e float64
	j = m.G0
	b = j - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(k-(b+176)) < 131073 {
		goto d
	}
	Fn8678(m, b+176)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
d:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	Fn10157(m, b+160, b+96, 139696, 4741368)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	o = Fn10129(m, b+80, 135696, 8)
	a = m.M
	if o == 0 {
		d = 7
		e = float64(0)
		goto b
	}
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	Fn10157(m, b+112, b+64, 633496, 4741440)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+112))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = F
	h = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	y = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	Fn9870(m, b+144, b+48, b+32, b+16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if i == 0 {
		goto c
	}
	if i != 7 {
		goto e
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+144))
	if base.I32_trunc_sat_f64_u(G) == 0 {
		goto c
	}
e:
	D = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	Fn10157(m, b+112, b, 633520, 4741512)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if c == 0 {
		goto c
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+112))
	if c != 7 {
		d = c
		e = f
		goto b
	}
	if base.I32_trunc_sat_f64_u(f) != 0 {
		d = c
		e = f
		goto b
	}
c:
	d = 7
	e = float64(0)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 2224
	return
a:
	return
}
func Fn6049(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o, p, q int32
	var r, s float64
	var d, t, u, v, w, x, y, z, A, B, e, C, f, g, D, E int64
	var F, G, H, I, h int64
	i = m.G0
	b = i - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(j-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = l + l1
	r = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[101])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = r
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[102]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	Fn10157(m, b+176, b+144, 127168, 5584632)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	Fn9876(m, b+160, b+128, b+112, b+96, b+80)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[103])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = s
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[104]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	C = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	Fn10157(m, b+160, b+64, 127168, 5584704)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	D = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn9876(m, b+160, b+48, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		h = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
		*(*int64)(unsafe.Add(a, uint32(l0))) = h
		m.G0 = b + 2256
		return
	}
a:
	return
}
func Fn6126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var h, b, i, j, k, d, l, n, o, e, p int32
	var q, r float64
	var c, f, s, t, u, v, w, x, y, g, z, A, B, C, D, E int64
	var F, G, H, I, J int64
	h = m.G0
	b = h - 2272
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[3]))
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
	d = k + l1
	q = *(*float64)(unsafe.Add(a, uint32(d)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = q
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	f = int64(*(*uint8)(unsafe.Add(a, uint32(d)+208)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	s = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	Fn9933(m, b+160, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = 0
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = g
	z = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if z != g {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+160))
	e = base.F64_gt(r, float64(0))
d:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(e)
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto e
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2272
	return
a:
	return
c:
	A = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	n = Fn10149(m, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = base.B2i32(n == 1)
	goto d
e:
	I = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	goto f
}
func Fn6161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, b, o, p, g, c, d, q, e, f, r, h, i, j, s, t int32
	var u, v int32
	var k, w, x, y, z, A, B, C, D, E, F, G, H, I, J, K int64
	var L, l int64
	var N, O float64
	n = m.G0
	b = n - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[3]))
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
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	N = *(*float64)(unsafe.Add(a, uint32(l2)))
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
	q = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = q
f:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[105])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + r
	i = f & 65535
	j = i << 3
	x = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	O = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = O
g:
	A = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	Fn10157(m, b+96, b+48, 147544, 3897816)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	I = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	Fn9870(m, b+80, b+32, b+16, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v == 0 {
		goto h
	}
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
i:
	m.G0 = b + 2176
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(N)
	goto e
c:
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	Fn9162(m, b+80, b+64, 443768, 3897744)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto g
h:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	goto i
}
func Fn6250(m *base.Module, l0 int32) {
	a := m.M
	var r, b, s, t, d, f, g, h, i, j, u, k, c, v, w, l int32
	var x, y int32
	var n, e, o, p, z, q, A, B, C int64
	var D, E float64
	r = m.G0
	b = r - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(s-(b+160)) < 131073 {
		goto b
	}
	Fn8678(m, b+160)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	d = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	g = 2
	h = Fn10106(m, d, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+h))) = d
	i = Fn10106(m, d, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+i))) = d
	j = Fn10106(m, d, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+j))) = d
	n = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = n
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	o = 6
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	p = 7
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	Fn8869(m, b+144, b+64, b+48, b+32)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+144))
	z = *(*int64)(unsafe.Add(a, uint32(b)+152))
	k = 4
	Fn9120(m, l0, k)
	a = m.M
	E = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = f + base.I32_trunc_sat_f64_u(E)
	v = 18504
	*(*uint16)(unsafe.Add(a, uint32(c)+17)) = uint16(v)
	w = 72
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(z)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = base.F64_convert_i32_u(h)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(i)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = base.F64_convert_i32_u(j)
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = D
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(k)
	l = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[106])))
	if l != 0 {
		goto c
	}
	x = Fn10115(m, 513992)
	a = m.M
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(x)
	A = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn9394(m, b+144, b+16, 2311512, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	m.G0 = b + 2208
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(l)
	goto d
}
func Fn6285(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, b, s, t, h, c, d, u, e, f, v, i, j, k, w, x int32
	var y, g int32
	var z, A, l, n float64
	var B, C, D, E, o, p, F, G, H, I, q, J, K int64
	r = m.G0
	b = r - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(s-(b+128)) < 131073 {
		goto b
	}
	Fn8678(m, b+128)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	h = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	z = *(*float64)(unsafe.Add(a, uint32(l1)))
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if B == 7 {
		goto e
	}
	d = h
f:
	if d == 0 {
		e = h
		goto g
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = u
g:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[107])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	i = c + v
	j = f & 65535
	k = j << 3
	C = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	A = *(*float64)(unsafe.Add(a, uint32(i+k+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = A
h:
	o = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	Fn9870(m, b+80, b+48, b+32, b+16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if 1 < uint64(q+-1) {
		goto i
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+80))
	n = float64(0)
	g = base.F64_gt(l, n) | base.F64_lt(l, n)
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(g)
	m.G0 = b + 2176
	return
a:
	return
e:
	d = base.I32_trunc_sat_f64_u(z)
	goto f
c:
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	Fn9162(m, b+96, b+64, 434280, 3719976)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto h
i:
	if base.B2i32(q == 0) != 0 {
		g = 0
		goto d
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	y = Fn10003(m, b)
	a = m.M
	g = y
	goto d
}
func Fn6303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o, p, q int32
	var r, s float64
	var d, t, u, v, w, x, y, z, A, B, e, C, f, g, D, E int64
	var F, G, H, I, h int64
	i = m.G0
	b = i - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(j-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = l + l1
	r = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[108])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = r
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[109]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	Fn10157(m, b+176, b+144, 127168, 5820216)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	Fn9876(m, b+160, b+128, b+112, b+96, b+80)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(c)+2712))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = s
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2720)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	C = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	Fn10157(m, b+160, b+64, 127168, 5820288)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	D = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn9876(m, b+160, b+48, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		h = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
		*(*int64)(unsafe.Add(a, uint32(l0))) = h
		m.G0 = b + 2256
		return
	}
a:
	return
}
func Fn6728(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var p, b, q, r, s, t, i, j, c, u, k, v, w int32
	var g, e, x, d, l, n, y, z, A, B, C, o, D, E, F int64
	var h, G, f, H float64
	p = m.G0
	b = p - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[3]))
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
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	e = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if e == g {
		goto d
	}
	h = *(*float64)(unsafe.Add(a, uint32(l3)))
	if e != 7 {
		d = e
		f = h
		goto c
	}
	if base.I32_trunc_sat_f64_u(h) != 0 {
		d = e
		f = h
		goto c
	}
d:
	Fn6723(m, b+144, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+152))
	G = *(*float64)(unsafe.Add(a, uint32(b)+144))
	d = x
	f = G
c:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = f
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = l
	n = 7
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	B = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	Fn6726(m, b+112, l1, b+80, b+64, b+48, b+32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = 2
	Fn9120(m, l0, i)
	a = m.M
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	H = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = j + base.I32_trunc_sat_f64_u(H)
	u = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(d)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4676843077489393664
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(i)
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[110])))
	if k != 0 {
		goto e
	}
	v = Fn10115(m, 844144)
	a = m.M
	o = 72
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(v)
	D = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	Fn9394(m, b+112, b+16, 2540616, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
f:
	m.G0 = b + 2208
	return
a:
	return
e:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(k)
	goto f
}
func Fn6764(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, b, n, o, d, e, f, p, q, r, g, s, t, u, v int32
	var h, i, w, c, j, k, x, y, z, A, B, C, D, E, F, G int64
	var H int64
	var I, J float64
	l = m.G0
	b = l - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[3]))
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
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = h
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = Fn10114(m, l1, 1)
	a = m.M
	f = d + e
	i = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(i)
	I = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = I
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto c
	}
	Fn10056(m, e)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(d+p)))
	r = *(*int32)(unsafe.Add(a, uint32(d+q)))
	g = d + r
	w = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[7]))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = w
	J = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[8])))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = J
	s = *(*int32)(unsafe.Add(a, _consts[9]))
	t = Fn10113(m, s+6405, e)
	a = m.M
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	j = 6
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	k = 7
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(t)
	x = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	B = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	Fn9933(m, b+144, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto d
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	Fn10004(m, l0, b+16, b)
	a = m.M
e:
	m.G0 = b + 2240
	return
b:
	return
d:
	G = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	goto e
}
func Fn6794(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var i, b, j, k, l, n, o, p, d, q, r, s int32
	var e, t, u, f, v, w, x, c, g, y, z, A, B, C, D, E int64
	var F, G, h int64
	var H, I float64
	i = m.G0
	b = i - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(j-(b+176)) < 131073 {
		goto c
	}
	Fn8678(m, b+176)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	t = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = u
	Fn10157(m, b+144, b+96, 131160, 4046136)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	H = *(*float64)(unsafe.Add(a, uint32(b)+144))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = H
	f = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	n = Fn10129(m, b+80, 127384, 2)
	a = m.M
	if n != 0 {
		goto d
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	o = Fn10129(m, b+64, 127392, 2)
	a = m.M
	if o == 0 {
		goto e
	}
d:
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	d = p + l1
	I = *(*float64)(unsafe.Add(a, uint32(d)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = I
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	g = int64(*(*uint8)(unsafe.Add(a, uint32(d)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	y = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	Fn9881(m, b+128, b+48, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto f
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	Fn10004(m, l0, b+16, b)
	a = m.M
b:
	m.G0 = b + 2224
	return
a:
	return
e:
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if s == 0 {
		goto g
	}
	F = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	goto b
f:
	D = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	goto b
g:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	goto b
}
func Fn6797(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var g, a, h, i, j, k, l, n, o int32
	var c, p, q, r, s, t, u, d, v, w, x, y, z, A, B, C int64
	var D int64
	var e, f float64
	g = m.G0
	a = g - 2208
	m.G0 = a
	if 33030144 <= uint32(a+160) {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, _consts[3]))
	if uint32(h-(a+160)) < 131073 {
		goto c
	}
	Fn8678(m, a+160)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	p = *(*int64)(unsafe.Add(b, _consts[111]))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = p
	q = *(*int64)(unsafe.Add(b, _consts[112]))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = q
	Fn10157(m, a+144, a+80, 316032, 4333992)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = s
	Fn10157(m, a+128, a+64, 316048, 4334064)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = u
	Fn10157(m, a+112, a+48, 482776, 4334136)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = d
	v = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = v
	if 1 < uint64(d+-1) {
		goto e
	}
	e = *(*float64)(unsafe.Add(b, uint32(a)+112))
	f = float64(0)
	if base.F64_gt(e, f)|base.F64_lt(e, f) != 1 {
		goto b
	}
d:
	o = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if o == 0 {
		goto f
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = z
	A = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = A
	B = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = B
	Fn10004(m, l0, a+16, a)
	b = m.M
g:
	m.G0 = a + 2208
	return
a:
	return
b:
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = 4692037915868397568
	goto d
e:
	if d == 0 {
		goto b
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = x
	n = Fn10003(m, a+32)
	b = m.M
	if n != 0 {
		goto d
	}
	goto b
f:
	C = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(l0))) = D
	goto g
}
func Fn6811(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o, p, q int32
	var r, s float64
	var d, t, u, v, w, x, y, z, A, B, e, C, f, g, D, E int64
	var F, G, H, I, h int64
	i = m.G0
	b = i - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(j-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = l + l1
	r = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[113])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = r
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	Fn10157(m, b+176, b+144, 127168, 5820360)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	Fn9876(m, b+160, b+128, b+112, b+96, b+80)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(c)+2712))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = s
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2720)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	C = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	Fn10157(m, b+160, b+64, 127168, 5820432)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	D = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn9876(m, b+160, b+48, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		h = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
		*(*int64)(unsafe.Add(a, uint32(l0))) = h
		m.G0 = b + 2256
		return
	}
a:
	return
}
func Fn6875(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o, p, q int32
	var r, s float64
	var d, t, u, v, w, x, y, z, A, B, e, C, f, g, D, E int64
	var F, G, H, I, h int64
	i = m.G0
	b = i - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(j-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = l + l1
	r = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[115])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = r
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[116]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	Fn10157(m, b+176, b+144, 127168, 5806392)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	Fn9876(m, b+160, b+128, b+112, b+96, b+80)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(c)+2712))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = s
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2720)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	C = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	Fn10157(m, b+160, b+64, 127168, 5806464)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	D = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn9876(m, b+160, b+48, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		h = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
		*(*int64)(unsafe.Add(a, uint32(l0))) = h
		m.G0 = b + 2256
		return
	}
a:
	return
}
func Fn6924(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, p, d, e, q, r, f, s, t, g, c, u, h, v int32
	var w int32
	var i, j, x, y, z, A, B, k, C, D, E int64
	var l, F, G float64
	n = m.G0
	b = n - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[3]))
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
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	Fn9120(m, b+112, 2)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	l = *(*float64)(unsafe.Add(a, uint32(b)+112))
	e = d + base.I32_trunc_sat_f64_u(l)
	q = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(q)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4695650773638316032
	r = 1
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(r)
	f = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[117])))
	if f != 0 {
		goto c
	}
	s = Fn10115(m, 863824)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(s)
	j = 72
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	x = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9394(m, b+80, b+48, 2570352, b+32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	F = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	B = *(*int64)(unsafe.Add(a, uint32(b)+120))
	g = 3
	Fn9120(m, l0, g)
	a = m.M
	G = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = d + base.I32_trunc_sat_f64_u(G)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(B)
	u = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(A)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4695665067289477120
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = l
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = F
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(g)
	h = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[118])))
	if h != 0 {
		goto e
	}
	v = Fn10115(m, 863848)
	a = m.M
	k = 72
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(v)
	C = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn9394(m, b+80, b+16, 2570424, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
f:
	m.G0 = b + 2176
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(f)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(h)
	goto f
}
func Fn7022(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o, p, q int32
	var r, s float64
	var d, t, u, v, w, x, y, z, A, B, e, C, f, g, D, E int64
	var F, G, H, I, h int64
	i = m.G0
	b = i - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(j-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = l + l1
	r = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[119])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = r
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[120]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	Fn10157(m, b+176, b+144, 127168, 5820504)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	Fn9876(m, b+160, b+128, b+112, b+96, b+80)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(c)+2712))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = s
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2720)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	C = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	Fn10157(m, b+160, b+64, 127168, 5820576)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	D = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn9876(m, b+160, b+48, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		h = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
		*(*int64)(unsafe.Add(a, uint32(l0))) = h
		m.G0 = b + 2256
		return
	}
a:
	return
}
func Fn7073(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o, p, q int32
	var r, s float64
	var d, t, u, v, w, x, y, z, A, B, e, C, f, g, D, E int64
	var F, G, H, I, h int64
	i = m.G0
	b = i - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(j-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = l + l1
	r = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[121])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = r
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[122]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	Fn10157(m, b+176, b+144, 127168, 5820648)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	Fn9876(m, b+160, b+128, b+112, b+96, b+80)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(c)+2712))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = s
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2720)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	C = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	Fn10157(m, b+160, b+64, 127168, 5820720)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	D = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn9876(m, b+160, b+48, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		h = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
		*(*int64)(unsafe.Add(a, uint32(l0))) = h
		m.G0 = b + 2256
		return
	}
a:
	return
}
func Fn7109(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o, p, q int32
	var r, s float64
	var d, t, u, v, w, x, y, z, A, B, e, C, f, g, D, E int64
	var F, G, H, I, h int64
	i = m.G0
	b = i - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(j-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = l + l1
	r = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[123])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = r
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[124]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	Fn10157(m, b+176, b+144, 127168, 5820792)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	Fn9876(m, b+160, b+128, b+112, b+96, b+80)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(c)+2712))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = s
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2720)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	C = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	Fn10157(m, b+160, b+64, 127168, 5820864)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	D = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn9876(m, b+160, b+48, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		h = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
		*(*int64)(unsafe.Add(a, uint32(l0))) = h
		m.G0 = b + 2256
		return
	}
a:
	return
}
func Fn7196(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o, p, q int32
	var r, s float64
	var d, t, u, v, w, x, y, z, A, B, e, C, f, g, D, E int64
	var F, G, H, I, h int64
	i = m.G0
	b = i - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(j-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = l + l1
	r = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[125])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = r
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[126]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	Fn10157(m, b+176, b+144, 127168, 5806536)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	Fn9876(m, b+160, b+128, b+112, b+96, b+80)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(c)+2712))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = s
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2720)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	C = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	Fn10157(m, b+160, b+64, 127168, 5806608)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	D = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn9876(m, b+160, b+48, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		h = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
		*(*int64)(unsafe.Add(a, uint32(l0))) = h
		m.G0 = b + 2256
		return
	}
a:
	return
}
func Fn7284(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o, p, q int32
	var r, s float64
	var d, t, u, v, w, x, y, z, A, B, e, C, f, g, D, E int64
	var F, G, H, I, h int64
	i = m.G0
	b = i - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(j-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = l + l1
	r = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[127])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = r
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[128]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	Fn10157(m, b+176, b+144, 127168, 5820936)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	Fn9876(m, b+160, b+128, b+112, b+96, b+80)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(c)+2712))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = s
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2720)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	C = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	Fn10157(m, b+160, b+64, 127168, 5821008)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	D = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn9876(m, b+160, b+48, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		h = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
		*(*int64)(unsafe.Add(a, uint32(l0))) = h
		m.G0 = b + 2256
		return
	}
a:
	return
}
func Fn7385(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o, p, q int32
	var r, s float64
	var d, t, u, v, w, x, y, z, A, B, e, C, f, g, D, E int64
	var F, G, H, I, h int64
	i = m.G0
	b = i - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(j-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = l + l1
	r = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[129])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = r
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[130]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	Fn10157(m, b+176, b+144, 127168, 5821080)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	Fn9876(m, b+160, b+128, b+112, b+96, b+80)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(c)+2712))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = s
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2720)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	C = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	Fn10157(m, b+160, b+64, 127168, 5821152)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	D = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn9876(m, b+160, b+48, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		h = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
		*(*int64)(unsafe.Add(a, uint32(l0))) = h
		m.G0 = b + 2256
		return
	}
a:
	return
}
func Fn7423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o, p, q int32
	var r, s float64
	var d, t, u, v, w, x, y, z, A, B, e, C, f, g, D, E int64
	var F, G, H, I, h int64
	i = m.G0
	b = i - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(j-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = l + l1
	r = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[131])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = r
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[132]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	Fn10157(m, b+176, b+144, 127168, 5818776)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	Fn9876(m, b+160, b+128, b+112, b+96, b+80)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(c)+2712))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = s
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2720)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	C = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	Fn10157(m, b+160, b+64, 127168, 5818848)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	D = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn9876(m, b+160, b+48, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		h = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
		*(*int64)(unsafe.Add(a, uint32(l0))) = h
		m.G0 = b + 2256
		return
	}
a:
	return
}
func Fn7761(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o, p, q int32
	var r, s float64
	var d, t, u, v, w, x, y, z, A, B, e, C, f, g, D, E int64
	var F, G, H, I, h int64
	i = m.G0
	b = i - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(j-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = l + l1
	r = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[133])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = r
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[134]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	Fn10157(m, b+176, b+144, 127168, 5844048)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	Fn9876(m, b+160, b+128, b+112, b+96, b+80)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(c)+2808))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = s
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2816)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	C = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	Fn10157(m, b+160, b+64, 127168, 5844120)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	D = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn9876(m, b+160, b+48, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		h = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
		*(*int64)(unsafe.Add(a, uint32(l0))) = h
		m.G0 = b + 2256
		return
	}
a:
	return
}
func Fn7810(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, p, d, e, q, r, f, s, t, g, c, u, h, v int32
	var w int32
	var i, j, x, y, z, A, B, k, C, D, E int64
	var l, F, G float64
	n = m.G0
	b = n - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[3]))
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
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	Fn9120(m, b+112, 2)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	l = *(*float64)(unsafe.Add(a, uint32(b)+112))
	e = d + base.I32_trunc_sat_f64_u(l)
	q = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(q)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4695650773638316032
	r = 1
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(r)
	f = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[135])))
	if f != 0 {
		goto c
	}
	s = Fn10115(m, 863960)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(s)
	j = 72
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	x = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9394(m, b+80, b+48, 2570640, b+32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	F = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	B = *(*int64)(unsafe.Add(a, uint32(b)+120))
	g = 3
	Fn9120(m, l0, g)
	a = m.M
	G = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = d + base.I32_trunc_sat_f64_u(G)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(B)
	u = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(A)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4695665067289477120
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = l
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = F
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(g)
	h = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[136])))
	if h != 0 {
		goto e
	}
	v = Fn10115(m, 863984)
	a = m.M
	k = 72
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(v)
	C = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn9394(m, b+80, b+16, 2570712, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
f:
	m.G0 = b + 2176
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(f)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(h)
	goto f
}
func Fn7861(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, b, o, p, g, c, d, q, e, f, r, h, i, j, s, t int32
	var u int32
	var k, v, w, x, y, z, A, B, C, D, E, F, G, H, I, J int64
	var K, l int64
	var L, N float64
	n = m.G0
	b = n - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[3]))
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
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = k
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	L = *(*float64)(unsafe.Add(a, uint32(l1)))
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
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[137])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + r
	i = f & 65535
	j = i << 3
	w = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = w
	N = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = N
d:
	z = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	Fn10157(m, b+112, b+64, 622176, 6101232)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	H = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	Fn9876(m, b+96, b+48, b+32, b+16, b)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		l = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
		*(*int64)(unsafe.Add(a, uint32(l0))) = l
		m.G0 = b + 2192
		return
	}
a:
	return
e:
	d = base.I32_trunc_sat_f64_u(L)
	goto f
c:
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y
	Fn9162(m, b+96, b+80, 692520, 6101160)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn7897(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var p, b, q, r, g, h, e, d, s, t, i, u, v, w int32
	var f, j, k, l, x, n, c, o, y, z, A int64
	var B, C, D, E float64
	p = m.G0
	b = p - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(q-(b+160)) < 131073 {
		goto a
	}
	Fn8678(m, b+160)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
a:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = 3
	e = Fn10114(m, l1, h)
	a = m.M
	d = g + e
	B = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = B
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(j)
	if uint32(base.I32_wrap_i64(j)) < uint32(h) {
		goto c
	}
	Fn10056(m, e)
	a = m.M
c:
	C = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = C
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto d
	}
	Fn10056(m, e)
	a = m.M
d:
	D = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = D
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(l)
	if uint32(base.I32_wrap_i64(l)) < 3 {
		goto e
	}
	Fn10056(m, e)
	a = m.M
e:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(g+s)))
	i = g + t
	x = int64(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[7]))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = x
	E = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[8])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = E
	u = *(*int32)(unsafe.Add(a, _consts[9]))
	v = Fn10113(m, u+6005, e)
	a = m.M
	n = 6
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	o = 7
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(v)
	y = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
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
func Fn8024(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, b, o, p, g, c, d, q, e, f, r, h, i, j, s, t int32
	var u, v int32
	var k, w, x, y, z, A, B, C, D, E, F, G, H, I, J, K int64
	var L, l int64
	var N, O float64
	n = m.G0
	b = n - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[3]))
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
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	N = *(*float64)(unsafe.Add(a, uint32(l2)))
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
	q = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = q
f:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[138])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + r
	i = f & 65535
	j = i << 3
	x = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	O = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = O
g:
	A = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	Fn10157(m, b+96, b+48, 136600, 3889320)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	I = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	Fn9870(m, b+80, b+32, b+16, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v == 0 {
		goto h
	}
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
i:
	m.G0 = b + 2176
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(N)
	goto e
c:
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	Fn9162(m, b+80, b+64, 443768, 3889248)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto g
h:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	goto i
}
func Fn8087(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, b, o, p, g, c, d, q, e, f, r, h, i, j, s, t int32
	var u, v int32
	var k, w, x, y, z, A, B, C, D, E, F, G, H, I, J, K int64
	var L, l int64
	var N, O float64
	n = m.G0
	b = n - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[3]))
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
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	N = *(*float64)(unsafe.Add(a, uint32(l2)))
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
	q = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = q
f:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[139])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + r
	i = f & 65535
	j = i << 3
	x = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	O = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = O
g:
	A = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	Fn10157(m, b+96, b+48, 127112, 3812856)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	I = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	Fn9870(m, b+80, b+32, b+16, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v == 0 {
		goto h
	}
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
i:
	m.G0 = b + 2176
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(N)
	goto e
c:
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	Fn9162(m, b+80, b+64, 444120, 3812784)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto g
h:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	goto i
}
func Fn8417(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var h, b, i, j, k, d, l, n, o, e, p int32
	var q, r float64
	var c, f, s, t, u, v, w, x, y, g, z, A, B, C, D, E int64
	var F, G, H, I, J int64
	h = m.G0
	b = h - 2272
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[3]))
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
	d = k + l1
	q = *(*float64)(unsafe.Add(a, uint32(d)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = q
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	f = int64(*(*uint8)(unsafe.Add(a, uint32(d)+208)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	s = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	Fn9933(m, b+160, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = 0
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = g
	z = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if z != g {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+160))
	e = base.F64_lt(r, float64(0))
d:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(e)
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto e
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2272
	return
a:
	return
c:
	A = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	n = Fn10149(m, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = base.B2i32(n == -1)
	goto d
e:
	I = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	goto f
}
func Fn8423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var n, b, o, p, q, r, s, t int32
	var e, u, v, f, c, g, h, i, j, d, k, w, x, y, z, A int64
	var B, l int64
	n = m.G0
	b = n - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(o-(b+256)) < 131073 {
		goto b
	}
	Fn8678(m, b+256)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	q = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if q != 6 {
		goto c
	}
	u = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l5))) = v
c:
	f = 6
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	g = 7
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	h = 4692867634830508032
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	j = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	Fn9118(m, b+240, b+112, b+96, b+80, b+64)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	k = 7
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	w = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	y = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn9876(m, b+128, b+48, b+32, b+16, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t == 0 {
		goto d
	}
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
e:
	m.G0 = b + 2304
	return
a:
	return
d:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	goto e
}
func Fn8441(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o, p, q int32
	var r, s float64
	var d, t, u, v, w, x, y, z, A, B, e, C, f, g, D, E int64
	var F, G, H, I, h int64
	i = m.G0
	b = i - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(j-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = l + l1
	r = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[140])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = r
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[141]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	Fn10157(m, b+176, b+144, 127168, 5806680)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	Fn9876(m, b+160, b+128, b+112, b+96, b+80)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(c)+2712))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = s
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2720)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	C = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	Fn10157(m, b+160, b+64, 127168, 5806752)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	D = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn9876(m, b+160, b+48, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		h = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
		*(*int64)(unsafe.Add(a, uint32(l0))) = h
		m.G0 = b + 2256
		return
	}
a:
	return
}
func Fn8521(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, b, o, p, g, c, d, q, e, f, r, h, i, j, s, t int32
	var u, v int32
	var k, w, x, y, z, A, B, C, D, E, F, G, H, I, J, K int64
	var L, l int64
	var N, O float64
	n = m.G0
	b = n - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[3]))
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
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	N = *(*float64)(unsafe.Add(a, uint32(l2)))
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
	q = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = q
f:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[142])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + r
	i = f & 65535
	j = i << 3
	x = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	O = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = O
g:
	A = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	Fn10157(m, b+96, b+48, 368, 3974640)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	I = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	Fn9870(m, b+80, b+32, b+16, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v == 0 {
		goto h
	}
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
i:
	m.G0 = b + 2176
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(N)
	goto e
c:
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	Fn9162(m, b+80, b+64, 444072, 3974568)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto g
h:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	goto i
}
func Fn8540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o, p, q int32
	var r, s float64
	var d, t, u, v, w, x, y, z, A, B, e, C, f, g, D, E int64
	var F, G, H, I, h int64
	i = m.G0
	b = i - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(j-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = l + l1
	r = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[143])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = r
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[144]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	Fn10157(m, b+176, b+144, 127168, 5818920)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	Fn9876(m, b+160, b+128, b+112, b+96, b+80)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(c)+2712))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = s
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2720)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	C = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	Fn10157(m, b+160, b+64, 127168, 5818992)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	D = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn9876(m, b+160, b+48, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		h = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
		*(*int64)(unsafe.Add(a, uint32(l0))) = h
		m.G0 = b + 2256
		return
	}
a:
	return
}
func Fn8569(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var i, a, j, k, l, c, n, o, p int32
	var q, r, s float64
	var d, t, g, u, v, w, e, h, x, y, z, f, A, B, C, D int64
	var E, F int64
	i = m.G0
	a = i - 2336
	m.G0 = a
	if 33030144 <= uint32(a+288) {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, _consts[3]))
	if uint32(j-(a+288)) < 131073 {
		goto b
	}
	Fn8678(m, a+288)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(b, _consts[0]))
	c = l + l1
	q = *(*float64)(unsafe.Add(b, uint32(c)+152))
	*(*float64)(unsafe.Add(b, uint32(a)+256)) = q
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = d
	t = int64(*(*uint8)(unsafe.Add(b, uint32(c)+576)))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = t
	r = *(*float64)(unsafe.Add(b, uint32(c)+568))
	*(*float64)(unsafe.Add(b, uint32(a)+272)) = r
	g = int64(*(*uint8)(unsafe.Add(b, uint32(c)+160)))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = g
	u = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	v = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = v
	w = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = w
	Fn9870(m, a+240, a+144, a+128, a+112)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(b, uint32(c)+152))
	*(*float64)(unsafe.Add(b, uint32(a)+224)) = s
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = e
	h = int64(*(*uint8)(unsafe.Add(b, uint32(c)+160)))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = e
	x = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = x
	y = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = y
	z = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = z
	Fn9870(m, a+208, a+96, a+80, a+64)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = f
	A = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a))) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = F
	Fn9876(m, l0, a+48, a+32, a+16, a)
	b = m.M
	p = m.ExcPending
	if p == 0 {
		m.G0 = a + 2336
		return
	}
a:
	return
}
func Fn8590(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o, p, q int32
	var r, s float64
	var d, t, u, v, w, x, y, z, A, B, e, C, f, g, D, E int64
	var F, G, H, I, h int64
	i = m.G0
	b = i - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(j-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = l + l1
	r = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[145])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = r
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[146]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	Fn10157(m, b+176, b+144, 127168, 5821224)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	Fn9876(m, b+160, b+128, b+112, b+96, b+80)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(c)+2712))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = s
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2720)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	C = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	Fn10157(m, b+160, b+64, 127168, 5821296)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	D = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn9876(m, b+160, b+48, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		h = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
		*(*int64)(unsafe.Add(a, uint32(l0))) = h
		m.G0 = b + 2256
		return
	}
a:
	return
}
func Fn8729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, n, o, p, q, r int32
	var d, e, s, t, u, v, f, w, x, g, c, h, i, y, z, A int64
	var B, C, D, E, F, G int64
	var H float64
	j = m.G0
	b = j - 272
	m.G0 = b
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k != 0 {
		goto b
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l3))) = e
b:
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = t
	Fn8723(m, b+256, b+160)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = v
	Fn9188(m, b+240, b+144)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 6 {
		goto c
	}
	Fn10017(m, 42, 59472)
	a = m.M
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
	H = *(*float64)(unsafe.Add(a, uint32(b)+240))
	f = 1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	w = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = x
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	Fn9145(m, l0, b+128, b+112)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = H
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	i = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	y = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	Fn9478(m, b+176, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.G0 = b + 272
	return
}
func Fn8822(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, b, f, c, h, d, q, r, i, j, s, t, u, k, v, w int32
	var g int32
	var x float64
	var y, z, l, n, A, B, C, D, o, E, F, G, e, H, I, J int64
	var K int64
	p = m.G0
	b = p - 224
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	x = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = f + base.I32_trunc_sat_f64_u(x)
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	d = *(*int32)(unsafe.Add(a, uint32(f+h)))
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	Fn10120(m, b+208, h, b+128)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if q != 0 {
		goto c
	}
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = l
	n = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = n
	A = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	Fn9428(m, b+208, b+16, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = d
b:
	m.G0 = b + 224
	return g
c:
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = i * 3
	if d<<2+4 <= j {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if s == 0 {
		goto e
	}
	C = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	Fn9023(m, b+208, b+64)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
e:
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(f+u)))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_s(i << (uint(base.B2i32(j < k<<3)) % 32))
	E = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	Fn9428(m, b+176, b+48, b+32)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		g = k + -1
		goto b
	}
a:
	return 0
d:
	e = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_s(l2)
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_s(d)
	H = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	K = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	Fn9427(m, b+208, b+112, b+96, b+80)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = d
	goto b
}
func Fn8889(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, p, q, r, s, t, g, u, v, w, x, y, d, z, A, h int64
	var i int64
	var B, b, C, D, j, E, k, F, l, n, e, o, f, G, H, I int32
	var J, K int32
	var L float64
	c = 0
	B = m.G0
	b = B - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if p&4294967167 != 67 {
		goto b
	}
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = r
c:
	g = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	u = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = u
	if base.I32_wrap_i64(g) != 67 {
		goto d
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	Fn8770(m, b+112, b+48)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 195
	L = *(*float64)(unsafe.Add(a, uint32(b)+112))
	j = base.I32_trunc_sat_f64_u(L)
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(j)
	E = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	F = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	l = Fn10049(m, F, E)
	a = m.M
	n = 2147483647
	if uint32(l) < uint32(n) {
		goto f
	}
	e = n
g:
	o = k + e
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	f = *(*int32)(unsafe.Add(a, uint32(k+j)))
	z = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	Fn8825(m, l0, b+32, e, f, b+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	i = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	I = Fn8890(m, b, H, f)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if f <= I {
		goto h
	}
	Fn10017(m, 44, 54096)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	Fn9072(m, b+96, b+64)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		goto c
	}
a:
	return
d:
	x = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = y
	goto e
f:
	e = l
	goto g
h:
	m.G0 = b + 160
	return
}
func Fn8979(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var y, b, i, j, z, k, l, A, B, n, e, f, c, o, C, D int32
	var p, E, q, F, r, s, t, G, H, I, J, K, L, N, O, u int32
	var v, g, w, x, P, h, Q int32
	var d, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int64
	_, _, _, _, _ = z, B, C, H, J
	y = m.G0
	b = y - 160
	m.G0 = b
	i = -1
	j = 0
e:
	if i == 1 {
		t = j
		goto b
	}
	z = 0
	k = *(*int32)(unsafe.Add(a, _consts[148]))
	l = k + 1
	*(*int32)(unsafe.Add(a, _consts[148])) = l
	A = *(*int32)(unsafe.Add(a, _consts[149]))
	if k < A {
		q = l
		goto c
	}
	B = 0
	n = *(*int32)(unsafe.Add(a, _consts[148]))
	e = *(*int32)(unsafe.Add(a, _consts[149]))
	if n <= e {
		o = e
		goto f
	}
	f = e
g:
	if f != 0 {
		goto h
	}
	c = 8
i:
	if c < n {
		f = c
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[149])) = c
	o = c
f:
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[150]))
	p = Fn8674(m, D, o*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[150])) = p
	if p != 0 {
		goto j
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	goto k
a:
	O = int32(m.ExcTag)
	ad = int64(m.ExcVals[0])
	m.ExcPending = 0
	if O == 0 {
		goto m
	}
	m.ExcPending = 1
n:
	return
b:
	if t != 0 {
		goto o
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W
	Fn9876(m, l0, b+56, b+40, b+24, b+8)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, _consts[148])) = I + -1
	m.G0 = b + 160
	return
c:
	F = *(*int32)(unsafe.Add(a, _consts[150]))
	r = F + q*164 + -164
	s = b + 108
	if s == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	t = 0
	goto b
j:
	E = *(*int32)(unsafe.Add(a, _consts[148]))
	q = E
	goto c
h:
	c = f << 1
	goto i
p:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, _consts[148])) = K + -1
	X = *(*int64)(unsafe.Add(a, _consts[151]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = X
	Y = *(*int64)(unsafe.Add(a, _consts[152]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aa
	Fn8983(m, b+112, b+88)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ac
	Fn10015(m, b+72)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto l
m:
	u = int32(ad)
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(u+4)))
	g = *(*int32)(unsafe.Add(a, uint32(u)))
	w = b + 108
	x = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if x == 0 {
		goto d
	}
	if w == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if P == w {
		goto q
	}
	h = 0
r:
	if h != 0 {
		goto s
	}
	Fn66(m, g, v)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	i = h
	j = v
	goto e
d:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	h = x
	goto r
}
func Fn9164(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, j, k, l, n, f, o, p, q, r, s, t, g, u, v, w int64
	var x, y, z int64
	var A, b, c, B, C, D, d, E, F, G int32
	var H, I, h, i float64
	e = 0
	A = m.G0
	b = A - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if c&-129 == 67 {
		goto b
	}
	if c < 6 {
		goto b
	}
	H = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(c == 7)&base.B2i32(base.I32_trunc_sat_f64_u(H) == 0) != 0 {
		goto b
	}
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = k
	l = *(*int64)(unsafe.Add(a, _consts[153]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	n = *(*int64)(unsafe.Add(a, _consts[154]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	Fn9290(m, b+144, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if f == 0 {
		goto c
	}
	if f != 7 {
		goto e
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+144))
	if base.I32_trunc_sat_f64_u(I) == 0 {
		goto c
	}
e:
	o = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	Fn9870(m, b+128, b+80, b+64, b+48)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if 1 < uint64(g+-1) {
		goto f
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+128))
	i = float64(0)
	d = base.F64_gt(h, i) | base.F64_lt(h, i)
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(d)
g:
	m.G0 = b + 160
	return
h:
	Fn10017(m, 42, 47112)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn10017(m, 42, 47064)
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
c:
	if c != 6 {
		goto h
	}
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	Fn9165(m, l0, b+16, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto g
f:
	if base.B2i32(g == 0) != 0 {
		d = 0
		goto d
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	D = Fn10003(m, b+32)
	a = m.M
	d = D
	goto d
}
func Fn9188(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, b, q, F, G, H, r, I, s, g, J, h, i, t, e, u int32
	var v, f, n, K, o, p, L, w, x, N, O int32
	var P, Q, j, R, k, c, y, S, d, z, A, l float64
	var T, U, V, B, C, W, X, D, Y, Z int64
	E = m.G0
	b = E - 112
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if q != 72 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	P = *(*float64)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(F+base.I32_trunc_sat_f64_u(P))))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(G)
a:
	m.G0 = b + 112
	return
i:
	if 11 < uint32(q+-80) {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = *(*float64)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(H+base.I32_trunc_sat_f64_u(Q))))
	if r != -1 {
		x = r
		goto k
	}
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = U
	j = float64(0)
	I = 0
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	R = *(*float64)(unsafe.Add(a, uint32(b)))
	g = s + base.I32_trunc_sat_f64_u(R)
	J = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	i = *(*int32)(unsafe.Add(a, uint32(s+(J-h)+-4)))
	if i < I {
		c = j
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if -1 < t {
		p = t
		goto d
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+8))
	e = base.I32_wrap_i64(V)
	if 83 <= e {
		goto l
	}
	f = 1
c:
	n = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if -1 < n {
		goto m
	}
	if i < h {
		c = j
		goto b
	}
	k = base.F64_floor(base.F64_div(base.F64_convert_i32_s(i-h), base.F64_convert_i32_u(f)))
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto e
	}
	o = base.I32_trunc_sat_f64_s(k)
n:
	if o < 0 {
		c = j
		goto b
	}
	p = o
d:
	c = base.F64_convert_i32_u(p)
b:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto f
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto f
	}
	w = base.I32_trunc_sat_f64_s(c)
o:
	x = w
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(x)
	goto a
j:
	B = 4644900065679245312
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	Fn9290(m, b+96, b+48, b+32)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto g
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+96))
	D = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = y
	if base.I32_wrap_i64(D) == 1 {
		d = y
		goto p
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	Fn9062(m, b+96, b+16)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto g
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+96))
	d = S
p:
	z = float64(0)
	if base.F64_gt(d, z)|base.F64_lt(d, z) != 1 {
		goto h
	}
	if base.F64_eq(base.F64_abs(d), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		l = d
		goto q
	}
	A = base.F64_trunc(d)
	if base.F64_eq(A, float64(0)) != 0 {
		goto h
	}
	l = A
q:
	if base.F64_le(l, float64(0)) == 0 {
		goto r
	}
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
l:
	if !(85 <= uint32(e)) {
		f = 2
		goto c
	}
	if !(87 <= uint32(e)) {
		f = 4
		goto c
	}
	if e == 90 {
		goto s
	}
	u = 8
t:
	if e == 89 {
		goto u
	}
	v = u
v:
	f = v
	goto c
s:
	u = 4
	goto t
u:
	v = 2
	goto v
e:
	K = Fn10005(m, k)
	a = m.M
	o = K
	goto n
m:
	if n*f+h <= i {
		p = n
		goto d
	}
	c = j
	goto b
f:
	L = Fn10005(m, c)
	a = m.M
	w = L
	goto o
g:
	return
r:
	if base.F64_gt(l, float64(9.007199254740991e+15)) != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4845873199050653695
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = l
	goto a
}
func Fn9226(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var L, b, u, o, v, w, N, x, h, O, i, j, y, e, z, A int32
	var f, p, P, q, r, Q, B, s, C, g, R, S, T, D, E, U int32
	var F, G, V int32
	var W, k, X, l, c, H, Y, n, t float64
	var Z, aa, ab, I, J, ac, ad, ae, af, d, K, ag, ah int64
	L = m.G0
	b = L - 128
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	W = *(*float64)(unsafe.Add(a, uint32(l1)))
	o = u + base.I32_trunc_sat_f64_u(W)
	v = *(*int32)(unsafe.Add(a, uint32(o)))
	if v != -1 {
		s = v
		goto j
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	w = b + 64
	k = float64(0)
	N = 0
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	X = *(*float64)(unsafe.Add(a, uint32(w)))
	h = x + base.I32_trunc_sat_f64_u(X)
	O = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	j = *(*int32)(unsafe.Add(a, uint32(x+(O-i)+-4)))
	if j < N {
		c = k
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	if -1 < y {
		r = y
		goto d
	}
	ab = *(*int64)(unsafe.Add(a, uint32(w)+8))
	e = base.I32_wrap_i64(ab)
	if 83 <= e {
		goto k
	}
	f = 1
b:
	p = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if -1 < p {
		goto l
	}
	if j < i {
		c = k
		goto a
	}
	l = base.F64_floor(base.F64_div(base.F64_convert_i32_s(j-i), base.F64_convert_i32_u(f)))
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto e
	}
	q = base.I32_trunc_sat_f64_s(l)
m:
	if q < 0 {
		c = k
		goto a
	}
	r = q
d:
	c = base.F64_convert_i32_u(r)
a:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto f
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto f
	}
	B = base.I32_trunc_sat_f64_s(c)
n:
	s = B
j:
	H = float64(0)
	if s < 1 {
		t = H
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if C|128 != 195 {
		goto o
	}
	g = 0
p:
	if C != 195 {
		goto q
	}
	I = 1
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R <= g {
		n = math.Float64frombits(uint64(0x7ff8000000000000))
		d = I
		goto h
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(o+4+g))))
	n = base.F64_convert_i32_u(S)
	d = I
h:
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_s(l2)
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = K
	ag = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	D = Fn10151(m, b+16, b)
	a = m.M
	if D != 2 {
		F = D
		goto r
	}
	if base.I32_wrap_i64(d) == 2 {
		goto c
	}
	if l2 != 0 {
		goto c
	}
	if d&4294967167 != 67 {
		goto c
	}
	E = base.I32_trunc_sat_f64_u(n)
	if E == 0 {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(u+E)))
	F = base.B2i32(U == 0)
r:
	if F != 0 {
		goto i
	}
c:
	G = g + 1
	if s != G {
		g = G
		goto p
	}
	t = H
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = t
	m.G0 = b + 128
	return
k:
	if !(85 <= uint32(e)) {
		f = 2
		goto b
	}
	if !(87 <= uint32(e)) {
		f = 4
		goto b
	}
	if e == 90 {
		goto s
	}
	z = 8
t:
	if e == 89 {
		goto u
	}
	A = z
v:
	f = A
	goto b
s:
	z = 4
	goto t
u:
	A = 2
	goto v
e:
	P = Fn10005(m, l)
	a = m.M
	q = P
	goto m
l:
	if p*f+i <= j {
		r = p
		goto d
	}
	c = k
	goto a
f:
	Q = Fn10005(m, c)
	a = m.M
	B = Q
	goto n
o:
	Fn10017(m, 42, 6984)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	t = float64(1)
	goto g
q:
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(g)
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	ae = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ac
	Fn8877(m, b+112, b+48, b+32)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		af = *(*int64)(unsafe.Add(a, uint32(b)+120))
		Y = *(*float64)(unsafe.Add(a, uint32(b)+112))
		n = Y
		d = af
		goto h
	}
w:
	return
i:
	goto x
}
func Fn9248(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, Y, i, j, s, b, k, t, Z, u, d, v, w, x, y, z int32
	var A, B, aa, C, D, l, E, F, G, H, I, n, ab, e, f, J int32
	var g, c, K, o, p, L, N, O, ac, P, Q, R, S, T, U, V int32
	var W, h, X, q int32
	var ad, ae float64
	_, _ = Y, ab
	r = l1 + l0
	if l1 < 2 {
		goto d
	}
	Y = 0
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = *(*float64)(unsafe.Add(a, _consts[155]))
	j = base.I32_trunc_sat_f64_u(ad)
	s = i + j
	b = l0 + 1
e:
	k = b << 3
	t = s + k
	Z = *(*int32)(unsafe.Add(a, uint32(t)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if b <= l0 {
		l = k
		goto a
	}
	d = k
	v = b + -1
f:
	w = s + d
	x = *(*int32)(unsafe.Add(a, uint32(w+-8)))
	if x <= u {
		l = d
		goto a
	}
	y = j + d
	z = 2147483647
	if uint32(y) < uint32(z) {
		goto g
	}
	A = z
h:
	B = i + A
	aa = *(*int32)(unsafe.Add(a, uint32(w+-4)))
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(B))) = x
	C = d + -8
	D = v + -1
	if l0 <= D {
		d = C
		v = D
		goto f
	}
	l = C
a:
	E = l + j
	F = 2147483647
	if uint32(E) < uint32(F) {
		goto i
	}
	G = F
j:
	H = i + G
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(H))) = u
	I = b + 1
	if I < b {
		goto k
	}
	n = I
l:
	if n < r {
		b = n
		goto e
	}
d:
	if l1 < 1 {
		q = l0
		goto m
	}
	ab = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = *(*float64)(unsafe.Add(a, _consts[155]))
	f = base.I32_trunc_sat_f64_u(ae)
	J = e + f
	g = e + (f + l0<<3)
	c = l0
	K = l0
n:
	o = c << 3
	p = *(*int32)(unsafe.Add(a, uint32(g+4)))
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if c <= l0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(J+o+-4)))
	if N+1 < L {
		goto b
	}
	if p <= N {
		h = c
		goto c
	}
	O = o + -8
	ac = *(*int32)(unsafe.Add(a, uint32(J+O)))
	P = O + f
	Q = 2147483647
	if uint32(P) < uint32(Q) {
		goto o
	}
	R = Q
p:
	S = e + R
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(S))) = ac
	h = c
c:
	X = K + 1
	if X < r {
		g = g + 8
		c = h
		K = X
		goto n
	}
	q = h
m:
	*(*int32)(unsafe.Add(a, _consts[156])) = q
	return q - l0
g:
	A = y
	goto h
i:
	G = E
	goto j
k:
	n = 2147483647
	goto l
b:
	T = o + f
	U = 2147483647
	if uint32(T) < uint32(U) {
		goto q
	}
	V = U
r:
	W = e + V
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(W))) = L
	h = c + 1
	goto c
o:
	R = P
	goto p
q:
	V = T
	goto r
}
func Fn9266(m *base.Module, l0 int32) {
	a := m.M
	var Q, e, f, x, b, y, z, c, R, S, T, U, V, W, X, A int32
	var i, q, j, Y, Z, aa, ab, ac, ad, ae, B, C, k, af, ag, ah int32
	var ai, aj, ak, al, D, E, l, am, an, ao, ap, aq, ar, as, F, r int32
	var g, s, n, t, o, u, at, G, au int32
	var H, d, I, p, av, aw, ax, J, ay, az, aA, aB, aC, aD, aE, aF float64
	var aG, h, v, K, w, L float64
	var N, O, P int64
	_, _, _, _, _, _, _, _, _ = S, V, Z, ac, ag, aj, an, aq, au
	Q = m.G0
	e = Q - 32
	m.G0 = e
	f = *(*int32)(unsafe.Add(a, _consts[157]))
	if 1 <= f {
		goto g
	}
	L = float64(0)
	G = 0
h:
	*(*int64)(unsafe.Add(a, _consts[158])) = 2
	au = 0
	*(*float64)(unsafe.Add(a, _consts[159])) = L
	*(*int32)(unsafe.Add(a, _consts[160])) = G
	P = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	m.G0 = e + 32
	return
g:
	x = 0
	H = float64(0)
	d = H
	b = x
	y = x
	I = H
i:
	z = y
	p = I
j:
	c = z
k:
	R = *(*int32)(unsafe.Add(a, _consts[157]))
	if R <= c {
		A = -1
		goto b
	}
	av = *(*float64)(unsafe.Add(a, _consts[161]))
	if base.F64_eq(av, float64(0)) != 0 {
		goto l
	}
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	aw = *(*float64)(unsafe.Add(a, _consts[162]))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(T+base.I32_trunc_sat_f64_u(aw)+c<<1)+4)))
	i = U
m:
	if i != 92 {
		goto n
	}
	q = c + 2
	if q < f {
		c = q
		goto k
	}
	w = d
	o = b
	u = q
c:
	if o < 32767 {
		L = w
		G = o
		goto h
	}
	N = 195
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = N
	O = 4672992587768922112
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = O
	*(*int64)(unsafe.Add(a, uint32(e))) = O
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = N
	Fn9243(m, u, e)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if base.F64_eq(p, float64(0)) != 0 {
		goto p
	}
	if i == 93 {
		goto q
	}
	J = p
r:
	K = J
s:
	t = c + 1
	if t < f {
		z = t
		p = K
		goto j
	}
	w = d
	o = b
	u = t
	goto c
b:
	i = A
	goto m
l:
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	ax = *(*float64)(unsafe.Add(a, _consts[162]))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W+base.I32_trunc_sat_f64_u(ax)+c)+4)))
	A = X
	goto b
p:
	if i == 91 {
		K = float64(1)
		goto s
	}
	if i != 40 {
		goto t
	}
	j = c + 1
	if f <= j {
		goto u
	}
	Y = *(*int32)(unsafe.Add(a, _consts[157]))
	if Y <= j {
		B = -1
		goto d
	}
	ay = *(*float64)(unsafe.Add(a, _consts[161]))
	if base.F64_eq(ay, float64(0)) != 0 {
		goto v
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	az = *(*float64)(unsafe.Add(a, _consts[162]))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(aa+base.I32_trunc_sat_f64_u(az)+j<<1)+4)))
	C = ab
w:
	if C == 63 {
		goto x
	}
u:
	h = d
	g = b + 1
a:
	v = h
	s = g
	n = j
y:
	if n < f {
		d = v
		b = s
		y = n
		I = p
		goto i
	}
	w = v
	o = s
	u = n
	goto c
q:
	J = float64(0)
	goto r
t:
	v = d
	s = b
	n = c + 1
	goto y
x:
	k = c + 2
	if f <= k {
		h = d
		g = b
		goto a
	}
	af = *(*int32)(unsafe.Add(a, _consts[157]))
	if af <= k {
		D = -1
		goto e
	}
	aB = *(*float64)(unsafe.Add(a, _consts[161]))
	if base.F64_eq(aB, float64(0)) != 0 {
		goto z
	}
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	aC = *(*float64)(unsafe.Add(a, _consts[162]))
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(ah+base.I32_trunc_sat_f64_u(aC)+k<<1)+4)))
	E = ai
A:
	if E != 60 {
		h = d
		g = b
		goto a
	}
	l = c + 3
	if f <= l {
		goto B
	}
	am = *(*int32)(unsafe.Add(a, _consts[157]))
	if am <= l {
		F = -1
		goto f
	}
	aE = *(*float64)(unsafe.Add(a, _consts[161]))
	if base.F64_eq(aE, float64(0)) != 0 {
		goto C
	}
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	aF = *(*float64)(unsafe.Add(a, _consts[162]))
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(ao+base.I32_trunc_sat_f64_u(aF)+l<<1)+4)))
	r = ap
D:
	if r == 33 {
		h = d
		g = b
		goto a
	}
	if r == 61 {
		h = d
		g = b
		goto a
	}
B:
	h = float64(1)
	g = b + 1
	goto a
d:
	C = B
	goto w
v:
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	aA = *(*float64)(unsafe.Add(a, _consts[162]))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad+base.I32_trunc_sat_f64_u(aA)+j)+4)))
	B = ae
	goto d
e:
	E = D
	goto A
z:
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	aD = *(*float64)(unsafe.Add(a, _consts[162]))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak+base.I32_trunc_sat_f64_u(aD)+k)+4)))
	D = al
	goto e
f:
	r = F
	goto D
C:
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	aG = *(*float64)(unsafe.Add(a, _consts[162]))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar+base.I32_trunc_sat_f64_u(aG)+l)+4)))
	F = as
	goto f
o:
	return
}
func Fn9308(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, U, b, V, c, d, e, t, u, f, k, v, W, w, x, y int32
	var z, g, X, l, n, A, o, B, C, D, h, p, Y, E, F, G int32
	var H, I, i, q, J, K, L, j, r, N, Z, O, P, Q, R, S int32
	var T, aa int32
	var ab float64
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if s == 6 {
		goto a
	}
	if s != 33 {
		goto b
	}
a:
	U = 0
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	V = int32(*(*uint8)(unsafe.Add(a, _consts[163])))
	c = Fn10049(m, V, 195)
	a = m.M
	d = b + c
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(c)
	e = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	if e < 1 {
		goto c
	}
	t = 2147483647
	if uint32(c) < uint32(t) {
		goto d
	}
	u = t
e:
	f = u
	k = b + 48700
	v = e
f:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*uint8)(unsafe.Add(a, uint32(b+f)+4)) = uint8(W)
	w = f + 1
	if w < f {
		goto g
	}
	x = w
h:
	y = v + -1
	if y != 0 {
		f = x
		k = k + 1
		v = y
		goto f
	}
c:
	z = 0
	if z < e {
		goto i
	}
	g = z
j:
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	ab = *(*float64)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(b+base.I32_trunc_sat_f64_u(ab))))
	l = *(*int32)(unsafe.Add(a, uint32(X<<2)+uint32(_consts[165])))
	n = *(*int32)(unsafe.Add(a, uint32(b+l)))
	if n < 1 {
		goto k
	}
	A = 2147483647
	if uint32(l) < uint32(A) {
		goto l
	}
	o = A
m:
	B = g + c
	C = 2147483647
	if uint32(B) < uint32(C) {
		goto n
	}
	D = C
o:
	h = D
	p = o
p:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b+4+p))))
	*(*uint8)(unsafe.Add(a, uint32(b+h)+4)) = uint8(Y)
	E = h + 1
	if E < h {
		goto q
	}
	F = E
r:
	G = p + 1
	if G < o+n {
		h = F
		p = G
		goto p
	}
k:
	H = n + g
	I = 0
	if I < H {
		goto s
	}
	i = I
t:
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	q = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	if q < 1 {
		goto u
	}
	J = i + c
	K = 2147483647
	if uint32(J) < uint32(K) {
		goto v
	}
	L = K
w:
	j = L
	r = b + 48716
	N = q
x:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*uint8)(unsafe.Add(a, uint32(b+j)+4)) = uint8(Z)
	O = j + 1
	if O < j {
		goto y
	}
	P = O
z:
	Q = N + -1
	if Q != 0 {
		j = P
		r = r + 1
		N = Q
		goto x
	}
u:
	R = q + i
	S = 0
	if S < R {
		goto A
	}
	T = S
B:
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	return
b:
	Fn10017(m, 42, 48632)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	u = c
	goto e
g:
	x = 2147483647
	goto h
i:
	g = e
	goto j
l:
	o = l
	goto m
n:
	D = B
	goto o
q:
	F = 2147483647
	goto r
s:
	i = H
	goto t
v:
	L = J
	goto w
y:
	P = 2147483647
	goto z
A:
	T = R
	goto B
C:
	return
}
func Fn9324(m *base.Module, l0 int32) int32 {
	b := m.M
	var e, q, a, r, s, g, t, u, v, d, w int32
	var h, i, x, y, c, j, k, z, l, n, A, o, p, B int64
	var f float64
	e = 0
	q = m.G0
	a = q - 176
	m.G0 = a
	r = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if r == e {
		d = e
		goto a
	}
	h = 4679475858082103296
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = h
	i = 195
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = i
	x = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = x
	y = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = i
	Fn9303(m, a+160, a+112, a+96, 242034767)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	c = *(*int64)(unsafe.Add(b, uint32(a)+168))
	g = base.I32_wrap_i64(c)
	if g == 0 {
		d = e
		goto a
	}
	if g&-129 != 67 {
		goto c
	}
	f = *(*float64)(unsafe.Add(b, uint32(a)+160))
	*(*float64)(unsafe.Add(b, uint32(a)+144)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	j = 4679477507349544960
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = j
	k = 195
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = j
	z = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = z
	t = Fn10130(m, a+80, a+64)
	b = m.M
	if t != 0 {
		d = e
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+144)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	l = 4679478606861172736
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = l
	n = 195
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = l
	A = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = A
	u = Fn10130(m, a+48, a+32)
	b = m.M
	if u == 0 {
		goto d
	}
	d = 1
a:
	m.G0 = a + 176
	return d
c:
	Fn10017(m, 42, 69048)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
d:
	*(*float64)(unsafe.Add(b, uint32(a)+144)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	o = 4679479706372800512
	*(*int64)(unsafe.Add(b, uint32(a))) = o
	p = 195
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = o
	B = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = B
	v = Fn10130(m, a+16, a)
	b = m.M
	if v == 0 {
		goto c
	}
	d = 2
	goto a
}
func Fn9343(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, t, u, e, f, g, v, w, h, i, x, y, j, k, z, A int64
	var l, n int64
	var B, b, o, p, q, c, C, D, E, F, G, H int32
	var I, r, s float64
	d = 0
	B = m.G0
	b = B - 192
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	I = *(*float64)(unsafe.Add(a, uint32(l1)))
	p = base.I32_trunc_sat_f64_u(I)
	q = *(*int32)(unsafe.Add(a, uint32(o+p)))
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	c = Fn9209(m, b+96)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if c == -1 {
		goto d
	}
	if c < q {
		goto e
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
a:
	m.G0 = b + 192
	return
d:
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(j) != 195 {
		goto c
	}
	s = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = s
	G = *(*int32)(unsafe.Add(a, uint32(o+base.I32_trunc_sat_f64_u(s))))
	if G != 6 {
		goto c
	}
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	z = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	l = 4644900065679245312
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = l
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	H = Fn10130(m, b+16, b)
	a = m.M
	if H == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(q)
	goto a
b:
	return
e:
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(p)
	r = base.F64_convert_i32_s(c)
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if D != 195 {
		goto f
	}
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = r
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	v = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	w = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	Fn9060(m, l0, b+48, b+32)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	goto a
f:
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = r
	h = 67
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	i = 1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	y = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	Fn9060(m, l0, b+80, b+64)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto a
c:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	goto a
}
func Fn9395(m *base.Module) int32 {
	a := m.M
	var s, b, e, t, u, v, c, d, f, g, h, w, x, y, z, A int32
	var B, i int32
	var j, k, l, n, o, C, p, D, E, F, q, r, G, H, I, J int64
	s = m.G0
	b = s - 224
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, _consts[167]))
	if e != 0 {
		i = e
		goto b
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	v = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	c = Fn10049(m, v, 7)
	a = m.M
	d = u + c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(d))) = 281474976907264
	f = c + 16
	g = 2147483647
	if uint32(f) < uint32(g) {
		goto c
	}
	h = g
d:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, _consts[167])) = c
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(c)
	j = 4662589008746905600
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = j
	k = 4680894228081934336
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = k
	l = 7
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	o = 6
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	C = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	Fn9338(m, b+160, b+112, b+96, b+80, 10)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn9357(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(x)
	p = 7
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	D = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	Fn9306(m, b+160, b+64, b+48)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	q = 4679342817175142400
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = q
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = r
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	G = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	I = *(*int64)(unsafe.Add(a, _consts[169]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, _consts[170]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	Fn9338(m, b+160, b+32, b+16, b, 2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[167]))
	i = B
b:
	m.G0 = b + 224
	return i
c:
	h = f
	goto d
a:
	return 0
}
func Fn9396(m *base.Module) int32 {
	a := m.M
	var o, b, e, p, q, r, c, d, f, g, h, s, t, u, v, w int32
	var x, y, z, i int32
	var j, A, B, C, D, E, k, l, F, G, H, I, n, J, K, L int64
	o = m.G0
	b = o - 224
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, _consts[171]))
	if e != 0 {
		i = e
		goto b
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	r = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	c = Fn10049(m, r, 7)
	a = m.M
	d = q + c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(d))) = 281474976907264
	f = c + 16
	g = 2147483647
	if uint32(f) < uint32(g) {
		goto c
	}
	h = g
d:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, _consts[171])) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 4645322278144311296
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(c)
	s = Fn9397(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(s)
	j = 7
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	A = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = E
	Fn9338(m, b+160, b+112, b+96, b+80, 2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	k = 4679447820535595008
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	F = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int64)(unsafe.Add(a, _consts[169]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	I = *(*int64)(unsafe.Add(a, _consts[170]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	Fn9338(m, b+160, b+64, b+48, b+32, 2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = Fn9355(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(w)
	n = 7
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	J = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	Fn9306(m, b+160, b+16, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[171]))
	i = z
b:
	m.G0 = b + 224
	return i
c:
	h = f
	goto d
a:
	return 0
}
func Fn9399(m *base.Module) int32 {
	a := m.M
	var s, b, e, t, u, v, c, d, f, g, h, w, x, y, z, A int32
	var B, i int32
	var j, k, l, n, o, C, p, D, E, F, q, r, G, H, I, J int64
	s = m.G0
	b = s - 224
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, _consts[172]))
	if e != 0 {
		i = e
		goto b
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	v = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	c = Fn10049(m, v, 7)
	a = m.M
	d = u + c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(d))) = 281474976907264
	f = c + 16
	g = 2147483647
	if uint32(f) < uint32(g) {
		goto c
	}
	h = g
d:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, _consts[172])) = c
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(c)
	j = 4662589008746905600
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = j
	k = 4680905223198212096
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = k
	l = 7
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	o = 6
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	C = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	Fn9338(m, b+160, b+112, b+96, b+80, 10)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn9357(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(x)
	p = 7
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	D = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	Fn9306(m, b+160, b+64, b+48)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	q = 4679344466442584064
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = q
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = r
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	G = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	I = *(*int64)(unsafe.Add(a, _consts[169]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, _consts[170]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	Fn9338(m, b+160, b+32, b+16, b, 2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[172]))
	i = B
b:
	m.G0 = b + 224
	return i
c:
	h = f
	goto d
a:
	return 0
}
func Fn9400(m *base.Module) int32 {
	a := m.M
	var s, b, e, t, u, v, c, d, f, g, h, w, x, y, z, A int32
	var B, i int32
	var j, k, l, n, o, C, p, D, E, F, q, r, G, H, I, J int64
	s = m.G0
	b = s - 224
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, _consts[173]))
	if e != 0 {
		i = e
		goto b
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	v = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	c = Fn10049(m, v, 7)
	a = m.M
	d = u + c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(d))) = 281474976907264
	f = c + 16
	g = 2147483647
	if uint32(f) < uint32(g) {
		goto c
	}
	h = g
d:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, _consts[173])) = c
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(c)
	j = 4662589008746905600
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = j
	k = 4680906322709839872
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = k
	l = 7
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	o = 6
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	C = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	Fn9338(m, b+160, b+112, b+96, b+80, 10)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn9357(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(x)
	p = 7
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	D = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	Fn9306(m, b+160, b+64, b+48)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	q = 4679345565954211840
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = q
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = r
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	G = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	I = *(*int64)(unsafe.Add(a, _consts[169]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, _consts[170]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	Fn9338(m, b+160, b+32, b+16, b, 2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[173]))
	i = B
b:
	m.G0 = b + 224
	return i
c:
	h = f
	goto d
a:
	return 0
}
func Fn9401(m *base.Module) int32 {
	a := m.M
	var s, b, e, t, u, v, c, d, f, g, h, w, x, y, z, A int32
	var B, i int32
	var j, k, l, n, o, C, p, D, E, F, q, r, G, H, I, J int64
	s = m.G0
	b = s - 224
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, _consts[174]))
	if e != 0 {
		i = e
		goto b
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	v = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	c = Fn10049(m, v, 7)
	a = m.M
	d = u + c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(d))) = 281474976907264
	f = c + 16
	g = 2147483647
	if uint32(f) < uint32(g) {
		goto c
	}
	h = g
d:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, _consts[174])) = c
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(c)
	j = 4662589008746905600
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = j
	k = 4680907422221467648
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = k
	l = 7
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	o = 6
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	C = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	Fn9338(m, b+160, b+112, b+96, b+80, 10)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn9357(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(x)
	p = 7
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	D = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	Fn9306(m, b+160, b+64, b+48)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	q = 4679446171268153344
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = q
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = r
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	G = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	I = *(*int64)(unsafe.Add(a, _consts[169]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, _consts[170]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	Fn9338(m, b+160, b+32, b+16, b, 2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[174]))
	i = B
b:
	m.G0 = b + 224
	return i
c:
	h = f
	goto d
a:
	return 0
}
func Fn9439(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, f, h, i, c, o, p, g, q, r int32
	var s, t, d, j, k, l float64
	var u, v, w, x, e, y, z, A, B, C, D, E, F, G int64
	n = m.G0
	b = n - 80
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = f & -129
	if h == 67 {
		goto a
	}
	if f < 6 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(l1)))
	i = 0
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(s) != i) == i {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c&-129 == 67 {
		goto a
	}
	if c < 6 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(c == 7)&base.B2i32(base.I32_trunc_sat_f64_u(t) == 0) != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	w = *(*int64)(unsafe.Add(a, _consts[175]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	x = *(*int64)(unsafe.Add(a, _consts[176]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	Fn8791(m, b+64, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	d = *(*float64)(unsafe.Add(a, uint32(b)+64))
	e = *(*int64)(unsafe.Add(a, uint32(b)+72))
	if base.I32_wrap_i64(e) != 0 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(d) == 0 {
		goto f
	}
e:
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	if 1 < uint64(e+-1) {
		goto g
	}
	j = float64(0)
	g = base.F64_gt(d, j) | base.F64_lt(d, j)
d:
	l = base.F64_convert_i32_s(g)
h:
	if base.F64_ne(l, float64(0)) != 0 {
		goto i
	}
a:
	if h != 67 {
		goto j
	}
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
c:
	m.G0 = b + 80
	return
i:
	Fn10017(m, 42, 46216)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
f:
	if c == 9 {
		goto k
	}
	k = float64(0)
l:
	l = k
	goto h
g:
	if base.B2i32(e == 0) != 0 {
		g = 0
		goto d
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	p = Fn10003(m, b+16)
	a = m.M
	g = p
	goto d
k:
	k = float64(1)
	goto l
j:
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if C&4294967167 == 67 {
		D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
		E = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = E
		goto c
	}
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	Fn9072(m, l0, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn9499(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, b, l, O, P, Q, u, v, g, w, x, y, R, c, e, S int32
	var T, U, n, V, z, o, h, W, X, A, Y, Z, aa, ab, B, C int32
	var p, i, ac, ad, ae, D, af, d, f, ag, ah, ai, q, aj, E, r int32
	var j, ak, al, F, am, an, ao, ap, k, G, H, s, t, I, aq, J int32
	var ar int32
	var as, at float64
	var au, av, aw, ax, ay, az, aA, aB, aC, K, aD, aE, aF, aG, L, aH int64
	var aI, aJ, aK int64
	_, _, _, _, _, _ = T, Y, ab, ah, am, ap
	N = m.G0
	b = N - 48
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l == 7 {
		goto j
	}
	if l == 67 {
		goto a
	}
	if l != 0 {
		goto d
	}
	Fn10017(m, 42, 20272)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn10017(m, 42, 20272)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aK
	Fn9461(m, l0, b, 0)
	a = m.M
	m.G0 = b + 48
	return
d:
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if au&4294967167 != 67 {
		goto l
	}
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aw
m:
	az = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aA
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Q != 195 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	at = *(*float64)(unsafe.Add(a, uint32(l1)))
	v = u + base.I32_trunc_sat_f64_u(at)
	g = *(*int32)(unsafe.Add(a, uint32(v)))
	w = g << 1
	x = w + 6
	if uint32(x) < 8193 {
		goto n
	}
	y = 67
	R = m.G0
	c = R - 32
	m.G0 = c
	e = x
e:
	S = *(*int32)(unsafe.Add(a, _consts[177]))
	if S != 0 {
		goto o
	}
	Fn10023(m)
	a = m.M
	goto e
j:
	as = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(as) == 0 {
		goto k
	}
	goto d
b:
	return
l:
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ay
	Fn9072(m, b+32, b+16)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	goto m
c:
	G = u + k
	*(*int32)(unsafe.Add(a, uint32(G))) = g
	if g == 0 {
		goto p
	}
	H = 4
	s = G + H
	t = v + H
	I = g
q:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(aq)
	J = I + -1
	if J != 0 {
		s = s + 2
		t = t + 1
		I = J
		goto q
	}
p:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_u(k)
	goto a
n:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(w+13)>>3))+uint32(_consts[178]))))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[179]))))
	p = B * 12
	i = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[180])))
	ac = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[181])))
	if uint32(ac) <= uint32(i) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[180]))) = i + C
	ad = *(*int32)(unsafe.Add(a, _consts[182]))
	ae = 67
	*(*uint8)(unsafe.Add(a, uint32(ad+int32(uint32(i)>>4)))) = uint8(ae)
	k = i
	goto c
s:
	k = A
	goto c
t:
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[183]))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = Z
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	aE = *(*int64)(unsafe.Add(a, _consts[184]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(aE) >> 20)
	aa = *(*int32)(unsafe.Add(a, _consts[185]))
	ab = Fn9991(m, aa, 33555012, c)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = c + 32
	goto s
u:
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[180]))) = h + z
	X = *(*int32)(unsafe.Add(a, _consts[182]))
	*(*uint8)(unsafe.Add(a, uint32(X+int32(uint32(h)>>4)))) = uint8(y)
	A = h
	goto f
o:
	T = 0
	aB = *(*int64)(unsafe.Add(a, _consts[186]))
	aC = *(*int64)(unsafe.Add(a, _consts[187]))
	K = aB + aC
	aD = Fn10050(m)
	a = m.M
	if K < aD {
		goto v
	}
	*(*int64)(unsafe.Add(a, _consts[186])) = 0
	Fn10051(m, K)
	a = m.M
v:
	if !(uint32(e) < 8193) {
		U = Fn10052(m, e, y)
		a = m.M
		A = U
		goto f
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e+7)>>3))+uint32(_consts[178]))))
	V = Fn10048(m, n)
	a = m.M
	if V == 0 {
		goto t
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[179]))))
	o = n * 12
	h = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[180])))
	W = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[181])))
	if uint32(W) <= uint32(h) {
		e = z
		goto e
	}
	goto u
r:
	D = 67
	af = m.G0
	d = af - 32
	m.G0 = d
	f = C
g:
	ag = *(*int32)(unsafe.Add(a, _consts[177]))
	if ag != 0 {
		goto w
	}
	Fn10023(m)
	a = m.M
	goto g
x:
	k = F
	goto c
y:
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[183]))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = an
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	aI = *(*int64)(unsafe.Add(a, _consts[184]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(aI) >> 20)
	ao = *(*int32)(unsafe.Add(a, _consts[185]))
	ap = Fn9991(m, ao, 33555012, d)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = d + 32
	goto x
i:
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[180]))) = j + E
	al = *(*int32)(unsafe.Add(a, _consts[182]))
	*(*uint8)(unsafe.Add(a, uint32(al+int32(uint32(j)>>4)))) = uint8(D)
	F = j
	goto h
w:
	ah = 0
	aF = *(*int64)(unsafe.Add(a, _consts[186]))
	aG = *(*int64)(unsafe.Add(a, _consts[187]))
	L = aF + aG
	aH = Fn10050(m)
	a = m.M
	if L < aH {
		goto z
	}
	*(*int64)(unsafe.Add(a, _consts[186])) = 0
	Fn10051(m, L)
	a = m.M
z:
	if !(uint32(f) < 8193) {
		ai = Fn10052(m, f, D)
		a = m.M
		F = ai
		goto h
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+7)>>3))+uint32(_consts[178]))))
	aj = Fn10048(m, q)
	a = m.M
	if aj == 0 {
		goto y
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[179]))))
	r = q * 12
	j = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[180])))
	ak = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[181])))
	if uint32(ak) <= uint32(j) {
		f = E
		goto g
	}
	goto i
	goto i
}
func Fn9500(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, b, l, O, P, Q, u, v, g, w, x, y, R, c, e, S int32
	var T, U, n, V, z, o, h, W, X, A, Y, Z, aa, ab, B, C int32
	var p, i, ac, ad, ae, D, af, d, f, ag, ah, ai, q, aj, E, r int32
	var j, ak, al, F, am, an, ao, ap, k, G, H, s, t, I, aq, J int32
	var ar int32
	var as, at float64
	var au, av, aw, ax, ay, az, aA, aB, aC, K, aD, aE, aF, aG, L, aH int64
	var aI, aJ, aK int64
	_, _, _, _, _, _ = T, Y, ab, ah, am, ap
	N = m.G0
	b = N - 48
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l == 7 {
		goto j
	}
	if l == 67 {
		goto a
	}
	if l != 0 {
		goto d
	}
	Fn10017(m, 42, 50152)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn10017(m, 42, 50152)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aK
	Fn9461(m, l0, b, 1)
	a = m.M
	m.G0 = b + 48
	return
d:
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if au&4294967167 != 67 {
		goto l
	}
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aw
m:
	az = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aA
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Q != 195 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	at = *(*float64)(unsafe.Add(a, uint32(l1)))
	v = u + base.I32_trunc_sat_f64_u(at)
	g = *(*int32)(unsafe.Add(a, uint32(v)))
	w = g << 1
	x = w + 6
	if uint32(x) < 8193 {
		goto n
	}
	y = 67
	R = m.G0
	c = R - 32
	m.G0 = c
	e = x
e:
	S = *(*int32)(unsafe.Add(a, _consts[177]))
	if S != 0 {
		goto o
	}
	Fn10023(m)
	a = m.M
	goto e
j:
	as = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(as) == 0 {
		goto k
	}
	goto d
b:
	return
l:
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ay
	Fn9072(m, b+32, b+16)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	goto m
c:
	G = u + k
	*(*int32)(unsafe.Add(a, uint32(G))) = g
	if g == 0 {
		goto p
	}
	H = 4
	s = G + H
	t = v + H
	I = g
q:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(aq)
	J = I + -1
	if J != 0 {
		s = s + 2
		t = t + 1
		I = J
		goto q
	}
p:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_u(k)
	goto a
n:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(w+13)>>3))+uint32(_consts[178]))))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[179]))))
	p = B * 12
	i = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[180])))
	ac = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[181])))
	if uint32(ac) <= uint32(i) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[180]))) = i + C
	ad = *(*int32)(unsafe.Add(a, _consts[182]))
	ae = 67
	*(*uint8)(unsafe.Add(a, uint32(ad+int32(uint32(i)>>4)))) = uint8(ae)
	k = i
	goto c
s:
	k = A
	goto c
t:
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[183]))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = Z
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	aE = *(*int64)(unsafe.Add(a, _consts[184]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(aE) >> 20)
	aa = *(*int32)(unsafe.Add(a, _consts[185]))
	ab = Fn9991(m, aa, 33555012, c)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = c + 32
	goto s
u:
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[180]))) = h + z
	X = *(*int32)(unsafe.Add(a, _consts[182]))
	*(*uint8)(unsafe.Add(a, uint32(X+int32(uint32(h)>>4)))) = uint8(y)
	A = h
	goto f
o:
	T = 0
	aB = *(*int64)(unsafe.Add(a, _consts[186]))
	aC = *(*int64)(unsafe.Add(a, _consts[187]))
	K = aB + aC
	aD = Fn10050(m)
	a = m.M
	if K < aD {
		goto v
	}
	*(*int64)(unsafe.Add(a, _consts[186])) = 0
	Fn10051(m, K)
	a = m.M
v:
	if !(uint32(e) < 8193) {
		U = Fn10052(m, e, y)
		a = m.M
		A = U
		goto f
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e+7)>>3))+uint32(_consts[178]))))
	V = Fn10048(m, n)
	a = m.M
	if V == 0 {
		goto t
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[179]))))
	o = n * 12
	h = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[180])))
	W = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[181])))
	if uint32(W) <= uint32(h) {
		e = z
		goto e
	}
	goto u
r:
	D = 67
	af = m.G0
	d = af - 32
	m.G0 = d
	f = C
g:
	ag = *(*int32)(unsafe.Add(a, _consts[177]))
	if ag != 0 {
		goto w
	}
	Fn10023(m)
	a = m.M
	goto g
x:
	k = F
	goto c
y:
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[183]))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = an
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	aI = *(*int64)(unsafe.Add(a, _consts[184]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(aI) >> 20)
	ao = *(*int32)(unsafe.Add(a, _consts[185]))
	ap = Fn9991(m, ao, 33555012, d)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = d + 32
	goto x
i:
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[180]))) = j + E
	al = *(*int32)(unsafe.Add(a, _consts[182]))
	*(*uint8)(unsafe.Add(a, uint32(al+int32(uint32(j)>>4)))) = uint8(D)
	F = j
	goto h
w:
	ah = 0
	aF = *(*int64)(unsafe.Add(a, _consts[186]))
	aG = *(*int64)(unsafe.Add(a, _consts[187]))
	L = aF + aG
	aH = Fn10050(m)
	a = m.M
	if L < aH {
		goto z
	}
	*(*int64)(unsafe.Add(a, _consts[186])) = 0
	Fn10051(m, L)
	a = m.M
z:
	if !(uint32(f) < 8193) {
		ai = Fn10052(m, f, D)
		a = m.M
		F = ai
		goto h
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+7)>>3))+uint32(_consts[178]))))
	aj = Fn10048(m, q)
	a = m.M
	if aj == 0 {
		goto y
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[179]))))
	r = q * 12
	j = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[180])))
	ak = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[181])))
	if uint32(ak) <= uint32(j) {
		f = E
		goto g
	}
	goto i
	goto i
}
func Fn9637(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c float64
	b = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_lt(b, float64(31)) == 0 {
		c = *(*float64)(unsafe.Add(a, uint32(l2)))
		if base.F64_lt(b, base.F64_add(c, float64(59))) == 0 {
			if base.F64_lt(b, base.F64_add(c, float64(90))) == 0 {
				if base.F64_lt(b, base.F64_add(c, float64(120))) == 0 {
					if base.F64_lt(b, base.F64_add(c, float64(151))) == 0 {
						if base.F64_lt(b, base.F64_add(c, float64(181))) == 0 {
							if base.F64_lt(b, base.F64_add(c, float64(212))) == 0 {
								if base.F64_lt(b, base.F64_add(c, float64(243))) == 0 {
									if base.F64_lt(b, base.F64_add(c, float64(273))) == 0 {
										if base.F64_lt(b, base.F64_add(c, float64(304))) == 0 {
											if base.F64_lt(b, base.F64_add(c, float64(334))) == 0 {
												*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
												*(*int64)(unsafe.Add(a, uint32(l0))) = 4622382067542392832
												return
											}
											*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
											*(*int64)(unsafe.Add(a, uint32(l0))) = 4621819117588971520
											return
										}
										*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
										*(*int64)(unsafe.Add(a, uint32(l0))) = 4621256167635550208
										return
									}
									*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
									*(*int64)(unsafe.Add(a, uint32(l0))) = 4620693217682128896
									return
								}
								*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
								*(*int64)(unsafe.Add(a, uint32(l0))) = 4619567317775286272
								return
							}
							*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
							*(*int64)(unsafe.Add(a, uint32(l0))) = 4618441417868443648
							return
						}
						*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
						*(*int64)(unsafe.Add(a, uint32(l0))) = 4617315517961601024
						return
					}
					*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
					*(*int64)(unsafe.Add(a, uint32(l0))) = 4616189618054758400
					return
				}
				*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
				*(*int64)(unsafe.Add(a, uint32(l0))) = 4613937818241073152
				return
			}
			*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
			*(*int64)(unsafe.Add(a, uint32(l0))) = 4611686018427387904
			return
		}
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
		return
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	return
}
func Fn9735(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, c, o, p, q int32
	var e, f, r, s, t, g, d, u, h, v, w, x, y, z, A, B int64
	var C, D int64
	var E, i, F, G float64
	j = m.G0
	b = j - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(k-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 37
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	c = n + l1
	E = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = E
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	r = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	Fn9878(m, b+176, b+112, b+96)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+176))
	g = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if base.I32_wrap_i64(g) != 0 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(i) == 0 {
		goto e
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
c:
	m.G0 = b + 2256
	return
a:
	return
e:
	F = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = F
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	u = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = u
	G = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = G
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	Fn9870(m, b+144, b+80, b+64, b+48)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	C = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	Fn9873(m, l0, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn10058(m *base.Module, l0 int32) int32 {
	a := m.M
	var G, r, s, H, g, I, J, K, L, N, h, O, t, P, Q, e int32
	var R, S, u, v, d, T, U, w, i, V, j, W, X, Y, Z, aa int32
	var k, x, c, y, f, b, ab, z, ac, ad, l, ae, af, ag, ah, ai int32
	var n, A, o int32
	var aj, p, ak, B, al, q, am, C, D, E, F int64
	_ = ab
	if l0 < 1 {
		goto c
	}
	G = 0
	r = *(*int32)(unsafe.Add(a, _consts[188]))
	s = int32(uint32(l0) >> 5)
	aj = *(*int64)(unsafe.Add(a, uint32(r+s&67108608+s&224)))
	if int64(uint64(aj)>>(uint(base.I64_extend_i32_u(int32(uint32(l0)>>4)))%64))&1 == 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, _consts[189]))
	g = int32(uint32(l0) >> 13)
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H+g))))
	switch I + -1 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		h = G
	}
d:
	p = base.I64_extend_i32_u(h)
k:
	if p < 16 {
		goto c
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	e = Q + l0
	R = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	if R != 0 {
		goto l
	}
	S = 0
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	v = u + l0
	d = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if d < 1 {
		c = S
		goto a
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[188]))
	w = int32(uint32(d) >> 5)
	ak = *(*int64)(unsafe.Add(a, uint32(U+w&67108608+w&224)))
	if int64(uint64(ak)>>(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&1 == 0 {
		c = T
		goto a
	}
	i = 0
	V = *(*int32)(unsafe.Add(a, _consts[189]))
	j = int32(uint32(d) >> 13)
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V+j))))
	switch W + -1 {
	case 0:
		goto m
	case 1:
		goto n
	default:
		c = i
	}
a:
	return c
c:
	return 0
b:
	return o
h:
	O = 0
	t = *(*int32)(unsafe.Add(a, _consts[177]))
	if uint32(t) <= uint32(l0) {
		o = O
		goto b
	}
	p = base.I64_extend_i32_u(t) - base.I64_extend_i32_u(l0)
	goto k
j:
	L = *(*int32)(unsafe.Add(a, _consts[190]))
	N = *(*int32)(unsafe.Add(a, uint32(L+g*12)+8))
	h = N << 13
	goto d
i:
	J = *(*int32)(unsafe.Add(a, _consts[190]))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(J+g*12))))
	h = K
	goto d
l:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	f = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	if uint32(f) < uint32(y) {
		o = P
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if b != 0 {
		goto o
	}
	return base.B2i32(y == 0)
e:
	if uint32(k) < 80 {
		c = i
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(u+d)+19)))
	if x&224 != 160 {
		c = i
		goto a
	}
	B = base.I64_extend_i32_u(x & 31)
	al = int64(*(*uint32)(unsafe.Add(a, uint32(v))))
	c = base.B2i32(uint64(al) <= uint64(int64(1)<<(uint(B)%64))) & base.B2i32(uint64(int64(20)<<(uint(B)%64)) <= uint64(base.I64_extend_i32_u(k)))
	goto a
n:
	Z = *(*int32)(unsafe.Add(a, _consts[190]))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+j*12)+8))
	k = aa << 13
	goto e
m:
	X = *(*int32)(unsafe.Add(a, _consts[190]))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(X+j*12))))
	k = Y
	goto e
o:
	if uint32(f) < 9 {
		goto p
	}
	q = base.I64_extend_i32_u(f) * 9
q:
	if b != l0+16 {
		goto r
	}
	return base.B2i32(uint64(q+16) <= uint64(p))
p:
	q = base.I64_extend_i32_u(f<<3+8) & 65528
	goto q
r:
	ab = base.B2i32(b < 1)
	if b < 1 {
		goto f
	}
	z = int32(uint32(b) >> 5)
	am = *(*int64)(unsafe.Add(a, uint32(r+z&67108608+z&224)))
	if int64(uint64(am)>>(uint(base.I64_extend_i32_u(int32(uint32(b)>>4)))%64))&1 == 0 {
		goto f
	}
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[189]))
	l = int32(uint32(b) >> 13)
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad+l))))
	switch ae + -1 {
	case 0:
		goto s
	case 1:
		goto t
	default:
		n = ac
	}
g:
	F = base.I64_extend_i32_u(n)
u:
	o = base.B2i32(q <= F)
	goto b
f:
	C = -1
	A = *(*int32)(unsafe.Add(a, _consts[177]))
	if uint32(A) <= uint32(b) {
		goto v
	}
	D = base.I64_extend_i32_u(A) - base.I64_extend_i32_s(b)
w:
	if b < 1 {
		goto x
	}
	E = D
y:
	F = E
	goto u
t:
	ah = *(*int32)(unsafe.Add(a, _consts[190]))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+l*12)+8))
	n = ai << 13
	goto g
s:
	af = *(*int32)(unsafe.Add(a, _consts[190]))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(af+l*12))))
	n = ag
	goto g
v:
	D = C
	goto w
x:
	E = C
	goto y
}
func Fn10127(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Y, r, c, C, s, Z, t, aa, b, D, j, E, ab, f, h, ac int32
	var ad, ae, u, af, k, v, d, ag, ah, ai, F, G, H, aj, ak, l int32
	var al, am, an, ao, I, J, w, n, ap, aq, ar, g, i, as, at, au int32
	var x, av, o, y, e, aw, ax, ay, K, L, N, az, aA, p, aB, aC int32
	var aD, aE, q, aF, z, O, aG, aH, aI, aJ, P, Q, aK, R, S, aL int32
	var aM, aN, T, aO, aP, A, aQ, aR, aS, B, aT, aU, U, aV, aW, aX int32
	var aY, aZ int32
	var a0 float64
	var a1, a2, V, a3, a4, a5, a6, W, a7, a8, a9, ba, X int64
	_, _, _, _, _, _ = ad, al, ao, at, aB, aE
	Y = m.G0
	r = Y - 16
	m.G0 = r
	a0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = base.I32_trunc_sat_f64_u(a0)
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = c
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	s = C + c
	Z = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = *(*int32)(unsafe.Add(a, uint32(C+Z)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if aa != 0 {
		goto a
	}
	if t != 0 {
		goto i
	}
	b = 195
j:
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	j = D << (uint(t) % 32)
	E = int32(int64(j) + int64(int32(4)))
	if uint32(E) < 8193 {
		goto k
	}
	ab = m.G0
	f = ab - 32
	m.G0 = f
	h = E
f:
	ac = *(*int32)(unsafe.Add(a, _consts[177]))
	if ac != 0 {
		goto l
	}
	Fn10023(m)
	a = m.M
	goto f
a:
	if t != 0 {
		goto m
	}
	X = 195
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	aY = *(*int32)(unsafe.Add(a, _consts[0]))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY+c)+8))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(aZ)
	m.G0 = r + 16
	return
i:
	b = 67
	goto j
d:
	aF = 0
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	O = z + q
	*(*int32)(unsafe.Add(a, uint32(O))) = D
	if j == aF {
		goto o
	}
	aG = *(*int32)(unsafe.Add(a, uint32(z+c)+4))
	base.MemoryCopy(m, O+4, z+aG+12, j)
o:
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aI+c)+8)) = q
	if c == aH {
		goto a
	}
	aJ = 0
	P = *(*int32)(unsafe.Add(a, _consts[177]))
	if P == aJ {
		goto a
	}
	Q = int32(uint32(c) >> 4)
	if uint32(c) < uint32(P) {
		goto p
	}
	aK = *(*int32)(unsafe.Add(a, _consts[188]))
	R = int32(uint32(c) >> 5)
	S = aK + R&134217472 + R&224
	a9 = *(*int64)(unsafe.Add(a, uint32(S)))
	ba = *(*int64)(unsafe.Add(a, uint32(S)+16))
	if a9&(int64(1)<<(uint(base.I64_extend_i32_u(Q))%64))&(ba^-1) == 0 {
		goto q
	}
p:
	aL = *(*int32)(unsafe.Add(a, _consts[191]))
	aM = 1
	*(*uint8)(unsafe.Add(a, uint32(aL+int32(uint32(c)>>9)))) = uint8(aM)
q:
	aN = *(*int32)(unsafe.Add(a, _consts[182]))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(aN+Q))))
	if T == 58 {
		goto a
	}
	if T == 246 {
		goto a
	}
	aO = 58
	aP = *(*int32)(unsafe.Add(a, _consts[189]))
	A = int32(uint32(c) >> 13)
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aP+A))))
	switch aQ + -1 {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
e:
	goto a
k:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(j)+int64(int32(11))))>>3))+uint32(_consts[178]))))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(I<<1)+uint32(_consts[179]))))
	w = I * 12
	n = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[180])))
	ap = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[181])))
	if uint32(ap) <= uint32(n) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[180]))) = n + J
	aq = *(*int32)(unsafe.Add(a, _consts[182]))
	*(*uint8)(unsafe.Add(a, uint32(aq+int32(uint32(n)>>4)))) = uint8(b)
	q = n
	goto d
u:
	q = l
	goto d
v:
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[183]))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = am
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	a4 = *(*int64)(unsafe.Add(a, _consts[184]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(a4) >> 20)
	an = *(*int32)(unsafe.Add(a, _consts[185]))
	ao = Fn9991(m, an, 33555012, f)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = f + 32
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[180]))) = d + k
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[182]))
	if b == 250 {
		goto x
	}
	F = ah
y:
	if uint32(b) < 196 {
		goto z
	}
	G = F
A:
	if b != 0 {
		goto B
	}
	H = -2
C:
	*(*uint8)(unsafe.Add(a, uint32(ai+int32(uint32(d)>>4)))) = uint8(H)
	if b != 0 {
		l = d
		goto b
	}
	if k == 0 {
		l = d
		goto b
	}
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, ak+d, aj, k)
	l = d
	goto b
l:
	ad = 0
	a1 = *(*int64)(unsafe.Add(a, _consts[186]))
	a2 = *(*int64)(unsafe.Add(a, _consts[187]))
	V = a1 + a2
	a3 = Fn10050(m)
	a = m.M
	if V < a3 {
		goto D
	}
	*(*int64)(unsafe.Add(a, _consts[186])) = 0
	Fn10051(m, V)
	a = m.M
D:
	if !(uint32(h) < 8193) {
		ae = Fn10052(m, h, b)
		a = m.M
		l = ae
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+7)>>3))+uint32(_consts[178]))))
	af = Fn10048(m, u)
	a = m.M
	if af == 0 {
		goto v
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[179]))))
	v = u * 12
	d = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[180])))
	ag = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[181])))
	if uint32(ag) <= uint32(d) {
		h = k
		goto f
	}
	goto w
x:
	F = b
	goto y
z:
	G = b
	goto A
B:
	H = G
	goto C
t:
	ar = m.G0
	g = ar - 32
	m.G0 = g
	i = J
g:
	as = *(*int32)(unsafe.Add(a, _consts[177]))
	if as != 0 {
		goto E
	}
	Fn10023(m)
	a = m.M
	goto g
F:
	q = p
	goto d
G:
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[183]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = aC
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	a8 = *(*int64)(unsafe.Add(a, _consts[184]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(a8) >> 20)
	aD = *(*int32)(unsafe.Add(a, _consts[185]))
	aE = Fn9991(m, aD, 33555012, g)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = g + 32
	goto F
H:
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[180]))) = e + o
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[182]))
	if b == 250 {
		goto I
	}
	K = ax
J:
	if uint32(b) < 196 {
		goto K
	}
	L = K
L:
	if b != 0 {
		goto M
	}
	N = -2
N:
	*(*uint8)(unsafe.Add(a, uint32(ay+int32(uint32(e)>>4)))) = uint8(N)
	if b != 0 {
		p = e
		goto c
	}
	if o == 0 {
		p = e
		goto c
	}
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, aA+e, az, o)
	p = e
	goto c
E:
	at = 0
	a5 = *(*int64)(unsafe.Add(a, _consts[186]))
	a6 = *(*int64)(unsafe.Add(a, _consts[187]))
	W = a5 + a6
	a7 = Fn10050(m)
	a = m.M
	if W < a7 {
		goto O
	}
	*(*int64)(unsafe.Add(a, _consts[186])) = 0
	Fn10051(m, W)
	a = m.M
O:
	if !(uint32(i) < 8193) {
		au = Fn10052(m, i, b)
		a = m.M
		p = au
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[178]))))
	av = Fn10048(m, x)
	a = m.M
	if av == 0 {
		goto G
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[179]))))
	y = x * 12
	e = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[180])))
	aw = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[181])))
	if uint32(aw) <= uint32(e) {
		i = o
		goto g
	}
	goto H
I:
	K = b
	goto J
K:
	L = b
	goto L
M:
	N = L
	goto N
h:
	aX = *(*int32)(unsafe.Add(a, _consts[182]))
	*(*uint8)(unsafe.Add(a, uint32(aX+int32(uint32(c)>>4)))) = uint8(aO)
	goto e
s:
	if c&8191 != 0 {
		goto e
	}
	goto h
r:
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[190]))
	B = aS + A*12
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2)))
	if aT&8 == aR {
		U = A
		goto P
	}
	aU = *(*int32)(unsafe.Add(a, uint32(B)+8))
	U = aU
P:
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	aW = base.I32_rem_u_s(c-U<<13, aV)
	if aW == 0 {
		goto h
	}
	goto e
m:
	X = 67
	goto n
}
func Fn17978(m *base.Module, l0 int64, l1 int64) float64 {
	d := m.M
	var y, a, o, p, e, q, g int32
	var c, i, r, s, t, f, u, j, k, v, l, n, w, z, h, A int64
	var B, x, b int64
	y = m.G0
	a = y - 32
	m.G0 = a
	c = l1 & 9223372036854775807
	if uint64(c+-4899634919602388992) <= uint64(c+-4323737117252386816) {
		t = 9223090561878065152
		if c == t {
			o = base.B2i32(l0 != 0)
		} else {
			o = base.B2i32(uint64(t) < uint64(c))
		}
		if o != 0 {
			b = (int64(uint64(l0)>>60)|c<<4)&2251799813685247 | 9221120237041090560
		} else {
			if uint64(c) <= 4899634919602388991 {
				p = base.I32_wrap_i64(int64(uint64(c) >> 48))
				e = 15361 - p
				if uint32(e) <= 112 {
					q = a + 16
					f = l1&281474976710655 | 281474976710656
					g = (p + -1) & 127
					if g <= 63 {
						if g == 0 {
							j = l0
							k = f
						} else {
							u = base.I64_extend_i32_u(g)
							j = l0 << (uint(u) % 64)
							k = int64(uint64(l0)>>(uint(base.I64_extend_i32_u(0-g))%64)) | f<<(uint(u)%64)
						}
					} else {
						j = 0
						k = l0 << (uint(base.I64_extend_i32_u(g)) % 64)
					}
					*(*int64)(unsafe.Add(d, uint32(q))) = j
					*(*int64)(unsafe.Add(d, uint32(q)+8)) = k
					if e <= 63 {
						if e == 0 {
							l = l0
							n = f
						} else {
							v = base.I64_extend_i32_u(e)
							l = f<<(uint(base.I64_extend_i32_u(0-e))%64) | int64(uint64(l0)>>(uint(v)%64))
							n = int64(uint64(f) >> (uint(v) % 64))
						}
					} else {
						l = int64(uint64(f) >> (uint(base.I64_extend_i32_u(e)) % 64))
						n = 0
					}
					*(*int64)(unsafe.Add(d, uint32(a))) = l
					*(*int64)(unsafe.Add(d, uint32(a)+8)) = n
					w = *(*int64)(unsafe.Add(d, uint32(a)))
					z = *(*int64)(unsafe.Add(d, uint32(a)+8))
					h = int64(uint64(w)>>60) | z<<4
					A = *(*int64)(unsafe.Add(d, uint32(a)+16))
					B = *(*int64)(unsafe.Add(d, uint32(a)+24))
					x = w&1152921504606846975 | base.I64_extend_i32_u(base.B2i32(A|B != 0))
					if uint64(x) < 576460752303423489 {
						if x != 576460752303423488 {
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
				b = 9218868437227405312
			}
		}
	} else {
		i = int64(uint64(l0)>>60) | c<<4
		r = l0 & 1152921504606846975
		if uint64(r) <= 576460752303423488 {
			s = i + 4611686018427387904
			if r != 576460752303423488 {
				b = s
			} else {
				b = s + i&1
			}
		} else {
			b = i + 4611686018427387905
		}
	}
	m.G0 = a + 32
	return base.F64_reinterpret_i64(b | l1&int64(-9223372036854775807-1))
}
