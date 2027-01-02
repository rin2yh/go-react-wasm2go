package p314

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p313"
	"math"
	"unsafe"
)

func Fn38(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var k, b, l, n, o, d, p, q, r, s, t int32
	var e, f, u, v, w, g, x, y, z, A, B, C, D, E, F, G int64
	var c, H, I, h int64
	var J, K, i, j float64
	k = m.G0
	b = k - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(l-(b+192)) < 131073 {
		goto d
	}
	Fn8678(m, b+192)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
d:
	e = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if e == 0 {
		goto a
	}
	if e != 7 {
		goto f
	}
	J = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(J) == 0 {
		goto a
	}
f:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 37
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	d = o + l1
	K = *(*float64)(unsafe.Add(a, uint32(d)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = K
	f = int64(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	u = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	v = *(*int64)(unsafe.Add(a, uint32(l4)))
	w = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	Fn9878(m, b+144, b+112, b+96)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if 1 < uint64(g+-1) {
		goto g
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+144))
	j = float64(0)
	if base.F64_gt(i, j)|base.F64_lt(i, j) == 1 {
		goto e
	}
a:
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if t == 0 {
		goto h
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn10004(m, l0, b+16, b)
	a = m.M
c:
	m.G0 = b + 2240
	return
b:
	return
e:
	z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	Fn10157(m, b+176, b+64, 504728, 4386984)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if s == 0 {
		goto i
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	Fn10004(m, l0, b+48, b+32)
	a = m.M
	goto c
g:
	if g == 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y
	q = Fn10003(m, b+80)
	a = m.M
	if q == 0 {
		goto a
	}
	goto e
i:
	F = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	goto c
h:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	goto c
}
func Fn51(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, b, u, v, w, g, x, h, y, i, j, z, A int32
	var k, B, C, d, c, l, D, E, n, F, G, H, I int64
	var J, K, e, o, p, q, r, L, s, f float64
	t = m.G0
	b = t - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(u-(b+176)) < 131073 {
		goto c
	}
	Fn8678(m, b+176)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	Fn10157(m, b+144, b+80, 3152, 5542584)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+144))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = J
	d = *(*int64)(unsafe.Add(a, uint32(b)+152))
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	x = *(*int32)(unsafe.Add(a, uint32(g+l1)))
	h = g + x
	K = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[2])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = K
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	l = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[3]))))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	D = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	E = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	Fn9870(m, b+128, b+64, b+48, b+32)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if 1 < uint64(n+-1) {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	e = float64(0)
	o = *(*float64)(unsafe.Add(a, uint32(b)+128))
	i = base.F64_gt(o, e) | base.F64_lt(o, e)
	if i != 0 {
		goto g
	}
	p = float64(1)
h:
	*(*float64)(unsafe.Add(a, uint32(l0))) = p
	if i == 0 {
		goto b
	}
d:
	m.G0 = b + 2224
	return
a:
	return
b:
	r = float64(1)
	if base.I32_wrap_i64(d) == 72 {
		f = r
		goto e
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn9872(m, b+96, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if A != 0 {
		f = r
		goto e
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+96))
	if base.I32_trunc_sat_f64_u(L) != 0 {
		goto i
	}
	s = float64(0)
j:
	f = s
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	goto d
f:
	if n == 0 {
		goto b
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	j = Fn10003(m, b+16)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if j != 0 {
		goto k
	}
	q = float64(1)
l:
	*(*float64)(unsafe.Add(a, uint32(l0))) = q
	if j != 0 {
		goto d
	}
	goto b
g:
	p = e
	goto h
k:
	q = float64(0)
	goto l
i:
	s = float64(1)
	goto j
}
func Fn144(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, b, n, o, p, q, r, d, e, s, t, f, g, u, v, w int32
	var c, x, y, h, z, A, B, C, D, i, E, j, F, G, H, I int64
	var J, K, L, k int64
	var N, O, P, Q float64
	l = m.G0
	b = l - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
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
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	x = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	Fn10157(m, b+176, b+112, 137896, 5549424)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if h == 0 {
		goto c
	}
	if h != 7 {
		goto d
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+176))
	if base.I32_trunc_sat_f64_u(N) == 0 {
		goto c
	}
d:
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	f = q
e:
	g = f + l1
	P = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[6])))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = P
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[7]))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	E = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	Fn10157(m, b+128, b+64, 127168, 5549568)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+128))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = Q
	j = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	F = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	H = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	Fn9876(m, b+128, b+48, b+32, b+16, b)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		k = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
		*(*int64)(unsafe.Add(a, uint32(l0))) = k
		m.G0 = b + 2240
		return
	}
a:
	return
f:
	Fn10017(m, 42, 96824)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	r = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = d + l1
	z = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[4]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = z
	O = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = O
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s == r {
		goto f
	}
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	Fn9166(m, b+144, b+96, 137896, b+80, 5549496, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = d
	goto e
}
func Fn249(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, b, n, o, p, q, r, d, e, s, t, f, g, u, v, w int32
	var c, x, y, h, z, A, B, C, D, i, E, j, F, G, H, I int64
	var J, K, L, k int64
	var N, O, P, Q float64
	l = m.G0
	b = l - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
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
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	x = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	Fn10157(m, b+176, b+112, 137896, 5571168)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if h == 0 {
		goto c
	}
	if h != 7 {
		goto d
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+176))
	if base.I32_trunc_sat_f64_u(N) == 0 {
		goto c
	}
d:
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	f = q
e:
	g = f + l1
	P = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[10])))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = P
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[11]))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	E = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	Fn10157(m, b+128, b+64, 127168, 5571312)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+128))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = Q
	j = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	F = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	H = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	Fn9876(m, b+128, b+48, b+32, b+16, b)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		k = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
		*(*int64)(unsafe.Add(a, uint32(l0))) = k
		m.G0 = b + 2240
		return
	}
a:
	return
f:
	Fn10017(m, 42, 96824)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	r = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = d + l1
	z = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[8]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = z
	O = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[9])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = O
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s == r {
		goto f
	}
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	Fn9166(m, b+144, b+96, 137896, b+80, 5571240, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = d
	goto e
}
func Fn331(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, b, n, o, p, q, r, d, e, s, t, f, g, u, v, w int32
	var c, x, y, h, z, A, B, C, D, i, E, j, F, G, H, I int64
	var J, K, L, k int64
	var N, O, P, Q float64
	l = m.G0
	b = l - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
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
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	x = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	Fn10157(m, b+176, b+112, 137896, 5571816)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if h == 0 {
		goto c
	}
	if h != 7 {
		goto d
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+176))
	if base.I32_trunc_sat_f64_u(N) == 0 {
		goto c
	}
d:
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	f = q
e:
	g = f + l1
	P = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[10])))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = P
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[11]))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	E = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	Fn10157(m, b+128, b+64, 127168, 5571960)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+128))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = Q
	j = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	F = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	H = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	Fn9876(m, b+128, b+48, b+32, b+16, b)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		k = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
		*(*int64)(unsafe.Add(a, uint32(l0))) = k
		m.G0 = b + 2240
		return
	}
a:
	return
f:
	Fn10017(m, 42, 96824)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	r = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = d + l1
	z = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[12]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = z
	O = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[13])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = O
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s == r {
		goto f
	}
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	Fn9166(m, b+144, b+96, 137896, b+80, 5571888, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = d
	goto e
}
func Fn425(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var q, a, r, s, e, t, f, u, v, w, x, y int32
	var z, g, h float64
	var i, A, d, B, C, D, E, j, F, G, k, c, l, n, o, p int64
	var H, I int64
	q = m.G0
	a = q - 2336
	m.G0 = a
	if 33030144 <= uint32(a+288) {
		goto c
	}
	r = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(r-(a+288)) < 131073 {
		goto c
	}
	Fn8678(m, a+288)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	t = *(*int32)(unsafe.Add(b, uint32(e+l1)))
	f = e + t
	z = *(*float64)(unsafe.Add(b, uint32(f)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+272)) = z
	i = int64(*(*uint8)(unsafe.Add(b, uint32(f)+64)))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = i
	A = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = A
	Fn10157(m, a+256, a+144, 503616, 4430904)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = d
	B = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = C
	D = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = D
	E = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = E
	Fn9870(m, l0, a+128, a+112, a+96)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	if 1 < uint64(j+-1) {
		goto d
	}
	g = *(*float64)(unsafe.Add(b, uint32(l0)))
	h = float64(0)
	if base.F64_gt(g, h)|base.F64_lt(g, h) != 1 {
		goto b
	}
e:
	m.G0 = a + 2336
	return
a:
	return
b:
	k = 6
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = k
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = c
	l = 7
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = l
	n = 4692644021653209088
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = n
	o = 195
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = c
	p = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	Fn9118(m, a+224, a+64, a+48, a+32, a+16)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a))) = I
	Fn10015(m, a)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if j == 0 {
		goto b
	}
	F = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = F
	G = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = G
	w = Fn10003(m, a+80)
	b = m.M
	if w != 0 {
		goto e
	}
	goto b
	goto b
}
func Fn427(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, d, c, e, v, w, x, y int32
	var f, g, h, i, j, k, l, n, z, A, B, o, p, q, C, D int64
	var E int64
	var F, G, H, I float64
	r = m.G0
	b = r - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+176)) < 131073 {
		goto a
	}
	Fn8678(m, b+176)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
a:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	d = Fn10114(m, l1, 4)
	a = m.M
	c = u + d
	F = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = F
	g = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(g)
	if uint32(base.I32_wrap_i64(g)) < 3 {
		goto c
	}
	Fn10056(m, d)
	a = m.M
c:
	G = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = G
	h = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(h)
	if uint32(base.I32_wrap_i64(h)) < 3 {
		goto d
	}
	Fn10056(m, d)
	a = m.M
d:
	H = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = H
	i = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(i)
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto e
	}
	Fn10056(m, d)
	a = m.M
e:
	I = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = I
	j = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(j)
	if uint32(base.I32_wrap_i64(j)) < 3 {
		goto f
	}
	Fn10056(m, d)
	a = m.M
f:
	Fn9120(m, l0, 2)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[14]))
	v = Fn10113(m, e+4849, d)
	a = m.M
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = k
	l = 4686476173738246144
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(v)
	n = 6
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	z = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	B = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	Fn9433(m, b+128, b+80, b+64, b+48)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = Fn10113(m, e+4850, d)
	a = m.M
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	p = 4686476173738246144
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(x)
	q = 6
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	C = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	E = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn9217(m, b+128, b+32, b+16, b)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		m.G0 = b + 2224
		return
	}
b:
	return
}
func Fn434(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, b, n, o, p, q, r, d, e, s, t, f, g, u, v, w int32
	var c, x, y, h, z, A, B, C, D, i, E, j, F, G, H, I int64
	var J, K, L, k int64
	var N, O, P, Q float64
	l = m.G0
	b = l - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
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
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	x = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	Fn10157(m, b+176, b+112, 137896, 5572032)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if h == 0 {
		goto c
	}
	if h != 7 {
		goto d
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+176))
	if base.I32_trunc_sat_f64_u(N) == 0 {
		goto c
	}
d:
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	f = q
e:
	g = f + l1
	P = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[10])))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = P
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[11]))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	E = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	Fn10157(m, b+128, b+64, 127168, 5572176)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+128))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = Q
	j = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	F = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	H = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	Fn9876(m, b+128, b+48, b+32, b+16, b)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		k = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
		*(*int64)(unsafe.Add(a, uint32(l0))) = k
		m.G0 = b + 2240
		return
	}
a:
	return
f:
	Fn10017(m, 42, 96824)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	r = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = d + l1
	z = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[15]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = z
	O = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[16])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = O
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s == r {
		goto f
	}
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	Fn9166(m, b+144, b+96, 137896, b+80, 5572104, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = d
	goto e
}
func Fn721(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, b, n, o, p, e, q, c, h, r, s, d, t int32
	var u, g, i float64
	var f, j, v, w, x, k, y, z, A, B, C, D, E, F, G, H int64
	var I, J, K, L int64
	l = m.G0
	b = l - 2272
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(n-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
b:
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	e = p + l1
	u = *(*float64)(unsafe.Add(a, uint32(e)+216))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = u
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	j = int64(*(*uint8)(unsafe.Add(a, uint32(e)+224)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	v = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	Fn9870(m, b+160, b+128, b+112, b+96)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	g = *(*float64)(unsafe.Add(a, uint32(e)+24))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = base.I64_extend_i32_u(c)
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = g
	i = *(*float64)(unsafe.Add(a, uint32(b)+160))
	k = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if k != 1 {
		goto d
	}
	d = base.B2i32(c == 1) & base.F64_eq(i, g)
a:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_s(d)
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if t == 0 {
		goto e
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2272
	return
c:
	return
d:
	h = base.I32_wrap_i64(k)
	if h&-129 != 67 {
		goto g
	}
	if c&127 == 67 {
		y = *(*int64)(unsafe.Add(a, uint32(b)+168))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
		z = *(*int64)(unsafe.Add(a, uint32(b)+160))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
		A = *(*int64)(unsafe.Add(a, uint32(b)+2256))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
		B = *(*int64)(unsafe.Add(a, uint32(b)+2264))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
		r = Fn10130(m, b+48, b+32)
		a = m.M
		d = r
		goto a
	}
g:
	if h != c {
		d = 0
		goto a
	}
	if c == 4 {
		C = *(*int64)(unsafe.Add(a, uint32(b)+168))
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
		D = *(*int64)(unsafe.Add(a, uint32(b)+160))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
		E = *(*int64)(unsafe.Add(a, uint32(b)+2256))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
		F = *(*int64)(unsafe.Add(a, uint32(b)+2264))
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
		s = Fn10146(m, b+80, b+64)
		a = m.M
		d = base.B2i32(s == 0)
		goto a
	}
	d = base.B2i32(base.I32_trunc_sat_f64_u(i) == base.I32_trunc_sat_f64_u(g))
	goto a
e:
	K = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
	goto f
}
func Fn726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, b, n, o, p, q, r, d, e, s, t, f, g, u, v, w int32
	var c, x, y, h, z, A, B, C, D, i, E, j, F, G, H, I int64
	var J, K, L, k int64
	var N, O, P, Q float64
	l = m.G0
	b = l - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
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
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	x = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	Fn10157(m, b+176, b+112, 137896, 5572248)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if h == 0 {
		goto c
	}
	if h != 7 {
		goto d
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+176))
	if base.I32_trunc_sat_f64_u(N) == 0 {
		goto c
	}
d:
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	f = q
e:
	g = f + l1
	P = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[10])))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = P
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[11]))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	E = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	Fn10157(m, b+128, b+64, 127168, 5572392)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+128))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = Q
	j = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	F = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	H = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	Fn9876(m, b+128, b+48, b+32, b+16, b)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		k = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
		*(*int64)(unsafe.Add(a, uint32(l0))) = k
		m.G0 = b + 2240
		return
	}
a:
	return
f:
	Fn10017(m, 42, 96824)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	r = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = d + l1
	z = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[17]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = z
	O = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[18])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = O
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s == r {
		goto f
	}
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	Fn9166(m, b+144, b+96, 137896, b+80, 5572320, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = d
	goto e
}
func Fn786(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var n, a, o, p, q, e, f, r, s, t, u, v, w int32
	var c, g, x, y, z, d, h, i, j, A, B, C, D, E, F, G int64
	var H, k int64
	var I, l float64
	n = m.G0
	a = n - 2272
	m.G0 = a
	if 33030144 <= uint32(a+224) {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(o-(a+224)) < 131073 {
		goto b
	}
	Fn8678(m, a+224)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = c
	q = *(*int32)(unsafe.Add(b, _consts[0]))
	e = q + l1
	I = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = I
	f = int32(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	g = base.I64_extend_i32_u(f) & 255
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = g
	x = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = g
	Fn10157(m, a+192, a+96, 265936, 4612776)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = z
	Fn9067(m, a+128, a+80)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = d
	l = *(*float64)(unsafe.Add(b, uint32(a)+128))
	*(*float64)(unsafe.Add(b, uint32(a)+176)) = l
	if base.I32_wrap_i64(d) != 4 {
		goto c
	}
	h = 195
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = h
	i = 4683343939988619264
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = h
	Fn9085(m, a+160, a+64)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	A = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = D
	Fn9558(m, a+144, a+48, a+32)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
e:
	if f&255 != 0 {
		goto f
	}
	Fn10017(m, 42, 96824)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = 4607182418800017408
	j = 1
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = j
	if d != j {
		goto d
	}
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+144)) = base.F64_add(l, float64(1))
	goto e
f:
	E = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = H
	Fn9166(m, a+128, a+16, 265936, a, 4612848, 1)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(b, uint32(l0))) = k
	m.G0 = a + 2272
	return
}
func Fn944(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, c, e, o, f, p, q, r, g, d, s, h, t int32
	var u, v int32
	var w, x, y float64
	var i, z, A, B, C, D, E, j, F, G, H, I, J, K, L, N int64
	var O, P, Q int64
	k = m.G0
	b = k - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(l-(b+272)) < 131073 {
		goto b
	}
	Fn8678(m, b+272)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	e = c + l1
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	f = c + o
	w = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = w
	i = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	z = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = z
	Fn10157(m, b+240, b+128, 6328, 3672600)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = B
	Fn10157(m, b+224, b+112, 134064, 3672672)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = D
	Fn10157(m, b+208, b+96, 317152, 3672744)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	E = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = E
	x = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = x
	g = 2
	Fn9120(m, b+176, g)
	a = m.M
	y = *(*float64)(unsafe.Add(a, uint32(b)+176))
	d = c + base.I32_trunc_sat_f64_u(y)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(g)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4607182418800017408
	s = 1
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(s)
	h = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	if h != 0 {
		goto c
	}
	t = Fn10115(m, 318728)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(t)
	j = 72
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	F = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	Fn9394(m, b+144, b+80, 2229432, b+64)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
d:
	I = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Q
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		m.G0 = b + 2320
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(h)
	goto d
}
func Fn1061(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, b, s, t, f, c, g, u, d, v, i, w, x, y int32
	var j, z, A, B, C, D, k, E, F, G, l, e, n, H, o int64
	var h, p, q, I, J float64
	r = m.G0
	b = r - 2208
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+144)) < 131073 {
		goto c
	}
	Fn8678(m, b+144)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	c = f + l1
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	h = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = base.I64_extend_i32_u(g) & 255
	if 1 < uint32((g+-1)&255) {
		goto e
	}
	p = float64(0)
	if base.F64_gt(h, p)|base.F64_lt(h, p) != 1 {
		goto b
	}
d:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = b + 2208
	return
a:
	return
b:
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = C
	Fn9120(m, b+128, 2)
	a = m.M
	q = *(*float64)(unsafe.Add(a, uint32(b)+128))
	d = f + base.I32_trunc_sat_f64_u(q)
	D = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(D)
	I = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = I
	v = 1
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(v)
	i = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[20])))
	if i != 0 {
		goto f
	}
	w = Fn10115(m, 483424)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(w)
	k = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	E = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	Fn9394(m, b+96, b+48, 2294808, b+32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
g:
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = q
	l = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(l)
	if uint32(base.I32_wrap_i64(l)) < 3 {
		goto h
	}
	Fn10056(m, l1)
	a = m.M
h:
	J = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = J
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	n = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	H = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	Fn9881(m, b+96, b+16, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto d
e:
	if g&255 == 0 {
		goto b
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	u = Fn10003(m, b+64)
	a = m.M
	if u != 0 {
		goto d
	}
	goto b
f:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(i)
	goto g
}
func Fn1071(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, b, n, o, p, q, r, d, e, s, t, f, g, u, v, w int32
	var c, x, y, h, z, A, B, C, D, i, E, j, F, G, H, I int64
	var J, K, L, k int64
	var N, O, P, Q float64
	l = m.G0
	b = l - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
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
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	x = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	Fn10157(m, b+176, b+112, 137896, 5566200)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if h == 0 {
		goto c
	}
	if h != 7 {
		goto d
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+176))
	if base.I32_trunc_sat_f64_u(N) == 0 {
		goto c
	}
d:
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	f = q
e:
	g = f + l1
	P = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[10])))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = P
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[11]))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	E = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	Fn10157(m, b+128, b+64, 127168, 5566344)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+128))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = Q
	j = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	F = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	H = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	Fn9876(m, b+128, b+48, b+32, b+16, b)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		k = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
		*(*int64)(unsafe.Add(a, uint32(l0))) = k
		m.G0 = b + 2240
		return
	}
a:
	return
f:
	Fn10017(m, 42, 96824)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	r = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = d + l1
	z = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[21]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = z
	O = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[22])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = O
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s == r {
		goto f
	}
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	Fn9166(m, b+144, b+96, 137896, b+80, 5566272, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = d
	goto e
}
func Fn1163(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, b, n, o, p, q, r, d, e, s, t, f, g, u, v, w int32
	var c, x, y, h, z, A, B, C, D, i, E, j, F, G, H, I int64
	var J, K, L, k int64
	var N, O, P, Q float64
	l = m.G0
	b = l - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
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
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	x = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	Fn10157(m, b+176, b+112, 137896, 5566992)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if h == 0 {
		goto c
	}
	if h != 7 {
		goto d
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+176))
	if base.I32_trunc_sat_f64_u(N) == 0 {
		goto c
	}
d:
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	f = q
e:
	g = f + l1
	P = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[10])))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = P
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[11]))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	E = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	Fn10157(m, b+128, b+64, 127168, 5567136)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+128))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = Q
	j = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	F = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	H = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	Fn9876(m, b+128, b+48, b+32, b+16, b)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		k = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
		*(*int64)(unsafe.Add(a, uint32(l0))) = k
		m.G0 = b + 2240
		return
	}
a:
	return
