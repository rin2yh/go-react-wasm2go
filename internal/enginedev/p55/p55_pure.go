package p55

import (
	base "github.com/rin2yh/goreact/internal/enginedev/base"
	_ "github.com/rin2yh/goreact/internal/enginedev/p54"
	"unsafe"
)

func Fn621(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aV, b, aW, aX, f, d, s, aY, W, t, aZ, A, X, a0, u, a1 int32
	var a2, a3, a4, B, Y, h, Z, C, a5, a6, a7, aa, a8, a9, ba, bb int32
	var D, ab, i, ac, E, bc, bd, be, ad, bf, bg, bh, bi, F, ae, j int32
	var af, G, bj, bk, bl, ag, bm, bn, bo, bp, ah, bq, br, bs, bt, bu int32
	var bv, bw, bx, ai, aj, H, v, by, bz, bA, w, I, ak, al, J, x int32
	var bB, bC, bD, q, r, am, bE, bF, bG, bH, an, g, bI, ao, bJ, bK int32
	var bL, bM, bN, bO int32
	var c, bP, bQ, bR, bS, ap, bT, bU, aq, ar, bV, bW, bX, bY, k, bZ int64
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, as int64
	var at, cf, au, cg, ch, ci, cj, ck, l, cl, K, av, cm, cn, L, co int64
	var cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE int64
	var cF, cG, cH, aw, n, cI, N, ax, cJ, cK, O, cL, cM, cN, cO, cP int64
	var cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5 int64
	var c6, c7, c8, c9, P, da, db, dc, dd, de, df, dg, dh, ay, di, dj int64
	var Q, y, az, dk, dl, dm, dn, do, dp, dq, dr, aA, aB, z, aC, aD int64
	var ds, dt, du, dv, dw, dx, dy, dz, dA, dB, aE, dC, dD, dE, dF, aF int64
	var dG, dH, dI, aG, aH, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, aI int64
	var R, S, aJ, e, aK, aL, aM, aN, aO, o, dT, aP, dU, T, aQ, p float64
	var dV, aR, dW, U, aS, aT, dX, dY, dZ, d0, aU, d1, d2, d3, V float64
	aV = m.G0
	b = aV - 3232
	m.G0 = b
	if 33030144 <= uint32(b+1152) {
		goto m
	}
	aW = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aW-(b+1152)) < 131073 {
		goto m
	}
	Fn1437(m, b+1152)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
m:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = c
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	d = f + l1
	R = *(*float64)(unsafe.Add(a, uint32(d)+8))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	W = f + aY
	S = *(*float64)(unsafe.Add(a, uint32(W)+uint32(_consts[2])))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[3]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = base.I64_extend_i32_u(t)
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = base.I64_extend_i32_u(s) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = R
	if t != 1 {
		goto z
	}
	if s&255 != 1 {
		goto b
	}
	if base.F64_eq(S, R) != 0 {
		goto e
	}
b:
	aJ = base.F64_convert_i32_u(l1)
	u = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	e = float64(0)
A:
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ap
	aK = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = aK
	if ap != 72 {
		goto B
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(aK))))
	aM = base.F64_convert_i32_u(a1)
C:
	if base.F64_lt(e, aM) != 0 {
		goto n
	}
f:
	bO = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bO == 0 {
		goto D
	}
	dR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dS
E:
	m.G0 = b + 3232
	return
a:
	return
e:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	X = f + A
	a0 = 7
	*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[3]))) = uint8(a0)
	*(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[2]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(A)
	Fn3743(m, A)
	a = m.M
	goto b
z:
	if t&127 != 67 {
		goto F
	}
	if s&127 == 67 {
		goto G
	}
F:
	if t != s&255 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(S) == base.I32_trunc_sat_f64_u(R) {
		goto e
	}
	goto b
G:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bS
	aZ = Fn3807(m, b+784, b+768)
	a = m.M
	if aZ == 0 {
		goto b
	}
	goto e
n:
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = e
	aN = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = aN
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = base.I64_extend_i32_u(B)
	if B != 72 {
		goto H
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto o
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto o
	}
	h = base.I32_trunc_sat_f64_u(e)
I:
	if 2147483646 < uint32(h) {
		goto p
	}
	if base.F64_ne(e, base.F64_convert_i32_u(h)) != 0 {
		goto p
	}
	Z = base.I32_trunc_sat_f64_u(aN)
	C = f + Z
	a5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(a5) <= uint32(h) {
		goto g
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if uint32(a6) <= uint32(h) {
		goto g
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	k = *(*int64)(unsafe.Add(a, uint32(f+a7+h<<3)))
	if k == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(k) {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = k
h:
	at = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = at
	cf = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cf
	if base.I32_wrap_i64(at) != 0 {
		goto K
	}
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(Z)
	au = 72
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = au
	cg = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cg
	Fn2167(m, b+1056, b+608, h)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
K:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ci
i:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ck
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	aO = *(*float64)(unsafe.Add(a, uint32(d)+8))
	o = base.F64_add(e, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = base.I64_extend_i32_u(D)
	if D != 72 {
		goto L
	}
	if base.F64_gt(o, float64(-1)) == 0 {
		goto q
	}
	if base.F64_lt(o, float64(4.294967296e+09)) == 0 {
		goto q
	}
	i = base.I32_trunc_sat_f64_u(o)
M:
	if 2147483646 < uint32(i) {
		goto r
	}
	if base.F64_ne(o, base.F64_convert_i32_u(i)) != 0 {
		goto r
	}
	ac = base.I32_trunc_sat_f64_u(aO)
	E = f + ac
	bc = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(bc) <= uint32(i) {
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if uint32(bd) <= uint32(i) {
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(E)+4))
	l = *(*int64)(unsafe.Add(a, uint32(f+be+i<<3)))
	if l == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(l) {
		goto N
	}
	T = base.F64_reinterpret_i64(l)
	L = 1
s:
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = T
j:
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cH
	aw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aw
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aw
	aQ = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = aQ
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = e
	p = base.F64_add(e, float64(2))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = base.I64_extend_i32_u(F)
	if F != 72 {
		goto O
	}
	if base.F64_gt(p, float64(-1)) == 0 {
		goto t
	}
	if base.F64_lt(p, float64(4.294967296e+09)) == 0 {
		goto t
	}
	j = base.I32_trunc_sat_f64_u(p)
P:
	if 2147483646 < uint32(j) {
		goto u
	}
	if base.F64_ne(p, base.F64_convert_i32_u(j)) != 0 {
		goto u
	}
	af = base.I32_trunc_sat_f64_u(aQ)
	G = f + af
	bj = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(bj) <= uint32(j) {
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if uint32(bk) <= uint32(j) {
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(G)+4))
	n = *(*int64)(unsafe.Add(a, uint32(f+bl+j<<3)))
	if n == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(n) {
		goto Q
	}
	U = base.F64_reinterpret_i64(n)
	O = 1
v:
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = U
k:
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = c4
	ah = *(*int32)(unsafe.Add(a, uint32(b)+1048))
	if ah == 6 {
		goto w
	}
	if ah != 33 {
		goto R
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c6
	Fn1906(m, b+896, b+368)
	a = m.M
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c8
	bq = Fn3806(m, b+352, 26696, 8)
	a = m.M
	if bq != 0 {
		goto w
	}
R:
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = aJ
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c9
	P = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = P
	if 1 < uint64(P+-1) {
		goto S
	}
	aS = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	aT = float64(0)
	if base.F64_gt(aS, aT)|base.F64_lt(aS, aT) != 1 {
		goto l
	}
x:
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	de = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b))) = df
	Fn759(m, b+880, bs, b)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+888))
	if bu != 7 {
		goto f
	}
	dX = *(*float64)(unsafe.Add(a, uint32(b)+880))
	if base.I32_trunc_sat_f64_u(dX) != 0 {
		goto f
	}
	V = e
y:
	e = base.F64_add(V, float64(3))
	goto A
T:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bY
	a3 = Fn3820(m, b+736, b+720)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 != -1 {
		goto f
	}
	goto n
B:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bU
	Fn2475(m, b+3216, b+752)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	aL = *(*float64)(unsafe.Add(a, uint32(b)+3216))
	aq = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = aq
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = aL
	ar = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = ar
	if aq != ar {
		goto T
	}
	aM = aL
	goto C
g:
	as = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = as
	goto h
H:
	if B&127 != 67 {
		goto U
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = b6
	Fn1689(m, b+3216, b+672, b+656)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = b8
	goto i
o:
	if base.F64_gt(e, float64(0)) != 0 {
		goto V
	}
	Y = 0
W:
	h = Y
	goto I
V:
	Y = -1
	goto W
p:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = b2
	Fn2481(m, b+1072, b+640, b+624)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto i
J:
	if k&4398046511104 != 0 {
		aa = b + 3216
		*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aa))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto h
U:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cc
	Fn2481(m, b+3216, b+704, b+688)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ce
	goto i
L:
	if D&127 != 67 {
		goto X
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cx
	Fn1689(m, b+3216, b+560, b+544)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cz
	goto j
q:
	if base.F64_gt(o, float64(0)) != 0 {
		goto Y
	}
	ab = 0
Z:
	i = ab
	goto M
Y:
	ab = -1
	goto Z
r:
	co = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cr
	Fn2481(m, b+3216, b+528, b+512)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ct
	goto j
c:
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(ac)
	av = 72
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = av
	cm = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cm
	Fn2167(m, b+3216, b+496, i)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	dU = *(*float64)(unsafe.Add(a, uint32(b)+3216))
	T = dU
	L = cn
	goto s
N:
	if l&4398046511104 == 0 {
		goto aa
	}
	ad = b + 3216
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ad))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
	cl = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	dT = *(*float64)(unsafe.Add(a, uint32(b)+3216))
	aP = dT
	K = cl
ab:
	if base.I32_wrap_i64(K) != 0 {
		T = aP
		L = K
		goto s
	}
	goto c
aa:
	aP = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	K = int64(uint64(l)>>43) & 255
	goto ab
X:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cD
	Fn2481(m, b+3216, b+592, b+576)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cF
	goto j
O:
	if F&127 != 67 {
		goto ac
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cU
	Fn1689(m, b+3216, b+448, b+432)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cW
	goto k
t:
	if base.F64_gt(p, float64(0)) != 0 {
		goto ad
	}
	ae = 0
ae:
	j = ae
	goto P
ad:
	ae = -1
	goto ae
u:
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cO
	Fn2481(m, b+3216, b+416, b+400)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cQ
	goto k
d:
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(af)
	ax = 72
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ax
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cJ
	Fn2167(m, b+3216, b+384, j)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	dW = *(*float64)(unsafe.Add(a, uint32(b)+3216))
	U = dW
	O = cK
	goto v
Q:
	if n&4398046511104 == 0 {
		goto af
	}
	ag = b + 3216
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ag))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
	cI = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	dV = *(*float64)(unsafe.Add(a, uint32(b)+3216))
	aR = dV
	N = cI
ag:
	if base.I32_wrap_i64(N) != 0 {
		U = aR
		O = N
		goto v
	}
	goto d
af:
	aR = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	N = int64(uint64(n)>>43) & 255
	goto ag
ac:
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c0
	Fn2481(m, b+3216, b+480, b+464)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = c2
	goto k
w:
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dh
	Fn595(m, b+1008, bv, b+336)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+1016))
	if bx != 7 {
		goto ah
	}
	dY = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	if base.I32_trunc_sat_f64_u(dY) == 0 {
		V = e
		goto y
	}
ah:
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = aJ
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ay
	dZ = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = dZ
	if ay != 72 {
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = e
	ai = 72
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[5]))))
	H = u * 12
	v = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[6])))
	by = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[7])))
	if uint32(by) <= uint32(v) {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[6]))) = v + aj
	bz = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(bz+int32(uint32(v)>>4)))) = uint8(ai)
	w = v
ak:
	I = f + w
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = w + 16
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	ak = 72
	al = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[5]))))
	J = u * 12
	x = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[6])))
	bB = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[7])))
	if uint32(bB) <= uint32(x) {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[6]))) = x + al
	bC = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(bC+int32(uint32(x)>>4)))) = uint8(ak)
	q = x
am:
	r = f + q
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = q + 16
	am = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	di = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dj
	Fn3788(m, q, am, b+240)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r))) = 2
	Q = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(w)
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = y
	az = 1
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(q)
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = y
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Q
	do = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = y
	dp = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dp
	Fn1945(m, b+3216, b+224, b+208, b+192, b+176, b+160)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dr
an:
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dB
	Fn3826(m, b+3216, b+144, 100304, 1232792)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aE
	aU = *(*float64)(unsafe.Add(a, uint32(b)+3216))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = aU
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dD
	an = 4
	Fn1521(m, b+960, an)
	a = m.M
	d1 = *(*float64)(unsafe.Add(a, uint32(b)+960))
	g = f + base.I32_trunc_sat_f64_u(d1)
	bI = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(bI)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4607182418800017408
	d2 = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = d2
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(dE)
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(aE)
	dF = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(dF)
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = aU
	d3 = *(*float64)(unsafe.Add(a, uint32(b)+976))
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = d3
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(an)
	ao = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[9])))
	if ao != 0 {
		goto ao
	}
	bJ = Fn3794(m, 160952)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(bJ)
	aF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dI
	Fn2030(m, b+3216, b+128, 1067408, b+112)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
ap:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aG
	Fn1878(m, b+3216, b+96)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dQ
	Fn602(m, b+3216, bM, b+80, b+64, b+48, b+32)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	V = base.F64_add(e, float64(-3))
	goto y
l:
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dd
	goto x
S:
	if P == 0 {
		goto l
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = db
	br = Fn3700(m, b+16)
	a = m.M
	if br != 0 {
		goto x
	}
	goto l
ai:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aA
	Fn3826(m, b+3216, b+320, 229288, 1679624)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = e
	d0 = *(*float64)(unsafe.Add(a, uint32(b)+3216))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = d0
	z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = z
	aC = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aC
	aD = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aC
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aD
	Fn2479(m, b+3216, b+304, b+288, b+272, b+256)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dx
	goto an
aj:
	bA = Fn3716(m, aj, ai)
	a = m.M
	w = bA
	goto ak
al:
	bD = Fn3716(m, al, ak)
	a = m.M
	q = bD
	goto am
ao:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(ao)
	goto ap
D:
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aI
	*(*int64)(unsafe.Add(a, uint32(l0))) = aI
	goto E
}
func Fn622(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aP, b, aQ, aR, i, c, aS, w, aT, aU, I, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, n, J, a3, o, K, a4, a5, a6, L, N, a7, a8, a9 int32
	var ba, x, j, bb, bc, bd, O, P, Q, y, p, be, bf, bg, bh, k int32
	var bi, R, q, S, bj, r, T, bk, bl, bm, bn, bo, U, g, bp, bq int32
	var br, V, bs, bt, bu, bv, bw, W, bx, by, bz, X, Y, z, s, bA int32
	var bB, bC, l, t, Z, bD, bE, bF, aa, bG, bH int32
	var d, ab, bI, ac, ad, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, ae int64
	var af, bT, bU, bV, bW, ag, ah, bX, bY, bZ, b0, ai, u, b1, aj, ak int64
	var b2, b3, b4, b5, al, b6, b7, b8, b9, am, an, ca, cb, cc, cd, ao int64
	var ap, ce, cf, cg, ch, ci, A, aq, cj, ck, ar, as, cl, cm, cn, co int64
	var cp, cq, at, au, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, h int64
	var cC, B, av, cD, cE, C, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO int64
	var cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4 int64
	var c5, c6, c7, c8, c9, aw, da, db, dc, dd, de, df, dg, dh, di, dj int64
	var dk, dl, dm, dn, D, v, do, dp, dq, dr, ds, dt, du, ax int64
	var e, dv, dw, ay, dx, az, E, aA, aB, dy, dz, F, aC, G, aD, dA float64
	var dB, dC, aE, dD, dE, aF, aG, aH, dF, aI, aJ, aK, dG, f, dH, dI float64
	var dJ, aL, dK, H, dL, dM, dN, aM, aN, aO float64
	_ = bk
	aP = m.G0
	b = aP - 3184
	m.G0 = b
	if 33030144 <= uint32(b+1104) {
		goto k
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aQ-(b+1104)) < 131073 {
		goto k
	}
	Fn1437(m, b+1104)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
k:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = d
	e = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 37
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	c = i + l1
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[10]))))
	dv = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[11])))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = d
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = d
	Fn2485(m, b+1056, b+832, b+816)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	dw = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[12]))) = dw
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))) = uint8(ac)
	if uint32(base.I32_wrap_i64(ac)) < 3 {
		goto x
	}
	Fn3743(m, l1)
	a = m.M
x:
	ad = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	w = base.I32_wrap_i64(ad)
	if w != 33 {
		goto y
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bK
	Fn1906(m, b+944, b+800)
	a = m.M
	bL = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bM
	aT = Fn3806(m, b+784, 26712, 6)
	a = m.M
	ay = base.F64_convert_i32_s(aT)
z:
	if base.F64_eq(ay, float64(0)) != 0 {
		goto e
	}
	if ad&4294967295 != 7 {
		goto A
	}
	dx = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(dx) == 0 {
		goto e
	}
A:
	bN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bO
	Fn3826(m, b+1088, b+768, 47120, 1144304)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+1096))
	if I != 33 {
		goto B
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bQ
	Fn1906(m, b+928, b+752)
	a = m.M
	bR = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bS
	aV = Fn3806(m, b+736, 26696, 8)
	a = m.M
	E = base.F64_convert_i32_s(aV)
C:
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = E
	if base.F64_eq(E, float64(0)) != 0 {
		goto e
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 37
	aA = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = aA
	af = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = af
	if ae != af {
		goto D
	}
	if base.F64_lt(aA, float64(0)) != 0 {
		goto l
	}
c:
	ca = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cd
	Fn291(m, b+3168, l1, b+560, b+544)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
e:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[16]))))
	if L != 7 {
		goto E
	}
	dC = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[17])))
	if base.I32_trunc_sat_f64_u(dC) == 0 {
		goto m
	}
E:
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = e
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ao
	aE = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = aE
	if ao != 7 {
		goto F
	}
	if base.I32_trunc_sat_f64_u(aE) == 0 {
		goto n
	}
F:
	N = L
G:
	dD = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[17])))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = dD
	ap = base.I64_extend_i32_u(N) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ap
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ap
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cg
	Fn596(m, b+3168, b+528, b+512)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ci
	Fn3826(m, b+3168, b+496, 5336, 1145096)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = A
	aq = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aq
	if base.I32_wrap_i64(A) != 7 {
		goto H
	}
	dE = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	if base.I32_trunc_sat_f64_u(dE) == 0 {
		goto n
	}
H:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[16]))))
	N = a9
	goto G
a:
	return
y:
	ay = base.F64_convert_i32_u(base.B2i32(2 < uint32(w&-5)) & base.B2i32(w&-129 != 67))
	goto z
B:
	if I == 6 {
		goto I
	}
	az = float64(0)
J:
	E = az
	goto C
I:
	az = float64(1)
	goto J
l:
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 37
	aB = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[20])))
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[21]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = ag
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = aB
	ah = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = ah
	if ag != ah {
		goto K
	}
	if base.F64_lt(aB, float64(0)) != 0 {
		goto o
	}
	goto c
D:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bW
	aW = Fn3820(m, b+720, b+704)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW != 1 {
		goto c
	}
	goto l
o:
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = e
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3984)))
	dy = *(*float64)(unsafe.Add(a, uint32(c)+3976))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ai
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = u
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = b1
	Fn2485(m, b+3168, b+656, b+640)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	dz = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	aj = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))) = uint8(aj)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))) = dz
	if uint32(base.I32_wrap_i64(aj)) < 3 {
		goto L
	}
	Fn3743(m, l1)
	a = m.M
L:
	Fn598(m, b+1024, l1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Fn599(m, b+1008, l1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 37
	F = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[22])))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = base.I64_extend_i32_u(n)
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = F
	aC = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	if ak != 1 {
		goto M
	}
	if n != 1 {
		goto b
	}
	if base.F64_eq(aC, F) != 0 {
		goto f
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = e
	a5 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))) = uint8(a5)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[22]))) = -4615739258092021350
g:
	dA = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))) = dA
	am = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[25]))) = uint8(am)
	if uint32(base.I32_wrap_i64(am)) < 3 {
		goto N
	}
	Fn3743(m, l1)
	a = m.M
N:
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = e
	dB = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 37
	an = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))) = uint8(an)
	if uint32(base.I32_wrap_i64(an)) < 3 {
		goto c
	}
	Fn3743(m, l1)
	a = m.M
	goto c
K:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = b0
	aY = Fn3820(m, b+688, b+672)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY != 1 {
		goto c
	}
	goto o
f:
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 37
	G = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[26])))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = base.I64_extend_i32_u(o)
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = G
	aD = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	al = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	if al != 1 {
		goto O
	}
	if o != 1 {
		goto b
	}
	if base.F64_ne(aD, G) != 0 {
		goto b
	}
	goto g
M:
	J = base.I32_wrap_i64(ak)
	if J&-129 != 67 {
		goto P
	}
	if n&127 == 67 {
		goto Q
	}
P:
	if J != n {
		goto b
	}
	if base.I32_trunc_sat_f64_u(aC) == base.I32_trunc_sat_f64_u(F) {
		goto f
	}
	goto b
Q:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = b5
	a3 = Fn3807(m, b+624, b+608)
	a = m.M
	if a3 == 0 {
		goto b
	}
	goto f
O:
	K = base.I32_wrap_i64(al)
	if K&-129 != 67 {
		goto R
	}
	if o&127 == 67 {
		goto S
	}
R:
	if K != o {
		goto b
	}
	if base.I32_trunc_sat_f64_u(aD) != base.I32_trunc_sat_f64_u(G) {
		goto b
	}
	goto g
S:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b9
	a4 = Fn3807(m, b+592, b+576)
	a = m.M
	if a4 != 0 {
		goto g
	}
	goto b
m:
	cj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ck
	Fn3826(m, b+3168, b+480, 89968, 1145168)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ar
	aF = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = aF
	x = base.I32_trunc_sat_f64_u(aF)
	j = base.I32_wrap_i64(ar)
	if j != 7 {
		goto T
	}
	if x == 0 {
		goto h
	}
T:
	as = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = as
	aG = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = aG
	if as != 7 {
		goto i
	}
	if base.I32_trunc_sat_f64_u(aG) == 0 {
		goto U
	}
i:
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = co
	Fn596(m, b+3168, b+464, b+448)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cq
	Fn3826(m, b+3168, b+432, 5336, 1145240)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = at
	aH = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = aH
	if base.I32_wrap_i64(at) != 7 {
		goto i
	}
	if base.I32_trunc_sat_f64_u(aH) != 0 {
		goto i
	}
U:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))))
	if bd != 1 {
		goto V
	}
	dF = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[29])))
	if base.F64_eq(dF, float64(0)) != 0 {
		goto h
	}
V:
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = e
	au = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[16]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = au
	aI = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[17])))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = aI
	if au != 7 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 2
	O = base.I32_trunc_sat_f64_u(aI)
	if O != 0 {
		goto W
	}
	aJ = float64(1)
X:
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = aJ
	if O != 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = e
	P = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(P<<1)+uint32(_consts[5]))))
	y = P * 12
	p = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[6])))
	be = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[7])))
	if uint32(be) <= uint32(p) {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[6]))) = p + Q
	bf = *(*int32)(unsafe.Add(a, _consts[8]))
	bg = 72
	*(*uint8)(unsafe.Add(a, uint32(bf+int32(uint32(p)>>4)))) = uint8(bg)
	k = p
Z:
	bi = 0
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	q = R + k
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bi
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 4
	S = k + 16
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	base.MemoryFill(m, R+S, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(i+k))) = 0
	aK = base.F64_convert_i32_u(k)
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = aK
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 72
	bj = 72
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[16]))) = uint8(bj)
	Fn3743(m, l1)
	a = m.M
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cs
p:
	dG = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	r = i + x
	T = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	ct = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1016)))
	bk = base.B2i32(j != 72)
	f = float64(0)
q:
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = f
	if j != 72 {
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 1
	bl = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(bl)
ab:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if cw != 1 {
		goto r
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	if cx != 1 {
		goto r
	}
	dH = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	dI = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	if base.F64_lt(dH, dI) != 0 {
		goto s
	}
h:
	D = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[31]))))
	if D == 7 {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 2
	dN = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[32])))
	aO = dN
ad:
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = D
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	do = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ds
	Fn2479(m, b+3168, b+48, b+32, b+16, b)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
ae:
	bH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bH == 0 {
		goto af
	}
	dt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = du
ag:
	m.G0 = b + 3184
	return
n:
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = e
	goto m
W:
	aJ = float64(0)
	goto X
Y:
	bh = Fn3716(m, Q, 72)
	a = m.M
	k = bh
	goto Z
aa:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cv
	Fn2475(m, b+1072, b+416)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto ab
s:
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = f
	if j != 72 {
		goto ah
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto t
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto t
	}
	g = base.I32_trunc_sat_f64_u(f)
ai:
	if 2147483646 < uint32(g) {
		goto u
	}
	if base.F64_ne(f, base.F64_convert_i32_u(g)) != 0 {
		goto u
	}
	bp = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(bp) <= uint32(g) {
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(bq) <= uint32(g) {
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(r)+4))
	h = *(*int64)(unsafe.Add(a, uint32(i+br+g<<3)))
	if h == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(h) {
		goto aj
	}
	H = base.F64_reinterpret_i64(h)
	C = 1
v:
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = H
j:
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cY
	Fn2482(m, b+880, b+256, b+240)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 2
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+888))
	dL = *(*float64)(unsafe.Add(a, uint32(b)+880))
	W = base.B2i32(cZ == 1) & base.F64_eq(dL, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(W)
	if W != 1 {
		goto w
	}
	if ct != 72 {
		goto ak
	}
	bx = *(*int32)(unsafe.Add(a, uint32(i+base.I32_trunc_sat_f64_u(dG))+12))
	if bx == 0 {
		goto al
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c1
	Fn3826(m, b+992, b+160, 88560, 1145312)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c7
	Fn2474(m, b+3168, b+144, b+128, b+112)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
am:
	dM = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	dd = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dd
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = dM
	f = base.F64_add(f, float64(1))
	goto q
r:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cB
	bn = Fn3820(m, b+400, b+384)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn != -1 {
		goto h
	}
	goto s
ah:
	if j&-129 != 67 {
		goto an
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cM
	Fn1689(m, b+3168, b+336, b+320)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cO
	goto j
t:
	if base.F64_gt(f, float64(0)) != 0 {
		goto ao
	}
	U = 0
ap:
	g = U
	goto ai
ao:
	U = -1
	goto ap
u:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cI
	Fn2481(m, b+1040, b+304, b+288)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto j
d:
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(x)
	av = 72
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = av
	cD = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cD
	Fn2167(m, b+3168, b+272, g)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	dK = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	H = dK
	C = cE
	goto v
aj:
	if h&4398046511104 == 0 {
		goto aq
	}
	V = b + 3168
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(V))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
	cC = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	dJ = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	aL = dJ
	B = cC
ar:
	if base.I32_wrap_i64(B) != 0 {
		H = aL
		C = B
		goto v
	}
	goto d
aq:
	aL = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	B = int64(uint64(h)>>43) & 255
	goto ar
an:
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cS
	Fn2481(m, b+3168, b+368, b+352)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cU
	goto j
w:
	f = base.F64_add(f, float64(1))
	goto q
ak:
	de = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = df
	Fn3826(m, b+976, b+224, 88560, 1672784)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dl
	Fn2474(m, b+3168, b+208, b+192, b+176)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dn
	goto w
al:
	X = 72
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(T<<1)+uint32(_consts[5]))))
	z = T * 12
	s = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[6])))
	bA = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[7])))
	if uint32(bA) <= uint32(s) {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[6]))) = s + Y
	bB = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(bB+int32(uint32(s)>>4)))) = uint8(X)
	l = s
at:
	t = i + l
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = l + 16
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = Z
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c9
	Fn3788(m, l, Z, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(l)
	aw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aw
	da = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dc
	Fn1784(m, b+3168, b+80, b+64)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto am
as:
	bC = Fn3716(m, Y, X)
	a = m.M
	l = bC
	goto at
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 2
	aM = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[32])))
	aa = base.I32_trunc_sat_f64_u(aM)
	if aa != 0 {
		goto au
	}
	aN = float64(0)
av:
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = aN
	if aa == 0 {
		goto ae
	}
	aO = aM
	goto ad
au:
	aN = float64(1)
	goto av
af:
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ax
	*(*int64)(unsafe.Add(a, uint32(l0))) = ax
	goto ag
}
func Fn718(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var by, b, bz, bA, f, w, x, r, i, bB, bC, bD, bE, d, bF, j int32
	var y, z, bG, A, bH, B, C, bI, bJ, D, bK, E, bL, g, c, F int32
	var G, bM, H, bN, I, J, K, bO, bP, bQ, bR, bS, bT, bU, bV, bW int32
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, L, N, O, b8, P int32
	var Q, R, S, b9, T, k, ca, cb, U, cc, cd, ce, cf, cg, V, W int32
	var ch, X, ci, cj, Y, Z, ck, aa, cl, ab, ac, cm, ad, ae, af, ag int32
	var s, l, cn, co, cp, h, n, ah, cq, cr, cs, ct, ai, aj, cu, ak int32
	var al, cv, am, cw, an, cx, ao, ap, cy, aq, cz, ar, cA, cB, cC, cD int32
	var cE int32
	var e, as, at, au, o, cF, av, aw, ax, ay, az, aA, aB, aC, aD, aE int64
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU int64
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int64
	var bb, bc, bd, cG, cH, be, bf, cI, bg, bh, cJ, cK, cL, cM, cN, t int64
	var cO, cP, cQ, bi, cR, cS, cT, bj, cU, cV, bk, bl, bm, cW, cX, cY int64
	var cZ, c0, c1, c2, c3, c4, bn, c5, c6, c7, c8, c9, da, db, dc, dd int64
	var de, df, bo, dg, dh, di, dj, dk, dl, dm, p, dn, do, bp, dp, dq int64
	var q, dr, ds, dt, du, bq, u, dv, br, dw, dx, dy, dz, dA, dB, bs int64
	var dC, dD, dE, dF, bt, dG, dH, dI, dJ, dK, dL, bu int64
	var dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1 float64
	var d2, d3, v, bv, d4, d5, bw, bx, d6, d7, d8, d9, ea, eb float64
	by = m.G0
	b = by - 3344
	m.G0 = b
	if 33030144 <= uint32(b+1296) {
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bz-(b+1296)) < 131073 {
		goto b
	}
	Fn1437(m, b+1296)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = e
	f = *(*int32)(unsafe.Add(a, _consts[33]))
	w = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[5]))))
	r = w * 12
	i = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[6])))
	bB = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[7])))
	if uint32(bB) <= uint32(i) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[6]))) = i + x
	bC = *(*int32)(unsafe.Add(a, _consts[8]))
	bD = 37
	*(*uint8)(unsafe.Add(a, uint32(bC+int32(uint32(i)>>4)))) = uint8(bD)
	d = i
f:
	bF = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bF+d))) = l1
	j = d + 32
	y = 0
g:
	z = 0
	bG = *(*int32)(unsafe.Add(a, _consts[1]))
	A = bG + j
	*(*uint8)(unsafe.Add(a, uint32(A+-16))) = uint8(z)
	as = 0
	*(*int64)(unsafe.Add(a, uint32(A+-24))) = as
	bH = *(*int32)(unsafe.Add(a, _consts[1]))
	B = bH + j
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(z)
	*(*int64)(unsafe.Add(a, uint32(B+-8))) = as
	C = y + 2
	if 26 != C {
		j = j + 32
		y = C
		goto g
	}
	bI = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bI+d)+4)) = 26
	bJ = 0
	D = Fn3694(m, bJ, 6)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, _consts[1]))
	E = D + bK
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(E))) = f + 1370
	bL = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	c = d + g
	F = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+208)) = uint8(F)
	*(*float64)(unsafe.Add(a, uint32(c)+200)) = base.F64_convert_i32_u(D)
	Fn3743(m, d)
	a = m.M
	G = Fn3694(m, bL, F)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, _consts[1]))
	H = G + bM
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(H))) = f + 1379
	bN = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+336)) = uint8(bN)
	*(*float64)(unsafe.Add(a, uint32(c)+328)) = base.F64_convert_i32_u(G)
	Fn3743(m, d)
	a = m.M
	at = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = at
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(I)
	J = *(*int32)(unsafe.Add(a, uint32(g+I)))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(J)
	K = g + J
	au = int64(*(*uint8)(unsafe.Add(a, uint32(K)+144)))
	dM = *(*float64)(unsafe.Add(a, uint32(K)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = dM
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = o
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cF
	Fn2485(m, b+1280, b+784, b+768)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	av = 4680522043395932160
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = av
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aw
	Fn2231(m, b+1120, b+752)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	dN = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*uint8)(unsafe.Add(a, uint32(c)+320)) = uint8(ax)
	*(*float64)(unsafe.Add(a, uint32(c)+312)) = dN
	if uint32(base.I32_wrap_i64(ax)) < 3 {
		goto h
	}
	Fn3743(m, d)
	a = m.M
h:
	ay = 4680524242419187712
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ay
	az = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = az
	Fn2231(m, b+1120, b+736)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	dO = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*uint8)(unsafe.Add(a, uint32(c)+144)) = uint8(aA)
	*(*float64)(unsafe.Add(a, uint32(c)+136)) = dO
	if uint32(base.I32_wrap_i64(aA)) < 3 {
		goto i
	}
	Fn3743(m, d)
	a = m.M
i:
	aB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aB
	aC = 4680525341930815488
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aB
	Fn2231(m, b+1216, b+720)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	dP = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = dP
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(aD)
	if uint32(base.I32_wrap_i64(aD)) < 3 {
		goto j
	}
	Fn3743(m, d)
	a = m.M
j:
	aE = 4680526991198257152
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aE
	aF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aF
	Fn2231(m, b+1120, b+704)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	dQ = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aG)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = dQ
	if uint32(base.I32_wrap_i64(aG)) < 3 {
		goto k
	}
	Fn3743(m, d)
	a = m.M
k:
	aH = 4680528640465698816
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aH
	aI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aI
	Fn2231(m, b+1120, b+688)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	dR = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(aJ)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = dR
	if uint32(base.I32_wrap_i64(aJ)) < 3 {
		goto l
	}
	Fn3743(m, d)
	a = m.M
