package p316

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p315"
	"unsafe"
)

func Fn165(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var k, a, l, n, o, p, e, q, r, s int32
	var c, f, t, u, d, g, v, w, x, y, z, A, B, C, h, i int64
	var j int64
	var D, E float64
	k = m.G0
	a = k - 2272
	m.G0 = a
	if 33030144 <= uint32(a+224) {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(l-(a+224)) < 131073 {
		goto b
	}
	Fn8678(m, a+224)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	f = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if f == c {
		goto c
	}
	if f != 7 {
		goto e
	}
	D = *(*float64)(unsafe.Add(b, uint32(l2)))
	if base.I32_trunc_sat_f64_u(D) == 0 {
		goto c
	}
e:
	t = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = u
	Fn10157(m, a+208, a+64, 227760, 2955696)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, _consts[1]))
	e = p + l1
	E = *(*float64)(unsafe.Add(b, uint32(e)+40))
	*(*float64)(unsafe.Add(b, uint32(a)+192)) = E
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = d
	g = int64(*(*uint8)(unsafe.Add(b, uint32(e)+48)))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = d
	v = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = x
	Fn9870(m, a+176, a+48, a+32, a+16)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+184))
	if y&4294967167 != 67 {
		goto f
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = A
d:
	h = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = h
	i = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = i
	j = 195
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = 4687066336604454912
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = 4682408805349195776
	Fn10143(m, l0, 3, a+80)
	b = m.M
	m.G0 = a + 2272
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	B = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a))) = C
	Fn9072(m, a+128, a)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn215(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, b, l, n, c, d, o, p, q, e, r int32
	var f, g, s, t, u, v, w, h, x, y, z, A, B, C, D, E int64
	var F, G, H int64
	var I, i, j, J float64
	k = m.G0
	b = k - 2176
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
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
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = 4631952216750555136
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = g
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if s != g {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 2
	I = *(*float64)(unsafe.Add(a, uint32(l3)))
	c = base.F64_ge(I, float64(48))
	if c != 0 {
		goto f
	}
	i = float64(0)
g:
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = i
	if c != 0 {
		goto c
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r == 0 {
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
c:
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = 4633218854145753088
	h = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = h
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if x != h {
		goto j
	}
	J = *(*float64)(unsafe.Add(a, uint32(l3)))
	e = base.F64_le(J, float64(57))
k:
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(e)
	goto d
e:
	t = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	d = Fn10149(m, b+80, b+64)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 2
	if uint32(d) < 2 {
		goto l
	}
	j = float64(0)
m:
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = j
	if 1 < uint32(d) {
		goto d
	}
	goto c
f:
	i = float64(1)
	goto g
l:
	j = float64(1)
	goto m
j:
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	p = Fn10149(m, b+48, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = base.B2i32(p < 1)
	goto k
h:
	G = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	goto i
}
func Fn302(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, d, n, o, p, q int32
	var c, f, g, r, s, t, u, v, w, x, y, z, A, B, C, e int64
	var D, E int64
	var F, G, h float64
	i = m.G0
	b = i - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(j-(b+240)) < 131073 {
		goto b
	}
	Fn8678(m, b+240)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	d = l + l1
	F = *(*float64)(unsafe.Add(a, uint32(d)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	f = int64(*(*uint8)(unsafe.Add(a, uint32(d)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	G = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[2])))
	g = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[3]))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = G
	r = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	u = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	Fn9876(m, b+192, b+112, b+96, b+80, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	Fn10157(m, b+176, b+48, 183536, 6163800)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	Fn10157(m, b+160, b+32, 111736, 6163872)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	Fn9900(m, b+128, b+16, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if e == 0 {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+128))
	if e != 7 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(h) == 0 {
		goto c
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*float64)(unsafe.Add(a, uint32(l0))) = h
e:
	m.G0 = b + 2288
	return
a:
	return
c:
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	goto e
}
func Fn333(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o, p, q, r, s, t, u int32
	var v, w float64
	var d, x, e, f, y, z, A, B, C, D, E, F, g, G, H, I int64
	var J, h int64
	i = m.G0
	b = i - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(j-(b+192)) < 131073 {
		goto b
	}
	Fn8678(m, b+192)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	c = l + l1
	v = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[4])))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = v
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[5]))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	x = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = x
	Fn10157(m, b+160, b+112, 127168, 5587152)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	f = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	y = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	Fn9876(m, b+128, b+96, b+80, b+64, b+48)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	Fn10157(m, b+128, b+32, 721928, 5587224)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	w = *(*float64)(unsafe.Add(a, uint32(b)+128))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = w
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[6]))
	s = Fn10113(m, r+6226, q)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(s)
	if base.I32_wrap_i64(g) != 0 {
		goto c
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
c:
	G = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	Fn9166(m, b+144, b+16, 244040, b, 5587296, 1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = b + 2240
	return
}
func Fn392(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var n, a, o, p, d, e, q, r, f, g, h, s, t, u int32
	var v, w, i float64
	var j, x, y, k, z, A, B, c, l, C, D, E, F, G, H, I int64
	var J, K int64
	n = m.G0
	a = n - 2336
	m.G0 = a
	if 33030144 <= uint32(a+288) {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(o-(a+288)) < 131073 {
		goto b
	}
	Fn8678(m, a+288)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	d = *(*int32)(unsafe.Add(b, _consts[1]))
	e = d + l1
	v = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+272)) = v
	j = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = j
	x = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = x
	Fn10157(m, a+256, a+144, 721656, 5836416)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(e)))
	f = d + r
	y = int64(*(*uint8)(unsafe.Add(b, uint32(f)+uint32(_consts[7]))))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = y
	w = *(*float64)(unsafe.Add(b, uint32(f)+uint32(_consts[8])))
	*(*float64)(unsafe.Add(b, uint32(a)+240)) = w
	g = 0
	h = Fn10106(m, g, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+h))) = g
	i = base.F64_convert_i32_u(h)
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = i
	k = 72
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = k
	z = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = z
	A = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = A
	B = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = B
	Fn9212(m, a+224, a+128, a+112)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = i
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	l = 72
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = l
	C = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = E
	Fn9894(m, a+224, a+96, a+80, a+64, a+48)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a))) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = K
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	u = m.ExcPending
	if u == 0 {
		m.G0 = a + 2336
		return
	}
a:
	return
}
func Fn394(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var h, a, i, j, k, c, l, n, o, p, q, r int32
	var s, t, u, v float64
	var d, w, x, e, y, f, z, g, A, B, C, D, E, F, G, H int64
	var I, J, K int64
	h = m.G0
	a = h - 2320
	m.G0 = a
	if 33030144 <= uint32(a+272) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(i-(a+272)) < 131073 {
		goto b
	}
	Fn8678(m, a+272)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(b, _consts[1]))
	c = k + l1
	s = *(*float64)(unsafe.Add(b, uint32(c)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+256)) = s
	d = int64(*(*uint8)(unsafe.Add(b, uint32(c)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	w = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = w
	Fn10157(m, a+240, a+128, 615224, 4621560)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(b, uint32(c)+216))
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = t
	x = int64(*(*uint8)(unsafe.Add(b, uint32(c)+176)))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = x
	u = *(*float64)(unsafe.Add(b, uint32(c)+168))
	*(*float64)(unsafe.Add(b, uint32(a)+224)) = u
	e = int64(*(*uint8)(unsafe.Add(b, uint32(c)+224)))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = e
	y = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = y
	Fn10157(m, a+192, a+112, 111736, 4621632)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	v = *(*float64)(unsafe.Add(b, uint32(c)+232))
	*(*float64)(unsafe.Add(b, uint32(a)+176)) = v
	f = int64(*(*uint8)(unsafe.Add(b, uint32(c)+240)))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = f
	z = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = z
	Fn10157(m, a+160, a+96, 111736, 4621704)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, _consts[6]))
	q = Fn10113(m, p+7464, l1)
	b = m.M
	g = 6
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = g
	*(*float64)(unsafe.Add(b, uint32(a)+144)) = base.F64_convert_i32_u(q)
	A = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = g
	K = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = K
	Fn9924(m, l0, a+80, a+64, a+48, a+32, a+16, a)
	b = m.M
	r = m.ExcPending
	if r == 0 {
		m.G0 = a + 2320
		return
	}
a:
	return
}
func Fn735(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, n, o, f, d, e, p, q, r, s, t, u, g, v, w int32
	var h, i, x, y, z, A, B, C, D, j, k, c, E, F, G, H int64
	var I, J float64
	l = m.G0
	b = l - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(n-(b+176)) < 131073 {
		goto b
	}
	Fn8678(m, b+176)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = h
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	d = Fn10114(m, l1, 1)
	a = m.M
	e = f + d
	I = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = I
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(i)
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto c
	}
	Fn10056(m, d)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	q = *(*int32)(unsafe.Add(a, _consts[6]))
	r = Fn10113(m, q+6820, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(r)
	if p != 0 {
		goto d
	}
	Fn10017(m, 42, 96824)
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
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	Fn9166(m, b+144, b+96, 726384, b+80, 5498664, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	g = f + u
	B = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B
	J = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = J
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	Fn10157(m, b+128, b+64, 3152, 5498736)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	E = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.G0 = b + 2224
	return
}
func Fn926(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, j, c, k, l int32
	var n, o float64
	var d, e, f, p, q, r, s, t, u, v, w int64
	g = m.G0
	b = g - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-(b+160)) < 131073 {
		goto a
	}
	Fn8678(m, b+160)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	c = j + l1
	n = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = n
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	o = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[9])))
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[10]))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	s = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	Fn9876(m, b+112, b+80, b+64, b+48, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn9886(m, l0, b+16, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = b + 2208
		return
	}
b:
	return
}
func Fn965(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var n, a, o, p, d, e, q, r, f, g, h, s, t, u int32
	var v, w, i float64
	var j, x, y, k, z, A, B, c, l, C, D, E, F, G, H, I int64
	var J, K int64
	n = m.G0
	a = n - 2336
	m.G0 = a
	if 33030144 <= uint32(a+288) {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(o-(a+288)) < 131073 {
		goto b
	}
	Fn8678(m, a+288)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	d = *(*int32)(unsafe.Add(b, _consts[1]))
	e = d + l1
	v = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+272)) = v
	j = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = j
	x = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = x
	Fn10157(m, a+256, a+144, 721656, 5813448)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(e)))
	f = d + r
	y = int64(*(*uint8)(unsafe.Add(b, uint32(f)+3920)))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = y
	w = *(*float64)(unsafe.Add(b, uint32(f)+3912))
	*(*float64)(unsafe.Add(b, uint32(a)+240)) = w
	g = 0
	h = Fn10106(m, g, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+h))) = g
	i = base.F64_convert_i32_u(h)
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = i
	k = 72
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = k
	z = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = z
	A = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = A
	B = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = B
	Fn9212(m, a+224, a+128, a+112)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = i
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	l = 72
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = l
	C = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = E
	Fn9894(m, a+224, a+96, a+80, a+64, a+48)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a))) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = K
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	u = m.ExcPending
	if u == 0 {
		m.G0 = a + 2336
		return
	}
a:
	return
}
func Fn988(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, e, o, p, q, r, d int32
	var c, s, t, f, u, v, w, x, y, z, A, B, g, C, D int64
	var E, h, i float64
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
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	Fn10157(m, b+112, b+80, 268120, 6161568)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if f != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
c:
	m.G0 = b + 2208
	return
a:
	return
e:
	E = *(*float64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	e = base.B2i32(f != 7) | base.B2i32(base.I32_trunc_sat_f64_u(E) != 0)
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(e)
	if e != 1 {
		goto c
	}
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	Fn10157(m, b+144, b+64, 268120, 6161640)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	Fn10157(m, b+128, b+48, 111736, 6161712)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	Fn9886(m, b+96, b+32, b+16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+104))
	if 1 < uint64(g+-1) {
		goto f
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+96))
	i = float64(0)
	d = base.F64_gt(h, i) | base.F64_lt(h, i) ^ 1
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(d)
	goto c
f:
	if base.B2i32(g == 0) != 0 {
		d = 1
		goto d
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	r = Fn10003(m, b)
	a = m.M
	d = base.B2i32(r == 0)
	goto d
}
func Fn1076(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var g, a, h, i, j, k, l, n, d, o, p, q int32
	var r, s, t, u, v, w, x, y, z, e, f, c, A, B, C, D int64
	var E, F, G, H int64
	var I float64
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
	r = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = r
	s = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = s
	Fn10157(m, a+208, a+128, 721928, 5491968)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = u
	Fn10157(m, a+192, a+112, 722080, 5492040)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = w
	Fn10157(m, a+176, a+96, 710072, 5492112)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = base.F64_convert_i32_u(l1)
	n = *(*int32)(unsafe.Add(b, _consts[1]))
	d = n + l1
	x = int64(*(*uint8)(unsafe.Add(b, uint32(d)+3456)))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = x
	I = *(*float64)(unsafe.Add(b, uint32(d)+3448))
	*(*float64)(unsafe.Add(b, uint32(a)+192)) = I
	y = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = z
	Fn9551(m, a+160, a+80)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = e
	f = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = f
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	A = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = e
	Fn9870(m, a+160, a+64, a+48, a+32)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if q == 0 {
		goto c
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = D
	E = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = E
	F = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = F
	Fn10004(m, l0, a+16, a)
	b = m.M
d:
	m.G0 = a + 2272
	return
a:
	return
c:
	G = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(l0))) = H
	goto d
}
func Fn1097(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, b, r, s, h, c, t, i, d, u, e, g, v, j, k, l int32
	var w, x, y int32
	var n, z, A, B, C, D, o, p, E, F, G, H, f, I, J, K int64
	var L int64
	var N, O, P float64
	q = m.G0
	b = q - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(r-(b+192)) < 131073 {
		goto b
	}
	Fn8678(m, b+192)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = n
	h = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	i = c + t
	z = int64(*(*uint8)(unsafe.Add(a, uint32(i)+336)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = z
	N = *(*float64)(unsafe.Add(a, uint32(i)+328))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = N
	O = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if A == 7 {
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
	g = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[11])))
	if int32(uint32(g)>>16) != e {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	j = c + v
	k = g & 65535
	l = k << 3
	B = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	P = *(*float64)(unsafe.Add(a, uint32(j+l+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = P
d:
	o = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	Fn9870(m, b+144, b+80, b+64, b+48)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	I = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		m.G0 = b + 2240
		return
	}
a:
	return
e:
	d = base.I32_trunc_sat_f64_u(O)
	goto f
c:
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = D
	Fn9162(m, b+128, b+96, 433816, 3713352)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1187(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, b, t, u, v, e, c, i, d, w, f, g, x, j, k, l int32
	var y, z, A, B int32
	var n, C, D, h, E, F, G, H, I, J int64
	var o, p, q, r float64
	s = m.G0
	b = s - 2144
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(t-(b+48)) < 131073 {
		goto b
	}
	Fn8678(m, b+48)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(n+-1) {
		goto g
	}
	o = *(*float64)(unsafe.Add(a, uint32(l1)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) == 1 {
		goto c
	}
d:
	Fn10017(m, 42, 267720)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	q = *(*float64)(unsafe.Add(a, uint32(l2)))
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	e = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	i = Fn10106(m, e, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+i))) = e
	if base.I32_wrap_i64(h) == e {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = 72
	r = base.F64_convert_i32_u(i)
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = q
	if h == 7 {
		goto i
	}
	d = 0
j:
	if d == 0 {
		f = e
		goto k
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	f = w
k:
	if f == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[12])))
	if int32(uint32(g)>>16) != f {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	j = c + x
	k = g & 65535
	l = k << 3
	*(*float64)(unsafe.Add(a, uint32(j+l+g&65528)+8)) = r
	y = 72
	*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))) = uint8(y)
	Fn10056(m, d)
	a = m.M
f:
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	m.G0 = b + 2144
	return
g:
	if n == 0 {
		goto d
	}
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	v = Fn10003(m, b+32)
	a = m.M
	if v == 0 {
		goto d
	}
	goto c
h:
	Fn10017(m, 42, 96824)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d = base.I32_trunc_sat_f64_u(q)
	goto j
e:
	E = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	Fn9166(m, b+2128, b+16, 267592, b, 3078672, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn1398(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, p, q, h, c, d, r, e, g, s, i, j, k, t, u int32
	var v, w int32
	var f, x, y, z, A, l, n, B, C, D, E, F, G, H, I, J int64
	var K int64
	var L, N float64
	o = m.G0
	b = o - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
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
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	h = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	L = *(*float64)(unsafe.Add(a, uint32(l2)))
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if x == 7 {
		goto d
	}
	d = h
e:
	if d == 0 {
		e = h
		goto f
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = r
f:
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
	y = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = y
	N = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = N
g:
	l = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	Fn10157(m, b+128, b+64, 477824, 4444296)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	Fn9881(m, b+112, b+48, b+32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if w == 0 {
		goto h
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn10004(m, l0, b+16, b)
	a = m.M
i:
	m.G0 = b + 2208
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(L)
	goto e
c:
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	Fn9162(m, b+96, b+80, 182856, 4444224)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto g
h:
	J = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	goto i
}
func Fn1427(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, b, j, k, l, f, e, g, n, o, p, q, r, s, t, u int32
	var c, h, v, w, x, y, z, A, B, C, D, E, d, F, G, H int64
	var I int64
	var J, K float64
	i = m.G0
	b = i - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(j-(b+192)) < 131073 {
		goto b
	}
	Fn8678(m, b+192)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	l = 0
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	e = Fn10114(m, l, 1)
	a = m.M
	g = f + e
	J = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = J
	h = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(h)
	if uint32(base.I32_wrap_i64(h)) < 3 {
		goto d
	}
	Fn10056(m, e)
	a = m.M
d:
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	Fn9551(m, b+176, b+112)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[6]))
	q = Fn10113(m, p+2562, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(q)
	K = *(*float64)(unsafe.Add(a, uint32(b)+176))
	r = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(K))+12))
	if r == o {
		goto e
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	Fn10157(m, b+144, b+96, 97256, 3673608)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	Fn9870(m, l0, b+80, b+64, b+48)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	m.G0 = b + 2240
	return
a:
	return
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	F = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	Fn8733(m, l0, b+32, b+16, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1656(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, b, j, k, l, f, e, g, n, o, p, q, r, s, t, u int32
	var c, h, v, w, x, y, z, A, B, C, D, E, d, F, G, H int64
	var I int64
	var J, K float64
	i = m.G0
	b = i - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(j-(b+192)) < 131073 {
		goto b
	}
	Fn8678(m, b+192)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	l = 0
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	e = Fn10114(m, l, 1)
	a = m.M
	g = f + e
	J = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = J
	h = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(h)
	if uint32(base.I32_wrap_i64(h)) < 3 {
		goto d
	}
	Fn10056(m, e)
	a = m.M
d:
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	Fn9551(m, b+176, b+112)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[6]))
	q = Fn10113(m, p+2564, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(q)
	K = *(*float64)(unsafe.Add(a, uint32(b)+176))
	r = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(K))+12))
	if r == o {
		goto e
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	Fn10157(m, b+144, b+96, 97256, 3673968)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	Fn9870(m, l0, b+80, b+64, b+48)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	m.G0 = b + 2240
	return
a:
	return
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	F = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	Fn8733(m, l0, b+32, b+16, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1780(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, o, p, d, q, r, s int32
	var c, e, t, u, f, v, w, g, h, x, y, z, A, B, C, D int64
	var E int64
	var i, j float64
	k = m.G0
	b = k - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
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
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	e = 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	t = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	Fn9878(m, b+160, b+112, b+96)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if 1 < uint64(f+-1) {
		goto d
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+160))
	j = float64(0)
	d = base.F64_gt(i, j) | base.F64_lt(i, j)
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(d)
	if d == 0 {
		goto c
	}
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	Fn9878(m, b+192, b+64, b+48)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	Fn10157(m, b+176, b+32, 104176, 5417880)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	Fn9881(m, l0, b+16, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	m.G0 = b + 2256
	return
a:
	return
d:
	if f == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
		*(*int64)(unsafe.Add(a, uint32(l0))) = 0
		goto c
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	p = Fn10003(m, b+80)
	a = m.M
	d = p
	goto e
}
func Fn1877(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var n, a, o, p, d, e, q, r, f, g, h, s, t, u int32
	var v, w, i float64
	var j, x, y, k, z, A, B, c, l, C, D, E, F, G, H, I int64
	var J, K int64
	n = m.G0
	a = n - 2336
	m.G0 = a
	if 33030144 <= uint32(a+288) {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(o-(a+288)) < 131073 {
		goto b
	}
	Fn8678(m, a+288)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	d = *(*int32)(unsafe.Add(b, _consts[1]))
	e = d + l1
	v = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+272)) = v
	j = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = j
	x = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = x
	Fn10157(m, a+256, a+144, 721656, 5836272)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(e)))
	f = d + r
	y = int64(*(*uint8)(unsafe.Add(b, uint32(f)+4064)))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = y
	w = *(*float64)(unsafe.Add(b, uint32(f)+4056))
	*(*float64)(unsafe.Add(b, uint32(a)+240)) = w
	g = 0
	h = Fn10106(m, g, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+h))) = g
	i = base.F64_convert_i32_u(h)
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = i
	k = 72
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = k
	z = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = z
	A = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = A
	B = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = B
	Fn9212(m, a+224, a+128, a+112)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = i
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	l = 72
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = l
	C = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = E
	Fn9894(m, a+224, a+96, a+80, a+64, a+48)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a))) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = K
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	u = m.ExcPending
	if u == 0 {
		m.G0 = a + 2336
		return
	}
a:
	return
}
func Fn1979(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var g, a, h, i, j, k, l, n, o, p int32
	var c, q, r, s, t, u, v, w, x, y, z, A, B, C, D, E int64
	var d, e, f int64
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
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	q = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = q
	r = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = r
	Fn10157(m, a+208, a+80, 139696, 4665840)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = t
	k = Fn10129(m, a+64, 102208, 10)
	b = m.M
	if k == 0 {
		goto d
	}
	u = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = v
	Fn1976(m, l0, l1, a+48)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
e:
	m.G0 = a + 2272
	return
a:
	return
d:
	w = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = x
	Fn10157(m, a+192, a+32, 594416, 4665912)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = z
	Fn1976(m, a+176, l1, a+16)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+184))
	if A&4294967167 != 67 {
		goto f
	}
	B = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = C
c:
	d = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = d
	e = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = e
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = 4687717797243912192
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = 0
	Fn10143(m, l0, 3, a+96)
	b = m.M
	goto e
f:
	D = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a))) = E
	Fn9072(m, a+144, a)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2005(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var k, a, l, n, d, c, o, e, p, q, r, s int32
	var t, u, v, w float64
	var x, f, y, z, A, g, h, B, C, D, E, i, j, F, G, H int64
	var I, J, K int64
	k = m.G0
	a = k - 2320
	m.G0 = a
	if 33030144 <= uint32(a+272) {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(l-(a+272)) < 131073 {
		goto b
	}
	Fn8678(m, a+272)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	d = *(*int32)(unsafe.Add(b, _consts[1]))
	c = d + l1
	o = *(*int32)(unsafe.Add(b, uint32(c)))
	e = d + o
	t = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+240)) = t
	x = int64(*(*uint8)(unsafe.Add(b, uint32(c)+64)))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = x
	u = *(*float64)(unsafe.Add(b, uint32(c)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+256)) = u
	f = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = f
	y = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = y
	Fn10157(m, a+224, a+128, 376, 3602472)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = A
	Fn8763(m, a+160, a+112)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = g
	h = 4688551914252533760
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = g
	B = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = E
	Fn9218(m, a+208, a+96, a+80, a+64)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	v = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+192)) = v
	w = *(*float64)(unsafe.Add(b, uint32(c)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+176)) = w
	i = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = i
	j = int64(*(*uint8)(unsafe.Add(b, uint32(c)+32)))
	F = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = j
	J = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a))) = K
	Fn9876(m, l0, a+48, a+32, a+16, a)
	b = m.M
	s = m.ExcPending
	if s == 0 {
		m.G0 = a + 2320
		return
	}
