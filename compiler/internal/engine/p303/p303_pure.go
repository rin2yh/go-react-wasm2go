package p303

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p302"
	"math"
	"unsafe"
)

func Fn35(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var C, b, D, E, o, d, e, F, f, h, G, p, q, r, H, i int32
	var I, J, K, s, L, N, O int32
	var P, Q, j, R, k, c, l, g, t, u, S, T, v float64
	var U, V, W, X, n, w, x, Y, Z, aa, ab, ac, ad, ae, af, y int64
	var z, A, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int64
	var B int64
	C = m.G0
	b = C - 2208
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(D-(b+144)) < 131073 {
		goto d
	}
	Fn8678(m, b+144)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	o = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	P = *(*float64)(unsafe.Add(a, uint32(l2)))
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if U == 7 {
		goto i
	}
	e = o
j:
	if e == 0 {
		f = o
		goto k
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = F
k:
	if f == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[2])))
	if int32(uint32(h)>>16) != f {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	p = d + G
	q = h & 65535
	r = q << 3
	V = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = V
	Q = *(*float64)(unsafe.Add(a, uint32(p+r+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = Q
l:
	n = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	w = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	j = *(*float64)(unsafe.Add(a, uint32(b)+128))
	x = n & 4294967295
	if x != 7 {
		goto m
	}
	if base.I32_trunc_sat_f64_u(j) == 0 {
		t = j
		u = float64(0)
		goto f
	}
m:
	R = *(*float64)(unsafe.Add(a, uint32(l3)))
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	i = base.B2i32(x == 7)
	k = j
	c = float64(0)
g:
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = 1
	if Y != 1 {
		goto n
	}
	if base.F64_lt(c, R) != 0 {
		goto h
	}
o:
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ah != 1 {
		goto b
	}
	T = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_ne(c, T) != 0 {
		goto b
	}
	if i&1 == 0 {
		goto p
	}
	v = k
q:
	if base.I32_trunc_sat_f64_u(v) == 0 {
		goto b
	}
p:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aj
	Fn10157(m, b+2192, b+32, 3152, 4357968)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = al
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if N == 0 {
		goto r
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap
	Fn10004(m, l0, b+16, b)
	a = m.M
c:
	m.G0 = b + 2208
	return
a:
	return
i:
	e = base.I32_trunc_sat_f64_u(P)
	goto j
e:
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = X
	Fn9162(m, b+2192, b+96, 151160, 4357824)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto l
b:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if O == 0 {
		goto s
	}
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = at
	goto c
f:
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ag != 1 {
		goto b
	}
	S = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_ne(u, S) != 0 {
		goto b
	}
	v = t
	goto q
t:
	t = g
	u = l
	goto f
h:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	Fn10157(m, b+112, b+48, 487968, 4357896)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = af
	y = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	l = base.F64_add(c, float64(1))
	z = y & 4294967295
	A = 7
	s = base.B2i32(z == A)
	g = *(*float64)(unsafe.Add(a, uint32(b)+128))
	if z != A {
		i = s
		k = g
		c = l
		goto g
	}
	if base.I32_trunc_sat_f64_u(g) != 0 {
		i = s
		k = g
		c = l
		goto g
	}
	goto t
n:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ac
	I = Fn10149(m, b+80, b+64)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != -1 {
		goto o
	}
	goto h
r:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ar
	goto c
s:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	goto c
}
func Fn272(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var D, b, E, F, G, H, l, c, d, I, e, i, J, n, o, p int32
	var q, K, f, r, L, g, j, N, s, t, u, O, P, Q, R int32
	var v, w, S, T, h, x, y, U, V, z, W, X, Y, Z, aa, ab int64
	var ac, ad, ae, af int64
	var A, B, k, ag, C float64
	D = m.G0
	b = D - 2224
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(E-(b+144)) < 131073 {
		goto b
	}
	Fn8678(m, b+144)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(w+-1) {
		goto i
	}
	A = *(*float64)(unsafe.Add(a, uint32(l1)))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) == 1 {
		goto c
	}
d:
	Fn10017(m, 42, 440520)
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
c:
	k = *(*float64)(unsafe.Add(a, uint32(l2)))
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Fn9120(m, b+128, 2)
	a = m.M
	x = 7
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	U = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = V
	Fn9306(m, b+2208, b+80, b+64)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if base.I32_wrap_i64(h) == 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = k
	l = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	if h == 7 {
		goto k
	}
	d = l
l:
	if d == 0 {
		e = l
		goto m
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = I
m:
	if e == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[3])))
	if int32(uint32(i)>>16) != e {
		goto e
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+136))
	J = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	n = c + J
	o = i & 65535
	p = 3
	q = o << (uint(p) % 32)
	ag = *(*float64)(unsafe.Add(a, uint32(b)+128))
	*(*float64)(unsafe.Add(a, uint32(n+q+i&65528)+8)) = ag
	*(*uint8)(unsafe.Add(a, uint32(n+o+q&524224))) = uint8(z)
	if uint32(base.I32_wrap_i64(z)) < uint32(p) {
		goto f
	}
	Fn10056(m, d)
	a = m.M
f:
	f = 0
	r = Fn10106(m, f, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+r))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 72
	C = base.F64_convert_i32_u(r)
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = k
	if d == f {
		g = f
		goto n
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	g = L
n:
	if g == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[4])))
	if int32(uint32(j)>>16) != g {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	s = c + N
	t = j & 65535
	u = t << 3
	*(*float64)(unsafe.Add(a, uint32(s+u+j&65528)+8)) = C
	O = 72
	*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))) = uint8(O)
	Fn10056(m, d)
	a = m.M
h:
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = af
	m.G0 = b + 2224
	return
i:
	if w == 0 {
		goto d
	}
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = T
	G = Fn10003(m, b+96)
	a = m.M
	if G == 0 {
		goto d
	}
	goto c
j:
	Fn10017(m, 42, 96824)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	d = base.I32_trunc_sat_f64_u(k)
	goto l
e:
	W = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	Fn9166(m, b+2208, b+48, 439816, b+32, 3769512, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto f
g:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	Fn9166(m, b+2208, b+16, 128576, b, 3769584, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn313(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var w, b, x, y, z, A, i, d, e, B, f, g, C, j, k, l int32
	var D, E, n, F, G, H, h, I int32
	var c, o, p, J, K, q, L, N, O, P, Q, R, S, T, r, U int64
	var V, W, s, t, X, Y, Z, aa, ab, ac, ad, ae, af, ag int64
	var u, v, ah, ai, aj float64
	w = m.G0
	b = w - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(x-(b+320)) < 131073 {
		goto b
	}
	Fn8678(m, b+320)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	o = 4624070917402656768
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = o
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = p
	Fn9906(m, b+256, b+176, b+160)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if 1 < uint64(q+-1) {
		goto g
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+256))
	v = float64(0)
	if base.F64_gt(u, v)|base.F64_lt(u, v) == 1 {
		goto c
	}
d:
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	n = E + l1
	aj = *(*float64)(unsafe.Add(a, uint32(n)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = aj
	r = int64(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
	U = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	Fn10157(m, b+288, b+112, 376, 3216264)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = W
	Fn8763(m, b+208, b+96)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = s
	t = 4688569643877531648
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	X = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aa
	Fn9218(m, b+272, b+80, b+64, b+48)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = b + 272
h:
	ab = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		m.G0 = b + 2368
		return
	}
a:
	return
c:
	i = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	ah = *(*float64)(unsafe.Add(a, uint32(l2)))
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if O == 7 {
		goto i
	}
	e = i
j:
	if e == 0 {
		f = i
		goto k
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = B
k:
	if f == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[5])))
	if int32(uint32(g)>>16) != f {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	j = d + C
	k = g & 65535
	l = k << 3
	P = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = P
	ai = *(*float64)(unsafe.Add(a, uint32(j+l+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = ai
f:
	S = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = T
	h = b + 304
	goto h
g:
	if q == 0 {
		goto d
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = N
	A = Fn10003(m, b+144)
	a = m.M
	if A == 0 {
		goto d
	}
	goto c
i:
	e = base.I32_trunc_sat_f64_u(ah)
	goto j
e:
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = R
	Fn9162(m, b+224, b+128, 269176, 3216192)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn897(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var v, b, w, x, y, z, A, B, h, k, e, f, C, g, i, D int32
	var l, n, o, E, F, G int32
	var c, H, I, p, J, K, L, N, q, O, P, Q, R, S, T, U int64
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af int64
	var j, r, s, t, d, u, ag, ah float64
	v = m.G0
	b = v - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(w-(b+208)) < 131073 {
		goto c
	}
	Fn8678(m, b+208)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = I
	Fn10157(m, b+192, b+128, 130528, 3428880)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(p+-1) {
		goto h
	}
	j = float64(0)
	r = *(*float64)(unsafe.Add(a, uint32(b)+192))
	if base.F64_gt(r, j)|base.F64_lt(r, j) != 1 {
		goto b
	}
	d = j
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	u = float64(0)
	if base.F64_gt(d, u)|base.F64_lt(d, u) != 1 {
		goto i
	}
	k = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	ag = *(*float64)(unsafe.Add(a, uint32(l1)))
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if Q == 7 {
		goto j
	}
	f = k
k:
	if f == 0 {
		g = k
		goto l
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(e+f)+6)))
	g = C
l:
	if g == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(e+g<<2&28)+uint32(_consts[6])))
	if int32(uint32(i)>>16) != g {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(e+f)+12))
	l = e + D
	n = i & 65535
	o = n << 3
	R = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = R
	ah = *(*float64)(unsafe.Add(a, uint32(l+o+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = ah
f:
	U = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	Fn10157(m, b+160, b+48, 130592, 3429096)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	ac = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	Fn9870(m, b+144, b+32, b+16, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = af
i:
	m.G0 = b + 2256
	return
a:
	return
b:
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	Fn10157(m, l0, b+96, 124360, 3428952)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 1 < uint64(q+-1) {
		goto m
	}
	s = *(*float64)(unsafe.Add(a, uint32(l0)))
	t = float64(0)
	h = base.F64_gt(s, t) | base.F64_lt(s, t) ^ 1
g:
	d = base.F64_convert_i32_u(h)
	goto d
h:
	if p == 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	z = Fn10003(m, b+112)
	a = m.M
	if z != 0 {
		d = float64(0)
		goto d
	}
	goto b
m:
	if base.B2i32(q == 0) != 0 {
		h = 1
		goto g
	}
	O = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = P
	B = Fn10003(m, b+80)
	a = m.M
	h = base.B2i32(B == 0)
	goto g
j:
	f = base.I32_trunc_sat_f64_u(ag)
	goto k
e:
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	Fn9162(m, b+144, b+64, 245048, 3429024)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn901(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, b, x, y, k, c, e, z, f, i, A, l, n, o, B, p int32
	var g, C, h, j, D, q, r, s, E, F, G, H int32
	var d, I, J, K, L, N, O, P, Q, R, S, t, T, u, U, V int64
	var v, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int64
	var ai, aj, ak, al, am float64
	w = m.G0
	b = w - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(x-(b+240)) < 131073 {
		goto b
	}
	Fn8678(m, b+240)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	ai = *(*float64)(unsafe.Add(a, uint32(l2)))
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if I == 7 {
		goto e
	}
	e = k
f:
	if e == 0 {
		f = k
		goto g
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = z
g:
	if f == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[7])))
	if int32(uint32(i)>>16) != f {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	l = c + A
	n = i & 65535
	o = n << 3
	J = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = J
	aj = *(*float64)(unsafe.Add(a, uint32(l+o+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = aj
h:
	N = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = O
	p = 0
	ak = *(*float64)(unsafe.Add(a, uint32(l2)))
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if P == 7 {
		goto i
	}
	g = p
j:
	if g == 0 {
		h = p
		goto k
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = C
k:
	if h == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[8])))
	if int32(uint32(j)>>16) != h {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	q = c + D
	r = j & 65535
	s = r << 3
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Q
	al = *(*float64)(unsafe.Add(a, uint32(q+s+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = al
l:
	t = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	T = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = T
	if t != 1 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 1
	am = *(*float64)(unsafe.Add(a, uint32(b)+208))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_add(am, float64(1))
n:
	W = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	aa = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	Fn9870(m, b+176, b+64, b+48, b+32)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if H == 0 {
		goto o
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	Fn10004(m, l0, b+16, b)
	a = m.M
p:
	m.G0 = b + 2288
	return
a:
	return
e:
	e = base.I32_trunc_sat_f64_u(ai)
	goto f
c:
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = L
	Fn9162(m, b+160, b+128, 455704, 4163280)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto h
i:
	g = base.I32_trunc_sat_f64_u(ak)
	goto j
d:
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = S
	Fn9162(m, b+160, b+112, 130592, 4163352)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto l
m:
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = u
	U = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	v = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	Fn9558(m, b+192, b+96, b+80)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto n
o:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ah
	goto p
}
func Fn905(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, b, s, t, d, u, v, w, x, y, z, A, g, B, C, D int32
	var E int32
	var e, h, F, G, H, I, J, f, i, K, L, N, O, P, Q, R int64
	var S, j, k, l, c, n, o, p, T, U, V, W, X, Y int64
	var q, Z, aa float64
	r = m.G0
	b = r - 2464
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+416)) < 131073 {
		goto c
	}
	Fn8678(m, b+416)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d == 6 {
		goto b
	}
	if d == 67 {
		goto b
	}
	if d == 195 {
		goto b
	}
	if d != 33 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, _consts[9]))
	if u != 0 {
		q = float64(87864)
		goto f
	}
	v = Fn9372(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	q = base.F64_convert_i32_u(v)
f:
	h = 6
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = q
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	Fn9164(m, b+400, b+160, b+144)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
g:
	Z = *(*float64)(unsafe.Add(a, uint32(b)+400))
	if base.F64_ne(Z, float64(0)) != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	g = A + l1
	aa = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aa
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	K = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	Fn9870(m, b+384, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if O&4294967167 != 67 {
		goto h
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Q
d:
	j = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = k
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = 4692479369786949632
	Fn10143(m, b+352, 3, b+256)
	a = m.M
	n = 6
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	o = 7
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	p = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	T = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = U
	Fn9118(m, b+240, b+64, b+48, b+32, b+16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	Fn10015(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Y
	m.G0 = b + 2464
	return
e:
	I = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	y = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn9034(m, b+400, b+176, 9, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto g
h:
	R = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	Fn9072(m, b+304, b+80)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn965(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, b, x, y, h, d, i, z, A, e, B, k, C, D, E, F int32
	var G int32
	var f, H, I, g, l, J, K, L, N, n, O, P, Q, o, p, R int64
	var S, T, U, q, c, r, s, t, u, V, W int64
	var j, v, X, Y, Z float64
	w = m.G0
	b = w - 2432
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(x-(b+368)) < 131073 {
		goto c
	}
	Fn8678(m, b+368)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	d = h + l1
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	j = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = base.I64_extend_i32_u(i) & 255
	if 1 < uint32((i+-1)&255) {
		goto d
	}
	v = float64(0)
	if base.F64_gt(j, v)|base.F64_lt(j, v) != 1 {
		goto b
	}
e:
	q = 6
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = q
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	r = 7
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	s = 4694602595459661824
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = s
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	u = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	Fn9118(m, b+272, b+176, b+160, b+144, b+128)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = W
	Fn10015(m, b+112)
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
b:
	X = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = X
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = g
	l = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	J = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = J
	Fn9881(m, l0, b+96, b+80)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = L
	Fn9120(m, b+352, 2)
	a = m.M
	Y = *(*float64)(unsafe.Add(a, uint32(b)+352))
	e = h + base.I32_trunc_sat_f64_u(Y)
	N = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(N)
	Z = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = Z
	B = 1
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(B)
	k = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[11])))
	if k != 0 {
		goto f
	}
	C = Fn10115(m, 739840)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(C)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Q
	Fn9394(m, b+304, b+64, 2488848, b+48)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
g:
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = o
	p = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = p
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	T = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	Fn9304(m, b+304, b+32, b+16, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.G0 = b + 2432
	return
d:
	if i&255 == 0 {
		goto b
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	z = Fn10003(m, b+192)
	a = m.M
	if z != 0 {
		goto e
	}
	goto b
f:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(k)
	goto g
}
func Fn1108(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, b, x, y, i, d, e, z, f, g, A, j, k, l, B, C int32
	var D, E, F, G, h, H, I int32
	var c, J, K, L, N, n, o, O, P, Q, R, p, S, T, U, V int64
	var q, W, X, Y, Z, aa, ab, ac, ad, ae, af, r int64
	var ag, ah, s, t, u, v float64
	w = m.G0
	b = w - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(x-(b+224)) < 131073 {
		goto c
	}
	Fn8678(m, b+224)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	i = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	ag = *(*float64)(unsafe.Add(a, uint32(l2)))
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if J == 7 {
		goto h
	}
	e = i
i:
	if e == 0 {
		f = i
		goto j
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = z
j:
	if f == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[12])))
	if int32(uint32(g)>>16) != f {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	j = d + A
	k = g & 65535
	l = k << 3
	K = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = K
	ah = *(*float64)(unsafe.Add(a, uint32(j+l+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = ah
k:
	n = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = P
	Fn9881(m, b+208, b+112, b+96)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = R
	Fn10157(m, b+192, b+80, 457608, 4108128)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(p+-1) {
		goto l
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+192))
	t = float64(0)
	if base.F64_gt(s, t)|base.F64_lt(s, t) == 1 {
		goto e
	}
f:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if I == 0 {
		goto m
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = af
b:
	m.G0 = b + 2272
	return
a:
	return
h:
	e = base.I32_trunc_sat_f64_u(ag)
	goto i
d:
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = N
	Fn9162(m, b+144, b+128, 457592, 4108056)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto k
e:
	U = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V
	Fn10157(m, b+176, b+48, 3152, 4108200)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if 1 < uint64(q+-1) {
		goto n
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+176))
	v = float64(0)
	h = base.F64_gt(u, v) | base.F64_lt(u, v)
g:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_s(h)
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if H == 0 {
		goto o
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto b
l:
	if p == 0 {
		goto f
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	E = Fn10003(m, b+64)
	a = m.M
	if E == 0 {
		goto f
	}
	goto e
n:
	if base.B2i32(q == 0) != 0 {
		h = 0
		goto g
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = X
	G = Fn10003(m, b+32)
	a = m.M
	h = G
	goto g
o:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ad
	goto b
m:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	goto b
}
func Fn1287(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, b, s, t, f, c, u, v, w, x, y, z, A, B, C, D int32
	var g, h, E, d, i, j, F, G, H, I, k, l, J, K, n, L int64
	var N, O, P, Q, R, o, S, e, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var ad, ae, p, q, af float64
	r = m.G0
	b = r - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+384)) < 131073 {
		goto c
	}
	Fn8678(m, b+384)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = g
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	c = f + l1
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	ad = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = h
	E = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = E
	Fn10157(m, b+336, b+224, 6328, 2899608)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	i = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	j = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j
	F = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = G
	Fn9870(m, b+368, b+208, b+192, b+176)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if w != 72 {
		goto f
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+368))
	x = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(ae))))
	q = base.F64_convert_i32_u(x)
g:
	if base.F64_eq(q, float64(1)) != 0 {
		goto d
	}
e:
	o = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	af = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = o
	S = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = S
	Fn10157(m, b+320, b+144, 195784, 2899680)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	T = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = W
	Fn9870(m, b+304, b+128, b+112, b+96)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if D == 0 {
		goto h
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
b:
	m.G0 = b + 2432
	return
a:
	return
d:
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l
	J = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	Fn9878(m, b+352, b+48, b+32)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if A == 0 {
		goto i
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto b
j:
	if base.I32_wrap_i64(k) != 1 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(p) != 1 {
		goto e
	}
	goto d
f:
	H = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = I
	Fn9872(m, b+272, b+160)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+272))
	k = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if k != 1 {
		goto j
	}
	q = p
	goto g
i:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	goto b
h:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto b
}
func Fn1512(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var w, b, x, y, i, g, j, c, d, k, z, A, B, C, h, l int32
	var n, D, E, F, G, H, I, J, K int32
	var o, p, L, N, O, q, r, P, Q, R, S, s, T, e, U, V int64
	var W, X, t, f, Y, u, Z, aa, ab, ac, v int64
	var ad, ae, af float64
	w = m.G0
	b = w - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(x-(b+304)) < 131073 {
		goto b
	}
	Fn8678(m, b+304)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = o
	i = 1
	g = Fn10114(m, l1, i)
	a = m.M
	j = 2
	Fn9120(m, b+272, j)
	a = m.M
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	ad = *(*float64)(unsafe.Add(a, uint32(b)+272))
	d = c + base.I32_trunc_sat_f64_u(ad)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(i)
	k = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13])))
	if k != 0 {
		goto c
	}
	z = Fn10115(m, 206504)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(z)
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	L = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = O
	Fn9394(m, b+288, b+160, 2183856, b+144)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
d:
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	r = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = r
	P = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	R = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = S
	Fn9304(m, b+288, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = s
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	if base.I32_wrap_i64(s) == 0 {
		goto e
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	U = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	Fn9166(m, b+208, b+80, 6328, b+64, 2896584, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 37
	h = c + g
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(l)
	n = c + l
	t = int64(*(*uint8)(unsafe.Add(a, uint32(n)+560)))
	ae = *(*float64)(unsafe.Add(a, uint32(n)+552))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	Y = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	Fn9881(m, b+208, b+48, b+32)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	af = *(*float64)(unsafe.Add(a, uint32(b)+208))
	u = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(u)
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = af
	if uint32(base.I32_wrap_i64(u)) < 3 {
		goto f
	}
	Fn10056(m, g)
	a = m.M
f:
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[14]))
	G = Fn10113(m, F+1075, g)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(G)
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H == E {
		goto g
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	Fn9166(m, b+288, b+16, 6328, b, 2897448, 1)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		v = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
		*(*int64)(unsafe.Add(a, uint32(l0))) = v
		m.G0 = b + 2352
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(k)
	goto d
g:
	Fn10017(m, 42, 96824)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 96824)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1774(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var p, b, q, r, e, f, g, i, d, s, j, t, u, v, w, x int32
	var y, z, A, B, C, D int32
	var c, k, l, E, F, G, n, H, I, J, K, L, N, O, P, Q int64
	var R, S, T, h, U, V, W, X, Y, Z, aa, ab, ac, ad int64
	var ae, o, af float64
	p = m.G0
	b = p - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(q-(b+288)) < 131073 {
		goto b
	}
	Fn8678(m, b+288)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	f = Fn10114(m, l1, 2)
	a = m.M
	g = e + f
	ae = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = ae
	k = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto c
	}
	Fn10056(m, f)
	a = m.M
c:
	i = 2
	Fn9120(m, b+272, i)
	a = m.M
	o = *(*float64)(unsafe.Add(a, uint32(b)+272))
	d = e + base.I32_trunc_sat_f64_u(o)
	s = 50115
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(s)
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 4692397318731726848
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4692012352223051776
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(i)
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[15])))
	if j != 0 {
		goto d
	}
	t = Fn10115(m, 515576)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(t)
	l = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	E = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = G
	Fn9394(m, b+208, b+176, 2313024, b+160)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
e:
	n = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(n)
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = o
	if uint32(base.I32_wrap_i64(n)) < 3 {
		goto f
	}
	Fn10056(m, f)
	a = m.M
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = I
	Fn9551(m, b+208, b+144)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = K
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[14]))
	y = Fn10113(m, x+4545, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(y)
	af = *(*float64)(unsafe.Add(a, uint32(b)+272))
	z = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(af))+12))
	if z == w {
		goto g
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = N
	Fn10157(m, b+240, b+128, 167048, 4422624)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = T
	Fn9870(m, b+208, b+112, b+96, b+80)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
h:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if D == 0 {
		goto i
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	Fn10004(m, l0, b+16, b)
	a = m.M
j:
	m.G0 = b + 2336
	return
a:
	return
d:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(j)
	goto e
g:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	U = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	Fn9190(m, b+208, b+64, b+48, b+32)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto h
i:
	ac = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ad
	goto j
}
func Fn1780(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var A, b, B, C, j, o, e, p, D, d, q, k, E, F, r, G int32
	var H, f, g, s, I, t, u, J, K int32
	var h, L, N, O, P, c, Q, l, v, R, S, i, T, U, V, w int64
	var W, X, Y, x, y, Z, aa, ab, ac, ad, ae, af, ag int64
	var ah, ai, z, aj, n float64
	A = m.G0
	b = A - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(B-(b+256)) < 131073 {
		goto c
	}
	Fn8678(m, b+256)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	Fn9120(m, b+224, 2)
	a = m.M
	L = *(*int64)(unsafe.Add(a, uint32(b)+224))
	N = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+232))
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = L
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	ah = *(*float64)(unsafe.Add(a, uint32(b)+224))
	o = base.I32_trunc_sat_f64_u(ah)
	e = j + o
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if p < 1 {
		goto e
	}
	D = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	d = 0
	q = p
	k = j
f:
	if uint32(q) <= uint32(d) {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(E) <= uint32(d) {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = *(*int64)(unsafe.Add(a, uint32(k+F)))
	if c == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(c) {
		goto g
	}
	i = 1
	n = base.F64_reinterpret_i64(c)
d:
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	T = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	Fn9141(m, b+192, b+112)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = Fn10049(m, D, 72)
	a = m.M
	g = j + f
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f + 16
	s = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	U = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = V
	Fn10109(m, f, s, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(f)
	w = 72
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	Fn9309(m, b+176, b+80, b+64)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	t = d + 1
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if t < u {
		d = t
		q = u
		k = k + 8
		goto f
	}
e:
	Fn9120(m, b+176, 2)
	a = m.M
	x = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	Z = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	Fn9139(m, b+208, b+48, b+32)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if K == 0 {
		goto h
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	Fn10004(m, l0, b+16, b)
	a = m.M
i:
	m.G0 = b + 2304
	return
a:
	return
b:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(o)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	R = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = R
	Fn9424(m, b+176, b+128, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+184))
	aj = *(*float64)(unsafe.Add(a, uint32(b)+176))
	i = S
	n = aj
	goto d
g:
	if c&4398046511104 == 0 {
		goto j
	}
	r = b + 176
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(r))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
	Q = *(*int64)(unsafe.Add(a, uint32(b)+184))
	ai = *(*float64)(unsafe.Add(a, uint32(b)+176))
	l = Q
	z = ai
k:
	if base.I32_wrap_i64(l) != 0 {
		i = l
		n = z
		goto d
	}
	goto b
j:
	l = int64(uint64(c)>>43) & 255
	z = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto k
h:
	af = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ag
	goto i
}
func Fn2268(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var C, b, D, E, F, c, d, e, G, n, f, H, g, k, I, o int32
	var p, q, J, r, h, K, i, l, L, s, t, u, N, v, O, P int32
	var Q int32
	var j, w, x, y, R, S, T, U, V, W, X, Y, Z, aa, ab, ac int64
	var ad, ae, z, af, ag, ah, ai, aj int64
	var ak, al, A, B, am, an, ao, ap float64
	C = m.G0
	b = C - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(D-(b+144)) < 131073 {
		goto b
	}
	Fn8678(m, b+144)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j
	F = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	d = Fn10114(m, F, 2)
	a = m.M
	e = c + d
	ak = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = ak
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(w)
	if uint32(base.I32_wrap_i64(w)) < 3 {
		goto h
	}
	Fn10056(m, d)
	a = m.M
h:
	al = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = al
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(x)
	if uint32(base.I32_wrap_i64(x)) < 3 {
		goto i
	}
	Fn10056(m, d)
	a = m.M
i:
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(y+-1) {
		goto j
	}
	A = *(*float64)(unsafe.Add(a, uint32(l2)))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) == 1 {
		goto c
	}
d:
	r = 0
	ao = *(*float64)(unsafe.Add(a, uint32(l1)))
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if Z == 7 {
		goto k
	}
	h = r
l:
	if h == 0 {
		i = r
		goto m
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = K
m:
	if i == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[17])))
	if int32(uint32(l)>>16) != i {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	s = c + L
	t = l & 65535
	u = t << 3
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aa
	ap = *(*float64)(unsafe.Add(a, uint32(s+u+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = ap
f:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ae
	v = 1926
n:
	O = *(*int32)(unsafe.Add(a, _consts[14]))
	P = Fn10113(m, O+v, d)
	a = m.M
	z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = z
	af = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(P)
	ag = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	aj = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ah
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		m.G0 = b + 2192
		return
	}
a:
	return
c:
	n = 0
	am = *(*float64)(unsafe.Add(a, uint32(l1)))
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if T == 7 {
		goto o
	}
	f = n
p:
	if f == 0 {
		g = n
		goto q
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = H
q:
	if g == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[18])))
	if int32(uint32(k)>>16) != g {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	o = c + I
	p = k & 65535
	q = p << 3
	U = int64(*(*uint8)(unsafe.Add(a, uint32(o+p+q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = U
	an = *(*float64)(unsafe.Add(a, uint32(o+q+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = an
r:
	X = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Y
	v = 1925
	goto n
j:
	if y == 0 {
		goto d
	}
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	G = Fn10003(m, b+80)
	a = m.M
	if G == 0 {
		goto d
	}
	goto c
o:
	f = base.I32_trunc_sat_f64_u(am)
	goto p
g:
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	Fn9162(m, b+96, b+64, 289768, 3279264)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto r
k:
	h = base.I32_trunc_sat_f64_u(ao)
	goto l
e:
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ac
	Fn9162(m, b+96, b+48, 289816, 3279408)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn2483(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var D, b, E, F, c, G, H, I, J, o, j, K, k, e, p, q int32
	var d, f, r, s, t, g, L, N, u, O, P, Q, R, S, T, U int32
	var h, l, V, W, X, v, w, Y, Z, aa, n, ab, x, i, ac, ad int64
	var ae, af, ag, ah, ai, aj, ak int64
	var y, z, A, al, B, am, an, C float64
	D = m.G0
	b = D - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(E-(b+224)) < 131073 {
		goto c
	}
	Fn8678(m, b+224)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h
	c = Fn10114(m, 0, 3)
	a = m.M
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	V = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = V
	if 1 < uint64(l+-1) {
		goto d
	}
	y = *(*float64)(unsafe.Add(a, uint32(l4)))
	z = float64(0)
	if base.F64_gt(y, z)|base.F64_lt(y, z) != 1 {
		goto b
	}
e:
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	e = k + c
	v = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*uint8)(unsafe.Add(a, uint32(e)+48)) = uint8(v)
	al = *(*float64)(unsafe.Add(a, uint32(b)+208))
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = al
	if uint32(base.I32_wrap_i64(v)) < 3 {
		d = e
		f = k
		goto f
	}
	p = e
	q = k
g:
	Fn10056(m, c)
	a = m.M
	d = p
	f = q
f:
	r = 0
	s = 2
	t = Fn10106(m, r, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+t))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 72
	B = base.F64_convert_i32_u(t)
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = B
	Fn9120(m, b+176, s)
	a = m.M
	am = *(*float64)(unsafe.Add(a, uint32(b)+176))
	g = f + base.I32_trunc_sat_f64_u(am)
	L = 72
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(L)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = B
	N = 1
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(N)
	u = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[19])))
	if u != 0 {
		goto h
	}
	O = Fn10115(m, 726792)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(O)
	w = 72
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	Y = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	Fn9394(m, b+144, b+96, 2484240, b+80)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
i:
	n = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(n)
	ab = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ab
	an = *(*float64)(unsafe.Add(a, uint32(b)+192))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	if uint32(base.I32_wrap_i64(n)) < 3 {
		goto j
	}
	Fn10056(m, c)
	a = m.M
j:
	Q = *(*int32)(unsafe.Add(a, _consts[14]))
	R = Fn10113(m, Q+5976, c)
	a = m.M
	S = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(S)
	C = base.F64_convert_i32_u(R)
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = C
	Fn10056(m, c)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = C
	x = 6
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = x
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	ac = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	Fn9870(m, b+144, b+64, b+48, b+32)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if U == 0 {
		goto k
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	Fn10004(m, l0, b+16, b)
	a = m.M
l:
	m.G0 = b + 2272
	return
a:
	return
b:
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[14]))
	J = Fn10113(m, I+5975, H)
	a = m.M
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	j = o + c
	K = 6
	*(*uint8)(unsafe.Add(a, uint32(j)+48)) = uint8(K)
	A = base.F64_convert_i32_u(J)
	*(*float64)(unsafe.Add(a, uint32(j)+40)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = A
	p = j
	q = o
	goto g
d:
	if l == 0 {
		goto b
	}
	W = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = X
	G = Fn10003(m, b+112)
	a = m.M
	if G != 0 {
		goto e
	}
	goto b
h:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(u)
	goto i
k:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ak
	goto l
}
func Fn2523(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, a, i, j, k, l, n, o, p, q, r, s int32
	var c, e, t, u, v, w, x, y, z, A, B, C, D, E, F, G int64
	var H, I, J, K, L, N, f, g, d, O, P, Q, R, S, T, U int64
	var V int64
	var W float64
	h = m.G0
	a = h - 2400
	m.G0 = a
	if 33030144 <= uint32(a+352) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(i-(a+352)) < 131073 {
		goto b
	}
	Fn8678(m, a+352)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	e = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if e == c {
		goto c
	}
	if e != 7 {
		goto e
	}
	W = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.I32_trunc_sat_f64_u(W) == 0 {
		goto c
	}
e:
	t = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = u
	Fn10157(m, a+336, a+128, 149488, 4379352)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = v
	w = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = w
	Fn10157(m, a+320, a+112, 3152, 4379424)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(b, _consts[20]))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = x
	y = *(*int64)(unsafe.Add(b, _consts[21]))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = y
	Fn10157(m, a+304, a+96, 97312, 4379496)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = A
	Fn10157(m, a+288, a+80, 97328, 4379568)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(b, uint32(a)+344))
	if B&4294967167 != 67 {
		goto f
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = D
g:
	G = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+328))
	if I&4294967167 != 67 {
		goto h
	}
	J = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = K
d:
	f = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = f
	g = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = g
	d = 195
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = 4691518808941133824
	O = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = 4691705451039948800
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = 0
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = d
	Fn10143(m, a+240, 5, a+144)
	b = m.M
	Q = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a))) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = V
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	r = m.ExcPending
	if r == 0 {
		m.G0 = a + 2400
		return
	}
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
	E = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = F
	Fn9072(m, a+224, a+64)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto g
h:
	L = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = N
	Fn9072(m, a+224, a+48)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn2876(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, b, q, r, s, t, u, v, f, g, w, x, h, c, i, y int32
	var z, A int32
	var d, j, B, C, D, E, F, G, H, I, J, K, L, k, N, e int64
	var l, n, O, P, Q, R, S, o, T, U, V int64
	var W, X, Y, Z, aa, ab, ac float64
	p = m.G0
	b = p - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(q-(b+288)) < 131073 {
		goto b
	}
	Fn8678(m, b+288)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if j == d {
		goto c
	}
	if j != 7 {
		goto d
	}
	W = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(W) == 0 {
		goto c
	}
d:
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = C
	Fn10157(m, b+272, b+160, 3152, 4439184)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = E
	Fn10157(m, b+256, b+144, 504008, 4439256)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+256))
	F = *(*int64)(unsafe.Add(a, uint32(b)+264))
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	Fn10157(m, b+256, b+128, 503584, 4439328)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+256))
	I = *(*int64)(unsafe.Add(a, uint32(b)+264))
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = K
	Fn10157(m, b+256, b+112, 485000, 4439400)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+256))
	L = *(*int64)(unsafe.Add(a, uint32(b)+264))
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	g = f + l1
	aa = *(*float64)(unsafe.Add(a, uint32(g)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = aa
	k = int64(*(*uint8)(unsafe.Add(a, uint32(g)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	N = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	Fn10157(m, b+240, b+96, 129600, 4439472)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	l = 4692409963115446272
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = l
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	Fn9876(m, b+224, b+80, b+64, b+48, b+32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+224))
	S = *(*int64)(unsafe.Add(a, uint32(b)+232))
	h = 4
	Fn9120(m, l0, h)
	a = m.M
	ac = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = f + base.I32_trunc_sat_f64_u(ac)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(F)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(S)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(L)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = Y
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = ab
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = X
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = Z
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(h)
	i = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[22])))
	if i != 0 {
		goto e
	}
	y = Fn10115(m, 519824)
	a = m.M
	o = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(y)
	T = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	Fn9394(m, b+224, b+16, 2315904, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
f:
	m.G0 = b + 2336
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(i)
	goto f
}
func Fn2964(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, n, o, e, d, p, q, r, s, t, u, v, w, x int32
	var y, z, A, B int32
	var c, C, D, f, g, E, F, G, H, I, J, K, L, N, O, P int64
	var Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af int64
	var ag, ah, ai, h int64
	var i, j float64
	k = m.G0
	b = k - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(l-(b+272)) < 131073 {
		goto d
	}
	Fn8678(m, b+272)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = D
	Fn10157(m, b+256, b+192, 263232, 4198560)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	i = *(*float64)(unsafe.Add(a, uint32(l2)))
	j = *(*float64)(unsafe.Add(a, uint32(b)+256))
	g = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if g != 1 {
		goto e
	}
	if f != 1 {
		goto b
	}
	if base.F64_ne(j, i) != 0 {
		goto b
	}
c:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = b + 2320
	return
a:
	return
f:
	Fn10017(m, 42, 96824)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn10017(m, 42, 96824)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn10017(m, 42, 96824)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r == 0 {
		goto h
	}
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Q
	Fn9166(m, b+240, b+112, 263232, b+96, 4198632, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	Fn10157(m, b+224, b+80, 245536, 4198704)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if u == 0 {
		goto g
	}
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	Fn9166(m, b+208, b+64, 245536, b+48, 4198776, 1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ac
	Fn10157(m, b+208, b+32, 455032, 4198848)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ae
	x = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if x == 0 {
		goto f
	}
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	Fn9166(m, b+208, b+16, 455032, b, 4198920, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto c
e:
	e = base.I32_wrap_i64(f)
	d = base.I32_wrap_i64(g)
	if d&-129 != 67 {
		goto i
	}
	if e&-129 == 67 {
		goto j
	}
i:
	if d != e {
		goto b
	}
	if d != 4 {
		goto k
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = H
	p = Fn10146(m, b+176, b+160)
	a = m.M
	if p != 0 {
		goto b
	}
	goto c
j:
	I = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	q = Fn10130(m, b+144, b+128)
	a = m.M
	if q != 0 {
		goto c
	}
	goto b
k:
	if base.I32_trunc_sat_f64_u(j) != base.I32_trunc_sat_f64_u(i) {
		goto b
	}
	goto c
	goto c
}
func Fn3114(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, b, z, A, d, i, B, C, j, e, D, k, E, F, l, f int32
	var G, n, H, I, o, c, p, J, K int32
	var g, q, L, h, r, s, N, O, P, t, Q, R, S, T, u, U int64
	var V, W, X, v, Y, Z, aa int64
	var ab, ac, w, x, ad float64
	y = m.G0
	b = y - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(z-(b+320)) < 131073 {
		goto b
	}
	Fn8678(m, b+320)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	i = d + l1
	ab = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ab
	q = int64(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	L = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = L
	Fn10157(m, b+288, b+144, 129888, 2711112)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	r = 4683882150930415616
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	N = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = O
	Fn9870(m, b+272, b+128, b+112, b+96)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+280))
	ac = *(*float64)(unsafe.Add(a, uint32(b)+272))
	j = 2
	Fn9120(m, b+272, j)
	a = m.M
	w = *(*float64)(unsafe.Add(a, uint32(b)+272))
	e = d + base.I32_trunc_sat_f64_u(w)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 0
	D = 1
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(D)
	k = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[23])))
	if k != 0 {
		goto c
	}
	E = Fn10115(m, 135128)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(E)
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	Fn9394(m, b+192, b+80, 2110560, b+64)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
d:
	T = *(*int64)(unsafe.Add(a, uint32(b)+280))
	l = 2
	Fn9120(m, b+256, l)
	a = m.M
	x = *(*float64)(unsafe.Add(a, uint32(b)+256))
	f = d + base.I32_trunc_sat_f64_u(x)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(l)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 0
	G = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(G)
	n = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[24])))
	if n != 0 {
		goto e
	}
	H = Fn10115(m, 135152)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(H)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	U = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W
	Fn9394(m, b+192, b+48, 2110632, b+32)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