f:
	Fn10017(m, 42, 96824)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	r = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = d + l1
	z = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[23]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = z
	O = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[24])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = O
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s == r {
		goto f
	}
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	Fn9166(m, b+144, b+96, 137896, b+80, 5567064, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = d
	goto e
}
func Fn1203(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, j, k, e, l, n, o, p, q, r int32
	var c, s, t, u, f, v, w, x, d, y, z, A, B, C, D, E int64
	var F, G, H, I, J int64
	var K float64
	g = m.G0
	b = g - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(h-(b+240)) < 131073 {
		goto b
	}
	Fn8678(m, b+240)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	Fn10157(m, b+224, b+128, 503488, 4381152)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if u&4294967167 != 67 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	e = k + l1
	K = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = K
	f = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	v = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = v
	Fn10157(m, b+208, b+112, 503136, 4381224)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = x
	Fn10157(m, b+192, b+96, 503488, 4381296)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	y = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	Fn9876(m, b+176, b+80, b+64, b+48, b+32)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if l == 0 {
		goto d
	}
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	Fn9166(m, b+144, b+16, 503488, b, 4381368, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	m.G0 = b + 2288
	return
a:
	return
d:
	Fn10017(m, 42, 96824)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1521(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var q, b, r, s, h, c, i, d, t, e, g, u, j, k, l, v int32
	var w, x int32
	var n, y, z, A, B, C, o, p, D, E, f, F, G, H, I, J int64
	var K, L, N, O, P int64
	var Q, R, S float64
	q = m.G0
	b = q - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(r-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = n
	h = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	i = c + l1
	y = int64(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = y
	Q = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = Q
	R = *(*float64)(unsafe.Add(a, uint32(l3)))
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
	g = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[25])))
	if int32(uint32(g)>>16) != e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	j = c + u
	k = g & 65535
	l = k << 3
	A = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = A
	S = *(*float64)(unsafe.Add(a, uint32(j+l+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = S
g:
	o = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p
	D = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = E
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	F = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	Fn9933(m, b+160, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if x == 0 {
		goto h
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	Fn10004(m, l0, b+16, b)
	a = m.M
i:
	m.G0 = b + 2256
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(R)
	goto e
c:
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	Fn9162(m, b+144, b+112, 214592, 4151688)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto g
h:
	O = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	goto i
}
func Fn1661(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, k, l, n, e, o, p, q, r int32
	var c, s, t, u, v, w, x, y, z, A, d, B, C, D, E, F int64
	var G, H, I, J, K, L, N, f int64
	var O float64
	g = m.G0
	b = g - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(h-(b+240)) < 131073 {
		goto c
	}
	Fn8678(m, b+240)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	s = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	Fn10157(m, b+224, b+128, 129200, 4044336)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = v
	Fn10157(m, b+208, b+112, 97528, 4044408)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = x
	l = Fn10129(m, b+96, 102208, 10)
	a = m.M
	if l == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	e = n + l1
	y = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = y
	O = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = O
	z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	Fn10157(m, b+176, b+80, 129200, 4044480)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	B = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	Fn9870(m, b+160, b+64, b+48, b+32)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q == 0 {
		goto e
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn10004(m, l0, b+16, b)
	a = m.M
b:
	m.G0 = b + 2288
	return
a:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto f
	}
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	goto b
e:
	J = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	goto b
f:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	goto b
}
func Fn1792(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, p, h, d, e, q, f, g, r, i, j, k, s, t int32
	var u, v, w int32
	var c, x, y, z, A, B, C, D, E, F, G, H, I, J, K, L int64
	var N, O, P, l int64
	var Q, R float64
	n = m.G0
	b = n - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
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
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	h = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = *(*float64)(unsafe.Add(a, uint32(l1)))
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if x == 7 {
		goto e
	}
	e = h
f:
	if e == 0 {
		f = h
		goto g
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = q
g:
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[26])))
	if int32(uint32(g)>>16) != f {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	i = d + r
	j = g & 65535
	k = j << 3
	y = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	R = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = R
d:
	B = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	Fn10157(m, b+160, b+80, 214592, 3720192)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	Fn10157(m, b+144, b+64, 132312, 3720264)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	Fn10157(m, b+128, b+48, 368, 3720336)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	Fn9901(m, b+112, b+32, b+16, b)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		l = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
		*(*int64)(unsafe.Add(a, uint32(l0))) = l
		m.G0 = b + 2240
		return
	}
a:
	return
e:
	e = base.I32_trunc_sat_f64_u(Q)
	goto f
c:
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	Fn9162(m, b+112, b+96, 263216, 3720120)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1937(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, b, u, v, w, d, j, e, c, k, f, x, g, i, y, l int32
	var n, o, z, A, B, C int32
	var h, p, q, r, D, E, F, G, H, I, s, J, K, L, N, O int64
	var P, Q, R, S, T float64
	t = m.G0
	b = t - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(u-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
a:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h
	w = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	j = 3
	e = Fn10114(m, w, j)
	a = m.M
	c = d + e
	P = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = P
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(p)
	if uint32(base.I32_wrap_i64(p)) < uint32(j) {
		goto e
	}
	Fn10056(m, e)
	a = m.M
e:
	Q = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = Q
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(q)
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto f
	}
	Fn10056(m, e)
	a = m.M
f:
	R = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = R
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(r)
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto g
	}
	Fn10056(m, e)
	a = m.M
g:
	k = 0
	S = *(*float64)(unsafe.Add(a, uint32(l1)))
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if D == 7 {
		goto h
	}
	f = k
i:
	if f == 0 {
		g = k
		goto j
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(d+f)+6)))
	g = x
j:
	if g == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d+g<<2&28)+uint32(_consts[27])))
	if int32(uint32(i)>>16) != g {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d+f)+12))
	l = d + y
	n = i & 65535
	o = n << 3
	E = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	T = *(*float64)(unsafe.Add(a, uint32(l+o+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = T
d:
	H = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = I
	A = *(*int32)(unsafe.Add(a, _consts[14]))
	B = Fn10113(m, A+1931, e)
	a = m.M
	s = 6
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s
	J = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(B)
	K = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	O = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		m.G0 = b + 2160
		return
	}
b:
	return
h:
	f = base.I32_trunc_sat_f64_u(S)
	goto i
c:
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	Fn9162(m, b+64, b+48, 289816, 3280560)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn1959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var k, b, l, n, o, c, p, q, r, s int32
	var t, f, g, u float64
	var d, h, v, w, x, y, z, i, A, B, j, e, C, D, E, F int64
	var G, H, I, J, K, L, N int64
	k = m.G0
	b = k - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(l-(b+256)) < 131073 {
		goto c
	}
	Fn8678(m, b+256)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	c = o + l1
	t = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = t
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	v = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	Fn9876(m, b+224, b+144, b+128, b+112, b+96)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if 1 < uint64(i+-1) {
		goto e
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+224))
	g = float64(0)
	if base.F64_gt(f, g)|base.F64_lt(f, g) != 1 {
		goto b
	}
d:
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if s == 0 {
		goto f
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	Fn10004(m, l0, b+16, b)
	a = m.M
g:
	m.G0 = b + 2304
	return
a:
	return
b:
	u = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = u
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	C = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	Fn9870(m, b+176, b+64, b+48, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = G
	goto d
e:
	if i == 0 {
		goto b
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	q = Fn10003(m, b+80)
	a = m.M
	if q != 0 {
		goto d
	}
	goto b
f:
	L = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	goto g
}
func Fn2052(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, b, t, u, h, c, d, e, v, f, g, w, i, j, k, x int32
	var y, z int32
	var l, n, A, B, C, D, E, o, F, p, q, G, H, I, J, K int64
	var L, N, O int64
	var r, P, Q float64
	s = m.G0
	b = s - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(t-(b+192)) < 131073 {
		goto b
	}
	Fn8678(m, b+192)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = l
	h = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	d = c + l1
	n = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n
	r = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = r
	if n == 7 {
		goto e
	}
	e = h
f:
	if e == 0 {
		f = h
		goto g
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = v
g:
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[28])))
	if int32(uint32(g)>>16) != f {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	i = c + w
	j = g & 65535
	k = j << 3
	A = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = A
	P = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = P
d:
	D = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = E
	Q = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = Q
	o = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	Fn10157(m, b+128, b+80, 111736, 6140544)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = p
	q = 4693607056400187392
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = q
	G = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		m.G0 = b + 2240
		return
	}
a:
	return
e:
	e = base.I32_trunc_sat_f64_u(r)
	goto f
c:
	B = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	Fn9162(m, b+144, b+96, 871976, 6140472)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn2069(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, n, o, p, q, r, s, t int32
	var c, u, v, w, x, d, y, z, A, B, C, D, E, F, G, H int64
	var e, I, J int64
	var K, f, g, h float64
	i = m.G0
	b = i - 2240
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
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
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	Fn10157(m, b+160, b+112, 97528, 3572952)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = x
	n = Fn10129(m, b+96, 101744, 15)
	a = m.M
	if n == 0 {
		goto b
	}
	d = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if d == 0 {
		goto d
	}
	if d != 7 {
		goto e
	}
	K = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(K) == 0 {
		goto d
	}
e:
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	Fn10157(m, b+144, b+80, 131160, 3573024)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	Fn10157(m, b+128, b+64, 141216, 3573096)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	q = Fn10129(m, b+48, 6344, 1)
	a = m.M
	if q == 0 {
		goto b
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	Fn2068(m, b+2224, b+32, b+16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	if 1 < uint64(e+-1) {
		goto f
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	g = float64(0)
	if base.F64_gt(f, g)|base.F64_lt(f, g) != 1 {
		goto b
	}
g:
	h = float64(1)
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = b + 2240
	return
a:
	return
d:
	Fn10017(m, 42, 96968)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	h = float64(0)
	goto h
f:
	if e == 0 {
		goto b
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	s = Fn10003(m, b)
	a = m.M
	if s != 0 {
		goto g
	}
	goto b
	goto b
}
func Fn2131(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var o, a, p, q, r, c, s, t, u, v, w int32
	var x, g, h, i, y, z, d float64
	var j, A, B, C, D, E, k, l, F, G, e, n, H, I, J, K int64
	var L, N, O, P, f int64
	o = m.G0
	a = o - 2272
	m.G0 = a
	if 33030144 <= uint32(a+224) {
		goto d
	}
	p = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(p-(a+224)) < 131073 {
		goto d
	}
	Fn8678(m, a+224)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	r = *(*int32)(unsafe.Add(b, _consts[0]))
	c = r + l1
	x = *(*float64)(unsafe.Add(b, uint32(c)+168))
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = x
	j = int64(*(*uint8)(unsafe.Add(b, uint32(c)+176)))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = j
	A = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	B = *(*int64)(unsafe.Add(b, uint32(l2)))
	C = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = A
	Fn9878(m, a+192, a+128, a+112)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = E
	Fn10157(m, a+176, a+96, 151160, 4368696)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+184))
	if 1 < uint64(k+-1) {
		goto e
	}
	g = float64(0)
	h = *(*float64)(unsafe.Add(b, uint32(a)+176))
	if base.F64_gt(h, g)|base.F64_lt(h, g) == 1 {
		goto b
	}
	f = 7
	d = g
c:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = f
	*(*float64)(unsafe.Add(b, uint32(l0))) = d
	m.G0 = a + 2272
	return
a:
	return
b:
	y = *(*float64)(unsafe.Add(b, uint32(c)+248))
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = y
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = e
	n = int64(*(*uint8)(unsafe.Add(b, uint32(c)+256)))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	H = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = H
	I = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = I
	J = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = L
	Fn9876(m, a+144, a+64, a+48, a+32, a+16)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a))) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = O
	Fn10157(m, a+144, a, 3152, 4368768)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(b, uint32(a)+152))
	z = *(*float64)(unsafe.Add(b, uint32(a)+144))
	f = P
	d = z
	goto c
e:
	l = 7
	i = float64(0)
	if k == 0 {
		f = l
		d = i
		goto c
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = G
	u = Fn10003(m, a+80)
	b = m.M
	if u == 0 {
		f = l
		d = i
		goto c
	}
	goto b
	goto b
}
func Fn2270(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, b, s, t, i, u, f, v, j, g, w, x, c int32
	var k, d, y, z, l, n, A, B, C, D, E, F, G, H int64
	var h, e, o, p, q float64
	_ = u
	r = m.G0
	b = r - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+96)) < 131073 {
		goto c
	}
	Fn8678(m, b+96)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
c:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	h = *(*float64)(unsafe.Add(a, uint32(l3)))
	d = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if d != 1 {
		goto e
	}
	if base.F64_ne(h, float64(21)) != 0 {
		goto f
	}
g:
	e = float64(1)
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	o = float64(0)
	if base.F64_gt(e, o)|base.F64_lt(e, o) != 1 {
		goto i
	}
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	Fn10157(m, b+80, b+64, 145296, 3795864)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto d
	}
	l = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	p = *(*float64)(unsafe.Add(a, uint32(l1)))
	q = *(*float64)(unsafe.Add(a, uint32(b)+80))
	n = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if n != 1 {
		goto j
	}
	c = base.B2i32(l == 1) & base.F64_eq(q, p)
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(c)
i:
	m.G0 = b + 2144
	return
d:
	return
b:
	e = base.F64_convert_i32_u(f)
	goto h
f:
	f = base.F64_eq(h, float64(22))
	goto b
e:
	i = base.I32_trunc_sat_f64_u(h)
	u = base.B2i32(base.I32_wrap_i64(d) != 1)
	if base.I32_wrap_i64(d) != 1 {
		goto k
	}
	if i == 21 {
		goto g
	}
k:
	if base.I32_wrap_i64(d) != 1 {
		f = 0
		goto b
	}
	f = base.B2i32(i == 22)
	goto b
j:
	j = base.I32_wrap_i64(l)
	g = base.I32_wrap_i64(n)
	if g&-129 != 67 {
		goto l
	}
	if j&-129 == 67 {
		A = *(*int64)(unsafe.Add(a, uint32(b)+88))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
		B = *(*int64)(unsafe.Add(a, uint32(b)+80))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
		C = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(b))) = C
		D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
		w = Fn10130(m, b+16, b)
		a = m.M
		c = w
		goto a
	}
l:
	if g != j {
		c = 0
		goto a
	}
	if g == 4 {
		E = *(*int64)(unsafe.Add(a, uint32(b)+88))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
		F = *(*int64)(unsafe.Add(a, uint32(b)+80))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
		G = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
		H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
		x = Fn10146(m, b+48, b+32)
		a = m.M
		c = base.B2i32(x == 0)
		goto a
	}
	c = base.B2i32(base.I32_trunc_sat_f64_u(q) == base.I32_trunc_sat_f64_u(p))
	goto a
}
func Fn2555(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, b, q, r, s, e, t, u, v, w, x int32
	var y, f, g, h, i float64
	var j, z, c, A, B, C, k, l, D, E, d, F, G, H, n, o int64
	var I, J int64
	p = m.G0
	b = p - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(q-(b+192)) < 131073 {
		goto d
	}
	Fn8678(m, b+192)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	e = s + l1
	y = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = y
	j = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	z = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = z
	Fn10157(m, b+160, b+96, 134080, 4031088)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	A = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = A
	if 1 < uint64(c+-1) {
		goto g
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+160))
	g = float64(0)
	if base.F64_gt(f, g)|base.F64_lt(f, g) != 1 {
		goto c
	}
e:
	d = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	if 1 < uint64(d+-1) {
		goto h
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+144))
	i = float64(0)
	if base.F64_gt(h, i)|base.F64_lt(h, i) != 1 {
		goto b
	}
f:
	m.G0 = b + 2240
	return
a:
	return
c:
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k
	l = 4691522794670784512
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = l
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	Fn9889(m, b+144, b+64, b+48)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto e
g:
	if c == 0 {
		goto c
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	u = Fn10003(m, b+80)
	a = m.M
	if u != 0 {
		goto e
	}
	goto c
b:
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	o = 4691523069548691456
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = o
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn9889(m, l0, b+16, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto f
h:
	if d == 0 {
		goto b
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	w = Fn10003(m, b+32)
	a = m.M
	if w != 0 {
		goto f
	}
	goto b
	goto b
}
func Fn2681(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, b, u, v, l, d, n, e, w, f, h, x, o, p, q, y int32
	var z, A, B int32
	var c, r, C, D, E, F, G, H, I, J, K, L, N, O, P, g int64
	var i int64
	var s, Q, j, k float64
	t = m.G0
	b = t - 2208
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(u-(b+144)) < 131073 {
		goto b
	}
	Fn8678(m, b+144)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	l = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	n = d + l1
	s = *(*float64)(unsafe.Add(a, uint32(n)+40))
	r = int64(*(*uint8)(unsafe.Add(a, uint32(n)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = s
	if r == 7 {
		goto f
	}
	e = l
g:
	if e == 0 {
		f = l
		goto h
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = w
h:
	if f == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[29])))
	if int32(uint32(h)>>16) != f {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	o = d + x
	p = h & 65535
	q = p << 3
	C = int64(*(*uint8)(unsafe.Add(a, uint32(o+p+q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	Q = *(*float64)(unsafe.Add(a, uint32(o+q+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = Q
d:
	F = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	Fn10157(m, b+112, b+48, 183536, 6139536)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	Fn10157(m, b+96, b+32, 111736, 6139608)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	Fn9900(m, b+2192, b+16, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	if g == 0 {
		goto i
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	if g != 7 {
		k = j
		i = g
		goto e
	}
	if base.I32_trunc_sat_f64_u(j) != 0 {
		k = j
		i = g
		goto e
	}
i:
	k = float64(589576)
	i = 195
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*float64)(unsafe.Add(a, uint32(l0))) = k
	m.G0 = b + 2208
	return
a:
	return
f:
	e = base.I32_trunc_sat_f64_u(s)
	goto g
c:
	D = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	Fn9162(m, b+80, b+64, 97256, 6139464)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn2724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, b, n, o, p, e, q, c, h, r, s, d, t int32
	var u, g, i float64
	var f, j, v, w, x, k, y, z, A, B, C, D, E, F, G, H int64
	var I, J, K, L int64
	l = m.G0
	b = l - 2272
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(n-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
b:
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	e = p + l1
	u = *(*float64)(unsafe.Add(a, uint32(e)+216))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = u
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	j = int64(*(*uint8)(unsafe.Add(a, uint32(e)+224)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	v = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	Fn9870(m, b+160, b+128, b+112, b+96)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	g = *(*float64)(unsafe.Add(a, uint32(e)+40))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = base.I64_extend_i32_u(c)
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = g
	i = *(*float64)(unsafe.Add(a, uint32(b)+160))
	k = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if k != 1 {
		goto d
	}
	d = base.B2i32(c == 1) & base.F64_eq(i, g)
a:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_s(d)
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if t == 0 {
		goto e
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2272
	return
c:
	return
d:
	h = base.I32_wrap_i64(k)
	if h&-129 != 67 {
		goto g
	}
	if c&127 == 67 {
		y = *(*int64)(unsafe.Add(a, uint32(b)+168))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
		z = *(*int64)(unsafe.Add(a, uint32(b)+160))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
		A = *(*int64)(unsafe.Add(a, uint32(b)+2256))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
		B = *(*int64)(unsafe.Add(a, uint32(b)+2264))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
		r = Fn10130(m, b+48, b+32)
		a = m.M
		d = r
		goto a
	}
g:
	if h != c {
		d = 0
		goto a
	}
	if c == 4 {
		C = *(*int64)(unsafe.Add(a, uint32(b)+168))
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
		D = *(*int64)(unsafe.Add(a, uint32(b)+160))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
		E = *(*int64)(unsafe.Add(a, uint32(b)+2256))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
		F = *(*int64)(unsafe.Add(a, uint32(b)+2264))
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
		s = Fn10146(m, b+80, b+64)
		a = m.M
		d = base.B2i32(s == 0)
		goto a
	}
	d = base.B2i32(base.I32_trunc_sat_f64_u(i) == base.I32_trunc_sat_f64_u(g))
	goto a
e:
	K = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
	goto f
}
func Fn2916(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, b, n, o, p, q, r, d, e, s, t, f, g, u, v, w int32
	var c, x, y, h, z, A, B, C, D, i, E, j, F, G, H, I int64
	var J, K, L, k int64
	var N, O, P, Q float64
	l = m.G0
	b = l - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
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
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	x = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	Fn10157(m, b+176, b+112, 137896, 5571384)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if h == 0 {
		goto c
	}
	if h != 7 {
		goto d
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+176))
	if base.I32_trunc_sat_f64_u(N) == 0 {
		goto c
	}
d:
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	f = q
e:
	g = f + l1
	P = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[10])))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = P
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[11]))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	E = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	Fn10157(m, b+128, b+64, 127168, 5571528)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+128))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = Q
	j = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	F = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	H = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	Fn9876(m, b+128, b+48, b+32, b+16, b)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		k = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
		*(*int64)(unsafe.Add(a, uint32(l0))) = k
		m.G0 = b + 2240
		return
	}
a:
	return
f:
	Fn10017(m, 42, 96824)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	r = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = d + l1
	z = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[30]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = z
	O = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[31])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = O
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s == r {
		goto f
	}
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	Fn9166(m, b+144, b+96, 137896, b+80, 5571456, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = d
	goto e
}
func Fn3029(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, b, r, s, g, c, d, t, e, f, u, h, i, j, v, w int32
	var x, y, z int32
	var A, B float64
	var C, D, E, F, k, l, n, o, G, H, I, J, K, L, N, O int64
	var P, Q, p int64
	q = m.G0
	b = q - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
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
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	A = *(*float64)(unsafe.Add(a, uint32(l3)))
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if C == 7 {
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
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[32])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + u
	i = f & 65535
	j = i << 3
	D = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	B = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = B
g:
	k = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = l
	n = 4683231240046772224
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = n
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	Fn9870(m, b+128, b+80, b+64, b+48)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	Fn10157(m, b+144, b+32, 132312, 3816960)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	Fn3028(m, b+128, b+16, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if z == 0 {
		goto h
	}
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
i:
	m.G0 = b + 2208
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(A)
	goto e
c:
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	Fn9162(m, b+128, b+96, 444072, 3816672)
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
func Fn3030(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, b, r, s, g, c, d, t, e, f, u, h, i, j, v, w int32
	var x, y, z int32
	var A, B float64
	var C, D, E, F, k, l, n, o, G, H, I, J, K, L, N, O int64
	var P, Q, p int64
	q = m.G0
	b = q - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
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
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	A = *(*float64)(unsafe.Add(a, uint32(l3)))
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if C == 7 {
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
	D = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	B = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = B
g:
	k = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = l
	n = 4683233988825841664
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = n
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	Fn9870(m, b+128, b+80, b+64, b+48)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	Fn10157(m, b+144, b+32, 132312, 3818184)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	Fn3028(m, b+128, b+16, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if z == 0 {
		goto h
	}
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
i:
	m.G0 = b + 2208
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(A)
	goto e
c:
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	Fn9162(m, b+128, b+96, 444072, 3818112)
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
func Fn3031(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, b, r, s, g, c, d, t, e, f, u, h, i, j, v, w int32
	var x, y, z int32
	var A, B float64
	var C, D, E, F, k, l, n, o, G, H, I, J, K, L, N, O int64
	var P, Q, p int64
	q = m.G0
	b = q - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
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
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	A = *(*float64)(unsafe.Add(a, uint32(l3)))
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if C == 7 {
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
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[34])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + u
	i = f & 65535
	j = i << 3
	D = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	B = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = B
g:
	k = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = l
	n = 4663002425118949376
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = n
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	Fn9870(m, b+128, b+80, b+64, b+48)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	Fn10157(m, b+144, b+32, 141216, 3826248)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	Fn3028(m, b+128, b+16, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if z == 0 {
		goto h
	}
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
i:
	m.G0 = b + 2208
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(A)
	goto e
c:
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	Fn9162(m, b+128, b+96, 444072, 3826176)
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
func Fn3032(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, b, r, s, g, c, d, t, e, f, u, h, i, j, v, w int32
	var x, y, z int32
	var A, B float64
	var C, D, E, F, k, l, n, o, G, H, I, J, K, L, N, O int64
	var P, Q, p int64
	q = m.G0
	b = q - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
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
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	A = *(*float64)(unsafe.Add(a, uint32(l3)))
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if C == 7 {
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
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[35])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + u
	i = f & 65535
	j = i << 3
	D = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	B = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = B
g:
	k = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = l
	n = 4683240585895608320
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = n
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	Fn9870(m, b+128, b+80, b+64, b+48)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	Fn10157(m, b+144, b+32, 141216, 3828264)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	Fn3028(m, b+128, b+16, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if z == 0 {
		goto h
	}
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
i:
	m.G0 = b + 2208
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(A)
	goto e
c:
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	Fn9162(m, b+128, b+96, 444072, 3828192)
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
func Fn3067(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, b, u, v, w, x, g, c, d, y, e, f, z, h, i, j int32
	var A, B int32
	var k, l, C, D, n, E, F, G, H, I, J, o, p, K, L, q int64
	var r, s, N, O float64
	t = m.G0
	b = t - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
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
	k = 4624070917402656768
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = k
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	Fn9906(m, b+128, b+80, b+64)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if 1 < uint64(n+-1) {
		goto g
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+128))
	s = float64(0)
	if base.F64_gt(r, s)|base.F64_lt(r, s) == 1 {
		goto c
	}
d:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
h:
	m.G0 = b + 2208
	return
a:
	return
c:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	N = *(*float64)(unsafe.Add(a, uint32(l1)))
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if G == 7 {
		goto i
	}
	d = g
j:
	if d == 0 {
		e = g
		goto k
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = y
k:
	if e == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[36])))
	if int32(uint32(f)>>16) != e {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + z
	i = f & 65535
	j = i << 3
	H = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = H
	O = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = O
f:
	o = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	Fn9881(m, l0, b+16, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto h
g:
	if n == 0 {
		goto d
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	x = Fn10003(m, b+48)
	a = m.M
	if x == 0 {
		goto d
	}
	goto c
i:
	d = base.I32_trunc_sat_f64_u(N)
	goto j
e:
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	Fn9162(m, b+96, b+32, 305744, 3527520)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn3151(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, k, l, n, o, p, d, q, r, s, t int32
	var u, v, w, x, y, z, e, A, B, C, D, c, E, F, G, H int64
	var I, J, K, L, N, O int64
	var f, g, P, Q float64
	_, _ = o, r
	h = m.G0
	b = h - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(i-(b+272)) < 131073 {
		goto d
	}
	Fn8678(m, b+272)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
d:
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = v
	Fn10157(m, b+256, b+144, 101728, 4605504)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = z
	Fn9881(m, l0, b+128, b+112)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 1 < uint64(e+-1) {
		goto e
	}
	f = *(*float64)(unsafe.Add(a, uint32(l0)))
	g = float64(0)
	if base.F64_gt(f, g)|base.F64_lt(f, g) == 1 {
		goto b
	}
c:
	m.G0 = b + 2320
	return
a:
	return
b:
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	d = p + l1
	C = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = C
	P = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = P
	D = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = D
	Q = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = Q
	q = *(*int32)(unsafe.Add(a, _consts[14]))
	r = Fn10113(m, q+7504, l1)
	a = m.M
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	Fn3150(m, b+192, b+80, s, b+64, b+48, b+32, b+16, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	goto c
e:
	if e == 0 {
		goto c
	}
	A = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	n = Fn10003(m, b+96)
	a = m.M
	if n == 0 {
		goto c
	}
	goto b
	goto b
}
func Fn3153(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, k, l, n, o, p, d, q, r, s, t int32
	var u, v, w, x, y, z, e, A, B, C, D, c, E, F, G, H int64
	var I, J, K, L, N, O int64
	var f, g, P, Q float64
	_, _ = o, r
	h = m.G0
	b = h - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(i-(b+272)) < 131073 {
		goto d
	}
	Fn8678(m, b+272)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
d:
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = v
	Fn10157(m, b+256, b+144, 101728, 4606944)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = z
	Fn9881(m, l0, b+128, b+112)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 1 < uint64(e+-1) {
		goto e
	}
	f = *(*float64)(unsafe.Add(a, uint32(l0)))
	g = float64(0)
	if base.F64_gt(f, g)|base.F64_lt(f, g) == 1 {
		goto b
	}
c:
	m.G0 = b + 2320
	return
a:
	return
b:
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	d = p + l1
	C = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = C
	P = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = P
	D = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = D
	Q = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = Q
	q = *(*int32)(unsafe.Add(a, _consts[14]))
	r = Fn10113(m, q+7504, l1)
	a = m.M
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	Fn3150(m, b+192, b+80, s, b+64, b+48, b+32, b+16, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	goto c
e:
	if e == 0 {
		goto c
	}
	A = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	n = Fn10003(m, b+96)
	a = m.M
	if n == 0 {
		goto c
	}
	goto b
	goto b
}
func Fn3572(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var l, a, n, o, d, c, p, e, q, r, s, t int32
	var u, v, w, x, y float64
	var z, f, A, B, C, g, h, D, E, F, G, i, j, k, H, I int64
	var J, K, L, N, O int64
	l = m.G0
	a = l - 2352
	m.G0 = a
	if 33030144 <= uint32(a+304) {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(n-(a+304)) < 131073 {
		goto b
	}
	Fn8678(m, a+304)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	c = d + l1
	p = *(*int32)(unsafe.Add(b, uint32(c)))
	e = d + p
	u = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+272)) = u
	z = int64(*(*uint8)(unsafe.Add(b, uint32(c)+64)))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = z
	v = *(*float64)(unsafe.Add(b, uint32(c)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+288)) = v
	f = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = f
	A = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = A
	Fn10157(m, a+256, a+144, 376, 3224688)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = C
	Fn8763(m, a+176, a+128)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = g
	h = 4688572804973461504
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = g
	D = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = G
	Fn9218(m, a+240, a+112, a+96, a+80)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	w = *(*float64)(unsafe.Add(b, uint32(c)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+224)) = w
	i = int64(*(*uint8)(unsafe.Add(b, uint32(c)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = i
	x = *(*float64)(unsafe.Add(b, uint32(c)+40))
	j = int64(*(*uint8)(unsafe.Add(b, uint32(c)+48)))
	y = *(*float64)(unsafe.Add(b, uint32(c)+8))
	k = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	H = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = k
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = j
	*(*float64)(unsafe.Add(b, uint32(a)+192)) = x
	L = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = j
	O = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a))) = O
	Fn9933(m, l0, a+64, a+48, a+32, a+16, a)
	b = m.M
	t = m.ExcPending
	if t == 0 {
		m.G0 = a + 2352
		return
	}
a:
	return
}
func Fn3592(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var k, b, l, n, o, f, c, p, q, r int32
	var d, s, g, h, t, u, v, w, i, x, y, j, z, A, B, C int64
	var e, D, E, F, G, H, I int64
	var J, K float64
	k = m.G0
	b = k - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(l-(b+240)) < 131073 {
		goto c
	}
	Fn8678(m, b+240)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	f = o + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(f)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = s
	J = *(*float64)(unsafe.Add(a, uint32(f)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = J
	c = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if c == 5 {
		goto d
	}
	if c < 6 {
		goto b
	}
	K = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(c == 7)&base.B2i32(base.I32_trunc_sat_f64_u(K) == 0) != 0 {
		goto b
	}
	if c|128 == 195 {
		goto b
	}
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	h = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h
	t = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	Fn9293(m, b+192, b+128, b+112)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
e:
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	x = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = y
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	Fn9233(m, b+208, b+96, b+80)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
f:
	B = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	F = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		m.G0 = b + 2288
		return
	}
a:
	return
d:
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = A
	goto f
b:
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = w
	goto e
}
func Fn3602(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, b, n, o, p, q, r, d, e, s, t, f, g, u, v, w int32
	var c, x, y, h, z, A, B, C, D, i, E, j, F, G, H, I int64
	var J, K, L, k int64
	var N, O, P, Q float64
	l = m.G0
	b = l - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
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
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	x = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	Fn10157(m, b+176, b+112, 137896, 5571600)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if h == 0 {
		goto c
	}
	if h != 7 {
		goto d
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+176))
	if base.I32_trunc_sat_f64_u(N) == 0 {
		goto c
	}
d:
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	f = q
e:
	g = f + l1
	P = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[10])))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = P
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[11]))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	E = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	Fn10157(m, b+128, b+64, 127168, 5571744)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+128))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = Q
	j = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	F = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	H = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	Fn9876(m, b+128, b+48, b+32, b+16, b)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		k = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
		*(*int64)(unsafe.Add(a, uint32(l0))) = k
		m.G0 = b + 2240
		return
	}
a:
	return
f:
	Fn10017(m, 42, 96824)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	r = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = d + l1
	z = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[37]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = z
	O = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[38])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = O
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s == r {
		goto f
	}
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	Fn9166(m, b+144, b+96, 137896, b+80, 5571672, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = d
	goto e
}
func Fn3643(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, b, n, o, p, e, q, c, h, r, s, d, t int32
	var u, g, i float64
	var f, j, v, w, x, k, y, z, A, B, C, D, E, F, G, H int64
	var I, J, K, L int64
	l = m.G0
	b = l - 2272
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(n-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
b:
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	e = p + l1
	u = *(*float64)(unsafe.Add(a, uint32(e)+216))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = u
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	j = int64(*(*uint8)(unsafe.Add(a, uint32(e)+224)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	v = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	Fn9870(m, b+160, b+128, b+112, b+96)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	g = *(*float64)(unsafe.Add(a, uint32(e)+104))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(e)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = base.I64_extend_i32_u(c)
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = g
	i = *(*float64)(unsafe.Add(a, uint32(b)+160))
	k = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if k != 1 {
		goto d
	}
	d = base.B2i32(c == 1) & base.F64_eq(i, g)
a:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_s(d)
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if t == 0 {
		goto e
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2272
	return
c:
	return
d:
	h = base.I32_wrap_i64(k)
	if h&-129 != 67 {
		goto g
	}
	if c&127 == 67 {
		y = *(*int64)(unsafe.Add(a, uint32(b)+168))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
		z = *(*int64)(unsafe.Add(a, uint32(b)+160))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
		A = *(*int64)(unsafe.Add(a, uint32(b)+2256))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
		B = *(*int64)(unsafe.Add(a, uint32(b)+2264))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
		r = Fn10130(m, b+48, b+32)
		a = m.M
		d = r
		goto a
	}
g:
	if h != c {
		d = 0
		goto a
	}
	if c == 4 {
		C = *(*int64)(unsafe.Add(a, uint32(b)+168))
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
		D = *(*int64)(unsafe.Add(a, uint32(b)+160))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
		E = *(*int64)(unsafe.Add(a, uint32(b)+2256))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
		F = *(*int64)(unsafe.Add(a, uint32(b)+2264))
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
		s = Fn10146(m, b+80, b+64)
		a = m.M
		d = base.B2i32(s == 0)
		goto a
	}
	d = base.B2i32(base.I32_trunc_sat_f64_u(i) == base.I32_trunc_sat_f64_u(g))
	goto a
e:
	K = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
	goto f
}
func Fn3650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, b, n, o, p, q, r, d, e, s, t, f, g, u, v, w int32
	var c, x, y, h, z, A, B, C, D, i, E, j, F, G, H, I int64
	var J, K, L, k int64
	var N, O, P, Q float64
	l = m.G0
	b = l - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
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
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	x = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	Fn10157(m, b+176, b+112, 137896, 5572680)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if h == 0 {
		goto c
	}
	if h != 7 {
		goto d
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+176))
	if base.I32_trunc_sat_f64_u(N) == 0 {
		goto c
	}
d:
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	f = q
e:
	g = f + l1
	P = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[10])))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = P
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[11]))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	E = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	Fn10157(m, b+128, b+64, 127168, 5572824)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+128))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = Q
	j = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	F = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	H = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	Fn9876(m, b+128, b+48, b+32, b+16, b)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		k = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
		*(*int64)(unsafe.Add(a, uint32(l0))) = k
		m.G0 = b + 2240
		return
	}
a:
	return
f:
	Fn10017(m, 42, 96824)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	r = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = d + l1
	z = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[39]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = z
	O = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[40])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = O
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s == r {
		goto f
	}
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	Fn9166(m, b+144, b+96, 137896, b+80, 5572752, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = d
	goto e
}
func Fn3917(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var n, a, o, p, d, c, q, e, r, s, t, u int32
	var v, w, x, y float64
	var z, f, A, B, C, g, h, D, E, F, G, i, j, k, l, H int64
	var I, J, K, L, N int64
	n = m.G0
	a = n - 2352
	m.G0 = a
	if 33030144 <= uint32(a+304) {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(o-(a+304)) < 131073 {
		goto b
	}
	Fn8678(m, a+304)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	c = d + l1
	q = *(*int32)(unsafe.Add(b, uint32(c)))
	e = d + q
	v = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+272)) = v
	z = int64(*(*uint8)(unsafe.Add(b, uint32(c)+48)))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = z
	w = *(*float64)(unsafe.Add(b, uint32(c)+40))
	*(*float64)(unsafe.Add(b, uint32(a)+288)) = w
	f = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = f
	A = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = A
	Fn10157(m, a+256, a+144, 376, 3181344)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = C
	Fn8763(m, a+192, a+128)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = g
	h = 4687655399959035904
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = g
	D = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = G
	Fn9218(m, a+240, a+112, a+96, a+80)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	x = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+224)) = x
	i = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = i
	j = 2
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = j
	k = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = k
	y = *(*float64)(unsafe.Add(b, uint32(c)+24))
	l = int64(*(*uint8)(unsafe.Add(b, uint32(c)+32)))
	H = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = l
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = y
	L = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = l
	N = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a))) = N
	Fn9933(m, l0, a+64, a+48, a+32, a+16, a)
	b = m.M
	u = m.ExcPending
	if u == 0 {
		m.G0 = a + 2352
		return
	}