a:
	return
}
func Fn2224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var q, b, r, s, h, c, i, d, t, e, g, u, j, k, l, v int32
	var w, x int32
	var y, z, A, B, C, n, o, f, D, E, F, G, H, I, J, K int64
	var p int64
	var L, N, O float64
	q = m.G0
	b = q - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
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
	h = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	i = c + l1
	y = int64(*(*uint8)(unsafe.Add(a, uint32(i)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	L = *(*float64)(unsafe.Add(a, uint32(i)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = L
	N = *(*float64)(unsafe.Add(a, uint32(l3)))
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if z == 7 {
		goto d
	}
	d = h
e:
	if d == 0 {
		e = h
		goto f
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = t
f:
	if e == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[14])))
	if int32(uint32(g)>>16) != e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	j = c + u
	k = g & 65535
	l = k << 3
	A = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	O = *(*float64)(unsafe.Add(a, uint32(j+l+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = O
g:
	n = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = o
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	D = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	F = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	Fn9933(m, b+112, b+64, b+48, b+32, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if x == 0 {
		goto h
	}
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
i:
	m.G0 = b + 2208
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(N)
	goto e
c:
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	Fn9162(m, b+112, b+80, 214592, 4165440)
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
func Fn2366(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, b, r, s, h, c, i, d, t, e, g, u, j, k, l, v int32
	var w, x int32
	var n, y, z, A, B, C, o, p, f, D, E, F, G, H, I, J int64
	var K int64
	var L, N, O float64
	q = m.G0
	b = q - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(r-(b+176)) < 131073 {
		goto b
	}
	Fn8678(m, b+176)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = n
	h = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	i = c + l1
	y = int64(*(*uint8)(unsafe.Add(a, uint32(i)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = y
	L = *(*float64)(unsafe.Add(a, uint32(i)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = L
	N = *(*float64)(unsafe.Add(a, uint32(l3)))
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if z == 7 {
		goto d
	}
	d = h
e:
	if d == 0 {
		e = h
		goto f
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = t
f:
	if e == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[15])))
	if int32(uint32(g)>>16) != e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	j = c + u
	k = g & 65535
	l = k << 3
	A = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	O = *(*float64)(unsafe.Add(a, uint32(j+l+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = O
g:
	o = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = p
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	D = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	Fn9870(m, b+128, b+64, b+48, b+32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if x == 0 {
		goto h
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn10004(m, l0, b+16, b)
	a = m.M
i:
	m.G0 = b + 2224
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(N)
	goto e
c:
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	Fn9162(m, b+112, b+80, 214592, 3682536)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto g
h:
	J = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	goto i
}
func Fn2488(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, l, n, d, e, c, o, p, f, q, r int32
	var g, s, t, u, v, w, x, y, z, A, B, h, C, D, E, F int64
	var G int64
	var H, I, J float64
	i = m.G0
	b = i - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(j-(b+160)) < 131073 {
		goto b
	}
	Fn8678(m, b+160)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	Fn10157(m, b+144, b+80, 593608, 4548408)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9870(m, b+128, b+64, b+48, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	H = *(*float64)(unsafe.Add(a, uint32(b)+128))
	A = *(*int64)(unsafe.Add(a, uint32(b)+136))
	I = *(*float64)(unsafe.Add(a, uint32(l2)))
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	d = 5
	Fn9120(m, b+128, d)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	J = *(*float64)(unsafe.Add(a, uint32(b)+128))
	c = e + base.I32_trunc_sat_f64_u(J)
	o = 707
	*(*uint16)(unsafe.Add(a, uint32(c)+18)) = uint16(o)
	p = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = H
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681760093488807936
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 4693342142817370112
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = I
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(d)
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[16])))
	if f != 0 {
		goto c
	}
	q = Fn10115(m, 594432)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(q)
	h = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	C = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	Fn9394(m, b+96, b+16, 2348088, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	F = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	m.G0 = b + 2208
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(f)
	goto d
}
func Fn2509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, b, p, q, h, c, d, r, e, f, s, i, j, k, t, u int32
	var v, w int32
	var x, y float64
	var z, A, B, C, g, l, D, E, F, G, H, I, J, K, L, N int64
	var n int64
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
	h = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	x = *(*float64)(unsafe.Add(a, uint32(l1)))
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if z == 7 {
		goto d
	}
	d = h
e:
	if d == 0 {
		e = h
		goto f
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = r
f:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[17])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	i = c + s
	j = f & 65535
	k = j << 3
	A = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	y = *(*float64)(unsafe.Add(a, uint32(i+k+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = y
g:
	g = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	l = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	if base.I32_wrap_i64(g) != 0 {
		goto h
	}
	Fn10017(m, 42, 96824)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(x)
	goto e
c:
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	Fn9162(m, b+80, b+64, 441624, 3783768)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto g
h:
	D = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	Fn9166(m, b+80, b+48, 222232, b+32, 3783840, 1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	Fn9166(m, b+96, b+16, 222240, b, 3783912, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	m.G0 = b + 2176
	return
}
func Fn2676(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, b, p, q, f, e, d, r, g, s, t, h, c, u, i, v int32
	var w int32
	var j, x, k, y, z, A, B, C, l, D, E, F int64
	var G, n, H, I float64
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
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	G = *(*float64)(unsafe.Add(a, uint32(l2)))
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	f = 2
	Fn9120(m, b+112, f)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*float64)(unsafe.Add(a, uint32(b)+112))
	d = e + base.I32_trunc_sat_f64_u(n)
	r = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(x)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = G
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4693976629746073600
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(f)
	g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[18])))
	if g != 0 {
		goto c
	}
	s = Fn10115(m, 864096)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(s)
	k = 72
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	y = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	Fn9394(m, b+80, b+48, 2570856, b+32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	H = *(*float64)(unsafe.Add(a, uint32(l3)))
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	C = *(*int64)(unsafe.Add(a, uint32(b)+120))
	h = 3
	Fn9120(m, l0, h)
	a = m.M
	I = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = e + base.I32_trunc_sat_f64_u(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(C)
	u = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(B)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4695665067289477120
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = n
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = H
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(h)
	i = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[19])))
	if i != 0 {
		goto e
	}
	v = Fn10115(m, 864128)
	a = m.M
	l = 72
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(v)
	D = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	Fn9394(m, b+80, b+16, 2570928, b)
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
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(g)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(i)
	goto f
}
func Fn2785(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var n, a, o, p, d, e, q, r, f, g, h, s, t, u int32
	var v, w, i float64
	var j, x, y, k, z, A, B, c, l, C, D, E, F, G, H, I int64
	var J, K int64
	n = m.G0
	a = n - 2336
	m.G0 = a
	if 33030144 <= uint32(a+288) {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(o-(a+288)) < 131073 {
		goto b
	}
	Fn8678(m, a+288)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	d = *(*int32)(unsafe.Add(b, _consts[1]))
	e = d + l1
	v = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+272)) = v
	j = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = j
	x = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = x
	Fn10157(m, a+256, a+144, 721656, 5813016)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(e)))
	f = d + r
	y = int64(*(*uint8)(unsafe.Add(b, uint32(f)+3440)))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = y
	w = *(*float64)(unsafe.Add(b, uint32(f)+3432))
	*(*float64)(unsafe.Add(b, uint32(a)+240)) = w
	g = 0
	h = Fn10106(m, g, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+h))) = g
	i = base.F64_convert_i32_u(h)
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = i
	k = 72
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = k
	z = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = z
	A = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = A
	B = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = B
	Fn9212(m, a+224, a+128, a+112)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = i
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	l = 72
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = l
	C = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = E
	Fn9894(m, a+224, a+96, a+80, a+64, a+48)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a))) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = K
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	u = m.ExcPending
	if u == 0 {
		m.G0 = a + 2336
		return
	}
a:
	return
}
func Fn2864(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, b, t, u, v, e, c, i, d, w, f, g, x, j, k, l int32
	var y, z, A, B int32
	var n, C, D, h, E, F, G, H, I, J int64
	var o, p, q, r float64
	s = m.G0
	b = s - 2144
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(t-(b+48)) < 131073 {
		goto b
	}
	Fn8678(m, b+48)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(n+-1) {
		goto g
	}
	o = *(*float64)(unsafe.Add(a, uint32(l1)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) == 1 {
		goto c
	}
d:
	Fn10017(m, 42, 513584)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	q = *(*float64)(unsafe.Add(a, uint32(l2)))
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	e = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	i = Fn10106(m, e, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+i))) = e
	if base.I32_wrap_i64(h) == e {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = 72
	r = base.F64_convert_i32_u(i)
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = q
	if h == 7 {
		goto i
	}
	d = 0
j:
	if d == 0 {
		f = e
		goto k
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	f = w
k:
	if f == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[20])))
	if int32(uint32(g)>>16) != f {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	j = c + x
	k = g & 65535
	l = k << 3
	*(*float64)(unsafe.Add(a, uint32(j+l+g&65528)+8)) = r
	y = 72
	*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))) = uint8(y)
	Fn10056(m, d)
	a = m.M
f:
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	m.G0 = b + 2144
	return
g:
	if n == 0 {
		goto d
	}
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	v = Fn10003(m, b+32)
	a = m.M
	if v == 0 {
		goto d
	}
	goto c
h:
	Fn10017(m, 42, 96824)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d = base.I32_trunc_sat_f64_u(q)
	goto j
e:
	E = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	Fn9166(m, b+2128, b+16, 513384, b, 4402896, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn2907(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, o, e, p, q int32
	var c, r, s, t, u, v, w, x, f, y, z, A, B, C, D, E int64
	var F, g, h, d, i, G, H int64
	var I float64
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
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if r&4294967167 != 67 {
		goto d
	}
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = t
e:
	w = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = x
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	e = o + l1
	I = *(*float64)(unsafe.Add(a, uint32(e)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = I
	f = int64(*(*uint8)(unsafe.Add(a, uint32(e)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	y = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	Fn9878(m, b+176, b+32, b+16)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if B&4294967167 != 67 {
		goto f
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = D
c:
	g = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	h = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = h
	d = 195
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	G = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 4692374778743357440
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	Fn10143(m, l0, 5, b+64)
	a = m.M
	m.G0 = b + 2272
	return
a:
	return
d:
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	Fn9072(m, b+192, b+48)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto e
f:
	E = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	Fn9072(m, b+144, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2926(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, h, i, j, k, l, n, d, o, p int32
	var e, q, r, s, t, u, v, w, x, y, z, A, B, C, D, E int64
	var c, F, G, H, I, J, K int64
	var L float64
	f = m.G0
	b = f - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(g-(b+240)) < 131073 {
		goto b
	}
	Fn8678(m, b+240)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	Fn1994(m, b+224, l1, b+144, b+128)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = v
	Fn10157(m, b+208, b+112, 97528, 5310744)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = x
	k = Fn10129(m, b+96, 104352, 7)
	a = m.M
	if k != 0 {
		goto d
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	l = Fn10129(m, b+80, 102224, 10)
	a = m.M
	if l == 0 {
		goto e
	}
d:
	A = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
c:
	m.G0 = b + 2288
	return
a:
	return
e:
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	d = n + l1
	C = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[21]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = C
	L = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[22])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = L
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	Fn10157(m, b+176, b+64, 128032, 5310816)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	F = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2982(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, b, i, j, k, c, l, n, o int32
	var p, q, r float64
	var s, t, e, u, d, f, g, v, w, x, y, z, A, B, C, D int64
	var E, F, G, H, I int64
	h = m.G0
	b = h - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+256)) < 131073 {
		goto b
	}
	Fn8678(m, b+256)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	c = k + l1
	p = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = p
	s = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = s
	q = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[25])))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = q
	r = *(*float64)(unsafe.Add(a, uint32(c)+2008))
	t = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2016)))
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	u = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	Fn10157(m, b+192, b+128, 125352, 5490024)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	f = 4683350537058385920
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	v = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	Fn9924(m, b+176, b+112, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2304
	return
a:
	return
c:
	H = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	goto d
}
func Fn3057(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, b, i, j, k, c, l, n, o int32
	var p, q, r float64
	var s, t, e, u, d, f, g, v, w, x, y, z, A, B, C, D int64
	var E, F, G, H, I int64
	h = m.G0
	b = h - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+256)) < 131073 {
		goto b
	}
	Fn8678(m, b+256)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	c = k + l1
	p = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = p
	s = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = s
	q = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[25])))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = q
	r = *(*float64)(unsafe.Add(a, uint32(c)+2008))
	t = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2016)))
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	u = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	Fn10157(m, b+192, b+128, 723456, 5490096)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	f = 4694461651812876288
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	v = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	Fn9924(m, b+176, b+112, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2304
	return
a:
	return
c:
	H = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	goto d
}
func Fn3275(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, p, q, r, s, t, u int32
	var e, v, w, d, x, y, z, f, c, g, h, A, B, C, D, i int64
	var j, k, l, n float64
	o = m.G0
	b = o - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(p-(b+192)) < 131073 {
		goto d
	}
	Fn8678(m, b+192)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
d:
	e = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(e+-1) {
		goto f
	}
	j = *(*float64)(unsafe.Add(a, uint32(l1)))
	k = float64(0)
	if base.F64_gt(j, k)|base.F64_lt(j, k) != 1 {
		goto c
	}
g:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = b + 2240
	return
b:
	return
c:
	d = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = x
	if 1 < uint64(d+-1) {
		goto h
	}
	l = *(*float64)(unsafe.Add(a, uint32(l2)))
	n = float64(0)
	if base.F64_gt(l, n)|base.F64_lt(l, n) != 1 {
		goto a
	}
e:
	f = 6
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	g = 7
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	h = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	A = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	Fn9118(m, b+160, b+64, b+48, b+32, b+16)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	Fn10015(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if e == 0 {
		goto c
	}
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	r = Fn10003(m, b+96)
	a = m.M
	if r != 0 {
		goto g
	}
	goto c
a:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 4691811966228889600
	goto e
h:
	if d == 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	s = Fn10003(m, b+80)
	a = m.M
	if s != 0 {
		goto e
	}
	goto a
	goto a
}
func Fn3285(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, p, q, r, s, t, g, c, h, u, v, d int32
	var w, e, i, x, y, z, A, j, B, C, D, E, F, G, H, I int64
	var k, l, f, n float64
	o = m.G0
	b = o - 2176
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(p-(b+112)) < 131073 {
		goto c
	}
	Fn8678(m, b+112)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
c:
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	e = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = i
	if 1 < uint64(e+-1) {
		goto f
	}
	k = *(*float64)(unsafe.Add(a, uint32(l2)))
	l = float64(0)
	if base.F64_gt(k, l)|base.F64_lt(k, l) == 1 {
		goto e
	}
b:
	m.G0 = b + 2176
	return
d:
	return
e:
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	Fn10157(m, b+96, b+64, 585904, 4530840)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	g = t + l1
	f = *(*float64)(unsafe.Add(a, uint32(g)+40))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(g)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = base.I64_extend_i32_u(c)
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = f
	n = *(*float64)(unsafe.Add(a, uint32(b)+96))
	j = *(*int64)(unsafe.Add(a, uint32(b)+104))
	if j != 1 {
		goto g
	}
	d = base.B2i32(c == 1) & base.F64_eq(n, f)
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(d)
	goto b
f:
	if e == 0 {
		goto b
	}
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y
	r = Fn10003(m, b+80)
	a = m.M
	if r == 0 {
		goto b
	}
	goto e
g:
	h = base.I32_wrap_i64(j)
	if h&-129 != 67 {
		goto h
	}
	if c&127 == 67 {
		B = *(*int64)(unsafe.Add(a, uint32(b)+104))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
		C = *(*int64)(unsafe.Add(a, uint32(b)+96))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
		D = *(*int64)(unsafe.Add(a, uint32(b)+2160))
		*(*int64)(unsafe.Add(a, uint32(b))) = D
		E = *(*int64)(unsafe.Add(a, uint32(b)+2168))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
		u = Fn10130(m, b+16, b)
		a = m.M
		d = u
		goto a
	}
h:
	if h != c {
		d = 0
		goto a
	}
	if c == 4 {
		F = *(*int64)(unsafe.Add(a, uint32(b)+104))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
		G = *(*int64)(unsafe.Add(a, uint32(b)+96))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
		H = *(*int64)(unsafe.Add(a, uint32(b)+2160))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
		I = *(*int64)(unsafe.Add(a, uint32(b)+2168))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
		v = Fn10146(m, b+48, b+32)
		a = m.M
		d = base.B2i32(v == 0)
		goto a
	}
	d = base.B2i32(base.I32_trunc_sat_f64_u(n) == base.I32_trunc_sat_f64_u(f))
	goto a
}
func Fn3296(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var n, a, o, p, d, e, q, r, f, g, h, s, t, u int32
	var v, w, i float64
	var j, x, y, k, z, A, B, c, l, C, D, E, F, G, H, I int64
	var J, K int64
	n = m.G0
	a = n - 2336
	m.G0 = a
	if 33030144 <= uint32(a+288) {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(o-(a+288)) < 131073 {
		goto b
	}
	Fn8678(m, a+288)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	d = *(*int32)(unsafe.Add(b, _consts[1]))
	e = d + l1
	v = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+272)) = v
	j = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = j
	x = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = x
	Fn10157(m, a+256, a+144, 721656, 5813160)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(e)))
	f = d + r
	y = int64(*(*uint8)(unsafe.Add(b, uint32(f)+uint32(_consts[27]))))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = y
	w = *(*float64)(unsafe.Add(b, uint32(f)+4088))
	*(*float64)(unsafe.Add(b, uint32(a)+240)) = w
	g = 0
	h = Fn10106(m, g, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+h))) = g
	i = base.F64_convert_i32_u(h)
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = i
	k = 72
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = k
	z = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = z
	A = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = A
	B = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = B
	Fn9212(m, a+224, a+128, a+112)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = i
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	l = 72
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = l
	C = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = E
	Fn9894(m, a+224, a+96, a+80, a+64, a+48)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a))) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = K
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	u = m.ExcPending
	if u == 0 {
		m.G0 = a + 2336
		return
	}
a:
	return
}
func Fn3368(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, b, r, s, h, c, i, d, t, e, g, u, j, k, l, v int32
	var w, x int32
	var n, y, z, A, B, C, o, p, f, D, E, F, G, H, I, J int64
	var K int64
	var L, N, O float64
	q = m.G0
	b = q - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(r-(b+176)) < 131073 {
		goto b
	}
	Fn8678(m, b+176)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = n
	h = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	i = c + l1
	y = int64(*(*uint8)(unsafe.Add(a, uint32(i)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = y
	L = *(*float64)(unsafe.Add(a, uint32(i)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = L
	N = *(*float64)(unsafe.Add(a, uint32(l3)))
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if z == 7 {
		goto d
	}
	d = h
e:
	if d == 0 {
		e = h
		goto f
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = t
f:
	if e == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[28])))
	if int32(uint32(g)>>16) != e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	j = c + u
	k = g & 65535
	l = k << 3
	A = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	O = *(*float64)(unsafe.Add(a, uint32(j+l+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = O
g:
	o = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = p
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	D = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	Fn9870(m, b+128, b+64, b+48, b+32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if x == 0 {
		goto h
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn10004(m, l0, b+16, b)
	a = m.M
i:
	m.G0 = b + 2224
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(N)
	goto e
c:
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	Fn9162(m, b+112, b+80, 214592, 4157520)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto g
h:
	J = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	goto i
}
func Fn3526(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, b, k, l, n, o, p, q, r int32
	var c, g, f, h, i float64
	var e, s, t, u, v, d, w, x, y, z, A, B, C, D, E, F int64
	j = m.G0
	b = j - 2160
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+96)) < 131073 {
		goto c
	}
	Fn8678(m, b+96)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto f
	}
c:
	c = *(*float64)(unsafe.Add(a, uint32(l4)))
	e = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = c
	if 1 < uint64(e+-1) {
		goto g
	}
	g = float64(0)
	if base.F64_gt(c, g)|base.F64_lt(c, g) == 1 {
		goto d
	}
	f = c
	d = e
a:
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = d
	if 1 < uint64(d+-1) {
		goto h
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	i = float64(0)
	if base.F64_gt(h, i)|base.F64_lt(h, i) != 1 {
		goto b
	}
e:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r == 0 {
		goto i
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
j:
	m.G0 = b + 2160
	return
f:
	return
d:
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	o = Fn10129(m, b+64, 123504, 5)
	a = m.M
	f = base.F64_convert_i32_s(o)
	d = 2
	goto a
g:
	if e == 0 {
		f = c
		d = 0
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = t
	n = Fn10003(m, b+80)
	a = m.M
	if n == 0 {
		f = c
		d = e
		goto a
	}
	goto d
b:
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	q = Fn10129(m, b+32, 123520, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_s(q)
	goto e
h:
	if d == 0 {
		goto b
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	p = Fn10003(m, b+48)
	a = m.M
	if p != 0 {
		goto e
	}
	goto b
i:
	E = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto j
}
func Fn3558(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var n, a, o, p, d, e, q, r, f, g, h, s, t, u int32
	var v, w, i float64
	var j, x, y, k, z, A, B, c, l, C, D, E, F, G, H, I int64
	var J, K int64
	n = m.G0
	a = n - 2336
	m.G0 = a
	if 33030144 <= uint32(a+288) {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(o-(a+288)) < 131073 {
		goto b
	}
	Fn8678(m, a+288)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	d = *(*int32)(unsafe.Add(b, _consts[1]))
	e = d + l1
	v = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+272)) = v
	j = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = j
	x = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = x
	Fn10157(m, a+256, a+144, 721656, 5813304)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(e)))
	f = d + r
	y = int64(*(*uint8)(unsafe.Add(b, uint32(f)+4048)))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = y
	w = *(*float64)(unsafe.Add(b, uint32(f)+4040))
	*(*float64)(unsafe.Add(b, uint32(a)+240)) = w
	g = 0
	h = Fn10106(m, g, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+h))) = g
	i = base.F64_convert_i32_u(h)
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = i
	k = 72
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = k
	z = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = z
	A = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = A
	B = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = B
	Fn9212(m, a+224, a+128, a+112)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = i
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	l = 72
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = l
	C = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = E
	Fn9894(m, a+224, a+96, a+80, a+64, a+48)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a))) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = K
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	u = m.ExcPending
	if u == 0 {
		m.G0 = a + 2336
		return
	}
a:
	return
}
func Fn3588(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var f, b, g, h, i, d, j, k, l, n int32
	var c, e, o, p, q, r, s, t, u, v, w, x, y, z, A, B int64
	var C, D, E, F, G, H, I, J int64
	var K float64
	f = m.G0
	b = f - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(g-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	d = i + l1
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	K = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = K
	if e != 6 {
		goto c
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	Fn8974(m, b+176, b+64, b+48, b+32)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
d:
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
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
	m.G0 = b + 2256
	return
a:
	return
c:
	u = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = v
	Fn10157(m, b+160, b+144, 26152, 6244584)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	Fn9876(m, b+176, b+128, b+112, b+96, b+80)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto d
e:
	I = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	goto f
}
func Fn3612(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var h, a, i, j, k, c, l, n, o, p, q, r int32
	var s, t, u, v float64
	var d, w, x, e, y, f, z, g, A, B, C, D, E, F, G, H int64
	var I, J, K int64
	h = m.G0
	a = h - 2320
	m.G0 = a
	if 33030144 <= uint32(a+272) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(i-(a+272)) < 131073 {
		goto b
	}
	Fn8678(m, a+272)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(b, _consts[1]))
	c = k + l1
	s = *(*float64)(unsafe.Add(b, uint32(c)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+256)) = s
	d = int64(*(*uint8)(unsafe.Add(b, uint32(c)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	w = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = w
	Fn10157(m, a+240, a+128, 615224, 4630560)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(b, uint32(c)+408))
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = t
	x = int64(*(*uint8)(unsafe.Add(b, uint32(c)+176)))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = x
	u = *(*float64)(unsafe.Add(b, uint32(c)+168))
	*(*float64)(unsafe.Add(b, uint32(a)+224)) = u
	e = int64(*(*uint8)(unsafe.Add(b, uint32(c)+416)))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = e
	y = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = y
	Fn10157(m, a+192, a+112, 111736, 4630632)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	v = *(*float64)(unsafe.Add(b, uint32(c)+424))
	*(*float64)(unsafe.Add(b, uint32(a)+176)) = v
	f = int64(*(*uint8)(unsafe.Add(b, uint32(c)+432)))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = f
	z = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = z
	Fn10157(m, a+160, a+96, 111736, 4630704)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, _consts[6]))
	q = Fn10113(m, p+7473, l1)
	b = m.M
	g = 6
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = g
	*(*float64)(unsafe.Add(b, uint32(a)+144)) = base.F64_convert_i32_u(q)
	A = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = g
	K = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = K
	Fn9924(m, l0, a+80, a+64, a+48, a+32, a+16, a)
	b = m.M
	r = m.ExcPending
	if r == 0 {
		m.G0 = a + 2320
		return
	}
a:
	return
}
func Fn3702(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var n, a, o, p, d, e, q, r, f, g, h, s, t, u int32
	var v, w, i float64
	var j, x, y, k, z, A, B, c, l, C, D, E, F, G, H, I int64
	var J, K int64
	n = m.G0
	a = n - 2336
	m.G0 = a
	if 33030144 <= uint32(a+288) {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(o-(a+288)) < 131073 {
		goto b
	}
	Fn8678(m, a+288)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	d = *(*int32)(unsafe.Add(b, _consts[1]))
	e = d + l1
	v = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+272)) = v
	j = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = j
	x = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = x
	Fn10157(m, a+256, a+144, 721656, 5812872)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(e)))
	f = d + r
	y = int64(*(*uint8)(unsafe.Add(b, uint32(f)+uint32(_consts[29]))))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = y
	w = *(*float64)(unsafe.Add(b, uint32(f)+uint32(_consts[30])))
	*(*float64)(unsafe.Add(b, uint32(a)+240)) = w
	g = 0
	h = Fn10106(m, g, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+h))) = g
	i = base.F64_convert_i32_u(h)
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = i
	k = 72
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = k
	z = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = z
	A = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = A
	B = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = B
	Fn9212(m, a+224, a+128, a+112)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = i
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	l = 72
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = l
	C = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = E
	Fn9894(m, a+224, a+96, a+80, a+64, a+48)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a))) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = K
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	u = m.ExcPending
	if u == 0 {
		m.G0 = a + 2336
		return
	}