l:
	aK = 4680530289733140480
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aK
	aL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aL
	Fn2231(m, b+1120, b+672)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	dS = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*uint8)(unsafe.Add(a, uint32(c)+176)) = uint8(aM)
	*(*float64)(unsafe.Add(a, uint32(c)+168)) = dS
	if uint32(base.I32_wrap_i64(aM)) < 3 {
		goto m
	}
	Fn3743(m, d)
	a = m.M
m:
	aN = 4680531939000582144
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aN
	aO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aO
	Fn2231(m, b+1120, b+656)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	dT = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*uint8)(unsafe.Add(a, uint32(c)+160)) = uint8(aP)
	*(*float64)(unsafe.Add(a, uint32(c)+152)) = dT
	if uint32(base.I32_wrap_i64(aP)) < 3 {
		goto n
	}
	Fn3743(m, d)
	a = m.M
n:
	aQ = 4680533588268023808
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aQ
	aR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aR
	Fn2231(m, b+1120, b+640)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	dU = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*uint8)(unsafe.Add(a, uint32(c)+192)) = uint8(aS)
	*(*float64)(unsafe.Add(a, uint32(c)+184)) = dU
	if uint32(base.I32_wrap_i64(aS)) < 3 {
		goto o
	}
	Fn3743(m, d)
	a = m.M
o:
	aT = 4680535237535465472
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aT
	aU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aU
	Fn2231(m, b+1120, b+624)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	dV = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(aV)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = dV
	if uint32(base.I32_wrap_i64(aV)) < 3 {
		goto p
	}
	Fn3743(m, d)
	a = m.M
p:
	aW = 4680536886802907136
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aW
	aX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aX
	Fn2231(m, b+1120, b+608)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	dW = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(aY)
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = dW
	if uint32(base.I32_wrap_i64(aY)) < 3 {
		goto q
	}
	Fn3743(m, d)
	a = m.M
q:
	aZ = 4680538536070348800
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aZ
	a0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a0
	Fn2231(m, b+1120, b+592)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	dX = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*uint8)(unsafe.Add(a, uint32(c)+224)) = uint8(a1)
	*(*float64)(unsafe.Add(a, uint32(c)+216)) = dX
	if uint32(base.I32_wrap_i64(a1)) < 3 {
		goto r
	}
	Fn3743(m, d)
	a = m.M
r:
	a2 = 4680539635581976576
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = a2
	a3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a3
	Fn2231(m, b+1120, b+576)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	dY = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*uint8)(unsafe.Add(a, uint32(c)+240)) = uint8(a4)
	*(*float64)(unsafe.Add(a, uint32(c)+232)) = dY
	if uint32(base.I32_wrap_i64(a4)) < 3 {
		goto s
	}
	Fn3743(m, d)
	a = m.M
s:
	a5 = 4680540735093604352
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = a5
	a6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a6
	Fn2231(m, b+1120, b+560)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	dZ = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(a7)
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = dZ
	if uint32(base.I32_wrap_i64(a7)) < 3 {
		goto t
	}
	Fn3743(m, d)
	a = m.M
t:
	a8 = 4680542384361046016
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = a8
	a9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a9
	Fn2231(m, b+1120, b+544)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	d0 = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(ba)
	*(*float64)(unsafe.Add(a, uint32(c)+120)) = d0
	if uint32(base.I32_wrap_i64(ba)) < 3 {
		goto u
	}
	Fn3743(m, d)
	a = m.M
u:
	bb = 4680625947244756992
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bb
	bc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bc
	Fn2231(m, b+1120, b+528)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	d1 = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(bd)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = d1
	if uint32(base.I32_wrap_i64(bd)) < 3 {
		goto v
	}
	Fn3743(m, d)
	a = m.M
v:
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cH
	Fn3826(m, b+1264, b+512, 89232, 1464344)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	d2 = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	be = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*uint8)(unsafe.Add(a, uint32(c)+256)) = uint8(be)
	*(*float64)(unsafe.Add(a, uint32(c)+248)) = d2
	if uint32(base.I32_wrap_i64(be)) < 3 {
		goto w
	}
	Fn3743(m, d)
	a = m.M
w:
	b5 = Fn1840(m)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(b5)
	bf = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bf
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cI
	Fn3826(m, b+1120, b+496, 84000, 1078712)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	d3 = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*uint8)(unsafe.Add(a, uint32(c)+272)) = uint8(bg)
	*(*float64)(unsafe.Add(a, uint32(c)+264)) = d3
	if uint32(base.I32_wrap_i64(bg)) < 3 {
		goto x
	}
	Fn3743(m, d)
	a = m.M
x:
	L = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+352)) = uint8(L)
	*(*int64)(unsafe.Add(a, uint32(c)+344)) = 4679814507663458304
	Fn3743(m, d)
	a = m.M
	N = 0
	O = Fn3694(m, N, L)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, _consts[1]))
	P = O + b8
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(P))) = f + 1385
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 6
	v = base.F64_convert_i32_u(O)
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = v
	Q = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+400)) = uint8(Q)
	*(*float64)(unsafe.Add(a, uint32(c)+392)) = v
	Fn3743(m, d)
	a = m.M
	R = 0
	S = Fn3694(m, R, Q)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, _consts[1]))
	T = S + b9
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(T))) = f + 1386
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 6
	bv = base.F64_convert_i32_u(S)
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = bv
	Fn1521(m, b+1248, 2)
	a = m.M
	d4 = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	k = g + base.I32_trunc_sat_f64_u(d4)
	ca = 6
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(ca)
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = bv
	cb = 1
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(cb)
	U = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[35])))
	if U != 0 {
		goto y
	}
	cc = Fn3794(m, 204360)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(cc)
	bh = 72
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bh
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cL
	Fn2030(m, b+1120, b+480, 1078784, b+464)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
z:
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cN
	Fn1521(m, b+1120, 2)
	a = m.M
	t = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = t
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cO
	d5 = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	*(*uint8)(unsafe.Add(a, uint32(c)+304)) = uint8(t)
	*(*float64)(unsafe.Add(a, uint32(c)+296)) = d5
	if uint32(base.I32_wrap_i64(t)) < 3 {
		goto A
	}
	Fn3743(m, d)
	a = m.M
A:
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cQ
	Fn3826(m, b+1120, b+448, 86072, 1078856)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bi
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cR
	if base.I32_wrap_i64(bi) != 6 {
		goto B
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cT
	Fn1937(m, b+848, b+352)
	a = m.M
	bj = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if 1 < uint64(bj+-1) {
		goto C
	}
	bw = *(*float64)(unsafe.Add(a, uint32(b)+848))
	bx = float64(0)
	if base.F64_gt(bw, bx)|base.F64_lt(bw, bx) == 1 {
		goto c
	}
d:
	ab = 0
	ac = Fn3694(m, ab, 6)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, _consts[1]))
	ad = ac + cm
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(ad))) = f + 1375
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_convert_i32_u(ac)
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	af = 72
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(ae<<1)+uint32(_consts[5]))))
	s = ae * 12
	l = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[6])))
	cn = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[7])))
	if uint32(cn) <= uint32(l) {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[6]))) = l + ag
	co = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(co+int32(uint32(l)>>4)))) = uint8(af)
	h = l
E:
	n = g + h
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = h + 16
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = ah
	de = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = df
	Fn3788(m, h, ah, b+240)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(h)
	bo = 72
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bo
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dk
	Fn1786(m, b+1232, b+224, b+208, b+192)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
F:
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dm
G:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = p
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = p
	Fn2485(m, b+1120, b+176, b+160)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	d6 = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*uint8)(unsafe.Add(a, uint32(c)+384)) = uint8(bp)
	*(*float64)(unsafe.Add(a, uint32(c)+376)) = d6
	if uint32(base.I32_wrap_i64(bp)) < 3 {
		goto H
	}
	Fn3743(m, d)
	a = m.M
H:
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = v
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dq
	Fn719(m, b+1248, d, b+144)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = du
	Fn2474(m, b+1120, b+128, b+112, b+96)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	d7 = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*uint8)(unsafe.Add(a, uint32(c)+416)) = uint8(bq)
	*(*float64)(unsafe.Add(a, uint32(c)+408)) = d7
	if uint32(base.I32_wrap_i64(bq)) < 3 {
		goto I
	}
	Fn3743(m, d)
	a = m.M
I:
	Fn1521(m, b+1120, 2)
	a = m.M
	u = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = u
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dv
	d8 = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	*(*uint8)(unsafe.Add(a, uint32(c)+368)) = uint8(u)
	*(*float64)(unsafe.Add(a, uint32(c)+360)) = d8
	if uint32(base.I32_wrap_i64(u)) < 3 {
		goto J
	}
	Fn3743(m, d)
	a = m.M
J:
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 37
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(ai)
	aj = g + ai
	br = int64(*(*uint8)(unsafe.Add(a, uint32(aj)+16)))
	d9 = *(*float64)(unsafe.Add(a, uint32(aj)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = br
	if br == 0 {
		goto K
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dz
	Fn1569(m, b+1120, b+80, 86208, b+64, 1465856, 1)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 37
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(ak)
	al = g + ak
	bs = int64(*(*uint8)(unsafe.Add(a, uint32(al)+16)))
	ea = *(*float64)(unsafe.Add(a, uint32(al)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bs
	cv = 0
	am = Fn3694(m, cv, 6)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, _consts[1]))
	an = am + cw
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(an))) = f + 1387
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_convert_i32_u(am)
	if bs == 0 {
		goto L
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dF
	Fn1569(m, b+1200, b+48, 204384, b+32, 1469600, 1)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 37
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(ao)
	ap = g + ao
	bt = int64(*(*uint8)(unsafe.Add(a, uint32(ap)+16)))
	eb = *(*float64)(unsafe.Add(a, uint32(ap)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bt
	cy = 0
	aq = Fn3694(m, cy, 6)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, _consts[1]))
	ar = aq + cz
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(ar))) = f + 1388
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_convert_i32_u(aq)
	if bt == 0 {
		goto M
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b))) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dJ
	Fn1569(m, b+1120, b+16, 205200, b, 1469816, 1)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cB == 0 {
		goto N
	}
	dK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dL
O:
	m.G0 = b + 3344
	return
a:
	return
e:
	bE = Fn3716(m, x, 37)
	a = m.M
	d = bE
	goto f
y:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(U)
	goto z
B:
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c4
	Fn3826(m, b+1152, b+432, 86128, 1693736)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	Y = 0
	Z = Fn3694(m, Y, 6)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, _consts[1]))
	aa = Z + ck
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(aa))) = f + 1375
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_convert_i32_u(Z)
	bn = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bn
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = db
	Fn2479(m, b+1120, b+416, b+400, b+384, b+368)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dd
	goto G
c:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bk
	Fn3826(m, b+1184, b+320, 86128, 1464416)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	V = 0
	W = Fn3694(m, V, 6)
	a = m.M
	ch = *(*int32)(unsafe.Add(a, _consts[1]))
	X = W + ch
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(X))) = f + 1375
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_convert_i32_u(W)
	bm = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bm
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c2
	Fn2479(m, b+1232, b+304, b+288, b+272, b+256)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto F
C:
	if bj == 0 {
		goto d
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cV
	cf = Fn3700(m, b+336)
	a = m.M
	if cf == 0 {
		goto d
	}
	goto c
D:
	cp = Fn3716(m, ag, af)
	a = m.M
	h = cp
	goto E
M:
	Fn3714(m, 42, 85048)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn3714(m, 42, 85048)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn3714(m, 42, 85048)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	bu = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bu
	*(*int64)(unsafe.Add(a, uint32(l0))) = bu
	goto O
}
func Fn1091(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var cq, b, cr, cs, af, d, y, ct, cu, cv, cw, ag, ah, ai, cx, cy int32
	var cz, cA, cB, cC, cD, cE, aj, ak, cF, al, cG, z, am, an, cH, ao int32
	var cI, A, ap, aq, cJ, ar, cK, B, as, at, cL, au, cM, C, av, aw int32
	var cN, ax, cO, D, ay, az, cP, cQ, cR, aA, aB, cS, aC, cT, E, aD int32
	var aE, cU, aF, cV, F, aG, aH, cW, aI, cX, G, aJ, aK, cY, aL, cZ int32
	var H, aM, aN, c0, aO, c1, I, aP, aQ, c2, c3, aR, aS, aT, J, x int32
	var c4, c5, c6, e, v, aU, c7, c8, c9, da, aV, aW, db, aX, dc, K int32
	var aY, aZ, dd, a0, de, L, a1, a2, df, a3, dg, N, a4, a5, dh, a6 int32
	var di, O, a7, a8, dj int32
	var c, dk, dl, dm, dn, do, dp, dq, dr, a9, ds, dt, ba, du, dv, dw int64
	var dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, bb, dI, dJ, bc, bd int64
	var dK, dL, dM, be, bf, bg, bh, bi, bj, P, bk, bl, bm, bn, bo, Q int64
	var bp, bq, br, bs, bt, R, bu, bv, bw, S, bx, by, bz, T, dN, dO int64
	var dP, dQ, dR, dS, dT, dU, dV, dW, dX, bA, bB, bC, bD, bE, bF, U int64
	var bG, bH, bI, bJ, bK, V, bL, bM, bN, bO, bP, W, bQ, bR, bS, X int64
	var bT, bU, bV, Y, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9 int64
	var ea, eb, ec, ed, ee, ef, eg, eh, bW, ei, ej, ek, el, em, en, eo int64
	var ep, eq, er, es, et, eu, ev, bX, bY, ew, ex, bZ, b0, b1, b2, b3 int64
	var b4, Z, b5, b6, b7, b8, b9, aa, ca, cb, cc, ab, cd, ce, cf, ac int64
	var ey, ez, eA, eB, eC, eD, cg int64
	var ad, ch, eE, eF, u, ci, ae, cj, eG, ck, cl, w, cm, cn, co, cp float64
	var eH, f, g, h, i, j, eI, k, l, n, o, p, eJ, eK, eL, q float64
	var r, s, t float64
	cq = m.G0
	b = cq - 3056
	m.G0 = b
	if 33030144 <= uint32(b+992) {
		goto k
	}
	cr = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cr-(b+992)) < 131073 {
		goto k
	}
	Fn1437(m, b+992)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
k:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	d = af + l1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3008)))
	ad = *(*float64)(unsafe.Add(a, uint32(d)+3000))
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = base.I64_extend_i32_u(y) & 255
	if 1 < uint32((y+-1)&255) {
		goto U
	}
	ch = float64(0)
	if base.F64_gt(ad, ch)|base.F64_lt(ad, ch) == 1 {
		goto l
	}
b:
	cg = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cg
	*(*int64)(unsafe.Add(a, uint32(l0))) = cg
	m.G0 = b + 3056
	return
a:
	return
l:
	dm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dm != 1 {
		goto m
	}
	dn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dn != 1 {
		goto m
	}
	eE = *(*float64)(unsafe.Add(a, uint32(l3)))
	eF = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_le(eE, eF) == 0 {
		goto n
	}
	goto b
U:
	if y&255 == 0 {
		goto b
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dl
	ct = Fn3700(m, b+576)
	a = m.M
	if ct == 0 {
		goto b
	}
	goto l
n:
	a9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if a9 == 1 {
		ag = l4
		goto V
	}
	ds = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dt
	Fn1533(m, b+3040, b+528)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	ag = b + 3040
V:
	u = *(*float64)(unsafe.Add(a, uint32(ag)))
	if base.F64_lt(base.F64_abs(u), float64(9.223372036854776e+18)) == 0 {
		goto W
	}
	ai = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(u))
X:
	eG = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 195
	ck = float64(154632)
	if base.F64_ne(eG, base.F64_convert_i32_u(ai&738197653)) != 0 {
		goto Y
	}
	cl = float64(157920)
Z:
	if a9 != 1 {
		goto aa
	}
	w = cl
ab:
	*(*float64)(unsafe.Add(a, uint32(l4))) = w
	ba = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(ba+-1) {
		goto ac
	}
	cm = *(*float64)(unsafe.Add(a, uint32(l5)))
	cn = float64(0)
	if base.F64_gt(cm, cn)|base.F64_lt(cm, cn) == 1 {
		goto o
	}
p:
	eu = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eu
	ev = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ev
	Fn3826(m, b+976, b+64, 84560, 1210832)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bX
	Fn3826(m, b+944, b+48, 134352, 1210904)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(l1)
	ew = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ex
	bZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bZ
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2992)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3136)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = -536561674200128
	q = *(*float64)(unsafe.Add(a, uint32(d)+2984))
	r = *(*float64)(unsafe.Add(a, uint32(d)+3128))
	s = *(*float64)(unsafe.Add(a, uint32(l2)))
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	b1 = b0 + -1
	if 3 < uint64(b1) {
		goto c
	}
	switch base.I32_wrap_i64(b1) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto ad
	}
	b2 = base.I64_reinterpret_f64(s)
	if 18444492273895866367 < uint64(b2) {
		goto ae
	}
	b3 = b2
af:
	Z = b3
q:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = Z
	t = *(*float64)(unsafe.Add(a, uint32(l3)))
	b5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	b6 = b5 + -1
	if 3 < uint64(b6) {
		goto d
	}
	switch base.I32_wrap_i64(b6) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto ag
	}
	b7 = base.I64_reinterpret_f64(t)
	if 18444492273895866367 < uint64(b7) {
		goto ah
	}
	b8 = b7
ai:
	aa = b8
r:
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aa
	switch aV + -1 {
	case 0:
		goto aj
	default:
	case 3:
		goto ak
	}
al:
	ab = base.I64_extend_i32_u(aV)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(q)) | -2251799813685248
s:
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ab
	switch aW + -1 {
	case 0:
		goto am
	default:
	case 3:
		goto an
	}
ao:
	ac = base.I64_extend_i32_u(aW)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(r)) | -2251799813685248
t:
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ac
	ey = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b))) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(w)) | -536561674354688
	Fn2523(m, b+3040, b+32, b+16, b, 6, b+592)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	goto b
m:
	do = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dr
	cu = Fn3820(m, b+560, b+544)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if cu < 1 {
		goto b
	}
	goto n
W:
	if 9218868437227405311 < base.I64_reinterpret_f64(u)&9223372036854775807 {
		ah = 0
		goto ap
	}
	ci = float64(4.294967296e+09)
	ae = base.F64_copysign(base.F64_sub(u, base.F64_mul(base.F64_trunc(base.F64_mul(u, float64(2.3283064365386963e-10))), ci)), u)
	if base.F64_lt(ae, float64(0)) != 0 {
		goto aq
	}
	cj = ae
ar:
	ah = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cj))
ap:
	ai = ah
	goto X
aq:
	cj = base.F64_add(ae, ci)
	goto ar
Y:
	cl = ck
	goto Z
aa:
	w = ck
	goto ab
o:
	dw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dz
	Fn3826(m, b+960, b+496, 144600, 1210400)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dB
	dC = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dC
	dD = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dD
	Fn3826(m, b+928, b+480, 84560, 1210472)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dF
	Fn3826(m, b+912, b+464, 134352, 1210544)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if cB != 6 {
		goto as
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dH
	Fn1937(m, b+816, b+368)
	a = m.M
	bb = *(*int64)(unsafe.Add(a, uint32(b)+824))
	if 1 < uint64(bb+-1) {
		goto at
	}
	co = *(*float64)(unsafe.Add(a, uint32(b)+816))
	cp = float64(0)
	if base.F64_gt(co, cp)|base.F64_lt(co, cp) == 1 {
		goto u
	}
v:
	d4 = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d4
	d5 = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d5
	Fn3826(m, b+880, b+256, 84560, 1210760)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	d6 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2992)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = d6
	eJ = *(*float64)(unsafe.Add(a, uint32(d)+2984))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = eJ
	d7 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3136)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = d7
	eK = *(*float64)(unsafe.Add(a, uint32(d)+3128))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = eK
	aR = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	aS = 72
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(aR<<1)+uint32(_consts[5]))))
	J = aR * 12
	x = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[6])))
	c4 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[7])))
	if uint32(c4) <= uint32(x) {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[6]))) = x + aT
	c5 = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(c5+int32(uint32(x)>>4)))) = uint8(aS)
	e = x
av:
	v = af + e
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = -536561674200128
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = e + 16
	aU = 1
	*(*int32)(unsafe.Add(a, uint32(v))) = aU
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d9
	Fn3788(m, e, aU, b+240)
	a = m.M
	ea = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eb
	Fn3788(m, e, 2, b+224)
	a = m.M
	ec = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ed
	Fn3788(m, e, 3, b+208)
	a = m.M
	ee = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ef
	Fn3788(m, e, 4, b+192)
	a = m.M
	eg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eh
	Fn3788(m, e, 5, b+176)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+728)) = base.F64_convert_i32_u(e)
	bW = 72
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bW
	ei = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = em
	Fn1786(m, b+3040, b+160, b+144, b+128)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
aw:
	eL = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	en = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = en
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = eL
ax:
	eo = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = et
	Fn2474(m, b+3040, b+112, b+96, b+80)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto b
ac:
	if ba == 0 {
		goto p
	}
	du = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dv
	cx = Fn3700(m, b+512)
	a = m.M
	if cx == 0 {
		goto p
	}
	goto o
as:
	dT = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dU
	Fn3826(m, b+3040, b+448, 86128, 1678040)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dV
	eI = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = eI
	dW = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dW
	dX = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dX
	Fn3826(m, b+3040, b+432, 84560, 1678112)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	bA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bA
	k = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	l = *(*float64)(unsafe.Add(a, uint32(d)+3128))
	n = *(*float64)(unsafe.Add(a, uint32(d)+2984))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3136)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2992)))
	bB = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	bC = bB + -1
	if 3 < uint64(bC) {
		goto e
	}
	switch base.I32_wrap_i64(bC) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto ay
	}
	bD = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(bD) {
		goto az
	}
	bE = bD
aA:
	U = bE
w:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = -536561674200128
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = U
	o = *(*float64)(unsafe.Add(a, uint32(l2)))
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bH = bG + -1
	if 3 < uint64(bH) {
		goto f
	}
	switch base.I32_wrap_i64(bH) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto aB
	}
	bI = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(bI) {
		goto aC
	}
	bJ = bI
aD:
	V = bJ
x:
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = V
	p = *(*float64)(unsafe.Add(a, uint32(l3)))
	bL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bM = bL + -1
	if 3 < uint64(bM) {
		goto g
	}
	switch base.I32_wrap_i64(bM) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto aE
	}
	bN = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(bN) {
		goto aF
	}
	bO = bN
aG:
	W = bO
y:
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = W
	switch aB + -1 {
	case 0:
		goto aH
	default:
	case 3:
		goto aI
	}
aJ:
	X = base.I64_extend_i32_u(aB)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
z:
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = X
	switch aA + -1 {
	case 0:
		goto aK
	default:
	case 3:
		goto aL
	}
aM:
	Y = base.I64_extend_i32_u(aA)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
A:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = Y
	dY = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(w)) | -536561674354688
	Fn2523(m, b+896, b+416, b+400, b+384, 7, b+656)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto ax
u:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bc
	Fn3826(m, b+3040, b+336, 86128, 1210616)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dK
	eH = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = eH
	dL = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dL
	dM = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dM
	Fn3826(m, b+3040, b+320, 84560, 1210688)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	be = 0
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = be
	f = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	g = *(*float64)(unsafe.Add(a, uint32(d)+3128))
	h = *(*float64)(unsafe.Add(a, uint32(d)+2984))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2992)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3136)))
	bf = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	bg = bf + -1
	if 3 < uint64(bg) {
		goto h
	}
	switch base.I32_wrap_i64(bg) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto aN
	}
	bh = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(bh) {
		goto aO
	}
	bi = bh
aP:
	P = bi
B:
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = -536561674200128
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = P
	i = *(*float64)(unsafe.Add(a, uint32(l2)))
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bl = bk + -1
	if 3 < uint64(bl) {
		goto i
	}
	switch base.I32_wrap_i64(bl) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto aQ
	}
	bm = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(bm) {
		goto aR
	}
	bn = bm
aS:
	Q = bn
C:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = Q
	j = *(*float64)(unsafe.Add(a, uint32(l3)))
	bp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bq = bp + -1
	if 3 < uint64(bq) {
		goto j
	}
	switch base.I32_wrap_i64(bq) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto aT
	}
	br = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(br) {
		goto aU
	}
	bs = br
aV:
	R = bs
D:
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = R
	switch aj + -1 {
	case 0:
		goto aW
	default:
	case 3:
		goto aX
	}
aY:
	S = base.I64_extend_i32_u(aj)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
E:
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = S
	switch ak + -1 {
	case 0:
		goto aZ
	default:
	case 3:
		goto a0
	}
a1:
	T = base.I64_extend_i32_u(ak)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
F:
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = T
	dN = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(w)) | -536561674354688
	Fn2523(m, b+3040, b+304, b+288, b+272, 7, b+744)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto aw
at:
	if bb == 0 {
		goto v
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dJ
	cC = Fn3700(m, b+352)
	a = m.M
	if cC == 0 {
		goto v
	}
	goto u
h:
	P = bf<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto B
aN:
	if base.F64_ge(f, float64(0)) == 0 {
		goto a2
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto h
	}
a2:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto G
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto G
	}
	an = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
a3:
	P = base.I64_extend_i32_u(an) | -2212217395085312
	goto B
aO:
	bi = 9221120237041090560
	goto aP
G:
	cF = 0
	al = Fn3694(m, cF, 4)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, _consts[1]))
	z = al + cG
	bj = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(z))) = base.F64_lt(f, float64(0))
	if uint64(bj) < 4294967296 {
		goto a4
	}
	am = 2
a5:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = am
	an = al
	goto a3
a4:
	am = 1
	goto a5
i:
	Q = bk<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto C
aQ:
	if base.F64_ge(i, float64(0)) == 0 {
		goto a6
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto i
	}
a6:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto H
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto H
	}
	aq = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
a7:
	Q = base.I64_extend_i32_u(aq) | -2212217395085312
	goto C
aR:
	bn = 9221120237041090560
	goto aS
H:
	cH = 0
	ao = Fn3694(m, cH, 4)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, _consts[1]))
	A = ao + cI
	bo = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(A))) = base.F64_lt(i, float64(0))
	if uint64(bo) < 4294967296 {
		goto a8
	}
	ap = 2
a9:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = ap
	aq = ao
	goto a7
a8:
	ap = 1
	goto a9
j:
	R = bp<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto D
aT:
	if base.F64_ge(j, float64(0)) == 0 {
		goto ba
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto j
	}
ba:
	if base.F64_ge(j, float64(2.251799813685248e+15)) == 0 {
		goto I
	}
	if base.F64_lt(j, float64(2.251804108652544e+15)) == 0 {
		goto I
	}
	at = base.I32_trunc_sat_f64_u(base.F64_add(j, float64(-2.251799813685248e+15)))
bb:
	R = base.I64_extend_i32_u(at) | -2212217395085312
	goto D
aU:
	bs = 9221120237041090560
	goto aV
I:
	cJ = 0
	ar = Fn3694(m, cJ, 4)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, _consts[1]))
	B = ar + cK
	bt = base.I64_trunc_sat_f64_u(base.F64_abs(j))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(B))) = base.F64_lt(j, float64(0))
	if uint64(bt) < 4294967296 {
		goto bc
	}
	as = 2
bd:
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = as
	at = ar
	goto bb
bc:
	as = 1
	goto bd
aX:
	if base.F64_ge(h, float64(0)) == 0 {
		goto be
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto aY
	}
be:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto J
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto J
	}
	aw = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
bf:
	S = base.I64_extend_i32_u(aw) | -2212217395085312
	goto E
aW:
	bu = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(bu) {
		goto bg
	}
	bv = bu
bh:
	S = bv
	goto E
bg:
	bv = 9221120237041090560
	goto bh
J:
	cL = 0
	au = Fn3694(m, cL, 4)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, _consts[1]))
	C = au + cM
	bw = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = bw
	*(*int32)(unsafe.Add(a, uint32(C))) = base.F64_lt(h, float64(0))
	if uint64(bw) < 4294967296 {
		goto bi
	}
	av = 2
bj:
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = av
	aw = au
	goto bf
bi:
	av = 1
	goto bj
a0:
	if base.F64_ge(g, float64(0)) == 0 {
		goto bk
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto a1
	}
bk:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto K
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto K
	}
	az = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
bl:
	T = base.I64_extend_i32_u(az) | -2212217395085312
	goto F
aZ:
	bx = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(bx) {
		goto bm
	}
	by = bx
bn:
	T = by
	goto F
bm:
	by = 9221120237041090560
	goto bn
K:
	cN = 0
	ax = Fn3694(m, cN, 4)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, _consts[1]))
	D = ax + cO
	bz = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = bz
	*(*int32)(unsafe.Add(a, uint32(D))) = base.F64_lt(g, float64(0))
	if uint64(bz) < 4294967296 {
		goto bo
	}
	ay = 2
bp:
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = ay
	az = ax
	goto bl
bo:
	ay = 1
	goto bp
e:
	U = bB<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto w
ay:
	if base.F64_ge(k, float64(0)) == 0 {
		goto bq
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto e
	}
bq:
	if base.F64_ge(k, float64(2.251799813685248e+15)) == 0 {
		goto L
	}
	if base.F64_lt(k, float64(2.251804108652544e+15)) == 0 {
		goto L
	}
	aE = base.I32_trunc_sat_f64_u(base.F64_add(k, float64(-2.251799813685248e+15)))
br:
	U = base.I64_extend_i32_u(aE) | -2212217395085312
	goto w
az:
	bE = 9221120237041090560
	goto aA
L:
	cS = 0
	aC = Fn3694(m, cS, 4)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, _consts[1]))
	E = aC + cT
	bF = base.I64_trunc_sat_f64_u(base.F64_abs(k))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(E))) = base.F64_lt(k, float64(0))
	if uint64(bF) < 4294967296 {
		goto bs
	}
	aD = 2
bt:
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aD
	aE = aC
	goto br
bs:
	aD = 1
	goto bt
f:
	V = bG<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto x
aB:
	if base.F64_ge(o, float64(0)) == 0 {
		goto bu
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto f
	}
bu:
	if base.F64_ge(o, float64(2.251799813685248e+15)) == 0 {
		goto M
	}
	if base.F64_lt(o, float64(2.251804108652544e+15)) == 0 {
		goto M
	}
	aH = base.I32_trunc_sat_f64_u(base.F64_add(o, float64(-2.251799813685248e+15)))
bv:
	V = base.I64_extend_i32_u(aH) | -2212217395085312
	goto x
aC:
	bJ = 9221120237041090560
	goto aD
M:
	cU = 0
	aF = Fn3694(m, cU, 4)
	a = m.M
	cV = *(*int32)(unsafe.Add(a, _consts[1]))
	F = aF + cV
	bK = base.I64_trunc_sat_f64_u(base.F64_abs(o))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = bK
	*(*int32)(unsafe.Add(a, uint32(F))) = base.F64_lt(o, float64(0))
	if uint64(bK) < 4294967296 {
		goto bw
	}
	aG = 2
bx:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = aG
	aH = aF
	goto bv
bw:
	aG = 1
	goto bx
g:
	W = bL<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto y
aE:
	if base.F64_ge(p, float64(0)) == 0 {
		goto by
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto g
	}
by:
	if base.F64_ge(p, float64(2.251799813685248e+15)) == 0 {
		goto N
	}
	if base.F64_lt(p, float64(2.251804108652544e+15)) == 0 {
		goto N
	}
	aK = base.I32_trunc_sat_f64_u(base.F64_add(p, float64(-2.251799813685248e+15)))
bz:
	W = base.I64_extend_i32_u(aK) | -2212217395085312
	goto y
aF:
	bO = 9221120237041090560
	goto aG
N:
	cW = 0
	aI = Fn3694(m, cW, 4)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, _consts[1]))
	G = aI + cX
	bP = base.I64_trunc_sat_f64_u(base.F64_abs(p))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = bP
	*(*int32)(unsafe.Add(a, uint32(G))) = base.F64_lt(p, float64(0))
	if uint64(bP) < 4294967296 {
		goto bA
	}
	aJ = 2
bB:
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aJ
	aK = aI
	goto bz
bA:
	aJ = 1
	goto bB
aI:
	if base.F64_ge(n, float64(0)) == 0 {
		goto bC
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto aJ
	}
bC:
	if base.F64_ge(n, float64(2.251799813685248e+15)) == 0 {
		goto O
	}
	if base.F64_lt(n, float64(2.251804108652544e+15)) == 0 {
		goto O
	}
	aN = base.I32_trunc_sat_f64_u(base.F64_add(n, float64(-2.251799813685248e+15)))
bD:
	X = base.I64_extend_i32_u(aN) | -2212217395085312
	goto z
aH:
	bQ = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(bQ) {
		goto bE
	}
	bR = bQ
bF:
	X = bR
	goto z
bE:
	bR = 9221120237041090560
	goto bF
O:
	cY = 0
	aL = Fn3694(m, cY, 4)
	a = m.M
	cZ = *(*int32)(unsafe.Add(a, _consts[1]))
	H = aL + cZ
	bS = base.I64_trunc_sat_f64_u(base.F64_abs(n))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = bS
	*(*int32)(unsafe.Add(a, uint32(H))) = base.F64_lt(n, float64(0))
	if uint64(bS) < 4294967296 {
		goto bG
	}
	aM = 2
bH:
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aM
	aN = aL
	goto bD
bG:
	aM = 1
	goto bH
aL:
	if base.F64_ge(l, float64(0)) == 0 {
		goto bI
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto aM
	}
bI:
	if base.F64_ge(l, float64(2.251799813685248e+15)) == 0 {
		goto P
	}
	if base.F64_lt(l, float64(2.251804108652544e+15)) == 0 {
		goto P
	}
	aQ = base.I32_trunc_sat_f64_u(base.F64_add(l, float64(-2.251799813685248e+15)))
bJ:
	Y = base.I64_extend_i32_u(aQ) | -2212217395085312
	goto A
aK:
	bT = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(bT) {
		goto bK
	}
	bU = bT
bL:
	Y = bU
	goto A
bK:
	bU = 9221120237041090560
	goto bL
P:
	c0 = 0
	aO = Fn3694(m, c0, 4)
	a = m.M
	c1 = *(*int32)(unsafe.Add(a, _consts[1]))
	I = aO + c1
	bV = base.I64_trunc_sat_f64_u(base.F64_abs(l))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = bV
	*(*int32)(unsafe.Add(a, uint32(I))) = base.F64_lt(l, float64(0))
	if uint64(bV) < 4294967296 {
		goto bM
	}
	aP = 2
bN:
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = aP
	aQ = aO
	goto bJ
bM:
	aP = 1
	goto bN
au:
	c6 = Fn3716(m, aT, aS)
	a = m.M
	e = c6
	goto av
c:
	Z = b0<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(s)) | -2251799813685248
	goto q
