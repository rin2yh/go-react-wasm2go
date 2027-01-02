package p313

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p312"
	"math"
	"unsafe"
)

func Fn132(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, b, h, i, j, c, k, l, n, o, p, q, r, s int32
	var d, e, t, u, v, w, x, y, z, A, B, C, D, E, F, G int64
	var H, I, J, K, L, N, O, P, Q, R, f int64
	var S float64
	g = m.G0
	b = g - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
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
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	c = j + l1
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	S = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = S
	if e != 6 {
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	Fn8974(m, b+176, b+80, b+64, b+48)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	J = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	Fn131(m, b+208, b+32)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto e
	}
	L = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	Fn9166(m, b+176, b+16, 96504, b, 3764184, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto f
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
g:
	m.G0 = b + 2272
	return
a:
	return
c:
	z = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = A
	Fn10157(m, b+192, b+160, 26152, 6216792)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	Fn9876(m, b+176, b+144, b+128, b+112, b+96)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto d
e:
	Fn10017(m, 42, 96824)
	a = m.M
	s = m.ExcPending
	if s != 0 {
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
func Fn325(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, b, r, s, t, f, g, c, u, e, h, v, i, d, j, w int32
	var x, y, z, A, B, C int32
	var k, D, E, l, F, G, H, n, o, I, J, K, L, N, O, P int64
	var Q, p int64
	var R float64
	_ = t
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
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = k
	t = 0
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	g = 1
	c = Fn10114(m, l1, g)
	a = m.M
	u = Fn10113(m, f+4734, c)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	h = c + e
	v = 6
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = base.F64_convert_i32_u(u)
	Fn10056(m, c)
	a = m.M
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = E
	i = 2
	Fn9120(m, b+176, i)
	a = m.M
	R = *(*float64)(unsafe.Add(a, uint32(b)+176))
	d = e + base.I32_trunc_sat_f64_u(R)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(g)
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[3])))
	if j != 0 {
		goto c
	}
	w = Fn10115(m, 536872)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(w)
	l = 72
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	F = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	Fn9394(m, b+128, b+96, 2327064, b+80)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	o = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = o
	I = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	K = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	Fn9304(m, b+128, b+64, b+48, b+32)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn10113(m, f+4736, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(z)
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A != 0 {
		goto e
	}
	Fn10017(m, 42, 96824)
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
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(j)
	goto d
e:
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Q
	Fn9166(m, b+192, b+16, 6328, b, 4464456, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	m.G0 = b + 2256
	return
}
func Fn465(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, b, h, i, j, c, k, l, n, o, p, q, r, s int32
	var d, e, t, u, v, w, x, y, z, A, B, C, D, E, F, G int64
	var H, I, J, K, L, N, O, P, Q, R, f int64
	var S float64
	g = m.G0
	b = g - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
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
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	c = j + l1
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	S = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = S
	if e != 6 {
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	Fn8974(m, b+176, b+80, b+64, b+48)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	J = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	Fn464(m, b+208, b+32)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto e
	}
	L = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	Fn9166(m, b+176, b+16, 96504, b, 3744600, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto f
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
g:
	m.G0 = b + 2272
	return
a:
	return
c:
	z = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = A
	Fn10157(m, b+192, b+160, 26152, 6214992)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	Fn9876(m, b+176, b+144, b+128, b+112, b+96)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto d
e:
	Fn10017(m, 42, 96824)
	a = m.M
	s = m.ExcPending
	if s != 0 {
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
func Fn478(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, b, s, t, u, h, v, w, x, y, z, A, i, j, g, d int32
	var B, C, D, E, c, k, F, e int32
	var l, n, G, f, H, I, J, K, L, N, o, O, P, Q, R, S int64
	var T, U, V, W, X, Y, Z int64
	var aa, p, q float64
	r = m.G0
	b = r - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+256)) < 131073 {
		goto b
	}
	Fn8678(m, b+256)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = l
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	h = u + l1
	aa = *(*float64)(unsafe.Add(a, uint32(h)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aa
	n = int64(*(*uint8)(unsafe.Add(a, uint32(h)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	G = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = G
	Fn10157(m, b+224, b+160, 489544, 4379136)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	H = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	Fn9876(m, b+192, b+144, b+128, b+112, b+96)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(o+-1) {
		goto e
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+192))
	q = float64(0)
	if base.F64_gt(p, q)|base.F64_lt(p, q) == 1 {
		goto c
	}
d:
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	Fn476(m, b+208, l1, b+48, b+32)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
f:
	A = 2
	i = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[5]))))
	g = i * 12
	d = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[6])))
	B = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[7])))
	if uint32(B) <= uint32(d) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[6]))) = d + j
	C = *(*int32)(unsafe.Add(a, _consts[8]))
	D = 72
	*(*uint8)(unsafe.Add(a, uint32(C+int32(uint32(d)>>4)))) = uint8(D)
	c = d
h:
	k = 0
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	e = F + c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	Fn10109(m, c, 0, b+16)
	a = m.M
	Y = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = Z
	Fn10109(m, c, 1, b)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(c)
	m.G0 = b + 2304
	return
a:
	return
c:
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	Fn9919(m, b+208, b+64)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto f
e:
	if o == 0 {
		goto d
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = P
	x = Fn10003(m, b+80)
	a = m.M
	if x == 0 {
		goto d
	}
	goto c
g:
	E = Fn10019(m, j, 72)
	a = m.M
	c = E
	goto h
}
func Fn485(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
func Fn514(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z int32
	var d, e, A, B, C, D, f, E, F, G, H, g, h, c, i, j int64
	var k, l, I, J int64
	var n, o, p, q float64
	r = m.G0
	b = r - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+224)) < 131073 {
		goto d
	}
	Fn8678(m, b+224)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	e = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(e+-1) {
		goto f
	}
	n = *(*float64)(unsafe.Add(a, uint32(l5)))
	o = float64(0)
	if base.F64_gt(n, o)|base.F64_lt(n, o) == 1 {
		goto e
	}
b:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if x == 0 {
		goto g
	}
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
h:
	m.G0 = b + 2272
	return
a:
	return
c:
	h = 6
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	i = 7
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	j = 4684461318680346624
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = j
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	l = 4680777130093576192
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	Fn9125(m, b+192, b+64, b+48, b+32, b+16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	Fn10015(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = D
	Fn10157(m, b+208, b+96, 141216, 2729112)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if 1 < uint64(f+-1) {
		goto i
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+208))
	q = float64(0)
	if base.F64_gt(p, q)|base.F64_lt(p, q) == 1 {
		goto b
	}
	goto c
f:
	if e == 0 {
		goto b
	}
	A = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = B
	u = Fn10003(m, b+112)
	a = m.M
	if u == 0 {
		goto b
	}
	goto e
i:
	if f == 0 {
		goto c
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	w = Fn10003(m, b+80)
	a = m.M
	if w == 0 {
		goto c
	}
	goto b
g:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	goto h
}
func Fn749(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var v, b, w, x, i, d, e, y, f, g, z, j, k, l, A, B int32
	var n, h, C, D, c int32
	var o, E, F, G, H, p, q, r, s, I, J, K, L, N, O, P int64
	var Q int64
	var R, S, t, u float64
	v = m.G0
	b = v - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(w-(b+144)) < 131073 {
		goto c
	}
	Fn8678(m, b+144)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
c:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = o
	i = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	R = *(*float64)(unsafe.Add(a, uint32(l1)))
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if E == 7 {
		goto e
	}
	e = i
f:
	if e == 0 {
		f = i
		goto g
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = y
g:
	if f == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[9])))
	if int32(uint32(g)>>16) != f {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	j = d + z
	k = g & 65535
	l = k << 3
	F = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	S = *(*float64)(unsafe.Add(a, uint32(j+l+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = S
h:
	p = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	Fn10157(m, b+112, b+64, 97528, 3010704)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	t = *(*float64)(unsafe.Add(a, uint32(l2)))
	u = *(*float64)(unsafe.Add(a, uint32(b)+112))
	s = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if s != 1 {
		goto i
	}
	c = base.B2i32(r == 1) & base.F64_eq(u, t)
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(c)
	m.G0 = b + 2192
	return
b:
	return
e:
	e = base.I32_trunc_sat_f64_u(R)
	goto f
d:
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	Fn9162(m, b+96, b+80, 245536, 3010632)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto h
i:
	n = base.I32_wrap_i64(r)
	h = base.I32_wrap_i64(s)
	if h&-129 != 67 {
		goto j
	}
	if n&-129 == 67 {
		I = *(*int64)(unsafe.Add(a, uint32(b)+120))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
		J = *(*int64)(unsafe.Add(a, uint32(b)+112))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
		K = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b))) = K
		L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
		C = Fn10130(m, b+16, b)
		a = m.M
		c = C
		goto a
	}
j:
	if h != n {
		c = 0
		goto a
	}
	if h == 4 {
		N = *(*int64)(unsafe.Add(a, uint32(b)+120))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
		O = *(*int64)(unsafe.Add(a, uint32(b)+112))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
		P = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
		Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
		D = Fn10146(m, b+48, b+32)
		a = m.M
		c = base.B2i32(D == 0)
		goto a
	}
	c = base.B2i32(base.I32_trunc_sat_f64_u(u) == base.I32_trunc_sat_f64_u(t))
	goto a
}
func Fn815(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, b, r, s, t, f, g, c, u, e, h, v, i, d, j, w int32
	var x, y, z, A, B, C int32
	var k, D, E, l, F, G, H, n, o, I, J, K, L, N, O, P int64
	var Q, p int64
	var R float64
	_ = t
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
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = k
	t = 0
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	g = 1
	c = Fn10114(m, l1, g)
	a = m.M
	u = Fn10113(m, f+4643, c)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	h = c + e
	v = 6
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = base.F64_convert_i32_u(u)
	Fn10056(m, c)
	a = m.M
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = E
	i = 2
	Fn9120(m, b+176, i)
	a = m.M
	R = *(*float64)(unsafe.Add(a, uint32(b)+176))
	d = e + base.I32_trunc_sat_f64_u(R)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(g)
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[10])))
	if j != 0 {
		goto c
	}
	w = Fn10115(m, 520696)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(w)
	l = 72
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	F = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	Fn9394(m, b+128, b+96, 2316912, b+80)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	o = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = o
	I = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	K = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	Fn9304(m, b+128, b+64, b+48, b+32)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn10113(m, f+4645, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(z)
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A != 0 {
		goto e
	}
	Fn10017(m, 42, 96824)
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
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(j)
	goto d
e:
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Q
	Fn9166(m, b+192, b+16, 6328, b, 4448040, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	m.G0 = b + 2256
	return
}
func Fn1104(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, p, q, r, s, d, t, u, v, w int32
	var c, e, f, x, y, g, z, A, h, B, C, D, i, j, E, F int64
	var G, H, I, J, K, L, N, O int64
	var k, l, P float64
	n = m.G0
	b = n - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(o-(b+272)) < 131073 {
		goto c
	}
	Fn8678(m, b+272)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	e = 4624070917402656768
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	f = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	Fn9906(m, l0, b+144, b+128)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	k = *(*float64)(unsafe.Add(a, uint32(l0)))
	l = float64(0)
	if base.F64_gt(k, l)|base.F64_lt(k, l) != 1 {
		goto b
	}
d:
	m.G0 = b + 2320
	return
a:
	return
b:
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	d = s + l1
	P = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = P
	h = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	B = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	Fn10157(m, b+240, b+96, 376, 3202584)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	Fn8763(m, b+192, b+80)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	j = 4681558882860924928
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	E = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	Fn9218(m, b+224, b+64, b+48, b+32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	Fn9881(m, b+160, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	goto d
e:
	if g == 0 {
		goto b
	}
	z = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	r = Fn10003(m, b+112)
	a = m.M
	if r != 0 {
		goto d
	}
	goto b
	goto b
}
func Fn1106(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, b, v, w, i, c, d, x, e, g, y, j, k, l, z, A int32
	var B, h int32
	var C, D, n, o float64
	var E, F, G, H, p, q, f, r, s, I, J, t, K, L int64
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
	i = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	C = *(*float64)(unsafe.Add(a, uint32(l1)))
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if E == 7 {
		goto e
	}
	d = i
f:
	if d == 0 {
		e = i
		goto g
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = x
g:
	if e == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[11])))
	if int32(uint32(g)>>16) != e {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	j = c + y
	k = g & 65535
	l = k << 3
	F = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = F
	D = *(*float64)(unsafe.Add(a, uint32(j+l+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = D
h:
	p = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = q
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	r = 4687665020685778944
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	s = 4689066073377472512
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	Fn9876(m, b+128, b+64, b+48, b+32, b+16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if 1 < uint64(t+-1) {
		goto i
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+128))
	o = float64(0)
	h = base.F64_gt(n, o) | base.F64_lt(n, o)
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(h)
	m.G0 = b + 2224
	return
a:
	return
e:
	d = base.I32_trunc_sat_f64_u(C)
	goto f
c:
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	Fn9162(m, b+144, b+80, 244760, 3622488)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto h
i:
	if base.B2i32(t == 0) != 0 {
		h = 0
		goto d
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	B = Fn10003(m, b)
	a = m.M
	h = B
	goto d
}
func Fn1195(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var v, b, w, x, i, d, e, y, f, g, z, j, k, l, A, B int32
	var n, h, C, D, c int32
	var o, E, F, G, H, p, q, r, s, I, J, K, L, N, O, P int64
	var Q int64
	var R, S, t, u float64
	v = m.G0
	b = v - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(w-(b+144)) < 131073 {
		goto c
	}
	Fn8678(m, b+144)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
c:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = o
	i = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	R = *(*float64)(unsafe.Add(a, uint32(l1)))
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if E == 7 {
		goto e
	}
	e = i
f:
	if e == 0 {
		f = i
		goto g
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = y
g:
	if f == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[12])))
	if int32(uint32(g)>>16) != f {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	j = d + z
	k = g & 65535
	l = k << 3
	F = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	S = *(*float64)(unsafe.Add(a, uint32(j+l+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = S
h:
	p = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	Fn10157(m, b+112, b+64, 263048, 3582456)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	t = *(*float64)(unsafe.Add(a, uint32(l2)))
	u = *(*float64)(unsafe.Add(a, uint32(b)+112))
	s = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if s != 1 {
		goto i
	}
	c = base.B2i32(r == 1) & base.F64_eq(u, t)
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(c)
	m.G0 = b + 2192
	return
b:
	return
e:
	e = base.I32_trunc_sat_f64_u(R)
	goto f
d:
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	Fn9162(m, b+96, b+80, 245536, 3582384)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto h
i:
	n = base.I32_wrap_i64(r)
	h = base.I32_wrap_i64(s)
	if h&-129 != 67 {
		goto j
	}
	if n&-129 == 67 {
		I = *(*int64)(unsafe.Add(a, uint32(b)+120))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
		J = *(*int64)(unsafe.Add(a, uint32(b)+112))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
		K = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b))) = K
		L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
		C = Fn10130(m, b+16, b)
		a = m.M
		c = C
		goto a
	}
j:
	if h != n {
		c = 0
		goto a
	}
	if h == 4 {
		N = *(*int64)(unsafe.Add(a, uint32(b)+120))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
		O = *(*int64)(unsafe.Add(a, uint32(b)+112))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
		P = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
		Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
		D = Fn10146(m, b+48, b+32)
		a = m.M
		c = base.B2i32(D == 0)
		goto a
	}
	c = base.B2i32(base.I32_trunc_sat_f64_u(u) == base.I32_trunc_sat_f64_u(t))
	goto a
}
func Fn1254(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, n, o, h, c, p, d, q, r, s, i, t, u int32
	var v, w, x, y float64
	var j, z, A, B, C, D, e, E, F, G, H, f, k, I, J, K int64
	var g, L, N, O, P, Q, R int64
	l = m.G0
	b = l - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(n-(b+352)) < 131073 {
		goto b
	}
	Fn8678(m, b+352)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	v = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = v
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = j
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	d = h + p
	z = int64(*(*uint8)(unsafe.Add(a, uint32(d)+336)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = z
	w = *(*float64)(unsafe.Add(a, uint32(d)+328))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = w
	x = *(*float64)(unsafe.Add(a, uint32(d)+344))
	A = int64(*(*uint8)(unsafe.Add(a, uint32(d)+352)))
	B = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = x
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	Fn9878(m, b+288, b+176, b+160)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	E = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = H
	Fn9870(m, b+272, b+144, b+128, b+112)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	i = h + s
	y = *(*float64)(unsafe.Add(a, uint32(i)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = y
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	k = int64(*(*uint8)(unsafe.Add(a, uint32(i)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	I = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = K
	Fn9870(m, b+240, b+96, b+80, b+64)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	L = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		m.G0 = b + 2400
		return
	}
a:
	return
}
func Fn1323(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var u, b, v, w, x, y, i, z, A, B, j, C, D int32
	var k, l, n, o, E, e, F, G, p, q, r, H, f, I, J, c int64
	var K, L, g, s, N, h, t, d float64
	u = m.G0
	b = u - 2208
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(v-(b+144)) < 131073 {
		goto e
	}
	Fn8678(m, b+144)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
e:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = k
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if x != 2 {
		goto f
	}
	K = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(K) != 1 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	i = y + l1
	L = *(*float64)(unsafe.Add(a, uint32(i)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = L
	l = int64(*(*uint8)(unsafe.Add(a, uint32(i)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = n
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	E = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	Fn9878(m, b+2192, b+32, b+16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	e = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = g
	if 1 < uint64(e+-1) {
		goto g
	}
	s = float64(0)
	if base.F64_gt(g, s)|base.F64_lt(g, s) != 1 {
		goto d
	}
	c = e
	d = g
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	m.G0 = b + 2208
	return
c:
	return
f:
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	j = B + l1
	N = *(*float64)(unsafe.Add(a, uint32(j)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = N
	p = int64(*(*uint8)(unsafe.Add(a, uint32(j)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = p
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = q
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	H = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	Fn9878(m, b+2192, b+80, b+64)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	f = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = h
	if 1 < uint64(f+-1) {
		goto h
	}
	t = float64(0)
	if base.F64_gt(h, t)|base.F64_lt(h, t) != 1 {
		goto b
	}
	c = f
	d = h
	goto a
d:
	c = 195
	d = float64(560)
	goto a
g:
	if e == 0 {
		goto d
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	A = Fn10003(m, b)
	a = m.M
	if A != 0 {
		c = e
		d = g
		goto a
	}
	goto d
b:
	c = 195
	d = float64(568)
	goto a
h:
	if f == 0 {
		goto b
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
	D = Fn10003(m, b+48)
	a = m.M
	if D != 0 {
		c = f
		d = h
		goto a
	}
	goto b
	goto b
}
func Fn1738(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var i, a, j, k, l, n, o, d, p, q, r, s, t, u int32
	var c, v, w, e, x, y, z, A, B, C, D, E, F, G, H, I int64
	var J, K, L, N, O, f int64
	var g, h, P float64
	i = m.G0
	a = i - 2272
	m.G0 = a
	if 33030144 <= uint32(a+208) {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(j-(a+208)) < 131073 {
		goto c
	}
	Fn8678(m, a+208)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = c
	v = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = v
	w = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = w
	Fn1739(m, a+2256, a+128)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	if 1 < uint64(e+-1) {
		goto f
	}
	g = *(*float64)(unsafe.Add(b, uint32(a)+2256))
	h = float64(0)
	if base.F64_gt(g, h)|base.F64_lt(g, h) == 1 {
		goto d
	}
b:
	f = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(b, uint32(l0))) = f
	m.G0 = a + 2272
	return
a:
	return
d:
	o = *(*int32)(unsafe.Add(b, _consts[0]))
	d = o + l1
	z = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = z
	P = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+2256)) = P
	A = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = A
	B = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = B
	Fn10157(m, a+192, a+96, 214592, 5428104)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(a)+200))
	if q != 9 {
		goto g
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = D
	Fn8799(m, a+176, a+64)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
e:
	G = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = H
	Fn10157(m, a+160, a+48, 3152, 5428248)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = L
	N = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = N
	O = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = O
	Fn9901(m, a+144, a+32, a+16, a)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
f:
	if e == 0 {
		goto b
	}
	x = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = y
	n = Fn10003(m, a+112)
	b = m.M
	if n == 0 {
		goto b
	}
	goto d
g:
	E = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = F
	Fn10157(m, a+176, a+80, 46288, 5428176)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn1796(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, a, i, j, k, l, n, o, p int32
	var c, e, q, r, s, t, u, v, w, x, y, z, A, B, C, D int64
	var E, F, f, g, d, G, H int64
	var I float64
	h = m.G0
	a = h - 2272
	m.G0 = a
	if 33030144 <= uint32(a+224) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[1]))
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
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = c
	e = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if e == c {
		goto c
	}
	if e != 7 {
		goto e
	}
	I = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.I32_trunc_sat_f64_u(I) == 0 {
		goto c
	}
e:
	q = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = q
	r = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = r
	Fn10157(m, a+208, a+48, 274544, 3117696)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = s
	t = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = t
	Fn10157(m, a+192, a+32, 272000, 3117768)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+216))
	if u&4294967167 != 67 {
		goto f
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = w
g:
	z = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+200))
	if B&4294967167 != 67 {
		goto h
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = D
d:
	f = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = f
	g = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = g
	d = 195
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = 4688460792226381824
	G = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = 4688461204543242240
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = 4688461754299056128
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	Fn10143(m, l0, 5, a+64)
	b = m.M
	m.G0 = a + 2272
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	x = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = y
	Fn9072(m, a+144, a+16)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto g
h:
	E = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a))) = F
	Fn9072(m, a+144, a)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1836(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, b, o, p, q, c, r, s, t, u int32
	var v, w, x, y float64
	var d, f, g, z, A, B, C, D, E, F, G, h, i, e, H, I int64
	var J, K, j, k, L, N, l int64
	n = m.G0
	b = n - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(o-(b+288)) < 131073 {
		goto b
	}
	Fn8678(m, b+288)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	c = q + l1
	v = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = v
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	w = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[13])))
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = w
	z = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	C = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = B
	Fn9876(m, b+240, b+176, b+160, b+144, b+128)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = G
	Fn9887(m, b+208, b+112, b+96)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	x = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = x
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = i
	y = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[16])))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = y
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	H = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	K = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	Fn9876(m, b+208, b+80, b+64, b+48, b+32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	Fn9887(m, b+208, b+16, b)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		l = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
		*(*int64)(unsafe.Add(a, uint32(l0))) = l
		m.G0 = b + 2336
		return
	}
a:
	return
}
func Fn1931(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, b, o, p, q, r, s, d, t, u int32
	var f, g, v, w, h, i, c, j, x, y, e, z, A, B, C, D int64
	var E, F, G, H, I int64
	var k, l, J, K float64
	n = m.G0
	b = n - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(o-(b+272)) < 131073 {
		goto c
	}
	Fn8678(m, b+272)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
c:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f
	g = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(g+-1) {
		goto d
	}
	k = *(*float64)(unsafe.Add(a, uint32(l2)))
	l = float64(0)
	if base.F64_gt(k, l)|base.F64_lt(k, l) != 1 {
		goto a
	}
e:
	h = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	i = 6
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	j = 7
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	d = s + l1
	x = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = x
	J = *(*float64)(unsafe.Add(a, uint32(d)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = J
	K = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[17])))
	y = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[18]))))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	Fn9121(m, b+224, b+112, b+96, b+80)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	z = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	D = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	F = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn9933(m, b+144, b+64, b+48, b+32, b+16, b)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
		I = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = I
		m.G0 = b + 2320
		return
	}
b:
	return
a:
	Fn10017(m, 42, 870864)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if g == 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = w
	q = Fn10003(m, b+128)
	a = m.M
	if q != 0 {
		goto e
	}
	goto a
	goto a
}
func Fn1965(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, b, E, F, k, c, d, G, e, i, H, l, n, o, I, p int32
	var q, f, J, g, j, K, r, s, t, L, u int32
	var N, O, v, w, h, x, P, Q, y, z, A float64
	var R, S, T, U, V, B, W, X, Y, Z, aa, C int64
	D = m.G0
	b = D - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(E-(b+48)) < 131073 {
		goto b
	}
	Fn8678(m, b+48)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	N = *(*float64)(unsafe.Add(a, uint32(l1)))
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if R == 7 {
		goto e
	}
	d = k
f:
	if d == 0 {
		e = k
		goto g
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = G
g:
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[19])))
	if int32(uint32(i)>>16) != e {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	l = c + H
	n = i & 65535
	o = n << 3
	S = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	p = l + o + i&65528 + 8
	B = S
h:
	O = *(*float64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	v = float64(1)
	if base.I32_trunc_sat_f64_u(O) != 0 {
		goto i
	}
	w = float64(0)
j:
	if base.I32_wrap_i64(B) != 0 {
		goto k
	}
	h = w
l:
	*(*float64)(unsafe.Add(a, uint32(l0))) = h
	x = float64(0)
	if base.F64_gt(h, x)|base.F64_lt(h, x) != 0 {
		goto m
	}
	q = 0
	P = *(*float64)(unsafe.Add(a, uint32(l1)))
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if W == 7 {
		goto n
	}
	f = q
o:
	if f == 0 {
		g = q
		goto p
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = J
p:
	if g == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[20])))
	if int32(uint32(j)>>16) != g {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	r = c + K
	s = j & 65535
	t = s << 3
	X = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	u = r + t + j&65528 + 8
	C = X
q:
	Q = *(*float64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	y = float64(1)
	if base.I32_trunc_sat_f64_u(Q) != 0 {
		goto r
	}
	z = float64(0)
s:
	if base.I32_wrap_i64(C) != 0 {
		goto t
	}
	A = z
u:
	*(*float64)(unsafe.Add(a, uint32(l0))) = A
m:
	m.G0 = b + 2096
	return
a:
	return
e:
	d = base.I32_trunc_sat_f64_u(N)
	goto f
c:
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	Fn9162(m, b+32, b+16, 511360, 4430184)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	V = int64(*(*uint32)(unsafe.Add(a, uint32(b)+40)))
	p = b + 32
	B = V
	goto h
i:
	w = v
	goto j
k:
	h = v
	goto l
n:
	f = base.I32_trunc_sat_f64_u(P)
	goto o
d:
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Z
	Fn9162(m, b+32, b, 482320, 4430256)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	aa = int64(*(*uint32)(unsafe.Add(a, uint32(b)+40)))
	u = b + 32
	C = aa
	goto q
r:
	z = y
	goto s
t:
	A = y
	goto u
}
func Fn2227(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, b, u, v, w, x, g, c, d, y, e, f, z, h, i, j int32
	var A, B int32
	var k, l, C, D, n, E, F, G, H, I, J, o, p, K, L, N int64
	var O, q int64
	var r, s, P, Q float64
	t = m.G0
	b = t - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(u-(b+176)) < 131073 {
		goto b
	}
	Fn8678(m, b+176)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	k = 4631811479262199808
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = k
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	Fn9906(m, b+144, b+96, b+80)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if 1 < uint64(n+-1) {
		goto g
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+144))
	s = float64(0)
	if base.F64_gt(r, s)|base.F64_lt(r, s) == 1 {
		goto c
	}
d:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
h:
	m.G0 = b + 2224
	return
a:
	return
c:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	P = *(*float64)(unsafe.Add(a, uint32(l1)))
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
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[21])))
	if int32(uint32(f)>>16) != e {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + z
	i = f & 65535
	j = i << 3
	H = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = H
	Q = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = Q
f:
	o = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	Fn9870(m, l0, b+32, b+16, b)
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
	E = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	x = Fn10003(m, b+64)
	a = m.M
	if x == 0 {
		goto d
	}
	goto c
i:
	d = base.I32_trunc_sat_f64_u(P)
	goto j
e:
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
	Fn9162(m, b+112, b+48, 305936, 3497856)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn2304(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var q, a, r, s, e, t, j, u, v, w, k, x, f int32
	var c, y, z, A, B, C, g, l, D, E, F, G, H, d, n, o int64
	var I, J, K, p, h, L, N int64
	var O, P, Q, i float64
	q = m.G0
	a = q - 2208
	m.G0 = a
	if 33030144 <= uint32(a+160) {
		goto c
	}
	r = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(r-(a+160)) < 131073 {
		goto c
	}
	Fn8678(m, a+160)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = c
	y = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	e = base.I32_wrap_i64(y)
	if uint32(e+-80) < 12 {
		d = c
		goto b
	}
	if e == 72 {
		d = c
		goto b
	}
	if e == 195 {
		d = c
		goto b
	}
	z = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = z
	A = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = A
	Fn9115(m, a+144, a+96)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = C
	Fn10116(m, a+80)
	b = m.M
	O = *(*float64)(unsafe.Add(b, uint32(a)+144))
	j = base.I32_trunc_sat_f64_u(O)
	g = *(*int64)(unsafe.Add(b, uint32(a)+152))
	l = g & 4294967295
	if l != 0 {
		goto e
	}
	if j == 0 {
		d = g
		goto b
	}
e:
	D = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = E
	Fn8912(m, a+128, a+64)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = G
	Fn9207(m, a+128, a+48)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+136))
	P = *(*float64)(unsafe.Add(b, uint32(a)+128))
	k = base.B2i32(l == 0) | base.B2i32(j != 0)
	p = g
	h = H
	i = P
f:
	if p != 0 {
		goto g
	}
	if k == 0 {
		goto h
	}
g:
	Fn10117(m)
	b = m.M
	L = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = N
	Fn9116(m, a+128, a)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
h:
	if h != 1 {
		goto i
	}
	f = base.F64_eq(i, float64(1))
d:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_convert_i32_u(f)
	m.G0 = a + 2208
	return
a:
	return
b:
	n = 1
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = n
	o = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = o
	I = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	J = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = I
	Fn9878(m, a+128, a+32, a+16)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(b, uint32(a)+136))
	Q = *(*float64)(unsafe.Add(b, uint32(a)+128))
	k = 0
	p = d
	h = K
	i = Q
	goto f