f:
	X = *(*int64)(unsafe.Add(a, uint32(b)+264))
	o = 3
	Fn9120(m, l0, o)
	a = m.M
	ad = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = d + base.I32_trunc_sat_f64_u(ad)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(T)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(P)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(X)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = ac
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = w
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = x
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[25])))
	if p != 0 {
		goto g
	}
	J = Fn10115(m, 135224)
	a = m.M
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(J)
	Y = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn9394(m, b+192, b+16, 2110704, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	m.G0 = b + 2368
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(k)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(n)
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(p)
	goto h
}
func Fn3188(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var o, b, p, q, r, s, t, u, v, f, w, x, y, z, A int32
	var d, B, C, D, E, F, G, e, g, H, I, J, K, L, N, O int64
	var P, h, i, j, c, k, l, n, Q, R, S, T, U, V, W, X int64
	var Y, Z int64
	var aa, ab float64
	o = m.G0
	b = o - 2480
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(p-(b+432)) < 131073 {
		goto c
	}
	Fn8678(m, b+432)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	r = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if r != 0 {
		goto d
	}
	aa = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(aa) == 0 {
		goto b
	}
d:
	B = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = C
	s = Fn10129(m, b+208, 481304, 4)
	a = m.M
	if s != 0 {
		goto b
	}
	D = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = E
	t = Fn10129(m, b+192, 508904, 6)
	a = m.M
	if t != 0 {
		goto b
	}
	F = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = G
	u = Fn10129(m, b+176, 508920, 15)
	a = m.M
	if u != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	f = v + l1
	ab = *(*float64)(unsafe.Add(a, uint32(f)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = ab
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	H = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	Fn9870(m, b+400, b+160, b+144, b+128)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if K&4294967167 != 67 {
		goto e
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = N
f:
	h = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = h
	i = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = i
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = j
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = 4692487203807297536
	Fn10143(m, b+368, 3, b+288)
	a = m.M
	k = 6
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	l = 7
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	n = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	Q = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = R
	Fn9118(m, b+272, b+96, b+80, b+64, b+48)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = T
	Fn10015(m, b+32)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	A = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if A == 0 {
		goto g
	}
	U = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	Fn10004(m, l0, b+16, b)
	a = m.M
h:
	m.G0 = b + 2480
	return
e:
	O = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = P
	Fn9072(m, b+336, b+112)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto f
g:
	Y = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
	goto h
}
func Fn3294(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, A, g, h, i, j, B int32
	var C, D, E, F int32
	var c, G, H, I, J, e, K, L, N, O, k, P, Q, R, d, S int64
	var T, U, V, W, X, Y, Z, aa, ab, l, ac, ad, ae, n int64
	var af, o, f, p, ag, ah, q float64
	r = m.G0
	b = r - 2400
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+336)) < 131073 {
		goto c
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	Fn10157(m, b+320, b+192, 710344, 5555688)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if v != 72 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	af = *(*float64)(unsafe.Add(a, uint32(b)+320))
	x = *(*int32)(unsafe.Add(a, uint32(w+base.I32_trunc_sat_f64_u(af))))
	f = base.F64_convert_i32_u(x)
g:
	p = float64(0)
	if base.F64_gt(f, p)|base.F64_lt(f, p) == 1 {
		goto d
	}
b:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	m.G0 = b + 2400
	return
a:
	return
e:
	Fn10017(m, 42, 97192)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = O
	Fn10157(m, b+304, b+144, 710344, 5555760)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if k == 0 {
		goto e
	}
	if k != 7 {
		goto h
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+304))
	if base.I32_trunc_sat_f64_u(ag) == 0 {
		goto e
	}
h:
	g = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	i = Fn10106(m, g, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+i))) = g
	j = h + l1
	ah = *(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[26])))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ah
	P = int64(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[27]))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = R
	Fn10157(m, b+272, b+128, 710344, 5555832)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 72
	q = base.F64_convert_i32_u(i)
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = q
	S = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = X
	Fn9876(m, b+240, b+112, b+96, b+80, b+64)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ab
	Fn9212(m, b+2384, b+48, b+32)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = q
	l = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	ac = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	Fn9899(m, b+2384, b+16, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
i:
	if e == 0 {
		goto b
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = L
	z = Fn10003(m, b+160)
	a = m.M
	if z == 0 {
		goto b
	}
	goto d
f:
	I = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	Fn9872(m, b+2384, b+176)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	e = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = o
	if 1 < uint64(e+-1) {
		goto i
	}
	f = o
	goto g
}
func Fn3335(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, b, s, t, e, c, u, v, g, w, x, h, f, y, z, A int32
	var i, B, C int32
	var D, E, j, k, F float64
	var l, G, H, I, n, J, K, L, N, O, P, o, p, Q, R, S int64
	var T, U, V, W, X, q, d, Y, Z, aa, ab, ac, ad, ae, af, ag int64
	var ah, ai, aj, ak int64
	r = m.G0
	b = r - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+352)) < 131073 {
		goto d
	}
	Fn8678(m, b+352)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
d:
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	c = e + l1
	D = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = D
	l = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = l
	G = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = I
	Fn9878(m, b+336, b+224, b+208)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	g = e + v
	E = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = E
	n = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	J = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = J
	Fn10157(m, b+272, b+192, 488904, 4373304)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = O
	Fn9878(m, b+304, b+176, b+160)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if P&4294967167 != 67 {
		goto a
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+304))
	o = *(*int64)(unsafe.Add(a, uint32(b)+344))
	k = *(*float64)(unsafe.Add(a, uint32(b)+336))
	p = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if p != 1 {
		goto e
	}
	if o != 1 {
		goto b
	}
	if base.F64_ne(j, k) != 0 {
		goto b
	}
a:
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	Fn9873(m, b+256, b+32, b+16, b)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aj
		ak = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = ak
		m.G0 = b + 2400
		return
	}
c:
	return
b:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	i = e + A
	F = *(*float64)(unsafe.Add(a, uint32(i)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = F
	q = int64(*(*uint8)(unsafe.Add(a, uint32(i)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	Y = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	Fn9870(m, b+256, b+80, b+64, b+48)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ac
	goto a
e:
	h = base.I32_wrap_i64(o)
	f = base.I32_wrap_i64(p)
	if f&-129 != 67 {
		goto f
	}
	if h&-129 == 67 {
		goto g
	}
f:
	if f != h {
		goto b
	}
	if f != 4 {
		goto h
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = T
	y = Fn10146(m, b+144, b+128)
	a = m.M
	if y != 0 {
		goto b
	}
	goto a
g:
	U = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = X
	z = Fn10130(m, b+112, b+96)
	a = m.M
	if z != 0 {
		goto a
	}
	goto b
h:
	if base.I32_trunc_sat_f64_u(j) != base.I32_trunc_sat_f64_u(k) {
		goto b
	}
	goto a
	goto a
}
func Fn3401(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var o, a, p, q, d, c, r, s, e, t, u, v, f, w, x, i int32
	var y, z, A, B int32
	var j, k, C, D, E, l, F, G, H, g, I, J, K, L, N, O int64
	var n, P, Q, R, h, S, T, U, V, W, X, Y, Z, aa, ab, ac int64
	var ad int64
	var ae, af, ag, ah, ai float64
	o = m.G0
	a = o - 2544
	m.G0 = a
	if 33030144 <= uint32(a+496) {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(p-(a+496)) < 131073 {
		goto b
	}
	Fn8678(m, a+496)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	j = 0
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = j
	d = *(*int32)(unsafe.Add(b, _consts[1]))
	c = d + l1
	ae = *(*float64)(unsafe.Add(b, uint32(c)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+480)) = ae
	k = int64(*(*uint8)(unsafe.Add(b, uint32(c)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = k
	C = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = C
	Fn10157(m, a+464, a+240, 216864, 5832672)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)))
	e = d + s
	D = int64(*(*uint8)(unsafe.Add(b, uint32(e)+1600)))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = D
	af = *(*float64)(unsafe.Add(b, uint32(e)+1592))
	*(*float64)(unsafe.Add(b, uint32(a)+448)) = af
	E = int64(*(*uint8)(unsafe.Add(b, uint32(e)+1616)))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = E
	ag = *(*float64)(unsafe.Add(b, uint32(e)+1608))
	*(*float64)(unsafe.Add(b, uint32(a)+432)) = ag
	Fn9120(m, a+416, 2)
	b = m.M
	ah = *(*float64)(unsafe.Add(b, uint32(c)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+400)) = ah
	l = int64(*(*uint8)(unsafe.Add(b, uint32(c)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = l
	F = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = F
	Fn10157(m, a+384, a+224, 721928, 5832744)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = H
	Fn10157(m, a+368, a+208, 722080, 5832816)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = g
	I = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = O
	Fn9876(m, a+352, a+192, a+176, a+160, a+144)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn9120(m, a+336, 2)
	b = m.M
	ai = *(*float64)(unsafe.Add(b, uint32(a)+336))
	f = d + base.I32_trunc_sat_f64_u(ai)
	w = 0
	*(*uint8)(unsafe.Add(b, uint32(f)+16)) = uint8(w)
	*(*int64)(unsafe.Add(b, uint32(f)+24)) = 0
	x = 1
	*(*uint16)(unsafe.Add(b, uint32(f))) = uint16(x)
	i = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[28])))
	if i != 0 {
		goto c
	}
	y = Fn10115(m, 839080)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+288)) = base.F64_convert_i32_u(y)
	n = 72
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = n
	P = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = R
	Fn9394(m, a+272, a+128, 2535936, a+112)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
d:
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = h
	S = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = h
	U = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = X
	Fn9876(m, a+320, a+96, a+80, a+64, a+48)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a))) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ad
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	B = m.ExcPending
	if B == 0 {
		m.G0 = a + 2544
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(b, uint32(f)+6)) = uint16(i)
	goto d
}
func Fn3595(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, a, i, j, k, l, n, o int32
	var p, q, r, s, c, d, t, u, e, f, v, w, x, y, z, A int64
	var B, C, g int64
	h = m.G0
	a = h - 2288
	m.G0 = a
	if 33030144 <= uint32(a+240) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[0]))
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
	p = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = p
	q = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = q
	Fn10157(m, a+224, a+128, 268120, 4126848)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = s
	Fn10157(m, a+208, a+112, 433048, 4126920)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = 195
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	d = 4682414852663148544
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = d
	t = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	Fn9900(m, a+192, a+96, a+80)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 195
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = e
	f = 4684309586075713536
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = e
	v = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = A
	B = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a))) = B
	C = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = C
	Fn9933(m, a+144, a+64, a+48, a+32, a+16, a)
	b = m.M
	o = m.ExcPending
	if o == 0 {
		g = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = g
		*(*int64)(unsafe.Add(b, uint32(l0))) = g
		m.G0 = a + 2288
		return
	}
