package p182

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p181"
	"unsafe"
)

func Fn175(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bt, b, bu, bv, bw, bx, by, bz, bA, ag, bB, bC, ah, bD, e, ai int32
	var f, bE, g, E, bF, aj, ak, al, bG, bH, am, h, bI, i, F, bJ int32
	var an, ao, ap, bK, bL, c, aq, j, bM, k, G, bN, ar, as, at, bO int32
	var bP, au, l, bQ, n, H, bR, av, aw, ax, bS, bT, ay, o, bU, p int32
	var I, bV, az, aA, aB, bW, bX, aC, q, bY, r, J, bZ, aD, aE, aF int32
	var b0, b1, aG, b2, b3, b4, aH, s, b5, t, K, b6, aI, aJ, aK, b7 int32
	var b8, aL, u, b9, v, L, ca, aM, aN, aO, cb, cc, aP, w, cd, x int32
	var N, ce, aQ, aR, aS, cf, cg, aT, y, ch, z, O, ci, aU, aV, aW int32
	var cj, ck, aX, A, cl, B, P, cm, aY, aZ, a0, cn, co, a1, C, cp int32
	var D, Q, cq, a2, a3, a4, cr, cs, ct, cu int32
	var d, a5, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI int64
	var cJ, cK, cL, cM, a6, cN, cO, cP, cQ, cR, cS, cT, cU, R, S, a7 int64
	var a8, cV, cW, cX, cY, cZ, c0, a9, ba, c1, c2, c3, c4, c5, c6, c7 int64
	var c8, T, U, bb, bc, c9, da, db, dc, dd, de, bd, be, df, dg, dh int64
	var di, dj, dk, dl, dm, V, W, dn, do, dp, dq, dr, ds, dt, du, dv int64
	var dw, X, Y, dx, dy, dz, dA, Z, dB, dC, dD, dE, bf, dF, dG, dH int64
	var dI, dJ, dK, bg, bh, dL, dM, dN, dO, dP, dQ, dR, dS, aa, ab, bi int64
	var bj, dT, dU, dV, dW, dX, dY, bk, bl, dZ, d0, d1, d2, d3, d4, d5 int64
	var d6, ac, ad, d7, d8, d9, ea, eb, ec, ed, ee, bm, bn, ef, eg, eh int64
	var ei, ej, ek, el, em, ae, af, en, eo, ep, eq, er, es, bo int64
	var et, bp, bq, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG float64
	var br, bs, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS float64
	bt = m.G0
	b = bt - 3072
	m.G0 = b
	if 33030144 <= uint32(b+1024) {
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bu-(b+1024)) < 131073 {
		goto d
	}
	Fn8678(m, b+1024)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = d
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if a5 == d {
		goto e
	}
	if a5 != 7 {
		goto t
	}
	et = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(et) == 0 {
		goto e
	}
t:
	cv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cw
	Fn10157(m, b+1008, b+800, 135424, 3860520)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cy
	Fn10157(m, b+976, b+784, 111736, 3860592)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cC
	Fn10157(m, b+944, b+768, 127936, 3860664)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cG
	Fn10157(m, b+912, b+752, 123848, 3860736)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cK
	Fn10157(m, b+880, b+736, 127048, 3860808)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cM
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	if 1 < uint64(a6+-1) {
		goto u
	}
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	bp = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	bq = float64(0)
	if base.F64_gt(bp, bq)|base.F64_lt(bp, bq) == 1 {
		e = ag
		goto f
	}
	c = ag
c:
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = c4
	aq = 0
	ey = *(*float64)(unsafe.Add(a, uint32(l2)))
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if c5 == 7 {
		goto v
	}
	j = aq
w:
	if j == 0 {
		k = aq
		goto x
	}
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = bM
x:
	if k == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[2])))
	if int32(uint32(G)>>16) != k {
		goto g
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	ar = c + bN
	as = G & 65535
	at = as << 3
	c6 = int64(*(*uint8)(unsafe.Add(a, uint32(ar+as+at&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = c6
	ez = *(*float64)(unsafe.Add(a, uint32(ar+at+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = ez
y:
	T = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = T
	bb = 4683276320023511040
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bb
	bc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = U
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bb
	Fn9870(m, b+864, b+576, b+560, b+544)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	au = 0
	eA = *(*float64)(unsafe.Add(a, uint32(l2)))
	db = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if db == 7 {
		goto z
	}
	l = au
A:
	if l == 0 {
		n = au
		goto B
	}
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = bQ
B:
	if n == 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[3])))
	if int32(uint32(H)>>16) != n {
		goto h
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	av = c + bR
	aw = H & 65535
	ax = aw << 3
	dc = int64(*(*uint8)(unsafe.Add(a, uint32(av+aw+ax&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dc
	eB = *(*float64)(unsafe.Add(a, uint32(av+ax+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = eB
C:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bd
	df = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dg
	Fn9881(m, b+864, b+512, b+496)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = di
	ay = 0
	eC = *(*float64)(unsafe.Add(a, uint32(l2)))
	dj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dj == 7 {
		goto D
	}
	o = ay
E:
	if o == 0 {
		p = ay
		goto F
	}
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = bU
F:
	if p == 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[4])))
	if int32(uint32(I)>>16) != p {
		goto i
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	az = c + bV
	aA = I & 65535
	aB = aA << 3
	dk = int64(*(*uint8)(unsafe.Add(a, uint32(az+aA+aB&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dk
	eD = *(*float64)(unsafe.Add(a, uint32(az+aB+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = eD
G:
	V = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = V
	dn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dq
	Fn9870(m, b+864, b+464, b+448, b+432)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ds
	aC = 0
	eE = *(*float64)(unsafe.Add(a, uint32(l2)))
	dt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dt == 7 {
		goto H
	}
	q = aC
I:
	if q == 0 {
		r = aC
		goto J
	}
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = bY
J:
	if r == 0 {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[5])))
	if int32(uint32(J)>>16) != r {
		goto j
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	aD = c + bZ
	aE = J & 65535
	aF = aE << 3
	du = int64(*(*uint8)(unsafe.Add(a, uint32(aD+aE+aF&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = du
	eF = *(*float64)(unsafe.Add(a, uint32(aD+aF+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = eF
K:
	X = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = X
	dx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dA
	Fn9870(m, b+864, b+400, b+384, b+368)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+936))
	if Z == 0 {
		goto b
	}
	eG = *(*float64)(unsafe.Add(a, uint32(b)+928))
	aG = base.I32_trunc_sat_f64_u(eG)
	if Z != 7 {
		goto L
	}
	if aG == 0 {
		goto b
	}
L:
	if base.I32_wrap_i64(Z) != 72 {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 1
	b2 = *(*int32)(unsafe.Add(a, uint32(c+aG)))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(b2)
N:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	if 1 < uint64(bf+-1) {
		goto O
	}
	br = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	bs = float64(0)
	if base.F64_gt(br, bs)|base.F64_lt(br, bs) == 1 {
		goto k
	}
b:
	aX = 0
	eP = *(*float64)(unsafe.Add(a, uint32(l2)))
	eb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eb == 7 {
		goto P
	}
	A = aX
Q:
	if A == 0 {
		B = aX
		goto R
	}
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(c+A)+6)))
	B = cl
R:
	if B == 0 {
		goto l
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+B<<2&28)+uint32(_consts[6])))
	if int32(uint32(P)>>16) != B {
		goto l
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c+A)+12))
	aY = c + cm
	aZ = P & 65535
	a0 = aZ << 3
	ec = int64(*(*uint8)(unsafe.Add(a, uint32(aY+aZ+a0&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ec
	eQ = *(*float64)(unsafe.Add(a, uint32(aY+a0+P&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = eQ
S:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bm
	ef = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eg
	Fn9881(m, b+864, b+80, b+64)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	eh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ei
	a1 = 0
	eR = *(*float64)(unsafe.Add(a, uint32(l2)))
	ej = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ej == 7 {
		goto T
	}
	C = a1
U:
	if C == 0 {
		D = a1
		goto V
	}
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(c+C)+6)))
	D = cp
V:
	if D == 0 {
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+D<<2&28)+uint32(_consts[7])))
	if int32(uint32(Q)>>16) != D {
		goto m
	}
	cq = *(*int32)(unsafe.Add(a, uint32(c+C)+12))
	a2 = c + cq
	a3 = Q & 65535
	a4 = a3 << 3
	ek = int64(*(*uint8)(unsafe.Add(a, uint32(a2+a3+a4&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ek
	eS = *(*float64)(unsafe.Add(a, uint32(a2+a4+Q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = eS
W:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	en = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b))) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eq
	Fn9870(m, b+864, b+32, b+16, b)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ct == 0 {
		goto X
	}
	er = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = es
Y:
	m.G0 = b + 3072
	return
a:
	return
e:
	Fn10017(m, 42, 96968)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cQ
	ai = 0
	eu = *(*float64)(unsafe.Add(a, uint32(l2)))
	cR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cR == 7 {
		goto Z
	}
	f = ai
aa:
	if f == 0 {
		g = ai
		goto ab
	}
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(e+f)+6)))
	g = bE
ab:
	if g == 0 {
		goto n
	}
	E = *(*int32)(unsafe.Add(a, uint32(e+g<<2&28)+uint32(_consts[8])))
	if int32(uint32(E)>>16) != g {
		goto n
	}
	bF = *(*int32)(unsafe.Add(a, uint32(e+f)+12))
	aj = e + bF
	ak = E & 65535
	al = ak << 3
	cS = int64(*(*uint8)(unsafe.Add(a, uint32(aj+ak+al&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cS
	ev = *(*float64)(unsafe.Add(a, uint32(aj+al+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = ev
ac:
	R = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = R
	a7 = 4683893146046693376
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = a7
	a8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = S
	cV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a7
	Fn9870(m, b+864, b+688, b+672, b+656)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	am = 0
	ew = *(*float64)(unsafe.Add(a, uint32(l2)))
	cX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cX == 7 {
		goto ad
	}
	h = am
ae:
	if h == 0 {
		i = am
		goto af
	}
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(e+h)+6)))
	i = bI
af:
	if i == 0 {
		goto o
	}
	F = *(*int32)(unsafe.Add(a, uint32(e+i<<2&28)+uint32(_consts[9])))
	if int32(uint32(F)>>16) != i {
		goto o
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(e+h)+12))
	an = e + bJ
	ao = F & 65535
	ap = ao << 3
	cY = int64(*(*uint8)(unsafe.Add(a, uint32(an+ao+ap&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cY
	ex = *(*float64)(unsafe.Add(a, uint32(an+ap+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = ex
ag:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a9
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c2
	Fn9881(m, b+864, b+624, b+608)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	c = e
	goto c
u:
	if a6 == 0 {
		bB = *(*int32)(unsafe.Add(a, _consts[1]))
		c = bB
		goto c
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cO
	bC = 0
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	bD = Fn10003(m, b+720)
	a = m.M
	if bD == bC {
		c = ah
		goto c
	}
	e = ah
	goto f
Z:
	f = base.I32_trunc_sat_f64_u(eu)
	goto aa
n:
	cT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cU
	Fn9162(m, b+864, b+704, 444072, 3860880)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto ac
ad:
	h = base.I32_trunc_sat_f64_u(ew)
	goto ae
o:
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c0
	Fn9162(m, b+864, b+640, 444040, 3860952)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto ag
v:
	j = base.I32_trunc_sat_f64_u(ey)
	goto w
g:
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c8
	Fn9162(m, b+864, b+592, 444072, 3861024)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto y
z:
	l = base.I32_trunc_sat_f64_u(eA)
	goto A
h:
	dd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = de
	Fn9162(m, b+864, b+528, 444040, 3861096)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto C
D:
	o = base.I32_trunc_sat_f64_u(eC)
	goto E
i:
	dl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dm
	Fn9162(m, b+864, b+480, 443768, 3861168)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto G
H:
	q = base.I32_trunc_sat_f64_u(eE)
	goto I
j:
	dv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dw
	Fn9162(m, b+864, b+416, 443768, 3861240)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto K
M:
	dB = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dC
	Fn9872(m, b+864, b+352)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dE
	goto N
k:
	aH = 0
	eH = *(*float64)(unsafe.Add(a, uint32(l2)))
	dH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dH == 7 {
		goto ah
	}
	s = aH
ai:
	if s == 0 {
		t = aH
		goto aj
	}
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = b5
aj:
	if t == 0 {
		goto p
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[10])))
	if int32(uint32(K)>>16) != t {
		goto p
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	aI = c + b6
	aJ = K & 65535
	aK = aJ << 3
	dI = int64(*(*uint8)(unsafe.Add(a, uint32(aI+aJ+aK&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dI
	eI = *(*float64)(unsafe.Add(a, uint32(aI+aK+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = eI
ak:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bg
	dL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dM
	Fn9881(m, b+864, b+304, b+288)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dO
	aL = 0
	eJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	dP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dP == 7 {
		goto al
	}
	u = aL
am:
	if u == 0 {
		v = aL
		goto an
	}
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = b9
an:
	if v == 0 {
		goto q
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[11])))
	if int32(uint32(L)>>16) != v {
		goto q
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	aM = c + ca
	aN = L & 65535
	aO = aN << 3
	dQ = int64(*(*uint8)(unsafe.Add(a, uint32(aM+aN+aO&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dQ
	eK = *(*float64)(unsafe.Add(a, uint32(aM+aO+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = eK
ao:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aa
	bi = 4683247182965374976
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bi
	bj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ab
	dT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bi
	Fn9870(m, b+864, b+256, b+240, b+224)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	aP = 0
	eL = *(*float64)(unsafe.Add(a, uint32(l2)))
	dV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dV == 7 {
		goto ap
	}
	w = aP
aq:
	if w == 0 {
		x = aP
		goto ar
	}
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = cd
ar:
	if x == 0 {
		goto r
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[12])))
	if int32(uint32(N)>>16) != x {
		goto r
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	aQ = c + ce
	aR = N & 65535
	aS = aR << 3
	dW = int64(*(*uint8)(unsafe.Add(a, uint32(aQ+aR+aS&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dW
	eM = *(*float64)(unsafe.Add(a, uint32(aQ+aS+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = eM
as:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bk
	dZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d0
	Fn9881(m, b+864, b+192, b+176)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = d2
	aT = 0
	eN = *(*float64)(unsafe.Add(a, uint32(l2)))
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if d3 == 7 {
		goto at
	}
	y = aT
au:
	if y == 0 {
		z = aT
		goto av
	}
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = ch
av:
	if z == 0 {
		goto s
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[13])))
	if int32(uint32(O)>>16) != z {
		goto s
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	aU = c + ci
	aV = O & 65535
	aW = aV << 3
	d4 = int64(*(*uint8)(unsafe.Add(a, uint32(aU+aV+aW&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = d4
	eO = *(*float64)(unsafe.Add(a, uint32(aU+aW+O&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = eO
aw:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ac
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ea
	Fn9870(m, b+864, b+144, b+128, b+112)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto b
O:
	if bf == 0 {
		goto b
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dG
	b4 = Fn10003(m, b+336)
	a = m.M
	if b4 == 0 {
		goto b
	}
	goto k
ah:
	s = base.I32_trunc_sat_f64_u(eH)
	goto ai
p:
	dJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dK
	Fn9162(m, b+864, b+320, 444040, 3861312)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto ak
al:
	u = base.I32_trunc_sat_f64_u(eJ)
	goto am
q:
	dR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dS
	Fn9162(m, b+864, b+272, 444072, 3861384)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto ao
ap:
	w = base.I32_trunc_sat_f64_u(eL)
	goto aq
r:
	dX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dY
	Fn9162(m, b+864, b+208, 444040, 3861456)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto as
at:
	y = base.I32_trunc_sat_f64_u(eN)
	goto au
s:
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d6
	Fn9162(m, b+864, b+160, 444120, 3861528)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto aw
P:
	A = base.I32_trunc_sat_f64_u(eP)
	goto Q
l:
	ed = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ee
	Fn9162(m, b+864, b+96, 444040, 3861600)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto S
T:
	C = base.I32_trunc_sat_f64_u(eR)
	goto U
m:
	el = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = em
	Fn9162(m, b+864, b+48, 443768, 3861672)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto W
X:
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bo
	*(*int64)(unsafe.Add(a, uint32(l0))) = bo
	goto Y
}
func Fn190(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var a1, b, a2, a3, x, y, c, e, a4, f, z, a5, I, J, K, a6 int32
	var L, g, a7, h, A, a8, N, O, P, a9, ba, Q, i, bb, j, bc int32
	var k, B, bd, R, S, T, be, bf, bg, bh, U, l, bi, n, C, bj int32
	var V, W, X, bk, bl, bm, bn, Y, o, bo, p, D, bp, Z, aa, ab int32
	var bq, br, bs, q, r, ac, bt, ad, s, bu, t, E, bv, ae, af, ag int32
	var bw, ah, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var bL, bM, u, v, ai, bN, bO, bP, bQ, bR int32
	var d, bS, bT, bU, bV, bW, aj, bX, bY, bZ, b0, b1, ak, al, b2, b3 int64
	var b4, b5, F, b6, b7, b8, b9, ca, cb, cc, cd, am, an, ao, ap, aq int64
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, ar, as, at int64
	var cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG int64
	var cH, cI, cJ, au, av, aw, cK, cL, ax, cM, cN, cO, cP, cQ, cR, cS int64
	var w, cT, ay, az, aA, aB, cU, cV, cW, cX, aC, aD, aE, cY, cZ, c0 int64
	var c1, c2, c3, c4, c5, c6, aF, aG, c7, c8, c9, da, db, aH, aI, G int64
	var dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, aJ, aK, aL, do int64
	var dp, dq, dr, ds, dt, du, dv, dw, aM, aN, dx, dy, dz, dA, dB, aO int64
	var aP, H, dC, dD, dE, dF, aQ, dG, dH, dI, dJ, dK, aR, aS, aT, aU int64
	var aV, aW, aX, aY, dL, dM, dN, dO, aZ, a0, dP, dQ, dR, dS int64
	var dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6 float64
	a1 = m.G0
	b = a1 - 3392
	m.G0 = b
	if 33030144 <= uint32(b+1344) {
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(a2-(b+1344)) < 131073 {
		goto d
	}
	Fn8678(m, b+1344)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = d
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
	x = 0
	y = Fn10106(m, x, 2)
	a = m.M
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	dT = *(*float64)(unsafe.Add(a, uint32(l2)))
	bS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bS == 7 {
		goto k
	}
	e = x
l:
	if e == 0 {
		f = x
		goto m
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = a4
m:
	if f == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[14])))
	if int32(uint32(z)>>16) != f {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	I = c + a5
	J = z & 65535
	K = J << 3
	bT = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bT
	dU = *(*float64)(unsafe.Add(a, uint32(I+K+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = dU
n:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bW
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = aj
	bX = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bX
	L = 0
	dV = *(*float64)(unsafe.Add(a, uint32(l2)))
	bY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bY == 7 {
		goto o
	}
	g = L
p:
	if g == 0 {
		h = L
		goto q
	}
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = a7
q:
	if h == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[15])))
	if int32(uint32(A)>>16) != h {
		goto f
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	N = c + a8
	O = A & 65535
	P = O << 3
	bZ = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bZ
	dW = *(*float64)(unsafe.Add(a, uint32(N+P+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = dW
r:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = al
	b2 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ak
	Fn186(m, b+1152, b, b+736, b+720)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = b5
	Q = 0
	Fn10112(m, y, Q, b+704)
	a = m.M
	i = c + y
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_convert_i32_u(y)
	F = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if F != 5 {
		goto s
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = b7
	Fn9238(m, l0, b+672)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
t:
	am = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if am == 0 {
		goto c
	}
	if am != 7 {
		goto u
	}
	dZ = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I32_trunc_sat_f64_u(dZ) == 0 {
		goto c
	}
u:
	bf = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if bf == 0 {
		goto v
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ao
	ap = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ap
	aq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aq
	Fn9303(m, b+1280, b+656, b+640, -378767545)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if F != 5 {
		goto w
	}
	ce = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cf
	Fn9238(m, b+1264, b+608)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
x:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	if cm&4294967167 != 67 {
		goto y
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = co
z:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = as
	at = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = 4694438218471309312
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = 4682408805349195776
	Fn10143(m, b+1232, 3, b+1088)
	a = m.M
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cw
	Fn9870(m, b+1312, b+576, b+560, b+544)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
c:
	ad = 0
	d4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	cP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cP == 7 {
		goto A
	}
	s = ad
B:
	if s == 0 {
		t = ad
		goto C
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = bu
C:
	if t == 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[16])))
	if int32(uint32(E)>>16) != t {
		goto g
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	ae = c + bv
	af = E & 65535
	ag = af << 3
	cQ = int64(*(*uint8)(unsafe.Add(a, uint32(ae+af+ag&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cQ
	d5 = *(*float64)(unsafe.Add(a, uint32(ae+ag+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = d5
D:
	w = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cT
	if w == 0 {
		goto b
	}
	if base.I32_wrap_i64(w) == 5 {
		goto b
	}
	d6 = *(*float64)(unsafe.Add(a, uint32(l0)))
	ah = 0
	if base.B2i32(w != 7)|base.B2i32(base.I32_trunc_sat_f64_u(d6) != ah) == ah {
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if bx == 0 {
		goto E
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = az
	aA = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aA
	aB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aB
	Fn9303(m, b+1168, b+416, b+400, -378767545)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cX
	Fn10157(m, b+1168, b+384, 128016, 5474256)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aC
	Fn10157(m, b+1168, b+368, 222232, 5474328)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aE
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cY
	if aE&4294967167 != 67 {
		goto F
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = c0
G:
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c6
	Fn10157(m, b+1168, b+336, 128016, 5474400)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aF
	Fn10157(m, b+1216, b+320, 222240, 5474472)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	if c7&4294967167 != 67 {
		goto H
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = c9
I:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aI
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = 4687606746569506816
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = 4687607021447413760
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = 4662254757212061696
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = G
	Fn10143(m, b+1184, 5, b+928)
	a = m.M
	de = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dj
	Fn9870(m, b+1168, b+288, b+272, b+256)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dl
b:
	bO = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if bO == 0 {
		goto J
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = aS
	aT = 4681420344395825152
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aT
	aU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aU
	Fn9303(m, b+1168, b+96, b+80, -2121884290)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aW
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aX
	aY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aV
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dM
	Fn9870(m, b+1168, b+64, b+48, b+32)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dO
K:
	m.G0 = b + 3392
	return
a:
	return
k:
	e = base.I32_trunc_sat_f64_u(dT)
	goto l
e:
	bU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bV
	Fn9162(m, b+1168, b+768, 593440, 5473824)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto n
o:
	g = base.I32_trunc_sat_f64_u(dV)
	goto p
f:
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = b1
	Fn9162(m, b+1168, b+752, 592328, 5473896)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto r
s:
	dX = *(*float64)(unsafe.Add(a, uint32(l2)))
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b8 == 7 {
		goto L
	}
	j = 0
M:
	if j == 0 {
		k = Q
		goto N
	}
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = bc
N:
	if k == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[17])))
	if int32(uint32(B)>>16) != k {
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	R = c + bd
	S = B & 65535
	T = S << 3
	b9 = int64(*(*uint8)(unsafe.Add(a, uint32(R+S+T&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = b9
	dY = *(*float64)(unsafe.Add(a, uint32(R+T+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = dY
O:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cd
	goto t
L:
	j = base.I32_trunc_sat_f64_u(dX)
	goto M
h:
	ca = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cb
	Fn9162(m, b+1168, b+688, 592344, 5473968)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto O
v:
	if F != 5 {
		goto P
	}
	cx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cy
	Fn9238(m, b+1296, b+512)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
Q:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	if cF&4294967167 != 67 {
		goto R
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cH
S:
	au = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = av
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = 4694438218471309312
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = 4682408805349195776
	Fn10143(m, b+1264, 3, b+1040)
	a = m.M
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	q = Fn10049(m, bs, 72)
	a = m.M
	r = c + q
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = q + 16
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = ac
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cL
	Fn10109(m, q, ac, b+480)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(q)
	ax = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ax
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cO
	Fn9301(m, b+1312, b+464, b+448)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto c
w:
	U = 0
	d0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	cg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cg == 7 {
		goto T
	}
	l = U
U:
	if l == 0 {
		n = U
		goto V
	}
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = bi
V:
	if n == 0 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[19])))
	if int32(uint32(C)>>16) != n {
		goto i
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	V = c + bj
	W = C & 65535
	X = W << 3
	ch = int64(*(*uint8)(unsafe.Add(a, uint32(V+W+X&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ch
	d1 = *(*float64)(unsafe.Add(a, uint32(V+X+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = d1
W:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cl
	goto x
T:
	l = base.I32_trunc_sat_f64_u(d0)
	goto U
i:
	ci = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cj
	Fn9162(m, b+1168, b+624, 592344, 5474040)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto W
y:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cq
	Fn9072(m, b+1168, b+592)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto z
P:
	Y = 0
	d2 = *(*float64)(unsafe.Add(a, uint32(l2)))
	cz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cz == 7 {
		goto X
	}
	o = Y
Y:
	if o == 0 {
		p = Y
		goto Z
	}
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = bo
Z:
	if p == 0 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[20])))
	if int32(uint32(D)>>16) != p {
		goto j
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	Z = c + bp
	aa = D & 65535
	ab = aa << 3
	cA = int64(*(*uint8)(unsafe.Add(a, uint32(Z+aa+ab&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cA
	d3 = *(*float64)(unsafe.Add(a, uint32(Z+ab+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = d3
aa:
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cE
	goto Q
X:
	o = base.I32_trunc_sat_f64_u(d2)
	goto Y
j:
	cB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cC
	Fn9162(m, b+1168, b+528, 592344, 5474112)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto aa
R:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cJ
	Fn9072(m, b+1168, b+496)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto S
A:
	s = base.I32_trunc_sat_f64_u(d4)
	goto B
g:
	cR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cS
	Fn9162(m, b+1168, b+432, 128032, 5474184)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto D
E:
	dm = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dn
	Fn10157(m, b+1168, b+240, 128016, 5474544)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aJ
	Fn10157(m, b+1168, b+224, 222232, 5474616)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aL
	do = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = do
	if aL&4294967167 != 67 {
		goto ab
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dq
ac:
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dw
	Fn10157(m, b+1168, b+192, 128016, 5474688)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aM
	Fn10157(m, b+1248, b+176, 222240, 5474760)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	if dx&4294967167 != 67 {
		goto ad
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dz
ae:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aP
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = 4687606746569506816
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = 4687607021447413760
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = 4662254757212061696
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = H
	Fn10143(m, b+1216, 5, b+848)
	a = m.M
	bM = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	u = Fn10049(m, bM, 72)
	a = m.M
	v = c + u
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = u + 16
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = ai
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dF
	Fn10109(m, u, ai, b+144)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(u)
	aQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aQ
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dI
	Fn9301(m, b+1168, b+128, b+112)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dK
	goto b
F:
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c2
	Fn9072(m, b+1168, b+352)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto G
H:
	da = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = db
	Fn9072(m, b+1168, b+304)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto I
ab:
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ds
	Fn9072(m, b+1168, b+208)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto ac
ad:
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dB
	Fn9072(m, b+1168, b+160)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto ae
J:
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aZ
	a0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = a0
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b))) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a0
	Fn9192(m, b+1168, b+16, b)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dS
	goto K
}
func Fn269(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bv, b, bw, bx, U, c, e, by, f, D, bz, V, W, X, bA, bB int32
	var Y, g, bC, h, E, bD, Z, aa, ab, bE, bF, bG, ac, i, bH, j int32
	var F, bI, ad, ae, af, bJ, bK, ag, k, bL, l, G, bM, ah, ai, aj int32
	var bN, bO, ak, n, bP, o, H, bQ, al, am, an, bR, bS, ao, p, bT int32
	var q, I, bU, ap, aq, ar, bV, bW, bX, bY, bZ, b0, as, r, b1, s int32
	var J, b2, at, au, av, b3, b4, b5, aw, t, b6, u, K, b7, ax, ay int32
	var az, b8, b9, aA, v, ca, w, L, cb, aB, aC, aD, cc, cd, aE, x int32
	var ce, y, N, cf, aF, aG, aH, cg, ch, aI, z, ci, A, O, cj, aJ int32
	var aK, aL, ck, cl, aM, B, cm, C, P, cn, aN, aO, aP, co, cp, cq int32
	var cr, cs int32
	var d, ct, cu, cv, cw, aQ, aR, cx, cy, cz, cA, cB, cC, cD, cE, Q int64
	var R, cF, cG, cH, cI, aS, cJ, cK, cL, cM, cN, cO, aT, aU, cP, cQ int64
	var cR, cS, cT, cU, cV, cW, cX, cY, aV, aW, aX, aY, cZ, c0, c1, c2 int64
	var aZ, a0, a1, a2, c3, c4, c5, c6, a3, a4, a5, a6, a7, a8, c7, c8 int64
	var a9, c9, da, ba, bb, db, dc, bc, dd, de, df, dg, dh, di, dj, dk int64
	var S, T, bd, be, dl, dm, bf, dn, do, dp, dq, dr, ds, dt, du, bg int64
	var bh, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, bi int64
	var bj, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, bk, dV, dW int64
	var dX, dY, dZ, d0, d1, d2, d3, d4, d5, bl, d6, d7, d8, d9, ea, eb int64
	var ec, ed, ee, ef, eg, bm, eh, ei, ej, ek, el, em, en int64
	var eo, ep, eq, er, bn, bo, es, et, eu, ev, ew, ex, ey, ez, bp, bq float64
	var br, bs, eA, eB, bt, bu, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL float64
	bv = m.G0
	b = bv - 3104
	m.G0 = b
	if 33030144 <= uint32(b+1056) {
		goto g
	}
	bw = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bw-(b+1056)) < 131073 {
		goto g
	}
	Fn8678(m, b+1056)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
g:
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
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = d
	U = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	eo = *(*float64)(unsafe.Add(a, uint32(l1)))
	ct = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ct == 7 {
		goto u
	}
	e = U
v:
	if e == 0 {
		f = U
		goto w
	}
	by = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = by
w:
	if f == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[21])))
	if int32(uint32(D)>>16) != f {
		goto h
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	V = c + bz
	W = D & 65535
	X = W << 3
	cu = int64(*(*uint8)(unsafe.Add(a, uint32(V+W+X&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cu
	ep = *(*float64)(unsafe.Add(a, uint32(V+X+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = ep
x:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aQ
	Fn10157(m, b+1008, b+752, 128016, 3594336)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cA
	Y = 0
	eq = *(*float64)(unsafe.Add(a, uint32(l1)))
	cB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cB == 7 {
		goto y
	}
	g = Y
z:
	if g == 0 {
		h = Y
		goto A
	}
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = bC
A:
	if h == 0 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[22])))
	if int32(uint32(E)>>16) != h {
		goto i
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	Z = c + bD
	aa = E & 65535
	ab = aa << 3
	cC = int64(*(*uint8)(unsafe.Add(a, uint32(Z+aa+ab&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cC
	er = *(*float64)(unsafe.Add(a, uint32(Z+ab+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = er
B:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = Q
	cF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cI
	Fn9870(m, b+880, b+720, b+704, b+688)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if 1 < uint64(aS+-1) {
		goto C
	}
	bn = *(*float64)(unsafe.Add(a, uint32(b)+880))
	bo = float64(0)
	if base.F64_gt(bn, bo)|base.F64_lt(bn, bo) != 1 {
		goto c
	}
D:
	ag = 0
	eu = *(*float64)(unsafe.Add(a, uint32(l1)))
	cV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cV == 7 {
		goto E
	}
	k = ag
F:
	if k == 0 {
		l = ag
		goto G
	}
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = bL
G:
	if l == 0 {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[23])))
	if int32(uint32(G)>>16) != l {
		goto j
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	ah = c + bM
	ai = G & 65535
	aj = ai << 3
	cW = int64(*(*uint8)(unsafe.Add(a, uint32(ah+ai+aj&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cW
	ev = *(*float64)(unsafe.Add(a, uint32(ah+aj+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = ev
H:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aV
	Fn10157(m, b+896, b+640, 263048, 3594624)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aX
	ak = 0
	ew = *(*float64)(unsafe.Add(a, uint32(l1)))
	cZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cZ == 7 {
		goto I
	}
	n = ak
J:
	if n == 0 {
		o = ak
		goto K
	}
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = bP
K:
	if o == 0 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[24])))
	if int32(uint32(H)>>16) != o {
		goto k
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	al = c + bQ
	am = H & 65535
	an = am << 3
	c0 = int64(*(*uint8)(unsafe.Add(a, uint32(al+am+an&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = c0
	ex = *(*float64)(unsafe.Add(a, uint32(al+an+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = ex
L:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aZ
	Fn10157(m, b+896, b+608, 263632, 3594768)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = a1
	ao = 0
	ey = *(*float64)(unsafe.Add(a, uint32(l1)))
	c3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if c3 == 7 {
		goto M
	}
	p = ao
N:
	if p == 0 {
		q = ao
		goto O
	}
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = bT
O:
	if q == 0 {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[25])))
	if int32(uint32(I)>>16) != q {
		goto l
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	ap = c + bU
	aq = I & 65535
	ar = aq << 3
	c4 = int64(*(*uint8)(unsafe.Add(a, uint32(ap+aq+ar&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = c4
	ez = *(*float64)(unsafe.Add(a, uint32(ap+ar+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = ez
P:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a3
	Fn10157(m, b+896, b+576, 263664, 3594912)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = a6
	a7 = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = a7
	a8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = a5
	c7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	c8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c7
	Fn9906(m, b+864, b+560, b+544)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if 1 < uint64(a9+-1) {
		goto Q
	}
	bp = *(*float64)(unsafe.Add(a, uint32(b)+864))
	bq = float64(0)
	if base.F64_gt(bp, bq)|base.F64_lt(bp, bq) != 1 {
		goto d
	}
b:
	dp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dq
	aw = 0
	eC = *(*float64)(unsafe.Add(a, uint32(l1)))
	dr = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dr == 7 {
		goto R
	}
	t = aw
S:
	if t == 0 {
		u = aw
		goto T
	}
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = b6
T:
	if u == 0 {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[26])))
	if int32(uint32(K)>>16) != u {
		goto m
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	ax = c + b7
	ay = K & 65535
	az = ay << 3
	ds = int64(*(*uint8)(unsafe.Add(a, uint32(ax+ay+az&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ds
	eD = *(*float64)(unsafe.Add(a, uint32(ax+az+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = eD
U:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bh
	dv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	dw = *(*int64)(unsafe.Add(a, uint32(l1)))
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dv
	dz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dC
	Fn9933(m, b+1024, b+368, b+352, b+336, b+320, b+304)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
V:
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dQ
	aE = 0
	eG = *(*float64)(unsafe.Add(a, uint32(l1)))
	dR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dR == 7 {
		goto W
	}
	x = aE
X:
	if x == 0 {
		y = aE
		goto Y
	}
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = ce
Y:
	if y == 0 {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[27])))
	if int32(uint32(N)>>16) != y {
		goto n
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	aF = c + cf
	aG = N & 65535
	aH = aG << 3
	dS = int64(*(*uint8)(unsafe.Add(a, uint32(aF+aG+aH&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dS
	eH = *(*float64)(unsafe.Add(a, uint32(aF+aH+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = eH
Z:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bk
	dV = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dV
	if base.I32_wrap_i64(bk) == 0 {
		goto aa
	}
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dZ
	Fn9166(m, b+896, b+192, 263048, b+176, 3595272, 1)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = d1
	aI = 0
	eI = *(*float64)(unsafe.Add(a, uint32(l1)))
	d2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if d2 == 7 {
		goto ab
	}
	z = aI
ac:
	if z == 0 {
		A = aI
		goto ad
	}
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = ci
ad:
	if A == 0 {
		goto o
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[28])))
	if int32(uint32(O)>>16) != A {
		goto o
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	aJ = c + cj
	aK = O & 65535
	aL = aK << 3
	d3 = int64(*(*uint8)(unsafe.Add(a, uint32(aJ+aK+aL&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = d3
	eJ = *(*float64)(unsafe.Add(a, uint32(aJ+aL+O&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = eJ
ae:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bl
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = d6
	if base.I32_wrap_i64(bl) == 0 {
		goto af
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ea
	Fn9166(m, b+896, b+144, 263632, b+128, 3595416, 1)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	eb = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ec
	aM = 0
	eK = *(*float64)(unsafe.Add(a, uint32(l1)))
	ed = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ed == 7 {
		goto ag
	}
	B = aM
ah:
	if B == 0 {
		C = aM
		goto ai
	}
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(c+B)+6)))
	C = cm
ai:
	if C == 0 {
		goto p
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+C<<2&28)+uint32(_consts[29])))
	if int32(uint32(P)>>16) != C {
		goto p
	}
	cn = *(*int32)(unsafe.Add(a, uint32(c+B)+12))
	aN = c + cn
	aO = P & 65535
	aP = aO << 3
	ee = int64(*(*uint8)(unsafe.Add(a, uint32(aN+aO+aP&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ee
	eL = *(*float64)(unsafe.Add(a, uint32(aN+aP+P&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = eL
q:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bm
	eh = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = eh
	if base.I32_wrap_i64(bm) == 0 {
		goto aj
	}
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = el
	Fn9166(m, b+896, b+96, 263664, b+80, 3595560, 1)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	em = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(l0))) = en
ak:
	m.G0 = b + 3104
	return
a:
	return
u:
	e = base.I32_trunc_sat_f64_u(eo)
	goto v
h:
	cv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cw
	Fn9162(m, b+896, b+768, 245536, 3594264)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto x
y:
	g = base.I32_trunc_sat_f64_u(eq)
	goto z
i:
	cD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cE
	Fn9162(m, b+896, b+736, 308560, 3594408)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto B
aj:
	Fn10017(m, 42, 96824)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	Fn10017(m, 42, 96824)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	Fn10017(m, 42, 96824)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ac = 0
	es = *(*float64)(unsafe.Add(a, uint32(l1)))
	cL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cL == 7 {
		goto al
	}
	i = ac
am:
	if i == 0 {
		j = ac
		goto an
	}
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = bH
an:
	if j == 0 {
		goto r
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[30])))
	if int32(uint32(F)>>16) != j {
		goto r
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	ad = c + bI
	ae = F & 65535
	af = ae << 3
	cM = int64(*(*uint8)(unsafe.Add(a, uint32(ad+ae+af&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cM
	et = *(*float64)(unsafe.Add(a, uint32(ad+af+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = et
ao:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aU
	cP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cU
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto ak
C:
	if aS == 0 {
		goto c
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cK
	bG = Fn10003(m, b+672)
	a = m.M
	if bG != 0 {
		goto D
	}
	goto c
al:
	i = base.I32_trunc_sat_f64_u(es)
	goto am
r:
	cN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cO
	Fn9162(m, b+896, b+64, 309544, 3594480)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto ao
E:
	k = base.I32_trunc_sat_f64_u(eu)
	goto F
j:
	cX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cY
	Fn9162(m, b+896, b+656, 245536, 3594552)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto H
I:
	n = base.I32_trunc_sat_f64_u(ew)
	goto J
k:
	c1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c2
	Fn9162(m, b+896, b+624, 245536, 3594696)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto L
M:
	p = base.I32_trunc_sat_f64_u(ey)
	goto N
l:
	c5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c6
	Fn9162(m, b+896, b+592, 245536, 3594840)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto P
e:
	dD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dE
	aA = 0
	eE = *(*float64)(unsafe.Add(a, uint32(l1)))
	dF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dF == 7 {
		goto ap
	}
	v = aA
aq:
	if v == 0 {
		w = aA
		goto ar
	}
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = ca
ar:
	if w == 0 {
		goto s
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[31])))
	if int32(uint32(L)>>16) != w {
		goto s
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	aB = c + cb
	aC = L & 65535
	aD = aC << 3
	dG = int64(*(*uint8)(unsafe.Add(a, uint32(aB+aC+aD&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dG
	eF = *(*float64)(unsafe.Add(a, uint32(aB+aD+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = eF
as:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bj
	dJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dO
	Fn9876(m, b+1024, b+272, b+256, b+240, b+224)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto V
d:
	ba = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ba
	bb = 4631811479262199808
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bb
	db = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ba
	Fn9906(m, b+832, b+512, b+496)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if 1 < uint64(bc+-1) {
		goto at
	}
	br = *(*float64)(unsafe.Add(a, uint32(b)+832))
	bs = float64(0)
	if base.F64_gt(br, bs)|base.F64_lt(br, bs) != 1 {
		goto f
	}
	goto b
Q:
	if a9 == 0 {
		goto d
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = da
	bY = Fn10003(m, b+528)
	a = m.M
	if bY != 0 {
		goto b
	}
	goto d
f:
	df = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dg
	as = 0
	eA = *(*float64)(unsafe.Add(a, uint32(l1)))
	dh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dh == 7 {
		goto au
	}
	r = as
av:
	if r == 0 {
		s = as
		goto aw
	}
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = b1
aw:
	if s == 0 {
		goto t
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[32])))
	if int32(uint32(J)>>16) != s {
		goto t
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	at = c + b2
	au = J & 65535
	av = au << 3
	di = int64(*(*uint8)(unsafe.Add(a, uint32(at+au+av&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = di
	eB = *(*float64)(unsafe.Add(a, uint32(at+av+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = eB
ax:
	S = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = S
	bd = 4636455816377925632
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bd
	be = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = S
	dl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	dm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dl
	Fn9870(m, b+800, b+448, b+432, b+416)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if 1 < uint64(bf+-1) {
		goto ay
	}
	bt = *(*float64)(unsafe.Add(a, uint32(b)+800))
	bu = float64(0)
	if base.F64_gt(bt, bu)|base.F64_lt(bt, bu) == 1 {
		goto b
	}
	goto e
at:
	if bc == 0 {
		goto f
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = de
	b0 = Fn10003(m, b+480)
	a = m.M
	if b0 != 0 {
		goto b
	}
	goto f
au:
	r = base.I32_trunc_sat_f64_u(eA)
	goto av
t:
	dj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dk
	Fn9162(m, b+896, b+464, 267832, 3594984)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto ax
ay:
	if bf == 0 {
		goto e
	}
	dn = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = do
	b5 = Fn10003(m, b+400)
	a = m.M
	if b5 == 0 {
		goto e
	}
	goto b
R:
	t = base.I32_trunc_sat_f64_u(eC)
	goto S
m:
	dt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = du
	Fn9162(m, b+896, b+384, 309568, 3595056)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto U
ap:
	v = base.I32_trunc_sat_f64_u(eE)
	goto aq
s:
	dH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dI
	Fn9162(m, b+896, b+288, 309544, 3595128)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto as
W:
	x = base.I32_trunc_sat_f64_u(eG)
	goto X
n:
	dT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dU
	Fn9162(m, b+896, b+208, 245536, 3595200)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto Z
ab:
	z = base.I32_trunc_sat_f64_u(eI)
	goto ac
o:
	d4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d5
	Fn9162(m, b+896, b+160, 245536, 3595344)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto ae
ag:
	B = base.I32_trunc_sat_f64_u(eK)
	goto ah
p:
	ef = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eg
	Fn9162(m, b+896, b+112, 245536, 3595488)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto q
	goto q
}
func Fn1210(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var aE, a, aF, aG, g, n, aH, aI, e, d, aJ, aK, w, x, aL, aM int32
	var aN, aO, aP, aQ, aR, aS, aT, aU, o, aV, aW, aX, y, aY, z, A int32
	var B, aZ, C, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var D, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, h int32
	var br, E, bs int32
	var c, bt, bu, F, G, bv, bw, H, I, J, f, K, bx, by, bz, bA int64
	var bB, bC, bD, i, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, L, bO int64
	var bP, p, bQ, bR, bS, bT, bU, N, O, bV, bW, bX, q, P, Q, R int64
	var S, bY, bZ, b0, b1, j, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb int64
	var T, cc, cd, U, V, r, s, ce, cf, cg, ch, ci, cj, W, X, Y int64
	var Z, ck, cl, cm, cn, aa, co, cp, cq, cr, cs, ct, cu, cv, cw, ab int64
	var k, cx, cy, cz, cA, cB, cC, cD, cE, ac, ad, ae, af, ag, ah, cF int64
	var cG, ai, aj, cH, cI, cJ, cK, cL, cM, cN, cO, ak, cP, cQ, al, am int64
	var t, u, an, ao, cR, cS, cT, cU, ap, aq, ar, as, cV, cW, cX, cY int64
	var cZ, c0, at, au, c1, c2, c3, c4, c5, c6, av, aw, c7, c8, c9, da int64
	var db, dc, dd, de, df, dg, dh, di, dj, dk, l, dl, dm, dn, do, dp int64
	var ax, dq, dr, ds, dt, du, dv int64
	var dw, dx, dy, v, dz, dA, dB, dC, ay, az, dD, dE, aA, dF, aB, aC float64
	var dG, dH, dI, aD float64
	aE = m.G0
	a = aE - 3712
	m.G0 = a
	if 33030144 <= uint32(a+1664) {
		goto g
	}
	aF = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(aF-(a+1664)) < 131073 {
		goto g
	}
	Fn8678(m, a+1664)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
g:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = c
	g = Fn10114(m, l1, 2)
	b = m.M
	bt = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = bu
	n = 0
	aH = Fn10129(m, a+1120, n, n)
	b = m.M
	if aH == n {
		goto q
	}
	aI = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if aI == 0 {
		goto r
	}
	F = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = F
	G = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = F
	bv = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = bw
	Fn10004(m, l0, a+1104, a+1088)
	b = m.M
b:
	m.G0 = a + 3712
	return
a:
	return
q:
	H = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = H
	I = 2
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = I
	e = *(*int32)(unsafe.Add(b, _consts[1]))
	d = e + g
	aJ = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = I
	Fn1209(m, a+1648, aJ, a+1072)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	dw = *(*float64)(unsafe.Add(b, uint32(a)+1648))
	*(*float64)(unsafe.Add(b, uint32(d)+24)) = dw
	J = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*uint8)(unsafe.Add(b, uint32(d)+32)) = uint8(J)
	if uint32(base.I32_wrap_i64(J)) < 3 {
		goto s
	}
	Fn10056(m, g)
	b = m.M
s:
	w = *(*int32)(unsafe.Add(b, uint32(d)))
	x = e + w
	dx = *(*float64)(unsafe.Add(b, uint32(x)+168))
	*(*float64)(unsafe.Add(b, uint32(a)+1600)) = dx
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = 195
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = 37
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = f
	*(*float64)(unsafe.Add(b, uint32(a)+1616)) = base.F64_convert_i32_u(w)
	K = int64(*(*uint8)(unsafe.Add(b, uint32(x)+176)))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = K
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = bz
	Fn9870(m, a+1584, a+1056, a+1040, a+1024)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = bB
	Fn9115(m, a+1568, a+1008)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = bD
	Fn10116(m, a+992)
	b = m.M
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = i
	bE = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = bF
	aN = Fn9956(m, a+976, a+960, 0)
	b = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != 0 {
		goto t
	}
	aP = *(*int32)(unsafe.Add(b, _consts[33]))
u:
	bG = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = bH
	Fn9957(m, a+1552, a+944)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = bJ
	aR = Fn9958(m, a+928)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 0 {
		goto v
	}
	bK = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = bL
	Fn9477(m, a+1280, a+912)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = bN
v:
	L = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	if L == 0 {
		goto h
	}
	if L != 7 {
		goto w
	}
	dy = *(*float64)(unsafe.Add(b, uint32(a)+1552))
	if base.I32_trunc_sat_f64_u(dy) == 0 {
		goto h
	}
w:
	bO = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = bP
	Fn10157(m, a+1280, a+896, 97528, 4485840)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	v = *(*float64)(unsafe.Add(b, uint32(a)+1280))
	p = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	o = base.I32_wrap_i64(p)
	*(*uint8)(unsafe.Add(b, uint32(d)+16)) = uint8(o)
	*(*float64)(unsafe.Add(b, uint32(d)+8)) = v
	if uint32(o) < 3 {
		goto x
	}
	Fn10056(m, g)
	b = m.M
x:
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = bR
	Fn10157(m, a+1536, a+880, 3152, 4485912)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1520)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = p
	bS = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = bU
	N = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	dz = *(*float64)(unsafe.Add(b, uint32(a)+1536))
	Fn8774(m, a+1280, a+864, a+848)
	b = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	dA = *(*float64)(unsafe.Add(b, uint32(a)+1280))
	if base.F64_eq(dA, float64(0)) != 0 {
		goto y
	}
	aX = *(*int32)(unsafe.Add(b, uint32(d)))
	y = e + aX
	dB = *(*float64)(unsafe.Add(b, uint32(y)+184))
	*(*float64)(unsafe.Add(b, uint32(a)+1504)) = dB
	O = int64(*(*uint8)(unsafe.Add(b, uint32(y)+192)))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = O
	bV = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = bW
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = O
	bX = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = bX
	Fn9888(m, a+1488, a+768, a+752)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	if q == 0 {
		goto i
	}
	dC = *(*float64)(unsafe.Add(b, uint32(a)+1488))
	z = base.I32_trunc_sat_f64_u(dC)
	if q != 7 {
		goto z
	}
	if z == 0 {
		goto i
	}
z:
	A = Fn10114(m, g, 1)
	b = m.M
	B = e + A
	*(*uint8)(unsafe.Add(b, uint32(B)+16)) = uint8(o)
	*(*float64)(unsafe.Add(b, uint32(B)+8)) = v
	aZ = Fn10113(m, aP+4902, A)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+1472)) = base.F64_convert_i32_u(aZ)
	C = base.I32_wrap_i64(q)
	if C == 81 {
		goto A
	}
	if C != 72 {
		goto B
	}
	a0 = *(*int32)(unsafe.Add(b, uint32(e+z)+12))
	if a0 == 0 {
		goto C
	}
	P = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = P
	Fn10157(m, a+1408, a+592, 97256, 4485984)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = R
	bY = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = b1
	Fn9870(m, a+1440, a+576, a+560, a+544)
	b = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
D:
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = b9
j:
	D = *(*int32)(unsafe.Add(b, uint32(a)+1464))
	if D == 81 {
		goto E
	}
	if D != 72 {
		goto F
	}
	dF = *(*float64)(unsafe.Add(b, uint32(a)+1456))
	bd = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(dF))+12))
	if bd == 0 {
		goto G
	}
	ac = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = ac
	Fn10157(m, a+1392, a+288, 97264, 4486128)
	b = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ae = 4681420894151639040
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = ae
	af = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = ag
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = cG
	Fn9870(m, a+1424, a+272, a+256, a+240)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
H:
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = cM
k:
	av = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	aw = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	if aw&4294967167 != 67 {
		goto I
	}
	if av&4294967167 != 67 {
		goto c
	}
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = da
	Fn10122(m, a+1280, a+96, a+80)
	b = m.M
	db = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = dc
l:
	dj = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = dk
J:
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = l
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = dm
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = l
	bo = Fn9956(m, a+64, a+48, 0)
	b = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo == 0 {
		goto u
	}
t:
	dn = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	if dn != 0 {
		goto K
	}
	dI = *(*float64)(unsafe.Add(b, uint32(a)+1568))
	if base.I32_trunc_sat_f64_u(dI) == 0 {
		goto L
	}
K:
	Fn10117(m)
	b = m.M
	do = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = dp
	Fn9116(m, a+1280, a+32)
	b = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
L:
	aD = *(*float64)(unsafe.Add(b, uint32(a)+1632))
	ax = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	if ax&-129 != 67 {
		goto M
	}
	h = -32
N:
	br = *(*int32)(unsafe.Add(b, uint32(h)+uint32(_consts[34])))
	if br != base.I32_trunc_sat_f64_u(aD) {
		goto O
	}
	*(*int32)(unsafe.Add(b, uint32(h)+uint32(_consts[35]))) = 0
O:
	E = h + 4
	if E != 0 {
		h = E
		goto N
	}
M:
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = ax
	*(*float64)(unsafe.Add(b, uint32(a)+1616)) = aD
	bs = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if bs == 0 {
		goto P
	}
	dq = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = dt
	Fn10004(m, l0, a+16, a)
	b = m.M
	goto b
r:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	goto b
m:
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = cE
	goto j
d:
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = k
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = cA
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = k
	Fn9106(m, a+1280, a+640, a+624, a+608)
	b = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = cC
	goto m
i:
	Fn10017(m, 42, 97192)
	b = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn10017(m, 42, 96968)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aa = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	if aa&4294967167 != 67 {
		goto Q
	}
	if N&4294967167 != 67 {
		goto e
	}
	co = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = cr
	Fn10122(m, a+1280, a+800, a+784)
	b = m.M
R:
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	dE = *(*float64)(unsafe.Add(b, uint32(a)+1280))
	ab = cw
	aA = dE
S:
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = ab
	*(*float64)(unsafe.Add(b, uint32(a)+1632)) = aA
	goto J
B:
	W = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = W
	Fn10157(m, a+1376, a+480, 97256, 6255096)
	b = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = Y
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = cn
	Fn9870(m, a+1456, a+464, a+448, a+432)
	b = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto j
A:
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = cb
	Fn8778(m, a+1248, a+736)
	b = m.M
	T = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	if 1 < uint64(T+-1) {
		goto T
	}
	ay = *(*float64)(unsafe.Add(b, uint32(a)+1248))
	az = float64(0)
	if base.F64_gt(ay, az)|base.F64_lt(ay, az) == 1 {
		goto n
	}
	goto d
C:
	j = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = j
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = b5
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = j
	Fn8733(m, a+1280, a+528, a+512, a+496)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = b7
	goto D
n:
	U = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = U
	Fn10157(m, a+1280, a+704, 97256, 4486056)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = r
	ce = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = ch
	Fn9870(m, a+1280, a+688, a+672, a+656)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = cj
	goto m
T:
	if T == 0 {
		goto d
	}
	cc = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = cd
	a4 = Fn10003(m, a+720)
	b = m.M
	if a4 == 0 {
		goto d
	}
	goto n
e:
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = cv
	Fn9559(m, a+1280, a+832, a+816)
	b = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto R
Q:
	if aa != 1 {
		goto e
	}
	if N != 1 {
		goto e
	}
	dD = *(*float64)(unsafe.Add(b, uint32(a)+1632))
	ab = 1
	aA = base.F64_add(dD, dz)
	goto S
o:
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = c6
	goto k
f:
	at = 4681420894151639040
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = at
	au = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = au
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = c2
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = au
	Fn9179(m, a+1280, a+320, a+304)
	b = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = c4
	goto o
F:
	ap = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = ap
	Fn10157(m, a+1360, a+192, 97264, 6255168)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	ar = 4681420894151639040
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = ar
	as = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = as
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = cY
	Fn9870(m, a+1280, a+176, a+160, a+144)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = c0
	goto k
E:
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = cO
	Fn8778(m, a+1184, a+416)
	b = m.M
	ak = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	if 1 < uint64(ak+-1) {
		goto U
	}
	aB = *(*float64)(unsafe.Add(b, uint32(a)+1184))
	aC = float64(0)
	if base.F64_gt(aB, aC)|base.F64_lt(aB, aC) == 1 {
		goto p
	}
	goto f
G:
	ai = 4681420894151639040
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = ai
	aj = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = aj
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = cI
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aj
	Fn9192(m, a+1280, a+224, a+208)
	b = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = cK
	goto H
p:
	al = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = al
	Fn10157(m, a+1280, a+384, 97264, 4486200)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = t
	an = 4681420894151639040
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = an
	ao = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = t
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = cS
	Fn9870(m, a+1280, a+368, a+352, a+336)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = cU
	goto o
U:
	if ak == 0 {
		goto f
	}
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = cQ
	bh = Fn10003(m, a+400)
	b = m.M
	if bh == 0 {
		goto f
	}
	goto p
c:
	dd = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = dd
	de = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = de
	df = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = dg
	Fn9559(m, a+1280, a+128, a+112)
	b = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = dh
	di = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = di
	goto l
I:
	if aw != 1 {
		goto c
	}
	if av != 1 {
		goto c
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = 1
	dG = *(*float64)(unsafe.Add(b, uint32(a)+1632))
	dH = *(*float64)(unsafe.Add(b, uint32(a)+1440))
	*(*float64)(unsafe.Add(b, uint32(a)+1424)) = base.F64_add(dG, dH)
	goto l
P:
	du = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = du
	dv = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(l0))) = dv
	goto b
}
func Fn1796(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) {
	a := m.M
	var a9, b, ba, bb, f, t, bc, bd, be, bf, bg, l, u, bh, e, K int32
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, L, w, bv int32
	var bw, bx, N, x, y, z, O, P, d, Q, by, bz, R, bA, A, bB int32
	var bC, bD, S, T, bE, bF, g, n, U, h, bG, bH, bI, V, bJ, bK int32
	var bL, bM, bN, bO, bP, bQ, W, bR, bS int32
	var c, bT, bU, bV, bW, bX, bY, bZ, X, b0, b1, Y, Z, b2, b3, aa int64
	var b4, B, C, b5, b6, b7, b8, ab, b9, ca, cb, cc, cd, ce, cf, cg int64
	var ac, ad, ae, af, ch, D, ag, ah, ai, aj, ci, E, ak, al, am, an int64
	var cj, F, ao, ap, aq, ar, ck, G, as, at, cl, cm, au, cn, co, av int64
	var cp, cq, cr, cs, ct, cu, aw, cv, cw, ax, ay, cx, cy, az, aA, cz int64
	var cA, cB, cC, aB, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO int64
	var cP, aC, cQ, aD, aE, cR, cS, cT, cU, H, i, cV, cW, j, aF, aG int64
	var cX, cY, aH, aI, cZ, aJ, c0, c1, c2, aK, v, k, c3, c4, c5, c6 int64
	var c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, aL, aM int64
	var dl, aN, dm, dn, do, dp, dq, aO, dr, ds, aP, aQ, I, J, dt, du int64
	var dv, dw, dx, dy, aR, dz, dA, dB, dC, dD, aS, dE, dF, dG, dH, dI int64
	var dJ, aT, aU, dK, dL int64
	var dM, aV, aW, dN, dO, aX, aY, o, p, q, r, aZ, a0, dP, a1, a2 float64
	var dQ, dR, dS, a3, a4, s, a5, a6, a7, a8, dT float64
	a9 = m.G0
	b = a9 - 3248
	m.G0 = b
	if 33030144 <= uint32(b+1200) {
		goto u
	}
	ba = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ba-(b+1200)) < 131073 {
		goto u
	}
	Fn8678(m, b+1200)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
u:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = c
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
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	t = f + l1
	dM = *(*float64)(unsafe.Add(a, uint32(t)+8))
	bT = int64(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bT
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = dM
	bU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bV
	Fn10157(m, b+1136, b+832, 97528, 4185888)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bZ
	Fn9878(m, b+1184, b+816, b+800)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	if 1 < uint64(X+-1) {
		goto H
	}
	aV = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	aW = float64(0)
	if base.F64_gt(aV, aW)|base.F64_lt(aV, aW) != 1 {
		goto e
	}
I:
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_convert_i32_u(l1)
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(t)+32)))
	dN = *(*float64)(unsafe.Add(a, uint32(t)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aa
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = b4
	Fn10157(m, b+1008, b+768, 6328, 4185960)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = B
	l = b + 992
	u = b + 752
	bh = m.G0
	e = bh - 48
	m.G0 = e
	K = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if K == 6 {
		goto J
	}
	if K != 33 {
		goto K
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = b6
	Fn8721(m, e+32, e+16)
	a = m.M
	b7 = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = b8
	Fn8779(m, l, e)
	a = m.M
v:
	m.G0 = e + 48
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	if 1 < uint64(ab+-1) {
		goto L
	}
	aX = *(*float64)(unsafe.Add(a, uint32(b)+992))
	aY = float64(0)
	if base.F64_gt(aX, aY)|base.F64_lt(aX, aY) == 1 {
		goto w
	}
x:
	Fn10017(m, 42, 243456)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	m.G0 = b + 3248
	return
e:
	bf = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bf == 0 {
		goto M
	}
	Y = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = Y
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b3
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto b
H:
	if X == 0 {
		goto e
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = b1
	be = Fn10003(m, b+784)
	a = m.M
	if be != 0 {
		goto I
	}
	goto e
M:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
J:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	bi = *(*int32)(unsafe.Add(a, _consts[1]))
	dO = *(*float64)(unsafe.Add(a, uint32(u)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi+base.I32_trunc_sat_f64_u(dO))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+uint32(_consts[36]))))
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_convert_i32_u(int32(uint32(bk)>>4) & 1)
	goto v
K:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	goto v
w:
	Fn9120(m, b+1088, 4)
	a = m.M
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cc
	Fn10157(m, b+1072, b+720, 376, 4186032)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cg
	Fn9306(m, b+1008, b+704, b+688)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	o = *(*float64)(unsafe.Add(a, uint32(l6)))
	ac = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	ad = ac + -1
	if 3 < uint64(ad) {
		goto f
	}
	switch base.I32_wrap_i64(ad) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto N
	}
	ae = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(ae) {
		goto O
	}
	af = ae
P:
	D = af
y:
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = D
	p = *(*float64)(unsafe.Add(a, uint32(l5)))
	ag = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	ah = ag + -1
	if 3 < uint64(ah) {
		goto g
	}
	switch base.I32_wrap_i64(ah) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto Q
	}
	ai = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(ai) {
		goto R
	}
	aj = ai
S:
	E = aj
z:
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = E
	q = *(*float64)(unsafe.Add(a, uint32(l7)))
	ak = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	al = ak + -1
	if 3 < uint64(al) {
		goto h
	}
	switch base.I32_wrap_i64(al) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto T
	}
	am = base.I64_reinterpret_f64(q)
	if 18444492273895866367 < uint64(am) {
		goto U
	}
	an = am
V:
	F = an
A:
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = F
	r = *(*float64)(unsafe.Add(a, uint32(l8)))
	ao = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	ap = ao + -1
	if 3 < uint64(ap) {
		goto i
	}
	switch base.I32_wrap_i64(ap) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto W
	}
	aq = base.I64_reinterpret_f64(r)
	if 18444492273895866367 < uint64(aq) {
		goto X
	}
	ar = aq
Y:
	G = ar
B:
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = G
	as = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = at
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = at
	Fn9895(m, b+1120, b+672, b+656, b+640, 4, b+960)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	if 1 < uint64(au+-1) {
		goto Z
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(l10)))
	a0 = float64(0)
	if base.F64_gt(aZ, a0)|base.F64_lt(aZ, a0) == 1 {
		goto C
	}
D:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aC
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cQ
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aD
	aE = aC & 4294967295
	if aE == 72 {
		goto aa
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cS
	Fn9115(m, b+1152, b+400)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cU
	Fn10116(m, b+384)
	a = m.M
aa:
	dQ = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	N = base.I32_trunc_sat_f64_u(dQ)
	x = f + N
	dR = *(*float64)(unsafe.Add(a, uint32(l9)))
	y = base.I32_trunc_sat_f64_u(dR)
	z = f + y
	H = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	O = 0
	P = base.I32_wrap_i64(H)
	d = O
c:
	if aE != 72 {
		goto ab
	}
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if Q <= d {
		goto j
	}
	if uint32(Q) <= uint32(d) {
		goto k
	}
	by = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if uint32(by) <= uint32(d) {
		goto k
	}
	bz = *(*int32)(unsafe.Add(a, uint32(x)+4))
	i = *(*int64)(unsafe.Add(a, uint32(f+bz+d<<3)))
	if i == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(i) {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = i
l:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aI
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cZ
	if base.I32_wrap_i64(aI) != 0 {
		goto ad
	}
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(N)
	aJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aJ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c0
	Fn9424(m, b+1008, b+336, d)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c2
ad:
	g = d + 1
	n = b + 1088
m:
	aK = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aK
	v = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = v
	if (base.B2i32(H == 0)|base.B2i32(H == 7)&base.B2i32(y == O))&1 != 0 {
		goto n
	}
	if P != 72 {
		goto ae
	}
	if v != 1 {
		goto o
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	if base.F64_gt(s, float64(-1)) == 0 {
		goto E
	}
	if base.F64_lt(s, float64(4.294967296e+09)) == 0 {
		goto E
	}
	h = base.I32_trunc_sat_f64_u(s)
af:
	if 2147483646 < uint32(h) {
		goto F
	}
	if base.F64_ne(s, base.F64_convert_i32_u(h)) != 0 {
		goto F
	}
	bG = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(bG) <= uint32(h) {
		goto p
	}
	bH = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if uint32(bH) <= uint32(h) {
		goto p
	}
	bI = *(*int32)(unsafe.Add(a, uint32(z)+4))
	k = *(*int64)(unsafe.Add(a, uint32(f+bI+h<<3)))
	if k == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(k) {
		goto ag
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = k
q:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aM
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dl
	if base.I32_wrap_i64(aM) != 0 {
		goto ah
	}
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(y)
	aN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aN
	dm = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dm
	Fn9424(m, b+1008, b+224, h)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = do
ah:
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dq
r:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if 1 < uint64(aO+-1) {
		goto ai
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	a6 = float64(0)
	if base.F64_gt(a5, a6)|base.F64_lt(a5, a6) == 1 {
		d = g
		goto c
	}
n:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aP
	Fn10157(m, b+1008, b+192, 463512, 4186248)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = J
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = I
	dv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dy
	Fn9876(m, b+864, b+176, b+160, b+144, b+128)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if 1 < uint64(aR+-1) {
		goto aj
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+864))
	a8 = float64(0)
	if base.F64_gt(a7, a8)|base.F64_lt(a7, a8) != 1 {
		d = g
		goto c
	}
ak:
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = 4607182418800017408
	W = 1
al:
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	if dB != 0 {
		goto am
	}
	dT = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	if base.I32_trunc_sat_f64_u(dT) == 0 {
		goto an
	}
am:
	Fn10117(m)
	a = m.M
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dD
	Fn9116(m, b+1008, b+96)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
an:
	aS = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if W == 0 {
		goto ao
	}
	if aS == 0 {
		goto ap
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dH
	Fn10004(m, l0, b+48, b+32)
	a = m.M
	goto b
L:
	if ab == 0 {
		goto x
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ca
	bl = Fn10003(m, b+736)
	a = m.M
	if bl == 0 {
		goto x
	}
	goto w
f:
	D = ac<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto y
N:
	if base.F64_ge(o, float64(0)) == 0 {
		goto aq
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto f
	}
aq:
	ch = Fn9997(m, o)
	a = m.M
	D = ch
	goto y
O:
	af = 9221120237041090560
	goto P
g:
	E = ag<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto z
Q:
	if base.F64_ge(p, float64(0)) == 0 {
		goto ar
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto g
	}
ar:
	ci = Fn9997(m, p)
	a = m.M
	E = ci
	goto z
R:
	aj = 9221120237041090560
	goto S
h:
	F = ak<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(q)) | -2251799813685248
	goto A
T:
	if base.F64_ge(q, float64(0)) == 0 {
		goto as
	}
	if base.F64_lt(q, float64(4.294967296e+09)) != 0 {
		goto h
	}
as:
	cj = Fn9997(m, q)
	a = m.M
	F = cj
	goto A
U:
	an = 9221120237041090560
	goto V
i:
	G = ao<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(r)) | -2251799813685248
	goto B
W:
	if base.F64_ge(r, float64(0)) == 0 {
		goto at
	}
	if base.F64_lt(r, float64(4.294967296e+09)) != 0 {
		goto i
	}
at:
	ck = Fn9997(m, r)
	a = m.M
	G = ck
	goto B
X:
	ar = 9221120237041090560
	goto Y
C:
	av = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	if av == 0 {
		goto d
	}
	if av != 7 {
		goto au
	}
	dP = *(*float64)(unsafe.Add(a, uint32(l9)))
	if base.I32_trunc_sat_f64_u(dP) == 0 {
		goto d
	}
au:
	cp = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cq
	Fn10157(m, b+1168, b+608, 453312, 4186104)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cu
	Fn9878(m, b+944, b+592, b+576)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if 1 < uint64(aw+-1) {
		goto av
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+944))
	a2 = float64(0)
	if base.F64_gt(a1, a2)|base.F64_lt(a1, a2) == 1 {
		goto G
	}
d:
	az = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = az
	Fn10157(m, b+1152, b+512, 465112, 4186176)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cA
	L = 0
	w = Fn10106(m, L, 2)
	a = m.M
	cB = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cC
	Fn10109(m, w, L, b+496)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+w))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(w)
	aB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aB
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cH
	Fn9870(m, b+1008, b+480, b+464, b+448)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cJ
	bw = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bw == 0 {
		goto aw
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cN
	Fn10004(m, l0, b+432, b+416)
	a = m.M
	goto b
Z:
	if au == 0 {
		goto D
	}
	cn = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l10)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = co
	bp = Fn10003(m, b+624)
	a = m.M
	if bp == 0 {
		goto D
	}
	goto C
G:
	bt = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bt == 0 {
		goto ax
	}
	ax = 2
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ax
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ax
	cx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cy
	Fn10004(m, l0, b+544, b+528)
	a = m.M
	goto b
av:
	if aw == 0 {
		goto d
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cw
	bs = Fn10003(m, b+560)
	a = m.M
	if bs == 0 {
		goto d
	}
	goto G
ax:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
aw:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cP
	goto b
j:
	W = 0
	goto al
k:
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aH
	goto l
ab:
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cW
	Fn9207(m, b+1040, b+368)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	dS = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	A = f + base.I32_trunc_sat_f64_u(dS)
	bB = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(bB) < 3 {
		goto s
	}
	bC = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if uint32(bC) <= 2 {
		goto s
	}
	bD = *(*int32)(unsafe.Add(a, uint32(A)+4))
	j = *(*int64)(unsafe.Add(a, uint32(f+bD)+16))
	if j == 0 {
		goto s
	}
	if 18444492273895866367 < uint64(j) {
		goto ay
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = j
t:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if 1 < uint64(aG+-1) {
		goto az
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+896))
	a4 = float64(0)
	if base.F64_gt(a3, a4)|base.F64_lt(a3, a4) == 1 {
		goto j
	}
	g = d
	n = b + 1040
	goto m
ac:
	if i&4398046511104 != 0 {
		R = b + 1008
		*(*int64)(unsafe.Add(a, uint32(R)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(R))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto l
s:
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aF
	goto t
ay:
	if j&4398046511104 != 0 {
		S = b + 896
		*(*int64)(unsafe.Add(a, uint32(S)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(S))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto t
az:
	T = b + 1040
	if aG == 0 {
		g = d
		n = T
		goto m
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cY
	bE = Fn10003(m, b+352)
	a = m.M
	if bE != 0 {
		goto j
	}
	g = d
	n = T
	goto m
p:
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aL
	goto q
o:
	df = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = di
	Fn9878(m, b+1008, b+288, b+272)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dk
	goto r
ae:
	if P&-129 != 67 {
		goto o
	}
	if v != 1 {
		goto o
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dc
	Fn9060(m, b+1008, b+320, b+304)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = de
	goto r
E:
	if base.F64_gt(s, float64(0)) != 0 {
		goto aA
	}
	U = 0
aB:
	h = U
	goto af
aA:
	U = -1
	goto aB
F:
	c3 = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c6
	Fn9878(m, b+1008, b+256, b+240)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c8
	goto r
ag:
	if k&4398046511104 != 0 {
		V = b + 1008
		*(*int64)(unsafe.Add(a, uint32(V)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(V))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto q
ai:
	if aO == 0 {
		goto n
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ds
	bN = Fn10003(m, b+208)
	a = m.M
	if bN != 0 {
		d = g
		goto c
	}
	goto n
aj:
	if aR == 0 {
		d = g
		goto c
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dA
	bQ = Fn10003(m, b+112)
	a = m.M
	if bQ == 0 {
		d = g
		goto c
	}
	goto ak
ao:
	if aS == 0 {
		goto aC
	}
	aT = 2
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aT
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aT
	dK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dL
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto b
ap:
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dJ
	goto b
aC:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
}
func Fn2746(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, p, q, r, s, t, e, u, v, w, x, y int32
	var c, z, A, f, B, C, g, D, E, F, d, G, H, I, J, h int64
	var K, L, N, O, P, i int64
	var j, k, Q, l, n, R float64
	o = m.G0
	b = o - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(p-(b+256)) < 131073 {
		goto d
	}
	Fn8678(m, b+256)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	Fn10157(m, b+240, b+128, 130528, 2933520)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if 1 < uint64(f+-1) {
		goto f
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+240))
	k = float64(0)
	if base.F64_gt(j, k)|base.F64_lt(j, k) == 1 {
		goto e
	}
b:
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	Fn10157(m, b+144, b, 130592, 2933736)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+144))
	P = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	*(*float64)(unsafe.Add(a, uint32(l0))) = R
g:
	m.G0 = b + 2304
	return
a:
	return
c:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	goto g
e:
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	e = t + l1
	Q = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = Q
	g = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	D = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = D
	Fn10157(m, b+208, b+96, 105560, 2933592)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	Fn10157(m, b+192, b+80, 130592, 2933664)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	G = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	Fn9870(m, b+176, b+64, b+48, b+32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if 1 < uint64(h+-1) {
		goto h
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+176))
	n = float64(0)
	if base.F64_gt(l, n)|base.F64_lt(l, n) == 1 {
		goto b
	}
	goto c
f:
	if f == 0 {
		goto b
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	s = Fn10003(m, b+112)
	a = m.M
	if s == 0 {
		goto b
	}
	goto e
h:
	if h == 0 {
		goto c
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	x = Fn10003(m, b+16)
	a = m.M
	if x == 0 {
		goto c
	}
	goto b
	goto b
}
func Fn2863(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aQ, b, aR, aS, A, c, i, aT, B, aU, aV, aW, aX, j, aY, aZ int32
	var C, a0, a1, k, a2, a3, D, a4, a5, l, a6, a7, E, a8, a9, n int32
	var ba, bb, F, bc, bd, o, be, bf, G, bg, bh, p, bi, bj, H, bk int32
	var bl, q, bm, bn, I, bo, bp, r, bq, br, J, bs, bt, s, bu, bv int32
	var K, bw, bx, t, by, bz, L, bA, bB, u, bC, bD, N, bE, bF, v int32
	var bG, bH, O, bI, bJ, w, bK, bL, P, bM, bN, x, bO, bP, Q, bQ int32
	var bR, y, bS, bT, R, bU, bV, S, f, bW, T, bX, bY, U, g, bZ int32
	var V, b0, b1, W, h, b2, X, b3, b4, Y, d, Z, b5, b6, b7, b8 int32
	var b9, ca int32
	var e, aa, cb, cc, cd, ab, ac, ce, cf, cg, ch, ad, ci, z, cj, ck int64
	var cl, cm, cn, co, cp, cq, ae, cr, cs, ct, cu, af, cv, cw, cx, cy int64
	var ag, cz, cA, cB, cC, ah, cD, cE, cF, cG, ai, cH, cI, cJ, cK, aj int64
	var cL, cM, cN, cO, ak, cP, cQ, cR, cS, al, cT, cU, cV, cW, am, cX int64
	var cY, cZ, c0, an, c1, c2, c3, c4, ao, c5, c6, c7, c8, ap, c9, da int64
	var db, dc, aq, dd, de, df, dg, ar, dh, di, dj, dk, as, dl, dm, dn int64
	var do, at, dp, dq, dr, ds, au, dt, du, dv, dw, av, dx, dy, dz, dA int64
	var aw, dB, dC, dD, dE, dF, dG, dH, ax int64
	var dI, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM float64
	var aN, aO, aP, dJ float64
	aQ = m.G0
	b = aQ - 3488
	m.G0 = b
	if 33030144 <= uint32(b+1440) {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aR-(b+1440)) < 131073 {
		goto b
	}
	Fn8678(m, b+1440)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = e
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
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = e
	A = 2
	Fn9120(m, b+1408, A)
	a = m.M
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	dI = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	i = c + base.I32_trunc_sat_f64_u(dI)
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(A)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4607182418800017408
	aT = 1
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(aT)
	B = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	if B != 0 {
		goto c
	}
	aU = Fn10115(m, 504976)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(aU)
	aa = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aa
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cd
	Fn9394(m, b+1424, b+736, 2307336, b+720)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
d:
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ab
	ac = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ac
	ce = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ab
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ch
	Fn9304(m, b+1424, b+704, b+688, b+672)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ad
	ci = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ci
	if base.I32_wrap_i64(ad) == 0 {
		goto e
	}
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = z
	cj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = z
	Fn9166(m, b+1072, b+656, 6328, b+640, 4389216, 1)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = co
	Fn9120(m, b+1072, 2)
	a = m.M
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cq
	ay = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	j = c + base.I32_trunc_sat_f64_u(ay)
	aY = 195
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(aY)
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4692419446403235840
	aZ = 1
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(aZ)
	C = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	if C != 0 {
		goto f
	}
	a0 = Fn10115(m, 505064)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(a0)
	ae = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ae
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ct
	Fn9394(m, b+1072, b+624, 2307408, b+608)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
g:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	Fn9120(m, b+1392, 2)
	a = m.M
	az = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	k = c + base.I32_trunc_sat_f64_u(az)
	a2 = 195
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(a2)
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4692420958231724032
	a3 = 1
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(a3)
	D = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	if D != 0 {
		goto h
	}
	a4 = Fn10115(m, 505152)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(a4)
	af = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = af
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cx
	Fn9394(m, b+1072, b+592, 2307480, b+576)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
i:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	Fn9120(m, b+1376, 2)
	a = m.M
	aA = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	l = c + base.I32_trunc_sat_f64_u(aA)
	a6 = 195
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(a6)
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4692422470060212224
	a7 = 1
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(a7)
	E = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	if E != 0 {
		goto j
	}
	a8 = Fn10115(m, 505224)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(a8)
	ag = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ag
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cB
	Fn9394(m, b+1072, b+560, 2307552, b+544)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
k:
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	Fn9120(m, b+1360, 2)
	a = m.M
	aB = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	n = c + base.I32_trunc_sat_f64_u(aB)
	ba = 195
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(ba)
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = 4692420958231724032
	bb = 1
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(bb)
	F = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[41])))
	if F != 0 {
		goto l
	}
	bc = Fn10115(m, 505248)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(bc)
	ah = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ah
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cF
	Fn9394(m, b+1072, b+528, 2307624, b+512)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
m:
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	Fn9120(m, b+1344, 2)
	a = m.M
	aC = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	o = c + base.I32_trunc_sat_f64_u(aC)
	be = 195
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(be)
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = 4692424119327653888
	bf = 1
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(bf)
	G = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[42])))
	if G != 0 {
		goto n
	}
	bg = Fn10115(m, 505384)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(bg)
	ai = 72
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ai
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cJ
	Fn9394(m, b+1072, b+496, 2307696, b+480)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
o:
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	Fn9120(m, b+1328, 2)
	a = m.M
	aD = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	p = c + base.I32_trunc_sat_f64_u(aD)
	bi = 195
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(bi)
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = 0
	bj = 1
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(bj)
	H = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43])))
	if H != 0 {
		goto p
	}
	bk = Fn10115(m, 505408)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(bk)
	aj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aj
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cN
	Fn9394(m, b+1072, b+464, 2307768, b+448)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
q:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	Fn9120(m, b+1312, 2)
	a = m.M
	aE = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	q = c + base.I32_trunc_sat_f64_u(aE)
	bm = 195
	*(*uint8)(unsafe.Add(a, uint32(q)+16)) = uint8(bm)
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = 4692426868106723328
	bn = 1
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(bn)
	I = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[44])))
	if I != 0 {
		goto r
	}
	bo = Fn10115(m, 505552)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(bo)
	ak = 72
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ak
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cR
	Fn9394(m, b+1072, b+432, 2307840, b+416)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
s:
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	Fn9120(m, b+1296, 2)
	a = m.M
	aF = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	r = c + base.I32_trunc_sat_f64_u(aF)
	bq = 195
	*(*uint8)(unsafe.Add(a, uint32(r)+16)) = uint8(bq)
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = 4692429342007885824
	br = 1
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(br)
	J = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[45])))
	if J != 0 {
		goto t
	}
	bs = Fn10115(m, 505688)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(bs)
	al = 72
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = al
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cV
	Fn9394(m, b+1072, b+400, 2307912, b+384)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
u:
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	Fn9120(m, b+1280, 2)
	a = m.M
	aG = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	s = c + base.I32_trunc_sat_f64_u(aG)
	bu = 195
	*(*uint8)(unsafe.Add(a, uint32(s)+16)) = uint8(bu)
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = 4692431678470094848
	bv = 1
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(bv)
	K = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[46])))
	if K != 0 {
		goto v
	}
	bw = Fn10115(m, 505768)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(bw)
	am = 72
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = am
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cZ
	Fn9394(m, b+1072, b+368, 2307984, b+352)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
w:
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	Fn9120(m, b+1264, 2)
	a = m.M
	aH = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	t = c + base.I32_trunc_sat_f64_u(aH)
	by = 195
	*(*uint8)(unsafe.Add(a, uint32(t)+16)) = uint8(by)
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = 4692433052859629568
	bz = 1
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(bz)
	L = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[47])))
	if L != 0 {
		goto x
	}
	bA = Fn10115(m, 505920)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(bA)
	an = 72
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = an
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c3
	Fn9394(m, b+1072, b+336, 2308056, b+320)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
y:
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	Fn9120(m, b+1248, 2)
	a = m.M
	aI = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	u = c + base.I32_trunc_sat_f64_u(aI)
	bC = 195
	*(*uint8)(unsafe.Add(a, uint32(u)+16)) = uint8(bC)
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = 4692435664199745536
	bD = 1
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(bD)
	N = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[48])))
	if N != 0 {
		goto z
	}
	bE = Fn10115(m, 506104)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(bE)
	ao = 72
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ao
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c7
	Fn9394(m, b+1072, b+304, 2308128, b+288)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
A:
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	Fn9120(m, b+1232, 2)
	a = m.M
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	v = c + base.I32_trunc_sat_f64_u(aJ)
	bG = 195
	*(*uint8)(unsafe.Add(a, uint32(v)+16)) = uint8(bG)
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = 4692420958231724032
	bH = 1
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(bH)
	O = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[49])))
	if O != 0 {
		goto B
	}
	bI = Fn10115(m, 506128)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(bI)
	ap = 72
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ap
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = db
	Fn9394(m, b+1072, b+272, 2308200, b+256)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
C:
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	Fn9120(m, b+1216, 2)
	a = m.M
	aK = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	w = c + base.I32_trunc_sat_f64_u(aK)
	bK = 195
	*(*uint8)(unsafe.Add(a, uint32(w)+16)) = uint8(bK)
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = 4692439237612535808
	bL = 1
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(bL)
	P = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[50])))
	if P != 0 {
		goto D
	}
	bM = Fn10115(m, 506296)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(bM)
	aq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aq
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = df
	Fn9394(m, b+1072, b+240, 2308272, b+224)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
E:
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	Fn9120(m, b+1200, 2)
	a = m.M
	aL = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	x = c + base.I32_trunc_sat_f64_u(aL)
	bO = 195
	*(*uint8)(unsafe.Add(a, uint32(x)+16)) = uint8(bO)
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = 4692442123830558720
	bP = 1
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(bP)
	Q = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[51])))
	if Q != 0 {
		goto F
	}
	bQ = Fn10115(m, 506408)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(bQ)
	ar = 72
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ar
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dj
	Fn9394(m, b+1072, b+208, 2308344, b+192)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
G:
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	Fn9120(m, b+1184, 2)
	a = m.M
	aM = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	y = c + base.I32_trunc_sat_f64_u(aM)
	bS = 195
	*(*uint8)(unsafe.Add(a, uint32(y)+16)) = uint8(bS)
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = 4692420958231724032
	bT = 1
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(bT)
	R = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[52])))
	if R != 0 {
		goto H
	}
	bU = Fn10115(m, 506432)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(bU)
	as = 72
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = as
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dn
	Fn9394(m, b+1072, b+176, 2308416, b+160)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
I:
	do = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	S = 2
	Fn9120(m, b+1168, S)
	a = m.M
	aN = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	f = c + base.I32_trunc_sat_f64_u(aN)
	bW = 49921
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(bW)
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 4692444460292767744
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4618441417868443648
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(S)
	T = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[53])))
	if T != 0 {
		goto J
	}
	bX = Fn10115(m, 506520)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(bX)
	at = 72
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = at
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dr
	Fn9394(m, b+1072, b+144, 2308488, b+128)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
K:
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	U = 2
	Fn9120(m, b+1152, U)
	a = m.M
	aO = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	g = c + base.I32_trunc_sat_f64_u(aO)
	bZ = 49921
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(bZ)
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = 4692446109560209408
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4618441417868443648
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(U)
	V = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54])))
	if V != 0 {
		goto L
	}
	b0 = Fn10115(m, 506624)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(b0)
	au = 72
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = au
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dv
	Fn9394(m, b+1072, b+112, 2308560, b+96)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
M:
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	W = 2
	Fn9120(m, b+1136, W)
	a = m.M
	aP = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	h = c + base.I32_trunc_sat_f64_u(aP)
	b2 = 49921
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(b2)
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = 4692447896266604544
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4618441417868443648
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(W)
	X = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[55])))
	if X != 0 {
		goto N
	}
	b3 = Fn10115(m, 506800)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(b3)
	av = 72
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = av
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dz
	Fn9394(m, b+1072, b+80, 2308632, b+64)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
O:
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	Y = 18
	Fn9120(m, b+1120, Y)
	a = m.M
	dJ = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	d = c + base.I32_trunc_sat_f64_u(dJ)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = az
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(cu)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = ay
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = aA
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(cy)
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = aB
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(cC)
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = aC
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(cG)
	*(*float64)(unsafe.Add(a, uint32(d)+64)) = aD
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(cK)
	*(*float64)(unsafe.Add(a, uint32(d)+72)) = aE
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(cO)
	*(*float64)(unsafe.Add(a, uint32(d)+80)) = aF
	*(*uint8)(unsafe.Add(a, uint32(d)+22)) = uint8(cS)
	*(*float64)(unsafe.Add(a, uint32(d)+96)) = aG
	*(*uint8)(unsafe.Add(a, uint32(d)+23)) = uint8(cW)
	*(*float64)(unsafe.Add(a, uint32(d)+104)) = aH
	*(*uint8)(unsafe.Add(a, uint32(d)+88)) = uint8(c0)
	*(*float64)(unsafe.Add(a, uint32(d)+112)) = aI
	*(*uint8)(unsafe.Add(a, uint32(d)+89)) = uint8(c4)
	*(*float64)(unsafe.Add(a, uint32(d)+120)) = aJ
	*(*uint8)(unsafe.Add(a, uint32(d)+90)) = uint8(c8)
	*(*float64)(unsafe.Add(a, uint32(d)+128)) = aK
	*(*uint8)(unsafe.Add(a, uint32(d)+91)) = uint8(dc)
	*(*float64)(unsafe.Add(a, uint32(d)+136)) = aL
	*(*uint8)(unsafe.Add(a, uint32(d)+92)) = uint8(dg)
	*(*float64)(unsafe.Add(a, uint32(d)+144)) = aM
	*(*uint8)(unsafe.Add(a, uint32(d)+93)) = uint8(dk)
	*(*float64)(unsafe.Add(a, uint32(d)+152)) = aN
	*(*uint8)(unsafe.Add(a, uint32(d)+94)) = uint8(do)
	*(*float64)(unsafe.Add(a, uint32(d)+168)) = aO
	*(*uint8)(unsafe.Add(a, uint32(d)+95)) = uint8(ds)
	*(*float64)(unsafe.Add(a, uint32(d)+176)) = aP
	*(*uint8)(unsafe.Add(a, uint32(d)+160)) = uint8(dw)
	*(*uint8)(unsafe.Add(a, uint32(d)+161)) = uint8(dA)
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(Y)
	Z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[56])))
	if Z != 0 {
		goto P
	}
	b5 = Fn10115(m, 507088)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(b5)
	aw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aw
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dD
	Fn9394(m, b+1072, b+48, 2308704, b+32)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
Q:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+1432))
	if b7 == 0 {
		goto R
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b))) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dH
	Fn9166(m, b+1072, b+16, 6328, b, 4389288, 1)
	a = m.M
	b8 = m.ExcPending
	if b8 == 0 {
		ax = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ax
		*(*int64)(unsafe.Add(a, uint32(l0))) = ax
		m.G0 = b + 3488
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(B)
	goto d
R:
	Fn10017(m, 42, 96824)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 96824)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(C)
	goto g
h:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(D)
	goto i
j:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(E)
	goto k
l:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(F)
	goto m
n:
	*(*uint16)(unsafe.Add(a, uint32(o)+6)) = uint16(G)
	goto o
p:
	*(*uint16)(unsafe.Add(a, uint32(p)+6)) = uint16(H)
	goto q
r:
	*(*uint16)(unsafe.Add(a, uint32(q)+6)) = uint16(I)
	goto s
t:
	*(*uint16)(unsafe.Add(a, uint32(r)+6)) = uint16(J)
	goto u
v:
	*(*uint16)(unsafe.Add(a, uint32(s)+6)) = uint16(K)
	goto w
x:
	*(*uint16)(unsafe.Add(a, uint32(t)+6)) = uint16(L)
	goto y
z:
	*(*uint16)(unsafe.Add(a, uint32(u)+6)) = uint16(N)
	goto A
B:
	*(*uint16)(unsafe.Add(a, uint32(v)+6)) = uint16(O)
	goto C
D:
	*(*uint16)(unsafe.Add(a, uint32(w)+6)) = uint16(P)
	goto E
F:
	*(*uint16)(unsafe.Add(a, uint32(x)+6)) = uint16(Q)
	goto G
H:
	*(*uint16)(unsafe.Add(a, uint32(y)+6)) = uint16(R)
	goto I
J:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(T)
	goto K
L:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(V)
	goto M
N:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(X)
	goto O
P:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(Z)
	goto Q
}
func Fn4103(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var an, b, ao, ap, d, g, e, aq, ar, t, h, as, at, au, av, aw int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, aO, aP, aQ, aR, aS, u, v, aT, aU, aV, i, aW, aX, w, aY int32
	var aZ, x, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, j int32
	var bd, y, be, bf, bg, z, f, A, bh, bi, bj, bk, bl, bm, r, B int32
	var bn, bo, bp, bq int32
	var c, C, D, br, bs, bt, bu, E, bv, bw, bx, F, G, by, bz, bA int64
	var bB, bC, bD, bE, bF, H, bG, bH, bI, I, J, K, L, bJ, bK, bL int64
	var bM, bN, bO, N, bP, bQ, bR, bS, bT, k, bU, l, bV, bW, bX, bY int64
	var bZ, b0, b1, b2, O, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd int64
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, P, co, cp, cq, cr, cs int64
	var Q, ct, cu, cv, cw, R, cx, S, T, cy, cz, n, cA, cB, cC, cD int64
	var cE, cF, cG, cH, s, U, V, W, cI, cJ, cK, cL, cM, o, cN, cO int64
	var cP, cQ, cR, cS, X, cT, cU, Y, Z, aa, cV, cW, cX, cY, cZ, ab int64
	var ac, ad, c0, c1, c2, c3, c4, p, c5, c6, c7, c8, c9, ae, da, db int64
	var dc, dd, de, df, dg, af, dh, di, dj, q, dk, dl, dm, dn, do, dp int64
	var dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF int64
	var dG, dH int64
	var dI, dJ, ag, dK, dL, ah, dM, dN, dO, dP, ai, aj, dQ, dR, dS, dT float64
	var dU, ak, al, dV, dW, dX, am, dY, dZ float64
	an = m.G0
	b = an - 3696
	m.G0 = b
	if 33030144 <= uint32(b+1648) {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ao-(b+1648)) < 131073 {
		goto e
	}
	Fn8678(m, b+1648)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = c
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	g = Fn10114(m, l1, 2)
	a = m.M
	e = d + g
	dI = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = dI
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(C)
	if uint32(base.I32_wrap_i64(C)) < 3 {
		goto k
	}
	Fn10056(m, g)
	a = m.M
k:
	dJ = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = dJ
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(D)
	if uint32(base.I32_wrap_i64(D)) < 3 {
		goto l
	}
	Fn10056(m, g)
	a = m.M
l:
	br = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bs
	Fn10157(m, b+1632, b+1168, 743256, 5630640)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bu
	ar = Fn10129(m, b+1152, 683032, 8)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	h = d + t
	ag = base.F64_convert_i32_u(t)
	if ar == 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = ag
	E = int64(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	dK = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = E
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bv
	Fn10157(m, b+1584, b+1136, 721248, 5630712)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bx
	Fn10157(m, b+1568, b+1120, 721928, 5630784)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = F
	Fn10157(m, b+1536, b+1104, 455464, 5630856)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bF
	Fn9876(m, l0, b+1088, b+1072, b+1056, b+1040)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
f:
	m.G0 = b + 3696
	return
a:
	return
n:
	Fn10017(m, 42, 96824)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn10017(m, 42, 96824)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = ag
	H = int64(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	dL = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = H
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bG
	Fn10157(m, b+1600, b+1024, 721248, 5630928)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bI
	Fn10157(m, b+1584, b+1008, 721928, 5631000)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = I
	Fn10157(m, b+1552, b+992, 455464, 5631072)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = K
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bO
	Fn9876(m, b+1520, b+976, b+960, b+944, b+928)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+1528))
	if aA != 33 {
		goto p
	}
	aB = *(*int32)(unsafe.Add(a, _consts[57]))
	if aB != 0 {
		ah = float64(87832)
		goto q
	}
	aC = Fn9365(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	ah = base.F64_convert_i32_u(aC)
q:
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = ah
	N = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = N
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = N
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bR
	Fn9164(m, b+1328, b+896, b+880)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
r:
	dM = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	if base.F64_eq(dM, float64(0)) != 0 {
		goto s
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = k
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = bU
	if k == 0 {
		goto g
	}
	if k != 7 {
		goto t
	}
	dN = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	if base.I32_trunc_sat_f64_u(dN) == 0 {
		goto g
	}
t:
	aH = *(*int32)(unsafe.Add(a, _consts[33]))
	aI = Fn10113(m, aH+6365, g)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(aI)
	if base.I32_wrap_i64(k) != 32 {
		goto u
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = l
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bY
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	Fn8768(m, b+1328, b+32, b+16, b)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = b0
v:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cb
	goto f
p:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bT
	aF = *(*int32)(unsafe.Add(a, _consts[58]))
	Fn9034(m, b+1328, b+912, 32, aF)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto r
c:
	dG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dH
	goto f
b:
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	dX = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	Fn9120(m, b+1408, 2)
	a = m.M
	am = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	j = d + base.I32_trunc_sat_f64_u(am)
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(c9)
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = dX
	bd = 1
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(bd)
	y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[59])))
	if y != 0 {
		goto w
	}
	be = Fn10115(m, 757648)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = base.F64_convert_i32_u(be)
	ae = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ae
	da = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dc
	Fn9394(m, b+1328, b+352, 2503680, b+336)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
x:
	dd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	Fn10157(m, b+1392, b+320, 3152, 5632368)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	dY = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	z = 2
	Fn9120(m, b+1376, z)
	a = m.M
	dZ = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	f = d + base.I32_trunc_sat_f64_u(dZ)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(df)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(dg)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = dY
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = am
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(z)
	A = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[60])))
	if A != 0 {
		goto y
	}
	bh = Fn10115(m, 757672)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_u(bh)
	af = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = af
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dj
	Fn9394(m, b+1328, b+304, 2503752, b+288)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
z:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = q
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = q
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dp
	Fn9876(m, b+1360, b+272, b+256, b+240, b+224)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dv
	Fn9870(m, b+1344, b+208, b+192, b+176)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+1608))
	if bl == 0 {
		goto o
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dz
	Fn9166(m, b+1328, b+160, 3152, b+144, 5632440, 1)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	dA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = dB
	r = 0
	B = Fn10106(m, r, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+B))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = base.F64_convert_i32_u(B)
	bn = *(*int32)(unsafe.Add(a, uint32(b)+1608))
	if bn == r {
		goto n
	}
	dC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dF
	Fn9166(m, b+1568, b+128, 710344, b+112, 5632512, 1)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto c
d:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = p
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = p
	Fn9106(m, b+1328, b+576, b+560, b+544)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto b
h:
	Fn10017(m, 42, 97192)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn10017(m, 42, 96824)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn10017(m, 42, 97192)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	cc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cf
	Fn10157(m, b+1616, b+864, 3152, 5631864)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+1640))
	if aN == 0 {
		goto A
	}
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cj
	Fn9166(m, b+1328, b+848, 3152, b+832, 5631936, 1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cn
	Fn10157(m, b+1328, b+816, 710344, 5632008)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = P
	co = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = co
	if base.I32_wrap_i64(P) != 72 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 1
	dP = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	aQ = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(dP))))
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(aQ)
C:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	if 1 < uint64(Q+-1) {
		goto D
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	aj = float64(0)
	if base.F64_gt(ai, aj)|base.F64_lt(ai, aj) == 1 {
		goto i
	}
	goto c
u:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b2
	Fn10157(m, b+1328, b+96, 54560, 6309960)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	dO = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = dO
	O = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = O
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b7
	Fn9870(m, b+1328, b+80, b+64, b+48)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = b9
	goto v
B:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cq
	Fn9872(m, b+1328, b+800)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = cs
	goto C
i:
	cv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 37
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = base.F64_convert_i32_u(u)
	v = d + u
	R = int64(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	dQ = *(*float64)(unsafe.Add(a, uint32(v)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = R
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cx
	Fn10157(m, b+1328, b+768, 721832, 5632080)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = S
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	aV = *(*int32)(unsafe.Add(a, uint32(d+aU)))
	i = d + aV
	cy = int64(*(*uint8)(unsafe.Add(a, uint32(i)+1600)))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = cy
	dR = *(*float64)(unsafe.Add(a, uint32(i)+1592))
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = dR
	dS = *(*float64)(unsafe.Add(a, uint32(i)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = dS
	cz = int64(*(*uint8)(unsafe.Add(a, uint32(i)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = cz
	Fn9120(m, b+1472, 2)
	a = m.M
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = n
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cF
	Fn9876(m, b+1456, b+752, b+736, b+720, b+704)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cH
	Fn10157(m, b+1440, b+688, 710344, 5632152)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	if s == 0 {
		goto h
	}
	dT = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	w = base.I32_trunc_sat_f64_u(dT)
	if s != 7 {
		goto E
	}
	if w == 0 {
		goto h
	}
E:
	aY = *(*int32)(unsafe.Add(a, _consts[33]))
	aZ = Fn10113(m, aY+6367, g)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = base.F64_convert_i32_u(aZ)
	x = base.I32_wrap_i64(s)
	if x == 81 {
		goto F
	}
	if x != 72 {
		goto G
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d+w)+12))
	if a0 == 0 {
		goto H
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = U
	Fn10157(m, b+1328, b+528, 97256, 5632224)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	dU = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = dU
	W = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = W
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cM
	Fn9870(m, b+1328, b+512, b+496, b+480)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto b
D:
	if Q == 0 {
		goto c
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cu
	aS = Fn10003(m, b+784)
	a = m.M
	if aS == 0 {
		goto c
	}
	goto i
G:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ab
	Fn10157(m, b+1328, b+416, 97256, 6310032)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	dW = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = dW
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ad
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c4
	Fn9870(m, b+1328, b+400, b+384, b+368)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
F:
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cS
	Fn8778(m, b+1248, b+672)
	a = m.M
	X = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	if 1 < uint64(X+-1) {
		goto I
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	al = float64(0)
	if base.F64_gt(ak, al)|base.F64_lt(ak, al) == 1 {
		goto j
	}
	goto d
H:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = o
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = o
	Fn8733(m, b+1328, b+464, b+448, b+432)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto b
j:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = Y
	Fn10157(m, b+1328, b+640, 97256, 5632296)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	dV = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = dV
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aa
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cZ
	Fn9870(m, b+1328, b+624, b+608, b+592)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto b
I:
	if X == 0 {
		goto d
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cU
	a4 = Fn10003(m, b+656)
	a = m.M
	if a4 == 0 {
		goto d
	}
	goto j
w:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(y)
	goto x
y:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(A)
	goto z
}
func Fn4226(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var a3, b, a4, a5, a6, a7, K, o, p, a8, q, x, a9, L, N, O int32
	var ba, bb, bc, bd, be, bf, P, bg, y, bh, f, Q, z, A, B, R int32
	var e, S, bi, bj, T, bk, bl, bm, bn, U, bo, bp, bq, r, br, s int32
	var C, bs, V, W, X, bt, bu, bv, bw, bx, Y, by, D, bz, g, Z int32
	var E, F, G, aa, d, ab, bA, bB, ac, bC, bD, bE, bF, ad, ae, bG int32
	var bH, bI, n, h, bJ, bK, t, H, bL, af, ag, ah, bM, bN, bO, bP int32
	var ai, u, v, bQ, w, I, bR, aj, ak, al, bS, bT, bU, bV, bW, bX int32
	var bY, bZ, b0, b1, b2, b3, b4 int32
	var c, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj int64
	var ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, am, an, cv, ao, cw int64
	var cx, cy, cz, cA, i, cB, cC, cD, cE, j, ap, aq, cF, cG, cH, cI int64
	var cJ, ar, as, cK, at, cL, au, av, cM, cN, cO, cP, cQ, aw, ax, cR int64
	var cS, cT, cU, cV, cW, ay, az, cX, cY, aA, aB, cZ, aC, c0, c1, c2 int64
	var c3, c4, k, c5, c6, l, aD, aE, c7, c8, c9, da, db, aF, aG, dc int64
	var aH, dd, J, de, df, dg, dh, di, dj, dk, dl, aI, aJ, dm, dn, do int64
	var dp, dq, dr, aK, aL, ds, dt, du, dv, dw, dx, dy, dz, aM, aN, dA int64
	var dB, dC, dD, dE, dF, aO, aP, dG, dH, dI, dJ, dK, dL, aQ, aR, dM int64
	var dN, dO, dP, dQ, dR, aS, aT, dS, dT, dU, dV, dW, dX, aU, aV, dY int64
	var dZ, d0, d1, aW int64
	var d2, d3, d4, d5, d6, aX, aY, d7, d8, d9, ea, aZ, a0, a1, a2, eb float64
	var ec, ed float64
	a3 = m.G0
	b = a3 - 3184
	m.G0 = b
	if 33030144 <= uint32(b+1136) {
		goto p
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(a4-(b+1136)) < 131073 {
		goto p
	}
	Fn8678(m, b+1136)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
p:
	c = 0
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
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = b6
	Fn10157(m, b+1120, b+880, 97528, 3462648)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = b8
	a7 = Fn10129(m, b+864, 102208, 10)
	a = m.M
	if a7 == 0 {
		goto u
	}
	K = 0
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	d2 = *(*float64)(unsafe.Add(a, uint32(l1)))
	b9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if b9 == 7 {
		goto v
	}
	p = K
w:
	if p == 0 {
		q = K
		goto x
	}
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(o+p)+6)))
	q = a8
x:
	if q == 0 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(o+q<<2&28)+uint32(_consts[61])))
	if int32(uint32(x)>>16) != q {
		goto q
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(o+p)+12))
	L = o + a9
	N = x & 65535
	O = N << 3
	ca = int64(*(*uint8)(unsafe.Add(a, uint32(L+N+O&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ca
	d3 = *(*float64)(unsafe.Add(a, uint32(L+O+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = d3
y:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cg
	Fn10157(m, b+1040, b+832, 368, 3462792)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cm
	Fn9876(m, b+960, b+816, b+800, b+784, b+768)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
b:
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aW
	*(*int64)(unsafe.Add(a, uint32(l0))) = aW
	m.G0 = b + 3184
	return
a:
	return
u:
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cq
	Fn10157(m, b+1104, b+752, 97528, 3462864)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cs
	be = Fn10129(m, b+736, 104040, 13)
	a = m.M
	if be == 0 {
		goto z
	}
	ct = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cu
	Fn10157(m, b+1088, b+720, 130624, 3462936)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = an
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cv
	P = 0
	ao = an & 4294967295
	if ao == 72 {
		y = P
		goto A
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cx
	Fn9115(m, b+1056, b+704)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cz
	Fn10116(m, b+688)
	a = m.M
	d4 = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	y = base.I32_trunc_sat_f64_u(d4)
A:
	bh = 0
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	d5 = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	Q = base.I32_trunc_sat_f64_u(d5)
	z = f + Q
	A = f + y
	d6 = *(*float64)(unsafe.Add(a, uint32(l1)))
	cA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cA == 7 {
		goto B
	}
	B = bh
C:
	R = f + B
	e = P
D:
	if ao != 72 {
		goto E
	}
	S = *(*int32)(unsafe.Add(a, uint32(z)))
	if S <= e {
		goto d
	}
	if uint32(S) <= uint32(e) {
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if uint32(bi) <= uint32(e) {
		goto e
	}
	bj = *(*int32)(unsafe.Add(a, uint32(z)+4))
	i = *(*int64)(unsafe.Add(a, uint32(f+bj+e<<3)))
	if i == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(i) {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = i
f:
	as = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = as
	cK = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cK
	if base.I32_wrap_i64(as) != 0 {
		goto G
	}
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(Q)
	at = 72
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = at
	cL = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cL
	Fn9424(m, b+1008, b+624, e)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
G:
	r = e + 1
g:
	au = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = au
	cM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cN
	if B != 0 {
		goto H
	}
	s = 0
I:
	if s == 0 {
		goto r
	}
	C = *(*int32)(unsafe.Add(a, uint32(f+3463008+s<<2&28)))
	if int32(uint32(C)>>16) != s {
		goto r
	}
	bs = *(*int32)(unsafe.Add(a, uint32(R)+12))
	V = f + bs
	W = C & 65535
	X = W << 3
	cO = int64(*(*uint8)(unsafe.Add(a, uint32(V+W+X&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cO
	d7 = *(*float64)(unsafe.Add(a, uint32(V+X+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = d7
J:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aw
	cR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cS = *(*int64)(unsafe.Add(a, uint32(l1)))
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cR
	Fn9870(m, b+960, b+592, b+576, b+560)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	e = r
	goto D
v:
	p = base.I32_trunc_sat_f64_u(d2)
	goto w
q:
	cb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cc
	Fn9162(m, b+960, b+848, 295920, 3462720)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto y
z:
	cV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cW
	Fn10157(m, b+960, b+544, 97528, 3463080)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ay
	bw = Fn10129(m, b+528, 97744, 12)
	a = m.M
	if bw == 0 {
		goto K
	}
	cX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cY
	Fn10157(m, b+1072, b+512, 130952, 3463152)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aB
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cZ
	Y = 0
	aC = aB & 4294967295
	if aC == 72 {
		D = Y
		goto L
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c1
	Fn9115(m, b+1040, b+496)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c3
	Fn10116(m, b+480)
	a = m.M
	d8 = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	D = base.I32_trunc_sat_f64_u(d8)
L:
	bz = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	d9 = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	Z = base.I32_trunc_sat_f64_u(d9)
	E = g + Z
	F = g + D
	ea = *(*float64)(unsafe.Add(a, uint32(l1)))
	c4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if c4 == 7 {
		goto M
	}
	G = bz
N:
	aa = g + G
	d = Y
c:
	if aC != 72 {
		goto O
	}
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	if ab <= d {
		goto h
	}
	if uint32(ab) <= uint32(d) {
		goto i
	}
	bA = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if uint32(bA) <= uint32(d) {
		goto i
	}
	bB = *(*int32)(unsafe.Add(a, uint32(E)+4))
	k = *(*int64)(unsafe.Add(a, uint32(g+bB+d<<3)))
	if k == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(k) {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = k
j:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aG
	dc = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dc
	if base.I32_wrap_i64(aG) != 0 {
		goto Q
	}
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(Z)
	aH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aH
	dd = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dd
	Fn9424(m, b+992, b+416, d)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
Q:
	n = b + 992
	h = d + 1
k:
	J = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = J
	de = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = de
	if 1 < uint64(J+-1) {
		goto R
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	a2 = float64(0)
	if base.F64_gt(a1, a2)|base.F64_lt(a1, a2) != 1 {
		d = h
		goto c
	}
S:
	dh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = di
	if G != 0 {
		goto T
	}
	t = 0
U:
	if t == 0 {
		goto s
	}
	H = *(*int32)(unsafe.Add(a, uint32(g+3463224+t<<2&28)))
	if int32(uint32(H)>>16) != t {
		goto s
	}
	bL = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	af = g + bL
	ag = H & 65535
	ah = ag << 3
	dj = int64(*(*uint8)(unsafe.Add(a, uint32(af+ag+ah&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dj
	eb = *(*float64)(unsafe.Add(a, uint32(af+ah+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = eb
V:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aI
	dm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	dn = *(*int64)(unsafe.Add(a, uint32(l1)))
	do = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dm
	Fn9870(m, b+960, b+368, b+352, b+336)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	d = h
	goto c
B:
	B = base.I32_trunc_sat_f64_u(d6)
	goto C
e:
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ar
	goto f
d:
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	if cH != 0 {
		goto W
	}
	if y == 0 {
		goto b
	}
W:
	Fn10117(m)
	a = m.M
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cJ
	Fn9116(m, b+960, b+640)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto b
E:
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cC
	Fn9207(m, b+960, b+672)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cE
	bl = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(bl) < 3 {
		goto l
	}
	bm = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if uint32(bm) <= 2 {
		goto l
	}
	bn = *(*int32)(unsafe.Add(a, uint32(A)+4))
	j = *(*int64)(unsafe.Add(a, uint32(f+bn)+16))
	if j == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(j) {
		goto X
	}
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = j
m:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+936))
	if 1 < uint64(aq+-1) {
		goto Y
	}
	aX = *(*float64)(unsafe.Add(a, uint32(b)+928))
	aY = float64(0)
	if base.F64_gt(aX, aY)|base.F64_lt(aX, aY) != 1 {
		r = e
		goto g
	}
	goto d
F:
	if i&4398046511104 != 0 {
		T = b + 960
		*(*int64)(unsafe.Add(a, uint32(T)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(T))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto f
l:
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ap
	goto m
X:
	if j&4398046511104 != 0 {
		U = b + 928
		*(*int64)(unsafe.Add(a, uint32(U)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(U))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto m
Y:
	if aq == 0 {
		r = e
		goto g
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cG
	bo = Fn10003(m, b+656)
	a = m.M
	if bo == 0 {
		r = e
		goto g
	}
	goto d
H:
	br = int32(*(*uint16)(unsafe.Add(a, uint32(R)+6)))
	s = br
	goto I
r:
	cP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cQ
	Fn9162(m, b+960, b+608, 244608, 3463008)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto J
K:
	dq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dr
	Fn10157(m, b+960, b+320, 97528, 3463296)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aK
	bP = Fn10129(m, b+304, 106168, 14)
	a = m.M
	if bP == 0 {
		goto Z
	}
	ai = 0
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	ec = *(*float64)(unsafe.Add(a, uint32(l1)))
	ds = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ds == 7 {
		goto aa
	}
	v = ai
ab:
	if v == 0 {
		w = ai
		goto ac
	}
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(u+v)+6)))
	w = bQ
ac:
	if w == 0 {
		goto t
	}
	I = *(*int32)(unsafe.Add(a, uint32(u+w<<2&28)+uint32(_consts[62])))
	if int32(uint32(I)>>16) != w {
		goto t
	}
	bR = *(*int32)(unsafe.Add(a, uint32(u+v)+12))
	aj = u + bR
	ak = I & 65535
	al = ak << 3
	dt = int64(*(*uint8)(unsafe.Add(a, uint32(aj+ak+al&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dt
	ed = *(*float64)(unsafe.Add(a, uint32(aj+al+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = ed
ad:
	dw = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dz
	Fn10157(m, b+960, b+272, 3152, 3463440)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aN
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	dD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dC
	Fn9870(m, b+960, b+256, b+240, b+224)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto b
M:
	G = base.I32_trunc_sat_f64_u(ea)
	goto N
i:
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aF
	goto j
h:
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	if c9 != 0 {
		goto ae
	}
	if D == 0 {
		goto b
	}
ae:
	Fn10117(m)
	a = m.M
	da = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = db
	Fn9116(m, b+960, b+432)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto b
O:
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c6
	Fn9207(m, b+976, b+464)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(bD) < 3 {
		goto n
	}
	bE = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if uint32(bE) <= 2 {
		goto n
	}
	bF = *(*int32)(unsafe.Add(a, uint32(F)+4))
	l = *(*int64)(unsafe.Add(a, uint32(g+bF)+16))
	if l == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(l) {
		goto af
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = l
o:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if 1 < uint64(aE+-1) {
		goto ag
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+896))
	a0 = float64(0)
	if base.F64_gt(aZ, a0)|base.F64_lt(aZ, a0) != 1 {
		n = b + 976
		h = d
		goto k
	}
	goto h
P:
	if k&4398046511104 != 0 {
		ac = b + 960
		*(*int64)(unsafe.Add(a, uint32(ac)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ac))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto j
n:
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aD
	goto o
af:
	if l&4398046511104 != 0 {
		ad = b + 896
		*(*int64)(unsafe.Add(a, uint32(ad)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ad))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto o
ag:
	ae = b + 976
	if aE == 0 {
		n = ae
		h = d
		goto k
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c8
	bG = Fn10003(m, b+448)
	a = m.M
	if bG == 0 {
		n = ae
		h = d
		goto k
	}
	goto h
R:
	if J == 0 {
		d = h
		goto c
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dg
	bJ = Fn10003(m, b+400)
	a = m.M
	if bJ == 0 {
		d = h
		goto c
	}
	goto S
T:
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(aa)+6)))
	t = bK
	goto U
s:
	dk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dl
	Fn9162(m, b+960, b+384, 244608, 3463224)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto V
Z:
	dE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dF
	Fn10157(m, b+960, b+208, 97528, 3463512)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aO
	bW = Fn10129(m, b+192, 104008, 11)
	a = m.M
	if bW == 0 {
		goto ah
	}
	dG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dJ
	Fn10155(m, b+1024, b+176, 244608, 3463584, 1)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	dK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dL
	Fn10157(m, b+960, b+160, 141216, 3463656)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aR
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	dP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dO
	Fn9870(m, b+960, b+144, b+128, b+112)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto b
aa:
	v = base.I32_trunc_sat_f64_u(ec)
	goto ab
t:
	du = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dv
	Fn9162(m, b+960, b+288, 244608, 3463368)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto ad
ah:
	dQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dR
	Fn10157(m, b+960, b+96, 97528, 3463728)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aS
	b1 = Fn10129(m, b+80, 97960, 17)
	a = m.M
	if b1 == 0 {
		goto b
	}
	dS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dT
	Fn10155(m, b+960, b+64, 244608, 3463800, 1)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dX
	Fn10157(m, b+960, b+48, 127160, 3463872)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aV
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	d1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d0
	Fn9870(m, b+960, b+32, b+16, b)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4857(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var aY, a, aZ, a0, a1, a2, F, s, g, o, a3, a4, a5, a6, a7, a8 int32
	var a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, G, t, d int32
	var H, bm, bn, I, bo, bp, u, bq, br, bs, J, bt, j, bu, K, v int32
	var bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, p, q int32
	var L, N, bJ, bK, bL int32
	var c, O, P, Q, R, h, S, T, bM, bN, U, bO, bP, V, bQ, bR int64
	var bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, W, b2, b3, X, Y, Z int64
	var aa, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ab int64
	var ci, cj, ck, cl, ac, cm, cn, ad, ae, af, ag, ah, ai, co, cp, cq int64
	var cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, aj, ak, al, am, cC int64
	var cD, cE, cF, w, an, ao, ap, cG, cH, aq, ar, e, cI, x, as, cJ int64
	var cK, y, cL, cM, z, f, at, au, cN, cO, i, cP, cQ, cR, r, k int64
	var av, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, aw, c2, c3, ax, ay int64
	var c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, A, dg, dh, di int64
	var dj, az, dk, dl, aA, aB, dm, dn, aC, aD, do, dp, dq, dr, ds, dt int64
	var du, dv, aE, aF, dw, dx, aG, aH, dy, dz, dA, dB, dC, dD, aI, dE int64
	var dF, dG, dH, dI, dJ int64
	var aJ, aK, aL, aM, aN, aO, dK, dL, aP, dM, B, C, dN, aQ, aR, l float64
	var D, n, aS, aT, aU, E, aV, aW, aX, dO float64
	aY = m.G0
	a = aY - 3728
	m.G0 = a
	if 33030144 <= uint32(a+1664) {
		goto l
	}
	aZ = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(aZ-(a+1664)) < 131073 {
		goto l
	}
	Fn8678(m, a+1664)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
l:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = c
	O = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = O
	P = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = P
	Q = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = c
	Fn8869(m, l0, a+1184, a+1168, a+1152)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	R = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = R
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = h
	S = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = h
	T = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = h
	Fn8869(m, a+1648, a+1136, a+1120, a+1104)
	b = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	F = 0
	s = Fn10106(m, F, 2)
	b = m.M
	bM = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = bN
	Fn10109(m, s, F, a+1088)
	b = m.M
	g = *(*int32)(unsafe.Add(b, _consts[1]))
	o = s + g
	*(*int32)(unsafe.Add(b, uint32(o))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+1632)) = base.F64_convert_i32_u(s)
	a3 = int32(*(*uint8)(unsafe.Add(b, _consts[18])))
x:
	a4 = *(*int32)(unsafe.Add(b, uint32(o)+12))
	if a4 == 0 {
		goto y
	}
	U = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = U
	bO = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = bP
	V = 4686547367116144640
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = U
	Fn9303(m, a+1584, a+1072, a+1056, 1019114153)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = bT
	Fn9881(m, a+1600, a+1040, a+1024)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
z:
	bY = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = b1
	Fn8778(m, a+1376, a+992)
	b = m.M
	W = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	if 1 < uint64(W+-1) {
		goto A
	}
	aJ = *(*float64)(unsafe.Add(b, uint32(a)+1376))
	aK = float64(0)
	if base.F64_gt(aJ, aK)|base.F64_lt(aJ, aK) == 1 {
		goto m
	}
n:
	cc = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = cf
	Fn8803(m, a+3712, a+880, a+864)
	b = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = ch
B:
	ab = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	if 1 < uint64(ab+-1) {
		goto C
	}
	aL = *(*float64)(unsafe.Add(b, uint32(a)+1600))
	aM = float64(0)
	if base.F64_gt(aL, aM)|base.F64_lt(aL, aM) != 1 {
		goto f
	}
g:
	bL = *(*int32)(unsafe.Add(b, uint32(o)))
	if bL != 0 {
		goto x
	}
	m.G0 = a + 3728
	return
a:
	return
y:
	bU = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = bV
	Fn8737(m, a+3712, a+1008)
	b = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = bX
	goto z
m:
	X = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = Y
	Z = 4686342583075471360
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = Z
	aa = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = aa
	Fn9303(m, a+1568, a+960, a+944, -1535856657)
	b = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = b9
	Fn9870(m, a+3712, a+928, a+912, a+896)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = cb
	goto B
A:
	if W == 0 {
		goto n
	}
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = b3
	a8 = Fn10003(m, a+976)
	b = m.M
	if a8 == 0 {
		goto n
	}
	goto m
f:
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = cl
	Fn8778(m, a+1344, a+832)
	b = m.M
	ac = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	if 1 < uint64(ac+-1) {
		goto D
	}
	aN = *(*float64)(unsafe.Add(b, uint32(a)+1344))
	aO = float64(0)
	if base.F64_gt(aN, aO)|base.F64_lt(aN, aO) == 1 {
		goto o
	}
p:
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = cx
	Fn8871(m, a+3712, a+720, a+704)
	b = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = cz
E:
	cA = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = cB
	Fn10157(m, a+3712, a+688, 127048, 5083008)
	b = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = aj
	Fn10157(m, a+3712, a+672, 622128, 5083080)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = al
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = cD
	Fn9900(m, a+1552, a+656, a+640)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = cF
	Fn10157(m, a+3712, a+624, 622760, 5083152)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = w
	an = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = an
	ao = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = an
	ap = w & 4294967295
	if ap == 72 {
		goto F
	}
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = cH
	Fn9115(m, a+3712, a+608)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = aq
	Fn10116(m, a+592)
	b = m.M
F:
	dK = *(*float64)(unsafe.Add(b, uint32(a)+1584))
	G = base.I32_trunc_sat_f64_u(dK)
	t = g + G
	d = 0
q:
	if ap != 72 {
		goto G
	}
	H = *(*int32)(unsafe.Add(b, uint32(t)))
	if H <= d {
		goto h
	}
	if uint32(H) <= uint32(d) {
		goto d
	}
	bm = *(*int32)(unsafe.Add(b, uint32(t)+8))
	if uint32(bm) <= uint32(d) {
		goto d
	}
	bn = *(*int32)(unsafe.Add(b, uint32(t)+4))
	e = *(*int64)(unsafe.Add(b, uint32(g+bn+d<<3)))
	if e == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(e) {
		goto H
	}
	y = 1
	B = base.F64_reinterpret_i64(e)
r:
	j = d + 1
	i = y
	l = B
i:
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = i
	*(*float64)(unsafe.Add(b, uint32(a)+1536)) = l
	cP = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = cR
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = i
	Fn9900(m, a+3712, a+512, a+496)
	b = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	if r == 0 {
		goto I
	}
	D = *(*float64)(unsafe.Add(b, uint32(a)+3712))
	if r != 7 {
		k = r
		n = D
		goto s
	}
	if base.I32_trunc_sat_f64_u(D) != 0 {
		k = r
		n = D
		goto s
	}
I:
	k = i
	n = l
s:
	*(*float64)(unsafe.Add(b, uint32(a)+1520)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = k
	av = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	aS = *(*float64)(unsafe.Add(b, uint32(l3)))
	if k != 1 {
		goto J
	}
	if av != 1 {
		goto b
	}
	if base.F64_ne(n, aS) != 0 {
		goto b
	}
c:
	di = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = dj
	Fn8778(m, a+1248, a+256)
	b = m.M
	az = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	if 1 < uint64(az+-1) {
		goto K
	}
	aW = *(*float64)(unsafe.Add(b, uint32(a)+1248))
	aX = float64(0)
	if base.F64_gt(aW, aX)|base.F64_lt(aW, aX) == 1 {
		goto t
	}
u:
	ds = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = dt
	du = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = du
	dv = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = dv
	Fn8871(m, a+3712, a+144, a+128)
	b = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
e:
	bG = *(*int32)(unsafe.Add(b, uint32(o)+12))
	if bG == 0 {
		goto L
	}
	aE = 4682411004372451328
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = aE
	aF = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = aF
	dw = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = dw
	dx = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = dx
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aF
	Fn9303(m, a+3712, a+112, a+96, -378767545)
	b = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aG
	dy = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = dA
	dB = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = dB
	Fn9870(m, a+3712, a+80, a+64, a+48)
	b = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	d = j
	goto q
C:
	if ab == 0 {
		goto f
	}
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = cj
	bc = Fn10003(m, a+848)
	b = m.M
	if bc != 0 {
		goto g
	}
	goto f
o:
	ad = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = ae
	af = 4676515423024316416
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = af
	ag = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = ag
	Fn9303(m, a+3712, a+800, a+784, -130334799)
	b = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = ah
	co = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = cr
	Fn9870(m, a+3712, a+768, a+752, a+736)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = ct
	goto E
D:
	if ac == 0 {
		goto p
	}
	cm = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = cn
	bd = Fn10003(m, a+816)
	b = m.M
	if bd == 0 {
		goto p
	}
	goto o
h:
	dH = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	if dH != 0 {
		goto M
	}
	dO = *(*float64)(unsafe.Add(b, uint32(a)+1568))
	if base.I32_trunc_sat_f64_u(dO) == 0 {
		goto g
	}
M:
	Fn10117(m)
	b = m.M
	dI = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = dJ
	Fn9116(m, a+3712, a+544)
	b = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto g
G:
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = cM
	Fn9207(m, a+3712, a+576)
	b = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	C = *(*float64)(unsafe.Add(b, uint32(a)+3712))
	dN = *(*float64)(unsafe.Add(b, uint32(a)+1568))
	u = g + base.I32_trunc_sat_f64_u(dN)
	bq = *(*int32)(unsafe.Add(b, uint32(u)))
	if uint32(bq) < 3 {
		goto j
	}
	br = *(*int32)(unsafe.Add(b, uint32(u)+8))
	if uint32(br) <= 2 {
		goto j
	}
	bs = *(*int32)(unsafe.Add(b, uint32(u)+4))
	f = *(*int64)(unsafe.Add(b, uint32(g+bs)+16))
	if f == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(f) {
		goto N
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = f
k:
	au = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	if 1 < uint64(au+-1) {
		goto O
	}
	aQ = *(*float64)(unsafe.Add(b, uint32(a)+1296))
	aR = float64(0)
	if base.F64_gt(aQ, aR)|base.F64_lt(aQ, aR) != 1 {
		j = d
		i = z
		l = C
		goto i
	}
	goto h
d:
	*(*float64)(unsafe.Add(b, uint32(a)+1312)) = base.F64_convert_i32_u(G)
	as = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = as
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = cJ
	Fn9424(m, a+3712, a+528, d)
	b = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	dM = *(*float64)(unsafe.Add(b, uint32(a)+3712))
	y = cK
	B = dM
	goto r
H:
	if e&4398046511104 == 0 {
		goto P
	}
	I = a + 3712
	*(*int64)(unsafe.Add(b, uint32(I)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(I))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
	cI = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	dL = *(*float64)(unsafe.Add(b, uint32(a)+3712))
	x = cI
	aP = dL
Q:
	if base.I32_wrap_i64(x) != 0 {
		y = x
		B = aP
		goto r
	}
	goto d
P:
	x = int64(uint64(e)>>43) & 255
	aP = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto Q
j:
	at = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = at
	goto k
N:
	if f&4398046511104 != 0 {
		J = a + 1296
		*(*int64)(unsafe.Add(b, uint32(J)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(J))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1296)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto k
O:
	if au == 0 {
		j = d
		i = z
		l = C
		goto i
	}
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = cO
	bt = Fn10003(m, a+560)
	b = m.M
	if bt != 0 {
		goto h
	}
	j = d
	i = z
	l = C
	goto i
b:
	c0 = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = c1
	Fn8778(m, a+1280, a+416)
	b = m.M
	aw = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	if 1 < uint64(aw+-1) {
		goto R
	}
	aT = *(*float64)(unsafe.Add(b, uint32(a)+1280))
	aU = float64(0)
	if base.F64_gt(aT, aU)|base.F64_lt(aT, aU) == 1 {
		goto v
	}
w:
	dc = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = dd
	de = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = de
	df = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = df
	Fn8803(m, a+3712, a+304, a+288)
	b = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
S:
	A = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	E = *(*float64)(unsafe.Add(b, uint32(a)+3712))
	*(*float64)(unsafe.Add(b, uint32(a)+3712)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = A
	if 1 < uint64(A+-1) {
		goto T
	}
	aV = float64(0)
	if base.F64_gt(E, aV)|base.F64_lt(E, aV) == 1 {
		goto c
	}
	goto e
J:
	K = base.I32_wrap_i64(av)
	v = base.I32_wrap_i64(k)
	if v&-129 != 67 {
		goto U
	}
	if K&-129 == 67 {
		goto V
	}
U:
	if v != K {
		goto b
	}
	if v != 4 {
		goto W
	}
	cS = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = cV
	bv = Fn10146(m, a+480, a+464)
	b = m.M
	if bv != 0 {
		goto b
	}
	goto c
V:
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = cZ
	bw = Fn10130(m, a+448, a+432)
	b = m.M
	if bw != 0 {
		goto c
	}
	goto b
W:
	if base.I32_trunc_sat_f64_u(n) != base.I32_trunc_sat_f64_u(aS) {
		goto b
	}
	goto c
v:
	ax = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = ax
	ay = 4686342583075471360
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = ay
	c4 = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = c5
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = ax
	Fn9303(m, a+1504, a+384, a+368, -1535856657)
	b = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	c9 = *(*int64)(unsafe.Add(b, uint32(l0)))
	da = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = db
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = c9
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = c8
	Fn9870(m, a+3712, a+352, a+336, a+320)
	b = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto S
R:
	if aw == 0 {
		goto w
	}
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = c3
	bx = Fn10003(m, a+400)
	b = m.M
	if bx == 0 {
		goto w
	}
	goto v
T:
	if A == 0 {
		goto e
	}
	dg = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = dh
	bB = Fn10003(m, a+272)
	b = m.M
	if bB == 0 {
		goto e
	}
	goto c
t:
	aA = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = aA
	aB = 4676515423024316416
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = aB
	dm = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	dn = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = dn
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = dm
	Fn9303(m, a+3712, a+224, a+208, -130334799)
	b = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aC
	do = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	dp = *(*int64)(unsafe.Add(b, uint32(l0)))
	dq = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = dr
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = dp
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = do
	Fn9870(m, a+3712, a+192, a+176, a+160)
	b = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto e
K:
	if az == 0 {
		goto u
	}
	dk = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = dl
	bC = Fn10003(m, a+240)
	b = m.M
	if bC == 0 {
		goto u
	}
	goto t
L:
	p = Fn10049(m, a3, 72)
	b = m.M
	q = g + p
	*(*int64)(unsafe.Add(b, uint32(q)+8)) = 2
	L = 16
	*(*int32)(unsafe.Add(b, uint32(q)+4)) = p + L
	N = 0
	*(*int32)(unsafe.Add(b, uint32(q))) = N
	dC = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = dD
	Fn10109(m, p, N, a+32)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(q))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1200)) = base.F64_convert_i32_u(p)
	aI = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aI
	dE = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a))) = dG
	Fn9301(m, a+3712, a+L, a)
	b = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	d = j
	goto q
}
func Fn5415(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var a2, b, a3, a4, a5, a6, a7, d, h, c, i, a8, a9, j, ba, bb int32
	var bc, bd, be, k, bf, bg, bh, bi, l, bj, bk, bl, bm, bn, bo, bp int32
	var bq, br, n, bs, bt, bu, bv, bw, o, bx, by, bz, bA, bB, bC, p int32
	var bD, bE, bF, bG, bH, bI, q, bJ, bK, bL, bM, r, bN, bO, bP, bQ int32
	var s, bR, bS, bT, bU, bV, bW, bX, t, bY, bZ, b0, b1, u, b2, b3 int32
	var b4, v, b5, b6, w, b7, b8, b9 int32
	var e, x, ca, cb, y, z, cc, cd, ce, cf, A, cg, ch, B, C, ci int64
	var cj, D, E, ck, cl, F, G, cm, cn, H, I, co, cp, J, K, cq int64
	var cr, L, N, cs, ct, O, P, cu, cv, Q, R, cw, cx, S, T, cy int64
	var cz, U, V, cA, cB, W, X, cC, cD, Y, Z, cE, cF, aa, ab, cG int64
	var cH, ac, ad, cI, cJ, ae, af, cK, cL, ag, ah, cM, cN, ai, aj, cO int64
	var cP, ak, al, cQ, cR, am, an, cS, cT, ao, ap, cU, cV, aq, ar, cW int64
	var cX, as, at, cY, cZ, au, av, c0, c1, aw, ax, c2, c3, ay, az, c4 int64
	var c5, aA, aB, c6, c7, aC, aD, c8, c9, aE, aF, da, db, aG, aH, dc int64
	var dd, aI, aJ, de, df, aK, aL, dg, dh, aM, aN, di, dj, aO, aP, dk int64
	var dl, aQ, aR, dm, dn, aS, aT, do, dp, aU, aV, aW, dq, dr, aX, aY int64
	var ds, f, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG int64
	var aZ, a0, dH, dI, g, a1, dJ float64
	a2 = m.G0
	b = a2 - 4096
	m.G0 = b
	if 33030144 <= uint32(b+2048) {
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(a3-(b+2048)) < 131073 {
		goto f
	}
	Fn8678(m, b+2048)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto d
	}
f:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = e
	x = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(x+-1) {
		goto k
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(l4)))
	a0 = float64(0)
	if base.F64_gt(aZ, a0)|base.F64_lt(aZ, a0) != 1 {
		goto e
	}
l:
	ce = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cf
	Fn10157(m, b+2032, b+1328, 97528, 2679648)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+2040))
	if d|128 != 195 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	dH = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	c = h + base.I32_trunc_sat_f64_u(dH)
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	switch i + -10 {
	case 0:
		goto m
	case 1:
		goto g
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto p
	case 5:
		goto q
	case 6:
		goto r
	case 7:
		goto s
	case 8:
		goto t
	case 9:
		goto h
	default:
	case 11:
		goto i
	case 19:
		goto j
	}
b:
	b6 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if b6 == 0 {
		goto u
	}
	aV = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aV
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	dq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dr
	Fn10004(m, l0, b+48, b+32)
	a = m.M
c:
	m.G0 = b + 4096
	return
d:
	return
e:
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a6 == 0 {
		goto v
	}
	y = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = y
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	cc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cd
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto c
k:
	if x == 0 {
		goto e
	}
	ca = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cb
	a5 = Fn10003(m, b+1344)
	a = m.M
	if a5 != 0 {
		goto l
	}
	goto e
v:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
a:
	aX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(aX == 0) == 0 {
		goto w
	}
	g = float64(1)
x:
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = g
	a1 = float64(0)
	if base.F64_gt(g, a1)|base.F64_lt(g, a1) != 0 {
		goto y
	}
	w = h + l1
	dJ = *(*float64)(unsafe.Add(a, uint32(w)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = dJ
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aY
	ds = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ds
	Fn10157(m, b+2000, b+160, 6328, 2679720)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto d
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	dt = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dy
	Fn9876(m, b+1376, b+144, b+128, b+112, b+96)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto d
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = dA
y:
	b9 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if b9 == 0 {
		goto z
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dE
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto c
j:
	if d != 195 {
		goto A
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	v = b3
B:
	if v != 84 {
		goto b
	}
	aT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aT
	do = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dp
	aU = 4682204296186429440
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aT
	b5 = Fn10130(m, b+1248, b+1232)
	a = m.M
	if b5 != 0 {
		goto a
	}
	goto b
i:
	if d != 195 {
		goto C
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	u = b0
D:
	if u != 84 {
		goto b
	}
	aR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aR
	dm = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dn
	aS = 4682163064500387840
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aR
	b2 = Fn10130(m, b+1216, b+1200)
	a = m.M
	if b2 == 0 {
		goto b
	}
	goto a
h:
	if d != 195 {
		goto E
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	t = bW
F:
	if t != 84 {
		goto b
	}
	aN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = aN
	di = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dj
	aO = 4682276314198048768
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aN
	bY = Fn10130(m, b+1184, b+1168)
	a = m.M
	if bY != 0 {
		goto a
	}
	aP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aP
	dk = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dl
	aQ = 4682225186907357184
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aP
	bZ = Fn10130(m, b+1152, b+1136)
	a = m.M
	if bZ != 0 {
		goto a
	}
	goto b
g:
	if d != 195 {
		goto G
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	s = bP
H:
	if s != 84 {
		goto b
	}
	aD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aD
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = c9
	aE = 4682304901500370944
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aD
	bR = Fn10130(m, b+1120, b+1104)
	a = m.M
	if bR != 0 {
		goto a
	}
	aF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aF
	da = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = db
	aG = 4682136676221321216
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aF
	bS = Fn10130(m, b+1088, b+1072)
	a = m.M
	if bS != 0 {
		goto a
	}
	aH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aH
	dc = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dd
	aI = 4682296105407348736
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aH
	bT = Fn10130(m, b+1056, b+1040)
	a = m.M
	if bT != 0 {
		goto a
	}
	aJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aJ
	de = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = df
	aK = 4682306001011998720
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aJ
	bU = Fn10130(m, b+1024, b+1008)
	a = m.M
	if bU != 0 {
		goto a
	}
	aL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = aL
	dg = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dh
	aM = 4682228485442240512
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aL
	bV = Fn10130(m, b+992, b+976)
	a = m.M
	if bV != 0 {
		goto a
	}
	goto b
s:
	if d != 195 {
		goto I
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	r = bL
J:
	if r != 84 {
		goto K
	}
	az = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = az
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = c5
	aA = 4682183405465501696
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = az
	bN = Fn10130(m, b+1312, b+1296)
	a = m.M
	if bN != 0 {
		goto a
	}
	aB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = aB
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = c7
	aC = 4682174609372479488
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aB
	bO = Fn10130(m, b+1280, b+1264)
	a = m.M
	if bO != 0 {
		goto a
	}
K:
	switch base.I32_rotl(i+-11, int32(31)) {
	case 0:
		goto g
	default:
		goto b
	case 4:
		goto h
	case 5:
		goto i
	case 9:
		goto j
	}
m:
	if d != 195 {
		goto L
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	q = bH
M:
	if q != 84 {
		goto b
	}
	av = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = av
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = c1
	aw = 4682161964988760064
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = av
	bJ = Fn10130(m, b+960, b+944)
	a = m.M
	if bJ != 0 {
		goto a
	}
	ax = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ax
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = c3
	ay = 4682284560535257088
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ax
	bK = Fn10130(m, b+928, b+912)
	a = m.M
	if bK != 0 {
		goto a
	}
	goto b
o:
	if d != 195 {
		goto N
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	p = bB
O:
	if p != 84 {
		goto b
	}
	an = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = an
	cS = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cT
	ao = 4682157017186435072
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = an
	bD = Fn10130(m, b+896, b+880)
	a = m.M
	if bD != 0 {
		goto a
	}
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ap
	cU = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cV
	aq = 4682158666453876736
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ap
	bE = Fn10130(m, b+864, b+848)
	a = m.M
	if bE != 0 {
		goto a
	}
	ar = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = ar
	cW = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cX
	as = 4682303252232929280
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ar
	bF = Fn10130(m, b+832, b+816)
	a = m.M
	if bF != 0 {
		goto a
	}
	at = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = at
	cY = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cZ
	au = 4682160315721318400
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = at
	bG = Fn10130(m, b+800, b+784)
	a = m.M
	if bG != 0 {
		goto a
	}
	goto b
p:
	if d != 195 {
		goto P
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	o = bv
Q:
	if o != 84 {
		goto b
	}
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = af
	cK = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cL
	ag = 4682155367918993408
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = af
	bx = Fn10130(m, b+768, b+752)
	a = m.M
	if bx != 0 {
		goto a
	}
	ah = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ah
	cM = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cN
	ai = 4682213092279451648
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ah
	by = Fn10130(m, b+736, b+720)
	a = m.M
	if by != 0 {
		goto a
	}
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = aj
	cO = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cP
	ak = 4682270266884096000
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aj
	bz = Fn10130(m, b+704, b+688)
	a = m.M
	if bz != 0 {
		goto a
	}
	al = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = al
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cR
	am = 4682301602965487616
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = al
	bA = Fn10130(m, b+672, b+656)
	a = m.M
	if bA != 0 {
		goto a
	}
	goto b
t:
	if d != 195 {
		goto R
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	n = bq
S:
	if n != 84 {
		goto b
	}
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = Z
	cE = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cF
	aa = 4682152069384110080
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Z
	bs = Fn10130(m, b+640, b+624)
	a = m.M
	if bs != 0 {
		goto a
	}
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ab
	cG = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cH
	ac = 4682153718651551744
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ab
	bt = Fn10130(m, b+608, b+592)
	a = m.M
	if bt != 0 {
		goto a
	}
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ad
	cI = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cJ
	ae = 4682238930802704384
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ad
	bu = Fn10130(m, b+576, b+560)
	a = m.M
	if bu != 0 {
		goto a
	}
	goto b
q:
	if d != 195 {
		goto T
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	l = bh
U:
	if l != 84 {
		goto b
	}
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = K
	cq = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cr
	L = 4682143823046901760
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = K
	bj = Fn10130(m, b+544, b+528)
	a = m.M
	if bj != 0 {
		goto a
	}
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = N
	cs = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ct
	O = 4682145472314343424
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = N
	bk = Fn10130(m, b+512, b+496)
	a = m.M
	if bk != 0 {
		goto a
	}
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = P
	cu = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cv
	Q = 4682147121581785088
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = P
	bl = Fn10130(m, b+480, b+464)
	a = m.M
	if bl != 0 {
		goto a
	}
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = R
	cw = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cx
	S = 4682148770849226752
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = R
	bm = Fn10130(m, b+448, b+432)
	a = m.M
	if bm != 0 {
		goto a
	}
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = T
	cy = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cz
	U = 4682150420116668416
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = T
	bn = Fn10130(m, b+416, b+400)
	a = m.M
	if bn != 0 {
		goto a
	}
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = V
	cA = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cB
	W = 4682298304430604288
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = V
	bo = Fn10130(m, b+384, b+368)
	a = m.M
	if bo != 0 {
		goto a
	}
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = X
	cC = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cD
	Y = 4682299953698045952
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = X
	bp = Fn10130(m, b+352, b+336)
	a = m.M
	if bp != 0 {
		goto a
	}
	goto b
r:
	if d != 195 {
		goto V
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	k = bd
W:
	if k != 84 {
		goto b
	}
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = G
	cm = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cn
	H = 4682140524512018432
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = G
	bf = Fn10130(m, b+320, b+304)
	a = m.M
	if bf != 0 {
		goto a
	}
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = I
	co = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cp
	J = 4682142173779460096
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = I
	bg = Fn10130(m, b+288, b+272)
	a = m.M
	if bg != 0 {
		goto a
	}
	goto b
n:
	if d != 195 {
		goto X
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	j = a8
Y:
	if j != 84 {
		goto b
	}
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = A
	cg = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ch
	B = 4682133927442251776
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = A
	ba = Fn10130(m, b+256, b+240)
	a = m.M
	if ba != 0 {
		goto a
	}
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = C
	ci = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cj
	D = 4682245527872471040
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = C
	bb = Fn10130(m, b+224, b+208)
	a = m.M
	if bb != 0 {
		goto a
	}
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = E
	ck = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cl
	F = 4682218589837590528
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = E
	bc = Fn10130(m, b+192, b+176)
	a = m.M
	if bc != 0 {
		goto a
	}
	goto b
X:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	j = a9
	goto Y
V:
	be = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	k = be
	goto W
T:
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	l = bi
	goto U
R:
	br = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	n = br
	goto S
P:
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	o = bw
	goto Q
N:
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	p = bC
	goto O
L:
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	q = bI
	goto M
I:
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	r = bM
	goto J
G:
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	s = bQ
	goto H
E:
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	t = bX
	goto F
C:
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	u = b1
	goto D
A:
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	v = b4
	goto B
u:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
w:
	dI = *(*float64)(unsafe.Add(a, uint32(l5)))
	g = base.F64_convert_i32_u(base.B2i32(aX == 7) & base.B2i32(base.I32_trunc_sat_f64_u(dI) == 0))
	goto x
z:
	dF = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dG
	goto c
}
func Fn5812(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aM, b, aN, aO, aP, aQ, aR, aS, aT, g, L, r, f, N, aU, aV int32
	var O, aW, aX, s, aY, aZ, a0, P, a1, n, a2, a3, Q, t, d, R int32
	var a4, a5, S, a6, a7, u, a8, a9, ba, T, bb, e, bc, bd, be, bf int32
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv int32
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ int32
	var c, bK, bL, bM, bN, bO, bP, U, V, bQ, bR, bS, bT, h, bU, v int64
	var W, bV, bW, w, bX, bY, x, i, X, Y, bZ, b0, o, b1, Z, aa int64
	var ab, b2, b3, b4, b5, j, b6, y, ac, b7, b8, z, b9, ca, A, k int64
	var ad, ae, cb, cc, l, cd, ce, cf, cg, ch, af, ag, ah, ci, cj, ck int64
	var cl, cm, cn, co, ai, aj, ak, al, am, cp, cq, cr, cs, ct, cu, cv int64
	var cw, cx, cy, cz, cA, cB, cC, an, cD, cE, cF, cG, B, C, cH, cI int64
	var cJ, cK, cL, cM, cN, cO, cP, cQ, ao, ap, cR, cS, aq, ar, cT, cU int64
	var cV, cW, as, cX, cY, cZ, c0, D, E, c1, c2, c3, c4, c5, c6, c7 int64
	var c8, c9, da, at, au, db, dc, av, aw, dd, de, df, dg, dh, di, dj int64
	var dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, ax, ay, dv, dw, az int64
	var aA, dx, dy, dz, dA, aB, dB, dC, dD, dE, F, G, dF, dG, dH, dI int64
	var dJ, dK, dL, dM, dN, dO, dP, dQ, aC int64
	var dR, dS, aD, dT, H, I, dU, aE, aF, q, aG, dV, aH, dW, J, K float64
	var dX, aI, aJ, p, dY, dZ, aK, aL, d0, d1, d2, d3, d4 float64
	aM = m.G0
	b = aM - 3472
	m.G0 = b
	if 33030144 <= uint32(b+1408) {
		goto n
	}
	aN = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aN-(b+1408)) < 131073 {
		goto n
	}
	Fn8678(m, b+1408)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
n:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = c
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bL
	Fn10157(m, b+1392, b+1024, 127048, 5011728)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bN
	Fn10157(m, b+1376, b+1008, 622128, 5011800)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bP
	Fn9920(m, b+1360, b+992)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = U
	V = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1368)))
	if V == 72 {
		goto t
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bR
	Fn9115(m, b+1344, b+976)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bT
	Fn10116(m, b+960)
	a = m.M
t:
	aT = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	dR = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	L = base.I32_trunc_sat_f64_u(dR)
	r = g + L
	f = aT
o:
	if V != 72 {
		goto u
	}
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	if N <= f {
		goto e
	}
	if uint32(N) <= uint32(f) {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(aU) <= uint32(f) {
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(r)+4))
	h = *(*int64)(unsafe.Add(a, uint32(g+aV+f<<3)))
	if h == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(h) {
		goto v
	}
	H = base.F64_reinterpret_i64(h)
	w = 1
p:
	n = f + 1
	q = H
	o = w
f:
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = o
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = b1
	Fn10157(m, b+3456, b+880, 622176, 5011872)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aa
	aG = *(*float64)(unsafe.Add(a, uint32(b)+3456))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = aG
	ab = aa & 4294967295
	if ab == 72 {
		goto w
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = b3
	Fn9115(m, b+1296, b+864)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = b5
	Fn10116(m, b+848)
	a = m.M
w:
	Q = base.I32_trunc_sat_f64_u(aG)
	t = g + Q
	d = 0
b:
	if ab != 72 {
		goto x
	}
	R = *(*int32)(unsafe.Add(a, uint32(t)))
	if R <= d {
		goto g
	}
	if uint32(R) <= uint32(d) {
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if uint32(a4) <= uint32(d) {
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	j = *(*int64)(unsafe.Add(a, uint32(g+a5+d<<3)))
	if j == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(j) {
		goto y
	}
	J = base.F64_reinterpret_i64(j)
	z = 1
q:
	e = d + 1
	p = J
	l = z
h:
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = l
	if l == 0 {
		goto r
	}
	if l != 7 {
		goto z
	}
	if base.I32_trunc_sat_f64_u(p) == 0 {
		goto r
	}
z:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ce
	Fn10157(m, b+3456, b+768, 594632, 5011944)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cf
	dY = *(*float64)(unsafe.Add(a, uint32(b)+3456))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = dY
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ch
	Fn10157(m, b+1232, b+752, 3152, 5012016)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = af
	Fn10157(m, b+3456, b+736, 139696, 5012088)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	dZ = *(*float64)(unsafe.Add(a, uint32(b)+3456))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = dZ
	ah = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ah
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ci
	bf = Fn10129(m, b+720, 594400, 9)
	a = m.M
	if bf != 0 {
		goto A
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ck
	bg = Fn10129(m, b+544, 595240, 10)
	a = m.M
	if bg != 0 {
		goto B
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cm
	bh = Fn10129(m, b+256, 598792, 12)
	a = m.M
	if bh == 0 {
		d = e
		goto b
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = co
	Fn10157(m, b+3456, b+240, 111656, 5012808)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ai
	Fn10157(m, b+3456, b+224, 183536, 5012880)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ak
	Fn5795(m, b+3456, b+208)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	if 1 < uint64(am+-1) {
		goto C
	}
	aK = *(*float64)(unsafe.Add(a, uint32(b)+3456))
	aL = float64(0)
	if base.F64_gt(aK, aL)|base.F64_lt(aK, aL) == 1 {
		goto s
	}
i:
	dr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = du
	Fn10157(m, b+3456, b+144, 666712, 5013024)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ax
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dw
	Fn10157(m, b+3456, b+128, 111656, 5013096)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aA
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	dA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dz
	Fn9870(m, b+1104, b+112, b+96, b+80)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	if aB == 0 {
		d = e
		goto b
	}
	if aB != 7 {
		goto D
	}
	d2 = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	if base.I32_trunc_sat_f64_u(d2) == 0 {
		d = e
		goto b
	}
D:
	dB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dE
	Fn10157(m, b+3456, b+64, 435776, 5013168)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	dF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b))) = dK
	Fn9876(m, b+3456, b+48, b+32, b+16, b)
	a = m.M
	bG = m.ExcPending
	if bG == 0 {
		d = e
		goto b
	}
a:
	return
e:
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	if dO != 0 {
		goto E
	}
	d4 = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	if base.I32_trunc_sat_f64_u(d4) == 0 {
		goto F
	}
E:
	Fn10117(m)
	a = m.M
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dQ
	Fn9116(m, b+3456, b+912)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
F:
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aC
	*(*int64)(unsafe.Add(a, uint32(l0))) = aC
	m.G0 = b + 3472
	return
u:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bY
	Fn9207(m, b+3456, b+944)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	I = *(*float64)(unsafe.Add(a, uint32(b)+3456))
	dU = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	s = g + base.I32_trunc_sat_f64_u(dU)
	aY = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(aY) < 3 {
		goto j
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if uint32(aZ) <= 2 {
		goto j
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	i = *(*int64)(unsafe.Add(a, uint32(g+a0)+16))
	if i == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(i) {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = i
k:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	if 1 < uint64(Y+-1) {
		goto H
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	aF = float64(0)
	if base.F64_gt(aE, aF)|base.F64_lt(aE, aF) != 1 {
		n = f
		q = I
		o = x
		goto f
	}
	goto e
c:
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(L)
	W = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = W
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bV
	Fn9424(m, b+3456, b+896, f)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	dT = *(*float64)(unsafe.Add(a, uint32(b)+3456))
	H = dT
	w = bW
	goto p
v:
	if h&4398046511104 == 0 {
		goto I
	}
	O = b + 3456
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(O))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
	bU = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	dS = *(*float64)(unsafe.Add(a, uint32(b)+3456))
	aD = dS
	v = bU
J:
	if base.I32_wrap_i64(v) != 0 {
		H = aD
		w = v
		goto p
	}
	goto c
I:
	aD = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	v = int64(uint64(h)>>43) & 255
	goto J
j:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = X
	goto k
G:
	if i&4398046511104 != 0 {
		P = b + 1072
		*(*int64)(unsafe.Add(a, uint32(P)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(P))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto k
H:
	if Y == 0 {
		n = f
		q = I
		o = x
		goto f
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = b0
	a1 = Fn10003(m, b+928)
	a = m.M
	if a1 != 0 {
		goto e
	}
	n = f
	q = I
	o = x
	goto f
g:
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	if dL != 0 {
		goto K
	}
	d3 = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	if base.I32_trunc_sat_f64_u(d3) == 0 {
		f = n
		goto o
	}
K:
	Fn10117(m)
	a = m.M
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dN
	Fn9116(m, b+3456, b+800)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	f = n
	goto o
L:
	Fn10017(m, 42, 96968)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ca
	Fn9207(m, b+3456, b+832)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	K = *(*float64)(unsafe.Add(a, uint32(b)+3456))
	dX = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	u = g + base.I32_trunc_sat_f64_u(dX)
	a8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(a8) < 3 {
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if uint32(a9) <= 2 {
		goto l
	}
	ba = *(*int32)(unsafe.Add(a, uint32(u)+4))
	k = *(*int64)(unsafe.Add(a, uint32(g+ba)+16))
	if k == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(k) {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = k
m:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	if 1 < uint64(ae+-1) {
		goto N
	}
	aI = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	aJ = float64(0)
	if base.F64_gt(aI, aJ)|base.F64_lt(aI, aJ) != 1 {
		e = d
		p = K
		l = A
		goto h
	}
	goto g
d:
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(Q)
	ac = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ac
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = b7
	Fn9424(m, b+3456, b+784, d)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	dW = *(*float64)(unsafe.Add(a, uint32(b)+3456))
	J = dW
	z = b8
	goto q
y:
	if j&4398046511104 == 0 {
		goto O
	}
	S = b + 3456
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(S))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	dV = *(*float64)(unsafe.Add(a, uint32(b)+3456))
	aH = dV
	y = b6
P:
	if base.I32_wrap_i64(y) != 0 {
		J = aH
		z = y
		goto q
	}
	goto d
O:
	aH = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	y = int64(uint64(j)>>43) & 255
	goto P
l:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ad
	goto m
M:
	if k&4398046511104 != 0 {
		T = b + 1040
		*(*int64)(unsafe.Add(a, uint32(T)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(T))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto m
N:
	if ae == 0 {
		e = d
		p = K
		l = A
		goto h
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cc
	bb = Fn10003(m, b+816)
	a = m.M
	if bb != 0 {
		goto g
	}
	e = d
	p = K
	l = A
	goto h
r:
	goto L
s:
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = do
	Fn10157(m, b+1168, b+176, 111688, 5012952)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dq
	bB = Fn10129(m, b+160, 266856, 7)
	a = m.M
	if bB != 0 {
		d = e
		goto b
	}
	goto i
C:
	if am == 0 {
		goto i
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dm
	bz = Fn10003(m, b+192)
	a = m.M
	if bz == 0 {
		goto i
	}
	goto s
B:
	cN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cQ
	Fn10157(m, b+3456, b+528, 666712, 5012376)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ao
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cS
	Fn10157(m, b+3456, b+512, 3152, 5012448)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ar
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cV
	Fn9870(m, b+1136, b+496, b+480, b+464)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	if as == 0 {
		d = e
		goto b
	}
	if as != 7 {
		goto Q
	}
	d1 = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	if base.I32_trunc_sat_f64_u(d1) == 0 {
		d = e
		goto b
	}
Q:
	cX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c0
	Fn10157(m, b+3456, b+448, 435776, 5012520)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = D
	c1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c6
	Fn9876(m, b+3456, b+432, b+416, b+400, b+384)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = da
	Fn10157(m, b+3456, b+368, 435776, 5012592)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = at
	db = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dc
	Fn10157(m, b+3456, b+352, 594632, 5012664)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = av
	Fn10157(m, b+1120, b+336, 594416, 5012736)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	dg = *(*int64)(unsafe.Add(a, uint32(l3)))
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = df
	Fn9876(m, b+3456, b+320, b+304, b+288, b+272)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	d = e
	goto b
A:
	cp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cs
	Fn10157(m, b+1184, b+704, 666712, 5012160)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cw
	Fn10157(m, b+1152, b+688, 594416, 5012232)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cA = *(*int64)(unsafe.Add(a, uint32(l3)))
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cz
	Fn9870(m, b+1200, b+672, b+656, b+640)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	if an == 0 {
		d = e
		goto b
	}
	if an != 7 {
		goto R
	}
	d0 = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	if base.I32_trunc_sat_f64_u(d0) == 0 {
		d = e
		goto b
	}
R:
	cD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cG
	Fn10157(m, b+3456, b+624, 435776, 5012304)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = B
	cH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cM
	Fn9876(m, b+3456, b+608, b+592, b+576, b+560)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	d = e
	goto b
}
func Fn5847(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, d, c, e, f, g, h, i, l, a3, a4, a5, a6, a7, a8, a9 int64
	var ba, bb, bc, T, bd, be, bf, bg, bh, bi, bj, bk, U, bl, bm, bn int64
	var bo, bp, bq, br, bs, bt, bu, bv, bw, V, F, W, bx, by, bz, X int64
	var bA, bB, Y, bC, bD, E, Z, aa, ab, ac, ad, ae, j, G, af, ag int64
	var ah, ai, k, H, aj, ak, al, am, n, I, an, ao, ap, aq, o, J int64
	var ar, as, at, au, p, K, av, aw, ax, ay, r, L, az, aA, aB, aC int64
	var s, N, bE, bF, bG, bH, bI, bJ, bK, aD, bL, bM, bN, bO, bP, bQ int64
	var bR, bS, aE, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5 int64
	var b6, b, aF, aG, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, aH int32
	var aI, t, ci, aJ, cj, ck, cl, aK, aL, cm, cn, aM, O, P, w, aN int32
	var co, cp, aO, cq, aP, cr, aQ, aR, aS, Q, aT, cs, ct, cu, cv, cw int32
	var cx, cy, aU, u, cz, aV, cA, cB, cC, cD, cE, cF, aW, aX, v, cG int32
	var aY, cH, cI, cJ, aZ, a0, R, a1, a2, cK, S, cL int32
	var cM, cN, cO, cP, cQ, x, y, z, A, B, C, D, cR, cS, cT, cU float64
	_, _, _, _, _ = cl, cn, co, cC, cE
	q = 0
	b6 = m.G0
	b = b6 - 2896
	m.G0 = b
	aF = -1
	d = q
	c = q
	e = q
	f = q
	g = q
	h = q
	i = q
	aG = 0
w:
	if aF == 1 {
		aS = aG
		goto j
	}
	if 33030144 <= uint32(b+768) {
		goto k
	}
	b7 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(b7-(b+768)) < 131073 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = i
	Fn8678(m, b+768)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
k:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = i
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a4
	Fn10157(m, b+736, b+344, 704744, 5406216)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = i
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a8
	Fn5830(m, b+752, b+328, b+312)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(b)+760))
	if cb != 72 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	cc = *(*int32)(unsafe.Add(a, _consts[1]))
	cM = *(*float64)(unsafe.Add(a, uint32(b)+752))
	cd = *(*int32)(unsafe.Add(a, uint32(cc+base.I32_trunc_sat_f64_u(cM))))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(cd)
y:
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = 0
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = T
	bd = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if bd != T {
		goto z
	}
	cN = *(*float64)(unsafe.Add(a, uint32(b)+736))
	if base.F64_gt(cN, float64(0)) != 0 {
		goto l
	}
A:
	cl = 0
	aK = *(*int32)(unsafe.Add(a, _consts[63]))
	aL = aK + 1
	*(*int32)(unsafe.Add(a, _consts[63])) = aL
	cm = *(*int32)(unsafe.Add(a, _consts[64]))
	if aK < cm {
		aP = aL
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = i
	cn = 0
	aM = *(*int32)(unsafe.Add(a, _consts[63]))
	O = *(*int32)(unsafe.Add(a, _consts[64]))
	if aM <= O {
		aN = O
		goto B
	}
	P = O
C:
	if P != 0 {
		goto D
	}
	w = 8
E:
	if w < aM {
		P = w
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = w
	aN = w
B:
	co = 0
	cp = *(*int32)(unsafe.Add(a, _consts[65]))
	aO = Fn8674(m, cp, aN*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[65])) = aO
	if aO != 0 {
		goto F
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 2896
	return
n:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b5
	goto b
G:
	*(*uint16)(unsafe.Add(a, uint32(v)+6)) = uint16(aY)
	goto n
a:
	cJ = int32(m.ExcTag)
	bW = int64(m.ExcVals[0])
	m.ExcPending = 0
	if cJ == 0 {
		goto H
	}
	m.ExcPending = 1
I:
	return
j:
	if aS != 0 {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = i
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	aT = Q + l1
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(aT)+1312)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bq
	cQ = *(*float64)(unsafe.Add(a, uint32(aT)+1304))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = cQ
	br = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bu
	Fn10157(m, b+688, b+168, 455032, 5407656)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = i
	bv = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bw
	Fn10157(m, b+592, b+152, 594824, 5407728)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = i
	V = *(*int64)(unsafe.Add(a, uint32(b)+600))
	x = *(*float64)(unsafe.Add(a, uint32(b)+592))
	F = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	y = *(*float64)(unsafe.Add(a, uint32(l4)))
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	z = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = F
	bx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bx
	Fn10157(m, b+672, b+136, 455032, 5407800)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = i
	by = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bz
	Fn10157(m, b+576, b+120, 592976, 5407872)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = i
	X = *(*int64)(unsafe.Add(a, uint32(b)+584))
	A = *(*float64)(unsafe.Add(a, uint32(b)+576))
	bA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bB
	Fn10157(m, b+560, b+104, 222304, 5407944)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = i
	Y = *(*int64)(unsafe.Add(a, uint32(b)+568))
	B = *(*float64)(unsafe.Add(a, uint32(b)+560))
	bC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bD
	Fn10157(m, b+544, b+88, 125304, 5408016)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = E
	Z = *(*int64)(unsafe.Add(a, uint32(b)+552))
	C = *(*float64)(unsafe.Add(a, uint32(b)+544))
	D = *(*float64)(unsafe.Add(a, uint32(b)+704))
	aa = *(*int64)(unsafe.Add(a, uint32(b)+712))
	ab = aa + -1
	if 3 < uint64(ab) {
		goto c
	}
	switch base.I32_wrap_i64(ab) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto K
	}
	ac = base.I64_reinterpret_f64(D)
	if 18444492273895866367 < uint64(ac) {
		goto L
	}
	ad = ac
M:
	j = i
	G = ad
o:
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = G
	af = V + -1
	if 3 < uint64(af) {
		goto d
	}
	switch base.I32_wrap_i64(af) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto N
	}
	ag = base.I64_reinterpret_f64(x)
	if 18444492273895866367 < uint64(ag) {
		goto O
	}
	ah = ag
P:
	k = h
	H = ah
p:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = H
	aj = W + -1
	if 3 < uint64(aj) {
		goto e
	}
	switch base.I32_wrap_i64(aj) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto Q
	}
	ak = base.I64_reinterpret_f64(z)
	if 18444492273895866367 < uint64(ak) {
		goto R
	}
	al = ak
S:
	n = g
	I = al
q:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = -536561673647288
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = I
	an = F + -1
	if 3 < uint64(an) {
		goto f
	}
	switch base.I32_wrap_i64(an) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto T
	}
	ao = base.I64_reinterpret_f64(y)
	if 18444492273895866367 < uint64(ao) {
		goto U
	}
	ap = ao
V:
	o = f
	J = ap
r:
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = J
	ar = X + -1
	if 3 < uint64(ar) {
		goto g
	}
	switch base.I32_wrap_i64(ar) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto W
	}
	as = base.I64_reinterpret_f64(A)
	if 18444492273895866367 < uint64(as) {
		goto X
	}
	at = as
Y:
	p = e
	K = at
s:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = K
	av = Y + -1
	if 3 < uint64(av) {
		goto h
	}
	switch base.I32_wrap_i64(av) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto Z
	}
	aw = base.I64_reinterpret_f64(B)
	if 18444492273895866367 < uint64(aw) {
		goto aa
	}
	ax = aw
ab:
	r = d
	L = ax
t:
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = L
	az = Z + -1
	if 3 < uint64(az) {
		goto i
	}
	switch base.I32_wrap_i64(az) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto ac
	}
	aA = base.I64_reinterpret_f64(C)
	if 18444492273895866367 < uint64(aA) {
		goto ad
	}
	aB = aA
ae:
	s = c
	N = aB
u:
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = j
	bE = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bJ
	Fn9895(m, b+528, b+72, b+56, b+40, 8, b+432)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = j
	bK = *(*int64)(unsafe.Add(a, uint32(b)+536))
	cR = *(*float64)(unsafe.Add(a, uint32(b)+528))
	aU = 2
	Fn9120(m, b+656, aU)
	a = m.M
	cS = *(*float64)(unsafe.Add(a, uint32(b)+656))
	u = Q + base.I32_trunc_sat_f64_u(cS)
	cz = 195
	*(*uint8)(unsafe.Add(a, uint32(u)+16)) = uint8(cz)
	*(*uint8)(unsafe.Add(a, uint32(u)+17)) = uint8(bK)
	*(*float64)(unsafe.Add(a, uint32(u)+32)) = cR
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = 4694323594384113664
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(aU)
	aV = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[66])))
	if aV != 0 {
		goto af
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = j
	cA = Fn10115(m, 707432)
	a = m.M
	aD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aD
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(cA)
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = j
	bL = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aD
	Fn9394(m, b+400, b+24, 2466816, b+8)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
ag:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bP
	cC = 0
	cD = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, _consts[63])) = cD + -1
	goto b
x:
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = i
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ba
	Fn9872(m, b+640, b+296)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bc
	goto y
l:
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = i
	bi = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bj
	Fn5831(m, b+720, l1, b+248)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = i
	aH = 2
	Fn9120(m, b+704, aH)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, _consts[1]))
	cO = *(*float64)(unsafe.Add(a, uint32(b)+704))
	t = aI + base.I32_trunc_sat_f64_u(cO)
	ci = 195
	*(*uint8)(unsafe.Add(a, uint32(t)+16)) = uint8(ci)
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = 4688354277037441024
	cP = *(*float64)(unsafe.Add(a, uint32(b)+720))
	*(*float64)(unsafe.Add(a, uint32(t)+32)) = cP
	bk = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*uint8)(unsafe.Add(a, uint32(t)+17)) = uint8(bk)
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(aH)
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[67])))
	if aJ != 0 {
		goto ah
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = i
	cj = Fn10115(m, 707352)
	a = m.M
	U = 72
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(cj)
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = i
	bl = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = U
	Fn9394(m, b+608, b+232, 2466744, b+216)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
ai:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bp
	goto b
z:
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = i
	be = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bh
	cf = Fn10149(m, b+280, b+264)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if cf != 1 {
		goto A
	}
	goto l
ah:
	*(*uint16)(unsafe.Add(a, uint32(t)+6)) = uint16(aJ)
	goto ai
m:
	cr = *(*int32)(unsafe.Add(a, _consts[65]))
	aQ = cr + aP*164 + -164
	aR = b + 364
	if aR == 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
	aS = 0
	goto j
F:
	cq = *(*int32)(unsafe.Add(a, _consts[63]))
	aP = cq
	goto m
D:
	w = P << 1
	goto E
aj:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	cE = 0
	cF = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, _consts[63])) = cF + -1
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = i
	bQ = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bQ
	bR = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bR
	aW = 2
	Fn9120(m, b+720, aW)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, _consts[1]))
	cT = *(*float64)(unsafe.Add(a, uint32(b)+720))
	v = aX + base.I32_trunc_sat_f64_u(cT)
	cG = 195
	*(*uint8)(unsafe.Add(a, uint32(v)+16)) = uint8(cG)
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = 4688354277037441024
	cU = *(*float64)(unsafe.Add(a, uint32(b)+736))
	*(*float64)(unsafe.Add(a, uint32(v)+32)) = cU
	bS = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*uint8)(unsafe.Add(a, uint32(v)+17)) = uint8(bS)
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(aW)
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[70])))
	if aY != 0 {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = i
	cH = Fn10115(m, 707464)
	a = m.M
	aE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aE
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(cH)
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = i
	bT = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aE
	Fn9394(m, b+368, b+200, 2466888, b+184)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto n
c:
	j = i
	G = aa<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(D)) | -2251799813685248
	goto o
K:
	if base.F64_ge(D, float64(0)) == 0 {
		goto ak
	}
	if base.F64_lt(D, float64(4.294967296e+09)) != 0 {
		goto c
	}
ak:
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = i
	ae = Fn9997(m, D)
	a = m.M
	j = ae
	G = ae
	goto o
L:
	ad = 9221120237041090560
	goto M
d:
	k = h
	H = V<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(x)) | -2251799813685248
	goto p
N:
	if base.F64_ge(x, float64(0)) == 0 {
		goto al
	}
	if base.F64_lt(x, float64(4.294967296e+09)) != 0 {
		goto d
	}
al:
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = j
	ai = Fn9997(m, x)
	a = m.M
	k = ai
	H = ai
	goto p
O:
	ah = 9221120237041090560
	goto P
e:
	n = g
	I = W<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(z)) | -2251799813685248
	goto q
Q:
	if base.F64_ge(z, float64(0)) == 0 {
		goto am
	}
	if base.F64_lt(z, float64(4.294967296e+09)) != 0 {
		goto e
	}
am:
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = j
	am = Fn9997(m, z)
	a = m.M
	n = am
	I = am
	goto q
R:
	al = 9221120237041090560
	goto S
f:
	o = f
	J = F<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(y)) | -2251799813685248
	goto r
T:
	if base.F64_ge(y, float64(0)) == 0 {
		goto an
	}
	if base.F64_lt(y, float64(4.294967296e+09)) != 0 {
		goto f
	}
an:
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = j
	aq = Fn9997(m, y)
	a = m.M
	o = aq
	J = aq
	goto r
U:
	ap = 9221120237041090560
	goto V
g:
	p = e
	K = X<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(A)) | -2251799813685248
	goto s
W:
	if base.F64_ge(A, float64(0)) == 0 {
		goto ao
	}
	if base.F64_lt(A, float64(4.294967296e+09)) != 0 {
		goto g
	}
ao:
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = j
	au = Fn9997(m, A)
	a = m.M
	p = au
	K = au
	goto s
X:
	at = 9221120237041090560
	goto Y
h:
	r = d
	L = Y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(B)) | -2251799813685248
	goto t
Z:
	if base.F64_ge(B, float64(0)) == 0 {
		goto ap
	}
	if base.F64_lt(B, float64(4.294967296e+09)) != 0 {
		goto h
	}
ap:
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = j
	ay = Fn9997(m, B)
	a = m.M
	r = ay
	L = ay
	goto t
aa:
	ax = 9221120237041090560
	goto ab
i:
	s = c
	N = Z<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(C)) | -2251799813685248
	goto u
ac:
	if base.F64_ge(C, float64(0)) == 0 {
		goto aq
	}
	if base.F64_lt(C, float64(4.294967296e+09)) != 0 {
		goto i
	}
aq:
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = j
	aC = Fn9997(m, C)
	a = m.M
	s = aC
	N = aC
	goto u
ad:
	aB = 9221120237041090560
	goto ae
af:
	*(*uint16)(unsafe.Add(a, uint32(u)+6)) = uint16(aV)
	goto ag
H:
	aZ = int32(bW)
	m.G0 = b
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+4)))
	R = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = b + 364
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if a2 == 0 {
		goto v
	}
	if a1 == 0 {
		goto v
	}
	cK = *(*int32)(unsafe.Add(a, uint32(R)))
	if cK == a1 {
		goto ar
	}
	S = 0
as:
	if S != 0 {
		bX = *(*int64)(unsafe.Add(a, uint32(b)+2888))
		bY = *(*int64)(unsafe.Add(a, uint32(b)+2880))
		bZ = *(*int64)(unsafe.Add(a, uint32(b)+2872))
		b0 = *(*int64)(unsafe.Add(a, uint32(b)+2864))
		b1 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
		b2 = *(*int64)(unsafe.Add(a, uint32(b)+2848))
		b3 = *(*int64)(unsafe.Add(a, uint32(b)+2840))
		aF = S
		d = b2
		c = b3
		e = b1
		f = b0
		g = bZ
		h = bY
		i = bX
		aG = a0
		goto w
	}
	Fn66(m, R, a0)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	S = a2
	goto as
}
func Fn8233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aV, b, aW, aX, d, h, H, g, I, x, e, J, K, aY, i, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, L, j, a9, k, y, ba, N int32
	var O, P, bb, bc, bd, be, bf, bg, bh, bi, bj, l, n, Q, bk, bl int32
	var bm, bn, bo, bp, o, p, R, bq, br, bs, bt, q, r, S, bu, bv int32
	var bw, bx, by, bz, bA, bB, bC, s, t, T, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, bN, U, V, z, u, bO, bP, bQ, bR, f, W, bS int32
	var v, A, X, bT, bU, bV int32
	var c, Y, bW, bX, Z, aa, bY, bZ, ab, b0, b1, b2, b3, b4, b5, b6 int64
	var b7, ac, ad, ae, af, b8, b9, B, ca, cb, cc, cd, ce, ag, cf, cg int64
	var ch, ci, cj, ck, cl, cm, C, D, cn, co, cp, cq, cr, cs, ah, ai int64
	var aj, ak, al, am, ct, cu, cv, cw, an, ao, cx, cy, cz, cA, cB, cC int64
	var cD, cE, cF, cG, cH, cI, ap, cJ, cK, cL, cM, cN, aq, ar, as, at int64
	var cO, cP, cQ, cR, au, av, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1 int64
	var c2, c3, aw, c4, c5, c6, c7, c8, ax, ay, az, aA, c9, da, db, dc int64
	var dd, de, df, dg, dh, di, aB, dj, dk, dl, dm, dn, do, dp, aC, aD int64
	var aE, aF, aG, aH, aI, aJ, dq, dr, ds, dt, du, dv, dw, dx, dy, dz int64
	var dA, dB, dC, dD, aK, dE, dF, dG, dH, dI, aL, dJ, dK, dL, dM, aM int64
	var aN, E, F, dN, dO, dP, dQ, dR, dS, w, dT, dU, dV, dW, dX, dY int64
	var dZ, d0, G, d1, d2, d3, aO, d4, d5, d6 int64
	var d7, aP, aQ, aR, aS, d8, d9, aT, aU, ea float64
	aV = m.G0
	b = aV - 3536
	m.G0 = b
	if 33030144 <= uint32(b+1488) {
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aW-(b+1488)) < 131073 {
		goto e
	}
	Fn8678(m, b+1488)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = c
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	h = Fn10114(m, l1, 1)
	a = m.M
	H = d + h
	d7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(H)+8)) = d7
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(H)+16)) = uint8(Y)
	if uint32(base.I32_wrap_i64(Y)) < 3 {
		goto k
	}
	Fn10056(m, h)
	a = m.M
k:
	g = 0
	I = 2
	x = Fn10106(m, g, I)
	a = m.M
	bW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bX
	Fn10109(m, x, g, b+1120)
	a = m.M
	e = d + x
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	Z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = base.F64_convert_i32_u(x)
	J = Fn10106(m, g, I)
	a = m.M
	K = d + J
	*(*int32)(unsafe.Add(a, uint32(K))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = base.F64_convert_i32_u(J)
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	if aY == g {
		goto l
	}
	i = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
m:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aZ == 0 {
		goto n
	}
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aa
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bZ
	ab = 4686542969069633536
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aa
	Fn9303(m, b+1408, b+1104, b+1088, 394662465)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = b3
	Fn9881(m, b+1424, b+1072, b+1056)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
o:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ac
	Fn10157(m, b+1296, b+1024, 97528, 3188616)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ae
	a4 = Fn10129(m, b+1008, 97848, 23)
	a = m.M
	if a4 == 0 {
		goto p
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = b9
	Fn10157(m, b+1296, b+992, 127936, 3188688)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = B
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ca
	if 1 < uint64(B+-1) {
		goto q
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	aQ = float64(0)
	if base.F64_gt(aP, aQ)|base.F64_lt(aP, aQ) != 1 {
		goto d
	}
c:
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ci
	L = 0
	d8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	cj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cj == 7 {
		goto r
	}
	j = L
s:
	if j == 0 {
		k = L
		goto t
	}
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(d+j)+6)))
	k = a9
t:
	if k == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(d+3188832+k<<2&28)))
	if int32(uint32(y)>>16) != k {
		goto f
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d+j)+12))
	N = d + ba
	O = y & 65535
	P = O << 3
	ck = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ck
	d9 = *(*float64)(unsafe.Add(a, uint32(N+P+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = d9
u:
	C = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = C
	cn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cq
	Fn9870(m, b+1296, b+784, b+768, b+752)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
g:
	do = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dp
	Fn10157(m, b+1296, b+736, 127048, 3188904)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aC
	Fn10157(m, b+1296, b+720, 97528, 3188976)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aE
	bx = Fn10129(m, b+704, 98232, 14)
	a = m.M
	if bx != 0 {
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if by == 0 {
		goto v
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aH
	aI = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = aI
	aJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aJ
	Fn9303(m, b+1344, b+688, b+672, -378767545)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dr
	Fn10157(m, b+1328, b+656, 127048, 3189048)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dx
	Fn9870(m, b+1376, b+640, b+624, b+608)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
b:
	bE = *(*int32)(unsafe.Add(a, uint32(e)))
	if bE != 0 {
		goto m
	}
l:
	aL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(aL+-1) {
		goto w
	}
	aT = *(*float64)(unsafe.Add(a, uint32(l4)))
	aU = float64(0)
	if base.F64_gt(aT, aU)|base.F64_lt(aT, aU) == 1 {
		goto h
	}
i:
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = d3
	bT = *(*int32)(unsafe.Add(a, _consts[33]))
	bU = Fn10113(m, bT+1801, h)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = base.F64_convert_i32_u(bU)
	aO = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aO
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b))) = d6
	Fn8231(m, l0, b+16, b)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
x:
	m.G0 = b + 3536
	return
a:
	return
n:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = b5
	Fn8734(m, b+1296, b+1040)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = b7
	goto o
j:
	br = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if br == 0 {
		goto y
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ay
	az = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = az
	aA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aA
	Fn9303(m, b+1360, b+928, b+912, -378767545)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = de
	Fn9870(m, b+1296, b+896, b+880, b+864)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = dg
	goto g
p:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cs
	Fn10157(m, b+1296, b+528, 97528, 3189192)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ah
	be = Fn10129(m, b+512, 99456, 21)
	a = m.M
	if be == 0 {
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bf == 0 {
		goto z
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ak
	al = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = al
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = am
	Fn9303(m, b+1296, b+496, b+480, -378767545)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cw
	Fn10157(m, b+1296, b+464, 127032, 3189264)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ao
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = an
	Fn9870(m, b+1296, b+448, b+432, b+416)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = cC
A:
	bl = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bl == 0 {
		goto B
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ar
	as = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = as
	at = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = at
	Fn9303(m, b+1296, b+336, b+320, -378767545)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cR
	Fn10157(m, b+1296, b+304, 127056, 3189408)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = av
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = au
	Fn9870(m, b+1296, b+288, b+272, b+256)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = cX
	goto b
d:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ce
	Fn10157(m, b+1392, b+960, 127960, 3188760)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	if 1 < uint64(ag+-1) {
		goto C
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	aS = float64(0)
	if base.F64_gt(aR, aS)|base.F64_lt(aR, aS) != 1 {
		goto c
	}
	goto j
q:
	if B == 0 {
		goto d
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cc
	a6 = Fn10003(m, b+976)
	a = m.M
	if a6 != 0 {
		goto c
	}
	goto d
C:
	if ag == 0 {
		goto c
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cg
	a8 = Fn10003(m, b+944)
	a = m.M
	if a8 != 0 {
		goto j
	}
	goto c
r:
	j = base.I32_trunc_sat_f64_u(d8)
	goto s
f:
	cl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cm
	Fn9162(m, b+1296, b+800, 279936, 3188832)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto u
z:
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cE
	Fn10157(m, b+1296, b+400, 127032, 3189336)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = cG
	l = Fn10049(m, i, 72)
	a = m.M
	n = d + l
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l + 16
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = Q
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cI
	Fn10109(m, l, Q, b+384)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_u(l)
	ap = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ap
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cL
	Fn9301(m, b+1296, b+368, b+352)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = cN
	goto A
B:
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cZ
	Fn10157(m, b+1296, b+240, 127056, 3189480)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = c1
	o = Fn10049(m, i, 72)
	a = m.M
	p = d + o
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = o + 16
	R = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = R
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c3
	Fn10109(m, o, R, b+224)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_convert_i32_u(o)
	aw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aw
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c6
	Fn9301(m, b+1296, b+208, b+192)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = c8
	goto b
y:
	q = Fn10049(m, i, 72)
	a = m.M
	r = d + q
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = q + 16
	S = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = S
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = di
	Fn10109(m, q, S, b+848)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(q)
	aB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aB
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dl
	Fn9301(m, b+1296, b+832, b+816)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = dn
	goto g
v:
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dz
	Fn10157(m, b+1296, b+592, 127048, 3189120)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = dB
	s = Fn10049(m, i, 72)
	a = m.M
	t = d + s
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = s + 16
	T = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = T
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dD
	Fn10109(m, s, T, b+576)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_convert_i32_u(s)
	aK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aK
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dG
	Fn9301(m, b+1296, b+560, b+544)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = dI
	goto b
h:
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dM
	bG = 0
	bH = *(*int32)(unsafe.Add(a, _consts[33]))
	bI = Fn10113(m, bH+1800, h)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = base.F64_convert_i32_u(bI)
	ea = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	bJ = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(ea))+12))
	if bJ == bG {
		goto D
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aM
	Fn10157(m, b+1296, b+160, 167048, 3189624)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = E
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dQ
	Fn9870(m, b+1296, b+144, b+128, b+112)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = dS
E:
	bN = 2
	U = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(U<<1)+uint32(_consts[71]))))
	z = U * 12
	u = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[72])))
	bO = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[73])))
	if uint32(bO) <= uint32(u) {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[72]))) = u + V
	bP = *(*int32)(unsafe.Add(a, _consts[74]))
	bQ = 72
	*(*uint8)(unsafe.Add(a, uint32(bP+int32(uint32(u)>>4)))) = uint8(bQ)
	f = u
G:
	W = 0
	bS = *(*int32)(unsafe.Add(a, _consts[1]))
	v = bS + f
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = bN
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(v))) = W
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d0
	A = 0
	Fn10109(m, f, A, b+48)
	a = m.M
	X = Fn10106(m, A, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+X))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(X)
	G = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d1
	Fn10112(m, f, 1, b+32)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(f)
	goto x
w:
	if aL == 0 {
		goto i
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dK
	bF = Fn10003(m, b+176)
	a = m.M
	if bF == 0 {
		goto i
	}
	goto h
D:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = w
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	Fn9190(m, b+1296, b+96, b+80, b+64)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = dY
	goto E
F:
	bR = Fn10019(m, V, 72)
	a = m.M
	f = bR
	goto G
}