ad:
	if base.F64_ge(s, float64(0)) == 0 {
		goto bO
	}
	if base.F64_lt(s, float64(4.294967296e+09)) != 0 {
		goto c
	}
bO:
	if base.F64_ge(s, float64(2.251799813685248e+15)) == 0 {
		goto Q
	}
	if base.F64_lt(s, float64(2.251804108652544e+15)) == 0 {
		goto Q
	}
	aZ = base.I32_trunc_sat_f64_u(base.F64_add(s, float64(-2.251799813685248e+15)))
bP:
	Z = base.I64_extend_i32_u(aZ) | -2212217395085312
	goto q
ae:
	b3 = 9221120237041090560
	goto af
Q:
	db = 0
	aX = Fn3694(m, db, 4)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, _consts[1]))
	K = aX + dc
	b4 = base.I64_trunc_sat_f64_u(base.F64_abs(s))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = b4
	*(*int32)(unsafe.Add(a, uint32(K))) = base.F64_lt(s, float64(0))
	if uint64(b4) < 4294967296 {
		goto bQ
	}
	aY = 2
bR:
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aY
	aZ = aX
	goto bP
bQ:
	aY = 1
	goto bR
d:
	aa = b5<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(t)) | -2251799813685248
	goto r
ag:
	if base.F64_ge(t, float64(0)) == 0 {
		goto bS
	}
	if base.F64_lt(t, float64(4.294967296e+09)) != 0 {
		goto d
	}
bS:
	if base.F64_ge(t, float64(2.251799813685248e+15)) == 0 {
		goto R
	}
	if base.F64_lt(t, float64(2.251804108652544e+15)) == 0 {
		goto R
	}
	a2 = base.I32_trunc_sat_f64_u(base.F64_add(t, float64(-2.251799813685248e+15)))
bT:
	aa = base.I64_extend_i32_u(a2) | -2212217395085312
	goto r
ah:
	b8 = 9221120237041090560
	goto ai
R:
	dd = 0
	a0 = Fn3694(m, dd, 4)
	a = m.M
	de = *(*int32)(unsafe.Add(a, _consts[1]))
	L = a0 + de
	b9 = base.I64_trunc_sat_f64_u(base.F64_abs(t))
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = b9
	*(*int32)(unsafe.Add(a, uint32(L))) = base.F64_lt(t, float64(0))
	if uint64(b9) < 4294967296 {
		goto bU
	}
	a1 = 2
bV:
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = a1
	a2 = a0
	goto bT
bU:
	a1 = 1
	goto bV
ak:
	if base.F64_ge(q, float64(0)) == 0 {
		goto bW
	}
	if base.F64_lt(q, float64(4.294967296e+09)) != 0 {
		goto al
	}
bW:
	if base.F64_ge(q, float64(2.251799813685248e+15)) == 0 {
		goto S
	}
	if base.F64_lt(q, float64(2.251804108652544e+15)) == 0 {
		goto S
	}
	a5 = base.I32_trunc_sat_f64_u(base.F64_add(q, float64(-2.251799813685248e+15)))
bX:
	ab = base.I64_extend_i32_u(a5) | -2212217395085312
	goto s
aj:
	ca = base.I64_reinterpret_f64(q)
	if 18444492273895866367 < uint64(ca) {
		goto bY
	}
	cb = ca
bZ:
	ab = cb
	goto s
bY:
	cb = 9221120237041090560
	goto bZ
S:
	df = 0
	a3 = Fn3694(m, df, 4)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, _consts[1]))
	N = a3 + dg
	cc = base.I64_trunc_sat_f64_u(base.F64_abs(q))
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = cc
	*(*int32)(unsafe.Add(a, uint32(N))) = base.F64_lt(q, float64(0))
	if uint64(cc) < 4294967296 {
		goto b0
	}
	a4 = 2
b1:
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = a4
	a5 = a3
	goto bX
b0:
	a4 = 1
	goto b1
an:
	if base.F64_ge(r, float64(0)) == 0 {
		goto b2
	}
	if base.F64_lt(r, float64(4.294967296e+09)) != 0 {
		goto ao
	}
b2:
	if base.F64_ge(r, float64(2.251799813685248e+15)) == 0 {
		goto T
	}
	if base.F64_lt(r, float64(2.251804108652544e+15)) == 0 {
		goto T
	}
	a8 = base.I32_trunc_sat_f64_u(base.F64_add(r, float64(-2.251799813685248e+15)))
b3:
	ac = base.I64_extend_i32_u(a8) | -2212217395085312
	goto t
am:
	cd = base.I64_reinterpret_f64(r)
	if 18444492273895866367 < uint64(cd) {
		goto b4
	}
	ce = cd
b5:
	ac = ce
	goto t
b4:
	ce = 9221120237041090560
	goto b5
T:
	dh = 0
	a6 = Fn3694(m, dh, 4)
	a = m.M
	di = *(*int32)(unsafe.Add(a, _consts[1]))
	O = a6 + di
	cf = base.I64_trunc_sat_f64_u(base.F64_abs(r))
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = cf
	*(*int32)(unsafe.Add(a, uint32(O))) = base.F64_lt(r, float64(0))
	if uint64(cf) < 4294967296 {
		goto b6
	}
	a7 = 2
b7:
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = a7
	a8 = a6
	goto b3
b6:
	a7 = 1
	goto b7
}
func Fn1142(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var aM, a, aN, aO, f, e, E, aP, r, aQ, aR, aS, aT, aU, aV, aW int32
	var V, F, W, s, x, X, aX, aY, Y, h, aZ, a0, a1, Z, a2, a3 int32
	var a4, a5, aa, i, a6, a7, a8, ab, a9, ba, bb, bc, ac, ad, bd, be int32
	var ae, af, bf, ag, ah, j, bg, bh, bi, ai, bj, bk, bl, bm, bn, aj int32
	var ak, k, al, G, bo, bp, bq, am, br, bs, bt, bu, an, ao, bv, bw int32
	var c, bx, by, bz, bA, bB, bC, bD, ap, aq, ar, bE, bF, bG, bH, bI int64
	var bJ, H, bK, as, bL, bM, bN, bO, bP, bQ, bR, at, bS, bT, bU, bV int64
	var l, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca int64
	var cb, cc, cd, au, av, ce, aw, cf, cg, ch, ci, cj, n, ck, cl, cm int64
	var cn, co, cp, cq, cr, cs, ct, cu, cv, cw, ax, I, cx, ay, cy, cz int64
	var az, y, aA, cA, cB, cC, cD, cE, cF, aB, cG, cH, cI, cJ, o, cK int64
	var J, aC, cL, cM, z, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX int64
	var cY, cZ, c0, c1, c2, c3, c4, c5, A, c6, c7, c8, p, c9, K, aD int64
	var da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, v, do int64
	var dp, dq, dr, L, ds, dt, du, dv, dw, B, N int64
	var O, aE, dx, C, P, dy, dz, dA, dB, dC, dD, aF, dE, d, dF, dG float64
	var D, aG, dH, aH, dI, aI, g, dJ, t, dK, aJ, dL, Q, R, dM, u float64
	var dN, dO, aK, dP, w, S, q, aL, T, U float64
	aM = m.G0
	a = aM - 3056
	m.G0 = a
	if 33030144 <= uint32(a+976) {
		goto o
	}
	aN = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(aN-(a+976)) < 131073 {
		goto o
	}
	Fn1437(m, a+976)
	b = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
o:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = c
	f = *(*int32)(unsafe.Add(b, _consts[1]))
	e = f + l1
	E = int32(*(*uint8)(unsafe.Add(b, uint32(e)+2240)))
	O = *(*float64)(unsafe.Add(b, uint32(e)+2232))
	*(*float64)(unsafe.Add(b, uint32(a)+3040)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = base.I64_extend_i32_u(E) & 255
	if 1 < uint32((E+-1)&255) {
		goto E
	}
	aE = float64(0)
	if base.F64_gt(O, aE)|base.F64_lt(O, aE) == 1 {
		goto p
	}
q:
	C = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(b, uint32(a)+960)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = 37
	P = *(*float64)(unsafe.Add(b, uint32(e)+2248))
	*(*float64)(unsafe.Add(b, uint32(a)+912)) = P
	r = int32(*(*uint8)(unsafe.Add(b, uint32(e)+2256)))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = base.I64_extend_i32_u(r)
	if r != 72 {
		goto F
	}
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = 1
	aQ = *(*int32)(unsafe.Add(b, uint32(f+base.I32_trunc_sat_f64_u(P))))
	*(*float64)(unsafe.Add(b, uint32(a)+960)) = base.F64_convert_i32_u(aQ)
G:
	bC = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = bD
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+960)) = C
	dy = *(*float64)(unsafe.Add(b, uint32(e)+2264))
	*(*float64)(unsafe.Add(b, uint32(a)+832)) = dy
	ap = 4659149736375222272
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = ap
	aq = 195
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = aq
	ar = int64(*(*uint8)(unsafe.Add(b, uint32(e)+2272)))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = aq
	bE = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = bE
	Fn1888(m, a+3040, a+704, a+688)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	dz = *(*float64)(unsafe.Add(b, uint32(a)+3040))
	bF = int64(*(*uint8)(unsafe.Add(b, uint32(e)+2272)))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = bF
	dA = *(*float64)(unsafe.Add(b, uint32(e)+2264))
	*(*float64)(unsafe.Add(b, uint32(a)+864)) = dA
	if base.F64_eq(dz, float64(0)) != 0 {
		goto H
	}
	bG = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = bH
	Fn3826(m, a+3040, a+656, 3152, 1201976)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
I:
	H = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	dB = *(*float64)(unsafe.Add(b, uint32(a)+3040))
	*(*float64)(unsafe.Add(b, uint32(a)+944)) = dB
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = H
	bK = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = bK
	as = H & 4294967295
	if as != 72 {
		goto J
	}
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = 1
	dC = *(*float64)(unsafe.Add(b, uint32(a)+880))
	aV = *(*int32)(unsafe.Add(b, uint32(f+base.I32_trunc_sat_f64_u(dC))))
	*(*float64)(unsafe.Add(b, uint32(a)+960)) = base.F64_convert_i32_u(aV)
K:
	bP = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = bQ
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = 0
	dD = *(*float64)(unsafe.Add(b, uint32(a)+880))
	V = base.I32_trunc_sat_f64_u(dD)
	F = f + V
	W = base.I32_trunc_sat_f64_u(P)
	s = f + W
	aF = base.F64_convert_i32_u(W)
	dE = *(*float64)(unsafe.Add(b, uint32(a)+896))
	bR = *(*int64)(unsafe.Add(b, uint32(a)+904))
	x = base.I32_wrap_i64(as)
	X = 67
	d = float64(0)
L:
	at = 1
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = at
	if bR != at {
		goto M
	}
	if base.F64_lt(d, dE) != 0 {
		goto r
	}
b:
	aB = *(*int64)(unsafe.Add(b, uint32(a)+904))
	if aB == 1 {
		ae = a + 896
		goto N
	}
	cG = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = cH
	Fn1533(m, a+3040, a+336)
	b = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ae = a + 3040
N:
	dI = *(*float64)(unsafe.Add(b, uint32(ae)))
	aI = base.F64_sub(dI, d)
	if base.F64_ge(aI, float64(1)) != 0 {
		goto O
	}
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+960)) = C
P:
	aL = float64(0)
	L = 0
Q:
	*(*float64)(unsafe.Add(b, uint32(a)+944)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = L
	ds = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = dt
	du = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = du
	dv = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = dv
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = L
	dw = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a))) = dw
	Fn2477(m, a+3040, a+32, a+16, a)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	T = *(*float64)(unsafe.Add(b, uint32(a)+3040))
	B = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*uint8)(unsafe.Add(b, uint32(e)+2240)) = uint8(B)
	*(*float64)(unsafe.Add(b, uint32(e)+2232)) = T
	if uint32(base.I32_wrap_i64(B)) < 3 {
		U = T
		N = B
		goto s
	}
	Fn3743(m, l1)
	b = m.M
	U = T
	N = B
s:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = N
	*(*float64)(unsafe.Add(b, uint32(l0))) = U
	m.G0 = a + 3056
	return
a:
	return
p:
	bz = int64(*(*uint8)(unsafe.Add(b, uint32(e)+2240)))
	dx = *(*float64)(unsafe.Add(b, uint32(e)+2232))
	U = dx
	N = bz
	goto s
E:
	if E&255 == 0 {
		goto q
	}
	bx = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = by
	aP = Fn3700(m, a+736)
	b = m.M
	if aP == 0 {
		goto q
	}
	goto p
F:
	bA = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = bB
	Fn2475(m, a+960, a+720)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto G
H:
	bI = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = bJ
	Fn3826(m, a+3040, a+672, 148600, 1202048)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto I
J:
	bL = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = bM
	Fn2475(m, a+3040, a+640)
	b = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = bO
	goto K
r:
	if r != 72 {
		goto R
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto t
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto t
	}
	h = base.I32_trunc_sat_f64_u(d)
S:
	if 2147483646 < uint32(h) {
		goto u
	}
	if base.F64_ne(d, base.F64_convert_i32_u(h)) != 0 {
		goto u
	}
	aZ = *(*int32)(unsafe.Add(b, uint32(s)))
	if uint32(aZ) <= uint32(h) {
		goto h
	}
	a0 = *(*int32)(unsafe.Add(b, uint32(s)+8))
	if uint32(a0) <= uint32(h) {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(b, uint32(s)+4))
	l = *(*int64)(unsafe.Add(b, uint32(f+a1+h<<3)))
	if l == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(l) {
		goto T
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = l
i:
	av = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = av
	ce = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = ce
	if base.I32_wrap_i64(av) != 0 {
		goto U
	}
	*(*float64)(unsafe.Add(b, uint32(a)+800)) = aF
	aw = 72
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aw
	cf = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = cf
	Fn2167(m, a+944, a+496, h)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
U:
	cg = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = ch
j:
	ci = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = cj
	if x != 72 {
		goto V
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto v
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto v
	}
	i = base.I32_trunc_sat_f64_u(d)
W:
	if 2147483646 < uint32(i) {
		goto w
	}
	if base.F64_ne(d, base.F64_convert_i32_u(i)) != 0 {
		goto w
	}
	a6 = *(*int32)(unsafe.Add(b, uint32(F)))
	if uint32(a6) <= uint32(i) {
		goto k
	}
	a7 = *(*int32)(unsafe.Add(b, uint32(F)+8))
	if uint32(a7) <= uint32(i) {
		goto k
	}
	a8 = *(*int32)(unsafe.Add(b, uint32(F)+4))
	n = *(*int64)(unsafe.Add(b, uint32(f+a8+i<<3)))
	if n == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(n) {
		goto X
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = n
l:
	I = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = I
	cx = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = cx
	if base.I32_wrap_i64(I) != 0 {
		az = I
		goto Y
	}
	*(*float64)(unsafe.Add(b, uint32(a)+784)) = base.F64_convert_i32_u(V)
	ay = 72
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = ay
	cy = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = cy
	Fn2167(m, a+864, a+384, i)
	b = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(b, uint32(a)+872))
	az = cz
Y:
	dG = *(*float64)(unsafe.Add(b, uint32(a)+864))
	y = az
	D = dG
Z:
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = y
	*(*float64)(unsafe.Add(b, uint32(a)+3040)) = D
	aG = *(*float64)(unsafe.Add(b, uint32(a)+960))
	aA = *(*int64)(unsafe.Add(b, uint32(a)+968))
	if aA != 1 {
		goto aa
	}
	if y != 1 {
		goto b
	}
	if base.F64_ne(aG, D) != 0 {
		goto b
	}
x:
	cE = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = cF
	dH = *(*float64)(unsafe.Add(b, uint32(a)+960))
	aH = base.F64_add(dH, float64(1))
	*(*float64)(unsafe.Add(b, uint32(a)+928)) = aH
	d = aH
	goto L
M:
	bS = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = bV
	aX = Fn3820(m, a+624, a+608)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX != -1 {
		goto b
	}
	goto r
h:
	au = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = au
	goto i
R:
	if r&127 != X {
		goto ab
	}
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = b5
	Fn1689(m, a+3040, a+560, a+544)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = b7
	goto j
t:
	if base.F64_gt(d, float64(0)) != 0 {
		goto ac
	}
	Y = 0
ad:
	h = Y
	goto S
ac:
	Y = -1
	goto ad
u:
	bW = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = bZ
	Fn2481(m, a+3040, a+528, a+512)
	b = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = b1
	goto j
T:
	if l&4398046511104 != 0 {
		Z = a + 3040
		*(*int64)(unsafe.Add(b, uint32(Z)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(Z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3040)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto i
ab:
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = cb
	Fn2481(m, a+3040, a+592, a+576)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = cd
	goto j
k:
	ax = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = ax
	goto l
m:
	cw = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	dF = *(*float64)(unsafe.Add(b, uint32(a)+3040))
	y = cw
	D = dF
	goto Z
V:
	if x&-129 != X {
		goto ae
	}
	co = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = cr
	Fn1689(m, a+3040, a+448, a+432)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto m
v:
	if base.F64_gt(d, float64(0)) != 0 {
		goto af
	}
	aa = 0
ag:
	i = aa
	goto W
af:
	aa = -1
	goto ag
w:
	ck = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = cn
	Fn2481(m, a+3040, a+416, a+400)
	b = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto m
X:
	if n&4398046511104 != 0 {
		ab = a + 3040
		*(*int64)(unsafe.Add(b, uint32(ab)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ab))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3040)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto l
ae:
	cs = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = cv
	Fn2481(m, a+3040, a+480, a+464)
	b = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto m
aa:
	ac = base.I32_wrap_i64(y)
	ad = base.I32_wrap_i64(aA)
	if ad&-129 != 67 {
		goto ah
	}
	if ac&-129 == 67 {
		goto ai
	}
ah:
	if ad != ac {
		goto b
	}
	if base.I32_trunc_sat_f64_u(aG) != base.I32_trunc_sat_f64_u(D) {
		goto b
	}
	goto x
ai:
	cA = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = cD
	bd = Fn3807(m, a+368, a+352)
	b = m.M
	if bd == 0 {
		goto b
	}
	goto x
aj:
	aL = base.F64_sub(float64(1), q)
	L = 1
	goto Q
O:
	af = 67
	g = float64(1)
ak:
	if aB == 1 {
		ag = a + 896
		goto al
	}
	cI = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = cJ
	Fn1533(m, a+3040, a+320)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	ag = a + 3040
al:
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = 1
	dJ = *(*float64)(unsafe.Add(b, uint32(ag)))
	t = base.F64_sub(dJ, g)
	*(*float64)(unsafe.Add(b, uint32(a)+960)) = t
	if r != 72 {
		goto am
	}
	if base.F64_gt(t, float64(-1)) == 0 {
		goto y
	}
	if base.F64_lt(t, float64(4.294967296e+09)) == 0 {
		goto y
	}
	j = base.I32_trunc_sat_f64_u(t)
an:
	if 2147483646 < uint32(j) {
		goto z
	}
	if base.F64_ne(t, base.F64_convert_i32_u(j)) != 0 {
		goto z
	}
	bg = *(*int32)(unsafe.Add(b, uint32(s)))
	if uint32(bg) <= uint32(j) {
		goto d
	}
	bh = *(*int32)(unsafe.Add(b, uint32(s)+8))
	if uint32(bh) <= uint32(j) {
		goto d
	}
	bi = *(*int32)(unsafe.Add(b, uint32(s)+4))
	o = *(*int64)(unsafe.Add(b, uint32(f+bi+j<<3)))
	if o == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(o) {
		goto ao
	}
	z = 1
	Q = base.F64_reinterpret_i64(o)
A:
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = z
	*(*float64)(unsafe.Add(b, uint32(a)+944)) = Q
	A = z
ap:
	R = *(*float64)(unsafe.Add(b, uint32(a)+944))
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+856))
	if c6 == 1 {
		aj = a + 848
		goto aq
	}
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = c8
	Fn1533(m, a+3040, a+192)
	b = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	aj = a + 3040
aq:
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = 1
	dM = *(*float64)(unsafe.Add(b, uint32(aj)))
	u = base.F64_sub(dM, g)
	*(*float64)(unsafe.Add(b, uint32(a)+864)) = u
	if x != 72 {
		goto ar
	}
	if base.F64_gt(u, float64(-1)) == 0 {
		goto B
	}
	if base.F64_lt(u, float64(4.294967296e+09)) == 0 {
		goto B
	}
	k = base.I32_trunc_sat_f64_u(u)
as:
	if 2147483646 < uint32(k) {
		goto C
	}
	if base.F64_ne(u, base.F64_convert_i32_u(k)) != 0 {
		goto C
	}
	dN = *(*float64)(unsafe.Add(b, uint32(a)+880))
	al = base.I32_trunc_sat_f64_u(dN)
	G = f + al
	bo = *(*int32)(unsafe.Add(b, uint32(G)))
	if uint32(bo) <= uint32(k) {
		goto e
	}
	bp = *(*int32)(unsafe.Add(b, uint32(G)+8))
	if uint32(bp) <= uint32(k) {
		goto e
	}
	bq = *(*int32)(unsafe.Add(b, uint32(G)+4))
	p = *(*int64)(unsafe.Add(b, uint32(f+bq+k<<3)))
	if p == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(p) {
		goto at
	}
	w = base.F64_reinterpret_i64(p)
	v = 1
D:
	*(*float64)(unsafe.Add(b, uint32(a)+3024)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = v
	*(*float64)(unsafe.Add(b, uint32(a)+3040)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = A
	if A != 1 {
		goto au
	}
	if v != 1 {
		q = g
		goto c
	}
	if base.F64_eq(R, w) != 0 {
		goto f
	}
	q = g
c:
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+960)) = C
	if base.F64_gt(q, float64(1)) != 0 {
		goto aj
	}
	goto P
n:
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+952))
	A = c5
	goto ap
am:
	if r&127 != af {
		goto av
	}
	cT = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = cW
	Fn1689(m, a+3040, a+272, a+256)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = cY
	goto n
y:
	if base.F64_gt(t, float64(0)) != 0 {
		goto aw
	}
	ah = 0
ax:
	j = ah
	goto an
aw:
	ah = -1
	goto ax
z:
	cN = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = cQ
	Fn2481(m, a+3040, a+240, a+224)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = cS
	goto n
d:
	*(*float64)(unsafe.Add(b, uint32(a)+768)) = aF
	aC = 72
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aC
	cL = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = cL
	Fn2167(m, a+3040, a+208, j)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	dL = *(*float64)(unsafe.Add(b, uint32(a)+3040))
	z = cM
	Q = dL
	goto A
ao:
	if o&4398046511104 == 0 {
		goto ay
	}
	ai = a + 3040
	*(*int64)(unsafe.Add(b, uint32(ai)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(ai))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
	cK = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	dK = *(*float64)(unsafe.Add(b, uint32(a)+3040))
	J = cK
	aJ = dK
az:
	if base.I32_wrap_i64(J) != 0 {
		z = J
		Q = aJ
		goto A
	}
	goto d
ay:
	J = int64(uint64(o)>>43) & 255
	aJ = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto az
av:
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = c2
	Fn2481(m, a+3040, a+304, a+288)
	b = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = c4
	goto n
g:
	dn = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	dP = *(*float64)(unsafe.Add(b, uint32(a)+3040))
	w = dP
	v = dn
	goto D
ar:
	if x&-129 != af {
		goto aA
	}
	df = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = dh
	di = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = di
	Fn1689(m, a+3040, a+144, a+128)
	b = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto g
B:
	if base.F64_gt(u, float64(0)) != 0 {
		goto aB
	}
	ak = 0
aC:
	k = ak
	goto as
aB:
	ak = -1
	goto aC
C:
	db = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = dd
	de = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = de
	Fn2481(m, a+3040, a+112, a+96)
	b = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto g
e:
	*(*float64)(unsafe.Add(b, uint32(a)+752)) = base.F64_convert_i32_u(al)
	aD = 72
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aD
	da = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = da
	Fn2167(m, a+3040, a+80, k)
	b = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto g
at:
	if p&4398046511104 == 0 {
		goto aD
	}
	am = a + 3040
	*(*int64)(unsafe.Add(b, uint32(am)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(am))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	dO = *(*float64)(unsafe.Add(b, uint32(a)+3040))
	aK = dO
	K = c9
aE:
	if base.I32_wrap_i64(K) != 0 {
		w = aK
		v = K
		goto D
	}
	goto e
aD:
	aK = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	K = int64(uint64(p)>>43) & 255
	goto aE
aA:
	dj = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = dm
	Fn2481(m, a+3040, a+176, a+160)
	b = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto g
f:
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+960)) = g
	S = base.F64_add(g, float64(1))
	if base.F64_le(S, aI) != 0 {
		g = S
		goto ak
	}
	q = S
	goto c
au:
	an = base.I32_wrap_i64(v)
	ao = base.I32_wrap_i64(A)
	if ao&-129 != 67 {
		goto aF
	}
	if an&-129 == 67 {
		goto aG
	}
aF:
	if ao != an {
		q = g
		goto c
	}
	if base.I32_trunc_sat_f64_u(R) == base.I32_trunc_sat_f64_u(w) {
		goto f
	}
	q = g
	goto c
aG:
	do = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = dr
	bv = Fn3807(m, a+64, a+48)
	b = m.M
	if bv == 0 {
		q = g
		goto c
	}
	goto f
	goto f
}
func Fn1192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var cq, b, cr, cs, af, d, y, ct, cu, cv, cw, ag, ah, ai, cx, cy int32
	var cz, cA, cB, cC, cD, cE, aj, ak, cF, al, cG, z, am, an, cH, ao int32
	var cI, A, ap, aq, cJ, ar, cK, B, as, at, cL, au, cM, C, av, aw int32
	var cN, ax, cO, D, ay, az, cP, cQ, cR, aA, aB, cS, aC, cT, E, aD int32
	var aE, cU, aF, cV, F, aG, aH, cW, aI, cX, G, aJ, aK, cY, aL, cZ int32
	var H, aM, aN, c0, aO, c1, I, aP, aQ, c2, c3, aR, aS, aT, J, x int32
	var c4, c5, c6, e, v, aU, c7, c8, c9, da, aV, aW, db, aX, dc, K int32
	var aY, aZ, dd, a0, de, L, a1, a2, df, a3, dg, N, a4, a5, dh, a6 int32
	var di, O, a7, a8, dj int32
	var c, dk, dl, dm, dn, do, dp, dq, dr, a9, ds, dt, ba, du, dv, dw int64
	var dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, bb, dI, dJ, bc, bd int64
	var dK, dL, dM, be, bf, bg, bh, bi, bj, P, bk, bl, bm, bn, bo, Q int64
	var bp, bq, br, bs, bt, R, bu, bv, bw, S, bx, by, bz, T, dN, dO int64
	var dP, dQ, dR, dS, dT, dU, dV, dW, dX, bA, bB, bC, bD, bE, bF, U int64
	var bG, bH, bI, bJ, bK, V, bL, bM, bN, bO, bP, W, bQ, bR, bS, X int64
	var bT, bU, bV, Y, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9 int64
	var ea, eb, ec, ed, ee, ef, eg, eh, bW, ei, ej, ek, el, em, en, eo int64
	var ep, eq, er, es, et, eu, ev, bX, bY, ew, ex, bZ, b0, b1, b2, b3 int64
	var b4, Z, b5, b6, b7, b8, b9, aa, ca, cb, cc, ab, cd, ce, cf, ac int64
	var ey, ez, eA, eB, eC, eD, cg int64
	var ad, ch, eE, eF, u, ci, ae, cj, eG, ck, cl, w, cm, cn, co, cp float64
	var eH, f, g, h, i, j, eI, k, l, n, o, p, eJ, eK, eL, q float64
	var r, s, t float64
	cq = m.G0
	b = cq - 3056
	m.G0 = b
	if 33030144 <= uint32(b+992) {
		goto k
	}
	cr = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cr-(b+992)) < 131073 {
		goto k
	}
	Fn1437(m, b+992)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
k:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	d = af + l1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3008)))
	ad = *(*float64)(unsafe.Add(a, uint32(d)+3000))
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = base.I64_extend_i32_u(y) & 255
	if 1 < uint32((y+-1)&255) {
		goto U
	}
	ch = float64(0)
	if base.F64_gt(ad, ch)|base.F64_lt(ad, ch) == 1 {
		goto l
	}
b:
	cg = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cg
	*(*int64)(unsafe.Add(a, uint32(l0))) = cg
	m.G0 = b + 3056
	return
a:
	return
l:
	dm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dm != 1 {
		goto m
	}
	dn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dn != 1 {
		goto m
	}
	eE = *(*float64)(unsafe.Add(a, uint32(l3)))
	eF = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_le(eE, eF) == 0 {
		goto n
	}
	goto b
U:
	if y&255 == 0 {
		goto b
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dl
	ct = Fn3700(m, b+576)
	a = m.M
	if ct == 0 {
		goto b
	}
	goto l
n:
	a9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if a9 == 1 {
		ag = l4
		goto V
	}
	ds = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dt
	Fn1533(m, b+3040, b+528)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	ag = b + 3040
V:
	u = *(*float64)(unsafe.Add(a, uint32(ag)))
	if base.F64_lt(base.F64_abs(u), float64(9.223372036854776e+18)) == 0 {
		goto W
	}
	ai = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(u))
X:
	eG = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 195
	ck = float64(154632)
	if base.F64_ne(eG, base.F64_convert_i32_u(ai&738197653)) != 0 {
		goto Y
	}
	cl = float64(157920)
Z:
	if a9 != 1 {
		goto aa
	}
	w = cl
ab:
	*(*float64)(unsafe.Add(a, uint32(l4))) = w
	ba = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(ba+-1) {
		goto ac
	}
	cm = *(*float64)(unsafe.Add(a, uint32(l5)))
	cn = float64(0)
	if base.F64_gt(cm, cn)|base.F64_lt(cm, cn) == 1 {
		goto o
	}
p:
	eu = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eu
	ev = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ev
	Fn3826(m, b+976, b+64, 84560, 1209680)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bX
	Fn3826(m, b+944, b+48, 134352, 1209752)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(l1)
	ew = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ex
	bZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bZ
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2992)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3136)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = -536561674196744
	q = *(*float64)(unsafe.Add(a, uint32(d)+2984))
	r = *(*float64)(unsafe.Add(a, uint32(d)+3128))
	s = *(*float64)(unsafe.Add(a, uint32(l2)))
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	b1 = b0 + -1
	if 3 < uint64(b1) {
		goto c
	}
	switch base.I32_wrap_i64(b1) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto ad
	}
	b2 = base.I64_reinterpret_f64(s)
	if 18444492273895866367 < uint64(b2) {
		goto ae
	}
	b3 = b2
af:
	Z = b3
q:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = Z
	t = *(*float64)(unsafe.Add(a, uint32(l3)))
	b5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	b6 = b5 + -1
	if 3 < uint64(b6) {
		goto d
	}
	switch base.I32_wrap_i64(b6) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto ag
	}
	b7 = base.I64_reinterpret_f64(t)
	if 18444492273895866367 < uint64(b7) {
		goto ah
	}
	b8 = b7
ai:
	aa = b8
r:
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aa
	switch aV + -1 {
	case 0:
		goto aj
	default:
	case 3:
		goto ak
	}
al:
	ab = base.I64_extend_i32_u(aV)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(q)) | -2251799813685248
s:
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ab
	switch aW + -1 {
	case 0:
		goto am
	default:
	case 3:
		goto an
	}
ao:
	ac = base.I64_extend_i32_u(aW)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(r)) | -2251799813685248
t:
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ac
	ey = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b))) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(w)) | -536561674354688
	Fn2523(m, b+3040, b+32, b+16, b, 6, b+592)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	goto b
m:
	do = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dr
	cu = Fn3820(m, b+560, b+544)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if cu < 1 {
		goto b
	}
	goto n
W:
	if 9218868437227405311 < base.I64_reinterpret_f64(u)&9223372036854775807 {
		ah = 0
		goto ap
	}
	ci = float64(4.294967296e+09)
	ae = base.F64_copysign(base.F64_sub(u, base.F64_mul(base.F64_trunc(base.F64_mul(u, float64(2.3283064365386963e-10))), ci)), u)
	if base.F64_lt(ae, float64(0)) != 0 {
		goto aq
	}
	cj = ae
ar:
	ah = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cj))
ap:
	ai = ah
	goto X
aq:
	cj = base.F64_add(ae, ci)
	goto ar
Y:
	cl = ck
	goto Z
aa:
	w = ck
	goto ab
o:
	dw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dz
	Fn3826(m, b+960, b+496, 144600, 1209248)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dB
	dC = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dC
	dD = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dD
	Fn3826(m, b+928, b+480, 84560, 1209320)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dF
	Fn3826(m, b+912, b+464, 134352, 1209392)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if cB != 6 {
		goto as
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dH
	Fn1937(m, b+816, b+368)
	a = m.M
	bb = *(*int64)(unsafe.Add(a, uint32(b)+824))
	if 1 < uint64(bb+-1) {
		goto at
	}
	co = *(*float64)(unsafe.Add(a, uint32(b)+816))
	cp = float64(0)
	if base.F64_gt(co, cp)|base.F64_lt(co, cp) == 1 {
		goto u
	}
v:
	d4 = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d4
	d5 = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d5
	Fn3826(m, b+880, b+256, 84560, 1209608)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	d6 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2992)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = d6
	eJ = *(*float64)(unsafe.Add(a, uint32(d)+2984))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = eJ
	d7 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3136)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = d7
	eK = *(*float64)(unsafe.Add(a, uint32(d)+3128))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = eK
	aR = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	aS = 72
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(aR<<1)+uint32(_consts[5]))))
	J = aR * 12
	x = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[6])))
	c4 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[7])))
	if uint32(c4) <= uint32(x) {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[6]))) = x + aT
	c5 = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(c5+int32(uint32(x)>>4)))) = uint8(aS)
	e = x
av:
	v = af + e
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = -536561674196744
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = e + 16
	aU = 1
	*(*int32)(unsafe.Add(a, uint32(v))) = aU
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d9
	Fn3788(m, e, aU, b+240)
	a = m.M
	ea = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eb
	Fn3788(m, e, 2, b+224)
	a = m.M
	ec = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ed
	Fn3788(m, e, 3, b+208)
	a = m.M
	ee = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ef
	Fn3788(m, e, 4, b+192)
	a = m.M
	eg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eh
	Fn3788(m, e, 5, b+176)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+728)) = base.F64_convert_i32_u(e)
	bW = 72
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bW
	ei = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = em
	Fn1786(m, b+3040, b+160, b+144, b+128)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
aw:
	eL = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	en = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = en
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = eL
ax:
	eo = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = et
	Fn2474(m, b+3040, b+112, b+96, b+80)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto b