a:
	return
}
func Fn3806(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var e, a, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var c, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int64
	var I, J, K, d int64
	var L float64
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
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = c
	t = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = u
	Fn10157(m, a+176, a+112, 592104, 5910072)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(a)+184))
	if i != 72 {
		goto d
	}
	j = 0
	k = *(*int32)(unsafe.Add(b, _consts[1]))
	L = *(*float64)(unsafe.Add(b, uint32(a)+176))
	l = *(*int32)(unsafe.Add(b, uint32(k+base.I32_trunc_sat_f64_u(L))+12))
	if l == j {
		goto e
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = w
	Fn10157(m, a+160, a+48, 212544, 5910144)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = A
	Fn9881(m, a+128, a+32, a+16)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	s = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if s == 0 {
		goto f
	}
	J = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = J
	K = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = K
g:
	m.G0 = a + 2240
	return
a:
	return
d:
	D = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = E
	Fn10157(m, a+144, a+96, 212544, 6316584)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = I
	Fn9881(m, a+128, a+80, a+64)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto c
e:
	B = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a))) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = C
	Fn8734(m, a+128, a)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto c
f:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(b, uint32(l0))) = d
	goto g
}
func Fn3942(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[0]))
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
	k = *(*int32)(unsafe.Add(a, _consts[1]))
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
func Fn4139(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, b, k, l, n, o, p, q, r int32
	var c, g, f, h, i float64
	var e, s, t, u, v, d, w, x, y, z, A, B, C, D, E, F int64
	j = m.G0
	b = j - 2160
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+96)) < 131073 {
		goto c
	}
	Fn8678(m, b+96)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto f
	}
c:
	c = *(*float64)(unsafe.Add(a, uint32(l4)))
	e = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = c
	if 1 < uint64(e+-1) {
		goto g
	}
	g = float64(0)
	if base.F64_gt(c, g)|base.F64_lt(c, g) == 1 {
		goto d
	}
	f = c
	d = e
a:
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = d
	if 1 < uint64(d+-1) {
		goto h
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	i = float64(0)
	if base.F64_gt(h, i)|base.F64_lt(h, i) != 1 {
		goto b
	}
e:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r == 0 {
		goto i
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
j:
	m.G0 = b + 2160
	return
f:
	return
d:
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	o = Fn10129(m, b+64, 123504, 5)
	a = m.M
	f = base.F64_convert_i32_s(o)
	d = 2
	goto a
g:
	if e == 0 {
		f = c
		d = 0
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = t
	n = Fn10003(m, b+80)
	a = m.M
	if n == 0 {
		f = c
		d = e
		goto a
	}
	goto d
b:
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	q = Fn10129(m, b+32, 123520, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_s(q)
	goto e
h:
	if d == 0 {
		goto b
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	p = Fn10003(m, b+48)
	a = m.M
	if p != 0 {
		goto e
	}
	goto b
i:
	E = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto j
}
func Fn4141(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, p, q, r, s, c, t, u, v, w, x int32
	var d, y, z, A, e, B, C, D, f, E, F, G int64
	var g, h, H, i, j, I, J, k, l, n float64
	o = m.G0
	b = o - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(p-(b+144)) < 131073 {
		goto c
	}
	Fn8678(m, b+144)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	d = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	if 1 < uint64(d+-1) {
		goto f
	}
	g = *(*float64)(unsafe.Add(a, uint32(l2)))
	h = float64(0)
	if base.F64_gt(g, h)|base.F64_lt(g, h) == 1 {
		goto d
	}
b:
	m.G0 = b + 2192
	return
a:
	return
d:
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	c = s + l1
	H = *(*float64)(unsafe.Add(a, uint32(c)+280))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = H
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+288)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	D = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	Fn9878(m, b+96, b+48, b+32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if u != 2 {
		goto e
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+96))
	v = base.B2i32(base.I32_trunc_sat_f64_u(i) == 1)
	if v == 0 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(i) == 1 {
		goto g
	}
	j = float64(0)
h:
	n = j
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = n
	goto b
f:
	if d == 0 {
		goto b
	}
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	r = Fn10003(m, b+64)
	a = m.M
	if r == 0 {
		goto b
	}
	goto d
e:
	I = *(*float64)(unsafe.Add(a, uint32(c)+296))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = I
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+304)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	G = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	Fn9878(m, b+80, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+80))
	if base.I32_trunc_sat_f64_u(J) == 1 {
		goto j
	}
	k = float64(0)
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 2 {
		goto l
	}
	l = float64(0)
m:
	n = l
	goto i
g:
	j = float64(1)
	goto h
j:
	k = float64(1)
	goto k
l:
	l = k
	goto m
}
func Fn4156(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, c, e, n, o, p, f, d, q, g, r, s, t int32
	var u, v, w, x float64
	var h, y, z, A, B, C, D, E, i, F, G, H, I, J, K, L int64
	var N, O int64
	j = m.G0
	b = j - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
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
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	e = c + l1
	u = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = u
	h = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	y = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = y
	Fn10157(m, b+176, b+112, 216864, 5811072)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	Fn9881(m, l0, b+96, b+80)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	f = c + p
	D = int64(*(*uint8)(unsafe.Add(a, uint32(f)+3568)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = D
	v = *(*float64)(unsafe.Add(a, uint32(f)+3560))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = v
	w = *(*float64)(unsafe.Add(a, uint32(l2)))
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Fn9120(m, b+160, 2)
	a = m.M
	x = *(*float64)(unsafe.Add(a, uint32(b)+160))
	d = c + base.I32_trunc_sat_f64_u(x)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(E)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = w
	q = 1
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(q)
	g = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[31])))
	if g != 0 {
		goto c
	}
	r = Fn10115(m, 838736)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(r)
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	F = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	Fn9394(m, b+128, b+64, 2535504, b+48)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	I = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	L = *(*int64)(unsafe.Add(a, uint32(l0)))
	N = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = K
	Fn9951(m, b+128, b+32, b+16, b)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		m.G0 = b + 2256
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(g)
	goto d
}
func Fn4219(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, b, k, l, n, o, p, q, r int32
	var c, g, f, h, i float64
	var e, s, t, u, v, d, w, x, y, z, A, B, C, D, E, F int64
	j = m.G0
	b = j - 2160
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+96)) < 131073 {
		goto c
	}
	Fn8678(m, b+96)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto f
	}
c:
	c = *(*float64)(unsafe.Add(a, uint32(l4)))
	e = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = c
	if 1 < uint64(e+-1) {
		goto g
	}
	g = float64(0)
	if base.F64_gt(c, g)|base.F64_lt(c, g) == 1 {
		goto d
	}
	f = c
	d = e
a:
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = d
	if 1 < uint64(d+-1) {
		goto h
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	i = float64(0)
	if base.F64_gt(h, i)|base.F64_lt(h, i) != 1 {
		goto b
	}
e:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r == 0 {
		goto i
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
j:
	m.G0 = b + 2160
	return
f:
	return
d:
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	o = Fn10129(m, b+64, 123504, 5)
	a = m.M
	f = base.F64_convert_i32_s(o)
	d = 2
	goto a
g:
	if e == 0 {
		f = c
		d = 0
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = t
	n = Fn10003(m, b+80)
	a = m.M
	if n == 0 {
		f = c
		d = e
		goto a
	}
	goto d
b:
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	q = Fn10129(m, b+32, 123520, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_s(q)
	goto e
h:
	if d == 0 {
		goto b
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	p = Fn10003(m, b+48)
	a = m.M
	if p != 0 {
		goto e
	}
	goto b
i:
	E = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto j
}
func Fn4235(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, b, g, h, i, d, j, k, l, n int32
	var c, e, o, p, q, r, s, t, u, v, w, x, y, z, A, B int64
	var C, D, E, F, G, H, I, J int64
	var K float64
	f = m.G0
	b = f - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(g-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	d = i + l1
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	K = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = K
	if e != 6 {
		goto c
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	Fn8974(m, b+176, b+64, b+48, b+32)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
d:
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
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
	m.G0 = b + 2256
	return
a:
	return
c:
	u = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = v
	Fn10157(m, b+160, b+144, 26152, 6243432)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	Fn9876(m, b+176, b+128, b+112, b+96, b+80)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto d
e:
	I = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	goto f
}
func Fn4290(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, s, t, g, c, d, u, e, f, v, h, i, j, w, x int32
	var y, z, A, k int32
	var B, C, D, l, n float64
	var E, F, G, H, o, I, J, K, p, q, L, N, O, P int64
	r = m.G0
	b = r - 2160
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
		goto a
	}
b:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	B = *(*float64)(unsafe.Add(a, uint32(l1)))
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if E == 7 {
		goto d
	}
	d = g
e:
	if d == 0 {
		e = g
		goto f
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = u
f:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[32])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + v
	i = f & 65535
	j = i << 3
	F = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = F
	C = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = C
g:
	o = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	I = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	if base.I32_wrap_i64(o) != 72 {
		goto h
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+64))
	x = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(D))))
	n = base.F64_convert_i32_u(x)
i:
	k = base.F64_gt(n, float64(0))
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(k)
	m.G0 = b + 2160
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(B)
	goto e
c:
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	Fn9162(m, b+2144, b+48, 243488, 5480592)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto g
k:
	L = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	z = Fn10149(m, b+16, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = base.B2i32(z == 1)
	goto j
h:
	J = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	Fn9872(m, b+2144, b+32)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	p = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = 0
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = q
	if p != q {
		goto k
	}
	n = l
	goto i
}
func Fn4305(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, b, p, q, f, e, d, r, g, s, t, h, c, u, i, v int32
	var w int32
	var j, x, k, y, z, A, B, C, l, D, E, F int64
	var G, n, H, I float64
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
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	G = *(*float64)(unsafe.Add(a, uint32(l2)))
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	f = 2
	Fn9120(m, b+112, f)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*float64)(unsafe.Add(a, uint32(b)+112))
	d = e + base.I32_trunc_sat_f64_u(n)
	r = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(x)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = G
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4676845276512649216
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(f)
	g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[33])))
	if g != 0 {
		goto c
	}
	s = Fn10115(m, 864168)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(s)
	k = 72
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	y = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	Fn9394(m, b+80, b+48, 2571000, b+32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	H = *(*float64)(unsafe.Add(a, uint32(l3)))
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	C = *(*int64)(unsafe.Add(a, uint32(b)+120))
	h = 3
	Fn9120(m, l0, h)
	a = m.M
	I = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = e + base.I32_trunc_sat_f64_u(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(C)
	u = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(B)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4695665067289477120
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = n
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = H
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(h)
	i = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[34])))
	if i != 0 {
		goto e
	}
	v = Fn10115(m, 864200)
	a = m.M
	l = 72
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(v)
	D = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	Fn9394(m, b+80, b+16, 2571072, b)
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
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(g)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(i)
	goto f
}
func Fn4506(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, j, k, l, n, o, p int32
	var d, q, r, s, t, e, u, v, w, x, y, z, c, A, B, C int64
	var D, E, F, G, H, I, J int64
	var f, g float64
	h = m.G0
	b = h - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+224)) < 131073 {
		goto c
	}
	Fn8678(m, b+224)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	Fn9886(m, b+192, b+144, b+128)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(e+-1) {
		goto e
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+192))
	g = float64(0)
	if base.F64_gt(f, g)|base.F64_lt(f, g) == 1 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	Fn9881(m, b+208, b+64, b+48)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	Fn9901(m, b+160, b+32, b+16, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
f:
	m.G0 = b + 2272
	return
a:
	return
b:
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	Fn9900(m, l0, b+96, b+80)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto f
e:
	if e == 0 {
		goto d
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = v
	l = Fn10003(m, b+112)
	a = m.M
	if l == 0 {
		goto d
	}
	goto b
	goto b
}
func Fn4522(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, e, o, p, q, r, d int32
	var c, s, t, f, u, v, w, x, y, z, A, B, g, C, D int64
	var E, h, i float64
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
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	Fn10157(m, b+112, b+80, 268120, 6183888)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if f != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
c:
	m.G0 = b + 2208
	return
a:
	return
e:
	E = *(*float64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	e = base.B2i32(f != 7) | base.B2i32(base.I32_trunc_sat_f64_u(E) != 0)
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(e)
	if e != 1 {
		goto c
	}
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	Fn10157(m, b+144, b+64, 268120, 6183960)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	Fn10157(m, b+128, b+48, 111736, 6184032)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	Fn9886(m, b+96, b+32, b+16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+104))
	if 1 < uint64(g+-1) {
		goto f
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+96))
	i = float64(0)
	d = base.F64_gt(h, i) | base.F64_lt(h, i) ^ 1
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(d)
	goto c
f:
	if base.B2i32(g == 0) != 0 {
		d = 1
		goto d
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	r = Fn10003(m, b)
	a = m.M
	d = base.B2i32(r == 0)
	goto d
}
func Fn4537(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var h, b, i, j, k, l, n, o, p int32
	var d, e, c, f, g, q, r, s, t, u, v, w, x, y, z, A int64
	var B, C, D int64
	h = m.G0
	b = h - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+224)) < 131073 {
		goto b
	}
	Fn8678(m, b+224)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	k = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if k != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l5))) = 4607182418800017408
c:
	l = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if l != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l6))) = 0
d:
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	f = 7
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	g = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	Fn9121(m, b+208, b+128, b+112, b+96)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	v = *(*int64)(unsafe.Add(a, uint32(l6)))
	w = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	x = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	Fn4533(m, b+192, l1, b+80, b+64, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto e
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
f:
	m.G0 = b + 2272
	return
a:
	return
e:
	C = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	goto f
}
func Fn4604(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var f, b, g, h, i, d, j, k, l, n int32
	var c, e, o, p, q, r, s, t, u, v, w, x, y, z, A, B int64
	var C, D, E, F, G, H, I, J int64
	var K float64
	f = m.G0
	b = f - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(g-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	d = i + l1
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	K = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = K
	if e != 6 {
		goto c
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	Fn8974(m, b+176, b+64, b+48, b+32)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
d:
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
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
	m.G0 = b + 2256
	return
a:
	return
c:
	u = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = v
	Fn10157(m, b+160, b+144, 26152, 6244512)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	Fn9876(m, b+176, b+128, b+112, b+96, b+80)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto d
e:
	I = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	goto f
}
func Fn4676(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, b, l, n, c, d, o, p, q, e, r int32
	var f, g, s, t, u, v, w, h, x, y, z, A, B, C, D, E int64
	var F, G, H int64
	var I, i, j, J float64
	k = m.G0
	b = k - 2176
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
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
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = 4631952216750555136
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = g
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if s != g {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 2
	I = *(*float64)(unsafe.Add(a, uint32(l3)))
	c = base.F64_ge(I, float64(48))
	if c != 0 {
		goto f
	}
	i = float64(0)
g:
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = i
	if c != 0 {
		goto c
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r == 0 {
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
c:
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = 4633218854145753088
	h = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = h
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if x != h {
		goto j
	}
	J = *(*float64)(unsafe.Add(a, uint32(l3)))
	e = base.F64_le(J, float64(57))
k:
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(e)
	goto d
e:
	t = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	d = Fn10149(m, b+80, b+64)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 2
	if uint32(d) < 2 {
		goto l
	}
	j = float64(0)
m:
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = j
	if 1 < uint32(d) {
		goto d
	}
	goto c
f:
	i = float64(1)
	goto g
l:
	j = float64(1)
	goto m
j:
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	p = Fn10149(m, b+48, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = base.B2i32(p < 1)
	goto k
h:
	G = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	goto i
}
func Fn4832(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var l, a, n, o, p, q, d, r, s, t, u int32
	var v, w, e, x, y, z, A, B, f, c, g, h, i, j, C, D int64
	var k int64
	var E, F float64
	l = m.G0
	a = l - 2336
	m.G0 = a
	if 33030144 <= uint32(a+288) {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(n-(a+288)) < 131073 {
		goto b
	}
	Fn8678(m, a+288)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	v = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = v
	w = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = w
	Fn10157(m, a+272, a+128, 3152, 4428744)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, _consts[1]))
	d = q + l1
	E = *(*float64)(unsafe.Add(b, uint32(d)+168))
	*(*float64)(unsafe.Add(b, uint32(a)+256)) = E
	e = int64(*(*uint8)(unsafe.Add(b, uint32(d)+176)))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = e
	x = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = x
	Fn10157(m, a+240, a+112, 6328, 4428816)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = B
	Fn9164(m, a+224, a+96, a+80)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	F = *(*float64)(unsafe.Add(b, uint32(a)+224))
	if base.F64_eq(F, float64(0)) != 0 {
		goto c
	}
	f = 6
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = f
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	g = 7
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = g
	h = 4692637287144488960
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = h
	i = 195
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = c
	j = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	Fn9118(m, a+208, a+64, a+48, a+32, a+16)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a))) = D
	Fn10015(m, a)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	k = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(b, uint32(l0))) = k
	m.G0 = a + 2336
	return
}
func Fn4976(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var k, b, l, n, o, p, c, q, r, s int32
	var f, t, u, d, g, h, i, v, w, x, y, z, e, j, A, B int64
	var C, D, E, F, G int64
	var H, I float64
	k = m.G0
	b = k - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(l-(b+240)) < 131073 {
		goto b
	}
	Fn8678(m, b+240)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = u
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	c = p + l1
	q = Fn10129(m, b+160, 127784, 1)
	a = m.M
	if q == o {
		goto d
	}
	H = *(*float64)(unsafe.Add(a, uint32(c)+360))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = H
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	g = 4683517662825807872
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+368)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g
	v = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	Fn9933(m, l0, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	m.G0 = b + 2288
	return
a:
	return
d:
	I = *(*float64)(unsafe.Add(a, uint32(c)+280))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = I
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+288)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	A = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5089(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, t, u, v, w, g, c, d, x, e, f, y, h, i, j int32
	var z int32
	var k, l, A, B, n, C, D, E, F, G, H, o, p int64
	var q, r, I, J float64
	s = m.G0
	b = s - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(t-(b+128)) < 131073 {
		goto b
	}
	Fn8678(m, b+128)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	k = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	Fn9913(m, b+96, b+48, b+32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+104))
	if 1 < uint64(n+-1) {
		goto g
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+96))
	r = float64(0)
	if base.F64_gt(q, r)|base.F64_lt(q, r) == 1 {
		goto c
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
h:
	m.G0 = b + 2176
	return
a:
	return
c:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	I = *(*float64)(unsafe.Add(a, uint32(l1)))
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if E == 7 {
		goto i
	}
	d = g
j:
	if d == 0 {
		e = g
		goto k
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = x
k:
	if e == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[35])))
	if int32(uint32(f)>>16) != e {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + y
	i = f & 65535
	j = i << 3
	F = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	J = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = J
f:
	o = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	goto h
g:
	if n == 0 {
		goto d
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	w = Fn10003(m, b+16)
	a = m.M
	if w == 0 {
		goto d
	}
	goto c
i:
	d = base.I32_trunc_sat_f64_u(I)
	goto j
e:
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	Fn9162(m, b+64, b, 450688, 4007832)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn5100(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var p, b, q, r, g, e, d, s, t, h, u, v, w int32
	var f, i, j, k, l, x, n, c, o, y, z, A int64
	var B, C, D, E, F float64
	p = m.G0
	b = p - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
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
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	e = Fn10114(m, l1, 4)
	a = m.M
	d = g + e
	B = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = B
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(i)
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto c
	}
	Fn10056(m, e)
	a = m.M
c:
	C = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = C
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(j)
	if uint32(base.I32_wrap_i64(j)) < 3 {
		goto d
	}
	Fn10056(m, e)
	a = m.M
d:
	D = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = D
	k = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto e
	}
	Fn10056(m, e)
	a = m.M
e:
	E = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = E
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(l)
	if uint32(base.I32_wrap_i64(l)) < 3 {
		goto f
	}
	Fn10056(m, e)
	a = m.M
f:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(g+s)))
	h = g + t
	x = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[36]))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = x
	F = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[37])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = F
	u = *(*int32)(unsafe.Add(a, _consts[6]))
	v = Fn10113(m, u+5987, e)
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
func Fn5367(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, b, r, s, h, c, i, d, t, e, g, u, j, k, l, v int32
	var w, x int32
	var n, y, z, A, B, C, o, p, f, D, E, F, G, H, I, J int64
	var K int64
	var L, N, O float64
	q = m.G0
	b = q - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(r-(b+176)) < 131073 {
		goto b
	}
	Fn8678(m, b+176)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = n
	h = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	i = c + l1
	y = int64(*(*uint8)(unsafe.Add(a, uint32(i)+224)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = y
	L = *(*float64)(unsafe.Add(a, uint32(i)+216))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = L
	N = *(*float64)(unsafe.Add(a, uint32(l3)))
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if z == 7 {
		goto d
	}
	d = h
e:
	if d == 0 {
		e = h
		goto f
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = t
f:
	if e == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[38])))
	if int32(uint32(g)>>16) != e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	j = c + u
	k = g & 65535
	l = k << 3
	A = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	O = *(*float64)(unsafe.Add(a, uint32(j+l+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = O
g:
	o = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = p
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	D = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	Fn9870(m, b+128, b+64, b+48, b+32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if x == 0 {
		goto h
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn10004(m, l0, b+16, b)
	a = m.M
i:
	m.G0 = b + 2224
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(N)
	goto e
c:
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	Fn9162(m, b+112, b+80, 214592, 3678792)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto g
h:
	J = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	goto i
}
func Fn5504(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var n, a, o, p, d, e, q, r, f, g, h, s, t, u int32
	var v, w, i float64
	var j, x, y, k, z, A, B, c, l, C, D, E, F, G, H, I int64
	var J, K int64
	n = m.G0
	a = n - 2336
	m.G0 = a
	if 33030144 <= uint32(a+288) {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(o-(a+288)) < 131073 {
		goto b
	}
	Fn8678(m, a+288)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	d = *(*int32)(unsafe.Add(b, _consts[1]))
	e = d + l1
	v = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+272)) = v
	j = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = j
	x = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = x
	Fn10157(m, a+256, a+144, 721656, 5812584)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(e)))
	f = d + r
	y = int64(*(*uint8)(unsafe.Add(b, uint32(f)+uint32(_consts[39]))))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = y
	w = *(*float64)(unsafe.Add(b, uint32(f)+uint32(_consts[40])))
	*(*float64)(unsafe.Add(b, uint32(a)+240)) = w
	g = 0
	h = Fn10106(m, g, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+h))) = g
	i = base.F64_convert_i32_u(h)
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = i
	k = 72
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = k
	z = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = z
	A = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = A
	B = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = B
	Fn9212(m, a+224, a+128, a+112)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = i
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	l = 72
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = l
	C = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = E
	Fn9894(m, a+224, a+96, a+80, a+64, a+48)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a))) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = K
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	u = m.ExcPending
	if u == 0 {
		m.G0 = a + 2336
		return
	}