i:
	if base.I32_wrap_i64(h) != 1 {
		f = 0
		goto d
	}
	f = base.B2i32(base.I32_trunc_sat_f64_u(i) == 1)
	goto d
}
func Fn2315(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, b, t, u, v, w, g, c, d, x, e, f, y, h, i, j int32
	var z, A, B int32
	var k, l, n, C, D, E, F, G, H, I, J, o, p, q, r, K int64
	var L, N, O int64
	var P, Q float64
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
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = k
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto e
	}
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	n = 4683475331628138496
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = n
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	Fn9166(m, b+176, b+96, 139696, b+80, 2968224, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = F
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	P = *(*float64)(unsafe.Add(a, uint32(l1)))
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if G == 7 {
		goto f
	}
	d = g
g:
	if d == 0 {
		e = g
		goto h
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = x
h:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[22])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + y
	i = f & 65535
	j = i << 3
	H = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	Q = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = Q
d:
	o = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	r = 4683932453587386368
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		m.G0 = b + 2240
		return
	}
a:
	return
e:
	Fn10017(m, 42, 96824)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	d = base.I32_trunc_sat_f64_u(P)
	goto g
c:
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = J
	Fn9162(m, b+128, b+64, 245008, 2968296)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn2318(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var j, b, k, l, n, o, e, p, q, r, s int32
	var c, t, u, f, v, w, x, g, h, y, z, A, B, C, D, E int64
	var F, G, H, I, J, K, L, N, O int64
	var d, i, P float64
	j = m.G0
	b = j - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+272)) < 131073 {
		goto b
	}
	Fn8678(m, b+272)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	t = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = u
	n = Fn10129(m, b+176, 102184, 18)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	d = base.F64_convert_i32_s(n)
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	i = float64(0)
	if base.F64_gt(d, i)|base.F64_lt(d, i) != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	e = o + l1
	P = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = P
	f = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	v = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = v
	Fn10157(m, b+240, b+160, 376, 3201360)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = x
	Fn8763(m, b+208, b+144)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	h = 4687669143854383104
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	y = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	Fn9218(m, b+224, b+128, b+112, b+96)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	O = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	Fn9924(m, l0, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	m.G0 = b + 2320
	return
a:
	return
}
func Fn2553(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, a, i, j, k, l, n, o, p int32
	var c, e, q, r, s, t, u, v, w, x, y, z, A, B, C, D int64
	var E, F, f, g, d, G, H int64
	var I float64
	h = m.G0
	a = h - 2272
	m.G0 = a
	if 33030144 <= uint32(a+224) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[1]))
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
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = c
	e = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if e == c {
		goto c
	}
	if e != 7 {
		goto e
	}
	I = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.I32_trunc_sat_f64_u(I) == 0 {
		goto c
	}
e:
	q = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = q
	r = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = r
	Fn10157(m, a+208, a+48, 271056, 3116256)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = s
	t = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = t
	Fn10157(m, a+192, a+32, 271072, 3116328)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+216))
	if u&4294967167 != 67 {
		goto f
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = w
g:
	z = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+200))
	if B&4294967167 != 67 {
		goto h
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = D
d:
	f = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = f
	g = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = g
	d = 195
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = 4688402792988016640
	G = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = 4688403755060690944
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = 4687509439790448640
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	Fn10143(m, l0, 5, a+64)
	b = m.M
	m.G0 = a + 2272
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	x = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = y
	Fn9072(m, a+144, a+16)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto g
h:
	E = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a))) = F
	Fn9072(m, a+144, a)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn2557(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var j, b, k, l, n, o, e, p, q, r, s int32
	var c, t, u, f, v, w, x, g, h, y, z, A, B, C, D, E int64
	var F, G, H, I, J, K, L, N, O int64
	var d, i, P float64
	j = m.G0
	b = j - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+272)) < 131073 {
		goto b
	}
	Fn8678(m, b+272)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	t = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = u
	n = Fn10129(m, b+176, 98296, 11)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	d = base.F64_convert_i32_s(n)
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	i = float64(0)
	if base.F64_gt(d, i)|base.F64_lt(d, i) != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	e = o + l1
	P = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = P
	f = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	v = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = v
	Fn10157(m, b+240, b+160, 376, 3637176)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = x
	Fn8763(m, b+208, b+144)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	h = 4687669143854383104
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	y = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	Fn9218(m, b+224, b+128, b+112, b+96)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	O = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	Fn9924(m, l0, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	m.G0 = b + 2320
	return
a:
	return
}
func Fn2673(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	O = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[23])))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = O
	i = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[24]))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	z = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = z
	Fn10157(m, b+160, b+112, 127168, 5648208)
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
	Fn10157(m, b+128, b+32, 721928, 5648280)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l
	P = *(*float64)(unsafe.Add(a, uint32(b)+128))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = P
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	w = Fn10113(m, v+6410, c)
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
	Fn9166(m, b+144, b+16, 244040, b, 5648640, 1)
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
func Fn2724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, b, h, i, j, c, k, l, n, o, p, q, r, s int32
	var d, e, t, u, v, w, x, y, z, A, B, C, D, E, F, G int64
	var H, I, J, K, L, N, O, P, Q, R, f int64
	var S float64
	g = m.G0
	b = g - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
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
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	c = j + l1
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	S = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = S
	if e != 6 {
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	Fn8974(m, b+176, b+80, b+64, b+48)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	J = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	Fn2723(m, b+208, b+32)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto e
	}
	L = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	Fn9166(m, b+176, b+16, 96504, b, 4458984, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto f
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
g:
	m.G0 = b + 2272
	return
a:
	return
c:
	z = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = A
	Fn10157(m, b+192, b+160, 26152, 6252864)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	Fn9876(m, b+176, b+144, b+128, b+112, b+96)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto d
e:
	Fn10017(m, 42, 96824)
	a = m.M
	s = m.ExcPending
	if s != 0 {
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
func Fn2773(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, t, u, j, c, d, e, v, f, i, w, k, l, n, x int32
	var y, z int32
	var o, p, A, B, C, D, E, q, F, g, h, G, H, I, J, K int64
	var L int64
	var r, N, O float64
	s = m.G0
	b = s - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(t-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = o
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	d = c + l1
	p = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = p
	r = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = r
	if p == 7 {
		goto e
	}
	e = j
f:
	if e == 0 {
		f = j
		goto g
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = v
g:
	if f == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[25])))
	if int32(uint32(i)>>16) != f {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	k = c + w
	l = i & 65535
	n = l << 3
	A = int64(*(*uint8)(unsafe.Add(a, uint32(k+l+n&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = A
	N = *(*float64)(unsafe.Add(a, uint32(k+n+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = N
d:
	D = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = E
	O = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = O
	q = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	F = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	Fn10157(m, b+144, b+80, 127048, 3866424)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = 2
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	h = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	G = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		m.G0 = b + 2256
		return
	}
a:
	return
e:
	e = base.I32_trunc_sat_f64_u(r)
	goto f
c:
	B = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	Fn9162(m, b+160, b+96, 444672, 3866352)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn2843(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, b, p, q, g, c, d, r, e, f, s, h, i, j, t, u int32
	var v, w, x int32
	var y, z, A, B, C, D, k, l, E, F, G, H, I, J, K, L int64
	var N, O, P, Q, R, S, n int64
	var T, U float64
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
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = z
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	T = *(*float64)(unsafe.Add(a, uint32(l1)))
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if A == 7 {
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
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[26])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + s
	i = f & 65535
	j = i << 3
	B = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = B
	U = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = U
d:
	k = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = l
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	Fn9876(m, b+144, b+112, b+96, b+80, b+64)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	Fn10157(m, b+176, b+48, 268120, 5939088)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	Fn10157(m, b+160, b+32, 111736, 5939160)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = S
	Fn9887(m, b+144, b+16, b)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		n = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
		*(*int64)(unsafe.Add(a, uint32(l0))) = n
		m.G0 = b + 2240
		return
	}
a:
	return
e:
	d = base.I32_trunc_sat_f64_u(T)
	goto f
c:
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = D
	Fn9162(m, b+144, b+128, 872176, 5939016)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn2864(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, b, h, i, j, c, k, l, n, o, p, q, r, s int32
	var d, e, t, u, v, w, x, y, z, A, B, C, D, E, F, G int64
	var H, I, J, K, L, N, O, P, Q, R, f int64
	var S float64
	g = m.G0
	b = g - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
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
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	c = j + l1
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	S = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = S
	if e != 6 {
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	Fn8974(m, b+176, b+80, b+64, b+48)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	J = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	Fn2863(m, b+208, b+32)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto e
	}
	L = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	Fn9166(m, b+176, b+16, 96504, b, 3754824, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto f
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
g:
	m.G0 = b + 2272
	return
a:
	return
c:
	z = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = A
	Fn10157(m, b+192, b+160, 26152, 6215856)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	Fn9876(m, b+176, b+144, b+128, b+112, b+96)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto d
e:
	Fn10017(m, 42, 96824)
	a = m.M
	s = m.ExcPending
	if s != 0 {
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
func Fn2874(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var o, a, p, q, r, s, t, d, e, u, v, w int32
	var f, x, y, z, A, B, C, D, E, g, h, i, j, c, k, l int64
	var F, G, H, I, n int64
	var J float64
	o = m.G0
	a = o - 2352
	m.G0 = a
	if 33030144 <= uint32(a+288) {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(p-(a+288)) < 131073 {
		goto b
	}
	Fn8678(m, a+288)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = f
	x = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = x
	y = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = y
	r = Fn10129(m, a+112, 214544, 5)
	b = m.M
	if r != 0 {
		goto c
	}
	z = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = z
	A = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = A
	s = Fn10129(m, a+96, 214584, 4)
	b = m.M
	if s != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(b, _consts[0]))
	d = t + l1
	J = *(*float64)(unsafe.Add(b, uint32(d)+8))
	e = int32(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = base.I64_extend_i32_u(e)
	*(*float64)(unsafe.Add(b, uint32(a)+2336)) = J
	if e&127 != 67 {
		goto e
	}
	B = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = C
d:
	g = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = g
	h = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = h
	i = 195
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = 4692603752039841792
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = 4692604026917748736
	Fn10143(m, a+256, 3, a+192)
	b = m.M
	j = 6
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = j
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = c
	k = 7
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	l = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	F = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = G
	Fn9118(m, a+176, a+64, a+48, a+32, a+16)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a))) = I
	Fn10015(m, a)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	n = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(b, uint32(l0))) = n
	m.G0 = a + 2352
	return
e:
	D = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = E
	Fn9072(m, a+240, a+80)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn2901(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, p, q, r, s, d, t, u, v, w int32
	var c, e, f, x, y, g, z, A, h, B, C, D, i, j, E, F int64
	var G, H, I, J, K, L, N, O int64
	var k, l, P float64
	n = m.G0
	b = n - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(o-(b+272)) < 131073 {
		goto c
	}
	Fn8678(m, b+272)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	e = 4631811479262199808
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	f = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	Fn9906(m, l0, b+144, b+128)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	k = *(*float64)(unsafe.Add(a, uint32(l0)))
	l = float64(0)
	if base.F64_gt(k, l)|base.F64_lt(k, l) != 1 {
		goto b
	}
d:
	m.G0 = b + 2320
	return
a:
	return
b:
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	d = s + l1
	P = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = P
	h = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	B = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	Fn10157(m, b+240, b+96, 376, 3202512)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	Fn8763(m, b+192, b+80)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	j = 4681551736035344384
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	E = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	Fn9218(m, b+224, b+64, b+48, b+32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	Fn9881(m, b+160, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	goto d
e:
	if g == 0 {
		goto b
	}
	z = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	r = Fn10003(m, b+112)
	a = m.M
	if r != 0 {
		goto d
	}
	goto b
	goto b
}
func Fn2906(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var k, a, l, n, o, p, q, r, d, s, e, t int32
	var c, f, u, v, g, h, w, x, i, j, y, z, A, B, C, D int64
	var E, F, G, H, I, J, K, L int64
	var N, O float64
	k = m.G0
	a = k - 2320
	m.G0 = a
	if 33030144 <= uint32(a+272) {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, _consts[1]))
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
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	f = 1
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c
	u = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = f
	Fn9878(m, a+256, a+144, a+128)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = 1
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = g
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = h
	w = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = g
	Fn9878(m, a+240, a+112, a+96)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(b, uint32(a)+264))
	if base.I32_wrap_i64(i) == 4 {
		goto c
	}
	j = *(*int64)(unsafe.Add(b, uint32(a)+248))
	if j&4294967295 != 4 {
		goto d
	}
c:
	y = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = B
	Fn9070(m, a+224, 1, a+48, a+32)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
e:
	t = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if t == 0 {
		goto f
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = H
	I = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = I
	J = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = J
	Fn10004(m, l0, a+16, a)
	b = m.M
g:
	m.G0 = a + 2320
	return
a:
	return
d:
	if i == 1 {
		d = a + 256
		goto h
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = D
	Fn9067(m, a+176, a+80)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = a + 176
h:
	N = *(*float64)(unsafe.Add(b, uint32(d)))
	if j == 1 {
		e = a + 240
		goto i
	}
	E = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = F
	Fn9067(m, a+160, a+64)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = a + 160
i:
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = 1
	O = *(*float64)(unsafe.Add(b, uint32(e)))
	*(*float64)(unsafe.Add(b, uint32(a)+224)) = base.F64_sub(N, O)
	goto e
f:
	K = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(l0))) = L
	goto g
}
func Fn2981(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	O = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[23])))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = O
	i = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[24]))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	z = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = z
	Fn10157(m, b+160, b+112, 127168, 5584776)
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
	Fn10157(m, b+128, b+32, 721928, 5584848)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l
	P = *(*float64)(unsafe.Add(a, uint32(b)+128))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = P
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	w = Fn10113(m, v+6220, c)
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
	Fn9166(m, b+144, b+16, 244040, b, 5585208, 1)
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
func Fn3155(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, l, n, o, p, q, e, f, c, r, g, s, t int32
	var d, u, v, w, x, y, z, A, B, C, D, E, F, h, G, H int64
	var I, J, K, L, N int64
	var O, P float64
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
	Fn8678(m, b+192)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if u&4294967167 != 67 {
		goto d
	}
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	Fn3154(m, l0, l1, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	m.G0 = b + 2240
	return
a:
	return
d:
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	Fn10157(m, b+176, b+96, 139696, 5865720)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	o = Fn10129(m, b+80, 596568, 6)
	a = m.M
	if o == 0 {
		goto e
	}
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	Fn10157(m, b+160, b+64, 594416, 5865792)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	Fn3154(m, b+128, l1, b+48)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+128))
	F = *(*int64)(unsafe.Add(a, uint32(b)+136))
	e = 2
	Fn9120(m, b+144, e)
	a = m.M
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	P = *(*float64)(unsafe.Add(a, uint32(b)+144))
	c = f + base.I32_trunc_sat_f64_u(P)
	r = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(F)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = O
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4693371692192366592
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(e)
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[27])))
	if g != 0 {
		goto f
	}
	s = Fn10115(m, 845120)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(s)
	h = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	G = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	Fn9394(m, b+128, b+32, 2541696, b+16)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
g:
	J = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	goto c
e:
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	goto c
f:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(g)
	goto g
}
func Fn3174(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, p, q, r, s, d, t, u, v, w int32
	var c, e, f, x, y, g, z, A, h, B, C, D, i, j, E, F int64
	var G, H, I, J, K, L, N, O int64
	var k, l, P float64
	n = m.G0
	b = n - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(o-(b+272)) < 131073 {
		goto c
	}
	Fn8678(m, b+272)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	e = 4631811479262199808
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	f = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	Fn9906(m, l0, b+144, b+128)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	k = *(*float64)(unsafe.Add(a, uint32(l0)))
	l = float64(0)
	if base.F64_gt(k, l)|base.F64_lt(k, l) != 1 {
		goto b
	}
d:
	m.G0 = b + 2320
	return
a:
	return
b:
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	d = s + l1
	P = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = P
	h = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	B = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	Fn10157(m, b+240, b+96, 376, 3611616)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	Fn8763(m, b+192, b+80)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	j = 4681551736035344384
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	E = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	Fn9218(m, b+224, b+64, b+48, b+32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	Fn9881(m, b+160, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	goto d
e:
	if g == 0 {
		goto b
	}
	z = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	r = Fn10003(m, b+112)
	a = m.M
	if r != 0 {
		goto d
	}
	goto b
	goto b
}
func Fn3302(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, b, s, t, d, e, u, j, v, w, k, l, g, x, y, z int32
	var n, A, B int32
	var C, D, E, F, G, o, H, h float64
	var p, I, J, K, c, L, i, q, N, O, f, P, Q, R, S, T int64
	var U, V, W, X int64
	r = m.G0
	b = r - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+208)) < 131073 {
		goto c
	}
	Fn8678(m, b+208)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
c:
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = d + l1
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	j = d + u
	C = *(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[28])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = C
	p = int64(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[29]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = p
	D = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p
	I = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = I
	Fn10157(m, b+176, b+96, 741528, 5833824)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	J = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = J
	E = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = E
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	k = d + w
	K = int64(*(*uint8)(unsafe.Add(a, uint32(k)+2480)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = K
	F = *(*float64)(unsafe.Add(a, uint32(k)+2472))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = F
	l = base.I32_trunc_sat_f64_u(D)
	g = d + l
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if x == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if y == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = *(*int64)(unsafe.Add(a, uint32(d+z)))
	if c == 0 {
		goto a
	}
	if 18444492273895866367 < uint64(c) {
		goto e
	}
	f = 1
	h = base.F64_reinterpret_i64(c)
d:
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = h
	P = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	X = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = X
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		m.G0 = b + 2256
		return
	}
b:
	return
a:
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(l)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	N = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = N
	Fn9424(m, b+128, b+80, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+136))
	H = *(*float64)(unsafe.Add(a, uint32(b)+128))
	f = O
	h = H
	goto d
e:
	if c&4398046511104 == 0 {
		goto f
	}
	n = b + 128
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(n))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
	L = *(*int64)(unsafe.Add(a, uint32(b)+136))
	G = *(*float64)(unsafe.Add(a, uint32(b)+128))
	i = L
	o = G
g:
	if base.I32_wrap_i64(i) != 0 {
		f = i
		h = o
		goto d
	}
	goto a
f:
	i = int64(uint64(c)>>43) & 255
	o = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto g
}
func Fn3701(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, p, h, q, r, s, t, k, u, v, w, e, x, y, z, A int64
	var B, C, D, E, F, G int64
	var H, b, I, c, J, d, K, i, L, l, N, f, O, n, P, Q int32
	var R, S, g, T, U int32
	var V, o, W, X, Y, Z float64
	_ = U
	j = 0
	H = m.G0
	b = H - 288
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = j
	I = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if I != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	d = c + J
	p = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	V = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = V
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	i = c + K
	h = int64(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h
	o = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = o
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	l = c + L
	q = int64(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[31]))))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = q
	W = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[32])))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = W
	X = *(*float64)(unsafe.Add(a, uint32(d)+24))
	r = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	s = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	Fn10157(m, b+176, b+128, 538280, 5808768)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+176))
	t = *(*int64)(unsafe.Add(a, uint32(b)+184))
	Fn9120(m, b+192, 2)
	a = m.M
	Z = *(*float64)(unsafe.Add(a, uint32(b)+192))
	f = c + base.I32_trunc_sat_f64_u(Z)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(t)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = Y
	O = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(O)
	n = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[33])))
	if n != 0 {
		goto c
	}
	P = Fn10115(m, 838688)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(P)
	k = 72
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	u = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	Fn9394(m, b+176, b+112, 2535432, b+96)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	x = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	z = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	Fn9924(m, l0, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.G0 = b + 288
	return
b:
	S = m.G0
	g = S - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 33554495
	*(*int32)(unsafe.Add(a, uint32(g))) = 33554836
	T = *(*int32)(unsafe.Add(a, _consts[30]))
	U = Fn9991(m, T, 33554854, g)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(n)
	goto d
}
func Fn3773(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var l, b, n, o, p, d, c, q, r, f, s, t, u int32
	var e, g, h, i, v, w, j, x, y, z, A, B, k, C, D, E int64
	var F, G, H int64
	var I, J, K, L, N float64
	l = m.G0
	b = l - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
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
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	d = Fn10114(m, l1, 4)
	a = m.M
	c = p + d
	I = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = I
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(g)
	if uint32(base.I32_wrap_i64(g)) < 3 {
		goto c
	}
	Fn10056(m, d)
	a = m.M
c:
	J = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = J
	h = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(h)
	if uint32(base.I32_wrap_i64(h)) < 3 {
		goto d
	}
	Fn10056(m, d)
	a = m.M
d:
	K = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = K
	i = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(i)
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto e
	}
	Fn10056(m, d)
	a = m.M