ac:
	if ba == 0 {
		goto p
	}
	du = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dv
	cx = Fn3700(m, b+512)
	a = m.M
	if cx == 0 {
		goto p
	}
	goto o
as:
	dT = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dU
	Fn3826(m, b+3040, b+448, 86128, 1677752)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dV
	eI = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = eI
	dW = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dW
	dX = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dX
	Fn3826(m, b+3040, b+432, 84560, 1677824)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	bA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bA
	k = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	l = *(*float64)(unsafe.Add(a, uint32(d)+3128))
	n = *(*float64)(unsafe.Add(a, uint32(d)+2984))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3136)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2992)))
	bB = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	bC = bB + -1
	if 3 < uint64(bC) {
		goto e
	}
	switch base.I32_wrap_i64(bC) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto ay
	}
	bD = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(bD) {
		goto az
	}
	bE = bD
aA:
	U = bE
w:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = -536561674196744
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = U
	o = *(*float64)(unsafe.Add(a, uint32(l2)))
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bH = bG + -1
	if 3 < uint64(bH) {
		goto f
	}
	switch base.I32_wrap_i64(bH) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto aB
	}
	bI = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(bI) {
		goto aC
	}
	bJ = bI
aD:
	V = bJ
x:
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = V
	p = *(*float64)(unsafe.Add(a, uint32(l3)))
	bL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bM = bL + -1
	if 3 < uint64(bM) {
		goto g
	}
	switch base.I32_wrap_i64(bM) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto aE
	}
	bN = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(bN) {
		goto aF
	}
	bO = bN
aG:
	W = bO
y:
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = W
	switch aB + -1 {
	case 0:
		goto aH
	default:
	case 3:
		goto aI
	}
aJ:
	X = base.I64_extend_i32_u(aB)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
z:
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = X
	switch aA + -1 {
	case 0:
		goto aK
	default:
	case 3:
		goto aL
	}
aM:
	Y = base.I64_extend_i32_u(aA)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
A:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = Y
	dY = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(w)) | -536561674354688
	Fn2523(m, b+896, b+416, b+400, b+384, 7, b+656)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto ax
u:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bc
	Fn3826(m, b+3040, b+336, 86128, 1209464)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dK
	eH = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = eH
	dL = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dL
	dM = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dM
	Fn3826(m, b+3040, b+320, 84560, 1209536)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	be = 0
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = be
	f = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	g = *(*float64)(unsafe.Add(a, uint32(d)+3128))
	h = *(*float64)(unsafe.Add(a, uint32(d)+2984))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2992)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3136)))
	bf = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	bg = bf + -1
	if 3 < uint64(bg) {
		goto h
	}
	switch base.I32_wrap_i64(bg) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto aN
	}
	bh = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(bh) {
		goto aO
	}
	bi = bh
aP:
	P = bi
B:
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = -536561674196744
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = P
	i = *(*float64)(unsafe.Add(a, uint32(l2)))
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bl = bk + -1
	if 3 < uint64(bl) {
		goto i
	}
	switch base.I32_wrap_i64(bl) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto aQ
	}
	bm = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(bm) {
		goto aR
	}
	bn = bm
aS:
	Q = bn
C:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = Q
	j = *(*float64)(unsafe.Add(a, uint32(l3)))
	bp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bq = bp + -1
	if 3 < uint64(bq) {
		goto j
	}
	switch base.I32_wrap_i64(bq) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto aT
	}
	br = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(br) {
		goto aU
	}
	bs = br
aV:
	R = bs
D:
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = R
	switch aj + -1 {
	case 0:
		goto aW
	default:
	case 3:
		goto aX
	}
aY:
	S = base.I64_extend_i32_u(aj)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
E:
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = S
	switch ak + -1 {
	case 0:
		goto aZ
	default:
	case 3:
		goto a0
	}
a1:
	T = base.I64_extend_i32_u(ak)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
F:
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = T
	dN = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(w)) | -536561674354688
	Fn2523(m, b+3040, b+304, b+288, b+272, 7, b+744)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto aw
at:
	if bb == 0 {
		goto v
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dJ
	cC = Fn3700(m, b+352)
	a = m.M
	if cC == 0 {
		goto v
	}
	goto u
h:
	P = bf<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto B
aN:
	if base.F64_ge(f, float64(0)) == 0 {
		goto a2
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto h
	}
a2:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto G
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto G
	}
	an = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
a3:
	P = base.I64_extend_i32_u(an) | -2212217395085312
	goto B
aO:
	bi = 9221120237041090560
	goto aP
G:
	cF = 0
	al = Fn3694(m, cF, 4)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, _consts[1]))
	z = al + cG
	bj = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(z))) = base.F64_lt(f, float64(0))
	if uint64(bj) < 4294967296 {
		goto a4
	}
	am = 2
a5:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = am
	an = al
	goto a3
a4:
	am = 1
	goto a5
i:
	Q = bk<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto C
aQ:
	if base.F64_ge(i, float64(0)) == 0 {
		goto a6
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto i
	}
a6:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto H
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto H
	}
	aq = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
a7:
	Q = base.I64_extend_i32_u(aq) | -2212217395085312
	goto C
aR:
	bn = 9221120237041090560
	goto aS
H:
	cH = 0
	ao = Fn3694(m, cH, 4)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, _consts[1]))
	A = ao + cI
	bo = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(A))) = base.F64_lt(i, float64(0))
	if uint64(bo) < 4294967296 {
		goto a8
	}
	ap = 2
a9:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = ap
	aq = ao
	goto a7
a8:
	ap = 1
	goto a9
j:
	R = bp<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto D
aT:
	if base.F64_ge(j, float64(0)) == 0 {
		goto ba
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto j
	}
ba:
	if base.F64_ge(j, float64(2.251799813685248e+15)) == 0 {
		goto I
	}
	if base.F64_lt(j, float64(2.251804108652544e+15)) == 0 {
		goto I
	}
	at = base.I32_trunc_sat_f64_u(base.F64_add(j, float64(-2.251799813685248e+15)))
bb:
	R = base.I64_extend_i32_u(at) | -2212217395085312
	goto D
aU:
	bs = 9221120237041090560
	goto aV
I:
	cJ = 0
	ar = Fn3694(m, cJ, 4)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, _consts[1]))
	B = ar + cK
	bt = base.I64_trunc_sat_f64_u(base.F64_abs(j))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(B))) = base.F64_lt(j, float64(0))
	if uint64(bt) < 4294967296 {
		goto bc
	}
	as = 2
bd:
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = as
	at = ar
	goto bb
bc:
	as = 1
	goto bd
aX:
	if base.F64_ge(h, float64(0)) == 0 {
		goto be
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto aY
	}
be:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto J
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto J
	}
	aw = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
bf:
	S = base.I64_extend_i32_u(aw) | -2212217395085312
	goto E
aW:
	bu = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(bu) {
		goto bg
	}
	bv = bu
bh:
	S = bv
	goto E
bg:
	bv = 9221120237041090560
	goto bh
J:
	cL = 0
	au = Fn3694(m, cL, 4)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, _consts[1]))
	C = au + cM
	bw = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = bw
	*(*int32)(unsafe.Add(a, uint32(C))) = base.F64_lt(h, float64(0))
	if uint64(bw) < 4294967296 {
		goto bi
	}
	av = 2
bj:
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = av
	aw = au
	goto bf
bi:
	av = 1
	goto bj
a0:
	if base.F64_ge(g, float64(0)) == 0 {
		goto bk
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto a1
	}
bk:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto K
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto K
	}
	az = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
bl:
	T = base.I64_extend_i32_u(az) | -2212217395085312
	goto F
aZ:
	bx = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(bx) {
		goto bm
	}
	by = bx
bn:
	T = by
	goto F
bm:
	by = 9221120237041090560
	goto bn
K:
	cN = 0
	ax = Fn3694(m, cN, 4)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, _consts[1]))
	D = ax + cO
	bz = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = bz
	*(*int32)(unsafe.Add(a, uint32(D))) = base.F64_lt(g, float64(0))
	if uint64(bz) < 4294967296 {
		goto bo
	}
	ay = 2
bp:
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = ay
	az = ax
	goto bl
bo:
	ay = 1
	goto bp
e:
	U = bB<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto w
ay:
	if base.F64_ge(k, float64(0)) == 0 {
		goto bq
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto e
	}
bq:
	if base.F64_ge(k, float64(2.251799813685248e+15)) == 0 {
		goto L
	}
	if base.F64_lt(k, float64(2.251804108652544e+15)) == 0 {
		goto L
	}
	aE = base.I32_trunc_sat_f64_u(base.F64_add(k, float64(-2.251799813685248e+15)))
br:
	U = base.I64_extend_i32_u(aE) | -2212217395085312
	goto w
az:
	bE = 9221120237041090560
	goto aA
L:
	cS = 0
	aC = Fn3694(m, cS, 4)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, _consts[1]))
	E = aC + cT
	bF = base.I64_trunc_sat_f64_u(base.F64_abs(k))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(E))) = base.F64_lt(k, float64(0))
	if uint64(bF) < 4294967296 {
		goto bs
	}
	aD = 2
bt:
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aD
	aE = aC
	goto br
bs:
	aD = 1
	goto bt
f:
	V = bG<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto x
aB:
	if base.F64_ge(o, float64(0)) == 0 {
		goto bu
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto f
	}
bu:
	if base.F64_ge(o, float64(2.251799813685248e+15)) == 0 {
		goto M
	}
	if base.F64_lt(o, float64(2.251804108652544e+15)) == 0 {
		goto M
	}
	aH = base.I32_trunc_sat_f64_u(base.F64_add(o, float64(-2.251799813685248e+15)))
bv:
	V = base.I64_extend_i32_u(aH) | -2212217395085312
	goto x
aC:
	bJ = 9221120237041090560
	goto aD
M:
	cU = 0
	aF = Fn3694(m, cU, 4)
	a = m.M
	cV = *(*int32)(unsafe.Add(a, _consts[1]))
	F = aF + cV
	bK = base.I64_trunc_sat_f64_u(base.F64_abs(o))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = bK
	*(*int32)(unsafe.Add(a, uint32(F))) = base.F64_lt(o, float64(0))
	if uint64(bK) < 4294967296 {
		goto bw
	}
	aG = 2
bx:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = aG
	aH = aF
	goto bv
bw:
	aG = 1
	goto bx
g:
	W = bL<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto y
aE:
	if base.F64_ge(p, float64(0)) == 0 {
		goto by
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto g
	}
by:
	if base.F64_ge(p, float64(2.251799813685248e+15)) == 0 {
		goto N
	}
	if base.F64_lt(p, float64(2.251804108652544e+15)) == 0 {
		goto N
	}
	aK = base.I32_trunc_sat_f64_u(base.F64_add(p, float64(-2.251799813685248e+15)))
bz:
	W = base.I64_extend_i32_u(aK) | -2212217395085312
	goto y
aF:
	bO = 9221120237041090560
	goto aG
N:
	cW = 0
	aI = Fn3694(m, cW, 4)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, _consts[1]))
	G = aI + cX
	bP = base.I64_trunc_sat_f64_u(base.F64_abs(p))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = bP
	*(*int32)(unsafe.Add(a, uint32(G))) = base.F64_lt(p, float64(0))
	if uint64(bP) < 4294967296 {
		goto bA
	}
	aJ = 2
bB:
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aJ
	aK = aI
	goto bz
bA:
	aJ = 1
	goto bB
aI:
	if base.F64_ge(n, float64(0)) == 0 {
		goto bC
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto aJ
	}
bC:
	if base.F64_ge(n, float64(2.251799813685248e+15)) == 0 {
		goto O
	}
	if base.F64_lt(n, float64(2.251804108652544e+15)) == 0 {
		goto O
	}
	aN = base.I32_trunc_sat_f64_u(base.F64_add(n, float64(-2.251799813685248e+15)))
bD:
	X = base.I64_extend_i32_u(aN) | -2212217395085312
	goto z
aH:
	bQ = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(bQ) {
		goto bE
	}
	bR = bQ
bF:
	X = bR
	goto z
bE:
	bR = 9221120237041090560
	goto bF
O:
	cY = 0
	aL = Fn3694(m, cY, 4)
	a = m.M
	cZ = *(*int32)(unsafe.Add(a, _consts[1]))
	H = aL + cZ
	bS = base.I64_trunc_sat_f64_u(base.F64_abs(n))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = bS
	*(*int32)(unsafe.Add(a, uint32(H))) = base.F64_lt(n, float64(0))
	if uint64(bS) < 4294967296 {
		goto bG
	}
	aM = 2
bH:
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aM
	aN = aL
	goto bD
bG:
	aM = 1
	goto bH
aL:
	if base.F64_ge(l, float64(0)) == 0 {
		goto bI
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto aM
	}
bI:
	if base.F64_ge(l, float64(2.251799813685248e+15)) == 0 {
		goto P
	}
	if base.F64_lt(l, float64(2.251804108652544e+15)) == 0 {
		goto P
	}
	aQ = base.I32_trunc_sat_f64_u(base.F64_add(l, float64(-2.251799813685248e+15)))
bJ:
	Y = base.I64_extend_i32_u(aQ) | -2212217395085312
	goto A
aK:
	bT = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(bT) {
		goto bK
	}
	bU = bT
bL:
	Y = bU
	goto A
bK:
	bU = 9221120237041090560
	goto bL
P:
	c0 = 0
	aO = Fn3694(m, c0, 4)
	a = m.M
	c1 = *(*int32)(unsafe.Add(a, _consts[1]))
	I = aO + c1
	bV = base.I64_trunc_sat_f64_u(base.F64_abs(l))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = bV
	*(*int32)(unsafe.Add(a, uint32(I))) = base.F64_lt(l, float64(0))
	if uint64(bV) < 4294967296 {
		goto bM
	}
	aP = 2
bN:
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = aP
	aQ = aO
	goto bJ
bM:
	aP = 1
	goto bN
au:
	c6 = Fn3716(m, aT, aS)
	a = m.M
	e = c6
	goto av
c:
	Z = b0<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(s)) | -2251799813685248
	goto q
ad:
	if base.F64_ge(s, float64(0)) == 0 {
		goto bO
	}
	if base.F64_lt(s, float64(4.294967296e+09)) != 0 {
		goto c
	}
bO:
	if base.F64_ge(s, float64(2.251799813685248e+15)) == 0 {
		goto Q
	}
	if base.F64_lt(s, float64(2.251804108652544e+15)) == 0 {
		goto Q
	}
	aZ = base.I32_trunc_sat_f64_u(base.F64_add(s, float64(-2.251799813685248e+15)))
bP:
	Z = base.I64_extend_i32_u(aZ) | -2212217395085312
	goto q
ae:
	b3 = 9221120237041090560
	goto af
Q:
	db = 0
	aX = Fn3694(m, db, 4)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, _consts[1]))
	K = aX + dc
	b4 = base.I64_trunc_sat_f64_u(base.F64_abs(s))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = b4
	*(*int32)(unsafe.Add(a, uint32(K))) = base.F64_lt(s, float64(0))
	if uint64(b4) < 4294967296 {
		goto bQ
	}
	aY = 2
bR:
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aY
	aZ = aX
	goto bP
bQ:
	aY = 1
	goto bR
d:
	aa = b5<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(t)) | -2251799813685248
	goto r
ag:
	if base.F64_ge(t, float64(0)) == 0 {
		goto bS
	}
	if base.F64_lt(t, float64(4.294967296e+09)) != 0 {
		goto d
	}
bS:
	if base.F64_ge(t, float64(2.251799813685248e+15)) == 0 {
		goto R
	}
	if base.F64_lt(t, float64(2.251804108652544e+15)) == 0 {
		goto R
	}
	a2 = base.I32_trunc_sat_f64_u(base.F64_add(t, float64(-2.251799813685248e+15)))
bT:
	aa = base.I64_extend_i32_u(a2) | -2212217395085312
	goto r
ah:
	b8 = 9221120237041090560
	goto ai
R:
	dd = 0
	a0 = Fn3694(m, dd, 4)
	a = m.M
	de = *(*int32)(unsafe.Add(a, _consts[1]))
	L = a0 + de
	b9 = base.I64_trunc_sat_f64_u(base.F64_abs(t))
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = b9
	*(*int32)(unsafe.Add(a, uint32(L))) = base.F64_lt(t, float64(0))
	if uint64(b9) < 4294967296 {
		goto bU
	}
	a1 = 2
bV:
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = a1
	a2 = a0
	goto bT
bU:
	a1 = 1
	goto bV
ak:
	if base.F64_ge(q, float64(0)) == 0 {
		goto bW
	}
	if base.F64_lt(q, float64(4.294967296e+09)) != 0 {
		goto al
	}
bW:
	if base.F64_ge(q, float64(2.251799813685248e+15)) == 0 {
		goto S
	}
	if base.F64_lt(q, float64(2.251804108652544e+15)) == 0 {
		goto S
	}
	a5 = base.I32_trunc_sat_f64_u(base.F64_add(q, float64(-2.251799813685248e+15)))
bX:
	ab = base.I64_extend_i32_u(a5) | -2212217395085312
	goto s
aj:
	ca = base.I64_reinterpret_f64(q)
	if 18444492273895866367 < uint64(ca) {
		goto bY
	}
	cb = ca
bZ:
	ab = cb
	goto s
bY:
	cb = 9221120237041090560
	goto bZ
S:
	df = 0
	a3 = Fn3694(m, df, 4)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, _consts[1]))
	N = a3 + dg
	cc = base.I64_trunc_sat_f64_u(base.F64_abs(q))
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = cc
	*(*int32)(unsafe.Add(a, uint32(N))) = base.F64_lt(q, float64(0))
	if uint64(cc) < 4294967296 {
		goto b0
	}
	a4 = 2
b1:
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = a4
	a5 = a3
	goto bX
b0:
	a4 = 1
	goto b1
an:
	if base.F64_ge(r, float64(0)) == 0 {
		goto b2
	}
	if base.F64_lt(r, float64(4.294967296e+09)) != 0 {
		goto ao
	}
b2:
	if base.F64_ge(r, float64(2.251799813685248e+15)) == 0 {
		goto T
	}
	if base.F64_lt(r, float64(2.251804108652544e+15)) == 0 {
		goto T
	}
	a8 = base.I32_trunc_sat_f64_u(base.F64_add(r, float64(-2.251799813685248e+15)))
b3:
	ac = base.I64_extend_i32_u(a8) | -2212217395085312
	goto t
am:
	cd = base.I64_reinterpret_f64(r)
	if 18444492273895866367 < uint64(cd) {
		goto b4
	}
	ce = cd
b5:
	ac = ce
	goto t
b4:
	ce = 9221120237041090560
	goto b5
T:
	dh = 0
	a6 = Fn3694(m, dh, 4)
	a = m.M
	di = *(*int32)(unsafe.Add(a, _consts[1]))
	O = a6 + di
	cf = base.I64_trunc_sat_f64_u(base.F64_abs(r))
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = cf
	*(*int32)(unsafe.Add(a, uint32(O))) = base.F64_lt(r, float64(0))
	if uint64(cf) < 4294967296 {
		goto b6
	}
	a7 = 2
b7:
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = a7
	a8 = a6
	goto b3
b6:
	a7 = 1
	goto b7
}
func Fn1193(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var bl, b, bm, bn, bo, bp, j, g, X, Y, B, q, bq, br, bs, bt int32
	var k, bu, Z, r, aa, ab, ac, ad, C, s, bv, bw, bx, by, l, bz int32
	var ae, t, af, ag, e, bA, bB, ah, bC, bD, bE, ai, aj, bF, bG, bH int32
	var bI, bJ, bK, D, E, F, bL, bM, bN, bO, ak, bP, al, bQ, bR, bS int32
	var bT, bU, bV, bW, bX, am, bY, G, bZ, b0, an, ao, b1, b2, b3, b4 int32
	var b5, H, b6, b7, ap, aq, b8, b9, ca, cb, I, J, K, cc, i, ar int32
	var as, L, u, cd, ce, cf, cg, n, ch, at, v, au, av, aw, ax, N int32
	var w, ci, cj, ck, cl, o, cm, ay, x, az, aA, f, cn, co, aB, cp int32
	var cq, cr, cs, ct, aC, aD, aE, O, y, cu, cv, cw, p, z, aF, cx int32
	var cy, cz, cA, P, Q, R, cB, cC, cD int32
	var c, cE, cF, aG, S, cG, cH, cI, cJ, aH, cK, cL, cM, aI, cN, aJ int64
	var aK, cO, cP, cQ, cR, aL, cS, aM, cT, cU, cV, cW, cX, cY, aN, cZ int64
	var c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df int64
	var aO, aP, dg, dh, aQ, h, di, dj, dk, dl, dm, dn, do, aR, dp, T int64
	var dq, dr, aS, aT, ds, dt, du, dv, dw, dx, dy, dz, dA, aU, dB, dC int64
	var dD, aV, aW, U, dE, aX, dF, dG, dH, dI, dJ, dK, aY, dL, dM, dN int64
	var aZ, dO, dP, dQ, a0, a1, a2, dR, dS, dT, dU, dV, dW, dX, dY, dZ int64
	var d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef int64
	var a3, eg, eh, ei, ej, ek, a4, a5, V, W, el, em, en, eo, ep, eq int64
	var er, es, a6, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF int64
	var eG, eH, eI, eJ, eK, eL, eM, eN, d, a7, a8, eO, eP int64
	var eQ, A, a9, ba, eR, bb, eS, bc, bd, eT, eU, eV, eW, eX, eY, eZ float64
	var e0, be, e1, e2, bf, bg, e3, e4, e5, e6, bh, bi, e7, e8, e9, bj float64
	var bk, fa, fb, fc, fd float64
	bl = m.G0
	b = bl - 3392
	m.G0 = b
	if 33030144 <= uint32(b+1312) {
		goto h
	}
	bm = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bm-(b+1312)) < 131073 {
		goto h
	}
	Fn1437(m, b+1312)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
h:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = c
	cE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cF
	Fn3826(m, b+3376, b+992, 5712, 1540160)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+3384))
	if bp != 7 {
		goto i
	}
	eQ = *(*float64)(unsafe.Add(a, uint32(b)+3376))
	if base.I32_trunc_sat_f64_u(eQ) != 0 {
		goto i
	}
	aG = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aG
	A = base.F64_convert_i32_u(l2)
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = A
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	g = j + l2
	S = int64(*(*uint8)(unsafe.Add(a, uint32(g)+3616)))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aG
	a9 = *(*float64)(unsafe.Add(a, uint32(g)+3608))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = A
	if S != 7 {
		goto j
	}
	if base.I32_trunc_sat_f64_u(a9) != 0 {
		goto j
	}
	cG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cH
	X = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(X<<1)+uint32(_consts[5]))))
	B = X * 12
	q = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[6])))
	bq = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[7])))
	if uint32(bq) <= uint32(q) {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[6]))) = q + Y
	br = *(*int32)(unsafe.Add(a, _consts[8]))
	bs = 72
	*(*uint8)(unsafe.Add(a, uint32(br+int32(uint32(q)>>4)))) = uint8(bs)
	k = q
x:
	bu = 0
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	r = Z + k
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = bu
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 4
	aa = k + 16
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	base.MemoryFill(m, Z+aa, int32(0), int32(32))
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(j+k))) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 72
	ba = base.F64_convert_i32_u(k)
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = ba
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(ac<<1)+uint32(_consts[5]))))
	C = ac * 12
	s = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[6])))
	bv = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[7])))
	if uint32(bv) <= uint32(s) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[6]))) = s + ad
	bw = *(*int32)(unsafe.Add(a, _consts[8]))
	bx = 72
	*(*uint8)(unsafe.Add(a, uint32(bw+int32(uint32(s)>>4)))) = uint8(bx)
	l = s
z:
	bz = 0
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	t = ae + l
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = bz
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 4
	af = l + 16
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(t))) = ab
	base.MemoryFill(m, ae+af, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(j+l))) = 0
	eR = *(*float64)(unsafe.Add(a, uint32(l6)))
	cI = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	ag = 5
	Fn1521(m, b+1232, ag)
	a = m.M
	bb = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	e = j + base.I32_trunc_sat_f64_u(bb)
	eS = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = eS
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	bA = 18432
	*(*uint16)(unsafe.Add(a, uint32(e)+18)) = uint16(bA)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(cJ)
	bB = 72
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(bB)
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(cI)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = ba
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 0
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = base.F64_convert_i32_u(l)
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = eR
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(ag)
	ah = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[39])))
	if ah != 0 {
		goto A
	}
	bC = Fn3794(m, 211848)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_convert_i32_u(bC)
	aH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aH
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cM
	Fn2030(m, b+3376, b+48, 1083176, b+32)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
B:
	*(*float64)(unsafe.Add(a, uint32(g)+3608)) = bb
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*uint8)(unsafe.Add(a, uint32(g)+3616)) = uint8(aI)
	if uint32(base.I32_wrap_i64(aI)) < 3 {
		goto e
	}
	Fn3743(m, l2)
	a = m.M
e:
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = A
	c3 = int64(*(*uint8)(unsafe.Add(a, uint32(g)+3616)))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = c3
	eX = *(*float64)(unsafe.Add(a, uint32(g)+3608))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = eX
	bK = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bK == 0 {
		goto C
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c7
	D = b + 16
	E = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if E < 6 {
		goto k
	}
	if E&2147483519 == 67 {
		goto k
	}
	eY = *(*float64)(unsafe.Add(a, uint32(D)))
	if base.B2i32(E != 7)|base.B2i32(base.I32_trunc_sat_f64_u(eY) != 0) != 0 {
		F = D
		goto D
	}
k:
	F = b
D:
	c8 = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c9
c:
	m.G0 = b + 3392
	return
a:
	return
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = d
	a7 = 4686520978837078016
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = a7
	a8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	Fn1519(m, b+1152, b+128, b+112, b+96, b+80)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eP
	Fn3712(m, b+64)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn3714(m, 42, 85048)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e9 = *(*float64)(unsafe.Add(a, uint32(l5)))
	ea = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	cc = 0
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	as = int32(*(*uint16)(unsafe.Add(a, uint32(ar<<1)+uint32(_consts[5]))))
	L = ar * 12
	u = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[6])))
	cd = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[7])))
	if uint32(cd) <= uint32(u) {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[6]))) = u + as
	ce = *(*int32)(unsafe.Add(a, _consts[8]))
	cf = 72
	*(*uint8)(unsafe.Add(a, uint32(ce+int32(uint32(u)>>4)))) = uint8(cf)
	n = u
G:
	ch = 0
	at = *(*int32)(unsafe.Add(a, _consts[1]))
	v = at + n
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ch
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 4
	au = n + 16
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(v))) = cc
	base.MemoryFill(m, at+au, int32(0), int32(32))
	av = 0
	*(*int32)(unsafe.Add(a, uint32(i+n))) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 72
	bj = base.F64_convert_i32_u(n)
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = bj
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(aw<<1)+uint32(_consts[5]))))
	N = aw * 12
	w = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[6])))
	ci = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[7])))
	if uint32(ci) <= uint32(w) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[6]))) = w + ax
	cj = *(*int32)(unsafe.Add(a, _consts[8]))
	ck = 72
	*(*uint8)(unsafe.Add(a, uint32(cj+int32(uint32(w)>>4)))) = uint8(ck)
	o = w
I:
	cm = 0
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	x = ay + o
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = cm
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 4
	az = o + 16
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(x))) = av
	base.MemoryFill(m, ay+az, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(i+o))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 72
	bk = base.F64_convert_i32_u(o)
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = bk
	eb = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ec
	aA = 5
	Fn1521(m, b+3376, aA)
	a = m.M
	ed = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ee
	fa = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	f = i + base.I32_trunc_sat_f64_u(fa)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = bj
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(ea)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = e9
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = 0
	cn = 72
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(cn)
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = bk
	co = 18432
	*(*uint16)(unsafe.Add(a, uint32(f)+18)) = uint16(co)
	fb = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = fb
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(ef)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(aA)
	aB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[40])))
	if aB != 0 {
		goto J
	}
	cp = Fn3794(m, 211976)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(cp)
	a3 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a3
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ei
	Fn2030(m, b+3376, b+496, 1083248, b+480)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
K:
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(l6))) = ek
	if T != 72 {
		goto L
	}
	fc = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	cr = *(*int32)(unsafe.Add(a, uint32(i+base.I32_trunc_sat_f64_u(fc))+12))
	if cr == 0 {
		goto M
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a4
	Fn3826(m, b+3376, b+400, 88560, 1540808)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = V
	el = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = V
	en = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eo
	Fn2474(m, b+3376, b+384, b+368, b+352)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = eq
l:
	cA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cA == 0 {
		goto N
	}
	eG = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eJ
	P = b + 288
	Q = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if Q < 6 {
		goto m
	}
	if Q&2147483519 == 67 {
		goto m
	}
	fd = *(*float64)(unsafe.Add(a, uint32(P)))
	if base.B2i32(Q != 7)|base.B2i32(base.I32_trunc_sat_f64_u(fd) != 0) != 0 {
		R = P
		goto O
	}
m:
	R = b + 272
O:
	eK = *(*int64)(unsafe.Add(a, uint32(R)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eL
	goto c
f:
	e2 = *(*float64)(unsafe.Add(a, uint32(G)))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_add(e2, float64(-1))
	aU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aU
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aU
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dD
	Fn2481(m, b+3376, b+752, b+736)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aV
	Fn3826(m, b+3376, b+720, 149024, 1540592)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = U
	dE = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dE
	aX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	bf = *(*float64)(unsafe.Add(a, uint32(l5)))
	bg = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	if U != 1 {
		goto P
	}
	if aX != 1 {
		goto b
	}
	if base.F64_eq(bg, bf) != 0 {
		goto g
	}
	goto b
Q:
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = base.F64_convert_i32_u(am)
	G = b + 1296
	goto f
R:
	Fn3714(m, 42, 85048)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dd
	Fn3826(m, b+3376, b+976, 5712, 1540448)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = de
	eZ = *(*float64)(unsafe.Add(a, uint32(b)+3376))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = eZ
	df = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if df != 1 {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 1
	e0 = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_add(e0, float64(1))
T:
	bN = 0
	bO = *(*int32)(unsafe.Add(a, _consts[33]))
	ak = Fn3694(m, bN, 6)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, _consts[1]))
	al = ak + bP
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(al))) = bO + 440
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_u(ak)
	aQ = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aQ
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = h
	di = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dm
	Fn1193(m, b+1264, b+928, l2, b+912, b+896, b+880, b+864)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = do
	Fn3826(m, b+1248, b+848, 90728, 1540520)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aR
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dp
	T = aR & 4294967295
	if T == 72 {
		goto U
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dr
	Fn2475(m, b+3376, b+832)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	be = *(*float64)(unsafe.Add(a, uint32(b)+3376))
	aS = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = aS
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = be
	aT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = aT
	if aS != aT {
		goto V
	}
	if base.F64_gt(be, float64(0)) != 0 {
		goto n
	}
	goto b
j:
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = S
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cN
	Fn3826(m, b+1248, b+256, 149024, 1540232)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	bc = *(*float64)(unsafe.Add(a, uint32(l5)))
	bd = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	if aK != 1 {
		goto W
	}
	if aJ != 1 {
		goto d
	}
	if base.F64_ne(bd, bc) != 0 {
		goto d
	}
o:
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = A
	aL = int64(*(*uint8)(unsafe.Add(a, uint32(g)+3616)))
	eT = *(*float64)(unsafe.Add(a, uint32(g)+3608))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aL
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cS
	Fn3826(m, b+3376, b+208, 149072, 1540304)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aM
	cT = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cT
	if aM != 1 {
		goto p
	}
	cU = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if cU != 1 {
		goto p
	}
	eU = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	eV = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.F64_gt(eU, eV) != 0 {
		goto q
	}
	goto e
w:
	bt = Fn3716(m, Y, 72)
	a = m.M
	k = bt
	goto x
y:
	by = Fn3716(m, ad, 72)
	a = m.M
	l = by
	goto z
A:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(ah)
	goto B
W:
	ai = base.I32_wrap_i64(aJ)
	aj = base.I32_wrap_i64(aK)
	if aj&-129 != 67 {
		goto X
	}
	if ai&-129 == 67 {
		goto Y
	}
X:
	if aj != ai {
		goto d
	}
	if base.I32_trunc_sat_f64_u(bd) == base.I32_trunc_sat_f64_u(bc) {
		goto o
	}
	goto d
Y:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cR
	bF = Fn3807(m, b+240, b+224)
	a = m.M
	if bF == 0 {
		goto d
	}
	goto o
q:
	aN = int64(*(*uint8)(unsafe.Add(a, uint32(g)+3616)))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aN
	eW = *(*float64)(unsafe.Add(a, uint32(g)+3608))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = eW
	if aN == 0 {
		goto R
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c2
	Fn1569(m, b+3376, b+160, 149072, b+144, 1540376, 1)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto e
p:
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cY
	bH = Fn3820(m, b+192, b+176)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH != 1 {
		goto e
	}
	goto q
C:
	da = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(l0))) = db
	goto c
S:
	aO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aO
	aP = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aP
	dg = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aO
	Fn1984(m, b+1280, b+960, b+944)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto T
U:
	bX = *(*int32)(unsafe.Add(a, _consts[1]))
	e1 = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	am = *(*int32)(unsafe.Add(a, uint32(bX+base.I32_trunc_sat_f64_u(e1))))
	if am != 0 {
		goto Q
	}
	goto b
n:
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dx
	Fn2475(m, b+1296, b+784)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	if dy == 1 {
		G = b + 1296
		goto f
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dA
	Fn1533(m, b+3376, b+768)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	G = b + 3376
	goto f
V:
	ds = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dv
	bT = Fn3820(m, b+816, b+800)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT != -1 {
		goto b
	}
	goto n
g:
	if T != 72 {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 1
	b2 = *(*int32)(unsafe.Add(a, _consts[1]))
	e3 = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2+base.I32_trunc_sat_f64_u(e3))))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = base.F64_convert_i32_u(b3)
	H = b + 1296
r:
	e4 = *(*float64)(unsafe.Add(a, uint32(H)))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_add(e4, float64(-1))
	aZ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aZ
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aZ
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dQ
	Fn2481(m, b+3376, b+640, b+624)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a0
	Fn3826(m, b+3376, b+608, 149072, 1540664)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = a2
	dR = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dR
	if a2 != 1 {
		goto s
	}
	dS = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if dS != 1 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 2
	e5 = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	e6 = *(*float64)(unsafe.Add(a, uint32(l6)))
	ap = base.F64_gt(e5, e6)
	if ap != 0 {
		goto aa
	}
	bh = float64(0)
ab:
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = bh
	if ap != 0 {
		goto t
	}