a:
	return
}
func Fn5846(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, n, o, f, g, c, p, q, r, s, d, t, u, h int32
	var v, w, x int32
	var e, i, y, z, j, A, B, C, D, E, F, G, H, I, J int64
	var K, L, N float64
	k = m.G0
	b = k - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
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
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	o = 0
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	g = Fn10114(m, o, 2)
	a = m.M
	c = f + g
	K = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = K
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(i)
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto c
	}
	Fn10056(m, g)
	a = m.M
c:
	p = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	Fn10157(m, b+144, b+80, 217536, 5384688)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[6]))
	s = Fn10113(m, r+8532, g)
	a = m.M
	Fn9120(m, b+128, 2)
	a = m.M
	L = *(*float64)(unsafe.Add(a, uint32(b)+128))
	d = f + base.I32_trunc_sat_f64_u(L)
	t = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(t)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = base.F64_convert_i32_u(s)
	u = 1
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(u)
	h = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[41])))
	if h != 0 {
		goto d
	}
	v = Fn10115(m, 703904)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(v)
	j = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	A = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	Fn9394(m, b+96, b+64, 2464368, b+48)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
e:
	D = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	H = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	Fn9870(m, b+96, b+32, b+16, b)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		J = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
		N = *(*float64)(unsafe.Add(a, uint32(c)+24))
		*(*float64)(unsafe.Add(a, uint32(l0))) = N
		m.G0 = b + 2208
		return
	}
a:
	return
d:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(h)
	goto e
}
func Fn6091(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var n, a, o, p, d, e, q, r, f, g, h, s, t, u int32
	var v, w, i float64
	var j, x, y, k, z, A, B, c, l, C, D, E, F, G, H, I int64
	var J, K int64
	n = m.G0
	a = n - 2336
	m.G0 = a
	if 33030144 <= uint32(a+288) {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(o-(a+288)) < 131073 {
		goto b
	}
	Fn8678(m, a+288)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	d = *(*int32)(unsafe.Add(b, _consts[1]))
	e = d + l1
	v = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+272)) = v
	j = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = j
	x = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = x
	Fn10157(m, a+256, a+144, 721656, 5814168)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(e)))
	f = d + r
	y = int64(*(*uint8)(unsafe.Add(b, uint32(f)+uint32(_consts[42]))))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = y
	w = *(*float64)(unsafe.Add(b, uint32(f)+uint32(_consts[43])))
	*(*float64)(unsafe.Add(b, uint32(a)+240)) = w
	g = 0
	h = Fn10106(m, g, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+h))) = g
	i = base.F64_convert_i32_u(h)
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = i
	k = 72
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = k
	z = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = z
	A = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = A
	B = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = B
	Fn9212(m, a+224, a+128, a+112)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = i
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	l = 72
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = l
	C = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = E
	Fn9894(m, a+224, a+96, a+80, a+64, a+48)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a))) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = K
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	u = m.ExcPending
	if u == 0 {
		m.G0 = a + 2336
		return
	}
a:
	return
}
func Fn6094(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, p, q, r, s, t, u, v, c, d, w int32
	var e, f, x, y, z, A, B, C, g, D, E, F, G, h, i int64
	var j, k, l, n float64
	o = m.G0
	b = o - 2160
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(p-(b+96)) < 131073 {
		goto c
	}
	Fn8678(m, b+96)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(f+-1) {
		goto f
	}
	j = *(*float64)(unsafe.Add(a, uint32(l2)))
	k = float64(0)
	if base.F64_gt(j, k)|base.F64_lt(j, k) == 1 {
		goto d
	}
a:
	c = 0
	d = Fn10106(m, c, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(d)
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(d+w))) = c
g:
	m.G0 = b + 2160
	return
b:
	return
d:
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	Fn10157(m, b+80, b+48, 6856, 5867880)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	Fn6092(m, b+2144, b+32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	if 1 < uint64(g+-1) {
		goto h
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	n = float64(0)
	if base.F64_gt(l, n)|base.F64_lt(l, n) != 1 {
		goto a
	}
e:
	F = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10157(m, b+2144, b, 710344, 5867952)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	i = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	goto g
f:
	if f == 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	r = Fn10003(m, b+64)
	a = m.M
	if r == 0 {
		goto a
	}
	goto d
h:
	if g == 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	u = Fn10003(m, b+16)
	a = m.M
	if u == 0 {
		goto a
	}
	goto e
	goto e
}
func Fn6205(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var k, a, l, n, d, c, o, e, p, q, r, s int32
	var t, u, v, w float64
	var x, f, y, z, A, g, h, B, C, D, E, i, j, F, G, H int64
	var I, J, K int64
	k = m.G0
	a = k - 2320
	m.G0 = a
	if 33030144 <= uint32(a+272) {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(l-(a+272)) < 131073 {
		goto b
	}
	Fn8678(m, a+272)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	d = *(*int32)(unsafe.Add(b, _consts[1]))
	c = d + l1
	o = *(*int32)(unsafe.Add(b, uint32(c)))
	e = d + o
	t = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+240)) = t
	x = int64(*(*uint8)(unsafe.Add(b, uint32(c)+64)))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = x
	u = *(*float64)(unsafe.Add(b, uint32(c)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+256)) = u
	f = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = f
	y = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = y
	Fn10157(m, a+224, a+128, 376, 3216624)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = A
	Fn8763(m, a+160, a+112)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = g
	h = 4688551914252533760
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = g
	B = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = E
	Fn9218(m, a+208, a+96, a+80, a+64)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	v = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+192)) = v
	w = *(*float64)(unsafe.Add(b, uint32(c)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+176)) = w
	i = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = i
	j = int64(*(*uint8)(unsafe.Add(b, uint32(c)+32)))
	F = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = j
	J = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a))) = K
	Fn9876(m, l0, a+48, a+32, a+16, a)
	b = m.M
	s = m.ExcPending
	if s == 0 {
		m.G0 = a + 2320
		return
	}
a:
	return
}
func Fn6233(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var n, a, o, p, d, e, q, r, f, g, h, s, t, u int32
	var v, w, i float64
	var j, x, y, k, z, A, B, c, l, C, D, E, F, G, H, I int64
	var J, K int64
	n = m.G0
	a = n - 2336
	m.G0 = a
	if 33030144 <= uint32(a+288) {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(o-(a+288)) < 131073 {
		goto b
	}
	Fn8678(m, a+288)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	d = *(*int32)(unsafe.Add(b, _consts[1]))
	e = d + l1
	v = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+272)) = v
	j = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = j
	x = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = x
	Fn10157(m, a+256, a+144, 721656, 5835984)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(e)))
	f = d + r
	y = int64(*(*uint8)(unsafe.Add(b, uint32(f)+uint32(_consts[44]))))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = y
	w = *(*float64)(unsafe.Add(b, uint32(f)+uint32(_consts[45])))
	*(*float64)(unsafe.Add(b, uint32(a)+240)) = w
	g = 0
	h = Fn10106(m, g, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+h))) = g
	i = base.F64_convert_i32_u(h)
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = i
	k = 72
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = k
	z = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = z
	A = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = A
	B = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = B
	Fn9212(m, a+224, a+128, a+112)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = i
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	l = 72
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = l
	C = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = E
	Fn9894(m, a+224, a+96, a+80, a+64, a+48)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a))) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = K
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	u = m.ExcPending
	if u == 0 {
		m.G0 = a + 2336
		return
	}
a:
	return
}
func Fn6309(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var h, a, i, j, k, c, l, n, o, p, q, r int32
	var s, t, u, v float64
	var d, w, x, e, y, f, z, g, A, B, C, D, E, F, G, H int64
	var I, J, K int64
	h = m.G0
	a = h - 2320
	m.G0 = a
	if 33030144 <= uint32(a+272) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(i-(a+272)) < 131073 {
		goto b
	}
	Fn8678(m, a+272)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(b, _consts[1]))
	c = k + l1
	s = *(*float64)(unsafe.Add(b, uint32(c)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+256)) = s
	d = int64(*(*uint8)(unsafe.Add(b, uint32(c)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	w = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = w
	Fn10157(m, a+240, a+128, 615224, 4628328)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(b, uint32(c)+360))
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = t
	x = int64(*(*uint8)(unsafe.Add(b, uint32(c)+176)))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = x
	u = *(*float64)(unsafe.Add(b, uint32(c)+168))
	*(*float64)(unsafe.Add(b, uint32(a)+224)) = u
	e = int64(*(*uint8)(unsafe.Add(b, uint32(c)+368)))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = e
	y = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = y
	Fn10157(m, a+192, a+112, 111736, 4628400)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	v = *(*float64)(unsafe.Add(b, uint32(c)+376))
	*(*float64)(unsafe.Add(b, uint32(a)+176)) = v
	f = int64(*(*uint8)(unsafe.Add(b, uint32(c)+384)))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = f
	z = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = z
	Fn10157(m, a+160, a+96, 111736, 4628472)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, _consts[6]))
	q = Fn10113(m, p+7471, l1)
	b = m.M
	g = 6
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = g
	*(*float64)(unsafe.Add(b, uint32(a)+144)) = base.F64_convert_i32_u(q)
	A = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = g
	K = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = K
	Fn9924(m, l0, a+80, a+64, a+48, a+32, a+16, a)
	b = m.M
	r = m.ExcPending
	if r == 0 {
		m.G0 = a + 2320
		return
	}
a:
	return
}
func Fn6621(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var l, b, n, o, p, e, q, r, s, t int32
	var u float64
	var f, v, c, g, d, h, w, x, i, j, y, z, A, B, C, D int64
	var k int64
	l = m.G0
	b = l - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(n-(b+240)) < 131073 {
		goto b
	}
	Fn8678(m, b+240)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	e = p + l1
	u = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = u
	f = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	v = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = v
	Fn10157(m, b+208, b+112, 6328, 2884992)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	g = 4686173533162700800
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	d = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	h = 4686174357796421632
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
	w = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	Fn9876(m, b+144, b+96, b+80, b+64, b+48)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = 4682022327012032512
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn6317(m, b+144, l1, b+32, b+16, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if t == 0 {
		goto c
	}
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
d:
	m.G0 = b + 2288
	return
a:
	return
c:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	goto d
}
func Fn6622(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var l, b, n, o, p, e, q, r, s, t int32
	var u float64
	var f, v, c, g, d, h, w, x, i, j, y, z, A, B, C, D int64
	var k int64
	l = m.G0
	b = l - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(n-(b+240)) < 131073 {
		goto b
	}
	Fn8678(m, b+240)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	e = p + l1
	u = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = u
	f = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	v = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = v
	Fn10157(m, b+208, b+112, 6328, 2887512)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	g = 4686208717534789632
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	d = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	h = 4686207892901068800
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
	w = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	Fn9876(m, b+144, b+96, b+80, b+64, b+48)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = 4682086648442257408
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn6317(m, b+144, l1, b+32, b+16, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if t == 0 {
		goto c
	}
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
d:
	m.G0 = b + 2288
	return
a:
	return
c:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	goto d
}
func Fn6623(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var l, b, n, o, p, e, q, r, s, t int32
	var u float64
	var f, v, c, g, d, h, w, x, i, j, y, z, A, B, C, D int64
	var k int64
	l = m.G0
	b = l - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(n-(b+240)) < 131073 {
		goto b
	}
	Fn8678(m, b+240)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	e = p + l1
	u = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = u
	f = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	v = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = v
	Fn10157(m, b+208, b+112, 6328, 2887728)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	g = 4686210366802231296
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	d = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	h = 4686209542168510464
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
	w = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	Fn9876(m, b+144, b+96, b+80, b+64, b+48)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = 4682091046488768512
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn6317(m, b+144, l1, b+32, b+16, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if t == 0 {
		goto c
	}
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
d:
	m.G0 = b + 2288
	return
a:
	return
c:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	goto d
}
func Fn6624(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var l, b, n, o, p, e, q, r, s, t int32
	var u float64
	var f, v, c, g, d, h, w, x, i, j, y, z, A, B, C, D int64
	var k int64
	l = m.G0
	b = l - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(n-(b+240)) < 131073 {
		goto b
	}
	Fn8678(m, b+240)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	e = p + l1
	u = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = u
	f = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	v = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = v
	Fn10157(m, b+208, b+112, 6328, 2888160)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	g = 4686215039726649344
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	d = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	h = 4686214215092928512
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
	w = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	Fn9876(m, b+144, b+96, b+80, b+64, b+48)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = 4682101491849232384
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn6317(m, b+144, l1, b+32, b+16, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if t == 0 {
		goto c
	}
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
d:
	m.G0 = b + 2288
	return
a:
	return
c:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	goto d
}
func Fn6625(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var l, b, n, o, p, e, q, r, s, t int32
	var u float64
	var f, v, c, g, d, h, w, x, i, j, y, z, A, B, C, D int64
	var k int64
	l = m.G0
	b = l - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(n-(b+240)) < 131073 {
		goto b
	}
	Fn8678(m, b+240)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	e = p + l1
	u = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = u
	f = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	v = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = v
	Fn10157(m, b+208, b+112, 6328, 2884344)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	g = 4686165561703399424
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	d = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	h = 4686130927087124480
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
	w = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	Fn9876(m, b+144, b+96, b+80, b+64, b+48)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = 4685345326029078528
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn6317(m, b+144, l1, b+32, b+16, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if t == 0 {
		goto c
	}
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
d:
	m.G0 = b + 2288
	return
a:
	return
c:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	goto d
}
func Fn6658(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var k, a, l, n, o, p, e, q, r, s int32
	var c, f, t, u, d, g, v, w, x, y, z, A, B, C, h, i int64
	var j int64
	var D, E float64
	k = m.G0
	a = k - 2272
	m.G0 = a
	if 33030144 <= uint32(a+224) {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(l-(a+224)) < 131073 {
		goto b
	}
	Fn8678(m, a+224)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	f = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if f == c {
		goto c
	}
	if f != 7 {
		goto e
	}
	D = *(*float64)(unsafe.Add(b, uint32(l2)))
	if base.I32_trunc_sat_f64_u(D) == 0 {
		goto c
	}
e:
	t = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = u
	Fn10157(m, a+208, a+64, 227760, 2955840)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, _consts[1]))
	e = p + l1
	E = *(*float64)(unsafe.Add(b, uint32(e)+40))
	*(*float64)(unsafe.Add(b, uint32(a)+192)) = E
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = d
	g = int64(*(*uint8)(unsafe.Add(b, uint32(e)+48)))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = d
	v = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = x
	Fn9870(m, a+176, a+48, a+32, a+16)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+184))
	if y&4294967167 != 67 {
		goto f
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = A
d:
	h = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = h
	i = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = i
	j = 195
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = 4687068810505617408
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = 4682408805349195776
	Fn10143(m, l0, 3, a+80)
	b = m.M
	m.G0 = a + 2272
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	B = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a))) = C
	Fn9072(m, a+128, a)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn6666(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var k, a, l, n, d, c, o, e, p, q, r, s int32
	var t, u, v, w float64
	var x, f, y, z, A, g, h, B, C, D, E, i, j, F, G, H int64
	var I, J, K int64
	k = m.G0
	a = k - 2320
	m.G0 = a
	if 33030144 <= uint32(a+272) {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(l-(a+272)) < 131073 {
		goto b
	}
	Fn8678(m, a+272)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	d = *(*int32)(unsafe.Add(b, _consts[1]))
	c = d + l1
	o = *(*int32)(unsafe.Add(b, uint32(c)))
	e = d + o
	t = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+240)) = t
	x = int64(*(*uint8)(unsafe.Add(b, uint32(c)+64)))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = x
	u = *(*float64)(unsafe.Add(b, uint32(c)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+256)) = u
	f = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = f
	y = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = y
	Fn10157(m, a+224, a+128, 376, 3604632)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = A
	Fn8763(m, a+160, a+112)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = g
	h = 4688551914252533760
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = g
	B = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = E
	Fn9218(m, a+208, a+96, a+80, a+64)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	v = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+192)) = v
	w = *(*float64)(unsafe.Add(b, uint32(c)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+176)) = w
	i = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = i
	j = int64(*(*uint8)(unsafe.Add(b, uint32(c)+32)))
	F = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = j
	J = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a))) = K
	Fn9876(m, l0, a+48, a+32, a+16, a)
	b = m.M
	s = m.ExcPending
	if s == 0 {
		m.G0 = a + 2320
		return
	}
a:
	return
}
func Fn6896(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, s, h, c, d, t, e, g, u, i, j, k, v, w int32
	var x int32
	var f, y, z, A, B, l, n, C, D, E, F, o, p, G, H, I int64
	var J int64
	var K, L, N float64
	q = m.G0
	b = q - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(r-(b+144)) < 131073 {
		goto b
	}
	Fn8678(m, b+144)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	h = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	K = *(*float64)(unsafe.Add(a, uint32(l1)))
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if y == 7 {
		goto e
	}
	d = h
f:
	if d == 0 {
		e = h
		goto g
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = t
g:
	if e == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[46])))
	if int32(uint32(g)>>16) != e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	i = c + u
	j = g & 65535
	k = j << 3
	z = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	L = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = L
h:
	l = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	Fn9870(m, b+128, b+48, b+32, b+16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if o == 0 {
		goto i
	}
	if o != 7 {
		goto d
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+128))
	if base.I32_trunc_sat_f64_u(N) != 0 {
		goto d
	}
i:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
j:
	m.G0 = b + 2192
	return
a:
	return
e:
	d = base.I32_trunc_sat_f64_u(K)
	goto f
c:
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	Fn9162(m, b+80, b+64, 433120, 3737256)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto h
d:
	G = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	Fn10157(m, b+96, b, 183536, 3737328)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	goto j
}
func Fn6959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o, p, q, r, s, t, u int32
	var v, w float64
	var d, x, e, f, y, z, A, B, C, D, E, F, g, G, H, I int64
	var J, h int64
	i = m.G0
	b = i - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(j-(b+192)) < 131073 {
		goto b
	}
	Fn8678(m, b+192)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	c = l + l1
	v = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[4])))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = v
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[5]))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	x = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = x
	Fn10157(m, b+160, b+112, 127168, 5587368)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	f = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	y = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	Fn9876(m, b+128, b+96, b+80, b+64, b+48)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	Fn10157(m, b+128, b+32, 721928, 5587440)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	w = *(*float64)(unsafe.Add(a, uint32(b)+128))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = w
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[6]))
	s = Fn10113(m, r+6228, q)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(s)
	if base.I32_wrap_i64(g) != 0 {
		goto c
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
c:
	G = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	Fn9166(m, b+144, b+16, 244040, b, 5587512, 1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = b + 2240
	return
}
func Fn7094(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, b, i, j, k, d, l, n, o, p, q int32
	var c, e, r, s, t, u, v, f, g, w, x, y, z, A, B, C int64
	var D, E, F, G, H int64
	var I, J float64
	h = m.G0
	b = h - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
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
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	d = k + l1
	I = *(*float64)(unsafe.Add(a, uint32(d)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = I
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	r = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = r
	Fn10157(m, b+160, b+96, 6328, 3674760)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	Fn9878(m, b+192, b+80, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if f == 0 {
		goto d
	}
	if f != 7 {
		goto c
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+192))
	if base.I32_trunc_sat_f64_u(J) != 0 {
		goto c
	}
d:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g
e:
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q == 0 {
		goto f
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
g:
	m.G0 = b + 2256
	return
a:
	return
c:
	w = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	Fn10157(m, b+128, b+48, 318152, 3674832)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn10157(m, b+112, b+32, 97080, 3674904)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = B
	goto e
f:
	G = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	goto g
}
func Fn7190(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, n, o, c, f, p, q, g, d, r, h, s, t, u, v int32
	var i, w, x, j, y, z, A, k, B, e, C, D, E, F, G, H int64
	var I, J, K, L float64
	l = m.G0
	b = l - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(n-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = i
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	f = c + l1
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(c+p)))
	g = c + q
	w = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = w
	I = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = I
	J = *(*float64)(unsafe.Add(a, uint32(l2)))
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Fn9120(m, b+176, 2)
	a = m.M
	K = *(*float64)(unsafe.Add(a, uint32(b)+176))
	d = c + base.I32_trunc_sat_f64_u(K)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(x)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = J
	r = 1
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(r)
	h = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[47])))
	if h != 0 {
		goto c
	}
	s = Fn10115(m, 726816)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(s)
	j = 72
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	y = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	Fn9394(m, b+160, b+96, 2484312, b+80)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	L = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = L
	k = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	B = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	Fn10157(m, b+144, b+64, 430584, 5500104)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	C = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		m.G0 = b + 2256
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(h)
	goto d
}
func Fn7240(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, n, o int32
	var p, q, c, d, r, s, e, t, f, g, u, v, h, i, w, x int64
	var y float64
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
		goto c
	}
b:
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	Fn8719(m, b+160, b+96)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if base.F64_eq(y, float64(0)) != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o == 0 {
		goto e
	}
	c = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	d = 4683572088651382784
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	r = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	Fn10004(m, l0, b+16, b)
	a = m.M
a:
	m.G0 = b + 2224
	return
c:
	return
d:
	e = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	t = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if t&4294967167 != 67 {
		goto f
	}
	if e == 0 {
		goto g
	}
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	g = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	Fn10004(m, l0, b+48, b+32)
	a = m.M
	goto a
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4683572088651382784
	goto a
f:
	if e == 0 {
		goto h
	}
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	i = 4689017419987943424
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4658498825491578880
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4689017419987943424
	goto a
}
func Fn7265(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, b, r, s, i, d, e, t, f, h, u, j, k, l, v, n int32
	var w, x int32
	var g, y, z, A, B, C, c, o, D, E, F, G, H, I, J, K int64
	var L int64
	var N, p float64
	q = m.G0
	b = q - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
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
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g
	i = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	N = *(*float64)(unsafe.Add(a, uint32(l1)))
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if y == 7 {
		goto f
	}
	e = i
g:
	if e == 0 {
		f = i
		goto h
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = t
h:
	if f == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[48])))
	if int32(uint32(h)>>16) != f {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	j = d + u
	k = h & 65535
	l = k << 3
	z = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	n = j + l + h&65528 + 8
	c = z
i:
	if c == 0 {
		goto j
	}
	p = *(*float64)(unsafe.Add(a, uint32(n)))
	if c != 7 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(p) != 0 {
		goto d
	}
j:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
e:
	m.G0 = b + 2176
	return
a:
	return
f:
	e = base.I32_trunc_sat_f64_u(N)
	goto g
c:
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	Fn9162(m, b+112, b+80, 317016, 3738192)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+120))
	n = b + 112
	c = C
	goto i