a:
	return
}
func Fn3789(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, b, u, v, j, c, g, w, x, k, y, z, A, B, C, D int32
	var e, E, F, f, h, l, G, H, n, o, I, J, K, L, N, O int64
	var d, p, P, Q, q, R, S, T, U, V, W, X int64
	var i, r, Y, s, Z, aa float64
	t = m.G0
	b = t - 2448
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(u-(b+384)) < 131073 {
		goto c
	}
	Fn8678(m, b+384)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	c = j + l1
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	i = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = base.I64_extend_i32_u(g) & 255
	if 1 < uint32((g+-1)&255) {
		goto e
	}
	r = float64(0)
	if base.F64_gt(i, r)|base.F64_lt(i, r) == 1 {
		goto d
	}
b:
	R = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = R
	aa = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = aa
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if D == 0 {
		goto f
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	Fn10004(m, l0, b+16, b)
	a = m.M
g:
	m.G0 = b + 2448
	return
a:
	return
d:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	k = j + x
	Y = *(*float64)(unsafe.Add(a, uint32(k)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = Y
	s = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = base.F64_convert_i32_u(l1)
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = h
	l = int64(*(*uint8)(unsafe.Add(a, uint32(k)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = l
	G = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	H = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	Fn9870(m, b+320, b+176, b+160, b+144)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	I = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	Fn9878(m, b+304, b+128, b+112)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = O
	Fn9878(m, b+288, b+96, b+80)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(B)
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	P = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	Fn9870(m, b+240, b+64, b+48, b+32)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+240))
	q = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = Z
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto b
	}
	Fn10056(m, l1)
	a = m.M
	goto b
e:
	if g&255 == 0 {
		goto b
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = F
	w = Fn10003(m, b+192)
	a = m.M
	if w == 0 {
		goto b
	}
	goto d
f:
	W = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
	goto g
}
func Fn3928(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, f, g, h, i, d, j, k, l, n, o, p, q, r, s int32
	var t int32
	var c, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int64
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int64
	var aa, ab, ac, ad, ae, af, ag, ah, ai int64
	e = m.G0
	b = e - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(f-(b+384)) < 131073 {
		goto c
	}
	Fn8678(m, b+384)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	u = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = u
	v = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = v
	Fn10157(m, b+352, b+240, 436496, 3748992)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = x
	Fn10157(m, b+336, b+224, 248384, 3749064)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d != 81 {
		goto d
	}
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = z
	Fn9177(m, b+320, b+128)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	Fn9104(m, b+288, b+112)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = H
	Fn9103(m, b+256, b+96)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	X = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	Fn9933(m, b+368, b+80, b+64, b+48, b+32, b+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = ai
	Fn9896(m, l0, b)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		m.G0 = b + 2432
		return
	}
a:
	return
d:
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = J
	Fn10157(m, b+320, b+208, 436512, 3749136)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = O
	Fn10157(m, b+288, b+192, 436528, 3749208)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Q
	switch d + -13 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = W
	Fn10157(m, b+256, b+144, 436544, 3749280)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
f:
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = U
	Fn9494(m, b+256, b+176)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
e:
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = S
	Fn9514(m, b+256, b+160)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4247(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var C, b, D, E, o, d, e, F, f, h, G, p, q, r, H, i int32
	var I, J, K, s, L, N, O int32
	var P, Q, j, R, k, c, l, g, t, u, S, T, v float64
	var U, V, W, X, n, w, x, Y, Z, aa, ab, ac, ad, ae, af, y int64
	var z, A, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int64
	var B int64
	C = m.G0
	b = C - 2208
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(D-(b+144)) < 131073 {
		goto d
	}
	Fn8678(m, b+144)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	o = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	P = *(*float64)(unsafe.Add(a, uint32(l2)))
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if U == 7 {
		goto i
	}
	e = o
j:
	if e == 0 {
		f = o
		goto k
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = F
k:
	if f == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[29])))
	if int32(uint32(h)>>16) != f {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	p = d + G
	q = h & 65535
	r = q << 3
	V = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = V
	Q = *(*float64)(unsafe.Add(a, uint32(p+r+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = Q
l:
	n = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	w = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	j = *(*float64)(unsafe.Add(a, uint32(b)+128))
	x = n & 4294967295
	if x != 7 {
		goto m
	}
	if base.I32_trunc_sat_f64_u(j) == 0 {
		t = j
		u = float64(0)
		goto f
	}
m:
	R = *(*float64)(unsafe.Add(a, uint32(l3)))
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	i = base.B2i32(x == 7)
	k = j
	c = float64(0)
g:
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = 1
	if Y != 1 {
		goto n
	}
	if base.F64_lt(c, R) != 0 {
		goto h
	}
o:
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ah != 1 {
		goto b
	}
	T = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_ne(c, T) != 0 {
		goto b
	}
	if i&1 == 0 {
		goto p
	}
	v = k
q:
	if base.I32_trunc_sat_f64_u(v) == 0 {
		goto b
	}
p:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aj
	Fn10157(m, b+2192, b+32, 3152, 4357608)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = al
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if N == 0 {
		goto r
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap
	Fn10004(m, l0, b+16, b)
	a = m.M
c:
	m.G0 = b + 2208
	return
a:
	return
i:
	e = base.I32_trunc_sat_f64_u(P)
	goto j
e:
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = X
	Fn9162(m, b+2192, b+96, 487888, 4357464)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto l
b:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if O == 0 {
		goto s
	}
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = at
	goto c
f:
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ag != 1 {
		goto b
	}
	S = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_ne(u, S) != 0 {
		goto b
	}
	v = t
	goto q
t:
	t = g
	u = l
	goto f
h:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	Fn10157(m, b+112, b+48, 5336, 4357536)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = af
	y = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	l = base.F64_add(c, float64(1))
	z = y & 4294967295
	A = 7
	s = base.B2i32(z == A)
	g = *(*float64)(unsafe.Add(a, uint32(b)+128))
	if z != A {
		i = s
		k = g
		c = l
		goto g
	}
	if base.I32_trunc_sat_f64_u(g) != 0 {
		i = s
		k = g
		c = l
		goto g
	}
	goto t
n:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ac
	I = Fn10149(m, b+80, b+64)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != -1 {
		goto o
	}
	goto h
r:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ar
	goto c
s:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	goto c
}
func Fn4374(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, a, i, j, k, l, n, o, p, q, r int32
	var c, e, s, t, u, v, w, x, y, z, A, B, C, D, E, F int64
	var G, H, I, J, K, L, N, O, P, Q, R, f, g, d, S, T int64
	var U, V int64
	var W float64
	h = m.G0
	a = h - 2368
	m.G0 = a
	if 33030144 <= uint32(a+320) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(i-(a+320)) < 131073 {
		goto b
	}
	Fn8678(m, a+320)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c
	e = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if e == c {
		goto c
	}
	if e != 7 {
		goto e
	}
	W = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.I32_trunc_sat_f64_u(W) == 0 {
		goto c
	}
e:
	s = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = s
	t = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = t
	Fn10157(m, a+304, a+80, 271072, 3117192)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = v
	Fn10157(m, a+288, a+64, 271056, 3117264)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = x
	Fn10157(m, a+272, a+48, 272000, 3117336)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+296))
	if y&4294967167 != 67 {
		goto f
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = A
g:
	D = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+280))
	if F&4294967167 != 67 {
		goto h
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = H
i:
	K = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+312))
	if N&4294967167 != 67 {
		goto j
	}
	O = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = P
d:
	f = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = f
	g = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = g
	d = 195
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = 4688416811761270784
	S = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = 4688418323589758976
	U = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = 4688418735906619392
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = 4687509439790448640
	Fn10143(m, l0, 7, a+96)
	b = m.M
	m.G0 = a + 2368
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	B = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = C
	Fn9072(m, a+208, a+32)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto g
h:
	I = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = J
	Fn9072(m, a+208, a+16)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto i
j:
	Q = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a))) = R
	Fn9072(m, a+208, a)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn4560(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var s, b, t, u, f, v, w, g, x, y, z, A, B int32
	var d, C, h, D, E, e, i, F, G, H, I, J, K, L, N, j int64
	var k, l, c, n, o, p, O, P, Q, R, S, T, U, V, W, X int64
	var Y, q, r, Z float64
	s = m.G0
	b = s - 2448
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(t-(b+400)) < 131073 {
		goto d
	}
	Fn8678(m, b+400)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	C = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	f = base.I32_wrap_i64(C)
	switch f {
	case 0:
		goto e
	default:
	case 2:
		goto c
	}
f:
	if uint32(f&-5) < 3 {
		goto b
	}
	if f&-129 == 67 {
		goto b
	}
	h = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(h+-1) {
		goto g
	}
	q = *(*float64)(unsafe.Add(a, uint32(l5)))
	r = float64(0)
	if base.F64_gt(q, r)|base.F64_lt(q, r) != 1 {
		goto b
	}
c:
	B = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if B == 0 {
		goto h
	}
	S = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = V
	Fn10004(m, l0, b+160, b+144)
	a = m.M
i:
	m.G0 = b + 2448
	return
a:
	return
e:
	Y = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(Y) == 0 {
		goto c
	}
	goto f
b:
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	g = w + l1
	Z = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = Z
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	F = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = H
	Fn9870(m, b+368, b+128, b+112, b+96)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if I&4294967167 != 67 {
		goto j
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = K
k:
	j = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = k
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = 4692481019054391296
	Fn10143(m, b+336, 3, b+256)
	a = m.M
	n = 6
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	o = 7
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	p = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	O = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Fn9118(m, b+240, b+64, b+48, b+32, b+16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	Fn10015(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if h == 0 {
		goto b
	}
	D = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = E
	v = Fn10003(m, b+176)
	a = m.M
	if v != 0 {
		goto c
	}
	goto b
j:
	L = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = N
	Fn9072(m, b+304, b+80)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto k
h:
	W = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
	goto i
}
func Fn4648(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var C, b, D, E, j, c, d, F, e, h, G, k, l, n, H, I int32
	var J, o, f, K, g, i, L, p, q, r, N, O, P int32
	var Q, R, S, T, U, V, s, t, u, v, W, X, Y, Z, w, aa int64
	var ab, ac, ad, ae, af, x, y, ag, ah, ai, aj, z int64
	var ak, al, A, B, am, an float64
	C = m.G0
	b = C - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(D-(b+208)) < 131073 {
		goto c
	}
	Fn8678(m, b+208)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = R
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	ak = *(*float64)(unsafe.Add(a, uint32(l2)))
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if S == 7 {
		goto g
	}
	d = j
h:
	if d == 0 {
		e = j
		goto i
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = F
i:
	if e == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[30])))
	if int32(uint32(h)>>16) != e {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	k = c + G
	l = h & 65535
	n = l << 3
	T = int64(*(*uint8)(unsafe.Add(a, uint32(k+l+n&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = T
	al = *(*float64)(unsafe.Add(a, uint32(k+n+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = al
j:
	s = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = t
	u = 4631389266797133824
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = u
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = t
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = W
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Z
	Fn9876(m, b+160, b+112, b+96, b+80, b+64)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(w+-1) {
		goto k
	}
	A = *(*float64)(unsafe.Add(a, uint32(l4)))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) != 1 {
		goto b
	}
e:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if P == 0 {
		goto l
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aj
m:
	m.G0 = b + 2256
	return
a:
	return
g:
	d = base.I32_trunc_sat_f64_u(ak)
	goto h
d:
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = V
	Fn9162(m, b+160, b+128, 444056, 4021152)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto j
b:
	o = 0
	am = *(*float64)(unsafe.Add(a, uint32(l2)))
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ac == 7 {
		goto n
	}
	f = o
o:
	if f == 0 {
		g = o
		goto p
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = K
p:
	if g == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[31])))
	if int32(uint32(i)>>16) != g {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	p = c + L
	q = i & 65535
	r = q << 3
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ad
	an = *(*float64)(unsafe.Add(a, uint32(p+r+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = an
q:
	x = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah
	Fn9881(m, b+160, b+16, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto e
k:
	if w == 0 {
		goto b
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ab
	J = Fn10003(m, b+48)
	a = m.M
	if J != 0 {
		goto e
	}
	goto b
n:
	f = base.I32_trunc_sat_f64_u(am)
	goto o
f:
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	Fn9162(m, b+160, b+32, 444040, 4021224)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto q
l:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	goto m
}
func Fn4665(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var D, b, E, F, c, G, H, I, J, o, j, K, k, e, p, q int32
	var d, f, r, s, t, g, L, N, u, O, P, Q, R, S, T, U int32
	var h, l, V, W, X, v, w, Y, Z, aa, n, ab, x, i, ac, ad int64
	var ae, af, ag, ah, ai, aj, ak int64
	var y, z, A, al, B, am, an, C float64
	D = m.G0
	b = D - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(E-(b+224)) < 131073 {
		goto c
	}
	Fn8678(m, b+224)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h
	c = Fn10114(m, 0, 3)
	a = m.M
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	V = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = V
	if 1 < uint64(l+-1) {
		goto d
	}
	y = *(*float64)(unsafe.Add(a, uint32(l4)))
	z = float64(0)
	if base.F64_gt(y, z)|base.F64_lt(y, z) != 1 {
		goto b
	}
e:
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	e = k + c
	v = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*uint8)(unsafe.Add(a, uint32(e)+48)) = uint8(v)
	al = *(*float64)(unsafe.Add(a, uint32(b)+208))
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = al
	if uint32(base.I32_wrap_i64(v)) < 3 {
		d = e
		f = k
		goto f
	}
	p = e
	q = k
g:
	Fn10056(m, c)
	a = m.M
	d = p
	f = q
f:
	r = 0
	s = 2
	t = Fn10106(m, r, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+t))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 72
	B = base.F64_convert_i32_u(t)
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = B
	Fn9120(m, b+176, s)
	a = m.M
	am = *(*float64)(unsafe.Add(a, uint32(b)+176))
	g = f + base.I32_trunc_sat_f64_u(am)
	L = 72
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(L)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = B
	N = 1
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(N)
	u = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[32])))
	if u != 0 {
		goto h
	}
	O = Fn10115(m, 722968)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(O)
	w = 72
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	Y = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	Fn9394(m, b+144, b+96, 2477904, b+80)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
i:
	n = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(n)
	ab = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ab
	an = *(*float64)(unsafe.Add(a, uint32(b)+192))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	if uint32(base.I32_wrap_i64(n)) < 3 {
		goto j
	}
	Fn10056(m, c)
	a = m.M
j:
	Q = *(*int32)(unsafe.Add(a, _consts[14]))
	R = Fn10113(m, Q+5972, c)
	a = m.M
	S = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(S)
	C = base.F64_convert_i32_u(R)
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = C
	Fn10056(m, c)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = C
	x = 6
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = x
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	ac = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	Fn9870(m, b+144, b+64, b+48, b+32)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if U == 0 {
		goto k
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	Fn10004(m, l0, b+16, b)
	a = m.M
l:
	m.G0 = b + 2272
	return
a:
	return
b:
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[14]))
	J = Fn10113(m, I+5971, H)
	a = m.M
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	j = o + c
	K = 6
	*(*uint8)(unsafe.Add(a, uint32(j)+48)) = uint8(K)
	A = base.F64_convert_i32_u(J)
	*(*float64)(unsafe.Add(a, uint32(j)+40)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = A
	p = j
	q = o
	goto g
d:
	if l == 0 {
		goto b
	}
	W = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = X
	G = Fn10003(m, b+112)
	a = m.M
	if G != 0 {
		goto e
	}
	goto b
h:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(u)
	goto i
k:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ak
	goto l
}
func Fn4716(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var G, b, H, I, J, K, l, c, e, L, g, i, N, n, o, p int32
	var q, O, r, f, P, h, j, Q, s, t, u, v, R, S, T int32
	var w, x, U, V, y, z, d, A, k, B, W, X, Y, Z, aa, C int64
	var ab, ac, ad, ae, af, ag int64
	var D, E, F, ah, ai, aj float64
	G = m.G0
	b = G - 2272
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(H-(b+192)) < 131073 {
		goto c
	}
	Fn8678(m, b+192)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
c:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(x+-1) {
		goto i
	}
	D = *(*float64)(unsafe.Add(a, uint32(l1)))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) == 1 {
		goto d
	}
e:
	Fn10017(m, 42, 898248)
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
d:
	y = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = y
	z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = z
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	A = 7
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	F = *(*float64)(unsafe.Add(a, uint32(l2)))
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	Fn9121(m, b+176, b+96, b+80, b+64)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if base.I32_wrap_i64(k) == 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = F
	l = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	if k == 7 {
		goto k
	}
	e = l
l:
	if e == 0 {
		g = l
		goto m
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	g = L
m:
	if g == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[33])))
	if int32(uint32(i)>>16) != g {
		goto f
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+184))
	N = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	n = c + N
	o = i & 65535
	p = 3
	q = o << (uint(p) % 32)
	ah = *(*float64)(unsafe.Add(a, uint32(b)+176))
	*(*float64)(unsafe.Add(a, uint32(n+q+i&65528)+8)) = ah
	*(*uint8)(unsafe.Add(a, uint32(n+o+q&524224))) = uint8(B)
	if uint32(base.I32_wrap_i64(B)) < uint32(p) {
		goto g
	}
	Fn10056(m, e)
	a = m.M
g:
	r = 0
	ai = *(*float64)(unsafe.Add(a, uint32(l2)))
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aa == 7 {
		goto n
	}
	f = r
o:
	if f == 0 {
		h = r
		goto p
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	h = P
p:
	if h == 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[34])))
	if int32(uint32(j)>>16) != h {
		goto h
	}
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	s = c + Q
	t = j & 65535
	u = 3
	v = t << (uint(u) % 32)
	aj = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(s+v+j&65528)+8)) = aj
	*(*uint8)(unsafe.Add(a, uint32(s+t+v&524224))) = uint8(C)
	if uint32(base.I32_wrap_i64(C)) < uint32(u) {
		goto b
	}
	Fn10056(m, f)
	a = m.M
b:
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ag
	m.G0 = b + 2272
	return
i:
	if x == 0 {
		goto e
	}
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = V
	J = Fn10003(m, b+112)
	a = m.M
	if J == 0 {
		goto e
	}
	goto d
j:
	Fn10017(m, 42, 96824)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	e = base.I32_trunc_sat_f64_u(F)
	goto l
f:
	W = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	Fn9166(m, b+2256, b+48, 897736, b+32, 6150624, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto g
n:
	f = base.I32_trunc_sat_f64_u(ai)
	goto o
h:
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	Fn9166(m, b+2256, b+16, 316048, b, 6150696, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var q, a, r, s, t, h, u, e, v, w, x, y int32
	var d, z, A, B, C, D, E, F, f, i, j, G, H, I, J, K int64
	var L, N, O, P, k, l, g, c, Q, R, n, o, p, S, T, U int64
	var V int64
	var W, X float64
	q = m.G0
	a = q - 2496
	m.G0 = a
	if 33030144 <= uint32(a+448) {
		goto b
	}
	r = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(r-(a+448)) < 131073 {
		goto b
	}
	Fn8678(m, a+448)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = d
	z = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	if z&4294967167 != 67 {
		goto d
	}
	A = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = A
	B = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = B
e:
	E = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = F
	h = *(*int32)(unsafe.Add(b, _consts[1]))
	u = *(*int32)(unsafe.Add(b, uint32(h+l1)))
	e = h + u
	W = *(*float64)(unsafe.Add(b, uint32(e)+248))
	*(*float64)(unsafe.Add(b, uint32(a)+416)) = W
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = f
	i = int64(*(*uint8)(unsafe.Add(b, uint32(e)+256)))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = i
	j = int64(*(*uint8)(unsafe.Add(b, uint32(e)+1552)))
	X = *(*float64)(unsafe.Add(b, uint32(e)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = i
	*(*float64)(unsafe.Add(b, uint32(a)+400)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = j
	G = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = f
	H = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	I = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = j
	J = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = H
	Fn9876(m, a+384, a+144, a+128, a+112, a+96)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(b, uint32(a)+392))
	if K&4294967167 != 67 {
		goto f
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = N
c:
	k = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = k
	l = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = l
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = g
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	Q = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = 4691705451039948800
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = g
	Fn10143(m, a+352, 5, a+240)
	b = m.M
	n = 6
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = c
	o = 7
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	p = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	S = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = T
	Fn9118(m, a+224, a+64, a+48, a+32, a+16)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a))) = V
	Fn10015(m, a)
	b = m.M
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
	C = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = C
	D = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = D
	Fn9072(m, a+416, a+160)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto e
f:
	O = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = P
	Fn9072(m, a+320, a+80)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4846(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var v, b, w, x, i, y, j, z, A, k, B, l, C, D, n, E int32
	var F, d, e, G int32
	var f, H, g, o, I, J, K, p, L, N, O, P, Q, h, R, S int64
	var T, U, V, W, X, c, q, Y, Z, aa, ab, r int64
	var ac, s, t, ad, ae, af, u float64
	v = m.G0
	b = v - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(w-(b+336)) < 131073 {
		goto c
	}
	Fn8678(m, b+336)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if H&4294967167 != 67 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	y = *(*int32)(unsafe.Add(a, uint32(i+l1)))
	j = i + y
	ac = *(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = ac
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = g
	o = int64(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[36]))))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	I = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
f:
	m.G0 = b + 2384
	return
a:
	return
e:
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(p+-1) {
		goto g
	}
	s = *(*float64)(unsafe.Add(a, uint32(l2)))
	t = float64(0)
	if base.F64_gt(s, t)|base.F64_lt(s, t) == 1 {
		goto b
	}
d:
	n = 0
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	F = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	d = Fn10049(m, F, 72)
	a = m.M
	e = E + d
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = X
	Fn10109(m, d, n, b+112)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(d)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	aa = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Y
	Fn9185(m, b+320, b+96, b+80, b+64, b+48)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	af = *(*float64)(unsafe.Add(a, uint32(b)+320))
	r = ab
	u = af
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*float64)(unsafe.Add(a, uint32(l0))) = u
	goto f
b:
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	B = *(*int32)(unsafe.Add(a, uint32(k+l1)))
	l = k + B
	O = int64(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[36]))))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = O
	ad = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = ad
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Q
	Fn9896(m, b+304, b+176)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	R = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = U
	Fn9870(m, b+272, b+160, b+144, b+128)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+280))
	ae = *(*float64)(unsafe.Add(a, uint32(b)+272))
	r = V
	u = ae
	goto h
g:
	if p == 0 {
		goto d
	}
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N
	A = Fn10003(m, b+192)
	a = m.M
	if A == 0 {
		goto d
	}
	goto b
	goto b
}
func Fn5209(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var t, b, u, v, w, f, x, y, z, A, B, C, D int32
	var e, g, E, c, h, F, G, H, I, i, J, K, L, N, O, P int64
	var Q, j, k, l, n, d, o, p, R, S, T, U, V, W, q int64
	var X, r, s float64
	t = m.G0
	b = t - 2480
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(u-(b+432)) < 131073 {
		goto c
	}
	Fn8678(m, b+432)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	f = w + l1
	X = *(*float64)(unsafe.Add(a, uint32(f)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = X
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	E = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = E
	Fn10157(m, b+400, b+176, 6328, 2712480)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	F = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	I = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	Fn9876(m, b+352, b+160, b+144, b+128, b+112)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if 1 < uint64(i+-1) {
		goto d
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+352))
	s = float64(0)
	if base.F64_gt(r, s)|base.F64_lt(r, s) != 1 {
		goto b
	}
e:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if D == 0 {
		goto f
	}
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
g:
	m.G0 = b + 2480
	return
a:
	return
b:
	L = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if L&4294967167 != 67 {
		goto h
	}
	N = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = O
i:
	j = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = k
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = 4683926956029247488
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = 4683927230907154432
	Fn10143(m, b+368, 3, b+256)
	a = m.M
	n = 6
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = n
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	o = 7
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	p = 4680777130093576192
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	R = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = S
	Fn9125(m, b+240, b+64, b+48, b+32, b+16)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b))) = U
	Fn10015(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if i == 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	z = Fn10003(m, b+96)
	a = m.M
	if z != 0 {
		goto e
	}
	goto b
h:
	P = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Q
	Fn9072(m, b+304, b+80)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto i
f:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto g
}
func Fn5317(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, b, x, y, h, d, e, z, f, g, A, i, j, k, B, C int32
	var D, E, l, F, G, H, I int32
	var c, J, K, L, N, n, o, O, P, Q, R, p, S, T, q, U int64
	var V, W, r, s, X, Y, Z, aa, ab, ac, ad, ae, t int64
	var af, ag, u, v, ah float64
	w = m.G0
	b = w - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(x-(b+320)) < 131073 {
		goto c
	}
	Fn8678(m, b+320)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	h = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	af = *(*float64)(unsafe.Add(a, uint32(l2)))
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if J == 7 {
		goto f
	}
	e = h
g:
	if e == 0 {
		f = h
		goto h
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = z
h:
	if f == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[37])))
	if int32(uint32(g)>>16) != f {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	i = d + A
	j = g & 65535
	k = j << 3
	K = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = K
	ag = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = ag
i:
	n = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Fn9881(m, b+304, b+160, b+144)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = R
	Fn10157(m, b+288, b+128, 245848, 3270768)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if 1 < uint64(p+-1) {
		goto j
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+288))
	v = float64(0)
	if base.F64_gt(u, v)|base.F64_lt(u, v) != 1 {
		goto b
	}
e:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	m.G0 = b + 2368
	return
a:
	return
f:
	e = base.I32_trunc_sat_f64_u(af)
	goto g
d:
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = N
	Fn9162(m, b+224, b+176, 264592, 3270696)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto i