e:
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	Fn10157(m, b+128, b+80, 125304, 3667560)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	L = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = L
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	x = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	A = *(*int64)(unsafe.Add(a, uint32(l4)))
	B = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	Fn9870(m, b+96, b+64, b+48, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+96))
	k = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(k)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = N
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto f
	}
	Fn10056(m, d)
	a = m.M
f:
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(f)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	t = Fn10113(m, s+2539, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(t)
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if u == f {
		goto g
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
h:
	m.G0 = b + 2208
	return
a:
	return
g:
	G = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	goto h
}
func Fn3937(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var u, b, v, w, g, c, d, x, e, f, y, h, i, j, z, A int32
	var B, k, l, C, D int32
	var n, E, F, G, H, o, p, q, r, I, J, K, s, L, N, O int64
	var P, Q int64
	var R, S, T, t float64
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
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = n
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	R = *(*float64)(unsafe.Add(a, uint32(l1)))
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if E == 7 {
		goto e
	}
	d = g
f:
	if d == 0 {
		e = g
		goto g
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = x
g:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[34])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + y
	i = f & 65535
	j = i << 3
	F = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = F
	S = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = S
h:
	o = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	Fn10157(m, b+144, b+64, 243488, 5467560)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if q == 0 {
		goto i
	}
	if q != 7 {
		goto d
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+144))
	if base.I32_trunc_sat_f64_u(T) != 0 {
		goto d
	}
i:
	Fn10017(m, 42, 97192)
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
e:
	d = base.I32_trunc_sat_f64_u(R)
	goto f
c:
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	Fn9162(m, b+128, b+80, 149184, 5467488)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto h
d:
	k = 0
	l = Fn10106(m, k, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+l))) = k
	t = base.F64_convert_i32_u(l)
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = t
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	I = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	Fn9212(m, b+128, b+48, b+32)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = t
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	L = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	Fn9899(m, b+128, b+16, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	m.G0 = b + 2224
	return
}
func Fn4026(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, b, r, s, h, c, d, e, t, f, g, u, i, j, k, v int32
	var w, x, y int32
	var l, n, z, A, B, C, D, E, F, G, H, I, J, K, L, N int64
	var O, P, Q, R, S, T, o int64
	var p, U, V float64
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
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = l
	h = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	d = c + l1
	n = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	p = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = p
	if n == 7 {
		goto e
	}
	e = h
f:
	if e == 0 {
		f = h
		goto g
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = t
g:
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[35])))
	if int32(uint32(g)>>16) != f {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	i = c + u
	j = g & 65535
	k = j << 3
	z = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = z
	U = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = U
d:
	C = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = D
	E = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = E
	V = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = V
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = K
	Fn4020(m, b+144, w, b+96, b+80, b+64)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	Fn9876(m, b+128, b+48, b+32, b+16, b)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		o = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
		*(*int64)(unsafe.Add(a, uint32(l0))) = o
		m.G0 = b + 2256
		return
	}
a:
	return
e:
	e = base.I32_trunc_sat_f64_u(p)
	goto f
c:
	A = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = B
	Fn9162(m, b+160, b+112, 245448, 3071832)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn4110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	O = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[23])))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = O
	i = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[24]))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	z = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = z
	Fn10157(m, b+160, b+112, 127168, 5587584)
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
	Fn10157(m, b+128, b+32, 721928, 5587656)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l
	P = *(*float64)(unsafe.Add(a, uint32(b)+128))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = P
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	w = Fn10113(m, v+6230, c)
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
	Fn9166(m, b+144, b+16, 244040, b, 5588088, 1)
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
func Fn4203(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var q, b, r, s, f, e, c, t, g, u, v, h, d, w, x, i int32
	var y, z, A, B int32
	var j, k, l, n, o, C, D, E, F, G, H, I, J, K, L, N int64
	var p int64
	var O, P, Q, R float64
	q = m.G0
	b = q - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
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
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	e = Fn10114(m, l1, 4)
	a = m.M
	c = f + e
	O = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = O
	k = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto c
	}
	Fn10056(m, e)
	a = m.M
c:
	P = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = P
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(l)
	if uint32(base.I32_wrap_i64(l)) < 3 {
		goto d
	}
	Fn10056(m, e)
	a = m.M
d:
	Q = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = Q
	n = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(n)
	if uint32(base.I32_wrap_i64(n)) < 3 {
		goto e
	}
	Fn10056(m, e)
	a = m.M
e:
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(t)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	u = Fn10113(m, g+5896, e)
	a = m.M
	v = Fn10113(m, g+5897, e)
	a = m.M
	h = 3
	Fn9120(m, b+112, h)
	a = m.M
	R = *(*float64)(unsafe.Add(a, uint32(b)+112))
	d = f + base.I32_trunc_sat_f64_u(R)
	w = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(w)
	x = 518
	*(*uint16)(unsafe.Add(a, uint32(d)+17)) = uint16(x)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = base.F64_convert_i32_u(u)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(v)
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(h)
	i = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[36])))
	if i != 0 {
		goto f
	}
	y = Fn10115(m, 740048)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(y)
	o = 72
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	C = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	Fn9394(m, b+80, b+64, 2489064, b+48)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
g:
	F = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	Fn9304(m, b+80, b+32, b+16, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if B == 0 {
		goto h
	}
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
i:
	m.G0 = b + 2176
	return
a:
	return
f:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(i)
	goto g
h:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	goto i
}
func Fn4230(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, a, i, j, k, l, n, o, p int32
	var c, e, q, r, s, t, u, v, w, x, y, z, A, B, C, D int64
	var E, F, f, g, d, G, H int64
	var I float64
	h = m.G0
	a = h - 2272
	m.G0 = a
	if 33030144 <= uint32(a+224) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[1]))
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
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = c
	e = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if e == c {
		goto c
	}
	if e != 7 {
		goto e
	}
	I = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.I32_trunc_sat_f64_u(I) == 0 {
		goto c
	}
e:
	q = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = q
	r = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = r
	Fn10157(m, a+208, a+48, 271072, 3117408)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = s
	t = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = t
	Fn10157(m, a+192, a+32, 271056, 3117480)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+200))
	if u&4294967167 != 67 {
		goto f
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = w
g:
	z = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+216))
	if B&4294967167 != 67 {
		goto h
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = D
d:
	f = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = f
	g = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = g
	d = 195
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = 4688419010784526336
	G = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = 4688419972857200640
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = 4687509439790448640
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	Fn10143(m, l0, 5, a+64)
	b = m.M
	m.G0 = a + 2272
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	x = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = y
	Fn9072(m, a+144, a+16)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto g
h:
	E = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a))) = F
	Fn9072(m, a+144, a)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn4257(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	O = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[23])))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = O
	i = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[24]))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	z = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = z
	Fn10157(m, b+160, b+112, 127168, 5588160)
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
	Fn10157(m, b+128, b+32, 721928, 5588232)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l
	P = *(*float64)(unsafe.Add(a, uint32(b)+128))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = P
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	w = Fn10113(m, v+6232, c)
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
	Fn9166(m, b+144, b+16, 244040, b, 5588592, 1)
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
func Fn4394(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	O = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[37])))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = O
	i = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[38]))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	z = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = z
	Fn10157(m, b+160, b+112, 127168, 5557848)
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
	Fn10157(m, b+128, b+32, 721928, 5557920)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l
	P = *(*float64)(unsafe.Add(a, uint32(b)+128))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = P
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	w = Fn10113(m, v+6146, c)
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
	Fn9166(m, b+144, b+16, 721656, b, 5558208, 1)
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
func Fn4576(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, b, r, s, h, c, d, t, e, g, u, i, j, k, v, w int32
	var f, x, y, l, z, A int32
	var B, C, D, E, F, G, n, o, H, I, J, K, L, N, p, O int64
	var P, Q int64
	var R, S, T float64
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
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	h = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	R = *(*float64)(unsafe.Add(a, uint32(l1)))
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if D == 7 {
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
	g = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[39])))
	if int32(uint32(g)>>16) != e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	i = c + u
	j = g & 65535
	k = j << 3
	E = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = E
	S = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = S
g:
	n = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn9876(m, b+128, b+80, b+64, b+48, b+32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn9120(m, l0, 2)
	a = m.M
	T = *(*float64)(unsafe.Add(a, uint32(l0)))
	f = c + base.I32_trunc_sat_f64_u(T)
	x = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(x)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4695741345908654080
	y = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(y)
	l = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	if l != 0 {
		goto h
	}
	z = Fn10115(m, 872520)
	a = m.M
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(z)
	O = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn9394(m, b+128, b+16, 2584680, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
i:
	m.G0 = b + 2208
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(R)
	goto e
c:
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = G
	Fn9162(m, b+128, b+96, 872160, 5927784)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto g
h:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(l)
	goto i
}
func Fn4739(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, b, r, s, t, h, c, d, u, e, g, v, i, j, k, w int32
	var x, y int32
	var f, z, A, B, C, l, n, o, p, D, E, F, G, H, I, J int64
	var K, L, N int64
	var O, P float64
	q = m.G0
	b = q - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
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
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
d:
	h = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	O = *(*float64)(unsafe.Add(a, uint32(l2)))
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if z == 7 {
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
	g = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[41])))
	if int32(uint32(g)>>16) != e {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	i = c + v
	j = g & 65535
	k = j << 3
	A = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	P = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = P
h:
	l = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	o = 2
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	p = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = p
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	Fn9876(m, b+144, b+80, b+64, b+48, b+32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if y == 0 {
		goto i
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	Fn10004(m, l0, b+16, b)
	a = m.M
j:
	m.G0 = b + 2224
	return
a:
	return
e:
	d = base.I32_trunc_sat_f64_u(O)
	goto f
c:
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	Fn9162(m, b+128, b+96, 462496, 4163856)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto h
i:
	L = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	goto j
}
func Fn4814(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, a, i, j, k, l, n, o, p int32
	var c, e, q, r, s, t, u, v, w, x, y, z, A, B, C, D int64
	var E, F, f, g, d, G, H int64
	var I float64
	h = m.G0
	a = h - 2272
	m.G0 = a
	if 33030144 <= uint32(a+224) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[1]))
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
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = c
	e = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if e == c {
		goto c
	}
	if e != 7 {
		goto e
	}
	I = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.I32_trunc_sat_f64_u(I) == 0 {
		goto c
	}
e:
	q = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = q
	r = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = r
	Fn10157(m, a+208, a+48, 271072, 3117048)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = s
	t = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = t
	Fn10157(m, a+192, a+32, 271056, 3117120)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+200))
	if u&4294967167 != 67 {
		goto f
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = w
g:
	z = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+216))
	if B&4294967167 != 67 {
		goto h
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = D
d:
	f = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = f
	g = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = g
	d = 195
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = 4688414475299061760
	G = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = 4688415162493829120
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = 4687509439790448640
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	Fn10143(m, l0, 5, a+64)
	b = m.M
	m.G0 = a + 2272
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	x = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = y
	Fn9072(m, a+144, a+16)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto g
h:
	E = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a))) = F
	Fn9072(m, a+144, a)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn4901(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, b, r, s, h, c, d, t, e, g, u, i, j, k, v, w int32
	var f, x, y, l, z, A int32
	var B, C, D, E, F, G, n, o, H, I, J, K, L, N, p, O int64
	var P, Q int64
	var R, S, T float64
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
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	h = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	R = *(*float64)(unsafe.Add(a, uint32(l1)))
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if D == 7 {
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
	g = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[42])))
	if int32(uint32(g)>>16) != e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	i = c + u
	j = g & 65535
	k = j << 3
	E = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = E
	S = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = S
g:
	n = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn9876(m, b+128, b+80, b+64, b+48, b+32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn9120(m, l0, 2)
	a = m.M
	T = *(*float64)(unsafe.Add(a, uint32(l0)))
	f = c + base.I32_trunc_sat_f64_u(T)
	x = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(x)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4695741345908654080
	y = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(y)
	l = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43])))
	if l != 0 {
		goto h
	}
	z = Fn10115(m, 872496)
	a = m.M
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(z)
	O = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn9394(m, b+128, b+16, 2584608, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
i:
	m.G0 = b + 2208
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(R)
	goto e
c:
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = G
	Fn9162(m, b+128, b+96, 872112, 5927712)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto g
h:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(l)
	goto i
}
func Fn4924(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, a, i, j, k, l, n, o, p int32
	var c, e, q, r, s, t, u, v, w, x, y, z, A, B, C, D int64
	var E, F, f, g, d, G, H int64
	var I float64
	h = m.G0
	a = h - 2272
	m.G0 = a
	if 33030144 <= uint32(a+224) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[1]))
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
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = c
	e = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if e == c {
		goto c
	}
	if e != 7 {
		goto e
	}
	I = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.I32_trunc_sat_f64_u(I) == 0 {
		goto c
	}
e:
	q = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = q
	r = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = r
	Fn10157(m, a+208, a+48, 271488, 3116472)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = s
	t = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = t
	Fn10157(m, a+192, a+32, 271072, 3116544)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+216))
	if u&4294967167 != 67 {
		goto f
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = w
g:
	z = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+200))
	if B&4294967167 != 67 {
		goto h
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = D
d:
	f = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = f
	g = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = g
	d = 195
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = 4688408153107202048
	G = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = 4688408427985108992
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = 4687509439790448640
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	Fn10143(m, l0, 5, a+64)
	b = m.M
	m.G0 = a + 2272
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	x = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = y
	Fn9072(m, a+144, a+16)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto g
h:
	E = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a))) = F
	Fn9072(m, a+144, a)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn4970(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, b, t, u, h, c, d, v, e, f, w, i, j, k, x, y int32
	var z, g, A int32
	var l, B, C, D, E, n, o, F, G, p, H, I, J, K, L, N int64
	var O, P int64
	var Q, R, q, r float64
	s = m.G0
	b = s - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(t-(b+160)) < 131073 {
		goto b
	}
	Fn8678(m, b+160)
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
	Q = *(*float64)(unsafe.Add(a, uint32(l2)))
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if B == 7 {
		goto e
	}
	d = h
f:
	if d == 0 {
		e = h
		goto g
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = v
g:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[44])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	i = c + w
	j = f & 65535
	k = j << 3
	C = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = C
	R = *(*float64)(unsafe.Add(a, uint32(i+k+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = R
h:
	n = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	Fn9881(m, b+96, b+64, b+48)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+104))
	if 1 < uint64(p+-1) {
		goto i
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+96))
	r = float64(0)
	g = base.F64_gt(q, r) | base.F64_lt(q, r) ^ 1
d:
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(g)
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if A == 0 {
		goto j
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	Fn10004(m, l0, b+16, b)
	a = m.M
k:
	m.G0 = b + 2208
	return
a:
	return
e:
	d = base.I32_trunc_sat_f64_u(Q)
	goto f
c:
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = E
	Fn9162(m, b+112, b+80, 428656, 3679872)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto h
i:
	if base.B2i32(p == 0) != 0 {
		g = 1
		goto d
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	z = Fn10003(m, b+32)
	a = m.M
	g = base.B2i32(z == 0)
	goto d
j:
	O = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	goto k
}
func Fn5001(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, p, q, r, d, s, e, c, t, u, v, w int32
	var f, x, y, g, z, h, i, A, B, C, D, E, F, G, H, I int64
	var J, K, L, N, O, j int64
	var P, k, l float64
	n = m.G0
	b = n - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(o-(b+224)) < 131073 {
		goto d
	}
	Fn8678(m, b+224)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
d:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	Fn10157(m, b+208, b+128, 214592, 5395920)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	d = r + l1
	P = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = P
	g = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	z = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = z
	k = *(*float64)(unsafe.Add(a, uint32(b)+208))
	h = *(*int64)(unsafe.Add(a, uint32(b)+216))
	Fn10157(m, b+176, b+112, 214592, 5395992)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+184))
	l = *(*float64)(unsafe.Add(a, uint32(b)+176))
	if h != 1 {
		goto e
	}
	if i != 1 {
		goto a
	}
	if base.F64_ne(k, l) != 0 {
		goto a
	}
c:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	m.G0 = b + 2272
	return
b:
	return
a:
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	Fn10157(m, b+160, b+32, 211104, 5396064)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	Fn9881(m, b+144, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto c
e:
	e = base.I32_wrap_i64(i)
	c = base.I32_wrap_i64(h)
	if c&-129 != 67 {
		goto f
	}
	if e&-129 == 67 {
		goto g
	}
f:
	if c != e {
		goto a
	}
	if c != 4 {
		goto h
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	t = Fn10146(m, b+96, b+80)
	a = m.M
	if t != 0 {
		goto a
	}
	goto c
g:
	E = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	u = Fn10130(m, b+64, b+48)
	a = m.M
	if u != 0 {
		goto c
	}
	goto a
h:
	if base.I32_trunc_sat_f64_u(k) != base.I32_trunc_sat_f64_u(l) {
		goto a
	}
	goto c
	goto c
}
func Fn5168(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, b, x, y, k, c, d, z, e, h, A, l, n, o, B, p int32
	var C, q, f, D, g, i, E, r, s, t, F, G, H int32
	var I, u, J float64
	var K, L, N, O, P, j, Q, R, S, T, U, v int64
	w = m.G0
	b = w - 2128
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(x-(b+48)) < 131073 {
		goto c
	}
	Fn8678(m, b+48)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
c:
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	I = *(*float64)(unsafe.Add(a, uint32(l1)))
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if K == 7 {
		goto g
	}
	d = k
h:
	if d == 0 {
		e = k
		goto i
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = z
i:
	if e == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[45])))
	if int32(uint32(h)>>16) != e {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	l = c + A
	n = h & 65535
	o = n << 3
	L = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	p = l + o + h&65528 + 8
	j = L
j:
	u = *(*float64)(unsafe.Add(a, uint32(p)))
	if j != 1 {
		goto k
	}
	if base.F64_eq(u, float64(59)) != 0 {
		goto e
	}
a:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	m.G0 = b + 2128
	return
b:
	return
g:
	d = base.I32_trunc_sat_f64_u(I)
	goto h
d:
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	Fn9162(m, b+2112, b+32, 441560, 3781680)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	p = b + 2112
	j = P
	goto j
l:
	Fn10017(m, 42, 96824)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if C == 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = 0
	q = 0
	J = *(*float64)(unsafe.Add(a, uint32(l1)))
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if Q == 7 {
		goto m
	}
	f = q
n:
	if f == 0 {
		g = q
		goto o
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = D
o:
	if g == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[46])))
	if int32(uint32(i)>>16) != g {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	r = c + E
	s = i & 65535
	t = s << 3
	*(*int64)(unsafe.Add(a, uint32(r+t+i&65528)+8)) = 0
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))) = uint8(F)
	goto a
k:
	if base.I32_wrap_i64(j) != 1 {
		goto a
	}
	if base.I32_trunc_sat_f64_u(u) != 59 {
		goto a
	}
	goto e
m:
	f = base.I32_trunc_sat_f64_u(J)
	goto n
f:
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	Fn9166(m, b+2112, b+16, 441560, b, 3781752, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn5310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var k, b, l, n, o, c, p, q, r, s int32
	var t, u float64
	var g, v, d, h, e, i, w, x, j, f, y, z, A, B, C, D int64
	var E, F, G, H, I, J, K int64
	k = m.G0
	b = k - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(l-(b+288)) < 131073 {
		goto b
	}
	Fn8678(m, b+288)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	c = o + l1
	t = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = t
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	v = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = v
	Fn10157(m, b+256, b+160, 6328, 2654304)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	h = 4682005284581801984
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = h
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	i = 4681928318767857664
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = i
	w = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = x
	Fn9876(m, b+192, b+144, b+128, b+112, b+96)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	u = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = u
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = j
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	y = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	Fn9876(m, b+192, b+80, b+64, b+48, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = E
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
	m.G0 = b + 2336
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
func Fn5387(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var k, a, l, n, o, c, p, q, r, s, t int32
	var u, v, w float64
	var d, e, f, g, x, y, z, A, B, C, D, E, h, F, G, H int64
	var I, J, i, j, K, L, N, O int64
	k = m.G0
	a = k - 2384
	m.G0 = a
	if 33030144 <= uint32(a+336) {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(l-(a+336)) < 131073 {
		goto b
	}
	Fn8678(m, a+336)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	*(*float64)(unsafe.Add(b, uint32(a)+320)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = 37
	o = *(*int32)(unsafe.Add(b, _consts[0]))
	c = o + l1
	u = *(*float64)(unsafe.Add(b, uint32(c)+120))
	*(*float64)(unsafe.Add(b, uint32(a)+304)) = u
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = d
	e = 4691805231720169472
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = e
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = f
	g = int64(*(*uint8)(unsafe.Add(b, uint32(c)+128)))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = g
	x = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = d
	y = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = y
	z = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = z
	A = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = A
	B = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = B
	Fn9933(m, a+288, a+176, a+160, a+144, a+128, a+112)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = C
	D = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = D
	Fn9918(m, a+320, a+96)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	v = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+272)) = v
	E = int64(*(*uint8)(unsafe.Add(b, uint32(c)+96)))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = E
	w = *(*float64)(unsafe.Add(b, uint32(c)+88))
	*(*float64)(unsafe.Add(b, uint32(a)+288)) = w
	h = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = h
	F = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = F
	Fn10157(m, a+256, a+80, 467976, 4230672)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = J
	Fn9878(m, a+240, a+64, a+48)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = 195
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = i
	j = 0
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = j
	*(*int64)(unsafe.Add(b, uint32(a))) = j
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = i
	K = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = O
	Fn9898(m, l0, a+32, a+16, a)
	b = m.M
	t = m.ExcPending
	if t == 0 {
		m.G0 = a + 2384
		return
	}
a:
	return
}
func Fn5530(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var i, a, j, k, l, d, n, o, p, q, r int32
	var c, e, f, s, t, u, v, w, x, g, y, z, h, A, B, C int64
	var D, E, F, G, H, I, J int64
	var K, L, N float64
	i = m.G0
	a = i - 2336
	m.G0 = a
	if 33030144 <= uint32(a+288) {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, _consts[1]))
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
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = c
	*(*float64)(unsafe.Add(b, uint32(a)+256)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = 37
	l = *(*int32)(unsafe.Add(b, _consts[0]))
	d = l + l1
	K = *(*float64)(unsafe.Add(b, uint32(d)+248))
	*(*float64)(unsafe.Add(b, uint32(a)+240)) = K
	e = int64(*(*uint8)(unsafe.Add(b, uint32(d)+256)))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = e
	L = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[47])))
	*(*float64)(unsafe.Add(b, uint32(a)+224)) = L
	f = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[48]))))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = e
	s = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	t = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = f
	Fn9876(m, a+208, a+144, a+128, a+112, a+96)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = x
	Fn10157(m, a+192, a+80, 433736, 5901216)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	if g == 0 {
		goto c
	}
	if g != 7 {
		goto d
	}
	N = *(*float64)(unsafe.Add(b, uint32(l3)))
	if base.I32_trunc_sat_f64_u(N) == 0 {
		goto c
	}