d:
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	D = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	Fn10157(m, b+96, b+64, 433872, 3738264)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn7272(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, b, g, h, i, d, j, k, l, n int32
	var c, e, o, p, q, r, s, t, u, v, w, x, y, z, A, B int64
	var C, D, E, F, G, H, I, J int64
	var K float64
	f = m.G0
	b = f - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(g-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	d = i + l1
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	K = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = K
	if e != 6 {
		goto c
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	Fn8974(m, b+176, b+64, b+48, b+32)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
d:
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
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
	m.G0 = b + 2256
	return
a:
	return
c:
	u = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = v
	Fn10157(m, b+160, b+144, 26152, 6243720)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	Fn9876(m, b+176, b+128, b+112, b+96, b+80)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto d
e:
	I = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	goto f
}
func Fn7300(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, p, q, r int32
	var d, e, s, t, u, v, w, f, g, h, i, c, j, k, x, y int64
	var z, A, B, C int64
	var D float64
	l = m.G0
	b = l - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(n-(b+256)) < 131073 {
		goto b
	}
	Fn8678(m, b+256)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	e = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if e == d {
		goto e
	}
	if e != 7 {
		goto c
	}
	D = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(D) != 0 {
		goto c
	}
e:
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if s&4294967167 != 67 {
		goto f
	}
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = u
d:
	f = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = g
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 4688991306586783744
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 4688991581464690688
	Fn10143(m, b+224, 3, b+160)
	a = m.M
	i = 6
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	j = 7
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	k = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	x = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	Fn9118(m, b+144, b+64, b+48, b+32, b+16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	Fn10015(m, b)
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
c:
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	m.G0 = b + 2304
	return
f:
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	Fn9072(m, b+208, b+80)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn7303(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var k, a, l, n, d, c, o, e, p, q, r, s int32
	var t, u, v, w float64
	var x, f, y, z, A, g, h, B, C, D, E, i, j, F, G, H int64
	var I, J, K int64
	k = m.G0
	a = k - 2320
	m.G0 = a
	if 33030144 <= uint32(a+272) {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(l-(a+272)) < 131073 {
		goto b
	}
	Fn8678(m, a+272)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	d = *(*int32)(unsafe.Add(b, _consts[1]))
	c = d + l1
	o = *(*int32)(unsafe.Add(b, uint32(c)))
	e = d + o
	t = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+240)) = t
	x = int64(*(*uint8)(unsafe.Add(b, uint32(c)+64)))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = x
	u = *(*float64)(unsafe.Add(b, uint32(c)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+256)) = u
	f = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = f
	y = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = y
	Fn10157(m, a+224, a+128, 376, 3600600)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = A
	Fn8763(m, a+160, a+112)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = g
	h = 4688551914252533760
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = g
	B = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = E
	Fn9218(m, a+208, a+96, a+80, a+64)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	v = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+192)) = v
	w = *(*float64)(unsafe.Add(b, uint32(c)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+176)) = w
	i = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = i
	j = int64(*(*uint8)(unsafe.Add(b, uint32(c)+32)))
	F = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = j
	J = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a))) = K
	Fn9876(m, l0, a+48, a+32, a+16, a)
	b = m.M
	s = m.ExcPending
	if s == 0 {
		m.G0 = a + 2320
		return
	}
a:
	return
}
func Fn7397(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, n, o, h, c, d, p, e, g, q, i, j, k, r, s int32
	var t, u int32
	var f, v, w, x, y, z, A, B, C, D, E, F, G, H, I, J int64
	var K int64
	var L, N float64
	l = m.G0
	b = l - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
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
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	h = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	L = *(*float64)(unsafe.Add(a, uint32(l1)))
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if v == 7 {
		goto e
	}
	d = h
f:
	if d == 0 {
		e = h
		goto g
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = p
g:
	if e == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[49])))
	if int32(uint32(g)>>16) != e {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	i = c + q
	j = g & 65535
	k = j << 3
	w = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = w
	N = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = N
d:
	z = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	Fn10157(m, b+128, b+64, 128032, 3093000)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	Fn10157(m, b+112, b+48, 128016, 3093072)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	J = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		m.G0 = b + 2208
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
	Fn9162(m, b+96, b+80, 269176, 3092928)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn7492(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var g, b, d, h, i, j, k, l, n, o, p, q, r int32
	var c, e, s, t, u, v, w, x, y, z, A, B, C, D, E, F int64
	var G, H, f int64
	var I float64
	g = m.G0
	b = g - 4256
	m.G0 = b
	d = 33030144
	if uint32(d) <= uint32(b+160) {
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
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	if uint32(d) <= uint32(b+2208) {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(j-(b+2208)) < 131073 {
		goto c
	}
	Fn8678(m, b+2208)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	e = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if e == 0 {
		goto d
	}
	if e != 7 {
		goto e
	}
	I = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(I) == 0 {
		goto d
	}
e:
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	Fn10157(m, b+144, b+96, 439760, 3768360)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	Fn10157(m, b+128, b+80, 439776, 3768432)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	Fn7479(m, b+112, b, b+64, b+48)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	F = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	Fn9873(m, b+2208, b+32, b+16, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q == 0 {
		goto f
	}
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
g:
	m.G0 = b + 4256
	return
a:
	return
d:
	Fn10017(m, 42, 96968)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	goto g
}
func Fn7510(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var n, a, o, p, d, e, q, r, f, g, h, s, t, u int32
	var v, w, i float64
	var j, x, y, k, z, A, B, c, l, C, D, E, F, G, H, I int64
	var J, K int64
	n = m.G0
	a = n - 2336
	m.G0 = a
	if 33030144 <= uint32(a+288) {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(o-(a+288)) < 131073 {
		goto b
	}
	Fn8678(m, a+288)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	d = *(*int32)(unsafe.Add(b, _consts[1]))
	e = d + l1
	v = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+272)) = v
	j = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = j
	x = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = x
	Fn10157(m, a+256, a+144, 721656, 5812728)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(e)))
	f = d + r
	y = int64(*(*uint8)(unsafe.Add(b, uint32(f)+3696)))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = y
	w = *(*float64)(unsafe.Add(b, uint32(f)+3688))
	*(*float64)(unsafe.Add(b, uint32(a)+240)) = w
	g = 0
	h = Fn10106(m, g, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+h))) = g
	i = base.F64_convert_i32_u(h)
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = i
	k = 72
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = k
	z = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = z
	A = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = A
	B = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = B
	Fn9212(m, a+224, a+128, a+112)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = i
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	l = 72
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = l
	C = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = E
	Fn9894(m, a+224, a+96, a+80, a+64, a+48)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a))) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = K
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	u = m.ExcPending
	if u == 0 {
		m.G0 = a + 2336
		return
	}
a:
	return
}
func Fn7566(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var h, a, i, j, k, c, l, n, o, p, q, r int32
	var s, t, u, v float64
	var d, w, x, e, y, f, z, g, A, B, C, D, E, F, G, H int64
	var I, J, K int64
	h = m.G0
	a = h - 2320
	m.G0 = a
	if 33030144 <= uint32(a+272) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(i-(a+272)) < 131073 {
		goto b
	}
	Fn8678(m, a+272)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(b, _consts[1]))
	c = k + l1
	s = *(*float64)(unsafe.Add(b, uint32(c)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+256)) = s
	d = int64(*(*uint8)(unsafe.Add(b, uint32(c)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	w = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = w
	Fn10157(m, a+240, a+128, 615224, 4632936)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(b, uint32(c)+456))
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = t
	x = int64(*(*uint8)(unsafe.Add(b, uint32(c)+176)))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = x
	u = *(*float64)(unsafe.Add(b, uint32(c)+168))
	*(*float64)(unsafe.Add(b, uint32(a)+224)) = u
	e = int64(*(*uint8)(unsafe.Add(b, uint32(c)+464)))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = e
	y = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = y
	Fn10157(m, a+192, a+112, 111736, 4633008)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	v = *(*float64)(unsafe.Add(b, uint32(c)+472))
	*(*float64)(unsafe.Add(b, uint32(a)+176)) = v
	f = int64(*(*uint8)(unsafe.Add(b, uint32(c)+480)))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = f
	z = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = z
	Fn10157(m, a+160, a+96, 111736, 4633080)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, _consts[6]))
	q = Fn10113(m, p+7475, l1)
	b = m.M
	g = 6
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = g
	*(*float64)(unsafe.Add(b, uint32(a)+144)) = base.F64_convert_i32_u(q)
	A = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = g
	K = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = K
	Fn9924(m, l0, a+80, a+64, a+48, a+32, a+16, a)
	b = m.M
	r = m.ExcPending
	if r == 0 {
		m.G0 = a + 2320
		return
	}
a:
	return
}
func Fn7686(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, p, q, r, s, t, g, c, h, u, v, d int32
	var w, e, i, x, y, z, A, j, B, C, D, E, F, G, H, I int64
	var k, l, f, n float64
	o = m.G0
	b = o - 2176
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(p-(b+112)) < 131073 {
		goto c
	}
	Fn8678(m, b+112)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
c:
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	e = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = i
	if 1 < uint64(e+-1) {
		goto f
	}
	k = *(*float64)(unsafe.Add(a, uint32(l2)))
	l = float64(0)
	if base.F64_gt(k, l)|base.F64_lt(k, l) == 1 {
		goto e
	}
b:
	m.G0 = b + 2176
	return
d:
	return
e:
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	Fn10157(m, b+96, b+64, 585904, 4504992)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	g = t + l1
	f = *(*float64)(unsafe.Add(a, uint32(g)+40))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(g)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = base.I64_extend_i32_u(c)
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = f
	n = *(*float64)(unsafe.Add(a, uint32(b)+96))
	j = *(*int64)(unsafe.Add(a, uint32(b)+104))
	if j != 1 {
		goto g
	}
	d = base.B2i32(c == 1) & base.F64_eq(n, f)
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(d)
	goto b
f:
	if e == 0 {
		goto b
	}
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y
	r = Fn10003(m, b+80)
	a = m.M
	if r == 0 {
		goto b
	}
	goto e
g:
	h = base.I32_wrap_i64(j)
	if h&-129 != 67 {
		goto h
	}
	if c&127 == 67 {
		B = *(*int64)(unsafe.Add(a, uint32(b)+104))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
		C = *(*int64)(unsafe.Add(a, uint32(b)+96))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
		D = *(*int64)(unsafe.Add(a, uint32(b)+2160))
		*(*int64)(unsafe.Add(a, uint32(b))) = D
		E = *(*int64)(unsafe.Add(a, uint32(b)+2168))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
		u = Fn10130(m, b+16, b)
		a = m.M
		d = u
		goto a
	}
h:
	if h != c {
		d = 0
		goto a
	}
	if c == 4 {
		F = *(*int64)(unsafe.Add(a, uint32(b)+104))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
		G = *(*int64)(unsafe.Add(a, uint32(b)+96))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
		H = *(*int64)(unsafe.Add(a, uint32(b)+2160))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
		I = *(*int64)(unsafe.Add(a, uint32(b)+2168))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
		v = Fn10146(m, b+48, b+32)
		a = m.M
		d = base.B2i32(v == 0)
		goto a
	}
	d = base.B2i32(base.I32_trunc_sat_f64_u(n) == base.I32_trunc_sat_f64_u(f))
	goto a
}
func Fn7764(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, b, p, q, f, e, d, r, g, s, t, h, c, u, i, v int32
	var w int32
	var j, x, k, y, z, A, B, C, l, D, E, F int64
	var G, n, H, I float64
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
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	G = *(*float64)(unsafe.Add(a, uint32(l2)))
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	f = 2
	Fn9120(m, b+112, f)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*float64)(unsafe.Add(a, uint32(b)+112))
	d = e + base.I32_trunc_sat_f64_u(n)
	r = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(x)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = G
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4676866167233576960
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(f)
	g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[50])))
	if g != 0 {
		goto c
	}
	s = Fn10115(m, 864240)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(s)
	k = 72
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	y = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	Fn9394(m, b+80, b+48, 2571144, b+32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	H = *(*float64)(unsafe.Add(a, uint32(l3)))
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	C = *(*int64)(unsafe.Add(a, uint32(b)+120))
	h = 3
	Fn9120(m, l0, h)
	a = m.M
	I = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = e + base.I32_trunc_sat_f64_u(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(C)
	u = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(B)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4695665067289477120
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = n
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = H
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(h)
	i = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[51])))
	if i != 0 {
		goto e
	}
	v = Fn10115(m, 864272)
	a = m.M
	l = 72
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(v)
	D = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	Fn9394(m, b+80, b+16, 2571216, b)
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
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(g)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(i)
	goto f
}
func Fn7861(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, b, p, q, f, e, d, r, g, s, t, h, c, u, i, v int32
	var w int32
	var j, x, k, y, z, A, B, C, l, D, E, F int64
	var G, n, H, I float64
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
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	G = *(*float64)(unsafe.Add(a, uint32(l2)))
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	f = 2
	Fn9120(m, b+112, f)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*float64)(unsafe.Add(a, uint32(b)+112))
	d = e + base.I32_trunc_sat_f64_u(n)
	r = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(x)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = G
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4695648299737153536
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(f)
	g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[52])))
	if g != 0 {
		goto c
	}
	s = Fn10115(m, 864896)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(s)
	k = 72
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	y = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	Fn9394(m, b+80, b+48, 2572296, b+32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	H = *(*float64)(unsafe.Add(a, uint32(l3)))
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	C = *(*int64)(unsafe.Add(a, uint32(b)+120))
	h = 3
	Fn9120(m, l0, h)
	a = m.M
	I = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = e + base.I32_trunc_sat_f64_u(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(C)
	u = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(B)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4695665067289477120
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = n
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = H
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(h)
	i = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[53])))
	if i != 0 {
		goto e
	}
	v = Fn10115(m, 864928)
	a = m.M
	l = 72
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(v)
	D = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	Fn9394(m, b+80, b+16, 2572368, b)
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
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(g)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(i)
	goto f
}
func Fn7972(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, b, i, j, k, l, n, o, e, p, q, c, d, r, s int32
	var f, t, u, v, w, x, y, z, A, B, C, g, D, E, F, G int64
	var H, I, J, K, L int64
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
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	t = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = u
	k = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if k == 6 {
		goto c
	}
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	Fn7973(m, b+176, l1, b+112)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
d:
	z = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	Fn7975(m, b+160, l1, b+80)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = 0
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	q = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	c = Fn10049(m, q, 72)
	a = m.M
	d = p + c
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	B = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	Fn10109(m, c, e, b+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(c)
	g = 72
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	D = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	Fn9309(m, b+144, b+48, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if s == 0 {
		goto e
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2240
	return
a:
	return
c:
	x = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	Fn7974(m, b+176, l1, b+96)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto d
e:
	K = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
	goto f
}
func Fn8029(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, b, u, v, g, c, h, d, w, e, f, x, i, j, k, y int32
	var z, A int32
	var l, n, B, C, D, o, p, q, r, E, F, G, H, I, J int64
	var s, K float64
	t = m.G0
	b = t - 2224
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(u-(b+160)) < 131073 {
		goto b
	}
	Fn8678(m, b+160)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = l
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	h = c + l1
	s = *(*float64)(unsafe.Add(a, uint32(h)+8))
	n = int64(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = s
	if n == 7 {
		goto e
	}
	d = g
f:
	if d == 0 {
		e = g
		goto g
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = w
g:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[55])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	i = c + x
	j = f & 65535
	k = j << 3
	B = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = B
	K = *(*float64)(unsafe.Add(a, uint32(i+k+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = K
d:
	o = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	Fn10157(m, b+128, b+64, 445432, 3880536)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	r = 4676504427908038656
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = r
	E = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		m.G0 = b + 2224
		return
	}
a:
	return
e:
	d = base.I32_trunc_sat_f64_u(s)
	goto f
c:
	C = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	Fn9162(m, b+112, b+80, 443848, 3880464)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn8193(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, p, q, f, r, s, d, e, g, t int32
	var h, u, v, w, x, y, i, j, k, c, z, A, l, B, C, D int64
	n = m.G0
	b = n - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(o-(b+240)) < 131073 {
		goto a
	}
	Fn8678(m, b+240)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
a:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if u&4294967167 != 67 {
		goto d
	}
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = w
c:
	i = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = i
	j = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = j
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 4683354385349083136
	Fn10143(m, b+208, 3, b+144)
	a = m.M
	f = 0
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	d = Fn10049(m, s, 72)
	a = m.M
	e = r + d
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	g = 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d + g
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	z = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	Fn10109(m, d, f, b+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(d)
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	l = 72
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	B = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	Fn9185(m, l0, b+48, b+32, b+g, b)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		m.G0 = b + 2288
		return
	}
b:
	return
d:
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y
	Fn9072(m, b+192, b+80)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn8217(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, e, f, n, o, p, g, c, h, q, r int32
	var s, t, u, d, v, w, x, y, z, A, B, C, D, E, i, F int64
	var G, H int64
	var I, J, K, L float64
	j = m.G0
	b = j - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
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
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	f = e + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	I = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = I
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = u
	Fn10157(m, b+160, b+96, 142488, 4716168)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	v = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	Fn9870(m, b+192, b+80, b+64, b+48)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	Fn10157(m, b+128, b+32, 97168, 4716240)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	J = *(*float64)(unsafe.Add(a, uint32(b)+128))
	D = *(*int64)(unsafe.Add(a, uint32(b)+136))
	g = 2
	Fn9120(m, l0, g)
	a = m.M
	K = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = e + base.I32_trunc_sat_f64_u(K)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = J
	L = *(*float64)(unsafe.Add(a, uint32(b)+160))
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = L
	E = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(E)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(g)
	h = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[56])))
	if h != 0 {
		goto c
	}
	q = Fn10115(m, 628568)
	a = m.M
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(q)
	F = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	Fn9394(m, b+128, b+16, 2381064, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	m.G0 = b + 2256
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(h)
	goto d
}
func Fn8559(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var k, a, l, n, o, p, e, q, r, s int32
	var c, f, t, u, d, g, v, w, x, y, z, A, B, C, h, i int64
	var j int64
	var D, E float64
	k = m.G0
	a = k - 2272
	m.G0 = a
	if 33030144 <= uint32(a+224) {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(l-(a+224)) < 131073 {
		goto b
	}
	Fn8678(m, a+224)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	f = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if f == c {
		goto c
	}
	if f != 7 {
		goto e
	}
	D = *(*float64)(unsafe.Add(b, uint32(l2)))
	if base.I32_trunc_sat_f64_u(D) == 0 {
		goto c
	}
e:
	t = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = u
	Fn10157(m, a+208, a+64, 227760, 2955768)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, _consts[1]))
	e = p + l1
	E = *(*float64)(unsafe.Add(b, uint32(e)+40))
	*(*float64)(unsafe.Add(b, uint32(a)+192)) = E
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = d
	g = int64(*(*uint8)(unsafe.Add(b, uint32(e)+48)))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = d
	v = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = x
	Fn9870(m, a+176, a+48, a+32, a+16)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+184))
	if y&4294967167 != 67 {
		goto f
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = A
d:
	h = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = h
	i = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = i
	j = 195
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = 4687067436116082688
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = 4682408805349195776
	Fn10143(m, l0, 3, a+80)
	b = m.M
	m.G0 = a + 2272
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	B = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a))) = C
	Fn9072(m, a+128, a)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn8712(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, p, q, c, r, s, t, d, u int32
	var v, w, e, x, y, z, A, f, B, C, g, D int64
	var h, i, j, k, E, F, l, G float64
	n = m.G0
	b = n - 144
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o == 1 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
e:
	e = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if 1 < uint64(e+-1) {
		goto f
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+112))
	i = float64(0)
	c = base.F64_gt(h, i) | base.F64_lt(h, i) ^ 1
a:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 1 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
h:
	f = *(*int64)(unsafe.Add(a, uint32(b)+104))
	if 1 < uint64(f+-1) {
		goto i
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+96))
	k = float64(0)
	d = base.F64_gt(j, k) | base.F64_lt(j, k) ^ 1
j:
	if c|d != 1 {
		goto k
	}
l:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
b:
	m.G0 = b + 144
	return
d:
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	Fn8709(m, b+112, b+64)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		goto e
	}
c:
	return
f:
	if base.B2i32(e == 0) != 0 {
		c = 1
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	q = Fn10003(m, b+48)
	a = m.M
	c = base.B2i32(q == 0)
	goto a
g:
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	Fn8709(m, b+96, b+32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	goto h
k:
	E = *(*float64)(unsafe.Add(a, uint32(l1)))
	F = *(*float64)(unsafe.Add(a, uint32(l2)))
	l = base.F64_add(base.F64_mul(E, float64(8.64e+07)), F)
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = l
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	D = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	Fn8709(m, b+80, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+80))
	if base.F64_ne(G, float64(0)) != 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto b
i:
	if f == 0 {
		goto l
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	t = Fn10003(m, b+16)
	a = m.M
	d = base.B2i32(t == 0)
	goto j
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = l
	goto b
}
func Fn8757(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, r, s, t, u, j, k, c, l, v, w, n, x, y, z, A int64
	var B int64
	var C, b, D, e, E, f, o, p, d, g, F, G, H, q, I, J int32
	var K, h float64
	i = 0
	C = m.G0
	b = C - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = i
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if D != 12 {
		goto d
	}
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	e = Fn8755(m, b+48, b+32)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if e != -1 {
		goto e
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
f:
	m.G0 = b + 128
	return
d:
	Fn10017(m, 42, 7288)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 72
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	K = *(*float64)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(K))+4))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_s(o)
	h = base.F64_convert_i32_s(e)
	if -1 < e {
		d = e
		goto g
	}
	if base.F64_gt(h, float64(0)) != 0 {
		goto h
	}
	p = 0
i:
	d = p
g:
	if 2147483646 < uint32(d) {
		goto c
	}
	if base.F64_ne(h, base.F64_convert_i32_u(d)) != 0 {
		goto c
	}
	g = f + o
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(F) <= uint32(d) {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(d) < uint32(G) {
		goto k
	}
j:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
a:
	v = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
l:
	A = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	goto f
b:
	return
h:
	p = -1
	goto i
c:
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = h
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	x = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	z = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	Fn9290(m, b+96, b+16, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	goto l
k:
	H = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = *(*int64)(unsafe.Add(a, uint32(f+H+d<<3)))
	if c == 0 {
		l = 0
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = l
		goto a
	}
	if !(18444492273895866367 < uint64(c)) {
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
		goto a
	}
	if c&4398046511104 != 0 {
		q = b + 80
		*(*int64)(unsafe.Add(a, uint32(q)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(q))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto a
}
func Fn8778(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Q, b, c, R, S, w, T, U, i, V, x, W, X, y, n, j int32
	var Y, Z, e, f, aa, z, k, o, d, ab, ac, ad, ae, af, g, ag int32
	var ah, ai, A, p, q, aj, B, ak, C, al, r, D, s, E, F, G int32
	var am, H, I, l, t, an, u, ao, ap, aq, ar, J, K, L, N int32
	var as, at, O, h int64
	var P, au, v float64
	_, _, _ = W, ah, ap
	Q = m.G0
	b = Q - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c != 7 {
		goto e
	}
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = at
b:
	m.G0 = b + 16
	return
e:
	if !(5 < c) {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
		*(*int64)(unsafe.Add(a, uint32(l0))) = 0
		goto b
	}
	P = *(*float64)(unsafe.Add(a, uint32(l1)))
	if c != 72 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	L = R + base.I32_trunc_sat_f64_u(P) + 12
g:
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if N != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
		*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(N)
		goto b
	}
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
f:
	S = 0
	w = *(*int32)(unsafe.Add(a, _consts[57]))
	if w == S {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(int32(uint32(c)>>3)&28)+uint32(_consts[58])))
	if int32(uint32(T)>>(uint(c)%32))&1 == 0 {
		goto a
	}
	U = 0
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	V = *(*int32)(unsafe.Add(a, uint32(i+w)))
	if V == U {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, _consts[59]))
	if x != 0 {
		C = x
		goto h
	}
	W = 0
	X = m.G0
	y = 16
	n = X - y
	m.G0 = n
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	Y = *(*int32)(unsafe.Add(a, _consts[57]))
	Z = *(*int32)(unsafe.Add(a, uint32(j+Y)))
	e = y
i:
	if e*3 < Z<<3+8 {
		e = e << 1
		goto i
	}
	f = e << 2
	if uint32(f) < 8193 {
		goto j
	}
	aa = Fn10019(m, f, 0)
	a = m.M
	g = aa
c:
	ag = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = g
	if f == ag {
		goto k
	}
	base.MemoryFill(m, j+g, int32(0), f)
k:
	ah = 0
	*(*int32)(unsafe.Add(a, _consts[60])) = e
	ai = *(*int32)(unsafe.Add(a, _consts[57]))
	A = *(*int32)(unsafe.Add(a, uint32(j+ai)))
	if A < 1 {
		goto l
	}
	p = 0
	q = 8
m:
	aj = *(*int32)(unsafe.Add(a, _consts[57]))
	Fn9038(m, n, q+aj, p)
	a = m.M
	B = p + 1
	if A != B {
		p = B
		q = q + 16
		goto m
	}
l:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	m.G0 = n + 16
	ak = *(*int32)(unsafe.Add(a, _consts[59]))
	C = ak
h:
	al = *(*int32)(unsafe.Add(a, _consts[60]))
	r = base.I32_trunc_sat_f64_u(P)
	D = 2147483647
	if uint32(r) < uint32(D) {
		goto n
	}
	s = D
o:
	E = (int32(uint32(s)>>16) ^ s) * 2146121005
	F = (al + -1) & (int32(uint32(E)>>15) ^ c ^ E)
	G = *(*int32)(unsafe.Add(a, uint32(i+C+F<<2)))
	if G == 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, _consts[57]))
	H = G
	I = F
	l = am