a:
	return
}
func Fn3928(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, b, z, A, j, d, e, B, f, g, C, k, l, n, D, E int32
	var F, o, p, q int32
	var G, H, I, c, r, h, s, t, u, v float64
	var J, K, L, N, i, O, w, x, P, Q, R, S int64
	y = m.G0
	b = y - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(z-(b+112)) < 131073 {
		goto b
	}
	Fn8678(m, b+112)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	j = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	G = *(*float64)(unsafe.Add(a, uint32(l1)))
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if J == 7 {
		goto d
	}
	e = j
e:
	if e == 0 {
		f = j
		goto f
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = B
f:
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[41])))
	if int32(uint32(g)>>16) != f {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	k = d + C
	l = g & 65535
	n = l << 3
	K = int64(*(*uint8)(unsafe.Add(a, uint32(k+l+n&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
	H = *(*float64)(unsafe.Add(a, uint32(k+n+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = H
g:
	i = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	O = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = O
	if base.I32_wrap_i64(i) != 4 {
		goto h
	}
	w = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	P = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn9070(m, b+80, 6, b+16, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+80))
	t = I
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	u = float64(0)
	if base.F64_gt(t, u) != 0 {
		goto j
	}
	v = u
k:
	*(*float64)(unsafe.Add(a, uint32(l0))) = v
	m.G0 = b + 2160
	return
a:
	return
d:
	e = base.I32_trunc_sat_f64_u(G)
	goto e
c:
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	Fn9162(m, b+80, b+48, 454912, 4169472)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto g
h:
	if i == 1 {
		o = b + 96
		goto l
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	Fn9067(m, b+80, b+32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = b + 80
l:
	c = *(*float64)(unsafe.Add(a, uint32(o)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto m
	}
	q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
n:
	t = base.F64_convert_i32_u(q & 4)
	goto i
m:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		p = 0
		goto o
	}
	r = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), r)), c)
	if base.F64_lt(h, float64(0)) != 0 {
		goto p
	}
	s = h
q:
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
o:
	q = p
	goto n
p:
	s = base.F64_add(h, r)
	goto q
j:
	v = float64(1)
	goto k
}
func Fn3978(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, b, z, A, j, d, e, B, f, g, C, k, l, n, D, E int32
	var F, o, p, q int32
	var G, H, I, c, r, h, s, t, u, v float64
	var J, K, L, N, i, O, w, x, P, Q, R, S int64
	y = m.G0
	b = y - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(z-(b+112)) < 131073 {
		goto b
	}
	Fn8678(m, b+112)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	j = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	G = *(*float64)(unsafe.Add(a, uint32(l1)))
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if J == 7 {
		goto d
	}
	e = j
e:
	if e == 0 {
		f = j
		goto f
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = B
f:
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[42])))
	if int32(uint32(g)>>16) != f {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	k = d + C
	l = g & 65535
	n = l << 3
	K = int64(*(*uint8)(unsafe.Add(a, uint32(k+l+n&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
	H = *(*float64)(unsafe.Add(a, uint32(k+n+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = H
g:
	i = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	O = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = O
	if base.I32_wrap_i64(i) != 4 {
		goto h
	}
	w = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	P = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn9070(m, b+80, 6, b+16, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+80))
	t = I
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	u = float64(0)
	if base.F64_gt(t, u) != 0 {
		goto j
	}
	v = u
k:
	*(*float64)(unsafe.Add(a, uint32(l0))) = v
	m.G0 = b + 2160
	return
a:
	return
d:
	e = base.I32_trunc_sat_f64_u(G)
	goto e
c:
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	Fn9162(m, b+80, b+48, 454912, 4169256)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto g
h:
	if i == 1 {
		o = b + 96
		goto l
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	Fn9067(m, b+80, b+32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = b + 80
l:
	c = *(*float64)(unsafe.Add(a, uint32(o)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto m
	}
	q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
n:
	t = base.F64_convert_i32_u(q & 2)
	goto i
m:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		p = 0
		goto o
	}
	r = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), r)), c)
	if base.F64_lt(h, float64(0)) != 0 {
		goto p
	}
	s = h
q:
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
o:
	q = p
	goto n
p:
	s = base.F64_add(h, r)
	goto q
j:
	v = float64(1)
	goto k
}
func Fn4049(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, s, t, u, v, w, x, y, z, i, e, f, j, d int32
	var A, k, B, C, c int32
	var l, D, E, F, G, g, H, I, n, J, K, L, N, O int64
	var P, o, h, p, Q, R float64
	q = m.G0
	b = q - 2192
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(r-(b+128)) < 131073 {
		goto c
	}
	Fn8678(m, b+128)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
c:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	Fn10157(m, b+112, b+64, 710344, 5622000)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if u != 72 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	P = *(*float64)(unsafe.Add(a, uint32(b)+112))
	w = *(*int32)(unsafe.Add(a, uint32(v+base.I32_trunc_sat_f64_u(P))))
	h = base.F64_convert_i32_u(w)
f:
	p = float64(0)
	if base.F64_gt(h, p)|base.F64_lt(h, p) == 1 {
		goto d
	}
	c = l1
a:
	N = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	m.G0 = b + 2192
	return
b:
	return
d:
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if z != 0 {
		c = l1
		goto a
	}
	Q = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(Q) != 0 {
		c = l1
		goto a
	}
	i = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = 2
	j = Fn10106(m, i, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+j))) = i
	Fn9120(m, b+96, f)
	a = m.M
	R = *(*float64)(unsafe.Add(a, uint32(b)+96))
	d = e + base.I32_trunc_sat_f64_u(R)
	A = 72
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(A)
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = base.F64_convert_i32_u(j)
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(f)
	k = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[43])))
	if k != 0 {
		goto g
	}
	B = Fn10115(m, 757448)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(B)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	J = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	Fn9394(m, b+2176, b+16, 2503320, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	c = b + 96
	goto a
h:
	if g == 0 {
		c = l1
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	y = Fn10003(m, b+32)
	a = m.M
	if y == 0 {
		c = l1
		goto a
	}
	goto d
e:
	F = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	Fn9872(m, b+2176, b+48)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	g = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = o
	if 1 < uint64(g+-1) {
		goto h
	}
	h = o
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(k)
	c = b + 96
	goto a
}
func Fn4082(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, n, o, p, c, q, r, d, s, t, u int32
	var e, v, f, w, g, h, i, x, y, z, A, B, j, C, D, E int64
	var F, G, H, k int64
	var I, J, K, L, N float64
	l = m.G0
	b = l - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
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
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	c = p + l1
	I = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = I
	v = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	J = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = J
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	w = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	Fn9067(m, b+176, b+96)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+176))
	g = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if base.I32_wrap_i64(g) != 4 {
		goto e
	}
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	i = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	Fn9085(m, b+144, b+80)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+152))
	d = base.B2i32(x == 1)
f:
	if g != 1 {
		goto c
	}
	if d == 0 {
		goto c
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+144))
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(s)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = base.F64_add(K, L)
d:
	C = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	G = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	Fn9873(m, b+112, b+32, b+16, b)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		k = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
		*(*int64)(unsafe.Add(a, uint32(l0))) = k
		m.G0 = b + 2256
		return
	}
a:
	return
e:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 4607182418800017408
	d = 1
	goto f
c:
	y = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	Fn9558(m, b+112, b+64, b+48)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+112))
	j = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = N
	if uint32(base.I32_wrap_i64(j)) < 3 {
		goto d
	}
	Fn10056(m, l1)
	a = m.M
	goto d
}
func Fn4096(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, b, n, o, p, e, q, c, h, r, s, d, t int32
	var u, g, i float64
	var f, j, v, w, x, k, y, z, A, B, C, D, E, F, G, H int64
	var I, J, K, L int64
	l = m.G0
	b = l - 2272
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(n-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
b:
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	e = p + l1
	u = *(*float64)(unsafe.Add(a, uint32(e)+216))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = u
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	j = int64(*(*uint8)(unsafe.Add(a, uint32(e)+224)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	v = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	Fn9870(m, b+160, b+128, b+112, b+96)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	g = *(*float64)(unsafe.Add(a, uint32(e)+56))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(e)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = base.I64_extend_i32_u(c)
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = g
	i = *(*float64)(unsafe.Add(a, uint32(b)+160))
	k = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if k != 1 {
		goto d
	}
	d = base.B2i32(c == 1) & base.F64_eq(i, g)
a:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_s(d)
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if t == 0 {
		goto e
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2272
	return
c:
	return
d:
	h = base.I32_wrap_i64(k)
	if h&-129 != 67 {
		goto g
	}
	if c&127 == 67 {
		y = *(*int64)(unsafe.Add(a, uint32(b)+168))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
		z = *(*int64)(unsafe.Add(a, uint32(b)+160))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
		A = *(*int64)(unsafe.Add(a, uint32(b)+2256))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
		B = *(*int64)(unsafe.Add(a, uint32(b)+2264))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
		r = Fn10130(m, b+48, b+32)
		a = m.M
		d = r
		goto a
	}
g:
	if h != c {
		d = 0
		goto a
	}
	if c == 4 {
		C = *(*int64)(unsafe.Add(a, uint32(b)+168))
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
		D = *(*int64)(unsafe.Add(a, uint32(b)+160))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
		E = *(*int64)(unsafe.Add(a, uint32(b)+2256))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
		F = *(*int64)(unsafe.Add(a, uint32(b)+2264))
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
		s = Fn10146(m, b+80, b+64)
		a = m.M
		d = base.B2i32(s == 0)
		goto a
	}
	d = base.B2i32(base.I32_trunc_sat_f64_u(i) == base.I32_trunc_sat_f64_u(g))
	goto a
e:
	K = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
	goto f
}
func Fn4225(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, b, r, s, g, c, d, t, e, f, u, h, i, j, v, w int32
	var x, y, z int32
	var A, B, C, D, E, F, k, l, n, o, G, H, I, J, K, L int64
	var N, O, P, Q, p int64
	var R, S float64
	q = m.G0
	b = q - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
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
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = B
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	R = *(*float64)(unsafe.Add(a, uint32(l1)))
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if C == 7 {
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
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[44])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + u
	i = f & 65535
	j = i << 3
	D = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = D
	S = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = S
g:
	k = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	n = 2
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	Fn9933(m, b+144, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if x != 0 {
		goto h
	}
	Fn10017(m, 42, 96824)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(R)
	goto e
c:
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = F
	Fn9162(m, b+144, b+112, 269408, 3353280)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto g
h:
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Q
	Fn9166(m, b+176, b+16, 135176, b, 3353352, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	m.G0 = b + 2240
	return
}
func Fn4480(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, b, n, o, p, e, q, c, h, r, s, d, t int32
	var u, g, i float64
	var f, j, v, w, x, k, y, z, A, B, C, D, E, F, G, H int64
	var I, J, K, L int64
	l = m.G0
	b = l - 2272
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(n-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
b:
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	e = p + l1
	u = *(*float64)(unsafe.Add(a, uint32(e)+216))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = u
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	j = int64(*(*uint8)(unsafe.Add(a, uint32(e)+224)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	v = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	Fn9870(m, b+160, b+128, b+112, b+96)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	g = *(*float64)(unsafe.Add(a, uint32(e)+120))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(e)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = base.I64_extend_i32_u(c)
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = g
	i = *(*float64)(unsafe.Add(a, uint32(b)+160))
	k = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if k != 1 {
		goto d
	}
	d = base.B2i32(c == 1) & base.F64_eq(i, g)
a:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_s(d)
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if t == 0 {
		goto e
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2272
	return
c:
	return
d:
	h = base.I32_wrap_i64(k)
	if h&-129 != 67 {
		goto g
	}
	if c&127 == 67 {
		y = *(*int64)(unsafe.Add(a, uint32(b)+168))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
		z = *(*int64)(unsafe.Add(a, uint32(b)+160))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
		A = *(*int64)(unsafe.Add(a, uint32(b)+2256))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
		B = *(*int64)(unsafe.Add(a, uint32(b)+2264))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
		r = Fn10130(m, b+48, b+32)
		a = m.M
		d = r
		goto a
	}
g:
	if h != c {
		d = 0
		goto a
	}
	if c == 4 {
		C = *(*int64)(unsafe.Add(a, uint32(b)+168))
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
		D = *(*int64)(unsafe.Add(a, uint32(b)+160))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
		E = *(*int64)(unsafe.Add(a, uint32(b)+2256))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
		F = *(*int64)(unsafe.Add(a, uint32(b)+2264))
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
		s = Fn10146(m, b+80, b+64)
		a = m.M
		d = base.B2i32(s == 0)
		goto a
	}
	d = base.B2i32(base.I32_trunc_sat_f64_u(i) == base.I32_trunc_sat_f64_u(g))
	goto a
e:
	K = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
	goto f
}
func Fn4556(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var o, b, p, q, e, f, r, g, s, h, i, t, u, v int32
	var j, d, w, x, k, y, z, A, c, l, B, C, D, E, F, G int64
	var H, I, J int64
	var K, L, n float64
	o = m.G0
	b = o - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(p-(b+288)) < 131073 {
		goto b
	}
	Fn8678(m, b+288)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = e + l1
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	g = e + r
	j = int64(*(*uint8)(unsafe.Add(a, uint32(g)+64)))
	K = *(*float64)(unsafe.Add(a, uint32(g)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = K
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	w = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = w
	Fn9881(m, b+272, b+144, b+128)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	x = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = x
	L = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = L
	h = 0
	i = Fn10106(m, h, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+i))) = h
	n = base.F64_convert_i32_u(i)
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = n
	k = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	y = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	Fn9212(m, b+208, b+112, b+96)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = n
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	l = 72
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	B = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	Fn9894(m, b+256, b+80, b+64, b+48, b+32)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto c
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2336
	return
a:
	return
c:
	I = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	goto d
}
func Fn4610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, b, n, o, p, e, q, c, h, r, s, d, t int32
	var u, g, i float64
	var f, j, v, w, x, k, y, z, A, B, C, D, E, F, G, H int64
	var I, J, K, L int64
	l = m.G0
	b = l - 2272
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(n-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
b:
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	e = p + l1
	u = *(*float64)(unsafe.Add(a, uint32(e)+216))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = u
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	j = int64(*(*uint8)(unsafe.Add(a, uint32(e)+224)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	v = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	Fn9870(m, b+160, b+128, b+112, b+96)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	g = *(*float64)(unsafe.Add(a, uint32(e)+152))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(e)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = base.I64_extend_i32_u(c)
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = g
	i = *(*float64)(unsafe.Add(a, uint32(b)+160))
	k = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if k != 1 {
		goto d
	}
	d = base.B2i32(c == 1) & base.F64_eq(i, g)
a:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_s(d)
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if t == 0 {
		goto e
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2272
	return
c:
	return
d:
	h = base.I32_wrap_i64(k)
	if h&-129 != 67 {
		goto g
	}
	if c&127 == 67 {
		y = *(*int64)(unsafe.Add(a, uint32(b)+168))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
		z = *(*int64)(unsafe.Add(a, uint32(b)+160))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
		A = *(*int64)(unsafe.Add(a, uint32(b)+2256))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
		B = *(*int64)(unsafe.Add(a, uint32(b)+2264))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
		r = Fn10130(m, b+48, b+32)
		a = m.M
		d = r
		goto a
	}
g:
	if h != c {
		d = 0
		goto a
	}
	if c == 4 {
		C = *(*int64)(unsafe.Add(a, uint32(b)+168))
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
		D = *(*int64)(unsafe.Add(a, uint32(b)+160))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
		E = *(*int64)(unsafe.Add(a, uint32(b)+2256))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
		F = *(*int64)(unsafe.Add(a, uint32(b)+2264))
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
		s = Fn10146(m, b+80, b+64)
		a = m.M
		d = base.B2i32(s == 0)
		goto a
	}
	d = base.B2i32(base.I32_trunc_sat_f64_u(i) == base.I32_trunc_sat_f64_u(g))
	goto a
e:
	K = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
	goto f
}
func Fn4720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, b, n, o, f, g, d, h, p, q, r, s int32
	var t, u, i, v, w, x, c, j, y, z, A, e, B, C, D, E int64
	var F, G, H, I, J, K int64
	var L, N, k float64
	l = m.G0
	b = l - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(n-(b+320)) < 131073 {
		goto b
	}
	Fn8678(m, b+320)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	f = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	d = g + l1
	t = int64(*(*uint8)(unsafe.Add(a, uint32(d)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = t
	L = *(*float64)(unsafe.Add(a, uint32(d)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = L
	u = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = u
	N = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = N
	h = Fn10106(m, f, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+h))) = f
	k = base.F64_convert_i32_u(h)
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = k
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	v = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = x
	Fn9212(m, b+272, b+160, b+144)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = k
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	j = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	y = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	Fn9894(m, b+272, b+128, b+112, b+96, b+80)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	B = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	Fn9870(m, b+256, b+64, b+48, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if s == 0 {
		goto c
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2368
	return
a:
	return
c:
	J = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	goto d
}
func Fn4765(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, b, n, o, f, g, d, h, p, q, r, s int32
	var t, u, i, v, w, x, c, j, y, z, A, e, B, C, D, E int64
	var F, G, H, I, J, K int64
	var L, N, k float64
	l = m.G0
	b = l - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(n-(b+320)) < 131073 {
		goto b
	}
	Fn8678(m, b+320)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	f = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	d = g + l1
	t = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = t
	L = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = L
	u = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = u
	N = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = N
	h = Fn10106(m, f, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+h))) = f
	k = base.F64_convert_i32_u(h)
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = k
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	v = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = x
	Fn9212(m, b+272, b+160, b+144)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = k
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	j = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	y = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	Fn9894(m, b+272, b+128, b+112, b+96, b+80)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	B = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	Fn9870(m, b+256, b+64, b+48, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if s == 0 {
		goto c
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2368
	return
a:
	return
c:
	J = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	goto d
}
func Fn4957(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, b, l, n, d, e, o, p, g, q, h, f, r, s int32
	var i, j, t, u, v, w, x, y, z, A, B, c, C, D, E, F int64
	var G, H, I, J, K, L, N int64
	var O, P, Q float64
	k = m.G0
	b = k - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(l-(b+256)) < 131073 {
		goto b
	}
	Fn8678(m, b+256)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = d + l1
	O = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = O
	j = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j
	t = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	Fn10157(m, b+224, b+144, 721656, 5838504)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	g = d + p
	u = int64(*(*uint8)(unsafe.Add(a, uint32(g)+4080)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = u
	P = *(*float64)(unsafe.Add(a, uint32(g)+4072))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = P
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	Fn8719(m, b+192, b+128)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+192))
	if base.F64_eq(Q, float64(0)) != 0 {
		goto c
	}
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = y
d:
	B = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	C = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	D = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	Fn9876(m, b+176, b+96, b+80, b+64, b+48)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		m.G0 = b + 2304
		return
	}
a:
	return
c:
	h = 0
	f = Fn10106(m, h, 2)
	a = m.M
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	Fn10109(m, f, h, b+112)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+f))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(f)
	goto d
}
func Fn5006(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, b, v, w, j, c, d, x, e, h, y, k, l, n, z, A int32
	var o, f, B, g, i, C, p, q, r, D, E, F int32
	var G, H, I float64
	var J, K, L, N, s, t, O, P, Q, R, S int64
	u = m.G0
	b = u - 2144
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(v-(b+64)) < 131073 {
		goto b
	}
	Fn8678(m, b+64)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	G = *(*float64)(unsafe.Add(a, uint32(l1)))
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if J == 7 {
		goto f
	}
	d = j
g:
	if d == 0 {
		e = j
		goto h
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = x
h:
	if e == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[45])))
	if int32(uint32(h)>>16) != e {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	k = c + y
	l = h & 65535
	n = l << 3
	K = int64(*(*uint8)(unsafe.Add(a, uint32(k+l+n&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = K
	H = *(*float64)(unsafe.Add(a, uint32(k+n+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = H
i:
	s = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if A == 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = 0
	o = 0
	I = *(*float64)(unsafe.Add(a, uint32(l1)))
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if O == 7 {
		goto k
	}
	f = o
l:
	if f == 0 {
		g = o
		goto m
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = B
m:
	if g == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[46])))
	if int32(uint32(i)>>16) != g {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	p = c + C
	q = i & 65535
	r = q << 3
	*(*int64)(unsafe.Add(a, uint32(p+r+i&65528)+8)) = 0
	D = 2
	*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))) = uint8(D)
e:
	m.G0 = b + 2144
	return
a:
	return
f:
	d = base.I32_trunc_sat_f64_u(G)
	goto g
c:
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	Fn9162(m, b+2128, b+32, 895448, 6121320)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto i
j:
	Fn10017(m, 42, 96824)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	f = base.I32_trunc_sat_f64_u(I)
	goto l
d:
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = S
	Fn9166(m, b+2128, b+16, 895448, b, 6121392, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn5038(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, b, s, t, f, c, g, u, d, v, i, w, x, y int32
	var j, z, A, B, C, D, k, E, F, G, l, e, n, H, o int64
	var h, p, q, I, J float64
	r = m.G0
	b = r - 2208
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+144)) < 131073 {
		goto c
	}
	Fn8678(m, b+144)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	c = f + l1
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	h = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = base.I64_extend_i32_u(g) & 255
	if 1 < uint32((g+-1)&255) {
		goto e
	}
	p = float64(0)
	if base.F64_gt(h, p)|base.F64_lt(h, p) != 1 {
		goto b
	}
d:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = b + 2208
	return
a:
	return
b:
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = C
	Fn9120(m, b+128, 2)
	a = m.M
	q = *(*float64)(unsafe.Add(a, uint32(b)+128))
	d = f + base.I32_trunc_sat_f64_u(q)
	D = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(D)
	I = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = I
	v = 1
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(v)
	i = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[47])))
	if i != 0 {
		goto f
	}
	w = Fn10115(m, 483456)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(w)
	k = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	E = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	Fn9394(m, b+96, b+48, 2294880, b+32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
g:
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = q
	l = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(l)
	if uint32(base.I32_wrap_i64(l)) < 3 {
		goto h
	}
	Fn10056(m, l1)
	a = m.M
h:
	J = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = J
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	n = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	H = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	Fn9881(m, b+96, b+16, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto d
e:
	if g&255 == 0 {
		goto b
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	u = Fn10003(m, b+64)
	a = m.M
	if u != 0 {
		goto d
	}
	goto b
f:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(i)
	goto g
}
func Fn5055(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, b, n, o, p, q, r, d, e, s, t, f, g, u, v, w int32
	var c, x, y, h, z, A, B, C, D, i, E, j, F, G, H, I int64
	var J, K, L, k int64
	var N, O, P, Q float64
	l = m.G0
	b = l - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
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
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	x = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	Fn10157(m, b+176, b+112, 137896, 5573112)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if h == 0 {
		goto c
	}
	if h != 7 {
		goto d
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+176))
	if base.I32_trunc_sat_f64_u(N) == 0 {
		goto c
	}
d:
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	f = q
e:
	g = f + l1
	P = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[10])))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = P
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[11]))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	E = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	Fn10157(m, b+128, b+64, 127168, 5573256)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+128))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = Q
	j = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	F = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	H = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	Fn9876(m, b+128, b+48, b+32, b+16, b)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		k = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
		*(*int64)(unsafe.Add(a, uint32(l0))) = k
		m.G0 = b + 2240
		return
	}
a:
	return
f:
	Fn10017(m, 42, 96824)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	r = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = d + l1
	z = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[48]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = z
	O = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = O
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s == r {
		goto f
	}
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	Fn9166(m, b+144, b+96, 137896, b+80, 5573184, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = d
	goto e
}
func Fn5183(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var o, b, p, q, h, c, d, r, e, g, s, i, j, k, t, u int32
	var v, w int32
	var f, x, y, z, A, l, n, B, C, D, E, F, G, H, I, J int64
	var K, L, N, O, P int64
	var Q, R float64
	o = m.G0
	b = o - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(p-(b+192)) < 131073 {
		goto b
	}
	Fn8678(m, b+192)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	h = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = *(*float64)(unsafe.Add(a, uint32(l3)))
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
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
	g = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[50])))
	if int32(uint32(g)>>16) != e {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	i = c + s
	j = g & 65535
	k = j << 3
	y = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	R = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = R
g:
	l = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	Fn9881(m, b+160, b+96, b+80)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)))
	E = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	F = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	G = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	Fn5184(m, b+144, l1, b+64, b+48, b+32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w == 0 {
		goto h
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	Fn10004(m, l0, b+16, b)
	a = m.M
i:
	m.G0 = b + 2240
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(Q)
	goto e
c:
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	Fn9162(m, b+128, b+112, 453800, 4050240)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto g
h:
	O = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	goto i
}
func Fn5494(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, b, n, o, p, e, q, c, h, r, s, d, t int32
	var u, g, i float64
	var f, j, v, w, x, k, y, z, A, B, C, D, E, F, G, H int64
	var I, J, K, L int64
	l = m.G0
	b = l - 2272
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(n-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
b:
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	e = p + l1
	u = *(*float64)(unsafe.Add(a, uint32(e)+216))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = u
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	j = int64(*(*uint8)(unsafe.Add(a, uint32(e)+224)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	v = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	Fn9870(m, b+160, b+128, b+112, b+96)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	g = *(*float64)(unsafe.Add(a, uint32(e)+72))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(e)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = base.I64_extend_i32_u(c)
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = g
	i = *(*float64)(unsafe.Add(a, uint32(b)+160))
	k = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if k != 1 {
		goto d
	}
	d = base.B2i32(c == 1) & base.F64_eq(i, g)
a:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_s(d)
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if t == 0 {
		goto e
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2272
	return
c:
	return
d:
	h = base.I32_wrap_i64(k)
	if h&-129 != 67 {
		goto g
	}
	if c&127 == 67 {
		y = *(*int64)(unsafe.Add(a, uint32(b)+168))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
		z = *(*int64)(unsafe.Add(a, uint32(b)+160))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
		A = *(*int64)(unsafe.Add(a, uint32(b)+2256))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
		B = *(*int64)(unsafe.Add(a, uint32(b)+2264))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
		r = Fn10130(m, b+48, b+32)
		a = m.M
		d = r
		goto a
	}
g:
	if h != c {
		d = 0
		goto a
	}
	if c == 4 {
		C = *(*int64)(unsafe.Add(a, uint32(b)+168))
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
		D = *(*int64)(unsafe.Add(a, uint32(b)+160))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
		E = *(*int64)(unsafe.Add(a, uint32(b)+2256))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
		F = *(*int64)(unsafe.Add(a, uint32(b)+2264))
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
		s = Fn10146(m, b+80, b+64)
		a = m.M
		d = base.B2i32(s == 0)
		goto a
	}
	d = base.B2i32(base.I32_trunc_sat_f64_u(i) == base.I32_trunc_sat_f64_u(g))
	goto a
e:
	K = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
	goto f
}
func Fn5514(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var l, a, n, o, p, q, r, s int32
	var c, t, u, v, w, x, y, z, d, e, f, g, A, B, C, D int64
	var h, i, j, k int64
	var E, F float64
	l = m.G0
	a = l - 2256
	m.G0 = a
	if 33030144 <= uint32(a+192) {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(n-(a+192)) < 131073 {
		goto b
	}
	Fn8678(m, a+192)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	p = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if p != 7 {
		goto c
	}
	E = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.I32_trunc_sat_f64_u(E) == 0 {
		goto d
	}
c:
	t = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = u
	Fn10157(m, a+176, a+32, 111736, 4652448)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+184))
	if v&4294967167 != 67 {
		goto e
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = x
f:
	d = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = d
	e = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = e
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = 4693597504392921088
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = 0
	Fn10143(m, a+2240, 3, a+112)
	b = m.M
	F = *(*float64)(unsafe.Add(b, uint32(a)+2240))
	g = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = g
	*(*float64)(unsafe.Add(b, uint32(a)+2240)) = F
	if g&4294967167 != 67 {
		goto g
	}
h:
	A = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = B
i:
	h = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = h
	i = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = i
	j = 195
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = j
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = k
	Fn10143(m, l0, 3, a+48)
	b = m.M
	m.G0 = a + 2256
	return
a:
	return
g:
	C = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a))) = D
	Fn9072(m, a+96, a)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto i
e:
	y = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = z
	Fn9072(m, a+2240, a+16)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto f
d:
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = 0
	goto h
}
func Fn5618(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, b, t, u, h, c, d, v, e, g, w, i, j, k, x, y int32
	var z, A, B, C, D int32
	var l, E, F, G, H, n, o, I, J, p, K, L, N, O, f int64
	var P, Q, q, r float64
	s = m.G0
	b = s - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(t-(b+160)) < 131073 {
		goto c
	}
	Fn8678(m, b+160)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	h = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	P = *(*float64)(unsafe.Add(a, uint32(l2)))
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if E == 7 {
		goto f
	}
	d = h
g:
	if d == 0 {
		e = h
		goto h
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = v
h:
	if e == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[51])))
	if int32(uint32(g)>>16) != e {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	i = c + w
	j = g & 65535
	k = j << 3
	F = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = F
	Q = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = Q
i:
	n = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	Fn9881(m, b+112, b+64, b+48)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if 1 < uint64(p+-1) {
		goto j
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+112))
	r = float64(0)
	if base.F64_gt(q, r)|base.F64_lt(q, r) == 1 {
		goto b
	}
e:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	C = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	Fn5616(m, l0, C, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
k:
	m.G0 = b + 2208
	return
a:
	return
f:
	d = base.I32_trunc_sat_f64_u(P)
	goto g
d:
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	Fn9162(m, b+128, b+80, 609056, 5480664)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto i
b:
	A = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O
	Fn5617(m, l0, A, b+16)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto k
j:
	if p == 0 {
		goto e
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	z = Fn10003(m, b+32)
	a = m.M
	if z == 0 {
		goto e
	}
	goto b
	goto b
}
func Fn5787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, h, i, j, k, l, d, n, o, p, q int32
	var c, r, s, t, u, v, w, x, y, e, z, A, B, C, D, E int64
	var F, G, H, I, J, K, L int64
	var N float64
	f = m.G0
	b = f - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(g-(b+256)) < 131073 {
		goto b
	}
	Fn8678(m, b+256)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	r = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = s
	Fn10157(m, b+240, b+160, 139696, 5295120)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = u
	j = Fn10129(m, b+144, 102208, 10)
	a = m.M
	if j == 0 {
		goto d
	}
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	Fn5778(m, l0, l1, b+128, b+112)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	m.G0 = b + 2304
	return
a:
	return
d:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	d = l + l1
	N = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[52])))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = N
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[53]))))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	z = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = z
	Fn10157(m, b+208, b+96, 188504, 5295192)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	Fn10157(m, b+192, b+80, 594416, 5295264)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	Fn5778(m, b+176, l1, b+64, b+48)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5932(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, b, s, t, u, v, d, w, e, x, g, y int32
	var c, h, i, j, z, A, k, l, n, B, C, D, f, o, p, E int64
	var F, G int64
	var H, q float64
	r = m.G0
	b = r - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+272)) < 131073 {
		goto b
	}
	Fn8678(m, b+272)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	h = 6
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	i = 4680776580337762304
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = i
	j = 7
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	Fn9124(m, l0, b+144, b+128, b+112, b+96)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	k = 4693143268651696128
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = k
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	d = v + l1
	H = *(*float64)(unsafe.Add(a, uint32(d)+536))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = H
	l = int64(*(*uint8)(unsafe.Add(a, uint32(d)+544)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	B = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	D = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	Fn9183(m, b+176, b+80, b+64, b+48, 2008229806)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	q = *(*float64)(unsafe.Add(a, uint32(d)+552))
	f = int64(*(*uint8)(unsafe.Add(a, uint32(d)+560)))
	if f&127 != 67 {
		goto c
	}
	e = -32
d:
	x = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[54])))
	if x != base.I32_trunc_sat_f64_u(q) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[55]))) = 0