d:
	y = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = y
	z = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = z
e:
	A = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = F
	Fn9870(m, a+272, a+64, a+48, a+32)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = H
	Fn10157(m, a+256, a+16, 368, 5901288)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a))) = J
	Fn5521(m, l0, l1, a)
	b = m.M
	r = m.ExcPending
	if r == 0 {
		m.G0 = a + 2336
		return
	}
a:
	return
c:
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = h
	goto e
}
func Fn5614(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var h, a, i, j, k, e, l, n, o, p, q, r, s, t int32
	var f, u, v, w, x, y, z, A, B, C, c, D, E, F, G, H int64
	var I, J, K, L, N int64
	var O, d, g float64
	h = m.G0
	a = h - 2272
	m.G0 = a
	if 33030144 <= uint32(a+208) {
		goto c
	}
	i = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(i-(a+208)) < 131073 {
		goto c
	}
	Fn8678(m, a+208)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	k = *(*int32)(unsafe.Add(b, _consts[0]))
	e = k + l1
	f = int64(*(*uint8)(unsafe.Add(b, uint32(e)+uint32(_consts[49]))))
	O = *(*float64)(unsafe.Add(b, uint32(e)+uint32(_consts[50])))
	*(*float64)(unsafe.Add(b, uint32(a)+176)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = f
	u = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = u
	Fn10157(m, a+160, a+144, 710216, 5438760)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = y
	z = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = z
	A = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = A
	Fn9870(m, a+192, a+128, a+112, a+96)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = C
	Fn10157(m, a+2256, a+80, 710232, 5438832)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = *(*float64)(unsafe.Add(b, uint32(a)+2256))
	c = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = c
	*(*float64)(unsafe.Add(b, uint32(a)+2256)) = d
	if 1 < uint64(c+-1) {
		goto e
	}
	g = float64(0)
	if base.F64_gt(d, g)|base.F64_lt(d, g) == 1 {
		goto b
	}
d:
	J = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = K
	Fn10157(m, a+176, a+16, 268376, 5438976)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a))) = N
	Fn5612(m, l0, l1, a)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
f:
	m.G0 = a + 2272
	return
a:
	return
b:
	F = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = G
	Fn10157(m, a+176, a+48, 433376, 5438904)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = I
	Fn5611(m, l0, l1, a+32)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto f
e:
	if c == 0 {
		goto d
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = E
	p = Fn10003(m, a+64)
	b = m.M
	if p == 0 {
		goto d
	}
	goto b
	goto b
}
func Fn6006(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var j, b, k, l, e, d, n, f, o, p, q, r, s int32
	var t, u float64
	var g, v, w, x, y, h, i, z, A, B, C, D, E, F, G, H int64
	var I, J, K, L, N, c, O, P, Q, R int64
	j = m.G0
	b = j - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+336)) < 131073 {
		goto b
	}
	Fn8678(m, b+336)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	d = e + l1
	t = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = t
	g = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = g
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	f = e + n
	v = int64(*(*uint8)(unsafe.Add(a, uint32(f)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = v
	u = *(*float64)(unsafe.Add(a, uint32(f)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = u
	w = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	Fn10157(m, b+288, b+192, 376, 2974920)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = y
	Fn8763(m, b+240, b+176)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = h
	i = 4687637532895084544
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	z = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = C
	Fn9218(m, b+272, b+160, b+144, b+128)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	Fn9933(m, b+256, b+112, b+96, b+80, b+64, b+48)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	O = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		m.G0 = b + 2384
		return
	}
a:
	return
}
func Fn6035(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var k, a, l, n, o, c, p, q, r, s int32
	var t, u, v float64
	var d, g, h, w, i, x, e, j, y, z, A, f, B, C, D, E int64
	var F, G, H, I, J, K, L, N int64
	k = m.G0
	a = k - 2400
	m.G0 = a
	if 33030144 <= uint32(a+352) {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(l-(a+352)) < 131073 {
		goto b
	}
	Fn8678(m, a+352)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	o = *(*int32)(unsafe.Add(b, _consts[0]))
	c = o + l1
	t = *(*float64)(unsafe.Add(b, uint32(c)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+320)) = t
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = d
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = g
	h = 4683572088651382784
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = h
	w = int64(*(*uint8)(unsafe.Add(b, uint32(c)+48)))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = w
	u = *(*float64)(unsafe.Add(b, uint32(c)+40))
	*(*float64)(unsafe.Add(b, uint32(a)+336)) = u
	i = int64(*(*uint8)(unsafe.Add(b, uint32(c)+64)))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = i
	x = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = d
	Fn9870(m, a+304, a+176, a+160, a+144)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	v = *(*float64)(unsafe.Add(b, uint32(c)+72))
	*(*float64)(unsafe.Add(b, uint32(a)+288)) = v
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = e
	j = int64(*(*uint8)(unsafe.Add(b, uint32(c)+80)))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = e
	y = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = y
	z = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = z
	A = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = A
	Fn9870(m, a+272, a+128, a+112, a+96)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = f
	B = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = G
	Fn9876(m, a+256, a+80, a+64, a+48, a+32)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if s == 0 {
		goto c
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = I
	J = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = J
	K = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = K
	Fn10004(m, l0, a+16, a)
	b = m.M
d:
	m.G0 = a + 2400
	return
a:
	return
c:
	L = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(l0))) = N
	goto d
}
func Fn6096(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, b, q, r, g, s, h, c, t, i, u, j, v, w, x, y int32
	var d, z, k, e, l, A, B, C, D, E, f, F, G, H, I, J int64
	var K, n int64
	var L, o, N, O float64
	p = m.G0
	b = p - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(q-(b+256)) < 131073 {
		goto b
	}
	Fn8678(m, b+256)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	g = Fn10114(m, l1, 1)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if s != 0 {
		goto c
	}
	Fn9120(m, b+240, 2)
	a = m.M
	L = *(*float64)(unsafe.Add(a, uint32(b)+240))
	z = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = z
	*(*float64)(unsafe.Add(a, uint32(l2))) = L
c:
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + g
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	i = h + t
	k = int64(*(*uint8)(unsafe.Add(a, uint32(i)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = k
	o = *(*float64)(unsafe.Add(a, uint32(i)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = o
	Fn9120(m, b+208, 2)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	j = h + u
	N = *(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[51])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = N
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	l = int64(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[52]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = l
	A = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	C = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	E = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	Fn9876(m, b+176, b+112, b+96, b+80, b+64)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	F = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	Fn9876(m, b+144, b+48, b+32, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+144))
	n = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(n)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = O
	if uint32(base.I32_wrap_i64(n)) < 3 {
		goto d
	}
	Fn10056(m, g)
	a = m.M
d:
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	y = Fn10113(m, x+7564, g)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(y)
	m.G0 = b + 2304
	return
a:
	return
}
func Fn6196(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, b, h, i, j, k, e, l, n, o, p, q int32
	var c, f, r, s, t, u, v, d, w, x, y, z, A, B, C, D int64
	var E, F, G, H, I, J, K, L, N, O int64
	var P float64
	g = m.G0
	b = g - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(h-(b+288)) < 131073 {
		goto b
	}
	Fn8678(m, b+288)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	j = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if j != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l5))) = 4683467085290930176
c:
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	e = k + l1
	P = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = P
	f = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	r = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = r
	Fn10157(m, b+240, b+176, 6328, 2921136)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = v
	Fn9878(m, b+224, b+160, b+144)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	w = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	Fn9876(m, b+272, b+128, b+112, b+96, b+80)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	Fn9873(m, b+192, b+64, b+48, b+32)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q == 0 {
		goto d
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	Fn10004(m, l0, b+16, b)
	a = m.M
e:
	m.G0 = b + 2336
	return
a:
	return
d:
	N = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	goto e
}
func Fn6237(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var h, b, i, j, k, l, d, n, o, p, q int32
	var c, r, s, e, t, u, v, f, g, w, x, y, z, A, B, C int64
	var D, E, F, G, H, I, J, K, L int64
	var N float64
	h = m.G0
	b = h - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(i-(b+272)) < 131073 {
		goto b
	}
	Fn8678(m, b+272)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	r = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	k = Fn10129(m, b+176, 136568, 8)
	a = m.M
	if k == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4659149736375222272
c:
	m.G0 = b + 2320
	return
a:
	return
d:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	d = l + l1
	N = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = N
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	t = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = t
	Fn10157(m, b+240, b+160, 376, 2968368)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = v
	Fn8763(m, b+208, b+144)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	g = 4687669143854383104
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	w = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	Fn9218(m, b+224, b+128, b+112, b+96)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	L = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	Fn9924(m, l0, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn6772(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, b, r, s, h, c, d, t, e, g, u, i, j, k, v, w int32
	var f, x, y, l, z, A int32
	var B, C, D, E, F, G, n, o, H, I, J, K, L, N, p, O int64
	var P, Q int64
	var R, S, T float64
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
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	h = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	R = *(*float64)(unsafe.Add(a, uint32(l1)))
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if D == 7 {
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
	g = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[53])))
	if int32(uint32(g)>>16) != e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	i = c + u
	j = g & 65535
	k = j << 3
	E = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = E
	S = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = S
g:
	n = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn9876(m, b+128, b+80, b+64, b+48, b+32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn9120(m, l0, 2)
	a = m.M
	T = *(*float64)(unsafe.Add(a, uint32(l0)))
	f = c + base.I32_trunc_sat_f64_u(T)
	x = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(x)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4695741345908654080
	y = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(y)
	l = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54])))
	if l != 0 {
		goto h
	}
	z = Fn10115(m, 872472)
	a = m.M
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(z)
	O = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn9394(m, b+128, b+16, 2584536, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
i:
	m.G0 = b + 2208
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(R)
	goto e
c:
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = G
	Fn9162(m, b+128, b+96, 872064, 5927640)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto g
h:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(l)
	goto i
}
func Fn6871(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	O = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[23])))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = O
	i = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[24]))))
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
	v = *(*int32)(unsafe.Add(a, _consts[2]))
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
func Fn7014(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	O = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[23])))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = O
	i = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[24]))))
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
	v = *(*int32)(unsafe.Add(a, _consts[2]))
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
func Fn7337(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, b, o, p, q, r, s, d, t, u int32
	var f, g, v, w, h, i, c, j, x, y, e, z, A, B, C, D int64
	var E, F, G, H, I int64
	var k, l, J, K float64
	n = m.G0
	b = n - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(o-(b+272)) < 131073 {
		goto c
	}
	Fn8678(m, b+272)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
c:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f
	g = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(g+-1) {
		goto d
	}
	k = *(*float64)(unsafe.Add(a, uint32(l2)))
	l = float64(0)
	if base.F64_gt(k, l)|base.F64_lt(k, l) != 1 {
		goto a
	}
e:
	h = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	i = 6
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	j = 7
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	d = s + l1
	x = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = x
	J = *(*float64)(unsafe.Add(a, uint32(d)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = J
	K = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[55])))
	y = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[56]))))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	Fn9121(m, b+224, b+112, b+96, b+80)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	z = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	D = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	F = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn9933(m, b+144, b+64, b+48, b+32, b+16, b)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
		I = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = I
		m.G0 = b + 2320
		return
	}
b:
	return
a:
	Fn10017(m, 42, 870672)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if g == 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = w
	q = Fn10003(m, b+128)
	a = m.M
	if q != 0 {
		goto e
	}
	goto a
	goto a
}
func Fn7400(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, b, w, x, k, c, e, y, f, h, z, l, n, o, A, B int32
	var p, d, C, g, i, D, q, r, s, E, F, G int32
	var H, I, J, K float64
	var L, N, O, P, j, t, u, Q, R, S, T, U int64
	v = m.G0
	b = v - 2144
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(w-(b+64)) < 131073 {
		goto c
	}
	Fn8678(m, b+64)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	H = *(*float64)(unsafe.Add(a, uint32(l1)))
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if L == 7 {
		goto f
	}
	e = k
g:
	if e == 0 {
		f = k
		goto h
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = y
h:
	if f == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[57])))
	if int32(uint32(h)>>16) != f {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	l = c + z
	n = h & 65535
	o = n << 3
	N = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = N
	I = *(*float64)(unsafe.Add(a, uint32(l+o+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = I
i:
	j = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	t = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	if base.I32_wrap_i64(j) != 7 {
		goto j
	}
	J = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I32_trunc_sat_f64_u(J) == 0 {
		goto b
	}
j:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if B == 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = 0
	u = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = u
	p = 0
	K = *(*float64)(unsafe.Add(a, uint32(l1)))
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if Q == u {
		goto l
	}
	d = p
m:
	if d == 0 {
		g = p
		goto n
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	g = C
n:
	if g == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[58])))
	if int32(uint32(i)>>16) != g {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	q = c + D
	r = i & 65535
	s = r << 3
	*(*int64)(unsafe.Add(a, uint32(q+s+i&65528)+8)) = 0
	E = 7
	*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))) = uint8(E)
	Fn10056(m, d)
	a = m.M
b:
	m.G0 = b + 2144
	return
a:
	return
f:
	e = base.I32_trunc_sat_f64_u(H)
	goto g
d:
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
	Fn9162(m, b+2128, b+32, 444168, 3995952)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto i
k:
	Fn10017(m, 42, 96824)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	d = base.I32_trunc_sat_f64_u(K)
	goto m
e:
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	Fn9166(m, b+2128, b+16, 444168, b, 3996024, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7424(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, b, s, t, d, e, u, j, v, w, k, l, g, x, y, z int32
	var n, A, B int32
	var C, D, E, F, G, o, H, h float64
	var p, I, J, K, c, L, i, q, N, O, f, P, Q, R, S, T int64
	var U, V, W, X int64
	r = m.G0
	b = r - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+208)) < 131073 {
		goto c
	}
	Fn8678(m, b+208)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
c:
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = d + l1
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	j = d + u
	C = *(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[28])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = C
	p = int64(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[29]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = p
	D = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p
	I = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = I
	Fn10157(m, b+176, b+96, 741400, 5833680)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	J = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = J
	E = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = E
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	k = d + w
	K = int64(*(*uint8)(unsafe.Add(a, uint32(k)+2576)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = K
	F = *(*float64)(unsafe.Add(a, uint32(k)+2568))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = F
	l = base.I32_trunc_sat_f64_u(D)
	g = d + l
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if x == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if y == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = *(*int64)(unsafe.Add(a, uint32(d+z)))
	if c == 0 {
		goto a
	}
	if 18444492273895866367 < uint64(c) {
		goto e
	}
	f = 1
	h = base.F64_reinterpret_i64(c)
d:
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = h
	P = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	X = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = X
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		m.G0 = b + 2256
		return
	}
b:
	return
a:
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(l)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	N = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = N
	Fn9424(m, b+128, b+80, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+136))
	H = *(*float64)(unsafe.Add(a, uint32(b)+128))
	f = O
	h = H
	goto d
e:
	if c&4398046511104 == 0 {
		goto f
	}
	n = b + 128
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(n))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
	L = *(*int64)(unsafe.Add(a, uint32(b)+136))
	G = *(*float64)(unsafe.Add(a, uint32(b)+128))
	i = L
	o = G
g:
	if base.I32_wrap_i64(i) != 0 {
		f = i
		h = o
		goto d
	}
	goto a
f:
	i = int64(uint64(c)>>43) & 255
	o = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto g
}
func Fn7477(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, b, q, r, g, s, t, u, v, w, x, y, d int32
	var c, h, i, j, z, A, B, C, D, E, F, G, H, I, e, J int64
	var f, K, k, L, l, n, o float64
	p = m.G0
	b = p - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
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
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	f = *(*float64)(unsafe.Add(a, uint32(l2)))
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if h != 1 {
		goto g
	}
	if base.F64_ne(f, float64(0)) != 0 {
		k = f
		goto c
	}
h:
	o = float64(1)
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = b + 2208
	return
a:
	return
d:
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	Fn9878(m, b+144, b+32, b+16)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if v != 72 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	L = *(*float64)(unsafe.Add(a, uint32(b)+144))
	x = *(*int32)(unsafe.Add(a, uint32(w+base.I32_trunc_sat_f64_u(L))))
	n = base.F64_convert_i32_u(x)
k:
	d = base.F64_eq(n, float64(1))
e:
	o = base.F64_convert_i32_u(d)
	goto i
c:
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_add(k, float64(-1))
	goto d
g:
	g = base.I32_wrap_i64(h)
	switch g + -1 {
	case 0:
		goto l
	default:
	case 3:
		goto f
	}
m:
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	Fn9067(m, b+96, b+48)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+96))
	k = K
	goto c
f:
	i = 1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	j = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	Fn9070(m, b+128, 1, b+80, b+64)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto d
l:
	if base.I32_trunc_sat_f64_u(f) == 0 {
		goto h
	}
	if g != 4 {
		goto m
	}
	goto f
n:
	if base.I32_wrap_i64(e) != 1 {
		d = 0
		goto e
	}
	d = base.B2i32(base.I32_trunc_sat_f64_u(l) == 1)
	goto e
j:
	H = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn9872(m, b+96, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	J = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = J
	l = *(*float64)(unsafe.Add(a, uint32(b)+128))
	if e != 1 {
		goto n
	}
	n = l
	goto k
}
func Fn7580(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, a, i, j, k, l, n, o, p int32
	var c, e, q, r, s, t, u, v, w, x, y, z, A, B, C, D int64
	var E, F, f, g, d, G, H int64
	var I float64
	h = m.G0
	a = h - 2272
	m.G0 = a
	if 33030144 <= uint32(a+224) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[1]))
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
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = c
	e = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if e == c {
		goto c
	}
	if e != 7 {
		goto e
	}
	I = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.I32_trunc_sat_f64_u(I) == 0 {
		goto c
	}
e:
	q = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = q
	r = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = r
	Fn10157(m, a+208, a+48, 271072, 3116904)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = s
	t = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = t
	Fn10157(m, a+192, a+32, 271056, 3116976)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+200))
	if u&4294967167 != 67 {
		goto f
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = w
g:
	z = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+216))
	if B&4294967167 != 67 {
		goto h
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = D
d:
	f = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = f
	g = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = g
	d = 195
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = 4688413238348480512
	G = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = 4688414200421154816
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = 4687509439790448640
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	Fn10143(m, l0, 5, a+64)
	b = m.M
	m.G0 = a + 2272
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	x = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = y
	Fn9072(m, a+144, a+16)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto g
h:
	E = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a))) = F
	Fn9072(m, a+144, a)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn7636(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, n, o, h, c, p, d, q, r, s, i, t, u int32
	var v, w, x, y float64
	var j, z, A, B, C, D, e, E, F, G, H, f, k, I, J, K int64
	var g, L, N, O, P, Q, R int64
	l = m.G0
	b = l - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(n-(b+352)) < 131073 {
		goto b
	}
	Fn8678(m, b+352)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	v = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = v
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = j
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	d = h + p
	z = int64(*(*uint8)(unsafe.Add(a, uint32(d)+336)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = z
	w = *(*float64)(unsafe.Add(a, uint32(d)+328))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = w
	x = *(*float64)(unsafe.Add(a, uint32(d)+344))
	A = int64(*(*uint8)(unsafe.Add(a, uint32(d)+352)))
	B = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = x
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	Fn9878(m, b+288, b+176, b+160)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	E = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = H
	Fn9870(m, b+272, b+144, b+128, b+112)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	i = h + s
	y = *(*float64)(unsafe.Add(a, uint32(i)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = y
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	k = int64(*(*uint8)(unsafe.Add(a, uint32(i)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	I = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = K
	Fn9870(m, b+240, b+96, b+80, b+64)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	L = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		m.G0 = b + 2400
		return
	}
a:
	return
}
func Fn7675(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var o, b, p, q, g, d, e, r, h, s, t, u, v, w, x int32
	var i, j, c, k, y, z, A, B, C, l, f, D, n, E, F, G int64
	var H, I, J, K, L, N int64
	var O, P, Q, R float64
	o = m.G0
	b = o - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(p-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	d = Fn10114(m, l1, 1)
	a = m.M
	e = g + d
	O = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = O
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(j)
	if uint32(base.I32_wrap_i64(j)) < 3 {
		goto e
	}
	Fn10056(m, d)
	a = m.M
e:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	h = g + r
	P = *(*float64)(unsafe.Add(a, uint32(h)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = P
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	k = int64(*(*uint8)(unsafe.Add(a, uint32(h)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	y = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	Fn9876(m, b+192, b+112, b+96, b+80, b+64)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if l == 0 {
		goto c
	}
	if l != 7 {
		goto f
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+192))
	if base.I32_trunc_sat_f64_u(Q) == 0 {
		goto c
	}
f:
	f = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	D = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = D
	if f == 0 {
		goto d
	}
	if f != 7 {
		goto g
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+176))
	if base.I32_trunc_sat_f64_u(R) == 0 {
		goto d
	}
g:
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = Fn10113(m, t+4389, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(u)
	n = 6
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	E = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	Fn9892(m, b+128, b+48, b+32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w == 0 {
		goto h
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	Fn10004(m, l0, b+16, b)
	a = m.M
i:
	m.G0 = b + 2256
	return
a:
	return
d:
	Fn10017(m, 42, 97192)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	L = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	goto i
}
func Fn7705(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, b, s, t, h, c, d, u, e, g, v, i, j, k, w, x int32
	var y, z, A, B int32
	var f, C, D, E, F, l, n, G, H, I, J, K, L, N, O, o int64
	var p int64
	var P, Q, q float64
	r = m.G0
	b = r - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+176)) < 131073 {
		goto b
	}
	Fn8678(m, b+176)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	h = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	P = *(*float64)(unsafe.Add(a, uint32(l1)))
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if C == 7 {
		goto d
	}
	d = h
e:
	if d == 0 {
		e = h
		goto f
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = u
f:
	if e == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[59])))
	if int32(uint32(g)>>16) != e {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	i = c + v
	j = g & 65535
	k = j << 3
	D = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	Q = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = Q
g:
	l = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	Fn10157(m, b+128, b+80, 622128, 5997912)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	Fn9900(m, b+160, b+64, b+48)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	Fn10157(m, b+144, b+32, 622144, 5997984)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	Fn10157(m, b+112, b+16, 139696, 5998056)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = p
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	B = Fn10129(m, b, 622424, 11)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if B != 0 {
		goto h
	}
	q = float64(1)
i:
	*(*float64)(unsafe.Add(a, uint32(l0))) = q
	m.G0 = b + 2224
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(P)
	goto e
c:
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	Fn9162(m, b+112, b+96, 874088, 5997840)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto g
h:
	q = float64(0)
	goto i
}
func Fn7885(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, a, i, j, k, l, n, o, p int32
	var c, e, q, r, s, t, u, v, w, x, y, z, A, B, C, D int64
	var E, F, f, g, d, G, H int64
	var I float64
	h = m.G0
	a = h - 2272
	m.G0 = a
	if 33030144 <= uint32(a+224) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[1]))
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
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = c
	e = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if e == c {
		goto c
	}
	if e != 7 {
		goto e
	}
	I = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.I32_trunc_sat_f64_u(I) == 0 {
		goto c
	}
e:
	q = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = q
	r = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = r
	Fn10157(m, a+208, a+48, 368, 4454520)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = s
	t = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = t
	Fn10157(m, a+192, a+32, 523960, 4454592)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+216))
	if u&4294967167 != 67 {
		goto f
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = w
g:
	z = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+200))
	if B&4294967167 != 67 {
		goto h
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = D
d:
	f = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = f
	g = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = g
	d = 195
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = 0
	G = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = 4687606746569506816
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = 4662254757212061696
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	Fn10143(m, l0, 5, a+64)
	b = m.M
	m.G0 = a + 2272
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	x = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = y
	Fn9072(m, a+144, a+16)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto g
h:
	E = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a))) = F
	Fn9072(m, a+144, a)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn7980(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, s, t, g, d, u, h, v, w, x, e, f, i, j int32
	var y int32
	var k, c, l, n, z, A, B, o, C, D, E, F, G, p, H, I int64
	var J int64
	var K, L float64
	q = m.G0
	b = q - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(r-(b+272)) < 131073 {
		goto b
	}
	Fn8678(m, b+272)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	k = 6
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = k
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	l = 7
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	n = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	Fn9118(m, b+256, b+128, b+112, b+96, b+80)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	K = *(*float64)(unsafe.Add(a, uint32(l2)))
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Fn9120(m, b+240, 2)
	a = m.M
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	L = *(*float64)(unsafe.Add(a, uint32(b)+240))
	d = g + base.I32_trunc_sat_f64_u(L)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = K
	u = 1
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(u)
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[60])))
	if h != 0 {
		goto c
	}
	v = Fn10115(m, 483232)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(v)
	o = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	C = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	Fn9394(m, b+160, b+64, 2294592, b+48)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	x = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	e = Fn10049(m, x, 72)
	a = m.M
	f = g + e
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	i = 16
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e + i
	j = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	F = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	Fn10109(m, e, j, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(e)
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	H = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	Fn9309(m, l0, b+i, b)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		m.G0 = b + 2320
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(h)
	goto d
}
func Fn7982(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, n, o, p, q, r, s, t, u, v int32
	var f, w, x, c, g, h, y, z, A, B, C, D, e, E, F, G int64
	var H, I, J, K, L, N, d, i int64
	var O, j, k float64
	l = m.G0
	b = l - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(n-(b+176)) < 131073 {
		goto d
	}
	Fn8678(m, b+176)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
d:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	Fn9907(m, b+112, b+96)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	g = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g
	if c == 0 {
		goto c
	}
	h = c
e:
	if h != 7 {
		goto f
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+144))
	if base.I32_trunc_sat_f64_u(O) == 0 {
		goto c
	}
f:
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	Fn10157(m, b+128, b+80, 3152, 4336080)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	Fn10157(m, b+112, b+64, 5512, 4336152)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	E = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = E
	if 1 < uint64(e+-1) {
		goto g
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+128))
	k = float64(0)
	if base.F64_gt(j, k)|base.F64_lt(j, k) != 1 {
		goto b
	}
h:
	m.G0 = b + 2224
	return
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
i:
	goto c
b:
	H = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = K
	Fn7983(m, b+112, l1, b+32, b+16)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	Fn9907(m, b+112, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	i = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = i
	if base.B2i32(d == 0) == 0 {
		h = d
		goto e
	}
	goto i
g:
	if e == 0 {
		goto b
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	s = Fn10003(m, b+48)
	a = m.M
	if s != 0 {
		goto h
	}
	goto b
	goto b
}
func Fn7988(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, b, i, j, k, d, l, n, o, p, q, r int32
	var c, e, s, t, u, v, w, x, f, g, y, z, A, B, C, D int64
	var E, F, G, H, I, J, K, L, N, O int64
	var P float64
	h = m.G0
	b = h - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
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
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	d = k + l1
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	P = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = P
	if e != 6 {
		goto c
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	Fn8974(m, b+208, b+80, b+64, b+48)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
d:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	Fn7982(m, b+192, p, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto e
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2288
	return
a:
	return
c:
	f = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	Fn10157(m, b+176, b+160, 26152, 6243792)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	Fn9876(m, b+208, b+144, b+128, b+112, b+96)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto d
e:
	N = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	goto f
}
func Fn8002(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, n, o, p, q, r, s, t, u, v, w, x, y int32
	var g int32
	var c, z, A, B, d, C, D, h, E, F, G, e, H, I, J, K int64
	var L, N, O, P int64
	var Q, R, f, S, T, i, U float64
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
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if n != 72 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = *(*float64)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(o+base.I32_trunc_sat_f64_u(Q))))
	f = base.F64_convert_i32_u(p)
	d = 1
d:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = f
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	Fn9950(m, b+160, b+80)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if s != 72 {
		goto e
	}
	h = 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	S = *(*float64)(unsafe.Add(a, uint32(b)+160))
	u = *(*int32)(unsafe.Add(a, uint32(t+base.I32_trunc_sat_f64_u(S))))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(u)
	e = h
f:
	if base.I32_wrap_i64(d) == 4 {
		goto g
	}
	if e&4294967295 != 4 {
		goto h
	}
g:
	H = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	Fn9070(m, l0, 1, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
i:
	m.G0 = b + 2240
	return
a:
	return
c:
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	Fn9872(m, b+176, b+96)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+184))
	R = *(*float64)(unsafe.Add(a, uint32(b)+176))
	f = R
	d = B
	goto d
e:
	E = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	Fn9872(m, b+144, b+64)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+152))
	e = G
	goto f