p:
	t = i + l + H<<4
	h = *(*int64)(unsafe.Add(a, uint32(t+-8)))
	if 18444492273895866367 < uint64(h) {
		goto q
	}
	v = base.F64_reinterpret_i64(h)
	u = l
d:
	if base.I32_trunc_sat_f64_u(v) != r {
		goto r
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(t+4))))
	if c == ao {
		L = t
		goto g
	}
r:
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[59]))
	ar = *(*int32)(unsafe.Add(a, _consts[60]))
	J = (ar + -1) & (I + 1)
	K = *(*int32)(unsafe.Add(a, uint32(i+aq+J<<2)))
	if K != 0 {
		H = K
		I = J
		l = u
		goto p
	}
	goto a
j:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f)>>3))+uint32(_consts[61]))))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[62]))))
	o = z * 12
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[63])))
	ab = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[64])))
	if uint32(ab) <= uint32(d) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[63]))) = d + k
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[65]))
	ae = 254
	*(*uint8)(unsafe.Add(a, uint32(ad+int32(uint32(d)>>4)))) = uint8(ae)
	if k == ac {
		g = d
		goto c
	}
	base.MemoryFill(m, j+d, int32(0), k)
	g = d
	goto c
s:
	af = Fn10019(m, k, 0)
	a = m.M
	g = af
	goto c
n:
	s = r
	goto o
q:
	if h&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		an = *(*int32)(unsafe.Add(a, _consts[57]))
		au = *(*float64)(unsafe.Add(a, uint32(b)))
		v = au
		u = an
		goto d
	}
	v = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	u = l
	goto d
}
func Fn8953(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var O, b, l, P, Q, R, u, v, g, w, x, y, S, c, e, T int32
	var U, V, n, W, z, o, h, X, Y, A, Z, aa, ab, ac, B, C int32
	var p, i, ad, ae, af, D, ag, d, f, ah, ai, aj, q, ak, E, r int32
	var j, al, am, F, an, ao, ap, aq, k, G, H, s, t, I, ar, J int32
	var as, at, au int32
	var av, aw float64
	var ax, ay, az, aA, aB, aC, aD, aE, aF, K, aG, aH, aI, aJ, L, aK int64
	var aL, N, aM, aN, aO, aP int64
	_, _, _, _, _, _ = U, Z, ac, ai, an, aq
	O = m.G0
	b = O - 64
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l == 7 {
		goto j
	}
	if l == 67 {
		goto b
	}
	if l != 0 {
		goto d
	}
	Fn10017(m, 42, 7448)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn10017(m, 42, 7448)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	as = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if as != 0 {
		goto l
	}
	N = 0
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(l2))) = N
l:
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aP
	Fn8879(m, l0, b+16, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	m.G0 = b + 64
	return
d:
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ax&4294967167 != 67 {
		goto m
	}
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = az
n:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aD
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if R != 195 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	aw = *(*float64)(unsafe.Add(a, uint32(l1)))
	v = u + base.I32_trunc_sat_f64_u(aw)
	g = *(*int32)(unsafe.Add(a, uint32(v)))
	w = g << 1
	x = w + 6
	if uint32(x) < 8193 {
		goto o
	}
	y = 67
	S = m.G0
	c = S - 32
	m.G0 = c
	e = x
e:
	T = *(*int32)(unsafe.Add(a, _consts[66]))
	if T != 0 {
		goto p
	}
	Fn10023(m)
	a = m.M
	goto e
j:
	av = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(av) == 0 {
		goto k
	}
	goto d
a:
	return
m:
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aB
	Fn9072(m, b+48, b+32)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto n
c:
	G = u + k
	*(*int32)(unsafe.Add(a, uint32(G))) = g
	if g == 0 {
		goto q
	}
	H = 4
	s = G + H
	t = v + H
	I = g
r:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(ar)
	J = I + -1
	if J != 0 {
		s = s + 2
		t = t + 1
		I = J
		goto r
	}
q:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_u(k)
	goto b
o:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(w+13)>>3))+uint32(_consts[61]))))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[62]))))
	p = B * 12
	i = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[63])))
	ad = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[64])))
	if uint32(ad) <= uint32(i) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[63]))) = i + C
	ae = *(*int32)(unsafe.Add(a, _consts[65]))
	af = 67
	*(*uint8)(unsafe.Add(a, uint32(ae+int32(uint32(i)>>4)))) = uint8(af)
	k = i
	goto c
t:
	k = A
	goto c
u:
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = aa
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	aH = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(aH) >> 20)
	ab = *(*int32)(unsafe.Add(a, _consts[69]))
	ac = Fn9991(m, ab, 33555012, c)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = c + 32
	goto t
v:
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[63]))) = h + z
	Y = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*uint8)(unsafe.Add(a, uint32(Y+int32(uint32(h)>>4)))) = uint8(y)
	A = h
	goto f
p:
	U = 0
	aE = *(*int64)(unsafe.Add(a, _consts[70]))
	aF = *(*int64)(unsafe.Add(a, _consts[71]))
	K = aE + aF
	aG = Fn10050(m)
	a = m.M
	if K < aG {
		goto w
	}
	*(*int64)(unsafe.Add(a, _consts[70])) = 0
	Fn10051(m, K)
	a = m.M
w:
	if !(uint32(e) < 8193) {
		V = Fn10052(m, e, y)
		a = m.M
		A = V
		goto f
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e+7)>>3))+uint32(_consts[61]))))
	W = Fn10048(m, n)
	a = m.M
	if W == 0 {
		goto u
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[62]))))
	o = n * 12
	h = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[63])))
	X = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[64])))
	if uint32(X) <= uint32(h) {
		e = z
		goto e
	}
	goto v
s:
	D = 67
	ag = m.G0
	d = ag - 32
	m.G0 = d
	f = C
g:
	ah = *(*int32)(unsafe.Add(a, _consts[66]))
	if ah != 0 {
		goto x
	}
	Fn10023(m)
	a = m.M
	goto g
y:
	k = F
	goto c
z:
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = ao
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	aL = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(aL) >> 20)
	ap = *(*int32)(unsafe.Add(a, _consts[69]))
	aq = Fn9991(m, ap, 33555012, d)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = d + 32
	goto y
i:
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[63]))) = j + E
	am = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*uint8)(unsafe.Add(a, uint32(am+int32(uint32(j)>>4)))) = uint8(D)
	F = j
	goto h
x:
	ai = 0
	aI = *(*int64)(unsafe.Add(a, _consts[70]))
	aJ = *(*int64)(unsafe.Add(a, _consts[71]))
	L = aI + aJ
	aK = Fn10050(m)
	a = m.M
	if L < aK {
		goto A
	}
	*(*int64)(unsafe.Add(a, _consts[70])) = 0
	Fn10051(m, L)
	a = m.M
A:
	if !(uint32(f) < 8193) {
		aj = Fn10052(m, f, D)
		a = m.M
		F = aj
		goto h
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+7)>>3))+uint32(_consts[61]))))
	ak = Fn10048(m, q)
	a = m.M
	if ak == 0 {
		goto z
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[62]))))
	r = q * 12
	j = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[63])))
	al = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[64])))
	if uint32(al) <= uint32(j) {
		f = E
		goto g
	}
	goto i
	goto i
}
func Fn9147(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, f, n, o, p, q, r, s, t, u, c, v, w, x, y, g int64
	var h, z, A int64
	var B, b, d, i, C, j, D, E, F, G, H int32
	var I, k, l, J, K float64
	e = 0
	B = m.G0
	b = B - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = d & -129
	if i == 67 {
		goto c
	}
	if d < 6 {
		goto c
	}
	I = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(I) != 0) != 0 {
		goto d
	}
c:
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(f+-1) {
		goto e
	}
	k = *(*float64)(unsafe.Add(a, uint32(l2)))
	l = float64(0)
	j = base.F64_gt(k, l) | base.F64_lt(k, l) ^ 1
f:
	if i != 67 {
		goto b
	}
	if j != 0 {
		goto b
	}
d:
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	u = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	Fn9290(m, b+112, b+64, b+48)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = int64(*(*uint32)(unsafe.Add(a, uint32(b)+120)))
	if base.B2i32(c != 7)&base.B2i32(c != 0) != 0 {
		goto g
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+112))
	if base.I32_trunc_sat_f64_u(J) == 0 {
		goto h
	}
g:
	if c != 6 {
		goto i
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	Fn9881(m, b+96, b+32, b+16)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	h = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
h:
	z = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	Fn9146(m, b+96, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	K = *(*float64)(unsafe.Add(a, uint32(b)+96))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(K))
	m.G0 = b + 144
	return
i:
	Fn10017(m, 42, 61688)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn10017(m, 42, 61648)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if f == 0 {
		goto b
	}
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o
	C = Fn10003(m, b+80)
	a = m.M
	j = base.B2i32(C == 0)
	goto f
a:
	return
}
func Fn9168(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var N, b, n, c, e, O, o, P, Q, p, q, R, r, s, S, T int32
	var U, t, V, W, h, X, Y, Z, i, aa, ab, u, ac, ad, ae, af int32
	var d, v, w, x, ag, ah, ai, y, z, aj, A, B, ak, al, am, an int32
	var ao, f, ap, g float64
	var C, D, E, F, aq, j, G, ar, as, at, au, av, k, H, I, J int64
	var aw, l, ax, ay, K, L int64
	N = m.G0
	b = N - 48
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	ao = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = base.I32_trunc_sat_f64_u(ao)
	e = n + c
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	if O != 0 {
		goto e
	}
	f = *(*float64)(unsafe.Add(a, uint32(l2)))
	o = *(*int32)(unsafe.Add(a, uint32(e)+16))
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	D = C + -1
	if 3 < uint64(D) {
		goto b
	}
	switch base.I32_wrap_i64(D) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto i
	}
	E = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(E) {
		goto j
	}
	F = E
k:
	j = F
f:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = G
	P = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(P)
	*(*int64)(unsafe.Add(a, uint32(e))) = j
	if c == 0 {
		goto a
	}
	Q = 0
	p = *(*int32)(unsafe.Add(a, _consts[66]))
	if p == Q {
		goto a
	}
	q = int32(uint32(c) >> 4)
	if uint32(c) < uint32(p) {
		goto l
	}
	R = *(*int32)(unsafe.Add(a, _consts[74]))
	r = int32(uint32(c) >> 5)
	s = R + r&134217472 + r&224
	ar = *(*int64)(unsafe.Add(a, uint32(s)))
	as = *(*int64)(unsafe.Add(a, uint32(s)+16))
	if ar&(int64(1)<<(uint(base.I64_extend_i32_u(q))%64))&(as^-1) == 0 {
		goto m
	}
l:
	S = *(*int32)(unsafe.Add(a, _consts[75]))
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(S+int32(uint32(c)>>9)))) = uint8(T)
m:
	U = *(*int32)(unsafe.Add(a, _consts[65]))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(U+q))))
	if t == 32 {
		goto a
	}
	if t == 246 {
		goto a
	}
	V = 32
	W = *(*int32)(unsafe.Add(a, _consts[76]))
	h = int32(uint32(c) >> 13)
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W+h))))
	switch X + -1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
a:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e)+34)))
	if af != 0 {
		goto p
	}
	ap = *(*float64)(unsafe.Add(a, _consts[77]))
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = au
	Fn10120(m, b+32, base.I32_trunc_sat_f64_u(ap), b+16)
	a = m.M
p:
	if o == 0 {
		goto e
	}
	d = o
q:
	v = n + d
	w = *(*int32)(unsafe.Add(a, uint32(v)+24))
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = 0
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = av
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	x = b + 32
	g = *(*float64)(unsafe.Add(a, uint32(b)))
	H = k + -1
	if 3 < uint64(H) {
		goto c
	}
	switch base.I32_wrap_i64(H) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto r
	}
	I = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(I) {
		goto s
	}
	J = I
t:
	l = J
g:
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(ah+d)+16)) = l
	if d == ag {
		goto d
	}
	ai = 0
	y = *(*int32)(unsafe.Add(a, _consts[66]))
	if y == ai {
		goto d
	}
	z = int32(uint32(d) >> 4)
	if uint32(d) < uint32(y) {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, _consts[74]))
	A = int32(uint32(d) >> 5)
	B = aj + A&134217472 + A&224
	ax = *(*int64)(unsafe.Add(a, uint32(B)))
	ay = *(*int64)(unsafe.Add(a, uint32(B)+16))
	if ax&(int64(1)<<(uint(base.I64_extend_i32_u(z))%64))&(ay^-1) == 0 {
		goto v
	}
u:
	ak = *(*int32)(unsafe.Add(a, _consts[75]))
	al = 1
	*(*uint8)(unsafe.Add(a, uint32(ak+int32(uint32(d)>>9)))) = uint8(al)
v:
	am = *(*int32)(unsafe.Add(a, _consts[65]))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am+z))))
	switch an + -246 {
	case 0, 2:
		goto d
	default:
	}
	Fn10053(m, d, 248)
	a = m.M
d:
	Fn10000(m, d)
	a = m.M
	K = 0
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(x))) = K
	if w != 0 {
		d = w
		goto q
	}
e:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
	m.G0 = b + 48
	return
b:
	j = C<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto f
i:
	if base.F64_ge(f, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto b
	}
w:
	aq = Fn9997(m, f)
	a = m.M
	j = aq
	goto f
j:
	F = 9221120237041090560
	goto k
h:
	ae = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*uint8)(unsafe.Add(a, uint32(ae+int32(uint32(c)>>4)))) = uint8(V)
	goto a
o:
	if c&8191 != 0 {
		goto a
	}
	goto h
n:
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[78]))
	i = Z + h*12
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if aa&8 == Y {
		u = h
		goto x
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)+8))
	u = ab
x:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	ad = base.I32_rem_u_s(c-u<<13, ac)
	if ad == 0 {
		goto h
	}
	goto a
c:
	l = k<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto g
r:
	if base.F64_ge(g, float64(0)) == 0 {
		goto y
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto c
	}
y:
	aw = Fn9997(m, g)
	a = m.M
	l = aw
	goto g
s:
	J = 9221120237041090560
	goto t
}
func Fn9275(m *base.Module) int32 {
	a := m.M
	var ac, b, ad, d, ae, af, ag, e, q, ah, ai, aj, ak, al, am, an int32
	var r, s, c, ao, ap, aq, ar, as, at, au, t, u, av, aw, ax, ay int32
	var az, aA, aB, v, w, l, aC, x, aD, aE, f, aF, y, n, aG, z int32
	var g, aH, aI, A, B, aJ, aK, aL, aM, C, D, E, F, aN, aO, G int32
	var H, aP, aQ, h, aR, I, o, aS, J, i, aT, aU, K, L, aV, aW int32
	var aX, aY, N, O, P, Q, aZ, a0, R, p, a1, a2 int32
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, j, S, T, bc, k, U, V float64
	var bd float64
	var be, W, bf, X, Y, Z, aa, ab int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ag, ai, al, ap, as, aw, az, aD, aJ, aK, aN, aP, aV, aW, aZ
	ac = m.G0
	b = ac - 80
	m.G0 = b
	ad = *(*int32)(unsafe.Add(a, _consts[79]))
	d = Fn9273(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if -1 < d {
		goto k
	}
	af = *(*int32)(unsafe.Add(a, _consts[79]))
	p = af
c:
	m.G0 = b + 80
	return p - ad
l:
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	ab = 4676402173326655488
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	Fn9243(m, b, b+16)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	Z = 4676396675768516608
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z
	*(*int64)(unsafe.Add(a, uint32(b))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
	Fn9243(m, b, b)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ag = 0
	e = *(*int32)(unsafe.Add(a, _consts[80]))
	q = *(*int32)(unsafe.Add(a, _consts[81]))
	if q <= e {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, _consts[81]))
	if ah <= e {
		r = -1
		goto d
	}
	a3 = *(*float64)(unsafe.Add(a, _consts[83]))
	if base.F64_eq(a3, float64(0)) != 0 {
		goto n
	}
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	a4 = *(*float64)(unsafe.Add(a, _consts[84]))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(aj+base.I32_trunc_sat_f64_u(a4)+e<<1)+4)))
	s = ak
o:
	if s != 45 {
		goto b
	}
	c = e + 1
	if q <= c {
		goto p
	}
	ao = *(*int32)(unsafe.Add(a, _consts[81]))
	if ao <= c {
		t = -1
		goto e
	}
	a6 = *(*float64)(unsafe.Add(a, _consts[83]))
	if base.F64_eq(a6, float64(0)) != 0 {
		goto q
	}
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	a7 = *(*float64)(unsafe.Add(a, _consts[84]))
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(aq+base.I32_trunc_sat_f64_u(a7)+c<<1)+4)))
	u = ar
r:
	if u == 93 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, _consts[81]))
	if av <= c {
		v = -1
		goto f
	}
	a9 = *(*float64)(unsafe.Add(a, _consts[83]))
	if base.F64_eq(a9, float64(0)) != 0 {
		goto s
	}
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[1]))
	ba = *(*float64)(unsafe.Add(a, _consts[84]))
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(ax+base.I32_trunc_sat_f64_u(ba)+c<<1)+4)))
	w = ay
t:
	if w == 45 {
		goto b
	}
p:
	*(*int32)(unsafe.Add(a, _consts[80])) = c
	l = Fn9273(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if l <= -1 {
		goto m
	}
	if uint32(l) < uint32(d) {
		goto l
	}
	x = b + 64
	aD = 0
	aE = m.G0
	f = aE - 16
	m.G0 = f
	aF = *(*int32)(unsafe.Add(a, _consts[79]))
	y = (aF + 1) << 3
	n = *(*int32)(unsafe.Add(a, _consts[82]))
	if y <= n {
		goto u
	}
	if n != 0 {
		goto v
	}
	j = float64(4096)
w:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto g
	}
	z = base.I32_trunc_sat_f64_s(j)
x:
	g = z
y:
	if g < y {
		g = g << 1
		goto y
	}
	Fn8829(m, f, g)
	a = m.M
	be = *(*int64)(unsafe.Add(a, uint32(f)+8))
	S = *(*float64)(unsafe.Add(a, uint32(f)))
	T = *(*float64)(unsafe.Add(a, _consts[85]))
	if base.F64_eq(T, float64(0)) != 0 {
		goto h
	}
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[79]))
	A = aI << 3
	if A == aH {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, B+base.I32_trunc_sat_f64_u(S), B+base.I32_trunc_sat_f64_u(T), A)
h:
	*(*int64)(unsafe.Add(a, _consts[86])) = be
	aJ = 0
	*(*float64)(unsafe.Add(a, _consts[85])) = S
	*(*int32)(unsafe.Add(a, _consts[82])) = g
u:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(x))) = W
	m.G0 = f + 16
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[1]))
	aM = *(*int32)(unsafe.Add(a, _consts[79]))
	bc = *(*float64)(unsafe.Add(a, _consts[85]))
	C = aM<<3 + base.I32_trunc_sat_f64_u(bc)
	D = 2147483647
	if uint32(C) < uint32(D) {
		goto z
	}
	E = D
A:
	F = aL + E
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(F))) = d
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[79]))
	G = aO + 1
	*(*int32)(unsafe.Add(a, _consts[79])) = G
	p = G
	goto c
a:
	return 0
b:
	H = b + 64
	aP = 0
	aQ = m.G0
	h = aQ - 16
	m.G0 = h
	aR = *(*int32)(unsafe.Add(a, _consts[79]))
	I = (aR + 1) << 3
	o = *(*int32)(unsafe.Add(a, _consts[82]))
	if I <= o {
		goto B
	}
	if o != 0 {
		goto C
	}
	k = float64(4096)
D:
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto i
	}
	J = base.I32_trunc_sat_f64_s(k)
E:
	i = J
F:
	if i < I {
		i = i << 1
		goto F
	}
	Fn8829(m, h, i)
	a = m.M
	bf = *(*int64)(unsafe.Add(a, uint32(h)+8))
	U = *(*float64)(unsafe.Add(a, uint32(h)))
	V = *(*float64)(unsafe.Add(a, _consts[85]))
	if base.F64_eq(V, float64(0)) != 0 {
		goto j
	}
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[79]))
	K = aU << 3
	if K == aT {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, L+base.I32_trunc_sat_f64_u(U), L+base.I32_trunc_sat_f64_u(V), K)
j:
	*(*int64)(unsafe.Add(a, _consts[86])) = bf
	aV = 0
	*(*float64)(unsafe.Add(a, _consts[85])) = U
	*(*int32)(unsafe.Add(a, _consts[82])) = i
B:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(H))) = X
	m.G0 = h + 16
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[1]))
	aY = *(*int32)(unsafe.Add(a, _consts[79]))
	bd = *(*float64)(unsafe.Add(a, _consts[85]))
	N = aY<<3 + base.I32_trunc_sat_f64_u(bd)
	O = 2147483647
	if uint32(N) < uint32(O) {
		goto G
	}
	P = O
H:
	Q = aX + P
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(Q))) = d
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[79]))
	R = a0 + 1
	*(*int32)(unsafe.Add(a, _consts[79])) = R
	p = R
	goto c
d:
	s = r
	goto o
n:
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	a5 = *(*float64)(unsafe.Add(a, _consts[84]))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am+base.I32_trunc_sat_f64_u(a5)+e)+4)))
	r = an
	goto d
e:
	u = t
	goto r
q:
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[1]))
	a8 = *(*float64)(unsafe.Add(a, _consts[84]))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at+base.I32_trunc_sat_f64_u(a8)+c)+4)))
	t = au
	goto e
f:
	w = v
	goto t
s:
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[1]))
	bb = *(*float64)(unsafe.Add(a, _consts[84]))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA+base.I32_trunc_sat_f64_u(bb)+c)+4)))
	v = aB
	goto f
g:
	aG = Fn10005(m, j)
	a = m.M
	z = aG
	goto x
v:
	j = base.F64_convert_i32_s(n)
	goto w
z:
	E = C
	goto A
i:
	aS = Fn10005(m, k)
	a = m.M
	J = aS
	goto E
C:
	k = base.F64_convert_i32_s(o)
	goto D