e:
	g = e + 4
	if g != 0 {
		e = g
		goto d
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = q
	o = 4693143406090649600
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = o
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = p
	E = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	G = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	Fn9183(m, b+176, b+32, b+16, b, -1502141661)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		m.G0 = b + 2320
		return
	}
a:
	return
}
func Fn5938(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, q, r, c, g, s, h, d, t, i, u, v int32
	var e, w, x, y, z, A, B, j, C, D, E, F, k, l, f, G int64
	var H, I, J int64
	var K, n float64
	o = m.G0
	b = o - 2256
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(p-(b+192)) < 131073 {
		goto b
	}
	Fn8678(m, b+192)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	c = r + l1
	K = *(*float64)(unsafe.Add(a, uint32(c)+536))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+544)))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = base.I64_extend_i32_u(g)
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = K
	if g&127 != 67 {
		goto d
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = x
e:
	A = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = B
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+560)))
	j = base.I64_extend_i32_u(h)
	n = *(*float64)(unsafe.Add(a, uint32(c)+552))
	if j&127 != 67 {
		goto f
	}
	d = -32
g:
	t = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[54])))
	if t != base.I32_trunc_sat_f64_u(n) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[55]))) = 0
h:
	i = d + 4
	if i != 0 {
		d = i
		goto g
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = j & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = n
	if h&127 != 67 {
		goto i
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = D
c:
	k = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 4693143543529603072
	G = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 4687607021447413760
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	Fn10143(m, b+144, 5, b+48)
	a = m.M
	I = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	Fn5932(m, l0, l1, b)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		m.G0 = b + 2256
		return
	}
a:
	return
d:
	y = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9072(m, b+128, b+32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto e
i:
	E = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	Fn9072(m, b+128, b+16)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn6015(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, b, p, q, r, s, t, u, d, v, w int32
	var f, c, g, h, i, j, x, y, k, z, A, B, C, D, l, e int64
	var E, F, G, n int64
	var H, I float64
	o = m.G0
	b = o - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(p-(b+304)) < 131073 {
		goto b
	}
	Fn8678(m, b+304)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 1 {
		goto c
	}
	f = 6
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	g = 7
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = g
	h = 4692136734475943936
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = h
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	j = 4680777130093576192
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	Fn9125(m, b+272, b+160, b+144, b+128, b+112)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	Fn10015(m, b+96)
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
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	d = u + l1
	H = *(*float64)(unsafe.Add(a, uint32(d)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = H
	k = int64(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	Fn9873(m, b+192, b+80, b+64, b+48)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	I = *(*float64)(unsafe.Add(a, uint32(d)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = I
	l = int64(*(*uint8)(unsafe.Add(a, uint32(d)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	E = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn9870(m, b+192, b+32, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	m.G0 = b + 2352
	return
}
func Fn6059(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var l, a, n, o, p, q, e, r, s, f, t, u, v, w int32
	var d, g, h, i, c, j, k, x, y, z, A, B, C, D, E int64
	_ = p
	l = m.G0
	a = l - 2368
	m.G0 = a
	if 33030144 <= uint32(a+320) {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(n-(a+320)) < 131073 {
		goto a
	}
	Fn8678(m, a+320)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	p = 0
	q = *(*int32)(unsafe.Add(b, _consts[14]))
	e = Fn10114(m, l1, 2)
	b = m.M
	r = Fn10113(m, q+7589, e)
	b = m.M
	s = *(*int32)(unsafe.Add(b, _consts[0]))
	f = e + s
	t = 6
	*(*uint8)(unsafe.Add(b, uint32(f)+16)) = uint8(t)
	*(*float64)(unsafe.Add(b, uint32(f)+8)) = base.F64_convert_i32_u(r)
	Fn10056(m, e)
	b = m.M
	u = 1
	*(*uint8)(unsafe.Add(b, uint32(f)+32)) = uint8(u)
	d = 0
	*(*int64)(unsafe.Add(b, uint32(f)+24)) = d
	g = 4680770533023809536
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = d
	h = 6
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = h
	i = 7
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	Fn9121(m, a+288, a+160, a+144, a+128)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	j = 195
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = j
	k = 4695662524668837888
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	x = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = y
	z = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = z
	A = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = A
	B = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = B
	C = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(a))) = c
	Fn6060(m, l0, a+112, e, a+96, a+80, a+64, a+48, a+32, a+16, a)
	b = m.M
	w = m.ExcPending
	if w == 0 {
		m.G0 = a + 2368
		return
	}
b:
	return
}
func Fn6171(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, b, n, o, p, e, q, c, h, r, s, d, t int32
	var u, g, i float64
	var f, j, v, w, x, k, y, z, A, B, C, D, E, F, G, H int64
	var I, J, K, L int64
	l = m.G0
	b = l - 2272
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(n-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
b:
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	e = p + l1
	u = *(*float64)(unsafe.Add(a, uint32(e)+216))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = u
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	j = int64(*(*uint8)(unsafe.Add(a, uint32(e)+224)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	v = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	Fn9870(m, b+160, b+128, b+112, b+96)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	g = *(*float64)(unsafe.Add(a, uint32(e)+88))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(e)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = base.I64_extend_i32_u(c)
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = g
	i = *(*float64)(unsafe.Add(a, uint32(b)+160))
	k = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if k != 1 {
		goto d
	}
	d = base.B2i32(c == 1) & base.F64_eq(i, g)
a:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_s(d)
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if t == 0 {
		goto e
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2272
	return
c:
	return
d:
	h = base.I32_wrap_i64(k)
	if h&-129 != 67 {
		goto g
	}
	if c&127 == 67 {
		y = *(*int64)(unsafe.Add(a, uint32(b)+168))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
		z = *(*int64)(unsafe.Add(a, uint32(b)+160))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
		A = *(*int64)(unsafe.Add(a, uint32(b)+2256))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
		B = *(*int64)(unsafe.Add(a, uint32(b)+2264))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
		r = Fn10130(m, b+48, b+32)
		a = m.M
		d = r
		goto a
	}
g:
	if h != c {
		d = 0
		goto a
	}
	if c == 4 {
		C = *(*int64)(unsafe.Add(a, uint32(b)+168))
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
		D = *(*int64)(unsafe.Add(a, uint32(b)+160))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
		E = *(*int64)(unsafe.Add(a, uint32(b)+2256))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
		F = *(*int64)(unsafe.Add(a, uint32(b)+2264))
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
		s = Fn10146(m, b+80, b+64)
		a = m.M
		d = base.B2i32(s == 0)
		goto a
	}
	d = base.B2i32(base.I32_trunc_sat_f64_u(i) == base.I32_trunc_sat_f64_u(g))
	goto a
e:
	K = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
	goto f
}
func Fn6234(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var o, b, p, q, f, e, c, r, g, s, t, h, d, u, i, v int32
	var w int32
	var j, x, y, z, k, A, B, C, D, E, l, F, G, H int64
	var I, J, K, n, L, N float64
	o = m.G0
	b = o - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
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
	I = *(*float64)(unsafe.Add(a, uint32(l4)))
	J = *(*float64)(unsafe.Add(a, uint32(l3)))
	K = *(*float64)(unsafe.Add(a, uint32(l2)))
	x = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	f = 4
	Fn9120(m, b+112, f)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	n = *(*float64)(unsafe.Add(a, uint32(b)+112))
	c = e + base.I32_trunc_sat_f64_u(n)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(z)
	r = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(x)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = K
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4683902491895529472
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = J
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = I
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(f)
	g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[56])))
	if g != 0 {
		goto c
	}
	s = Fn10115(m, 864392)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(s)
	k = 72
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	A = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	Fn9394(m, b+80, b+48, 2571432, b+32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	L = *(*float64)(unsafe.Add(a, uint32(l5)))
	D = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	E = *(*int64)(unsafe.Add(a, uint32(b)+120))
	h = 3
	Fn9120(m, l0, h)
	a = m.M
	N = *(*float64)(unsafe.Add(a, uint32(l0)))
	d = e + base.I32_trunc_sat_f64_u(N)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(E)
	u = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(D)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4695665067289477120
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = n
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = L
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(h)
	i = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[57])))
	if i != 0 {
		goto e
	}
	v = Fn10115(m, 864440)
	a = m.M
	l = 72
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(v)
	F = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	Fn9394(m, b+80, b+16, 2571504, b)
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
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(g)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(i)
	goto f
}
func Fn6316(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, b, n, o, f, g, d, h, p, q, r, s int32
	var t, u, i, v, w, x, c, j, y, z, A, e, B, C, D, E int64
	var F, G, H, I, J, K int64
	var L, N, k float64
	l = m.G0
	b = l - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(n-(b+320)) < 131073 {
		goto b
	}
	Fn8678(m, b+320)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	f = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	d = g + l1
	t = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = t
	L = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = L
	u = int64(*(*uint8)(unsafe.Add(a, uint32(d)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = u
	N = *(*float64)(unsafe.Add(a, uint32(d)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = N
	h = Fn10106(m, f, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+h))) = f
	k = base.F64_convert_i32_u(h)
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = k
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	v = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = x
	Fn9212(m, b+272, b+160, b+144)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = k
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	j = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	y = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	Fn9894(m, b+272, b+128, b+112, b+96, b+80)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	B = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	Fn9870(m, b+256, b+64, b+48, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if s == 0 {
		goto c
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2368
	return
a:
	return
c:
	J = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	goto d
}
func Fn6656(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var k, b, l, n, o, c, p, q, r, s int32
	var t, f, g, u float64
	var d, h, v, w, x, y, z, i, A, B, j, e, C, D, E, F int64
	var G, H, I, J, K, L, N int64
	k = m.G0
	b = k - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(l-(b+256)) < 131073 {
		goto c
	}
	Fn8678(m, b+256)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	c = o + l1
	t = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = t
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	v = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	Fn9876(m, b+224, b+144, b+128, b+112, b+96)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if 1 < uint64(i+-1) {
		goto e
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+224))
	g = float64(0)
	if base.F64_gt(f, g)|base.F64_lt(f, g) != 1 {
		goto b
	}
d:
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if s == 0 {
		goto f
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	Fn10004(m, l0, b+16, b)
	a = m.M
g:
	m.G0 = b + 2304
	return
a:
	return
b:
	u = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = u
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	C = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	Fn9870(m, b+176, b+64, b+48, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = G
	goto d
e:
	if i == 0 {
		goto b
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	q = Fn10003(m, b+80)
	a = m.M
	if q != 0 {
		goto d
	}
	goto b
f:
	L = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	goto g
}
func Fn6804(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, b, n, o, p, e, q, c, h, r, s, d, t int32
	var u, g, i float64
	var f, j, v, w, x, k, y, z, A, B, C, D, E, F, G, H int64
	var I, J, K, L int64
	l = m.G0
	b = l - 2272
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(n-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
b:
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	e = p + l1
	u = *(*float64)(unsafe.Add(a, uint32(e)+216))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = u
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	j = int64(*(*uint8)(unsafe.Add(a, uint32(e)+224)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	v = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	Fn9870(m, b+160, b+128, b+112, b+96)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	g = *(*float64)(unsafe.Add(a, uint32(e)+200))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(e)+208)))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = base.I64_extend_i32_u(c)
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = g
	i = *(*float64)(unsafe.Add(a, uint32(b)+160))
	k = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if k != 1 {
		goto d
	}
	d = base.B2i32(c == 1) & base.F64_eq(i, g)
a:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_s(d)
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if t == 0 {
		goto e
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2272
	return
c:
	return
d:
	h = base.I32_wrap_i64(k)
	if h&-129 != 67 {
		goto g
	}
	if c&127 == 67 {
		y = *(*int64)(unsafe.Add(a, uint32(b)+168))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
		z = *(*int64)(unsafe.Add(a, uint32(b)+160))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
		A = *(*int64)(unsafe.Add(a, uint32(b)+2256))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
		B = *(*int64)(unsafe.Add(a, uint32(b)+2264))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
		r = Fn10130(m, b+48, b+32)
		a = m.M
		d = r
		goto a
	}
g:
	if h != c {
		d = 0
		goto a
	}
	if c == 4 {
		C = *(*int64)(unsafe.Add(a, uint32(b)+168))
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
		D = *(*int64)(unsafe.Add(a, uint32(b)+160))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
		E = *(*int64)(unsafe.Add(a, uint32(b)+2256))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
		F = *(*int64)(unsafe.Add(a, uint32(b)+2264))
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
		s = Fn10146(m, b+80, b+64)
		a = m.M
		d = base.B2i32(s == 0)
		goto a
	}
	d = base.B2i32(base.I32_trunc_sat_f64_u(i) == base.I32_trunc_sat_f64_u(g))
	goto a
e:
	K = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
	goto f
}
func Fn6942(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, b, u, v, w, d, j, e, c, k, f, x, g, i, y, l int32
	var n, o, z, A, B, C int32
	var h, p, q, r, D, E, F, G, H, I, s, J, K, L, N, O int64
	var P, Q, R, S, T float64
	t = m.G0
	b = t - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(u-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
a:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h
	w = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	j = 3
	e = Fn10114(m, w, j)
	a = m.M
	c = d + e
	P = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = P
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(p)
	if uint32(base.I32_wrap_i64(p)) < uint32(j) {
		goto e
	}
	Fn10056(m, e)
	a = m.M
e:
	Q = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = Q
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(q)
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto f
	}
	Fn10056(m, e)
	a = m.M
f:
	R = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = R
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(r)
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto g
	}
	Fn10056(m, e)
	a = m.M
g:
	k = 0
	S = *(*float64)(unsafe.Add(a, uint32(l1)))
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if D == 7 {
		goto h
	}
	f = k
i:
	if f == 0 {
		g = k
		goto j
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(d+f)+6)))
	g = x
j:
	if g == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d+g<<2&28)+uint32(_consts[58])))
	if int32(uint32(i)>>16) != g {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d+f)+12))
	l = d + y
	n = i & 65535
	o = n << 3
	E = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	T = *(*float64)(unsafe.Add(a, uint32(l+o+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = T
d:
	H = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = I
	A = *(*int32)(unsafe.Add(a, _consts[14]))
	B = Fn10113(m, A+1929, e)
	a = m.M
	s = 6
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s
	J = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(B)
	K = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	O = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		m.G0 = b + 2160
		return
	}
b:
	return
h:
	f = base.I32_trunc_sat_f64_u(S)
	goto i
c:
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	Fn9162(m, b+64, b+48, 289768, 3280416)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn7015(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, b, p, q, e, c, d, r, f, s, t, u, v, w, x, y int32
	var g, h, i, z, j, k, A, B, C, D, E, F, G, H, l, I int64
	var J, K, L, n int64
	var N, O, P float64
	o = m.G0
	b = o - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(p-(b+192)) < 131073 {
		goto b
	}
	Fn8678(m, b+192)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	c = Fn10114(m, l1, 1)
	a = m.M
	d = e + c
	N = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = N
	h = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(h)
	if uint32(base.I32_wrap_i64(h)) < 3 {
		goto c
	}
	Fn10056(m, c)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	f = e + r
	O = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[59])))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = O
	i = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[60]))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	z = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = z
	Fn10157(m, b+160, b+112, 127168, 5628768)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	A = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	Fn9876(m, b+128, b+96, b+80, b+64, b+48)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	Fn10157(m, b+128, b+32, 721928, 5628840)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l
	P = *(*float64)(unsafe.Add(a, uint32(b)+128))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = P
	v = *(*int32)(unsafe.Add(a, _consts[14]))
	w = Fn10113(m, v+6358, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(w)
	if base.I32_wrap_i64(l) != 0 {
		goto d
	}
	Fn10017(m, 42, 96824)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	I = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	Fn9166(m, b+144, b+16, 244040, b, 5629560, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	m.G0 = b + 2240
	return
}
func Fn7297(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var u, b, v, w, x, k, d, e, y, f, i, z, l, n, o, A int32
	var B, p, q, j, g, C, D, E, F, c, r, G, h, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, s, X int64
	var Y, Z, aa, ab, t int64
	var ac, ad float64
	u = m.G0
	b = u - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(v-(b+176)) < 131073 {
		goto b
	}
	Fn8678(m, b+176)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	I = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	Fn10157(m, b+144, b+96, 45288, 3075144)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = L
	k = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = *(*float64)(unsafe.Add(a, uint32(l1)))
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if N == 7 {
		goto d
	}
	e = k
e:
	if e == 0 {
		f = k
		goto f
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = y
f:
	if f == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[61])))
	if int32(uint32(i)>>16) != f {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	l = d + z
	n = i & 65535
	o = n << 3
	O = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = O
	ad = *(*float64)(unsafe.Add(a, uint32(l+o+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = ad
g:
	R = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = S
	B = 2
	p = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[63]))))
	j = p * 12
	g = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[64])))
	C = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[65])))
	if uint32(C) <= uint32(g) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[64]))) = g + q
	D = *(*int32)(unsafe.Add(a, _consts[66]))
	E = 72
	*(*uint8)(unsafe.Add(a, uint32(D+int32(uint32(g)>>4)))) = uint8(E)
	c = g
i:
	r = 0
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	h = G + c
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = U
	Fn10109(m, c, 0, b+64)
	a = m.M
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	Fn10109(m, c, 1, b+48)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(c)
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	X = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = ab
	Fn9901(m, b+112, b+32, b+16, b)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		t = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
		*(*int64)(unsafe.Add(a, uint32(l0))) = t
		m.G0 = b + 2224
		return
	}
a:
	return
d:
	e = base.I32_trunc_sat_f64_u(ac)
	goto e
c:
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Q
	Fn9162(m, b+128, b+80, 267184, 3075216)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto g