h:
	if d == 1 {
		i = f
		goto j
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	Fn9067(m, b+128, b+48)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+128))
	i = T
j:
	if e == 1 {
		g = b + 144
		goto k
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
	Fn9067(m, b+112, b+32)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = b + 112
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	U = *(*float64)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(i, U)
	goto i
}
func Fn8031(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, r, s, t, d, u, v, w, x, y, z, A, B int32
	var e, f, g, C, D, h, i, E, F, j, k, G, H, l, n, I int64
	var J int64
	var K, o, p, c float64
	q = m.G0
	b = q - 2192
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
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
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
f:
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = f
	g = 4691799871600984064
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = g
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	u = Fn10149(m, b+112, b+96)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if 1 < uint32(u) {
		goto c
	}
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = h
	i = 4691800009039937536
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = i
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	w = Fn10149(m, b+80, b+64)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if 1 <= w {
		goto c
	}
	c = float64(1)
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
g:
	m.G0 = b + 2192
	return
a:
	return
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	K = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = base.I32_trunc_sat_f64_u(K)
	if d != 0 {
		goto h
	}
	o = float64(0)
i:
	*(*float64)(unsafe.Add(a, uint32(l0))) = o
	if d == 0 {
		goto g
	}
	goto f
h:
	o = float64(1)
	goto i
c:
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = j
	k = 4691800146478891008
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = k
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	y = Fn10149(m, b+48, b+32)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if !(uint32(y) <= 1) {
		c = float64(0)
		goto d
	}
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = l
	n = 4691800283917844480
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = n
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	A = Fn10149(m, b+16, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A < 1 {
		goto j
	}
	p = float64(0)
k:
	c = p
	goto d
j:
	p = float64(1)
	goto k
}
func Fn8210(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, p, q, r, c, s, t, u, v, w int32
	var x, e, f, y, g, h, z float64
	var i, j, A, B, C, k, D, E, l, F, G, H, I, J, d, K int64
	var L, N, n, O, P, Q int64
	o = m.G0
	b = o - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(p-(b+208)) < 131073 {
		goto d
	}
	Fn8678(m, b+208)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	c = r + l1
	x = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[61])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = x
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = i
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[62]))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	A = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	Fn9886(m, b+176, b+112, b+96)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if 1 < uint64(k+-1) {
		goto g
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+176))
	f = float64(0)
	if base.F64_gt(e, f)|base.F64_lt(e, f) != 1 {
		goto c
	}
e:
	d = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	K = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	if 1 < uint64(d+-1) {
		goto h
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+176))
	h = float64(0)
	if base.F64_gt(g, h)|base.F64_lt(g, h) != 1 {
		goto b
	}
f:
	m.G0 = b + 2256
	return
a:
	return
c:
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 37
	y = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[63])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = y
	l = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[64]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	F = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	Fn9886(m, b+128, b+64, b+48)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = J
	goto e
g:
	if k == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = E
	t = Fn10003(m, b+80)
	a = m.M
	if t != 0 {
		goto e
	}
	goto c
b:
	z = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[65])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = z
	n = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[66]))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Q
	Fn9886(m, l0, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto f
h:
	if d == 0 {
		goto b
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	v = Fn10003(m, b+32)
	a = m.M
	if v != 0 {
		goto f
	}
	goto b
	goto b
}
func Fn8345(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var k, a, l, n, o, p, q, r int32
	var d, s, t, u, v, w, x, y, e, f, g, h, c, i, j, z int64
	var A, B, C, D, E, F, G int64
	k = m.G0
	a = k - 2352
	m.G0 = a
	if 33030144 <= uint32(a+288) {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(l-(a+288)) < 131073 {
		goto b
	}
	Fn8678(m, a+288)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = d
	s = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = s
	t = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = t
	Fn8344(m, a+2336, a+112)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	if u&4294967167 != 67 {
		goto c
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = w
d:
	e = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = e
	f = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = f
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = 4683509416488599552
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = 4664559333583880192
	Fn10143(m, a+256, 3, a+176)
	b = m.M
	h = 6
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = h
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = c
	i = 7
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	j = 4680774381314506752
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = c
	z = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = A
	Fn9511(m, a+240, a+80, a+64, a+48, a+32)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if r == 0 {
		goto e
	}
	B = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = C
	D = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = D
	E = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = E
	Fn10004(m, l0, a+16, a)
	b = m.M
f:
	m.G0 = a + 2352
	return
a:
	return
c:
	x = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = y
	Fn9072(m, a+224, a+96)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto d
e:
	F = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(l0))) = G
	goto f
}
func Fn8414(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var j, a, k, l, n, o, p, q, r, s int32
	var c, t, u, v, w, x, y, z, A, B, C, e, D, E, F, G int64
	var H, I, d, J, K, L int64
	var f, g, h, i float64
	j = m.G0
	a = j - 2240
	m.G0 = a
	if 33030144 <= uint32(a+192) {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(k-(a+192)) < 131073 {
		goto c
	}
	Fn8678(m, a+192)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	t = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = u
d:
	v = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = w
	Fn10157(m, a+144, a+96, 430584, 3735312)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = y
	Fn10157(m, a+128, a+80, 104064, 3735384)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = C
	Fn9881(m, a+112, a+64, a+48)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(b, uint32(a)+120))
	if 1 < uint64(e+-1) {
		goto g
	}
	f = *(*float64)(unsafe.Add(b, uint32(a)+112))
	g = float64(0)
	if base.F64_gt(f, g)|base.F64_lt(f, g) == 1 {
		goto e
	}
f:
	H = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = I
	Fn10157(m, a+160, a+16, 317016, 3735240)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = d
	J = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = J
	if 1 < uint64(d+-1) {
		goto h
	}
	h = *(*float64)(unsafe.Add(b, uint32(a)+160))
	i = float64(0)
	if base.F64_gt(h, i)|base.F64_lt(h, i) == 1 {
		goto d
	}
b:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
i:
	m.G0 = a + 2240
	return
a:
	return
e:
	F = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(l0))) = G
	goto i
g:
	if e == 0 {
		goto f
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = E
	q = Fn10003(m, a+32)
	b = m.M
	if q == 0 {
		goto f
	}
	goto e
h:
	if d == 0 {
		goto b
	}
	K = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a))) = L
	s = Fn10003(m, a)
	b = m.M
	if s != 0 {
		goto d
	}
	goto b
	goto b
}
func Fn8725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, p, q, f, r, s, g, t, u, v, h, w, x, y, z int64
	var A, B, C, D, E, i, F, G, H, I, j int64
	var J, b, K, L, N, O, P, Q, R, S int32
	var k, c, l, n, o float64
	d = 0
	J = m.G0
	b = J - 224
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K != 0 {
		goto d
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l3))) = e
d:
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = q
	Fn8723(m, b+160, b+144)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	r = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = s
	Fn9188(m, b+208, b+128)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 6 {
		goto e
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.F64_gt(k, float64(0)) == 0 {
		goto f
	}
	c = float64(0)
g:
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = c
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	t = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	v = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = v
	Fn9193(m, b+192, b+112, b+96)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	h = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = c
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	D = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	Fn9933(m, b+208, b+80, b+64, b+48, b+32, b+16)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if 1 < uint64(i+-1) {
		goto h
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+208))
	n = float64(0)
	if base.F64_gt(l, n)|base.F64_lt(l, n) == 1 {
		goto b
	}
c:
	o = base.F64_add(c, float64(1))
	if base.F64_lt(o, k) != 0 {
		c = o
		goto g
	}
f:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
i:
	m.G0 = b + 224
	return
a:
	return
e:
	Fn10017(m, 42, 51776)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	H = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	goto i
h:
	if i == 0 {
		goto c
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	R = Fn10003(m, b)
	a = m.M
	if R == 0 {
		goto c
	}
	goto b
	goto b
}
func Fn8726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, q, r, g, s, t, h, u, v, w, i, x, y, z, A int64
	var B, C, D, E, F, j, G, H int64
	var I, b, J, K, L, N, O, P, Q, R int32
	var k, l, c, n, o, p, d float64
	e = 0
	I = m.G0
	b = I - 224
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J != 0 {
		goto e
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l3))) = f
e:
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	Fn8723(m, b+160, b+144)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	s = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	Fn9188(m, b+208, b+128)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 6 {
		goto f
	}
	k = float64(-1)
	l = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.F64_gt(l, float64(0)) == 0 {
		d = k
		goto c
	}
	c = float64(0)
g:
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = c
	h = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	u = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	w = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	Fn9193(m, b+192, b+112, b+96)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	i = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = c
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	E = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	Fn9933(m, b+208, b+80, b+64, b+48, b+32, b+16)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if 1 < uint64(j+-1) {
		goto h
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+208))
	o = float64(0)
	if base.F64_gt(n, o)|base.F64_lt(n, o) == 1 {
		goto b
	}
d:
	p = base.F64_add(c, float64(1))
	if base.F64_lt(p, l) != 0 {
		c = p
		goto g
	}
	d = k
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	m.G0 = b + 224
	return
a:
	return
f:
	Fn10017(m, 42, 51776)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	d = c
	goto c
h:
	if j == 0 {
		goto d
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	Q = Fn10003(m, b)
	a = m.M
	if Q == 0 {
		goto d
	}
	goto b
	goto b
}
func Fn8761(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Q, R, b, v, j, o, p, w, q, f, S, T, U, x, V, y int32
	var k, W, c, z, X, r, A, s, B, Y, Z, aa, d, C, D int32
	var ab, E, g, h, F, G, l, H, ac, I, J, n, K, t float64
	var e, L, N, ad, ae, af, ag, ah, u, ai, O, i, aj, ak, al, P int64
	_ = X
	Q = 0
	R = m.G0
	b = R - 64
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = *(*float64)(unsafe.Add(a, uint32(l1)))
	j = v + base.I32_trunc_sat_f64_u(ab)
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1 <= o {
		goto i
	}
	t = math.Float64frombits(uint64(0xfff0000000000000))
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = t
	m.G0 = b + 64
	return
i:
	p = Q
	E = math.Float64frombits(uint64(0xfff0000000000000))
	w = 0
j:
	q = v + p<<3
	f = p
	g = E
k:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(S) <= uint32(f) {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(T) <= uint32(f) {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e = *(*int64)(unsafe.Add(a, uint32(q+U)))
	if e == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(e) {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
c:
	N = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	ad = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	if base.I32_wrap_i64(N) != 1 {
		goto m
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
n:
	h = *(*float64)(unsafe.Add(a, uint32(b)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = h
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	ai = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = ai
	y = 32
	k = b + y
	W = m.G0
	c = W - y
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	O = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	if O == u {
		goto o
	}
	F = float64(0)
p:
	*(*float64)(unsafe.Add(a, uint32(k))) = F
	if O != 1 {
		goto q
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)))
	i = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = i
	aj = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c))) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = al
	z = Fn10151(m, c+16, c)
	a = m.M
	if z != 2 {
		d = z
		goto a
	}
	X = base.B2i32(base.I32_wrap_i64(i) == 2)
	if base.I32_wrap_i64(i) == 2 {
		goto r
	}
	l = G
s:
	if base.I32_wrap_i64(i) == 2 {
		goto t
	}
	P = i
u:
	r = base.I32_wrap_i64(P)
	A = r & -129
	if A != 67 {
		goto e
	}
	if r != 1 {
		goto e
	}
	if base.F64_eq(l, float64(0)) != 0 {
		goto f
	}
	d = 0
a:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	if d != 0 {
		goto v
	}
	H = float64(1)
w:
	*(*float64)(unsafe.Add(a, uint32(k))) = H
q:
	m.G0 = c + 32
	ac = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if base.F64_ne(ac, float64(0)) != 0 {
		goto x
	}
	if base.F64_gt(h, g) != 0 {
		n = h
		goto g
	}
	if base.F64_ne(h, float64(0)) != 0 {
		goto h
	}
	if base.F64_ne(g, float64(0)) != 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 1
	I = float64(1)
	J = base.F64_div(I, h)
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = J
	if base.F64_gt(J, base.F64_div(I, g)) != 0 {
		n = h
		goto g
	}
h:
	n = g
g:
	C = f + 1
	if o != C {
		q = q + 8
		f = C
		g = n
		goto k
	}
	if w&1 != 0 {
		goto y
	}
	K = n
z:
	t = K
	goto d
A:
	t = math.Float64frombits(uint64(0x7ff8000000000000))
	goto d
x:
	D = 1
	if base.B2i32(o+-1 == f) == 0 {
		p = f + D
		E = g
		w = D
		goto j
	}
	goto A
b:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	goto c
l:
	if e&4398046511104 != 0 {
		x = b + 32
		*(*int64)(unsafe.Add(a, uint32(x)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(x))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto c
m:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	Fn9062(m, b+32, b+16)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		goto n
	}
	return
o:
	F = float64(1)
	goto p
r:
	l = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(G))
	goto s
f:
	B = base.I32_trunc_sat_f64_u(l)
	if B != 0 {
		goto B
	}
	d = 1
	goto a
e:
	s = 0
	if r != 1 {
		d = s
		goto a
	}
	if A != 67 {
		d = s
		goto a
	}
	if base.F64_ne(l, float64(0)) != 0 {
		d = s
		goto a
	}
	goto f
t:
	P = 1
	goto u
B:
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+B)))
	d = base.B2i32(aa == Y)
	goto a
v:
	H = float64(0)
	goto w
y:
	K = math.Float64frombits(uint64(0x7ff8000000000000))
	goto z
}
func Fn8762(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Q, R, b, v, j, o, p, w, q, f, S, T, U, x, V, y int32
	var k, W, c, z, X, r, A, s, B, Y, Z, aa, d, C, D int32
	var ab, E, g, h, F, G, l, H, ac, I, J, n, K, t float64
	var e, L, N, ad, ae, af, ag, ah, u, ai, O, i, aj, ak, al, P int64
	_ = X
	Q = 0
	R = m.G0
	b = R - 64
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = *(*float64)(unsafe.Add(a, uint32(l1)))
	j = v + base.I32_trunc_sat_f64_u(ab)
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1 <= o {
		goto i
	}
	t = math.Float64frombits(uint64(0x7ff0000000000000))
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = t
	m.G0 = b + 64
	return
i:
	p = Q
	E = math.Float64frombits(uint64(0x7ff0000000000000))
	w = 0
j:
	q = v + p<<3
	f = p
	g = E
k:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(S) <= uint32(f) {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(T) <= uint32(f) {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e = *(*int64)(unsafe.Add(a, uint32(q+U)))
	if e == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(e) {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
c:
	N = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	ad = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	if base.I32_wrap_i64(N) != 1 {
		goto m
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
n:
	h = *(*float64)(unsafe.Add(a, uint32(b)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = h
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	ai = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = ai
	y = 32
	k = b + y
	W = m.G0
	c = W - y
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	O = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	if O == u {
		goto o
	}
	F = float64(0)
p:
	*(*float64)(unsafe.Add(a, uint32(k))) = F
	if O != 1 {
		goto q
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)))
	i = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = i
	aj = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c))) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = al
	z = Fn10151(m, c+16, c)
	a = m.M
	if z != 2 {
		d = z
		goto a
	}
	X = base.B2i32(base.I32_wrap_i64(i) == 2)
	if base.I32_wrap_i64(i) == 2 {
		goto r
	}
	l = G
s:
	if base.I32_wrap_i64(i) == 2 {
		goto t
	}
	P = i
u:
	r = base.I32_wrap_i64(P)
	A = r & -129
	if A != 67 {
		goto e
	}
	if r != 1 {
		goto e
	}
	if base.F64_eq(l, float64(0)) != 0 {
		goto f
	}
	d = 0
a:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	if d != 0 {
		goto v
	}
	H = float64(1)
w:
	*(*float64)(unsafe.Add(a, uint32(k))) = H
q:
	m.G0 = c + 32
	ac = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if base.F64_ne(ac, float64(0)) != 0 {
		goto x
	}
	if base.F64_lt(h, g) != 0 {
		n = h
		goto g
	}
	if base.F64_ne(h, float64(0)) != 0 {
		goto h
	}
	if base.F64_ne(g, float64(0)) != 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 1
	I = float64(1)
	J = base.F64_div(I, h)
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = J
	if base.F64_lt(J, base.F64_div(I, g)) != 0 {
		n = h
		goto g
	}
h:
	n = g
g:
	C = f + 1
	if o != C {
		q = q + 8
		f = C
		g = n
		goto k
	}
	if w&1 != 0 {
		goto y
	}
	K = n
z:
	t = K
	goto d
A:
	t = math.Float64frombits(uint64(0x7ff8000000000000))
	goto d
x:
	D = 1
	if base.B2i32(o+-1 == f) == 0 {
		p = f + D
		E = g
		w = D
		goto j
	}
	goto A
b:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	goto c
l:
	if e&4398046511104 != 0 {
		x = b + 32
		*(*int64)(unsafe.Add(a, uint32(x)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(x))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto c
m:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	Fn9062(m, b+32, b+16)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		goto n
	}
	return
o:
	F = float64(1)
	goto p
r:
	l = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(G))
	goto s
f:
	B = base.I32_trunc_sat_f64_u(l)
	if B != 0 {
		goto B
	}
	d = 1
	goto a
e:
	s = 0
	if r != 1 {
		d = s
		goto a
	}
	if A != 67 {
		d = s
		goto a
	}
	if base.F64_ne(l, float64(0)) != 0 {
		d = s
		goto a
	}
	goto f
t:
	P = 1
	goto u
B:
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+B)))
	d = base.B2i32(aa == Y)
	goto a
v:
	H = float64(0)
	goto w
y:
	K = math.Float64frombits(uint64(0x7ff8000000000000))
	goto z
}
func Fn8810(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, c, y, d, b, z, i, j, A, k, l, B, C, D, n, E int32
	var F, e, G, H, I, f, J, K, o, L, N, O, P, p, Q, R int32
	var q, S, T, r, s, U, t, u, V, W, X, v, Y, Z, g, aa int32
	var ab, ac, h, ad, ae, w, af, ag, ah, ai, aj int32
	var ak, al float64
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB int64
	x = m.G0
	c = x - 96
	m.G0 = c
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if y != 31 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d&-129 == 67 {
		goto d
	}
	if d < 5 {
		goto d
	}
	ak = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(d == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ak) == 0) != 0 {
		goto d
	}
	al = *(*float64)(unsafe.Add(a, uint32(l1)))
	b = base.I32_trunc_sat_f64_u(al)
	if b == 0 {
		goto b
	}
	z = 0
	i = *(*int32)(unsafe.Add(a, _consts[67]))
	if i == z {
		goto b
	}
	j = int32(uint32(b) >> 4)
	if uint32(b) < uint32(i) {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, _consts[68]))
	k = int32(uint32(b) >> 5)
	l = A + k&134217472 + k&224
	am = *(*int64)(unsafe.Add(a, uint32(l)))
	an = *(*int64)(unsafe.Add(a, uint32(l)+16))
	if am&(int64(1)<<(uint(base.I64_extend_i32_u(j))%64))&(an^-1) == 0 {
		goto i
	}
h:
	B = *(*int32)(unsafe.Add(a, _consts[69]))
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(B+int32(uint32(b)>>9)))) = uint8(C)
i:
	D = *(*int32)(unsafe.Add(a, _consts[8]))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(D+j))))
	if n == 31 {
		goto b
	}
	if n == 246 {
		goto b
	}
	E = 31
	F = *(*int32)(unsafe.Add(a, _consts[70]))
	e = int32(uint32(b) >> 13)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F+e))))
	switch G + -1 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
b:
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = at
	Fn8823(m, c+80, c+64, c+48, c+32)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	au = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ax
	p = Fn8755(m, c+16, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	q = R + b
	S = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if S <= p {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = p
l:
	if b == 0 {
		goto a
	}
	T = 0
	r = *(*int32)(unsafe.Add(a, _consts[67]))
	if r == T {
		goto a
	}
	s = int32(uint32(b) >> 4)
	if uint32(b) < uint32(r) {
		goto m
	}
	U = *(*int32)(unsafe.Add(a, _consts[68]))
	t = int32(uint32(b) >> 5)
	u = U + t&134217472 + t&224
	ay = *(*int64)(unsafe.Add(a, uint32(u)))
	az = *(*int64)(unsafe.Add(a, uint32(u)+16))
	if ay&(int64(1)<<(uint(base.I64_extend_i32_u(s))%64))&(az^-1) == 0 {
		goto n
	}
m:
	V = *(*int32)(unsafe.Add(a, _consts[69]))
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(V+int32(uint32(b)>>9)))) = uint8(W)
n:
	X = *(*int32)(unsafe.Add(a, _consts[8]))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(X+s))))
	if v == 31 {
		goto a
	}
	if v == 246 {
		goto a
	}
	Y = 31
	Z = *(*int32)(unsafe.Add(a, _consts[70]))
	g = int32(uint32(b) >> 13)
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z+g))))
	switch aa + -1 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