G:
	P = N
	goto H
}
func Fn9319(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var T, b, U, e, V, W, o, y, X, z, j, Y, Z, A, aa, ab int32
	var B, p, k, ac, ad, f, g, ae, C, l, q, d, af, ag, ah, ai int32
	var aj, h, ak, al, am, D, r, s, an, E, ao, F, ap, t, G, u int32
	var H, I, J, aq, K, L, n, v, ar, w, as, at, au, av, aw, N int32
	var O, c int32
	var P, ax, x, Q, R float64
	var S, i int64
	_, _ = aa, al
	T = m.G0
	b = T - 16
	m.G0 = b
	U = *(*int32)(unsafe.Add(a, _consts[87]))
	if U != 0 {
		R = float64(0)
		goto e
	}
	P = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != 72 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	W = *(*int32)(unsafe.Add(a, uint32(V+base.I32_trunc_sat_f64_u(P))+12))
	c = W
a:
	if c != 0 {
		goto g
	}
	Q = float64(1)
h:
	R = Q
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = R
	m.G0 = b + 16
	return
f:
	o = 0
	y = *(*int32)(unsafe.Add(a, _consts[57]))
	if y == o {
		c = o
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(int32(uint32(e)>>3)&28)+uint32(_consts[58])))
	if int32(uint32(X)>>(uint(e)%32))&1 == 0 {
		c = o
		goto a
	}
	z = 0
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	Y = *(*int32)(unsafe.Add(a, uint32(j+y)))
	if Y == z {
		c = z
		goto a
	}
	Z = 0
	A = *(*int32)(unsafe.Add(a, _consts[59]))
	if A != 0 {
		F = A
		goto i
	}
	aa = 0
	ab = m.G0
	B = 16
	p = ab - B
	m.G0 = p
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = *(*int32)(unsafe.Add(a, _consts[57]))
	ad = *(*int32)(unsafe.Add(a, uint32(k+ac)))
	f = B
j:
	if f*3 < ad<<3+8 {
		f = f << 1
		goto j
	}
	g = f << 2
	if uint32(g) < 8193 {
		goto k
	}
	ae = Fn10019(m, g, 0)
	a = m.M
	h = ae
b:
	ak = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = h
	if g == ak {
		goto l
	}
	base.MemoryFill(m, k+h, int32(0), g)
l:
	al = 0
	*(*int32)(unsafe.Add(a, _consts[60])) = f
	am = *(*int32)(unsafe.Add(a, _consts[57]))
	D = *(*int32)(unsafe.Add(a, uint32(k+am)))
	if D < 1 {
		goto m
	}
	r = 0
	s = 8
n:
	an = *(*int32)(unsafe.Add(a, _consts[57]))
	Fn9038(m, p, s+an, r)
	a = m.M
	E = r + 1
	if D != E {
		r = E
		s = s + 16
		goto n
	}
m:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	m.G0 = p + 16
	ao = *(*int32)(unsafe.Add(a, _consts[59]))
	F = ao
i:
	ap = *(*int32)(unsafe.Add(a, _consts[60]))
	t = base.I32_trunc_sat_f64_u(P)
	G = 2147483647
	if uint32(t) < uint32(G) {
		goto o
	}
	u = G
p:
	H = (int32(uint32(u)>>16) ^ u) * 2146121005
	I = (ap + -1) & (int32(uint32(H)>>15) ^ e ^ H)
	J = *(*int32)(unsafe.Add(a, uint32(j+F+I<<2)))
	if J == 0 {
		c = Z
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, _consts[57]))
	K = J
	L = I
	n = aq
q:
	v = j + n + K<<4
	i = *(*int64)(unsafe.Add(a, uint32(v+-8)))
	if 18444492273895866367 < uint64(i) {
		goto r
	}
	x = base.F64_reinterpret_i64(i)
	w = n
c:
	if base.I32_trunc_sat_f64_u(x) != t {
		goto d
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(v+4))))
	if e != as {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	c = at
	goto a
k:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g)>>3))+uint32(_consts[61]))))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[62]))))
	q = C * 12
	d = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[63])))
	af = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[64])))
	if uint32(af) <= uint32(d) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[63]))) = d + l
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[65]))
	ai = 254
	*(*uint8)(unsafe.Add(a, uint32(ah+int32(uint32(d)>>4)))) = uint8(ai)
	if l == ag {
		h = d
		goto b
	}
	base.MemoryFill(m, k+d, int32(0), l)
	h = d
	goto b
s:
	aj = Fn10019(m, l, 0)
	a = m.M
	h = aj
	goto b
o:
	u = t
	goto p
t:
	c = au
	goto a
r:
	if i&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		ar = *(*int32)(unsafe.Add(a, _consts[57]))
		ax = *(*float64)(unsafe.Add(a, uint32(b)))
		x = ax
		w = ar
		goto c
	}
	x = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	w = n
	goto c
d:
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[59]))
	aw = *(*int32)(unsafe.Add(a, _consts[60]))
	N = (aw + -1) & (L + 1)
	O = *(*int32)(unsafe.Add(a, uint32(j+av+N<<2)))
	if O != 0 {
		K = O
		L = N
		n = w
		goto q
	}
	goto t
g:
	Q = float64(0)
	goto h
}
func Fn9327(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, b, i, j, d, k, B, l, C, D, E, n, o, F, G, p int32
	var e, f, c, q, H, I, r, J, s, K, t, u, v, L, N, w int32
	var x, g, y, z, O, h, P, Q, R, S, T int32
	var U float64
	var V, W, X, Y, Z, aa, ab, ac, ad int64
	_, _, _, _, _ = E, G, H, Q, S
	A = m.G0
	b = A - 96
	m.G0 = b
	i = -1
	j = 0
g:
	if i == 1 {
		v = j
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d&-129 == 67 {
		goto d
	}
	if d < 6 {
		goto d
	}
	U = *(*float64)(unsafe.Add(a, uint32(l1)))
	k = 0
	if base.B2i32(d == 7)&base.B2i32(base.I32_trunc_sat_f64_u(U) == k) == k {
		goto h
	}
d:
	Fn10017(m, 42, 69840)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
i:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 96
	return
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, _consts[88])) = T + -1
	goto b
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, _consts[88])) = R + -1
	goto b
a:
	N = int32(m.ExcTag)
	ad = int64(m.ExcVals[0])
	m.ExcPending = 0
	if N == 0 {
		goto l
	}
	m.ExcPending = 1
m:
	return
c:
	if v != 0 {
		goto k
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	Fn9299(m, b+80, b+24, b+8)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto j
h:
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l < 6 {
		goto n
	}
	if l&-129 != 67 {
		goto o
	}
n:
	Fn10017(m, 42, 69872)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto i
o:
	if d != 33 {
		goto p
	}
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Y
	Fn9313(m, l0, b+56, b+40)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
p:
	E = 0
	n = *(*int32)(unsafe.Add(a, _consts[88]))
	o = n + 1
	*(*int32)(unsafe.Add(a, _consts[88])) = o
	F = *(*int32)(unsafe.Add(a, _consts[89]))
	if n < F {
		s = o
		goto e
	}
	G = 0
	p = *(*int32)(unsafe.Add(a, _consts[88]))
	e = *(*int32)(unsafe.Add(a, _consts[89]))
	if p <= e {
		q = e
		goto q
	}
	f = e
r:
	if f != 0 {
		goto s
	}
	c = 8
t:
	if c < p {
		f = c
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[89])) = c
	q = c
q:
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[90]))
	r = Fn8674(m, I, q*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[90])) = r
	if r != 0 {
		goto u
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	K = *(*int32)(unsafe.Add(a, _consts[90]))
	t = K + s*164 + -164
	u = b + 76
	if u == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	v = 0
	goto c
u:
	J = *(*int32)(unsafe.Add(a, _consts[88]))
	s = J
	goto e
s:
	c = f << 1
	goto t
v:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	w = int32(ad)
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(w+4)))
	g = *(*int32)(unsafe.Add(a, uint32(w)))
	y = b + 76
	z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if z == 0 {
		goto f
	}
	if y == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if O == y {
		goto w
	}
	h = 0
x:
	if h != 0 {
		goto y
	}
	Fn66(m, g, x)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	i = h
	j = x
	goto g
f:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	h = z
	goto x
}
func Fn9402(m *base.Module) int32 {
	b := m.M
	var u, a, e, v, w, x, c, d, f, g, h, y, z, A, B, C int32
	var D, i int32
	var j, k, l, n, o, E, p, q, r, s, F, G, t, H, I, J int64
	u = m.G0
	a = u - 240
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, _consts[91]))
	if e != 0 {
		i = e
		goto b
	}
	v = 0
	w = *(*int32)(unsafe.Add(b, _consts[1]))
	x = int32(*(*uint8)(unsafe.Add(b, _consts[92])))
	c = Fn10049(m, x, 7)
	b = m.M
	d = w + c
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = v
	*(*int64)(unsafe.Add(b, uint32(d))) = 281474976907264
	f = c + 16
	g = 2147483647
	if uint32(f) < uint32(g) {
		goto c
	}
	h = g
d:
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(b, _consts[91])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+224)) = base.F64_convert_i32_u(c)
	j = 4662589008746905600
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = j
	k = 4680908521733095424
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = k
	l = 7
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = l
	n = 195
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = n
	o = 6
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = o
	E = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = k
	Fn9338(m, a+176, a+112, a+96, a+80, 10)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	p = 4663002425118949376
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = p
	q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = q
	r = 4680909071488909312
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = r
	s = 6
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = s
	F = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = G
	Fn9338(m, a+176, a+64, a+48, a+32, 10)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn9357(m)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+128)) = base.F64_convert_i32_u(A)
	t = 7
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = t
	H = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a))) = J
	Fn9306(m, a+176, a+16, a)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(b, _consts[91]))
	i = D
b:
	m.G0 = a + 240
	return i
c:
	h = f
	goto d
a:
	return 0
}
func Fn9513(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var l, b, n, o, p, q, r, s, c, d, t, u int32
	var e, f, g, v, w float64
	var h, x, y, z, A, B, C, D, i, E, F, j, k, G, H, I int64
	var J, K, L int64
	l = m.G0
	b = l - 208
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if n == 0 {
		goto d
	}
	o = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	p = Fn10049(m, o, 81)
	a = m.M
	e = base.F64_convert_i32_u(p)
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = e
	h = 81
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	Fn9096(m, b+192, b+128, b+112, b+96, b+80)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 81
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	i = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(i+-1) {
		goto e
	}
	f = *(*float64)(unsafe.Add(a, uint32(l1)))
	g = float64(0)
	if base.F64_gt(f, g)|base.F64_lt(f, g) == 1 {
		goto c
	}
a:
	m.G0 = b + 208
	return
d:
	Fn10017(m, 42, 52080)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
c:
	v = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(v) == 87928 {
		goto a
	}
	j = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = j
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	Fn9303(m, b+192, b+48, b+32, 132808088)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if c&-129 == 67 {
		goto a
	}
	if c < 6 {
		goto a
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+192))
	d = 0
	if base.B2i32(c != 7)|base.B2i32(base.I32_trunc_sat_f64_u(w) != d) == d {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	Fn9306(m, b+160, b+16, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto a
e:
	if i == 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	r = Fn10003(m, b+64)
	a = m.M
	if r == 0 {
		goto a
	}
	goto c
	goto c
}
func Fn9517(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, l, b, d, g, n, o, h, p, q int32
	var c, r, s, e, i, t, j, u, k, v int64
	var w float64
	f = 0
	l = m.G0
	b = l - 272
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	d = Fn10106(m, f, 8)
	a = m.M
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	Fn10112(m, d, f, b+128)
	a = m.M
	e = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	g = 1
	Fn10112(m, d, g, b+112)
	a = m.M
	i = 2
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	Fn10112(m, d, 2, b+96)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	Fn10112(m, d, 3, b+80)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	Fn10112(m, d, 4, b+64)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	Fn10112(m, d, 5, b+48)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_s(l2)
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	t = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	Fn10112(m, d, 6, b+32)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(g) < uint32(n+-11) {
	} else {
		o = *(*int32)(unsafe.Add(a, _consts[1]))
		w = *(*float64)(unsafe.Add(a, uint32(l1)))
		h = o + base.I32_trunc_sat_f64_u(w)
		p = *(*int32)(unsafe.Add(a, uint32(h)+20))
		*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_s(p)
		j = 1
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = j
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
		u = *(*int64)(unsafe.Add(a, uint32(b)+144))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
		Fn10112(m, d, 1, b+16)
		a = m.M
		q = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_s(q)
		k = 72
		*(*int64)(unsafe.Add(a, uint32(b)+264)) = k
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
		v = *(*int64)(unsafe.Add(a, uint32(b)+256))
		*(*int64)(unsafe.Add(a, uint32(b))) = v
		Fn10112(m, d, 7, b)
		a = m.M
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(d)
	m.G0 = b + 272
	return
}
func Fn9573(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, s, t, f, g, h, i, c, j, k, d, u, v, w int32
	var x, y, z, e, l, n, o, p, A int32
	var B, C, D, E, F, G, H, I, J, K int64
	var L, N float64
	_, _ = t, x
	q = m.G0
	b = q - 96
	m.G0 = b
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	Fn9572(m, b+80, b+64)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[94]))
	if s != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
a:
	m.G0 = b + 96
	return
b:
	return
d:
	t = 0
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	L = *(*float64)(unsafe.Add(a, _consts[95]))
	g = base.I32_trunc_sat_f64_u(L)
	h = 2147483647
	if uint32(g) < uint32(h) {
		goto e
	}
	i = h
f:
	c = f + i
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	d = *(*int32)(unsafe.Add(a, _consts[96]))
	switch l2 + -10 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	default:
	}
	if l2 != 0 {
		l = l2
		goto c
	}
	D = *(*int64)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	E = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	Fn9565(m, l0, b+16, d, k, j)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto a
e:
	i = g
	goto f
c:
	n = c + l<<3
	o = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if o == -1 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if p != -1 {
		goto k
	}
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e != 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
i:
	x = 0
	N = *(*float64)(unsafe.Add(a, _consts[97]))
	y = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(N))))
	H = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	I = *(*int64)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	Fn9565(m, l0, b+48, d, j, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	goto a
h:
	F = *(*int64)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	v = 0
	G = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	Fn9565(m, l0, b+32, d, v, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto a
l:
	if e < 10 {
		l = e
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
k:
	J = *(*int64)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	K = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	Fn9565(m, l0, b, d, o, p)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn9611(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, b, l, O, P, Q, u, v, g, w, x, y, R, c, e, S int32
	var T, U, n, V, z, o, h, W, X, A, Y, Z, aa, ab, B, C int32
	var p, i, ac, ad, ae, D, af, d, f, ag, ah, ai, q, aj, E, r int32
	var j, ak, al, F, am, an, ao, ap, k, G, H, s, t, I, aq, J int32
	var ar int32
	var as, at, au float64
	var av, aw, ax, ay, az, aA, aB, aC, aD, K, aE, aF, aG, aH, L, aI int64
	var aJ, aK, aL int64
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
	Fn10017(m, 42, 62288)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn10017(m, 42, 62288)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aL
	Fn9517(m, b+32, b, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 56
	au = *(*float64)(unsafe.Add(a, uint32(b)+32))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(au))
	m.G0 = b + 48
	return
d:
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if av&4294967167 != 67 {
		goto l
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ax
m:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aB
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Q != 195 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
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
	S = *(*int32)(unsafe.Add(a, _consts[66]))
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
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = az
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
	B = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(w+13)>>3))+uint32(_consts[61]))))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[62]))))
	p = B * 12
	i = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[63])))
	ac = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[64])))
	if uint32(ac) <= uint32(i) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[63]))) = i + C
	ad = *(*int32)(unsafe.Add(a, _consts[65]))
	ae = 67
	*(*uint8)(unsafe.Add(a, uint32(ad+int32(uint32(i)>>4)))) = uint8(ae)
	k = i
	goto c
s:
	k = A
	goto c
t:
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = Z
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	aF = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(aF) >> 20)
	aa = *(*int32)(unsafe.Add(a, _consts[69]))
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
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[63]))) = h + z
	X = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*uint8)(unsafe.Add(a, uint32(X+int32(uint32(h)>>4)))) = uint8(y)
	A = h
	goto f
o:
	T = 0
	aC = *(*int64)(unsafe.Add(a, _consts[70]))
	aD = *(*int64)(unsafe.Add(a, _consts[71]))
	K = aC + aD
	aE = Fn10050(m)
	a = m.M
	if K < aE {
		goto v
	}
	*(*int64)(unsafe.Add(a, _consts[70])) = 0
	Fn10051(m, K)
	a = m.M
v:
	if !(uint32(e) < 8193) {
		U = Fn10052(m, e, y)
		a = m.M
		A = U
		goto f
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e+7)>>3))+uint32(_consts[61]))))
	V = Fn10048(m, n)
	a = m.M
	if V == 0 {
		goto t
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[62]))))
	o = n * 12
	h = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[63])))
	W = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[64])))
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
	ag = *(*int32)(unsafe.Add(a, _consts[66]))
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
	an = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = an
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	aJ = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(aJ) >> 20)
	ao = *(*int32)(unsafe.Add(a, _consts[69]))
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
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[63]))) = j + E
	al = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*uint8)(unsafe.Add(a, uint32(al+int32(uint32(j)>>4)))) = uint8(D)
	F = j
	goto h
w:
	ah = 0
	aG = *(*int64)(unsafe.Add(a, _consts[70]))
	aH = *(*int64)(unsafe.Add(a, _consts[71]))
	L = aG + aH
	aI = Fn10050(m)
	a = m.M
	if L < aI {
		goto z
	}
	*(*int64)(unsafe.Add(a, _consts[70])) = 0
	Fn10051(m, L)
	a = m.M
z:
	if !(uint32(f) < 8193) {
		ai = Fn10052(m, f, D)
		a = m.M
		F = ai
		goto h
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+7)>>3))+uint32(_consts[61]))))
	aj = Fn10048(m, q)
	a = m.M
	if aj == 0 {
		goto y
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[62]))))
	r = q * 12
	j = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[63])))
	ak = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[64])))
	if uint32(ak) <= uint32(j) {
		f = E
		goto g
	}
	goto i
	goto i
}
func Fn9613(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var N, b, l, O, P, Q, u, v, g, w, x, y, R, c, e, S int32
	var T, U, n, V, z, o, h, W, X, A, Y, Z, aa, ab, B, C int32
	var p, i, ac, ad, ae, D, af, d, f, ag, ah, ai, q, aj, E, r int32
	var j, ak, al, F, am, an, ao, ap, k, G, H, s, t, I, aq, J int32
	var ar, as int32
	var at, au float64
	var av, aw, ax, ay, az, aA, aB, aC, aD, K, aE, aF, aG, aH, L, aI int64
	var aJ, aK, aL, aM, aN int64
	_, _, _, _, _, _ = T, Y, ab, ah, am, ap
	N = m.G0
	b = N - 64
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l == 7 {
		goto j
	}
	if l == 67 {
		goto b
	}
	if l != 0 {
		goto d
	}
	Fn10017(m, 42, 51112)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn10017(m, 42, 51112)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aN
	Fn9523(m, l0, b+16, b)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.G0 = b + 64
	return
d:
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if av&4294967167 != 67 {
		goto l
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ax
m:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aB
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Q != 195 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	au = *(*float64)(unsafe.Add(a, uint32(l1)))
	v = u + base.I32_trunc_sat_f64_u(au)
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
	S = *(*int32)(unsafe.Add(a, _consts[66]))
	if S != 0 {
		goto o
	}
	Fn10023(m)
	a = m.M
	goto e
j:
	at = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(at) == 0 {
		goto k
	}
	goto d
a:
	return
l:
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = az
	Fn9072(m, b+48, b+32)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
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
	goto b
n:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(w+13)>>3))+uint32(_consts[61]))))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[62]))))
	p = B * 12
	i = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[63])))
	ac = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[64])))
	if uint32(ac) <= uint32(i) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[63]))) = i + C
	ad = *(*int32)(unsafe.Add(a, _consts[65]))
	ae = 67
	*(*uint8)(unsafe.Add(a, uint32(ad+int32(uint32(i)>>4)))) = uint8(ae)
	k = i
	goto c
s:
	k = A
	goto c
t:
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = Z
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	aF = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(aF) >> 20)
	aa = *(*int32)(unsafe.Add(a, _consts[69]))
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
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[63]))) = h + z
	X = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*uint8)(unsafe.Add(a, uint32(X+int32(uint32(h)>>4)))) = uint8(y)
	A = h
	goto f
o:
	T = 0
	aC = *(*int64)(unsafe.Add(a, _consts[70]))
	aD = *(*int64)(unsafe.Add(a, _consts[71]))
	K = aC + aD
	aE = Fn10050(m)
	a = m.M
	if K < aE {
		goto v
	}
	*(*int64)(unsafe.Add(a, _consts[70])) = 0
	Fn10051(m, K)
	a = m.M
v:
	if !(uint32(e) < 8193) {
		U = Fn10052(m, e, y)
		a = m.M
		A = U
		goto f
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e+7)>>3))+uint32(_consts[61]))))
	V = Fn10048(m, n)
	a = m.M
	if V == 0 {
		goto t
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[62]))))
	o = n * 12
	h = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[63])))
	W = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[64])))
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
	ag = *(*int32)(unsafe.Add(a, _consts[66]))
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
	an = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = an
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	aJ = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(aJ) >> 20)
	ao = *(*int32)(unsafe.Add(a, _consts[69]))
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
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[63]))) = j + E
	al = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*uint8)(unsafe.Add(a, uint32(al+int32(uint32(j)>>4)))) = uint8(D)
	F = j
	goto h
w:
	ah = 0
	aG = *(*int64)(unsafe.Add(a, _consts[70]))
	aH = *(*int64)(unsafe.Add(a, _consts[71]))
	L = aG + aH
	aI = Fn10050(m)
	a = m.M
	if L < aI {
		goto z
	}
	*(*int64)(unsafe.Add(a, _consts[70])) = 0
	Fn10051(m, L)
	a = m.M
z:
	if !(uint32(f) < 8193) {
		ai = Fn10052(m, f, D)
		a = m.M
		F = ai
		goto h
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+7)>>3))+uint32(_consts[61]))))
	aj = Fn10048(m, q)
	a = m.M
	if aj == 0 {
		goto y
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[62]))))
	r = q * 12
	j = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[63])))
	ak = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[64])))
	if uint32(ak) <= uint32(j) {
		f = E
		goto g
	}
	goto i
	goto i
}
func Fn9616(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var N, b, l, O, P, Q, u, v, g, w, x, y, R, c, e, S int32
	var T, U, n, V, z, o, h, W, X, A, Y, Z, aa, ab, B, C int32
	var p, i, ac, ad, ae, D, af, d, f, ag, ah, ai, q, aj, E, r int32
	var j, ak, al, F, am, an, ao, ap, k, G, H, s, t, I, aq, J int32
	var ar, as int32
	var at, au float64
	var av, aw, ax, ay, az, aA, aB, aC, aD, K, aE, aF, aG, aH, L, aI int64
	var aJ, aK, aL, aM, aN int64
	_, _, _, _, _, _ = T, Y, ab, ah, am, ap
	N = m.G0
	b = N - 64
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l == 7 {
		goto j
	}
	if l == 67 {
		goto b
	}
	if l != 0 {
		goto d
	}
	Fn10017(m, 42, 59800)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn10017(m, 42, 59800)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aN
	Fn9526(m, l0, b+16, b)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.G0 = b + 64
	return
d:
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if av&4294967167 != 67 {
		goto l
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ax
m:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aB
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Q != 195 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	au = *(*float64)(unsafe.Add(a, uint32(l1)))
	v = u + base.I32_trunc_sat_f64_u(au)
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
	S = *(*int32)(unsafe.Add(a, _consts[66]))
	if S != 0 {
		goto o
	}
	Fn10023(m)
	a = m.M
	goto e
j:
	at = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(at) == 0 {
		goto k
	}
	goto d
a:
	return
l:
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = az
	Fn9072(m, b+48, b+32)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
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
	goto b
n:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(w+13)>>3))+uint32(_consts[61]))))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[62]))))
	p = B * 12
	i = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[63])))
	ac = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[64])))
	if uint32(ac) <= uint32(i) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[63]))) = i + C
	ad = *(*int32)(unsafe.Add(a, _consts[65]))
	ae = 67
	*(*uint8)(unsafe.Add(a, uint32(ad+int32(uint32(i)>>4)))) = uint8(ae)
	k = i
	goto c
s:
	k = A
	goto c
t:
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = Z
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	aF = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(aF) >> 20)
	aa = *(*int32)(unsafe.Add(a, _consts[69]))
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
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[63]))) = h + z
	X = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*uint8)(unsafe.Add(a, uint32(X+int32(uint32(h)>>4)))) = uint8(y)
	A = h
	goto f