h:
	F = Fn10019(m, q, 72)
	a = m.M
	c = F
	goto i
}
func Fn7475(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, n, d, o, p, q, r, s, e, t, u, v, w int32
	var x, y, z, A, B, C, D int32
	var f, g, c, E, F, G, H, I, J, K, L, N, O, P, Q, R int64
	var h int64
	var i float64
	_ = r
	j = m.G0
	b = j - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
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
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	n = 0
	d = Fn10114(m, n, 1)
	a = m.M
	o = *(*int32)(unsafe.Add(a, _consts[67]))
	if o != 0 {
		i = float64(87880)
		goto c
	}
	p = Fn9376(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	i = base.F64_convert_i32_u(p)
c:
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	e = s + d
	t = 6
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(t)
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = i
	Fn10056(m, d)
	a = m.M
	u = *(*int32)(unsafe.Add(a, _consts[14]))
	v = Fn10113(m, u+2506, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(v)
	g = 6
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = E
	G = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = G
	Fn9881(m, b+144, b+96, b+80)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if x == 0 {
		goto d
	}
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	Fn9166(m, b+112, b+64, 96504, b+48, 3653664, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10157(m, b+160, b+32, 96504, 3653736)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if A == 0 {
		goto e
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	Fn9166(m, b+112, b+16, 314680, b, 3653808, 1)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		h = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
		*(*int64)(unsafe.Add(a, uint32(l0))) = h
		m.G0 = b + 2240
		return
	}
a:
	return
e:
	Fn10017(m, 42, 96824)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn10017(m, 42, 96824)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7734(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, b, u, v, g, c, d, w, e, f, x, h, i, j, y, z int32
	var A, B, C int32
	var k, D, E, F, G, l, n, H, I, o, J, K, p, q, L, N int64
	var O, P, r, s float64
	t = m.G0
	b = t - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(u-(b+160)) < 131073 {
		goto c
	}
	Fn8678(m, b+160)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = k
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	O = *(*float64)(unsafe.Add(a, uint32(l2)))
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if D == 7 {
		goto f
	}
	d = g
g:
	if d == 0 {
		e = g
		goto h
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = w
h:
	if e == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[68])))
	if int32(uint32(f)>>16) != e {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + x
	i = f & 65535
	j = i << 3
	E = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = E
	P = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = P
i:
	l = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	Fn10157(m, b+128, b+64, 97528, 3626520)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	Fn7715(m, l0, b+48)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 1 < uint64(o+-1) {
		goto j
	}
	r = *(*float64)(unsafe.Add(a, uint32(l0)))
	s = float64(0)
	if base.F64_gt(r, s)|base.F64_lt(r, s) != 1 {
		goto b
	}
e:
	m.G0 = b + 2208
	return
a:
	return
f:
	d = base.I32_trunc_sat_f64_u(O)
	goto g
d:
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = G
	Fn9162(m, b+112, b+80, 245536, 3626448)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto i
b:
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p
	q = 4638953906796232704
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = q
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = N
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn9906(m, l0, b+16, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto e
j:
	if o == 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	B = Fn10003(m, b+32)
	a = m.M
	if B != 0 {
		goto e
	}
	goto b
	goto b
}
func Fn7801(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, b, n, o, p, q, r, d, e, s, t, f, g, u, v, w int32
	var c, x, y, h, z, A, B, C, D, i, E, j, F, G, H, I int64
	var J, K, L, k int64
	var N, O, P, Q float64
	l = m.G0
	b = l - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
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
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	x = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	Fn10157(m, b+176, b+112, 137896, 5575488)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if h == 0 {
		goto c
	}
	if h != 7 {
		goto d
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+176))
	if base.I32_trunc_sat_f64_u(N) == 0 {
		goto c
	}
d:
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	f = q
e:
	g = f + l1
	P = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[10])))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = P
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[11]))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	E = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	Fn10157(m, b+128, b+64, 127168, 5575632)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+128))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = Q
	j = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	F = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	H = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	Fn9876(m, b+128, b+48, b+32, b+16, b)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		k = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
		*(*int64)(unsafe.Add(a, uint32(l0))) = k
		m.G0 = b + 2240
		return
	}
a:
	return
f:
	Fn10017(m, 42, 96824)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	r = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = d + l1
	z = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[69]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = z
	O = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[70])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = O
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s == r {
		goto f
	}
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	Fn9166(m, b+144, b+96, 137896, b+80, 5575560, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = d
	goto e
}
func Fn7879(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var n, b, o, p, q, r, s, e, d, t, f, u, v, w int32
	var c, x, y, g, z, A, B, C, h, i, D, E, F, G, H, I int64
	var J, K, L, j int64
	var k, l, N, O float64
	n = m.G0
	b = n - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(o-(b+160)) < 131073 {
		goto c
	}
	Fn8678(m, b+160)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	x = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = y
	Fn10157(m, b+144, b+80, 128032, 4328592)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if 1 < uint64(g+-1) {
		goto f
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+144))
	l = float64(0)
	if base.F64_gt(k, l)|base.F64_lt(k, l) == 1 {
		goto d
	}
e:
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w == 0 {
		goto g
	}
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
b:
	m.G0 = b + 2208
	return
a:
	return
d:
	B = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	Fn10157(m, b+96, b+48, 128032, 4328664)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+96))
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	d = e + l1
	h = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = N
	if uint32(base.I32_wrap_i64(h)) < 3 {
		goto h
	}
	Fn10056(m, l1)
	a = m.M
h:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	f = e + t
	O = *(*float64)(unsafe.Add(a, uint32(f)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = O
	i = int64(*(*uint8)(unsafe.Add(a, uint32(f)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	D = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	Fn10157(m, b+112, b+32, 211112, 4328736)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto b
f:
	if g == 0 {
		goto e
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	r = Fn10003(m, b+64)
	a = m.M
	if r == 0 {
		goto e
	}
	goto d
i:
	I = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	goto b
g:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	goto b
}
func Fn7892(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, b, n, o, p, q, r, d, e, s, t, f, g, u, v, w int32
	var c, x, y, h, z, A, B, C, D, i, E, j, F, G, H, I int64
	var J, K, L, k int64
	var N, O, P, Q float64
	l = m.G0
	b = l - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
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
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	x = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	Fn10157(m, b+176, b+112, 137896, 5579520)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if h == 0 {
		goto c
	}
	if h != 7 {
		goto d
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+176))
	if base.I32_trunc_sat_f64_u(N) == 0 {
		goto c
	}
d:
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	f = q
e:
	g = f + l1
	P = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[10])))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = P
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[11]))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	E = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	Fn10157(m, b+128, b+64, 127168, 5579664)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+128))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = Q
	j = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	F = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	H = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	Fn9876(m, b+128, b+48, b+32, b+16, b)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		k = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
		*(*int64)(unsafe.Add(a, uint32(l0))) = k
		m.G0 = b + 2240
		return
	}
a:
	return
f:
	Fn10017(m, 42, 96824)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	r = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = d + l1
	z = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[71]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = z
	O = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[72])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = O
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s == r {
		goto f
	}
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	Fn9166(m, b+144, b+96, 137896, b+80, 5579592, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = d
	goto e
}
func Fn7940(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, b, p, q, e, c, d, r, f, s, t, u, v, w, x, y int32
	var g, h, i, z, j, k, A, B, C, D, E, F, G, H, l, I int64
	var J, K, L, n int64
	var N, O, P float64
	o = m.G0
	b = o - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(p-(b+192)) < 131073 {
		goto b
	}
	Fn8678(m, b+192)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	c = Fn10114(m, l1, 1)
	a = m.M
	d = e + c
	N = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = N
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(h)
	if uint32(base.I32_wrap_i64(h)) < 3 {
		goto c
	}
	Fn10056(m, c)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	f = e + r
	O = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[59])))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = O
	i = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[60]))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	z = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = z
	Fn10157(m, b+160, b+112, 127168, 5632656)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	A = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	Fn9876(m, b+128, b+96, b+80, b+64, b+48)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	Fn10157(m, b+128, b+32, 721928, 5632728)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l
	P = *(*float64)(unsafe.Add(a, uint32(b)+128))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = P
	v = *(*int32)(unsafe.Add(a, _consts[14]))
	w = Fn10113(m, v+6369, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(w)
	if base.I32_wrap_i64(l) != 0 {
		goto d
	}
	Fn10017(m, 42, 96824)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	I = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	Fn9166(m, b+144, b+16, 244040, b, 5633304, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	m.G0 = b + 2240
	return
}
func Fn7970(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, d, n, o, p, q, e, r, s, t, u, v int32
	var c, f, w, x, y, z, A, B, g, C, D, h, i, E, F, G int64
	var H, I int64
	var J, K, L float64
	j = m.G0
	b = j - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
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
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	d = Fn10114(m, l1, 2)
	a = m.M
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if f == c {
		goto c
	}
	if f != 7 {
		goto d
	}
	J = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(J) == 0 {
		goto c
	}
d:
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = x
	Fn10157(m, b+160, b+96, 368, 4335288)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	Fn10157(m, b+144, b+80, 483104, 4335360)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	Fn10157(m, b+112, b+64, 483120, 4335432)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+112))
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	e = q + d
	g = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = K
	if uint32(base.I32_wrap_i64(g)) < 3 {
		goto e
	}
	Fn10056(m, d)
	a = m.M
e:
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	Fn10157(m, b+112, b+48, 135208, 4335504)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+112))
	h = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = L
	if uint32(base.I32_wrap_i64(h)) < 3 {
		goto f
	}
	Fn10056(m, d)
	a = m.M
f:
	s = *(*int32)(unsafe.Add(a, _consts[14]))
	t = Fn10113(m, s+4093, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(t)
	i = 6
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	E = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	Fn7971(m, l0, b+32, b+16, b)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		m.G0 = b + 2224
		return
	}
a:
	return
c:
	Fn10017(m, 42, 96968)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8014(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var l, a, n, o, p, q, r, e, s, t, f, d, u, v, c int32
	var w, x, y, z, g, A, h, B, C, i, D, E, F, G, H, I int64
	var J, K int64
	var L, j, k float64
	l = m.G0
	a = l - 2256
	m.G0 = a
	if 33030144 <= uint32(a+208) {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(n-(a+208)) < 131073 {
		goto c
	}
	Fn8678(m, a+208)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	w = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = x
	Fn10157(m, a+192, a+112, 183536, 6130608)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = z
	Fn10157(m, a+176, a+96, 593888, 6130680)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, _consts[0]))
	e = r + l1
	L = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = L
	g = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = g
	A = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = A
	j = *(*float64)(unsafe.Add(b, uint32(a)+176))
	h = *(*int64)(unsafe.Add(b, uint32(a)+184))
	Fn10157(m, a+144, a+80, 183536, 6130752)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = C
	Fn10157(m, a+128, a+64, 593888, 6130824)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(b, uint32(a)+136))
	k = *(*float64)(unsafe.Add(b, uint32(a)+128))
	if h != 1 {
		goto d
	}
	c = base.B2i32(i == 1) & base.F64_eq(j, k)
b:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_convert_i32_s(c)
	m.G0 = a + 2256
	return
a:
	return
d:
	f = base.I32_wrap_i64(i)
	d = base.I32_wrap_i64(h)
	if d&-129 != 67 {
		goto e
	}
	if f&-129 == 67 {
		D = *(*int64)(unsafe.Add(b, uint32(a)+184))
		*(*int64)(unsafe.Add(b, uint32(a)+24)) = D
		E = *(*int64)(unsafe.Add(b, uint32(a)+176))
		*(*int64)(unsafe.Add(b, uint32(a)+16)) = E
		F = *(*int64)(unsafe.Add(b, uint32(a)+128))
		*(*int64)(unsafe.Add(b, uint32(a))) = F
		G = *(*int64)(unsafe.Add(b, uint32(a)+136))
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = G
		u = Fn10130(m, a+16, a)
		b = m.M
		c = u
		goto b
	}
e:
	if d != f {
		c = 0
		goto b
	}
	if d == 4 {
		H = *(*int64)(unsafe.Add(b, uint32(a)+184))
		*(*int64)(unsafe.Add(b, uint32(a)+56)) = H
		I = *(*int64)(unsafe.Add(b, uint32(a)+176))
		*(*int64)(unsafe.Add(b, uint32(a)+48)) = I
		J = *(*int64)(unsafe.Add(b, uint32(a)+128))
		*(*int64)(unsafe.Add(b, uint32(a)+32)) = J
		K = *(*int64)(unsafe.Add(b, uint32(a)+136))
		*(*int64)(unsafe.Add(b, uint32(a)+40)) = K
		v = Fn10146(m, a+48, a+32)
		b = m.M
		c = base.B2i32(v == 0)
		goto b
	}
	c = base.B2i32(base.I32_trunc_sat_f64_u(j) == base.I32_trunc_sat_f64_u(k))
	goto b
}
func Fn8042(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, p, q, r, s, t, u, v, w int32
	var x, y, c, z, A, B, C, h, D, E, F, e, G, H, I, J int64
	var d, i, f, j, g, k, l float64
	n = m.G0
	b = n - 2176
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(o-(b+112)) < 131073 {
		goto c
	}
	Fn8678(m, b+112)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto d
	}
c:
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = y
	Fn8039(m, b+2160, b+96)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	d = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	c = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = d
	if 1 < uint64(c+-1) {
		goto h
	}
	i = float64(0)
	if base.F64_gt(d, i)|base.F64_lt(d, i) != 1 {
		goto b
	}
	f = d
	h = c
i:
	j = float64(0)
	if base.F64_gt(f, j)|base.F64_lt(f, j) != 1 {
		goto e
	}
	g = f
	e = h
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*float64)(unsafe.Add(a, uint32(l0))) = g
	if 1 < uint64(e+-1) {
		goto j
	}
	k = *(*float64)(unsafe.Add(a, uint32(l0)))
	l = float64(0)
	if base.F64_gt(k, l)|base.F64_lt(k, l) != 1 {
		goto a
	}
g:
	m.G0 = b + 2176
	return
d:
	return
e:
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	u = Fn10129(m, b+32, 468928, 1)
	a = m.M
	g = base.F64_convert_i32_s(u)
	e = 2
	goto f
k:
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	D = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	t = Fn10003(m, b+64)
	a = m.M
	if t != 0 {
		g = d
		e = c
		goto f
	}
	goto e
b:
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	s = Fn10129(m, b+48, 460432, 1)
	a = m.M
	f = base.F64_convert_i32_s(s)
	h = 2
	goto i
h:
	if c == 0 {
		goto b
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	r = Fn10003(m, b+80)
	a = m.M
	if r != 0 {
		goto k
	}
	goto b
a:
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	w = Fn10129(m, b, 127608, 1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(w)
	goto g
j:
	if e == 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	v = Fn10003(m, b+16)
	a = m.M
	if v != 0 {
		goto g
	}
	goto a
	goto a
}
func Fn8260(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, b, n, o, p, q, r, d, e, s, t, f, g, u, v, w int32
	var c, x, y, h, z, A, B, C, D, i, E, j, F, G, H, I int64
	var J, K, L, k int64
	var N, O, P, Q float64
	l = m.G0
	b = l - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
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
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	x = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	Fn10157(m, b+176, b+112, 137896, 5549208)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if h == 0 {
		goto c
	}
	if h != 7 {
		goto d
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+176))
	if base.I32_trunc_sat_f64_u(N) == 0 {
		goto c
	}
d:
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	f = q
e:
	g = f + l1
	P = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[6])))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = P
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[7]))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	E = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	Fn10157(m, b+128, b+64, 127168, 5549352)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+128))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = Q
	j = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	F = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	H = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	Fn9876(m, b+128, b+48, b+32, b+16, b)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		k = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
		*(*int64)(unsafe.Add(a, uint32(l0))) = k
		m.G0 = b + 2240
		return
	}
a:
	return
f:
	Fn10017(m, 42, 96824)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	r = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = d + l1
	z = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[73]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = z
	O = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[74])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = O
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s == r {
		goto f
	}
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	Fn9166(m, b+144, b+96, 137896, b+80, 5549280, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = d
	goto e
}
func Fn8296(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, b, u, v, w, g, x, h, y, i, j, z, A int32
	var k, B, C, d, c, l, D, E, n, F, G, H, I int64
	var J, K, e, o, p, q, r, L, s, f float64
	t = m.G0
	b = t - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(u-(b+176)) < 131073 {
		goto c
	}
	Fn8678(m, b+176)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	Fn10157(m, b+144, b+80, 3152, 5544600)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+144))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = J
	d = *(*int64)(unsafe.Add(a, uint32(b)+152))
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	x = *(*int32)(unsafe.Add(a, uint32(g+l1)))
	h = g + x
	K = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[2])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = K
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	l = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[3]))))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	D = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	E = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	Fn9870(m, b+128, b+64, b+48, b+32)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if 1 < uint64(n+-1) {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	e = float64(0)
	o = *(*float64)(unsafe.Add(a, uint32(b)+128))
	i = base.F64_gt(o, e) | base.F64_lt(o, e)
	if i != 0 {
		goto g
	}
	p = float64(1)
h:
	*(*float64)(unsafe.Add(a, uint32(l0))) = p
	if i == 0 {
		goto b
	}
d:
	m.G0 = b + 2224
	return
a:
	return
b:
	r = float64(1)
	if base.I32_wrap_i64(d) == 72 {
		f = r
		goto e
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn9872(m, b+96, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if A != 0 {
		f = r
		goto e
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+96))
	if base.I32_trunc_sat_f64_u(L) != 0 {
		goto i
	}
	s = float64(0)
j:
	f = s
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	goto d
f:
	if n == 0 {
		goto b
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	j = Fn10003(m, b+16)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if j != 0 {
		goto k
	}
	q = float64(1)
l:
	*(*float64)(unsafe.Add(a, uint32(l0))) = q
	if j != 0 {
		goto d
	}
	goto b
g:
	p = e
	goto h
k:
	q = float64(0)
	goto l
i:
	s = float64(1)
	goto j
}
func Fn8437(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, b, u, v, w, g, x, h, y, i, j, z, A int32
	var k, B, C, d, c, l, D, E, n, F, G, H, I int64
	var J, K, e, o, p, q, r, L, s, f float64
	t = m.G0
	b = t - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(u-(b+176)) < 131073 {
		goto c
	}
	Fn8678(m, b+176)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	Fn10157(m, b+144, b+80, 3152, 5540568)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+144))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = J
	d = *(*int64)(unsafe.Add(a, uint32(b)+152))
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	x = *(*int32)(unsafe.Add(a, uint32(g+l1)))
	h = g + x
	K = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[2])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = K
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	l = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[3]))))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	D = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	E = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	Fn9870(m, b+128, b+64, b+48, b+32)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if 1 < uint64(n+-1) {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	e = float64(0)
	o = *(*float64)(unsafe.Add(a, uint32(b)+128))
	i = base.F64_gt(o, e) | base.F64_lt(o, e)
	if i != 0 {
		goto g
	}
	p = float64(1)
h:
	*(*float64)(unsafe.Add(a, uint32(l0))) = p
	if i == 0 {
		goto b
	}
d:
	m.G0 = b + 2224
	return
a:
	return
b:
	r = float64(1)
	if base.I32_wrap_i64(d) == 72 {
		f = r
		goto e
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn9872(m, b+96, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if A != 0 {
		f = r
		goto e
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+96))
	if base.I32_trunc_sat_f64_u(L) != 0 {
		goto i
	}
	s = float64(0)
j:
	f = s
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	goto d
f:
	if n == 0 {
		goto b
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	j = Fn10003(m, b+16)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if j != 0 {
		goto k
	}
	q = float64(1)
l:
	*(*float64)(unsafe.Add(a, uint32(l0))) = q
	if j != 0 {
		goto d
	}
	goto b
g:
	p = e
	goto h
k:
	q = float64(0)
	goto l
i:
	s = float64(1)
	goto j
}
func Fn8463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, b, n, o, e, d, p, q, r, s, t, f, u int32
	var v, w float64
	var g, x, y, z, h, i, A, B, C, D, E, F, G, H, I, J int64
	var K, L, j, c, N, O, P, k int64
	l = m.G0
	b = l - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(n-(b+304)) < 131073 {
		goto b
	}
	Fn8678(m, b+304)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	d = e + l1
	v = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = v
	g = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	x = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = x
	Fn10157(m, b+272, b+176, 376, 2975136)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = z
	Fn8763(m, b+240, b+160)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = h
	i = 4687677939947405312
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	A = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	Fn9218(m, b+256, b+144, b+128, b+112)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	Fn9876(m, b+208, b+96, b+80, b+64, b+48)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	f = e + t
	j = int64(*(*uint8)(unsafe.Add(a, uint32(f)+128)))
	w = *(*float64)(unsafe.Add(a, uint32(f)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = w
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	N = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	Fn9870(m, b+208, b+32, b+16, b)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		k = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
		*(*int64)(unsafe.Add(a, uint32(l0))) = k
		m.G0 = b + 2352
		return
	}
a:
	return
}
func Fn8584(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, b, p, q, e, c, d, r, f, s, t, u, v, w, x, y int32
	var g, h, i, z, j, k, A, B, C, D, E, F, G, H, l, I int64
	var J, K, L, n int64
	var N, O, P float64
	o = m.G0
	b = o - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(p-(b+192)) < 131073 {
		goto b
	}
	Fn8678(m, b+192)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	c = Fn10114(m, l1, 1)
	a = m.M
	d = e + c
	N = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = N
	h = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(h)
	if uint32(base.I32_wrap_i64(h)) < 3 {
		goto c
	}
	Fn10056(m, c)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	f = e + r
	O = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[59])))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = O
	i = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[60]))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	z = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = z
	Fn10157(m, b+160, b+112, 127168, 5602704)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	A = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	Fn9876(m, b+128, b+96, b+80, b+64, b+48)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	Fn10157(m, b+128, b+32, 721928, 5602776)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l
	P = *(*float64)(unsafe.Add(a, uint32(b)+128))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = P
	v = *(*int32)(unsafe.Add(a, _consts[14]))
	w = Fn10113(m, v+6283, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(w)
	if base.I32_wrap_i64(l) != 0 {
		goto d
	}
	Fn10017(m, 42, 96824)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	I = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	Fn9166(m, b+144, b+16, 244040, b, 5604792, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	m.G0 = b + 2240
	return
}
func Fn8623(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, b, p, q, e, c, d, r, f, s, t, u, v, w, x, y int32
	var g, h, i, z, j, k, A, B, C, D, E, F, G, H, l, I int64
	var J, K, L, n int64
	var N, O, P float64
	o = m.G0
	b = o - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(p-(b+192)) < 131073 {
		goto b
	}
	Fn8678(m, b+192)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	c = Fn10114(m, l1, 1)
	a = m.M
	d = e + c
	N = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = N
	h = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(h)
	if uint32(base.I32_wrap_i64(h)) < 3 {
		goto c
	}
	Fn10056(m, c)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	f = e + r
	O = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[75])))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = O
	i = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[76]))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	z = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = z
	Fn10157(m, b+160, b+112, 127168, 5555184)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	A = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	Fn9876(m, b+128, b+96, b+80, b+64, b+48)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	Fn10157(m, b+128, b+32, 721928, 5555256)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l
	P = *(*float64)(unsafe.Add(a, uint32(b)+128))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = P
	v = *(*int32)(unsafe.Add(a, _consts[14]))
	w = Fn10113(m, v+6140, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(w)
	if base.I32_wrap_i64(l) != 0 {
		goto d
	}
	Fn10017(m, 42, 96824)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	I = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	Fn9166(m, b+144, b+16, 721656, b, 5556048, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	m.G0 = b + 2240
	return
}
func Fn8662(m *base.Module, l0 float64) float64 {
	s := m.M
	var r, g, k, l int32
	var a, e int64
	var f, n, o, b, p, h, i, q, j, c, d float64
	r = m.G0
	g = r - 16
	m.G0 = g
	a = base.I64_reinterpret_f64(l0)
	if 4601133429810003968 <= a {
		goto d
	}
	if a != -4616189618054758400 {
		goto e
	}
	d = base.F64_div(l0, float64(0))
a:
	m.G0 = g + 16
	return d
b:
	i = base.F64_div(b, base.F64_add(b, float64(2)))
	q = base.F64_mul(b, base.F64_mul(b, float64(0.5)))
	j = base.F64_mul(i, i)
	c = base.F64_mul(j, j)
	d = base.F64_add(base.F64_mul(h, float64(0.6931471803691238)), base.F64_add(b, base.F64_sub(base.F64_add(base.F64_add(p, base.F64_mul(h, float64(1.9082149292705877e-10))), base.F64_mul(i, base.F64_add(q, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(j, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735))))))), q)))
	goto a
c:
	f = base.F64_add(l0, float64(1))
	e = base.I64_reinterpret_f64(f)
	l = base.I32_wrap_i64(int64(uint64(e)>>32)) + 614242
	if 4847738649376194560 <= uint64(e) {
		o = float64(0)
		goto f
	}
	if 4613551468752928767 < uint64(e) {
		goto g
	}
	n = base.F64_sub(l0, base.F64_add(f, float64(-1)))
h:
	o = base.F64_div(n, f)
f:
	b = base.F64_add(base.F64_reinterpret_i64(base.I64_extend_i32_u(l&1048575+1072079006)<<32|e&4294967295), float64(-1))
	p = o
	h = base.F64_convert_i32_s(int32(uint32(l)>>20) + -1023)
	goto b
e:
	if uint64(a) < 13830554455654793216 {
		goto i
	}
	d = base.F64_div(base.F64_sub(l0, l0), float64(0))
	goto a
d:
	if 9218868437227405311 < uint64(a) {
		d = l0
		goto a
	}
	goto c
i:
	k = base.I32_wrap_i64(int64(uint64(a) >> 32))
	if 2034237439 < uint32(k<<1) {
		goto j
	}
	if k&2146435072 != 0 {
		d = l0
		goto a
	}
	*(*float32)(unsafe.Add(s, uint32(g)+12)) = base.F32_demote_f64(l0)
	d = l0
	goto a
j:
	if 13822319959671308288 <= uint64(a) {
		goto c
	}
	b = l0
	p = float64(0)
	h = float64(0)
	goto b
g:
	n = base.F64_add(base.F64_sub(l0, f), float64(1))
	goto h
}
func Fn8668(m *base.Module, l0 float64) float64 {
	var f int64
	var d int32
	var g, a, h, c, i, j, k, l, e, n, o, p, b, q float64
	f = base.I64_reinterpret_f64(l0)
	d = base.I32_wrap_i64(int64(uint64(f)>>32)) & 2147483647
	if uint32(d) < 1072693248 {
		goto b
	}
	if d+-1072693248|base.I32_wrap_i64(f) != 0 {
		goto c
	}
	return base.F64_add(base.F64_mul(l0, float64(1.5707963267948966)), float64(7.52316384526264e-37))
b:
	if uint32(d) < 1071644672 {
		goto d
	}
	g = float64(1)
	a = base.F64_mul(base.F64_sub(g, base.F64_abs(l0)), float64(0.5))
	h = base.F64_div(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), g))
	c = base.F64_sqrt(a)
	if uint32(d) <= 1072640818 {
		goto e
	}
	i = base.F64_add(c, base.F64_mul(c, h))
	j = base.F64_sub(float64(1.5707963267948966), base.F64_add(base.F64_add(i, i), float64(-6.123233995736766e-17)))
	if f < 0 {
		goto f
	}
	k = j
g:
	return k
c:
	return base.F64_div(float64(0), base.F64_sub(l0, l0))
a:
	return q
d:
	if uint32(d+-1048576) < 1044381696 {
		q = l0
		goto a
	}
	b = base.F64_mul(l0, l0)
	return base.F64_add(l0, base.F64_mul(l0, base.F64_div(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), float64(1)))))
