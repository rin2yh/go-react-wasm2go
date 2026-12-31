package p33

import (
	base "github.com/rin2yh/goreact/internal/engineserver/base"
	_ "github.com/rin2yh/goreact/internal/engineserver/p32"
	"math"
	"unsafe"
)

func Fn25(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, b, u, v, w, i, j, x, y, z, e, A, B, C, d, D int32
	var E int32
	var k, F, G, l, H, I, J, K, L, N, O, P, c, Q, R, f int64
	var S, T int64
	var U, n, o, V, g, p, q, r, s, h, W float64
	t = m.G0
	b = t - 2176
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(u-(b+112)) < 131073 {
		goto d
	}
	Fn390(m, b+112)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
d:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = G
	Fn1867(m, b+96, b+80, 82376, 1097040)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = 4647503709213818880
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = l
	H = *(*int64)(unsafe.Add(a, uint32(b)+104))
	if H != l {
		goto h
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+96))
	i = base.F64_gt(U, float64(500))
	if i == 0 {
		goto e
	}
	if i != 0 {
		goto i
	}
	n = float64(0)
j:
	g = n
	c = 2
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*float64)(unsafe.Add(a, uint32(l0))) = g
	if 1 < uint64(c+-1) {
		goto k
	}
	p = *(*float64)(unsafe.Add(a, uint32(l0)))
	q = float64(0)
	if base.F64_gt(p, q)|base.F64_lt(p, q) == 1 {
		goto g
	}
b:
	m.G0 = b + 2176
	return
a:
	return
e:
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	Fn1867(m, l0, b+32, 81128, 1097112)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	V = *(*float64)(unsafe.Add(a, uint32(l0)))
	g = V
	c = P
	goto f
h:
	I = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	j = Fn1862(m, b+64, b+48)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = base.B2i32(j == -1)
	if y == 0 {
		goto e
	}
	if j == -1 {
		goto l
	}
	o = float64(0)
m:
	g = o
	c = 2
	goto f
i:
	n = float64(1)
	goto j
l:
	o = float64(1)
	goto m
g:
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	Fn1867(m, b+2160, b, 82392, 1097184)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	E = *(*int32)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(base.B2i32(E == 7) & base.B2i32(base.I32_trunc_sat_f64_u(W) == 0))
	goto b
k:
	if c == 0 {
		goto b
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	e = b + 16
	f = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if f != 1 {
		goto n
	}
	r = *(*float64)(unsafe.Add(a, uint32(e)))
	s = float64(0)
	d = base.F64_gt(r, s) | base.F64_lt(r, s)
c:
	if d == 0 {
		goto b
	}
	goto g
n:
	h = *(*float64)(unsafe.Add(a, uint32(e)))
	if f&-129 == 67 {
		A = 0
		B = *(*int32)(unsafe.Add(a, _consts[1]))
		C = *(*int32)(unsafe.Add(a, uint32(B+base.I32_trunc_sat_f64_u(h))))
		d = base.B2i32(C != A)
		goto c
	}
	if f == 4 {
		d = base.F64_ne(h, float64(0))
		goto c
	}
	d = base.B2i32(base.I32_trunc_sat_f64_u(h) != 0)
	goto c
}
func Fn29(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, j, k, l, n, o, p, q, r int32
	var s, t, d, e, u, v, w, x, y, z, A, B, C, c, D, E int64
	var f int64
	var F, G, H float64
	g = m.G0
	b = g - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-(b+176)) < 131073 {
		goto b
	}
	Fn390(m, b+176)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	Fn1867(m, b+160, b+112, 83216, 1097904)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if k != 7 {
		goto c
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if base.I32_trunc_sat_f64_u(F) != 0 {
		goto c
	}
	d = 2
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	e = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	Fn281(m, b+160, l1, b+96, b+80)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	Fn1867(m, b+160, b+64, 83216, 1100856)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if o != 7 {
		goto d
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if base.I32_trunc_sat_f64_u(G) != 0 {
		goto d
	}
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	Fn283(m, b+160, l1, b+48)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
d:
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	Fn1867(m, b+160, b+32, 83784, 1103880)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	H = *(*float64)(unsafe.Add(a, uint32(b)+160))
	C = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = C
	*(*float64)(unsafe.Add(a, uint32(l2))) = H
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	Fn1170(m, b+160, b+16, b)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		f = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
		*(*int64)(unsafe.Add(a, uint32(l0))) = f
		m.G0 = b + 2224
		return
	}
a:
	return
}
func Fn33(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var s, b, t, u, v, c, w, h, i, j, e, x, f, g, y, z int32
	var A, B, C, D, d, E, F, G, H, I int32
	var J, K, L, N float64
	var k, O, P, Q, l, n, o, p, R, S, q, T, U, V, W, X int64
	var Y, r int64
	s = m.G0
	b = s - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(t-(b+192)) < 131073 {
		goto c
	}
	Fn390(m, b+192)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	c = v + l1
	J = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = J
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	O = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	Fn1867(m, b+160, b+80, 68192, 1067448)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Q
	h = b + 64
	i = 68256
	j = 7
	l = *(*int64)(unsafe.Add(a, uint32(h)+8))
	if l&-129 == 67 {
		goto d
	}
	d = 0
b:
	if d == 0 {
		goto e
	}
	n = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	L = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = L
	if n == 0 {
		goto f
	}
	o = 4679424730791411712
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = o
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = p
	R = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	Fn529(m, b+128, b+48, 68192, b+32, 1067520, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	N = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = N
	if q == 0 {
		goto g
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	W = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	Fn529(m, b+96, b+16, 68240, b, 1067592, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
e:
	G = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if G == 0 {
		goto h
	}
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Y
i:
	m.G0 = b + 2240
	return
a:
	return
g:
	Fn1758(m, 42, 67216)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn1758(m, 42, 67216)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	K = *(*float64)(unsafe.Add(a, uint32(h)))
	e = base.I32_trunc_sat_f64_u(K)
	if i == e {
		d = 1
		goto b
	}
	x = 0
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	g = f + e
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if y != j {
		goto j
	}
	if l == 195 {
		goto k
	}
	z = Fn1848(m, i, e, j)
	a = m.M
	d = z
	goto b
j:
	d = x
	goto b
k:
	A = *(*int32)(unsafe.Add(a, uint32(g+4)))
	B = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[2])))
	C = *(*int32)(unsafe.Add(a, uint32(g+7)))
	D = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[3])))
	d = base.B2i32(A == B) & base.B2i32(C == D)
	goto b
h:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	goto i
}
func Fn50(m *base.Module, l0 int32) {
	a := m.M
	var K, b, L, N, O, P, Q, r, s, k, h, R, S, T, U, i int32
	var V, W, j, t, u, v, w, c, X, Y, x, Z, aa, d, ab, g int32
	var l, y, n, ac, ad, ae, o, p, q, af, ag, z, A, ah int32
	var B, C, e, D, E, F, f, G, ai, aj, H, I, ak, J, al, am int64
	var an int64
	var ao, ap, aq float64
	K = m.G0
	b = K - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(L-(b+256)) < 131073 {
		goto b
	}
	Fn390(m, b+256)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	B = 4678110814396219392
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = B
	C = 6
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = C
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	D = 7
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	Fn988(m, b+240, b+112, b+96, b+80)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	E = 4678110814396219392
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = E
	F = 6
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = F
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f
	G = 7
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	ao = *(*float64)(unsafe.Add(a, uint32(b)+240))
	ai = *(*int64)(unsafe.Add(a, uint32(b)+248))
	Fn988(m, b+240, b+64, b+48, b+32)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+240))
	aj = *(*int64)(unsafe.Add(a, uint32(b)+248))
	Q = 3
	r = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[5]))))
	k = r * 12
	h = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[6])))
	R = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[7])))
	if uint32(R) <= uint32(h) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[6]))) = h + s
	S = *(*int32)(unsafe.Add(a, _consts[8]))
	T = 7
	*(*uint8)(unsafe.Add(a, uint32(S+int32(uint32(h)>>4)))) = uint8(T)
	i = h
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(i)
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[1]))
	j = W + i
	*(*uint16)(unsafe.Add(a, uint32(j)+2)) = uint16(Q)
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(V)
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = 65536
	t = i + 16
	u = 2147483647
	if uint32(t) < uint32(u) {
		goto e
	}
	v = u
f:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = v
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	aq = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = w + base.I32_trunc_sat_f64_u(aq)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(aj)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(ai)
	X = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(X)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = ao
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = ap
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	Y = 3
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(Y)
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[9])))
	if x != 0 {
		goto g
	}
	Z = 0
	aa = m.G0
	d = aa - 32
	m.G0 = d
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	g = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[10])))
	l = Fn1828(m, g, g)
	a = m.M
	y = g << 3
	if y == Z {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = *(*int32)(unsafe.Add(a, uint32(n+l)+4))
	base.MemoryCopy(m, n+ac, n+96864, y)
h:
	if g < 1 {
		goto i
	}
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	o = 96864
	p = ad
	q = ae
j:
	H = *(*int64)(unsafe.Add(a, uint32(q+o)))
	if H&-8796093022208 != -1618481116086272 {
		z = q
		goto k
	}
	af = Fn1837(m, base.I32_wrap_i64(H))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_convert_i32_u(af)
	I = 72
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = I
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = I
	ak = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = ak
	Fn1834(m, l, p, d)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	z = ag
k:
	A = p + 1
	if g != A {
		o = o + 8
		p = A
		q = z
		goto j
	}
i:
	m.G0 = d + 32
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(l)
	al = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	Fn721(m, b+240, b+16, 1058880, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
l:
	m.G0 = b + 2304
	return
a:
	return
c:
	U = Fn1760(m, s, 7)
	a = m.M
	i = U
	goto d
e:
	v = t
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(x)
	goto l
}
func Fn66(m *base.Module) {
	a := m.M
	var ac, b, w, x, n, e, ad, ae, af, ag, f, ah, y, ai, z, aj int32
	var A, ak, B, C, o, g, al, am, an, ao, h, ap, aq, i, D, E int32
	var F, G, ar, H, I, p, j, as, at, au, av, k, aw, ax, l, J int32
	var K, L, ay, az, q, aA, aB, c, aC, d, r, N, s, aD, aE, aF int32
	var t, u, v, aG, aH, O, P, aI, aJ, aK, Q, aL, R, aM, S, aN int32
	var aO, aP int32
	var aQ, aR, aS, T, U, aT, V, aU, aV, aW, W, X, Y, Z, aX, aY int64
	var aZ, a0, aa, ab, a1, a2, a3, a4 int64
	var a5, a6 float64
	_ = aK
	ac = m.G0
	b = ac - 224
	m.G0 = b
	w = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[5]))))
	n = w * 12
	e = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[6])))
	ad = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[7])))
	if uint32(ad) <= uint32(e) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[6]))) = e + x
	ae = *(*int32)(unsafe.Add(a, _consts[8]))
	af = 37
	*(*uint8)(unsafe.Add(a, uint32(ae+int32(uint32(e)>>4)))) = uint8(af)
	f = e
c:
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ah+f))) = 0
	y = 0
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	z = ai + f + y
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+16)) = uint8(y)
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aj+f)+4)) = 1
	A = b + 208
	ak = 2
	B = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[5]))))
	o = B * 12
	g = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[6])))
	al = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[7])))
	if uint32(al) <= uint32(g) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[6]))) = g + C
	am = *(*int32)(unsafe.Add(a, _consts[8]))
	an = 7
	*(*uint8)(unsafe.Add(a, uint32(am+int32(uint32(g)>>4)))) = uint8(an)
	h = g
e:
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(A))) = base.F64_convert_i32_u(h)
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	i = aq + h
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(ak)
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(ap)
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = 65536
	D = h + 16
	E = 2147483647
	if uint32(D) < uint32(E) {
		goto f
	}
	F = E
g:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = F
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aR
	G = b + 176
	ar = 2
	H = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(H<<1)+uint32(_consts[5]))))
	p = H * 12
	j = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[6])))
	as = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[7])))
	if uint32(as) <= uint32(j) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[6]))) = j + I
	at = *(*int32)(unsafe.Add(a, _consts[8]))
	au = 7
	*(*uint8)(unsafe.Add(a, uint32(at+int32(uint32(j)>>4)))) = uint8(au)
	k = j
i:
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(G))) = base.F64_convert_i32_u(k)
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[1]))
	l = ax + k
	*(*uint16)(unsafe.Add(a, uint32(l)+2)) = uint16(ar)
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(aw)
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = 65536
	J = k + 16
	K = 2147483647
	if uint32(J) < uint32(K) {
		goto j
	}
	L = K
k:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = L
	ay = 0
	az = *(*int32)(unsafe.Add(a, _consts[1]))
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+176))
	q = az + base.I32_trunc_sat_f64_u(a5)
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+192))
	*(*float64)(unsafe.Add(a, uint32(q)+24)) = a6
	aS = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*uint8)(unsafe.Add(a, uint32(q)+16)) = uint8(aS)
	aA = 1
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(aA)
	aB = m.G0
	c = aB - 32
	m.G0 = c
	aC = *(*int32)(unsafe.Add(a, _consts[1]))
	d = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[13])))
	r = Fn1828(m, d, d)
	a = m.M
	N = d << 3
	if N == ay {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	aD = *(*int32)(unsafe.Add(a, uint32(s+r)+4))
	base.MemoryCopy(m, s+aD, s+66648, N)
l:
	if d < 1 {
		goto m
	}
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[1]))
	t = 66648
	u = aE
	v = aF
n:
	T = *(*int64)(unsafe.Add(a, uint32(v+t)))
	if T&-8796093022208 != -1618481116086272 {
		O = v
		goto o
	}
	aG = Fn1837(m, base.I32_wrap_i64(T))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_convert_i32_u(aG)
	U = 72
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = U
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = U
	aT = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = aT
	Fn1834(m, r, u, c)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, _consts[1]))
	O = aH
o:
	P = u + 1
	if d != P {
		t = t + 8
		u = P
		v = O
		goto n
	}
m:
	m.G0 = c + 32
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(r)
	V = 72
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = V
	aU = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aW
	Fn721(m, b+144, b+96, 1052032, b+80)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, _consts[14])) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, _consts[15])) = X
	Y = 4679314229872820224
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Y
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = X
	Fn807(m, b+144, b+64, b+48, -1057653075)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = 8
	aX = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, _consts[16])) = aX
	Q = 0
	aY = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, _consts[17])) = aY
	aZ = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aZ
	a0 = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a0
	aL = *(*int32)(unsafe.Add(a, _consts[20]))
	R = Fn1738(m, Q, 6)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, _consts[1]))
	S = R + aM
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(S))) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(R)
	aN = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if aN != 0 {
		goto p
	}
	Fn1758(m, 42, 67216)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ag = Fn1760(m, x, 37)
	a = m.M
	f = ag
	goto c
d:
	ao = Fn1760(m, C, 7)
	a = m.M
	h = ao
	goto e
f:
	F = D
	goto g
h:
	av = Fn1760(m, I, 7)
	a = m.M
	k = av
	goto i
j:
	L = J
	goto k
a:
	return
p:
	aa = 4679316978651889664
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aa
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ab
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ab
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a4
	Fn810(m, b+144, b+32, b+16, b, -1855019378)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	m.G0 = b + 224
	return
}
func Fn76(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, b, G, H, I, l, n, o, j, g, J, K, L, f, h, p int32
	var N, q, O, k, r, s, P, Q, t, R, S, T int32
	var u, v, w, x, y, z, A, i, B, e, C, D, E, U, c, V int64
	var W, X, Y int64
	var d float64
	F = m.G0
	b = F - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+320)) < 131073 {
		goto c
	}
	Fn390(m, b+320)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	l = 72
	n = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[5]))))
	j = n * 12
	g = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[6])))
	J = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[7])))
	if uint32(J) <= uint32(g) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[6]))) = g + o
	K = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(K+int32(uint32(g)>>4)))) = uint8(l)
	f = g
g:
	h = I + f
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	u = 4647802776376573952
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = u
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = u
	p = b + 144
	d = *(*float64)(unsafe.Add(a, uint32(p)))
	w = *(*int64)(unsafe.Add(a, uint32(p)+8))
	x = w + -1
	if 3 < uint64(x) {
		goto b
	}
	switch base.I32_wrap_i64(x) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto h
	}
	y = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(y) {
		goto i
	}
	z = y
j:
	i = z
d:
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	t = Q + f
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	if i == 0 {
		goto k
	}
	B = i
l:
	*(*int64)(unsafe.Add(a, uint32(t+P)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	C = 4647802776376573952
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(f)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	U = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = U
	Fn75(m, b+304, b+128, b+112, b+96, b+80)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	V = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	Fn471(m, b+208, b+64, b+48, b+32, b+16)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	Fn1756(m, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
f:
	L = Fn1760(m, o, l)
	a = m.M
	f = L
	goto g
b:
	i = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto d
h:
	if base.F64_ge(d, float64(0)) == 0 {
		goto m
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto b
	}
m:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto e
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto e
	}
	s = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
n:
	i = base.I64_extend_i32_u(s) | -2212217395085312
	goto d
i:
	z = 9221120237041090560
	goto j
e:
	N = 0
	q = Fn1738(m, N, 4)
	a = m.M
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	k = q + O
	A = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(k))) = base.F64_lt(d, float64(0))
	if uint64(A) < 4294967296 {
		goto o
	}
	r = 2
p:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = r
	s = q
	goto n
o:
	r = 1
	goto p
k:
	B = -2243003720663040
	goto l
}
func Fn89(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var D, b, E, F, G, H, j, k, h, e, I, J, K, L, d, N int32
	var l, f, n, o, O, p, P, i, q, r, Q, R, s, S, T, U int32
	var V, W, X, Y int32
	var Z, aa, t, ab, u, v, ac, ad, ae, af, ag, ah, w, x, y, z int64
	var A, g, B, ai, aj, ak, al, am, an, C int64
	var c float64
	D = m.G0
	b = D - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(E-(b+160)) < 131073 {
		goto c
	}
	Fn390(m, b+160)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aa
	Fn1867(m, b+144, b+80, 92504, 1146648)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = t
	ab = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l3))) = ab
	if base.I32_wrap_i64(t) == 0 {
		goto f
	}
	u = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	v = 2
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	ac = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	Fn529(m, b+128, b+64, 92544, b+48, 1146720, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = af
	j = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[5]))))
	h = j * 12
	e = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[6])))
	I = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[7])))
	if uint32(I) <= uint32(e) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[6]))) = e + k
	J = *(*int32)(unsafe.Add(a, _consts[8]))
	K = 72
	*(*uint8)(unsafe.Add(a, uint32(J+int32(uint32(e)>>4)))) = uint8(K)
	d = e
h:
	N = 0
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	f = l + d
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 4
	n = d + 16
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	base.MemoryFill(m, l+n, int32(0), int32(32))
	ag = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	o = b + 32
	c = *(*float64)(unsafe.Add(a, uint32(o)))
	w = *(*int64)(unsafe.Add(a, uint32(o)+8))
	x = w + -1
	if 3 < uint64(x) {
		goto b
	}
	switch base.I32_wrap_i64(x) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto i
	}
	y = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(y) {
		goto j
	}
	z = y
k:
	g = z
d:
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	s = R + d
	*(*int32)(unsafe.Add(a, uint32(s))) = 1
	if g == 0 {
		goto l
	}
	B = g
m:
	*(*int64)(unsafe.Add(a, uint32(s+Q)+16)) = B
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(d+T))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(d)
	U = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if U == S {
		goto n
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = al
	Fn529(m, b+96, b+16, 92528, b, 1146792, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if W == 0 {
		goto o
	}
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = an
p:
	m.G0 = b + 2208
	return
a:
	return
n:
	Fn1758(m, 42, 67216)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn1758(m, 42, 67216)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	L = Fn1760(m, k, 72)
	a = m.M
	d = L
	goto h
b:
	g = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto d
i:
	if base.F64_ge(c, float64(0)) == 0 {
		goto q
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto b
	}
q:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto e
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto e
	}
	r = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
r:
	g = base.I64_extend_i32_u(r) | -2212217395085312
	goto d
j:
	z = 9221120237041090560
	goto k
e:
	O = 0
	p = Fn1738(m, O, 4)
	a = m.M
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	i = p + P
	A = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(i))) = base.F64_lt(c, float64(0))
	if uint64(A) < 4294967296 {
		goto s
	}
	q = 2
t:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = q
	r = p
	goto r
s:
	q = 1
	goto t
l:
	B = -2243003720663040
	goto m
o:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	goto p
}
func Fn92(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var K, b, L, N, l, n, o, p, q, j, g, O, P, Q, f, h int32
	var r, R, s, S, k, t, u, T, U, v, V, W, X int32
	var w, x, y, z, A, B, C, D, E, i, F, e, G, H, I, Y int64
	var c, Z, aa, ab, ac int64
	var J, d float64
	K = m.G0
	b = K - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(L-(b+320)) < 131073 {
		goto c
	}
	Fn390(m, b+320)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
c:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = w
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	n = l + l1
	J = *(*float64)(unsafe.Add(a, uint32(n)+1176))
	x = int64(*(*uint8)(unsafe.Add(a, uint32(n)+1184)))
	if x != 7 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(J) != 0 {
		goto d
	}
	o = 72
	p = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[5]))))
	j = p * 12
	g = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[6])))
	O = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[7])))
	if uint32(O) <= uint32(g) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[6]))) = g + q
	P = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(P+int32(uint32(g)>>4)))) = uint8(o)
	f = g
h:
	h = l + f
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	y = 4644354707911868416
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = y
	z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = y
	r = b + 144
	d = *(*float64)(unsafe.Add(a, uint32(r)))
	A = *(*int64)(unsafe.Add(a, uint32(r)+8))
	B = A + -1
	if 3 < uint64(B) {
		goto b
	}
	switch base.I32_wrap_i64(B) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto i
	}
	C = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(C) {
		goto j
	}
	D = C
k:
	i = D
e:
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	v = U + f
	*(*int32)(unsafe.Add(a, uint32(v))) = 1
	if i == 0 {
		goto l
	}
	F = i
m:
	*(*int64)(unsafe.Add(a, uint32(v+T)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	G = 4644354707911868416
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(f)
	I = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = I
	Y = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Fn214(m, b+304, b+128, b+112, b+96, b+80)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	Z = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	Fn471(m, b+208, b+64, b+48, b+32, b+16)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	Fn1756(m, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*float64)(unsafe.Add(a, uint32(l0))) = J
	m.G0 = b + 2368
	return
g:
	Q = Fn1760(m, q, o)
	a = m.M
	f = Q
	goto h
b:
	i = A<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto e
i:
	if base.F64_ge(d, float64(0)) == 0 {
		goto n
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto b
	}
n:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto f
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto f
	}
	u = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
o:
	i = base.I64_extend_i32_u(u) | -2212217395085312
	goto e
j:
	D = 9221120237041090560
	goto k
f:
	R = 0
	s = Fn1738(m, R, 4)
	a = m.M
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	k = s + S
	E = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(k))) = base.F64_lt(d, float64(0))
	if uint64(E) < 4294967296 {
		goto p
	}
	t = 2
q:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = t
	u = s
	goto o
p:
	t = 1
	goto q
l:
	F = -2243003720663040
	goto m
}
func Fn110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var u, b, v, w, f, x, y, z, c, A, i, B, C, j, D, E int32
	var d, k, F, G, g, l, H, n, I, o, p, e, J, K, L, N int64
	var O, P int64
	var q, r, s, t, h, Q, R float64
	u = m.G0
	b = u - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(v-(b+192)) < 131073 {
		goto c
	}
	Fn390(m, b+192)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	k = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(k+-1) {
		goto f
	}
	q = *(*float64)(unsafe.Add(a, uint32(l5)))
	r = float64(0)
	if base.F64_gt(q, r)|base.F64_lt(q, r) == 1 {
		goto d
	}
e:
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	j = C + l1
	R = *(*float64)(unsafe.Add(a, uint32(j)+216))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = R
	n = int64(*(*uint8)(unsafe.Add(a, uint32(j)+224)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	I = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = I
	Fn1867(m, b+144, b+80, 100040, 1252992)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
g:
	o = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	P = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	Fn1696(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		m.G0 = b + 2240
		return
	}
a:
	return
d:
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	i = A + l1
	Q = *(*float64)(unsafe.Add(a, uint32(i)+216))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = Q
	l = int64(*(*uint8)(unsafe.Add(a, uint32(i)+224)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	H = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	Fn1867(m, b+144, b+96, 100104, 1252920)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto g
f:
	if k == 0 {
		goto e
	}
	F = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = G
	f = b + 112
	g = *(*int64)(unsafe.Add(a, uint32(f)+8))
	if g != 1 {
		goto h
	}
	s = *(*float64)(unsafe.Add(a, uint32(f)))
	t = float64(0)
	c = base.F64_gt(s, t) | base.F64_lt(s, t)
b:
	if c == 0 {
		goto e
	}
	goto d
h:
	h = *(*float64)(unsafe.Add(a, uint32(f)))
	if g&-129 == 67 {
		x = 0
		y = *(*int32)(unsafe.Add(a, _consts[1]))
		z = *(*int32)(unsafe.Add(a, uint32(y+base.I32_trunc_sat_f64_u(h))))
		c = base.B2i32(z != x)
		goto b
	}
	if g == 4 {
		c = base.F64_ne(h, float64(0))
		goto b
	}
	c = base.B2i32(base.I32_trunc_sat_f64_u(h) != 0)
	goto b
}
func Fn124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var H, b, I, J, K, L, l, n, o, j, g, N, O, P, f, h int32
	var p, Q, q, R, k, r, s, S, T, t, U, V, W int32
	var u, X, Y, Z, v, w, x, y, z, A, B, C, i, D, e, E int64
	var F, G, aa, c, ab, ac, ad, ae int64
	var d float64
	H = m.G0
	b = H - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(I-(b+320)) < 131073 {
		goto c
	}
	Fn390(m, b+320)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
c:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = u
	X = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if X&4294967167 != 67 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if K == 0 {
		goto g
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
h:
	m.G0 = b + 2368
	return
a:
	return
f:
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	l = 72
	n = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[5]))))
	j = n * 12
	g = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[6])))
	N = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[7])))
	if uint32(N) <= uint32(g) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[6]))) = g + o
	O = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(O+int32(uint32(g)>>4)))) = uint8(l)
	f = g
j:
	h = L + f
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	w = 4647151865492930560
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = w
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = w
	p = b + 144
	d = *(*float64)(unsafe.Add(a, uint32(p)))
	y = *(*int64)(unsafe.Add(a, uint32(p)+8))
	z = y + -1
	if 3 < uint64(z) {
		goto b
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	A = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(A) {
		goto l
	}
	B = A
m:
	i = B
d:
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	t = T + f
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	if i == 0 {
		goto n
	}
	D = i
o:
	*(*int64)(unsafe.Add(a, uint32(t+S)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	E = 4647151865492930560
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(f)
	G = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	aa = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	Fn214(m, b+304, b+128, b+112, b+96, b+80)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	ab = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ac
	Fn471(m, b+208, b+64, b+48, b+32, b+16)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	Fn1756(m, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	goto h
i:
	P = Fn1760(m, o, l)
	a = m.M
	f = P
	goto j
b:
	i = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto d
k:
	if base.F64_ge(d, float64(0)) == 0 {
		goto p
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto b
	}
p:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto e
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto e
	}
	s = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
q:
	i = base.I64_extend_i32_u(s) | -2212217395085312
	goto d
l:
	B = 9221120237041090560
	goto m
e:
	Q = 0
	q = Fn1738(m, Q, 4)
	a = m.M
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	k = q + R
	C = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(k))) = base.F64_lt(d, float64(0))
	if uint64(C) < 4294967296 {
		goto r
	}
	r = 2
s:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = r
	s = q
	goto q
r:
	r = 1
	goto s
n:
	D = -2243003720663040
	goto o
}
func Fn126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, b, i, j, k, l, f, n, o, c, d, e int32
	var p, q, r, s, t, u, v, w, x, y, z int64
	var A, g, B float64
	h = m.G0
	b = h - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+64)) < 131073 {
		goto a
	}
	Fn390(m, b+64)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	p = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	Fn1867(m, b+48, b+32, 82576, 1129080)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	if r != 1 {
		goto d
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+48))
	if base.F64_eq(A, float64(2)) != 0 {
		g = float64(0)
		goto e
	}
d:
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	f = l + l1
	n = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+512)) = uint8(n)
	*(*int64)(unsafe.Add(a, uint32(f)+504)) = 4607182418800017408
	g = float64(1)
e:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = g
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto f
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+48))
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
	B = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(B) != 0) != 0 {
		e = c
		goto g
	}
c:
	e = b
g:
	w = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
h:
	m.G0 = b + 2112
	return
b:
	return
f:
	y = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	goto h
}
func Fn153(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var v, b, w, x, y, l, z, f, A, B, C, d, D, g, h, i int32
	var E, F int32
	var G, n, o, p, q, j, H float64
	var e, r, I, J, K, s, L, N, k, O, P, Q, R, S, T, U int64
	var V, c, t, u, W, X int64
	v = m.G0
	b = v - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(w-(b+304)) < 131073 {
		goto c
	}
	Fn390(m, b+304)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	l = y + l1
	G = *(*float64)(unsafe.Add(a, uint32(l)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = G
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	r = int64(*(*uint8)(unsafe.Add(a, uint32(l)+176)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	I = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = K
	Fn1159(m, b+272, b+160, b+144, b+128)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if 1 < uint64(s+-1) {
		goto g
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+272))
	o = float64(0)
	if base.F64_gt(n, o)|base.F64_lt(n, o) == 1 {
		goto d
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	t = 4679441773221642240
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = t
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	Fn471(m, b+240, b+64, b+48, b+32, b+16)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b))) = X
	Fn1756(m, b)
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
d:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if D == 0 {
		goto h
	}
	O = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	g = b + 96
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if h < 6 {
		goto f
	}
	if h&2147483519 == 67 {
		goto f
	}
	H = *(*float64)(unsafe.Add(a, uint32(g)))
	if base.B2i32(h != 7)|base.B2i32(base.I32_trunc_sat_f64_u(H) != 0) != 0 {
		i = g
		goto i
	}
f:
	i = b + 80
i:
	S = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
j:
	m.G0 = b + 2352
	return
g:
	if s == 0 {
		goto e
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N
	f = b + 112
	k = *(*int64)(unsafe.Add(a, uint32(f)+8))
	if k != 1 {
		goto k
	}
	p = *(*float64)(unsafe.Add(a, uint32(f)))
	q = float64(0)
	d = base.F64_gt(p, q) | base.F64_lt(p, q)
b:
	if d == 0 {
		goto e
	}
	goto d
k:
	j = *(*float64)(unsafe.Add(a, uint32(f)))
	if k&-129 == 67 {
		A = 0
		B = *(*int32)(unsafe.Add(a, _consts[1]))
		C = *(*int32)(unsafe.Add(a, uint32(B+base.I32_trunc_sat_f64_u(j))))
		d = base.B2i32(C != A)
		goto b
	}
	if k == 4 {
		d = base.F64_ne(j, float64(0))
		goto b
	}
	d = base.B2i32(base.I32_trunc_sat_f64_u(j) != 0)
	goto b
h:
	U = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
	goto j
}
func Fn166(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var i, b, j, k, l, n, o, p, q, r, s, t, d, u, v, w int32
	var x, y, e, z, A, B, C, D, E, F, G, f, c, H, I, J int64
	var K, L, N, g int64
	var O, h float64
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
	Fn390(m, b+240)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	x = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	Fn1867(m, b+208, b+128, 67256, 1156368)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	O = *(*float64)(unsafe.Add(a, uint32(b)+208))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = O
	z = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	Fn1867(m, b+208, b+112, 94016, 1156440)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if base.I32_wrap_i64(e) == 0 {
		goto c
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	Fn529(m, b+192, b+96, 69208, b+80, 1156512, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	Fn1867(m, b+192, b+64, 94000, 1156584)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+192))
	f = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = f
	*(*float64)(unsafe.Add(a, uint32(l5))) = h
	if base.I32_wrap_i64(f) != 7 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(h) == 0 {
		goto e
	}
d:
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[20]))
	s = Fn1738(m, q, 6)
	a = m.M
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	d = s + t
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(d))) = r + 177
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	H = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	Fn166(m, b+144, b+48, l2, b+32, b+16, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
e:
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v == 0 {
		goto f
	}
	L = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
g:
	m.G0 = b + 2288
	return
a:
	return
c:
	Fn1758(m, 42, 67216)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	goto g
}
func Fn167(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var j, b, k, l, n, o, p, q, r, d, s, t, u, v, w, x int32
	var e, y, z, f, c, A, B, C, D, E, F, g, G, H, I, J int64
	var K, L, N, O, h int64
	var i, P float64
	j = m.G0
	b = j - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+256)) < 131073 {
		goto b
	}
	Fn390(m, b+256)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	y = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	Fn1867(m, b+224, b+128, 94000, 1156080)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	i = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = i
	if base.I32_wrap_i64(f) != 7 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(i) == 0 {
		goto d
	}
c:
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[20]))
	q = Fn1738(m, o, 6)
	a = m.M
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	d = q + r
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(d))) = p + 178
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	A = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	Fn167(m, b+208, b+112, l2, b+96, b+80, b+64)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	E = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	Fn1867(m, b+144, b+48, 67256, 1156152)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	P = *(*float64)(unsafe.Add(a, uint32(b)+144))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = P
	G = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	Fn1867(m, b+192, b+32, 4392, 1156224)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if base.I32_wrap_i64(g) == 0 {
		goto e
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	Fn529(m, b+144, b+16, 69208, b, 1156296, 1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w == 0 {
		goto f
	}
	N = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
g:
	m.G0 = b + 2304
	return
a:
	return
e:
	Fn1758(m, 42, 67216)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	goto g
}
func Fn177(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, b, s, t, u, c, d, v, w, x, i, y, j, k, z, A int32
	var B, e, f, g int32
	var l, n, C, D float64
	var h, E, F, G, H, I, J, K, L, o, N, O, p, q, P, Q int64
	var R, S int64
	r = m.G0
	b = r - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+144)) < 131073 {
		goto c
	}
	Fn390(m, b+144)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
c:
	l = *(*float64)(unsafe.Add(a, uint32(l4)))
	h = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if base.I32_wrap_i64(h) != 7 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(l) == 0 {
		goto a
	}
f:
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	c = u + l1
	n = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = n
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = base.I64_extend_i32_u(d)
	if d&127 != 67 {
		goto g
	}
	if h&4294967167 != 67 {
		goto b
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	Fn1843(m, b+112, b+48, b+32)
	a = m.M
h:
	C = *(*float64)(unsafe.Add(a, uint32(b)+112))
	o = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(o)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = C
	if uint32(base.I32_wrap_i64(o)) < 3 {
		goto a
	}
	x = 0
	i = *(*int32)(unsafe.Add(a, _consts[22]))
	if i == x {
		goto a
	}
	if uint32(l1) < uint32(i) {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, _consts[24]))
	j = int32(uint32(l1) >> 5)
	k = y + j&134217472 + j&224
	N = *(*int64)(unsafe.Add(a, uint32(k)))
	O = *(*int64)(unsafe.Add(a, uint32(k)+16))
	if N&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(O^-1) == 0 {
		goto a
	}
i:
	z = *(*int32)(unsafe.Add(a, _consts[23]))
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(z+int32(uint32(l1)>>9)))) = uint8(A)
a:
	B = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if B == 0 {
		goto j
	}
	p = 2
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p
	q = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	P = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Q
	e = b + 16
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f < 6 {
		goto e
	}
	if f&2147483519 == 67 {
		goto e
	}
	D = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(D) != 0) != 0 {
		g = e
		goto k
	}
e:
	g = b
k:
	R = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	S = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
l:
	m.G0 = b + 2192
	return
d:
	return
b:
	I = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	Fn845(m, b+112, b+80, b+64)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	goto h
g:
	if d != 1 {
		goto b
	}
	if h != 1 {
		goto b
	}
	v = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = base.F64_add(n, l)
	goto a
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto l
}
func Fn188(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var J, b, K, L, l, c, n, d, N, O, P, Q, R, S, T, U int32
	var V, W, X, Y, Z, aa, ab, ac, o, p, ad, ae, af, q, ag, r int32
	var s, ah, ai, t, u, v, h, f, aj, ak, al, am, e, an, w, g int32
	var x, y, ao, z, ap, A, B, aq, ar, as, i, at int32
	var C, D, E, F, G, au, av, H, aw, ax, ay, az, I, aA, aB, aC int64
	var aD, aE int64
	var j, aF, k, aG, aH, aI float64
	J = m.G0
	b = J - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(K-(b+144)) < 131073 {
		goto a
	}
	Fn390(m, b+144)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
a:
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	c = l + l1
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1440)))
	C = base.I64_extend_i32_u(n)
	D = C & 255
	j = *(*float64)(unsafe.Add(a, uint32(c)+1432))
	if C&127 != 67 {
		p = n
		E = D
		k = j
		goto g
	}
	d = base.I32_trunc_sat_f64_u(j)
	N = *(*int32)(unsafe.Add(a, _consts[25]))
	if N != d {
		goto h
	}
	O = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = O
h:
	P = *(*int32)(unsafe.Add(a, _consts[27]))
	if P != d {
		goto i
	}
	Q = 0
	*(*int32)(unsafe.Add(a, _consts[28])) = Q
i:
	R = *(*int32)(unsafe.Add(a, _consts[29]))
	if R != d {
		goto j
	}
	S = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = S
j:
	T = *(*int32)(unsafe.Add(a, _consts[31]))
	if T != d {
		goto k
	}
	U = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = U
k:
	V = *(*int32)(unsafe.Add(a, _consts[33]))
	if V != d {
		goto l
	}
	W = 0
	*(*int32)(unsafe.Add(a, _consts[34])) = W
l:
	X = *(*int32)(unsafe.Add(a, _consts[35]))
	if X != d {
		goto m
	}
	Y = 0
	*(*int32)(unsafe.Add(a, _consts[36])) = Y
m:
	Z = *(*int32)(unsafe.Add(a, _consts[37]))
	if Z != d {
		goto n
	}
	aa = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = aa
n:
	ab = *(*int32)(unsafe.Add(a, _consts[39]))
	if ab != d {
		goto o
	}
	ac = 0
	*(*int32)(unsafe.Add(a, _consts[40])) = ac
o:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1440)))
	aF = *(*float64)(unsafe.Add(a, uint32(c)+1432))
	p = o
	E = base.I64_extend_i32_u(o) & 255
	k = aF
g:
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = k
	if p&255 != 1 {
		goto p
	}
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1440)) = uint8(ad)
	*(*float64)(unsafe.Add(a, uint32(c)+1432)) = base.F64_add(k, float64(1))
c:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1264)))
	if t != 7 {
		i = t
		goto d
	}
	aH = *(*float64)(unsafe.Add(a, uint32(c)+1256))
	if base.I32_trunc_sat_f64_u(aH) != 0 {
		i = 7
		goto d
	}
	u = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[5]))))
	h = u * 12
	f = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[6])))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[7])))
	if uint32(aj) <= uint32(f) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[6]))) = f + v
	ak = *(*int32)(unsafe.Add(a, _consts[8]))
	al = 72
	*(*uint8)(unsafe.Add(a, uint32(ak+int32(uint32(f)>>4)))) = uint8(al)
	e = f
r:
	an = 0
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	g = w + e
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 4
	x = e + 16
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	base.MemoryFill(m, w+x, int32(0), int32(32))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(l+e))) = y
	*(*float64)(unsafe.Add(a, uint32(c)+1256)) = base.F64_convert_i32_u(e)
	ao = 72
	*(*uint8)(unsafe.Add(a, uint32(c)+1264)) = uint8(ao)
	z = *(*int32)(unsafe.Add(a, _consts[22]))
	if z == y {
		goto e
	}
	if uint32(l1) < uint32(z) {
		goto s
	}
	ap = *(*int32)(unsafe.Add(a, _consts[24]))
	A = int32(uint32(l1) >> 5)
	B = ap + A&134217472 + A&224
	ay = *(*int64)(unsafe.Add(a, uint32(B)))
	az = *(*int64)(unsafe.Add(a, uint32(B)+16))
	if ay&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(az^-1) == 0 {
		goto e
	}
s:
	aq = *(*int32)(unsafe.Add(a, _consts[23]))
	ar = 1
	*(*uint8)(unsafe.Add(a, uint32(aq+int32(uint32(l1)>>9)))) = uint8(ar)
e:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1264)))
	i = as
d:
	aI = *(*float64)(unsafe.Add(a, uint32(c)+1256))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = aI
	I = base.I64_extend_i32_u(i) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	aA = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	aD = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aB
	Fn314(m, l0, l1, b+32, b+16, b)
	a = m.M
	at = m.ExcPending
	if at == 0 {
		m.G0 = b + 2192
		return
	}
b:
	return
p:
	F = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	G = 1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	au = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	Fn845(m, b+96, b+64, b+48)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	aG = *(*float64)(unsafe.Add(a, uint32(b)+96))
	H = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*uint8)(unsafe.Add(a, uint32(c)+1440)) = uint8(H)
	*(*float64)(unsafe.Add(a, uint32(c)+1432)) = aG
	if uint32(base.I32_wrap_i64(H)) < 3 {
		goto c
	}
	af = 0
	q = *(*int32)(unsafe.Add(a, _consts[22]))
	if q == af {
		goto f
	}
	if uint32(l1) < uint32(q) {
		goto t
	}
	ag = *(*int32)(unsafe.Add(a, _consts[24]))
	r = int32(uint32(l1) >> 5)
	s = ag + r&134217472 + r&224
	aw = *(*int64)(unsafe.Add(a, uint32(s)))
	ax = *(*int64)(unsafe.Add(a, uint32(s)+16))
	if aw&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(ax^-1) == 0 {
		goto f
	}
t:
	ah = *(*int32)(unsafe.Add(a, _consts[23]))
	ai = 1
	*(*uint8)(unsafe.Add(a, uint32(ah+int32(uint32(l1)>>9)))) = uint8(ai)
f:
	goto c
q:
	am = Fn1760(m, v, 72)
	a = m.M
	e = am
	goto r
}
func Fn191(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ae, c, af, ag, ah, e, C, D, t, j, ai, aj, ak, al, f, am int32
	var E, k, F, G, H, I, u, l, an, ao, ap, aq, g, ar, J, n int32
	var K, L, N, O, v, o, as, at, au, av, h, aw, P, p, Q, ax int32
	var R, S, w, q, ay, az, aA, aB, r, aC, aD, s, T, U, V, b int32
	var aE, aF, aG, aH, aI, W, aJ, aK, d, aL, i, x, X, y, aM, aN int32
	var aO, z, A, B, aP, aQ, Y, Z, aR int32
	var aS, aT, aU, aV, aW, aa, ab, ac, aX, ad, aY, aZ, a0 int64
	var a1, a2, a3, a4, a5, a6 float64
	ae = m.G0
	c = ae - 2112
	m.G0 = c
	if 33030144 <= uint32(c+64) {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(af-(c+64)) < 131073 {
		goto a
	}
	Fn390(m, c+64)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
a:
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	ah = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	C = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[5]))))
	t = C * 12
	j = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[6])))
	ai = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[7])))
	if uint32(ai) <= uint32(j) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[6]))) = j + D
	aj = *(*int32)(unsafe.Add(a, _consts[8]))
	ak = 72
	*(*uint8)(unsafe.Add(a, uint32(aj+int32(uint32(j)>>4)))) = uint8(ak)
	f = j
d:
	am = 0
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	k = E + f
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 4
	F = f + 16
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(k))) = ah
	base.MemoryFill(m, E+F, int32(0), int32(32))
	G = 0
	*(*int32)(unsafe.Add(a, uint32(e+f))) = G
	H = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(H<<1)+uint32(_consts[5]))))
	u = H * 12
	l = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[6])))
	an = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[7])))
	if uint32(an) <= uint32(l) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[6]))) = l + I
	ao = *(*int32)(unsafe.Add(a, _consts[8]))
	ap = 72
	*(*uint8)(unsafe.Add(a, uint32(ao+int32(uint32(l)>>4)))) = uint8(ap)
	g = l
f:
	ar = 0
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	n = J + g
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 4
	K = g + 16
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(n))) = G
	base.MemoryFill(m, J+K, int32(0), int32(32))
	L = 0
	*(*int32)(unsafe.Add(a, uint32(e+g))) = L
	N = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1)+uint32(_consts[5]))))
	v = N * 12
	o = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[6])))
	as = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[7])))
	if uint32(as) <= uint32(o) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[6]))) = o + O
	at = *(*int32)(unsafe.Add(a, _consts[8]))
	au = 72
	*(*uint8)(unsafe.Add(a, uint32(at+int32(uint32(o)>>4)))) = uint8(au)
	h = o
h:
	aw = 0
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	p = P + h
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 4
	Q = h + 16
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(p))) = L
	base.MemoryFill(m, P+Q, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(e+h))) = 0
	aT = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	a2 = *(*float64)(unsafe.Add(a, uint32(l6)))
	aU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	a3 = *(*float64)(unsafe.Add(a, uint32(l5)))
	aW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	a4 = *(*float64)(unsafe.Add(a, uint32(l3)))
	a5 = *(*float64)(unsafe.Add(a, uint32(l4)))
	ax = 16
	R = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[5]))))
	w = R * 12
	q = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[6])))
	ay = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[7])))
	if uint32(ay) <= uint32(q) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[6]))) = q + S
	az = *(*int32)(unsafe.Add(a, _consts[8]))
	aA = 7
	*(*uint8)(unsafe.Add(a, uint32(az+int32(uint32(q)>>4)))) = uint8(aA)
	r = q
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(r)
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[1]))
	s = aD + r
	*(*uint16)(unsafe.Add(a, uint32(s)+2)) = uint16(ax)
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(aC)
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = 65536
	T = r + 16
	U = 2147483647
	if uint32(T) < uint32(U) {
		goto k
	}
	V = U
l:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = V
	a6 = *(*float64)(unsafe.Add(a, uint32(l0)))
	b = e + base.I32_trunc_sat_f64_u(a6)
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	aE = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(aE)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = -4616189618054758400
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = a1
	aF = 258
	*(*uint16)(unsafe.Add(a, uint32(b)+17)) = uint16(aF)
	*(*float64)(unsafe.Add(a, uint32(b)+56)) = base.F64_convert_i32_u(f)
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(aS)
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(g)
	aG = 72
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(aG)
	*(*float64)(unsafe.Add(a, uint32(b)+72)) = base.F64_convert_i32_u(h)
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = a5
	aH = 18504
	*(*uint16)(unsafe.Add(a, uint32(b)+21)) = uint16(aH)
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = a4
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(aW)
	*(*float64)(unsafe.Add(a, uint32(b)+104)) = a3
	*(*uint8)(unsafe.Add(a, uint32(b)+88)) = uint8(aV)
	*(*uint8)(unsafe.Add(a, uint32(b)+89)) = uint8(aU)
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = a2
	*(*uint8)(unsafe.Add(a, uint32(b)+90)) = uint8(aT)
	aI = 11
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(aI)
	W = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[42])))
	if W != 0 {
		goto m
	}
	aJ = 0
	aK = m.G0
	d = aK - 32
	m.G0 = d
	aL = *(*int32)(unsafe.Add(a, _consts[1]))
	i = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[43])))
	x = Fn1828(m, i, i)
	a = m.M
	X = i << 3
	if X == aJ {
		goto n
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	aM = *(*int32)(unsafe.Add(a, uint32(y+x)+4))
	base.MemoryCopy(m, y+aM, y+93896, X)
n:
	if i < 1 {
		goto o
	}
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[1]))
	z = 93896
	A = aN
	B = aO
p:
	ab = *(*int64)(unsafe.Add(a, uint32(B+z)))
	if ab&-8796093022208 != -1618481116086272 {
		Y = B
		goto q
	}
	aP = Fn1837(m, base.I32_wrap_i64(ab))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_convert_i32_u(aP)
	ac = 72
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ac
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ac
	aX = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = aX
	Fn1834(m, x, A, d)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, _consts[1]))
	Y = aQ
q:
	Z = A + 1
	if i != Z {
		z = z + 8
		A = Z
		B = Y
		goto p
	}
o:
	m.G0 = d + 32
	ad = 72
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = ad
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = base.F64_convert_i32_u(x)
	aY = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c))) = a0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ad
	Fn721(m, c+32, c+16, 1057296, c)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
r:
	m.G0 = c + 2112
	return
b:
	return
c:
	al = Fn1760(m, D, 72)
	a = m.M
	f = al
	goto d
e:
	aq = Fn1760(m, I, 72)
	a = m.M
	g = aq
	goto f
g:
	av = Fn1760(m, O, 72)
	a = m.M
	h = av
	goto h
i:
	aB = Fn1760(m, S, 7)
	a = m.M
	r = aB
	goto j
k:
	V = T
	goto l
m:
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(W)
	goto r
}
func Fn235(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, b, G, H, I, l, n, o, j, g, J, K, L, f, h, p int32
	var N, q, O, k, r, s, P, Q, t, R, S, T int32
	var u, v, w, x, y, z, A, i, B, e, C, D, E, U, c, V int64
	var W, X, Y int64
	var d float64
	F = m.G0
	b = F - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+320)) < 131073 {
		goto c
	}
	Fn390(m, b+320)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	l = 72
	n = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[5]))))
	j = n * 12
	g = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[6])))
	J = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[7])))
	if uint32(J) <= uint32(g) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[6]))) = g + o
	K = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(K+int32(uint32(g)>>4)))) = uint8(l)
	f = g
g:
	h = I + f
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	u = 4646448178051153920
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = u
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = u
	p = b + 144
	d = *(*float64)(unsafe.Add(a, uint32(p)))
	w = *(*int64)(unsafe.Add(a, uint32(p)+8))
	x = w + -1
	if 3 < uint64(x) {
		goto b
	}
	switch base.I32_wrap_i64(x) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto h
	}
	y = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(y) {
		goto i
	}
	z = y
j:
	i = z
d:
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	t = Q + f
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	if i == 0 {
		goto k
	}
	B = i
l:
	*(*int64)(unsafe.Add(a, uint32(t+P)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	C = 4646448178051153920
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(f)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	U = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = U
	Fn214(m, b+304, b+128, b+112, b+96, b+80)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	V = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	Fn471(m, b+208, b+64, b+48, b+32, b+16)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	Fn1756(m, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
f:
	L = Fn1760(m, o, l)
	a = m.M
	f = L
	goto g
b:
	i = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto d
h:
	if base.F64_ge(d, float64(0)) == 0 {
		goto m
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto b
	}
m:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto e
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto e
	}
	s = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
n:
	i = base.I64_extend_i32_u(s) | -2212217395085312
	goto d
i:
	z = 9221120237041090560
	goto j
e:
	N = 0
	q = Fn1738(m, N, 4)
	a = m.M
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	k = q + O
	A = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(k))) = base.F64_lt(d, float64(0))
	if uint64(A) < 4294967296 {
		goto o
	}
	r = 2
p:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = r
	s = q
	goto n
o:
	r = 1
	goto p
k:
	B = -2243003720663040
	goto l
}
func Fn236(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, b, G, H, I, l, n, o, j, g, J, K, L, f, h, p int32
	var N, q, O, k, r, s, P, Q, t, R, S, T int32
	var u, v, w, x, y, z, A, i, B, e, C, D, E, U, c, V int64
	var W, X, Y int64
	var d float64
	F = m.G0
	b = F - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+320)) < 131073 {
		goto c
	}
	Fn390(m, b+320)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	l = 72
	n = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[5]))))
	j = n * 12
	g = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[6])))
	J = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[7])))
	if uint32(J) <= uint32(g) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[6]))) = g + o
	K = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(K+int32(uint32(g)>>4)))) = uint8(l)
	f = g
g:
	h = I + f
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	u = 4645638937493110784
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = u
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = u
	p = b + 144
	d = *(*float64)(unsafe.Add(a, uint32(p)))
	w = *(*int64)(unsafe.Add(a, uint32(p)+8))
	x = w + -1
	if 3 < uint64(x) {
		goto b
	}
	switch base.I32_wrap_i64(x) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto h
	}
	y = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(y) {
		goto i
	}
	z = y
j:
	i = z
d:
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	t = Q + f
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	if i == 0 {
		goto k
	}
	B = i
l:
	*(*int64)(unsafe.Add(a, uint32(t+P)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	C = 4645638937493110784
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(f)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	U = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = U
	Fn214(m, b+304, b+128, b+112, b+96, b+80)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	V = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	Fn471(m, b+208, b+64, b+48, b+32, b+16)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	Fn1756(m, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
f:
	L = Fn1760(m, o, l)
	a = m.M
	f = L
	goto g
b:
	i = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto d
h:
	if base.F64_ge(d, float64(0)) == 0 {
		goto m
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto b
	}
m:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto e
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto e
	}
	s = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
n:
	i = base.I64_extend_i32_u(s) | -2212217395085312
	goto d
i:
	z = 9221120237041090560
	goto j
e:
	N = 0
	q = Fn1738(m, N, 4)
	a = m.M
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	k = q + O
	A = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(k))) = base.F64_lt(d, float64(0))
	if uint64(A) < 4294967296 {
		goto o
	}
	r = 2
p:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = r
	s = q
	goto n
o:
	r = 1
	goto p
k:
	B = -2243003720663040
	goto l
}
func Fn237(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, b, G, H, I, l, n, o, j, g, J, K, L, f, h, p int32
	var N, q, O, k, r, s, P, Q, t, R, S, T int32
	var u, v, w, x, y, z, A, i, B, e, C, D, E, U, c, V int64
	var W, X, Y int64
	var d float64
	F = m.G0
	b = F - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+320)) < 131073 {
		goto c
	}
	Fn390(m, b+320)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	l = 72
	n = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[5]))))
	j = n * 12
	g = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[6])))
	J = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[7])))
	if uint32(J) <= uint32(g) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[6]))) = g + o
	K = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(K+int32(uint32(g)>>4)))) = uint8(l)
	f = g
g:
	h = I + f
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	u = 4647134273306886144
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = u
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = u
	p = b + 144
	d = *(*float64)(unsafe.Add(a, uint32(p)))
	w = *(*int64)(unsafe.Add(a, uint32(p)+8))
	x = w + -1
	if 3 < uint64(x) {
		goto b
	}
	switch base.I32_wrap_i64(x) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto h
	}
	y = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(y) {
		goto i
	}
	z = y
j:
	i = z
d:
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	t = Q + f
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	if i == 0 {
		goto k
	}
	B = i
l:
	*(*int64)(unsafe.Add(a, uint32(t+P)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	C = 4647134273306886144
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(f)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	U = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = U
	Fn214(m, b+304, b+128, b+112, b+96, b+80)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	V = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	Fn471(m, b+208, b+64, b+48, b+32, b+16)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	Fn1756(m, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
f:
	L = Fn1760(m, o, l)
	a = m.M
	f = L
	goto g
b:
	i = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto d
h:
	if base.F64_ge(d, float64(0)) == 0 {
		goto m
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto b
	}
m:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto e
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto e
	}
	s = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
n:
	i = base.I64_extend_i32_u(s) | -2212217395085312
	goto d
i:
	z = 9221120237041090560
	goto j
e:
	N = 0
	q = Fn1738(m, N, 4)
	a = m.M
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	k = q + O
	A = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(k))) = base.F64_lt(d, float64(0))
	if uint64(A) < 4294967296 {
		goto o
	}
	r = 2
p:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = r
	s = q
	goto n
o:
	r = 1
	goto p
k:
	B = -2243003720663040
	goto l
}
func Fn238(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, b, G, H, I, l, n, o, j, g, J, K, L, f, h, p int32
	var N, q, O, k, r, s, P, Q, t, R, S, T int32
	var u, v, w, x, y, z, A, i, B, e, C, D, E, U, c, V int64
	var W, X, Y int64
	var d float64
	F = m.G0
	b = F - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+320)) < 131073 {
		goto c
	}
	Fn390(m, b+320)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	l = 72
	n = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[5]))))
	j = n * 12
	g = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[6])))
	J = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[7])))
	if uint32(J) <= uint32(g) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[6]))) = g + o
	K = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(K+int32(uint32(g)>>4)))) = uint8(l)
	f = g
g:
	h = I + f
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	u = 4645621345307066368
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = u
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = u
	p = b + 144
	d = *(*float64)(unsafe.Add(a, uint32(p)))
	w = *(*int64)(unsafe.Add(a, uint32(p)+8))
	x = w + -1
	if 3 < uint64(x) {
		goto b
	}
	switch base.I32_wrap_i64(x) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto h
	}
	y = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(y) {
		goto i
	}
	z = y
j:
	i = z
d:
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	t = Q + f
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	if i == 0 {
		goto k
	}
	B = i
l:
	*(*int64)(unsafe.Add(a, uint32(t+P)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	C = 4645621345307066368
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(f)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	U = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = U
	Fn214(m, b+304, b+128, b+112, b+96, b+80)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	V = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	Fn471(m, b+208, b+64, b+48, b+32, b+16)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	Fn1756(m, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
f:
	L = Fn1760(m, o, l)
	a = m.M
	f = L
	goto g
b:
	i = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto d
h:
	if base.F64_ge(d, float64(0)) == 0 {
		goto m
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto b
	}
m:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto e
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto e
	}
	s = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
n:
	i = base.I64_extend_i32_u(s) | -2212217395085312
	goto d
i:
	z = 9221120237041090560
	goto j
e:
	N = 0
	q = Fn1738(m, N, 4)
	a = m.M
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	k = q + O
	A = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(k))) = base.F64_lt(d, float64(0))
	if uint64(A) < 4294967296 {
		goto o
	}
	r = 2
p:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = r
	s = q
	goto n
o:
	r = 1
	goto p
k:
	B = -2243003720663040
	goto l
}
func Fn240(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, b, G, H, I, l, n, o, j, g, J, K, L, f, h, p int32
	var N, q, O, k, r, s, P, Q, t, R, S, T int32
	var u, v, w, x, y, z, A, i, B, e, C, D, E, U, c, V int64
	var W, X, Y int64
	var d float64
	F = m.G0
	b = F - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+320)) < 131073 {
		goto c
	}
	Fn390(m, b+320)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	l = 72
	n = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[5]))))
	j = n * 12
	g = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[6])))
	J = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[7])))
	if uint32(J) <= uint32(g) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[6]))) = g + o
	K = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(K+int32(uint32(g)>>4)))) = uint8(l)
	f = g
g:
	h = I + f
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	u = 4642929740842270720
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = u
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = u
	p = b + 144
	d = *(*float64)(unsafe.Add(a, uint32(p)))
	w = *(*int64)(unsafe.Add(a, uint32(p)+8))
	x = w + -1
	if 3 < uint64(x) {
		goto b
	}
	switch base.I32_wrap_i64(x) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto h
	}
	y = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(y) {
		goto i
	}
	z = y
j:
	i = z
d:
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	t = Q + f
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	if i == 0 {
		goto k
	}
	B = i
l:
	*(*int64)(unsafe.Add(a, uint32(t+P)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	C = 4642929740842270720
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(f)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	U = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = U
	Fn214(m, b+304, b+128, b+112, b+96, b+80)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	V = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	Fn471(m, b+208, b+64, b+48, b+32, b+16)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	Fn1756(m, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
f:
	L = Fn1760(m, o, l)
	a = m.M
	f = L
	goto g
b:
	i = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto d
h:
	if base.F64_ge(d, float64(0)) == 0 {
		goto m
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto b
	}
m:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto e
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto e
	}
	s = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
n:
	i = base.I64_extend_i32_u(s) | -2212217395085312
	goto d
i:
	z = 9221120237041090560
	goto j
e:
	N = 0
	q = Fn1738(m, N, 4)
	a = m.M
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	k = q + O
	A = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(k))) = base.F64_lt(d, float64(0))
	if uint64(A) < 4294967296 {
		goto o
	}
	r = 2
p:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = r
	s = q
	goto n
o:
	r = 1
	goto p
k:
	B = -2243003720663040
	goto l
}
func Fn241(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, b, G, H, I, l, n, o, j, g, J, K, L, f, h, p int32
	var N, q, O, k, r, s, P, Q, t, R, S, T int32
	var u, v, w, x, y, z, A, i, B, e, C, D, E, U, c, V int64
	var W, X, Y int64
	var d float64
	F = m.G0
	b = F - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+320)) < 131073 {
		goto c
	}
	Fn390(m, b+320)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	l = 72
	n = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[5]))))
	j = n * 12
	g = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[6])))
	J = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[7])))
	if uint32(J) <= uint32(g) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[6]))) = g + o
	K = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(K+int32(uint32(g)>>4)))) = uint8(l)
	f = g
g:
	h = I + f
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	u = 4642929740842270720
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = u
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = u
	p = b + 144
	d = *(*float64)(unsafe.Add(a, uint32(p)))
	w = *(*int64)(unsafe.Add(a, uint32(p)+8))
	x = w + -1
	if 3 < uint64(x) {
		goto b
	}
	switch base.I32_wrap_i64(x) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto h
	}
	y = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(y) {
		goto i
	}
	z = y
j:
	i = z
d:
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	t = Q + f
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	if i == 0 {
		goto k
	}
	B = i
l:
	*(*int64)(unsafe.Add(a, uint32(t+P)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	C = 4642929740842270720
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(f)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	U = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = U
	Fn214(m, b+304, b+128, b+112, b+96, b+80)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	V = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	Fn471(m, b+208, b+64, b+48, b+32, b+16)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	Fn1756(m, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
f:
	L = Fn1760(m, o, l)
	a = m.M
	f = L
	goto g
b:
	i = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto d
h:
	if base.F64_ge(d, float64(0)) == 0 {
		goto m
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto b
	}
m:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto e
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto e
	}
	s = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
n:
	i = base.I64_extend_i32_u(s) | -2212217395085312
	goto d
i:
	z = 9221120237041090560
	goto j
e:
	N = 0
	q = Fn1738(m, N, 4)
	a = m.M
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	k = q + O
	A = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(k))) = base.F64_lt(d, float64(0))
	if uint64(A) < 4294967296 {
		goto o
	}
	r = 2
p:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = r
	s = q
	goto n
o:
	r = 1
	goto p
k:
	B = -2243003720663040
	goto l
}
func Fn258(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, b, s, t, g, c, d, u, e, f, v, h, i, j, w, x int32
	var y, z int32
	var k, A, B, C, D, l, n, o, p, E, F, G, H, I, J, K int64
	var L, N, O, q int64
	var P, Q float64
	r = m.G0
	b = r - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+176)) < 131073 {
		goto b
	}
	Fn390(m, b+176)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	P = *(*float64)(unsafe.Add(a, uint32(l2)))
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
	u = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = u
f:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[44])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + v
	i = f & 65535
	j = i << 3
	B = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	Q = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = Q
g:
	l = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	Fn1867(m, b+144, b+80, 67080, 1063848)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	p = 4679371404477464576
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = p
	E = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	Fn1696(m, b+128, b+64, b+48, b+32, b+16, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if z == 0 {
		goto h
	}
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
i:
	m.G0 = b + 2224
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(P)
	goto e
c:
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = D
	Fn525(m, b+128, b+96, 67280, 1063776)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto g
h:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto i
}
func Fn287(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, p, q, e, r, s, t, u, v, w, x int32
	var f, g, y, h, i, j, k, z, A, B, C, d, D, E, c, F int64
	var G, H, I, J, K, L, N int64
	var O, l float64
	n = m.G0
	b = n - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(o-(b+256)) < 131073 {
		goto b
	}
	Fn390(m, b+256)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	e = q + l1
	g = int64(*(*uint8)(unsafe.Add(a, uint32(e)+208)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	O = *(*float64)(unsafe.Add(a, uint32(e)+200))
	*(*float64)(unsafe.Add(a, uint32(l0))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	y = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	Fn1867(m, b+224, b+128, 70128, 1254000)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h
	i = 7
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	j = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	z = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	A = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	Fn1159(m, b+240, b+112, b+96, b+80)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	Fn1867(m, b+160, b+64, 69448, 1254072)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+160))
	d = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l0))) = l
	if d == 0 {
		goto d
	}
	if d != 7 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(l) != 0 {
		goto c
	}
d:
	D = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = E
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	Fn1170(m, b+208, b+48, b+32)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if v == 0 {
		goto e
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	Fn529(m, b+192, b+16, 69448, b, 1254144, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
c:
	m.G0 = b + 2304
	return
a:
	return
e:
	Fn1758(m, 42, 67216)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn325(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var s, b, t, u, v, c, w, h, i, j, e, x, f, g, y, z int32
	var A, B, C, D, d, E, F, G, H, I int32
	var J, K, L, N float64
	var k, O, P, Q, l, n, o, p, R, S, q, T, U, V, W, X int64
	var Y, r int64
	s = m.G0
	b = s - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(t-(b+192)) < 131073 {
		goto c
	}
	Fn390(m, b+192)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	c = v + l1
	J = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = J
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	O = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	Fn1867(m, b+160, b+80, 68192, 1067232)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Q
	h = b + 64
	i = 68256
	j = 7
	l = *(*int64)(unsafe.Add(a, uint32(h)+8))
	if l&-129 == 67 {
		goto d
	}
	d = 0
b:
	if d == 0 {
		goto e
	}
	n = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	L = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = L
	if n == 0 {
		goto f
	}
	o = 4679423631279783936
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = o
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = p
	R = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	Fn529(m, b+128, b+48, 68192, b+32, 1067304, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	N = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = N
	if q == 0 {
		goto g
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	W = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	Fn529(m, b+96, b+16, 4392, b, 1067376, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
e:
	G = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if G == 0 {
		goto h
	}
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Y
i:
	m.G0 = b + 2240
	return
a:
	return
g:
	Fn1758(m, 42, 67216)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn1758(m, 42, 67216)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	K = *(*float64)(unsafe.Add(a, uint32(h)))
	e = base.I32_trunc_sat_f64_u(K)
	if i == e {
		d = 1
		goto b
	}
	x = 0
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	g = f + e
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if y != j {
		goto j
	}
	if l == 195 {
		goto k
	}
	z = Fn1848(m, i, e, j)
	a = m.M
	d = z
	goto b
j:
	d = x
	goto b
k:
	A = *(*int32)(unsafe.Add(a, uint32(g+4)))
	B = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[2])))
	C = *(*int32)(unsafe.Add(a, uint32(g+7)))
	D = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[3])))
	d = base.B2i32(A == B) & base.B2i32(C == D)
	goto b
h:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	goto i
}
func Fn326(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var E, b, F, G, p, q, r, H, s, I, t, J, h, K, L, N int32
	var d, u, v, i, e, O, P, Q, R, c, S, w, f, x, T, j int32
	var k, l int32
	var U, g, y, V, W, X, Y, Z, z, aa, ab, n, ac, ad, ae, af int64
	var ag, ah, ai, aj int64
	var ak, A, B, C, D, o, al float64
	E = m.G0
	b = E - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(F-(b+176)) < 131073 {
		goto c
	}
	Fn390(m, b+176)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto d
	}
c:
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	r = q + l1
	U = int64(*(*uint8)(unsafe.Add(a, uint32(r)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = U
	ak = *(*float64)(unsafe.Add(a, uint32(r)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = ak
	H = *(*int32)(unsafe.Add(a, _consts[20]))
	s = Fn1738(m, p, 6)
	a = m.M
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	t = s + I
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(t))) = H + 43
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g
	y = 6
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(s)
	V = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	Y = *(*int64)(unsafe.Add(a, uint32(l4)))
	Z = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = X
	Fn1166(m, b+128, b+96, b+80, b+64, b+48)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto d
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if 1 < uint64(z+-1) {
		goto g
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+128))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) != 1 {
		goto a
	}
e:
	T = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if T == 0 {
		goto h
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	j = b + 16
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if k < 6 {
		goto f
	}
	if k&2147483519 == 67 {
		goto f
	}
	al = *(*float64)(unsafe.Add(a, uint32(j)))
	if base.B2i32(k != 7)|base.B2i32(base.I32_trunc_sat_f64_u(al) != 0) != 0 {
		l = j
		goto i
	}
f:
	l = b
i:
	ag = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ah
j:
	m.G0 = b + 2224
	return
d:
	return
a:
	u = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[5]))))
	i = u * 12
	e = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[6])))
	O = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[7])))
	if uint32(O) <= uint32(e) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[6]))) = e + v
	P = *(*int32)(unsafe.Add(a, _consts[8]))
	Q = 72
	*(*uint8)(unsafe.Add(a, uint32(P+int32(uint32(e)>>4)))) = uint8(Q)
	c = e
l:
	S = 0
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	f = w + c
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 4
	x = c + 16
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	base.MemoryFill(m, w+x, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(q+c))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(c)
	goto e
g:
	if z == 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	h = b + 32
	n = *(*int64)(unsafe.Add(a, uint32(h)+8))
	if n != 1 {
		goto m
	}
	C = *(*float64)(unsafe.Add(a, uint32(h)))
	D = float64(0)
	d = base.F64_gt(C, D) | base.F64_lt(C, D)
b:
	if d != 0 {
		goto e
	}
	goto a
m:
	o = *(*float64)(unsafe.Add(a, uint32(h)))
	if n&-129 == 67 {
		K = 0
		L = *(*int32)(unsafe.Add(a, _consts[1]))
		N = *(*int32)(unsafe.Add(a, uint32(L+base.I32_trunc_sat_f64_u(o))))
		d = base.B2i32(N != K)
		goto b
	}
	if n == 4 {
		d = base.F64_ne(o, float64(0))
		goto b
	}
	d = base.B2i32(base.I32_trunc_sat_f64_u(o) != 0)
	goto b
k:
	R = Fn1760(m, v, 72)
	a = m.M
	c = R
	goto l
h:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aj
	goto j
}
func Fn356(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, b, z, A, f, g, e, d, B, C, D, E, c, F, h, G int32
	var i, H, I, J, j, K, k, L, l, n, N, O, P, Q, R, S int32
	var T, U, o, V, p, W, X int32
	var q, r, s, t, Y, Z, u, v, aa, ab, ac, ad, w, ae, af, ag int64
	var ah, ai, aj, ak, x int64
	var al float64
	y = m.G0
	b = y - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(z-(b+208)) < 131073 {
		goto c
	}
	Fn390(m, b+208)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = q
	f = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(f<<1)+uint32(_consts[5]))))
	e = f * 12
	d = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[6])))
	B = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[7])))
	if uint32(B) <= uint32(d) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[6]))) = d + g
	C = *(*int32)(unsafe.Add(a, _consts[8]))
	D = 37
	*(*uint8)(unsafe.Add(a, uint32(C+int32(uint32(d)>>4)))) = uint8(D)
	c = d
e:
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(F+c))) = 0
	h = 0
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	i = G + c + h
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(h)
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(H+c)+4)) = 1
	r = 4679324125477470208
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s
	Fn552(m, b+176, b+112)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+176))
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	j = c + J
	t = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(t)
	*(*float64)(unsafe.Add(a, uint32(j)+8)) = al
	if uint32(base.I32_wrap_i64(t)) < 3 {
		goto b
	}
	K = 0
	k = *(*int32)(unsafe.Add(a, _consts[22]))
	if k == K {
		goto b
	}
	if uint32(c) < uint32(k) {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, _consts[24]))
	l = int32(uint32(c) >> 5)
	n = L + l&134217472 + l&224
	Y = *(*int64)(unsafe.Add(a, uint32(n)))
	Z = *(*int64)(unsafe.Add(a, uint32(n)+16))
	if Y&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(Z^-1) == 0 {
		goto b
	}
f:
	N = *(*int32)(unsafe.Add(a, _consts[23]))
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(N+int32(uint32(c)>>9)))) = uint8(O)
b:
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = u
	v = 4679327424012353536
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = u
	Fn552(m, b+192, b+96)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Q != 0 {
		goto g
	}
	Fn1758(m, 42, 67216)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	E = Fn1760(m, g, 37)
	a = m.M
	c = E
	goto e
g:
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	Fn529(m, b+176, b+80, 68720, b+64, 1251336, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[20]))
	o = Fn1738(m, T, 6)
	a = m.M
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	p = o + V
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(p))) = U + 316
	w = 6
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(o)
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	Fn529(m, b+128, b+48, 100040, b+32, 1251624, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	Fn529(m, b+128, b+16, 100104, b, 1251696, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	m.G0 = b + 2256
	return
}
func Fn374(m *base.Module, l0 float64) float64 {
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
func Fn379(m *base.Module, l0 float64) float64 {
	j := m.M
	var s, g, c, e, k int32
	var h int64
	var l, n, d, a, i, b, o, p, t, u, q, r, f float64
	s = m.G0
	g = s - 16
	m.G0 = g
	h = base.I64_reinterpret_f64(l0)
	c = base.I32_wrap_i64(int64(uint64(h)>>32)) & 2147483647
	if uint32(c) < 1141899264 {
		goto c
	}
	if -1 < h {
		goto d
	}
	l = float64(-1.5707963267948966)
e:
	if base.F64_ne(l0, l0) != 0 {
		goto f
	}
	n = l
g:
	f = n
a:
	m.G0 = g + 16
	return f
c:
	if 1071382527 < uint32(c) {
		goto h
	}
	if uint32(c) < 1044381696 {
		goto i
	}
	a = l0
	e = 0
b:
	i = base.F64_mul(a, a)
	b = base.F64_mul(i, i)
	o = base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(-0.036531572744216916)), float64(-0.058335701337905735))), float64(-0.0769187620504483))), float64(-0.11111110405462356))), float64(-0.19999999999876483)))
	p = base.F64_mul(i, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(0.016285820115365782)), float64(0.049768779946159324))), float64(0.06661073137387531))), float64(0.09090887133436507))), float64(0.14285714272503466))), float64(0.3333333333333293)))
	if uint32(c) <= 1071382527 {
		goto j
	}
	k = e << 3
	t = *(*float64)(unsafe.Add(j, uint32(k)+uint32(_consts[45])))
	u = *(*float64)(unsafe.Add(j, uint32(k)+uint32(_consts[46])))
	q = base.F64_sub(t, base.F64_sub(base.F64_sub(base.F64_mul(a, base.F64_add(o, p)), u), a))
	if -1 < h {
		goto k
	}
	r = base.F64_neg(q)
l:
	f = r
	goto a
d:
	l = float64(1.5707963267948966)
	goto e
f:
	n = l0
	goto g
h:
	d = base.F64_abs(l0)
	if uint32(c) < 1072889856 {
		goto m
	}
	if 1073971200 <= uint32(c) {
		goto n
	}
	a = base.F64_div(base.F64_add(d, float64(-1.5)), base.F64_add(base.F64_mul(d, float64(1.5)), float64(1)))
	e = 2
	goto b
i:
	if 1048575 < uint32(c) {
		f = l0
		goto a
	}
	*(*float32)(unsafe.Add(j, uint32(g)+12)) = base.F32_demote_f64(l0)
	f = l0
	goto a
o:
	a = base.F64_div(base.F64_add(base.F64_add(d, d), float64(-1)), base.F64_add(d, float64(2)))
	e = 0
	goto b
n:
	a = base.F64_div(float64(-1), d)
	e = 3
	goto b
m:
	if uint32(c) < 1072037888 {
		goto o
	}
	a = base.F64_div(base.F64_add(d, float64(-1)), base.F64_add(d, float64(1)))
	e = 1
	goto b
j:
	f = base.F64_sub(a, base.F64_mul(a, base.F64_add(o, p)))
	goto a
k:
	r = q
	goto l
}
func Fn380(m *base.Module, l0 float64) float64 {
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
func Fn389(m *base.Module, l0 int32) {
	b := m.M
	var n, a, o, p, q, r, s, t int32
	var d, c, e, f, g, h, u, v, w, x, i, j, y, z, A, B int64
	var k, l, C, D, E, F int64
	n = m.G0
	a = n - 2352
	m.G0 = a
	if 33030144 <= uint32(a+304) {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(o-(a+304)) < 131073 {
		goto b
	}
	Fn390(m, a+304)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	d = 6
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = d
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = c
	e = 7
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = c
	f = 4678117411465986048
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = c
	Fn483(m, l0, a+176, a+160, a+144)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = g
	h = 4678954139814723584
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = h
	u = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	w = *(*int64)(unsafe.Add(b, _consts[47]))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = w
	x = *(*int64)(unsafe.Add(b, _consts[48]))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = x
	Fn810(m, a+224, a+128, a+112, a+96, 1512546099)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = 4678955239326351360
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = i
	j = 195
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = j
	y = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = y
	z = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = j
	A = *(*int64)(unsafe.Add(b, _consts[49]))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = A
	B = *(*int64)(unsafe.Add(b, _consts[50]))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = B
	Fn810(m, a+224, a+80, a+64, a+48, -1892672149)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	k = 4678956338837979136
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = k
	l = 195
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = l
	C = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = C
	D = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = l
	E = *(*int64)(unsafe.Add(b, _consts[51]))
	*(*int64)(unsafe.Add(b, uint32(a))) = E
	F = *(*int64)(unsafe.Add(b, _consts[52]))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = F
	Fn810(m, a+224, a+32, a+16, a, -1535856657)
	b = m.M
	t = m.ExcPending
	if t == 0 {
		m.G0 = a + 2352
		return
	}
a:
	return
}
func Fn399(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, p, q, r, s, t, j, u, k, v int32
	var l, n, w, x, c, y, d, e, z, A, B, C, D, E, F, f int64
	var i, G, g, H, h float64
	o = m.G0
	b = o - 4192
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(p-(b+80)) < 131073 {
		goto d
	}
	Fn390(m, b+80)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
d:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	i = *(*float64)(unsafe.Add(a, uint32(l1)))
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if n != 1 {
		goto h
	}
	if base.F64_eq(i, float64(0)) != 0 {
		goto e
	}
f:
	if 33030144 <= uint32(b+2144) {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(r-(b+2144)) < 131073 {
		goto g
	}
	Fn390(m, b+2144)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
g:
	t = *(*int32)(unsafe.Add(a, _consts[53]))
	j = base.I32_trunc_sat_f64_u(i)
	if uint32(t) <= uint32(j) {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[56]))
	c = *(*int64)(unsafe.Add(a, uint32(u+j<<3)))
	if c == 0 {
		goto a
	}
	if 18444492273895866367 < uint64(c) {
		goto i
	}
	h = base.F64_reinterpret_i64(c)
	f = 1
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*float64)(unsafe.Add(a, uint32(l0))) = h
j:
	m.G0 = b + 4192
	return
b:
	return
e:
	w = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	x = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	goto j
h:
	if base.I32_wrap_i64(n) != 1 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(i) != 0 {
		goto f
	}
	goto e
a:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	z = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	A = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	Fn1166(m, b+2144, b+48, b+32, b+16, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	H = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	h = H
	f = F
	goto c
i:
	if c&4398046511104 == 0 {
		goto k
	}
	k = b + 2128
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
	y = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	G = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	g = G
	d = y
l:
	if d == 0 {
		goto a
	}
	if d != 7 {
		h = g
		f = d
		goto c
	}
	if base.I32_trunc_sat_f64_u(g) != 0 {
		h = g
		f = d
		goto c
	}
	goto a
k:
	g = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	d = int64(uint64(c)>>43) & 255
	goto l
}
func Fn416(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, b, C, D, E, F, G, n, e, H, I, c, o, i, J, K int32
	var L, p, q, r, s, j, N, k, l, O, P, f, Q, R int32
	var S, T, U, V, t, W, X, Y, Z, aa, ab, u, d, v, w, ac int64
	var ad, ae, af, ag, x, ah, ai, aj, ak, y, g, al, am, an, ao, ap int64
	var h, aq, ar, as, at int64
	var au, av, aw, z, A float64
	_, _ = E, F
	B = m.G0
	b = B - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(C-(b+304)) < 131073 {
		goto d
	}
	Fn390(m, b+304)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
d:
	E = 0
	S = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = S
	F = 8
	T = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = T
	U = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = U
	V = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = V
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = t
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = X
	Y = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Y
	Z = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Z
	Fn789(m, b+256, b+160, b+144)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n != 33 {
		goto f
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ab
	e = b + 208
	H = 0
	I = m.G0
	c = I - 48
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	au = *(*float64)(unsafe.Add(a, uint32(b+128)))
	i = o + base.I32_trunc_sat_f64_u(au)
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if J == H {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if K != 0 {
		goto h
	}
g:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = u
a:
	w = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = w
	ac = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ac
	p = base.I32_wrap_i64(w)
	if p == 33 {
		goto i
	}
	if p != 6 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(e))) = 4665131079630323712
e:
	m.G0 = c + 48
	af = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ag
	q = b + 112
	r = 63936
	s = 8
	x = *(*int64)(unsafe.Add(a, uint32(q)+8))
	if x&-129 == 67 {
		goto k
	}
	f = 0
b:
	A = base.F64_convert_i32_s(f)
l:
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = A
	y = 2
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = y
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	al = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	an = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	ap = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ap
	Fn1166(m, b+224, b+96, b+80, b+64, b+48)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	aq = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = at
	Fn1159(m, l0, b+32, b+16, b)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		m.G0 = b + 2352
		return
	}
c:
	return
f:
	if n == 6 {
		goto m
	}
	z = float64(0)
n:
	A = z
	goto l
h:
	L = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = *(*int64)(unsafe.Add(a, uint32(o+L)))
	if d == 0 {
		v = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = v
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = v
		goto a
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
		goto a
	}
	if d&4398046511104 != 0 {
		Fn1739(m, c+32, d)
		a = m.M
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto a
j:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(e))) = 4665148671816368128
	goto e
i:
	ad = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ae
	Fn732(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	av = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(av))
	goto e
k:
	aw = *(*float64)(unsafe.Add(a, uint32(q)))
	j = base.I32_trunc_sat_f64_u(aw)
	if r == j {
		f = 1
		goto b
	}
	N = 0
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	l = k + j
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if O != s {
		goto o
	}
	if x == 195 {
		goto p
	}
	P = Fn1848(m, r, j, s)
	a = m.M
	f = P
	goto b
o:
	f = N
	goto b
p:
	ah = *(*int64)(unsafe.Add(a, uint32(l+4)))
	ai = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[63])))
	aj = *(*int64)(unsafe.Add(a, uint32(l+4)))
	ak = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[63])))
	f = base.B2i32(ah == ai) & base.B2i32(aj == ak)
	goto b
m:
	z = float64(1)
	goto n
}
func Fn424(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Z, b, aa, ab, ac, l, u, v, n, g, ad, ae, af, ag, c, ah int32
	var w, ai, x, aj, y, ak, z, al, A, B, am, an, ao, C, D, ap int32
	var E, aq, F, G, o, h, ar, as, at, au, i, av, aw, j, H, I int32
	var J, k, ax, ay, K, az, aA, d, aB, f, p, L, q, aC, aD, aE int32
	var r, s, t, aF, aG, N, O, aH, aI, P, Q, aJ, R, aK, aL int32
	var e, S, aM, aN, T, U, aO, V, aP, aQ, aR, aS, aT, W, X, Y int64
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2 int64
	var a3, a4 float64
	Z = m.G0
	b = Z - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aa-(b+224)) < 131073 {
		goto c
	}
	Fn390(m, b+224)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	ac = 0
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	u = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[5]))))
	n = u * 12
	g = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[6])))
	ad = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[7])))
	if uint32(ad) <= uint32(g) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[6]))) = g + v
	ae = *(*int32)(unsafe.Add(a, _consts[8]))
	af = 37
	*(*uint8)(unsafe.Add(a, uint32(ae+int32(uint32(g)>>4)))) = uint8(af)
	c = g
e:
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ah+c))) = ac
	w = 0
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	x = ai + c + w
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+16)) = uint8(w)
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aj+c)+4)) = 1
	y = l + c
	a3 = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(y)+8)) = a3
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(y)+16)) = uint8(S)
	if uint32(base.I32_wrap_i64(S)) < 3 {
		goto b
	}
	ak = 0
	z = *(*int32)(unsafe.Add(a, _consts[22]))
	if z == ak {
		goto b
	}
	if uint32(c) < uint32(z) {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, _consts[24]))
	A = int32(uint32(c) >> 5)
	B = al + A&134217472 + A&224
	aM = *(*int64)(unsafe.Add(a, uint32(B)))
	aN = *(*int64)(unsafe.Add(a, uint32(B)+16))
	if aM&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aN^-1) == 0 {
		goto b
	}
f:
	am = *(*int32)(unsafe.Add(a, _consts[23]))
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(am+int32(uint32(c)>>9)))) = uint8(an)
b:
	ao = 0
	C = *(*int32)(unsafe.Add(a, _consts[64]))
	D = Fn1738(m, ao, 6)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	E = D + ap
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(E))) = C + 42
	aq = 2
	F = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[5]))))
	o = F * 12
	h = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[6])))
	ar = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[7])))
	if uint32(ar) <= uint32(h) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[6]))) = h + G
	as = *(*int32)(unsafe.Add(a, _consts[8]))
	at = 7
	*(*uint8)(unsafe.Add(a, uint32(as+int32(uint32(h)>>4)))) = uint8(at)
	i = h
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(i)
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[1]))
	j = aw + i
	*(*uint16)(unsafe.Add(a, uint32(j)+2)) = uint16(aq)
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(av)
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = 65536
	H = i + 16
	I = 2147483647
	if uint32(H) < uint32(I) {
		goto i
	}
	J = I
j:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = J
	a4 = *(*float64)(unsafe.Add(a, uint32(l0)))
	k = l + base.I32_trunc_sat_f64_u(a4)
	ax = 6
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(ax)
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = base.F64_convert_i32_u(D)
	ay = 1
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(ay)
	K = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[65])))
	if K != 0 {
		goto k
	}
	az = 0
	aA = m.G0
	d = aA - 32
	m.G0 = d
	aB = *(*int32)(unsafe.Add(a, _consts[1]))
	f = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[66])))
	p = Fn1828(m, f, f)
	a = m.M
	L = f << 3
	if L == az {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	aC = *(*int32)(unsafe.Add(a, uint32(q+p)+4))
	base.MemoryCopy(m, q+aC, q+64560, L)
l:
	if f < 1 {
		goto m
	}
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[1]))
	r = 64560
	s = aD
	t = aE
n:
	T = *(*int64)(unsafe.Add(a, uint32(t+r)))
	if T&-8796093022208 != -1618481116086272 {
		N = t
		goto o
	}
	aF = Fn1837(m, base.I32_wrap_i64(T))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_convert_i32_u(aF)
	U = 72
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = U
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = U
	aO = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = aO
	Fn1834(m, p, s, d)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, _consts[1]))
	N = aG
o:
	O = s + 1
	if f != O {
		r = r + 8
		s = O
		t = N
		goto n
	}
m:
	m.G0 = d + 32
	V = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(p)
	aP = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = V
	Fn721(m, b+160, b+128, 1050232, b+112)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
p:
	aS = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aS
	aT = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aT
	Fn711(m, b+208, b+96)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	P = 0
	Q = Fn1738(m, P, 6)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, _consts[1]))
	R = Q + aJ
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(R))) = C + 43
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(Q)
	W = 6
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = W
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = X
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	aU = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aW
	Fn746(m, b+160, b+80, b+64, b+48)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a2
	Fn712(m, b+160, b+32, b+16, b)
	a = m.M
	aL = m.ExcPending
	if aL == 0 {
		m.G0 = b + 2272
		return
	}
a:
	return
d:
	ag = Fn1760(m, v, 37)
	a = m.M
	c = ag
	goto e
g:
	au = Fn1760(m, G, 7)
	a = m.M
	i = au
	goto h
i:
	J = H
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(K)
	goto p
}
func Fn443(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var i, a, j, k, l, n, o, p, q, r, s, t int32
	var c, f, d, u, e, v, w, x, y, z, A, B, C, D, E, F int64
	var G, g int64
	var h float64
	i = m.G0
	a = i - 2288
	m.G0 = a
	if 33030144 <= uint32(a+240) {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(j-(a+240)) < 131073 {
		goto b
	}
	Fn390(m, a+240)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	l = *(*int32)(unsafe.Add(b, _consts[69]))
	if l != 0 {
		h = float64(57280)
		goto d
	}
	n = Fn664(m)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = base.F64_convert_i32_u(n)
d:
	*(*float64)(unsafe.Add(b, uint32(a)+192)) = h
	f = 6
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = f
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = d
	u = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = u
	Fn540(m, a+224, a+128, a+112)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(a)+232))
	if q != 32 {
		goto e
	}
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = e
	v = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	y = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a))) = e
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = x
	Fn734(m, a+160, a+32, a+16, a)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	g = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(b, uint32(l0))) = g
	m.G0 = a + 2288
	return
a:
	return
e:
	z = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = A
	Fn1867(m, a+208, a+96, 63848, 1051960)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = E
	F = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = F
	G = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = G
	Fn1159(m, a+160, a+80, a+64, a+48)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn485(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var L, b, N, p, q, O, r, s, t, g, d, P, Q, R, c, u int32
	var S, v, w, T, x, U, y, e, V, h, W, i, X, Y, Z, z int32
	var j, A, k, aa, ab, ac, f, ad, l, B, ae, af, ag int32
	var C, D, ah, E, ai, aj, n, F, G, ak, al, am, an, ao, ap int64
	var aq, H, I, J, K, o, ar, as float64
	_, _ = U, X
	L = m.G0
	b = L - 128
	m.G0 = b
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if N == 0 {
		goto f
	}
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	p = base.I32_wrap_i64(C)
	if p&-129 == 67 {
		goto c
	}
	if p < 5 {
		goto c
	}
	D = C & 4294967295
	aq = *(*float64)(unsafe.Add(a, uint32(l3)))
	q = base.I32_trunc_sat_f64_u(aq)
	if base.B2i32(D == 7)&base.B2i32(q == 0) != 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	r = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	s = 28
	t = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[5]))))
	g = r * 12
	d = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[6])))
	P = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[7])))
	if uint32(P) <= uint32(d) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[6]))) = d + t
	Q = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(Q+int32(uint32(d)>>4)))) = uint8(s)
	c = d
h:
	u = O + c
	S = 0
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(u))) = D<<43 | base.I64_extend_i32_u(q) | -2251799813685248
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	w = v + c
	T = *(*int32)(unsafe.Add(a, uint32(w)+8))
	x = *(*int32)(unsafe.Add(a, _consts[71]))
	if T == x {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = x
	U = 0
	y = *(*int32)(unsafe.Add(a, _consts[72]))
	e = *(*int32)(unsafe.Add(a, _consts[73]))
	V = *(*int32)(unsafe.Add(a, _consts[74]))
	if e != V {
		z = v
		j = e
		A = y
		goto j
	}
	if e != 0 {
		goto k
	}
	h = 64
l:
	*(*int32)(unsafe.Add(a, _consts[74])) = h
	W = 0
	i = Fn386(m, y, h<<3)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[72])) = i
	if i == W {
		goto m
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[73]))
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	z = Z
	j = Y
	A = i
j:
	*(*int32)(unsafe.Add(a, _consts[73])) = j + 1
	ah = *(*int64)(unsafe.Add(a, uint32(z+c)))
	*(*int64)(unsafe.Add(a, uint32(A+j<<3))) = ah
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 28
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(c)
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(E+-1) {
		goto n
	}
	H = *(*float64)(unsafe.Add(a, uint32(l1)))
	I = float64(0)
	if base.F64_gt(H, I)|base.F64_lt(H, I) == 1 {
		goto e
	}
a:
	m.G0 = b + 128
	return
c:
	Fn1758(m, 42, 39312)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn1758(m, 42, 39272)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	R = Fn1760(m, t, s)
	a = m.M
	c = R
	goto h
m:
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	h = e << 1
	goto l
e:
	ar = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(ar) == 57376 {
		goto a
	}
	F = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = G
	ak = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	Fn807(m, b+112, b+48, b+32, 132808088)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if l&-129 == 67 {
		goto a
	}
	if l < 6 {
		goto a
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+112))
	B = 0
	if base.B2i32(l != 7)|base.B2i32(base.I32_trunc_sat_f64_u(as) != B) == B {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap
	Fn816(m, b+80, b+16, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	goto a
n:
	if E == 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	k = b + 64
	n = *(*int64)(unsafe.Add(a, uint32(k)+8))
	if n != 1 {
		goto o
	}
	J = *(*float64)(unsafe.Add(a, uint32(k)))
	K = float64(0)
	f = base.F64_gt(J, K) | base.F64_lt(J, K)
d:
	if f == 0 {
		goto a
	}
	goto e
o:
	o = *(*float64)(unsafe.Add(a, uint32(k)))
	if n&-129 == 67 {
		aa = 0
		ab = *(*int32)(unsafe.Add(a, _consts[1]))
		ac = *(*int32)(unsafe.Add(a, uint32(ab+base.I32_trunc_sat_f64_u(o))))
		f = base.B2i32(ac != aa)
		goto d
	}
	if n == 4 {
		f = base.F64_ne(o, float64(0))
		goto d
	}
	f = base.B2i32(base.I32_trunc_sat_f64_u(o) != 0)
	goto d
b:
	return
}
func Fn503(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var G, H, f, e, b, j, s, I, J, K, t, L, u, g, v, k int32
	var w, l, c, d, N, O, x, P, Q, y, R, n, S, T, U, o int32
	var p, h, i, V, W, X, Y, Z, z, A, aa, B, C, ab, ac, ad int32
	var D, ae, af, q, ag, ah, ai, r, aj, ak, E, al, am, an int32
	var ao float64
	var ap, aq, ar, as, F int64
	_ = J
	G = 0
	H = m.G0
	f = H - 16
	m.G0 = f
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	ao = *(*float64)(unsafe.Add(a, uint32(l1)))
	b = base.I32_trunc_sat_f64_u(ao)
	j = e + b
	s = int32(*(*uint16)(unsafe.Add(a, uint32(j)+6)))
	if s == G {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if I&16 == 0 {
		goto d
	}
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, _consts[75])) = K + 1
d:
	t = 0
	L = *(*int32)(unsafe.Add(a, _consts[76]))
	u = *(*int32)(unsafe.Add(a, uint32(e+L+s*24)+8))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(f))) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aq
	v = Fn524(m, f)
	a = m.M
	if g == t {
		goto b
	}
	if g == 1 {
		p = t
		goto e
	}
	k = u
	w = 0
	l = v
f:
	c = e + l
	d = e + k
	N = *(*int32)(unsafe.Add(a, uint32(d+8)))
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	O = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(c+4))) = O
	x = 16
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d+x))))
	*(*uint8)(unsafe.Add(a, uint32(c+x))) = uint8(P)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d+17))))
	*(*uint8)(unsafe.Add(a, uint32(c+18))) = uint8(Q)
	y = 20
	R = *(*int32)(unsafe.Add(a, uint32(d+y)))
	*(*int32)(unsafe.Add(a, uint32(c+y))) = R
	n = 24
	S = *(*int32)(unsafe.Add(a, uint32(d+n)))
	*(*int32)(unsafe.Add(a, uint32(c+n))) = S
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d+28))))
	*(*uint8)(unsafe.Add(a, uint32(c+36))) = uint8(T)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d+29))))
	*(*uint8)(unsafe.Add(a, uint32(c+38))) = uint8(U)
	o = w + 2
	if g&65534 != o {
		k = k + n
		w = o
		l = l + 40
		goto f
	}
	if g&1 == 0 {
		goto b
	}
	p = o
e:
	h = e + v + p*20
	i = e + u + 8 + p*12
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	W = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = W
	X = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(X)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(Y)
b:
	if b == 0 {
		goto a
	}
	Z = 0
	z = *(*int32)(unsafe.Add(a, _consts[22]))
	if z == Z {
		goto a
	}
	A = int32(uint32(b) >> 4)
	if uint32(b) < uint32(z) {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, _consts[24]))
	B = int32(uint32(b) >> 5)
	C = aa + B&134217472 + B&224
	ar = *(*int64)(unsafe.Add(a, uint32(C)))
	as = *(*int64)(unsafe.Add(a, uint32(C)+16))
	if ar&(int64(1)<<(uint(base.I64_extend_i32_u(A))%64))&(as^-1) == 0 {
		goto h
	}
g:
	ab = *(*int32)(unsafe.Add(a, _consts[23]))
	ac = 1
	*(*uint8)(unsafe.Add(a, uint32(ab+int32(uint32(b)>>9)))) = uint8(ac)
h:
	ad = *(*int32)(unsafe.Add(a, _consts[8]))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(ad+A))))
	if D == 7 {
		goto a
	}
	if D == 246 {
		goto a
	}
	ae = 7
	af = *(*int32)(unsafe.Add(a, _consts[77]))
	q = int32(uint32(b) >> 13)
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af+q))))
	switch ag + -1 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
a:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	m.G0 = f + 16
	return
c:
	an = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(an+int32(uint32(b)>>4)))) = uint8(ae)
	goto a
j:
	if b&8191 != 0 {
		goto a
	}
	goto c
i:
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[78]))
	r = ai + q*12
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	if aj&8 == ah {
		E = q
		goto k
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)+8))
	E = ak
k:
	al = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	am = base.I32_rem_u_s(b-E<<13, al)
	if am == 0 {
		goto c
	}
	goto a
	goto a
}
func Fn510(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var C, b, D, i, p, q, r, e, s, f, E, F, G, j, t, k int32
	var H, I, J, u, g, v, l, K, L, N, O, P, w, Q, R int32
	var S, c, n, T, h float64
	var U, o, x, y, V, W, X, d, Y, Z, aa, ab, z, A, ac, ad int64
	var B int64
	C = m.G0
	b = C - 112
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if D != 72 {
		goto e
	}
	S = *(*float64)(unsafe.Add(a, uint32(l1)))
	i = base.I32_trunc_sat_f64_u(S)
	c = *(*float64)(unsafe.Add(a, uint32(l2)))
	p = base.F64_gt(c, float64(-2.147483649e+09)) & base.F64_lt(c, float64(2.147483648e+09))
	if p != 1 {
		goto h
	}
	e = base.I32_trunc_sat_f64_s(c)
i:
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	f = s + i
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(E) <= uint32(e) {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(F) <= uint32(e) {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+4))
	U = *(*int64)(unsafe.Add(a, uint32(s+G+e<<3)))
	if U == 0 {
		goto b
	}
	if p == 0 {
		goto j
	}
	j = base.I32_trunc_sat_f64_s(c)
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	k = t + i
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(H) <= uint32(j) {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(I) <= uint32(j) {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int64)(unsafe.Add(a, uint32(t+J+j<<3))) = 0
a:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	m.G0 = b + 112
	return
e:
	n = *(*float64)(unsafe.Add(a, uint32(l2)))
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(o) != 7 {
		h = n
		d = o
		goto f
	}
	if base.I32_trunc_sat_f64_u(n) == 0 {
		h = n
		d = o
		goto f
	}
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	y = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	Fn795(m, b+80, b+64, b+48)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+80))
	X = *(*int64)(unsafe.Add(a, uint32(b)+88))
	h = T
	d = X
f:
	w = base.I32_wrap_i64(d)
	if w != 5 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = h
d:
	z = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	Fn511(m, b+80, b+16, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	goto a
h:
	if base.F64_lt(c, float64(0)) != 0 {
		goto l
	}
	q = 2147483647
m:
	if base.F64_ne(c, c) != 0 {
		goto n
	}
	r = q
o:
	e = r
	goto i
l:
	q = -2147483648
	goto m
n:
	r = 0
	goto o
b:
	O = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if O == 0 {
		goto a
	}
	goto e
j:
	if base.F64_lt(c, float64(0)) != 0 {
		goto p
	}
	u = 2147483647
q:
	if base.F64_ne(c, c) != 0 {
		goto r
	}
	g = u
s:
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	l = v + i
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(K) <= uint32(g) {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(L) <= uint32(g) {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int64)(unsafe.Add(a, uint32(v+N+g<<3))) = 0
g:
	goto a
p:
	u = -2147483648
	goto q
r:
	g = 0
	goto s
c:
	return
k:
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = h
	if w&-129 == 67 {
		Y = *(*int64)(unsafe.Add(a, uint32(b)+104))
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
		Z = *(*int64)(unsafe.Add(a, uint32(b)+96))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = Z
		goto d
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	Fn694(m, b+80, b+32)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	goto d
	goto d
}
func Fn512(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, r, s, t, u, v, w, x, y, z, A, B, C, D, E, c int64
	var F, G, g, H, I int64
	var J, b, e, l, n, K, L, N, O, P, Q, h, R, S, T, f int32
	var i, U int32
	var V, W, X, d, o, p, q, j float64
	k = 0
	J = m.G0
	b = J - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = k
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e&-129 == 67 {
		goto c
	}
	if e < 6 {
		goto c
	}
	V = *(*float64)(unsafe.Add(a, uint32(l1)))
	l = base.I32_trunc_sat_f64_u(V)
	n = 0
	if base.B2i32(e == 7)&base.B2i32(l == n) == n {
		goto f
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
d:
	m.G0 = b + 160
	return
f:
	if e != 72 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	L = *(*int32)(unsafe.Add(a, uint32(K+l)+12))
	if L != 0 {
		goto h
	}
	Fn714(m, b+128, 72)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	u = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	Fn789(m, b+144, b+48, b+32)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
i:
	z = *(*int64)(unsafe.Add(a, uint32(b)+152))
	W = *(*float64)(unsafe.Add(a, uint32(b)+144))
	c = z
	d = W
j:
	if base.I32_wrap_i64(c) != 0 {
		goto k
	}
	if base.I32_trunc_sat_f64_u(d) == 0 {
		goto l
	}
k:
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	if 1 < uint64(c+-1) {
		goto m
	}
	o = float64(0)
	i = base.F64_gt(d, o) | base.F64_lt(d, o)
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(i)
	goto d
g:
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = B
	C = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	D = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	Fn789(m, b+128, b+112, b+96)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+136))
	X = *(*float64)(unsafe.Add(a, uint32(b)+128))
	c = E
	d = X
	goto j
h:
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	x = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	y = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	Fn789(m, b+144, b+80, b+64)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		goto i
	}
a:
	return
l:
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	Fn737(m, l0, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto d
m:
	if base.B2i32(c == 0) != 0 {
		i = 0
		goto e
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	h = b + 16
	g = *(*int64)(unsafe.Add(a, uint32(h)+8))
	if g != 1 {
		goto n
	}
	p = *(*float64)(unsafe.Add(a, uint32(h)))
	q = float64(0)
	f = base.F64_gt(p, q) | base.F64_lt(p, q)
b:
	i = f
	goto e
n:
	j = *(*float64)(unsafe.Add(a, uint32(h)))
	if g&-129 == 67 {
		R = 0
		S = *(*int32)(unsafe.Add(a, _consts[1]))
		T = *(*int32)(unsafe.Add(a, uint32(S+base.I32_trunc_sat_f64_u(j))))
		f = base.B2i32(T != R)
		goto b
	}
	if g == 4 {
		f = base.F64_ne(j, float64(0))
		goto b
	}
	f = base.B2i32(base.I32_trunc_sat_f64_u(j) != 0)
	goto b
}
func Fn528(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	t = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	Fn807(m, b+112, b+48, b+32, 132808088)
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
	B = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn799(m, b+96, b+16)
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
	Fn1758(m, 42, 5632)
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
	Fn714(m, b+112, k)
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
	Fn797(m, b+112, b)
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
func Fn535(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, s, c, t, f, u, d, g, v, w, h, i, j, k int32
	var x, y, z int32
	var l, n, A, B, e, C, D, E, F, G, o, H, I, J, K, L int64
	var N, O, P int64
	var Q, p, R float64
	q = m.G0
	b = q - 192
	m.G0 = b
	l = 4674204249582731264
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	Fn832(m, b+176, b+128, b+112)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if base.I32_wrap_i64(e) != 6 {
		goto d
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+176))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	C = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn1159(m, b+144, b+32, b+16, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+144))
	o = *(*int64)(unsafe.Add(a, uint32(b)+152))
	c = base.I32_wrap_i64(o)
	if c != 7 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(p) == 0 {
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
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*float64)(unsafe.Add(a, uint32(l0))) = p
c:
	m.G0 = b + 192
	return
a:
	return
g:
	Fn1758(m, 42, 31080)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn1758(m, 42, 31008)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t != 9 {
		goto g
	}
	f = 0
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	R = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = u + base.I32_trunc_sat_f64_u(R)
	g = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if v == f {
		goto h
	}
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
	Fn767(m, l0, b+96, b+80, 0, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto c
h:
	if g&33 == 0 {
		k = f
		goto i
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	i = 0
	if i < h {
		goto j
	}
	j = i
k:
	k = j
i:
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
	Fn855(m, l0, b+64, b+48, 0, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
j:
	j = h
	goto k
}
func Fn536(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, j, k, u, v, f, w, x, y, z, A, B, l, C, D, n int64
	var d, o, p, q, E, F int64
	var G, b, H, g, r, I, e, J, c, s, K, t, h, L, N, O int32
	var P, Q, R, S, T int32
	var U, V, W, X, Y, Z float64
	i = 0
	G = m.G0
	b = G - 160
	m.G0 = b
	j = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	Fn832(m, b+144, b+80, b+64)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+144))
	g = base.I32_trunc_sat_f64_u(U)
	f = int64(*(*uint32)(unsafe.Add(a, uint32(b)+152)))
	if f != 0 {
		goto e
	}
	if g != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4678109714884591616
c:
	m.G0 = b + 160
	return
a:
	return
i:
	Fn1758(m, 42, 56424)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn1758(m, 42, 56376)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	r = base.I32_wrap_i64(f)
	if r&-129 == 67 {
		goto d
	}
	if r < 6 {
		goto d
	}
	if base.B2i32(f == 7)&base.B2i32(g == 0) != 0 {
		goto d
	}
	if f != 6 {
		goto f
	}
	if g != 57312 {
		goto f
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	Fn993(m, b+96, b+48)
	a = m.M
	V = *(*float64)(unsafe.Add(a, uint32(b)+96))
	if base.I32_trunc_sat_f64_u(V) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4678109714884591616
		goto c
	}
f:
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	A = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	Fn789(m, b+128, b+32, b+16)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if l == 0 {
		goto j
	}
	if l != 7 {
		goto g
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+128))
	if base.I32_trunc_sat_f64_u(W) != 0 {
		goto g
	}
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4678109714884591616
	goto c
g:
	C = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	e = b + 96
	J = m.G0
	c = J - 48
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if s == 6 {
		goto k
	}
	if s != 33 {
		goto l
	}
	K = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	X = *(*float64)(unsafe.Add(a, uint32(b)))
	h = t + base.I32_trunc_sat_f64_u(X)
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if L == K {
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if N != 0 {
		goto n
	}
m:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = n
b:
	p = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = p
	q = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(c))) = q
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = p
	Fn726(m, e, c)
	a = m.M
h:
	m.G0 = c + 48
	Z = *(*float64)(unsafe.Add(a, uint32(b)+96))
	if base.F64_eq(Z, float64(0)) != 0 {
		goto i
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto c
k:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	Y = *(*float64)(unsafe.Add(a, uint32(b)))
	Q = *(*int32)(unsafe.Add(a, uint32(P+base.I32_trunc_sat_f64_u(Y))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[83]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(R)>>4) & 1)
	goto h
l:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto h
n:
	O = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = *(*int64)(unsafe.Add(a, uint32(t+O)))
	if d == 0 {
		o = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = o
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = o
		goto b
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
		goto b
	}
	if d&4398046511104 != 0 {
		Fn1739(m, c+32, d)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto b
}
func Fn553(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, c, e, f, p, g, h, q, r, i, s, j, t, u int32
	var v, w, d float64
	var x, y, k, z, A, B, C, D, l, E, F, G, H, I int64
	n = m.G0
	b = n - 160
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
	m.G0 = b + 160
	return
d:
	Fn1758(m, 42, 37904)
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
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 12
	f = base.I32_trunc_sat_f64_u(w)
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(f)
	p = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(g+f)+8))
	if h == p {
		goto g
	}
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	q = Fn699(m, b+96)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	k = 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	z = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_s(q)
	A = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	D = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	i = Fn700(m, b+80, b+64, b+48)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if i != -1 {
		goto h
	}
g:
	d = float64(0)
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	goto f
h:
	j = *(*int32)(unsafe.Add(a, uint32(g+h+i<<2)))
	if j != 0 {
		goto i
	}
	d = float64(0)
	goto c
a:
	return
i:
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_s(j + -1)
	E = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	I = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	Fn701(m, b+128, b+32, b+16, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = float64(1)
	goto c
}
func Fn577(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var X, b, z, Y, Z, aa, ab, n, e, f, A, B, ac, C, D, o int32
	var i, ad, ae, af, ag, g, E, F, p, q, j, k, l, ah, G, ai int32
	var H, aj, ak, r, s, I, t, u, J, al, K, L, v, N, am, O int32
	var P, an, ao, ap int32
	var aq, ar, as, c, Q, w, R, S, at, au, h, x, T, U, d, V float64
	var W, y float64
	var av, aw, ax, ay, az, aA, aB, aC, aD int64
	X = m.G0
	b = X - 48
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch z {
	case 0:
		goto i
	case 1, 2, 3, 4, 5, 6:
		goto d
	case 7:
		goto j
	default:
	}
	if z == 67 {
		goto e
	}
d:
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if av&4294967167 != 67 {
		goto k
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ax
l:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aB
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ab != 195 {
		goto e
	}
	ar = *(*float64)(unsafe.Add(a, uint32(l1)))
	n = base.I32_trunc_sat_f64_u(ar)
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	f = *(*int32)(unsafe.Add(a, uint32(e+n)))
	A = f << 1
	B = A + 6
	if uint32(B) < 8193 {
		goto m
	}
	ac = Fn1760(m, B, 67)
	a = m.M
	g = ac
f:
	*(*int32)(unsafe.Add(a, uint32(e+g))) = f
	if f == 0 {
		goto g
	}
	E = f & 3
	if uint32(f) < 4 {
		s = 0
		goto n
	}
	F = 0
	p = g
	q = n
o:
	j = e + p
	k = 4
	l = e + q
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l+k))))
	*(*uint16)(unsafe.Add(a, uint32(j+k))) = uint16(ah)
	G = 6
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l+5))))
	*(*uint16)(unsafe.Add(a, uint32(j+G))) = uint16(ai)
	H = 8
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l+G))))
	*(*uint16)(unsafe.Add(a, uint32(j+H))) = uint16(aj)
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l+7))))
	*(*uint16)(unsafe.Add(a, uint32(j+10))) = uint16(ak)
	r = F + k
	if f&-4 != r {
		F = r
		p = p + H
		q = q + k
		goto o
	}
	if E == 0 {
		goto g
	}
	s = r
n:
	I = 4
	t = s + n + e + I
	u = g + s<<1 + e + I
	J = E
p:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(al)
	K = J + -1
	if K != 0 {
		t = t + 1
		u = u + 2
		J = K
		goto p
	}
g:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_u(g)
e:
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	as = *(*float64)(unsafe.Add(a, uint32(l1)))
	v = base.I32_trunc_sat_f64_u(as)
	N = *(*int32)(unsafe.Add(a, uint32(L+v)))
	am = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if am != 1 {
		goto b
	}
	c = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_ge(c, float64(0)) == 0 {
		goto b
	}
	if base.F64_lt(c, base.F64_convert_i32_s(N)) == 0 {
		goto b
	}
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto q
	}
	P = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
r:
	S = base.F64_convert_i32_s(P)
	W = base.F64_add(base.F64_add(S, S), base.F64_convert_i32_u(v))
s:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(L+base.I32_trunc_sat_f64_u(W))+4)))
	y = base.F64_convert_i32_u(ap)
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = y
	m.G0 = b + 48
	return
j:
	aq = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aq) != 0 {
		goto d
	}
	Fn1758(m, 42, 30600)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn1758(m, 42, 30600)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
k:
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = az
	Fn694(m, b+32, b+16)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto l
m:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(A+13)>>3))+uint32(_consts[84]))))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[5]))))
	o = C * 12
	i = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[6])))
	ad = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[7])))
	if !(uint32(ad) <= uint32(i)) {
		*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[6]))) = i + D
		ae = *(*int32)(unsafe.Add(a, _consts[8]))
		af = 67
		*(*uint8)(unsafe.Add(a, uint32(ae+int32(uint32(i)>>4)))) = uint8(af)
		g = i
		goto f
	}
	ag = Fn1760(m, D, 67)
	a = m.M
	g = ag
	goto f
b:
	an = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if an != 1 {
		goto t
	}
	at = *(*float64)(unsafe.Add(a, uint32(l2)))
	h = at
u:
	x = float64(0)
	if base.F64_gt(h, x)|base.F64_lt(h, x) != 1 {
		d = x
		goto c
	}
	if base.F64_ne(base.F64_abs(h), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto v
	}
	d = h
c:
	V = math.Float64frombits(uint64(0x7ff8000000000000))
	if base.F64_lt(d, float64(0)) != 0 {
		y = V
		goto h
	}
	if base.F64_ge(d, base.F64_convert_i32_s(N)) != 0 {
		y = V
		goto h
	}
	W = base.F64_add(base.F64_add(d, d), base.F64_convert_i32_u(v))
	goto s
q:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		O = 0
		goto w
	}
	Q = float64(4.294967296e+09)
	w = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), Q)), c)
	if base.F64_lt(w, float64(0)) != 0 {
		goto x
	}
	R = w
y:
	O = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(R))
w:
	P = O
	goto r
x:
	R = base.F64_add(w, Q)
	goto y
t:
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aD
	Fn477(m, b+32, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+32))
	h = au
	goto u
v:
	T = float64(0)
	U = base.F64_trunc(h)
	if base.F64_eq(U, T) != 0 {
		d = T
		goto c
	}
	d = U
	goto c
}
func Fn604(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var S, T, b, v, k, o, p, w, q, f, U, V, W, x, X, y int32
	var l, Y, c, z, Z, r, A, B, s, C, D, aa, ab, ac, d, E int32
	var F int32
	var ad, G, g, h, H, I, i, J, ae, K, L, n, N, t float64
	var e, O, P, af, ag, ah, ai, aj, u, ak, Q, j, al, am, an, R int64
	_ = Z
	S = 0
	T = m.G0
	b = T - 64
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	ad = *(*float64)(unsafe.Add(a, uint32(l1)))
	k = v + base.I32_trunc_sat_f64_u(ad)
	o = *(*int32)(unsafe.Add(a, uint32(k)))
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
	p = S
	G = math.Float64frombits(uint64(0xfff0000000000000))
	w = 0
j:
	q = v + p<<3
	f = p
	g = G
k:
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(U) <= uint32(f) {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(V) <= uint32(f) {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e = *(*int64)(unsafe.Add(a, uint32(q+W)))
	if e == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(e) {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
c:
	P = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
	af = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = af
	if base.I32_wrap_i64(P) != 1 {
		goto m
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
n:
	h = *(*float64)(unsafe.Add(a, uint32(b)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = h
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	ak = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	y = 32
	l = b + y
	Y = m.G0
	c = Y - y
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	Q = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	if Q == u {
		goto o
	}
	H = float64(0)
p:
	*(*float64)(unsafe.Add(a, uint32(l))) = H
	if Q != 1 {
		goto q
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)))
	j = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = j
	al = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c))) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = an
	z = Fn1863(m, c+16, c)
	a = m.M
	if z != 2 {
		d = z
		goto a
	}
	Z = base.B2i32(base.I32_wrap_i64(j) == 2)
	if base.I32_wrap_i64(j) == 2 {
		goto r
	}
	i = I
s:
	if base.I32_wrap_i64(j) == 2 {
		goto t
	}
	R = j
u:
	r = base.I32_wrap_i64(R)
	A = r & -129
	if A != 67 {
		goto e
	}
	if r != 1 {
		goto e
	}
	if base.F64_eq(i, float64(0)) != 0 {
		goto v
	}
	d = 0
a:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	if d != 0 {
		goto w
	}
	J = float64(1)
x:
	*(*float64)(unsafe.Add(a, uint32(l))) = J
q:
	m.G0 = c + 32
	ae = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if base.F64_ne(ae, float64(0)) != 0 {
		goto y
	}
	if base.F64_gt(h, g) != 0 {
		n = h
		goto f
	}
	if base.F64_ne(h, float64(0)) != 0 {
		goto g
	}
	if base.F64_ne(g, float64(0)) != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 1
	K = float64(1)
	L = base.F64_div(K, h)
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = L
	if base.F64_gt(L, base.F64_div(K, g)) != 0 {
		n = h
		goto f
	}
g:
	n = g
f:
	E = f + 1
	if o != E {
		q = q + 8
		f = E
		g = n
		goto k
	}
	if w&1 != 0 {
		goto z
	}
	N = n
A:
	t = N
	goto d
B:
	t = math.Float64frombits(uint64(0x7ff8000000000000))
	goto d
y:
	F = 1
	if base.B2i32(o+-1 == f) == 0 {
		p = f + F
		G = g
		w = F
		goto j
	}
	goto B
b:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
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
	ai = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	Fn477(m, b+32, b+16)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		goto n
	}
	return
o:
	H = float64(1)
	goto p
r:
	i = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(I))
	goto s
h:
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+D)))
	d = base.B2i32(ac == aa)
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
	if base.F64_ne(i, float64(0)) != 0 {
		d = s
		goto a
	}
	C = base.I32_trunc_sat_f64_u(i)
	if C != 0 {
		D = C
		goto h
	}
	d = 1
	goto a
t:
	R = 1
	goto u
v:
	B = base.I32_trunc_sat_f64_u(i)
	if B != 0 {
		D = B
		goto h
	}
	d = 1
	goto a
w:
	J = float64(0)
	goto x
z:
	N = math.Float64frombits(uint64(0x7ff8000000000000))
	goto A
}
func Fn605(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var S, T, b, v, k, o, p, w, q, f, U, V, W, x, X, y int32
	var l, Y, c, z, Z, r, A, B, s, C, D, aa, ab, ac, d, E int32
	var F int32
	var ad, G, g, h, H, I, i, J, ae, K, L, n, N, t float64
	var e, O, P, af, ag, ah, ai, aj, u, ak, Q, j, al, am, an, R int64
	_ = Z
	S = 0
	T = m.G0
	b = T - 64
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	ad = *(*float64)(unsafe.Add(a, uint32(l1)))
	k = v + base.I32_trunc_sat_f64_u(ad)
	o = *(*int32)(unsafe.Add(a, uint32(k)))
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
	p = S
	G = math.Float64frombits(uint64(0x7ff0000000000000))
	w = 0
j:
	q = v + p<<3
	f = p
	g = G
k:
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(U) <= uint32(f) {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(V) <= uint32(f) {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e = *(*int64)(unsafe.Add(a, uint32(q+W)))
	if e == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(e) {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
c:
	P = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
	af = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = af
	if base.I32_wrap_i64(P) != 1 {
		goto m
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
n:
	h = *(*float64)(unsafe.Add(a, uint32(b)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = h
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	ak = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	y = 32
	l = b + y
	Y = m.G0
	c = Y - y
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	Q = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	if Q == u {
		goto o
	}
	H = float64(0)
p:
	*(*float64)(unsafe.Add(a, uint32(l))) = H
	if Q != 1 {
		goto q
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)))
	j = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = j
	al = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c))) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = an
	z = Fn1863(m, c+16, c)
	a = m.M
	if z != 2 {
		d = z
		goto a
	}
	Z = base.B2i32(base.I32_wrap_i64(j) == 2)
	if base.I32_wrap_i64(j) == 2 {
		goto r
	}
	i = I
s:
	if base.I32_wrap_i64(j) == 2 {
		goto t
	}
	R = j
u:
	r = base.I32_wrap_i64(R)
	A = r & -129
	if A != 67 {
		goto e
	}
	if r != 1 {
		goto e
	}
	if base.F64_eq(i, float64(0)) != 0 {
		goto v
	}
	d = 0
a:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	if d != 0 {
		goto w
	}
	J = float64(1)
x:
	*(*float64)(unsafe.Add(a, uint32(l))) = J
q:
	m.G0 = c + 32
	ae = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if base.F64_ne(ae, float64(0)) != 0 {
		goto y
	}
	if base.F64_lt(h, g) != 0 {
		n = h
		goto f
	}
	if base.F64_ne(h, float64(0)) != 0 {
		goto g
	}
	if base.F64_ne(g, float64(0)) != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 1
	K = float64(1)
	L = base.F64_div(K, h)
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = L
	if base.F64_lt(L, base.F64_div(K, g)) != 0 {
		n = h
		goto f
	}
g:
	n = g
f:
	E = f + 1
	if o != E {
		q = q + 8
		f = E
		g = n
		goto k
	}
	if w&1 != 0 {
		goto z
	}
	N = n
A:
	t = N
	goto d
B:
	t = math.Float64frombits(uint64(0x7ff8000000000000))
	goto d
y:
	F = 1
	if base.B2i32(o+-1 == f) == 0 {
		p = f + F
		G = g
		w = F
		goto j
	}
	goto B
b:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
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
	ai = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	Fn477(m, b+32, b+16)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		goto n
	}
	return
o:
	H = float64(1)
	goto p
r:
	i = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(I))
	goto s
h:
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+D)))
	d = base.B2i32(ac == aa)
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
	if base.F64_ne(i, float64(0)) != 0 {
		d = s
		goto a
	}
	C = base.I32_trunc_sat_f64_u(i)
	if C != 0 {
		D = C
		goto h
	}
	d = 1
	goto a
t:
	R = 1
	goto u
v:
	B = base.I32_trunc_sat_f64_u(i)
	if B != 0 {
		D = B
		goto h
	}
	d = 1
	goto a
w:
	J = float64(0)
	goto x
z:
	N = math.Float64frombits(uint64(0x7ff8000000000000))
	goto A
}
func Fn607(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Y, b, s, t, Z, aa, ab, u, ac, l, g, ad, c, v, ae, n int32
	var w, x, o, y, z, af, ag, ah, d, ai, e, A, aj, p, B, C int32
	var q, D, E, ak, al, am, f int32
	var F, G, r, an, H, ao, I, J, K, L, h, N, ap, O, P, i float64
	var Q float64
	var R, S, aq, ar, as, at, T, au, av, aw, ax, ay, az, aA, U, j int64
	var aB, aC, aD, V, aE, aF, W, k, aG, aH, aI, X int64
	_, _ = ae, aj
	Y = m.G0
	b = Y - 112
	m.G0 = b
	F = *(*float64)(unsafe.Add(a, uint32(l1)))
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	G = *(*float64)(unsafe.Add(a, uint32(l2)))
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if S != 1 {
		goto m
	}
	if R != 1 {
		goto c
	}
	if base.F64_ne(F, G) != 0 {
		goto c
	}
e:
	r = *(*float64)(unsafe.Add(a, uint32(l1)))
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if T != 1 {
		goto n
	}
	if base.F64_eq(r, float64(0)) != 0 {
		H = r
		goto f
	}
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
d:
	m.G0 = b + 112
	return
c:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ac != 1 {
		goto h
	}
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aA
	l = b + 96
	g = b + 16
	ad = m.G0
	c = ad - 32
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	U = int64(*(*uint32)(unsafe.Add(a, uint32(g)+8)))
	if U == 1 {
		goto o
	}
	K = float64(0)
p:
	*(*float64)(unsafe.Add(a, uint32(l))) = K
	if U != 1 {
		goto q
	}
	L = *(*float64)(unsafe.Add(a, uint32(g)))
	j = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = j
	aB = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aD
	v = Fn1863(m, c+16, c)
	a = m.M
	if v != 2 {
		d = v
		goto a
	}
	ae = base.B2i32(base.I32_wrap_i64(j) == 2)
	if base.I32_wrap_i64(j) == 2 {
		goto r
	}
	h = L
s:
	if base.I32_wrap_i64(j) == 2 {
		goto t
	}
	V = j
u:
	n = base.I32_wrap_i64(V)
	w = n & -129
	if w != 67 {
		goto i
	}
	if n != 1 {
		goto i
	}
	if base.F64_eq(h, float64(0)) != 0 {
		goto v
	}
	d = 0
a:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	if d != 0 {
		goto w
	}
	N = float64(1)
x:
	*(*float64)(unsafe.Add(a, uint32(l))) = N
q:
	m.G0 = c + 32
	ap = *(*float64)(unsafe.Add(a, uint32(b)+96))
	if base.F64_eq(ap, float64(0)) != 0 {
		goto h
	}
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aF
	ai = m.G0
	e = ai - 32
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	W = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	if W == 1 {
		goto y
	}
	O = float64(0)
z:
	*(*float64)(unsafe.Add(a, uint32(l0))) = O
	if W != 1 {
		goto A
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)))
	k = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = k
	aG = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(e))) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aI
	A = Fn1863(m, e+16, e)
	a = m.M
	if A != 2 {
		f = A
		goto b
	}
	aj = base.B2i32(base.I32_wrap_i64(k) == 2)
	if base.I32_wrap_i64(k) == 2 {
		goto B
	}
	i = P
C:
	if base.I32_wrap_i64(k) == 2 {
		goto D
	}
	X = k
E:
	p = base.I32_wrap_i64(X)
	B = p & -129
	if B != 67 {
		goto j
	}
	if p != 1 {
		goto j
	}
	if base.F64_eq(i, float64(0)) != 0 {
		goto F
	}
	f = 0
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if f != 0 {
		goto G
	}
	Q = float64(1)
H:
	*(*float64)(unsafe.Add(a, uint32(l0))) = Q
A:
	m.G0 = e + 32
	goto d
m:
	s = base.I32_wrap_i64(R)
	t = base.I32_wrap_i64(S)
	if t&-129 != 67 {
		goto I
	}
	if s&-129 == 67 {
		goto J
	}
I:
	if t != s {
		goto c
	}
	if base.I32_trunc_sat_f64_u(F) == base.I32_trunc_sat_f64_u(G) {
		goto e
	}
	goto c
J:
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = at
	Z = Fn1850(m, b+80, b+64)
	a = m.M
	if Z == 0 {
		goto c
	}
	goto e
f:
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aw == 1 {
		u = l2
		goto K
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ay
	Fn489(m, b+96, b+32)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto L
	}
	u = b + 96
K:
	ao = *(*float64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	I = float64(1)
	if base.F64_eq(base.F64_div(float64(1), H), base.F64_div(I, ao)) != 0 {
		goto M
	}
	J = float64(0)
N:
	*(*float64)(unsafe.Add(a, uint32(l0))) = J
	goto d
n:
	if base.I32_wrap_i64(T) != 1 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(r) != 0 {
		goto g
	}
	au = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = av
	Fn489(m, b+96, b+48)
	a = m.M
	aa = m.ExcPending
	if aa == 0 {
		an = *(*float64)(unsafe.Add(a, uint32(b)+96))
		H = an
		goto f
	}
L:
	return
M:
	J = I
	goto N
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
o:
	K = float64(1)
	goto p
r:
	h = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(L))
	goto s
k:
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+z)))
	d = base.B2i32(ah == af)
	goto a
i:
	o = 0
	if n != 1 {
		d = o
		goto a
	}
	if w != 67 {
		d = o
		goto a
	}
	if base.F64_ne(h, float64(0)) != 0 {
		d = o
		goto a
	}
	y = base.I32_trunc_sat_f64_u(h)
	if y != 0 {
		z = y
		goto k
	}
	d = 1
	goto a
t:
	V = 1
	goto u
v:
	x = base.I32_trunc_sat_f64_u(h)
	if x != 0 {
		z = x
		goto k
	}
	d = 1
	goto a
w:
	N = float64(0)
	goto x
y:
	O = float64(1)
	goto z
B:
	i = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(P))
	goto C
l:
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[1]))
	am = *(*int32)(unsafe.Add(a, uint32(al+E)))
	f = base.B2i32(am == ak)
	goto b
j:
	q = 0
	if p != 1 {
		f = q
		goto b
	}
	if B != 67 {
		f = q
		goto b
	}
	if base.F64_ne(i, float64(0)) != 0 {
		f = q
		goto b
	}
	D = base.I32_trunc_sat_f64_u(i)
	if D != 0 {
		E = D
		goto l
	}
	f = 1
	goto b
D:
	X = 1
	goto E
F:
	C = base.I32_trunc_sat_f64_u(i)
	if C != 0 {
		E = C
		goto l
	}
	f = 1
	goto b
G:
	Q = float64(0)
	goto H
}
func Fn612(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, x, S, y, aS, e, f, b, l, T, U, j, V, g, h float64
	var n float64
	var W, X, o, Y, z, Z, aa, ab, A, B, ac, aT, ad, C, aU, ae int32
	var af, p, ag, ah, D, q, E, aV, ai, r, F, aj, ak, al, s, am int32
	var an, ao, ap, G, t, u, aq, ar, H, as, at, v, au, av, aw, ax int32
	var ay, az, aA, aW, aB, aC int32
	var k, I, i, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, J, K int64
	var L, N, aO, aP, O, P, w, Q, aQ, R, aR int64
	c = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto b
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto b
	}
	o = base.I32_trunc_sat_f64_s(c)
n:
	if o < 10 {
		x = float64(1)
		goto o
	}
	Y = o
	z = 1
p:
	Z = z + 1
	d = base.F64_trunc(base.F64_div(base.F64_convert_i32_u(Y), float64(10)))
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto c
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto c
	}
	A = base.I32_trunc_sat_f64_s(d)
q:
	if Z < z {
		goto r
	}
	B = Z
s:
	if 9 < A {
		Y = A
		z = B
		goto p
	}
	x = base.F64_convert_i32_s(B)
o:
	S = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_lt(S, x) != 0 {
		goto t
	}
	y = S
u:
	aS = *(*float64)(unsafe.Add(a, uint32(l0)))
	ac = base.I32_trunc_sat_f64_u(aS)
	aT = 0
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	C = ad + ac
	aU = *(*int32)(unsafe.Add(a, uint32(C)))
	e = base.F64_add(base.F64_convert_i32_u(ac), base.F64_convert_i32_s(aU))
	if base.F64_gt(e, float64(-2.147483649e+09)) == aT {
		goto d
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto d
	}
	p = base.I32_trunc_sat_f64_s(e)
v:
	f = base.F64_add(y, base.F64_convert_i32_s(p))
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto e
	}
	D = base.I32_trunc_sat_f64_s(f)
w:
	if D <= p {
		goto x
	}
	q = o
	E = D
y:
	b = base.F64_convert_i32_s(q)
	if q < 1 {
		goto z
	}
	aV = base.I32_rem_u_s(q, int32(10))
	V = base.F64_convert_i32_u(aV)
A:
	g = base.F64_add(V, float64(48))
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto f
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto f
	}
	aw = base.I32_trunc_sat_f64_s(g)
B:
	*(*uint8)(unsafe.Add(a, uint32(ad+3+E))) = uint8(aw)
	h = base.F64_trunc(base.F64_div(b, float64(10)))
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto g
	}
	az = base.I32_trunc_sat_f64_s(h)
C:
	aA = E + -1
	if p < aA {
		q = az
		E = aA
		goto y
	}
x:
	aW = *(*int32)(unsafe.Add(a, uint32(C)))
	n = base.F64_add(y, base.F64_convert_i32_s(aW))
	if base.F64_gt(n, float64(-1)) == 0 {
		goto h
	}
	if base.F64_lt(n, float64(4.294967296e+09)) == 0 {
		goto h
	}
	aC = base.I32_trunc_sat_f64_u(n)
D:
	*(*int32)(unsafe.Add(a, uint32(C))) = aC
	return 1
b:
	if base.F64_lt(c, float64(0)) != 0 {
		goto E
	}
	W = 2147483647
F:
	if base.F64_ne(c, c) != 0 {
		goto G
	}
	X = W
H:
	o = X
	goto n
E:
	W = -2147483648
	goto F
G:
	X = 0
	goto H
c:
	if base.F64_lt(d, float64(0)) != 0 {
		goto I
	}
	aa = 2147483647
J:
	if base.F64_ne(d, d) != 0 {
		goto K
	}
	ab = aa
L:
	A = ab
	goto q
I:
	aa = -2147483648
	goto J
K:
	ab = 0
	goto L
r:
	B = 2147483647
	goto s
t:
	y = x
	goto u
d:
	if base.F64_lt(e, float64(0)) != 0 {
		goto M
	}
	ae = 2147483647
N:
	if base.F64_ne(e, e) != 0 {
		goto O
	}
	af = ae
P:
	p = af
	goto v
M:
	ae = -2147483648
	goto N
O:
	af = 0
	goto P
e:
	if base.F64_lt(f, float64(0)) != 0 {
		goto Q
	}
	ag = 2147483647
R:
	if base.F64_ne(f, f) != 0 {
		goto S
	}
	ah = ag
T:
	D = ah
	goto w
Q:
	ag = -2147483648
	goto R
S:
	ah = 0
	goto T
z:
	l = float64(10)
	k = base.I64_reinterpret_f64(l)
	I = k << 1
	if I == 0 {
		goto i
	}
	if base.F64_ne(l, l) != 0 {
		goto i
	}
	i = base.I64_reinterpret_f64(b)
	ai = 2047
	r = base.I32_wrap_i64(int64(uint64(i)>>52)) & ai
	if r != ai {
		goto U
	}
i:
	T = base.F64_mul(b, l)
	j = base.F64_div(T, T)
a:
	V = j
	goto A
U:
	aD = i << 1
	if uint64(I) < uint64(aD) {
		goto V
	}
	if aD == I {
		goto W
	}
	U = b
X:
	j = U
	goto a
V:
	F = base.I32_wrap_i64(int64(uint64(k)>>52)) & 2047
	if r != 0 {
		goto Y
	}
	aj = 0
	aE = i << 12
	if aE < 0 {
		s = aj
		goto Z
	}
	aF = aE
	ak = aj
aa:
	al = ak + -1
	aG = aF << 1
	if -1 < aG {
		aF = aG
		ak = al
		goto aa
	}
	s = al
Z:
	aH = i << (uint(base.I64_extend_i32_u(1-s)) % 64)
	if F != 0 {
		aJ = aH
		am = s
		goto j
	}
	aK = aH
	an = s
ab:
	aL = k << 12
	if 0 <= aL {
		goto ac
	}
	G = 0
ad:
	J = k << (uint(base.I64_extend_i32_u(1-G)) % 64)
	K = aK
	t = an
	u = G
ae:
	if t <= u {
		O = K
		H = t
		goto k
	}
	L = K
	aq = t
af:
	N = L - J
	if N <= -1 {
		aO = L
		goto l
	}
	if N != 0 {
		aO = N
		goto l
	}
	j = base.F64_mul(b, float64(0))
	goto a
W:
	U = base.F64_mul(b, float64(0))
	goto X
j:
	J = k&4503599627370495 | 4503599627370496
	K = aJ
	t = am
	u = F
	goto ae
Y:
	aI = i&4503599627370495 | 4503599627370496
	if F == 0 {
		aK = aI
		an = r
		goto ab
	}
	aJ = aI
	am = r
	goto j
ac:
	aM = aL
	ao = 0
ag:
	ap = ao + -1
	aN = aM << 1
	if -1 < aN {
		aM = aN
		ao = ap
		goto ag
	}
	G = ap
	goto ad
k:
	P = O - J
	if P <= -1 {
		w = O
		goto m
	}
	if P != 0 {
		w = P
		goto m
	}
	j = base.F64_mul(b, float64(0))
	goto a
ah:
	O = aP
	H = u
	goto k
l:
	aP = aO << 1
	ar = aq + -1
	if u < ar {
		L = aP
		aq = ar
		goto af
	}
	goto ah
m:
	if 4503599627370495 < uint64(w) {
		R = w
		v = H
		goto ai
	}
	Q = w
	as = H
aj:
	at = as + -1
	aQ = Q << 1
	if uint64(Q) < 2251799813685248 {
		Q = aQ
		as = at
		goto aj
	}
	R = aQ
	v = at
ai:
	if v <= 0 {
		goto ak
	}
	aR = R + -4503599627370496 | base.I64_extend_i32_u(v)<<52
al:
	j = base.F64_reinterpret_i64(aR | i&int64(-9223372036854775807-1))
	goto a
ak:
	aR = int64(uint64(R) >> (uint(base.I64_extend_i32_u(1-v)) % 64))
	goto al
f:
	if base.F64_lt(g, float64(0)) != 0 {
		goto am
	}
	au = 2147483647
an:
	if base.F64_ne(g, g) != 0 {
		goto ao
	}
	av = au
ap:
	aw = av
	goto B
am:
	au = -2147483648
	goto an
ao:
	av = 0
	goto ap
g:
	if base.F64_lt(h, float64(0)) != 0 {
		goto aq
	}
	ax = 2147483647
ar:
	if base.F64_ne(h, h) != 0 {
		goto as
	}
	ay = ax
at:
	az = ay
	goto C
aq:
	ax = -2147483648
	goto ar
as:
	ay = 0
	goto at
h:
	if base.F64_gt(n, float64(0)) != 0 {
		goto au
	}
	aB = 0
av:
	aC = aB
	goto D
au:
	aB = -1
	goto av
}
func Fn619(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var L, b, u, p, v, w, N, x, h, O, i, j, y, e, z, A int32
	var f, q, P, r, s, Q, B, t, C, g, R, S, T, D, E, U int32
	var F, G, V int32
	var W, k, X, l, c, H, Y, n, o float64
	var Z, aa, ab, I, J, ac, ad, ae, af, d, K, ag, ah int64
	L = m.G0
	b = L - 128
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	W = *(*float64)(unsafe.Add(a, uint32(l1)))
	p = u + base.I32_trunc_sat_f64_u(W)
	v = *(*int32)(unsafe.Add(a, uint32(p)))
	if v != -1 {
		t = v
		goto j
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	w = b + 64
	k = float64(0)
	N = 0
	x = *(*int32)(unsafe.Add(a, _consts[1]))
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
		s = y
		goto e
	}
	ab = *(*int64)(unsafe.Add(a, uint32(w)+8))
	e = base.I32_wrap_i64(ab)
	if 83 <= e {
		goto k
	}
	f = 1
c:
	q = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if -1 < q {
		goto l
	}
	if j < i {
		c = k
		goto a
	}
	l = base.F64_floor(base.F64_div(base.F64_convert_i32_s(j-i), base.F64_convert_i32_u(f)))
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto f
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto f
	}
	r = base.I32_trunc_sat_f64_s(l)
m:
	if r < 0 {
		c = k
		goto a
	}
	s = r
e:
	c = base.F64_convert_i32_u(s)
a:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto g
	}
	B = base.I32_trunc_sat_f64_s(c)
n:
	t = B
j:
	H = float64(0)
	if t < 1 {
		o = H
		goto d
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
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	if R <= g {
		n = math.Float64frombits(uint64(0x7ff8000000000000))
		d = I
		goto h
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(p+4+g))))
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
	D = Fn1863(m, b+16, b)
	a = m.M
	if D != 2 {
		F = D
		goto i
	}
	if base.I32_wrap_i64(d) == 2 {
		goto b
	}
	if l2 != 0 {
		goto b
	}
	if d&4294967167 != 67 {
		goto b
	}
	E = base.I32_trunc_sat_f64_u(n)
	if E != 0 {
		goto r
	}
	o = float64(1)
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = b + 128
	return
k:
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
	z = 8
t:
	if e == 89 {
		goto u
	}
	A = z
v:
	f = A
	goto c
s:
	z = 4
	goto t
u:
	A = 2
	goto v
f:
	P = Fn1747(m, l)
	a = m.M
	r = P
	goto m
l:
	if q*f+i <= j {
		s = q
		goto e
	}
	c = k
	goto a
g:
	Q = Fn1747(m, c)
	a = m.M
	B = Q
	goto n
o:
	Fn1758(m, 42, 32008)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	o = H
	goto d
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
	Fn577(m, b+112, b+48, b+32)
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
b:
	G = g + 1
	if t != G {
		g = G
		goto p
	}
	goto x
i:
	if F == 0 {
		goto b
	}
	o = float64(1)
	goto d
r:
	U = *(*int32)(unsafe.Add(a, uint32(u+E)))
	F = base.B2i32(U == 0)
	goto i
}
func Fn621(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aB, c, aC, A, d, e, S, T, aD, U, V, B, n, aE, aF, aG int32
	var aH, f, W, X, C, D, o, p, q, aI, Y, aJ, Z, aK, aL, E int32
	var F, aa, G, H, ab, aM, ac, I, r, J, ad, aN, ae, s, aO, t int32
	var u, af, j, ag, ah, k, K, aP, L, N, aQ, ai, aj, l, ak, al int32
	var v, aR, am, an, O, ao, ap, P, aq, ar, as, Q, R, w, aS, aT int32
	var at, au, av, aw, ax, ay, x int32
	var aU, aV, aW, y, aX, z, b, az, g, aA, h, i float64
	var aY, aZ, a0 int64
	aB = m.G0
	c = aB - 16
	m.G0 = c
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aC != 195 {
		goto l
	}
	aU = *(*float64)(unsafe.Add(a, uint32(l1)))
	A = base.I32_trunc_sat_f64_u(aU)
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	e = *(*int32)(unsafe.Add(a, uint32(d+A)))
	S = e << 1
	T = S + 6
	if uint32(T) < 8193 {
		goto m
	}
	aD = Fn1760(m, T, 67)
	a = m.M
	f = aD
d:
	*(*int32)(unsafe.Add(a, uint32(d+f))) = e
	if e == 0 {
		goto e
	}
	W = e & 3
	if uint32(e) < 4 {
		F = 0
		goto n
	}
	X = 0
	C = f
	D = A
o:
	o = d + C
	p = 4
	q = d + D
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(q+p))))
	*(*uint16)(unsafe.Add(a, uint32(o+p))) = uint16(aI)
	Y = 6
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(q+5))))
	*(*uint16)(unsafe.Add(a, uint32(o+Y))) = uint16(aJ)
	Z = 8
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(q+Y))))
	*(*uint16)(unsafe.Add(a, uint32(o+Z))) = uint16(aK)
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(q+7))))
	*(*uint16)(unsafe.Add(a, uint32(o+10))) = uint16(aL)
	E = X + p
	if e&-4 != E {
		X = E
		C = C + Z
		D = D + p
		goto o
	}
	if W == 0 {
		goto e
	}
	F = E
n:
	aa = 4
	G = F + A + d + aa
	H = f + F<<1 + d + aa
	ab = W
p:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	*(*uint16)(unsafe.Add(a, uint32(H))) = uint16(aM)
	ac = ab + -1
	if ac != 0 {
		G = G + 1
		H = H + 2
		ab = ac
		goto p
	}
e:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_u(f)
l:
	aV = *(*float64)(unsafe.Add(a, uint32(l0)))
	I = base.I32_trunc_sat_f64_u(aV)
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	aW = *(*float64)(unsafe.Add(a, uint32(l1)))
	J = base.I32_trunc_sat_f64_u(aW)
	ad = *(*int32)(unsafe.Add(a, uint32(r+J)))
	if ad != -1 {
		aj = ad
		goto q
	}
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aZ
	y = float64(0)
	aN = 0
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	aX = *(*float64)(unsafe.Add(a, uint32(c)))
	s = ae + base.I32_trunc_sat_f64_u(aX)
	aO = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	u = *(*int32)(unsafe.Add(a, uint32(ae+(aO-t)+-4)))
	if u < aN {
		b = y
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	if -1 < af {
		N = af
		goto f
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	j = base.I32_wrap_i64(a0)
	if 83 <= j {
		goto r
	}
	k = 1
b:
	K = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if -1 < K {
		goto s
	}
	if u < t {
		b = y
		goto a
	}
	z = base.F64_floor(base.F64_div(base.F64_convert_i32_s(u-t), base.F64_convert_i32_u(k)))
	if base.F64_gt(z, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(z, float64(2.147483648e+09)) == 0 {
		goto g
	}
	L = base.I32_trunc_sat_f64_s(z)
t:
	if L < 0 {
		b = y
		goto a
	}
	N = L
f:
	b = base.F64_convert_i32_u(N)
a:
	if base.F64_gt(b, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(b, float64(2.147483648e+09)) == 0 {
		goto h
	}
	ai = base.I32_trunc_sat_f64_s(b)
u:
	aj = ai
q:
	if uint32(I) < 2147483647 {
		goto v
	}
	l = 2147483647
w:
	az = base.F64_convert_i32_s(aj)
	g = base.F64_add(az, az)
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto i
	}
	v = base.I32_trunc_sat_f64_s(g)
x:
	aR = *(*int32)(unsafe.Add(a, uint32(r+I)))
	aA = base.F64_convert_i32_s(aR)
	h = base.F64_sub(base.F64_add(base.F64_add(aA, aA), base.F64_convert_i32_u(l)), base.F64_convert_i32_s(v))
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto j
	}
	O = base.I32_trunc_sat_f64_s(h)
y:
	ao = -1
	ap = l2 << 1
	P = l + ap
	if O < P {
		x = ao
		goto c
	}
	aq = 2147483647
	if uint32(J) < uint32(aq) {
		goto z
	}
	ar = aq
A:
	as = 4
	Q = l + ap + r + as
	R = P
B:
	if v < 1 {
		au = P
		goto C
	}
	w = 0
D:
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(Q+w))))
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(ar+r+as+w))))
	if aS != aT {
		goto E
	}
	at = w + 2
	if at < v {
		w = at
		goto D
	}
	au = R
C:
	i = base.F64_mul(base.F64_convert_i32_s(au-l), float64(0.5))
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto k
	}
	x = base.I32_trunc_sat_f64_s(i)
c:
	m.G0 = c + 16
	return x
m:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(S+13)>>3))+uint32(_consts[84]))))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(U<<1)+uint32(_consts[5]))))
	B = U * 12
	n = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[6])))
	aE = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[7])))
	if !(uint32(aE) <= uint32(n)) {
		*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[6]))) = n + V
		aF = *(*int32)(unsafe.Add(a, _consts[8]))
		aG = 67
		*(*uint8)(unsafe.Add(a, uint32(aF+int32(uint32(n)>>4)))) = uint8(aG)
		f = n
		goto d
	}
	aH = Fn1760(m, V, 67)
	a = m.M
	f = aH
	goto d
r:
	if !(85 <= uint32(j)) {
		k = 2
		goto b
	}
	if !(87 <= uint32(j)) {
		k = 4
		goto b
	}
	if j == 90 {
		goto F
	}
	ag = 8
G:
	if j == 89 {
		goto H
	}
	ah = ag
I:
	k = ah
	goto b
F:
	ag = 4
	goto G
H:
	ah = 2
	goto I
g:
	aP = Fn1747(m, z)
	a = m.M
	L = aP
	goto t
s:
	if K*k+t <= u {
		N = K
		goto f
	}
	b = y
	goto a
h:
	aQ = Fn1747(m, b)
	a = m.M
	ai = aQ
	goto u
v:
	l = I
	goto w
i:
	if base.F64_lt(g, float64(0)) != 0 {
		goto J
	}
	ak = 2147483647
K:
	if base.F64_ne(g, g) != 0 {
		goto L
	}
	al = ak
M:
	v = al
	goto x
J:
	ak = -2147483648
	goto K
L:
	al = 0
	goto M
j:
	if base.F64_lt(h, float64(0)) != 0 {
		goto N
	}
	am = 2147483647
O:
	if base.F64_ne(h, h) != 0 {
		goto P
	}
	an = am
Q:
	O = an
	goto y
N:
	am = -2147483648
	goto O
P:
	an = 0
	goto Q
z:
	ar = J
	goto A
R:
	x = ao
	goto c
E:
	ax = 2
	ay = R + ax
	if ay <= O {
		Q = Q + ax
		R = ay
		goto B
	}
	goto R
k:
	if base.F64_lt(i, float64(0)) != 0 {
		goto S
	}
	av = 2147483647
T:
	if base.F64_ne(i, i) != 0 {
		goto U
	}
	aw = av
V:
	x = aw
	goto c
S:
	av = -2147483648
	goto T
U:
	aw = 0
	goto V
}
func Fn627(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Q, b, w, R, S, T, U, n, d, e, x, y, V, z, A, o int32
	var i, W, X, Y, Z, f, B, C, p, q, j, k, l, aa, D, ab int32
	var E, ac, ad, r, s, F, t, u, G, ae, H, af, ag, v, ah, I int32
	var ai, aj, J, K, g, ak int32
	var al, am, an, ao, ap, h, L, N, c, O float64
	var aq, ar, as, at, au, av, aw, P, ax, ay, az, aA, aB, aC, aD, aE int64
	var aF, aG int64
	Q = m.G0
	b = Q - 96
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch w {
	case 0:
		goto h
	case 1, 2, 3, 4, 5, 6:
		goto c
	case 7:
		goto i
	default:
	}
	if w == 67 {
		goto d
	}
c:
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aq&4294967167 != 67 {
		goto j
	}
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = as
k:
	av = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aw
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if U != 195 {
		goto d
	}
	am = *(*float64)(unsafe.Add(a, uint32(l1)))
	n = base.I32_trunc_sat_f64_u(am)
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	e = *(*int32)(unsafe.Add(a, uint32(d+n)))
	x = e << 1
	y = x + 6
	if uint32(y) < 8193 {
		goto l
	}
	V = Fn1760(m, y, 67)
	a = m.M
	f = V
e:
	*(*int32)(unsafe.Add(a, uint32(d+f))) = e
	if e == 0 {
		goto f
	}
	B = e & 3
	if uint32(e) < 4 {
		s = 0
		goto m
	}
	C = 0
	p = f
	q = n
n:
	j = d + p
	k = 4
	l = d + q
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l+k))))
	*(*uint16)(unsafe.Add(a, uint32(j+k))) = uint16(aa)
	D = 6
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l+5))))
	*(*uint16)(unsafe.Add(a, uint32(j+D))) = uint16(ab)
	E = 8
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l+D))))
	*(*uint16)(unsafe.Add(a, uint32(j+E))) = uint16(ac)
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l+7))))
	*(*uint16)(unsafe.Add(a, uint32(j+10))) = uint16(ad)
	r = C + k
	if e&-4 != r {
		C = r
		p = p + E
		q = q + k
		goto n
	}
	if B == 0 {
		goto f
	}
	s = r
m:
	F = 4
	t = s + n + d + F
	u = f + s<<1 + d + F
	G = B
o:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(ae)
	H = G + -1
	if H != 0 {
		t = t + 1
		u = u + 2
		G = H
		goto o
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_u(f)
d:
	af = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if af != 0 {
		goto p
	}
	P = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(l3))) = P
p:
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	Fn538(m, b+80, b+48)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l2))) = aA
	v = 0
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	an = *(*float64)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(ah+base.I32_trunc_sat_f64_u(an))))
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai != 1 {
		goto q
	}
	ao = *(*float64)(unsafe.Add(a, uint32(l3)))
	h = ao
r:
	L = float64(0)
	if base.F64_gt(h, L)|base.F64_lt(h, L) != 1 {
		g = v
		goto b
	}
	if base.F64_eq(base.F64_abs(h), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		c = h
		goto s
	}
	N = base.F64_trunc(h)
	if base.F64_eq(N, float64(0)) != 0 {
		g = v
		goto b
	}
	c = N
s:
	if base.F64_le(c, float64(0)) != 0 {
		g = v
		goto b
	}
	if base.F64_ge(c, base.F64_convert_i32_s(I)) != 0 {
		g = I
		goto b
	}
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto g
	}
	g = base.I32_trunc_sat_f64_s(c)
b:
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aG
	ak = Fn621(m, b+16, b, g)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if ak != -1 {
		goto t
	}
	O = float64(0)
u:
	*(*float64)(unsafe.Add(a, uint32(l0))) = O
	m.G0 = b + 96
	return
i:
	al = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(al) != 0 {
		goto c
	}
	Fn1758(m, 42, 39048)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn1758(m, 42, 39048)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
j:
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	Fn694(m, b+80, b+64)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto k
l:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x+13)>>3))+uint32(_consts[84]))))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[5]))))
	o = z * 12
	i = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[6])))
	W = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[7])))
	if !(uint32(W) <= uint32(i)) {
		*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[6]))) = i + A
		X = *(*int32)(unsafe.Add(a, _consts[8]))
		Y = 67
		*(*uint8)(unsafe.Add(a, uint32(X+int32(uint32(i)>>4)))) = uint8(Y)
		f = i
		goto e
	}
	Z = Fn1760(m, A, 67)
	a = m.M
	f = Z
	goto e
q:
	aB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aC
	Fn477(m, b+80, b+32)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+80))
	h = ap
	goto r
g:
	if base.F64_lt(c, float64(0)) != 0 {
		goto v
	}
	J = 2147483647
w:
	if base.F64_ne(c, c) != 0 {
		goto x
	}
	K = J
y:
	g = K
	goto b
v:
	J = -2147483648
	goto w
x:
	K = 0
	goto y
t:
	O = float64(1)
	goto u
}
func Fn637(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var af, b, D, ag, ah, E, ai, v, l, F, d, G, H, I, e, w int32
	var J, n, x, K, f, g, y, o, h, L, aj, N, O, z, p, ak int32
	var al, am, an, q, P, Q, R, S, T, U, r, V, ao, s, t, j int32
	var W, X, k, A, Y, Z, B, aa, ab, ac, C int32
	var ad, ap, aq, ar, as, at, au, av, aw int64
	var ax, ay, u, i, c, az, ae float64
	af = m.G0
	b = af - 64
	m.G0 = b
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if D == 195 {
		goto l
	}
	if D != 67 {
		goto m
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	Fn636(m, b+48, b+16)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto e
	}
n:
	at = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l1))) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = au
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	ay = *(*float64)(unsafe.Add(a, uint32(l1)))
	r = U + base.I32_trunc_sat_f64_u(ay)
	V = *(*int32)(unsafe.Add(a, uint32(r)))
	if V != -1 {
		C = V
		goto f
	}
	u = float64(0)
	ao = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	t = *(*int32)(unsafe.Add(a, uint32(U+(ao-s)+-4)))
	if t < 0 {
		c = u
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 83 <= j {
		goto o
	}
	k = 1
b:
	A = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if -1 < A {
		goto p
	}
	if t < s {
		c = u
		goto a
	}
	i = base.F64_floor(base.F64_div(base.F64_convert_i32_s(t-s), base.F64_convert_i32_u(k)))
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto g
	}
	B = base.I32_trunc_sat_f64_s(i)
q:
	if B < 0 {
		c = u
		goto a
	}
	aa = B
r:
	c = base.F64_convert_i32_u(aa)
a:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto h
	}
	C = base.I32_trunc_sat_f64_s(c)
f:
	if C != 0 {
		goto s
	}
	ae = float64(0)
t:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = ae
	m.G0 = b + 64
	return
l:
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = as
	E = b + 48
	ai = 0
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	ax = *(*float64)(unsafe.Add(a, uint32(b+32)))
	l = base.I32_trunc_sat_f64_u(ax)
	F = v + l
	d = *(*int32)(unsafe.Add(a, uint32(F)))
	if d < 1 {
		f = d
		g = ai
		goto c
	}
	G = 2147483647
	if uint32(l) < uint32(G) {
		goto u
	}
	H = G
v:
	I = H + v
	e = 0
w:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(I+4+e))))
	if uint32(w+-9) < 5 {
		goto d
	}
	if w == 32 {
		goto d
	}
	if w == 160 {
		goto d
	}
	if e < d {
		goto x
	}
	f = d
	g = e
c:
	if g != 0 {
		y = f
		o = g
		goto i
	}
	if f == d {
		T = l
		goto y
	}
	y = f
	o = g
i:
	h = y - o
	L = h + 6
	if uint32(L) < 8193 {
		goto z
	}
	aj = Fn1760(m, L, 195)
	a = m.M
	q = aj
j:
	P = v + q
	if h == 0 {
		goto A
	}
	Q = 4
	base.MemoryCopy(m, P+Q, F+o+Q, h)
A:
	R = 0
	if R < h {
		goto B
	}
	S = R
C:
	*(*int32)(unsafe.Add(a, uint32(P))) = S
	T = q
y:
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(E))) = base.F64_convert_i32_u(T)
	goto n
m:
	Fn1758(m, 42, 80)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return
u:
	H = l
	goto v
x:
	n = d
D:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(I+3+n))))
	if uint32(x+-9) < 5 {
		goto k
	}
	if x == 160 {
		goto k
	}
	if x != 32 {
		f = n
		g = e
		goto c
	}
k:
	K = n + -1
	if e < K {
		n = K
		goto D
	}
	f = e
	g = e
	goto c
E:
	y = d
	o = d
	goto i
d:
	J = e + 1
	if d != J {
		e = J
		goto w
	}
	goto E
z:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+13)>>3))+uint32(_consts[84]))))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1)+uint32(_consts[5]))))
	z = N * 12
	p = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[6])))
	ak = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[7])))
	if !(uint32(ak) <= uint32(p)) {
		*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[6]))) = p + O
		al = *(*int32)(unsafe.Add(a, _consts[8]))
		am = 195
		*(*uint8)(unsafe.Add(a, uint32(al+int32(uint32(p)>>4)))) = uint8(am)
		q = p
		goto j
	}
	an = Fn1760(m, O, 195)
	a = m.M
	q = an
	goto j
B:
	S = h
	goto C
o:
	if !(85 <= uint32(j)) {
		k = 2
		goto b
	}
	if !(87 <= uint32(j)) {
		k = 4
		goto b
	}
	if j == 90 {
		goto F
	}
	W = 8
G:
	if j == 89 {
		goto H
	}
	X = W
I:
	k = X
	goto b
F:
	W = 4
	goto G
H:
	X = 2
	goto I
g:
	if base.F64_lt(i, float64(0)) != 0 {
		goto J
	}
	Y = 2147483647
K:
	if base.F64_ne(i, i) != 0 {
		goto L
	}
	Z = Y
M:
	B = Z
	goto q
p:
	if A*k+s <= t {
		aa = A
		goto r
	}
	c = u
	goto a
J:
	Y = -2147483648
	goto K
L:
	Z = 0
	goto M
h:
	if base.F64_lt(c, float64(0)) != 0 {
		goto N
	}
	ab = 2147483647
O:
	if base.F64_ne(c, c) != 0 {
		goto P
	}
	ac = ab
Q:
	C = ac
	goto f
N:
	ab = -2147483648
	goto O
P:
	ac = 0
	goto Q
s:
	av = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = aw
	az = Fn1857(m, b, 1)
	a = m.M
	ae = az
	goto t
}
func Fn648(m *base.Module) int32 {
	b := m.M
	var o, a, p, q, r, s, t, u, v int32
	var d, e, f, g, h, i, j, w, x, k, l, c, y, z, A, B int64
	var n, C, D, E, F, G int64
	o = m.G0
	a = o - 320
	m.G0 = a
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = d
	p = *(*int32)(unsafe.Add(b, _consts[85]))
	if p != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[85])) = 1
	e = 4678095421233430528
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = e
	f = 6
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = f
	Fn797(m, a+304, a+160)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = g
	h = 4676293321675505664
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = h
	i = 4678120710000869376
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = i
	j = 6
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = j
	w = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = x
	Fn498(m, a+240, a+144, a+128, a+112, 10)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	k = 4678119610489241600
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = k
	l = 6
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = l
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	y = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = z
	A = *(*int64)(unsafe.Add(b, _consts[81]))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = A
	B = *(*int64)(unsafe.Add(b, _consts[82]))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = B
	Fn649(m, a+240, a+96, a+80, a+64, a+48, 3)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = 4644477853214179328
	t = Fn650(m)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+176)) = base.F64_convert_i32_u(t)
	n = 7
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = n
	C = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a))) = G
	Fn498(m, a+240, a+32, a+16, a, 0)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	m.G0 = a + 320
	return 57208
a:
	return 0
}
func Fn651(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	I = *(*float64)(unsafe.Add(a, uint32(l1)))
	p = base.I32_trunc_sat_f64_u(I)
	q = *(*int32)(unsafe.Add(a, uint32(o+p)))
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	c = Fn609(m, b+96)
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
	l = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = l
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	H = Fn1850(m, b+16, b)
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
	Fn584(m, l0, b+48, b+32)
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
	Fn584(m, l0, b+80, b+64)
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
func Fn653(m *base.Module) int32 {
	b := m.M
	var p, a, q, r, s, t, u, v, w int32
	var c, d, e, f, g, h, i, x, y, j, k, l, n, z, A, o int64
	var B, C, D, E, F int64
	p = m.G0
	a = p - 304
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = c
	q = *(*int32)(unsafe.Add(b, _consts[86]))
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[86])) = 1
	d = 4678097620256686080
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = d
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = e
	Fn797(m, a+288, a+144)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = f
	g = 4676085513977856000
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = g
	h = 4678164690465980416
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = h
	i = 6
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = i
	x = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = y
	Fn498(m, a+224, a+128, a+112, a+96, 10)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = 4676086613489483776
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = j
	k = 195
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = k
	l = 4678165789977608192
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = l
	n = 6
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = n
	z = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = A
	Fn498(m, a+224, a+80, a+64, a+48, 10)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = 4644477853214179328
	u = Fn654(m)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = base.F64_convert_i32_u(u)
	o = 7
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = o
	B = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a))) = F
	Fn498(m, a+224, a+32, a+16, a, 0)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	m.G0 = a + 304
	return 57224
a:
	return 0
}
func Fn661(m *base.Module) int32 {
	a := m.M
	var A, b, g, B, h, i, j, e, d, C, D, E, c, f, k, l int32
	var n, F, G, H, I, J, K, L, o int32
	var p, q, r, s, t, N, u, v, w, x, O, P, y, z, Q, R int64
	var S, T int64
	_ = I
	A = m.G0
	b = A - 272
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[87]))
	if g != 0 {
		o = g
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	h = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	i = 7
	j = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[5]))))
	e = h * 12
	d = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[6])))
	C = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[7])))
	if uint32(C) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[6]))) = d + j
	D = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(D+int32(uint32(d)>>4)))) = uint8(i)
	c = d
d:
	f = B + c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 281474977169408
	k = c + 16
	l = 2147483647
	if uint32(k) < uint32(l) {
		goto e
	}
	n = l
f:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = n
	*(*int32)(unsafe.Add(a, _consts[87])) = c
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(c)
	p = 4657548847445180416
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = p
	q = 4678250452372946944
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = q
	r = 7
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = s
	t = 6
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	N = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = q
	Fn646(m, b+208, b+128, b+112, b+96, 10)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	u = 4657584031817269248
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = u
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	w = 4678251551884574720
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = w
	x = 6
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	O = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	Fn646(m, b+208, b+80, b+64, b+48, 10)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 4625196817309499392
	H = *(*int32)(unsafe.Add(a, _consts[89]))
	if H != 0 {
		goto g
	}
	I = Fn660(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
g:
	y = 6
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	z = 4678103117814824960
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = z
	Q = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	Fn646(m, b+208, b+32, b+16, b, 10)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, _consts[87]))
	o = L
b:
	m.G0 = b + 272
	return o
c:
	E = Fn1760(m, j, i)
	a = m.M
	c = E
	goto d
e:
	n = k
	goto f
a:
	return 0
}
func Fn685(m *base.Module) int32 {
	a := m.M
	var x, b, g, y, h, i, j, e, d, z, A, B, c, f, k, l int32
	var n, C, D, E, F, G, H, o int32
	var p, q, r, s, t, I, u, J, K, L, v, w, N, O, P, Q int64
	x = m.G0
	b = x - 224
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[90]))
	if g != 0 {
		o = g
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	h = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	i = 7
	j = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[5]))))
	e = h * 12
	d = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[6])))
	z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[7])))
	if uint32(z) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[6]))) = d + j
	A = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(A+int32(uint32(d)>>4)))) = uint8(i)
	c = d
d:
	f = y + c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 281474976907264
	k = c + 16
	l = 2147483647
	if uint32(k) < uint32(l) {
		goto e
	}
	n = l
f:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = n
	*(*int32)(unsafe.Add(a, _consts[90])) = c
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(c)
	p = 4661348759630774272
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = p
	q = 4678282338210152448
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = q
	r = 7
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = s
	t = 6
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	I = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	Fn646(m, b+160, b+112, b+96, b+80, 10)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn656(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(D)
	u = 7
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	J = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	Fn816(m, b+160, b+64, b+48)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	v = 4676138290535989248
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = v
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	N = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	P = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	Q = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	Fn646(m, b+160, b+32, b+16, b, 2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[90]))
	o = H
b:
	m.G0 = b + 224
	return o
c:
	B = Fn1760(m, j, i)
	a = m.M
	c = B
	goto d
e:
	n = k
	goto f
a:
	return 0
}
func Fn686(m *base.Module) int32 {
	a := m.M
	var x, b, g, y, h, i, j, e, d, z, A, B, c, f, k, l int32
	var n, C, D, E, F, G, H, o int32
	var p, q, r, s, t, I, u, J, K, L, v, w, N, O, P, Q int64
	x = m.G0
	b = x - 224
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[93]))
	if g != 0 {
		o = g
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	h = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	i = 7
	j = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[5]))))
	e = h * 12
	d = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[6])))
	z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[7])))
	if uint32(z) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[6]))) = d + j
	A = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(A+int32(uint32(d)>>4)))) = uint8(i)
	c = d
d:
	f = y + c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 281474976907264
	k = c + 16
	l = 2147483647
	if uint32(k) < uint32(l) {
		goto e
	}
	n = l
f:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = n
	*(*int32)(unsafe.Add(a, _consts[93])) = c
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(c)
	p = 4661348759630774272
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = p
	q = 4678286736256663552
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = q
	r = 7
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = s
	t = 6
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	I = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	Fn646(m, b+160, b+112, b+96, b+80, 10)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn656(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(D)
	u = 7
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	J = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	Fn816(m, b+160, b+64, b+48)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	v = 4676141589070872576
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = v
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	N = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	P = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	Q = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	Fn646(m, b+160, b+32, b+16, b, 2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[93]))
	o = H
b:
	m.G0 = b + 224
	return o
c:
	B = Fn1760(m, j, i)
	a = m.M
	c = B
	goto d
e:
	n = k
	goto f
a:
	return 0
}
func Fn687(m *base.Module) int32 {
	a := m.M
	var x, b, g, y, h, i, j, e, d, z, A, B, c, f, k, l int32
	var n, C, D, E, F, G, H, o int32
	var p, q, r, s, t, I, u, J, K, L, v, w, N, O, P, Q int64
	x = m.G0
	b = x - 224
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[94]))
	if g != 0 {
		o = g
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	h = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	i = 7
	j = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[5]))))
	e = h * 12
	d = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[6])))
	z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[7])))
	if uint32(z) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[6]))) = d + j
	A = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(A+int32(uint32(d)>>4)))) = uint8(i)
	c = d
d:
	f = y + c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 281474976907264
	k = c + 16
	l = 2147483647
	if uint32(k) < uint32(l) {
		goto e
	}
	n = l
f:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = n
	*(*int32)(unsafe.Add(a, _consts[94])) = c
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(c)
	p = 4661348759630774272
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = p
	q = 4678288935279919104
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = q
	r = 7
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = s
	t = 6
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	I = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	Fn646(m, b+160, b+112, b+96, b+80, 10)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn656(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(D)
	u = 7
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	J = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	Fn816(m, b+160, b+64, b+48)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	v = 4676143788094128128
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = v
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	N = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	P = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	Q = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	Fn646(m, b+160, b+32, b+16, b, 2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[94]))
	o = H
b:
	m.G0 = b + 224
	return o
c:
	B = Fn1760(m, j, i)
	a = m.M
	c = B
	goto d
e:
	n = k
	goto f
a:
	return 0
}
func Fn688(m *base.Module) int32 {
	a := m.M
	var x, b, g, y, h, i, j, e, d, z, A, B, c, f, k, l int32
	var n, C, D, E, F, G, H, o int32
	var p, q, r, s, t, I, u, J, K, L, v, w, N, O, P, Q int64
	x = m.G0
	b = x - 224
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[95]))
	if g != 0 {
		o = g
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	h = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	i = 7
	j = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[5]))))
	e = h * 12
	d = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[6])))
	z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[7])))
	if uint32(z) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[6]))) = d + j
	A = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(A+int32(uint32(d)>>4)))) = uint8(i)
	c = d
d:
	f = y + c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 281474976907264
	k = c + 16
	l = 2147483647
	if uint32(k) < uint32(l) {
		goto e
	}
	n = l
f:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = n
	*(*int32)(unsafe.Add(a, _consts[95])) = c
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(c)
	p = 4661348759630774272
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = p
	q = 4678291134303174656
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = q
	r = 7
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = s
	t = 6
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	I = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	Fn646(m, b+160, b+112, b+96, b+80, 10)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn656(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(D)
	u = 7
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	J = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	Fn816(m, b+160, b+64, b+48)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	v = 4676272430954577920
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = v
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	N = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	P = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	Q = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	Fn646(m, b+160, b+32, b+16, b, 2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[95]))
	o = H
b:
	m.G0 = b + 224
	return o
c:
	B = Fn1760(m, j, i)
	a = m.M
	c = B
	goto d
e:
	n = k
	goto f
a:
	return 0
}
func Fn703(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	q = *(*int32)(unsafe.Add(a, _consts[1]))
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
	u = Fn1861(m, b+48, b+32)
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
	v = Fn1861(m, b+16, b)
	a = m.M
	if v != 1 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
		*(*int64)(unsafe.Add(a, uint32(l0))) = 0
		Fn1856(m, l0, z, base.I32_trunc_sat_f64_s(d))
		a = m.M
		m.G0 = b + 128
		return
	}
h:
	Fn1758(m, 45, 2696)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn1758(m, 42, 2632)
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
	Fn477(m, b+112, b+64)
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
func Fn720(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, v, w, x, k, y, b, l, z, A, B, C, D, n, d, o int32
	var E, F, G, H, p, g, e, I, J, K, q, r, L, N, O, P int32
	var Q, s, h, R, S, aa, T, i, t, ab, U, u, V, W, f, X int32
	var Y, j, Z int32
	var ac float64
	c = *(*int32)(unsafe.Add(a, _consts[1]))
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
func Fn727(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Q, q, g, i, f, R, S, T, U, V, W, r, h, s, b, X int32
	var t, Y, j, u, v, Z, e, aa, w, ab, k, x, y, z, ac, A int32
	var B, ad, C, D, ae, af, ag, ah, ai, aj, l, ak, al, am, n, an int32
	var ao, E, ap, aq, ar int32
	var c, d float64
	var F, G, H, I, J, o, K, L, N, O, P, p, as, at, au int64
	Q = l2
	q = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[5]))))
	i = q * 12
	f = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[6])))
	R = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[7])))
	if uint32(R) <= uint32(f) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[6]))) = f + g
	S = *(*int32)(unsafe.Add(a, _consts[8]))
	T = -2
	*(*uint8)(unsafe.Add(a, uint32(S+int32(uint32(f)>>4)))) = uint8(T)
	if g == 0 {
		r = f
		goto d
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, V+f, U, g)
	h = f
k:
	s = 2147483647
	if uint32(h) < uint32(s) {
		goto l
	}
	b = s
m:
	c = *(*float64)(unsafe.Add(a, uint32(l0)))
	F = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	G = F + -1
	if 3 < uint64(G) {
		goto b
	}
	switch base.I32_wrap_i64(G) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto n
	}
	H = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(H) {
		goto o
	}
	I = H
p:
	o = I
e:
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	e = Z + b
	*(*int64)(unsafe.Add(a, uint32(e))) = o
	d = *(*float64)(unsafe.Add(a, uint32(l1)))
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	L = K + -1
	if 3 < uint64(L) {
		goto c
	}
	switch base.I32_wrap_i64(L) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto q
	}
	N = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(N) {
		goto r
	}
	O = N
s:
	p = O
f:
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+33)) = uint8(z)
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(Q)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = -2251799813685248
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 0
	as = *(*int64)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = as
	if h == z {
		goto a
	}
	ac = 0
	A = *(*int32)(unsafe.Add(a, _consts[22]))
	if A == ac {
		goto a
	}
	B = int32(uint32(b) >> 4)
	if uint32(b) < uint32(A) {
		goto t
	}
	ad = *(*int32)(unsafe.Add(a, _consts[24]))
	C = int32(uint32(b) >> 5)
	D = ad + C&67108608 + C&224
	at = *(*int64)(unsafe.Add(a, uint32(D)))
	au = *(*int64)(unsafe.Add(a, uint32(D)+16))
	if at&(int64(1)<<(uint(base.I64_extend_i32_u(B))%64))&(au^-1) == 0 {
		goto u
	}
t:
	ae = *(*int32)(unsafe.Add(a, _consts[23]))
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(ae+int32(uint32(b)>>9)))) = uint8(af)
u:
	ag = *(*int32)(unsafe.Add(a, _consts[8]))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag+B))))
	switch ah + -246 {
	case 0, 2:
		goto a
	default:
	}
	ai = 248
	aj = *(*int32)(unsafe.Add(a, _consts[77]))
	l = int32(uint32(b) >> 13)
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj+l))))
	switch ak + -1 {
	case 0:
		goto v
	case 1:
		goto w
	default:
	}
a:
	return b
d:
	h = r
	goto k
j:
	W = Fn1760(m, g, 0)
	a = m.M
	r = W
	goto d
l:
	b = h
	goto m
b:
	o = F<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto e
n:
	if base.F64_ge(c, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto b
	}
x:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto g
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto g
	}
	v = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
y:
	o = base.I64_extend_i32_u(v) | -2212217395085312
	goto e
o:
	I = 9221120237041090560
	goto p
g:
	X = 0
	t = Fn1738(m, X, 4)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	j = t + Y
	J = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(j))) = base.F64_lt(c, float64(0))
	if uint64(J) < 4294967296 {
		goto z
	}
	u = 2
A:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = u
	v = t
	goto y
z:
	u = 1
	goto A
c:
	p = K<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto f
q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto B
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
B:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto h
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto h
	}
	y = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
C:
	p = base.I64_extend_i32_u(y) | -2212217395085312
	goto f
r:
	O = 9221120237041090560
	goto s
h:
	aa = 0
	w = Fn1738(m, aa, 4)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	k = w + ab
	P = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(k))) = base.F64_lt(d, float64(0))
	if uint64(P) < 4294967296 {
		goto D
	}
	x = 2
E:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = x
	y = w
	goto C
D:
	x = 1
	goto E
i:
	ar = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(ar+int32(uint32(b)>>4)))) = uint8(ai)
	goto a
w:
	if b&8191 != 0 {
		goto a
	}
	goto i
v:
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[78]))
	n = am + l*12
	an = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	if an&8 == al {
		E = l
		goto F
	}
	ao = *(*int32)(unsafe.Add(a, uint32(n)+8))
	E = ao
F:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	aq = base.I32_rem_u_s(b-E<<13, ap)
	if aq == 0 {
		goto i
	}
	goto a
	goto a
}
func Fn754(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	ad = *(*float64)(unsafe.Add(a, _consts[97]))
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
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	ae = *(*float64)(unsafe.Add(a, _consts[97]))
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
	*(*int32)(unsafe.Add(a, _consts[98])) = q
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
func Fn769(m *base.Module, l0 int32) int32 {
	a := m.M
	var bo, bp, f, c, x, y, W, X, Y, Z, aa, ab, bq, ac, br, ad int32
	var bs, ae, af, ag, z, bt, ah, A, B, bu, bv, bw, C, ai, bx, by int32
	var aj, D, bz, ak, d, bA, al, q, E, g, bB, bC, bD, bE, bF, bG int32
	var bH, k, am, F, bI, bJ, an, ao, bK, bL, bM, ap, aq, ar, bN, bO int32
	var as, at, au, bP, bQ, bR, av, G, bS, aw, e, bT, ax, r, H, h int32
	var bU, bV, bW, bX, bY, bZ, b0, l, ay, I, b1, b2, az, aA, b3, b4 int32
	var b5, aB, aC, aD, aE, b6, b7, J, aF, b8, b, aG, b9, aH, ca, K int32
	var aI, cb, L, N, aJ, i, O, aK, cc, aL, n, aM, aN, aO, aP, aQ int32
	var aR, aS, cd, aT, aU, P, aV, aW, aX, aY, aZ, Q, ce, s, t, a0 int32
	var u, j, a1, R, S, a2, a3, a4, cf, a5, a6, a7, a8, a9, ba, bb int32
	var bc, v, bd, T, be, w int32
	var bf, U, cg, bg, o, bh, bi, bj, p, bk, ch, bl, V, ci, cj, ck float64
	var cl, bm, bn int64
	_, _, _, _, _, _, _, _, _, _, _ = bo, bx, bK, bL, bN, bQ, b3, b4, b6, cb, ce
	bo = 0
	bp = m.G0
	f = bp - 16
	m.G0 = f
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	bf = *(*float64)(unsafe.Add(a, _consts[99]))
	x = c + base.I32_trunc_sat_f64_u(bf)
	y = *(*int32)(unsafe.Add(a, uint32(x+l0*24)+12))
	if y == -1 {
		goto l
	}
	W = y
m:
	X = -1
	Y = x + W*24
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if Z == X {
		w = X
		goto a
	}
	aa = -1
	ab = x + Z*24
	bq = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	if bq != aa {
		w = aa
		goto a
	}
	ac = -1
	br = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if 1 < uint32((br+ac)&255) {
		w = ac
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	if ad != -1 {
		W = ad
		goto m
	}
	bs = *(*int32)(unsafe.Add(a, _consts[98]))
	U = bf
	ae = y
n:
	af = 24
	ag = c + ae*af
	z = base.I32_trunc_sat_f64_u(U)
	bt = *(*int32)(unsafe.Add(a, uint32(ag+z)+12))
	ah = c + bt*af
	A = ah + z
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bu == 1 {
		goto o
	}
	bv = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if bv < 1 {
		V = U
		J = z
		goto d
	}
	bw = 0
	cg = *(*float64)(unsafe.Add(a, _consts[97]))
	C = c + B<<3
	ai = bw
	bg = cg
p:
	cl = *(*int64)(unsafe.Add(a, uint32(C+base.I32_trunc_sat_f64_u(bg))))
	bx = 0
	by = *(*int32)(unsafe.Add(a, _consts[98]))
	aj = (by + 1) << 3
	D = *(*int32)(unsafe.Add(a, _consts[100]))
	if aj <= D {
		goto q
	}
	if D != 0 {
		goto r
	}
	o = float64(4096)
s:
	if base.F64_gt(o, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(o, float64(2.147483648e+09)) == 0 {
		goto e
	}
	ak = base.I32_trunc_sat_f64_s(o)
t:
	d = ak
u:
	if d < aj {
		d = d << 1
		goto u
	}
	if uint32(d) < 8193 {
		goto v
	}
	bA = Fn1760(m, d, 0)
	a = m.M
	k = bA
b:
	am = 2147483647
	if uint32(k) < uint32(am) {
		goto w
	}
	F = am
x:
	bh = *(*float64)(unsafe.Add(a, _consts[97]))
	if base.F64_eq(bh, float64(0)) != 0 {
		goto f
	}
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, _consts[98]))
	an = bJ << 3
	if an == bI {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, ao+F, ao+base.I32_trunc_sat_f64_u(bh), an)
f:
	*(*int64)(unsafe.Add(a, _consts[101])) = 195
	bK = 0
	*(*float64)(unsafe.Add(a, _consts[97])) = base.F64_convert_i32_u(F)
	*(*int32)(unsafe.Add(a, _consts[100])) = d
q:
	bm = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bm
	*(*int64)(unsafe.Add(a, uint32(f))) = bm
	bL = 0
	bM = *(*int32)(unsafe.Add(a, _consts[98]))
	bi = *(*float64)(unsafe.Add(a, _consts[97]))
	ap = bM<<3 + base.I32_trunc_sat_f64_u(bi)
	aq = 2147483647
	if uint32(ap) < uint32(aq) {
		goto y
	}
	ar = aq
z:
	*(*int64)(unsafe.Add(a, uint32(c+ar))) = cl
	bN = 0
	bO = *(*int32)(unsafe.Add(a, _consts[98]))
	as = 1
	*(*int32)(unsafe.Add(a, _consts[98])) = bO + as
	at = ai + as
	bj = *(*float64)(unsafe.Add(a, _consts[99]))
	au = base.I32_trunc_sat_f64_u(bj)
	bP = *(*int32)(unsafe.Add(a, uint32(ah+au)+8))
	if at < bP {
		C = C + 8
		ai = at
		bg = bi
		goto p
	}
	V = bj
	J = au
d:
	aF = *(*int32)(unsafe.Add(a, uint32(ag+J)+16))
	if aF != -1 {
		U = V
		ae = aF
		goto n
	}
	b = bs
A:
	aG = 2
	b9 = 0
	aH = Fn859(m, aG, b9)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, _consts[98]))
	K = ca - b
	aI = K + b
	if K < aG {
		goto B
	}
	cb = 0
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	ci = *(*float64)(unsafe.Add(a, _consts[97]))
	N = base.I32_trunc_sat_f64_u(ci)
	aJ = L + N
	i = b + 1
C:
	O = i << 3
	aK = aJ + O
	cc = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if i <= b {
		P = O
		goto g
	}
	n = O
	aM = i + -1
D:
	aN = aJ + n
	aO = *(*int32)(unsafe.Add(a, uint32(aN+-8)))
	if aO <= aL {
		P = n
		goto g
	}
	aP = N + n
	aQ = 2147483647
	if uint32(aP) < uint32(aQ) {
		goto E
	}
	aR = aQ
F:
	aS = L + aR
	cd = *(*int32)(unsafe.Add(a, uint32(aN+-4)))
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = cd
	*(*int32)(unsafe.Add(a, uint32(aS))) = aO
	aT = n + -8
	aU = aM + -1
	if b <= aU {
		n = aT
		aM = aU
		goto D
	}
	P = aT
g:
	aV = P + N
	aW = 2147483647
	if uint32(aV) < uint32(aW) {
		goto G
	}
	aX = aW
H:
	aY = L + aX
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = cc
	*(*int32)(unsafe.Add(a, uint32(aY))) = aL
	aZ = i + 1
	if aZ < i {
		goto I
	}
	Q = aZ
J:
	if Q < aI {
		i = Q
		goto C
	}
B:
	if K < 1 {
		T = b
		goto K
	}
	ce = 0
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	cj = *(*float64)(unsafe.Add(a, _consts[97]))
	t = base.I32_trunc_sat_f64_u(cj)
	a0 = s + t
	u = s + (t + b<<3)
	j = b
	a1 = b
L:
	R = j << 3
	S = *(*int32)(unsafe.Add(a, uint32(u+4)))
	a2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if j <= b {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(a0+R+-4)))
	if a3+1 < a2 {
		goto h
	}
	if S <= a3 {
		v = j
		goto i
	}
	a4 = R + -8
	cf = *(*int32)(unsafe.Add(a, uint32(a0+a4)))
	a5 = a4 + t
	a6 = 2147483647
	if uint32(a5) < uint32(a6) {
		goto M
	}
	a7 = a6
N:
	a8 = s + a7
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(a8))) = cf
	v = j
i:
	bd = a1 + 1
	if bd < aI {
		u = u + 8
		j = v
		a1 = bd
		goto L
	}
	T = v
K:
	*(*int32)(unsafe.Add(a, _consts[98])) = T
	ck = *(*float64)(unsafe.Add(a, _consts[99]))
	be = c + aH*24 + base.I32_trunc_sat_f64_u(ck)
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = T - b
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = b
	w = aH
a:
	m.G0 = f + 16
	return w
l:
	b8 = *(*int32)(unsafe.Add(a, _consts[98]))
	b = b8
	goto A
o:
	bQ = 0
	bR = *(*int32)(unsafe.Add(a, _consts[98]))
	av = (bR + 1) << 3
	G = *(*int32)(unsafe.Add(a, _consts[100]))
	if av <= G {
		goto O
	}
	if G != 0 {
		goto P
	}
	p = float64(4096)
Q:
	if base.F64_gt(p, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(p, float64(2.147483648e+09)) == 0 {
		goto j
	}
	aw = base.I32_trunc_sat_f64_s(p)
R:
	e = aw
S:
	if e < av {
		e = e << 1
		goto S
	}
	if uint32(e) < 8193 {
		goto T
	}
	bT = Fn1760(m, e, 0)
	a = m.M
	l = bT
c:
	ay = 2147483647
	if uint32(l) < uint32(ay) {
		goto U
	}
	I = ay
V:
	bk = *(*float64)(unsafe.Add(a, _consts[97]))
	if base.F64_eq(bk, float64(0)) != 0 {
		goto k
	}
	b1 = 0
	b2 = *(*int32)(unsafe.Add(a, _consts[98]))
	az = b2 << 3
	if az == b1 {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, aA+I, aA+base.I32_trunc_sat_f64_u(bk), az)
k:
	*(*int64)(unsafe.Add(a, _consts[101])) = 195
	b3 = 0
	*(*float64)(unsafe.Add(a, _consts[97])) = base.F64_convert_i32_u(I)
	*(*int32)(unsafe.Add(a, _consts[100])) = e
O:
	bn = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bn
	*(*int64)(unsafe.Add(a, uint32(f))) = bn
	b4 = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[98]))
	ch = *(*float64)(unsafe.Add(a, _consts[97]))
	aB = b5<<3 + base.I32_trunc_sat_f64_u(ch)
	aC = 2147483647
	if uint32(aB) < uint32(aC) {
		goto W
	}
	aD = aC
X:
	aE = c + aD
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(aE))) = B
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, _consts[98])) = b7 + 1
	bl = *(*float64)(unsafe.Add(a, _consts[99]))
	V = bl
	J = base.I32_trunc_sat_f64_u(bl)
	goto d
e:
	bz = Fn1747(m, o)
	a = m.M
	ak = bz
	goto t
r:
	o = base.F64_convert_i32_s(D)
	goto s
v:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d+7)>>3))+uint32(_consts[84]))))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(al<<1)+uint32(_consts[5]))))
	E = al * 12
	g = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[6])))
	bB = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[7])))
	if uint32(bB) <= uint32(g) {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[6]))) = g + q
	bC = 0
	bD = *(*int32)(unsafe.Add(a, _consts[8]))
	bE = 254
	*(*uint8)(unsafe.Add(a, uint32(bD+int32(uint32(g)>>4)))) = uint8(bE)
	if q == bC {
		k = g
		goto b
	}
	bF = 0
	bG = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, bG+g, bF, q)
	k = g
	goto b
Y:
	bH = Fn1760(m, q, 0)
	a = m.M
	k = bH
	goto b
w:
	F = k
	goto x
y:
	ar = ap
	goto z
j:
	bS = Fn1747(m, p)
	a = m.M
	aw = bS
	goto R
P:
	p = base.F64_convert_i32_s(G)
	goto Q
T:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e+7)>>3))+uint32(_consts[84]))))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(ax<<1)+uint32(_consts[5]))))
	H = ax * 12
	h = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[6])))
	bU = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[7])))
	if uint32(bU) <= uint32(h) {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[6]))) = h + r
	bV = 0
	bW = *(*int32)(unsafe.Add(a, _consts[8]))
	bX = 254
	*(*uint8)(unsafe.Add(a, uint32(bW+int32(uint32(h)>>4)))) = uint8(bX)
	if r == bV {
		l = h
		goto c
	}
	bY = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, bZ+h, bY, r)
	l = h
	goto c
Z:
	b0 = Fn1760(m, r, 0)
	a = m.M
	l = b0
	goto c
U:
	I = l
	goto V
W:
	aD = aB
	goto X
E:
	aR = aP
	goto F
G:
	aX = aV
	goto H
I:
	Q = 2147483647
	goto J
h:
	a9 = R + t
	ba = 2147483647
	if uint32(a9) < uint32(ba) {
		goto aa
	}
	bb = ba
ab:
	bc = s + bb
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(bc))) = a2
	v = j + 1
	goto i
M:
	a7 = a5
	goto N
aa:
	bb = a9
	goto ab
}
func Fn781(m *base.Module, l0 int32) int32 {
	a := m.M
	var E, F, b, c, f, G, n, H, I, o, J, g, p, q, r, s int32
	var t, K, u, L, N, O, P, Q, R, S, T, U, V, v, w, x int32
	var d, h, i, j, y, W, z, X, Y, A, Z, k, B, l, e int32
	var aa, ab, ac, ad, ae, af, ag float64
	var C, D int64
	_, _, _, _, _ = E, G, I, N, W
	E = 0
	F = m.G0
	b = F - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[102]))
	f = *(*int32)(unsafe.Add(a, _consts[103]))
	if f <= c {
		e = l0
		goto a
	}
	aa = *(*float64)(unsafe.Add(a, _consts[104]))
	if base.F64_eq(aa, float64(0)) != 0 {
		goto f
	}
	G = 0
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	ab = *(*float64)(unsafe.Add(a, _consts[105]))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(n+base.I32_trunc_sat_f64_u(ab)+c<<1)+4)))
	g = n
	p = H
g:
	q = p & 65535
	switch q + -42 {
	case 0:
		goto h
	case 1:
		goto i
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20:
		e = l0
		goto a
	case 21:
		goto j
	default:
	}
	if q != 123 {
		e = l0
		goto a
	}
	Fn782(m, b+32)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if base.F64_eq(ad, float64(0)) != 0 {
		goto k
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[103]))
	P = *(*int32)(unsafe.Add(a, _consts[102]))
	Q = *(*int32)(unsafe.Add(a, _consts[106]))
	R = *(*int32)(unsafe.Add(a, _consts[107]))
	d = P
	h = O
	i = R
	j = Q
c:
	y = 1
	if h <= d {
		k = y
		goto d
	}
	W = 0
	ae = *(*float64)(unsafe.Add(a, _consts[105]))
	z = g + base.I32_trunc_sat_f64_u(ae)
	af = *(*float64)(unsafe.Add(a, _consts[104]))
	if base.F64_eq(af, float64(0)) != 0 {
		goto l
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(z+d<<1)+4)))
	A = X
m:
	if A != 63 {
		k = y
		goto d
	}
	Z = 0
	*(*int32)(unsafe.Add(a, _consts[102])) = d + 1
	k = Z
d:
	B = Fn859(m, 10, k)
	a = m.M
	ag = *(*float64)(unsafe.Add(a, _consts[99]))
	l = g + B*24 + base.I32_trunc_sat_f64_u(ag)
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = i
	e = B
a:
	m.G0 = b + 48
	return e
f:
	I = 0
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = *(*float64)(unsafe.Add(a, _consts[105]))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(o+base.I32_trunc_sat_f64_u(ac)+c)+4)))
	g = o
	p = J
	goto g
e:
	d = w
	h = f
	i = x
	j = -1
	goto c
h:
	V = 0
	v = c + 1
	*(*int32)(unsafe.Add(a, _consts[102])) = v
	w = v
	x = V
	goto e
j:
	t = 1
	K = 0
	u = c + t
	*(*int32)(unsafe.Add(a, _consts[102])) = u
	d = u
	h = f
	i = K
	j = t
	goto c
i:
	r = 1
	s = c + r
	*(*int32)(unsafe.Add(a, _consts[102])) = s
	w = s
	x = r
	goto e
b:
	return 0
k:
	S = 0
	T = int32(*(*uint8)(unsafe.Add(a, _consts[108])))
	if T&144 == S {
		e = l0
		goto a
	}
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	D = 4673764444931620864
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	Fn749(m, l0, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(z+d)+4)))
	A = Y
	goto m
}
func Fn802(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, c, E, d, F, G, h, o, H, p, f, I, J, q, K, r int32
	var L, i, s, j, t, u, v, N, w, x, g, k, O, l, P, Q int32
	var R, S, T, y, z, b int32
	var A, U, n, B, C float64
	var e int64
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, _consts[109]))
	if E != 0 {
		C = float64(0)
		goto d
	}
	A = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d != 72 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	G = *(*int32)(unsafe.Add(a, uint32(F+base.I32_trunc_sat_f64_u(A))+12))
	b = G
a:
	if b != 0 {
		goto f
	}
	B = float64(1)
g:
	C = B
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = C
	m.G0 = c + 16
	return
e:
	h = 0
	o = *(*int32)(unsafe.Add(a, _consts[110]))
	if o == h {
		b = h
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d)>>3)&28)+uint32(_consts[111])))
	if int32(uint32(H)>>(uint(d)%32))&1 == 0 {
		b = h
		goto a
	}
	p = 0
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	I = *(*int32)(unsafe.Add(a, uint32(f+o)))
	if I == p {
		b = p
		goto a
	}
	J = 0
	q = *(*int32)(unsafe.Add(a, _consts[112]))
	if q != 0 {
		r = q
		goto h
	}
	Fn992(m, c)
	a = m.M
	K = *(*int32)(unsafe.Add(a, _consts[112]))
	r = K
h:
	L = *(*int32)(unsafe.Add(a, _consts[113]))
	i = base.I32_trunc_sat_f64_u(A)
	s = 2147483647
	if uint32(i) < uint32(s) {
		goto i
	}
	j = s
j:
	t = (int32(uint32(j)>>16) ^ j) * 2146121005
	u = (L + -1) & (int32(uint32(t)>>15) ^ d ^ t)
	v = *(*int32)(unsafe.Add(a, uint32(f+r+u<<2)))
	if v == 0 {
		b = J
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[110]))
	w = v
	x = u
	g = N
k:
	k = f + g + w<<4
	e = *(*int64)(unsafe.Add(a, uint32(k+-8)))
	if 18444492273895866367 < uint64(e) {
		goto l
	}
	n = base.F64_reinterpret_i64(e)
	l = g
b:
	if base.I32_trunc_sat_f64_u(n) != i {
		goto c
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(k+4))))
	if d != P {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	b = Q
	goto a
i:
	j = i
	goto j
m:
	b = R
	goto a
l:
	if e&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(c))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		O = *(*int32)(unsafe.Add(a, _consts[110]))
		U = *(*float64)(unsafe.Add(a, uint32(c)))
		n = U
		l = O
		goto b
	}
	n = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	l = g
	goto b
c:
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[112]))
	T = *(*int32)(unsafe.Add(a, _consts[113]))
	y = (T + -1) & (x + 1)
	z = *(*int32)(unsafe.Add(a, uint32(f+S+y<<2)))
	if z != 0 {
		w = z
		x = y
		g = l
		goto k
	}
	goto m
f:
	B = float64(0)
	goto g
}
func Fn829(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn1758(m, 42, 38672)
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
	T = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, _consts[114])) = T + -1
	goto b
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, _consts[114])) = R + -1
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
	Fn801(m, b+80, b+24, b+8)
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
	Fn1758(m, 42, 38704)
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
	Fn818(m, l0, b+56, b+40)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
p:
	E = 0
	n = *(*int32)(unsafe.Add(a, _consts[114]))
	o = n + 1
	*(*int32)(unsafe.Add(a, _consts[114])) = o
	F = *(*int32)(unsafe.Add(a, _consts[115]))
	if n < F {
		s = o
		goto e
	}
	G = 0
	p = *(*int32)(unsafe.Add(a, _consts[114]))
	e = *(*int32)(unsafe.Add(a, _consts[115]))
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
	*(*int32)(unsafe.Add(a, _consts[115])) = c
	q = c
q:
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[116]))
	r = Fn386(m, I, q*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[116])) = r
	if r != 0 {
		goto u
	}
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	K = *(*int32)(unsafe.Add(a, _consts[116]))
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
	J = *(*int32)(unsafe.Add(a, _consts[114]))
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
	Fn22(m, g, x)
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
func Fn833(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var B, b, C, g, h, o, p, i, d, D, E, F, G, c, H, q int32
	var e, r, s, j, I, J, K, f, L, k, t, N, O, P, Q int32
	var R, S, u, v, w, x, l, T, U float64
	var V, W, X, Y, y, Z, aa, n, z, A, ab, ac, ad, ae, af, ag int64
	B = m.G0
	b = B - 160
	m.G0 = b
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if C == 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g&-129 == 67 {
		goto c
	}
	if g < 6 {
		goto c
	}
	R = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(g == 7)&base.B2i32(base.I32_trunc_sat_f64_u(R) == 0) != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if h&-129 == 67 {
		goto d
	}
	if h < 6 {
		goto d
	}
	S = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.B2i32(h == 7)&base.B2i32(base.I32_trunc_sat_f64_u(S) == 0) != 0 {
		goto d
	}
	o = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(o<<1)+uint32(_consts[5]))))
	i = o * 12
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[6])))
	D = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[7])))
	if uint32(D) <= uint32(d) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[6]))) = d + p
	E = *(*int32)(unsafe.Add(a, _consts[8]))
	F = 72
	*(*uint8)(unsafe.Add(a, uint32(E+int32(uint32(d)>>4)))) = uint8(F)
	c = d
i:
	H = 0
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	e = q + c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 4
	r = c + 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	base.MemoryFill(m, q+r, int32(0), int32(32))
	V = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = W
	s = b + 144
	Fn1842(m, s, c, b+96)
	a = m.M
	X = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
	Fn1842(m, s, c, b+80)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 33
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(c)
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(y+-1) {
		goto j
	}
	u = *(*float64)(unsafe.Add(a, uint32(l1)))
	v = float64(0)
	if base.F64_gt(u, v)|base.F64_lt(u, v) == 1 {
		goto f
	}
a:
	m.G0 = b + 160
	return
d:
	Fn1758(m, 42, 7192)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn1758(m, 42, 7136)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn1758(m, 42, 7096)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	G = Fn1760(m, p, 72)
	a = m.M
	c = G
	goto i
f:
	T = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(T) == 57288 {
		goto a
	}
	z = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = z
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	Fn807(m, b+144, b+48, b+32, 132808088)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if k&-129 == 67 {
		goto a
	}
	if k < 6 {
		goto a
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+144))
	t = 0
	if base.B2i32(k != 7)|base.B2i32(base.I32_trunc_sat_f64_u(U) != t) == t {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
	Fn816(m, b+112, b+16, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	goto a
j:
	if y == 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	j = b + 64
	n = *(*int64)(unsafe.Add(a, uint32(j)+8))
	if n != 1 {
		goto k
	}
	w = *(*float64)(unsafe.Add(a, uint32(j)))
	x = float64(0)
	f = base.F64_gt(w, x) | base.F64_lt(w, x)
e:
	if f == 0 {
		goto a
	}
	goto f
k:
	l = *(*float64)(unsafe.Add(a, uint32(j)))
	if n&-129 == 67 {
		I = 0
		J = *(*int32)(unsafe.Add(a, _consts[1]))
		K = *(*int32)(unsafe.Add(a, uint32(J+base.I32_trunc_sat_f64_u(l))))
		f = base.B2i32(K != I)
		goto e
	}
	if n == 4 {
		f = base.F64_ne(l, float64(0))
		goto e
	}
	f = base.B2i32(base.I32_trunc_sat_f64_u(l) != 0)
	goto e
b:
	return
}
func Fn841(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, p, q, r, s int32
	var d, t, u, v, w, f, x, y, z, A, B, C int64
	var e, D, E, g, h, i, F, G, j, H, I, c, k, l float64
	n = m.G0
	b = n - 112
	m.G0 = b
	d = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if base.I32_wrap_i64(d) != 1 {
		goto c
	}
	e = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	if d != 1 {
		goto d
	}
	g = e
	h = e
e:
	i = base.F64_sub(h, g)
	if base.F64_eq(i, i) != 0 {
		goto f
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
a:
	m.G0 = b + 112
	return
f:
	f = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if f != 1 {
		goto g
	}
	F = *(*float64)(unsafe.Add(a, uint32(l1)))
	j = F
h:
	if base.F64_gt(base.F64_abs(j), float64(8.64e+15)) == 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto a
d:
	t = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	Fn489(m, b+96, b+48)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	D = *(*float64)(unsafe.Add(a, uint32(b)+96))
	Fn489(m, b+80, b+32)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		E = *(*float64)(unsafe.Add(a, uint32(b)+80))
		g = E
		h = D
		goto e
	}
b:
	return
g:
	if base.I32_wrap_i64(f) != 1 {
		goto j
	}
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = y
k:
	G = *(*float64)(unsafe.Add(a, uint32(b)+96))
	j = G
	goto h
j:
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	Fn477(m, b+96, b+16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto k
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r != 1 {
		goto l
	}
	H = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = H
m:
	k = float64(0)
	if base.F64_gt(c, k)|base.F64_lt(c, k) != 0 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
l:
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	Fn477(m, b+96, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+96))
	c = I
	goto m
n:
	if base.F64_ne(base.F64_abs(c), math.Float64frombits(uint64(0x7ff0000000000000))) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*float64)(unsafe.Add(a, uint32(l0))) = c
		goto a
	}
	l = base.F64_trunc(c)
	if base.F64_ne(l, float64(0)) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 0
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = l
	goto a
}
func Fn843(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, b, g, h, c, i, s, j, k, t, u, l, e, n, d, v int32
	var w, x int32
	var y, f float64
	var z, A, o, B, C, D, E, F, G, H, p, I, J, K, L, N int64
	var O, P, Q, R, S, T, q int64
	_ = w
	r = m.G0
	b = r - 240
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 72
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	y = *(*float64)(unsafe.Add(a, uint32(l1)))
	h = g + base.I32_trunc_sat_f64_u(y)
	c = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_s(c)
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = A
	i = Fn699(m, b+160)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if j == 0 {
		goto c
	}
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_s(i)
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	k = Fn700(m, b+144, b+128, b+112)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if k == -1 {
		goto c
	}
	if c == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(g+j+k<<2)))
	l = -1
	e = u + l
	f = base.F64_convert_i32_s(e)
	if l < e {
		d = e
		goto e
	}
	if base.F64_gt(f, float64(0)) != 0 {
		goto f
	}
	n = 0
g:
	d = n
e:
	if 2147483646 < uint32(d) {
		goto d
	}
	if base.F64_ne(f, base.F64_convert_i32_u(d)) != 0 {
		goto d
	}
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	Fn1834(m, c, d, b+48)
	a = m.M
b:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	m.G0 = b + 240
	return
a:
	return
c:
	if c == 0 {
		goto h
	}
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Fn1842(m, b+224, c, b+32)
	a = m.M
h:
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	w = Fn842(m, b+16, b, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
f:
	n = -1
	goto g
d:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = f
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = p
	I = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	K = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = N
	Fn794(m, b+224, b+96, b+80, b+64)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn845(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, o, p int32
	var q, r, s, t, u, v, w, c, d, x, y, z, A, e, f, g int64
	var B, C, D, E, F, G, h, i, H, I, J, K, L, N, O int64
	j = m.G0
	b = j - 224
	m.G0 = b
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if q&4294967167 != 67 {
		goto b
	}
	r = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if r != 1 {
		goto b
	}
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if s&4294967167 != 67 {
		goto d
	}
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = u
e:
	c = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	d = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	Fn1843(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 224
	return
c:
	Fn1758(m, 42, 56320)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	g = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = G
	Fn795(m, b+160, b+128, b+112)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	i = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	Fn795(m, b+176, b+96, b+80)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if o == 5 {
		goto c
	}
	J = int64(*(*uint32)(unsafe.Add(a, uint32(b)+184)))
	if J == 5 {
		goto c
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = O
	Fn1860(m, l0, b+64, b+48)
	a = m.M
	goto f
d:
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	Fn694(m, b+208, b+32)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto e
	}
a:
	return
}
func Fn856(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var A, f, B, k, e, g, d, C, D, E, F, G, H, l, h, n int32
	var o, I, J, p, q, r, b, K, c, s, t, L, N, i, j int32
	var O, u, v, w float64
	var x, y, P, Q, R, S, T, U, V, W, z int64
	_, _ = I, J
	A = 0
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	O = *(*float64)(unsafe.Add(a, uint32(l1)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(O))+23)))
	if B == A {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[119])) = 2
e:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	return
d:
	u = *(*float64)(unsafe.Add(a, _consts[117]))
	if base.F64_ne(u, float64(0)) != 0 {
		w = u
		goto f
	}
	k = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
	e = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[5]))))
	g = k * 12
	d = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[6])))
	C = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[7])))
	if uint32(C) <= uint32(d) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[6]))) = d + e
	D = *(*int32)(unsafe.Add(a, _consts[8]))
	E = -2
	*(*uint8)(unsafe.Add(a, uint32(D+int32(uint32(d)>>4)))) = uint8(E)
	if e == 0 {
		l = d
		goto a
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, G+d, F, e)
	h = d
h:
	*(*int64)(unsafe.Add(a, _consts[120])) = 195
	n = 2147483647
	if uint32(h) < uint32(n) {
		goto i
	}
	o = n
j:
	v = base.F64_convert_i32_u(o)
	*(*float64)(unsafe.Add(a, _consts[117])) = v
	w = v
f:
	I = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = 1
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, _consts[121])) = x
	J = 8
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, _consts[122])) = y
	*(*int64)(unsafe.Add(a, _consts[123])) = x
	*(*int64)(unsafe.Add(a, _consts[124])) = y
	p = base.I32_trunc_sat_f64_u(w)
	q = 2147483647
	if uint32(p) < uint32(q) {
		goto k
	}
	r = q
l:
	b = f + r
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(b))) = l3
	if 0 < l5 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = -1
b:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = -1
n:
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = -1
o:
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = -1
p:
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = -1
q:
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = -1
r:
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = -1
s:
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = -1
	s = -1
	i = s
	j = s
c:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	goto e
a:
	h = l
	goto h
g:
	H = Fn1760(m, e, 0)
	a = m.M
	l = H
	goto a
i:
	o = h
	goto j
k:
	r = p
	goto l
t:
	W = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = W
	t = -1
	if uint32(l5) < 9 {
		i = t
		j = t
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+68))
	N = *(*int32)(unsafe.Add(a, uint32(c)+64))
	i = N
	j = L
	goto c
u:
	V = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = V
	if l5 != 7 {
		goto t
	}
	goto s
v:
	U = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = U
	if 6 < uint32(l5) {
		goto u
	}
	goto r
w:
	T = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = T
	if l5 != 5 {
		goto v
	}
	goto q
x:
	S = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = S
	if 4 < uint32(l5) {
		goto w
	}
	goto p
y:
	R = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = R
	if l5 != 3 {
		goto x
	}
	goto o
z:
	Q = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = Q
	if 2 < uint32(l5) {
		goto y
	}
	goto n
m:
	K = *(*int32)(unsafe.Add(a, _consts[125]))
	c = f + K
	P = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = P
	if l5 != 1 {
		goto z
	}
	goto b
	goto b
}
func Fn859(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aq, ar, as, n, I, J, t, K, L, N, b, at, d, i, au, av int32
	var aw, u, ax, o, v, e, ay, az, aA, aB, aC, w, aD, aE, aF, aG int32
	var O, p, x, f, aH, aI, aJ, aK, aL, aM, aN, g, j, aO, aP, aQ int32
	var y, aR, q, z, h, aS, aT, aU, aV, aW, A, aX, aY, aZ, a0, k int32
	var P, B, Q, R, a1, a2, a3, S, T, U, l int32
	var a4, c, V, W, X float64
	var a5, a6, Y, C, a7, a8, Z, aa, D, ab, E, ac, ad, r, ae, af int64
	var ag, a9, ba, bb, ah, F, bc, bd, ai, aj, G, ak, H, al, am, s int64
	var an, ao, ap, be int64
	_, _, _, _, _, _, _, _, _ = as, av, aD, aG, aP, aX, a0, a1, a2
	aq = l0
	ar = l1
	as = 0
	n = *(*int32)(unsafe.Add(a, _consts[126]))
	I = n + 1
	J = I * 24
	t = *(*int32)(unsafe.Add(a, _consts[127]))
	if t < J {
		goto h
	}
	a4 = *(*float64)(unsafe.Add(a, _consts[99]))
	X = a4
i:
	a2 = 0
	*(*int32)(unsafe.Add(a, _consts[126])) = I
	a3 = *(*int32)(unsafe.Add(a, _consts[1]))
	S = n*24 + base.I32_trunc_sat_f64_u(X)
	T = 2147483647
	if uint32(S) < uint32(T) {
		goto j
	}
	U = T
k:
	l = a3 + U
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+1)) = uint8(ar)
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(aq)
	return n
h:
	if t != 0 {
		goto l
	}
	c = float64(8192)
m:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto d
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto d
	}
	N = base.I32_trunc_sat_f64_s(c)
n:
	b = N
o:
	if b < J {
		b = b << 1
		goto o
	}
	if uint32(b) < 8193 {
		goto p
	}
	at = m.G0
	d = at - 32
	m.G0 = d
	i = b
e:
	au = *(*int32)(unsafe.Add(a, _consts[22]))
	if au != 0 {
		goto q
	}
	Fn1762(m)
	a = m.M
	goto e
d:
	if base.F64_lt(c, float64(0)) != 0 {
		goto r
	}
	K = 2147483647
s:
	if base.F64_ne(c, c) != 0 {
		goto t
	}
	L = K
u:
	N = L
	goto n
l:
	c = base.F64_convert_i32_s(t)
	goto m
r:
	K = -2147483648
	goto s
t:
	L = 0
	goto u
a:
	P = 2147483647
	if uint32(k) < uint32(P) {
		goto v
	}
	B = P
w:
	V = base.F64_convert_i32_u(B)
	W = *(*float64)(unsafe.Add(a, _consts[99]))
	if base.F64_eq(W, float64(0)) != 0 {
		goto f
	}
	Q = n * 24
	if Q == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, R+B, R+base.I32_trunc_sat_f64_u(W), Q)
f:
	*(*int64)(unsafe.Add(a, _consts[128])) = 195
	a1 = 0
	*(*float64)(unsafe.Add(a, _consts[99])) = V
	*(*int32)(unsafe.Add(a, _consts[127])) = b
	X = V
	goto i
p:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b+7)>>3))+uint32(_consts[84]))))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(O<<1)+uint32(_consts[5]))))
	x = O * 12
	f = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[6])))
	aH = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[7])))
	if uint32(aH) <= uint32(f) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[6]))) = f + p
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[8]))
	aK = 254
	*(*uint8)(unsafe.Add(a, uint32(aJ+int32(uint32(f)>>4)))) = uint8(aK)
	if p == aI {
		k = f
		goto a
	}
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, aM+f, aL, p)
	k = f
	goto a
y:
	k = w
	goto a
z:
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = aE
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	a9 = *(*int64)(unsafe.Add(a, _consts[130]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(a9) >> 20)
	aF = *(*int32)(unsafe.Add(a, _consts[131]))
	aG = Fn1732(m, aF, 33561946, d)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = d + 32
	goto y
A:
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[6]))) = e + o
	az = *(*int32)(unsafe.Add(a, _consts[8]))
	aA = -2
	*(*uint8)(unsafe.Add(a, uint32(az+int32(uint32(e)>>4)))) = uint8(aA)
	if o == 0 {
		w = e
		goto b
	}
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, aC+e, aB, o)
	w = e
	goto b
q:
	av = 0
	a5 = *(*int64)(unsafe.Add(a, _consts[132]))
	a6 = *(*int64)(unsafe.Add(a, _consts[133]))
	Y = a5 + a6
	C = int64(*(*uint32)(unsafe.Add(a, _consts[134])))
	a7 = *(*int64)(unsafe.Add(a, _consts[135]))
	if a7 < 51 {
		E = C
		goto B
	}
	a8 = *(*int64)(unsafe.Add(a, _consts[136]))
	Z = a8 << 1
	aa = 134217728
	if Z < aa {
		goto C
	}
	D = aa
D:
	if C < D {
		goto E
	}
	ab = C
F:
	E = ab
B:
	ac = 134217728
	ad = int64(*(*uint32)(unsafe.Add(a, _consts[129])))
	if uint64(ad) < uint64(ac) {
		goto G
	}
	r = 0
H:
	ae = 1048576
	if uint64(ae) < uint64(r) {
		goto I
	}
	af = ae
J:
	if uint64(r) < uint64(E) {
		goto K
	}
	ag = E
L:
	if Y < ag {
		goto M
	}
	*(*int64)(unsafe.Add(a, _consts[132])) = 0
	Fn1781(m, Y)
	a = m.M
M:
	if uint32(i) < 8193 {
		goto N
	}
	aw = Fn1782(m, i, 0)
	a = m.M
	w = aw
	goto b
C:
	D = Z
	goto D
E:
	ab = D
	goto F
G:
	r = int64(uint64(ac-ad) >> 2)
	goto H
I:
	af = r
	goto J
K:
	ag = af
	goto L
N:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[84]))))
	ax = Fn1780(m, u)
	a = m.M
	if ax == 0 {
		goto z
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[5]))))
	v = u * 12
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[6])))
	ay = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[7])))
	if uint32(ay) <= uint32(e) {
		i = o
		goto e
	}
	goto A
x:
	aN = m.G0
	g = aN - 32
	m.G0 = g
	j = p
g:
	aO = *(*int32)(unsafe.Add(a, _consts[22]))
	if aO != 0 {
		goto O
	}
	Fn1762(m)
	a = m.M
	goto g
P:
	k = A
	goto a
Q:
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = aY
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	be = *(*int64)(unsafe.Add(a, _consts[130]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(be) >> 20)
	aZ = *(*int32)(unsafe.Add(a, _consts[131]))
	a0 = Fn1732(m, aZ, 33561946, g)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = g + 32
	goto P
R:
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[6]))) = h + q
	aT = *(*int32)(unsafe.Add(a, _consts[8]))
	aU = -2
	*(*uint8)(unsafe.Add(a, uint32(aT+int32(uint32(h)>>4)))) = uint8(aU)
	if q == 0 {
		A = h
		goto c
	}
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, aW+h, aV, q)
	A = h
	goto c
O:
	aP = 0
	ba = *(*int64)(unsafe.Add(a, _consts[132]))
	bb = *(*int64)(unsafe.Add(a, _consts[133]))
	ah = ba + bb
	F = int64(*(*uint32)(unsafe.Add(a, _consts[134])))
	bc = *(*int64)(unsafe.Add(a, _consts[135]))
	if bc < 51 {
		H = F
		goto S
	}
	bd = *(*int64)(unsafe.Add(a, _consts[136]))
	ai = bd << 1
	aj = 134217728
	if ai < aj {
		goto T
	}
	G = aj
U:
	if F < G {
		goto V
	}
	ak = F
W:
	H = ak
S:
	al = 134217728
	am = int64(*(*uint32)(unsafe.Add(a, _consts[129])))
	if uint64(am) < uint64(al) {
		goto X
	}
	s = 0
Y:
	an = 1048576
	if uint64(an) < uint64(s) {
		goto Z
	}
	ao = an
aa:
	if uint64(s) < uint64(H) {
		goto ab
	}
	ap = H
ac:
	if ah < ap {
		goto ad
	}
	*(*int64)(unsafe.Add(a, _consts[132])) = 0
	Fn1781(m, ah)
	a = m.M
ad:
	if uint32(j) < 8193 {
		goto ae
	}
	aQ = Fn1782(m, j, 0)
	a = m.M
	A = aQ
	goto c
T:
	G = ai
	goto U
V:
	ak = G
	goto W
X:
	s = int64(uint64(al-am) >> 2)
	goto Y
Z:
	ao = s
	goto aa
ab:
	ap = ao
	goto ac
ae:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+7)>>3))+uint32(_consts[84]))))
	aR = Fn1780(m, y)
	a = m.M
	if aR == 0 {
		goto Q
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[5]))))
	z = y * 12
	h = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[6])))
	aS = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[7])))
	if uint32(aS) <= uint32(h) {
		j = q
		goto g
	}
	goto R
v:
	B = k
	goto w
j:
	U = S
	goto k
}
func Fn867(m *base.Module, l0 int32) {
	a := m.M
	var aw float64
	var k, s, t, u, Q, v, R, b, S, w, ax, c, h, ay, az, aA int32
	var x, aB, l, y, d, aC, aD, aE, aF, aG, z, aH, aI, aJ, aK, T int32
	var n, A, e, aL, aM, aN, aO, aP, f, i, aQ, aR, aS, B, aT, o int32
	var C, g, aU, aV, aW, aX, aY, D, aZ, a0, a1, a2, j, U, E, V int32
	var W, p, F, X, a3, G, H, Y, Z, aa, I, a4, a5, a6, ab, ac int32
	var a7 int32
	var a8, a9, ad, J, ba, bb, ae, af, K, ag, L, ah, ai, q, aj, ak int64
	var al, bc, bd, be, am, N, bf, bg, an, ao, O, ap, P, aq, ar, r int64
	var as, at, au, bh, av int64
	_, _, _, _, _, _, _, _ = az, aH, aK, aR, aZ, a2, a4, a7
	aw = *(*float64)(unsafe.Add(a, _consts[137]))
	if base.F64_ne(aw, float64(0)) != 0 {
		goto d
	}
	k = 0
	*(*int32)(unsafe.Add(a, _consts[138])) = k
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	t = s + 11020
	u = k
	Q = k
	v = k
g:
	R = int32(*(*int8)(unsafe.Add(a, uint32(t+u))))
	b = int32(int64(R&127<<(uint(v)%32)) | int64(Q))
	S = u + 1
	if R < 0 {
		u = S
		Q = b
		v = v + 7
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[138])) = S
	w = b * 5
	if uint32(w) < 8193 {
		goto h
	}
	ax = m.G0
	c = ax - 32
	m.G0 = c
	h = w
e:
	ay = *(*int32)(unsafe.Add(a, _consts[22]))
	if ay != 0 {
		goto i
	}
	Fn1762(m)
	a = m.M
	goto e
d:
	av = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
	*(*int64)(unsafe.Add(a, uint32(l0))) = av
	return
a:
	U = 2147483647
	if uint32(j) < uint32(U) {
		goto j
	}
	E = U
k:
	if b < 1 {
		goto l
	}
	V = s + E
	W = 0
	p = W
	F = W
m:
	*(*int32)(unsafe.Add(a, uint32(V+p<<2))) = F
	X = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[138]))
	G = a3
	H = X
	Y = X
n:
	Z = int32(*(*int8)(unsafe.Add(a, uint32(t+G))))
	aa = int32(int64(Z&127<<(uint(H)%32)) | int64(Y))
	I = G + 1
	if Z < 0 {
		G = I
		H = H + 7
		Y = aa
		goto n
	}
	a4 = 0
	*(*int32)(unsafe.Add(a, _consts[138])) = I
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(t+I))))
	*(*uint8)(unsafe.Add(a, uint32(V+b<<2+p))) = uint8(a5)
	a6 = *(*int32)(unsafe.Add(a, _consts[138]))
	ab = 1
	*(*int32)(unsafe.Add(a, _consts[138])) = a6 + ab
	ac = p + ab
	if ac != b {
		p = ac
		F = aa + F
		goto m
	}
l:
	*(*int64)(unsafe.Add(a, _consts[139])) = 195
	a7 = 0
	*(*float64)(unsafe.Add(a, _consts[137])) = base.F64_convert_i32_u(E)
	*(*int32)(unsafe.Add(a, _consts[140])) = b
	goto d
h:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(w+7)>>3))+uint32(_consts[84]))))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(T<<1)+uint32(_consts[5]))))
	A = T * 12
	e = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[6])))
	aL = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[7])))
	if uint32(aL) <= uint32(e) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[6]))) = e + n
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[8]))
	aO = 254
	*(*uint8)(unsafe.Add(a, uint32(aN+int32(uint32(e)>>4)))) = uint8(aO)
	if n == aM {
		j = e
		goto a
	}
	base.MemoryFill(m, s+e, int32(0), n)
	j = e
	goto a
p:
	j = z
	goto a
q:
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = aI
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	bc = *(*int64)(unsafe.Add(a, _consts[130]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(bc) >> 20)
	aJ = *(*int32)(unsafe.Add(a, _consts[131]))
	aK = Fn1732(m, aJ, 33561946, c)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = c + 32
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[6]))) = d + l
	aD = *(*int32)(unsafe.Add(a, _consts[8]))
	aE = -2
	*(*uint8)(unsafe.Add(a, uint32(aD+int32(uint32(d)>>4)))) = uint8(aE)
	if l == 0 {
		z = d
		goto b
	}
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, aG+d, aF, l)
	z = d
	goto b
i:
	az = 0
	a8 = *(*int64)(unsafe.Add(a, _consts[132]))
	a9 = *(*int64)(unsafe.Add(a, _consts[133]))
	ad = a8 + a9
	J = int64(*(*uint32)(unsafe.Add(a, _consts[134])))
	ba = *(*int64)(unsafe.Add(a, _consts[135]))
	if ba < 51 {
		L = J
		goto s
	}
	bb = *(*int64)(unsafe.Add(a, _consts[136]))
	ae = bb << 1
	af = 134217728
	if ae < af {
		goto t
	}
	K = af
u:
	if J < K {
		goto v
	}
	ag = J
w:
	L = ag
s:
	ah = 134217728
	ai = int64(*(*uint32)(unsafe.Add(a, _consts[129])))
	if uint64(ai) < uint64(ah) {
		goto x
	}
	q = 0
y:
	aj = 1048576
	if uint64(aj) < uint64(q) {
		goto z
	}
	ak = aj
A:
	if uint64(q) < uint64(L) {
		goto B
	}
	al = L
C:
	if ad < al {
		goto D
	}
	*(*int64)(unsafe.Add(a, _consts[132])) = 0
	Fn1781(m, ad)
	a = m.M
D:
	if uint32(h) < 8193 {
		goto E
	}
	aA = Fn1782(m, h, 0)
	a = m.M
	z = aA
	goto b
t:
	K = ae
	goto u
v:
	ag = K
	goto w
x:
	q = int64(uint64(ah-ai) >> 2)
	goto y
z:
	ak = q
	goto A
B:
	al = ak
	goto C
E:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+7)>>3))+uint32(_consts[84]))))
	aB = Fn1780(m, x)
	a = m.M
	if aB == 0 {
		goto q
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[5]))))
	y = x * 12
	d = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[6])))
	aC = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[7])))
	if uint32(aC) <= uint32(d) {
		h = l
		goto e
	}
	goto r
o:
	aP = m.G0
	f = aP - 32
	m.G0 = f
	i = n
f:
	aQ = *(*int32)(unsafe.Add(a, _consts[22]))
	if aQ != 0 {
		goto F
	}
	Fn1762(m)
	a = m.M
	goto f
G:
	j = D
	goto a
H:
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = a0
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	bh = *(*int64)(unsafe.Add(a, _consts[130]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(bh) >> 20)
	a1 = *(*int32)(unsafe.Add(a, _consts[131]))
	a2 = Fn1732(m, a1, 33561946, f)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = f + 32
	goto G
I:
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[6]))) = g + o
	aV = *(*int32)(unsafe.Add(a, _consts[8]))
	aW = -2
	*(*uint8)(unsafe.Add(a, uint32(aV+int32(uint32(g)>>4)))) = uint8(aW)
	if o == 0 {
		D = g
		goto c
	}
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, aY+g, aX, o)
	D = g
	goto c
F:
	aR = 0
	bd = *(*int64)(unsafe.Add(a, _consts[132]))
	be = *(*int64)(unsafe.Add(a, _consts[133]))
	am = bd + be
	N = int64(*(*uint32)(unsafe.Add(a, _consts[134])))
	bf = *(*int64)(unsafe.Add(a, _consts[135]))
	if bf < 51 {
		P = N
		goto J
	}
	bg = *(*int64)(unsafe.Add(a, _consts[136]))
	an = bg << 1
	ao = 134217728
	if an < ao {
		goto K
	}
	O = ao
L:
	if N < O {
		goto M
	}
	ap = N
N:
	P = ap
J:
	aq = 134217728
	ar = int64(*(*uint32)(unsafe.Add(a, _consts[129])))
	if uint64(ar) < uint64(aq) {
		goto O
	}
	r = 0
P:
	as = 1048576
	if uint64(as) < uint64(r) {
		goto Q
	}
	at = as
R:
	if uint64(r) < uint64(P) {
		goto S
	}
	au = P
T:
	if am < au {
		goto U
	}
	*(*int64)(unsafe.Add(a, _consts[132])) = 0
	Fn1781(m, am)
	a = m.M
U:
	if uint32(i) < 8193 {
		goto V
	}
	aS = Fn1782(m, i, 0)
	a = m.M
	D = aS
	goto c
K:
	O = an
	goto L
M:
	ap = O
	goto N
O:
	r = int64(uint64(aq-ar) >> 2)
	goto P
Q:
	at = r
	goto R
S:
	au = at
	goto T
V:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[84]))))
	aT = Fn1780(m, B)
	a = m.M
	if aT == 0 {
		goto H
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[5]))))
	C = B * 12
	g = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[6])))
	aU = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[7])))
	if uint32(aU) <= uint32(g) {
		i = o
		goto f
	}
	goto I
j:
	E = j
	goto k
}
func Fn881(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var S, b, o, c, f, T, p, U, q, V, h, r, s, W, X, t int32
	var u, Y, v, w, Z, aa, ab, x, ac, ad, i, ae, af, ag, j, ah int32
	var ai, y, aj, ak, al, am, d, z, A, B, an, ao, ap, C, D, aq int32
	var E, F, ar, as, at, au int32
	var av, e, aw, g float64
	var G, H, I, J, K, k, L, ax, ay, az, aA, aB, l, N, O, P int64
	var aC, n, aD, aE, Q, R int64
	S = m.G0
	b = S - 48
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	av = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = base.I32_trunc_sat_f64_u(av)
	f = o + c
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	if T != 0 {
		goto e
	}
	e = *(*float64)(unsafe.Add(a, uint32(l2)))
	p = *(*int32)(unsafe.Add(a, uint32(f)+16))
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	H = G + -1
	if 3 < uint64(H) {
		goto b
	}
	switch base.I32_wrap_i64(H) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto j
	}
	I = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(I) {
		goto k
	}
	J = I
l:
	k = J
f:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = L
	W = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(W)
	*(*int64)(unsafe.Add(a, uint32(f))) = k
	if c == 0 {
		goto a
	}
	X = 0
	t = *(*int32)(unsafe.Add(a, _consts[22]))
	if t == X {
		goto a
	}
	u = int32(uint32(c) >> 4)
	if uint32(c) < uint32(t) {
		goto m
	}
	Y = *(*int32)(unsafe.Add(a, _consts[24]))
	v = int32(uint32(c) >> 5)
	w = Y + v&134217472 + v&224
	ax = *(*int64)(unsafe.Add(a, uint32(w)))
	ay = *(*int64)(unsafe.Add(a, uint32(w)+16))
	if ax&(int64(1)<<(uint(base.I64_extend_i32_u(u))%64))&(ay^-1) == 0 {
		goto n
	}
m:
	Z = *(*int32)(unsafe.Add(a, _consts[23]))
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(Z+int32(uint32(c)>>9)))) = uint8(aa)
n:
	ab = *(*int32)(unsafe.Add(a, _consts[8]))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(ab+u))))
	if x == 32 {
		goto a
	}
	if x == 246 {
		goto a
	}
	ac = 32
	ad = *(*int32)(unsafe.Add(a, _consts[77]))
	i = int32(uint32(c) >> 13)
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad+i))))
	switch ae + -1 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
a:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(f)+34)))
	if am != 0 {
		goto q
	}
	aw = *(*float64)(unsafe.Add(a, _consts[141]))
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aA
	Fn1842(m, b+32, base.I32_trunc_sat_f64_u(aw), b+16)
	a = m.M
q:
	if p == 0 {
		goto e
	}
	d = p
r:
	z = o + d
	A = *(*int32)(unsafe.Add(a, uint32(z)+24))
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = 0
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aB
	l = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	B = b + 32
	g = *(*float64)(unsafe.Add(a, uint32(b)))
	N = l + -1
	if 3 < uint64(N) {
		goto c
	}
	switch base.I32_wrap_i64(N) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto s
	}
	O = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(O) {
		goto t
	}
	P = O
u:
	n = P
g:
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(ao+d)+16)) = n
	if d == an {
		goto d
	}
	ap = 0
	C = *(*int32)(unsafe.Add(a, _consts[22]))
	if C == ap {
		goto d
	}
	D = int32(uint32(d) >> 4)
	if uint32(d) < uint32(C) {
		goto v
	}
	aq = *(*int32)(unsafe.Add(a, _consts[24]))
	E = int32(uint32(d) >> 5)
	F = aq + E&134217472 + E&224
	aD = *(*int64)(unsafe.Add(a, uint32(F)))
	aE = *(*int64)(unsafe.Add(a, uint32(F)+16))
	if aD&(int64(1)<<(uint(base.I64_extend_i32_u(D))%64))&(aE^-1) == 0 {
		goto w
	}
v:
	ar = *(*int32)(unsafe.Add(a, _consts[23]))
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(ar+int32(uint32(d)>>9)))) = uint8(as)
w:
	at = *(*int32)(unsafe.Add(a, _consts[8]))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at+D))))
	switch au + -246 {
	case 0, 2:
		goto d
	default:
	}
	Fn1783(m, d, 248)
	a = m.M
d:
	Fn1741(m, d)
	a = m.M
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(B))) = Q
	if A != 0 {
		d = A
		goto r
	}
e:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	m.G0 = b + 48
	return
b:
	k = G<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto f
j:
	if base.F64_ge(e, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
x:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto h
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto h
	}
	s = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
y:
	k = base.I64_extend_i32_u(s) | -2212217395085312
	goto f
k:
	J = 9221120237041090560
	goto l
h:
	U = 0
	q = Fn1738(m, U, 4)
	a = m.M
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	h = q + V
	K = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(h))) = base.F64_lt(e, float64(0))
	if uint64(K) < 4294967296 {
		goto z
	}
	r = 2
A:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = r
	s = q
	goto y
z:
	r = 1
	goto A
i:
	al = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(al+int32(uint32(c)>>4)))) = uint8(ac)
	goto a
p:
	if c&8191 != 0 {
		goto a
	}
	goto i
o:
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[78]))
	j = ag + i*12
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if ah&8 == af {
		y = i
		goto B
	}
	ai = *(*int32)(unsafe.Add(a, uint32(j)+8))
	y = ai
B:
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	ak = base.I32_rem_u_s(c-y<<13, aj)
	if ak == 0 {
		goto i
	}
	goto a
c:
	n = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto g
s:
	if base.F64_ge(g, float64(0)) == 0 {
		goto C
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto c
	}
C:
	aC = Fn1859(m, g)
	a = m.M
	n = aC
	goto g
t:
	P = 9221120237041090560
	goto u
}
func Fn899(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, b, i, j, h, f, u, v, w, x, d, y, k, g, l, n int32
	var z, A, o, B, C int32
	var p, D, E, e, c, q, F, r, G, s, H int64
	var I float64
	t = m.G0
	b = t - 272
	m.G0 = b
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = p
	i = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[5]))))
	h = i * 12
	f = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[6])))
	u = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[7])))
	if uint32(u) <= uint32(f) {
		x = Fn1760(m, j, 72)
		a = m.M
		d = x
	} else {
		*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[6]))) = f + j
		v = *(*int32)(unsafe.Add(a, _consts[8]))
		w = 72
		*(*uint8)(unsafe.Add(a, uint32(v+int32(uint32(f)>>4)))) = uint8(w)
		d = f
	}
	y = 0
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	g = k + d
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 8
	l = d + 16
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	base.MemoryFill(m, k+l, int32(0), int32(64))
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = E
	Fn1834(m, d, 0, b+128)
	a = m.M
	e = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	n = 1
	Fn1834(m, d, n, b+112)
	a = m.M
	q = 2
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	Fn1834(m, d, 2, b+96)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	Fn1834(m, d, 3, b+80)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	Fn1834(m, d, 4, b+64)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	Fn1834(m, d, 5, b+48)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_s(l2)
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	F = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	Fn1834(m, d, 6, b+32)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(n) < uint32(z+-11) {
	} else {
		A = *(*int32)(unsafe.Add(a, _consts[1]))
		I = *(*float64)(unsafe.Add(a, uint32(l1)))
		o = A + base.I32_trunc_sat_f64_u(I)
		B = *(*int32)(unsafe.Add(a, uint32(o)+20))
		*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_s(B)
		r = 1
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = r
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
		G = *(*int64)(unsafe.Add(a, uint32(b)+144))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
		Fn1834(m, d, 1, b+16)
		a = m.M
		C = *(*int32)(unsafe.Add(a, uint32(o)))
		*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_s(C)
		s = 72
		*(*int64)(unsafe.Add(a, uint32(b)+264)) = s
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
		H = *(*int64)(unsafe.Add(a, uint32(b)+256))
		*(*int64)(unsafe.Add(a, uint32(b))) = H
		Fn1834(m, d, 7, b)
		a = m.M
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(d)
	m.G0 = b + 272
	return
}
func Fn939(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var y, a, z, A, B, C, h, i, j, D, E, k, l, n int32
	var o, p, F, G, H, I, J, K, q, L, N, O, P, Q, R int64
	var r, S, c, s, f, t, u, d, v, g, w, x, e float64
	y = m.G0
	a = y - 160
	m.G0 = a
	o = 0
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = o
	if 4294965248 <= uint32(l3+-57344) {
		goto c
	}
	e = float64(0)
a:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(b, uint32(l0))) = e
	m.G0 = a + 160
	return
c:
	if 56319 < uint32(l3) {
		goto d
	}
	r = base.F64_convert_i32_s(l2 + 1)
	z = *(*int32)(unsafe.Add(b, _consts[1]))
	S = *(*float64)(unsafe.Add(b, uint32(l1)))
	A = *(*int32)(unsafe.Add(b, uint32(z+base.I32_trunc_sat_f64_u(S))))
	if base.F64_ne(r, base.F64_convert_i32_s(A)) != 0 {
		goto e
	}
	e = float64(1)
	goto a
d:
	if l2 != 0 {
		goto f
	}
	e = float64(1)
	goto a
e:
	p = 1
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = p
	*(*float64)(unsafe.Add(b, uint32(a)+128)) = r
	F = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = F
	G = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = p
	Fn577(m, a+144, a+32, a+16)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+152))
	if I == 1 {
		h = a + 144
		goto g
	}
	J = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = K
	Fn489(m, a+112, a)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	h = a + 112
g:
	c = *(*float64)(unsafe.Add(b, uint32(h)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto h
	}
	j = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
i:
	if j&64512 != 56320 {
		goto j
	}
	u = float64(0)
k:
	e = u
	goto a
b:
	return
h:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		i = 0
		goto l
	}
	s = float64(4.294967296e+09)
	f = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), s)), c)
	if base.F64_lt(f, float64(0)) != 0 {
		goto m
	}
	t = f
n:
	i = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(t))
l:
	j = i
	goto i
m:
	t = base.F64_add(f, s)
	goto n
j:
	u = float64(1)
	goto k
f:
	q = 1
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = q
	*(*float64)(unsafe.Add(b, uint32(a)+96)) = base.F64_convert_i32_s(l2 + -1)
	L = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = L
	N = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = q
	Fn577(m, a+144, a+80, a+64)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	P = *(*int64)(unsafe.Add(b, uint32(a)+152))
	if P == 1 {
		k = a + 144
		goto o
	}
	Q = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = R
	Fn489(m, a+112, a+48)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	k = a + 112
o:
	d = *(*float64)(unsafe.Add(b, uint32(k)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto p
	}
	n = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
q:
	if n&64512 != 55296 {
		goto r
	}
	x = float64(0)
s:
	e = x
	goto a
p:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		l = 0
		goto t
	}
	v = float64(4.294967296e+09)
	g = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), v)), d)
	if base.F64_lt(g, float64(0)) != 0 {
		goto u
	}
	w = g
v:
	l = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(w))
t:
	n = l
	goto q
u:
	w = base.F64_add(g, v)
	goto v
r:
	x = float64(1)
	goto s
}
func Fn942(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, v, P, Q, l, n, h, aH, c, i, aI, aJ, aK, w, aL, o int32
	var x, d, aM, aN, aO, aP, aQ, y, aR, aS, aT, aU, R, p, z, e int32
	var aV, aW, aX, aY, aZ, f, j, a0, a1, a2, A, a3, q, B, g, a4 int32
	var a5, a6, a7, a8, C, a9, ba, bb, bc, k, S, r, D, E, s, bd int32
	var T, U, V, W, be, F, bf, X, Y, Z, aa, bg, bh, G, H, bi int32
	var ab, ac, ad, ae, bj, bk, af, ag, ah, ai, aj, ak, al, bl, am, an int32
	var ao int32
	var bm, bn, ap, I, bo, bp, aq, ar, J, as, K, at, au, t, av, aw int64
	var ax, bq, br, bs, ay, L, bt, bu, az, aA, N, aB, O, aC, aD, u int64
	var aE, aF, aG, bv int64
	_, _, _, _, _, _ = aJ, aR, aU, a1, a9, bc
	b = *(*int32)(unsafe.Add(a, _consts[1]))
	v = b + l0
	P = *(*int32)(unsafe.Add(a, uint32(v)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(v)+8))
	l = 32
h:
	n = l << 1
	if l < l1<<1 {
		l = n
		goto h
	}
	h = l + -1
	if P != 0 {
		af = P
		goto d
	}
	if uint32(n) < 8193 {
		goto i
	}
	aH = m.G0
	c = aH - 32
	m.G0 = c
	i = n
e:
	aI = *(*int32)(unsafe.Add(a, _consts[22]))
	if aI != 0 {
		goto j
	}
	Fn1762(m)
	a = m.M
	goto e
d:
	ag = b + af
	ah = l2 & h
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(ag+ah<<1))))
	if ai != 0 {
		goto k
	}
	return 0
a:
	S = 2147483647
	if uint32(k) < uint32(S) {
		goto l
	}
	r = S
m:
	if l1 < 1 {
		goto f
	}
	D = b + r
	E = b + Q + 8
	if l1 == 1 {
		H = 0
		goto n
	}
	s = 0
o:
	bd = *(*int32)(unsafe.Add(a, uint32(E+s*12)))
	T = bd
p:
	U = T & h
	V = 1
	W = D + U<<(uint(V)%32)
	be = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	if be != 0 {
		T = U + V
		goto p
	}
	F = s | 1
	*(*uint16)(unsafe.Add(a, uint32(W))) = uint16(F)
	bf = *(*int32)(unsafe.Add(a, uint32(E+F*12)))
	X = bf
q:
	Y = X & h
	Z = 1
	aa = D + Y<<(uint(Z)%32)
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	if bg != 0 {
		X = Y + Z
		goto q
	}
	bh = F + 1
	*(*uint16)(unsafe.Add(a, uint32(aa))) = uint16(bh)
	G = s + 2
	if G != l1&2147483646 {
		s = G
		goto o
	}
	if l1&1 == 0 {
		goto f
	}
	H = G
n:
	bi = *(*int32)(unsafe.Add(a, uint32(E+H*12)))
	ab = bi
r:
	ac = ab & h
	ad = 1
	ae = D + ac<<(uint(ad)%32)
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	if bj != 0 {
		ab = ac + ad
		goto r
	}
	bk = H + 1
	*(*uint16)(unsafe.Add(a, uint32(ae))) = uint16(bk)
f:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = r
	af = r
	goto d
i:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n)>>3))+uint32(_consts[84]))))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[5]))))
	z = R * 12
	e = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[6])))
	aV = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[7])))
	if uint32(aV) <= uint32(e) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[6]))) = e + p
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[8]))
	aY = 254
	*(*uint8)(unsafe.Add(a, uint32(aX+int32(uint32(e)>>4)))) = uint8(aY)
	if p == aW {
		k = e
		goto a
	}
	base.MemoryFill(m, b+e, int32(0), p)
	k = e
	goto a
t:
	k = y
	goto a
u:
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = aS
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	bq = *(*int64)(unsafe.Add(a, _consts[130]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(bq) >> 20)
	aT = *(*int32)(unsafe.Add(a, _consts[131]))
	aU = Fn1732(m, aT, 33561946, c)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = c + 32
	goto t
v:
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[6]))) = d + o
	aN = *(*int32)(unsafe.Add(a, _consts[8]))
	aO = -2
	*(*uint8)(unsafe.Add(a, uint32(aN+int32(uint32(d)>>4)))) = uint8(aO)
	if o == 0 {
		y = d
		goto b
	}
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, aQ+d, aP, o)
	y = d
	goto b
j:
	aJ = 0
	bm = *(*int64)(unsafe.Add(a, _consts[132]))
	bn = *(*int64)(unsafe.Add(a, _consts[133]))
	ap = bm + bn
	I = int64(*(*uint32)(unsafe.Add(a, _consts[134])))
	bo = *(*int64)(unsafe.Add(a, _consts[135]))
	if bo < 51 {
		K = I
		goto w
	}
	bp = *(*int64)(unsafe.Add(a, _consts[136]))
	aq = bp << 1
	ar = 134217728
	if aq < ar {
		goto x
	}
	J = ar
y:
	if I < J {
		goto z
	}
	as = I
A:
	K = as
w:
	at = 134217728
	au = int64(*(*uint32)(unsafe.Add(a, _consts[129])))
	if uint64(au) < uint64(at) {
		goto B
	}
	t = 0
C:
	av = 1048576
	if uint64(av) < uint64(t) {
		goto D
	}
	aw = av
E:
	if uint64(t) < uint64(K) {
		goto F
	}
	ax = K
G:
	if ap < ax {
		goto H
	}
	*(*int64)(unsafe.Add(a, _consts[132])) = 0
	Fn1781(m, ap)
	a = m.M
H:
	if uint32(i) < 8193 {
		goto I
	}
	aK = Fn1782(m, i, 0)
	a = m.M
	y = aK
	goto b
x:
	J = aq
	goto y
z:
	as = J
	goto A
B:
	t = int64(uint64(at-au) >> 2)
	goto C
D:
	aw = t
	goto E
F:
	ax = aw
	goto G
I:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[84]))))
	aL = Fn1780(m, w)
	a = m.M
	if aL == 0 {
		goto u
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[5]))))
	x = w * 12
	d = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[6])))
	aM = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[7])))
	if uint32(aM) <= uint32(d) {
		i = o
		goto e
	}
	goto v
s:
	aZ = m.G0
	f = aZ - 32
	m.G0 = f
	j = p
g:
	a0 = *(*int32)(unsafe.Add(a, _consts[22]))
	if a0 != 0 {
		goto J
	}
	Fn1762(m)
	a = m.M
	goto g
K:
	k = C
	goto a
L:
	a9 = 0
	ba = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = ba
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	bv = *(*int64)(unsafe.Add(a, _consts[130]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(bv) >> 20)
	bb = *(*int32)(unsafe.Add(a, _consts[131]))
	bc = Fn1732(m, bb, 33561946, f)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = f + 32
	goto K
M:
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[6]))) = g + q
	a5 = *(*int32)(unsafe.Add(a, _consts[8]))
	a6 = -2
	*(*uint8)(unsafe.Add(a, uint32(a5+int32(uint32(g)>>4)))) = uint8(a6)
	if q == 0 {
		C = g
		goto c
	}
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, a8+g, a7, q)
	C = g
	goto c
J:
	a1 = 0
	br = *(*int64)(unsafe.Add(a, _consts[132]))
	bs = *(*int64)(unsafe.Add(a, _consts[133]))
	ay = br + bs
	L = int64(*(*uint32)(unsafe.Add(a, _consts[134])))
	bt = *(*int64)(unsafe.Add(a, _consts[135]))
	if bt < 51 {
		O = L
		goto N
	}
	bu = *(*int64)(unsafe.Add(a, _consts[136]))
	az = bu << 1
	aA = 134217728
	if az < aA {
		goto O
	}
	N = aA
P:
	if L < N {
		goto Q
	}
	aB = L
R:
	O = aB
N:
	aC = 134217728
	aD = int64(*(*uint32)(unsafe.Add(a, _consts[129])))
	if uint64(aD) < uint64(aC) {
		goto S
	}
	u = 0
T:
	aE = 1048576
	if uint64(aE) < uint64(u) {
		goto U
	}
	aF = aE
V:
	if uint64(u) < uint64(O) {
		goto W
	}
	aG = O
X:
	if ay < aG {
		goto Y
	}
	*(*int64)(unsafe.Add(a, _consts[132])) = 0
	Fn1781(m, ay)
	a = m.M
Y:
	if uint32(j) < 8193 {
		goto Z
	}
	a2 = Fn1782(m, j, 0)
	a = m.M
	C = a2
	goto c
O:
	N = az
	goto P
Q:
	aB = N
	goto R
S:
	u = int64(uint64(aC-aD) >> 2)
	goto T
U:
	aF = u
	goto V
W:
	aG = aF
	goto X
Z:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+7)>>3))+uint32(_consts[84]))))
	a3 = Fn1780(m, A)
	a = m.M
	if a3 == 0 {
		goto L
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1)+uint32(_consts[5]))))
	B = A * 12
	g = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[6])))
	a4 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[7])))
	if uint32(a4) <= uint32(g) {
		j = q
		goto g
	}
	goto M
l:
	r = k
	goto m
k:
	aj = ah
	ak = ai
aa:
	al = ak & 65535
	bl = *(*int32)(unsafe.Add(a, uint32(b+Q+-4+al*12)))
	if bl == l2 {
		goto ab
	}
	am = 1
	an = (aj + am) & h
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(ag+an<<(uint(am)%32)))))
	if ao != 0 {
		aj = an
		ak = ao
		goto aa
	}
	return 0
ab:
	return al
}
func Fn953(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, p, g, e, q, r, s, h, t, u, v, w, i int32
	var x, y, j, c, k, z, A, f, B, C, D, E, l, d, n, F int64
	var G int64
	var H float64
	o = m.G0
	b = o - 96
	m.G0 = b
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	Fn641(m, b+80, b+48)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	H = *(*float64)(unsafe.Add(a, uint32(b)+80))
	e = g + base.I32_trunc_sat_f64_u(H)
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(q) < 3 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 2 < uint32(r) {
		goto e
	}
d:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j
a:
	z = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	B = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	Fn1159(m, b+80, b+32, b+16, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if u == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if v != 0 {
		goto g
	}
f:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = l
b:
	F = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	m.G0 = b + 96
	return
c:
	return
e:
	s = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = *(*int64)(unsafe.Add(a, uint32(g+s)+16))
	if c == 0 {
		k = 0
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
		goto a
	}
	if !(18444492273895866367 < uint64(c)) {
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
		goto a
	}
	if c&4398046511104 != 0 {
		h = b + 80
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto a
g:
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = *(*int64)(unsafe.Add(a, uint32(g+w)))
	if d == 0 {
		n = 0
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
		goto b
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
		goto b
	}
	if d&4398046511104 != 0 {
		i = b + 80
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto b
}
func Fn962(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn1758(m, 42, 36432)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn1758(m, 42, 36376)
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
	C = Fn912(m, b+96, b+80, g)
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
	Fn1696(m, b+112, b+64, b+48, b+32, b+16, b)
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
func Fn992(m *base.Module, l0 int32) {
	a := m.M
	var ap, aq, L, h, b, ar, as, i, j, at, c, k, au, av, aw, u int32
	var ax, p, v, d, ay, az, aA, aB, aC, w, aD, aE, aF, aG, N, q int32
	var x, e, aH, aI, aJ, aK, aL, f, l, aM, aN, aO, y, aP, r, z int32
	var g, aQ, aR, aS, aT, aU, A, aV, aW, aX, aY, n, aZ, a0, a1, O int32
	var B, a2, P, Q, R, C, S, a3, a4, a5, a6, T, U, V, a7, D int32
	var a8, a9, W, E, ba, bb, X, Y, F, Z, G, aa, ab, s, ac, ad int64
	var ae, bc, bd, be, af, H, bf, bg, ag, ah, I, ai, J, aj, ak, t int64
	var al, am, an, bh, o, ao int64
	var bi, K float64
	_, _, _, _, _, _, _, _, _ = ap, av, aD, aG, aN, aV, aY, a0, a4
	ap = 0
	aq = m.G0
	L = 16
	h = aq - L
	m.G0 = h
	b = *(*int32)(unsafe.Add(a, _consts[1]))
	ar = *(*int32)(unsafe.Add(a, _consts[110]))
	as = *(*int32)(unsafe.Add(a, uint32(b+ar)))
	i = L
g:
	if i*3 < as<<3+8 {
		i = i << 1
		goto g
	}
	j = i << 2
	if uint32(j) < 8193 {
		goto h
	}
	at = m.G0
	c = at - 32
	m.G0 = c
	k = j
d:
	au = *(*int32)(unsafe.Add(a, _consts[22]))
	if au != 0 {
		goto i
	}
	Fn1762(m)
	a = m.M
	goto d
a:
	aZ = 0
	*(*int32)(unsafe.Add(a, _consts[112])) = n
	if j == aZ {
		goto j
	}
	base.MemoryFill(m, b+n, int32(0), j)
j:
	a0 = 0
	*(*int32)(unsafe.Add(a, _consts[113])) = i
	a1 = *(*int32)(unsafe.Add(a, _consts[110]))
	O = *(*int32)(unsafe.Add(a, uint32(b+a1)))
	if O < 1 {
		goto k
	}
	B = 0
l:
	a2 = *(*int32)(unsafe.Add(a, _consts[110]))
	P = b + a2 + B<<4 + 8
	o = *(*int64)(unsafe.Add(a, uint32(P)))
	if 18444492273895866367 < uint64(o) {
		goto m
	}
	K = base.F64_reinterpret_i64(o)
e:
	Q = base.I32_trunc_sat_f64_u(K)
	R = 2147483647
	if uint32(Q) < uint32(R) {
		goto n
	}
	C = R
o:
	S = (int32(uint32(C)>>16) ^ C) * 2146121005
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(P)+12)))
	a4 = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[112]))
	a6 = *(*int32)(unsafe.Add(a, _consts[113]))
	T = int32(uint32(S)>>15) ^ a3 ^ S
p:
	U = T & (a6 + -1)
	V = b + a5 + U<<2
	a7 = *(*int32)(unsafe.Add(a, uint32(V)))
	if a7 != 0 {
		T = U + 1
		goto p
	}
	D = B + 1
	*(*int32)(unsafe.Add(a, uint32(V))) = D
	if D != O {
		B = D
		goto l
	}
k:
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ao
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
	m.G0 = h + 16
	return
h:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>3))+uint32(_consts[84]))))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1)+uint32(_consts[5]))))
	x = N * 12
	e = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[6])))
	aH = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[7])))
	if uint32(aH) <= uint32(e) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[6]))) = e + q
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[8]))
	aK = 254
	*(*uint8)(unsafe.Add(a, uint32(aJ+int32(uint32(e)>>4)))) = uint8(aK)
	if q == aI {
		n = e
		goto a
	}
	base.MemoryFill(m, b+e, int32(0), q)
	n = e
	goto a
r:
	n = w
	goto a
s:
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = aE
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	bc = *(*int64)(unsafe.Add(a, _consts[130]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(bc) >> 20)
	aF = *(*int32)(unsafe.Add(a, _consts[131]))
	aG = Fn1732(m, aF, 33561946, c)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = c + 32
	goto r
t:
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[6]))) = d + p
	az = *(*int32)(unsafe.Add(a, _consts[8]))
	aA = -2
	*(*uint8)(unsafe.Add(a, uint32(az+int32(uint32(d)>>4)))) = uint8(aA)
	if p == 0 {
		w = d
		goto b
	}
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, aC+d, aB, p)
	w = d
	goto b
i:
	av = 0
	a8 = *(*int64)(unsafe.Add(a, _consts[132]))
	a9 = *(*int64)(unsafe.Add(a, _consts[133]))
	W = a8 + a9
	E = int64(*(*uint32)(unsafe.Add(a, _consts[134])))
	ba = *(*int64)(unsafe.Add(a, _consts[135]))
	if ba < 51 {
		G = E
		goto u
	}
	bb = *(*int64)(unsafe.Add(a, _consts[136]))
	X = bb << 1
	Y = 134217728
	if X < Y {
		goto v
	}
	F = Y
w:
	if E < F {
		goto x
	}
	Z = E
y:
	G = Z
u:
	aa = 134217728
	ab = int64(*(*uint32)(unsafe.Add(a, _consts[129])))
	if uint64(ab) < uint64(aa) {
		goto z
	}
	s = 0
A:
	ac = 1048576
	if uint64(ac) < uint64(s) {
		goto B
	}
	ad = ac
C:
	if uint64(s) < uint64(G) {
		goto D
	}
	ae = G
E:
	if W < ae {
		goto F
	}
	*(*int64)(unsafe.Add(a, _consts[132])) = 0
	Fn1781(m, W)
	a = m.M
F:
	if uint32(k) < 8193 {
		goto G
	}
	aw = Fn1782(m, k, 0)
	a = m.M
	w = aw
	goto b
v:
	F = X
	goto w
x:
	Z = F
	goto y
z:
	s = int64(uint64(aa-ab) >> 2)
	goto A
B:
	ad = s
	goto C
D:
	ae = ad
	goto E
G:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k+7)>>3))+uint32(_consts[84]))))
	ax = Fn1780(m, u)
	a = m.M
	if ax == 0 {
		goto s
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[5]))))
	v = u * 12
	d = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[6])))
	ay = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[7])))
	if uint32(ay) <= uint32(d) {
		k = p
		goto d
	}
	goto t
q:
	aL = m.G0
	f = aL - 32
	m.G0 = f
	l = q
f:
	aM = *(*int32)(unsafe.Add(a, _consts[22]))
	if aM != 0 {
		goto H
	}
	Fn1762(m)
	a = m.M
	goto f
I:
	n = A
	goto a
J:
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = aW
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	bh = *(*int64)(unsafe.Add(a, _consts[130]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(bh) >> 20)
	aX = *(*int32)(unsafe.Add(a, _consts[131]))
	aY = Fn1732(m, aX, 33561946, f)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = f + 32
	goto I
K:
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[6]))) = g + r
	aR = *(*int32)(unsafe.Add(a, _consts[8]))
	aS = -2
	*(*uint8)(unsafe.Add(a, uint32(aR+int32(uint32(g)>>4)))) = uint8(aS)
	if r == 0 {
		A = g
		goto c
	}
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, aU+g, aT, r)
	A = g
	goto c
H:
	aN = 0
	bd = *(*int64)(unsafe.Add(a, _consts[132]))
	be = *(*int64)(unsafe.Add(a, _consts[133]))
	af = bd + be
	H = int64(*(*uint32)(unsafe.Add(a, _consts[134])))
	bf = *(*int64)(unsafe.Add(a, _consts[135]))
	if bf < 51 {
		J = H
		goto L
	}
	bg = *(*int64)(unsafe.Add(a, _consts[136]))
	ag = bg << 1
	ah = 134217728
	if ag < ah {
		goto M
	}
	I = ah
N:
	if H < I {
		goto O
	}
	ai = H
P:
	J = ai
L:
	aj = 134217728
	ak = int64(*(*uint32)(unsafe.Add(a, _consts[129])))
	if uint64(ak) < uint64(aj) {
		goto Q
	}
	t = 0
R:
	al = 1048576
	if uint64(al) < uint64(t) {
		goto S
	}
	am = al
T:
	if uint64(t) < uint64(J) {
		goto U
	}
	an = J
V:
	if af < an {
		goto W
	}
	*(*int64)(unsafe.Add(a, _consts[132])) = 0
	Fn1781(m, af)
	a = m.M
W:
	if uint32(l) < 8193 {
		goto X
	}
	aO = Fn1782(m, l, 0)
	a = m.M
	A = aO
	goto c
M:
	I = ag
	goto N
O:
	ai = I
	goto P
Q:
	t = int64(uint64(aj-ak) >> 2)
	goto R
S:
	am = t
	goto T
U:
	an = am
	goto V
X:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l+7)>>3))+uint32(_consts[84]))))
	aP = Fn1780(m, y)
	a = m.M
	if aP == 0 {
		goto J
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[5]))))
	z = y * 12
	g = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[6])))
	aQ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[7])))
	if uint32(aQ) <= uint32(g) {
		l = r
		goto f
	}
	goto K
m:
	if o&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		bi = *(*float64)(unsafe.Add(a, uint32(h)))
		K = bi
		goto e
	}
	K = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto e
n:
	C = Q
	goto o
}
func Fn993(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, c, b, B, C, l, D, E, e, F, n, G, o, H, g, p int32
	var h, q, r, s, I, t, u, f, i, J, j, K, L, N, O, v int32
	var w, x, y int32
	var P, Q, d int64
	var z, R, k float64
	_ = L
	A = m.G0
	c = A - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != 7 {
		goto d
	}
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
b:
	m.G0 = c + 16
	return
d:
	if !(5 < b) {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
		*(*int64)(unsafe.Add(a, uint32(l0))) = 0
		goto b
	}
	z = *(*float64)(unsafe.Add(a, uint32(l1)))
	if b != 72 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	x = B + base.I32_trunc_sat_f64_u(z) + 12
f:
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
		*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(y)
		goto b
	}
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
e:
	C = 0
	l = *(*int32)(unsafe.Add(a, _consts[110]))
	if l == C {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(int32(uint32(b)>>3)&28)+uint32(_consts[111])))
	if int32(uint32(D)>>(uint(b)%32))&1 == 0 {
		goto a
	}
	E = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	F = *(*int32)(unsafe.Add(a, uint32(e+l)))
	if F == E {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[112]))
	if n != 0 {
		o = n
		goto g
	}
	Fn992(m, c)
	a = m.M
	G = *(*int32)(unsafe.Add(a, _consts[112]))
	o = G
g:
	H = *(*int32)(unsafe.Add(a, _consts[113]))
	g = base.I32_trunc_sat_f64_u(z)
	p = 2147483647
	if uint32(g) < uint32(p) {
		goto h
	}
	h = p
i:
	q = (int32(uint32(h)>>16) ^ h) * 2146121005
	r = (H + -1) & (int32(uint32(q)>>15) ^ b ^ q)
	s = *(*int32)(unsafe.Add(a, uint32(e+o+r<<2)))
	if s == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, _consts[110]))
	t = s
	u = r
	f = I
j:
	i = e + f + t<<4
	d = *(*int64)(unsafe.Add(a, uint32(i+-8)))
	if 18444492273895866367 < uint64(d) {
		goto k
	}
	k = base.F64_reinterpret_i64(d)
	j = f
c:
	if base.I32_trunc_sat_f64_u(k) != g {
		goto l
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i+4))))
	if b == K {
		x = i
		goto f
	}
l:
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[112]))
	O = *(*int32)(unsafe.Add(a, _consts[113]))
	v = (O + -1) & (u + 1)
	w = *(*int32)(unsafe.Add(a, uint32(e+N+v<<2)))
	if w != 0 {
		t = w
		u = v
		f = j
		goto j
	}
	goto a
h:
	h = g
	goto i
k:
	if d&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(c))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		J = *(*int32)(unsafe.Add(a, _consts[110]))
		R = *(*float64)(unsafe.Add(a, uint32(c)))
		k = R
		j = J
		goto c
	}
	k = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	j = f
	goto c
}
func Fn1010(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	k = *(*int32)(unsafe.Add(a, _consts[114]))
	l = k + 1
	*(*int32)(unsafe.Add(a, _consts[114])) = l
	A = *(*int32)(unsafe.Add(a, _consts[115]))
	if k < A {
		q = l
		goto c
	}
	B = 0
	n = *(*int32)(unsafe.Add(a, _consts[114]))
	e = *(*int32)(unsafe.Add(a, _consts[115]))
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
	*(*int32)(unsafe.Add(a, _consts[115])) = c
	o = c
f:
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[116]))
	p = Fn386(m, D, o*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[116])) = p
	if p != 0 {
		goto j
	}
	Fn983(m)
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
	Fn1166(m, l0, b+56, b+40, b+24, b+8)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, _consts[114])) = I + -1
	m.G0 = b + 160
	return
c:
	F = *(*int32)(unsafe.Add(a, _consts[116]))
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
	E = *(*int32)(unsafe.Add(a, _consts[114]))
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
	K = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, _consts[114])) = K + -1
	X = *(*int64)(unsafe.Add(a, _consts[142]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = X
	Y = *(*int64)(unsafe.Add(a, _consts[143]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aa
	Fn1012(m, b+112, b+88)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ac
	Fn1756(m, b+72)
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
	Fn22(m, g, v)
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
func Fn1036(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, y, r, Q, R, S, T, d, z, A, B, U, V, W, X int64
	var Y, b, Z, aa, h, C, i, e, j, D, k, l, E, ab, F, G int32
	var s, n, ac, ad, ae, af, c, H, I, o, J, K, f, p, t, u int32
	var v, L, N, ag, ah, w, g, x, ai, aj, ak, O, al, P, am, an int32
	var ao, ap, aq float64
	q = 0
	Y = m.G0
	b = Y - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = q
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if y == q {
		goto d
	}
	if y != 7 {
		goto h
	}
	ao = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(ao) == 0 {
		goto d
	}
h:
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if r == 0 {
		goto e
	}
	if r != 7 {
		goto i
	}
	ap = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(ap) == 0 {
		goto e
	}
i:
	if base.I32_wrap_i64(r) != 33 {
		goto j
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	Fn847(m, b+112, b+48, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
k:
	h = 0
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	aq = *(*float64)(unsafe.Add(a, uint32(b)+112))
	i = C + base.I32_trunc_sat_f64_u(aq)
	e = *(*int32)(unsafe.Add(a, uint32(i)))
	if h < e {
		goto l
	}
	j = h
m:
	D = 4
	if D < j {
		goto n
	}
	k = D
o:
	if 16777217 <= j {
		goto p
	}
	l = k << 3
	E = l + 16
	if uint32(E) < 8193 {
		goto q
	}
	ab = Fn1760(m, E, 72)
	a = m.M
	c = ab
f:
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	o = I + c
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = k
	J = c + 16
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(o))) = h
	if l == H {
		goto r
	}
	base.MemoryFill(m, I+J, int32(0), l)
r:
	K = 0
	if K < e {
		goto s
	}
	f = K
t:
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	t = p + c
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(u) <= uint32(f) {
		w = p
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if uint32(v) <= uint32(f) {
		w = p
		goto g
	}
	if uint32(u) < uint32(v) {
		goto u
	}
	L = v
v:
	N = (L - f) << 3
	if N == 0 {
		goto w
	}
	ag = *(*int32)(unsafe.Add(a, uint32(t)+4))
	base.MemoryFill(m, p+ag+f<<3, int32(0), N)
w:
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	w = ah
g:
	*(*int32)(unsafe.Add(a, uint32(w+c))) = f
	if e < 1 {
		goto x
	}
	g = h
	x = C
y:
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(ai) <= uint32(g) {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(aj) <= uint32(g) {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = *(*int64)(unsafe.Add(a, uint32(x+ak)))
	if d == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(d) {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
c:
	A = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = B
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	Fn789(m, b+96, b+32, b+16)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = X
	Fn1834(m, c, g, b)
	a = m.M
	P = g + 1
	if e != P {
		g = P
		x = x + 8
		goto y
	}
x:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(c)
	m.G0 = b + 128
	return
d:
	Fn1758(m, 42, 45104)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn1758(m, 42, 5760)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	Fn814(m, b+112, b+64, 5)
	a = m.M
	aa = m.ExcPending
	if aa == 0 {
		goto k
	}
a:
	return
l:
	j = e
	goto m
n:
	k = j
	goto o
p:
	Fn1827(m, base.I64_extend_i32_u(k))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l+23)>>3))+uint32(_consts[84]))))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[5]))))
	s = F * 12
	n = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[6])))
	ac = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[7])))
	if !(uint32(ac) <= uint32(n)) {
		*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[6]))) = n + G
		ad = *(*int32)(unsafe.Add(a, _consts[8]))
		ae = 72
		*(*uint8)(unsafe.Add(a, uint32(ad+int32(uint32(n)>>4)))) = uint8(ae)
		c = n
		goto f
	}
	af = Fn1760(m, G, 72)
	a = m.M
	c = af
	goto f
s:
	f = e
	goto t
u:
	L = u
	goto v
b:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	goto c
z:
	if d&4398046511104 != 0 {
		O = b + 80
		*(*int64)(unsafe.Add(a, uint32(O)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(O))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto c
}
func Fn1055(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, h, c, i, r, s, j, t, u, v, w, x, k, y, z, A int64
	var B, b, C, D, l, n, f, E, o, d, F, G, H, p, I, J int32
	var e, K, q float64
	g = 0
	B = m.G0
	b = B - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if C == 72 {
		goto d
	}
	q = base.F64_convert_i32_s(l2)
e:
	k = 1
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = q
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	Fn789(m, l0, b+48, b+32)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
f:
	m.G0 = b + 144
	return
d:
	e = base.F64_convert_i32_s(l2)
	D = 0
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	K = *(*float64)(unsafe.Add(a, uint32(l1)))
	n = base.I32_trunc_sat_f64_u(K)
	f = l + n
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if base.F64_lt(e, base.F64_convert_i32_u(E)) == D {
		q = e
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(n)
	if -1 < l2 {
		d = l2
		goto g
	}
	if base.F64_gt(e, float64(0)) != 0 {
		goto h
	}
	o = 0
i:
	d = o
g:
	if 2147483646 < uint32(d) {
		goto c
	}
	if base.F64_ne(e, base.F64_convert_i32_u(d)) != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(F) <= uint32(d) {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(d) < uint32(G) {
		goto k
	}
j:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = h
a:
	r = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
l:
	w = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	goto f
h:
	o = -1
	goto i
c:
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = e
	j = 1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	t = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	v = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	Fn789(m, b+112, b+16, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	goto l
k:
	H = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = *(*int64)(unsafe.Add(a, uint32(l+H+d<<3)))
	if c == 0 {
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
		*(*int64)(unsafe.Add(a, uint32(b)+96)) = i
		goto a
	}
	if !(18444492273895866367 < uint64(c)) {
		*(*int64)(unsafe.Add(a, uint32(b)+104)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
		goto a
	}
	if c&4398046511104 != 0 {
		p = b + 96
		*(*int64)(unsafe.Add(a, uint32(p)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(p))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto a
b:
	return
}
func Fn1056(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, b, B, C, D, c, i, E, F, d, l, G, H, e, n, I int32
	var J, o, K, L, N, O, f, p, P, Q, g, q, R, S, r, T int32
	var s, h, U int64
	var t, u, v, w, j, V, W, x, y, X, k, z float64
	_, _, _, _, _, _ = E, G, K, N, P, T
	A = m.G0
	b = A - 16
	m.G0 = b
	if 127 < l1 {
		goto i
	}
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(s+-1) {
		goto j
	}
	t = *(*float64)(unsafe.Add(a, uint32(l2)))
	u = float64(0)
	i = base.F64_gt(t, u) | base.F64_lt(t, u) ^ 1
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(base.B2i32(l1 == 36) | base.B2i32(l1 == 95) | base.B2i32(uint32(l1|32+-97) < 26) | base.B2i32(uint32(l1+-48) < 10)&i)
c:
	m.G0 = b + 16
	return
i:
	V = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_eq(V, float64(0)) != 0 {
		goto k
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[138]))
	d = *(*int32)(unsafe.Add(a, _consts[98]))
	l = Fn1057(m, 32)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	if l < 1 {
		goto d
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	W = *(*float64)(unsafe.Add(a, _consts[97]))
	e = H + (base.I32_trunc_sat_f64_u(W) + d<<3)
	n = d
l:
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if l1 < I {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if J < l1 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
d:
	K = 0
	*(*int32)(unsafe.Add(a, _consts[138])) = F
	*(*int32)(unsafe.Add(a, _consts[98])) = d
	goto c
j:
	if base.B2i32(s == 0) != 0 {
		i = 1
		goto b
	}
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = U
	if h != 1 {
		goto m
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)))
	w = float64(0)
	c = base.F64_gt(v, w) | base.F64_lt(v, w)
a:
	i = base.B2i32(c == 0)
	goto b
m:
	j = *(*float64)(unsafe.Add(a, uint32(b)))
	if h&-129 == 67 {
		B = 0
		C = *(*int32)(unsafe.Add(a, _consts[1]))
		D = *(*int32)(unsafe.Add(a, uint32(C+base.I32_trunc_sat_f64_u(j))))
		c = base.B2i32(D != B)
		goto a
	}
	if h == 4 {
		c = base.F64_ne(j, float64(0))
		goto a
	}
	c = base.B2i32(base.I32_trunc_sat_f64_u(j) != 0)
	goto a
k:
	L = base.B2i32(l1&2147483646 == 8204)
	if L == 0 {
		goto n
	}
	if l1&2147483646 == 8204 {
		goto o
	}
	x = float64(0)
p:
	z = x
q:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = z
	goto c
e:
	o = n + 1
	if o < l+d {
		e = e + 8
		n = o
		goto l
	}
	goto d
n:
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[138]))
	f = *(*int32)(unsafe.Add(a, _consts[98]))
	y = float64(0)
	p = Fn1057(m, 31)
	a = m.M
	if p < 1 {
		k = y
		goto f
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	X = *(*float64)(unsafe.Add(a, _consts[97]))
	g = Q + (base.I32_trunc_sat_f64_u(X) + f<<3)
	q = f
r:
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if l1 < R {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if S < l1 {
		goto g
	}
	k = float64(1)
f:
	T = 0
	*(*int32)(unsafe.Add(a, _consts[138])) = O
	*(*int32)(unsafe.Add(a, _consts[98])) = f
	z = k
	goto q
o:
	x = float64(1)
	goto p
h:
	k = y
	goto f
g:
	r = q + 1
	if r < p+f {
		g = g + 8
		q = r
		goto r
	}
	goto h
	goto h
}
func Fn1062(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, n, E, F, G int64
	var H, b, o, p, I, J, K, q, L, N, r, s, f, t, u, v int32
	var O, w, g, x, h, i, P, Q, y, z, A, R, c, j, B, C int32
	var D, S, T int32
	var U, V, d, W, e float64
	k = 0
	H = m.G0
	b = H - 48
	m.G0 = b
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	n = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	U = *(*float64)(unsafe.Add(a, uint32(l0)))
	E = *(*int64)(unsafe.Add(a, uint32(l0)))
	F = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	o = Fn1863(m, b+16, b)
	a = m.M
	if o != 2 {
		q = o
		goto d
	}
	if n == 2 {
		goto b
	}
	if n&4294967167 != 67 {
		goto b
	}
	p = base.I32_trunc_sat_f64_u(U)
	if p != 0 {
		goto h
	}
	d = float64(0)
e:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto f
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto f
	}
	f = base.I32_trunc_sat_f64_s(d)
i:
	if 1 <= f {
		goto j
	}
	D = 0
k:
	m.G0 = b + 48
	return D
b:
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	V = *(*float64)(unsafe.Add(a, uint32(l0)))
	N = *(*int32)(unsafe.Add(a, uint32(L+base.I32_trunc_sat_f64_u(V))))
	d = base.F64_convert_i32_s(N)
	goto e
d:
	if q != 0 {
		d = float64(0)
		goto e
	}
	goto b
h:
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	K = *(*int32)(unsafe.Add(a, uint32(J+p)))
	q = base.B2i32(K == I)
	goto d
f:
	if base.F64_lt(d, float64(0)) != 0 {
		goto l
	}
	r = 2147483647
m:
	if base.F64_ne(d, d) != 0 {
		goto n
	}
	s = r
o:
	f = s
	goto i
l:
	r = -2147483648
	goto m
n:
	s = 0
	goto o
p:
	Fn1758(m, 44, 7912)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn1758(m, 44, 7912)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	G = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	W = *(*float64)(unsafe.Add(a, uint32(l0)))
	t = base.I32_trunc_sat_f64_u(W)
	u = 2147483647
	if uint32(t) < uint32(u) {
		goto r
	}
	v = u
s:
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	w = v + O + 4
	g = 0
	x = f
	h = w
	i = w
t:
	if G != 67 {
		goto u
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	e = base.F64_convert_i32_u(P)
v:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto g
	}
	A = base.I32_trunc_sat_f64_s(e)
w:
	switch A + -100 {
	case 0:
		goto x
	default:
	case 3:
		c = 1
		goto a
	case 5:
		goto y
	case 9:
		goto z
	case 15:
		goto A
	case 17:
		goto B
	case 18:
		goto C
	case 21:
		goto D
	}
	Fn1758(m, 44, 7912)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	v = t
	goto s
E:
	C = 144
	if j&C == C {
		goto p
	}
	D = j
	goto k
u:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	e = base.F64_convert_i32_u(Q)
	goto v
g:
	if base.F64_lt(e, float64(0)) != 0 {
		goto F
	}
	y = 2147483647
G:
	if base.F64_ne(e, e) != 0 {
		goto H
	}
	z = y
I:
	A = z
	goto w
F:
	y = -2147483648
	goto G
H:
	z = 0
	goto I
a:
	if c&g != 0 {
		goto q
	}
	j = c | g
	B = x + -1
	if B != 0 {
		g = j
		x = B
		h = h + 2
		i = i + 1
		goto t
	}
	goto E
y:
	c = 2
	goto a
C:
	c = 128
	goto a
x:
	c = 64
	goto a
D:
	c = 32
	goto a
B:
	c = 16
	goto a
A:
	c = 8
	goto a
z:
	c = 4
	goto a
c:
	return 0
}
func Fn1068(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, c, e, B, d, f, g, C int64
	var D, h, E, F, G, i, j, H, I, J, K, L, N, O int64
	var k, P, l float64
	n = m.G0
	b = n - 224
	m.G0 = b
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if s&4294967167 != 67 {
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	Fn1846(m, b+208, b+16, b)
	a = m.M
	z = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
d:
	m.G0 = b + 224
	return
b:
	Fn1758(m, 42, 56320)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	k = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if base.I32_wrap_i64(c) != 58 {
		l = k
		d = c
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	e = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	Fn1847(m, b+208, b+128)
	a = m.M
	B = *(*int64)(unsafe.Add(a, uint32(b)+216))
	P = *(*float64)(unsafe.Add(a, uint32(b)+208))
	l = P
	d = B
e:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	g = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	E = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g
	Fn795(m, b+208, b+112, b+96)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = G
	i = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	Fn795(m, b+160, b+80, b+64)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if q == 5 {
		goto b
	}
	J = int64(*(*uint32)(unsafe.Add(a, uint32(b)+168)))
	if J == 5 {
		goto b
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	Fn1860(m, l0, b+48, b+32)
	a = m.M
	goto d
a:
	return
}
func Fn1140(m *base.Module, l0 int32, l1 int32) int64 {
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
	o = Fn1133(m, l0)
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
	t = Fn1133(m, l0)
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
	B = Fn1133(m, l0)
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
	H = Fn1133(m, l0)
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
	O = Fn1133(m, l0)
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
func Fn1174(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, k, l, n, o, e, f, p, q, r, d, s, t int32
	var g, u, v, w, x, y, z, A, B, c, C, D, E, F, G, H int64
	var I float64
	_ = t
	h = m.G0
	b = h - 2272
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+176)) < 131073 {
		goto b
	}
	Fn390(m, b+176)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	Fn1867(m, b+160, b+128, 103720, 1287624)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if l == 6 {
		goto d
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	Fn1158(m, b+144, b+112, b+96, b+80)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	G = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	m.G0 = b + 2272
	return
a:
	return
e:
	r = m.G0
	d = r - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(d))) = 33561770
	s = *(*int32)(unsafe.Add(a, _consts[131]))
	t = Fn1732(m, s, 33561788, d)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	I = *(*float64)(unsafe.Add(a, uint32(b)+160))
	e = base.I32_trunc_sat_f64_u(I)
	f = *(*int32)(unsafe.Add(a, uint32(o+e)))
	if 1274 <= uint32(f) {
		goto e
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = c
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	p = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[144])))
	m.T0[p].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+144, base.I64_extend_i32_u(e)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1177(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, b, O, P, v, Q, R, q, i, w, d, x, y, z, e, r int32
	var A, j, s, B, f, g, t, k, h, C, S, D, E, u, l, T int32
	var U, V, W, n, F, G, H, I, J, X, Y, Z, aa, K, L, ab int32
	var ac, ad, o, ae, af int32
	var p, ag, ah, ai, aj, ak, al, am, an, ao, ap, c, aq, ar, as, at int64
	var au, av float64
	_ = af
	N = m.G0
	b = N - 2304
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(O-(b+192)) < 131073 {
		goto d
	}
	Fn390(m, b+192)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
d:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v == 195 {
		goto j
	}
	if v != 67 {
		goto k
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ah
	Fn636(m, l0, b+128)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
e:
	m.G0 = b + 2304
	return
a:
	return
l:
	ad = m.G0
	o = ad - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(o))) = 33561770
	ae = *(*int32)(unsafe.Add(a, _consts[131]))
	af = Fn1732(m, ae, 33561788, o)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = al
	Fn1867(m, b+176, b+112, 103760, 1287840)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if Y == 6 {
		goto m
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ap
	Fn1169(m, b+160, b+96, b+80)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
f:
	as = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = at
	goto e
j:
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aj
	R = 0
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	au = *(*float64)(unsafe.Add(a, uint32(b+144)))
	i = base.I32_trunc_sat_f64_u(au)
	w = q + i
	d = *(*int32)(unsafe.Add(a, uint32(w)))
	if d < 1 {
		f = d
		g = R
		goto b
	}
	x = 2147483647
	if uint32(i) < uint32(x) {
		goto n
	}
	y = x
o:
	z = y + q
	e = 0
p:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(z+4+e))))
	if uint32(r+-9) < 5 {
		goto c
	}
	if r == 32 {
		goto c
	}
	if r == 160 {
		goto c
	}
	if e < d {
		goto q
	}
	f = d
	g = e
b:
	if g != 0 {
		t = f
		k = g
		goto g
	}
	if f == d {
		J = i
		goto r
	}
	t = f
	k = g
g:
	h = t - k
	C = h + 6
	if uint32(C) < 8193 {
		goto s
	}
	S = Fn1760(m, C, 195)
	a = m.M
	n = S
h:
	F = q + n
	if h == 0 {
		goto t
	}
	G = 4
	base.MemoryCopy(m, F+G, w+k+G, h)
t:
	H = 0
	if H < h {
		goto u
	}
	I = H
v:
	*(*int32)(unsafe.Add(a, uint32(F))) = I
	J = n
r:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(J)
	goto e
n:
	y = i
	goto o
q:
	j = d
w:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(z+3+j))))
	if uint32(s+-9) < 5 {
		goto i
	}
	if s == 160 {
		goto i
	}
	if s != 32 {
		f = j
		g = e
		goto b
	}
i:
	B = j + -1
	if e < B {
		j = B
		goto w
	}
	f = e
	g = e
	goto b
x:
	t = d
	k = d
	goto g
c:
	A = e + 1
	if d != A {
		e = A
		goto p
	}
	goto x
s:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+13)>>3))+uint32(_consts[84]))))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[5]))))
	u = D * 12
	l = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[6])))
	T = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[7])))
	if !(uint32(T) <= uint32(l)) {
		*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[6]))) = l + E
		U = *(*int32)(unsafe.Add(a, _consts[8]))
		V = 195
		*(*uint8)(unsafe.Add(a, uint32(U+int32(uint32(l)>>4)))) = uint8(V)
		n = l
		goto h
	}
	W = Fn1760(m, E, 195)
	a = m.M
	n = W
	goto h
u:
	I = h
	goto v
m:
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	av = *(*float64)(unsafe.Add(a, uint32(b)+176))
	K = base.I32_trunc_sat_f64_u(av)
	L = *(*int32)(unsafe.Add(a, uint32(aa+K)))
	if 1274 <= uint32(L) {
		goto l
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = c
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	ab = *(*int32)(unsafe.Add(a, uint32(L<<2)+uint32(_consts[144])))
	m.T0[ab].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+160, base.I64_extend_i32_u(K), b+64, b+48, b+32, b+16, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn1178(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var G, b, H, I, r, J, g, l, f, s, K, t, u, n, h, L int32
	var N, O, P, e, v, o, w, x, p, i, d, y, z, A, q, B int32
	var C, D, Q, R, S, T, E, F, U, V, W, j, X, Y int32
	var k, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, c, aj, ak, al, am int64
	var an, ao float64
	_ = Y
	G = m.G0
	b = G - 2304
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(H-(b+192)) < 131073 {
		goto b
	}
	Fn390(m, b+192)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = k
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r == 195 {
		goto g
	}
	if r != 67 {
		goto h
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aa
	Fn635(m, l0, b+128)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
c:
	m.G0 = b + 2304
	return
a:
	return
i:
	W = m.G0
	j = W - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(j))) = 33561770
	X = *(*int32)(unsafe.Add(a, _consts[131]))
	Y = Fn1732(m, X, 33561788, j)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ae
	Fn1867(m, b+176, b+112, 103768, 1287912)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if R == 6 {
		goto j
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ai
	Fn1169(m, b+160, b+96, b+80)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
d:
	al = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto c
g:
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ac
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	an = *(*float64)(unsafe.Add(a, uint32(b+144)))
	l = base.I32_trunc_sat_f64_u(an)
	f = *(*int32)(unsafe.Add(a, uint32(g+l)))
	s = f + 6
	if uint32(s) < 8193 {
		goto k
	}
	K = Fn1760(m, s, 195)
	a = m.M
	e = K
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(e)
	*(*int32)(unsafe.Add(a, uint32(g+e))) = f
	if f < 1 {
		goto l
	}
	v = 2147483647
	if uint32(l) < uint32(v) {
		goto m
	}
	o = v
n:
	w = 2147483647
	if uint32(e) < uint32(w) {
		goto o
	}
	x = w
p:
	p = o
	i = x
q:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(g+4+p))))
	if 90 < uint32(d) {
		goto r
	}
	if 64 < uint32(d) {
		goto s
	}
	y = d
t:
	q = y
f:
	*(*uint8)(unsafe.Add(a, uint32(g+i)+4)) = uint8(q)
	B = i + 1
	if B < i {
		goto u
	}
	C = B
v:
	D = p + 1
	if D < o+f {
		p = D
		i = C
		goto q
	}
l:
	goto c
k:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+13)>>3))+uint32(_consts[84]))))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[5]))))
	n = t * 12
	h = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[6])))
	L = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[7])))
	if !(uint32(L) <= uint32(h)) {
		*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[6]))) = h + u
		N = *(*int32)(unsafe.Add(a, _consts[8]))
		O = 195
		*(*uint8)(unsafe.Add(a, uint32(N+int32(uint32(h)>>4)))) = uint8(O)
		e = h
		goto e
	}
	P = Fn1760(m, u, 195)
	a = m.M
	e = P
	goto e
m:
	o = l
	goto n
o:
	x = e
	goto p
r:
	if uint32(d) < 192 {
		q = d
		goto f
	}
	if d != 215 {
		goto w
	}
	z = d
x:
	if uint32(d) < 223 {
		goto y
	}
	A = d
z:
	q = A
	goto f
s:
	y = d + 32
	goto t
w:
	z = d + 32
	goto x
y:
	A = z
	goto z
u:
	C = 2147483647
	goto v
j:
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	ao = *(*float64)(unsafe.Add(a, uint32(b)+176))
	E = base.I32_trunc_sat_f64_u(ao)
	F = *(*int32)(unsafe.Add(a, uint32(T+E)))
	if 1274 <= uint32(F) {
		goto i
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = c
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	U = *(*int32)(unsafe.Add(a, uint32(F<<2)+uint32(_consts[144])))
	m.T0[U].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+160, base.I64_extend_i32_u(E), b+64, b+48, b+32, b+16, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1179(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, k, l, n, o, p, q, f, g, r, s, t, d int32
	var u, v int32
	var e, w, x, y, z, A, B, C, D, E, F, G, H, c, I, J int64
	var K, L, N, O int64
	var P float64
	_ = v
	h = m.G0
	b = h - 2304
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+208)) < 131073 {
		goto b
	}
	Fn390(m, b+208)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != 11 {
		goto d
	}
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	Fn989(m, l0, b+16, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
e:
	m.G0 = b + 2304
	return
a:
	return
f:
	t = m.G0
	d = t - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(d))) = 33561770
	u = *(*int32)(unsafe.Add(a, _consts[131]))
	v = Fn1732(m, u, 33561788, d)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = B
	Fn1867(m, b+192, b+160, 33720, 1287984)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if o == 6 {
		goto g
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = H
	Fn1158(m, b+176, b+144, b+128, b+112)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	N = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	goto e
g:
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	P = *(*float64)(unsafe.Add(a, uint32(b)+192))
	f = base.I32_trunc_sat_f64_u(P)
	g = *(*int32)(unsafe.Add(a, uint32(q+f)))
	if 1274 <= uint32(g) {
		goto f
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = c
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	r = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[144])))
	m.T0[r].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+176, base.I64_extend_i32_u(f)|4294967296, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1181(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, l, n, o, p, q, r, f, g, s, t, u int32
	var d, v, w int32
	var e, x, y, z, A, B, C, D, E, F, G, c, H, I, J, K int64
	var L float64
	_ = w
	h = m.G0
	b = h - 2304
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+192)) < 131073 {
		goto b
	}
	Fn390(m, b+192)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch k + -11 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	Fn1867(m, b+176, b+112, 103784, 1288128)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if p == 6 {
		goto g
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	Fn1169(m, b+160, b+96, b+80)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	J = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
d:
	m.G0 = b + 2304
	return
a:
	return
h:
	u = m.G0
	d = u - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(d))) = 33561770
	v = *(*int32)(unsafe.Add(a, _consts[131]))
	w = Fn1732(m, v, 33561788, d)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = A
	Fn909(m, l0, b+144)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto d
e:
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	Fn961(m, l0, b+128)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto d
g:
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	L = *(*float64)(unsafe.Add(a, uint32(b)+176))
	f = base.I32_trunc_sat_f64_u(L)
	g = *(*int32)(unsafe.Add(a, uint32(r+f)))
	if 1274 <= uint32(g) {
		goto h
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = c
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	s = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[144])))
	m.T0[s].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+160, base.I64_extend_i32_u(f), b+64, b+48, b+32, b+16, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1645(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn56(m, l0, f, a+192, a+176, a+160, a+144, a+128, a+112, a+96, a+80, a+64, a+48, a+32, a+16, a)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = a + 336
	return
}
func Fn1694(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var L, b, N, O, n, P, g, o, p, Q, q, R, h, r, s, S int32
	var t, T, i, u, v, U, V int32
	var c, d, e float64
	var w, x, y, z, A, j, B, C, D, E, F, k, G, H, I, J int64
	var K, l, f, W, X, Y, Z int64
	L = m.G0
	b = L - 96
	m.G0 = b
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if N != 33 {
		goto k
	}
	c = *(*float64)(unsafe.Add(a, uint32(l3)))
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	x = w + -1
	if 3 < uint64(x) {
		goto a
	}
	switch base.I32_wrap_i64(x) {
	default:
	case 1, 2:
		goto a
	case 3:
		goto l
	}
	y = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(y) {
		goto m
	}
	z = y
n:
	j = z
d:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	B = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	C = B + -1
	if 3 < uint64(C) {
		goto b
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto o
	}
	D = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(D) {
		goto p
	}
	E = D
q:
	k = E
e:
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	e = *(*float64)(unsafe.Add(a, uint32(l5)))
	G = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	H = G + -1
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
	I = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(I) {
		goto s
	}
	J = I
t:
	l = J
f:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = l
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	Fn1195(m, l0, b+32, b+16, b, 3, b+64)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto g
	}
	m.G0 = b + 96
	return
k:
	Fn1758(m, 42, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto d
l:
	if base.F64_ge(c, float64(0)) == 0 {
		goto u
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto a
	}
u:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto h
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto h
	}
	p = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
v:
	j = base.I64_extend_i32_u(p) | -2212217395085312
	goto d
m:
	z = 9221120237041090560
	goto n
h:
	O = 0
	n = Fn1738(m, O, 4)
	a = m.M
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	g = n + P
	A = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(g))) = base.F64_lt(c, float64(0))
	if uint64(A) < 4294967296 {
		goto w
	}
	o = 2
x:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o
	p = n
	goto v
w:
	o = 1
	goto x
b:
	k = B<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto e
o:
	if base.F64_ge(d, float64(0)) == 0 {
		goto y
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto b
	}
y:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto i
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto i
	}
	s = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
z:
	k = base.I64_extend_i32_u(s) | -2212217395085312
	goto e
p:
	E = 9221120237041090560
	goto q
i:
	Q = 0
	q = Fn1738(m, Q, 4)
	a = m.M
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	h = q + R
	F = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(h))) = base.F64_lt(d, float64(0))
	if uint64(F) < 4294967296 {
		goto A
	}
	r = 2
B:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = r
	s = q
	goto z
A:
	r = 1
	goto B
c:
	l = G<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto f
r:
	if base.F64_ge(e, float64(0)) == 0 {
		goto C
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto c
	}
C:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto j
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto j
	}
	v = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
D:
	l = base.I64_extend_i32_u(v) | -2212217395085312
	goto f
s:
	J = 9221120237041090560
	goto t
j:
	S = 0
	t = Fn1738(m, S, 4)
	a = m.M
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	i = t + T
	K = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(i))) = base.F64_lt(e, float64(0))
	if uint64(K) < 4294967296 {
		goto E
	}
	u = 2
F:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = u
	v = t
	goto D
E:
	u = 1
	goto F
g:
	return
}
func Fn1703(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ad, b, i, s, t, j, c, k, u, v, w, l, x, y, z, A int32
	var n, ae, d, B, e, C, f, g, D, E, F, o, G, H, p, q int32
	var I, J, K, af, L, h, r, N, O, ag, P, Q, R, ah, ai int32
	var aj float64
	var ak, S, T, U, V, W, X, Y, Z, aa, ab, al, am, an, ao, ap int64
	var aq, ac, ar, as, at, au, av, aw int64
	ad = m.G0
	b = ad - 96
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	aj = *(*float64)(unsafe.Add(a, uint32(l4)))
	s = i + base.I32_trunc_sat_f64_u(aj)
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	j = i + t
	c = *(*int32)(unsafe.Add(a, uint32(s)))
	if c < 1 {
		goto a
	}
	k = j
	u = c
e:
	ak = *(*int64)(unsafe.Add(a, uint32(k)))
	if ak == 0 {
		goto f
	}
	v = u + -1
	if v == 0 {
		goto a
	}
	k = k + 8
	u = v
	goto e
b:
	m.G0 = b + 96
	return
a:
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aw
	Fn1195(m, l0, b+80, b+64, b+48, c, j)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	goto b
f:
	w = 1
	if w < c {
		goto g
	}
	l = w
h:
	x = 3
	y = l & x
	z = 0
	A = c << (uint(x) % 32)
	n = Fn384(m, A+16, 4)
	a = m.M
	if n == z {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = base.I64_extend_i32_u(A)<<5 | 4
	d = n + 16
j:
	if c < 4 {
		G = z
		goto k
	}
	B = 0
	e = B
	C = B
l:
	f = d + e
	g = j + e
	S = *(*int64)(unsafe.Add(a, uint32(g)))
	if S == 0 {
		goto m
	}
	T = S
n:
	*(*int64)(unsafe.Add(a, uint32(f))) = T
	D = 8
	U = *(*int64)(unsafe.Add(a, uint32(g+D)))
	if U == 0 {
		goto o
	}
	V = U
p:
	*(*int64)(unsafe.Add(a, uint32(f+D))) = V
	E = 16
	W = *(*int64)(unsafe.Add(a, uint32(g+E)))
	if W == 0 {
		goto q
	}
	X = W
r:
	*(*int64)(unsafe.Add(a, uint32(f+E))) = X
	F = 24
	Y = *(*int64)(unsafe.Add(a, uint32(g+F)))
	if Y == 0 {
		goto s
	}
	Z = Y
t:
	*(*int64)(unsafe.Add(a, uint32(f+F))) = Z
	o = C + 4
	if l&2147483644 != o {
		e = e + 32
		C = o
		goto l
	}
	if y == 0 {
		goto u
	}
	G = o
k:
	H = G << 3
	p = d + H
	q = i + (t + H)
	I = y
v:
	aa = *(*int64)(unsafe.Add(a, uint32(q)))
	if aa == 0 {
		goto w
	}
	ab = aa
x:
	*(*int64)(unsafe.Add(a, uint32(p))) = ab
	J = 8
	K = I + -1
	if K != 0 {
		p = p + J
		q = q + J
		I = K
		goto v
	}
u:
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	Fn1195(m, l0, b+32, b+16, b, c, d)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	if d == 0 {
		goto d
	}
	ac = *(*int64)(unsafe.Add(a, uint32(d+-8)))
	L = int32(1) << (uint(base.I32_wrap_i64(ac)) % 32)
	h = d - L
	r = int32(int64(base.I32_wrap_i64(int64(uint64(ac)>>5))) + int64(L))
	if 32768 < uint32(r+4) {
		goto y
	}
	N = 32 - base.I32_clz(r+3)
	O = N & 65535 << 2
	ag = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(N)&65535)%64))+-4))) = ag
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[145]))) = h
z:
	goto b
g:
	l = c
	goto h
i:
	ae = 0
	*(*int32)(unsafe.Add(a, _consts[146])) = 48
	d = ae
	goto j
m:
	T = -2251799813685248
	goto n
o:
	V = -2251799813685248
	goto p
q:
	X = -2251799813685248
	goto r
s:
	Z = -2251799813685248
	goto t
w:
	ab = -2251799813685248
	goto x
c:
	return
d:
	goto z
y:
	P = 16
	Q = 32 - base.I32_clz(int32(uint32(r+65543)>>(uint(P)%32))+-1)
	R = Q & 65535 << 2
	ah = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(Q)&65535)%64))<<(uint(P)%32)+-4))) = ah
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[147]))) = h
	goto d
}
func Fn1767(m *base.Module, l0 int32) int32 {
	a := m.M
	var ee, n, bq, br, ef, eg, H, eh, bs, bt, I, aD, ei, bu, bv, bw int32
	var bx, by, ej, ek, bz, bA, aE, el, o, bB, em, aF, p, bC, b, J int32
	var K, bD, aG, bE, aH, aI, aJ, bF, L, bG, N, c, aK, bH, aL, bI int32
	var bJ, bK, bL, bM, bN, aM, bO, O, q, bP, bQ, bR, bS, bT, bU, aN int32
	var bV, bW, P, l, k, bX, bY, bZ, en, aO, r, eo, ep, b0, eq, er int32
	var b1, b2, b3, b4, b5, es, et, Q, eu, b6, b7, R, aP, ev, b8, b9 int32
	var ca, cb, cc, ew, ex, cd, ce, aQ, ey, s, cf, ez, aR, t, cg, d int32
	var S, T, ch, aS, ci, aT, aU, aV, cj, U, ck, V, e, aW, cl, aX int32
	var cm, cn, co, cp, cq, cr, aY, cs, W, u, ct, cu, cv, cw, cx, cy int32
	var aZ, cz, cA, X, Y, Z, eA, cB, eB, eC, eD, eE, aa, cC, cD, eF int32
	var eG, ab, eH, cE, cF, ac, a0, eI, cG, cH, cI, cJ, cK, eJ, eK, cL int32
	var cM, a1, eL, v, cN, eM, a2, w, cO, f, ad, ae, cP, a3, cQ, a4 int32
	var a5, a6, cR, af, cS, ag, g, a7, cT, a8, cU, cV, cW, cX, cY, cZ int32
	var a9, c0, ah, x, c1, c2, c3, c4, c5, c6, ba, c7, c8, ai, y, c9 int32
	var da, db, eN, eO, aj, eP, dc, dd, ak, bb, eQ, de, df, dg, dh, di int32
	var eR, eS, dj, dk, bc, eT, z, dl, eU, bd, A, dm, h, al, am, dn int32
	var be, do, bf, bg, bh, dp, an, dq, ao, i, bi, dr, bj, ds, dt, du int32
	var dv, dw, dx, bk, dy, ap, B, dz, dA, dB, dC, dD, dE, bl, dF, dG int32
	var aq, C, eV, dH, D, bm, eW, E, dI, ar, eX, dJ, eY, eZ, dK, bn int32
	var e0 int32
	var as, e1, e2, e3, e4, e5, dL, e6, e7, e8, at, e9, fa, fb, fc, fd int64
	var dM, fe, ff, F, fg, dN, G, dO, bo, dP, dQ, fh, dR, dS, dT, dU int64
	var dV, dW, dX, dY, dZ, j, fi, au, d0, fj, av, d1, fk, aw, d2, fl int64
	var ax, d3, fm, ay, d4, fn, az, d5, fo, aA, d6, fp, d7, fq, d8, d9 int64
	var ea, aB, fr, fs, ft, fu, fv, eb, fw, fx, aC, fy, fz, fA, fB, fC int64
	var ec, fD, fE, bp, fF, ed, fG int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = ef, ei, es, ev, eA, eB, eC, eF, eI, eN, eQ, eX, e0
	ee = m.G0
	n = ee - 16
	m.G0 = n
	if l0 != 1 {
		goto S
	}
	bq = 0
	br = *(*int32)(unsafe.Add(a, _consts[148]))
	if br == bq {
		P = bq
		goto a
	}
	ef = 0
	eg = *(*int32)(unsafe.Add(a, _consts[149]))
	H = int32(uint32(eg) >> 6)
	eh = *(*int32)(unsafe.Add(a, _consts[129]))
	bs = int32(uint32(eh) >> 19)
	if uint32(bs) < uint32(H) {
		goto k
	}
	bt = bs - H + 1
	I = H<<3 + 33732496
	aD = 0 - H<<6
T:
	as = *(*int64)(unsafe.Add(a, uint32(I)))
	if as == 0 {
		goto U
	}
	ei = 0
	*(*int32)(unsafe.Add(a, _consts[148])) = br + -1
	*(*int64)(unsafe.Add(a, uint32(I))) = (as + -1) & as
	bu = base.I32_wrap_i64(base.I64_ctz(as)) - aD
	*(*int32)(unsafe.Add(a, _consts[149])) = bu + 1
	l = bu
e:
	if uint32(l0) < 2 {
		Z = l
		goto l
	}
	if l != 0 {
		Z = l
		goto l
	}
	k = 2
V:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[150]))))
	if bX == 0 {
		goto W
	}
	bY = bX
X:
	bZ = bY + -1
	*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[150]))) = uint8(bZ)
	en = *(*int32)(unsafe.Add(a, uint32(k<<5+33798080+bZ&255<<2)))
	aO = 0
Y:
	r = en + aO
	eo = 0
	ep = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*uint8)(unsafe.Add(a, uint32(r+ep))) = uint8(eo)
	b0 = int32(uint32(r)>>3) & 536870904
	e8 = *(*int64)(unsafe.Add(a, uint32(b0)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b0)+uint32(_consts[151]))) = int64(1)<<(uint(base.I64_extend_i32_u(r))%64) | e8
	eq = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, _consts[148])) = eq + 1
	er = *(*int32)(unsafe.Add(a, _consts[149]))
	if uint32(er) <= uint32(r) {
		goto Z
	}
	*(*int32)(unsafe.Add(a, _consts[149])) = r
Z:
	b1 = aO + 1
	if k != b1 {
		aO = b1
		goto Y
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[150]))))
	if b2 != 0 {
		bY = b2
		goto X
	}
W:
	b3 = k + 1
	if b3 != 17 {
		k = b3
		goto V
	}
	if l0 != 1 {
		goto aa
	}
	b4 = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[148]))
	if b5 == b4 {
		X = b4
		goto b
	}
	es = 0
	et = *(*int32)(unsafe.Add(a, _consts[149]))
	Q = int32(uint32(et) >> 6)
	eu = *(*int32)(unsafe.Add(a, _consts[129]))
	b6 = int32(uint32(eu) >> 19)
	if uint32(b6) < uint32(Q) {
		goto m
	}
	b7 = b6 - Q + 1
	R = Q<<3 + 33732496
	aP = 0 - Q<<6
ab:
	at = *(*int64)(unsafe.Add(a, uint32(R)))
	if at == 0 {
		goto ac
	}
	ev = 0
	*(*int32)(unsafe.Add(a, _consts[148])) = b5 + -1
	*(*int64)(unsafe.Add(a, uint32(R))) = (at + -1) & at
	b8 = base.I32_wrap_i64(base.I64_ctz(at)) - aP
	*(*int32)(unsafe.Add(a, _consts[149])) = b8 + 1
	Y = b8
f:
	Z = Y
l:
	F = base.I64_extend_i32_u(l0) << 13
	if Z != 0 {
		ar = Z
		goto g
	}
	eA = 0
	cB = 1
	fg = *(*int64)(unsafe.Add(a, _consts[152]))
	dN = fg + F
	G = *(*int64)(unsafe.Add(a, _consts[136]))
	dO = 134217728
	if uint64(dO) < uint64(G) {
		goto ad
	}
	bo = dO
ae:
	dP = 268435456
	if uint64(bo) < uint64(dP) {
		goto af
	}
	dQ = dP
ag:
	if dQ < dN {
		aa = cB
		goto h
	}
	eB = 0
	fh = *(*int64)(unsafe.Add(a, _consts[153]))
	dR = *(*int64)(unsafe.Add(a, _consts[154]))
	dS = *(*int64)(unsafe.Add(a, _consts[155]))
	dT = *(*int64)(unsafe.Add(a, _consts[156]))
	dU = *(*int64)(unsafe.Add(a, _consts[157]))
	dV = *(*int64)(unsafe.Add(a, _consts[158]))
	dW = *(*int64)(unsafe.Add(a, _consts[159]))
	dX = *(*int64)(unsafe.Add(a, _consts[160]))
	dY = *(*int64)(unsafe.Add(a, _consts[161]))
	if uint64(dY) < uint64(G) {
		goto ah
	}
	dZ = G
ai:
	eC = 0
	j = *(*int64)(unsafe.Add(a, _consts[162]))
	fi = *(*int64)(unsafe.Add(a, _consts[163]))
	if j-fi < 8 {
		goto aj
	}
	au = G
ak:
	if uint64(dX) < uint64(au) {
		goto al
	}
	d0 = au
am:
	fj = *(*int64)(unsafe.Add(a, _consts[164]))
	if j-fj < 8 {
		goto an
	}
	av = au
ao:
	if uint64(dW) < uint64(av) {
		goto ap
	}
	d1 = av
aq:
	fk = *(*int64)(unsafe.Add(a, _consts[165]))
	if j-fk < 8 {
		goto ar
	}
	aw = av
as:
	if uint64(dV) < uint64(aw) {
		goto at
	}
	d2 = aw
au:
	fl = *(*int64)(unsafe.Add(a, _consts[166]))
	if j-fl < 8 {
		goto av
	}
	ax = aw
aw:
	if uint64(dU) < uint64(ax) {
		goto ax
	}
	d3 = ax
ay:
	fm = *(*int64)(unsafe.Add(a, _consts[167]))
	if j-fm < 8 {
		goto az
	}
	ay = ax
aA:
	if uint64(dT) < uint64(ay) {
		goto aB
	}
	d4 = ay
aC:
	fn = *(*int64)(unsafe.Add(a, _consts[168]))
	if j-fn < 8 {
		goto aD
	}
	az = ay
aE:
	if uint64(dS) < uint64(az) {
		goto aF
	}
	d5 = az
aG:
	fo = *(*int64)(unsafe.Add(a, _consts[169]))
	if j-fo < 8 {
		goto aH
	}
	aA = az
aI:
	if uint64(dR) < uint64(aA) {
		goto aJ
	}
	d6 = aA
aK:
	fp = *(*int64)(unsafe.Add(a, _consts[170]))
	if j-fp < 8 {
		goto aL
	}
	d7 = aA
aM:
	fq = *(*int64)(unsafe.Add(a, _consts[135]))
	d8 = d7 << (uint(base.I64_extend_i32_u(base.B2i32(25 < fq))) % 64)
	d9 = 268435456
	if uint64(d8) < uint64(d9) {
		goto aN
	}
	ea = d9
aO:
	if ea < fh {
		aa = cB
		goto h
	}
	eD = 0
	eE = *(*int32)(unsafe.Add(a, _consts[129]))
	if uint32(eE) < 1073741825 {
		aa = eD
		goto h
	}
	aa = base.B2i32(67108864 < dN)
h:
	if aa == 0 {
		goto aP
	}
	Fn1768(m, 0)
	a = m.M
	if l0 != 1 {
		goto aQ
	}
	cC = 0
	cD = *(*int32)(unsafe.Add(a, _consts[148]))
	if cD == cC {
		ai = cC
		goto c
	}
	eF = 0
	eG = *(*int32)(unsafe.Add(a, _consts[149]))
	ab = int32(uint32(eG) >> 6)
	eH = *(*int32)(unsafe.Add(a, _consts[129]))
	cE = int32(uint32(eH) >> 19)
	if uint32(cE) < uint32(ab) {
		goto n
	}
	cF = cE - ab + 1
	ac = ab<<3 + 33732496
	a0 = 0 - ab<<6
aR:
	aB = *(*int64)(unsafe.Add(a, uint32(ac)))
	if aB == 0 {
		goto aS
	}
	eI = 0
	*(*int32)(unsafe.Add(a, _consts[148])) = cD + -1
	*(*int64)(unsafe.Add(a, uint32(ac))) = (aB + -1) & aB
	cG = base.I32_wrap_i64(base.I64_ctz(aB)) - a0
	*(*int32)(unsafe.Add(a, _consts[149])) = cG + 1
	y = cG
i:
	if y != 0 {
		ar = y
		goto g
	}
aP:
	c9 = *(*int32)(unsafe.Add(a, _consts[129]))
	if uint64(F+base.I64_extend_i32_u(c9)) < 134217729 {
		D = c9
		goto aT
	}
	Fn1768(m, 0)
	a = m.M
	if l0 != 1 {
		goto aU
	}
	da = 0
	db = *(*int32)(unsafe.Add(a, _consts[148]))
	if db == da {
		aq = da
		goto d
	}
	eN = 0
	eO = *(*int32)(unsafe.Add(a, _consts[149]))
	aj = int32(uint32(eO) >> 6)
	eP = *(*int32)(unsafe.Add(a, _consts[129]))
	dc = int32(uint32(eP) >> 19)
	if uint32(dc) < uint32(aj) {
		goto o
	}
	dd = dc - aj + 1
	ak = aj<<3 + 33732496
	bb = 0 - aj<<6
aV:
	aC = *(*int64)(unsafe.Add(a, uint32(ak)))
	if aC == 0 {
		goto aW
	}
	eQ = 0
	*(*int32)(unsafe.Add(a, _consts[148])) = db + -1
	*(*int64)(unsafe.Add(a, uint32(ak))) = (aC + -1) & aC
	de = base.I32_wrap_i64(base.I64_ctz(aC)) - bb
	*(*int32)(unsafe.Add(a, _consts[149])) = de + 1
	C = de
j:
	if C != 0 {
		ar = C
		goto g
	}
	eV = 0
	dH = *(*int32)(unsafe.Add(a, _consts[129]))
	if 134217728 < uint64(F+base.I64_extend_i32_u(dH)) {
		dJ = eV
		goto aX
	}
	D = dH
aT:
	bm = *(*int32)(unsafe.Add(a, _consts[171]))
	if uint32(bm) <= uint32(D) {
		E = D
		goto p
	}
	eW = *(*int32)(unsafe.Add(a, _consts[172]))
	if uint32(D+l0<<13) <= uint32(eW) {
		E = D
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[129])) = bm
	E = bm
p:
	bp = F + base.I64_extend_i32_u(E)
	fF = *(*int64)(unsafe.Add(a, _consts[173]))
	if uint64(bp) <= uint64(fF) {
		goto aY
	}
	ed = bp&70368743129088 + 1048576
	if 134217729 <= uint64(bp) {
		goto aZ
	}
	*(*int64)(unsafe.Add(a, _consts[173])) = ed
aY:
	dI = 13
	*(*int32)(unsafe.Add(a, _consts[129])) = E + l0<<(uint(dI)%32)
	ar = int32(uint32(E) >> (uint(dI) % 32))
g:
	eX = 0
	fG = *(*int64)(unsafe.Add(a, _consts[152]))
	*(*int64)(unsafe.Add(a, _consts[152])) = fG + F
	dJ = ar
aX:
	m.G0 = n + 16
	return dJ
a:
	l = P
	goto e
S:
	if 16 < uint32(l0) {
		goto q
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[150]))))
	if bx == 0 {
		goto q
	}
	by = bx + -1
	*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[150]))) = uint8(by)
	ej = *(*int32)(unsafe.Add(a, uint32(l0<<5+by&255<<2)+uint32(_consts[174])))
	P = ej
	goto a
k:
	bw = 0
	*(*int32)(unsafe.Add(a, _consts[148])) = bw
	l = bw
	goto e
U:
	bv = bt + -1
	if bv != 0 {
		bt = bv
		I = I + 8
		aD = aD + -64
		goto T
	}
	goto k
q:
	ek = 0
	bz = *(*int32)(unsafe.Add(a, _consts[148]))
	if uint32(bz) < uint32(l0) {
		P = ek
		goto a
	}
	bA = 0
	aE = *(*int32)(unsafe.Add(a, _consts[175]))
	el = *(*int32)(unsafe.Add(a, _consts[22]))
	o = int32(uint32(el) >> 13)
	if uint32(o) < uint32(aE) {
		goto a0
	}
	bB = o
a1:
	em = *(*int32)(unsafe.Add(a, _consts[129]))
	aF = int32(uint32(em) >> 13)
	if uint32(aE) < uint32(aF) {
		goto a2
	}
	p = o
a3:
	if uint32(aF) <= uint32(p) {
		L = bA
		goto r
	}
	bC = 0
	b = p
	J = bC
	K = bC
a4:
	bD = b & 63
	if bD|J != 0 {
		goto s
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b)>>3))+uint32(_consts[151])))
	if e1 != 0 {
		goto s
	}
	aH = b | 63
	aI = 0
	aJ = K
t:
	bF = aH + 1
	if uint32(bF) < uint32(aF) {
		b = bF
		J = aI
		K = aJ
		goto a4
	}
	L = 0
r:
	if L != 0 {
		bO = bA
		O = L
		goto a5
	}
	if uint32(p) <= uint32(o) {
		goto u
	}
	bG = 0
	N = bG
	c = o
	aK = bG
a6:
	bH = c & 63
	if bH|N != 0 {
		goto a7
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(c)>>3))+uint32(_consts[151])))
	if e3 == 0 {
		goto a8
	}
a7:
	e4 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(c)>>3)&536870904)+uint32(_consts[151])))
	if int64(uint64(e4)>>(uint(base.I64_extend_i32_u(bH))%64))&1 == 0 {
		bJ = c
		goto v
	}
	if N != 0 {
		goto a9
	}
	aL = c
ba:
	bI = N + 1
	if bI != l0 {
		bK = bI
		bL = c
		bM = aL
		goto w
	}
	aM = aL
bb:
	bO = base.B2i32(aM == 0)
	O = aM
a5:
	if bO != 0 {
		P = 0
		goto a
	}
	if l0 == 0 {
		goto bc
	}
	q = O
	bP = l0 & -2
bd:
	bQ = 3
	bR = 536870904
	bS = int32(uint32(q)>>(uint(bQ)%32)) & bR
	e5 = *(*int64)(unsafe.Add(a, uint32(bS)+uint32(_consts[151])))
	dL = -2
	*(*int64)(unsafe.Add(a, uint32(bS)+uint32(_consts[151]))) = e5 & base.I64_rotl(dL, base.I64_extend_i32_u(q))
	bT = q + 1
	bU = int32(uint32(bT)>>(uint(bQ)%32)) & bR
	e6 = *(*int64)(unsafe.Add(a, uint32(bU)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(bU)+uint32(_consts[151]))) = e6 & base.I64_rotl(dL, base.I64_extend_i32_u(bT))
	aN = q + 2
	bV = bP + -2
	if bV != 0 {
		q = aN
		bP = bV
		goto bd
	}
	if l0&1 == 0 {
		goto be
	}
	bW = int32(uint32(aN)>>3) & 536870904
	e7 = *(*int64)(unsafe.Add(a, uint32(bW)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(bW)+uint32(_consts[151]))) = e7 & base.I64_rotl(int64(-2), base.I64_extend_i32_u(aN))
be:
	*(*int32)(unsafe.Add(a, _consts[148])) = bz - l0
bc:
	*(*int32)(unsafe.Add(a, _consts[175])) = O + l0
	l = O
	goto e
a0:
	bB = aE
	goto a1
a2:
	p = bB
	goto a3
s:
	e2 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b)>>3)&536870904)+uint32(_consts[151])))
	if base.B2i32(int64(uint64(e2)>>(uint(base.I64_extend_i32_u(bD))%64))&1 == 0) != 0 {
		aH = b
		aI = 0
		aJ = K
		goto t
	}
	if J != 0 {
		goto bf
	}
	aG = b
bg:
	bE = J + 1
	if bE == l0 {
		L = aG
		goto r
	}
	aH = b
	aI = bE
	aJ = aG
	goto t
bf:
	aG = K
	goto bg
u:
	aM = 0
	goto bb
w:
	bN = bL + 1
	if uint32(bN) < uint32(p) {
		N = bK
		c = bN
		aK = bM
		goto a6
	}
	goto u
v:
	bK = 0
	bL = bJ
	bM = aK
	goto w
a8:
	bJ = c | 63
	goto v
a9:
	aL = aK
	goto ba
b:
	Y = X
	goto f
aa:
	if 16 < uint32(l0) {
		goto x
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[150]))))
	if cb == 0 {
		goto x
	}
	cc = cb + -1
	*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[150]))) = uint8(cc)
	ew = *(*int32)(unsafe.Add(a, uint32(l0<<5+cc&255<<2)+uint32(_consts[174])))
	X = ew
	goto b
m:
	ca = 0
	*(*int32)(unsafe.Add(a, _consts[148])) = ca
	Y = ca
	goto f
ac:
	b9 = b7 + -1
	if b9 != 0 {
		b7 = b9
		R = R + 8
		aP = aP + -64
		goto ab
	}
	goto m
x:
	ex = 0
	cd = *(*int32)(unsafe.Add(a, _consts[148]))
	if uint32(cd) < uint32(l0) {
		X = ex
		goto b
	}
	ce = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[175]))
	ey = *(*int32)(unsafe.Add(a, _consts[22]))
	s = int32(uint32(ey) >> 13)
	if uint32(s) < uint32(aQ) {
		goto bh
	}
	cf = s
bi:
	ez = *(*int32)(unsafe.Add(a, _consts[129]))
	aR = int32(uint32(ez) >> 13)
	if uint32(aQ) < uint32(aR) {
		goto bj
	}
	t = s
bk:
	if uint32(aR) <= uint32(t) {
		U = ce
		goto y
	}
	cg = 0
	d = t
	S = cg
	T = cg
bl:
	ch = d & 63
	if ch|S != 0 {
		goto z
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(d)>>3))+uint32(_consts[151])))
	if e9 != 0 {
		goto z
	}
	aT = d | 63
	aU = 0
	aV = T
A:
	cj = aT + 1
	if uint32(cj) < uint32(aR) {
		d = cj
		S = aU
		T = aV
		goto bl
	}
	U = 0
y:
	if U != 0 {
		cs = ce
		W = U
		goto bm
	}
	if uint32(t) <= uint32(s) {
		goto B
	}
	ck = 0
	V = ck
	e = s
	aW = ck
bn:
	cl = e & 63
	if cl|V != 0 {
		goto bo
	}
	fb = *(*int64)(unsafe.Add(a, uint32(int32(uint32(e)>>3))+uint32(_consts[151])))
	if fb == 0 {
		goto bp
	}
bo:
	fc = *(*int64)(unsafe.Add(a, uint32(int32(uint32(e)>>3)&536870904)+uint32(_consts[151])))
	if int64(uint64(fc)>>(uint(base.I64_extend_i32_u(cl))%64))&1 == 0 {
		cn = e
		goto C
	}
	if V != 0 {
		goto bq
	}
	aX = e
br:
	cm = V + 1
	if cm != l0 {
		co = cm
		cp = e
		cq = aX
		goto D
	}
	aY = aX
bs:
	cs = base.B2i32(aY == 0)
	W = aY
bm:
	if cs != 0 {
		X = 0
		goto b
	}
	if l0 == 0 {
		goto bt
	}
	u = W
	ct = l0 & -2
bu:
	cu = 3
	cv = 536870904
	cw = int32(uint32(u)>>(uint(cu)%32)) & cv
	fd = *(*int64)(unsafe.Add(a, uint32(cw)+uint32(_consts[151])))
	dM = -2
	*(*int64)(unsafe.Add(a, uint32(cw)+uint32(_consts[151]))) = fd & base.I64_rotl(dM, base.I64_extend_i32_u(u))
	cx = u + 1
	cy = int32(uint32(cx)>>(uint(cu)%32)) & cv
	fe = *(*int64)(unsafe.Add(a, uint32(cy)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(cy)+uint32(_consts[151]))) = fe & base.I64_rotl(dM, base.I64_extend_i32_u(cx))
	aZ = u + 2
	cz = ct + -2
	if cz != 0 {
		u = aZ
		ct = cz
		goto bu
	}
	if l0&1 == 0 {
		goto bv
	}
	cA = int32(uint32(aZ)>>3) & 536870904
	ff = *(*int64)(unsafe.Add(a, uint32(cA)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(cA)+uint32(_consts[151]))) = ff & base.I64_rotl(int64(-2), base.I64_extend_i32_u(aZ))
bv:
	*(*int32)(unsafe.Add(a, _consts[148])) = cd - l0
bt:
	*(*int32)(unsafe.Add(a, _consts[175])) = W + l0
	Y = W
	goto f
bh:
	cf = aQ
	goto bi
bj:
	t = cf
	goto bk
z:
	fa = *(*int64)(unsafe.Add(a, uint32(int32(uint32(d)>>3)&536870904)+uint32(_consts[151])))
	if base.B2i32(int64(uint64(fa)>>(uint(base.I64_extend_i32_u(ch))%64))&1 == 0) != 0 {
		aT = d
		aU = 0
		aV = T
		goto A
	}
	if S != 0 {
		goto bw
	}
	aS = d
bx:
	ci = S + 1
	if ci == l0 {
		U = aS
		goto y
	}
	aT = d
	aU = ci
	aV = aS
	goto A
bw:
	aS = T
	goto bx
B:
	aY = 0
	goto bs
D:
	cr = cp + 1
	if uint32(cr) < uint32(t) {
		V = co
		e = cr
		aW = cq
		goto bn
	}
	goto B
C:
	co = 0
	cp = cn
	cq = aW
	goto D
bp:
	cn = e | 63
	goto C
bq:
	aX = aW
	goto br
aZ:
	*(*int64)(unsafe.Add(a, uint32(n))) = ed
	eY = *(*int32)(unsafe.Add(a, _consts[131]))
	eZ = m.G0
	dK = 16
	bn = eZ - dK
	m.G0 = bn
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = n
	e0 = Fn1717(m, eY, 33561908, n)
	a = m.M
	m.G0 = bn + dK
	Fn1730(m)
	a = m.M
	Fn1131(m)
	a = m.M
	Fn1108(m, 1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	bo = G
	goto ae
af:
	dQ = bo
	goto ag
ah:
	dZ = dY
	goto ai
aj:
	au = dZ
	goto ak
al:
	d0 = dX
	goto am
an:
	av = d0
	goto ao
ap:
	d1 = dW
	goto aq
ar:
	aw = d1
	goto as
at:
	d2 = dV
	goto au
av:
	ax = d2
	goto aw
ax:
	d3 = dU
	goto ay
az:
	ay = d3
	goto aA
aB:
	d4 = dT
	goto aC
aD:
	az = d4
	goto aE
aF:
	d5 = dS
	goto aG
aH:
	aA = d5
	goto aI
aJ:
	d6 = dR
	goto aK
aL:
	d7 = d6
	goto aM
aN:
	ea = d8
	goto aO
c:
	y = ai
	goto i
aQ:
	if 16 < uint32(l0) {
		goto E
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[150]))))
	if cJ == 0 {
		goto E
	}
	cK = cJ + -1
	*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[150]))) = uint8(cK)
	eJ = *(*int32)(unsafe.Add(a, uint32(l0<<5+cK&255<<2)+uint32(_consts[174])))
	ai = eJ
	goto c
n:
	cI = 0
	*(*int32)(unsafe.Add(a, _consts[148])) = cI
	y = cI
	goto i
aS:
	cH = cF + -1
	if cH != 0 {
		cF = cH
		ac = ac + 8
		a0 = a0 + -64
		goto aR
	}
	goto n
E:
	eK = 0
	cL = *(*int32)(unsafe.Add(a, _consts[148]))
	if uint32(cL) < uint32(l0) {
		ai = eK
		goto c
	}
	cM = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[175]))
	eL = *(*int32)(unsafe.Add(a, _consts[22]))
	v = int32(uint32(eL) >> 13)
	if uint32(v) < uint32(a1) {
		goto by
	}
	cN = v
bz:
	eM = *(*int32)(unsafe.Add(a, _consts[129]))
	a2 = int32(uint32(eM) >> 13)
	if uint32(a1) < uint32(a2) {
		goto bA
	}
	w = v
bB:
	if uint32(a2) <= uint32(w) {
		af = cM
		goto F
	}
	cO = 0
	f = w
	ad = cO
	ae = cO
bC:
	cP = f & 63
	if cP|ad != 0 {
		goto G
	}
	fr = *(*int64)(unsafe.Add(a, uint32(int32(uint32(f)>>3))+uint32(_consts[151])))
	if fr != 0 {
		goto G
	}
	a4 = f | 63
	a5 = 0
	a6 = ae
H:
	cR = a4 + 1
	if uint32(cR) < uint32(a2) {
		f = cR
		ad = a5
		ae = a6
		goto bC
	}
	af = 0
F:
	if af != 0 {
		c0 = cM
		ah = af
		goto bD
	}
	if uint32(w) <= uint32(v) {
		goto I
	}
	cS = 0
	ag = cS
	g = v
	a7 = cS
bE:
	cT = g & 63
	if cT|ag != 0 {
		goto bF
	}
	ft = *(*int64)(unsafe.Add(a, uint32(int32(uint32(g)>>3))+uint32(_consts[151])))
	if ft == 0 {
		goto bG
	}
bF:
	fu = *(*int64)(unsafe.Add(a, uint32(int32(uint32(g)>>3)&536870904)+uint32(_consts[151])))
	if int64(uint64(fu)>>(uint(base.I64_extend_i32_u(cT))%64))&1 == 0 {
		cV = g
		goto J
	}
	if ag != 0 {
		goto bH
	}
	a8 = g
bI:
	cU = ag + 1
	if cU != l0 {
		cW = cU
		cX = g
		cY = a8
		goto K
	}
	a9 = a8
bJ:
	c0 = base.B2i32(a9 == 0)
	ah = a9
bD:
	if c0 != 0 {
		ai = 0
		goto c
	}
	if l0 == 0 {
		goto bK
	}
	x = ah
	c1 = l0 & -2
bL:
	c2 = 3
	c3 = 536870904
	c4 = int32(uint32(x)>>(uint(c2)%32)) & c3
	fv = *(*int64)(unsafe.Add(a, uint32(c4)+uint32(_consts[151])))
	eb = -2
	*(*int64)(unsafe.Add(a, uint32(c4)+uint32(_consts[151]))) = fv & base.I64_rotl(eb, base.I64_extend_i32_u(x))
	c5 = x + 1
	c6 = int32(uint32(c5)>>(uint(c2)%32)) & c3
	fw = *(*int64)(unsafe.Add(a, uint32(c6)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(c6)+uint32(_consts[151]))) = fw & base.I64_rotl(eb, base.I64_extend_i32_u(c5))
	ba = x + 2
	c7 = c1 + -2
	if c7 != 0 {
		x = ba
		c1 = c7
		goto bL
	}
	if l0&1 == 0 {
		goto bM
	}
	c8 = int32(uint32(ba)>>3) & 536870904
	fx = *(*int64)(unsafe.Add(a, uint32(c8)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(c8)+uint32(_consts[151]))) = fx & base.I64_rotl(int64(-2), base.I64_extend_i32_u(ba))
bM:
	*(*int32)(unsafe.Add(a, _consts[148])) = cL - l0
bK:
	*(*int32)(unsafe.Add(a, _consts[175])) = ah + l0
	y = ah
	goto i
by:
	cN = a1
	goto bz
bA:
	w = cN
	goto bB
G:
	fs = *(*int64)(unsafe.Add(a, uint32(int32(uint32(f)>>3)&536870904)+uint32(_consts[151])))
	if base.B2i32(int64(uint64(fs)>>(uint(base.I64_extend_i32_u(cP))%64))&1 == 0) != 0 {
		a4 = f
		a5 = 0
		a6 = ae
		goto H
	}
	if ad != 0 {
		goto bN
	}
	a3 = f
bO:
	cQ = ad + 1
	if cQ == l0 {
		af = a3
		goto F
	}
	a4 = f
	a5 = cQ
	a6 = a3
	goto H
bN:
	a3 = ae
	goto bO
I:
	a9 = 0
	goto bJ
K:
	cZ = cX + 1
	if uint32(cZ) < uint32(w) {
		ag = cW
		g = cZ
		a7 = cY
		goto bE
	}
	goto I
J:
	cW = 0
	cX = cV
	cY = a7
	goto K
bG:
	cV = g | 63
	goto J
bH:
	a8 = a7
	goto bI
d:
	C = aq
	goto j
aU:
	if 16 < uint32(l0) {
		goto L
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[150]))))
	if dh == 0 {
		goto L
	}
	di = dh + -1
	*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[150]))) = uint8(di)
	eR = *(*int32)(unsafe.Add(a, uint32(l0<<5+di&255<<2)+uint32(_consts[174])))
	aq = eR
	goto d
o:
	dg = 0
	*(*int32)(unsafe.Add(a, _consts[148])) = dg
	C = dg
	goto j
aW:
	df = dd + -1
	if df != 0 {
		dd = df
		ak = ak + 8
		bb = bb + -64
		goto aV
	}
	goto o
L:
	eS = 0
	dj = *(*int32)(unsafe.Add(a, _consts[148]))
	if uint32(dj) < uint32(l0) {
		aq = eS
		goto d
	}
	dk = 0
	bc = *(*int32)(unsafe.Add(a, _consts[175]))
	eT = *(*int32)(unsafe.Add(a, _consts[22]))
	z = int32(uint32(eT) >> 13)
	if uint32(z) < uint32(bc) {
		goto bP
	}
	dl = z
bQ:
	eU = *(*int32)(unsafe.Add(a, _consts[129]))
	bd = int32(uint32(eU) >> 13)
	if uint32(bc) < uint32(bd) {
		goto bR
	}
	A = z
bS:
	if uint32(bd) <= uint32(A) {
		an = dk
		goto M
	}
	dm = 0
	h = A
	al = dm
	am = dm
bT:
	dn = h & 63
	if dn|al != 0 {
		goto N
	}
	fy = *(*int64)(unsafe.Add(a, uint32(int32(uint32(h)>>3))+uint32(_consts[151])))
	if fy != 0 {
		goto N
	}
	bf = h | 63
	bg = 0
	bh = am
O:
	dp = bf + 1
	if uint32(dp) < uint32(bd) {
		h = dp
		al = bg
		am = bh
		goto bT
	}
	an = 0
M:
	if an != 0 {
		dy = dk
		ap = an
		goto bU
	}
	if uint32(A) <= uint32(z) {
		goto P
	}
	dq = 0
	ao = dq
	i = z
	bi = dq
bV:
	dr = i & 63
	if dr|ao != 0 {
		goto bW
	}
	fA = *(*int64)(unsafe.Add(a, uint32(int32(uint32(i)>>3))+uint32(_consts[151])))
	if fA == 0 {
		goto bX
	}
bW:
	fB = *(*int64)(unsafe.Add(a, uint32(int32(uint32(i)>>3)&536870904)+uint32(_consts[151])))
	if int64(uint64(fB)>>(uint(base.I64_extend_i32_u(dr))%64))&1 == 0 {
		dt = i
		goto Q
	}
	if ao != 0 {
		goto bY
	}
	bj = i
bZ:
	ds = ao + 1
	if ds != l0 {
		du = ds
		dv = i
		dw = bj
		goto R
	}
	bk = bj
b0:
	dy = base.B2i32(bk == 0)
	ap = bk
bU:
	if dy != 0 {
		aq = 0
		goto d
	}
	if l0 == 0 {
		goto b1
	}
	B = ap
	dz = l0 & -2
b2:
	dA = 3
	dB = 536870904
	dC = int32(uint32(B)>>(uint(dA)%32)) & dB
	fC = *(*int64)(unsafe.Add(a, uint32(dC)+uint32(_consts[151])))
	ec = -2
	*(*int64)(unsafe.Add(a, uint32(dC)+uint32(_consts[151]))) = fC & base.I64_rotl(ec, base.I64_extend_i32_u(B))
	dD = B + 1
	dE = int32(uint32(dD)>>(uint(dA)%32)) & dB
	fD = *(*int64)(unsafe.Add(a, uint32(dE)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(dE)+uint32(_consts[151]))) = fD & base.I64_rotl(ec, base.I64_extend_i32_u(dD))
	bl = B + 2
	dF = dz + -2
	if dF != 0 {
		B = bl
		dz = dF
		goto b2
	}
	if l0&1 == 0 {
		goto b3
	}
	dG = int32(uint32(bl)>>3) & 536870904
	fE = *(*int64)(unsafe.Add(a, uint32(dG)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(dG)+uint32(_consts[151]))) = fE & base.I64_rotl(int64(-2), base.I64_extend_i32_u(bl))
b3:
	*(*int32)(unsafe.Add(a, _consts[148])) = dj - l0
b1:
	*(*int32)(unsafe.Add(a, _consts[175])) = ap + l0
	C = ap
	goto j
bP:
	dl = bc
	goto bQ
bR:
	A = dl
	goto bS
N:
	fz = *(*int64)(unsafe.Add(a, uint32(int32(uint32(h)>>3)&536870904)+uint32(_consts[151])))
	if base.B2i32(int64(uint64(fz)>>(uint(base.I64_extend_i32_u(dn))%64))&1 == 0) != 0 {
		bf = h
		bg = 0
		bh = am
		goto O
	}
	if al != 0 {
		goto b4
	}
	be = h
b5:
	do = al + 1
	if do == l0 {
		an = be
		goto M
	}
	bf = h
	bg = do
	bh = be
	goto O
b4:
	be = am
	goto b5
P:
	bk = 0
	goto b0
R:
	dx = dv + 1
	if uint32(dx) < uint32(A) {
		ao = du
		i = dx
		bi = dw
		goto bV
	}
	goto P
Q:
	du = 0
	dv = dt
	dw = bi
	goto R
bX:
	dt = i | 63
	goto Q
bY:
	bj = bi
	goto bZ
}
func Fn1777(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, y, d, z, k, b, g, l, e, f, A, B, C, D, h, n int32
	var i, o, E, F, p, j, G, c, q, H, I, r, J, K, s int32
	var t, u, L, v, N, O, P, w, Q int64
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[24]))
	d = y + l0<<8&134217472
	t = *(*int64)(unsafe.Add(a, uint32(d)+16))
	u = t & 1
	z = *(*int32)(unsafe.Add(a, _consts[78]))
	k = z + l0*12
	b = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if l1 == x {
		goto c
	}
	if base.I32_wrap_i64(u) == 0 {
		L = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(l3))) = L + base.I64_extend_i32_u(b)<<13
		return
	}
c:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = t & -2
	v = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if base.I32_wrap_i64(v)&1 != 0 {
		goto d
	}
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+2)) = uint8(g)
	N = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(d))) = N & -2
	if b == g {
		goto a
	}
	l = b & 3
	if uint32(b) < 4 {
		n = g
		goto e
	}
	e = 0
f:
	f = 0
	A = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*uint8)(unsafe.Add(a, uint32(A+l0+e))) = uint8(f)
	B = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*uint8)(unsafe.Add(a, uint32(B+l0+e+1))) = uint8(f)
	C = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*uint8)(unsafe.Add(a, uint32(C+l0+e+2))) = uint8(f)
	D = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*uint8)(unsafe.Add(a, uint32(D+l0+e+3))) = uint8(f)
	h = e + 4
	if b&-4 != h {
		e = h
		goto f
	}
	if l == 0 {
		goto g
	}
	n = h
e:
	i = n + l0
	o = l
h:
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*uint8)(unsafe.Add(a, uint32(F+i))) = uint8(E)
	p = o + -1
	if p != 0 {
		i = i + 1
		o = p
		goto h
	}
g:
	if 15 <= uint32(b+-2) {
		goto b
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))))
	if 7 < uint32(j) {
		goto b
	}
	G = j + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(b<<5+j<<2)+uint32(_consts[174]))) = l0
	return
a:
	return
d:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = v & -2
	P = *(*int64)(unsafe.Add(a, uint32(l3)))
	w = base.I64_extend_i32_u(b) << 13
	*(*int64)(unsafe.Add(a, uint32(l3))) = P + w
	if u == 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = Q + w
	goto a
b:
	c = l0
	q = b
i:
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*uint8)(unsafe.Add(a, uint32(I+c))) = uint8(H)
	r = int32(uint32(c)>>3) & 536870904
	O = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[151]))) = int64(1)<<(uint(base.I64_extend_i32_u(c))%64) | O
	J = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, _consts[148])) = J + 1
	K = *(*int32)(unsafe.Add(a, _consts[149]))
	if uint32(K) <= uint32(c) {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[149])) = c
j:
	s = q + -1
	if s != 0 {
		c = c + 1
		q = s
		goto i
	}
	goto a
	goto a
}
func Fn1789(m *base.Module, l0 int32) int32 {
	a := m.M
	var H, q, r, I, i, J, K, L, N, O, s, P, t, u, Q, e int32
	var R, S, v, w, d, T, U, x, j, V, k, W, X, Y, Z, aa int32
	var l, y, c, z, f, b, ab, A, ac, ad, n, ae, af, ag, ah, ai int32
	var B, C, g int32
	var aj, h, ak, D, al, o, am, E, F, G, p int64
	_ = ab
	if !(1 <= l0) {
		return 0
	}
	H = 0
	q = *(*int32)(unsafe.Add(a, _consts[24]))
	r = int32(uint32(l0) >> 5)
	aj = *(*int64)(unsafe.Add(a, uint32(q+r&67108608+r&224)))
	if int64(uint64(aj)>>(uint(base.I64_extend_i32_u(int32(uint32(l0)>>4)))%64))&1 == 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, _consts[77]))
	i = int32(uint32(l0) >> 13)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I+i))))
	switch J + -1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
		s = H
	}
j:
	h = base.I64_extend_i32_u(s)
c:
	u = 0
	if h < 16 {
		g = u
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	e = Q + l0
	R = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	if R != 0 {
		goto k
	}
	S = 0
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	w = v + l0
	d = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if d < 1 {
		c = S
		goto a
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[24]))
	x = int32(uint32(d) >> 5)
	ak = *(*int64)(unsafe.Add(a, uint32(U+x&67108608+x&224)))
	if int64(uint64(ak)>>(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&1 == 0 {
		c = T
		goto a
	}
	j = 0
	V = *(*int32)(unsafe.Add(a, _consts[77]))
	k = int32(uint32(d) >> 13)
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V+k))))
	switch W + -1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
		c = j
	}
a:
	return c
b:
	return g
g:
	P = 0
	t = *(*int32)(unsafe.Add(a, _consts[22]))
	if uint32(t) <= uint32(l0) {
		g = P
		goto b
	}
	h = base.I64_extend_i32_u(t) - base.I64_extend_i32_u(l0)
	goto c
i:
	N = *(*int32)(unsafe.Add(a, _consts[78]))
	O = *(*int32)(unsafe.Add(a, uint32(N+i*12)+8))
	s = O << 13
	goto j
h:
	K = *(*int32)(unsafe.Add(a, _consts[78]))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(K+i*12))))
	h = base.I64_extend_i32_u(L)
	goto c
k:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	f = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	if uint32(f) < uint32(z) {
		g = u
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if b != 0 {
		goto n
	}
	return base.B2i32(z == 0)
d:
	if uint32(l) < 80 {
		c = j
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(v+d)+19)))
	if y&224 != 160 {
		c = j
		goto a
	}
	D = base.I64_extend_i32_u(y & 31)
	al = int64(*(*uint32)(unsafe.Add(a, uint32(w))))
	c = base.B2i32(uint64(al) <= uint64(int64(1)<<(uint(D)%64))) & base.B2i32(uint64(int64(20)<<(uint(D)%64)) <= uint64(base.I64_extend_i32_u(l)))
	goto a
m:
	Z = *(*int32)(unsafe.Add(a, _consts[78]))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+k*12)+8))
	l = aa << 13
	goto d
l:
	X = *(*int32)(unsafe.Add(a, _consts[78]))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(X+k*12))))
	l = Y
	goto d
n:
	if uint32(f) < 9 {
		goto o
	}
	o = base.I64_extend_i32_u(f) * 9
p:
	if b != l0+16 {
		goto q
	}
	return base.B2i32(uint64(o+16) <= uint64(h))
o:
	o = base.I64_extend_i32_u(f<<3+8) & 65528
	goto p
q:
	ab = base.B2i32(b < 1)
	if b < 1 {
		goto e
	}
	A = int32(uint32(b) >> 5)
	am = *(*int64)(unsafe.Add(a, uint32(q+A&67108608+A&224)))
	if int64(uint64(am)>>(uint(base.I64_extend_i32_u(int32(uint32(b)>>4)))%64))&1 == 0 {
		goto e
	}
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[77]))
	n = int32(uint32(b) >> 13)
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad+n))))
	switch ae + -1 {
	case 0:
		goto r
	case 1:
		goto s
	default:
		B = ac
	}
t:
	p = base.I64_extend_i32_u(B)
f:
	g = base.B2i32(o <= p)
	goto b
e:
	E = -1
	C = *(*int32)(unsafe.Add(a, _consts[22]))
	if uint32(C) <= uint32(b) {
		goto u
	}
	F = base.I64_extend_i32_u(C) - base.I64_extend_i32_s(b)
v:
	if b < 1 {
		goto w
	}
	G = F
x:
	p = G
	goto f
s:
	ah = *(*int32)(unsafe.Add(a, _consts[78]))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+n*12)+8))
	B = ai << 13
	goto t
r:
	af = *(*int32)(unsafe.Add(a, _consts[78]))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(af+n*12))))
	p = base.I64_extend_i32_u(ag)
	goto f
u:
	F = E
	goto v
w:
	G = E
	goto x
}
func Fn1803(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var S, l, n, o, T, U, V, W, X, p, q, r, Y, Z, aa, ab int32
	var s, t, ac, h, ad, ae, af, ag, ah, u, ai, v, aj, i, w, x int32
	var y, c, ak, z, al, am, j, an, ao, ap, aq, ar, A, B, C, d int32
	var e, as, D, E, F, at, au, f, av, G, H, I, aw, ax, b int32
	var ay, J, az, aA, K, aB, aC, g, L, aD, N, O, P, k, aE, Q int64
	var aF, aG, R, aH int64
	_ = ak
	switch l1 + -5 {
	case 0, 1, 4, 6, 7, 10, 23, 24, 25, 26, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86:
		goto i
	case 2:
		goto j
	default:
		b = 0
	case 27:
		goto k
	case 67:
		goto l
	}
a:
	return b
i:
	f = 1
	if l0 < f {
		b = f
		goto a
	}
	av = *(*int32)(unsafe.Add(a, _consts[24]))
	G = int32(uint32(l0) >> 5)
	H = av + G&67108608 + G&224
	aG = *(*int64)(unsafe.Add(a, uint32(H)))
	I = int32(uint32(l0) >> 4)
	R = int64(1) << (uint(base.I64_extend_i32_u(I)) % 64)
	if aG&R == 0 {
		b = f
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(H)+8))
	if aH&R == 0 {
		b = f
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, _consts[8]))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw+I))))
	b = base.B2i32(ax != l1&255)
	goto a
k:
	e = 1
	if l0 < e {
		b = e
		goto a
	}
	as = *(*int32)(unsafe.Add(a, _consts[24]))
	D = int32(uint32(l0) >> 5)
	E = as + D&67108608 + D&224
	aE = *(*int64)(unsafe.Add(a, uint32(E)))
	F = int32(uint32(l0) >> 4)
	Q = int64(1) << (uint(base.I64_extend_i32_u(F)) % 64)
	if aE&Q == 0 {
		b = e
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(E)+8))
	if aF&Q == 0 {
		b = e
		goto a
	}
	at = *(*int32)(unsafe.Add(a, _consts[8]))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at+F))))
	return base.B2i32(au != 32)
l:
	if l0 < 1 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, _consts[24]))
	p = int32(uint32(l0) >> 5)
	q = X + p&67108608 + p&224
	aA = *(*int64)(unsafe.Add(a, uint32(q)))
	r = int32(uint32(l0) >> 4)
	K = int64(1) << (uint(base.I64_extend_i32_u(r)) % 64)
	if aA&K == 0 {
		goto b
	}
	aB = *(*int64)(unsafe.Add(a, uint32(q)+8))
	if aB&K == 0 {
		goto b
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[8]))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z+r))))
	if aa == 72 {
		b = Y
		goto a
	}
b:
	if 1 <= l0 {
		goto m
	}
	d = 0
c:
	return d
j:
	if l0 < 1 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, _consts[24]))
	l = int32(uint32(l0) >> 5)
	n = S + l&67108608 + l&224
	ay = *(*int64)(unsafe.Add(a, uint32(n)))
	o = int32(uint32(l0) >> 4)
	J = int64(1) << (uint(base.I64_extend_i32_u(o)) % 64)
	if ay&J == 0 {
		goto d
	}
	az = *(*int64)(unsafe.Add(a, uint32(n)+8))
	if az&J == 0 {
		goto d
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[8]))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U+o))))
	if V == 7 {
		b = T
		goto a
	}
d:
	W = Fn1789(m, l0)
	a = m.M
	return W
m:
	ab = 0
	s = *(*int32)(unsafe.Add(a, _consts[24]))
	t = int32(uint32(l0) >> 5)
	aC = *(*int64)(unsafe.Add(a, uint32(s+t&67108608+t&224)))
	if int64(uint64(aC)>>(uint(base.I64_extend_i32_u(int32(uint32(l0)>>4)))%64))&1 == 0 {
		goto n
	}
	ac = *(*int32)(unsafe.Add(a, _consts[77]))
	h = int32(uint32(l0) >> 13)
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac+h))))
	switch ad + -1 {
	case 0:
		goto o
	case 1:
		goto p
	default:
		u = ab
	}
q:
	g = base.I64_extend_i32_u(u)
e:
	if 16 <= g {
		goto r
	}
	d = 0
	goto c
f:
	d = C
	goto c
n:
	ai = 0
	v = *(*int32)(unsafe.Add(a, _consts[22]))
	if uint32(v) <= uint32(l0) {
		C = ai
		goto f
	}
	g = base.I64_extend_i32_u(v) - base.I64_extend_i32_u(l0)
	goto e
p:
	ag = *(*int32)(unsafe.Add(a, _consts[78]))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+h*12)+8))
	u = ah << 13
	goto q
o:
	ae = *(*int32)(unsafe.Add(a, _consts[78]))
	af = int32(*(*uint16)(unsafe.Add(a, uint32(ae+h*12))))
	g = base.I64_extend_i32_u(af)
	goto e
r:
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	i = aj + l0
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	x = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(w) < uint32(x) {
		goto s
	}
	y = x
t:
	L = base.I64_extend_i32_u(y) << 3
	c = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if c != l0+16 {
		goto u
	}
	d = base.B2i32(uint64(L+16) <= uint64(g))
	goto c
s:
	y = w
	goto t
u:
	ak = base.B2i32(c < 1)
	if c < 1 {
		goto g
	}
	z = int32(uint32(c) >> 5)
	aD = *(*int64)(unsafe.Add(a, uint32(s+z&67108608+z&224)))
	if int64(uint64(aD)>>(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&1 == 0 {
		goto g
	}
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[77]))
	j = int32(uint32(c) >> 13)
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am+j))))
	switch an + -1 {
	case 0:
		goto v
	case 1:
		goto w
	default:
		A = al
	}
x:
	k = base.I64_extend_i32_u(A)
h:
	C = base.B2i32(L <= k)
	goto f
g:
	N = -1
	B = *(*int32)(unsafe.Add(a, _consts[22]))
	if uint32(B) <= uint32(c) {
		goto y
	}
	O = base.I64_extend_i32_u(B) - base.I64_extend_i32_s(c)
z:
	if c < 1 {
		goto A
	}
	P = O
B:
	k = P
	goto h
w:
	aq = *(*int32)(unsafe.Add(a, _consts[78]))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+j*12)+8))
	A = ar << 13
	goto x
v:
	ao = *(*int32)(unsafe.Add(a, _consts[78]))
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(ao+j*12))))
	k = base.I64_extend_i32_u(ap)
	goto h
y:
	O = N
	goto z
A:
	P = N
	goto B
}
func Fn1834(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, p, P, Q, R, S, d, c, T, q, r, e, U, V, W, g int32
	var s, h, t, u, v, i, w, X, j, Y, x, y, Z, aa, z, ab int32
	var A, B, ac, ad, ae, C, D, af, k, ag, ah, ai, l, aj, ak, E int32
	var al, am, an, ao, F, ap, G, H, aq, ar int32
	var b float64
	var n, I, J, K, L, f, N, as, O, at, au, av, aw, ax int64
	_, _ = R, T
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	p = o + l0
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	Q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(l1) < uint32(Q) {
		d = o
		goto h
	}
	R = Fn1833(m, l0, l1+1)
	a = m.M
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	d = S
h:
	if uint32(l1) < uint32(P) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d+l0))) = l1 + 1
i:
	c = *(*int32)(unsafe.Add(a, uint32(d+l0)+4))
	b = *(*float64)(unsafe.Add(a, uint32(l2)))
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	I = n + -1
	if 3 < uint64(I) {
		goto c
	}
	switch base.I32_wrap_i64(I) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto j
	}
	J = base.I64_reinterpret_f64(b)
	if 18444492273895866367 < uint64(J) {
		goto k
	}
	K = J
l:
	i = d
	f = K
e:
	w = l1 << 3
	if f == 0 {
		goto m
	}
	N = f
n:
	*(*int64)(unsafe.Add(a, uint32(i+c+w))) = N
	if uint32(base.I32_wrap_i64(n)) < 3 {
		goto b
	}
	if c == l0+16 {
		goto o
	}
	X = 0
	j = *(*int32)(unsafe.Add(a, _consts[22]))
	if j == X {
		goto a
	}
	if c&15 != 0 {
		goto d
	}
	if uint32(c) < uint32(j) {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, _consts[24]))
	x = int32(uint32(c) >> 5)
	y = Y + x&134217472 + x&224
	as = *(*int64)(unsafe.Add(a, uint32(y)))
	O = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(c)>>4))) % 64)
	if as&O == 0 {
		goto d
	}
	at = *(*int64)(unsafe.Add(a, uint32(y)+16))
	if at&O != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, _consts[23]))
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(Z+int32(uint32(c+w)>>9)))) = uint8(aa)
p:
	return
c:
	i = d
	f = n<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(b)) | -2251799813685248
	goto e
j:
	if base.F64_ge(b, float64(0)) == 0 {
		goto q
	}
	if base.F64_lt(b, float64(4.294967296e+09)) != 0 {
		goto c
	}
q:
	if base.F64_ge(b, float64(2.251799813685248e+15)) == 0 {
		goto f
	}
	if base.F64_lt(b, float64(2.251804108652544e+15)) == 0 {
		goto f
	}
	u = base.I32_trunc_sat_f64_u(base.F64_add(b, float64(-2.251799813685248e+15)))
	v = d
r:
	i = v
	f = base.I64_extend_i32_u(u) | -2212217395085312
	goto e
k:
	K = 9221120237041090560
	goto l
f:
	T = 0
	q = 4
	r = int32(*(*uint16)(unsafe.Add(a, _consts[5])))
	e = *(*int32)(unsafe.Add(a, _consts[6]))
	U = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(U) <= uint32(e) {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = e + r
	V = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(V+int32(uint32(e)>>4)))) = uint8(q)
	g = e
t:
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	h = g + s
	L = base.I64_trunc_sat_f64_u(base.F64_abs(b))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(h))) = base.F64_lt(b, float64(0))
	if uint64(L) < 4294967296 {
		goto u
	}
	t = 2
v:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = t
	u = g
	v = s
	goto r
s:
	W = Fn1760(m, r, q)
	a = m.M
	g = W
	goto t
u:
	t = 1
	goto v
m:
	N = -2243003720663040
	goto n
b:
	return
o:
	ao = 0
	F = *(*int32)(unsafe.Add(a, _consts[22]))
	if F == ao {
		goto b
	}
	if uint32(l0) < uint32(F) {
		goto w
	}
	ap = *(*int32)(unsafe.Add(a, _consts[24]))
	G = int32(uint32(l0) >> 5)
	H = ap + G&134217472 + G&224
	aw = *(*int64)(unsafe.Add(a, uint32(H)))
	ax = *(*int64)(unsafe.Add(a, uint32(H)+16))
	if aw&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l0)>>4)))%64))&(ax^-1) == 0 {
		goto b
	}
w:
	aq = *(*int32)(unsafe.Add(a, _consts[23]))
	ar = 1
	*(*uint8)(unsafe.Add(a, uint32(aq+int32(uint32(l0)>>9)))) = uint8(ar)
	goto b
a:
	goto p
d:
	if l0 == 0 {
		goto a
	}
	z = int32(uint32(l0) >> 4)
	if uint32(l0) < uint32(j) {
		goto x
	}
	ab = *(*int32)(unsafe.Add(a, _consts[24]))
	A = int32(uint32(l0) >> 5)
	B = ab + A&134217472 + A&224
	au = *(*int64)(unsafe.Add(a, uint32(B)))
	av = *(*int64)(unsafe.Add(a, uint32(B)+16))
	if au&(int64(1)<<(uint(base.I64_extend_i32_u(z))%64))&(av^-1) == 0 {
		goto y
	}
x:
	ac = *(*int32)(unsafe.Add(a, _consts[23]))
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(ac+int32(uint32(l0)>>9)))) = uint8(ad)
y:
	ae = *(*int32)(unsafe.Add(a, _consts[8]))
	C = ae + z
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if D == 72 {
		goto a
	}
	if D == 246 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, _consts[77]))
	k = int32(uint32(l0) >> 13)
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af+k))))
	switch ag + -1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
		goto a
	}
g:
	an = 72
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(an)
	goto a
A:
	if l0&8191 != 0 {
		goto a
	}
	goto g
z:
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[78]))
	l = ai + k*12
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	if aj&8 == ah {
		E = k
		goto B
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l)+8))
	E = ak
B:
	al = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	am = base.I32_rem_u_s(l0-E<<13, al)
	if am == 0 {
		goto g
	}
	goto a
	goto a
}
func Fn1842(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var N, g, d, O, P, Q, c, R, o, p, e, S, T, U, h, V int32
	var i, q, r, s, t, u, W, j, X, v, w, Y, Z, x, aa, y int32
	var z, ab, ac, ad, A, B, ae, k, af, ag, ah, l, ai, aj, C, ak int32
	var al, am, an, D, ao, E, F, ap, aq int32
	var b float64
	var n, G, H, I, J, f, K, ar, L, as, at, au, av, aw int64
	_ = R
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	g = N + l1
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	O = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(O) <= uint32(d) {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = P
i:
	b = *(*float64)(unsafe.Add(a, uint32(l2)))
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	G = n + -1
	if 3 < uint64(G) {
		goto c
	}
	switch base.I32_wrap_i64(G) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto j
	}
	H = base.I64_reinterpret_f64(b)
	if 18444492273895866367 < uint64(H) {
		goto k
	}
	I = H
l:
	f = I
e:
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	t = d + 1
	*(*int32)(unsafe.Add(a, uint32(s+l1))) = t
	u = d << 3
	if f == 0 {
		goto m
	}
	K = f
n:
	*(*int64)(unsafe.Add(a, uint32(s+c+u))) = K
	if uint32(base.I32_wrap_i64(n)) < 3 {
		goto b
	}
	if c == l1+16 {
		goto o
	}
	W = 0
	j = *(*int32)(unsafe.Add(a, _consts[22]))
	if j == W {
		goto a
	}
	if c&15 != 0 {
		goto d
	}
	if uint32(c) < uint32(j) {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, _consts[24]))
	v = int32(uint32(c) >> 5)
	w = X + v&134217472 + v&224
	ar = *(*int64)(unsafe.Add(a, uint32(w)))
	L = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(c)>>4))) % 64)
	if ar&L == 0 {
		goto d
	}
	as = *(*int64)(unsafe.Add(a, uint32(w)+16))
	if as&L != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, _consts[23]))
	Z = 1
	*(*uint8)(unsafe.Add(a, uint32(Y+int32(uint32(c+u)>>9)))) = uint8(Z)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(t)
	return
h:
	Q = Fn1833(m, l1, d+1)
	a = m.M
	c = Q
	goto i
c:
	f = n<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(b)) | -2251799813685248
	goto e
j:
	if base.F64_ge(b, float64(0)) == 0 {
		goto p
	}
	if base.F64_lt(b, float64(4.294967296e+09)) != 0 {
		goto c
	}
p:
	if base.F64_ge(b, float64(2.251799813685248e+15)) == 0 {
		goto f
	}
	if base.F64_lt(b, float64(2.251804108652544e+15)) == 0 {
		goto f
	}
	r = base.I32_trunc_sat_f64_u(base.F64_add(b, float64(-2.251799813685248e+15)))
q:
	f = base.I64_extend_i32_u(r) | -2212217395085312
	goto e
k:
	I = 9221120237041090560
	goto l
f:
	R = 0
	o = 4
	p = int32(*(*uint16)(unsafe.Add(a, _consts[5])))
	e = *(*int32)(unsafe.Add(a, _consts[6]))
	S = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(S) <= uint32(e) {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = e + p
	T = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(T+int32(uint32(e)>>4)))) = uint8(o)
	h = e
s:
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	i = h + V
	J = base.I64_trunc_sat_f64_u(base.F64_abs(b))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(i))) = base.F64_lt(b, float64(0))
	if uint64(J) < 4294967296 {
		goto t
	}
	q = 2
u:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = q
	r = h
	goto q
r:
	U = Fn1760(m, p, o)
	a = m.M
	h = U
	goto s
t:
	q = 1
	goto u
m:
	K = -2243003720663040
	goto n
o:
	an = 0
	D = *(*int32)(unsafe.Add(a, _consts[22]))
	if D == an {
		goto b
	}
	if uint32(l1) < uint32(D) {
		goto v
	}
	ao = *(*int32)(unsafe.Add(a, _consts[24]))
	E = int32(uint32(l1) >> 5)
	F = ao + E&134217472 + E&224
	av = *(*int64)(unsafe.Add(a, uint32(F)))
	aw = *(*int64)(unsafe.Add(a, uint32(F)+16))
	if av&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(aw^-1) == 0 {
		goto b
	}
v:
	ap = *(*int32)(unsafe.Add(a, _consts[23]))
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(ap+int32(uint32(l1)>>9)))) = uint8(aq)
	goto b
a:
	goto b
d:
	if l1 == 0 {
		goto a
	}
	x = int32(uint32(l1) >> 4)
	if uint32(l1) < uint32(j) {
		goto w
	}
	aa = *(*int32)(unsafe.Add(a, _consts[24]))
	y = int32(uint32(l1) >> 5)
	z = aa + y&134217472 + y&224
	at = *(*int64)(unsafe.Add(a, uint32(z)))
	au = *(*int64)(unsafe.Add(a, uint32(z)+16))
	if at&(int64(1)<<(uint(base.I64_extend_i32_u(x))%64))&(au^-1) == 0 {
		goto x
	}
w:
	ab = *(*int32)(unsafe.Add(a, _consts[23]))
	ac = 1
	*(*uint8)(unsafe.Add(a, uint32(ab+int32(uint32(l1)>>9)))) = uint8(ac)
x:
	ad = *(*int32)(unsafe.Add(a, _consts[8]))
	A = ad + x
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if B == 72 {
		goto a
	}
	if B == 246 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, _consts[77]))
	k = int32(uint32(l1) >> 13)
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+k))))
	switch af + -1 {
	case 0:
		goto y
	case 1:
		goto z
	default:
		goto a
	}
g:
	am = 72
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(am)
	goto a
z:
	if l1&8191 != 0 {
		goto a
	}
	goto g
y:
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[78]))
	l = ah + k*12
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	if ai&8 == ag {
		C = k
		goto A
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l)+8))
	C = aj
A:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	al = base.I32_rem_u_s(l1-C<<13, ak)
	if al == 0 {
		goto g
	}
	goto a
	goto a
}
func Fn1847(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ax, t, c, K, u, ay, v, az, b, L, j, N, aA, f, h, aB int32
	var aC, aD, w, aE, k, x, d, aF, aG, aH, O, P, Q, aI, aJ, l int32
	var aK, aL, aM, aN, R, S, y, n, aO, aP, aQ, g, i, aR, aS, aT int32
	var z, aU, o, A, e, aV, aW, aX, T, U, V, aY, aZ, p, a0, a1 int32
	var a2, a3, q, a4, B, W, a5, a6, a7, a8, X, Y, a9, Z, aa, ba int32
	var bb, bc, ab, ac, bd, C, be, bf, bg, D, bh, bi, ad, bj, bk, bl int32
	var bm, bn int32
	var bo float64
	var bp, bq, ae, E, br, bs, af, ag, F, ah, G, ai, aj, r, ak, al int64
	var am, bt, bu, bv, an, H, bw, bx, ao, ap, I, aq, J, ar, as, s int64
	var at, au, av, by, bz, bA, aw int64
	_, _, _, _, _, _ = aC, aK, aN, aS, a0, a3
	ax = m.G0
	t = ax - 16
	m.G0 = t
	bo = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = base.I32_trunc_sat_f64_u(bo)
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = c
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	u = K + c
	ay = *(*int32)(unsafe.Add(a, uint32(u)+4))
	v = *(*int32)(unsafe.Add(a, uint32(K+ay)+8))
	az = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if az != 0 {
		goto a
	}
	if v != 0 {
		goto h
	}
	b = 195
i:
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	j = L << (uint(v) % 32)
	N = int32(int64(j) + int64(int32(4)))
	if uint32(N) < 8193 {
		goto j
	}
	aA = m.G0
	f = aA - 32
	m.G0 = f
	h = N
e:
	aB = *(*int32)(unsafe.Add(a, _consts[22]))
	if aB != 0 {
		goto k
	}
	Fn1762(m)
	a = m.M
	goto e
a:
	if v != 0 {
		goto l
	}
	aw = 195
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aw
	bm = *(*int32)(unsafe.Add(a, _consts[1]))
	bn = *(*int32)(unsafe.Add(a, uint32(bm+c)+8))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(bn)
	m.G0 = t + 16
	return
h:
	b = 67
	goto i
d:
	a4 = 0
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	W = B + q
	*(*int32)(unsafe.Add(a, uint32(W))) = L
	if j == a4 {
		goto n
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(B+c)+4))
	base.MemoryCopy(m, W+4, B+a5+12, j)
n:
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(a7+c)+8)) = q
	if c == a6 {
		goto a
	}
	a8 = 0
	X = *(*int32)(unsafe.Add(a, _consts[22]))
	if X == a8 {
		goto a
	}
	Y = int32(uint32(c) >> 4)
	if uint32(c) < uint32(X) {
		goto o
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[24]))
	Z = int32(uint32(c) >> 5)
	aa = a9 + Z&134217472 + Z&224
	bz = *(*int64)(unsafe.Add(a, uint32(aa)))
	bA = *(*int64)(unsafe.Add(a, uint32(aa)+16))
	if bz&(int64(1)<<(uint(base.I64_extend_i32_u(Y))%64))&(bA^-1) == 0 {
		goto p
	}
o:
	ba = *(*int32)(unsafe.Add(a, _consts[23]))
	bb = 1
	*(*uint8)(unsafe.Add(a, uint32(ba+int32(uint32(c)>>9)))) = uint8(bb)
p:
	bc = *(*int32)(unsafe.Add(a, _consts[8]))
	ab = bc + Y
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if ac == 58 {
		goto a
	}
	if ac == 246 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, _consts[77]))
	C = int32(uint32(c) >> 13)
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bd+C))))
	switch be + -1 {
	case 0:
		goto q
	case 1:
		goto r
	default:
		goto a
	}
j:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(j)+int64(int32(11))))>>3))+uint32(_consts[84]))))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[5]))))
	y = R * 12
	n = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[6])))
	aO = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[7])))
	if uint32(aO) <= uint32(n) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[6]))) = n + S
	aP = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(aP+int32(uint32(n)>>4)))) = uint8(b)
	q = n
	goto d
t:
	q = l
	goto d
u:
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = aL
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	bt = *(*int64)(unsafe.Add(a, _consts[130]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(bt) >> 20)
	aM = *(*int32)(unsafe.Add(a, _consts[131]))
	aN = Fn1732(m, aM, 33561946, f)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = f + 32
	goto t
v:
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[6]))) = d + k
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[8]))
	if b == 250 {
		goto w
	}
	O = aG
x:
	if uint32(b) < 196 {
		goto y
	}
	P = O
z:
	if b != 0 {
		goto A
	}
	Q = -2
B:
	*(*uint8)(unsafe.Add(a, uint32(aH+int32(uint32(d)>>4)))) = uint8(Q)
	if b != 0 {
		l = d
		goto b
	}
	if k == 0 {
		l = d
		goto b
	}
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, aJ+d, aI, k)
	l = d
	goto b
k:
	aC = 0
	bp = *(*int64)(unsafe.Add(a, _consts[132]))
	bq = *(*int64)(unsafe.Add(a, _consts[133]))
	ae = bp + bq
	E = int64(*(*uint32)(unsafe.Add(a, _consts[134])))
	br = *(*int64)(unsafe.Add(a, _consts[135]))
	if br < 51 {
		G = E
		goto C
	}
	bs = *(*int64)(unsafe.Add(a, _consts[136]))
	af = bs << 1
	ag = 134217728
	if af < ag {
		goto D
	}
	F = ag
E:
	if E < F {
		goto F
	}
	ah = E
G:
	G = ah
C:
	ai = 134217728
	aj = int64(*(*uint32)(unsafe.Add(a, _consts[129])))
	if uint64(aj) < uint64(ai) {
		goto H
	}
	r = 0
I:
	ak = 1048576
	if uint64(ak) < uint64(r) {
		goto J
	}
	al = ak
K:
	if uint64(r) < uint64(G) {
		goto L
	}
	am = G
M:
	if ae < am {
		goto N
	}
	*(*int64)(unsafe.Add(a, _consts[132])) = 0
	Fn1781(m, ae)
	a = m.M
N:
	if uint32(h) < 8193 {
		goto O
	}
	aD = Fn1782(m, h, b)
	a = m.M
	l = aD
	goto b
D:
	F = af
	goto E
F:
	ah = F
	goto G
H:
	r = int64(uint64(ai-aj) >> 2)
	goto I
J:
	al = r
	goto K
L:
	am = al
	goto M
O:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+7)>>3))+uint32(_consts[84]))))
	aE = Fn1780(m, w)
	a = m.M
	if aE == 0 {
		goto u
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[5]))))
	x = w * 12
	d = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[6])))
	aF = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[7])))
	if uint32(aF) <= uint32(d) {
		h = k
		goto e
	}
	goto v
w:
	O = b
	goto x
y:
	P = b
	goto z
A:
	Q = P
	goto B
s:
	aQ = m.G0
	g = aQ - 32
	m.G0 = g
	i = S
f:
	aR = *(*int32)(unsafe.Add(a, _consts[22]))
	if aR != 0 {
		goto P
	}
	Fn1762(m)
	a = m.M
	goto f
Q:
	q = p
	goto d
R:
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = a1
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	by = *(*int64)(unsafe.Add(a, _consts[130]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(by) >> 20)
	a2 = *(*int32)(unsafe.Add(a, _consts[131]))
	a3 = Fn1732(m, a2, 33561946, g)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = g + 32
	goto Q
S:
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[6]))) = e + o
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[8]))
	if b == 250 {
		goto T
	}
	T = aW
U:
	if uint32(b) < 196 {
		goto V
	}
	U = T
W:
	if b != 0 {
		goto X
	}
	V = -2
Y:
	*(*uint8)(unsafe.Add(a, uint32(aX+int32(uint32(e)>>4)))) = uint8(V)
	if b != 0 {
		p = e
		goto c
	}
	if o == 0 {
		p = e
		goto c
	}
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, aZ+e, aY, o)
	p = e
	goto c
P:
	aS = 0
	bu = *(*int64)(unsafe.Add(a, _consts[132]))
	bv = *(*int64)(unsafe.Add(a, _consts[133]))
	an = bu + bv
	H = int64(*(*uint32)(unsafe.Add(a, _consts[134])))
	bw = *(*int64)(unsafe.Add(a, _consts[135]))
	if bw < 51 {
		J = H
		goto Z
	}
	bx = *(*int64)(unsafe.Add(a, _consts[136]))
	ao = bx << 1
	ap = 134217728
	if ao < ap {
		goto aa
	}
	I = ap
ab:
	if H < I {
		goto ac
	}
	aq = H
ad:
	J = aq
Z:
	ar = 134217728
	as = int64(*(*uint32)(unsafe.Add(a, _consts[129])))
	if uint64(as) < uint64(ar) {
		goto ae
	}
	s = 0
af:
	at = 1048576
	if uint64(at) < uint64(s) {
		goto ag
	}
	au = at
ah:
	if uint64(s) < uint64(J) {
		goto ai
	}
	av = J
aj:
	if an < av {
		goto ak
	}
	*(*int64)(unsafe.Add(a, _consts[132])) = 0
	Fn1781(m, an)
	a = m.M
ak:
	if uint32(i) < 8193 {
		goto al
	}
	aT = Fn1782(m, i, b)
	a = m.M
	p = aT
	goto c
aa:
	I = ao
	goto ab
ac:
	aq = I
	goto ad
ae:
	s = int64(uint64(ar-as) >> 2)
	goto af
ag:
	au = s
	goto ah
ai:
	av = au
	goto aj
al:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[84]))))
	aU = Fn1780(m, z)
	a = m.M
	if aU == 0 {
		goto R
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[5]))))
	A = z * 12
	e = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[6])))
	aV = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[7])))
	if uint32(aV) <= uint32(e) {
		i = o
		goto f
	}
	goto S
T:
	T = b
	goto U
V:
	U = b
	goto W
X:
	V = U
	goto Y
g:
	bl = 58
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(bl)
	goto a
r:
	if c&8191 != 0 {
		goto a
	}
	goto g
q:
	bf = 0
	bg = *(*int32)(unsafe.Add(a, _consts[78]))
	D = bg + C*12
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(D)+2)))
	if bh&8 == bf {
		ad = C
		goto am
	}
	bi = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ad = bi
am:
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	bk = base.I32_rem_u_s(c-ad<<13, bj)
	if bk == 0 {
		goto g
	}
	goto a
l:
	aw = 67
	goto m
}
func Fn1855(m *base.Module, l0 int32, l1 float64) {
	a := m.M
	var ar, g, as, H, I, h, at, au, av, r, aw, ax, s, ay, az, aA int32
	var J, K, i, aB, aC, aD, t, aE, L, aF, N, O, j, aG, aH, aI int32
	var u, aJ, aK, v, aL, d, P, Q, aM, b, e, aN, aO, aP, w, aQ int32
	var R, x, k, aR, aS, S, aT, aU, aV, aW, T, U, y, l, aX, aY int32
	var aZ, V, a0, c, f, a1, a2, a3, z, a4, W, A, n, a5, a6, X int32
	var a7, a8, a9, ba, o, bb, bc, Y int32
	var bd, be, bf, Z, B, bg, bh, aa, ab, C, ac, D, ad, ae, p, af int64
	var ag, ah, bi, bj, bk, ai, E, bl, bm, aj, ak, F, al, G, am, an int64
	var q, ao, ap, aq, bn int64
	_, _, _, _, _, _, _, _, _, _, _ = as, aw, aA, aF, aJ, aO, aT, aW, a2, a7, ba
	ar = m.G0
	g = ar - 32
	m.G0 = g
	if base.F64_eq(l1, l1) != 0 {
		goto h
	}
	as = 0
	H = 195
	I = int32(*(*uint16)(unsafe.Add(a, _consts[5])))
	h = *(*int32)(unsafe.Add(a, _consts[6]))
	at = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(at) <= uint32(h) {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = h + I
	au = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(au+int32(uint32(h)>>4)))) = uint8(H)
	r = h
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(r)
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[1]))
	s = r + ax
	*(*int32)(unsafe.Add(a, uint32(s))) = 3
	ay = int32(*(*uint16)(unsafe.Add(a, _consts[176])))
	*(*uint16)(unsafe.Add(a, uint32(s)+4)) = uint16(ay)
	az = int32(*(*uint8)(unsafe.Add(a, _consts[177])))
	*(*uint8)(unsafe.Add(a, uint32(s)+6)) = uint8(az)
a:
	m.G0 = g + 32
	return
h:
	if base.F64_ne(l1, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto k
	}
	aA = 0
	J = 195
	K = int32(*(*uint16)(unsafe.Add(a, _consts[5])))
	i = *(*int32)(unsafe.Add(a, _consts[6]))
	aB = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(aB) <= uint32(i) {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = i + K
	aC = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(aC+int32(uint32(i)>>4)))) = uint8(J)
	t = i
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(t)
	aE = *(*int32)(unsafe.Add(a, _consts[1]))
	L = t + aE
	*(*int64)(unsafe.Add(a, uint32(L)+4)) = 8751735898823355977
	*(*int32)(unsafe.Add(a, uint32(L))) = 8
	goto a
i:
	av = Fn1760(m, I, H)
	a = m.M
	r = av
	goto j
k:
	if base.F64_ne(l1, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto n
	}
	aF = 0
	N = 195
	O = int32(*(*uint16)(unsafe.Add(a, _consts[5])))
	j = *(*int32)(unsafe.Add(a, _consts[6]))
	aG = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(aG) <= uint32(j) {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = j + O
	aH = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(aH+int32(uint32(j)>>4)))) = uint8(N)
	u = j
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(u)
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[1]))
	v = u + aK
	*(*int32)(unsafe.Add(a, uint32(v))) = 9
	bd = *(*int64)(unsafe.Add(a, _consts[178]))
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = bd
	aL = int32(*(*uint8)(unsafe.Add(a, _consts[179])))
	*(*uint8)(unsafe.Add(a, uint32(v)+12)) = uint8(aL)
	goto a
l:
	aD = Fn1760(m, K, J)
	a = m.M
	t = aD
	goto m
n:
	d = Fn1854(m, g, l1)
	a = m.M
	P = d + 4
	if uint32(P) < 8193 {
		goto q
	}
	Q = 195
	aM = m.G0
	b = aM - 32
	m.G0 = b
	e = P
c:
	aN = *(*int32)(unsafe.Add(a, _consts[22]))
	if aN != 0 {
		goto r
	}
	Fn1762(m)
	a = m.M
	goto c
o:
	aI = Fn1760(m, O, N)
	a = m.M
	u = aI
	goto p
b:
	bb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[1]))
	Y = bc + o
	*(*int32)(unsafe.Add(a, uint32(Y))) = d
	if d == bb {
		goto s
	}
	base.MemoryCopy(m, Y+4, g, d)
s:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(o)
	goto a
q:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d+11)>>3))+uint32(_consts[84]))))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(T<<1)+uint32(_consts[5]))))
	y = T * 12
	l = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[6])))
	aX = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[7])))
	if uint32(aX) <= uint32(l) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[6]))) = l + U
	aY = *(*int32)(unsafe.Add(a, _consts[8]))
	aZ = 195
	*(*uint8)(unsafe.Add(a, uint32(aY+int32(uint32(l)>>4)))) = uint8(aZ)
	o = l
	goto b
u:
	o = S
	goto b
v:
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = aU
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	bi = *(*int64)(unsafe.Add(a, _consts[130]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = int64(uint64(bi) >> 20)
	aV = *(*int32)(unsafe.Add(a, _consts[131]))
	aW = Fn1732(m, aV, 33561946, b)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = b + 32
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[6]))) = k + R
	aS = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(aS+int32(uint32(k)>>4)))) = uint8(Q)
	S = k
	goto d
r:
	aO = 0
	be = *(*int64)(unsafe.Add(a, _consts[132]))
	bf = *(*int64)(unsafe.Add(a, _consts[133]))
	Z = be + bf
	B = int64(*(*uint32)(unsafe.Add(a, _consts[134])))
	bg = *(*int64)(unsafe.Add(a, _consts[135]))
	if bg < 51 {
		D = B
		goto x
	}
	bh = *(*int64)(unsafe.Add(a, _consts[136]))
	aa = bh << 1
	ab = 134217728
	if aa < ab {
		goto y
	}
	C = ab
z:
	if B < C {
		goto A
	}
	ac = B
B:
	D = ac
x:
	ad = 134217728
	ae = int64(*(*uint32)(unsafe.Add(a, _consts[129])))
	if uint64(ae) < uint64(ad) {
		goto C
	}
	p = 0
D:
	af = 1048576
	if uint64(af) < uint64(p) {
		goto E
	}
	ag = af
F:
	if uint64(p) < uint64(D) {
		goto G
	}
	ah = D
H:
	if Z < ah {
		goto I
	}
	*(*int64)(unsafe.Add(a, _consts[132])) = 0
	Fn1781(m, Z)
	a = m.M
I:
	if uint32(e) < 8193 {
		goto J
	}
	aP = Fn1782(m, e, Q)
	a = m.M
	S = aP
	goto d
y:
	C = aa
	goto z
A:
	ac = C
	goto B
C:
	p = int64(uint64(ad-ae) >> 2)
	goto D
E:
	ag = p
	goto F
G:
	ah = ag
	goto H
J:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e+7)>>3))+uint32(_consts[84]))))
	aQ = Fn1780(m, w)
	a = m.M
	if aQ == 0 {
		goto v
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[5]))))
	x = w * 12
	k = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[6])))
	aR = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[7])))
	if uint32(aR) <= uint32(k) {
		e = R
		goto c
	}
	goto w
t:
	V = 195
	a0 = m.G0
	c = a0 - 32
	m.G0 = c
	f = U
e:
	a1 = *(*int32)(unsafe.Add(a, _consts[22]))
	if a1 != 0 {
		goto K
	}
	Fn1762(m)
	a = m.M
	goto e
L:
	o = X
	goto b
M:
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = a8
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	bn = *(*int64)(unsafe.Add(a, _consts[130]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(bn) >> 20)
	a9 = *(*int32)(unsafe.Add(a, _consts[131]))
	ba = Fn1732(m, a9, 33561946, c)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = c + 32
	goto L
g:
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[6]))) = n + W
	a6 = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(a6+int32(uint32(n)>>4)))) = uint8(V)
	X = n
	goto f
K:
	a2 = 0
	bj = *(*int64)(unsafe.Add(a, _consts[132]))
	bk = *(*int64)(unsafe.Add(a, _consts[133]))
	ai = bj + bk
	E = int64(*(*uint32)(unsafe.Add(a, _consts[134])))
	bl = *(*int64)(unsafe.Add(a, _consts[135]))
	if bl < 51 {
		G = E
		goto N
	}
	bm = *(*int64)(unsafe.Add(a, _consts[136]))
	aj = bm << 1
	ak = 134217728
	if aj < ak {
		goto O
	}
	F = ak
P:
	if E < F {
		goto Q
	}
	al = E
R:
	G = al
N:
	am = 134217728
	an = int64(*(*uint32)(unsafe.Add(a, _consts[129])))
	if uint64(an) < uint64(am) {
		goto S
	}
	q = 0
T:
	ao = 1048576
	if uint64(ao) < uint64(q) {
		goto U
	}
	ap = ao
V:
	if uint64(q) < uint64(G) {
		goto W
	}
	aq = G
X:
	if ai < aq {
		goto Y
	}
	*(*int64)(unsafe.Add(a, _consts[132])) = 0
	Fn1781(m, ai)
	a = m.M
Y:
	if uint32(f) < 8193 {
		goto Z
	}
	a3 = Fn1782(m, f, V)
	a = m.M
	X = a3
	goto f
O:
	F = aj
	goto P
Q:
	al = F
	goto R
S:
	q = int64(uint64(am-an) >> 2)
	goto T
U:
	ap = q
	goto V
W:
	aq = ap
	goto X
Z:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+7)>>3))+uint32(_consts[84]))))
	a4 = Fn1780(m, z)
	a = m.M
	if a4 == 0 {
		goto M
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[5]))))
	A = z * 12
	n = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[6])))
	a5 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[7])))
	if uint32(a5) <= uint32(n) {
		f = W
		goto e
	}
	goto g
	goto g
}
func Fn1861(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, z int64
	var d, e, f, k, A, i, l, B, j, R, h, C, D, n, o, E int32
	var S, T, F, G, H, p, q, r, s, t, I, U, V, u, W, X int32
	var v, J, K, L, N, w, x, O, P, Q, b int32
	var Y, Z, aa, ab, ac, ad, ae, c, af, ag, ah, g float64
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	d = base.I32_wrap_i64(y)
	z = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	e = base.I32_wrap_i64(z)
	if e|128 != 195 {
		goto e
	}
	if d|128 == 195 {
		goto f
	}
	return 3
e:
	w = 3
	if uint32(e) < uint32(w) {
		goto g
	}
	if e != 7 {
		b = w
		goto a
	}
	aa = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I32_trunc_sat_f64_u(aa) != 0 {
		b = w
		goto a
	}
g:
	x = 3
	if uint32(d) < uint32(x) {
		goto h
	}
	if d != 7 {
		b = x
		goto a
	}
	ab = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(ab) != 0 {
		b = x
		goto a
	}
h:
	if z != 1 {
		goto i
	}
	ac = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = ac
b:
	if y != 1 {
		goto j
	}
	af = *(*float64)(unsafe.Add(a, uint32(l1)))
	g = af
d:
	P = 2
	if base.F64_ne(c, c) != 0 {
		b = P
		goto a
	}
	if base.F64_ne(g, g) != 0 {
		b = P
		goto a
	}
	if base.F64_lt(c, g) != 0 {
		goto k
	}
	Q = base.F64_gt(c, g)
l:
	b = Q
a:
	return b
f:
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	Y = *(*float64)(unsafe.Add(a, uint32(l0)))
	k = base.I32_trunc_sat_f64_u(Y)
	A = f + k
	i = *(*int32)(unsafe.Add(a, uint32(A)))
	Z = *(*float64)(unsafe.Add(a, uint32(l1)))
	l = base.I32_trunc_sat_f64_u(Z)
	B = f + l
	j = *(*int32)(unsafe.Add(a, uint32(B)))
	R = base.B2i32(uint32(i) < uint32(j))
	if uint32(i) < uint32(j) {
		goto m
	}
	h = j
n:
	if e != 195 {
		goto o
	}
	if d == 195 {
		goto p
	}
o:
	if h == 0 {
		goto c
	}
	C = 4
	q = k
	r = l
	s = l + C
	t = k + C
	I = h
q:
	if e != 67 {
		goto r
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(f+q+4))))
	u = U
s:
	if d != 67 {
		goto t
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(f+r+4))))
	v = W
u:
	if u != v {
		goto v
	}
	J = 2
	K = 1
	L = I + -1
	if L == 0 {
		goto c
	}
	q = q + J
	r = r + J
	s = s + K
	t = t + K
	I = L
	goto q
m:
	h = i
	goto n
c:
	return base.B2i32(uint32(j) < uint32(i)) - R
p:
	D = 4
	if h == 0 {
		goto w
	}
	n = A + D
	o = B + D
	E = h
x:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	F = S - T
	if F != 0 {
		p = F
		goto y
	}
	G = 1
	H = E + -1
	if H != 0 {
		n = n + G
		o = o + G
		E = H
		goto x
	}
w:
	p = 0
y:
	if p == 0 {
		goto c
	}
	return p>>31 | 1
v:
	if uint32(u) < uint32(v) {
		goto z
	}
	N = 1
A:
	return N
r:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(f+t))))
	u = V
	goto s
t:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(f+s))))
	v = X
	goto u
z:
	N = -1
	goto A
i:
	switch e + -2 {
	case 0:
		goto B
	default:
	case 5:
		goto C
	}
D:
	c = math.Float64frombits(uint64(0x7ff8000000000000))
	goto b
C:
	ae = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I32_trunc_sat_f64_u(ae) != 0 {
		goto D
	}
	c = float64(0)
	goto b
B:
	ad = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ad))
	goto b
j:
	O = 2
	switch d + -2 {
	case 0:
		goto E
	default:
		b = O
		goto a
	case 5:
	}
	ah = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(ah) != 0 {
		b = O
		goto a
	}
	g = float64(0)
	goto d
E:
	ag = *(*float64)(unsafe.Add(a, uint32(l1)))
	g = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ag))
	goto d
k:
	Q = -1
	goto l
}
func Fn1871(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, i, c, b, j, y, k, l, z, n, o, A, B, C, p, D int32
	var E, d, F, G, H, e, I, J, q, K, L, N, O, P, Q, r int32
	var s, R, t, u, S, T, U, v, w, V, f, W, X, Y, g, Z int32
	var aa, x, ab, ac, ad int32
	var ae, af, ag, ah int64
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	i = h + l0
	if l2 != 0 {
		goto e
	}
	c = 12
f:
	b = *(*int32)(unsafe.Add(a, uint32(i+c)))
	if b != 0 {
		goto g
	}
	if l2 != 0 {
		goto h
	}
	j = 8
i:
	*(*int32)(unsafe.Add(a, uint32(i+j))) = l1
b:
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(P+l0+c))) = l1
	if l0 == O {
		goto a
	}
	Q = 0
	r = *(*int32)(unsafe.Add(a, _consts[22]))
	if r == Q {
		goto a
	}
	s = int32(uint32(l0) >> 4)
	if uint32(l0) < uint32(r) {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, _consts[24]))
	t = int32(uint32(l0) >> 5)
	u = R + t&134217472 + t&224
	ag = *(*int64)(unsafe.Add(a, uint32(u)))
	ah = *(*int64)(unsafe.Add(a, uint32(u)+16))
	if ag&(int64(1)<<(uint(base.I64_extend_i32_u(s))%64))&(ah^-1) == 0 {
		goto k
	}
j:
	S = *(*int32)(unsafe.Add(a, _consts[23]))
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(S+int32(uint32(l0)>>9)))) = uint8(T)
k:
	U = *(*int32)(unsafe.Add(a, _consts[8]))
	v = U + s
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if w == 32 {
		goto a
	}
	if w == 246 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, _consts[77]))
	f = int32(uint32(l0) >> 13)
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V+f))))
	switch W + -1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
a:
	return
g:
	*(*int32)(unsafe.Add(a, uint32(h+b)+24)) = l1
	y = 0
	k = *(*int32)(unsafe.Add(a, _consts[22]))
	if k == y {
		goto b
	}
	l = int32(uint32(b) >> 4)
	if uint32(b) < uint32(k) {
		goto n
	}
	z = *(*int32)(unsafe.Add(a, _consts[24]))
	n = int32(uint32(b) >> 5)
	o = z + n&134217472 + n&224
	ae = *(*int64)(unsafe.Add(a, uint32(o)))
	af = *(*int64)(unsafe.Add(a, uint32(o)+16))
	if ae&(int64(1)<<(uint(base.I64_extend_i32_u(l))%64))&(af^-1) == 0 {
		goto o
	}
n:
	A = *(*int32)(unsafe.Add(a, _consts[23]))
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(A+int32(uint32(b)>>9)))) = uint8(B)
o:
	C = *(*int32)(unsafe.Add(a, _consts[8]))
	p = C + l
	D = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	switch D + -246 {
	case 0, 2:
		goto b
	default:
	}
	E = *(*int32)(unsafe.Add(a, _consts[77]))
	d = int32(uint32(b) >> 13)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E+d))))
	switch F + -1 {
	case 0:
		goto p
	case 1:
		goto q
	default:
		goto b
	}
e:
	c = 20
	goto f
h:
	j = 16
	goto i
c:
	N = 248
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(N)
	goto b
q:
	if b&8191 != 0 {
		goto b
	}
	goto c
p:
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[78]))
	e = H + d*12
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if I&8 == G {
		q = d
		goto r
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	q = J
r:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	L = base.I32_rem_u_s(b-q<<13, K)
	if L == 0 {
		goto c
	}
	goto b
d:
	ad = 32
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(ad)
	goto a
m:
	if l0&8191 != 0 {
		goto a
	}
	goto d
l:
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[78]))
	g = Y + f*12
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if Z&8 == X {
		x = f
		goto s
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)+8))
	x = aa
s:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	ac = base.I32_rem_u_s(l0-x<<13, ab)
	if ac == 0 {
		goto d
	}
	goto a
	goto a
}
func Fn1877(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, i, b, j, c, k, d, e, l, n, o, p int32
	var q, r, s, t, u, v int64
	_ = o
	f = 0
	g = m.G0
	m.G0 = g - 16
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 1
	h = *(*int32)(unsafe.Add(a, _consts[180]))
	*(*int32)(unsafe.Add(a, _consts[180])) = l0
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = h
	q = *(*int64)(unsafe.Add(a, _consts[181]))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = q
	r = *(*int64)(unsafe.Add(a, _consts[182]))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = r
	i = *(*int32)(unsafe.Add(a, _consts[183]))
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = i
	b = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if b == f {
		goto a
	}
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[22]))
	if c == j {
		goto a
	}
	if uint32(b) < uint32(c) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[24]))
	d = int32(uint32(b) >> 5)
	e = k + d&134217472 + d&224
	s = *(*int64)(unsafe.Add(a, uint32(e)))
	t = *(*int64)(unsafe.Add(a, uint32(e)+16))
	if s&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(b)>>4)))%64))&(t^-1) == 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[23]))
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(l+int32(uint32(b)>>9)))) = uint8(n)
a:
	o = 0
	u = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	*(*int64)(unsafe.Add(a, _consts[182])) = u
	v = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	*(*int64)(unsafe.Add(a, _consts[181])) = v
	p = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, _consts[183])) = p
	Fn1761(m, 33561622)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1886(m *base.Module, l0 int32) int32 {
	a := m.M
	var H, l, I, n, J, K, L, g, N, O, o, P, Q, R, S, p int32
	var T, U, V, W, X, h, d, Y, q, r, e, Z, aa, ab, i, ac int32
	var j, s, t, ad, ae, af, f, ag, ah, ai, c, u, aj, ak, al, am int32
	var an, v, w, ao, ap, aq, x, y, ar, as, at, z, A, au, av, aw int32
	var ax, ay, B, az int32
	var b float64
	var C, D, E, F, G, k int64
	_, _, _, _, _, _ = I, L, O, Y, ad, aw
	H = 0
	l = *(*int32)(unsafe.Add(a, _consts[184]))
	if l == H {
		goto d
	}
	I = 0
	n = l + -1
	*(*int32)(unsafe.Add(a, _consts[184])) = n
	J = *(*int32)(unsafe.Add(a, _consts[189]))
	K = *(*int32)(unsafe.Add(a, uint32(J+n<<2)))
	d = K
e:
	b = *(*float64)(unsafe.Add(a, uint32(l0)))
	C = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	D = C + -1
	if 3 < uint64(D) {
		goto a
	}
	switch base.I32_wrap_i64(D) {
	default:
	case 1, 2:
		goto a
	case 3:
		goto f
	}
	E = base.I64_reinterpret_f64(b)
	if 18444492273895866367 < uint64(E) {
		goto g
	}
	F = E
h:
	k = F
b:
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[187]))
	*(*int64)(unsafe.Add(a, uint32(ae+d<<3))) = k
	af = *(*int32)(unsafe.Add(a, _consts[188]))
	f = *(*int32)(unsafe.Add(a, _consts[190]))
	*(*int32)(unsafe.Add(a, uint32(af+d<<2))) = f
	if f < 1 {
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, _consts[53]))
	if uint32(f) < uint32(ag) {
		goto j
	}
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[56]))
	c = f<<1 + 1024
	u = 3
	aj = Fn386(m, ai, c<<(uint(u)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[56])) = aj
	ak = *(*int32)(unsafe.Add(a, _consts[191]))
	al = Fn386(m, ak, c)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[191])) = al
	am = *(*int32)(unsafe.Add(a, _consts[192]))
	an = Fn386(m, am, c<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[192])) = an
	v = *(*int32)(unsafe.Add(a, _consts[53]))
	w = (c - v) << (uint(u) % 32)
	if w == ah {
		goto k
	}
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[56]))
	base.MemoryFill(m, ap+v<<3, ao, w)
k:
	aq = 0
	x = *(*int32)(unsafe.Add(a, _consts[53]))
	y = c - x
	if y == aq {
		goto l
	}
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[191]))
	base.MemoryFill(m, as+x, ar, y)
l:
	at = 0
	z = *(*int32)(unsafe.Add(a, _consts[53]))
	A = (c - z) << 2
	if A == at {
		goto m
	}
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[192]))
	base.MemoryFill(m, av+z<<2, au, A)
m:
	*(*int32)(unsafe.Add(a, _consts[53])) = c
j:
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[192]))
	ay = *(*int32)(unsafe.Add(a, _consts[190]))
	B = ax + ay<<2
	az = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = az + 1
i:
	return d
d:
	L = 0
	g = *(*int32)(unsafe.Add(a, _consts[185]))
	N = *(*int32)(unsafe.Add(a, _consts[186]))
	if g != N {
		h = g
		goto n
	}
	O = 0
	o = g<<1 + 256
	*(*int32)(unsafe.Add(a, _consts[186])) = o
	P = *(*int32)(unsafe.Add(a, _consts[187]))
	Q = Fn386(m, P, o<<3)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[187])) = Q
	R = *(*int32)(unsafe.Add(a, _consts[188]))
	S = *(*int32)(unsafe.Add(a, _consts[186]))
	p = 2
	T = Fn386(m, R, S<<(uint(p)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[188])) = T
	U = *(*int32)(unsafe.Add(a, _consts[189]))
	V = *(*int32)(unsafe.Add(a, _consts[186]))
	W = Fn386(m, U, V<<(uint(p)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[189])) = W
	X = *(*int32)(unsafe.Add(a, _consts[185]))
	h = X
n:
	*(*int32)(unsafe.Add(a, _consts[185])) = h + 1
	d = h
	goto e
a:
	k = C<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(b)) | -2251799813685248
	goto b
f:
	if base.F64_ge(b, float64(0)) == 0 {
		goto o
	}
	if base.F64_lt(b, float64(4.294967296e+09)) != 0 {
		goto a
	}
o:
	if base.F64_ge(b, float64(2.251799813685248e+15)) == 0 {
		goto c
	}
	if base.F64_lt(b, float64(2.251804108652544e+15)) == 0 {
		goto c
	}
	t = base.I32_trunc_sat_f64_u(base.F64_add(b, float64(-2.251799813685248e+15)))
p:
	k = base.I64_extend_i32_u(t) | -2212217395085312
	goto b
g:
	F = 9221120237041090560
	goto h
c:
	Y = 0
	q = 4
	r = int32(*(*uint16)(unsafe.Add(a, _consts[5])))
	e = *(*int32)(unsafe.Add(a, _consts[6]))
	Z = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(Z) <= uint32(e) {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = e + r
	aa = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(aa+int32(uint32(e)>>4)))) = uint8(q)
	i = e
r:
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	j = i + ac
	G = base.I64_trunc_sat_f64_u(base.F64_abs(b))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(j))) = base.F64_lt(b, float64(0))
	if uint64(G) < 4294967296 {
		goto s
	}
	s = 2
t:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = s
	t = i
	goto p
q:
	ab = Fn1760(m, r, q)
	a = m.M
	i = ab
	goto r
s:
	s = 1
	goto t
}
func Fn1888(m *base.Module, l0 int32) {
	a := m.M
	var E, l, F, n, G, H, c, I, J, o, e, K, L, N, O, P int32
	var f, g, Q, p, q, d, R, S, T, h, U, i, r, s, V, W int32
	var t, j, X, Y, u, v, Z, w, x, y, aa, ab int32
	var b float64
	var z, A, B, C, D, k int64
	_, _, _, _, _, _, _ = F, I, L, Q, V, Y, aa
	E = 0
	l = *(*int32)(unsafe.Add(a, _consts[193]))
	if l == E {
		goto d
	}
	F = 0
	n = l + -1
	*(*int32)(unsafe.Add(a, _consts[193])) = n
	G = *(*int32)(unsafe.Add(a, _consts[196]))
	H = *(*int32)(unsafe.Add(a, uint32(G+n<<2)))
	g = H
e:
	b = *(*float64)(unsafe.Add(a, uint32(l0)))
	z = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	A = z + -1
	if 3 < uint64(A) {
		goto a
	}
	switch base.I32_wrap_i64(A) {
	default:
	case 1, 2:
		goto a
	case 3:
		goto f
	}
	B = base.I64_reinterpret_f64(b)
	if 18444492273895866367 < uint64(B) {
		goto g
	}
	C = B
h:
	k = C
b:
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[195]))
	*(*int64)(unsafe.Add(a, uint32(W+g<<3))) = k
	t = *(*int32)(unsafe.Add(a, _consts[197]))
	j = *(*int32)(unsafe.Add(a, _consts[198]))
	X = *(*int32)(unsafe.Add(a, _consts[199]))
	if j != X {
		w = t
		x = j
		goto i
	}
	Y = 0
	u = j<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[199])) = u
	v = Fn386(m, t, u<<4)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[197])) = v
	Z = *(*int32)(unsafe.Add(a, _consts[198]))
	w = v
	x = Z
i:
	y = w + x<<4
	*(*int64)(unsafe.Add(a, uint32(y))) = 15
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[198]))
	*(*int32)(unsafe.Add(a, _consts[198])) = ab + 1
	*(*float64)(unsafe.Add(a, uint32(y)+8)) = base.F64_convert_i32_u(g)
	return
d:
	c = *(*int32)(unsafe.Add(a, _consts[194]))
	if c&(c+-1) != 0 {
		f = c
		goto j
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[195]))
	o = 1
	if c != 0 {
		goto k
	}
	e = o
l:
	K = Fn386(m, J, e<<3)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[195])) = K
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[196]))
	O = Fn386(m, N, e<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[196])) = O
	P = *(*int32)(unsafe.Add(a, _consts[194]))
	f = P
j:
	*(*int32)(unsafe.Add(a, _consts[194])) = f + 1
	g = f
	goto e
k:
	e = c << (uint(o) % 32)
	goto l
a:
	k = z<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(b)) | -2251799813685248
	goto b
f:
	if base.F64_ge(b, float64(0)) == 0 {
		goto m
	}
	if base.F64_lt(b, float64(4.294967296e+09)) != 0 {
		goto a
	}
m:
	if base.F64_ge(b, float64(2.251799813685248e+15)) == 0 {
		goto c
	}
	if base.F64_lt(b, float64(2.251804108652544e+15)) == 0 {
		goto c
	}
	s = base.I32_trunc_sat_f64_u(base.F64_add(b, float64(-2.251799813685248e+15)))
n:
	k = base.I64_extend_i32_u(s) | -2212217395085312
	goto b
g:
	C = 9221120237041090560
	goto h
c:
	Q = 0
	p = 4
	q = int32(*(*uint16)(unsafe.Add(a, _consts[5])))
	d = *(*int32)(unsafe.Add(a, _consts[6]))
	R = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(R) <= uint32(d) {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = d + q
	S = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(S+int32(uint32(d)>>4)))) = uint8(p)
	h = d
p:
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	i = h + U
	D = base.I64_trunc_sat_f64_u(base.F64_abs(b))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(i))) = base.F64_lt(b, float64(0))
	if uint64(D) < 4294967296 {
		goto q
	}
	r = 2
r:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = r
	s = h
	goto n
o:
	T = Fn1760(m, q, p)
	a = m.M
	h = T
	goto p
q:
	r = 1
	goto r
}
func Fn1903(m *base.Module, l0 float64, l1 float64) float64 {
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