o:
	T = 0
	aC = *(*int64)(unsafe.Add(a, _consts[70]))
	aD = *(*int64)(unsafe.Add(a, _consts[71]))
	K = aC + aD
	aE = Fn10050(m)
	a = m.M
	if K < aE {
		goto v
	}
	*(*int64)(unsafe.Add(a, _consts[70])) = 0
	Fn10051(m, K)
	a = m.M
v:
	if !(uint32(e) < 8193) {
		U = Fn10052(m, e, y)
		a = m.M
		A = U
		goto f
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e+7)>>3))+uint32(_consts[61]))))
	V = Fn10048(m, n)
	a = m.M
	if V == 0 {
		goto t
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[62]))))
	o = n * 12
	h = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[63])))
	W = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[64])))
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
	ag = *(*int32)(unsafe.Add(a, _consts[66]))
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
	an = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = an
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	aJ = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(aJ) >> 20)
	ao = *(*int32)(unsafe.Add(a, _consts[69]))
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
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[63]))) = j + E
	al = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*uint8)(unsafe.Add(a, uint32(al+int32(uint32(j)>>4)))) = uint8(D)
	F = j
	goto h
w:
	ah = 0
	aG = *(*int64)(unsafe.Add(a, _consts[70]))
	aH = *(*int64)(unsafe.Add(a, _consts[71]))
	L = aG + aH
	aI = Fn10050(m)
	a = m.M
	if L < aI {
		goto z
	}
	*(*int64)(unsafe.Add(a, _consts[70])) = 0
	Fn10051(m, L)
	a = m.M
z:
	if !(uint32(f) < 8193) {
		ai = Fn10052(m, f, D)
		a = m.M
		F = ai
		goto h
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+7)>>3))+uint32(_consts[61]))))
	aj = Fn10048(m, q)
	a = m.M
	if aj == 0 {
		goto y
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[62]))))
	r = q * 12
	j = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[63])))
	ak = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[64])))
	if uint32(ak) <= uint32(j) {
		f = E
		goto g
	}
	goto i
	goto i
}
func Fn9711(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, l, n, o, p, q, r int32
	var c, s, t, u, v, w, x, y, z, A, B, d, C, D, E, F int64
	var G, H, I, J, e int64
	var f, g float64
	h = m.G0
	b = h - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+192)) < 131073 {
		goto c
	}
	Fn8678(m, b+192)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	u = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	v = *(*int64)(unsafe.Add(a, _consts[99]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	Fn9677(m, b+160, b+112, b+96)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x
	Fn10157(m, l0, b+80, 1140976, 6343224)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	Fn9691(m, b+176, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	Fn10157(m, b+160, b+48, 1110392, 6343296)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if 1 < uint64(d+-1) {
		goto e
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+160))
	g = float64(0)
	if base.F64_gt(f, g)|base.F64_lt(f, g) == 1 {
		goto b
	}
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
f:
	m.G0 = b + 2240
	return
a:
	return
b:
	E = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	Fn10157(m, b+144, b+16, 1110392, 6343368)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	Fn9685(m, b+128, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	goto f
e:
	if d == 0 {
		goto d
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	p = Fn10003(m, b+32)
	a = m.M
	if p == 0 {
		goto d
	}
	goto b
	goto b
}
func Fn9712(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, l, n, o, p, q, r int32
	var c, s, t, u, v, w, x, y, z, A, B, d, C, D, E, F int64
	var G, H, I, J, e int64
	var f, g float64
	h = m.G0
	b = h - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+192)) < 131073 {
		goto c
	}
	Fn8678(m, b+192)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	u = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	v = *(*int64)(unsafe.Add(a, _consts[99]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	Fn9677(m, b+160, b+112, b+96)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x
	Fn10157(m, l0, b+80, 1140976, 6343440)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	Fn9691(m, b+176, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	Fn10157(m, b+160, b+48, 1110312, 6343512)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if 1 < uint64(d+-1) {
		goto e
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+160))
	g = float64(0)
	if base.F64_gt(f, g)|base.F64_lt(f, g) == 1 {
		goto b
	}
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
f:
	m.G0 = b + 2240
	return
a:
	return
b:
	E = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	Fn10157(m, b+144, b+16, 1110312, 6343584)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	Fn9769(m, b+128, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	goto f
e:
	if d == 0 {
		goto d
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	p = Fn10003(m, b+32)
	a = m.M
	if p == 0 {
		goto d
	}
	goto b
	goto b
}
func Fn9737(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, n, o, p, e, f, c, q, r, g, s, t, u int32
	var v, w, x, y, z, h, i, A, B, C, d, D, E, F, G, H int64
	var I, J, K, j int64
	var L, N float64
	_, _ = o, p
	k = m.G0
	b = k - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(l-(b+208)) < 131073 {
		goto a
	}
	Fn8678(m, b+208)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	o = 0
	v = *(*int64)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = v
	p = 8
	w = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = w
	x = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = x
	y = *(*int64)(unsafe.Add(a, _consts[103]))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = y
	L = *(*float64)(unsafe.Add(a, uint32(l2)))
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	e = 4
	Fn9120(m, b+160, e)
	a = m.M
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	N = *(*float64)(unsafe.Add(a, uint32(b)+160))
	c = f + base.I32_trunc_sat_f64_u(N)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(z)
	q = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(q)
	r = 514
	*(*uint16)(unsafe.Add(a, uint32(c)+18)) = uint16(r)
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = h
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = L
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(e)
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[104])))
	if g != 0 {
		goto c
	}
	s = Fn10115(m, 1142840)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(s)
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	A = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	Fn9394(m, b+128, b+96, 6331056, b+80)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	D = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	Fn9933(m, b+128, b+64, b+48, b+32, b+16, b)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		j = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
		*(*int64)(unsafe.Add(a, uint32(l0))) = j
		m.G0 = b + 2256
		return
	}
b:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(g)
	goto d
}
func Fn9755(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, b, q, r, s, t, h, i, e, u, v, w, j, x, y int32
	var k, l, c, z, f, n, A, B, d, C, D, E, F, G, H, I int64
	var J, K, o, L, g float64
	p = m.G0
	b = p - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(q-(b+160)) < 131073 {
		goto c
	}
	Fn8678(m, b+160)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
c:
	k = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k
	l = *(*int64)(unsafe.Add(a, _consts[106]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	Fn10157(m, b+128, b+80, 1141888, 6352088)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	J = *(*float64)(unsafe.Add(a, uint32(l2)))
	i = base.I32_trunc_sat_f64_u(J)
	e = h + i
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if u == t {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if v == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = *(*int64)(unsafe.Add(a, uint32(h+w)))
	if c == 0 {
		goto a
	}
	if 18444492273895866367 < uint64(c) {
		goto e
	}
	d = 1
	g = base.F64_reinterpret_i64(c)
d:
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = g
	C = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	I = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		m.G0 = b + 2208
		return
	}
b:
	return
a:
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(i)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	A = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	Fn9424(m, b+112, b+64, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+120))
	L = *(*float64)(unsafe.Add(a, uint32(b)+112))
	d = B
	g = L
	goto d
e:
	if c&4398046511104 == 0 {
		goto f
	}
	j = b + 112
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
	z = *(*int64)(unsafe.Add(a, uint32(b)+120))
	K = *(*float64)(unsafe.Add(a, uint32(b)+112))
	f = z
	o = K
g:
	if base.I32_wrap_i64(f) != 0 {
		d = f
		g = o
		goto d
	}
	goto a
f:
	f = int64(uint64(c)>>43) & 255
	o = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto g
}
func Fn9778(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, l, n, o, p, f, q, r, s, t, u, g, v int32
	var h, c int32
	var d, w, x, e, y, z, A, B, C, D, E, F, G, H, I, J int64
	i = m.G0
	b = i - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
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
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	l = Fn10129(m, b+112, 1141416, 2)
	a = m.M
	if l == 0 {
		goto d
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	y = *(*int64)(unsafe.Add(a, _consts[107]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, _consts[108]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	Fn9870(m, b+160, b+96, b+80, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	Fn10157(m, b+144, b+48, 1110288, 6347984)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	p = Fn10129(m, b+32, 1196848, 2)
	a = m.M
	if p != 0 {
		goto e
	}
	f = 1197400
f:
	q = Fn10115(m, f)
	a = m.M
	c = q
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(c)
	m.G0 = b + 2224
	return
a:
	return
d:
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	r = Fn10129(m, b+16, 1141440, 2)
	a = m.M
	if r == 0 {
		goto g
	}
	s = Fn10115(m, 1197440)
	a = m.M
	c = s
	goto b
e:
	f = 1197352
	goto f
g:
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	t = Fn10129(m, b, 1141448, 2)
	a = m.M
	if t != 0 {
		u = Fn10115(m, 1197480)
		a = m.M
		c = u
		goto b
	}
	g = 0
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	h = Fn10106(m, g, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v+h))) = g
	c = h
	goto b
}
func Fn9794(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, b, q, r, s, t, h, i, e, u, v, w, j, x, y int32
	var k, l, c, z, f, n, A, B, d, C, D, E, F, G, H, I int64
	var J, K, o, L, g float64
	p = m.G0
	b = p - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(q-(b+160)) < 131073 {
		goto c
	}
	Fn8678(m, b+160)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
c:
	k = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k
	l = *(*int64)(unsafe.Add(a, _consts[106]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	Fn10157(m, b+128, b+80, 1140680, 6352304)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	J = *(*float64)(unsafe.Add(a, uint32(l2)))
	i = base.I32_trunc_sat_f64_u(J)
	e = h + i
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if u == t {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if v == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = *(*int64)(unsafe.Add(a, uint32(h+w)))
	if c == 0 {
		goto a
	}
	if 18444492273895866367 < uint64(c) {
		goto e
	}
	d = 1
	g = base.F64_reinterpret_i64(c)
d:
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = g
	C = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	I = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		m.G0 = b + 2208
		return
	}
b:
	return
a:
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(i)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	A = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	Fn9424(m, b+112, b+64, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+120))
	L = *(*float64)(unsafe.Add(a, uint32(b)+112))
	d = B
	g = L
	goto d
e:
	if c&4398046511104 == 0 {
		goto f
	}
	j = b + 112
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
	z = *(*int64)(unsafe.Add(a, uint32(b)+120))
	K = *(*float64)(unsafe.Add(a, uint32(b)+112))
	f = z
	o = K
g:
	if base.I32_wrap_i64(f) != 0 {
		d = f
		g = o
		goto d
	}
	goto a
f:
	f = int64(uint64(c)>>43) & 255
	o = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto g
}
func Fn9795(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, b, q, r, s, t, h, i, e, u, v, w, j, x, y int32
	var k, l, c, z, f, n, A, B, d, C, D, E, F, G, H, I int64
	var J, K, o, L, g float64
	p = m.G0
	b = p - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(q-(b+160)) < 131073 {
		goto c
	}
	Fn8678(m, b+160)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
c:
	k = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k
	l = *(*int64)(unsafe.Add(a, _consts[106]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	Fn10157(m, b+128, b+80, 1141888, 6352232)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	J = *(*float64)(unsafe.Add(a, uint32(l2)))
	i = base.I32_trunc_sat_f64_u(J)
	e = h + i
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if u == t {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if v == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = *(*int64)(unsafe.Add(a, uint32(h+w)))
	if c == 0 {
		goto a
	}
	if 18444492273895866367 < uint64(c) {
		goto e
	}
	d = 1
	g = base.F64_reinterpret_i64(c)
d:
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = g
	C = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	I = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		m.G0 = b + 2208
		return
	}
b:
	return
a:
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(i)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	A = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	Fn9424(m, b+112, b+64, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+120))
	L = *(*float64)(unsafe.Add(a, uint32(b)+112))
	d = B
	g = L
	goto d
e:
	if c&4398046511104 == 0 {
		goto f
	}
	j = b + 112
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
	z = *(*int64)(unsafe.Add(a, uint32(b)+120))
	K = *(*float64)(unsafe.Add(a, uint32(b)+112))
	f = z
	o = K
g:
	if base.I32_wrap_i64(f) != 0 {
		d = f
		g = o
		goto d
	}
	goto a
f:
	f = int64(uint64(c)>>43) & 255
	o = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto g
}
func Fn9815(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, b, q, r, s, t, h, i, e, u, v, w, j, x, y int32
	var k, l, c, z, f, n, A, B, d, C, D, E, F, G, H, I int64
	var J, K, o, L, g float64
	p = m.G0
	b = p - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(q-(b+160)) < 131073 {
		goto c
	}
	Fn8678(m, b+160)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
c:
	k = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k
	l = *(*int64)(unsafe.Add(a, _consts[106]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	Fn10157(m, b+128, b+80, 1140680, 6352160)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	J = *(*float64)(unsafe.Add(a, uint32(l2)))
	i = base.I32_trunc_sat_f64_u(J)
	e = h + i
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if u == t {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if v == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = *(*int64)(unsafe.Add(a, uint32(h+w)))
	if c == 0 {
		goto a
	}
	if 18444492273895866367 < uint64(c) {
		goto e
	}
	d = 1
	g = base.F64_reinterpret_i64(c)
d:
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = g
	C = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	I = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		m.G0 = b + 2208
		return
	}
b:
	return
a:
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(i)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	A = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	Fn9424(m, b+112, b+64, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+120))
	L = *(*float64)(unsafe.Add(a, uint32(b)+112))
	d = B
	g = L
	goto d
e:
	if c&4398046511104 == 0 {
		goto f
	}
	j = b + 112
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
	z = *(*int64)(unsafe.Add(a, uint32(b)+120))
	K = *(*float64)(unsafe.Add(a, uint32(b)+112))
	f = z
	o = K
g:
	if base.I32_wrap_i64(f) != 0 {
		d = f
		g = o
		goto d
	}
	goto a
f:
	f = int64(uint64(c)>>43) & 255
	o = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto g
}
func Fn10075(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var S, n, o, p, T, U, V, W, X, q, r, s, Y, Z, aa, ab int32
	var t, u, ac, f, ad, ae, af, ag, ah, g, ai, v, aj, h, w, x int32
	var y, c, ak, z, al, am, i, an, ao, ap, aq, ar, j, A, B, k int32
	var d, as, C, D, E, at, au, e, av, F, G, H, aw, ax, b int32
	var ay, I, az, aA, J, aB, aC, l, K, aD, L, N, O, P, aE, Q int64
	var aF, aG, R, aH int64
	_ = ak
	switch l1 + -5 {
	case 0, 1, 4, 6, 7, 10, 23, 24, 25, 26, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86:
		goto j
	case 2:
		goto k
	default:
		b = 0
	case 27:
		goto l
	case 67:
		goto m
	}
a:
	return b
j:
	e = 1
	if l0 < e {
		b = e
		goto a
	}
	av = *(*int32)(unsafe.Add(a, _consts[74]))
	F = int32(uint32(l0) >> 5)
	G = av + F&67108608 + F&224
	aG = *(*int64)(unsafe.Add(a, uint32(G)))
	H = int32(uint32(l0) >> 4)
	R = int64(1) << (uint(base.I64_extend_i32_u(H)) % 64)
	if aG&R == 0 {
		b = e
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(G)+8))
	if aH&R == 0 {
		b = e
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, _consts[65]))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw+H))))
	b = base.B2i32(ax != l1&255)
	goto a
l:
	d = 1
	if l0 < d {
		b = d
		goto a
	}
	as = *(*int32)(unsafe.Add(a, _consts[74]))
	C = int32(uint32(l0) >> 5)
	D = as + C&67108608 + C&224
	aE = *(*int64)(unsafe.Add(a, uint32(D)))
	E = int32(uint32(l0) >> 4)
	Q = int64(1) << (uint(base.I64_extend_i32_u(E)) % 64)
	if aE&Q == 0 {
		b = d
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(D)+8))
	if aF&Q == 0 {
		b = d
		goto a
	}
	at = *(*int32)(unsafe.Add(a, _consts[65]))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at+E))))
	return base.B2i32(au != 32)
m:
	if l0 < 1 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, _consts[74]))
	q = int32(uint32(l0) >> 5)
	r = X + q&67108608 + q&224
	aA = *(*int64)(unsafe.Add(a, uint32(r)))
	s = int32(uint32(l0) >> 4)
	J = int64(1) << (uint(base.I64_extend_i32_u(s)) % 64)
	if aA&J == 0 {
		goto b
	}
	aB = *(*int64)(unsafe.Add(a, uint32(r)+8))
	if aB&J == 0 {
		goto b
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[65]))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z+s))))
	if aa == 72 {
		b = Y
		goto a
	}
b:
	if l0 < 1 {
		goto d
	}
	ab = 0
	t = *(*int32)(unsafe.Add(a, _consts[74]))
	u = int32(uint32(l0) >> 5)
	aC = *(*int64)(unsafe.Add(a, uint32(t+u&67108608+u&224)))
	if int64(uint64(aC)>>(uint(base.I64_extend_i32_u(int32(uint32(l0)>>4)))%64))&1 == 0 {
		goto n
	}
	ac = *(*int32)(unsafe.Add(a, _consts[76]))
	f = int32(uint32(l0) >> 13)
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac+f))))
	switch ad + -1 {
	case 0:
		goto o
	case 1:
		goto p
	default:
		g = ab
	}
e:
	l = base.I64_extend_i32_u(g)
q:
	if l < 16 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	h = aj + l0
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	x = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(w) < uint32(x) {
		goto r
	}
	y = x
s:
	K = base.I64_extend_i32_u(y) << 3
	c = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if c != l0+16 {
		goto t
	}
	k = base.B2i32(uint64(K+16) <= uint64(l))
f:
	return k
k:
	if l0 < 1 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, _consts[74]))
	n = int32(uint32(l0) >> 5)
	o = S + n&67108608 + n&224
	ay = *(*int64)(unsafe.Add(a, uint32(o)))
	p = int32(uint32(l0) >> 4)
	I = int64(1) << (uint(base.I64_extend_i32_u(p)) % 64)
	if ay&I == 0 {
		goto c
	}
	az = *(*int64)(unsafe.Add(a, uint32(o)+8))
	if az&I == 0 {
		goto c
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[65]))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U+p))))
	if V == 7 {
		b = T
		goto a
	}
c:
	W = Fn10058(m, l0)
	a = m.M
	return W
d:
	k = 0
	goto f
g:
	k = B
	goto f
n:
	ai = 0
	v = *(*int32)(unsafe.Add(a, _consts[66]))
	if uint32(v) <= uint32(l0) {
		B = ai
		goto g
	}
	l = base.I64_extend_i32_u(v) - base.I64_extend_i32_u(l0)
	goto q
p:
	ag = *(*int32)(unsafe.Add(a, _consts[78]))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+f*12)+8))
	g = ah << 13
	goto e
o:
	ae = *(*int32)(unsafe.Add(a, _consts[78]))
	af = int32(*(*uint16)(unsafe.Add(a, uint32(ae+f*12))))
	g = af
	goto e
r:
	y = w
	goto s
t:
	ak = base.B2i32(c < 1)
	if c < 1 {
		goto h
	}
	z = int32(uint32(c) >> 5)
	aD = *(*int64)(unsafe.Add(a, uint32(t+z&67108608+z&224)))
	if int64(uint64(aD)>>(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&1 == 0 {
		goto h
	}
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[76]))
	i = int32(uint32(c) >> 13)
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am+i))))
	switch an + -1 {
	case 0:
		goto u
	case 1:
		goto v
	default:
		j = al
	}
i:
	P = base.I64_extend_i32_u(j)
w:
	B = base.B2i32(K <= P)
	goto g
h:
	L = -1
	A = *(*int32)(unsafe.Add(a, _consts[66]))
	if uint32(A) <= uint32(c) {
		goto x
	}
	N = base.I64_extend_i32_u(A) - base.I64_extend_i32_s(c)
y:
	if c < 1 {
		goto z
	}
	O = N
A:
	P = O
	goto w
v:
	aq = *(*int32)(unsafe.Add(a, _consts[78]))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+i*12)+8))
	j = ar << 13
	goto i
u:
	ao = *(*int32)(unsafe.Add(a, _consts[78]))
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(ao+i*12))))
	j = ap
	goto i
x:
	N = L
	goto y
z:
	O = L
	goto A
}
func Fn15568(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var d, a, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	a = d - 336
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	e = *(*int32)(unsafe.Add(b, _consts[1]))
	f = *(*int32)(unsafe.Add(b, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = c
	h = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = h
	i = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = i
	j = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = j
	k = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = k
	l = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = l
	n = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = n
	o = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = p
	q = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = q
	r = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(a))) = c
	Fn7316(m, l0, f, a+192, a+176, a+160, a+144, a+128, a+112, a+96, a+80, a+64, a+48, a+32, a+16, a)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = a + 336
	return
}
func Fn17962(m *base.Module, l0 float64, l1 float64) float64 {
	var b, i, a, v, w, x, y, z, A, B, C, D, E, F, j, k int64
	var l, n, G, H, o, p, c, q, I, r, J int64
	var K, d, s, L, M, N, e, O, P, Q, R, t, f, g, S, T int32
	var u, U, V, h int32
	var W, X float64
	b = base.I64_reinterpret_f64(l1)
	i = b << 1
	if i == 0 {
		goto a
	}
	if base.F64_ne(l1, l1) != 0 {
		goto a
	}
	a = base.I64_reinterpret_f64(l0)
	K = 2047
	d = base.I32_wrap_i64(int64(uint64(a)>>52)) & K
	if d != K {
		goto f
	}
a:
	W = base.F64_mul(l0, l1)
	return base.F64_div(W, W)
f:
	v = a << 1
	if uint64(i) < uint64(v) {
		goto g
	}
	if v == i {
		goto h
	}
	X = l0
i:
	return X
g:
	s = base.I32_wrap_i64(int64(uint64(b)>>52)) & 2047
	if d != 0 {
		goto j
	}
	L = 0
	w = a << 12
	if w < 0 {
		e = L
		goto k
	}
	x = w
	M = L
l:
	N = M + -1
	y = x << 1
	if -1 < y {
		x = y
		M = N
		goto l
	}
	e = N
k:
	z = a << (uint(base.I64_extend_i32_u(1-e)) % 64)
	if s != 0 {
		B = z
		O = e
		goto b
	}
	C = z
	P = e
m:
	D = b << 12
	if 0 <= D {
		goto n
	}
	t = 0
o:
	j = b << (uint(base.I64_extend_i32_u(1-t)) % 64)
	k = C
	f = P
	g = t
p:
	if f <= g {
		o = k
		u = f
		goto c
	}
	l = k
	S = f
q:
	n = l - j
	if n <= -1 {
		G = l
		goto d
	}
	if n != 0 {
		G = n
		goto d
	}
	return base.F64_mul(l0, float64(0))
h:
	X = base.F64_mul(l0, float64(0))
	goto i
b:
	j = b&4503599627370495 | 4503599627370496
	k = B
	f = O
	g = s
	goto p
j:
	A = a&4503599627370495 | 4503599627370496
	if s == 0 {
		C = A
		P = d
		goto m
	}
	B = A
	O = d
	goto b
n:
	E = D
	Q = 0
r:
	R = Q + -1
	F = E << 1
	if -1 < F {
		E = F
		Q = R
		goto r
	}
	t = R
	goto o
c:
	p = o - j
	if p <= -1 {
		c = o
		goto e
	}
	if p != 0 {
		c = p
		goto e
	}
	return base.F64_mul(l0, float64(0))
s:
	o = H
	u = g
	goto c
d:
	H = G << 1
	T = S + -1
	if g < T {
		l = H
		S = T
		goto q
	}
	goto s
e:
	if 4503599627370495 < uint64(c) {
		r = c
		h = u
		goto t
	}
	q = c
	U = u
u:
	V = U + -1
	I = q << 1
	if uint64(q) < 2251799813685248 {
		q = I
		U = V
		goto u
	}
	r = I
	h = V
t:
	if h <= 0 {
		goto v
	}
	J = r + -4503599627370496 | base.I64_extend_i32_u(h)<<52
w:
	return base.F64_reinterpret_i64(J | a&int64(-9223372036854775807-1))
v:
	J = int64(uint64(r) >> (uint(base.I64_extend_i32_u(1-h)) % 64))
	goto w
}