u:
	cb = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cb == 0 {
		goto ac
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d5
	I = b + 528
	J = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if J < 6 {
		goto v
	}
	if J&2147483519 == 67 {
		goto v
	}
	e8 = *(*float64)(unsafe.Add(a, uint32(I)))
	if base.B2i32(J != 7)|base.B2i32(base.I32_trunc_sat_f64_u(e8) != 0) != 0 {
		K = I
		goto ad
	}
v:
	K = b + 512
ad:
	d6 = *(*int64)(unsafe.Add(a, uint32(K)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d7
	goto c
P:
	an = base.I32_wrap_i64(aX)
	ao = base.I32_wrap_i64(U)
	if ao&-129 != 67 {
		goto ae
	}
	if an&-129 == 67 {
		goto af
	}
ae:
	if ao != an {
		goto b
	}
	if base.I32_trunc_sat_f64_u(bg) == base.I32_trunc_sat_f64_u(bf) {
		goto g
	}
	goto b
af:
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dI
	b1 = Fn3807(m, b+704, b+688)
	a = m.M
	if b1 == 0 {
		goto b
	}
	goto g
Z:
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dK
	Fn2475(m, b+3376, b+672)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aY
	dL = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dL
	if aY == 1 {
		H = b + 1296
		goto r
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dN
	Fn1533(m, b+3376, b+656)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	H = b + 3376
	goto r
t:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+1224))
	if b9 == 0 {
		goto E
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d0
	Fn1569(m, b+3376, b+560, 149072, b+544, 1540736, 1)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = d1
	e7 = *(*float64)(unsafe.Add(a, uint32(b)+3376))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = e7
	goto u
s:
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dW
	aq = Fn3820(m, b+592, b+576)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 2
	if aq == 1 {
		goto ag
	}
	bi = float64(0)
ah:
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = bi
	if aq != 1 {
		goto u
	}
	goto t
aa:
	bh = float64(1)
	goto ab
ag:
	bi = float64(1)
	goto ah
ac:
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d9
	goto c
F:
	cg = Fn3716(m, as, 72)
	a = m.M
	n = cg
	goto G
H:
	cl = Fn3716(m, ax, 72)
	a = m.M
	o = cl
	goto I
J:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(aB)
	goto K
L:
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ez
	Fn3826(m, b+1184, b+464, 88560, 1697984)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eF
	Fn2474(m, b+3376, b+448, b+432, b+416)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto l
M:
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	aD = 72
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(aC<<1)+uint32(_consts[5]))))
	O = aC * 12
	y = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[6])))
	cu = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[7])))
	if uint32(cu) <= uint32(y) {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[6]))) = y + aE
	cv = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(cv+int32(uint32(y)>>4)))) = uint8(aD)
	p = y
aj:
	z = i + p
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = p + 16
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = aF
	er = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = es
	Fn3788(m, p, aF, b+336)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(p)
	a6 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a6
	et = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ev
	Fn1784(m, b+3376, b+320, b+304)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	ew = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ex
	goto l
ai:
	cw = Fn3716(m, aE, aD)
	a = m.M
	p = cw
	goto aj
N:
	eM = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eN
	goto c
}
func Fn1360(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aQ, b, aR, aS, aT, aU, c, aV, l, aW, D, aX, aY, E, F, G int32
	var aZ, H, I, J, a0, a1, e, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, bc, bd, be, bf, bg, bh, n, bi, bj, o, bk, bl, bm, bn, bo int32
	var K, bp, p, bq, br, bs, bt, bu, bv, f, bw, bx, by, bz, bA, bB int32
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, q, bM, bN, r, bO, bP int32
	var bQ, bR, s, bS, bT, g, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, ca, cb, cc int32
	var d, L, cd, ce, cf, cg, ch, t, ci, N, j, cj, ck, cl, cm, cn int64
	var co, cp, cq, k, O, cr, cs, ct, cu, cv, cw, cx, cy, u, P, Q int64
	var cz, cA, cB, cC, cD, cE, R, S, cF, cG, T, U, cH, cI, cJ, cK int64
	var cL, cM, V, cN, cO, W, cP, cQ, cR, cS, cT, cU, X, cV, cW, cX int64
	var cY, Y, Z, cZ, c0, aa, c1, ab, ac, c2, c3, c4, c5, c6, c7, ad int64
	var ae, c8, c9, v, da, af, db, dc, dd, de, df, dg, dh, di, dj, dk int64
	var dl, dm, dn, do, dp, ag, dq, dr, ah, ai, ds, dt, aj, du, dv, ak int64
	var dw, dx, dy, dz, al, w, am, an, dA, dB, dC, dD, dE, dF, ao, ap int64
	var dG, dH, aq, dI, ar, dJ, dK, as, dL, dM, at, au, dN, dO, dP, dQ int64
	var av, aw, dR, dS, dT, dU, dV, dW, dX, dY, ax, dZ, d0, ay, d1, d2 int64
	var az, d3, d4, aA, aB, d5, d6, d7, d8, d9, ea int64
	var eb, aC, x, aD, aE, ec, ed, h, aF, y, aG, ee, i, aH, z, aI float64
	var ef, A, eg, eh, ei, ej, B, aJ, aK, aL, aM, ek, el, em, en, aN float64
	var aO, C, eo, ep, eq, er, aP float64
	aQ = m.G0
	b = aQ - 3456
	m.G0 = b
	if 33030144 <= uint32(b+1392) {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aR-(b+1392)) < 131073 {
		goto i
	}
	Fn1437(m, b+1392)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
i:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = d
	Fn1344(m, b+1376, l1)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, _consts[1]))
	c = aU + l1
	L = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	eb = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[42])))
	*(*float64)(unsafe.Add(a, uint32(l0))) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = L
	cd = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cd
	Fn3826(m, b+1328, b+864, 173472, 1395872)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 37
	aC = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = aC
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3600)))
	x = *(*float64)(unsafe.Add(a, uint32(c)+3592))
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = base.I64_extend_i32_u(l) & 255
	if 1 < uint32((l+-1)&255) {
		goto s
	}
	aD = float64(0)
	if base.F64_gt(x, aD)|base.F64_lt(x, aD) == 1 {
		goto j
	}
k:
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[43]))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
	en = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[44])))
	*(*float64)(unsafe.Add(a, uint32(l0))) = en
	if ak != 1 {
		goto t
	}
	dw = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = dx
u:
	al = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = al
	aN = *(*float64)(unsafe.Add(a, uint32(b)+3440))
	aO = base.F64_add(aN, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = aO
	bv = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[43]))) = uint8(bv)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = al
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = aN
	C = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	w = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	if w&-129 != 67 {
		goto l
	}
	f = base.I32_trunc_sat_f64_u(C)
	bw = *(*int32)(unsafe.Add(a, _consts[45]))
	if bw != f {
		goto v
	}
	bx = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = bx
v:
	by = *(*int32)(unsafe.Add(a, _consts[47]))
	if by != f {
		goto w
	}
	bz = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = bz
w:
	bA = *(*int32)(unsafe.Add(a, _consts[49]))
	if bA != f {
		goto x
	}
	bB = 0
	*(*int32)(unsafe.Add(a, _consts[50])) = bB
x:
	bC = *(*int32)(unsafe.Add(a, _consts[51]))
	if bC != f {
		goto y
	}
	bD = 0
	*(*int32)(unsafe.Add(a, _consts[52])) = bD
y:
	bE = *(*int32)(unsafe.Add(a, _consts[53]))
	if bE != f {
		goto z
	}
	bF = 0
	*(*int32)(unsafe.Add(a, _consts[54])) = bF
z:
	bG = *(*int32)(unsafe.Add(a, _consts[55]))
	if bG != f {
		goto A
	}
	bH = 0
	*(*int32)(unsafe.Add(a, _consts[56])) = bH
A:
	bI = *(*int32)(unsafe.Add(a, _consts[57]))
	if bI != f {
		goto B
	}
	bJ = 0
	*(*int32)(unsafe.Add(a, _consts[58])) = bJ
B:
	bK = *(*int32)(unsafe.Add(a, _consts[59]))
	if bK != f {
		goto l
	}
	bL = 0
	*(*int32)(unsafe.Add(a, _consts[60])) = bL
l:
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = w
	q = base.I32_wrap_i64(w)
	if q < 6 {
		goto b
	}
	if base.B2i32(base.I32_trunc_sat_f64_u(C) == 0)&base.B2i32(q == 7) != 0 {
		goto b
	}
	if q|128 == 195 {
		goto b
	}
	am = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = am
	an = 195
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = an
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = an
	Fn1775(m, b+3440, b+272, b+256)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dD
C:
	ao = 4684781001686122496
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ao
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ap
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dH
	Fn1720(m, b+3440, b+240, b+224)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aq
	dI = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dI
	r = base.I32_wrap_i64(aq)
	if r < 6 {
		goto c
	}
	eo = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	if base.B2i32(r == 7)&base.B2i32(base.I32_trunc_sat_f64_u(eo) == 0) != 0 {
		goto c
	}
	if r|128 == 195 {
		goto c
	}
	ar = 195
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ar
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dK
	as = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ar
	Fn1775(m, b+1248, b+208, b+192)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
D:
	at = 4685705965842989056
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = at
	au = 195
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = au
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = au
	Fn1720(m, b+3440, b+176, b+160)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dQ
	av = 4629700416936869888
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = av
	aw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aw
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dS
	Fn1877(m, b+1216, b+144, b+128)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	if dT != 1 {
		goto m
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	if dU != 1 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 1
	ep = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	eq = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_add(ep, eq)
d:
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = d2
E:
	az = 195
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = az
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d4
	aA = 4684781001686122496
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = az
	Fn1720(m, b+1360, b+48, b+32)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
F:
	aP = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	if aB&-129 != 67 {
		goto n
	}
	g = base.I32_trunc_sat_f64_u(aP)
	bU = *(*int32)(unsafe.Add(a, _consts[45]))
	if bU != g {
		goto G
	}
	bV = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = bV
G:
	bW = *(*int32)(unsafe.Add(a, _consts[47]))
	if bW != g {
		goto H
	}
	bX = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = bX
H:
	bY = *(*int32)(unsafe.Add(a, _consts[49]))
	if bY != g {
		goto I
	}
	bZ = 0
	*(*int32)(unsafe.Add(a, _consts[50])) = bZ
I:
	b0 = *(*int32)(unsafe.Add(a, _consts[51]))
	if b0 != g {
		goto J
	}
	b1 = 0
	*(*int32)(unsafe.Add(a, _consts[52])) = b1
J:
	b2 = *(*int32)(unsafe.Add(a, _consts[53]))
	if b2 != g {
		goto K
	}
	b3 = 0
	*(*int32)(unsafe.Add(a, _consts[54])) = b3
K:
	b4 = *(*int32)(unsafe.Add(a, _consts[55]))
	if b4 != g {
		goto L
	}
	b5 = 0
	*(*int32)(unsafe.Add(a, _consts[56])) = b5
L:
	b6 = *(*int32)(unsafe.Add(a, _consts[57]))
	if b6 != g {
		goto M
	}
	b7 = 0
	*(*int32)(unsafe.Add(a, _consts[58])) = b7
M:
	b8 = *(*int32)(unsafe.Add(a, _consts[59]))
	if b8 != g {
		goto n
	}
	b9 = 0
	*(*int32)(unsafe.Add(a, _consts[60])) = b9
n:
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aB
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = aP
	ca = *(*int32)(unsafe.Add(a, uint32(b)+1384))
	if ca != 0 {
		goto N
	}
	Fn3714(m, 42, 85048)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
j:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3568)))
	aE = *(*float64)(unsafe.Add(a, uint32(c)+3560))
	ec = *(*float64)(unsafe.Add(a, uint32(c)+3544))
	t = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3552)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = ec
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = aC
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = base.I64_extend_i32_u(D) & 255
	N = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1088)))
	ed = *(*float64)(unsafe.Add(a, uint32(c)+1080))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = N
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = j
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = t
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ck
	Fn2474(m, b+1264, b+832, b+816, b+800)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if cl == 1 {
		E = l0
		goto O
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cn
	Fn1533(m, b+3440, b+784)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	E = b + 3440
O:
	h = *(*float64)(unsafe.Add(a, uint32(E)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto P
	}
	G = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
Q:
	co = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	if co == 1 {
		H = b + 1264
		goto R
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cq
	Fn1533(m, b+1152, b+768)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	H = b + 1152
R:
	ee = *(*float64)(unsafe.Add(a, uint32(H)))
	i = base.F64_add(base.F64_sub(float64(32), ee), float64(-1))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto S
	}
	J = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
T:
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_s(G & base.I32_rotl(int32(-2), J))
	k = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = k
	O = 4629700416936869888
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = k
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cr
	Fn1877(m, b+1232, b+752, b+736)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	if cs != 1 {
		goto o
	}
	if D&255 != 1 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 1
	ef = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = base.F64_add(aE, ef)
U:
	A = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	u = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	if u&-129 != 67 {
		goto p
	}
	e = base.I32_trunc_sat_f64_u(A)
	a2 = *(*int32)(unsafe.Add(a, _consts[45]))
	if a2 != e {
		goto V
	}
	a3 = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = a3
V:
	a4 = *(*int32)(unsafe.Add(a, _consts[47]))
	if a4 != e {
		goto W
	}
	a5 = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = a5
W:
	a6 = *(*int32)(unsafe.Add(a, _consts[49]))
	if a6 != e {
		goto X
	}
	a7 = 0
	*(*int32)(unsafe.Add(a, _consts[50])) = a7
X:
	a8 = *(*int32)(unsafe.Add(a, _consts[51]))
	if a8 != e {
		goto Y
	}
	a9 = 0
	*(*int32)(unsafe.Add(a, _consts[52])) = a9
Y:
	ba = *(*int32)(unsafe.Add(a, _consts[53]))
	if ba != e {
		goto Z
	}
	bb = 0
	*(*int32)(unsafe.Add(a, _consts[54])) = bb
Z:
	bc = *(*int32)(unsafe.Add(a, _consts[55]))
	if bc != e {
		goto aa
	}
	bd = 0
	*(*int32)(unsafe.Add(a, _consts[56])) = bd
aa:
	be = *(*int32)(unsafe.Add(a, _consts[57]))
	if be != e {
		goto ab
	}
	bf = 0
	*(*int32)(unsafe.Add(a, _consts[58])) = bf
ab:
	bg = *(*int32)(unsafe.Add(a, _consts[59]))
	if bg != e {
		goto p
	}
	bh = 0
	*(*int32)(unsafe.Add(a, _consts[60])) = bh
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*float64)(unsafe.Add(a, uint32(l0))) = A
	n = base.I32_wrap_i64(u)
	if n < 6 {
		goto e
	}
	if base.B2i32(base.I32_trunc_sat_f64_u(A) == 0)&base.B2i32(n == 7) != 0 {
		goto e
	}
	if n|128 == 195 {
		goto e
	}
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = P
	Q = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = Q
	cz = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	cA = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cz
	Fn1775(m, b+3440, b+688, b+672)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cC
ac:
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = R
	S = 4684781001686122496
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = R
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cG
	Fn1720(m, b+1280, b+656, b+640)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+1288))
	if o < 6 {
		goto f
	}
	eg = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	if base.B2i32(o == 7)&base.B2i32(base.I32_trunc_sat_f64_u(eg) == 0) != 0 {
		goto f
	}
	if o|128 == 195 {
		goto f
	}
	T = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = T
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = U
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = U
	Fn1775(m, b+3440, b+624, b+608)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cK
ad:
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = V
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cO
	W = 4685705690965082112
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = V
	Fn1720(m, b+1248, b+592, b+576)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	if cP != 1 {
		goto q
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	if cQ != 1 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 1
	eh = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	ei = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = base.F64_add(eh, ei)
ae:
	X = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[61]))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	ej = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[62])))
	*(*float64)(unsafe.Add(a, uint32(l0))) = ej
	if X != 1 {
		goto af
	}
	cV = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = cW
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 1
	B = *(*float64)(unsafe.Add(a, uint32(b)+3440))
	aJ = float64(1)
	aK = base.F64_add(B, aJ)
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = aK
	bo = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[61]))) = uint8(bo)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[62]))) = aK
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	aL = float64(0)
	K = base.F64_gt(B, aL)
	if K != 0 {
		goto ah
	}
	aM = aL
ai:
	*(*float64)(unsafe.Add(a, uint32(l0))) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = B
	if K == 0 {
		goto aj
	}
	Y = 4629700416936869888
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = Y
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = Z
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Z
	Fn1877(m, b+3440, b+512, b+496)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aa
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = c1
	p = base.I32_wrap_i64(aa)
	if p < 6 {
		goto g
	}
	ek = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	if base.B2i32(p == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ek) == 0) != 0 {
		goto g
	}
	if p|128 == 195 {
		goto g
	}
	ab = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ab
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ac
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ac
	Fn1775(m, b+3440, b+480, b+464)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = c5
ak:
	ad = 4680628146268012544
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ad
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ae
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c9
	Fn1720(m, b+3440, b+448, b+432)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = v
	da = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = da
	af = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	if af&4294967167 != 67 {
		goto al
	}
	if v&4294967167 != 67 {
		goto h
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = de
	Fn3800(m, b+3440, b+384, b+368)
	a = m.M
	df = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dg
r:
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = do
aj:
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	if dp&4294967167 != 67 {
		goto am
	}
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ag
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dr
	ah = 4684781001686122496
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ag
	Fn3800(m, l0, b+320, b+304)
	a = m.M
an:
	du = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = dv
	goto F
s:
	if l&255 == 0 {
		goto k
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ch
	aW = Fn3700(m, b+848)
	a = m.M
	if aW == 0 {
		goto k
	}
	goto j
P:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		F = 0
		goto ao
	}
	aF = float64(4.294967296e+09)
	y = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), aF)), h)
	if base.F64_lt(y, float64(0)) != 0 {
		goto ap
	}
	aG = y
aq:
	F = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aG))
ao:
	G = F
	goto Q
ap:
	aG = base.F64_add(y, aF)
	goto aq
S:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		I = 0
		goto ar
	}
	aH = float64(4.294967296e+09)
	z = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), aH)), i)
	if base.F64_lt(z, float64(0)) != 0 {
		goto as
	}
	aI = z
at:
	I = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aI))
ar:
	J = I
	goto T
as:
	aI = base.F64_add(z, aH)
	goto at
o:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cw
	Fn1984(m, b+3440, b+720, b+704)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cy
	goto U
e:
	cD = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cE
	goto ac
f:
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cM
	goto ad
q:
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cU
	Fn1984(m, b+1360, b+560, b+544)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto ae
af:
	cX = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cY
	Fn1524(m, b+3440, b+528)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto ag
ah:
	aM = aJ
	goto ai
g:
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = c7
	goto ak
h:
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dk
	Fn1603(m, b+3440, b+416, b+400)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dm
	goto r
al:
	if af != 1 {
		goto h
	}
	if v != 1 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 1
	el = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	em = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_add(el, em)
	goto r
am:
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ai
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dt
	aj = 4684781001686122496
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ai
	Fn1603(m, l0, b+352, b+336)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto an
t:
	dy = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dz
	Fn1524(m, b+3440, b+288)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto u
b:
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dF
	goto C
c:
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dM
	goto D
m:
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dY
	Fn1984(m, b+1200, b+112, b+96)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+1208))
	if s < 6 {
		goto d
	}
	er = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	if base.B2i32(s == 7)&base.B2i32(base.I32_trunc_sat_f64_u(er) == 0) != 0 {
		goto d
	}
	if s|128 == 195 {
		goto d
	}
	ax = 195
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ax
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d0
	ay = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	Fn1775(m, b+1184, b+80, b+64)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto E
N:
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b))) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d8
	Fn1569(m, b+3440, b+16, 148144, b, 1395944, 1)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ea
	m.G0 = b + 3456
	return
}
func Fn1361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var t, aT, b, X, l, j, u, v, w, Y, aU, aV, aW, aX, aY, aZ int32
	var k, Z, n, o, a0, aa, N, ab, r, a1, O, F, ac, a2, a3, ad int32
	var ae, a4, a5, af, P, Q, G, ag, a6, a7, ah, a8, ai, a9, aj, ak int32
	var x, y, z, A, B, al, ba, bb, bc, bd, g, h, d, e, c, be int32
	var bf, bg, bh, bi, am, bj, bk, an, bl, ao, bm, bn, bo, bp, bq, br int32
	var bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, ap, aq, R int32
	var ar, as, bF, S, bG, bH, bI, bJ, bK, bL int32
	var C, at, p, D, au, T, av, bM, s, aw, U, ax, E, f, bN, ay float64
	var H, az, V, bO, aA, aB, bP, aC, bQ, bR, bS float64
	var i, bT, bU, aD, aE, bV, bW, J, bX, bY, bZ, b0, b1, b2, b3, b4 int64
	var aF, b5, b6, b7, b8, b9, aG, aH, ca, cb, K, cc, cd, ce, cf, cg int64
	var ch, ci, cj, aI, aJ, aK, aL, ck, cl, cm, cn, aM, q, co, cp, cq int64
	var I, cr, cs, W, aN, ct, cu, cv, aO, cw, cx, aP, cy, cz, cA, cB int64
	var cC, cD, cE, aQ, aR, cF, cG, cH, cI, cJ, cK, cL, cM, cN, L, cO int64
	var cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4 int64
	var c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, aS int64
	_, _, _, _, _ = a3, a5, a6, bb, bf
	t = 0
	aT = m.G0
	b = aT - 3328
	m.G0 = b
	X = -1
	l = t
	j = t
	u = t
	v = t
	w = t
	C = float64(0)
	Y = t
o:
	if X == 1 {
		x = l
		y = j
		z = u
		A = v
		B = w
		E = C
		al = Y
		goto g
	}
	if 33030144 <= uint32(b+1232) {
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aU-(b+1232)) < 131073 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3304)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3308)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+3312)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3316)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+3320)) = C
	Fn1437(m, b+1232)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
h:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3304)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3308)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+3312)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3316)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+3320)) = C
	bT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bU
	Fn3826(m, b+1200, b+680, 148144, 1618064)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = aE
	bV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bW
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3304)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3308)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+3312)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3316)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+3320)) = C
	bX = *(*int64)(unsafe.Add(a, uint32(l4)))
	bY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = J
	bZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	b0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bZ
	Fn2479(m, b+1040, b+664, b+648, b+632, b+616)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3304)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3308)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+3312)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3316)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+3320)) = C
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = b4
	Fn3826(m, b+1008, b+600, 122232, 1618136)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aF
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = b5
	aZ = *(*int32)(unsafe.Add(a, _consts[1]))
	k = aZ + l1
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(k)+3344)))
	at = *(*float64)(unsafe.Add(a, uint32(k)+3336))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = base.I64_extend_i32_u(Z) & 255
	n = b + 1208
	o = b + 1176
	p = base.F64_convert_i32_u(l1)
	if aF != 1 {
		goto p
	}
	aa = b + 1200
q:
	D = *(*float64)(unsafe.Add(a, uint32(aa)))
	if base.F64_lt(base.F64_abs(D), float64(9.223372036854776e+18)) == 0 {
		goto r
	}
	ab = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(D))
	r = l
s:
	if Z&255 == 1 {
		s = at
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3304)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3308)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3312)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3316)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+3320)) = p
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = b9
	Fn1533(m, b+976, b+568)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	bM = *(*float64)(unsafe.Add(a, uint32(b)+976))
	s = bM
t:
	if base.F64_lt(base.F64_abs(s), float64(9.223372036854776e+18)) == 0 {
		goto u
	}
	F = j
	ac = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
v:
	if ac&ab == 0 {
		g = r
		h = F
		d = n
		e = o
		c = k
		f = p
		goto i
	}
	aG = 2
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aG
	aH = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+3304)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3308)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3312)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3316)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+3320)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aH
	Fn1341(m, b+944, l1, b+552)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = 0
	ad = *(*int32)(unsafe.Add(a, _consts[63]))
	ae = ad + 1
	*(*int32)(unsafe.Add(a, _consts[63])) = ae
	a4 = *(*int32)(unsafe.Add(a, _consts[64]))
	if ad < a4 {
		ai = ae
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3304)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+3308)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3312)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3316)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+3320)) = p
	a5 = 0
	af = *(*int32)(unsafe.Add(a, _consts[63]))
	P = *(*int32)(unsafe.Add(a, _consts[64]))
	if af <= P {
		ag = P
		goto w
	}
	Q = P
x:
	if Q != 0 {
		goto y
	}
	G = 8
z:
	if G < af {
		Q = G
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = G
	ag = G
w:
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[65]))
	ah = Fn1433(m, a7, ag*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[65])) = ah
	if ah != 0 {
		goto A
	}
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aS
	*(*int64)(unsafe.Add(a, uint32(l0))) = aS
	m.G0 = b + 3328
	return
d:
	goto B
a:
	bE = int32(m.ExcTag)
	dj = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bE == 0 {
		goto C
	}
	m.ExcPending = 1
D:
	return
b:
	aC = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+1192))
	switch bu {
	case 0:
		goto E
	default:
	case 7:
		goto F
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+3316)) = c
	cN = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(e))) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3304)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3308)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3312)) = e
	bQ = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = bQ
	*(*float64)(unsafe.Add(a, uint32(b)+3320)) = f
	Fn1521(m, b+1136, 2)
	a = m.M
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3304)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3308)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3312)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3316)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3320)) = f
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = L
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cV
	Fn3653(m, b+768, b+168, b+152, b+136, b+120, b+104)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cX
G:
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = c1
	bw = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bw != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3304)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3308)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3312)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3316)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3320)) = f
	Fn3714(m, 42, 85048)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto c
I:
	bN = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(d))) = 2
	am = base.I32_trunc_sat_f64_u(bN)
	if am != 0 {
		goto J
	}
	ay = float64(1)
K:
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = ay
	if am != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3304)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3308)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3312)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3316)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3320)) = f
	bj = 0
	bk = *(*int32)(unsafe.Add(a, _consts[33]))
	an = Fn3694(m, bj, 6)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, _consts[1]))
	ao = an + bl
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(ao))) = bk + 209
	aM = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aM
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(an)
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3304)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3308)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3312)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3316)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aM
	co = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = q
	cp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cq
	Fn355(m, b+864, b+424, l1, b+408, b+392, b+376)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	H = *(*float64)(unsafe.Add(a, uint32(b)+864))
	I = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = H
	if 1 < uint64(I+-1) {
		goto L
	}
	az = float64(0)
	if base.F64_gt(H, az)|base.F64_lt(H, az) != 1 {
		goto e
	}
	W = I
	V = H
l:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(e))) = 37
	*(*float64)(unsafe.Add(a, uint32(l3))) = V
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3304)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3308)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3312)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3320)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3316)) = c
	bO = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[66])))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = bO
	aN = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[67]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aN
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cv
	Fn2493(m, b+1104, b+344, b+328)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	if 1 < uint64(aO+-1) {
		goto M
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	aB = float64(0)
	if base.F64_gt(aA, aB)|base.F64_lt(aA, aB) != 1 {
		goto f
	}
	goto b
N:
	bf = 0
	bg = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, _consts[63])) = bg + -1
	aK = 2
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aK
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aL
	ck = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ck
	cl = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3304)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3308)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3312)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3316)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+3320)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aL
	Fn1341(m, b+880, l1, b+536)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3304)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3308)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3312)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3316)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+3320)) = E
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cn
	Fn3712(m, b+520)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto c
i:
	be = *(*int32)(unsafe.Add(a, uint32(b)+1192))
	if be == 0 {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = 0
	goto b
g:
	if al != 0 {
		goto N
	}
	ca = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cb
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3304)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3308)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3312)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3316)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+3320)) = E
	cc = *(*int64)(unsafe.Add(a, uint32(l4)))
	cd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = K
	ce = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	cf = *(*int64)(unsafe.Add(a, uint32(l5)))
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ce
	Fn2479(m, b+928, b+504, b+488, b+472, b+456)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, _consts[63])) = bc + -1
	ci = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cj
	aI = 2
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aI
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3304)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3308)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3312)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3316)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+3320)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aJ
	Fn1341(m, b+880, l1, b+440)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	g = x
	h = y
	d = z
	e = A
	c = B
	f = E
	goto i
p:
	*(*int32)(unsafe.Add(a, uint32(b)+3304)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3308)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3312)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3316)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+3320)) = p
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b7
	Fn1533(m, b+992, b+584)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	aa = b + 992
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(b)+3304)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3308)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3312)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3316)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+3320)) = p
	if 9218868437227405311 < base.I64_reinterpret_f64(D)&9223372036854775807 {
		N = 0
		goto O
	}
	au = float64(4.294967296e+09)
	T = base.F64_copysign(base.F64_sub(D, base.F64_mul(base.F64_trunc(base.F64_mul(D, float64(2.3283064365386963e-10))), au)), D)
	if base.F64_lt(T, float64(0)) != 0 {
		goto P
	}
	av = T
Q:
	N = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(av))
O:
	ab = N
	r = N
	goto s
P:
	av = base.F64_add(T, au)
	goto Q
u:
	*(*int32)(unsafe.Add(a, uint32(b)+3304)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3308)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3312)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3316)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+3320)) = p
	if 9218868437227405311 < base.I64_reinterpret_f64(s)&9223372036854775807 {
		O = 0
		goto R
	}
	aw = float64(4.294967296e+09)
	U = base.F64_copysign(base.F64_sub(s, base.F64_mul(base.F64_trunc(base.F64_mul(s, float64(2.3283064365386963e-10))), aw)), s)
	if base.F64_lt(U, float64(0)) != 0 {
		goto S
	}
	ax = U
T:
	O = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ax))
R:
	F = O
	ac = O
	goto v
S:
	ax = base.F64_add(U, aw)
	goto T
j:
	a9 = *(*int32)(unsafe.Add(a, _consts[65]))
	aj = a9 + ai*164 + -164
	ak = b + 700
	if ak == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	x = r
	y = F
	z = n
	A = o
	B = k
	E = p
	al = 0
	goto g
A:
	a8 = *(*int32)(unsafe.Add(a, _consts[63]))
	ai = a8
	goto j
y:
	G = Q << 1
	goto z
U:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	ay = float64(0)
	goto K
e:
	W = 195
	V = float64(89192)
	goto l
L:
	if I == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3304)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3308)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3312)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3316)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3320)) = f
	cr = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cs
	bn = Fn3700(m, b+360)
	a = m.M
	if bn != 0 {
		W = I
		V = H
		goto l
	}
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(b)+3316)) = c
	aP = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[67]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aP
	bP = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[66])))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3304)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3308)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3312)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aP
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cA
	Fn2502(m, b+816, b+296, b+280)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3304)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3308)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3312)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3316)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3320)) = f
	cB = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cB
	cC = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cC
	Fn3826(m, b+1072, b+264, 84560, 1618208)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3304)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3308)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3312)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3316)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3320)) = f
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cE
	Fn3826(m, b+1056, b+248, 84576, 1618280)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	aQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aQ
	aR = 4686949238616096768
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3304)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3308)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3312)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3316)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3320)) = f
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aQ
	cJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cK
	Fn2479(m, b+800, b+232, b+216, b+200, b+184)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cM
	goto b
M:
	if aO == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3304)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3308)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3312)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3316)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3320)) = f
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cx
	bp = Fn3700(m, b+312)
	a = m.M
	if bp != 0 {
		goto b
	}
	goto f
m:
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cZ
	goto G
F:
	if base.I32_trunc_sat_f64_u(aC) == 0 {
		goto m
	}
	goto k
E:
	if base.I32_trunc_sat_f64_u(aC) != 0 {
		goto k
	}
	goto m
H:
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3304)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3308)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3312)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3316)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3320)) = f
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c5
	Fn1569(m, b+736, b+88, 148144, b+72, 1618352, 1)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = c7
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3304)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3308)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3312)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3316)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3320)) = f
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c9
	Fn3826(m, b+720, b+56, 147208, 1618424)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(d)))
	if dc != 1 {
		goto d
	}
	bR = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	if base.F64_ne(bR, float64(0)) != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3304)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3308)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3312)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3316)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3320)) = f
	dd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = de
	Fn3826(m, b+1168, b+40, 146216, 1618496)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e)))
	if bB != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3304)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3308)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3312)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3316)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3320)) = f
	Fn3714(m, 42, 85048)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto c
V:
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3304)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3308)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3312)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3316)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3320)) = f
	df = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = di
	Fn1569(m, b+704, b+24, 157224, b+8, 1618568, 1)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto d
C:
	ap = int32(dj)
	m.G0 = b
	aq = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	R = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = b + 700
	as = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if as == 0 {
		goto n
	}
	if ar == 0 {
		goto n
	}
	bF = *(*int32)(unsafe.Add(a, uint32(R)))
	if bF == ar {
		goto W
	}
	S = 0