e:
	l = float64(0.7853981633974483)
	e = base.F64_reinterpret_i64(base.I64_reinterpret_f64(c) & -4294967296)
	n = base.F64_div(base.F64_sub(a, base.F64_mul(e, e)), base.F64_add(c, e))
	o = base.F64_add(base.F64_add(base.F64_sub(l, base.F64_add(e, e)), base.F64_sub(base.F64_sub(float64(6.123233995736766e-17), base.F64_add(n, n)), base.F64_mul(base.F64_add(c, c), h))), l)
	if f < 0 {
		goto h
	}
	p = o
i:
	q = p
	goto a
f:
	k = base.F64_neg(j)
	goto g
h:
	p = base.F64_neg(o)
	goto i
}
func Fn8800(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, c, o, p, q, e, r, d, f, s, t, g, h, i, j int32
	var u, v, w, x int32
	var y, z, A, B, k, l float64
	var C, D, E, F, G, H, I, J, K, L, N, O, P, Q, R, S int64
	var T, U, V, W, X, Y int64
	n = m.G0
	b = n - 160
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c&-129 == 67 {
		goto b
	}
	if c < 6 {
		goto b
	}
	y = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(c == 7)&base.B2i32(base.I32_trunc_sat_f64_u(y) == 0) != 0 {
		goto b
	}
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if C&4294967167 == 67 {
		goto e
	}
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if D&4294967167 != 67 {
		goto f
	}
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = F
g:
	I = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l2))) = J
e:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p != 9 {
		goto c
	}
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	Fn8793(m, b+144, b+96)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+144))
	if base.F64_eq(z, float64(0)) != 0 {
		goto c
	}
	e = 0
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	A = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = r + base.I32_trunc_sat_f64_u(A)
	f = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if s == e {
		goto h
	}
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
	Fn9569(m, l0, b+48, b+32, 1, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	m.G0 = b + 160
	return
b:
	Fn10017(m, 42, 45128)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = H
	Fn9072(m, b+144, b+112)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto g
	}
a:
	return
c:
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Y
	Fn9580(m, b+128, b+80, b+64)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	B = *(*float64)(unsafe.Add(a, uint32(b)+128))
	if base.I32_trunc_sat_f64_u(B) != 0 {
		goto i
	}
	k = float64(0)
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if w == 7 {
		goto k
	}
	l = float64(1)
l:
	*(*float64)(unsafe.Add(a, uint32(l0))) = l
	goto d
h:
	if f&33 == 0 {
		j = e
		goto m
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	h = 0
	if h < g {
		goto n
	}
	i = h
o:
	j = i
m:
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	Fn8839(m, l0, b+16, b, 1, j)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto d
n:
	i = g
	goto o
i:
	k = float64(1)
	goto j
k:
	l = k
	goto l
}
func Fn8806(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, f, g, h, i, j, k, l, n, o, p, q, r, s, t int64
	var c, u, v, w, x, y, z, A, B, C, D int64
	var E, b, F, G, H, I, J, K, L, N, O, P int32
	d = 0
	E = m.G0
	b = E - 240
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	e = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if e&4294967167 != 67 {
		goto b
	}
	f = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	g = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = g
c:
	j = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l1))) = k
	G = *(*int32)(unsafe.Add(a, _consts[77]))
	if G != 12 {
		goto d
	}
	l = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	n = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = p
	H = Fn8755(m, b+144, b+128)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == -1 {
		goto e
	}
	q = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	r = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	Fn8757(m, l0, b+112, b+96)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
f:
	m.G0 = b + 240
	return
b:
	h = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = i
	Fn9072(m, b+224, b+160)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		goto c
	}
a:
	return
g:
	Fn10017(m, 42, 46320)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn10017(m, 42, 26336)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	Fn9405(m, b+208, b+80, b+64, b+48)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, _consts[77]))
	if L != 12 {
		goto g
	}
	w = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	x = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	A = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	Fn8823(m, b+224, b+32, b+16, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	goto f
}
func Fn8814(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var o, b, p, c, d, e, g, q, r, f, h, s, t, u, v int32
	var w, x, i, j, y, z float64
	var A, B, C, D, k, E, F, l, n, G, H, I, J, K, L int64
	o = m.G0
	b = o - 160
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p == 0 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if c&-129 == 67 {
		goto c
	}
	if c < 6 {
		goto c
	}
	w = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(c == 7)&base.B2i32(base.I32_trunc_sat_f64_u(w) == 0) != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if d&-129 == 67 {
		goto d
	}
	if d < 6 {
		goto d
	}
	x = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.B2i32(d == 7)&base.B2i32(base.I32_trunc_sat_f64_u(x) == 0) != 0 {
		goto d
	}
	e = Fn10106(m, 0, 2)
	a = m.M
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	g = b + 144
	Fn10120(m, g, e, b+96)
	a = m.M
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	Fn10120(m, g, e, b+80)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 33
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(e)
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(k+-1) {
		goto g
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)))
	j = float64(0)
	if base.F64_gt(i, j)|base.F64_lt(i, j) == 1 {
		goto e
	}
a:
	m.G0 = b + 160
	return
d:
	Fn10017(m, 42, 25800)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn10017(m, 42, 25744)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 25704)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	y = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(y) == 87840 {
		goto a
	}
	l = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = l
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	Fn9303(m, b+144, b+48, b+32, 132808088)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if f&-129 == 67 {
		goto a
	}
	if f < 6 {
		goto a
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+144))
	h = 0
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(z) != h) == h {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	Fn9306(m, b+112, b+16, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto a
g:
	if k == 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	q = Fn10003(m, b+64)
	a = m.M
	if q == 0 {
		goto a
	}
	goto e
b:
	return
}
func Fn8850(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var az, b, d, J, K, aA, aB, aC, L, aD, aE, N, O, q, r, s int32
	var P, t, Q, e, R, S, u, aF, T, i, v, c, aG, aH, aI, aJ int32
	var aK, aL, aM, f, U, V, W, X, Y, w, x, Z, aa, ab, y, z int32
	var A, ac, ad, B, ae, af, ag, C, D, E, ah, ai, F, aj, G, ak int32
	var H, al, I, am, an, ao, ap, j, aN, aq, aO, ar, k, l, as, at int32
	var n int32
	var o, au, av, aP, p, aw, ax int64
	var ay, g, h float64
	az = m.G0
	b = az - 64
	m.G0 = b
	if l1 != 0 {
		goto f
	}
	d = 35129984
a:
	o = *(*int64)(unsafe.Add(a, uint32(d)+8))
	ay = *(*float64)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = au
	av = 1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = au
	aP = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aP
	J = Fn10151(m, b+16, b)
	a = m.M
	if J != 2 {
		L = J
		goto g
	}
	if base.I32_wrap_i64(o) == 2 {
		goto b
	}
	if o&4294967167 != 67 {
		goto b
	}
	K = base.I32_trunc_sat_f64_u(ay)
	if K == 0 {
		goto h
	}
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+K)))
	L = base.B2i32(aC == aA)
g:
	if L == 0 {
		goto b
	}
h:
	aD = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = aD
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	if l1 == 2 {
		goto i
	}
	N = 22740
j:
	if l1 == 1 {
		goto k
	}
	O = N
l:
	if l1 != 0 {
		goto m
	}
	q = 20348
n:
	r = 0
	s = r
	P = r
	t = r
o:
	Q = int32(*(*int8)(unsafe.Add(a, uint32(aE+q+s))))
	e = int32(int64(Q&127<<(uint(t)%32)) | int64(P))
	R = s + 1
	if Q < 0 {
		s = R
		P = e
		t = t + 7
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = R
	S = b + 48
	u = e << 4
	if uint32(u) < 8193 {
		goto p
	}
	aF = Fn10019(m, u, 0)
	a = m.M
	f = aF
c:
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = 195
	U = 2147483647
	if uint32(f) < uint32(U) {
		goto q
	}
	V = U
r:
	*(*float64)(unsafe.Add(a, uint32(S))) = base.F64_convert_i32_u(V)
	p = *(*int64)(unsafe.Add(a, uint32(b)+56))
	W = b + 48
	g = *(*float64)(unsafe.Add(a, uint32(b)+48))
	if e < 1 {
		goto s
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	w = Y + q
	x = X
	Z = X
t:
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[79]))
	y = aa
	z = ab
	A = w + 2 + ab
	ac = aa
u:
	ad = 1
	B = z + ad
	ae = int32(*(*int8)(unsafe.Add(a, uint32(w+z))))
	af = int32(int64(ae&127<<(uint(y)%32)) | int64(ac))
	if ae < 0 {
		y = y + 7
		z = B
		A = A + ad
		ac = af
		goto u
	}
	ag = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = B
	C = B
	D = ag
	E = A
	ah = ag
v:
	ai = 1
	F = C + ai
	aj = int32(*(*int8)(unsafe.Add(a, uint32(w+C))))
	G = int32(int64(aj&127<<(uint(D)%32)) | int64(ah))
	if aj < 0 {
		C = F
		D = D + 7
		E = E + ai
		ah = G
		goto v
	}
	ak = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = F
	H = E
	al = F
	I = ak
	am = ak
w:
	an = 1
	ao = al + an
	ap = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	j = int32(int64(ap&127<<(uint(I)%32)) | int64(am))
	if ap < 0 {
		H = H + an
		al = ao
		I = I + 7
		am = j
		goto w
	}
	aN = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = ao
	if j&1 == aN {
		goto x
	}
	aq = 1
	h = base.F64_neg(base.F64_convert_i32_s((j + aq) >> (uint(aq) % 32)))
y:
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto e
	}
	ar = base.I32_trunc_sat_f64_s(h)
z:
	k = Y + base.I32_trunc_sat_f64_u(g) + x<<4
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ar
	l = 1
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = G&l + l
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = G >> (uint(l) % 32)
	as = af + Z
	*(*int32)(unsafe.Add(a, uint32(k))) = as
	at = x + l
	if at != e {
		x = at
		Z = as
		goto t
	}
s:
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = aw
	*(*int64)(unsafe.Add(a, uint32(W))) = aw
	if l1 != 0 {
		goto A
	}
	*(*int64)(unsafe.Add(a, _consts[81])) = p
	*(*float64)(unsafe.Add(a, _consts[82])) = g
	n = 35132232
d:
	*(*int32)(unsafe.Add(a, uint32(n))) = e
b:
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ax
	*(*int64)(unsafe.Add(a, uint32(l0))) = ax
	m.G0 = b + 64
	return
f:
	switch l1 + -1 {
	case 0:
		d = 35130000
		goto a
	case 1:
		goto B
	default:
	}
	d = 35130032
	goto a
B:
	d = 35130016
	goto a
i:
	N = 21836
	goto j
k:
	O = 21156
	goto l
m:
	q = O
	goto n
p:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u+7)>>3))+uint32(_consts[80]))))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(T<<1)+uint32(_consts[63]))))
	v = T * 12
	c = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[64])))
	aG = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[65])))
	if uint32(aG) <= uint32(c) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[64]))) = c + i
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[66]))
	aJ = 254
	*(*uint8)(unsafe.Add(a, uint32(aI+int32(uint32(c)>>4)))) = uint8(aJ)
	if i == aH {
		f = c
		goto c
	}
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, aL+c, aK, i)
	f = c
	goto c
C:
	aM = Fn10019(m, i, 0)
	a = m.M
	f = aM
	goto c
q:
	V = f
	goto r
x:
	h = base.F64_convert_i32_s(j >> 1)
	goto y
e:
	aO = Fn10005(m, h)
	a = m.M
	ar = aO
	goto z
A:
	switch l1 + -1 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
	*(*int64)(unsafe.Add(a, _consts[83])) = p
	*(*float64)(unsafe.Add(a, _consts[84])) = g
	n = 35132244
	goto d
E:
	*(*int64)(unsafe.Add(a, _consts[85])) = p
	*(*float64)(unsafe.Add(a, _consts[86])) = g
	n = 35132240
	goto d
D:
	*(*int64)(unsafe.Add(a, _consts[87])) = p
	*(*float64)(unsafe.Add(a, _consts[88])) = g
	n = 35132236
	goto d
}
func Fn8894(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, G, c, r, H, I, J, s, K, L, N, O int64
	var P, b, h, t, u, v, j, g, Q, R, w, x, d, k, l, i int32
	var y, z, A, n, B, o, C, e, S, T, U, D, V, E, F int32
	var W, X, f, p, Y float64
	q = 0
	P = m.G0
	b = P - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	W = *(*float64)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(W))))
	X = *(*float64)(unsafe.Add(a, uint32(l1)))
	u = base.I32_trunc_sat_f64_u(X)
	if t == u {
		F = l2
		goto e
	}
	v = u
	j = l2
f:
	g = h + v
	Q = *(*int32)(unsafe.Add(a, uint32(g)+4))
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	f = base.F64_add(base.F64_convert_i32_u(R), float64(-1))
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto c
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto c
	}
	d = base.I32_trunc_sat_f64_s(f)
g:
	if j < d {
		goto h
	}
	k = d
i:
	if 1 <= k {
		goto j
	}
	o = 0
k:
	p = base.F64_convert_i32_s(d)
	if -1 < d {
		e = d
		goto l
	}
	if base.F64_gt(p, float64(0)) != 0 {
		goto m
	}
	C = 0
n:
	e = C
l:
	if 2147483646 < uint32(e) {
		goto d
	}
	if base.F64_ne(p, base.F64_convert_i32_u(e)) != 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(S) <= uint32(e) {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(T) <= uint32(e) {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = *(*int64)(unsafe.Add(a, uint32(h+U+e<<3)))
	if c == 0 {
		goto a
	}
	if 18444492273895866367 < uint64(c) {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
b:
	K = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
p:
	N = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l1))) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = O
	Y = *(*float64)(unsafe.Add(a, uint32(l1)))
	E = base.I32_trunc_sat_f64_u(Y)
	if t != E {
		v = E
		j = o
		goto f
	}
	F = o
e:
	m.G0 = b + 80
	return F
c:
	if base.F64_lt(f, float64(0)) != 0 {
		goto q
	}
	w = 2147483647
r:
	if base.F64_ne(f, f) != 0 {
		goto s
	}
	x = w
t:
	d = x
	goto g
q:
	w = -2147483648
	goto r
s:
	x = 0
	goto t
j:
	l = h + Q
	i = 0
	y = k
u:
	z = i + 1
	if z < i {
		goto v
	}
	A = z
w:
	G = *(*int64)(unsafe.Add(a, uint32(l)))
	if G == -1 {
		goto x
	}
	n = A
y:
	B = y + -1
	if B != 0 {
		l = l + 8
		i = n
		y = B
		goto u
	}
	o = n
	goto k
h:
	k = j
	goto i
v:
	A = 2147483647
	goto w
x:
	n = i
	goto y
m:
	C = -1
	goto n
a:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	goto b
d:
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = p
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	Fn9290(m, b+64, b+16, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto z
	}
	goto p
o:
	if c&4398046511104 != 0 {
		D = b + 48
		*(*int64)(unsafe.Add(a, uint32(D)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(D))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto b
z:
	return 0
}
func Fn8950(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, b, y, z, A, f, d, B, p, g, h, i, C, D, E, e int32
	var j, q, r, F, k, l, s, t, G, H, I, J int32
	var u, v, K, L, N, c, w, n, o, O, P, Q, R, S, T int64
	var U float64
	x = m.G0
	b = x - 160
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if y != 11 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z != 0 {
		goto d
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l3))) = u
d:
	A = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if A != 6 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	U = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = f + base.I32_trunc_sat_f64_u(U)
	B = *(*int32)(unsafe.Add(a, uint32(d)+20))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	g = B
	h = p
	i = p
f:
	if h != i {
		goto g
	}
	e = g
	j = h
h:
	q = f + j
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r <= e {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(q)+4))
	k = e
	l = f + (F + e<<3)
j:
	c = *(*int64)(unsafe.Add(a, uint32(l)))
	if c != -1 {
		goto k
	}
	s = k + 1
	if r != s {
		k = s
		l = l + 8
		goto j
	}
i:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	m.G0 = b + 160
	return
e:
	Fn10017(m, 42, 47456)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn10017(m, 42, 47400)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_s(i)
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	C = Fn8894(m, b+96, b+80, g)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		E = *(*int32)(unsafe.Add(a, uint32(d)))
		e = C
		j = E
		goto h
	}
a:
	return
k:
	if 18444492273895866367 < uint64(c) {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
b:
	n = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = o
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	Fn9933(m, b+112, b+64, b+48, b+32, b+16, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	g = k + 1
	h = H
	i = j
	goto f
l:
	if c&4398046511104 != 0 {
		t = b + 112
		*(*int64)(unsafe.Add(a, uint32(t)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(t))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto b
}
func Fn9034(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var L, b, o, N, O, P, p, q, Q, R, r, S, c, T, s, t int32
	var u, v, w, x, f, y, g, U, V, z, A, B, C, h, D int32
	var W, X, e, E, i, Y, F, G, j, H, d float64
	var Z, k, I, l, aa, ab, J, K, n int64
	_ = U
	L = m.G0
	b = L - 48
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 != o {
		goto c
	}
	if l2 != 72 {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	W = *(*float64)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(N+base.I32_trunc_sat_f64_u(W))+12))
	p = O
h:
	if p != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
d:
	m.G0 = b + 48
	return
c:
	if o != 7 {
		goto b
	}
	X = *(*float64)(unsafe.Add(a, uint32(l1)))
	q = base.I32_trunc_sat_f64_u(X)
	if q == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q+q)+5)))
	if R != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
g:
	P = *(*int32)(unsafe.Add(a, uint32(int32(uint32(l2)>>3)&28)+uint32(_consts[89])))
	p = int32(uint32(P)>>(uint(l2)%32)) & 1
	goto h
b:
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	e = float64(0)
	r = base.I32_wrap_i64(k)
	if r&-129 == 67 {
		d = e
		goto a
	}
	if r < 6 {
		d = e
		goto a
	}
	I = k & 4294967295
	E = *(*float64)(unsafe.Add(a, uint32(b)+16))
	if base.B2i32(I == 7)&base.B2i32(base.I32_trunc_sat_f64_u(E) == 0) != 0 {
		d = e
		goto a
	}
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	l = I
	i = E
e:
	c = base.I32_wrap_i64(l)
	T = base.B2i32(c == 7)
	if T == 0 {
		goto i
	}
	s = base.I32_trunc_sat_f64_u(i)
	t = 2147483647
	if uint32(s) < uint32(t) {
		goto j
	}
	u = t
k:
	f = u
l:
	if f == 0 {
		goto m
	}
	y = S + f
	g = int32(*(*uint8)(unsafe.Add(a, uint32(y)+5)))
	if g != 0 {
		goto n
	}
m:
	U = base.B2i32(l2 == c)
	if l2 == c {
		goto f
	}
	if c == 7 {
		goto f
	}
	Fn9435(m, b+16, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto o
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+16))
	z = base.I32_trunc_sat_f64_u(F)
	A = 2147483647
	if uint32(z) < uint32(A) {
		goto p
	}
	B = A
q:
	J = *(*int64)(unsafe.Add(a, uint32(b)+24))
	h = B
	D = base.I32_wrap_i64(J)
	n = J
	j = F
r:
	if h == 0 {
		d = e
		goto a
	}
	if h != l3 {
		l = n
		i = j
		goto e
	}
	if D != 7 {
		l = n
		i = j
		goto e
	}
	d = float64(1)
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	goto d
f:
	if l2 == c {
		goto s
	}
	H = float64(0)
t:
	d = H
	goto a
i:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	Fn8778(m, b+32, b)
	a = m.M
	Y = *(*float64)(unsafe.Add(a, uint32(b)+32))
	v = base.I32_trunc_sat_f64_u(Y)
	w = 2147483647
	if uint32(v) < uint32(w) {
		goto u
	}
	x = w
v:
	f = x
	goto l
j:
	u = s
	goto k
u:
	x = v
	goto v
n:
	K = base.I64_extend_i32_u(g)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = K
	C = *(*int32)(unsafe.Add(a, uint32(y)+8))
	G = base.F64_convert_i32_s(C)
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = G
	h = C
	D = g
	n = K
	j = G
	goto r
o:
	return
p:
	B = z
	goto q
s:
	H = float64(1)
	goto t
}
func Fn9144(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, k, l, n, o, p, q, r, s, t, u, v, w, x, y, c int64
	var z, A, B, C int64
	var D, b, e, h, i, E, F, G, H, I, J, K, f, L int32
	var N, O, P, d, j float64
	g = 0
	D = m.G0
	b = D - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e&-129 == 67 {
		goto b
	}
	if e < 6 {
		goto b
	}
	N = *(*float64)(unsafe.Add(a, uint32(l1)))
	h = base.I32_trunc_sat_f64_u(N)
	i = 0
	if base.B2i32(e == 7)&base.B2i32(h == i) == i {
		goto e
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
c:
	m.G0 = b + 160
	return
e:
	if e != 72 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	F = *(*int32)(unsafe.Add(a, uint32(E+h)+12))
	if F != 0 {
		goto g
	}
	Fn9435(m, b+128, 72)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	n = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	o = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	Fn9290(m, b+144, b+48, b+32)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
h:
	t = *(*int64)(unsafe.Add(a, uint32(b)+152))
	O = *(*float64)(unsafe.Add(a, uint32(b)+144))
	c = t
	d = O
i:
	if base.I32_wrap_i64(c) != 0 {
		goto j
	}
	if base.I32_trunc_sat_f64_u(d) == 0 {
		goto k
	}
j:
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	if 1 < uint64(c+-1) {
		goto l
	}
	j = float64(0)
	f = base.F64_gt(d, j) | base.F64_lt(d, j)
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(f)
	goto c
f:
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = v
	w = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	x = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	Fn9290(m, b+128, b+112, b+96)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+136))
	P = *(*float64)(unsafe.Add(a, uint32(b)+128))
	c = y
	d = P
	goto i
g:
	p = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	r = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	s = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	Fn9290(m, b+144, b+80, b+64)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		goto h
	}
a:
	return
k:
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	Fn8719(m, l0, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto c
l:
	if base.B2i32(c == 0) != 0 {
		f = 0
		goto d
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	K = Fn10003(m, b+16)
	a = m.M
	f = K
	goto d
}
func Fn9257(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aB, aC, b, E, c, aD, aE, w, F, G, aF, H, I, J, aG, aH int32
	var d, aI, K, x, aJ, L, e, aK, N, O, aL, aM, P, y, aN, f int32
	var aO, Q, z, aP, R, g, aQ, S, T, aR, aS, q, aT, r, U, s int32
	var t, V, A, u, W, X, Y, Z, aU, aa, aV, ab, aW, aX, h, aY int32
	var ac, B, aZ, ad, i, a0, ae, af, a1, a2, a3, ag, ah, a4, ai, a5 int32
	var j, aj, C, a6, ak, k, a7, al, am, a8, a9, ba, bb, an, D int32
	var bc, l, ao, ap, bd, n, aq, ar, be, bf, bg, o, as, at, bh, p float64
	var au, av, bi float64
	var bj, aw, bk, ax, v, bl, ay, bm, az, aA int64
	_, _, _, _, _, _, _, _, _, _, _, _ = aD, aG, aL, aM, aR, aS, aW, a1, a2, a4, a8, a9
	aB = 0
	aC = m.G0
	b = aC - 16
	m.G0 = b
	E = l2 + l1
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aD = base.B2i32(l2 < 1)
	if l2 < 1 {
		J = aB
		goto i
	}
	aE = 0
	bc = *(*float64)(unsafe.Add(a, _consts[92]))
	w = base.I32_trunc_sat_f64_u(bc) + l1<<3 + c + 4
	F = aE
	G = l1
j:
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	H = F + base.B2i32(255 < aF)
	I = G + 1
	if I < E {
		w = w + 8
		F = H
		G = I
		goto j
	}
	J = H
i:
	aG = 0
	aH = m.G0
	d = aH - 16
	m.G0 = d
	aI = *(*int32)(unsafe.Add(a, _consts[93]))
	K = aI + 2
	x = *(*int32)(unsafe.Add(a, _consts[94]))
	if K <= x {
		goto k
	}
	if x != 0 {
		goto l
	}
	l = float64(4096)
m:
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto a
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto a
	}
	L = base.I32_trunc_sat_f64_s(l)
n:
	e = L
o:
	if e < K {
		e = e << 1
		goto o
	}
	Fn8829(m, d, e)
	a = m.M
	bj = *(*int64)(unsafe.Add(a, uint32(d)+8))
	ao = *(*float64)(unsafe.Add(a, uint32(d)))
	ap = *(*float64)(unsafe.Add(a, _consts[95]))
	if base.F64_eq(ap, float64(0)) != 0 {
		goto b
	}
	aK = 0
	N = *(*int32)(unsafe.Add(a, _consts[93]))
	if N == aK {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, O+base.I32_trunc_sat_f64_u(ao), O+base.I32_trunc_sat_f64_u(ap), N)
b:
	*(*int64)(unsafe.Add(a, _consts[96])) = bj
	aL = 0
	*(*float64)(unsafe.Add(a, _consts[95])) = ao
	*(*int32)(unsafe.Add(a, _consts[94])) = e
k:
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aw
	*(*int64)(unsafe.Add(a, uint32(b))) = aw
	m.G0 = d + 16
	aM = 0
	P = *(*int32)(unsafe.Add(a, _consts[93]))
	y = P + 2
	*(*int32)(unsafe.Add(a, _consts[93])) = y
	bd = *(*float64)(unsafe.Add(a, _consts[95]))
	*(*uint16)(unsafe.Add(a, uint32(P+(c+base.I32_trunc_sat_f64_u(bd))))) = uint16(J)
	aN = m.G0
	f = aN - 16
	m.G0 = f
	aO = *(*int32)(unsafe.Add(a, _consts[93]))
	Q = aO + 32
	z = *(*int32)(unsafe.Add(a, _consts[94]))
	if Q <= z {
		goto p
	}
	if z != 0 {
		goto q
	}
	n = float64(4096)
r:
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto c
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto c
	}
	R = base.I32_trunc_sat_f64_s(n)
s:
	g = R
t:
	if g < Q {
		g = g << 1
		goto t
	}
	Fn8829(m, f, g)
	a = m.M
	bk = *(*int64)(unsafe.Add(a, uint32(f)+8))
	aq = *(*float64)(unsafe.Add(a, uint32(f)))
	ar = *(*float64)(unsafe.Add(a, _consts[95]))
	if base.F64_eq(ar, float64(0)) != 0 {
		goto d
	}
	aQ = 0
	S = *(*int32)(unsafe.Add(a, _consts[93]))
	if S == aQ {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, T+base.I32_trunc_sat_f64_u(aq), T+base.I32_trunc_sat_f64_u(ar), S)
d:
	*(*int64)(unsafe.Add(a, _consts[96])) = bk
	aR = 0
	*(*float64)(unsafe.Add(a, _consts[95])) = aq
	*(*int32)(unsafe.Add(a, _consts[94])) = g
p:
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ax
	*(*int64)(unsafe.Add(a, uint32(b))) = ax
	m.G0 = f + 16
	aS = 0
	be = *(*float64)(unsafe.Add(a, _consts[95]))
	q = c + base.I32_trunc_sat_f64_u(be) + y
	v = 0
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(q))) = v
	aT = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, _consts[93])) = aT + 32
	if l2 < 1 {
		goto u
	}
	r = l1