a:
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aB
	m.G0 = c + 96
	return
d:
	Fn10017(m, 42, 5656)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn10017(m, 42, 5600)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	O = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(O+int32(uint32(b)>>4)))) = uint8(E)
	goto b
k:
	if b&8191 != 0 {
		goto b
	}
	goto e
j:
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[71]))
	f = I + e*12
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if J&8 == H {
		o = e
		goto q
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)+8))
	o = K
q:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	N = base.I32_rem_u_s(b-o<<13, L)
	if N == 0 {
		goto e
	}
	goto b
c:
	return
f:
	ah = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(ah+int32(uint32(b)>>4)))) = uint8(Y)
	goto a
p:
	if b&8191 != 0 {
		goto a
	}
	goto f
o:
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[71]))
	h = ac + g*12
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if ad&8 == ab {
		w = g
		goto r
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h)+8))
	w = ae
r:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	ag = base.I32_rem_u_s(b-w<<13, af)
	if ag == 0 {
		goto f
	}
	goto a
	goto a
}
func Fn8811(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, b, z, e, c, A, j, k, B, l, n, C, D, E, o, F int32
	var G, f, H, I, J, g, K, L, p, N, O, P, Q, q, R, S int32
	var r, T, U, s, t, V, u, v, W, X, Y, w, Z, aa, h, ab int32
	var ac, ad, i, ae, af, x, ag, ah, ai, aj, ak int32
	var al, am float64
	var an, ao, d, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA int64
	y = m.G0
	b = y - 112
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if z != 30 {
		goto g
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if e&-129 == 67 {
		goto d
	}
	if e < 5 {
		goto d
	}
	al = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(e == 7)&base.B2i32(base.I32_trunc_sat_f64_u(al) == 0) != 0 {
		goto d
	}
	am = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = base.I32_trunc_sat_f64_u(am)
	if c == 0 {
		goto b
	}
	A = 0
	j = *(*int32)(unsafe.Add(a, _consts[67]))
	if j == A {
		goto b
	}
	k = int32(uint32(c) >> 4)
	if uint32(c) < uint32(j) {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, _consts[68]))
	l = int32(uint32(c) >> 5)
	n = B + l&134217472 + l&224
	an = *(*int64)(unsafe.Add(a, uint32(n)))
	ao = *(*int64)(unsafe.Add(a, uint32(n)+16))
	if an&(int64(1)<<(uint(base.I64_extend_i32_u(k))%64))&(ao^-1) == 0 {
		goto i
	}
h:
	C = *(*int32)(unsafe.Add(a, _consts[69]))
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(C+int32(uint32(c)>>9)))) = uint8(D)
i:
	E = *(*int32)(unsafe.Add(a, _consts[8]))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(E+k))))
	if o == 30 {
		goto b
	}
	if o == 246 {
		goto b
	}
	F = 30
	G = *(*int32)(unsafe.Add(a, _consts[70]))
	f = int32(uint32(c) >> 13)
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G+f))))
	switch H + -1 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	Fn8823(m, b+80, b+64, b+48, b+32)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aw
	q = Fn8755(m, b+16, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	r = S + c
	T = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if T <= q {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = q
l:
	if c == 0 {
		goto a
	}
	U = 0
	s = *(*int32)(unsafe.Add(a, _consts[67]))
	if s == U {
		goto a
	}
	t = int32(uint32(c) >> 4)
	if uint32(c) < uint32(s) {
		goto m
	}
	V = *(*int32)(unsafe.Add(a, _consts[68]))
	u = int32(uint32(c) >> 5)
	v = V + u&134217472 + u&224
	ax = *(*int64)(unsafe.Add(a, uint32(v)))
	ay = *(*int64)(unsafe.Add(a, uint32(v)+16))
	if ax&(int64(1)<<(uint(base.I64_extend_i32_u(t))%64))&(ay^-1) == 0 {
		goto n
	}
m:
	W = *(*int32)(unsafe.Add(a, _consts[69]))
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(W+int32(uint32(c)>>9)))) = uint8(X)
n:
	Y = *(*int32)(unsafe.Add(a, _consts[8]))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(Y+t))))
	if w == 30 {
		goto a
	}
	if w == 246 {
		goto a
	}
	Z = 30
	aa = *(*int32)(unsafe.Add(a, _consts[70]))
	h = int32(uint32(c) >> 13)
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa+h))))
	switch ab + -1 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
a:
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aA
	m.G0 = b + 112
	return
d:
	Fn10017(m, 42, 55296)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn10017(m, 42, 55240)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	P = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(P+int32(uint32(c)>>4)))) = uint8(F)
	goto b
k:
	if c&8191 != 0 {
		goto b
	}
	goto e
j:
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[71]))
	g = J + f*12
	K = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if K&8 == I {
		p = f
		goto q
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)+8))
	p = L
q:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	O = base.I32_rem_u_s(c-p<<13, N)
	if O == 0 {
		goto e
	}
	goto b
c:
	return
f:
	ai = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(ai+int32(uint32(c)>>4)))) = uint8(Z)
	goto a
p:
	if c&8191 != 0 {
		goto a
	}
	goto f
o:
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[71]))
	i = ad + h*12
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if ae&8 == ac {
		x = h
		goto r
	}
	af = *(*int32)(unsafe.Add(a, uint32(i)+8))
	x = af
r:
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	ah = base.I32_rem_u_s(c-x<<13, ag)
	if ah == 0 {
		goto f
	}
	goto a
	goto a
}
func Fn8906(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, b, o, p, q, r, s, t, u, v, c, d, e, f, g, w int32
	var x, y int32
	var h, z, A, B, C, D, E, F, G, H, I, i, j, J, K, L int64
	var N, k, l, O, P, Q, R, S, T int64
	n = m.G0
	b = n - 272
	m.G0 = b
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = h
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = C
	o = Fn9956(m, b+160, b+144, l3)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_s(o)
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = E
	q = Fn9958(m, b+128)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = G
	Fn9957(m, l0, b+112)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	m.G0 = b + 272
	return
a:
	return
b:
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	v = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	c = Fn10049(m, v, 7)
	a = m.M
	d = u + c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(d))) = 281474976841728
	e = c + 16
	f = 2147483647
	if uint32(e) < uint32(f) {
		goto d
	}
	g = f
e:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(c)
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	Fn9957(m, b+224, b+96)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	j = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	J = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	Fn9183(m, b+192, b+80, b+64, b+48, 344506837)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = 4662782522793394176
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = k
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	O = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	Fn9183(m, b+192, b+32, b+16, b, 931225541)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	goto c
d:
	g = e
	goto e
}
func Fn9011(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64) {
	a := m.M
	var C, e, l, D, E, F, f, n, G, H, I, o, J, h, p int32
	var q, K, L, i, r, c, s, N, O, j, t, b, P, Q, u, v int64
	var w, k, x, d, y, g, z int64
	var A, B float64
	if base.F64_lt(l2, float64(2.251799813685248e+15)) == 0 {
		goto e
	}
	c = base.I64_trunc_sat_f64_s(l2)
f:
	if base.F64_lt(l3, float64(2.251799813685248e+15)) == 0 {
		goto g
	}
	b = base.I64_trunc_sat_f64_s(l3)
h:
	switch l1 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	default:
	case 6:
		goto n
	case 7:
		goto o
	case 8:
		goto p
	case 9:
		goto q
	case 10:
		goto r
	}
b:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	return
e:
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	e = C + base.I32_trunc_sat_f64_u(base.F64_add(l2, float64(-2.251799813685248e+15)))
	l = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if 2 < uint32(l) {
		goto s
	}
	if l != 2 {
		goto t
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if -1 < D {
		goto u
	}
s:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	return
c:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if E != 0 {
		goto v
	}
	r = i
w:
	c = r
	goto f
t:
	L = int64(*(*uint32)(unsafe.Add(a, uint32(e)+8)))
	i = L
	goto c
u:
	K = *(*int64)(unsafe.Add(a, uint32(e+8)))
	i = K
	goto c
v:
	r = 0 - i
	goto w
g:
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	f = F + base.I32_trunc_sat_f64_u(base.F64_add(l3, float64(-2.251799813685248e+15)))
	n = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if 2 < uint32(n) {
		goto x
	}
	if n != 2 {
		goto y
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if -1 < G {
		goto z
	}
x:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	return
d:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if H != 0 {
		goto A
	}
	t = j
B:
	b = t
	goto h
y:
	O = int64(*(*uint32)(unsafe.Add(a, uint32(f)+8)))
	j = O
	goto d
z:
	N = *(*int64)(unsafe.Add(a, uint32(f+8)))
	j = N
	goto d
A:
	t = 0 - j
	goto B
a:
	y = d >> 63
	g = d ^ y - y
	if 2251799813685247 < uint64(g) {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4
	A = base.F64_convert_i64_u(g)
	if d < 0 {
		goto D
	}
	B = A
E:
	*(*float64)(unsafe.Add(a, uint32(l0))) = B
	return
j:
	x = c - b
	if (x^c)&(b^c) <= -1 {
		goto b
	}
	d = x
	goto a
i:
	k = b + c
	if -1 < (k^c)&(k^b) {
		d = k
		goto a
	}
	goto b
r:
	if b <= -1 {
		goto b
	}
	v = 63
	if uint64(b) < uint64(v) {
		goto F
	}
	w = v
G:
	d = c >> (uint(w) % 64)
	goto a
q:
	if 62 < uint64(b) {
		goto b
	}
	u = c << (uint(b) % 64)
	if u>>(uint(b)%64) != c {
		goto b
	}
	d = u
	goto a
p:
	d = b ^ c
	goto a
o:
	d = b | c
	goto a
n:
	d = b & c
	goto a
m:
	Q = base.I64_rem_s(c, b)
	d = Q
	goto a
l:
	P = base.I64_div_s(c, b)
	d = P
	goto a
k:
	if base.F64_lt(base.F64_abs(base.F64_mul(base.F64_convert_i64_s(c), base.F64_convert_i64_s(b))), float64(9e+18)) == 0 {
		goto b
	}
	d = b * c
	goto a
F:
	w = b
	goto G
C:
	I = 0
	o = Fn10049(m, I, 4)
	a = m.M
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	h = o + J
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = g
	if uint64(g) < 4294967296 {
		goto H
	}
	p = 2
I:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(h))) = base.I32_wrap_i64(int64(uint64(d) >> 63))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(base.F64_convert_i32_u(o), float64(2.251799813685248e+15))
	return
D:
	B = base.F64_neg(A)
	goto E
H:
	p = 1
	goto I
}
func Fn9065(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, q, r, s, t, u, v, w int32
	var g, x, y, h, z, A, B, C, D, f, E, F, G, H, i int64
	var I, J, c, j, K, L, k, N, d, e, O, l, n, o, P, Q float64
	var R float64
	p = m.G0
	b = p - 64
	m.G0 = b
	g = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if base.I32_wrap_i64(g) != 1 {
		goto c
	}
	if g != 1 {
		goto g
	}
	I = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = I
h:
	if base.F64_gt(c, float64(0)) == 0 {
		goto d
	}
	if base.F64_le(c, float64(2.147483647e+09)) == 0 {
		goto d
	}
	j = base.F64_trunc(c)
	if base.F64_eq(c, j) != 0 {
		goto b
	}
	if base.F64_eq(base.F64_copysign(base.F64_sub(c, j), c), float64(0)) != 0 {
		goto b
	}
c:
	Fn10017(m, 45, 50496)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	Fn9067(m, b+48, b+32)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		J = *(*float64)(unsafe.Add(a, uint32(b)+48))
		c = J
		goto h
	}
a:
	return
b:
	h = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if h != 1 {
		goto i
	}
	K = *(*float64)(unsafe.Add(a, uint32(l1)))
	k = K
j:
	if base.F64_lt(base.F64_abs(k), float64(2.251799813685248e+15)) != 0 {
		goto k
	}
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	N = *(*float64)(unsafe.Add(a, uint32(l1)))
	f = D
	d = N
	e = float64(0)
l:
	if f == 1 {
		l = d
		goto m
	}
	if base.I32_wrap_i64(f) != 1 {
		goto n
	}
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
o:
	O = *(*float64)(unsafe.Add(a, uint32(b)+48))
	l = O
m:
	if base.F64_ge(base.F64_abs(l), float64(9.007199254740992e+15)) == 0 {
		goto e
	}
	i = 1
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = i
	n = base.F64_mul(d, float64(0.5))
	*(*float64)(unsafe.Add(a, uint32(l1))) = n
	f = i
	d = n
	e = base.F64_add(e, float64(1))
	goto l
d:
	if base.F64_ne(base.F64_sub(c, base.F64_trunc(c)), float64(0)) != 0 {
		goto c
	}
	goto b
i:
	if base.I32_wrap_i64(h) != 1 {
		goto p
	}
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
q:
	L = *(*float64)(unsafe.Add(a, uint32(b)+48))
	k = L
	goto j
p:
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	Fn9062(m, b+48, b+16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto q
f:
	m.G0 = b + 64
	return
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4
	R = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = R
	goto f
e:
	o = base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10)))
	Fn9010(m, b+48, 9, o, base.F64_add(e, float64(32)))
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+48))
	Fn9010(m, b+48, 9, base.F64_add(d, base.F64_mul(o, float64(-4.294967296e+09))), e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+48))
	Fn9010(m, l0, 0, P, Q)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto f
n:
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	Fn9062(m, b+48, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto o
	goto e
}
func Fn9165(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, o, v, g, w, x, p, h, c float64
	var y, b, z, j, A, i, q, B, k, C, D, E, r, F, G, l int32
	var H int32
	var s, t, u, I, J, f, K, L, N, O, P, Q, R, n, d, S int64
	e = float64(0)
	y = m.G0
	b = y - 128
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if z != 6 {
		c = e
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	j = base.I32_wrap_i64(s)
	if j&-129 == 67 {
		c = e
		goto a
	}
	if j < 6 {
		c = e
		goto a
	}
	o = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(j == 7)&base.B2i32(base.I32_trunc_sat_f64_u(o) == 0) != 0 {
		c = e
		goto a
	}
	t = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	Fn9303(m, b+112, b+48, b+32, 132808088)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if i&-129 == 67 {
		goto c
	}
	if i < 6 {
		goto c
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+112))
	q = base.I32_trunc_sat_f64_u(v)
	if base.B2i32(i == 7)&base.B2i32(q == 0) != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	f = s
	g = o
d:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	K = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	k = base.I32_wrap_i64(f)
	if k == 7 {
		goto e
	}
	if k != 33 {
		goto g
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	Fn9297(m, b+96, b+16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+104))
	w = *(*float64)(unsafe.Add(a, uint32(b)+96))
	n = O
	p = w
h:
	if base.I32_wrap_i64(n) == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = p
i:
	d = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = d
	S = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l2))) = S
	if d == 0 {
		c = e
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(l2)))
	l = base.I32_trunc_sat_f64_u(h)
	if l == base.I32_trunc_sat_f64_u(g) {
		c = e
		goto a
	}
	if base.B2i32(d == 7)&base.B2i32(l == 0) != 0 {
		c = e
		goto a
	}
	if d == 1 {
		f = d
		g = h
		goto d
	}
	if base.I32_wrap_i64(d) != i {
		f = d
		g = h
		goto d
	}
	if l != q {
		f = d
		g = h
		goto d
	}
	c = float64(1)
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 128
	return
c:
	Fn10017(m, 42, 47160)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
f:
	Fn9435(m, b+112, k)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	goto i
e:
	x = *(*float64)(unsafe.Add(a, uint32(b)+112))
	r = B + base.I32_trunc_sat_f64_u(x)
	R = int64(*(*uint8)(unsafe.Add(a, uint32(r)+5)))
	F = *(*int32)(unsafe.Add(a, uint32(r)+8))
	n = R
	p = base.F64_convert_i32_s(F)
	goto h
g:
	P = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	Fn9295(m, b+112, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if E != 7 {
		goto f
	}
	goto e
	goto e
}
func Fn9198(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aq, b, ar, as, l, at, n, au, G, d, H, I, av, e, h, aw int32
	var ax, ay, t, az, J, u, o, aA, aB, K, aC, aD, aE, aF, L, N int32
	var v, p, aG, aH, aI, O, aJ, f, i, aK, aL, aM, w, aN, P, x int32
	var q, aO, aP, Q, aQ, aR, aS, aT, j, R, y, z, S, T, U, V int32
	var W, A, aU, c, X, Y, Z, aV, B, aa, ab, aW, k, r, ac, ad int32
	var C, ae, af, aX, D, s, aY, ag, g int32
	var ah, aZ, a0, a1, a2, a3, a4, ai, a5, a6, aj, a7, a8, a9, ba, ak int64
	var bb, bc, E, al, bd, be, bf, bg, bh, bi, bj, bk int64
	var bl, am, F, an, bm, bn, ao, ap float64
	_, _, _, _, _, _ = ax, aC, aF, aL, aQ, aT
	aq = m.G0
	b = aq - 80
	m.G0 = b
	ar = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ar != 0 {
		goto j
	}
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(l3))) = ah
j:
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a0
	Fn9439(m, b+64, b+48)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto c
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l2))) = a2
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	bl = *(*float64)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(l+base.I32_trunc_sat_f64_u(bl))))
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a4
	n = Fn9197(m, b+32, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto c
	}
	am = *(*float64)(unsafe.Add(a, uint32(l2)))
	ai = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if ai == 195 {
		an = am
		al = ai
		goto d
	}
	G = l + base.I32_trunc_sat_f64_u(am)
	d = *(*int32)(unsafe.Add(a, uint32(G)))
	H = d + 6
	if uint32(H) < 8193 {
		goto k
	}
	I = 195
	av = m.G0
	e = av - 32
	m.G0 = e
	h = H
e:
	aw = *(*int32)(unsafe.Add(a, _consts[67]))
	if aw != 0 {
		goto l
	}
	Fn10023(m)
	a = m.M
	goto e
c:
	return
d:
	if base.I32_wrap_i64(al) != 0 {
		goto m
	}
	if base.I32_trunc_sat_f64_u(an) == 0 {
		ap = float64(0)
		goto n
	}
m:
	bd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bg
	A = b + 16
	aU = m.G0
	c = aU - 32
	m.G0 = c
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	bm = *(*float64)(unsafe.Add(a, uint32(A)))
	Y = X + base.I32_trunc_sat_f64_u(bm)
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if Z != -1 {
		B = Z
		goto o
	}
	bh = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bi
	aV = Fn9182(m, c+16)
	a = m.M
	B = aV
o:
	bn = *(*float64)(unsafe.Add(a, uint32(b)))
	aa = X + base.I32_trunc_sat_f64_u(bn)
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ab != -1 {
		k = ab
		goto p
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c))) = bk
	aW = Fn9182(m, c)
	a = m.M
	k = aW
p:
	r = -1
	if B-n < k {
		g = r
		goto a
	}
	if k != 0 {
		goto q
	}
	g = n
a:
	m.G0 = c + 32
	if g != -1 {
		goto r
	}
	ao = float64(0)
s:
	ap = ao
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = ap
	m.G0 = b + 80
	return
b:
	if d < 1 {
		goto f
	}
	R = 4
	y = G + R
	z = j + l + R
	S = d
t:
	T = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if uint32(T) <= 255 {
		goto u
	}
	F = float64(0)
	E = 0
v:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = E
	*(*float64)(unsafe.Add(a, uint32(l2))) = F
	an = F
	al = E
	goto d
k:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d+13)>>3))+uint32(_consts[73]))))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(L<<1)+uint32(_consts[5]))))
	v = L * 12
	p = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[6])))
	aG = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[7])))
	if uint32(aG) <= uint32(p) {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[6]))) = p + N
	aH = *(*int32)(unsafe.Add(a, _consts[8]))
	aI = 195
	*(*uint8)(unsafe.Add(a, uint32(aH+int32(uint32(p)>>4)))) = uint8(aI)
	j = p
	goto b
x:
	j = K
	goto b
y:
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = aD
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	a8 = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(a8) >> 20)
	aE = *(*int32)(unsafe.Add(a, _consts[30]))
	aF = Fn9991(m, aE, 33555012, e)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.G0 = e + 32
	goto x
z:
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[6]))) = o + J
	aB = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(aB+int32(uint32(o)>>4)))) = uint8(I)
	K = o
	goto g
l:
	ax = 0
	a5 = *(*int64)(unsafe.Add(a, _consts[76]))
	a6 = *(*int64)(unsafe.Add(a, _consts[77]))
	aj = a5 + a6
	a7 = Fn10050(m)
	a = m.M
	if aj < a7 {
		goto A
	}
	*(*int64)(unsafe.Add(a, _consts[76])) = 0
	Fn10051(m, aj)
	a = m.M
A:
	if !(uint32(h) < 8193) {
		ay = Fn10052(m, h, I)
		a = m.M
		K = ay
		goto g
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+7)>>3))+uint32(_consts[73]))))
	az = Fn10048(m, t)
	a = m.M
	if az == 0 {
		goto y
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[5]))))
	u = t * 12
	o = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[6])))
	aA = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[7])))
	if uint32(aA) <= uint32(o) {
		h = J
		goto e
	}
	goto z
w:
	O = 195
	aJ = m.G0
	f = aJ - 32
	m.G0 = f
	i = N
h:
	aK = *(*int32)(unsafe.Add(a, _consts[67]))
	if aK != 0 {
		goto B
	}
	Fn10023(m)
	a = m.M
	goto h
C:
	j = Q
	goto b
D:
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = aR
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	bc = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(bc) >> 20)
	aS = *(*int32)(unsafe.Add(a, _consts[30]))
	aT = Fn9991(m, aS, 33555012, f)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = f + 32
	goto C
E:
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[6]))) = q + P
	aP = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(aP+int32(uint32(q)>>4)))) = uint8(O)
	Q = q
	goto i
B:
	aL = 0
	a9 = *(*int64)(unsafe.Add(a, _consts[76]))
	ba = *(*int64)(unsafe.Add(a, _consts[77]))
	ak = a9 + ba
	bb = Fn10050(m)
	a = m.M
	if ak < bb {
		goto F
	}
	*(*int64)(unsafe.Add(a, _consts[76])) = 0
	Fn10051(m, ak)
	a = m.M
F:
	if !(uint32(i) < 8193) {
		aM = Fn10052(m, i, O)
		a = m.M
		Q = aM
		goto i
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[73]))))
	aN = Fn10048(m, w)
	a = m.M
	if aN == 0 {
		goto D
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[5]))))
	x = w * 12
	q = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[6])))
	aO = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[7])))
	if uint32(aO) <= uint32(q) {
		i = P
		goto h
	}
	goto E
f:
	V = 0
	if V < d {
		goto G
	}
	W = V
H:
	*(*int32)(unsafe.Add(a, uint32(l+j))) = W
	F = base.F64_convert_i32_u(j)
	E = 195
	goto v
u:
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(T)
	U = S + -1
	if U != 0 {
		y = y + 2
		z = z + 1
		S = U
		goto t
	}
	goto f
G:
	W = d
	goto H
q:
	ac = B - k
	if ac < n {
		g = r
		goto a
	}
	ad = 4
	C = Y + ad
	ae = C + ac
	af = aa + ad
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	D = C + n
I:
	s = Fn8654(m, D, aX, ae+1-D)
	a = m.M
	if s == 0 {
		g = r
		goto a
	}
	aY = Fn17951(m, s, af, k)
	a = m.M
	if aY != 0 {
		goto J
	}
	g = s - C
	goto a
K:
	g = r
	goto a
J:
	ag = s + 1
	if uint32(ag) <= uint32(ae) {
		D = ag
		goto I
	}
	goto K