b:
	l = d + l1
	ah = *(*float64)(unsafe.Add(a, uint32(l)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ah
	q = int64(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	U = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn10157(m, b+256, b+96, 376, 3270840)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = W
	Fn8763(m, b+208, b+80)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = r
	s = 4688295865482215424
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	X = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	Fn9218(m, b+240, b+64, b+48, b+32)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	Fn9881(m, b+224, b+16, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto e
j:
	if p == 0 {
		goto b
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	E = Fn10003(m, b+112)
	a = m.M
	if E != 0 {
		goto e
	}
	goto b
	goto b
}
func Fn5324(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var C, b, D, E, F, G, l, c, e, H, f, j, I, n, o, p int32
	var J, K, d, q, g, L, h, k, N, r, s, t, O, P, Q int32
	var i, u, R, S, T, U, V, W, v, w, X, Y, Z, aa, ab, ac int64
	var x, y, ad, ae, af, ag, ah, ai, z int64
	var A, B, aj, ak, al, am float64
	C = m.G0
	b = C - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(D-(b+192)) < 131073 {
		goto b
	}
	Fn8678(m, b+192)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = i
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(u+-1) {
		goto h
	}
	A = *(*float64)(unsafe.Add(a, uint32(l3)))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) == 1 {
		goto c
	}
d:
	l = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	aj = *(*float64)(unsafe.Add(a, uint32(l1)))
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if T == 7 {
		goto i
	}
	e = l
j:
	if e == 0 {
		f = l
		goto k
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = H
k:
	if f == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[38])))
	if int32(uint32(j)>>16) != f {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	n = c + I
	o = j & 65535
	p = o << 3
	U = int64(*(*uint8)(unsafe.Add(a, uint32(n+o+p&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = U
	ak = *(*float64)(unsafe.Add(a, uint32(n+p+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = ak
l:
	v = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
	Fn9881(m, b+144, b+96, b+80)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	d = c
m:
	q = 0
	al = *(*float64)(unsafe.Add(a, uint32(l1)))
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if Z == 7 {
		goto n
	}
	g = q
o:
	if g == 0 {
		h = q
		goto p
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(d+g)+6)))
	h = L
p:
	if h == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(d+h<<2&28)+uint32(_consts[39])))
	if int32(uint32(k)>>16) != h {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(d+g)+12))
	r = d + N
	s = k & 65535
	t = s << 3
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aa
	am = *(*float64)(unsafe.Add(a, uint32(r+t+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = am
g:
	x = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	Fn10157(m, b+160, b+48, 441952, 4007328)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	Fn9870(m, b+144, b+32, b+16, b)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		z = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
		*(*int64)(unsafe.Add(a, uint32(l0))) = z
		m.G0 = b + 2240
		return
	}
a:
	return
c:
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	d = G
	goto m
h:
	if u == 0 {
		goto d
	}
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = S
	F = Fn10003(m, b+128)
	a = m.M
	if F == 0 {
		goto d
	}
	goto c
i:
	e = base.I32_trunc_sat_f64_u(aj)
	goto j
e:
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = W
	Fn9162(m, b+144, b+112, 451240, 4007184)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto l
n:
	g = base.I32_trunc_sat_f64_u(al)
	goto o
f:
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	Fn9162(m, b+144, b+64, 441472, 4007256)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn5458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var w, b, x, y, i, g, j, c, d, k, z, A, B, C, h, l int32
	var n, D, E, F, G, H, I, J, K int32
	var o, p, L, N, O, q, r, P, Q, R, S, s, T, e, U, V int64
	var W, X, t, f, Y, u, Z, aa, ab, ac, v int64
	var ad, ae, af float64
	w = m.G0
	b = w - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(x-(b+304)) < 131073 {
		goto b
	}
	Fn8678(m, b+304)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = o
	i = 1
	g = Fn10114(m, l1, i)
	a = m.M
	j = 2
	Fn9120(m, b+272, j)
	a = m.M
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	ad = *(*float64)(unsafe.Add(a, uint32(b)+272))
	d = c + base.I32_trunc_sat_f64_u(ad)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(i)
	k = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	if k != 0 {
		goto c
	}
	z = Fn10115(m, 214104)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(z)
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	L = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = O
	Fn9394(m, b+288, b+160, 2190552, b+144)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
d:
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	r = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = r
	P = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	R = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = S
	Fn9304(m, b+288, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = s
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	if base.I32_wrap_i64(s) == 0 {
		goto e
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	U = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	Fn9166(m, b+208, b+80, 6328, b+64, 2932944, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 37
	h = c + g
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(l)
	n = c + l
	t = int64(*(*uint8)(unsafe.Add(a, uint32(n)+848)))
	ae = *(*float64)(unsafe.Add(a, uint32(n)+840))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	Y = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	Fn9881(m, b+208, b+48, b+32)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	af = *(*float64)(unsafe.Add(a, uint32(b)+208))
	u = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(u)
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = af
	if uint32(base.I32_wrap_i64(u)) < 3 {
		goto f
	}
	Fn10056(m, g)
	a = m.M
f:
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[14]))
	G = Fn10113(m, F+1162, g)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(G)
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H == E {
		goto g
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	Fn9166(m, b+288, b+16, 6328, b, 2933088, 1)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		v = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
		*(*int64)(unsafe.Add(a, uint32(l0))) = v
		m.G0 = b + 2352
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(k)
	goto d
g:
	Fn10017(m, 42, 96824)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 96824)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5529(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, h, i, j, k, l, n, o, p, q, r, s, t, u int32
	var v, w, x, y int32
	var c, z, A, B, C, D, E, F, G, H, I, J, K, L, N, O int64
	var P, Q, R, S, T, U, V, d, e, W, X, Y, Z, aa, ab, ac int64
	var ad, ae, af, ag, ah, ai, aj int64
	f = m.G0
	b = f - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(g-(b+304)) < 131073 {
		goto b
	}
	Fn8678(m, b+304)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = A
	Fn10157(m, b+272, b+208, 128032, 6007056)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = E
	Fn5528(m, l0, l1, b+192, b+176)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = I
	Fn10157(m, b+224, b+160, 593144, 6007128)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = K
	l = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if l == 0 {
		goto c
	}
	L = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = P
	Fn9166(m, b+256, b+144, 593144, b+128, 6007200, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	Fn10157(m, b+288, b+112, 183536, 6007272)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn10157(m, b+224, b+96, 183536, 6007344)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	e = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	Fn10157(m, b+240, b+80, 97528, 6007416)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if r == 0 {
		goto d
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	Fn9166(m, b+224, b+64, 97528, b+48, 6007488, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ad
	Fn10157(m, b+224, b+32, 593160, 6007560)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = af
	u = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if u == 0 {
		goto e
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	Fn9166(m, b+224, b+16, 593160, b, 6007632, 1)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		m.G0 = b + 2352
		return
	}
a:
	return
e:
	Fn10017(m, 42, 96824)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn10017(m, 42, 96824)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn10017(m, 42, 96824)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5722(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var q, a, r, s, t, u, v, w, x, y, f, d, z, A, B, g int32
	var C int32
	var c, D, E, F, G, e, H, I, J, h, i, K, L, N, O, P int64
	var Q, j, k, R, S, T, U, V, W, X, Y, l, Z, aa, ab, n int64
	var ac, o, p, ad float64
	q = m.G0
	a = q - 2352
	m.G0 = a
	if 33030144 <= uint32(a+304) {
		goto d
	}
	r = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(r-(a+304)) < 131073 {
		goto d
	}
	Fn8678(m, a+304)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	D = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = D
	E = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = E
	Fn10157(m, a+272, a+176, 183536, 5153136)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = G
	Fn10157(m, a+256, a+160, 268120, 5153208)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = e
	H = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = H
	if e == 0 {
		goto b
	}
	if e != 7 {
		goto e
	}
	ac = *(*float64)(unsafe.Add(b, uint32(a)+288))
	if base.I32_trunc_sat_f64_u(ac) == 0 {
		goto b
	}
e:
	I = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = J
	Fn10157(m, a+192, a+144, 244576, 5153280)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = h
	i = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = h
	Fn10157(m, a+192, a+128, 128016, 5153352)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = O
	Fn10157(m, a+240, a+112, 244576, 5153424)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = Q
	Fn10157(m, a+224, a+96, 128040, 5153496)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	o = *(*float64)(unsafe.Add(b, uint32(a)+256))
	j = *(*int64)(unsafe.Add(b, uint32(a)+232))
	p = *(*float64)(unsafe.Add(b, uint32(a)+224))
	k = *(*int64)(unsafe.Add(b, uint32(a)+264))
	if k != 1 {
		goto f
	}
	if j != 1 {
		goto c
	}
	if base.F64_ne(o, p) != 0 {
		goto c
	}
b:
	n = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(b, uint32(l0))) = n
	m.G0 = a + 2352
	return
a:
	return
c:
	B = *(*int32)(unsafe.Add(b, _consts[1]))
	g = B + l1
	ad = *(*float64)(unsafe.Add(b, uint32(g)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = ad
	l = int64(*(*uint8)(unsafe.Add(b, uint32(g)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = l
	Z = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a))) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ab
	Fn9887(m, a+192, a+16, a)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
f:
	f = base.I32_wrap_i64(j)
	d = base.I32_wrap_i64(k)
	if d&-129 != 67 {
		goto g
	}
	if f&-129 == 67 {
		goto h
	}
g:
	if d != f {
		goto c
	}
	if d != 4 {
		goto i
	}
	R = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = U
	z = Fn10146(m, a+80, a+64)
	b = m.M
	if z != 0 {
		goto c
	}
	goto b
h:
	V = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = Y
	A = Fn10130(m, a+48, a+32)
	b = m.M
	if A != 0 {
		goto b
	}
	goto c
i:
	if base.I32_trunc_sat_f64_u(o) != base.I32_trunc_sat_f64_u(p) {
		goto c
	}
	goto b
	goto b
}
func Fn6030(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, p, q, r, c, s, t, u, v, w, x, y, z, A, B int32
	var d, C, D, E, F, G, H, I, J, K, e, L, N, O, P, Q int64
	var R, S, T, U, V, W, f, X, Y, Z, g, h, i, j, aa, ab int64
	var ac, ad, k int64
	var ae, l, n, af, ag, ah float64
	o = m.G0
	b = o - 2416
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(p-(b+368)) < 131073 {
		goto d
	}
	Fn8678(m, b+368)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	c = r + l1
	C = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = C
	ae = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = ae
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = E
	Fn10157(m, b+336, b+208, 183536, 4854912)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = G
	Fn10157(m, b+320, b+192, 593888, 4854984)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = K
	Fn9886(m, b+256, b+176, b+160)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if 1 < uint64(e+-1) {
		goto e
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+256))
	n = float64(0)
	if base.F64_gt(l, n)|base.F64_lt(l, n) == 1 {
		goto c
	}
b:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	m.G0 = b + 2416
	return
a:
	return
c:
	O = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = O
	af = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = af
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	Fn10157(m, b+288, b+128, 183536, 4855056)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = S
	Fn10157(m, b+272, b+112, 593888, 4855128)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = W
	Fn9900(m, b+240, b+96, b+80)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if f == 0 {
		goto f
	}
	if f != 7 {
		goto b
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+240))
	if base.I32_trunc_sat_f64_u(ag) != 0 {
		goto b
	}
f:
	X = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = X
	ah = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ah
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Z
	Fn10157(m, b+224, b+64, 183536, 4855200)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = g
	h = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	Fn10157(m, b+224, b+48, 593888, 4855272)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = i
	j = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = j
	aa = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	Fn9901(m, b+224, b+32, b+16, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
e:
	if e == 0 {
		goto b
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = N
	v = Fn10003(m, b+144)
	a = m.M
	if v == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn6658(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var v, b, w, x, y, z, A, B, j, k, l, c, d, C, e, g int32
	var D, n, o, p, E, F, G int32
	var f, H, I, J, K, L, N, O, P, q, Q, R, S, T, U, V int64
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, h int64
	var r, s, t, u, ah, ai, aj, i float64
	v = m.G0
	b = v - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(w-(b+240)) < 131073 {
		goto c
	}
	Fn8678(m, b+240)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = I
	Fn10157(m, b+224, b+144, 97528, 3367320)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = K
	z = Fn10129(m, b+128, 101888, 16)
	a = m.M
	if z != 0 {
		goto h
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	A = Fn10129(m, b, 102208, 10)
	a = m.M
	if A == 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
d:
	m.G0 = b + 2288
	return
a:
	return
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
h:
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = P
	Fn10157(m, b+208, b+112, 130528, 3367392)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if 1 < uint64(q+-1) {
		goto j
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+208))
	s = float64(0)
	j = base.F64_gt(r, s) | base.F64_lt(r, s)
	if j == 0 {
		goto b
	}
	if j != 0 {
		goto k
	}
	t = float64(1)
l:
	h = 2
	i = t
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
	goto d
b:
	l = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	ah = *(*float64)(unsafe.Add(a, uint32(l1)))
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if S == 7 {
		goto m
	}
	d = l
n:
	if d == 0 {
		e = l
		goto o
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = C
o:
	if e == 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[41])))
	if int32(uint32(g)>>16) != e {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	n = c + D
	o = g & 65535
	p = o << 3
	T = int64(*(*uint8)(unsafe.Add(a, uint32(n+o+p&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = T
	ai = *(*float64)(unsafe.Add(a, uint32(n+p+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = ai
g:
	W = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Z
	Fn10157(m, b+176, b+64, 111656, 3367536)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	ae = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ac
	Fn9870(m, b+160, b+48, b+32, b+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+168))
	aj = *(*float64)(unsafe.Add(a, uint32(b)+160))
	h = ag
	i = aj
	goto e
j:
	if q == 0 {
		goto b
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = R
	k = Fn10003(m, b+96)
	a = m.M
	if k == 0 {
		goto b
	}
	if k != 0 {
		goto p
	}
	u = float64(1)
q:
	h = 2
	i = u
	goto e
k:
	t = float64(0)
	goto l
p:
	u = float64(0)
	goto q
m:
	d = base.I32_trunc_sat_f64_u(ah)
	goto n
f:
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = V
	Fn9162(m, b+160, b+80, 292464, 3367464)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn6704(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var w, b, x, y, j, c, d, z, e, h, A, k, l, n, B, C int32
	var D, o, f, E, g, i, F, p, q, r, G, H, I, J int32
	var s, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int64
	var aa, ab, ac, ad, ae, af, ag, t, u, ah, ai, aj, ak, al, am, v int64
	var an, ao, ap, aq float64
	w = m.G0
	b = w - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(x-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = s
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	an = *(*float64)(unsafe.Add(a, uint32(l2)))
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if K == 7 {
		goto e
	}
	d = j
f:
	if d == 0 {
		e = j
		goto g
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = z
g:
	if e == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[42])))
	if int32(uint32(h)>>16) != e {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	k = c + A
	l = h & 65535
	n = l << 3
	L = int64(*(*uint8)(unsafe.Add(a, uint32(k+l+n&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = L
	ao = *(*float64)(unsafe.Add(a, uint32(k+n+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = ao
h:
	P = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = S
	Fn10157(m, b+176, b+128, 133880, 3848640)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	X = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn9870(m, b+160, b+112, b+96, b+80)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	o = 0
	ap = *(*float64)(unsafe.Add(a, uint32(l2)))
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if Z == 7 {
		goto i
	}
	f = o
j:
	if f == 0 {
		g = o
		goto k
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = E
k:
	if g == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[43])))
	if int32(uint32(i)>>16) != g {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	p = c + F
	q = i & 65535
	r = q << 3
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aa
	aq = *(*float64)(unsafe.Add(a, uint32(p+r+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = aq
l:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ag
	Fn10157(m, b+160, b+48, 132536, 3848784)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = u
	ah = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aj
	Fn9870(m, b+160, b+32, b+16, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if J == 0 {
		goto m
	}
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
n:
	m.G0 = b + 2256
	return
a:
	return
e:
	d = base.I32_trunc_sat_f64_u(an)
	goto f
c:
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = O
	Fn9162(m, b+160, b+144, 443768, 3848568)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto h
i:
	f = base.I32_trunc_sat_f64_u(ap)
	goto j
d:
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	Fn9162(m, b+160, b+64, 443768, 3848712)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto l
m:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	goto n
}
func Fn6713(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var p, a, q, r, f, d, s, t, u, e, v, g, w, x, y, z int32
	var c, h, i, A, B, C, D, E, F, G, H, j, k, I, J, K int64
	var L, N, O, l, n, P, Q, R, S, T, U, V, W, X, Y, Z int64
	var aa, ab int64
	var ac, o, ad, ae, af, ag, ah float64
	p = m.G0
	a = p - 2384
	m.G0 = a
	if 33030144 <= uint32(a+336) {
		goto c
	}
	q = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(q-(a+336)) < 131073 {
		goto c
	}
	Fn8678(m, a+336)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	f = *(*int32)(unsafe.Add(b, _consts[1]))
	d = f + l1
	ac = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+288)) = ac
	h = int64(*(*uint8)(unsafe.Add(b, uint32(d)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = h
	o = *(*float64)(unsafe.Add(b, uint32(d)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+304)) = o
	i = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = i
	A = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = A
	Fn10157(m, a+272, a+176, 444304, 4538112)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if h != 1 {
		goto d
	}
	B = *(*int64)(unsafe.Add(b, uint32(a)+280))
	if B != 1 {
		goto d
	}
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = 1
	ad = *(*float64)(unsafe.Add(b, uint32(a)+272))
	*(*float64)(unsafe.Add(b, uint32(a)+320)) = base.F64_add(o, ad)
	e = 1
g:
	v = *(*int32)(unsafe.Add(b, uint32(d)))
	g = f + v
	G = int64(*(*uint8)(unsafe.Add(b, uint32(g)+176)))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = G
	ae = *(*float64)(unsafe.Add(b, uint32(g)+168))
	*(*float64)(unsafe.Add(b, uint32(a)+288)) = ae
	H = *(*int64)(unsafe.Add(b, uint32(a)+328))
	af = *(*float64)(unsafe.Add(b, uint32(a)+320))
	if e < 6 {
		goto b
	}
	ag = *(*float64)(unsafe.Add(b, uint32(a)+320))
	if base.B2i32(e == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ag) == 0) != 0 {
		goto b
	}
	if e|128 == 195 {
		goto b
	}
	j = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = j
	k = 195
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = k
	I = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = k
	Fn9293(m, a+224, a+128, a+112)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = L
h:
	l = 195
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = l
	n = 4681420894151639040
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = l
	P = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = Q
	Fn9233(m, a+256, a+96, a+80)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = R
	S = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = W
	Fn9898(m, a+240, a+64, a+48, a+32)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if H != 1 {
		goto e
	}
	X = *(*int64)(unsafe.Add(b, uint32(a)+248))
	if X != 1 {
		goto e
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 1
	ah = *(*float64)(unsafe.Add(b, uint32(a)+240))
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_add(af, ah)
f:
	m.G0 = a + 2384
	return
a:
	return
d:
	C = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = F
	Fn9558(m, a+320, a+160, a+144)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(a)+328))
	e = u
	goto g
b:
	N = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = O
	goto h
e:
	Y = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a))) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ab
	Fn9558(m, l0, a+16, a)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn6785(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var w, b, x, y, i, g, j, c, d, k, z, A, B, C, h, l int32
	var n, D, E, F, G, H, I, J, K int32
	var o, p, L, N, O, q, r, P, Q, R, S, s, T, e, U, V int64
	var W, X, t, f, Y, u, Z, aa, ab, ac, v int64
	var ad, ae, af float64
	w = m.G0
	b = w - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(x-(b+304)) < 131073 {
		goto b
	}
	Fn8678(m, b+304)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = o
	i = 1
	g = Fn10114(m, l1, i)
	a = m.M
	j = 2
	Fn9120(m, b+272, j)
	a = m.M
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	ad = *(*float64)(unsafe.Add(a, uint32(b)+272))
	d = c + base.I32_trunc_sat_f64_u(ad)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(i)
	k = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[44])))
	if k != 0 {
		goto c
	}
	z = Fn10115(m, 210928)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(z)
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	L = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = O
	Fn9394(m, b+288, b+160, 2188752, b+144)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
d:
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	r = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = r
	P = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	R = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = S
	Fn9304(m, b+288, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = s
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	if base.I32_wrap_i64(s) == 0 {
		goto e
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	U = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	Fn9166(m, b+208, b+80, 6328, b+64, 2922144, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 37
	h = c + g
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(l)
	n = c + l
	t = int64(*(*uint8)(unsafe.Add(a, uint32(n)+160)))
	ae = *(*float64)(unsafe.Add(a, uint32(n)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	Y = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	Fn9881(m, b+208, b+48, b+32)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	af = *(*float64)(unsafe.Add(a, uint32(b)+208))
	u = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(u)
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = af
	if uint32(base.I32_wrap_i64(u)) < 3 {
		goto f
	}
	Fn10056(m, g)
	a = m.M
f:
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[14]))
	G = Fn10113(m, F+1135, g)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(G)
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H == E {
		goto g
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	Fn9166(m, b+288, b+16, 6328, b, 2922936, 1)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		v = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
		*(*int64)(unsafe.Add(a, uint32(l0))) = v
		m.G0 = b + 2352
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(k)
	goto d
g:
	Fn10017(m, 42, 96824)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 96824)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7118(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var o, a, p, q, r, s, t, u, v, w, x, y, z int32
	var c, A, B, C, D, E, F, G, H, I, J, K, d, e, f, L int64
	var N, O, P, Q, R, S, T, g, h, U, V, W, X, i, j, k int64
	var l, Y, Z, n int64
	o = m.G0
	a = o - 2432
	m.G0 = a
	if 33030144 <= uint32(a+384) {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(p-(a+384)) < 131073 {
		goto b
	}
	Fn8678(m, a+384)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = c
	A = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = A
	B = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = B
	Fn10157(m, a+368, a+208, 711600, 5445744)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = C
	D = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = D
	Fn10157(m, a+352, a+192, 268120, 5445816)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = F
	Fn6681(m, a+336, l1, a+176)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+344))
	if G&4294967167 != 67 {
		goto d
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = I
c:
	d = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = d
	e = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = e
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = 0
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = 4694360909059981312
	Fn10143(m, a+304, 3, a+240)
	b = m.M
	L = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = N
	O = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	P = *(*int64)(unsafe.Add(b, uint32(l2)))
	Q = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = O
	Fn9870(m, a+288, a+144, a+128, a+112)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = S
	T = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = T
	Fn10157(m, a+288, a+96, 622176, 5445888)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = g
	h = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = h
	U = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = U
	V = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = g
	Fn7116(m, a+288, l1, a+80, a+64)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = W
	X = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = X
	Fn10157(m, a+288, a+48, 711600, 5445960)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = i
	j = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = j
	k = 4683344489744433152
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = k
	l = 195
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = i
	Y = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	Z = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = k
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = Y
	Fn9870(m, a+288, a+32, a+16, a)
	b = m.M
	z = m.ExcPending
	if z == 0 {
		n = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = n
		*(*int64)(unsafe.Add(b, uint32(l0))) = n
		m.G0 = a + 2432
		return
	}
a:
	return
d:
	J = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = K
	Fn9072(m, a+288, a+160)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn7119(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var o, a, p, q, r, s, t, u, v, w, x, y, z int32
	var c, A, B, C, D, E, F, G, H, I, J, K, d, e, f, L int64
	var N, O, P, Q, R, S, T, g, h, U, V, W, X, i, j, k int64
	var l, Y, Z, n int64
	o = m.G0
	a = o - 2432
	m.G0 = a
	if 33030144 <= uint32(a+384) {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(p-(a+384)) < 131073 {
		goto b
	}
	Fn8678(m, a+384)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = c
	A = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = A
	B = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = B
	Fn10157(m, a+368, a+208, 711600, 5446032)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = C
	D = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = D
	Fn10157(m, a+352, a+192, 268120, 5446104)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = F
	Fn6681(m, a+336, l1, a+176)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+344))
	if G&4294967167 != 67 {
		goto d
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = I
c:
	d = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = d
	e = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = e
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = 4694360977779458048
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = 4694360909059981312
	Fn10143(m, a+304, 3, a+240)
	b = m.M
	L = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = N
	O = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	P = *(*int64)(unsafe.Add(b, uint32(l2)))
	Q = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = O
	Fn9870(m, a+288, a+144, a+128, a+112)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = S
	T = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = T
	Fn10157(m, a+288, a+96, 622176, 5446176)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = g
	h = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = h
	U = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = U
	V = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = g
	Fn7116(m, a+288, l1, a+80, a+64)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = W
	X = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = X
	Fn10157(m, a+288, a+48, 711600, 5446248)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = i
	j = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = j
	k = 4683344489744433152
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = k
	l = 195
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = i
	Y = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	Z = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = k
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = Y
	Fn9870(m, a+288, a+32, a+16, a)
	b = m.M
	z = m.ExcPending
	if z == 0 {
		n = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = n
		*(*int64)(unsafe.Add(b, uint32(l0))) = n
		m.G0 = a + 2432
		return
	}
a:
	return
d:
	J = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = K
	Fn9072(m, a+288, a+160)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn7135(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var o, a, p, q, r, c, s, t, u, v, w, x, y, z, A, B int32
	var C, f, D, d, E, F, G, H, I, J, g, K, h, i, L, N int64
	var O, P, Q, j, R, k, l, e, S, T, U, V, n int64
	var W, X, Y, Z, aa float64
	_ = u
	o = m.G0
	a = o - 2480
	m.G0 = a
	if 33030144 <= uint32(a+432) {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(p-(a+432)) < 131073 {
		goto b
	}
	Fn8678(m, a+432)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *(*int32)(unsafe.Add(b, _consts[1]))
	c = r + l1
	C = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	W = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+400)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = C
	X = *(*float64)(unsafe.Add(b, uint32(c)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+384)) = X
	f = int64(*(*uint8)(unsafe.Add(b, uint32(c)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = f
	D = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = D
	Fn10157(m, a+368, a+240, 127168, 5451000)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, _consts[14]))
	u = Fn10113(m, t+7278, l1)
	b = m.M
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = d
	v = *(*int32)(unsafe.Add(b, uint32(c)))
	E = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = d
	G = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = J
	Fn7122(m, a+416, a+224, v, a+208, a+192, a+176, a+160)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Y = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+416)) = Y
	g = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = g
	K = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = K
	Fn10157(m, a+400, a+144, 711600, 5451072)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = 195
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = h
	i = 4687712299685773312
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = h
	L = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = P
	Fn9870(m, a+288, a+128, a+112, a+96)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Q = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	Z = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+400)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = Q
	aa = *(*float64)(unsafe.Add(b, uint32(c)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+384)) = aa
	j = int64(*(*uint8)(unsafe.Add(b, uint32(c)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = j
	R = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = R
	Fn10157(m, a+288, a+80, 97168, 5451144)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = k
	l = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = l
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = e
	A = *(*int32)(unsafe.Add(b, uint32(c)))
	S = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = e
	U = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = k
	*(*int64)(unsafe.Add(b, uint32(a))) = l
	Fn7122(m, a+288, a+64, A, a+48, a+32, a+16, a)
	b = m.M
	B = m.ExcPending
	if B == 0 {
		n = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = n
		*(*int64)(unsafe.Add(b, uint32(l0))) = n
		m.G0 = a + 2480
		return
	}
a:
	return
}
func Fn7155(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, G, H, l, c, d, I, e, i, J, n, o, p, K, L int32
	var N, q, f, O, g, j, P, r, s, t, Q, R, k int32
	var h, S, T, U, V, u, v, w, x, W, X, y, Y, Z, aa, ab int64
	var ac, ad, z, A, ae, af, B int64
	var ag, ah, C, D, ai, aj, E float64
	F = m.G0
	b = F - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+208)) < 131073 {
		goto c
	}
	Fn8678(m, b+208)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h
	l = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	ag = *(*float64)(unsafe.Add(a, uint32(l1)))
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if S == 7 {
		goto h
	}
	d = l
i:
	if d == 0 {
		e = l
		goto j
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = I
j:
	if e == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[45])))
	if int32(uint32(i)>>16) != e {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	n = c + J
	o = i & 65535
	p = o << 3
	T = int64(*(*uint8)(unsafe.Add(a, uint32(n+o+p&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = T
	ah = *(*float64)(unsafe.Add(a, uint32(n+p+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = ah
k:
	u = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = v
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = w
	x = 4637229872563879936
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = u
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = W
	Fn9870(m, l0, b+96, b+80, b+64)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 1 < uint64(y+-1) {
		goto l
	}
	C = *(*float64)(unsafe.Add(a, uint32(l0)))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto e
	}
b:
	m.G0 = b + 2256
	return
a:
	return
h:
	d = base.I32_trunc_sat_f64_u(ag)
	goto i
d:
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = V
	Fn9162(m, b+160, b+112, 267832, 3577272)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto k
e:
	q = 0
	ai = *(*float64)(unsafe.Add(a, uint32(l1)))
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aa == 7 {
		goto m
	}
	f = q
n:
	if f == 0 {
		g = q
		goto o
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = O
o:
	if g == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[46])))
	if int32(uint32(j)>>16) != g {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	r = c + P
	s = j & 65535
	t = s << 3
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ab
	aj = *(*float64)(unsafe.Add(a, uint32(r+t+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = aj
p:
	z = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	Fn9881(m, b+128, b+16, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+128))
	B = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if B != 1 {
		goto q
	}
	k = base.F64_eq(E, float64(123))
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(k)
	goto b
l:
	if y == 0 {
		goto b
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z
	N = Fn10003(m, b+48)
	a = m.M
	if N == 0 {
		goto b
	}
	goto e
m:
	f = base.I32_trunc_sat_f64_u(ai)
	goto n
f:
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ad
	Fn9162(m, b+160, b+32, 264792, 3577344)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto p
q:
	if base.I32_wrap_i64(B) != 1 {
		k = 0
		goto g
	}
	k = base.B2i32(base.I32_trunc_sat_f64_u(E) == 123)
	goto g
}
func Fn7262(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var w, b, x, y, j, c, d, z, e, h, A, k, l, n, B, C int32
	var D, o, f, E, g, i, F, p, q, r, G, H, I, J int32
	var s, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int64
	var aa, ab, ac, ad, ae, af, ag, t, u, ah, ai, aj, ak, al, am, v int64
	var an, ao, ap, aq float64
	w = m.G0
	b = w - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(x-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = s
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	an = *(*float64)(unsafe.Add(a, uint32(l2)))
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if K == 7 {
		goto e
	}
	d = j
f:
	if d == 0 {
		e = j
		goto g
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = z
g:
	if e == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[47])))
	if int32(uint32(h)>>16) != e {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	k = c + A
	l = h & 65535
	n = l << 3
	L = int64(*(*uint8)(unsafe.Add(a, uint32(k+l+n&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = L
	ao = *(*float64)(unsafe.Add(a, uint32(k+n+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = ao
h:
	P = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = S
	Fn10157(m, b+176, b+128, 133880, 3981408)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	X = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn9870(m, b+160, b+112, b+96, b+80)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	o = 0
	ap = *(*float64)(unsafe.Add(a, uint32(l2)))
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if Z == 7 {
		goto i
	}
	f = o
j:
	if f == 0 {
		g = o
		goto k
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = E
k:
	if g == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[48])))
	if int32(uint32(i)>>16) != g {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	p = c + F
	q = i & 65535
	r = q << 3
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aa
	aq = *(*float64)(unsafe.Add(a, uint32(p+r+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = aq
l:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ag
	Fn10157(m, b+160, b+48, 127936, 3981552)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = u
	ah = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aj
	Fn9870(m, b+160, b+32, b+16, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if J == 0 {
		goto m
	}
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
n:
	m.G0 = b + 2256
	return
a:
	return
e:
	d = base.I32_trunc_sat_f64_u(an)
	goto f
c:
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = O
	Fn9162(m, b+160, b+144, 443768, 3981336)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto h
i:
	f = base.I32_trunc_sat_f64_u(ap)
	goto j
d:
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	Fn9162(m, b+160, b+64, 443768, 3981480)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto l
m:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	goto n
}
func Fn7267(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var o, b, p, q, f, g, h, r, s, t, u, v, w, x, i, y int32
	var d, e, j, z, A int32
	var c, k, B, C, D, E, F, G, H, I, J, K, L, N, O, P int64
	var Q, R, l, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int64
	var af, n, ag float64
	o = m.G0
	b = o - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(p-(b+320)) < 131073 {
		goto b
	}
	Fn8678(m, b+320)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	g = Fn10114(m, l1, 1)
	a = m.M
	h = f + g
	af = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = af
	k = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto c
	}
	Fn10056(m, g)
	a = m.M
c:
	B = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = C
	Fn9551(m, b+304, b+208)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[14]))
	u = Fn10113(m, t+4289, g)
	a = m.M
	n = base.F64_convert_i32_u(u)
	ag = *(*float64)(unsafe.Add(a, uint32(b)+304))
	v = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(ag))+12))
	if v == s {
		goto d
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = E
	Fn10157(m, b+256, b+192, 221528, 4373664)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = n
	Fn9120(m, b+240, 2)
	a = m.M
	F = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = N
	Fn9876(m, b+288, b+176, b+160, b+144, b+128)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
e:
	A = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if A == 0 {
		goto f
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	Fn10004(m, l0, b+16, b)
	a = m.M
g:
	m.G0 = b + 2368
	return
a:
	return
d:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = n
	i = 2
	Fn9120(m, b+256, i)
	a = m.M
	y = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	d = Fn10049(m, y, 72)
	a = m.M
	e = f + d
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d + 16
	j = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	O = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = P
	Fn10109(m, d, j, b+112)
	a = m.M
	Q = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = R
	Fn10109(m, d, 1, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(d)
	l = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	S = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	Fn9194(m, b+288, b+80, b+64, b+48, b+32)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto e
f:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ae
	goto g
}
func Fn7354(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var J, b, K, L, N, O, P, Q, R, S, T, g, k, l, n, o int32
	var U, V, p, q, r int32
	var f, s, W, X, Y, Z, aa, ab, ac, t, u, v, ad, ae, af, ag int64
	var w, x, y, ah, ai, aj, ak, al, z int64
	var am, A, an, d, B, h, C, c, D, i, E, ao, e, F, j, G float64
	var H, I float64
	J = m.G0
	b = J - 2256
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(K-(b+192)) < 131073 {
		goto b
	}
	Fn8678(m, b+192)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = f
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = s
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if W != s {
		goto f
	}
	am = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_lt(am, float64(0)) != 0 {
		goto c
	}
g:
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if base.I32_wrap_i64(w) != 4 {
		goto h
	}
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = x
	y = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = y
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ah
	Fn9070(m, b+2240, 9, b+80, b+64)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	ao = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	I = ao
	z = aj
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*float64)(unsafe.Add(a, uint32(l0))) = I
	m.G0 = b + 2256
	return
a:
	return
d:
	I = H
	z = 1
	goto i
c:
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ac
	Fn9067(m, b+2240, b+48)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+2248))
	if Q == 4 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_neg(A)
	g = b + 176
e:
	d = *(*float64)(unsafe.Add(a, uint32(g)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto k
	}
	l = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
l:
	c = base.F64_convert_i32_s(l << 1)
m:
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto n
	}
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
o:
	H = base.F64_convert_i32_s(o | 1)
	goto d
f:
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aa
	N = Fn10149(m, b+128, b+112)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != -1 {
		goto g
	}
	goto c
j:
	Fn9010(m, b+176, 1, float64(0), A)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if base.I32_wrap_i64(t) != 4 {
		goto p
	}
	u = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = u
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = v
	ad = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn9070(m, b+2240, 9, b+16, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	c = an
	goto m
p:
	if t == 1 {
		g = b + 176
		goto e
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ag
	Fn9067(m, b+2240, b+32)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	g = b + 2240
	goto e
k:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		k = 0
		goto q
	}
	B = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), B)), d)
	if base.F64_lt(h, float64(0)) != 0 {
		goto r
	}
	C = h
s:
	k = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(C))
q:
	l = k
	goto l
r:
	C = base.F64_add(h, B)
	goto s
n:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		n = 0
		goto t
	}
	D = float64(4.294967296e+09)
	i = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), D)), c)
	if base.F64_lt(i, float64(0)) != 0 {
		goto u
	}
	E = i
v:
	n = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(E))
t:
	o = n
	goto o
u:
	E = base.F64_add(i, D)
	goto v
h:
	if w == 1 {
		p = l1
		goto w
	}
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = al
	Fn9067(m, b+2240, b+96)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	p = b + 2240
w:
	e = *(*float64)(unsafe.Add(a, uint32(p)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto x
	}
	r = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
y:
	H = base.F64_convert_i32_s(r << 1)
	goto d
x:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		q = 0
		goto z
	}
	F = float64(4.294967296e+09)
	j = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), F)), e)
	if base.F64_lt(j, float64(0)) != 0 {
		goto A
	}
	G = j
B:
	q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(G))
z:
	r = q
	goto y
A:
	G = base.F64_add(j, F)
	goto B
}
func Fn7514(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var G, b, H, I, J, K, l, c, e, L, g, i, N, n, o, p int32
	var q, O, r, f, P, h, j, Q, s, t, u, v, R, S, T int32
	var w, x, U, V, y, z, d, A, k, B, W, X, Y, Z, aa, C int64
	var ab, ac, ad, ae, af, ag int64
	var D, E, F, ah, ai, aj float64
	G = m.G0
	b = G - 2272
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(H-(b+192)) < 131073 {
		goto c
	}
	Fn8678(m, b+192)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
c:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(x+-1) {
		goto i
	}
	D = *(*float64)(unsafe.Add(a, uint32(l1)))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) == 1 {
		goto d
	}
e:
	Fn10017(m, 42, 883352)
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
d:
	y = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = y
	z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = z
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	A = 7
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	F = *(*float64)(unsafe.Add(a, uint32(l2)))
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	Fn8869(m, b+176, b+96, b+80, b+64)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if base.I32_wrap_i64(k) == 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = F
	l = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	if k == 7 {
		goto k
	}
	e = l
l:
	if e == 0 {
		g = l
		goto m
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	g = L
m:
	if g == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[49])))
	if int32(uint32(i)>>16) != g {
		goto f
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+184))
	N = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	n = c + N
	o = i & 65535
	p = 3
	q = o << (uint(p) % 32)
	ah = *(*float64)(unsafe.Add(a, uint32(b)+176))
	*(*float64)(unsafe.Add(a, uint32(n+q+i&65528)+8)) = ah
	*(*uint8)(unsafe.Add(a, uint32(n+o+q&524224))) = uint8(B)
	if uint32(base.I32_wrap_i64(B)) < uint32(p) {
		goto g
	}
	Fn10056(m, e)
	a = m.M
g:
	r = 0
	ai = *(*float64)(unsafe.Add(a, uint32(l2)))
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aa == 7 {
		goto n
	}
	f = r
o:
	if f == 0 {
		h = r
		goto p
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	h = P
p:
	if h == 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[50])))
	if int32(uint32(j)>>16) != h {
		goto h
	}
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	s = c + Q
	t = j & 65535
	u = 3
	v = t << (uint(u) % 32)
	aj = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(s+v+j&65528)+8)) = aj
	*(*uint8)(unsafe.Add(a, uint32(s+t+v&524224))) = uint8(C)
	if uint32(base.I32_wrap_i64(C)) < uint32(u) {
		goto b
	}
	Fn10056(m, f)
	a = m.M
b:
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ag
	m.G0 = b + 2272
	return
i:
	if x == 0 {
		goto e
	}
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = V
	J = Fn10003(m, b+112)
	a = m.M
	if J == 0 {
		goto e
	}
	goto d
j:
	Fn10017(m, 42, 96824)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	e = base.I32_trunc_sat_f64_u(F)
	goto l
f:
	W = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	Fn9166(m, b+2256, b+48, 694200, b+32, 6005256, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto g
n:
	f = base.I32_trunc_sat_f64_u(ai)
	goto o
h:
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	Fn9166(m, b+2256, b+16, 316048, b, 6005328, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7594(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var s, b, t, u, d, i, j, v, w, x, k, y, f, z, A, l int32
	var B, C, D, e, g, n, E, F int32
	var c, o, h, p, G, H, I, J, K, q, L, N, O, P, Q, R int64
	var S, r, T, U, V, W, X, Y, Z, aa, ab int64
	var ac, ad, ae float64
	s = m.G0
	b = s - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(t-(b+336)) < 131073 {
		goto b
	}
	Fn8678(m, b+336)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	i = Fn10114(m, l1, 1)
	a = m.M
	j = d + i
	ac = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(j)+8)) = ac
	o = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(o)
	if uint32(base.I32_wrap_i64(o)) < 3 {
		goto c
	}
	Fn10056(m, i)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, _consts[14]))
	w = Fn10113(m, v+4561, i)
	a = m.M
	Fn9120(m, b+320, 2)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	k = d + x
	ad = *(*float64)(unsafe.Add(a, uint32(k)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ad
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = h
	p = int64(*(*uint8)(unsafe.Add(a, uint32(k)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	G = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = K
	Fn9876(m, b+288, b+176, b+160, b+144, b+128)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn9120(m, b+272, 2)
	a = m.M
	ae = *(*float64)(unsafe.Add(a, uint32(b)+272))
	f = d + base.I32_trunc_sat_f64_u(ae)
	z = 6
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(z)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = base.F64_convert_i32_u(w)
	A = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(A)
	l = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[51])))
	if l != 0 {
		goto d
	}
	B = Fn10115(m, 516848)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(B)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	L = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = O
	Fn9394(m, b+208, b+112, 2313600, b+96)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
e:
	D = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	e = Fn10049(m, D, 72)
	a = m.M
	g = d + e
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e + 16
	n = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Q
	Fn10109(m, e, n, b+80)
	a = m.M
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	Fn10109(m, e, 1, b+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(e)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	T = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	Fn9309(m, b+256, b+48, b+32)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if F == 0 {
		goto f
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z
	Fn10004(m, l0, b+16, b)
	a = m.M
g:
	m.G0 = b + 2384
	return
a:
	return
d:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(l)
	goto e
f:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
	goto g
}
func Fn7829(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var T, b, U, V, W, n, o, p, X, q, Y, Z, r, s, t, u int32
	var aa, ab, v, w, x int32
	var y, g, ac, ad, ae, af, z, A, ag, ah, B, C, ai, aj, D, E int64
	var ak, al, am, an, ao, F int64
	var c, G, h, H, d, I, J, ap, K, i, L, j, f, N, k, O float64
	var aq, e, P, l, Q, R, S float64
	T = m.G0
	b = T - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(U-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
b:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	g = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if base.I32_wrap_i64(g) == 4 {
		goto c
	}
	if g == 1 {
		n = l1
		goto d
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ad
	Fn9067(m, b+192, b+128)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	n = b + 192
d:
	c = *(*float64)(unsafe.Add(a, uint32(n)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto e
	}
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
f:
	if p&1 == 0 {
		goto g
	}
	if g == 1 {
		q = l1
		goto h
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = af
	Fn9067(m, b+192, b+112)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	q = b + 192
h:
	d = *(*float64)(unsafe.Add(a, uint32(q)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto i
	}
	s = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
j:
	j = base.F64_convert_i32_u(int32(uint32(s) >> 1))
k:
	f = base.F64_neg(j)
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto l
	}
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
m:
	R = base.F64_convert_i64_s(base.I64_extend_i32_u(u) | -2147483648)
n:
	F = 1
	S = R
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	*(*float64)(unsafe.Add(a, uint32(l0))) = S
	m.G0 = b + 2256
	return
a:
	return
g:
	if g == 1 {
		v = l1
		goto p
	}
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ao
	Fn9067(m, b+192, b+96)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	v = b + 192
p:
	e = *(*float64)(unsafe.Add(a, uint32(v)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto q
	}
	x = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
r:
	R = base.F64_convert_i32_u(int32(uint32(x) >> 1))
	goto n
s:
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = D
	E = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = E
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	Fn9070(m, b+192, 11, b+16, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+200))
	aq = *(*float64)(unsafe.Add(a, uint32(b)+192))
	F = am
	S = aq
	goto o
i:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		r = 0
		goto t
	}
	K = float64(4.294967296e+09)
	i = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), K)), d)
	if base.F64_lt(i, float64(0)) != 0 {
		goto u
	}
	L = i
v:
	r = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(L))
t:
	s = r
	goto j
c:
	z = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = z
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	Fn9070(m, b+192, 6, b+80, b+64)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+192))
	J = float64(0)
	if base.F64_gt(I, J)|base.F64_lt(I, J) != 1 {
		goto s
	}
	B = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B
	C = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = C
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	Fn9070(m, b+192, 11, b+48, b+32)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+192))
	j = ap
	goto k
e:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		o = 0
		goto w
	}
	G = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), G)), c)
	if base.F64_lt(h, float64(0)) != 0 {
		goto x
	}
	H = h
y:
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(H))
w:
	p = o
	goto f
x:
	H = base.F64_add(h, G)
	goto y
u:
	L = base.F64_add(i, K)
	goto v
l:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		t = 0
		goto z
	}
	N = float64(4.294967296e+09)
	k = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), N)), f)
	if base.F64_lt(k, float64(0)) != 0 {
		goto A
	}
	O = k
B:
	t = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(O))
z:
	u = t
	goto m
A:
	O = base.F64_add(k, N)
	goto B
q:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		w = 0
		goto C
	}
	P = float64(4.294967296e+09)
	l = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), P)), e)
	if base.F64_lt(l, float64(0)) != 0 {
		goto D
	}
	Q = l