v:
	bf = *(*float64)(unsafe.Add(a, _consts[92]))
	U = c + base.I32_trunc_sat_f64_u(bf) + r<<3
	s = *(*int32)(unsafe.Add(a, uint32(U)))
	t = *(*int32)(unsafe.Add(a, uint32(U)+4))
	V = 255
	if t < V {
		goto w
	}
	A = V
x:
	if A < s {
		goto y
	}
	u = s
z:
	bg = *(*float64)(unsafe.Add(a, _consts[95]))
	W = u>>3 + y + base.I32_trunc_sat_f64_u(bg)
	X = 2147483647
	if uint32(W) < uint32(X) {
		goto A
	}
	Y = X
B:
	Z = c + Y
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	aa = 1
	aV = int32(int64(aU) | int64(aa<<(uint(u&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(aV)
	ab = u + aa
	if A+1 != ab {
		u = ab
		goto z
	}
y:
	if t < 256 {
		goto C
	}
	aW = 0
	aX = m.G0
	h = aX - 16
	m.G0 = h
	aY = *(*int32)(unsafe.Add(a, _consts[93]))
	ac = aY + 4
	B = *(*int32)(unsafe.Add(a, _consts[94]))
	if ac <= B {
		goto D
	}
	if B != 0 {
		goto E
	}
	o = float64(4096)
F:
	if base.F64_gt(o, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(o, float64(2.147483648e+09)) == 0 {
		goto e
	}
	ad = base.I32_trunc_sat_f64_s(o)
G:
	i = ad
H:
	if i < ac {
		i = i << 1
		goto H
	}
	Fn8829(m, h, i)
	a = m.M
	bl = *(*int64)(unsafe.Add(a, uint32(h)+8))
	as = *(*float64)(unsafe.Add(a, uint32(h)))
	at = *(*float64)(unsafe.Add(a, _consts[95]))
	if base.F64_eq(at, float64(0)) != 0 {
		goto f
	}
	a0 = 0
	ae = *(*int32)(unsafe.Add(a, _consts[93]))
	if ae == a0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, af+base.I32_trunc_sat_f64_u(as), af+base.I32_trunc_sat_f64_u(at), ae)
f:
	*(*int64)(unsafe.Add(a, _consts[96])) = bl
	a1 = 0
	*(*float64)(unsafe.Add(a, _consts[95])) = as
	*(*int32)(unsafe.Add(a, _consts[94])) = i
D:
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ay
	*(*int64)(unsafe.Add(a, uint32(b))) = ay
	m.G0 = h + 16
	a2 = 0
	bh = *(*float64)(unsafe.Add(a, _consts[95]))
	a3 = *(*int32)(unsafe.Add(a, _consts[93]))
	ag = 256
	if ag < s {
		goto I
	}
	ah = ag
J:
	*(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bh)+a3))) = ah
	a4 = 0
	ai = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, _consts[93])) = ai + 4
	a5 = m.G0
	j = a5 - 16
	m.G0 = j
	aj = ai + 8
	C = *(*int32)(unsafe.Add(a, _consts[94]))
	if aj <= C {
		goto K
	}
	if C != 0 {
		goto L
	}
	p = float64(4096)
M:
	if base.F64_gt(p, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(p, float64(2.147483648e+09)) == 0 {
		goto g
	}
	ak = base.I32_trunc_sat_f64_s(p)
N:
	k = ak
O:
	if k < aj {
		k = k << 1
		goto O
	}
	Fn8829(m, j, k)
	a = m.M
	bm = *(*int64)(unsafe.Add(a, uint32(j)+8))
	au = *(*float64)(unsafe.Add(a, uint32(j)))
	av = *(*float64)(unsafe.Add(a, _consts[95]))
	if base.F64_eq(av, float64(0)) != 0 {
		goto h
	}
	a7 = 0
	al = *(*int32)(unsafe.Add(a, _consts[93]))
	if al == a7 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, am+base.I32_trunc_sat_f64_u(au), am+base.I32_trunc_sat_f64_u(av), al)
h:
	*(*int64)(unsafe.Add(a, _consts[96])) = bm
	a8 = 0
	*(*float64)(unsafe.Add(a, _consts[95])) = au
	*(*int32)(unsafe.Add(a, _consts[94])) = k
K:
	az = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = az
	*(*int64)(unsafe.Add(a, uint32(b))) = az
	m.G0 = j + 16
	a9 = 0
	bi = *(*float64)(unsafe.Add(a, _consts[95]))
	ba = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bi)+ba))) = t
	bb = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, _consts[93])) = bb + 4
C:
	an = r + 1
	if an < r {
		goto P
	}
	D = an
Q:
	if D < E {
		r = D
		goto v
	}
u:
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aA
	*(*int64)(unsafe.Add(a, uint32(l0))) = aA
	m.G0 = b + 16
	return
a:
	aJ = Fn10005(m, l)
	a = m.M
	L = aJ
	goto n
l:
	l = base.F64_convert_i32_s(x)
	goto m
c:
	aP = Fn10005(m, n)
	a = m.M
	R = aP
	goto s
q:
	n = base.F64_convert_i32_s(z)
	goto r
w:
	A = t
	goto x
A:
	Y = W
	goto B
e:
	aZ = Fn10005(m, o)
	a = m.M
	ad = aZ
	goto G
E:
	o = base.F64_convert_i32_s(B)
	goto F
I:
	ah = s
	goto J
g:
	a6 = Fn10005(m, p)
	a = m.M
	ak = a6
	goto N
L:
	p = base.F64_convert_i32_s(C)
	goto M
P:
	D = 2147483647
	goto Q
}
func Fn9437(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, v, w, x, k, y, b, l, z, A, B, C, D, n, d, o int32
	var E, F, G, H, p, g, e, I, J, K, q, r, L, N, O, P int32
	var Q, s, h, R, S, aa, T, i, t, ab, U, u, V, W, f, X int32
	var Y, j, Z int32
	var ac float64
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	v = c + l1
	w = *(*int32)(unsafe.Add(a, uint32(v)+64))
	if w != 0 {
		Z = w
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if x == 5 {
		j = 0
		goto b
	}
	ac = *(*float64)(unsafe.Add(a, uint32(l0)))
	k = base.I32_trunc_sat_f64_u(ac)
	y = 2147483647
	if uint32(k) < uint32(y) {
		goto d
	}
	b = y
e:
	l = *(*int32)(unsafe.Add(a, uint32(c+k)))
	if x != 67 {
		goto f
	}
	z = 1
	A = l << (uint(z) % 32)
	if z <= A {
		goto g
	}
	f = 374761393
a:
	X = (int32(uint32(f)>>15) ^ f) * -2048144777
	Y = (int32(uint32(X)>>13) ^ X) * -1028477379
	j = int32(uint32(Y)>>16) ^ Y
b:
	*(*int32)(unsafe.Add(a, uint32(v)+64)) = j
	Z = j
c:
	return Z
d:
	b = k
	goto e
f:
	s = b + l
	if l < 4 {
		i = b
		t = 374761393
		goto h
	}
	h = b
	R = 374761393
i:
	S = h + 4
	aa = *(*int32)(unsafe.Add(a, uint32(c+4+h)))
	T = base.I32_rotl(aa*-1028477379+R, int32(17)) * 668265263
	if h+8 <= s {
		h = S
		R = T
		goto i
	}
	i = S
	t = T
h:
	if s == i {
		u = t
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+i)+4))
	U = -1
	u = base.I32_rotl(ab&int32(int64(U<<(uint((s-i)<<3)%32))^int64(U))*-1028477379+t, int32(17)) * 668265263
j:
	V = (int32(uint32(u)>>15) ^ u) * -2048144777
	W = (int32(uint32(V)>>13) ^ V) * -1028477379
	j = int32(uint32(W)>>16) ^ W
	goto b
g:
	B = b + A
	C = 0
	D = C
	n = C
	d = b + 2
	o = 374761393
k:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(c+d+2))))
	F = int32(int64(E&255<<(uint(n)%32)) | int64(D))
	G = n + 8
	if G != 32 {
		p = F
		g = G
		e = o
		goto l
	}
	H = 0
	p = H
	g = H
	e = base.I32_rotl(F*-1028477379+o, int32(17)) * 668265263
l:
	I = int32(uint32(E) >> 8)
	if I == 0 {
		q = p
		r = g
		goto m
	}
	J = int32(int64(I<<(uint(g)%32)) | int64(p))
	K = g + 8
	if K == 32 {
		goto n
	}
	q = J
	r = K
m:
	if B <= d {
		goto o
	}
	O = q
	P = r
	Q = e
p:
	D = O
	n = P
	d = d + 2
	o = Q
	goto k
o:
	if r == 0 {
		f = e
		goto a
	}
	f = base.I32_rotl(q*-1028477379+e, int32(17)) * 668265263
	goto a
n:
	L = base.I32_rotl(J*-1028477379+e, int32(17)) * 668265263
	N = 0
	if d < B {
		O = N
		P = N
		Q = L
		goto p
	}
	f = L
	goto a
}
func Fn9462(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bV, b, at, r, au, av, g, aw, c, ax, s, ay, d, az, aA, h int32
	var bW, t, u, aB, v, w, aC, x, aD, aE, aF, aG, aH, y, z, aI int32
	var A, aJ, aK, aL, B, C, aM, D, aN, aO, aP, aQ, aR, aS, aT, i int32
	var bX, E, F, aU, G, H, aV, I, aW, aX, aY, aZ, a0, J, K, a1 int32
	var L, a2, a3, a4, N, O, a5, P, a6, a7, a8, a9, ba, bb, e, bc int32
	var Q, R, bd, f, be, bf, j, bY, S, T, bg, U, V, bh, W, bi int32
	var bj, bk, bl, bm, X, Y, bn, Z, bo, bp, bq, aa, ab, br, ac, bs int32
	var bt, bu, bv, bw, bx, by, k, bZ, ad, ae, bz, af, ag, bA, ah, bB int32
	var bC, bD, bE, bF, ai, aj, bG, ak, bH, bI, bJ, al, am, bK, an, bL int32
	var bM, bN, bO, bP, bQ, b0, ao int32
	var b1, ap, l, b2, aq, n, bR, b3, ar, o, b4, as, p, bS, bT, q float64
	var bU, b5, b6 int64
	bV = m.G0
	b = bV - 32
	m.G0 = b
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	b1 = *(*float64)(unsafe.Add(a, uint32(l1)))
	r = base.I32_trunc_sat_f64_u(b1)
	au = 2147483647
	if uint32(r) < uint32(au) {
		goto i
	}
	av = au
j:
	g = at + av
	aw = *(*int32)(unsafe.Add(a, uint32(at+r)))
	c = l2 + -1
k:
	if c < 0 {
		q = float64(0)
		goto a
	}
	ax = c + -1
	s = int32(*(*uint16)(unsafe.Add(a, uint32(g+c<<1)+4)))
	if c == 0 {
		goto b
	}
	if s&64512 != 56320 {
		goto b
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(g+ax<<1)+4)))
	if ay&64512 != 55296 {
		goto b
	}
	d = s + ay<<10 + -56613888
	az = c + -2
l:
	aA = b + 16
	h = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = h
	bW = *(*int32)(unsafe.Add(a, _consts[0]))
	t = bW + 23788
	u = h
	aB = h
	v = h
m:
	w = u + 1
	aC = int32(*(*int8)(unsafe.Add(a, uint32(t+u))))
	x = int32(int64(aC&127<<(uint(v)%32)) | int64(aB))
	if aC < 0 {
		u = w
		aB = x
		v = v + 7
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = w
	ap = float64(0)
	if x < 1 {
		l = ap
		goto c
	}
	aD = 0
	aE = w
	aF = aD
	aG = aD
n:
	aH = 0
	y = aE
	z = aH
	aI = aH
o:
	A = y + 1
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(t+y))))
	aK = int32(int64(aJ&127<<(uint(z)%32)) | int64(aI))
	if aJ < 0 {
		y = A
		z = z + 7
		aI = aK
		goto o
	}
	aL = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = A
	B = A
	C = aL
	aM = aL
p:
	D = B + 1
	aN = int32(*(*int8)(unsafe.Add(a, uint32(t+B))))
	aO = int32(int64(aN&127<<(uint(C)%32)) | int64(aM))
	if aN < 0 {
		B = D
		C = C + 7
		aM = aO
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = D
	aP = aK + aG
	if d < aP {
		l = ap
		goto c
	}
	aQ = aO + aP
	if aQ < d {
		goto q
	}
	l = float64(1)
c:
	*(*int64)(unsafe.Add(a, uint32(aA)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(aA))) = l
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+16))
	if base.F64_ne(b2, float64(0)) != 0 {
		c = az
		goto k
	}
	aT = b + 16
	i = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = i
	bX = *(*int32)(unsafe.Add(a, _consts[0]))
	E = bX + 23428
	F = i
	aU = i
	G = i
r:
	H = F + 1
	aV = int32(*(*int8)(unsafe.Add(a, uint32(E+F))))
	I = int32(int64(aV&127<<(uint(G)%32)) | int64(aU))
	if aV < 0 {
		F = H
		aU = I
		G = G + 7
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = H
	aq = float64(0)
	if I < 1 {
		n = aq
		goto d
	}
	aW = 0
	aX = H
	aY = aW
	aZ = aW
s:
	a0 = 0
	J = aX
	K = a0
	a1 = a0
t:
	L = J + 1
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(E+J))))
	a3 = int32(int64(a2&127<<(uint(K)%32)) | int64(a1))
	if a2 < 0 {
		J = L
		K = K + 7
		a1 = a3
		goto t
	}
	a4 = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = L
	N = L
	O = a4
	a5 = a4
u:
	P = N + 1
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(E+N))))
	a7 = int32(int64(a6&127<<(uint(O)%32)) | int64(a5))
	if a6 < 0 {
		N = P
		O = O + 7
		a5 = a7
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = P
	a8 = a3 + aZ
	if d < a8 {
		n = aq
		goto d
	}
	a9 = a7 + a8
	if a9 < d {
		goto v
	}
	n = float64(1)
d:
	*(*int64)(unsafe.Add(a, uint32(aT)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(aT))) = n
	bR = float64(0)
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+16))
	if base.F64_eq(b3, bR) != 0 {
		q = bR
		goto a
	}
	e = l2 + 1
w:
	if e < aw {
		goto x
	}
	q = float64(1)
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = q
	m.G0 = b + 32
	return
i:
	av = r
	goto j
b:
	d = s
	az = ax
	goto l
y:
	l = ap
	goto c
q:
	aR = 1
	aS = aF + aR
	if aS != x {
		aE = D
		aF = aS
		aG = aQ + aR
		goto n
	}
	goto y
z:
	n = aq
	goto d
v:
	ba = 1
	bb = aY + ba
	if bb != I {
		aX = P
		aY = bb
		aZ = a9 + ba
		goto s
	}
	goto z
A:
	by = b + 16
	k = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = k
	bZ = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = bZ + 23428
	ae = k
	bz = k
	af = k
B:
	ag = ae + 1
	bA = int32(*(*int8)(unsafe.Add(a, uint32(ad+ae))))
	ah = int32(int64(bA&127<<(uint(af)%32)) | int64(bz))
	if bA < 0 {
		ae = ag
		bz = ah
		af = af + 7
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = ag
	as = float64(0)
	if ah < 1 {
		p = as
		goto e
	}
	bB = 0
	bC = ag
	bD = bB
	bE = bB
C:
	bF = 0
	ai = bC
	aj = bF
	bG = bF
D:
	ak = ai + 1
	bH = int32(*(*int8)(unsafe.Add(a, uint32(ad+ai))))
	bI = int32(int64(bH&127<<(uint(aj)%32)) | int64(bG))
	if bH < 0 {
		ai = ak
		aj = aj + 7
		bG = bI
		goto D
	}
	bJ = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = ak
	al = ak
	am = bJ
	bK = bJ
E:
	an = al + 1
	bL = int32(*(*int8)(unsafe.Add(a, uint32(ad+al))))
	bM = int32(int64(bL&127<<(uint(am)%32)) | int64(bK))
	if bL < 0 {
		al = an
		am = am + 7
		bK = bM
		goto E
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = an
	bN = bI + bE
	if f < bN {
		p = as
		goto e
	}
	bO = bM + bN
	if bO < f {
		goto F
	}
	p = float64(1)
e:
	*(*int64)(unsafe.Add(a, uint32(by)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(by))) = p
	bU = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if 1 < uint64(bU+-1) {
		goto G
	}
	bS = *(*float64)(unsafe.Add(a, uint32(b)+16))
	bT = float64(0)
	ao = base.F64_gt(bS, bT) | base.F64_lt(bS, bT) ^ 1
h:
	q = base.F64_convert_i32_u(ao)
	goto a
x:
	bc = 1
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(g+e<<(uint(bc)%32))+4)))
	R = e + bc
	if aw <= R {
		goto f
	}
	if Q&64512 != 55296 {
		goto f
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(g+R<<1)+4)))
	if bd&64512 != 56320 {
		goto f
	}
	f = Q<<10 + bd + -56613888
	be = e + 2
H:
	bf = b + 16
	j = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = j
	bY = *(*int32)(unsafe.Add(a, _consts[0]))
	S = bY + 23788
	T = j
	bg = j
	U = j
I:
	V = T + 1
	bh = int32(*(*int8)(unsafe.Add(a, uint32(S+T))))
	W = int32(int64(bh&127<<(uint(U)%32)) | int64(bg))
	if bh < 0 {
		T = V
		bg = W
		U = U + 7
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = V
	ar = float64(0)
	if W < 1 {
		o = ar
		goto g
	}
	bi = 0
	bj = V
	bk = bi
	bl = bi
J:
	bm = 0
	X = bj
	Y = bm
	bn = bm
K:
	Z = X + 1
	bo = int32(*(*int8)(unsafe.Add(a, uint32(S+X))))
	bp = int32(int64(bo&127<<(uint(Y)%32)) | int64(bn))
	if bo < 0 {
		X = Z
		Y = Y + 7
		bn = bp
		goto K
	}
	bq = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = Z
	aa = Z
	ab = bq
	br = bq
L:
	ac = aa + 1
	bs = int32(*(*int8)(unsafe.Add(a, uint32(S+aa))))
	bt = int32(int64(bs&127<<(uint(ab)%32)) | int64(br))
	if bs < 0 {
		aa = ac
		ab = ab + 7
		br = bt
		goto L
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = ac
	bu = bp + bl
	if f < bu {
		o = ar
		goto g
	}
	bv = bt + bu
	if bv < f {
		goto M
	}
	o = float64(1)
g:
	*(*int64)(unsafe.Add(a, uint32(bf)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(bf))) = o
	b4 = *(*float64)(unsafe.Add(a, uint32(b)+16))
	if base.F64_ne(b4, float64(0)) != 0 {
		e = be
		goto w
	}
	goto A
f:
	f = Q
	be = R
	goto H
N:
	o = ar
	goto g
M:
	bw = 1
	bx = bk + bw
	if bx != W {
		bj = ac
		bk = bx
		bl = bv + bw
		goto J
	}
	goto N
O:
	p = as
	goto e
F:
	bP = 1
	bQ = bD + bP
	if bQ != ah {
		bC = an
		bD = bQ
		bE = bO + bP
		goto C
	}
	goto O
G:
	if base.B2i32(bU == 0) != 0 {
		ao = 1
		goto h
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = b6
	b0 = Fn10003(m, b)
	a = m.M
	ao = base.B2i32(b0 == 0)
	goto h
}
func Fn9552(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var X, b, Y, Z, aa, t, u, j, ab, ac, d, e, c, k, v, ad int32
	var ae, af, ag, ah, ai, w, aj, l, x, n, f, g, ak, y, al, z int32
	var am, an, A, ao, B, C, ap, D, E, aq, ar, as, F, at, G, o int32
	var au, av, aw, ax, H, I, p, J, ay, az, K, aA, h, i, q, aB int32
	var aC, r, aD, aE, s, aF, aG, L, N, O, P, Q, aH, R int32
	var aI, aJ, S, aK, aL, aM, aN, aO, aP, aQ, aR, aS, T, U, aT, V int64
	var aU, aV, aW, W, aX, aY int64
	var aZ, a0, a1 float64
	_, _ = ae, av
	X = m.G0
	b = X - 96
	m.G0 = b
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aJ
	Fn9553(m, b+80, b+48)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = S
	aK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
	if base.I32_wrap_i64(S) == 7 {
		goto e
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aM
	Fn9295(m, b+64, b+32)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aa != 7 {
		goto c
	}
e:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aO
	t = b + 80
	u = 16
	j = b + u
	ab = 0
	ac = m.G0
	d = ac - u
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	aZ = *(*float64)(unsafe.Add(a, uint32(j)))
	c = base.I32_trunc_sat_f64_u(aZ)
	k = e + c
	v = int32(*(*uint16)(unsafe.Add(a, uint32(k)+6)))
	if v == ab {
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if ad&16 == 0 {
		goto f
	}
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, _consts[97])) = af + 1
f:
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[98]))
	ai = *(*int32)(unsafe.Add(a, uint32(e+ah+v*24)+8))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	aP = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(d))) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aQ
	aj = Fn9161(m, d)
	a = m.M
	if w == ag {
		goto g
	}
	l = ai
	x = w
	n = aj
h:
	f = e + n
	g = e + l
	ak = *(*int32)(unsafe.Add(a, uint32(g+8)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	y = 12
	al = *(*int32)(unsafe.Add(a, uint32(g+y)))
	*(*int32)(unsafe.Add(a, uint32(f+4))) = al
	z = 16
	am = int32(*(*uint8)(unsafe.Add(a, uint32(g+z))))
	*(*uint8)(unsafe.Add(a, uint32(f+z))) = uint8(am)
	an = int32(*(*uint8)(unsafe.Add(a, uint32(g+17))))
	*(*uint8)(unsafe.Add(a, uint32(f+18))) = uint8(an)
	A = x + -1
	if A != 0 {
		l = l + y
		x = A
		n = n + 20
		goto h
	}
g:
	if c == 0 {
		goto a
	}
	ao = 0
	B = *(*int32)(unsafe.Add(a, _consts[99]))
	if B == ao {
		goto a
	}
	C = int32(uint32(c) >> 4)
	if uint32(c) < uint32(B) {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, _consts[101]))
	D = int32(uint32(c) >> 5)
	E = ap + D&134217472 + D&224
	aR = *(*int64)(unsafe.Add(a, uint32(E)))
	aS = *(*int64)(unsafe.Add(a, uint32(E)+16))
	if aR&(int64(1)<<(uint(base.I64_extend_i32_u(C))%64))&(aS^-1) == 0 {
		goto j
	}
i:
	aq = *(*int32)(unsafe.Add(a, _consts[100]))
	ar = 1
	*(*uint8)(unsafe.Add(a, uint32(aq+int32(uint32(c)>>9)))) = uint8(ar)
j:
	as = *(*int32)(unsafe.Add(a, _consts[66]))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(as+C))))
	if F == 7 {
		goto a
	}
	if F == 246 {
		goto a
	}
	Fn10053(m, c, 7)
	a = m.M
a:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(t))) = T
	m.G0 = d + 16
	at = 0
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+64))
	o = G + base.I32_trunc_sat_f64_u(a0)
	au = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if au&16 == at {
		goto k
	}
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, _consts[97])) = aw + 1
k:
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	H = ax * 20
	if H < 1 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(o)+12))
	p = I
l:
	J = G + 16 + p
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	az = ay & 21
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(az)
	K = p + 20
	if K < H+I {
		p = K
		goto l
	}
c:
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	aT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aT
	V = U & 4294967295
	if V == 7 {
		W = V
		goto m
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	Fn9295(m, b+80, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	aW = int64(*(*uint32)(unsafe.Add(a, uint32(b)+88)))
	W = aW
m:
	if base.I32_wrap_i64(W) != 7 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+80))
	i = h + base.I32_trunc_sat_f64_u(a1)
	q = int32(*(*uint16)(unsafe.Add(a, uint32(i)+6)))
	if q != 0 {
		goto n
	}
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	r = aB
o:
	if r < 1 {
		goto d
	}
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[98]))
	s = aD
p:
	if q != 0 {
		goto q
	}
	aF = *(*int32)(unsafe.Add(a, uint32(i)+12))
	L = h + aF
	N = 20
r:
	O = *(*int32)(unsafe.Add(a, uint32(L+N*s)))
	P = int32(uint32(O)>>3) & 252
	Q = 1
	aH = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[102]))) = int32(int64(Q<<(uint(O)%32)) | int64(aH))
	R = s + Q
	if r != R {
		s = R
		goto p
	}
d:
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aY
	m.G0 = b + 96
	return
b:
	return
n:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	r = aC
	goto o
q:
	aG = *(*int32)(unsafe.Add(a, uint32(h+aE+q*24)+8))
	L = h + aG + 8
	N = 12
	goto r
}
func Fn9635(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, e, f, g, h, i, j, k, l, n, o, p, q, r, s, t float64
	var u, c, v, d float64
	b = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_ne(b, float64(0)) != 0 {
		if base.F64_ne(b, float64(1)) != 0 {
			if base.F64_ne(b, float64(2)) != 0 {
				if base.F64_ne(b, float64(3)) != 0 {
					if base.F64_ne(b, float64(4)) != 0 {
						if base.F64_ne(b, float64(5)) != 0 {
							if base.F64_ne(b, float64(6)) != 0 {
								if base.F64_ne(b, float64(7)) != 0 {
									if base.F64_ne(b, float64(8)) != 0 {
										c = *(*float64)(unsafe.Add(a, uint32(l2)))
										if base.F64_ne(b, float64(9)) != 0 {
											d = *(*float64)(unsafe.Add(a, uint32(l1)))
											if base.F64_ne(b, float64(10)) != 0 {
												*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
												*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(base.F64_add(d, float64(-333)), c)
												return
											}
											*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
											*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(base.F64_add(d, float64(-303)), c)
											return
										}
										*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
										v = *(*float64)(unsafe.Add(a, uint32(l1)))
										*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(base.F64_add(v, float64(-272)), c)
										return
									}
									*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
									t = *(*float64)(unsafe.Add(a, uint32(l1)))
									u = *(*float64)(unsafe.Add(a, uint32(l2)))
									*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(base.F64_add(t, float64(-242)), u)
									return
								}
								*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
								r = *(*float64)(unsafe.Add(a, uint32(l1)))
								s = *(*float64)(unsafe.Add(a, uint32(l2)))
								*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(base.F64_add(r, float64(-211)), s)
								return
							}
							*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
							p = *(*float64)(unsafe.Add(a, uint32(l1)))
							q = *(*float64)(unsafe.Add(a, uint32(l2)))
							*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(base.F64_add(p, float64(-180)), q)
							return
						}
						*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
						n = *(*float64)(unsafe.Add(a, uint32(l1)))
						o = *(*float64)(unsafe.Add(a, uint32(l2)))
						*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(base.F64_add(n, float64(-150)), o)
						return
					}
					*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
					k = *(*float64)(unsafe.Add(a, uint32(l1)))
					l = *(*float64)(unsafe.Add(a, uint32(l2)))
					*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(base.F64_add(k, float64(-119)), l)
					return
				}
				*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
				i = *(*float64)(unsafe.Add(a, uint32(l1)))
				j = *(*float64)(unsafe.Add(a, uint32(l2)))
				*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(base.F64_add(i, float64(-89)), j)
				return
			}
			*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
			g = *(*float64)(unsafe.Add(a, uint32(l1)))
			h = *(*float64)(unsafe.Add(a, uint32(l2)))
			*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(base.F64_add(g, float64(-58)), h)
			return
		}
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		f = *(*float64)(unsafe.Add(a, uint32(l1)))
		*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(f, float64(-30))
		return
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	e = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(e, float64(1))
	return
}
func Fn9725(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var j, a, k, l, n, o, p, q int32
	var r, s, f, g, h, i, t, u, v, w, c, d, e, x, y, z int64
	var A, B, C, D, E int64
	j = m.G0
	a = j - 2368
	m.G0 = a
	if 33030144 <= uint32(a+320) {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(k-(a+320)) < 131073 {
		goto b
	}
	Fn8678(m, a+320)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	r = *(*int64)(unsafe.Add(b, _consts[103]))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = r
	s = *(*int64)(unsafe.Add(b, _consts[104]))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = s
	Fn9120(m, a+288, 2)
	b = m.M
	f = 6
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = f
	g = 4645322278144311296
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = g
	h = 195
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = h
	i = 4698059597456343040
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = h
	Fn9303(m, a+240, a+160, a+144, 132808088)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = w
	Fn9306(m, a+256, a+128, a+112)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = 6
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c
	d = 4698059597456343040
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = c
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	x = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = y
	z = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = z
	A = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = e
	Fn9724(m, a+256, a+96, a+80, a+64, a+48, a+32)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a))) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = E
	Fn8808(m, l0, a+16, a)
	b = m.M
	q = m.ExcPending
	if q == 0 {
		m.G0 = a + 2368
		return
	}