r:
	ao = float64(1)
	goto s
}
func Fn9231(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var au, b, t, av, aw, ax, G, H, f, I, J, ay, K, L, u, g int32
	var az, aA, aB, aC, h, N, O, v, w, P, aD, Q, aE, aF, i, R int32
	var S, T, aG, aH, U, V, j, W, X, aI, Y, Z, x, k, aJ, aK int32
	var aL, aM, l, aa, ab, y, z, ac, aN, ad, A, ae, aO, af, n, aP int32
	var o, p, ag, d, ah, ai, e, B, aQ, C, D, aR, aj, E, ak, al int32
	var am, an, ao, ap, aq, q, aS, aT, ar, aU int32
	var aV, aW, aX, aY, aZ, r, a0, s, c, as, F float64
	var a1, a2, a3, a4, a5, a6, a7, at, a8, a9, ba, bb, bc, bd, be, bf int64
	var bg int64
	au = m.G0
	b = au - 80
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t == 7 {
		goto m
	}
	if t == 67 {
		goto c
	}
	if t != 0 {
		goto f
	}
	Fn10017(m, 42, 50224)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = F
	m.G0 = b + 80
	return
g:
	F = float64(1)
	goto d
n:
	Fn10017(m, 42, 50224)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aE != 0 {
		goto o
	}
	at = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = at
	*(*int64)(unsafe.Add(a, uint32(l3))) = at
o:
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a9
	Fn9439(m, b+64, b+32)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bb
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = *(*float64)(unsafe.Add(a, uint32(l1)))
	R = base.I32_trunc_sat_f64_u(aX)
	S = *(*int32)(unsafe.Add(a, uint32(i+R)))
	bc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bd
	T = Fn9197(m, b+16, S)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aH != 195 {
		goto p
	}
	aY = *(*float64)(unsafe.Add(a, uint32(l2)))
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	V = U + base.I32_trunc_sat_f64_u(aY)
	j = *(*int32)(unsafe.Add(a, uint32(V)))
	W = j << 1
	X = W + 6
	if uint32(X) < 8193 {
		goto q
	}
	aI = Fn10019(m, X, 67)
	a = m.M
	l = aI
h:
	aa = U + l
	*(*int32)(unsafe.Add(a, uint32(aa))) = j
	if j == 0 {
		goto r
	}
	ab = 4
	y = aa + ab
	z = V + ab
	ac = j
s:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(aN)
	ad = ac + -1
	if ad != 0 {
		y = y + 2
		z = z + 1
		ac = ad
		goto s
	}
r:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l2))) = base.F64_convert_i32_u(l)
p:
	aZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = base.I32_trunc_sat_f64_u(aZ)
	ae = *(*int32)(unsafe.Add(a, uint32(i+A)))
	if ae != -1 {
		E = ae
		goto t
	}
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bf
	r = float64(0)
	aO = 0
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	a0 = *(*float64)(unsafe.Add(a, uint32(b)))
	n = af + base.I32_trunc_sat_f64_u(a0)
	aP = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	p = *(*int32)(unsafe.Add(a, uint32(af+(aP-o)+-4)))
	if p < aO {
		c = r
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	if -1 < ag {
		D = ag
		goto i
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+8))
	d = base.I32_wrap_i64(bg)
	if 83 <= d {
		goto u
	}
	e = 1
e:
	B = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if -1 < B {
		goto v
	}
	if p < o {
		c = r
		goto b
	}
	s = base.F64_floor(base.F64_div(base.F64_convert_i32_s(p-o), base.F64_convert_i32_u(e)))
	if base.F64_gt(s, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(s, float64(2.147483648e+09)) == 0 {
		goto j
	}
	C = base.I32_trunc_sat_f64_s(s)
w:
	if C < 0 {
		c = r
		goto b
	}
	D = C
i:
	c = base.F64_convert_i32_u(D)
b:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto k
	}
	aj = base.I32_trunc_sat_f64_s(c)
x:
	E = aj
t:
	as = float64(0)
	if S-T < E {
		F = as
		goto d
	}
	ak = 1
	al = E << (uint(ak) % 32)
	if al < ak {
		goto g
	}
	am = T<<1 + R
	an = 2147483647
	if uint32(am) < uint32(an) {
		goto y
	}
	ao = an
z:
	ap = 2147483647
	if uint32(A) < uint32(ap) {
		goto A
	}
	aq = ap
B:
	q = 0
C:
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(ao+i+4+q))))
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(aq+i+4+q))))
	if aS != aT {
		F = as
		goto d
	}
	ar = q + 2
	if al <= ar {
		goto g
	}
	q = ar
	goto C
f:
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a1&4294967167 != 67 {
		goto D
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a3
E:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l1))) = a7
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ax != 195 {
		goto c
	}
	aW = *(*float64)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	H = G + base.I32_trunc_sat_f64_u(aW)
	f = *(*int32)(unsafe.Add(a, uint32(H)))
	I = f << 1
	J = I + 6
	if uint32(J) < 8193 {
		goto F
	}
	ay = Fn10019(m, J, 67)
	a = m.M
	h = ay
l:
	N = G + h
	*(*int32)(unsafe.Add(a, uint32(N))) = f
	if f == 0 {
		goto G
	}
	O = 4
	v = N + O
	w = H + O
	P = f
H:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(aD)
	Q = P + -1
	if Q != 0 {
		v = v + 2
		w = w + 1
		P = Q
		goto H
	}
G:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_u(h)
	goto c
m:
	aV = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aV) == 0 {
		goto n
	}
	goto f
a:
	return
D:
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a5
	Fn9072(m, b+64, b+48)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto E
F:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(I+13)>>3))+uint32(_consts[73]))))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(K<<1)+uint32(_consts[5]))))
	u = K * 12
	g = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[6])))
	az = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[7])))
	if !(uint32(az) <= uint32(g)) {
		*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[6]))) = g + L
		aA = *(*int32)(unsafe.Add(a, _consts[8]))
		aB = 67
		*(*uint8)(unsafe.Add(a, uint32(aA+int32(uint32(g)>>4)))) = uint8(aB)
		h = g
		goto l
	}
	aC = Fn10019(m, L, 67)
	a = m.M
	h = aC
	goto l
q:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(W+13)>>3))+uint32(_consts[73]))))
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(Y<<1)+uint32(_consts[5]))))
	x = Y * 12
	k = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[6])))
	aJ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[7])))
	if !(uint32(aJ) <= uint32(k)) {
		*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[6]))) = k + Z
		aK = *(*int32)(unsafe.Add(a, _consts[8]))
		aL = 67
		*(*uint8)(unsafe.Add(a, uint32(aK+int32(uint32(k)>>4)))) = uint8(aL)
		l = k
		goto h
	}
	aM = Fn10019(m, Z, 67)
	a = m.M
	l = aM
	goto h
u:
	if !(85 <= uint32(d)) {
		e = 2
		goto e
	}
	if !(87 <= uint32(d)) {
		e = 4
		goto e
	}
	if d == 90 {
		goto I
	}
	ah = 8
J:
	if d == 89 {
		goto K
	}
	ai = ah
L:
	e = ai
	goto e
I:
	ah = 4
	goto J
K:
	ai = 2
	goto L
j:
	aQ = Fn10005(m, s)
	a = m.M
	C = aQ
	goto w
v:
	if B*e+o <= p {
		D = B
		goto i
	}
	c = r
	goto b
k:
	aR = Fn10005(m, c)
	a = m.M
	aj = aR
	goto x
y:
	ao = am
	goto z
A:
	aq = A
	goto B
}
func Fn9264(m *base.Module, l0 int32) int32 {
	a := m.M
	var bt, bu, d, c, y, z, V, W, X, Y, Z, aa, bv, ab, bw, ac int32
	var bx, ad, ae, af, A, by, ag, B, C, bz, bA, bB, D, ah, bC, bD int32
	var g, bE, ai, E, bF, aj, h, bG, bH, ak, al, bI, bJ, bK, am, an int32
	var ao, bL, bM, ap, aq, ar, bN, bO, bP, i, bQ, as, F, bR, at, j int32
	var bS, bT, au, av, bU, bV, bW, aw, ax, ay, az, bX, bY, G, aA, bZ int32
	var b, b0, b1, b2, k, l, aB, aC, H, b3, aD, n, aE, aF, b4, b5 int32
	var b6, aG, aH, aI, o, b7, I, aJ, b8, J, K, aK, e, L, aL, b9 int32
	var aM, p, aN, aO, aP, aQ, aR, aS, aT, ca, aU, aV, N, aW, aX, aY int32
	var aZ, a0, O, cb, t, u, a1, v, f, a2, P, Q, a3, a4, a5, cc int32
	var a6, a7, a8, a9, ba, bb, bc, bd, w, be, R, bf, x int32
	var bg, S, cd, bh, q, bi, bj, bk, bl, r, bm, bn, ce, bo, T, cf float64
	var s, U, bp, bq, cg, ch, ci float64
	var cj, ck, br, cl, bs, cm int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = bt, bC, bI, bJ, bL, bO, bU, bV, bX, b4, b5, b8, cb
	bt = 0
	bu = m.G0
	d = bu - 16
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bg = *(*float64)(unsafe.Add(a, _consts[78]))
	y = c + base.I32_trunc_sat_f64_u(bg)
	z = *(*int32)(unsafe.Add(a, uint32(y+l0*24)+12))
	if z == -1 {
		goto l
	}
	V = z
m:
	W = -1
	X = y + V*24
	Y = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if Y == W {
		x = W
		goto a
	}
	Z = -1
	aa = y + Y*24
	bv = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	if bv != Z {
		x = Z
		goto a
	}
	ab = -1
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if 1 < uint32((bw+ab)&255) {
		x = ab
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(X)+16))
	if ac != -1 {
		V = ac
		goto m
	}
	bx = *(*int32)(unsafe.Add(a, _consts[79]))
	S = bg
	ad = z
n:
	ae = 24
	af = c + ad*ae
	A = base.I32_trunc_sat_f64_u(S)
	by = *(*int32)(unsafe.Add(a, uint32(af+A)+12))
	ag = c + by*ae
	B = ag + A
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if bz == 1 {
		goto o
	}
	bA = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if bA < 1 {
		T = S
		G = A
		goto b
	}
	bB = 0
	cd = *(*float64)(unsafe.Add(a, _consts[80]))
	D = c + C<<3
	ah = bB
	bh = cd
p:
	cj = *(*int64)(unsafe.Add(a, uint32(D+base.I32_trunc_sat_f64_u(bh))))
	bC = 0
	bD = m.G0
	g = bD - 16
	m.G0 = g
	bE = *(*int32)(unsafe.Add(a, _consts[79]))
	ai = (bE + 1) << 3
	E = *(*int32)(unsafe.Add(a, _consts[81]))
	if ai <= E {
		goto q
	}
	if E != 0 {
		goto r
	}
	q = float64(4096)
s:
	if base.F64_gt(q, float64(-2.147483649e+09)) == 0 {
		goto c
	}
	if base.F64_lt(q, float64(2.147483648e+09)) == 0 {
		goto c
	}
	aj = base.I32_trunc_sat_f64_s(q)
t:
	h = aj
u:
	if h < ai {
		h = h << 1
		goto u
	}
	Fn8829(m, g, h)
	a = m.M
	ck = *(*int64)(unsafe.Add(a, uint32(g)+8))
	bi = *(*float64)(unsafe.Add(a, uint32(g)))
	bj = *(*float64)(unsafe.Add(a, _consts[80]))
	if base.F64_eq(bj, float64(0)) != 0 {
		goto d
	}
	bG = 0
	bH = *(*int32)(unsafe.Add(a, _consts[79]))
	ak = bH << 3
	if ak == bG {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, al+base.I32_trunc_sat_f64_u(bi), al+base.I32_trunc_sat_f64_u(bj), ak)
d:
	*(*int64)(unsafe.Add(a, _consts[82])) = ck
	bI = 0
	*(*float64)(unsafe.Add(a, _consts[80])) = bi
	*(*int32)(unsafe.Add(a, _consts[81])) = h
q:
	br = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = br
	*(*int64)(unsafe.Add(a, uint32(d))) = br
	m.G0 = g + 16
	bJ = 0
	bK = *(*int32)(unsafe.Add(a, _consts[79]))
	bk = *(*float64)(unsafe.Add(a, _consts[80]))
	am = bK<<3 + base.I32_trunc_sat_f64_u(bk)
	an = 2147483647
	if uint32(am) < uint32(an) {
		goto v
	}
	ao = an
w:
	*(*int64)(unsafe.Add(a, uint32(c+ao))) = cj
	bL = 0
	bM = *(*int32)(unsafe.Add(a, _consts[79]))
	ap = 1
	*(*int32)(unsafe.Add(a, _consts[79])) = bM + ap
	aq = ah + ap
	bl = *(*float64)(unsafe.Add(a, _consts[78]))
	ar = base.I32_trunc_sat_f64_u(bl)
	bN = *(*int32)(unsafe.Add(a, uint32(ag+ar)+8))
	if aq < bN {
		D = D + 8
		ah = aq
		bh = bk
		goto p
	}
	T = bl
	G = ar
b:
	aA = *(*int32)(unsafe.Add(a, uint32(af+G)+16))
	if aA != -1 {
		S = T
		ad = aA
		goto n
	}
	b = bx
x:
	b0 = 2
	b1 = 0
	b2 = m.G0
	k = b2 - 16
	m.G0 = k
	l = *(*int32)(unsafe.Add(a, _consts[83]))
	aB = l + 1
	aC = aB * 24
	H = *(*int32)(unsafe.Add(a, _consts[84]))
	if H < aC {
		goto y
	}
	cf = *(*float64)(unsafe.Add(a, _consts[78]))
	bq = cf
z:
	b5 = 0
	*(*int32)(unsafe.Add(a, _consts[83])) = aB
	b6 = *(*int32)(unsafe.Add(a, _consts[0]))
	aG = l*24 + base.I32_trunc_sat_f64_u(bq)
	aH = 2147483647
	if uint32(aG) < uint32(aH) {
		goto A
	}
	aI = aH
B:
	o = b6 + aI
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(o)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+1)) = uint8(b1)
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(b0)
	m.G0 = k + 16
	b7 = *(*int32)(unsafe.Add(a, _consts[79]))
	I = b7 - b
	aJ = I + b
	if I < 2 {
		goto C
	}
	b8 = 0
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	cg = *(*float64)(unsafe.Add(a, _consts[80]))
	K = base.I32_trunc_sat_f64_u(cg)
	aK = J + K
	e = b + 1
D:
	L = e << 3
	aL = aK + L
	b9 = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if e <= b {
		N = L
		goto e
	}
	p = L
	aN = e + -1
E:
	aO = aK + p
	aP = *(*int32)(unsafe.Add(a, uint32(aO+-8)))
	if aP <= aM {
		N = p
		goto e
	}
	aQ = K + p
	aR = 2147483647
	if uint32(aQ) < uint32(aR) {
		goto F
	}
	aS = aR
G:
	aT = J + aS
	ca = *(*int32)(unsafe.Add(a, uint32(aO+-4)))
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = ca
	*(*int32)(unsafe.Add(a, uint32(aT))) = aP
	aU = p + -8
	aV = aN + -1
	if b <= aV {
		p = aU
		aN = aV
		goto E
	}
	N = aU
e:
	aW = N + K
	aX = 2147483647
	if uint32(aW) < uint32(aX) {
		goto H
	}
	aY = aX
I:
	aZ = J + aY
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = b9
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aM
	a0 = e + 1
	if a0 < e {
		goto J
	}
	O = a0
K:
	if O < aJ {
		e = O
		goto D
	}
C:
	if I < 1 {
		R = b
		goto L
	}
	cb = 0
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	ch = *(*float64)(unsafe.Add(a, _consts[80]))
	u = base.I32_trunc_sat_f64_u(ch)
	a1 = t + u
	v = t + (u + b<<3)
	f = b
	a2 = b
M:
	P = f << 3
	Q = *(*int32)(unsafe.Add(a, uint32(v+4)))
	a3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if f <= b {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(a1+P+-4)))
	if a4+1 < a3 {
		goto f
	}
	if Q <= a4 {
		w = f
		goto g
	}
	a5 = P + -8
	cc = *(*int32)(unsafe.Add(a, uint32(a1+a5)))
	a6 = a5 + u
	a7 = 2147483647
	if uint32(a6) < uint32(a7) {
		goto N
	}
	a8 = a7
O:
	a9 = t + a8
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(a9))) = cc
	w = f
g:
	be = a2 + 1
	if be < aJ {
		v = v + 8
		f = w
		a2 = be
		goto M
	}
	R = w
L:
	*(*int32)(unsafe.Add(a, _consts[79])) = R
	ci = *(*float64)(unsafe.Add(a, _consts[78]))
	bf = c + l*24 + base.I32_trunc_sat_f64_u(ci)
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = R - b
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = b
	x = l
a:
	m.G0 = d + 16
	return x
l:
	bZ = *(*int32)(unsafe.Add(a, _consts[79]))
	b = bZ
	goto x
o:
	bO = 0
	bP = m.G0
	i = bP - 16
	m.G0 = i
	bQ = *(*int32)(unsafe.Add(a, _consts[79]))
	as = (bQ + 1) << 3
	F = *(*int32)(unsafe.Add(a, _consts[81]))
	if as <= F {
		goto P
	}
	if F != 0 {
		goto Q
	}
	r = float64(4096)
R:
	if base.F64_gt(r, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(r, float64(2.147483648e+09)) == 0 {
		goto h
	}
	at = base.I32_trunc_sat_f64_s(r)
S:
	j = at
T:
	if j < as {
		j = j << 1
		goto T
	}
	Fn8829(m, i, j)
	a = m.M
	cl = *(*int64)(unsafe.Add(a, uint32(i)+8))
	bm = *(*float64)(unsafe.Add(a, uint32(i)))
	bn = *(*float64)(unsafe.Add(a, _consts[80]))
	if base.F64_eq(bn, float64(0)) != 0 {
		goto i
	}
	bS = 0
	bT = *(*int32)(unsafe.Add(a, _consts[79]))
	au = bT << 3
	if au == bS {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, av+base.I32_trunc_sat_f64_u(bm), av+base.I32_trunc_sat_f64_u(bn), au)
i:
	*(*int64)(unsafe.Add(a, _consts[82])) = cl
	bU = 0
	*(*float64)(unsafe.Add(a, _consts[80])) = bm
	*(*int32)(unsafe.Add(a, _consts[81])) = j
P:
	bs = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bs
	*(*int64)(unsafe.Add(a, uint32(d))) = bs
	m.G0 = i + 16
	bV = 0
	bW = *(*int32)(unsafe.Add(a, _consts[79]))
	ce = *(*float64)(unsafe.Add(a, _consts[80]))
	aw = bW<<3 + base.I32_trunc_sat_f64_u(ce)
	ax = 2147483647
	if uint32(aw) < uint32(ax) {
		goto U
	}
	ay = ax
V:
	az = c + ay
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(az))) = C
	bX = 0
	bY = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = bY + 1
	bo = *(*float64)(unsafe.Add(a, _consts[78]))
	T = bo
	G = base.I32_trunc_sat_f64_u(bo)
	goto b
c:
	bF = Fn10005(m, q)
	a = m.M
	aj = bF
	goto t
r:
	q = base.F64_convert_i32_s(E)
	goto s
v:
	ao = am
	goto w
h:
	bR = Fn10005(m, r)
	a = m.M
	at = bR
	goto S
Q:
	r = base.F64_convert_i32_s(F)
	goto R
U:
	ay = aw
	goto V
y:
	if H != 0 {
		goto W
	}
	s = float64(8192)
X:
	if base.F64_gt(s, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(s, float64(2.147483648e+09)) == 0 {
		goto j
	}
	aD = base.I32_trunc_sat_f64_s(s)
Y:
	n = aD
Z:
	if n < aC {
		n = n << 1
		goto Z
	}
	Fn8829(m, k, n)
	a = m.M
	cm = *(*int64)(unsafe.Add(a, uint32(k)+8))
	U = *(*float64)(unsafe.Add(a, uint32(k)))
	bp = *(*float64)(unsafe.Add(a, _consts[78]))
	if base.F64_eq(bp, float64(0)) != 0 {
		goto k
	}
	aE = l * 24
	if aE == 0 {
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, aF+base.I32_trunc_sat_f64_u(U), aF+base.I32_trunc_sat_f64_u(bp), aE)
k:
	*(*int64)(unsafe.Add(a, _consts[85])) = cm
	b4 = 0
	*(*float64)(unsafe.Add(a, _consts[78])) = U
	*(*int32)(unsafe.Add(a, _consts[84])) = n
	bq = U
	goto z
j:
	b3 = Fn10005(m, s)
	a = m.M
	aD = b3
	goto Y
W:
	s = base.F64_convert_i32_s(H)
	goto X
A:
	aI = aG
	goto B
F:
	aS = aQ
	goto G
H:
	aY = aW
	goto I
J:
	O = 2147483647
	goto K
f:
	ba = P + u
	bb = 2147483647
	if uint32(ba) < uint32(bb) {
		goto aa
	}
	bc = bb
ab:
	bd = t + bc
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(bd))) = a3
	w = f + 1
	goto g
N:
	a8 = a6
	goto O
aa:
	bc = ba
	goto ab
}
func Fn9279(m *base.Module, l0 int32) {
	a := m.M
	var R, S, g, l, i, d, x, T, U, V, W, X, Y, Z, y, s int32
	var e, n, z, o, aa, ab, ac, ad, ae, af, ag, A, t, b, j, ah int32
	var ai, aj, ak, al, am, an, B, C, h, D, ao, ap, aq, ar, as, at int32
	var au, E, u, c, p, F, q, av, aw, ax, ay, az, aA, aB, G, v int32
	var H, I, J, K, L, r, k, f, aC, aD, aE, aF, aG, aH, aI, N int32
	var O, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 float64
	var a1, a2, w float64
	var P, Q int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = R, U, X, ab, ae, ai, al, ap, as, aw, az, aD, aG, aJ
	R = 0
	S = m.G0
	g = S - 32
	m.G0 = g
	l = *(*int32)(unsafe.Add(a, _consts[86]))
	i = l + 1
	*(*int32)(unsafe.Add(a, _consts[86])) = i
	d = *(*int32)(unsafe.Add(a, _consts[87]))
	if d <= i {
		goto d
	}
	x = -1
	T = *(*int32)(unsafe.Add(a, _consts[87]))
	if T <= i {
		y = x
		goto e
	}
	aL = *(*float64)(unsafe.Add(a, _consts[88]))
	if base.F64_eq(aL, float64(0)) != 0 {
		goto m
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	aM = *(*float64)(unsafe.Add(a, _consts[89]))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(V+base.I32_trunc_sat_f64_u(aM)+i<<1)+4)))
	s = W
n:
	if uint32(s+-58) < 4294967286 {
		b = i
		j = x
		goto b
	}
	e = l + 2
	n = 0
	z = s
o:
	*(*int32)(unsafe.Add(a, _consts[86])) = e
	if n < 214748364 {
		goto p
	}
	o = n
q:
	if d == e {
		goto r
	}
	aa = *(*int32)(unsafe.Add(a, _consts[87]))
	if aa <= e {
		A = -1
		goto f
	}
	aO = *(*float64)(unsafe.Add(a, _consts[88]))
	if base.F64_eq(aO, float64(0)) != 0 {
		goto s
	}
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	aP = *(*float64)(unsafe.Add(a, _consts[89]))
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(ac+base.I32_trunc_sat_f64_u(aP)+e<<1)+4)))
	t = ad
t:
	if uint32(t+-58) < 4294967286 {
		goto u
	}
	e = e + 1
	n = o
	z = t
	goto o
v:
	P = 195
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = P
	Q = 4676346098233638912
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(g))) = Q
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = P
	Fn9243(m, r, g)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = w
	m.G0 = g + 32
	return
x:
	if d <= b {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, _consts[87]))
	if ah <= b {
		B = -1
		goto h
	}
	aR = *(*float64)(unsafe.Add(a, _consts[88]))
	if base.F64_eq(aR, float64(0)) != 0 {
		goto y
	}
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	aS = *(*float64)(unsafe.Add(a, _consts[89]))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(aj+base.I32_trunc_sat_f64_u(aS)+b<<1)+4)))
	C = ak
z:
	if C != 44 {
		goto g
	}
	h = b + 1
	*(*int32)(unsafe.Add(a, _consts[86])) = h
	D = -1
	if d <= h {
		r = b
		k = D
		f = h
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, _consts[87]))
	if ao <= h {
		E = -1
		goto i
	}
	aU = *(*float64)(unsafe.Add(a, _consts[88]))
	if base.F64_eq(aU, float64(0)) != 0 {
		goto A
	}
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	aV = *(*float64)(unsafe.Add(a, _consts[89]))
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(aq+base.I32_trunc_sat_f64_u(aV)+h<<1)+4)))
	u = ar
B:
	if uint32(u+-58) < 4294967286 {
		r = b
		k = D
		f = h
		goto a
	}
	c = b + 2
	p = 0
	F = u