E:
	w = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Q))
C:
	x = w
	goto r
D:
	Q = base.F64_add(l, P)
	goto E
}
func Fn7840(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var v, b, w, x, y, h, f, i, g, c, j, z, A, B, C, k int32
	var D, E, F, G, H, I, l, J int32
	var d, K, L, n, N, O, P, o, p, Q, R, S, T, U, V, W int64
	var X, q, Y, Z, aa, ab, ac, r, e, s, t, u int64
	var ad, ae float64
	v = m.G0
	b = v - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(w-(b+320)) < 131073 {
		goto b
	}
	Fn8678(m, b+320)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	y = 0
	h = 1
	f = Fn10114(m, y, h)
	a = m.M
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = L
	i = 2
	Fn9120(m, b+288, i)
	a = m.M
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	ad = *(*float64)(unsafe.Add(a, uint32(b)+288))
	c = g + base.I32_trunc_sat_f64_u(ad)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(h)
	j = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[52])))
	if j != 0 {
		goto c
	}
	z = Fn10115(m, 447312)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(z)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	N = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = P
	Fn9394(m, b+224, b+160, 2263128, b+144)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
d:
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	p = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = p
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	S = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	Fn9304(m, b+224, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = 0
	k = *(*int32)(unsafe.Add(a, _consts[14]))
	D = Fn10113(m, k+3173, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(D)
	E = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if E == C {
		goto e
	}
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = X
	Fn9166(m, b+304, b+80, 447336, b+64, 3905808, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn10113(m, k+3174, 0)
	a = m.M
	q = 6
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(G)
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	Fn9166(m, b+224, b+48, 447360, b+32, 3905880, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ac
	r = 4691431947522539520
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = r
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	s = 4691432634717306880
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	Fn9329(m, b+224, b+16, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+224))
	l = g + f
	t = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(t)
	*(*float64)(unsafe.Add(a, uint32(l)+8)) = ae
	if uint32(base.I32_wrap_i64(t)) < 3 {
		goto f
	}
	Fn10056(m, f)
	a = m.M
f:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	m.G0 = b + 2368
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(j)
	goto d
e:
	Fn10017(m, 42, 96824)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7983(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, b, r, s, t, f, e, h, u, v, w, x, y, z int32
	var c, i, A, B, C, D, E, F, G, H, d, I, J, K, L, N int64
	var O, P, j, k, l, n, Q, R, S, T, U, V, W, o int64
	var g, p, X float64
	q = m.G0
	b = q - 2416
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(r-(b+352)) < 131073 {
		goto d
	}
	Fn8678(m, b+352)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	f = t + l1
	g = *(*float64)(unsafe.Add(a, uint32(f)+56))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(f)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = base.I64_extend_i32_u(e)
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = g
	p = *(*float64)(unsafe.Add(a, uint32(l2)))
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if i != 1 {
		goto f
	}
	if e != 1 {
		goto b
	}
	if base.F64_eq(p, g) != 0 {
		goto c
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	Fn8818(m, b+336, b+112, b+96, b+80)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if K&4294967167 != 67 {
		goto g
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = N
e:
	j = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = k
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 4692050972568977408
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = 4692051934641651712
	Fn10143(m, b+320, 3, b+192)
	a = m.M
	X = *(*float64)(unsafe.Add(a, uint32(f)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = X
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	Q = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	S = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	Fn7980(m, b+288, b+48, b+32)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	Fn7991(m, b, b+16, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = b + 2416
	return
f:
	h = base.I32_wrap_i64(i)
	if h&-129 != 67 {
		goto h
	}
	if e&127 == 67 {
		goto i
	}
h:
	if h != e {
		goto b
	}
	if e != 4 {
		goto j
	}
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	u = Fn10146(m, b+176, b+160)
	a = m.M
	if u == 0 {
		goto c
	}
	goto b
j:
	if base.I32_trunc_sat_f64_u(p) == base.I32_trunc_sat_f64_u(g) {
		goto c
	}
	goto b
i:
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	v = Fn10130(m, b+144, b+128)
	a = m.M
	if v == 0 {
		goto b
	}
	goto c
g:
	O = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	Fn9072(m, b+240, b+64)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn8171(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, b, y, z, h, d, e, A, f, g, B, i, j, k, C, D int32
	var E, l, F, G, H, I int32
	var c, J, K, L, N, n, o, p, q, O, P, r, Q, R, s, S int64
	var T, U, t, u, V, W, X, Y, Z, aa, ab, ac, ad, ae int64
	var af, ag, v, w, ah float64
	x = m.G0
	b = x - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(y-(b+320)) < 131073 {
		goto c
	}
	Fn8678(m, b+320)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	h = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	af = *(*float64)(unsafe.Add(a, uint32(l2)))
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if J == 7 {
		goto f
	}
	e = h
g:
	if e == 0 {
		f = h
		goto h
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = A
h:
	if f == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[53])))
	if int32(uint32(g)>>16) != f {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	i = d + B
	j = g & 65535
	k = j << 3
	K = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = K
	ag = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = ag
i:
	n = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = o
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = p
	q = 4681986043128315904
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = O
	Fn9870(m, l0, b+160, b+144, b+128)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 1 < uint64(r+-1) {
		goto j
	}
	v = *(*float64)(unsafe.Add(a, uint32(l0)))
	w = float64(0)
	if base.F64_gt(v, w)|base.F64_lt(v, w) != 1 {
		goto b
	}
e:
	m.G0 = b + 2368
	return
a:
	return
f:
	e = base.I32_trunc_sat_f64_u(af)
	goto g
d:
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = N
	Fn9162(m, b+240, b+176, 310312, 3637032)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto i
b:
	l = d + l1
	ah = *(*float64)(unsafe.Add(a, uint32(l)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ah
	s = int64(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	S = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = S
	Fn10157(m, b+272, b+96, 376, 3637104)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = U
	Fn8763(m, b+208, b+80)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = t
	u = 4688375717514182656
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	V = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	Fn9218(m, b+256, b+64, b+48, b+32)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	Fn9881(m, b+240, b+16, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ae
	goto e
j:
	if r == 0 {
		goto b
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	E = Fn10003(m, b+112)
	a = m.M
	if E != 0 {
		goto e
	}
	goto b
	goto b
}
func Fn8190(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var o, a, p, q, r, d, s, t, u, v, w, x, y int32
	var c, e, z, A, f, B, C, g, h, D, E, F, G, H, I, J int64
	var K, L, N, O, P, Q, R, S, T, U, V, W, i, j, k, X int64
	var Y, Z int64
	var aa, l, n, ab, ac float64
	o = m.G0
	a = o - 2416
	m.G0 = a
	if 33030144 <= uint32(a+368) {
		goto c
	}
	p = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(p-(a+368)) < 131073 {
		goto c
	}
	Fn8678(m, a+368)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = c
	r = *(*int32)(unsafe.Add(b, _consts[1]))
	d = r + l1
	e = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = e
	aa = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+352)) = aa
	if e != 6 {
		goto e
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = A
	Fn8778(m, a+272, a+160)
	b = m.M
	f = *(*int64)(unsafe.Add(b, uint32(a)+280))
	if 1 < uint64(f+-1) {
		goto f
	}
	l = *(*float64)(unsafe.Add(b, uint32(a)+272))
	n = float64(0)
	if base.F64_gt(l, n)|base.F64_lt(l, n) == 1 {
		goto b
	}
d:
	S = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = T
	U = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = U
	V = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = V
	Fn9881(m, a+256, a+64, a+48)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
g:
	ab = *(*float64)(unsafe.Add(b, uint32(a)+256))
	W = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = W
	*(*float64)(unsafe.Add(b, uint32(a)+336)) = ab
h:
	ac = *(*float64)(unsafe.Add(b, uint32(d)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+320)) = ac
	i = 4693323794717081600
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = i
	j = 195
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = j
	k = int64(*(*uint8)(unsafe.Add(b, uint32(d)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = k
	X = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = k
	*(*int64)(unsafe.Add(b, uint32(a))) = i
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = j
	Z = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = Z
	Fn9898(m, l0, a+32, a+16, a)
	b = m.M
	y = m.ExcPending
	if y == 0 {
		m.G0 = a + 2416
		return
	}
a:
	return
e:
	J = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = K
	Fn10157(m, a+288, a+224, 96720, 6258696)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = R
	Fn9870(m, a+336, a+208, a+192, a+176)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto h
b:
	g = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = g
	h = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = g
	Fn10157(m, a+304, a+128, 96720, 4536240)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = G
	H = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = H
	I = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = I
	Fn9870(m, a+256, a+112, a+96, a+80)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto g
f:
	if f == 0 {
		goto d
	}
	B = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = C
	s = Fn10003(m, a+144)
	b = m.M
	if s == 0 {
		goto d
	}
	goto b
	goto b
}
func Fn8269(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var G, b, H, I, J, K, l, c, e, L, g, i, N, n, o, p int32
	var q, O, r, f, P, h, j, Q, s, t, u, v, R, S, T int32
	var w, x, U, V, y, z, d, A, k, B, W, X, Y, Z, aa, C int64
	var ab, ac, ad, ae, af, ag int64
	var D, E, F, ah, ai, aj float64
	G = m.G0
	b = G - 2272
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(H-(b+192)) < 131073 {
		goto c
	}
	Fn8678(m, b+192)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
c:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(x+-1) {
		goto i
	}
	D = *(*float64)(unsafe.Add(a, uint32(l1)))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) == 1 {
		goto d
	}
e:
	Fn10017(m, 42, 895392)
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
d:
	y = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = y
	z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = z
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	A = 7
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	F = *(*float64)(unsafe.Add(a, uint32(l2)))
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	Fn9121(m, b+176, b+96, b+80, b+64)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if base.I32_wrap_i64(k) == 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = F
	l = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	if k == 7 {
		goto k
	}
	e = l
l:
	if e == 0 {
		g = l
		goto m
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	g = L
m:
	if g == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[54])))
	if int32(uint32(i)>>16) != g {
		goto f
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+184))
	N = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	n = c + N
	o = i & 65535
	p = 3
	q = o << (uint(p) % 32)
	ah = *(*float64)(unsafe.Add(a, uint32(b)+176))
	*(*float64)(unsafe.Add(a, uint32(n+q+i&65528)+8)) = ah
	*(*uint8)(unsafe.Add(a, uint32(n+o+q&524224))) = uint8(B)
	if uint32(base.I32_wrap_i64(B)) < uint32(p) {
		goto g
	}
	Fn10056(m, e)
	a = m.M
g:
	r = 0
	ai = *(*float64)(unsafe.Add(a, uint32(l2)))
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aa == 7 {
		goto n
	}
	f = r
o:
	if f == 0 {
		h = r
		goto p
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	h = P
p:
	if h == 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[55])))
	if int32(uint32(j)>>16) != h {
		goto h
	}
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	s = c + Q
	t = j & 65535
	u = 3
	v = t << (uint(u) % 32)
	aj = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(s+v+j&65528)+8)) = aj
	*(*uint8)(unsafe.Add(a, uint32(s+t+v&524224))) = uint8(C)
	if uint32(base.I32_wrap_i64(C)) < uint32(u) {
		goto b
	}
	Fn10056(m, f)
	a = m.M
b:
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ag
	m.G0 = b + 2272
	return
i:
	if x == 0 {
		goto e
	}
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = V
	J = Fn10003(m, b+112)
	a = m.M
	if J == 0 {
		goto e
	}
	goto d
j:
	Fn10017(m, 42, 96824)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	e = base.I32_trunc_sat_f64_u(F)
	goto l
f:
	W = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	Fn9166(m, b+2256, b+48, 97256, b+32, 6114192, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto g
n:
	f = base.I32_trunc_sat_f64_u(ai)
	goto o
h:
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	Fn9166(m, b+2256, b+16, 316048, b, 6114264, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8751(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, p, q, D, E, e, F, c, G, r, s, t, i, H, u, I int64
	var j, v, f, w, J, K, L, N, O, P int64
	var Q, b, R, S, k, g, T, U, V, x, W, X, y, Y, Z, z int32
	var aa, ab, ac, ad, ae, A, B, l int32
	var n, af, ag, d, ah, ai, C, o, aj float64
	h = 0
	Q = m.G0
	b = Q - 176
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h
	p = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = p
	q = 2
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	Fn9147(m, b+160, b+80, b+64)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	n = float64(0)
	S = 0
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	af = *(*float64)(unsafe.Add(a, uint32(b)+160))
	g = k + base.I32_trunc_sat_f64_u(af)
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if T == S {
		c = h
		d = n
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if U == 0 {
		c = h
		d = n
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = *(*int64)(unsafe.Add(a, uint32(k+V)))
	if e == 0 {
		c = h
		d = n
		goto b
	}
	if 18444492273895866367 < uint64(e) {
		goto f
	}
	c = 1
	d = base.F64_reinterpret_i64(e)
b:
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	G = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	Fn8752(m, b+160, b+48)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if base.I32_wrap_i64(r) == 0 {
		goto g
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+160))
	t = r
	C = ah
h:
	i = t
	o = C
i:
	y = base.I32_trunc_sat_f64_u(o)
	if i != 7 {
		goto j
	}
	if y == 0 {
		goto d
	}
j:
	Y = Fn9357(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	z = base.I32_wrap_i64(i)
	if z != 7 {
		goto e
	}
	if Y != y {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
k:
	m.G0 = b + 176
	return
a:
	return
f:
	if e&4398046511104 != 0 {
		x = b + 160
		*(*int64)(unsafe.Add(a, uint32(x)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(x))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		F = *(*int64)(unsafe.Add(a, uint32(b)+168))
		ag = *(*float64)(unsafe.Add(a, uint32(b)+160))
		c = F
		d = ag
		goto b
	}
	c = int64(uint64(e)>>43) & 255
	d = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto b
d:
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(ac) < 2 {
		goto l
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 1 < uint32(ad) {
		goto m
	}
l:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = v
c:
	J = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = d
	B = 0
	l = Fn10106(m, B, 2)
	a = m.M
	L = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	Fn10112(m, l, B, b+16)
	a = m.M
	O = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	Fn10112(m, l, 1, b)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 52
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(l)
	goto k
g:
	Fn9435(m, b+96, base.I32_wrap_i64(c))
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto d
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+96))
	t = s
	C = ai
	goto h
e:
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	H = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	Fn8752(m, b+160, b+32)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if base.I32_wrap_i64(u) != 0 {
		j = u
		goto n
	}
	Fn9435(m, b+160, z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+168))
	j = I
n:
	aj = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if j != 0 {
		i = j
		o = aj
		goto i
	}
	goto d
m:
	ae = *(*int32)(unsafe.Add(a, uint32(g)+4))
	f = *(*int64)(unsafe.Add(a, uint32(k+ae)+8))
	if f == 0 {
		w = 0
		*(*int64)(unsafe.Add(a, uint32(b)+168)) = w
		*(*int64)(unsafe.Add(a, uint32(b)+160)) = w
		goto c
	}
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(b)+168)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+160)) = f
		goto c
	}
	if f&4398046511104 != 0 {
		A = b + 160
		*(*int64)(unsafe.Add(a, uint32(A)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(A))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto c
}
func Fn8764(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aa, b, t, n, ab, ac, ad, j, g, ae, c, u, af, o, v, p int32
	var w, ag, ah, ai, e, aj, d, x, ak, q, y, r, z, al, am, an int32
	var f, ao, ap, aq, ar, as, A, at int32
	var B, C, D, E, k, F, au, G, H, l, I, s, av, J, aw, ax float64
	var ay, az, K, L, N float64
	var O, P, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, Q, h, aK, aL int64
	var aM, R, aN, aO, S, i, aP, aQ, aR, T, U, aS, aT, V, W, X int64
	var aU, aV, aW, aX, Y, aY, aZ, a0, Z, a1, a2, a3 int64
	_, _ = af, ak
	aa = m.G0
	b = aa - 208
	m.G0 = b
	B = *(*float64)(unsafe.Add(a, uint32(l1)))
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	C = *(*float64)(unsafe.Add(a, uint32(l2)))
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if P != 1 {
		goto o
	}
	if O != 1 {
		goto c
	}
	if base.F64_eq(B, C) != 0 {
		goto e
	}
c:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ad != 1 {
		goto g
	}
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aJ
	j = b + 192
	g = b + 16
	ae = m.G0
	c = ae - 32
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	Q = int64(*(*uint32)(unsafe.Add(a, uint32(g)+8)))
	if Q == 1 {
		goto p
	}
	D = float64(0)
q:
	*(*float64)(unsafe.Add(a, uint32(j))) = D
	if Q != 1 {
		goto r
	}
	E = *(*float64)(unsafe.Add(a, uint32(g)))
	h = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = h
	aK = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aM
	u = Fn10151(m, c+16, c)
	a = m.M
	if u != 2 {
		e = u
		goto a
	}
	af = base.B2i32(base.I32_wrap_i64(h) == 2)
	if base.I32_wrap_i64(h) == 2 {
		goto s
	}
	k = E
t:
	if base.I32_wrap_i64(h) == 2 {
		goto u
	}
	R = h
v:
	o = base.I32_wrap_i64(R)
	v = o & -129
	if v != 67 {
		goto h
	}
	if o != 1 {
		goto h
	}
	if base.F64_eq(k, float64(0)) != 0 {
		goto i
	}
	e = 0
a:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	if e != 0 {
		goto w
	}
	F = float64(1)
x:
	*(*float64)(unsafe.Add(a, uint32(j))) = F
r:
	m.G0 = c + 32
	au = *(*float64)(unsafe.Add(a, uint32(b)+192))
	if base.F64_eq(au, float64(0)) != 0 {
		goto g
	}
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aO
	aj = m.G0
	d = aj - 32
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	S = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	if S == 1 {
		goto y
	}
	G = float64(0)
z:
	*(*float64)(unsafe.Add(a, uint32(l0))) = G
	if S != 1 {
		goto A
	}
	H = *(*float64)(unsafe.Add(a, uint32(b)))
	i = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = i
	aP = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(d))) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aR
	x = Fn10151(m, d+16, d)
	a = m.M
	if x != 2 {
		f = x
		goto b
	}
	ak = base.B2i32(base.I32_wrap_i64(i) == 2)
	if base.I32_wrap_i64(i) == 2 {
		goto B
	}
	l = H
C:
	if base.I32_wrap_i64(i) == 2 {
		goto D
	}
	T = i
E:
	q = base.I32_wrap_i64(T)
	y = q & -129
	if y != 67 {
		goto j
	}
	if q != 1 {
		goto j
	}
	if base.F64_eq(l, float64(0)) != 0 {
		goto k
	}
	f = 0
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if f != 0 {
		goto F
	}
	I = float64(1)
G:
	*(*float64)(unsafe.Add(a, uint32(l0))) = I
A:
	m.G0 = d + 32
f:
	m.G0 = b + 208
	return
e:
	s = *(*float64)(unsafe.Add(a, uint32(l1)))
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if U != 1 {
		goto H
	}
	if base.F64_eq(s, float64(0)) != 0 {
		J = s
		goto l
	}
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto f
o:
	t = base.I32_wrap_i64(O)
	n = base.I32_wrap_i64(P)
	if n&-129 != 67 {
		goto I
	}
	if t&-129 == 67 {
		goto J
	}
I:
	if n != t {
		goto c
	}
	if n != 4 {
		goto K
	}
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aD
	ab = Fn10146(m, b+144, b+128)
	a = m.M
	if ab == 0 {
		goto e
	}
	goto c
K:
	if base.I32_trunc_sat_f64_u(B) == base.I32_trunc_sat_f64_u(C) {
		goto e
	}
	goto c
J:
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aH
	ac = Fn10130(m, b+112, b+96)
	a = m.M
	if ac == 0 {
		goto c
	}
	goto e
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto f
p:
	D = float64(1)
	goto q
s:
	k = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(E))
	goto t
i:
	w = base.I32_trunc_sat_f64_u(k)
	if w != 0 {
		goto L
	}
	e = 1
	goto a
h:
	p = 0
	if o != 1 {
		e = p
		goto a
	}
	if v != 67 {
		e = p
		goto a
	}
	if base.F64_ne(k, float64(0)) != 0 {
		e = p
		goto a
	}
	goto i
u:
	R = 1
	goto v
L:
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+w)))
	e = base.B2i32(ai == ag)
	goto a
w:
	F = float64(0)
	goto x
y:
	G = float64(1)
	goto z
B:
	l = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(H))
	goto C
k:
	z = base.I32_trunc_sat_f64_u(l)
	if z != 0 {
		goto M
	}
	f = 1
	goto b
j:
	r = 0
	if q != 1 {
		f = r
		goto b
	}
	if y != 67 {
		f = r
		goto b
	}
	if base.F64_ne(l, float64(0)) != 0 {
		f = r
		goto b
	}
	goto k
D:
	T = 1
	goto E
M:
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	an = *(*int32)(unsafe.Add(a, uint32(am+z)))
	f = base.B2i32(an == al)
	goto b
F:
	I = float64(0)
	goto G
l:
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(V) != 4 {
		goto N
	}
	W = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = W
	X = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = X
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	Fn9067(m, b+192, b+48)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto d
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aX
	Y = int64(*(*uint32)(unsafe.Add(a, uint32(b)+184)))
	if Y == 4 {
		Z = Y
		goto O
	}
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aZ
	Fn9067(m, b+176, b+32)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto d
	}
	a0 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+184)))
	Z = a0