X:
	if S != 0 {
		bS = *(*float64)(unsafe.Add(a, uint32(b)+3320))
		bG = *(*int32)(unsafe.Add(a, uint32(b)+3316))
		bH = *(*int32)(unsafe.Add(a, uint32(b)+3312))
		bI = *(*int32)(unsafe.Add(a, uint32(b)+3308))
		bJ = *(*int32)(unsafe.Add(a, uint32(b)+3304))
		bK = *(*int32)(unsafe.Add(a, uint32(b)+3300))
		X = S
		l = bJ
		j = bK
		u = bI
		v = bH
		w = bG
		C = bS
		Y = aq
		goto o
	}
	Fn21(m, R, aq)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	S = as
	goto X
}
func Fn1613(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, c6, c7, c8, c9, da, db, bd, aD, dc, dd, be, bf, aE, bg, aF int64
	var bh, bi, T, bj, bk, bl, de, df, dg, bm, aG, dh, di, bn, bo, aH int64
	var bp, aI, bq, br, U, bs, bt, bu, dj, dk, dl, dm, dn, do, dp, dq int64
	var dr, ds, bv, dt, du, dv, dw, dx, dy, dz, dA, bw, dB, bx, V, dC int64
	var dD, dE, by, W, dF, dG, dH, bz, bA, dI, dJ, bB, X, dK, dL, dM int64
	var bC, Y, dN, dO, dP, bD, bE, Z, dQ, dR, bF, bG, bH, bI, dS, dT int64
	var bJ, bK, dU, dV, dW, dX, dY, dZ, bL, bM, bN, d0, d1, bO, bP, d2 int64
	var d3, d4, d5, aa, d6, d7, bQ, d8, ab, d9, ea, bR, eb, ac, ec, ed int64
	var bS, bT, bU, ee, ef, bV, bW, eg, eh, ei, ej, bX, bY, ek, el, em int64
	var en, eo, ep int64
	var eq, b, r, s, e, bZ, g, h, aJ, b0, J, t, u, b1, v, aK int32
	var er, b2, b3, ad, b4, aL, b5, b6, b7, o, es, w, K, et, eu, ev int32
	var aM, ew, ae, aN, x, ex, ey, ez, eA, eB, aO, eC, eD, eE, eF, b8 int32
	var af, aP, y, eG, eH, eI, eJ, eK, z, L, eL, eM, eN, aQ, eO, ag int32
	var aR, A, eP, eQ, eR, eS, eT, aS, eU, eV, eW, eX, N, eY, b9, ca int32
	var aT, cb, eZ, cc, cd, e0, aU, d, ce, cf, aV, cg, O, B, c, aW int32
	var aX, e1, ch, p, e2, ci, P, e3, C, ah, cj, e4, ck, aY, aZ, a0 int32
	var e5, cl, D, Q, a1, e6, e7, cm, cn, a2, co, f, cp, e8, E, e9 int32
	var fa, cq, R, ai, F, fb, fc, cr, a3, aj, fd, ak, al, cs, am, an int32
	var ct, fe, cu, cv, a4, ao, ff, fg, fh, fi, G, cw, cx, ap, cy, fj int32
	var fk, aq, cz, cA, cB, fl, fm, cC, fn, fo, fp, ar, fq, fr, a5, as int32
	var cD, at, au, cE, fs, cF, cG, a6, av, ft, fu, fv, fw, k, cH, cI int32
	var aw, cJ, cK, cL, a7, ax, fx, fy, fz, fA, H, fB, cM, ay, cN, a8 int32
	var cO, az, cP, cQ, cR, cS, a9, aA, fC, fD, fE, fF, I, fG, cT, aB int32
	var cU, ba, cV, fH, fI, fJ, fK int32
	var fL, fM, cW, cX, fN, l, cY, cZ, bb, c0, c1, c2, fO, n, fP, S float64
	var i, q, c3, bc, aC, fQ, c4, c5, fR, fS float64
	_, _, _, _, _, _, _ = eu, eC, eF, eM, eU, eX, eY
	j = 0
	eq = m.G0
	b = eq - 1120
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = j
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	fL = *(*float64)(unsafe.Add(a, uint32(l1)))
	s = r + base.I32_trunc_sat_f64_u(fL)
	e = int32(*(*uint16)(unsafe.Add(a, uint32(s)+6)))
	bZ = *(*int32)(unsafe.Add(a, uint32(s)+12))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(s)+4)))
	fM = *(*float64)(unsafe.Add(a, uint32(l2)))
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 2
	if h == 67 {
		goto w
	}
	cW = float64(0)
x:
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = cW
	aJ = base.I32_trunc_sat_f64_u(fM)
	b0 = 2147483647
	if uint32(aJ) < uint32(b0) {
		goto y
	}
	J = b0
z:
	t = r + J
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 2
	b1 = g & 144
	if b1 != 0 {
		goto A
	}
	cX = float64(0)
B:
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = cX
	if b1 == 0 {
		goto C
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = c7
C:
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = c9
	v = r + bZ
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(v)+4)))
	er = int32(*(*uint8)(unsafe.Add(a, uint32(v)+3)))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(v)+6)))
	b4 = (ad+e)<<3 + 1536
	aL = *(*int32)(unsafe.Add(a, _consts[70]))
	if aL < b4 {
		goto D
	}
	fN = *(*float64)(unsafe.Add(a, _consts[71]))
	cZ = fN
E:
	*(*int32)(unsafe.Add(a, _consts[72])) = base.I32_trunc_sat_f64_u(cZ)
	if u < l4+b3 {
		goto b
	}
	aT = bZ + 40
	if g&32 == 0 {
		goto F
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dn
	cb = Fn2065(m, aT, J, u, b+800, b+784, g, e, ad, l4)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	if cb == -1 {
		goto b
	}
	ai = l4
	F = cb
k:
	fb = 0
	*(*int32)(unsafe.Add(a, _consts[73])) = ai
	if g&33 == fb {
		cr = ai
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = F
	fc = *(*int32)(unsafe.Add(a, _consts[73]))
	cr = fc
G:
	dx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dA
	Fn1614(m, b+1104, b+704, b+688, cr, F, e)
	a = m.M
	switch l3 + -1 {
	case 0:
		goto H
	case 1:
		goto I
	default:
	}
	a3 = 0
	aj = *(*int32)(unsafe.Add(a, _consts[72]))
	fd = *(*int32)(unsafe.Add(a, _consts[73]))
	ak = e + 1
	if a3 < ak {
		goto J
	}
	al = a3
K:
	cs = 4
	if cs < al {
		goto L
	}
	am = cs
M:
	if 16777217 <= al {
		goto N
	}
	an = am << 3
	ct = an + 16
	if uint32(ct) < 8193 {
		goto O
	}
	fe = Fn3716(m, ct, 72)
	a = m.M
	G = fe
l:
	cw = 0
	cx = *(*int32)(unsafe.Add(a, _consts[1]))
	ap = cx + G
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = cw
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = am
	cy = G + 16
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = cy
	*(*int32)(unsafe.Add(a, uint32(ap))) = a3
	if an == cw {
		goto P
	}
	base.MemoryFill(m, cx+cy, int32(0), an)
P:
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(G)
	bw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bw
	dB = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dB
	c3 = base.F64_convert_i32_u(aJ)
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 0
	bc = base.F64_convert_i32_s(F)
	aC = base.F64_convert_i32_s(fd)
	if h != 195 {
		goto Q
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = aC
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = bc
	bx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bx
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = V
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = V
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dE
	Fn2118(m, b+944, b+624, b+608, b+592)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
R:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bA
	fQ = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	Fn3799(m, b+1104, base.I32_trunc_sat_f64_u(fQ), b+576)
	a = m.M
	if e == 0 {
		goto S
	}
	aq = r + aj
	cz = e
T:
	cA = *(*int32)(unsafe.Add(a, uint32(aq)))
	if cA == -1 {
		goto m
	}
	cB = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	if cB == -1 {
		goto m
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dJ
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 0
	c4 = base.F64_convert_i32_s(cB)
	c5 = base.F64_convert_i32_s(cA)
	if h != 195 {
		goto U
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = c5
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = c4
	bB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bB
	X = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = X
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = X
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dM
	Fn2118(m, b+944, b+496, b+480, b+464)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
V:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bE
	fR = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	Fn3799(m, b+1104, base.I32_trunc_sat_f64_u(fR), b+448)
	a = m.M
W:
	cC = cz + -1
	if cC != 0 {
		aq = aq + 8
		cz = cC
		goto T
	}
S:
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dR
	Fn1777(m, b+1104, b+432)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = aC
	fS = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(fS))
	bF = 7
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bF
	bG = 4676657260024299520
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bG
	bH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bH
	bI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bI
	dS = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dT
	Fn1821(m, b+1104, b+416, b+400, b+384, 14)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	bJ = 4676659459047555072
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bJ
	bK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bK
	dU = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dX
	Fn1821(m, b+1104, b+368, b+352, b+336, 14)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)+16))
	dY = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dZ
	if ar != 0 {
		goto X
	}
	bL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bL
Y:
	bO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bO
	bP = 4676661658070810624
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bP
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bO
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d5
	Fn1821(m, b+1104, b+288, b+272, b+256, 14)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	if g&64 == 0 {
		goto Z
	}
	a5 = 0
	if a5 < ak {
		goto aa
	}
	as = a5
ab:
	cD = 4
	if cD < as {
		goto ac
	}
	at = cD
ad:
	if 16777217 <= as {
		goto ae
	}
	au = at << 3
	cE = au + 16
	if uint32(cE) < 8193 {
		goto af
	}
	fs = Fn3716(m, cE, 72)
	a = m.M
	k = fs
n:
	cH = 0
	cI = *(*int32)(unsafe.Add(a, _consts[1]))
	aw = cI + k
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = cH
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = at
	cJ = k + 16
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = cJ
	*(*int32)(unsafe.Add(a, uint32(aw))) = a5
	if au == cH {
		goto ag
	}
	base.MemoryFill(m, cI+cJ, int32(0), au)
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(k)
	cK = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(cK<<1)+uint32(_consts[5]))))
	a7 = cK * 12
	ax = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[6])))
	fx = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[7])))
	if uint32(fx) <= uint32(ax) {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[6]))) = ax + cL
	fy = *(*int32)(unsafe.Add(a, _consts[8]))
	fz = 72
	*(*uint8)(unsafe.Add(a, uint32(fy+int32(uint32(ax)>>4)))) = uint8(fz)
	H = ax
ai:
	fB = 0
	cM = *(*int32)(unsafe.Add(a, _consts[1]))
	ay = cM + H
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = fB
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = 4
	cN = H + 16
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = cN
	*(*int32)(unsafe.Add(a, uint32(ay))) = 0
	base.MemoryFill(m, cM+cN, int32(0), int32(32))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = aC
	aa = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aa
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d6
	a8 = b + 1104
	Fn3799(m, a8, H, b+240)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aa
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d7
	Fn3799(m, a8, H, b+224)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(H)
	bQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bQ
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d8
	Fn3799(m, a8, k, b+208)
	a = m.M
	if e == 0 {
		goto aj
	}
	cO = e
	az = r + aj
ak:
	cP = *(*int32)(unsafe.Add(a, uint32(az)))
	if cP == -1 {
		goto o
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(az+4)))
	if cQ == -1 {
		goto o
	}
	cR = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(cR<<1)+uint32(_consts[5]))))
	a9 = cR * 12
	aA = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[6])))
	fC = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[7])))
	if uint32(fC) <= uint32(aA) {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[6]))) = aA + cS
	fD = *(*int32)(unsafe.Add(a, _consts[8]))
	fE = 72
	*(*uint8)(unsafe.Add(a, uint32(fD+int32(uint32(aA)>>4)))) = uint8(fE)
	I = aA
am:
	fG = 0
	cT = *(*int32)(unsafe.Add(a, _consts[1]))
	aB = cT + I
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = fG
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = 4
	cU = I + 16
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = cU
	*(*int32)(unsafe.Add(a, uint32(aB))) = 0
	base.MemoryFill(m, cT+cU, int32(0), int32(32))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_s(cP)
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ab
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d9
	ba = b + 1104
	Fn3799(m, ba, I, b+176)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_s(cQ)
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ab
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ea
	Fn3799(m, ba, I, b+160)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(I)
	bR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bR
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eb
	Fn3799(m, ba, k, b+144)
	a = m.M
an:
	cV = cO + -1
	if cV != 0 {
		cO = cV
		az = az + 8
		goto ak
	}
aj:
	ec = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ed
	Fn1777(m, b+1024, b+128)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	if ar != 0 {
		goto ao
	}
	bS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bS
p:
	bV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bV
	bW = 4676661658070810624
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bW
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bV
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ej
	Fn1821(m, b+1104, b+80, b+64, b+48, 14)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	bX = 4676663857094066176
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bX
	bY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bY
	ek = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b))) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = en
	Fn1821(m, b+1104, b+32, b+16, b, 14)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
Z:
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ep
d:
	m.G0 = b + 1120
	return
w:
	cW = float64(1)
	goto x
y:
	J = aJ
	goto z
A:
	cX = float64(1)
	goto B
D:
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 1
	if aL != 0 {
		goto ap
	}
	l = float64(1024)
aq:
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = l
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto q
	}
	b7 = base.I32_trunc_sat_f64_s(l)
ar:
	o = b7
as:
	if o < b4 {
		o = o << 1
		goto as
	}
	if uint32(o) < 8193 {
		goto at
	}
	es = m.G0
	w = es - 32
	m.G0 = w
	K = o
r:
	et = *(*int32)(unsafe.Add(a, _consts[74]))
	if et != 0 {
		goto au
	}
	Fn3718(m)
	a = m.M
	goto r
ap:
	l = base.F64_convert_i32_s(aL)
	goto aq
q:
	if base.F64_lt(l, float64(0)) != 0 {
		goto av
	}
	b5 = 2147483647
aw:
	if base.F64_ne(l, l) != 0 {
		goto ax
	}
	b6 = b5
ay:
	b7 = b6
	goto ar
av:
	b5 = -2147483648
	goto aw
ax:
	b6 = 0
	goto ay
e:
	*(*int64)(unsafe.Add(a, _consts[75])) = 195
	eY = 0
	*(*int32)(unsafe.Add(a, _consts[70])) = o
	b9 = 2147483647
	if uint32(N) < uint32(b9) {
		goto az
	}
	ca = b9
aA:
	cY = base.F64_convert_i32_u(ca)
	*(*float64)(unsafe.Add(a, _consts[71])) = cY
	cZ = cY
	goto E
at:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[76]))))
	af = int32(*(*uint16)(unsafe.Add(a, uint32(b8<<1)+uint32(_consts[5]))))
	aP = b8 * 12
	y = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[6])))
	eG = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[7])))
	if uint32(eG) <= uint32(y) {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[6]))) = y + af
	eH = 0
	eI = *(*int32)(unsafe.Add(a, _consts[8]))
	eJ = 254
	*(*uint8)(unsafe.Add(a, uint32(eI+int32(uint32(y)>>4)))) = uint8(eJ)
	if af == eH {
		N = y
		goto e
	}
	base.MemoryFill(m, r+y, int32(0), af)
	N = y
	goto e
aC:
	N = aO
	goto e
aD:
	eC = 0
	eD = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(w+16))) = eD
	*(*int32)(unsafe.Add(a, uint32(w))) = K
	de = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = int64(uint64(de) >> 20)
	eE = *(*int32)(unsafe.Add(a, _consts[79]))
	eF = Fn3688(m, eE, 33562026, w)
	a = m.M
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = w + 32
	goto aC
aE:
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[6]))) = x + ae
	ey = *(*int32)(unsafe.Add(a, _consts[8]))
	ez = -2
	*(*uint8)(unsafe.Add(a, uint32(ey+int32(uint32(x)>>4)))) = uint8(ez)
	if ae == 0 {
		aO = x
		goto h
	}
	eA = 0
	eB = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, eB+x, eA, ae)
	aO = x
	goto h
au:
	eu = 0
	da = *(*int64)(unsafe.Add(a, _consts[80]))
	db = *(*int64)(unsafe.Add(a, _consts[81]))
	bd = da + db
	aD = int64(*(*uint32)(unsafe.Add(a, _consts[82])))
	dc = *(*int64)(unsafe.Add(a, _consts[83]))
	if dc < 51 {
		aF = aD
		goto aF
	}
	dd = *(*int64)(unsafe.Add(a, _consts[84]))
	be = dd << 1
	bf = 134217728
	if be < bf {
		goto aG
	}
	aE = bf
aH:
	if aD < aE {
		goto aI
	}
	bg = aD
aJ:
	aF = bg
aF:
	bh = 134217728
	bi = int64(*(*uint32)(unsafe.Add(a, _consts[77])))
	if uint64(bi) < uint64(bh) {
		goto aK
	}
	T = 0
aL:
	bj = 1048576
	if uint64(bj) < uint64(T) {
		goto aM
	}
	bk = bj
aN:
	if uint64(T) < uint64(aF) {
		goto aO
	}
	bl = aF
aP:
	if bd < bl {
		goto aQ
	}
	*(*int64)(unsafe.Add(a, _consts[80])) = 0
	Fn3737(m, bd)
	a = m.M
aQ:
	if uint32(K) < 8193 {
		goto aR
	}
	ev = Fn3738(m, K, 0)
	a = m.M
	aO = ev
	goto h
aG:
	aE = be
	goto aH
aI:
	bg = aE
	goto aJ
aK:
	T = int64(uint64(bh-bi) >> 2)
	goto aL
aM:
	bk = T
	goto aN
aO:
	bl = bk
	goto aP
aR:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(K+7)>>3))+uint32(_consts[76]))))
	ew = Fn3736(m, aM)
	a = m.M
	if ew == 0 {
		goto aD
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(aM<<1)+uint32(_consts[5]))))
	aN = aM * 12
	x = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[6])))
	ex = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[7])))
	if uint32(ex) <= uint32(x) {
		K = ae
		goto r
	}
	goto aE
aB:
	eK = m.G0
	z = eK - 32
	m.G0 = z
	L = af
s:
	eL = *(*int32)(unsafe.Add(a, _consts[74]))
	if eL != 0 {
		goto aS
	}
	Fn3718(m)
	a = m.M
	goto s
aT:
	N = aS
	goto e
aU:
	eU = 0
	eV = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(z+16))) = eV
	*(*int32)(unsafe.Add(a, uint32(z))) = L
	dj = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = int64(uint64(dj) >> 20)
	eW = *(*int32)(unsafe.Add(a, _consts[79]))
	eX = Fn3688(m, eW, 33562026, z)
	a = m.M
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = z + 32
	goto aT
aV:
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[6]))) = A + ag
	eQ = *(*int32)(unsafe.Add(a, _consts[8]))
	eR = -2
	*(*uint8)(unsafe.Add(a, uint32(eQ+int32(uint32(A)>>4)))) = uint8(eR)
	if ag == 0 {
		aS = A
		goto i
	}
	eS = 0
	eT = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, eT+A, eS, ag)
	aS = A
	goto i
aS:
	eM = 0
	df = *(*int64)(unsafe.Add(a, _consts[80]))
	dg = *(*int64)(unsafe.Add(a, _consts[81]))
	bm = df + dg
	aG = int64(*(*uint32)(unsafe.Add(a, _consts[82])))
	dh = *(*int64)(unsafe.Add(a, _consts[83]))
	if dh < 51 {
		aI = aG
		goto aW
	}
	di = *(*int64)(unsafe.Add(a, _consts[84]))
	bn = di << 1
	bo = 134217728
	if bn < bo {
		goto aX
	}
	aH = bo
aY:
	if aG < aH {
		goto aZ
	}
	bp = aG
a0:
	aI = bp
aW:
	bq = 134217728
	br = int64(*(*uint32)(unsafe.Add(a, _consts[77])))
	if uint64(br) < uint64(bq) {
		goto a1
	}
	U = 0
a2:
	bs = 1048576
	if uint64(bs) < uint64(U) {
		goto a3
	}
	bt = bs
a4:
	if uint64(U) < uint64(aI) {
		goto a5
	}
	bu = aI
a6:
	if bm < bu {
		goto a7
	}
	*(*int64)(unsafe.Add(a, _consts[80])) = 0
	Fn3737(m, bm)
	a = m.M
a7:
	if uint32(L) < 8193 {
		goto a8
	}
	eN = Fn3738(m, L, 0)
	a = m.M
	aS = eN
	goto i
aX:
	aH = bn
	goto aY
aZ:
	bp = aH
	goto a0
a1:
	U = int64(uint64(bq-br) >> 2)
	goto a2
a3:
	bt = U
	goto a4
a5:
	bu = bt
	goto a6
a8:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(L+7)>>3))+uint32(_consts[76]))))
	eO = Fn3736(m, aQ)
	a = m.M
	if eO == 0 {
		goto aU
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(aQ<<1)+uint32(_consts[5]))))
	aR = aQ * 12
	A = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[6])))
	eP = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[7])))
	if uint32(eP) <= uint32(A) {
		L = ag
		goto s
	}
	goto aV
az:
	ca = N
	goto aA
b:
	if g&33 == 0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
a9:
	switch l3 + -1 {
	case 0:
		goto ba
	case 1:
		goto bb
	default:
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
F:
	if g&4 != 0 {
		goto t
	}
	if b2&255 != 1 {
		goto t
	}
	if l4 != 0 {
		goto b
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dr
	cc = 0
	cd = Fn2065(m, aT, J, u, b+736, b+720, g, e, ad, cc)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	if cd != -1 {
		ai = cc
		F = cd
		goto k
	}
	goto b
a:
	return
t:
	aU = b2 & 255
	if aU != 2 {
		goto bc
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 1
	n = float64(2)
bd:
	d = u - b3
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto u
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto u
	}
	aV = base.I32_trunc_sat_f64_s(n)
be:
	if d < l4 {
		goto b
	}
	cg = v + 8
	O = t + 4
	B = d + 1
	fP = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	c = l4
	S = n
bf:
	switch aV + -2 {
	case 0:
		goto bg
	case 1:
		goto bh
	default:
	}
	if aV != 1 {
		f = c
		q = S
		goto c
	}
	if c == 0 {
		f = c
		q = S
		goto c
	}
	if d < c {
		goto b
	}
	Q = c
	a1 = t + 2 + c<<1
bi:
	if h != 67 {
		goto bj
	}
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(a1))))
	i = base.F64_convert_i32_u(e6)
bk:
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto v
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto v
	}
	a2 = base.I32_trunc_sat_f64_s(i)
bl:
	switch a2 + -10 {
	case 0, 3:
		f = Q
		q = i
		goto c
	case 1, 2:
		goto bm
	default:
	}
	if uint32(a2+-8232) < 2 {
		f = Q
		q = i
		goto c
	}
bm:
	co = Q + 1
	if B != co {
		Q = co
		a1 = a1 + 2
		goto bi
	}
	goto b
bc:
	if aU == 1 {
		goto bn
	}
	bb = float64(0)
bo:
	if er&255 != 0 {
		goto bp
	}
	c0 = float64(3)
bq:
	if h == 67 {
		goto br
	}
	c1 = float64(3)
bs:
	if aU == 3 {
		goto bt
	}
	c2 = bb
bu:
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = c2
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ds
	bv = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bv
	fO = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	n = fO
	goto bd
bn:
	bb = float64(1)
	goto bo
bp:
	c0 = bb
	goto bq
br:
	c1 = c0
	goto bs
bt:
	c2 = c1
	goto bu
u:
	if base.F64_lt(n, float64(0)) != 0 {
		goto bv
	}
	ce = 2147483647
bw:
	if base.F64_ne(n, n) != 0 {
		goto bx
	}
	cf = ce
by:
	aV = cf
	goto be
bv:
	ce = -2147483648
	goto bw
bx:
	cf = 0
	goto by
c:
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dw
	cp = Fn2065(m, aT, J, u, b+768, b+752, g, e, ad, f)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	if cp == -1 {
		goto bz
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = q
	ai = f
	F = cp
	goto k
bh:
	if h == 67 {
		goto bA
	}
	if d < c {
		D = c
		goto f
	}
	ah = c
bB:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(O+ah))))
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(cg+int32(uint32(cj)>>3)))))
	if int32(uint32(e4)>>(uint(cj&7)%32))&1 != 0 {
		D = ah
		goto f
	}
	ck = ah + 1
	if B != ck {
		ah = ck
		goto bB
	}
bC:
	D = B
f:
	if d < D {
		goto b
	}
	f = D
	q = S
	goto c
bg:
	if h != 67 {
		goto bD
	}
	if d < c {
		C = c
		goto g
	}
	aW = c
	aX = O + c<<1
bE:
	e1 = int32(*(*uint16)(unsafe.Add(a, uint32(aX))))
	if e1 == aK {
		C = aW
		goto g
	}
	ch = aW + 1
	if B != ch {
		aW = ch
		aX = aX + 2
		goto bE
	}
bF:
	C = B
g:
	if C <= d {
		f = C
		q = S
		goto c
	}
	goto b
bD:
	p = c
bG:
	if d < p+3 {
		goto bH
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(O+p)))
	ci = e2 ^ aK*16843009
	if (ci^-1)&(ci+-16843009)&-2139062144 == 0 {
		p = p + 4
		goto bG
	}
bH:
	if !(p <= d) {
		C = p
		goto g
	}
	P = p
bI:
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(O+P))))
	if aK == e3 {
		C = P
		goto g
	}
	if P < d {
		P = P + 1
		goto bI
	}
	goto bF
bA:
	if d < c {
		D = c
		goto f
	}
	aY = c
	aZ = O + c<<1
bJ:
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(aZ))))
	if 255 < uint32(a0) {
		goto bK
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(cg+int32(uint32(a0)>>3)))))
	if int32(uint32(e5)>>(uint(a0&7)%32))&1 != 0 {
		D = aY
		goto f
	}
bK:
	cl = aY + 1
	if B != cl {
		aY = cl
		aZ = aZ + 2
		goto bJ
	}
	goto bC
bj:
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(t+3+Q))))
	i = base.F64_convert_i32_u(e7)
	goto bk
v:
	if base.F64_lt(i, float64(0)) != 0 {
		goto bL
	}
	cm = 2147483647
bM:
	if base.F64_ne(i, i) != 0 {
		goto bN
	}
	cn = cm
bO:
	a2 = cn
	goto bl
bL:
	cm = -2147483648
	goto bM
bN:
	cn = 0
	goto bO
bz:
	E = f + 1
	if base.F64_ne(fP, float64(0)) != 0 {
		goto bP
	}
	R = E
j:
	if R <= d {
		c = R
		S = q
		goto bf
	}
	goto b
bP:
	if !(E < u) {
		R = E
		goto j
	}
	e9 = int32(*(*uint16)(unsafe.Add(a, uint32(t+E<<1)+4)))
	if e9&64512 != 56320 {
		R = E
		goto j
	}
	fa = int32(*(*uint16)(unsafe.Add(a, uint32(t+f<<1)+4)))
	if fa&64512 == 55296 {
		goto bQ
	}
	cq = E
bR:
	R = cq
	goto j
bQ:
	cq = f + 2
	goto bR
bb:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4616189618054758400
	goto d
ba:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
I:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(F)
	goto d
H:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto d
J:
	al = ak
	goto K
L:
	am = al
	goto M
N:
	Fn3784(m, base.I64_extend_i32_u(am))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(an+23)>>3))+uint32(_consts[76]))))
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(cu<<1)+uint32(_consts[5]))))
	a4 = cu * 12
	ao = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[6])))
	ff = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[7])))
	if !(uint32(ff) <= uint32(ao)) {
		*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[6]))) = ao + cv
		fg = *(*int32)(unsafe.Add(a, _consts[8]))
		fh = 72
		*(*uint8)(unsafe.Add(a, uint32(fg+int32(uint32(ao)>>4)))) = uint8(fh)
		G = ao
		goto l
	}
	fi = Fn3716(m, cv, 72)
	a = m.M
	G = fi
	goto l
Q:
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = aC
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = bc
	by = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = by
	W = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = W
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = W
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dH
	Fn2175(m, b+944, b+672, b+656, b+640)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	goto R
m:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = Z
	Fn3799(m, b+1104, G, b+560)
	a = m.M
	goto W
U:
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = c5
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = c4
	bC = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bC
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = Y
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = Y
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dP
	Fn2175(m, b+944, b+544, b+528, b+512)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	goto V
X:
	bM = 2
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bM
	bN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bN
	d0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bM
	Fn1612(m, b+1008, ar, aj, b+320, h, b+304)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	goto Y
aa:
	as = ak
	goto ab
ac:
	at = as
	goto ad
ae:
	Fn3784(m, base.I64_extend_i32_u(at))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(au+23)>>3))+uint32(_consts[76]))))
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(cF<<1)+uint32(_consts[5]))))
	a6 = cF * 12
	av = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[6])))
	ft = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[7])))
	if !(uint32(ft) <= uint32(av)) {
		*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[6]))) = av + cG
		fu = *(*int32)(unsafe.Add(a, _consts[8]))
		fv = 72
		*(*uint8)(unsafe.Add(a, uint32(fu+int32(uint32(av)>>4)))) = uint8(fv)
		k = av
		goto n
	}
	fw = Fn3716(m, cG, 72)
	a = m.M
	k = fw
	goto n
ah:
	fA = Fn3716(m, cL, 72)
	a = m.M
	H = fA
	goto ai
o:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ac
	Fn3799(m, b+1104, k, b+192)
	a = m.M
	goto an
al:
	fF = Fn3716(m, cS, 72)
	a = m.M
	I = fF
	goto am
ao:
	bT = 2
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bT
	bU = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bU
	ee = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bT
	Fn1612(m, b+1008, ar, aj, b+112, h, b+96)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	goto p
	goto p
}
func Fn1794(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var at, cO, b, bb, bc, au, W, cP, cQ, cR, cS, o, cT, bd, X, be int32
	var bf, bg, av, Y, cU, cV, cW, cX, e, cY, bh, Z, bi, f, aw, ax int32
	var cZ, bj, aa, bk, bl, k, r, c0, c1, c2, bm, bn, ab, bo, c3, J int32
	var bp, ay, x, c4, bq, ac, c5, ad, ae, br, bs, bt, K, az, bu, bv int32
	var aA, aB, bw, bx, aC, y, by, bz, af, bA, c6, aD, bB, p, c7, bC int32
	var z, bD, bE, ag, bF, c8, aE, bG, d, c9, da, db, bH, aF, L, aG int32
	var dc, dd, de, bI, df, bJ, c, l, dg, dh, di, s, aH, bK, aI, bL int32
	var A, aJ, dj, dk, dl, bM, dm, bN, bO, bP, bQ, aK, ah, g, B, N int32
	var dn, bR, do, dp, bS, bT, bU, dq, dr, bV, ds, bW, dt, O, du, bX int32
	var bY, ai, bZ, dv, q, P, b0, dw, Q, aL, b1, C, aM, aj, dx, dy int32
	var dz, b2, dA, b3, ak, b4, dB, aN, b5, al, b6, n, aO, am, R, dC int32
	var b7, dD, dE, b8, b9, ca, dF, dG, cb, dH, cc, dI, dJ, dK, cd, ce int32
	var an, cf, dL, S, cg, T, h, aP, ch, aQ, aR, ci, cj, ck, dM, dN int32
	var dO, aS, dP, cl, cm, cn, co, cp, ao, cq, dQ, D, cr, E, cs, F int32
	var ap, aT, aU, aV, ct, cu, dR, dS, aW int32
	var i, dT, aX, dU, cv, dV, dW, dX, dY, dZ, aY, d0, cw, d1, d2, d3 int64
	var d4, d5, aZ, d6, cx, d7, d8, d9, ea, eb, ec, ed, ee, ef, t, cy int64
	var cz, cA, aq, eg, eh, cB, u, cC, ei, ej, cD, ek, el, em, en, eo int64
	var cE, ep, eq, a0, er, cF, es, et, eu, ev, ew, ex, ey, v, cG, cH int64
	var cI, ar, ez, eA, eB, eC, eD, eE, eF, eG, cJ, eH, eI, eJ, eK, eL int64
	var eM, eN, eO, eP, eQ, eR, eS, cK, cL, eT, eU, eV, eW, eX, eY, eZ int64
	var e0, e1, e2 int64
	var cM, e3, a1, a2, as, e4, G, j, U, a3, e5, V, a4, e6, e7, a5 float64
	var e8, w, H, a6, cN, a7, I, a8, e9, a9, ba float64
	at = 0
	i = 0
	cO = m.G0
	b = cO - 912
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = i
	bb = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(bb<<1)+uint32(_consts[5]))))
	au = bb * 12
	W = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[6])))
	cP = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[7])))
	if uint32(cP) <= uint32(W) {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[6]))) = W + bc
	cQ = *(*int32)(unsafe.Add(a, _consts[8]))
	cR = 72
	*(*uint8)(unsafe.Add(a, uint32(cQ+int32(uint32(W)>>4)))) = uint8(cR)
	o = W
G:
	cT = 0
	bd = *(*int32)(unsafe.Add(a, _consts[1]))
	X = bd + o
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = cT
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = 4
	be = o + 16
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(X))) = at
	base.MemoryFill(m, bd+be, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 72
	cM = base.F64_convert_i32_u(o)
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = cM
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(bf<<1)+uint32(_consts[5]))))
	av = bf * 12
	Y = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[6])))
	cU = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[7])))
	if uint32(cU) <= uint32(Y) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[6]))) = Y + bg
	cV = *(*int32)(unsafe.Add(a, _consts[8]))
	cW = 72
	*(*uint8)(unsafe.Add(a, uint32(cV+int32(uint32(Y)>>4)))) = uint8(cW)
	e = Y
I:
	cY = 0
	bh = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = bh + e
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = cY
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = 4
	bi = e + 16
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(Z))) = 0
	base.MemoryFill(m, bh+bi, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(e)
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aw = l2 & 1
	ax = aw & int32(uint32(l2^-1)>>3)
	if ax == 0 {
		x = at
		goto q
	}
	if f != 72 {
		x = at
		goto q
	}
	cZ = 0
	bj = *(*int32)(unsafe.Add(a, _consts[1]))
	e3 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aa = bj + base.I32_trunc_sat_f64_u(e3)
	bk = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bk < 1 {
		p = cZ
		goto b
	}
	bl = 0
	k = bl
	r = bl
J:
	c0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if uint32(c0) <= uint32(r) {
		J = k
		goto h
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if uint32(c1) <= uint32(r) {
		J = k
		goto h
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	dT = *(*int64)(unsafe.Add(a, uint32(bj+c2+r<<3)))
	if dT == 0 {
		J = k
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 1
	a1 = base.F64_convert_i32_s(k)
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = a1
	bm = k + 1
	if -1 < k {
		ab = k
		goto K
	}
	if base.F64_gt(a1, float64(0)) != 0 {
		goto L
	}
	bn = 0
M:
	ab = bn
K:
	if bm < k {
		goto N
	}
	bo = bm
O:
	a2 = base.F64_convert_i32_s(r)
	if 2147483646 < uint32(ab) {
		goto r
	}
	if base.F64_ne(a1, base.F64_convert_i32_u(ab)) != 0 {
		goto r
	}
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = a2
	aX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aX
	dU = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dU
	Fn3791(m, e, ab, b+544)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aX
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = a2
P:
	J = bo
h:
	bp = r + 1
	if bp < r {
		goto Q
	}
	ay = bp
R:
	if ay < bk {
		k = J
		r = ay
		goto J
	}
	x = J
q:
	if ax == 0 {
		p = x
		goto b
	}
	if uint32(f+-92) < 4294967284 {
		p = x
		goto b
	}
	as = float64(0)
	c4 = 0
	bq = *(*int32)(unsafe.Add(a, _consts[1]))
	e4 = *(*float64)(unsafe.Add(a, uint32(l1)))
	ac = bq + base.I32_trunc_sat_f64_u(e4)
	c5 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(bq+(c5-ad)+-4)))
	if ae < c4 {
		j = as
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(ac)))
	if -1 < br {
		aB = br
		goto s
	}
	if 83 <= uint32(f) {
		goto S
	}
	K = 1
i:
	az = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if -1 < az {
		goto T
	}
	if ae < ad {
		j = as
		goto c
	}
	G = base.F64_floor(base.F64_div(base.F64_convert_i32_s(ae-ad), base.F64_convert_i32_u(K)))
	if base.F64_gt(G, float64(-2.147483649e+09)) == 0 {
		goto t
	}
	if base.F64_lt(G, float64(2.147483648e+09)) == 0 {
		goto t
	}
	aA = base.I32_trunc_sat_f64_s(G)
U:
	if aA < 0 {
		j = as
		goto c
	}
	aB = aA
s:
	j = base.F64_convert_i32_u(aB)
c:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto u
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto u
	}
	aC = base.I32_trunc_sat_f64_s(j)
