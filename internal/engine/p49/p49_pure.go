package p49

import (
	base "github.com/rin2yh/goreact/internal/engine/base"
	_ "github.com/rin2yh/goreact/internal/engine/p48"
	"math"
	"unsafe"
)

func Fn46(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var K, b, L, N, p, O, q, r, i, f, P, Q, R, S, g, T int32
	var U, h, s, t, u, v, d, V, W, w, X, Y, c, Z, e, j int32
	var x, k, aa, ab, ac, l, n, o, ad, ae, y, z, af, ag, ah, ai int32
	var aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var at, au, A, av, B, C, aw, D, ax, ay, az, aA, aB, aC, aD, E int64
	var F, G, H, aE, aF, aG, aH, I, J, aI, aJ, aK, aL, aM, aN, aO int64
	var aP, aQ, aR, aS, aT, aU, aV int64
	var aW, aX float64
	K = m.G0
	b = K - 4432
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(L-(b+256)) < 131073 {
		goto b
	}
	Fn946(m, b+256)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = au
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = A
	p = b + 240
	O = 2
	q = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[1]))))
	i = q * 12
	f = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[2])))
	P = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[3])))
	if uint32(P) <= uint32(f) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[2]))) = f + r
	Q = *(*int32)(unsafe.Add(a, _consts[4]))
	R = 7
	*(*uint8)(unsafe.Add(a, uint32(Q+int32(uint32(f)>>4)))) = uint8(R)
	g = f
e:
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(p))) = base.F64_convert_i32_u(g)
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[5]))
	h = U + g
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(O)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(T)
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = 65536
	s = g + 16
	t = 2147483647
	if uint32(s) < uint32(t) {
		goto f
	}
	u = t
g:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = u
	v = *(*int32)(unsafe.Add(a, _consts[5]))
	aW = *(*float64)(unsafe.Add(a, uint32(b)+240))
	d = v + base.I32_trunc_sat_f64_u(aW)
	V = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(V)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4682147121581785088
	aX = *(*float64)(unsafe.Add(a, uint32(l0)))
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = aX
	av = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(av)
	W = 2
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(W)
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[6])))
	if w != 0 {
		goto h
	}
	X = 0
	Y = m.G0
	c = Y - 32
	m.G0 = c
	Z = *(*int32)(unsafe.Add(a, _consts[5]))
	e = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[8])))
	j = Fn2633(m, e, e)
	a = m.M
	x = e << 3
	if x == X {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, _consts[5]))
	aa = *(*int32)(unsafe.Add(a, uint32(k+j)+4))
	base.MemoryCopy(m, k+aa, k+110336, x)
i:
	if e < 1 {
		goto j
	}
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[5]))
	l = 110336
	n = ab
	o = ac
k:
	B = *(*int64)(unsafe.Add(a, uint32(o+l)))
	if B&-8796093022208 != -1618481116086272 {
		y = o
		goto l
	}
	ad = Fn2642(m, base.I32_wrap_i64(B))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_convert_i32_u(ad)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = C
	aw = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = aw
	Fn2639(m, j, n, c)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, _consts[5]))
	y = ae
l:
	z = n + 1
	if e != z {
		l = l + 8
		n = z
		o = y
		goto k
	}
j:
	m.G0 = c + 32
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(j)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = D
	ax = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = az
	Fn1500(m, b+2384, b+192, 1072160, b+176)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
m:
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aB
	Fn2673(m, b+224, b+160, 87880, 1412072)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = aD
	if 33030144 <= uint32(b+2384) {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(ah-(b+2384)) < 131073 {
		goto c
	}
	Fn946(m, b+2384)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
c:
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = E
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = F
	G = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = G
	H = 4626885667169763328
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = E
	aE = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = G
	aG = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aH
	Fn818(m, b+2304, l1, b+144, b+128, b+112, b+96)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+2312))
	if ak == 0 {
		goto n
	}
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = I
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = J
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	Fn1576(m, b+2336, b+80, 87920, b+64, 1410848, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(l3))) = aL
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am == 0 {
		goto o
	}
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aP
	Fn1576(m, l0, b+48, 4488, b+32, 1412144, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ao == 0 {
		goto p
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aT
	Fn1576(m, b+2384, b+16, 87720, b, 1412216, 1)
	a = m.M
	ap = m.ExcPending
	if ap == 0 {
		aU = *(*int64)(unsafe.Add(a, uint32(b)+2392))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aU
		aV = *(*int64)(unsafe.Add(a, uint32(b)+2384))
		*(*int64)(unsafe.Add(a, uint32(l0))) = aV
		m.G0 = b + 4432
		return
	}
a:
	return
d:
	S = Fn2564(m, r, 7)
	a = m.M
	g = S
	goto e
f:
	u = s
	goto g
h:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(w)
	goto m
p:
	Fn2562(m, 42, 67664)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn2562(m, 42, 67664)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn2562(m, 42, 67664)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn49(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var l, a, n, o, p, q, r, s, t, u, v, w, x, y, z, A int32
	var B, C int32
	var e, D, E, F, G, H, I, c, d, J, K, L, N, O, P, f int64
	var g, Q, R, S, T, U, V, W, X, Y, Z, h, aa, ab, ac, ad int64
	var ae, af, i int64
	var ag, ah, ai, j, k float64
	l = m.G0
	a = l - 4448
	m.G0 = a
	if 33030144 <= uint32(a+288) {
		goto d
	}
	n = *(*int32)(unsafe.Add(b, _consts[7]))
	if uint32(n-(a+288)) < 131073 {
		goto d
	}
	Fn946(m, a+288)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
d:
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = e
	D = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = D
	E = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = E
	Fn2673(m, a+2400, a+240, 87664, 1178864)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	if F != 1 {
		goto g
	}
	ag = *(*float64)(unsafe.Add(b, uint32(a)+2400))
	if base.F64_eq(ag, float64(13)) != 0 {
		goto h
	}
g:
	G = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = G
	H = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = H
	Fn2673(m, a+2400, a+224, 87664, 1178936)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	if I != 1 {
		goto b
	}
	ah = *(*float64)(unsafe.Add(b, uint32(a)+2400))
	if base.F64_ne(ah, float64(31)) != 0 {
		goto b
	}
h:
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = 4724276009111650304
	if 33030144 <= uint32(a+2400) {
		goto e
	}
	r = *(*int32)(unsafe.Add(b, _consts[7]))
	if uint32(r-(a+2400)) < 131073 {
		goto e
	}
	Fn946(m, a+2400)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
e:
	c = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = c
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = c
	J = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = J
	K = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	L = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = N
	Fn623(m, a+2352, l1, a+208, a+192, a+176, a+160)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = O
	P = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = P
	Fn743(m, a+272, l1, a+144)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(a)+280))
	if v != 7 {
		goto i
	}
	ai = *(*float64)(unsafe.Add(b, uint32(a)+272))
	if base.I32_trunc_sat_f64_u(ai) == 0 {
		goto j
	}
i:
	f = 1
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = f
	g = 4724276009111650304
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = g
	Q = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = R
	S = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	T = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = S
	Fn759(m, a+2400, l1, a+128, a+112, a+96)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
j:
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = 4724276009111650304
	if 33030144 <= uint32(a+2400) {
		goto f
	}
	x = *(*int32)(unsafe.Add(b, _consts[7]))
	if uint32(x-(a+2400)) < 131073 {
		goto f
	}
	Fn946(m, a+2400)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
f:
	U = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = U
	V = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = X
	Fn353(m, a+2384, a+80, a+64)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = Z
	Fn2673(m, a+2384, a+48, 87704, 1179296)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	if 1 < uint64(h+-1) {
		goto k
	}
	j = *(*float64)(unsafe.Add(b, uint32(a)+2384))
	k = float64(0)
	if base.F64_gt(j, k)|base.F64_lt(j, k) == 1 {
		goto c
	}
b:
	i = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(b, uint32(l0))) = i
	m.G0 = a + 4448
	return
a:
	return
c:
	ac = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a))) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = af
	Fn353(m, a+2368, a+16, a)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
k:
	if h == 0 {
		goto b
	}
	aa = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ab
	B = Fn2548(m, a+32)
	b = m.M
	if B == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn50(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var j, a, k, l, n, o, p, q, r, s, t, u, v, w, x, y int32
	var z, A, B, C int32
	var c, D, E, F, G, H, I, J, K, L, N, d, e, O, P, Q int64
	var R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, f int64
	var ag, ah, ai, aj, ak, al, g int64
	var am, an, ao, h, i float64
	j = m.G0
	a = j - 4448
	m.G0 = a
	if 33030144 <= uint32(a+304) {
		goto d
	}
	k = *(*int32)(unsafe.Add(b, _consts[7]))
	if uint32(k-(a+304)) < 131073 {
		goto d
	}
	Fn946(m, a+304)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = c
	D = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = D
	E = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = E
	Fn2673(m, a+2400, a+256, 87664, 1186856)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	if F != 1 {
		goto g
	}
	am = *(*float64)(unsafe.Add(b, uint32(a)+2400))
	if base.F64_eq(am, float64(13)) != 0 {
		goto h
	}
g:
	G = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = G
	H = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = H
	Fn2673(m, a+2400, a+240, 87664, 1186928)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	if I != 1 {
		goto b
	}
	an = *(*float64)(unsafe.Add(b, uint32(a)+2400))
	if base.F64_ne(an, float64(31)) != 0 {
		goto b
	}
h:
	Fn756(m, a+288, l1)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = K
	Fn741(m, a+2400, a+224)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = N
	if 33030144 <= uint32(a+2400) {
		goto e
	}
	r = *(*int32)(unsafe.Add(b, _consts[7]))
	if uint32(r-(a+2400)) < 131073 {
		goto e
	}
	Fn946(m, a+2400)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
e:
	d = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = d
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = d
	O = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = O
	P = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = d
	Q = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = R
	Fn623(m, a+2352, l1, a+208, a+192, a+176, a+160)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = S
	T = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = T
	Fn743(m, a+272, l1, a+144)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(a)+280))
	if v != 7 {
		goto i
	}
	ao = *(*float64)(unsafe.Add(b, uint32(a)+272))
	if base.I32_trunc_sat_f64_u(ao) == 0 {
		goto j
	}
i:
	U = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = V
	W = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	X = *(*int64)(unsafe.Add(b, uint32(l2)))
	Y = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = W
	Fn759(m, a+2400, l1, a+128, a+112, a+96)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
j:
	if 33030144 <= uint32(a+2400) {
		goto f
	}
	x = *(*int32)(unsafe.Add(b, _consts[7]))
	if uint32(x-(a+2400)) < 131073 {
		goto f
	}
	Fn946(m, a+2400)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
f:
	aa = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ad
	Fn353(m, a+2384, a+80, a+64)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = af
	Fn2673(m, a+2384, a+48, 87704, 1179296)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	if 1 < uint64(f+-1) {
		goto k
	}
	h = *(*float64)(unsafe.Add(b, uint32(a)+2384))
	i = float64(0)
	if base.F64_gt(h, i)|base.F64_lt(h, i) == 1 {
		goto c
	}
b:
	g = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(b, uint32(l0))) = g
	m.G0 = a + 4448
	return
a:
	return
c:
	ai = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a))) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = al
	Fn353(m, a+2368, a+16, a)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
k:
	if f == 0 {
		goto b
	}
	ag = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ah
	B = Fn2548(m, a+32)
	b = m.M
	if B == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn84(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, b, B, C, D, l, n, d, o, E, F, G, H, I, J, K int32
	var p, L, N, O, P, Q int32
	var e, R, S, f, T, U, g, V, W, X, Y, c, Z, h, q, aa int64
	var ab, i, r, ac, ad, s, t, u, ae, af, ag, ah, ai, aj, ak, al int64
	var am, an, ao, ap, v int64
	var w, x, j, y, aq, z, ar, k float64
	A = m.G0
	b = A - 2368
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(B-(b+304)) < 131073 {
		goto c
	}
	Fn946(m, b+304)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = S
	Fn2673(m, b+2352, b+192, 97008, 1188440)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	w = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = w
	l = *(*int32)(unsafe.Add(a, _consts[5]))
	n = base.I32_trunc_sat_f64_u(w)
	d = l + n
	o = base.I32_wrap_i64(f)
h:
	if f&4294967295 != 72 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	j = base.F64_convert_i32_u(E)
j:
	y = float64(0)
	if base.F64_gt(j, y)|base.F64_lt(j, y) == 1 {
		goto d
	}
e:
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap
	Fn55(m, b+2352, l1, b)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		v = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
		*(*int64)(unsafe.Add(a, uint32(l0))) = v
		m.G0 = b + 2368
		return
	}
a:
	return
d:
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Y
	Fn2673(m, b+272, b+144, 97024, 1188512)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if o != 72 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if I == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if J == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = *(*int64)(unsafe.Add(a, uint32(l+K)))
	if c == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(c) {
		goto l
	}
	i = 1
	k = base.F64_reinterpret_i64(c)
f:
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = k
g:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	am = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ak
	Fn1728(m, b+2352, b+48, b+32, b+16)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto h
m:
	if g == 0 {
		goto e
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = W
	G = Fn2548(m, b+160)
	a = m.M
	if G == 0 {
		goto e
	}
	goto d
i:
	T = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = U
	Fn1736(m, b+2352, b+176)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	g = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = x
	if 1 < uint64(g+-1) {
		goto m
	}
	j = x
	goto j
k:
	if o&-129 != 67 {
		goto n
	}
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = r
	ac = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ad
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = r
	Fn1070(m, b+256, b+96, b+80)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto g
b:
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(n)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	aa = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	Fn1554(m, b+2352, b+64, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	ar = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	i = ab
	k = ar
	goto f
l:
	if c&4398046511104 == 0 {
		goto o
	}
	p = b + 2352
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(p))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	aq = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	h = Z
	z = aq
p:
	if base.I32_wrap_i64(h) != 0 {
		i = h
		k = z
		goto f
	}
	goto b
o:
	h = int64(uint64(c)>>43) & 255
	z = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto p
n:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = t
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = u
	ae = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	Fn1729(m, b+2352, b+128, b+112)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ah
	goto g
}
func Fn91(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var O, b, P, Q, R, c, S, w, k, T, x, y, l, U, V, z int32
	var A, n, W, B, C, i, X, j int32
	var g, D, Y, o, E, Z, aa, ab, ac, ad, ae, af, ag, ah, ai int64
	var aj, p, F, G, ak, d, H, q, I, r, al, am, e, J, s, K float64
	var t, an, f, L, u, N, v, h float64
	O = m.G0
	b = O - 2240
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(P-(b+160)) < 131073 {
		goto d
	}
	Fn946(m, b+160)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
d:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g
	R = *(*int32)(unsafe.Add(a, _consts[5]))
	c = R + l1
	aj = *(*float64)(unsafe.Add(a, uint32(c)+2680))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g
	D = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2688)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = D
	Y = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Fn2673(m, b+128, b+80, 69896, 1378376)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+128))
	w = base.I32_trunc_sat_f64_u(p)
	F = float64(1)
	o = *(*int64)(unsafe.Add(a, uint32(b)+136))
	k = base.I32_wrap_i64(o)
	if k != 7 {
		goto f
	}
	if w == 0 {
		h = F
		goto b
	}
f:
	E = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2592)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = E
	G = *(*float64)(unsafe.Add(a, uint32(c)+2584))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = G
	if E == 1 {
		d = G
		goto g
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	Fn1125(m, b+2224, b+64)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	d = ak
g:
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto h
	}
	y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
i:
	r = *(*float64)(unsafe.Add(a, uint32(c)+2584))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2592)))
	if l != 1 {
		goto e
	}
	if base.F64_ne(r, base.F64_convert_i32_u(y&4194048)) != 0 {
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2704)))
	if U != 7 {
		goto j
	}
	al = *(*float64)(unsafe.Add(a, uint32(c)+2696))
	if base.I32_trunc_sat_f64_u(al) == 0 {
		h = F
		goto b
	}
j:
	h = float64(0)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = b + 2240
	return
a:
	return
h:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		x = 0
		goto k
	}
	H = float64(4.294967296e+09)
	q = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), H)), d)
	if base.F64_lt(q, float64(0)) != 0 {
		goto l
	}
	I = q
m:
	x = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(I))
k:
	y = x
	goto i
l:
	I = base.F64_add(q, H)
	goto m
e:
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = base.I64_extend_i32_u(l)
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = r
	if l == 1 {
		e = r
		goto n
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ac
	Fn1125(m, b+2224, b+48)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	e = am
n:
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto o
	}
	A = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
p:
	t = *(*float64)(unsafe.Add(a, uint32(c)+2584))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2592)))
	if n != 1 {
		goto q
	}
	if base.F64_eq(t, base.F64_convert_i32_u(A&62914560)) != 0 {
		goto r
	}
q:
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = base.I64_extend_i32_u(n)
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = t
	if n == 1 {
		f = t
		goto s
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ae
	Fn1125(m, b+2224, b+32)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	f = an
s:
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto t
	}
	C = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
u:
	if C&536870912 == 0 {
		h = float64(0)
		goto b
	}
r:
	v = *(*float64)(unsafe.Add(a, uint32(c)+2696))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2704)))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = base.I64_extend_i32_u(i)
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = o
	if o != 1 {
		goto v
	}
	j = base.B2i32(i == 1) & base.F64_eq(p, v)
c:
	h = base.F64_convert_i32_s(j)
	goto b
o:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		z = 0
		goto w
	}
	J = float64(4.294967296e+09)
	s = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), J)), e)
	if base.F64_lt(s, float64(0)) != 0 {
		goto x
	}
	K = s
y:
	z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(K))
w:
	A = z
	goto p
x:
	K = base.F64_add(s, J)
	goto y
t:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		B = 0
		goto z
	}
	L = float64(4.294967296e+09)
	u = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), L)), f)
	if base.F64_lt(u, float64(0)) != 0 {
		goto A
	}
	N = u
B:
	B = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(N))
z:
	C = B
	goto u
A:
	N = base.F64_add(u, L)
	goto B
v:
	if k&-129 != 67 {
		goto C
	}
	if i&127 == 67 {
		af = *(*int64)(unsafe.Add(a, uint32(b)+2216))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
		ag = *(*int64)(unsafe.Add(a, uint32(b)+2208))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
		ah = *(*int64)(unsafe.Add(a, uint32(b)+2224))
		*(*int64)(unsafe.Add(a, uint32(b))) = ah
		ai = *(*int64)(unsafe.Add(a, uint32(b)+2232))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
		X = Fn2655(m, b+16, b)
		a = m.M
		j = X
		goto c
	}
C:
	if k != i {
		j = 0
		goto c
	}
	j = base.B2i32(w == base.I32_trunc_sat_f64_u(v))
	goto c
}
func Fn115(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, b, z, A, B, c, C, f, g, D, E, F, G, h, i, H int32
	var I, J, K int32
	var d, j, L, k, l, N, O, P, Q, n, R, o, S, p, T, e int64
	var U, q, V, W, X, Y, r, Z, s, aa, ab, ac, ad, ae, t int64
	var af, u, v, ag, ah, ai, w, x, aj, ak, al float64
	y = m.G0
	b = y - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(z-(b+272)) < 131073 {
		goto f
	}
	Fn946(m, b+272)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	B = *(*int32)(unsafe.Add(a, _consts[5]))
	c = B + l1
	af = *(*float64)(unsafe.Add(a, uint32(c)+408))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+416)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	L = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = L
	Fn2673(m, b+240, b+160, 69896, 1138256)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	u = *(*float64)(unsafe.Add(a, uint32(l2)))
	v = *(*float64)(unsafe.Add(a, uint32(b)+240))
	l = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if l != 1 {
		goto g
	}
	if k != 1 {
		goto b
	}
	if base.F64_eq(v, u) != 0 {
		goto e
	}
b:
	ai = *(*float64)(unsafe.Add(a, uint32(c)+456))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ai
	p = int64(*(*uint8)(unsafe.Add(a, uint32(c)+464)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	T = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = T
	Fn2673(m, b+176, b+80, 69896, 1138328)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	U = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = U
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	w = *(*float64)(unsafe.Add(a, uint32(l2)))
	x = *(*float64)(unsafe.Add(a, uint32(b)+240))
	if e != 1 {
		goto h
	}
	if q != 1 {
		goto c
	}
	if base.F64_eq(x, w) != 0 {
		goto d
	}
c:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	m.G0 = b + 2320
	return
a:
	return
e:
	ag = *(*float64)(unsafe.Add(a, uint32(c)+424))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = ag
	n = int64(*(*uint8)(unsafe.Add(a, uint32(c)+432)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	R = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	Fn111(m, b+176, l1, b+112)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	ah = *(*float64)(unsafe.Add(a, uint32(c)+408))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = ah
	o = int64(*(*uint8)(unsafe.Add(a, uint32(c)+416)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	S = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = S
	Fn111(m, b+176, l1, b+96)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
g:
	f = base.I32_wrap_i64(k)
	g = base.I32_wrap_i64(l)
	if g&-129 != 67 {
		goto i
	}
	if f&-129 == 67 {
		goto j
	}
i:
	if g != f {
		goto b
	}
	if base.I32_trunc_sat_f64_u(v) == base.I32_trunc_sat_f64_u(u) {
		goto e
	}
	goto b
j:
	N = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	D = Fn2655(m, b+144, b+128)
	a = m.M
	if D == 0 {
		goto b
	}
	goto e
k:
	Fn2562(m, 42, 67664)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aj = *(*float64)(unsafe.Add(a, uint32(c)+456))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = aj
	r = int64(*(*uint8)(unsafe.Add(a, uint32(c)+464)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	Z = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Z
	Fn111(m, b+176, l1, b+32)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	s = int64(*(*uint8)(unsafe.Add(a, uint32(c)+448)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = s
	ak = *(*float64)(unsafe.Add(a, uint32(c)+440))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = ak
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(c)+480)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aa
	al = *(*float64)(unsafe.Add(a, uint32(c)+472))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = al
	if s == 0 {
		goto k
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	Fn1576(m, b+176, b+16, 69632, b, 1138400, 1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
h:
	h = base.I32_wrap_i64(q)
	i = base.I32_wrap_i64(e)
	if i&-129 != 67 {
		goto l
	}
	if h&-129 == 67 {
		goto m
	}
l:
	if i != h {
		goto c
	}
	if base.I32_trunc_sat_f64_u(x) == base.I32_trunc_sat_f64_u(w) {
		goto d
	}
	goto c
m:
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	H = Fn2655(m, b+64, b+48)
	a = m.M
	if H == 0 {
		goto c
	}
	goto d
	goto d
}
func Fn126(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var L, b, N, O, P, Q, q, r, R, S, T, U, V, s, W, t int32
	var u, i, f, X, Y, Z, aa, g, ab, ac, h, v, w, x, y, c int32
	var ad, ae, z, af, ag, d, ah, e, j, A, k, ai, aj, ak, l, n int32
	var o, al, am, B, C, an, ao, ap int32
	var D, aq, ar, as, at, au, av, p, aw, E, ax, ay, az, aA, aB, aC int64
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, F, G, aO, H, aP int64
	var aQ, aR, aS, aT, aU, aV, I int64
	var J, K, aW, aX, aY, aZ, a0 float64
	L = m.G0
	b = L - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(N-(b+256)) < 131073 {
		goto d
	}
	Fn946(m, b+256)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
d:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = D
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ar
	Fn2673(m, b+240, b+176, 87840, 1436552)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l1))) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = av
	Fn2673(m, b+208, b+160, 87840, 1436624)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	aw = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aw
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	J = *(*float64)(unsafe.Add(a, uint32(l1)))
	K = *(*float64)(unsafe.Add(a, uint32(b)+240))
	if p != 1 {
		goto e
	}
	if E != 1 {
		goto b
	}
	if base.F64_eq(K, J) != 0 {
		goto c
	}
b:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	m.G0 = b + 2304
	return
a:
	return
f:
	Fn2562(m, 42, 67664)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aB = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	aC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aD
	Fn2673(m, b+208, b+112, 88664, 1436696)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aW = *(*float64)(unsafe.Add(a, uint32(b)+208))
	aE = *(*int64)(unsafe.Add(a, uint32(b)+216))
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aG
	Fn2673(m, b+208, b+96, 105664, 1436768)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aX = *(*float64)(unsafe.Add(a, uint32(b)+208))
	aH = *(*int64)(unsafe.Add(a, uint32(b)+216))
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aJ
	Fn2673(m, b+208, b+80, 105688, 1436840)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aY = *(*float64)(unsafe.Add(a, uint32(b)+208))
	aK = *(*int64)(unsafe.Add(a, uint32(b)+216))
	aL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	Fn2673(m, b+208, b+64, 91456, 1436912)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+208))
	aN = *(*int64)(unsafe.Add(a, uint32(b)+216))
	s = b + 224
	W = 5
	t = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[1]))))
	i = t * 12
	f = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[2])))
	X = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[3])))
	if uint32(X) <= uint32(f) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[2]))) = f + u
	Y = *(*int32)(unsafe.Add(a, _consts[4]))
	Z = 7
	*(*uint8)(unsafe.Add(a, uint32(Y+int32(uint32(f)>>4)))) = uint8(Z)
	g = f
h:
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(s))) = base.F64_convert_i32_u(g)
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[5]))
	h = ac + g
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(W)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(ab)
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = 65536
	v = g + 16
	w = 2147483647
	if uint32(v) < uint32(w) {
		goto i
	}
	x = w
j:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = x
	y = *(*int32)(unsafe.Add(a, _consts[5]))
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+224))
	c = y + base.I32_trunc_sat_f64_u(a0)
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(aN)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(aE)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(aH)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(aK)
	ad = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(ad)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = aX
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = aW
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = aY
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = aZ
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 0
	ae = 5
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(ae)
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[10])))
	if z != 0 {
		goto k
	}
	af = 0
	ag = m.G0
	d = ag - 32
	m.G0 = d
	ah = *(*int32)(unsafe.Add(a, _consts[5]))
	e = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[11])))
	j = Fn2633(m, e, e)
	a = m.M
	A = e << 3
	if A == af {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, _consts[5]))
	ai = *(*int32)(unsafe.Add(a, uint32(k+j)+4))
	base.MemoryCopy(m, k+ai, k+111192, A)
l:
	if e < 1 {
		goto m
	}
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[5]))
	l = 111192
	n = aj
	o = ak
n:
	F = *(*int64)(unsafe.Add(a, uint32(o+l)))
	if F&-8796093022208 != -1618481116086272 {
		B = o
		goto o
	}
	al = Fn2642(m, base.I32_wrap_i64(F))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_convert_i32_u(al)
	G = 72
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = G
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = G
	aO = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = aO
	Fn2639(m, j, n, d)
	a = m.M
	am = *(*int32)(unsafe.Add(a, _consts[5]))
	B = am
o:
	C = n + 1
	if e != C {
		l = l + 8
		n = C
		o = B
		goto n
	}
m:
	m.G0 = d + 32
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(j)
	H = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	aP = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aR
	Fn1500(m, b+208, b+48, 1073168, b+32)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
p:
	if aB == 0 {
		goto f
	}
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aV
	Fn1576(m, b+208, b+16, 87840, b, 1436984, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
e:
	q = base.I32_wrap_i64(E)
	r = base.I32_wrap_i64(p)
	if r&-129 != 67 {
		goto q
	}
	if q&-129 == 67 {
		goto r
	}
q:
	if r != q {
		goto b
	}
	if base.I32_trunc_sat_f64_u(K) == base.I32_trunc_sat_f64_u(J) {
		goto c
	}
	goto b
r:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aA
	R = Fn2655(m, b+144, b+128)
	a = m.M
	if R == 0 {
		goto b
	}
	goto c
g:
	aa = Fn2564(m, u, 7)
	a = m.M
	g = aa
	goto h
i:
	x = v
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(z)
	goto p
}
func Fn172(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var R, b, S, T, U, l, V, W, X, Y, Z, h, f, aa, c, t int32
	var u, ab, n, i, v, g, ac, d, w, x, ad, o, j, ae, e, y int32
	var z, af, p int32
	var A, B, ag, ah, ai, C, aj, ak, D, al, am, an, ao, ap, E, aq int64
	var ar, as, at, F, q, G, au, av, H, aw, ax, ay, az, aA, r, I int64
	var aB, aC, J, aD, aE, aF, aG, aH, s, K, aI, aJ, L, aK, aL, aM int64
	var aN, aO, aP, aQ int64
	var aR, N, O, aS, P, Q, k, aT, aU, aV, aW, aX, aY, aZ, a0, a1 float64
	var a2, a3, a4 float64
	R = m.G0
	b = R - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(S-(b+336)) < 131073 {
		goto h
	}
	Fn946(m, b+336)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
h:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = A
	U = *(*int32)(unsafe.Add(a, _consts[5]))
	l = U + l1
	B = int64(*(*uint8)(unsafe.Add(a, uint32(l)+688)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = B
	aR = *(*float64)(unsafe.Add(a, uint32(l)+680))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = aR
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ai
	Fn1729(m, b+304, b+192, b+176)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(C+-1) {
		goto k
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+304))
	O = float64(0)
	if base.F64_gt(N, O)|base.F64_lt(N, O) != 1 {
		goto b
	}
i:
	E = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(E+-1) {
		goto l
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+304))
	Q = float64(0)
	if base.F64_gt(P, Q)|base.F64_lt(P, Q) == 1 {
		goto j
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
m:
	m.G0 = b + 2384
	return
a:
	return
b:
	aS = *(*float64)(unsafe.Add(a, uint32(l)+744))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = aS
	D = int64(*(*uint8)(unsafe.Add(a, uint32(l)+752)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = D
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	Fn1729(m, b+256, b+144, b+128)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ap
	goto i
k:
	if C == 0 {
		goto b
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ak
	W = Fn2548(m, b+160)
	a = m.M
	if W != 0 {
		goto i
	}
	goto b
j:
	as = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = at
	Fn2673(m, b+256, b+96, 87664, 1161440)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = F
	k = *(*float64)(unsafe.Add(a, uint32(b)+256))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = k
	if F != 1 {
		goto n
	}
	if base.F64_ne(k, float64(5))&base.F64_ne(k, float64(6))&base.F64_ne(k, float64(13))&base.F64_ne(k, float64(31)) == 0 {
		goto d
	}
n:
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = q
	G = 4628011567076605952
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	au = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = av
	h = b + 80
	f = b + 64
	aa = m.G0
	c = aa - 32
	m.G0 = c
	H = *(*int64)(unsafe.Add(a, uint32(h)+8))
	if H != q {
		goto o
	}
	aw = *(*int64)(unsafe.Add(a, uint32(f)+8))
	aT = *(*float64)(unsafe.Add(a, uint32(h)))
	aU = *(*float64)(unsafe.Add(a, uint32(f)))
	n = base.B2i32(aw == 1) & base.F64_eq(aT, aU)
e:
	m.G0 = c + 32
	if n != 0 {
		goto d
	}
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = r
	I = 4628293042053316608
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	aB = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aC
	i = b + 48
	v = 32
	g = b + v
	ac = m.G0
	d = ac - v
	m.G0 = d
	J = *(*int64)(unsafe.Add(a, uint32(i)+8))
	if J != r {
		goto p
	}
	aD = *(*int64)(unsafe.Add(a, uint32(g)+8))
	aX = *(*float64)(unsafe.Add(a, uint32(i)))
	aY = *(*float64)(unsafe.Add(a, uint32(g)))
	o = base.B2i32(aD == 1) & base.F64_eq(aX, aY)
f:
	m.G0 = d + 32
	if o != 0 {
		goto d
	}
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = s
	K = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	aI = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aJ
	j = b + 16
	ae = m.G0
	e = ae - 32
	m.G0 = e
	L = *(*int64)(unsafe.Add(a, uint32(j)+8))
	if L != s {
		goto q
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+8))
	a1 = *(*float64)(unsafe.Add(a, uint32(j)))
	a2 = *(*float64)(unsafe.Add(a, uint32(b)))
	p = base.B2i32(aK == 1) & base.F64_eq(a1, a2)
g:
	m.G0 = e + 32
	if p == 0 {
		goto c
	}
d:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aQ
	goto m
l:
	if E == 0 {
		goto c
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ar
	Y = Fn2548(m, b+112)
	a = m.M
	if Y == 0 {
		goto c
	}
	goto j
o:
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	u = base.I32_wrap_i64(H)
	if u&-129 != 67 {
		goto r
	}
	if t&-129 == 67 {
		ax = *(*int64)(unsafe.Add(a, uint32(h)+8))
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = ax
		ay = *(*int64)(unsafe.Add(a, uint32(h)))
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = ay
		az = *(*int64)(unsafe.Add(a, uint32(f)))
		*(*int64)(unsafe.Add(a, uint32(c))) = az
		aA = *(*int64)(unsafe.Add(a, uint32(f)+8))
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = aA
		ab = Fn2655(m, c+16, c)
		a = m.M
		n = ab
		goto e
	}
r:
	if u != t {
		n = 0
		goto e
	}
	aV = *(*float64)(unsafe.Add(a, uint32(h)))
	aW = *(*float64)(unsafe.Add(a, uint32(f)))
	n = base.B2i32(base.I32_trunc_sat_f64_u(aV) == base.I32_trunc_sat_f64_u(aW))
	goto e
p:
	w = *(*int32)(unsafe.Add(a, uint32(g)+8))
	x = base.I32_wrap_i64(J)
	if x&-129 != 67 {
		goto s
	}
	if w&-129 == 67 {
		aE = *(*int64)(unsafe.Add(a, uint32(i)+8))
		*(*int64)(unsafe.Add(a, uint32(d)+24)) = aE
		aF = *(*int64)(unsafe.Add(a, uint32(i)))
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = aF
		aG = *(*int64)(unsafe.Add(a, uint32(g)))
		*(*int64)(unsafe.Add(a, uint32(d))) = aG
		aH = *(*int64)(unsafe.Add(a, uint32(g)+8))
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = aH
		ad = Fn2655(m, d+16, d)
		a = m.M
		o = ad
		goto f
	}
s:
	if x != w {
		o = 0
		goto f
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(i)))
	a0 = *(*float64)(unsafe.Add(a, uint32(g)))
	o = base.B2i32(base.I32_trunc_sat_f64_u(aZ) == base.I32_trunc_sat_f64_u(a0))
	goto f
q:
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	z = base.I32_wrap_i64(L)
	if z&-129 != 67 {
		goto t
	}
	if y&-129 == 67 {
		aL = *(*int64)(unsafe.Add(a, uint32(j)+8))
		*(*int64)(unsafe.Add(a, uint32(e)+24)) = aL
		aM = *(*int64)(unsafe.Add(a, uint32(j)))
		*(*int64)(unsafe.Add(a, uint32(e)+16)) = aM
		aN = *(*int64)(unsafe.Add(a, uint32(b)))
		*(*int64)(unsafe.Add(a, uint32(e))) = aN
		aO = *(*int64)(unsafe.Add(a, uint32(b)+8))
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = aO
		af = Fn2655(m, e+16, e)
		a = m.M
		p = af
		goto g
	}
t:
	if z != y {
		p = 0
		goto g
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(j)))
	a4 = *(*float64)(unsafe.Add(a, uint32(b)))
	p = base.B2i32(base.I32_trunc_sat_f64_u(a3) == base.I32_trunc_sat_f64_u(a4))
	goto g
}
func Fn173(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var S, b, T, U, l, h, V, W, X, Y, v, Z, w, x, n, i int32
	var aa, ab, ac, ad, j, ae, af, k, y, z, A, d, ag, B, ah, ai int32
	var c, aj, g, o, C, p, ak, al, am, q, r, s, an, ao, D, E int32
	var ap, aq int32
	var F, G, ar, as, at, t, au, av, aw, H, I, e, J, K, L, f int64
	var N, ax, ay, O, P, az, Q, aA, aB, aC, aD, aE, aF, aG, aH, aI int64
	var aJ, aK int64
	var aL, u, R, aM, aN, aO, aP float64
	S = m.G0
	b = S - 2448
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(T-(b+384)) < 131073 {
		goto c
	}
	Fn946(m, b+384)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
c:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = F
	l = *(*int32)(unsafe.Add(a, _consts[5]))
	h = l + l1
	aL = *(*float64)(unsafe.Add(a, uint32(h)+760))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aL
	G = int64(*(*uint8)(unsafe.Add(a, uint32(h)+768)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = G
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	at = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ar
	Fn1729(m, l0, b+208, b+192)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	u = *(*float64)(unsafe.Add(a, uint32(l0)))
	t = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = u
	if 1 < uint64(t+-1) {
		goto e
	}
	R = float64(0)
	if base.F64_gt(u, R)|base.F64_lt(u, R) != 1 {
		goto b
	}
d:
	m.G0 = b + 2448
	return
a:
	return
b:
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(h)+768)))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = aw
	aM = *(*float64)(unsafe.Add(a, uint32(h)+760))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = aM
	H = 4678156993884585984
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = H
	I = 6
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = I
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e
	J = 7
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	Fn1110(m, b+336, b+160, b+144, b+128)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	K = 4678156993884585984
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = K
	L = 6
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = L
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = f
	N = 7
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	aN = *(*float64)(unsafe.Add(a, uint32(b)+336))
	ax = *(*int64)(unsafe.Add(a, uint32(b)+344))
	Fn1110(m, b+336, b+112, b+96, b+80)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aO = *(*float64)(unsafe.Add(a, uint32(b)+336))
	ay = *(*int64)(unsafe.Add(a, uint32(b)+344))
	v = b + 352
	Z = 2
	w = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[1]))))
	n = w * 12
	i = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[2])))
	aa = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[3])))
	if uint32(aa) <= uint32(i) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[2]))) = i + x
	ab = *(*int32)(unsafe.Add(a, _consts[4]))
	ac = 7
	*(*uint8)(unsafe.Add(a, uint32(ab+int32(uint32(i)>>4)))) = uint8(ac)
	j = i
g:
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(v))) = base.F64_convert_i32_u(j)
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[5]))
	k = af + j
	*(*uint16)(unsafe.Add(a, uint32(k)+2)) = uint16(Z)
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(ae)
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = 65536
	y = j + 16
	z = 2147483647
	if uint32(y) < uint32(z) {
		goto h
	}
	A = z
i:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = A
	aP = *(*float64)(unsafe.Add(a, uint32(b)+352))
	d = l + base.I32_trunc_sat_f64_u(aP)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ax)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(ay)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = aO
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = aN
	ag = 2
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(ag)
	B = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[12])))
	if B != 0 {
		goto j
	}
	ah = 0
	ai = m.G0
	c = ai - 32
	m.G0 = c
	aj = *(*int32)(unsafe.Add(a, _consts[5]))
	g = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[13])))
	o = Fn2633(m, g, g)
	a = m.M
	C = g << 3
	if C == ah {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	ak = *(*int32)(unsafe.Add(a, uint32(p+o)+4))
	base.MemoryCopy(m, p+ak, p+104400, C)
k:
	if g < 1 {
		goto l
	}
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[5]))
	q = 104400
	r = al
	s = am
m:
	O = *(*int64)(unsafe.Add(a, uint32(s+q)))
	if O&-8796093022208 != -1618481116086272 {
		D = s
		goto n
	}
	an = Fn2642(m, base.I32_wrap_i64(O))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_convert_i32_u(an)
	P = 72
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = P
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = P
	az = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = az
	Fn2639(m, o, r, c)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, _consts[5]))
	D = ao
n:
	E = r + 1
	if g != E {
		q = q + 8
		r = E
		s = D
		goto m
	}
l:
	m.G0 = c + 32
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(o)
	Q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	aA = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	Fn1500(m, b+336, b+64, 1067120, b+48)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
o:
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aI
	Fn1731(m, b+336, b+32, b+16, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
	goto d
e:
	if t == 0 {
		goto b
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = av
	W = Fn2548(m, b+176)
	a = m.M
	if W != 0 {
		goto d
	}
	goto b
f:
	ad = Fn2564(m, x, 7)
	a = m.M
	j = ad
	goto g
h:
	A = y
	goto i
j:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(B)
	goto o
}
func Fn212(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var G, b, H, I, J, K, L, N, O, P, i, j, k, Q, R, S int32
	var T, l, n, o, U, p, q, V, W, X, Y int32
	var r, Z, aa, ab, ac, ad, ae, af, ag, s, t, ah, ai, aj, ak, al int64
	var u, am, an, ao, v, w, ap, aq, x, ar, as, at, au, av, y, aw int64
	var ax, ay, z int64
	var c, A, f, B, d, C, g, D, e, E, h, F float64
	G = m.G0
	b = G - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(H-(b+384)) < 131073 {
		goto b
	}
	Fn946(m, b+384)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = r
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ac
	Fn2673(m, b+352, b+208, 87840, 1403648)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if K == 0 {
		goto c
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ag
	Fn1576(m, b+320, b+192, 87840, b+176, 1403720, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if N == 0 {
		goto d
	}
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = s
	t = 4674752905884991488
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = t
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = s
	Fn1266(m, b+336, b+160, b+144, -1554927784)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if aj == 1 {
		i = b + 336
		goto e
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = al
	Fn1125(m, b+320, b+128)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	i = b + 320
e:
	c = *(*float64)(unsafe.Add(a, uint32(i)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto f
	}
	k = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
g:
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_s(k & -2053)
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = u
	Fn1576(m, b+368, b+112, 32888, b+96, 1403792, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if R == 0 {
		goto h
	}
	v = 4680778229605203968
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = v
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = w
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	Fn1266(m, b+320, b+80, b+64, -1595575382)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = x
	ar = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ar
	if x == 1 {
		l = b + 336
		goto i
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = at
	Fn1125(m, b+240, b+48)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	l = b + 240
i:
	d = *(*float64)(unsafe.Add(a, uint32(l)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto j
	}
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
k:
	au = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = av
	Fn1125(m, b+224, b+32)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+224))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto l
	}
	q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
m:
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_s(o & (q ^ -1))
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	Fn1576(m, b+320, b+16, 87920, b, 1403864, 1)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		z = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
		*(*int64)(unsafe.Add(a, uint32(l0))) = z
		m.G0 = b + 2432
		return
	}
a:
	return
h:
	Fn2562(m, 42, 67664)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn2562(m, 42, 67664)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn2562(m, 42, 67664)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		j = 0
		goto n
	}
	A = float64(4.294967296e+09)
	f = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), A)), c)
	if base.F64_lt(f, float64(0)) != 0 {
		goto o
	}
	B = f
p:
	j = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(B))
n:
	k = j
	goto g
o:
	B = base.F64_add(f, A)
	goto p
j:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		n = 0
		goto q
	}
	C = float64(4.294967296e+09)
	g = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), C)), d)
	if base.F64_lt(g, float64(0)) != 0 {
		goto r
	}
	D = g
s:
	n = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(D))
q:
	o = n
	goto k
r:
	D = base.F64_add(g, C)
	goto s
l:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		p = 0
		goto t
	}
	E = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), E)), e)
	if base.F64_lt(h, float64(0)) != 0 {
		goto u
	}
	F = h
v:
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(F))
t:
	q = p
	goto m
u:
	F = base.F64_add(h, E)
	goto v
}
func Fn215(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var D, b, i, j, E, F, G, k, l, H, I, n, e, f, c, o int32
	var J, K, p, L, q, N, r, s, t, O, P, Q, R, u, S, T int32
	var U, V, W, X, Y, Z, v, w, g, x, y, aa, h, ab int32
	var d, ac, ad, ae, af, ag, ah, z, A, ai, aj, ak, al, am, an, B int64
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD int64
	var C int64
	var aE float64
	_, _, _, _, _ = G, I, J, T, V
	D = m.G0
	b = D - 2400
	m.G0 = b
	i = -1
	j = 0
g:
	if i == 1 {
		t = j
		goto b
	}
	if 33030144 <= uint32(b+352) {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(E-(b+352)) < 131073 {
		goto c
	}
	Fn946(m, b+352)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	G = 0
	k = *(*int32)(unsafe.Add(a, _consts[14]))
	l = k + 1
	*(*int32)(unsafe.Add(a, _consts[14])) = l
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	H = *(*int32)(unsafe.Add(a, _consts[15]))
	if k < H {
		q = l
		goto d
	}
	I = 0
	n = *(*int32)(unsafe.Add(a, _consts[14]))
	e = *(*int32)(unsafe.Add(a, _consts[15]))
	if n <= e {
		o = e
		goto h
	}
	f = e
i:
	if f != 0 {
		goto j
	}
	c = 8
k:
	if c < n {
		f = c
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = c
	o = c
h:
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[16]))
	p = Fn942(m, K, o*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[16])) = p
	if p != 0 {
		goto l
	}
	Fn1494(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	m.G0 = b + 2400
	return
e:
	goto m
a:
	Z = int32(m.ExcTag)
	aD = int64(m.ExcVals[0])
	m.ExcPending = 0
	if Z == 0 {
		goto n
	}
	m.ExcPending = 1
o:
	return
b:
	if t != 0 {
		goto p
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ad
	Fn2673(m, b+320, b+136, 87736, 1213640)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ah
	Fn2673(m, b+272, b+120, 68552, 1213856)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = A
	ai = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	ak = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	Fn216(m, b+256, l1, b+104, b+88, b+72, b+56)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(l1)
	R = *(*int32)(unsafe.Add(a, _consts[5]))
	u = R + l1
	B = int64(*(*uint8)(unsafe.Add(a, uint32(u)+704)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = B
	aE = *(*float64)(unsafe.Add(a, uint32(u)+696))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = aE
	ao = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	ar = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = as
	Fn1731(m, b+240, b+40, b+24, b+8)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = U + -1
	goto e
d:
	N = *(*int32)(unsafe.Add(a, _consts[16]))
	r = N + q*164 + -164
	s = b + 220
	if s == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	t = 0
	goto b
l:
	L = *(*int32)(unsafe.Add(a, _consts[14]))
	q = L
	goto d
j:
	c = f << 1
	goto k
q:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = W + -1
	at = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = at
	au = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aw
	Fn2673(m, b+304, b+200, 4488, 1213928)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aC
	Fn773(m, b+224, l1, b+184, b+168, b+152)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto e
n:
	v = int32(aD)
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(v+4)))
	g = *(*int32)(unsafe.Add(a, uint32(v)))
	x = b + 220
	y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if y == 0 {
		goto f
	}
	if x == 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if aa == x {
		goto r
	}
	h = 0
s:
	if h != 0 {
		goto t
	}
	Fn21(m, g, w)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	i = h
	j = w
	goto g
f:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	h = y
	goto s
}
func Fn250(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aK, b, aL, aM, J, K, x, k, aN, aO, aP, aQ, c, aR, l, L int32
	var N, aS, O, aT, P, Q, aU, aV, e, R, S, y, n, aW, aX, aY int32
	var aZ, h, a0, T, o, U, V, f, a1, W, a2, X, Y, a3, a4, a5 int32
	var Z, aa, a6, ab, ac, a7, ad, ae, z, p, a8, a9, ba, bb, q, bc int32
	var bd, r, af, ag, ah, i, be, bf, ai, bg, bh, g, bi, j, A, aj int32
	var B, bj, bk, bl, C, D, E, bm, bn, ak, al, bo, am, d, bp, s int32
	var F, bq, an, ao, ap, t, br, aq, bs, ar, as, bt, bu, bv, bw, at int32
	var bx, au, av, by, bz, bA, aw, bB, ax, bC, u, G, bD, ay, az, aA int32
	var bE, bF, aB, bG, aC, aD, bH, bI, bJ, bK, bL int32
	var aE, bM, bN, v, aF, aG, bO, aH, bP, bQ, bR, H, bS, bT, bU, bV int64
	var bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, aI int64
	var I, b8, w, aJ float64
	aK = m.G0
	b = aK - 2224
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(aL-(b+128)) < 131073 {
		goto c
	}
	Fn946(m, b+128)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
c:
	J = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1)+uint32(_consts[1]))))
	x = J * 12
	k = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[2])))
	aN = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[3])))
	if uint32(aN) <= uint32(k) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[2]))) = k + K
	aO = *(*int32)(unsafe.Add(a, _consts[4]))
	aP = 37
	*(*uint8)(unsafe.Add(a, uint32(aO+int32(uint32(k)>>4)))) = uint8(aP)
	c = k
l:
	aR = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(aR+c))) = 0
	l = c + 32
	L = 0
m:
	N = 0
	aS = *(*int32)(unsafe.Add(a, _consts[5]))
	O = aS + l
	*(*uint8)(unsafe.Add(a, uint32(O+-16))) = uint8(N)
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(O+-24))) = aE
	aT = *(*int32)(unsafe.Add(a, _consts[5]))
	P = aT + l
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(N)
	*(*int64)(unsafe.Add(a, uint32(P+-8))) = aE
	Q = L + 2
	if 2 != Q {
		l = l + 32
		L = Q
		goto m
	}
	aU = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(aU+c)+4)) = 2
	aV = 0
	e = *(*int32)(unsafe.Add(a, _consts[5]))
	R = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[1]))))
	y = R * 12
	n = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[2])))
	aW = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[3])))
	if uint32(aW) <= uint32(n) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[2]))) = n + S
	aX = *(*int32)(unsafe.Add(a, _consts[4]))
	aY = 72
	*(*uint8)(unsafe.Add(a, uint32(aX+int32(uint32(n)>>4)))) = uint8(aY)
	h = n
o:
	a0 = 0
	T = *(*int32)(unsafe.Add(a, _consts[5]))
	o = T + h
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = a0
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 4
	U = h + 16
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(o))) = aV
	base.MemoryFill(m, T+U, int32(0), int32(32))
	V = 0
	*(*int32)(unsafe.Add(a, uint32(e+h))) = V
	f = e + c
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = base.F64_convert_i32_u(h)
	a1 = 72
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(a1)
	W = *(*int32)(unsafe.Add(a, _consts[20]))
	if W == V {
		goto d
	}
	if uint32(c) < uint32(W) {
		goto p
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[22]))
	X = int32(uint32(c) >> 5)
	Y = a2 + X&134217472 + X&224
	bM = *(*int64)(unsafe.Add(a, uint32(Y)))
	bN = *(*int64)(unsafe.Add(a, uint32(Y)+16))
	if bM&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(bN^-1) == 0 {
		goto d
	}
p:
	a3 = *(*int32)(unsafe.Add(a, _consts[21]))
	a4 = 1
	*(*uint8)(unsafe.Add(a, uint32(a3+int32(uint32(c)>>9)))) = uint8(a4)
d:
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	I = *(*float64)(unsafe.Add(a, uint32(l2)))
	a5 = 0
	Z = *(*int32)(unsafe.Add(a, _consts[23]))
	aa = Fn2542(m, a5, 6)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, _consts[5]))
	ab = aa + a6
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ab))) = Z + 315
	ac = b + 112
	a7 = 2
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(ad<<1)+uint32(_consts[1]))))
	z = ad * 12
	p = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[2])))
	a8 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[3])))
	if uint32(a8) <= uint32(p) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[2]))) = p + ae
	a9 = *(*int32)(unsafe.Add(a, _consts[4]))
	ba = 7
	*(*uint8)(unsafe.Add(a, uint32(a9+int32(uint32(p)>>4)))) = uint8(ba)
	q = p
r:
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ac))) = base.F64_convert_i32_u(q)
	bc = 0
	bd = *(*int32)(unsafe.Add(a, _consts[5]))
	r = bd + q
	*(*uint16)(unsafe.Add(a, uint32(r)+2)) = uint16(a7)
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(bc)
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = 65536
	af = q + 16
	ag = 2147483647
	if uint32(af) < uint32(ag) {
		goto s
	}
	ah = ag
t:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ah
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+112))
	i = e + base.I32_trunc_sat_f64_u(b8)
	be = 1538
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(be)
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = base.F64_convert_i32_u(aa)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 0
	bf = 2
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(bf)
	ai = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[24])))
	if ai != 0 {
		goto u
	}
	bg = 0
	bh = m.G0
	g = bh - 32
	m.G0 = g
	bi = *(*int32)(unsafe.Add(a, _consts[5]))
	j = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[25])))
	A = Fn2633(m, j, j)
	a = m.M
	aj = j << 3
	if aj == bg {
		goto v
	}
	B = *(*int32)(unsafe.Add(a, _consts[5]))
	bj = *(*int32)(unsafe.Add(a, uint32(B+A)+4))
	base.MemoryCopy(m, B+bj, B+87464, aj)
v:
	if j < 1 {
		goto w
	}
	bk = 0
	bl = *(*int32)(unsafe.Add(a, _consts[5]))
	C = 87464
	D = bk
	E = bl
x:
	aF = *(*int64)(unsafe.Add(a, uint32(E+C)))
	if aF&-8796093022208 != -1618481116086272 {
		ak = E
		goto y
	}
	bm = Fn2642(m, base.I32_wrap_i64(aF))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = base.F64_convert_i32_u(bm)
	aG = 72
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aG
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aG
	bO = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g))) = bO
	Fn2639(m, A, D, g)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, _consts[5]))
	ak = bn
y:
	al = D + 1
	if j != al {
		C = C + 8
		D = al
		E = ak
		goto x
	}
w:
	m.G0 = g + 32
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(A)
	aH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aH
	bP = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bR
	Fn1500(m, b+2208, b+80, 1057760, b+64)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
z:
	if base.I32_wrap_i64(v) == 0 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = I
	am = 0
	if v == 7 {
		goto B
	}
	d = am
C:
	if d == 0 {
		s = am
		goto D
	}
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(e+d)+6)))
	s = bp
D:
	H = *(*int64)(unsafe.Add(a, uint32(b)+120))
	w = *(*float64)(unsafe.Add(a, uint32(b)+112))
	if s == 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(e+s<<2&28)+uint32(_consts[26])))
	if int32(uint32(F)>>16) != s {
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(e+d)+12))
	an = e + bq
	ao = F & 65535
	ap = ao << 3
	*(*float64)(unsafe.Add(a, uint32(an+ap+F&65528)+8)) = w
	t = base.I32_wrap_i64(H)
	*(*uint8)(unsafe.Add(a, uint32(an+ao+ap&524224))) = uint8(t)
	if 2 < uint32(t) {
		goto E
	}
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(t)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = w
f:
	bA = 0
	aw = Fn2542(m, bA, 6)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, _consts[5]))
	ax = aw + bB
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ax))) = Z + 316
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = 6
	aJ = base.F64_convert_i32_u(aw)
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = I
	if d != 0 {
		goto F
	}
	u = 0
G:
	if u == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(e+u<<2&28)+uint32(_consts[27])))
	if int32(uint32(G)>>16) != u {
		goto g
	}
	bD = *(*int32)(unsafe.Add(a, uint32(e+d)+12))
	ay = e + bD
	az = G & 65535
	aA = az << 3
	*(*float64)(unsafe.Add(a, uint32(ay+aA+G&65528)+8)) = aJ
	bE = 6
	*(*uint8)(unsafe.Add(a, uint32(ay+az+aA&524224))) = uint8(bE)
	bF = 0
	aB = *(*int32)(unsafe.Add(a, _consts[20]))
	if aB == bF {
		goto b
	}
	if uint32(d) < uint32(aB) {
		goto H
	}
	bG = *(*int32)(unsafe.Add(a, _consts[22]))
	aC = int32(uint32(d) >> 5)
	aD = bG + aC&134217472 + aC&224
	b0 = *(*int64)(unsafe.Add(a, uint32(aD)))
	b1 = *(*int64)(unsafe.Add(a, uint32(aD)+16))
	if b0&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(b1^-1) == 0 {
		goto b
	}
H:
	bH = *(*int32)(unsafe.Add(a, _consts[21]))
	bI = 1
	*(*uint8)(unsafe.Add(a, uint32(bH+int32(uint32(d)>>9)))) = uint8(bI)
b:
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bK == 0 {
		goto I
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b7
J:
	m.G0 = b + 2224
	return
a:
	return
k:
	aQ = Fn2564(m, K, 37)
	a = m.M
	c = aQ
	goto l
n:
	aZ = Fn2564(m, S, 72)
	a = m.M
	h = aZ
	goto o
q:
	bb = Fn2564(m, ae, 7)
	a = m.M
	q = bb
	goto r
s:
	ah = af
	goto t
u:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(ai)
	goto z
A:
	Fn2562(m, 42, 67664)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	d = base.I32_trunc_sat_f64_u(I)
	goto C
h:
	bw = 0
	at = *(*int32)(unsafe.Add(a, _consts[20]))
	if at == bw {
		goto i
	}
	if uint32(c) < uint32(at) {
		goto K
	}
	bx = *(*int32)(unsafe.Add(a, _consts[22]))
	au = int32(uint32(c) >> 5)
	av = bx + au&134217472 + au&224
	bY = *(*int64)(unsafe.Add(a, uint32(av)))
	bZ = *(*int64)(unsafe.Add(a, uint32(av)+16))
	if bY&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(bZ^-1) == 0 {
		goto i
	}
K:
	by = *(*int32)(unsafe.Add(a, _consts[21]))
	bz = 1
	*(*uint8)(unsafe.Add(a, uint32(by+int32(uint32(c)>>9)))) = uint8(bz)
i:
	goto f
e:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bX
	Fn1576(m, b+2208, b+48, 87416, b+32, 1110320, 1)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(H)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = w
	if uint32(base.I32_wrap_i64(H)) < 3 {
		goto f
	}
	goto h
E:
	br = 0
	aq = *(*int32)(unsafe.Add(a, _consts[20]))
	if aq == br {
		goto j
	}
	if uint32(d) < uint32(aq) {
		goto L
	}
	bs = *(*int32)(unsafe.Add(a, _consts[22]))
	ar = int32(uint32(d) >> 5)
	as = bs + ar&134217472 + ar&224
	bS = *(*int64)(unsafe.Add(a, uint32(as)))
	bT = *(*int64)(unsafe.Add(a, uint32(as)+16))
	if bS&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(bT^-1) == 0 {
		goto j
	}
L:
	bt = *(*int32)(unsafe.Add(a, _consts[21]))
	bu = 1
	*(*uint8)(unsafe.Add(a, uint32(bt+int32(uint32(d)>>9)))) = uint8(bu)
j:
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(t)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = w
	goto h
F:
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(e+d)+6)))
	u = bC
	goto G
g:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b))) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b5
	Fn1576(m, b+2208, b+16, 87480, b, 1110464, 1)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto b
I:
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aI
	*(*int64)(unsafe.Add(a, uint32(l0))) = aI
	goto J
}
func Fn286(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var H, b, I, J, o, p, K, e, L, N, q, i, r, O, d, P int32
	var Q, f, R, j, k, l int32
	var s, t, u, S, T, U, V, v, W, X, Y, Z, aa, w, ab, ac int64
	var ad, ae, x, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int64
	var y, z, A, n, g, ar, B, C, as, D, c, E, F, G, h, at float64
	_ = P
	H = m.G0
	b = H - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(I-(b+192)) < 131073 {
		goto f
	}
	Fn946(m, b+192)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
f:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = s
	y = *(*float64)(unsafe.Add(a, uint32(l3)))
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	z = *(*float64)(unsafe.Add(a, uint32(l4)))
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if u != 1 {
		goto i
	}
	e = base.B2i32(t == 1) & base.F64_eq(y, z)
g:
	if e != 0 {
		goto j
	}
	c = base.F64_convert_i32_u(e)
b:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = c
	E = float64(0)
	if base.F64_gt(c, E)|base.F64_lt(c, E) != 0 {
		goto k
	}
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if w != 1 {
		goto l
	}
	F = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_ne(F, F) != 0 {
		goto c
	}
	h = float64(0)
d:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = h
k:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if R == 0 {
		goto m
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = am
	j = b + 16
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if k < 6 {
		goto h
	}
	if k&2147483519 == 67 {
		goto h
	}
	at = *(*float64)(unsafe.Add(a, uint32(j)))
	if base.B2i32(k != 7)|base.B2i32(base.I32_trunc_sat_f64_u(at) != 0) != 0 {
		l = j
		goto n
	}
h:
	l = b
n:
	an = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
o:
	m.G0 = b + 2240
	return
a:
	return
i:
	o = base.I32_wrap_i64(t)
	p = base.I32_wrap_i64(u)
	if p&-129 != 67 {
		goto p
	}
	if o&-129 == 67 {
		S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = S
		T = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(b)+144)) = T
		U = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(b)+128)) = U
		V = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+136)) = V
		K = Fn2655(m, b+144, b+128)
		a = m.M
		e = K
		goto g
	}
p:
	if p != o {
		c = float64(0)
		goto b
	}
	e = base.B2i32(base.I32_trunc_sat_f64_u(y) == base.I32_trunc_sat_f64_u(z))
	goto g
j:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 2
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	A = *(*float64)(unsafe.Add(a, uint32(l3)))
	n = float64(0)
	g = base.F64_convert_i32_u(base.B2i32(v != 1) | base.F64_ne(A, n))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = g
	if base.F64_gt(g, n)|base.F64_lt(g, n) != 0 {
		c = g
		goto b
	}
	if v == 1 {
		B = A
		goto q
	}
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = X
	Fn1125(m, b+160, b+112)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+160))
	B = ar
q:
	Y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if Y == 1 {
		q = l4
		goto r
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	Fn1125(m, b+160, b+96)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	q = b + 160
r:
	C = float64(1)
	as = *(*float64)(unsafe.Add(a, uint32(q)))
	if base.F64_eq(base.F64_div(float64(1), B), base.F64_div(C, as)) != 0 {
		goto s
	}
	D = float64(0)
t:
	c = D
	goto b
s:
	D = C
	goto t
c:
	x = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if x != 1 {
		goto u
	}
	G = *(*float64)(unsafe.Add(a, uint32(l4)))
	f = base.F64_ne(G, G)
e:
	h = base.F64_convert_i32_u(f)
	goto d
l:
	i = base.I32_wrap_i64(w)
	r = i & -129
	if r != 67 {
		goto v
	}
	if r == 67 {
		goto w
	}
v:
	if i != i {
		goto c
	}
	h = float64(0)
	goto d
w:
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ae
	O = Fn2655(m, b+80, b+64)
	a = m.M
	if O == 0 {
		goto c
	}
	h = float64(0)
	goto d
u:
	d = base.I32_wrap_i64(x)
	P = base.B2i32(d&-129 != 67)
	if d&-129 != 67 {
		goto x
	}
	if d&-129 == 67 {
		af = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
		ag = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
		ah = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
		ai = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = ai
		Q = Fn2655(m, b+48, b+32)
		a = m.M
		f = base.B2i32(Q == 0)
		goto e
	}
x:
	if d != d {
		f = 1
		goto e
	}
	f = 0
	goto e
m:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aq
	goto o
}
func Fn308(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aI, b, aJ, aK, aL, aM, aN, aO, aP, O, aQ, P, Q, z, l, aR int32
	var aS, aT, aU, n, aV, aW, o, R, S, T, p, f, aX, aY, U, aZ int32
	var a0, d, a1, i, A, V, B, a2, a3, a4, C, D, E, a5, a6, W int32
	var X, a7, Y, a8, Z, aa, F, q, a9, ba, bb, bc, r, bd, be, s int32
	var ab, ac, ad, t, g, bf, bg, ae, bh, bi, e, bj, j, G, af, H int32
	var bk, bl, bm, I, J, K, bn, bo, ag, ah, bp, u, ai, aj, ak, L int32
	var v, bq, br, bs, k, w, al, bt, am, bu, N, an, ao, bv, bw, ap int32
	var bx int32
	var h, aq, x, by, ar, bz, bA, bB, as, at, bC, au, bD, bE, bF, bG int64
	var av, aw, bH, ax, bI, bJ, bK, bL, bM, bN, bO, ay, az, aA, aB, aC int64
	var y, aD, aE, bP, bQ, bR int64
	var aF, aG, aH, bS, bT, bU, bV, c float64
	aI = m.G0
	b = aI - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(aJ-(b+304)) < 131073 {
		goto d
	}
	Fn946(m, b+304)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
d:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = h
	aL = *(*int32)(unsafe.Add(a, _consts[28]))
	if aL != 0 {
		aF = float64(57680)
		goto i
	}
	aM = Fn1370(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aF = base.F64_convert_i32_u(aM)
i:
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aF
	aq = 6
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aq
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = x
	by = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = by
	Fn1463(m, b+288, b+144, b+128)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(ar+-1) {
		goto j
	}
	aG = *(*float64)(unsafe.Add(a, uint32(l2)))
	aH = float64(0)
	if base.F64_gt(aG, aH)|base.F64_lt(aG, aH) == 1 {
		goto e
	}
f:
	bU = *(*float64)(unsafe.Add(a, uint32(l1)))
	bG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	Y = b + 256
	a8 = 2
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(Z<<1)+uint32(_consts[1]))))
	F = Z * 12
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[2])))
	a9 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[3])))
	if uint32(a9) <= uint32(q) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[2]))) = q + aa
	ba = *(*int32)(unsafe.Add(a, _consts[4]))
	bb = 7
	*(*uint8)(unsafe.Add(a, uint32(ba+int32(uint32(q)>>4)))) = uint8(bb)
	r = q
l:
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(Y))) = base.F64_convert_i32_u(r)
	bd = 0
	be = *(*int32)(unsafe.Add(a, _consts[5]))
	s = be + r
	*(*uint16)(unsafe.Add(a, uint32(s)+2)) = uint16(a8)
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(bd)
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = 65536
	ab = r + 16
	ac = 2147483647
	if uint32(ab) < uint32(ac) {
		goto m
	}
	ad = ac
n:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ad
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	bV = *(*float64)(unsafe.Add(a, uint32(b)+256))
	g = t + base.I32_trunc_sat_f64_u(bV)
	bf = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(bf)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(bG)
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = bU
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4679454417605361664
	bg = 2
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(bg)
	ae = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[29])))
	if ae != 0 {
		goto o
	}
	bh = 0
	bi = m.G0
	e = bi - 32
	m.G0 = e
	bj = *(*int32)(unsafe.Add(a, _consts[5]))
	j = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[31])))
	G = Fn2633(m, j, j)
	a = m.M
	af = j << 3
	if af == bh {
		goto p
	}
	H = *(*int32)(unsafe.Add(a, _consts[5]))
	bk = *(*int32)(unsafe.Add(a, uint32(H+G)+4))
	base.MemoryCopy(m, H+bk, H+107000, af)
p:
	if j < 1 {
		goto q
	}
	bl = 0
	bm = *(*int32)(unsafe.Add(a, _consts[5]))
	I = 107000
	J = bl
	K = bm
r:
	av = *(*int64)(unsafe.Add(a, uint32(K+I)))
	if av&-8796093022208 != -1618481116086272 {
		ag = K
		goto s
	}
	bn = Fn2642(m, base.I32_wrap_i64(av))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_convert_i32_u(bn)
	aw = 72
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aw
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aw
	bH = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = bH
	Fn2639(m, G, J, e)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, _consts[5]))
	ag = bo
s:
	ah = J + 1
	if j != ah {
		I = I + 8
		J = ah
		K = ag
		goto r
	}
q:
	m.G0 = e + 32
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(G)
	ax = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ax
	bI = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bK
	Fn1500(m, b+192, b+64, 1069640, b+48)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	u = t
b:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bM
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	aj = 72
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(ai<<1)+uint32(_consts[1]))))
	L = ai * 12
	v = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[2])))
	bq = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[3])))
	if uint32(bq) <= uint32(v) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[2]))) = v + ak
	br = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(br+int32(uint32(v)>>4)))) = uint8(aj)
	k = v
u:
	w = u + k
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = k + 16
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	bN = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bO
	al = b + 32
	c = *(*float64)(unsafe.Add(a, uint32(al)))
	ay = *(*int64)(unsafe.Add(a, uint32(al)+8))
	az = ay + -1
	if 3 < uint64(az) {
		goto c
	}
	switch base.I32_wrap_i64(az) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto v
	}
	aA = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(aA) {
		goto w
	}
	aB = aA
x:
	y = aB
g:
	bv = 0
	bw = *(*int32)(unsafe.Add(a, _consts[5]))
	ap = bw + k
	*(*int32)(unsafe.Add(a, uint32(ap))) = 1
	if y == 0 {
		goto y
	}
	aD = y
z:
	*(*int64)(unsafe.Add(a, uint32(ap+bv)+16)) = aD
	*(*int32)(unsafe.Add(a, uint32(w))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(k)
	aE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aE
	bP = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = bR
	Fn1272(m, l0, b+16, b)
	a = m.M
	bx = m.ExcPending
	if bx == 0 {
		m.G0 = b + 2352
		return
	}
a:
	return
e:
	bS = *(*float64)(unsafe.Add(a, uint32(l1)))
	bB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	O = b + 256
	aQ = 2
	P = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(P<<1)+uint32(_consts[1]))))
	z = P * 12
	l = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[2])))
	aR = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[3])))
	if uint32(aR) <= uint32(l) {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[2]))) = l + Q
	aS = *(*int32)(unsafe.Add(a, _consts[4]))
	aT = 7
	*(*uint8)(unsafe.Add(a, uint32(aS+int32(uint32(l)>>4)))) = uint8(aT)
	n = l
B:
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(O))) = base.F64_convert_i32_u(n)
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[5]))
	o = aW + n
	*(*uint16)(unsafe.Add(a, uint32(o)+2)) = uint16(aQ)
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(aV)
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = 65536
	R = n + 16
	S = 2147483647
	if uint32(R) < uint32(S) {
		goto C
	}
	T = S
D:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = T
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	bT = *(*float64)(unsafe.Add(a, uint32(b)+256))
	f = p + base.I32_trunc_sat_f64_u(bT)
	aX = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(aX)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(bB)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = bS
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4679455517116989440
	aY = 2
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(aY)
	U = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[32])))
	if U != 0 {
		goto E
	}
	aZ = 0
	a0 = m.G0
	d = a0 - 32
	m.G0 = d
	a1 = *(*int32)(unsafe.Add(a, _consts[5]))
	i = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[33])))
	A = Fn2633(m, i, i)
	a = m.M
	V = i << 3
	if V == aZ {
		goto F
	}
	B = *(*int32)(unsafe.Add(a, _consts[5]))
	a2 = *(*int32)(unsafe.Add(a, uint32(B+A)+4))
	base.MemoryCopy(m, B+a2, B+106968, V)
F:
	if i < 1 {
		goto G
	}
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[5]))
	C = 106968
	D = a3
	E = a4
H:
	as = *(*int64)(unsafe.Add(a, uint32(E+C)))
	if as&-8796093022208 != -1618481116086272 {
		W = E
		goto I
	}
	a5 = Fn2642(m, base.I32_wrap_i64(as))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_convert_i32_u(a5)
	at = 72
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = at
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = at
	bC = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = bC
	Fn2639(m, A, D, d)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, _consts[5]))
	W = a6
I:
	X = D + 1
	if i != X {
		C = C + 8
		D = X
		E = W
		goto H
	}
G:
	m.G0 = d + 32
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(A)
	au = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = au
	bD = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bF
	Fn1500(m, b+192, b+96, 1069568, b+80)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	u = p
	goto b
j:
	if ar == 0 {
		goto f
	}
	bz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bA
	aP = Fn2548(m, b+112)
	a = m.M
	if aP == 0 {
		goto f
	}
	goto e
A:
	aU = Fn2564(m, Q, 7)
	a = m.M
	n = aU
	goto B
C:
	T = R
	goto D
E:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(U)
	u = p
	goto b
k:
	bc = Fn2564(m, aa, 7)
	a = m.M
	r = bc
	goto l
m:
	ad = ab
	goto n
o:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(ae)
	u = t
	goto b
t:
	bs = Fn2564(m, ak, aj)
	a = m.M
	k = bs
	goto u
c:
	y = ay<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto g
v:
	if base.F64_ge(c, float64(0)) == 0 {
		goto J
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
J:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto h
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto h
	}
	ao = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
K:
	y = base.I64_extend_i32_u(ao) | -2212217395085312
	goto g
w:
	aB = 9221120237041090560
	goto x
h:
	bt = 0
	am = Fn2542(m, bt, 4)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, _consts[5]))
	N = am + bu
	aC = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(N))) = base.F64_lt(c, float64(0))
	if uint64(aC) < 4294967296 {
		goto L
	}
	an = 2
M:
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = an
	ao = am
	goto K
L:
	an = 1
	goto M
y:
	aD = -2243003720663040
	goto z
}
func Fn326(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var U, b, V, W, r, g, h, s, X, i, t, Y, u, v, w, n int32
	var j, Z, aa, ab, f, k, x, ac, y, ad, o, z, A, ae, af, B int32
	var ag, ah, ai int32
	var C, D, aj, ak, al, am, E, an, ao, ap, aq, F, G, H, I, J int64
	var K, L, l, N, e, O, P, Q, ar, c, as, at, au, av, R int64
	var p, S, q, T, d float64
	U = m.G0
	b = U - 2448
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(V-(b+384)) < 131073 {
		goto f
	}
	Fn946(m, b+384)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto d
	}
f:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = C
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	g = r + l1
	p = *(*float64)(unsafe.Add(a, uint32(g)+2440))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2448)))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = base.I64_extend_i32_u(h)
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = p
	S = *(*float64)(unsafe.Add(a, uint32(l2)))
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if D != 1 {
		goto i
	}
	if h != 1 {
		goto a
	}
	if base.F64_ne(S, p) != 0 {
		goto a
	}
b:
	u = 72
	v = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[1]))))
	n = v * 12
	j = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[2])))
	Z = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[3])))
	if uint32(Z) <= uint32(j) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[2]))) = j + w
	aa = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(aa+int32(uint32(j)>>4)))) = uint8(u)
	f = j
k:
	k = r + f
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	F = 4647204642051063808
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = F
	G = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = F
	x = b + 144
	d = *(*float64)(unsafe.Add(a, uint32(x)))
	H = *(*int64)(unsafe.Add(a, uint32(x)+8))
	I = H + -1
	if 3 < uint64(I) {
		goto e
	}
	switch base.I32_wrap_i64(I) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto l
	}
	J = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(J) {
		goto m
	}
	K = J
n:
	l = K
g:
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[5]))
	B = af + f
	*(*int32)(unsafe.Add(a, uint32(B))) = 1
	if l == 0 {
		goto o
	}
	N = l
p:
	*(*int64)(unsafe.Add(a, uint32(B+ae)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	O = 4647204642051063808
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e
	P = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(f)
	Q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Q
	ar = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ar
	Fn840(m, b+368, b+128, b+112, b+96, b+80)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto d
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	as = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = at
	Fn1108(m, b+272, b+64, b+48, b+32, b+16)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto d
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = av
	Fn2560(m, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return
c:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	m.G0 = b + 2448
	return
a:
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 37
	q = *(*float64)(unsafe.Add(a, uint32(g)+2456))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2464)))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = base.I64_extend_i32_u(i)
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = q
	T = *(*float64)(unsafe.Add(a, uint32(l2)))
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if E != 1 {
		goto q
	}
	if i != 1 {
		goto c
	}
	if base.F64_ne(T, q) != 0 {
		goto c
	}
	goto b
i:
	s = base.I32_wrap_i64(D)
	if s&-129 != 67 {
		goto r
	}
	if h&127 == 67 {
		goto s
	}
r:
	if s != h {
		goto a
	}
	if base.I32_trunc_sat_f64_u(S) != base.I32_trunc_sat_f64_u(p) {
		goto a
	}
	goto b
s:
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = am
	X = Fn2655(m, b+208, b+192)
	a = m.M
	if X != 0 {
		goto b
	}
	goto a
q:
	t = base.I32_wrap_i64(E)
	if t&-129 != 67 {
		goto t
	}
	if i&127 == 67 {
		goto u
	}
t:
	if t != i {
		goto c
	}
	if base.I32_trunc_sat_f64_u(T) == base.I32_trunc_sat_f64_u(q) {
		goto b
	}
	goto c
u:
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aq
	Y = Fn2655(m, b+176, b+160)
	a = m.M
	if Y == 0 {
		goto c
	}
	goto b
j:
	ab = Fn2564(m, w, u)
	a = m.M
	f = ab
	goto k
e:
	l = H<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto g
l:
	if base.F64_ge(d, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto e
	}
v:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto h
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto h
	}
	A = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
w:
	l = base.I64_extend_i32_u(A) | -2212217395085312
	goto g
m:
	K = 9221120237041090560
	goto n
h:
	ac = 0
	y = Fn2542(m, ac, 4)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, _consts[5]))
	o = y + ad
	L = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(o))) = base.F64_lt(d, float64(0))
	if uint64(L) < 4294967296 {
		goto x
	}
	z = 2
y:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = z
	A = y
	goto w
x:
	z = 1
	goto y
o:
	N = -2243003720663040
	goto p
}
func Fn346(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var t, b, u, v, w, f, x, y, z, A, B, C, D, E, g, h int32
	var i, F, G, H, I, J int32
	var j, K, L, N, O, P, c, k, Q, R, S, T, U, V, W, X int64
	var Y, Z, aa, ab, ac, ad, ae, af, ag, ah, l, n, ai, aj, ak, al int64
	var am, o, an, ao, ap, p, q, aq, ar, as, at int64
	var au, d, r, e, s float64
	t = m.G0
	b = t - 2512
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(u-(b+464)) < 131073 {
		goto b
	}
	Fn946(m, b+464)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = j
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	f = w + l1
	K = int64(*(*uint8)(unsafe.Add(a, uint32(f)+3424)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = K
	au = *(*float64)(unsafe.Add(a, uint32(f)+3416))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = au
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = P
	Fn2673(m, b+400, b+272, 87720, 1412576)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	k = 7
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	Q = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	W = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = X
	Fn2501(m, b+448, b+256, b+240, b+224, b+208, b+192, b+176)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ab
	Fn2673(m, b+432, b+160, 87784, 1412648)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ad
	Fn2673(m, b+416, b+144, 69592, 1412720)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ah
	Fn46(m, l2, l1, b+128, b+112)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto c
	}
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	n = 4674752905884991488
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = n
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	Fn1266(m, b+384, b+96, b+80, -1554927784)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if ak == 1 {
		g = b + 384
		goto d
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	Fn1125(m, b+304, b+64)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	g = b + 304
d:
	d = *(*float64)(unsafe.Add(a, uint32(g)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto e
	}
	i = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
f:
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_s(i | 2)
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	Fn1576(m, b+448, b+48, 32888, b+32, 1412792, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G == 0 {
		goto g
	}
	p = 7
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = p
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ar = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aq
	Fn1576(m, b+304, b+16, 87816, b, 1412864, 1)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
		at = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = at
		m.G0 = b + 2512
		return
	}
a:
	return
g:
	Fn2562(m, 42, 67664)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn2562(m, 42, 67664)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		h = 0
		goto h
	}
	r = float64(4.294967296e+09)
	e = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), r)), d)
	if base.F64_lt(e, float64(0)) != 0 {
		goto i
	}
	s = e
j:
	h = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
h:
	i = h
	goto f
i:
	s = base.F64_add(e, r)
	goto j
}
func Fn364(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ae, b, af, ag, x, y, n, h, ah, ai, aj, ak, c, al, z, am int32
	var A, an, B, ao, C, D, o, i, ap, aq, ar, as, j, at, au, k int32
	var E, F, G, p, f, av, aw, H, ax, ay, d, az, g, q, I, r int32
	var aA, aB, aC, s, t, u, aD, aE, J, K, aF, L, aG, N, aH, O int32
	var P, aI, aJ, aK, aL, aM, Q, aN, R, aO, v, aP, aQ, aR int32
	var e, S, T, aS, U, aT, aU, aV, V, aW, aX, w, aY, l, W, X int64
	var Y, aZ, a0, a1, a2, a3, Z, a4, a5, aa, a6, a7, ab, ac, a8, a9 int64
	var ad, ba, bb float64
	ae = m.G0
	b = ae - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(af-(b+352)) < 131073 {
		goto d
	}
	Fn946(m, b+352)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	x = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[1]))))
	n = x * 12
	h = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[2])))
	ah = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[3])))
	if uint32(ah) <= uint32(h) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[2]))) = h + y
	ai = *(*int32)(unsafe.Add(a, _consts[4]))
	aj = 37
	*(*uint8)(unsafe.Add(a, uint32(ai+int32(uint32(h)>>4)))) = uint8(aj)
	c = h
g:
	al = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(al+c))) = 0
	z = 0
	am = *(*int32)(unsafe.Add(a, _consts[5]))
	A = am + c + z
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(A)+16)) = uint8(z)
	an = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(an+c)+4)) = 1
	B = b + 336
	ao = 2
	C = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[1]))))
	o = C * 12
	i = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[2])))
	ap = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[3])))
	if uint32(ap) <= uint32(i) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[2]))) = i + D
	aq = *(*int32)(unsafe.Add(a, _consts[4]))
	ar = 7
	*(*uint8)(unsafe.Add(a, uint32(aq+int32(uint32(i)>>4)))) = uint8(ar)
	j = i
i:
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_convert_i32_u(j)
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[5]))
	k = au + j
	*(*uint16)(unsafe.Add(a, uint32(k)+2)) = uint16(ao)
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(at)
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = 65536
	E = j + 16
	F = 2147483647
	if uint32(E) < uint32(F) {
		goto j
	}
	G = F
k:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = G
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	ad = *(*float64)(unsafe.Add(a, uint32(b)+336))
	f = p + base.I32_trunc_sat_f64_u(ad)
	av = 50115
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(av)
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 4679437924930945024
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4679437375175131136
	aw = 2
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(aw)
	H = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[35])))
	if H != 0 {
		goto l
	}
	ax = 0
	ay = m.G0
	d = ay - 32
	m.G0 = d
	az = *(*int32)(unsafe.Add(a, _consts[5]))
	g = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[36])))
	q = Fn2633(m, g, g)
	a = m.M
	I = g << 3
	if I == ax {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	aA = *(*int32)(unsafe.Add(a, uint32(r+q)+4))
	base.MemoryCopy(m, r+aA, r+68456, I)
m:
	if g < 1 {
		goto n
	}
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[5]))
	s = 68456
	t = aB
	u = aC
o:
	S = *(*int64)(unsafe.Add(a, uint32(u+s)))
	if S&-8796093022208 != -1618481116086272 {
		J = u
		goto p
	}
	aD = Fn2642(m, base.I32_wrap_i64(S))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_convert_i32_u(aD)
	T = 72
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = T
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = T
	aS = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = aS
	Fn2639(m, q, t, d)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, _consts[5]))
	J = aE
p:
	K = t + 1
	if g != K {
		s = s + 8
		t = K
		u = J
		goto o
	}
n:
	m.G0 = d + 32
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(q)
	U = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = U
	aT = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aV
	Fn1500(m, b+240, b+160, 1052864, b+144)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
q:
	L = p + c
	V = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*uint8)(unsafe.Add(a, uint32(L)+16)) = uint8(V)
	*(*float64)(unsafe.Add(a, uint32(L)+8)) = ad
	if uint32(base.I32_wrap_i64(V)) < 3 {
		goto b
	}
	aG = 0
	N = *(*int32)(unsafe.Add(a, _consts[20]))
	if N == aG {
		goto b
	}
	if uint32(c) < uint32(N) {
		goto r
	}
	aH = *(*int32)(unsafe.Add(a, _consts[22]))
	O = int32(uint32(c) >> 5)
	P = aH + O&134217472 + O&224
	aW = *(*int64)(unsafe.Add(a, uint32(P)))
	aX = *(*int64)(unsafe.Add(a, uint32(P)+16))
	if aW&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aX^-1) == 0 {
		goto b
	}
r:
	aI = *(*int32)(unsafe.Add(a, _consts[21]))
	aJ = 1
	*(*uint8)(unsafe.Add(a, uint32(aI+int32(uint32(c)>>9)))) = uint8(aJ)
b:
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = w
	aY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aY
	if w == 0 {
		goto e
	}
	if w != 7 {
		goto s
	}
	ba = *(*float64)(unsafe.Add(a, uint32(b)+336))
	if base.I32_trunc_sat_f64_u(ba) == 0 {
		goto e
	}
s:
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = l
	W = 4679410986896064512
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	X = 4679445621512339456
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	Fn1290(m, b+320, b+128, b+112)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[23]))
	Q = Fn2542(m, aL, 6)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, _consts[5]))
	R = Q + aN
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(R))) = aM + 23
	Y = 6
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(Q)
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Y
	Fn1740(m, b+288, b+96, b+80, b+64)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if v < 6 {
		goto c
	}
	bb = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if base.B2i32(v == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bb) == 0) != 0 {
		goto c
	}
	if v|128 == 195 {
		goto c
	}
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Z
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a5
	aa = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	Fn1254(m, b+272, b+48, b+32)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
t:
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ab
	ac = 4679441773221642240
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ab
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a9
	Fn1295(m, l0, b+16, b)
	a = m.M
	aQ = m.ExcPending
	if aQ == 0 {
		m.G0 = b + 2400
		return
	}
a:
	return
f:
	ak = Fn2564(m, y, 37)
	a = m.M
	c = ak
	goto g
h:
	as = Fn2564(m, D, 7)
	a = m.M
	j = as
	goto i
j:
	G = E
	goto k
l:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(H)
	goto q
e:
	Fn2562(m, 42, 68480)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a7
	goto t
}
func Fn370(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, b, s, t, u, c, v, w, x, y, z, A, B, C, D, E int32
	var F, G, H int32
	var d, e, I, J, f, K, L, g, h, i, N, O, j, P, Q, R int64
	var S, k, T, l, n, o, U, V, p, W, X, Y, Z, aa, ab, q int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al float64
	r = m.G0
	b = r - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(s-(b+320)) < 131073 {
		goto c
	}
	Fn946(m, b+320)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	c = u + l1
	ac = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ac
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	I = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = I
	Fn2673(m, b+272, b+160, 70032, 1083392)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if J != 1 {
		goto d
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+272))
	if base.F64_eq(ad, float64(0)) != 0 {
		goto e
	}
d:
	ae = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ae
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	K = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = K
	Fn2673(m, b+272, b+144, 70032, 1083464)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if L != 1 {
		goto b
	}
	af = *(*float64)(unsafe.Add(a, uint32(b)+272))
	if base.F64_ne(af, float64(-1)) != 0 {
		goto b
	}
e:
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = g
	ag = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ag
	if g == 0 {
		goto f
	}
	h = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	i = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	N = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	Fn1576(m, b+272, b+128, 70032, b+112, 1083536, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = j
	ah = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ah
	if j == 0 {
		goto g
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = S
	Fn1576(m, b+192, b+96, 70048, b+80, 1083608, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	ai = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ai
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	T = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	Fn2673(m, b+192, b+64, 68640, 1083680)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if A != 0 {
		goto b
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+192))
	if base.I32_trunc_sat_f64_u(aj) != 0 {
		goto b
	}
	l = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = l
	ak = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = ak
	if l == 0 {
		goto h
	}
	n = 4679454417605361664
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	U = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	Fn1576(m, b+192, b+48, 68640, b+32, 1083752, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	p = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = p
	al = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = al
	if p == 0 {
		goto i
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z
	Fn1576(m, b+192, b+16, 4392, b, 1083824, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if D == 0 {
		goto j
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
k:
	m.G0 = b + 2368
	return
a:
	return
i:
	Fn2562(m, 42, 67664)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn2562(m, 42, 67664)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn2562(m, 42, 67664)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn2562(m, 42, 67664)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto k
}
func Fn383(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var u, b, v, w, x, y, i, z, A, B, C, d, D, E, e, F int32
	var G, H, f, g, h int32
	var c, I, J, K, L, j, N, O, k, l, P, Q, n, R, S, o int64
	var p, T, U, q, V, W, r, X, Y, s, Z, aa, t, ab, ac, ad int64
	var ae, af, ag, ah, ai int64
	var aj, ak, al, am float64
	u = m.G0
	b = u - 2464
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(v-(b+416)) < 131073 {
		goto d
	}
	Fn946(m, b+416)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x != 195 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, _consts[5]))
	aj = *(*float64)(unsafe.Add(a, uint32(l3)))
	i = y + base.I32_trunc_sat_f64_u(aj)
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if z < 1 {
		goto e
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(A)
g:
	j = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = j
	N = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = O
	k = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	Fn1741(m, b+368, b+176, b+160)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if d < 6 {
		goto b
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+368))
	if base.B2i32(d == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ak) == 0) != 0 {
		goto b
	}
	if d|128 == 195 {
		goto b
	}
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = l
	P = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Q
	n = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l
	Fn1254(m, b+352, b+144, b+128)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
h:
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = o
	p = 4681202091337711616
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	T = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = U
	Fn1295(m, b+336, b+112, b+96)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if e < 6 {
		goto c
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+336))
	if base.B2i32(e == 7)&base.B2i32(base.I32_trunc_sat_f64_u(al) == 0) != 0 {
		goto c
	}
	if e|128 == 195 {
		goto c
	}
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = q
	V = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = W
	r = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	Fn1254(m, b+320, b+80, b+64)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
i:
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = s
	Z = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aa
	t = 4679921160291352576
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	Fn1295(m, b+304, b+48, b+32)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if H == 0 {
		goto j
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	f = b + 16
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g < 6 {
		goto f
	}
	if g&2147483519 == 67 {
		goto f
	}
	am = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(am) != 0) != 0 {
		h = f
		goto k
	}
f:
	h = b
k:
	af = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ag
l:
	m.G0 = b + 2464
	return
a:
	return
e:
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = L
	Fn1754(m, b+384, b+208, b+192)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto g
b:
	R = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = S
	goto h
c:
	X = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = Y
	goto i
j:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ai
	goto l
}
func Fn414(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var t, b, u, v, w, f, x, y, z, A, B, C, D, g, h, i int32
	var E, F, G, H, I, J int32
	var j, K, L, N, c, k, O, P, Q, R, S, T, U, V, W, X int64
	var Y, Z, aa, ab, ac, ad, l, n, ae, af, ag, ah, ai, o, aj, ak int64
	var al, am, an, p, q, ao, ap, aq, ar int64
	var as, d, r, e, s float64
	t = m.G0
	b = t - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(u-(b+448)) < 131073 {
		goto b
	}
	Fn946(m, b+448)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = j
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	f = w + l1
	K = int64(*(*uint8)(unsafe.Add(a, uint32(f)+3424)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = K
	as = *(*float64)(unsafe.Add(a, uint32(f)+3416))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = as
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = N
	Fn2673(m, b+400, b+272, 87720, 1460744)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	k = 7
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	O = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	U = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = V
	Fn2501(m, b+432, b+256, b+240, b+224, b+208, b+192, b+176)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Z
	Fn2673(m, b+416, b+160, 87784, 1460816)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ad
	Fn42(m, l2, l1, b+144, b+128)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if B == 0 {
		goto c
	}
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	n = 4674752905884991488
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = n
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	Fn1266(m, b+384, b+112, b+96, -1554927784)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if ag == 1 {
		g = b + 384
		goto d
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ai
	Fn1125(m, b+304, b+80)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	g = b + 304
d:
	d = *(*float64)(unsafe.Add(a, uint32(g)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto e
	}
	i = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
f:
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_s(i | 2)
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	Fn1576(m, b+432, b+64, 32888, b+48, 1460888, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = an
	Fn411(m, b+304, l1, b+32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G == 0 {
		goto g
	}
	p = 7
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = p
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ao
	Fn1576(m, b+304, b+16, 87816, b, 1460960, 1)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aq
		ar = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = ar
		m.G0 = b + 2496
		return
	}
a:
	return
g:
	Fn2562(m, 42, 67664)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn2562(m, 42, 67664)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		h = 0
		goto h
	}
	r = float64(4.294967296e+09)
	e = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), r)), d)
	if base.F64_lt(e, float64(0)) != 0 {
		goto i
	}
	s = e
j:
	h = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
h:
	i = h
	goto f
i:
	s = base.F64_add(e, r)
	goto j
}
func Fn471(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var t, b, u, v, w, x, y, z, A, B, C, D, E, F, d, G int32
	var H, e, I, f, J, g, h, K, L, N, i, O, P int32
	var c, j, Q, R, S, T, U, k, V, W, X, Y, Z, aa, ab, l int64
	var ac, n, o, ad, ae, af, ag, p, ah, ai, aj, ak, al, am, an, ao int64
	var q, ap, r, aq, ar, as, at, s int64
	var au, av, aw, ax, ay, az float64
	t = m.G0
	b = t - 2320
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(u-(b+256)) < 131073 {
		goto d
	}
	Fn946(m, b+256)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = c
	j = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = j
	Q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if Q != j {
		goto i
	}
	au = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_lt(au, float64(0)) == 0 {
		goto e
	}
b:
	aa = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	ab = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	Fn2673(m, b+2304, b+64, 68312, 1100888)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aw
	l = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	ac = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ac
	Fn2673(m, b+224, b+48, 68112, 1100960)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = 4679758432570441728
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = n
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	ad = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	Fn1728(m, b+2304, b+32, b+16, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto j
	}
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = at
k:
	m.G0 = b + 2320
	return
a:
	return
f:
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = 0
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = p
	ah = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if ah != p {
		goto l
	}
	ax = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_gt(ax, float64(0)) != 0 {
		goto g
	}
m:
	N = *(*int32)(unsafe.Add(a, _consts[5]))
	i = N + l1
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+224)) = uint8(O)
	*(*int64)(unsafe.Add(a, uint32(i)+216)) = 4617315517961601024
	goto c
e:
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = 4638496509959077888
	k = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = k
	V = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if V != k {
		goto n
	}
	av = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_gt(av, float64(125)) != 0 {
		goto b
	}
	goto f
i:
	R = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = U
	w = Fn2667(m, b+192, b+176)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 1 {
		goto b
	}
	goto e
n:
	W = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Z
	y = Fn2667(m, b+160, b+144)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != -1 {
		goto f
	}
	goto b
g:
	am = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if am == 1 {
		d = l4
		goto o
	}
	an = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ao
	Fn1125(m, b+2304, b+96)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = b + 2304
o:
	ay = *(*float64)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_div(float64(1000), ay)
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	ap = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ap
	Fn1062(m, b+240, b+80)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+240))
	H = *(*int32)(unsafe.Add(a, _consts[5]))
	e = H + l1
	r = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*uint8)(unsafe.Add(a, uint32(e)+224)) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(e)+216)) = az
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto c
	}
	I = 0
	f = *(*int32)(unsafe.Add(a, _consts[20]))
	if f == I {
		goto h
	}
	if uint32(l1) < uint32(f) {
		goto p
	}
	J = *(*int32)(unsafe.Add(a, _consts[22]))
	g = int32(uint32(l1) >> 5)
	h = J + g&134217472 + g&224
	aq = *(*int64)(unsafe.Add(a, uint32(h)))
	ar = *(*int64)(unsafe.Add(a, uint32(h)+16))
	if aq&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(ar^-1) == 0 {
		goto h
	}
p:
	K = *(*int32)(unsafe.Add(a, _consts[21]))
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(K+int32(uint32(l1)>>9)))) = uint8(L)
h:
	goto c
l:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = al
	D = Fn2667(m, b+128, b+112)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != -1 {
		goto m
	}
	goto g
j:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto k
}
func Fn487(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var t, b, u, v, w, x, y, z, A, B, d, C, D, E, F, e int32
	var G, H, I, J, K int32
	var f, L, N, O, P, g, h, Q, R, S, T, U, V, i, j, k int64
	var l, n, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, c, ai int64
	var aj, ak, al, am, o, p, an, ao, q int64
	var ap, r, s float64
	t = m.G0
	b = t - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(u-(b+336)) < 131073 {
		goto d
	}
	Fn946(m, b+336)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
d:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = N
	Fn2673(m, b+304, b+208, 68704, 1268216)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = P
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if x == 0 {
		goto e
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g
	h = 7
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	Fn1576(m, b+272, b+192, 68704, b+176, 1268288, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = T
	z = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if z != 7 {
		goto f
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+320))
	if base.I32_trunc_sat_f64_u(ap) == 0 {
		goto c
	}
f:
	U = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = V
	Fn2673(m, b+272, b+160, 4208, 1268360)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = i
	j = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = i
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B == 0 {
		goto g
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+320))
	k = *(*int64)(unsafe.Add(a, uint32(b)+328))
	d = base.I32_wrap_i64(k)
h:
	l = 4679455517116989440
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = l
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	Fn1576(m, b+272, b+144, 68640, b+128, 1268432, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ad
	Fn1576(m, b+272, b+112, 68688, b+96, 1268504, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = af
	Fn489(m, b+272, b+80)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah
	Fn2673(m, b+288, b+64, 4208, 1268576)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = c
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l3))) = ai
	s = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if c != 1 {
		goto i
	}
	if k != 1 {
		goto b
	}
	if base.F64_eq(s, r) != 0 {
		goto c
	}
b:
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H != 0 {
		goto h
	}
g:
	Fn2562(m, 42, 67664)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	o = 7
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = o
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = p
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = an
	Fn1576(m, b+272, b+16, 73800, b, 1268648, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	m.G0 = b + 2384
	return
e:
	Fn2562(m, 42, 67664)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	e = base.I32_wrap_i64(c)
	if e&-129 != 67 {
		goto j
	}
	if d&-129 == 67 {
		goto k
	}
j:
	if e != d {
		goto b
	}
	if base.I32_trunc_sat_f64_u(s) != base.I32_trunc_sat_f64_u(r) {
		goto b
	}
	goto c
k:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = am
	G = Fn2655(m, b+48, b+32)
	a = m.M
	if G != 0 {
		goto c
	}
	goto b
	goto b
}
func Fn513(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var Q, b, R, S, T, U, V, W, X, Y, Z, aa, u, ab, v, w int32
	var ac, x, y, o, j, ad, ae, af, ag, k, ah, ai, l, z, A, B int32
	var C, d, aj, ak, al, D, am, an, c, ao, h, p, E, q, ap, aq int32
	var ar, r, s, t, as, at, F, G, au, av, aw int32
	var e, ax, ay, i, az, aA, aB, aC, aD, aE, f, aF, aG, aH, aI, H int64
	var I, J, aJ, K, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, L int64
	var g, N, n, O, P, aV float64
	Q = m.G0
	b = Q - 2304
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(R-(b+240)) < 131073 {
		goto d
	}
	Fn946(m, b+240)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	ax = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ay
	Fn2673(m, b+2288, b+160, 105800, 1313432)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	i = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = g
	if 1 < uint64(i+-1) {
		goto g
	}
	N = float64(0)
	if base.F64_gt(g, N)|base.F64_lt(g, N) == 1 {
		goto e
	}
	n = g
	f = i
b:
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	if 1 < uint64(f+-1) {
		goto h
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+224))
	P = float64(0)
	if base.F64_gt(O, P)|base.F64_lt(O, P) == 1 {
		goto f
	}
c:
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aw == 0 {
		goto i
	}
	aT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aU
j:
	m.G0 = b + 2304
	return
a:
	return
e:
	aB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aC
	Fn2673(m, b+224, b+128, 105816, 1313504)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aE
	W = Fn2654(m, b+112, 105824, 16)
	a = m.M
	n = base.F64_convert_i32_s(W)
	f = 2
	goto b
g:
	if i == 0 {
		n = g
		f = 0
		goto b
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aA
	U = Fn2548(m, b+144)
	a = m.M
	if U == 0 {
		n = g
		f = i
		goto b
	}
	goto e
f:
	aH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aI
	Fn2673(m, b+208, b+80, 105848, 1313576)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[23]))
	u = Fn2542(m, Z, 6)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, _consts[5]))
	v = u + ab
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(v))) = aa + 866
	w = b + 192
	ac = 3
	x = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[1]))))
	o = x * 12
	j = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[2])))
	ad = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[3])))
	if uint32(ad) <= uint32(j) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[2]))) = j + y
	ae = *(*int32)(unsafe.Add(a, _consts[4]))
	af = 7
	*(*uint8)(unsafe.Add(a, uint32(ae+int32(uint32(j)>>4)))) = uint8(af)
	k = j
l:
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(w))) = base.F64_convert_i32_u(k)
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[5]))
	l = ai + k
	*(*uint16)(unsafe.Add(a, uint32(l)+2)) = uint16(ac)
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(ah)
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = 65536
	z = k + 16
	A = 2147483647
	if uint32(z) < uint32(A) {
		goto m
	}
	B = A
n:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = B
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	aV = *(*float64)(unsafe.Add(a, uint32(b)+192))
	d = C + base.I32_trunc_sat_f64_u(aV)
	aj = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aj)
	ak = 50115
	*(*uint16)(unsafe.Add(a, uint32(d)+17)) = uint16(ak)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = base.F64_convert_i32_u(u)
	H = 4682011331895754752
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = H
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = H
	al = 3
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(al)
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[39])))
	if D != 0 {
		goto o
	}
	am = 0
	an = m.G0
	c = an - 32
	m.G0 = c
	ao = *(*int32)(unsafe.Add(a, _consts[5]))
	h = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[40])))
	p = Fn2633(m, h, h)
	a = m.M
	E = h << 3
	if E == am {
		goto p
	}
	q = *(*int32)(unsafe.Add(a, _consts[5]))
	ap = *(*int32)(unsafe.Add(a, uint32(q+p)+4))
	base.MemoryCopy(m, q+ap, q+105928, E)
p:
	if h < 1 {
		goto q
	}
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[5]))
	r = 105928
	s = aq
	t = ar
r:
	I = *(*int64)(unsafe.Add(a, uint32(t+r)))
	if I&-8796093022208 != -1618481116086272 {
		F = t
		goto s
	}
	as = Fn2642(m, base.I32_wrap_i64(I))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_convert_i32_u(as)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = J
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = J
	aJ = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = aJ
	Fn2639(m, p, s, c)
	a = m.M
	at = *(*int32)(unsafe.Add(a, _consts[5]))
	F = at
s:
	G = s + 1
	if h != G {
		r = r + 8
		s = G
		t = F
		goto r
	}
q:
	m.G0 = c + 32
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(p)
	K = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	aK = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aM
	Fn1500(m, b+2288, b+64, 1068632, b+48)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
t:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	aR = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aP
	Fn1728(m, b+2288, b+32, b+16, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto c
h:
	if f == 0 {
		goto c
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aG
	X = Fn2548(m, b+96)
	a = m.M
	if X == 0 {
		goto c
	}
	goto f
k:
	ag = Fn2564(m, y, 7)
	a = m.M
	k = ag
	goto l
m:
	B = z
	goto n
o:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(D)
	goto t
i:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
	goto j
}
func Fn523(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var u, b, v, w, x, y, d, e, f, z, A, B, C, D, E, F int32
	var G, g, h, i int32
	var c, k, l, H, I, J, K, L, N, O, P, j, Q, R, S, T int64
	var U, n, V, W, X, Y, Z, aa, o, ab, p, ac, ad, ae, af, ag int64
	var ah, ai, aj, ak, al, am, an int64
	var ao, ap, aq, q, r, ar, as, at, s, t, au float64
	u = m.G0
	b = u - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(v-(b+224)) < 131073 {
		goto e
	}
	Fn946(m, b+224)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x != 7 {
		goto c
	}
	ao = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(ao) != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if y == 0 {
		goto l
	}
	k = 7
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = I
	d = b + 144
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto f
	}
	if e&2147483519 == 67 {
		goto f
	}
	ap = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ap) != 0) != 0 {
		f = d
		goto m
	}
f:
	f = b + 128
m:
	J = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
d:
	m.G0 = b + 2272
	return
a:
	return
c:
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z != 7 {
		goto g
	}
	aq = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(aq) != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = 0
n:
	j = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = j
	Q = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l3))) = Q
	if 1 < uint64(j+-1) {
		goto o
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+208))
	r = float64(0)
	if base.F64_gt(q, r)|base.F64_lt(q, r) == 1 {
		goto h
	}
b:
	p = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(p+-1) {
		goto p
	}
	s = *(*float64)(unsafe.Add(a, uint32(l3)))
	t = float64(0)
	if base.F64_gt(s, t)|base.F64_lt(s, t) == 1 {
		goto i
	}
j:
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = 0
q:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if G == 0 {
		goto r
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	g = b + 16
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if h < 6 {
		goto k
	}
	if h&2147483519 == 67 {
		goto k
	}
	au = *(*float64)(unsafe.Add(a, uint32(g)))
	if base.B2i32(h != 7)|base.B2i32(base.I32_trunc_sat_f64_u(au) != 0) != 0 {
		i = g
		goto s
	}
k:
	i = b
s:
	ak = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = al
	goto d
l:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
g:
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N
	Fn2673(m, b+192, b+112, 4488, 1298672)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = P
	goto n
h:
	T = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	Fn2673(m, b+160, b+80, 87664, 1298456)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
	V = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = V
	if n != 1 {
		goto t
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.F64_eq(ar, float64(5)) != 0 {
		goto b
	}
t:
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	Fn2673(m, b+208, b+64, 87664, 1298528)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if Y != 1 {
		goto u
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.F64_eq(as, float64(27)) != 0 {
		goto b
	}
u:
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aa
	Fn2673(m, b+160, b+48, 87664, 1298600)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	ab = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ab
	if o != 1 {
		goto c
	}
	at = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.F64_ne(at, float64(3)) != 0 {
		goto c
	}
	goto b
o:
	if j == 0 {
		goto b
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = S
	B = Fn2548(m, b+96)
	a = m.M
	if B == 0 {
		goto b
	}
	goto h
i:
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = af
	goto q
p:
	if p == 0 {
		goto j
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ad
	F = Fn2548(m, b+32)
	a = m.M
	if F == 0 {
		goto j
	}
	goto i
r:
	am = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = an
	goto d
}
func Fn548(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, b, A, B, e, C, c, D, E, F, f, G, H, I, J, g int32
	var K, L, N, h, O, P, Q, R, i, S, T int32
	var U, j, d float64
	var k, l, V, W, n, o, X, Y, p, q, Z, aa, r, s, ab, ac int64
	var t, u, ad, ae, v, w, af, ag, x, y, ah, ai int64
	z = m.G0
	b = z - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(A-(b+336)) < 131073 {
		goto c
	}
	Fn946(m, b+336)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto d
	}
c:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e|128 != 195 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	U = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = C + base.I32_trunc_sat_f64_u(U)
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	switch D + -3 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	case 3:
		goto h
	default:
	}
a:
	d = float64(0)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	m.G0 = b + 2384
	return
d:
	return
g:
	if e != 195 {
		goto i
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	i = Q
j:
	if i != 105 {
		goto a
	}
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = v
	w = 4681428040977219584
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = w
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	j = float64(1)
	S = Fn2655(m, b+208, b+192)
	a = m.M
	if S != 0 {
		d = j
		goto b
	}
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = x
	y = 4674239433954820096
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = y
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = x
	T = Fn2655(m, b+176, b+160)
	a = m.M
	if T != 0 {
		d = j
		goto b
	}
	goto a
f:
	if e != 195 {
		goto k
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	h = L
l:
	switch h&65535 + -102 {
	case 0:
		goto m
	default:
		goto a
	case 6:
		goto n
	}
h:
	if e != 195 {
		goto o
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	g = I
p:
	if g != 115 {
		goto a
	}
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = p
	q = 4679671571151847424
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	K = Fn2655(m, b+80, b+64)
	a = m.M
	if K == 0 {
		goto a
	}
	d = float64(1)
	goto b
e:
	if e != 195 {
		goto q
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	f = E
r:
	switch f&65535 + -99 {
	case 0:
		goto s
	default:
		goto a
	case 6:
		goto t
	}
q:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	f = F
	goto r
t:
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	o = 4681420894151639040
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = o
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	H = Fn2655(m, b+48, b+32)
	a = m.M
	if H == 0 {
		goto a
	}
	d = float64(1)
	goto b
s:
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	l = 4682127330372485120
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = l
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = W
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	G = Fn2655(m, b+16, b)
	a = m.M
	if G == 0 {
		goto a
	}
	d = float64(1)
	goto b
o:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	g = J
	goto p
k:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	h = N
	goto l
n:
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	u = 4680784276919156736
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = u
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	P = Fn2655(m, b+144, b+128)
	a = m.M
	if P == 0 {
		goto a
	}
	d = float64(1)
	goto b
m:
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = r
	s = 4679663324814639104
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = s
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	O = Fn2655(m, b+112, b+96)
	a = m.M
	if O == 0 {
		goto a
	}
	d = float64(1)
	goto b
i:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	i = R
	goto j
}
func Fn550(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var E, b, F, G, p, q, H, I, J, K, L, N, k, e, O, P int32
	var c, r, l, Q, R, S, s, T, U, V, W, X int32
	var f, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var t, d, u, v, an, ao, ap, aq, ar, as, at, au, av, aw, ax, w int64
	var x, g, y, z, h, A, B, i, C, ay, az, n, aA, j, D, aB float64
	var o float64
	E = m.G0
	b = E - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(F-(b+240)) < 131073 {
		goto c
	}
	Fn946(m, b+240)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Z
	p = Fn2654(m, b+160, 93168, 8)
	a = m.M
	if p == 0 {
		goto g
	}
	g = base.F64_convert_i32_s(p)
d:
	y = float64(0)
	if base.F64_gt(g, y)|base.F64_lt(g, y) != 0 {
		h = g
		goto h
	}
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ag
	Fn2673(m, b+192, b+112, 69592, 1375712)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if J == 1 {
		goto i
	}
	z = float64(0)
j:
	h = z
h:
	A = float64(0)
	if base.F64_gt(h, A)|base.F64_lt(h, A) != 0 {
		i = h
		goto k
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ai
	Fn2673(m, l0, b+96, 69592, 1375784)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if L == 4 {
		goto l
	}
	B = float64(0)
m:
	i = B
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
	C = float64(0)
	if base.F64_gt(i, C)|base.F64_lt(i, C) != 0 {
		goto n
	}
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ak
	Fn2673(m, b+224, b+80, 92768, 1375856)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if k != 33 {
		goto o
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	e = b + 176
	O = 0
	P = m.G0
	c = P - 48
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	ay = *(*float64)(unsafe.Add(a, uint32(b+64)))
	l = r + base.I32_trunc_sat_f64_u(ay)
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if Q == O {
		goto p
	}
	R = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if R != 0 {
		goto q
	}
p:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = t
b:
	v = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = v
	an = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = an
	s = base.I32_wrap_i64(v)
	if s == 33 {
		goto r
	}
	if s != 6 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(e))) = 4665131079630323712
e:
	m.G0 = c + 48
	aq = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ar
	T = Fn2654(m, b+48, 7664, 6)
	a = m.M
	n = base.F64_convert_i32_s(T)
t:
	if base.F64_eq(n, float64(0)) != 0 {
		j = n
		goto u
	}
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = at
	Fn2673(m, b+192, b+32, 92768, 1375928)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+200))
	aA = *(*float64)(unsafe.Add(a, uint32(b)+192))
	j = base.F64_convert_i32_u(base.B2i32(V != 7) | base.B2i32(base.I32_trunc_sat_f64_u(aA) != 0))
u:
	D = float64(0)
	if base.F64_gt(j, D)|base.F64_lt(j, D) != 1 {
		o = j
		goto f
	}
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = av
	Fn2673(m, b+208, b+16, 92768, 1376000)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ax
	Fn2673(m, b+192, b, 96528, 1376072)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if base.B2i32(w == 0) == 0 {
		goto v
	}
	o = float64(0)
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = o
n:
	m.G0 = b + 2288
	return
a:
	return
g:
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ab
	q = Fn2654(m, b+144, 109640, 8)
	a = m.M
	if q != 0 {
		g = base.F64_convert_i32_s(q)
		goto d
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ad
	Fn2673(m, b+192, b+128, 69592, 1375640)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if ae&4294967167 == 67 {
		goto w
	}
	x = float64(0)
x:
	g = x
	goto d
w:
	x = float64(1)
	goto x
i:
	z = float64(1)
	goto j
l:
	B = float64(1)
	goto m
o:
	n = base.F64_convert_i32_u(base.B2i32(2 < uint32(k&-5)) & base.B2i32(k&-129 != 67))
	goto t
q:
	S = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d = *(*int64)(unsafe.Add(a, uint32(r+S)))
	if d == 0 {
		u = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = u
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = u
		goto b
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
		goto b
	}
	if d&4398046511104 != 0 {
		Fn2543(m, c+32, d)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto b
s:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(e))) = 4665148671816368128
	goto e
r:
	ao = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ap
	Fn1236(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	az = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(az))
	goto e
v:
	aB = *(*float64)(unsafe.Add(a, uint32(b)+192))
	o = base.F64_convert_i32_u(base.B2i32(w != 7) | base.B2i32(base.I32_trunc_sat_f64_u(aB) != 0))
	goto f
}
func Fn605(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, b, s, t, u, c, v, w, x, y, z, A, B, C, D, E int32
	var F, G, H int32
	var d, e, I, J, f, K, L, g, h, i, N, O, j, P, Q, R int64
	var S, k, T, l, n, o, U, V, p, W, X, Y, Z, aa, ab, q int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al float64
	r = m.G0
	b = r - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(s-(b+320)) < 131073 {
		goto c
	}
	Fn946(m, b+320)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	c = u + l1
	ac = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ac
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	I = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = I
	Fn2673(m, b+272, b+160, 70032, 1083896)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if J != 1 {
		goto d
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+272))
	if base.F64_eq(ad, float64(0)) != 0 {
		goto e
	}
d:
	ae = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ae
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	K = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = K
	Fn2673(m, b+272, b+144, 70032, 1083968)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if L != 1 {
		goto b
	}
	af = *(*float64)(unsafe.Add(a, uint32(b)+272))
	if base.F64_ne(af, float64(-1)) != 0 {
		goto b
	}
e:
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = g
	ag = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ag
	if g == 0 {
		goto f
	}
	h = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	i = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	N = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	Fn1576(m, b+272, b+128, 70032, b+112, 1084040, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = j
	ah = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ah
	if j == 0 {
		goto g
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = S
	Fn1576(m, b+192, b+96, 70048, b+80, 1084112, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	ai = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ai
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	T = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	Fn2673(m, b+192, b+64, 68640, 1084184)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if A != 0 {
		goto b
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+192))
	if base.I32_trunc_sat_f64_u(aj) != 0 {
		goto b
	}
	l = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = l
	ak = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = ak
	if l == 0 {
		goto h
	}
	n = 4679455517116989440
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	U = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	Fn1576(m, b+192, b+48, 68640, b+32, 1084256, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	p = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = p
	al = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = al
	if p == 0 {
		goto i
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z
	Fn1576(m, b+192, b+16, 68688, b, 1084328, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if D == 0 {
		goto j
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
k:
	m.G0 = b + 2368
	return
a:
	return
i:
	Fn2562(m, 42, 67664)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn2562(m, 42, 67664)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn2562(m, 42, 67664)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn2562(m, 42, 67664)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto k
}
func Fn659(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, b, x, y, z, c, e, A, h, B, i, j, C, D, E, F int32
	var G, H, I, J, K, L, N, O, k, P, l, n, Q, R int32
	var d, f, S, T, U, V, W, o, X, Y, Z, aa, p, ab, ac, ad int64
	var ae, af, ag, ah, ai, aj, q, r, ak, al, am, an, ao, ap, s, aq int64
	var ar, as, at, au, av, aw int64
	var g, t, u, v, ax, ay, az, aA float64
	w = m.G0
	b = w - 2416
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(x-(b+368)) < 131073 {
		goto e
	}
	Fn946(m, b+368)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	z = *(*int32)(unsafe.Add(a, _consts[5]))
	c = z + l1
	g = *(*float64)(unsafe.Add(a, uint32(c)+2088))
	*(*float64)(unsafe.Add(a, uint32(l0))) = g
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2096)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_extend_i32_u(e)
	if e != 7 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(g) == 0 {
		goto c
	}
h:
	t = *(*float64)(unsafe.Add(a, uint32(c)+2104))
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2112)))
	if f != 7 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(t) != 0 {
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+2112)) = uint8(e)
	*(*float64)(unsafe.Add(a, uint32(c)+2104)) = g
	if uint32(e) < 3 {
		goto b
	}
	A = 0
	h = *(*int32)(unsafe.Add(a, _consts[20]))
	if h == A {
		goto b
	}
	if uint32(l1) < uint32(h) {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, _consts[22]))
	i = int32(uint32(l1) >> 5)
	j = B + i&134217472 + i&224
	S = *(*int64)(unsafe.Add(a, uint32(j)))
	T = *(*int64)(unsafe.Add(a, uint32(j)+16))
	if S&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(T^-1) == 0 {
		goto b
	}
i:
	C = *(*int32)(unsafe.Add(a, _consts[21]))
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(C+int32(uint32(l1)>>9)))) = uint8(D)
b:
	N = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+2096)) = uint8(N)
	*(*int64)(unsafe.Add(a, uint32(c)+2088)) = 0
	O = 0
	k = *(*int32)(unsafe.Add(a, _consts[20]))
	if k == O {
		goto c
	}
	if uint32(l1) < uint32(k) {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, _consts[22]))
	l = int32(uint32(l1) >> 5)
	n = P + l&134217472 + l&224
	av = *(*int64)(unsafe.Add(a, uint32(n)))
	aw = *(*int64)(unsafe.Add(a, uint32(n)+16))
	if av&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(aw^-1) == 0 {
		goto c
	}
j:
	Q = *(*int32)(unsafe.Add(a, _consts[21]))
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(Q+int32(uint32(l1)>>9)))) = uint8(R)
c:
	m.G0 = b + 2416
	return
a:
	return
f:
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	U = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = U
	Fn2673(m, b+336, b+240, 68616, 1377512)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if F != 6 {
		goto k
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = W
	Fn1552(m, b+272, b+144)
	a = m.M
	o = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if 1 < uint64(o+-1) {
		goto l
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+272))
	v = float64(0)
	if base.F64_gt(u, v)|base.F64_lt(u, v) == 1 {
		goto d
	}
g:
	s = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2112)))
	aA = *(*float64)(unsafe.Add(a, uint32(c)+2104))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	aq = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	as = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = at
	au = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = au
	Fn1428(m, b+288, b+32, b+16, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
k:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aj
	Fn2673(m, b+288, b+224, 7544, 1481912)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ay = *(*float64)(unsafe.Add(a, uint32(b)+288))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ay
	q = *(*int64)(unsafe.Add(a, uint32(b)+296))
	az = *(*float64)(unsafe.Add(a, uint32(c)+2104))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = q
	r = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2112)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = r
	ak = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = q
	al = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = r
	an = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ap
	Fn1735(m, b+256, b+208, b+192, b+176, b+160)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
d:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aa
	Fn2673(m, b+320, b+112, 7544, 1377584)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ax = *(*float64)(unsafe.Add(a, uint32(c)+2104))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ax
	p = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2112)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = p
	ab = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	af = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ah
	Fn1735(m, b+288, b+96, b+80, b+64, b+48)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
l:
	if o == 0 {
		goto g
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Y
	G = Fn2548(m, b+128)
	a = m.M
	if G == 0 {
		goto g
	}
	goto d
	goto d
}
func Fn667(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var u, b, v, w, x, g, h, y, z, A, B, c, e, C, D, E int32
	var F, G, H int32
	var d, I, J, i, j, K, L, N, O, k, l, P, Q, R, S, n int64
	var T, o, U, p, V, W, X, Y, Z, aa, ab, q int64
	var r, s, f, t, ac, ad, ae float64
	u = m.G0
	b = u - 2368
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(v-(b+304)) < 131073 {
		goto e
	}
	Fn946(m, b+304)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = J
	Fn2673(m, b+288, b+176, 96272, 1185128)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	r = *(*float64)(unsafe.Add(a, uint32(l3)))
	s = *(*float64)(unsafe.Add(a, uint32(b)+288))
	j = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if j != 1 {
		goto f
	}
	if i != 1 {
		goto b
	}
	if base.F64_eq(s, r) != 0 {
		goto d
	}
b:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	m.G0 = b + 2368
	return
a:
	return
g:
	Fn2562(m, 42, 67664)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if z == 0 {
		goto g
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = k
	l = 7
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = l
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	Fn1576(m, b+2352, b+128, 96272, b+112, 1185200, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[5]))
	c = B + l1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))))
	f = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[42])))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = base.I64_extend_i32_u(e) & 255
	if 1 < uint32((e+-1)&255) {
		goto h
	}
	t = float64(0)
	if base.F64_gt(f, t)|base.F64_lt(f, t) != 1 {
		goto c
	}
	goto b
f:
	g = base.I32_wrap_i64(i)
	h = base.I32_wrap_i64(j)
	if h&-129 != 67 {
		goto i
	}
	if g&-129 == 67 {
		goto j
	}
i:
	if h != g {
		goto b
	}
	if base.I32_trunc_sat_f64_u(s) == base.I32_trunc_sat_f64_u(r) {
		goto d
	}
	goto b
j:
	K = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = O
	y = Fn2655(m, b+160, b+144)
	a = m.M
	if y == 0 {
		goto b
	}
	goto d
c:
	D = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))) = uint8(D)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[42]))) = 4607182418800017408
	ac = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[43])))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ac
	n = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = T
	Fn2673(m, b+256, b+80, 73328, 1185272)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	ad = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[43])))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = ad
	o = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	U = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = U
	Fn2673(m, b+224, b+64, 72920, 1185344)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	ae = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[45])))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = ae
	p = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[46]))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	V = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	ab = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = ab
	Fn1735(m, b+2352, b+48, b+32, b+16, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
h:
	if e&255 == 0 {
		goto c
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = S
	C = Fn2548(m, b+96)
	a = m.M
	if C != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn681(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var n, b, o, p, q, r, e, s, t, u, c, v, w, x, y, z int32
	var A int32
	var d, B, C, D, E, F, G, H, f, g, I, J, K, L, N, O int64
	var h, P, Q, R, S, T, i, U, V, W, X, Y, Z, aa, ab, ac int64
	var ad, ae, j, k, l, af, ag, ah, ai, aj int64
	var ak, al, am, an float64
	n = m.G0
	b = n - 4464
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(o-(b+320)) < 131073 {
		goto b
	}
	Fn946(m, b+320)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	B = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = d
	D = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = E
	Fn2673(m, b+2400, b+272, 71464, 1200248)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	if F != 1 {
		goto d
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	if base.F64_eq(ak, float64(9)) != 0 {
		e = b + 2384
		goto e
	}
d:
	G = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = H
	Fn2673(m, b+2416, b+256, 94696, 1200320)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = b + 2416
e:
	f = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	g = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	Fn2673(m, b+288, b+240, 69840, 1200392)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = O
	Fn1728(m, l4, b+224, b+208, b+192)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	c = u + l1
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+688)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = h
	al = *(*float64)(unsafe.Add(a, uint32(c)+680))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = al
	P = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	S = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = T
	Fn1731(m, b+2416, b+176, b+160, b+144)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+704)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = i
	am = *(*float64)(unsafe.Add(a, uint32(c)+696))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = am
	U = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Y
	Fn1731(m, b+2416, b+128, b+112, b+96)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
	Fn304(m, b+2416, l1, b+80, b+64, b+48)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if 33030144 <= uint32(b+2416) {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(y-(b+2416)) < 131073 {
		goto c
	}
	Fn946(m, b+2416)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	j = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = j
	k = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = k
	an = *(*float64)(unsafe.Add(a, uint32(c)+776))
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = an
	l = int64(*(*uint8)(unsafe.Add(a, uint32(c)+784)))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = l
	af = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn1731(m, b+2368, b+32, b+16, b)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		ai = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
		aj = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = aj
		m.G0 = b + 4464
		return
	}
a:
	return
}
func Fn703(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ab, b, ac, ad, ae, t, u, af, ag, j, k, l, ah, ai, aj, ak int32
	var al, am, an, ao, v, w, n, f, ap, aq, ar, as, e, x, at, g int32
	var y, au, z, av, o, A, B, aw, ax, C, D, ay, E, az, p, F int32
	var G, aA, H, I, aB, q, r, s, aC int32
	var J, K, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int64
	var aR, aS, aT, aU, aV, aW, L, N, aX, aY, aZ, a0, a1, a2, a3, a4 int64
	var O, P, Q, R, S, h, T, a5, a6, U, V, W, X, Y, i, Z int64
	var a7, a8, a9, ba, bb, bc, bd, be int64
	var aa, bf, c, d, bg float64
	ab = m.G0
	b = ab - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(ac-(b+304)) < 131073 {
		goto e
	}
	Fn946(m, b+304)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
e:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = J
	Fn330(m, b+288, l1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(l1)
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	u = t + l1
	K = int64(*(*uint8)(unsafe.Add(a, uint32(u)+2848)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = K
	aa = *(*float64)(unsafe.Add(a, uint32(u)+2840))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aa
	if K != 7 {
		goto l
	}
	if base.I32_trunc_sat_f64_u(aa) == 0 {
		goto m
	}
l:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aI
	Fn702(m, b+256, l1, b+208, b+192, b+176)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ag == 0 {
		goto n
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aM
	j = b + 160
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if k < 6 {
		goto f
	}
	if k&2147483519 == 67 {
		goto f
	}
	bf = *(*float64)(unsafe.Add(a, uint32(j)))
	if base.B2i32(k != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bf) != 0) != 0 {
		l = j
		goto o
	}
f:
	l = b + 144
o:
	aN = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aO
b:
	m.G0 = b + 2352
	return
a:
	return
p:
	Fn2562(m, 42, 67664)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn330(m, b+224, l1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aS
	Fn2673(m, b+256, b+128, 87816, 1280528)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aU
	Fn330(m, b+272, l1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aW
	Fn2673(m, b+224, b+112, 88696, 1280600)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = L
	Fn2673(m, b+240, b+96, 89032, 1280672)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if am == 0 {
		goto p
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a0
	Fn1576(m, b+224, b+80, 87816, b+64, 1280744, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a2
	ao = 3
	v = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[1]))))
	n = v * 12
	f = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[2])))
	ap = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[3])))
	if uint32(ap) <= uint32(f) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[2]))) = f + w
	aq = *(*int32)(unsafe.Add(a, _consts[4]))
	ar = 72
	*(*uint8)(unsafe.Add(a, uint32(aq+int32(uint32(f)>>4)))) = uint8(ar)
	e = f
r:
	x = 0
	at = *(*int32)(unsafe.Add(a, _consts[5]))
	g = at + e
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e + 16
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a4
	y = b + 48
	c = *(*float64)(unsafe.Add(a, uint32(y)))
	O = *(*int64)(unsafe.Add(a, uint32(y)+8))
	P = O + -1
	if 3 < uint64(P) {
		goto c
	}
	switch base.I32_wrap_i64(P) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto s
	}
	Q = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(Q) {
		goto t
	}
	R = Q
u:
	h = R
g:
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[5]))
	C = ax + e
	*(*int32)(unsafe.Add(a, uint32(C))) = 1
	if h == 0 {
		goto v
	}
	T = h
w:
	*(*int64)(unsafe.Add(a, uint32(C+aw)+16)) = T
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a6
	D = b + 32
	d = *(*float64)(unsafe.Add(a, uint32(D)))
	U = *(*int64)(unsafe.Add(a, uint32(D)+8))
	V = U + -1
	if 3 < uint64(V) {
		goto d
	}
	switch base.I32_wrap_i64(V) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto x
	}
	W = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(W) {
		goto y
	}
	X = W
z:
	i = X
h:
	aA = *(*int32)(unsafe.Add(a, _consts[5]))
	H = aA + e
	*(*int32)(unsafe.Add(a, uint32(H))) = 2
	if i == 0 {
		goto A
	}
	Z = i
B:
	*(*int64)(unsafe.Add(a, uint32(H+8)+16)) = Z
	I = t + e
	*(*int64)(unsafe.Add(a, uint32(I)+32)) = -2234207627640832
	*(*int32)(unsafe.Add(a, uint32(I))) = 3
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(e)
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 72
	aB = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aB == 0 {
		goto C
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ba
	q = b + 16
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if r < 6 {
		goto i
	}
	if r&2147483519 == 67 {
		goto i
	}
	bg = *(*float64)(unsafe.Add(a, uint32(q)))
	if base.B2i32(r != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bg) != 0) != 0 {
		s = q
		goto D
	}
i:
	s = b
D:
	bb = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bc
	goto b
n:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aQ
	goto b
q:
	as = Fn2564(m, w, 72)
	a = m.M
	e = as
	goto r
c:
	h = O<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto g
s:
	if base.F64_ge(c, float64(0)) == 0 {
		goto E
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
E:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto j
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto j
	}
	B = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
F:
	h = base.I64_extend_i32_u(B) | -2212217395085312
	goto g
t:
	R = 9221120237041090560
	goto u
j:
	au = 0
	z = Fn2542(m, au, 4)
	a = m.M
	av = *(*int32)(unsafe.Add(a, _consts[5]))
	o = z + av
	S = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(o))) = base.F64_lt(c, float64(0))
	if uint64(S) < 4294967296 {
		goto G
	}
	A = 2
H:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = A
	B = z
	goto F
G:
	A = 1
	goto H
v:
	T = -2243003720663040
	goto w
d:
	i = U<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto h
x:
	if base.F64_ge(d, float64(0)) == 0 {
		goto I
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
I:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto k
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto k
	}
	G = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
J:
	i = base.I64_extend_i32_u(G) | -2212217395085312
	goto h
y:
	X = 9221120237041090560
	goto z
k:
	ay = 0
	E = Fn2542(m, ay, 4)
	a = m.M
	az = *(*int32)(unsafe.Add(a, _consts[5]))
	p = E + az
	Y = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(p))) = base.F64_lt(d, float64(0))
	if uint64(Y) < 4294967296 {
		goto K
	}
	F = 2
L:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = F
	G = E
	goto J
K:
	F = 1
	goto L
A:
	Z = -2243003720663040
	goto B
C:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = be
	goto b
}
func Fn711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	h = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(h-(b+80)) < 131073 {
		goto a
	}
	Fn946(m, b+80)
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
	Fn705(m, b+64, l1, f, f, b+48, b+32)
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
func Fn760(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var Q, b, R, S, T, n, o, p, U, V, W, q, r, s, X, t int32
	var u, v, w, Y, x, y, z, A, B, Z, aa, ab, ac int32
	var C, D, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int64
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, E int64
	var c, F, h, G, d, H, i, I, e, J, j, K, g, f, L, k float64
	var N, O, l, P float64
	Q = m.G0
	b = Q - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(R-(b+224)) < 131073 {
		goto b
	}
	Fn946(m, b+224)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if D == 1 {
		n = l4
		goto c
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ae
	Fn1125(m, b+208, b+144)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	n = b + 208
c:
	c = *(*float64)(unsafe.Add(a, uint32(n)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto d
	}
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
e:
	if p&4194048 == 0 {
		goto f
	}
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ag
	Fn2673(m, b+192, b+128, 87920, 1261808)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ak
	Fn2673(m, b+176, b+112, 87600, 1261880)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if an == 1 {
		q = b + 208
		goto g
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ap
	Fn1125(m, b+176, b+96)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	q = b + 176
g:
	d = *(*float64)(unsafe.Add(a, uint32(q)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto h
	}
	s = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
i:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if aq == 1 {
		t = b + 192
		goto j
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = as
	Fn1125(m, b+160, b+80)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	t = b + 160
j:
	e = *(*float64)(unsafe.Add(a, uint32(t)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto k
	}
	v = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
l:
	w = v & s
	if D == 1 {
		x = l4
		goto m
	}
	at = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	Fn1125(m, b+176, b+64)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	x = b + 176
m:
	g = base.F64_convert_i32_s(w)
	f = *(*float64)(unsafe.Add(a, uint32(x)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto n
	}
	z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
o:
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) != 0 {
		B = w
		goto p
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		A = 0
		goto q
	}
	O = float64(4.294967296e+09)
	l = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), O)), g)
	if base.F64_lt(l, float64(0)) != 0 {
		goto r
	}
	P = l
s:
	A = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(P))
q:
	B = A
p:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l4))) = base.F64_convert_i32_s(B | z)
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z == 0 {
		goto t
	}
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ay
	Fn1576(m, b+176, b+48, 87920, b+32, 1261952, 1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aE
	Fn575(m, b+176, l1, b+16, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
f:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	m.G0 = b + 2272
	return
a:
	return
d:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		o = 0
		goto u
	}
	F = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), F)), c)
	if base.F64_lt(h, float64(0)) != 0 {
		goto v
	}
	G = h
w:
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(G))
u:
	p = o
	goto e
v:
	G = base.F64_add(h, F)
	goto w
t:
	Fn2562(m, 42, 67664)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		r = 0
		goto x
	}
	H = float64(4.294967296e+09)
	i = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), H)), d)
	if base.F64_lt(i, float64(0)) != 0 {
		goto y
	}
	I = i
z:
	r = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(I))
x:
	s = r
	goto i
y:
	I = base.F64_add(i, H)
	goto z
k:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		u = 0
		goto A
	}
	J = float64(4.294967296e+09)
	j = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), J)), e)
	if base.F64_lt(j, float64(0)) != 0 {
		goto B
	}
	K = j
C:
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(K))
A:
	v = u
	goto l
B:
	K = base.F64_add(j, J)
	goto C
n:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		y = 0
		goto D
	}
	L = float64(4.294967296e+09)
	k = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), L)), f)
	if base.F64_lt(k, float64(0)) != 0 {
		goto E
	}
	N = k
F:
	y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(N))
D:
	z = y
	goto o
E:
	N = base.F64_add(k, L)
	goto F
r:
	P = base.F64_add(l, O)
	goto s
}
func Fn762(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var F, b, G, H, I, c, d, n, J, K, L, f, g, N, o, O int32
	var p, q, P, Q, R, S, r, T, s, t, U, V, W, h, X, Y int32
	var Z, aa, ab, ac, u, ad, v, ae, af int32
	var w, x, ag, ah, ai, aj, ak, al, y, z, am, an, ao, ap, aq, ar int64
	var A, as, at, au, av, aw, B, e, ax, ay, az, C int64
	var i, D, aA, j, k, aB, l, E, aC float64
	F = m.G0
	b = F - 4320
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(G-(b+160)) < 131073 {
		goto e
	}
	Fn946(m, b+160)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
e:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = w
	I = *(*int32)(unsafe.Add(a, _consts[5]))
	c = I + l1
	i = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[47])))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[48]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = base.I64_extend_i32_u(d)
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = i
	D = *(*float64)(unsafe.Add(a, uint32(l2)))
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if x != 1 {
		goto j
	}
	if d != 1 {
		goto c
	}
	if base.F64_ne(D, i) != 0 {
		goto c
	}
a:
	W = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[49]))) = uint8(W)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[50]))) = 4607182418800017408
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[51]))))
	l = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[52])))
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = base.I64_extend_i32_u(h) & 255
	if 1 < uint32((h+-1)&255) {
		goto k
	}
	E = float64(0)
	if base.F64_gt(l, E)|base.F64_lt(l, E) != 1 {
		goto d
	}
f:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	m.G0 = b + 4320
	return
b:
	return
l:
	Fn2562(m, 42, 67664)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = al
	Fn2673(m, b+2272, b+96, 4208, 1141784)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+2280))
	if L != 7 {
		goto a
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	if base.I32_trunc_sat_f64_u(aA) != 0 {
		goto a
	}
	j = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[47])))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[48]))))
	y = base.I64_extend_i32_u(f)
	if f != 7 {
		goto m
	}
	if base.I32_trunc_sat_f64_u(j) == 0 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = j
o:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	Fn1576(m, b+2272, b+80, 4208, b+64, 1141856, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	aB = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	A = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[48]))) = uint8(A)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[47]))) = aB
	if uint32(base.I32_wrap_i64(A)) < 3 {
		goto a
	}
p:
	S = 0
	r = *(*int32)(unsafe.Add(a, _consts[20]))
	if r == S {
		goto g
	}
	if uint32(l1) < uint32(r) {
		goto q
	}
	T = *(*int32)(unsafe.Add(a, _consts[22]))
	s = int32(uint32(l1) >> 5)
	t = T + s&134217472 + s&224
	as = *(*int64)(unsafe.Add(a, uint32(t)))
	at = *(*int64)(unsafe.Add(a, uint32(t)+16))
	if as&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(at^-1) == 0 {
		goto g
	}
q:
	U = *(*int32)(unsafe.Add(a, _consts[21]))
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(U+int32(uint32(l1)>>9)))) = uint8(V)
g:
	goto a
j:
	n = base.I32_wrap_i64(x)
	if n&-129 != 67 {
		goto r
	}
	if d&127 == 67 {
		goto s
	}
r:
	if n != d {
		goto c
	}
	if base.I32_trunc_sat_f64_u(D) != base.I32_trunc_sat_f64_u(i) {
		goto c
	}
	goto a
s:
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aj
	J = Fn2655(m, b+128, b+112)
	a = m.M
	if J != 0 {
		goto a
	}
	goto c
m:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = j
	if f == 0 {
		goto l
	}
	goto o
n:
	k = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[47]))) = k
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[48]))) = uint8(z)
	g = base.I32_wrap_i64(z)
	if !(2 < uint32(g)) {
		*(*uint8)(unsafe.Add(a, uint32(c)+2352)) = uint8(g)
		*(*float64)(unsafe.Add(a, uint32(c)+2344)) = k
		goto a
	}
	N = 0
	o = *(*int32)(unsafe.Add(a, _consts[20]))
	if o == N {
		goto h
	}
	if uint32(l1) < uint32(o) {
		goto t
	}
	O = *(*int32)(unsafe.Add(a, _consts[22]))
	p = int32(uint32(l1) >> 5)
	q = O + p&134217472 + p&224
	am = *(*int64)(unsafe.Add(a, uint32(q)))
	an = *(*int64)(unsafe.Add(a, uint32(q)+16))
	if am&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(an^-1) == 0 {
		goto h
	}
t:
	P = *(*int32)(unsafe.Add(a, _consts[21]))
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(P+int32(uint32(l1)>>9)))) = uint8(Q)
h:
	*(*uint8)(unsafe.Add(a, uint32(c)+2352)) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(c)+2344)) = k
	goto p
d:
	Y = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[51]))) = uint8(Y)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[52]))) = 4607182418800017408
	if 33030144 <= uint32(b+2272) {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(Z-(b+2272)) < 131073 {
		goto i
	}
	Fn946(m, b+2272)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
i:
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[53]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = aw
	aC = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[54])))
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = aC
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[23]))
	u = Fn2542(m, ab, 6)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, _consts[5]))
	v = u + ad
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(v))) = ac + 679
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = base.F64_convert_i32_u(u)
	B = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = B
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b))) = az
	Fn1728(m, b+2208, b+32, b+16, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	goto f
k:
	if h&255 == 0 {
		goto d
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = av
	X = Fn2548(m, b+48)
	a = m.M
	if X != 0 {
		goto f
	}
	goto d
	goto d
}
func Fn790(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var s, a, t, u, v, w, x, y, z, d, A, B, C, D, E int32
	var c, F, G, f, H, I, J, K, g, L, N, h, O, P, Q, R int64
	var i, S, T, j, U, V, k, l, W, X, Y, Z, aa, ab, ac, ad int64
	var ae, af, ag, ah, n int64
	var o, p, q, r, e, ai float64
	s = m.G0
	a = s - 2432
	m.G0 = a
	if 33030144 <= uint32(a+368) {
		goto e
	}
	t = *(*int32)(unsafe.Add(b, _consts[7]))
	if uint32(t-(a+368)) < 131073 {
		goto e
	}
	Fn946(m, a+368)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
e:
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
	F = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = F
	G = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = G
	Fn2673(m, a+352, a+224, 94128, 1200680)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+360))
	if 1 < uint64(f+-1) {
		goto h
	}
	o = *(*float64)(unsafe.Add(b, uint32(a)+352))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto b
	}
f:
	n = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(b, uint32(l0))) = n
	m.G0 = a + 2432
	return
a:
	return
i:
	Fn2562(m, 42, 67664)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	J = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = J
	K = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = K
	Fn789(m, a+2416, a+192)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	if 1 < uint64(g+-1) {
		goto j
	}
	q = *(*float64)(unsafe.Add(b, uint32(a)+2416))
	r = float64(0)
	if base.F64_gt(q, r)|base.F64_lt(q, r) != 1 {
		goto c
	}
	e = float64(94016)
g:
	h = 195
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = h
	*(*float64)(unsafe.Add(b, uint32(a)+336)) = e
	O = int64(*(*uint32)(unsafe.Add(b, uint32(l2)+8)))
	P = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	R = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = Q
	Fn1729(m, a+320, a+160, a+144)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)+328))
	if d < 6 {
		goto d
	}
	ai = *(*float64)(unsafe.Add(b, uint32(a)+320))
	if base.B2i32(d == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ai) == 0) != 0 {
		goto d
	}
	if d|128 == 195 {
		goto d
	}
	i = 195
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = i
	S = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = T
	j = 4674136079861809152
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = i
	Fn1254(m, a+304, a+128, a+112)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
k:
	k = 195
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = k
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = k
	W = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = X
	Fn1295(m, a+288, a+96, a+80)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ad
	Fn322(m, a+272, a+64, a+48, a+32)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if O == 0 {
		goto i
	}
	ae = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a))) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ah
	Fn1576(m, a+2416, a+16, 94128, a, 1201472, 1)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto f
h:
	if f == 0 {
		goto b
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = I
	w = Fn2548(m, a+208)
	b = m.M
	if w != 0 {
		goto f
	}
	goto b
c:
	e = float64(4392)
	goto g
j:
	if g == 0 {
		goto c
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = N
	y = Fn2548(m, a+176)
	b = m.M
	if y == 0 {
		goto c
	}
	e = float64(94016)
	goto g
d:
	U = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = V
	goto k
}
func Fn793(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var u, b, v, w, x, c, y, z, e, f, A, B, C, D, E int32
	var d, F, G, g, h, H, I, J, K, i, j, L, N, k, l, O int64
	var P, Q, R, S, n, o, T, U, V, W, p, q, X, Y, Z, aa int64
	var ab, ac, r int64
	var ad, s, t, ae float64
	u = m.G0
	b = u - 2416
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(v-(b+368)) < 131073 {
		goto f
	}
	Fn946(m, b+368)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = G
	Fn2673(m, b+352, b+192, 92904, 1162448)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if c < 6 {
		goto c
	}
	ad = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(c == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0) != 0 {
		goto c
	}
	if c|128 == 195 {
		goto c
	}
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = g
	h = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = h
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	Fn1254(m, b+336, b+176, b+160)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
g:
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = i
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	L = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = N
	Fn1295(m, b+272, b+144, b+128)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+352))
	k = *(*int64)(unsafe.Add(a, uint32(b)+280))
	t = *(*float64)(unsafe.Add(a, uint32(b)+272))
	l = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if l != 1 {
		goto h
	}
	if k != 1 {
		goto b
	}
	if base.F64_ne(s, t) != 0 {
		goto b
	}
d:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	m.G0 = b + 2416
	return
a:
	return
c:
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = K
	goto g
i:
	Fn2562(m, 42, 67664)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	S = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if c < 6 {
		goto e
	}
	ae = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(c == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ae) == 0) != 0 {
		goto e
	}
	if c|128 == 195 {
		goto e
	}
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	o = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = o
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	Fn1254(m, b+320, b+80, b+64)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
j:
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = p
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	X = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	Fn1295(m, b+304, b+48, b+32)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if S == 0 {
		goto i
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b))) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	Fn1576(m, b+208, b+16, 92904, b, 1162520, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto d
h:
	e = base.I32_wrap_i64(k)
	f = base.I32_wrap_i64(l)
	if f&-129 != 67 {
		goto k
	}
	if e&-129 == 67 {
		goto l
	}
k:
	if f != e {
		goto b
	}
	if base.I32_trunc_sat_f64_u(s) != base.I32_trunc_sat_f64_u(t) {
		goto b
	}
	goto d
l:
	O = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = R
	A = Fn2655(m, b+112, b+96)
	a = m.M
	if A != 0 {
		goto d
	}
	goto b
e:
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
	goto j
}
func Fn798(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, t, u, v, w, x, y, z, A, B, C, D, E, c int32
	var g, F, G, d, H, I, J, K, L, N, e, O, P, Q, h, i int64
	var R, S, T, U, V, W, f, X, Y, Z, aa, j, k, ab, ac, ad int64
	var ae, af, ag, ah, ai, aj int64
	var ak, l, n, o, p, al, q, r, am float64
	s = m.G0
	b = s - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(t-(b+208)) < 131073 {
		goto f
	}
	Fn946(m, b+208)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
f:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = G
	Fn2673(m, b+176, b+144, 82232, 1156328)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+176))
	d = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l0))) = ak
	if 1 < uint64(d+-1) {
		goto j
	}
	l = *(*float64)(unsafe.Add(a, uint32(l0)))
	n = float64(0)
	if base.F64_gt(l, n)|base.F64_lt(l, n) != 1 {
		goto b
	}
g:
	e = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	O = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = O
	if 1 < uint64(e+-1) {
		goto k
	}
	o = *(*float64)(unsafe.Add(a, uint32(l0)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
h:
	T = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l1))) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = W
	Fn2673(m, b+176, b+64, 93832, 1156472)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+176))
	f = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*float64)(unsafe.Add(a, uint32(l0))) = al
	if 1 < uint64(f+-1) {
		goto l
	}
	q = *(*float64)(unsafe.Add(a, uint32(l0)))
	r = float64(0)
	if base.F64_gt(q, r)|base.F64_lt(q, r) == 1 {
		goto d
	}
e:
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	Fn2673(m, b+176, b+16, 71464, 1156616)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if ad != 1 {
		c = l1
		goto i
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+176))
	if base.F64_ne(am, float64(3)) != 0 {
		c = l1
		goto i
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	Fn2673(m, b+176, b, 91632, 1156688)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ah
	c = b + 192
i:
	ai = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aj
	m.G0 = b + 2256
	return
a:
	return
b:
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	Fn2673(m, b+192, b+112, 82616, 1156400)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	goto g
j:
	if d == 0 {
		goto b
	}
	H = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	w = Fn2548(m, b+128)
	a = m.M
	if w != 0 {
		goto g
	}
	goto b
c:
	h = 4679412636163506176
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = h
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	Fn1557(m, b+176, b+80, -199021106)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = S
	goto h
k:
	if e == 0 {
		goto c
	}
	P = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Q
	y = Fn2548(m, b+96)
	a = m.M
	if y != 0 {
		goto h
	}
	goto c
d:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	Fn2673(m, b+176, b+32, 93832, 1156544)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = k
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l1))) = k
	goto e
l:
	if f == 0 {
		goto e
	}
	X = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Y
	B = Fn2548(m, b+48)
	a = m.M
	if B == 0 {
		goto e
	}
	goto d
	goto d
}
func Fn807(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var u, b, v, w, x, y, z, A, B, C, D, E, j, F, G, H int32
	var k, I int32
	var d, J, h, K, L, N, O, P, e, Q, R, S, T, U, V, W int64
	var f, X, Y, Z, aa, ab, ac, ad, ae, l, af, ag, ah, ai int64
	var n, o, p, aj, c, q, ak, g, al, r, s, t, i float64
	u = m.G0
	b = u - 2304
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(v-(b+240)) < 131073 {
		goto c
	}
	Fn946(m, b+240)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	if 1 < uint64(h+-1) {
		goto h
	}
	n = *(*float64)(unsafe.Add(a, uint32(l2)))
	o = float64(0)
	if base.F64_gt(n, o)|base.F64_lt(n, o) == 1 {
		goto d
	}
e:
	aj = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = aj
i:
	e = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = c
	if 1 < uint64(e+-1) {
		goto j
	}
	q = float64(0)
	if base.F64_gt(c, q)|base.F64_lt(c, q) == 1 {
		goto f
	}
	f = e
	g = c
b:
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	X = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = X
	C = Fn2654(m, b+80, 30960, 5)
	a = m.M
	if C == 0 {
		goto k
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[5]))
	j = E + l1
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(j)+1360)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Y
	al = *(*float64)(unsafe.Add(a, uint32(j)+1352))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = al
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn2673(m, b+192, b+64, 68552, 1169576)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	Fn1729(m, b+176, b+48, b+32)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if 1 < uint64(l+-1) {
		goto l
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+176))
	s = float64(0)
	i = base.F64_convert_i32_s(base.F64_gt(r, s) | base.F64_lt(r, s))
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = b + 2304
	return
a:
	return
d:
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = O
	Fn2673(m, b+2288, b+144, 94168, 1169432)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	P = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	*(*float64)(unsafe.Add(a, uint32(l0))) = p
	c = p
	goto i
h:
	if h == 0 {
		goto e
	}
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = L
	x = Fn2548(m, b+160)
	a = m.M
	if x == 0 {
		goto e
	}
	goto d
f:
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	Fn2673(m, b+208, b+112, 94168, 1169504)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn1745(m, b+2288, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	ak = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	f = W
	g = ak
	goto b
j:
	if e == 0 {
		f = 0
		g = c
		goto b
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = R
	z = Fn2548(m, b+128)
	a = m.M
	if z == 0 {
		f = e
		g = c
		goto b
	}
	goto f
k:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = ai
	I = Fn2654(m, b, 93168, 8)
	a = m.M
	if I != 0 {
		goto m
	}
	t = float64(0)
n:
	i = t
	goto g
l:
	if l == 0 {
		k = D
		goto o
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	H = Fn2548(m, b+16)
	a = m.M
	k = H
o:
	i = base.F64_convert_i32_s(k)
	goto g
m:
	t = float64(1)
	goto n
}
func Fn847(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var L, b, N, O, P, i, f, Q, R, S, T, U, o, V, r, s int32
	var t, p, j, W, X, Y, g, k, u, Z, v, aa, q, w, x, ab int32
	var ac, y, ad, ae, af int32
	var l, ag, ah, z, ai, aj, ak, al, am, an, ao, ap, A, B, C, D int64
	var E, F, G, n, H, e, I, J, K, aq, c, ar, as, at, au int64
	var h, d float64
	_, _ = Q, R
	L = m.G0
	b = L - 2464
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(N-(b+416)) < 131073 {
		goto d
	}
	Fn946(m, b+416)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
d:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = l
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ah
	Fn2673(m, b+368, b+208, 87664, 1235960)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+368))
	z = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if z != 1 {
		goto j
	}
	if base.F64_eq(h, float64(5)) != 0 {
		goto b
	}
	if base.F64_eq(h, float64(27)) != 0 {
		goto b
	}
	if base.F64_eq(h, float64(6)) != 0 {
		goto b
	}
	if base.F64_eq(h, float64(3)) != 0 {
		goto e
	}
f:
	V = *(*int32)(unsafe.Add(a, _consts[5]))
	r = 72
	s = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[1]))))
	p = s * 12
	j = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[2])))
	W = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[3])))
	if uint32(W) <= uint32(j) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[2]))) = j + t
	X = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(X+int32(uint32(j)>>4)))) = uint8(r)
	g = j
l:
	k = V + g
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	A = 4648128231818395648
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = A
	B = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = A
	u = b + 192
	d = *(*float64)(unsafe.Add(a, uint32(u)))
	C = *(*int64)(unsafe.Add(a, uint32(u)+8))
	D = C + -1
	if 3 < uint64(D) {
		goto c
	}
	switch base.I32_wrap_i64(D) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto m
	}
	E = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(E) {
		goto n
	}
	F = E
o:
	n = F
g:
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[5]))
	y = ac + g
	*(*int32)(unsafe.Add(a, uint32(y))) = 1
	if n == 0 {
		goto p
	}
	H = n
q:
	*(*int64)(unsafe.Add(a, uint32(y+ab)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	I = 4648128231818395648
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(g)
	K = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = K
	aq = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aq
	Fn840(m, b+400, b+176, b+160, b+144, b+128)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	ar = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = as
	Fn1108(m, b+272, b+112, b+96, b+80, b+64)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = au
	Fn2560(m, b+48)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	ao = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ap
	m.G0 = b + 2464
	return
b:
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	Fn2673(m, b+400, b, 87736, 1236032)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	o = b + 400
	goto h
e:
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aj
	Fn2673(m, b+400, b+32, 87736, 1236104)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	Fn2673(m, b+384, b+16, 71480, 1236176)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	o = b + 384
	goto h
j:
	i = base.I32_trunc_sat_f64_u(h)
	f = base.I32_wrap_i64(z)
	Q = base.B2i32(f != 1)
	if f != 1 {
		goto r
	}
	if i == 5 {
		goto b
	}
r:
	if f != 1 {
		goto s
	}
	if i == 27 {
		goto b
	}
s:
	R = base.B2i32(f != 1)
	if f != 1 {
		goto t
	}
	if i == 6 {
		goto b
	}
t:
	if f != 1 {
		goto f
	}
	if i != 3 {
		goto f
	}
	goto e
k:
	Y = Fn2564(m, t, r)
	a = m.M
	g = Y
	goto l
c:
	n = C<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto g
m:
	if base.F64_ge(d, float64(0)) == 0 {
		goto u
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
u:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto i
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto i
	}
	x = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
v:
	n = base.I64_extend_i32_u(x) | -2212217395085312
	goto g
n:
	F = 9221120237041090560
	goto o
i:
	Z = 0
	v = Fn2542(m, Z, 4)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, _consts[5]))
	q = v + aa
	G = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(q))) = base.F64_lt(d, float64(0))
	if uint64(G) < 4294967296 {
		goto w
	}
	w = 2
x:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = w
	x = v
	goto v
w:
	w = 1
	goto x
p:
	H = -2243003720663040
	goto q
}
func Fn868(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var z, b, A, B, C, D, d, e, f, E, l, n, F, G, H, I int32
	var J, K, L, g, h, i int32
	var o, N, O, P, p, q, Q, R, S, T, U, V, j, W, r, X int64
	var Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, s, al, am int64
	var an, ao, t, u, ap, aq, ar, as, at, au, av, aw, ax, ay int64
	var az, aA, v, w, k, x, y, c, aB float64
	z = m.G0
	b = z - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(A-(b+336)) < 131073 {
		goto f
	}
	Fn946(m, b+336)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
f:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = o
	N = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = O
	Fn2673(m, b+320, b+240, 87664, 1290104)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if P != 1 {
		goto g
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+320))
	if base.F64_ne(az, float64(6)) != 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if D == 0 {
		goto j
	}
	p = 2
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = p
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = p
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = R
	d = b + 224
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto h
	}
	if e&2147483519 == 67 {
		goto h
	}
	aA = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aA) != 0) != 0 {
		f = d
		goto k
	}
h:
	f = b + 208
k:
	S = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
d:
	m.G0 = b + 2384
	return
a:
	return
g:
	U = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = V
	Fn847(m, b+272, b, b+192)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = j
	W = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l4))) = W
	v = *(*float64)(unsafe.Add(a, uint32(l4)))
	r = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	w = *(*float64)(unsafe.Add(a, uint32(l5)))
	if j != 1 {
		goto l
	}
	if r != 1 {
		goto b
	}
	if base.F64_ne(v, w) != 0 {
		goto b
	}
c:
	an = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ao
	Fn2673(m, b+272, b+64, 89608, 1290248)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	ap = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aq
	Fn1739(m, b+272, b+48, b+32)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	c = float64(1)
e:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = c
	L = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if L == 0 {
		goto m
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = au
	g = b + 16
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if h < 6 {
		goto i
	}
	if h&2147483519 == 67 {
		goto i
	}
	aB = *(*float64)(unsafe.Add(a, uint32(g)))
	if base.B2i32(h != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aB) != 0) != 0 {
		i = g
		goto n
	}
i:
	i = b
n:
	av = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aw
	goto d
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
b:
	ab = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ae
	Fn2673(m, b+304, b+144, 98536, 1290176)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ak
	Fn1728(m, b+256, b+128, b+112, b+96)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if 1 < uint64(s+-1) {
		goto o
	}
	k = float64(0)
	x = *(*float64)(unsafe.Add(a, uint32(b)+256))
	if base.F64_gt(x, k)|base.F64_lt(x, k) == 1 {
		goto c
	}
	c = k
	goto e
l:
	l = base.I32_wrap_i64(r)
	n = base.I32_wrap_i64(j)
	if n&-129 != 67 {
		goto p
	}
	if l&-129 == 67 {
		goto q
	}
p:
	if n != l {
		goto b
	}
	if base.I32_trunc_sat_f64_u(v) != base.I32_trunc_sat_f64_u(w) {
		goto b
	}
	goto c
q:
	X = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aa
	F = Fn2655(m, b+176, b+160)
	a = m.M
	if F != 0 {
		goto c
	}
	goto b
o:
	y = float64(0)
	if s == 0 {
		c = y
		goto e
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = am
	I = Fn2548(m, b+80)
	a = m.M
	if I == 0 {
		c = y
		goto e
	}
	goto c
m:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ay
	goto d
}
func Fn894(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var y, b, h, i, z, A, B, C, D, E, F, G, H, I, J, K int32
	var L, j, k, N, O, l, d, e, c, n, P, Q, o, R, p, S int32
	var q, r, s, T, U, V, W, X, Y, Z, aa, t, u, f, v, w int32
	var ab, g, ac int32
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int64
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int64
	var aJ, aK, aL, aM, aN, aO, aP, x int64
	_, _, _, _, _ = L, O, P, V, X
	y = m.G0
	b = y - 2448
	m.G0 = b
	h = -1
	i = 0
g:
	if h == 1 {
		s = i
		goto b
	}
	if 33030144 <= uint32(b+400) {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(z-(b+400)) < 131073 {
		goto c
	}
	Fn946(m, b+400)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	ad = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ag
	Fn2673(m, b+368, b+232, 68552, 1190888)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ak
	Fn2673(m, b+336, b+216, 87856, 1190960)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ao
	Fn387(m, b+320, l1, b+200, b+184)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if E != 0 {
		goto h
	}
	Fn2562(m, 42, 67664)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
i:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	m.G0 = b + 2448
	return
d:
	goto j
a:
	aa = int32(m.ExcTag)
	aP = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aa == 0 {
		goto k
	}
	m.ExcPending = 1
l:
	return
b:
	if s != 0 {
		goto m
	}
	aD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aE
	Fn2673(m, b+384, b+40, 97112, 1191248)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aI
	Fn1739(m, b+272, b+24, b+8)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = W + -1
	goto d
h:
	ap = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	Fn1576(m, b+304, b+168, 67648, b+152, 1191032, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aw
	Fn2673(m, b+288, b+136, 87816, 1191104)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ay
	I = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if I != 0 {
		goto n
	}
	Fn2562(m, 42, 67664)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto i
n:
	az = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aC
	Fn1576(m, b+352, b+120, 97136, b+104, 1191176, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = 0
	j = *(*int32)(unsafe.Add(a, _consts[14]))
	k = j + 1
	*(*int32)(unsafe.Add(a, _consts[14])) = k
	N = *(*int32)(unsafe.Add(a, _consts[15]))
	if j < N {
		p = k
		goto e
	}
	O = 0
	l = *(*int32)(unsafe.Add(a, _consts[14]))
	d = *(*int32)(unsafe.Add(a, _consts[15]))
	if l <= d {
		n = d
		goto o
	}
	e = d
p:
	if e != 0 {
		goto q
	}
	c = 8
r:
	if c < l {
		e = c
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = c
	n = c
o:
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[16]))
	o = Fn942(m, Q, n*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[16])) = o
	if o != 0 {
		goto s
	}
	Fn1494(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	S = *(*int32)(unsafe.Add(a, _consts[16]))
	q = S + p*164 + -164
	r = b + 252
	if r == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	s = 0
	goto b
s:
	R = *(*int32)(unsafe.Add(a, _consts[14]))
	p = R
	goto e
q:
	c = e << 1
	goto r
t:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = Y + -1
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aM = *(*int64)(unsafe.Add(a, uint32(l3)))
	aN = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aL
	aO = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	Fn773(m, b+256, l1, b+88, b+72, b+56)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto d
k:
	t = int32(aP)
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(t+4)))
	f = *(*int32)(unsafe.Add(a, uint32(t)))
	v = b + 252
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if w == 0 {
		goto f
	}
	if v == 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if ab == v {
		goto u
	}
	g = 0
v:
	if g != 0 {
		goto w
	}
	Fn21(m, f, u)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	h = g
	i = u
	goto g
f:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	g = w
	goto v
}
func Fn977(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, b, O, P, Q, R, q, r, j, h, S, T, U, V, d, W int32
	var s, X, t, Y, u, k, Z, v, aa, w, x, ab, ac, g, ad, ae int32
	var c, y, l, af, ag, ah, z, ai, aj, ak, al, n, am, an, ao, A int32
	var ap, B, aq, ar, as, e, at int32
	var i, C, au, av, aw, ax, D, f, E, F, ay, az, aA, aB, aC, aD int64
	var aE, aF, aG, G, aH, aI, aJ, aK, aL, aM, H, aN, aO, aP, aQ, aR int64
	var o, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int64
	var a5, a6, a7, I, J, p, K, L, a8, a9 float64
	N = m.G0
	b = N - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(O-(b+336)) < 131073 {
		goto d
	}
	Fn946(m, b+336)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
d:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = i
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[5]))
	q = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[1]))))
	j = q * 12
	h = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[2])))
	S = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[3])))
	if uint32(S) <= uint32(h) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[2]))) = h + r
	T = *(*int32)(unsafe.Add(a, _consts[4]))
	U = 37
	*(*uint8)(unsafe.Add(a, uint32(T+int32(uint32(h)>>4)))) = uint8(U)
	d = h
j:
	W = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(W+d))) = Q
	s = 0
	X = *(*int32)(unsafe.Add(a, _consts[5]))
	t = X + d + s
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+16)) = uint8(s)
	Y = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(Y+d)+4)) = 1
	u = R + d
	a5 = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(u)+8)) = a5
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(u)+16)) = uint8(C)
	k = base.I32_wrap_i64(C)
	if uint32(k) < 3 {
		goto e
	}
	Z = 0
	v = *(*int32)(unsafe.Add(a, _consts[20]))
	if v == Z {
		goto f
	}
	if uint32(d) < uint32(v) {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, _consts[22]))
	w = int32(uint32(d) >> 5)
	x = aa + w&134217472 + w&224
	au = *(*int64)(unsafe.Add(a, uint32(x)))
	av = *(*int64)(unsafe.Add(a, uint32(x)+16))
	if au&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(av^-1) == 0 {
		goto f
	}
k:
	ab = *(*int32)(unsafe.Add(a, _consts[21]))
	ac = 1
	*(*uint8)(unsafe.Add(a, uint32(ab+int32(uint32(d)>>9)))) = uint8(ac)
f:
	if k != 33 {
		goto e
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ax
	g = b + 272
	ad = 0
	ae = m.G0
	c = ae - 48
	m.G0 = c
	y = *(*int32)(unsafe.Add(a, _consts[5]))
	a6 = *(*float64)(unsafe.Add(a, uint32(b+224)))
	l = y + base.I32_trunc_sat_f64_u(a6)
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if af == ad {
		goto l
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ag != 0 {
		goto m
	}
l:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = D
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = D
c:
	F = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = F
	ay = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ay
	z = base.I32_wrap_i64(F)
	if z == 33 {
		goto n
	}
	if z != 6 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(g))) = 4665131079630323712
g:
	m.G0 = c + 48
	aB = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aC
	ai = Fn2654(m, b+208, 64360, 8)
	a = m.M
	if ai != 0 {
		goto p
	}
	I = float64(1)
q:
	p = I
r:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = p
	if base.F64_eq(p, float64(0)) != 0 {
		goto s
	}
	e = l1
b:
	a3 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a4
	m.G0 = b + 2384
	return
a:
	return
i:
	V = Fn2564(m, r, 37)
	a = m.M
	d = V
	goto j
e:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	if k != 6 {
		goto t
	}
	J = float64(0)
u:
	p = J
	goto r
m:
	ah = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f = *(*int64)(unsafe.Add(a, uint32(y+ah)))
	if f == 0 {
		E = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = E
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = E
		goto c
	}
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
		goto c
	}
	if f&4398046511104 != 0 {
		Fn2543(m, c+32, f)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto c
o:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(g))) = 4665148671816368128
	goto g
n:
	az = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = az
	aA = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aA
	Fn1236(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 195
	a7 = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(a7))
	goto g
p:
	I = float64(0)
	goto q
t:
	J = float64(1)
	goto u
h:
	Fn2562(m, 42, 64776)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aD = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aD
	aE = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aG
	Fn1732(m, b+256, b+192, b+176)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if 1 < uint64(G+-1) {
		goto v
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+256))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) != 1 {
		e = l1
		goto b
	}
w:
	aJ = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aJ
	aK = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aM
	Fn1726(m, b+304, b+144, b+128)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	n = b + 304
	am = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if am != 0 {
		e = n
		goto b
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+304))
	if base.I32_trunc_sat_f64_u(a8) != 0 {
		e = n
		goto b
	}
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[59]))
	A = Fn2542(m, an, 6)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, _consts[5]))
	B = A + ap
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(B))) = ao + 39
	H = 6
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(A)
	aN = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aN
	aO = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	aR = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aP
	Fn1733(m, b+240, b+112, b+96, b+80)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = o
	aS = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aS
	if o == 0 {
		goto h
	}
	if o != 7 {
		goto x
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+320))
	if base.I32_trunc_sat_f64_u(a9) == 0 {
		goto h
	}
x:
	aT = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aT
	aU = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aW
	Fn1726(m, b+288, b+64, b+48)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a2
	Fn1733(m, b+240, b+32, b+16, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	e = n
	goto b
v:
	if base.B2i32(G == 0) != 0 {
		e = l1
		goto b
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aI
	ak = Fn2548(m, b+160)
	a = m.M
	if ak != 0 {
		goto w
	}
	e = l1
	goto b
}
func Fn985(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var R, b, l, S, T, U, V, W, e, X, n, Y, Z, o, aa, p int32
	var ab, q, r, ac, s, t, i, f, ad, ae, af, ag, g, ah, ai, h int32
	var u, v, w, aj, ak, al, am, an, x, ao, ap, y, aq, j, z, A int32
	var ar, as, at, au int32
	var B, C, d, av, aw, ax, ay, D, az, aA, E, aB, aC, aD, aE, aF int64
	var aG, F, G, H, I, aH, aI, aJ, aK, aL, aM, J, K, L, N, O int64
	var k, aN, aO, aP, aQ, aR, aS int64
	var aT, aU, P, Q, aV, c float64
	_ = ar
	R = m.G0
	b = R - 4368
	m.G0 = b
	l = 33030144
	if uint32(l) <= uint32(b+256) {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(S-(b+256)) < 131073 {
		goto d
	}
	Fn946(m, b+256)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
d:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = B
	aT = *(*float64)(unsafe.Add(a, uint32(l1)))
	if uint32(l) <= uint32(b+2320) {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(U-(b+2320)) < 131073 {
		goto e
	}
	Fn946(m, b+2320)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
e:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = C
	W = *(*int32)(unsafe.Add(a, _consts[60]))
	e = base.I32_trunc_sat_f64_u(aT)
	if uint32(W) <= uint32(e) {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, _consts[61]))
	d = *(*int64)(unsafe.Add(a, uint32(X+e<<3)))
	if d == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(d) {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = d
g:
	av = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aw
f:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ay
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if Y != 0 {
		goto b
	}
	aU = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I32_trunc_sat_f64_u(aU) != 0 {
		goto b
	}
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(D+-1) {
		goto o
	}
	P = *(*float64)(unsafe.Add(a, uint32(l2)))
	Q = float64(0)
	if base.F64_gt(P, Q)|base.F64_lt(P, Q) == 1 {
		goto h
	}
i:
	r = b + 2320
	ac = 2
	s = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[1]))))
	i = s * 12
	f = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[2])))
	ad = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[3])))
	if uint32(ad) <= uint32(f) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[2]))) = f + t
	ae = *(*int32)(unsafe.Add(a, _consts[4]))
	af = 7
	*(*uint8)(unsafe.Add(a, uint32(ae+int32(uint32(f)>>4)))) = uint8(af)
	g = f
q:
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(r))) = base.F64_convert_i32_u(g)
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[5]))
	h = ai + g
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(ac)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(ah)
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = 65536
	u = g + 16
	v = 2147483647
	if uint32(u) < uint32(v) {
		goto r
	}
	w = v
s:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = w
	E = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = E
	aV = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aV
	if base.I32_wrap_i64(E) != 0 {
		goto j
	}
	Fn2562(m, 42, 64200)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
n:
	if d&4398046511104 != 0 {
		n = b + 2304
		*(*int64)(unsafe.Add(a, uint32(n)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(n))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto g
b:
	m.G0 = b + 4368
	return
j:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aC
	aD = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aD
	aE = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aG
	Fn1253(m, b+2320, b+160, b+144, b+128)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	F = 4678161391931097088
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = F
	G = 6
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = G
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = H
	I = 7
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	aH = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aI
	aJ = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aJ
	aK = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
	Fn1114(m, l0, b+112, b+96, b+80, b+64)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if 33030144 <= uint32(b+2320) {
		goto k
	}
	am = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(am-(b+2320)) < 131073 {
		goto k
	}
	Fn946(m, b+2320)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
k:
	aL = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aM
	x = b + 48
	ao = 0
	Fn2689(m, e)
	a = m.M
	c = *(*float64)(unsafe.Add(a, uint32(x)))
	J = *(*int64)(unsafe.Add(a, uint32(x)+8))
	K = J + -1
	if 3 < uint64(K) {
		goto c
	}
	switch base.I32_wrap_i64(K) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto t
	}
	L = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(L) {
		goto u
	}
	N = L
v:
	k = N
l:
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(as+e<<3))) = k
	at = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*uint8)(unsafe.Add(a, uint32(at+e))) = uint8(ao)
	aN = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aN
	aO = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aS
	Fn1733(m, b+2320, b+32, b+16, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
h:
	o = 0
	aa = *(*int32)(unsafe.Add(a, _consts[59]))
	p = Fn2542(m, o, 6)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, _consts[5]))
	q = p + ab
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(q))) = aa + 47
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(p)
	goto j
o:
	if D == 0 {
		goto i
	}
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aA
	Z = Fn2548(m, b+176)
	a = m.M
	if Z == 0 {
		goto i
	}
	goto h
p:
	ag = Fn2564(m, t, 7)
	a = m.M
	g = ag
	goto q
r:
	w = u
	goto s
c:
	k = J<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto l
t:
	if base.F64_ge(c, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
w:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto m
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto m
	}
	A = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
x:
	k = base.I64_extend_i32_u(A) | -2212217395085312
	goto l
u:
	N = 9221120237041090560
	goto v
m:
	ap = 0
	y = Fn2542(m, ap, 4)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, _consts[5]))
	j = y + aq
	O = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(j))) = base.F64_lt(c, float64(0))
	if uint64(O) < 4294967296 {
		goto y
	}
	z = 2
z:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = z
	A = y
	goto x
y:
	z = 1
	goto z
}
func Fn995(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, O, b, v, i, w, P, Q, R, o, S, T, x, y, U, V int32
	var z, p, q, c, A, W, X, B, Y, C, Z, D, E, d, F, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, G, H, r, I, J, aj, s, ak int32
	var al int32
	var e, K, am, an, j, ao, ap, aq, k, f, l, ar, as, at, au, av int64
	var aw, ax, ay, L, az, aA, aB, aC, aD, aE, aF, N int64
	var g, t, aG, n, h, aH, aI float64
	_, _, _, _, _, _ = T, V, W, ab, ad, af
	u = 0
	O = m.G0
	b = O - 2336
	m.G0 = b
	v = -1
	e = 0
	g = float64(0)
	i = u
	w = u
f:
	if v != 1 {
		goto g
	}
	f = e
	h = g
	d = i
	F = w
h:
	if F != 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = h
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2332)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	ar = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = au
	Fn1728(m, b+192, b+40, b+24, b+8)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = ac + -1
j:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	m.G0 = b + 2336
	return
a:
	ai = int32(m.ExcTag)
	aE = int64(m.ExcVals[0])
	m.ExcPending = 0
	if ai == 0 {
		goto k
	}
	m.ExcPending = 1
l:
	return
g:
	if 33030144 <= uint32(b+256) {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(P-(b+256)) < 131073 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2332)) = i
	Fn946(m, b+256)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2332)) = i
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = K
	am = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = am
	an = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = an
	Fn2673(m, b+240, b+136, 65136, 1051704)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	o = b + 248
	j = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if j == 0 {
		goto m
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+240))
	if j != 7 {
		k = j
		n = t
		goto c
	}
	if base.I32_trunc_sat_f64_u(t) != 0 {
		k = j
		n = t
		goto c
	}
m:
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2332)) = o
	ao = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ao
	ap = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ap
	Fn2673(m, b+224, b+120, 65152, 1051776)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+232))
	aG = *(*float64)(unsafe.Add(a, uint32(b)+224))
	k = aq
	n = aG
c:
	T = 0
	x = *(*int32)(unsafe.Add(a, _consts[14]))
	y = x + 1
	*(*int32)(unsafe.Add(a, _consts[14])) = y
	U = *(*int32)(unsafe.Add(a, _consts[15]))
	if x < U {
		C = y
		goto d
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2332)) = o
	V = 0
	z = *(*int32)(unsafe.Add(a, _consts[14]))
	p = *(*int32)(unsafe.Add(a, _consts[15]))
	if z <= p {
		A = p
		goto n
	}
	q = p
o:
	if q != 0 {
		goto p
	}
	c = 8
q:
	if c < z {
		q = c
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = c
	A = c
n:
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[16]))
	B = Fn942(m, X, A*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[16])) = B
	if B != 0 {
		goto r
	}
	Fn1494(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Z = *(*int32)(unsafe.Add(a, _consts[16]))
	D = Z + C*164 + -164
	E = b + 156
	if E == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	f = k
	h = n
	d = o
	F = 0
	goto h
r:
	Y = *(*int32)(unsafe.Add(a, _consts[14]))
	C = Y
	goto d
p:
	c = q << 1
	goto q
s:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = ae + -1
	av = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = av
	af = 8
	aw = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2332)) = d
	ax = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ax
	ay = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ay
	Fn2673(m, b+176, b+104, 65152, 1051848)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = L
	aH = *(*float64)(unsafe.Add(a, uint32(b)+176))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2332)) = d
	az = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	aA = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aD
	Fn1728(m, b+160, b+88, b+72, b+56)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto j
k:
	G = int32(aE)
	m.G0 = b
	H = *(*int32)(unsafe.Add(a, uint32(G+4)))
	r = *(*int32)(unsafe.Add(a, uint32(G)))
	I = b + 156
	J = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if J == 0 {
		goto e
	}
	if I == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if aj == I {
		goto t
	}
	s = 0
u:
	if s != 0 {
		ak = *(*int32)(unsafe.Add(a, uint32(b)+2332))
		aI = *(*float64)(unsafe.Add(a, uint32(b)+2320))
		aF = *(*int64)(unsafe.Add(a, uint32(b)+2312))
		v = s
		e = aF
		g = aI
		i = ak
		w = H
		goto f
	}
	Fn21(m, r, H)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	s = J
	goto u
}
func Fn1013(m *base.Module) {
	a := m.M
	var q, aQ, b, aR, r, c, k, l, s, G, d, aS, U, V, W, X int32
	var Y, aT, aU, Z, aa, aV, aW, aX, ab, aY, aZ, ac, a0, a1, ad, t int32
	var ae, a2, a3, H, af, ag, a4, ah, I, u, v, w, x, ai, a5, J int32
	var aj, y, z, a6, A, ak, a7, al, am, g, an, K, L, ao, ap, aq int32
	var N, ar, as, at, O, a8, a9, ba, bb, au, av, aw, bc, bd, be, P int32
	var h, n, B, Q, i, bf, ax, ay, az, aA, bg, bh, aB, bi, aC, bj int32
	var aD, R, S, j, o, aE, bk, p, bl, aF, C, T, aG, aH, bm, aI int32
	var aJ, aK, bn int32
	var e, bo, bp, bq, D, br, bs, bt, bu, aL, f, bv, bw, aM, aN int64
	var E, aO, F, aP float64
	_ = ba
	q = 0
	aQ = m.G0
	b = aQ - 48
	m.G0 = b
	aR = *(*int32)(unsafe.Add(a, _consts[60]))
	if uint32(aR) < 2 {
		J = q
		aj = q
		y = q
		z = q
		goto j
	}
	r = 0
	c = r
	k = r
	l = r
	s = r
	G = 8
	d = 1
k:
	aS = *(*int32)(unsafe.Add(a, _consts[61]))
	e = *(*int64)(unsafe.Add(a, uint32(aS+G)))
	if e == 0 {
		u = c
		v = k
		w = l
		x = s
		goto a
	}
	if 18444492273895866367 < uint64(e) {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
b:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bp
	V = b + 16
	E = *(*float64)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if W != 4 {
		aO = E
		goto m
	}
	if base.F64_lt(E, float64(2.251799813685248e+15)) != 0 {
		goto c
	}
	aO = base.F64_add(E, float64(-2.251799813685248e+15))
m:
	X = 1
	Y = base.I32_trunc_sat_f64_s(aO)
	if Y < X {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, _consts[20]))
	if uint32(Y) < uint32(aT) {
		Z = X
		goto n
	}
c:
	aU = Fn2601(m, E, W)
	a = m.M
	Z = aU
n:
	if Z != 0 {
		goto o
	}
	aa = 0
	aV = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(aV+d<<3))) = 0
	aW = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*uint8)(unsafe.Add(a, uint32(aW+d))) = uint8(aa)
	aX = *(*int32)(unsafe.Add(a, _consts[71]))
	ab = aX + d<<2
	aY = *(*int32)(unsafe.Add(a, uint32(ab)))
	if aY == aa {
		goto p
	}
	aZ = 0
	ac = *(*int32)(unsafe.Add(a, _consts[72]))
	if ac == aZ {
		goto q
	}
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[73]))
	ad = ac
	t = a1
	ae = a0
r:
	a2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if a2 != d {
		H = ad
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = -1
	a3 = *(*int32)(unsafe.Add(a, _consts[72]))
	H = a3
s:
	af = ae + 1
	if uint32(af) < uint32(H) {
		ad = H
		t = t + 4
		ae = af
		goto r
	}
q:
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
p:
	if c != k {
		ah = k
		I = l
		goto t
	}
	ag = c<<1 + 64
	a4 = Fn942(m, l, ag<<2)
	a = m.M
	ah = ag
	I = a4
t:
	*(*int32)(unsafe.Add(a, uint32(I+c<<2))) = d
	u = c + 1
	v = ah
	w = I
	x = s
a:
	ai = d + 1
	a5 = *(*int32)(unsafe.Add(a, _consts[60]))
	if uint32(ai) < uint32(a5) {
		c = u
		k = v
		l = w
		s = x
		G = G + 8
		d = ai
		goto k
	}
	J = u
	aj = v
	y = w
	z = x
j:
	a6 = 0
	A = *(*int32)(unsafe.Add(a, _consts[72]))
	if A == a6 {
		O = z
		goto d
	}
	ak = A & 3
	a7 = 0
	al = *(*int32)(unsafe.Add(a, _consts[74]))
	if uint32(A) < 4 {
		ao = z
		ap = a7
		goto u
	}
	am = z
	g = al
	an = 0
v:
	bq = *(*int64)(unsafe.Add(a, uint32(g)))
	D = 0
	br = *(*int64)(unsafe.Add(a, uint32(g+8)))
	bs = *(*int64)(unsafe.Add(a, uint32(g+16)))
	bt = *(*int64)(unsafe.Add(a, uint32(g+24)))
	K = am + base.B2i32(bq != D) + base.B2i32(br != D) + base.B2i32(bs != D) + base.B2i32(bt != D)
	L = an + 4
	if A&-4 != L {
		am = K
		g = g + 32
		an = L
		goto v
	}
	if ak == 0 {
		O = K
		goto d
	}
	ao = K
	ap = L
u:
	aq = ao
	N = al + ap<<3
	ar = ak
w:
	bu = *(*int64)(unsafe.Add(a, uint32(N)))
	as = aq + base.B2i32(bu != 0)
	at = ar + -1
	if at != 0 {
		aq = as
		N = N + 8
		ar = at
		goto w
	}
	O = as
d:
	a8 = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[75]))
	if a9 == a8 {
		goto x
	}
	ba = 0
	bb = *(*int32)(unsafe.Add(a, _consts[76]))
	au = (O - bb) << 1
	av = 512
	if uint32(av) < uint32(au) {
		goto y
	}
	aw = av
z:
	*(*int32)(unsafe.Add(a, _consts[77])) = aw
	bc = 0
	*(*int32)(unsafe.Add(a, _consts[75])) = bc
x:
	if J == 0 {
		goto A
	}
	aL = 3
	*(*int64)(unsafe.Add(a, _consts[78])) = aL
	*(*int64)(unsafe.Add(a, _consts[79])) = aL
	*(*float64)(unsafe.Add(a, _consts[80])) = base.F64_convert_i32_u(J)
	*(*float64)(unsafe.Add(a, _consts[81])) = base.F64_convert_i32_u(y)
	m.Host.Op(m, int32(12), int32(2))
	a = m.M
A:
	bd = 0
	be = *(*int32)(unsafe.Add(a, _consts[82]))
	if be == bd {
		p = y
		goto e
	}
	P = 0
	h = aj
	n = y
	B = P
	Q = P
	i = P
B:
	bf = *(*int32)(unsafe.Add(a, _consts[83]))
	f = *(*int64)(unsafe.Add(a, uint32(bf+B)))
	if f == 0 {
		S = h
		j = n
		o = i
		goto f
	}
	if 18444492273895866367 < uint64(f) {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
g:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = bw
	F = *(*float64)(unsafe.Add(a, uint32(b)))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ay != 4 {
		aP = F
		goto D
	}
	if base.F64_lt(F, float64(2.251799813685248e+15)) != 0 {
		goto h
	}
	aP = base.F64_add(F, float64(-2.251799813685248e+15))
D:
	az = 1
	aA = base.I32_trunc_sat_f64_s(aP)
	if aA < az {
		goto h
	}
	bg = *(*int32)(unsafe.Add(a, _consts[20]))
	if uint32(aA) < uint32(bg) {
		aB = az
		goto E
	}
h:
	bh = Fn2601(m, F, ay)
	a = m.M
	aB = bh
E:
	if aB != 0 {
		S = h
		j = n
		o = i
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(bi+B))) = 0
	if i != h {
		aD = h
		R = n
		goto F
	}
	aC = h<<1 + 64
	bj = Fn942(m, n, aC<<2)
	a = m.M
	aD = aC
	R = bj
F:
	*(*int32)(unsafe.Add(a, uint32(R+i<<2))) = Q
	S = aD
	j = R
	o = i + 1
f:
	aE = Q + 1
	bk = *(*int32)(unsafe.Add(a, _consts[82]))
	if uint32(aE) < uint32(bk) {
		h = S
		n = j
		B = B + 8
		Q = aE
		i = o
		goto B
	}
	if o == 0 {
		p = j
		goto e
	}
	aM = 3
	*(*int64)(unsafe.Add(a, _consts[78])) = aM
	*(*int64)(unsafe.Add(a, _consts[79])) = aM
	*(*float64)(unsafe.Add(a, _consts[80])) = base.F64_convert_i32_u(o)
	*(*float64)(unsafe.Add(a, _consts[81])) = base.F64_convert_i32_u(j)
	m.Host.Op(m, int32(17), int32(2))
	a = m.M
	p = j
e:
	bl = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = 1
	if p == bl {
		goto i
	}
	aN = *(*int64)(unsafe.Add(a, uint32(p+-8)))
	aF = int32(1) << (uint(base.I32_wrap_i64(aN)) % 32)
	C = p - aF
	T = int32(int64(base.I32_wrap_i64(int64(uint64(aN)>>5))) + int64(aF))
	if 32768 < uint32(T+4) {
		goto G
	}
	aG = 32 - base.I32_clz(T+3)
	aH = aG & 65535 << 2
	bm = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(C+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(aG)&65535)%64))+-4))) = bm
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[85]))) = C
H:
	m.G0 = b + 48
	return
l:
	if e&4398046511104 != 0 {
		U = b + 32
		*(*int64)(unsafe.Add(a, uint32(U)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(U))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto b
o:
	u = c
	v = k
	w = l
	x = s + 1
	goto a
y:
	aw = au
	goto z
C:
	if f&4398046511104 != 0 {
		ax = b + 32
		*(*int64)(unsafe.Add(a, uint32(ax)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ax))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto g
i:
	goto H
G:
	aI = 16
	aJ = 32 - base.I32_clz(int32(uint32(T+65543)>>(uint(aI)%32))+-1)
	aK = aJ & 65535 << 2
	bn = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(C+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(aJ)&65535)%64))<<(uint(aI)%32)+-4))) = bn
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[86]))) = C
	goto i
}
func Fn1053(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bB, b, bC, bD, N, g, ap, bE, bF, aq, ar, c, as, h, at, au int32
	var bG, i, o, bH, bI, bJ, O, bK, av, P, w, bL, bM, aw, bN, bO int32
	var bP, bQ, ax, ay, Q, x, bR, bS, bT, az, bU, j, p, bV, bW, bX int32
	var R, bY, aA, S, y, bZ, b0, aB, b1, b2, b3, b4, q, aC, T, U int32
	var aD, aE, aF, aG, aH, aI, aJ, aK, b5, aL, z, b6, A, B, aM, r int32
	var aN, aO, s, V, b7, W, X, b8, aP, Y, aQ, aR, b9, aS, C, ca int32
	var D, E, aT, t, aU, aV, u, Z, cb, aa, ab, cc, aW, k, aX, aY int32
	var ac, aZ, a0, cd, ad, a1, ae, F, a2, ce, a3, l, af, ag, a4, cf int32
	var cg, a5, a6, a7, a8, a9, v int32
	var ba, ch, ci, cj, ck, cl, cm, bb, cn, co, bc, ah, cp, cq, bd, be int64
	var ai, bf, aj, bg, bh, G, bi, bj, bk, cr, cs, ct, bl, ak, cu, cv int64
	var bm, bn, al, bo, am, bp, bq, H, br, bs, bt, cw, an, bu, cx, cy int64
	var cz, cA, cB, cC int64
	var cD, cE, cF, n, bv, bw, d, bx, ao, by, cG, cH, I, cI, J, e float64
	var K, cJ, L, f, bz, bA float64
	_, _, _, _, _, _ = bI, bN, bQ, bW, b1, b4
	bB = m.G0
	b = bB - 80
	m.G0 = b
	bC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bC != 0 {
		goto x
	}
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = ba
	*(*int64)(unsafe.Add(a, uint32(l3))) = ba
x:
	ch = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ci
	Fn1460(m, b+64, b+48)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto i
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ck
	N = 0
	g = *(*int32)(unsafe.Add(a, _consts[5]))
	cD = *(*float64)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(cD))))
	bE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bE != 1 {
		goto y
	}
	cE = *(*float64)(unsafe.Add(a, uint32(l3)))
	n = cE
z:
	bv = float64(0)
	if base.F64_gt(n, bv)|base.F64_lt(n, bv) != 1 {
		c = N
		goto a
	}
	if base.F64_eq(base.F64_abs(n), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		d = n
		goto A
	}
	bw = base.F64_trunc(n)
	if base.F64_eq(bw, float64(0)) != 0 {
		c = N
		goto a
	}
	d = bw
A:
	if base.F64_le(d, float64(0)) != 0 {
		c = N
		goto a
	}
	if base.F64_ge(d, base.F64_convert_i32_s(ap)) != 0 {
		c = ap
		goto a
	}
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto j
	}
	c = base.I32_trunc_sat_f64_s(d)
a:
	bx = *(*float64)(unsafe.Add(a, uint32(l2)))
	bb = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if bb == 195 {
		by = bx
		bu = bb
		goto k
	}
	as = g + base.I32_trunc_sat_f64_u(bx)
	h = *(*int32)(unsafe.Add(a, uint32(as)))
	at = h + 6
	if uint32(at) < 8193 {
		goto B
	}
	au = 195
	bG = m.G0
	i = bG - 32
	m.G0 = i
	o = at
l:
	bH = *(*int32)(unsafe.Add(a, _consts[20]))
	if bH != 0 {
		goto C
	}
	Fn2566(m)
	a = m.M
	goto l
i:
	return
y:
	cl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cm
	Fn1113(m, b+64, b+32)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto i
	}
	cF = *(*float64)(unsafe.Add(a, uint32(b)+64))
	n = cF
	goto z
j:
	if base.F64_lt(d, float64(0)) != 0 {
		goto D
	}
	aq = 2147483647
E:
	if base.F64_ne(d, d) != 0 {
		goto F
	}
	ar = aq
G:
	c = ar
	goto a
D:
	aq = -2147483648
	goto E
F:
	ar = 0
	goto G
k:
	if base.I32_wrap_i64(bu) != 0 {
		goto H
	}
	if base.I32_trunc_sat_f64_u(by) == 0 {
		bA = float64(0)
		goto I
	}
H:
	cG = *(*float64)(unsafe.Add(a, uint32(l2)))
	cH = *(*float64)(unsafe.Add(a, uint32(l1)))
	aI = g + base.I32_trunc_sat_f64_u(cH)
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if aJ != -1 {
		Y = aJ
		goto J
	}
	cx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cy
	aK = b + 16
	I = float64(0)
	b5 = 0
	aL = *(*int32)(unsafe.Add(a, _consts[5]))
	cI = *(*float64)(unsafe.Add(a, uint32(aK)))
	z = aL + base.I32_trunc_sat_f64_u(cI)
	b6 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z)+8))
	B = *(*int32)(unsafe.Add(a, uint32(aL+(b6-A)+-4)))
	if B < b5 {
		e = I
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(z)))
	if -1 < aM {
		X = aM
		goto m
	}
	cz = *(*int64)(unsafe.Add(a, uint32(aK)+8))
	r = base.I32_wrap_i64(cz)
	if 83 <= r {
		goto K
	}
	s = 1
e:
	V = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if -1 < V {
		goto L
	}
	if B < A {
		e = I
		goto b
	}
	J = base.F64_floor(base.F64_div(base.F64_convert_i32_s(B-A), base.F64_convert_i32_u(s)))
	if base.F64_gt(J, float64(-2.147483649e+09)) == 0 {
		goto n
	}
	if base.F64_lt(J, float64(2.147483648e+09)) == 0 {
		goto n
	}
	W = base.I32_trunc_sat_f64_s(J)
M:
	if W < 0 {
		e = I
		goto b
	}
	X = W
m:
	e = base.F64_convert_i32_u(X)
b:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto o
	}
	aP = base.I32_trunc_sat_f64_s(e)
N:
	Y = aP
J:
	aQ = g + base.I32_trunc_sat_f64_u(cG)
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if aR != -1 {
		k = aR
		goto O
	}
	cA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cB
	K = float64(0)
	b9 = 0
	aS = *(*int32)(unsafe.Add(a, _consts[5]))
	cJ = *(*float64)(unsafe.Add(a, uint32(b)))
	C = aS + base.I32_trunc_sat_f64_u(cJ)
	ca = *(*int32)(unsafe.Add(a, uint32(C)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C)+8))
	E = *(*int32)(unsafe.Add(a, uint32(aS+(ca-D)+-4)))
	if E < b9 {
		f = K
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(C)))
	if -1 < aT {
		ab = aT
		goto p
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+8))
	t = base.I32_wrap_i64(cC)
	if 83 <= t {
		goto P
	}
	u = 1
f:
	Z = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if -1 < Z {
		goto Q
	}
	if E < D {
		f = K
		goto c
	}
	L = base.F64_floor(base.F64_div(base.F64_convert_i32_s(E-D), base.F64_convert_i32_u(u)))
	if base.F64_gt(L, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(L, float64(2.147483648e+09)) == 0 {
		goto q
	}
	aa = base.I32_trunc_sat_f64_s(L)
R:
	if aa < 0 {
		f = K
		goto c
	}
	ab = aa
p:
	f = base.F64_convert_i32_u(ab)
c:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto r
	}
	aW = base.I32_trunc_sat_f64_s(f)
S:
	k = aW
O:
	if Y-c < k {
		v = -1
		goto d
	}
	if k != 0 {
		goto T
	}
	v = c
d:
	if v != -1 {
		goto U
	}
	bz = float64(0)
V:
	bA = bz
I:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = bA
	m.G0 = b + 80
	return
g:
	if h < 1 {
		goto s
	}
	aC = 4
	T = as + aC
	U = q + g + aC
	aD = h
W:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	if uint32(aE) <= 255 {
		goto X
	}
	ao = float64(0)
	an = 0
Y:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = an
	*(*float64)(unsafe.Add(a, uint32(l2))) = ao
	by = ao
	bu = an
	goto k
B:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+13)>>3))+uint32(_consts[87]))))
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(ax<<1)+uint32(_consts[1]))))
	Q = ax * 12
	x = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[2])))
	bR = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[3])))
	if uint32(bR) <= uint32(x) {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[2]))) = x + ay
	bS = *(*int32)(unsafe.Add(a, _consts[4]))
	bT = 195
	*(*uint8)(unsafe.Add(a, uint32(bS+int32(uint32(x)>>4)))) = uint8(bT)
	q = x
	goto g
aa:
	q = aw
	goto g
ab:
	bN = 0
	bO = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, uint32(i+16))) = bO
	*(*int32)(unsafe.Add(a, uint32(i))) = o
	cr = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = int64(uint64(cr) >> 20)
	bP = *(*int32)(unsafe.Add(a, _consts[90]))
	bQ = Fn2536(m, bP, 33561962, i)
	a = m.M
	Fn1494(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.G0 = i + 32
	goto aa
ac:
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[2]))) = w + av
	bM = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(bM+int32(uint32(w)>>4)))) = uint8(au)
	aw = w
	goto t
C:
	bI = 0
	cn = *(*int64)(unsafe.Add(a, _consts[91]))
	co = *(*int64)(unsafe.Add(a, _consts[92]))
	bc = cn + co
	ah = int64(*(*uint32)(unsafe.Add(a, _consts[93])))
	cp = *(*int64)(unsafe.Add(a, _consts[94]))
	if cp < 51 {
		aj = ah
		goto ad
	}
	cq = *(*int64)(unsafe.Add(a, _consts[95]))
	bd = cq << 1
	be = 134217728
	if bd < be {
		goto ae
	}
	ai = be
af:
	if ah < ai {
		goto ag
	}
	bf = ah
ah:
	aj = bf
ad:
	bg = 134217728
	bh = int64(*(*uint32)(unsafe.Add(a, _consts[88])))
	if uint64(bh) < uint64(bg) {
		goto ai
	}
	G = 0
aj:
	bi = 1048576
	if uint64(bi) < uint64(G) {
		goto ak
	}
	bj = bi
al:
	if uint64(G) < uint64(aj) {
		goto am
	}
	bk = aj
an:
	if bc < bk {
		goto ao
	}
	*(*int64)(unsafe.Add(a, _consts[91])) = 0
	Fn2585(m, bc)
	a = m.M
ao:
	if uint32(o) < 8193 {
		goto ap
	}
	bJ = Fn2586(m, o, au)
	a = m.M
	aw = bJ
	goto t
ae:
	ai = bd
	goto af
ag:
	bf = ai
	goto ah
ai:
	G = int64(uint64(bg-bh) >> 2)
	goto aj
ak:
	bj = G
	goto al
am:
	bk = bj
	goto an
ap:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[87]))))
	bK = Fn2584(m, O)
	a = m.M
	if bK == 0 {
		goto ab
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(O<<1)+uint32(_consts[1]))))
	P = O * 12
	w = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[2])))
	bL = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[3])))
	if uint32(bL) <= uint32(w) {
		o = av
		goto l
	}
	goto ac
Z:
	az = 195
	bU = m.G0
	j = bU - 32
	m.G0 = j
	p = ay
u:
	bV = *(*int32)(unsafe.Add(a, _consts[20]))
	if bV != 0 {
		goto aq
	}
	Fn2566(m)
	a = m.M
	goto u
ar:
	q = aB
	goto g
as:
	b1 = 0
	b2 = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, uint32(j+16))) = b2
	*(*int32)(unsafe.Add(a, uint32(j))) = p
	cw = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = int64(uint64(cw) >> 20)
	b3 = *(*int32)(unsafe.Add(a, _consts[90]))
	b4 = Fn2536(m, b3, 33561962, j)
	a = m.M
	Fn1494(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.G0 = j + 32
	goto ar
at:
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[2]))) = y + aA
	b0 = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(b0+int32(uint32(y)>>4)))) = uint8(az)
	aB = y
	goto v
aq:
	bW = 0
	cs = *(*int64)(unsafe.Add(a, _consts[91]))
	ct = *(*int64)(unsafe.Add(a, _consts[92]))
	bl = cs + ct
	ak = int64(*(*uint32)(unsafe.Add(a, _consts[93])))
	cu = *(*int64)(unsafe.Add(a, _consts[94]))
	if cu < 51 {
		am = ak
		goto au
	}
	cv = *(*int64)(unsafe.Add(a, _consts[95]))
	bm = cv << 1
	bn = 134217728
	if bm < bn {
		goto av
	}
	al = bn
aw:
	if ak < al {
		goto ax
	}
	bo = ak
ay:
	am = bo
au:
	bp = 134217728
	bq = int64(*(*uint32)(unsafe.Add(a, _consts[88])))
	if uint64(bq) < uint64(bp) {
		goto az
	}
	H = 0
aA:
	br = 1048576
	if uint64(br) < uint64(H) {
		goto aB
	}
	bs = br
aC:
	if uint64(H) < uint64(am) {
		goto aD
	}
	bt = am
aE:
	if bl < bt {
		goto aF
	}
	*(*int64)(unsafe.Add(a, _consts[91])) = 0
	Fn2585(m, bl)
	a = m.M
aF:
	if uint32(p) < 8193 {
		goto aG
	}
	bX = Fn2586(m, p, az)
	a = m.M
	aB = bX
	goto v
av:
	al = bm
	goto aw
ax:
	bo = al
	goto ay
az:
	H = int64(uint64(bp-bq) >> 2)
	goto aA
aB:
	bs = H
	goto aC
aD:
	bt = bs
	goto aE
aG:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p+7)>>3))+uint32(_consts[87]))))
	bY = Fn2584(m, R)
	a = m.M
	if bY == 0 {
		goto as
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[1]))))
	S = R * 12
	y = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[2])))
	bZ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[3])))
	if uint32(bZ) <= uint32(y) {
		p = aA
		goto u
	}
	goto at
s:
	aG = 0
	if aG < h {
		goto aH
	}
	aH = aG
aI:
	*(*int32)(unsafe.Add(a, uint32(g+q))) = aH
	ao = base.F64_convert_i32_u(q)
	an = 195
	goto Y
X:
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(aE)
	aF = aD + -1
	if aF != 0 {
		T = T + 2
		U = U + 1
		aD = aF
		goto W
	}
	goto s
aH:
	aH = h
	goto aI
K:
	if !(85 <= uint32(r)) {
		s = 2
		goto e
	}
	if !(87 <= uint32(r)) {
		s = 4
		goto e
	}
	if r == 90 {
		goto aJ
	}
	aN = 8
aK:
	if r == 89 {
		goto aL
	}
	aO = aN
aM:
	s = aO
	goto e
aJ:
	aN = 4
	goto aK
aL:
	aO = 2
	goto aM
n:
	b7 = Fn2551(m, J)
	a = m.M
	W = b7
	goto M
L:
	if V*s+A <= B {
		X = V
		goto m
	}
	e = I
	goto b
o:
	b8 = Fn2551(m, e)
	a = m.M
	aP = b8
	goto N
P:
	if !(85 <= uint32(t)) {
		u = 2
		goto f
	}
	if !(87 <= uint32(t)) {
		u = 4
		goto f
	}
	if t == 90 {
		goto aN
	}
	aU = 8
aO:
	if t == 89 {
		goto aP
	}
	aV = aU
aQ:
	u = aV
	goto f
aN:
	aU = 4
	goto aO
aP:
	aV = 2
	goto aQ
q:
	cb = Fn2551(m, L)
	a = m.M
	aa = cb
	goto R
Q:
	if Z*u+D <= E {
		ab = Z
		goto p
	}
	f = K
	goto c
r:
	cc = Fn2551(m, f)
	a = m.M
	aW = cc
	goto S
T:
	aX = Y - k
	if aX < c {
		v = -1
		goto d
	}
	aY = 4
	ac = aI + aY
	aZ = ac + aX
	a0 = aQ + aY
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	ad = ac + c
aR:
	a1 = aZ + 1 - ad
	ae = 0
	if a1 == ae {
		l = ae
		goto h
	}
	F = ad
	a2 = a1
aS:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if ce == cd&255 {
		goto aT
	}
	a3 = a2 + -1
	if a3 == 0 {
		l = ae
		goto h
	}
	F = F + 1
	a2 = a3
	goto aS
w:
	v = -1
	goto d
aU:
	if l == 0 {
		goto w
	}
	if k == 0 {
		goto aV
	}
	af = l
	ag = a0
	a4 = k
aW:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	a5 = cf - cg
	if a5 != 0 {
		a8 = a5
		goto aX
	}
	a6 = 1
	a7 = a4 + -1
	if a7 != 0 {
		af = af + a6
		ag = ag + a6
		a4 = a7
		goto aW
	}
aV:
	a8 = 0
aX:
	if a8 != 0 {
		goto aY
	}
	v = l - ac
	goto d
h:
	goto aU
aT:
	l = F
	goto h
aY:
	a9 = l + 1
	if uint32(a9) <= uint32(aZ) {
		ad = a9
		goto aR
	}
	goto w
U:
	bz = float64(1)
	goto V
}
func Fn1054(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var by, b, bz, bA, g, ap, h, aq, ar, bB, i, p, bC, bD, bE, O int32
	var bF, as, P, w, bG, bH, at, bI, bJ, bK, bL, au, av, Q, x, bM int32
	var bN, bO, aw, bP, j, q, bQ, bR, bS, R, bT, ax, S, y, bU, bV int32
	var ay, bW, bX, bY, bZ, r, az, T, U, aA, aB, aC, aD, aE, aF, b0 int32
	var b1, V, aG, aH, c, aI, aJ, aK, b2, aL, z, b3, A, B, aM, s int32
	var aN, aO, t, W, b4, X, Y, b5, aP, Z, aQ, aR, b6, aS, C, b7 int32
	var D, E, aT, u, aU, aV, v, aa, b8, ab, ac, b9, aW, k, F, aX int32
	var aY, ad, aZ, a0, ca, ae, a1, af, G, a2, cb, a3, l, ag, ah, a4 int32
	var cc, cd, a5, a6, a7, a8, a9, n int32
	var ce, cf, cg, ch, ci, cj, ck, ba, cl, cm, bb, ai, cn, co, bc, bd int64
	var aj, be, ak, bf, bg, H, bh, bi, bj, cp, cq, cr, bk, al, cs, ct int64
	var bl, bm, am, bn, an, bo, bp, I, bq, br, bs, cu, ao, bt, cv, cw int64
	var cx, cy, cz, cA, cB, cC int64
	var cD, bu, cE, cF, cG, o, bv, bw, d, cH, cI, cJ, J, cK, K, e float64
	var L, cL, N, f, bx float64
	_, _, _, _, _, _ = bD, bI, bL, bR, bW, bZ
	by = m.G0
	b = by - 80
	m.G0 = b
	bz = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bz != 0 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
x:
	ce = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ce&4294967167 != 67 {
		goto y
	}
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cg
z:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ck
	g = *(*int32)(unsafe.Add(a, _consts[5]))
	ba = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if ba == 195 {
		bt = ba
		goto i
	}
	cD = *(*float64)(unsafe.Add(a, uint32(l2)))
	ap = g + base.I32_trunc_sat_f64_u(cD)
	h = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = h + 6
	if uint32(aq) < 8193 {
		goto A
	}
	ar = 195
	bB = m.G0
	i = bB - 32
	m.G0 = i
	p = aq
j:
	bC = *(*int32)(unsafe.Add(a, _consts[20]))
	if bC != 0 {
		goto B
	}
	Fn2566(m)
	a = m.M
	goto j
y:
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ci
	Fn1106(m, b+64, b+48)
	a = m.M
	bA = m.ExcPending
	if bA == 0 {
		goto z
	}
C:
	return
i:
	cE = *(*float64)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(cE))))
	b0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b0 != 1 {
		goto D
	}
	cF = *(*float64)(unsafe.Add(a, uint32(l3)))
	o = cF
E:
	V = 0
	bv = float64(0)
	if base.F64_gt(o, bv)|base.F64_lt(o, bv) != 1 {
		c = V
		goto a
	}
	if base.F64_eq(base.F64_abs(o), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		d = o
		goto F
	}
	bw = base.F64_trunc(o)
	if base.F64_eq(bw, float64(0)) != 0 {
		c = V
		goto a
	}
	d = bw
F:
	if base.F64_le(d, float64(0)) != 0 {
		c = V
		goto a
	}
	if base.F64_ge(d, base.F64_convert_i32_s(aF)) != 0 {
		c = aF
		goto a
	}
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto k
	}
	c = base.I32_trunc_sat_f64_s(d)
a:
	if base.I32_wrap_i64(bt) != 0 {
		goto l
	}
	cH = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(cH) != 0 {
		goto l
	}
	bx = float64(-1)
G:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = bx
	m.G0 = b + 80
	return
e:
	if h < 1 {
		goto m
	}
	az = 4
	T = ap + az
	U = r + g + az
	aA = h
H:
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	if uint32(aB) <= 255 {
		goto I
	}
	ao = 0
	bu = float64(0)
J:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = ao
	*(*float64)(unsafe.Add(a, uint32(l2))) = bu
	bt = ao
	goto i
A:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+13)>>3))+uint32(_consts[87]))))
	av = int32(*(*uint16)(unsafe.Add(a, uint32(au<<1)+uint32(_consts[1]))))
	Q = au * 12
	x = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[2])))
	bM = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[3])))
	if uint32(bM) <= uint32(x) {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[2]))) = x + av
	bN = *(*int32)(unsafe.Add(a, _consts[4]))
	bO = 195
	*(*uint8)(unsafe.Add(a, uint32(bN+int32(uint32(x)>>4)))) = uint8(bO)
	r = x
	goto e
L:
	r = at
	goto e
M:
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, uint32(i+16))) = bJ
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	cp = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = int64(uint64(cp) >> 20)
	bK = *(*int32)(unsafe.Add(a, _consts[90]))
	bL = Fn2536(m, bK, 33561962, i)
	a = m.M
	Fn1494(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = i + 32
	goto L
N:
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[2]))) = w + as
	bH = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(bH+int32(uint32(w)>>4)))) = uint8(ar)
	at = w
	goto n
B:
	bD = 0
	cl = *(*int64)(unsafe.Add(a, _consts[91]))
	cm = *(*int64)(unsafe.Add(a, _consts[92]))
	bb = cl + cm
	ai = int64(*(*uint32)(unsafe.Add(a, _consts[93])))
	cn = *(*int64)(unsafe.Add(a, _consts[94]))
	if cn < 51 {
		ak = ai
		goto O
	}
	co = *(*int64)(unsafe.Add(a, _consts[95]))
	bc = co << 1
	bd = 134217728
	if bc < bd {
		goto P
	}
	aj = bd
Q:
	if ai < aj {
		goto R
	}
	be = ai
S:
	ak = be
O:
	bf = 134217728
	bg = int64(*(*uint32)(unsafe.Add(a, _consts[88])))
	if uint64(bg) < uint64(bf) {
		goto T
	}
	H = 0
U:
	bh = 1048576
	if uint64(bh) < uint64(H) {
		goto V
	}
	bi = bh
W:
	if uint64(H) < uint64(ak) {
		goto X
	}
	bj = ak
Y:
	if bb < bj {
		goto Z
	}
	*(*int64)(unsafe.Add(a, _consts[91])) = 0
	Fn2585(m, bb)
	a = m.M
Z:
	if uint32(p) < 8193 {
		goto aa
	}
	bE = Fn2586(m, p, ar)
	a = m.M
	at = bE
	goto n
P:
	aj = bc
	goto Q
R:
	be = aj
	goto S
T:
	H = int64(uint64(bf-bg) >> 2)
	goto U
V:
	bi = H
	goto W
X:
	bj = bi
	goto Y
aa:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p+7)>>3))+uint32(_consts[87]))))
	bF = Fn2584(m, O)
	a = m.M
	if bF == 0 {
		goto M
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(O<<1)+uint32(_consts[1]))))
	P = O * 12
	w = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[2])))
	bG = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[3])))
	if uint32(bG) <= uint32(w) {
		p = as
		goto j
	}
	goto N
K:
	aw = 195
	bP = m.G0
	j = bP - 32
	m.G0 = j
	q = av
o:
	bQ = *(*int32)(unsafe.Add(a, _consts[20]))
	if bQ != 0 {
		goto ab
	}
	Fn2566(m)
	a = m.M
	goto o
ac:
	r = ay
	goto e
ad:
	bW = 0
	bX = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, uint32(j+16))) = bX
	*(*int32)(unsafe.Add(a, uint32(j))) = q
	cu = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = int64(uint64(cu) >> 20)
	bY = *(*int32)(unsafe.Add(a, _consts[90]))
	bZ = Fn2536(m, bY, 33561962, j)
	a = m.M
	Fn1494(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = j + 32
	goto ac
ae:
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[2]))) = y + ax
	bV = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(bV+int32(uint32(y)>>4)))) = uint8(aw)
	ay = y
	goto p
ab:
	bR = 0
	cq = *(*int64)(unsafe.Add(a, _consts[91]))
	cr = *(*int64)(unsafe.Add(a, _consts[92]))
	bk = cq + cr
	al = int64(*(*uint32)(unsafe.Add(a, _consts[93])))
	cs = *(*int64)(unsafe.Add(a, _consts[94]))
	if cs < 51 {
		an = al
		goto af
	}
	ct = *(*int64)(unsafe.Add(a, _consts[95]))
	bl = ct << 1
	bm = 134217728
	if bl < bm {
		goto ag
	}
	am = bm
ah:
	if al < am {
		goto ai
	}
	bn = al
aj:
	an = bn
af:
	bo = 134217728
	bp = int64(*(*uint32)(unsafe.Add(a, _consts[88])))
	if uint64(bp) < uint64(bo) {
		goto ak
	}
	I = 0
al:
	bq = 1048576
	if uint64(bq) < uint64(I) {
		goto am
	}
	br = bq
an:
	if uint64(I) < uint64(an) {
		goto ao
	}
	bs = an
ap:
	if bk < bs {
		goto aq
	}
	*(*int64)(unsafe.Add(a, _consts[91])) = 0
	Fn2585(m, bk)
	a = m.M
aq:
	if uint32(q) < 8193 {
		goto ar
	}
	bS = Fn2586(m, q, aw)
	a = m.M
	ay = bS
	goto p
ag:
	am = bl
	goto ah
ai:
	bn = am
	goto aj
ak:
	I = int64(uint64(bo-bp) >> 2)
	goto al
am:
	br = I
	goto an
ao:
	bs = br
	goto ap
ar:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(q+7)>>3))+uint32(_consts[87]))))
	bT = Fn2584(m, R)
	a = m.M
	if bT == 0 {
		goto ad
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[1]))))
	S = R * 12
	y = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[2])))
	bU = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[3])))
	if uint32(bU) <= uint32(y) {
		q = ax
		goto o
	}
	goto ae
m:
	aD = 0
	if aD < h {
		goto as
	}
	aE = aD
at:
	*(*int32)(unsafe.Add(a, uint32(g+r))) = aE
	ao = 195
	bu = base.F64_convert_i32_u(r)
	goto J
I:
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(aB)
	aC = aA + -1
	if aC != 0 {
		T = T + 2
		U = U + 1
		aA = aC
		goto H
	}
	goto m
as:
	aE = h
	goto at
D:
	cv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cw
	Fn1113(m, b+64, b+32)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto C
	}
	cG = *(*float64)(unsafe.Add(a, uint32(b)+64))
	o = cG
	goto E
k:
	if base.F64_lt(d, float64(0)) != 0 {
		goto au
	}
	aG = 2147483647
av:
	if base.F64_ne(d, d) != 0 {
		goto aw
	}
	aH = aG
ax:
	c = aH
	goto a
au:
	aG = -2147483648
	goto av
aw:
	aH = 0
	goto ax
l:
	cI = *(*float64)(unsafe.Add(a, uint32(l2)))
	cJ = *(*float64)(unsafe.Add(a, uint32(l1)))
	aI = g + base.I32_trunc_sat_f64_u(cJ)
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if aJ != -1 {
		Z = aJ
		goto ay
	}
	cx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cy
	aK = b + 16
	J = float64(0)
	b2 = 0
	aL = *(*int32)(unsafe.Add(a, _consts[5]))
	cK = *(*float64)(unsafe.Add(a, uint32(aK)))
	z = aL + base.I32_trunc_sat_f64_u(cK)
	b3 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z)+8))
	B = *(*int32)(unsafe.Add(a, uint32(aL+(b3-A)+-4)))
	if B < b2 {
		e = J
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(z)))
	if -1 < aM {
		Y = aM
		goto q
	}
	cz = *(*int64)(unsafe.Add(a, uint32(aK)+8))
	s = base.I32_wrap_i64(cz)
	if 83 <= s {
		goto az
	}
	t = 1
f:
	W = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if -1 < W {
		goto aA
	}
	if B < A {
		e = J
		goto c
	}
	K = base.F64_floor(base.F64_div(base.F64_convert_i32_s(B-A), base.F64_convert_i32_u(t)))
	if base.F64_gt(K, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(K, float64(2.147483648e+09)) == 0 {
		goto r
	}
	X = base.I32_trunc_sat_f64_s(K)
aB:
	if X < 0 {
		e = J
		goto c
	}
	Y = X
q:
	e = base.F64_convert_i32_u(Y)
c:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto s
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto s
	}
	aP = base.I32_trunc_sat_f64_s(e)
aC:
	Z = aP
ay:
	aQ = g + base.I32_trunc_sat_f64_u(cI)
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if aR != -1 {
		k = aR
		goto aD
	}
	cA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cB
	L = float64(0)
	b6 = 0
	aS = *(*int32)(unsafe.Add(a, _consts[5]))
	cL = *(*float64)(unsafe.Add(a, uint32(b)))
	C = aS + base.I32_trunc_sat_f64_u(cL)
	b7 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C)+8))
	E = *(*int32)(unsafe.Add(a, uint32(aS+(b7-D)+-4)))
	if E < b6 {
		f = L
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(C)))
	if -1 < aT {
		ac = aT
		goto t
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+8))
	u = base.I32_wrap_i64(cC)
	if 83 <= u {
		goto aE
	}
	v = 1
g:
	aa = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if -1 < aa {
		goto aF
	}
	if E < D {
		f = L
		goto d
	}
	N = base.F64_floor(base.F64_div(base.F64_convert_i32_s(E-D), base.F64_convert_i32_u(v)))
	if base.F64_gt(N, float64(-2.147483649e+09)) == 0 {
		goto u
	}
	if base.F64_lt(N, float64(2.147483648e+09)) == 0 {
		goto u
	}
	ab = base.I32_trunc_sat_f64_s(N)
aG:
	if ab < 0 {
		f = L
		goto d
	}
	ac = ab
t:
	f = base.F64_convert_i32_u(ac)
d:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto v
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto v
	}
	aW = base.I32_trunc_sat_f64_s(f)
aH:
	k = aW
aD:
	F = -1
	if Z-c < k {
		n = F
		goto b
	}
	if k != 0 {
		goto aI
	}
	n = c
b:
	bx = base.F64_convert_i32_s(n)
	goto G
az:
	if !(85 <= uint32(s)) {
		t = 2
		goto f
	}
	if !(87 <= uint32(s)) {
		t = 4
		goto f
	}
	if s == 90 {
		goto aJ
	}
	aN = 8
aK:
	if s == 89 {
		goto aL
	}
	aO = aN
aM:
	t = aO
	goto f
aJ:
	aN = 4
	goto aK
aL:
	aO = 2
	goto aM
r:
	b4 = Fn2551(m, K)
	a = m.M
	X = b4
	goto aB
aA:
	if W*t+A <= B {
		Y = W
		goto q
	}
	e = J
	goto c
s:
	b5 = Fn2551(m, e)
	a = m.M
	aP = b5
	goto aC
aE:
	if !(85 <= uint32(u)) {
		v = 2
		goto g
	}
	if !(87 <= uint32(u)) {
		v = 4
		goto g
	}
	if u == 90 {
		goto aN
	}
	aU = 8
aO:
	if u == 89 {
		goto aP
	}
	aV = aU
aQ:
	v = aV
	goto g
aN:
	aU = 4
	goto aO
aP:
	aV = 2
	goto aQ
u:
	b8 = Fn2551(m, N)
	a = m.M
	ab = b8
	goto aG
aF:
	if aa*v+D <= E {
		ac = aa
		goto t
	}
	f = L
	goto d
v:
	b9 = Fn2551(m, f)
	a = m.M
	aW = b9
	goto aH
aI:
	aX = Z - k
	if aX < c {
		n = F
		goto b
	}
	aY = 4
	ad = aI + aY
	aZ = ad + aX
	a0 = aQ + aY
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	ae = ad + c
aR:
	a1 = aZ + 1 - ae
	af = 0
	if a1 == af {
		l = af
		goto h
	}
	G = ae
	a2 = a1
aS:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if cb == ca&255 {
		goto aT
	}
	a3 = a2 + -1
	if a3 == 0 {
		l = af
		goto h
	}
	G = G + 1
	a2 = a3
	goto aS
w:
	n = F
	goto b
aU:
	if l == 0 {
		n = F
		goto b
	}
	if k == 0 {
		goto aV
	}
	ag = l
	ah = a0
	a4 = k
aW:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	a5 = cc - cd
	if a5 != 0 {
		a8 = a5
		goto aX
	}
	a6 = 1
	a7 = a4 + -1
	if a7 != 0 {
		ag = ag + a6
		ah = ah + a6
		a4 = a7
		goto aW
	}
aV:
	a8 = 0
aX:
	if a8 != 0 {
		goto aY
	}
	n = l - ad
	goto b
h:
	goto aU
aT:
	l = G
	goto h
aY:
	a9 = l + 1
	if uint32(a9) <= uint32(aZ) {
		ae = a9
		goto aR
	}
	goto w
	goto w
}
func Fn1130(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, I, J, c, p, K, L, N, q, O, P, r, Q, s, R, S int64
	var T, U, V, W, t, u, X, Y, l, Z, aa, ab, ac, ad int64
	var ae, b, af, v, w, x, y, n, i, ag, ah, ai, aj, e, ak, z int32
	var j, A, al, B, g, am, h, C, f, an, ao, ap, D, aq, ar, as int32
	var at, au, E, o, av int32
	var aw, k, ax, F, G, H float64
	d = 0
	ae = m.G0
	b = ae - 272
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = J
	Fn1132(m, b+256, b+144)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 72
	aw = *(*float64)(unsafe.Add(a, uint32(b)+256))
	v = base.I32_trunc_sat_f64_u(aw)
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(v)
	w = 0
	x = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[1]))))
	n = x * 12
	i = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[2])))
	ag = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[3])))
	if uint32(ag) <= uint32(i) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[2]))) = i + y
	ah = *(*int32)(unsafe.Add(a, _consts[4]))
	ai = 72
	*(*uint8)(unsafe.Add(a, uint32(ah+int32(uint32(i)>>4)))) = uint8(ai)
	e = i
h:
	ak = 0
	z = *(*int32)(unsafe.Add(a, _consts[5]))
	j = z + e
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 4
	A = e + 16
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	base.MemoryFill(m, z+A, int32(0), int32(32))
	al = 0
	B = *(*int32)(unsafe.Add(a, _consts[5]))
	g = B + v
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if am == al {
		goto i
	}
	h = w
	k = float64(0)
j:
	if -1 < h {
		f = h
		goto k
	}
	if base.F64_gt(k, float64(0)) != 0 {
		goto l
	}
	C = 0
m:
	f = C
k:
	if 2147483646 < uint32(f) {
		goto e
	}
	if base.F64_ne(k, base.F64_convert_i32_u(f)) != 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(an) <= uint32(f) {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(ao) <= uint32(f) {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = *(*int64)(unsafe.Add(a, uint32(B+ap+f<<3)))
	if c == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(c) {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
d:
	O = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = P
o:
	r = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = r
	Q = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Q
	s = r & 4294967295
	if l2 != 2 {
		goto p
	}
	if s != 5 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = S
	Fn2647(m, b+256, e, b)
	a = m.M
a:
	E = h + 1
	if E < h {
		goto q
	}
	o = E
r:
	H = base.F64_convert_i32_s(o)
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if base.F64_lt(H, base.F64_convert_i32_u(av)) != 0 {
		h = o
		k = H
		goto j
	}
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(e)
	m.G0 = b + 272
	return
b:
	return
g:
	aj = Fn2564(m, y, 72)
	a = m.M
	e = aj
	goto h
l:
	C = -1
	goto m
c:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = q
	goto d
e:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = k
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = p
	K = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = p
	N = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N
	Fn1248(m, b+208, b+128, b+112)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	goto o
n:
	if c&4398046511104 != 0 {
		D = b + 256
		*(*int64)(unsafe.Add(a, uint32(D)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(D))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto d
p:
	if s == 5 {
		goto a
	}
	if l2 != 0 {
		goto f
	}
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = W
	Fn1214(m, b+192, b+96, b+80)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if as != 0 {
		goto s
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+192))
	if base.I32_trunc_sat_f64_u(ax) == 0 {
		goto a
	}
s:
	t = 4663591763351437312
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = t
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = u
	X = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	Fn1266(m, b+256, b+64, b+48, -2091850227)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	Z = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Z
	if 1 < uint64(l+-1) {
		goto t
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+208))
	G = float64(0)
	if base.F64_gt(F, G)|base.F64_lt(F, G) != 1 {
		goto a
	}
f:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad
	Fn2647(m, b+256, e, b+16)
	a = m.M
	goto a
t:
	if l == 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	au = Fn2548(m, b+32)
	a = m.M
	if au == 0 {
		goto a
	}
	goto f
q:
	o = 2147483647
	goto r
}
func Fn1153(m *base.Module, l0 int32) int32 {
	a := m.M
	var ac, ad, b, ae, A, B, af, ag, ah, C, ai, D, E, F, s, j int32
	var aj, ak, al, am, d, an, G, k, H, I, c, h, ao, i, J, e int32
	var ap, aq, ar, K, as, L, at, N, t, au, O, l, av, u, aw, P int32
	var v, n, ax, ay, Q, w, R, o, az, aA, S, x, T, p, aB, aC int32
	var q int32
	var U, V, aD, aE, W, f, X, aF, aG, aH, Y, aI, aJ, aK int64
	var aL, aM, Z, r, aa, y, aN, g, z, ab, aO, aP, aQ float64
	_, _ = ac, ae
	ac = 0
	U = 0
	ad = m.G0
	b = ad - 176
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = U
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = V
	aD = *(*int64)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aD
	ae = 8
	aE = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = U
	aL = *(*float64)(unsafe.Add(a, _consts[96]))
	W = int64(*(*uint32)(unsafe.Add(a, _consts[97])))
	A = Fn2668(m, b+80, b+64)
	a = m.M
	if A != 2 {
		C = A
		goto d
	}
	if W == 2 {
		goto b
	}
	if W&4294967167 != 67 {
		goto b
	}
	B = base.I32_trunc_sat_f64_u(aL)
	if B != 0 {
		goto h
	}
	q = l0
c:
	m.G0 = b + 176
	return q
b:
	*(*int64)(unsafe.Add(a, _consts[97])) = 1
	ai = 0
	aM = *(*float64)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, _consts[96])) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 72
	D = base.I32_trunc_sat_f64_u(aM)
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(D)
	E = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1)+uint32(_consts[1]))))
	s = E * 12
	j = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[2])))
	aj = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[3])))
	if uint32(aj) <= uint32(j) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[2]))) = j + F
	ak = *(*int32)(unsafe.Add(a, _consts[4]))
	al = 72
	*(*uint8)(unsafe.Add(a, uint32(ak+int32(uint32(j)>>4)))) = uint8(al)
	d = j
j:
	an = 0
	G = *(*int32)(unsafe.Add(a, _consts[5]))
	k = G + d
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 4
	H = d + 16
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(k))) = ai
	base.MemoryFill(m, G+H, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(d)
	I = 0
	c = *(*int32)(unsafe.Add(a, _consts[5]))
	h = c + D
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if ao == I {
		O = I
		goto k
	}
	Z = float64(0)
	r = Z
	i = 0
	aa = Z
l:
	if -1 < i {
		e = i
		goto m
	}
	if base.F64_gt(r, float64(0)) != 0 {
		goto n
	}
	J = 0
o:
	e = J
m:
	if 2147483646 < uint32(e) {
		goto e
	}
	if base.F64_ne(r, base.F64_convert_i32_u(e)) != 0 {
		goto e
	}
	y = float64(0)
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(ap) <= uint32(e) {
		g = y
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(aq) <= uint32(e) {
		g = y
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f = *(*int64)(unsafe.Add(a, uint32(c+ar+e<<3)))
	if f == 0 {
		g = y
		goto a
	}
	if 18444492273895866367 < uint64(f) {
		goto p
	}
	g = base.F64_reinterpret_i64(f)
a:
	L = base.I32_trunc_sat_f64_u(g)
	at = *(*int32)(unsafe.Add(a, uint32(c+L)))
	if at != 0 {
		goto q
	}
	z = float64(1)
r:
	N = i + 1
	if N < i {
		goto s
	}
	t = N
t:
	ab = base.F64_convert_i32_s(t)
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if base.F64_lt(ab, base.F64_convert_i32_u(au)) != 0 {
		r = ab
		i = t
		aa = z
		goto l
	}
	O = base.F64_ne(z, float64(0))
k:
	l = Fn1142(m, 8, 0)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(c+d)))
	if av != 0 {
		goto u
	}
	aO = *(*float64)(unsafe.Add(a, _consts[98]))
	Q = l * 24
	w = base.I32_trunc_sat_f64_u(aO)
v:
	R = c + Q
	o = R + w
	az = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if az != -1 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = l0
x:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = l0
	if O == 0 {
		q = l
		goto c
	}
	S = 0
	x = Fn1142(m, S, S)
	a = m.M
	aQ = *(*float64)(unsafe.Add(a, _consts[98]))
	T = base.I32_trunc_sat_f64_u(aQ)
	p = R + T
	aB = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if aB != -1 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = x
z:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = x
	q = l
	goto c
d:
	if C == 0 {
		goto b
	}
	q = l0
	goto c
h:
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[5]))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+B)))
	C = base.B2i32(ah == af)
	goto d
i:
	am = Fn2564(m, F, 72)
	a = m.M
	d = am
	goto j
n:
	J = -1
	goto o
f:
	aN = *(*float64)(unsafe.Add(a, uint32(b)+160))
	g = aN
	goto a
e:
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = r
	X = 1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = X
	aF = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	aH = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aH
	Fn1248(m, b+160, b+48, b+32)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto g
	}
	goto f
p:
	if f&4398046511104 != 0 {
		K = b + 160
		*(*int64)(unsafe.Add(a, uint32(K)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(K))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto f
	}
	g = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto a
g:
	return 0
q:
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(L)
	Y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	aI = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aI
	Fn2647(m, b+160, d, b+16)
	a = m.M
	z = aa
	goto r
s:
	t = 2147483647
	goto t
u:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = aK
	u = Fn1149(m, b, 0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto g
	}
	P = l * 24
	aP = *(*float64)(unsafe.Add(a, _consts[98]))
	v = base.I32_trunc_sat_f64_u(aP)
	n = c + P + v
	ax = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if ax != -1 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = u
B:
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = u
	Q = P
	w = v
	goto v
A:
	ay = *(*int32)(unsafe.Add(a, uint32(n)+20))
	*(*int32)(unsafe.Add(a, uint32(c+ay*24+v)+16)) = u
	goto B
w:
	aA = *(*int32)(unsafe.Add(a, uint32(o)+20))
	*(*int32)(unsafe.Add(a, uint32(c+aA*24+w)+16)) = l0
	goto x
y:
	aC = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(c+aC*24+T)+16)) = x
	goto z
}
func Fn1208(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, s, O, P, Q, t, R, u, v, w, f, j, k, S, T, x float64
	var U, y, c float64
	var V, b, e, W, X, Y, Z, z, aa, ab, A, B, C, ac, h, ad int32
	var l, D, E, F, G, ae, H, n, af, ag, ah, I, ai, aj, ak int32
	var o, J, al, am, an, ao, ap, aq, ar, p, K, L, i, d, as, at int64
	var au, N, av, aw, ax, ay, az, aA, aB, q, aC, r int64
	_, _ = ac, ad
	g = float64(0)
	V = m.G0
	b = V - 160
	m.G0 = b
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	e = base.I32_wrap_i64(o)
	if e&-129 == 67 {
		c = g
		goto a
	}
	if e < 6 {
		c = g
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(e == 7)&base.B2i32(base.I32_trunc_sat_f64_u(s) == 0) != 0 {
		c = g
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if J == 0 {
		goto e
	}
	if J != 7 {
		goto j
	}
	O = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(O) == 0 {
		goto e
	}
j:
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = o
	al = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = al
	if e == 7 {
		goto f
	}
	if e != 33 {
		goto k
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = an
	Fn1258(m, b+128, b+80)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+136))
	P = *(*float64)(unsafe.Add(a, uint32(b)+128))
	p = ao
	t = P
l:
	if base.I32_wrap_i64(p) != 0 {
		L = p
		u = t
		goto m
	}
n:
	Fn1453(m, b+96, e)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+104))
	if K == 0 {
		c = g
		goto a
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+96))
	L = K
	u = R
m:
	i = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	v = *(*float64)(unsafe.Add(a, uint32(l1)))
	w = float64(0)
	d = L
	f = u
o:
	B = base.I32_trunc_sat_f64_u(f)
	if d != 7 {
		goto p
	}
	if B == 0 {
		c = w
		goto a
	}
p:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = f
	as = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	C = Fn2668(m, b+48, b+32)
	a = m.M
	if C != 2 {
		H = C
		goto g
	}
	ac = base.B2i32(i&4294967295 == 2)
	if i&4294967295 == 2 {
		goto q
	}
	j = v
r:
	h = base.I32_wrap_i64(d)
	ad = base.B2i32(h == 2)
	if h == 2 {
		goto s
	}
	l = h
t:
	if h == 2 {
		goto u
	}
	k = f
v:
	if i&4294967295 == 2 {
		goto w
	}
	N = i
x:
	D = base.I32_wrap_i64(N)
	if D&-129 != 67 {
		goto h
	}
	if l != 1 {
		goto h
	}
	if base.F64_ne(k, float64(0)) != 0 {
		goto c
	}
	E = base.I32_trunc_sat_f64_u(j)
	if E != 0 {
		G = E
		goto i
	}
y:
	c = float64(1)
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 160
	return
e:
	Fn2562(m, 42, 41400)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Z = *(*int32)(unsafe.Add(a, _consts[5]))
	Q = *(*float64)(unsafe.Add(a, uint32(b)+144))
	z = Z + base.I32_trunc_sat_f64_u(Q)
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(z)+5)))
	aa = *(*int32)(unsafe.Add(a, uint32(z)+8))
	p = ar
	t = base.F64_convert_i32_s(aa)
	goto l
k:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	Fn1256(m, b+144, b+64)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if Y != 7 {
		goto n
	}
	goto f
b:
	return
c:
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	av = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = av
	n = base.I32_wrap_i64(d)
	if n == 7 {
		goto d
	}
	if n != 33 {
		goto z
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ax
	Fn1258(m, b+128, b+16)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+136))
	S = *(*float64)(unsafe.Add(a, uint32(b)+128))
	q = ay
	x = S
A:
	if base.I32_wrap_i64(q) != 0 {
		r = q
		y = x
		goto B
	}
C:
	Fn1453(m, b+144, n)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+152))
	U = *(*float64)(unsafe.Add(a, uint32(b)+144))
	r = aC
	y = U
B:
	if r != 0 {
		d = r
		f = y
		goto o
	}
	c = w
	goto a
g:
	if H == 0 {
		goto c
	}
	c = float64(1)
	goto a
q:
	j = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(v))
	goto r
s:
	l = 1
	goto t
u:
	k = base.F64_convert_i32_u(B)
	goto v
i:
	ae = *(*int32)(unsafe.Add(a, uint32(A+G)))
	H = base.B2i32(ae == 0)
	goto g
h:
	if D != 1 {
		goto c
	}
	if l&-129 != 67 {
		goto c
	}
	if base.F64_ne(j, float64(0)) != 0 {
		goto c
	}
	F = base.I32_trunc_sat_f64_u(k)
	if F == 0 {
		goto y
	}
	G = F
	goto i
w:
	N = 1
	goto x
d:
	T = *(*float64)(unsafe.Add(a, uint32(b)+144))
	I = A + base.I32_trunc_sat_f64_u(T)
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(I)+5)))
	ai = *(*int32)(unsafe.Add(a, uint32(I)+8))
	q = aB
	x = base.F64_convert_i32_s(ai)
	goto A
z:
	az = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = aA
	Fn1256(m, b+144, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ah != 7 {
		goto C
	}
	goto d
	goto d
}
func Fn1243(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var O, b, r, s, f, t, P, Q, u, R, S, T, v, w, U, V int32
	var x, i, j, c, y, W, X, z, Y, A, Z, B, C, D, aa, E int32
	var ab, ac, ad, F, G, k, H, I, ae, l, af, ag, ah, ai, aj int32
	var ak, n, al, g, o, am, h float64
	var p, J, K, an, ao, ap, d, aq, ar, as, at, au, av, aw, ax, ay int64
	var az, q, L, N, aA, aB, aC, e, aD, aE, aF, aG, aH, aI, aJ, aK int64
	var aL int64
	_, _, _, _, _ = T, V, W, ag, ai
	O = m.G0
	b = O - 304
	m.G0 = b
	r = -1
	s = 0
k:
	if r == 1 {
		D = s
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f&-129 == 67 {
		goto d
	}
	if f < 6 {
		goto d
	}
	ak = *(*float64)(unsafe.Add(a, uint32(l1)))
	t = 0
	if base.B2i32(f == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ak) == t) == t {
		goto l
	}
d:
	Fn2562(m, 42, 37760)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 304
	return
m:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = aj + -1
	goto b
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = ah + -1
	goto b
a:
	ad = int32(m.ExcTag)
	aL = int64(m.ExcVals[0])
	m.ExcPending = 0
	if ad == 0 {
		goto o
	}
	m.ExcPending = 1
p:
	return
c:
	if D != 0 {
		goto n
	}
	o = *(*float64)(unsafe.Add(a, uint32(l2)))
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(q) != 7 {
		h = o
		e = q
		goto e
	}
	if base.I32_trunc_sat_f64_u(o) == 0 {
		h = o
		e = q
		goto e
	}
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = L
	N = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = N
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	Fn1254(m, b+256, b+72, b+56)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+256))
	aC = *(*int64)(unsafe.Add(a, uint32(b)+264))
	h = am
	e = aC
e:
	E = base.I32_wrap_i64(e)
	if E != 5 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = h
f:
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aK
	Fn1176(m, l0, b+24, b+8)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto m
l:
	n = *(*float64)(unsafe.Add(a, uint32(l2)))
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(p) != 7 {
		g = n
		d = p
		goto g
	}
	if base.I32_trunc_sat_f64_u(n) == 0 {
		g = n
		d = p
		goto g
	}
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = J
	K = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = K
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = J
	Fn1254(m, b+208, b+152, b+136)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+208))
	ap = *(*int64)(unsafe.Add(a, uint32(b)+216))
	g = al
	d = ap
g:
	u = base.I32_wrap_i64(d)
	if u != 5 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = g
h:
	au = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l2))) = av
	if f != 33 {
		goto s
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = az
	Fn1270(m, l0, b+104, b+88)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
r:
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = g
	if u&-129 == 67 {
		aq = *(*int64)(unsafe.Add(a, uint32(b)+232))
		*(*int64)(unsafe.Add(a, uint32(b)+200)) = aq
		ar = *(*int64)(unsafe.Add(a, uint32(b)+224))
		*(*int64)(unsafe.Add(a, uint32(b)+192)) = ar
		goto h
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = at
	Fn1106(m, b+192, b+120)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto h
s:
	T = 0
	v = *(*int32)(unsafe.Add(a, _consts[14]))
	w = v + 1
	*(*int32)(unsafe.Add(a, _consts[14])) = w
	U = *(*int32)(unsafe.Add(a, _consts[15]))
	if v < U {
		A = w
		goto i
	}
	V = 0
	x = *(*int32)(unsafe.Add(a, _consts[14]))
	i = *(*int32)(unsafe.Add(a, _consts[15]))
	if x <= i {
		y = i
		goto t
	}
	j = i
u:
	if j != 0 {
		goto v
	}
	c = 8
w:
	if c < x {
		j = c
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = c
	y = c
t:
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[16]))
	z = Fn942(m, X, y*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[16])) = z
	if z != 0 {
		goto x
	}
	Fn1494(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Z = *(*int32)(unsafe.Add(a, _consts[16]))
	B = Z + A*164 + -164
	C = b + 172
	if C == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	D = 0
	goto c
x:
	Y = *(*int32)(unsafe.Add(a, _consts[14]))
	A = Y
	goto i
v:
	c = j << 1
	goto w
y:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = h
	if E&-129 == 67 {
		aD = *(*int64)(unsafe.Add(a, uint32(b)+280))
		*(*int64)(unsafe.Add(a, uint32(b)+184)) = aD
		aE = *(*int64)(unsafe.Add(a, uint32(b)+272))
		*(*int64)(unsafe.Add(a, uint32(b)+176)) = aE
		goto f
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aG
	Fn1106(m, b+176, b+40)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto f
o:
	F = int32(aL)
	m.G0 = b
	G = *(*int32)(unsafe.Add(a, uint32(F+4)))
	k = *(*int32)(unsafe.Add(a, uint32(F)))
	H = b + 172
	I = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if I == 0 {
		goto j
	}
	if H == 0 {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	if ae == H {
		goto z
	}
	l = 0
A:
	if l != 0 {
		goto B
	}
	Fn21(m, k, G)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	r = l
	s = G
	goto k
j:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	l = I
	goto A
}
func Fn1250(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Q, b, d, v, w, x, i, y, p, R, S, T, z, j, A, U int32
	var k, l, B, C, g, q, D, E, r, F, G, H, s, V, I, W int32
	var X int32
	var Y, e, Z, aa, ab, n, f, c, J, t, ac, o float64
	var ad, K, ae, af, ag, u, L, N, ah, ai, aj, h, ak, al, am, an int64
	var O, P, ao, ap int64
	Q = m.G0
	b = Q - 144
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d != 72 {
		goto m
	}
	Y = *(*float64)(unsafe.Add(a, uint32(l1)))
	v = base.I32_trunc_sat_f64_u(Y)
	e = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto g
	}
	i = base.I32_trunc_sat_f64_s(e)
n:
	y = *(*int32)(unsafe.Add(a, _consts[5]))
	p = y + v
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(R) <= uint32(i) {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(S) <= uint32(i) {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ad = *(*int64)(unsafe.Add(a, uint32(y+T+i<<3)))
	if ad == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
c:
	m.G0 = b + 144
	return
h:
	t = *(*float64)(unsafe.Add(a, uint32(l2)))
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(u) != 7 {
		o = t
		h = u
		goto i
	}
	if base.I32_trunc_sat_f64_u(t) == 0 {
		o = t
		h = u
		goto i
	}
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	N = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = N
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	Fn1254(m, b+112, b+64, b+48)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto d
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+112))
	aj = *(*int64)(unsafe.Add(a, uint32(b)+120))
	o = ac
	h = aj
i:
	I = base.I32_wrap_i64(h)
	if I != 5 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = o
e:
	O = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = P
	ao = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ap
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	Fn1215(m, l0, b+16, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto d
	}
	goto c
m:
	if 11 < uint32(d+-80) {
		goto h
	}
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ag
	aa = *(*float64)(unsafe.Add(a, uint32(b)+96))
	z = *(*int32)(unsafe.Add(a, _consts[5]))
	ab = *(*float64)(unsafe.Add(a, uint32(l1)))
	j = z + base.I32_trunc_sat_f64_u(ab)
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	if A != -1 {
		s = A
		goto j
	}
	n = float64(0)
	U = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	l = *(*int32)(unsafe.Add(a, uint32(z+(U-k)+-4)))
	if l < 0 {
		c = n
		goto a
	}
	if 83 <= uint32(d) {
		goto p
	}
	g = 1
f:
	q = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if -1 < q {
		goto q
	}
	if l < k {
		c = n
		goto a
	}
	f = base.F64_floor(base.F64_div(base.F64_convert_i32_s(l-k), base.F64_convert_i32_u(g)))
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto k
	}
	r = base.I32_trunc_sat_f64_s(f)
r:
	if r < 0 {
		c = n
		goto a
	}
	F = r
s:
	c = base.F64_convert_i32_u(F)
a:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto l
	}
	s = base.I32_trunc_sat_f64_s(c)
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if base.F64_lt(aa, base.F64_convert_i32_s(s)) != 0 {
		goto t
	}
	J = float64(0)
u:
	*(*float64)(unsafe.Add(a, uint32(l0))) = J
	goto c
g:
	if base.F64_lt(e, float64(0)) != 0 {
		goto v
	}
	w = 2147483647
w:
	if base.F64_ne(e, e) != 0 {
		goto x
	}
	x = w
y:
	i = x
	goto n
v:
	w = -2147483648
	goto w
x:
	x = 0
	goto y
b:
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(v)
	K = 72
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
	ae = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ae
	Fn1261(m, b+128, b+80)
	a = m.M
	Z = *(*float64)(unsafe.Add(a, uint32(b)+128))
	if base.F64_eq(Z, float64(0)) != 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
p:
	if !(85 <= uint32(d)) {
		g = 2
		goto f
	}
	if !(87 <= uint32(d)) {
		g = 4
		goto f
	}
	if d == 90 {
		goto z
	}
	B = 8
A:
	if d == 89 {
		goto B
	}
	C = B
C:
	g = C
	goto f
z:
	B = 4
	goto A
B:
	C = 2
	goto C
k:
	if base.F64_lt(f, float64(0)) != 0 {
		goto D
	}
	D = 2147483647
E:
	if base.F64_ne(f, f) != 0 {
		goto F
	}
	E = D
G:
	r = E
	goto r
q:
	if q*g+k <= l {
		F = q
		goto s
	}
	c = n
	goto a
D:
	D = -2147483648
	goto E
F:
	E = 0
	goto G
l:
	if base.F64_lt(c, float64(0)) != 0 {
		goto H
	}
	G = 2147483647
I:
	if base.F64_ne(c, c) != 0 {
		goto J
	}
	H = G
K:
	s = H
	goto j
H:
	G = -2147483648
	goto I
J:
	H = 0
	goto K
t:
	J = float64(1)
	goto u
d:
	return
o:
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = o
	if I&-129 == 67 {
		ak = *(*int64)(unsafe.Add(a, uint32(b)+136))
		*(*int64)(unsafe.Add(a, uint32(b)+120)) = ak
		al = *(*int64)(unsafe.Add(a, uint32(b)+128))
		*(*int64)(unsafe.Add(a, uint32(b)+112)) = al
		goto e
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = an
	Fn1106(m, b+112, b+32)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto d
	}
	goto e
	goto e
}
func Fn1275(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, N, O, P, Q, R, S, T, U, s, V, W, X, Y, t, Z int64
	var aa, ab, ac, ad, u int64
	var ae, b, v, af, ag, ah, ai, i, aj, l, c, e, ak, al, am, an int32
	var ao, ap, aq, ar, as, w, x, g, at, y, z, A, au, av, f, B int32
	var n, aw, ax, ay, h, az, C, j, k, D, E, F, aA, G, H, aB int32
	var I, J, aC, aD, aE, K, aF, aG, o, aH, aI, aJ, p, aK, aL, L int32
	var aM, aN, aO int32
	var aP, aQ, aR, aS, q, d float64
	_ = ar
	r = 0
	ae = m.G0
	b = ae - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v == 7 {
		goto f
	}
	if v != 33 {
		goto j
	}
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Q
	Fn1277(m, b+112, b+96, b+80)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+112))
	if base.F64_ne(aP, float64(0)) != 0 {
		goto a
	}
	Fn2562(m, 42, 46200)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	m.G0 = b + 144
	return
f:
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	i = base.I32_wrap_i64(s)
	if i < 6 {
		goto a
	}
	if i&-129 == 67 {
		goto a
	}
	aj = 0
	l = *(*int32)(unsafe.Add(a, _consts[5]))
	aQ = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = base.I32_trunc_sat_f64_u(aQ)
	e = l + c
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ak&2 == aj {
		goto d
	}
	aR = *(*float64)(unsafe.Add(a, uint32(l2)))
	al = Fn1369(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	an = Fn1369(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	if al == c {
		goto d
	}
	if an == base.I32_trunc_sat_f64_u(aR) {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[99])) = 1
d:
	if i != 36 {
		goto k
	}
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	Fn1461(m, b+112, b+48)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
k:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aq&16 == 0 {
		goto l
	}
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, _consts[100])) = as + 1
l:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	if w != 0 {
		goto m
	}
	aS = *(*float64)(unsafe.Add(a, uint32(l2)))
	d = aS
g:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto h
	}
	F = base.I32_trunc_sat_f64_s(d)
n:
	*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = F
	if c == 0 {
		goto a
	}
	aA = 0
	G = *(*int32)(unsafe.Add(a, _consts[20]))
	if G == aA {
		goto a
	}
	H = int32(uint32(c) >> 4)
	if uint32(c) < uint32(G) {
		goto o
	}
	aB = *(*int32)(unsafe.Add(a, _consts[22]))
	I = int32(uint32(c) >> 5)
	J = aB + I&134217472 + I&224
	ac = *(*int64)(unsafe.Add(a, uint32(J)))
	ad = *(*int64)(unsafe.Add(a, uint32(J)+16))
	if ac&(int64(1)<<(uint(base.I64_extend_i32_u(H))%64))&(ad^-1) == 0 {
		goto p
	}
o:
	aC = *(*int32)(unsafe.Add(a, _consts[21]))
	aD = 1
	*(*uint8)(unsafe.Add(a, uint32(aC+int32(uint32(c)>>9)))) = uint8(aD)
p:
	aE = *(*int32)(unsafe.Add(a, _consts[4]))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(aE+H))))
	if K == 7 {
		goto a
	}
	if K == 246 {
		goto a
	}
	aF = 7
	aG = *(*int32)(unsafe.Add(a, _consts[101]))
	o = int32(uint32(c) >> 13)
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG+o))))
	switch aH + -1 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
c:
	goto a
j:
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = S
	Fn1256(m, b+112, b+64)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l1))) = U
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ai != 7 {
		goto a
	}
	goto f
b:
	return
m:
	q = *(*float64)(unsafe.Add(a, uint32(l2)))
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	if i == 7 {
		goto s
	}
	x = 3
t:
	g = Fn1278(m, x, b+32, base.I32_trunc_sat_f64_u(q), 0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	y = 0
	z = base.B2i32(g == y)
	A = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if A == y {
		j = g
		k = z
		goto e
	}
	if g == 0 {
		j = g
		k = z
		goto e
	}
	au = *(*int32)(unsafe.Add(a, _consts[102]))
	av = *(*int32)(unsafe.Add(a, uint32(l+au+w*24)+8))
	f = l + av + 8
	B = g
	n = 1
u:
	aw = *(*int32)(unsafe.Add(a, uint32(f+4)))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_s(aw)
	t = int64(*(*uint8)(unsafe.Add(a, uint32(f+9))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	Z = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	h = Fn1278(m, B, b+16, ay, ax)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	C = base.B2i32(h == 0)
	if uint32(A) <= uint32(n) {
		j = h
		k = C
		goto e
	}
	if h != 0 {
		f = f + 12
		B = h
		n = n + 1
		goto u
	}
	j = h
	k = C
e:
	if k == 0 {
		goto v
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	Fn1549(m, b+112, b)
	a = m.M
	d = q
	goto g
s:
	x = 2
	goto t
v:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(j)
	d = q
	goto g
h:
	if base.F64_lt(d, float64(0)) != 0 {
		goto w
	}
	D = 2147483647
x:
	if base.F64_ne(d, d) != 0 {
		goto y
	}
	E = D
z:
	F = E
	goto n
w:
	D = -2147483648
	goto x
y:
	E = 0
	goto z
i:
	aO = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(aO+int32(uint32(c)>>4)))) = uint8(aF)
	goto c
r:
	if c&8191 != 0 {
		goto c
	}
	goto i
q:
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[103]))
	p = aJ + o*12
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	if aK&8 == aI {
		L = o
		goto A
	}
	aL = *(*int32)(unsafe.Add(a, uint32(p)+8))
	L = aL
A:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	aN = base.I32_rem_u_s(c-L<<13, aM)
	if aN == 0 {
		goto i
	}
	goto c
	goto c
}
func Fn1294(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bN, r, s, t, b, L, e, N, c, j, ax, ay, bO, f, k, bP int32
	var bQ, bR, O, bS, az, P, u, bT, bU, aA, bV, bW, bX, bY, aB, aC int32
	var Q, v, bZ, b0, b1, aD, b2, g, l, b3, b4, b5, R, b6, aE, S int32
	var w, b7, b8, aF, b9, ca, cb, cc, x, aG, aH, aI, aJ, aK, cd, h int32
	var n, ce, cf, cg, T, ch, aL, U, y, ci, cj, aM, ck, cl, cm, cn int32
	var aN, aO, V, z, co, cp, cq, aP, cr, i, o, cs, ct, cu, W, cv int32
	var aQ, X, A, cw, cx, aR, cy, cz, cA, cB, d, aS, aT, aU, Y, aV int32
	var Z, B, C, D, cC, aW, cD, aX, cE, cF, aa, ab, aY, ac, ad, aZ int32
	var cG, a0, a1, a2, ae, a3, af, E, F, G, cH, a4, cI, a5, cJ, cK int32
	var ag, ah, a6, a7, ai, aj, a8, cL, a9, ba, p int32
	var bb, bc, cM, cN, bd, ak, cO, cP, be, bf, al, bg, am, bh, bi, H int64
	var bj, bk, bl, cQ, cR, cS, bm, an, cT, cU, bn, bo, ao, bp, ap, bq int64
	var br, I, bs, bt, bu, cV, cW, cX, bv, aq, cY, cZ, bw, bx, ar, by int64
	var as, bz, bA, J, bB, bC, bD, c0, c1, c2, bE, at, c3, c4, bF, bG int64
	var au, bH, av, bI, bJ, K, bK, bL, bM, c5, aw, q int64
	var c6, c7 float64
	_, _, _, _, _, _, _, _, _, _, _, _ = bQ, bV, bY, b4, b9, cc, cf, ck, cn, ct, cy, cB
	bN = m.G0
	r = bN - 16
	m.G0 = r
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	c6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	c7 = *(*float64)(unsafe.Add(a, uint32(l1)))
	s = base.I32_trunc_sat_f64_u(c7)
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = s
	t = base.I32_trunc_sat_f64_u(c6)
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = t
	b = *(*int32)(unsafe.Add(a, _consts[5]))
	L = b + t
	e = *(*int32)(unsafe.Add(a, uint32(L)))
	N = b + s
	c = *(*int32)(unsafe.Add(a, uint32(N)))
	j = e + c
	if bc != 195 {
		goto e
	}
	if bb != 195 {
		goto e
	}
	ax = j + 4
	if uint32(ax) < 8193 {
		goto n
	}
	ay = 195
	bO = m.G0
	f = bO - 32
	m.G0 = f
	k = ax
f:
	bP = *(*int32)(unsafe.Add(a, _consts[20]))
	if bP != 0 {
		goto o
	}
	Fn2566(m)
	a = m.M
	goto f
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(p)
	m.G0 = r + 16
	return
e:
	aI = j << 1
	aJ = aI + 4
	if uint32(aJ) < 8193 {
		goto p
	}
	aK = 67
	cd = m.G0
	h = cd - 32
	m.G0 = h
	n = aJ
g:
	ce = *(*int32)(unsafe.Add(a, _consts[20]))
	if ce != 0 {
		goto q
	}
	Fn2566(m)
	a = m.M
	goto g
c:
	aG = b + x
	*(*int32)(unsafe.Add(a, uint32(aG))) = j
	aH = aG + 4
	if c == 0 {
		goto r
	}
	base.MemoryCopy(m, aH, N+4, c)
r:
	if e == 0 {
		goto s
	}
	base.MemoryCopy(m, aH+c, L+4, e)
s:
	q = 195
	p = x
	goto a
n:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+11)>>3))+uint32(_consts[87]))))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(aB<<1)+uint32(_consts[1]))))
	Q = aB * 12
	v = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[2])))
	bZ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[3])))
	if uint32(bZ) <= uint32(v) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[2]))) = v + aC
	b0 = *(*int32)(unsafe.Add(a, _consts[4]))
	b1 = 195
	*(*uint8)(unsafe.Add(a, uint32(b0+int32(uint32(v)>>4)))) = uint8(b1)
	x = v
	goto c
u:
	x = aA
	goto c
v:
	bV = 0
	bW = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = bW
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	cQ = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(cQ) >> 20)
	bX = *(*int32)(unsafe.Add(a, _consts[90]))
	bY = Fn2536(m, bX, 33561962, f)
	a = m.M
	Fn1494(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = f + 32
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[2]))) = u + az
	bU = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(bU+int32(uint32(u)>>4)))) = uint8(ay)
	aA = u
	goto h
o:
	bQ = 0
	cM = *(*int64)(unsafe.Add(a, _consts[91]))
	cN = *(*int64)(unsafe.Add(a, _consts[92]))
	bd = cM + cN
	ak = int64(*(*uint32)(unsafe.Add(a, _consts[93])))
	cO = *(*int64)(unsafe.Add(a, _consts[94]))
	if cO < 51 {
		am = ak
		goto x
	}
	cP = *(*int64)(unsafe.Add(a, _consts[95]))
	be = cP << 1
	bf = 134217728
	if be < bf {
		goto y
	}
	al = bf
z:
	if ak < al {
		goto A
	}
	bg = ak
B:
	am = bg
x:
	bh = 134217728
	bi = int64(*(*uint32)(unsafe.Add(a, _consts[88])))
	if uint64(bi) < uint64(bh) {
		goto C
	}
	H = 0
D:
	bj = 1048576
	if uint64(bj) < uint64(H) {
		goto E
	}
	bk = bj
F:
	if uint64(H) < uint64(am) {
		goto G
	}
	bl = am
H:
	if bd < bl {
		goto I
	}
	*(*int64)(unsafe.Add(a, _consts[91])) = 0
	Fn2585(m, bd)
	a = m.M
I:
	if uint32(k) < 8193 {
		goto J
	}
	bR = Fn2586(m, k, ay)
	a = m.M
	aA = bR
	goto h
y:
	al = be
	goto z
A:
	bg = al
	goto B
C:
	H = int64(uint64(bh-bi) >> 2)
	goto D
E:
	bk = H
	goto F
G:
	bl = bk
	goto H
J:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k+7)>>3))+uint32(_consts[87]))))
	bS = Fn2584(m, O)
	a = m.M
	if bS == 0 {
		goto v
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(O<<1)+uint32(_consts[1]))))
	P = O * 12
	u = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[2])))
	bT = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[3])))
	if uint32(bT) <= uint32(u) {
		k = az
		goto f
	}
	goto w
t:
	aD = 195
	b2 = m.G0
	g = b2 - 32
	m.G0 = g
	l = aC
i:
	b3 = *(*int32)(unsafe.Add(a, _consts[20]))
	if b3 != 0 {
		goto K
	}
	Fn2566(m)
	a = m.M
	goto i
L:
	x = aF
	goto c
M:
	b9 = 0
	ca = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = ca
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	cV = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(cV) >> 20)
	cb = *(*int32)(unsafe.Add(a, _consts[90]))
	cc = Fn2536(m, cb, 33561962, g)
	a = m.M
	Fn1494(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = g + 32
	goto L
N:
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[2]))) = w + aE
	b8 = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(b8+int32(uint32(w)>>4)))) = uint8(aD)
	aF = w
	goto j
K:
	b4 = 0
	cR = *(*int64)(unsafe.Add(a, _consts[91]))
	cS = *(*int64)(unsafe.Add(a, _consts[92]))
	bm = cR + cS
	an = int64(*(*uint32)(unsafe.Add(a, _consts[93])))
	cT = *(*int64)(unsafe.Add(a, _consts[94]))
	if cT < 51 {
		ap = an
		goto O
	}
	cU = *(*int64)(unsafe.Add(a, _consts[95]))
	bn = cU << 1
	bo = 134217728
	if bn < bo {
		goto P
	}
	ao = bo
Q:
	if an < ao {
		goto R
	}
	bp = an
S:
	ap = bp
O:
	bq = 134217728
	br = int64(*(*uint32)(unsafe.Add(a, _consts[88])))
	if uint64(br) < uint64(bq) {
		goto T
	}
	I = 0
U:
	bs = 1048576
	if uint64(bs) < uint64(I) {
		goto V
	}
	bt = bs
W:
	if uint64(I) < uint64(ap) {
		goto X
	}
	bu = ap
Y:
	if bm < bu {
		goto Z
	}
	*(*int64)(unsafe.Add(a, _consts[91])) = 0
	Fn2585(m, bm)
	a = m.M
Z:
	if uint32(l) < 8193 {
		goto aa
	}
	b5 = Fn2586(m, l, aD)
	a = m.M
	aF = b5
	goto j
P:
	ao = bn
	goto Q
R:
	bp = ao
	goto S
T:
	I = int64(uint64(bq-br) >> 2)
	goto U
V:
	bt = I
	goto W
X:
	bu = bt
	goto Y
aa:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l+7)>>3))+uint32(_consts[87]))))
	b6 = Fn2584(m, R)
	a = m.M
	if b6 == 0 {
		goto M
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[1]))))
	S = R * 12
	w = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[2])))
	b7 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[3])))
	if uint32(b7) <= uint32(w) {
		l = aE
		goto i
	}
	goto N
d:
	aS = b + d
	*(*int32)(unsafe.Add(a, uint32(aS))) = j
	aT = aS + 4
	if bc != 195 {
		goto ab
	}
	if c == 0 {
		goto b
	}
	aU = c & 3
	if uint32(c) < 4 {
		ab = 0
		goto ac
	}
	Y = d
	aV = 0
	Z = s
ad:
	B = b + Y
	C = 4
	D = b + Z
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(D+C))))
	*(*uint16)(unsafe.Add(a, uint32(B+C))) = uint16(cC)
	aW = 6
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(D+5))))
	*(*uint16)(unsafe.Add(a, uint32(B+aW))) = uint16(cD)
	aX = 8
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(D+aW))))
	*(*uint16)(unsafe.Add(a, uint32(B+aX))) = uint16(cE)
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(D+7))))
	*(*uint16)(unsafe.Add(a, uint32(B+10))) = uint16(cF)
	aa = aV + C
	if c&-4 != aa {
		Y = Y + aX
		aV = aa
		Z = Z + C
		goto ad
	}
	if aU == 0 {
		goto b
	}
	ab = aa
ac:
	aY = 4
	ac = ab + s + b + aY
	ad = d + ab<<1 + b + aY
	aZ = aU
ae:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	*(*uint16)(unsafe.Add(a, uint32(ad))) = uint16(cG)
	a0 = aZ + -1
	if a0 != 0 {
		ac = ac + 1
		ad = ad + 2
		aZ = a0
		goto ae
	}
b:
	if bb != 195 {
		goto af
	}
	aw = 67
	if e == 0 {
		q = aw
		p = d
		goto a
	}
	a2 = e & 3
	if uint32(e) < 4 {
		ah = 0
		goto ag
	}
	ae = d + c<<1
	a3 = 0
	af = t
ah:
	E = b + ae
	F = 4
	G = b + af
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(G+F))))
	*(*uint16)(unsafe.Add(a, uint32(E+F))) = uint16(cH)
	a4 = 6
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(G+5))))
	*(*uint16)(unsafe.Add(a, uint32(E+a4))) = uint16(cI)
	a5 = 8
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(G+a4))))
	*(*uint16)(unsafe.Add(a, uint32(E+a5))) = uint16(cJ)
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(G+7))))
	*(*uint16)(unsafe.Add(a, uint32(E+10))) = uint16(cK)
	ag = a3 + F
	if e&-4 != ag {
		ae = ae + a5
		a3 = ag
		af = af + F
		goto ah
	}
	if a2 == 0 {
		q = aw
		p = d
		goto a
	}
	ah = ag
ag:
	a6 = 1
	a7 = 4
	ai = d + ah<<(uint(a6)%32) + c<<(uint(a6)%32) + b + a7
	aj = ah + t + b + a7
	a8 = a2
ai:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	*(*uint16)(unsafe.Add(a, uint32(ai))) = uint16(cL)
	a9 = a8 + -1
	if a9 != 0 {
		ai = ai + 2
		aj = aj + 1
		a8 = a9
		goto ai
	}
	q = aw
	p = d
	goto a
p:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aI+11)>>3))+uint32(_consts[87]))))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(aN<<1)+uint32(_consts[1]))))
	V = aN * 12
	z = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[2])))
	co = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[3])))
	if uint32(co) <= uint32(z) {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[2]))) = z + aO
	cp = *(*int32)(unsafe.Add(a, _consts[4]))
	cq = 67
	*(*uint8)(unsafe.Add(a, uint32(cp+int32(uint32(z)>>4)))) = uint8(cq)
	d = z
	goto d
ak:
	d = aM
	goto d
al:
	ck = 0
	cl = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = cl
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	c0 = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(c0) >> 20)
	cm = *(*int32)(unsafe.Add(a, _consts[90]))
	cn = Fn2536(m, cm, 33561962, h)
	a = m.M
	Fn1494(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.G0 = h + 32
	goto ak
am:
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[2]))) = y + aL
	cj = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(cj+int32(uint32(y)>>4)))) = uint8(aK)
	aM = y
	goto k
q:
	cf = 0
	cW = *(*int64)(unsafe.Add(a, _consts[91]))
	cX = *(*int64)(unsafe.Add(a, _consts[92]))
	bv = cW + cX
	aq = int64(*(*uint32)(unsafe.Add(a, _consts[93])))
	cY = *(*int64)(unsafe.Add(a, _consts[94]))
	if cY < 51 {
		as = aq
		goto an
	}
	cZ = *(*int64)(unsafe.Add(a, _consts[95]))
	bw = cZ << 1
	bx = 134217728
	if bw < bx {
		goto ao
	}
	ar = bx
ap:
	if aq < ar {
		goto aq
	}
	by = aq
ar:
	as = by
an:
	bz = 134217728
	bA = int64(*(*uint32)(unsafe.Add(a, _consts[88])))
	if uint64(bA) < uint64(bz) {
		goto as
	}
	J = 0
at:
	bB = 1048576
	if uint64(bB) < uint64(J) {
		goto au
	}
	bC = bB
av:
	if uint64(J) < uint64(as) {
		goto aw
	}
	bD = as
ax:
	if bv < bD {
		goto ay
	}
	*(*int64)(unsafe.Add(a, _consts[91])) = 0
	Fn2585(m, bv)
	a = m.M
ay:
	if uint32(n) < 8193 {
		goto az
	}
	cg = Fn2586(m, n, aK)
	a = m.M
	aM = cg
	goto k
ao:
	ar = bw
	goto ap
aq:
	by = ar
	goto ar
as:
	J = int64(uint64(bz-bA) >> 2)
	goto at
au:
	bC = J
	goto av
aw:
	bD = bC
	goto ax
az:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n+7)>>3))+uint32(_consts[87]))))
	ch = Fn2584(m, T)
	a = m.M
	if ch == 0 {
		goto al
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(T<<1)+uint32(_consts[1]))))
	U = T * 12
	y = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[2])))
	ci = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[3])))
	if uint32(ci) <= uint32(y) {
		n = aL
		goto g
	}
	goto am
aj:
	aP = 67
	cr = m.G0
	i = cr - 32
	m.G0 = i
	o = aO
l:
	cs = *(*int32)(unsafe.Add(a, _consts[20]))
	if cs != 0 {
		goto aA
	}
	Fn2566(m)
	a = m.M
	goto l
aB:
	d = aR
	goto d
aC:
	cy = 0
	cz = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, uint32(i+16))) = cz
	*(*int32)(unsafe.Add(a, uint32(i))) = o
	c5 = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = int64(uint64(c5) >> 20)
	cA = *(*int32)(unsafe.Add(a, _consts[90]))
	cB = Fn2536(m, cA, 33561962, i)
	a = m.M
	Fn1494(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.G0 = i + 32
	goto aB
aD:
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[2]))) = A + aQ
	cx = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(cx+int32(uint32(A)>>4)))) = uint8(aP)
	aR = A
	goto m
aA:
	ct = 0
	c1 = *(*int64)(unsafe.Add(a, _consts[91]))
	c2 = *(*int64)(unsafe.Add(a, _consts[92]))
	bE = c1 + c2
	at = int64(*(*uint32)(unsafe.Add(a, _consts[93])))
	c3 = *(*int64)(unsafe.Add(a, _consts[94]))
	if c3 < 51 {
		av = at
		goto aE
	}
	c4 = *(*int64)(unsafe.Add(a, _consts[95]))
	bF = c4 << 1
	bG = 134217728
	if bF < bG {
		goto aF
	}
	au = bG
aG:
	if at < au {
		goto aH
	}
	bH = at
aI:
	av = bH
aE:
	bI = 134217728
	bJ = int64(*(*uint32)(unsafe.Add(a, _consts[88])))
	if uint64(bJ) < uint64(bI) {
		goto aJ
	}
	K = 0
aK:
	bK = 1048576
	if uint64(bK) < uint64(K) {
		goto aL
	}
	bL = bK
aM:
	if uint64(K) < uint64(av) {
		goto aN
	}
	bM = av
aO:
	if bE < bM {
		goto aP
	}
	*(*int64)(unsafe.Add(a, _consts[91])) = 0
	Fn2585(m, bE)
	a = m.M
aP:
	if uint32(o) < 8193 {
		goto aQ
	}
	cu = Fn2586(m, o, aP)
	a = m.M
	aR = cu
	goto m
aF:
	au = bF
	goto aG
aH:
	bH = au
	goto aI
aJ:
	K = int64(uint64(bI-bJ) >> 2)
	goto aK
aL:
	bL = K
	goto aM
aN:
	bM = bL
	goto aO
aQ:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[87]))))
	cv = Fn2584(m, W)
	a = m.M
	if cv == 0 {
		goto aC
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(W<<1)+uint32(_consts[1]))))
	X = W * 12
	A = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[2])))
	cw = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[3])))
	if uint32(cw) <= uint32(A) {
		o = aQ
		goto l
	}
	goto aD
ab:
	a1 = c << 1
	if a1 == 0 {
		goto b
	}
	base.MemoryCopy(m, aT, N+4, a1)
	goto b
af:
	ba = e << 1
	if ba == 0 {
		goto aR
	}
	base.MemoryCopy(m, aT+c<<1, L+4, ba)
aR:
	q = 67
	p = d
	goto a
}
func Fn1321(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var y, b, z, A, B, C, g, D, E, h, i, j, F, G, H, I int32
	var k, l, J, K, L, N, n, o, p, q, O, P, Q, R, S, T int64
	var U, V, W, X, r, s, t, Y, Z, aa, ab, ac, ad, ae, af, ag int64
	var ah, ai int64
	var aj, ak, d, f, u, v, e, w, x, c, al, am float64
	y = m.G0
	b = y - 336
	m.G0 = b
	k = 4643774165772402688
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = k
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l
	Fn1248(m, b+304, b+192, b+176)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if A != 1 {
		goto f
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+304))
	d = aj
g:
	f = float64(0)
	if base.F64_gt(d, f)|base.F64_lt(d, f) != 1 {
		c = f
		goto b
	}
	if base.F64_eq(base.F64_abs(d), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		e = d
		goto h
	}
	u = float64(0)
	v = base.F64_trunc(d)
	if base.F64_eq(v, u) != 0 {
		c = u
		goto b
	}
	e = v
h:
	w = float64(0)
	if base.F64_le(e, w) != 0 {
		c = w
		goto b
	}
	x = float64(9.007199254740991e+15)
	if base.F64_gt(e, x) != 0 {
		c = x
		goto b
	}
	c = e
b:
	if l4&33 == 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
	C = 0
	g = *(*int32)(unsafe.Add(a, _consts[5]))
	al = *(*float64)(unsafe.Add(a, uint32(l2)))
	D = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(al))))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = c
	if base.F64_gt(c, base.F64_convert_i32_s(D)) == C {
		goto j
	}
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = n
	o = 4643774165772402688
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = o
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = p
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = q
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	Fn1253(m, b+320, b+64, b+48, b+32)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	switch l3 + -1 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
c:
	m.G0 = b + 336
	return
a:
	return
f:
	L = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = N
	Fn1113(m, b+320, b+160)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+320))
	d = ak
	goto g
d:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ai
	goto c
i:
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	Fn1138(m, b+240, b+16, b, l3, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ag
	goto d
j:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto e
	}
	j = base.I32_trunc_sat_f64_s(c)
m:
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = T
	Fn1138(m, b+240, b+144, b+128, l3, j)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = X
	r = 4643774165772402688
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = s
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	am = *(*float64)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(am))+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_s(G)
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	aa = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	Fn1253(m, b+240, b+112, b+96, b+80)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto d
l:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4616189618054758400
	goto c
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
e:
	if base.F64_lt(c, float64(0)) != 0 {
		goto n
	}
	h = 2147483647
o:
	if base.F64_ne(c, c) != 0 {
		goto p
	}
	i = h
q:
	j = i
	goto m
n:
	h = -2147483648
	goto o
p:
	i = 0
	goto q
}
func Fn1354(m *base.Module) int32 {
	b := m.M
	var H, a, j, I, k, l, n, h, d, J, K, L, c, i, o, p int32
	var q, N, O, P, Q, R, S, T, U, V, r int32
	var s, t, u, v, w, W, x, y, z, e, A, X, Y, B, f, C int64
	var Z, aa, D, g, E, ab, ac, F, G, ad, ae, af, ag int64
	_ = S
	H = m.G0
	a = H - 464
	m.G0 = a
	j = *(*int32)(unsafe.Add(b, _consts[104]))
	if j != 0 {
		r = j
		goto b
	}
	I = *(*int32)(unsafe.Add(b, _consts[5]))
	k = int32(*(*uint8)(unsafe.Add(b, _consts[105])))
	l = 7
	n = int32(*(*uint16)(unsafe.Add(b, uint32(k<<1)+uint32(_consts[1]))))
	h = k * 12
	d = *(*int32)(unsafe.Add(b, uint32(h)+uint32(_consts[2])))
	J = *(*int32)(unsafe.Add(b, uint32(h)+uint32(_consts[3])))
	if uint32(J) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(h)+uint32(_consts[2]))) = d + n
	K = *(*int32)(unsafe.Add(b, _consts[4]))
	*(*uint8)(unsafe.Add(b, uint32(K+int32(uint32(d)>>4)))) = uint8(l)
	c = d
d:
	i = I + c
	*(*int32)(unsafe.Add(b, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(i))) = 281474977103872
	o = c + 16
	p = 2147483647
	if uint32(o) < uint32(p) {
		goto e
	}
	q = p
f:
	*(*int32)(unsafe.Add(b, uint32(i)+12)) = q
	*(*int32)(unsafe.Add(b, _consts[104])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+448)) = base.F64_convert_i32_u(c)
	s = 4657548847445180416
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = s
	t = 4678229561652019200
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = t
	u = 7
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = u
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = v
	w = 6
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = w
	W = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = t
	Fn1353(m, a+400, a+240, a+224, a+208, 10)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	x = 4676205360745283584
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = x
	y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = y
	z = 4678227362628763648
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = z
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = e
	A = 4678228462140391424
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = e
	X = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = Y
	Fn1566(m, a+400, a+192, a+176, a+160, a+144, 3)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	B = 4644337115725824000
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = B
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = f
	C = 4674608869861752832
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = f
	Z = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aa
	Fn1353(m, a+400, a+128, a+112, a+96, 10)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	D = 4644759328190889984
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = D
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = g
	E = 0
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = g
	ab = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ac
	Fn1353(m, a+400, a+80, a+64, a+48, 10)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = 4625196817309499392
	R = *(*int32)(unsafe.Add(b, _consts[106]))
	if R != 0 {
		goto g
	}
	S = Fn1352(m)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
g:
	F = 6
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = F
	G = 4678153695349702656
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = G
	ad = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ag
	*(*int64)(unsafe.Add(b, uint32(a))) = G
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = F
	Fn1353(m, a+400, a+32, a+16, a, 10)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(b, _consts[104]))
	r = V
b:
	m.G0 = a + 464
	return r
c:
	L = Fn2564(m, n, l)
	b = m.M
	c = L
	goto d
e:
	q = o
	goto f
a:
	return 0
}
func Fn1393(m *base.Module) int32 {
	a := m.M
	var F, b, g, G, h, i, j, e, d, H, I, J, c, f, k, l int32
	var n, K, L, N, O, P, Q, R, S, T, U, o int32
	var p, q, r, s, t, V, u, v, w, x, W, X, y, z, A, Y int64
	var Z, aa, ab, ac, B, C, ad, ae, af, ag, D, E, ah, ai, aj, ak int64
	F = m.G0
	b = F - 464
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[107]))
	if g != 0 {
		o = g
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[5]))
	h = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	i = 7
	j = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[1]))))
	e = h * 12
	d = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[2])))
	H = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[3])))
	if uint32(H) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[2]))) = d + j
	I = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(I+int32(uint32(d)>>4)))) = uint8(i)
	c = d
d:
	f = G + c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 281474977038336
	k = c + 16
	l = 2147483647
	if uint32(k) < uint32(l) {
		goto e
	}
	n = l
f:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = n
	*(*int32)(unsafe.Add(a, _consts[107])) = c
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(c)
	p = 4676259236815044608
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = p
	q = 4678942045186818048
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = q
	r = 7
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = s
	t = 6
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	V = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = q
	Fn1353(m, b+448, b+240, b+224, b+208, 10)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	u = 4657548847445180416
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = u
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = v
	w = 4678943144698445824
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = w
	x = 6
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = x
	W = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = X
	Fn1353(m, b+448, b+192, b+176, b+160, 10)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = 4625196817309499392
	N = *(*int32)(unsafe.Add(a, _consts[108]))
	if N != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[108])) = 1
	y = 4678173486559002624
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = y
	z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = z
	Fn1256(m, b+448, b+144)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = 4644477853214179328
	P = Fn1393(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(P)
	A = 7
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	Y = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ac
	Fn1563(m, b+384, b+128, b+112, b+96, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
g:
	B = 6
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = B
	C = 4678173486559002624
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = C
	ad = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	Fn1353(m, b+448, b+80, b+64, b+48, 10)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	D = 4674646253257097216
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = D
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = E
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	ah = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ai
	aj = *(*int64)(unsafe.Add(a, _consts[109]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, _consts[110]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	Fn1353(m, b+448, b+32, b+16, b, 2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, _consts[107]))
	o = U
b:
	m.G0 = b + 464
	return o
c:
	J = Fn2564(m, j, i)
	a = m.M
	c = J
	goto d
e:
	n = k
	goto f
a:
	return 0
}
func Fn1462(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, u, v, X, Y, w, x, Z, aa, ab, ac, ad, ae, af, ag, ah int64
	var ai, aj, ak, al, am, an, ao, f, y, z, g, A, B, C, D, e int64
	var E, F, G, H, ap, aq, I, J, ar, as, K, at, au int64
	var av, b, aw, ax, ay, az, aA, aB, L, N, O, P, p, l, aC, aD int32
	var aE, q, h, Q, aF, aG, n, i, aH, r, R, S, s, T, j, aI int32
	var c, aJ, o, aK, U, V, t, aL, aM, aN, W, aO, aP, aQ, k int32
	var aR, aS, aT float64
	d = 0
	av = m.G0
	b = av - 288
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aw != 32 {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ax == 6 {
		goto j
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l2))) = u
j:
	ay = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ay == 6 {
		goto k
	}
	v = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l3))) = v
k:
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Y
	Fn1233(m, b+272, b+160)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if aA != 6 {
		goto d
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+272))
	if base.I32_trunc_sat_f64_u(aR) != 57680 {
		goto d
	}
	aB = 0
	L = *(*int32)(unsafe.Add(a, _consts[5]))
	N = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	O = 32
	P = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1)+uint32(_consts[1]))))
	p = N * 12
	l = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[2])))
	aC = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[3])))
	if uint32(aC) <= uint32(l) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[2]))) = l + P
	aD = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(aD+int32(uint32(l)>>4)))) = uint8(O)
	q = l
m:
	h = L + q
	w = 0
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = w
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+34)) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(h)+32)) = uint8(Q)
	x = -2251799813685248
	*(*int64)(unsafe.Add(a, uint32(h))) = x
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(q)
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 32
	n = aB
	i = L
n:
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ae
	aH = 0
	r = Fn1231(m, b+128, b+112, aH)
	a = m.M
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ai
	R = 96
	S = 1
	s = Fn1231(m, b+R, b+80, S)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(i+r)+33)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(i+s)+33)) = uint8(n)
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ak
	T = b + 208
	j = b + 64
	aI = m.G0
	c = aI - R
	m.G0 = c
	aJ = *(*int32)(unsafe.Add(a, _consts[5]))
	aS = *(*float64)(unsafe.Add(a, uint32(j)))
	o = aJ + base.I32_trunc_sat_f64_u(aS)
	*(*uint8)(unsafe.Add(a, uint32(o)+34)) = uint8(S)
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(o)+32)))
	switch aK {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
	g = *(*int64)(unsafe.Add(a, uint32(o)))
	if 18444492273895866367 < uint64(g) {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = g
e:
	A = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = A
	B = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = B
	*(*int64)(unsafe.Add(a, uint32(c))) = B
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = A
	Fn1230(m, c+64, s, c)
	a = m.M
f:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(T))) = C
	m.G0 = c + 96
	if n == 0 {
		k = b + 256
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+264))
	switch V + -67 {
	case 0:
		goto g
	case 1, 2, 3, 4:
		goto r
	case 5:
		goto s
	default:
	}
	if V == 195 {
		goto g
	}
r:
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = H
	ap = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aq
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = I
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	Fn1248(m, b+240, b+16, b)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	k = b + 240
c:
	at = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	m.G0 = b + 288
	return
g:
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = J
	ar = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	Fn1070(m, b+240, b+48, b+32)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	k = b + 240
	goto c
i:
	Fn2562(m, 42, 31576)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aa
	Fn1229(m, b+256, b+144)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, _consts[5]))
	n = 1
	i = aG
	goto n
l:
	aE = Fn2564(m, P, O)
	a = m.M
	q = aE
	goto m
p:
	f = *(*int64)(unsafe.Add(a, uint32(o)))
	if 18444492273895866367 < uint64(f) {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = f
h:
	y = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = y
	z = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = y
	Fn1230(m, c+64, r, c+48)
	a = m.M
	goto f
o:
	al = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = al
	am = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = am
	U = c + 80
	Fn1454(m, U, c+32, r)
	a = m.M
	an = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ao
	Fn1629(m, U, c+16, s)
	a = m.M
	goto f
t:
	if f&4398046511104 != 0 {
		Fn2543(m, c+64, f)
		a = m.M
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto h
q:
	if g&4398046511104 != 0 {
		Fn2543(m, c+64, g)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto e
s:
	aT = *(*float64)(unsafe.Add(a, uint32(b)+256))
	t = i + base.I32_trunc_sat_f64_u(aT)
	aL = *(*int32)(unsafe.Add(a, uint32(t)))
	if aL == 0 {
		goto u
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if aM != 0 {
		goto v
	}
u:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = D
b:
	F = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = F
	k = b + 240
	goto c
v:
	aN = *(*int32)(unsafe.Add(a, uint32(t)+4))
	e = *(*int64)(unsafe.Add(a, uint32(i+aN)))
	if e == 0 {
		E = 0
		*(*int64)(unsafe.Add(a, uint32(b)+216)) = E
		*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
		goto b
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(b)+216)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
		goto b
	}
	if e&4398046511104 != 0 {
		W = b + 208
		*(*int64)(unsafe.Add(a, uint32(W)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(W))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto b
}
func Fn1513(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, r, s, t, S, T, U, V, W, X, u, Y, Z, aa, ab, v int64
	var i, w, ac, ad, ae, d, x, j, af, ag, ah, y, ai, aj, ak, al int64
	var am, an, ao, ap, aq, z int64
	var ar, b, k, as, l, at, A, n, B, h, C, D, au, c, f, av int32
	var aw, E, F, G, o, ax, ay, az, aA, H, aB, aC, aD, aE, aF, aG int32
	var aH, aI, p, I, J, K, L, N, O, e, P, aJ, q, Q, R float64
	g = 0
	ar = m.G0
	b = ar - 272
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k&-129 == 67 {
		goto c
	}
	if k < 6 {
		goto c
	}
	aH = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(k == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aH) == 0) != 0 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if as != 6 {
		goto i
	}
	aI = *(*float64)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = r
	if l&-129 == 67 {
		goto d
	}
	if l < 6 {
		goto d
	}
	if base.B2i32(l == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aI) == 0) != 0 {
		goto d
	}
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = s
	t = 4661348759630774272
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = t
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = s
	Fn1266(m, b+256, b+144, b+128, 1083501751)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = X
	A = b + 224
	n = b + 112
	B = 96
	h = b + B
	C = 1
	D = 0
	u = 0
	au = m.G0
	c = au - B
	m.G0 = c
	f = Fn2633(m, D, 6)
	a = m.M
	Y = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = Z
	Fn2639(m, f, D, c+48)
	a = m.M
	aa = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ab
	Fn2639(m, f, C, c+32)
	a = m.M
	v = 2
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = v
	Fn2639(m, f, 2, c+16)
	a = m.M
	i = int64(*(*uint32)(unsafe.Add(a, uint32(h)+8)))
	p = *(*float64)(unsafe.Add(a, uint32(h)))
	av = *(*int32)(unsafe.Add(a, uint32(n)+8))
	switch av + -53 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	default:
		e = float64(0)
	}
e:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto h
	}
	E = base.I32_trunc_sat_f64_s(e)
m:
	if E&1 != 0 {
		goto n
	}
	P = base.F64_convert_i32_s(C)
o:
	*(*float64)(unsafe.Add(a, uint32(c)+80)) = P
	w = 1
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = w
	ac = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c))) = ac
	Fn2639(m, f, 3, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(A))) = base.F64_convert_i32_u(f)
	m.G0 = c + 96
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 72
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+224))
	F = base.I32_trunc_sat_f64_u(aJ)
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(F)
	G = *(*int32)(unsafe.Add(a, _consts[5]))
	o = G + F
	q = float64(0)
p:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ae
	Fn1072(m, b+192, b+80)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(ay) < 3 {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(az) <= 2 {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d = *(*int64)(unsafe.Add(a, uint32(G+aA)+16))
	if d == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(d) {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
g:
	j = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	af = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = af
	if 1 < uint64(j+-1) {
		goto r
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+176))
	R = float64(0)
	if base.F64_gt(Q, R)|base.F64_lt(Q, R) != 1 {
		goto b
	}
s:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	m.G0 = b + 272
	return
c:
	Fn2562(m, 42, 40960)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aq
	Fn1512(m, b+256, b+160)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Fn2562(m, 42, 41000)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn2562(m, 42, 41048)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
j:
	if base.I32_trunc_sat_f64_u(p) == 58944 {
		goto t
	}
	N = float64(0)
u:
	if i == 6 {
		goto v
	}
	O = float64(0)
w:
	e = O
	goto e
l:
	if base.I32_trunc_sat_f64_u(p) == 59048 {
		goto x
	}
	K = float64(0)
y:
	if i == 6 {
		goto z
	}
	L = float64(0)
A:
	e = L
	goto e
k:
	if base.I32_trunc_sat_f64_u(p) == 59032 {
		goto B
	}
	I = float64(0)
C:
	if i == 6 {
		goto D
	}
	J = float64(0)
E:
	e = J
	goto e
B:
	I = float64(1)
	goto C
D:
	J = I
	goto E
x:
	K = float64(1)
	goto y
z:
	L = K
	goto A
t:
	N = float64(1)
	goto u
v:
	O = N
	goto w
h:
	aw = Fn2551(m, e)
	a = m.M
	E = aw
	goto m
n:
	P = float64(4)
	goto o
f:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = x
	goto g
q:
	if d&4398046511104 != 0 {
		H = b + 256
		*(*int64)(unsafe.Add(a, uint32(H)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(H))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto g
b:
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = y
	ai = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = q
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	am = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ak
	Fn1514(m, b+256, b+48, b+32, b+16, b)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	q = base.F64_add(q, float64(1))
	goto p
r:
	if j == 0 {
		goto b
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ah
	aB = Fn2548(m, b+64)
	a = m.M
	if aB != 0 {
		goto s
	}
	goto b
	goto b
}
func Fn1569(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var am, b, F, c, d, an, ao, t, g, G, H, I, J, o, K, ap int32
	var aq, L, N, h, u, ar, O, as, P, Q, at, R, p, au, v, w int32
	var q, S, T, av, r, x, s, aw, U, i, V, W, ax, X, Y, ay int32
	var Z, y, az, aA, aa, z, ab, ac, j, ad, aB, aC, A, B, C, aD int32
	var ae, aE, e, aF, af, ag, D, aG, E, aH, aI, aJ int32
	var ah, k, ai, aK, aL, aM, aN, aj, ak, aO, aP, aQ, aR, aS, aT, aU int64
	var aV, aW int64
	var al, l, aX, n, f, aY, aZ float64
	am = m.G0
	b = am - 176
	m.G0 = b
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if base.I32_wrap_i64(ah) != 7 {
		goto a
	}
	al = *(*float64)(unsafe.Add(a, uint32(l1)))
	F = base.I32_trunc_sat_f64_u(al)
	if F == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[5]))
	d = c + F
	an = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if an != 0 {
		goto a
	}
	l = *(*float64)(unsafe.Add(a, uint32(l2)))
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ah
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = al
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	t = ao * 20
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	G = t + g
	if base.I32_wrap_i64(k) != 5 {
		goto h
	}
	if t < 1 {
		goto a
	}
	H = base.I32_trunc_sat_f64_u(l)
	I = 2147483647
	if uint32(H) < uint32(I) {
		goto i
	}
	J = I
j:
	o = g
k:
	K = c + o
	ap = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if ap != J {
		goto l
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(K+18))))
	if aq&255 == 5 {
		e = o
		goto b
	}
l:
	L = o + 20
	if L < G {
		o = L
		goto k
	}
a:
	if l4 == 0 {
		goto m
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aS
	Fn2673(m, l0, b+32, base.I32_trunc_sat_f64_u(aZ), l4)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto n
	}
c:
	m.G0 = b + 176
	return
b:
	if e == 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = base.F64_add(base.F64_div(base.F64_convert_i32_s(e-aF), float64(20)), float64(1))
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto d
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto d
	}
	D = base.I32_trunc_sat_f64_s(f)
o:
	if D == 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	E = c + aG + D*20
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(E+-4))))
	if aH&1 != 0 {
		goto a
	}
	aY = *(*float64)(unsafe.Add(a, uint32(E+-12)))
	aQ = int64(*(*uint8)(unsafe.Add(a, uint32(E+-3))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aQ
	*(*float64)(unsafe.Add(a, uint32(l0))) = aY
	goto c
h:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if N&8 != 0 {
		goto p
	}
	if t < 1 {
		goto a
	}
	h = g
q:
	u = c + h
	ar = *(*int32)(unsafe.Add(a, uint32(u)))
	if ar != l3 {
		goto r
	}
	O = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if O == base.I32_trunc_sat_f64_u(l) {
		e = h
		goto b
	}
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(u+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_s(O)
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ai
	aK = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aL
	as = Fn2655(m, b+64, b+48)
	a = m.M
	if as != 0 {
		e = h
		goto b
	}
r:
	P = h + 20
	if P < G {
		h = P
		goto q
	}
	goto a
i:
	J = H
	goto j
p:
	if N&32 == 0 {
		goto s
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aN
	Q = b + 160
	at = 0
	R = *(*int32)(unsafe.Add(a, _consts[5]))
	aX = *(*float64)(unsafe.Add(a, uint32(b+112)))
	p = R + base.I32_trunc_sat_f64_u(aX)
	au = *(*int32)(unsafe.Add(a, uint32(p)+12))
	v = R + au
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+19)))
	q = w & 31
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	T = int32(1) << (uint(w) % 32)
	if T < 16 {
		r = at
		goto e
	}
	if 15 < uint32(q) {
		goto t
	}
	n = base.F64_convert_i32_u(int32(5) << (uint(q) % 32))
u:
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto f
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto f
	}
	r = base.I32_trunc_sat_f64_s(n)
e:
	x = int32(int64(v) + int64(int32(20)<<(uint(w)%32)))
	if r == 0 {
		goto v
	}
	base.MemoryFill(m, x, int32(0), r)
v:
	if S < 1 {
		goto w
	}
	s = 0
x:
	aw = *(*int32)(unsafe.Add(a, uint32(v+s*20)))
	U = aw
y:
	i = U & int32(int64(int32(2)<<(uint(q)%32))+int64(int32(-1)))
	if T < 32769 {
		goto z
	}
	V = 2
	W = x + int32(uint32(i)>>(uint(V)%32))*20 + i<<(uint(V)%32)&12
	ax = *(*int32)(unsafe.Add(a, uint32(W)))
	if ax != 0 {
		goto g
	}
	X = s + 1
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	y = X
A:
	if y != S {
		s = y
		goto x
	}
w:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(Q))) = aj
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = aj
	az = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	aA = az & 223
	*(*uint8)(unsafe.Add(a, uint32(p)+4)) = uint8(aA)
s:
	aa = c + g
	z = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+19)))
	ab = int32(int64(aa) + int64(int32(20)<<(uint(z)%32)))
	ac = l3
B:
	j = ac & int32(int64(int32(2)<<(uint(z)%32))+int64(int32(-1)))
	if int32(1)<<(uint(z)%32) < 32769 {
		goto C
	}
	ad = 2
	aB = *(*int32)(unsafe.Add(a, uint32(ab+int32(uint32(j)>>(uint(ad)%32))*20+j<<(uint(ad)%32)&12)))
	A = aB
D:
	if A == 0 {
		goto a
	}
	B = g + -20 + A*20
	C = c + B
	aD = *(*int32)(unsafe.Add(a, uint32(C)))
	if aD != l3 {
		goto E
	}
	ae = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if ae == base.I32_trunc_sat_f64_u(l) {
		e = B
		goto b
	}
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(C)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_s(ae)
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ak
	aO = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aP
	aE = Fn2655(m, b+96, b+80)
	a = m.M
	if aE != 0 {
		e = B
		goto b
	}
E:
	ac = j + 1
	goto B
f:
	av = Fn2551(m, n)
	a = m.M
	r = av
	goto e
t:
	n = base.F64_convert_i32_s(int32(10) << (uint(q) % 32))
	goto u
F:
	Z = s + 1
	*(*uint16)(unsafe.Add(a, uint32(Y))) = uint16(Z)
	y = Z
	goto A
g:
	U = i + 1
	goto y
z:
	Y = x + i>>3*20 + i<<1&14
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if ay == 0 {
		goto F
	}
	goto g
C:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(ab+j>>3*20+j<<1&14))))
	A = aC
	goto D
d:
	if base.F64_lt(f, float64(0)) != 0 {
		goto G
	}
	af = 2147483647
H:
	if base.F64_ne(f, f) != 0 {
		goto I
	}
	ag = af
J:
	D = ag
	goto o
G:
	af = -2147483648
	goto H
I:
	ag = 0
	goto J
m:
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	Fn1266(m, l0, b+16, b, l3)
	a = m.M
	aJ = m.ExcPending
	if aJ == 0 {
		goto c
	}
n:
	return
}
func Fn2503(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, ab, b, y, q, f, r, z, ac, ad, ae, d, A, af, h, ag int32
	var B, ah, C, D, ai, aj, e, s, ak, E, i, al, F, am, G, H int32
	var an, ao, I, ap, aq, j, ar, as, J, t, u, k, K, at, au, L int32
	var av, N, O, l, g, c, P, aw, n, ax, Q, ay, R, S, az, aA int32
	var aB, aC, aD, aE, o, aF, T, aG, U, V, aH, aI, aJ, aK, aL, W int32
	var X, v, Y, Z, aM, w, aN, aO, aP, aQ, x int32
	var aR, aS float64
	var aT, aU, aV, aW, aX, aY, aa, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int64
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi int64
	_, _, _ = aq, as, at
	p = 0
	ab = m.G0
	b = ab - 64
	m.G0 = b
	y = -1
	q = p
	f = p
	r = p
	z = p
n:
	if y == 1 {
		l = q
		g = f
		c = r
		P = z
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 4294967293 < uint32(ac+-40) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	Fn2562(m, 42, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = b + 64
	return x
d:
	goto p
b:
	aL = int32(m.ExcTag)
	bi = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aL == 0 {
		goto q
	}
	m.ExcPending = 1
r:
	return 0
h:
	if P != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a4
	aw = *(*int32)(unsafe.Add(a, uint32(c)+136))
	switch aw {
	case 0:
		goto a
	default:
	case 2:
		goto t
	}
	Fn2565(m, 33561659)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ae = *(*int32)(unsafe.Add(a, _consts[5]))
	aR = *(*float64)(unsafe.Add(a, uint32(l0)))
	d = ae + base.I32_trunc_sat_f64_u(aR)
	if l2 != 2 {
		e = l2
		goto i
	}
	A = 2
	af = *(*int32)(unsafe.Add(a, uint32(d)+136))
	if af != A {
		e = A
		goto i
	}
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = aU
	h = *(*int32)(unsafe.Add(a, uint32(d)+116))
	if h == 0 {
		goto e
	}
	ag = 0
	B = *(*int32)(unsafe.Add(a, _consts[20]))
	if B == ag {
		goto e
	}
	if uint32(h) < uint32(B) {
		goto u
	}
	ah = *(*int32)(unsafe.Add(a, _consts[22]))
	C = int32(uint32(h) >> 5)
	D = ah + C&134217472 + C&224
	aV = *(*int64)(unsafe.Add(a, uint32(D)))
	aW = *(*int64)(unsafe.Add(a, uint32(D)+16))
	if aV&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(h)>>4)))%64))&(aW^-1) == 0 {
		goto e
	}
u:
	ai = *(*int32)(unsafe.Add(a, _consts[21]))
	aj = 1
	*(*uint8)(unsafe.Add(a, uint32(ai+int32(uint32(h)>>9)))) = uint8(aj)
e:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 38
	*(*int64)(unsafe.Add(a, uint32(l1))) = 0
	e = 1
i:
	s = *(*int32)(unsafe.Add(a, uint32(d)+136))
	if s != 1 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	Fn2562(m, 42, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	goto c
v:
	if e == 0 {
		goto w
	}
	if s == 2 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int64)(unsafe.Add(a, uint32(d)+136)) = 3
	if e != 2 {
		goto k
	}
	E = d + 48
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(E))) = aY
x:
	i = *(*int32)(unsafe.Add(a, uint32(d)+116))
	if i == 0 {
		goto f
	}
	al = 0
	F = *(*int32)(unsafe.Add(a, _consts[20]))
	if F == al {
		goto f
	}
	if uint32(i) < uint32(F) {
		goto y
	}
	am = *(*int32)(unsafe.Add(a, _consts[22]))
	G = int32(uint32(i) >> 5)
	H = am + G&134217472 + G&224
	aZ = *(*int64)(unsafe.Add(a, uint32(H)))
	a0 = *(*int64)(unsafe.Add(a, uint32(H)+16))
	if aZ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(i)>>4)))%64))&(a0^-1) == 0 {
		goto f
	}
y:
	an = *(*int32)(unsafe.Add(a, _consts[21]))
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(an+int32(uint32(i)>>9)))) = uint8(ao)
f:
	I = 1
	if e != I {
		x = I
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a2
	Fn2560(m, b+32)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	goto c
j:
	aq = 0
	j = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = j + 1
	ar = *(*int32)(unsafe.Add(a, _consts[15]))
	if j < ar {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	as = 0
	J = *(*int32)(unsafe.Add(a, _consts[14]))
	t = *(*int32)(unsafe.Add(a, _consts[15]))
	if J <= t {
		K = t
		goto z
	}
	u = t
A:
	if u != 0 {
		goto B
	}
	k = 8
C:
	if k < J {
		u = k
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = k
	K = k
z:
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[16]))
	L = Fn942(m, au, K*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[16])) = L
	if L != 0 {
		goto l
	}
	Fn1494(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = aa
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = aa
	goto x
w:
	if s != 3 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int64)(unsafe.Add(a, uint32(d)+136)) = 3
	goto k
l:
	av = *(*int32)(unsafe.Add(a, _consts[16]))
	N = av + j*164
	O = b + 48
	if O == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	l = e
	g = j
	c = d
	P = 0
	goto h
B:
	k = u << 1
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aC = 0
	*(*int32)(unsafe.Add(a, _consts[14])) = g
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	aD = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, _consts[111])) = aD
	a9 = *(*int64)(unsafe.Add(a, _consts[112]))
	ba = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, _consts[112])) = ba
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = a9
	bb = *(*int64)(unsafe.Add(a, _consts[113]))
	bc = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, _consts[113])) = bc
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = bb
	aE = *(*int32)(unsafe.Add(a, uint32(c)+156))
	*(*int32)(unsafe.Add(a, _consts[114])) = aE
	o = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if o == aC {
		goto g
	}
	aF = 0
	T = *(*int32)(unsafe.Add(a, _consts[20]))
	if T == aF {
		goto g
	}
	if uint32(o) < uint32(T) {
		goto E
	}
	aG = *(*int32)(unsafe.Add(a, _consts[22]))
	U = int32(uint32(o) >> 5)
	V = aG + U&134217472 + U&224
	bd = *(*int64)(unsafe.Add(a, uint32(V)))
	be = *(*int64)(unsafe.Add(a, uint32(V)+16))
	if bd&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(o)>>4)))%64))&(be^-1) == 0 {
		goto g
	}
E:
	aH = *(*int32)(unsafe.Add(a, _consts[21]))
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(aH+int32(uint32(o)>>9)))) = uint8(aI)
g:
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = 3
	bf = *(*int64)(unsafe.Add(a, _consts[18]))
	if bf != 38 {
		goto F
	}
	aJ = 0
	aS = *(*float64)(unsafe.Add(a, _consts[17]))
	if base.I32_trunc_sat_f64_u(aS) == aJ {
		x = 1
		goto d
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	bg = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bg
	bh = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bh
	Fn2560(m, b+16)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	goto c
G:
	*(*int32)(unsafe.Add(a, _consts[14])) = g
	x = aB
	goto d
a:
	aB = Fn2683(m, c)
	a = m.M
	goto G
t:
	*(*int64)(unsafe.Add(a, uint32(c)+148)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = base.B2i32(l == 1)
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = a6
	n = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if n == 0 {
		goto a
	}
	ax = 0
	Q = *(*int32)(unsafe.Add(a, _consts[20]))
	if Q == ax {
		goto a
	}
	if uint32(n) < uint32(Q) {
		goto H
	}
	ay = *(*int32)(unsafe.Add(a, _consts[22]))
	R = int32(uint32(n) >> 5)
	S = ay + R&134217472 + R&224
	a7 = *(*int64)(unsafe.Add(a, uint32(S)))
	a8 = *(*int64)(unsafe.Add(a, uint32(S)+16))
	if a7&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(n)>>4)))%64))&(a8^-1) == 0 {
		goto a
	}
H:
	az = *(*int32)(unsafe.Add(a, _consts[21]))
	aA = 1
	*(*uint8)(unsafe.Add(a, uint32(az+int32(uint32(n)>>9)))) = uint8(aA)
	goto a
q:
	W = int32(bi)
	m.G0 = b
	X = *(*int32)(unsafe.Add(a, uint32(W+4)))
	v = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = b + 48
	Z = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if Z == 0 {
		goto m
	}
	if Y == 0 {
		goto m
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)))
	if aM == Y {
		goto I
	}
	w = 0
J:
	if w != 0 {
		aN = *(*int32)(unsafe.Add(a, uint32(b)+60))
		aO = *(*int32)(unsafe.Add(a, uint32(b)+56))
		aP = *(*int32)(unsafe.Add(a, uint32(b)+52))
		y = w
		q = aO
		f = aP
		r = aN
		z = X
		goto n
	}
	Fn21(m, v, X)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	w = Z
	goto J
}
func Fn2577(m *base.Module, l0 float64, l1 int32) {
	a := m.M
	var O, P, c, b, n, bc, bd, be, Q, o, R, p, f, q, bf, S int32
	var bg, bh, bi, bj, bk, bl, T, bm, bn, r, U, V, s, W, bo, bp int32
	var bq, br, bs, t, X, Y, bt, Z, bu, bv, bw, bx, by, bz, bA, bB int32
	var bC, bD, bE, aa, ab, ac, g, bF, u, v, bG, bH, ad, w, ae, bI int32
	var bJ, bK, af, bL, bM, ag, bN, bO, bP, ah, ai, bQ, bR, aj, h, bS int32
	var x, y, bT, bU, ak, z, al, bV, bW, am, an, bX, A, bY, bZ, b0 int32
	var b1, b2, ao, b3, ap, b4, B, aq, ar, as, d, b5, at, b6, b7, C int32
	var b8, b9, ca, cb, cc, au, av, aw, i, cd, j, ax, ay, az, aA, aB int32
	var ce, cf, aC, aD, aE, aF, aG, aH, aI, aJ, aK, cg, ch, aL, D, aM int32
	var ci, aN, cj, ck, cl, aO, cm, cn, aP, co, cp, E, aQ, aR, F, aS int32
	var cq, cr, cs, ct, cu, G, aT, aU, aV, cv, cw, aW, k, cx, H, I int32
	var cy, cz, J, aX, aY int32
	var aZ float64
	var cA, e, cB, a0, cC, cD, cE, l, a1, cF, a2, a3, a4, K, L, a5 int64
	var a6, a7, a8, a9, N, ba, bb, cG, cH int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = bc, bq, bv, bD, bG, bO, bR, bT, b5, cg, cs, cw, cy
	O = 72
	if uint32(l1+-51) < 7 {
		goto o
	}
	P = l1
p:
	if l1 == 33 {
		goto q
	}
	c = P
r:
	if uint32(c) < 3 {
		goto a
	}
	if c != 4 {
		aZ = l0
		goto s
	}
	if base.F64_lt(l0, float64(2.251799813685248e+15)) != 0 {
		goto a
	}
	aZ = base.F64_add(l0, float64(-2.251799813685248e+15))
s:
	b = base.I32_trunc_sat_f64_s(aZ)
	if b == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[20]))
	if c&-129 != 67 {
		goto t
	}
	if uint32(b) < uint32(n) {
		goto a
	}
t:
	bc = base.B2i32(b < 1)
	if b < 1 {
		goto e
	}
	if uint32(b) < uint32(n) {
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, _consts[88]))
	if uint32(bd) <= uint32(b) {
		goto e
	}
	be = *(*int32)(unsafe.Add(a, _consts[22]))
	Q = int32(uint32(b) >> 8)
	o = Q & 8388576
	R = 3
	p = Q & 28
	f = be + o<<(uint(R)%32) + p<<(uint(R)%32)
	cA = *(*int64)(unsafe.Add(a, uint32(f)))
	q = int32(uint32(b) >> 4)
	e = int64(1) << (uint(base.I64_extend_i32_u(q)) % 64)
	if cA&e == 0 {
		goto e
	}
	bf = 0
	S = *(*int32)(unsafe.Add(a, _consts[115]))
	if S == bf {
		goto u
	}
	cB = *(*int64)(unsafe.Add(a, uint32(f)+16))
	if cB&e == 0 {
		goto a
	}
u:
	a0 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	if a0&e == 0 {
		goto v
	}
	bg = 0
	bh = *(*int32)(unsafe.Add(a, _consts[116]))
	if bh == bg {
		goto b
	}
	if c == 4 {
		goto b
	}
	if c == 67 {
		goto b
	}
	if c == 195 {
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, _consts[20]))
	if uint32(b) < uint32(bi) {
		goto w
	}
	bj = *(*int32)(unsafe.Add(a, _consts[117]))
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(bj+int32(uint32(b)>>3)&536870910))))
	Fn1007(m, bk)
	a = m.M
x:
	bt = *(*int32)(unsafe.Add(a, _consts[4]))
	Z = bt + q
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if bu != c&255 {
		goto y
	}
	bv = 0
	bw = *(*int32)(unsafe.Add(a, _consts[118]))
	bx = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, _consts[118])) = bw | bx
	return
z:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
o:
	P = O
	goto p
q:
	c = O
	goto r
e:
	if b < 1 {
		goto a
	}
	if uint32(n) <= uint32(b) {
		goto a
	}
	switch c + -4 {
	case 0, 1, 2, 5, 6, 7, 8, 24, 25, 26, 27, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 63, 191:
		goto f
	case 3:
		goto A
	default:
		goto a
	case 68:
		goto B
	}
v:
	if c != 7 {
		goto C
	}
	bI = Fn2594(m, b)
	a = m.M
	if bI == 0 {
		goto a
	}
C:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = a0 | e
	bJ = 0
	bK = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, _consts[118])) = bK | S
	af = *(*int32)(unsafe.Add(a, _consts[116]))
	if af == bJ {
		goto d
	}
	if c == 4 {
		goto d
	}
	if c == 67 {
		goto d
	}
	if c == 195 {
		goto d
	}
	bL = *(*int32)(unsafe.Add(a, _consts[20]))
	if uint32(b) < uint32(bL) {
		goto D
	}
	bM = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*uint16)(unsafe.Add(a, uint32(bM+int32(uint32(b)>>3)&536870910))) = uint16(af)
j:
	bO = 0
	bP = *(*int32)(unsafe.Add(a, _consts[22]))
	ah = 3
	ai = bP + o<<(uint(ah)%32) + p<<(uint(ah)%32)
	cD = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = cD | e
	bQ = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(bQ+q))) = uint8(c)
	switch c + -4 {
	case 0, 6, 9, 10, 30, 31, 63:
		goto a
	case 1, 2, 3, 4, 5, 7, 8, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62:
		goto E
	default:
	}
	if c == 195 {
		goto a
	}
E:
	bR = 0
	aj = *(*int32)(unsafe.Add(a, _consts[119]))
	h = *(*int32)(unsafe.Add(a, _consts[120]))
	bS = *(*int32)(unsafe.Add(a, _consts[121]))
	if h != bS {
		ak = aj
		z = h
		goto F
	}
	if h != 0 {
		goto G
	}
	x = 4096
H:
	y = Fn942(m, aj, x<<3)
	a = m.M
	if y == 0 {
		goto I
	}
	bT = 0
	*(*int32)(unsafe.Add(a, _consts[121])) = x
	*(*int32)(unsafe.Add(a, _consts[119])) = y
	bU = *(*int32)(unsafe.Add(a, _consts[120]))
	ak = y
	z = bU
F:
	*(*int32)(unsafe.Add(a, _consts[120])) = z + 1
	al = ak + z<<3
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(al))) = b
	return
b:
	goto x
w:
	if c == 6 {
		goto b
	}
	bl = 0
	T = *(*int32)(unsafe.Add(a, _consts[122]))
	if T == bl {
		goto b
	}
	bm = 0
	bn = *(*int32)(unsafe.Add(a, _consts[123]))
	r = 4
	U = bm
	V = T
	s = bn
J:
	W = s + r
	bo = *(*int32)(unsafe.Add(a, uint32(W+-4)))
	if bo != b {
		t = V
		X = s
		goto K
	}
	bp = *(*int32)(unsafe.Add(a, uint32(W)))
	Fn1007(m, bp)
	a = m.M
	bq = 0
	br = *(*int32)(unsafe.Add(a, _consts[122]))
	bs = *(*int32)(unsafe.Add(a, _consts[123]))
	t = br
	X = bs
K:
	Y = U + 2
	if uint32(Y) < uint32(t) {
		r = r + 8
		U = Y
		V = t
		s = X
		goto J
	}
	goto b
y:
	if c != 7 {
		goto L
	}
	by = Fn2594(m, b)
	a = m.M
	if by == 0 {
		goto a
	}
L:
	bz = 0
	bA = *(*int32)(unsafe.Add(a, _consts[118]))
	bB = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, _consts[118])) = bA | bB
	bC = Fn2608(m, b, c)
	a = m.M
	if bC == bz {
		goto a
	}
	bD = 0
	bE = *(*int32)(unsafe.Add(a, _consts[22]))
	aa = 3
	ab = bE + o<<(uint(aa)%32) + p<<(uint(aa)%32)
	cC = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = cC | e
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(c)
	ac = *(*int32)(unsafe.Add(a, _consts[119]))
	g = *(*int32)(unsafe.Add(a, _consts[120]))
	bF = *(*int32)(unsafe.Add(a, _consts[121]))
	if g != bF {
		ad = ac
		w = g
		goto M
	}
	if g != 0 {
		goto N
	}
	u = 4096
O:
	v = Fn942(m, ac, u<<3)
	a = m.M
	if v == 0 {
		goto P
	}
	bG = 0
	*(*int32)(unsafe.Add(a, _consts[121])) = u
	*(*int32)(unsafe.Add(a, _consts[119])) = v
	bH = *(*int32)(unsafe.Add(a, _consts[120]))
	ad = v
	w = bH
M:
	*(*int32)(unsafe.Add(a, _consts[120])) = w + 1
	ae = ad + w<<3
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ae))) = b
	return
P:
	Fn1494(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	u = g << 1
	goto O
Q:
	ag = 33776392
	Fn1008(m, ag, b)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, _consts[116]))
	Fn1008(m, ag, bN)
	a = m.M
	goto j
d:
	goto j
D:
	if c == 6 {
		goto d
	}
	goto Q
I:
	Fn1494(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	x = h << 1
	goto H
f:
	cd = 0
	j = *(*int32)(unsafe.Add(a, _consts[124]))
	if j == cd {
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, _consts[125]))
	ay = j + -1
	L = base.I64_extend_i32_u(b)<<8 | base.I64_extend_i32_u(c&255) | int64(-9223372036854775807-1)
	a5 = 33
	a6 = (int64(uint64(L)>>(uint(a5)%64)) ^ L) * -49064778989728563
	az = ay & base.I32_wrap_i64(int64(uint64(a6)>>(uint(a5)%64))^a6)
	a7 = *(*int64)(unsafe.Add(a, uint32(ax+az<<3)))
	if a7 == 0 {
		goto g
	}
	a8 = a7
	aA = az
R:
	if a8 != L {
		goto S
	}
	D = 0
T:
	aM = D ^ 1
	ci = 0
	aN = *(*int32)(unsafe.Add(a, _consts[116]))
	if aN == ci {
		goto c
	}
	if c == 4 {
		goto c
	}
	if c == 67 {
		goto c
	}
	if c == 195 {
		goto c
	}
	cj = *(*int32)(unsafe.Add(a, _consts[20]))
	if uint32(b) < uint32(cj) {
		goto U
	}
	ck = 0
	cl = *(*int32)(unsafe.Add(a, _consts[117]))
	aO = cl + int32(uint32(b)>>3)&536870910
	if aM == ck {
		goto V
	}
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(aO))))
	Fn1007(m, cm)
	a = m.M
h:
	if D == 0 {
		goto a
	}
	cw = 0
	aW = *(*int32)(unsafe.Add(a, _consts[119]))
	k = *(*int32)(unsafe.Add(a, _consts[120]))
	cx = *(*int32)(unsafe.Add(a, _consts[121]))
	if k != cx {
		J = k
		aX = aW
		goto W
	}
	if k != 0 {
		goto X
	}
	H = 4096
Y:
	I = Fn942(m, aW, H<<3)
	a = m.M
	if I == 0 {
		goto z
	}
	cy = 0
	*(*int32)(unsafe.Add(a, _consts[121])) = H
	*(*int32)(unsafe.Add(a, _consts[119])) = I
	cz = *(*int32)(unsafe.Add(a, _consts[120]))
	J = cz
	aX = I
W:
	*(*int32)(unsafe.Add(a, _consts[120])) = J + 1
	aY = aX + J<<3
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(aY))) = b
	goto a
B:
	if 1 <= b {
		goto Z
	}
	i = 0
i:
	if i == 0 {
		goto a
	}
	goto f
A:
	bV = Fn2594(m, b)
	a = m.M
	if bV != 0 {
		goto f
	}
	goto a
Z:
	bW = 0
	am = *(*int32)(unsafe.Add(a, _consts[22]))
	an = int32(uint32(b) >> 5)
	cE = *(*int64)(unsafe.Add(a, uint32(am+an&67108608+an&224)))
	if int64(uint64(cE)>>(uint(base.I64_extend_i32_u(int32(uint32(b)>>4)))%64))&1 == 0 {
		goto aa
	}
	bX = *(*int32)(unsafe.Add(a, _consts[101]))
	A = int32(uint32(b) >> 13)
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(bX+A))))
	switch bY + -1 {
	case 0:
		goto ab
	case 1:
		goto ac
	default:
		ao = bW
	}
ad:
	l = base.I64_extend_i32_u(ao)
k:
	if 16 <= l {
		goto ae
	}
	i = 0
	goto i
l:
	i = aw
	goto i
aa:
	b3 = 0
	ap = *(*int32)(unsafe.Add(a, _consts[20]))
	if uint32(ap) <= uint32(b) {
		aw = b3
		goto l
	}
	l = base.I64_extend_i32_u(ap) - base.I64_extend_i32_u(b)
	goto k
ac:
	b1 = *(*int32)(unsafe.Add(a, _consts[103]))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1+A*12)+8))
	ao = b2 << 13
	goto ad
ab:
	bZ = *(*int32)(unsafe.Add(a, _consts[103]))
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(bZ+A*12))))
	l = base.I64_extend_i32_u(b0)
	goto k
ae:
	b4 = *(*int32)(unsafe.Add(a, _consts[5]))
	B = b4 + b
	aq = *(*int32)(unsafe.Add(a, uint32(B)))
	ar = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(aq) < uint32(ar) {
		goto af
	}
	as = ar
ag:
	a1 = base.I64_extend_i32_u(as) << 3
	d = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if d != b+16 {
		goto ah
	}
	i = base.B2i32(uint64(a1+16) <= uint64(l))
	goto i
af:
	as = aq
	goto ag
ah:
	b5 = base.B2i32(d < 1)
	if d < 1 {
		goto m
	}
	at = int32(uint32(d) >> 5)
	cF = *(*int64)(unsafe.Add(a, uint32(am+at&67108608+at&224)))
	if int64(uint64(cF)>>(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&1 == 0 {
		goto m
	}
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[101]))
	C = int32(uint32(d) >> 13)
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b7+C))))
	switch b8 + -1 {
	case 0:
		goto ai
	case 1:
		goto aj
	default:
		au = b6
	}
ak:
	K = base.I64_extend_i32_u(au)
n:
	aw = base.B2i32(a1 <= K)
	goto l
m:
	a2 = -1
	av = *(*int32)(unsafe.Add(a, _consts[20]))
	if uint32(av) <= uint32(d) {
		goto al
	}
	a3 = base.I64_extend_i32_u(av) - base.I64_extend_i32_s(d)
am:
	if d < 1 {
		goto an
	}
	a4 = a3
ao:
	K = a4
	goto n
aj:
	cb = *(*int32)(unsafe.Add(a, _consts[103]))
	cc = *(*int32)(unsafe.Add(a, uint32(cb+C*12)+8))
	au = cc << 13
	goto ak
ai:
	b9 = *(*int32)(unsafe.Add(a, _consts[103]))
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(b9+C*12))))
	K = base.I64_extend_i32_u(ca)
	goto n
al:
	a3 = a2
	goto am
an:
	a4 = a2
	goto ao
g:
	ce = *(*int32)(unsafe.Add(a, _consts[126]))
	if ce<<1 < j {
		aC = j
		goto ap
	}
	Fn2599(m)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, _consts[124]))
	aC = cf
ap:
	aD = *(*int32)(unsafe.Add(a, _consts[125]))
	aE = aC + -1
	N = base.I64_extend_i32_u(b)<<8 | base.I64_extend_i32_u(c&255) | int64(-9223372036854775807-1)
	ba = 33
	bb = (int64(uint64(N)>>(uint(ba)%64)) ^ N) * -49064778989728563
	aF = aE & base.I32_wrap_i64(int64(uint64(bb)>>(uint(ba)%64))^bb)
	aG = aD + aF<<3
	cG = *(*int64)(unsafe.Add(a, uint32(aG)))
	if cG == 0 {
		aK = aG
		goto aq
	}
	aH = aF
ar:
	aI = (aH + 1) & aE
	aJ = aD + aI<<3
	cH = *(*int64)(unsafe.Add(a, uint32(aJ)))
	if cH != 0 {
		aH = aI
		goto ar
	}
	aK = aJ
aq:
	*(*int64)(unsafe.Add(a, uint32(aK))) = N
	cg = 0
	ch = *(*int32)(unsafe.Add(a, _consts[126]))
	aL = 1
	*(*int32)(unsafe.Add(a, _consts[126])) = ch + aL
	D = aL
	goto T
S:
	aB = (aA + 1) & ay
	a9 = *(*int64)(unsafe.Add(a, uint32(ax+aB<<3)))
	if a9 != 0 {
		a8 = a9
		aA = aB
		goto R
	}
	goto g
as:
	aV = 33776392
	Fn1008(m, aV, b)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, _consts[116]))
	Fn1008(m, aV, cv)
	a = m.M
	goto h
c:
	goto h
U:
	if c == 6 {
		goto c
	}
	if aM == 0 {
		goto as
	}
	cn = 0
	aP = *(*int32)(unsafe.Add(a, _consts[122]))
	if aP == cn {
		goto c
	}
	co = 0
	cp = *(*int32)(unsafe.Add(a, _consts[123]))
	E = 4
	aQ = co
	aR = aP
	F = cp
at:
	aS = F + E
	cq = *(*int32)(unsafe.Add(a, uint32(aS+-4)))
	if cq != b {
		G = aR
		aT = F
		goto au
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aS)))
	Fn1007(m, cr)
	a = m.M
	cs = 0
	ct = *(*int32)(unsafe.Add(a, _consts[122]))
	cu = *(*int32)(unsafe.Add(a, _consts[123]))
	G = ct
	aT = cu
au:
	aU = aQ + 2
	if uint32(aU) < uint32(G) {
		E = E + 8
		aQ = aU
		aR = G
		F = aT
		goto at
	}
	goto c
V:
	*(*uint16)(unsafe.Add(a, uint32(aO))) = uint16(aN)
	goto h
X:
	H = k << 1
	goto Y
}
func Fn2584(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, al, bm, bn, am, an, bo, bp, x, g, y, z, bq, br, A int32
	var B, ao, h, e, bs, bt, ap, aq, bu, bv, ar, as, at, O, bw, bx int32
	var i, au, C, av, aw, ax, j, f, by, ay, az, D, bz, k, bA, aA int32
	var E, P, bB, Q, aB, aC, R, aD, aE, aF, bC, bD, aG, F, bE, S int32
	var bF, T, bG, U, aH, aI, aJ, V, aK, bH, bI, bJ, aL, l, n, o int32
	var p, bK, bL, bM, aM, bN, bO, aN, G, bP, q, bQ, aO, H, W, bR int32
	var X, aP, aQ, Y, aR, aS, aT, bS, bT, aU, I, bU, Z, bV, aa, bW int32
	var ab, aV, aW, aX, bX, bY, bZ, J, K, aY, ac, c, aZ, b0, a0, r int32
	var ad, a1, b1, s, b2, a2, a3, a4, t, L, a5, b3, u, a6, b4, ae int32
	var b5, v, a7, b6, a8, a9, ba, b7, b8, bb, w, b9, ca, cb, af, ag int32
	var cc, cd, bc, bd, ce, cf, be, N, cg, ah, ch, ai, ci, aj, bf, bg int32
	var bh int32
	var cj, bi, ck, cl, ak, bj, cm, bk, cn, co, bl int64
	_, _, _, _, _, _ = by, bD, bH, bT, bX, cf
	b = l0
	d = b * 12
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[3])))
	if al == 0 {
		goto f
	}
	bm = 0
	bn = *(*int32)(unsafe.Add(a, _consts[103]))
	am = int32(uint32(al+-1) >> 13)
	an = bn + am*12
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(an)+2)))
	if bo&8 == bm {
		x = am
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(an)+8))
	x = bp & 524287
g:
	g = b * 12
	if 23 < uint32(b+-32) {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[127])))
	z = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[2])))
	if uint32(z) <= uint32(y) {
		j = y
		f = z
		goto a
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[1]))))
	br = *(*int32)(unsafe.Add(a, _consts[22]))
	A = y
i:
	B = br + int32(uint32(A)>>5)&134217696
	cj = *(*int64)(unsafe.Add(a, uint32(B)))
	bi = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(A)>>4))) % 64)
	*(*int64)(unsafe.Add(a, uint32(B))) = cj | bi
	ck = *(*int64)(unsafe.Add(a, uint32(B)+16))
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = ck | bi
	ao = A + bq
	if uint32(ao) < uint32(z) {
		A = ao
		goto i
	}
	j = y
	f = z
a:
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[127]))) = f
	by = 0
	co = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, _consts[92])) = co + base.I64_extend_i32_u(f-j)
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[127]))) = ay
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[2]))) = 0
	az = 1
	D = x << 13
	bz = *(*int32)(unsafe.Add(a, _consts[103]))
	k = bz + x*12
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	aA = b << (uint(az) % 32)
	E = int32(*(*uint16)(unsafe.Add(a, uint32(aA)+uint32(_consts[128]))))
	P = Fn2582(m, D, b, bA, E, ay)
	a = m.M
	if uint32(P) < uint32(E) {
		goto j
	}
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(E)
	aJ = 0
k:
	if aJ != 0 {
		goto c
	}
f:
	V = b << 2
	aK = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[129])))
	if aK == 0 {
		goto l
	}
	bH = 0
	bI = *(*int32)(unsafe.Add(a, _consts[101]))
	bJ = *(*int32)(unsafe.Add(a, _consts[103]))
	aL = aK
	l = bI
	n = bJ
m:
	o = aL + -1
	p = n + o*12
	bK = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[129]))) = bK
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l+o))))
	if bL != 1 {
		J = l
		K = n
		goto b
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(p)+3)))
	if bM != b&255 {
		J = l
		K = n
		goto b
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	if aM&4 == 0 {
		J = l
		K = n
		goto b
	}
	bN = aM & 251
	*(*uint8)(unsafe.Add(a, uint32(p)+2)) = uint8(bN)
	bO = 0
	aN = 1
	G = o << 13
	bP = *(*int32)(unsafe.Add(a, _consts[103]))
	q = bP + o*12
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(q)+4)))
	aO = b << (uint(aN) % 32)
	H = int32(*(*uint16)(unsafe.Add(a, uint32(aO)+uint32(_consts[128]))))
	W = Fn2582(m, G, b, bQ, H, bO)
	a = m.M
	if uint32(W) < uint32(H) {
		goto n
	}
	*(*uint16)(unsafe.Add(a, uint32(q)+4)) = uint16(H)
	aX = 0
o:
	if aX != 0 {
		goto c
	}
	bX = 0
	bY = *(*int32)(unsafe.Add(a, _consts[101]))
	bZ = *(*int32)(unsafe.Add(a, _consts[103]))
	J = bY
	K = bZ
b:
	aY = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[129])))
	if aY != 0 {
		aL = aY
		l = J
		n = K
		goto m
	}
l:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))))
	c = Fn2571(m, ac)
	a = m.M
	if c != 0 {
		goto p
	}
	return 0
q:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return bh
c:
	bh = 1
	goto d
h:
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[2])))
	e = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[127])))
	if uint32(h) <= uint32(e) {
		j = e
		f = h
		goto a
	}
	bs = 0
	bt = *(*int32)(unsafe.Add(a, _consts[103]))
	ap = int32(uint32(e) >> 13)
	aq = bt + ap*12
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+2)))
	if bu&8 == bs {
		ar = ap
		goto r
	}
	bv = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	ar = bv
r:
	as = 4
	at = int32(uint32(e) >> (uint(as) % 32))
	O = int32(uint32(h) >> (uint(as) % 32))
	if uint32(O) <= uint32(at) {
		j = e
		f = h
		goto a
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[131]))))
	bx = *(*int32)(unsafe.Add(a, _consts[22]))
	i = at
s:
	au = int32(uint32(i) >> 1)
	C = bx + au&2147483392 + au&224
	cl = *(*int64)(unsafe.Add(a, uint32(C)))
	ak = -1
	av = i & -64
	aw = O - av
	if uint32(aw) < 64 {
		goto t
	}
	bj = ak
u:
	cm = *(*int64)(unsafe.Add(a, uint32(bw<<3+33762832+int32(uint32(i-ar<<9&268434944)>>3)&536870904)))
	bk = bj & (int64(-1) << (uint(base.I64_extend_i32_u(i)) % 64)) & cm
	*(*int64)(unsafe.Add(a, uint32(C))) = cl | bk
	cn = *(*int64)(unsafe.Add(a, uint32(C)+16))
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = cn | bk
	ax = av + 64
	if uint32(ax) < uint32(O) {
		i = ax
		goto s
	}
	j = e
	f = h
	goto a
t:
	bj = ak<<(uint(base.I64_extend_i32_u(aw))%64) ^ ak
	goto u
j:
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(aA)+uint32(_consts[1]))))
	Q = 4
	aB = 1
	aC = Fn2582(m, D, b, P+int32(uint32(bB)>>(uint(Q)%32)), E, aB)
	a = m.M
	R = b * 12
	aD = P<<(uint(Q)%32) + D
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[127]))) = aD
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[2]))) = aD
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(aC)
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[3]))) = aC<<(uint(Q)%32) + D
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if aE&aB != 0 {
		aI = az
		goto v
	}
	aF = 1
	bC = aE | aF
	*(*uint8)(unsafe.Add(a, uint32(k)+2)) = uint8(bC)
	bD = 0
	aG = *(*int32)(unsafe.Add(a, _consts[132]))
	F = *(*int32)(unsafe.Add(a, _consts[133]))
	bE = *(*int32)(unsafe.Add(a, _consts[134]))
	if F != bE {
		U = F
		aH = aG
		goto w
	}
	if F != 0 {
		goto x
	}
	S = 64
y:
	*(*int32)(unsafe.Add(a, _consts[134])) = S
	bF = 0
	T = Fn942(m, aG, S<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[132])) = T
	if T == bF {
		goto z
	}
	bG = *(*int32)(unsafe.Add(a, _consts[133]))
	U = bG
	aH = T
w:
	*(*int32)(unsafe.Add(a, _consts[133])) = U + 1
	*(*int32)(unsafe.Add(a, uint32(aH+U<<2))) = x
	aI = aF
v:
	aJ = aI
	goto k
z:
	Fn1494(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	S = F << 1
	goto y
n:
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(aO)+uint32(_consts[1]))))
	X = 4
	aP = 1
	aQ = Fn2582(m, G, b, W+int32(uint32(bR)>>(uint(X)%32)), H, aP)
	a = m.M
	Y = b * 12
	aR = W<<(uint(X)%32) + G
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[127]))) = aR
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[2]))) = aR
	*(*uint16)(unsafe.Add(a, uint32(q)+4)) = uint16(aQ)
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[3]))) = aQ<<(uint(X)%32) + G
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	if aS&aP != 0 {
		aW = aN
		goto A
	}
	aT = 1
	bS = aS | aT
	*(*uint8)(unsafe.Add(a, uint32(q)+2)) = uint8(bS)
	bT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[132]))
	I = *(*int32)(unsafe.Add(a, _consts[133]))
	bU = *(*int32)(unsafe.Add(a, _consts[134]))
	if I != bU {
		ab = I
		aV = aU
		goto B
	}
	if I != 0 {
		goto C
	}
	Z = 64
D:
	*(*int32)(unsafe.Add(a, _consts[134])) = Z
	bV = 0
	aa = Fn942(m, aU, Z<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[132])) = aa
	if aa == bV {
		goto E
	}
	bW = *(*int32)(unsafe.Add(a, _consts[133]))
	ab = bW
	aV = aa
B:
	*(*int32)(unsafe.Add(a, _consts[133])) = ab + 1
	*(*int32)(unsafe.Add(a, uint32(aV+ab<<2))) = o
	aW = aT
A:
	aX = aW
	goto o
E:
	Fn1494(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Z = I << 1
	goto D
p:
	aZ = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[103]))
	a0 = c * 12
	r = b0 + a0
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aZ
	*(*uint8)(unsafe.Add(a, uint32(r)+3)) = uint8(b)
	*(*uint8)(unsafe.Add(a, uint32(r)+2)) = uint8(aZ)
	ad = 1
	a1 = b << (uint(ad) % 32)
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(a1)+uint32(_consts[128]))))
	*(*uint16)(unsafe.Add(a, uint32(r)+4)) = uint16(b1)
	s = int32(*(*uint16)(unsafe.Add(a, uint32(a1)+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(s)
	b2 = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*uint8)(unsafe.Add(a, uint32(b2+c))) = uint8(ad)
	bl = int64(1) << (uint(base.I64_extend_i32_u(b)) % 64)
	if bl&8795536274439424 == 0 {
		goto e
	}
	if bl&63263295787953919 != 0 {
		ba = ad
		goto F
	}
	a2 = 2
	if uint32(a2) < uint32(ac) {
		goto G
	}
	a3 = a2
H:
	a4 = a3 + -1
	t = 0
	L = c * 12
I:
	a5 = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[103]))
	u = b3 + L
	*(*int32)(unsafe.Add(a, uint32(u+20))) = c
	*(*uint16)(unsafe.Add(a, uint32(u+16))) = uint16(a5)
	*(*uint8)(unsafe.Add(a, uint32(u+15))) = uint8(b)
	a6 = 8
	*(*uint8)(unsafe.Add(a, uint32(u+14))) = uint8(a6)
	*(*uint16)(unsafe.Add(a, uint32(u+12))) = uint16(s)
	b4 = *(*int32)(unsafe.Add(a, _consts[101]))
	ae = 1
	*(*uint8)(unsafe.Add(a, uint32(b4+c+t+ae))) = uint8(ae)
	b5 = *(*int32)(unsafe.Add(a, _consts[103]))
	v = b5 + L
	*(*int32)(unsafe.Add(a, uint32(v+32))) = c
	*(*uint16)(unsafe.Add(a, uint32(v+28))) = uint16(a5)
	*(*uint8)(unsafe.Add(a, uint32(v+27))) = uint8(b)
	*(*uint8)(unsafe.Add(a, uint32(v+26))) = uint8(a6)
	a7 = 24
	*(*uint16)(unsafe.Add(a, uint32(v+a7))) = uint16(s)
	b6 = *(*int32)(unsafe.Add(a, _consts[101]))
	a8 = 2
	*(*uint8)(unsafe.Add(a, uint32(b6+c+t+a8))) = uint8(ae)
	a9 = t + a8
	if a4&-2 != a9 {
		t = a9
		L = L + a7
		goto I
	}
	if a4&1 == 0 {
		goto e
	}
	ba = t + 3
F:
	b7 = 0
	b8 = *(*int32)(unsafe.Add(a, _consts[103]))
	bb = ba + c
	w = b8 + bb*12
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = c
	*(*uint16)(unsafe.Add(a, uint32(w)+4)) = uint16(b7)
	*(*uint8)(unsafe.Add(a, uint32(w)+3)) = uint8(b)
	b9 = 8
	*(*uint8)(unsafe.Add(a, uint32(w)+2)) = uint8(b9)
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(s)
	ca = *(*int32)(unsafe.Add(a, _consts[101]))
	cb = 1
	*(*uint8)(unsafe.Add(a, uint32(ca+bb))) = uint8(cb)
e:
	af = c << 13
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[127]))) = af
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[2]))) = af
	ag = 1
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(b<<(uint(ag)%32))+uint32(_consts[135]))))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[3]))) = cc*s + af
	cd = *(*int32)(unsafe.Add(a, _consts[103]))
	bc = cd + a0
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+2)))
	if bd&ag != 0 {
		bh = ag
		goto d
	}
	ce = bd | 1
	*(*uint8)(unsafe.Add(a, uint32(bc)+2)) = uint8(ce)
	cf = 0
	be = *(*int32)(unsafe.Add(a, _consts[132]))
	N = *(*int32)(unsafe.Add(a, _consts[133]))
	cg = *(*int32)(unsafe.Add(a, _consts[134]))
	if N != cg {
		aj = N
		bf = be
		goto J
	}
	if N != 0 {
		goto K
	}
	ah = 64
L:
	*(*int32)(unsafe.Add(a, _consts[134])) = ah
	ch = 0
	ai = Fn942(m, be, ah<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[132])) = ai
	if ai == ch {
		goto q
	}
	ci = *(*int32)(unsafe.Add(a, _consts[133]))
	aj = ci
	bf = ai
J:
	bg = 1
	*(*int32)(unsafe.Add(a, _consts[133])) = aj + bg
	*(*int32)(unsafe.Add(a, uint32(bf+aj<<2))) = c
	return bg
G:
	a3 = ac
	goto H
K:
	ah = N << 1
	goto L
}
func Fn2622(m *base.Module) int32 {
	a := m.M
	var bo, bp, b, ai, aj, u, B, P, bq, q, Q, ak, C, D, R, S int32
	var T, U, al, am, k, d, E, br, bs, f, l, an, V, ao, ap, n int32
	var e, F, bt, bu, g, o, v, aq, bv, ar, as, G, at, w, W, x int32
	var au, X, bw, av, aw, ax, ay, az, bx, by, aA, aB, r, Y, s, bz int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, bA, Z, aK, bB, bC, h, aa, aL int32
	var aM, bD, bE, ab, bF, H, bG, aN, bH, bI, bJ, I, bK, bL, bM, bN int32
	var aO, J, t, bO, aP, aQ, aR, aS, aT, aU, aV, aW, bP, ac, aX, bQ int32
	var bR, i, ad, aY, y, K, aZ, a0, bS, z, A, a1, a2 int32
	var bT, bU, L, bV, a3, bW, N, bX, a4, c, bY, bZ, p, a5, b0, a6 int64
	var ae, af, a7, a8, a9, ba, bb, b1, bc, b2, b3, b4, b5, b6, b7, ag int64
	var bd, be, bf, bg, bh, b8, bi, b9, ca int64
	var O, bj, cb, bk, j, bl, ah, bm, cc, bn float64
	_ = bw
	bo = 0
	bp = m.G0
	b = bp - 96
	m.G0 = b
	ai = *(*int32)(unsafe.Add(a, _consts[136]))
	if ai < 1 {
		a2 = bo
		goto s
	}
	aj = 0
	u = aj
	B = ai
	P = aj
t:
	bq = *(*int32)(unsafe.Add(a, _consts[137]))
	q = *(*int32)(unsafe.Add(a, uint32(bq+P<<2)))
	if q < 1 {
		z = u
		A = B
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, _consts[22]))
	ak = int32(uint32(q) >> 5)
	bT = *(*int64)(unsafe.Add(a, uint32(Q+ak&67108608+ak&224)))
	if int64(uint64(bT)>>(uint(base.I64_extend_i32_u(int32(uint32(q)>>4)))%64))&1 == 0 {
		z = u
		A = B
		goto e
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[5]))
	R = D + q
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	T = *(*int32)(unsafe.Add(a, uint32(R)))
	if T == C {
		f = C
		l = C
		goto c
	}
	U = D + T
	al = *(*int32)(unsafe.Add(a, uint32(U)))
	am = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if uint32(al) < uint32(am) {
		goto u
	}
	k = am
v:
	d = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if d == T+16 {
		f = k
		l = d
		goto c
	}
	if d < 1 {
		f = k
		l = d
		goto c
	}
	E = Q + int32(uint32(d)>>5)&67108832
	bU = *(*int64)(unsafe.Add(a, uint32(E)))
	L = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(d)>>4))) % 64)
	if bU&L == 0 {
		f = k
		l = d
		goto c
	}
	br = 0
	bs = *(*int32)(unsafe.Add(a, _consts[115]))
	if bs == br {
		goto w
	}
	bV = *(*int64)(unsafe.Add(a, uint32(E)+16))
	if bV&L == 0 {
		f = k
		l = d
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[118])) = 1
w:
	a3 = *(*int64)(unsafe.Add(a, uint32(E)+8))
	if a3&L != 0 {
		f = k
		l = d
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = a3 | L
	f = k
	l = d
c:
	an = 0
	if S == an {
		g = C
		o = an
		goto d
	}
	V = D + S
	ao = *(*int32)(unsafe.Add(a, uint32(V)))
	ap = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if uint32(ao) < uint32(ap) {
		goto x
	}
	n = ap
y:
	e = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if e == S+16 {
		g = n
		o = e
		goto d
	}
	if e < 1 {
		g = n
		o = e
		goto d
	}
	F = Q + int32(uint32(e)>>5)&67108832
	bW = *(*int64)(unsafe.Add(a, uint32(F)))
	N = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(e)>>4))) % 64)
	if bW&N == 0 {
		g = n
		o = e
		goto d
	}
	bt = 0
	bu = *(*int32)(unsafe.Add(a, _consts[115]))
	if bu == bt {
		goto z
	}
	bX = *(*int64)(unsafe.Add(a, uint32(F)+16))
	if bX&N == 0 {
		g = n
		o = e
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[118])) = 1
z:
	a4 = *(*int64)(unsafe.Add(a, uint32(F)+8))
	if a4&N != 0 {
		g = n
		o = e
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = a4 | N
	g = n
	o = e
d:
	if uint32(f) < uint32(g) {
		goto A
	}
	v = g
B:
	aq = 0
	bv = *(*int32)(unsafe.Add(a, _consts[115]))
	if bv == aq {
		G = aq
		goto C
	}
	ar = *(*int32)(unsafe.Add(a, uint32(R)+20))
	if uint32(ar) < uint32(v) {
		goto D
	}
	as = v
E:
	G = as
C:
	if uint32(v) <= uint32(G) {
		z = u
		A = B
		goto e
	}
	at = G << 3
	w = u
	W = l + at
	x = D
	au = v - G
	X = o + at
F:
	c = *(*int64)(unsafe.Add(a, uint32(x+W)))
	if c == -1 {
		y = w
		K = x
		goto f
	}
	bw = base.B2i32(18444492273895866367 < uint64(c))
	if 18444492273895866367 < uint64(c) {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
h:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bZ
	aw = b + 32
	O = *(*float64)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if ax != 4 {
		bj = O
		goto H
	}
	if base.F64_lt(O, float64(2.251799813685248e+15)) != 0 {
		goto i
	}
	bj = base.F64_add(O, float64(-2.251799813685248e+15))
H:
	ay = 1
	az = base.I32_trunc_sat_f64_s(bj)
	if az < ay {
		goto i
	}
	bx = *(*int32)(unsafe.Add(a, _consts[20]))
	if uint32(az) < uint32(bx) {
		aA = ay
		goto I
	}
i:
	by = Fn2601(m, O, ax)
	a = m.M
	aA = by
I:
	if aA == 0 {
		y = w
		K = x
		goto f
	}
	p = *(*int64)(unsafe.Add(a, uint32(x+X)))
	if 18444492273895866367 < uint64(p) {
		goto J
	}
	a5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	ae = a5
	j = base.F64_reinterpret_i64(p)
j:
	r = base.I32_wrap_i64(ae)
	Y = 1
	if uint32(r) < 3 {
		h = Y
		goto a
	}
	if r != 4 {
		bl = j
		goto K
	}
	if base.F64_lt(j, float64(2.251799813685248e+15)) != 0 {
		h = Y
		goto a
	}
	bl = base.F64_add(j, float64(-2.251799813685248e+15))
K:
	s = base.I32_trunc_sat_f64_s(bl)
	if s == 0 {
		h = Y
		goto a
	}
	if s < 1 {
		goto k
	}
	bz = *(*int32)(unsafe.Add(a, _consts[20]))
	if uint32(bz) <= uint32(s) {
		goto k
	}
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[124]))
	if aD == aC {
		h = aC
		goto a
	}
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[125]))
	aG = aD + -1
	af = base.I64_extend_i32_u(s)<<8 | base.I64_extend_i32_u(r&255) | int64(-9223372036854775807-1)
	a7 = 33
	a8 = (int64(uint64(af)>>(uint(a7)%64)) ^ af) * -49064778989728563
	aH = aG & base.I32_wrap_i64(int64(uint64(a8)>>(uint(a7)%64))^a8)
	a9 = *(*int64)(unsafe.Add(a, uint32(aF+aH<<3)))
	if a9 == 0 {
		h = aE
		goto a
	}
	aI = aH
	ba = a9
L:
	if ba != af {
		goto M
	}
	aa = 1
l:
	if 18444492273895866367 < uint64(c) {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
m:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b7
	aM = b + 16
	bD = 0
	bE = *(*int32)(unsafe.Add(a, _consts[116]))
	ab = *(*int32)(unsafe.Add(a, _consts[117]))
	if ab == bD {
		goto g
	}
	ah = *(*float64)(unsafe.Add(a, uint32(aM)))
	bF = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	if bF != 4 {
		bm = ah
		goto O
	}
	if base.F64_lt(ah, float64(2.251799813685248e+15)) != 0 {
		H = 0
		goto P
	}
	bm = base.F64_add(ah, float64(-2.251799813685248e+15))
O:
	H = base.I32_trunc_sat_f64_s(bm)
P:
	bG = 0
	aN = *(*int32)(unsafe.Add(a, _consts[20]))
	if uint32(H) < uint32(aN) {
		I = bG
		goto n
	}
	bH = 0
	bI = *(*int32)(unsafe.Add(a, _consts[88]))
	if uint32(bI) <= uint32(H) {
		I = bH
		goto n
	}
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(ab+int32(uint32(H)>>3)&536870910))))
	I = bJ
n:
	*(*int32)(unsafe.Add(a, _consts[116])) = I
	if uint32(q) < uint32(aN) {
		goto g
	}
	if I != 0 {
		goto g
	}
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(ab+int32(uint32(q)>>3)&536870910))))
	*(*int32)(unsafe.Add(a, _consts[116])) = bK
g:
	cc = *(*float64)(unsafe.Add(a, uint32(b)))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn2577(m, cc, bL)
	a = m.M
	bM = 0
	bN = *(*int32)(unsafe.Add(a, _consts[117]))
	if bN == bM {
		goto Q
	}
	Fn2613(m)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, _consts[116])) = bE
	aO = *(*int32)(unsafe.Add(a, _consts[5]))
	if aa != 0 {
		y = w
		K = aO
		goto f
	}
	J = 1
	if uint32(r) < 3 {
		i = J
		goto b
	}
	if r != 4 {
		bn = j
		goto R
	}
	if base.F64_lt(j, float64(2.251799813685248e+15)) != 0 {
		i = J
		goto b
	}
	bn = base.F64_add(j, float64(-2.251799813685248e+15))
R:
	t = base.I32_trunc_sat_f64_s(bn)
	if t == 0 {
		i = J
		goto b
	}
	if t < 1 {
		goto o
	}
	bO = *(*int32)(unsafe.Add(a, _consts[20]))
	if uint32(bO) <= uint32(t) {
		goto o
	}
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[124]))
	if aQ == aP {
		i = aP
		goto b
	}
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[125]))
	aT = aQ + -1
	ag = base.I64_extend_i32_u(t)<<8 | base.I64_extend_i32_u(r&255) | int64(-9223372036854775807-1)
	bd = 33
	be = (int64(uint64(ag)>>(uint(bd)%64)) ^ ag) * -49064778989728563
	aU = aT & base.I32_wrap_i64(int64(uint64(be)>>(uint(bd)%64))^be)
	bf = *(*int64)(unsafe.Add(a, uint32(aS+aU<<3)))
	if bf == 0 {
		i = aR
		goto b
	}
	aV = aU
	bg = bf
S:
	if bg != ag {
		goto T
	}
	ad = 1
p:
	if ad != 0 {
		goto U
	}
	aY = w
V:
	y = aY
	K = aO
f:
	aZ = 8
	a0 = au + -1
	if a0 != 0 {
		w = y
		W = W + aZ
		x = K
		au = a0
		X = X + aZ
		goto F
	}
	bS = *(*int32)(unsafe.Add(a, _consts[136]))
	z = y
	A = bS
e:
	a1 = P + 1
	if a1 < A {
		u = z
		B = A
		P = a1
		goto t
	}
	a2 = z
s:
	m.G0 = b + 96
	return a2
u:
	k = al
	goto v
x:
	n = ao
	goto y
A:
	v = f
	goto B
D:
	as = ar
	goto E
G:
	if c&4398046511104 != 0 {
		av = b + 80
		*(*int64)(unsafe.Add(a, uint32(av)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(av))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto h
J:
	if p&4398046511104 != 0 {
		aB = b + 64
		*(*int64)(unsafe.Add(a, uint32(aB)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aB))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		b0 = *(*int64)(unsafe.Add(a, uint32(b)+72))
		cb = *(*float64)(unsafe.Add(a, uint32(b)+64))
		ae = b0
		j = cb
		goto j
	}
	a6 = int64(uint64(p)>>43) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a6
	bk = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = bk
	ae = a6
	j = bk
	goto j
a:
	aa = h
	goto l
k:
	bA = *(*int32)(unsafe.Add(a, _consts[22]))
	Z = bA + int32(uint32(s)>>5)&134217696
	b1 = *(*int64)(unsafe.Add(a, uint32(Z)))
	aK = int32(uint32(s) >> 4)
	bc = int64(1) << (uint(base.I64_extend_i32_u(aK)) % 64)
	if b1&bc == 0 {
		h = 0
		goto a
	}
	bB = 0
	bC = *(*int32)(unsafe.Add(a, _consts[115]))
	if bC == bB {
		goto q
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(Z)+16))
	if base.B2i32(b2&bc == 0) == 0 {
		goto q
	}
	aa = 1
	goto l
M:
	aJ = (aI + 1) & aG
	bb = *(*int64)(unsafe.Add(a, uint32(aF+aJ<<3)))
	if base.B2i32(bb == 0) == 0 {
		aI = aJ
		ba = bb
		goto L
	}
	h = aE
	goto a
q:
	b3 = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	h = base.I32_wrap_i64(int64(uint64(b3)>>(uint(base.I64_extend_i32_u(aK&63))%64))) & 1
	goto a
N:
	if c&4398046511104 != 0 {
		aL = b + 48
		*(*int64)(unsafe.Add(a, uint32(aL)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aL))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto m
b:
	ad = i
	goto p
o:
	bP = *(*int32)(unsafe.Add(a, _consts[22]))
	ac = bP + int32(uint32(t)>>5)&134217696
	b8 = *(*int64)(unsafe.Add(a, uint32(ac)))
	aX = int32(uint32(t) >> 4)
	bi = int64(1) << (uint(base.I64_extend_i32_u(aX)) % 64)
	if b8&bi == 0 {
		i = 0
		goto b
	}
	bQ = 0
	bR = *(*int32)(unsafe.Add(a, _consts[115]))
	if bR == bQ {
		goto r
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(ac)+16))
	if base.B2i32(b9&bi == 0) == 0 {
		goto r
	}
	ad = 1
	goto p
T:
	aW = (aV + 1) & aT
	bh = *(*int64)(unsafe.Add(a, uint32(aS+aW<<3)))
	if base.B2i32(bh == 0) == 0 {
		aV = aW
		bg = bh
		goto S
	}
	i = aR
	goto b
r:
	ca = *(*int64)(unsafe.Add(a, uint32(ac)+8))
	i = base.I32_wrap_i64(int64(uint64(ca)>>(uint(base.I64_extend_i32_u(aX&63))%64))) & 1
	goto b
U:
	aY = J
	goto V
}