O:
	if base.I32_wrap_i64(Z) != 4 {
		goto n
	}
	a1 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+168)))
	if a1 != 4 {
		goto n
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+160))
	ax = *(*float64)(unsafe.Add(a, uint32(b)+176))
	Fn9010(m, b+192, 3, aw, ax)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto d
	}
	ay = *(*float64)(unsafe.Add(a, uint32(b)+192))
	K = ay
P:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	L = float64(1)
	if base.F64_eq(base.F64_div(L, J), K) != 0 {
		goto Q
	}
	N = float64(0)
R:
	*(*float64)(unsafe.Add(a, uint32(l0))) = N
	goto f
H:
	if base.I32_wrap_i64(U) != 1 {
		goto m
	}
	if base.I32_trunc_sat_f64_u(s) != 0 {
		goto m
	}
	aS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aT
	Fn9067(m, b+192, b+80)
	a = m.M
	ao = m.ExcPending
	if ao == 0 {
		av = *(*float64)(unsafe.Add(a, uint32(b)+192))
		J = av
		goto l
	}
d:
	return
n:
	Fn10017(m, 42, 6552)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	if V == 1 {
		A = l2
		goto S
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a3
	Fn9067(m, b+192, b+64)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto d
	}
	A = b + 192
S:
	az = *(*float64)(unsafe.Add(a, uint32(A)))
	K = base.F64_div(float64(1), az)
	goto P
Q:
	N = L
	goto R
}
func Fn8932(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, A, b, i, e, f, B, C, l, D, g, E, F, n, o, G int32
	var H, j, p, I, q, k, J int32
	var h, r, c, s, K, L, t, d, u, N, O, v, w, P, Q, R int64
	var S, T, U, V, W, X, x, y, Y, Z, aa, ab int64
	var ac, ad float64
	z = 0
	h = 0
	A = m.G0
	b = A - 240
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = i + base.I32_trunc_sat_f64_u(ac)
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == z {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if B != 0 {
		goto f
	}
e:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = r
	g = f
a:
	K = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = L
	if uint32(g) < 4 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 3 < uint32(E) {
		goto h
	}
g:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = t
b:
	N = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = O
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = v
	o = 0
	G = Fn10106(m, o, o)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(G)
	w = 72
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	P = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	Fn9894(m, b+224, b+112, b+96, b+80, b+64)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if j&-129 == 67 {
		goto d
	}
	if j < 6 {
		goto d
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+224))
	p = 0
	if base.B2i32(j == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ad) == p) == p {
		goto i
	}
d:
	Fn10017(m, 42, 58112)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	C = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = *(*int64)(unsafe.Add(a, uint32(i+C)))
	if c == 0 {
		s = 0
		*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
		*(*int64)(unsafe.Add(a, uint32(b)+176)) = s
		g = f
		goto a
	}
	if !(18444492273895866367 < uint64(c)) {
		*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
		g = f
		goto a
	}
	if c&4398046511104 != 0 {
		l = b + 176
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		D = *(*int32)(unsafe.Add(a, uint32(e)))
		g = D
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	g = f
	goto a
h:
	F = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = *(*int64)(unsafe.Add(a, uint32(i+F)+24))
	if d == 0 {
		u = 0
		*(*int64)(unsafe.Add(a, uint32(b)+184)) = u
		*(*int64)(unsafe.Add(a, uint32(b)+176)) = u
		goto b
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
		goto b
	}
	if d&4398046511104 != 0 {
		n = b + 176
		*(*int64)(unsafe.Add(a, uint32(n)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(n))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto b
c:
	return
i:
	q = 0
	k = Fn10106(m, q, 2)
	a = m.M
	W = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = X
	Fn10112(m, k, q, b+48)
	a = m.M
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = x
	y = 4662589008746905600
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	Y = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	Fn9303(m, b+192, b+32, b+16, 1083501751)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = ab
	Fn10112(m, k, 1, b)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(k)
	m.G0 = b + 240
	return
}
func Fn9023(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, ar, b, f, d, h, s, K, as, j, at, g, c, au, L, av int32
	var N, O, t, u, k, P, l, Q, R, S, T, e, n, v, w, x int32
	var U, V, aw, ax, y, W, z, X, o, ay, Y, Z, aa, az, ab, p int32
	var aA, ac, ad, aB, aC, aD, ae, aE, A, aF, aG, aH, B, aI, aJ, af int32
	var aK, aL, aM, q, C, D, E, ag, ah, aN, aO, F, aP, ai, aj, aQ int32
	var ak, al, aR, aS, aT, am, aU, aV, G, aW, aX, aY, H, aZ, a0, an int32
	var a1, a2, a3 int32
	var ao, ap, a4, a5, a6, aq, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int64
	var I int64
	var bh, r, J float64
	i = 0
	ar = m.G0
	b = ar - 128
	m.G0 = b
	ao = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	bh = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = base.I32_trunc_sat_f64_u(bh)
	h = f + d
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_s(s)
	K = f + s
	as = *(*int32)(unsafe.Add(a, uint32(K)+4))
	j = *(*int32)(unsafe.Add(a, uint32(K)))
	at = *(*int32)(unsafe.Add(a, uint32(h)+16))
	g = Fn10106(m, i, (j-at)<<1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ao
	r = base.F64_convert_i32_u(g)
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = r
	c = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if c == i {
		L = i
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(f+c)+4))
	L = au
h:
	if j < 1 {
		e = i
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(f+g)+4))
	N = f + L
	O = j
	t = N
	u = f + as
	k = 0
j:
	ap = *(*int64)(unsafe.Add(a, uint32(u)))
	if ap == -1 {
		l = k
		goto k
	}
	P = k << 3
	*(*int64)(unsafe.Add(a, uint32(f+av+P))) = ap
	if c == 0 {
		goto l
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(N+P))) = a4
l:
	l = k + 1
k:
	Q = 8
	R = O + -1
	if R != 0 {
		O = R
		t = t + Q
		u = u + Q
		k = l
		goto j
	}
	S = 0
	if S < l {
		goto m
	}
	T = S
n:
	e = T
i:
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	v = n + g
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(w) <= uint32(e) {
		y = n
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(x) <= uint32(e) {
		y = n
		goto c
	}
	if uint32(w) < uint32(x) {
		goto o
	}
	U = x
p:
	V = (U - e) << 3
	if V == 0 {
		goto q
	}
	aw = *(*int32)(unsafe.Add(a, uint32(v)+4))
	base.MemoryFill(m, n+aw+e<<3, int32(0), V)
q:
	ax = *(*int32)(unsafe.Add(a, _consts[1]))
	y = ax
c:
	*(*int32)(unsafe.Add(a, uint32(y+g))) = e
	W = -1
	z = j + W
	J = base.F64_convert_i32_s(z)
	if W < z {
		o = z
		goto r
	}
	if base.F64_gt(J, float64(0)) != 0 {
		goto s
	}
	X = 0
t:
	o = X
r:
	if 2147483646 < uint32(o) {
		goto d
	}
	if base.F64_ne(J, base.F64_convert_i32_u(o)) != 0 {
		goto d
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = a6
	Fn10112(m, s, o, b)
	a = m.M
u:
	if -1 < g {
		aa = g
		goto v
	}
	if base.F64_lt(r, float64(0)) != 0 {
		goto w
	}
	Y = 2147483647
x:
	if base.F64_ne(r, r) != 0 {
		goto y
	}
	Z = Y
z:
	aa = Z
v:
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	if d == 0 {
		goto a
	}
	az = 0
	ab = *(*int32)(unsafe.Add(a, _consts[56]))
	if ab == az {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	p = base.I32_wrap_i64(bc)
	if uint32(d) < uint32(ab) {
		goto A
	}
	aA = *(*int32)(unsafe.Add(a, _consts[58]))
	ac = int32(uint32(d) >> 5)
	ad = aA + ac&134217472 + ac&224
	bd = *(*int64)(unsafe.Add(a, uint32(ad)))
	be = *(*int64)(unsafe.Add(a, uint32(ad)+16))
	if bd&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(be^-1) == 0 {
		goto B
	}
A:
	aB = *(*int32)(unsafe.Add(a, _consts[57]))
	aC = 1
	*(*uint8)(unsafe.Add(a, uint32(aB+int32(uint32(d)>>9)))) = uint8(aC)
B:
	if p < 1 {
		goto a
	}
	if uint32(p+-196) < 52 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, _consts[59]))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(aD+int32(uint32(d)>>4)))))
	if ae == p&255 {
		goto a
	}
	if ae == 246 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, _consts[60]))
	A = int32(uint32(d) >> 13)
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE+A))))
	switch aF + -1 {
	case 0:
		goto C
	case 1:
		goto D
	default:
	}
a:
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	C = q + c
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(D) <= uint32(e) {
		F = q
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if uint32(E) <= uint32(e) {
		F = q
		goto e
	}
	if uint32(D) < uint32(E) {
		goto E
	}
	ag = E
F:
	ah = (ag - e) << 3
	if ah == 0 {
		goto G
	}
	aN = *(*int32)(unsafe.Add(a, uint32(C)+4))
	base.MemoryFill(m, q+aN+e<<3, int32(0), ah)
G:
	aO = *(*int32)(unsafe.Add(a, _consts[1]))
	F = aO
e:
	*(*int32)(unsafe.Add(a, uint32(F+c))) = e
	aP = 0
	ai = *(*int32)(unsafe.Add(a, _consts[56]))
	if ai == aP {
		goto b
	}
	aj = int32(uint32(c) >> 4)
	if uint32(c) < uint32(ai) {
		goto H
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[58]))
	ak = int32(uint32(c) >> 5)
	al = aQ + ak&134217472 + ak&224
	bf = *(*int64)(unsafe.Add(a, uint32(al)))
	bg = *(*int64)(unsafe.Add(a, uint32(al)+16))
	if bf&(int64(1)<<(uint(base.I64_extend_i32_u(aj))%64))&(bg^-1) == 0 {
		goto I
	}
H:
	aR = *(*int32)(unsafe.Add(a, _consts[57]))
	aS = 1
	*(*uint8)(unsafe.Add(a, uint32(aR+int32(uint32(c)>>9)))) = uint8(aS)
I:
	aT = *(*int32)(unsafe.Add(a, _consts[59]))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(aT+aj))))
	if am == 72 {
		goto b
	}
	if am == 246 {
		goto b
	}
	aU = 72
	aV = *(*int32)(unsafe.Add(a, _consts[60]))
	G = int32(uint32(c) >> 13)
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV+G))))
	switch aW + -1 {
	case 0:
		goto J
	case 1:
		goto K
	default:
	}
b:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = I
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	m.G0 = b + 128
	return
m:
	T = l
	goto n
o:
	U = w
	goto p
s:
	X = -1
	goto t
d:
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = J
	aq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aq
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aq
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bb
	Fn9292(m, b+80, b+48, b+32, b+16)
	a = m.M
	ay = m.ExcPending
	if ay == 0 {
		goto u
	}
	return
w:
	Y = -2147483648
	goto x
y:
	Z = 0
	goto z
f:
	aM = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*uint8)(unsafe.Add(a, uint32(aM+int32(uint32(d)>>4)))) = uint8(p)
	goto a
D:
	if d&8191 != 0 {
		goto a
	}
	goto f
C:
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[61]))
	B = aH + A*12
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2)))
	if aI&8 == aG {
		af = A
		goto L
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(B)+8))
	af = aJ
L:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	aL = base.I32_rem_u_s(d-af<<13, aK)
	if aL == 0 {
		goto f
	}
	goto a
E:
	ag = D
	goto F
g:
	a3 = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*uint8)(unsafe.Add(a, uint32(a3+int32(uint32(c)>>4)))) = uint8(aU)
	goto b
K:
	if c&8191 != 0 {
		goto b
	}
	goto g
J:
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[61]))
	H = aY + G*12
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(H)+2)))
	if aZ&8 == aX {
		an = G
		goto M
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	an = a0
M:
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	a2 = base.I32_rem_u_s(c-an<<13, a1)
	if a2 == 0 {
		goto g
	}
	goto b
	goto b
}
func Fn9149(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, l, n, f, E, g, o, c, p, q, r, F, G, s, t, u int64
	var H, I, v, J, K, w, L int64
	var N, b, h, x, i, e, O, P, Q, y, R, S, T, z, U, j int32
	var V, W, k, X, Y int32
	var Z, aa, A, B, C, D float64
	d = 0
	N = m.G0
	b = N - 208
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	l = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = l
	n = 2
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	Z = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	h = base.I32_trunc_sat_f64_u(Z)
	x = 2
	Fn10112(m, h, x, b+96)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	e = i + h
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(O) < uint32(x) {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(P) < 2 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = *(*int64)(unsafe.Add(a, uint32(i+Q)+8))
	if uint64(f) < 18444492273895866368 {
		goto a
	}
	if f&4398046511104 == 0 {
		goto f
	}
	y = b + 128
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(y))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	E = *(*int64)(unsafe.Add(a, uint32(b)+136))
	aa = *(*float64)(unsafe.Add(a, uint32(b)+128))
	A = aa
	g = E
g:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	if base.I32_wrap_i64(g) != 6 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if R == 0 {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if S != 0 {
		goto i
	}
h:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = o
b:
	q = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = r
	F = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	Fn9881(m, b+128, b+80, b+64)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+128))
	s = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*float64)(unsafe.Add(a, uint32(l0))) = B
	j = base.I32_wrap_i64(s)
	if j&-129 == 67 {
		goto d
	}
	if j < 6 {
		goto d
	}
	if base.B2i32(j == 7)&base.B2i32(base.I32_trunc_sat_f64_u(B) == 0) != 0 {
		goto d
	}
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	u = 4662782522793394176
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	H = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	Fn9303(m, b+176, b+48, b+32, 931225541)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if 1 < uint64(v+-1) {
		goto j
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+176))
	D = float64(0)
	k = base.F64_gt(C, D) | base.F64_lt(C, D)
e:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_s(k)
	w = 2
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	L = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	Fn10112(m, h, 2, b)
	a = m.M
	m.G0 = b + 208
	return
d:
	Fn10017(m, 42, 5472)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn10017(m, 42, 5400)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	A = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	g = int64(uint64(f)>>43) & 255
	goto g
i:
	T = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = *(*int64)(unsafe.Add(a, uint32(i+T)))
	if c == 0 {
		p = 0
		*(*int64)(unsafe.Add(a, uint32(b)+136)) = p
		*(*int64)(unsafe.Add(a, uint32(b)+128)) = p
		goto b
	}
	if !(18444492273895866367 < uint64(c)) {
		*(*int64)(unsafe.Add(a, uint32(b)+136)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
		goto b
	}
	if c&4398046511104 != 0 {
		z = b + 128
		*(*int64)(unsafe.Add(a, uint32(z)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto b
c:
	return
j:
	if base.B2i32(v == 0) != 0 {
		k = 0
		goto e
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	W = Fn10003(m, b+16)
	a = m.M
	k = W
	goto e
}
func Fn9176(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ae, b, f, af, n, d, ag, o, p, G, H, I, i, A, J, K int32
	var B, q, ah, ai, aj, ak, al, L, N, j, O, r, P, am, Q, s int32
	var an, t, u, R, k, S, T, l, C, ao, D, E, ap, U, V, aq int32
	var ar, as, at, au int32
	var av, g, aw, ax, h, F, W, X, v, c, Y, Z, w, ay, x, e float64
	var az, y float64
	var aA, aB, aa, ab, ac, aC, aD, aE, ad, aF, aG, aH, aI, z int64
	ae = m.G0
	b = ae - 96
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(f+-92) <= 4294967283 {
		goto o
	}
	af = 0
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	av = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = n + base.I32_trunc_sat_f64_u(av)
	ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	p = *(*int32)(unsafe.Add(a, uint32(n+(ag-o)+-4)))
	if p < af {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if -1 < G {
		q = G
		goto c
	}
	if 83 <= uint32(f) {
		goto p
	}
	i = 1
d:
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if -1 < A {
		goto q
	}
	if p < o {
		goto b
	}
	g = base.F64_floor(base.F64_div(base.F64_convert_i32_s(p-o), base.F64_convert_i32_u(i)))
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto i
	}
	B = base.I32_trunc_sat_f64_s(g)
r:
	if -1 < B {
		q = B
		goto c
	}
b:
	Fn10017(m, 42, 52488)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn10017(m, 42, 52456)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ah != 1 {
		goto s
	}
	aw = *(*float64)(unsafe.Add(a, uint32(l2)))
	h = aw
t:
	F = float64(0)
	if base.F64_gt(h, F)|base.F64_lt(h, F) != 1 {
		c = F
		goto f
	}
	if base.F64_eq(base.F64_abs(h), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		v = h
		goto u
	}
	W = float64(0)
	X = base.F64_trunc(h)
	if base.F64_eq(X, W) != 0 {
		c = W
		goto f
	}
	v = X
u:
	if base.F64_ge(v, float64(0)) == 0 {
		goto v
	}
	c = v
f:
	if base.F64_lt(c, float64(0)) != 0 {
		goto w
	}
	if base.F64_ge(c, base.F64_convert_i32_u(q)) == 0 {
		goto x
	}
w:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
j:
	m.G0 = b + 96
	return
p:
	if !(85 <= uint32(f)) {
		i = 2
		goto d
	}
	if !(87 <= uint32(f)) {
		i = 4
		goto d
	}
	if f == 90 {
		goto y
	}
	H = 8
z:
	if f == 89 {
		goto A
	}
	I = H
B:
	i = I
	goto d
y:
	H = 4
	goto z
A:
	I = 2
	goto B
q:
	if p < A*i+o {
		goto b
	}
	q = A
	goto c
i:
	if base.F64_lt(g, float64(0)) != 0 {
		goto C
	}
	J = 2147483647
D:
	if base.F64_ne(g, g) != 0 {
		goto E
	}
	K = J
F:
	B = K
	goto r
C:
	J = -2147483648
	goto D
E:
	K = 0
	goto F
s:
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	Fn9062(m, b+80, b+48)
	a = m.M
	ai = m.ExcPending
	if ai == 0 {
		ax = *(*float64)(unsafe.Add(a, uint32(b)+80))
		h = ax
		goto t
	}
e:
	return
v:
	c = base.F64_add(v, base.F64_convert_i32_u(q))
	goto f
x:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = *(*int32)(unsafe.Add(a, uint32(aj-ak+n+-4)))
	if !(-1 < al) {
		ab = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
		*(*int64)(unsafe.Add(a, uint32(l0))) = ab
		goto j
	}
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto k
	}
	j = base.I32_trunc_sat_f64_s(c)
G:
	if f != 81 {
		goto H
	}
	Y = base.F64_convert_i32_s(j)
	if -1 < j {
		r = j
		goto I
	}
	if base.F64_gt(Y, float64(0)) != 0 {
		goto J
	}
	O = 0
K:
	r = O
I:
	ac = 0
	Z = float64(0)
	if base.F64_ne(Y, base.F64_convert_i32_u(r)) != 0 {
		y = Z
		z = ac
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if P != -1 {
		V = P
		goto L
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aD
	w = float64(0)
	am = 0
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	ay = *(*float64)(unsafe.Add(a, uint32(b)))
	s = Q + base.I32_trunc_sat_f64_u(ay)
	an = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	u = *(*int32)(unsafe.Add(a, uint32(Q+(an-t)+-4)))
	if u < am {
		e = w
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	if -1 < R {
		E = R
		goto l
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+8))
	k = base.I32_wrap_i64(aE)
	if 83 <= k {
		goto M
	}
	l = 1
h:
	C = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if -1 < C {
		goto N
	}
	if u < t {
		e = w
		goto a
	}
	x = base.F64_floor(base.F64_div(base.F64_convert_i32_s(u-t), base.F64_convert_i32_u(l)))
	if base.F64_gt(x, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(x, float64(2.147483648e+09)) == 0 {
		goto m
	}
	D = base.I32_trunc_sat_f64_s(x)
O:
	if D < 0 {
		e = w
		goto a
	}
	E = D
l:
	e = base.F64_convert_i32_u(E)
a:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto n
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto n
	}
	U = base.I32_trunc_sat_f64_s(e)
P:
	V = U
L:
	if uint32(V) <= uint32(r) {
		y = Z
		z = ac
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(n+aq+r)+4)))
	y = base.F64_convert_i32_u(ar)
	z = 1
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*float64)(unsafe.Add(a, uint32(l0))) = y
	goto j
k:
	if base.F64_lt(c, float64(0)) != 0 {
		goto Q
	}
	L = 2147483647
R:
	if base.F64_ne(c, c) != 0 {
		goto S
	}
	N = L
T:
	j = N
	goto G
Q:
	L = -2147483648
	goto R
S:
	N = 0
	goto T
H:
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_s(j)
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aG = *(*int64)(unsafe.Add(a, uint32(l1)))
	aH = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aF
	Fn9290(m, b+80, b+32, b+16)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto e
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+88))
	az = *(*float64)(unsafe.Add(a, uint32(b)+80))
	y = az
	z = aI
	goto g
J:
	O = -1
	goto K
M:
	if !(85 <= uint32(k)) {
		l = 2
		goto h
	}
	if !(87 <= uint32(k)) {
		l = 4
		goto h
	}
	if k == 90 {
		goto U
	}
	S = 8
V:
	if k == 89 {
		goto W
	}
	T = S
X:
	l = T
	goto h
U:
	S = 4
	goto V
W:
	T = 2
	goto X
m:
	ao = Fn10005(m, x)
	a = m.M
	D = ao
	goto O
N:
	if C*l+t <= u {
		E = C
		goto l
	}
	e = w
	goto a
n:
	ap = Fn10005(m, e)
	a = m.M
	U = ap
	goto P
}
func Fn9349(m *base.Module) int32 {
	b := m.M
	var B, a, e, C, D, E, c, d, f, g, h, F, G, H, I, J int32
	var K, L, N, O, i int32
	var j, k, l, n, o, P, p, q, r, s, Q, R, t, u, v, w int64
	var S, T, x, y, U, V, W, X, z, A, Y, Z, aa, ab int64
	_ = J
	B = m.G0
	a = B - 416
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, _consts[62]))
	if e != 0 {
		i = e
		goto b
	}
	C = 0
	D = *(*int32)(unsafe.Add(b, _consts[1]))
	E = int32(*(*uint8)(unsafe.Add(b, _consts[63])))
	c = Fn10049(m, E, 7)
	b = m.M
	d = D + c
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = C
	*(*int64)(unsafe.Add(b, uint32(d))) = 281474977038336
	f = c + 16
	g = 2147483647
	if uint32(f) < uint32(g) {
		goto c
	}
	h = g