V:
	if aC < 1 {
		p = x
		goto b
	}
	y = x
	by = aC
	U = float64(0)
W:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 1
	a3 = base.F64_convert_i32_s(y)
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = a3
	if -1 < y {
		af = y
		goto X
	}
	if base.F64_gt(a3, float64(0)) != 0 {
		goto Y
	}
	bz = 0
Z:
	af = bz
X:
	bA = y + 1
	if 2147483646 < uint32(af) {
		goto v
	}
	if base.F64_ne(a3, base.F64_convert_i32_u(af)) != 0 {
		goto v
	}
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = U
	aY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aY
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d0
	Fn3791(m, e, af, b+480)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aY
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = U
aa:
	if bA < y {
		goto ab
	}
	aD = bA
ac:
	bB = by + -1
	if bB != 0 {
		y = aD
		by = bB
		U = base.F64_add(U, float64(1))
		goto W
	}
	p = aD
b:
	if aw == 0 {
		d = p
		goto j
	}
	if base.B2i32(f == 36)|base.B2i32(f&-129 == 67) == 0 {
		d = p
		goto j
	}
	c7 = *(*int32)(unsafe.Add(a, _consts[1]))
	e5 = *(*float64)(unsafe.Add(a, uint32(l1)))
	bC = *(*int32)(unsafe.Add(a, uint32(c7+base.I32_trunc_sat_f64_u(e5))))
	if bC < 1 {
		d = p
		goto j
	}
	z = p
	bD = bC
	V = float64(0)
ad:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 1
	a4 = base.F64_convert_i32_s(z)
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = a4
	if -1 < z {
		ag = z
		goto ae
	}
	if base.F64_gt(a4, float64(0)) != 0 {
		goto af
	}
	bE = 0
ag:
	ag = bE
ae:
	bF = z + 1
	if 2147483646 < uint32(ag) {
		goto w
	}
	if base.F64_ne(a4, base.F64_convert_i32_u(ag)) != 0 {
		goto w
	}
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = V
	aZ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aZ
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d6
	Fn3791(m, e, ag, b+416)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aZ
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = V
ah:
	if bF < z {
		goto ai
	}
	aE = bF
aj:
	bG = bD + -1
	if bG != 0 {
		z = aE
		bD = bG
		V = base.F64_add(V, float64(1))
		goto ad
	}
	d = aE
j:
	ec = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ed
	Fn1777(m, b+688, b+400)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if da == 7 {
		goto ak
	}
	if d < 1 {
		E = d
		goto d
	}
	db = 0
	bH = *(*int32)(unsafe.Add(a, _consts[1]))
	aF = bH + e
	L = db
	aG = bH
al:
	ee = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ef
	dc = *(*int32)(unsafe.Add(a, uint32(aF)))
	if uint32(dc) <= uint32(L) {
		goto k
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	if uint32(dd) <= uint32(L) {
		goto k
	}
	de = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	t = *(*int64)(unsafe.Add(a, uint32(aG+de)))
	if t == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(t) {
		goto am
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = t
l:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cA
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aq
	Fn1877(m, b+816, b+384, b+368)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eh
	e6 = *(*float64)(unsafe.Add(a, uint32(b)+864))
	Fn3791(m, base.I32_trunc_sat_f64_u(e6), L, b+352)
	a = m.M
	bJ = L + 1
	if d != bJ {
		L = bJ
		aG = aG + 8
		goto al
	}
	E = d
d:
	cs = 0
	if cs < E {
		goto an
	}
	F = cs
ao:
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	aT = ap + o
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if uint32(aU) <= uint32(F) {
		aW = ap
		goto x
	}
	aV = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	if uint32(aV) <= uint32(F) {
		aW = ap
		goto x
	}
	if uint32(aU) < uint32(aV) {
		goto ap
	}
	ct = aV
aq:
	cu = (ct - F) << 3
	if cu == 0 {
		goto ar
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	base.MemoryFill(m, ap+dR+F<<3, int32(0), cu)
ar:
	dS = *(*int32)(unsafe.Add(a, _consts[1]))
	aW = dS
x:
	*(*int32)(unsafe.Add(a, uint32(aW+o))) = F
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = cM
	m.G0 = b + 912
	return
F:
	cS = Fn3716(m, bc, 72)
	a = m.M
	o = cS
	goto G
H:
	cX = Fn3716(m, bg, 72)
	a = m.M
	e = cX
	goto I
L:
	bn = -1
	goto M
N:
	bo = 2147483647
	goto O
r:
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = a2
	cv = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cv
	dV = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cv
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dZ
	Fn1774(m, b+848, b+592, b+576, b+560)
	a = m.M
	c3 = m.ExcPending
	if c3 == 0 {
		goto P
	}
a:
	return
Q:
	ay = 2147483647
	goto R
S:
	if !(85 <= uint32(f)) {
		K = 2
		goto i
	}
	if !(87 <= uint32(f)) {
		K = 4
		goto i
	}
	if f == 90 {
		goto as
	}
	bs = 8
at:
	if f == 89 {
		goto au
	}
	bt = bs
av:
	K = bt
	goto i
as:
	bs = 4
	goto at
au:
	bt = 2
	goto av
t:
	if base.F64_lt(G, float64(0)) != 0 {
		goto aw
	}
	bu = 2147483647
ax:
	if base.F64_ne(G, G) != 0 {
		goto ay
	}
	bv = bu
az:
	aA = bv
	goto U
T:
	if az*K+ad <= ae {
		aB = az
		goto s
	}
	j = as
	goto c
aw:
	bu = -2147483648
	goto ax
ay:
	bv = 0
	goto az
u:
	if base.F64_lt(j, float64(0)) != 0 {
		goto aA
	}
	bw = 2147483647
aB:
	if base.F64_ne(j, j) != 0 {
		goto aC
	}
	bx = bw
aD:
	aC = bx
	goto V
aA:
	bw = -2147483648
	goto aB
aC:
	bx = 0
	goto aD
Y:
	bz = -1
	goto Z
v:
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = U
	cw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cw
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cw
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d5
	Fn1774(m, b+848, b+528, b+512, b+496)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto aa
ab:
	aD = 2147483647
	goto ac
af:
	bE = -1
	goto ag
w:
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = V
	cx = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cx
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cx
	eb = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eb
	Fn1774(m, b+848, b+464, b+448, b+432)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto ah
ai:
	aE = 2147483647
	goto aj
ak:
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	e7 = *(*float64)(unsafe.Add(a, uint32(b)+688))
	l = c + base.I32_trunc_sat_f64_u(e7)
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(l)+6)))
	if dg != 0 {
		goto aE
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l)))
	s = dh
aF:
	aH = int32(uint32(l2)>>2) & 1
	if ax != 0 {
		goto aG
	}
	Q = d
m:
	if 1 <= Q {
		goto aH
	}
	al = 0
aI:
	if aw == 0 {
		T = al
		goto y
	}
	if s < 1 {
		T = al
		goto y
	}
	b6 = l + 12
	n = al
	aO = c + 8
	am = 0
aJ:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(l)+6)))
	if R != 0 {
		goto aK
	}
	dC = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = c + dC + am*20
	b9 = b7 + 18
	ca = b7
aL:
	cJ = int64(*(*uint8)(unsafe.Add(a, uint32(b9))))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cJ
	dF = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(dF)
	if cJ == 5 {
		S = n
		goto n
	}
	if aH == 0 {
		goto aM
	}
	dG = *(*int32)(unsafe.Add(a, _consts[85]))
	if R != 0 {
		goto aN
	}
	cb = b6
aO:
	dH = *(*int32)(unsafe.Add(a, uint32(cb)))
	if R != 0 {
		goto aP
	}
	cc = 20
aQ:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(c+dH+am*cc+16))))
	if dI&4 == 0 {
		S = n
		goto n
	}
aM:
	eH = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eI
	dJ = Fn1686(m, b+128)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	if dJ != -1 {
		S = n
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 1
	a9 = base.F64_convert_i32_s(n)
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = a9
	cd = n + 1
	if -1 < n {
		an = n
		goto aR
	}
	if base.F64_gt(a9, float64(0)) != 0 {
		goto aS
	}
	ce = 0
aT:
	an = ce
aR:
	if cd < n {
		goto aU
	}
	cf = cd
aV:
	if 2147483646 < uint32(an) {
		goto z
	}
	if base.F64_ne(a9, base.F64_convert_i32_u(an)) != 0 {
		goto z
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eK
	Fn3791(m, o, an, b+64)
	a = m.M
	eL = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = eM
aW:
	S = cf
n:
	cg = am + 1
	if s != cg {
		n = S
		aO = aO + 12
		am = cg
		goto aJ
	}
	T = S
y:
	if l2&2 == 0 {
		E = T
		goto d
	}
	if s < 1 {
		E = T
		goto d
	}
	h = T
	aP = 0
	ch = s
	aQ = c
	aR = c + 18
aX:
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(l)+6)))
	if ci != 0 {
		goto aY
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ck = aR + cj
	cK = int64(*(*uint8)(unsafe.Add(a, uint32(ck))))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cK
	dM = *(*int32)(unsafe.Add(a, uint32(ck+-14)))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(dM)
	if cK != 5 {
		D = h
		goto e
	}
	cl = c + cj + aP*20
aZ:
	cm = 16
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(cl+cm))))
	if cn&cm != 0 {
		D = h
		goto e
	}
	if aH == 0 {
		goto a0
	}
	if cn&4 == 0 {
		D = h
		goto e
	}
a0:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 1
	ba = base.F64_convert_i32_s(h)
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = ba
	co = h + 1
	if -1 < h {
		ao = h
		goto a1
	}
	if base.F64_gt(ba, float64(0)) != 0 {
		goto a2
	}
	cp = 0
a3:
	ao = cp
a1:
	if co < h {
		goto a4
	}
	cq = co
a5:
	if 2147483646 < uint32(ao) {
		goto A
	}
	if base.F64_ne(ba, base.F64_convert_i32_u(ao)) != 0 {
		goto A
	}
	eT = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b))) = eU
	Fn3791(m, o, ao, b)
	a = m.M
	eV = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = eW
a6:
	D = cq
e:
	cr = ch + -1
	if cr != 0 {
		h = D
		aP = aP + 1
		ch = cr
		aQ = aQ + 12
		aR = aR + 20
		goto aX
	}
	E = D
	goto d
k:
	cy = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cy
	goto l
am:
	if t&4398046511104 != 0 {
		bI = b + 688
		*(*int64)(unsafe.Add(a, uint32(bI)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bI))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto l
aE:
	di = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	s = di
	goto aF
aG:
	if d != 0 {
		goto a7
	}
	w = float64(0)
a8:
	if base.F64_gt(w, float64(-2.147483649e+09)) == 0 {
		goto B
	}
	if base.F64_lt(w, float64(2.147483648e+09)) == 0 {
		goto B
	}
	bP = base.I32_trunc_sat_f64_s(w)
a9:
	if 1 <= s {
		goto ba
	}
	Q = d
	goto m
a7:
	bK = -1
	aI = d + bK
	a5 = base.F64_convert_i32_s(aI)
	if bK < aI {
		A = aI
		goto bb
	}
	if base.F64_gt(a5, float64(0)) != 0 {
		goto bc
	}
	bL = 0
bd:
	A = bL
bb:
	if 2147483646 < uint32(A) {
		goto C
	}
	if base.F64_ne(a5, base.F64_convert_i32_u(A)) != 0 {
		goto C
	}
	aJ = c + e
	dj = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if uint32(dj) <= uint32(A) {
		goto be
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	if uint32(A) < uint32(dk) {
		goto bf
	}
be:
	cB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cB
f:
	ei = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ej
bg:
	en = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = eo
	e8 = *(*float64)(unsafe.Add(a, uint32(b)+864))
	w = e8
	goto a8
bc:
	bL = -1
	goto bd
C:
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = a5
	cD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cD
	ek = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cD
	em = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = em
	Fn1769(m, b+848, b+336, b+320)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto bg
bf:
	dl = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	u = *(*int64)(unsafe.Add(a, uint32(c+dl+A<<3)))
	if u == 0 {
		cC = 0
		*(*int64)(unsafe.Add(a, uint32(b)+696)) = cC
		*(*int64)(unsafe.Add(a, uint32(b)+688)) = cC
		goto f
	}
	if !(18444492273895866367 < uint64(u)) {
		*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+688)) = u
		goto f
	}
	if u&4398046511104 != 0 {
		bM = b + 688
		*(*int64)(unsafe.Add(a, uint32(bM)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bM))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto f
B:
	if base.F64_lt(w, float64(0)) != 0 {
		goto bh
	}
	bN = 2147483647
bi:
	if base.F64_ne(w, w) != 0 {
		goto bj
	}
	bO = bN
bk:
	bP = bO
	goto a9
bh:
	bN = -2147483648
	goto bi
bj:
	bO = 0
	goto bk
ba:
	bQ = l + 12
	aK = c + 8
	H = float64(1)
	ah = 0
	g = d
	B = bP
bl:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l)+6)))
	if N != 0 {
		goto bm
	}
	dn = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = c + dn + ah*20
	bT = bR + 18
	bU = bR
bn:
	cE = int64(*(*uint8)(unsafe.Add(a, uint32(bT))))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cE
	dq = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(dq)
	if cE == 5 {
		I = H
		q = g
		P = B
		goto g
	}
	if aH == 0 {
		goto bo
	}
	dr = *(*int32)(unsafe.Add(a, _consts[85]))
	if N != 0 {
		goto bp
	}
	bV = bQ
bq:
	ds = *(*int32)(unsafe.Add(a, uint32(bV)))
	if N != 0 {
		goto br
	}
	bW = 20
bs:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(c+ds+ah*bW+16))))
	if dt&4 == 0 {
		I = H
		q = g
		P = B
		goto g
	}
bo:
	ep = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eq
	O = Fn1686(m, b+304)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	if O == -1 {
		I = H
		q = g
		P = B
		goto g
	}
	if base.B2i32(f == 36)&base.B2i32(O < d) != 0 {
		I = H
		q = g
		P = B
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 1
	a6 = base.F64_convert_i32_s(g)
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = a6
	bX = g + 1
	if -1 < g {
		ai = g
		goto bt
	}
	if base.F64_gt(a6, float64(0)) != 0 {
		goto bu
	}
	bY = 0
bv:
	ai = bY
bt:
	if bX < g {
		goto bw
	}
	bZ = bX
bx:
	if O < B {
		goto by
	}
	cN = H
bz:
	a7 = base.F64_convert_i32_s(O)
	if 2147483646 < uint32(ai) {
		goto D
	}
	if base.F64_ne(a6, base.F64_convert_i32_u(ai)) != 0 {
		goto D
	}
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = a7
	a0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a0
	er = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = er
	Fn3791(m, e, ai, b+240)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = a0
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = a7
bA:
	I = cN
	q = bZ
	P = O
g:
	b0 = ah + 1
	if s != b0 {
		aK = aK + 12
		H = I
		ah = b0
		g = q
		B = P
		goto bl
	}
	if base.F64_ne(I, float64(0)) != 0 {
		Q = q
		goto m
	}
	dw = *(*int32)(unsafe.Add(a, uint32(c+e)+4))
	Fn1414(m, c+dw, q, 8, 3)
	a = m.M
	Q = q
	goto m
bm:
	do = *(*int32)(unsafe.Add(a, _consts[85]))
	dp = *(*int32)(unsafe.Add(a, uint32(c+do+N*24)+8))
	bS = aK + dp
	bT = bS + 9
	bU = bS
	goto bn
bp:
	bV = c + dr + N*24 + 8
	goto bq
br:
	bW = 12
	goto bs
bu:
	bY = -1
	goto bv
bw:
	bZ = 2147483647
	goto bx
by:
	cN = float64(0)
	goto bz
D:
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = a7
	cF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cF
	es = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cF
	ew = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ew
	Fn1774(m, b+848, b+288, b+272, b+256)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto bA
aH:
	aL = c + e
	b1 = 0
	C = b1
	aM = c
	aj = b1
bB:
	ex = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 1
	a8 = base.F64_convert_i32_s(C)
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = a8
	dx = *(*int32)(unsafe.Add(a, uint32(aL)))
	if uint32(dx) <= uint32(aj) {
		goto o
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	if uint32(dy) <= uint32(aj) {
		goto o
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	v = *(*int64)(unsafe.Add(a, uint32(aM+dz)))
	if v == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(v) {
		goto bC
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = v
p:
	cH = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cI
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ar
	Fn1877(m, b+800, b+224, b+208)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	e9 = *(*float64)(unsafe.Add(a, uint32(b)+864))
	if -1 < C {
		ak = C
		goto bD
	}
	if base.F64_gt(a8, float64(0)) != 0 {
		goto bE
	}
	b3 = 0
bF:
	ak = b3
bD:
	b4 = C + 1
	if 2147483646 < uint32(ak) {
		goto E
	}
	if base.F64_ne(a8, base.F64_convert_i32_u(ak)) != 0 {
		goto E
	}
	ez = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eA
	Fn3791(m, base.I32_trunc_sat_f64_u(e9), ak, b+144)
	a = m.M
bG:
	if b4 < C {
		goto bH
	}
	aN = b4
bI:
	b5 = aj + 1
	if Q != b5 {
		C = aN
		aM = aM + 8
		aj = b5
		goto bB
	}
	al = aN
	goto aI
o:
	cG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cG
	goto p
bC:
	if v&4398046511104 != 0 {
		b2 = b + 688
		*(*int64)(unsafe.Add(a, uint32(b2)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(b2))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto p
bE:
	b3 = -1
	goto bF
E:
	eB = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eG
	Fn1774(m, b+688, b+192, b+176, b+160)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto bG
bH:
	aN = 2147483647
	goto bI
aK:
	dD = *(*int32)(unsafe.Add(a, _consts[85]))
	dE = *(*int32)(unsafe.Add(a, uint32(c+dD+R*24)+8))
	b8 = aO + dE
	b9 = b8 + 9
	ca = b8
	goto aL
aN:
	cb = c + dG + R*24 + 8
	goto aO
aP:
	cc = 12
	goto aQ
aS:
	ce = -1
	goto aT
aU:
	cf = 2147483647
	goto aV
z:
	eN = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eS
	Fn1774(m, b+848, b+112, b+96, b+80)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto aW
aY:
	dN = *(*int32)(unsafe.Add(a, _consts[85]))
	dO = *(*int32)(unsafe.Add(a, uint32(c+dN+ci*24)+8))
	aS = aQ + dO
	cL = int64(*(*uint8)(unsafe.Add(a, uint32(aS+17))))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cL
	dP = *(*int32)(unsafe.Add(a, uint32(aS+12)))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(dP)
	if cL != 5 {
		D = h
		goto e
	}
	cl = aS
	goto aZ
a2:
	cp = -1
	goto a3
a4:
	cq = 2147483647
	goto a5
A:
	eX = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e2
	Fn1774(m, b+848, b+48, b+32, b+16)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	goto a6
an:
	F = E
	goto ao
ap:
	ct = aU
	goto aq
}
func Fn1851(m *base.Module) int32 {
	b := m.M
	var bt, a, g, bu, h, i, j, e, d, bv, bw, bx, c, f, k, l int32
	var n, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2 int32
	var b3, b4, b5, o int32
	var p, q, r, s, t, b6, u, v, w, x, b7, b8, y, z, A, B int64
	var b9, ca, C, D, E, F, cb, cc, G, H, I, J, cd, ce, K, L int64
	var N, O, cf, cg, P, Q, R, S, ch, ci, T, U, V, W, cj, ck int64
	var X, Y, Z, aa, cl, cm, ab, ac, ad, ae, cn, co, af, ag, ah, ai int64
	var cp, cq, aj, ak, al, am, cr, cs, an, ao, ap, aq, ct, cu, ar, as int64
	var at, au, cv, cw, av, aw, ax, ay, cx, cy, az, aA, aB, aC, cz, cA int64
	var aD, aE, aF, aG, cB, cC, aH, aI, aJ, aK, cD, cE, aL, aM, aN, aO int64
	var cF, cG, aP, aQ, aR, aS, cH, cI, aT, aU, aV, aW, cJ, cK, aX, aY int64
	var aZ, a0, cL, cM, a1, a2, a3, a4, cN, cO, a5, a6, a7, a8, cP, cQ int64
	var a9, ba, bb, bc, cR, cS, bd, be, bf, bg, cT, cU, bh, bi, bj, bk int64
	var cV, cW, bl, bm, cX, cY, cZ, c0, bn, bo, bp, bq, c1, c2, br, bs int64
	var c3, c4, c5, c6 int64
	_ = b2
	bt = m.G0
	a = bt - 2416
	m.G0 = a
	g = *(*int32)(unsafe.Add(b, _consts[86]))
	if g != 0 {
		o = g
		goto b
	}
	bu = *(*int32)(unsafe.Add(b, _consts[1]))
	h = int32(*(*uint8)(unsafe.Add(b, _consts[87])))
	i = 7
	j = int32(*(*uint16)(unsafe.Add(b, uint32(h<<1)+uint32(_consts[5]))))
	e = h * 12
	d = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[6])))
	bv = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[7])))
	if uint32(bv) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[6]))) = d + j
	bw = *(*int32)(unsafe.Add(b, _consts[8]))
	*(*uint8)(unsafe.Add(b, uint32(bw+int32(uint32(d)>>4)))) = uint8(i)
	c = d
d:
	f = bu + c
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(f))) = 281474980380672
	k = c + 16
	l = 2147483647
	if uint32(k) < uint32(l) {
		goto e
	}
	n = l
f:
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = n
	*(*int32)(unsafe.Add(b, _consts[86])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+2400)) = base.F64_convert_i32_u(c)
	p = 4678463757628735488
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = p
	q = 4680234521105268736
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = q
	r = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = r
	s = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = s
	t = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = t
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = b6
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = q
	Fn1821(m, a+2352, a+1424, a+1408, a+1392, 10)
	b = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	u = 4678110814396219392
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = u
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = v
	w = 4680235620616896512
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = w
	x = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = x
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = b8
	Fn1821(m, a+2352, a+1376, a+1360, a+1344, 10)
	b = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	y = 4678120710000869376
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = y
	z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = z
	A = 4680237819640152064
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = A
	B = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = B
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = ca
	Fn1821(m, a+2352, a+1328, a+1312, a+1296, 10)
	b = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	C = 4678380194745024512
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = C
	D = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = D
	E = 4680229573302943744
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = E
	F = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = F
	cb = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = cc
	Fn1821(m, a+2352, a+1280, a+1264, a+1248, 10)
	b = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	G = 4678464857140363264
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = G
	H = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = H
	I = 4680230123058757632
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = I
	J = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = J
	cd = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = ce
	Fn1821(m, a+2352, a+1232, a+1216, a+1200, 10)
	b = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	K = 4678467056163618816
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = K
	L = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = L
	N = 4680242217686663168
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = N
	O = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = O
	cf = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = cg
	Fn1821(m, a+2352, a+1184, a+1168, a+1152, 10)
	b = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	P = 4678469255186874368
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = P
	Q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = Q
	R = 4680241118175035392
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = R
	S = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = S
	ch = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = ci
	Fn1821(m, a+2352, a+1136, a+1120, a+1104, 10)
	b = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	T = 4678471454210129920
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = T
	U = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = U
	V = 4692284618789879808
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = V
	W = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = W
	cj = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = ck
	Fn1821(m, a+2352, a+1088, a+1072, a+1056, 10)
	b = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	X = 4678474752745013248
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = X
	Y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = Y
	Z = 4692284343911972864
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = Z
	aa = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = aa
	cl = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = cm
	Fn1821(m, a+2352, a+1040, a+1024, a+1008, 10)
	b = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	ab = 4678478051279896576
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = ab
	ac = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = ac
	ad = 4680231222570385408
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = ad
	ae = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = ae
	cn = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = co
	Fn1821(m, a+2352, a+992, a+976, a+960, 10)
	b = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	af = 4678480250303152128
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = af
	ag = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = ag
	ah = 4680239468907593728
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = ah
	ai = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = ai
	cp = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = cq
	Fn1821(m, a+2352, a+944, a+928, a+912, 10)
	b = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aj = 4678482449326407680
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = aj
	ak = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = ak
	al = 4680232322082013184
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = al
	am = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = am
	cr = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = cs
	Fn1821(m, a+2352, a+896, a+880, a+864, 10)
	b = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	an = 4678392289372930048
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = an
	ao = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = ao
	ap = 4680233421593640960
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = ap
	aq = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = aq
	ct = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = cu
	Fn1821(m, a+2352, a+848, a+832, a+816, 10)
	b = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	ar = 4678394488396185600
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = ar
	as = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = as
	at = 4680233971349454848
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = at
	au = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = au
	cv = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = cw
	Fn1821(m, a+2352, a+800, a+784, a+768, 10)
	b = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	av = 4678396687419441152
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = av
	aw = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = aw
	ax = 4680232871837827072
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = ax
	ay = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = ay
	cx = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = cy
	Fn1821(m, a+2352, a+752, a+736, a+720, 10)
	b = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	az = 4678484648349663232
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = az
	aA = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = aA
	aB = 4680240018663407616
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = aB
	aC = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = aC
	cz = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = cA
	Fn1821(m, a+2352, a+704, a+688, a+672, 10)
	b = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	aD = 4678387891326418944
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = aD
	aE = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = aE
	aF = 4680238369395965952
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = aF
	aG = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = aG
	cB = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = cC
	Fn1821(m, a+2352, a+656, a+640, a+624, 10)
	b = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aH = 4678486847372918784
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = aH
	aI = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = aI
	aJ = 4680243317198290944
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = aJ
	aK = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = aK
	cD = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = cE
	Fn1821(m, a+2352, a+608, a+592, a+576, 10)
	b = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aL = 4678489046396174336
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = aL
	aM = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = aM
	aN = 4680242767442477056
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = aN
	aO = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = aO
	cF = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = cG
	Fn1821(m, a+2352, a+560, a+544, a+528, 10)
	b = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	aP = 4678398886442696704
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = aP
	aQ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = aQ
	aR = 4680231772326199296
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = aR
	aS = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = aS
	cH = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = cI
	Fn1821(m, a+2352, a+512, a+496, a+480, 10)
	b = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	aT = 4678118510977613824
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = aT
	aU = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = aU
	aV = 4680236720128524288
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = aV
	aW = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aW
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = cK
	Fn1821(m, a+2352, a+464, a+448, a+432, 10)
	b = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	aX = 4678490145907802112
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = aX
	aY = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = aY
	aZ = 4680237269884338176
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = aZ
	a0 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = a0
	cL = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = cM
	Fn1821(m, a+2352, a+416, a+400, a+384, 10)
	b = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	a1 = 4678125108047380480
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = a1
	a2 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = a2
	a3 = 4680238919151779840
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = a3
	a4 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = a4
	cN = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = cO
	Fn1821(m, a+2352, a+368, a+352, a+336, 10)
	b = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	a5 = 4678492344931057664
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = a5
	a6 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = a6
	a7 = 4680236170372710400
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = a7
	a8 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = a8
	cP = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = cQ
	Fn1821(m, a+2352, a+320, a+304, a+288, 10)
	b = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	a9 = 4678494543954313216
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = a9
	ba = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = ba
	bb = 4692284069034065920
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = bb
	bc = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bc
	cR = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = cS
	Fn1821(m, a+2352, a+272, a+256, a+240, 10)
	b = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bd = 4658604378607845376
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = bd
	be = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = be
	bf = 4680241667930849280
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = bf
	bg = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = bg
	cT = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = cU
	Fn1821(m, a+2352, a+224, a+208, a+192, 10)
	b = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bh = 4658639562979934208
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = bh
	bi = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = bi
	bj = 4680243866954104832
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = bj
	bk = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bk
	cV = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = cW
	Fn1821(m, a+2352, a+176, a+160, a+144, 10)
	b = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bl = 4680229023547129856
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = bl
	bm = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = bm
	cX = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = cY
	cZ = *(*int64)(unsafe.Add(b, _consts[88]))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = cZ
	c0 = *(*int64)(unsafe.Add(b, _consts[89]))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c0
	Fn1821(m, a+2352, a+128, a+112, a+96, 10)
	b = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	bn = 4678497842489196544
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = bn
	bo = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = bo
	bp = 4680230672814571520
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = bp
	bq = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bq
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c2
	Fn1821(m, a+2352, a+80, a+64, a+48, 10)
	b = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = 4635329916471083008
	b1 = *(*int32)(unsafe.Add(b, _consts[90]))
	if b1 != 0 {
		goto g
	}
	b2 = Fn1850(m)
	b = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
g:
	br = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = br
	bs = 4679809010105319424
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = bs
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c6
	*(*int64)(unsafe.Add(b, uint32(a))) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = br
	Fn1821(m, a+2352, a+32, a+16, a, 10)
	b = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(b, _consts[86]))
	o = b5
b:
	m.G0 = a + 2416
	return o
c:
	bx = Fn3716(m, j, i)
	b = m.M
	c = bx
	goto d
e:
	n = k
	goto f
a:
	return 0
}
func Fn2157(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, s, g, T, aS, aT, aU, F, y, U, V, aV, aW, aX, aY, G int64
	var j, W, X, aZ, a0, Y, Z, a1, a2, a3, h, a4, a5, a6, a7, B int64
	var t, aa, ab, ac, ad, a8, H, k, ae, a9, ba, bb, bc, l, n, af int64
	var bd, be, bf, ag, bg, bh, bi, bj, bk, bl, ah, ai, aj, bm, bn, ak int64
	var bo, bp, bq, br, al, bs, bt, bu, bv, am, I, an, bw, ao, bx int64
	var by, b, e, z, f, bz, bA, bB, ap, aq, o, bC, bD, bE, bF, ar int32
	var bG, as, J, bH, bI, bJ, at, bK, bL, bM, bN, bO, bP, au, av, aw int32
	var p, bQ, ax, u, bR, bS, bT, ay, bU, az, aA, v, bV, bW, bX, aB int32
	var bY, bZ, b0, K, b1, aC, aD, L, aE, C, aF, aG, b2, c, A, b3 int32
	var b4, aH, b5 int32
	var b6, b7, w, b8, D, N, aI, O, b9, i, aJ, P, ca, d, E, Q float64
	var cb, x, R, aK, S, aL, aM, aN, aO, aP, aQ, q, aR, cc float64
	r = 0
	by = m.G0
	b = by - 592
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = r
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	b6 = *(*float64)(unsafe.Add(a, uint32(l1)))
	z = base.I32_trunc_sat_f64_u(b6)
	f = e + z
	bz = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(bz) < 4 {
		w = float64(0)
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(bA) < 4 {
		w = float64(0)
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	s = *(*int64)(unsafe.Add(a, uint32(e+bB)+24))
	if s == 0 {
		w = float64(0)
		goto b
	}
	if 18444492273895866367 < uint64(s) {
		goto w
	}
	w = base.F64_reinterpret_i64(s)
b:
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 72
	aq = base.I32_trunc_sat_f64_u(w)
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(aq)
	o = e + aq
x:
	bC = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(bC) < 6 {
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(bD) < 6 {
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = *(*int64)(unsafe.Add(a, uint32(e+bE)+40))
	if g == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(g) {
		goto y
	}
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = T
	Fn1691(m, b+576, b+320)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aT
l:
	W = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = W
	X = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = X
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = X
	Fn1769(m, b+576, b+256, b+240)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
m:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+576))
	h = a3
	i = b9
c:
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = h
	if 1 < uint64(h+-1) {
		goto z
	}
	aJ = float64(0)
	if base.F64_gt(i, aJ)|base.F64_lt(i, aJ) != 1 {
		goto g
	}
A:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = B
	Fn3791(m, z, 5, b+208)
	a = m.M
B:
	P = float64(0)
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(bN) < 5 {
		d = P
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(bO) < 5 {
		d = P
		goto d
	}
	bP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	t = *(*int64)(unsafe.Add(a, uint32(e+bP)+32))
	if t == 0 {
		d = P
		goto d
	}
	if 18444492273895866367 < uint64(t) {
		goto C
	}
	d = base.F64_reinterpret_i64(t)
d:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto n
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto n
	}
	p = base.I32_trunc_sat_f64_s(d)
D:
	E = base.F64_convert_i32_s(p)
	bQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if base.F64_ge(E, base.F64_convert_i32_u(bQ)) == 0 {
		goto E
	}
	aa = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aa
	ab = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aa
	Fn3791(m, z, 0, b+192)
	a = m.M
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
F:
	m.G0 = b + 592
	return
w:
	if s&4398046511104 != 0 {
		ap = b + 576
		*(*int64)(unsafe.Add(a, uint32(ap)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ap))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		b7 = *(*float64)(unsafe.Add(a, uint32(b)+576))
		w = b7
		goto b
	}
	w = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto b
G:
	Fn3714(m, 42, 55168)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Y = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Y
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Z
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Z
	Fn1689(m, b+576, b+288, b+272)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto m
p:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aW
	Fn1691(m, b+576, b+304)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aY
	as = base.I32_wrap_i64(V)
	switch as + -67 {
	case 0:
		goto o
	case 1, 2, 3, 4:
		goto l
	case 5:
		goto H
	default:
	}
	if as == 195 {
		goto o
	}
	goto l
q:
	if base.I32_trunc_sat_f64_u(N) == 0 {
		goto B
	}
	aI = N
	V = U
	goto p
r:
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = y
	if base.I32_wrap_i64(y) != 0 {
		aI = D
		V = y
		goto p
	}
	N = D
	U = y
	goto q
I:
	D = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	y = int64(uint64(g)>>43) & 255
	goto r
f:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = F
	N = float64(0)
	U = F
	goto q
y:
	if g&4398046511104 == 0 {
		goto I
	}
	ar = b + 576
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ar))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
	aU = *(*int64)(unsafe.Add(a, uint32(b)+584))
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+576))
	D = b8
	y = aU
	goto r
a:
	return