a:
	return
}
func Fn9852(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var n, a2, a3, X, Y, o, a4, a5, p, Z, b, q, r, aa, ab, c int32
	var s, a6, a7, ac, ad, t, a8, a9, u, ae, d, v, w, af, ag, i int32
	var ah, x, ba, j, y, z, ai, aj, A, bb, bc, ak, al, B, bd, be int32
	var C, am, e, D, E, an, ao, k, ap, F, aq, ar, G, bf, bg, as int32
	var at, H, bh, bi, I, au, f, J, K, av, aw, L, ax, N, bj, bk int32
	var ay, az, O, bl, bm, P, aA, g, Q, R, aB, aC, aD, bn, bo int32
	var bp, S, aE, aF, aG, aH, bq, T, aI, aJ, aK, aL, br, bs, U, aM int64
	var aN, aO, aP, aQ, aR, bt, V, aS, aT, aU, aV, l, bu, W, aW, aX int64
	var aY, aZ, h, bv, a0, bw, a1 int64
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if n == a2 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n + 1
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	c = a3
j:
	switch c + -43 {
	case 0, 2:
		goto k
	default:
	}
	j = c
	y = 0
	z = c + -58
c:
	if uint32(z) < 4294967286 {
		goto a
	}
	if 9 < uint32(j+-48) {
		h = 0
		goto b
	}
	ai = j
	aj = 0
l:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if A == bb {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A + 1
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	k = bc
n:
	ap = -48
	F = ai + aj*10 + ap
	aq = k + ap
	if 9 < uint32(aq) {
		goto o
	}
	if F < 214748364 {
		ai = k
		aj = F
		goto l
	}
o:
	aQ = base.I64_extend_i32_s(F)
	if 9 < uint32(aq) {
		h = aQ
		goto b
	}
	ar = k
	aR = aQ
p:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if G == bf {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G + 1
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	L = bg
r:
	l = base.I64_extend_i32_u(ar) + aR*10 + -48
	ax = L + -48
	if 9 < uint32(ax) {
		goto s
	}
	if l < 92233720368547758 {
		ar = L
		aR = l
		goto p
	}
s:
	if 9 < uint32(ax) {
		h = l
		goto b
	}
t:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if N == bj {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = N + 1
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	aD = bk
v:
	if uint32(aD+-48) < 10 {
		goto t
	}
	h = l
b:
	bv = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if bv < 0 {
		goto w
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bn + -1
w:
	if y != 0 {
		goto x
	}
	a0 = h
y:
	a1 = a0
z:
	return a1
i:
	bp = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	S = bp + base.I64_extend_i32_s(X-Y)
	aE = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if aE == 0 {
		goto A
	}
	if aE <= S {
		p = X
		Z = Y
		goto B
	}
A:
	o = Fn9845(m, l0)
	a = m.M
	if -1 < o {
		goto C
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	p = a4
	Z = a5
B:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = S + base.I64_extend_i32_s(Z-p)
	ab = -1
D:
	c = ab
	goto j
C:
	aF = S + 1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aG = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if aG == 0 {
		r = q
		goto d
	}
	aH = aG - aF
	if base.I64_extend_i32_s(q-b) <= aH {
		r = q
		goto d
	}
	r = b + base.I32_wrap_i64(aH)
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = r
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = aF + base.I64_extend_i32_s(aa-b)
	if uint32(aa) < uint32(b) {
		goto E
	}
	*(*uint8)(unsafe.Add(a, uint32(b+-1))) = uint8(o)
E:
	ab = o
	goto D
a:
	bw = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if bw < 0 {
		a1 = int64(-9223372036854775807 - 1)
		goto z
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bo + -1
	return int64(-9223372036854775807 - 1)
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if s == a6 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s + 1
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	i = a7
G:
	ah = base.B2i32(c == 45)
	x = i + -58
	if l1 == 0 {
		j = i
		y = ah
		z = x
		goto c
	}
	if 4294967285 < uint32(x) {
		j = i
		y = ah
		z = x
		goto c
	}
	br = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if br < 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ba + -1
	goto a
F:
	bq = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	T = bq + base.I64_extend_i32_s(ac-ad)
	aI = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if aI == 0 {
		goto H
	}
	if aI <= T {
		u = ac
		ae = ad
		goto I
	}
H:
	t = Fn9845(m, l0)
	a = m.M
	if -1 < t {
		goto J
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	u = a8
	ae = a9
I:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = u
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = T + base.I64_extend_i32_s(ae-u)
	ag = -1
K:
	i = ag
	goto G
J:
	aJ = T + 1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aK = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if aK == 0 {
		w = v
		goto e
	}
	aL = aK - aJ
	if base.I64_extend_i32_s(v-d) <= aL {
		w = v
		goto e
	}
	w = d + base.I32_wrap_i64(aL)
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = w
	af = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = aJ + base.I64_extend_i32_s(af-d)
	if uint32(af) < uint32(d) {
		goto L
	}
	*(*uint8)(unsafe.Add(a, uint32(d+-1))) = uint8(t)
L:
	ag = t
	goto K
m:
	bs = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	U = bs + base.I64_extend_i32_s(ak-al)
	aM = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if aM == 0 {
		goto M
	}
	if aM <= U {
		C = ak
		am = al
		goto N
	}
M:
	B = Fn9845(m, l0)
	a = m.M
	if -1 < B {
		goto O
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	be = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	C = bd
	am = be
N:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = C
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = U + base.I64_extend_i32_s(am-C)
	ao = -1
P:
	k = ao
	goto n
O:
	aN = U + 1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aO = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if aO == 0 {
		E = D
		goto f
	}
	aP = aO - aN
	if base.I64_extend_i32_s(D-e) <= aP {
		E = D
		goto f
	}
	E = e + base.I32_wrap_i64(aP)
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = E
	an = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = aN + base.I64_extend_i32_s(an-e)
	if uint32(an) < uint32(e) {
		goto Q
	}
	*(*uint8)(unsafe.Add(a, uint32(e+-1))) = uint8(B)
Q:
	ao = B
	goto P
q:
	bt = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	V = bt + base.I64_extend_i32_s(as-at)
	aS = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if aS == 0 {
		goto R
	}
	if aS <= V {
		I = as
		au = at
		goto S
	}
R:
	H = Fn9845(m, l0)
	a = m.M
	if -1 < H {
		goto T
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	I = bh
	au = bi
S:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = I
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = V + base.I64_extend_i32_s(au-I)
	aw = -1
U:
	L = aw
	goto r
T:
	aT = V + 1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aU = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if aU == 0 {
		K = J
		goto g
	}
	aV = aU - aT
	if base.I64_extend_i32_s(J-f) <= aV {
		K = J
		goto g
	}
	K = f + base.I32_wrap_i64(aV)
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = K
	av = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = aT + base.I64_extend_i32_s(av-f)
	if uint32(av) < uint32(f) {
		goto V
	}
	*(*uint8)(unsafe.Add(a, uint32(f+-1))) = uint8(H)
V:
	aw = H
	goto U
u:
	bu = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	W = bu + base.I64_extend_i32_s(ay-az)
	aW = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if aW == 0 {
		goto W
	}
	if aW <= W {
		P = ay
		aA = az
		goto X
	}
W:
	O = Fn9845(m, l0)
	a = m.M
	if -1 < O {
		goto Y
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	P = bl
	aA = bm
X:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = P
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = W + base.I64_extend_i32_s(aA-P)
	aC = -1
Z:
	aD = aC
	goto v
Y:
	aX = W + 1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aY = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if aY == 0 {
		R = Q
		goto h
	}
	aZ = aY - aX
	if base.I64_extend_i32_s(Q-g) <= aZ {
		R = Q
		goto h
	}
	R = g + base.I32_wrap_i64(aZ)
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = R
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = aX + base.I64_extend_i32_s(aB-g)
	if uint32(aB) < uint32(g) {
		goto aa
	}
	*(*uint8)(unsafe.Add(a, uint32(g+-1))) = uint8(O)
aa:
	aC = O
	goto Z
x:
	a0 = 0 - h
	goto y
}
func Fn10069(m *base.Module, l0 int32) {
	a := m.M
	var H, k, s, t, d, b, I, J, u, K, l, L, N, O, P, Q int32
	var n, v, w, x, R, S, y, z, T, e, U, V, W, X, Y, o int32
	var Z, g, aa, ab, A, f, ac, ad, ae, af, ag, ah, p, ai, aj, B int32
	var ak, al, am, an, C, c, ao, ap, aq, q, D, E, r, h, F int32
	var ar, as, at, au, i, av, G, j int64
	_ = ao
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	k = H + l0
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	t = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(s) < uint32(t) {
		goto h
	}
	d = t
i:
	b = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if b != l0+16 {
		goto j
	}
	if l0 < 1 {
		goto b
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[101]))
	u = int32(uint32(l0) >> 5)
	ar = *(*int64)(unsafe.Add(a, uint32(J+u&67108608+u&224)))
	if int64(uint64(ar)>>(uint(base.I64_extend_i32_u(int32(uint32(l0)>>4)))%64))&1 == 0 {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, _consts[105]))
	l = int32(uint32(l0) >> 13)
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K+l))))
	switch L + -1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
		c = I
	}
a:
	if c == 0 {
		goto b
	}
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	aq = *(*int32)(unsafe.Add(a, _consts[99]))
	q = ap + b
	D = c
n:
	j = *(*int64)(unsafe.Add(a, uint32(q)))
	if uint64(j) < 18444492273895866368 {
		goto c
	}
	E = base.I32_wrap_i64(int64(uint64(j) >> 43))
	r = E & 255
	if uint32(r) < 3 {
		goto c
	}
	h = base.I32_wrap_i64(j)
	if r != 4 {
		goto o
	}
	if j&4398046511104 == 0 {
		goto c
	}
	Fn10038(m, base.F64_add(base.F64_convert_i32_u(h), float64(2.251799813685248e+15)), 4)
	a = m.M
c:
	F = D + -1
	if F != 0 {
		q = q + 8
		D = F
		goto n
	}
b:
	return
h:
	d = s
	goto i
j:
	if b < 1 {
		goto b
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[101]))
	y = int32(uint32(b) >> 5)
	at = *(*int64)(unsafe.Add(a, uint32(S+y&67108608+y&224)))
	z = int32(uint32(b) >> 4)
	if int64(uint64(at)>>(uint(base.I64_extend_i32_u(z))%64))&1 == 0 {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, _consts[105]))
	e = int32(uint32(b) >> 13)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T+e))))
	switch U + -1 {
	case 0:
		goto q
	case 1:
		goto r
	default:
		o = R
	}
e:
	if 1 <= b {
		goto s
	}
t:
	A = int32(uint32(o) >> 3)
	if uint32(d) < uint32(A) {
		goto u
	}
	f = A
v:
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[99]))
	if ad == ac {
		c = f
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, _consts[105]))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+e))))
	switch af + -1 {
	case 0:
		goto w
	case 1:
		goto x
	default:
		c = f
		goto a
	}
k:
	as = int64(*(*uint32)(unsafe.Add(a, _consts[99])))
	if uint64(base.I64_extend_i32_u(d)<<3+base.I64_extend_i32_u(b)) <= uint64(as) {
		c = d
		goto a
	}
	goto b
f:
	v = int32(uint32(n+-16) >> 3)
	if uint32(d) < uint32(v) {
		goto y
	}
	w = v
z:
	if 15 < uint32(n) {
		goto A
	}
	x = 0
B:
	c = x
	goto a
m:
	P = *(*int32)(unsafe.Add(a, _consts[106]))
	Q = *(*int32)(unsafe.Add(a, uint32(P+l*12)+8))
	n = Q << 13
	goto f
l:
	N = *(*int32)(unsafe.Add(a, _consts[106]))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(N+l*12))))
	n = O
	goto f
y:
	w = d
	goto z
A:
	x = w
	goto B
p:
	C = *(*int32)(unsafe.Add(a, _consts[99]))
	if uint32(C) <= uint32(b) {
		goto b
	}
	if uint64(base.I64_extend_i32_u(C)) < uint64(base.I64_extend_i32_u(d)<<3+base.I64_extend_i32_u(b)) {
		goto b
	}
	c = d
	goto a
r:
	X = *(*int32)(unsafe.Add(a, _consts[106]))
	Y = *(*int32)(unsafe.Add(a, uint32(X+e*12)+8))
	o = Y << 13
	goto e
q:
	V = *(*int32)(unsafe.Add(a, _consts[106]))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(V+e*12))))
	o = W
	goto e
s:
	Z = *(*int32)(unsafe.Add(a, _consts[101]))
	g = Z + int32(uint32(b)>>5)&67108832
	au = *(*int64)(unsafe.Add(a, uint32(g)))
	i = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(b)>>4))) % 64)
	if au&i == 0 {
		goto d
	}
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[107]))
	if ab == aa {
		goto C
	}
	av = *(*int64)(unsafe.Add(a, uint32(g)+16))
	if av&i == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[108])) = 1
C:
	G = *(*int64)(unsafe.Add(a, uint32(g)+8))
	if G&i != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = G | i
d:
	goto t
u:
	f = d
	goto v
g:
	am = *(*int32)(unsafe.Add(a, _consts[66]))
	an = 250
	*(*uint8)(unsafe.Add(a, uint32(am+z))) = uint8(an)
	c = f
	goto a
x:
	if b&8191 != 0 {
		c = f
		goto a
	}
	goto g
w:
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[106]))
	p = ah + e*12
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	if ai&8 == ag {
		B = e
		goto D
	}
	aj = *(*int32)(unsafe.Add(a, uint32(p)+8))
	B = aj
D:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	al = base.I32_rem_u_s(b-B<<13, ak)
	if al == 0 {
		goto g
	}
	c = f
	goto a
o:
	if h == 0 {
		goto c
	}
	if uint32(aq) <= uint32(h) {
		goto E
	}
	if E&127 == 67 {
		goto c
	}
E:
	Fn10038(m, base.F64_convert_i32_u(h), r)
	a = m.M
	goto c
}
func Fn10097(m *base.Module) {
	a := m.M
	var Z, b, aa, ab, ac, l, n, ad, f, o, z, ae, p, A, B, q int32
	var g, af, r, s, ag, ah, ai, t, h, u, C, c, v, D, E, F int32
	var G, H, I, aj, ak, J, K, L, N, O, P, al, am, Q, R, S int32
	var an, T, i, ao, w, x, ap, U, y, aq, V, W, ar int32
	var as, d, at, au, e, av, aw int64
	var j, X, k, Y float64
	_, _, _ = af, an, aq
	Z = m.G0
	b = Z - 80
	m.G0 = b
	aa = *(*int32)(unsafe.Add(a, _consts[109]))
	if aa < 1 {
		goto h
	}
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	l = ac
	n = ab
i:
	ad = *(*int32)(unsafe.Add(a, _consts[110]))
	f = *(*int32)(unsafe.Add(a, uint32(ad+n<<2)))
	o = *(*int32)(unsafe.Add(a, uint32(l+f)))
	if o != 0 {
		goto j
	}
	z = 0
	r = z
	s = z
a:
	*(*int32)(unsafe.Add(a, uint32(b+76))) = r
	ag = *(*int32)(unsafe.Add(a, _consts[107]))
	if ag != 0 {
		goto k
	}
	t = 1
l:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if uint32(h) <= uint32(t) {
		goto b
	}
	u = t
	C = 1
m:
	c = l + s + u<<3
	v = u
n:
	as = *(*int64)(unsafe.Add(a, uint32(c)))
	if as == -1 {
		goto o
	}
	D = c + 16
	d = *(*int64)(unsafe.Add(a, uint32(D)))
	if 18444492273895866367 < uint64(d) {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
c:
	at = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = au
	F = b + 24
	j = *(*float64)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if G != 4 {
		X = j
		goto q
	}
	if base.F64_lt(j, float64(2.251799813685248e+15)) != 0 {
		goto d
	}
	X = base.F64_add(j, float64(-2.251799813685248e+15))
q:
	H = 1
	I = base.I32_trunc_sat_f64_s(X)
	if I < H {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, _consts[99]))
	if uint32(I) < uint32(aj) {
		J = H
		goto r
	}
d:
	ak = Fn10066(m, j, G)
	a = m.M
	J = ak
r:
	if J != 0 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(D))) = -2251799813685248
s:
	e = *(*int64)(unsafe.Add(a, uint32(c)))
	if 18444492273895866367 < uint64(e) {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
e:
	av = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aw
	L = b + 8
	k = *(*float64)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if N != 4 {
		Y = k
		goto u
	}
	if base.F64_lt(k, float64(2.251799813685248e+15)) != 0 {
		goto f
	}
	Y = base.F64_add(k, float64(-2.251799813685248e+15))
u:
	O = 1
	P = base.I32_trunc_sat_f64_s(Y)
	if P < O {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, _consts[99]))
	if uint32(P) < uint32(al) {
		Q = O
		goto v
	}
f:
	am = Fn10066(m, k, N)
	a = m.M
	Q = am
v:
	if Q == 0 {
		goto w
	}
o:
	R = v + 3
	if uint32(R) < uint32(h) {
		c = c + 24
		v = R
		goto n
	}
	if C&1 == 0 {
		goto g
	}
b:
	aq = 0
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(V+f)+4)) = h
	W = n + 1
	ar = *(*int32)(unsafe.Add(a, _consts[109]))
	if W < ar {
		l = V
		n = W
		goto i
	}
h:
	m.G0 = b + 80
	return
j:
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	p = ae + o
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	B = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(A) < uint32(B) {
		goto x
	}
	q = B
y:
	g = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if g == o+16 {
		r = q
		s = g
		goto a
	}
	af = Fn10061(m, g)
	a = m.M
	r = q
	s = g
	goto a
x:
	q = A
	goto y
k:
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+f)+4))
	t = ai
	goto l
z:
	an = 35132720
	T = *(*int32)(unsafe.Add(a, _consts[111]))
	i = *(*int32)(unsafe.Add(a, _consts[112]))
	ao = *(*int32)(unsafe.Add(a, _consts[113]))
	if i != ao {
		U = T
		y = i
		goto A
	}
	if i != 0 {
		goto B
	}
	w = 64
C:
	*(*int32)(unsafe.Add(a, _consts[113])) = w
	x = Fn8674(m, T, w<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[111])) = x
	if x == 0 {
		goto D
	}
	ap = *(*int32)(unsafe.Add(a, _consts[112]))
	U = x
	y = ap
A:
	*(*int32)(unsafe.Add(a, _consts[112])) = y + 1
	*(*int32)(unsafe.Add(a, uint32(U+y<<2))) = f
	goto b
g:
	goto z
w:
	*(*int64)(unsafe.Add(a, uint32(c))) = -1
	S = v + 3
	if uint32(S) < uint32(h) {
		u = S
		C = 0
		goto m
	}
	goto g
p:
	if d&4398046511104 != 0 {
		E = b + 56
		*(*int64)(unsafe.Add(a, uint32(E)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(E))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+56)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto c
t:
	if e&4398046511104 != 0 {
		K = b + 40
		*(*int64)(unsafe.Add(a, uint32(K)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(K))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+40)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto e
D:
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	w = i << 1
	goto C
}
func Fn10140(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var at, c, B, au, C, f, av, b, D, l, n, o, E, F, aw, ax int32
	var p, G, H, I, J, ay, q, e, K, az, r, L, N, O, P, s int32
	var h, t, Q, R, u, S, aA, T, aB, U, v, V, g, W, X, w int32
	var Y, Z, aa, ab, ac, ad, i, aC, ae, af, aD, d, ag, ah, aE, aF int32
	var aG, aH, x, ai, aI, aJ, aK, aj, j, y, ak, al, aL, am, an, ao int32
	var aM int32
	var aN, aO, aP, aQ, aR, ap int64
	var aS, z, aq, aT, ar, A, aU, as, k float64
	at = m.G0
	c = at - 288
	m.G0 = c
	aN = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aO
	B = c + 8
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	aS = *(*float64)(unsafe.Add(a, uint32(B)))
	C = base.I32_trunc_sat_f64_u(aS)
	f = *(*int32)(unsafe.Add(a, uint32(au+C)))
	if uint32(f) < 256 {
		b = c + 32
		goto j
	}
	av = Fn8671(m, f+1)
	a = m.M
	b = av
j:
	if f == 0 {
		goto k
	}
	aP = *(*int64)(unsafe.Add(a, uint32(B)+8))
	D = C + 4
	l = b
	n = D
	o = D
	E = f
l:
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	if aP != 67 {
		goto m
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(F+o))))
	p = aw
n:
	G = 127
	if uint32(p) < uint32(G) {
		goto o
	}
	H = G
p:
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(H)
	I = 1
	J = E + -1
	if J != 0 {
		l = l + I
		n = n + I
		o = o + 2
		E = J
		goto l
	}
k:
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(b+f))) = uint8(ay)
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	e = b + (base.B2i32(q == 43) | base.B2i32(q == 45))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	K = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if K != 48 {
		goto q
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	r = az | 32
	L = r + -98
	if 22 < uint32(L) {
		goto c
	}
	if int32(1)<<(uint(L)%32)&4202497 == 0 {
		goto c
	}
	if l1 == 0 {
		goto r
	}
	switch q + -43 {
	case 0, 2:
		goto a
	default:
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if N == 0 {
		goto a
	}
	O = 2
	if r == 111 {
		goto s
	}
	P = O
t:
	if r == 120 {
		goto u
	}
	s = P
v:
	h = e + O
	t = N
	z = float64(0)
w:
	Q = (t + -48) & 255
	if uint32(Q) <= 9 {
		u = Q
		goto x
	}
	R = t | 32
	if 25 < uint32((R+-97)&255) {
		goto e
	}
	u = R&255 + -87
x:
	if uint32(s) <= uint32(u) {
		goto e
	}
	S = h + 1
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	h = S
	t = aA
	z = base.F64_add(base.F64_mul(z, base.F64_convert_i32_u(s)), base.F64_convert_i32_u(u))
	goto w
m:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(F+n))))
	p = ax
	goto n
o:
	H = p
	goto p
b:
	if b == c+32 {
		goto f
	}
	if b == 0 {
		goto g
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b+-8)))
	aj = int32(1) << (uint(base.I32_wrap_i64(ap)) % 32)
	j = b - aj
	y = int32(int64(base.I32_wrap_i64(int64(uint64(ap)>>5))) + int64(aj))
	if 32768 < uint32(y+4) {
		goto y
	}
	ak = 32 - base.I32_clz(y+3)
	al = ak & 65535 << 2
	aL = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(j+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(ak)&65535)%64))+-4))) = aL
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[114]))) = j
f:
	m.G0 = c + 288
	return k
r:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e + 1
	if aK == 45 {
		goto z
	}
	as = float64(0)
A:
	k = as
	goto b
a:
	k = math.Float64frombits(uint64(0x7ff8000000000000))
	goto b
h:
	if l1 == 0 {
		k = A
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	aU = *(*float64)(unsafe.Add(a, uint32(l0)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI+base.I32_trunc_sat_f64_u(aU))))
	if ai == b+aJ {
		k = A
		goto b
	}
	goto a
i:
	if uint32(x) <= uint32(e) {
		goto a
	}
	ai = x
	A = ar
	goto h
c:
	af = c + 28
	aD = m.G0
	d = aD - 128
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = -1
	ag = d + 16
	Fn9847(m, ag, 0)
	a = m.M
	ah = 1
	Fn9850(m, d, ag, ah, ah)
	a = m.M
	aQ = *(*int64)(unsafe.Add(a, uint32(d)+8))
	aR = *(*int64)(unsafe.Add(a, uint32(d)))
	if af == 0 {
		goto B
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+56))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+112))
	*(*int32)(unsafe.Add(a, uint32(af))) = b + (aE - aF) + aG
B:
	aT = Fn17978(m, aR, aQ)
	a = m.M
	m.G0 = d + 128
	aH = *(*int32)(unsafe.Add(a, uint32(c)+28))
	x = aH
	ar = aT
	goto i
q:
	T = K | 32
	if T == 110 {
		goto C
	}
	if T != 105 {
		goto c
	}
C:
	aB = 33554433
	U = 8
	if e != aB {
		goto D
	}
	i = 0
d:
	if i != 0 {
		goto a
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	ae = e + 8
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ae
	if aC == 45 {
		goto E
	}
	aq = math.Float64frombits(uint64(0x7ff0000000000000))
F:
	ai = ae
	A = aq
	goto h
s:
	P = 8
	goto t
u:
	s = 16
	goto v
e:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h
	x = h
	ar = z
	goto i
D:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	V = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	if v == V {
		goto G
	}
	Z = 0
	aa = v
	ab = V
H:
	if uint32(U) <= uint32(Z) {
		ad = 0
		goto I
	}
	if uint32(aa) < uint32(ab) {
		goto J
	}
	ac = 1
K:
	ad = ac
I:
	i = ad
	goto d
G:
	g = 0
	W = v
L:
	if W&255 != 0 {
		goto M
	}
	i = 0
	goto d
N:
	Z = X
	aa = w
	ab = Y
	goto H
M:
	if !(uint32(g) < uint32(U)) {
		i = 0
		goto d
	}
	X = g + 1
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e+1+g))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[116]))))
	if w == Y {
		g = X
		W = w
		goto L
	}
	goto N
J:
	ac = -1
	goto K
E:
	aq = math.Float64frombits(uint64(0xfff0000000000000))
	goto F
z:
	as = math.Float64frombits(uint64(0x8000000000000000))
	goto A
g:
	goto f
y:
	am = 16
	an = 32 - base.I32_clz(int32(uint32(y+65543)>>(uint(am)%32))+-1)
	ao = an & 65535 << 2
	aM = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(j+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(an)&65535)%64))<<(uint(am)%32)+-4))) = aM
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[117]))) = j
	goto g
}