d:
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(b, _consts[62])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+400)) = base.F64_convert_i32_u(c)
	j = 4658604378607845376
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = j
	k = 4680801869105201152
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = k
	l = 7
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = l
	n = 195
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = n
	o = 6
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = o
	P = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = k
	Fn9338(m, a+352, a+224, a+208, a+192, 10)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	p = 4679021210024017920
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = p
	q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = q
	r = 4698060525169278976
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = r
	s = 6
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = s
	Q = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = R
	Fn9338(m, a+352, a+176, a+160, a+144, 10)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	t = 4658639562979934208
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = t
	u = 195
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = u
	v = 4680802418861015040
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = v
	w = 6
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = w
	S = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = T
	Fn9338(m, a+352, a+128, a+112, a+96, 10)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = 4635329916471083008
	I = *(*int32)(unsafe.Add(b, _consts[64]))
	if I != 0 {
		goto e
	}
	J = Fn9348(m)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
e:
	x = 6
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = x
	y = 4680767234488926208
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = y
	U = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = x
	Fn9338(m, a+352, a+80, a+64, a+48, 10)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	z = 4676878261861482496
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = z
	A = 195
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = A
	*(*int64)(unsafe.Add(b, uint32(a))) = z
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = A
	Y = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = Z
	aa = *(*int64)(unsafe.Add(b, _consts[65]))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aa
	ab = *(*int64)(unsafe.Add(b, _consts[66]))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ab
	Fn9338(m, a+352, a+32, a+16, a, 2)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(b, _consts[62]))
	i = O
b:
	m.G0 = a + 416
	return i
c:
	h = f
	goto d
a:
	return 0
}
func Fn9428(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var J, ae, af, K, ag, ah, ai, aj, L, ak, al, am, an, ao, d, N int64
	var O, p, ap, aq, ar, as, P int64
	var at, b, Q, R, v, k, au, e, l, av, aw, ax, w, ay, q, x int32
	var f, az, aA, aB, aC, aD, y, aE, aF, aG, aH, S, r, z, g, aI int32
	var aJ, aK, aL, aM, aN, aO, h, n, aP, aQ, aR, A, aS, s, B, i int32
	var aT, aU, aV, aW, aX, C, aY, aZ, a0, a1, o, T, D, a2, t, c int32
	var E, a3, U, u, a4, V, W, a5, a6, a7, X, a8, F, a9, ba, bb int32
	var G, bc, bd, Y, be, bf, bg, bh, Z, aa, bi, H, ab, ac, bj, bk int32
	var bl, ad int32
	var j, bm, I float64
	_, _, _, _, _, _ = aw, aE, aH, aQ, aY, a1
	J = 0
	at = m.G0
	b = at - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = J
	j = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto e
	}
	v = base.I32_trunc_sat_f64_s(j)
k:
	k = v << 2
	if uint32(k) < 8193 {
		goto l
	}
	au = m.G0
	e = au - 32
	m.G0 = e
	l = k
f:
	av = *(*int32)(unsafe.Add(a, _consts[56]))
	if av != 0 {
		goto m
	}
	Fn10023(m)
	a = m.M
	goto f
e:
	if base.F64_lt(j, float64(0)) != 0 {
		goto n
	}
	Q = 2147483647
o:
	if base.F64_ne(j, j) != 0 {
		goto p
	}
	R = Q
q:
	v = R
	goto k
n:
	Q = -2147483648
	goto o
p:
	R = 0
	goto q
b:
	T = 2147483647
	if uint32(o) < uint32(T) {
		goto r
	}
	D = T
s:
	a2 = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	if k == a2 {
		goto t
	}
	base.MemoryFill(m, t+D, int32(0), k)
t:
	bm = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = base.I32_trunc_sat_f64_u(bm)
	E = t + c
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = D
	if c == 0 {
		goto a
	}
	a3 = 0
	U = *(*int32)(unsafe.Add(a, _consts[56]))
	if U == a3 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	u = base.I32_wrap_i64(am)
	if uint32(c) < uint32(U) {
		goto u
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[58]))
	V = int32(uint32(c) >> 5)
	W = a4 + V&134217472 + V&224
	an = *(*int64)(unsafe.Add(a, uint32(W)))
	ao = *(*int64)(unsafe.Add(a, uint32(W)+16))
	if an&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ao^-1) == 0 {
		goto v
	}
u:
	a5 = *(*int32)(unsafe.Add(a, _consts[57]))
	a6 = 1
	*(*uint8)(unsafe.Add(a, uint32(a5+int32(uint32(c)>>9)))) = uint8(a6)
v:
	if u < 1 {
		goto a
	}
	if uint32(u+-196) < 52 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[59]))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(a7+int32(uint32(c)>>4)))))
	if X == u&255 {
		goto a
	}
	if X == 246 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[60]))
	F = int32(uint32(c) >> 13)
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8+F))))
	switch a9 + -1 {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
a:
	bh = *(*int32)(unsafe.Add(a, uint32(E)))
	Z = t + bh
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aa < 1 {
		goto y
	}
	bi = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	H = t + bi
	I = float64(0)
	ab = aa
z:
	d = *(*int64)(unsafe.Add(a, uint32(H)))
	if d == -1 {
		goto A
	}
	if 18444492273895866367 < uint64(d) {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
g:
	N = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	bj = Fn9426(m, b+48)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto h
	}
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_s(bj)
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	as = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn9427(m, b+96, b+32, b+16, b)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto h
	}
A:
	ad = ab + -1
	if ad != 0 {
		H = H + 8
		I = base.F64_add(I, float64(1))
		ab = ad
		goto z
	}
y:
	P = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	m.G0 = b + 128
	return
l:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k+7)>>3))+uint32(_consts[67]))))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(S<<1)+uint32(_consts[68]))))
	z = S * 12
	g = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[69])))
	aI = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[70])))
	if uint32(aI) <= uint32(g) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[69]))) = g + r
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[59]))
	aL = 254
	*(*uint8)(unsafe.Add(a, uint32(aK+int32(uint32(g)>>4)))) = uint8(aL)
	if r == aJ {
		o = g
		goto b
	}
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, aN+g, aM, r)
	o = g
	goto b
D:
	o = y
	goto b
E:
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = aF
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	ah = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(ah) >> 20)
	aG = *(*int32)(unsafe.Add(a, _consts[73]))
	aH = Fn9991(m, aG, 33555012, e)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = e + 32
	goto D
F:
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[69]))) = f + q
	aA = *(*int32)(unsafe.Add(a, _consts[59]))
	aB = -2
	*(*uint8)(unsafe.Add(a, uint32(aA+int32(uint32(f)>>4)))) = uint8(aB)
	if q == 0 {
		y = f
		goto c
	}
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, aD+f, aC, q)
	y = f
	goto c
m:
	aw = 0
	ae = *(*int64)(unsafe.Add(a, _consts[74]))
	af = *(*int64)(unsafe.Add(a, _consts[75]))
	K = ae + af
	ag = Fn10050(m)
	a = m.M
	if K < ag {
		goto G
	}
	*(*int64)(unsafe.Add(a, _consts[74])) = 0
	Fn10051(m, K)
	a = m.M
G:
	if !(uint32(l) < 8193) {
		ax = Fn10052(m, l, 0)
		a = m.M
		y = ax
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l+7)>>3))+uint32(_consts[67]))))
	ay = Fn10048(m, w)
	a = m.M
	if ay == 0 {
		goto E
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[68]))))
	x = w * 12
	f = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[69])))
	az = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[70])))
	if uint32(az) <= uint32(f) {
		l = q
		goto f
	}
	goto F
C:
	aO = m.G0
	h = aO - 32
	m.G0 = h
	n = r
i:
	aP = *(*int32)(unsafe.Add(a, _consts[56]))
	if aP != 0 {
		goto H
	}
	Fn10023(m)
	a = m.M
	goto i
I:
	o = C
	goto b
J:
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = aZ
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	al = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(al) >> 20)
	a0 = *(*int32)(unsafe.Add(a, _consts[73]))
	a1 = Fn9991(m, a0, 33555012, h)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = h + 32
	goto I
K:
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[69]))) = i + s
	aU = *(*int32)(unsafe.Add(a, _consts[59]))
	aV = -2
	*(*uint8)(unsafe.Add(a, uint32(aU+int32(uint32(i)>>4)))) = uint8(aV)
	if s == 0 {
		C = i
		goto d
	}
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, aX+i, aW, s)
	C = i
	goto d
H:
	aQ = 0
	ai = *(*int64)(unsafe.Add(a, _consts[74]))
	aj = *(*int64)(unsafe.Add(a, _consts[75]))
	L = ai + aj
	ak = Fn10050(m)
	a = m.M
	if L < ak {
		goto L
	}
	*(*int64)(unsafe.Add(a, _consts[74])) = 0
	Fn10051(m, L)
	a = m.M
L:
	if !(uint32(n) < 8193) {
		aR = Fn10052(m, n, 0)
		a = m.M
		C = aR
		goto d
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n+7)>>3))+uint32(_consts[67]))))
	aS = Fn10048(m, A)
	a = m.M
	if aS == 0 {
		goto J
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1)+uint32(_consts[68]))))
	B = A * 12
	i = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[69])))
	aT = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[70])))
	if uint32(aT) <= uint32(i) {
		n = s
		goto i
	}
	goto K
r:
	D = o
	goto s
j:
	bg = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*uint8)(unsafe.Add(a, uint32(bg+int32(uint32(c)>>4)))) = uint8(u)
	goto a
x:
	if c&8191 != 0 {
		goto a
	}
	goto j
w:
	ba = 0
	bb = *(*int32)(unsafe.Add(a, _consts[61]))
	G = bb + F*12
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(G)+2)))
	if bc&8 == ba {
		Y = F
		goto M
	}
	bd = *(*int32)(unsafe.Add(a, uint32(G)+8))
	Y = bd
M:
	be = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	bf = base.I32_rem_u_s(c-Y<<13, be)
	if bf == 0 {
		goto j
	}
	goto a
B:
	if d&4398046511104 != 0 {
		ac = b + 96
		*(*int64)(unsafe.Add(a, uint32(ac)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ac))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto g
h:
	return
}
func Fn9501(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aE, b, z, aF, aG, p, aH, Q, q, R, S, T, aI, d, i, aJ int32
	var aK, aL, A, aM, U, B, r, aN, aO, V, aP, aQ, aR, aS, W, X int32
	var C, s, aT, aU, aV, Y, aW, e, j, aX, aY, aZ, D, a0, Z, E int32
	var t, a1, a2, aa, a3, a4, a5, a6, u, ab, ac, F, G, ad, a7, ae int32
	var a8, a9, k, af, ba, l, ag, ah, bb, f, n, bc, bd, be, H, bf int32
	var ai, I, v, bg, bh, aj, bi, bj, bk, bl, ak, al, J, w, bm, bn int32
	var bo, am, bp, g, o, bq, br, bs, K, bt, an, L, x, bu, bv, ao int32
	var bw, bx, by, bz, h, ap, aq, N, ar, y, O, bA, as, at, bB, au int32
	var av, aw, bC, ax, ay int32
	var bD, az, bE, P, c float64
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, aA, bO, bP, bQ, bR, aB, bS int64
	var bT, bU, bV, aC, bW, bX, bY, bZ, aD, b0, b1 int64
	_, _, _, _, _, _, _, _, _, _, _, _ = aK, aP, aS, aY, a3, a6, bd, bi, bl, br, bw, bz
	aE = m.G0
	b = aE - 32
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if z == 7 {
		goto o
	}
	if z == 67 {
		goto p
	}
	if z != 0 {
		goto e
	}
	Fn10017(m, 42, 57344)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	af = k + base.I32_trunc_sat_f64_u(P)
	ba = *(*int32)(unsafe.Add(a, uint32(af)))
	l = ba << 1
	ag = l + 6
	if uint32(ag) < 8193 {
		goto q
	}
	ah = 67
	bb = m.G0
	f = bb - 32
	m.G0 = f
	n = ag
f:
	bc = *(*int32)(unsafe.Add(a, _consts[56]))
	if bc != 0 {
		goto r
	}
	Fn10023(m)
	a = m.M
	goto f
s:
	Fn10017(m, 42, 57344)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bE = *(*float64)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, _consts[1]))
	k = a8
	P = bE
	goto b
e:
	bF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bF&4294967167 != 67 {
		goto t
	}
	bG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bH
u:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l1))) = bL
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	az = *(*float64)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aH != 195 {
		k = p
		P = az
		goto b
	}
	Q = p + base.I32_trunc_sat_f64_u(az)
	q = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = q << 1
	S = R + 6
	if uint32(S) < 8193 {
		goto v
	}
	T = 67
	aI = m.G0
	d = aI - 32
	m.G0 = d
	i = S
g:
	aJ = *(*int32)(unsafe.Add(a, _consts[56]))
	if aJ != 0 {
		goto w
	}
	Fn10023(m)
	a = m.M
	goto g
o:
	bD = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bD) == 0 {
		goto s
	}
	goto e
a:
	return
t:
	bI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bJ
	Fn9072(m, b+16, b)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto u
c:
	ab = p + u
	*(*int32)(unsafe.Add(a, uint32(ab))) = q
	if q == 0 {
		goto x
	}
	ac = 4
	F = ab + ac
	G = Q + ac
	ad = q
y:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(a7)
	ae = ad + -1
	if ae != 0 {
		F = F + 2
		G = G + 1
		ad = ae
		goto y
	}
x:
	k = p
	P = base.F64_convert_i32_u(u)
	goto b
v:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(R+13)>>3))+uint32(_consts[67]))))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(W<<1)+uint32(_consts[68]))))
	C = W * 12
	s = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[69])))
	aT = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[70])))
	if uint32(aT) <= uint32(s) {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[69]))) = s + X
	aU = *(*int32)(unsafe.Add(a, _consts[59]))
	aV = 67
	*(*uint8)(unsafe.Add(a, uint32(aU+int32(uint32(s)>>4)))) = uint8(aV)
	u = s
	goto c
A:
	u = V
	goto c
B:
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = aQ
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	bP = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(bP) >> 20)
	aR = *(*int32)(unsafe.Add(a, _consts[73]))
	aS = Fn9991(m, aR, 33555012, d)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = d + 32
	goto A
C:
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[69]))) = r + U
	aO = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*uint8)(unsafe.Add(a, uint32(aO+int32(uint32(r)>>4)))) = uint8(T)
	V = r
	goto h
w:
	aK = 0
	bM = *(*int64)(unsafe.Add(a, _consts[74]))
	bN = *(*int64)(unsafe.Add(a, _consts[75]))
	aA = bM + bN
	bO = Fn10050(m)
	a = m.M
	if aA < bO {
		goto D
	}
	*(*int64)(unsafe.Add(a, _consts[74])) = 0
	Fn10051(m, aA)
	a = m.M
D:
	if !(uint32(i) < 8193) {
		aL = Fn10052(m, i, T)
		a = m.M
		V = aL
		goto h
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[67]))))
	aM = Fn10048(m, A)
	a = m.M
	if aM == 0 {
		goto B
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1)+uint32(_consts[68]))))
	B = A * 12
	r = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[69])))
	aN = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[70])))
	if uint32(aN) <= uint32(r) {
		i = U
		goto g
	}
	goto C
z:
	Y = 67
	aW = m.G0
	e = aW - 32
	m.G0 = e
	j = X
i:
	aX = *(*int32)(unsafe.Add(a, _consts[56]))
	if aX != 0 {
		goto E
	}
	Fn10023(m)
	a = m.M
	goto i
F:
	u = aa
	goto c
G:
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = a4
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	bT = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(bT) >> 20)
	a5 = *(*int32)(unsafe.Add(a, _consts[73]))
	a6 = Fn9991(m, a5, 33555012, e)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = e + 32
	goto F
H:
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[69]))) = t + Z
	a2 = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*uint8)(unsafe.Add(a, uint32(a2+int32(uint32(t)>>4)))) = uint8(Y)
	aa = t
	goto j
E:
	aY = 0
	bQ = *(*int64)(unsafe.Add(a, _consts[74]))
	bR = *(*int64)(unsafe.Add(a, _consts[75]))
	aB = bQ + bR
	bS = Fn10050(m)
	a = m.M
	if aB < bS {
		goto I
	}
	*(*int64)(unsafe.Add(a, _consts[74])) = 0
	Fn10051(m, aB)
	a = m.M
I:
	if !(uint32(j) < 8193) {
		aZ = Fn10052(m, j, Y)
		a = m.M
		aa = aZ
		goto j
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+7)>>3))+uint32(_consts[67]))))
	a0 = Fn10048(m, D)
	a = m.M
	if a0 == 0 {
		goto G
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[68]))))
	E = D * 12
	t = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[69])))
	a1 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[70])))
	if uint32(a1) <= uint32(t) {
		j = Z
		goto i
	}
	goto H
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(h)
	ap = l + 4
	if ap == 0 {
		goto J
	}
	base.MemoryCopy(m, k+h, af, ap)
J:
	if l < 1 {
		goto K
	}
	aq = 2147483647
	if uint32(h) < uint32(aq) {
		goto L
	}
	N = aq
M:
	ar = N + l
	y = N
N:
	O = k + y
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(O)+4)))
	as = bA & 64512
	if as == 56320 {
		goto O
	}
	if as != 55296 {
		goto P
	}
	at = y + 2
	if ar <= at {
		c = float64(0)
		goto Q
	}
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(O)+6)))
	c = base.F64_convert_i32_u(bB)
Q:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto k
	}
	aw = base.I32_trunc_sat_f64_s(c)
R:
	if aw&-1024 == 56320 {
		ax = at
		goto S
	}
O:
	bC = 65533
	*(*uint16)(unsafe.Add(a, uint32(O)+4)) = uint16(bC)
P:
	ax = y
S:
	ay = ax + 2
	if ay < ar {
		y = ay
		goto N
	}
K:
	m.G0 = b + 32
	return
q:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l+13)>>3))+uint32(_consts[67]))))
	al = int32(*(*uint16)(unsafe.Add(a, uint32(ak<<1)+uint32(_consts[68]))))
	J = ak * 12
	w = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[69])))
	bm = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[70])))
	if uint32(bm) <= uint32(w) {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[69]))) = w + al
	bn = *(*int32)(unsafe.Add(a, _consts[59]))
	bo = 67
	*(*uint8)(unsafe.Add(a, uint32(bn+int32(uint32(w)>>4)))) = uint8(bo)
	h = w
	goto d
U:
	h = aj
	goto d
V:
	bi = 0
	bj = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = bj
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	bX = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(bX) >> 20)
	bk = *(*int32)(unsafe.Add(a, _consts[73]))
	bl = Fn9991(m, bk, 33555012, f)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.G0 = f + 32
	goto U
W:
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[69]))) = v + ai
	bh = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*uint8)(unsafe.Add(a, uint32(bh+int32(uint32(v)>>4)))) = uint8(ah)
	aj = v
	goto l
r:
	bd = 0
	bU = *(*int64)(unsafe.Add(a, _consts[74]))
	bV = *(*int64)(unsafe.Add(a, _consts[75]))
	aC = bU + bV
	bW = Fn10050(m)
	a = m.M
	if aC < bW {
		goto X
	}
	*(*int64)(unsafe.Add(a, _consts[74])) = 0
	Fn10051(m, aC)
	a = m.M
X:
	if !(uint32(n) < 8193) {
		be = Fn10052(m, n, ah)
		a = m.M
		aj = be
		goto l
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n+7)>>3))+uint32(_consts[67]))))
	bf = Fn10048(m, H)
	a = m.M
	if bf == 0 {
		goto V
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(H<<1)+uint32(_consts[68]))))
	I = H * 12
	v = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[69])))
	bg = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[70])))
	if uint32(bg) <= uint32(v) {
		n = ai
		goto f
	}
	goto W
T:
	am = 67
	bp = m.G0
	g = bp - 32
	m.G0 = g
	o = al
m:
	bq = *(*int32)(unsafe.Add(a, _consts[56]))
	if bq != 0 {
		goto Y
	}
	Fn10023(m)
	a = m.M
	goto m
Z:
	h = ao
	goto d
aa:
	bw = 0
	bx = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = bx
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	b1 = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(b1) >> 20)
	by = *(*int32)(unsafe.Add(a, _consts[73]))
	bz = Fn9991(m, by, 33555012, g)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = g + 32
	goto Z
ab:
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[69]))) = x + an
	bv = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*uint8)(unsafe.Add(a, uint32(bv+int32(uint32(x)>>4)))) = uint8(am)
	ao = x
	goto n
Y:
	br = 0
	bY = *(*int64)(unsafe.Add(a, _consts[74]))
	bZ = *(*int64)(unsafe.Add(a, _consts[75]))
	aD = bY + bZ
	b0 = Fn10050(m)
	a = m.M
	if aD < b0 {
		goto ac
	}
	*(*int64)(unsafe.Add(a, _consts[74])) = 0
	Fn10051(m, aD)
	a = m.M
ac:
	if !(uint32(o) < 8193) {
		bs = Fn10052(m, o, am)
		a = m.M
		ao = bs
		goto n
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[67]))))
	bt = Fn10048(m, K)
	a = m.M
	if bt == 0 {
		goto aa
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(K<<1)+uint32(_consts[68]))))
	L = K * 12
	x = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[69])))
	bu = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[70])))
	if uint32(bu) <= uint32(x) {
		o = an
		goto m
	}
	goto ab
L:
	N = h
	goto M
k:
	if base.F64_lt(c, float64(0)) != 0 {
		goto ad
	}
	au = 2147483647
ae:
	if base.F64_ne(c, c) != 0 {
		goto af
	}
	av = au
ag:
	aw = av
	goto R
ad:
	au = -2147483648
	goto ae
af:
	av = 0
	goto ag
}
func Fn9619(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var av, b, x, aw, ax, o, ay, O, p, P, Q, R, az, h, k, aA int32
	var aB, aC, y, aD, S, z, q, aE, aF, T, aG, aH, aI, aJ, U, V int32
	var A, r, aK, aL, aM, W, aN, i, l, aO, aP, aQ, B, aR, X, C int32
	var s, aS, aT, Y, aU, aV, aW, aX, t, Z, aa, D, E, ab, aY, ac int32
	var aZ, a0, n, F, c, ad, G, H, f, d, ae, I, J, e, af, g int32
	var j, ag, ah, ai, a1, K, u, aj, a2, ak, al, L, v, a3, a4, a5 int32
	var a6, w, am, an, ao, ap, aq int32
	var a7, ar, as, a8, N, a9 float64
	var ba, bb, bc, bd, be, bf, bg, bh, bi, at, bj, bk, bl, bm, au, bn int64
	var bo, bp, bq int64
	_, _, _, _, _, _ = aB, aG, aJ, aP, aU, aX
	av = m.G0
	b = av - 48
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if x == 7 {
		goto m
	}
	if x == 67 {
		goto n
	}
	if x != 0 {
		goto g
	}
	Fn10017(m, 42, 55520)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	F = base.I32_trunc_sat_f64_u(N)
	c = *(*int32)(unsafe.Add(a, uint32(n+F)))
	if 1 <= c {
		goto o
	}
	g = 0
	j = c
c:
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bq
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	a9 = *(*float64)(unsafe.Add(a, uint32(b)))
	ah = base.I32_trunc_sat_f64_u(a9)
	ai = ag + ah
	if g != 0 {
		goto p
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if j == a1 {
		aq = ah
		goto q
	}
p:
	K = j - g
	u = K << 1
	aj = u + 6
	if uint32(aj) < 8193 {
		goto r
	}
	a2 = Fn10019(m, aj, 67)
	a = m.M
	w = a2
h:
	am = ag + w
	if u == 0 {
		goto s
	}
	an = 4
	base.MemoryCopy(m, am+an, ai+g<<1+an, u)
s:
	ao = 0
	if ao < K {
		goto t
	}
	ap = ao
u:
	*(*int32)(unsafe.Add(a, uint32(am))) = ap
	aq = w
q:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(aq)
	m.G0 = b + 48
	return
v:
	Fn10017(m, 42, 55520)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aZ = *(*int32)(unsafe.Add(a, _consts[1]))
	a8 = *(*float64)(unsafe.Add(a, uint32(l1)))
	n = aZ
	N = a8
	goto e
g:
	ba = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ba&4294967167 != 67 {
		goto w
	}
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bc
x:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l1))) = bg
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	ar = *(*float64)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ay != 195 {
		n = o
		N = ar
		goto e
	}
	O = o + base.I32_trunc_sat_f64_u(ar)
	p = *(*int32)(unsafe.Add(a, uint32(O)))
	P = p << 1
	Q = P + 6
	if uint32(Q) < 8193 {
		goto y
	}
	R = 67
	az = m.G0
	h = az - 32
	m.G0 = h
	k = Q