H:
	O = float64(0)
	G = 0
	J = e + base.I32_trunc_sat_f64_u(aI)
	bH = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(bH) < 3 {
		h = G
		i = O
		goto c
	}
	bI = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if uint32(bI) < 3 {
		h = G
		i = O
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	j = *(*int64)(unsafe.Add(a, uint32(e+bJ)+16))
	if j == 0 {
		h = G
		i = O
		goto c
	}
	if !(18444492273895866367 < uint64(j)) {
		h = 1
		i = base.F64_reinterpret_i64(j)
		goto c
	}
	if j&4398046511104 != 0 {
		at = b + 576
		*(*int64)(unsafe.Add(a, uint32(at)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(at))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto m
	}
	h = int64(uint64(j)>>43) & 255
	i = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto c
g:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a7
	goto F
z:
	if h == 0 {
		goto g
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a5
	bM = Fn3700(m, b+224)
	a = m.M
	if bM != 0 {
		goto A
	}
	goto g
C:
	if t&4398046511104 != 0 {
		au = b + 576
		*(*int64)(unsafe.Add(a, uint32(au)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(au))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		ca = *(*float64)(unsafe.Add(a, uint32(b)+576))
		d = ca
		goto d
	}
	d = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto d
n:
	if base.F64_lt(d, float64(0)) != 0 {
		goto J
	}
	av = 2147483647
K:
	if base.F64_ne(d, d) != 0 {
		goto L
	}
	aw = av
M:
	p = aw
	goto D
J:
	av = -2147483648
	goto K
L:
	aw = 0
	goto M
E:
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_s(p + 2)
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ad
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a8
	Fn3791(m, z, 4, b+176)
	a = m.M
	if -1 < p {
		u = p
		goto N
	}
	if base.F64_gt(E, float64(0)) != 0 {
		goto O
	}
	ax = 0
P:
	u = ax
N:
	if 2147483646 < uint32(u) {
		goto s
	}
	if base.F64_ne(E, base.F64_convert_i32_u(u)) != 0 {
		goto s
	}
	Q = float64(0)
	H = 0
	bR = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(bR) <= uint32(u) {
		x = Q
		l = H
		goto e
	}
	bS = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(bS) <= uint32(u) {
		x = Q
		l = H
		goto e
	}
	bT = *(*int32)(unsafe.Add(a, uint32(o)+4))
	k = *(*int64)(unsafe.Add(a, uint32(e+bT+u<<3)))
	if k == 0 {
		x = Q
		l = H
		goto e
	}
	if 18444492273895866367 < uint64(k) {
		goto Q
	}
	x = base.F64_reinterpret_i64(k)
	l = 1
e:
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = l
	if base.I32_wrap_i64(l) != 6 {
		goto R
	}
	az = p + 1
	R = base.F64_convert_i32_s(az)
	if -2 < p {
		v = az
		goto S
	}
	if base.F64_gt(R, float64(0)) != 0 {
		goto T
	}
	aA = 0
U:
	v = aA
S:
	if 2147483646 < uint32(v) {
		goto t
	}
	if base.F64_ne(R, base.F64_convert_i32_u(v)) != 0 {
		goto t
	}
	bV = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(bV) <= uint32(v) {
		goto h
	}
	bW = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(bW) <= uint32(v) {
		goto h
	}
	bX = *(*int32)(unsafe.Add(a, uint32(o)+4))
	n = *(*int64)(unsafe.Add(a, uint32(e+bX+v<<3)))
	if n == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(n) {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = n
i:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bh
W:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bl
	Fn2485(m, b+576, b+96, b+80)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	aK = *(*float64)(unsafe.Add(a, uint32(b)+576))
	ah = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ah
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = aK
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ai
	K = base.I32_wrap_i64(ah)
	if K&-129 == 67 {
		goto j
	}
	if K < 6 {
		goto j
	}
	if base.B2i32(K == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aK) == 0) != 0 {
		goto j
	}
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aj
	bm = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bn
	ak = 4662589008746905600
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
	Fn1787(m, b+576, b+64, b+48, 1083501751)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = br
	aC = b + 544
	aD = 32
	L = b + aD
	aE = 16
	C = b + aE
	aF = 1
	aG = 0
	al = 0
	b2 = m.G0
	c = b2 - 96
	m.G0 = c
	A = Fn3785(m, aG, 6)
	a = m.M
	bs = *(*int64)(unsafe.Add(a, uint32(L)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bt
	Fn3791(m, A, aG, c+48)
	a = m.M
	bu = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bv
	Fn3791(m, A, aF, c+aD)
	a = m.M
	am = 2
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = am
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = al
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = al
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = am
	Fn3791(m, A, 2, c+aE)
	a = m.M
	I = int64(*(*uint32)(unsafe.Add(a, uint32(C)+8)))
	S = *(*float64)(unsafe.Add(a, uint32(C)))
	b3 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	switch b3 + -53 {
	case 0:
		goto X
	case 1:
		goto Y
	case 2:
		goto Z
	default:
		q = float64(0)
	}
k:
	if base.F64_gt(q, float64(-2.147483649e+09)) == 0 {
		goto u
	}
	if base.F64_lt(q, float64(2.147483648e+09)) == 0 {
		goto u
	}
	aH = base.I32_trunc_sat_f64_s(q)
aa:
	if aH&1 != 0 {
		goto ab
	}
	aR = base.F64_convert_i32_s(aF)
ac:
	*(*float64)(unsafe.Add(a, uint32(c)+80)) = aR
	an = 1
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = an
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = an
	bw = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c))) = bw
	Fn3791(m, A, 3, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(aC)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(aC))) = base.F64_convert_i32_u(A)
	m.G0 = c + 96
	cc = *(*float64)(unsafe.Add(a, uint32(b)+544))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(cc))
	ao = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ao
	bx = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b))) = bx
	Fn3791(m, z, 5, b)
	a = m.M
	goto x
O:
	ax = -1
	goto P
v:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+584))
	cb = *(*float64)(unsafe.Add(a, uint32(b)+576))
	x = cb
	l = bc
	goto e
s:
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = E
	ae = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ae
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ae
	bb = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bb
	Fn1769(m, b+576, b+160, b+144)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto v
Q:
	if k&4398046511104 != 0 {
		ay = b + 576
		*(*int64)(unsafe.Add(a, uint32(ay)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ay))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto v
	}
	x = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	l = int64(uint64(k)>>43) & 255
	goto e
h:
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ag
	goto i
R:
	Fn3714(m, 42, 61368)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	aA = -1
	goto U
t:
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = R
	af = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = af
	bd = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = af
	bf = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bf
	Fn1769(m, b+448, b+128, b+112)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto W
V:
	if n&4398046511104 != 0 {
		aB = b + 576
		*(*int64)(unsafe.Add(a, uint32(aB)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aB))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto i
j:
	goto G
X:
	if base.I32_trunc_sat_f64_u(S) == 75264 {
		goto ad
	}
	aP = float64(0)
ae:
	if I == 6 {
		goto af
	}
	aQ = float64(0)
ag:
	q = aQ
	goto k
Z:
	if base.I32_trunc_sat_f64_u(S) == 75368 {
		goto ah
	}
	aN = float64(0)
ai:
	if I == 6 {
		goto aj
	}
	aO = float64(0)
ak:
	q = aO
	goto k
Y:
	if base.I32_trunc_sat_f64_u(S) == 75352 {
		goto al
	}
	aL = float64(0)
am:
	if I == 6 {
		goto an
	}
	aM = float64(0)
ao:
	q = aM
	goto k
al:
	aL = float64(1)
	goto am
an:
	aM = aL
	goto ao
ah:
	aN = float64(1)
	goto ai
aj:
	aO = aN
	goto ak
ad:
	aP = float64(1)
	goto ae
af:
	aQ = aP
	goto ag
u:
	b4 = Fn3703(m, q)
	a = m.M
	aH = b4
	goto aa
ab:
	aR = float64(4)
	goto ac
}
func Fn2407(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aR, b, aS, aT, P, aU, aV, aW, aX, aY, aZ, a0, Q, a1, l, a2 int32
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, n int32
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx int32
	var by, bz, R, bA, bB, bC, o, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, p, bY, bZ, b0 int32
	var b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg int32
	var q, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv int32
	var cw, cx, cy, cz, cA, cB, S, T, cC, cD, cE, cF, U, cG, cH, V int32
	var cI, W, X, Y, Z, cJ, x, cK, cL, cM, aa, cN, G, cO, cP, cQ int32
	var cR, cS, cT, cU, cV, cW, ab, cX, cY, ac, cZ, r, c0, c1, c2, c3 int32
	var c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, s, dh, di int32
	var dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw int32
	var c, dx, dy, dz, dA, dB, dC, dD, dE, d, dF, dG, ad, dH, dI, dJ int64
	var dK, ae, dL, dM, dN, dO, dP, H, t, I, dQ, dR, dS, dT, af, ag int64
	var ah, ai, dU, aj, ak, dV, g, y, dW, dX, dY, dZ, d0, d1, d2, d3 int64
	var d4, d5, d6, d7, d8, d9, al, ea, eb, am, ec, ed, ee, ef, J, eg int64
	var eh, ei, an, ej, ek, el, em, en, ao, eo, ep, eq, er, es, et, eu int64
	var v, ev, ew, ex, ey, ap, ez, eA, eB, eC, eD, eE, eF, eG, i, aq int64
	var eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, ar, eR, eS, as, eT, eU int64
	var eV, eW, eX, eY, K, eZ, e0, at, e1, e2, e3, e4, e5, au, e6, e7 int64
	var e8, e9, fa, av, fb, aw, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl int64
	var ax, ay, fm, fn, fo, j int64
	var fp, f, z, fq, L, e, fr, az, aA, aB, A, B, h, fs, aC, aD float64
	var aE, aF, aG, aH, aI, ft, C, aJ, fu, w, aK, u, aL, aM, aN, D float64
	var aO, N, E, aP, fv, fw, aQ, F, fx, O, fy, k float64
	_, _, _ = a1, bX, ce
	aR = m.G0
	b = aR - 3088
	m.G0 = b
	if 33030144 <= uint32(b+1008) {
		goto q
	}
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aS-(b+1008)) < 131073 {
		goto q
	}
	Fn1437(m, b+1008)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
q:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if P != 72 {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 1
	aU = *(*int32)(unsafe.Add(a, _consts[1]))
	fp = *(*float64)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+base.I32_trunc_sat_f64_u(fp))))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(aV)
O:
	dz = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dE
	Fn2406(m, b+3072, b+816, b+800)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	d = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	dF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = 4679239875398991872
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = ad
	if d != ad {
		goto P
	}
	if base.F64_gt(f, float64(65535)) == 0 {
		goto r
	}
	z = float64(2)
s:
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = z
	ae = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ae
	dL = *(*int64)(unsafe.Add(a, uint32(b)+984))
	if dL != ae {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 1
	fq = *(*float64)(unsafe.Add(a, uint32(b)+976))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_add(fq, z)
R:
	if d != 1 {
		goto S
	}
	if base.F64_eq(f, float64(10)) != 0 {
		goto t
	}
	if base.F64_eq(f, float64(13)) != 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = f
	if base.F64_ge(f, float64(127462)) == 0 {
		goto c
	}
	if base.F64_le(f, float64(127487)) == 0 {
		goto c
	}
	A = float64(1)
v:
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = A
	B = A
T:
	h = *(*float64)(unsafe.Add(a, uint32(b)+960))
	g = *(*int64)(unsafe.Add(a, uint32(b)+968))
	y = g & -129
	bX = base.B2i32(y != 67)
	if y != 67 {
		goto w
	}
	p = base.I32_trunc_sat_f64_u(h)
	bY = *(*int32)(unsafe.Add(a, _consts[45]))
	if bY != p {
		goto U
	}
	bZ = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = bZ
U:
	b0 = *(*int32)(unsafe.Add(a, _consts[47]))
	if b0 != p {
		goto V
	}
	b1 = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = b1
V:
	b2 = *(*int32)(unsafe.Add(a, _consts[49]))
	if b2 != p {
		goto W
	}
	b3 = 0
	*(*int32)(unsafe.Add(a, _consts[50])) = b3
W:
	b4 = *(*int32)(unsafe.Add(a, _consts[51]))
	if b4 != p {
		goto X
	}
	b5 = 0
	*(*int32)(unsafe.Add(a, _consts[52])) = b5
X:
	b6 = *(*int32)(unsafe.Add(a, _consts[53]))
	if b6 != p {
		goto Y
	}
	b7 = 0
	*(*int32)(unsafe.Add(a, _consts[54])) = b7
Y:
	b8 = *(*int32)(unsafe.Add(a, _consts[55]))
	if b8 != p {
		goto Z
	}
	b9 = 0
	*(*int32)(unsafe.Add(a, _consts[56])) = b9
Z:
	ca = *(*int32)(unsafe.Add(a, _consts[57]))
	if ca != p {
		goto aa
	}
	cb = 0
	*(*int32)(unsafe.Add(a, _consts[58])) = cb
aa:
	cc = *(*int32)(unsafe.Add(a, _consts[59]))
	if cc != p {
		goto w
	}
	cd = 0
	*(*int32)(unsafe.Add(a, _consts[60])) = cd
w:
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = g
	ce = base.B2i32(g != 1)
	if g != 1 {
		goto x
	}
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	if dW != 1 {
		goto x
	}
	fs = *(*float64)(unsafe.Add(a, uint32(b)+992))
	if base.F64_lt(h, fs) != 0 {
		goto e
	}
	k = h
	j = g
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*float64)(unsafe.Add(a, uint32(l0))) = k
	m.G0 = b + 3088
	return
a:
	return
N:
	dx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dy
	Fn2475(m, b+976, b+832)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto O
r:
	z = float64(1)
	goto s
P:
	dH = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dK
	aY = Fn3820(m, b+784, b+768)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY != 1 {
		goto r
	}
	z = float64(2)
	goto s
Q:
	dM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dP
	Fn1984(m, b+960, b+752, b+736)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto R
f:
	if I == 67 {
		goto ab
	}
	k = e
	j = t
	goto b
y:
	ax = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ax
	ay = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ay
	fm = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fn
	*(*int64)(unsafe.Add(a, uint32(b))) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ay
	Fn1984(m, b+3072, b+16, b)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	fo = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	fy = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	k = fy
	j = fo
	goto b
c:
	A = float64(0)
	goto v
z:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d
	ah = 4683495535154298880
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ah
	ai = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = ah
	dU = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dU
	bT = Fn3820(m, b+720, b+704)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if 2 <= uint32(bT) {
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d
	aj = 4683497253141217280
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aj
	ak = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = aj
	dV = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dV
	bV = Fn3820(m, b+688, b+672)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if 1 <= bV {
		goto c
	}
	A = float64(1)
	goto v
u:
	e = *(*float64)(unsafe.Add(a, uint32(b)+960))
	t = *(*int64)(unsafe.Add(a, uint32(b)+968))
	I = t & -129
	if I != 67 {
		goto A
	}
	n = base.I32_trunc_sat_f64_u(e)
	bi = *(*int32)(unsafe.Add(a, _consts[45]))
	if bi != n {
		goto ac
	}
	bj = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = bj
ac:
	bk = *(*int32)(unsafe.Add(a, _consts[47]))
	if bk != n {
		goto ad
	}
	bl = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = bl
ad:
	bm = *(*int32)(unsafe.Add(a, _consts[49]))
	if bm != n {
		goto ae
	}
	bn = 0
	*(*int32)(unsafe.Add(a, _consts[50])) = bn
ae:
	bo = *(*int32)(unsafe.Add(a, _consts[51]))
	if bo != n {
		goto af
	}
	bp = 0
	*(*int32)(unsafe.Add(a, _consts[52])) = bp
af:
	bq = *(*int32)(unsafe.Add(a, _consts[53]))
	if bq != n {
		goto ag
	}
	br = 0
	*(*int32)(unsafe.Add(a, _consts[54])) = br
ag:
	bs = *(*int32)(unsafe.Add(a, _consts[55]))
	if bs != n {
		goto ah
	}
	bt = 0
	*(*int32)(unsafe.Add(a, _consts[56])) = bt
ah:
	bu = *(*int32)(unsafe.Add(a, _consts[57]))
	if bu != n {
		goto ai
	}
	bv = 0
	*(*int32)(unsafe.Add(a, _consts[58])) = bv
ai:
	bw = *(*int32)(unsafe.Add(a, _consts[59]))
	if bw != n {
		goto A
	}
	bx = 0
	*(*int32)(unsafe.Add(a, _consts[60])) = bx
A:
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = e
	if P != 195 {
		goto d
	}
	if t != 1 {
		goto d
	}
	if base.F64_ge(e, float64(0)) == 0 {
		goto d
	}
	by = 0
	bz = *(*int32)(unsafe.Add(a, _consts[1]))
	fr = *(*float64)(unsafe.Add(a, uint32(l1)))
	R = bz + base.I32_trunc_sat_f64_u(fr)
	bA = *(*int32)(unsafe.Add(a, uint32(R)))
	if base.F64_lt(e, base.F64_convert_i32_s(bA)) == by {
		goto d
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(R+base.I32_trunc_sat_f64_u(e))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 1
	az = base.F64_convert_i32_u(bB)
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = az
	aB = az
aj:
	if base.F64_eq(aB, float64(10)) != 0 {
		goto B
	}
	goto f
C:
	if base.I32_wrap_i64(d) != 1 {
		goto z
	}
	if Q != 13 {
		goto z
	}
	goto u
t:
	L = *(*float64)(unsafe.Add(a, uint32(b)+960))
	H = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if H&-129 != 67 {
		k = L
		j = H
		goto b
	}
	l = base.I32_trunc_sat_f64_u(L)
	a2 = *(*int32)(unsafe.Add(a, _consts[45]))
	if a2 != l {
		goto ak
	}
	a3 = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = a3
ak:
	a4 = *(*int32)(unsafe.Add(a, _consts[47]))
	if a4 != l {
		goto al
	}
	a5 = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = a5
al:
	a6 = *(*int32)(unsafe.Add(a, _consts[49]))
	if a6 != l {
		goto am
	}
	a7 = 0
	*(*int32)(unsafe.Add(a, _consts[50])) = a7
am:
	a8 = *(*int32)(unsafe.Add(a, _consts[51]))
	if a8 != l {
		goto an
	}
	a9 = 0
	*(*int32)(unsafe.Add(a, _consts[52])) = a9
an:
	ba = *(*int32)(unsafe.Add(a, _consts[53]))
	if ba != l {
		goto ao
	}
	bb = 0
	*(*int32)(unsafe.Add(a, _consts[54])) = bb
ao:
	bc = *(*int32)(unsafe.Add(a, _consts[55]))
	if bc != l {
		goto ap
	}
	bd = 0
	*(*int32)(unsafe.Add(a, _consts[56])) = bd
ap:
	be = *(*int32)(unsafe.Add(a, _consts[57]))
	if be != l {
		goto aq
	}
	bf = 0
	*(*int32)(unsafe.Add(a, _consts[58])) = bf
aq:
	bg = *(*int32)(unsafe.Add(a, _consts[59]))
	if bg != l {
		goto ar
	}
	bh = 0
	*(*int32)(unsafe.Add(a, _consts[60])) = bh
ar:
	k = L
	j = H
	goto b
S:
	Q = base.I32_trunc_sat_f64_u(f)
	a1 = base.B2i32(base.I32_wrap_i64(d) != 1)
	if base.I32_wrap_i64(d) != 1 {
		goto C
	}
	if Q != 10 {
		goto C
	}
	goto t
B:
	if I != 67 {
		goto as
	}
	o = base.I32_trunc_sat_f64_u(e)
	bD = *(*int32)(unsafe.Add(a, _consts[45]))
	if bD != o {
		goto at
	}
	bE = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = bE
at:
	bF = *(*int32)(unsafe.Add(a, _consts[47]))
	if bF != o {
		goto au
	}
	bG = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = bG
au:
	bH = *(*int32)(unsafe.Add(a, _consts[49]))
	if bH != o {
		goto av
	}
	bI = 0
	*(*int32)(unsafe.Add(a, _consts[50])) = bI
av:
	bJ = *(*int32)(unsafe.Add(a, _consts[51]))
	if bJ != o {
		goto aw
	}
	bK = 0
	*(*int32)(unsafe.Add(a, _consts[52])) = bK
aw:
	bL = *(*int32)(unsafe.Add(a, _consts[53]))
	if bL != o {
		goto ax
	}
	bM = 0
	*(*int32)(unsafe.Add(a, _consts[54])) = bM
ax:
	bN = *(*int32)(unsafe.Add(a, _consts[55]))
	if bN != o {
		goto ay
	}
	bO = 0
	*(*int32)(unsafe.Add(a, _consts[56])) = bO
ay:
	bP = *(*int32)(unsafe.Add(a, _consts[57]))
	if bP != o {
		goto az
	}
	bQ = 0
	*(*int32)(unsafe.Add(a, _consts[58])) = bQ
az:
	bR = *(*int32)(unsafe.Add(a, _consts[59]))
	if bR != o {
		goto aA
	}
	bS = 0
	*(*int32)(unsafe.Add(a, _consts[60])) = bS
aA:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = e
	goto y
aB:
	if base.I32_wrap_i64(af) != 1 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(aA) != 10 {
		goto f
	}
	goto B
d:
	dQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dT
	Fn2472(m, b+944, b+48, b+32)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+944))
	af = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if af != 1 {
		goto aB
	}
	aB = aA
	goto aj
as:
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = t
	ag = 1
	if t != ag {
		goto y
	}
	k = base.F64_add(e, float64(1))
	j = ag
	goto b
aC:
	if y != 67 {
		k = h
		j = g
		goto b
	}
	r = base.I32_trunc_sat_f64_u(h)
	c0 = *(*int32)(unsafe.Add(a, _consts[45]))
	if c0 != r {
		goto aD
	}
	c1 = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = c1
aD:
	c2 = *(*int32)(unsafe.Add(a, _consts[47]))
	if c2 != r {
		goto aE
	}
	c3 = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = c3
aE:
	c4 = *(*int32)(unsafe.Add(a, _consts[49]))
	if c4 != r {
		goto aF
	}
	c5 = 0
	*(*int32)(unsafe.Add(a, _consts[50])) = c5
aF:
	c6 = *(*int32)(unsafe.Add(a, _consts[51]))
	if c6 != r {
		goto aG
	}
	c7 = 0
	*(*int32)(unsafe.Add(a, _consts[52])) = c7
aG:
	c8 = *(*int32)(unsafe.Add(a, _consts[53]))
	if c8 != r {
		goto aH
	}
	c9 = 0
	*(*int32)(unsafe.Add(a, _consts[54])) = c9
aH:
	da = *(*int32)(unsafe.Add(a, _consts[55]))
	if da != r {
		goto aI
	}
	db = 0
	*(*int32)(unsafe.Add(a, _consts[56])) = db
aI:
	dc = *(*int32)(unsafe.Add(a, _consts[57]))
	if dc != r {
		goto aJ
	}
	dd = 0
	*(*int32)(unsafe.Add(a, _consts[58])) = dd
aJ:
	de = *(*int32)(unsafe.Add(a, _consts[59]))
	if de != r {
		goto aK
	}
	df = 0
	*(*int32)(unsafe.Add(a, _consts[60])) = df
aK:
	k = h
	j = g
	goto b
g:
	goto aC
e:
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = h
	d1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = g
	Fn2406(m, b+896, b+624, b+608)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d5
	Fn2405(m, b+880, b+592)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d7
	Fn2405(m, b+864, b+576)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d9
	Fn2403(m, b+976, b+560)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+984))
	if 1 < uint64(al+-1) {
		goto aL
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+976))
	aD = float64(0)
	if base.F64_gt(aC, aD)|base.F64_lt(aC, aD) != 1 {
		goto h
	}
D:
	J = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = J
	eg = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = eg
	if 1 < uint64(J+-1) {
		goto aM
	}
	aH = *(*float64)(unsafe.Add(a, uint32(b)+976))
	aI = float64(0)
	if base.F64_gt(aH, aI)|base.F64_lt(aH, aI) != 1 {
		goto i
	}
E:
	w = *(*float64)(unsafe.Add(a, uint32(b)+944))
	v = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = w
	if 1 < uint64(v+-1) {
		goto aN
	}
	aK = float64(0)
	if base.F64_gt(w, aK)|base.F64_lt(w, aK) != 1 {
		goto j
	}
	u = w
	i = v
k:
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = i
	aq = i + -1
	if 1 < uint64(aq) {
		goto aO
	}
	aL = *(*float64)(unsafe.Add(a, uint32(b)+928))
	aM = float64(0)
	if base.F64_gt(aL, aM)|base.F64_lt(aL, aM) != 1 {
		goto l
	}
aP:
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = i
	if uint64(aq) < 2 {
		D = u
		as = i
		goto F
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eS
	cO = Fn3700(m, b+320)
	a = m.M
	if cO == 0 {
		goto G
	}
	N = u
	K = i
aQ:
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = K
	if uint64(K+-1) <= 1 {
		E = N
		goto m
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e0
	cS = Fn3700(m, b+240)
	a = m.M
	if cS != 0 {
		goto H
	}
	goto g
x:
	dX = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d0
	cf = Fn3820(m, b+656, b+640)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if cf != -1 {
		goto g
	}
	if y != 67 {
		goto e
	}
	q = base.I32_trunc_sat_f64_u(h)
	ch = *(*int32)(unsafe.Add(a, _consts[45]))
	if ch != q {
		goto aR
	}
	ci = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = ci
aR:
	cj = *(*int32)(unsafe.Add(a, _consts[47]))
	if cj != q {
		goto aS
	}
	ck = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = ck
aS:
	cl = *(*int32)(unsafe.Add(a, _consts[49]))
	if cl != q {
		goto aT
	}
	cm = 0
	*(*int32)(unsafe.Add(a, _consts[50])) = cm
aT:
	cn = *(*int32)(unsafe.Add(a, _consts[51]))
	if cn != q {
		goto aU
	}
	co = 0
	*(*int32)(unsafe.Add(a, _consts[52])) = co
aU:
	cp = *(*int32)(unsafe.Add(a, _consts[53]))
	if cp != q {
		goto aV
	}
	cq = 0
	*(*int32)(unsafe.Add(a, _consts[54])) = cq
aV:
	cr = *(*int32)(unsafe.Add(a, _consts[55]))
	if cr != q {
		goto aW
	}
	cs = 0
	*(*int32)(unsafe.Add(a, _consts[56])) = cs
aW:
	ct = *(*int32)(unsafe.Add(a, _consts[57]))
	if ct != q {
		goto aX
	}
	cu = 0
	*(*int32)(unsafe.Add(a, _consts[58])) = cu
aX:
	cv = *(*int32)(unsafe.Add(a, _consts[59]))
	if cv != q {
		goto aY
	}
	cw = 0
	*(*int32)(unsafe.Add(a, _consts[60])) = cw
aY:
	goto e
h:
	aE = *(*float64)(unsafe.Add(a, uint32(b)+912))
	am = *(*int64)(unsafe.Add(a, uint32(b)+920))
	if am != 1 {
		goto aZ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 2
	S = base.F64_eq(aE, float64(8205))
	if S != 0 {
		goto a0
	}
	aF = float64(0)
a1:
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = aF
	if S != 0 {
		goto I
	}
n:
	ee = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ef
	goto D
aL:
	if al == 0 {
		goto h
	}
	ea = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eb
	cB = Fn3700(m, b+544)
	a = m.M
	if cB != 0 {
		goto D
	}
	goto h
I:
	ec = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ed
	Fn2404(m, b+944, b+528)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto n
aZ:
	if base.I32_wrap_i64(am) == 1 {
		goto a2
	}
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = 0
	goto n
a0:
	aF = float64(1)
	goto a1
a2:
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 2
	T = base.I32_trunc_sat_f64_u(aE)
	if T == 8205 {
		goto a3
	}
	aG = float64(0)
a4:
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = aG
	if T != 8205 {
		goto n
	}
	goto I
a3:
	aG = float64(1)
	goto a4
i:
	if base.F64_eq(B, float64(1)) != 0 {
		goto a5
	}
	C = float64(0)
a6:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = C
	aJ = float64(0)
	if base.F64_gt(C, aJ)|base.F64_lt(C, aJ) != 1 {
		goto a7
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = 4683497253141217280
	ao = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = ao
	eo = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if eo != ao {
		goto a8
	}
	fu = *(*float64)(unsafe.Add(a, uint32(b)+896))
	V = base.F64_le(fu, float64(127487))
a9:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(V)
a7:
	et = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = eu
	goto E
aM:
	if J == 0 {
		goto i
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ei
	cD = Fn3700(m, b+512)
	a = m.M
	if cD != 0 {
		goto E
	}
	goto i
a5:
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = 4683495535154298880
	an = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = an
	ej = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if ej != an {
		goto ba
	}
	ft = *(*float64)(unsafe.Add(a, uint32(b)+896))
	U = base.F64_ge(ft, float64(127462))
bb:
	C = base.F64_convert_i32_u(U)
	goto a6
ba:
	ek = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = en
	cE = Fn3820(m, b+496, b+480)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	U = base.B2i32(uint32(cE) < 2)
	goto bb
a8:
	ep = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = es
	cG = Fn3820(m, b+464, b+448)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	V = base.B2i32(cG < 1)
	goto a9
j:
	ex = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ey
	ap = 2
	W = Fn3806(m, b+416, 494624, 1)
	a = m.M
	if W != 0 {
		goto bc
	}
	u = base.F64_convert_i32_s(W)
	i = ap
	goto k
aN:
	if v == 0 {
		goto j
	}
	ev = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ew
	cI = Fn3700(m, b+432)
	a = m.M
	if cI != 0 {
		u = w
		i = v
		goto k
	}
	goto j
bc:
	ez = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eA
	X = Fn3806(m, b+400, 494624, 1)
	a = m.M
	if X != 0 {
		x = X
		goto o
	}
	eB = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eC
	Y = Fn3806(m, b+384, 494632, 1)
	a = m.M
	if Y != 0 {
		x = Y
		goto o
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eE
	Z = Fn3806(m, b+368, 494640, 2)
	a = m.M
	if Z != 0 {
		x = Z
		goto o
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eG
	cJ = Fn3806(m, b+352, 494648, 3)
	a = m.M
	x = cJ
o:
	u = base.F64_convert_i32_s(x)
	i = ap
	goto k
H:
	if base.F64_ne(B, float64(1)) != 0 {
		F = B
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = 4683495535154298880
	at = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = at
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if e1 != at {
		goto bd
	}
	fv = *(*float64)(unsafe.Add(a, uint32(b)+896))
	if base.F64_ge(fv, float64(127462)) != 0 {
		goto J
	}
	F = float64(1)
p:
	av = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = av
	fb = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = 4679239875398991872
	aw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = aw
	if av != aw {
		goto be
	}
	fx = *(*float64)(unsafe.Add(a, uint32(b)+896))
	ac = base.F64_gt(fx, float64(65535))
bf:
	if ac != 0 {
		goto bg
	}
	O = float64(1)
bh:
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 1
	if g != 1 {
		goto bi
	}
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_add(h, O)
bj:
	fk = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = fl
	B = F
	goto T
m:
	aP = float64(0)
	if base.F64_gt(E, aP)|base.F64_lt(E, aP) != 1 {
		goto g
	}
	goto H
G:
	eT = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eU
	cP = Fn3806(m, b+224, 494648, 3)
	a = m.M
	if cP != 0 {
		goto K
	}
	eV = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eW
	cQ = Fn3806(m, b+208, 460336, 1)
	a = m.M
	if cQ != 0 {
		goto K
	}
	E = float64(0)
	goto m
F:
	aO = float64(0)
	if base.F64_gt(D, aO)|base.F64_lt(D, aO) == 1 {
		N = D
		K = as
		goto aQ
	}
	goto G
l:
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eK
	cL = Fn3806(m, b+304, 494640, 2)
	a = m.M
	if cL != 0 {
		goto L
	}
	eL = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eM
	cM = Fn3806(m, b+288, 494632, 1)
	a = m.M
	if cM != 0 {
		goto L
	}
	G = 0
M:
	ar = 2
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ar
	aN = base.F64_convert_i32_s(G)
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = aN
	D = aN
	as = ar
	goto F
aO:
	if i == 0 {
		goto l
	}
	eH = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eI
	cK = Fn3700(m, b+336)
	a = m.M
	if cK != 0 {
		goto aP
	}
	goto l
L:
	eN = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eO
	aa = Fn3806(m, b+272, 494632, 1)
	a = m.M
	if aa != 0 {
		G = aa
		goto M
	}
	eP = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eQ
	cN = Fn3806(m, b+256, 460336, 1)
	a = m.M
	G = cN
	goto M
K:
	eX = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eY
	cR = Fn3806(m, b+192, 460336, 1)
	a = m.M
	E = base.F64_convert_i32_s(cR)
	goto m
J:
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = 4683497253141217280
	au = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = au
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if e6 != au {
		goto bk
	}
	fw = *(*float64)(unsafe.Add(a, uint32(b)+896))
	ab = base.F64_le(fw, float64(127487))
bl:
	if ab != 0 {
		goto bm
	}
	aQ = float64(1)
bn:
	F = aQ
	goto p
bd:
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e5
	cT = Fn3820(m, b+176, b+160)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	if uint32(cT) <= 1 {
		goto J
	}
	F = float64(1)
	goto p
bk:
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fa
	cV = Fn3820(m, b+144, b+128)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	ab = base.B2i32(cV < 1)
	goto bl
bm:
	aQ = float64(2)
	goto bn
be:
	fc = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ff
	cX = Fn3820(m, b+112, b+96)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	ac = base.B2i32(cX == 1)
	goto bf
bg:
	O = float64(2)
	goto bh
bi:
	fg = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fj
	Fn1603(m, b+944, b+80, b+64)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto bj
ab:
	s = base.I32_trunc_sat_f64_u(e)
	dh = *(*int32)(unsafe.Add(a, _consts[45]))
	if dh != s {
		goto bo
	}
	di = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = di
bo:
	dj = *(*int32)(unsafe.Add(a, _consts[47]))
	if dj != s {
		goto bp
	}
	dk = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = dk
bp:
	dl = *(*int32)(unsafe.Add(a, _consts[49]))
	if dl != s {
		goto bq
	}
	dm = 0
	*(*int32)(unsafe.Add(a, _consts[50])) = dm
bq:
	dn = *(*int32)(unsafe.Add(a, _consts[51]))
	if dn != s {
		goto br
	}
	do = 0
	*(*int32)(unsafe.Add(a, _consts[52])) = do
br:
	dp = *(*int32)(unsafe.Add(a, _consts[53]))
	if dp != s {
		goto bs
	}
	dq = 0
	*(*int32)(unsafe.Add(a, _consts[54])) = dq
bs:
	dr = *(*int32)(unsafe.Add(a, _consts[55]))
	if dr != s {
		goto bt
	}
	ds = 0
	*(*int32)(unsafe.Add(a, _consts[56])) = ds
bt:
	dt = *(*int32)(unsafe.Add(a, _consts[57]))
	if dt != s {
		goto bu
	}
	du = 0
	*(*int32)(unsafe.Add(a, _consts[58])) = du
bu:
	dv = *(*int32)(unsafe.Add(a, _consts[59]))
	if dv != s {
		goto bv
	}
	dw = 0
	*(*int32)(unsafe.Add(a, _consts[60])) = dw
bv:
	k = e
	j = t
	goto b
}