C:
	*(*int32)(unsafe.Add(a, _consts[86])) = c
	if p < 214748364 {
		goto D
	}
	q = p
E:
	if d == c {
		goto F
	}
	av = *(*int32)(unsafe.Add(a, _consts[87]))
	if av <= c {
		G = -1
		goto j
	}
	aX = *(*float64)(unsafe.Add(a, _consts[88]))
	if base.F64_eq(aX, float64(0)) != 0 {
		goto G
	}
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	aY = *(*float64)(unsafe.Add(a, _consts[89]))
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(ax+base.I32_trunc_sat_f64_u(aY)+c<<1)+4)))
	v = ay
H:
	H = c + 1
	if uint32(v+-58) < 4294967286 {
		goto I
	}
	c = H
	p = q
	F = v
	goto C
d:
	*(*int32)(unsafe.Add(a, _consts[86])) = l
	w = float64(0)
	goto c
b:
	if -1 < j {
		goto x
	}
	goto d
e:
	s = y
	goto n
m:
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	aN = *(*float64)(unsafe.Add(a, _consts[89]))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y+base.I32_trunc_sat_f64_u(aN)+i)+4)))
	y = Z
	goto e
u:
	b = e + 0
	j = o
	goto b
r:
	b = d
	j = o
	goto b
p:
	o = n*10 + z + -48
	goto q
f:
	t = A
	goto t
s:
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	aQ = *(*float64)(unsafe.Add(a, _consts[89]))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af+base.I32_trunc_sat_f64_u(aQ)+e)+4)))
	A = ag
	goto f
a:
	if d <= f {
		goto J
	}
	aC = *(*int32)(unsafe.Add(a, _consts[87]))
	if aC <= f {
		N = -1
		goto k
	}
	a0 = *(*float64)(unsafe.Add(a, _consts[88]))
	if base.F64_eq(a0, float64(0)) != 0 {
		goto K
	}
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	a1 = *(*float64)(unsafe.Add(a, _consts[89]))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(aE+base.I32_trunc_sat_f64_u(a1)+f<<1)+4)))
	O = aF
L:
	if O == 125 {
		goto M
	}
J:
	*(*int32)(unsafe.Add(a, _consts[86])) = l
	w = float64(0)
	goto c
g:
	r = b
	k = j
	f = b
	goto a
h:
	C = B
	goto z
y:
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	aT = *(*float64)(unsafe.Add(a, _consts[89]))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am+base.I32_trunc_sat_f64_u(aT)+b)+4)))
	B = an
	goto h
i:
	u = E
	goto B
A:
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	aW = *(*float64)(unsafe.Add(a, _consts[89]))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at+base.I32_trunc_sat_f64_u(aW)+h)+4)))
	E = au
	goto i
l:
	K = -1
	if K < q {
		goto N
	}
	L = K
O:
	r = I
	k = L
	f = J
	goto a
I:
	I = H
	J = c + 0
	goto l
F:
	I = c
	J = d
	goto l
D:
	q = p*10 + F + -48
	goto E
j:
	v = G
	goto H
G:
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	aZ = *(*float64)(unsafe.Add(a, _consts[89]))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA+base.I32_trunc_sat_f64_u(aZ)+c)+4)))
	G = aB
	goto j
N:
	L = q
	goto O
M:
	*(*int32)(unsafe.Add(a, _consts[86])) = f + 1
	if k == -1 {
		goto P
	}
	if k < j {
		goto v
	}
P:
	aJ = 0
	*(*int32)(unsafe.Add(a, _consts[90])) = k
	*(*int32)(unsafe.Add(a, _consts[91])) = j
	w = float64(1)
	goto c
k:
	O = N
	goto L
K:
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[0]))
	a2 = *(*float64)(unsafe.Add(a, _consts[89]))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH+base.I32_trunc_sat_f64_u(a2)+f)+4)))
	N = aI
	goto k
w:
	return
}
func Fn9351(m *base.Module) int32 {
	b := m.M
	var v, a, e, w, x, y, c, d, f, g, h, z, A, B, C, D int32
	var E, F, i int32
	var j, k, l, n, o, G, p, q, r, s, H, I, t, u, J, K int64
	var L, N int64
	_ = C
	v = m.G0
	a = v - 272
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, _consts[92]))
	if e != 0 {
		i = e
		goto b
	}
	w = 0
	x = *(*int32)(unsafe.Add(b, _consts[0]))
	y = int32(*(*uint8)(unsafe.Add(b, _consts[93])))
	c = Fn10049(m, y, 7)
	b = m.M
	d = x + c
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = w
	*(*int64)(unsafe.Add(b, uint32(d))) = 281474976907264
	f = c + 16
	g = 2147483647
	if uint32(f) < uint32(g) {
		goto c
	}
	h = g
d:
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(b, _consts[92])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+256)) = base.F64_convert_i32_u(c)
	j = 4658604378607845376
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = j
	k = 4680802968616828928
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = k
	l = 7
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = l
	n = 195
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = n
	o = 6
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = o
	G = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = k
	Fn9338(m, a+208, a+128, a+112, a+96, 10)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	p = 4658639562979934208
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = p
	q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = q
	r = 4680803518372642816
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = r
	s = 6
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = s
	H = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = I
	Fn9338(m, a+208, a+80, a+64, a+48, 10)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = 4635329916471083008
	B = *(*int32)(unsafe.Add(b, _consts[94]))
	if B != 0 {
		goto e
	}
	C = Fn9350(m)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
e:
	t = 6
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = t
	u = 4680767784244740096
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = u
	J = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = N
	*(*int64)(unsafe.Add(b, uint32(a))) = u
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = t
	Fn9338(m, a+208, a+32, a+16, a, 10)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(b, _consts[92]))
	i = F
b:
	m.G0 = a + 272
	return i
c:
	h = f
	goto d
a:
	return 0
}
func Fn9422(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, b, h, q, i, r, s, t, u, v, w, x int32
	var y, z, A, B, c, g, j, k, d float64
	var e, C, D, E, F, f, l, G, n, o, H, I int64
	p = m.G0
	b = p - 128
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h == 1 {
		goto d
	}
	if h != 35 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	y = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = *(*int64)(unsafe.Add(a, uint32(q+base.I32_trunc_sat_f64_u(y))))
	if 18444492273895866367 < uint64(e) {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
b:
	C = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l1))) = D
d:
	z = *(*float64)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r != 0 {
		goto g
	}
	d = float64(10)
a:
	f = 1
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = f
	*(*float64)(unsafe.Add(a, uint32(l2))) = d
	l = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	u = Fn10148(m, b+48, b+32)
	a = m.M
	if u == -1 {
		goto h
	}
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	o = 4630263366890291200
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	v = Fn10148(m, b+16, b)
	a = m.M
	if v != 1 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
		*(*int64)(unsafe.Add(a, uint32(l0))) = 0
		Fn10138(m, l0, z, base.I32_trunc_sat_f64_s(d))
		a = m.M
		m.G0 = b + 128
		return
	}
h:
	Fn10017(m, 45, 648)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 584)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if e&4398046511104 != 0 {
		i = b + 112
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto b
g:
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if s != 1 {
		goto i
	}
	A = *(*float64)(unsafe.Add(a, uint32(l2)))
	c = A
j:
	g = float64(0)
	if base.F64_gt(c, g)|base.F64_lt(c, g) != 1 {
		d = g
		goto a
	}
	if base.F64_ne(base.F64_abs(c), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto k
	}
	d = c
	goto a
i:
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	Fn9062(m, b+112, b+64)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		B = *(*float64)(unsafe.Add(a, uint32(b)+112))
		c = B
		goto j
	}
c:
	return
k:
	j = float64(0)
	k = base.F64_trunc(c)
	if base.F64_eq(k, j) != 0 {
		d = j
		goto a
	}
	d = k
	goto a
}
func Fn9424(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, d, c, g, h, i, j int32
	var k float64
	var l, e, n, o int64
	f = m.G0
	b = f - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	k = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = d + base.I32_trunc_sat_f64_u(k)
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(g) <= uint32(l2) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(h) <= uint32(l2) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int64)(unsafe.Add(a, uint32(d+i+l2<<3)))
	if l == 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
b:
	m.G0 = b + 16
	return
a:
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	Fn9321(m, l0, b, l2)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto b
	}
	return
}
func Fn9636(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, b, i int32
	var j, c, o, p, q, r, k, h, l, d, s, t, u, v, n, g float64
	var w, x, y, e, f float64
	var B, C, z, D, E, F, G int64
	A = m.G0
	b = A - 80
	m.G0 = b
	j = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = base.F64_add(base.F64_floor(base.F64_div(j, float64(3.1556952e+10))), float64(1970))
	o = base.F64_mul(base.F64_add(base.F64_floor(base.F64_div(base.F64_add(c, float64(-1601)), float64(400))), base.F64_sub(base.F64_add(base.F64_mul(base.F64_add(c, float64(-1970)), float64(365)), base.F64_floor(base.F64_mul(base.F64_add(c, float64(-1969)), float64(0.25)))), base.F64_floor(base.F64_div(base.F64_add(c, float64(-1901)), float64(100))))), float64(8.64e+07))
	if base.F64_gt(o, j) == 0 {
		goto g
	}
	h = base.F64_add(c, float64(-1))
b:
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	i = b + 48
	z = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(i))) = z
	l = *(*float64)(unsafe.Add(a, uint32(b+32)))
	d = base.F64_add(base.F64_floor(base.F64_div(l, float64(3.1556952e+10))), float64(1970))
	s = base.F64_mul(base.F64_add(base.F64_floor(base.F64_div(base.F64_add(d, float64(-1601)), float64(400))), base.F64_sub(base.F64_add(base.F64_mul(base.F64_add(d, float64(-1970)), float64(365)), base.F64_floor(base.F64_mul(base.F64_add(d, float64(-1969)), float64(0.25)))), base.F64_floor(base.F64_div(base.F64_add(d, float64(-1901)), float64(100))))), float64(8.64e+07))
	if base.F64_gt(s, l) == 0 {
		goto h
	}
	g = base.F64_add(d, float64(-1))
c:
	w = float64(400)
	if base.F64_eq(base.F64_sub(g, base.F64_mul(base.F64_floor(base.F64_div(g, w)), w)), float64(0)) != 0 {
		goto i
	}
	x = float64(100)
	if base.F64_eq(base.F64_sub(g, base.F64_mul(base.F64_floor(base.F64_div(g, x)), x)), float64(0)) != 0 {
		goto d
	}
	if base.F64_ne(base.F64_add(g, base.F64_mul(base.F64_floor(base.F64_mul(g, float64(0.25))), float64(-4))), float64(0)) != 0 {
		goto d
	}
i:
	*(*int64)(unsafe.Add(a, uint32(i))) = 4607182418800017408
d:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 1
	y = base.F64_sub(base.F64_floor(base.F64_div(j, float64(8.64e+07))), base.F64_add(base.F64_floor(base.F64_div(base.F64_add(h, float64(-1601)), float64(400))), base.F64_sub(base.F64_add(base.F64_mul(base.F64_add(h, float64(-1970)), float64(365)), base.F64_floor(base.F64_mul(base.F64_add(h, float64(-1969)), float64(0.25)))), base.F64_floor(base.F64_div(base.F64_add(h, float64(-1901)), float64(100))))))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = y
	if base.F64_lt(y, float64(31)) == 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
k:
	m.G0 = b + 80
	return
g:
	p = float64(366)
	q = float64(400)
	if base.F64_eq(base.F64_sub(c, base.F64_mul(base.F64_floor(base.F64_div(c, q)), q)), float64(0)) != 0 {
		k = p
		goto e
	}
	r = float64(100)
	if base.F64_eq(base.F64_sub(c, base.F64_mul(base.F64_floor(base.F64_div(c, r)), r)), float64(0)) != 0 {
		goto l
	}
	if base.F64_eq(base.F64_add(c, base.F64_mul(base.F64_floor(base.F64_mul(c, float64(0.25))), float64(-4))), float64(0)) != 0 {
		k = p
		goto e
	}
l:
	k = float64(365)
e:
	if base.F64_le(base.F64_add(base.F64_mul(k, float64(8.64e+07)), o), j) == 0 {
		h = c
		goto b
	}
	h = base.F64_add(c, float64(1))
	goto b
h:
	t = float64(366)
	u = float64(400)
	if base.F64_eq(base.F64_sub(d, base.F64_mul(base.F64_floor(base.F64_div(d, u)), u)), float64(0)) != 0 {
		n = t
		goto f
	}
	v = float64(100)
	if base.F64_eq(base.F64_sub(d, base.F64_mul(base.F64_floor(base.F64_div(d, v)), v)), float64(0)) != 0 {
		goto m
	}
	if base.F64_eq(base.F64_add(d, base.F64_mul(base.F64_floor(base.F64_mul(d, float64(0.25))), float64(-4))), float64(0)) != 0 {
		n = t
		goto f
	}
m:
	n = float64(365)
f:
	if base.F64_le(base.F64_add(base.F64_mul(n, float64(8.64e+07)), s), l) == 0 {
		g = d
		goto c
	}
	g = base.F64_add(d, float64(1))
	goto c
j:
	D = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	e = *(*float64)(unsafe.Add(a, uint32(b+16)))
	if base.F64_lt(e, float64(31)) == 0 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
a:
	goto k
n:
	f = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_lt(e, base.F64_add(f, float64(59))) != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
		goto a
	}
	if base.F64_lt(e, base.F64_add(f, float64(90))) != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4611686018427387904
		goto a
	}
	if base.F64_lt(e, base.F64_add(f, float64(120))) != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4613937818241073152
		goto a
	}
	if base.F64_lt(e, base.F64_add(f, float64(151))) != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4616189618054758400
		goto a
	}
	if base.F64_lt(e, base.F64_add(f, float64(181))) != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4617315517961601024
		goto a
	}
	if base.F64_lt(e, base.F64_add(f, float64(212))) != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4618441417868443648
		goto a
	}
	if base.F64_lt(e, base.F64_add(f, float64(243))) != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4619567317775286272
		goto a
	}
	if base.F64_lt(e, base.F64_add(f, float64(273))) != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4620693217682128896
		goto a
	}
	if base.F64_lt(e, base.F64_add(f, float64(304))) != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4621256167635550208
		goto a
	}
	if base.F64_lt(e, base.F64_add(f, float64(334))) != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4621819117588971520
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4622382067542392832
	goto a
}
func Fn9642(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var z, a, A, B, C, e, h, D, E, F, G, H, i int32
	var I, J, j, k, l, n, o, p, q, f, K, L, N, O, P, Q int64
	var R, S, r, s, g, c int64
	var t, u, v, T, w, x, y, d float64
	z = m.G0
	a = z - 2208
	m.G0 = a
	if 33030144 <= uint32(a+144) {
		goto d
	}
	A = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(A-(a+144)) < 131073 {
		goto d
	}
	Fn8678(m, a+144)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	I = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = I
	J = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = J
	Fn9673(m, a+128, a+112)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = 1
	k = *(*int64)(unsafe.Add(b, uint32(a)+136))
	if k != j {
		goto g
	}
	t = *(*float64)(unsafe.Add(b, uint32(a)+128))
	if base.F64_eq(t, t) != 0 {
		goto b
	}
	g = j
e:
	c = g
	d = float64(0)
c:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
	*(*float64)(unsafe.Add(b, uint32(l0))) = d
	m.G0 = a + 2208
	return
a:
	return
b:
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = 0
	f = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = f
	K = *(*int64)(unsafe.Add(b, uint32(a)+136))
	if K != f {
		goto h
	}
	v = float64(0)
	T = *(*float64)(unsafe.Add(b, uint32(a)+128))
	if base.F64_le(T, v) == 0 {
		goto f
	}
	c = f
	d = v
	goto c
g:
	e = base.I32_wrap_i64(k)
	h = e & -129
	if h != 67 {
		goto i
	}
	if h == 67 {
		goto j
	}
i:
	l = 1
	u = float64(0)
	if e != e {
		c = l
		d = u
		goto c
	}
	if e != 4 {
		goto b
	}
	n = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = n
	o = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = n
	D = Fn10146(m, a+96, a+80)
	b = m.M
	if D == 0 {
		goto b
	}
	c = l
	d = u
	goto c
j:
	p = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = p
	E = Fn10130(m, a+64, a+48)
	b = m.M
	if E != 0 {
		goto b
	}
	g = 1
	goto e
f:
	Q = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a))) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = R
	Fn9075(m, a+2192, a)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = S
	r = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = r
	w = float64(9.007199254740991e+15)
	x = *(*float64)(unsafe.Add(b, uint32(a)+128))
	i = base.F64_gt(x, w)
	if i != 0 {
		goto k
	}
	y = x
l:
	if i != 0 {
		goto m
	}
	s = r
n:
	c = s
	d = y
	goto c
h:
	L = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = P
	F = Fn10149(m, a+32, a+16)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F < 1 {
		g = f
		goto e
	}
	goto f
k:
	y = w
	goto l
m:
	s = 1
	goto n
}
func Fn9678(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var o, a, p, q, r, s, f, t, u, v int32
	var w, g float64
	var d, h, x, y, c, z, A, i, e, j, k, l, n, B, C int64
	o = m.G0
	a = o - 2336
	m.G0 = a
	if 33030144 <= uint32(a+208) {
		goto c
	}
	p = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(p-(a+208)) < 131073 {
		goto c
	}
	Fn8678(m, a+208)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	r = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if r != 0 {
		goto d
	}
	w = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.I32_trunc_sat_f64_u(w) != 0 {
		goto d
	}
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = d
	h = 7
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = d
	*(*int64)(unsafe.Add(b, uint32(a))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = h
	x = *(*int64)(unsafe.Add(b, _consts[95]))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = x
	y = *(*int64)(unsafe.Add(b, _consts[96]))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = y
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
f:
	m.G0 = a + 2336
	return
a:
	return
e:
	i = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = i
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = e
	j = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = j
	k = 4697652194038513664
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = k
	l = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = e
	n = 4680777130093576192
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = e
	Fn9125(m, a+2320, a+160, a+144, a+128, a+112)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = C
	Fn10015(m, a+96)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	g = *(*float64)(unsafe.Add(b, uint32(l1)))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if f == 7 {
		goto g
	}
	if f != 0 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(g) == 0 {
		goto e
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	z = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = z
	A = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = A
	Fn8968(m, l0, a+80, a+64, a+48)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto f
g:
	if base.I32_trunc_sat_f64_u(g) == 0 {
		goto e
	}
	goto b
	goto b
}
func Fn9932(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var w, b, x, y, z int32
	var c, d, e float64
	var j, k, l, n, A, g, o, p, q, r, B, h, s, t, u, v int64
	var C, i, f, D, E, F, G int64
	w = m.G0
	b = w - 96
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if x != 33 {
		goto h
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
		goto i
	}
	l = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(l) {
		goto j
	}
	n = l
k:
	g = n
d:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	o = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	p = o + -1
	if 3 < uint64(p) {
		goto b
	}
	switch base.I32_wrap_i64(p) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto l
	}
	q = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(q) {
		goto m
	}
	r = q
n:
	h = r
e:
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	e = *(*float64)(unsafe.Add(a, uint32(l5)))
	s = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	t = s + -1
	if 3 < uint64(t) {
		goto c
	}
	switch base.I32_wrap_i64(t) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto o
	}
	u = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(u) {
		goto p
	}
	v = u
q:
	i = v
f:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	Fn9895(m, l0, b+32, b+16, b, 3, b+64)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto g
	}
	m.G0 = b + 96
	return
h:
	Fn10017(m, 42, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	g = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto d
i:
	if base.F64_ge(c, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto a
	}
r:
	A = Fn9997(m, c)
	a = m.M
	g = A
	goto d
j:
	n = 9221120237041090560
	goto k
b:
	h = o<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto e
l:
	if base.F64_ge(d, float64(0)) == 0 {
		goto s
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto b
	}
s:
	B = Fn9997(m, d)
	a = m.M
	h = B
	goto e
m:
	r = 9221120237041090560
	goto n
c:
	i = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto f
o:
	if base.F64_ge(e, float64(0)) == 0 {
		goto t
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto c
	}
t:
	C = Fn9997(m, e)
	a = m.M
	i = C
	goto f
p:
	v = 9221120237041090560
	goto q
g:
	return
}
func Fn10125(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aa, b, D, p, i, f, g, E, d, q, r, s, h, ab, ac, F int32
	var G, H, I, ad, J, j, t, e, ae, af, ag, ah, ai, aj, ak, c int32
	var al, K, k, u, L, N, v, O, am, P, an, w, x, Q, ao, R int32
	var l, n, o, S, y, T, z, ap, U, aq, A, B, V, ar, W, X int32
	var as, Y, Z, at, C, au int32
	var av, aw float64
	var ax, ay, az int64
	aa = m.G0
	b = aa - 16
	m.G0 = b
	av = *(*float64)(unsafe.Add(a, uint32(l1)))
	D = base.I32_trunc_sat_f64_u(av)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	aw = *(*float64)(unsafe.Add(a, uint32(l2)))
	p = base.I32_trunc_sat_f64_u(aw)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(i+p)))
	if f != 0 {
		goto d
	}
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = az
e:
	m.G0 = b + 16
	return
d:
	g = base.B2i32(ax == 67)
	E = i + D
	d = *(*int32)(unsafe.Add(a, uint32(E)))
	q = f + d
	r = *(*int32)(unsafe.Add(a, uint32(E)+4))
	s = i + r
	h = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(s)))
	if d != ab {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if uint32(ac) < uint32(q) {
		goto a
	}
	if uint32(h) < uint32(g) {
		goto a
	}
	n = i
	o = r
f:
	S = n + p + 4
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	y = n + o
	T = y + 12
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	ap = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if ap != g {
		goto g
	}
	U = f << (uint(g) % 32)
	if U == 0 {
		goto h
	}
	base.MemoryCopy(m, int32(int64(T)+int64(z<<(uint(g)%32))), S, U)
h:
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	X = aq
i:
	*(*int32)(unsafe.Add(a, uint32(X+o))) = z + f
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = as
	Y = 0
	Z = Fn10049(m, Y, 58)
	a = m.M
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	C = Z + at
	*(*int32)(unsafe.Add(a, uint32(C))) = q
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 58
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(Z)
	au = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = Y
	goto e
a:
	F = q << 1
	G = h | g
	H = F << (uint(G) % 32)
	I = int32(int64(H) + int64(int32(12)))
	if uint32(I) < 8193 {
		goto j
	}
	ad = Fn10019(m, I, 0)
	a = m.M
	c = ad
b:
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	K = al + c
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = F
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	u = c + k
	L = 12
	N = u + L
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	O = k + r + L
	am = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if am != h {
		goto k
	}
	P = d << (uint(h) % 32)
	if P == 0 {
		goto l
	}
	base.MemoryCopy(m, int32(int64(N)+int64(v<<(uint(h)%32))), O, P)
l:
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	l = an
c:
	*(*int32)(unsafe.Add(a, uint32(l+c))) = v + d
	n = l
	o = c
	goto f
j:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(H)+int64(int32(19))))>>3))+uint32(_consts[73]))))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1)+uint32(_consts[5]))))
	t = J * 12
	e = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[6])))
	ae = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[7])))
	if uint32(ae) <= uint32(e) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[6]))) = e + j
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[8]))
	ah = 254
	*(*uint8)(unsafe.Add(a, uint32(ag+int32(uint32(e)>>4)))) = uint8(ah)
	if j == af {
		c = e
		goto b
	}
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, aj+e, ai, j)
	c = e
	goto b
m:
	ak = Fn10019(m, j, 0)
	a = m.M
	c = ak
	goto b
k:
	if d == 0 {
		l = k
		goto c
	}
	w = N + v<<1
	x = O
	Q = d
n:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(ao)
	R = Q + -1
	if R != 0 {
		w = w + 2
		x = x + 1
		Q = R
		goto n
	}
	l = k
	goto c
g:
	A = T + z<<1
	B = S
	V = f
o:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(ar)
	W = V + -1
	if W != 0 {
		A = A + 2
		B = B + 1
		V = W
		goto o
	}
	X = n
	goto i
}
func Fn16433(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var d, a, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	a = d - 400
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = c
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	f = *(*int32)(unsafe.Add(b, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c
	h = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = h
	i = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = i
	j = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = j
	k = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = k
	l = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = l
	n = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = n
	o = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = p
	q = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = q
	r = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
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
	Fn7787(m, l0, f, a+224, a+208, a+192, a+176, a+160, a+144, a+128, a+112, a+96, a+80, a+64, a+48, a+32, a+16, a)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = a + 400
	return
}