i:
	aA = *(*int32)(unsafe.Add(a, _consts[56]))
	if aA != 0 {
		goto z
	}
	Fn10023(m)
	a = m.M
	goto i
m:
	a7 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(a7) == 0 {
		goto v
	}
	goto g
d:
	return
w:
	bd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = be
	Fn9072(m, b+32, b+16)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto d
	}
	goto x
f:
	Z = o + t
	*(*int32)(unsafe.Add(a, uint32(Z))) = p
	if p == 0 {
		goto A
	}
	aa = 4
	D = Z + aa
	E = O + aa
	ab = p
B:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(aY)
	ac = ab + -1
	if ac != 0 {
		D = D + 2
		E = E + 1
		ab = ac
		goto B
	}
A:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 67
	as = base.F64_convert_i32_u(t)
	*(*float64)(unsafe.Add(a, uint32(l1))) = as
	n = o
	N = as
	goto e
y:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(P+13)>>3))+uint32(_consts[67]))))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(U<<1)+uint32(_consts[68]))))
	A = U * 12
	r = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[69])))
	aK = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[70])))
	if uint32(aK) <= uint32(r) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[69]))) = r + V
	aL = *(*int32)(unsafe.Add(a, _consts[59]))
	aM = 67
	*(*uint8)(unsafe.Add(a, uint32(aL+int32(uint32(r)>>4)))) = uint8(aM)
	t = r
	goto f
D:
	t = T
	goto f
E:
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = aH
	*(*int32)(unsafe.Add(a, uint32(h))) = k
	bk = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(bk) >> 20)
	aI = *(*int32)(unsafe.Add(a, _consts[73]))
	aJ = Fn9991(m, aI, 33555012, h)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = h + 32
	goto D
F:
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[69]))) = q + S
	aF = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*uint8)(unsafe.Add(a, uint32(aF+int32(uint32(q)>>4)))) = uint8(R)
	T = q
	goto j
z:
	aB = 0
	bh = *(*int64)(unsafe.Add(a, _consts[74]))
	bi = *(*int64)(unsafe.Add(a, _consts[75]))
	at = bh + bi
	bj = Fn10050(m)
	a = m.M
	if at < bj {
		goto G
	}
	*(*int64)(unsafe.Add(a, _consts[74])) = 0
	Fn10051(m, at)
	a = m.M
G:
	if !(uint32(k) < 8193) {
		aC = Fn10052(m, k, R)
		a = m.M
		T = aC
		goto j
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k+7)>>3))+uint32(_consts[67]))))
	aD = Fn10048(m, y)
	a = m.M
	if aD == 0 {
		goto E
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[68]))))
	z = y * 12
	q = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[69])))
	aE = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[70])))
	if uint32(aE) <= uint32(q) {
		k = S
		goto i
	}
	goto F
C:
	W = 67
	aN = m.G0
	i = aN - 32
	m.G0 = i
	l = V
k:
	aO = *(*int32)(unsafe.Add(a, _consts[56]))
	if aO != 0 {
		goto H
	}
	Fn10023(m)
	a = m.M
	goto k
I:
	t = Y
	goto f
J:
	aU = 0
	aV = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(i+16))) = aV
	*(*int32)(unsafe.Add(a, uint32(i))) = l
	bo = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = int64(uint64(bo) >> 20)
	aW = *(*int32)(unsafe.Add(a, _consts[73]))
	aX = Fn9991(m, aW, 33555012, i)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.G0 = i + 32
	goto I
K:
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[69]))) = s + X
	aT = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*uint8)(unsafe.Add(a, uint32(aT+int32(uint32(s)>>4)))) = uint8(W)
	Y = s
	goto l
H:
	aP = 0
	bl = *(*int64)(unsafe.Add(a, _consts[74]))
	bm = *(*int64)(unsafe.Add(a, _consts[75]))
	au = bl + bm
	bn = Fn10050(m)
	a = m.M
	if au < bn {
		goto L
	}
	*(*int64)(unsafe.Add(a, _consts[74])) = 0
	Fn10051(m, au)
	a = m.M
L:
	if !(uint32(l) < 8193) {
		aQ = Fn10052(m, l, W)
		a = m.M
		Y = aQ
		goto l
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l+7)>>3))+uint32(_consts[67]))))
	aR = Fn10048(m, B)
	a = m.M
	if aR == 0 {
		goto J
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[68]))))
	C = B * 12
	s = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[69])))
	aS = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[70])))
	if uint32(aS) <= uint32(s) {
		l = X
		goto k
	}
	goto K
o:
	ad = 2147483647
	if uint32(F) < uint32(ad) {
		goto M
	}
	G = ad
N:
	H = G + n + 4
	f = 0
O:
	d = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	if d == 65279 {
		goto a
	}
	if d == 12288 {
		goto a
	}
	if d == 8287 {
		goto a
	}
	if d == 8239 {
		goto a
	}
	if d&65534 == 8232 {
		goto a
	}
	if uint32((d+-8192)&65535) < 11 {
		goto a
	}
	if d == 5760 {
		goto a
	}
	if uint32((d+-9)&65535) < 5 {
		goto a
	}
	if d&65407 != 32 {
		goto P
	}
a:
	ae = f + 1
	if c != ae {
		H = H + 2
		f = ae
		goto O
	}
	g = c
	j = c
	goto c
M:
	G = F
	goto N
P:
	if c <= f {
		g = f
		j = c
		goto c
	}
	I = G + c<<1 + n + 2
	J = c
Q:
	e = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	if e == 65279 {
		goto b
	}
	if e == 12288 {
		goto b
	}
	if e == 8287 {
		goto b
	}
	if e == 8239 {
		goto b
	}
	if e&65534 == 8232 {
		goto b
	}
	if uint32((e+-8192)&65535) < 11 {
		goto b
	}
	if e == 5760 {
		goto b
	}
	if uint32((e+-9)&65535) < 5 {
		goto b
	}
	if e&65407 != 32 {
		g = f
		j = J
		goto c
	}
b:
	af = J + -1
	if f < af {
		I = I + -2
		J = af
		goto Q
	}
	g = f
	j = f
	goto c
r:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u+13)>>3))+uint32(_consts[67]))))
	al = int32(*(*uint16)(unsafe.Add(a, uint32(ak<<1)+uint32(_consts[68]))))
	L = ak * 12
	v = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[69])))
	a3 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[70])))
	if !(uint32(a3) <= uint32(v)) {
		*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[69]))) = v + al
		a4 = *(*int32)(unsafe.Add(a, _consts[59]))
		a5 = 67
		*(*uint8)(unsafe.Add(a, uint32(a4+int32(uint32(v)>>4)))) = uint8(a5)
		w = v
		goto h
	}
	a6 = Fn10019(m, al, 67)
	a = m.M
	w = a6
	goto h
t:
	ap = K
	goto u
}
func Fn9682(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, b, v, w, x, e, i, y, z, A, B, C, D, E, F, G int32
	var H, I int32
	var d, J, K, j, k, L, N, O, P, Q, R, S, T, U, f, V int64
	var l, W, X, Y, Z, n, aa, ab int64
	var ac, c, o, p, ad, q, r, s, g, t, h float64
	u = m.G0
	b = u - 2256
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(v-(b+176)) < 131073 {
		goto e
	}
	Fn8678(m, b+176)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = x + base.I32_trunc_sat_f64_u(ac)
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = float64(0)
i:
	if i != 72 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	p = base.F64_convert_i32_u(y)
k:
	if base.F64_lt(c, p) != 0 {
		goto f
	}
l:
	h = float64(1)
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = b + 2256
	return
a:
	return
m:
	h = float64(0)
	goto g
f:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = c
	if i != 195 {
		goto c
	}
	if base.F64_ge(c, float64(0)) == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if base.F64_lt(c, base.F64_convert_i32_s(C)) == 0 {
		goto c
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(c))+4)))
	q = base.F64_convert_i32_u(D)
	f = 1
n:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	V = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V
	Fn9680(m, b+2240, b+48)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	if 1 < uint64(l+-1) {
		goto o
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	s = float64(0)
	if base.F64_gt(r, s)|base.F64_lt(r, s) != 1 {
		goto d
	}
b:
	c = base.F64_add(c, float64(1))
	goto i
p:
	L = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = P
	A = Fn10149(m, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != -1 {
		goto l
	}
	goto f
j:
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = K
	Fn9872(m, b+2240, b+128)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	j = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = o
	k = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = k
	if j != k {
		goto p
	}
	p = o
	goto k
c:
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	Fn9869(m, b+2240, b+80, b+64)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	ad = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	q = ad
	f = U
	goto n
h:
	goto m
d:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	Fn9681(m, b+2240, b+16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	if 1 < uint64(n+-1) {
		goto q
	}
	g = float64(0)
	t = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	if base.F64_gt(t, g)|base.F64_lt(t, g) != 1 {
		h = g
		goto g
	}
	goto b
o:
	if l == 0 {
		goto d
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = X
	G = Fn10003(m, b+32)
	a = m.M
	if G != 0 {
		goto b
	}
	goto d
q:
	if n == 0 {
		goto h
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b))) = ab
	I = Fn10003(m, b)
	a = m.M
	if I == 0 {
		goto h
	}
	goto b
	goto b
}
func Fn10085(m *base.Module, l0 int32) int32 {
	a := m.M
	var aH, b, aI, aJ, W, X, aK, q, aL, aM, Y, aN, aO, x, aP, aQ int32
	var aR, y, aS, aT, Z, aU, aV, aW, aX, aY, aa, h, aZ, a0, ab, i int32
	var z, a1, A, j, B, ac, r, s, ad, a2, a3, C, ae, k, t, D int32
	var a4, af, E, ag, ah, ai, u, F, aj, a5, G, l, H, d, a6, a7 int32
	var a8, I, ak, a9, ba, n, J, K, e, bb, bc, bd, L, al, be, bf int32
	var N, O, bg, am, an, f, bh, bi, bj, P, ao, bk, bl, Q, R, ap int32
	var o, v, aq, ar, bm, as, bn, at, bo, bp, bq, au, br, av, aw, bs int32
	var S int32
	var bt, bu, w, bv, ax, bw, c, bx, ay, az, by, aA, bz, bA, bB, aB int64
	var bC, bD, aC, bE, bF, bG, bH, aD, bI, bJ int64
	var bK, aE, g, T, U, aF, p, aG, V, bL, bM float64
	_, _ = bm, br
	aH = m.G0
	b = aH - 64
	m.G0 = b
	if l0 < 1 {
		goto h
	}
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[58]))
	W = int32(uint32(l0) >> 5)
	bt = *(*int64)(unsafe.Add(a, uint32(aJ+W&67108608+W&224)))
	X = int32(uint32(l0) >> 4)
	if int64(uint64(bt)>>(uint(base.I64_extend_i32_u(X))%64))&1 == 0 {
		S = aI
		goto c
	}
	if 1 <= l0 {
		goto t
	}
u:
	Y = 0
	aN = *(*int32)(unsafe.Add(a, _consts[56]))
	if aN == Y {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, _consts[60]))
	x = int32(uint32(l0) >> 13)
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO+x))))
	switch aP + -1 {
	case 0:
		goto v
	case 1:
		goto w
	default:
	}
b:
	aY = 0
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(aa+l0)))
	aZ = *(*int32)(unsafe.Add(a, _consts[76]))
	if aZ == aY {
		s = Y
		goto x
	}
	a0 = 0
	ab = *(*int32)(unsafe.Add(a, _consts[77]))
	if uint32(h) < uint32(ab) {
		goto y
	}
	i = ab
z:
	if uint32(h) < uint32(i) {
		goto A
	}
	z = h
B:
	a1 = *(*int32)(unsafe.Add(a, _consts[58]))
	A = l0 + i<<4 + aa + 16
	j = i
C:
	if z != j {
		goto D
	}
	r = z
i:
	*(*int32)(unsafe.Add(a, _consts[77])) = r
	s = r
x:
	if uint32(h) <= uint32(s) {
		goto h
	}
	ad = 0
E:
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[1]))
	C = l0 + s<<4 + 16
	ae = h - s
	k = a2
	t = a3
F:
	D = t + C
	c = *(*int64)(unsafe.Add(a, uint32(D+-8)))
	if 18444492273895866367 < uint64(c) {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 1
	a4 = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	ah = a4
	ai = 1
	T = base.F64_reinterpret_i64(c)
H:
	u = ah
	F = ai
	U = T
	aF = T
I:
	aj = base.I32_trunc_sat_f64_s(aF)
	if aj < 1 {
		G = u
		l = F
		p = U
		goto j
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[56]))
	if uint32(aj) < uint32(a5) {
		K = u
		goto J
	}
	G = u
	l = F
	p = U
j:
	H = 1
	if uint32(l) < 3 {
		n = H
		goto a
	}
	if l != 4 {
		aG = p
		goto K
	}
	if base.F64_lt(p, float64(2.251799813685248e+15)) != 0 {
		n = H
		goto a
	}
	aG = base.F64_add(p, float64(-2.251799813685248e+15))
K:
	d = base.I32_trunc_sat_f64_s(aG)
	if d == 0 {
		n = H
		goto a
	}
	if d < 1 {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[56]))
	if uint32(a6) <= uint32(d) {
		goto k
	}
	a7 = Fn10063(m, d, l)
	a = m.M
	J = a7
l:
	if J == 0 {
		o = k
		v = t
		goto d
	}
	K = G
J:
	if K == 0 {
		o = k
		v = t
		goto d
	}
	V = base.F64_convert_i32_u(K)
	e = base.I32_trunc_sat_f64_s(V)
	if e == 0 {
		N = 1
		goto e
	}
	if e < 1 {
		goto m
	}
	bb = *(*int32)(unsafe.Add(a, _consts[56]))
	if uint32(bb) <= uint32(e) {
		goto m
	}
	bc = Fn10063(m, e, 7)
	a = m.M
	O = bc
n:
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = V
	aC = 7
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aC
	bE = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = bG
	bL = *(*float64)(unsafe.Add(a, uint32(b)))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn10067(m, bL, bg)
	a = m.M
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	if O != 0 {
		o = k
		v = am
		goto d
	}
	an = 1
	f = base.I32_trunc_sat_f64_s(V)
	if f == 0 {
		Q = an
		goto f
	}
	if f < 1 {
		goto o
	}
	bh = *(*int32)(unsafe.Add(a, _consts[56]))
	if uint32(bh) <= uint32(f) {
		goto o
	}
	bi = Fn10063(m, f, 7)
	a = m.M
	R = bi
p:
	if R != 0 {
		goto L
	}
	ap = k
M:
	o = ap
	v = am
d:
	aq = ae + -1
	if aq != 0 {
		C = C + 16
		ae = aq
		k = o
		t = v
		goto F
	}
	if o == 0 {
		S = ad
		goto c
	}
q:
	ar = *(*int32)(unsafe.Add(a, _consts[78]))
	if ar < 1 {
		goto N
	}
	bm = 0
	as = ar + -1
	*(*int32)(unsafe.Add(a, _consts[78])) = as
	bn = *(*int32)(unsafe.Add(a, _consts[79]))
	at = bn + as<<3
	bo = *(*int32)(unsafe.Add(a, uint32(at)))
	bp = *(*int32)(unsafe.Add(a, uint32(at)+4))
	Fn10076(m, bo, bp)
	a = m.M
	goto q
c:
	m.G0 = b + 64
	return S
h:
	S = 0
	goto c
t:
	aK = *(*int32)(unsafe.Add(a, _consts[58]))
	q = aK + int32(uint32(l0)>>5)&67108832
	bu = *(*int64)(unsafe.Add(a, uint32(q)))
	w = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(l0)>>4))) % 64)
	if bu&w == 0 {
		goto g
	}
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[76]))
	if aM == aL {
		goto O
	}
	bv = *(*int64)(unsafe.Add(a, uint32(q)+16))
	if bv&w == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[80])) = 1
O:
	ax = *(*int64)(unsafe.Add(a, uint32(q)+8))
	if ax&w != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = ax | w
g:
	goto u
r:
	aW = *(*int32)(unsafe.Add(a, _consts[59]))
	aX = 252
	*(*uint8)(unsafe.Add(a, uint32(aW+X))) = uint8(aX)
	goto b
w:
	if l0&8191 != 0 {
		goto b
	}
	goto r
v:
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[61]))
	y = aR + x*12
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	if aS&8 == aQ {
		Z = x
		goto P
	}
	aT = *(*int32)(unsafe.Add(a, uint32(y)+8))
	Z = aT
P:
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	aV = base.I32_rem_u_s(l0-Z<<13, aU)
	if aV == 0 {
		goto r
	}
	goto b
y:
	i = a0
	goto z
A:
	z = i
	goto B
Q:
	r = j
	goto i
D:
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B < 1 {
		r = j
		goto i
	}
	ac = int32(uint32(B) >> 5)
	bw = *(*int64)(unsafe.Add(a, uint32(a1+ac&67108608+ac&224)+16))
	if int64(uint64(bw)>>(uint(base.I64_extend_i32_u(int32(uint32(B)>>4)))%64))&1 == 0 {
		A = A + 16
		j = j + 1
		goto C
	}
	goto Q
R:
	if base.F64_lt(g, float64(2.251799813685248e+15)) != 0 {
		G = E
		l = 4
		p = g
		goto j
	}
	u = E
	F = 4
	U = g
	aF = base.F64_add(g, float64(-2.251799813685248e+15))
	goto I
G:
	if c&4398046511104 == 0 {
		goto S
	}
	af = b + 48
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(af))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
	bx = *(*int64)(unsafe.Add(a, uint32(b)+56))
	bK = *(*float64)(unsafe.Add(a, uint32(b)+48))
	g = bK
	az = bx
T:
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	ag = base.I32_wrap_i64(az)
	if ag == 4 {
		goto R
	}
	ah = E
	ai = ag
	T = g
	goto H
S:
	ay = int64(uint64(c)>>43) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	aE = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = aE
	g = aE
	az = ay
	goto T
a:
	J = n
	goto l
k:
	a8 = *(*int32)(unsafe.Add(a, _consts[58]))
	I = a8 + int32(uint32(d)>>5)&134217696
	by = *(*int64)(unsafe.Add(a, uint32(I)))
	ak = int32(uint32(d) >> 4)
	aA = int64(1) << (uint(base.I64_extend_i32_u(ak)) % 64)
	if by&aA == 0 {
		n = 0
		goto a
	}
	a9 = 0
	ba = *(*int32)(unsafe.Add(a, _consts[76]))
	if ba == a9 {
		goto U
	}
	bz = *(*int64)(unsafe.Add(a, uint32(I)+16))
	if base.B2i32(bz&aA == 0) != 0 {
		J = 1
		goto l
	}
U:
	bA = *(*int64)(unsafe.Add(a, uint32(I)+8))
	n = base.I32_wrap_i64(int64(uint64(bA)>>(uint(base.I64_extend_i32_u(ak&63))%64))) & 1
	goto a
e:
	O = N
	goto n
m:
	bd = *(*int32)(unsafe.Add(a, _consts[58]))
	L = bd + int32(uint32(e)>>5)&134217696
	bB = *(*int64)(unsafe.Add(a, uint32(L)))
	al = int32(uint32(e) >> 4)
	aB = int64(1) << (uint(base.I64_extend_i32_u(al)) % 64)
	if bB&aB == 0 {
		N = 0
		goto e
	}
	be = 0
	bf = *(*int32)(unsafe.Add(a, _consts[76]))
	if bf == be {
		goto V
	}
	bC = *(*int64)(unsafe.Add(a, uint32(L)+16))
	if base.B2i32(bC&aB == 0) != 0 {
		O = 1
		goto n
	}
V:
	bD = *(*int64)(unsafe.Add(a, uint32(L)+8))
	N = base.I32_wrap_i64(int64(uint64(bD)>>(uint(base.I64_extend_i32_u(al&63))%64))) & 1
	goto e
f:
	R = Q
	goto p
o:
	bj = *(*int32)(unsafe.Add(a, _consts[58]))
	P = bj + int32(uint32(f)>>5)&134217696
	bH = *(*int64)(unsafe.Add(a, uint32(P)))
	ao = int32(uint32(f) >> 4)
	aD = int64(1) << (uint(base.I64_extend_i32_u(ao)) % 64)
	if bH&aD == 0 {
		Q = 0
		goto f
	}
	bk = 0
	bl = *(*int32)(unsafe.Add(a, _consts[76]))
	if bl == bk {
		goto W
	}
	bI = *(*int64)(unsafe.Add(a, uint32(P)+16))
	if base.B2i32(bI&aD == 0) != 0 {
		R = 1
		goto p
	}
W:
	bJ = *(*int64)(unsafe.Add(a, uint32(P)+8))
	Q = base.I32_wrap_i64(int64(uint64(bJ)>>(uint(base.I64_extend_i32_u(ao&63))%64))) & 1
	goto f
L:
	ap = an
	goto M
s:
	ad = 1
	goto E
N:
	bq = 0
	au = *(*int32)(unsafe.Add(a, _consts[81]))
	if au == bq {
		goto s
	}
	br = 0
	*(*int32)(unsafe.Add(a, _consts[81])) = au + -1
	av = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, _consts[82])) = (av + 1) & 15
	aw = av << 4
	bM = *(*float64)(unsafe.Add(a, uint32(aw)+uint32(_consts[83])))
	bs = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[84])))
	Fn10067(m, bM, bs)
	a = m.M
	goto q
	goto s
}
func Fn17954(m *base.Module, l0 float64) float64 {
	u := m.M
	var P, f, Q, R, v, w int32
	var l, n, x, j, y int64
	var z, g, h, A, a, B, C, k, D, E, F, G, o, p, H, q float64
	var c, i, I, b, r, e, s, J, K, L, N, O, t, d float64
	P = m.G0
	f = P - 16
	m.G0 = f
	l = base.I64_reinterpret_f64(l0)
	n = int64(uint64(l)>>32) & 2147483647
	if 1072243195 < uint64(n) {
		if 2146435071 < uint64(n) {
			d = base.F64_sub(l0, l0)
		} else {
			Q = Fn17955(m, l0, f)
			u = m.M
			o = *(*float64)(unsafe.Add(u, uint32(f)+8))
			p = *(*float64)(unsafe.Add(u, uint32(f)))
			j = base.I64_reinterpret_f64(p)
			R = base.B2i32(4604249089280835584 < uint64(j&9223372002495037440))
			if 4604249089280835584 < uint64(j&9223372002495037440) {
				if j < 0 {
					H = base.F64_neg(o)
				} else {
					H = o
				}
				q = float64(0)
				c = base.F64_add(base.F64_sub(float64(0.7853981633974483), base.F64_abs(p)), base.F64_sub(float64(3.061616997868383e-17), H))
				v = base.I32_wrap_i64(int64(uint64(j) >> 63))
			} else {
				q = o
				c = p
				v = 0
			}
			w = Q & 1
			i = base.F64_mul(c, c)
			I = base.F64_mul(c, i)
			b = base.F64_mul(i, i)
			r = base.F64_add(base.F64_mul(I, float64(0.3333333333333341)), base.F64_add(q, base.F64_mul(i, base.F64_add(q, base.F64_mul(I, base.F64_add(base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(-1.8558637485527546e-05)), float64(7.817944429395571e-05))), float64(0.0005880412408202641))), float64(0.0035920791075913124))), float64(0.021869488294859542))), float64(0.13333333333320124)), base.F64_mul(i, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(2.590730518636337e-05)), float64(7.140724913826082e-05))), float64(0.0002464631348184699))), float64(0.0014562094543252903))), float64(0.0088632398235993))), float64(0.05396825397622605)))))))))
			e = base.F64_add(c, r)
			if R == 0 {
				if w == 0 {
					d = e
				} else {
					N = base.F64_div(float64(-1), e)
					y = -4294967296
					O = base.F64_reinterpret_i64(base.I64_reinterpret_f64(e) & y)
					t = base.F64_reinterpret_i64(base.I64_reinterpret_f64(N) & y)
					d = base.F64_add(base.F64_mul(N, base.F64_add(base.F64_add(base.F64_mul(O, t), float64(1)), base.F64_mul(base.F64_sub(r, base.F64_sub(O, c)), t))), t)
				}
			} else {
				if w != 0 {
					s = float64(-1)
				} else {
					s = float64(1)
				}
				J = base.F64_add(c, base.F64_sub(r, base.F64_div(base.F64_mul(e, e), base.F64_add(s, e))))
				K = base.F64_sub(s, base.F64_add(J, J))
				if v&1 != 0 {
					L = base.F64_neg(K)
				} else {
					L = K
				}
				d = L
			}
		}
	} else {
		if uint64(n) < 1044381696 {
			d = l0
		} else {
			z = base.F64_add(base.F64_sub(float64(0.7853981633974483), base.F64_abs(l0)), float64(3.061616997868383e-17))
			x = l & 9223372002495037440
			if 4604249089280835584 < uint64(x) {
				g = z
			} else {
				g = l0
			}
			h = base.F64_mul(g, g)
			A = base.F64_mul(g, h)
			a = base.F64_mul(h, h)
			B = float64(0)
			C = base.F64_add(base.F64_mul(A, float64(0.3333333333333341)), base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(A, base.F64_add(base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(-1.8558637485527546e-05)), float64(7.817944429395571e-05))), float64(0.0005880412408202641))), float64(0.0035920791075913124))), float64(0.021869488294859542))), float64(0.13333333333320124)), base.F64_mul(h, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(2.590730518636337e-05)), float64(7.140724913826082e-05))), float64(0.0002464631348184699))), float64(0.0014562094543252903))), float64(0.0088632398235993))), float64(0.05396825397622605))))), B)), B))
			k = base.F64_add(g, C)
			if uint64(x) < 4604249089280835585 {
				d = k
			} else {
				D = float64(1)
				E = base.F64_add(z, base.F64_sub(C, base.F64_div(base.F64_mul(k, k), base.F64_add(k, D))))
				F = base.F64_sub(D, base.F64_add(E, E))
				if l < 0 {
					G = base.F64_neg(F)
				} else {
					G = F
				}
				d = G
			}
		}
	}
	m.G0 = f + 16
	return d
}
